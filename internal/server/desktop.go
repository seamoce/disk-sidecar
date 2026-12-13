package server

import (
	"io"
	"net/http"
	"sync"
)

// Desktop serves the catalog directly to one native window. There is no socket,
// browser launch, process signal handler, idle timeout or port takeover.
type Desktop struct {
	s      *Server
	start  sync.Once
	mu     sync.RWMutex
	closed bool
}

func NewDesktop(cfg Config) *Desktop {
	s := newServer(cfg)
	s.desktop = true
	return &Desktop{s: s}
}

// Prepare starts building the page's copy while the WebView initialises.
// indexFile serialises with the real request and reuses only a current copy.
func (d *Desktop) Prepare() {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.closed {
		return
	}
	d.start.Do(func() { d.s.start(io.Discard) })
	_, _ = d.s.indexFile() // a missing disk or error is reported by the request
}

func (d *Desktop) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.closed {
		http.Error(w, "Sidecar has closed", http.StatusServiceUnavailable)
		return
	}
	// Wait for the shell's single-instance check before touching any disks.
	d.start.Do(func() { d.s.start(io.Discard) })
	d.s.ServeHTTP(w, r)
}

// Close drains requests (including marks) before waiting for jobs. No request
// can enqueue a new copy, scan or quarantine action after the wait begins.
func (d *Desktop) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.closed {
		d.closed = true
		d.s.stop()
		d.s.jobs.Wait()
		d.s.removeCopy()
	}
}
