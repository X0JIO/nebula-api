//go:build !windows

package xray

// The manager controls its own child process; external services have independent lifecycles.
func (p *nativeProcessManager) detectExternalProcess() Status {
	return Status{}
}
