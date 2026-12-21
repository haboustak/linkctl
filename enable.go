package main

import (
	"fmt"

	"github.com/haboustak/linkctl/internal/networkd"
)

var cmdEnable = &Command{
	Name: "enable",
	Run:  enable,
	Usage: `Usage:
    linkctl [-h] enable LINK

Enable a netdev link

Arguments:
    LINK    name of the link to enable

Options:
    -h      show this help
`,
}

func enable(self *Command) error {
	args := self.Flags.Args()

	if len(args) < 1 {
		return fmt.Errorf("you must provide the name of the link to enable")
	} else if len(args) > 1 {
		return fmt.Errorf("unexpected argument %s", args[1])
	}

	netdev, ok := networkd.GetNetDev(args[0])
	if !ok {
		return fmt.Errorf("no link with the name %s", args[0])
	}

	if err := netdev.Enable(); err != nil {
		return fmt.Errorf("enable %s failed: %w", args[0], err)
	}

	if err := networkd.Restart(); err != nil {
		return fmt.Errorf("failed to restart systemd-networkd: %w", err)
	}

	return nil
}
