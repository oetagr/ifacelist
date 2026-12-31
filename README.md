# ifacelist

ifacelist prints the local interface table — index, name, MTU, link
state, and every assigned address — as aligned columns that stay stable
between runs.

## Quick start

Clone the repository and run the command directly:

```
git clone https://github.com/oetagr/ifacelist
cd ifacelist
go run . --up-only
```

Sample output on a small Linux host:

```
INDEX  NAME   MTU    UP   ADDRS
1      lo     65536  yes  127.0.0.1/8,::1/128
2      eth0   1500   yes  192.168.1.24/24,fe80::1c2b:3aff:fe4d:9a10/64
3      wg0    1420   no   -
```

Rows are sorted by interface index, so diffing two runs is safe.

## How it works

The collector walks net.Interfaces(), keeps the flags that matter, and
resolves addresses through Interface.Addrs. Raw CIDR strings are passed
through untouched; nothing is re-parsed or reformatted.

The renderer uses text/tabwriter, which pads each column to the widest
cell. Interfaces without addresses print a single dash.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| --up-only | false | skip interfaces whose link state is down |
| -h, --help | | print the flag summary |

Exit code 0 means the table was written; exit code 1 means the host
interface table could not be read. A run where --up-only filters every
interface still prints the header and exits 0.

## Output format

Every row has five columns: index, name, MTU, up (yes/no), and a
comma-separated address list. Column widths adapt to the data, so piping
the output into column -t is unnecessary.

## Project layout

```
main.go                  flag parsing and exit codes
netiface/netiface.go     collection and sorting
netiface/render.go       tabwriter rendering
netiface/netiface_test.go
```

## Development

```
go vet ./...
go test ./...
```

The module has no dependencies outside the standard library and builds
without cgo.

## Limitations

Interface data is a point-in-time snapshot; the tool does not watch for
link changes. Address order follows the kernel, not the tool.

## License

MIT. See LICENSE.
