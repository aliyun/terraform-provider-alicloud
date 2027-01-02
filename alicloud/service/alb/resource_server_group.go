package alb

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// AddServersToServerGroup and RemoveServersFromServerGroup accept at most
// 200 servers per call, so larger changes must be split into batches.
const albServerGroupServersAPIMaxItems = 200

// UpdateServerGroupServersAttribute accepts at most 40 servers per call
// ("单次调用最多支持传入40个服务器" in the API contract) even though the
// published schema maxItems is 200; larger attribute updates are split into
// batches of this size.
const albServerGroupServersAttributeUpdateMaxItems = 40

func ResourceServerGroup() *schema.Resource {
	return &schema.Resource{
		Create:        resourceServerGroupCreate,
		Read:          resourceServerGroupRead,
		Update:        resourceServerGroupUpdate,
		Delete:        resourceServerGroupDelete,
		CustomizeDiff: resourceAlbServerGroupCustomizeDiff,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"connection_drain_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"connection_drain_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"connection_drain_timeout": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"cross_zone_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"health_check_config": {
				Type:     schema.TypeList,
				Required: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"health_check_interval": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(0, 50),
						},
						"health_check_connect_port": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(0, 65535),
						},
						"health_check_codes": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"unhealthy_threshold": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(2, 10),
						},
						"health_check_method": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"GET", "POST", "HEAD"}, false),
						},
						"health_check_host": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"health_check_path": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"healthy_threshold": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(2, 10),
						},
						"health_check_protocol": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"HTTP", "HTTPS", "TCP", "GRPC"}, false),
						},
						"health_check_http_version": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"HTTP1.0", "HTTP1.1"}, false),
						},
						"health_check_enabled": {
							Type:     schema.TypeBool,
							Required: true,
						},
						"health_check_timeout": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(0, 300),
						},
					},
				},
			},
			"health_check_template_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"ip_version_affinity_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"NonAffinity", "Affinity"}, false),
			},
			"ipv6_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"protocol": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"HTTP", "HTTPS", "GRPC"}, false),
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"scheduler": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Wrr", "Wlc", "Sch", "Uch"}, false),
			},
			"server_group_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"server_group_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"servers": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"server_type": {
							Type:     schema.TypeString,
							Required: true,
						},
						"description": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"server_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"port": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validators.IntBetween(0, 65535),
						},
						"server_ip": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"remote_ip_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"server_group_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"weight": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"service_name": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},
			"slow_start_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"slow_start_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"slow_start_duration": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"sticky_session_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"cookie": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"cookie_timeout": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(0, 86400),
						},
						"sticky_session_type": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"Insert", "Server"}, false),
						},
						"sticky_session_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
						},
					},
				},
			},
			"tags": tags.TagsSchema(),
			"uch_config": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"QueryString"}, false),
						},
						"value": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"upstream_keepalive_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
		},
	}
}

func resourceServerGroupCreate(d *schema.ResourceData, meta interface{}) error {

	if err := validateServerGroupAffinityMode(d, true); err != nil {
		return err
	}

	client := meta.(*client.AliyunClient)

	action := "CreateServerGroup"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	request["ClientToken"] = helper.BuildClientToken(action)

	dataList := make(map[string]interface{})

	if v := d.Get("sticky_session_config"); !helper.IsNil(v) {
		cookieTimeout1, _ := jsonpath.Get("$[0].cookie_timeout", v)
		if cookieTimeout1 != nil && cookieTimeout1 != "" && cookieTimeout1.(int) > 0 {
			dataList["CookieTimeout"] = cookieTimeout1
		}
		cookie1, _ := jsonpath.Get("$[0].cookie", v)
		if cookie1 != nil && cookie1 != "" {
			dataList["Cookie"] = cookie1
		}
		stickySessionEnabled1, _ := jsonpath.Get("$[0].sticky_session_enabled", v)
		if stickySessionEnabled1 != nil && stickySessionEnabled1 != "" {
			dataList["StickySessionEnabled"] = stickySessionEnabled1
		}
		stickySessionType1, _ := jsonpath.Get("$[0].sticky_session_type", v)
		if stickySessionType1 != nil && stickySessionType1 != "" {
			dataList["StickySessionType"] = stickySessionType1
		}

		request["StickySessionConfig"] = dataList
	} else if v, ok := d.GetOk("server_group_type"); !ok || v == "Instance" || v == "Ip" {
		// ALB requires StickySessionEnabled for Instance/Ip server groups even when session
		// persistence is not configured; omitting the whole block fails with MissingParam.StickySession.
		request["StickySessionConfig"] = map[string]interface{}{
			"StickySessionEnabled": false,
		}
	}

	dataList1 := make(map[string]interface{})

	if v := d.Get("health_check_config"); v != nil {
		healthCheckCodes1, _ := jsonpath.Get("$[0].health_check_codes", v)
		if healthCheckCodes1 != nil && healthCheckCodes1 != "" {
			dataList1["HealthCheckCodes"] = healthCheckCodes1
		}
		healthCheckHost1, _ := jsonpath.Get("$[0].health_check_host", v)
		if healthCheckHost1 != nil && healthCheckHost1 != "" {
			dataList1["HealthCheckHost"] = healthCheckHost1
		}
		healthCheckPath1, _ := jsonpath.Get("$[0].health_check_path", v)
		if healthCheckPath1 != nil && healthCheckPath1 != "" {
			dataList1["HealthCheckPath"] = healthCheckPath1
		}
		healthCheckEnabled1, _ := jsonpath.Get("$[0].health_check_enabled", v)
		if healthCheckEnabled1 != nil && healthCheckEnabled1 != "" {
			dataList1["HealthCheckEnabled"] = healthCheckEnabled1
		}
		healthCheckTimeout1, _ := jsonpath.Get("$[0].health_check_timeout", v)
		if healthCheckTimeout1 != nil && healthCheckTimeout1 != "" && healthCheckTimeout1.(int) > 0 {
			dataList1["HealthCheckTimeout"] = healthCheckTimeout1
		}
		unhealthyThreshold1, _ := jsonpath.Get("$[0].unhealthy_threshold", v)
		if unhealthyThreshold1 != nil && unhealthyThreshold1 != "" && unhealthyThreshold1.(int) > 0 {
			dataList1["UnhealthyThreshold"] = unhealthyThreshold1
		}
		healthCheckInterval1, _ := jsonpath.Get("$[0].health_check_interval", v)
		if healthCheckInterval1 != nil && healthCheckInterval1 != "" && healthCheckInterval1.(int) > 0 {
			dataList1["HealthCheckInterval"] = healthCheckInterval1
		}
		healthCheckConnectPort1, _ := jsonpath.Get("$[0].health_check_connect_port", v)
		if healthCheckConnectPort1 != nil && healthCheckConnectPort1 != "" {
			dataList1["HealthCheckConnectPort"] = healthCheckConnectPort1
		}
		healthCheckHttpVersion1, _ := jsonpath.Get("$[0].health_check_http_version", v)
		if healthCheckHttpVersion1 != nil && healthCheckHttpVersion1 != "" {
			dataList1["HealthCheckHttpVersion"] = healthCheckHttpVersion1
		}
		healthCheckMethod1, _ := jsonpath.Get("$[0].health_check_method", v)
		if healthCheckMethod1 != nil && healthCheckMethod1 != "" {
			dataList1["HealthCheckMethod"] = healthCheckMethod1
		}
		healthCheckProtocol1, _ := jsonpath.Get("$[0].health_check_protocol", v)
		if healthCheckProtocol1 != nil && healthCheckProtocol1 != "" {
			dataList1["HealthCheckProtocol"] = healthCheckProtocol1
		}
		healthyThreshold1, _ := jsonpath.Get("$[0].healthy_threshold", v)
		if healthyThreshold1 != nil && healthyThreshold1 != "" && healthyThreshold1.(int) > 0 {
			dataList1["HealthyThreshold"] = healthyThreshold1
		}

		request["HealthCheckConfig"] = dataList1
	}

	if v, ok := d.GetOk("protocol"); ok {
		request["Protocol"] = v
	}
	dataList2 := make(map[string]interface{})

	if v := d.Get("slow_start_config"); !helper.IsNil(v) {
		slowStartEnabled1, _ := jsonpath.Get("$[0].slow_start_enabled", v)
		if slowStartEnabled1 != nil && slowStartEnabled1 != "" {
			dataList2["SlowStartEnabled"] = slowStartEnabled1
		}
		slowStartDuration1, _ := jsonpath.Get("$[0].slow_start_duration", v)
		if slowStartDuration1 != nil && slowStartDuration1 != "" {
			dataList2["SlowStartDuration"] = slowStartDuration1
		}

		request["SlowStartConfig"] = dataList2
	}

	request["ServerGroupName"] = d.Get("server_group_name")
	if v, ok := d.GetOk("server_group_type"); ok {
		request["ServerGroupType"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request["Tags"] = tagsMap
	}

	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	dataList3 := make(map[string]interface{})

	if v := d.Get("connection_drain_config"); !helper.IsNil(v) {
		connectionDrainEnabled1, _ := jsonpath.Get("$[0].connection_drain_enabled", v)
		if connectionDrainEnabled1 != nil && connectionDrainEnabled1 != "" {
			dataList3["ConnectionDrainEnabled"] = connectionDrainEnabled1
		}
		connectionDrainTimeout1, _ := jsonpath.Get("$[0].connection_drain_timeout", v)
		if connectionDrainTimeout1 != nil && connectionDrainTimeout1 != "" {
			dataList3["ConnectionDrainTimeout"] = connectionDrainTimeout1
		}

		request["ConnectionDrainConfig"] = dataList3
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	dataList4 := make(map[string]interface{})

	if v := d.Get("uch_config"); v != nil {
		value2, _ := jsonpath.Get("$[0].value", v)
		if value2 != nil && value2 != "" {
			dataList4["Value"] = value2
		}
		type1, _ := jsonpath.Get("$[0].type", v)
		if type1 != nil && type1 != "" {
			dataList4["Type"] = type1
		}

		request["UchConfig"] = dataList4
	}

	if v, ok := d.GetOk("scheduler"); ok {
		request["Scheduler"] = v
	}
	if v, ok := d.GetOkExists("upstream_keepalive_enabled"); ok {
		request["UpstreamKeepaliveEnabled"] = v
	}
	if v, ok := d.GetOkExists("ipv6_enabled"); ok {
		request["Ipv6Enabled"] = v
	}
	if serverGroupAffinityConfiguredInRawConfig(d.GetRawConfig()) {
		if v, ok := d.GetOk("ip_version_affinity_mode"); ok {
			request["IpVersionAffinityMode"] = v
		}
	}
	if v, ok := d.GetOk("vpc_id"); ok {
		request["VpcId"] = v
	}
	if v, ok := d.GetOk("service_name"); ok {
		request["ServiceName"] = v
	}
	if v, ok := d.GetOkExists("cross_zone_enabled"); ok {
		request["CrossZoneEnabled"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"SystemBusy", "OperationFailed.ResourceGroupStatusCheckFail", "IdempotenceProcessing"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_alb_server_group", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["ServerGroupId"]))

	albServiceV2 := AlbServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutCreate), 0, albServiceV2.AlbServerGroupStateRefreshFunc(d.Id(), "ServerGroupStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceServerGroupUpdate(d, meta)
}

func resourceServerGroupRead(d *schema.ResourceData, meta interface{}) error {
	return resourceServerGroupReadEx(d, meta, nil)
}

// resourceServerGroupReadEx additionally reports, via serversReadErr, the
// error when ListServerGroupServers fails with a not-found error that the
// read semantics swallow into an empty servers list. ListServerGroupServers
// returns not-found for the server group entity itself (an empty server list
// is a successful response), so callers that persist the refreshed state must
// not treat the swallowed read as "no servers".
func resourceServerGroupReadEx(d *schema.ResourceData, meta interface{}, serversReadErr *error) error {
	return resourceServerGroupReadExWithContext(d, meta, nil, serversReadErr)
}

func resourceServerGroupReadExWithContext(d *schema.ResourceData, meta interface{}, opCtx context.Context, serversReadErr *error) error {
	client := meta.(*client.AliyunClient)
	albServiceV2 := AlbServiceV2{client}

	var objectRaw map[string]interface{}
	var err error
	if opCtx == nil {
		objectRaw, err = albServiceV2.DescribeAlbServerGroup(d.Id())
	} else {
		objectRaw, err = albServiceV2.DescribeAlbServerGroupWithContext(opCtx, d.Id())
	}
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_alb_server_group DescribeAlbServerGroup Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("cross_zone_enabled", objectRaw["CrossZoneEnabled"])
	d.Set("ipv6_enabled", objectRaw["Ipv6Enabled"])
	d.Set("ip_version_affinity_mode", objectRaw["IpVersionAffinityMode"])
	d.Set("protocol", objectRaw["Protocol"])
	d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	d.Set("scheduler", objectRaw["Scheduler"])
	d.Set("server_group_name", objectRaw["ServerGroupName"])
	d.Set("server_group_type", objectRaw["ServerGroupType"])
	d.Set("service_name", objectRaw["ServiceName"])
	d.Set("status", objectRaw["ServerGroupStatus"])
	d.Set("upstream_keepalive_enabled", objectRaw["UpstreamKeepaliveEnabled"])
	d.Set("vpc_id", objectRaw["VpcId"])

	connectionDrainConfigMaps := make([]map[string]interface{}, 0)
	connectionDrainConfigMap := make(map[string]interface{})
	connectionDrainConfigRaw := make(map[string]interface{})
	if objectRaw["ConnectionDrainConfig"] != nil {
		connectionDrainConfigRaw = objectRaw["ConnectionDrainConfig"].(map[string]interface{})
	}
	if len(connectionDrainConfigRaw) > 0 {
		connectionDrainConfigMap["connection_drain_enabled"] = connectionDrainConfigRaw["ConnectionDrainEnabled"]
		connectionDrainConfigMap["connection_drain_timeout"] = connectionDrainConfigRaw["ConnectionDrainTimeout"]

		connectionDrainConfigMaps = append(connectionDrainConfigMaps, connectionDrainConfigMap)
	}
	if err := d.Set("connection_drain_config", connectionDrainConfigMaps); err != nil {
		return err
	}
	healthCheckConfigMaps := make([]map[string]interface{}, 0)
	healthCheckConfigMap := make(map[string]interface{})
	healthCheckConfigRaw := make(map[string]interface{})
	if objectRaw["HealthCheckConfig"] != nil {
		healthCheckConfigRaw = objectRaw["HealthCheckConfig"].(map[string]interface{})
	}
	if len(healthCheckConfigRaw) > 0 {
		healthCheckConfigMap["health_check_connect_port"] = healthCheckConfigRaw["HealthCheckConnectPort"]
		healthCheckConfigMap["health_check_enabled"] = healthCheckConfigRaw["HealthCheckEnabled"]
		healthCheckConfigMap["health_check_host"] = healthCheckConfigRaw["HealthCheckHost"]
		healthCheckConfigMap["health_check_http_version"] = healthCheckConfigRaw["HealthCheckHttpVersion"]
		healthCheckConfigMap["health_check_interval"] = healthCheckConfigRaw["HealthCheckInterval"]
		healthCheckConfigMap["health_check_method"] = healthCheckConfigRaw["HealthCheckMethod"]
		healthCheckConfigMap["health_check_path"] = healthCheckConfigRaw["HealthCheckPath"]
		healthCheckConfigMap["health_check_protocol"] = healthCheckConfigRaw["HealthCheckProtocol"]
		healthCheckConfigMap["health_check_timeout"] = healthCheckConfigRaw["HealthCheckTimeout"]
		healthCheckConfigMap["healthy_threshold"] = healthCheckConfigRaw["HealthyThreshold"]
		healthCheckConfigMap["unhealthy_threshold"] = healthCheckConfigRaw["UnhealthyThreshold"]

		healthCheckCodesRaw := make([]interface{}, 0)
		if healthCheckConfigRaw["HealthCheckCodes"] != nil {
			healthCheckCodesRaw = convert.ConvertToInterfaceArray(healthCheckConfigRaw["HealthCheckCodes"])
		}

		healthCheckConfigMap["health_check_codes"] = healthCheckCodesRaw
		healthCheckConfigMaps = append(healthCheckConfigMaps, healthCheckConfigMap)
	}
	if err := d.Set("health_check_config", healthCheckConfigMaps); err != nil {
		return err
	}
	slowStartConfigMaps := make([]map[string]interface{}, 0)
	slowStartConfigMap := make(map[string]interface{})
	slowStartConfigRaw := make(map[string]interface{})
	if objectRaw["SlowStartConfig"] != nil {
		slowStartConfigRaw = objectRaw["SlowStartConfig"].(map[string]interface{})
	}
	if len(slowStartConfigRaw) > 0 {
		slowStartConfigMap["slow_start_duration"] = slowStartConfigRaw["SlowStartDuration"]
		slowStartConfigMap["slow_start_enabled"] = slowStartConfigRaw["SlowStartEnabled"]

		slowStartConfigMaps = append(slowStartConfigMaps, slowStartConfigMap)
	}
	if err := d.Set("slow_start_config", slowStartConfigMaps); err != nil {
		return err
	}
	stickySessionConfigMaps := make([]map[string]interface{}, 0)
	stickySessionConfigMap := make(map[string]interface{})
	stickySessionConfigRaw := make(map[string]interface{})
	if objectRaw["StickySessionConfig"] != nil {
		stickySessionConfigRaw = objectRaw["StickySessionConfig"].(map[string]interface{})
	}
	if len(stickySessionConfigRaw) > 0 {
		stickySessionConfigMap["cookie"] = stickySessionConfigRaw["Cookie"]
		stickySessionConfigMap["cookie_timeout"] = stickySessionConfigRaw["CookieTimeout"]
		stickySessionConfigMap["sticky_session_enabled"] = stickySessionConfigRaw["StickySessionEnabled"]
		stickySessionConfigMap["sticky_session_type"] = stickySessionConfigRaw["StickySessionType"]

		stickySessionConfigMaps = append(stickySessionConfigMaps, stickySessionConfigMap)
	}
	if err := d.Set("sticky_session_config", stickySessionConfigMaps); err != nil {
		return err
	}
	tagsMaps := objectRaw["Tags"]
	d.Set("tags", tags.TagsToMap(tagsMaps))
	uchConfigMaps := make([]map[string]interface{}, 0)
	uchConfigMap := make(map[string]interface{})
	uchConfigRaw := make(map[string]interface{})
	if objectRaw["UchConfig"] != nil {
		uchConfigRaw = objectRaw["UchConfig"].(map[string]interface{})
	}
	if len(uchConfigRaw) > 0 {
		uchConfigMap["type"] = uchConfigRaw["Type"]
		uchConfigMap["value"] = uchConfigRaw["Value"]

		uchConfigMaps = append(uchConfigMaps, uchConfigMap)
	}
	if err := d.Set("uch_config", uchConfigMaps); err != nil {
		return err
	}

	if opCtx == nil {
		objectRaw, err = albServiceV2.DescribeServerGroupListServerGroupServers(d.Id())
	} else {
		objectRaw, err = albServiceV2.DescribeServerGroupListServerGroupServersWithContext(opCtx, d.Id())
	}
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_alb_server_group ListServerGroupServers Failed!!! %s", err)
			if serversReadErr != nil {
				*serversReadErr = err
			}
		} else {
			return errs.WrapError(err)
		}
	}

	serversRaw, _ := jsonpath.Get("$.Servers", objectRaw)

	serversMaps := make([]map[string]interface{}, 0)
	if serversRaw != nil {
		for _, serversChildRaw := range convert.ConvertToInterfaceArray(serversRaw) {
			serversMap := make(map[string]interface{})
			serversChildRaw := serversChildRaw.(map[string]interface{})
			serversMap["description"] = serversChildRaw["Description"]
			serversMap["remote_ip_enabled"] = serversChildRaw["RemoteIpEnabled"]
			serversMap["server_group_id"] = serversChildRaw["ServerGroupId"]
			serversMap["server_id"] = serversChildRaw["ServerId"]
			serversMap["server_ip"] = serversChildRaw["ServerIp"]
			serversMap["server_type"] = serversChildRaw["ServerType"]
			serversMap["status"] = serversChildRaw["Status"]

			if fmt.Sprint(serversChildRaw["ServerType"]) != "Fc" {
				serversMap["port"] = serversChildRaw["Port"]
				serversMap["weight"] = serversChildRaw["Weight"]
				serversMap["server_ip"] = serversChildRaw["ServerIp"]
			}

			serversMaps = append(serversMaps, serversMap)
		}
	}
	if err := d.Set("servers", serversMaps); err != nil {
		return err
	}

	return nil
}

type serverGroupConfigGetter interface {
	Get(string) interface{}
	GetRawConfig() cty.Value
	HasChange(string) bool
}

func serverGroupRawConfigAttr(rawConfig cty.Value, name string) cty.Value {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute(name) {
		return cty.NullVal(cty.String)
	}
	return rawConfig.GetAttr(name)
}

func serverGroupAffinityConfiguredInRawConfig(rawConfig cty.Value) bool {
	affinity := serverGroupRawConfigAttr(rawConfig, "ip_version_affinity_mode")
	if affinity.IsNull() {
		return false
	}
	if !affinity.IsKnown() {
		return true
	}
	return affinity.AsString() != ""
}

func validateServerGroupAffinityMode(config serverGroupConfigGetter, isNewResource bool) error {
	ipv6Enabled, _ := config.Get("ipv6_enabled").(bool)
	if isNewResource {
		if !serverGroupAffinityConfiguredInRawConfig(config.GetRawConfig()) || ipv6Enabled {
			return nil
		}
		return fmt.Errorf("Mismatch.IpVersionAffinityModeAndIpv6Enabled: ip_version_affinity_mode cannot be set while ipv6_enabled is false; enable IPv6 before setting the affinity mode")
	}
	if !config.HasChange("ip_version_affinity_mode") || ipv6Enabled {
		return nil
	}
	return fmt.Errorf("Mismatch.IpVersionAffinityModeAndIpv6Enabled: ip_version_affinity_mode cannot be changed while ipv6_enabled is false; re-enable IPv6 before changing the retained mode")
}

func serverGroupRequiresReplace(diff *schema.ResourceDiff) bool {
	for _, key := range []string{"protocol", "server_group_type", "vpc_id"} {
		if diff.HasChange(key) || !diff.NewValueKnown(key) {
			return true
		}
	}
	return false
}

// SDKv2 destroys the old resource before Create on a replacement, so configured affinity that Create would refuse is rejected at plan time.
func validateServerGroupAffinityModeOnPlan(diff *schema.ResourceDiff) error {
	rawConfig := diff.GetRawConfig()
	if !serverGroupAffinityConfiguredInRawConfig(rawConfig) {
		return nil
	}
	ipv6Raw := serverGroupRawConfigAttr(rawConfig, "ipv6_enabled")
	ipv6RawKnown := !ipv6Raw.IsNull() && ipv6Raw.IsKnown()
	if ipv6RawKnown && ipv6Raw.True() {
		return nil
	}
	if diff.Id() == "" {
		if ipv6Raw.IsNull() {
			return fmt.Errorf("Mismatch.IpVersionAffinityModeAndIpv6Enabled: ip_version_affinity_mode is set while ipv6_enabled is not true; set ipv6_enabled to true explicitly, or remove ip_version_affinity_mode")
		}
		if ipv6RawKnown {
			return validateServerGroupAffinityMode(diff, true)
		}
		return nil
	}
	if serverGroupRequiresReplace(diff) {
		if ipv6Raw.IsNull() {
			return fmt.Errorf("Mismatch.IpVersionAffinityModeAndIpv6Enabled: ip_version_affinity_mode is set while ipv6_enabled is not configured; set ipv6_enabled to true before replacing, or omit ip_version_affinity_mode")
		}
		return fmt.Errorf("Mismatch.IpVersionAffinityModeAndIpv6Enabled: ip_version_affinity_mode is set while ipv6_enabled is not true; replacing this server group would destroy the existing server group before creation is rejected; set ipv6_enabled to true before replacing, or omit ip_version_affinity_mode")
	}
	if !diff.HasChange("ip_version_affinity_mode") || !diff.NewValueKnown("ipv6_enabled") {
		return nil
	}
	return validateServerGroupAffinityMode(diff, false)
}

func validateServerGroupSlowStartScheduler(config serverGroupConfigGetter) error {
	if !config.HasChange("slow_start_config") {
		return nil
	}
	scheduler, _ := config.Get("scheduler").(string)
	configs, ok := config.Get("slow_start_config").([]interface{})
	if !ok || len(configs) == 0 || configs[0] == nil {
		return nil
	}
	slowStart, ok := configs[0].(map[string]interface{})
	if !ok {
		return nil
	}
	enabled, _ := slowStart["slow_start_enabled"].(bool)
	if enabled && scheduler != "" && scheduler != "Wrr" {
		return fmt.Errorf("Mismatch.ServerGroupSchedulerAndSlowStartEnable: slow_start_config.slow_start_enabled can be true only when scheduler is Wrr")
	}
	return nil
}

// serverBatchCancelGrace bounds how long a batch request already on the wire
// may outlive the batch retry deadline so its outcome can be adopted, and how
// long the state wait may continue after such a late success.
const serverBatchCancelGrace = 30 * time.Second

// serverBatchAttemptTracker carries a batch request context that outlives the
// batch retry deadline by serverBatchCancelGrace and records the latest
// attempt so an in-flight request can be joined when the retry budget expires.
type serverBatchAttemptTracker struct {
	ctx    context.Context
	cancel context.CancelFunc
	mu     sync.Mutex
	last   *serverBatchAttempt
}

type serverBatchAttempt struct {
	done chan struct{}
	resp map[string]interface{}
	err  error
}

func newServerBatchAttemptTracker(deadline time.Time) *serverBatchAttemptTracker {
	ctx, cancel := context.WithDeadline(context.Background(), deadline.Add(serverBatchCancelGrace))
	return &serverBatchAttemptTracker{ctx: ctx, cancel: cancel}
}

func (t *serverBatchAttemptTracker) close() {
	t.cancel()
}

func (t *serverBatchAttemptTracker) RpcPost(conn *client.AliyunClient, action string, request map[string]interface{}) (map[string]interface{}, error) {
	attempt := &serverBatchAttempt{done: make(chan struct{})}
	t.mu.Lock()
	t.last = attempt
	t.mu.Unlock()
	resp, err := conn.RpcPostWithContext(t.ctx, "Alb", "2020-06-16", action, nil, request)
	t.mu.Lock()
	attempt.resp = resp
	attempt.err = err
	t.mu.Unlock()
	close(attempt.done)
	return resp, err
}

// join adopts an attempt that was still in flight when the batch retry budget
// expired, within serverBatchCancelGrace. A success the service returned is
// adopted as the batch outcome instead of being reported as a false failure;
// when the grace ends the request context is cancelled so the call cannot keep
// running unobserved.
func (t *serverBatchAttemptTracker) join(deadline time.Time, response map[string]interface{}) (map[string]interface{}, bool) {
	t.mu.Lock()
	attempt := t.last
	t.mu.Unlock()
	if attempt == nil {
		return response, false
	}
	graceRemaining := time.Until(deadline.Add(serverBatchCancelGrace))
	if graceRemaining <= 0 {
		return response, false
	}
	select {
	case <-attempt.done:
		t.mu.Lock()
		resp, err := attempt.resp, attempt.err
		t.mu.Unlock()
		if err == nil {
			return resp, true
		}
	case <-time.After(graceRemaining):
	}
	return response, false
}

// The outer update failure handler decides whether a complete reconciliation
// can be persisted. Partial mode stays enabled here so a later read failure
// still returns the pre-update state.
func refreshServerGroupOnBatchError(d *schema.ResourceData, meta interface{}, opCtx context.Context, batchErr error) error {
	originalID := d.Id()
	var serversReadErr error
	if err := resourceServerGroupReadExWithContext(d, meta, opCtx, &serversReadErr); err != nil {
		log.Printf("[DEBUG] Resource alicloud_alb_server_group refresh after server batch error failed: %s", err)
		if d.Id() == "" {
			d.SetId(originalID)
		}
		return batchErr
	}
	if d.Id() == "" {
		d.SetId(originalID)
		return batchErr
	}
	if serversReadErr != nil {
		log.Printf("[DEBUG] Resource alicloud_alb_server_group refresh after server batch error kept the pre-update state: %s", serversReadErr)
		return batchErr
	}
	return batchErr
}

// serverGroupServerIdentityKey identifies a servers entry within a server
// group. UpdateServerGroupServersAttribute can change only the weight and
// description of a backend server in place, so every other field of the entry
// forms its identity; a pair of old and new entries with the same identity is
// an attribute update rather than a replacement.
func serverGroupServerIdentityKey(entry map[string]interface{}) string {
	return fmt.Sprintf("%v|%v|%v|%v|%v",
		entry["server_id"], entry["server_type"], entry["server_ip"],
		entry["port"], entry["remote_ip_enabled"])
}

// serverGroupServerDescription reads the description of a servers entry.
func serverGroupServerDescription(entry map[string]interface{}) string {
	if description, ok := entry["description"].(string); ok {
		return description
	}
	return ""
}

// splitServerGroupServersChange splits a servers change into removals,
// additions and in-place attribute updates. An identity that appears exactly
// once on both sides of the change marks an entry whose weight or description
// changed: it is updated in place instead of being removed from the server
// group and re-added, which would detach the backend from load balancing for
// the duration of the remove/add round trip. An entry whose description is
// cleared cannot be updated in place, because the attribute update keeps an
// omitted Description and rejects an empty one; it stays on the remove/add
// paths, where re-adding without a Description clears it. Duplicated
// identities on either side cannot be paired unambiguously and also stay on
// the remove/add paths.
func splitServerGroupServersChange(oldEntrySet, newEntrySet *schema.Set) (removed, added *schema.Set, updated []map[string]interface{}) {
	removed, added = oldEntrySet.Difference(newEntrySet), newEntrySet.Difference(oldEntrySet)
	updated = make([]map[string]interface{}, 0)
	if removed.Len() == 0 || added.Len() == 0 {
		return
	}

	// newByIdentity indexes the added entries by identity; a nil value marks a
	// duplicated identity that stays on the add path.
	newByIdentity := make(map[string]interface{})
	for _, item := range added.List() {
		key := serverGroupServerIdentityKey(item.(map[string]interface{}))
		if _, dup := newByIdentity[key]; dup {
			newByIdentity[key] = nil
			continue
		}
		newByIdentity[key] = item
	}
	oldCountByIdentity := make(map[string]int)
	for _, item := range removed.List() {
		oldCountByIdentity[serverGroupServerIdentityKey(item.(map[string]interface{}))]++
	}

	updatedKeys := make(map[string]bool)
	keptRemoved := make([]interface{}, 0, removed.Len())
	for _, item := range removed.List() {
		oldEntry := item.(map[string]interface{})
		key := serverGroupServerIdentityKey(oldEntry)
		// UpdateServerGroupServersAttribute cannot clear a description, so a
		// description that changed from non-empty to empty is not pairable
		// and stays on the remove/add paths.
		newItem, pairable := newByIdentity[key]
		pairable = pairable && newItem != nil && oldCountByIdentity[key] == 1 &&
			(serverGroupServerDescription(newItem.(map[string]interface{})) != "" || serverGroupServerDescription(oldEntry) == "")
		if pairable {
			updated = append(updated, newItem.(map[string]interface{}))
			updatedKeys[key] = true
			continue
		}
		keptRemoved = append(keptRemoved, item)
	}
	keptAdded := make([]interface{}, 0, added.Len())
	for _, item := range added.List() {
		if updatedKeys[serverGroupServerIdentityKey(item.(map[string]interface{}))] {
			continue
		}
		keptAdded = append(keptAdded, item)
	}
	removed = schema.NewSet(removed.F, keptRemoved)
	added = schema.NewSet(added.F, keptAdded)
	return
}

// applyServerGroupServerBatches applies a servers change through the given
// action in batches of at most batchSize entries; Add/Remove callers pass
// albServerGroupServersAPIMaxItems while attribute updates pass
// albServerGroupServersAttributeUpdateMaxItems, matching the per-action API
// limits. The retry policy is built by each caller rather than here because
// the breaking-change compatibility checker attributes retry error codes to
// the closest preceding action literal in this file; constructing the policy
// inside each stage keeps those codes attributed to the
// Remove/Add/UpdateServerGroupServersAttribute calls. All
// batches of the stage share the deadline passed by the caller so a large
// change stays bounded; each batch retries and waits for the Available state
// within the remaining budget only. The batch requests carry opCtx, so the
// deadline cancels a request still in flight instead of leaving it running
// unobserved, and a request still on the wire when the budget expires is
// joined within serverBatchCancelGrace. A failure is returned only after
// refreshServerGroupOnBatchError attempted reconciliation while preserving
// partial state for the outer failure handler.
func applyServerGroupServerBatches(d *schema.ResourceData, meta interface{}, opCtx context.Context, deadline time.Time, action string, retryPolicy helper.RetryPolicy, batchSize int, serversMapsArray []interface{}) error {
	client := meta.(*client.AliyunClient)
	for start := 0; start < len(serversMapsArray); start += batchSize {
		end := start + batchSize
		if end > len(serversMapsArray) {
			end = len(serversMapsArray)
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return refreshServerGroupOnBatchError(d, meta, opCtx, fmt.Errorf("update timeout exceeded while processing server batches for %s", d.Id()))
		}
		request := make(map[string]interface{})
		request["ServerGroupId"] = d.Id()
		request["ClientToken"] = helper.BuildClientToken(action)
		request["Servers"] = serversMapsArray[start:end]

		if ctxErr := opCtx.Err(); ctxErr != nil {
			return refreshServerGroupOnBatchError(d, meta, opCtx, errs.WrapErrorf(ctxErr, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR))
		}
		tracker := newServerBatchAttemptTracker(deadline)
		// Each batch carries its own ClientToken, so retries within a batch are
		// idempotent and the caller-built retry policy applies. A request still
		// in flight when the budget expires is joined within
		// serverBatchCancelGrace.
		response, err := helper.RetryWithPolicy(opCtx, remaining, retryPolicy, func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return tracker.RpcPost(client, action, request)
		})
		lateSuccess := false
		if err != nil {
			response, lateSuccess = tracker.join(deadline, response)
			if lateSuccess {
				err = nil
			}
		}
		tracker.close()
		logs.AddDebug(action, response, request)
		if err != nil {
			return refreshServerGroupOnBatchError(d, meta, opCtx, errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR))
		}
		waitDeadline := deadline
		if lateSuccess {
			waitDeadline = deadline.Add(serverBatchCancelGrace)
		}
		waitRemaining := time.Until(waitDeadline)
		if waitRemaining <= 0 {
			return refreshServerGroupOnBatchError(d, meta, opCtx, fmt.Errorf("update timeout exceeded while waiting for server group %s to become available", d.Id()))
		}
		waitCtx := opCtx
		var cancelWait context.CancelFunc
		if lateSuccess {
			waitCtx, cancelWait = context.WithDeadline(context.Background(), waitDeadline)
		}
		albServiceV2 := AlbServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, waitRemaining, 5*time.Second, albServiceV2.AlbServerGroupStateRefreshFuncWithContext(waitCtx, d.Id(), "ServerGroupStatus", []string{}))
		_, waitErr := stateConf.WaitForStateContext(waitCtx)
		if cancelWait != nil {
			cancelWait()
		}
		if waitErr != nil {
			return refreshServerGroupOnBatchError(d, meta, opCtx, errs.WrapErrorf(waitErr, errs.IdMsg, d.Id()))
		}
	}
	return nil
}

func resourceServerGroupUpdate(d *schema.ResourceData, meta interface{}) error {
	d.Partial(true)
	if err := validateServerGroupSlowStartScheduler(d); err != nil {
		return err
	}
	if err := validateServerGroupAffinityMode(d, d.IsNewResource()); err != nil {
		return err
	}
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	deadline, _ := opCtx.Deadline()

	serversHandled := false
	if oldServers, newServers := d.GetChange("servers"); !d.IsNewResource() && d.HasChange("ipv6_enabled") && !d.Get("ipv6_enabled").(bool) && d.HasChange("servers") && serverGroupHasIpv6Backend(oldServers) && !serverGroupPlannedHasIpv6Backend(oldServers, newServers) {
		// UpdateServerGroupAttribute rejects disabling IPv6 while IPv6 backend servers still exist,
		// so remove the existing IPv6 backends first only when the planned servers drop the last
		// IPv6 backend; otherwise the attribute update must run first so a rejected request does
		// not leave remote server mutations behind an unchanged state.
		if err := resourceServerGroupSyncServers(d, meta, opCtx, deadline); err != nil {
			return resourceServerGroupUpdateFailure(d, meta, opCtx, err)
		}
		serversHandled = true
	}

	var err error
	action := "UpdateServerGroupAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ServerGroupId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() && d.HasChange("sticky_session_config") {
		update = true
		dataList := make(map[string]interface{})

		if v := d.Get("sticky_session_config"); v != nil {
			cookieTimeout1, _ := jsonpath.Get("$[0].cookie_timeout", v)
			if cookieTimeout1 != nil && (d.HasChange("sticky_session_config.0.cookie_timeout") || cookieTimeout1 != "") && cookieTimeout1.(int) > 0 {
				dataList["CookieTimeout"] = cookieTimeout1
			}
			cookie1, _ := jsonpath.Get("$[0].cookie", v)
			if cookie1 != nil && (d.HasChange("sticky_session_config.0.cookie") || cookie1 != "") {
				dataList["Cookie"] = cookie1
			}
			stickySessionEnabled1, _ := jsonpath.Get("$[0].sticky_session_enabled", v)
			if stickySessionEnabled1 != nil && (d.HasChange("sticky_session_config.0.sticky_session_enabled") || stickySessionEnabled1 != "") {
				dataList["StickySessionEnabled"] = stickySessionEnabled1
			}
			stickySessionType1, _ := jsonpath.Get("$[0].sticky_session_type", v)
			if stickySessionType1 != nil && (d.HasChange("sticky_session_config.0.sticky_session_type") || stickySessionType1 != "") {
				dataList["StickySessionType"] = stickySessionType1
			}

			request["StickySessionConfig"] = dataList
		}
	}

	if !d.IsNewResource() && d.HasChange("health_check_config") {
		update = true
	}
	dataList1 := make(map[string]interface{})

	if v := d.Get("health_check_config"); v != nil {
		healthCheckCodes1, _ := jsonpath.Get("$[0].health_check_codes", v)
		if healthCheckCodes1 != nil && (d.HasChange("health_check_config.0.health_check_codes") || healthCheckCodes1 != "") {
			dataList1["HealthCheckCodes"] = healthCheckCodes1
		}
		healthCheckHost1, _ := jsonpath.Get("$[0].health_check_host", v)
		if healthCheckHost1 != nil && (d.HasChange("health_check_config.0.health_check_host") || healthCheckHost1 != "") {
			dataList1["HealthCheckHost"] = healthCheckHost1
		}
		healthCheckPath1, _ := jsonpath.Get("$[0].health_check_path", v)
		if healthCheckPath1 != nil && (d.HasChange("health_check_config.0.health_check_path") || healthCheckPath1 != "") {
			dataList1["HealthCheckPath"] = healthCheckPath1
		}
		healthCheckEnabled1, _ := jsonpath.Get("$[0].health_check_enabled", v)
		if healthCheckEnabled1 != nil && (d.HasChange("health_check_config.0.health_check_enabled") || healthCheckEnabled1 != "") {
			dataList1["HealthCheckEnabled"] = healthCheckEnabled1
		}
		healthCheckTimeout1, _ := jsonpath.Get("$[0].health_check_timeout", v)
		if healthCheckTimeout1 != nil && (d.HasChange("health_check_config.0.health_check_timeout") || healthCheckTimeout1 != "") && healthCheckTimeout1.(int) > 0 {
			dataList1["HealthCheckTimeout"] = healthCheckTimeout1
		}
		unhealthyThreshold1, _ := jsonpath.Get("$[0].unhealthy_threshold", v)
		if unhealthyThreshold1 != nil && (d.HasChange("health_check_config.0.unhealthy_threshold") || unhealthyThreshold1 != "") && unhealthyThreshold1.(int) > 0 {
			dataList1["UnhealthyThreshold"] = unhealthyThreshold1
		}
		healthCheckInterval1, _ := jsonpath.Get("$[0].health_check_interval", v)
		if healthCheckInterval1 != nil && (d.HasChange("health_check_config.0.health_check_interval") || healthCheckInterval1 != "") && healthCheckInterval1.(int) > 0 {
			dataList1["HealthCheckInterval"] = healthCheckInterval1
		}
		healthCheckConnectPort1, _ := jsonpath.Get("$[0].health_check_connect_port", v)
		if healthCheckConnectPort1 != nil && (d.HasChange("health_check_config.0.health_check_connect_port") || healthCheckConnectPort1 != "") {
			dataList1["HealthCheckConnectPort"] = healthCheckConnectPort1
		}
		healthCheckHttpVersion1, _ := jsonpath.Get("$[0].health_check_http_version", v)
		if healthCheckHttpVersion1 != nil && (d.HasChange("health_check_config.0.health_check_http_version") || healthCheckHttpVersion1 != "") {
			dataList1["HealthCheckHttpVersion"] = healthCheckHttpVersion1
		}
		healthCheckMethod1, _ := jsonpath.Get("$[0].health_check_method", v)
		if healthCheckMethod1 != nil && (d.HasChange("health_check_config.0.health_check_method") || healthCheckMethod1 != "") {
			dataList1["HealthCheckMethod"] = healthCheckMethod1
		}
		healthCheckProtocol1, _ := jsonpath.Get("$[0].health_check_protocol", v)
		if healthCheckProtocol1 != nil && (d.HasChange("health_check_config.0.health_check_protocol") || healthCheckProtocol1 != "") {
			dataList1["HealthCheckProtocol"] = healthCheckProtocol1
		}
		healthyThreshold1, _ := jsonpath.Get("$[0].healthy_threshold", v)
		if healthyThreshold1 != nil && (d.HasChange("health_check_config.0.healthy_threshold") || healthyThreshold1 != "") && healthyThreshold1.(int) > 0 {
			dataList1["HealthyThreshold"] = healthyThreshold1
		}

		request["HealthCheckConfig"] = dataList1
	}

	if !d.IsNewResource() && d.HasChange("slow_start_config") {
		update = true
		dataList2 := make(map[string]interface{})

		if v := d.Get("slow_start_config"); v != nil {
			slowStartEnabled1, _ := jsonpath.Get("$[0].slow_start_enabled", v)
			if slowStartEnabled1 != nil && (d.HasChange("slow_start_config.0.slow_start_enabled") || slowStartEnabled1 != "") {
				dataList2["SlowStartEnabled"] = slowStartEnabled1
			}
			slowStartDuration1, _ := jsonpath.Get("$[0].slow_start_duration", v)
			if slowStartDuration1 != nil && (d.HasChange("slow_start_config.0.slow_start_duration") || slowStartDuration1 != "") {
				dataList2["SlowStartDuration"] = slowStartDuration1
			}

			request["SlowStartConfig"] = dataList2
		}
	}

	if !d.IsNewResource() && d.HasChange("server_group_name") {
		update = true
	}
	request["ServerGroupName"] = d.Get("server_group_name")
	if !d.IsNewResource() && d.HasChange("connection_drain_config") {
		update = true
		dataList3 := make(map[string]interface{})

		if v := d.Get("connection_drain_config"); v != nil {
			connectionDrainEnabled1, _ := jsonpath.Get("$[0].connection_drain_enabled", v)
			if connectionDrainEnabled1 != nil && (d.HasChange("connection_drain_config.0.connection_drain_enabled") || connectionDrainEnabled1 != "") {
				dataList3["ConnectionDrainEnabled"] = connectionDrainEnabled1
			}
			connectionDrainTimeout1, _ := jsonpath.Get("$[0].connection_drain_timeout", v)
			if connectionDrainTimeout1 != nil && (d.HasChange("connection_drain_config.0.connection_drain_timeout") || connectionDrainTimeout1 != "") {
				dataList3["ConnectionDrainTimeout"] = connectionDrainTimeout1
			}

			request["ConnectionDrainConfig"] = dataList3
		}
	}

	if !d.IsNewResource() && d.HasChange("uch_config") {
		update = true
	}
	dataList4 := make(map[string]interface{})

	if v := d.Get("uch_config"); v != nil {
		value1, _ := jsonpath.Get("$[0].value", v)
		if value1 != nil && (d.HasChange("uch_config.0.value") || value1 != "") {
			dataList4["Value"] = value1
		}
		type1, _ := jsonpath.Get("$[0].type", v)
		if type1 != nil && (d.HasChange("uch_config.0.type") || type1 != "") {
			dataList4["Type"] = type1
		}

		request["UchConfig"] = dataList4
	}

	if !d.IsNewResource() && d.HasChange("service_name") {
		if v, ok := d.GetOk("service_name"); ok {
			update = true
			request["ServiceName"] = v
		}
	}

	if !d.IsNewResource() && d.HasChange("scheduler") {
		update = true
		request["Scheduler"] = d.Get("scheduler")
	}

	if !d.IsNewResource() && d.HasChange("upstream_keepalive_enabled") {
		update = true
		request["UpstreamKeepaliveEnabled"] = d.Get("upstream_keepalive_enabled")
	}

	if !d.IsNewResource() && d.HasChange("cross_zone_enabled") {
		update = true
		request["CrossZoneEnabled"] = d.Get("cross_zone_enabled")
	}

	if !d.IsNewResource() && d.HasChange("ipv6_enabled") {
		update = true
		request["Ipv6Enabled"] = d.Get("ipv6_enabled")
	}

	if !d.IsNewResource() && (d.HasChange("ip_version_affinity_mode") || (d.HasChange("ipv6_enabled") && d.Get("ipv6_enabled").(bool))) {
		if v, ok := d.GetOk("ip_version_affinity_mode"); ok {
			update = true
			request["IpVersionAffinityMode"] = v
		}
	}

	if update {
		policy := helper.DefaultWritePolicy().WithExtraCodes("SystemBusy", "IdempotenceProcessing", "IncorrectStatus.ServerGroup")
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), policy, func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(opCtx, "Alb", "2020-06-16", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return resourceServerGroupUpdateFailure(d, meta, opCtx, errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR))
		}
		albServiceV2 := AlbServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, time.Until(deadline), 5*time.Second, albServiceV2.AlbServerGroupStateRefreshFuncWithContext(opCtx, d.Id(), "ServerGroupStatus", []string{}))
		if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
			return resourceServerGroupUpdateFailure(d, meta, opCtx, errs.WrapErrorf(err, errs.IdMsg, d.Id()))
		}
	}
	update = false
	action = "MoveResourceGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ResourceId"] = d.Id()

	if _, ok := d.GetOk("resource_group_id"); ok && !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
	}
	request["NewResourceGroupId"] = d.Get("resource_group_id")
	request["ResourceType"] = "servergroup"
	if update {
		policy := helper.DefaultWritePolicy().WithExtraCodes("NotExist.ResourceGroup")
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), policy, func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(opCtx, "Alb", "2020-06-16", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return resourceServerGroupUpdateFailure(d, meta, opCtx, errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR))
		}
	}
	update = false
	action = "ApplyHealthCheckTemplateToServerGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ServerGroupId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)
	if d.HasChange("health_check_template_id") {
		update = true
	}
	request["HealthCheckTemplateId"] = d.Get("health_check_template_id")
	if update {
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy().WithExtraCodes("IncorrectStatus.ServerGroup"), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(opCtx, "Alb", "2020-06-16", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return resourceServerGroupUpdateFailure(d, meta, opCtx, errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR))
		}
	}

	if d.HasChange("servers") && !serversHandled {
		if err := resourceServerGroupSyncServers(d, meta, opCtx, deadline); err != nil {
			return resourceServerGroupUpdateFailure(d, meta, opCtx, err)
		}
	}
	if d.HasChange("tags") {
		albServiceV2 := AlbServiceV2{client}
		if err := albServiceV2.SetResourceTagsWithContext(opCtx, deadline, d, "servergroup"); err != nil {
			return resourceServerGroupUpdateFailure(d, meta, opCtx, errs.WrapError(err))
		}
	}
	// All writes have completed; a failed confirmatory refresh must not fail the applied update or drop the new state.
	var serversReadErr error
	if err := resourceServerGroupReadExWithContext(d, meta, opCtx, &serversReadErr); err != nil {
		log.Printf("[WARN] alicloud_alb_server_group %s state refresh after completed update failed: %s", d.Id(), err)
	} else if serversReadErr != nil {
		log.Printf("[WARN] alicloud_alb_server_group %s servers refresh after completed update failed: %s", d.Id(), serversReadErr)
	}
	d.Partial(false)
	return nil
}

func resourceServerGroupUpdateFailure(d *schema.ResourceData, meta interface{}, opCtx context.Context, updateErr error) error {
	var serversReadErr error
	readErr := resourceServerGroupReadExWithContext(d, meta, opCtx, &serversReadErr)
	if readErr == nil {
		readErr = serversReadErr
	}
	if readErr != nil {
		return fmt.Errorf("%w; failed to refresh alicloud_alb_server_group state after update failure: %v", updateErr, readErr)
	}
	if d.HasChange("health_check_template_id") {
		oldTemplateID, _ := d.GetChange("health_check_template_id")
		if err := d.Set("health_check_template_id", oldTemplateID); err != nil {
			return fmt.Errorf("%w; failed to preserve health_check_template_id after update failure: %v", updateErr, err)
		}
	}
	d.Partial(false)
	return updateErr
}

func serverGroupHasIpv6Backend(raw interface{}) bool {
	servers, ok := raw.(*schema.Set)
	if !ok || servers == nil {
		return false
	}
	for _, entry := range servers.List() {
		server, ok := entry.(map[string]interface{})
		if !ok {
			continue
		}
		if ip := net.ParseIP(serverGroupServerString(server, "server_ip")); ip != nil && ip.To4() == nil {
			return true
		}
	}
	return false
}

func serverGroupPlannedHasIpv6Backend(oldRaw, newRaw interface{}) bool {
	newServers, ok := newRaw.(*schema.Set)
	if !ok || newServers == nil {
		return false
	}
	oldServerIps := make(map[string][]string)
	if oldServers, ok := oldRaw.(*schema.Set); ok && oldServers != nil {
		for _, entry := range oldServers.List() {
			server, ok := entry.(map[string]interface{})
			if !ok {
				continue
			}
			key := serverGroupBackendKey(server)
			oldServerIps[key] = append(oldServerIps[key], serverGroupServerString(server, "server_ip"))
		}
	}
	for _, entry := range newServers.List() {
		server, ok := entry.(map[string]interface{})
		if !ok {
			continue
		}
		serverIp := serverGroupServerString(server, "server_ip")
		if serverIp == "" {
			oldIps := oldServerIps[serverGroupBackendKey(server)]
			if len(oldIps) > 1 {
				// A computed address cannot be matched reliably when an ENI has multiple old
				// addresses at the same port; treat it as possibly IPv6 and forbid pre-sync.
				return true
			}
			if len(oldIps) == 1 {
				serverIp = oldIps[0]
			}
		}
		if ip := net.ParseIP(serverIp); ip != nil {
			if ip.To4() == nil {
				return true
			}
			continue
		}
		if serverGroupServerString(server, "server_type") == "Ip" {
			if ip := net.ParseIP(serverGroupServerString(server, "server_id")); ip != nil {
				if ip.To4() == nil {
					return true
				}
				continue
			}
		}
		// server_ip is computed by the API and may be unknown in the planned set; treat an
		// entry without a usable IPv4 address as possibly IPv6 so it never triggers a pre-sync.
		return true
	}
	return false
}

func serverGroupServerString(server map[string]interface{}, key string) string {
	value, _ := server[key].(string)
	return value
}

func serverGroupBackendKey(server map[string]interface{}) string {
	return fmt.Sprintf("%v|%v|%v", server["server_id"], server["server_type"], server["port"])
}

func resourceServerGroupSyncServers(d *schema.ResourceData, meta interface{}, opCtx context.Context, deadline time.Time) error {
	oldEntry, newEntry := d.GetChange("servers")
	oldEntrySet := oldEntry.(*schema.Set)
	newEntrySet := newEntry.(*schema.Set)
	removed, added, updated := splitServerGroupServersChange(oldEntrySet, newEntrySet)

	if removed.Len() > 0 {
		action := "RemoveServersFromServerGroup"
		serversMapsArray := make([]interface{}, 0)
		for _, dataLoop := range removed.List() {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			if dataLoopTmp["port"].(int) > 0 {
				dataLoopMap["Port"] = dataLoopTmp["port"]
			}
			dataLoopMap["ServerId"] = dataLoopTmp["server_id"]
			dataLoopMap["ServerIp"] = dataLoopTmp["server_ip"]
			dataLoopMap["ServerType"] = dataLoopTmp["server_type"]
			serversMapsArray = append(serversMapsArray, dataLoopMap)
		}
		policy := helper.DefaultWritePolicy().WithExtraCodes("SystemBusy", "IdempotenceProcessing", "IncorrectStatus.ServerGroup", "ResourceInConfiguring", "ResourceInConfiguring.BackendServer")
		if err := applyServerGroupServerBatches(d, meta, opCtx, deadline, action, policy, albServerGroupServersAPIMaxItems, serversMapsArray); err != nil {
			return err
		}
	}

	if added.Len() > 0 {
		action := "AddServersToServerGroup"
		serversMapsArray := make([]interface{}, 0)
		for _, dataLoop := range added.List() {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["ServerId"] = dataLoopTmp["server_id"]
			dataLoopMap["RemoteIpEnabled"] = dataLoopTmp["remote_ip_enabled"]
			if dataLoopTmp["description"] != "" {
				dataLoopMap["Description"] = dataLoopTmp["description"]
			}
			dataLoopMap["ServerType"] = dataLoopTmp["server_type"]
			if fmt.Sprint(dataLoopMap["ServerType"]) != "Fc" {
				if dataLoopTmp["port"].(int) > 0 {
					dataLoopMap["Port"] = dataLoopTmp["port"]
				}
				dataLoopMap["Weight"] = dataLoopTmp["weight"]
				dataLoopMap["ServerIp"] = dataLoopTmp["server_ip"]
			}
			serversMapsArray = append(serversMapsArray, dataLoopMap)
		}
		policy := helper.DefaultWritePolicy().WithExtraCodes("SystemBusy", "IdempotenceProcessing", "IncorrectStatus.ServerGroup", "ResourceInConfiguring", "ResourceInConfiguring.BackendServer")
		if err := applyServerGroupServerBatches(d, meta, opCtx, deadline, action, policy, albServerGroupServersAPIMaxItems, serversMapsArray); err != nil {
			return err
		}
	}

	if len(updated) > 0 {
		action := "UpdateServerGroupServersAttribute"
		serversMapsArray := make([]interface{}, 0)
		for _, dataLoop := range updated {
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["ServerId"] = dataLoop["server_id"]
			dataLoopMap["ServerType"] = dataLoop["server_type"]
			if fmt.Sprint(dataLoopMap["ServerType"]) != "Fc" {
				if dataLoop["port"].(int) > 0 {
					dataLoopMap["Port"] = dataLoop["port"]
				}
				dataLoopMap["Weight"] = dataLoop["weight"]
				dataLoopMap["ServerIp"] = dataLoop["server_ip"]
			}
			if dataLoop["description"] != "" {
				dataLoopMap["Description"] = dataLoop["description"]
			}
			serversMapsArray = append(serversMapsArray, dataLoopMap)
		}
		policy := helper.DefaultWritePolicy().WithExtraCodes("SystemBusy", "IdempotenceProcessing", "IncorrectStatus.ServerGroup", "ResourceInConfiguring", "ResourceInConfiguring.BackendServer")
		if err := applyServerGroupServerBatches(d, meta, opCtx, deadline, action, policy, albServerGroupServersAttributeUpdateMaxItems, serversMapsArray); err != nil {
			return err
		}
	}
	return nil
}

func resourceServerGroupDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteServerGroup"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["ServerGroupId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"SystemBusy", "ResourceInUse.ServerGroup", "IncorrectStatus.ServerGroup", "IdempotenceProcessing"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.ServerGroup"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	albServiceV2 := AlbServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, albServiceV2.AlbServerGroupStateRefreshFunc(d.Id(), "ServerGroupStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}

func resourceAlbServerGroupCustomizeDiff(ctx context.Context, diff *schema.ResourceDiff, v interface{}) error {
	groupType := diff.Get("server_group_type").(string)
	if groupType == "Fc" {
		// Fc load balancers do not support vpc_id, protocol
		if diff.Get("vpc_id") != "" {
			return fmt.Errorf("fc server group type do not support vpc_id")
		}

		if diff.Get("protocol") != "" {
			return fmt.Errorf("fc server group type do not support protocol")
		}
	}

	if err := validateServerGroupAffinityModeOnPlan(diff); err != nil {
		return err
	}

	return validateServerGroupSlowStartScheduler(diff)
}
