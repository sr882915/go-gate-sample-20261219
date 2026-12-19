//go:build integration

package reportfmt_test

import (
	"encoding/json"
	"example.org/invoices"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func exerciseReport(t *testing.T, name, input string) (string, int) {
	t.Helper()
	srv := httptest.NewServer(invoices.Handler())
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 3 * time.Second
	values := url.Values{"format": {name}, "value": {input}}
	r, e := client.Get(srv.URL + "/invoice/preview?" + values.Encode())
	if e != nil {
		t.Fatal(e)
	}
	defer r.Body.Close()
	var f invoices.Field
	if e = json.NewDecoder(r.Body).Decode(&f); e != nil {
		t.Fatal(e)
	}
	return f.Display, r.StatusCode
}
