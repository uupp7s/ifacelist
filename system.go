package main

import "net"

// Collect reads the live interface table through the standard library.
func Collect() ([]Iface, error) {
	raw, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	out := make([]Iface, 0, len(raw))
	for _, iface := range raw {
		addrs, err := iface.Addrs()
		if err != nil {
			return nil, err
		}
		out = append(out, Iface{
			Name:  iface.Name,
			Index: iface.Index,
			MTU:   iface.MTU,
			Flags: flagNames(iface.Flags),
			Addrs: addrStrings(addrs),
		})
	}
	return out, nil
}

func flagNames(f net.Flags) []string {
	var out []string
	if f&net.FlagUp != 0 {
		out = append(out, "up")
	}
	if f&net.FlagBroadcast != 0 {
		out = append(out, "broadcast")
	}
	if f&net.FlagLoopback != 0 {
		out = append(out, "loopback")
	}
	if f&net.FlagPointToPoint != 0 {
		out = append(out, "pointtopoint")
	}
	if f&net.FlagMulticast != 0 {
		out = append(out, "multicast")
	}
	if f&net.FlagRunning != 0 {
		out = append(out, "running")
	}
	return out
}

func addrStrings(addrs []net.Addr) []string {
	out := make([]string, 0, len(addrs))
	for _, a := range addrs {
		out = append(out, a.String())
	}
	return out
}
