package agent

import (
	"path/filepath"
	"strings"
)

// findGitBash finds the Git Bash Claude Code runs hooks in on Windows, as it
// looks for it: CLAUDE_CODE_GIT_BASH_PATH, else the bash.exe of the Git for
// Windows whose git.exe is on PATH, else Git's usual folders; "" when none.
func findGitBash(getenv func(string) string, lookPath func(string) (string, error), exists func(string) bool) string {
	if p := getenv("CLAUDE_CODE_GIT_BASH_PATH"); p != "" {
		if exists(p) {
			return p
		}
		return ""
	}
	var candidates []string
	if git, err := lookPath("git.exe"); err == nil {
		// Git for Windows puts git.exe in cmd\ (or bin\, mingw64\bin\); bash.exe is in bin\.
		dir := filepath.Dir(git)
		for range 3 {
			if base := strings.ToLower(filepath.Base(dir)); base != "cmd" && base != "bin" && base != "mingw64" {
				break
			}
			dir = filepath.Dir(dir)
		}
		candidates = append(candidates, filepath.Join(dir, "bin", "bash.exe"))
	}
	for _, env := range []string{"ProgramFiles", "ProgramW6432", "LOCALAPPDATA"} {
		if root := getenv(env); root != "" {
			sub := "Git"
			if env == "LOCALAPPDATA" {
				sub = filepath.Join("Programs", "Git")
			}
			candidates = append(candidates, filepath.Join(root, sub, "bin", "bash.exe"))
		}
	}
	for _, c := range candidates {
		if exists(c) {
			return c
		}
	}
	return ""
}
