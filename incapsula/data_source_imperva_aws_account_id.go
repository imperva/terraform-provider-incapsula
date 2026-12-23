package incapsula

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceIncapsulaImpervaAwsAccountId() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIncapsulaImpervaAwsAccountIdRead,
		Description: "Retrieves the Imperva AWS account ID to share an AWS CloudFront VPC origin with through AWS RAM.",

		Schema: map[string]*schema.Schema{
			"account_id": {
				Type:        schema.TypeString,
				Description: "The account ID (caid) used to scope the request. When omitted, the account of the API credentials is used.",
				Optional:    true,
			},
			"aws_account_id": {
				Type:        schema.TypeString,
				Description: "The ID of the Imperva AWS account to share the CloudFront VPC origin with.",
				Computed:    true,
			},
		},
	}
}

func dataSourceIncapsulaImpervaAwsAccountIdRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*Client)

	accountID := d.Get("account_id").(string)

	awsAccountID, err := client.GetImpervaAwsAccountId(accountID)
	if err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("aws_account_id", awsAccountID); err != nil {
		return diag.FromErr(err)
	}
	d.SetId(awsAccountID)

	return nil
}
