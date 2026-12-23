---
subcategory: "Cloud WAF - Site Management"
layout: "incapsula"
page_title: "incapsula_imperva_aws_account_id"
description: |-
  Retrieves the Imperva AWS account ID to share a CloudFront VPC origin with.
---

# incapsula_imperva_aws_account_id (Data Source)

Retrieves the ID of the Imperva AWS account. Use the returned `aws_account_id` as the principal of the AWS RAM resource share that shares your CloudFront VPC origin with Imperva, then set `vpc_origin_id` on [`incapsula_cloud_origin_domain`](../r/cloud_origin_domain.html) to create a private origin.

~> **Note:** Private origins must be enabled in this environment. Otherwise the read fails with `PRIVATE_ORIGIN_NOT_ENABLED`.

## Example Usage

```hcl
data "incapsula_imperva_aws_account_id" "imperva" {}

resource "aws_ram_principal_association" "imperva" {
  provider           = aws.us_east_1
  principal          = data.incapsula_imperva_aws_account_id.imperva.aws_account_id
  resource_share_arn = aws_ram_resource_share.imperva.arn

  # Send the invitation only after the VPC origin is in the share.
  depends_on = [aws_ram_resource_association.vpc_origin]
}
```

## Argument Reference

The following arguments are supported:

* `account_id` - (Optional) The account ID (`caid`) used to scope the request. When omitted, the account of the API credentials is used.

## Attributes Reference

The following attributes are exported:

* `id` - Set to the returned Imperva AWS account ID.
* `aws_account_id` - The 12-digit ID of the Imperva AWS account to share the CloudFront VPC origin with.
