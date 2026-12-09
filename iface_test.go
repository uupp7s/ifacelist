package main

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleSnapshot = "# name\tindex\tmtu\tflags\taddresses\n" +
	"lo\t1\t65536\tup,loopback\t127.0.0.1/8\n" +
	"eth0\t2\t1500\tup,broadcast\t192.0.2.10/24,fe80::1/64\n" +
	"eth1\t3\t1500\tdown\t-\n"

func TestParseInterfaces(t *testing.T) {
	ifs, err := ParseInterfaces(strings.NewReader(sampleSnapshot))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(ifs) != 3 {
		t.Fatalf("got %d interfaces, want 3", len(ifs))
	}
	if ifs[1].Name != "eth0" || ifs[1].MTU != 1500 {
		t.Fatalf("unexpected record: %+v", ifs[1])
	}
	if len(ifs[1].Addrs) != 2 {
		t.Fatalf("got %d addresses, want 2", len(ifs[1].Addrs))
	}
	if len(ifs[2].Addrs) != 0 {
		t.Fatalf("dash should produce no addresses, got %v", ifs[2].Addrs)
	}
}

func TestParseInterfacesErrors(t *testing.T) {
	cases := map[string]string{
		"field count": "eth0\t2\t1500\tup\n",
		"bad index":   "eth0\tx\t1500\tup\t-\n",
		"bad mtu":     "eth0\t2\tbig\tup\t-\n",
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseInterfaces(strings.NewReader(input)); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
}

func TestSortAndFilter(t *testing.T) {
	ifs, err := ParseInterfaces(strings.NewReader(sampleSnapshot))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	Sort(ifs)
	if ifs[0].Name != "lo" || ifs[1].Name != "eth0" {
		t.Fatalf("unexpected order: %v", []string{ifs[0].Name, ifs[1].Name})
	}
	up := FilterUp(ifs)
	if len(up) != 2 {
		t.Fatalf("got %d up interfaces, want 2", len(up))
	}
	for _, i := range up {
		if i.Name == "eth1" {
			t.Fatalf("down interface kept: %+v", i)
		}
	}
}

func TestWriteCSV(t *testing.T) {
	ifs, err := ParseInterfaces(strings.NewReader(sampleSnapshot))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var buf bytes.Buffer
	if err := WriteCSV(&buf, ifs); err != nil {
		t.Fatalf("csv: %v", err)
	}
	records, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatalf("read csv: %v", err)
	}
	if len(records) != 4 {
		t.Fatalf("got %d rows, want 4", len(records))
	}
	if records[0][0] != "name" || records[2][0] != "eth0" {
		t.Fatalf("unexpected rows: %v", records)
	}
}

func TestWriteTable(t *testing.T) {
	ifs, err := ParseInterfaces(strings.NewReader(sampleSnapshot))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var buf bytes.Buffer
	if err := WriteTable(&buf, ifs); err != nil {
		t.Fatalf("table: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"NAME", "INDEX", "MTU", "eth0", "eth1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("table missing %q:\n%s", want, out)
		}
	}
}

func TestRunUpOnlyFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "snapshot.tsv")
	if err := os.WriteFile(path, []byte(sampleSnapshot), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	var out, errBuf bytes.Buffer
	code := Run([]string{"--up-only", "--csv", "--source", path}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errBuf.String())
	}
	if strings.Contains(out.String(), "eth1") {
		t.Fatalf("down interface leaked into output:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "eth0") {
		t.Fatalf("missing eth0:\n%s", out.String())
	}
}

func TestRunErrors(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"--nope"}, &out, &errBuf); code != 2 {
		t.Fatalf("unknown flag: exit %d, want 2", code)
	}
	errBuf.Reset()
	missing := filepath.Join(t.TempDir(), "missing.tsv")
	if code := Run([]string{"--source", missing}, &out, &errBuf); code != 1 {
		t.Fatalf("missing file: exit %d, want 1", code)
	}
}
