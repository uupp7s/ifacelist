# ifacelist

ifacelist prints the network interfaces of the local machine as a stable, aligned table. The output of `ip addr` changes shape between hosts and is awkward to diff or archive; here every run produces the same columns in the same order.

## What it does

- Lists name, index, MTU, flags, and addresses for each interface.
- Sorts by interface index, then name, so two runs on the same host line up.
- `--up-only` drops interfaces without the `up` flag.
- `--csv` emits a header row plus one record per interface for spreadsheets.
- `--source PATH` reads a saved snapshot instead of the live system; `-` means stdin.

## Snapshot format

Lines are tab separated, five fields: name, index, MTU, comma separated flags, comma separated addresses. Blank lines and lines starting with `#` are skipped.

	eth0	2	1500	up,broadcast	192.0.2.10/24,fe80::1/64

## Usage

	go run . --up-only
	go run . --csv > interfaces.csv
	go run . --source snapshot.tsv --up-only

Table output:

	NAME  INDEX  MTU   FLAGS        ADDRESSES
	eth0  2      1500  up,broadcast 192.0.2.10/24

## Caveats

- Addresses come from the standard library and are not de-duplicated across interfaces.
- Flags are lowercase strings and the `up` check is an exact match.
- A malformed snapshot line aborts the run with exit code 1 and the line number.

## Tests

	go test ./...
