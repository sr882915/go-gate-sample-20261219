//go:build integration

package reportfmt_test

import "testing"

func TestReportV8intcomma(t *testing.T) {
	for _, tc := range []struct {
		input, want string
		status      int
	}{
		{"12345", "12,345", 200},
		{"-1200", "-1,200", 200},
		{"0", "0", 200},
		{"1000", "1,000", 200},
		{"999", "999", 200},
		{"1000000000000", "1,000,000,000,000", 200},

		{"", "", 400},
	} {
		got, code := exerciseReport(t, "intcomma", tc.input)
		if got != tc.want || code != tc.status {
			t.Fatalf("BUSINESS_MISMATCH input=%q expected=%q status=%d got=%q status=%d", tc.input, tc.want, tc.status, got, code)
		}
	}
}
