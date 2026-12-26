package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"cs2-highlight-tool-v2/internal/plugingen"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func isRecordingFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

func (a *App) cleanupProduceTemporaryFiles(state *produceSessionRuntime) {
	if state == nil || strings.TrimSpace(state.batchDir) == "" {
		return
	}

	takePaths := make(map[string]struct{}, len(state.plansByTake)*2)
	takeDirs := make(map[string]struct{}, len(state.plansByTake))
	demoDirs := make(map[string]struct{}, len(state.demoSubDirs))
	files := make(map[string]ProduceTakeFile)
	a.produceStateMu.Lock()
	for key, file := range a.produceState.takeFiles {
		files[key] = file
	}
	a.produceStateMu.Unlock()

	for _, plan := range state.plansByTake {
		// A disconnect can leave a fully recorded take pending. Only a
		// successful mux with a separate, nonempty output permits deletion.
		file, tracked := files[takeFileKey(plan.DemoPath, plan.TakeIndex, plan.View)]
		videoPath, audioPath := expectedTakePaths(state, plan)
		if !tracked {
			continue
		}
		if file.Status != "completed" {
			if isRecordingFile(videoPath) || isRecordingFile(audioPath) {
				a.updateTakeFileEntry(plan, func(f *ProduceTakeFile) {
					f.Status = "failed"
					f.Error = strings.TrimSpace(f.Error + " 未合成的录制素材已保留在 " + filepath.Dir(videoPath))
					f.UpdatedAtMs = nowMs()
				})
			}
			continue
		}
		final := file.VideoPath
		if samePath(final, videoPath) || samePath(final, audioPath) || !isRecordingFile(final) {
			continue
		}
		if strings.TrimSpace(videoPath) != "" {
			takePaths[videoPath] = struct{}{}
			demoDirs[filepath.Dir(videoPath)] = struct{}{}
		}
		if strings.TrimSpace(audioPath) != "" {
			takePaths[audioPath] = struct{}{}
			takeDirs[filepath.Dir(audioPath)] = struct{}{}
		}
	}

	for demoPath, subDir := range state.demoSubDirs {
		dp := strings.TrimSpace(demoPath)
		if dp == "" {
			continue
		}
		normalizedSubDir := strings.TrimSpace(subDir)
		if normalizedSubDir == "" {
			normalizedSubDir = plugingen.SanitizeDemoSubDirName(dp)
		}
		demoDir := filepath.Join(state.batchDir, normalizedSubDir)
		demoDirs[demoDir] = struct{}{}
	}

	if state.keepIntermediateFiles {
		for demoDir := range demoDirs {
			if err := removeMuxTmpFiles(demoDir); err != nil {
				a.logProduceCleanupError(demoDir, err)
			}
		}
		return
	}

	for path := range takePaths {
		if err := removeFileIfExists(path); err != nil {
			a.logProduceCleanupError(path, err)
		}
	}

	for dir := range takeDirs {
		if err := removeEmptyDirUpward(dir, state.batchDir); err != nil {
			a.logProduceCleanupError(dir, err)
		}
	}

	for demoDir := range demoDirs {
		if err := removeMuxTmpFiles(demoDir); err != nil {
			a.logProduceCleanupError(demoDir, err)
		}
		if err := removeEmptyDirUpward(demoDir, state.batchDir); err != nil {
			a.logProduceCleanupError(demoDir, err)
		}
	}
}

func (a *App) logProduceCleanupError(path string, err error) {
	if err == nil || a.ctx == nil {
		return
	}
	wailsruntime.LogWarning(a.ctx, fmt.Sprintf("cleanup temp file failed: path=%s err=%v", path, err))
}

// cleanupMuxTmpFilesForSession removes orphaned ".mux.tmp.mp4" files from the
// session's batch demo directories. It runs on every session exit path
// (including cancellation and replacement), because a killed or timed-out
// ffmpeg may have left a partial mux output that the natural-completion
// cleanup never saw. Best effort: failures are logged, not returned.
func (a *App) cleanupMuxTmpFilesForSession(state *produceSessionRuntime) {
	if state == nil || strings.TrimSpace(state.batchDir) == "" {
		return
	}
	seen := make(map[string]struct{}, len(state.demoSubDirs))
	for demoPath, subDir := range state.demoSubDirs {
		normalizedSubDir := strings.TrimSpace(subDir)
		if normalizedSubDir == "" {
			normalizedSubDir = plugingen.SanitizeDemoSubDirName(demoPath)
		}
		demoDir := filepath.Join(state.batchDir, normalizedSubDir)
		if _, dup := seen[demoDir]; dup {
			continue
		}
		seen[demoDir] = struct{}{}
		if err := removeMuxTmpFiles(demoDir); err != nil {
			a.logProduceCleanupError(demoDir, err)
		}
	}
}

func removeFileIfExists(path string) error {
	target := strings.TrimSpace(path)
	if target == "" {
		return nil
	}
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func removeMuxTmpFiles(dir string) error {
	targetDir := strings.TrimSpace(dir)
	if targetDir == "" {
		return nil
	}
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(strings.ToLower(name), ".mux.tmp.mp4") {
			continue
		}
		if err := removeFileIfExists(filepath.Join(targetDir, name)); err != nil {
			return err
		}
	}
	return nil
}

func removeEmptyDirUpward(dir string, stopDir string) error {
	current := filepath.Clean(strings.TrimSpace(dir))
	stop := filepath.Clean(strings.TrimSpace(stopDir))
	if current == "" {
		return nil
	}

	for {
		if current == "." || current == string(filepath.Separator) {
			return nil
		}
		if err := os.Remove(current); err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			if isDirNotEmpty(err) {
				return nil
			}
			return err
		}
		if stop != "" && samePath(current, stop) {
			return nil
		}
		next := filepath.Dir(current)
		if next == current {
			return nil
		}
		current = next
	}
}

func isDirNotEmpty(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, syscall.ENOTEMPTY) {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "directory not empty")
}

func (a *App) requestCloseCS2Process(state *produceSessionRuntime) {
	if state == nil || state.closeRequested {
		return
	}
	state.closeRequested = true

	if state.cs2PID <= 0 {
		state.closeDone = true
		state.closeErr = nil
		state.processExitVerified = true
		return
	}

	if state.queueSucceeded && a.produceW != nil {
		if err := a.produceW.RequestGracefulExit(); err == nil {
			state.gracefulExit = true
			state.gracefulExitAt = time.Now().Add(produceGracefulExitWait)
			return
		} else if a.ctx != nil {
			wailsruntime.LogWarning(a.ctx, fmt.Sprintf("request graceful cs2 exit failed, falling back to pid close: %v", err))
		}
	}
	a.closeCS2ProcessByPID(state)
}

func (a *App) advanceCloseCS2Process(state *produceSessionRuntime, now time.Time) {
	if state == nil || !state.closeRequested || state.closeDone || !state.gracefulExit {
		return
	}
	if a.produceW != nil && a.produceW.GracefulExitStatus().Completed {
		state.closeDone = true
		state.closeErr = nil
		// The plugin has queued quit, but only a PID check can establish that
		// the process has actually exited before environment restoration.
		state.processExitVerified = false
		return
	}
	if now.Before(state.gracefulExitAt) {
		return
	}
	if a.produceW != nil {
		a.produceW.ExpectGracefulExitFallback()
	}
	state.gracefulExit = false
	a.closeCS2ProcessByPID(state)
}

func (a *App) closeCS2ProcessByPID(state *produceSessionRuntime) {
	if state == nil || (state.processExitVerified && state.closeErr == nil) {
		return
	}
	defer func() { state.closeDone = true }()
	state.closeErr = nil
	state.processExitVerified = false
	if state.cs2PID <= 0 {
		state.processExitVerified = true
		return
	}
	if err := closeCS2ProcessByPIDFn(state.cs2PID); err != nil {
		state.closeErr = err
		if a.ctx != nil {
			wailsruntime.LogError(a.ctx, fmt.Sprintf("close cs2 process failed (pid=%d): %v", state.cs2PID, err))
		}
		return
	}
	state.processExitVerified = true
}

func (a *App) forceCloseCS2ProcessForTeardown(state *produceSessionRuntime) error {
	if state == nil {
		return nil
	}
	if state.pendingLaunch != nil {
		if err := state.pendingLaunch.stop(); err != nil {
			return err
		}
		state.pendingLaunch = nil
	}
	state.closeRequested = true
	state.gracefulExit = false
	// closeDone can also mean that the plugin acknowledged and queued quit.
	// Clear it until the PID closer verifies the process is actually gone.
	if !state.processExitVerified || state.closeErr != nil {
		state.closeDone = false
	}
	a.closeCS2ProcessByPID(state)
	return state.closeErr
}

// ---- file utility functions moved from produce_session.go ----

func copyFileWithReplace(src string, dst string) error {
	source := filepath.Clean(strings.TrimSpace(src))
	target := filepath.Clean(strings.TrimSpace(dst))
	if source == "" {
		return fmt.Errorf("源路径为空")
	}
	if target == "" {
		return fmt.Errorf("目标路径为空")
	}
	if samePath(source, target) {
		return nil
	}
	if _, err := os.Stat(source); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("源文件不存在: %s", source)
		}
		return fmt.Errorf("读取源文件失败: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return fmt.Errorf("创建目标目录失败: %w", err)
	}
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("覆盖目标文件失败: %w", err)
	}
	if err := copyFileStreamAtomic(source, target); err != nil {
		return fmt.Errorf("复制文件失败: %w", err)
	}
	return nil
}

func copyFileStreamAtomic(src string, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()
	info, err := sourceFile.Stat()
	if err != nil {
		return err
	}

	tmpFile, err := os.CreateTemp(filepath.Dir(dst), filepath.Base(dst)+".copy-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	writeOK := false
	defer func() {
		if !writeOK {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := io.Copy(tmpFile, sourceFile); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, info.Mode()); err != nil {
		return err
	}
	if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return err
	}
	writeOK = true
	return nil
}

func removeDirIfEmpty(path string) error {
	target := strings.TrimSpace(path)
	if target == "" {
		return nil
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(entries) > 0 {
		return nil
	}
	return os.Remove(target)
}
