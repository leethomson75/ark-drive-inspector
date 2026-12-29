package space

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFile(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%s): %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatalf("WriteFile(%s): %v", path, err)
	}
}

func TestScanDirAggregatesByImmediateChild(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "a.txt"), 100)
	writeFile(t, filepath.Join(root, "docs", "sub", "b.txt"), 200)
	writeFile(t, filepath.Join(root, "photos", "c.jpg"), 300)
	writeFile(t, filepath.Join(root, "loose.bin"), 50)

	result, err := ScanDir(root, 10, nil)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if result.TotalBytes != 650 {
		t.Errorf("TotalBytes = %d, want 650", result.TotalBytes)
	}
	if result.TotalFiles != 4 {
		t.Errorf("TotalFiles = %d, want 4", result.TotalFiles)
	}

	byName := make(map[string]ChildSummary)
	for _, c := range result.Children {
		byName[c.Name] = c
	}
	if byName["docs"].SizeBytes != 300 || byName["docs"].Files != 2 || !byName["docs"].IsDir {
		t.Errorf("docs child = %+v, want SizeBytes=300 Files=2 IsDir=true", byName["docs"])
	}
	if byName["photos"].SizeBytes != 300 || byName["photos"].Files != 1 || !byName["photos"].IsDir {
		t.Errorf("photos child = %+v, want SizeBytes=300 Files=1 IsDir=true", byName["photos"])
	}
	if byName["loose.bin"].SizeBytes != 50 || byName["loose.bin"].Files != 1 || byName["loose.bin"].IsDir {
		t.Errorf("loose.bin child = %+v, want SizeBytes=50 Files=1 IsDir=false", byName["loose.bin"])
	}

	// Children should be sorted largest-first; docs and photos tie at 300,
	// but both must outrank loose.bin (50).
	if len(result.Children) != 3 {
		t.Fatalf("got %d children, want 3: %+v", len(result.Children), result.Children)
	}
	if result.Children[2].Name != "loose.bin" {
		t.Errorf("expected loose.bin last (smallest), got %+v", result.Children)
	}
}

func TestScanDirLargestFiles(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "small.bin"), 10)
	writeFile(t, filepath.Join(root, "medium.bin"), 500)
	writeFile(t, filepath.Join(root, "huge.bin"), 1000)

	result, err := ScanDir(root, 2, nil)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(result.LargestFiles) != 2 {
		t.Fatalf("got %d largest files, want 2 (topN): %+v", len(result.LargestFiles), result.LargestFiles)
	}
	if result.LargestFiles[0].SizeBytes != 1000 {
		t.Errorf("LargestFiles[0].SizeBytes = %d, want 1000", result.LargestFiles[0].SizeBytes)
	}
	if result.LargestFiles[1].SizeBytes != 500 {
		t.Errorf("LargestFiles[1].SizeBytes = %d, want 500", result.LargestFiles[1].SizeBytes)
	}
}

func TestScanDirDoesNotFollowSymlinkLoop(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sub", "file.txt"), 42)

	loopPath := filepath.Join(root, "sub", "loop-to-root")
	if err := os.Symlink(root, loopPath); err != nil {
		t.Skipf("symlinks not supported in this environment: %v", err)
	}

	done := make(chan struct{})
	var result *ScanResult
	var scanErr error
	go func() {
		result, scanErr = ScanDir(root, 10, nil)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("ScanDir did not return within 5s -- likely followed the symlink loop")
	}

	if scanErr != nil {
		t.Fatalf("ScanDir: %v", scanErr)
	}
	// Only file.txt should be counted -- the symlink back to root must not
	// have been descended into (which would double-count file.txt, or loop
	// forever).
	if result.TotalFiles != 1 || result.TotalBytes != 42 {
		t.Errorf("TotalFiles/TotalBytes = %d/%d, want 1/42 (symlink should not be followed)", result.TotalFiles, result.TotalBytes)
	}
}

func TestScanDirEmptyFolder(t *testing.T) {
	root := t.TempDir()
	result, err := ScanDir(root, 10, nil)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if result.TotalFiles != 0 || result.TotalBytes != 0 || len(result.Children) != 0 {
		t.Errorf("expected an empty result, got %+v", result)
	}
}

func TestScanDirProgressCallback(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 3; i++ {
		writeFile(t, filepath.Join(root, "f"+string(rune('a'+i))+".bin"), 10)
	}
	var lastFiles int
	var lastBytes int64
	_, err := ScanDir(root, 10, func(files int, bytes int64) {
		lastFiles, lastBytes = files, bytes
	})
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	// progressInterval is 500, far more than our 3 files, so the only call
	// we're guaranteed is the final one after the walk completes.
	if lastFiles != 3 || lastBytes != 30 {
		t.Errorf("final progress callback = (%d, %d), want (3, 30)", lastFiles, lastBytes)
	}
}
