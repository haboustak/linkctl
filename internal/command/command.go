package command

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Run an external command. If the command fails, its output is returned as
// an error.
func Run(name string, args ...string) error {
	output, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(output)); msg != "" {
			return fmt.Errorf("%w: %s", err, msg)
		}
		return err
	}

	return nil
}

// Run a command and capture what it wrote to stdout. If the command fails, its
// stderr output is returned as an error.
func Output(name string, args ...string) ([]byte, error) {
	output, err := exec.Command(name, args...).Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			if msg := strings.TrimSpace(string(exitErr.Stderr)); msg != "" {
				return output, fmt.Errorf("%w: %s", err, msg)
			}
		}
		return output, err
	}

	return output, nil
}
