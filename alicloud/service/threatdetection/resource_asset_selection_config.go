// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package threatdetection

import (
	"context"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

const threatDetectionAssetSelectionConfigIDSeparator = ":"

func resourceAliCloudThreatDetectionAssetSelectionConfig() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudThreatDetectionAssetSelectionConfigCreate,
		Read:   resourceAliCloudThreatDetectionAssetSelectionConfigRead,
		Delete: resourceAliCloudThreatDetectionAssetSelectionConfigDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceAliCloudThreatDetectionAssetSelectionConfigImportState,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"business_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringDoesNotContainAny(threatDetectionAssetSelectionConfigIDSeparator),
			},
			"platform": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"all"}, false),
			},
			"resource_directory_account_id": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.All(validation.StringIsNotEmpty, validators.ValidateNullableIntBetween(1, math.MaxInt64)),
			},
			"target_type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func resourceAliCloudThreatDetectionAssetSelectionConfigCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateAssetSelectionConfig"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	if v, ok := d.GetOk("business_type"); ok {
		request["BusinessType"] = v
	}

	request["TargetType"] = d.Get("target_type")
	if v, ok := d.GetOk("platform"); ok {
		request["Platform"] = v
	}
	accountId, hasAccountId, err := threatDetectionAssetSelectionConfigResourceDirectoryAccountID(d)
	if err != nil {
		return errs.WrapError(err)
	}
	if hasAccountId {
		request["ResourceDirectoryAccountId"] = accountId
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Sas", "2018-12-03", action, query, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_threat_detection_asset_selection_config", action, errs.AlibabaCloudSdkGoERROR)
	}

	resourceID := fmt.Sprint(request["BusinessType"])
	if hasAccountId {
		resourceID = threatDetectionAssetSelectionConfigResourceID(resourceID, d.Get("resource_directory_account_id").(string))
	}
	d.SetId(resourceID)

	return resourceAliCloudThreatDetectionAssetSelectionConfigRead(d, meta)
}

func threatDetectionAssetSelectionConfigResourceDirectoryAccountID(d *schema.ResourceData) (int64, bool, error) {
	value, ok := d.GetOk("resource_directory_account_id")
	if !ok {
		return 0, false, nil
	}
	accountId, err := strconv.ParseInt(value.(string), 10, 64)
	if err != nil {
		return 0, false, err
	}
	return accountId, true, nil
}

func resourceAliCloudThreatDetectionAssetSelectionConfigRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	threatDetectionServiceV2 := ServiceV2{client}

	businessType, accountId, hasAccountId, err := parseThreatDetectionAssetSelectionConfigID(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	if !hasAccountId {
		if v, ok := d.GetOk("resource_directory_account_id"); ok {
			accountId = v.(string)
			hasAccountId = true
		}
	}
	objectRaw, err := threatDetectionServiceV2.DescribeThreatDetectionAssetSelectionConfig(threatDetectionAssetSelectionConfigResourceID(businessType, accountId))
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_threat_detection_asset_selection_config DescribeThreatDetectionAssetSelectionConfig Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("platform", objectRaw["Platform"])
	d.Set("target_type", objectRaw["TargetType"])
	d.Set("business_type", businessType)
	if hasAccountId {
		d.Set("resource_directory_account_id", accountId)
	}

	return nil
}

func resourceAliCloudThreatDetectionAssetSelectionConfigDelete(d *schema.ResourceData, meta interface{}) error {
	log.Printf("[WARN] Cannot destroy resource AliCloud Resource Asset Selection Config. Terraform will remove this resource from the state file, however resources may remain.")
	return nil
}

// GetAssetSelectionConfig does not return ResourceDirectoryAccountId, so a
// member-account-scoped resource carries the account as the trailing
// colon-separated segment of its resource ID and import ID:
// "<business_type>:<resource_directory_account_id>".
func resourceAliCloudThreatDetectionAssetSelectionConfigImportState(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	businessType, accountId, hasAccountId, err := parseThreatDetectionAssetSelectionConfigID(d.Id())
	if err != nil {
		return nil, err
	}
	d.SetId(threatDetectionAssetSelectionConfigResourceID(businessType, accountId))
	d.Set("business_type", businessType)
	if hasAccountId {
		if err := d.Set("resource_directory_account_id", accountId); err != nil {
			return nil, err
		}
	}
	return []*schema.ResourceData{d}, nil
}

func threatDetectionAssetSelectionConfigResourceID(businessType, accountId string) string {
	if accountId == "" {
		return businessType
	}
	return businessType + threatDetectionAssetSelectionConfigIDSeparator + accountId
}

func parseThreatDetectionAssetSelectionConfigID(id string) (businessType, accountId string, hasAccountId bool, err error) {
	invalid := func(reason string) (string, string, bool, error) {
		return "", "", false, fmt.Errorf("invalid resource ID %q for alicloud_threat_detection_asset_selection_config: %s; expected <business_type> or <business_type>%s<resource_directory_account_id>", id, reason, threatDetectionAssetSelectionConfigIDSeparator)
	}
	segments := strings.Split(id, threatDetectionAssetSelectionConfigIDSeparator)
	switch len(segments) {
	case 1:
		if segments[0] == "" {
			return invalid("missing business type")
		}
		return segments[0], "", false, nil
	case 2:
		if segments[0] == "" {
			return invalid("missing business type")
		}
		if !isThreatDetectionAssetSelectionConfigAccountID(segments[1]) {
			return invalid(fmt.Sprintf("resource_directory_account_id %q must be a canonical positive int64 decimal integer", segments[1]))
		}
		return segments[0], segments[1], true, nil
	default:
		return invalid("too many colon-separated segments")
	}
}

func isThreatDetectionAssetSelectionConfigAccountID(value string) bool {
	if value == "" {
		return false
	}
	warnings, validationErrs := validators.ValidateNullableIntBetween(1, math.MaxInt64)(value, "resource_directory_account_id")
	return len(warnings) == 0 && len(validationErrs) == 0
}
