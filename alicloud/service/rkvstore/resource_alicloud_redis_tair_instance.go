package rkvstore

import (
	"context"
	"errors"
	"fmt"
	"log"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	util "github.com/alibabacloud-go/tea-utils/service"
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

// redisTairInstanceBackupPolicyReadyTimeout bounds how long a spec change waits for
// the re-initialized backup policy to answer DescribeBackupPolicy again. It is
// deliberately far below the update timeout: the first poll costs nothing once
// the policy is ready, and only instance shapes that never get a policy pay the
// full budget.
const redisTairInstanceBackupPolicyReadyTimeout = 2 * time.Minute

// The poll delays of the create, spec-change and backup state refreshers are
// package variables only so the unit tests can shorten the production pacing
// (see ShortenRedisTairInstancePollDelaysForTest in the test sources); the
// values below are the production defaults and never change at runtime.
var (
	redisTairInstanceCreateStatusPollDelay = 5 * time.Minute
	redisTairInstanceSpecOrderPollDelay    = 30 * time.Second
	redisTairInstanceBackupStatusPollDelay = 2 * time.Minute
)

func ResourceAliCloudRedisTairInstance() *schema.Resource {
	return &schema.Resource{
		Create:        ResourceAliCloudRedisTairInstanceCreate,
		Read:          ResourceAliCloudRedisTairInstanceRead,
		Update:        ResourceAliCloudRedisTairInstanceUpdate,
		Delete:        ResourceAliCloudRedisTairInstanceDelete,
		CustomizeDiff: redisTairInstanceCustomizeDiff,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(60 * time.Minute),
			Update: schema.DefaultTimeout(60 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},
		ValidateRawResourceConfigFuncs: []schema.ValidateRawResourceConfigFunc{
			validation.PreferWriteOnlyAttribute(cty.GetAttrPath("password"), cty.GetAttrPath("password_wo")),
		},
		Schema: map[string]*schema.Schema{
			"architecture_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"additional_bandwidth": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"node_id": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringMatch(regexp.MustCompile(`^\S+$`), "must be a data shard name without surrounding whitespace"),
						},
						"bandwidth": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validation.IntAtLeast(0),
						},
					},
				},
			},
			"auto_renew": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"auto_renew_period": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"auto_use_coupon": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"backup_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"backup_period": {
				Type:         schema.TypeSet,
				Optional:     true,
				Computed:     true,
				RequiredWith: []string{"backup_time"},
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"backup_time": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				RequiredWith: []string{"backup_period"},
			},
			"bandwidth_burst": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"cluster_backup_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"config": {
				Type:         schema.TypeMap,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validateRedisConfig,
				Elem:         &schema.Schema{Type: schema.TypeString},
			},
			"connection_domain": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"connection_string_prefix": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"coupon_no": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"effective_time": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Immediately", "MaintainTime"}, false),
			},
			"encryption_key": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"encryption_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"engine_version": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"force_upgrade": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Used to forcibly delete a 'Subscription' instance. When set to true, the instance is converted to 'PayAsYouGo' before deletion, which settles the remaining subscription period. Set this explicitly when you need to destroy a Subscription instance.",
			},
			"global_instance_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"instance_class": {
				Type:     schema.TypeString,
				Required: true,
			},
			"instance_endpoint_type": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Id() != "" && old == ""
				},
				ValidateFunc: validators.StringInSlice([]string{"AzIndependentEndpoint", "UnifiedEndpoint"}, false),
			},
			"instance_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"tair_rdb", "tair_scm", "tair_essd"}, false),
			},
			"intranet_bandwidth": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"maintain_end_time": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"maintain_start_time": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"max_connections": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"modify_mode": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"network_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"node_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"MASTER_SLAVE", "STAND_ALONE", "double", "single"}, false),
			},
			"param_no_loose_sentinel_enabled": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"param_no_loose_sentinel_password_free_access": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"param_no_loose_sentinel_password_free_commands": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"param_repl_mode": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"param_semisync_repl_timeout": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"param_sentinel_compat_enable": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"password_wo": {
				Type:          schema.TypeString,
				Optional:      true,
				WriteOnly:     true,
				RequiredWith:  []string{"password_wo_version"},
				ConflictsWith: []string{"password"},
			},
			"password_wo_version": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntAtLeast(1),
				RequiredWith: []string{"password_wo"},
			},
			"order_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"UPGRADE", "DOWNGRADE", "AUTO"}, false),
			},
			"payment_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"PayAsYouGo", "Subscription"}, false),
			},
			"period": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 24, 36, 60}),
			},
			"port": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.IntBetween(1024, 65535),
			},
			"read_only_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntBetween(0, 5),
			},
			"recover_config_mode": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"replica_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(1, 4),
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
			"role_arn": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"secondary_zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"security_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if old != "" && new != "" && old != new {
						oldParts := strings.Split(old, ",")
						sort.Strings(oldParts)
						newParts := strings.Split(new, ",")
						sort.Strings(newParts)
						return reflect.DeepEqual(newParts, oldParts)
					}
					return false
				},
			},
			"security_ip_group_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"security_ips": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if old != "" && new != "" && old != new {
						oldParts := strings.Split(old, ",")
						sort.Strings(oldParts)
						newParts := strings.Split(new, ",")
						sort.Strings(newParts)
						return reflect.DeepEqual(newParts, oldParts)
					}
					return false
				},
			},
			"shard_count": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"slave_read_only_count": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"slave_replica_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntAtLeast(0),
			},
			"src_db_instance_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"ssl_enabled": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Disable", "Enable", "Update"}, false),
			},
			"ca_cert_download_url": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ca_cert_common_name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ssl_expired_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"storage_performance_level": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"PL1", "PL2", "PL3"}, false),
			},
			"storage_size_gb": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"tde_status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"enabled", "disabled"}, false),
			},
			"tags": tags.TagsSchema(),
			"tair_instance_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tair_instance_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"vpc_auth_mode": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"zone_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func ResourceAliCloudRedisTairInstanceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateTairInstance"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	request["InstanceClass"] = d.Get("instance_class")
	request["VpcId"] = d.Get("vpc_id")
	request["VSwitchId"] = d.Get("vswitch_id")
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	request["InstanceType"] = d.Get("instance_type")
	if v, ok := d.GetOk("secondary_zone_id"); ok {
		request["SecondaryZoneId"] = v
	}
	if v, ok := d.GetOkExists("port"); ok && v.(int) > 0 {
		request["Port"] = v
	}
	if v, ok := d.GetOk("tair_instance_name"); ok {
		request["InstanceName"] = v
	}
	if v, ok := d.GetOk("payment_type"); ok {
		request["ChargeType"] = convertRedisTairInstanceChargeTypeRequest(v.(string))
	}
	request["ZoneId"] = d.Get("zone_id")
	if v, ok := d.GetOk("password"); ok {
		request["Password"] = v
	}
	if woValue, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("password_wo"), cty.String); err != nil {
		return errs.WrapError(err)
	} else if !woValue.IsNull() {
		request["Password"] = woValue.AsString()
	}
	if v, ok := d.GetOkExists("period"); ok {
		request["Period"] = v
	}
	if v, ok := d.GetOk("auto_renew"); ok {
		request["AutoRenew"] = v
	}
	if v, ok := d.GetOk("auto_renew_period"); ok {
		request["AutoRenewPeriod"] = v
	}
	configuredKeys := configuredTopLevelKeysFromRawConfig(d)
	if _, ok := configuredKeys["auto_use_coupon"]; ok {
		request["AutoUseCoupon"] = convert.ConvertBoolToString(d.Get("auto_use_coupon").(bool))
	}
	if v, ok := d.GetOk("coupon_no"); ok {
		request["CouponNo"] = v
	}
	if v, ok := d.GetOk("instance_endpoint_type"); ok {
		request["InstanceEndpointType"] = v
	}
	if v, ok := d.GetOk("maintain_start_time"); ok {
		request["MaintainStartTime"] = v
	}
	if v, ok := d.GetOk("maintain_end_time"); ok {
		request["MaintainEndTime"] = v
	}
	request["AutoPay"] = "true"
	if v, ok := d.GetOkExists("shard_count"); ok {
		request["ShardCount"] = v
	}
	if v, ok := d.GetOk("engine_version"); ok {
		request["EngineVersion"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	if v, ok := d.GetOkExists("storage_size_gb"); ok && v.(int) > 0 {
		request["Storage"] = v
	}
	if v, ok := d.GetOk("storage_performance_level"); ok {
		request["StorageType"] = convertRedisTairInstanceStorageTypeRequest(v.(string))
	}
	if v, ok := d.GetOk("cluster_backup_id"); ok {
		request["ClusterBackupId"] = v
	}
	if v, ok := d.GetOkExists("slave_read_only_count"); ok {
		request["SlaveReadOnlyCount"] = v
	}
	if v, ok := d.GetOkExists("read_only_count"); ok {
		request["ReadOnlyCount"] = v
	}
	replicaCountsCreateRequest(request, d, configuredKeys)
	if v, ok := d.GetOk("node_type"); ok {
		request["ShardType"] = convertRedisTairInstanceShardTypeRequest(v.(string))
	}
	if v, ok := d.GetOk("global_instance_id"); ok {
		request["GlobalInstanceId"] = v
	}
	if v, ok := d.GetOk("src_db_instance_id"); ok {
		request["SrcDBInstanceId"] = v
	}
	if v, ok := d.GetOk("backup_id"); ok {
		request["BackupId"] = v
	}
	if v, ok := d.GetOk("recover_config_mode"); ok {
		request["RecoverConfigMode"] = v
	}
	if v, ok := d.GetOk("connection_string_prefix"); ok {
		request["ConnectionStringPrefix"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"SocketTimeout.Exception", "InternalError"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_redis_tair_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["InstanceId"]))

	redisServiceV2 := RedisServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutCreate), redisTairInstanceCreateStatusPollDelay, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return ResourceAliCloudRedisTairInstanceUpdate(d, meta)
}

func ResourceAliCloudRedisTairInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	redisServiceV2 := RedisServiceV2{client}

	objectRaw, err := redisServiceV2.DescribeRedisTairInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_redis_tair_instance DescribeRedisTairInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	// IsSupportTDE reflects whether the instance actually supports Transparent Data Encryption.
	// It must be captured from the DescribeInstanceAttribute response before objectRaw gets
	// reassigned by the subsequent describe calls below.
	isSupportTDE := false
	if v, ok := objectRaw["IsSupportTDE"].(bool); ok {
		isSupportTDE = v
	}

	if objectRaw["ArchitectureType"] != nil {
		d.Set("architecture_type", objectRaw["ArchitectureType"])
	}
	if objectRaw["ConnectionDomain"] != nil {
		d.Set("connection_domain", objectRaw["ConnectionDomain"])
	}
	if objectRaw["CreateTime"] != nil {
		d.Set("create_time", objectRaw["CreateTime"])
	}
	if objectRaw["EngineVersion"] != nil {
		d.Set("engine_version", objectRaw["EngineVersion"])
	}
	if objectRaw["RealInstanceClass"] != nil {
		d.Set("instance_class", objectRaw["RealInstanceClass"])
	}
	if objectRaw["InstanceType"] != nil {
		d.Set("instance_type", objectRaw["InstanceType"])
	}
	if objectRaw["MaintainEndTime"] != nil {
		d.Set("maintain_end_time", objectRaw["MaintainEndTime"])
	}
	if objectRaw["MaintainStartTime"] != nil {
		d.Set("maintain_start_time", objectRaw["MaintainStartTime"])
	}
	if objectRaw["Connections"] != nil {
		d.Set("max_connections", objectRaw["Connections"])
	}
	if objectRaw["NetworkType"] != nil {
		d.Set("network_type", objectRaw["NetworkType"])
	}
	if objectRaw["NodeType"] != nil {
		d.Set("node_type", convertRedisTairInstanceInstancesDBInstanceAttributeNodeTypeResponse(objectRaw["NodeType"]))
	}
	if objectRaw["ChargeType"] != nil {
		d.Set("payment_type", convertRedisTairInstanceInstancesDBInstanceAttributeChargeTypeResponse(objectRaw["ChargeType"]))
	}
	if objectRaw["Port"] != nil {
		d.Set("port", objectRaw["Port"])
	}
	if objectRaw["RegionId"] != nil {
		d.Set("region_id", objectRaw["RegionId"])
	}
	if objectRaw["ResourceGroupId"] != nil {
		d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	}
	if objectRaw["SecondaryZoneId"] != nil {
		d.Set("secondary_zone_id", objectRaw["SecondaryZoneId"])
	}
	if objectRaw["ShardCount"] != nil && objectRaw["ShardCount"] != 0 {
		d.Set("shard_count", objectRaw["ShardCount"])
	}
	if objectRaw["ReplicaCount"] != nil {
		d.Set("replica_count", objectRaw["ReplicaCount"])
	}
	if objectRaw["SlaveReplicaCount"] != nil {
		d.Set("slave_replica_count", objectRaw["SlaveReplicaCount"])
	}
	if objectRaw["InstanceStatus"] != nil {
		d.Set("status", objectRaw["InstanceStatus"])
	}
	if objectRaw["StorageType"] != nil {
		d.Set("storage_performance_level", convertRedisTairInstanceInstancesDBInstanceAttributeStorageTypeResponse(objectRaw["StorageType"]))
	}
	if objectRaw["Storage"] != nil {
		storage_size_gbVal, err := convert.FormatInt(objectRaw["Storage"])
		if err != nil {
			return err
		}
		d.Set("storage_size_gb", storage_size_gbVal)
	}
	if objectRaw["InstanceName"] != nil {
		d.Set("tair_instance_name", objectRaw["InstanceName"])
	}
	if objectRaw["VSwitchId"] != nil {
		d.Set("vswitch_id", objectRaw["VSwitchId"])
	}
	if objectRaw["VpcAuthMode"] != nil {
		d.Set("vpc_auth_mode", objectRaw["VpcAuthMode"])
	}
	if objectRaw["VpcId"] != nil {
		d.Set("vpc_id", objectRaw["VpcId"])
	}
	if objectRaw["ZoneId"] != nil {
		d.Set("zone_id", objectRaw["ZoneId"])
	}
	if objectRaw["InstanceId"] != nil {
		d.Set("tair_instance_id", objectRaw["InstanceId"])
	}

	tagsMaps, _ := jsonpath.Get("$.Tags.Tag", objectRaw)
	d.Set("tags", tags.TagsToMap(tagsMaps))

	// additional_bandwidth is not part of DescribeInstanceAttribute, but DescribeRoleZoneInfo
	// reports each data node's current and default bandwidth, so the purchased additional
	// bandwidth is observable instead of being write-only.
	dataNodes, err := redisServiceV2.DescribeTairInstanceDataNodes(d.Id())
	if err != nil {
		// The instance can be removed between the attribute read and this call, and an
		// incomplete page listing must not overwrite the state with a partial value.
		if !errs.NotFoundError(err) && !errors.Is(err, errIncompleteAdditionalBandwidthNodes) {
			return errs.WrapError(err)
		}
		log.Printf("[WARN] Keeping the previous additional_bandwidth of %s: %s", d.Id(), err)
	} else if !refreshAdditionalBandwidthState(d, dataNodes) {
		log.Printf("[WARN] Keeping the previous additional_bandwidth of %s: the DescribeRoleZoneInfo listing has no row for a configured data shard", d.Id())
	}

	objectRaw, err = redisServiceV2.DescribeBackupPolicy(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}
	if err != nil {
		// NotFound on the read path is expected for instance shapes without a backup
		// policy, and for the readiness window right after a spec change (see
		// WaitForBackupPolicyReady). It leaves the previous state untouched; log it
		// so the timing stays observable instead of silently diverging from the
		// remote state.
		log.Printf("[WARN] Keeping the previous backup policy of %s: %s", d.Id(), err)
	}
	if v, ok := objectRaw["PreferredBackupPeriod"]; ok && fmt.Sprint(v) != "" {
		d.Set("backup_period", strings.Split(fmt.Sprint(v), ","))
	} else if err == nil {
		// An HTTP success whose body carries no PreferredBackupPeriod is the
		// same re-initialization gap as the NotFound above (ACC 46283: the
		// trailing Read landed in that gap and silently kept the empty
		// apply-side state while the import Read saw the re-initialized
		// policy). Log it so the divergence stays observable.
		log.Printf("[INFO] The backup policy of %s is not populated in the DescribeBackupPolicy response; keeping the previous backup policy", d.Id())
	}
	if v, ok := objectRaw["PreferredBackupTime"]; ok && fmt.Sprint(v) != "" {
		d.Set("backup_time", fmt.Sprint(v))
	}

	objectRaw, err = redisServiceV2.DescribeTairInstanceDescribeInstanceConfig(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	if objectRaw["ParamNoLooseSentinelEnabled"] != nil {
		d.Set("param_no_loose_sentinel_enabled", objectRaw["ParamNoLooseSentinelEnabled"])
	}
	if objectRaw["ParamNoLooseSentinelPasswordFreeAccess"] != nil {
		d.Set("param_no_loose_sentinel_password_free_access", objectRaw["ParamNoLooseSentinelPasswordFreeAccess"])
	}
	if objectRaw["ParamNoLooseSentinelPasswordFreeCommands"] != nil {
		d.Set("param_no_loose_sentinel_password_free_commands", objectRaw["ParamNoLooseSentinelPasswordFreeCommands"])
	}
	if objectRaw["ParamReplMode"] != nil {
		d.Set("param_repl_mode", objectRaw["ParamReplMode"])
	}
	if objectRaw["ParamReplTimeout"] != nil {
		d.Set("param_semisync_repl_timeout", objectRaw["ParamReplTimeout"])
	}
	if objectRaw["ParamSentinelCompatEnable"] != nil {
		d.Set("param_sentinel_compat_enable", objectRaw["ParamSentinelCompatEnable"])
	}

	// OpenAPI returns every instance config, not only the ones the user configured. When config
	// is not managed in the configuration the full template is kept, so an import read and later
	// refreshes return the same map; filtering on the previous state instead would freeze the
	// template seen at the first read and make parameters changed later appear as import-only
	// additions.
	configuredConfigKeys := configuredConfigKeysFromRawConfig(d)
	if objectRaw["Config"] != nil && fmt.Sprint(objectRaw["Config"]) != "" {
		configMap := make(map[string]string)
		config, err := convert.ConvertJsonStringToMap(fmt.Sprint(objectRaw["Config"]))
		if err != nil {
			return errs.WrapError(err)
		}
		for k, v := range config {
			if len(configuredConfigKeys) > 0 {
				if _, ok := configuredConfigKeys[k]; !ok {
					continue
				}
			}
			configMap[k] = fmt.Sprint(v)
		}
		d.Set("config", configMap)
	}

	var securityIpGroupName string
	if v, ok := d.GetOk("security_ip_group_name"); ok {
		securityIpGroupName = v.(string)
	}
	objectRaw, err = redisServiceV2.DescribeDescribeSecurityIps(d.Id(), securityIpGroupName)
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	if objectRaw["SecurityIpGroupName"] != nil {
		d.Set("security_ip_group_name", objectRaw["SecurityIpGroupName"])
	}
	if objectRaw["SecurityIpList"] != nil {
		d.Set("security_ips", objectRaw["SecurityIpList"])
	}

	objectRaw, err = redisServiceV2.DescribeTairInstanceDescribeSecurityGroupConfiguration(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	if objectRaw["RegionId"] != nil {
		d.Set("region_id", objectRaw["RegionId"])
	}
	if objectRaw["SecurityGroupId"] != nil {
		d.Set("security_group_id", objectRaw["SecurityGroupId"])
	}

	// Only query the TDE status when the instance actually supports it. Gating on the
	// runtime IsSupportTDE flag (instead of a static instance_type/engine_version match)
	// avoids the InstanceType.NotSupport 400 error that DescribeInstanceTDEStatus raises
	// for instances that do not support TDE, which otherwise bubbles up as a fatal read error.
	if isSupportTDE {
		objectRaw, err = redisServiceV2.DescribeTairInstanceDescribeInstanceTDEStatus(d.Id())
		if err != nil && !errs.NotFoundError(err) {
			return errs.WrapError(err)
		}

		d.Set("tde_status", objectRaw["TDEStatus"])

	}

	objectRaw, err = redisServiceV2.DescribeTairInstanceDescribeInstanceSSL(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	if objectRaw["SSLEnabled"] != nil {
		d.Set("ssl_enabled", objectRaw["SSLEnabled"])
	}
	d.Set("ca_cert_download_url", objectRaw["CertDownloadURL"])
	d.Set("ca_cert_common_name", objectRaw["CertCommonName"])
	d.Set("ssl_expired_time", objectRaw["SSLExpiredTime"])
	if objectRaw["InstanceId"] != nil {
		d.Set("tair_instance_id", objectRaw["InstanceId"])
	}

	objectRaw, err = redisServiceV2.DescribeTairInstanceDescribeIntranetAttribute(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	if objectRaw["IntranetBandwidth"] != nil {
		d.Set("intranet_bandwidth", objectRaw["IntranetBandwidth"])
	}

	return nil
}

func ResourceAliCloudRedisTairInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	if !d.IsNewResource() && d.HasChange("payment_type") {
		if v, ok := d.GetOk("order_type"); ok && v.(string) != "AUTO" {
			return fmt.Errorf("order_type must be AUTO or omitted when payment_type changes in the same apply")
		}
	}
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	action := "ModifyInstanceAttribute"
	var err error
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("tair_instance_name") {
		update = true
		request["InstanceName"] = d.Get("tair_instance_name")
	}

	if !d.IsNewResource() && d.HasChange("password") {
		update = true
		request["NewPassword"] = d.Get("password")
	}
	if !d.IsNewResource() && d.HasChange("password_wo_version") {
		update = true

		if woValue, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("password_wo"), cty.String); err != nil {
			return errs.WrapError(err)
		} else if !woValue.IsNull() {
			request["NewPassword"] = woValue.AsString()
		}
	}
	if update {
		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
		redisServiceV2 := RedisServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "ModifyInstanceSpec"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() && d.HasChange("instance_class") {
		update = true
	}
	request["InstanceClass"] = d.Get("instance_class")
	if v, ok := d.GetOkExists("force_upgrade"); ok {
		request["ForceUpgrade"] = v
	}
	if v, ok := d.GetOk("effective_time"); ok {
		request["EffectiveTime"] = v
	}
	request["AutoPay"] = "true"
	if v, ok := d.GetOk("coupon_no"); ok {
		request["CouponNo"] = v
	}
	// Specification changes run before billing conversion, so use the previous charge type.
	previousPaymentType, _ := d.GetChange("payment_type")
	if !d.IsNewResource() && previousPaymentType.(string) == "Subscription" {
		if d.HasChange("payment_type") {
			request["OrderType"] = "AUTO"
		} else if v, ok := d.GetOk("order_type"); ok {
			request["OrderType"] = v
		}
	}
	if v, ok := d.GetOkExists("slave_read_only_count"); ok {
		request["SlaveReadOnlyCount"] = v
	}
	if v, ok := d.GetOkExists("read_only_count"); ok {
		request["ReadOnlyCount"] = v
	}
	if !d.IsNewResource() && d.HasChange("node_type") {
		update = true
		request["NodeType"] = d.Get("node_type")
	}
	if !d.IsNewResource() && d.HasChange("storage_performance_level") {
		update = true
		request["StorageType"] = convertRedisTairInstanceStorageTypeRequest(d.Get("storage_performance_level"))
	}
	if !d.IsNewResource() && d.HasChange("storage_size_gb") {
		update = true
		request["Storage"] = d.Get("storage_size_gb")
	}
	if !d.IsNewResource() && replicaCountsRequest(request, d, d.HasChange("replica_count"), d.HasChange("slave_replica_count")) {
		update = true
	}

	if update {
		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"MissingRedisUsedmemoryUnsupportPerfItem", "Task.Conflict"}) || helper.NeedRetry(err) {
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
		redisServiceV2 := RedisServiceV2{client}
		if err := waitTairInstanceSpecApplied(d, redisServiceV2, request); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		// A spec change re-initializes the instance's backup policy: until it lands,
		// DescribeBackupPolicy answers NotFound and the trailing read would silently
		// leave backup_period/backup_time out of the state, which the import
		// verification of the acceptance tests then flags as an apply/import
		// mismatch. Converge on the policy within a small bounded budget; shapes
		// that never get a policy keep answering NotFound and surface no error.
		if _, err := redisServiceV2.WaitForBackupPolicyReady(d.Id(), redisTairInstanceBackupPolicyReadyTimeout); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DescribeBackupPolicy", errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	action = "ModifyResourceGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if _, ok := d.GetOk("resource_group_id"); ok && !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
	}
	request["ResourceGroupId"] = d.Get("resource_group_id")
	if update {
		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
	update = false
	action = "ModifyInstanceMajorVersion"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("effective_time"); ok {
		request["EffectiveTime"] = v
	}
	if !d.IsNewResource() && d.HasChange("engine_version") {
		update = true
	}
	request["MajorVersion"] = d.Get("engine_version")
	if update {
		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
		redisServiceV2 := RedisServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 6*time.Minute, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "ModifySecurityGroupConfiguration"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DBInstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChange("security_group_id") {
		update = true
	}
	request["SecurityGroupId"] = d.Get("security_group_id")
	if update {
		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
	update = false
	action = "TransformInstanceChargeType"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("payment_type") {
		update = true
	}
	request["ChargeType"] = convertRedisTairInstanceChargeTypeRequest(d.Get("payment_type").(string))
	request["AutoPay"] = "true"
	if v, ok := d.GetOkExists("period"); ok {
		request["Period"] = v
	}
	if v, ok := d.GetOk("auto_renew"); ok {
		request["AutoRenew"] = v
	}
	if v, ok := d.GetOk("auto_renew_period"); ok {
		request["AutoRenewPeriod"] = v
	}
	if v, ok := d.GetOk("coupon_no"); ok {
		request["CouponNo"] = v
	}
	if update {
		deadline := time.Now().Add(d.Timeout(schema.TimeoutUpdate))
		transientCodes := []string{"Order.LatestOrderIsHanding", "CanNotAcquireLock", "Task.Conflict", "IncorrectDBInstanceState"}
		policy := helper.NonIdempotentWritePolicy().WithExtraCodes(transientCodes...)
		redisServiceV2 := RedisServiceV2{client}
		errOrderApplied := errors.New("billing conversion target already applied")
		errOrderUnknown := errors.New("billing conversion outcome is unknown")
		var unknownErr error
		response, err = helper.RetryWithPolicy(context.Background(), time.Until(deadline), policy, func() (map[string]interface{}, error) {
			res, callErr := client.RpcPost("R-kvstore", "2015-01-01", action, query, request, false)
			if callErr != nil && errs.IsExpectedErrors(callErr, []string{"ApiInvokeTimeout"}) {
				// Never replay an ambiguous paid write unless Read proves its target already applied.
				object, readErr := redisServiceV2.DescribeRedisTairInstance(d.Id())
				if readErr == nil && fmt.Sprint(object["ChargeType"]) == fmt.Sprint(request["ChargeType"]) {
					return res, errOrderApplied
				}
				unknownErr = callErr
				if readErr != nil {
					unknownErr = fmt.Errorf("%w; target readback failed: %v", callErr, readErr)
				}
				return res, errOrderUnknown
			}
			return res, callErr
		})
		if errors.Is(err, errOrderApplied) {
			err = nil
		} else if errors.Is(err, errOrderUnknown) {
			err = unknownErr
		}
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		if err := waitTairInstanceChargeType(d, redisServiceV2, request, time.Until(deadline)); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "ModifyInstanceSSL"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChange("ssl_enabled") {
		update = true
	}
	request["SSLEnabled"] = d.Get("ssl_enabled")
	redisServiceV2 := RedisServiceV2{client}
	objectRaw, _ := redisServiceV2.DescribeTairInstanceDescribeInstanceSSL(d.Id())
	if objectRaw["SSLEnabled"] != nil && objectRaw["SSLEnabled"] == d.Get("ssl_enabled") {
		update = false
	}
	if update {
		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
		redisServiceV2 := RedisServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "ModifyInstanceBandwidth"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChange("intranet_bandwidth") {
		update = true
	}
	request["TargetIntranetBandwidth"] = d.Get("intranet_bandwidth")
	if update {
		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
		redisServiceV2 := RedisServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "ModifyInstanceVpcAuthMode"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChange("vpc_auth_mode") {
		update = true
	}
	request["VpcAuthMode"] = d.Get("vpc_auth_mode")
	if update {
		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
		redisServiceV2 := RedisServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "ModifySecurityIps"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChange("security_ip_group_name") {
		update = true
	}
	if v, ok := d.GetOk("security_ip_group_name"); ok {
		request["SecurityIpGroupName"] = v
	}

	if v, ok := d.GetOk("modify_mode"); ok {
		request["ModifyMode"] = v
	}
	if d.HasChange("security_ips") {
		update = true
	}
	request["SecurityIps"] = d.Get("security_ips")
	if update {
		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
		redisServiceV2 := RedisServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "ModifyInstanceConfig"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChange("param_repl_mode") {
		update = true
		request["ParamReplMode"] = d.Get("param_repl_mode")
	}

	if d.HasChange("param_semisync_repl_timeout") {
		update = true
		request["ParamSemisyncReplTimeout"] = d.Get("param_semisync_repl_timeout")
	}

	if d.HasChange("param_no_loose_sentinel_enabled") {
		update = true
		request["ParamNoLooseSentinelEnabled"] = d.Get("param_no_loose_sentinel_enabled")
	}

	if d.HasChange("param_sentinel_compat_enable") {
		update = true
		request["ParamSentinelCompatEnable"] = d.Get("param_sentinel_compat_enable")
	}

	if d.HasChange("param_no_loose_sentinel_password_free_access") {
		update = true
		request["ParamNoLooseSentinelPasswordFreeAccess"] = d.Get("param_no_loose_sentinel_password_free_access")
	}

	if d.HasChange("param_no_loose_sentinel_password_free_commands") {
		update = true
		request["ParamNoLooseSentinelPasswordFreeCommands"] = d.Get("param_no_loose_sentinel_password_free_commands")
	}

	if d.HasChange("config") {
		update = true
		respJson, err := convert.ConvertMaptoJsonString(d.Get("config").(map[string]interface{}))
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_redis_tair_instance", action, errs.AlibabaCloudSdkGoERROR)
		}
		request["Config"] = respJson
	}

	if update {
		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
		redisServiceV2 := RedisServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "ModifyInstanceTDE"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("encryption_name"); ok {
		request["EncryptionName"] = v
	}
	if v, ok := d.GetOk("role_arn"); ok {
		request["RoleArn"] = v
	}
	if v, ok := d.GetOk("encryption_key"); ok {
		request["EncryptionKey"] = v
	}
	if d.HasChange("tde_status") {
		update = true
	}
	request["TDEStatus"] = d.Get("tde_status")
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
		redisServiceV2 := RedisServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 2*time.Minute, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if !d.IsNewResource() && d.HasChange("shard_count") {
		oldEntry, newEntry := d.GetChange("shard_count")
		oldEntryValue := oldEntry.(int)
		newEntryValue := newEntry.(int)
		removed := oldEntryValue - newEntryValue
		added := newEntryValue - oldEntryValue

		if removed > 0 {
			action := "DeleteShardingNode"
			request = make(map[string]interface{})
			query = make(map[string]interface{})
			request["InstanceId"] = d.Id()
			request["RegionId"] = client.RegionId
			request["ShardCount"] = removed

			runtime := util.RuntimeOptions{}
			runtime.SetAutoretry(true)
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
			redisServiceV2 := RedisServiceV2{client}
			stateConf := helper.BuildStateConf([]string{}, []string{"true"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "$.IsOrderCompleted", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}

		}

		if added > 0 {
			action := "AddShardingNode"
			request = make(map[string]interface{})
			query = make(map[string]interface{})
			request["InstanceId"] = d.Id()
			request["RegionId"] = client.RegionId
			request["ClientToken"] = helper.BuildClientToken(action)
			request["ShardCount"] = added

			runtime := util.RuntimeOptions{}
			runtime.SetAutoretry(true)
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
			redisServiceV2 := RedisServiceV2{client}
			stateConf := helper.BuildStateConf([]string{}, []string{"true"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "$.IsOrderCompleted", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}

		}
	}
	update = false
	action = "ModifyInstanceMaintainTime"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("maintain_end_time") {
		update = true
	}
	if v, ok := d.GetOk("maintain_end_time"); ok {
		request["MaintainEndTime"] = v
	}
	if !d.IsNewResource() && d.HasChange("maintain_start_time") {
		update = true
	}
	if v, ok := d.GetOk("maintain_start_time"); ok {
		request["MaintainStartTime"] = v
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)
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
	if d.HasChange("backup_period") || d.HasChange("backup_time") {
		backupTime := d.Get("backup_time").(string)
		backupPeriod := convert.ConvertListToCommaSeparate(d.Get("backup_period").(*schema.Set).List())
		if backupTime == "" && backupPeriod == "" && (d.IsNewResource() || !redisTairInstanceBackupPairManaged(d.GetRawConfig())) {
			// The pair is computed, not configured: there is no policy to send, and
			// the call must not fail the surrounding create or spec change. This
			// happens when the create-tail Update runs against a freshly created
			// instance whose policy has not been read yet (IsNewResource), and when
			// the CustomizeDiff re-marks backup_period as computed for a spec change
			// (HasChange is then driven by the plan, not by the configuration).
			// An explicitly configured empty half does not land here because only
			// one half would be empty, which is rejected below; an explicitly
			// configured empty pair is managed, so update still fails below.
		} else if backupTime == "" || backupPeriod == "" {
			// ModifyBackupPolicy is a full-policy call: the API rejects a request that
			// misses either PreferredBackupTime or PreferredBackupPeriod. The previous
			// GetOk-based guard silently dropped a half explicitly configured as ""/[]
			// (GetOk reports zero values as not-ok), skipped the call and still reported
			// apply success (F-12). Fail loudly instead: RequiredWith keeps the keys
			// paired when both are present in the configuration, so reaching this
			// branch with an empty half can only mean an explicit empty value.
			return fmt.Errorf("backup_time and backup_period must be set together: got backup_time %q and backup_period %q. Configure both halves of the backup policy, or remove both from the configuration", backupTime, backupPeriod)
		} else {
			action = "ModifyBackupPolicy"
			request = make(map[string]interface{})
			query = make(map[string]interface{})
			request["InstanceId"] = d.Id()
			request["RegionId"] = client.RegionId
			request["PreferredBackupTime"] = backupTime
			request["PreferredBackupPeriod"] = backupPeriod
			// CanNotAcquireLock and Task.Conflict are the transient codes the R-kvstore
			// write path answers while a sibling per-account operation still holds the
			// lock; retry them within the update timeout like the other write branches
			// in this package.
			policy := helper.DefaultWritePolicy().WithExtraCodes("IncorrectDBInstanceState", "CanNotAcquireLock", "Task.Conflict")
			response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), policy, func() (map[string]interface{}, error) {
				return client.RpcPost("R-kvstore", "2015-01-01", action, query, request, false)
			})
			logs.AddDebug(action, response, request)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			redisServiceV2 := RedisServiceV2{client}
			stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), redisTairInstanceBackupStatusPollDelay, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}
	if d.HasChanges("bandwidth_burst", "additional_bandwidth") {
		request = make(map[string]interface{})
		query = make(map[string]interface{})
		request["InstanceId"] = d.Id()
		request["ChargeType"] = "PostPaid"
		// GetOkExists is intentional in this update path: a removed bandwidth_burst reads as
		// (false, true), so removal sends BandWidthBurst=false and disables burst. That is the
		// documented removal semantics and is covered by the acceptance test's removal step;
		// the GetRawConfig() alternative would change it to "leave burst as-is".
		if v, ok := d.GetOkExists("bandwidth_burst"); ok {
			request["BandWidthBurst"] = v
		}

		// additional_bandwidth is Optional+Computed, so d.Get would also return the value read
		// back from DescribeRoleZoneInfo. Only the raw configuration says what the user actually
		// configured; otherwise a value removed from the configuration would be re-applied.
		if targets, err := additionalBandwidthEntriesFromRawConfig(d); err != nil {
			return errs.WrapError(err)
		} else if len(targets) > 0 {
			tairService := RedisServiceV2{client}
			instance, err := tairService.DescribeRedisTairInstance(d.Id())
			if err != nil {
				return errs.WrapError(err)
			}
			architectureType := fmt.Sprint(instance["ArchitectureType"])
			shardCount, _ := strconv.Atoi(fmt.Sprint(instance["ShardCount"]))
			var shardNames []string
			if additionalBandwidthNeedsShardNames(targets) {
				dataNodes, err := tairService.DescribeTairInstanceDataNodes(d.Id())
				if err != nil {
					return errs.WrapError(err)
				}
				shardNames = additionalBandwidthShardNames(additionalBandwidthNodeExtras(dataNodes))
			}
			nodeIds, bandwidths, err := buildAdditionalBandwidthRequest(architectureType, shardCount, shardNames, targets)
			if err != nil {
				return errs.WrapError(err)
			}
			if nodeIds != "" {
				request["NodeId"] = nodeIds
			}
			request["Bandwidth"] = bandwidths
		}

		if len(request) > 2 {
			action = "EnableAdditionalBandwidth"
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				// autoRetry=false matches the kvstore copy of this mechanism and the adjacent
				// ModifyInstanceBandwidth flow; the outer retry.Retry still absorbs lock/task conflicts.
				response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, false)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"CanNotAcquireLock", "Task.Conflict"}) || helper.NeedRetry(err) {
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
			redisServiceV2 := RedisServiceV2{client}
			instanceStatusConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
			if _, err := instanceStatusConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
			stateConf := helper.BuildStateConf([]string{}, []string{"true"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "$.IsOrderCompleted", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}
	if d.HasChange("tags") {
		redisServiceV2 := RedisServiceV2{client}
		if err := redisServiceV2.SetResourceTags(d, "INSTANCE"); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Partial(false)
	return ResourceAliCloudRedisTairInstanceRead(d, meta)
}

func ResourceAliCloudRedisTairInstanceDelete(d *schema.ResourceData, meta interface{}) error {

	if v, ok := d.GetOk("payment_type"); ok {
		if v == "Subscription" {
			if !d.Get("force_delete").(bool) {
				return errs.WrapError(errs.Error("'Subscription' instance cannot be destroyed: please convert it to 'PayAsYouGo' (set payment_type = \"PayAsYouGo\" and re-apply), set 'force_delete' to true to convert it to 'PayAsYouGo' before deletion, or unsubscribe it in the console. To remove it from the state only, run 'terraform state rm'."))
			}
			if err := transformRedisTairInstanceChargeTypeForDelete(d, meta); err != nil {
				return errs.WrapError(err)
			}
		}
	}
	client := meta.(*client.AliyunClient)
	action := "DeleteInstance"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["InstanceId"] = d.Id()

	runtime := util.RuntimeOptions{}
	runtime.SetAutoretry(true)
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)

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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	redisServiceV2 := RedisServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{""}, d.Timeout(schema.TimeoutDelete), 5*time.Minute, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}

// transformRedisTairInstanceChargeTypeForDelete converts a Subscription tair instance to PayAsYouGo before force deletion.
// It mirrors the TransformInstanceChargeType orchestration used by Update, but forces ChargeType to PostPaid
// so the subsequent DeleteInstance can proceed. The remaining subscription period is settled by the cloud.
func transformRedisTairInstanceChargeTypeForDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	redisServiceV2 := RedisServiceV2{client}
	action := "TransformInstanceChargeType"
	request := map[string]interface{}{
		"InstanceId": d.Id(),
		"RegionId":   client.RegionId,
		"ChargeType": string(PostPaid),
		"AutoPay":    "true",
	}
	query := make(map[string]interface{})
	_, err := helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutDelete), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		response, err := client.RpcPost("R-kvstore", "2015-01-01", action, query, request, false)
		if err != nil {
			return nil, err
		}
		logs.AddDebug(action, response, request)
		return response, nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	// Wait for the instance to return to Normal after the transform.
	instanceStatusConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutDelete), 10*time.Second, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
	if _, err := instanceStatusConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	// Verify ChargeType has converged to PostPaid before deletion.
	stateConf := helper.BuildStateConf([]string{}, []string{string(PostPaid)}, d.Timeout(schema.TimeoutDelete), 10*time.Second, redisServiceV2.RedisTairInstanceStateRefreshFunc(d.Id(), "ChargeType", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}

func convertRedisTairInstanceInstancesDBInstanceAttributeNodeTypeResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "double":
		return "MASTER_SLAVE"
	case "single":
		return "STAND_ALONE"
	}
	return source
}
func convertRedisTairInstanceInstancesDBInstanceAttributeChargeTypeResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "PrePaid":
		return "Subscription"
	case "PostPaid":
		return "PayAsYouGo"
	}
	return source
}
func convertRedisTairInstanceInstancesDBInstanceAttributeStorageTypeResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "essd_pl1":
		return "PL1"
	case "essd_pl2":
		return "PL2"
	case "essd_pl3":
		return "PL3"
	}
	return source
}
func convertRedisTairInstanceChargeTypeRequest(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "Subscription":
		return "PrePaid"
	case "PayAsYouGo":
		return "PostPaid"
	}
	return source
}
func convertRedisTairInstanceStorageTypeRequest(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "PL1":
		return "essd_pl1"
	case "PL2":
		return "essd_pl2"
	case "PL3":
		return "essd_pl3"
	}
	return source
}
func convertRedisTairInstanceShardTypeRequest(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	}
	return source
}

// configuredConfigKeysFromRawConfig returns the config map keys the user actually configured.
// config is Optional+Computed, so d.Get would also return keys that were only read back from
// the API.
func configuredConfigKeysFromRawConfig(d *schema.ResourceData) map[string]struct{} {
	keys := make(map[string]struct{})
	rawConfig := d.GetRawConfig()
	if !rawConfig.IsNull() && rawConfig.IsKnown() {
		configValue := rawConfig.GetAttr("config")
		if configValue.IsNull() || !configValue.IsKnown() {
			// config is not managed by the configuration: keep the full API template so the
			// state does not freeze a subset that later diverges from an import read.
			return keys
		}
		for k := range configValue.AsValueMap() {
			keys[k] = struct{}{}
		}
		return keys
	}
	// A plain refresh carries no raw configuration; fall back to the keys already tracked in
	// state so a configured subset is not replaced by the full API template.
	if v, ok := d.GetOk("config"); ok && v != nil {
		for k := range v.(map[string]interface{}) {
			keys[k] = struct{}{}
		}
	}
	return keys
}

// configuredTopLevelKeys returns the top-level attributes the user actually configured.
// Optional+Computed attributes are also filled from the API during Read, so d.Get cannot
// tell an explicit zero from an omitted attribute.
func configuredTopLevelKeys(rawConfig cty.Value) map[string]struct{} {
	keys := make(map[string]struct{})
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return keys
	}
	for key, value := range rawConfig.AsValueMap() {
		if value.IsKnown() && !value.IsNull() {
			keys[key] = struct{}{}
		}
	}
	return keys
}

func configuredTopLevelKeysFromRawConfig(d *schema.ResourceData) map[string]struct{} {
	return configuredTopLevelKeys(d.GetRawConfig())
}

// redisTairInstanceCustomizeDiff keeps the computed backup_period consistent
// across a spec change. backup_period is Optional+Computed, so an unconfigured
// create materializes an empty set into the state. On a spec change the plan
// then carries that known empty set instead of an unknown value, and the SDK
// apply shim (normalizeNullValues) trusts the planned set over the values the
// trailing Read just fetched from DescribeBackupPolicy: the plan-side empty
// set survives and the imported/exported state diverges from the applied one
// (acceptance case TestAccAliCloudRedisTairInstance_basic6639_raw). Re-marking
// the attribute as computed for that one transition makes the plan carry an
// unknown set, which the shim fills from the provider result, restoring the
// create-time behavior.
//
// The trigger is deliberately narrow: only a spec change (the ModifyInstanceSpec
// branch of Update, mirrored below by redisTairInstanceSpecChanged) reaching an
// instance whose state still carries the materialized empty set and whose
// configuration does not manage the pair at all. Marking on every empty-set
// plan would keep instances without a backup policy permanently drifting
// toward (known after apply); once the state converges to the real policy the
// set is non-empty and the marker no longer fires.
func redisTairInstanceCustomizeDiff(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
	if diff.Id() == "" {
		return nil
	}
	if redisTairInstanceSpecChanged(diff) &&
		len(diff.Get("backup_period").(*schema.Set).List()) == 0 &&
		!redisTairInstanceBackupPairManaged(diff.GetRawConfig()) {
		if err := diff.SetNewComputed("backup_period"); err != nil {
			return fmt.Errorf("marking backup_period as computed for a spec change: %w", err)
		}
	}
	return nil
}

// redisTairInstanceSpecChanged mirrors every field that enters Update's ModifyInstanceSpec branch.
func redisTairInstanceSpecChanged(diff *schema.ResourceDiff) bool {
	for _, field := range []string{"instance_class", "node_type", "replica_count", "slave_replica_count", "storage_performance_level", "storage_size_gb"} {
		if diff.HasChange(field) {
			return true
		}
	}
	return false
}

// redisTairInstanceBackupPairManaged reports whether the configuration manages
// the backup pair at all: with Optional+Computed halves the raw configuration
// is the only source that distinguishes "user set it" from "provider filled it".
func redisTairInstanceBackupPairManaged(rawConfig cty.Value) bool {
	configuredKeys := configuredTopLevelKeys(rawConfig)
	_, periodConfigured := configuredKeys["backup_period"]
	_, timeConfigured := configuredKeys["backup_time"]
	return periodConfigured || timeConfigured
}

func replicaCountsCreateRequest(request map[string]interface{}, d *schema.ResourceData, configuredKeys map[string]struct{}) {
	if _, ok := configuredKeys["replica_count"]; ok {
		request["ReplicaCount"] = d.Get("replica_count")
	}
	if _, ok := configuredKeys["slave_replica_count"]; ok {
		request["SlaveReplicaCount"] = d.Get("slave_replica_count")
	}
}

func replicaCountsRequest(request map[string]interface{}, d *schema.ResourceData, replicaChanged, slaveChanged bool) bool {
	changed := false
	if replicaChanged {
		request["ReplicaCount"] = d.Get("replica_count")
		changed = true
	}
	if slaveChanged {
		request["SlaveReplicaCount"] = d.Get("slave_replica_count")
		changed = true
	}
	return changed
}

type tairInstanceSpecAppliedField struct {
	resourceKey string
	requestKey  string
	responseKey string
	// Set for DescribeInstanceAttribute response fields that only some instance architectures return.
	conditional bool
}

var tairInstanceSpecAppliedFields = []tairInstanceSpecAppliedField{
	{resourceKey: "instance_class", requestKey: "InstanceClass", responseKey: "RealInstanceClass"},
	{resourceKey: "node_type", requestKey: "NodeType", responseKey: "NodeType"},
	{resourceKey: "read_only_count", requestKey: "ReadOnlyCount", responseKey: "ReadOnlyCount", conditional: true},
	{resourceKey: "replica_count", requestKey: "ReplicaCount", responseKey: "ReplicaCount"},
	{resourceKey: "slave_read_only_count", requestKey: "SlaveReadOnlyCount", responseKey: "SlaveReadOnlyCount", conditional: true},
	{resourceKey: "slave_replica_count", requestKey: "SlaveReplicaCount", responseKey: "SlaveReplicaCount"},
	{resourceKey: "storage_size_gb", requestKey: "Storage", responseKey: "Storage"},
	{resourceKey: "storage_performance_level", requestKey: "StorageType", responseKey: "StorageType"},
}

type tairInstanceExpectedSpecAttribute struct {
	value       interface{}
	conditional bool
}

func tairInstanceSpecAppliedAttributes(d *schema.ResourceData, request map[string]interface{}) map[string]tairInstanceExpectedSpecAttribute {
	expected := make(map[string]tairInstanceExpectedSpecAttribute)
	for _, field := range tairInstanceSpecAppliedFields {
		if !d.HasChange(field.resourceKey) {
			continue
		}
		if value, ok := request[field.requestKey]; ok && value != nil {
			expected[field.responseKey] = tairInstanceExpectedSpecAttribute{value: value, conditional: field.conditional}
		}
	}
	return expected
}

func tairInstanceAttributesApplied(object map[string]interface{}, expected map[string]tairInstanceExpectedSpecAttribute) bool {
	for field, want := range expected {
		value, ok := object[field]
		if field == "RealInstanceClass" && (!ok || value == nil) {
			value, ok = object["InstanceClass"]
		}
		if !ok || value == nil {
			if want.conditional {
				continue
			}
			return false
		}
		if field == "NodeType" {
			value = convertRedisTairInstanceInstancesDBInstanceAttributeNodeTypeResponse(value)
			want.value = convertRedisTairInstanceInstancesDBInstanceAttributeNodeTypeResponse(want.value)
		}
		if field == "StorageType" {
			value = convertRedisTairInstanceInstancesDBInstanceAttributeStorageTypeResponse(value)
			want.value = convertRedisTairInstanceInstancesDBInstanceAttributeStorageTypeResponse(want.value)
		}
		if fmt.Sprint(value) != fmt.Sprint(want.value) {
			return false
		}
	}
	return true
}

func waitTairInstanceChargeType(d *schema.ResourceData, service RedisServiceV2, request map[string]interface{}, timeout time.Duration) error {
	expected := fmt.Sprint(request["ChargeType"])
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"applied"}, timeout, redisTairInstanceSpecOrderPollDelay, func() (interface{}, string, error) {
		object, err := service.DescribeRedisTairInstance(d.Id())
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"IncorrectDBInstanceState"}) {
				return map[string]interface{}{}, "pending", nil
			}
			return nil, "", err
		}
		if fmt.Sprint(object["IsOrderCompleted"]) != "true" || fmt.Sprint(object["ChargeType"]) != expected {
			return object, "pending", nil
		}
		return object, "applied", nil
	})
	_, err := stateConf.WaitForState()
	return err
}

func waitTairInstanceSpecApplied(d *schema.ResourceData, service RedisServiceV2, request map[string]interface{}) error {
	expected := tairInstanceSpecAppliedAttributes(d, request)
	if len(expected) == 0 {
		return fmt.Errorf("ModifyInstanceSpec returned without comparable target attributes for %s", d.Id())
	}
	// MaintainTime changes attributes later, so only the order state can converge during this apply.
	waitForAttributes := fmt.Sprint(request["EffectiveTime"]) != "MaintainTime"
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"applied"}, d.Timeout(schema.TimeoutUpdate), redisTairInstanceSpecOrderPollDelay, func() (interface{}, string, error) {
		object, err := service.DescribeRedisTairInstance(d.Id())
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"IncorrectDBInstanceState"}) {
				return map[string]interface{}{}, "pending", nil
			}
			return nil, "", err
		}
		if fmt.Sprint(object["IsOrderCompleted"]) != "true" {
			return object, "pending", nil
		}
		if waitForAttributes && fmt.Sprint(object["InstanceStatus"]) != "Normal" {
			return object, "pending", nil
		}
		if waitForAttributes && !tairInstanceAttributesApplied(object, expected) {
			return object, "pending", nil
		}
		return object, "applied", nil
	})
	_, err := stateConf.WaitForState()
	return err
}
