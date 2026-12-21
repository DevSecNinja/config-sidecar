// Package health shares the sidecar's health between the running process and
// the `config-sidecar healthcheck` probe through a small state file.
//
// The running sidecar is healthy once it has written its output, while it
// watches for changes and its last output write succeeded. Liveness of the process itself is already covered
// by the container runtime, so the file records only those two conditions.
// It has no timestamp: an idle sidecar legitimately writes nothing for hours.
package health

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// DefaultFile is where the sidecar writes its health state by default.
const DefaultFile = "/tmp/config-sidecar.health"

const healthyLine = "ok"

// errNoWriteYet keeps a new Reporter unhealthy until the first output write.
var errNoWriteYet = errors.New("no output written yet")

// Reporter records the sidecar's health state in a file. A nil *Reporter is
// valid and does nothing, so callers need no checks.
type Reporter struct {
	mu       sync.Mutex
	path     string
	watching bool
	writeErr error
	// dirty is set when the last persist failed, so the next update retries
	// even if the state did not change.
	dirty bool
}

// NewReporter returns a Reporter that writes to path and marks the sidecar
// unhealthy until it watches for changes and has written its output once.
func NewReporter(path string) *Reporter {
	r := &Reporter{path: path, writeErr: errNoWriteYet}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.persist()
	return r
}

// SetWatching records whether the sidecar is currently watching for changes.
func (r *Reporter) SetWatching(watching bool) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.watching == watching && !r.dirty {
		return
	}
	r.watching = watching
	r.persist()
}

// SetWriteResult records the result of the latest output write.
func (r *Reporter) SetWriteResult(err error) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	changed := (r.writeErr == nil) != (err == nil)
	r.writeErr = err
	if changed || r.dirty {
		r.persist()
	}
}

// persist writes the current state (must be called with mu held). It writes a
// temporary file and renames it, so the probe never reads a partial file. If
// that fails, it fails closed: an earlier "ok" must not stay readable, so the
// old file is removed or, failing that, emptied, and the next update retries.
func (r *Reporter) persist() {
	line := healthyLine
	switch {
	case !r.watching:
		line = "unhealthy: not watching for changes"
	case errors.Is(r.writeErr, errNoWriteYet):
		line = "unhealthy: " + errNoWriteYet.Error()
	case r.writeErr != nil:
		line = "unhealthy: last output write failed: " + r.writeErr.Error()
	}

	if err := writeAtomically(r.path, line); err != nil {
		slog.Error("failed to write health file", "file", r.path, "error", err)
		if rmErr := os.Remove(r.path); rmErr != nil && !errors.Is(rmErr, fs.ErrNotExist) {
			_ = os.Truncate(r.path, 0)
		}
		r.dirty = true
		return
	}
	r.dirty = false
}

func writeAtomically(path, line string) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	_, writeErr := fmt.Fprintln(tmp, line)
	closeErr := tmp.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return nil
}

// Check reads the health file at path and returns nil only if the sidecar
// reported itself healthy.
func Check(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("read health file: %w", err)
	}
	defer func() { _ = f.Close() }()

	line, err := bufio.NewReader(f).ReadString('\n')
	if err != nil && line == "" {
		return fmt.Errorf("read health file: %w", err)
	}
	line = strings.TrimSpace(line)
	if line != healthyLine {
		return errors.New(line)
	}
	return nil
}
