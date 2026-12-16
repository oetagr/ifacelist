package netiface

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteTableEmpty(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteTable(&buf, nil); err != nil {
		t.Fatalf("WriteTable returned error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "INDEX") {
		t.Fatalf("header missing from empty table: %q", out)
	}
	if strings.Contains(out, "eth0") {
		t.Fatalf("unexpected row in empty table: %q", out)
	}
}
