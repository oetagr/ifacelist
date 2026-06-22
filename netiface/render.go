package netiface

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Header lists the table columns in display order.
var Header = []string{"INDEX", "NAME", "MTU", "UP", "ADDRS"}

// WriteTable renders ifaces as an aligned table. Interfaces without
// addresses show a single dash in the address column.
func WriteTable(w io.Writer, ifaces []Interface) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, strings.Join(Header, "\t"))
	for _, iface := range ifaces {
		addrs := "-"
		if len(iface.Addrs) > 0 {
			addrs = strings.Join(iface.Addrs, ",")
		}
		fmt.Fprintf(tw, "%d\t%s\t%d\t%s\t%s\n", iface.Index, iface.Name, iface.MTU, upLabel(iface.Up), addrs)
	}
	return tw.Flush()
}

func upLabel(up bool) string {
	if up {
		return "yes"
	}
	return "no"
}
