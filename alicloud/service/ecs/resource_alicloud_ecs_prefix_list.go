package ecs

import (
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceEcsPrefixList() *schema.Resource {
	return &schema.Resource{
		Create: resourceEcsPrefixListCreate,
		Read:   resourceEcsPrefixListRead,
		Update: resourceEcsPrefixListUpdate,
		Delete: resourceEcsPrefixListDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"address_family": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"IPv4", "IPv6"}, false),
			},
			"max_entries": {
				Type:         schema.TypeInt,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(1, 200),
			},
			"entry": {
				Type:     schema.TypeSet,
				Required: true,
				MaxItems: 200,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"cidr": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"description": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"prefix_list_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
		},
	}
}

func resourceEcsPrefixListCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreatePrefixList"
	request := make(map[string]interface{})
	var err error

	request["AddressFamily"] = d.Get("address_family")
	request["MaxEntries"] = d.Get("max_entries")
	request["PrefixListName"] = d.Get("prefix_list_name")
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken("CreatePrefixList")

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v, ok := d.GetOk("entry"); ok {
		for entryPtr, entry := range v.(*schema.Set).List() {
			entryArg := entry.(map[string]interface{})
			request["Entry."+fmt.Sprint(entryPtr+1)+".Cidr"] = entryArg["cidr"]
			request["Entry."+fmt.Sprint(entryPtr+1)+".Description"] = entryArg["description"]
		}
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_prefix_list", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["PrefixListId"]))

	return resourceEcsPrefixListRead(d, meta)
}
func resourceEcsPrefixListRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	deadline := time.Now().Add(d.Timeout(schema.TimeoutRead))
	object, err := ecsService.DescribeEcsPrefixList(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_prefix_list ecsService.DescribeEcsPrefixList Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("address_family", object["AddressFamily"])
	d.Set("description", object["Description"])
	if entryMap, ok := object["Entries"].(map[string]interface{}); ok && entryMap != nil {
		if entryList, ok := entryMap["Entry"]; ok && entryList != nil {
			entryMaps := make([]map[string]interface{}, 0)
			for _, entryListItem := range entryList.([]interface{}) {
				if entryListItemMap, ok := entryListItem.(map[string]interface{}); ok {
					res := make(map[string]interface{}, 0)
					res["cidr"] = entryListItemMap["Cidr"]
					res["description"] = entryListItemMap["Description"]
					entryMaps = append(entryMaps, res)
				}
			}
			d.Set("entry", entryMaps)
		}
	}

	if v, ok := object["MaxEntries"]; ok && fmt.Sprint(v) != "0" {
		max_entriesVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("max_entries", max_entriesVal)
	}
	d.Set("prefix_list_name", object["PrefixListName"])
	// ResourceGroupId is only returned by DescribePrefixLists. Once known (configured or
	// read back), skip the list call because the immutable value cannot change in place.
	if _, ok := d.GetOk("resource_group_id"); !ok {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return errs.WrapErrorf(errs.Error("read timeout exhausted before DescribePrefixLists"), errs.DefaultErrorMsg, d.Id(), "DescribePrefixLists", errs.ProviderERROR)
		}
		resourceGroupId, err := ecsService.DescribeEcsPrefixListResourceGroupId(d.Id(), remaining)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				// DescribePrefixListAttributes already confirmed the prefix list exists; an
				// eventual-consistency miss in the list API must not clear the resource state.
				return nil
			}
			return errs.WrapError(err)
		}
		if resourceGroupId != "" {
			d.Set("resource_group_id", resourceGroupId)
		}
	}
	return nil
}
func resourceEcsPrefixListUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var err error
	var response map[string]interface{}
	update := false

	request := map[string]interface{}{
		"PrefixListId": d.Id(),
	}
	request["RegionId"] = client.RegionId

	if d.HasChange("prefix_list_name") {
		update = true
		request["PrefixListName"] = d.Get("prefix_list_name")
	}

	if d.HasChange("description") {
		update = true
		if v, ok := d.GetOk("description"); ok {
			request["Description"] = v
		}
	}

	if d.HasChange("entry") {
		update = true
		oraw, nraw := d.GetChange("entry")
		remove := oraw.(*schema.Set).Difference(nraw.(*schema.Set)).List()
		if len(remove) != 0 {
			for entryPtr, entry := range remove {
				entryArg := entry.(map[string]interface{})
				request["RemoveEntry."+fmt.Sprint(entryPtr+1)+".Cidr"] = entryArg["cidr"]
			}
		}
		added := nraw.(*schema.Set).Difference(oraw.(*schema.Set)).List()
		if len(added) != 0 {
			for entryPtr, entry := range added {
				entryArg := entry.(map[string]interface{})
				request["AddEntry."+fmt.Sprint(entryPtr+1)+".Cidr"] = entryArg["cidr"]
				request["AddEntry."+fmt.Sprint(entryPtr+1)+".Description"] = entryArg["description"]
			}
		}
	}
	if update {
		action := "ModifyPrefixList"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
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
	return resourceEcsPrefixListRead(d, meta)
}
func resourceEcsPrefixListDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	action := "DeletePrefixList"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"PrefixListId": d.Id(),
	}

	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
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
	return nil
}
