package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"
)

var csvHeader = []string{"name", "index", "mtu", "flags", "addresses"}

// WriteTable renders an aligned table with a header row.
func WriteTable(w io.Writer, ifs []Iface) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "NAME\tINDEX\tMTU\tFLAGS\tADDRESSES"); err != nil {
		return err
	}
	for _, i := range ifs {
		flags := i.FlagString()
		if flags == "" {
			flags = "-"
		}
		addr := i.AddrString()
		if addr == "" {
			addr = "-"
		}
		if _, err := fmt.Fprintf(tw, "%s\t%d\t%d\t%s\t%s\n", i.Name, i.Index, i.MTU, flags, addr); err != nil {
			return err
		}
	}
	return tw.Flush()
}

// WriteCSV renders one record per interface with a stable header.
func WriteCSV(w io.Writer, ifs []Iface) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(csvHeader); err != nil {
		return err
	}
	for _, i := range ifs {
		rec := []string{i.Name, strconv.Itoa(i.Index), strconv.Itoa(i.MTU), i.FlagString(), i.AddrString()}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
