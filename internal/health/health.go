// Package health shares the sidecar's health between the running process and
// the `config-sidecar healthcheck` probe through a small state file.
//
// The running sidecar is healthy while it watches for changes and its last
// output write succeeded. Liveness of the process itself is already covered
// by the container runtime, so the file records only those two conditions.
// It has no timestamp: an idle sidecar legitimately writes nothing for hours.
package health

import (
	"bufio"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// DefaultFile is where the sidecar writes its health state by default.
const DefaultFile = "/tmp/config-sidecar.health"

const healthyLine = "ok"

// Reporter records the sidecar's health state in a file. A nil *Reporter is
// valid and does nothing, so callers need no checks.
type Reporter struct {
	mu       sync.Mutex
	path     string
	watching bool
	writeErr error
}

// NewReporter returns a Reporter that writes to path and marks the sidecar
// unhealthy until it starts watching.
func NewReporter(path string) *Reporter {
	r := &Reporter{path: path}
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
	if r.watching == watching {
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
	if changed {
		r.persist()
	}
}

// persist writes the current state (must be called with mu held). It writes a
// temporary file and renames it, so the probe never reads a partial file.
func (r *Reporter) persist() {
	line := healthyLine
	switch {
	case !r.watching:
		line = "unhealthy: not watching for changes"
	case r.writeErr != nil:
		line = "unhealthy: last output write failed: " + r.writeErr.Error()
	}

	tmp, err := os.CreateTemp(filepath.Dir(r.path), filepath.Base(r.path)+".*")
	if err != nil {
		slog.Error("failed to write health file", "file", r.path, "error", err)
		return
	}
	_, writeErr := fmt.Fprintln(tmp, line)
	closeErr := tmp.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		_ = os.Remove(tmp.Name())
		slog.Error("failed to write health file", "file", r.path, "error", err)
		return
	}
	if err := os.Rename(tmp.Name(), r.path); err != nil {
		_ = os.Remove(tmp.Name())
		slog.Error("failed to write health file", "file", r.path, "error", err)
	}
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
