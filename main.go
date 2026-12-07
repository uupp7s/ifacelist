package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const usageText = "usage: ifacelist [--up-only] [--csv] [--source PATH]"

// Run executes the CLI and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ifacelist", flag.ContinueOnError)
	fs.SetOutput(stderr)
	upOnly := fs.Bool("up-only", false, "only list interfaces that are administratively up")
	asCSV := fs.Bool("csv", false, "emit CSV instead of an aligned table")
	source := fs.String("source", "", "read interface data from PATH instead of the running system")
	fs.Usage = func() {
		fmt.Fprintln(stderr, usageText)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	ifaces, err := load(*source)
	if err != nil {
		fmt.Fprintf(stderr, "ifacelist: %v\n", err)
		return 1
	}
	if *upOnly {
		ifaces = FilterUp(ifaces)
	}
	Sort(ifaces)
	if *asCSV {
		err = WriteCSV(stdout, ifaces)
	} else {
		err = WriteTable(stdout, ifaces)
	}
	if err != nil {
		fmt.Fprintf(stderr, "ifacelist: %v\n", err)
		return 1
	}
	return 0
}

func load(source string) ([]Iface, error) {
	switch source {
	case "":
		return Collect()
	case "-":
		return ParseInterfaces(os.Stdin)
	}
	f, err := os.Open(source)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseInterfaces(f)
}

func main() {
	os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr))
}
