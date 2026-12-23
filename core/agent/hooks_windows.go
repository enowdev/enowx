//go:build windows

package agent

import (
	"os"
	"os/exec"
	"sync"
	"time"
)

// hookShell: Claude Code runs a hook naming "bash" in Git Bash on Windows,
// where enowX's POSIX hook commands run as they do elsewhere.
const hookShell = "bash"

// hooksSupported: on Windows only Claude Code, and only with Git Bash, which
// runs its hooks' POSIX commands. Codex's notify is argv for /bin/sh, and
// without Git Bash Claude Code would run them in PowerShell; the screen tells
// those agents' state instead.
func hooksSupported(id string) bool {
	return Base(id) == "claude" && hostGitBash() != ""
}

var gitBashSeen struct {
	sync.Mutex
	path string
	at   time.Time
}

// hostGitBash is findGitBash on this host, looked at again a minute on, so a
// Git installed later is found without a restart.
func hostGitBash() string {
	gitBashSeen.Lock()
	defer gitBashSeen.Unlock()
	if gitBashSeen.at.IsZero() || time.Since(gitBashSeen.at) > time.Minute {
		gitBashSeen.path = findGitBash(os.Getenv, exec.LookPath, fileExists)
		gitBashSeen.at = time.Now()
	}
	return gitBashSeen.path
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
