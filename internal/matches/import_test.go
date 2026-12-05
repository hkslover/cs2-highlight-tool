package matches

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"cs2-highlight-tool-v2/internal/download"
	"github.com/nwaples/rardecode/v2"
)

// Build a small, uncompressed RAR4 with real header/data checksums. No external
// archiver or network is needed to exercise the actual RAR decoder in CI.
func testRAR(files ...struct{ name, data string }) []byte {
	var out bytes.Buffer
	out.WriteString("Rar!\x1a\x07\x00")
	header := func(kind byte, flags uint16, data []byte) {
		b := []byte{0, 0, kind, byte(flags), byte(flags >> 8), 0, 0}
		binary.LittleEndian.PutUint16(b[5:], uint16(7+len(data)))
		b = append(b, data...)
		binary.LittleEndian.PutUint16(b, uint16(crc32.ChecksumIEEE(b[2:])))
		out.Write(b)
	}
	header(0x73, 0, make([]byte, 6))
	for _, f := range files {
		b := make([]byte, 25)
		binary.LittleEndian.PutUint32(b, uint32(len(f.data)))
		binary.LittleEndian.PutUint32(b[4:], uint32(len(f.data)))
		b[8] = 2 // Windows host
		binary.LittleEndian.PutUint32(b[9:], crc32.ChecksumIEEE([]byte(f.data)))
		b[17], b[18] = 20, 0x30 // RAR 2.0, stored
		binary.LittleEndian.PutUint16(b[19:], uint16(len(f.name)))
		b = append(b, f.name...)
		header(0x74, 0x8000, b)
		out.WriteString(f.data)
	}
	header(0x7b, 0, nil)
	return out.Bytes()
}

func testArchive() []byte {
	return testRAR(struct{ name, data string }{"maps/z.dem", "PBDEMS2\x00demo-z"}, struct{ name, data string }{"a.dem", "PBDEMS2\x00demo-a"}, struct{ name, data string }{"readme.txt", "ignored"})
}

func writeTestFile(t *testing.T, name string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func importClient(t *testing.T, archive []byte) (*Client, *int) {
	t.Helper()
	c := resolverClient(t, 302, "https://demo.hltv.org/demos/match.rar")
	calls := 0
	c.downloadFile = func(ctx context.Context, rawURL, referer, target string, progress download.ProgressFunc) error {
		calls++
		if rawURL != "https://demo.hltv.org/demos/match.rar" || referer != matchRequest().MatchURL {
			t.Fatalf("url=%s referer=%s", rawURL, referer)
		}
		if progress != nil {
			progress(true, 50, false)
			progress(false, 100, false)
		}
		return os.WriteFile(target, archive, 0644)
	}
	return c, &calls
}

func TestImportRARAllDemosAndCache(t *testing.T) {
	root := t.TempDir()
	c, calls := importClient(t, testArchive())
	var active []bool
	paths, err := c.Import(context.Background(), matchRequest(), root, func(a bool, _ float64, _ bool) { active = append(active, a) })
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(root, "demo", "matches", "2400778", "a.dem"), filepath.Join(root, "demo", "matches", "2400778", "maps", "z.dem")}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("paths=%v want=%v", paths, want)
	}
	if len(active) < 3 || !active[0] || active[len(active)-1] {
		t.Fatalf("progress=%v", active)
	}
	for _, a := range active[:len(active)-1] {
		if !a {
			t.Fatal("download terminal event prematurely closed extraction progress")
		}
	}
	again, err := c.Import(context.Background(), matchRequest(), root, nil)
	if err != nil || !reflect.DeepEqual(again, paths) || *calls != 1 {
		t.Fatalf("cache=%v calls=%d err=%v", again, *calls, err)
	}
	// A missing map invalidates the complete batch, not just that map.
	if err := os.Remove(paths[1]); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Import(context.Background(), matchRequest(), root, nil); err != nil {
		t.Fatal(err)
	}
	if *calls != 2 {
		t.Fatal("incomplete cache was reused")
	}
}

func TestImportWithStageReportsStagesInOrder(t *testing.T) {
	root := t.TempDir()
	c, _ := importClient(t, testArchive())
	type progressEvent struct {
		stage         string
		active        bool
		percent       float64
		indeterminate bool
	}
	var events []progressEvent
	_, err := c.ImportWithStage(context.Background(), matchRequest(), root, func(stage string, active bool, percent float64, indeterminate bool) {
		events = append(events, progressEvent{stage: stage, active: active, percent: percent, indeterminate: indeterminate})
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []progressEvent{
		{stage: StageResolving, active: true, percent: 0, indeterminate: true},
		{stage: StageDownloading, active: true, percent: 0, indeterminate: true},
		{stage: StageDownloading, active: true, percent: 50, indeterminate: false},
		{stage: StageExtracting, active: true, percent: 100, indeterminate: true},
		{stage: "", active: false, percent: 0, indeterminate: false},
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events=%+v want=%+v", events, want)
	}
}

func TestImportFailureAndCancellationPreserveOldBatch(t *testing.T) {
	for _, cancelDuringExtract := range []bool{false, true} {
		t.Run(map[bool]string{false: "invalid member", true: "cancel"}[cancelDuringExtract], func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, "demo", "matches", "2400778")
			writeTestFile(t, filepath.Join(target, "old.dem"), []byte("old-original"))
			// No valid index forces a refresh; old files still must be preserved.
			c, _ := importClient(t, testRAR(struct{ name, data string }{"new.dem", "PBDEMS2\x00ok"}, struct{ name, data string }{"bad.dem", "not-demo-data"}))
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if cancelDuringExtract {
				c.extract = func(context.Context, string, string) ([]string, error) { cancel(); return nil, context.Canceled }
			}
			if _, err := c.Import(ctx, matchRequest(), root, nil); err == nil {
				t.Fatal("expected failure")
			}
			b, err := os.ReadFile(filepath.Join(target, "old.dem"))
			if err != nil || string(b) != "old-original" {
				t.Fatalf("old batch changed: %q %v", b, err)
			}
			if _, err := os.Stat(filepath.Join(target, "new.dem")); !os.IsNotExist(err) {
				t.Fatal("partial batch published")
			}
			stages, _ := filepath.Glob(filepath.Join(filepath.Dir(target), ".match-import-*"))
			if len(stages) != 0 {
				t.Fatalf("staging leaked: %v", stages)
			}
		})
	}
}

func TestImportRejectsLinkedAncestorAndCacheMember(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "demo")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	c, calls := importClient(t, testArchive())
	if _, err := c.Import(context.Background(), matchRequest(), root, nil); err == nil || *calls != 0 {
		t.Fatalf("linked ancestor accepted: %v", err)
	}
	root = t.TempDir()
	target := filepath.Join(root, "demo", "matches", "2400778")
	writeTestFile(t, filepath.Join(outside, "x.dem"), []byte("PBDEMS2\x00demo"))
	writeTestFile(t, filepath.Join(target, batchIndexName), []byte(`["x.dem"]`))
	if err := os.Symlink(filepath.Join(outside, "x.dem"), filepath.Join(target, "x.dem")); err != nil {
		t.Fatal(err)
	}
	if cachedDemos(target) != nil {
		t.Fatal("linked cache member accepted")
	}
}

func TestCommitBatchRollback(t *testing.T) {
	for _, mode := range []string{"success", "backup failure", "commit failure", "restore failure", "cancel after backup"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			source, target := filepath.Join(root, "staged"), filepath.Join(root, "old")
			writeTestFile(t, filepath.Join(source, "new"), []byte("new"))
			writeTestFile(t, filepath.Join(target, "original"), []byte("old"))
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			preserve, err := commitBatch(ctx, source, target, func(from, to string) error {
				calls++
				if (mode == "backup failure" && calls == 1) || ((mode == "commit failure" || mode == "restore failure") && calls == 2) || (mode == "restore failure" && calls == 3) {
					return errors.New("injected rename failure")
				}
				err := os.Rename(from, to)
				if mode == "cancel after backup" && calls == 1 {
					cancel()
				}
				return err
			})
			if mode == "success" {
				if err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(filepath.Join(target, "new")); err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected failure")
			}
			if preserve != (mode == "restore failure") {
				t.Fatalf("preserve=%v err=%v", preserve, err)
			}
			if mode == "restore failure" {
				backups, _ := filepath.Glob(filepath.Join(root, ".match-backup-*"))
				if len(backups) != 1 {
					t.Fatalf("backup lost: %v", backups)
				}
				if _, err := os.Stat(filepath.Join(backups[0], "original")); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(filepath.Join(source, "new")); err != nil {
					t.Fatal(err)
				}
			} else {
				if _, err := os.Stat(filepath.Join(target, "original")); err != nil {
					t.Fatal("old batch lost:", err)
				}
			}
		})
	}
}

func TestSafeEntryNames(t *testing.T) {
	for _, name := range []string{"../a.dem", "/a.dem", `C:\a.dem`, `a\..\b.dem`, "a//b.dem", "a:stream.dem", "AUX.dem", "dir/COM1.dem", "x./a.dem", "x /a.dem", "x\x00.dem"} {
		if _, err := safeEntryName(name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if got, err := safeEntryName(`maps\de_mirage.dem`); err != nil || got != "maps/de_mirage.dem" {
		t.Fatalf("%q %v", got, err)
	}
}

type fakeEntry struct {
	header rardecode.FileHeader
	data   string
}
type fakeRAR struct {
	entries []fakeEntry
	current *strings.Reader
}

func (r *fakeRAR) Next() (*rardecode.FileHeader, error) {
	if len(r.entries) == 0 {
		return nil, io.EOF
	}
	e := r.entries[0]
	r.entries = r.entries[1:]
	r.current = strings.NewReader(e.data)
	return &e.header, nil
}
func (r *fakeRAR) Read(p []byte) (int, error) { return r.current.Read(p) }
func entry(name, data string) fakeEntry {
	return fakeEntry{header: rardecode.FileHeader{Name: name, UnPackedSize: int64(len(data))}, data: data}
}

func TestExtractRejectsDangerousEntries(t *testing.T) {
	for _, mode := range []string{"traversal", "link", "encrypted", "unknown size", "huge non-demo", "duplicate", "truncated"} {
		t.Run(mode, func(t *testing.T) {
			e := entry("a.dem", "PBDEMS2\x00abc")
			entries := []fakeEntry{e}
			switch mode {
			case "traversal":
				entries[0].header.Name = "../a.dem"
			case "link":
				entries[0].header.LinkTarget = "outside"
			case "encrypted":
				entries[0].header.Encrypted = true
			case "unknown size":
				entries[0].header.UnKnownSize = true
			case "huge non-demo":
				entries[0].header.Name = "large.txt"
				entries[0].header.UnPackedSize = 17 << 30
			case "duplicate":
				other := e
				other.header.Name = "A.dem"
				entries = append(entries, other)
			case "truncated":
				entries[0].header.UnPackedSize++
			}
			if _, err := extractEntries(context.Background(), &fakeRAR{entries: entries}, t.TempDir()); err == nil {
				t.Fatal("dangerous archive accepted")
			}
		})
	}
}

func TestRARChecksumAndCancellation(t *testing.T) {
	archive := testArchive()
	i := bytes.Index(archive, []byte("demo-z"))
	if i < 0 {
		t.Fatal("fixture")
	}
	archive[i] = 'X'
	root := t.TempDir()
	file := filepath.Join(root, "corrupt.rar")
	writeTestFile(t, file, archive)
	if _, err := extractDemos(context.Background(), file, filepath.Join(root, "out")); err == nil {
		t.Fatal("bad checksum accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := extractDemos(ctx, file, filepath.Join(root, "out")); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel=%v", err)
	}
}

func TestCachedIndexRejectsPartialOrUnsafeMembers(t *testing.T) {
	for _, names := range [][]string{{"a.dem", "missing.dem"}, {"../outside.dem"}, {"a.dem", "A.dem"}, {"a.txt"}} {
		root := t.TempDir()
		writeTestFile(t, filepath.Join(root, "a.dem"), []byte("PBDEMS2\x00ok"))
		b, _ := json.Marshal(names)
		writeTestFile(t, filepath.Join(root, batchIndexName), b)
		if cachedDemos(root) != nil {
			t.Fatalf("accepted %v", names)
		}
	}
}
