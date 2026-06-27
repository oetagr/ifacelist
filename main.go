// Command ifacelist prints local network interfaces as a stable table.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/oetagr/ifacelist/netiface"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ifacelist:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("ifacelist", flag.ContinueOnError)
	fs.SetOutput(stdout)
	upOnly := fs.Bool("up-only", false, "list only interfaces that are up")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ifaces, err := netiface.Collect(netiface.Options{UpOnly: *upOnly})
	if err != nil {
		return err
	}
	if len(ifaces) == 0 {
		fmt.Fprintln(stdout, "no interfaces matched")
		return nil
	}
	return netiface.WriteTable(stdout, ifaces)
}
