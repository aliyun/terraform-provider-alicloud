package hbase

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/hbase"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceHBaseInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudHBaseInstanceCreate,
		Read:   resourceAlicloudHBaseInstanceRead,
		Update: resourceAlicloudHBaseInstanceUpdate,
		Delete: resourceAlicloudHBaseInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(60 * time.Minute),
			// A master/core instance type change keeps the cluster in
			// INSTANCE_LEVEL_MODIFY for well over an hour on the service
			// side before it returns to ACTIVATION, so the update ceiling
			// must leave room for that instead of timing out a healthy
			// resize. Users can still override it per resource.
			Update: schema.DefaultTimeout(120 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},
		CustomizeDiff: validateIpWhitelist,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(2, 128),
			},
			"zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"engine": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"hbase", "hbaseue", "bds"}, false),
				Default:      "hbase",
			},
			"engine_version": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"master_instance_type": {
				Type:     schema.TypeString,
				Required: true,
			},
			"master_instance_quantity": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"core_instance_type": {
				Type:     schema.TypeString,
				Required: true,
			},
			"core_instance_quantity": {
				Type:         schema.TypeInt,
				ValidateFunc: validation.IntAtLeast(1),
				Optional:     true,
				Default:      2,
			},
			"core_disk_type": {
				Type:             schema.TypeString,
				Optional:         true,
				ForceNew:         true,
				ValidateFunc:     validators.StringInSlice([]string{"cloud_ssd", "cloud_essd_pl1", "cloud_essd_pl0", "cloud_efficiency", "local_hdd_pro", "local_ssd_pro", ""}, false),
				DiffSuppressFunc: engineDiffSuppressFunc,
			},
			"core_disk_size": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateFunc:     validation.Any(validation.IntBetween(20, 64000), validation.IntInSlice([]int{0})),
				Default:          400,
				DiffSuppressFunc: engineDiffSuppressFunc,
			},
			"pay_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{string(PostPaid), string(PrePaid)}, false),
				Default:      PostPaid,
			},
			"duration": {
				Type:             schema.TypeInt,
				Optional:         true,
				Computed:         true,
				ValidateFunc:     validation.IntInSlice([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 24, 36}),
				DiffSuppressFunc: payTypePostPaidDiffSuppressFunc,
			},
			"auto_renew": {
				Type:             schema.TypeBool,
				Optional:         true,
				ForceNew:         true,
				Computed:         true,
				DiffSuppressFunc: payTypePostPaidDiffSuppressFunc,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"cold_storage_size": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.Any(validation.IntBetween(800, 100000000), validation.IntInSlice([]int{0})),
				Default:      0,
			},
			"maintain_start_time": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"maintain_end_time": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"deletion_protection": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			"immediate_delete_flag": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"tags": tags.TagsSchema(),
			"account": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringLenBetween(0, 128),
			},
			"password": {
				Type:         schema.TypeString,
				Optional:     true,
				Sensitive:    true,
				ValidateFunc: validation.StringLenBetween(0, 128),
			},
			"ip_white": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: whiteIpListDiffSuppressFunc,
			},
			"ip_whitelist": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"group_name": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringIsNotEmpty,
						},
						"ip_list": {
							Type:     schema.TypeSet,
							Optional: true,
							MinItems: 1,
							Elem: &schema.Schema{
								Type:         schema.TypeString,
								ValidateFunc: validation.StringIsNotEmpty,
							},
						},
						"ip_version": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringInSlice([]string{"4", "6"}, false),
						},
					},
				},
			},
			"security_groups": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"ui_proxy_conn_addrs": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"conn_addr_port": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"conn_addr": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"net_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"zk_conn_addrs": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"conn_addr_port": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"conn_addr": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"net_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"slb_conn_addrs": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"conn_addr_port": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"conn_addr": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"net_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
		},
	}
}

func checkParams(request *hbase.CreateClusterRequest) error {
	if request.Engine == "bds" && request.VSwitchId == "" {
		return errs.WrapError(errs.Error("bds is not support classic"))
	}
	return nil
}

func (s *Service) buildHBaseCreateRequest(d *schema.ResourceData, meta interface{}) (*hbase.CreateClusterRequest, error) {
	client := meta.(*connectivity.AliyunClient)
	request := hbase.CreateCreateClusterRequest()
	request.ClusterName = helper.Trim(d.Get("name").(string))
	request.RegionId = string(client.Region)
	request.ZoneId = helper.Trim(d.Get("zone_id").(string))
	request.Engine = helper.Trim(d.Get("engine").(string))
	request.EngineVersion = helper.Trim(d.Get("engine_version").(string))
	request.MasterInstanceType = helper.Trim(d.Get("master_instance_type").(string))
	request.CoreInstanceType = helper.Trim(d.Get("core_instance_type").(string))
	request.NodeCount = requests.NewInteger(d.Get("core_instance_quantity").(int))
	request.DiskType = helper.Trim(d.Get("core_disk_type").(string))
	request.DiskSize = requests.NewInteger(d.Get("core_disk_size").(int))
	request.PayType = convertHbaseInstancePayTypeRequest(d.Get("pay_type")).(string)
	if v, ok := d.GetOk("duration"); ok {
		if v.(int) > 9 {
			request.PeriodUnit = "year"
			request.Period = requests.NewInteger(v.(int) / 12)
		} else {
			request.PeriodUnit = "month"
			request.Period = requests.NewInteger(v.(int))
		}
	}

	if _, ok := d.GetOkExists("auto_renew"); ok {
		request.AutoRenewPeriod = requests.NewInteger(1)
	}

	if v, ok := d.GetOk("vpc_id"); ok {
		request.VpcId = v.(string)
	}

	if v, ok := d.GetOk("vswitch_id"); ok {
		request.VSwitchId = v.(string)
	}

	if (request.ZoneId == "" || request.VpcId == "") && request.VSwitchId != "" {
		// check vswitchId in zone
		vsw, err := s.DescribeVSwitch(request.VSwitchId)
		if err != nil {
			return nil, errs.WrapError(err)
		}

		if request.ZoneId == "" {
			request.ZoneId = vsw.ZoneId
		} else if strings.Contains(request.ZoneId, helper.MultiIzSymbol) {
			zonestr := strings.Split(strings.SplitAfter(request.ZoneId, "(")[1], ")")[0]
			if !strings.Contains(zonestr, string([]byte(vsw.ZoneId)[len(vsw.ZoneId)-1])) {
				return nil, errs.WrapError(errs.Error("The specified vswitch %s isn't in the multi zone %s.", vsw.VSwitchId, request.ZoneId))
			}
		} else if request.ZoneId != vsw.ZoneId {
			return nil, errs.WrapError(errs.Error("The specified vswitch %s isn't in the zone %s.", vsw.VSwitchId, request.ZoneId))
		}

		if request.VpcId == "" {
			request.VpcId = vsw.VpcId
		}
	}

	if d.Get("cold_storage_size").(int) < 0 {
		return nil, errs.WrapError(errs.Error("cold_storage_size=%s is invalid", d.Get("cold_storage_size")))
	}
	request.ColdStorageSize = requests.NewInteger(d.Get("cold_storage_size").(int))

	request.SecurityIPList = d.Get("ip_white").(string)
	return request, checkParams(request)
}

func resourceAlicloudHBaseInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	hBaseService := NewService(client)

	request, err := hBaseService.buildHBaseCreateRequest(d, meta)
	if err != nil {
		return errs.WrapError(err)
	}

	raw, err := client.WithHbaseClient(func(client *hbase.Client) (interface{}, error) {
		return client.CreateCluster(request)
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_hbase_instance", request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}

	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	response, _ := raw.(*hbase.CreateClusterResponse)

	d.SetId(response.ClusterId)

	stateConf := helper.BuildStateConf([]string{Hb_LAUNCHING, Hb_CREATING}, []string{Hb_ACTIVATION}, d.Timeout(schema.TimeoutCreate),
		5*time.Minute, hBaseService.HBaseClusterStateRefreshFunc(d.Id(), []string{Hb_CREATE_FAILED}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapError(err)
	}

	return resourceAlicloudHBaseInstanceUpdate(d, meta)
}

func resourceAlicloudHBaseInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	hbaseService := NewService(client)

	instance, err := hbaseService.DescribeHBaseInstance(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("name", instance["InstanceName"])
	d.Set("zone_id", instance["ZoneId"])
	d.Set("engine", instance["Engine"])
	d.Set("engine_version", instance["MajorVersion"])
	d.Set("master_instance_type", instance["MasterInstanceType"])
	d.Set("master_instance_quantity", instance["MasterNodeCount"])
	d.Set("core_instance_type", instance["CoreInstanceType"])
	d.Set("core_instance_quantity", instance["CoreNodeCount"])
	coreDiskSize, err := convert.FormatInt(instance["CoreDiskCount"])
	if err != nil {
		return err
	}
	instanceCoreDiskSize, err := convert.FormatInt(instance["CoreDiskSize"])
	if err != nil {
		return err
	}
	d.Set("core_disk_size", coreDiskSize*instanceCoreDiskSize)
	d.Set("core_disk_type", instance["CoreDiskType"])
	// Postpaid -> PostPaid
	d.Set("pay_type", convertHbaseInstancePayTypeResponse(instance["PayType"]))
	if instance["PayType"] == string(Prepaid) {
		time.Sleep(20)
		instance, err := hbaseService.DescribeHBaseInstance(d.Id())
		period, err := helper.ComputePeriodByUnit(instance["CreatedTimeUTC"], instance["ExpireTimeUTC"], d.Get("duration").(int), "Month")
		if err != nil {
			return errs.WrapError(err)
		}
		d.Set("duration", period)
	}
	// now sdk can not get right value, "auto_renew", "is_cold_storage".
	d.Set("auto_renew", instance["AutoRenewal"])
	d.Set("cold_storage_size", instance["ColdStorageSize"])
	d.Set("vpc_id", instance["VpcId"])
	d.Set("vswitch_id", instance["VswitchId"])
	d.Set("maintain_start_time", instance["MaintainStartTime"])
	d.Set("maintain_end_time", instance["MaintainEndTime"])
	d.Set("deletion_protection", instance["IsDeletionProtection"])
	// DescribeInstance returns tags wrapped as {"Tag": [{"Key": ..., "Value": ...}]},
	// with an empty inner list when the instance has no tags; unwrap the inner
	// list before conversion so the raw "Tag" value is never stored as a map entry.
	if wrapped, ok := instance["Tags"].(map[string]interface{}); ok {
		d.Set("tags", tags.TagsToMap(wrapped["Tag"]))
	} else {
		d.Set("tags", tags.TagsToMap(instance["Tags"]))
	}

	ipWhitelist, err := hbaseService.DescribeIpWhitelist(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	ipWhite := localHostIp
	ipWhitelistGroups := make([]map[string]interface{}, 0)
	for _, value := range ipWhitelist.Groups.Group {
		if value.GroupName == "default" && value.IpVersion == 4 {
			ipWhite = strings.Join(value.IpList.Ip, ",")
			continue
		}
		if len(value.IpList.Ip) == 0 {
			continue
		}
		ipWhitelistGroups = append(ipWhitelistGroups, map[string]interface{}{
			"group_name": value.GroupName,
			"ip_list":    value.IpList.Ip,
			"ip_version": convert.ConvertIntergerToString(value.IpVersion),
		})
	}
	d.Set("ip_white", ipWhite)
	if err := d.Set("ip_whitelist", ipWhitelistGroups); err != nil {
		return errs.WrapError(err)
	}

	securityGroups, err := hbaseService.DescribeSecurityGroups(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("security_groups", securityGroups.SecurityGroupIds.SecurityGroupId)

	conns, err := hbaseService.DescribeClusterConnection(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	// UiProxyConnAddrInfo
	var uiConnAddrs []map[string]interface{}
	e := map[string]interface{}{
		"conn_addr_port": conns.UiProxyConnAddrInfo.ConnAddrPort,
		"conn_addr":      conns.UiProxyConnAddrInfo.ConnAddr,
		"net_type":       conns.UiProxyConnAddrInfo.NetType,
	}
	uiConnAddrs = append(uiConnAddrs, e)
	d.Set("ui_proxy_conn_addrs", uiConnAddrs)
	// ZKConnAddrs
	var zkConnAddrs []map[string]interface{}
	for _, v := range conns.ZkConnAddrs.ZkConnAddr {
		e := map[string]interface{}{
			"conn_addr_port": v.ConnAddrPort,
			"conn_addr":      v.ConnAddr,
			"net_type":       v.NetType,
		}
		zkConnAddrs = append(zkConnAddrs, e)
	}
	d.Set("zk_conn_addrs", zkConnAddrs)
	// slbConnAddrs
	var slbConnAddrs []map[string]interface{}
	for _, v := range conns.SlbConnAddrs.SlbConnAddr {
		e := map[string]interface{}{
			"conn_addr_port": v.ConnAddrInfo.ConnAddrPort,
			"conn_addr":      v.ConnAddrInfo.ConnAddr,
			"net_type":       v.ConnAddrInfo.NetType,
		}
		slbConnAddrs = append(slbConnAddrs, e)
	}
	d.Set("slb_conn_addrs", slbConnAddrs)
	return nil
}

func validateIpWhitelist(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
	rawConfig := diff.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("ip_whitelist") {
		return nil
	}
	rawGroups := rawConfig.GetAttr("ip_whitelist")
	if rawGroups.IsNull() || !rawGroups.IsKnown() {
		return nil
	}
	knownGroups := make(map[string]struct{})
	for _, rawGroup := range rawGroups.AsValueSlice() {
		groupNameValue := rawGroup.GetAttr("group_name")
		ipVersionValue := rawGroup.GetAttr("ip_version")
		ipListValue := rawGroup.GetAttr("ip_list")
		if groupNameValue.IsNull() {
			return errs.Error("group_name must be configured for each ip_whitelist block")
		}
		if ipListValue.IsNull() || ipListValue.IsKnown() && ipListValue.LengthInt() == 0 {
			return errs.Error("ip_list must contain at least one IP address for each ip_whitelist block")
		}
		if !groupNameValue.IsKnown() || !ipVersionValue.IsKnown() {
			continue
		}
		groupName := groupNameValue.AsString()
		ipVersion := "4"
		if !ipVersionValue.IsNull() {
			ipVersion = ipVersionValue.AsString()
		}
		if groupName == "default" && ipVersion == "4" {
			return errs.Error("use ip_white to manage the default IPv4 whitelist group")
		}
		key := groupName + "|" + ipVersion
		if _, ok := knownGroups[key]; ok {
			return errs.Error("duplicate ip_whitelist block for group_name=%s and ip_version=%s", groupName, ipVersion)
		}
		knownGroups[key] = struct{}{}
	}
	return nil
}

func ipWhitelistGroups(raw interface{}) (map[string]map[string]interface{}, error) {
	groups := make(map[string]map[string]interface{})
	for _, item := range raw.(*schema.Set).List() {
		if item == nil {
			continue
		}
		group := item.(map[string]interface{})
		groupName, ok := group["group_name"].(string)
		if !ok || groupName == "" {
			return nil, errs.Error("group_name must be configured for each ip_whitelist block")
		}
		ipVersion, ok := group["ip_version"].(string)
		if !ok || ipVersion == "" {
			ipVersion = "4"
		}
		ipList, ok := group["ip_list"].(*schema.Set)
		if !ok || ipList.Len() == 0 {
			return nil, errs.Error("ip_list must contain at least one IP address for each ip_whitelist block")
		}
		if groupName == "default" && ipVersion == "4" {
			return nil, errs.Error("use ip_white to manage the default IPv4 whitelist group")
		}
		key := groupName + "|" + ipVersion
		if _, ok := groups[key]; ok {
			return nil, errs.Error("duplicate ip_whitelist block for group_name=%s and ip_version=%s", groupName, ipVersion)
		}
		groups[key] = group
	}
	return groups, nil
}

func modifyIpWhitelist(client *connectivity.AliyunClient, clusterId, groupName, ipVersion, ipList string) error {
	request := hbase.CreateModifyIpWhitelistRequest()
	request.ClusterId = clusterId
	request.GroupName = groupName
	request.IpVersion = ipVersion
	request.IpList = ipList
	raw, err := client.WithHbaseClient(func(hbaseClient *hbase.Client) (interface{}, error) {
		return hbaseClient.ModifyIpWhitelist(request)
	})
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, clusterId, request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func resourceAlicloudHBaseInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	hBaseService := NewService(client)
	d.Partial(true)
	if d.HasChange("pay_type") {
		object, err := hBaseService.DescribeHBaseInstance(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		target := strings.ToLower(d.Get("pay_type").(string))
		if strings.ToLower(object["PayType"].(string)) != target {
			request := hbase.CreateConvertInstanceRequest()
			request.ClusterId = d.Id()
			request.PayType = convertHbaseInstancePayTypeRequest(d.Get("pay_type")).(string)
			if d.Get("duration").(int) > 9 {
				request.PricingCycle = "year"
				request.Duration = requests.NewInteger(d.Get("duration").(int) / 12)
			} else {
				request.PricingCycle = "month"
				request.Duration = requests.NewInteger(d.Get("duration").(int))
			}
			// The server rejects the pay-type conversion with
			// InvalidParameter "存在处理中的订单" while an order on the
			// instance is still processing (e.g. right after creation or a
			// recent change); same transient state other products report as
			// OperationDenied.OrderProcessing. Retry until it settles with
			// a dedicated budget capped at 30 minutes (or the update
			// timeout when shorter); the state wait below uses the full
			// update timeout on its own, so in the worst case the two
			// budgets stack and exceed a single update window.
			convertTimeout := 30 * time.Minute
			if t := d.Timeout(schema.TimeoutUpdate); t < convertTimeout {
				convertTimeout = t
			}
			// ConvertInstance is a billing-order call without idempotency
			// protection: transport errors and 5xx responses fail
			// immediately instead of being retried, because the server may
			// have created the conversion order before the failure and a
			// blind resubmission would create a second order. Only the
			// order-processing rejections above (and throttling) retry.
			_, err = helper.RetryWithPolicy(context.Background(), convertTimeout,
				helper.NonIdempotentWritePolicy().WithExtraRetryable(func(err error) bool {
					return errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing", "InvalidParameter.OrderProcessing"}) ||
						strings.Contains(err.Error(), "存在处理中的订单")
				}),
				func() (interface{}, error) {
					raw, err := client.WithHbaseClient(func(hbaseClient *hbase.Client) (interface{}, error) {
						return hbaseClient.ConvertInstance(request)
					})
					if err != nil {
						// A previous attempt may have failed after the
						// server had already created the conversion order;
						// re-read the pay type and treat a conversion that
						// already took effect as success.
						if current, describeErr := hBaseService.DescribeHBaseInstance(d.Id()); describeErr == nil &&
							strings.EqualFold(convert.Interface2String(current["PayType"]), request.PayType) {
							return raw, nil
						}
						return raw, err
					}
					logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
					return raw, nil
				})
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}
			stateConf := helper.BuildStateConf([]string{}, []string{Hb_ACTIVATION}, d.Timeout(schema.TimeoutUpdate),
				2*time.Minute, hBaseService.HBaseClusterStateRefreshFunc(d.Id(), []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	if d.HasChange("ip_white") {
		if err := modifyIpWhitelist(client, d.Id(), "default", "4", d.Get("ip_white").(string)); err != nil {
			return err
		}
	}

	if d.HasChange("ip_whitelist") {
		oraw, nraw := d.GetChange("ip_whitelist")
		oldGroups, err := ipWhitelistGroups(oraw)
		if err != nil {
			return err
		}
		newGroups, err := ipWhitelistGroups(nraw)
		if err != nil {
			return err
		}
		for key, group := range oldGroups {
			if _, ok := newGroups[key]; ok {
				continue
			}
			if err := modifyIpWhitelist(client, d.Id(), group["group_name"].(string), group["ip_version"].(string), ""); err != nil {
				return err
			}
		}
		for key, group := range newGroups {
			oldGroup, ok := oldGroups[key]
			if ok && oldGroup["ip_list"].(*schema.Set).Equal(group["ip_list"].(*schema.Set)) {
				continue
			}
			ipList := convert.ConvertListToCommaSeparate(group["ip_list"].(*schema.Set).List())
			if err := modifyIpWhitelist(client, d.Id(), group["group_name"].(string), group["ip_version"].(string), ipList); err != nil {
				return err
			}
		}
	}

	if d.HasChange("security_groups") {
		request := hbase.CreateModifySecurityGroupsRequest()
		request.ClusterId = d.Id()
		securityGroups := d.Get("security_groups").(*schema.Set).List()
		if securityGroups != nil && len(securityGroups) > 0 {
			request.SecurityGroupIds = strings.Join(convert.ExpandStringList(securityGroups), ",")
		} else {
			request.SecurityGroupIds = " "
		}
		raw, err := client.WithHbaseClient(func(hbaseClient *hbase.Client) (interface{}, error) {
			return hbaseClient.ModifySecurityGroups(request)
		})
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{Hb_ACTIVATION}, d.Timeout(schema.TimeoutUpdate),
			5*time.Second, hBaseService.HBaseClusterStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("maintain_start_time") || d.HasChange("maintain_end_time") {
		request := hbase.CreateModifyInstanceMaintainTimeRequest()
		request.ClusterId = d.Id()
		request.MaintainStartTime = d.Get("maintain_start_time").(string)
		request.MaintainEndTime = d.Get("maintain_end_time").(string)

		raw, err := client.WithHbaseClient(func(client *hbase.Client) (interface{}, error) {
			return client.ModifyInstanceMaintainTime(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}

	if d.HasChange("deletion_protection") {
		if err := hBaseService.ModifyClusterDeletionProtection(d.Id(), d.Get("deletion_protection").(bool)); err != nil {
			return errs.WrapError(err)
		}
	}

	if err := hBaseService.setInstanceTags(d); err != nil {
		return errs.WrapError(err)
	}

	if d.HasChange("account") || d.HasChange("password") {
		request := hbase.CreateModifyUIAccountPasswordRequest()
		request.ClusterId = d.Id()
		request.AccountName = d.Get("account").(string)
		request.AccountPassword = d.Get("password").(string)

		raw, err := client.WithHbaseClient(func(client *hbase.Client) (interface{}, error) {
			return client.ModifyUIAccountPassword(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}

	if d.IsNewResource() {
		d.Partial(false)
		return resourceAlicloudHBaseInstanceRead(d, meta)
	}

	if d.HasChange("name") {
		request := hbase.CreateModifyInstanceNameRequest()
		request.ClusterId = d.Id()
		request.ClusterName = d.Get("name").(string)

		raw, err := client.WithHbaseClient(func(client *hbase.Client) (interface{}, error) {
			return client.ModifyInstanceName(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}

	if d.HasChange("core_instance_quantity") {
		request := hbase.CreateResizeNodeCountRequest()
		request.ClusterId = d.Id()
		request.NodeCount = requests.NewInteger(d.Get("core_instance_quantity").(int))

		raw, err := client.WithHbaseClient(func(client *hbase.Client) (interface{}, error) {
			return client.ResizeNodeCount(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		// Cumbersome operation，async call, wait for state change
		// wait instance status is running after modifying
		stateConf := helper.BuildStateConf([]string{Hb_NODE_RESIZING, HBASE_SCALE_IN}, []string{Hb_ACTIVATION}, d.Timeout(schema.TimeoutUpdate),
			5*time.Minute, hBaseService.HBaseClusterStateRefreshFunc(d.Id(), []string{Hb_NODE_RESIZING_FAILED}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}

	if d.HasChange("master_instance_type") || d.HasChange("core_instance_type") {
		request := hbase.CreateModifyInstanceTypeRequest()
		request.ClusterId = d.Id()
		typeChange := false
		if d.HasChange("master_instance_type") &&
			d.Get("engine") != "bds" && d.Get("core_instance_quantity").(int) > 1 {
			request.MasterInstanceType = d.Get("master_instance_type").(string)
			typeChange = true
		}

		if d.HasChange("core_instance_type") {
			request.CoreInstanceType = d.Get("core_instance_type").(string)
			typeChange = true
		}

		if typeChange {
			raw, err := client.WithHbaseClient(func(client *hbase.Client) (interface{}, error) {
				return client.ModifyInstanceType(request)
			})
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}
			// Cumbersome operation，async call, wait for state change
			// wait instance status is running after modifying
			stateConf := helper.BuildStateConf([]string{Hb_LEVEL_MODIFY}, []string{Hb_ACTIVATION}, d.Timeout(schema.TimeoutUpdate),
				5*time.Minute, hBaseService.HBaseClusterStateRefreshFunc(d.Id(), []string{Hb_LEVEL_MODIFY_FAILED}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapError(err)
			}
			logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		}
	}

	if d.HasChange("core_disk_size") && d.Get("engine") != "bds" {
		request := hbase.CreateResizeDiskSizeRequest()
		request.ClusterId = d.Id()
		request.NodeDiskSize = requests.NewInteger(d.Get("core_disk_size").(int))

		raw, err := client.WithHbaseClient(func(client *hbase.Client) (interface{}, error) {
			return client.ResizeDiskSize(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		// Cumbersome operation，async call, wait for state change
		// wait instance status is running after modifying
		stateConf := helper.BuildStateConf([]string{Hb_DISK_RESIZING, HBASE_SCALE_IN}, []string{Hb_ACTIVATION}, d.Timeout(schema.TimeoutUpdate),
			2*time.Minute, hBaseService.HBaseClusterStateRefreshFunc(d.Id(), []string{Hb_DISK_RESIZE_FAILED}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}

	if d.HasChange("cold_storage_size") {
		request := hbase.CreateResizeColdStorageSizeRequest()
		request.ClusterId = d.Id()
		request.ColdStorageSize = requests.NewInteger(d.Get("cold_storage_size").(int))

		raw, err := client.WithHbaseClient(func(client *hbase.Client) (interface{}, error) {
			return client.ResizeColdStorageSize(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		// Cumbersome operation，async call, wait for state change
		// wait instance status is running after modifying
		stateConf := helper.BuildStateConf([]string{Hb_HBASE_COLD_EXPANDING, HBASE_SCALE_IN}, []string{Hb_ACTIVATION}, d.Timeout(schema.TimeoutUpdate),
			10*time.Second, hBaseService.HBaseClusterStateRefreshFunc(d.Id(), []string{Hb_DISK_RESIZE_FAILED}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}

	d.Partial(false)
	return resourceAlicloudHBaseInstanceRead(d, meta)
}

func resourceAlicloudHBaseInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	hbaseService := NewService(client)

	request := hbase.CreateDeleteInstanceRequest()
	request.ClusterId = d.Id()
	if v, ok := d.GetOk("immediate_delete_flag"); ok {
		request.ImmediateDeleteFlag = requests.NewBoolean(v.(bool))
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err := retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		raw, err := client.WithHbaseClient(func(hbaseClient *hbase.Client) (interface{}, error) {
			return hbaseClient.DeleteInstance(request)
		})
		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"Instance.InvalidStatus"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		return nil
	})

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"Instance.NotFound"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}

	stateConf := helper.BuildStateConf([]string{Hb_DELETING}, []string{}, d.Timeout(schema.TimeoutDelete), 1*time.Minute, hbaseService.HBaseClusterStateRefreshFunc(d.Id(), []string{}))
	_, err = stateConf.WaitForState()
	return errs.WrapError(err)
}

func convertHbaseInstancePayTypeRequest(source interface{}) interface{} {
	switch source {
	case "PrePaid":
		return "Prepaid"
	case "PostPaid":
		return "Postpaid"
	}
	return source
}

func convertHbaseInstancePayTypeResponse(source interface{}) interface{} {
	switch source {
	case "Prepaid":
		return "PrePaid"
	case "Postpaid":
		return "PostPaid"
	}
	return source
}

// engineDiffSuppressFunc suppresses disk diffs when the engine is "bds".
func engineDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	return strings.ToLower(d.Get("engine").(string)) == "bds"
}

// payTypePostPaidDiffSuppressFunc suppresses diffs that only apply under PostPaid.
func payTypePostPaidDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	return strings.ToLower(d.Get("pay_type").(string)) == "postpaid"
}

// whiteIpListDiffSuppressFunc suppresses ip_white diffs that are just re-orderings.
func whiteIpListDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	oldArray := strings.Split(old, ",")
	newArray := strings.Split(new, ",")
	if len(oldArray) != len(newArray) {
		return false
	}
	sort.Strings(oldArray)
	sort.Strings(newArray)
	for i := range newArray {
		if newArray[i] != oldArray[i] {
			return false
		}
	}
	return true
}
