//go:build integration

package reportfmt_test

import "testing"

func TestReportV9dotcaseRegressione0676ccecb(t *testing.T) {
	for _, tc := range []struct {
		input, want string
		status      int
	}{
		{"foo bar", "foo.bar", 200},
		{"IS_MOBILE", "is.mobile", 200},
		{"Hello World!", "hello.world", 200},
		{"--foo-bar--", "foo.bar", 200},
		{"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", "", 400},

		{"", "", 400},
	} {
		got, code := exerciseReport(t, "dotcase", tc.input)
		if got != tc.want || code != tc.status {
			t.Fatalf("BUSINESS_MISMATCH input=%q expected=%q status=%d got=%q status=%d", tc.input, tc.want, tc.status, got, code)
		}
	}
}
