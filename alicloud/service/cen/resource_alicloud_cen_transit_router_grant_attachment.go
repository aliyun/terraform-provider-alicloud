package cen

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudCenTransitRouterGrantAttachment() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudCenTransitRouterGrantAttachmentCreate,
		Read:   resourceAliCloudCenTransitRouterGrantAttachmentRead,
		Update: resourceAliCloudCenTransitRouterGrantAttachmentUpdate,
		Delete: resourceAliCloudCenTransitRouterGrantAttachmentDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"cen_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"cen_owner_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"child_instance_owner_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"instance_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"instance_type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"order_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"PayByResourceOwner", "PayByCenOwner"}, false),
			},
		},
	}
}

func resourceAliCloudCenTransitRouterGrantAttachmentCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "GrantInstanceToTransitRouter"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	if v, ok := d.GetOk("instance_id"); ok {
		request["InstanceId"] = v
	}
	if v, ok := d.GetOk("cen_id"); ok {
		request["CenId"] = v
	}
	if v, ok := d.GetOk("instance_type"); ok {
		request["InstanceType"] = v
	}
	if v, ok := d.GetOk("cen_owner_id"); ok {
		request["CenOwnerId"] = v
	}
	request["RegionId"] = client.RegionId

	if v, ok := d.GetOk("order_type"); ok {
		request["OrderType"] = v
	}
	wait := helper.IncrementalWait(5*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Cbn", "2017-09-12", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"OperationFailed.TaskConflict"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cen_transit_router_grant_attachment", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprintf("%v:%v:%v:%v", request["InstanceType"], request["InstanceId"], request["CenOwnerId"], request["CenId"]))

	return resourceAliCloudCenTransitRouterGrantAttachmentUpdate(d, meta)
}

func resourceAliCloudCenTransitRouterGrantAttachmentRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cenServiceV2 := NewCenServiceV2(client)

	objectRaw, err := cenServiceV2.DescribeCenTransitRouterGrantAttachment(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cen_transit_router_grant_attachment DescribeCenTransitRouterGrantAttachment Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("order_type", objectRaw["OrderType"])
	d.Set("cen_id", objectRaw["CenId"])
	d.Set("cen_owner_id", objectRaw["CenOwnerId"])

	parts := strings.Split(d.Id(), ":")
	d.Set("instance_type", parts[0])
	d.Set("instance_id", parts[1])

	if childInstanceOwnerId, err := cenTransitRouterGrantAttachmentChildInstanceOwnerId(client); err != nil {
		log.Printf("[WARN] Resource alicloud_cen_transit_router_grant_attachment: unable to resolve the network instance owner account, keeping the current state value: %s", err)
	} else {
		d.Set("child_instance_owner_id", childInstanceOwnerId)
	}

	return nil
}

func cenTransitRouterGrantAttachmentChildInstanceOwnerId(apiClient *client.AliyunClient) (string, error) {
	identity, err := apiClient.GetCallerIdentity()
	if err != nil {
		return "", err
	}
	if identity == nil || identity.AccountId == "" {
		return "", fmt.Errorf("caller identity doesn't contain any AccountId")
	}
	return identity.AccountId, nil
}

func resourceAliCloudCenTransitRouterGrantAttachmentUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var err error
	parts := strings.Split(d.Id(), ":")
	action := "ModifyGrantInstanceToTransitRouter"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["CenId"] = parts[3]
	request["InstanceId"] = parts[1]

	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() && d.HasChange("order_type") {
		update = true
	}
	request["OrderType"] = d.Get("order_type")
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Cbn", "2017-09-12", action, query, request, true)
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceAliCloudCenTransitRouterGrantAttachmentRead(d, meta)
}

func resourceAliCloudCenTransitRouterGrantAttachmentDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	action := "RevokeInstanceFromTransitRouter"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["InstanceId"] = parts[1]
	request["CenId"] = parts[3]
	request["InstanceType"] = parts[0]
	request["CenOwnerId"] = parts[2]
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Cbn", "2017-09-12", action, query, request, true)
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

	return nil
}
