package main

import (
	"fmt"

	"github.com/haboustak/linkctl/internal/networkd"
)

var cmdDisable = &Command{
	Name: "disable",
	Run:  disable,
	Usage: `Usage:
    linkctl [-h] disable LINK

Disable a netdev link

Arguments:
    LINK    name of the link to disable

Options:
    -h      show this help
`,
}

func init() {
}

func disable(self *Command) error {
	args := self.Flags.Args()

	if len(args) < 1 {
		return fmt.Errorf("you must provide the name of the link to disable")
	} else if len(args) > 1 {
		return fmt.Errorf("unexpected argument %s", args[1])
	}

	netdev, ok := networkd.GetNetDev(args[0])
	if !ok {
		return fmt.Errorf("no link with the name %s", args[0])
	}

	if err := netdev.Disable(); err != nil {
		return fmt.Errorf("disable %s failed: %w", args[0], err)
	}

	if err := networkd.Restart(); err != nil {
		return fmt.Errorf("failed to restart systemd-networkd: %w", err)
	}

	return nil
}
