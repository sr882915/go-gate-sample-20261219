package reportfmt_test

import (
	"example.org/invoices/reportfmt"
	"strings"
	"testing"
)

func TestPlain(t *testing.T) {
	if got, c := reportfmt.Apply("plain", "Invoice"); got != "Invoice" || c != 200 {
		t.Fatal(got, c)
	}
	if _, c := reportfmt.Apply("plain", strings.Repeat("x", 121)); c != 400 {
		t.Fatal(c)
	}
}
