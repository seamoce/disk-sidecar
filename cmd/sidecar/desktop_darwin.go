//go:build desktop

package main

// Wails uses UTType for the native file chooser on macOS.

// #cgo LDFLAGS: -framework UniformTypeIdentifiers
import "C"
