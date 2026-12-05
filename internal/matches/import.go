package matches

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"cs2-highlight-tool-v2/internal/download"
	"github.com/nwaples/rardecode/v2"
)

const (
	batchIndexName = "demos.json"

	StageResolving   = "resolving"
	StageDownloading = "downloading"
	StageExtracting  = "extracting"
)

// StageProgressFunc reports active stage transitions alongside download progress.
type StageProgressFunc func(stage string, active bool, percent float64, indeterminate bool)

// Import downloads one RAR, validates every demo before publishing any, and
// returns the complete batch. The index records batch membership (not a claim
// that a cached demo's tail is intact). Failed/canceled batches are not indexed.
func (c *Client) Import(ctx context.Context, request ImportRequest, workspaceRoot string, progress download.ProgressFunc) ([]string, error) {
	var staged StageProgressFunc
	if progress != nil {
		staged = func(_ string, active bool, percent float64, indeterminate bool) {
			progress(active, percent, indeterminate)
		}
	}
	return c.ImportWithStage(ctx, request, workspaceRoot, staged)
}

// ImportWithStage behaves like Import and additionally reports each stage
// ("resolving", "downloading", "extracting") to callers.
func (c *Client) ImportWithStage(ctx context.Context, request ImportRequest, workspaceRoot string, progress StageProgressFunc) ([]string, error) {
	defer c.httpClient.CloseIdleConnections()
	request, err := ValidateRequest(request)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	relativeRoot := "demo/matches/" + strconv.FormatInt(request.MatchID, 10)
	if err := checkNoLinks(workspaceRoot, relativeRoot); err != nil {
		return nil, err
	}
	cacheRoot := filepath.Join(workspaceRoot, filepath.FromSlash(relativeRoot))
	if paths := cachedDemos(cacheRoot); len(paths) > 0 {
		return paths, nil
	}
	if progress != nil {
		progress(StageResolving, true, 0, true)
		defer progress("", false, 0, false)
	}
	if err := os.MkdirAll(filepath.Dir(cacheRoot), 0755); err != nil {
		return nil, err
	}
	staging, err := os.MkdirTemp(filepath.Dir(cacheRoot), ".match-import-*")
	if err != nil {
		return nil, err
	}
	preserveStaging := false
	defer func() {
		if !preserveStaging {
			_ = os.RemoveAll(staging)
		}
	}()
	demoURL, err := c.resolveDemoURL(ctx, request)
	if err != nil {
		return nil, err
	}
	if progress != nil {
		progress(StageDownloading, true, 0, true)
	}
	archive := filepath.Join(staging, "demos.rar")
	// Keep the operation active during extraction and commit, after the file
	// downloader sends its terminal event.
	if err := c.downloadFile(ctx, demoURL, request.MatchURL, archive, func(active bool, percent float64, indeterminate bool) {
		if progress != nil && active {
			progress(StageDownloading, true, percent, indeterminate)
		}
	}); err != nil {
		return nil, fmt.Errorf("下载比赛 Demo 失败: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if progress != nil {
		progress(StageExtracting, true, 100, true)
	}
	extractRoot := filepath.Join(staging, "extract")
	names, err := c.extract(ctx, archive, extractRoot)
	if err != nil {
		return nil, fmt.Errorf("解压比赛 RAR 失败: %w", err)
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("比赛 RAR 中没有 .dem 文件")
	}
	sort.Strings(names)
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		valid, err := download.IsLikelyDemoFile(filepath.Join(extractRoot, filepath.FromSlash(name)))
		if err != nil {
			return nil, err
		}
		if !valid {
			return nil, fmt.Errorf("比赛压缩包中的 Demo 无效: %s", name)
		}
	}
	index, err := json.Marshal(names)
	if err != nil {
		return nil, err
	}
	if err := download.CopyReaderAtomic(ctx, strings.NewReader(string(index)), filepath.Join(extractRoot, batchIndexName)); err != nil {
		return nil, err
	}
	if err := checkNoLinks(workspaceRoot, relativeRoot); err != nil {
		return nil, err
	}
	// Publish the entire validated batch plus its index with one directory
	// rename. A failed refresh never changes an old batch or revives its index.
	preserveStaging, err = commitBatch(ctx, extractRoot, cacheRoot, os.Rename)
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(names))
	for _, name := range names {
		paths = append(paths, filepath.Join(cacheRoot, filepath.FromSlash(name)))
	}
	return paths, nil
}

// commitBatch keeps a unique old-directory backup until the new batch is
// published. On failed rollback both backup and staging are retained for
// recovery; the caller must not remove staging in that case.
func commitBatch(ctx context.Context, source, target string, rename func(string, string) error) (preserve bool, err error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	var backup string
	if info, statErr := os.Lstat(target); statErr == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return false, fmt.Errorf("比赛缓存不是普通目录")
		}
		backup, err = os.MkdirTemp(filepath.Dir(target), ".match-backup-*")
		if err != nil {
			return false, err
		}
		if err := os.Remove(backup); err != nil {
			return false, err
		}
		if err := rename(target, backup); err != nil {
			return false, fmt.Errorf("备份旧比赛缓存失败: %w", err)
		}
	} else if !os.IsNotExist(statErr) {
		return false, statErr
	}
	commitErr := ctx.Err()
	if commitErr == nil {
		commitErr = rename(source, target)
	}
	if commitErr != nil {
		if backup != "" {
			if restoreErr := rename(backup, target); restoreErr != nil {
				return true, fmt.Errorf("提交比赛缓存失败: %v；恢复失败: %v；保留备份 %s 和暂存目录 %s", commitErr, restoreErr, backup, source)
			}
		}
		return false, fmt.Errorf("提交比赛缓存失败: %w", commitErr)
	}
	if backup != "" {
		if err := os.RemoveAll(backup); err != nil {
			slog.Warn("比赛缓存已提交，旧备份清理失败", "error", err)
		}
	}
	return false, nil
}

func cachedDemos(root string) []string {
	if checkNoLinks(root, batchIndexName) != nil {
		return nil
	}
	file, err := os.Open(filepath.Join(root, batchIndexName))
	if err != nil {
		return nil
	}
	defer file.Close()
	var names []string
	if json.NewDecoder(io.LimitReader(file, 64<<10)).Decode(&names) != nil || len(names) == 0 || len(names) > 128 {
		return nil
	}
	paths := make([]string, 0, len(names))
	seen := make(map[string]bool)
	for _, name := range names {
		safe, err := safeEntryName(name)
		if err != nil || safe != name || !strings.EqualFold(path.Ext(name), ".dem") || checkNoLinks(root, name) != nil || seen[strings.ToLower(name)] {
			return nil
		}
		seen[strings.ToLower(name)] = true
		target := filepath.Join(root, filepath.FromSlash(name))
		valid, err := download.IsLikelyDemoFile(target)
		if err != nil || !valid {
			return nil
		}
		paths = append(paths, target)
	}
	return paths
}

// Context is checked on compressed reads as well as output copies: advancing a
// solid RAR to the next entry may itself decompress a large preceding file.
type cancelReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r cancelReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

func extractDemos(ctx context.Context, archive, dest string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	file, err := os.Open(archive)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader, err := rardecode.NewReader(cancelReader{ctx, file}, rardecode.MaxDictionarySize(256<<20))
	if err != nil {
		return nil, err
	}
	return extractEntries(ctx, reader, dest)
}

type rarEntries interface {
	io.Reader
	Next() (*rardecode.FileHeader, error)
}

func extractEntries(ctx context.Context, reader rarEntries, dest string) ([]string, error) {
	var names []string
	seen := make(map[string]bool)
	var total int64
	for entries := 0; ; entries++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		header, err := reader.Next()
		if err == io.EOF {
			return names, nil
		}
		if err != nil {
			return nil, err
		}
		if entries >= 2048 {
			return nil, fmt.Errorf("RAR 文件条目过多")
		}
		name, err := safeEntryName(header.Name)
		if err != nil {
			return nil, err
		}
		if header.LinkType != 0 || header.LinkTarget != "" || (!header.IsDir && !header.Mode().IsRegular()) {
			return nil, fmt.Errorf("RAR 不支持链接或特殊文件: %s", name)
		}
		if header.Encrypted || header.HeaderEncrypted {
			return nil, fmt.Errorf("不支持加密 RAR")
		}
		if header.IsDir {
			continue
		}
		if header.UnKnownSize || header.UnPackedSize < 0 || header.UnPackedSize > 16<<30 {
			return nil, fmt.Errorf("RAR 文件大小超出限制")
		}
		total += header.UnPackedSize
		if total > 64<<30 {
			return nil, fmt.Errorf("RAR 解压大小超出限制")
		}
		// Explicitly drain non-demo entries with cancellation and a size limit.
		// Leaving them to Next would hide solid decompression from the budget.
		bounded := cancelReader{ctx, io.LimitReader(reader, header.UnPackedSize+1)}
		if !strings.EqualFold(path.Ext(name), ".dem") {
			n, err := io.Copy(io.Discard, bounded)
			if err != nil {
				return nil, err
			}
			if n != header.UnPackedSize {
				return nil, fmt.Errorf("RAR 文件长度不完整: %s", name)
			}
			continue
		}
		if seen[strings.ToLower(name)] {
			return nil, fmt.Errorf("RAR 包含重名 Demo: %s", name)
		}
		seen[strings.ToLower(name)] = true
		if len(names) >= 128 || header.UnPackedSize < 8 {
			return nil, fmt.Errorf("RAR 中的 Demo 数量或大小超出限制")
		}
		target := filepath.Join(dest, filepath.FromSlash(name))
		// Read through EOF so rardecode verifies each file's checksum. Atomic
		// copies also check output Close errors before reporting success.
		if err := download.CopyReaderAtomic(ctx, bounded, target); err != nil {
			return nil, err
		}
		info, err := os.Stat(target)
		if err != nil {
			return nil, err
		}
		if info.Size() != header.UnPackedSize {
			return nil, fmt.Errorf("RAR Demo 长度不完整: %s", name)
		}
		names = append(names, name)
	}
}

func safeEntryName(raw string) (string, error) {
	name := strings.ReplaceAll(raw, `\`, "/")
	if name == "" || len(name) > 220 || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("RAR 包含非法路径")
	}
	name = strings.TrimSuffix(name, "/")
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") ||
			strings.ContainsAny(part, `<>:"|?*`) || strings.IndexFunc(part, unicode.IsControl) >= 0 {
			return "", fmt.Errorf("RAR 包含非法路径")
		}
		base := strings.ToUpper(strings.SplitN(part, ".", 2)[0])
		if base == "CON" || base == "PRN" || base == "AUX" || base == "NUL" ||
			(len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '0' && base[3] <= '9') {
			return "", fmt.Errorf("RAR 包含 Windows 保留文件名")
		}
	}
	return name, nil
}

func checkNoLinks(root, name string) error {
	current := root
	parts := append([]string{""}, strings.Split(name, "/")...)
	for _, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("比赛缓存路径不能包含符号链接")
		}
	}
	return nil
}
