// Package space answers "what's taking up space on this drive": a
// recursive scan that groups files by which immediate child of the
// scanned folder they fall under (so you get a WizTree/TreeSize-style
// top-level breakdown you can drill into), plus a running list of the
// largest individual files found anywhere in the subtree.
//
// This is a plain recursive directory walk, not an NTFS Master File Table
// reader (the trick WizTree uses for near-instant scans of huge drives).
// That's a deliberate v1 choice: a raw-MFT reader is a serious
// reverse-engineering undertaking in its own right, hard to get right
// without a real NTFS volume to test against, and a plain walk is already
// fast enough for the drives an on-site engineer actually deals with.
// Worth revisiting if multi-terabyte drives turn out to make the walk
// noticeably slow in practice.
package space

import (
	"container/heap"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// FileEntry is one file found during a scan.
type FileEntry struct {
	Path      string
	SizeBytes int64
}

// ChildSummary is the aggregate size of everything under one immediate
// child of the scanned root -- either a subfolder (summed recursively) or
// a loose file sitting directly in the root.
type ChildSummary struct {
	Name      string
	Path      string // full path, so the UI can re-scan this as a new root to drill down
	SizeBytes int64
	Files     int
	IsDir     bool // false for a loose file sitting directly in the scanned root
}

// ScanResult is the outcome of scanning one folder.
type ScanResult struct {
	Root         string
	TotalBytes   int64
	TotalFiles   int
	SkippedPaths int            // entries that couldn't be read (permissions, etc.) -- not fatal, just excluded
	Children     []ChildSummary // sorted largest first
	LargestFiles []FileEntry    // sorted largest first, length <= the topN requested
}

// ProgressFunc is called periodically during a scan with the running
// totals so far.
type ProgressFunc func(filesScanned int, bytesScanned int64)

// progressInterval is how often (in files) ScanDir calls back into
// ProgressFunc -- frequent enough to feel live, infrequent enough not to
// flood a UI thread marshalling every call onto itself during a scan of a
// folder with hundreds of thousands of files.
const progressInterval = 500

// ScanDir walks root recursively, returning a size breakdown by immediate
// child plus the topN largest files found anywhere in the subtree.
// Symlinks and other reparse points are never followed into -- just
// recorded as whatever size the link itself reports -- which avoids
// double-counting or hanging on a link that loops back on an ancestor
// directory (a real possibility, not just a theoretical one, with the
// junction points Windows itself creates in some system folders).
// Entries that fail to read (permission denied, a file that vanishes
// mid-scan) are skipped and counted in SkippedPaths rather than aborting
// the whole scan.
func ScanDir(root string, topN int, progress ProgressFunc) (*ScanResult, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}

	result := &ScanResult{Root: absRoot}
	children := make(map[string]*ChildSummary)
	largest := newLargestFilesHeap(topN)

	walkErr := filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			result.SkippedPaths++
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			// Never follow a symlink/junction -- the classic way a
			// recursive scan ends up in an infinite loop, or double-counts
			// something already reached by a normal path.
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil // record nothing for the link itself; not worth the complexity of its own size
		}
		if d.IsDir() {
			return nil // directories contribute no size of their own; only the files under them do
		}

		info, err := d.Info()
		if err != nil {
			result.SkippedPaths++
			return nil
		}
		size := info.Size()

		result.TotalBytes += size
		result.TotalFiles++
		if progress != nil && result.TotalFiles%progressInterval == 0 {
			progress(result.TotalFiles, result.TotalBytes)
		}

		bucket := childBucketName(absRoot, path)
		if bucket != "" {
			cs, ok := children[bucket]
			if !ok {
				cs = &ChildSummary{Name: bucket, Path: filepath.Join(absRoot, bucket)}
				children[bucket] = cs
			}
			cs.SizeBytes += size
			cs.Files++
		}

		largest.consider(FileEntry{Path: path, SizeBytes: size})
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}

	if progress != nil {
		progress(result.TotalFiles, result.TotalBytes)
	}

	for _, cs := range children {
		if fi, err := os.Stat(cs.Path); err == nil {
			cs.IsDir = fi.IsDir()
		}
		result.Children = append(result.Children, *cs)
	}
	sort.Slice(result.Children, func(i, j int) bool {
		return result.Children[i].SizeBytes > result.Children[j].SizeBytes
	})

	result.LargestFiles = largest.sortedDescending()
	return result, nil
}

// childBucketName returns the name of the immediate child of root that
// path falls under -- a subfolder name for anything nested, or the file's
// own name for a file sitting directly in root. Returns "" for root
// itself.
func childBucketName(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." {
		return ""
	}
	rel = filepath.ToSlash(rel)
	if i := strings.IndexByte(rel, '/'); i >= 0 {
		return rel[:i]
	}
	return rel
}

// largestFilesHeap keeps only the N largest files seen, using a min-heap
// bounded to size N so that tracking the largest files in a tree of
// millions of entries costs O(log N) per file rather than sorting
// everything at the end.
type largestFilesHeap struct {
	cap   int
	items []FileEntry
}

func newLargestFilesHeap(capN int) *largestFilesHeap {
	if capN <= 0 {
		capN = 1
	}
	return &largestFilesHeap{cap: capN}
}

func (h *largestFilesHeap) consider(f FileEntry) {
	if len(h.items) < h.cap {
		heap.Push((*fileEntryHeap)(&h.items), f)
		return
	}
	if len(h.items) > 0 && f.SizeBytes > h.items[0].SizeBytes {
		heap.Pop((*fileEntryHeap)(&h.items))
		heap.Push((*fileEntryHeap)(&h.items), f)
	}
}

func (h *largestFilesHeap) sortedDescending() []FileEntry {
	out := make([]FileEntry, len(h.items))
	copy(out, h.items)
	sort.Slice(out, func(i, j int) bool { return out[i].SizeBytes > out[j].SizeBytes })
	return out
}

// fileEntryHeap implements container/heap.Interface as a min-heap by size.
type fileEntryHeap []FileEntry

func (h fileEntryHeap) Len() int            { return len(h) }
func (h fileEntryHeap) Less(i, j int) bool  { return h[i].SizeBytes < h[j].SizeBytes }
func (h fileEntryHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *fileEntryHeap) Push(x interface{}) { *h = append(*h, x.(FileEntry)) }
func (h *fileEntryHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// ListVolumeRoots is implemented per-platform (Windows: drive letters;
// everything else: just "/", for test/dev purposes on this sandbox).
func ListVolumeRoots() ([]string, error) {
	return listVolumeRoots()
}

// VolumeSpace is the total/free space of the volume a path lives on --
// the whole disk's numbers (what the OS reports for that volume), not
// anything derived from a scan of it. A scan's own totals can be less
// than "used" for several reasons (permission-denied items skipped,
// files that changed between the scan and now, space the filesystem
// itself has reserved) -- this is the actual, current, OS-reported
// figure, the same one a WizTree-style "Total/Used/Free" header shows.
type VolumeSpace struct {
	TotalBytes int64
	FreeBytes  int64
}

// GetVolumeSpace is implemented per-platform (Windows: GetDiskFreeSpaceEx;
// everything else: an error, since the only place this ships is Windows).
// path does not need to be a volume root -- any path on the volume works.
func GetVolumeSpace(path string) (VolumeSpace, error) {
	return getVolumeSpace(path)
}
