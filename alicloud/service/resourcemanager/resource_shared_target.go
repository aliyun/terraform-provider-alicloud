// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package resourcemanager

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceSharedTarget() *schema.Resource {
	return &schema.Resource{
		Create: ResourceSharedTargetCreate,
		Read:   ResourceSharedTargetRead,
		Update: ResourceSharedTargetUpdate,
		Delete: ResourceSharedTargetDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"resource_share_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"target_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"wait_for_association": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Whether to wait for the association to become Associated. The association of an account outside the resource directory stays Associating until the receiver accepts the resource share invitation, so waiting would time out: set it to false to return once the invitation is generated, and let the receiver accept the share through the console or the AcceptResourceShareInvitation API (see also alicloud_resource_manager_resource_share_accepter, available since v2.5.0). The flag only gates the create-time wait: an association that already reads Failed still fails the create, so skipping the wait never skips the failure; toggling it on an existing target is an in-place update that neither disassociates the target nor re-issues the association.",
			},
		},
	}
}

func ResourceSharedTargetCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)

	action := "AssociateResourceShare"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["ResourceShareId"] = d.Get("resource_share_id")
	request["Targets"] = []string{d.Get("target_id").(string)}
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("ResourceSharing", "2020-01-10", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_resource_manager_shared_target", action, errs.AlibabaCloudSdkGoERROR)
	}

	ResourceShareAssociationsResourceShareIdVar, _ := jsonpath.Get("$.ResourceShareAssociations[0].ResourceShareId", response)
	ResourceShareAssociationsEntityIdVar, _ := jsonpath.Get("$.ResourceShareAssociations[0].EntityId", response)
	d.SetId(fmt.Sprintf("%v:%v", ResourceShareAssociationsResourceShareIdVar, ResourceShareAssociationsEntityIdVar))

	// The association of a target outside the resource directory stays
	// Associating until the receiver accepts the resource share invitation, so
	// waiting for Associated would always time out. When the wait is disabled,
	// the invitation generation is the end of the create and the receiver side
	// acceptance completes the association.
	waitForAssociation := d.Get("wait_for_association").(bool)
	if waitForAssociation {
		resourceManagerServiceV2 := ResourceManagerServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Associated"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, resourceManagerServiceV2.ResourceManagerSharedTargetStateRefreshFunc(d.Id(), "AssociationStatus", []string{"Failed"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if err := ResourceSharedTargetRead(d, meta); err != nil {
		return err
	}

	// Skipping the wait must not skip the failure terminal state: the read
	// only records AssociationStatus, so without this check an association
	// that already reads Failed would make the create succeed silently. The
	// wait path surfaces the same status through the StateRefreshFunc fail
	// states; Associating stays the expected healthy in-flight status here.
	if !waitForAssociation && d.Get("status").(string) == "Failed" {
		return errs.WrapErrorf(errs.Error(errs.FailedToReachTargetStatus, "Failed"), errs.IdMsg, d.Id())
	}

	return nil
}

func ResourceSharedTargetRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	resourceManagerServiceV2 := ResourceManagerServiceV2{client}

	objectRaw, err := resourceManagerServiceV2.DescribeResourceManagerSharedTarget(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_resource_manager_shared_target DescribeResourceManagerSharedTarget Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("status", objectRaw["AssociationStatus"])
	d.Set("resource_share_id", objectRaw["ResourceShareId"])
	d.Set("target_id", objectRaw["EntityId"])

	// The flag only gates the create-time wait and defaults to true, so an
	// imported resource whose state does not carry it would otherwise plan a
	// change against the default; seed the default to keep the import plan
	// clean. The flag is not ForceNew, so a config that flips it afterwards
	// is a plain in-place update instead of a replacement.
	if _, exists := d.GetOkExists("wait_for_association"); !exists {
		d.Set("wait_for_association", true)
	}

	return nil
}

// ResourceSharedTargetUpdate only reacts to the wait_for_association toggle:
// the flag gates the create-time wait and has no server-side counterpart, so
// flipping it must never disassociate the target nor re-issue the association.
// The association id, the cloud association and the receiver permissions stay
// untouched, and the read keeps the state converged.
func ResourceSharedTargetUpdate(d *schema.ResourceData, meta interface{}) error {
	return ResourceSharedTargetRead(d, meta)
}

func ResourceSharedTargetDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	action := "DisassociateResourceShare"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["ResourceShareId"] = parts[0]
	request["Targets"] = []string{parts[1]}
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("ResourceSharing", "2020-01-10", action, query, request, true)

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
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	resourceManagerServiceV2 := ResourceManagerServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Disassociated"}, d.Timeout(schema.TimeoutDelete), 5*time.Second, resourceManagerServiceV2.ResourceManagerSharedTargetStateRefreshFunc(d.Id(), "AssociationStatus", []string{"Failed"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
