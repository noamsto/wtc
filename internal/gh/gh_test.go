package gh

import (
	"errors"
	"os/exec"
	"testing"
)

func stubInstalled(t *testing.T, installed map[string]string) {
	t.Helper()
	orig := lookPath
	t.Cleanup(func() { lookPath = orig })
	lookPath = func(name string) (string, error) {
		if path, ok := installed[name]; ok {
			return path, nil
		}
		return "", exec.ErrNotFound
	}
}

func TestBinary(t *testing.T) {
	t.Run("forged preferred over gh", func(t *testing.T) {
		stubInstalled(t, map[string]string{"forged": "/bin/forged", "gh": "/bin/gh"})
		path, ok := Binary()
		if !ok || path != "/bin/forged" {
			t.Errorf("Binary() = %q, %v; want /bin/forged, true", path, ok)
		}
		if !Available() {
			t.Error("Available() = false; want true")
		}
	})

	t.Run("gh fallback when forged missing", func(t *testing.T) {
		stubInstalled(t, map[string]string{"gh": "/bin/gh"})
		path, ok := Binary()
		if !ok || path != "/bin/gh" {
			t.Errorf("Binary() = %q, %v; want /bin/gh, true", path, ok)
		}
		if !Available() {
			t.Error("Available() = false; want true")
		}
	})

	t.Run("neither installed", func(t *testing.T) {
		stubInstalled(t, map[string]string{})
		if path, ok := Binary(); ok {
			t.Errorf("Binary() = %q, true; want not ok", path)
		}
		if Available() {
			t.Error("Available() = true; want false")
		}
	})

	t.Run("lookup error other than missing is still not found", func(t *testing.T) {
		orig := lookPath
		t.Cleanup(func() { lookPath = orig })
		lookPath = func(string) (string, error) { return "", errors.New("boom") }
		if _, ok := Binary(); ok {
			t.Error("Binary() ok = true; want false")
		}
	})
}
