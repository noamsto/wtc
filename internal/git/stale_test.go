package git

import (
	"os"
	"path/filepath"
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
}
