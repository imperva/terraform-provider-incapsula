package incapsula

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const vpcOriginIDMaxLength = 64

var vpcOriginIDPattern = regexp.MustCompile(`^vo_[A-Za-z0-9]+$`)

// Codes for a RAM share that Imperva cannot see yet; every other code is final.
var retryableVpcOriginCodes = map[string]bool{
	"RAM_INVITATION_NOT_FOUND":  true,
	"VPC_ORIGIN_NOT_ACCESSIBLE": true,
}

func resourceCloudOriginDomain() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceCloudOriginDomainCreate,
		ReadContext:   resourceCloudOriginDomainRead,
		DeleteContext: resourceCloudOriginDomainDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceCloudOriginDomainImport,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
		},
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, m interface{}) error {
			if d.Id() == "" {
				return nil
			}
			for _, f := range []string{"region", "port", "origin_ssl_protocol"} {
				if d.HasChange(f) {
					return fmt.Errorf(
						"%q cannot be modified after creation. To change it, run "+
							"`terraform destroy` against this resource and re-create it "+
							"(traffic routed through the imperva_origin_domain will be interrupted).",
						f)
				}
			}
			return nil
		},
		Schema: map[string]*schema.Schema{
			"account_id": {
				Description: "Numeric identifier of the account to operate on.",
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
			},
			"site_id": {
				Description: "Numeric identifier of the site.",
				Type:        schema.TypeInt,
				Required:    true,
				ForceNew:    true,
			},
			"domain": {
				Description: "The origin domain (FQDN). Must be unique per site. Maximum 253 characters.",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				ValidateFunc: func(val interface{}, key string) (warns []string, errs []error) {
					domain := val.(string)

					if net.ParseIP(domain) != nil {
						errs = append(errs, fmt.Errorf("%q must be a fully qualified domain name (FQDN), not an IP address, got: %s", key, domain))
						return
					}

					if len(domain) > 253 {
						errs = append(errs, fmt.Errorf("%q must be maximum 253 characters, got: %d characters", key, len(domain)))
						return
					}

					if !strings.Contains(domain, ".") {
						errs = append(errs, fmt.Errorf("%q must be a fully qualified domain name (FQDN) with at least one dot, got: %s", key, domain))
						return
					}

					return
				},
			},
			"region": {
				Description: "The cloud region where the origin is located (e.g., us-east-1 for AWS). Immutable after creation.",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			"port": {
				Description: "Port number for the origin. Must be 443 or in the range 1024-65535. Default: 443. Immutable after creation.",
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     443,
				ForceNew:    true,
				ValidateFunc: func(val interface{}, key string) (warns []string, errs []error) {
					port := val.(int)
					if port != 443 && (port < 1024 || port > 65535) {
						errs = append(errs, fmt.Errorf("%q must be 443 or between 1024 and 65535, got: %d", key, port))
					}
					return
				},
			},
			"origin_ssl_protocol": {
				Description: "Minimum SSL protocol for the origin connection. Supported values: SSLv3, TLS_1_0, TLS_1_1, TLS_1_2. Immutable after creation.",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			"vpc_origin_id": {
				Description:  "ID of the AWS CloudFront VPC origin (vo_...) shared with Imperva through AWS RAM. When set, the origin is private. A change replaces the resource.",
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validateVpcOriginID,
			},
			"origin_type": {
				Description: "The origin type: PUBLIC or PRIVATE.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"status": {
				Description: "The status of a private origin, for example ACTIVE. Empty for public origins.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"imperva_origin_domain": {
				Description: "The Imperva-managed origin domain that is used to route traffic to the cloud origin.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"created_at": {
				Description: "Timestamp when the cloud origin domain was created.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"updated_at": {
				Description: "Timestamp when the cloud origin domain was last updated.",
				Type:        schema.TypeString,
				Computed:    true,
			},
		},
	}
}

// An empty value means a public origin.
func validateVpcOriginID(val interface{}, key string) (warns []string, errs []error) {
	vpcOriginID := val.(string)
	if vpcOriginID == "" {
		return
	}

	if len(vpcOriginID) > vpcOriginIDMaxLength {
		errs = append(errs, fmt.Errorf("%q must be maximum %d characters, got: %d characters", key, vpcOriginIDMaxLength, len(vpcOriginID)))
		return
	}

	if !vpcOriginIDPattern.MatchString(vpcOriginID) {
		errs = append(errs, fmt.Errorf("%q must be an AWS CloudFront VPC origin ID matching %s, got: %s", key, vpcOriginIDPattern.String(), vpcOriginID))
	}

	return
}

// vpcOriginNotReadyError marks a retryable error, because RetryContext returns the last error and not the timeout.
type vpcOriginNotReadyError struct {
	err error
}

func (e *vpcOriginNotReadyError) Error() string { return e.err.Error() }
func (e *vpcOriginNotReadyError) Unwrap() error { return e.err }

// classifyVpcOriginValidation returns nil when vpcOriginID can be used, otherwise a retryable or final error.
func classifyVpcOriginValidation(vpcOriginID string, results []VpcOriginValidationResult, err error) *resource.RetryError {
	if err != nil {
		var reqErr *CloudOriginRequestError
		if errors.As(err, &reqErr) && reqErr.StatusCode == http.StatusServiceUnavailable {
			return resource.RetryableError(&vpcOriginNotReadyError{err: err})
		}
		return resource.NonRetryableError(err)
	}

	for _, result := range results {
		if result.VpcOriginId != vpcOriginID {
			continue
		}
		if result.Valid {
			return nil
		}
		resultErr := fmt.Errorf("vpc_origin_id %q cannot be used: %s: %s", vpcOriginID, result.Code, result.Detail)
		if retryableVpcOriginCodes[result.Code] {
			return resource.RetryableError(&vpcOriginNotReadyError{err: resultErr})
		}
		return resource.NonRetryableError(resultErr)
	}

	return resource.NonRetryableError(fmt.Errorf("vpc_origin_id %q cannot be used: the validation response has no result for it", vpcOriginID))
}

// vpcOriginValidationError adds the timeout to an error that was still retryable when the retries stopped.
func vpcOriginValidationError(vpcOriginID string, timeout time.Duration, err error) error {
	var notReady *vpcOriginNotReadyError
	var timeoutErr *resource.TimeoutError
	if errors.As(err, &notReady) || errors.As(err, &timeoutErr) {
		return fmt.Errorf("timed out after %s waiting for vpc_origin_id %q to become usable, last error: %s. "+
			"If the AWS RAM share needs more time, increase the create timeout, for example timeouts { create = \"15m\" }",
			timeout, vpcOriginID, err)
	}
	return err
}

func parseCloudOriginID(id string) (accountID string, siteID int, originID int, err error) {
	parts := strings.Split(id, "/")
	if len(parts) != 3 {
		err = fmt.Errorf("invalid cloud origin domain resource ID format %q: expected 'account_id/site_id/origin_id'", id)
		return
	}

	accountID = parts[0]

	siteID, err = strconv.Atoi(parts[1])
	if err != nil {
		err = fmt.Errorf("invalid site ID in resource ID: %s", parts[1])
		return
	}

	originID, err = strconv.Atoi(parts[2])
	if err != nil {
		err = fmt.Errorf("invalid origin ID in resource ID: %s", parts[2])
		return
	}

	return
}

func resourceCloudOriginDomainCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*Client)

	siteID := d.Get("site_id").(int)
	accountID, _ := d.Get("account_id").(string)
	domain := d.Get("domain").(string)
	region := d.Get("region").(string)
	port := d.Get("port").(int)
	sslProtocol := d.Get("origin_ssl_protocol").(string)
	vpcOriginID, _ := d.Get("vpc_origin_id").(string)

	if vpcOriginID != "" {
		log.Printf("[INFO] Validating VPC origin: %s for cloud origin domain: %s for site: %d\n", vpcOriginID, domain, siteID)

		timeout := d.Timeout(schema.TimeoutCreate)
		err := resource.RetryContext(ctx, timeout, func() *resource.RetryError {
			results, err := client.ValidateVpcOrigins(accountID, []string{vpcOriginID})
			retryErr := classifyVpcOriginValidation(vpcOriginID, results, err)
			if retryErr != nil && retryErr.Retryable {
				log.Printf("[WARN] VPC origin: %s is not usable yet, retrying: %s\n", vpcOriginID, retryErr.Err)
			}
			return retryErr
		})
		if err != nil {
			if ctx.Err() == nil {
				err = vpcOriginValidationError(vpcOriginID, timeout, err)
			}
			return diag.Errorf("[ERROR] Could not create Incapsula cloud origin domain: %s for site: %d: %s\n", domain, siteID, err)
		}
	}

	log.Printf("[INFO] Creating Incapsula cloud origin domain: %s for site: %d\n", domain, siteID)

	response, err := client.CreateCloudOriginDomain(siteID, accountID, domain, region, port, sslProtocol, vpcOriginID)
	if err != nil {
		return diag.Errorf("[ERROR] Could not create Incapsula cloud origin domain: %s for site: %d: %s\n", domain, siteID, err)
	}

	if len(response.Data) == 0 {
		return diag.Errorf("[ERROR] Empty response when creating cloud origin domain: %s for site: %d", domain, siteID)
	}

	originID := response.Data[0].ID
	d.SetId(fmt.Sprintf("%s/%d/%d", accountID, siteID, originID))

	log.Printf("[INFO] Created Incapsula cloud origin domain: %s with ID: %d for site: %d\n", domain, originID, siteID)

	return resourceCloudOriginDomainRead(ctx, d, m)
}

func resourceCloudOriginDomainRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*Client)

	accountID, siteID, originID, err := parseCloudOriginID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	log.Printf("[INFO] Reading Incapsula cloud origin domain: %d for site: %d\n", originID, siteID)

	response, err := client.GetCloudOriginDomain(siteID, originID, accountID)
	if err != nil {
		log.Printf("[ERROR] Could not read Incapsula cloud origin domain: %d for site: %d: %s\n", originID, siteID, err)
		return diag.Errorf("[ERROR] Could not read Incapsula cloud origin domain: %d for site: %d: %s", originID, siteID, err)
	}

	if len(response.Data) == 0 {
		return diag.Errorf("[ERROR] Empty response when reading cloud origin domain: %d for site: %d", originID, siteID)
	}

	origin := response.Data[0]
	d.Set("account_id", accountID)
	d.Set("site_id", siteID)
	d.Set("domain", origin.OriginDomain)
	d.Set("region", origin.Region)
	d.Set("port", origin.OriginConfig.Port)
	d.Set("origin_ssl_protocol", origin.OriginConfig.OriginSslProtocol)
	d.Set("vpc_origin_id", origin.OriginConfig.VpcOriginId)
	d.Set("origin_type", origin.OriginType)
	d.Set("status", origin.Status)
	d.Set("imperva_origin_domain", origin.ImpervaOriginDomain)
	d.Set("created_at", origin.CreatedAt)
	d.Set("updated_at", origin.UpdatedAt)

	return nil
}

func resourceCloudOriginDomainDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*Client)

	accountID, siteID, originID, err := parseCloudOriginID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	log.Printf("[INFO] Deleting Incapsula cloud origin domain: %d for site: %d\n", originID, siteID)

	err = client.DeleteCloudOriginDomain(siteID, originID, accountID)
	if err != nil {
		return diag.Errorf("[ERROR] Could not delete Incapsula cloud origin domain: %d for site: %d: %s\n", originID, siteID, err)
	}

	log.Printf("[INFO] Deleted Incapsula cloud origin domain: %d for site: %d\n", originID, siteID)

	d.SetId("")
	return nil
}

func resourceCloudOriginDomainImport(ctx context.Context, d *schema.ResourceData, m interface{}) ([]*schema.ResourceData, error) {
	importID := d.Id()
	if importID == "" {
		return nil, fmt.Errorf("expected import ID in format 'account_id/site_id/origin_id'")
	}

	parts := strings.Split(importID, "/")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid import ID format %q: expected 'account_id/site_id/origin_id'", importID)
	}

	accountID := strings.TrimSpace(parts[0])
	siteID := strings.TrimSpace(parts[1])
	originID := strings.TrimSpace(parts[2])

	if accountID == "" || siteID == "" || originID == "" {
		return nil, fmt.Errorf("invalid import ID format %q: expected 'account_id/site_id/origin_id'", importID)
	}

	if _, err := strconv.Atoi(siteID); err != nil {
		return nil, fmt.Errorf("invalid site_id %q: must be numeric", siteID)
	}
	if _, err := strconv.Atoi(originID); err != nil {
		return nil, fmt.Errorf("invalid origin_id %q: must be numeric", originID)
	}

	d.SetId(fmt.Sprintf("%s/%s/%s", accountID, siteID, originID))
	d.Set("account_id", accountID)

	return []*schema.ResourceData{d}, nil
}
