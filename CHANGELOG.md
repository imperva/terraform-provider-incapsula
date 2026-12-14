## 4.1.0 (Dec 14, 2026)

FEATURES:
* **New Provider Argument:** `abp_sub_account_id` (env `INCAPSULA_ABP_SUB_ACCOUNT_ID`) lets a parent-account API key read and manage the Advanced Bot Protection (ABP) resources of a sub-account. When it is set, every ABP request carries `caid=<id>`. A `caid` set explicitly on a request is kept, and requests to other APIs are unchanged. Use one aliased provider per sub-account ([#723](https://github.com/imperva/terraform-provider-incapsula/pull/723))

## 4.0.0 (Dec 6, 2026)

BREAKING CHANGES:
- Removed the deprecated resources below. Configurations that use them must move to the replacement resource and drop the old resources from state (`terraform state rm`) before upgrading ([#720](https://github.com/imperva/terraform-provider-incapsula/pull/720))
  - `incapsula_data_center`: use `incapsula_data_centers_configuration`
  - `incapsula_data_center_server`: use `incapsula_data_centers_configuration`
  - `incapsula_origin_pop`: use `incapsula_data_centers_configuration`
  - `incapsula_abp_websites`: use `incapsula_abp_site`
- `incapsula_api_client`: `expiration_date` is now required. Configurations that leave it out fail to plan ([#717](https://github.com/imperva/terraform-provider-incapsula/pull/717))

FEATURES:
* **New Attribute:** `incapsula_site_ssl_settings`: `origin_pqc_enabled` turns on Post-Quantum Cryptography for Imperva-to-origin connections ([#718](https://github.com/imperva/terraform-provider-incapsula/pull/718))

IMPROVEMENTS:
- Examples now use `incapsula_data_centers_configuration` with the `incapsula_data_center` data source ([#720](https://github.com/imperva/terraform-provider-incapsula/pull/720))

## 3.44.1 (Nov 22, 2026)

IMPROVEMENTS:
- Make dc_id of data_centers_configuration settable (optional) ([#715](https://github.com/imperva/terraform-provider-incapsula/pull/715))

## 3.44.0 (Nov 15, 2026)

FEATURES:
* **New Resource:** `incapsula_ai_application_security_guardrail_exception` — manages an AI Application Security guardrail exception: a pattern that one guardrail of a policy lets through, with the guardrail chosen by type and phase ([#698](https://github.com/imperva/terraform-provider-incapsula/pull/698))

BUG FIXES:
- Fix subcategory section ([#714](https://github.com/imperva/terraform-provider-incapsula/pull/714))

## 3.43.0 (Nov 9, 2026)

FEATURES:
* **ABP Terraform Provider v2** — full resource/data-source coverage for Advanced Bot Protection configuration, including a preflight/publish workflow for applying pending changes ([#687](https://github.com/imperva/terraform-provider-incapsula/pull/687))
  * **New Resources:** `incapsula_abp_condition`, `incapsula_abp_condition_list`, `incapsula_abp_condition_list_entry`, `incapsula_abp_policy`, `incapsula_abp_site`, `incapsula_abp_domain`, `incapsula_abp_domain_encryption_key`, `incapsula_abp_credential`, `incapsula_abp_proof_of_work_configuration`, `incapsula_abp_site_domain_priority`, `incapsula_abp_account_site_priority`, `incapsula_abp_preflight`, `incapsula_abp_publish`
  * **New Data Sources:** `incapsula_abp_account`, `incapsula_abp_site`, `incapsula_abp_sites`, `incapsula_abp_site_analysis_settings`, `incapsula_abp_condition`, `incapsula_abp_conditions`, `incapsula_abp_condition_list`, `incapsula_abp_policy`, `incapsula_abp_policies`, `incapsula_abp_directive`, `incapsula_abp_proof_of_work_configuration`, `incapsula_abp_pending_changes`
* **Support for Imperva for Google Cloud (IGC) sites** ([#695](https://github.com/imperva/terraform-provider-incapsula/pull/695))
  * `incapsula_site_v3`: new `is_load_balancer_site` attribute and computed `authority_header`
  * **New Data Sources:** `incapsula_gcp_domains`, `incapsula_gcp_regions`, `incapsula_gcp_psc_target`
  * `incapsula_site` data source now returns `cloud_type`, `is_load_balancer_site` and `authority_header`
  * New guides for Imperva for Google Cloud onboarding and security

DEPRECATIONS:
- `incapsula_abp_websites` is deprecated in favor of the new ABP v2 resources ([#687](https://github.com/imperva/terraform-provider-incapsula/pull/687))

IMPROVEMENTS:
- test(site): stop sending `domain_validation` in `TestAccIncapsulaSite_DeprecationFlagChangeAttributes` ([#705](https://github.com/imperva/terraform-provider-incapsula/pull/705))
- Fix failing test case ([#707](https://github.com/imperva/terraform-provider-incapsula/pull/707))
- Fix test case with `testAccProvider` only ([#708](https://github.com/imperva/terraform-provider-incapsula/pull/708))
- Fix account tests ([#712](https://github.com/imperva/terraform-provider-incapsula/pull/712))


## 3.42.0 (Nov 3, 2026)

FEATURES:
* **New Data Source:** `incapsula_account` — search for accounts by name ([#696](https://github.com/imperva/terraform-provider-incapsula/pull/696))

IMPROVEMENTS:
- test(siem): use real S3 path in acceptance test ([#703](https://github.com/imperva/terraform-provider-incapsula/pull/703))


## 3.41.1 (Oct 29, 2026)

FEATURES:
* **New Data Source:** `incapsula_site` — search for sites by name ([#694](https://github.com/imperva/terraform-provider-incapsula/pull/694))
* **New Resource:** `incapsula_siem_generic_http_connection` — manages a SIEM generic HTTP connection ([#697](https://github.com/imperva/terraform-provider-incapsula/pull/697))

IMPROVEMENTS:
- Site resource: stop sending ignore_grace_period on delete ([#700](https://github.com/imperva/terraform-provider-incapsula/pull/700))

BUG FIXES:
- fix(account_user): read approved_ips as set on update ([#701](https://github.com/imperva/terraform-provider-incapsula/pull/701))



## 3.40.1 (Oct 8, 2026)

BUG FIXES:
- Updated documentation for incapsula_site resource ([#690](https://github.com/imperva/terraform-provider-incapsula/pull/690))
- fix(ai-application-security): gate configuration in Read to EDGE apps ([#691](https://github.com/imperva/terraform-provider-incapsula/pull/691))



## 3.40.0 (Sep 3, 2026)

FEATURES:
* **New Resource:** `incapsula_ai_application_security_application` — manages an AI Application Security application (SDK, EDGE, or API deployment type) ([#676](https://github.com/imperva/terraform-provider-incapsula/pull/676))
* **New Resource:** `incapsula_ai_application_security_policy` — manages an AI Application Security policy with an ordered set of guardrails attached to the PROMPT or RESPONSE phase ([#676](https://github.com/imperva/terraform-provider-incapsula/pull/676))
* **New Resource:** `incapsula_ai_application_security_api_key` — manages an AI Application Security API key for an application ([#676](https://github.com/imperva/terraform-provider-incapsula/pull/676))

BUG FIXES:
- custom certificate hardcoded id fix ([#680](https://github.com/imperva/terraform-provider-incapsula/pull/680))


## 3.39.3 (Aug 19, 2026)

BUG FIXES:
- Fix cloud origin resource url ([#675](https://github.com/imperva/terraform-provider-incapsula/pull/675))


## 3.39.2 (Aug 13, 2026)

BUG FIXES:
- Revert fix for: Occasional 401 error when creating domains ([#672](https://github.com/imperva/terraform-provider-incapsula/pull/672))


## 3.39.1 (Aug 11, 2026)

BUG FIXES:
- Rename field from originTlsPolicy to originSslProtocol for cloud origin resource ([#668](https://github.com/imperva/terraform-provider-incapsula/pull/668))


## 3.39.0 (Jul 22, 2026)

FEATURES:
* **New Resource:** `incapsula_cloud_origin_domain`

BUG FIXES:
- fix: Add retry with exponential backoff for transient API failures ([#663](https://github.com/imperva/terraform-provider-incapsula/pull/663))


## 3.38.3 (Jun 1, 2026)

BUG FIXES:
- Show Error properly when creation of a site with WC as primary domain fails ([#644](https://github.com/imperva/terraform-provider-incapsula/pull/644))
- Verify the API credentials using the lightweight verify endpoint issue ([#646](https://github.com/imperva/terraform-provider-incapsula/pull/646))


## 3.38.2 (May 3, 2026)

BUG FIXES:
- Revert Incap Rule deletion - disable before delete, a new fix will be released soon


## 3.38.1 (Apr 26, 2026)

BUG FIXES:
- Incap Rule deletion - disable before delete (issue #626) ([#639](https://github.com/imperva/terraform-provider-incapsula/pull/639))


## 3.38.0 (Feb 25, 2026)

FEATURES:
Resource Update: Support approved_ips on account_user resource


## 3.37.1 (Jan 25, 2026)

BUG FIXES:
- Account_role: support caid for role delete  ([#622](https://github.com/imperva/terraform-provider-incapsula/pull/622))


## 3.37.0 (Jan 18, 2026)

FEATURES:
* **New Resource:** `incapsula_api_client`

IMPROVEMENTS:
- add PQC flag to site ssl config resource([#613](https://github.com/imperva/terraform-provider-incapsula/pull/613))

BUG FIXES:
- V3 Site: Cant Create site under sub account  ([#619](https://github.com/imperva/terraform-provider-incapsula/pull/619))


## 3.36.0 (Jan 04, 2026)

IMPROVEMENTS:
- Support client_apps & countries & continents in bot_access_control rule exception([#606](https://github.com/imperva/terraform-provider-incapsula/pull/606))

BUG FIXES:
Site_v3: Don't save account id change to state  ([#605](https://github.com/imperva/terraform-provider-incapsula/pull/605))
Account_role: Support caid for account role editing  ([#610](https://github.com/imperva/terraform-provider-incapsula/pull/610))


## 3.35.1 (Oct 27, 2025)

IMPROVEMENTS:
- Improve documentation for compatibility constraints for v1/v3 site resources ([#595](https://github.com/imperva/terraform-provider-incapsula/pull/595))


## 3.35.0 (Sep 28, 2025)

IMPROVEMENTS:
- Added HidePositionInLine attribute to the waiting room resource ([#584](https://github.com/imperva/terraform-provider-incapsula/pull/584))


## 3.34.4 (Sep 7, 2025)

BUG FIXES:
Fixed documentation for ssl_instructions and ssl_validation ([#588](https://github.com/imperva/terraform-provider-incapsula/pull/588))
Converting datatype int to int64 to handle 32 bit systems ([#590](https://github.com/imperva/terraform-provider-incapsula/pull/590))
incapsula_custom_certificate resource update flow crash ([#591](https://github.com/imperva/terraform-provider-incapsula/pull/591))



## 3.34.3 (Jun 30, 2025)

BUG FIXES:
- Fixing the waf_security_rule.html.markdown documentation. ([#580](https://github.com/imperva/terraform-provider-incapsula/pull/580))
- Remove validation from domain field . ([#581](https://github.com/imperva/terraform-provider-incapsula/pull/581))
- Omit the HstsConfiguration and TLSConfigurations. ([#582](https://github.com/imperva/terraform-provider-incapsula/pull/582))



## 3.34.2 (Jun 18, 2025)

BUG FIXES:
- Parse error while converting from int to int64. Added a fix to convert it properly. ([#578](https://github.com/imperva/terraform-provider-incapsula/pull/578))



## 3.34.1 (Jun 09, 2025)

BUG FIXES:
- Bug fix on incapsula_ssl_instuctions where account certificate was not ignored  ([#573](https://github.com/imperva/terraform-provider-incapsula/pull/573))
- Documentation update to remove the unwanted html tag ([#574](https://github.com/imperva/terraform-provider-incapsula/pull/574))
- Omit refId in incapsula_site_v3 when marshaling to JSON if the field has no value ([#575](https://github.com/imperva/terraform-provider-incapsula/pull/575))



## 3.34.0 (May 19, 2025)

IMPROVEMENTS:
- Added to incapsula_account resource optional field inactivity_timeout ([#563](https://github.com/imperva/terraform-provider-incapsula/pull/563))

BUG FIXES:
- Converting datatype int to int64 to handle 32 bit systems ([#566](https://github.com/imperva/terraform-provider-incapsula/pull/566))



## 3.33.0 (Apr 27, 2025)

IMPROVEMENTS:
- Allow deletion of the last domain for v1 sites that have migrated to the v3 resource  ([#553](https://github.com/imperva/terraform-provider-incapsula/pull/553))
- Ignore grace period for site deletion ([#554](https://github.com/imperva/terraform-provider-incapsula/pull/554))
- Support sub-account on resource_mtls_client_to_imperva_certificate_site_association  ([#555](https://github.com/imperva/terraform-provider-incapsula/pull/555))


## 3.32.0 (Mar 31, 2025)

IMPROVEMENTS:
- support sub account on incapsula_mtls_imperva_to_origin_certificate_site_association resource ([#540](https://github.com/imperva/terraform-provider-incapsula/pull/540))
- Added support for ref_id and active fields in incapsula_site_v3 resource ([#544](https://github.com/imperva/terraform-provider-incapsula/pull/544))
- Added site masking settings to site-log-configuration resource ([#545](https://github.com/imperva/terraform-provider-incapsula/pull/545))


## 3.31.0 (Mar 24, 2025)

FEATURES:
* **New Resource:** `incapsula_site_log_configuration`


## 3.30.2 (Mar 16, 2025)

BUG FIXES:
- Fix block duration fields ([#536](https://github.com/imperva/terraform-provider-incapsula/pull/536))


## 3.30.1 (Mar 13, 2025)

- Fix corrupted release


## 3.30.0 (Mar 13, 2025)

FEATURES:
* **New Resource:** `incapsula_site_cache_configuration`

IMPROVEMENTS:
- Adding Block duration parameters to incap_rule resource ([#517](https://github.com/imperva/terraform-provider-incapsula/pull/517))
- Documentation improvements

BUG FIXES:
- Fix Terraform crash caused by incorrect site_id usage in ManagedCertificate resource ([#508](https://github.com/imperva/terraform-provider-incapsula/pull/508))
- Removing the account id from the request body for update site ([#514](https://github.com/imperva/terraform-provider-incapsula/pull/514))
- Adding send_notifications to the incap_rule resource ([#515](https://github.com/imperva/terraform-provider-incapsula/pull/515))


## 3.29.3 (Feb 24, 2025)

IMPROVEMENTS:
- Bug fix for the data source incapsula_ssl_instructions – The site certificate process could not be completed when an auto-discovered domain existed due to missing SANs. These SANs were not added to the certificate if the corresponding domains originated through the auto-discovered domain mechanism. ([#511](https://github.com/imperva/terraform-provider-incapsula/pull/511))
 

## 3.29.0 (Feb 02, 2025)

IMPROVEMENTS:
- Deprecation: waf_log_setup resource ([#504](https://github.com/imperva/terraform-provider-incapsula/pull/504))
- removed dnsms dataset  ([#504](https://github.com/imperva/terraform-provider-incapsula/pull/504))
 


## 3.28.3 (Jan 05, 2025)

IMPROVEMENTS:
- Organize resources tree by products ([#494](https://github.com/imperva/terraform-provider-incapsula/pull/494))


BUG FIXES:
- Updates the log to avoid printing the user details ([#492](https://github.com/imperva/terraform-provider-incapsula/pull/492))
- Fix link in site_v3 docs ([#495](https://github.com/imperva/terraform-provider-incapsula/pull/495))
- incapsula_security_rule_exception resource - Remove usages of ignored parameter 'url_patterns' and add deprecation message ([#496](https://github.com/imperva/terraform-provider-incapsula/pull/496))
- Improve docs in security_rule_exception resource ([#497](https://github.com/imperva/terraform-provider-incapsula/pull/497))


## 3.28.2 (Dec 16, 2024)

IMPROVEMENTS:
- Fix managed certificate existence check ([#485](https://github.com/imperva/terraform-provider-incapsula/pull/485))
- Adding an example for a policy exception that's assign to a site ([#488](https://github.com/imperva/terraform-provider-incapsula/pull/488))


## 3.28.0 (Dec 9, 2024)

FEATURES:
* **New Resource:** `incapsula_siem_connnection_sftp`
added cwaf, attack analytics and dnsms log configurations
added new fields to log configuration resource (compression,encryption)
added datasets to log-configuration

IMPROVEMENTS:
Add accountId parameter to managed certificate resource ([#481](https://github.com/imperva/terraform-provider-incapsula/pull/481))
Remove 'restore defaults' logic when deleting application delivery resource ([#482](https://github.com/imperva/terraform-provider-incapsula/pull/482))



## 3.27.1 (Nov 10, 2024)

FEATURES:
New Incapsula site, SSL and domain management model:
* **New Resource:** `incapsula_ssl_instructions` for SSL configuration guidance
* **New Resource:** `incapsula_domain` for managing domains
* **New Resource:** `incapsula_managed_certificate_settings` for certificate settings configuration
* **New Resource:** `incapsula_site_v3` for site management (v3 API)
* **New Resource:** `incapsula_ssl_validation` for SSL validation setup


IMPROVEMENTS:
- Add info about adaptive ddos mode ([#467](https://github.com/imperva/terraform-provider-incapsula/pull/467))



## 3.26.1 (Oct 14, 2024)

IMPROVEMENTS:
- Update documentation sub account and additive ddos ([#465](https://github.com/imperva/terraform-provider-incapsula/pull/465))
- Change how empty data values in policies are suppressed ([#440](https://github.com/imperva/terraform-provider-incapsula/pull/440))



## 3.26.0 (Oct 1, 2024)

IMPROVEMENTS:
- Adding unknownClientsChallenge and blockNonEssentialBots to the waf security ddos rules ([#459](https://github.com/imperva/terraform-provider-incapsula/pull/459))
- Adding validation in incapsula_security_rule_exception for url_patterns <> url ([#461](https://github.com/imperva/terraform-provider-incapsula/pull/461))


## 3.25.6 (Sep 19, 2024)

IMPROVEMENTS:
- Add adpative DDoS activation mode to WAF security rule ([#456](https://github.com/imperva/terraform-provider-incapsula/pull/456))


## 3.25.5 (Jul 15, 2024)

IMPROVEMENTS:
- fix site ssl settings documentation ([#454](https://github.com/imperva/terraform-provider-incapsula/pull/454))


## 3.25.4 (Jul 03, 2024)

IMPROVEMENTS:
- Change outputs for SSL verification records so they always exist and have values when using CNAME verification. ([#439](https://github.com/imperva/terraform-provider-incapsula/pull/439))
- Ato - support site id in import command ([#449](https://github.com/imperva/terraform-provider-incapsula/pull/449))

## 3.25.3 (June 13, 2024)

IMPROVEMENTS:
- Account export capability for ATO ([#430](https://github.com/imperva/terraform-provider-incapsula/pull/430))


## 3.25.2 (June 3, 2024)

IMPROVEMENTS:
- Add optional account id parameter to the site ssl settings resource ([#424](https://github.com/imperva/terraform-provider-incapsula/pull/424))


## 3.25.0 (May 20, 2024)

FEATURES:
* **New Resource:** `incapsula_mtls_imperva_to_origin_certificate`

IMPROVEMENTS:
- SiemLogConfiguration: Adding support for SIGNIFICANT_SCRIPT_DISCOVERY and SIGNIFICANT_DATA_TRANSFER_DISCOVERY ([#420](https://github.com/imperva/terraform-provider-incapsula/pull/420))


## 3.24.0 (May 12, 2024)

FEATURES:
* **New Resource:** `incapsula_certificate_signing_request`

IMPROVEMENTS:
- Change error pages to full-update endpoint ([#414](https://github.com/imperva/terraform-provider-incapsula/pull/414))
- add docs for mtls imperva to origin resource ([#418](https://github.com/imperva/terraform-provider-incapsula/pull/418))


## 3.23.1 (Apr 1, 2024)

- removing deprecated account id from policy dto upon update ([#411](https://github.com/imperva/terraform-provider-incapsula/pull/411))
- fix client_certificate_test ([#412](https://github.com/imperva/terraform-provider-incapsula/pull/412))


## 3.23.0 (Mar 31, 2024)

IMPROVEMENTS:
- Add auth type to custom certificate resource ([#402](https://github.com/imperva/terraform-provider-incapsula/pull/402))
- Extending the site ssl settings resource and adding inbound TLS settings that will allow clients to configure which tls versions and which ciphers to use at the site level.
  And extending the already existing ssl settings resource tests to cover inbound TLS settings. ([#406](https://github.com/imperva/terraform-provider-incapsula/pull/406))
- Use different operation name for the new delivery rules resource ([#407](https://github.com/imperva/terraform-provider-incapsula/pull/407))


## 3.22.1 (Mar 25, 2024)

IMPROVEMENTS:

- Delivery rules configuration improvements ([#398](https://github.com/imperva/terraform-provider-incapsula/pull/398))
- deprecating account id for incapsula_policy use incapsula_account_policy_association instead ([#400](https://github.com/imperva/terraform-provider-incapsula/pull/398))
- siem_log_configuration: fix documentation ([#401](https://github.com/imperva/terraform-provider-incapsula/pull/401))



## 3.22.0 (Mar 10, 2024)

FEATURES:

* **New Resource:** `incapsula_siem_connnection_splunk`
* **New Resource:** `incapsula_simplified_redirect_rules_configuration.go`
* **New Resource:** `incapsula_delivery_rules_configuration.go`


## 3.21.5 (Feb 14, 2024)

- Change account_user URLs (internal change) ([#391](https://github.com/imperva/terraform-provider-incapsula/pull/391))


## 3.21.4 (Feb 4, 2024)

IMPROVEMENTS:

- Add HTTP2 attributes in account and sub-account resources ([#388](https://github.com/imperva/terraform-provider-incapsula/pull/388))

## 3.21.3 (Jan 25, 2024)

- incapsula_site_ssl_settings: Revert last changes ([#386](https://github.com/imperva/terraform-provider-incapsula/pull/386))


## 3.21.2 (Jan 10, 2024)

- Documentation fixes


## 3.21.1 (Jan 8, 2024)

- Documentation fixes
- Incapsula_account: fix bug of roles name ([#378](https://github.com/imperva/terraform-provider-incapsula/pull/378))
- incapsula_mtls_client_to_imperva_ca_certificate: fix parameter name ([#379](https://github.com/imperva/terraform-provider-incapsula/pull/379))
- incapsula_security_rule_exception: fix bug ([#380](https://github.com/imperva/terraform-provider-incapsula/pull/380))


## 3.21.0 (Nov 20, 2023)

IMPROVEMENTS:

* Add ABP identification failed error page to application delivery resource ([#370](https://github.com/imperva/terraform-provider-incapsula/pull/370))


## 3.20.6 (Nov 7, 2023)

* Incapsula_Api_Security_API_Config bug fix - missing base path in update method ([#368](https://github.com/imperva/terraform-provider-incapsula/pull/368))


## 3.20.6 (Oct 29, 2023)

* Vulnerabilities fixes ([#361](https://github.com/imperva/terraform-provider-incapsula/pull/361)([#365](https://github.com/imperva/terraform-provider-incapsula/pull/365))
* Incapsula_site documentation fixes ([#363](https://github.com/imperva/terraform-provider-incapsula/pull/363))
* Incapsula_waf_security_rule documentation fixes ([#362](https://github.com/imperva/terraform-provider-incapsula/pull/362))

## 3.20.5 (Oct 18, 2023)

* Incapsula_application_delivery - fix http2 flag([#359](https://github.com/imperva/terraform-provider-incapsula/pull/359))

## 3.20.4 (Sep 27, 2023)

* Incapsula_notification_policy documentation fixes ([#355](https://github.com/imperva/terraform-provider-incapsula/pull/355))
* Incapsula_abp_websites documentation fixes ([#356](https://github.com/imperva/terraform-provider-incapsula/pull/356q))


## 3.20.3 (Sep 18, 2023)

* Incapsula_account_policy_association and client resources bug fixes ([#351](https://github.com/imperva/terraform-provider-incapsula/pull/351))


## 3.20.2 (Sep 10, 2023)

* incapsula_bots_configuration resource documentation fix ([#345](https://github.com/imperva/terraform-provider-incapsula/pull/345))
* Incapsula_account_policy_association resource documentation fix ([#346](https://github.com/imperva/terraform-provider-incapsula/pull/346))


## 3.20.1 (Aug 28, 2023)

* Incapsula_data_center_configuration resource: fix documentation ([#341](https://github.com/imperva/terraform-provider-incapsula/pull/341))
* Incapsula_account_ssl_settings resource: fix documentation ([#342](https://github.com/imperva/terraform-provider-incapsula/pull/342))


## 3.20.0 (Jul 26, 2023)

FEATURES:

* **New Resource:** `incapsula_ato_site_allowlist`
* **New Resource:** `incapsula_ato_endpoint_mitigation_configuration`


## 3.19.0 (Jul 12, 2023)

FEATURES:

* **New Resource:** `incapsula_abp_websites`

IMPROVEMENTS:

* Adding CSP for SIEM Log configuration producer and the accompanying datasets ([#334](https://github.com/imperva/terraform-provider-incapsula/pull/334)))

## 3.18.3 (Jul 05, 2023)

BUG FIXES:

* Incapsula_account resource changes: allow to edit account_name + map naked_domain_san_for_new_www_sites value on Read ([#325](https://github.com/imperva/terraform-provider-incapsula/pull/325))


## 3.18.2 (Jun 26, 2023)

BUG FIXES:

* Policy resource - fix bug with empty policyDataExceptions array in local resource always shows diff ([#322](https://github.com/imperva/terraform-provider-incapsula/pull/322))


## 3.18.1 (Jun 11, 2023)

BUG FIXES:

* Fix documentation site_ssl_settings resource ([#317](https://github.com/imperva/terraform-provider-incapsula/pull/317))
* Fix import for site_ssl_settings resource ([#318](https://github.com/imperva/terraform-provider-incapsula/pull/318))
* Fix rewrite_existing cannot be set to false in incap_rule resource ([#319](https://github.com/imperva/terraform-provider-incapsula/pull/319))


## 3.18.0 (May 29, 2023)

FEATURES:

* **New Resource:** `incapsula_site_ssl_settings`

## 3.17.0 (May 17, 2023)

IMPROVEMENTS:

* incapsula_account - support managing consent ([#307](https://github.com/imperva/terraform-provider-incapsula/pull/307))
* incapsula_siem_log_configuration - Support ATO and AUDIT_TRAIL  ([#308](https://github.com/imperva/terraform-provider-incapsula/pull/308))

## 3.16.1 (Mar 22, 2023)

IMPROVEMENTS:

* incapsula_application_delivery - support compression_type ([#301](https://github.com/imperva/terraform-provider-incapsula/pull/301))

## 3.15.2 (Feb 26, 2023)

BUG FIXES:

* Fix a bug of '+' character in a user's email ([#292](https://github.com/imperva/terraform-provider-incapsula/pull/292))

## 3.15.1 (Feb 6, 2023)

BUG FIXES:  

* Fix unchangeable attributes bug in account resource ([#284](https://github.com/imperva/terraform-provider-incapsula/pull/284))
* Fix bug in import command of siem_log_configuration and incapsula_siem_connection resources ([#285](https://github.com/imperva/terraform-provider-incapsula/pull/285))


## 3.15.0 (Feb 6, 2023)

FEATURES:

* **New Resource:** `incapsula_waiting_room`


* ## 3.14.0 (Jan 15, 2023)

FEATURES:

* **New Resource:** `incapsula_site_domain_configuration`
* **New Resource:** `incapsula_siem_log_configuration`
* **New Resource:** `incapsula_siem_connection`


## 3.13.0 (Jan 8, 2023)

FEATURES:

* **New Resource:** `incapsula_account_role`
* **New Resource:** `incapsula_account_user`

* **New DataSource:** `incapsula_account_permissions`


## 3.12.0 (Dec 11, 2022)

IMPROVEMENTS:

* incapsula_incap_rule - Incap rules enable flag ([#259](https://github.com/imperva/terraform-provider-incapsula/pull/259))


## 3.11.0 (Dec 4, 2022)

FEATURES:

* **New Resource:** incapsula_bots_configuration

IMPROVEMENTS:

* incapsula_incap_rule - Support overrideExisting Flag ([#244](https://github.com/imperva/terraform-provider-incapsula/pull/244))
* incapsula_account_policy_association - added available_policy_ids optional argument + move to v3 apis to improve performance ([#250](https://github.com/imperva/terraform-provider-incapsula/pull/250))


BUG FIXES:

* Fix issue #234 - remove omitempty for boolean fields ([#247](https://github.com/imperva/terraform-provider-incapsula/pull/247))


## 3.10.3 (Nov 20, 2022)

BUG FIXES:

* adding current account id support to incapsula_policy_asset_association ([#243](https://github.com/imperva/terraform-provider-incapsula/pull/243))


## 3.10.2 (Oct 31, 2022)

BUG FIXES:

* policy resource fails to read when account_id param is not provided ([#240](https://github.com/imperva/terraform-provider-incapsula/pull/240))

## 3.10.1 (Oct 31, 2022)

BUG FIXES:

* Fix account ssl settings resource documentation ([#238](https://github.com/imperva/terraform-provider-incapsula/pull/238))


## 3.10.0 (Oct 30, 2022)

FEATURES:

* **New Resource:** incapsula_account_ssl_settings

Deprecations: wildcard_san_for_new_sites, naked_domain_san_for_new_www_sites and support_all_tls_versions in account resource are now deprecated, matched arguments in the account SSL settings resource should be used instead

BUG FIXES:

* Adding account status response to the client object. This allows to have the account context on any client request. ([#232](https://github.com/imperva/terraform-provider-incapsula/pull/232))
* Adding account type to the account status response. ([#232](https://github.com/imperva/terraform-provider-incapsula/pull/232))
* Adding current account to the policy actions. This allows a reseller to manage its accounts' policies ([#232](https://github.com/imperva/terraform-provider-incapsula/pull/232))

## 3.9.1 (Oct 20, 2022)

BUG FIXES:

* documentation corrections ([#229](https://github.com/imperva/terraform-provider-incapsula/pull/229))


## 3.9.0 (Oct 20, 2022)

FEATURES:

* **New Resource:** `incapsula_mtls_client_to_imperva_ca_certificate`
* **New Resource:** `incapsula_mtls_client_to_imperva_ca_certificate_site_settings`
* **New Resource:** `incapsula_mtls_client_to_imperva_ca_certificate_site_association`

BUG FIXES:

* fix documentation of api_security_api_config ([#224](https://github.com/imperva/terraform-provider-incapsula/pull/224))


## 3.8.7 (Oct 3, 2022)

BUG FIXES:

* remove future resource from the documentation ([#219](https://github.com/imperva/terraform-provider-incapsula/pull/219))


## 3.8.6 (Oct 2, 2022)

IMPROVEMENTS:

* incapsula_subaccount: Support for setting default data region for subaccounts ([#207](https://github.com/imperva/terraform-provider-incapsula/pull/207))

BUG FIXES:

* incapsula_policy: fixing bug that clears policy account's defaults when updating policy resource. ([#211](https://github.com/imperva/terraform-provider-incapsula/pull/211))
* The parameters `incapsula_site.restricted_cname_reuse` and `invalid_param_name_violation_action` in all `incapsula_api_security` resources should not be used as they are currently not supported (will be in the future) ([#215](https://github.com/imperva/terraform-provider-incapsula/pull/215))
   


## 3.8.5 (Aug 31, 2022)

BUG FIXES:

* Add retries of read operations when fail ([#200](https://github.com/imperva/terraform-provider-incapsula/pull/200))
* incapsula_api_security_site_config: make is_automatic_discovery_api_integration_enabled optional to align with BE API ([#205](https://github.com/imperva/terraform-provider-incapsula/pull/205))


## 3.8.4 (Aug 17, 2022)

BUG FIXES:

* incapsula_subaccount: fix 'read' method to use another API to the backend ([#197](https://github.com/imperva/terraform-provider-incapsula/pull/197))

## 3.8.3 (Aug 11, 2022)

BUG FIXES:

* remove future resource from the documentation ([#195](https://github.com/imperva/terraform-provider-incapsula/pull/195))

## 3.8.2 (Aug 3, 2022)

BUG FIXES:

* incapsula_application_delivery: return ports to default upon deleting the resource ([#189](https://github.com/imperva/terraform-provider-incapsula/pull/189))

## 3.8.1 (Jul 5, 2022)

IMPROVEMENTS:

* incapsula_site: Add cname option to domain validation options

BUG FIXES:

* incapsula_account_policy_association: change default_waf_policy_id to be optional - for customers who have not migrated yet to waf policy ([#185](https://github.com/imperva/terraform-provider-incapsula/issues/185))
* incapsula_site: change default values from string to bool ([#186](https://github.com/imperva/terraform-provider-incapsula/issues/186))


## 3.8.0 (Jul 4, 2022)

FEATURES:

* **New Resource:** `incapsula_account-policy-association`
* **New Resource:** `incapsula_application_delivery`
* **New Resource:** `incapsula_site_monitoring`

* **New DataSource:** `account-data`


## 3.7.0 (June 30, 2022)

FEATURES:

* **New Resource:** `incapsula_waf_log_setup`

## 3.6.0 (June 8, 2022)

FEATURES:

* **New Resource:** `incapsula_custom_hsm_certificate`

## 3.5.2 (May 16, 2022)

IMPROVEMENTS:

* Add deprecation message to already deprecated resources (old data_center resources)

BUG FIXES:

* incapsula_site: formatting parameters with %t fails if the values are strings, not bool ([#158](https://github.com/imperva/terraform-provider-incapsula/issues/158))
* incapsula_site: add retries when configuring site after creating it - to allow the site creation to fully finish ([#165](https://github.com/imperva/terraform-provider-incapsula/issues/165))
* incapsula_notification_center_policy: Fix redundant slash in path issue ([#162](https://github.com/imperva/terraform-provider-incapsula/issues/162))
* incapsula_origin_pop: avoid crashing when upgrading from version 2* to 3* without changing the resource format in the state file([#167](https://github.com/imperva/terraform-provider-incapsula/issues/167))

## 3.5.1 (Released)

BUG FIXES:

* Fix a bug where naked_domain_san and wildcard_san attributes on site resource weren't handled by 'modify' method

## 3.5.0 (Released)

FEATURES:

* **New Resource:** `CSP_Site_configuration`, `CSP_Site_domain`

IMPROVEMENTS:

* Add operation type to HTTP client calls
* Fix acceptance test for Custom Certificate resource


## 3.4.0 (Released) 

* Add support for notification center

## 3.3.4 (Released) 

* Fix bug in Custom Certificate resource

## 3.3.3 (Released)

* Fix pagination bug in sub-account resource

## 3.3.2 (Released)

* Edit business logic, add acceptance test for incapsula_txt_record resource

## 3.3.1 (Released)

* No Changes were detected

## 3.3.0 (Released)

* SubAccount resource addition (incapsula_subaccount)

## 3.2.2 (Released)

* Support 'force-risky-operation' header for cache settings

## 3.2.1 (Released)

* Fix custom_certificate resource: remove 'ForceNew' and unecessary base64 encoding

## 3.1.1 (Released)

* Fix `perf_response_cache_404_time` in the `site` resource. Validate if its value is divisible by 60
* Make `original_data_center_id` deprecated in the `site` resource
* Add "ForceNew" for `method` and `path` arguments in the `api_security_endpoint_config` resource

## 3.1.0 (Released)

* Support API-Security with new resources: api_security_api_config, api_security_endpoint_config,
  api_security_site_config

## 3.0.1 (Released)

* Fix TTL attribute of incap_rule resource: enable zero as value
* New attribute on site resource: strict_cname_reuse

## 3.0.0 (Released)

* New resource: data_centers_configuration
* Remove unnecessary 'ForceNew' from attributes of site resource

## 2.9.0 (Released)

* Fix `acceleration_level` in the `site` resource
* Fix support for `continents` in the `security_rule_exception` resource
* Fix the default value for `seal_location` in the `site` resource
* Fix documentation for the `security_rule_exception` resource
* Add TF provider version to HTTP client calls

## 2.8.0 (Released)
* Add new `incap_rule` properties and `RULE_ACTION_FORWARD_TO_PORT` action
* Fix `security_rule_exception` import
* Fix redundant `data_center_server` when `enabled=false`
* Fix `origin_pop` import
* Add `policy_asset_association` import
* Fix `site` resource to use the `logs_account_id` for various methods (read/update)
* Fix `site` resource to read/update `seal_location`

## 2.7.5 (Released)
* Fixed `naked_domain_san` and `wildcard_san` on the `site` resource.
* Adding edit `server_address` ability to `data_center` resource.
* Updating several resources parameters to include `ForceNew`.

## 2.7.4 (Released)

* Add retry logic to `site` and `data_center` resources
* Set the `dns_record_name` in the `site` resource
* Add the `naked_domain_san` in the `site` resource
* Add the `wildcard_san` in the `site` resource
* Update type `PerformanceSettings` struct to omit when empty except the mode_level
* Add `txt_record_value_*` resource
* Update the `site` resource value `site_ip` to be computed
* Fix the `site_ip` to store in state file
* Fix `data_storage_region` issue in `account` resource, defaults to `US`

## 2.7.3 (Released)

* Set the `log_level` in the `site` resource to be optional
* Fix `omitempty` issues in `client_performance`

## 2.7.2 (Released)

* Fix documentation bug for `account` resource

## 2.7.1 (Released)

* Fix documentation bug for origin POP codes

## 2.7.0 (Released)

* Add support for setting the data center's origin POP with a new synthetic resource
* Fix a bug on setting `is_content` on the `data_center` resource
* Remove old `acl_security_rule` resource as it has been migrated to the `policy` resource
* Update all documentation to include all import operations

## 2.6.2 (Released)

* Provider fixes `parameters` on SQL Injection Security Exception resource
* Merged support for account creation (used by re-sellers) w/ fixes

## 2.6.1 (Released)

* Provider has landed in the Terraform Registry
* Cleared out old GitHub workflows

## 2.6.0 (Released)

* Add support for policy management

## 2.5.0 (Unreleased)

* Add support for performance settings in the `site` resource

## 2.4.0 (Unreleased)

* Add support for site masking settings
* Add support for specifying the log level on a site
* Re-factor internal site resource (lots of copy/pasta in create and update)
* Fix an issue with computed and optional attributes for `data_storage_region`
* Configure `site` resource values during an update for: `active`, `acceleration_level`, `seal_location`, `domain_redirect_to_full`, `remove_ssl`, `ignore_ssl`

## 2.3.0 (Unreleased)

* Add support for setting the data storage region on a site
* Remove the deprecated setting for `is_standby` on the `data_center` resource (`is_enabled` replaces this functionality); should resolve flapping integration tests + potential production issues
* Properly configuring `site` resource values for: `active`, `acceleration_level`, `seal_location`, `domain_redirect_to_full`, `remove_ssl`, `ignore_ssl`
* Added `domain_verification` as an exported variable for the `site` resource

## 2.2.0 (Unreleased)

* Add support for cache rules
* Improve documentation
* Fix Incap Rule example bugs

## 2.1.0 (Released)

Add checks for resource destruction during reads. The following resources have been updated:

* ACL Security Rule
* Certificate
* Data Center
* Data Center Server
* Incap Rule
* Security Rule Exception
* Site
* WAF Security Rule

## 2.0.0 (Released)

As we near certification readiness, we've made lots of changes to the provider. Backwards incompatible changes have been made to the Incap Rule resources. Please review the documentation. Changes below:

* All acceptance and unit tests now pass. There was a race condition issue with dependencies - see this Hashicorp issues: https://github.com/hashicorp/terraform/issues/23169 and https://github.com/hashicorp/terraform/issues/23635
* Migrate `resource_incap_rule` to use APIv2. See updated documentation and example files for the latest resource spec.
* Add fixes for data center and data center server result codes (oscillation between strings and ints)
* Fix importing of various resources: data center, data center server, Incap Rule, etc.
* Fix ceriticate argument requirements (thanks @areifert)
* Added GitHub workflow integration for side builds prior to certification (thanks @pklime2)
* Upgrade to Terraform v0.12
* Migrate to standalone Terraform SDK
* Started to improve consistency of error log messages (Site IDs, Rule IDs, etc.) 

## 1.0.0 (Released)

Initial release of the Incapsula Terraform Provider.
