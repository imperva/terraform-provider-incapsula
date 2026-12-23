package incapsula

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var baseURL string
var baseURLRev2 string
var baseURLRev3 string
var baseURLAPI string
var descriptions map[string]string

func init() {
	baseURL = "https://my.incapsula.com/api/prov/v1"
	baseURLRev2 = "https://my.imperva.com/api/prov/v2"
	baseURLRev3 = "https://my.imperva.com/api/prov/v3"
	baseURLAPI = "https://api.imperva.com"

	descriptions = map[string]string{
		"api_id": "The API identifier for API operations. You can retrieve this\n" +
			"from the Incapsula management console. Can be set via INCAPSULA_API_ID " +
			"environment variable.",

		"api_key": "The API key for API operations. You can retrieve this\n" +
			"from the Incapsula management console. Can be set via INCAPSULA_API_KEY " +
			"environment variable.",

		"base_url": "The base URL for API operations. Used for provider development.",

		"base_url_rev_2": "The base URL (revision 2) for API operations. Used for provider development.",

		"base_url_rev_3": "The base URL (revision 3) for API operations. Used for provider development.",

		"base_url_api": "The base URL (same as v2 but with different subdomain) for API operations. Used for provider development.",

		"abp_sub_account_id": "The sub-account ID (caid) to use for Advanced Bot Protection (ABP) resources and data sources. " +
			"Sent as the caid query parameter on every ABP request, so a parent-account API key can manage a sub-account's ABP objects. " +
			"Use one aliased provider per sub-account. Can be set via INCAPSULA_ABP_SUB_ACCOUNT_ID.",
	}
}

func providerConfigure(d *schema.ResourceData, terraformVersion string) (interface{}, error) {
	config := Config{
		APIID:       d.Get("api_id").(string),
		APIKey:      d.Get("api_key").(string),
		BaseURL:     d.Get("base_url").(string),
		BaseURLRev2: d.Get("base_url_rev_2").(string),
		BaseURLRev3: d.Get("base_url_rev_3").(string),
		BaseURLAPI:  d.Get("base_url_api").(string),

		AbpSubAccountID: d.Get("abp_sub_account_id").(int),
	}

	return config.Client()
}

// Provider returns a *schema.Provider.
func Provider() *schema.Provider {
	provider := &schema.Provider{
		Schema: map[string]*schema.Schema{
			"api_id": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("INCAPSULA_API_ID", ""),
				Description: descriptions["api_id"],
			},
			"api_key": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("INCAPSULA_API_KEY", ""),
				Description: descriptions["api_key"],
			},
			"base_url": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("INCAPSULA_BASE_URL", baseURL),
				Description: descriptions["base_url"],
			},
			"base_url_rev_2": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("INCAPSULA_BASE_URL_REV_2", baseURLRev2),
				Description: descriptions["base_url_rev_2"],
			},
			"base_url_rev_3": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("INCAPSULA_BASE_URL_REV_3", baseURLRev3),
				Description: descriptions["base_url_rev_3"],
			},
			"base_url_api": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("INCAPSULA_BASE_URL_API", baseURLAPI),
				Description: descriptions["base_url_api"],
			},

			"abp_sub_account_id": {
				Type:         schema.TypeInt,
				Optional:     true,
				DefaultFunc:  abpSubAccountIDFromEnv,
				ValidateFunc: validation.IntAtLeast(0),
				Description:  descriptions["abp_sub_account_id"],
			},
		},

		DataSourcesMap: map[string]*schema.Resource{
			"incapsula_gcp_psc_target":                  dataSourceIncapsulaGcpPscTarget(),
			"incapsula_gcp_domains":                     dataSourceIncapsulaGcpDomains(),
			"incapsula_gcp_regions":                     dataSourceIncapsulaGcpRegions(),
			"incapsula_imperva_aws_account_id":          dataSourceIncapsulaImpervaAwsAccountId(),
			"incapsula_role_abilities":                  dataSourceRoleAbilities(),
			"incapsula_data_center":                     dataSourceDataCenter(),
			"incapsula_account_data":                    dataSourceAccountData(),
			"incapsula_account":                         dataSourceAccount(),
			"incapsula_client_apps_data":                dataSourceClientApps(),
			"incapsula_account_permissions":             dataSourceAccountPermissions(),
			"incapsula_account_roles":                   dataSourceAccountRoles(),
			"incapsula_ssl_instructions":                dataSourceSSLInstructions(),
			"incapsula_site":                            dataSourceSite(),
			"incapsula_abp_account":                     dataSourceAbpAccount(),
			"incapsula_abp_pending_changes":             dataSourceAbpPendingChanges(),
			"incapsula_abp_proof_of_work_configuration": dataSourceAbpProofOfWorkConfiguration(),
			"incapsula_abp_site_analysis_settings":      dataSourceAbpSiteAnalysisSettings(),
			"incapsula_abp_site":                        dataSourceAbpSite(),
			"incapsula_abp_sites":                       dataSourceAbpSites(),
			"incapsula_abp_condition":                   dataSourceAbpCondition(),
			"incapsula_abp_conditions":                  dataSourceAbpConditions(),
			"incapsula_abp_condition_list":              dataSourceAbpConditionList(),
			"incapsula_abp_policy":                      dataSourceAbpPolicy(),
			"incapsula_abp_policies":                    dataSourceAbpPolicies(),
			"incapsula_abp_directive":                   dataSourceAbpDirective(),
		},

		ResourcesMap: map[string]*schema.Resource{
			"incapsula_cache_rule":                                             resourceCacheRule(),
			"incapsula_certificate_signing_request":                            resourceCertificateSigningRequest(),
			"incapsula_custom_certificate":                                     resourceCertificate(),
			"incapsula_custom_hsm_certificate":                                 resourceCustomCertificateHsm(),
			"incapsula_incap_rule":                                             resourceIncapRule(),
			"incapsula_policy":                                                 resourcePolicy(),
			"incapsula_account_policy_association":                             resourceAccountPolicyAssociation(),
			"incapsula_policy_asset_association":                               resourcePolicyAssetAssociation(),
			"incapsula_security_rule_exception":                                resourceSecurityRuleException(),
			"incapsula_site":                                                   resourceSite(),
			"incapsula_cloud_origin_domain":                                    resourceCloudOriginDomain(),
			"incapsula_managed_certificate_settings":                           resourceManagedCertificate(),
			"incapsula_site_v3":                                                resourceSiteV3(),
			"incapsula_waf_security_rule":                                      resourceWAFSecurityRule(),
			"incapsula_account":                                                resourceAccount(),
			"incapsula_subaccount":                                             resourceSubAccount(),
			"incapsula_txt_record":                                             resourceTXTRecord(),
			"incapsula_data_centers_configuration":                             resourceDataCentersConfiguration(),
			"incapsula_api_security_site_config":                               resourceApiSecuritySiteConfig(),
			"incapsula_api_security_api_config":                                resourceApiSecurityApiConfig(),
			"incapsula_api_security_endpoint_config":                           resourceApiSecurityEndpointConfig(),
			"incapsula_notification_center_policy":                             resourceNotificationCenterPolicy(),
			"incapsula_site_ssl_settings":                                      resourceSiteSSLSettings(),
			"incapsula_site_log_configuration":                                 resourceSiteLogConfiguration(),
			"incapsula_ssl_validation":                                         resourceDomainsValidation(),
			"incapsula_csp_site_configuration":                                 resourceCSPSiteConfiguration(),
			"incapsula_csp_site_domain":                                        resourceCSPSiteDomain(),
			"incapsula_ato_site_allowlist":                                     resourceATOSiteAllowlist(),
			"incapsula_ato_endpoint_mitigation_configuration":                  ATOEndpointMitigationConfiguration(),
			"incapsula_application_delivery":                                   resourceApplicationDelivery(),
			"incapsula_site_monitoring":                                        resourceSiteMonitoring(),
			"incapsula_account_ssl_settings":                                   resourceAccountSSLSettings(),
			"incapsula_mtls_imperva_to_origin_certificate":                     resourceMtlsImpervaToOriginCertificate(),
			"incapsula_mtls_imperva_to_origin_certificate_site_association":    resourceMtlsImpervaToOriginCertificateSiteAssociation(),
			"incapsula_mtls_client_to_imperva_ca_certificate":                  resourceMtlsClientToImpervaCertificate(),
			"incapsula_mtls_client_to_imperva_ca_certificate_site_association": resourceMtlsClientToImpervaCertificateSiteAssociation(),
			"incapsula_mtls_client_to_imperva_ca_certificate_site_settings":    resourceMtlsClientToImpervaCertificateSetings(),
			"incapsula_site_domain_configuration":                              resourceSiteDomainConfiguration(),
			"incapsula_domain":                                                 resourceSiteSingleDomainConfiguration(),
			"incapsula_bots_configuration":                                     resourceBotsConfiguration(),
			"incapsula_account_role":                                           resourceAccountRole(),
			"incapsula_account_user":                                           resourceAccountUser(),
			"incapsula_siem_connection":                                        resourceSiemConnection(),
			"incapsula_siem_splunk_connection":                                 resourceSiemSplunkConnection(),
			"incapsula_siem_sftp_connection":                                   resourceSiemSftpConnection(),
			"incapsula_siem_log_configuration":                                 resourceSiemLogConfiguration(),
			"incapsula_siem_generic_http_connection":                           resourceSiemGenericHttpConnection(),
			"incapsula_waiting_room":                                           resourceWaitingRoom(),
			"incapsula_abp_condition":                                          resourceAbpCondition(),
			"incapsula_abp_condition_list":                                     resourceAbpConditionList(),
			"incapsula_abp_condition_list_entry":                               resourceAbpConditionListEntry(),
			"incapsula_abp_proof_of_work_configuration":                        resourceAbpProofOfWorkConfiguration(),
			"incapsula_abp_policy":                                             resourceAbpPolicy(),
			"incapsula_abp_site":                                               resourceAbpSite(),
			"incapsula_abp_domain":                                             resourceAbpDomain(),
			"incapsula_abp_domain_encryption_key":                              resourceAbpDomainEncryptionKey(),
			"incapsula_abp_credential":                                         resourceAbpCredential(),
			"incapsula_abp_site_domain_priority":                               resourceAbpSiteDomainPriority(),
			"incapsula_abp_account_site_priority":                              resourceAbpAccountSitePriority(),
			"incapsula_abp_preflight":                                          resourceAbpPreflight(),
			"incapsula_abp_publish":                                            resourceAbpPublish(),
			"incapsula_delivery_rules_configuration":                           resourceDeliveryRulesConfiguration(),
			"incapsula_simplified_redirect_rules_configuration":                resourceSimplifiedRedirectRulesConfiguration(),
			"incapsula_site_cache_configuration":                               resourceSiteCacheConfiguration(),
			"incapsula_short_renewal_cycle":                                    resourceShortRenewalCycle(),
			"incapsula_api_client":                                             resourceApiClient(),
			"incapsula_ai_application_security_application":                    resourceAiApplicationSecurityApplication(),
			"incapsula_ai_application_security_policy":                         resourceAiApplicationSecurityPolicy(),
			"incapsula_ai_application_security_api_key":                        resourceAiApplicationSecurityApiKey(),
			"incapsula_ai_application_security_guardrail_exception":            resourceAiApplicationSecurityGuardrailException(),
		},
	}

	provider.ConfigureFunc = func(d *schema.ResourceData) (interface{}, error) {
		terraformVersion := provider.TerraformVersion
		if terraformVersion == "" {
			// Terraform 0.12 introduced this field to the protocol
			// We can therefore assume that if it's missing it's 0.10 or 0.11
			terraformVersion = "0.11+compatible"
		}
		return providerConfigure(d, terraformVersion)
	}

	return provider
}

// abpSubAccountIDFromEnv reads INCAPSULA_ABP_SUB_ACCOUNT_ID as an integer (0 when unset).
func abpSubAccountIDFromEnv() (interface{}, error) {
	v := strings.TrimSpace(os.Getenv("INCAPSULA_ABP_SUB_ACCOUNT_ID"))
	if v == "" {
		return 0, nil
	}
	id, err := strconv.Atoi(v)
	if err != nil {
		return nil, fmt.Errorf("INCAPSULA_ABP_SUB_ACCOUNT_ID must be an integer: %w", err)
	}
	return id, nil
}
