---
subcategory: "Cloud WAF - Site Management"
layout: "incapsula"
page_title: "incapsula_cloud_origin_domain"
description: |-
  Provides a Cloud Origin Domain resource for Imperva for AWS sites.
---

# incapsula_cloud_origin_domain

Provides a Cloud Origin Domain resource for connecting AWS origins to Imperva for AWS (PUBLIC_CLOUD) sites.

This resource registers your AWS origin (ALB, NLB, or custom domain) with Imperva. Imperva then generates an origin domain that you configure in your AWS CloudFront distribution to route traffic through Imperva's security layer.

**Note:** Updates are not supported once the cloud origin domain is created. To change any attribute (including `region`, `port`, or `origin_ssl_protocol`), delete the resource and create a new one. A change to `domain` or `vpc_origin_id` replaces the resource.

## Example Usage

### Basic Usage

```hcl
resource "incapsula_site_v3" "aws_site" {
  name       = "my-aws-site"
  type       = "PUBLIC_CLOUD"
  cloud_type = "AWS"
  ref_id     = "cf-dist-E1234567890"
}

resource "incapsula_cloud_origin_domain" "origin" {
  account_id        = incapsula_site_v3.aws_site.account_id
  site_id           = incapsula_site_v3.aws_site.id
  domain            = "internal-alb-1234567890.us-east-1.elb.amazonaws.com"
  region            = "us-east-1"
  origin_ssl_protocol = "TLS_1_2"
}
```

### With All Parameters

```hcl
resource "incapsula_cloud_origin_domain" "origin" {
  account_id        = incapsula_site_v3.aws_site.account_id
  site_id           = incapsula_site_v3.aws_site.id
  domain            = "internal-alb-1234567890.us-east-1.elb.amazonaws.com"
  region            = "us-east-1"
  port              = 8443
  origin_ssl_protocol = "TLS_1_2"
}
```

### Private origin (AWS CloudFront VPC origin)

A private origin is reached through an AWS CloudFront VPC origin in your AWS account, so the origin does not need to be reachable from the internet. You share the VPC origin with the Imperva AWS account through AWS Resource Access Manager (RAM), then set `vpc_origin_id`.

Prerequisites:

1. Private origins are enabled in this environment. Otherwise the `incapsula_imperva_aws_account_id` data source fails with `PRIVATE_ORIGIN_NOT_ENABLED`, and so does the create, at the VPC origin validation step.
2. `region` is listed in `aws_private_supported_regions` of `GET /v3/cloud-origins/config`.
3. The RAM resource share is created in **us-east-1**. CloudFront is a global service, so a CloudFront VPC origin is shared from us-east-1, whatever `region` is.
4. The RAM invitation expires after 12 hours. If it expires before the origin is created, the create fails with `RAM_INVITATION_EXPIRED`. Create a new RAM share with the Imperva AWS account and retry within 12 hours.
5. `port` and `origin_ssl_protocol` are required.

```hcl
provider "aws" {
  alias  = "us_east_1"
  region = "us-east-1"
}

data "incapsula_imperva_aws_account_id" "imperva" {
  account_id = incapsula_site_v3.aws_site.account_id
}

resource "aws_cloudfront_vpc_origin" "app" {
  vpc_origin_endpoint_config {
    name                   = "imperva-private-origin"
    arn                    = aws_lb.internal.arn
    http_port              = 80
    https_port             = 443
    origin_protocol_policy = "https-only"

    origin_ssl_protocols {
      items    = ["TLSv1.2"]
      quantity = 1
    }
  }
}

resource "aws_ram_resource_share" "imperva" {
  provider                  = aws.us_east_1
  name                      = "imperva-private-origin"
  allow_external_principals = true
}

resource "aws_ram_resource_association" "vpc_origin" {
  provider           = aws.us_east_1
  resource_arn       = aws_cloudfront_vpc_origin.app.arn
  resource_share_arn = aws_ram_resource_share.imperva.arn
}

resource "aws_ram_principal_association" "imperva" {
  provider           = aws.us_east_1
  principal          = data.incapsula_imperva_aws_account_id.imperva.aws_account_id
  resource_share_arn = aws_ram_resource_share.imperva.arn

  # Send the invitation only after the VPC origin is in the share.
  depends_on = [aws_ram_resource_association.vpc_origin]
}

resource "incapsula_cloud_origin_domain" "private" {
  account_id          = incapsula_site_v3.aws_site.account_id
  site_id             = incapsula_site_v3.aws_site.id
  domain              = aws_lb.internal.dns_name # the load balancer behind the VPC origin
  region              = "us-east-1"
  port                = 443
  origin_ssl_protocol = "TLS_1_2"
  vpc_origin_id       = aws_cloudfront_vpc_origin.app.id

  depends_on = [
    aws_ram_resource_association.vpc_origin,
    aws_ram_principal_association.imperva,
  ]
}
```

Before it creates a private origin, the provider validates the VPC origin. This call accepts the RAM invitation for Imperva. While the invitation is not yet visible to Imperva (`RAM_INVITATION_NOT_FOUND`) or the VPC origin is not yet accessible (`VPC_ORIGIN_NOT_ACCESSIBLE`), the provider retries until the `create` timeout. All other validation errors (for example `INVALID_VPC_ORIGIN_ID`, `VPC_ORIGIN_IN_USE` or `RAM_INVITATION_EXPIRED`) stop the create at once.

~> **Troubleshooting:** If a network error occurs during the create, the provider can send the create again even though the origin was already created. The next `terraform apply` then fails with `VPC_ORIGIN_IN_USE` (or HTTP 409). Do not create the origin again. Import the existing origin with `terraform import` (ID format `account_id/site_id/origin_id`, see [Import](#import)).

## Argument Reference

The following arguments are supported:

* `account_id` - (Optional) Numeric identifier of the account to operate on. If not specified, operation will be performed on the account identified by the authentication parameters.
* `site_id` - (Required) Numeric identifier of the site. The site type must be set to PUBLIC_CLOUD, with cloud_type = "AWS". Cannot be changed after the resource is created.
* `domain` - (Required) The origin domain (FQDN). Must be a valid fully qualified domain name such as an AWS ALB or NLB hostname (e.g., `internal-alb-1234567890.us-east-1.elb.amazonaws.com`). Cannot be changed after the resource is created. Maximum 253 characters.
* `region` - (Required) The AWS region where the origin is located. Supported values: `us-east-1`, `us-west-2`, `eu-west-1`, `eu-west-2`, `il-central-1`.
* `port` - (Optional) Port number the origin server listens on. Must be 443 or in the range 1024-65535. Default: `443`.
* `origin_ssl_protocol` - (Required) Minimum SSL protocol for the connection to the origin. The selected protocol will be supported along with all higher versions. Supported values: `SSLv3`, `TLS_1_0`, `TLS_1_1`, `TLS_1_2`.
* `vpc_origin_id` - (Optional) ID of the AWS CloudFront VPC origin (`vo_...`) that is shared with the Imperva AWS account through AWS RAM. When set, the origin is a private origin. Must match `^vo_[A-Za-z0-9]+$`, maximum 64 characters. A change replaces the resource. See [Private origin](#private-origin-aws-cloudfront-vpc-origin).

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in format `account_id/site_id/origin_id`.
* `imperva_origin_domain` - The Imperva-generated routing domain. Use this value as the origin domain in your AWS CloudFront distribution to route traffic through Imperva.
* `origin_type` - The origin type returned by the API: `PUBLIC` or `PRIVATE`. Other values can be added later.
* `status` - The status of a private origin (for example `ACTIVE`). Empty for public origins.
* `created_at` - Timestamp when the cloud origin domain resource was created.
* `updated_at` - Timestamp when the cloud origin domain resource was last updated.

## Timeouts

The `timeouts` block lets you set [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for these operations:

* `create` - (Default `5m`) How long the provider retries the validation of `vpc_origin_id` while the RAM invitation is not yet visible to Imperva. Not used for public origins.

## Import

Cloud Origin Domain can be imported using the format `account_id/site_id/origin_id`:

```
$ terraform import incapsula_cloud_origin_domain.example 55865773/123456/789
```

## Usage Notes

1. The site must be created with `type = "PUBLIC_CLOUD"` and `cloud_type = "AWS"` before adding cloud origin domains.
2. A site can have multiple origin domains spread across different AWS regions.
3. After creation, copy the `imperva_origin_domain` value and configure it as the origin domain in your AWS CloudFront distribution.
4. It is recommended to create one site per CloudFront distribution.