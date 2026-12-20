package main

import (
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/haboustak/linkctl/internal/networkd"
)

var (
	showAll   bool
	terseMode bool
)

var cmdList = &Command{
	Name: "list",
	Run:  list,
	Usage: `Usage:
    linkctl [-h] list [-a] [-t]

Show systemd-networkd netdev links

Options:
    -a      show all links
    -h      show this help
    -t      only print link names
`,
}

func init() {
	cmdList.Flags.BoolVar(&showAll, "a", false, "show all links")
	cmdList.Flags.BoolVar(&terseMode, "t", false, "only print link names")
}

func ansiPad(status string) string {
	return fmt.Sprintf("%s\x1B[%16dm", status, 0)
}

func ansiColorStatus(status networkd.LinkStatus) string {
	if !IsATTY {
		return string(status)
	}

	switch status {
	case networkd.LinkEnabled:
		return fmt.Sprintf("\x1B[0;1;32m%s\x1B[0000000m", status)
	case networkd.LinkUserDefined:
		return fmt.Sprintf("\x1B[0;1;38;5;185m%s\x1B[0m", status)
	default:
		return ansiPad(string(status))
	}
}

func list(self *Command) error {
	if args := self.Flags.Args(); len(args) > 0 {
		return fmt.Errorf("unexpected argument %s", args[0])
	}

	links := networkd.ListNetDev(showAll)
	if links == nil {
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 16, 3, 4, ' ', tabwriter.TabIndent)
	if !terseMode {
		fmt.Fprintf(w, "NAME\tTYPE\t%s\tDESCRIPTION\t\n", ansiPad("STATUS"))
	}

	for _, link := range links {
		printLink(w, link)
	}

	return w.Flush()
}
func printLink(w io.Writer, link *networkd.NetDev) {
	if terseMode {
		fmt.Fprintln(w, link.Name)
	} else {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t\n",
			link.Name, link.Kind,
			ansiColorStatus(link.Status),
			link.Description)
	}
}
