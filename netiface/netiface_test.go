package netiface

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteTable(t *testing.T) {
	ifaces := []Interface{
		{Index: 1, Name: "lo", MTU: 65536, Up: true, Loopback: true, Addrs: []string{"127.0.0.1/8", "::1/128"}},
		{Index: 2, Name: "eth0", MTU: 1500, Up: false},
	}
	var buf bytes.Buffer
	if err := WriteTable(&buf, ifaces); err != nil {
		t.Fatalf("WriteTable returned error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "INDEX") || !strings.Contains(out, "ADDRS") {
		t.Fatalf("header missing: %q", out)
	}
	if !strings.Contains(out, "eth0") {
		t.Fatalf("row missing: %q", out)
	}
	if !strings.Contains(out, "127.0.0.1/8,::1/128") {
		t.Fatalf("address list not joined: %q", out)
	}
	if !strings.Contains(out, "no") {
		t.Fatalf("down interface not labelled: %q", out)
	}
}

func TestUpLabel(t *testing.T) {
	cases := []struct {
		up   bool
		want string
	}{
		{true, "yes"},
		{false, "no"},
	}
	for _, tc := range cases {
		if got := upLabel(tc.up); got != tc.want {
			t.Fatalf("upLabel(%v) = %q, want %q", tc.up, got, tc.want)
		}
	}
}

func TestCollectSorted(t *testing.T) {
	ifaces, err := Collect(Options{})
	if err != nil {
		t.Fatalf("Collect returned error: %v", err)
	}
	for i := 1; i < len(ifaces); i++ {
		if ifaces[i-1].Index > ifaces[i].Index {
			t.Fatalf("interfaces not sorted by index: %d before %d", ifaces[i-1].Index, ifaces[i].Index)
		}
	}
}
