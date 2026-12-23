package agent

import (
	"errors"
	"testing"
)

// Git Bash is found as Claude Code finds it: its variable first and only, else
// beside the git.exe on PATH, else in Git's usual folders.
func TestFindGitBash(t *testing.T) {
	have := map[string]bool{}
	exists := func(p string) bool { return have[p] }
	env := map[string]string{}
	getenv := func(k string) string { return env[k] }
	git := ""
	lookPath := func(string) (string, error) {
		if git == "" {
			return "", errors.New("not found")
		}
		return git, nil
	}

	if got := findGitBash(getenv, lookPath, exists); got != "" {
		t.Fatalf("nothing installed: %q", got)
	}

	git = "/opt/Git/cmd/git.exe"
	have["/opt/Git/bin/bash.exe"] = true
	if got := findGitBash(getenv, lookPath, exists); got != "/opt/Git/bin/bash.exe" {
		t.Fatalf("beside git: %q", got)
	}

	git = "/opt/Git/mingw64/bin/git.exe"
	if got := findGitBash(getenv, lookPath, exists); got != "/opt/Git/bin/bash.exe" {
		t.Fatalf("beside mingw64's git: %q", got)
	}

	git = ""
	env["ProgramFiles"] = "/pf"
	have["/pf/Git/bin/bash.exe"] = true
	if got := findGitBash(getenv, lookPath, exists); got != "/pf/Git/bin/bash.exe" {
		t.Fatalf("in Program Files: %q", got)
	}

	env["CLAUDE_CODE_GIT_BASH_PATH"] = "/custom/bash.exe"
	if got := findGitBash(getenv, lookPath, exists); got != "" {
		t.Fatalf("a variable naming a missing bash is heeded alone: %q", got)
	}
	have["/custom/bash.exe"] = true
	if got := findGitBash(getenv, lookPath, exists); got != "/custom/bash.exe" {
		t.Fatalf("the variable: %q", got)
	}
}
