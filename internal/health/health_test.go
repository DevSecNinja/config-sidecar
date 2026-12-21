package health

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReporter_StartsUnhealthy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "health")
	NewReporter(path)

	err := Check(path)
	if err == nil || !strings.Contains(err.Error(), "not watching") {
		t.Fatalf("Check() = %v, want an error about not watching", err)
	}
}

func TestReporter_HealthyWhileWatching(t *testing.T) {
	path := filepath.Join(t.TempDir(), "health")
	r := NewReporter(path)
	r.SetWatching(true)

	if err := Check(path); err != nil {
		t.Fatalf("Check() = %v, want nil", err)
	}

	r.SetWatching(false)
	if err := Check(path); err == nil {
		t.Fatal("Check() = nil after watching stopped, want an error")
	}
}

func TestReporter_WriteFailureMakesUnhealthy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "health")
	r := NewReporter(path)
	r.SetWatching(true)

	r.SetWriteResult(errors.New("permission denied"))
	err := Check(path)
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("Check() = %v, want the write error", err)
	}

	r.SetWriteResult(nil)
	if err := Check(path); err != nil {
		t.Fatalf("Check() = %v after a successful write, want nil", err)
	}
}

func TestReporter_LeavesNoTemporaryFiles(t *testing.T) {
	dir := t.TempDir()
	r := NewReporter(filepath.Join(dir, "health"))
	r.SetWatching(true)
	r.SetWriteResult(errors.New("boom"))
	r.SetWriteResult(nil)

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "health" {
		t.Fatalf("directory holds %v, want only the health file", entries)
	}
}

func TestReporter_NilIsNoOp(t *testing.T) {
	var r *Reporter
	r.SetWatching(true)
	r.SetWriteResult(errors.New("ignored"))
}

func TestCheck_MissingFile(t *testing.T) {
	if err := Check(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("Check() = nil for a missing file, want an error")
	}
}
