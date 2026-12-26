package app

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
)

type OutputsStorageStats struct {
	OutputDir      string `json:"output_dir"`
	VideoCount     int    `json:"video_count"`
	TotalSizeBytes int64  `json:"total_size_bytes"`
}

type DemoStorageStats struct {
	DemoDir        string `json:"demo_dir"`
	DemoCount      int    `json:"demo_count"`
	TotalSizeBytes int64  `json:"total_size_bytes"`
}

func (a *App) GetOutputsStorageStats() (*OutputsStorageStats, error) {
	release, err := a.beginManagedFileUse()
	if err != nil {
		return nil, err
	}
	defer release()
	return a.outputsStorageStats()
}

func (a *App) ClearOutputsDirectory() (*OutputsStorageStats, error) {
	releaseClear, err := a.beginManagedDirectoryClear()
	if err != nil {
		return nil, err
	}
	defer releaseClear()

	outputDir := a.fixedRecordOutputDir()
	if err := clearManagedDirectory(outputDir, "输出目录"); err != nil {
		return nil, err
	}
	// File admission remains closed until both snapshots have been published.
	// Keep the runtime and environment epoch intact for the next teardown.
	a.produceStateMu.Lock()
	a.produceState.takeFiles = nil
	a.produceState.takeFileOrder = nil
	a.produceState.historyItems = nil
	a.produceState.historyOrder = nil
	a.produceState.historyKeyIndex = nil
	files := a.takeFileSnapshotLocked()
	history := a.produceHistorySnapshotLocked()
	a.produceStateMu.Unlock()
	a.emitTakeFilesSnapshot(files)
	a.emitProduceHistorySnapshot(history)
	return a.outputsStorageStats()
}

func (a *App) OpenOutputsDirectory() error {
	release, err := a.beginManagedFileUse()
	if err != nil {
		return err
	}
	defer release()
	outputDir := a.fixedRecordOutputDir()
	return openManagedDirectory(outputDir, "输出目录")
}

func (a *App) GetDemoStorageStats() (*DemoStorageStats, error) {
	release, err := a.beginManagedFileUse()
	if err != nil {
		return nil, err
	}
	defer release()
	return a.demoStorageStats()
}

func (a *App) ClearDemoDirectory() (*DemoStorageStats, error) {
	releaseClear, err := a.beginManagedDirectoryClear()
	if err != nil {
		return nil, err
	}
	defer releaseClear()

	demoDir := a.demoStorageDir()
	if err := clearManagedDirectory(demoDir, "Dem 目录"); err != nil {
		return nil, err
	}
	return a.demoStorageStats()
}

func (a *App) OpenDemoDirectory() error {
	release, err := a.beginManagedFileUse()
	if err != nil {
		return err
	}
	defer release()
	demoDir := a.demoStorageDir()
	return openManagedDirectory(demoDir, "Dem 目录")
}

func (a *App) outputsStorageStats() (*OutputsStorageStats, error) {
	outputDir := a.fixedRecordOutputDir()
	stats := &OutputsStorageStats{OutputDir: outputDir}
	if err := collectManagedDirectoryStats(outputDir, "输出目录", func(path string) {
		if isOutputVideoFile(path) {
			stats.VideoCount++
		}
	}, &stats.TotalSizeBytes); err != nil {
		return nil, err
	}
	return stats, nil
}

func (a *App) demoStorageStats() (*DemoStorageStats, error) {
	demoDir := a.demoStorageDir()
	stats := &DemoStorageStats{DemoDir: demoDir}
	if err := collectManagedDirectoryStats(demoDir, "Dem 目录", func(path string) {
		if isDemoFile(path) {
			stats.DemoCount++
		}
	}, &stats.TotalSizeBytes); err != nil {
		return nil, err
	}
	return stats, nil
}

func (a *App) demoStorageDir() string {
	return a.dataPath("demo")
}

// Keep enumeration and deletion bound to the directory we actually checked.
// Never follow a redirected demo/outputs directory, even for statistics.
func openStorageRoot(dir, label string) (*os.Root, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("创建%s失败: %w", label, err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, fmt.Errorf("检查%s失败: %w", label, err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || isStorageReparsePoint(info) {
		return nil, fmt.Errorf("%s必须是普通目录，不支持链接或重解析点: %s", label, dir)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("打开%s失败: %w", label, err)
	}
	opened, err := root.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		root.Close()
		return nil, fmt.Errorf("无法确认%s身份，请重试: %s", label, dir)
	}
	return root, nil
}

func clearManagedDirectory(dir string, label string) error {
	root, err := openStorageRoot(dir, label)
	if err != nil {
		return err
	}
	defer root.Close()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return fmt.Errorf("读取%s失败: %w", label, err)
	}
	for _, entry := range entries {
		if err := root.RemoveAll(entry.Name()); err != nil {
			return fmt.Errorf("清理%s失败: %w", label, err)
		}
	}
	return nil
}

// startDirectoryOpenFn launches the platform file-manager command. It is a
// package-level seam so tests can assert which directory would be opened
// without starting a real file manager.
var startDirectoryOpenFn = func(cmd *exec.Cmd) error { return cmd.Start() }

func openManagedDirectory(dir string, label string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建%s失败: %w", label, err)
	}

	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "windows":
		cmd = exec.Command("explorer.exe", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	if err := startDirectoryOpenFn(cmd); err != nil {
		return fmt.Errorf("打开%s失败: %w", label, err)
	}
	return nil
}

func collectManagedDirectoryStats(
	dir string,
	label string,
	countFile func(path string),
	totalSizeBytes *int64,
) error {
	root, err := openStorageRoot(dir, label)
	if err != nil {
		return err
	}
	defer root.Close()
	err = fs.WalkDir(root.FS(), ".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		*totalSizeBytes += info.Size()
		countFile(path)
		return nil
	})
	if err != nil {
		return fmt.Errorf("统计%s失败: %w", label, err)
	}
	return nil
}

func isOutputVideoFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp4", ".mov", ".mkv", ".avi":
		return true
	default:
		return false
	}
}

func isDemoFile(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".dem")
}
