package incapsula

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var validCreateResponse = `{
	"data": [{
		"id": 12345,
		"siteId": 1,
		"originDomain": "api.example.com",
		"region": "us-east-1",
		"impervaOriginDomain": "api-example-com.c123.imperva.com",
		"originConfig": {"port": 443},
		"createdAt": "2024-01-01T00:00:00Z",
		"updatedAt": "2024-01-01T00:00:00Z"
	}]
}`

var validGetResponse = `{
	"data": [{
		"id": 12345,
		"siteId": 1,
		"originDomain": "api.example.com",
		"region": "us-east-1",
		"impervaOriginDomain": "api-example-com.c123.imperva.com",
		"originConfig": {"port": 443},
		"createdAt": "2024-01-01T00:00:00Z",
		"updatedAt": "2024-01-02T00:00:00Z"
	}]
}`

var errorResponse = `{"errors": [{"status": 400, "detail": "Bad request"}]}`

func TestClientCloudOriginDomainCreate(t *testing.T) {
	tests := map[string]struct {
		statusCode     int
		responseBody   string
		expectedErr    bool
		expectedErrMsg string
	}{
		"BadConnection": {
			statusCode:     0,
			responseBody:   "",
			expectedErr:    true,
			expectedErrMsg: "Error from Incapsula service",
		},
		"BadJSON": {
			statusCode:     201,
			responseBody:   "invalid json",
			expectedErr:    true,
			expectedErrMsg: "Error parsing cloud origin domain JSON response",
		},
		"InvalidResponse": {
			statusCode:     400,
			responseBody:   errorResponse,
			expectedErr:    true,
			expectedErrMsg: "Error status code 400",
		},
		"ValidResponse": {
			statusCode:   201,
			responseBody: validCreateResponse,
			expectedErr:  false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var baseURL string
			if test.statusCode != 0 {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(test.statusCode)
					w.Write([]byte(test.responseBody))
				}))
				defer server.Close()
				baseURL = server.URL
			} else {
				baseURL = "http://invalid.test:99999"
			}

			client := &Client{
				config: &Config{
					BaseURLAPI: baseURL,
					APIID:      "test_id",
					APIKey:     "test_key",
				},
				httpClient: &http.Client{},
			}

			response, err := client.CreateCloudOriginDomain(1, "", "api.example.com", "us-east-1", 443, "TLS_1_2", "")

			if test.expectedErr && err == nil {
				t.Errorf("Expected error, got nil")
			}
			if !test.expectedErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if test.expectedErr && err != nil && test.expectedErrMsg != "" {
				if !strings.Contains(err.Error(), test.expectedErrMsg) {
					t.Errorf("Expected error containing %q, got %q", test.expectedErrMsg, err.Error())
				}
			}
			if !test.expectedErr && response == nil {
				t.Errorf("Expected response, got nil")
			}
			if !test.expectedErr && response != nil {
				if len(response.Data) == 0 {
					t.Fatal("Expected data in response, got empty")
				}
				if response.Data[0].ID != 12345 {
					t.Errorf("Expected ID 12345, got %d", response.Data[0].ID)
				}
				if response.Data[0].OriginDomain != "api.example.com" {
					t.Errorf("Expected OriginDomain api.example.com, got %s", response.Data[0].OriginDomain)
				}
			}
		})
	}
}

func TestClientCloudOriginDomainGet(t *testing.T) {
	tests := map[string]struct {
		statusCode     int
		responseBody   string
		expectedErr    bool
		expectedErrMsg string
	}{
		"BadConnection": {
			statusCode:     0,
			responseBody:   "",
			expectedErr:    true,
			expectedErrMsg: "Error from Incapsula service",
		},
		"BadJSON": {
			statusCode:     200,
			responseBody:   "invalid json",
			expectedErr:    true,
			expectedErrMsg: "Error parsing cloud origin domain JSON response",
		},
		"InvalidResponse": {
			statusCode:     404,
			responseBody:   `{"errors": [{"status": 404, "detail": "Not found"}]}`,
			expectedErr:    true,
			expectedErrMsg: "Error status code 404",
		},
		"ValidResponse": {
			statusCode:   200,
			responseBody: validGetResponse,
			expectedErr:  false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var baseURL string
			if test.statusCode != 0 {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(test.statusCode)
					w.Write([]byte(test.responseBody))
				}))
				defer server.Close()
				baseURL = server.URL
			} else {
				baseURL = "http://invalid.test:99999"
			}

			client := &Client{
				config: &Config{
					BaseURLAPI: baseURL,
					APIID:      "test_id",
					APIKey:     "test_key",
				},
				httpClient: &http.Client{},
			}

			response, err := client.GetCloudOriginDomain(1, 12345, "")

			if test.expectedErr && err == nil {
				t.Errorf("Expected error, got nil")
			}
			if !test.expectedErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if test.expectedErr && err != nil && test.expectedErrMsg != "" {
				if !strings.Contains(err.Error(), test.expectedErrMsg) {
					t.Errorf("Expected error containing %q, got %q", test.expectedErrMsg, err.Error())
				}
			}
			if !test.expectedErr && response == nil {
				t.Errorf("Expected response, got nil")
			}
			if !test.expectedErr && response != nil {
				if len(response.Data) == 0 {
					t.Fatal("Expected data in response, got empty")
				}
				if response.Data[0].Region != "us-east-1" {
					t.Errorf("Expected Region us-east-1, got %s", response.Data[0].Region)
				}
			}
		})
	}
}

func TestClientCloudOriginDomainDelete(t *testing.T) {
	tests := map[string]struct {
		statusCode     int
		responseBody   string
		expectedErr    bool
		expectedErrMsg string
	}{
		"BadConnection": {
			statusCode:     0,
			responseBody:   "",
			expectedErr:    true,
			expectedErrMsg: "Error from Incapsula service",
		},
		"InvalidResponse": {
			statusCode:     404,
			responseBody:   `{"errors": [{"status": 404, "detail": "Not found"}]}`,
			expectedErr:    true,
			expectedErrMsg: "Error status code 404",
		},
		"ValidResponse": {
			statusCode:   204,
			responseBody: "",
			expectedErr:  false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var baseURL string
			if test.statusCode != 0 {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodDelete {
						t.Errorf("Expected DELETE method, got %s", r.Method)
					}
					w.WriteHeader(test.statusCode)
					w.Write([]byte(test.responseBody))
				}))
				defer server.Close()
				baseURL = server.URL
			} else {
				baseURL = "http://invalid.test:99999"
			}

			client := &Client{
				config: &Config{
					BaseURLAPI: baseURL,
					APIID:      "test_id",
					APIKey:     "test_key",
				},
				httpClient: &http.Client{},
			}

			err := client.DeleteCloudOriginDomain(1, 12345, "")

			if test.expectedErr && err == nil {
				t.Errorf("Expected error, got nil")
			}
			if !test.expectedErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if test.expectedErr && err != nil && test.expectedErrMsg != "" {
				if !strings.Contains(err.Error(), test.expectedErrMsg) {
					t.Errorf("Expected error containing %q, got %q", test.expectedErrMsg, err.Error())
				}
			}
		})
	}
}

func TestCloudOriginDomainJSONMarshaling(t *testing.T) {
	createReq := CloudOriginDomainCreateRequest{
		OriginDomain: "api.example.com",
		Region:       "us-east-1",
		DomainConfig: &CloudOriginDomainConfig{Port: 443},
	}

	data, err := json.Marshal(createReq)
	if err != nil {
		t.Fatalf("Failed to marshal create request: %v", err)
	}

	jsonStr := string(data)
	if !strings.Contains(jsonStr, `"originDomain"`) {
		t.Errorf("Expected originDomain field, got %s", jsonStr)
	}
	if !strings.Contains(jsonStr, `"domainConfig"`) {
		t.Errorf("Expected domainConfig field, got %s", jsonStr)
	}

	var unmarshaled CloudOriginDomainCreateRequest
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal create request: %v", err)
	}

	if unmarshaled.OriginDomain != "api.example.com" {
		t.Errorf("Expected domain api.example.com, got %s", unmarshaled.OriginDomain)
	}
	if unmarshaled.Region != "us-east-1" {
		t.Errorf("Expected region us-east-1, got %s", unmarshaled.Region)
	}
	if unmarshaled.DomainConfig.Port != 443 {
		t.Errorf("Expected port 443, got %d", unmarshaled.DomainConfig.Port)
	}
}

const testVpcOriginID = "vo_AbCd1234EfGh5678IjKl90"

var privateGetResponse = `{
	"data": [{
		"id": 12345,
		"siteId": 1,
		"originDomain": "internal-alb.us-east-1.elb.amazonaws.com",
		"region": "us-east-1",
		"impervaOriginDomain": "api-example-com.c123.imperva.com",
		"originConfig": {"port": 443, "originSslProtocol": "TLS_1_2", "vpcOriginId": "vo_AbCd1234EfGh5678IjKl90"},
		"originType": "PRIVATE",
		"status": "ACTIVE",
		"createdAt": "2024-01-01T00:00:00Z",
		"updatedAt": "2024-01-02T00:00:00Z"
	}]
}`

func newCloudOriginTestClient(baseURL string) *Client {
	return &Client{
		config: &Config{
			BaseURLAPI: baseURL,
			APIID:      "test_id",
			APIKey:     "test_key",
		},
		httpClient: &http.Client{},
	}
}

func TestClientCloudOriginDomainCreatePayload(t *testing.T) {
	tests := map[string]struct {
		vpcOriginID  string
		expectedBody string
	}{
		"PublicPayloadUnchanged": {
			vpcOriginID:  "",
			expectedBody: `{"originDomain":"api.example.com","region":"us-east-1","domainConfig":{"port":443,"originSslProtocol":"TLS_1_2"}}`,
		},
		"PrivatePayloadHasVpcOriginId": {
			vpcOriginID:  testVpcOriginID,
			expectedBody: `{"originDomain":"api.example.com","region":"us-east-1","domainConfig":{"port":443,"originSslProtocol":"TLS_1_2","vpcOriginId":"vo_AbCd1234EfGh5678IjKl90"}}`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var receivedBody, receivedPath, receivedMethod string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := ioutil.ReadAll(r.Body)
				receivedBody, receivedPath, receivedMethod = string(body), r.URL.Path, r.Method
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(201)
				w.Write([]byte(validCreateResponse))
			}))
			defer server.Close()

			_, err := newCloudOriginTestClient(server.URL).CreateCloudOriginDomain(1, "", "api.example.com", "us-east-1", 443, "TLS_1_2", test.vpcOriginID)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if receivedMethod != http.MethodPost || receivedPath != "/anywhere-provisioner/v3/sites/1/cloud-origins" {
				t.Errorf("Expected POST /anywhere-provisioner/v3/sites/1/cloud-origins, got %s %s", receivedMethod, receivedPath)
			}
			if receivedBody != test.expectedBody {
				t.Errorf("Expected body %s, got %s", test.expectedBody, receivedBody)
			}
		})
	}
}

func TestClientCloudOriginDomainGetPrivateOriginFields(t *testing.T) {
	tests := map[string]struct {
		responseBody        string
		expectedVpcOriginID string
		expectedOriginType  string
		expectedStatus      string
	}{
		"PrivateOrigin": {
			responseBody:        privateGetResponse,
			expectedVpcOriginID: testVpcOriginID,
			expectedOriginType:  "PRIVATE",
			expectedStatus:      "ACTIVE",
		},
		"PublicOriginWithoutNewFields": {
			responseBody: validGetResponse,
		},
		"UnknownOriginType": {
			responseBody:       `{"data":[{"id":12345,"siteId":1,"originType":"SOMETHING_NEW","originConfig":{"port":443}}]}`,
			expectedOriginType: "SOMETHING_NEW",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(200)
				w.Write([]byte(test.responseBody))
			}))
			defer server.Close()

			response, err := newCloudOriginTestClient(server.URL).GetCloudOriginDomain(1, 12345, "")
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			origin := response.Data[0]
			if origin.OriginConfig.VpcOriginId != test.expectedVpcOriginID {
				t.Errorf("Expected vpcOriginId %q, got %q", test.expectedVpcOriginID, origin.OriginConfig.VpcOriginId)
			}
			if origin.OriginType != test.expectedOriginType {
				t.Errorf("Expected originType %q, got %q", test.expectedOriginType, origin.OriginType)
			}
			if origin.Status != test.expectedStatus {
				t.Errorf("Expected status %q, got %q", test.expectedStatus, origin.Status)
			}
		})
	}
}

func TestClientValidateVpcOrigins(t *testing.T) {
	tests := map[string]struct {
		statusCode         int
		responseBody       string
		expectedErrMsg     string
		expectedStatusCode int
		expectedCode       string
		expectedValid      bool
		expectedResultCode string
	}{
		"Valid": {
			statusCode:    200,
			responseBody:  `{"data":[{"vpcOriginId":"vo_AbCd1234EfGh5678IjKl90","valid":true}]}`,
			expectedValid: true,
		},
		"NotValidWithCode": {
			statusCode:         200,
			responseBody:       `{"data":[{"vpcOriginId":"vo_AbCd1234EfGh5678IjKl90","valid":false,"code":"RAM_INVITATION_NOT_FOUND","detail":"No pending RAM invitation"}]}`,
			expectedResultCode: "RAM_INVITATION_NOT_FOUND",
		},
		"BadRequest": {
			statusCode:         400,
			responseBody:       `{"errors":[{"status":400,"id":"abc","title":"Bad Request","detail":"Private origins are not enabled","code":"PRIVATE_ORIGIN_NOT_ENABLED"}]}`,
			expectedErrMsg:     "Error status code 400 from Incapsula service when validating VPC origins [vo_AbCd1234EfGh5678IjKl90]: PRIVATE_ORIGIN_NOT_ENABLED: Private origins are not enabled",
			expectedStatusCode: 400,
			expectedCode:       "PRIVATE_ORIGIN_NOT_ENABLED",
		},
		"ServiceUnavailable": {
			statusCode:         503,
			responseBody:       `{"errors":[{"status":503,"title":"Service Unavailable","detail":"AWS is unavailable, retrying is safe","code":"AWS_ERROR"}]}`,
			expectedErrMsg:     "Error status code 503",
			expectedStatusCode: 503,
			expectedCode:       "AWS_ERROR",
		},
		"NotFoundWithoutErrorBody": {
			statusCode:         404,
			responseBody:       `Not Found`,
			expectedErrMsg:     "Error status code 404 from Incapsula service when validating VPC origins [vo_AbCd1234EfGh5678IjKl90]: Not Found",
			expectedStatusCode: 404,
		},
		"BadJSON": {
			statusCode:     200,
			responseBody:   "invalid json",
			expectedErrMsg: "Error parsing VPC origin validation JSON response",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := ioutil.ReadAll(r.Body)
				if r.Method != http.MethodPost || r.URL.Path != "/anywhere-provisioner/v3/cloud-origins/vpc-origins/validate" {
					t.Errorf("Expected POST /anywhere-provisioner/v3/cloud-origins/vpc-origins/validate, got %s %s", r.Method, r.URL.Path)
				}
				if r.URL.Query().Get("caid") != "555" {
					t.Errorf("Expected caid 555, got %q", r.URL.RawQuery)
				}
				if r.Header.Get("x-tf-operation") != ValidateVpcOrigins {
					t.Errorf("Expected x-tf-operation %s, got %s", ValidateVpcOrigins, r.Header.Get("x-tf-operation"))
				}
				if string(body) != `{"vpcOriginIds":["vo_AbCd1234EfGh5678IjKl90"]}` {
					t.Errorf("Unexpected request body: %s", string(body))
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(test.statusCode)
				w.Write([]byte(test.responseBody))
			}))
			defer server.Close()

			results, err := newCloudOriginTestClient(server.URL).ValidateVpcOrigins("555", []string{testVpcOriginID})

			if test.expectedErrMsg != "" {
				if err == nil {
					t.Fatalf("Expected error containing %q, got nil", test.expectedErrMsg)
				}
				if !strings.Contains(err.Error(), test.expectedErrMsg) {
					t.Errorf("Expected error containing %q, got %q", test.expectedErrMsg, err.Error())
				}
				var reqErr *CloudOriginRequestError
				isReqErr := errors.As(err, &reqErr)
				if test.expectedStatusCode == 0 && isReqErr {
					t.Errorf("Expected a non-status error, got CloudOriginRequestError %+v", reqErr)
				}
				if test.expectedStatusCode != 0 {
					if !isReqErr {
						t.Fatalf("Expected CloudOriginRequestError, got %T", err)
					}
					if reqErr.StatusCode != test.expectedStatusCode || reqErr.Code != test.expectedCode {
						t.Errorf("Expected status %d code %q, got status %d code %q", test.expectedStatusCode, test.expectedCode, reqErr.StatusCode, reqErr.Code)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if len(results) != 1 || results[0].VpcOriginId != testVpcOriginID {
				t.Fatalf("Expected one result for %s, got %+v", testVpcOriginID, results)
			}
			if results[0].Valid != test.expectedValid || results[0].Code != test.expectedResultCode {
				t.Errorf("Expected valid %t code %q, got %+v", test.expectedValid, test.expectedResultCode, results[0])
			}
		})
	}
}

func TestClientGetImpervaAwsAccountId(t *testing.T) {
	tests := map[string]struct {
		statusCode        int
		responseBody      string
		expectedAccountID string
		expectedErrMsg    string
	}{
		"Valid": {
			statusCode:        200,
			responseBody:      `{"data":{"awsAccountId":"012345678901"}}`,
			expectedAccountID: "012345678901",
		},
		"PrivateOriginNotEnabled": {
			statusCode:     400,
			responseBody:   `{"errors":[{"status":400,"title":"Bad Request","detail":"Private origins are not enabled","code":"PRIVATE_ORIGIN_NOT_ENABLED"}]}`,
			expectedErrMsg: "Error status code 400 from Incapsula service when reading Imperva AWS account ID: PRIVATE_ORIGIN_NOT_ENABLED: Private origins are not enabled",
		},
		"BadJSON": {
			statusCode:     200,
			responseBody:   "invalid json",
			expectedErrMsg: "Error parsing Imperva AWS account ID JSON response",
		},
		"EmptyAccountID": {
			statusCode:     200,
			responseBody:   `{"data":{}}`,
			expectedErrMsg: "Empty Imperva AWS account ID",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/anywhere-provisioner/v3/cloud-origins/imperva-aws-account-id" {
					t.Errorf("Expected GET /anywhere-provisioner/v3/cloud-origins/imperva-aws-account-id, got %s %s", r.Method, r.URL.Path)
				}
				if r.URL.RawQuery != "" {
					t.Errorf("Expected no query without account ID, got %q", r.URL.RawQuery)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(test.statusCode)
				w.Write([]byte(test.responseBody))
			}))
			defer server.Close()

			accountID, err := newCloudOriginTestClient(server.URL).GetImpervaAwsAccountId("")

			if test.expectedErrMsg != "" {
				if err == nil {
					t.Fatalf("Expected error containing %q, got nil", test.expectedErrMsg)
				}
				if !strings.Contains(err.Error(), test.expectedErrMsg) {
					t.Errorf("Expected error containing %q, got %q", test.expectedErrMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if accountID != test.expectedAccountID {
				t.Errorf("Expected account ID %s, got %s", test.expectedAccountID, accountID)
			}
		})
	}
}
