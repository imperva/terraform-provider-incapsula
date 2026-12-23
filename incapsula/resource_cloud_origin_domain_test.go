package incapsula

import (
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccIncapsulaCloudOriginDomainBasic(t *testing.T) {
	testName := "tf-test-cloud-origin-basic"
	domain := fmt.Sprintf("%s.example.com", testName)
	resourceName := "incapsula_cloud_origin_domain.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCloudOriginDomainDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudOriginDomainConfigBasic(testName, domain),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudOriginDomainExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "domain", domain),
					resource.TestCheckResourceAttr(resourceName, "region", "us-east-1"),
					resource.TestCheckResourceAttr(resourceName, "port", "443"),
					resource.TestCheckResourceAttr(resourceName, "origin_ssl_protocol", "TLS_1_2"),
					resource.TestCheckResourceAttrSet(resourceName, "imperva_origin_domain"),
					resource.TestCheckResourceAttr(resourceName, "origin_type", "PUBLIC"),
					resource.TestCheckResourceAttr(resourceName, "status", ""),
					resource.TestCheckResourceAttrSet(resourceName, "created_at"),
					resource.TestCheckResourceAttrSet(resourceName, "updated_at"),
				),
			},
		},
	})
}

func TestAccIncapsulaCloudOriginDomainImport(t *testing.T) {
	testName := "tf-test-cloud-origin-import"
	domain := fmt.Sprintf("%s.example.com", testName)
	resourceName := "incapsula_cloud_origin_domain.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCloudOriginDomainDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudOriginDomainConfigBasic(testName, domain),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudOriginDomainExists(resourceName),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceName]
					if !ok {
						return "", fmt.Errorf("Not found: %s", resourceName)
					}
					// Import ID format: site_id/origin_id
					return rs.Primary.ID, nil
				},
			},
		},
	})
}

func TestAccIncapsulaCloudOriginDomainDelete(t *testing.T) {
	testName := "tf-test-cloud-origin-delete"
	domain := fmt.Sprintf("%s.example.com", testName)
	resourceName := "incapsula_cloud_origin_domain.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCloudOriginDomainDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudOriginDomainConfigBasic(testName, domain),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudOriginDomainExists(resourceName),
				),
			},
		},
	})
}

func testAccCheckCloudOriginDomainExists(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("Not found: %s", name)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("Cloud origin domain ID is not set")
		}

		// Parse the composite ID: account_id/site_id/origin_id
		parts := strings.Split(rs.Primary.ID, "/")
		if len(parts) != 3 {
			return fmt.Errorf("Invalid cloud origin domain ID format: %s", rs.Primary.ID)
		}

		accountID := parts[0]

		siteID, err := strconv.Atoi(parts[1])
		if err != nil {
			return fmt.Errorf("Invalid site ID in resource ID: %s", parts[1])
		}

		originID, err := strconv.Atoi(parts[2])
		if err != nil {
			return fmt.Errorf("Invalid origin ID in resource ID: %s", parts[2])
		}

		client := testAccProvider.Meta().(*Client)

		response, err := client.GetCloudOriginDomain(siteID, originID, accountID)
		if err != nil {
			return fmt.Errorf("Error getting cloud origin domain: %s", err)
		}

		if response == nil {
			return fmt.Errorf("Cloud origin domain not found")
		}

		return nil
	}
}

func testAccCheckCloudOriginDomainDestroy(s *terraform.State) error {
	client := testAccProvider.Meta().(*Client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "incapsula_cloud_origin_domain" {
			continue
		}

		if rs.Primary.ID == "" {
			continue
		}

		// Parse the composite ID: account_id/site_id/origin_id
		parts := strings.Split(rs.Primary.ID, "/")
		if len(parts) != 3 {
			continue
		}

		accountID := parts[0]

		siteID, err := strconv.Atoi(parts[1])
		if err != nil {
			continue
		}

		originID, err := strconv.Atoi(parts[2])
		if err != nil {
			continue
		}

		response, err := client.GetCloudOriginDomain(siteID, originID, accountID)
		if err == nil && response != nil {
			return fmt.Errorf("Cloud origin domain still exists: %s", rs.Primary.ID)
		}
	}

	return nil
}

func testAccCheckCloudOriginDomainConfigBasic(testName, domain string) string {
	return fmt.Sprintf(`
resource "incapsula_site" "test" {
  domain = "%s"
}

resource "incapsula_cloud_origin_domain" "test" {
  site_id             = incapsula_site.test.id
  domain              = "%s"
  region              = "us-east-1"
  port                = 443
  origin_ssl_protocol = "TLS_1_2"
}
`, testName+".com", domain)
}

func TestAccIncapsulaCloudOriginDomainPrivate(t *testing.T) {
	vpcOriginID := os.Getenv("INCAPSULA_TEST_VPC_ORIGIN_ID")
	if vpcOriginID == "" {
		t.Skip("Skipping test: INCAPSULA_TEST_VPC_ORIGIN_ID must be set to a CloudFront VPC origin shared with the Imperva AWS account through AWS RAM")
	}
	// The ALB/NLB DNS name behind the VPC origin, and its region.
	domain := os.Getenv("INCAPSULA_TEST_VPC_ORIGIN_DOMAIN")
	if domain == "" {
		domain = "tf-test-cloud-origin-private.example.com"
	}
	region := os.Getenv("INCAPSULA_TEST_VPC_ORIGIN_REGION")
	if region == "" {
		region = "us-east-1"
	}
	resourceName := "incapsula_cloud_origin_domain.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCloudOriginDomainDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudOriginDomainConfigPrivate("tf-test-cloud-origin-private", domain, region, vpcOriginID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudOriginDomainExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "vpc_origin_id", vpcOriginID),
					resource.TestCheckResourceAttr(resourceName, "origin_type", "PRIVATE"),
					resource.TestCheckResourceAttrSet(resourceName, "status"),
					resource.TestCheckResourceAttrSet(resourceName, "imperva_origin_domain"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckCloudOriginDomainConfigPrivate(testName, domain, region, vpcOriginID string) string {
	return fmt.Sprintf(`
resource "incapsula_site_v3" "test" {
  name       = "%s"
  type       = "PUBLIC_CLOUD"
  cloud_type = "AWS"
}

resource "incapsula_cloud_origin_domain" "test" {
  account_id          = incapsula_site_v3.test.account_id
  site_id             = incapsula_site_v3.test.id
  domain              = "%s"
  region              = "%s"
  port                = 443
  origin_ssl_protocol = "TLS_1_2"
  vpc_origin_id       = "%s"
}
`, testName, domain, region, vpcOriginID)
}

func TestCloudOriginDomainVpcOriginIDValidation(t *testing.T) {
	tests := map[string]struct {
		value       string
		expectValid bool
	}{
		"EmptyMeansPublic":   {value: "", expectValid: true},
		"Valid":              {value: "vo_AbCd1234EfGh5678IjKl90", expectValid: true},
		"MaxLength":          {value: "vo_" + strings.Repeat("a", 61), expectValid: true},
		"TooLong":            {value: "vo_" + strings.Repeat("a", 62), expectValid: false},
		"MissingPrefix":      {value: "AbCd1234", expectValid: false},
		"PrefixOnly":         {value: "vo_", expectValid: false},
		"WrongSeparator":     {value: "vo-AbCd1234", expectValid: false},
		"UppercasePrefix":    {value: "VO_AbCd1234", expectValid: false},
		"SpecialCharacter":   {value: "vo_AbCd-1234", expectValid: false},
		"LeadingWhitespace":  {value: " vo_AbCd1234", expectValid: false},
		"TrailingWhitespace": {value: "vo_AbCd1234 ", expectValid: false},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, errs := validateVpcOriginID(test.value, "vpc_origin_id")
			if test.expectValid && len(errs) > 0 {
				t.Errorf("Expected %q to be valid, got %v", test.value, errs)
			}
			if !test.expectValid && len(errs) == 0 {
				t.Errorf("Expected %q to be invalid", test.value)
			}
		})
	}
}

func TestCloudOriginDomainPrivateOriginSchema(t *testing.T) {
	r := resourceCloudOriginDomain()

	vpcOriginID := r.Schema["vpc_origin_id"]
	if !vpcOriginID.Optional || !vpcOriginID.ForceNew || vpcOriginID.Computed || vpcOriginID.ValidateFunc == nil {
		t.Errorf("Expected vpc_origin_id Optional, ForceNew, not Computed, with ValidateFunc, got %+v", vpcOriginID)
	}
	for _, f := range []string{"origin_type", "status"} {
		if !r.Schema[f].Computed || r.Schema[f].Optional {
			t.Errorf("Expected %s to be Computed only", f)
		}
	}
	if r.Timeouts == nil || r.Timeouts.Create == nil || *r.Timeouts.Create != 5*time.Minute {
		t.Errorf("Expected a 5m default create timeout, got %+v", r.Timeouts)
	}
}

func TestClassifyVpcOriginValidation(t *testing.T) {
	result := func(valid bool, code string) []VpcOriginValidationResult {
		return []VpcOriginValidationResult{{VpcOriginId: testVpcOriginID, Valid: valid, Code: code, Detail: "some detail"}}
	}
	tests := map[string]struct {
		results         []VpcOriginValidationResult
		err             error
		expectNil       bool
		expectRetryable bool
		expectContains  []string
	}{
		"Valid":                  {results: result(true, ""), expectNil: true},
		"RamInvitationNotFound":  {results: result(false, "RAM_INVITATION_NOT_FOUND"), expectRetryable: true, expectContains: []string{`vpc_origin_id "vo_AbCd1234EfGh5678IjKl90" cannot be used: RAM_INVITATION_NOT_FOUND: some detail`}},
		"VpcOriginNotAccessible": {results: result(false, "VPC_ORIGIN_NOT_ACCESSIBLE"), expectRetryable: true, expectContains: []string{"VPC_ORIGIN_NOT_ACCESSIBLE"}},
		"InvalidVpcOriginId":     {results: result(false, "INVALID_VPC_ORIGIN_ID"), expectContains: []string{testVpcOriginID, "INVALID_VPC_ORIGIN_ID", "some detail"}},
		"VpcOriginInUse":         {results: result(false, "VPC_ORIGIN_IN_USE"), expectContains: []string{"VPC_ORIGIN_IN_USE"}},
		"RamInvitationExpired":   {results: result(false, "RAM_INVITATION_EXPIRED"), expectContains: []string{"RAM_INVITATION_EXPIRED"}},
		"UnknownCode":            {results: result(false, "SOMETHING_NEW"), expectContains: []string{"SOMETHING_NEW"}},
		"ResultForAnotherIdOnly": {
			results:        []VpcOriginValidationResult{{VpcOriginId: "vo_other", Valid: true}},
			expectContains: []string{testVpcOriginID, "no result"},
		},
		"EmptyResults":       {results: nil, expectContains: []string{"no result"}},
		"ServiceUnavailable": {err: &CloudOriginRequestError{StatusCode: 503, Action: "validating", Message: "retrying is safe"}, expectRetryable: true, expectContains: []string{"503"}},
		"WrappedUnavailable": {err: fmt.Errorf("wrapped: %w", &CloudOriginRequestError{StatusCode: 503}), expectRetryable: true},
		"PrivateOriginNotEnabled": {
			err:            &CloudOriginRequestError{StatusCode: 400, Code: "PRIVATE_ORIGIN_NOT_ENABLED", Action: "validating", Message: "PRIVATE_ORIGIN_NOT_ENABLED: not enabled in this environment"},
			expectContains: []string{"400", "PRIVATE_ORIGIN_NOT_ENABLED"},
		},
		"Unauthorized":        {err: &CloudOriginRequestError{StatusCode: 401}},
		"Forbidden":           {err: &CloudOriginRequestError{StatusCode: 403}},
		"NotFoundOnOldApi":    {err: &CloudOriginRequestError{StatusCode: 404}, expectContains: []string{"404"}},
		"InternalServerError": {err: &CloudOriginRequestError{StatusCode: 500}},
		"NetworkError":        {err: errors.New("connection refused"), expectContains: []string{"connection refused"}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			retryErr := classifyVpcOriginValidation(testVpcOriginID, test.results, test.err)
			if test.expectNil {
				if retryErr != nil {
					t.Fatalf("Expected nil, got %v", retryErr.Err)
				}
				return
			}
			if retryErr == nil {
				t.Fatal("Expected an error, got nil")
			}
			if retryErr.Retryable != test.expectRetryable {
				t.Errorf("Expected retryable %t, got %t (%v)", test.expectRetryable, retryErr.Retryable, retryErr.Err)
			}
			for _, s := range test.expectContains {
				if !strings.Contains(retryErr.Err.Error(), s) {
					t.Errorf("Expected error containing %q, got %q", s, retryErr.Err.Error())
				}
			}
		})
	}
}

type cloudOriginFakeReply struct {
	status int
	body   string
}

func TestCloudOriginDomainCreateFlow(t *testing.T) {
	const validatePath = "/anywhere-provisioner/v3/cloud-origins/vpc-origins/validate"
	const createPath = "/anywhere-provisioner/v3/sites/1/cloud-origins"
	const getPath = "/anywhere-provisioner/v3/sites/1/cloud-origins/12345"

	valid := cloudOriginFakeReply{200, `{"data":[{"vpcOriginId":"vo_AbCd1234EfGh5678IjKl90","valid":true}]}`}
	notFound := cloudOriginFakeReply{200, `{"data":[{"vpcOriginId":"vo_AbCd1234EfGh5678IjKl90","valid":false,"code":"RAM_INVITATION_NOT_FOUND","detail":"no invitation yet"}]}`}
	inUse := cloudOriginFakeReply{200, `{"data":[{"vpcOriginId":"vo_AbCd1234EfGh5678IjKl90","valid":false,"code":"VPC_ORIGIN_IN_USE","detail":"used by another origin"}]}`}
	unavailable := cloudOriginFakeReply{503, `{"errors":[{"status":503,"detail":"retrying is safe","code":"AWS_ERROR"}]}`}
	oldAPI := cloudOriginFakeReply{404, `{"errors":[{"status":404,"detail":"Not found"}]}`}

	const publicCreateBody = `{"originDomain":"api.example.com","region":"us-east-1","domainConfig":{"port":443,"originSslProtocol":"TLS_1_2"}}`

	tests := map[string]struct {
		vpcOriginID        string
		setEmptyVpcOrigin  bool
		createTimeout      time.Duration
		validateReplies    []cloudOriginFakeReply
		getResponse        string
		expectedCalls      []string
		expectedErrs       []string
		unexpectedErr      string
		expectedOriginType string
		expectedStatus     string
	}{
		"PublicNeverValidates": {
			getResponse:   validGetResponse,
			expectedCalls: []string{"POST " + createPath, "GET " + getPath},
		},
		"PublicWithExplicitEmptyVpcOriginIdNeverValidates": {
			setEmptyVpcOrigin: true,
			getResponse:       validGetResponse,
			expectedCalls:     []string{"POST " + createPath, "GET " + getPath},
		},
		"PrivateValidatesBeforeCreate": {
			vpcOriginID:        testVpcOriginID,
			validateReplies:    []cloudOriginFakeReply{valid},
			getResponse:        privateGetResponse,
			expectedCalls:      []string{"POST " + validatePath, "POST " + createPath, "GET " + getPath},
			expectedOriginType: "PRIVATE",
			expectedStatus:     "ACTIVE",
		},
		"PrivateRetriesUntilRamInvitationFound": {
			vpcOriginID:        testVpcOriginID,
			validateReplies:    []cloudOriginFakeReply{notFound, valid},
			getResponse:        privateGetResponse,
			expectedCalls:      []string{"POST " + validatePath, "POST " + validatePath, "POST " + createPath, "GET " + getPath},
			expectedOriginType: "PRIVATE",
			expectedStatus:     "ACTIVE",
		},
		"PrivateRetriesServiceUnavailable": {
			vpcOriginID:        testVpcOriginID,
			validateReplies:    []cloudOriginFakeReply{unavailable, valid},
			getResponse:        privateGetResponse,
			expectedCalls:      []string{"POST " + validatePath, "POST " + validatePath, "POST " + createPath, "GET " + getPath},
			expectedOriginType: "PRIVATE",
			expectedStatus:     "ACTIVE",
		},
		"PrivateStopsOnFinalCode": {
			vpcOriginID:     testVpcOriginID,
			validateReplies: []cloudOriginFakeReply{inUse},
			expectedCalls:   []string{"POST " + validatePath},
			expectedErrs:    []string{`vpc_origin_id "vo_AbCd1234EfGh5678IjKl90" cannot be used: VPC_ORIGIN_IN_USE: used by another origin`},
			unexpectedErr:   "timed out",
		},
		"PrivateStopsWhenApiHasNoValidate": {
			vpcOriginID:     testVpcOriginID,
			validateReplies: []cloudOriginFakeReply{oldAPI},
			expectedCalls:   []string{"POST " + validatePath},
			expectedErrs:    []string{"Error status code 404"},
			unexpectedErr:   "timed out",
		},
		"PrivateTimesOutWhileRamInvitationNotFound": {
			vpcOriginID:     testVpcOriginID,
			createTimeout:   300 * time.Millisecond,
			validateReplies: []cloudOriginFakeReply{notFound},
			expectedCalls:   []string{"POST " + validatePath},
			expectedErrs: []string{
				`timed out after 300ms waiting for vpc_origin_id "vo_AbCd1234EfGh5678IjKl90" to become usable, last error: vpc_origin_id "vo_AbCd1234EfGh5678IjKl90" cannot be used: RAM_INVITATION_NOT_FOUND: no invitation yet`,
				`timeouts { create = "15m" }`,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			var calls []string
			var createBody string
			validateCount := 0

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := ioutil.ReadAll(r.Body)
				mu.Lock()
				defer mu.Unlock()
				calls = append(calls, r.Method+" "+r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case validatePath:
					reply := test.validateReplies[len(test.validateReplies)-1]
					if validateCount < len(test.validateReplies) {
						reply = test.validateReplies[validateCount]
					}
					validateCount++
					w.WriteHeader(reply.status)
					w.Write([]byte(reply.body))
				case createPath:
					createBody = string(body)
					w.WriteHeader(201)
					w.Write([]byte(validCreateResponse))
				case getPath:
					w.WriteHeader(200)
					w.Write([]byte(test.getResponse))
				default:
					w.WriteHeader(404)
				}
			}))
			defer server.Close()

			raw := map[string]interface{}{
				"site_id":             1,
				"domain":              "api.example.com",
				"region":              "us-east-1",
				"port":                443,
				"origin_ssl_protocol": "TLS_1_2",
			}
			if test.vpcOriginID != "" || test.setEmptyVpcOrigin {
				raw["vpc_origin_id"] = test.vpcOriginID
			}
			d := schema.TestResourceDataRaw(t, resourceCloudOriginDomain().Schema, raw)
			if test.createTimeout != 0 {
				r := resourceCloudOriginDomain()
				r.Timeouts.Create = &test.createTimeout
				d = r.Data(nil)
				for k, v := range raw {
					if err := d.Set(k, v); err != nil {
						t.Fatalf("Could not set %s: %v", k, err)
					}
				}
			}

			diags := resourceCloudOriginDomainCreate(context.Background(), d, newCloudOriginTestClient(server.URL))

			mu.Lock()
			defer mu.Unlock()
			if strings.Join(calls, ", ") != strings.Join(test.expectedCalls, ", ") {
				t.Errorf("Expected calls [%s], got [%s]", strings.Join(test.expectedCalls, ", "), strings.Join(calls, ", "))
			}

			if len(test.expectedErrs) > 0 {
				if !diags.HasError() {
					t.Fatalf("Expected error containing %q, got none", test.expectedErrs)
				}
				for _, e := range test.expectedErrs {
					if !strings.Contains(diags[0].Summary, e) {
						t.Errorf("Expected error containing %q, got %q", e, diags[0].Summary)
					}
				}
				if test.unexpectedErr != "" && strings.Contains(diags[0].Summary, test.unexpectedErr) {
					t.Errorf("Expected error without %q, got %q", test.unexpectedErr, diags[0].Summary)
				}
				if d.Id() != "" {
					t.Errorf("Expected no ID after a failed create, got %s", d.Id())
				}
				return
			}

			if diags.HasError() {
				t.Fatalf("Unexpected diags: %v", diags)
			}
			if test.vpcOriginID == "" && createBody != publicCreateBody {
				t.Errorf("Expected public create body %s, got %s", publicCreateBody, createBody)
			}
			if test.vpcOriginID != "" && !strings.Contains(createBody, `"vpcOriginId":"`+test.vpcOriginID+`"`) {
				t.Errorf("Expected vpcOriginId in the private create body, got %s", createBody)
			}
			if d.Id() != "/1/12345" {
				t.Errorf("Expected ID /1/12345, got %s", d.Id())
			}
			if d.Get("vpc_origin_id") != test.vpcOriginID {
				t.Errorf("Expected vpc_origin_id %q, got %q", test.vpcOriginID, d.Get("vpc_origin_id"))
			}
			if d.Get("origin_type") != test.expectedOriginType {
				t.Errorf("Expected origin_type %q, got %q", test.expectedOriginType, d.Get("origin_type"))
			}
			if d.Get("status") != test.expectedStatus {
				t.Errorf("Expected status %q, got %q", test.expectedStatus, d.Get("status"))
			}
		})
	}
}

func TestVpcOriginValidationErrorMessage(t *testing.T) {
	notReady := classifyVpcOriginValidation(testVpcOriginID,
		[]VpcOriginValidationResult{{VpcOriginId: testVpcOriginID, Code: "VPC_ORIGIN_NOT_ACCESSIBLE", Detail: "not accessible yet"}}, nil).Err
	final := classifyVpcOriginValidation(testVpcOriginID,
		[]VpcOriginValidationResult{{VpcOriginId: testVpcOriginID, Code: "VPC_ORIGIN_IN_USE", Detail: "in use"}}, nil).Err

	tests := map[string]struct {
		err      error
		expected string
	}{
		"StillRetryable": {
			err:      notReady,
			expected: `timed out after 5m0s waiting for vpc_origin_id "vo_AbCd1234EfGh5678IjKl90" to become usable, last error: vpc_origin_id "vo_AbCd1234EfGh5678IjKl90" cannot be used: VPC_ORIGIN_NOT_ACCESSIBLE: not accessible yet. If the AWS RAM share needs more time, increase the create timeout, for example timeouts { create = "15m" }`,
		},
		"TimeoutBeforeFirstResult": {
			err:      &resource.TimeoutError{Timeout: 5 * time.Minute},
			expected: `timed out after 5m0s waiting for vpc_origin_id "vo_AbCd1234EfGh5678IjKl90" to become usable`,
		},
		"FinalErrorUnchanged": {
			err:      final,
			expected: `vpc_origin_id "vo_AbCd1234EfGh5678IjKl90" cannot be used: VPC_ORIGIN_IN_USE: in use`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := vpcOriginValidationError(testVpcOriginID, 5*time.Minute, test.err).Error()
			if name == "FinalErrorUnchanged" && got != test.expected {
				t.Errorf("Expected %q, got %q", test.expected, got)
			}
			if !strings.HasPrefix(got, test.expected) {
				t.Errorf("Expected prefix %q, got %q", test.expected, got)
			}
		})
	}
}
