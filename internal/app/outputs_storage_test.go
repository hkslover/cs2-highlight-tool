package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestOutputsStorageStatsCountsVideosAndAllFileBytes(t *testing.T) {
	dataDir := t.TempDir()
	app := &App{exeDir: t.TempDir(), dataDir: dataDir}
	outputsDir := filepath.Join(dataDir, "outputs")
	writeTestFile(t, filepath.Join(outputsDir, "clip_a.mp4"), 10)
	writeTestFile(t, filepath.Join(outputsDir, "clip_b.MKV"), 20)
	writeTestFile(t, filepath.Join(outputsDir, "session", "take.wav"), 30)
	writeTestFile(t, filepath.Join(outputsDir, "session", "clip_c.mov"), 40)

	stats, err := app.GetOutputsStorageStats()
	if err != nil {
		t.Fatalf("GetOutputsStorageStats: %v", err)
	}

	if stats.OutputDir != outputsDir {
		t.Fatalf("OutputDir=%q want %q", stats.OutputDir, outputsDir)
	}
	if stats.VideoCount != 3 {
		t.Fatalf("VideoCount=%d want 3", stats.VideoCount)
	}
	if stats.TotalSizeBytes != 100 {
		t.Fatalf("TotalSizeBytes=%d want 100", stats.TotalSizeBytes)
	}
}

func TestClearOutputsDirectoryRemovesChildrenAndKeepsDirectory(t *testing.T) {
	dataDir := t.TempDir()
	app := &App{exeDir: t.TempDir(), dataDir: dataDir}
	outputsDir := filepath.Join(dataDir, "outputs")
	writeTestFile(t, filepath.Join(outputsDir, "clip_a.mp4"), 10)
	writeTestFile(t, filepath.Join(outputsDir, "batch", "clip_b.mp4"), 20)

	stats, err := app.ClearOutputsDirectory()
	if err != nil {
		t.Fatalf("ClearOutputsDirectory: %v", err)
	}

	if stats.OutputDir != outputsDir {
		t.Fatalf("OutputDir=%q want %q", stats.OutputDir, outputsDir)
	}
	if stats.VideoCount != 0 || stats.TotalSizeBytes != 0 {
		t.Fatalf("stats after clear mismatch: %+v", stats)
	}
	if info, err := os.Stat(outputsDir); err != nil {
		t.Fatalf("outputs directory should remain: %v", err)
	} else if !info.IsDir() {
		t.Fatalf("outputs path should be directory")
	}
	entries, err := os.ReadDir(outputsDir)
	if err != nil {
		t.Fatalf("ReadDir outputs: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("outputs directory should be empty, got %d entries", len(entries))
	}
}

func TestDemoStorageStatsCountsDemosAndAllFileBytes(t *testing.T) {
	dataDir := t.TempDir()
	app := &App{exeDir: t.TempDir(), dataDir: dataDir}
	demoDir := filepath.Join(dataDir, "demo")
	writeTestFile(t, filepath.Join(demoDir, "raw", "match_a.dem"), 10)
	writeTestFile(t, filepath.Join(demoDir, "wanmei", "match_b", "match_b.DEM"), 20)
	writeTestFile(t, filepath.Join(demoDir, "5e", "match_c", "notes.txt"), 30)
	writeTestFile(t, filepath.Join(demoDir, "5e", "match_c", "match_c.dem"), 40)

	stats, err := app.GetDemoStorageStats()
	if err != nil {
		t.Fatalf("GetDemoStorageStats: %v", err)
	}

	if stats.DemoDir != demoDir {
		t.Fatalf("DemoDir=%q want %q", stats.DemoDir, demoDir)
	}
	if stats.DemoCount != 3 {
		t.Fatalf("DemoCount=%d want 3", stats.DemoCount)
	}
	if stats.TotalSizeBytes != 100 {
		t.Fatalf("TotalSizeBytes=%d want 100", stats.TotalSizeBytes)
	}
}

func TestClearDemoDirectoryRemovesChildrenAndKeepsDirectory(t *testing.T) {
	dataDir := t.TempDir()
	app := &App{exeDir: t.TempDir(), dataDir: dataDir}
	demoDir := filepath.Join(dataDir, "demo")
	writeTestFile(t, filepath.Join(demoDir, "raw", "match_a.dem"), 10)
	writeTestFile(t, filepath.Join(demoDir, "wanmei", "match_b", "match_b.dem"), 20)

	stats, err := app.ClearDemoDirectory()
	if err != nil {
		t.Fatalf("ClearDemoDirectory: %v", err)
	}

	if stats.DemoDir != demoDir {
		t.Fatalf("DemoDir=%q want %q", stats.DemoDir, demoDir)
	}
	if stats.DemoCount != 0 || stats.TotalSizeBytes != 0 {
		t.Fatalf("stats after clear mismatch: %+v", stats)
	}
	if info, err := os.Stat(demoDir); err != nil {
		t.Fatalf("demo directory should remain: %v", err)
	} else if !info.IsDir() {
		t.Fatalf("demo path should be directory")
	}
	entries, err := os.ReadDir(demoDir)
	if err != nil {
		t.Fatalf("ReadDir demo: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("demo directory should be empty, got %d entries", len(entries))
	}
}

func writeTestFile(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func TestStorageRejectsRedirectedRoots(t *testing.T) {
	for _, name := range []string{"outputs", "demo"} {
		t.Run(name, func(t *testing.T) {
			a := &App{dataDir: t.TempDir()}
			outside := t.TempDir()
			sentinel := filepath.Join(outside, "unrelated.mp4")
			writeTestFile(t, sentinel, 10)
			link := filepath.Join(a.dataDir, name)
			if runtime.GOOS == "windows" {
				if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, outside).CombinedOutput(); err != nil {
					t.Fatalf("junction: %s: %v", out, err)
				}
			} else if err := os.Symlink(outside, link); err != nil {
				t.Fatal(err)
			}
			var statsErr, clearErr error
			if name == "demo" {
				_, statsErr = a.GetDemoStorageStats()
				_, clearErr = a.ClearDemoDirectory()
			} else {
				_, statsErr = a.GetOutputsStorageStats()
				_, clearErr = a.ClearOutputsDirectory()
			}
			if statsErr == nil || clearErr == nil {
				t.Errorf("stats=%v clear=%v", statsErr, clearErr)
			}
			if _, err := os.Stat(sentinel); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestClearOutputsResetsTakeFilesAndHistoryWithoutResettingEnvironment(t *testing.T) {
	a := &App{dataDir: t.TempDir()}
	a.produceState.envEpoch = 42
	a.resetProduceTakeFiles(nil)
	path := filepath.Join(a.dataDir, "outputs", "clip.mp4")
	writeTestFile(t, path, 10)
	a.appendProduceHistoryItem("recording", ProduceHistoryItem{VideoPath: path})
	a.appendProduceHistoryItem("edited#1", ProduceHistoryItem{HistoryType: produceHistoryTypeEdited, VideoPath: path})
	a.updateTakeFileEntry(ProduceTakePlan{DemoPath: "demo.dem", TakeIndex: 1, View: "killer"}, func(f *ProduceTakeFile) { f.Status = "completed"; f.VideoPath = path })
	if len(a.getProduceHistoryKeySet()) != 1 || len(a.GetProduceTakeFiles().Items) != 1 {
		t.Fatal("invalid fixture")
	}
	if _, err := a.ClearOutputsDirectory(); err != nil {
		t.Fatal(err)
	}
	if len(a.GetProduceHistorySnapshot().Items) != 0 || len(a.GetProduceTakeFiles().Items) != 0 || len(a.produceState.historyKeyIndex) != 0 {
		t.Fatal("stale recording state")
	}
	if a.produceState.envEpoch != 42 {
		t.Fatal("cleanup reset environment")
	}
	writeTestFile(t, path, 10)
	if len(a.getProduceHistoryKeySet()) != 0 {
		t.Fatal("a reused filename revived a deleted recording")
	}
}

func TestRecordingHistoryNeedsExistingNonemptyVideo(t *testing.T) {
	a := &App{dataDir: t.TempDir()}
	path := filepath.Join(a.dataDir, "outputs", "clip.mp4")
	a.appendProduceHistoryItem("recording", ProduceHistoryItem{VideoPath: path})
	for _, size := range []int{10, 0, -1} {
		if size < 0 {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		} else {
			writeTestFile(t, path, size)
		}
		if _, ok := a.getProduceHistoryKeySet()["recording"]; ok != (size > 0) {
			t.Errorf("size %d: skip=%t", size, ok)
		}
	}
	if err := os.Mkdir(path, 0755); err != nil {
		t.Fatal(err)
	}
	if len(a.getProduceHistoryKeySet()) != 0 {
		t.Fatal("directory counted as video")
	}
}

func TestRejectedOutputCleanupPreservesHistory(t *testing.T) {
	a := &App{dataDir: t.TempDir()}
	path := filepath.Join(a.dataDir, "outputs", "keep.mp4")
	writeTestFile(t, path, 10)
	a.appendProduceHistoryItem("recording", ProduceHistoryItem{VideoPath: path})
	release, err := a.beginManagedFileUse()
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if _, err := a.ClearOutputsDirectory(); err == nil {
		t.Fatal("busy cleanup succeeded")
	}
	if len(a.GetProduceHistorySnapshot().Items) != 1 || len(a.getProduceHistoryKeySet()) != 1 {
		t.Fatal("rejected cleanup discarded history")
	}
}
