package incapsula

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestImpervaAwsAccountIdDataSourceRead(t *testing.T) {
	tests := map[string]struct {
		statusCode     int
		responseBody   string
		expectedErrMsg string
	}{
		"Valid": {
			statusCode:   200,
			responseBody: `{"data":{"awsAccountId":"012345678901"}}`,
		},
		"PrivateOriginNotEnabled": {
			statusCode:     400,
			responseBody:   `{"errors":[{"status":400,"detail":"Private origins are not enabled","code":"PRIVATE_ORIGIN_NOT_ENABLED"}]}`,
			expectedErrMsg: "PRIVATE_ORIGIN_NOT_ENABLED: Private origins are not enabled",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/anywhere-provisioner/v3/cloud-origins/imperva-aws-account-id" || r.URL.Query().Get("caid") != "555" {
					t.Errorf("Expected /anywhere-provisioner/v3/cloud-origins/imperva-aws-account-id?caid=555, got %s?%s", r.URL.Path, r.URL.RawQuery)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(test.statusCode)
				w.Write([]byte(test.responseBody))
			}))
			defer server.Close()

			d := schema.TestResourceDataRaw(t, dataSourceIncapsulaImpervaAwsAccountId().Schema, map[string]interface{}{"account_id": "555"})
			diags := dataSourceIncapsulaImpervaAwsAccountIdRead(context.Background(), d, newCloudOriginTestClient(server.URL))

			if test.expectedErrMsg != "" {
				if !diags.HasError() || !strings.Contains(diags[0].Summary, test.expectedErrMsg) {
					t.Fatalf("Expected error containing %q, got %v", test.expectedErrMsg, diags)
				}
				if d.Id() != "" {
					t.Errorf("Expected no ID after a failed read, got %s", d.Id())
				}
				return
			}

			if diags.HasError() {
				t.Fatalf("Unexpected diags: %v", diags)
			}
			if d.Id() != "012345678901" {
				t.Errorf("Expected ID 012345678901, got %s", d.Id())
			}
			if d.Get("aws_account_id") != "012345678901" {
				t.Errorf("Expected aws_account_id 012345678901, got %v", d.Get("aws_account_id"))
			}
		})
	}
}
