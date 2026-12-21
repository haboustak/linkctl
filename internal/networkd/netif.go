package networkd

import (
	"fmt"
	"os/exec"

	"github.com/haboustak/linkctl/internal/command"
)

type Interface struct {
	Name string
}

func (self *Interface) Delete() error {
	cmd := exec.Command("ip", "link", "show", self.Name)
	if err := cmd.Run(); err != nil {
		return nil
	}

	if err := command.Run("ip", "link", "del", self.Name); err != nil {
		return fmt.Errorf("unable to delete link %s: %w", self.Name, err)
	}

	return nil
}

func NewInterface(name string) *Interface {
	return &Interface{Name: name}
}
