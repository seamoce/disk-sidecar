package server

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seamoce/disk-sidecar/internal/scan"
)

func TestDesktopLifecycle(t *testing.T) {
	root := t.TempDir()
	db := filepath.Join(root, ".sidecar", "index.db")
	if err := os.Mkdir(filepath.Dir(db), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := scan.Run(scan.Options{Root: root, DB: db, Label: "Test", HashMin: -1}); err != nil {
		t.Fatal(err)
	}
	d := NewDesktop(Config{HomeDB: db, NoDefaultMounts: true, NoVerify: true, NoWatch: true, NoUpdateCheck: true})
	defer d.Close()
	d.Prepare()
	copy := d.s.cachePath
	if copy == "" {
		t.Fatal("no prepared catalog")
	}
	request := func(method, host, path, token string, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, "http://"+host+path, strings.NewReader("{}"))
		r.Header.Set("X-Sidecar-Token", token)
		w := httptest.NewRecorder()
		d.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d, want %d", method, path, w.Code, want)
		}
		return w.Body.String()
	}
	for _, host := range []string{"wails", "wails.localhost"} {
		if !strings.Contains(request("GET", host, "/", "", 200), d.s.token) {
			t.Fatal("missing page token")
		}
		request("GET", host, "/api/state", "", 403)
		request("GET", host, "/api/state", d.s.token, 200)
		request("POST", host, "/api/quit", d.s.token, 404)
		if !strings.HasPrefix(request("GET", host, "/index.db", "", 200), "SQLite format 3") || d.s.cachePath != copy {
			t.Fatal("did not reuse the prepared index")
		}
	}
	request("GET", "127.0.0.1:8765", "/", "", 403)
	if (&Server{cfg: Config{Port: 8765}}).hostOK(httptest.NewRequest("GET", "http://wails/", nil)) {
		t.Fatal("browser listener accepted desktop Host")
	}

	release := make(chan struct{})
	if _, err := d.s.startJob(func(*Job) (any, error) { <-release; return nil, nil }); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { d.Close(); close(done) }()
	<-d.s.quit
	select {
	case <-done:
		t.Fatal("close abandoned an active job")
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("window failed to close")
	}
	d.Prepare()
	request("GET", "wails", "/index.db", "", 503)
	if _, err := os.Stat(filepath.Dir(copy)); !os.IsNotExist(err) {
		t.Fatalf("temporary catalog left after closing: %v", err)
	}
}
