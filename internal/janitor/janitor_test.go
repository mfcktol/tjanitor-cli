package janitor

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}

func mustAge(t *testing.T, path string, when time.Time) {
	t.Helper()
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatalf("chtimes %s: %v", path, err)
	}
}

func TestScanFindsOldDirectories(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)
	old := filepath.Join(root, "old-cache")
	fresh := filepath.Join(root, "fresh-cache")
	mustMkdir(t, old)
	mustMkdir(t, fresh)
	if err := os.WriteFile(filepath.Join(old, "entry"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustAge(t, old, now.Add(-48*time.Hour))
	mustAge(t, fresh, now.Add(-1*time.Hour))

	got, err := Scan(root, 24*time.Hour, now)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d candidates, want 1", len(got))
	}
	if got[0].Path != old {
		t.Fatalf("got %s, want %s", got[0].Path, old)
	}
}

func TestScanSkipsFilesAndSymlinks(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)
	oldDir := filepath.Join(root, "old-dir")
	mustMkdir(t, oldDir)
	mustAge(t, oldDir, now.Add(-72*time.Hour))

	oldFile := filepath.Join(root, "old-file")
	if err := os.WriteFile(oldFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustAge(t, oldFile, now.Add(-72*time.Hour))

	link := filepath.Join(root, "old-link")
	if err := os.Symlink(oldDir, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	got, err := Scan(root, 24*time.Hour, now)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(got) != 1 || got[0].Path != oldDir {
		t.Fatalf("got %#v, want only %s", got, oldDir)
	}
}

func TestExecuteDryRunKeepsTree(t *testing.T) {
	root := t.TempDir()
	oldDir := filepath.Join(root, "old-dir")
	mustMkdir(t, oldDir)

	removed, err := Execute([]Candidate{{Path: oldDir, ModTime: time.Now()}}, true)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(removed) != 1 {
		t.Fatalf("got %d removed, want 1", len(removed))
	}
	if _, err := os.Stat(oldDir); err != nil {
		t.Fatalf("dry run removed directory: %v", err)
	}
}

func TestExecuteRemovesCandidates(t *testing.T) {
	root := t.TempDir()
	oldDir := filepath.Join(root, "old-dir")
	mustMkdir(t, oldDir)

	removed, err := Execute([]Candidate{{Path: oldDir, ModTime: time.Now()}}, false)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(removed) != 1 {
		t.Fatalf("got %d removed, want 1", len(removed))
	}
	if _, err := os.Stat(oldDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("directory still exists: %v", err)
	}
}

func TestScanRejectsRoot(t *testing.T) {
	_, err := Scan(string(filepath.Separator), time.Hour, time.Now())
	if !errors.Is(err, ErrUnsafeRoot) {
		t.Fatalf("got %v, want ErrUnsafeRoot", err)
	}
}

func TestScanRejectsNonPositiveTTL(t *testing.T) {
	_, err := Scan(t.TempDir(), 0, time.Now())
	if err == nil {
		t.Fatal("expected an error for zero ttl")
	}
}
