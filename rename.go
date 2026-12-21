package main

import (
	"errors"
	"fmt"

	"github.com/haboustak/linkctl/internal/networkd"
)

var cmdRename = &Command{
	Name: "rename",
	Run:  rename,
	Usage: `Usage:
    linkctl [-h] rename LINK [NEWNAME]

Rename a netdev link

Arguments:
    LINK        name of the link to rename
    NEWNAME     new name for the link. If not specified the link is
                reset to its default name.

Options:
    -h          show this help
`,
}

func rename(self *Command) error {
	args := self.Flags.Args()

	if len(args) < 1 {
		return errors.New("you must provide the name of the link to rename")
	} else if len(args) > 2 {
		return fmt.Errorf("unexpected argument %s", args[2])
	}
	oldName := args[0]

	netdev, ok := networkd.GetNetDev(oldName)
	if !ok {
		return fmt.Errorf("no link with the name %s", oldName)
	}

	newName := ""
	if len(args) > 1 {
		newName = args[1]
	}

	if err := netdev.Rename(newName); err != nil {
		return fmt.Errorf("rename %s failed: %w", oldName, err)
	}

	if err := networkd.Restart(); err != nil {
		return fmt.Errorf("failed to restart systemd-networkd: %w", err)
	}

	return nil
}
