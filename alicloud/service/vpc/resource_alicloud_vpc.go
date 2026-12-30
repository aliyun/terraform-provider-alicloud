package vpc

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceAliCloudVpcVpc() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudVpcVpcCreate,
		Read:   resourceAliCloudVpcVpcRead,
		Update: resourceAliCloudVpcVpcUpdate,
		Delete: resourceAliCloudVpcVpcDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceAliCloudVpcVpcImportStateContext,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"cidr_block": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"classic_link_enabled": {
				Type:       schema.TypeBool,
				Optional:   true,
				Deprecated: "Field 'classic_link_enabled' has been deprecated from provider version 1.286.0. The underlying ClassicLink feature has been deprecated by Alibaba Cloud and this field will be removed in a future version.",
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"dns_hostname_status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"ENABLED", "DISABLED"}, false),
			},
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"enable_ipv6": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"force_delete": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"ipv4_cidr_mask": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"ipv4_ipam_pool_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"ipv6_cidr_block": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				ForceNew:   true,
				Deprecated: "Field 'ipv6_cidr_block' has been deprecated from provider version 1.280.0. Please use the new resource 'alicloud_vpc_ipv6_cidr_block'.",
			},
			"ipv6_cidr_blocks": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ipv6_isp": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"ipv6_cidr_block": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"ipv6_isp": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'ipv6_isp' has been deprecated from provider version 1.280.0. Please use the new resource 'alicloud_vpc_ipv6_cidr_block'.",
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"route_table_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"router_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"secondary_cidr_blocks": {
				Type:       schema.TypeList,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'secondary_cidr_blocks' has been deprecated from provider version 1.185.0. Field 'secondary_cidr_blocks' has been deprecated from provider version 1.185.0 and it will be removed in the future version. Please use the new resource 'alicloud_vpc_ipv4_cidr_block'. `secondary_cidr_blocks` attributes and `alicloud_vpc_ipv4_cidr_block` resource cannot be used at the same time.",
				Elem:       &schema.Schema{Type: schema.TypeString},
				DiffSuppressFunc: func(k, old, new string, diff *schema.ResourceData) bool {
					oldEntry, newEntry := diff.GetChange("secondary_cidr_blocks")
					if oldEntry == nil || newEntry == nil {
						return false
					}
					oList := oldEntry.([]interface{})
					nList := newEntry.([]interface{})
					if len(oList) == 0 || len(nList) == 0 {
						return false
					}
					oldSet := schema.NewSet(schema.HashString, nil)
					for _, v := range oList {
						oldSet.Add(v)
					}
					nSet := schema.NewSet(schema.HashString, nil)
					for _, v := range nList {
						nSet.Add(v)
					}

					if oldSet.Equal(nSet) {
						return true
					}
					return false
				},
			},
			"secondary_cidr_mask": {
				Type:       schema.TypeInt,
				Optional:   true,
				Deprecated: "Field 'secondary_cidr_mask' has been deprecated from provider version 1.248.0. Field 'secondary_cidr_blocks' has been deprecated from provider version 1.248.0 and it will be removed in the future version. Please use the new resource 'alicloud_vpc_ipv4_cidr_block'. `secondary_cidr_mask` attributes and `alicloud_vpc_ipv4_cidr_block` resource cannot be used at the same time.",
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"system_route_table_description": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"system_route_table_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"is_default": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"system_route_table_route_propagation_enable": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"user_cidrs": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"vpc_name": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"name"},
				Computed:      true,
			},
			"name": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'name' has been deprecated since provider version 1.119.0. New field 'vpc_name' instead.",
			},
			"router_table_id": {
				Type:       schema.TypeString,
				Computed:   true,
				Deprecated: "Field 'router_table_id' has been deprecated since provider version 1.221.0. New field 'route_table_id' instead.",
			},
		},
	}
}

func resourceAliCloudVpcVpcCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	if v, ok := d.GetOkExists("is_default"); !ok || !v.(bool) {
		action := "CreateVpc"
		var request map[string]interface{}
		var response map[string]interface{}
		query := make(map[string]interface{})
		var err error
		request = make(map[string]interface{})
		request["RegionId"] = client.RegionId
		request["ClientToken"] = helper.BuildClientToken(action)

		if v, ok := d.GetOk("cidr_block"); ok {
			request["CidrBlock"] = v
		}
		if v, ok := d.GetOk("name"); ok || d.HasChange("name") {
			request["VpcName"] = v
		}

		if v, ok := d.GetOk("vpc_name"); ok {
			request["VpcName"] = v
		}
		if v, ok := d.GetOk("description"); ok {
			request["Description"] = v
		}
		if v, ok := d.GetOk("resource_group_id"); ok {
			request["ResourceGroupId"] = v
		}
		if v, ok := d.GetOk("user_cidrs"); ok {
			jsonPathResult4, err := jsonpath.Get("$", v)
			if err == nil && jsonPathResult4 != "" {
				request["UserCidr"] = convert.ConvertListToCommaSeparate(jsonPathResult4.([]interface{}))
			}
		}
		if v, ok := d.GetOk("ipv6_isp"); ok {
			request["Ipv6Isp"] = v
		}
		if v, ok := d.GetOkExists("enable_ipv6"); ok {
			request["EnableIpv6"] = v
		}
		if v, ok := d.GetOk("ipv4_ipam_pool_id"); ok {
			request["Ipv4IpamPoolId"] = v
		}
		if v, ok := d.GetOk("tags"); ok {
			tagsMap := tags.ConvertTags(v.(map[string]interface{}))
			request = tags.ExpandTagsToMap(request, tagsMap)
		}

		if v, ok := d.GetOkExists("dry_run"); ok {
			request["DryRun"] = v
		}
		if v, ok := d.GetOk("dns_hostname_status"); ok {
			request["EnableDnsHostname"] = convertVpcVpcEnableDnsHostnameRequest(v.(string))
		}
		if v, ok := d.GetOkExists("ipv4_cidr_mask"); ok {
			request["Ipv4CidrMask"] = v
		}
		if v, ok := d.GetOk("ipv6_cidr_block"); ok {
			request["Ipv6CidrBlock"] = v
		}
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
			response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"TaskConflict", "UnknownError"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_vpc", action, errs.AlibabaCloudSdkGoERROR)
		}

		d.SetId(fmt.Sprint(response["VpcId"]))

	}

	if v, ok := d.GetOkExists("is_default"); ok && v.(bool) {
		action := "CreateDefaultVpc"
		var request map[string]interface{}
		var response map[string]interface{}
		query := make(map[string]interface{})
		var err error
		request = make(map[string]interface{})
		request["RegionId"] = client.RegionId
		request["ClientToken"] = helper.BuildClientToken(action)

		if v, ok := d.GetOk("ipv6_cidr_block"); ok {
			request["Ipv6CidrBlock"] = v
		}
		if v, ok := d.GetOkExists("enable_ipv6"); ok {
			request["EnableIpv6"] = v
		}
		if v, ok := d.GetOk("resource_group_id"); ok {
			request["ResourceGroupId"] = v
		}
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
			response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"TaskConflict"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_vpc", action, errs.AlibabaCloudSdkGoERROR)
		}

		d.SetId(fmt.Sprint(response["VpcId"]))

	}

	vpcServiceV2 := VpcServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, vpcServiceV2.VpcVpcStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudVpcVpcUpdate(d, meta)
}

func resourceAliCloudVpcVpcRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	vpcServiceV2 := VpcServiceV2{client}

	objectRaw, err := vpcServiceV2.DescribeVpcVpc(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_vpc DescribeVpcVpc Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("cidr_block", objectRaw["CidrBlock"])
	d.Set("classic_link_enabled", objectRaw["ClassicLinkEnabled"])
	d.Set("create_time", objectRaw["CreationTime"])
	d.Set("description", objectRaw["Description"])
	d.Set("dns_hostname_status", objectRaw["DnsHostnameStatus"])
	d.Set("enable_ipv6", objectRaw["EnabledIpv6"])
	d.Set("ipv6_cidr_block", objectRaw["Ipv6CidrBlock"])
	d.Set("region_id", objectRaw["RegionId"])
	d.Set("is_default", objectRaw["IsDefault"])
	d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	d.Set("router_id", objectRaw["VRouterId"])
	d.Set("status", objectRaw["Status"])
	d.Set("vpc_name", objectRaw["VpcName"])

	ipv6CidrBlockRaw, _ := jsonpath.Get("$.Ipv6CidrBlocks.Ipv6CidrBlock", objectRaw)
	ipv6CidrBlocksMaps := make([]map[string]interface{}, 0)
	if ipv6CidrBlockRaw != nil {
		for _, ipv6CidrBlockChildRaw := range convert.ConvertToInterfaceArray(ipv6CidrBlockRaw) {
			ipv6CidrBlocksMap := make(map[string]interface{})
			ipv6CidrBlockChildRaw := ipv6CidrBlockChildRaw.(map[string]interface{})
			ipv6CidrBlocksMap["ipv6_cidr_block"] = ipv6CidrBlockChildRaw["Ipv6CidrBlock"]
			ipv6CidrBlocksMap["ipv6_isp"] = ipv6CidrBlockChildRaw["Ipv6Isp"]

			ipv6CidrBlocksMaps = append(ipv6CidrBlocksMaps, ipv6CidrBlocksMap)
		}
	}
	if err := d.Set("ipv6_cidr_blocks", ipv6CidrBlocksMaps); err != nil {
		return err
	}
	if v, ok := objectRaw["Ipv6Isp"]; ok && v != nil && fmt.Sprint(v) != "" {
		d.Set("ipv6_isp", v)
	} else if len(ipv6CidrBlocksMaps) > 0 {
		if v, ok := ipv6CidrBlocksMaps[0]["ipv6_isp"]; ok && v != nil && fmt.Sprint(v) != "" {
			d.Set("ipv6_isp", v)
		}
	}
	secondaryCidrBlockRaw, _ := jsonpath.Get("$.SecondaryCidrBlocks.SecondaryCidrBlock", objectRaw)
	d.Set("secondary_cidr_blocks", secondaryCidrBlockRaw)
	tagsMaps, _ := jsonpath.Get("$.Tags.Tag", objectRaw)
	d.Set("tags", tags.TagsToMap(tagsMaps))
	userCidrRaw, _ := jsonpath.Get("$.UserCidrs.UserCidr", objectRaw)
	d.Set("user_cidrs", userCidrRaw)

	objectRaw, err = vpcServiceV2.DescribeVpcDescribeRouteTableList(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	d.Set("route_table_id", objectRaw["RouteTableId"])
	d.Set("router_id", objectRaw["RouterId"])
	d.Set("system_route_table_description", objectRaw["Description"])
	d.Set("system_route_table_name", objectRaw["RouteTableName"])
	d.Set("system_route_table_route_propagation_enable", objectRaw["RoutePropagationEnable"])

	d.Set("name", d.Get("vpc_name"))
	d.Set("router_table_id", d.Get("route_table_id"))
	return nil
}

// resourceAliCloudVpcVpcImportStateContext validates that the imported VPC is
// visible to the current account before Terraform runs Read on it.
// DescribeVpcAttribute answers 200 with an empty body (no VpcId key at all)
// both when the VPC does not exist and when the caller (for example a RAM
// user without VPC read permissions) is not authorized to view it. With a
// plain passthrough import that empty response makes Read clear the ID, and
// Terraform reports a misleading "cannot import non-existent remote object".
// The import therefore requires the response to carry a non-empty VpcId and
// fails with the two possible causes otherwise. Any returned VpcId is
// accepted and adopted as the canonical ID, because the service normalizes
// the representation of the same ID (for example its case).
func resourceAliCloudVpcVpcImportStateContext(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	vpcServiceV2 := VpcServiceV2{meta.(*client.AliyunClient)}
	object, err := vpcServiceV2.DescribeVpcVpc(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return nil, errs.WrapError(err)
	}
	// Decide visibility on the returned object instead of the service error:
	// DescribeVpcVpc's empty-string guard does not fire when the key is
	// absent, because fmt.Sprint(nil) is "<nil>" rather than "".
	vpcId, _ := object["VpcId"].(string)
	if vpcId == "" {
		return nil, errs.WrapError(errs.Error("The VPC %s was not returned by DescribeVpcAttribute. It either does not exist, or the current account is not authorized to view it. Please check that the VPC exists in the region and that the RAM user has VPC read permissions (such as vpc:DescribeVpcAttribute), then retry the import.", d.Id()))
	}
	d.SetId(vpcId)
	return schema.ImportStatePassthroughContext(ctx, d, meta)
}

func resourceAliCloudVpcVpcUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	if d.HasChange("classic_link_enabled") {
		var err error
		vpcServiceV2 := VpcServiceV2{client}
		object, err := vpcServiceV2.DescribeVpcVpc(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		target := d.Get("classic_link_enabled").(bool)
		if _, ok := object["ClassicLinkEnabled"]; ok && object["ClassicLinkEnabled"].(bool) != target {
			if target == true {
				action := "EnableVpcClassicLink"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["VpcId"] = d.Id()
				request["RegionId"] = client.RegionId
				request["ClientToken"] = helper.BuildClientToken(action)
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"IncorrectVpcStatus"}) || helper.NeedRetry(err) {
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
			if target == false {
				action := "DisableVpcClassicLink"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["VpcId"] = d.Id()
				request["RegionId"] = client.RegionId
				request["ClientToken"] = helper.BuildClientToken(action)
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"InternalError", "IncorrectVpcStatus"}) || helper.NeedRetry(err) {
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
		}
	}

	var err error
	action := "ModifyVpcAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["VpcId"] = d.Id()
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("description") {
		update = true
		request["Description"] = d.Get("description")
	}

	if !d.IsNewResource() && d.HasChange("name") {
		update = true
		request["VpcName"] = d.Get("name")
	}

	if !d.IsNewResource() && d.HasChange("vpc_name") {
		update = true
		request["VpcName"] = d.Get("vpc_name")
	}

	if !d.IsNewResource() && d.HasChange("cidr_block") {
		update = true
		request["CidrBlock"] = d.Get("cidr_block")
	}

	if !d.IsNewResource() && d.HasChange("enable_ipv6") {
		update = true
		request["EnableIPv6"] = d.Get("enable_ipv6")
	}

	if !d.IsNewResource() && d.HasChange("ipv6_isp") {
		update = true
		request["Ipv6Isp"] = d.Get("ipv6_isp")
	}
	if !d.IsNewResource() && d.HasChange("dns_hostname_status") {
		update = true
		request["EnableDnsHostname"] = convertVpcVpcEnableDnsHostnameRequest(d.Get("dns_hostname_status").(string))
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationFailed.LastTokenProcessing", "LastTokenProcessing", "OperationFailed.QueryCenIpv6Status", "IncorrectStatus", "OperationConflict", "SystemBusy", "ServiceUnavailable", "IncorrectVpcStatus"}) || helper.NeedRetry(err) {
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
		vpcServiceV2 := VpcServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, vpcServiceV2.VpcVpcStateRefreshFunc(d.Id(), "Status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		if d.HasChange("dns_hostname_status") {
			stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("dns_hostname_status"))}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, vpcServiceV2.VpcVpcStateRefreshFunc(d.Id(), "DnsHostnameStatus", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}
	update = false
	action = "MoveResourceGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ResourceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if _, ok := d.GetOk("resource_group_id"); ok && !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
	}
	request["NewResourceGroupId"] = d.Get("resource_group_id")
	request["ResourceType"] = "VPC"
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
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
	update = false
	action = "ModifyRouteTableAttributes"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["RegionId"] = client.RegionId

	vpcServiceV2 := VpcServiceV2{client}
	objectRaw, err := vpcServiceV2.DescribeVpcDescribeRouteTableList(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	if objectRaw["RouteTableId"] != nil {
		request["RouteTableId"] = objectRaw["RouteTableId"]
	}

	if d.HasChange("system_route_table_description") {
		update = true
		request["Description"] = d.Get("system_route_table_description")
	}

	if d.HasChange("router_table_id") {
		update = true
		request["RouteTableId"] = d.Get("router_table_id")
	}

	if d.HasChange("route_table_id") {
		update = true
		request["RouteTableId"] = d.Get("route_table_id")
	}

	if d.HasChange("system_route_table_name") {
		update = true
		request["RouteTableName"] = d.Get("system_route_table_name")
	}

	if _, ok := d.GetOkExists("system_route_table_route_propagation_enable"); (d.IsNewResource() && ok) || (!d.IsNewResource() && d.HasChange("system_route_table_route_propagation_enable")) {
		// ModifyRouteTableAttributes does not accept idempotent requests, so only
		// send RoutePropagationEnable when the target value differs from the live
		// value returned by DescribeRouteTableList, in both enable and disable directions.
		target := d.Get("system_route_table_route_propagation_enable").(bool)
		if current, isBool := objectRaw["RoutePropagationEnable"].(bool); !isBool || current != target {
			update = true
			request["RoutePropagationEnable"] = target
		}
	}

	if update {
		// The system route table is not visible (permission or eventual
		// consistency) while a change still requires ModifyRouteTableAttributes:
		// without RouteTableId the API would fail with an error unrelated to
		// the real cause, so fail here with a diagnosable message instead.
		// A missing key yields a nil interface, which fmt.Sprint renders as
		// "<nil>" rather than "", so all three empty forms are checked here.
		if v, ok := request["RouteTableId"]; !ok || v == nil || fmt.Sprint(v) == "" {
			return errs.WrapError(errs.Error("The system route table of the VPC %s is not returned by DescribeRouteTableList, so ModifyRouteTableAttributes cannot be called without RouteTableId. It either does not exist yet, or the current account is not authorized to list the route tables of this VPC (such as vpc:DescribeRouteTableList). Please check and retry.", d.Id()))
		}
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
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

	if d.HasChange("secondary_cidr_blocks") {
		oldEntry, newEntry := d.GetChange("secondary_cidr_blocks")
		oldList := oldEntry.([]interface{})
		newList := newEntry.([]interface{})

		oldSet := schema.NewSet(schema.HashString, nil)
		for _, v := range oldList {
			oldSet.Add(v)
		}
		nSet := schema.NewSet(schema.HashString, nil)
		for _, v := range newList {
			nSet.Add(v)
		}
		intersectionSet := oldSet.Intersection(nSet)

		var removed []interface{}
		var added []interface{}
		for _, v := range oldList {
			if !intersectionSet.Contains(v) {
				removed = append(removed, v)
			}
		}

		for _, v := range newList {
			if !intersectionSet.Contains(v) {
				added = append(added, v)
			}
		}

		if len(removed) > 0 {
			secondaryCidrBlocks := removed

			for _, item := range secondaryCidrBlocks {
				action := "UnassociateVpcCidrBlock"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["VpcId"] = d.Id()
				request["RegionId"] = client.RegionId
				if v, ok := item.(string); ok {
					request["SecondaryCidrBlock"] = convert.ConvertListToCommaSeparate(convert.ExpandSingletonToList(v))
				}
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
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
				vpcServiceV2 := VpcServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"Created", "Available"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, vpcServiceV2.VpcVpcStateRefreshFunc(d.Id(), "Status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
		}

		if len(added) > 0 {
			secondaryCidrBlocks := added

			for _, item := range secondaryCidrBlocks {
				action := "AssociateVpcCidrBlock"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["VpcId"] = d.Id()
				request["RegionId"] = client.RegionId
				if v, ok := item.(string); ok {
					jsonPathResult, err := jsonpath.Get("$", v)
					if err != nil {
						return errs.WrapError(err)
					}
					request["SecondaryCidrBlock"] = jsonPathResult
				}
				request["IpVersion"] = "IPV4"
				if v, ok := item.(string); ok {
					_request := make(map[string]interface{})
					_request["IpamPoolId"] = v
				}
				if v, ok := d.GetOkExists("secondary_cidr_mask"); ok {
					request["SecondaryCidrMask"] = v
				}
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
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
				vpcServiceV2 := VpcServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"Created", "Available"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, vpcServiceV2.VpcVpcStateRefreshFunc(d.Id(), "Status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
		}
	}
	if d.HasChange("tags") {
		vpcServiceV2 := VpcServiceV2{client}
		if err := vpcServiceV2.SetResourceTags(d, "VPC"); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Partial(false)
	return resourceAliCloudVpcVpcRead(d, meta)
}

func resourceAliCloudVpcVpcDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteVpc"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["VpcId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	if v, ok := d.GetOkExists("force_delete"); ok {
		request["ForceDelete"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
		request["ClientToken"] = helper.BuildClientToken(action)

		if err != nil {
			// A deleted router interface can remain attached to its VPC briefly.
			// Match the new retry code exactly, without the legacy helper's
			// prefix/message matching broadening it to unrelated dependencies.
			interfaceDependency := false
			if sdkError, ok := err.(*tea.SDKError); ok {
				interfaceDependency = tea.StringValue(sdkError.Code) == "DependencyViolation.RouterInterface"
			}
			if interfaceDependency || errs.IsExpectedErrors(err, []string{"DependencyViolation.VSwitch", "DependencyViolation.SecurityGroup", "IncorrectVpcStatus"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidResource.NotFound"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	vpcServiceV2 := VpcServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, vpcServiceV2.VpcVpcStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}

func convertVpcVpcEnableDnsHostnameRequest(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "ENABLED":
		return "true"
	case "DISABLED":
		return "false"
	}
	return source
}
