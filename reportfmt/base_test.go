//go:build integration

package reportfmt_test

import (
	"strings"
	"testing"
)

func TestReportPlain(t *testing.T) {
	if got, c := exerciseReport(t, "plain", "Sales"); got != "Sales" || c != 200 {
		t.Fatal(got, c)
	}
}
func TestReportMissing(t *testing.T) {
	if _, c := exerciseReport(t, "nonexistent", "Sales"); c != 404 {
		t.Fatal(c)
	}
}
func TestReportLimit(t *testing.T) {
	if _, c := exerciseReport(t, "plain", strings.Repeat("x", 120)); c != 200 {
		t.Fatal(c)
	}
}
func TestReportUnicode(t *testing.T) {
	if got, c := exerciseReport(t, "plain", "₹42 + VAT"); got != "₹42 + VAT" || c != 200 {
		t.Fatal(got, c)
	}
}
