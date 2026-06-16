// Package netiface collects local network interfaces into a stable,
// printable form.
package netiface

import (
	"net"
	"sort"
)

// Interface is a flattened view of a net.Interface and its addresses.
type Interface struct {
	Index        int
	Name         string
	MTU          int
	Up           bool
	Loopback     bool
	HardwareAddr string
	Addrs        []string
}

// Options controls which interfaces are collected.
type Options struct {
	UpOnly bool
}

// Collect reads the host interface table and returns entries sorted by
// interface index. Addresses are kept in CIDR form as reported by the
// kernel.
func Collect(opts Options) ([]Interface, error) {
	raw, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	out := make([]Interface, 0, len(raw))
	for _, iface := range raw {
		up := iface.Flags&net.FlagUp != 0
		if opts.UpOnly && !up {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			return nil, err
		}
		entry := Interface{
			Index:        iface.Index,
			Name:         iface.Name,
			MTU:          iface.MTU,
			Up:           up,
			Loopback:     iface.Flags&net.FlagLoopback != 0,
			HardwareAddr: iface.HardwareAddr.String(),
		}
		for _, addr := range addrs {
			entry.Addrs = append(entry.Addrs, addr.String())
		}
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Index < out[j].Index })
	return out, nil
}
