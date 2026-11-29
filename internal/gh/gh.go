package gh

import "os/exec"

// lookPath is a variable so tests can simulate which binaries are installed.
var lookPath = exec.LookPath

// Binary returns the PR-state CLI to query: forged (the local cache daemon)
// when installed, else gh. Callers must treat output as a PR number only when
// it parses as one: forged prints `null` where gh prints nothing.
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
