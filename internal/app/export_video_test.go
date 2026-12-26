package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConcurrentExportsNeverReplaceEachOther(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "clip.mp4")
	results := make(chan error, 2)
	for _, data := range []string{"A", "B"} {
		src := filepath.Join(t.TempDir(), "clip.mp4")
		if err := os.WriteFile(src, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
		go func() { results <- exportVideo(src, target) }()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	first := readFileString(t, target)
	second := readFileString(t, filepath.Join(dir, "clip_01.mp4"))
	if first+second != "AB" && first+second != "BA" {
		t.Fatalf("unexpected contents %q %q", first, second)
	}
}

func TestExportInvalidSourceLeavesExistingFileIntact(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "clip.mp4")
	src := filepath.Join(t.TempDir(), "clip.mp4")
	writeTestFile(t, target, 16)
	writeTestFile(t, src, 0)
	if err := exportVideo(src, target); err == nil {
		t.Fatal("expected empty source error")
	}
	if got := readFileString(t, target); len(got) != 16 {
		t.Fatal("target modified")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected artifacts: %v, %v", entries, err)
	}
}
