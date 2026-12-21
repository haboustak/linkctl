package networkd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/haboustak/linkctl/internal/command"
)

type Network struct {
	Unit *Unit
}

func (self *Network) UpdateNetDev(netdev *NetDev) error {
	dropinUnit, err := self.DropinForNetDev(netdev)
	if err != nil {
		return err
	}

	switch netdev.Status {
	case LinkDisabled:
		if err := dropinUnit.Delete(); err != nil {
			return fmt.Errorf("unable to remove the parent unit: %w", err)
		}
	case LinkEnabled:
		if err := dropinUnit.Set("Network", "VLAN", netdev.Name); err != nil {
			return fmt.Errorf("unable to update the parent unit: %w", err)
		}
		if err := dropinUnit.Save(); err != nil {
			return fmt.Errorf("unable to update the parent unit: %w", err)
		}
	}

	return nil
}

func (self *Network) DropinForNetDev(netdev *NetDev) (*Unit, error) {
	dropinName := strings.TrimSuffix(netdev.Unit.Name, ".netdev")
	return self.Unit.NewDropin(dropinName)
}

// linkStatus is the partial object returned by "networkctl status --json" with only
// the fields we're interested in.
type linkStatus struct {
	NetworkFile string
}

func getNetworkUnit(intfName string) (*Unit, error) {
	// Get the .network file for the interface as identified by networkctl status
	output, err := command.Output("networkctl", "status", "--json=short", intfName)
	if err != nil {
		return nil, fmt.Errorf("unable to read the status of interface \"%s\": %w", intfName, err)
	}

	var status linkStatus
	if err := json.Unmarshal(output, &status); err != nil {
		return nil, fmt.Errorf("could not parse json output from networkctl status \"%s\": %w", intfName, err)
	}
	networkFile := status.NetworkFile

	if networkFile == "" {
		return nil, fmt.Errorf("there is no network file for interface \"%s\"", intfName)
	}

	unit, err := NewUnit(networkFile)
	if err != nil {
		return nil, err
	}
	if !unit.Exists {
		return nil, fmt.Errorf("the network file for interface \"%s\" does not exist: %s", intfName, networkFile)
	}

	return unit, nil
}

func NetworkFromIntf(intfName string) (*Network, error) {
	exists, err := linkExists(intfName)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("the interface \"%s\" does not exist", intfName)
	}

	unit, err := getNetworkUnit(intfName)
	if err != nil {
		return nil, err
	}

	return &Network{Unit: unit}, nil
}
