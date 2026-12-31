package natgateway

import (
	"context"
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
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

func natIpIdFromPrefixResponse(response map[string]interface{}, natGatewayId, ipv4Prefix string) (string, bool) {
	natIps, ok := response["NatIps"].([]interface{})
	if !ok {
		return "", false
	}
	for _, item := range natIps {
		entry, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		entryGatewayId, _ := entry["NatGatewayId"].(string)
		entryPrefix, _ := entry["Ipv4Prefix"].(string)
		if entryGatewayId != natGatewayId || entryPrefix != ipv4Prefix {
			continue
		}
		if id, ok := entry["NatIpId"].(string); ok && id != "" {
			return id, true
		}
	}
	return "", false
}

func recoverNatIpIdByPrefix(client *tfclient.AliyunClient, createRequest map[string]interface{}) (string, error) {
	natGatewayId := createRequest["NatGatewayId"].(string)
	ipv4Prefix := createRequest["Ipv4Prefix"].(string)
	action := "ListNatIps"
	request := map[string]interface{}{
		"NatGatewayId": natGatewayId,
		"Ipv4Prefix":   ipv4Prefix,
		"RegionId":     client.RegionId,
		"MaxResults":   "100",
		"ClientToken":  helper.BuildClientToken(action),
	}
	response, err := helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return "", err
	}
	if id, ok := natIpIdFromPrefixResponse(response, natGatewayId, ipv4Prefix); ok {
		return id, nil
	}
	return "", fmt.Errorf("ListNatIps returned no NAT IP ID matching NatGatewayId=%v and Ipv4Prefix=%v", natGatewayId, ipv4Prefix)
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

	client := meta.(*tfclient.AliyunClient)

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
		var recoveryErr error
		if ipv4Prefix, ok := request["Ipv4Prefix"].(string); ok && ipv4Prefix != "" {
			natIpId, recoveryErr = recoverNatIpIdByPrefix(client, request)
		} else {
			recoveryErr = fmt.Errorf("automatic identity recovery requires an explicit Ipv4Prefix")
		}
		if recoveryErr != nil {
			var responseNatIpCount interface{} = "not-returned"
			if natIps, ok := response["NatIps"].([]interface{}); ok {
				responseNatIpCount = len(natIps)
			}
			requestId, _ := response["RequestId"].(string)
			cause := fmt.Errorf("CreateNatIp returned no NAT IP ID and identity recovery failed: %v. The API may have created resources; before retrying, use ListNatIps with NatGatewayId and, when set, Ipv4Prefix to locate and manually release untracked resources. Request context: NatGatewayId=%v NatIpCidr=%v NatIp=%v Ipv4Prefix=%v Ipv4PrefixCount=%v responseNatIpCount=%v RequestId=%q", recoveryErr, request["NatGatewayId"], request["NatIpCidr"], request["NatIp"], request["Ipv4Prefix"], request["Ipv4PrefixCount"], responseNatIpCount, requestId)
			return errs.WrapErrorf(cause, errs.DefaultErrorMsg, "alicloud_vpc_nat_ip", action, errs.ProviderERROR)
		}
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
	client := meta.(*tfclient.AliyunClient)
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
	client := meta.(*tfclient.AliyunClient)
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
		// OperationConflict and IncorrectStatus.NatGateway are the transient NAT
		// concurrency codes already retried by Create and Delete; keep them
		// retryable here as policy extra codes so they do not consume the 5xx budget.
		policy := helper.DefaultWritePolicy().WithExtraCodes("OperationConflict", "IncorrectStatus.NatGateway")
		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), policy, func() (map[string]interface{}, error) {
			return client.RpcPost("Vpc", "2016-04-28", action, query, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceAliCloudNatGatewayNatIpRead(d, meta)
}

func resourceAliCloudNatGatewayNatIpDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*tfclient.AliyunClient)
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
