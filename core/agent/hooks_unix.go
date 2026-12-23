//go:build !windows

package agent

// hookShell: hooks run in sh by default, which is what they're written for.
const hookShell = ""

// hooksSupported: hooks run a POSIX shell command.
func hooksSupported(string) bool { return true }
