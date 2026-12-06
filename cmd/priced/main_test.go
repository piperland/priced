package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/piperland/priced"
)

func TestCLIParseAndExtract(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"Only €1.299,99"}, strings.NewReader(""), &out, &errBuf)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %s", code, errBuf.String())
	}
	if strings.TrimSpace(out.String()) != "1299.99\tEUR" {
		t.Errorf("stdout = %q, want %q", out.String(), "1299.99\tEUR")
	}

	// Stdin + JSON + Extract
	out.Reset()
	errBuf.Reset()
	code = run([]string{"-extract", "-json"}, strings.NewReader("Was $99.99, now $79.99\n"), &out, &errBuf)
	if code != 0 {
		t.Fatalf("extract code = %d, stderr = %s", code, errBuf.String())
	}
	var prices []priced.Price
	if err := json.Unmarshal(out.Bytes(), &prices); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(prices) != 2 || prices[0].Amount.String() != "99.99" || prices[1].Amount.String() != "79.99" {
		t.Errorf("unexpected extracted prices: %+v", prices)
	}

	// Ambiguous with -explain returns non-zero exit code and prints interpretations
	out.Reset()
	errBuf.Reset()
	code = run([]string{"-explain", "$1,234"}, strings.NewReader(""), &out, &errBuf)
	if code == 0 {
		t.Fatalf("expected non-zero exit code for ambiguous single price")
	}
	if !strings.Contains(out.String(), "AMBIGUOUS") || !strings.Contains(out.String(), "1234") {
		t.Errorf("expected AMBIGUOUS explanation, got %q", out.String())
	}
}
