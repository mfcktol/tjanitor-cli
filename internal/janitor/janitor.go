package janitor

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

var (
	// ErrInvalidRoot reports a root that is missing or not a directory.
	ErrInvalidRoot = errors.New("root must be an existing directory")
	// ErrUnsafeRoot reports a root that would target the filesystem itself.
	ErrUnsafeRoot = errors.New("refusing to use filesystem root")
)

// Candidate is a stale child directory discovered below a scan root.
type Candidate struct {
	Path    string
	ModTime time.Time
}

// Scan returns direct child directories of root whose modification time is
// older than ttl. Files, symlinks, and fresh directories are ignored.
func Scan(root string, ttl time.Duration, now time.Time) ([]Candidate, error) {
	if ttl <= 0 {
		return nil, fmt.Errorf("ttl must be positive")
	}

	info, err := os.Lstat(root)
	if err != nil {
		return nil, fmt.Errorf("inspect root: %w", err)
	}
	if !info.IsDir() {
		return nil, ErrInvalidRoot
	}

	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve root: %w", err)
	}
	clean := filepath.Clean(abs)
	if clean == string(filepath.Separator) {
		return nil, ErrUnsafeRoot
	}

	entries, err := os.ReadDir(clean)
	if err != nil {
		return nil, fmt.Errorf("read root: %w", err)
	}

	cutoff := now.Add(-ttl)
	candidates := make([]Candidate, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}

		path := filepath.Join(clean, entry.Name())
		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("inspect %s: %w", path, err)
		}
		if !info.IsDir() {
			continue
		}
		if info.ModTime().Before(cutoff) {
			candidates = append(candidates, Candidate{Path: path, ModTime: info.ModTime()})
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].ModTime.Equal(candidates[j].ModTime) {
			return candidates[i].Path < candidates[j].Path
		}
		return candidates[i].ModTime.Before(candidates[j].ModTime)
	})
	return candidates, nil
}

// Execute removes the supplied candidates. In dry-run mode it reports what
// would be removed without deleting anything. Missing paths are ignored.
func Execute(candidates []Candidate, dryRun bool) ([]Candidate, error) {
	removed := make([]Candidate, 0, len(candidates))
	for _, candidate := range candidates {
		clean := filepath.Clean(candidate.Path)
		if clean == "." || clean == string(filepath.Separator) {
			return removed, ErrUnsafeRoot
		}

		info, err := os.Lstat(clean)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return removed, fmt.Errorf("inspect %s: %w", clean, err)
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			continue
		}

		if !dryRun {
			if err := os.RemoveAll(clean); err != nil {
				return removed, fmt.Errorf("remove %s: %w", clean, err)
			}
		}
		removed = append(removed, Candidate{Path: clean, ModTime: candidate.ModTime})
	}
	return removed, nil
}
