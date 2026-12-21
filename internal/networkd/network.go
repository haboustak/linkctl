package networkd

import (
	"encoding/json"
	"fmt"

	"github.com/haboustak/linkctl/internal/command"
)

// linkStatus is the partial object returned by "networkctl status --json" with only
// the fields we're interested in.
type linkStatus struct {
	NetworkFile string
}

// networkFile returns the .network file for the interface as identified by
// networkctl status, or "" when it has none.
func networkFile(intfName string) (string, error) {
	output, err := command.Output("networkctl", "status", "--json=short", intfName)
	if err != nil {
		return "", fmt.Errorf("unable to read the status of interface \"%s\": %w", intfName, err)
	}

	var status linkStatus
	if err := json.Unmarshal(output, &status); err != nil {
		return "", fmt.Errorf("could not parse json output from networkctl status \"%s\": %w", intfName, err)
	}

	return status.NetworkFile, nil
}

func NetworkFromIntf(intfName string) (*Unit, error) {
	exists, err := linkExists(intfName)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("the interface \"%s\" does not exist", intfName)
	}

	path, err := networkFile(intfName)
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, fmt.Errorf("there is no network file for interface \"%s\"", intfName)
	}

	unit, err := NewUnit(path)
	if err != nil {
		return nil, err
	}
	if !unit.Exists {
		return nil, fmt.Errorf("the network file for interface \"%s\" does not exist: %s", intfName, path)
	}

	return unit, nil
}
