package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Iface is one network interface as reported by the collector or a snapshot.
type Iface struct {
	Name  string
	Index int
	MTU   int
	Flags []string
	Addrs []string
}

// Up reports whether the interface carries the up flag.
func (i Iface) Up() bool {
	for _, f := range i.Flags {
		if f == "up" {
			return true
		}
	}
	return false
}

// FlagString joins the flags with commas for table and CSV output.
func (i Iface) FlagString() string { return strings.Join(i.Flags, ",") }

// AddrString joins the addresses with commas.
func (i Iface) AddrString() string { return strings.Join(i.Addrs, ",") }

// ParseInterfaces reads tab separated snapshots from r.
func ParseInterfaces(r io.Reader) ([]Iface, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var out []Iface
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		fields := strings.Split(text, "\t")
		if len(fields) != 5 {
			return nil, fmt.Errorf("line %d: expected 5 fields, got %d", line, len(fields))
		}
		index, err := strconv.Atoi(strings.TrimSpace(fields[1]))
		if err != nil {
			return nil, fmt.Errorf("line %d: bad index: %w", line, err)
		}
		mtu, err := strconv.Atoi(strings.TrimSpace(fields[2]))
		if err != nil {
			return nil, fmt.Errorf("line %d: bad mtu: %w", line, err)
		}
		out = append(out, Iface{
			Name:  strings.TrimSpace(fields[0]),
			Index: index,
			MTU:   mtu,
			Flags: splitList(fields[3]),
			Addrs: splitList(fields[4]),
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func splitList(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Sort orders interfaces by index, then name.
func Sort(ifs []Iface) {
	sort.SliceStable(ifs, func(a, b int) bool {
		if ifs[a].Index != ifs[b].Index {
			return ifs[a].Index < ifs[b].Index
		}
		return ifs[a].Name < ifs[b].Name
	})
}

// FilterUp keeps only interfaces with the up flag.
func FilterUp(ifs []Iface) []Iface {
	out := make([]Iface, 0, len(ifs))
	for _, i := range ifs {
		if i.Up() {
			out = append(out, i)
		}
	}
	return out
}
