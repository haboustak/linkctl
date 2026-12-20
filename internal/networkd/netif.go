package networkd

import (
	"fmt"
	"net"
	"os/exec"

	"github.com/haboustak/linkctl/internal/command"
)

type Interface struct {
	Name  string
	NetIf *net.Interface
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
	intf := Interface{Name: name}

	netif, err := net.InterfaceByName(name)
	if err == nil {
		// TODO log
		intf.NetIf = netif
	}

	return &intf
}
