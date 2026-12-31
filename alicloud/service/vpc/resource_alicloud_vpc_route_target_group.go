package vpc

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/PaesslerAG/jsonpath"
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

var vpcRouteTargetGroupRecoveryGrace = vpcLateResponseGrace

func (s *VpcServiceV2) SetResourceTagsWithContext(ctx context.Context, d *schema.ResourceData, resourceType string) error {
	if !d.HasChange("tags") {
		return nil
	}
	client := s.client
	added, removed := tags.ParsingTags(d)
	removedTagKeys := make([]string, 0)
	for _, v := range removed {
		if !tags.IgnoredTags(v, "") {
			removedTagKeys = append(removedTagKeys, v)
		}
	}
	if len(removedTagKeys) > 0 {
		action := "UnTagResources"
		request := make(map[string]interface{})
		query := make(map[string]interface{})
		request["ResourceId.1"] = d.Id()
		request["RegionId"] = client.RegionId
		for i, key := range removedTagKeys {
			request[fmt.Sprintf("TagKey.%d", i+1)] = key
		}
		request["ResourceType"] = resourceType
		timeout := setResourceTagsTimeout(ctx, d)
		response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(timeout), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "Vpc", "2016-04-28", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	if len(added) > 0 {
		action := "TagResources"
		request := make(map[string]interface{})
		query := make(map[string]interface{})
		request["ResourceId.1"] = d.Id()
		request["RegionId"] = client.RegionId
		count := 1
		for key, value := range added {
			request[fmt.Sprintf("Tag.%d.Key", count)] = key
			request[fmt.Sprintf("Tag.%d.Value", count)] = value
			count++
		}
		request["ResourceType"] = resourceType
		timeout := setResourceTagsTimeout(ctx, d)
		response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(timeout), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "Vpc", "2016-04-28", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	return nil
}

func setResourceTagsTimeout(ctx context.Context, d *schema.ResourceData) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		return time.Until(deadline)
	}
	return d.Timeout(schema.TimeoutUpdate)
}

func (s *VpcServiceV2) ListTagResourcesWithContext(ctx context.Context, resourceId string, resourceType string) (object interface{}, err error) {
	client := s.client
	action := "ListTagResources"
	query := make(map[string]interface{})
	request := map[string]interface{}{
		"RegionId":     client.RegionId,
		"ResourceType": resourceType,
		"ResourceId.1": resourceId,
	}
	tags := make([]interface{}, 0)

	for {
		timeout := 5 * time.Minute
		if deadline, ok := ctx.Deadline(); ok {
			timeout = time.Until(deadline)
		}
		response, callErr := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(timeout), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "Vpc", "2016-04-28", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if callErr != nil {
			err = errs.WrapErrorf(callErr, errs.DefaultErrorMsg, resourceId, action, errs.AlibabaCloudSdkGoERROR)
			return
		}
		v, parseErr := jsonpath.Get("$.TagResources.TagResource", response)
		if parseErr != nil {
			err = errs.WrapErrorf(errs.WrapErrorf(parseErr, errs.FailedGetAttributeMsg, resourceId, "$.TagResources.TagResource", response), errs.DefaultErrorMsg, resourceId, action, errs.AlibabaCloudSdkGoERROR)
			return
		}
		if v != nil {
			tags = append(tags, v.([]interface{})...)
		}
		nextToken, ok := response["NextToken"].(string)
		if !ok || nextToken == "" {
			break
		}
		request["NextToken"] = nextToken
	}

	return tags, nil
}

func (s *VpcServiceV2) DescribeVpcRouteTargetGroupWithContext(ctx context.Context, id string) (object map[string]interface{}, err error) {
	client := s.client
	action := "GetRouteTargetGroup"
	request := map[string]interface{}{
		"RouteTargetGroupId": id,
		"RegionId":           client.RegionId,
		"ClientToken":        helper.BuildClientToken(action),
	}
	query := make(map[string]interface{})
	timeout := 1 * time.Minute
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
	}
	response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(timeout), helper.DefaultReadPolicy().WithExtraCodes("TaskConflict"), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "Vpc", "2016-04-28", action, query, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.RouteTargetGroup"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("RouteTargetGroup", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

func (s *VpcServiceV2) VpcRouteTargetGroupStateRefreshFuncWithContext(ctx context.Context, id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.VpcRouteTargetGroupStateRefreshFuncWithApi(id, field, failStates, func(id string) (map[string]interface{}, error) {
		return s.DescribeVpcRouteTargetGroupWithContext(ctx, id)
	})
}

func ResourceAliCloudVpcRouteTargetGroup() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudVpcRouteTargetGroupCreate,
		Read:   resourceAliCloudVpcRouteTargetGroupRead,
		Update: resourceAliCloudVpcRouteTargetGroupUpdate,
		Delete: resourceAliCloudVpcRouteTargetGroupDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"config_mode": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Active-Standby"}, false),
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ip_version": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"IPv4", "DualStack"}, false),
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"route_target_group_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"route_target_group_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"route_target_member_list": {
				Type:     schema.TypeSet,
				Required: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"member_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"member_type": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validators.StringInSlice([]string{"GatewayLoadBalancerEndpoint"}, false),
						},
						"enable_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"health_check_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"weight": {
							Type:     schema.TypeInt,
							Required: true,
						},
					},
				},
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"vpc_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func resourceAliCloudVpcRouteTargetGroupCreate(d *schema.ResourceData, meta interface{}) error {
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutCreate))
	defer cancel()
	return resourceAliCloudVpcRouteTargetGroupCreateWithContext(opCtx, d, meta)
}

func resourceAliCloudVpcRouteTargetGroupCreateWithContext(opCtx context.Context, d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateRouteTargetGroup"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RegionId"] = client.RegionId

	if v, ok := d.GetOk("route_target_group_name"); ok {
		request["RouteTargetGroupName"] = v
	}
	if v, ok := d.GetOk("route_target_member_list"); ok {
		routeTargetMemberListMapsArray := make([]interface{}, 0)
		for _, dataLoop := range convert.ConvertToInterfaceArray(v) {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["Weight"] = dataLoopTmp["weight"]
			dataLoopMap["MemberType"] = dataLoopTmp["member_type"]
			dataLoopMap["MemberId"] = dataLoopTmp["member_id"]
			routeTargetMemberListMapsArray = append(routeTargetMemberListMapsArray, dataLoopMap)
		}
		request["RouteTargetMemberList"] = routeTargetMemberListMapsArray
	}

	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request["Tags"] = tagsMap
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("route_target_group_description"); ok {
		request["RouteTargetGroupDescription"] = v
	}
	// IpVersion defaults to IPv4 server-side (hasServerDefaultValue); only send
	// it when the user explicitly set it, mirroring the other GetOk-gated
	// optional create params.
	if v, ok := d.GetOk("ip_version"); ok {
		request["IpVersion"] = v
	}
	request["VpcId"] = d.Get("vpc_id")
	request["ConfigMode"] = d.Get("config_mode")
	request["ClientToken"] = helper.BuildClientToken(action)
	deadline, _ := opCtx.Deadline()
	response, err = vpcRetryWithLateResponseGrace(opCtx, client.GetRetryTimeout(time.Until(deadline)), vpcRouteTargetGroupRecoveryGrace, helper.DefaultWritePolicy().WithExtraCodes("TaskConflict", "ResourceNotFound.GatewayLoadBalancerEndpoint", "IncorrectStatus.Ipv6Address"), func(ctx context.Context) (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContext(ctx, "Vpc", "2016-04-28", action, query, request)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_vpc_route_target_group", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["RouteTargetGroupId"]))

	waitCtx := opCtx
	waitDeadline := deadline
	if opCtx.Err() != nil {
		if d.HasChange("tags") {
			return fmt.Errorf("CreateRouteTargetGroup succeeded with ID %s after the operation deadline, but applying tags remains pending", d.Id())
		}
		var recoveryCancel context.CancelFunc
		waitCtx, recoveryCancel = context.WithTimeout(context.Background(), vpcRouteTargetGroupRecoveryGrace)
		defer recoveryCancel()
		waitDeadline = time.Now().Add(vpcRouteTargetGroupRecoveryGrace)
	}

	vpcServiceV2 := VpcServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Available", "Switched", "Unavailable", "Abnormal"}, time.Until(waitDeadline), 10*time.Second, vpcServiceV2.VpcRouteTargetGroupStateRefreshFuncWithContext(waitCtx, d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForStateContext(waitCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	// GetRouteTargetGroup does not return Tags (confirmed via ACC tf-debug),
	// so the Tags parameter carried in the CreateRouteTargetGroup request is
	// not observable through the Get response the Read maps. Apply tags
	// through the dedicated tagging API (TagResources, via SetResourceTags) —
	// the same path Update uses — so the Read (which fetches tags via
	// ListTagResources, the strongly-consistent tagging service) observes the
	// configured tags right after create. This mirrors the Create-tag pattern
	// used by alb/alidns/arms resources in this provider.
	if d.HasChange("tags") {
		if err := vpcServiceV2.SetResourceTagsWithContext(waitCtx, d, "ROUTETARGETGROUP"); err != nil {
			return errs.WrapError(err)
		}
	}

	return resourceAliCloudVpcRouteTargetGroupReadWithContext(waitCtx, d, meta)
}

func resourceAliCloudVpcRouteTargetGroupRead(d *schema.ResourceData, meta interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutRead))
	defer cancel()
	return resourceAliCloudVpcRouteTargetGroupReadWithContext(ctx, d, meta)
}

func resourceAliCloudVpcRouteTargetGroupReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	vpcServiceV2 := VpcServiceV2{client}

	objectRaw, err := vpcServiceV2.DescribeVpcRouteTargetGroupWithContext(ctx, d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_vpc_route_target_group DescribeVpcRouteTargetGroup Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("config_mode", objectRaw["ConfigMode"])
	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("ip_version", objectRaw["IpVersion"])
	d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	d.Set("route_target_group_description", objectRaw["RouteTargetGroupDescription"])
	d.Set("route_target_group_name", objectRaw["RouteTargetGroupName"])
	d.Set("status", objectRaw["Status"])
	d.Set("vpc_id", objectRaw["VpcId"])

	routeTargetMemberListRaw := objectRaw["RouteTargetMemberList"]
	routeTargetMemberListMaps := make([]map[string]interface{}, 0)
	if routeTargetMemberListRaw != nil {
		for _, routeTargetMemberListChildRaw := range convert.ConvertToInterfaceArray(routeTargetMemberListRaw) {
			routeTargetMemberListMap := make(map[string]interface{})
			routeTargetMemberListChildRaw := routeTargetMemberListChildRaw.(map[string]interface{})
			routeTargetMemberListMap["enable_status"] = routeTargetMemberListChildRaw["EnableStatus"]
			routeTargetMemberListMap["health_check_status"] = routeTargetMemberListChildRaw["HealthCheckStatus"]
			routeTargetMemberListMap["member_id"] = routeTargetMemberListChildRaw["MemberId"]
			routeTargetMemberListMap["member_type"] = routeTargetMemberListChildRaw["MemberType"]
			routeTargetMemberListMap["weight"] = routeTargetMemberListChildRaw["Weight"]

			routeTargetMemberListMaps = append(routeTargetMemberListMaps, routeTargetMemberListMap)
		}
	}
	if err := d.Set("route_target_member_list", routeTargetMemberListMaps); err != nil {
		return err
	}
	// GetRouteTargetGroup does not return Tags (confirmed via ACC tf-debug:
	// the Get response omits the Tags field even after tags are applied, and
	// the Tags parameter sent in CreateRouteTargetGroup is likewise not
	// reflected in subsequent Get responses). Reading tags from
	// objectRaw["Tags"] therefore always yields an empty set and produces a
	// spurious plan diff after create/update-with-tags. Fetch tags via the
	// dedicated tagging API (ListTagResources) — the same tagging service
	// SetResourceTags writes to — which is the reliable tag source for this
	// resource.
	tagsMaps, err := vpcServiceV2.ListTagResourcesWithContext(ctx, d.Id(), "ROUTETARGETGROUP")
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("tags", tags.TagsToMap(tagsMaps))

	return nil
}

func resourceAliCloudVpcRouteTargetGroupUpdate(d *schema.ResourceData, meta interface{}) error {
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	return resourceAliCloudVpcRouteTargetGroupUpdateWithContext(opCtx, d, meta)
}

func resourceAliCloudVpcRouteTargetGroupUpdateWithContext(opCtx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	deadline, _ := opCtx.Deadline()
	tailCtx := opCtx
	tailDeadline := deadline

	var err error
	action := "UpdateRouteTargetGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["RouteTargetGroupId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if d.HasChange("route_target_group_name") {
		update = true
		request["RouteTargetGroupName"] = d.Get("route_target_group_name")
	}

	// Only send RouteTargetMemberList when the member configuration
	// actually changed. UpdateRouteTargetGroup forbids updating an
	// already-enabled member (OperationDenied.UpdateEnableRouteTargetMember)
	// and weight is immutable, so re-sending the unchanged list on a
	// name/description update would needlessly risk rejection. Send the
	// list only when it changed; switching active/standby is a separate
	// operation (SwitchActiveRouteTarget) not covered by this update path.
	if d.HasChange("route_target_member_list") {
		update = true
		routeTargetMemberListMapsArray := make([]interface{}, 0)
		for _, dataLoop := range convert.ConvertToInterfaceArray(d.Get("route_target_member_list")) {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["Weight"] = dataLoopTmp["weight"]
			dataLoopMap["MemberType"] = dataLoopTmp["member_type"]
			dataLoopMap["MemberId"] = dataLoopTmp["member_id"]
			routeTargetMemberListMapsArray = append(routeTargetMemberListMapsArray, dataLoopMap)
		}
		request["RouteTargetMemberList"] = routeTargetMemberListMapsArray
	}

	if d.HasChange("route_target_group_description") {
		update = true
		request["RouteTargetGroupDescription"] = d.Get("route_target_group_description")
	}

	if d.HasChange("ip_version") {
		update = true
		request["IpVersion"] = d.Get("ip_version")
	}

	if update {
		response, err = vpcRetryWithLateResponseGrace(opCtx, client.GetRetryTimeout(time.Until(deadline)), vpcRouteTargetGroupRecoveryGrace, helper.DefaultWritePolicy().WithExtraCodes("TaskConflict", "ResourceNotFound.GatewayLoadBalancerEndpoint", "IncorrectStatus.Ipv6Address", "IncorrectStatus.RouteEntry", "IncorrectStatus.RouteTargetGroup"), func(ctx context.Context) (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(ctx, "Vpc", "2016-04-28", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		waitCtx := opCtx
		waitDeadline := deadline
		if opCtx.Err() != nil {
			if d.HasChange("resource_group_id") || d.HasChange("tags") {
				return fmt.Errorf("UpdateRouteTargetGroup succeeded for %s after the operation deadline, but resource group or tag updates remain pending", d.Id())
			}
			var recoveryCancel context.CancelFunc
			waitCtx, recoveryCancel = context.WithTimeout(context.Background(), vpcRouteTargetGroupRecoveryGrace)
			defer recoveryCancel()
			waitDeadline = time.Now().Add(vpcRouteTargetGroupRecoveryGrace)
		}
		tailCtx = waitCtx
		tailDeadline = waitDeadline
		vpcServiceV2 := VpcServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Available", "Switched", "Unavailable", "Abnormal"}, time.Until(waitDeadline), 5*time.Second, vpcServiceV2.VpcRouteTargetGroupStateRefreshFuncWithContext(waitCtx, d.Id(), "Status", []string{}))
		if _, err := stateConf.WaitForStateContext(waitCtx); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "MoveResourceGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ResourceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if _, ok := d.GetOk("resource_group_id"); ok && d.HasChange("resource_group_id") {
		update = true
	}
	request["NewResourceGroupId"] = d.Get("resource_group_id")
	request["ResourceType"] = "ROUTETARGETGROUP"
	if update {
		if err := tailCtx.Err(); err != nil {
			return fmt.Errorf("resource group update for %s remains pending after the operation deadline: %w", d.Id(), err)
		}
		response, err = helper.RetryWithPolicy(tailCtx, client.GetRetryTimeout(time.Until(tailDeadline)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(tailCtx, "Vpc", "2016-04-28", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("tags") {
		if err := tailCtx.Err(); err != nil {
			return fmt.Errorf("tag update for %s remains pending after the operation deadline: %w", d.Id(), err)
		}
		vpcServiceV2 := VpcServiceV2{client}
		if err := vpcServiceV2.SetResourceTagsWithContext(tailCtx, d, "ROUTETARGETGROUP"); err != nil {
			return errs.WrapError(err)
		}
	}
	return resourceAliCloudVpcRouteTargetGroupReadWithContext(tailCtx, d, meta)
}

func resourceAliCloudVpcRouteTargetGroupDelete(d *schema.ResourceData, meta interface{}) error {
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutDelete))
	defer cancel()
	return resourceAliCloudVpcRouteTargetGroupDeleteWithContext(opCtx, d, meta)
}

func resourceAliCloudVpcRouteTargetGroupDeleteWithContext(opCtx context.Context, d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteRouteTargetGroup"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RouteTargetGroupId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	deadline, _ := opCtx.Deadline()
	response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy().WithExtraCodes("TaskConflict", "IncorrectStatus.RouteTargetGroup"), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContext(opCtx, "Vpc", "2016-04-28", action, query, request)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.RouteTargetGroup"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	vpcServiceV2 := VpcServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{""}, time.Until(deadline), 5*time.Second, vpcServiceV2.VpcRouteTargetGroupStateRefreshFuncWithContext(opCtx, d.Id(), "$.RouteTargetGroupId", []string{}))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
