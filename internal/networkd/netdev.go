package networkd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type NetDev struct {
	Name        string
	Kind        string
	Description string
	Unit        *Unit
	Status      LinkStatus
	RenameUnit  *Unit
}

type LinkStatus string
type LinkType string

const (
	LinkEnabled     = "enabled"
	LinkDisabled    = "disabled"
	LinkUserDefined = "user-defined"
)

const (
	EnabledLink   LinkType = "enabled"
	AvailableLink LinkType = "available"
)

var netdevs map[string]*NetDev

func (self *NetDev) Enable() error {
	switch self.Status {
	case LinkEnabled:
		return fmt.Errorf("the link %s is already enabled", self.Name)
	case LinkUserDefined:
		return fmt.Errorf("the link %s is user-defined and cannot be enabled", self.Name)
	}

	parent, err := self.parentNetwork()
	if err != nil {
		return err
	}

	self.Status = LinkEnabled

	if err := parent.UpdateNetDev(self); err != nil {
		return err
	}

	linkedName := fmt.Sprintf(
		"/etc/systemd/network/%s",
		self.Unit.Name)
	if err := os.Symlink(self.Unit.Path, linkedName); err != nil {
		return fmt.Errorf("unable to create the unit symlink: %w", err)
	}

	return nil
}

func (self *NetDev) Disable() error {
	switch self.Status {
	case LinkDisabled:
		return fmt.Errorf("the link %s is already disabled", self.Name)
	case LinkUserDefined:
		return fmt.Errorf("the link %s is user-defined and cannot be disabled", self.Name)
	}

	parent, err := self.parentNetwork()
	if err != nil {
		return err
	}

	self.Status = LinkDisabled

	if err := parent.UpdateNetDev(self); err != nil {
		return err
	}

	if err := os.Remove(self.Unit.Path); err != nil {
		return err
	}

	return deleteLink(self.Name)
}

// Rename changes the name of the link. An empty name resets the link to the
// name in its unit file.
func (self *NetDev) Rename(newName string) error {
	if newName != "" {
		if _, err := NetDevByName(newName); err == nil {
			return fmt.Errorf("a link with the name %s already exists", newName)
		}

		exists, err := linkExists(newName)
		if err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("a link with the name %s already exists", newName)
		}
	}

	parent, err := self.parentNetwork()
	if err != nil {
		return err
	}

	network, _ := NetworkFromIntf(self.Name)
	renameNetworkUnit := self.findNetworkDropin(network)

	if newName == "" {
		if self.RenameUnit != nil {
			if err := self.RenameUnit.Remove("NetDev", "Name"); err != nil {
				return err
			}
		}

		if renameNetworkUnit != nil {
			if err := renameNetworkUnit.Exclude("Match", "Name", self.Name); err != nil {
				return err
			}
		}
	} else {
		if self.RenameUnit == nil {
			unit, err := self.Unit.NewDropin("name")
			if err != nil {
				return fmt.Errorf("unable to read the drop-in for unit %s: %w", self.Unit.Path, err)
			}
			self.RenameUnit = unit
		}

		if network != nil && renameNetworkUnit == nil {
			// We only need to extend the network config if it matches this netdev by name
			if network.Unit.ContainsValue("Match", "Name", self.Name) {
				unit, err := network.Unit.NewDropin("name")
				if err != nil {
					return fmt.Errorf("unable to read the drop-in for unit %s: %w", network.Unit.Path, err)
				}
				renameNetworkUnit = unit
			}
		}

		if err := self.RenameUnit.Set("NetDev", "Name", newName); err != nil {
			return fmt.Errorf("unable to save the drop-in: %w", err)
		}

		if renameNetworkUnit != nil {
			if err := renameNetworkUnit.Replace("Match", "Name", self.Name, newName); err != nil {
				return fmt.Errorf("unable to save the drop-in: %w", err)
			}
		}
	}

	deleteErr := deleteLink(self.Name)

	self.load()

	if err := parent.UpdateNetDev(self); err != nil {
		return err
	}

	return deleteErr
}

func (self *NetDev) parentNetwork() (*Network, error) {
	intfName, err := self.parseUnitName()
	if err != nil {
		return nil, err
	}

	return NetworkFromIntf(intfName)
}

func (self *NetDev) parseUnitName() (string, error) {
	nameParts := strings.SplitN(self.Unit.Name, "-", 2)
	if len(nameParts) != 2 {
		return "", fmt.Errorf(
			"link %s does not have a conforming unit name (%s)",
			self.Name, self.Unit.Name)
	}

	networkParts := strings.SplitN(nameParts[1], ".", 2)
	if len(networkParts) != 2 {
		return "", fmt.Errorf(
			"link %s does not have a conforming unit name (%s)",
			self.Name, self.Unit.Name)
	}
	intfName := networkParts[0]

	return intfName, nil
}

func (self *NetDev) load() {
	self.applyConfig(self.Unit)

	for unit := range self.Unit.DropinUnits() {
		origName := self.Name
		self.applyConfig(unit)

		if self.Name != origName {
			self.RenameUnit = unit
		}
	}
}

func (self *NetDev) applyConfig(unit *Unit) {
	section := unit.File.Section("NetDev")

	var keys = []string{"Name", "Kind", "Description"}

	for _, key := range keys {
		if section.HasKey(key) {
			value := section.Key(key).String()
			switch key {
			case "Name":
				self.Name = value
			case "Kind":
				self.Kind = value
			case "Description":
				self.Description = value
			}
		}
	}
}

func (self *NetDev) findNetworkDropin(network *Network) *Unit {
	if network == nil {
		return nil
	}

	var dropin *Unit
	for unit := range network.Unit.DropinUnits() {
		match := unit.Get("Match", "Name")
		for _, name := range strings.Split(match, " ") {
			if name == self.Name {
				dropin = unit
				break
			}
		}
	}

	return dropin
}

func NewNetDev(path string, linkType LinkType) (*NetDev, error) {
	var netdev NetDev

	unit, err := NewUnit(path)
	if err != nil {
		return nil, err
	}
	netdev.Unit = unit

	netdev.load()

	if netdev.Name == "" {
		return nil, fmt.Errorf("there is no Name in the [NetDev] section")
	}

	netdev.Status = LinkDisabled
	if linkType == EnabledLink {
		fileInfo, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}

		if fileInfo.Mode()&os.ModeSymlink == os.ModeSymlink {
			netdev.Status = LinkEnabled
		} else {
			netdev.Status = LinkUserDefined
		}
	}

	return &netdev, nil
}

func loadNetDevs() {
	linkTypes := [2]LinkType{EnabledLink, AvailableLink}
	configPaths := map[LinkType][]string{
		EnabledLink:   []string{"/etc/systemd/network/*.netdev"},
		AvailableLink: []string{"/etc/linkctl/user/*.netdev", "/etc/linkctl/system/*.netdev", "/etc/systemd/network/netdev.available/*.netdev"},
	}

	if netdevs != nil {
		return
	}

	netdevs = make(map[string]*NetDev)
	for _, linkType := range linkTypes {
		for _, path := range configPaths[linkType] {
			files, err := filepath.Glob(path)
			if err != nil {
				panic(err)
			}

			for _, file := range files {
				netdev, err := NewNetDev(file, linkType)
				if err != nil {
					fmt.Fprintf(os.Stderr, "WARN: Failed to load netdev unit %s: %v\n", file, err)
					continue
				}
				_, exist := netdevs[netdev.Name]
				if !exist {
					netdevs[netdev.Name] = netdev
				}
			}
		}
	}
}

func ListNetDev(listAll bool) []*NetDev {
	loadNetDevs()

	var keys []string
	var values []*NetDev
	for k, v := range netdevs {
		if listAll || v.Status != LinkDisabled {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	for _, k := range keys {
		values = append(values, netdevs[k])
	}
	return values
}

func NetDevByName(linkName string) (*NetDev, error) {
	loadNetDevs()

	link, ok := netdevs[linkName]
	if !ok {
		return nil, fmt.Errorf("no link with the name %s", linkName)
	}

	return link, nil
}
