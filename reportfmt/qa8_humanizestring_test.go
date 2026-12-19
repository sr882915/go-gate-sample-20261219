//go:build integration

package reportfmt_test

import "testing"

func TestReportV8humanizeString(t *testing.T) {
	for _, tc := range []struct {
		input, want string
		status      int
	}{
		{"fooBar", "Foo bar", 200},
		{"order_total", "Order total", 200},
		{"Invoice-Due", "Invoice due", 200},
		{"fooBar-Baz_Faz", "Foo bar baz faz", 200},
		{"x", "X", 200},

		{"", "", 400},
	} {
		got, code := exerciseReport(t, "humanizeString", tc.input)
		if got != tc.want || code != tc.status {
			t.Fatalf("BUSINESS_MISMATCH input=%q expected=%q status=%d got=%q status=%d", tc.input, tc.want, tc.status, got, code)
		}
	}
}
