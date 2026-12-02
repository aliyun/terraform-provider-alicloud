package natgateway

import (
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func validateNatIpIpv4Prefix(i interface{}, k string) ([]string, []error) {
	v, ok := i.(string)
	if !ok {
		return nil, []error{fmt.Errorf("expected type of %s to be string", k)}
	}
	ip, ipNet, err := net.ParseCIDR(v)
	if err != nil {
		return nil, []error{fmt.Errorf("%s must be a valid CIDR block, got %q", k, v)}
	}
	if !ip.Equal(ipNet.IP) {
		return nil, []error{fmt.Errorf("%s must be a network address, got %q", k, v)}
	}
	ones, bits := ipNet.Mask.Size()
	if bits != 32 || ones != 28 {
		return nil, []error{fmt.Errorf("%s must be a /28 network segment, got %q", k, v)}
	}
	return nil, nil
}

func natIpIdFromCreateResponse(response map[string]interface{}) (string, bool) {
	if id, ok := response["NatIpId"].(string); ok && id != "" {
		return id, true
	}
	natIps, ok := response["NatIps"].([]interface{})
	if !ok {
		return "", false
	}
	for _, item := range natIps {
		entry, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if id, ok := entry["NatIpId"].(string); ok && id != "" {
			return id, true
		}
	}
	return "", false
}

func resourceAliCloudNatGatewayNatIp() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudNatGatewayNatIpCreate,
		Read:   resourceAliCloudNatGatewayNatIpRead,
		Update: resourceAliCloudNatGatewayNatIpUpdate,
		Delete: resourceAliCloudNatGatewayNatIpDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"ipv4_prefix": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validateNatIpIpv4Prefix,
			},
			"ipv4_prefix_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(1, 1),
			},
			"nat_gateway_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"nat_ip": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"nat_ip_cidr": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"nat_ip_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"nat_ip_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"nat_ip_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceAliCloudNatGatewayNatIpCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)

	action := "CreateNatIp"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	if v, ok := d.GetOk("nat_gateway_id"); ok {
		request["NatGatewayId"] = v
	}
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOk("nat_ip_name"); ok {
		request["NatIpName"] = v
	}
	request["NatIpCidr"] = d.Get("nat_ip_cidr")
	if v, ok := d.GetOk("nat_ip"); ok {
		request["NatIp"] = v
	}
	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	if v, ok := d.GetOk("nat_ip_description"); ok {
		request["NatIpDescription"] = v
	}
	if v, ok := d.GetOk("ipv4_prefix"); ok {
		request["Ipv4Prefix"] = v
	}
	if v, ok := d.GetOk("ipv4_prefix_count"); ok {
		request["Ipv4PrefixCount"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"OperationConflict", "IncorrectStatus.NatGateway"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_vpc_nat_ip", action, errs.AlibabaCloudSdkGoERROR)
	}

	natIpId, ok := natIpIdFromCreateResponse(response)
	if !ok {
		return errs.WrapErrorf(fmt.Errorf("CreateNatIp succeeded but the response does not contain a NAT IP ID"), errs.DefaultErrorMsg, "alicloud_vpc_nat_ip", action)
	}
	d.SetId(fmt.Sprintf("%v:%v", request["NatGatewayId"], natIpId))

	nATGatewayServiceV2 := NATGatewayServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, nATGatewayServiceV2.NatGatewayNatIpStateRefreshFunc(d.Id(), "NatIpStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudNatGatewayNatIpRead(d, meta)
}

func resourceAliCloudNatGatewayNatIpRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	nATGatewayServiceV2 := NATGatewayServiceV2{client}

	objectRaw, err := nATGatewayServiceV2.DescribeNatGatewayNatIp(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_vpc_nat_ip DescribeNatGatewayNatIp Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("nat_ip", objectRaw["NatIp"])
	d.Set("nat_ip_cidr", objectRaw["NatIpCidr"])
	d.Set("ipv4_prefix", objectRaw["Ipv4Prefix"])
	d.Set("nat_ip_description", objectRaw["NatIpDescription"])
	d.Set("nat_ip_name", objectRaw["NatIpName"])
	d.Set("status", objectRaw["NatIpStatus"])
	d.Set("nat_gateway_id", objectRaw["NatGatewayId"])
	d.Set("nat_ip_id", objectRaw["NatIpId"])

	return nil
}

func resourceAliCloudNatGatewayNatIpUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var err error
	parts := strings.Split(d.Id(), ":")
	action := "ModifyNatIpAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["NatIpId"] = parts[1]
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if d.HasChange("nat_ip_name") {
		update = true
		request["NatIpName"] = d.Get("nat_ip_name")
	}

	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	if d.HasChange("nat_ip_description") {
		update = true
		request["NatIpDescription"] = d.Get("nat_ip_description")
	}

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

	return resourceAliCloudNatGatewayNatIpRead(d, meta)
}

func resourceAliCloudNatGatewayNatIpDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	action := "DeleteNatIp"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["NatGatewayId"] = parts[0]
	request["NatIpId"] = parts[1]
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOk("ipv4_prefix"); ok {
		request["Ipv4Prefix"] = v
	}

	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"OperationConflict", "IncorrectStatus.NatGateway"}) || helper.NeedRetry(err) {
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

	nATGatewayServiceV2 := NATGatewayServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{""}, d.Timeout(schema.TimeoutDelete), 5*time.Second, nATGatewayServiceV2.NatGatewayNatIpStateRefreshFunc(d.Id(), "NatIpStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
