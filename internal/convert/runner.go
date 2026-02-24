package convert

import (
	"os"
	"os/exec"
)

// Runner abstracts command execution to keep conversion logic testable.
type Runner interface {
	Run(name string, args ...string) error
}

// CommandRunner runs commands on the local machine.
type CommandRunner struct{}

// Run executes a command and forwards stdout/stderr.
func (r CommandRunner) Run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
