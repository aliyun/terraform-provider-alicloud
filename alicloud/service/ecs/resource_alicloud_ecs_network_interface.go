package ecs

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudEcsNetworkInterface() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudEcsNetworkInterfaceCreate,
		Read:   resourceAliCloudEcsNetworkInterfaceRead,
		Update: resourceAliCloudEcsNetworkInterfaceUpdate,
		Delete: resourceAliCloudEcsNetworkInterfaceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(2 * time.Minute),
			Update: schema.DefaultTimeout(1 * time.Minute),
			Delete: schema.DefaultTimeout(1 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"mac": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"network_interface_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"name"},
			},
			"name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				Deprecated:    "Field 'name' has been deprecated from provider version 1.123.1. New field 'network_interface_name' instead",
				ConflictsWith: []string{"network_interface_name"},
			},
			"primary_ip_address": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ForceNew:      true,
				ConflictsWith: []string{"private_ip"},
			},
			"private_ip": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ForceNew:      true,
				Deprecated:    "Field 'private_ip' has been deprecated from provider version 1.123.1. New field 'primary_ip_address' instead",
				ConflictsWith: []string{"primary_ip_address"},
			},
			"private_ip_addresses": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				ConflictsWith: []string{"private_ips", "secondary_private_ip_address_count", "private_ips_count", "ipv4_prefixes", "ipv4_prefix_count"},
			},
			"private_ips": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Deprecated:    "Field 'private_ips' has been deprecated from provider version 1.123.1. New field 'private_ip_addresses' instead",
				ConflictsWith: []string{"private_ip_addresses", "secondary_private_ip_address_count", "private_ips_count", "ipv4_prefixes", "ipv4_prefix_count"},
			},
			"network_interface_traffic_mode": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"queue_number": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"queue_pair_number": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"secondary_private_ip_address_count": {
				Type:          schema.TypeInt,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"private_ips_count", "private_ip_addresses", "private_ips", "ipv4_prefixes", "ipv4_prefix_count"},
			},
			"private_ips_count": {
				Type:          schema.TypeInt,
				Optional:      true,
				Computed:      true,
				Deprecated:    "Field 'private_ips_count' has been deprecated from provider version 1.123.1. New field 'secondary_private_ip_address_count' instead",
				ConflictsWith: []string{"secondary_private_ip_address_count", "private_ip_addresses", "private_ips", "ipv4_prefixes", "ipv4_prefix_count"},
			},
			"security_group_ids": {
				Type:          schema.TypeSet,
				Optional:      true,
				Computed:      true,
				MinItems:      1,
				Elem:          &schema.Schema{Type: schema.TypeString},
				ConflictsWith: []string{"security_groups"},
			},
			"security_groups": {
				Type:          schema.TypeSet,
				Optional:      true,
				Computed:      true,
				MinItems:      1,
				Elem:          &schema.Schema{Type: schema.TypeString},
				ConflictsWith: []string{"security_group_ids"},
				Deprecated:    "Field 'security_groups' has been deprecated from provider version 1.123.1. New field 'security_group_ids' instead",
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchemaWithElements(),
			"vswitch_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"ipv6_address_count": {
				Type:          schema.TypeInt,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validation.IntBetween(1, 10),
				ConflictsWith: []string{"ipv6_addresses"},
			},
			"ipv6_addresses": {
				Type:          schema.TypeSet,
				Optional:      true,
				Computed:      true,
				MaxItems:      10,
				Elem:          &schema.Schema{Type: schema.TypeString},
				ConflictsWith: []string{"ipv6_address_count"},
			},
			"ipv4_prefix_count": {
				Type:          schema.TypeInt,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validation.IntBetween(1, 10),
				ConflictsWith: []string{"ipv4_prefixes", "private_ip_addresses", "secondary_private_ip_address_count", "private_ip_addresses", "private_ips_count"},
			},
			"ipv4_prefixes": {
				Type:          schema.TypeSet,
				Optional:      true,
				Computed:      true,
				MaxItems:      10,
				Elem:          &schema.Schema{Type: schema.TypeString},
				ConflictsWith: []string{"ipv4_prefix_count", "private_ip_addresses", "secondary_private_ip_address_count", "private_ip_addresses", "private_ips_count"},
			},
			"instance_type": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"source_dest_check": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"delete_on_release": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
		},
	}
}

func resourceAliCloudEcsNetworkInterfaceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	var response map[string]interface{}
	action := "CreateNetworkInterface"
	request := make(map[string]interface{})
	var err error
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	if v, ok := d.GetOk("network_interface_name"); ok {
		request["NetworkInterfaceName"] = v
	} else if v, ok := d.GetOk("name"); ok {
		request["NetworkInterfaceName"] = v
	}

	if v, ok := d.GetOk("primary_ip_address"); ok {
		request["PrimaryIpAddress"] = v
	} else if v, ok := d.GetOk("private_ip"); ok {
		request["PrimaryIpAddress"] = v
	}

	if v, ok := d.GetOk("private_ip_addresses"); ok {
		request["PrivateIpAddress"] = v.(*schema.Set).List()
	} else if v, ok := d.GetOk("private_ips"); ok {
		request["PrivateIpAddress"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOk("network_interface_traffic_mode"); ok {
		request["NetworkInterfaceTrafficConfig.NetworkInterfaceTrafficMode"] = v
	}

	if v, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("queue_number"), cty.Number); err != nil {
		return err
	} else if !v.IsNull() && v.IsKnown() {
		request["NetworkInterfaceTrafficConfig.QueueNumber"] = v.AsBigFloat()
	}

	if v, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("queue_pair_number"), cty.Number); err != nil {
		return err
	} else if !v.IsNull() && v.IsKnown() {
		request["NetworkInterfaceTrafficConfig.QueuePairNumber"] = v.AsBigFloat()
	}

	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v, ok := d.GetOk("secondary_private_ip_address_count"); ok {
		request["SecondaryPrivateIpAddressCount"] = v
	} else if v, ok := d.GetOk("private_ips_count"); ok {
		request["SecondaryPrivateIpAddressCount"] = v
	}

	if v, ok := d.GetOk("security_group_ids"); ok {
		request["SecurityGroupIds"] = v.(*schema.Set).List()
	} else if v, ok := d.GetOk("security_groups"); ok {
		request["SecurityGroupIds"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOk("tags"); ok {
		count := 1
		for key, value := range v.(map[string]interface{}) {
			request[fmt.Sprintf("Tag.%d.Key", count)] = key
			request[fmt.Sprintf("Tag.%d.Value", count)] = value
			count++
		}
	}
	request["VSwitchId"] = d.Get("vswitch_id")
	if v, ok := d.GetOk("ipv6_addresses"); ok {
		request["Ipv6Address"] = v.(*schema.Set).List()
	}
	if v, ok := d.GetOkExists("ipv6_address_count"); ok {
		request["Ipv6AddressCount"] = v
	}

	if v, ok := d.GetOk("ipv4_prefixes"); ok {
		request["Ipv4Prefix"] = v.(*schema.Set).List()
	}
	if v, ok := d.GetOkExists("ipv4_prefix_count"); ok {
		request["Ipv4PrefixCount"] = v
	}

	if v, ok := d.GetOk("instance_type"); ok {
		request["InstanceType"] = v
	}

	if v, ok := d.GetOkExists("source_dest_check"); ok {
		request["SourceDestCheck"] = v
	}

	if v, ok := d.GetOkExists("delete_on_release"); ok {
		request["DeleteOnRelease"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"IncorrectVSwitchStatus"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_network_interface", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["NetworkInterfaceId"]))
	stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, ecsService.EcsNetworkInterfaceStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudEcsNetworkInterfaceRead(d, meta)
}

func resourceAliCloudEcsNetworkInterfaceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	object, err := ecsService.DescribeEcsNetworkInterface(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_network_interface ecsService.DescribeEcsNetworkInterface Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("description", object["Description"])
	d.Set("mac", object["MacAddress"])
	d.Set("network_interface_name", object["NetworkInterfaceName"])
	d.Set("name", object["NetworkInterfaceName"])
	d.Set("primary_ip_address", object["PrivateIpAddress"])
	d.Set("private_ip", object["PrivateIpAddress"])
	privateIps := make([]interface{}, 0, len(object["PrivateIpSets"].(map[string]interface{})["PrivateIpSet"].([]interface{})))
	for _, v := range object["PrivateIpSets"].(map[string]interface{})["PrivateIpSet"].([]interface{}) {
		if !v.(map[string]interface{})["Primary"].(bool) {
			privateIps = append(privateIps, v.(map[string]interface{})["PrivateIpAddress"])
		}
	}
	d.Set("private_ips", privateIps)
	d.Set("private_ip_addresses", privateIps)
	d.Set("private_ips_count", len(privateIps))
	d.Set("secondary_private_ip_address_count", len(privateIps))
	ipv6SetList := make([]interface{}, 0, len(object["Ipv6Sets"].(map[string]interface{})["Ipv6Set"].([]interface{})))
	for _, v := range object["Ipv6Sets"].(map[string]interface{})["Ipv6Set"].([]interface{}) {
		ipv6Set := v.(map[string]interface{})
		ipv6SetList = append(ipv6SetList, ipv6Set["Ipv6Address"])
	}
	d.Set("ipv6_addresses", ipv6SetList)
	d.Set("ipv6_address_count", len(ipv6SetList))
	ipv4PrefixSetList := make([]interface{}, 0, len(object["Ipv4PrefixSets"].(map[string]interface{})["Ipv4PrefixSet"].([]interface{})))
	for _, v := range object["Ipv4PrefixSets"].(map[string]interface{})["Ipv4PrefixSet"].([]interface{}) {
		ipv4PrefixSet := v.(map[string]interface{})
		ipv4PrefixSetList = append(ipv4PrefixSetList, ipv4PrefixSet["Ipv4Prefix"])
	}
	d.Set("ipv4_prefixes", ipv4PrefixSetList)
	d.Set("ipv4_prefix_count", len(ipv4PrefixSetList))

	queue_numberVal, err := convert.FormatInt(object["QueueNumber"])
	if err != nil {
		return err
	}
	d.Set("queue_number", queue_numberVal)

	queuePairNumber, err := convert.FormatInt(object["QueuePairNumber"])
	if err != nil {
		return err
	}

	d.Set("queue_pair_number", queuePairNumber)

	d.Set("resource_group_id", object["ResourceGroupId"])
	d.Set("security_group_ids", object["SecurityGroupIds"].(map[string]interface{})["SecurityGroupId"])
	d.Set("security_groups", object["SecurityGroupIds"].(map[string]interface{})["SecurityGroupId"])
	d.Set("status", object["Status"])

	listTagResourcesObject, err := ecsService.ListTagResources(d.Id(), "eni")
	if err != nil {
		return errs.WrapError(err)
	} else {
		d.Set("tags", tags.TagsToMap(listTagResourcesObject))
	}

	d.Set("vswitch_id", object["VSwitchId"])
	d.Set("instance_type", object["Type"])
	d.Set("network_interface_traffic_mode", object["NetworkInterfaceTrafficMode"])
	d.Set("source_dest_check", object["SourceDestCheck"])
	d.Set("delete_on_release", object["DeleteOnRelease"])

	return nil
}

func resourceAliCloudEcsNetworkInterfaceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var err error
	ecsService := Service{client}
	var response map[string]interface{}
	d.Partial(true)

	if d.HasChange("tags") {
		if err := ecsService.SetResourceTags(d, "eni"); err != nil {
			return errs.WrapError(err)
		}
	}

	update := false
	updateSecurityGroup := false
	request := map[string]interface{}{
		"RegionId":           client.RegionId,
		"NetworkInterfaceId": d.Id(),
	}

	if d.HasChange("description") {
		update = true
		request["Description"] = d.Get("description")
	}

	if d.HasChange("network_interface_name") {
		update = true
		request["NetworkInterfaceName"] = d.Get("network_interface_name")
	}
	if d.HasChange("name") {
		update = true
		request["NetworkInterfaceName"] = d.Get("name")
	}

	if d.HasChange("security_group_ids") {
		update = true
		request["SecurityGroupId"] = d.Get("security_group_ids").(*schema.Set).List()
		updateSecurityGroup = true
	}
	if d.HasChange("security_groups") {
		update = true
		request["SecurityGroupId"] = d.Get("security_groups").(*schema.Set).List()
		updateSecurityGroup = true
	}

	if d.HasChange("source_dest_check") {
		update = true

		if v, ok := d.GetOkExists("source_dest_check"); ok {
			request["SourceDestCheck"] = v
		}
	}

	if d.HasChange("delete_on_release") {
		update = true

		if v, ok := d.GetOkExists("delete_on_release"); ok {
			request["DeleteOnRelease"] = v
		}
	}

	if update {
		action := "ModifyNetworkInterfaceAttribute"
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

		if updateSecurityGroup {
			time.Sleep(500 * time.Millisecond)
		}
	}

	update = false
	updateNetworkInterfaceTrafficConfigReq := map[string]interface{}{
		"RegionId":           client.RegionId,
		"NetworkInterfaceId": d.Id(),
	}

	if d.HasChange("network_interface_traffic_mode") {
		update = true

		if v, ok := d.GetOk("network_interface_traffic_mode"); ok {
			updateNetworkInterfaceTrafficConfigReq["NetworkInterfaceTrafficConfig.NetworkInterfaceTrafficMode"] = v
		}
	}

	if d.HasChange("queue_number") {
		update = true

		if v, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("queue_number"), cty.Number); err != nil {
			return err
		} else if !v.IsNull() && v.IsKnown() {
			updateNetworkInterfaceTrafficConfigReq["NetworkInterfaceTrafficConfig.QueueNumber"] = v.AsBigFloat()
		}
	}

	if d.HasChange("queue_pair_number") {
		update = true

		if v, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("queue_pair_number"), cty.Number); err != nil {
			return err
		} else if !v.IsNull() && v.IsKnown() {
			updateNetworkInterfaceTrafficConfigReq["NetworkInterfaceTrafficConfig.QueuePairNumber"] = v.AsBigFloat()
		}
	}

	if update {
		action := "ModifyNetworkInterfaceAttribute"

		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("Ecs", "2014-05-26", action, nil, updateNetworkInterfaceTrafficConfigReq, false)
		})

		logs.AddDebug(action, response, updateNetworkInterfaceTrafficConfigReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	d.Partial(false)
	if d.HasChange("private_ip_addresses") {
		oldPrivateIpAddresses, newPrivateIpAddresses := d.GetChange("private_ip_addresses")
		oldPrivateIpAddressesSet := oldPrivateIpAddresses.(*schema.Set)
		newPrivateIpAddressesSet := newPrivateIpAddresses.(*schema.Set)

		removed := oldPrivateIpAddressesSet.Difference(newPrivateIpAddressesSet)
		added := newPrivateIpAddressesSet.Difference(oldPrivateIpAddressesSet)
		if removed.Len() > 0 {
			unassignprivateipaddressesrequest := map[string]interface{}{
				"NetworkInterfaceId": d.Id(),
			}
			unassignprivateipaddressesrequest["PrivateIpAddress"] = removed.List()
			unassignprivateipaddressesrequest["RegionId"] = client.RegionId
			action := "UnassignPrivateIpAddresses"
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, unassignprivateipaddressesrequest, false)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"InternalError", "InvalidOperation.InvalidEcsState", "InvalidOperation.InvalidEniState", "OperationConflict", "ServiceUnavailable"}) || helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, unassignprivateipaddressesrequest)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
		if added.Len() > 0 {
			assignprivateipaddressesrequest := map[string]interface{}{
				"NetworkInterfaceId": d.Id(),
			}
			assignprivateipaddressesrequest["PrivateIpAddress"] = added.List()
			assignprivateipaddressesrequest["RegionId"] = client.RegionId
			action := "AssignPrivateIpAddresses"
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, assignprivateipaddressesrequest, false)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"InternalError", "InvalidOperation.InvalidEcsState", "InvalidOperation.InvalidEniState", "OperationConflict", "ServiceUnavailable"}) || helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, assignprivateipaddressesrequest)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
		if err := ecsService.WaitForPrivateIpsListChanged(d.Id(), convert.ExpandStringList(newPrivateIpAddressesSet.List())); err != nil {
			return errs.WrapError(err)
		}
	}
	if d.HasChange("private_ips") {
		oldPrivateIps, newPrivateIps := d.GetChange("private_ips")
		oldPrivateIpsSet := oldPrivateIps.(*schema.Set)
		newPrivateIpsSet := newPrivateIps.(*schema.Set)

		removed := oldPrivateIpsSet.Difference(newPrivateIpsSet)
		added := newPrivateIpsSet.Difference(oldPrivateIpsSet)
		if removed.Len() > 0 {
			unassignprivateipaddressesrequest := map[string]interface{}{
				"NetworkInterfaceId": d.Id(),
			}
			unassignprivateipaddressesrequest["PrivateIpAddress"] = removed.List()
			unassignprivateipaddressesrequest["RegionId"] = client.RegionId
			action := "UnassignPrivateIpAddresses"
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, unassignprivateipaddressesrequest, false)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"InternalError", "InvalidOperation.InvalidEcsState", "InvalidOperation.InvalidEniState", "OperationConflict", "ServiceUnavailable"}) || helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, unassignprivateipaddressesrequest)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
		if added.Len() > 0 {
			assignprivateipaddressesrequest := map[string]interface{}{
				"NetworkInterfaceId": d.Id(),
			}
			assignprivateipaddressesrequest["PrivateIpAddress"] = added.List()
			assignprivateipaddressesrequest["RegionId"] = client.RegionId
			action := "AssignPrivateIpAddresses"
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, assignprivateipaddressesrequest, false)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"InternalError", "InvalidOperation.InvalidEcsState", "InvalidOperation.InvalidEniState", "OperationConflict", "ServiceUnavailable"}) || helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, assignprivateipaddressesrequest)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
		if err := ecsService.WaitForPrivateIpsListChanged(d.Id(), convert.ExpandStringList(newPrivateIpsSet.List())); err != nil {
			return errs.WrapError(err)
		}
	}
	if d.HasChange("private_ips_count") {
		privateIpList := convert.ExpandStringList(d.Get("private_ips").(*schema.Set).List())
		oldIpsCount, newIpsCount := d.GetChange("private_ips_count")
		if oldIpsCount != nil && newIpsCount != nil && newIpsCount != len(privateIpList) {
			diff := newIpsCount.(int) - oldIpsCount.(int)
			if diff > 0 {
				assignPrivateIpsCountrequest := map[string]interface{}{
					"NetworkInterfaceId": d.Id(),
				}
				assignPrivateIpsCountrequest["RegionId"] = client.RegionId
				assignPrivateIpsCountrequest["SecondaryPrivateIpAddressCount"] = requests.NewInteger(diff)
				action := "AssignPrivateIpAddresses"
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, assignPrivateIpsCountrequest, false)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"InternalError", "InvalidOperation.InvalidEcsState", "InvalidOperation.InvalidEniState", "OperationConflict", "ServiceUnavailable"}) || helper.NeedRetry(err) {
							wait()
							return retry.RetryableError(err)
						}
						return retry.NonRetryableError(err)
					}
					return nil
				})
				logs.AddDebug(action, response, assignPrivateIpsCountrequest)

				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
			}

			if diff < 0 {
				diff *= -1
				unAssignIps := privateIpList[:diff]
				unAssignPrivateIpsCountRequest := map[string]interface{}{
					"NetworkInterfaceId": d.Id(),
				}
				unAssignPrivateIpsCountRequest["RegionId"] = client.RegionId
				unAssignPrivateIpsCountRequest["PrivateIpAddress"] = &unAssignIps
				action := "UnassignPrivateIpAddresses"
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {

					response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, unAssignPrivateIpsCountRequest, false)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"InternalError", "InvalidOperation.InvalidEcsState", "InvalidOperation.InvalidEniState", "OperationConflict", "ServiceUnavailable"}) || helper.NeedRetry(err) {
							wait()
							return retry.RetryableError(err)
						}
						return retry.NonRetryableError(err)
					}
					return nil
				})
				logs.AddDebug(action, response, unAssignPrivateIpsCountRequest)

				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
			}
			err := ecsService.WaitForPrivateIpsCountChanged(d.Id(), newIpsCount.(int))
			if err != nil {
				return errs.WrapError(err)
			}
		}
	}
	if d.HasChange("secondary_private_ip_address_count") {
		privateIpList := convert.ExpandStringList(d.Get("private_ip_addresses").(*schema.Set).List())
		oldIpsCount, newIpsCount := d.GetChange("secondary_private_ip_address_count")
		if oldIpsCount != nil && newIpsCount != nil && newIpsCount != len(privateIpList) {
			diff := newIpsCount.(int) - oldIpsCount.(int)
			if diff > 0 {
				assignSecondaryPrivateIpAddressCountrequest := map[string]interface{}{
					"NetworkInterfaceId": d.Id(),
				}
				assignSecondaryPrivateIpAddressCountrequest["RegionId"] = client.RegionId
				assignSecondaryPrivateIpAddressCountrequest["SecondaryPrivateIpAddressCount"] = requests.NewInteger(diff)
				action := "AssignPrivateIpAddresses"
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, assignSecondaryPrivateIpAddressCountrequest, false)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"InternalError", "InvalidOperation.InvalidEcsState", "InvalidOperation.InvalidEniState", "OperationConflict", "ServiceUnavailable"}) || helper.NeedRetry(err) {
							wait()
							return retry.RetryableError(err)
						}
						return retry.NonRetryableError(err)
					}
					return nil
				})
				logs.AddDebug(action, response, assignSecondaryPrivateIpAddressCountrequest)

				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
			}

			if diff < 0 {
				diff *= -1
				unAssignIps := privateIpList[:diff]
				unassignSecondaryPrivateIpAddressCountrequest := map[string]interface{}{
					"NetworkInterfaceId": d.Id(),
				}
				unassignSecondaryPrivateIpAddressCountrequest["RegionId"] = client.RegionId
				unassignSecondaryPrivateIpAddressCountrequest["PrivateIpAddress"] = &unAssignIps
				action := "UnassignPrivateIpAddresses"
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, unassignSecondaryPrivateIpAddressCountrequest, false)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"InternalError", "InvalidOperation.InvalidEcsState", "InvalidOperation.InvalidEniState", "OperationConflict", "ServiceUnavailable"}) || helper.NeedRetry(err) {
							wait()
							return retry.RetryableError(err)
						}
						return retry.NonRetryableError(err)
					}
					return nil
				})
				logs.AddDebug(action, response, unassignSecondaryPrivateIpAddressCountrequest)

				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
			}

			err := ecsService.WaitForPrivateIpsCountChanged(d.Id(), newIpsCount.(int))
			if err != nil {
				return errs.WrapError(err)
			}
		}
	}
	if d.HasChange("ipv6_address_count") {
		ipv6List := convert.ExpandStringList(d.Get("ipv6_addresses").(*schema.Set).List())
		oldIpv6Count, newIpv6Count := d.GetChange("ipv6_address_count")
		if oldIpv6Count != nil && newIpv6Count != nil && newIpv6Count != len(ipv6List) {
			diff := newIpv6Count.(int) - oldIpv6Count.(int)
			if diff > 0 {
				action := "AssignIpv6Addresses"
				request := map[string]interface{}{
					"RegionId":           client.RegionId,
					"NetworkInterfaceId": d.Id(),
					"ClientToken":        helper.BuildClientToken(action),
					"Ipv6AddressCount":   diff,
				}
				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
					response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
					if err != nil {
						if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationConflict"}) {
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
			if diff < 0 {
				diff *= -1
				action := "UnassignIpv6Addresses"
				request := map[string]interface{}{
					"RegionId":           client.RegionId,
					"NetworkInterfaceId": d.Id(),
					"ClientToken":        helper.BuildClientToken(action),
				}
				for index, val := range ipv6List[:diff] {
					request[fmt.Sprintf("Ipv6Address.%d", index+1)] = val
				}
				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
					response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
					if err != nil {
						if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationConflict"}) {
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
			err = ecsService.WaitForModifyIpv6AddressCount(d.Id(), newIpv6Count.(int), DefaultTimeoutMedium)
			if err != nil {
				return errs.WrapError(err)
			}
		}
	}

	if d.HasChange("ipv6_addresses") {
		oraw, nraw := d.GetChange("ipv6_addresses")
		remove := oraw.(*schema.Set).Difference(nraw.(*schema.Set)).List()
		create := nraw.(*schema.Set).Difference(oraw.(*schema.Set)).List()
		if len(remove) > 0 {
			action := "UnassignIpv6Addresses"
			request := map[string]interface{}{
				"RegionId":           client.RegionId,
				"NetworkInterfaceId": d.Id(),
				"ClientToken":        helper.BuildClientToken(action),
			}
			for index, val := range remove {
				request[fmt.Sprintf("Ipv6Address.%d", index+1)] = val
			}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationConflict"}) {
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
		if len(create) > 0 {
			action := "AssignIpv6Addresses"
			request := map[string]interface{}{
				"RegionId":           client.RegionId,
				"NetworkInterfaceId": d.Id(),
				"ClientToken":        helper.BuildClientToken(action),
			}
			for index, val := range create {
				request[fmt.Sprintf("Ipv6Address.%d", index+1)] = val
			}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationConflict"}) {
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

		err = ecsService.WaitForModifyIpv6Address(d.Id(), convert.ExpandStringList(nraw.(*schema.Set).List()), DefaultTimeoutMedium)
		if err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("ipv4_prefix_count") {
		ipv4PrefixList := convert.ExpandStringList(d.Get("ipv4_prefixes").(*schema.Set).List())
		oldIpv4PrefixCount, newIpv4PrefixCount := d.GetChange("ipv4_prefix_count")
		if oldIpv4PrefixCount != nil && newIpv4PrefixCount != nil && newIpv4PrefixCount != len(ipv4PrefixList) {
			diff := newIpv4PrefixCount.(int) - oldIpv4PrefixCount.(int)
			if diff > 0 {
				action := "AssignPrivateIpAddresses"
				request := map[string]interface{}{
					"RegionId":           client.RegionId,
					"NetworkInterfaceId": d.Id(),
					"ClientToken":        helper.BuildClientToken(action),
					"Ipv4PrefixCount":    diff,
				}
				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
					response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
					if err != nil {
						if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationConflict"}) {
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
			if diff < 0 {
				diff *= -1
				action := "UnassignPrivateIpAddresses"
				request := map[string]interface{}{
					"RegionId":           client.RegionId,
					"NetworkInterfaceId": d.Id(),
					"ClientToken":        helper.BuildClientToken(action),
				}
				for index, val := range ipv4PrefixList[:diff] {
					request[fmt.Sprintf("Ipv4Prefix.%d", index+1)] = val
				}
				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
					response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
					if err != nil {
						if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationConflict"}) {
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
			err = ecsService.WaitForModifyIpv4PrefixCount(d.Id(), newIpv4PrefixCount.(int), DefaultTimeoutMedium)
			if err != nil {
				return errs.WrapError(err)
			}
		}
	}

	if d.HasChange("ipv4_prefixes") {
		oraw, nraw := d.GetChange("ipv4_prefixes")
		remove := oraw.(*schema.Set).Difference(nraw.(*schema.Set)).List()
		create := nraw.(*schema.Set).Difference(oraw.(*schema.Set)).List()
		if len(remove) > 0 {
			action := "UnassignPrivateIpAddresses"
			request := map[string]interface{}{
				"RegionId":           client.RegionId,
				"NetworkInterfaceId": d.Id(),
				"ClientToken":        helper.BuildClientToken(action),
			}
			for index, val := range remove {
				request[fmt.Sprintf("Ipv4Prefix.%d", index+1)] = val
			}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationConflict"}) {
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
		if len(create) > 0 {
			action := "AssignPrivateIpAddresses"
			request := map[string]interface{}{
				"RegionId":           client.RegionId,
				"NetworkInterfaceId": d.Id(),
				"ClientToken":        helper.BuildClientToken(action),
			}
			for index, val := range create {
				request[fmt.Sprintf("Ipv4Prefix.%d", index+1)] = val
			}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationConflict"}) {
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

		err = ecsService.WaitForModifyIpv4Prefix(d.Id(), convert.ExpandStringList(nraw.(*schema.Set).List()), DefaultTimeoutMedium)
		if err != nil {
			return errs.WrapError(err)
		}
	}
	return resourceAliCloudEcsNetworkInterfaceRead(d, meta)
}

func resourceAliCloudEcsNetworkInterfaceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	action := "DeleteNetworkInterface"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"NetworkInterfaceId": d.Id(),
	}

	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidOperation.Conflict", "InternalError", "InvalidOperation.InvalidEcsState", "InvalidOperation.InvalidEniState", "InvalidOperation.InvalidEniType", "OperationConflict", "ServiceUnavailable"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidEcsId.NotFound", "InvalidEniId.NotFound", "InvalidSecurityGroupId.NotFound", "InvalidVSwitchId.NotFound"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, ecsService.EcsNetworkInterfaceStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
