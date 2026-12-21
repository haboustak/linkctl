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

	if err := self.addToParent(parent); err != nil {
		return err
	}

	linkedName := fmt.Sprintf(
		"/etc/systemd/network/%s",
		self.Unit.Name)
	if err := os.Symlink(self.Unit.Path, linkedName); err != nil {
		self.removeFromParent(parent)
		return fmt.Errorf("unable to create the unit symlink: %w", err)
	}

	self.Status = LinkEnabled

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

	if err := self.removeFromParent(parent); err != nil {
		return err
	}

	if err := os.Remove(self.Unit.Path); err != nil {
		return err
	}

	self.Status = LinkDisabled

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

	var parent *Unit
	if self.Status == LinkEnabled {
		unit, err := self.parentNetwork()
		if err != nil {
			return err
		}
		parent = unit
	}

	network, err := self.network()
	if err != nil {
		return err
	}
	renameNetworkUnit := self.findNetworkDropin(network)

	if newName == "" {
		if self.RenameUnit != nil {
			self.RenameUnit.Remove("NetDev", "Name")
			if err := saveOrDelete(self.RenameUnit); err != nil {
				return err
			}
		}

		if renameNetworkUnit != nil {
			if err := renameNetworkUnit.Exclude("Match", "Name", self.Name); err != nil {
				return err
			}
			if err := saveOrDelete(renameNetworkUnit); err != nil {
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

		if err := self.RenameUnit.Set("NetDev", "Name", newName); err != nil {
			return err
		}
		if err := self.RenameUnit.Save(); err != nil {
			return fmt.Errorf("unable to save the drop-in: %w", err)
		}

		if renameNetworkUnit != nil {
			if err := renameNetworkUnit.Replace("Match", "Name", self.Name, newName); err != nil {
				return err
			}
		} else if network != nil && network.ContainsValue("Match", "Name", self.Name) {
			// We only need to extend the network config if it matches this netdev by name
			unit, err := network.NewDropin("name")
			if err != nil {
				return fmt.Errorf("unable to read the drop-in for unit %s: %w", network.Path, err)
			}
			if err := unit.Include("Match", "Name", newName); err != nil {
				return err
			}
			renameNetworkUnit = unit
		}

		if renameNetworkUnit != nil {
			if err := renameNetworkUnit.Save(); err != nil {
				return fmt.Errorf("unable to save the drop-in: %w", err)
			}
		}
	}

	deleteErr := deleteLink(self.Name)

	self.load()

	if parent != nil {
		if err := self.addToParent(parent); err != nil {
			return err
		}
	}

	return deleteErr
}

func (self *NetDev) addToParent(parent *Unit) error {
	dropin, err := parent.NewDropin(strings.TrimSuffix(self.Unit.Name, ".netdev"))
	if err != nil {
		return err
	}

	if err := dropin.Set("Network", "VLAN", self.Name); err != nil {
		return fmt.Errorf("unable to update the parent unit: %w", err)
	}
	if err := dropin.Save(); err != nil {
		return fmt.Errorf("unable to update the parent unit: %w", err)
	}

	return nil
}

func (self *NetDev) removeFromParent(parent *Unit) error {
	dropin, err := parent.NewDropin(strings.TrimSuffix(self.Unit.Name, ".netdev"))
	if err != nil {
		return err
	}

	if err := dropin.Delete(); err != nil {
		return fmt.Errorf("unable to remove the parent unit: %w", err)
	}

	return nil
}

// Get a Unit for the network applied to the link, or nil when the link has no
// interface or no network.
func (self *NetDev) network() (*Unit, error) {
	exists, err := linkExists(self.Name)
	if err != nil || !exists {
		return nil, err
	}

	path, err := networkFile(self.Name)
	if err != nil || path == "" {
		return nil, err
	}

	return NewUnit(path)
}

func (self *NetDev) parentNetwork() (*Unit, error) {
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

	for _, unit := range self.Unit.Dropins() {
		origName := self.Name
		self.applyConfig(unit)

		if self.Name != origName {
			self.RenameUnit = unit
		}
	}
}

func saveOrDelete(unit *Unit) error {
	if unit.IsEmpty() {
		return unit.Delete()
	}

	return unit.Save()
}

func (self *NetDev) applyConfig(unit *Unit) {
	if value, ok := unit.Get("NetDev", "Name"); ok {
		self.Name = value
	}
	if value, ok := unit.Get("NetDev", "Kind"); ok {
		self.Kind = value
	}
	if value, ok := unit.Get("NetDev", "Description"); ok {
		self.Description = value
	}
}

func (self *NetDev) findNetworkDropin(network *Unit) *Unit {
	if network == nil {
		return nil
	}

	var dropin *Unit
	for _, unit := range network.Dropins() {
		if unit.ContainsValue("Match", "Name", self.Name) {
			dropin = unit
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
