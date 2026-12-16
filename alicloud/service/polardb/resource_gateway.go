package polardb

import (
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceGateway() *schema.Resource {
	return &schema.Resource{
		Create: resourceGatewayCreate,
		Read:   resourceGatewayRead,
		Delete: resourceGatewayDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(50 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"region_id": {
				Type: schema.TypeString, Computed: true,
				Description: "The region ID of the PolarDB gateway.",
			},
			"zone_id": {
				Type: schema.TypeString, Optional: true, ForceNew: true,
				Description: "The zone ID of the PolarDB gateway.",
			},
			"db_cluster_class": {
				Type: schema.TypeString, Optional: true, Computed: true, ForceNew: true,
				Description: "The specifications of the PolarDB gateway.",
			},
			"pay_type": {
				Type: schema.TypeString, Required: true, ForceNew: true,
				ValidateFunc: validators.StringInSlice([]string{"Postpaid", "Prepaid"}, false),
				Description:  "The billing method. Valid values: `Postpaid`, `Prepaid`.",
			},
			"auto_renew": {
				Type: schema.TypeBool, Optional: true, ForceNew: true, Default: false,
				Description: "Whether to enable automatic renewal for a subscription gateway.",
			},
			"period": {
				Type: schema.TypeString, Optional: true, ForceNew: true,
				ValidateFunc: validators.StringInSlice([]string{"Month", "Year"}, false),
				Description:  "The unit of the subscription duration. Valid values: `Month`, `Year`.",
			},
			"used_time": {
				Type: schema.TypeInt, Optional: true, ForceNew: true,
				ValidateFunc: validators.IntBetween(1, 9),
				Description:  "The subscription duration. Valid values are 1 to 9 for Month and 1 to 3 for Year.",
			},
			"vpc_id": {
				Type: schema.TypeString, Required: true, ForceNew: true,
				Description: "The ID of the VPC.",
			},
			"vswitch_id": {
				Type: schema.TypeString, Required: true, ForceNew: true,
				Description: "The ID of the vSwitch.",
			},
			"security_group_id": {
				Type: schema.TypeString, Optional: true, ForceNew: true,
				Description: "The ID of the security group.",
			},
			"db_type": {
				Type: schema.TypeString, Optional: true, Computed: true, ForceNew: true,
				ValidateFunc: validators.StringInSlice([]string{"MySQL", "PostgreSQL"}, false),
				Description:  "The database engine. Valid values: `MySQL`, `PostgreSQL`.",
			},
			"status": {
				Type: schema.TypeString, Computed: true,
				Description: "The status of the PolarDB gateway.",
			},
			"description": {
				Type: schema.TypeString, Computed: true,
				Description: "The description of the PolarDB gateway.",
			},
			"create_time": {
				Type: schema.TypeString, Computed: true,
				Description: "The time when the PolarDB gateway was created.",
			},
			"modify_time": {
				Type: schema.TypeString, Computed: true,
				Description: "The time when the PolarDB gateway was last modified.",
			},
			"expire_time": {
				Type: schema.TypeString, Computed: true,
				Description: "The expiration time of the PolarDB gateway.",
			},
			"expired": {
				Type: schema.TypeBool, Computed: true,
				Description: "Indicates whether the PolarDB gateway has expired.",
			},
			"latest_version": {
				Type: schema.TypeString, Computed: true,
				Description: "The latest available gateway version.",
			},
			"current_version": {
				Type: schema.TypeString, Computed: true,
				Description: "The current gateway version.",
			},
			"running_version": {
				Type: schema.TypeString, Computed: true,
				Description: "The running gateway version.",
			},
			"endpoints": {
				Type: schema.TypeList, Computed: true,
				Elem: &schema.Resource{Schema: map[string]*schema.Schema{
					"address":      {Type: schema.TypeString, Computed: true},
					"endpoint_id":  {Type: schema.TypeString, Computed: true},
					"gateway_id":   {Type: schema.TypeString, Computed: true},
					"port":         {Type: schema.TypeInt, Computed: true},
					"tunnel_id":    {Type: schema.TypeString, Computed: true},
					"vpc_id":       {Type: schema.TypeString, Computed: true},
					"network_type": {Type: schema.TypeString, Computed: true},
				}},
			},
			"security_ip_arrays": {
				Type: schema.TypeList, Computed: true,
				Elem: &schema.Resource{Schema: map[string]*schema.Schema{
					"name":    {Type: schema.TypeString, Computed: true},
					"ip_list": {Type: schema.TypeString, Computed: true},
				}},
			},
		},
	}
}

func resourceGatewayCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	service := Service{client}

	if d.Get("pay_type").(string) == "Prepaid" {
		period, periodOk := d.GetOk("period")
		usedTime, usedTimeOk := d.GetOk("used_time")
		if !periodOk || !usedTimeOk {
			return errs.WrapError(fmt.Errorf("'period' and 'used_time' are required when 'pay_type' is 'Prepaid'"))
		}
		if period.(string) == "Year" && usedTime.(int) > 3 {
			return errs.WrapError(fmt.Errorf("'used_time' must be between 1 and 3 when 'period' is 'Year'"))
		}
	}

	action := "CreateGateway"
	request := map[string]interface{}{
		"RegionId":  client.RegionId,
		"PayType":   d.Get("pay_type"),
		"VPCId":     d.Get("vpc_id"),
		"VSwitchId": d.Get("vswitch_id"),
	}
	for key, requestKey := range map[string]string{
		"zone_id": "ZoneId", "db_cluster_class": "DBClusterClass",
		"security_group_id": "SecurityGroupId", "db_type": "DBType",
	} {
		if value, ok := d.GetOk(key); ok {
			request[requestKey] = value
		}
	}
	if d.Get("pay_type").(string) == "Prepaid" {
		request["AutoRenew"] = d.Get("auto_renew")
		request["Period"] = d.Get("period")
		request["UsedTime"] = d.Get("used_time")
	}
	if request["ZoneId"] == nil {
		if v, ok := d.GetOk("vswitch_id"); ok {
			// check vswitchId in zone
			vpcService := VpcService{client}
			vsw, err := vpcService.DescribeVSwitch(v.(string))
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_polardb_gateway", "DescribeVSwitch", errs.AlibabaCloudSdkGoERROR)
			}
			request["ZoneId"] = vsw.ZoneId
		}
	}

	response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_polardb_gateway", action, errs.AlibabaCloudSdkGoERROR)
	}

	gatewayId := fmt.Sprint(response["GwClusterId"])
	if gatewayId == "" || gatewayId == "<nil>" {
		return errs.WrapError(fmt.Errorf("CreateGateway returned empty GwClusterId"))
	}
	d.SetId(gatewayId)

	stateConf := helper.BuildStateConf([]string{"CREATE", "CREATING"}, []string{"ACTIVATION"}, d.Timeout(schema.TimeoutCreate), 30*time.Second, service.PolarDBGatewayStateRefreshFunc(d.Id(), []string{}))
	if _, err = stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return resourceGatewayRead(d, meta)
}

func resourceGatewayRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	service := Service{client}
	object, err := service.DescribePolarDBGatewayAttribute(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if err = d.Set("region_id", client.RegionId); err != nil {
		return errs.WrapError(err)
	}
	if value, ok := object["PayType"].(string); ok && value != "" {
		if err = d.Set("pay_type", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["VpcId"].(string); ok && value != "" {
		if err = d.Set("vpc_id", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["VSwitchId"].(string); ok && value != "" {
		if err = d.Set("vswitch_id", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["DbType"].(string); ok && value != "" {
		// The attribute API returns engine codes like "polardb_pg" while the schema
		// validates "MySQL"/"PostgreSQL"; map them back so state stays plan-clean.
		if err = d.Set("db_type", flattenPolarDBPolarFsDBType(value)); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["ClassCode"].(string); ok && value != "" {
		if err = d.Set("db_cluster_class", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["Status"]; ok && value != nil {
		if err = d.Set("status", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["GwDescription"]; ok && value != nil {
		if err = d.Set("description", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["CreateTime"]; ok && value != nil {
		if err = d.Set("create_time", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["ModifyTime"]; ok && value != nil {
		if err = d.Set("modify_time", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["ExpireTime"]; ok && value != nil {
		if err = d.Set("expire_time", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["Expired"]; ok && value != nil {
		if err = d.Set("expired", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["LatestVersion"]; ok && value != nil {
		if err = d.Set("latest_version", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["CurrentVersion"]; ok && value != nil {
		if err = d.Set("current_version", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if value, ok := object["RunningVersion"]; ok && value != nil {
		if err = d.Set("running_version", value); err != nil {
			return errs.WrapError(err)
		}
	}
	endpoints, err := flattenPolarDBGatewayEndpoints(object["Endpoints"])
	if err != nil {
		return errs.WrapError(err)
	}
	if err = d.Set("endpoints", endpoints); err != nil {
		return errs.WrapError(err)
	}
	if err = d.Set("security_ip_arrays", flattenPolarDBGatewaySecurityIPArrays(object["SecurityIPArrays"])); err != nil {
		return errs.WrapError(err)
	}
	return nil
}

func resourceGatewayDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	service := Service{client}
	action := "DeleteGateway"
	request := map[string]interface{}{"GwClusterId": d.Id(), "RegionId": client.RegionId}
	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil
			}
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

	stateConf := helper.BuildStateConf([]string{"CREATE", "ACTIVATION", "DELETING"}, []string{"DELETED"}, d.Timeout(schema.TimeoutDelete), 10*time.Second, service.PolarDBGatewayStateRefreshFunc(d.Id(), []string{}))
	if _, err = stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	d.SetId("")
	return nil
}

func flattenPolarDBGatewayEndpoints(raw interface{}) ([]map[string]interface{}, error) {
	items := polarDBGatewayList(raw, "Endpoint")
	result := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		portVal, err := convert.FormatInt(item["Port"])
		if err != nil {
			return nil, err
		}
		result = append(result, map[string]interface{}{
			"address": item["Address"], "endpoint_id": item["EndpointId"], "gateway_id": item["GwClusterId"],
			"port": portVal, "tunnel_id": item["TunnelId"], "vpc_id": item["VpcId"], "network_type": item["NetType"],
		})
	}
	return result, nil
}

func flattenPolarDBGatewaySecurityIPArrays(raw interface{}) []map[string]interface{} {
	items := polarDBGatewayList(raw, "SecurityIPArray")
	result := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		result = append(result, map[string]interface{}{"name": item["SecurityIPArrayName"], "ip_list": item["SecurityIPList"]})
	}
	return result
}

func polarDBGatewayList(raw interface{}, nestedKey string) []map[string]interface{} {
	if wrapper, ok := raw.(map[string]interface{}); ok {
		raw = wrapper[nestedKey]
	}
	values, ok := raw.([]interface{})
	if !ok {
		return nil
	}
	result := make([]map[string]interface{}, 0, len(values))
	for _, value := range values {
		if item, ok := value.(map[string]interface{}); ok {
			result = append(result, item)
		}
	}
	return result
}
