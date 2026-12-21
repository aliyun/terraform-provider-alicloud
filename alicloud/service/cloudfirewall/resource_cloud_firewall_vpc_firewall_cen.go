package cloudfirewall

import (
	"fmt"
	"log"
	"time"

	jsonpath "github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	retry "github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	schema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var cloudFirewallVpcFirewallCenCreateSyncRetryCodes = []string{
	"ResourceNotFound.Cen",
	"ErrorCenNotFound",
	"InvalidParameter.VpcNotAttachedToCen",
	"ErrorVpcNotAttachedToCen",
}

func ResourceCloudFirewallVpcFirewallCen() *schema.Resource {
	return &schema.Resource{
		Create: resourceVpcFirewallCenCreate,
		Read:   resourceVpcFirewallCenRead,
		Update: resourceVpcFirewallCenUpdate,
		Delete: resourceVpcFirewallCenDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(31 * time.Minute),
			Update: schema.DefaultTimeout(31 * time.Minute),
			Delete: schema.DefaultTimeout(31 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"vpc_firewall_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"cen_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"vpc_region": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"status": {
				Type:     schema.TypeString,
				Required: true,
			},
			"member_uid": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"lang": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"vswitch_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "The ID of the vSwitch to which the Cloud Firewall interface belongs.",
			},
			"firewall_vpc_zone_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "The primary zone ID of the firewall. Only takes effect when a VPC firewall is created for the first time in the local region of the CEN.",
			},
			"firewall_vpc_standby_zone_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "The standby zone ID of the firewall. Only takes effect when a VPC firewall is created for the first time in the local region of the CEN.",
			},
			"firewall_vpc_cidr_block": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "The CIDR block of the VPC used by the firewall. Only takes effect when a VPC firewall is created for the first time in the local region of the CEN.",
			},
			"firewall_vswitch_cidr_block": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "The CIDR block of the vSwitch used by the firewall. It must be a subnet of `firewall_vpc_cidr_block`. Only takes effect when a VPC firewall is created for the first time in the local region of the CEN.",
			},
			"firewall_vswitch_zone_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "The zone ID of the vSwitch used by the firewall.",
			},
			"local_vpc": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"network_instance_id": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"network_instance_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"network_instance_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"vpc_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"vpc_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"attachment_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"attachment_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"manual_vswitch_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"owner_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"region_no": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"route_mode": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"support_manual_mode": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"defend_cidr_list": {
							Type:     schema.TypeList,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"eni_list": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"eni_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"eni_private_ip_address": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"vpc_cidr_table_list": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"route_table_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"route_entry_list": {
										Type:     schema.TypeSet,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"next_hop_instance_id": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"destination_cidr": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			"vpc_firewall_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"connect_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceVpcFirewallCenCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cloudfwService := NewService(client)
	var response map[string]interface{}
	var err error
	var endpoint string
	action := "CreateVpcFirewallCenConfigure"
	request := make(map[string]interface{})

	request["VpcFirewallName"] = d.Get("vpc_firewall_name")
	request["CenId"] = d.Get("cen_id")
	request["VpcRegion"] = d.Get("vpc_region")
	request["FirewallSwitch"] = d.Get("status")

	if v, ok := d.GetOk("member_uid"); ok {
		request["MemberUid"] = v
	}

	if v, ok := d.GetOk("lang"); ok {
		request["Lang"] = v
	}

	if v, ok := d.GetOk("local_vpc"); ok {
		networkInstanceId, err := jsonpath.Get("$[0].network_instance_id", v)
		if err != nil {
			return errs.WrapError(err)
		}
		request["NetworkInstanceId"] = networkInstanceId
	}

	if v, ok := d.GetOk("vswitch_id"); ok {
		request["VSwitchId"] = v
	}

	if v, ok := d.GetOk("firewall_vpc_zone_id"); ok {
		request["FirewallVpcZoneId"] = v
	}

	if v, ok := d.GetOk("firewall_vpc_standby_zone_id"); ok {
		request["FirewallVpcStandbyZoneId"] = v
	}

	if v, ok := d.GetOk("firewall_vpc_cidr_block"); ok {
		request["FirewallVpcCidrBlock"] = v
	}

	if v, ok := d.GetOk("firewall_vswitch_cidr_block"); ok {
		request["FirewallVSwitchCidrBlock"] = v
	}

	if v, ok := d.GetOk("firewall_vswitch_zone_id"); ok {
		request["FirewallVSwitchZoneId"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("Cloudfw", "2017-12-07", action, nil, request, false, endpoint)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			} else if errs.IsExpectedErrors(err, []string{"ErrorVpcFirewallNotFound"}) || errs.IsExpectedErrors(err, cloudFirewallVpcFirewallCenCreateSyncRetryCodes) {
				// CEN and attachment visibility is asynchronous, so request an asset sync before retrying.
				if err := cloudfwService.CreateVpcFirewallTask(); err != nil {
					log.Println("[ERROR] syncing cen configure failed by api CreateVpcFirewallTask. Error:", err)
				}
				wait()
				return retry.RetryableError(err)
			} else if errs.IsExpectedErrors(err, []string{"ErrorFirewallStatus", "ErrorFirewallExistDeleting", "ErrorSwitchZoneTaskDoing"}) {
				// The service answers these transient states while a firewall in the
				// same firewall VPC is still being created, deleted or zone-switched.
				// They resolve on their own, so wait within the create budget instead
				// of failing the first call.
				wait()
				return retry.RetryableError(err)
			} else if errs.IsExpectedErrors(err, []string{"not buy user"}) {
				endpoint = config.CloudFirewallOpenAPIEndpointControlPolicy
				return retry.RetryableError(fmt.Errorf("%s", response))
			}
			return retry.NonRetryableError(err)
		}

		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cloud_firewall_vpc_firewall_cen", action, errs.AlibabaCloudSdkGoERROR)
	}

	if v, err := jsonpath.Get("$.VpcFirewallId", response); err != nil || v == nil {
		return errs.WrapErrorf(err, errs.IdMsg, "alicloud_cloud_firewall_vpc_firewall_cen")
	} else {
		d.SetId(fmt.Sprint(v))
	}

	stateConf := helper.BuildStateConf([]string{}, []string{"opened", "closed"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, cloudfwService.CloudFirewallVpcFirewallCenStateRefreshFunc(d, []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceVpcFirewallCenRead(d, meta)
}

func resourceVpcFirewallCenRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cloudfwService := NewService(client)

	object, err := cloudfwService.DescribeCloudFirewallVpcFirewallCen(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cloud_firewall_vpc_firewall_cen cloudfwService.DescribeCloudFirewallVpcFirewallCen Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	objectExtra, err := cloudfwService.DescribeVpcFirewallCenList(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cloud_firewall_vpc_firewall_cen cloudfwService.DescribeVpcFirewallCenList Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("member_uid", objectExtra["MemberUid"])
	d.Set("cen_id", objectExtra["CenId"])
	vpcRegion, err := jsonpath.Get("$.LocalVpc.RegionNo", objectExtra)
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("vpc_region", vpcRegion)
	d.Set("connect_type", object["ConnectType"])
	localVpcMaps := make([]map[string]interface{}, 0)
	localVpcMap := make(map[string]interface{})
	localVpcRaw := object["LocalVpc"].(map[string]interface{})
	localVpcMap["attachment_id"] = localVpcRaw["AttachmentId"]
	localVpcMap["attachment_name"] = localVpcRaw["AttachmentName"]
	localVpcMap["defend_cidr_list"] = localVpcRaw["DefendCidrList"].([]interface{})
	eniListMaps := make([]map[string]interface{}, 0)
	// DescribeVpcFirewallCenDetail does not guarantee EniList, so a missing or
	// null value must degrade to an empty list instead of a failed assertion.
	eniListRaw, _ := localVpcRaw["EniList"].([]interface{})
	for _, value1 := range eniListRaw {
		eniList := value1.(map[string]interface{})
		eniListMap := make(map[string]interface{})
		eniListMap["eni_id"] = eniList["EniId"]
		eniListMap["eni_private_ip_address"] = eniList["EniPrivateIpAddress"]
		eniListMaps = append(eniListMaps, eniListMap)
	}
	localVpcMap["eni_list"] = eniListMaps
	localVpcMap["manual_vswitch_id"] = localVpcRaw["ManualVSwitchId"]
	localVpcMap["network_instance_id"] = localVpcRaw["NetworkInstanceId"]
	localVpcMap["network_instance_name"] = localVpcRaw["NetworkInstanceName"]
	localVpcMap["network_instance_type"] = localVpcRaw["NetworkInstanceType"]
	localVpcMap["owner_id"] = localVpcRaw["OwnerId"]
	localVpcMap["region_no"] = localVpcRaw["RegionNo"]
	localVpcMap["route_mode"] = localVpcRaw["RouteMode"]
	localVpcMap["support_manual_mode"] = localVpcRaw["SupportManualMode"]
	localVpcMap["transit_router_id"] = localVpcRaw["TransitRouterId"]
	localVpcMap["transit_router_type"] = localVpcRaw["TransitRouterType"]
	vpcCidrTableListMaps := make([]map[string]interface{}, 0)
	vpcCidrTableListRaw := localVpcRaw["VpcCidrTableList"]
	for _, value1 := range vpcCidrTableListRaw.([]interface{}) {
		vpcCidrTableList := value1.(map[string]interface{})
		vpcCidrTableListMap := make(map[string]interface{})
		routeEntryListMaps := make([]map[string]interface{}, 0)
		routeEntryListRaw := vpcCidrTableList["RouteEntryList"]
		for _, value2 := range routeEntryListRaw.([]interface{}) {
			routeEntryList := value2.(map[string]interface{})
			routeEntryListMap := make(map[string]interface{})
			routeEntryListMap["destination_cidr"] = routeEntryList["DestinationCidr"]
			routeEntryListMap["next_hop_instance_id"] = routeEntryList["NextHopInstanceId"]
			routeEntryListMaps = append(routeEntryListMaps, routeEntryListMap)
		}
		vpcCidrTableListMap["route_entry_list"] = routeEntryListMaps
		vpcCidrTableListMap["route_table_id"] = vpcCidrTableList["RouteTableId"]
		vpcCidrTableListMaps = append(vpcCidrTableListMaps, vpcCidrTableListMap)
	}
	localVpcMap["vpc_cidr_table_list"] = vpcCidrTableListMaps
	localVpcMap["vpc_id"] = localVpcRaw["VpcId"]
	localVpcMap["vpc_name"] = localVpcRaw["VpcName"]
	localVpcMaps = append(localVpcMaps, localVpcMap)
	d.Set("local_vpc", localVpcMaps)
	d.Set("status", convertCloudFirewallVpcFirewallCenStatusRequest(object["FirewallSwitchStatus"]))
	d.Set("vpc_firewall_name", object["VpcFirewallName"])

	// Later firewalls in one CEN region can return the existing shared values for
	// the five firewall VPC settings, so those values only fill unset state.
	// vswitch_id is authoritative per-firewall ENI data and must refresh drift.
	firewallVpcArgs := cloudFirewallVpcFirewallCenFirewallVpcArgs(object)
	applyCloudFirewallVpcFirewallCenFirewallVpcArgs(d, firewallVpcArgs)

	return nil
}

func resourceVpcFirewallCenUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cloudfwService := NewService(client)
	var response map[string]interface{}
	d.Partial(true)

	update := false
	request := map[string]interface{}{
		"VpcFirewallId": d.Id(),
	}

	if d.HasChange("vpc_firewall_name") {
		update = true
	}
	request["VpcFirewallName"] = d.Get("vpc_firewall_name")

	if v, ok := d.GetOk("member_uid"); ok {
		request["MemberUid"] = v
	}

	if v, ok := d.GetOk("lang"); ok {
		request["Lang"] = v
	}

	if update {
		action := "ModifyVpcFirewallCenConfigure"
		var err error
		var endpoint string
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPostWithEndpoint("Cloudfw", "2017-12-07", action, nil, request, false, endpoint)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				} else if errs.IsExpectedErrors(err, []string{"not buy user"}) {
					endpoint = config.CloudFirewallOpenAPIEndpointControlPolicy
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
	request = map[string]interface{}{
		"VpcFirewallId": d.Id(),
	}

	if d.HasChange("status") {
		update = true
	}
	request["FirewallSwitch"] = d.Get("status")

	if v, ok := d.GetOk("member_uid"); ok {
		request["MemberUid"] = v
	}

	if v, ok := d.GetOk("lang"); ok {
		request["Lang"] = v
	}

	if update {
		action := "ModifyVpcFirewallCenSwitchStatus"
		var err error
		var endpoint string
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPostWithEndpoint("Cloudfw", "2017-12-07", action, nil, request, false, endpoint)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				} else if errs.IsExpectedErrors(err, []string{"not buy user"}) {
					endpoint = config.CloudFirewallOpenAPIEndpointControlPolicy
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

		stateConf := helper.BuildStateConf([]string{}, []string{"opened", "closed"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, cloudfwService.CloudFirewallVpcFirewallCenStateRefreshFunc(d, []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	d.Partial(false)

	return resourceVpcFirewallCenRead(d, meta)
}

func resourceVpcFirewallCenDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cloudfwService := NewService(client)
	action := "DeleteVpcFirewallCenConfigure"
	var response map[string]interface{}
	var err error
	var endpoint string

	request := map[string]interface{}{
		"VpcFirewallIdList.1": d.Id(),
	}

	if v, ok := d.GetOk("member_uid"); ok {
		request["MemberUid"] = v
	}

	if v, ok := d.GetOk("lang"); ok {
		request["Lang"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("Cloudfw", "2017-12-07", action, nil, request, false, endpoint)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			} else if errs.IsExpectedErrors(err, []string{"not buy user"}) {
				endpoint = config.CloudFirewallOpenAPIEndpointControlPolicy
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

	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, cloudfwService.CloudFirewallVpcFirewallCenStateRefreshFunc(d, []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}

func convertCloudFirewallVpcFirewallCenStatusRequest(source interface{}) interface{} {
	switch source {
	case "closed":
		return "close"
	case "opened":
		return "open"
	}
	return source
}

// cloudFirewallVpcFirewallCenFirewallVpcArgs resolves create-only arguments from
// DescribeVpcFirewallCenDetail without assuming list order.
func cloudFirewallVpcFirewallCenFirewallVpcArgs(object map[string]interface{}) map[string]interface{} {
	args := make(map[string]interface{})
	localVpcRaw, _ := object["LocalVpc"].(map[string]interface{})
	if eniVSwitchId := uniqueCloudFirewallVpcFirewallCenEniVSwitchId(localVpcRaw); eniVSwitchId != "" {
		args["vswitch_id"] = eniVSwitchId
	}

	firewallVpcRaw, ok := object["FirewallVpc"].(map[string]interface{})
	if !ok {
		return args
	}
	if zoneId, ok := firewallVpcRaw["ZoneId"].(string); ok && zoneId != "" {
		args["firewall_vpc_zone_id"] = zoneId
	}
	if standbyZoneId, ok := firewallVpcRaw["StandbyZoneId"].(string); ok && standbyZoneId != "" {
		args["firewall_vpc_standby_zone_id"] = standbyZoneId
	}
	args["firewall_vpc_cidr_block"] = firewallVpcRaw["VpcCidr"]
	args["firewall_vswitch_cidr_block"] = firewallVpcRaw["VswitchCidr"]
	args["firewall_vswitch_zone_id"] = firewallVpcRaw["VswitchZoneId"]
	return args
}

func applyCloudFirewallVpcFirewallCenFirewallVpcArgs(d *schema.ResourceData, args map[string]interface{}) {
	if v, ok := args["vswitch_id"]; ok {
		d.Set("vswitch_id", v)
	}
	if _, ok := d.GetOk("firewall_vpc_zone_id"); !ok {
		d.Set("firewall_vpc_zone_id", args["firewall_vpc_zone_id"])
	}
	if _, ok := d.GetOk("firewall_vpc_standby_zone_id"); !ok {
		d.Set("firewall_vpc_standby_zone_id", args["firewall_vpc_standby_zone_id"])
	}
	if _, ok := d.GetOk("firewall_vpc_cidr_block"); !ok {
		d.Set("firewall_vpc_cidr_block", args["firewall_vpc_cidr_block"])
	}
	if _, ok := d.GetOk("firewall_vswitch_cidr_block"); !ok {
		d.Set("firewall_vswitch_cidr_block", args["firewall_vswitch_cidr_block"])
	}
	if _, ok := d.GetOk("firewall_vswitch_zone_id"); !ok {
		d.Set("firewall_vswitch_zone_id", args["firewall_vswitch_zone_id"])
	}
}

// uniqueCloudFirewallVpcFirewallCenEniVSwitchId avoids guessing when multiple
// ENIs report conflicting vSwitches and the API provides no selection contract.
func uniqueCloudFirewallVpcFirewallCenEniVSwitchId(localVpcRaw map[string]interface{}) string {
	rawEniList, _ := localVpcRaw["EniList"].([]interface{})
	result := ""
	for _, rawEni := range rawEniList {
		eni, ok := rawEni.(map[string]interface{})
		if !ok {
			continue
		}
		v, ok := eni["EniVSwitchId"].(string)
		if !ok || v == "" {
			continue
		}
		if result != "" && result != v {
			return ""
		}
		result = v
	}
	return result
}
