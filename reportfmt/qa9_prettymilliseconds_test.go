//go:build integration

package reportfmt_test

import "testing"

func TestReportV9prettyMilliseconds(t *testing.T) {
	for _, tc := range []struct {
		input, want string
		status      int
	}{
		{"1337000000", "15d 11h 23m 20s", 200},
		{"1337", "1.3s", 200},
		{"133", "133ms", 200},
		{"3670", "3.6s", 200},
		{"5230", "5.2s", 200},

		{"", "", 400},
	} {
		got, code := exerciseReport(t, "prettyMilliseconds", tc.input)
		if got != tc.want || code != tc.status {
			t.Fatalf("BUSINESS_MISMATCH input=%q expected=%q status=%d got=%q status=%d", tc.input, tc.want, tc.status, got, code)
		}
	}
}
