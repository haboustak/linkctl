package networkd

import (
	"fmt"
	"net"

	"github.com/haboustak/linkctl/internal/command"
)

func linkExists(name string) (bool, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return false, fmt.Errorf("unable to list the network interfaces: %w", err)
	}

	for _, intf := range interfaces {
		if intf.Name == name {
			return true, nil
		}
	}

	return false, nil
}

func deleteLink(name string) error {
	exists, err := linkExists(name)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}

	if err := command.Run("ip", "link", "del", name); err != nil {
		return fmt.Errorf("unable to delete link %s: %w", name, err)
	}

	return nil
}
