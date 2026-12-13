//go:build desktop

package main

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"

	"github.com/seamoce/disk-sidecar/internal/server"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func init() { launchDesktop = runDesktop }

func runDesktop(cfg server.Config) error {
	catalog := server.NewDesktop(cfg)
	defer catalog.Close()
	window := &Window{started: make(chan struct{})}
	var closing sync.Once
	var drained atomic.Bool
	return wails.Run(&options.App{
		Title: "Disk Sidecar", Width: 1180, Height: 780, MinWidth: 720, MinHeight: 480,
		AssetServer: &assetserver.Options{Handler: catalog},
		Bind:        []interface{}{window},
		OnStartup: func(ctx context.Context) {
			window.ctx = ctx
			close(window.started)
			go catalog.Prepare()
		},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "com.github.seamoce.disk-sidecar",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				<-window.started
				runtime.WindowUnminimise(window.ctx)
				runtime.WindowShow(window.ctx)
			},
		},
		OnBeforeClose: func(ctx context.Context) bool {
			if drained.Load() {
				return false
			}
			// Don't block the UI thread or interrupt an active disk operation.
			closing.Do(func() {
				go func() {
					runtime.WindowSetTitle(ctx, "Disk Sidecar — Finishing before closing…")
					catalog.Close()
					drained.Store(true)
					runtime.Quit(ctx)
				}()
			})
			return true
		},
	})
}

// Window supplies the native save dialog where browser downloads aren't supported.
type Window struct {
	started chan struct{}
	ctx     context.Context
}

func (w *Window) Export(name, text string) error {
	if name != "sidecar-marks.csv" && name != "sidecar-delete-list.txt" {
		return errors.New("unknown export")
	}
	<-w.started
	path, err := runtime.SaveFileDialog(w.ctx, runtime.SaveDialogOptions{DefaultFilename: name})
	if err != nil || path == "" {
		return err
	}
	return os.WriteFile(path, []byte(text), 0600)
}
