package incapsula

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func abpTestClient(t *testing.T, subAccount int, seen *[]string) (*Client, func()) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		*seen = append(*seen, req.URL.Path+"?"+req.URL.RawQuery)
		rw.Write([]byte(`{"account_id": "00000000-0000-0000-0000-000000000000"}`))
	}))
	config := &Config{APIID: "foo", APIKey: "bar", BaseURL: server.URL, BaseURLAPI: server.URL, AbpSubAccountID: subAccount}
	return &Client{config: config, httpClient: &http.Client{}}, server.Close
}

func TestAbpRequestsCarryConfiguredSubAccount(t *testing.T) {
	var seen []string
	client, done := abpTestClient(t, 1234567, &seen)
	defer done()

	if _, err := client.DoJsonRequestWithHeaders(http.MethodGet, client.config.BaseURLAPI+"/botmanagement/v1/site/abc", nil, "test"); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if _, err := client.DoJsonRequestWithHeaders(http.MethodGet, client.config.BaseURLAPI+"/other/v1/thing", nil, "test"); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if seen[0] != "/botmanagement/v1/site/abc?caid=1234567" {
		t.Errorf("ABP request should carry caid, got %s", seen[0])
	}
	if seen[1] != "/other/v1/thing?" {
		t.Errorf("non-ABP request should be unchanged, got %s", seen[1])
	}
}

func TestAbpExplicitCaidIsKept(t *testing.T) {
	var seen []string
	client, done := abpTestClient(t, 1234567, &seen)
	defer done()

	params := map[string]string{"caid": "42"}
	if _, err := client.DoJsonAndQueryParamsRequestWithHeaders(http.MethodGet, client.config.BaseURLAPI+"/botmanagement/v1/", nil, params, "test"); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if seen[0] != "/botmanagement/v1/?caid=42" {
		t.Errorf("explicit caid should be kept, got %s", seen[0])
	}
}

func TestAbpWithoutSubAccountIsUnchanged(t *testing.T) {
	var seen []string
	client, done := abpTestClient(t, 0, &seen)
	defer done()

	if _, err := client.DoJsonRequestWithHeaders(http.MethodGet, client.config.BaseURLAPI+"/botmanagement/v1/site/abc", nil, "test"); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if seen[0] != "/botmanagement/v1/site/abc?" {
		t.Errorf("without abp_sub_account_id the request should be unchanged, got %s", seen[0])
	}
}

func TestAbpSubAccountIDFromEnv(t *testing.T) {
	t.Setenv("INCAPSULA_ABP_SUB_ACCOUNT_ID", "")
	if v, err := abpSubAccountIDFromEnv(); err != nil || v.(int) != 0 {
		t.Errorf("unset env should give 0, got %v %v", v, err)
	}
	t.Setenv("INCAPSULA_ABP_SUB_ACCOUNT_ID", "987")
	if v, err := abpSubAccountIDFromEnv(); err != nil || v.(int) != 987 {
		t.Errorf("env should parse, got %v %v", v, err)
	}
	t.Setenv("INCAPSULA_ABP_SUB_ACCOUNT_ID", "abc")
	if _, err := abpSubAccountIDFromEnv(); err == nil {
		t.Errorf("non-integer env should fail")
	}
}
