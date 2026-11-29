package runtime

import (
	"os"
	"os/exec"

	"github.com/noamsto/wt/internal/gh"
)

// Runtime holds which optional tools are available.
type Runtime struct {
	HasTmux  bool
	HasGh    bool
	InTmux   bool
	NoSwitch bool
	Quiet    bool
	Yes      bool
}

// Detect probes the environment for available tools.
func Detect() Runtime {
	_, hasTmux := exec.LookPath("tmux")

	return Runtime{
		HasTmux: hasTmux == nil,
		HasGh:   gh.Available(),
		InTmux:  os.Getenv("TMUX") != "",
	}
}

// TmuxActive returns true if tmux integration should be used.
func (r Runtime) TmuxActive() bool {
	return r.HasTmux && !r.NoSwitch && r.InTmux
}
