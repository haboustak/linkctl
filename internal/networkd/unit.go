package networkd

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/ini.v1"
)

type Unit struct {
	Path   string
	Name   string
	Exists bool
	file   *ini.File
}

func (self *Unit) Delete() error {
	err := os.Remove(self.Path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	self.Exists = false

	unitDir := filepath.Dir(self.Path)
	if strings.HasSuffix(unitDir, ".d") && dirIsEmpty(unitDir) {
		os.Remove(unitDir)
	}
	return nil
}

func (self *Unit) DeleteIfEmpty() error {
	if self.IsEmpty() {
		return self.Delete()
	}

	return nil
}

func (self *Unit) IsEmpty() bool {
	for _, section := range self.file.Sections() {
		if !sectionEmpty(section) {
			return false
		}
	}

	return true
}

func (self *Unit) Save() error {
	if err := os.MkdirAll(filepath.Dir(self.Path), 0755); err != nil {
		return err
	}

	if err := self.file.SaveTo(self.Path); err != nil {
		return err
	}
	self.Exists = true

	return nil
}

func sectionEmpty(section *ini.Section) bool {
	if len(section.Keys()) > 0 {
		return false
	}

	for _, child := range section.ChildSections() {
		if !sectionEmpty(child) {
			return false
		}
	}

	return true
}

func dirIsEmpty(path string) bool {
	entries, err := os.ReadDir(path)
	if err != nil {
		return false
	}
	return len(entries) == 0
}

func NewUnit(path string) (*Unit, error) {
	unit := Unit{
		Path:   path,
		Name:   filepath.Base(path),
		Exists: true,
	}

	iniFile, err := ini.Load(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}

		iniFile = ini.Empty()
		unit.Exists = false
	}
	unit.file = iniFile

	return &unit, nil
}

func (self *Unit) NewDropin(name string) (*Unit, error) {
	dropinPath := fmt.Sprintf(
		"/etc/systemd/network/%s.d/%s.conf",
		self.Name,
		name)

	return NewUnit(dropinPath)
}

func (self *Unit) Dropins() []*Unit {
	dropinDir := fmt.Sprintf("/etc/systemd/network/%s.d", self.Name)

	entries, err := os.ReadDir(dropinDir)
	if err != nil {
		if !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "WARN: unable to list the drop-ins of %s: %v\n", self.Name, err)
		}
		return nil
	}

	var units []*Unit
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".conf" {
			continue
		}

		dropinPath := filepath.Join(dropinDir, entry.Name())
		unit, err := NewUnit(dropinPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "WARN: unable to parse the drop-in %s: %v\n", dropinPath, err)
			continue
		}
		units = append(units, unit)
	}

	return units
}

func (self *Unit) ContainsValue(section string, key string, value string) bool {
	return slices.Contains(self.GetValues(section, key), value)
}

func (self *Unit) Set(section string, key string, value string) error {
	_, err := self.file.Section(section).NewKey(key, value)
	return err
}

func (self *Unit) Get(section string, key string) (string, bool) {
	s, err := self.file.GetSection(section)
	if err != nil || !s.HasKey(key) {
		return "", false
	}

	return s.Key(key).String(), true
}

func (self *Unit) GetValues(section string, key string) []string {
	value, _ := self.Get(section, key)
	return strings.Fields(value)
}

func (self *Unit) SetValues(section string, key string, values []string) error {
	if len(values) == 0 {
		self.Remove(section, key)
		return nil
	}

	return self.Set(section, key, strings.Join(values, " "))
}

func (self *Unit) Remove(section string, key string) {
	if s, err := self.file.GetSection(section); err == nil {
		s.DeleteKey(key)
	}
}

func (self *Unit) Replace(section string, key string, old string, value string) error {
	values := self.GetValues(section, key)
	if !slices.Contains(values, old) {
		return fmt.Errorf("there is no %s in [%s] %s", old, section, key)
	}

	var update []string
	for _, v := range values {
		if v != old && v != value {
			update = append(update, v)
		}
	}
	update = append(update, value)
	return self.SetValues(section, key, update)
}

func (self *Unit) Include(section string, key string, value string) error {
	values := self.GetValues(section, key)
	if slices.Contains(values, value) {
		return nil
	}
	values = append(values, value)
	return self.SetValues(section, key, values)
}

func (self *Unit) Exclude(section string, key string, value string) error {
	var update []string
	for _, v := range self.GetValues(section, key) {
		if v != value {
			update = append(update, v)
		}
	}

	return self.SetValues(section, key, update)
}
