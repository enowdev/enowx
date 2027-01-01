//go:build !windows

package main

// applicationIcon is nothing where the tray keeps its own template: the menu bar's
// on macOS, the panel's on Linux.
func applicationIcon() []byte { return nil }
