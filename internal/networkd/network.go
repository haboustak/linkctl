package networkd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Network struct {
	Interface *Interface
	Unit      *Unit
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
		dropinUnit.File.NewSection("Network")
		dropinUnit.File.Section("Network").NewKey("VLAN", netdev.Name)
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

func getNetworkUnit(intf *Interface) (*Unit, error) {
	var networkFile string

	stateFile := fmt.Sprintf("/run/systemd/netif/links/%d", intf.NetIf.Index)
	file, err := os.Open(stateFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "NETWORK_FILE") {
			continue
		}
		stateParts := strings.SplitN(line, "=", 2)
		if len(stateParts) != 2 {
			return nil, fmt.Errorf("unable to parse state file for %d", intf.NetIf.Index)
		}
		networkFile = stateParts[1]
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if networkFile == "" {
		return nil, fmt.Errorf("there is no network file for interface \"%s\"", intf.Name)
	}

	if _, err := os.Stat(networkFile); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("the network file for interface \"%s\" does not exist: %s", intf.Name, networkFile)
		}
		return nil, err
	}

	return NewUnit(networkFile)
}

func NetworkFromIntf(intfName string) (*Network, error) {
	intf := NewInterface(intfName)
	if intf.NetIf == nil {
		return nil, fmt.Errorf("the interface \"%s\" does not exist", intfName)
	}

	unit, err := getNetworkUnit(intf)
	if err != nil {
		return nil, err
	}

	return &Network{Interface: intf, Unit: unit}, nil
}
