package tests

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestLaunch compares the two real windows, including process startup and a
// fresh combined index. Opt in on a graphical desktop with a browser installed.
// A Go build overlay keeps the paint probe and automatic quit out of releases.
func TestLaunch(t *testing.T) {
	if os.Getenv("SIDECAR_LAUNCH") == "" {
		t.Skip("SIDECAR_LAUNCH=1 opens desktop windows and browser tabs")
	}
	tmp := t.TempDir()
	disk := filepath.Join(tmp, "Volumes", "Big")
	makeFakeDisk(t, disk, 100000)
	mustRun(t, "install", disk, "--yes", "--label", "Big")
	src, err := filepath.Abs("../internal/server/server.go")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	// The map and authenticated state must both be ready. Allow a paint
	// between animation frames, then exercise the WebView's POST transport.
	const probe = `
		page = strings.Replace(page, "refreshActions().then(() => {", "refreshActions().then(() => {" +
			"requestAnimationFrame(() => requestAnimationFrame(async () => {" +
			"if (!actions || !sources.length) return;" +
			"await api('api/marks?paint', {items:[]});" +
			"if (desktop) window.runtime.Quit(); else {" +
			"while (quarState.startup_job && (await api('api/job?id='+quarState.startup_job)).state === 'running') await sleep(100);" +
			"await api('api/quit', {}); }" +
			"}));", 1)
		`
	code := strings.Replace(string(b), "io.WriteString(w, page)", probe+"io.WriteString(w, page)", 1)
	code = strings.Replace(code, `case "/api/marks":`, `case "/api/marks":
		if r.URL.RawQuery == "paint" { fmt.Println("paint") }`, 1)
	patch := filepath.Join(tmp, "probe.go")
	write(t, patch, code)
	overlay, err := json.Marshal(map[string]any{"Replace": map[string]string{src: patch}})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(tmp, "overlay.json")
	write(t, file, string(overlay))
	builds := map[string]string{}
	for mode, tags := range map[string]string{"app": "desktop,production,webkit2_41", "serve": ""} {
		exe := filepath.Join(tmp, mode)
		if runtime.GOOS == "windows" {
			exe += ".exe"
		}
		build := exec.Command("go", "build", "-overlay", file, "-tags", tags, "-trimpath", "-ldflags", "-s -w", "-o", exe, "../cmd/sidecar")
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		builds[mode] = exe
	}

	launch := func(mode string) time.Duration {
		args := []string{mode, "--no-watch", "--no-update-check", "--no-default-mounts", "--mounts", filepath.Dir(disk)}
		if os.Getenv("SIDECAR_LAUNCH_VERIFY") == "" {
			args = append(args, "--no-verify")
		}
		if mode == "serve" {
			args = append(args, "--port", fmt.Sprint(freePort(t)))
		}
		cmd := exec.Command(builds[mode], args...)
		cmd.Stderr = os.Stderr
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		timer := time.AfterFunc(30*time.Second, func() { cmd.Process.Signal(os.Interrupt) })
		defer timer.Stop()
		var elapsed time.Duration
		scan := bufio.NewScanner(out)
		for scan.Scan() {
			if scan.Text() == "paint" {
				elapsed = time.Since(start)
			}
		}
		if err := cmd.Wait(); err != nil || elapsed == 0 {
			t.Fatalf("%s did not paint and exit cleanly: %v", mode, err)
		}
		return elapsed
	}
	var browser, app []time.Duration
	for i := 0; i < 6; i++ {
		var a, b time.Duration
		if i%2 == 0 {
			b = launch("serve")
			a = launch("app")
		} else {
			a = launch("app")
			b = launch("serve")
		}
		t.Logf("run %d (0 warmup): browser %v, desktop %v", i, b, a)
		if i > 0 {
			browser = append(browser, b)
			app = append(app, a)
		}
	}
	slices.Sort(browser)
	slices.Sort(app)
	t.Logf("median: browser %v, desktop %v", browser[2], app[2])
	if app[2] >= browser[2] {
		t.Error("desktop did not improve launch time")
	}
}
