package main

import (
	"errors"
	"flag"
	"fmt"
	"golang.org/x/sys/unix"
	"os"
	"runtime/debug"
)

var IsATTY bool

type Command struct {
	Name  string
	Run   func(cmd *Command) error
	Flags flag.FlagSet
	Usage string
}

var commands = []*Command{
	cmdList,
	cmdEnable,
	cmdDisable,
	cmdRename,
}

func init() {
	// HACK unix (Linux?) only
	_, err := unix.IoctlGetTermios(int(os.Stdout.Fd()), unix.TCGETS)
	IsATTY = err == nil
}

func main() {
	var showHelp bool
	var version bool

	flag.BoolVar(&showHelp, "h", false, "show help")
	flag.BoolVar(&showAll, "a", false, "show all links")
	flag.BoolVar(&terseMode, "t", false, "only print link names")
	flag.BoolVar(&version, "version", false, "print version information")

	flag.Usage = func() {
		usageError(defaultUsage)
	}
	flag.Parse()
	args := flag.Args()

	if showHelp && len(args) == 0 {
		printHelp(defaultUsage)
	} else if version {
		printVersion()
	}

	command := "list"
	if len(args) > 0 {
		command = args[0]
		args = args[1:]
	}

	cmdFound := false
	for _, cmd := range commands {
		if cmd.Name != command {
			continue
		}

		if showHelp {
			printHelp(cmd.Usage)
		}

		// Usage is printed below, so that a request for help goes to
		// stdout and a bad flag goes to stderr
		cmd.Flags.Usage = func() {}
		if err := cmd.Flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				printHelp(cmd.Usage)
			}
			usageError(cmd.Usage)
		}

		if err := cmd.Run(cmd); err != nil {
			fmt.Fprintf(os.Stderr, "linkctl: %v\n", err)
			os.Exit(1)
		}
		cmdFound = true
		break
	}

	if !cmdFound {
		fmt.Fprintf(os.Stderr, "linkctl: unknown operation \"%s\", try \"linkctl -h\"\n", command)
		os.Exit(1)
	}
}

var defaultUsage = `linkctl is a tool for managing systemd-networkd virtual interfaces

Usage:
    linkctl [-h] [-a] [-t] [-version] COMMAND [arguments]

Options:
   -a           show all links
   -h           show this help
   -t           only print link names
   -version     print version information

Commands:
    list        list netdev links
    enable      enable a netdev link
    disable     disable a netdev link
    rename      rename a netdev link
`

// printHelp prints usage that the user asked for
func printHelp(usage string) {
	fmt.Fprint(os.Stdout, usage)
	os.Exit(0)
}

// usageError prints usage in response to invalid arguments
func usageError(usage string) {
	fmt.Fprint(os.Stderr, usage)
	os.Exit(1)
}

// Get the embedded build-time version
func buildVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

func printVersion() {
	fmt.Fprintf(os.Stdout, "linkctl %s\n", buildVersion())
	os.Exit(0)
}
