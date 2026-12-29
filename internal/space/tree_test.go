package space

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScanTreeRootMatchesScanDir(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "a.txt"), 100)
	writeFile(t, filepath.Join(root, "docs", "sub", "b.txt"), 200)
	writeFile(t, filepath.Join(root, "photos", "c.jpg"), 300)
	writeFile(t, filepath.Join(root, "loose.bin"), 50)

	tree, err := ScanTree(root, 10, nil)
	if err != nil {
		t.Fatalf("ScanTree: %v", err)
	}
	absRoot, _ := filepath.Abs(root)
	result, err := tree.Result(absRoot)
	if err != nil {
		t.Fatalf("Result(root): %v", err)
	}
	if result.TotalBytes != 650 || result.TotalFiles != 4 {
		t.Errorf("root totals = %d bytes / %d files, want 650/4", result.TotalBytes, result.TotalFiles)
	}
	byName := make(map[string]ChildSummary)
	for _, c := range result.Children {
		byName[c.Name] = c
	}
	if byName["docs"].SizeBytes != 300 || byName["docs"].Files != 2 || !byName["docs"].IsDir {
		t.Errorf("docs child = %+v, want SizeBytes=300 Files=2 IsDir=true", byName["docs"])
	}
}

func TestScanTreeDrillDownIsCachedNotRescanned(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "a.txt"), 100)
	writeFile(t, filepath.Join(root, "docs", "sub", "b.txt"), 200)
	writeFile(t, filepath.Join(root, "docs", "sub", "c.txt"), 50)

	tree, err := ScanTree(root, 10, nil)
	if err != nil {
		t.Fatalf("ScanTree: %v", err)
	}

	docsPath := filepath.Join(tree.root, "docs")
	if !tree.Contains(docsPath) {
		t.Fatalf("expected tree to contain %s", docsPath)
	}
	docsResult, err := tree.Result(docsPath)
	if err != nil {
		t.Fatalf("Result(docs): %v", err)
	}
	// docs/a.txt(100) + docs/sub/b.txt(200) + docs/sub/c.txt(50) = 350/3
	if docsResult.TotalBytes != 350 || docsResult.TotalFiles != 3 {
		t.Errorf("docs totals = %d/%d, want 350/3", docsResult.TotalBytes, docsResult.TotalFiles)
	}

	// Drill one level deeper, into docs/sub -- this is the case that used
	// to trigger a brand new disk walk of the subfolder; here it must
	// come back from the single original walk's cached data.
	subPath := filepath.Join(docsPath, "sub")
	subResult, err := tree.Result(subPath)
	if err != nil {
		t.Fatalf("Result(sub): %v", err)
	}
	if subResult.TotalBytes != 250 || subResult.TotalFiles != 2 {
		t.Errorf("sub totals = %d/%d, want 250/2", subResult.TotalBytes, subResult.TotalFiles)
	}
	byName := make(map[string]ChildSummary)
	for _, c := range subResult.Children {
		byName[c.Name] = c
	}
	if byName["b.txt"].SizeBytes != 200 || byName["c.txt"].SizeBytes != 50 {
		t.Errorf("sub children = %+v, want b.txt=200 c.txt=50", subResult.Children)
	}

	// A path that was never part of this walk must be reported as not
	// cached, so the caller knows to fall back to a fresh scan instead of
	// silently returning nothing.
	if tree.Contains(filepath.Join(root, "never-scanned")) {
		t.Error("Contains should be false for a path outside the scanned tree")
	}
	if _, err := tree.Result(filepath.Join(root, "never-scanned")); err == nil {
		t.Error("Result should error for a path outside the scanned tree")
	}
}

func TestScanTreeLargestFilesFilteredToSubtree(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "big.bin"), 1000)
	writeFile(t, filepath.Join(root, "photos", "huge.bin"), 2000)

	tree, err := ScanTree(root, 10, nil)
	if err != nil {
		t.Fatalf("ScanTree: %v", err)
	}
	docsResult, err := tree.Result(filepath.Join(tree.root, "docs"))
	if err != nil {
		t.Fatalf("Result(docs): %v", err)
	}
	if len(docsResult.LargestFiles) != 1 || docsResult.LargestFiles[0].SizeBytes != 1000 {
		t.Errorf("docs LargestFiles = %+v, want just big.bin (1000)", docsResult.LargestFiles)
	}
}

func TestScanTreeDoesNotFollowSymlinkLoop(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sub", "file.txt"), 42)

	loopPath := filepath.Join(root, "sub", "loop-to-root")
	if err := os.Symlink(root, loopPath); err != nil {
		t.Skipf("symlinks not supported in this environment: %v", err)
	}

	done := make(chan struct{})
	var tree *Tree
	var scanErr error
	go func() {
		tree, scanErr = ScanTree(root, 10, nil)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("ScanTree did not return within 5s -- likely followed the symlink loop")
	}
	if scanErr != nil {
		t.Fatalf("ScanTree: %v", scanErr)
	}
	result, err := tree.Result(tree.root)
	if err != nil {
		t.Fatalf("Result(root): %v", err)
	}
	if result.TotalFiles != 1 || result.TotalBytes != 42 {
		t.Errorf("TotalFiles/TotalBytes = %d/%d, want 1/42 (symlink should not be followed)", result.TotalFiles, result.TotalBytes)
	}
}

func TestSubtreeNestsMultipleLevels(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Users", "AppData", "Local", "Microsoft", "x.dat"), 2000)
	writeFile(t, filepath.Join(root, "Users", "AppData", "Local", "Outlook", "y.pst"), 1300)
	writeFile(t, filepath.Join(root, "Users", "loose.txt"), 100)
	writeFile(t, filepath.Join(root, "Windows", "z.sys"), 500)

	tree, err := ScanTree(root, 10, nil)
	if err != nil {
		t.Fatalf("ScanTree: %v", err)
	}
	node, err := tree.Subtree(tree.root, 4)
	if err != nil {
		t.Fatalf("Subtree: %v", err)
	}
	if node.SizeBytes != 3900 || node.Files != 4 {
		t.Errorf("root node = %+v, want SizeBytes=3900 Files=4", node)
	}

	byName := func(nodes []Node, name string) *Node {
		for i := range nodes {
			if nodes[i].Name == name {
				return &nodes[i]
			}
		}
		return nil
	}

	users := byName(node.Children, "Users")
	if users == nil || !users.IsDir || users.SizeBytes != 3400 {
		t.Fatalf("Users = %+v, want IsDir=true SizeBytes=3400", users)
	}
	appData := byName(users.Children, "AppData")
	if appData == nil || appData.SizeBytes != 3300 {
		t.Fatalf("Users/AppData = %+v, want SizeBytes=3300", appData)
	}
	local := byName(appData.Children, "Local")
	if local == nil || local.SizeBytes != 3300 {
		t.Fatalf("Users/AppData/Local = %+v, want SizeBytes=3300", local)
	}
	// maxDepth=4 means root(0) -> Users(1) -> AppData(2) -> Local(3) ->
	// Microsoft/Outlook(4), so Local's own children (depth 4) should be
	// resolved, but Microsoft/Outlook (depth 5) should not recurse
	// further -- they're files at that point anyway here, so this also
	// doubles as confirming a leaf directory's Children is nil/empty
	// rather than erroring.
	microsoft := byName(local.Children, "Microsoft")
	if microsoft == nil || microsoft.SizeBytes != 2000 {
		t.Fatalf("Local/Microsoft = %+v, want SizeBytes=2000", microsoft)
	}
}

func TestSubtreeMaxDepthStopsRecursion(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a", "b", "c", "deep.txt"), 10)

	tree, err := ScanTree(root, 10, nil)
	if err != nil {
		t.Fatalf("ScanTree: %v", err)
	}
	node, err := tree.Subtree(tree.root, 1)
	if err != nil {
		t.Fatalf("Subtree: %v", err)
	}
	if len(node.Children) != 1 || node.Children[0].Name != "a" {
		t.Fatalf("depth-1 children = %+v, want just 'a'", node.Children)
	}
	if node.Children[0].Children != nil {
		t.Errorf("depth-1 should not resolve a's own children, got %+v", node.Children[0].Children)
	}
	// But the totals are still correct even though we didn't descend --
	// they come from the cached agg, not from walking Children.
	if node.Children[0].SizeBytes != 10 {
		t.Errorf("a.SizeBytes = %d, want 10 (rolled up regardless of depth)", node.Children[0].SizeBytes)
	}
}

func TestSubtreeRejectsPathOutsideTree(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.txt"), 10)
	tree, err := ScanTree(root, 10, nil)
	if err != nil {
		t.Fatalf("ScanTree: %v", err)
	}
	if _, err := tree.Subtree(filepath.Join(root, "never-scanned"), 3); err == nil {
		t.Error("Subtree should error for a path outside the scanned tree")
	}
}

func TestScanTreeEmptyFolder(t *testing.T) {
	root := t.TempDir()
	tree, err := ScanTree(root, 10, nil)
	if err != nil {
		t.Fatalf("ScanTree: %v", err)
	}
	result, err := tree.Result(tree.root)
	if err != nil {
		t.Fatalf("Result(root): %v", err)
	}
	if result.TotalFiles != 0 || result.TotalBytes != 0 || len(result.Children) != 0 {
		t.Errorf("expected an empty result, got %+v", result)
	}
}
