package adb

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func adbDbClusterLakeVersionRawConfigAttr(d *schema.ResourceData, attr string) (cty.Value, bool) {
	return adbDbClusterLakeVersionCtyAttr(d.GetRawConfig(), attr)
}

func adbDbClusterLakeVersionRawStateAttr(d *schema.ResourceData, attr string) (cty.Value, bool) {
	return adbDbClusterLakeVersionCtyAttr(d.GetRawState(), attr)
}

func adbDbClusterLakeVersionCtyAttr(raw cty.Value, attr string) (cty.Value, bool) {
	if raw == cty.NilVal || !raw.IsKnown() || raw.IsNull() || !raw.Type().IsObjectType() || !raw.Type().HasAttribute(attr) {
		return cty.NilVal, false
	}
	value := raw.GetAttr(attr)
	if !value.IsKnown() || value.IsNull() {
		return cty.NilVal, false
	}
	return value, true
}

func adbDbClusterLakeVersionAuxiliaryReadNotFoundWithContext(ctx context.Context, adbService AdbService, id string, err error) bool {
	if !errs.NotFoundError(err) {
		return false
	}
	_, describeErr := adbService.DescribeAdbDbClusterLakeVersionWithContext(ctx, id)
	if describeErr == nil {
		return false
	}
	if complexErr, ok := describeErr.(*errs.ComplexError); ok && complexErr.Err != nil && strings.HasPrefix(complexErr.Err.Error(), errs.ResourceNotfound) {
		return true
	}
	return errs.IsExpectedErrors(describeErr, []string{"InvalidDBCluster.NotFound", "InvalidDBClusterId.NotFound"})
}

func ResourceAdbDbClusterLakeVersion() *schema.Resource {
	return &schema.Resource{
		Create: ResourceAdbDbClusterLakeVersionCreate,
		Read:   ResourceAdbDbClusterLakeVersionRead,
		Update: ResourceAdbDbClusterLakeVersionUpdate,
		Delete: ResourceAdbDbClusterLakeVersionDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(50 * time.Minute),
			Update: schema.DefaultTimeout(72 * time.Minute),
			// The force-delete path converts a 'Subscription' cluster to
			// 'PayAsYouGo' before deleting it. The conversion is order-driven
			// and a freshly purchased subscription order is rejected with
			// ModifyPayTypeFailed until the order settles (observed: rejected
			// at ~7 minutes of cluster age and accepted at ~39 minutes), and
			// the subsequent DeleteDBCluster itself retries transitional
			// states for tens of minutes. 5 minutes could not cover either,
			// so the default matches the delete budget of the standard
			// alicloud_adb_db_cluster family semantics.
			Delete: schema.DefaultTimeout(90 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"db_cluster_version": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"5.0"}, false),
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"zone_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"payment_type": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validators.StringInSlice([]string{"PayAsYouGo", "Subscription"}, false),
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Used to forcibly delete a 'Subscription' instance. When set to true, the instance is converted to 'PayAsYouGo' before deletion, which settles the remaining subscription period. Set this explicitly when you need to destroy a Subscription instance.",
			},
			"secondary_vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"secondary_zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"product_form": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"product_version": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"compute_resource": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: adbDbClusterLakeVersionConvertedResourceDiffSuppress,
			},
			"storage_resource": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: adbDbClusterLakeVersionConvertedResourceDiffSuppress,
			},
			"conversion_legacy_compute_resource": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"conversion_legacy_storage_resource": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"reserved_node_size": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"reserved_node_count": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"routing_controller_node_size": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"routing_controller_node_count_paid": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"disk_encryption": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
			},
			"kms_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"security_ips": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"enable_ssl": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"ssl_connection_string": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ssl_expire_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"db_cluster_description": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"period": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntInSlice([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 24, 36}),
			},
			"enable_default_resource_group": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"source_db_cluster_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"backup_set_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"restore_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"backup", "timepoint"}, false),
			},
			"restore_to_time": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"engine": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"engine_version": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"commodity_code": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"connection_string": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"port": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"lock_mode": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"lock_reason": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"expired": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"expire_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},

		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, v interface{}) error {
			if diff.Id() != "" && fmt.Sprint(diff.Get("product_form")) == "IntegrationForm" {
				for _, attr := range []string{"compute_resource", "storage_resource"} {
					marker := "conversion_legacy_compute_resource"
					if attr == "storage_resource" {
						marker = "conversion_legacy_storage_resource"
					}
					if _, configured := adbDbClusterLakeVersionCtyAttr(diff.GetRawConfig(), attr); !configured && fmt.Sprint(diff.Get(marker)) != "" {
						if err := diff.SetNew(marker, ""); err != nil {
							return err
						}
					}
				}
			}
			if diff.HasChange("product_form") {
				old, new := diff.GetChange("product_form")
				// Only the forward conversion (LegacyForm -> IntegrationForm)
				// has a server-side in-place path via ModifyDBCluster with
				// ProductVersion=enterprise_version. The reverse conversion
				// (IntegrationForm -> LegacyForm) is rejected by the real
				// service with 400 NoNeedToScale — ModifyDBCluster has no
				// in-place downgrade — so it keeps the historical replacement
				// behavior: force a new resource instead of an unsupported
				// in-place call that can never succeed.
				if fmt.Sprint(old) == "IntegrationForm" && fmt.Sprint(new) == "LegacyForm" {
					if err := diff.ForceNew("product_form"); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
}

// adbDbClusterLakeVersionConvertedResourceDiffSuppress suppresses only the
// exact LegacyForm values captured by the in-place conversion, and only while
// the remote object still has the converted footprint. The conversion
// reshapes the cluster footprint server-side (for example 32ACU compute /
// 0ACU storage becomes 0ACU compute / 24ACU reserved-node storage), so a
// config that still carries those captured values must not keep sending a
// scale the service rejects with NoNeedToScale. A different configured value,
// a changed remote footprint, or a value removed and later re-added is a real
// scaling request and must stay visible in the plan.
func adbDbClusterLakeVersionConvertedResourceDiffSuppress(k, old, new string, d *schema.ResourceData) bool {
	if d == nil || d.Id() == "" || fmt.Sprint(d.Get("product_form")) != "IntegrationForm" {
		return false
	}
	marker := "conversion_legacy_compute_resource"
	if k == "storage_resource" {
		marker = "conversion_legacy_storage_resource"
	}
	residual, ok := d.GetOk(marker)
	if !ok || new != residual.(string) {
		return false
	}
	if k == "compute_resource" {
		return old == "0ACU"
	}
	convertedStorage := adbDbClusterLakeVersionConvertedStorageResource(d)
	return convertedStorage != "" && old == convertedStorage
}

// adbDbClusterLakeVersionConvertedStorageResource derives the storage shape
// observed after a LegacyForm -> IntegrationForm conversion: the reserved-node
// size multiplied by the reserved-node count. An empty result disables
// suppression rather than guessing at the remote shape.
func adbDbClusterLakeVersionConvertedStorageResource(d *schema.ResourceData) string {
	size, ok := adbDbClusterLakeVersionRawStateAttr(d, "reserved_node_size")
	if !ok {
		return ""
	}
	count, ok := adbDbClusterLakeVersionRawStateAttr(d, "reserved_node_count")
	if !ok {
		return ""
	}
	sizeText := size.AsString()
	if !strings.HasSuffix(sizeText, "ACU") {
		return ""
	}
	sizeACU, err := strconv.Atoi(strings.TrimSuffix(sizeText, "ACU"))
	if err != nil || sizeACU <= 0 {
		return ""
	}
	countACU, _ := count.AsBigFloat().Int64()
	if countACU <= 0 {
		return ""
	}
	return fmt.Sprintf("%dACU", sizeACU*int(countACU))
}

const adbDbClusterLakeVersionMaxBusinessRetries = 120
const adbDbClusterLakeVersionMinBusinessRetryDuration = 40 * time.Minute

func adbDbClusterLakeVersionBoundedWritePolicy(policy helper.RetryPolicy, codes ...string) helper.RetryPolicy {
	return adbDbClusterLakeVersionBoundedWritePolicyWithWindow(adbDbClusterLakeVersionMinBusinessRetryDuration, policy, codes...)
}

func adbDbClusterLakeVersionBoundedWritePolicyWithWindow(minimumDuration time.Duration, policy helper.RetryPolicy, codes ...string) helper.RetryPolicy {
	started := time.Now()
	retries := 0
	return policy.WithExtraRetryable(func(err error) bool {
		if !errs.IsExpectedErrors(err, codes) {
			return false
		}
		retries++
		return retries <= adbDbClusterLakeVersionMaxBusinessRetries || time.Since(started) < minimumDuration
	})
}

func ResourceAdbDbClusterLakeVersionCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	adbService := AdbService{client}
	var response map[string]interface{}
	var err error
	action := "CreateDBCluster"
	request := make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["DBClusterVersion"] = d.Get("db_cluster_version")
	request["VPCId"] = d.Get("vpc_id")
	request["VSwitchId"] = d.Get("vswitch_id")
	request["ZoneId"] = d.Get("zone_id")
	request["PayType"] = convertAdbDbClusterLakeVersionPaymentTypeRequest(d.Get("payment_type"))

	if v, ok := d.GetOk("secondary_vswitch_id"); ok {
		request["SecondaryVSwitchId"] = v
	}

	if v, ok := d.GetOk("secondary_zone_id"); ok {
		request["SecondaryZoneId"] = v
	}

	if v, ok := d.GetOk("product_form"); ok {
		request["ProductForm"] = v
	}

	if v, ok := d.GetOk("product_version"); ok {
		request["ProductVersion"] = v
	}

	if v, ok := d.GetOk("compute_resource"); ok {
		request["ComputeResource"] = v
	}

	if v, ok := d.GetOk("storage_resource"); ok {
		request["StorageResource"] = v
	}

	if v, ok := d.GetOk("reserved_node_size"); ok {
		request["ReservedNodeSize"] = v
	}

	if v, ok := d.GetOkExists("reserved_node_count"); ok {
		request["ReservedNodeCount"] = v
	}

	// The RC (routing controller) pair is required together for new RC
	// purchases: CreateDBCluster rejects a request that carries one but not
	// the other with InvalidParameter.RoutingControllerNodeSize /
	// RoutingControllerNodeCountPaid. Each is sent only when set so the
	// pair stays consistent with the config.
	if v, ok := d.GetOk("routing_controller_node_size"); ok {
		request["RoutingControllerNodeSize"] = v
	}

	if value, ok := adbDbClusterLakeVersionRawConfigAttr(d, "routing_controller_node_count_paid"); ok {
		count, _ := value.AsBigFloat().Int64()
		request["RoutingControllerNodeCountPaid"] = int(count)
	}

	if v, ok := d.GetOkExists("disk_encryption"); ok {
		request["DiskEncryption"] = v
	}

	if v, ok := d.GetOk("kms_id"); ok {
		request["KmsId"] = v
	}

	if v, ok := d.GetOk("db_cluster_description"); ok {
		request["DBClusterDescription"] = v
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if request["PayType"] == string(Prepaid) {
		if v, ok := d.GetOkExists("period"); ok {
			usedTime := v.(int)
			request["UsedTime"] = strconv.Itoa(usedTime)
			request["Period"] = string(Month)
			if usedTime > 9 {
				request["UsedTime"] = strconv.Itoa(usedTime / 12)
				request["Period"] = string(Year)
			}
		}
	}

	if v, ok := d.GetOkExists("enable_default_resource_group"); ok {
		request["EnableDefaultResourcePool"] = v
	}

	if v, ok := d.GetOk("source_db_cluster_id"); ok {
		request["SourceDbClusterId"] = v
	}

	if v, ok := d.GetOk("backup_set_id"); ok {
		request["BackupSetId"] = v
	}

	if v, ok := d.GetOk("restore_type"); ok {
		request["RestoreType"] = v
	}

	if v, ok := d.GetOk("restore_to_time"); ok {
		request["RestoreToTime"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("adb", "2021-12-01", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_adb_db_cluster_lake_version", action, errs.AlibabaCloudSdkGoERROR)
	}

	if v, err := jsonpath.Get("$.DBClusterId", response); err != nil || v == nil {
		return errs.WrapErrorf(err, errs.IdMsg, "alicloud_adb_db_cluster_lake_version")
	} else {
		d.SetId(fmt.Sprint(v))
	}

	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, adbService.AdbDbClusterLakeVersionStateRefreshFunc(d, []string{"Deleting"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return ResourceAdbDbClusterLakeVersionUpdate(d, meta)
}

func ResourceAdbDbClusterLakeVersionRead(d *schema.ResourceData, meta interface{}) error {
	return resourceAdbDbClusterLakeVersionReadWithContext(context.Background(), d, meta)
}

func resourceAdbDbClusterLakeVersionReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	adbService := AdbService{client}

	object, err := adbService.DescribeAdbDbClusterLakeVersionWithContext(ctx, d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_adb_db_cluster_lake_version adbService.DescribeAdbDbClusterLakeVersion Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("db_cluster_version", object["DBVersion"])
	d.Set("vpc_id", object["VPCId"])
	d.Set("vswitch_id", object["VSwitchId"])
	d.Set("zone_id", object["ZoneId"])
	d.Set("compute_resource", object["ComputeResource"])
	d.Set("storage_resource", object["StorageResource"])
	d.Set("payment_type", convertAdbDbClusterLakeVersionPaymentTypeResponse(object["PayType"]))
	d.Set("secondary_vswitch_id", object["SecondaryVSwitchId"])
	d.Set("secondary_zone_id", object["SecondaryZoneId"])
	d.Set("product_form", object["ProductForm"])
	d.Set("product_version", object["ProductVersion"])
	d.Set("reserved_node_size", object["ReservedNodeSize"])
	d.Set("reserved_node_count", object["ReservedNodeCount"])
	rcNodeSize := object["RoutingControllerNodeSize"]
	if rcNodeSize == nil {
		rcNodeSize = ""
	}
	d.Set("routing_controller_node_size", fmt.Sprint(rcNodeSize))
	d.Set("routing_controller_node_count_paid", object["RoutingControllerNodeCountPaid"])
	d.Set("disk_encryption", object["DiskEncryption"])
	d.Set("kms_id", object["KmsId"])
	d.Set("db_cluster_description", object["DBClusterDescription"])
	d.Set("resource_group_id", object["ResourceGroupId"])
	d.Set("engine", object["Engine"])
	d.Set("engine_version", object["EngineVersion"])
	d.Set("commodity_code", object["CommodityCode"])
	d.Set("connection_string", object["ConnectionString"])
	port := object["Port"]
	if port == nil {
		port = ""
	}
	d.Set("port", fmt.Sprint(port))
	d.Set("lock_mode", object["LockMode"])
	d.Set("lock_reason", object["LockReason"])
	d.Set("expired", object["Expired"])
	d.Set("create_time", object["CreationTime"])
	d.Set("expire_time", object["ExpireTime"])
	d.Set("status", object["DBClusterStatus"])

	// The whitelist and SSL queries below are auxiliary reads on the same
	// cluster the main query above already confirmed. When the cluster is
	// gone between the two calls (or a stale ID reaches Read outside
	// creation), a NotFound answer must converge the same way as the main
	// query — clean the state instead of erroring — so a refresh does not
	// keep a removed cluster alive in the state. A bare 404 (permission,
	// routing or billing layer) is not proof of absence: it is confirmed
	// through the main Describe first and only the service-synthesized
	// business-absence answer converges the state, so a still-alive cluster
	// is never dropped from the state. Only the Read right after Create
	// still propagates the error: a just-created cluster failing an
	// auxiliary query is a real create/read defect, not a deleted cluster.
	SecurityIPsObject, err := adbService.DescribeClusterAccessWhiteListWithContext(ctx, d.Id())
	if err != nil {
		if !d.IsNewResource() && adbDbClusterLakeVersionAuxiliaryReadNotFoundWithContext(ctx, adbService, d.Id(), err) {
			log.Printf("[DEBUG] Resource alicloud_adb_db_cluster_lake_version adbService.DescribeClusterAccessWhiteList Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("security_ips", SecurityIPsObject["SecurityIPList"])

	// Propagate other SSL auxiliary query failures instead of swallowing
	// them: silently ignoring errors would leave enable_ssl/
	// ssl_connection_string/ssl_expire_time stale or empty (e.g. empty
	// after import) while Read still reports success. DescribeDBClusterSSL
	// succeeds with SSLEnabled=false for clusters with SSL disabled, so a
	// non-NotFound failure here is a real read error, not a "no SSL"
	// signal.
	sslObject, err := adbService.DescribeAdbDbClusterLakeVersionDBClusterSSLWithContext(ctx, d.Id())
	if err != nil {
		if !d.IsNewResource() && adbDbClusterLakeVersionAuxiliaryReadNotFoundWithContext(ctx, adbService, d.Id(), err) {
			log.Printf("[DEBUG] Resource alicloud_adb_db_cluster_lake_version adbService.DescribeAdbDbClusterLakeVersionDBClusterSSL Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("enable_ssl", sslObject["SSLEnabled"])
	d.Set("ssl_connection_string", sslObject["ConnectionString"])
	d.Set("ssl_expire_time", sslObject["ExpireTime"])

	return nil
}

func ResourceAdbDbClusterLakeVersionUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	adbService := AdbService{client}
	var response map[string]interface{}
	var err error
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	deadline, _ := opCtx.Deadline()

	update := false
	request := map[string]interface{}{
		"RegionId":    client.RegionId,
		"DBClusterId": d.Id(),
	}

	// A conversion excludes the legacy compute/storage values. Explicit new
	// values in the same plan are sent by a second ModifyDBCluster request after
	// conversion reaches Running; residue provenance is recorded before the write
	// so a lost response cannot erase it, while suppression still requires a
	// refreshed IntegrationForm footprint that matches the converted shape.
	// Ordinary updates send only the compute/storage fields that actually changed.
	formConversion := !d.IsNewResource() && d.HasChange("product_form")

	_, computeConfigured := adbDbClusterLakeVersionRawConfigAttr(d, "compute_resource")
	computeChanged := !d.IsNewResource() && computeConfigured && d.HasChange("compute_resource")
	if computeChanged {
		update = true
		if v, ok := d.GetOk("compute_resource"); ok && !formConversion {
			request["ComputeResource"] = v
		}
	}

	_, storageConfigured := adbDbClusterLakeVersionRawConfigAttr(d, "storage_resource")
	storageChanged := !d.IsNewResource() && storageConfigured && d.HasChange("storage_resource")
	if storageChanged {
		update = true
		if v, ok := d.GetOk("storage_resource"); ok && !formConversion {
			request["StorageResource"] = v
		}
	}

	// Reserved-node parameters must accompany a form conversion even when
	// their values equal the read-back state: ModifyDBCluster rejects the
	// conversion with the same InvalidParameter.ReservedNodeSize/
	// ReservedNodeCount 400 whenever they are absent, and both fields are
	// Optional+Computed (Read backfills the cluster's reserved-node values),
	// so a HasChange guard alone omits the pair exactly when the config
	// repeats the cluster's values. Required conversion parameters must not
	// depend on a diff.
	if !d.IsNewResource() && (d.HasChange("reserved_node_size") || formConversion) {
		update = true

		if v, ok := d.GetOk("reserved_node_size"); ok {
			request["ReservedNodeSize"] = v
		}
	}

	if !d.IsNewResource() && (d.HasChange("reserved_node_count") || formConversion) {
		update = true

		if v, ok := d.GetOkExists("reserved_node_count"); ok {
			request["ReservedNodeCount"] = v
		}
	}

	// RC (routing controller) scaling: ModifyDBCluster accepts the pair the
	// same way as CreateDBCluster — one without the other is rejected with
	// InvalidParameter.RoutingControllerNodeSize/CountPaid — so both fields
	// ride along on an update triggered by either one changing. The count is
	// Optional+Computed and Modify accepts an explicit 0 (scale-in to zero),
	// so its value comes from the raw configuration when present (preserving
	// an explicit 0) and from the current state when the companion is not
	// configured or was removed; GetOkExists cannot tell those apart.
	rcChanged := !d.IsNewResource() && (d.HasChange("routing_controller_node_size") || d.HasChange("routing_controller_node_count_paid"))
	if rcChanged {
		update = true

		if value, ok := adbDbClusterLakeVersionRawConfigAttr(d, "routing_controller_node_size"); ok && value.AsString() != "" {
			request["RoutingControllerNodeSize"] = value.AsString()
		} else if value, ok := adbDbClusterLakeVersionRawStateAttr(d, "routing_controller_node_size"); ok && value.AsString() != "" {
			request["RoutingControllerNodeSize"] = value.AsString()
		} else if v, ok := d.GetOk("routing_controller_node_size"); ok {
			request["RoutingControllerNodeSize"] = v
		}

		if value, ok := adbDbClusterLakeVersionRawConfigAttr(d, "routing_controller_node_count_paid"); ok {
			count, _ := value.AsBigFloat().Int64()
			request["RoutingControllerNodeCountPaid"] = int(count)
		} else if value, ok := adbDbClusterLakeVersionRawStateAttr(d, "routing_controller_node_count_paid"); ok {
			count, _ := value.AsBigFloat().Int64()
			request["RoutingControllerNodeCountPaid"] = int(count)
		} else {
			request["RoutingControllerNodeCountPaid"] = d.Get("routing_controller_node_count_paid")
		}
	}

	if !d.IsNewResource() && d.HasChange("product_form") {
		update = true

		if v, ok := d.GetOk("product_form"); ok {
			request["ProductForm"] = v
			// An in-place conversion to IntegrationForm must also send the
			// companion ProductVersion=enterprise_version: ModifyDBCluster
			// documents that converting LegacyForm to IntegrationForm
			// enterprise edition in place takes ProductVersion=enterprise_version
			// together with ProductForm, ReservedNodeSize and ReservedNodeCount,
			// and rejects the request without it with
			// InvalidParameter.ReservedNodeSize/ReservedNodeCount, as observed
			// in real ACC runs. This ModifyDBCluster-only value differs from
			// the CreateDBCluster ProductVersion enum (EnterpriseVersion).
			// The reverse conversion (IntegrationForm -> LegacyForm) never
			// reaches Update: CustomizeDiff forces a replacement for it, since
			// the real service rejects an in-place downgrade with 400
			// NoNeedToScale.
			if v.(string) == "IntegrationForm" {
				request["ProductVersion"] = "enterprise_version"
			}
		}
	}

	if update {
		action := "ModifyDBCluster"
		if formConversion {
			oldForm, newForm := d.GetChange("product_form")
			if fmt.Sprint(oldForm) == "LegacyForm" && fmt.Sprint(newForm) == "IntegrationForm" {
				oldCompute, _ := d.GetChange("compute_resource")
				oldStorage, _ := d.GetChange("storage_resource")
				computeMarker := ""
				if _, configured := adbDbClusterLakeVersionRawConfigAttr(d, "compute_resource"); configured {
					computeMarker = fmt.Sprint(oldCompute)
				}
				storageMarker := ""
				if _, configured := adbDbClusterLakeVersionRawConfigAttr(d, "storage_resource"); configured {
					storageMarker = fmt.Sprint(oldStorage)
				}
				if err := d.Set("conversion_legacy_compute_resource", computeMarker); err != nil {
					return err
				}
				if err := d.Set("conversion_legacy_storage_resource", storageMarker); err != nil {
					return err
				}
			}
		}
		if !formConversion {
			if computeChanged {
				if err := d.Set("conversion_legacy_compute_resource", ""); err != nil {
					return err
				}
			}
			if storageChanged {
				if err := d.Set("conversion_legacy_storage_resource", ""); err != nil {
					return err
				}
			}
		}
		policy := helper.DefaultWritePolicy().WithExtraCodes(
			"OperationDenied.OrderProcessing",
			"ACS.Cluster.InvalidWorkerState",
			"ACS.Cluster.InvalidState",
			"ACS.Cluster.ElasticPlanJobsExists",
		)
		policy.ExtraRetryable = nil
		policy = adbDbClusterLakeVersionBoundedWritePolicy(policy,
			"OperationDenied.OrderProcessing",
			"ACS.Cluster.InvalidWorkerState",
			"ACS.Cluster.InvalidState",
			"ACS.Cluster.ElasticPlanJobsExists",
		)
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), policy, func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "adb", "2021-12-01", action, nil, request)
		})
		logs.AddDebug(action, response, request)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, time.Until(deadline), 10*time.Second, adbService.AdbDbClusterLakeVersionStateRefreshFuncWithContext(opCtx, d, []string{}))
		if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		if formConversion && (computeChanged || storageChanged) {
			scalingRequest := map[string]interface{}{
				"RegionId":    client.RegionId,
				"DBClusterId": d.Id(),
			}
			if computeChanged {
				_, newCompute := d.GetChange("compute_resource")
				scalingRequest["ComputeResource"] = newCompute
			}
			if storageChanged {
				_, newStorage := d.GetChange("storage_resource")
				scalingRequest["StorageResource"] = newStorage
			}
			if computeChanged {
				if err := d.Set("conversion_legacy_compute_resource", ""); err != nil {
					return err
				}
			}
			if storageChanged {
				if err := d.Set("conversion_legacy_storage_resource", ""); err != nil {
					return err
				}
			}
			policy := helper.DefaultWritePolicy().WithExtraCodes(
				"OperationDenied.OrderProcessing",
				"ACS.Cluster.InvalidWorkerState",
				"ACS.Cluster.InvalidState",
				"ACS.Cluster.ElasticPlanJobsExists",
			)
			policy.ExtraRetryable = nil
			policy = adbDbClusterLakeVersionBoundedWritePolicy(policy,
				"OperationDenied.OrderProcessing",
				"ACS.Cluster.InvalidWorkerState",
				"ACS.Cluster.InvalidState",
				"ACS.Cluster.ElasticPlanJobsExists",
			)
			response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), policy, func() (map[string]interface{}, error) {
				if err := opCtx.Err(); err != nil {
					return nil, err
				}
				return client.RpcPostWithContext(opCtx, "adb", "2021-12-01", action, nil, scalingRequest)
			})
			logs.AddDebug(action, response, scalingRequest)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, time.Until(deadline), 10*time.Second, adbService.AdbDbClusterLakeVersionStateRefreshFuncWithContext(opCtx, d, []string{}))
			if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	update = false
	modifyClusterAccessWhiteListReq := map[string]interface{}{
		"DBClusterId": d.Id(),
	}

	if d.HasChange("security_ips") {
		update = true
	}
	if v, ok := d.GetOk("security_ips"); ok {
		modifyClusterAccessWhiteListReq["SecurityIps"] = v
	}

	if update {
		action := "ModifyClusterAccessWhiteList"
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), adbDbClusterLakeVersionBoundedWritePolicy(helper.DefaultWritePolicy()), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "adb", "2021-12-01", action, nil, modifyClusterAccessWhiteListReq)
		})
		logs.AddDebug(action, response, modifyClusterAccessWhiteListReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, time.Until(deadline), 5*time.Second, adbService.AdbDbClusterLakeVersionStateRefreshFuncWithContext(opCtx, d, []string{}))
		if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	modifyDBClusterSSLReq := map[string]interface{}{
		"DBClusterId": d.Id(),
	}

	if d.HasChange("enable_ssl") {
		update = true
		// ModifyDBClusterSSL accepts exactly one of SSLEnabled (the
		// operation command) and EnableSSL (the boolean flag); sending
		// both is rejected with InvalidParameter.SSLEnabled ("specify
		// exactly one of SSLEnabled and EnableSSL"), as observed in
		// real ACC runs. The boolean EnableSSL path is what the resource
		// manages; certificate renewal (SSLEnabled=Update) is a
		// repeatable operation and lives in the dedicated
		// alicloud_adb_db_cluster_lake_version_ssl_certificate_renew Action.
		if v, ok := d.GetOkExists("enable_ssl"); ok {
			modifyDBClusterSSLReq["EnableSSL"] = v
		}
	}

	if update {
		action := "ModifyDBClusterSSL"
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), adbDbClusterLakeVersionBoundedWritePolicy(helper.DefaultWritePolicy()), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "adb", "2021-12-01", action, nil, modifyDBClusterSSLReq)
		})
		logs.AddDebug(action, response, modifyDBClusterSSLReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, time.Until(deadline), 5*time.Second, adbService.AdbDbClusterLakeVersionStateRefreshFuncWithContext(opCtx, d, []string{}))
		if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		// Determine the target SSL state for state refresh. Only the
		// EnableSSL boolean reaches here; renewal (SSLEnabled=Update)
		// does not flip the flag and is driven by the dedicated Action.
		// "provisioning" is a pending state returned by the SSL state
		// refresh when SSLEnabled is true but ConnectionString has not
		// been provisioned yet. Listing it as Pending keeps the state
		// refresh polling until the SSL certificate is fully configured.
		// The waiter also tolerates the previous boolean state for the
		// direction of the change: the first read after ModifyDBClusterSSL
		// may still report the pre-modification value before the server
		// flips the flag (see sslWaiterPendingStates).
		sslTarget := fmt.Sprint(modifyDBClusterSSLReq["EnableSSL"])
		sslEnabledStateConf := helper.BuildStateConf(sslWaiterPendingStates(sslTarget), []string{sslTarget}, time.Until(deadline), 5*time.Second, adbService.AdbDbClusterLakeVersionDBClusterSSLStateRefreshFuncWithContext(opCtx, d, []string{}))
		if _, err := sslEnabledStateConf.WaitForStateContext(opCtx); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	modifyDBClusterDescriptionReq := map[string]interface{}{
		"DBClusterId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("db_cluster_description") {
		update = true
	}
	if v, ok := d.GetOk("db_cluster_description"); ok {
		modifyDBClusterDescriptionReq["DBClusterDescription"] = v
	}

	if update {
		action := "ModifyDBClusterDescription"
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), adbDbClusterLakeVersionBoundedWritePolicy(helper.DefaultWritePolicy()), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "adb", "2021-12-01", action, nil, modifyDBClusterDescriptionReq)
		})
		logs.AddDebug(action, response, modifyDBClusterDescriptionReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, time.Until(deadline), 5*time.Second, adbService.AdbDbClusterLakeVersionStateRefreshFuncWithContext(opCtx, d, []string{}))
		if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	modifyDBClusterResourceGroupReq := map[string]interface{}{
		"DBClusterId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		modifyDBClusterResourceGroupReq["NewResourceGroupId"] = v
	}

	if update {
		action := "ModifyDBClusterResourceGroup"
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), adbDbClusterLakeVersionBoundedWritePolicy(helper.DefaultWritePolicy()), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "adb", "2021-12-01", action, nil, modifyDBClusterResourceGroupReq)
		})
		logs.AddDebug(action, response, modifyDBClusterResourceGroupReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, time.Until(deadline), 5*time.Second, adbService.AdbDbClusterLakeVersionStateRefreshFuncWithContext(opCtx, d, []string{}))
		if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	modifyDBClusterPayTypeReq := map[string]interface{}{
		"RegionId":    client.RegionId,
		"DbClusterId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("payment_type") {
		update = true
	}
	modifyDBClusterPayTypeReq["PayType"] = convertAdbDbClusterLakeVersionPaymentTypeRequest(d.Get("payment_type"))

	if modifyDBClusterPayTypeReq["PayType"] == string(Prepaid) {
		if v, ok := d.GetOkExists("period"); ok {
			usedTime := v.(int)
			modifyDBClusterPayTypeReq["UsedTime"] = strconv.Itoa(usedTime)
			modifyDBClusterPayTypeReq["Period"] = string(Month)
			if usedTime > 9 {
				modifyDBClusterPayTypeReq["UsedTime"] = strconv.Itoa(usedTime / 12)
				modifyDBClusterPayTypeReq["Period"] = string(Year)
			}
		}
	}

	if update {
		action := "ModifyDBClusterPayType"
		// ModifyPayTypeFailed is a transient order-system failure observed
		// on first attempts in real ACC runs — the same request succeeds
		// when retried directly. OperationDenied.DBClusterStatus covers
		// clusters still in a transitional state. Both are retried within
		// the update timeout via the write policy's extra codes, the same
		// way DeleteDBCluster retries on ACS.Cluster.InvalidState.
		policy := helper.DefaultWritePolicy().WithExtraCodes("ModifyPayTypeFailed", "OperationDenied.DBClusterStatus")
		policy.ExtraRetryable = nil
		policy = adbDbClusterLakeVersionBoundedWritePolicy(policy, "ModifyPayTypeFailed", "OperationDenied.DBClusterStatus")
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), policy, func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "adb", "2019-03-15", action, nil, modifyDBClusterPayTypeReq)
		})
		logs.AddDebug(action, response, modifyDBClusterPayTypeReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, time.Until(deadline), 5*time.Second, adbService.AdbDbClusterLakeVersionStateRefreshFuncWithContext(opCtx, d, []string{}))
		if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	return resourceAdbDbClusterLakeVersionReadWithContext(opCtx, d, meta)
}

func ResourceAdbDbClusterLakeVersionDelete(d *schema.ResourceData, meta interface{}) error {
	ctx := context.Background()
	if v, ok := d.GetOk("payment_type"); ok && fmt.Sprint(v) == "Subscription" {
		if !d.Get("force_delete").(bool) {
			return errs.WrapError(errs.Error("'Subscription' instance cannot be destroyed: please convert it to 'PayAsYouGo' (set payment_type = \"PayAsYouGo\" and re-apply), set 'force_delete' to true to convert it to 'PayAsYouGo' before deletion, or unsubscribe it in the console. To remove it from the state only, run 'terraform state rm'."))
		}
		// Conversion, confirmation, and deletion share a single delete budget; the regular PayAsYouGo path keeps its original timeout semantics.
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, d.Timeout(schema.TimeoutDelete))
		defer cancel()
		err := transformAdbDbClusterLakeVersionPayTypeForDelete(ctx, d, meta)
		if err != nil {
			if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"InvalidDBCluster.NotFound", "InvalidDBClusterId.NotFound"}) {
				// A NotFound error from the conversion API does not prove that the cluster itself is gone.
				adbService := AdbService{meta.(*client.AliyunClient)}
				confirmation := helper.BuildStateConf(nil, []string{"exists"}, d.Timeout(schema.TimeoutDelete), 0, func() (interface{}, string, error) {
					if ctx.Err() != nil {
						return nil, "", ctx.Err()
					}
					object, describeErr := adbService.DescribeAdbDbClusterLakeVersion(d.Id())
					return object, "exists", describeErr
				})
				_, describeErr := confirmation.WaitForStateContext(ctx)
				if errs.NotFoundError(describeErr) {
					return nil
				}
			}
			if ctx.Err() != nil {
				return errs.WrapErrorf(err, "failed to convert the 'Subscription' cluster to 'PayAsYouGo' within the delete budget (%v); the cluster may have been converted, please run 'terraform destroy' again", ctx.Err())
			}
			return errs.WrapError(err)
		}
	}

	client := meta.(*client.AliyunClient)
	action := "DeleteDBCluster"
	request := map[string]interface{}{
		"DBClusterId": d.Id(),
		"RegionId":    client.RegionId,
	}

	// ACS.Cluster.InvalidState and ACS.Cluster.InvalidWorkerState are
	// returned while the cluster is in a transitional state that does not
	// support deletion yet — observed on a Running cluster right after a
	// product_form conversion (InvalidState) and on a cluster with worker
	// nodes still in a transitional state (InvalidWorkerState, rejected
	// repeatedly for ~13 minutes before the delete succeeded).
	// ACS.Cluster.ElasticPlanJobsExists is the contract-declared in-progress
	// conflict while storage elastic plan jobs are still running. All three
	// are retried within the delete timeout via the write policy's extra
	// codes, the same way the standard alicloud_adb_db_cluster delete
	// retries on IncorrectDBInstanceState.
	policy := helper.DefaultWritePolicy().WithExtraCodes("ACS.Cluster.InvalidState", "ACS.Cluster.InvalidWorkerState", "ACS.Cluster.ElasticPlanJobsExists")
	policy.ExtraRetryable = nil
	policy = adbDbClusterLakeVersionBoundedWritePolicy(policy, "ACS.Cluster.InvalidState", "ACS.Cluster.InvalidWorkerState", "ACS.Cluster.ElasticPlanJobsExists")
	_, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), policy, func() (map[string]interface{}, error) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		response, err := client.RpcPost("adb", "2021-12-01", action, nil, request, false)
		logs.AddDebug(action, response, request)
		if err != nil {
			return nil, err
		}
		return response, nil
	})

	// If DeleteDBCluster returned an error, check for NotFound before
	// running WaitForState. InvalidDBClusterId.NotFound means the cluster
	// is already gone — return nil promptly without a meaningless wait.
	// InvalidDBCluster.NotFound is preserved for backward compatibility.
	// Other errors (permission, throttling, etc.) are propagated
	// transparently without an unnecessary state wait.
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBCluster.NotFound", "InvalidDBClusterId.NotFound"}) {
			return nil
		}
		// A bare 404 is not proof the cluster is gone: endpoint-, route- or
		// billing-layer 404s (e.g. BillingRouteMissing, observed on a still
		// Running cluster) also satisfy errs.NotFoundError. Confirm through
		// Describe first and converge to a successful destroy only when the
		// cluster is verifiably absent; otherwise the original error
		// propagates so a still-alive cluster is never silently dropped
		// from the state.
		if errs.NotFoundError(err) {
			adbService := AdbService{client}
			if _, describeErr := adbService.DescribeAdbDbClusterLakeVersion(d.Id()); describeErr != nil && errs.NotFoundError(describeErr) {
				return nil
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		if _, prepaid := ctx.Deadline(); prepaid && ctx.Err() != nil {
			return errs.WrapErrorf(err, "failed to delete the cluster within the delete budget after converting it to 'PayAsYouGo' (%v); please run 'terraform destroy' again", ctx.Err())
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	// DeleteDBCluster succeeded; wait for the cluster to be fully deleted.
	adbService := AdbService{client}
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, adbService.AdbDbClusterLakeVersionStateRefreshFunc(d, []string{}))
	if _, prepaid := ctx.Deadline(); prepaid {
		// Only the force-delete path uses the remaining delete budget, avoiding the legacy five-minute initial delay exhausting the default budget.
		stateConf.Timeout = d.Timeout(schema.TimeoutDelete)
		stateConf.Delay = 5 * time.Second
	}
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}

// transformAdbDbClusterLakeVersionPayTypeForDelete converts a 'Subscription' cluster
// to 'PayAsYouGo' so that the subsequent DeleteDBCluster can actually release it.
func transformAdbDbClusterLakeVersionPayTypeForDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	adbService := AdbService{client}
	action := "ModifyDBClusterPayType"
	// UsedTime and Period are only required when converting to the prepaid billing
	// method; they must not be sent when converting back to PayAsYouGo.
	request := map[string]interface{}{
		"RegionId":    client.RegionId,
		"DbClusterId": d.Id(),
		"PayType":     convertAdbDbClusterLakeVersionPaymentTypeRequest("PayAsYouGo"),
	}
	// ModifyPayTypeFailed ("Failed to modify order type") is returned while the
	// subscription order of a freshly created cluster has not settled yet: the
	// conversion of a ~7-minute-old order was rejected with that code while the same request
	// succeeded on the same cluster at ~39 minutes of age. Retrying within the
	// delete budget rides out the settle window instead of failing the destroy.
	// OperationDenied.OrderProcessing is the sibling transient code the standard
	// alicloud_adb_db_cluster pay-type modification already retries on.
	policy := helper.DefaultWritePolicy().WithExtraCodes("OperationDenied.DBClusterStatus", "OperationDenied.OrderProcessing", "ModifyPayTypeFailed")
	policy.ExtraRetryable = nil
	policy = adbDbClusterLakeVersionBoundedWritePolicy(policy, "OperationDenied.DBClusterStatus", "OperationDenied.OrderProcessing", "ModifyPayTypeFailed")
	// When the delete budget expires mid-retry, RetryWithPolicy surfaces the
	// bare context deadline. Surface the last observed rejection instead so
	// the destroy failure still tells the user why the conversion never
	// succeeded (e.g. ModifyPayTypeFailed on an unsettled order). The retry
	// closure runs on its own goroutine inside helper.RetryWithPolicy, and
	// when the budget expires mid-RPC that goroutine is abandoned without a
	// happens-before edge to this function's read — the store and the load
	// below must therefore be synchronized.
	var lastConversionErr atomic.Pointer[error]
	_, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), policy, func() (map[string]interface{}, error) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		response, err := client.RpcPost("adb", "2019-03-15", action, nil, request, false)
		if err != nil {
			lastConversionErr.Store(&err)
			return nil, err
		}
		logs.AddDebug(action, response, request)
		return response, nil
	})
	if err != nil {
		if ctx.Err() != nil {
			if last := lastConversionErr.Load(); last != nil {
				err = *last
			}
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	refreshForDelete := func(field string) retry.StateRefreshFunc {
		return func() (interface{}, string, error) {
			if ctx.Err() != nil {
				return nil, "", ctx.Err()
			}
			object, err := adbService.DescribeAdbDbClusterLakeVersion(d.Id())
			if err != nil {
				return nil, "", errs.WrapError(err)
			}
			return object, fmt.Sprint(object[field]), nil
		}
	}
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutDelete), 5*time.Second, refreshForDelete("DBClusterStatus"))
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	// The billing method conversion is order-driven: the Describe API may keep reporting
	// the previous PayType until the conversion order takes effect, so wait until it
	// actually flips to Postpaid before deleting the cluster.
	payTypeConf := helper.BuildStateConf([]string{}, []string{"Postpaid"}, d.Timeout(schema.TimeoutDelete), 30*time.Second, refreshForDelete("PayType"))
	if _, err := payTypeConf.WaitForStateContext(ctx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func convertAdbDbClusterLakeVersionPaymentTypeRequest(source interface{}) interface{} {
	switch source {
	case "PayAsYouGo":
		return "Postpaid"
	case "Subscription":
		return "Prepaid"
	}

	return source
}

func convertAdbDbClusterLakeVersionPaymentTypeResponse(source interface{}) interface{} {
	switch source {
	case "Postpaid":
		return "PayAsYouGo"
	case "Prepaid":
		return "Subscription"
	}

	return source
}
