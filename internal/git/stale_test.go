package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseBranchList(t *testing.T) {
	t.Run("mixed prefixes", func(t *testing.T) {
		output := "* main\n  feature-a\n+ feature-b\n  feature-c\n"
		branches := ParseBranchList(output)
		expected := []string{"main", "feature-a", "feature-b", "feature-c"}
		for _, b := range expected {
			if !branches[b] {
				t.Errorf("expected branch %q to be present", b)
			}
		}
		if len(branches) != len(expected) {
			t.Errorf("expected %d branches, got %d", len(expected), len(branches))
		}
	})

	t.Run("empty output", func(t *testing.T) {
		branches := ParseBranchList("")
		if len(branches) != 0 {
			t.Errorf("expected 0 branches, got %d", len(branches))
		}
	})

	t.Run("trailing newline only", func(t *testing.T) {
		branches := ParseBranchList("\n")
		if len(branches) != 0 {
			t.Errorf("expected 0 branches, got %d", len(branches))
		}
	})
}

func TestDetectStaleGh(t *testing.T) {
	// Fake binaries print a distinct PR number so the test shows which one ran.
	writeFake := func(t *testing.T, dir, name, number string) {
		t.Helper()
		script := "#!/bin/sh\necho " + number + "\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil { //nolint:gosec // test-only executable in t.TempDir
			t.Fatal(err)
		}
	}

	run := func(t *testing.T, fakes map[string]string) string {
		t.Helper()
		bin := t.TempDir()
		for name, number := range fakes {
			writeFake(t, bin, name, number)
		}
		t.Setenv("PATH", bin)
		wts := []Worktree{{Branch: "feat"}}
		DetectStaleGh(t.TempDir(), wts)
		return wts[0].StaleReason
	}

	t.Run("forged preferred", func(t *testing.T) {
		got := run(t, map[string]string{"forged": "1", "gh": "2"})
		if got != "PR #1 merged" {
			t.Errorf("StaleReason = %q; want %q", got, "PR #1 merged")
		}
	})

	t.Run("gh fallback", func(t *testing.T) {
		got := run(t, map[string]string{"gh": "2"})
		if got != "PR #2 merged" {
			t.Errorf("StaleReason = %q; want %q", got, "PR #2 merged")
		}
	})

	t.Run("neither skips detection", func(t *testing.T) {
		if got := run(t, map[string]string{}); got != "" {
			t.Errorf("StaleReason = %q; want empty", got)
		}
	})

	t.Run("forged no-match null is not a PR", func(t *testing.T) {
		if got := run(t, map[string]string{"forged": "null"}); got != "" {
			t.Errorf("StaleReason = %q; want empty", got)
		}
	})

	t.Run("gh no-match empty is not a PR", func(t *testing.T) {
		if got := run(t, map[string]string{"gh": ""}); got != "" {
			t.Errorf("StaleReason = %q; want empty", got)
		}
	})

	t.Run("argv passed to forged and gh", func(t *testing.T) {
		const want = "pr list --head feat --state merged --json number --jq .[0].number"
		for _, name := range []string{"forged", "gh"} {
			t.Run(name, func(t *testing.T) {
				bin := t.TempDir()
				argsFile := filepath.Join(t.TempDir(), "args")
				script := fmt.Sprintf("#!/bin/sh\necho \"$*\" > '%s'\necho 1\n", argsFile)
				if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil { //nolint:gosec // test-only executable in t.TempDir
					t.Fatal(err)
				}
				t.Setenv("PATH", bin)
				DetectStaleGh(t.TempDir(), []Worktree{{Branch: "feat"}})
				raw, err := os.ReadFile(argsFile)
				if err != nil {
					t.Fatal(err)
				}
				if got := strings.TrimSpace(string(raw)); got != want {
					t.Errorf("argv = %q; want %q", got, want)
				}
			})
		}
	})
}

func TestDetectStaleGhConcurrencyCap(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "log")
	bin := t.TempDir()
	script := fmt.Sprintf("#!/bin/sh\necho + >> '%s'\nsleep 0.2\necho - >> '%s'\necho 1\n", logPath, logPath)
	if err := os.WriteFile(filepath.Join(bin, "forged"), []byte(script), 0o755); err != nil { //nolint:gosec // test-only executable in t.TempDir
		t.Fatal(err)
	}
	// sleep is external, so keep its directory on PATH while excluding any real forged or gh.
	sleepPath, err := exec.LookPath("sleep")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+filepath.Dir(sleepPath))

	wts := make([]Worktree, 3*maxConcurrentPRLookups)
	for i := range wts {
		wts[i] = Worktree{Branch: fmt.Sprintf("b%d", i)}
	}
	DetectStaleGh(t.TempDir(), wts)

	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	depth, maxDepth := 0, 0
	for line := range strings.Lines(string(raw)) {
		switch strings.TrimSpace(line) {
		case "+":
			depth++
		case "-":
			depth--
		}
		maxDepth = max(maxDepth, depth)
	}
	if maxDepth > maxConcurrentPRLookups {
		t.Errorf("max concurrent lookups = %d; want <= %d", maxDepth, maxConcurrentPRLookups)
	}
	if maxDepth <= 1 {
		t.Errorf("max concurrent lookups = %d; want > 1 to prove overlap", maxDepth)
	}
}
