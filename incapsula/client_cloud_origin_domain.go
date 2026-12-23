package incapsula

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

const endpointCloudOriginAP = "/anywhere-provisioner/v3"

type CloudOriginDomainConfig struct {
	Port              int    `json:"port,omitempty"`
	OriginSslProtocol string `json:"originSslProtocol,omitempty"`
	VpcOriginId       string `json:"vpcOriginId,omitempty"`
}

type CloudOriginDomainData struct {
	ID                  int                     `json:"id"`
	SiteID              int                     `json:"siteId"`
	OriginDomain        string                  `json:"originDomain"`
	Region              string                  `json:"region"`
	ImpervaOriginDomain string                  `json:"impervaOriginDomain"`
	OriginConfig        CloudOriginDomainConfig `json:"originConfig"`
	OriginType          string                  `json:"originType"`
	Status              string                  `json:"status"`
	CreatedAt           string                  `json:"createdAt"`
	UpdatedAt           string                  `json:"updatedAt"`
}

type VpcOriginValidationResult struct {
	VpcOriginId string `json:"vpcOriginId"`
	Valid       bool   `json:"valid"`
	Code        string `json:"code"`
	Detail      string `json:"detail"`
}

type VpcOriginValidationResponse struct {
	Data []VpcOriginValidationResult `json:"data"`
}

type VpcOriginValidationRequest struct {
	VpcOriginIds []string `json:"vpcOriginIds"`
}

type ImpervaAwsAccountIdResponse struct {
	Data struct {
		AwsAccountId string `json:"awsAccountId"`
	} `json:"data"`
}

// CloudOriginAPIError has a string code; the shared APIErrors.Code is an int and fails to parse these bodies.
type CloudOriginAPIError struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Code   string `json:"code"`
}

type CloudOriginErrorResponse struct {
	Errors []CloudOriginAPIError `json:"errors"`
}

// CloudOriginRequestError is returned for a non-2xx status so that callers can act on StatusCode and Code.
type CloudOriginRequestError struct {
	StatusCode int
	Code       string
	Message    string
	Action     string
}

func (e *CloudOriginRequestError) Error() string {
	return fmt.Sprintf("Error status code %d from Incapsula service when %s: %s", e.StatusCode, e.Action, e.Message)
}

func newCloudOriginRequestError(statusCode int, action string, responseBody []byte) *CloudOriginRequestError {
	reqErr := &CloudOriginRequestError{StatusCode: statusCode, Action: action, Message: string(responseBody)}
	var errorResponse CloudOriginErrorResponse
	if json.Unmarshal(responseBody, &errorResponse) == nil && len(errorResponse.Errors) > 0 {
		apiErr := errorResponse.Errors[0]
		reqErr.Code = apiErr.Code
		detail := apiErr.Detail
		if detail == "" {
			detail = apiErr.Title
		}
		if apiErr.Code != "" {
			reqErr.Message = fmt.Sprintf("%s: %s", apiErr.Code, detail)
		} else if detail != "" {
			reqErr.Message = detail
		}
	}
	return reqErr
}

func getCloudOriginsAccountUrl(baseURL string, path string, accountID string) string {
	url := fmt.Sprintf("%s/cloud-origins%s", baseURL, path)
	if accountID != "" {
		url = fmt.Sprintf("%s?caid=%s", url, accountID)
	}
	return url
}

type CloudOriginDomainResponse struct {
	Data   []CloudOriginDomainData `json:"data"`
	Errors []APIErrors             `json:"errors"`
}

type CloudOriginDomainCreateRequest struct {
	OriginDomain string                   `json:"originDomain"`
	Region       string                   `json:"region"`
	DomainConfig *CloudOriginDomainConfig `json:"domainConfig,omitempty"`
}

func getCloudOriginUrl(baseURL string, siteID int, path string, accountID string) string {
	url := fmt.Sprintf("%s/sites/%d/cloud-origins%s", baseURL, siteID, path)
	if accountID != "" {
		url = fmt.Sprintf("%s?caid=%s", url, accountID)
	}
	return url
}

func (c *Client) CreateCloudOriginDomain(siteID int, accountID string, domain, region string, port int, sslProtocol string, vpcOriginID string) (*CloudOriginDomainResponse, error) {
	log.Printf("[INFO] Creating Incapsula cloud origin domain: %s for site: %d\n", domain, siteID)

	payload := CloudOriginDomainCreateRequest{
		OriginDomain: domain,
		Region:       region,
		DomainConfig: &CloudOriginDomainConfig{
			Port:              port,
			OriginSslProtocol: sslProtocol,
			VpcOriginId:       vpcOriginID,
		},
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("Failed to JSON marshal cloud origin domain: %s", err)
	}

	resp, err := c.DoJsonRequestWithHeaders(http.MethodPost,
		getCloudOriginUrl(c.config.BaseURLAPI+endpointCloudOriginAP, siteID, "", accountID),
		payloadJSON,
		CreateCloudOriginDomain)

	if err != nil {
		return nil, fmt.Errorf("Error from Incapsula service while creating cloud origin domain %s for site %d: %s", domain, siteID, err)
	}

	defer resp.Body.Close()
	responseBody, err := ioutil.ReadAll(resp.Body)

	log.Printf("[DEBUG] Incapsula create cloud origin domain JSON response: %s\n", string(responseBody))

	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		return nil, fmt.Errorf("Error status code %d from Incapsula service when creating cloud origin domain %s for site %d: %s", resp.StatusCode, domain, siteID, string(responseBody))
	}

	var response CloudOriginDomainResponse
	err = json.Unmarshal(responseBody, &response)
	if err != nil {
		return nil, fmt.Errorf("Error parsing cloud origin domain JSON response: %s\nresponse: %s", err, string(responseBody))
	}

	if len(response.Errors) > 0 {
		return nil, fmt.Errorf("Error from Incapsula service when creating cloud origin domain %s for site %d: %s", domain, siteID, response.Errors[0].Detail)
	}

	return &response, nil
}

func (c *Client) GetCloudOriginDomain(siteID, originID int, accountID string) (*CloudOriginDomainResponse, error) {
	log.Printf("[INFO] Getting Incapsula cloud origin domain: %d for site: %d\n", originID, siteID)

	resp, err := c.DoJsonRequestWithHeaders(http.MethodGet,
		getCloudOriginUrl(c.config.BaseURLAPI+endpointCloudOriginAP, siteID, fmt.Sprintf("/%d", originID), accountID),
		nil,
		ReadCloudOriginDomain)

	if err != nil {
		return nil, fmt.Errorf("Error from Incapsula service while reading cloud origin domain %d for site %d: %s", originID, siteID, err)
	}

	defer resp.Body.Close()
	responseBody, err := ioutil.ReadAll(resp.Body)

	log.Printf("[DEBUG] Incapsula get cloud origin domain JSON response: %s\n", string(responseBody))

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Error status code %d from Incapsula service when reading cloud origin domain %d for site %d: %s", resp.StatusCode, originID, siteID, string(responseBody))
	}

	var response CloudOriginDomainResponse
	err = json.Unmarshal(responseBody, &response)
	if err != nil {
		return nil, fmt.Errorf("Error parsing cloud origin domain JSON response: %s\nresponse: %s", err, string(responseBody))
	}

	if len(response.Errors) > 0 {
		return nil, fmt.Errorf("Error from Incapsula service when reading cloud origin domain %d for site %d: %s", originID, siteID, response.Errors[0].Detail)
	}

	return &response, nil
}

func (c *Client) DeleteCloudOriginDomain(siteID, originID int, accountID string) error {
	log.Printf("[INFO] Deleting Incapsula cloud origin domain: %d for site: %d\n", originID, siteID)

	resp, err := c.DoJsonRequestWithHeaders(http.MethodDelete,
		getCloudOriginUrl(c.config.BaseURLAPI+endpointCloudOriginAP, siteID, fmt.Sprintf("/%d", originID), accountID),
		nil,
		DeleteCloudOriginDomain)

	if err != nil {
		return fmt.Errorf("Error from Incapsula service while deleting cloud origin domain %d for site %d: %s", originID, siteID, err)
	}

	defer resp.Body.Close()
	responseBody, err := ioutil.ReadAll(resp.Body)

	log.Printf("[DEBUG] Incapsula delete cloud origin domain JSON response: %s\n", string(responseBody))

	if resp.StatusCode != 204 && resp.StatusCode != 200 {
		return fmt.Errorf("Error status code %d from Incapsula service when deleting cloud origin domain %d for site %d: %s", resp.StatusCode, originID, siteID, string(responseBody))
	}

	return nil
}

// ValidateVpcOrigins also accepts the AWS RAM share; create rejects a VPC origin that was not validated.
func (c *Client) ValidateVpcOrigins(accountID string, vpcOriginIDs []string) ([]VpcOriginValidationResult, error) {
	log.Printf("[INFO] Validating Incapsula VPC origins: %v\n", vpcOriginIDs)

	payloadJSON, err := json.Marshal(VpcOriginValidationRequest{VpcOriginIds: vpcOriginIDs})
	if err != nil {
		return nil, fmt.Errorf("Failed to JSON marshal VPC origin validation request: %s", err)
	}

	resp, err := c.DoJsonRequestWithHeaders(http.MethodPost,
		getCloudOriginsAccountUrl(c.config.BaseURLAPI+endpointCloudOriginAP, "/vpc-origins/validate", accountID),
		payloadJSON,
		ValidateVpcOrigins)

	if err != nil {
		return nil, fmt.Errorf("Error from Incapsula service while validating VPC origins %v: %s", vpcOriginIDs, err)
	}

	defer resp.Body.Close()
	responseBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Failed to read VPC origin validation response for %v: %s", vpcOriginIDs, err)
	}

	log.Printf("[DEBUG] Incapsula validate VPC origins JSON response: %s\n", string(responseBody))

	if resp.StatusCode != 200 {
		return nil, newCloudOriginRequestError(resp.StatusCode, fmt.Sprintf("validating VPC origins %v", vpcOriginIDs), responseBody)
	}

	var response VpcOriginValidationResponse
	err = json.Unmarshal(responseBody, &response)
	if err != nil {
		return nil, fmt.Errorf("Error parsing VPC origin validation JSON response: %s\nresponse: %s", err, string(responseBody))
	}

	return response.Data, nil
}

func (c *Client) GetImpervaAwsAccountId(accountID string) (string, error) {
	log.Printf("[INFO] Getting Imperva AWS account ID\n")

	resp, err := c.DoJsonRequestWithHeaders(http.MethodGet,
		getCloudOriginsAccountUrl(c.config.BaseURLAPI+endpointCloudOriginAP, "/imperva-aws-account-id", accountID),
		nil,
		ReadImpervaAwsAccountId)

	if err != nil {
		return "", fmt.Errorf("Error from Incapsula service while reading Imperva AWS account ID: %s", err)
	}

	defer resp.Body.Close()
	responseBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("Failed to read Imperva AWS account ID response: %s", err)
	}

	log.Printf("[DEBUG] Incapsula get Imperva AWS account ID JSON response: %s\n", string(responseBody))

	if resp.StatusCode != 200 {
		return "", newCloudOriginRequestError(resp.StatusCode, "reading Imperva AWS account ID", responseBody)
	}

	var response ImpervaAwsAccountIdResponse
	err = json.Unmarshal(responseBody, &response)
	if err != nil {
		return "", fmt.Errorf("Error parsing Imperva AWS account ID JSON response: %s\nresponse: %s", err, string(responseBody))
	}

	if response.Data.AwsAccountId == "" {
		return "", fmt.Errorf("Empty Imperva AWS account ID in response: %s", string(responseBody))
	}

	return response.Data.AwsAccountId, nil
}
