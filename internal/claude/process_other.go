//go:build !unix

package claude

import "os/exec"

// prepareProcess uses the default kill behavior on non-unix platforms.
func prepareProcess(cmd *exec.Cmd) {}
