package gh

import "os/exec"

// lookPath is a variable so tests can simulate which binaries are installed.
var lookPath = exec.LookPath

// Binary returns the PR-state CLI to query: forged (the local cache daemon)
// when installed, else gh. forged serves the `gh pr list` subset it supports
// and execs the real gh otherwise, so the argv is the same either way.
func Binary() (string, bool) {
	for _, name := range []string{"forged", "gh"} {
		if path, err := lookPath(name); err == nil {
			return path, true
		}
	}
	return "", false
}

// Available returns true if forged or gh is installed.
func Available() bool {
	_, ok := Binary()
	return ok
}
