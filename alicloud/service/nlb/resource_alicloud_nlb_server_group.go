package nlb

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceServerGroup() *schema.Resource {
	return &schema.Resource{
		Create:        resourceServerGroupCreate,
		Read:          resourceServerGroupRead,
		Update:        resourceServerGroupUpdate,
		Delete:        resourceServerGroupDelete,
		CustomizeDiff: resourceServerGroupValidateServers,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"address_ip_version": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"DualStack", "Ipv4"}, false),
			},
			"ip_version_affinity_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"NonAffinity", "Affinity"}, false),
			},
			"any_port_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"connection_drain_enabled": {
				Type:          schema.TypeBool,
				Optional:      true,
				ConflictsWith: []string{"connection_drain"},
				Computed:      true,
			},
			"connection_drain_timeout": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(10, 3600),
			},
			"health_check": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"health_check_interval": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(0, 50),
						},
						"health_check_url": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"unhealthy_threshold": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(2, 10),
						},
						"health_check_connect_timeout": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(0, 300),
						},
						"health_check_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"health_check_connect_port": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(0, 65535),
						},
						"health_check_req": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"healthy_threshold": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(2, 10),
						},
						"http_check_method": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"GET", "HEAD"}, false),
						},
						"health_check_exp": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"health_check_domain": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"health_check_http_code": {
							Type:             schema.TypeList,
							Optional:         true,
							Computed:         true,
							DiffSuppressFunc: nlbServerGroupHealthCheckHttpCodeDiffSuppressFunc,
							Elem:             &schema.Schema{Type: schema.TypeString},
						},
						"health_check_type": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"TCP", "HTTP", "UDP"}, false),
						},
						"health_check_http_version": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"HTTP1.0", "HTTP1.1"}, false),
						},
					},
				},
			},
			"preserve_client_ip_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"protocol": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"TCP", "UDP", "TCP_UDP", "TCPSSL"}, false),
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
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
				ValidateFunc: validators.StringInSlice([]string{"Wrr", "Rr", "Qch", "Tch", "Sch", "Wlc"}, false),
			},
			"server_group_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"server_group_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Instance", "Ip"}, false),
			},
			"servers": {
				Type:     schema.TypeSet,
				Optional: true,
				// Computed so a configuration that does not declare the
				// servers blocks keeps the backend servers that already
				// exist on the group: the legacy config shim drops both the
				// omitted and the zero-block form of a nested block, and the
				// SDK produces no diff for a Computed set without a
				// configuration value, while Read refreshes the remote
				// backends into the state. Declaring the set still takes
				// full ownership: backends that are not present in the
				// configuration are removed. A set of nested blocks cannot
				// express an explicit empty collection (servers = [] is
				// rejected by HCL), so removing the last block is equivalent
				// to leaving the argument undeclared.
				Computed: true,
				// The custom hash (nlbServerGroupServersHash) skips
				// server_ip for Ecs/Eni/Eci backends: the API derives it
				// from server_id, so an entry that leaves server_ip unset
				// hashes the same before and after Read fills it in from the
				// API, and the entry is not rebuilt (remove+add) on every
				// apply. Ip backends hash their server_ip: the API identity
				// of a backend is the ServerId/ServerType/ServerIp/Port
				// tuple, so two Ip entries that differ only in server_ip are
				// distinct backends the set must keep apart, and an Ip entry
				// cannot omit the member anyway. server_id, server_type,
				// port, weight and description stay in the hash: identity
				// changes rebuild the backend and weight or description
				// changes drive the in-place update. The pure Computed
				// members (status, zone_id) never enter the hash. The
				// CustomizeDiff below validates the entries (required
				// members, port and any_port_enabled linkage,
				// server_group_type and server_type linkage, description
				// length, duplicate backend identities) before any API
				// call.
				Set: nlbServerGroupServersHash,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"description": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"port": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(0, 65535),
						},
						"server_id": {
							// Optional instead of Required: adding required
							// members to an existing resource is a breaking
							// change; the API still rejects a missing value,
							// which the docs note below.
							Type:     schema.TypeString,
							Optional: true,
						},
						"server_ip": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"server_type": {
							// Optional instead of Required for the same
							// breaking-change reason as server_id; the API
							// still requires the type when adding a server.
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"Ecs", "Eni", "Eci", "Ip"}, false),
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"weight": {
							// Default mirrors the API default of 100, which
							// makes an unset weight indistinguishable from
							// the API default while an explicit 0 keeps its
							// no-forwarding meaning.
							Type:         schema.TypeInt,
							Optional:     true,
							Default:      100,
							ValidateFunc: validators.IntBetween(0, 100),
						},
						"zone_id": {
							Type:     schema.TypeString,
							Computed: true,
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
			"connection_drain": {
				Type:       schema.TypeBool,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'connection_drain' has been deprecated since provider version 1.214.0. New field 'connection_drain_enabled' instead.",
			},
		},
	}
}

func resourceServerGroupCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateServerGroup"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOk("server_group_type"); ok {
		request["ServerGroupType"] = v
	}
	request["ServerGroupName"] = d.Get("server_group_name")
	if v, ok := d.GetOk("protocol"); ok {
		request["Protocol"] = v
	}
	request["VpcId"] = d.Get("vpc_id")
	if v, ok := d.GetOkExists("any_port_enabled"); ok {
		request["AnyPortEnabled"] = v
	}
	if v, ok := d.GetOkExists("connection_drain"); ok || d.HasChange("connection_drain") {
		request["ConnectionDrainEnabled"] = v
	}

	if v, ok := d.GetOkExists("connection_drain_enabled"); ok {
		request["ConnectionDrainEnabled"] = v
	}
	if v, ok := d.GetOkExists("connection_drain_timeout"); ok && v.(int) > 0 {
		request["ConnectionDrainTimeout"] = v
	}
	if v, ok := d.GetOk("scheduler"); ok {
		request["Scheduler"] = v
	}
	if v, ok := d.GetOkExists("preserve_client_ip_enabled"); ok {
		request["PreserveClientIpEnabled"] = v
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("address_ip_version"); ok {
		request["AddressIPVersion"] = v
	}
	if v, ok := d.GetOk("ip_version_affinity_mode"); ok {
		request["IpVersionAffinityMode"] = v
	}
	objectDataLocalMap := make(map[string]interface{})

	if v := d.Get("health_check"); !helper.IsNil(v) {
		if healthCheckEnabled1, ok := serverGroupHealthCheckEnabledFromConfig(d); ok {
			objectDataLocalMap["HealthCheckEnabled"] = healthCheckEnabled1
		}
		healthCheckType1, _ := jsonpath.Get("$[0].health_check_type", v)
		if healthCheckType1 != nil && healthCheckType1 != "" {
			objectDataLocalMap["HealthCheckType"] = healthCheckType1
		}
		healthCheckConnectPort1, _ := jsonpath.Get("$[0].health_check_connect_port", v)
		if healthCheckConnectPort1 != nil && healthCheckConnectPort1 != "" {
			objectDataLocalMap["HealthCheckConnectPort"] = healthCheckConnectPort1
		}
		healthyThreshold1, _ := jsonpath.Get("$[0].healthy_threshold", v)
		if healthyThreshold1 != nil && healthyThreshold1 != "" && healthyThreshold1.(int) > 0 {
			objectDataLocalMap["HealthyThreshold"] = healthyThreshold1
		}
		unhealthyThreshold1, _ := jsonpath.Get("$[0].unhealthy_threshold", v)
		if unhealthyThreshold1 != nil && unhealthyThreshold1 != "" && unhealthyThreshold1.(int) > 0 {
			objectDataLocalMap["UnhealthyThreshold"] = unhealthyThreshold1
		}
		healthCheckConnectTimeout1, _ := jsonpath.Get("$[0].health_check_connect_timeout", v)
		if healthCheckConnectTimeout1 != nil && healthCheckConnectTimeout1 != "" && healthCheckConnectTimeout1.(int) > 0 {
			objectDataLocalMap["HealthCheckConnectTimeout"] = healthCheckConnectTimeout1
		}
		healthCheckInterval1, _ := jsonpath.Get("$[0].health_check_interval", v)
		if healthCheckInterval1 != nil && healthCheckInterval1 != "" && healthCheckInterval1.(int) > 0 {
			objectDataLocalMap["HealthCheckInterval"] = healthCheckInterval1
		}
		healthCheckDomain1, _ := jsonpath.Get("$[0].health_check_domain", v)
		if healthCheckDomain1 != nil && healthCheckDomain1 != "" {
			objectDataLocalMap["HealthCheckDomain"] = healthCheckDomain1
		}
		healthCheckUrl1, _ := jsonpath.Get("$[0].health_check_url", v)
		if healthCheckUrl1 != nil && healthCheckUrl1 != "" {
			objectDataLocalMap["HealthCheckUrl"] = healthCheckUrl1
		}
		httpCheckMethod1, _ := jsonpath.Get("$[0].http_check_method", v)
		if httpCheckMethod1 != nil && httpCheckMethod1 != "" {
			objectDataLocalMap["HttpCheckMethod"] = httpCheckMethod1
		}
		healthCheckHttpCode1, _ := jsonpath.Get("$[0].health_check_http_code", v)
		if healthCheckHttpCode1 != nil && healthCheckHttpCode1 != "" {
			objectDataLocalMap["HealthCheckHttpCode"] = healthCheckHttpCode1
		}
		healthCheckReq1, _ := jsonpath.Get("$[0].health_check_req", v)
		if healthCheckReq1 != nil && healthCheckReq1 != "" {
			objectDataLocalMap["HealthCheckReq"] = healthCheckReq1
		}
		healthCheckExp1, _ := jsonpath.Get("$[0].health_check_exp", v)
		if healthCheckExp1 != nil && healthCheckExp1 != "" {
			objectDataLocalMap["HealthCheckExp"] = healthCheckExp1
		}
		healthCheckHttpVersion1, _ := jsonpath.Get("$[0].health_check_http_version", v)
		if healthCheckHttpVersion1 != nil && healthCheckHttpVersion1 != "" {
			objectDataLocalMap["HealthCheckHttpVersion"] = healthCheckHttpVersion1
		}

		request["HealthCheckConfig"] = objectDataLocalMap
	}
	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_nlb_server_group", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["ServerGroupId"]))

	nlbServiceV2 := NewService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, nlbServiceV2.NlbServerGroupStateRefreshFunc(d.Id(), "ServerGroupStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	if err := resourceServerGroupSyncServers(d, meta, d.Timeout(schema.TimeoutCreate)); err != nil {
		return err
	}

	return resourceServerGroupRead(d, meta)
}

func serverGroupHealthCheckEnabledFromConfig(d *schema.ResourceData) (bool, bool) {
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || !rawConfig.IsKnown() || rawConfig.IsNull() {
		return false, false
	}
	healthCheck := rawConfig.GetAttr("health_check")
	if !healthCheck.IsKnown() || healthCheck.IsNull() || healthCheck.LengthInt() == 0 {
		return false, false
	}
	element := healthCheck.Index(cty.NumberIntVal(0))
	if !element.IsKnown() || element.IsNull() {
		return false, false
	}
	value := element.GetAttr("health_check_enabled")
	if !value.IsKnown() || value.IsNull() {
		return false, false
	}
	return value.True(), true
}

func resourceServerGroupRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	nlbServiceV2 := NewService(client)

	objectRaw, err := nlbServiceV2.DescribeNlbServerGroup(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_nlb_server_group DescribeNlbServerGroup Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("address_ip_version", objectRaw["AddressIPVersion"])
	d.Set("ip_version_affinity_mode", objectRaw["IpVersionAffinityMode"])
	d.Set("any_port_enabled", objectRaw["AnyPortEnabled"])
	d.Set("connection_drain_enabled", objectRaw["ConnectionDrainEnabled"])
	d.Set("connection_drain_timeout", objectRaw["ConnectionDrainTimeout"])
	d.Set("preserve_client_ip_enabled", objectRaw["PreserveClientIpEnabled"])
	d.Set("protocol", objectRaw["Protocol"])
	d.Set("region_id", objectRaw["RegionId"])
	d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	d.Set("scheduler", objectRaw["Scheduler"])
	d.Set("server_group_name", objectRaw["ServerGroupName"])
	d.Set("server_group_type", objectRaw["ServerGroupType"])
	d.Set("status", objectRaw["ServerGroupStatus"])
	d.Set("vpc_id", objectRaw["VpcId"])

	healthCheckMaps := make([]map[string]interface{}, 0)
	healthCheckMap := make(map[string]interface{})
	healthCheckRaw := make(map[string]interface{})
	if objectRaw["HealthCheck"] != nil {
		healthCheckRaw = objectRaw["HealthCheck"].(map[string]interface{})
	}
	if len(healthCheckRaw) > 0 {
		healthCheckMap["health_check_connect_port"] = healthCheckRaw["HealthCheckConnectPort"]
		healthCheckMap["health_check_connect_timeout"] = healthCheckRaw["HealthCheckConnectTimeout"]
		healthCheckMap["health_check_domain"] = healthCheckRaw["HealthCheckDomain"]
		if healthCheckEnabled, ok := healthCheckRaw["HealthCheckEnabled"]; ok && healthCheckEnabled != nil {
			healthCheckMap["health_check_enabled"] = healthCheckEnabled
		} else {
			healthCheckMap["health_check_enabled"] = true
		}
		healthCheckMap["health_check_exp"] = healthCheckRaw["HealthCheckExp"]
		healthCheckMap["health_check_interval"] = healthCheckRaw["HealthCheckInterval"]
		healthCheckMap["health_check_req"] = healthCheckRaw["HealthCheckReq"]
		healthCheckMap["health_check_type"] = healthCheckRaw["HealthCheckType"]
		healthCheckMap["health_check_url"] = healthCheckRaw["HealthCheckUrl"]
		healthCheckMap["healthy_threshold"] = healthCheckRaw["HealthyThreshold"]
		healthCheckMap["http_check_method"] = healthCheckRaw["HttpCheckMethod"]
		healthCheckMap["unhealthy_threshold"] = healthCheckRaw["UnhealthyThreshold"]
		healthCheckMap["health_check_http_version"] = healthCheckRaw["HealthCheckHttpVersion"]

		healthCheckMap["health_check_http_code"] = healthCheckRaw["HealthCheckHttpCode"]
		healthCheckMaps = append(healthCheckMaps, healthCheckMap)
	}
	if err := d.Set("health_check", healthCheckMaps); err != nil {
		return err
	}
	tagsMaps := objectRaw["Tags"]
	d.Set("tags", tags.TagsToMap(tagsMaps))

	// The backend list always runs: a group whose configuration declares no
	// servers can still carry backends created out of band or left behind by
	// an earlier declaration, and Read must reflect them in the state — a
	// refresh that skips ListServerGroupServers leaves state.servers empty,
	// so the first configuration that declares servers = [A] plans only the
	// add of A while the out-of-band B stays, and the tail read pulls [A, B]
	// back and fails with an inconsistent result after apply. The retention
	// semantics are unaffected: resourceServerGroupSyncServers only writes
	// when the configuration declares the set, so a legacy configuration
	// still keeps its out-of-band backends untouched. Reading the servers
	// needs the nlb:ListServerGroupServers permission for every server
	// group, declared or not.
	serversRaw, err := nlbServiceV2.DescribeNlbServerGroupServers(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			// The main query above just confirmed the group exists, so a
			// 404 from the backend list is not the absence of the
			// resource: only a not-found main query may clear the state
			// (R-ERR-02), and a sub-query 404 — a delete racing the read,
			// or a transient inconsistency between the two calls — must
			// not drop the just-confirmed group from the state, or the
			// next plan would rebuild a group that still carries traffic.
			// Re-check the main resource instead: gone means the destroy
			// goal holds and the state is cleaned through the main
			// resource's own absence; still there means the read fails
			// with the sub-query error and the state keeps the group for
			// the next refresh.
			if _, mainErr := nlbServiceV2.DescribeNlbServerGroup(d.Id()); mainErr != nil {
				if errs.NotFoundError(mainErr) {
					log.Printf("[DEBUG] Resource alicloud_nlb_server_group deleted between the group read and the servers read: %s", mainErr)
					d.SetId("")
					return nil
				}
				return errs.WrapError(mainErr)
			}
			return errs.WrapError(err)
		}
		return errs.WrapError(err)
	}
	if err := d.Set("servers", nlbServerGroupServersState(serversRaw)); err != nil {
		return err
	}

	d.Set("connection_drain", d.Get("connection_drain_enabled"))
	return nil
}

// nlbServerGroupServersState converts a DescribeNlbServerGroupServers
// response into the state representation of the servers set. Import goes
// through schema.ImportStatePassthrough, so the SDK-driven Read that fills
// the imported state uses this conversion too.
func nlbServerGroupServersState(serversRaw []map[string]interface{}) []map[string]interface{} {
	serversMaps := make([]map[string]interface{}, 0, len(serversRaw))
	for _, serverRaw := range serversRaw {
		serversMaps = append(serversMaps, map[string]interface{}{
			"description": serverRaw["Description"],
			"port":        serverRaw["Port"],
			"server_id":   serverRaw["ServerId"],
			"server_ip":   serverRaw["ServerIp"],
			"server_type": serverRaw["ServerType"],
			"status":      serverRaw["Status"],
			"weight":      serverRaw["Weight"],
			"zone_id":     serverRaw["ZoneId"],
		})
	}
	return serversMaps
}

func resourceServerGroupUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	var err error
	action := "UpdateServerGroupAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ServerGroupId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if d.HasChange("connection_drain") {
		update = true
		request["ConnectionDrainEnabled"] = d.Get("connection_drain")
	}

	if d.HasChange("connection_drain_enabled") {
		update = true
		request["ConnectionDrainEnabled"] = d.Get("connection_drain_enabled")
	}

	if d.HasChange("connection_drain_timeout") {
		update = true
		request["ConnectionDrainTimeout"] = d.Get("connection_drain_timeout")
	}

	if d.HasChange("scheduler") {
		update = true
		request["Scheduler"] = d.Get("scheduler")
	}

	if d.HasChange("preserve_client_ip_enabled") {
		update = true
		request["PreserveClientIpEnabled"] = d.Get("preserve_client_ip_enabled")
	}

	if d.HasChange("ip_version_affinity_mode") {
		update = true
		request["IpVersionAffinityMode"] = d.Get("ip_version_affinity_mode")
	}

	if d.HasChange("health_check") {
		update = true
		objectDataLocalMap := make(map[string]interface{})

		if v := d.Get("health_check"); v != nil {
			healthCheckEnabled1, _ := jsonpath.Get("$[0].health_check_enabled", v)
			if healthCheckEnabled1 != nil && (d.HasChange("health_check.0.health_check_enabled") || healthCheckEnabled1 != "") {
				objectDataLocalMap["HealthCheckEnabled"] = healthCheckEnabled1
			}
			healthCheckType1, _ := jsonpath.Get("$[0].health_check_type", v)
			if healthCheckType1 != nil && (d.HasChange("health_check.0.health_check_type") || healthCheckType1 != "") {
				objectDataLocalMap["HealthCheckType"] = healthCheckType1
			}
			healthCheckConnectPort1, _ := jsonpath.Get("$[0].health_check_connect_port", v)
			if healthCheckConnectPort1 != nil && (d.HasChange("health_check.0.health_check_connect_port") || healthCheckConnectPort1 != "") {
				objectDataLocalMap["HealthCheckConnectPort"] = healthCheckConnectPort1
			}
			healthyThreshold1, _ := jsonpath.Get("$[0].healthy_threshold", v)
			if healthyThreshold1 != nil && (d.HasChange("health_check.0.healthy_threshold") || healthyThreshold1 != "") && healthyThreshold1.(int) > 0 {
				objectDataLocalMap["HealthyThreshold"] = healthyThreshold1
			}
			unhealthyThreshold1, _ := jsonpath.Get("$[0].unhealthy_threshold", v)
			if unhealthyThreshold1 != nil && (d.HasChange("health_check.0.unhealthy_threshold") || unhealthyThreshold1 != "") && unhealthyThreshold1.(int) > 0 {
				objectDataLocalMap["UnhealthyThreshold"] = unhealthyThreshold1
			}
			healthCheckConnectTimeout1, _ := jsonpath.Get("$[0].health_check_connect_timeout", v)
			if healthCheckConnectTimeout1 != nil && (d.HasChange("health_check.0.health_check_connect_timeout") || healthCheckConnectTimeout1 != "") && healthCheckConnectTimeout1.(int) > 0 {
				objectDataLocalMap["HealthCheckConnectTimeout"] = healthCheckConnectTimeout1
			}
			healthCheckInterval1, _ := jsonpath.Get("$[0].health_check_interval", v)
			if healthCheckInterval1 != nil && (d.HasChange("health_check.0.health_check_interval") || healthCheckInterval1 != "") && healthCheckInterval1.(int) > 0 {
				objectDataLocalMap["HealthCheckInterval"] = healthCheckInterval1
			}
			healthCheckDomain1, _ := jsonpath.Get("$[0].health_check_domain", v)
			if healthCheckDomain1 != nil && (d.HasChange("health_check.0.health_check_domain") || healthCheckDomain1 != "") {
				objectDataLocalMap["HealthCheckDomain"] = healthCheckDomain1
			}
			healthCheckUrl1, _ := jsonpath.Get("$[0].health_check_url", v)
			if healthCheckUrl1 != nil && (d.HasChange("health_check.0.health_check_url") || healthCheckUrl1 != "") {
				objectDataLocalMap["HealthCheckUrl"] = healthCheckUrl1
			}
			httpCheckMethod1, _ := jsonpath.Get("$[0].http_check_method", v)
			if httpCheckMethod1 != nil && (d.HasChange("health_check.0.http_check_method") || httpCheckMethod1 != "") {
				objectDataLocalMap["HttpCheckMethod"] = httpCheckMethod1
			}
			healthCheckHttpCode1, _ := jsonpath.Get("$[0].health_check_http_code", d.Get("health_check"))
			if healthCheckHttpCode1 != nil && (d.HasChange("health_check.0.health_check_http_code") || healthCheckHttpCode1 != "") {
				objectDataLocalMap["HealthCheckHttpCode"] = healthCheckHttpCode1
			}
			healthCheckReq1, _ := jsonpath.Get("$[0].health_check_req", v)
			if healthCheckReq1 != nil && (d.HasChange("health_check.0.health_check_req") || healthCheckReq1 != "") {
				objectDataLocalMap["HealthCheckReq"] = healthCheckReq1
			}
			healthCheckExp1, _ := jsonpath.Get("$[0].health_check_exp", v)
			if healthCheckExp1 != nil && (d.HasChange("health_check.0.health_check_exp") || healthCheckExp1 != "") {
				objectDataLocalMap["HealthCheckExp"] = healthCheckExp1
			}
			healthCheckHttpVersion1, _ := jsonpath.Get("$[0].health_check_http_version", v)
			if healthCheckHttpVersion1 != nil && (d.HasChange("health_check.0.health_check_http_version") || healthCheckHttpVersion1 != "") {
				objectDataLocalMap["HealthCheckHttpVersion"] = healthCheckHttpVersion1
			}

			request["HealthCheckConfig"] = objectDataLocalMap
		}
	}

	if d.HasChange("server_group_name") {
		update = true
	}
	request["ServerGroupName"] = d.Get("server_group_name")
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)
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
		nlbServiceV2 := NewService(client)
		stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, nlbServiceV2.NlbServerGroupStateRefreshFunc(d.Id(), "ServerGroupStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "MoveResourceGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ResourceId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if _, ok := d.GetOk("resource_group_id"); ok && d.HasChange("resource_group_id") {
		update = true
	}
	request["NewResourceGroupId"] = d.Get("resource_group_id")
	request["ResourceType"] = "servergroup"
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)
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

	if d.HasChange("tags") {
		nlbServiceV2 := NewService(client)
		if err := nlbServiceV2.SetResourceTags(d, "servergroup"); err != nil {
			return errs.WrapError(err)
		}
	}

	if err := resourceServerGroupSyncServers(d, meta, d.Timeout(schema.TimeoutUpdate)); err != nil {
		return err
	}

	d.Partial(false)
	return resourceServerGroupRead(d, meta)
}

func resourceServerGroupDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	// DeleteServerGroup deletes the server group together with the backend
	// servers it carries: the official API contract only requires that the
	// group is not used by any listener, and a non-empty group is a valid
	// delete target, so the destroy path does not unbind the backends first.
	// A pre-delete batch removal would also strip the backends of a group
	// whose configuration never declared servers — import and refresh write
	// the remote backends into the state, so d.Get("servers") is non-empty
	// even without a single servers block — and a listener that still uses
	// the group would then forward to an empty group while the delete itself
	// keeps failing. The backends are not owned by this resource once the
	// group itself is being destroyed.
	// A group deleted out-of-band answers DeleteServerGroup with the
	// group-level 404 and converges as destroyed instead of failing the
	// destroy forever. A group that is still referenced (a listener still
	// forwards to it) fails with 400 ResourceInUse.ServerGroup: the backends
	// stay attached and the error below tells the user to remove the
	// references first — the code alone does not tell which side of the
	// reference boundary holds it.
	action := "DeleteServerGroup"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["ServerGroupId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)
		request["ClientToken"] = helper.BuildClientToken(action)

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
		if errs.NotFoundError(err) {
			return nil
		}
		if errs.IsExpectedErrors(err, []string{"ResourceInUse.ServerGroup"}) {
			// The backends stay attached (none were removed upfront), so a
			// listener that still forwards to the group keeps its traffic
			// target. The code does not tell which resource holds the
			// reference, so the error prompts the user to remove the
			// references on the other side of the boundary.
			return errs.WrapErrorf(err, "Resource %s DeleteServerGroup Failed!!! The server group is still in use, most likely because a listener still references it. Remove the references to this server group (for example the alicloud_nlb_listener resources that forward to it) before destroying it. The backend servers of the group are kept", d.Id())
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	nlbServiceV2 := NewService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"Succeeded"}, d.Timeout(schema.TimeoutDelete), 5*time.Second, nlbServiceV2.DescribeAsyncNlbServerGroupStateRefreshFunc(d, response, "$.Status", []string{}))
	if jobDetail, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id(), jobDetail)
	}

	return nil
}

// nlbServerGroupHealthCheckHttpCodeDiffSuppressFunc suppresses order-only
// changes on health_check_http_code: the API accepts the codes as a set and
// returns them in an arbitrary order, so member order is not part of the
// attribute's semantics. The SDK invokes the suppressor once per changed list
// element, where the element values alone cannot decide reorder-ness, so the
// full old and new lists are read from the resource data. The unit net calls
// this function with a nil ResourceData and the member lists serialized as
// comma-joined strings.
func nlbServerGroupHealthCheckHttpCodeDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	if d == nil {
		return nlbServerGroupHealthCheckHttpCodeSameMembers(strings.Split(old, ","), strings.Split(new, ","))
	}
	i := strings.LastIndexByte(k, '.')
	if i <= 0 {
		return false
	}
	o, n := d.GetChange(k[:i])
	oldList, ok := o.([]interface{})
	if !ok {
		return false
	}
	newList, ok := n.([]interface{})
	if !ok {
		return false
	}
	oldMembers, ok := nlbServerGroupHealthCheckHttpCodeMembers(oldList)
	if !ok {
		return false
	}
	newMembers, ok := nlbServerGroupHealthCheckHttpCodeMembers(newList)
	if !ok {
		return false
	}
	return nlbServerGroupHealthCheckHttpCodeSameMembers(oldMembers, newMembers)
}

// nlbServerGroupHealthCheckHttpCodeMembers converts a state or config list to
// its member strings; a non-string member never suppresses.
func nlbServerGroupHealthCheckHttpCodeMembers(list []interface{}) ([]string, bool) {
	members := make([]string, len(list))
	for i, item := range list {
		member, ok := item.(string)
		if !ok {
			return nil, false
		}
		members[i] = member
	}
	return members, true
}

// nlbServerGroupHealthCheckHttpCodeSameMembers reports whether two member
// lists carry the same members with the same multiplicity, ignoring order.
func nlbServerGroupHealthCheckHttpCodeSameMembers(old, new []string) bool {
	if len(old) != len(new) {
		return false
	}
	sortedOld := append([]string(nil), old...)
	sortedNew := append([]string(nil), new...)
	sort.Strings(sortedOld)
	sort.Strings(sortedNew)
	for i := range sortedNew {
		if sortedNew[i] != sortedOld[i] {
			return false
		}
	}
	return true
}

// resourceServerGroupSyncServers reconciles the backend servers of a server
// group with the servers set in the configuration: it is called at the end of
// both Create and Update with the matching operation timeout. It first
// re-runs the servers entry validation (see
// nlbServerGroupValidateServerEntries) with the server_group_type apply
// resolved, then the two set differences drive the reconciliation. A
// modified entry (a weight, description, port or server identity change)
// hashes differently on both sides, so it appears in both difference sets;
// entries that only changed their weight or description are paired by their
// API identity and updated in place with UpdateServerGroupServersAttribute,
// the same mechanism the server attachment resource uses, so the backend is
// never detached from the group while a new weight or description is applied.
//
// The co-existable backends — the added entries without a removed
// counterpart and the removed entries without an added counterpart, plus
// entries whose hashed identity members (server_id, server_type,
// server_ip, port) changed — can share the group while the replacement
// runs, so the new backends are added first and the old backends are
// removed only after every add landed: a remove-first order leaves the
// group without its only backend when the add fails (including on quota
// exhaustion), while a listener keeps forwarding to the group. Any add
// failure therefore stops the reconciliation before the first
// RemoveServersFromServerGroup and keeps the old backends attached. An
// entry whose description is being cleared
// (UpdateServerGroupServersAttribute cannot clear a description: the API
// requires 2-256 characters when the parameter is present) is the
// exception: its old and new forms share the API identity and cannot
// coexist, so each such rebuild pair is applied alone — the old member is
// removed, then the new one added.
//
// All three API actions accept at most 200 servers per call, so every
// difference set is chunked and each chunk waits for the server group to
// return to the Available state before the next one is submitted — which
// only tells the configuration operation completed, not that the new
// backends passed the health checks of the listeners using the group.
func resourceServerGroupSyncServers(d *schema.ResourceData, meta interface{}, timeout time.Duration) error {
	if !d.HasChange("servers") {
		return nil
	}
	// The plan-time CustomizeDiff skips the group-type linkage while
	// server_group_type is unknown at plan time; apply has the concrete
	// value, so the shared validation runs again before any write call. A
	// mismatched entry would otherwise fail mid-reconciliation with 400
	// Mismatch.ServerType, after other entries of the same apply have
	// already been written; the duplicate check likewise guards the batched
	// add against 400
	// DuplicatedParam.Server. CreateServerGroup defaults an omitted type
	// to Instance, so the empty value maps to it here.
	serverGroupType, _ := d.Get("server_group_type").(string)
	if serverGroupType == "" {
		serverGroupType = "Instance"
	}
	if err := nlbServerGroupValidateServerEntries(serverGroupType, d.Get("any_port_enabled").(bool), true, d.Get("servers").(*schema.Set).List()); err != nil {
		return err
	}
	client := meta.(*client.AliyunClient)
	nlbServiceV2 := NewService(client)

	// All three call sets below settle asynchronously: the group leaves the
	// Available state while a chunk is being applied, and the next call of
	// any kind fails with 400 IncorrectStatus.serverGroup in that window.
	// Each chunk therefore waits for the group to return to Available —
	// which only tells the configuration operation completed, not that the
	// new backends passed the health checks of the listeners using the
	// group — before the next one is submitted.
	waitAvailable := func() error {
		stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, timeout, 5*time.Second, nlbServiceV2.NlbServerGroupStateRefreshFunc(d.Id(), "ServerGroupStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		return nil
	}

	oldServers, newServers := d.GetChange("servers")
	removedServers := oldServers.(*schema.Set).Difference(newServers.(*schema.Set)).List()
	addedServers := newServers.(*schema.Set).Difference(oldServers.(*schema.Set)).List()

	// Pair the removed and added entries by API identity: a pair differs
	// only in weight or description, so the added entry can be applied on
	// the existing backend without a detach window. The configuration side
	// leaves server_ip unset for Ecs/Eni/Eci backends while the state side
	// carries the value Read filled from the API, so an added entry whose
	// server_ip is empty also pairs by server_id, server_type and port; the
	// update request then carries the paired entry's server_ip. A pair that
	// cannot be applied in place (a description being cleared) shares the
	// API identity, so its old and new forms cannot coexist and it is
	// rebuilt member by member instead of joining the co-existable
	// add/remove sets. Entries that failed to pair are co-existable: they
	// are added (removed) with the old (new) member still attached.
	removedByIdentity := make(map[string]map[string]interface{}, len(removedServers))
	removedByTuple := make(map[string][]map[string]interface{}, len(removedServers))
	for _, server := range removedServers {
		removed := server.(map[string]interface{})
		identity := nlbServerGroupServerIdentity(removed)
		removedByIdentity[identity] = removed
		tuple := nlbServerGroupServerTuple(removed)
		removedByTuple[tuple] = append(removedByTuple[tuple], removed)
	}
	type nlbServerGroupRebuildPair struct {
		removed map[string]interface{}
		added   map[string]interface{}
	}
	updatedServers := make([]interface{}, 0, len(addedServers))
	plainAddedServers := make([]interface{}, 0, len(addedServers))
	rebuildPairs := make([]nlbServerGroupRebuildPair, 0)
	for _, server := range addedServers {
		added := server.(map[string]interface{})
		removed, ok := removedByIdentity[nlbServerGroupServerIdentity(added)]
		if !ok {
			// The fallback only pairs when exactly one unpaired removed
			// entry matches the three configuration-carried members, so a
			// group with two backends differing only in server_ip keeps
			// the remove+add rebuild for both.
			var candidates []map[string]interface{}
			if addedServerIp, _ := added["server_ip"].(string); addedServerIp == "" {
				for _, candidate := range removedByTuple[nlbServerGroupServerTuple(added)] {
					if _, unpaired := removedByIdentity[nlbServerGroupServerIdentity(candidate)]; unpaired {
						candidates = append(candidates, candidate)
					}
				}
			}
			if len(candidates) == 1 {
				removed, ok = candidates[0], true
			}
		}
		if !ok {
			plainAddedServers = append(plainAddedServers, added)
			continue
		}
		// The pair shares the API identity: claim the removed entry so no
		// other added entry pairs with it, then split it by whether the API
		// can apply the new form without a detach.
		delete(removedByIdentity, nlbServerGroupServerIdentity(removed))
		if nlbServerGroupUpdatableInPlace(removed, added) {
			updatedServers = append(updatedServers, nlbServerGroupPairServerIp(removed, added))
			continue
		}
		rebuildPairs = append(rebuildPairs, nlbServerGroupRebuildPair{removed: removed, added: added})
	}
	plainRemovedServers := make([]interface{}, 0, len(removedByIdentity))
	for _, removed := range removedByIdentity {
		plainRemovedServers = append(plainRemovedServers, removed)
	}

	// In-place updates first: they never detach a backend, and settling
	// them before the add/remove churn keeps the IncorrectStatus window of
	// the later chunks short.
	for _, chunk := range nlbServerGroupChunkServers(updatedServers) {
		if err := nlbServerGroupUpdateServers(d, client, d.Id(), chunk, timeout); err != nil {
			return err
		}
		if err := waitAvailable(); err != nil {
			return err
		}
	}
	// The new backends are added before any old backend is removed: the
	// co-existable members can share the group, and a failure of any add
	// chunk — including a quota rejection — stops the reconciliation before
	// the first RemoveServersFromServerGroup, so the old backends stay
	// attached and a listener keeps its traffic target. A remove-first
	// order would leave the group empty (or without its only backend) when
	// the add fails.
	for _, chunk := range nlbServerGroupChunkServers(plainAddedServers) {
		if err := nlbServerGroupAddServers(d, client, d.Id(), chunk, timeout); err != nil {
			return err
		}
		if err := waitAvailable(); err != nil {
			return err
		}
	}
	// A rebuild pair shares the API identity, so the old member must be
	// gone before the new one can be added: each pair is applied alone,
	// removing the old member and adding the new one, and a failure of one
	// pair stops the remaining work — the not-yet-rebuilt pairs keep their
	// old form, which the next apply reconciles again.
	for _, pair := range rebuildPairs {
		if err := nlbServerGroupRemoveServers(d, client, d.Id(), []interface{}{pair.removed}, timeout); err != nil {
			return err
		}
		if err := waitAvailable(); err != nil {
			return err
		}
		if err := nlbServerGroupAddServers(d, client, d.Id(), []interface{}{pair.added}, timeout); err != nil {
			return err
		}
		if err := waitAvailable(); err != nil {
			return err
		}
	}
	// The old backends are removed last, only after every add landed: by
	// then the group carries both forms and the removal cannot leave it
	// without backends that the configuration still declares.
	for _, chunk := range nlbServerGroupChunkServers(plainRemovedServers) {
		if err := nlbServerGroupRemoveServers(d, client, d.Id(), chunk, timeout); err != nil {
			return err
		}
		if err := waitAvailable(); err != nil {
			return err
		}
	}
	return nil
}

// nlbServerGroupServersHash is the element hash of the servers set.
// server_ip joins the hash only for Ip backends: the API identity of a
// backend is the ServerId/ServerType/ServerIp/Port tuple, so two Ip entries
// that differ only in server_ip are two distinct backends and must hash
// differently — with server_ip excluded the set would silently keep only
// one of them while the API accepts both. An Ip entry cannot omit
// server_ip (the validation requires it), so the member is present on both
// the configuration and the state side and the hash stays stable across
// applies. Ecs/Eni/Eci backends keep server_ip out of the hash on purpose:
// the API derives it from server_id and the configuration leaves it unset
// while Read fills it into the state, so a configuration entry that leaves
// server_ip unset hashes the same as the state entry and the entry is not
// rebuilt (remove+add) on every apply. The remaining members stay in:
// identity changes (server_id, server_type, port) rebuild the backend, and
// weight or description changes drive the in-place update. The pure
// Computed members (status, zone_id) never enter the hash. Element maps can
// omit a member or carry nil (the configuration side zeroes unset members,
// and Read fills them from the API), so every member is normalized to the
// zero value of its declared type: an unset member hashes equal to the same
// zero value coming back from the API.
func nlbServerGroupServersHash(v interface{}) int {
	server, ok := v.(map[string]interface{})
	if !ok {
		return 0
	}
	members := []string{"server_id", "server_type", "port", "weight", "description"}
	texts := make([]string, len(members))
	for i, member := range members {
		value, ok := server[member]
		if !ok || value == nil {
			// "" for the string members, 0 for port and weight.
			if member == "port" || member == "weight" {
				texts[i] = "0"
			}
			continue
		}
		switch typed := value.(type) {
		case string:
			texts[i] = typed
		case int:
			texts[i] = strconv.Itoa(typed)
		default:
			// Read builds element maps from API values, where numbers can
			// arrive as float64; both 80 and 80.0 must hash as "80".
			texts[i] = fmt.Sprintf("%v", value)
		}
	}
	if serverType, _ := server["server_type"].(string); serverType == "Ip" {
		// See the function comment: only Ip backends carry a declared
		// server_ip the API identity depends on.
		serverIp, _ := server["server_ip"].(string)
		texts = append(texts, serverIp)
	}
	return helper.Hashcode(strings.Join(texts, "|"))
}

// resourceServerGroupValidateServers is the CustomizeDiff of the server
// group: it validates the cross-field constraints of the servers entries at
// plan time, before any API call, against the configuration as Terraform has
// decoded it (GetRawConfig). A value Terraform has not resolved yet ((known
// after apply)) must not be folded into its type zero value here, because
// the zero values participate in the cross-field checks: an unknown
// any_port_enabled would read as false and reject the port-omitted entries
// of a legal all-port configuration, and an unknown server_id, server_type
// or port member would raise the required and port errors of a genuinely
// invalid entry. The plan-time deferrals: server_group_type may be unknown
// (an unset Optional+Computed value on create, or a reference Terraform has
// not resolved yet), in which case the group-type linkage is skipped;
// any_port_enabled may be unknown the same way, in which case the port
// linkage is skipped — the unknown value is distinct from the null the
// configuration carries when the argument is omitted, and only the omitted
// form falls back to the state value on update (d.Get of an unresolved
// Optional+Computed value reads the zero value, which is exactly the fold
// the deferral must avoid); a servers member that
// is Optional+Computed (port, server_ip) and left unset in the
// configuration defers only the checks that read it, because the plan value
// is the state value or the API default, not the zero value; an attribute
// Terraform has not resolved at all makes the whole set unknown, in which
// case no entry is validated. resourceServerGroupSyncServers re-runs the
// validation with the final values apply resolved, before any write call.
// It only rejects invalid configurations with an error; it never rewrites
// the diff, so the Optional+Computed retention semantics of the servers set
// are untouched.
func resourceServerGroupValidateServers(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	raw := d.GetRawConfig()
	if raw == cty.NilVal || !raw.IsKnown() || raw.IsNull() {
		return nil
	}
	servers := raw.GetAttr("servers")
	if !servers.IsKnown() || servers.IsNull() {
		// The set is undeclared in the configuration or unknown at plan
		// time; the apply-time validation covers the entries once their
		// values are final.
		return nil
	}
	anyPortEnabled, anyPortKnown := false, false
	if anyPort := raw.GetAttr("any_port_enabled"); anyPort.IsKnown() && !anyPort.IsNull() {
		anyPortEnabled, anyPortKnown = anyPort.True(), true
	} else if anyPort.IsNull() && d.Id() != "" {
		// An update that omits any_port_enabled keeps the state value, which
		// the plan has already resolved; only a create (or an unresolved
		// reference) leaves the value unknown. An unknown value is not null,
		// so it must not enter this branch: an Optional+Computed value the
		// plan marks (known after apply) reads as the zero value false
		// through d.Get, which would reject the port-0 entries of a legal
		// all-port configuration — the linkage is deferred to the apply-time
		// validation instead.
		anyPortEnabled, anyPortKnown = d.Get("any_port_enabled").(bool), true
	}
	serverGroupType, _ := d.Get("server_group_type").(string)
	entries := make([]interface{}, 0, servers.LengthInt())
	for it := servers.ElementIterator(); it.Next(); {
		_, entry := it.Element()
		if !entry.IsKnown() || !nlbServerGroupConfigMembersKnown(entry) {
			// A member Terraform has not resolved yet: the zero value it
			// would fold into here (an empty server_id, a zero port) must
			// not raise the errors of a genuinely invalid entry, so the
			// entry is validated again once apply resolved the member.
			continue
		}
		entries = append(entries, nlbServerGroupConfigEntryMap(entry))
	}
	return nlbServerGroupValidateServerEntries(serverGroupType, anyPortEnabled, anyPortKnown, entries)
}

// nlbServerGroupConfigMembersKnown reports whether every member of a raw
// configuration servers entry that the validation reads has been resolved
// by Terraform. A known set cannot carry an unknown member (Terraform
// collapses a set with an unresolved attribute into an unknown set), so
// this only guards the iteration against that collapsing not applying.
func nlbServerGroupConfigMembersKnown(entry cty.Value) bool {
	for _, member := range []string{"server_id", "server_type", "server_ip", "port", "description"} {
		if value := entry.GetAttr(member); !value.IsKnown() {
			return false
		}
	}
	return true
}

// nlbServerGroupConfigEntryMap converts a raw configuration servers entry
// into the map shape nlbServerGroupValidateServerEntries validates.
// server_id, server_type and description are plain Optional members: the
// configuration must carry them, so an unset member reads as the zero value
// exactly as the entries the SDK reads at apply. port and server_ip are
// Optional+Computed: a member left unset in the configuration is not the
// zero value at plan time (it is the state value on update or the API
// default on create), so it is left out of the map and only the checks
// that read it are deferred to the apply-time validation. weight is not
// validated, so it is left out.
func nlbServerGroupConfigEntryMap(entry cty.Value) map[string]interface{} {
	converted := map[string]interface{}{
		"server_id":   nlbServerGroupConfigText(entry.GetAttr("server_id")),
		"server_type": nlbServerGroupConfigText(entry.GetAttr("server_type")),
		"description": nlbServerGroupConfigText(entry.GetAttr("description")),
	}
	if port := entry.GetAttr("port"); port.IsKnown() && !port.IsNull() {
		value, _ := port.AsBigFloat().Int64()
		converted["port"] = int(value)
	}
	if serverIp := entry.GetAttr("server_ip"); serverIp.IsKnown() && !serverIp.IsNull() {
		converted["server_ip"] = serverIp.AsString()
	}
	return converted
}

// nlbServerGroupConfigText reads a string member of a raw configuration
// servers entry; an unset or unresolved member yields the empty string.
func nlbServerGroupConfigText(value cty.Value) string {
	if !value.IsKnown() || value.IsNull() {
		return ""
	}
	return value.AsString()
}

// nlbServerGroupValidateServerEntries holds the servers entry validation
// shared by the plan-time CustomizeDiff and the apply-time write path of
// resourceServerGroupSyncServers. The servers maps of the two callers
// differ in one respect: the apply path reads them through the SDK, so
// every member is present with its resolved value, while the plan path
// converts the raw configuration, which leaves an unset Optional+Computed
// member (port, server_ip) out of the map entirely instead of folding it
// into the zero value — at plan time that member is the state value on
// update or the API default on create, not the zero value, so folding it
// would raise the errors of a genuinely invalid entry. A member left out
// defers only the checks that read it to the apply-time validation; the
// checks that do not read it still run. An empty groupType skips the
// group-type linkage only: the caller could not know the concrete value
// (see resourceServerGroupValidateServers), and the write path
// re-validates with it. anyPortKnown reports whether anyPortEnabled is the
// final value (the apply path always passes true): the plan-time caller
// may not have the value yet, and an unknown value must not gate the port
// through its type zero value false, so both port checks are skipped until
// the value is known. The per-entry checks: every entry requires
// server_id and server_type, an Ip-type entry requires server_ip,
// any_port_enabled gates the port in both directions (the request list
// always sends Port, including the 0 of an all-port group; a non-zero port
// conflicts with an all-port group, which forwards to the port of the
// frontend request), and a non-empty description is bounded to the API's
// 2-256 characters. The group-type linkage: an Ip-type server group only
// accepts Ip backends and an Instance-type group only accepts Ecs, Eni and
// Eci, because AddServersToServerGroup rejects a mismatched entry with 400
// Mismatch.ServerType and on update that failure would land after
// RemoveServersFromServerGroup has already dropped the existing backends,
// leaving the group empty. The duplicate check: two entries that declare
// the same backend identity (server_id, server_type, server_ip and port)
// are rejected, because the set hash also covers weight and description,
// so the API identity would otherwise be declared twice and the batched
// add would fail with 400 DuplicatedParam.Server after the replace of the
// old members already removed them. Entries whose port the configuration
// leaves unset are exempt from the plan-time duplicate check: their port
// is the state value at plan time, not the zero value, so the folded
// identity would reject entries whose inherited ports differ (the F-02
// case); the apply-time validation re-runs the check with the resolved
// ports.
func nlbServerGroupValidateServerEntries(groupType string, anyPortEnabled, anyPortKnown bool, servers []interface{}) error {
	seenIdentities := make(map[string]int, len(servers))
	for i, item := range servers {
		server, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		index := i + 1
		serverId, _ := server["server_id"].(string)
		if serverId == "" {
			return fmt.Errorf("servers.%d: server_id is required for each servers entry", index)
		}
		serverType, _ := server["server_type"].(string)
		if serverType == "" {
			return fmt.Errorf("servers.%d: server_type is required for each servers entry", index)
		}
		// The group type gates the backend types the API accepts, so a
		// mismatch is rejected before any write call rather than at the
		// batched add, when the removed members are already gone.
		if groupType == "Ip" && serverType != "Ip" {
			return fmt.Errorf("servers.%d: server_type must be \"Ip\" when server_group_type is \"Ip\", got %q", index, serverType)
		}
		if groupType == "Instance" && serverType == "Ip" {
			return fmt.Errorf("servers.%d: server_type must be one of \"Ecs\", \"Eni\", \"Eci\" when server_group_type is \"Instance\", got \"Ip\"", index)
		}
		if serverType == "Ip" {
			serverIp, hasServerIp := server["server_ip"].(string)
			// A server_ip the configuration leaves unset is not empty at
			// plan time (it is the state value on update or the API default
			// on create), so only a server_ip the configuration actually
			// declares empty fails here; an unset one defers to the
			// apply-time validation.
			if hasServerIp && serverIp == "" {
				return fmt.Errorf("servers.%d: server_ip is required when server_type is Ip", index)
			}
		}
		port, hasPort := server["port"].(int)
		// The port checks only run when both any_port_enabled and the port
		// itself have been resolved: an unknown any_port_enabled folded to
		// false would reject the port-omitted entries of a legal all-port
		// configuration at plan time, and a port the configuration leaves
		// unset is the state value on update or the API default on create
		// rather than 0; the apply path re-runs the checks with the final
		// values.
		if anyPortKnown && hasPort && !anyPortEnabled && port < 1 {
			return fmt.Errorf("servers.%d: port must be 1 to 65535 unless any_port_enabled is true", index)
		}
		// An all-port forwarding group sends traffic to the port of the
		// frontend request, so a backend port would conflict with the
		// group: AddServersToServerGroup rejects the combination with
		// IllegalParam.RSPortConflictWithServerGroup, and the plan fails
		// before any API call instead.
		if anyPortKnown && hasPort && anyPortEnabled && port > 0 {
			return fmt.Errorf("servers.%d: port must be 0 or omitted when any_port_enabled is true", index)
		}
		description, _ := server["description"].(string)
		if description != "" {
			if length := utf8.RuneCountInString(description); length < 2 || length > 256 {
				return fmt.Errorf("servers.%d: description must be 2 to 256 characters, got %d", index, length)
			}
		}
		identity, identityPortKnown := nlbServerGroupServerConfigIdentity(server)
		if !identityPortKnown {
			// The configuration left the Optional+Computed port unset: at
			// plan time the member is the state value on update (or the API
			// default on create), not the zero value the identity would fold
			// it into. Two entries that differ only in their inherited ports
			// (state port 80 and 81, say, distinguished by weight or
			// description in the set hash) must not be rejected here as
			// duplicates of the folded 0 identity — R-REQ-01 keeps the plan
			// passing and defers the duplicate check of such entries to the
			// apply-time validation, which sees the resolved ports.
			continue
		}
		if first, exists := seenIdentities[identity]; exists {
			return fmt.Errorf("servers.%d: duplicate backend server: server_id, server_type, server_ip and port already declared by servers.%d; weight and description do not distinguish backends, so set them on that single entry. To attach the same Eni through more than one of its private IP addresses, declare each address as its own backend with server_type = \"Ip\" (or manage them with alicloud_nlb_server_group_server_attachment), because an Eni entry resolves to a single server_ip", index, first)
		}
		seenIdentities[identity] = index
	}
	return nil
}

// nlbServerGroupServerIdentity returns the identity the server-group APIs
// use to locate a backend server: the ServerId/ServerType/ServerIp/Port
// tuple RemoveServersFromServerGroup and UpdateServerGroupServersAttribute
// both match on. The identity tuple is unique within a server group, so a
// map keyed by it pairs at most one removed entry with one added entry.
func nlbServerGroupServerIdentity(server map[string]interface{}) string {
	return fmt.Sprintf("%s|%s|%s|%d", server["server_id"], server["server_type"], server["server_ip"], server["port"])
}

// nlbServerGroupServerConfigIdentity returns the backend identity of a
// servers entry as declared in the configuration, for the duplicate check
// of nlbServerGroupValidateServerEntries. It matches
// nlbServerGroupServerIdentity except that server_ip is normalized to the
// empty value for Ecs/Eni/Eci entries: the API derives their server_ip
// from server_id, so two configuration entries that differ only in a
// declared server_ip still resolve to the same backend and the second add
// would fail with 400 DuplicatedParam.Server. Ip entries keep their
// declared server_ip, which the API requires and the entry cannot omit.
// The second return reports whether the entry declared its port: port is
// Optional+Computed, and a member the configuration leaves unset is the
// state value on update (or the API default on create) rather than the
// zero value, so the caller must not compare such entries by the folded 0
// identity — the duplicate check of entries without a declared port is
// deferred to the apply-time validation, which sees the resolved values.
func nlbServerGroupServerConfigIdentity(server map[string]interface{}) (string, bool) {
	serverType, _ := server["server_type"].(string)
	serverIp, _ := server["server_ip"].(string)
	port, hasPort := server["port"].(int)
	if serverType != "Ip" {
		serverIp = ""
	}
	return fmt.Sprintf("%s|%s|%s|%d", server["server_id"], serverType, serverIp, port), hasPort
}

// nlbServerGroupServerTuple returns the server_id/server_type/port members
// of the identity: the members a configuration entry always carries, unlike
// the server_ip the API derives for Ecs/Eni/Eci backends and Read fills
// into the state.
func nlbServerGroupServerTuple(server map[string]interface{}) string {
	return fmt.Sprintf("%s|%s|%d", server["server_id"], server["server_type"], server["port"])
}

// nlbServerGroupPairServerIp returns the added entry with the paired
// removed entry's server_ip: the state value is the one the API derived for
// the backend, and carrying it into the update request keeps the
// ServerId/ServerType/ServerIp/Port identity the API matches on complete
// for an added entry whose configuration left server_ip unset.
func nlbServerGroupPairServerIp(removed, added map[string]interface{}) map[string]interface{} {
	removedServerIp, _ := removed["server_ip"].(string)
	addedServerIp, _ := added["server_ip"].(string)
	if addedServerIp != "" || removedServerIp == "" {
		return added
	}
	merged := make(map[string]interface{}, len(added)+1)
	for member, value := range added {
		merged[member] = value
	}
	merged["server_ip"] = removedServerIp
	return merged
}

// nlbServerGroupUpdatableInPlace reports whether an added entry can update
// the removed entry it was paired with via UpdateServerGroupServersAttribute.
// The pair necessarily shares the API identity — the
// ServerId/ServerType/ServerIp/Port tuple the update API matches on — so
// the request sends the pair's own port, including the 0 of an all-port
// forwarding entry: the update API bounds Port to 0..65535 (the CRM
// contract rejects only negative or >65535 values, and the API accepts a
// Port 0 attribute update, verified against the live service), so an
// all-port backend's weight or description change also converges in place
// instead of the remove+add rebuild that would briefly detach it. The pair
// differs only in weight or description (the hash members besides the
// identity), and weight always converges in place; a description being
// cleared is not updatable, because the update API requires 2-256
// characters and cannot set an empty description, so the entry falls back
// to the remove+add rebuild that the add call clears.
func nlbServerGroupUpdatableInPlace(removed, added map[string]interface{}) bool {
	removedDescription, _ := removed["description"].(string)
	addedDescription, _ := added["description"].(string)
	if removedDescription == "" || addedDescription != "" {
		return true
	}
	return false
}

// nlbServerGroupChunkServers splits servers into chunks of at most 200
// entries, the per-call limit of AddServersToServerGroup,
// RemoveServersFromServerGroup and UpdateServerGroupServersAttribute.
func nlbServerGroupChunkServers(servers []interface{}) [][]interface{} {
	const maxServersPerCall = 200
	chunks := make([][]interface{}, 0, (len(servers)+maxServersPerCall-1)/maxServersPerCall)
	for start := 0; start < len(servers); start += maxServersPerCall {
		end := start + maxServersPerCall
		if end > len(servers) {
			end = len(servers)
		}
		chunks = append(chunks, servers[start:end])
	}
	return chunks
}

// nlbServerGroupServersRequestList converts servers set entries into API
// request objects. forRemoval keeps only the identity members
// (ServerId/ServerType/ServerIp/Port) that RemoveServersFromServerGroup uses
// to locate a backend server; otherwise Weight and Description are included
// so AddServersToServerGroup fully applies the configured entry. Port is
// sent whenever the schema supplies it, including the valid value 0 used by
// all-port forwarding groups, so the removal payload matches the identity
// the server was added with; the CustomizeDiff rejects a zero port on a
// server group that does not enable all-port forwarding, so the value 0
// only reaches the API in that case. An empty server_ip is left out.
func nlbServerGroupServersRequestList(servers []interface{}, forRemoval bool) []interface{} {
	objects := make([]interface{}, 0, len(servers))
	for _, item := range servers {
		server := item.(map[string]interface{})
		object := make(map[string]interface{})
		object["ServerId"] = server["server_id"]
		object["ServerType"] = server["server_type"]
		if v, ok := server["server_ip"].(string); ok && v != "" {
			object["ServerIp"] = v
		}
		if v, ok := server["port"].(int); ok {
			object["Port"] = v
		}
		if !forRemoval {
			// The schema default of 100 fills an unset weight, so sending
			// it unconditionally honours both the API default and an
			// explicit 0 (no forwarding).
			object["Weight"] = server["weight"]
			if v, ok := server["description"].(string); ok && v != "" {
				object["Description"] = v
			}
		}
		objects = append(objects, object)
	}
	return objects
}

// nlbServerGroupRetryableCodes lists the NLB error codes that surface while
// a server group is reconfiguring or the service is throttling and are safe
// to retry on the servers write calls and the
// ListServerGroupServers read: SystemBusy and
// QuotaExceeded.QuotaInsufficient are the transient codes the CRM contract
// declares for this API family (a 400 SystemBusy fails immediately without
// them), and IncorrectStatus.Eni covers the ENI reconfiguring window of
// Instance-type backends. The same package's attachment, listener and
// load_balancer calls already retry SystemBusy.
var nlbServerGroupRetryableCodes = []string{"IncorrectStatus.serverGroup", "OperationFailed.ResourceIsConfiguring", "Conflict.Lock", "SystemBusy", "QuotaExceeded.QuotaInsufficient", "IncorrectStatus.Eni"}

// nlbServerGroupWaitServersJobSucceeded waits for the asynchronous job a
// servers write call submitted to reach Succeeded. AddServersToServerGroup,
// UpdateServerGroupServersAttribute and RemoveServersFromServerGroup all
// answer with a JobId, and the server group itself returns to the Available
// state while a job is still Processing, so the group-level Available wait
// alone cannot tell a change whose job ended Failed from one that landed:
// the caller would count the failed change as applied. A job that reaches
// Failed therefore fails the apply with its status. A response that carries
// no JobId converges through the group-level wait the caller runs.
func nlbServerGroupWaitServersJobSucceeded(d *schema.ResourceData, client *client.AliyunClient, serverGroupId string, response map[string]interface{}, timeout time.Duration) error {
	if response == nil {
		return nil
	}
	jobId, present := response["JobId"]
	if !present || jobId == nil || fmt.Sprint(jobId) == "" {
		return nil
	}
	nlbServiceV2 := NewService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"Succeeded"}, timeout, 5*time.Second, nlbServiceV2.DescribeAsyncNlbServerGroupStateRefreshFunc(d, response, "$.Status", []string{"Failed"}))
	jobDetail, err := stateConf.WaitForState()
	if err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, serverGroupId, jobDetail)
	}
	return nil
}

// nlbServerGroupAddServersOnce submits one AddServersToServerGroup call for
// the given servers and returns the raw response and RPC error, unwrapped,
// so the caller can match the error code before deciding the failure
// handling, and wait on the JobId the call answered with.
func nlbServerGroupAddServersOnce(client *client.AliyunClient, serverGroupId string, servers []interface{}, timeout time.Duration) (map[string]interface{}, error) {
	action := "AddServersToServerGroup"
	query := make(map[string]interface{})
	request := make(map[string]interface{})
	request["ServerGroupId"] = serverGroupId
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	request["Servers"] = nlbServerGroupServersRequestList(servers, false)

	policy := helper.DefaultWritePolicy().WithExtraCodes(nlbServerGroupRetryableCodes...)
	response, err := helper.RetryWithPolicy(context.Background(), timeout, policy, func() (map[string]interface{}, error) {
		return client.RpcPost("Nlb", "2022-04-30", action, query, request, false)
	})
	logs.AddDebug(action, response, request)
	return response, err
}

// nlbServerGroupAddServers adds backend servers to a server group, batching
// the members into one AddServersToServerGroup call. Both chunked calls
// converge the server group towards the configured member set, so the
// idempotent DefaultWritePolicy applies; the SDK auto-retry is disabled so
// the policy is the single owner of the retry decisions.
//
// The API pre-validates the whole batch: when any member of the batch
// already exists on the group, the call fails with 400 DuplicatedParam.Server
// and none of the members are added. That is the steady state of an
// out-of-band backend — a group whose backends were added by hand carries an
// empty state.servers, so the first servers declaration treats every
// configured entry as an add — and failing the apply there cannot self-heal:
// the refresh gate keeps the state without the remote backend, so the next
// apply repeats the same add. Instead the batch falls back to one member per
// call; a member that still duplicates exists out-of-band and is adopted
// through the in-place attribute update, which locates the backend by the
// same identity and applies the configured weight and description, so the
// apply lands and the configured set converges.
func nlbServerGroupAddServers(d *schema.ResourceData, client *client.AliyunClient, serverGroupId string, servers []interface{}, timeout time.Duration) error {
	action := "AddServersToServerGroup"
	response, err := nlbServerGroupAddServersOnce(client, serverGroupId, servers, timeout)
	if err != nil {
		if !errs.IsExpectedErrors(err, []string{"DuplicatedParam.Server"}) {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, serverGroupId, action, errs.AlibabaCloudSdkGoERROR)
		}
		// The batch was rejected whole: at least one member already exists on
		// the group and none were added. Retry one member per call so the
		// members that are genuinely new are added; a member that still
		// duplicates is adopted through the in-place attribute update. A
		// single-member batch already pinned the duplicated member, so it is
		// adopted directly without repeating the doomed add.
		for _, server := range servers {
			if len(servers) > 1 {
				response, err = nlbServerGroupAddServersOnce(client, serverGroupId, []interface{}{server}, timeout)
				if err != nil {
					if !errs.IsExpectedErrors(err, []string{"DuplicatedParam.Server"}) {
						return errs.WrapErrorf(err, errs.DefaultErrorMsg, serverGroupId, action, errs.AlibabaCloudSdkGoERROR)
					}
				} else {
					if err := nlbServerGroupWaitServersJobSucceeded(d, client, serverGroupId, response, timeout); err != nil {
						return err
					}
					continue
				}
			}
			response, err = nlbServerGroupUpdateServersOnce(client, serverGroupId, []interface{}{server}, timeout)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, serverGroupId, "UpdateServerGroupServersAttribute", errs.AlibabaCloudSdkGoERROR)
			}
			if err := nlbServerGroupWaitServersJobSucceeded(d, client, serverGroupId, response, timeout); err != nil {
				return err
			}
		}
		return nil
	}
	return nlbServerGroupWaitServersJobSucceeded(d, client, serverGroupId, response, timeout)
}

// nlbServerGroupUpdateServersOnce submits one UpdateServerGroupServersAttribute
// call for the given servers and returns the raw response and RPC error,
// unwrapped, so the caller can match the error code before deciding the
// failure handling, and wait on the JobId the call answered with.
func nlbServerGroupUpdateServersOnce(client *client.AliyunClient, serverGroupId string, servers []interface{}, timeout time.Duration) (map[string]interface{}, error) {
	action := "UpdateServerGroupServersAttribute"
	query := make(map[string]interface{})
	request := make(map[string]interface{})
	request["ServerGroupId"] = serverGroupId
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	request["Servers"] = nlbServerGroupServersRequestList(servers, false)

	policy := helper.DefaultWritePolicy().WithExtraCodes(nlbServerGroupRetryableCodes...)
	response, err := helper.RetryWithPolicy(context.Background(), timeout, policy, func() (map[string]interface{}, error) {
		return client.RpcPost("Nlb", "2022-04-30", action, query, request, false)
	})
	logs.AddDebug(action, response, request)
	return response, err
}

// nlbServerGroupUpdateServers applies a new weight and description to
// backend servers that already exist on a server group, batching the members
// into one UpdateServerGroupServersAttribute call — the in-place update
// mechanism the server attachment resource also uses. The servers stay
// attached to the group for the whole update, unlike a remove+add rebuild
// which detaches them until the add call lands. The request list reuses the
// add shape: the identity members locate the backend and Weight and
// Description carry the new values.
//
// The API pre-validates the whole batch: when any member of the batch is no
// longer on the group, the call fails with ResourceNotFound.BackendServer
// and none of the members are updated. A backend deleted out-of-band after
// the plan paired it lands exactly there, and the plain failure rejects the
// whole attribute change — the weight and description of the members that
// are still on the group are not applied either. Instead the batch falls
// back to one member per call; a member that is still absent is re-created
// by the add call carrying the configured weight and description, so the
// apply lands and the configured set converges.
func nlbServerGroupUpdateServers(d *schema.ResourceData, client *client.AliyunClient, serverGroupId string, servers []interface{}, timeout time.Duration) error {
	action := "UpdateServerGroupServersAttribute"
	response, err := nlbServerGroupUpdateServersOnce(client, serverGroupId, servers, timeout)
	if err != nil {
		if !errs.IsExpectedErrors(err, []string{"ResourceNotFound.BackendServer"}) {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, serverGroupId, action, errs.AlibabaCloudSdkGoERROR)
		}
		// The batch was rejected whole: at least one member is already absent
		// and none were updated. Retry one member per call so the members
		// that still exist are updated; a member that is still absent was
		// removed out-of-band after the plan paired it, so re-create it with
		// the configured attributes. A single-member batch already pinned the
		// absent member, so it is re-created directly without repeating the
		// doomed update.
		for _, server := range servers {
			if len(servers) > 1 {
				response, err = nlbServerGroupUpdateServersOnce(client, serverGroupId, []interface{}{server}, timeout)
				if err != nil {
					if !errs.IsExpectedErrors(err, []string{"ResourceNotFound.BackendServer"}) {
						return errs.WrapErrorf(err, errs.DefaultErrorMsg, serverGroupId, action, errs.AlibabaCloudSdkGoERROR)
					}
				} else {
					if err := nlbServerGroupWaitServersJobSucceeded(d, client, serverGroupId, response, timeout); err != nil {
						return err
					}
					continue
				}
			}
			response, err = nlbServerGroupAddServersOnce(client, serverGroupId, []interface{}{server}, timeout)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, serverGroupId, "AddServersToServerGroup", errs.AlibabaCloudSdkGoERROR)
			}
			if err := nlbServerGroupWaitServersJobSucceeded(d, client, serverGroupId, response, timeout); err != nil {
				return err
			}
		}
		return nil
	}
	return nlbServerGroupWaitServersJobSucceeded(d, client, serverGroupId, response, timeout)
}

// nlbServerGroupRemoveServersOnce submits one RemoveServersFromServerGroup
// call for the given servers and returns the raw response and RPC error,
// unwrapped, so the caller can match the error code before deciding the
// failure handling, and wait on the JobId the call answered with.
func nlbServerGroupRemoveServersOnce(client *client.AliyunClient, serverGroupId string, servers []interface{}, timeout time.Duration) (map[string]interface{}, error) {
	action := "RemoveServersFromServerGroup"
	query := make(map[string]interface{})
	request := make(map[string]interface{})
	request["ServerGroupId"] = serverGroupId
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	request["Servers"] = nlbServerGroupServersRequestList(servers, true)

	policy := helper.DefaultWritePolicy().WithExtraCodes(nlbServerGroupRetryableCodes...)
	response, err := helper.RetryWithPolicy(context.Background(), timeout, policy, func() (map[string]interface{}, error) {
		return client.RpcPost("Nlb", "2022-04-30", action, query, request, false)
	})
	logs.AddDebug(action, response, request)
	return response, err
}

// nlbServerGroupRemoveServers removes backend servers from a server group,
// batching the members into one RemoveServersFromServerGroup call. The API
// pre-validates the whole batch: when any member of the batch is already
// absent from the group, the call fails with ResourceNotFound.BackendServer
// and none of the members are removed, so that error on a multi-member batch
// cannot be treated as success — a stale-state apply would exit clean while
// the members the plan requires gone stay on the group. Instead the batch
// falls back to removing each member on its own; a single-member
// ResourceNotFound.BackendServer means that member is already gone and
// converges as success, while any other error fails the apply. A server
// group that no longer exists is an error instead: the group-level 404
// leaves the remaining backends unmanaged, and swallowing it would drop the
// reason while the following WaitForState spins until the timeout, so it
// fails fast instead — resourceServerGroupDelete is the one caller that
// catches the group-level 404 and converges, because a destroy whose group
// is already gone has nothing left to remove.
func nlbServerGroupRemoveServers(d *schema.ResourceData, client *client.AliyunClient, serverGroupId string, servers []interface{}, timeout time.Duration) error {
	action := "RemoveServersFromServerGroup"
	response, err := nlbServerGroupRemoveServersOnce(client, serverGroupId, servers, timeout)
	if err != nil {
		if !errs.IsExpectedErrors(err, []string{"ResourceNotFound.BackendServer"}) {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, serverGroupId, action, errs.AlibabaCloudSdkGoERROR)
		}
		// The batch was rejected whole: at least one member is already
		// absent and none were removed. Retry one member per call so the
		// members that still exist are removed; a single-member 404 only
		// means that member is already gone.
		for _, server := range servers {
			response, err = nlbServerGroupRemoveServersOnce(client, serverGroupId, []interface{}{server}, timeout)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ResourceNotFound.BackendServer"}) {
					continue
				}
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, serverGroupId, action, errs.AlibabaCloudSdkGoERROR)
			}
			if err := nlbServerGroupWaitServersJobSucceeded(d, client, serverGroupId, response, timeout); err != nil {
				return err
			}
		}
		return nil
	}
	return nlbServerGroupWaitServersJobSucceeded(d, client, serverGroupId, response, timeout)
}
