package space

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

// Tree holds a full per-directory rollup built from a single recursive
// walk of root: the recursive size/file count of every directory
// encountered, not just root's immediate children. That means drilling
// into any subfolder found during that walk (via Result) is an instant
// in-memory lookup rather than a second disk walk -- the fix for the
// Space tab re-scanning the whole subtree from disk every time a folder
// row is clicked, which is both slow and redundant: the original scan
// already visited every file under that subfolder once.
type Tree struct {
	root         string
	agg          map[string]*nodeAgg // path -> recursive {size,files}; files get {ownSize,1}
	children     map[string][]string // dir path -> immediate child paths (files and subfolders)
	isDir        map[string]bool
	largest      *largestFilesHeap // global top-N across the whole tree
	totalBytes   int64
	totalFiles   int
	skippedPaths int
}

type nodeAgg struct {
	SizeBytes int64
	Files     int
}

// ScanTree walks root recursively exactly once, the same symlink/error
// handling as ScanDir, but records enough to answer Result for any
// directory found along the way without walking the disk again.
func ScanTree(root string, topN int, progress ProgressFunc) (*Tree, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}

	t := &Tree{
		root:     absRoot,
		agg:      make(map[string]*nodeAgg),
		children: make(map[string][]string),
		isDir:    make(map[string]bool),
		largest:  newLargestFilesHeap(topN),
	}
	t.agg[absRoot] = &nodeAgg{}
	t.isDir[absRoot] = true

	walkErr := filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			t.skippedPaths++
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if path == absRoot {
			return nil // root's own agg entry already created above
		}
		if d.Type()&fs.ModeSymlink != 0 {
			// Never follow a symlink/junction into itself -- the classic
			// way a recursive scan loops forever or double-counts
			// something already reached by a normal path. Still record
			// it as a (zero-size) entry so it shows up in its parent's
			// child list.
			t.recordChild(path, d.IsDir())
			if d.IsDir() {
				t.agg[path] = &nodeAgg{}
				return filepath.SkipDir
			}
			t.agg[path] = &nodeAgg{Files: 1}
			return nil
		}

		t.recordChild(path, d.IsDir())

		if d.IsDir() {
			if _, ok := t.agg[path]; !ok {
				t.agg[path] = &nodeAgg{}
			}
			return nil // a directory's own size comes from the files rolled up into it, not from itself
		}

		info, err := d.Info()
		if err != nil {
			t.skippedPaths++
			return nil
		}
		size := info.Size()
		t.agg[path] = &nodeAgg{SizeBytes: size, Files: 1}

		t.totalBytes += size
		t.totalFiles++
		if progress != nil && t.totalFiles%progressInterval == 0 {
			progress(t.totalFiles, t.totalBytes)
		}

		// Roll this file's size up into every ancestor directory between
		// its parent and root, inclusive -- this is what makes Result
		// instant for any directory later: by the time the walk
		// finishes, every directory's agg entry already holds its full
		// recursive total.
		for anc := filepath.Dir(path); ; anc = filepath.Dir(anc) {
			a, ok := t.agg[anc]
			if !ok {
				a = &nodeAgg{}
				t.agg[anc] = a
			}
			a.SizeBytes += size
			a.Files++
			if anc == absRoot {
				break
			}
			parent := filepath.Dir(anc)
			if parent == anc {
				break // reached a filesystem root defensively; shouldn't happen since absRoot bounds the walk
			}
		}

		t.largest.consider(FileEntry{Path: path, SizeBytes: size})
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	if progress != nil {
		progress(t.totalFiles, t.totalBytes)
	}
	return t, nil
}

func (t *Tree) recordChild(path string, isDir bool) {
	t.isDir[path] = isDir
	parent := filepath.Dir(path)
	t.children[parent] = append(t.children[parent], path)
}

// Root returns the absolute path this Tree was built from.
func (t *Tree) Root() string {
	return t.root
}

// Contains reports whether path is root itself or a path Result can
// answer instantly -- i.e. it was reached during the walk that built
// this Tree.
func (t *Tree) Contains(path string) bool {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	_, ok := t.agg[absPath]
	return ok && t.isDir[absPath] || absPath == t.root
}

// Result builds a ScanResult for path -- root itself, or any directory
// found during the walk that built this Tree -- entirely from cached
// data, with no disk access.
func (t *Tree) Result(path string) (*ScanResult, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if !t.Contains(absPath) {
		return nil, fmt.Errorf("%s was not part of the scanned tree", absPath)
	}

	result := &ScanResult{Root: absPath}
	if absPath == t.root {
		result.TotalBytes = t.totalBytes
		result.TotalFiles = t.totalFiles
		result.SkippedPaths = t.skippedPaths
	} else if a, ok := t.agg[absPath]; ok {
		result.TotalBytes = a.SizeBytes
		result.TotalFiles = a.Files
	}

	for _, childPath := range t.children[absPath] {
		cs := ChildSummary{
			Name:  filepath.Base(childPath),
			Path:  childPath,
			IsDir: t.isDir[childPath],
		}
		if a, ok := t.agg[childPath]; ok {
			cs.SizeBytes = a.SizeBytes
			cs.Files = a.Files
		}
		result.Children = append(result.Children, cs)
	}
	sort.Slice(result.Children, func(i, j int) bool {
		return result.Children[i].SizeBytes > result.Children[j].SizeBytes
	})

	// The "largest files" list is the global top-N found anywhere in the
	// original scan, filtered down to the ones that actually live under
	// this subfolder. This is deliberately an approximation when
	// drilling into a small subfolder: if nothing under it was big
	// enough to make the global top-N, this comes back empty rather than
	// finding that subfolder's own largest files -- the tradeoff that
	// makes drill-down free of a second disk walk. Good enough for "what
	// is eating my disk" at the folder a person actually drilled into;
	// a folder worth a closer look can always be Scanned directly.
	prefix := absPath + string(filepath.Separator)
	for _, f := range t.largest.sortedDescending() {
		if f.Path == absPath || strings.HasPrefix(f.Path, prefix) {
			result.LargestFiles = append(result.LargestFiles, f)
		}
	}

	return result, nil
}

// Node is one entry in a nested, in-memory view of a cached subtree: a
// directory or file with its own immediate children already resolved,
// recursively, down to however many levels were requested. Unlike
// Result, which always returns exactly one level, Subtree can return
// several at once -- for a multi-level treemap that shows nested
// folders rather than just the one being viewed.
type Node struct {
	Name      string
	Path      string
	SizeBytes int64
	Files     int
	IsDir     bool
	Children  []Node // nil for a file, or for a directory once maxDepth is reached
}

// Subtree builds a nested view of root's contents down to maxDepth
// levels deep (root's immediate children are depth 1), entirely from
// the cached tree -- no disk access, same as Result. maxDepth < 1 is
// treated as 1.
func (t *Tree) Subtree(root string, maxDepth int) (*Node, error) {
	absPath, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if !t.Contains(absPath) {
		return nil, fmt.Errorf("%s was not part of the scanned tree", absPath)
	}
	if maxDepth < 1 {
		maxDepth = 1
	}

	node := &Node{Name: filepath.Base(absPath), Path: absPath, IsDir: true}
	if absPath == t.root {
		node.SizeBytes = t.totalBytes
		node.Files = t.totalFiles
	} else if a, ok := t.agg[absPath]; ok {
		node.SizeBytes = a.SizeBytes
		node.Files = a.Files
	}
	t.buildChildren(node, maxDepth)
	return node, nil
}

func (t *Tree) buildChildren(node *Node, depthLeft int) {
	if depthLeft <= 0 {
		return
	}
	for _, childPath := range t.children[node.Path] {
		child := Node{
			Name:  filepath.Base(childPath),
			Path:  childPath,
			IsDir: t.isDir[childPath],
		}
		if a, ok := t.agg[childPath]; ok {
			child.SizeBytes = a.SizeBytes
			child.Files = a.Files
		}
		if child.IsDir {
			t.buildChildren(&child, depthLeft-1)
		}
		node.Children = append(node.Children, child)
	}
	sort.Slice(node.Children, func(i, j int) bool {
		return node.Children[i].SizeBytes > node.Children[j].SizeBytes
	})
}
