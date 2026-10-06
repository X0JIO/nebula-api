package xray

import (
	"os/exec"
	"sync"
)

type WindowsProcessManager struct {
	binaryPath string
	configPath string
	workingDir string

	cmd  *exec.Cmd
	done chan error
	mu   sync.RWMutex
}
