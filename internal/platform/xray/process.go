package xray

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
)

type nativeProcessManager struct {
	binaryPath string
	configPath string
	workingDir string
	cmd        *exec.Cmd
	done       chan error
	mu         sync.RWMutex
}

type ProcessManager interface {
	Start(ctx context.Context) error

	Stop(ctx context.Context) error

	Restart(ctx context.Context) error

	Running() bool

	PID() int

	Status() Status

	Version(ctx context.Context) (string, error)

	Validate(ctx context.Context) error
}

func NewProcessManager(
	binaryPath string,
	configPath string,
	workingDir string,
) ProcessManager {

	return &nativeProcessManager{
		binaryPath: binaryPath,
		configPath: configPath,
		workingDir: workingDir,
	}
}

func (p *nativeProcessManager) Start(
	_ context.Context,
) error {

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.cmd != nil {
		return errors.New("xray already running")
	}

	// Xray must outlive the HTTP request that started it. Binding the child to
	// request.Context() kills it as soon as the handler returns.
	cmd := exec.Command(
		p.binaryPath,
		"run",
		"-config",
		p.configPath,
	)

	if _, err := os.Stat(p.binaryPath); err != nil {
		return fmt.Errorf(
			"xray binary not found: %s",
			p.binaryPath,
		)
	}

	if p.workingDir != "" {
		cmd.Dir = p.workingDir
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return err
	}

	done := make(chan error, 1)
	p.cmd = cmd
	p.done = done

	go func() {

		err := cmd.Wait()

		p.mu.Lock()
		if p.cmd == cmd {
			p.cmd = nil
			p.done = nil
		}
		p.mu.Unlock()

		done <- err
		close(done)

	}()

	return nil
}

func (p *nativeProcessManager) Stop(
	ctx context.Context,
) error {

	p.mu.Lock()

	if p.cmd == nil {
		p.mu.Unlock()
		return nil
	}

	cmd := p.cmd
	done := p.done

	p.mu.Unlock()

	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		if killErr := cmd.Process.Kill(); killErr != nil && !errors.Is(killErr, os.ErrProcessDone) {
			return killErr
		}
	}

	select {

	case <-ctx.Done():
		_ = cmd.Process.Kill()
		return ctx.Err()

	case <-done:
		return nil
	}
}

func (p *nativeProcessManager) Restart(
	ctx context.Context,
) error {

	if err := p.Stop(ctx); err != nil {
		return err
	}

	return p.Start(ctx)
}

func (p *nativeProcessManager) Running() bool {

	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.cmd != nil
}

func (p *nativeProcessManager) PID() int {

	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.cmd == nil || p.cmd.Process == nil {
		return 0
	}

	return p.cmd.Process.Pid
}

func (p *nativeProcessManager) Status() Status {

	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.cmd != nil &&
		p.cmd.Process != nil {

		return Status{
			Running: true,
			PID:     p.cmd.Process.Pid,
		}
	}

	return p.detectExternalProcess()
}

func (p *nativeProcessManager) Version(
	ctx context.Context,
) (string, error) {

	cmd := exec.CommandContext(
		ctx,
		p.binaryPath,
		"version",
	)

	output, err := cmd.Output()

	if err != nil {
		return "", err
	}

	return strings.TrimSpace(
		string(output),
	), nil
}

func (p *nativeProcessManager) Validate(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, p.binaryPath, "run", "-test", "-config", p.configPath)
	if p.workingDir != "" {
		cmd.Dir = p.workingDir
	}
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("xray config validation failed: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}
