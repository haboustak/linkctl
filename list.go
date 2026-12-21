package main

import (
	"bufio"
	"fmt"
	"os"

	"golang.org/x/sys/unix"

	"github.com/haboustak/linkctl/internal/networkd"
)

var (
	showAll   bool
	terseMode bool
)

const (
	minColumnWidth = 16
	columnPadding  = 4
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

func isTerminal(file *os.File) bool {
	_, err := unix.IoctlGetTermios(int(file.Fd()), unix.TCGETS)
	return err == nil
}

func colorStatus(status string) string {
	switch networkd.LinkStatus(status) {
	case networkd.LinkEnabled:
		return "\x1B[0;1;32m" + status + "\x1B[0m"
	case networkd.LinkUserDefined:
		return "\x1B[0;1;38;5;185m" + status + "\x1B[0m"
	default:
		return status
	}
}

func list(self *Command) error {
	if args := self.Flags.Args(); len(args) > 0 {
		return fmt.Errorf("unexpected argument %s", args[0])
	}

	links := networkd.ListNetDev(showAll)
	if len(links) == 0 {
		return nil
	}

	w := bufio.NewWriter(os.Stdout)
	if terseMode {
		for _, link := range links {
			fmt.Fprintln(w, link.Name)
		}
		return w.Flush()
	}

	rows := [][]string{{"NAME", "TYPE", "STATUS", "DESCRIPTION"}}
	for _, link := range links {
		rows = append(rows, []string{link.Name, link.Kind, string(link.Status), link.Description})
	}

	widths := []int{minColumnWidth, minColumnWidth, minColumnWidth}
	for _, row := range rows {
		for i := range widths {
			if width := len(row[i]) + columnPadding; width > widths[i] {
				widths[i] = width
			}
		}
	}

	color := isTerminal(os.Stdout)
	for i, row := range rows {
		status := row[2]
		if color && i > 0 {
			status = colorStatus(status)
		}
		fmt.Fprintf(w, "%-*s%-*s%s%*s%s\n",
			widths[0], row[0],
			widths[1], row[1],
			status, widths[2]-len(row[2]), "",
			row[3])
	}

	return w.Flush()
}
