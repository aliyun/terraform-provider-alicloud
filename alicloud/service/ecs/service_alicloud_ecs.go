package ecs

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	tferrs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	tftags "github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (s *Service) JudgeRegionValidation(key, region string) error {
	request := ecs.CreateDescribeRegionsRequest()
	request.RegionId = s.client.RegionId
	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeRegionsResponse())
	if err != nil {
		return fmt.Errorf("DescribeRegions got an error: %#v", err)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	resp, _ := raw.(*ecs.DescribeRegionsResponse)
	if resp == nil || len(resp.Regions.Region) < 1 {
		return tferrs.GetNotFoundErrorFromString("There is no any available region.")
	}

	var rs []string
	for _, v := range resp.Regions.Region {
		if v.RegionId == region {
			return nil
		}
		rs = append(rs, v.RegionId)
	}
	return fmt.Errorf("'%s' is invalid. Expected on %v.", key, strings.Join(rs, ", "))
}

// DescribeZone validate zoneId is valid in region
func (s *Service) DescribeZone(id string) (zone map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeZones"
	request := map[string]interface{}{
		"RegionId": s.client.RegionId,
	}
	response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
	if err != nil {
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		return zone, err
	}
	logs.AddDebug(action, response, request)
	v, err := jsonpath.Get("$.Zones.Zone", response)
	if err != nil {
		return zone, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$", response)
	}

	if len(v.([]interface{})) < 1 {
		return zone, tferrs.WrapError(tferrs.Error("There is no any availability zone in region %s.", s.client.RegionId))
	}

	zoneIds := []string{}
	for _, z := range v.([]interface{}) {
		tmp := z.(map[string]interface{})
		if tmp["ZoneId"].(string) == id {
			return tmp, nil
		}
		zoneIds = append(zoneIds, tmp["ZoneId"].(string))
	}
	return zone, tferrs.WrapError(tferrs.Error("availability_zone %s not exists in region %s, all zones are %s", id, s.client.RegionId, zoneIds))
}

func (s *Service) DescribeZones(d *schema.ResourceData) (zones []ecs.Zone, err error) {
	request := ecs.CreateDescribeZonesRequest()
	request.RegionId = s.client.RegionId
	request.InstanceChargeType = d.Get("instance_charge_type").(string)
	request.SpotStrategy = d.Get("spot_strategy").(string)
	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeZonesResponse())
	if err != nil {
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, "alicloud_instance_type_families", request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
		return
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	response, _ := raw.(*ecs.DescribeZonesResponse)
	if len(response.Zones.Zone) < 1 {
		return zones, tferrs.WrapError(tferrs.Error("There is no any availability zone in region %s.", s.client.RegionId))
	}
	if v, ok := d.GetOk("zone_id"); ok {
		zoneIds := []string{}
		for _, z := range response.Zones.Zone {
			if z.ZoneId == v.(string) {
				return []ecs.Zone{z}, nil
			}
			zoneIds = append(zoneIds, z.ZoneId)
		}
		return zones, tferrs.WrapError(tferrs.Error("availability_zone %s not exists in region %s, all zones are %s", v.(string), s.client.RegionId, zoneIds))
	} else {
		return response.Zones.Zone, nil
	}
}

// defaultInstanceAdditionalAttributes is the union of the attribute sets the
// resource Read chain used to hardcode in DescribeInstance and DescribeEcsInstance.
var defaultInstanceAdditionalAttributes = []string{"META_OPTIONS", "NETWORK_PRIMARY_ENI_IP", "LOGIN_AS_NON_ROOT", "DISK_HIGH_DENSITY_MODE", "CPU_OPTIONS_TOPOLOGY_TYPE"}

// unionInstanceAdditionalAttributes merges user-configured attributes into the
// default set, dropping duplicates. DescribeInstances accepts at most 10
// AdditionalAttributes items.
func unionInstanceAdditionalAttributes(additionalAttributes []string) []string {
	merged := make([]string, 0, len(defaultInstanceAdditionalAttributes)+len(additionalAttributes))
	merged = append(merged, defaultInstanceAdditionalAttributes...)
	for _, v := range additionalAttributes {
		exists := slices.Contains(merged, v)
		if !exists {
			merged = append(merged, v)
		}
	}
	return merged
}

// Variadic because the common test machinery invokes this method reflectively with only the instance ID.
func (s *Service) DescribeInstance(id string, additionalAttributes ...string) (instance ecs.Instance, err error) {
	request := ecs.CreateDescribeInstancesRequest()
	request.RegionId = s.client.RegionId
	request.InstanceIds = convert.ConvertListToJsonString([]interface{}{id})
	additionalAttributes = unionInstanceAdditionalAttributes(additionalAttributes)
	request.AdditionalAttributes = &additionalAttributes

	var response *ecs.DescribeInstancesResponse
	wait := helper.IncrementalWait(1*time.Second, 1*time.Second)
	err = retry.Retry(10*time.Minute, func() *retry.RetryError {
		raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeInstancesResponse())
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)

			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		response, _ = raw.(*ecs.DescribeInstancesResponse)
		return nil
	})

	if err != nil {
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
		return
	}
	if len(response.Instances.Instance) < 1 {
		return instance, tferrs.WrapErrorf(tferrs.NotFoundErr("Instance", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, response.RequestId)
	}

	return response.Instances.Instance[0], nil
}

func (s *Service) DescribeInstanceAttribute(id string) (instance map[string]interface{}, err error) {
	action := "DescribeInstanceAttribute"
	request := map[string]interface{}{
		"InstanceId": id,
		"RegionId":   s.client.RegionId,
	}
	response, err := s.client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
	if err != nil {
		return instance, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	if response["InstanceId"] != id {
		return instance, tferrs.WrapErrorf(tferrs.NotFoundErr("Instance", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, response["RequestId"])
	}

	return response, nil
}

func (s *Service) DescribeInstanceSystemDisk(instanceId, rg, diskId string) (disk ecs.Disk, err error) {
	request := ecs.CreateDescribeDisksRequest()
	if diskId != "" {
		request.DiskIds = convert.ConvertListToJsonString([]interface{}{diskId})
	} else {
		request.InstanceId = instanceId
		request.DiskType = string(DiskTypeSystem)
		// resource_group_id may cause failure to query the system disk of the instance, because the newly created instance may fail to query through the resource_group_id parameter, so temporarily remove this parameter.
		if rg != "" {
			request.ResourceGroupId = rg
		}
	}
	request.RegionId = s.client.RegionId
	var response *ecs.DescribeDisksResponse
	wait := helper.IncrementalWait(1*time.Second, 1*time.Second)
	err = retry.Retry(10*time.Minute, func() *retry.RetryError {
		raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeDisksResponse())
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)

			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		response, _ = raw.(*ecs.DescribeDisksResponse)
		return nil
	})
	if err != nil {
		return disk, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, instanceId, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
	}
	if len(response.Disks.Disk) < 1 {
		return disk, tferrs.WrapErrorf(tferrs.NotFoundErr("Instance", instanceId+" system disk"), tferrs.NotFoundWithResponse, response)
	}
	return response.Disks.Disk[0], nil
}

// ResourceAvailable check resource available for zone
func (s *Service) ResourceAvailable(zone ecs.Zone, resourceType ResourceType) error {
	for _, res := range zone.AvailableResourceCreation.ResourceTypes {
		if res == string(resourceType) {
			return nil
		}
	}
	return tferrs.WrapError(tferrs.Error("%s is not available in %s zone of %s region", resourceType, zone.ZoneId, s.client.Region))
}

func (s *Service) DiskAvailable(zone map[string]interface{}, diskCategory DiskCategory) error {
	for _, disk := range zone["AvailableDiskCategories"].(map[string]interface{})["DiskCategories"].([]interface{}) {
		if disk.(string) == string(diskCategory) {
			return nil
		}
	}
	return tferrs.WrapError(tferrs.Error("%s is not available in %s zone of %s region", diskCategory, zone["ZoneId"], s.client.Region))
}

// ModifyInstanceSecurityGroups replaces the whole security group set of the
// instance in one atomic ModifyInstanceAttribute call. Unlike the legacy
// JoinSecurityGroups/LeaveSecurityGroups incremental updates, the whole-set
// replacement also supports switching the instance between normal and
// enterprise security groups, and the instance never stays in a half-updated
// group set when the target list changes. It is only used for VPC instances:
// ModifyInstanceAttribute rejects classic-network instances
// (InvalidNetworkType.NotSupported), which keep the legacy incremental path.
func (s *Service) ModifyInstanceSecurityGroups(instanceId string, securityGroupIds []string, timeout time.Duration) error {
	if len(securityGroupIds) == 0 {
		return tferrs.WrapError(tferrs.Error("the instance %s must join at least one security group", instanceId))
	}
	if timeout <= 0 {
		// RetryWithPolicy only derives a deadline context for timeout > 0,
		// while DefaultWritePolicy retries throttling errors without bound;
		// a zero timeout (nil timeouts config or an explicit zero) would
		// therefore retry forever. Fall back to a bounded budget.
		timeout = 5 * time.Minute
	}
	action := "ModifyInstanceAttribute"
	request := map[string]interface{}{
		"RegionId":         s.client.RegionId,
		"InstanceId":       instanceId,
		"SecurityGroupIds": securityGroupIds,
	}
	// autoRetry=false keeps helper.RetryWithPolicy the single retry owner. The
	// write is idempotent (it resets the whole security group set to the same
	// target list), so DefaultWritePolicy applies: unbounded throttling retries,
	// transient infra errors up to 3, generic 500s at most 1. Instance-status
	// conflicts (IncorrectInstanceStatus, InvalidOperation.InvalidEcsState) are
	// contract rejections, not transient failures, so they surface immediately
	// instead of being retried without a bound.
	response, err := helper.RetryWithPolicy(context.Background(), timeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return s.client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, instanceId, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

func (s *Service) JoinSecurityGroups(instanceId string, securityGroupIds []string) error {
	request := ecs.CreateJoinSecurityGroupRequest()
	request.InstanceId = instanceId
	request.RegionId = s.client.RegionId
	for _, sid := range securityGroupIds {
		request.SecurityGroupId = sid
		raw, err := s.client.EcsSdkRpc(request, ecs.CreateJoinSecurityGroupResponse())
		// InvalidInstanceId.AlreadyExists means the instance already joined
		// this group, which is the desired end state; any other error is a
		// real failure and must abort the apply instead of being swallowed.
		if err != nil && !tferrs.IsExpectedErrors(err, []string{"InvalidInstanceId.AlreadyExists"}) {
			return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, instanceId, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}

	return nil
}

func (s *Service) LeaveSecurityGroups(instanceId string, securityGroupIds []string) error {
	request := ecs.CreateLeaveSecurityGroupRequest()
	request.InstanceId = instanceId
	request.RegionId = s.client.RegionId
	for _, sid := range securityGroupIds {
		request.SecurityGroupId = sid
		raw, err := s.client.EcsSdkRpc(request, ecs.CreateLeaveSecurityGroupResponse())
		// InvalidSecurityGroupId.NotFound means the group is already gone,
		// which is the desired end state; any other error (e.g. leaving the
		// last group, InvalidOperation.AtLeastInOneGroup) is a real failure
		// and must abort the apply instead of being swallowed.
		if err != nil && !tferrs.IsExpectedErrors(err, []string{"InvalidSecurityGroupId.NotFound"}) {
			return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, instanceId, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}

	return nil
}

func (s *Service) DescribeSecurityGroup(id string) (group ecs.DescribeSecurityGroupAttributeResponse, err error) {
	request := ecs.CreateDescribeSecurityGroupAttributeRequest()
	request.SecurityGroupId = id
	request.RegionId = s.client.RegionId

	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeSecurityGroupAttributeResponse())
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"InvalidSecurityGroupId.NotFound"}) {
			err = tferrs.WrapErrorf(err, tferrs.NotFoundMsg, tferrs.AlibabaCloudSdkGoERROR)
		}
		return
	}

	response, _ := raw.(*ecs.DescribeSecurityGroupAttributeResponse)
	if response.SecurityGroupId != id {
		err = tferrs.WrapErrorf(tferrs.NotFoundErr("Security Group", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, response.RequestId)
		return
	}

	return *response, nil
}

func (s *Service) DescribeSecurityGroupAttribute(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeSecurityGroupAttribute"
	request := map[string]interface{}{
		"RegionId":        s.client.RegionId,
		"SecurityGroupId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"InvalidSecurityGroupId.NotFound"}) {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS:SecurityGroup", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$", response)
	}
	if v.(map[string]interface{})["SecurityGroupId"] != id {
		err = tferrs.WrapErrorf(tferrs.NotFoundErr("Security Group", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		return
	}
	object = v.(map[string]interface{})
	return object, nil
}

func (s *Service) DescribeSecurityGroupRule(id string) (rule ecs.Permission, err error) {
	parts, err := helper.ParseResourceId(id, 8)
	if err != nil {
		return rule, tferrs.WrapError(err)
	}

	groupId, direction, ipProtocol, portRange, nicType, cidrIp, policy := parts[0], parts[1], parts[2], parts[3], parts[4], parts[5], parts[6]
	cidrIp, err = helper.CompressIPv6OrCIDR(strings.Replace(cidrIp, "_", ":", -1))
	if err != nil {
		return rule, tferrs.WrapError(err)
	}

	priority, err := strconv.Atoi(parts[7])
	if err != nil {
		return rule, tferrs.WrapError(err)
	}

	request := ecs.CreateDescribeSecurityGroupAttributeRequest()
	request.RegionId = s.client.RegionId
	request.SecurityGroupId = groupId
	request.Direction = direction
	request.NicType = nicType
	// Fetch a full page at a time and follow NextToken so that rules beyond
	// the first page are still visible for matching.
	request.MaxResults = requests.NewInteger(1000)

	permissions := make([]ecs.Permission, 0)
	var response *ecs.DescribeSecurityGroupAttributeResponse
	for {
		var raw interface{}
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			raw, err = s.client.EcsSdkRpc(request, ecs.CreateDescribeSecurityGroupAttributeResponse())
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

		response, _ = raw.(*ecs.DescribeSecurityGroupAttributeResponse)

		if err != nil {
			if tferrs.IsExpectedErrors(err, []string{"InvalidSecurityGroupId.NotFound"}) {
				requestID := ""
				if response != nil {
					requestID = response.RequestId
				}
				return rule, tferrs.WrapErrorf(tferrs.NotFoundErr("SecurityGroup:Rule", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, requestID)
			}
			return rule, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
		}

		if response == nil {
			return rule, tferrs.GetNotFoundErrorFromString(tferrs.GetNotFoundMessage("Security Group", groupId))
		}

		permissions = append(permissions, response.Permissions.Permission...)

		if response.NextToken == "" {
			break
		}
		request.NextToken = response.NextToken
	}

	for _, ru := range permissions {
		if strings.ToLower(string(ru.IpProtocol)) == ipProtocol && ru.PortRange == portRange {

			var cidr string
			var prefixListId string
			if direction == string(DirectionIngress) {
				if cidr = ru.SourceCidrIp; cidr == "" {
					cidr = ru.SourceGroupId
				}
				if cidr == "" {
					cidr = ru.Ipv6SourceCidrIp
				}
				prefixListId = ru.SourcePrefixListId
			}

			if direction == string(DirectionEgress) {
				if cidr = ru.DestCidrIp; cidr == "" {
					cidr = ru.DestGroupId
				}
				if cidr == "" {
					cidr = ru.Ipv6DestCidrIp
				}
				prefixListId = ru.DestPrefixListId
			}

			if (cidr == cidrIp || prefixListId == cidrIp) && strings.ToLower(string(ru.Policy)) == policy && ru.Priority == strconv.Itoa(priority) {
				return ru, nil
			}
		}
	}

	return rule, tferrs.WrapErrorf(tferrs.NotFoundErr("Security Group Rule", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, response.RequestId)

}

// DescribeSecurityGroupRuleByIdentity looks up the rule sharing the given rule
// ID's identity — security group, direction, IP protocol, port range, NIC type
// and source/destination — and returns the rule as it is currently in effect,
// deliberately ignoring the mutable policy and priority attributes. It returns
// a nil rule when no matching rule exists. RevokeSecurityGroup answers "rule
// not exist" both when the rule was already deleted out of band and when the
// rule is still in effect but the revoke tuple no longer matches it (for
// example the priority was modified out of band); the full-tuple
// DescribeSecurityGroupRule misses such drifted rules, so the destroy path and
// Read's not-found fallback confirm through this method before concluding the
// rule is gone.
//
// A missing security group is reported as "no matching rule": no rule can
// remain in effect in it. Unlike DescribeSecurityGroupRule this method does
// not retry internally; transient errors are returned to the caller, which
// drives it inside its own bounded retry loop.
func (s *Service) DescribeSecurityGroupRuleByIdentity(id string) (rule *ecs.Permission, err error) {
	parts, err := helper.ParseResourceId(id, 8)
	if err != nil {
		return nil, tferrs.WrapError(err)
	}

	groupId, direction, ipProtocol, portRange, nicType, cidrIp := parts[0], parts[1], parts[2], parts[3], parts[4], parts[5]
	cidrIp, err = helper.CompressIPv6OrCIDR(strings.Replace(cidrIp, "_", ":", -1))
	if err != nil {
		return nil, tferrs.WrapError(err)
	}

	request := ecs.CreateDescribeSecurityGroupAttributeRequest()
	request.RegionId = s.client.RegionId
	request.SecurityGroupId = groupId
	request.Direction = direction
	request.NicType = nicType
	// Fetch a full page at a time and follow NextToken so that rules beyond
	// the first page are still visible for matching.
	request.MaxResults = requests.NewInteger(1000)

	permissions := make([]ecs.Permission, 0)
	for {
		var raw interface{}
		raw, err = s.client.WithEcsClient(func(ecsClient *ecs.Client) (interface{}, error) {
			return ecsClient.DescribeSecurityGroupAttribute(request)
		})
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		response, _ := raw.(*ecs.DescribeSecurityGroupAttributeResponse)
		if err != nil {
			if tferrs.IsExpectedErrors(err, []string{"InvalidSecurityGroupId.NotFound"}) {
				// The security group is gone, so no rule can remain in effect.
				return nil, nil
			}
			return nil, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
		}
		if response == nil {
			return nil, tferrs.GetNotFoundErrorFromString(tferrs.GetNotFoundMessage("Security Group", groupId))
		}

		permissions = append(permissions, response.Permissions.Permission...)

		if response.NextToken == "" {
			break
		}
		request.NextToken = response.NextToken
	}

	for i := range permissions {
		ru := permissions[i]
		if strings.ToLower(string(ru.IpProtocol)) != ipProtocol || ru.PortRange != portRange {
			continue
		}

		var cidr string
		var prefixListId string
		if direction == string(DirectionIngress) {
			if cidr = ru.SourceCidrIp; cidr == "" {
				cidr = ru.SourceGroupId
			}
			if cidr == "" {
				cidr = ru.Ipv6SourceCidrIp
			}
			prefixListId = ru.SourcePrefixListId
		}

		if direction == string(DirectionEgress) {
			if cidr = ru.DestCidrIp; cidr == "" {
				cidr = ru.DestGroupId
			}
			if cidr == "" {
				cidr = ru.Ipv6DestCidrIp
			}
			prefixListId = ru.DestPrefixListId
		}

		if cidr == cidrIp || prefixListId == cidrIp {
			return &permissions[i], nil
		}
	}

	return nil, nil
}

func (s *Service) DescribeAvailableResources(d *schema.ResourceData, meta interface{}, destination DestinationResource) (zoneId string, validZones []ecs.AvailableZone, requestId string, err error) {
	client := meta.(*client.AliyunClient)
	// Before creating resources, check input parameters validity according available zone.
	// If availability zone is nil, it will return all of supported resources in the current.
	request := ecs.CreateDescribeAvailableResourceRequest()
	request.RegionId = s.client.RegionId
	request.DestinationResource = string(destination)
	if destination == InstanceTypeResource {
		if v, ok := d.GetOk("cpu_core_count"); ok && v.(int) > 0 {
			request.Cores = requests.NewInteger(v.(int))
		}
		if v, ok := d.GetOk("memory_size"); ok && v.(float64) > 0 {
			request.Memory = requests.NewFloat(v.(float64))
		}
	}
	request.IoOptimized = string(IOOptimized)

	if v, ok := d.GetOk("availability_zone"); ok && strings.TrimSpace(v.(string)) != "" {
		zoneId = strings.TrimSpace(v.(string))
	} else if v, ok := d.GetOk("vswitch_id"); ok && strings.TrimSpace(v.(string)) != "" {
		vpcService := VpcService{s.client}
		if vsw, err := vpcService.DescribeVSwitch(strings.TrimSpace(v.(string))); err == nil {
			zoneId = vsw.ZoneId
		}
	}

	if v, ok := d.GetOk("instance_charge_type"); ok && strings.TrimSpace(v.(string)) != "" {
		request.InstanceChargeType = strings.TrimSpace(v.(string))
	}

	if v, ok := d.GetOk("spot_strategy"); ok && strings.TrimSpace(v.(string)) != "" {
		request.SpotStrategy = strings.TrimSpace(v.(string))
	}

	if v, ok := d.GetOk("network_type"); ok && strings.TrimSpace(v.(string)) != "" {
		request.NetworkCategory = strings.TrimSpace(v.(string))
	}

	if v, ok := d.GetOk("is_outdated"); ok && v.(bool) == true {
		request.IoOptimized = string(NoneOptimized)
	}
	if v, ok := d.GetOk("system_disk_category"); ok && strings.TrimSpace(v.(string)) != "" {
		request.SystemDiskCategory = strings.TrimSpace(v.(string))
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	var response *ecs.DescribeAvailableResourceResponse
	if err := retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeAvailableResourceResponse())
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		response, _ = raw.(*ecs.DescribeAvailableResourceResponse)
		return nil
	}); err != nil {
		return "", nil, "", tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, d.Id(), request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
	}
	requestId = response.RequestId

	if len(response.AvailableZones.AvailableZone) < 1 {
		err = tferrs.WrapError(tferrs.Error("There are no available zones in the API DescribeAvailableResource response: %#v.", response))
		return
	}

	valid := false
	soldout := false
	var expectedZones []string
	for _, zone := range response.AvailableZones.AvailableZone {
		if zone.Status == string(SoldOut) {
			if zone.ZoneId == zoneId {
				soldout = true
			}
			continue
		}
		if zoneId != "" && zone.ZoneId == zoneId {
			valid = true
			validZones = append(make([]ecs.AvailableZone, 1), zone)
			break
		}
		expectedZones = append(expectedZones, zone.ZoneId)
		validZones = append(validZones, zone)
	}
	if zoneId != "" {
		if !valid {
			err = tferrs.WrapError(tferrs.Error("Availability zone %s status is not available in the region %s. Expected availability zones: %s. \nDescribeAvailableResource response: %#v.",
				zoneId, client.RegionId, strings.Join(expectedZones, ", "), response))
			return
		}
		if soldout {
			err = tferrs.WrapError(tferrs.Error("Availability zone %s status is sold out in the region %s. Expected availability zones: %s. \nDescribeAvailableResource response: %#v.",
				zoneId, client.RegionId, strings.Join(expectedZones, ", "), response))
			return
		}
	}

	if len(validZones) <= 0 {
		err = tferrs.WrapError(tferrs.Error("There is no availability resources in the region %s. Please choose another region. \nDescribeAvailableResource response: %#v.", client.RegionId, response))
		return
	}

	return
}

func (s *Service) InstanceTypeValidation(targetType, zoneId string, validZones []ecs.AvailableZone) error {

	mapInstanceTypeToZones := make(map[string]string)
	var expectedInstanceTypes []string
	for _, zone := range validZones {
		if zoneId != "" && zoneId != zone.ZoneId {
			continue
		}
		for _, r := range zone.AvailableResources.AvailableResource {
			if r.Type == string(InstanceTypeResource) {
				for _, t := range r.SupportedResources.SupportedResource {
					if t.Status == string(SoldOut) {
						continue
					}
					if targetType == t.Value {
						return nil
					}

					if _, ok := mapInstanceTypeToZones[t.Value]; !ok {
						expectedInstanceTypes = append(expectedInstanceTypes, t.Value)
						mapInstanceTypeToZones[t.Value] = t.Value
					}
				}
			}
		}
	}
	if zoneId != "" {
		return tferrs.WrapError(tferrs.Error("The instance type %s is solded out or is not supported in the zone %s. Expected instance types: %s", targetType, zoneId, strings.Join(expectedInstanceTypes, ", ")))
	}
	return tferrs.WrapError(tferrs.Error("The instance type %s is solded out or is not supported in the region %s. Expected instance types: %s", targetType, s.client.RegionId, strings.Join(expectedInstanceTypes, ", ")))
}

func (s *Service) QueryInstancesWithKeyPair(instanceIdsStr, keyPair string) (instanceIds []string, err error) {
	action := "DescribeInstances"
	var response map[string]interface{}
	client := s.client
	request := make(map[string]interface{})
	request["RegionId"] = s.client.RegionId
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	request["InstanceIds"] = instanceIdsStr
	request["KeyPairName"] = keyPair
	for {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, keyPair, action, tferrs.AlibabaCloudSdkGoERROR)
			return
		}
		logs.AddDebug(action, response, request)

		v, err := jsonpath.Get("$.Instances.Instance", response)
		if err != nil {
			return instanceIds, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, keyPair, "$.Instances.Instance", response)
		}
		if len(v.([]interface{})) > 0 {
			for _, inst := range v.([]interface{}) {
				instanceIds = append(instanceIds, inst.(map[string]interface{})["InstanceId"].(string))
			}
		}
		if len(v.([]interface{})) < request["PageNumber"].(int) {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	return
}

func (s *Service) DescribeKeyPair(id string) (keyPair ecs.KeyPair, err error) {
	request := ecs.CreateDescribeKeyPairsRequest()
	request.RegionId = s.client.RegionId
	request.KeyPairName = id
	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeKeyPairsResponse())
	if err != nil {
		return keyPair, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	object, _ := raw.(*ecs.DescribeKeyPairsResponse)
	if len(object.KeyPairs.KeyPair) < 1 || object.KeyPairs.KeyPair[0].KeyPairName != id {
		return keyPair, tferrs.WrapErrorf(tferrs.NotFoundErr("KeyPair", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, object.RequestId)
	}
	return object.KeyPairs.KeyPair[0], nil

}

func (s *Service) DescribeEcsKeyPairAttachment(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	action := "DescribeInstances"

	client := s.client

	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		err = tferrs.WrapError(err)
		return
	}

	request := map[string]interface{}{
		"RegionId":    s.client.RegionId,
		"KeyPairName": parts[0],
		"InstanceIds": parts[1],
		"MaxResults":  helper.PageSizeLarge,
	}

	idExist := false
	instanceIds := make([]interface{}, 0)
	for {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(1*time.Minute, func() *retry.RetryError {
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
			return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		}

		resp, err := jsonpath.Get("$.Instances.Instance", response)
		if err != nil {
			return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Instances.Instance", response)
		}

		if v, ok := resp.([]interface{}); !ok || len(v) < 1 {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("Ecs:KeyPairAttachment", id), tferrs.NotFoundWithResponse, response)
		}

		for _, v := range resp.([]interface{}) {
			if fmt.Sprint(v.(map[string]interface{})["KeyPairName"]) == parts[0] {
				instanceIds = append(instanceIds, v.(map[string]interface{})["InstanceId"])
				object = v.(map[string]interface{})
			}
		}

		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}

	ids, err := convert.ConvertJsonStringToList(parts[1])
	if err != nil {
		err = tferrs.WrapError(err)
		return
	}

	if helper.IsSlicesValuesEqual(instanceIds, ids) {
		idExist = true
		return object, nil
	}

	if !idExist {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("Ecs:KeyPairAttachment", id), tferrs.NotFoundWithResponse, response)
	}

	return object, nil
}

func (s *Service) DescribeEcsDiskAttachment(id string) (disk map[string]interface{}, err error) {
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return disk, tferrs.WrapError(err)
	}
	disk, err = s.DescribeEcsDisk(parts[0])
	if err != nil {
		return disk, tferrs.WrapError(err)
	}

	if disk["InstanceId"] != parts[1] && disk["Status"] != string(InUse) {
		err = tferrs.WrapErrorf(tferrs.NotFoundErr("EcsDiskAttachment", id), tferrs.NotFoundMsg, tferrs.ProviderERROR)
	}
	return
}

func (s *Service) DescribeDisksByType(instanceId string, diskType DiskType) (disk []ecs.Disk, err error) {
	request := ecs.CreateDescribeDisksRequest()
	request.RegionId = s.client.RegionId
	if instanceId != "" {
		request.InstanceId = instanceId
	}
	request.DiskType = string(diskType)

	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeDisksResponse())
	if err != nil {
		return
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	resp, _ := raw.(*ecs.DescribeDisksResponse)
	if resp == nil {
		return
	}
	return resp.Disks.Disk, nil
}

func (s *Service) DescribeTags(resourceId string, resourceType tftags.TagResourceType) (tags []ecs.Tag, err error) {
	request := ecs.CreateDescribeTagsRequest()
	request.RegionId = s.client.RegionId
	request.ResourceType = string(resourceType)
	request.ResourceId = resourceId
	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeTagsResponse())
	if err != nil {
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, resourceId, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
		return
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	response, _ := raw.(*ecs.DescribeTagsResponse)
	if len(response.Tags.Tag) < 1 {
		err = tferrs.WrapErrorf(tferrs.NotFoundErr("Tags", resourceId), tferrs.NotFoundMsg, tferrs.ProviderERROR)
		return
	}

	return response.Tags.Tag, nil
}

func (s *Service) DescribeImageById(id string) (image ecs.Image, err error) {
	request := ecs.CreateDescribeImagesRequest()
	request.RegionId = s.client.RegionId
	request.ImageId = id
	request.Status = fmt.Sprintf("%s,%s,%s,%s,%s", "Creating", "Waiting", "Available", "UnAvailable", "CreateFailed")
	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeImagesResponse())
	if err != nil {
		return
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	resp, _ := raw.(*ecs.DescribeImagesResponse)
	if resp == nil || len(resp.Images.Image) < 1 {
		return image, tferrs.GetNotFoundErrorFromString(tferrs.GetNotFoundMessage("Image", id))
	}
	return resp.Images.Image[0], nil
}

func (s *Service) deleteImage(d *schema.ResourceData) error {

	object, err := s.DescribeImageById(d.Id())
	if err != nil {
		if tferrs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return tferrs.WrapError(err)
	}
	request := ecs.CreateDeleteImageRequest()

	if force, ok := d.GetOk("force"); ok {
		request.Force = requests.NewBoolean(force.(bool))
	}
	request.RegionId = s.client.RegionId
	request.ImageId = object.ImageId

	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDeleteImageResponse())

	if err != nil {
		return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, d.Id(), request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutCreate), 3*time.Second, s.ImageStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return tferrs.WrapErrorf(err, tferrs.IdMsg, d.Id())
	}

	if v, ok := d.GetOk("delete_auto_snapshot"); ok && v.(bool) {
		errs := map[string]error{}

		for _, item := range object.DiskDeviceMappings.DiskDeviceMapping {
			if item.SnapshotId == "" {
				continue
			}
			request := ecs.CreateDeleteSnapshotRequest()
			request.RegionId = s.client.RegionId
			request.SnapshotId = item.SnapshotId
			request.Force = requests.NewBoolean(true)
			raw, err := s.client.EcsSdkRpc(request, ecs.CreateDeleteSnapshotResponse())
			if err != nil {
				errs[item.SnapshotId] = err
			}
			logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		}
		if len(errs) > 0 {
			errParts := []string{"Errors while deleting associated snapshots:"}
			for snapshotId, err := range errs {
				errParts = append(errParts, fmt.Sprintf("%s: %s", snapshotId, err))
			}
			errParts = append(errParts, "These are no longer managed by Terraform and must be deleted manually.")
			return tferrs.WrapError(fmt.Errorf("%v", strings.Join(errParts, "\n")))
		}
	}

	return nil
}

func (s *Service) updateImage(d *schema.ResourceData) error {

	d.Partial(true)

	err := tftags.SetTags(s.client, tftags.TagResourceImage, d)
	if err != nil {
		return tferrs.WrapError(err)
	}

	request := ecs.CreateModifyImageAttributeRequest()
	request.RegionId = s.client.RegionId
	request.ImageId = d.Id()

	if d.HasChange("description") || d.HasChange("name") || d.HasChange("image_name") || d.HasChange("features") {
		if description, ok := d.GetOk("description"); ok {
			request.Description = description.(string)
		}
		if imageName, ok := d.GetOk("image_name"); ok {
			request.ImageName = imageName.(string)
		} else {
			if imageName, ok := d.GetOk("name"); ok {
				request.ImageName = imageName.(string)
			}
		}
		if nvmeSupport, ok := d.GetOk("features.0.nvme_support"); ok {
			request.Features.NvmeSupport = nvmeSupport.(string)
		}
		raw, err := s.client.EcsSdkRpc(request, ecs.CreateModifyImageAttributeResponse())
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

		if err != nil {
			return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, d.Id(), request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
		}
	}

	d.Partial(false)
	return nil
}

func (s *Service) DescribeNetworkInterface(id string) (networkInterface ecs.NetworkInterfaceSet, err error) {
	request := ecs.CreateDescribeNetworkInterfacesRequest()
	request.RegionId = s.client.RegionId
	eniIds := []string{id}
	request.NetworkInterfaceId = &eniIds
	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeNetworkInterfacesResponse())
	if err != nil {
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
		return
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	response := raw.(*ecs.DescribeNetworkInterfacesResponse)
	if len(response.NetworkInterfaceSets.NetworkInterfaceSet) < 1 ||
		response.NetworkInterfaceSets.NetworkInterfaceSet[0].NetworkInterfaceId != id {
		err = tferrs.WrapErrorf(tferrs.NotFoundErr("NetworkInterface", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, response.RequestId)
		return
	}

	return response.NetworkInterfaceSets.NetworkInterfaceSet[0], nil
}

func (s *Service) DescribeEcsNetworkInterfaceAttachment(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	action := "DescribeNetworkInterfaces"

	client := s.client

	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return nil, tferrs.WrapError(err)
	}

	request := map[string]interface{}{
		"RegionId":           s.client.RegionId,
		"NetworkInterfaceId": []string{parts[0]},
		"MaxResults":         helper.PageSizeXLarge,
	}

	idExist := false
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
			if tferrs.IsExpectedErrors(err, []string{"InvalidEcsId.NotFound", "InvalidEniId.NotFound", "InvalidSecurityGroupId.NotFound", "InvalidVSwitchId.NotFound"}) {
				return object, tferrs.WrapErrorf(tferrs.NotFoundErr("Ecs:NetworkInterfaceAttachment", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, fmt.Sprint(response["RequestId"]))
			}
			return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		}

		resp, err := jsonpath.Get("$.NetworkInterfaceSets.NetworkInterfaceSet", response)
		if err != nil {
			return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.NetworkInterfaceSets.NetworkInterfaceSet", response)
		}

		if v, ok := resp.([]interface{}); !ok || len(v) < 1 {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("Ecs:NetworkInterfaceAttachment", id), tferrs.NotFoundWithResponse, response)
		}

		for _, v := range resp.([]interface{}) {
			if fmt.Sprint(v.(map[string]interface{})["Type"]) == "Member" || fmt.Sprint(v.(map[string]interface{})["Type"]) == "slave" {
				if attachment, ok := v.(map[string]interface{})["Attachment"]; ok {
					attachmentArg := attachment.(map[string]interface{})

					if fmt.Sprint(v.(map[string]interface{})["NetworkInterfaceId"]) == parts[0] && fmt.Sprint(attachmentArg["InstanceId"]) == parts[1] {
						idExist = true
						return v.(map[string]interface{}), nil
					}
				}
			}

			if fmt.Sprint(v.(map[string]interface{})["NetworkInterfaceId"]) == parts[0] && fmt.Sprint(v.(map[string]interface{})["InstanceId"]) == parts[1] {
				idExist = true
				return v.(map[string]interface{}), nil
			}
		}

		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}

	if !idExist {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("Ecs:NetworkInterfaceAttachment", id), tferrs.NotFoundWithResponse, response)
	}

	return object, nil
}

// WaitForInstance waits for instance to given status
func (s *Service) WaitForEcsInstance(instanceId string, status Status, timeout int) error {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	for {
		instance, err := s.DescribeInstance(instanceId)
		if err != nil && !tferrs.NotFoundError(err) {
			return err
		}
		if instance.Status == string(status) {
			//Sleep one more time for timing issues
			time.Sleep(helper.DefaultIntervalMedium * time.Second)
			break
		}
		timeout = timeout - helper.DefaultIntervalShort
		if timeout <= 0 {
			return tferrs.GetTimeErrorFromString(tferrs.GetTimeoutMessage("ECS Instance", string(status)))
		}
		time.Sleep(helper.DefaultIntervalShort * time.Second)

	}
	return nil
}

// WaitForInstance waits for instance to given status
func (s *Service) InstanceStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeInstance(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if object.Status == failState {
				return object, object.Status, tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, object.Status))
			}
		}

		return object, object.Status, nil
	}
}

func (s *Service) WaitForSecurityGroup(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)

	for {
		_, err := s.DescribeSecurityGroup(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return tferrs.WrapError(err)
			}
		}
		if time.Now().After(deadline) {
			return tferrs.WrapErrorf(err, tferrs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, Null, string(status), tferrs.ProviderERROR)
		}

	}
}

func (s *Service) WaitForKeyPair(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)

	for {
		_, err := s.DescribeKeyPair(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return tferrs.WrapError(err)
			}
		}
		if time.Now().After(deadline) {
			return tferrs.WrapErrorf(err, tferrs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, Null, string(status), tferrs.ProviderERROR)
		}

	}
}

func (s *Service) WaitForNetworkInterface(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)

	for {
		object, err := s.DescribeNetworkInterface(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return tferrs.WrapError(err)
			}
		}

		if object.Status == string(status) {
			return nil
		}
		if time.Now().After(deadline) {
			return tferrs.WrapErrorf(err, tferrs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, object.Status, string(status), tferrs.ProviderERROR)
		}
	}
}

func (s *Service) QueryPrivateIps(eniId string) ([]string, error) {
	if eni, err := s.DescribeNetworkInterface(eniId); err != nil {
		return nil, fmt.Errorf("Describe NetworkInterface(%s) failed, %s", eniId, err)
	} else {
		filterIps := make([]string, 0, len(eni.PrivateIpSets.PrivateIpSet))
		for i := range eni.PrivateIpSets.PrivateIpSet {
			if eni.PrivateIpSets.PrivateIpSet[i].Primary {
				continue
			}
			filterIps = append(filterIps, eni.PrivateIpSets.PrivateIpSet[i].PrivateIpAddress)
		}
		return filterIps, nil
	}
}

func (s *Service) WaitForVpcAttributesChanged(instanceId, vswitchId, privateIp string) error {
	deadline := time.Now().Add(5 * time.Minute)
	for {
		if time.Now().After(deadline) {
			return tferrs.WrapError(tferrs.Error("Wait for VPC attributes changed timeout"))
		}
		time.Sleep(helper.DefaultIntervalShort * time.Second)

		instance, err := s.DescribeInstance(instanceId)
		if err != nil {
			return tferrs.WrapError(err)
		}

		if len(privateIp) > 0 && len(instance.VpcAttributes.PrivateIpAddress.IpAddress) > 0 {
			if instance.VpcAttributes.PrivateIpAddress.IpAddress[0] != privateIp {
				continue
			}
		}

		if len(vswitchId) > 0 && instance.VpcAttributes.VSwitchId != vswitchId {
			continue
		}

		return nil
	}
}

func (s *Service) WaitForPrivateIpsCountChanged(eniId string, count int) error {
	deadline := time.Now().Add(DefaultTimeout * time.Second)
	for {
		if time.Now().After(deadline) {
			return fmt.Errorf("Wait for private IP addrsses count changed timeout")
		}
		time.Sleep(helper.DefaultIntervalShort * time.Second)

		ips, err := s.QueryPrivateIps(eniId)
		if err != nil {
			return fmt.Errorf("Query private IP failed, %s", err)
		}
		if len(ips) == count {
			return nil
		}
	}
}

func (s *Service) WaitForPrivateIpsListChanged(eniId string, ipList []string) error {
	deadline := time.Now().Add(DefaultTimeout * time.Second)
	for {
		if time.Now().After(deadline) {
			return fmt.Errorf("Wait for private IP addrsses list changed timeout")
		}
		time.Sleep(helper.DefaultIntervalShort * time.Second)

		ips, err := s.QueryPrivateIps(eniId)
		if err != nil {
			return fmt.Errorf("Query private IP failed, %s", err)
		}

		if len(ips) != len(ipList) {
			continue
		}

		diff := false
		for i := range ips {
			exist := false
			for j := range ipList {
				if ips[i] == ipList[j] {
					exist = true
					break
				}
			}
			if !exist {
				diff = true
				break
			}
		}

		if !diff {
			return nil
		}
	}
}

func (s *Service) WaitForModifySecurityGroupPolicy(id, target string, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	for {
		object, err := s.DescribeSecurityGroup(id)
		if err != nil {
			return tferrs.WrapError(err)
		}
		if object.InnerAccessPolicy == target {
			return nil
		}
		if time.Now().After(deadline) {
			return tferrs.WrapErrorf(err, tferrs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, object.InnerAccessPolicy, target, tferrs.ProviderERROR)
		}
	}
}

func (s *Service) AttachKeyPair(keyName string, instanceIds []interface{}) error {
	request := ecs.CreateAttachKeyPairRequest()
	request.RegionId = s.client.RegionId
	request.KeyPairName = keyName
	request.InstanceIds = convert.ConvertListToJsonString(instanceIds)
	err := retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err := s.client.EcsSdkRpc(request, ecs.CreateAttachKeyPairResponse())
		if err != nil {
			if tferrs.IsExpectedErrors(err, []string{"ServiceUnavailable"}) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		return nil
	})
	if err != nil {
		return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, keyName, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func (s *Service) SnapshotStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeSnapshot(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if object.Status == failState {
				return object, object.Status, tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, object.Status))
			}
		}
		return object, object.Status, nil
	}
}

func (s *Service) ImageStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeImageById(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if object.Status == failState {
				return object, object.Status, tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, object.Status))
			}
		}
		return object, object.Status, nil
	}
}

func (s *Service) TaskStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeTaskById(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}
		for _, failState := range failStates {
			if object.TaskStatus == failState {
				return object, object.TaskStatus, tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, object.TaskStatus))
			}
		}
		return object, object.TaskStatus, nil
	}
}

func (s *Service) DescribeTaskById(id string) (task *ecs.DescribeTaskAttributeResponse, err error) {
	request := ecs.CreateDescribeTaskAttributeRequest()
	request.TaskId = id

	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeTaskAttributeResponse())
	if err != nil {
		return task, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	task, _ = raw.(*ecs.DescribeTaskAttributeResponse)

	if task.TaskId == "" {
		return task, tferrs.GetNotFoundErrorFromString(tferrs.GetNotFoundMessage("task", id))
	}
	return task, nil
}

// DescribeTask reads any asynchronous ECS task through DescribeTasks.
// DescribeTaskAttribute only supports ImportImage, ExportImage and
// ModifyDiskSpec, so tasks such as ModifyDiskDeployment must be queried here.
func (s *Service) DescribeTask(taskId string, timeout time.Duration) (task map[string]interface{}, err error) {
	if timeout <= 0 {
		return task, context.DeadlineExceeded
	}
	query := make(map[string]interface{})
	request := make(map[string]interface{})
	request["RegionId"] = s.client.RegionId
	request["TaskIds"] = taskId
	response, err := helper.RetryWithPolicy(context.Background(), timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RpcPost("Ecs", "2014-05-26", "DescribeTasks", query, request, false)
	})
	if err != nil {
		return task, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, taskId, "DescribeTasks", tferrs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug("DescribeTasks", response, request)

	taskList, _ := jsonpath.Get("$.TaskSet.Task", response)
	if tasks, ok := taskList.([]interface{}); ok {
		for _, item := range tasks {
			if object, ok := item.(map[string]interface{}); ok && fmt.Sprint(object["TaskId"]) == taskId {
				return object, nil
			}
		}
	}
	return task, tferrs.GetNotFoundErrorFromString(tferrs.GetNotFoundMessage("task", taskId))
}

// AsyncTaskStateRefreshFunc polls an ECS task through DescribeTasks. A task
// that is not visible yet is reported as Processing. Persistent absence is
// bounded by half of the caller's update timeout budget (with a one-minute
// floor when the timeout is not positive) and turns into a diagnostic error
// instead of polling until the whole update timeout expires or failing after a
// fixed number of polls. Any non-empty status other than Processing and
// Finished is a terminal failure, including Failed and statuses the API may
// introduce later.
func (s *Service) AsyncTaskStateRefreshFunc(taskId string, failStates []string, timeout time.Duration) retry.StateRefreshFunc {
	const defaultNotFoundBudget = time.Minute
	deadline := time.Now().Add(timeout)
	notFoundBudget := timeout / 2
	if notFoundBudget <= 0 {
		notFoundBudget = defaultNotFoundBudget
	}
	var notFoundSince time.Time
	var lastNotFoundErr error
	return func() (interface{}, string, error) {
		object, err := s.DescribeTask(taskId, time.Until(deadline))
		if err != nil {
			if tferrs.NotFoundError(err) {
				lastNotFoundErr = err
				if notFoundSince.IsZero() {
					notFoundSince = time.Now()
				}
				if elapsed := time.Since(notFoundSince); elapsed >= notFoundBudget {
					return nil, "", tferrs.WrapErrorf(lastNotFoundErr, "task %s was not found in DescribeTasks for %s (budget %s)", taskId, elapsed.Round(time.Second), notFoundBudget)
				}
				return map[string]interface{}{}, "Processing", nil
			}
			return nil, "", tferrs.WrapError(err)
		}
		notFoundSince = time.Time{}
		status := ""
		if v, ok := object["TaskStatus"]; ok && v != nil {
			status = strings.TrimSpace(fmt.Sprint(v))
		}
		detail := fmt.Sprintf("task %s, action %s, resource %s", taskId, object["TaskAction"], object["ResourceId"])
		switch status {
		case "", "Processing":
			return object, "Processing", nil
		case "Finished":
			return object, status, nil
		}
		for _, failState := range failStates {
			if status == failState {
				return object, status, tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, fmt.Sprintf("%s (%s)", status, detail)))
			}
		}
		return object, status, tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, fmt.Sprintf("unexpected terminal task status %s (%s)", status, detail)))
	}
}

func (s *Service) DescribeSnapshot(id string) (*ecs.Snapshot, error) {
	snapshot := &ecs.Snapshot{}
	request := ecs.CreateDescribeSnapshotsRequest()
	request.RegionId = s.client.RegionId
	request.SnapshotIds = fmt.Sprintf("[\"%s\"]", id)
	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeSnapshotsResponse())
	if err != nil {
		return snapshot, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	response := raw.(*ecs.DescribeSnapshotsResponse)
	if len(response.Snapshots.Snapshot) != 1 || response.Snapshots.Snapshot[0].SnapshotId != id {
		return snapshot, tferrs.WrapErrorf(tferrs.NotFoundErr("Snapshot", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, response.RequestId)
	}
	return &response.Snapshots.Snapshot[0], nil
}

func (s *Service) DescribeSnapshotPolicy(id string) (*ecs.AutoSnapshotPolicy, error) {
	policy := &ecs.AutoSnapshotPolicy{}
	request := ecs.CreateDescribeAutoSnapshotPolicyExRequest()
	request.AutoSnapshotPolicyId = id
	request.RegionId = s.client.RegionId
	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeAutoSnapshotPolicyExResponse())
	if err != nil {
		return policy, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

	response := raw.(*ecs.DescribeAutoSnapshotPolicyExResponse)
	if len(response.AutoSnapshotPolicies.AutoSnapshotPolicy) != 1 ||
		response.AutoSnapshotPolicies.AutoSnapshotPolicy[0].AutoSnapshotPolicyId != id {
		return policy, tferrs.WrapErrorf(tferrs.NotFoundErr("SnapshotPolicy", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, response.RequestId)
	}

	return &response.AutoSnapshotPolicies.AutoSnapshotPolicy[0], nil
}

func (s *Service) DescribeReservedInstance(id string) (reservedInstance ecs.ReservedInstance, err error) {
	request := ecs.CreateDescribeReservedInstancesRequest()
	var balance = &[]string{id}
	request.ReservedInstanceId = balance
	request.RegionId = s.client.RegionId
	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeReservedInstancesResponse())
	if err != nil {
		return reservedInstance, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	response, _ := raw.(*ecs.DescribeReservedInstancesResponse)

	if len(response.ReservedInstances.ReservedInstance) != 1 ||
		response.ReservedInstances.ReservedInstance[0].ReservedInstanceId != id {
		return reservedInstance, tferrs.GetNotFoundErrorFromString(tferrs.GetNotFoundMessage("PurchaseReservedInstance", id))
	}
	return response.ReservedInstances.ReservedInstance[0], nil
}

func (s *Service) DescribeLaunchTemplate(id string) (set ecs.LaunchTemplateSet, err error) {

	request := ecs.CreateDescribeLaunchTemplatesRequest()
	request.RegionId = s.client.RegionId
	request.LaunchTemplateId = &[]string{id}

	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeLaunchTemplatesResponse())
	if err != nil {
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
		return
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	response := raw.(*ecs.DescribeLaunchTemplatesResponse)
	if len(response.LaunchTemplateSets.LaunchTemplateSet) != 1 ||
		response.LaunchTemplateSets.LaunchTemplateSet[0].LaunchTemplateId != id {
		err = tferrs.WrapErrorf(tferrs.NotFoundErr("LaunchTemplate", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, response.RequestId)
		return
	}

	return response.LaunchTemplateSets.LaunchTemplateSet[0], nil

}

func (s *Service) DescribeLaunchTemplateVersion(id string, version int) (set ecs.LaunchTemplateVersionSet, err error) {

	request := ecs.CreateDescribeLaunchTemplateVersionsRequest()
	request.RegionId = s.client.RegionId
	request.LaunchTemplateId = id
	request.LaunchTemplateVersion = &[]string{strconv.FormatInt(int64(version), 10)}
	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeLaunchTemplateVersionsResponse())
	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"InvalidLaunchTemplate.NotFound"}) {
			err = tferrs.WrapErrorf(err, tferrs.NotFoundMsg, tferrs.AlibabaCloudSdkGoERROR)
			return
		}
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
		return
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	response := raw.(*ecs.DescribeLaunchTemplateVersionsResponse)
	if len(response.LaunchTemplateVersionSets.LaunchTemplateVersionSet) != 1 ||
		response.LaunchTemplateVersionSets.LaunchTemplateVersionSet[0].LaunchTemplateId != id {
		err = tferrs.WrapErrorf(tferrs.NotFoundErr("LaunchTemplateVersion", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, response.RequestId)
		return
	}

	return response.LaunchTemplateVersionSets.LaunchTemplateVersionSet[0], nil

}

func (s *Service) WaitForLaunchTemplate(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	for {
		object, err := s.DescribeLaunchTemplate(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return tferrs.WrapError(err)
			}
		}
		if object.LaunchTemplateId == id && string(status) != string(Deleted) {
			return nil
		}

		if time.Now().After(deadline) {
			return tferrs.WrapErrorf(err, tferrs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, Null, string(status), tferrs.ProviderERROR)
		}
		time.Sleep(helper.DefaultIntervalShort * time.Second)
	}
}

func (s *Service) DescribeImageShareByImageId(id string) (imageShare *ecs.DescribeImageSharePermissionResponse, err error) {
	request := ecs.CreateDescribeImageSharePermissionRequest()
	request.RegionId = s.client.RegionId
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return imageShare, tferrs.WrapError(err)
	}
	request.ImageId = parts[0]
	raw, err := s.client.EcsSdkRpc(request, ecs.CreateDescribeImageSharePermissionResponse())
	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"InvalidImageId.NotFound"}) {
			return imageShare, tferrs.WrapErrorf(err, tferrs.NotFoundMsg, tferrs.AlibabaCloudSdkGoERROR)
		}
		return imageShare, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	resp, _ := raw.(*ecs.DescribeImageSharePermissionResponse)
	if len(resp.Accounts.Account) == 0 {
		return imageShare, tferrs.WrapErrorf(tferrs.NotFoundErr("ModifyImageSharePermission", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, resp.RequestId)
	}
	return resp, nil
}

func (s *Service) DescribeAutoProvisioningGroup(id string) (group ecs.AutoProvisioningGroup, err error) {
	request := ecs.CreateDescribeAutoProvisioningGroupsRequest()
	ids := []string{id}
	request.AutoProvisioningGroupId = &ids
	request.RegionId = s.client.RegionId
	raw, e := s.client.EcsSdkRpc(request, ecs.CreateDescribeAutoProvisioningGroupsResponse())
	if e != nil {
		err = tferrs.WrapErrorf(e, id, request.GetActionName(), tferrs.AlibabaCloudSdkGoERROR)
		return
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	response, _ := raw.(*ecs.DescribeAutoProvisioningGroupsResponse)
	for _, v := range response.AutoProvisioningGroups.AutoProvisioningGroup {
		if v.AutoProvisioningGroupId == id {
			return v, nil
		}
	}
	err = tferrs.WrapErrorf(tferrs.NotFoundErr("AutoProvisioningGroup", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, response.RequestId)
	return
}

func (s *Service) ListTagResources(id string, resourceType string) (object interface{}, err error) {
	client := s.client
	action := "ListTagResources"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"ResourceType": resourceType,
		"ResourceId.1": id,
	}
	tags := make([]interface{}, 0)
	var response map[string]interface{}

	for {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			v, err := jsonpath.Get("$.TagResources.TagResource", response)
			if err != nil {
				return retry.NonRetryableError(tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.TagResources.TagResource", response))
			}
			if v != nil {
				tags = append(tags, v.([]interface{})...)
			}
			return nil
		})
		if err != nil {
			err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
			return
		}
		if response["NextToken"] == nil {
			break
		}
		request["NextToken"] = response["NextToken"]
	}

	return tags, nil
}

func (s *Service) tagsToMap(tags []ecs.Tag) map[string]string {
	result := make(map[string]string)
	for _, t := range tags {
		if !s.ecsTagIgnored(t) {
			result[t.TagKey] = t.TagValue
		}
	}

	return result
}

func (s *Service) ecsTagIgnored(t ecs.Tag) bool {
	filter := []string{"^aliyun", "^acs:", "^http://", "^https://"}
	for _, v := range filter {
		log.Printf("[DEBUG] Matching prefix %v with %v\n", v, t.TagKey)
		ok, _ := regexp.MatchString(v, t.TagKey)
		if ok {
			log.Printf("[DEBUG] Found Alibaba Cloud specific tag %s (val: %s), ignoring.\n", t.TagKey, t.TagValue)
			return true
		}
	}
	return false
}

func (s *Service) DescribeEcsDedicatedHost(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeDedicatedHosts"
	request := map[string]interface{}{
		"RegionId":         s.client.RegionId,
		"DedicatedHostIds": convert.ConvertListToJsonString([]interface{}{id}),
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"InvalidDedicatedHostId.NotFound", "InvalidLockReason.NotFound"}) {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS:DedicatedHost", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.DedicatedHosts.DedicatedHost", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.DedicatedHosts.DedicatedHost", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if v.([]interface{})[0].(map[string]interface{})["DedicatedHostId"].(string) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) EcsDedicatedHostStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsDedicatedHost(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["Status"]) == failState {
				return object, fmt.Sprint(object["Status"]), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, fmt.Sprint(object["Status"])))
			}
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}

func (s *Service) WaitForAutoProvisioningGroup(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	for {
		object, err := s.DescribeAutoProvisioningGroup(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return tferrs.WrapError(err)
			}
		}
		if time.Now().After(deadline) {
			return tferrs.WrapErrorf(err, tferrs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, object.AutoProvisioningGroupId, id, tferrs.ProviderERROR)
		}
		time.Sleep(helper.DefaultIntervalShort * time.Second)
	}
}

func (s *Service) DescribeEcsCommand(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeCommands"
	request := map[string]interface{}{
		"RegionId":  s.client.RegionId,
		"CommandId": id,
	}
	response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"InvalidRegionId.NotFound", "Operation.Forbidden"}) {
			err = tferrs.WrapErrorf(tferrs.NotFoundErr("EcsCommand", id), tferrs.NotFoundMsg, tferrs.ProviderERROR)
			return object, err
		}
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		return object, err
	}
	logs.AddDebug(action, response, request)
	v, err := jsonpath.Get("$.Commands.Command", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Commands.Command", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if v.([]interface{})[0].(map[string]interface{})["CommandId"].(string) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}
func (s *Service) DescribeEcsHpcCluster(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeHpcClusters"
	ids, err := json.Marshal([]string{id})
	if err != nil {
		return object, err
	}
	request := map[string]interface{}{
		"RegionId":      s.client.RegionId,
		"HpcClusterIds": string(ids),
	}
	request["ClientToken"] = helper.BuildClientToken("DescribeHpcClusters")
	response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"NotExists.HpcCluster"}) {
			err = tferrs.WrapErrorf(tferrs.NotFoundErr("EcsHpcCluster", id), tferrs.NotFoundMsg, tferrs.ProviderERROR)
			return object, err
		}
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		return object, err
	}
	logs.AddDebug(action, response, request)
	v, err := jsonpath.Get("$.HpcClusters.HpcCluster", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.HpcClusters.HpcCluster", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if v.([]interface{})[0].(map[string]interface{})["HpcClusterId"].(string) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) DescribeEcsAutoSnapshotPolicy(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeAutoSnapshotPolicyEx"
	request := map[string]interface{}{
		"RegionId":             s.client.RegionId,
		"AutoSnapshotPolicyId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.AutoSnapshotPolicies.AutoSnapshotPolicy", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.AutoSnapshotPolicies.AutoSnapshotPolicy", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if v.([]interface{})[0].(map[string]interface{})["AutoSnapshotPolicyId"].(string) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) EcsAutoSnapshotPolicyStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsAutoSnapshotPolicy(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if object["Status"].(string) == failState {
				return object, object["Status"].(string), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, object["Status"].(string)))
			}
		}
		return object, object["Status"].(string), nil
	}
}

func (s *Service) DescribeLaunchTemplateVersions(id string, version interface{}) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeLaunchTemplateVersions"
	request := map[string]interface{}{
		"RegionId":              s.client.RegionId,
		"LaunchTemplateId":      id,
		"LaunchTemplateVersion": []interface{}{version},
	}
	response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"InvalidLaunchTemplate.NotFound"}) {
			err = tferrs.WrapErrorf(tferrs.NotFoundErr("EcsLaunchTemplate", id), tferrs.NotFoundMsg, tferrs.ProviderERROR)
			return object, err
		}
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		return object, err
	}
	logs.AddDebug(action, response, request)
	v, err := jsonpath.Get("$.LaunchTemplateVersionSets.LaunchTemplateVersionSet", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.LaunchTemplateVersionSets.LaunchTemplateVersionSet", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if v.([]interface{})[0].(map[string]interface{})["LaunchTemplateId"].(string) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) SetResourceTemplateTags(d *schema.ResourceData, resourceType string) error {

	if d.HasChange("template_tags") {
		added, removed := tftags.ParsingTemplateTags(d)
		client := s.client

		removedTagKeys := make([]string, 0)
		for _, v := range removed {
			if !tftags.IgnoredTags(v, "") {
				removedTagKeys = append(removedTagKeys, v)
			}
		}
		if len(removedTagKeys) > 0 {
			action := "UntagResources"
			request := map[string]interface{}{
				"RegionId":     s.client.RegionId,
				"ResourceType": resourceType,
				"ResourceId.1": d.Id(),
			}
			for i, key := range removedTagKeys {
				request[fmt.Sprintf("TagKey.%d", i+1)] = key
			}
			wait := helper.IncrementalWait(2*time.Second, 1*time.Second)
			err := retry.Retry(10*time.Minute, func() *retry.RetryError {
				response, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)

					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(action, response, request)
				return nil
			})
			if err != nil {
				return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, d.Id(), action, tferrs.AlibabaCloudSdkGoERROR)
			}
		}
		if len(added) > 0 {
			action := "TagResources"
			request := map[string]interface{}{
				"RegionId":     s.client.RegionId,
				"ResourceType": resourceType,
				"ResourceId.1": d.Id(),
			}
			count := 1
			for key, value := range added {
				request[fmt.Sprintf("Tag.%d.Key", count)] = key
				request[fmt.Sprintf("Tag.%d.Value", count)] = value
				count++
			}

			wait := helper.IncrementalWait(2*time.Second, 1*time.Second)
			err := retry.Retry(10*time.Minute, func() *retry.RetryError {
				response, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)

					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(action, response, request)
				return nil
			})
			if err != nil {
				return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, d.Id(), action, tferrs.AlibabaCloudSdkGoERROR)
			}
		}
	}
	return nil
}

func (s *Service) DescribeEcsLaunchTemplate(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeLaunchTemplates"
	request := map[string]interface{}{
		"RegionId":         s.client.RegionId,
		"LaunchTemplateId": []string{id},
	}
	response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
	if err != nil {
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		return
	}
	logs.AddDebug(action, response, request)
	v, err := jsonpath.Get("$.LaunchTemplateSets.LaunchTemplateSet", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.LaunchTemplateSets.LaunchTemplateSet", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if v.([]interface{})[0].(map[string]interface{})["LaunchTemplateId"].(string) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) DescribeEcsSnapshot(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	action := "DescribeSnapshots"

	client := s.client

	ids, err := json.Marshal([]string{id})
	if err != nil {
		return object, err
	}

	request := map[string]interface{}{
		"RegionId":    s.client.RegionId,
		"SnapshotIds": string(ids),
		"PageSize":    helper.PageSizeLarge,
		"PageNumber":  1,
	}

	idExist := false
	for {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
			if tferrs.IsExpectedErrors(err, []string{"InvalidFilterKey.NotFound", "InvalidFilterValue", "InvalidSnapshotIds.Malformed,InvalidStatus.NotFound,InvalidSnapshotType.NotFound", "InvalidSnapshotLinkId.NotFound", "InvalidSnapshotType.NotFound", "InvalidSourceDiskType", "InvalidStatus.NotFound", "InvalidUsage"}) {
				return object, tferrs.WrapErrorf(tferrs.NotFoundErr("Ecs:Snapshot", id), tferrs.NotFoundWithResponse, response)
			}
			return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		}

		resp, err := jsonpath.Get("$.Snapshots.Snapshot", response)
		if err != nil {
			return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Snapshots.Snapshot", response)
		}

		if v, ok := resp.([]interface{}); !ok || len(v) < 1 {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("Ecs:Snapshot", id), tferrs.NotFoundWithResponse, response)
		}

		for _, v := range resp.([]interface{}) {
			if fmt.Sprint(v.(map[string]interface{})["SnapshotId"]) == id {
				idExist = true
				return v.(map[string]interface{}), nil
			}
		}

		if len(resp.([]interface{})) < request["PageSize"].(int) {
			break
		}

		request["PageNumber"] = request["PageNumber"].(int) + 1
	}

	if !idExist {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("Ecs:Snapshot", id), tferrs.NotFoundWithResponse, response)
	}

	return object, nil
}

func (s *Service) EcsSnapshotStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsSnapshot(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if object["Status"].(string) == failState {
				return object, object["Status"].(string), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, object["Status"].(string)))
			}
		}

		return object, object["Status"].(string), nil
	}
}

func (s *Service) DescribeEcsKeyPair(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeKeyPairs"
	request := map[string]interface{}{
		"RegionId":    s.client.RegionId,
		"KeyPairName": id,
	}
	response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"InvalidKeyPair.NotFound"}) {
			err = tferrs.WrapErrorf(tferrs.NotFoundErr("EcsKeyPair", id), tferrs.NotFoundMsg, tferrs.ProviderERROR)
			return object, err
		}
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		return object, err
	}
	logs.AddDebug(action, response, request)
	v, err := jsonpath.Get("$.KeyPairs.KeyPair", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.KeyPairs.KeyPair", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if v.([]interface{})[0].(map[string]interface{})["KeyPairName"].(string) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) DescribeEcsAutoSnapshotPolicyAttachment(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return object, tferrs.WrapError(err)
	}
	action := "DescribeDisks"
	request := map[string]interface{}{
		"RegionId":             s.client.RegionId,
		"DiskIds":              convert.ConvertListToJsonString([]interface{}{parts[1]}),
		"autoSnapshotPolicyId": parts[0],
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		err = tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		return object, err
	}
	v, err := jsonpath.Get("$.Disks.Disk", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Disks.Disk", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) DescribeEcsDisk(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeDisks"
	request := map[string]interface{}{
		"RegionId": s.client.RegionId,
		"DiskIds":  convert.ConvertListToJsonString([]interface{}{id}),
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"InvalidDiskChargeType.NotFound", "InvalidDiskIds.ValueNotSupported", "InvalidFilterKey.NotFound", "InvalidFilterValue", "InvalidLockReason.NotFound"}) {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS:Disk", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Disks.Disk", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Disks.Disk", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS:Disk", id), tferrs.NotFoundWithResponse, response)
	} else {
		if v.([]interface{})[0].(map[string]interface{})["DiskId"].(string) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS:Disk", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) EcsDiskStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsDisk(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["Status"]) == failState {
				return object, fmt.Sprint(object["Status"]), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, fmt.Sprint(object["Status"])))
			}
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}

func (s *Service) EcsDiskPropertyRefreshFunc(id, property string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsDisk(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}
		return object, fmt.Sprint(object[property]), nil
	}
}

func (s *Service) DescribeEcsNetworkInterface(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeNetworkInterfaces"
	request := map[string]interface{}{
		"RegionId":           s.client.RegionId,
		"NetworkInterfaceId": []string{id},
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"InvalidEcsId.NotFound", "InvalidEniId.NotFound", "InvalidSecurityGroupId.NotFound", "InvalidVSwitchId.NotFound"}) {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS:NetworkInterface", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.NetworkInterfaceSets.NetworkInterfaceSet", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.NetworkInterfaceSets.NetworkInterfaceSet", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if v.([]interface{})[0].(map[string]interface{})["NetworkInterfaceId"].(string) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) EcsNetworkInterfaceStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsNetworkInterface(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["Status"]) == failState {
				return object, fmt.Sprint(object["Status"]), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, fmt.Sprint(object["Status"])))
			}
		}

		return object, fmt.Sprint(object["Status"]), nil
	}
}

// SweepSecurityGroup deletes one security group left behind by an interrupted
// acceptance test. Mirrors the root EcsService.sweepSecurityGroup helper from
// service_alicloud_common_test.go; promoted to an exported *Service method so
// the root alicloud_security_group sweeper (package alicloud, run by `make sweep`
// on ./alicloud) can reach it after the ECS sub-package migration.
func (s *Service) SweepSecurityGroup(id string) error {
	if id == "" {
		return nil
	}
	log.Printf("[DEBUG] Deleting Security Group %s ...", id)
	request := ecs.CreateDeleteSecurityGroupRequest()
	request.SecurityGroupId = id
	_, err := s.client.EcsSdkRpc(request, ecs.CreateDeleteSecurityGroupResponse())
	if err == nil {
		time.Sleep(1 * time.Second)
	}
	return tferrs.WrapError(err)
}

func (s *Service) DescribeEcsDeploymentSet(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client

	action := "DescribeDeploymentSets"
	request := map[string]interface{}{
		"RegionId":         s.client.RegionId,
		"DeploymentSetIds": convert.ConvertListToJsonString([]interface{}{id}),
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.DeploymentSets.DeploymentSet", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.DeploymentSets.DeploymentSet", response)
	}

	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if v.([]interface{})[0].(map[string]interface{})["DeploymentSetId"].(string) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}

	object = v.([]interface{})[0].(map[string]interface{})

	return object, nil
}

func (s *Service) DescribeEcsDedicatedHostCluster(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeDedicatedHostClusters"
	request := map[string]interface{}{
		"RegionId":   s.client.RegionId,
		"PageNumber": 1,
		"PageSize":   helper.PageSizeLarge,
	}
	idExist := false
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
			return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		}
		v, err := jsonpath.Get("$.DedicatedHostClusters.DedicatedHostCluster", response)
		if err != nil {
			return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.DedicatedHostClusters.DedicatedHostCluster", response)
		}
		if len(v.([]interface{})) < 1 {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
		for _, v := range v.([]interface{}) {
			if fmt.Sprint(v.(map[string]interface{})["DedicatedHostClusterId"]) == id {
				idExist = true
				return v.(map[string]interface{}), nil
			}
		}
		if len(v.([]interface{})) < request["PageSize"].(int) {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	if !idExist {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	}
	return
}

func (s *Service) DescribeEcsSessionManagerStatus(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	action := "DescribeUserBusinessBehavior"

	client := s.client

	request := map[string]interface{}{
		"statusKey": id,
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$", response)
	}

	object = v.(map[string]interface{})

	return object, nil
}

func (s *Service) EcsSessionManagerStatusStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsSessionManagerStatus(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["StatusValue"]) == failState {
				return object, object["StatusValue"].(string), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, object["StatusValue"].(string)))
			}
		}

		return object, fmt.Sprint(object["StatusValue"]), nil
	}
}

func (s *Service) DescribeEcsPrefixList(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribePrefixListAttributes"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"PrefixListId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		if tferrs.IsExpectedErrors(err, []string{"InvalidPrefixListId.NotFound"}) {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS:PrefixList", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}

func (s *Service) DescribeEcsPrefixListResourceGroupId(id string, timeout time.Duration) (string, error) {
	action := "DescribePrefixLists"
	request := map[string]interface{}{
		"RegionId":   s.client.RegionId,
		"MaxResults": helper.PageSizeLarge,
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var response map[string]interface{}
	var err error
	lastToken := ""
	for page := 0; page < 100; page++ {
		response, err = helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return s.client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return "", tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.PrefixLists.PrefixList", response)
		if err != nil {
			return "", tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.PrefixLists.PrefixList", response)
		}
		result, ok := resp.([]interface{})
		if !ok {
			return "", tferrs.WrapErrorf(tferrs.Error("unexpected DescribePrefixLists response: PrefixLists.PrefixList is not a list"), tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		}
		for _, v := range result {
			item := v.(map[string]interface{})
			if fmt.Sprint(item["PrefixListId"]) == id {
				resourceGroupId, ok := item["ResourceGroupId"]
				if !ok || resourceGroupId == nil {
					return "", nil
				}
				return fmt.Sprint(resourceGroupId), nil
			}
		}
		nextToken, _ := response["NextToken"].(string)
		if nextToken == "" {
			break
		}
		if nextToken == lastToken {
			return "", tferrs.WrapErrorf(tferrs.Error("DescribePrefixLists returned a repeated NextToken"), tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		}
		lastToken = nextToken
		request["NextToken"] = nextToken
	}
	return "", tferrs.WrapErrorf(tferrs.NotFoundErr("ECS:PrefixList", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, fmt.Sprint(response["RequestId"]))
}

func (s *Service) DescribeEcsStorageCapacityUnit(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeStorageCapacityUnits"
	request := map[string]interface{}{
		"RegionId":              s.client.RegionId,
		"StorageCapacityUnitId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.StorageCapacityUnits.StorageCapacityUnit", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.StorageCapacityUnits.StorageCapacityUnit", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["StorageCapacityUnitId"]) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) EcsStorageCapacityUnitStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsStorageCapacityUnit(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["Status"]) == failState {
				return object, fmt.Sprint(object["Status"]), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, fmt.Sprint(object["Status"])))
			}
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}

func (s *Service) DescribeEcsImageComponent(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeImageComponents"
	request := map[string]interface{}{
		"RegionId":         s.client.RegionId,
		"ImageComponentId": []string{id},
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.ImageComponent.ImageComponentSet", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.ImageComponent.ImageComponentSet", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["ImageComponentId"]) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) DescribeEcsSnapshotGroup(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeSnapshotGroups"
	request := map[string]interface{}{
		"RegionId":   s.client.RegionId,
		"MaxResults": helper.PageSizeLarge,
	}
	idExist := false
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
			return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		}
		v, err := jsonpath.Get("$.SnapshotGroups.SnapshotGroup", response)
		if err != nil {
			return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.SnapshotGroups.SnapshotGroup", response)
		}
		if len(v.([]interface{})) < 1 {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
		for _, v := range v.([]interface{}) {
			if fmt.Sprint(v.(map[string]interface{})["SnapshotGroupId"]) == id {
				idExist = true
				return v.(map[string]interface{}), nil
			}
		}

		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	if !idExist {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	}
	return
}

func (s *Service) EcsSnapshotGroupStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsSnapshotGroup(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["Status"]) == failState {
				return object, fmt.Sprint(object["Status"]), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, fmt.Sprint(object["Status"])))
			}
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}

func (s *Service) DescribeEcsImagePipeline(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeImagePipelines"
	request := map[string]interface{}{
		"RegionId":        s.client.RegionId,
		"MaxResults":      helper.PageSizeMedium,
		"ImagePipelineId": []string{id},
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.ImagePipeline.ImagePipelineSet", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.ImagePipeline.ImagePipelineSet", response)
	}

	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	}
	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *Service) DescribeEcsNetworkInterfacePermission(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeNetworkInterfacePermissions"
	request := map[string]interface{}{
		"RegionId":                     s.client.RegionId,
		"NetworkInterfacePermissionId": []string{id},
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.NetworkInterfacePermissions.NetworkInterfacePermission", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.NetworkInterfacePermissions.NetworkInterfacePermission", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["NetworkInterfacePermissionId"]) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) EcsNetworkInterfacePermissionStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsNetworkInterfacePermission(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["PermissionState"]) == failState {
				return object, fmt.Sprint(object["PermissionState"]), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, fmt.Sprint(object["PermissionState"])))
			}
		}
		return object, fmt.Sprint(object["PermissionState"]), nil
	}
}

func (s *Service) DescribeEcsInvocation(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeInvocations"
	request := map[string]interface{}{
		"RegionId": s.client.RegionId,
		"InvokeId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Invocations.Invocation", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Invocations.Invocation", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["InvokeId"]) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) EcsInvocationStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsInvocation(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["InvocationStatus"]) == failState {
				return object, fmt.Sprint(object["InvocationStatus"]), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, fmt.Sprint(object["InvocationStatus"])))
			}
		}
		return object, fmt.Sprint(object["InvocationStatus"]), nil
	}
}

func (s *Service) DescribeEcsSystemDisk(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeDisks"
	request := map[string]interface{}{
		"RegionId":   s.client.RegionId,
		"InstanceId": id,
		"DiskType":   "system",
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		if tferrs.IsExpectedErrors(err, []string{"InvalidDiskChargeType.NotFound", "InvalidDiskIds.ValueNotSupported", "InvalidFilterKey.NotFound", "InvalidFilterValue", "InvalidLockReason.NotFound"}) {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS:Disk", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Disks.Disk", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Disks.Disk", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if v.([]interface{})[0].(map[string]interface{})["InstanceId"].(string) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) SetInstanceSetResourceTags(d *schema.ResourceData, resourceType string, instanceIds []string) (err error) {
	var response map[string]interface{}

	if d.HasChange("tags") {
		added, removed := tftags.ParsingTags(d)
		client := s.client

		removedTagKeys := make([]string, 0)
		for _, v := range removed {
			if !tftags.IgnoredTags(v, "") {
				removedTagKeys = append(removedTagKeys, v)
			}
		}

		instanceIdChunks := helper.SplitSlice(convert.ConvertListStringToListInterface(instanceIds), 50)
		for _, instanceIdChunk := range instanceIdChunks {

			if len(removedTagKeys) > 0 {
				action := "UntagResources"
				request := map[string]interface{}{
					"RegionId":     s.client.RegionId,
					"ResourceType": resourceType,
				}
				for i, key := range instanceIdChunk {
					request[fmt.Sprintf("ResourceId.%d", i+1)] = key
				}
				for i, key := range removedTagKeys {
					request[fmt.Sprintf("TagKey.%d", i+1)] = key
				}
				wait := helper.IncrementalWait(2*time.Second, 1*time.Second)
				err := retry.Retry(10*time.Minute, func() *retry.RetryError {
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
					return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, d.Id(), action, tferrs.AlibabaCloudSdkGoERROR)
				}
			}
			if len(added) > 0 {
				action := "TagResources"
				request := map[string]interface{}{
					"RegionId":     s.client.RegionId,
					"ResourceType": resourceType,
				}
				for i, key := range instanceIdChunk {
					request[fmt.Sprintf("ResourceId.%d", i+1)] = key
				}
				count := 1
				for key, value := range added {
					request[fmt.Sprintf("Tag.%d.Key", count)] = key
					request[fmt.Sprintf("Tag.%d.Value", count)] = value
					count++
				}

				wait := helper.IncrementalWait(2*time.Second, 1*time.Second)
				err := retry.Retry(10*time.Minute, func() *retry.RetryError {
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
					return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, d.Id(), action, tferrs.AlibabaCloudSdkGoERROR)
				}
			}
		}
	}
	return nil
}

func (s *Service) DescribeEcsInstanceSet(id string) (objects []map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client

	instanceIds, err := convert.DecodeFromBase64String(id)
	if err != nil {
		return objects, tferrs.WrapError(err)
	}

	action := "DescribeInstances"
	request := map[string]interface{}{
		"RegionId":    s.client.RegionId,
		"InstanceIds": convert.ConvertListToJsonString(convert.ConvertListStringToListInterface(instanceIds)),
		"PageNumber":  1,
		"PageSize":    helper.PageSizeXLarge,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		if tferrs.IsExpectedErrors(err, []string{"InvalidInstanceIds.NotFound"}) {
			return objects, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return objects, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	resp, err := jsonpath.Get("$.Instances.Instance", response)
	if err != nil {
		return objects, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Instances.Instance", response)
	}
	if len(resp.([]interface{})) < 1 {
		return objects, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	}

	result, _ := resp.([]interface{})
	for _, v := range result {
		item := v.(map[string]interface{})
		objects = append(objects, item)
	}

	return objects, nil
}

func (s *Service) EcsInstanceSetStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		objects, err := s.DescribeEcsInstanceSetCloudAssistantStatus(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		count := 0
		for _, object := range objects {
			if fmt.Sprint(object["CloudAssistantStatus"]) == "true" {
				count++
			}
		}

		if count == len(objects) {
			return objects, "Running", nil
		}

		return objects, "Starting", nil
	}
}

func (s *Service) DescribeEcsInstanceSetCloudAssistantStatus(id string) (objects []map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client

	instanceIds, err := convert.DecodeFromBase64String(id)
	if err != nil {
		return objects, tferrs.WrapError(err)
	}

	action := "DescribeCloudAssistantStatus"
	request := map[string]interface{}{
		"RegionId":   s.client.RegionId,
		"PageNumber": 1,
		"PageSize":   helper.PageSizeXLarge,
	}

	for i, instanceId := range instanceIds {
		request[fmt.Sprintf("InstanceId.%d", i+1)] = instanceId
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		if tferrs.IsExpectedErrors(err, []string{"InvalidInstanceIds.NotFound"}) {
			return objects, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return objects, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	resp, err := jsonpath.Get("$.InstanceCloudAssistantStatusSet.InstanceCloudAssistantStatus", response)
	if err != nil {
		return objects, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.InstanceCloudAssistantStatusSet.InstanceCloudAssistantStatus", response)
	}
	if len(resp.([]interface{})) < 1 {
		return objects, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	}

	result, _ := resp.([]interface{})
	for _, v := range result {
		item := v.(map[string]interface{})
		objects = append(objects, item)
	}

	return objects, nil
}

func (s *Service) EcsInstanceVmSetStateRefreshFuncWithoutOsCheck(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		objects, err := s.DescribeEcsInstanceVmSetStatus(id)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		count := 0
		for _, object := range objects {
			if fmt.Sprint(object["Status"]) == "Running" {
				count++
			}
		}

		if count == len(objects) {
			return objects, "Running", nil
		}

		return objects, "Starting", nil
	}
}

func (s *Service) DescribeEcsInstanceVmSetStatus(id string) (objects []map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client

	instanceIds, err := convert.DecodeFromBase64String(id)
	if err != nil {
		return objects, tferrs.WrapError(err)
	}

	action := "DescribeInstances"
	request := map[string]interface{}{
		"RegionId":   s.client.RegionId,
		"PageNumber": 1,
		"PageSize":   helper.PageSizeXLarge,
	}

	instanceIdsStr, _ := json.Marshal(instanceIds)
	request["InstanceIds"] = string(instanceIdsStr)

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		if tferrs.IsExpectedErrors(err, []string{"InvalidInstanceIds.NotFound"}) {
			return objects, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundMsg, tferrs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return objects, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	resp, err := jsonpath.Get("$.Instances.Instance", response)
	if err != nil {
		return objects, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Instances.Instance", response)
	}
	if len(resp.([]interface{})) < 1 {
		return objects, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	}

	result, _ := resp.([]interface{})
	for _, v := range result {
		item := v.(map[string]interface{})
		objects = append(objects, item)
	}

	return objects, nil
}

const (
	ecsActivationDescribeMaxResults = 50
	ecsActivationDescribeMaxPages   = 100
)

func (s *Service) DescribeEcsActivation(id string) (object map[string]interface{}, err error) {
	return s.describeEcsActivationById(context.Background(), id, 5*time.Minute)
}

// DescribeEcsActivationWithContext reads one activation within the caller's
// operation context and remaining budget instead of the legacy fixed retry
// window, so state waits and post-write refreshes stay inside the single CRUD
// deadline.
func (s *Service) DescribeEcsActivationWithContext(ctx context.Context, id string, timeout time.Duration) (object map[string]interface{}, err error) {
	return s.describeEcsActivationById(ctx, id, timeout)
}

// describeEcsActivationById selects the activation by primary key inside each
// returned page and follows NextToken: the public API does not guarantee that
// the ActivationId filter always reduces the collection to the requested object,
// so a target that is not the first item must not be reported as NotFound.
func (s *Service) describeEcsActivationById(ctx context.Context, id string, timeout time.Duration) (map[string]interface{}, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	opCtx := ctx
	var cancel context.CancelFunc
	if timeout > 0 {
		opCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	action := "DescribeActivations"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"ActivationId": id,
		"MaxResults":   ecsActivationDescribeMaxResults,
	}
	seenTokens := map[string]struct{}{}
	for page := 0; page < ecsActivationDescribeMaxPages; page++ {
		response, err := helper.RetryWithPolicy(opCtx, 0, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			if ctxErr := opCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return s.client.RpcPostWithContext(opCtx, "Ecs", "2014-05-26", action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return nil, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
		}
		object, nextToken, err := selectEcsActivationFromPage(response, id)
		if err != nil {
			return nil, err
		}
		if object != nil {
			return object, nil
		}
		if nextToken == "" {
			return nil, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
		// An unfinished or looping traversal proves nothing about existence:
		// report it as an error instead of letting Read clear a live object's ID.
		if _, duplicated := seenTokens[nextToken]; duplicated {
			return nil, fmt.Errorf("DescribeActivations returned repeated NextToken %q while looking for activation %q", nextToken, id)
		}
		seenTokens[nextToken] = struct{}{}
		request["NextToken"] = nextToken
	}
	return nil, fmt.Errorf("DescribeActivations exceeded %d pages while looking for activation %q", ecsActivationDescribeMaxPages, id)
}

func selectEcsActivationFromPage(response map[string]interface{}, id string) (map[string]interface{}, string, error) {
	v, err := jsonpath.Get("$.ActivationList", response)
	if err != nil {
		return nil, "", tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.ActivationList", response)
	}
	for _, item := range v.([]interface{}) {
		object := item.(map[string]interface{})
		if fmt.Sprint(object["ActivationId"]) == id {
			return object, "", nil
		}
	}
	nextToken, _ := response["NextToken"].(string)
	return nil, nextToken, nil
}

func (s *Service) DescribeInstanceMaintenanceAttribute(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeInstanceMaintenanceAttributes"
	request := map[string]interface{}{
		"RegionId":   s.client.RegionId,
		"InstanceId": []string{id},
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.MaintenanceAttributes.MaintenanceAttribute", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.MaintenanceAttributes.MaintenanceAttribute", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
	} else {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["InstanceId"]) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ECS", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *Service) DescribeSystemFailureDeleteEventInstanceIds(instanceIds []string) (ids []string, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeInstanceHistoryEvents"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"EventType":    "SystemFailure.Delete",
		"PageSize":     helper.PageSizeXLarge,
		"PageNumber":   1,
		"ResourceType": "instance",
	}

	for i, instanceId := range instanceIds {
		request[fmt.Sprintf("ResourceId.%d", i)] = instanceId
	}

	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
			return ids, tferrs.WrapErrorf(err, tferrs.DataDefaultErrorMsg, action, tferrs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.InstanceSystemEventSet.InstanceSystemEventType", response)
		if err != nil {
			return ids, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, action, "$.ImagePipeline.ImagePipelineSet", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			ids = append(ids, fmt.Sprint(item["InstanceId"]))
		}

		if len(result) < request["PageSize"].(int) {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}

	return ids, nil
}
func (s *Service) DescribeReservedInstanceAutoRenewAttribute(id string) (object map[string]interface{}, err error) {
	client := s.client
	if err != nil {
		return object, tferrs.WrapError(err)
	}

	request := map[string]interface{}{
		"ReservedInstanceId": []string{id},
		"RegionId":           s.client.RegionId,
	}

	var response map[string]interface{}
	action := "DescribeReservedInstanceAutoRenewAttribute"
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		resp, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		response = resp
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.ReservedInstanceRenewAttributes.ReservedInstanceRenewAttribute", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.ReservedInstanceRenewAttributes.ReservedInstanceRenewAttribute", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ReservedInstance", id), tferrs.NotFoundWithResponse, response)
	}
	return v.([]interface{})[0].(map[string]interface{}), nil
}
func (s *Service) DescribeEcsReservedInstance(id string) (object map[string]interface{}, err error) {
	client := s.client
	if err != nil {
		return object, tferrs.WrapError(err)
	}

	request := map[string]interface{}{
		"ReservedInstanceId": id,
		"RegionId":           s.client.RegionId,
	}

	var response map[string]interface{}
	action := "DescribeReservedInstances"
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		resp, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		response = resp
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.ReservedInstances.ReservedInstance", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.ReservedInstances.ReservedInstance", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ReservedInstance", id), tferrs.NotFoundWithResponse, response)
	}
	return v.([]interface{})[0].(map[string]interface{}), nil
}
func (s *Service) EcsReservedInstanceStateRefreshFunc(d *schema.ResourceData, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsReservedInstance(d.Id())
		if err != nil {
			if tferrs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}
		for _, failState := range failStates {
			if fmt.Sprint(object["Status"]) == failState {
				return object, fmt.Sprint(object["Status"]), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, fmt.Sprint(object["Status"])))
			}
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}

func (s *Service) WaitForModifyIpv6AddressCount(id string, count int, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	var ipv6SetList []interface{}
	for {
		object, err := s.DescribeEcsNetworkInterface(id)
		if err != nil {
			return tferrs.WrapError(err)
		}

		if v, ok := object["Ipv6Sets"].(map[string]interface{})["Ipv6Set"]; ok {
			ipv6SetList = v.([]interface{})

			if len(ipv6SetList) == count {
				return nil
			}
		} else if count == 0 {
			return nil
		}

		if time.Now().After(deadline) {
			return tferrs.WrapErrorf(err, tferrs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, len(ipv6SetList), count, tferrs.ProviderERROR)
		}
	}
}

func (s *Service) WaitForModifyIpv6Address(id string, addressList []string, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)

	sort.Strings(addressList)
	for {
		ipv6SetList := make([]string, 0)
		object, err := s.DescribeEcsNetworkInterface(id)
		if err != nil {
			return tferrs.WrapError(err)
		}

		if v, ok := object["Ipv6Sets"].(map[string]interface{})["Ipv6Set"]; ok {
			for _, v := range v.([]interface{}) {
				ipv6Set := v.(map[string]interface{})
				ipv6SetList = append(ipv6SetList, fmt.Sprint(ipv6Set["Ipv6Address"]))
			}
			sort.Strings(ipv6SetList)
			if len(ipv6SetList) != len(addressList) {
				continue
			}

			if len(ipv6SetList) == 0 {
				return nil
			}

			diff := false
			for key, value := range ipv6SetList {
				if value != addressList[key] {
					diff = true
					continue
				}
			}
			if !diff {
				return nil
			}

		} else if len(addressList) == 0 {
			return nil
		}

		if time.Now().After(deadline) {
			return tferrs.WrapErrorf(err, tferrs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, ipv6SetList, addressList, tferrs.ProviderERROR)
		}
	}
}

func (s *Service) WaitForModifyIpv4PrefixCount(id string, count int, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	var ipv4PrefixSetList []interface{}
	for {
		object, err := s.DescribeEcsNetworkInterface(id)
		if err != nil {
			return tferrs.WrapError(err)
		}

		if v, ok := object["Ipv4PrefixSets"].(map[string]interface{})["Ipv4PrefixSet"]; ok {
			ipv4PrefixSetList = v.([]interface{})

			if len(ipv4PrefixSetList) == count {
				return nil
			}
		} else if count == 0 {
			return nil
		}

		if time.Now().After(deadline) {
			return tferrs.WrapErrorf(err, tferrs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, len(ipv4PrefixSetList), count, tferrs.ProviderERROR)
		}
	}
}

func (s *Service) WaitForModifyIpv4Prefix(id string, addressList []string, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)

	sort.Strings(addressList)
	for {
		ipv4PrefixSetList := make([]string, 0)
		object, err := s.DescribeEcsNetworkInterface(id)
		if err != nil {
			return tferrs.WrapError(err)
		}

		if v, ok := object["Ipv4PrefixSets"].(map[string]interface{})["Ipv4PrefixSet"]; ok {
			for _, v := range v.([]interface{}) {
				ipv4PrefixSet := v.(map[string]interface{})
				ipv4PrefixSetList = append(ipv4PrefixSetList, fmt.Sprint(ipv4PrefixSet["Ipv4Prefix"]))
			}
			sort.Strings(ipv4PrefixSetList)
			if len(ipv4PrefixSetList) != len(addressList) {
				continue
			}

			if len(ipv4PrefixSetList) == 0 {
				return nil
			}

			diff := false
			for key, value := range ipv4PrefixSetList {
				if value != addressList[key] {
					diff = true
					continue
				}
			}
			if !diff {
				return nil
			}

		} else if len(addressList) == 0 {
			return nil
		}

		if time.Now().After(deadline) {
			return tferrs.WrapErrorf(err, tferrs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, ipv4PrefixSetList, addressList, tferrs.ProviderERROR)
		}
	}
}

func (s *Service) DescribeEcsCapacityReservation(id string) (object map[string]interface{}, err error) {
	client := s.client
	if err != nil {
		return object, tferrs.WrapError(err)
	}

	request := map[string]interface{}{
		"PrivatePoolOptions.Ids": convert.ConvertListToJsonString([]interface{}{id}),
		"RegionId":               s.client.RegionId,
		"Status":                 "Active",
	}

	var response map[string]interface{}
	action := "DescribeCapacityReservations"
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		resp, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		response = resp
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"Invalid.PrivatePoolOptions.Ids"}) {
			return object, tferrs.WrapErrorf(err, tferrs.NotFoundMsg, tferrs.AlibabaCloudSdkGoERROR)
		}
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.CapacityReservationSet.CapacityReservationItem", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.CapacityReservationSet.CapacityReservationItem", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("CapacityReservation", id), tferrs.NotFoundWithResponse, response)
	}
	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *Service) EcsCapacityReservationStateRefreshFunc(d *schema.ResourceData, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsCapacityReservation(d.Id())
		if err != nil {
			if tferrs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}
		for _, failState := range failStates {
			if fmt.Sprint(object["Status"]) == failState {
				return object, fmt.Sprint(object["Status"]), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, fmt.Sprint(object["Status"])))
			}
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}

func (s *Service) DescribeEcsElasticityAssurance(id string) (object map[string]interface{}, err error) {
	client := s.client
	if err != nil {
		return object, tferrs.WrapError(err)
	}

	request := map[string]interface{}{
		"PrivatePoolOptions.Ids": convert.ConvertListToJsonString([]interface{}{id}),
		"RegionId":               s.client.RegionId,
	}

	var response map[string]interface{}
	action := "DescribeElasticityAssurances"
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		resp, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		response = resp
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if tferrs.IsExpectedErrors(err, []string{"Invalid.PrivatePoolOptions.Id"}) {
			return object, tferrs.WrapErrorf(err, tferrs.NotFoundMsg, tferrs.AlibabaCloudSdkGoERROR)
		}
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.ElasticityAssuranceSet.ElasticityAssuranceItem", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.ElasticityAssuranceSet.ElasticityAssuranceItem", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("ElasticityAssurance", id), tferrs.NotFoundWithResponse, response)
	}
	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *Service) EcsElasticityAssuranceStateRefreshFunc(d *schema.ResourceData, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsElasticityAssurance(d.Id())
		if err != nil {
			if tferrs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}
		for _, failState := range failStates {
			if fmt.Sprint(object["Status"]) == failState {
				return object, fmt.Sprint(object["Status"]), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, fmt.Sprint(object["Status"])))
			}
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}

func (s *Service) DescribeInstanceAttachmentAttribute(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceIds"] = "[\"" + id + "\"]"
	request["RegionId"] = client.RegionId
	action := "DescribeInstanceAttachmentAttributes"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Instances.Instance[*]", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Instances.Instance[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("Instance", id), tferrs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *Service) isSupportedNetworkCardIndex(instanceType string) (bool, error) {
	var response map[string]interface{}
	var err error
	action := "DescribeInstanceTypes"
	client := s.client
	request := map[string]interface{}{
		"InstanceTypes": []string{instanceType},
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
		return false, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, instanceType, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	resp, err := jsonpath.Get("$.InstanceTypes.InstanceType", response)
	if err != nil {
		return false, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, instanceType, "$.InstanceTypes.InstanceType", response)
	}

	if v, ok := resp.([]interface{}); !ok || len(v) < 1 {
		return false, nil
	}

	for _, v := range resp.([]interface{}) {
		if fmt.Sprint(v.(map[string]interface{})["InstanceTypeId"]) == instanceType {
			if _, ok := v.(map[string]interface{})["NetworkCards"]; ok {
				return true, nil
			}
		}
	}

	return false, nil
}

func (s *Service) DescribeEcsInstance(id string, additionalAttributes []string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["InstanceIds"] = convert.ConvertListToJsonString([]interface{}{id})
	request["AdditionalAttributes"] = unionInstanceAdditionalAttributes(additionalAttributes)

	action := "DescribeInstances"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(10*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Instances.Instance[*]", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Instances.Instance[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("Instance", id), tferrs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *Service) StartEcsInstance(id string) (err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id

	action := "StartInstance"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(10*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

		if err != nil {
			if tferrs.IsExpectedErrors(err, []string{"IncorrectInstanceStatus", "InvalidOperation.Conflict"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

func (s *Service) RebootEcsInstance(id string) (err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id
	request["ForceStop"] = true

	action := "RebootInstance"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(10*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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
		return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

func (s *Service) RebootEcsInstances(id []interface{}) (err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id
	request["ForceReboot"] = true

	action := "RebootInstances"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(10*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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
		return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
