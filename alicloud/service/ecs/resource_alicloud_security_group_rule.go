package ecs

import (
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliyunSecurityGroupRule() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliyunSecurityGroupRuleCreate,
		Read:   resourceAliyunSecurityGroupRuleRead,
		Update: resourceAliyunSecurityGroupRuleUpdate,
		Delete: resourceAliyunSecurityGroupRuleDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"security_group_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"ingress", "egress"}, false),
				Description:  "Type of rule, ingress (inbound) or egress (outbound).",
			},
			"ip_protocol": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"tcp", "udp", "icmp", "icmpv6", "gre", "all"}, false),
			},
			"policy": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Default:      GroupRulePolicyAccept,
				ValidateFunc: validation.StringInSlice([]string{"accept", "drop"}, false),
			},
			"priority": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				Default:      1,
				ValidateFunc: validation.IntBetween(1, 100),
			},
			"cidr_ip": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validateSecurityGroupRuleCidrIp,
				AtLeastOneOf: []string{"cidr_ip", "ipv6_cidr_ip", "source_security_group_id", "prefix_list_id"},
			},
			"ipv6_cidr_ip": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				ConflictsWith: []string{"cidr_ip"},
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					v, _ := helper.CompressIPv6OrCIDR(new)
					return v == old
				},
			},
			"source_security_group_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				ConflictsWith: []string{"cidr_ip"},
			},
			"source_group_owner_account": {
				Type:       schema.TypeString,
				Optional:   true,
				ForceNew:   true,
				Deprecated: "Use source_group_owner_id instead.",
			},
			"source_group_owner_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"prefix_list_id": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				ForceNew:         true,
				DiffSuppressFunc: ecsSecurityGroupRulePreFixListIdDiffSuppressFunc,
			},
			"port_range": {
				Type:             schema.TypeString,
				Optional:         true,
				ForceNew:         true,
				Default:          AllPortRange,
				DiffSuppressFunc: ecsSecurityGroupRulePortRangeDiffSuppressFunc,
			},
			"nic_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"internet", "intranet"}, false),
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"security_group_rule_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceAliyunSecurityGroupRuleCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	var response map[string]interface{}
	var cidrIp string
	var sourceSecurityGroupId string
	var prefixListId string
	request := make(map[string]interface{})
	var err error

	request["RegionId"] = client.RegionId

	securityGroupId := d.Get("security_group_id").(string)
	request["SecurityGroupId"] = securityGroupId

	direction := d.Get("type").(string)

	permissionsMaps := make([]map[string]interface{}, 0)
	permissionsMap := map[string]interface{}{}
	permissionsMap["IpProtocol"] = d.Get("ip_protocol")

	if v, ok := d.GetOk("policy"); ok {
		permissionsMap["Policy"] = v
	}

	if v, ok := d.GetOk("priority"); ok {
		permissionsMap["Priority"] = strconv.Itoa(v.(int))
	}

	if v, ok := d.GetOk("cidr_ip"); ok {
		cidrIp = v.(string)
		if direction == string(DirectionIngress) {
			permissionsMap["SourceCidrIp"] = v
		} else {
			permissionsMap["DestCidrIp"] = v
		}
	}

	if v, ok := d.GetOk("ipv6_cidr_ip"); ok {
		cidrIp = strings.Replace(v.(string), ":", "_", -1)
		if direction == string(DirectionIngress) {
			permissionsMap["Ipv6SourceCidrIp"] = v
		} else {
			permissionsMap["Ipv6DestCidrIp"] = v
		}
	}

	if v, ok := d.GetOk("source_security_group_id"); ok {
		cidrIp = v.(string)
		sourceSecurityGroupId = v.(string)
		if direction == string(DirectionIngress) {
			permissionsMap["SourceGroupId"] = v
		} else {
			permissionsMap["DestGroupId"] = v
		}
	}

	if v, ok := d.GetOk("source_group_owner_account"); ok {
		if direction == string(DirectionIngress) {
			permissionsMap["SourceGroupOwnerAccount"] = v
		} else {
			permissionsMap["DestGroupOwnerAccount"] = v
		}
	}

	if v, ok := d.GetOk("source_group_owner_id"); ok {
		if direction == string(DirectionIngress) {
			permissionsMap["SourceGroupOwnerId"] = v
		} else {
			permissionsMap["DestGroupOwnerId"] = v
		}
	}

	if v, ok := d.GetOk("prefix_list_id"); ok {
		prefixListId = v.(string)
		if direction == string(DirectionIngress) {
			permissionsMap["SourcePrefixListId"] = v
		} else {
			permissionsMap["DestPrefixListId"] = v
		}
	}

	if v, ok := d.GetOk("port_range"); ok {
		permissionsMap["PortRange"] = v

		if permissionsMap["IpProtocol"].(string) == string(helper.Tcp) || permissionsMap["IpProtocol"].(string) == string(helper.Udp) {
			if v.(string) == AllPortRange {
				return fmt.Errorf(" 'tcp' and 'udp' can support port range: [1, 65535]. Please correct it and try again.")
			}
		} else if v.(string) != AllPortRange {
			return fmt.Errorf(" 'icmp', 'gre' and 'all' only support port range '-1/-1'. Please correct it and try again.")
		}
	}

	securityGroup, err := ecsService.DescribeSecurityGroup(securityGroupId)
	if err != nil {
		return errs.WrapError(err)
	}

	if v, ok := d.GetOk("nic_type"); ok {
		if securityGroup.VpcId != "" || sourceSecurityGroupId != "" {
			if GroupRuleNicType(v.(string)) != GroupRuleIntranet {
				return fmt.Errorf(" When security group in the vpc or authorizing permission for source/destination security group, the nic_type must be 'intranet'.")
			}
		}

		permissionsMap["NicType"] = v
	}

	if v, ok := d.GetOk("description"); ok {
		permissionsMap["Description"] = v
	}

	permissionsMaps = append(permissionsMaps, permissionsMap)
	request["Permissions"] = permissionsMaps

	if direction == string(DirectionIngress) {
		action := "AuthorizeSecurityGroup"
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_security_group_rule", action, errs.AlibabaCloudSdkGoERROR)
		}
	} else {
		action := "AuthorizeSecurityGroupEgress"

		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_security_group_rule", action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if len(cidrIp) != 0 {
		d.SetId(fmt.Sprintf("%v:%v:%v:%v:%v:%v:%v:%v", request["SecurityGroupId"], direction, permissionsMap["IpProtocol"], permissionsMap["PortRange"], permissionsMap["NicType"], cidrIp, permissionsMap["Policy"], permissionsMap["Priority"]))
	} else {
		d.SetId(fmt.Sprintf("%v:%v:%v:%v:%v:%v:%v:%v", request["SecurityGroupId"], direction, permissionsMap["IpProtocol"], permissionsMap["PortRange"], permissionsMap["NicType"], prefixListId, permissionsMap["Policy"], permissionsMap["Priority"]))
	}

	return resourceAliyunSecurityGroupRuleRead(d, meta)
}

func resourceAliyunSecurityGroupRuleRead(d *schema.ResourceData, meta interface{}) error {
	// A malformed ID (e.g. a wrong-format `terraform import` argument) must
	// fail with a readable error instead of panicking on parts[1] below.
	// Six-part IDs come from states written by legacy provider versions and
	// are completed with policy and priority below.
	parts := strings.Split(d.Id(), ":")
	if len(parts) != 8 && len(parts) != 6 {
		return errs.WrapError(fmt.Errorf("Invalid security group rule ID %s. Expected ID in format <security_group_id>:<type>:<ip_protocol>:<port_range>:<nic_type>:<cidr_ip>:<policy>:<priority>, e.g. sg-12345678:ingress:tcp:80/80:internet:10.0.0.0/8:accept:1. If the rule uses ipv6_cidr_ip, replace ':' with '_' in the IPv6 address", d.Id()))
	}
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	policy := parseSecurityRuleId(d, meta, 6)
	strPriority := parseSecurityRuleId(d, meta, 7)
	var priority int
	if policy == "" || strPriority == "" {
		policy = d.Get("policy").(string)
		priority = d.Get("priority").(int)
		d.SetId(d.Id() + ":" + policy + ":" + strconv.Itoa(priority))
	} else {
		prior, err := strconv.Atoi(strPriority)
		if err != nil {
			return errs.WrapError(err)
		}
		priority = prior
	}
	sgId := parts[0]
	direction := parts[1]

	// Wait for the rule to be visible: the rule list API may lag behind the
	// just-issued AuthorizeSecurityGroup call, especially in batch creation.
	var object ecs.Permission
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err := retry.Retry(10*time.Minute, func() *retry.RetryError {
		obj, err := ecsService.DescribeSecurityGroupRule(d.Id())
		if err != nil {
			// Only the not-found case is retried; other errors fail fast.
			if d.IsNewResource() && errs.NotFoundError(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		object = obj
		return nil
	})
	if err != nil {
		if errs.NotFoundError(err) && !d.IsNewResource() {
			// The full-tuple lookup above also matches policy and priority, so
			// a rule that drifted out of band on those attributes is missed and
			// looks "not found" here. Dropping such a rule from state outright
			// would make a default-refresh destroy succeed without ever
			// reaching Delete, leaving the still-effective rule behind. Confirm
			// by identity — ignoring the drifted attributes — before removing
			// the resource, and refresh state to the cloud tuple so a
			// subsequent destroy revokes the rule that is actually in effect.
			drifted, identityErr := ecsService.DescribeSecurityGroupRuleByIdentity(d.Id())
			if identityErr != nil {
				return errs.WrapError(identityErr)
			}
			if drifted == nil {
				log.Printf("[DEBUG] Resource alicloud_security_group_rule ecsService.DescribeSecurityGroupRule Failed!!! %s", err)
				d.SetId("")
				return nil
			}
			object = *drifted
			// Keep the ID in sync with the drifted tuple: Delete parses policy
			// and priority out of it, so a stale ID would revoke with the old
			// tuple and hit the not-exist path again.
			d.SetId(fmt.Sprintf("%v:%v:%v:%v:%v:%v:%v:%v", parts[0], parts[1], parts[2], parts[3], parts[4], parts[5], strings.ToLower(string(drifted.Policy)), drifted.Priority))
		} else {
			return errs.WrapError(err)
		}
	}

	d.Set("type", object.Direction)
	d.Set("ip_protocol", strings.ToLower(string(object.IpProtocol)))
	d.Set("nic_type", object.NicType)
	d.Set("policy", strings.ToLower(string(object.Policy)))
	d.Set("port_range", object.PortRange)
	d.Set("description", object.Description)
	d.Set("security_group_rule_id", object.SecurityGroupRuleId)

	if pri, err := strconv.Atoi(object.Priority); err != nil {
		return errs.WrapError(err)
	} else {
		d.Set("priority", pri)
	}
	d.Set("security_group_id", sgId)

	//support source and desc by type
	if direction == string(DirectionIngress) {
		d.Set("cidr_ip", object.SourceCidrIp)
		d.Set("ipv6_cidr_ip", object.Ipv6SourceCidrIp)
		d.Set("source_security_group_id", object.SourceGroupId)
		d.Set("source_group_owner_id", object.SourceGroupOwnerAccount)
		d.Set("prefix_list_id", object.SourcePrefixListId)
	} else {
		d.Set("cidr_ip", object.DestCidrIp)
		d.Set("ipv6_cidr_ip", object.Ipv6DestCidrIp)
		d.Set("source_security_group_id", object.DestGroupId)
		d.Set("source_group_owner_id", object.DestGroupOwnerAccount)
		d.Set("prefix_list_id", object.DestPrefixListId)
	}

	return nil
}

func resourceAliyunSecurityGroupRuleUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	policy := parseSecurityRuleId(d, meta, 6)
	strPriority := parseSecurityRuleId(d, meta, 7)
	var priority int
	if policy == "" || strPriority == "" {
		policy = d.Get("policy").(string)
		priority = d.Get("priority").(int)
		d.SetId(d.Id() + ":" + policy + ":" + strconv.Itoa(priority))
	} else {
		prior, err := strconv.Atoi(strPriority)
		if err != nil {
			return errs.WrapError(err)
		}
		priority = prior
	}

	request, err := buildAliyunSGRuleRequest(d, meta)
	if err != nil {
		return errs.WrapError(err)
	}

	direction := d.Get("type").(string)

	if direction == string(DirectionIngress) {
		request.ApiName = "ModifySecurityGroupRule"
	} else {
		request.ApiName = "ModifySecurityGroupEgressRule"
	}

	raw, err := client.EcsCommonRpc(request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}

	logs.AddDebug(request.GetActionName(), raw, request.Headers, request)

	return resourceAliyunSecurityGroupRuleRead(d, meta)
}

func deleteSecurityGroupRule(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	ruleType := d.Get("type").(string)
	request, err := buildAliyunSGRuleRequest(d, meta)
	if err != nil {
		return errs.WrapError(err)
	}

	if ruleType == string(DirectionIngress) {
		request.ApiName = "RevokeSecurityGroup"
	} else {
		request.ApiName = "RevokeSecurityGroupEgress"
	}

	_, err = client.EcsCommonRpc(request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// securityGroupRuleDeleteRetryTimeout bounds how long Delete keeps retrying a
// failing revoke, including while a rule with the same identity is confirmed to
// still be in effect. It is a variable so the white-box unit tests can exhaust
// the retry loop without waiting the production five minutes.
var securityGroupRuleDeleteRetryTimeout = 5 * time.Minute

func resourceAliyunSecurityGroupRuleDelete(d *schema.ResourceData, meta interface{}) error {
	policy := parseSecurityRuleId(d, meta, 6)
	strPriority := parseSecurityRuleId(d, meta, 7)
	var priority int
	if policy == "" || strPriority == "" {
		policy = d.Get("policy").(string)
		priority = d.Get("priority").(int)
		d.SetId(d.Id() + ":" + policy + ":" + strconv.Itoa(priority))
	} else {
		prior, err := strconv.Atoi(strPriority)
		if err != nil {
			return errs.WrapError(err)
		}
		priority = prior
	}

	err := retry.Retry(securityGroupRuleDeleteRetryTimeout, func() *retry.RetryError {
		err := deleteSecurityGroupRule(d, meta)
		if err != nil {
			// A "not exist" answer alone does not prove the rule is gone: the revoke
			// matches the full permission tuple, so the same code is returned when the
			// rule is still in effect with a drifted attribute (for example the priority
			// was modified out of band). Confirm the rule is really absent before
			// treating the revoke as successful.
			// Keep the codes inline: the breaking-change CI scans this literal to prove
			// retry codes are only ever added.
			if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"InvalidSecurityGroupId.NotFound", "InvalidSecurityGroupRule.RuleNotExist", "InvalidGroupAuthItem.NotFound"}) {
				// Call the big non-inlinable DescribeSecurityGroupRuleByIdentity
				// directly instead of a thin wrapper: an inlined wrapper escapes
				// the gomonkey patches the white-box unit tests place on the
				// lookup, so the real cloud call would run on the test's empty
				// client.
				ecsService := Service{meta.(*client.AliyunClient)}
				rule, verifyErr := ecsService.DescribeSecurityGroupRuleByIdentity(d.Id())
				if verifyErr != nil {
					// A failed lookup says nothing about the rule, keep retrying
					// rather than guessing the rule away.
					return retry.RetryableError(verifyErr)
				}
				if rule != nil {
					// The rule is confirmed to still be in effect with a tuple that no
					// longer matches: destroy must keep failing, not silently succeed.
					return retry.RetryableError(err)
				}
				// The rule is confirmed gone, e.g. revoked out of band between Read and
				// Delete: the destroy achieved the requested end state.
				return nil
			}
			return retry.RetryableError(err)
		}
		return nil
	})
	if err != nil {
		return errs.WrapError(err)
	}
	return nil
}

func buildAliyunSGRuleRequest(d *schema.ResourceData, meta interface{}) (*requests.CommonRequest, error) {
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	// Get product code from the built request
	ruleReq := ecs.CreateModifySecurityGroupRuleRequest()
	request, err := client.NewCommonRequest(ruleReq.GetProduct(), ruleReq.GetLocationServiceCode(), strings.ToUpper(string(helper.Https)), config.ApiVersion20140526)
	if err != nil {
		return request, errs.WrapError(err)
	}

	direction := d.Get("type").(string)

	portRange := d.Get("port_range").(string)
	request.QueryParams["PortRange"] = portRange

	if v, ok := d.GetOk("ip_protocol"); ok {
		request.QueryParams["IpProtocol"] = v.(string)
		if v.(string) == string(helper.Tcp) || v.(string) == string(helper.Udp) {
			if portRange == AllPortRange {
				return nil, fmt.Errorf("'tcp' and 'udp' can support port range: [1, 65535]. Please correct it and try again.")
			}
		} else if portRange != AllPortRange {
			return nil, fmt.Errorf("'icmp', 'gre' and 'all' only support port range '-1/-1'. Please correct it and try again.")
		}
	}

	if v, ok := d.GetOk("policy"); ok {
		request.QueryParams["Policy"] = v.(string)
	}

	if v, ok := d.GetOk("priority"); ok {
		request.QueryParams["Priority"] = strconv.Itoa(v.(int))
	}

	if v, ok := d.GetOk("cidr_ip"); ok {
		if direction == string(DirectionIngress) {
			request.QueryParams["SourceCidrIp"] = v.(string)
		} else {
			request.QueryParams["DestCidrIp"] = v.(string)
		}
	}
	if v, ok := d.GetOk("ipv6_cidr_ip"); ok {
		if direction == string(DirectionIngress) {
			request.QueryParams["Ipv6SourceCidrIp"] = v.(string)
		} else {
			request.QueryParams["Ipv6DestCidrIp"] = v.(string)
		}
	}
	if v, ok := d.GetOk("prefix_list_id"); ok {
		if direction == string(DirectionIngress) {
			request.QueryParams["SourcePrefixListId"] = v.(string)
		} else {
			request.QueryParams["DestPrefixListId"] = v.(string)
		}
	}

	var targetGroupId string
	if v, ok := d.GetOk("source_security_group_id"); ok {
		targetGroupId = v.(string)
		if direction == string(DirectionIngress) {
			request.QueryParams["SourceGroupId"] = targetGroupId
		} else {
			request.QueryParams["DestGroupId"] = targetGroupId
		}
	}

	if v, ok := d.GetOk("source_group_owner_account"); ok {
		if direction == string(DirectionIngress) {
			request.QueryParams["SourceGroupOwnerAccount"] = v.(string)
		} else {
			request.QueryParams["DestGroupOwnerAccount"] = v.(string)
		}
	}

	if v, ok := d.GetOk("source_group_owner_id"); ok {
		if direction == string(DirectionIngress) {
			request.QueryParams["SourceGroupOwnerId"] = v.(string)
		} else {
			request.QueryParams["DestGroupOwnerId"] = v.(string)
		}
	}

	sgId := d.Get("security_group_id").(string)

	group, err := ecsService.DescribeSecurityGroup(sgId)
	if err != nil {
		return nil, errs.WrapError(err)
	}

	if v, ok := d.GetOk("nic_type"); ok {
		if group.VpcId != "" || targetGroupId != "" {
			if GroupRuleNicType(v.(string)) != GroupRuleIntranet {
				return nil, fmt.Errorf("When security group in the vpc or authorizing permission for source/destination security group, " +
					"the nic_type must be 'intranet'.")
			}
		}
		request.QueryParams["NicType"] = v.(string)
	}

	request.QueryParams["SecurityGroupId"] = sgId
	request.QueryParams["Description"] = d.Get("description").(string)
	return request, nil
}

func parseSecurityRuleId(d *schema.ResourceData, meta interface{}, index int) (result string) {
	parts := strings.Split(d.Id(), ":")
	if index >= len(parts) {
		// Legacy IDs written by old provider versions have fewer parts; the
		// caller falls back to the values stored in the state.
		return ""
	}
	return parts[index]
}

// validateSecurityGroupRuleCidrIp rejects values AuthorizeSecurityGroup and
// AuthorizeSecurityGroupEgress would accept but later fail to read back, such
// as comma separated CIDR lists.
//
// An empty string is accepted so that a configuration which sets the optional
// attribute to "" keeps working: d.GetOk already treats "" as unset, so such a
// rule takes another source attribute or fails at apply time exactly as it did
// before this validation existed.
func validateSecurityGroupRuleCidrIp(v interface{}, k string) (ws []string, errors []error) {
	value, _ := v.(string)
	if value == "" {
		return nil, nil
	}
	if len(strings.Fields(strings.ReplaceAll(value, ",", " "))) > 1 {
		return nil, []error{fmt.Errorf("%q must be a single IPv4 address or CIDR block, but got %q; multiple CIDRs are not supported in one security group rule, define one alicloud_security_group_rule resource per CIDR", k, value)}
	}
	if ip := net.ParseIP(value); ip != nil {
		if ip.To4() != nil && !strings.Contains(value, ":") {
			return nil, nil
		}
		return nil, []error{fmt.Errorf("%q must be an IPv4 address or CIDR block, got IPv6 address %q; use \"ipv6_cidr_ip\" for IPv6 rules", k, value)}
	}
	if _, _, err := net.ParseCIDR(value); err == nil {
		if !strings.Contains(value, ":") {
			return nil, nil
		}
		return nil, []error{fmt.Errorf("%q must be an IPv4 address or CIDR block, got IPv6 CIDR block %q; use \"ipv6_cidr_ip\" for IPv6 rules", k, value)}
	}
	return nil, []error{fmt.Errorf("%q must be a valid IPv4 address or CIDR block (for example \"0.0.0.0/0\"), got %q", k, value)}
}
