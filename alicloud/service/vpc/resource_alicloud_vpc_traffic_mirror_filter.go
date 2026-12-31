// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package vpc

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceAliCloudVpcTrafficMirrorFilter() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudVpcTrafficMirrorFilterCreate,
		Read:   resourceAliCloudVpcTrafficMirrorFilterRead,
		Update: resourceAliCloudVpcTrafficMirrorFilterUpdate,
		Delete: resourceAliCloudVpcTrafficMirrorFilterDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"traffic_mirror_filter_name": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringLenBetween(1, 128),
			},
			"traffic_mirror_filter_description": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringLenBetween(1, 256),
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"tags": tags.TagsSchemaWithElements(),
			"ingress_rules": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"action": {
							Type:         schema.TypeString,
							Required:     true,
							ForceNew:     true,
							ValidateFunc: validators.StringInSlice([]string{"accept", "drop"}, false),
						},
						"protocol": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"ip_version": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"IPv4", "IPv6"}, false),
						},
						"source_cidr_block": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"destination_cidr_block": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"source_port_range": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
						"destination_port_range": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
						"priority": {
							Type:     schema.TypeInt,
							Optional: true,
							ForceNew: true,
						},
						"traffic_mirror_filter_rule_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"egress_rules": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"action": {
							Type:         schema.TypeString,
							Required:     true,
							ForceNew:     true,
							ValidateFunc: validators.StringInSlice([]string{"accept", "drop"}, false),
						},
						"protocol": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"ip_version": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"IPv4", "IPv6"}, false),
						},
						"source_cidr_block": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"destination_cidr_block": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"source_port_range": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
						"destination_port_range": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
						"priority": {
							Type:     schema.TypeInt,
							Optional: true,
							ForceNew: true,
						},
						"traffic_mirror_filter_rule_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceAliCloudVpcTrafficMirrorFilterCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	vpcServiceV2 := VpcServiceV2{client}
	var response map[string]interface{}
	action := "CreateTrafficMirrorFilter"
	request := make(map[string]interface{})
	var err error

	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOk("traffic_mirror_filter_name"); ok {
		request["TrafficMirrorFilterName"] = v
	}

	if v, ok := d.GetOk("traffic_mirror_filter_description"); ok {
		request["TrafficMirrorFilterDescription"] = v
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	if v, ok := d.GetOk("ingress_rules"); ok {
		ingressRulesMaps := make([]map[string]interface{}, 0)
		for _, ingressRulesList := range convert.ConvertToInterfaceArray(v) {
			ingressRulesMap := map[string]interface{}{}
			if ingressRulesArg, ok := ingressRulesList.(map[string]interface{}); ok {
				ingressRulesMap["Action"] = ingressRulesArg["action"]
				ingressRulesMap["Protocol"] = ingressRulesArg["protocol"]

				if ipVersion, ok := ingressRulesArg["ip_version"]; ok && fmt.Sprint(ipVersion) != "" {
					ingressRulesMap["IpVersion"] = ipVersion
				}

				if sourceCidrBlock, ok := ingressRulesArg["source_cidr_block"]; ok {
					ingressRulesMap["SourceCidrBlock"] = sourceCidrBlock
				}

				if destinationCidrBlock, ok := ingressRulesArg["destination_cidr_block"]; ok {
					ingressRulesMap["DestinationCidrBlock"] = destinationCidrBlock
				}

				if sourcePortRange, ok := ingressRulesArg["source_port_range"]; ok && fmt.Sprint(sourcePortRange) != "" {
					ingressRulesMap["SourcePortRange"] = sourcePortRange
				}

				if destinationPortRange, ok := ingressRulesArg["destination_port_range"]; ok && fmt.Sprint(destinationPortRange) != "" {
					ingressRulesMap["DestinationPortRange"] = destinationPortRange
				}

				if priority, ok := ingressRulesArg["priority"]; ok {
					ingressRulesMap["Priority"] = priority
				}
			}

			ingressRulesMaps = append(ingressRulesMaps, ingressRulesMap)
		}

		request["IngressRules"] = ingressRulesMaps
	}

	if v, ok := d.GetOk("egress_rules"); ok {
		egressRulesMaps := make([]map[string]interface{}, 0)
		for _, egressRulesList := range convert.ConvertToInterfaceArray(v) {
			egressRulesMap := map[string]interface{}{}
			if egressRulesArg, ok := egressRulesList.(map[string]interface{}); ok {
				egressRulesMap["Action"] = egressRulesArg["action"]
				egressRulesMap["Protocol"] = egressRulesArg["protocol"]

				if ipVersion, ok := egressRulesArg["ip_version"]; ok && fmt.Sprint(ipVersion) != "" {
					egressRulesMap["IpVersion"] = ipVersion
				}

				if sourceCidrBlock, ok := egressRulesArg["source_cidr_block"]; ok {
					egressRulesMap["SourceCidrBlock"] = sourceCidrBlock
				}

				if destinationCidrBlock, ok := egressRulesArg["destination_cidr_block"]; ok {
					egressRulesMap["DestinationCidrBlock"] = destinationCidrBlock
				}

				if sourcePortRange, ok := egressRulesArg["source_port_range"]; ok && fmt.Sprint(sourcePortRange) != "" {
					egressRulesMap["SourcePortRange"] = sourcePortRange
				}

				if destinationPortRange, ok := egressRulesArg["destination_port_range"]; ok && fmt.Sprint(destinationPortRange) != "" {
					egressRulesMap["DestinationPortRange"] = destinationPortRange
				}

				if priority, ok := egressRulesArg["priority"]; ok {
					egressRulesMap["Priority"] = priority
				}
			}

			egressRulesMaps = append(egressRulesMaps, egressRulesMap)
		}

		request["EgressRules"] = egressRulesMaps
	}

	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}

	response, err = helper.RetryWithPolicy(context.Background(),
		d.Timeout(schema.TimeoutCreate),
		helper.DefaultWritePolicy().WithExtraCodes(
			"OperationConflict",
			"IncorrectStatus",
			"ServiceUnavailable",
			"SystemBusy",
		),
		func() (map[string]interface{}, error) {
			return client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
		})

	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_vpc_traffic_mirror_filter", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["TrafficMirrorFilterId"]))

	stateConf := helper.BuildStateConf([]string{}, []string{"Created"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, vpcServiceV2.VpcTrafficMirrorFilterStateRefreshFunc(d.Id(), "TrafficMirrorFilterStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudVpcTrafficMirrorFilterRead(d, meta)
}

func resourceAliCloudVpcTrafficMirrorFilterRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	vpcServiceV2 := VpcServiceV2{client}

	objectRaw, err := vpcServiceV2.DescribeVpcTrafficMirrorFilter(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_vpc_traffic_mirror_filter DescribeVpcTrafficMirrorFilter Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("traffic_mirror_filter_name", objectRaw["TrafficMirrorFilterName"])
	d.Set("traffic_mirror_filter_description", objectRaw["TrafficMirrorFilterDescription"])
	d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	d.Set("tags", tags.TagsToMap(objectRaw["Tags"]))

	if ingressRules, ok := objectRaw["IngressRules"]; ok {
		ingressRulesMaps := make([]map[string]interface{}, 0)
		for _, ingressRulesList := range convert.ConvertToInterfaceArray(ingressRules) {
			ingressRulesMap := map[string]interface{}{}
			if ingressRulesArg, ok := ingressRulesList.(map[string]interface{}); ok {
				ingressRulesMap["action"] = ingressRulesArg["Action"]
				ingressRulesMap["protocol"] = ingressRulesArg["Protocol"]

				if ipVersion, ok := ingressRulesArg["IpVersion"]; ok {
					ingressRulesMap["ip_version"] = ipVersion
				}

				if sourceCidrBlock, ok := ingressRulesArg["SourceCidrBlock"]; ok {
					ingressRulesMap["source_cidr_block"] = sourceCidrBlock
				}

				if destinationCidrBlock, ok := ingressRulesArg["DestinationCidrBlock"]; ok {
					ingressRulesMap["destination_cidr_block"] = destinationCidrBlock
				}

				if sourcePortRange, ok := ingressRulesArg["SourcePortRange"]; ok {
					ingressRulesMap["source_port_range"] = sourcePortRange
				}

				if destinationPortRange, ok := ingressRulesArg["DestinationPortRange"]; ok {
					ingressRulesMap["destination_port_range"] = destinationPortRange
				}

				if priority, ok := ingressRulesArg["Priority"]; ok {
					ingressRulesMap["priority"] = priority
				}

				if trafficMirrorFilterRuleStatus, ok := ingressRulesArg["TrafficMirrorFilterRuleStatus"]; ok {
					ingressRulesMap["traffic_mirror_filter_rule_status"] = trafficMirrorFilterRuleStatus
				}
			}

			ingressRulesMaps = append(ingressRulesMaps, ingressRulesMap)
		}

		d.Set("ingress_rules", ingressRulesMaps)
	}

	if egressRules, ok := objectRaw["EgressRules"]; ok {
		egressRulesMaps := make([]map[string]interface{}, 0)
		for _, egressRulesList := range convert.ConvertToInterfaceArray(egressRules) {
			egressRulesMap := map[string]interface{}{}
			if egressRulesArg, ok := egressRulesList.(map[string]interface{}); ok {
				egressRulesMap["action"] = egressRulesArg["Action"]
				egressRulesMap["protocol"] = egressRulesArg["Protocol"]

				if ipVersion, ok := egressRulesArg["IpVersion"]; ok {
					egressRulesMap["ip_version"] = ipVersion
				}

				if sourceCidrBlock, ok := egressRulesArg["SourceCidrBlock"]; ok {
					egressRulesMap["source_cidr_block"] = sourceCidrBlock
				}

				if destinationCidrBlock, ok := egressRulesArg["DestinationCidrBlock"]; ok {
					egressRulesMap["destination_cidr_block"] = destinationCidrBlock
				}

				if sourcePortRange, ok := egressRulesArg["SourcePortRange"]; ok {
					egressRulesMap["source_port_range"] = sourcePortRange
				}

				if destinationPortRange, ok := egressRulesArg["DestinationPortRange"]; ok {
					egressRulesMap["destination_port_range"] = destinationPortRange
				}

				if priority, ok := egressRulesArg["Priority"]; ok {
					egressRulesMap["priority"] = priority
				}

				if trafficMirrorFilterRuleStatus, ok := egressRulesArg["TrafficMirrorFilterRuleStatus"]; ok {
					egressRulesMap["traffic_mirror_filter_rule_status"] = trafficMirrorFilterRuleStatus
				}
			}

			egressRulesMaps = append(egressRulesMaps, egressRulesMap)
		}

		d.Set("egress_rules", egressRulesMaps)
	}

	d.Set("status", objectRaw["TrafficMirrorFilterStatus"])

	return nil
}

func resourceAliCloudVpcTrafficMirrorFilterUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	var err error

	d.Partial(true)

	update := false
	request := map[string]interface{}{
		"RegionId":              client.RegionId,
		"ClientToken":           helper.BuildClientToken("UpdateTrafficMirrorFilterAttribute"),
		"TrafficMirrorFilterId": d.Id(),
	}

	if d.HasChange("traffic_mirror_filter_name") {
		update = true

		if v, ok := d.GetOk("traffic_mirror_filter_name"); ok {
			request["TrafficMirrorFilterName"] = v
		}
	}

	if d.HasChange("traffic_mirror_filter_description") {
		update = true

		if v, ok := d.GetOk("traffic_mirror_filter_description"); ok {
			request["TrafficMirrorFilterDescription"] = v
		}
	}

	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}

	if update {
		action := "UpdateTrafficMirrorFilterAttribute"

		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
		})

		logs.AddDebug(action, response, request)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	update = false
	moveResourceGroupReq := map[string]interface{}{
		"RegionId":     client.RegionId,
		"ResourceId":   d.Id(),
		"ResourceType": "TRAFFICMIRRORFILTER",
	}

	if d.HasChange("resource_group_id") {
		update = true
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		moveResourceGroupReq["NewResourceGroupId"] = v
	}

	if update {
		action := "MoveResourceGroup"

		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("Vpc", "2016-04-28", action, nil, moveResourceGroupReq, false)
		})

		logs.AddDebug(action, response, moveResourceGroupReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("tags") {
		vpcServiceV2 := VpcServiceV2{client}

		if err := vpcServiceV2.SetResourceTags(d, "TRAFFICMIRRORFILTER"); err != nil {
			return errs.WrapError(err)
		}
	}

	d.Partial(false)

	return resourceAliCloudVpcTrafficMirrorFilterRead(d, meta)
}

func resourceAliCloudVpcTrafficMirrorFilterDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	vpcServiceV2 := VpcServiceV2{client}
	action := "DeleteTrafficMirrorFilter"
	var response map[string]interface{}
	var err error

	request := map[string]interface{}{
		"RegionId":              client.RegionId,
		"ClientToken":           helper.BuildClientToken("DeleteTrafficMirrorFilter"),
		"TrafficMirrorFilterId": d.Id(),
	}

	response, err = helper.RetryWithPolicy(context.Background(),
		d.Timeout(schema.TimeoutDelete),
		helper.DefaultWritePolicy().WithExtraCodes(
			"OperationConflict",
			"IncorrectStatus",
			"ServiceUnavailable",
			"SystemBusy",
			"IncorrectStatus.TrafficMirrorFilter",
			"IncorrectStatus.TrafficMirrorRule",
		),
		func() (map[string]interface{}, error) {
			return client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
		})

	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.TrafficMirrorFilter"}) || errs.NotFoundError(err) {
			return nil
		}

		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, vpcServiceV2.VpcTrafficMirrorFilterStateRefreshFunc(d.Id(), "TrafficMirrorFilterStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
