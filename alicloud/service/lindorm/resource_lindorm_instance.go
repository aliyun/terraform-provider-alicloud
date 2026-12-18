package lindorm

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bssopenapi"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceLindormInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceLindormInstanceCreate,
		Read:   resourceLindormInstanceRead,
		Update: resourceLindormInstanceUpdate,
		Delete: resourceLindormInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(90 * time.Minute),
			Update: schema.DefaultTimeout(180 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, v interface{}) error {
			// Plan-time mirror of the update-time guard: reject a subscription
			// instance that turns on auto renewal without a period before any
			// mutating call runs. A dynamic period that references another
			// resource's output is unknown at plan time (diff.Get then reads
			// the zero value), so the empty check only runs once the value is
			// known; the apply path keeps the guard unchanged.
			if diff.Get("payment_type").(string) == "Subscription" && strings.EqualFold(diff.Get("auto_renew").(string), "true") && diff.NewValueKnown("auto_renew_period") && diff.Get("auto_renew_period").(string) == "" {
				return fmt.Errorf("\"auto_renew_period\": required field is not set when auto_renew is true")
			}
			return nil
		},
		Schema: map[string]*schema.Schema{
			"vswitch_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"disk_category": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"cloud_efficiency", "cloud_ssd", "cloud_essd", "cloud_essd_pl0", "capacity_cloud_storage", "local_ssd_pro", "local_hdd_pro"}, false),
			},
			"payment_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"PayAsYouGo", "Subscription"}, false),
			},
			"cold_storage": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.Any(validators.IntInSlice([]int{0}), validators.IntBetween(800, 1000000)),
			},
			"core_spec": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"deletion_proection": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"duration": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("payment_type").(string) != "Subscription"
				},
			},
			"file_engine_node_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.Any(validators.IntInSlice([]int{0}), validators.IntAtLeast(2)),
			},
			"file_engine_specification": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"lindorm.c.xlarge"}, false),
			},
			"instance_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"instance_storage": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"ip_white_list": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"lts_node_count": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"lts_node_specification": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"lindorm.g.xlarge", "lindorm.g.2xlarge"}, false),
			},
			"pricing_cycle": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Month", "Year"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("payment_type").(string) != "Subscription"
				},
			},
			"search_engine_node_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(0, 60),
			},
			"search_engine_specification": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"lindorm.g.xlarge", "lindorm.g.2xlarge", "lindorm.g.4xlarge", "lindorm.g.8xlarge"}, false),
			},
			"table_engine_node_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(0, 400),
			},
			"table_engine_specification": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"time_series_engine_node_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(0, 32),
			},
			"time_serires_engine_specification": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"time_series_engine_specification"},
				Deprecated:    "Field `time_serires_engine_specification` has been deprecated from provider version 1.182.0. New field `time_series_engine_specification` instead.",
			},
			"time_series_engine_specification": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"time_serires_engine_specification"},
			},
			"stream_engine_node_count": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"stream_engine_specification": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"log_num": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.Any(validators.IntInSlice([]int{0}), validators.IntBetween(4, 400)),
			},
			"log_single_storage": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.Any(validators.IntInSlice([]int{0}), validators.IntBetween(400, 64000)),
			},
			"arbiter_zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"multi_zone_combination": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"ap-southeast-5abc-aliyun", "cn-hangzhou-ehi-aliyun", "cn-beijing-acd-aliyun", "ap-southeast-1-abc-aliyun", "cn-zhangjiakou-abc-aliyun", "cn-shanghai-efg-aliyun", "cn-shanghai-abd-aliyun", "cn-hangzhou-bef-aliyun", "cn-hangzhou-bce-aliyun", "cn-beijing-fgh-aliyun", "cn-shenzhen-abc-aliyun"}, false),
			},
			"arbiter_vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"standby_zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"log_spec": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"lindorm.sn1.large", "lindorm.sn1.2xlarge"}, false),
			},
			"log_disk_category": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"cloud_efficiency", "cloud_ssd"}, false),
			},
			"core_single_storage": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.Any(validators.IntInSlice([]int{0}), validators.IntBetween(400, 64000)),
			},
			"standby_vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"arch_version": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"1.0", "2.0"}, false),
			},
			"primary_vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"primary_zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"tags": tags.TagsSchema(),
			"service_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"enabled_file_engine": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"enabled_time_serires_engine": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"enabled_table_engine": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"enabled_search_engine": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"enabled_lts_engine": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"enabled_stream_engine": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"auto_renew": {
				Type:     schema.TypeString,
				Optional: true,
				// No plan-time ValidateFunc on purpose: the base schema accepted
				// any string here, so enumerating values would narrow the plan
				// acceptance domain for legacy configurations (R-COMPAT-01).
				// The runtime decides the renewal semantics: "true"/"false"
				// (case-insensitive) enable or disable renewal, an unset value
				// is skipped by the update path, and any other non-empty value
				// is rejected as an ambiguous renewal intent instead of being
				// silently treated as manual renewal.
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("payment_type").(string) != "Subscription"
				},
			},
			"auto_renew_period": {
				Type:     schema.TypeString,
				Optional: true,
				// No plan-time ValidateFunc on purpose: the base schema accepted
				// the documented 1-12 month range without validation, so
				// enumerating the BSS values here would narrow the plan
				// acceptance domain for legacy configurations (R-COMPAT-01),
				// and the DiffSuppress above only hides the pay-as-you-go diff
				// without stopping schema validation. The BSS {1,2,3,6,12}
				// domain is enforced where the value actually takes effect:
				// the SetRenewal call in the update path.
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("payment_type").(string) != "Subscription"
				},
			},
		},
	}
}

func resourceLindormInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreateLindormInstance"
	request := make(map[string]interface{})
	var err error
	if v, ok := d.GetOk("cold_storage"); ok {
		request["ColdStorage"] = v
	}
	request["DiskCategory"] = d.Get("disk_category")
	if v, ok := d.GetOk("duration"); ok {
		request["Duration"] = v
	}
	if v, ok := d.GetOk("file_engine_node_count"); ok {
		request["FilestoreNum"] = v
	}
	if v, ok := d.GetOk("file_engine_specification"); ok {
		request["FilestoreSpec"] = v
	}
	if v, ok := d.GetOk("instance_name"); ok {
		request["InstanceAlias"] = v
	}
	if v, ok := d.GetOk("instance_storage"); ok {
		request["InstanceStorage"] = v
	}
	request["PayType"] = convertLindormInstancePaymentTypeRequest(d.Get("payment_type").(string))
	if v, ok := d.GetOk("pricing_cycle"); ok {
		request["PricingCycle"] = v
	}
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("search_engine_node_count"); ok {
		request["SolrNum"] = v
	}
	if v, ok := d.GetOk("search_engine_specification"); ok {
		request["SolrSpec"] = v
	}
	if v, ok := d.GetOk("table_engine_node_count"); ok {
		request["LindormNum"] = v
	}
	if v, ok := d.GetOk("table_engine_specification"); ok {
		request["LindormSpec"] = v
	}
	if v, ok := d.GetOk("time_series_engine_node_count"); ok {
		request["TsdbNum"] = v
	}
	if v, ok := d.GetOk("time_serires_engine_specification"); ok {
		request["TsdbSpec"] = v
	} else if v, ok := d.GetOk("time_series_engine_specification"); ok {
		request["TsdbSpec"] = v
	}

	if v, ok := d.GetOkExists("stream_engine_node_count"); ok {
		request["StreamNum"] = v
	}

	if v, ok := d.GetOk("stream_engine_specification"); ok {
		request["StreamSpec"] = v
	}

	if v, ok := d.GetOk("zone_id"); ok {
		request["ZoneId"] = v
	}

	if v, ok := d.GetOk("vpc_id"); ok {
		request["VPCId"] = v
	}

	if v, ok := d.GetOk("vswitch_id"); ok {
		request["VSwitchId"] = v
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v, ok := d.GetOk("core_spec"); ok {
		request["CoreSpec"] = v
	}

	if v, ok := d.GetOk("log_num"); ok {
		request["LogNum"] = v
	}

	if v, ok := d.GetOk("log_single_storage"); ok {
		request["LogSingleStorage"] = v
	}

	if v, ok := d.GetOk("arbiter_zone_id"); ok {
		request["ArbiterZoneId"] = v
	}

	if v, ok := d.GetOk("multi_zone_combination"); ok {
		request["MultiZoneCombination"] = v
	}

	if v, ok := d.GetOk("arbiter_vswitch_id"); ok {
		request["ArbiterVSwitchId"] = v
	}

	if v, ok := d.GetOk("standby_zone_id"); ok {
		request["StandbyZoneId"] = v
	}

	if v, ok := d.GetOk("log_spec"); ok {
		request["LogSpec"] = v
	}

	if v, ok := d.GetOk("log_disk_category"); ok {
		request["LogDiskCategory"] = v
	}

	if v, ok := d.GetOk("core_single_storage"); ok {
		request["CoreSingleStorage"] = v
	}

	if v, ok := d.GetOk("standby_vswitch_id"); ok {
		request["StandbyVSwitchId"] = v
	}

	if v, ok := d.GetOk("primary_zone_id"); ok {
		request["PrimaryZoneId"] = v
	}

	if v, ok := d.GetOk("primary_vswitch_id"); ok {
		request["PrimaryVSwitchId"] = v
	}

	if v, ok := d.GetOk("arch_version"); ok {
		request["ArchVersion"] = v
	}

	if v, ok := d.GetOk("auto_renew"); ok {
		// Normalize case variants so the API always receives a canonical
		// boolean string, and reject ambiguous values upfront: the renewal
		// intent must be an explicit "true"/"false" (case-insensitive).
		if _, err := lindormRenewalStatus(v.(string)); err != nil {
			return errs.WrapError(err)
		}
		request["AutoRenewal"] = strings.ToLower(v.(string))
	}

	if v, ok := d.GetOk("auto_renew_period"); ok {
		request["AutoRenewDuration"] = v
	}

	// A period that is unknown at plan time (a dynamic reference to another
	// resource's output) resolves at apply: validating the resolved renewal
	// intent before the CreateLindormInstance RPC keeps a missing period from
	// failing only after the instance is created. The tail update cannot
	// recover that case either - a subscription instance stays behind the
	// failed apply because Delete only removes it from state.
	if d.Get("payment_type").(string) == "Subscription" && strings.EqualFold(d.Get("auto_renew").(string), "true") && d.Get("auto_renew_period").(string) == "" {
		return errs.WrapError(fmt.Errorf("auto_renew_period is required when auto_renew is true"))
	}

	if (request["ZoneId"] == nil || request["VpcId"] == nil) && request["VSwitchId"] != nil {
		lindormService := NewService(client)
		vsw, err := lindormService.describeVSwitchAttributes(request["VSwitchId"].(string))
		if err != nil {
			return errs.WrapError(err)
		}
		if v, ok := request["VPCId"].(string); !ok || v == "" {
			request["VPCId"] = vsw["VpcId"]
		}
		if v, ok := request["ZoneId"].(string); !ok || v == "" {
			request["ZoneId"] = vsw["ZoneId"]
		}
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("hitsdb", "2020-06-15", action, nil, request, false)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_lindorm_instance", action, errs.AlibabaCloudSdkGoERROR)
	}
	d.SetId(fmt.Sprint(response["InstanceId"]))
	lindormService := NewService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"ACTIVATION"}, d.Timeout(schema.TimeoutCreate), 1*time.Minute, lindormService.LindormInstanceStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceLindormInstanceUpdate(d, meta)
}

func resourceLindormInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	lindormService := NewService(client)
	object, err := lindormService.DescribeLindormInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_lindorm_instance lindormService.DescribeLindormInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if v, ok := object["ColdStorage"]; ok {
		cold_storageVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("cold_storage", cold_storageVal)
	}

	d.Set("deletion_proection", object["DeletionProtection"])
	d.Set("disk_category", object["DiskCategory"])
	d.Set("instance_name", object["InstanceAlias"])
	d.Set("payment_type", convertLindormInstancePaymentTypeResponse(object["PayType"]))
	d.Set("status", object["InstanceStatus"])
	d.Set("vswitch_id", object["VswitchId"])
	d.Set("zone_id", object["ZoneId"])
	d.Set("primary_zone_id", object["PrimaryZoneId"])
	d.Set("primary_vswitch_id", object["PrimaryVSwitchId"])
	d.Set("resource_group_id", object["ResourceGroupId"])
	d.Set("vpc_id", object["VpcId"])

	//if object["ServiceType"] == "lindorm_multizone" {
	d.Set("log_num", object["LogNum"])
	d.Set("log_single_storage", object["LogSingleStorage"])
	d.Set("arbiter_zone_id", object["ArbiterZoneId"])
	d.Set("multi_zone_combination", object["MultiZoneCombination"])
	d.Set("arbiter_vswitch_id", object["ArbiterVSwitchId"])
	d.Set("standby_zone_id", object["StandbyZoneId"])
	d.Set("arbiter_vswitch_id", object["ArbiterVSwitchId"])
	d.Set("log_spec", object["LogSpec"])
	d.Set("log_disk_category", object["LogDiskCategory"])
	d.Set("standby_vswitch_id", object["StandbyVSwitchId"])
	//}
	d.Set("arch_version", object["ArchVersion"])
	d.Set("core_spec", object["CoreSpec"])
	//}

	//if object["DiskCategory"] != "local_ssd_pro" && object["DiskCategory"] != "local_hdd_pro" {
	d.Set("core_single_storage", object["CoreSingleStorage"])
	d.Set("instance_storage", object["InstanceStorage"])
	//}

	engineType, engineTypeErr := convert.FormatInt(object["EngineType"])
	if engineTypeErr != nil {
		return engineTypeErr
	}
	d.Set("enabled_file_engine", engineType&0x08 == 8)
	d.Set("enabled_time_serires_engine", engineType&0x02 == 2)
	d.Set("enabled_table_engine", engineType&0x04 == 4)
	d.Set("enabled_search_engine", engineType&0x01 == 1)
	d.Set("enabled_lts_engine", object["EnableBDS"])
	d.Set("enabled_stream_engine", object["EnableStream"])

	ipWhite, err := lindormService.GetInstanceIpWhiteList(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("ip_white_list", ipWhite)
	getLindormInstanceEngineInfoObject, err := lindormService.GetLindormInstanceEngineInfo(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	if v, ok := getLindormInstanceEngineInfoObject["FileEngineNodeCount"]; ok {
		file_engine_node_countVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("file_engine_node_count", file_engine_node_countVal)
	}
	d.Set("file_engine_specification", getLindormInstanceEngineInfoObject["FileEngineSpecification"])
	if v, ok := getLindormInstanceEngineInfoObject["LtsNodeCount"]; ok {
		lts_node_countVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("lts_node_count", lts_node_countVal)
	}
	d.Set("lts_node_specification", getLindormInstanceEngineInfoObject["LtsNodeSpecification"])

	if v, ok := getLindormInstanceEngineInfoObject["SearchEngineNodeCount"]; ok {
		search_engine_node_countVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("search_engine_node_count", search_engine_node_countVal)
	}
	d.Set("search_engine_specification", getLindormInstanceEngineInfoObject["SearchEngineSpecification"])
	if v, ok := getLindormInstanceEngineInfoObject["TableEngineNodeCount"]; ok {
		table_engine_node_countVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("table_engine_node_count", table_engine_node_countVal)
	}
	d.Set("table_engine_specification", getLindormInstanceEngineInfoObject["TableEngineSpecification"])
	if v, ok := getLindormInstanceEngineInfoObject["TimeSeriesNodeCount"]; ok {
		time_series_engine_node_countVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("time_series_engine_node_count", time_series_engine_node_countVal)
	}
	d.Set("time_serires_engine_specification", getLindormInstanceEngineInfoObject["TimeSeriesSpecification"])
	d.Set("time_series_engine_specification", getLindormInstanceEngineInfoObject["TimeSeriesSpecification"])

	if v, ok := getLindormInstanceEngineInfoObject["StreamNodeCount"]; ok {
		stream_engine_node_countVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("stream_engine_node_count", stream_engine_node_countVal)
	}
	d.Set("stream_engine_specification", getLindormInstanceEngineInfoObject["StreamSpecification"])

	listTagResourcesObject, err := lindormService.ListTagResources(d.Id(), "INSTANCE")
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("tags", tags.TagsToMap(listTagResourcesObject))
	d.Set("service_type", object["ServiceType"])

	return nil
}

func resourceLindormInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	lindormService := NewService(client)
	var response map[string]interface{}
	var err error
	d.Partial(true)

	// Renewal configuration is validated before any mutating call, so a
	// missing period does not leave an already upgraded instance behind a
	// failed apply.
	if d.Get("payment_type").(string) == "Subscription" && strings.EqualFold(d.Get("auto_renew").(string), "true") && d.Get("auto_renew_period").(string) == "" {
		return errs.WrapError(fmt.Errorf("auto_renew_period is required when auto_renew is true"))
	}
	// The full renewal validation also runs before the first write (tags,
	// attribute or spec upgrade): an ambiguous auto_renew value or a legacy
	// non-BSS period must fail the apply before it can spend money on an
	// upgrade.
	if err := validateLindormRenewalUpdate(d); err != nil {
		return errs.WrapError(err)
	}

	if d.HasChange("tags") {
		if err := lindormService.SetResourceTags(d, "INSTANCE"); err != nil {
			return errs.WrapError(err)
		}
	}
	update := false
	request := map[string]interface{}{
		"InstanceId": d.Id(),
	}
	if d.HasChange("ip_white_list") {
		update = true
		if v, ok := d.GetOk("ip_white_list"); ok && v != nil {
			request["SecurityIpList"] = convert.ConvertListToCommaSeparate(v.(*schema.Set).List())
		}
	}
	if update {
		action := "UpdateInstanceIpWhiteList"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("hitsdb", "2020-06-15", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"Instance.IsNotValid"}) || helper.NeedRetry(err) {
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
	updateLindormInstanceAttributeReq := map[string]interface{}{
		"InstanceId": d.Id(),
	}
	if d.HasChange("instance_name") && !d.IsNewResource() {
		update = true
		if v, ok := d.GetOk("instance_name"); ok {
			updateLindormInstanceAttributeReq["InstanceAlias"] = v
		}
	}
	if d.HasChange("deletion_proection") {
		update = true
		if v, ok := d.GetOkExists("deletion_proection"); ok {
			updateLindormInstanceAttributeReq["DeletionProtection"] = v
		}
	}
	if update {
		action := "UpdateLindormInstanceAttribute"

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("hitsdb", "2020-06-15", action, nil, updateLindormInstanceAttributeReq, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"Instance.IsNotValid"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, updateLindormInstanceAttributeReq)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	update = false
	upgradeLindormLogReq := map[string]interface{}{}

	if !d.IsNewResource() && d.HasChange("log_single_storage") {
		update = true
		upgradeLindormLogReq["UpgradeType"] = "upgrade-disk-size"
		upgradeLindormLogReq["LogSingleStorage"] = d.Get("log_single_storage")
	}

	if !d.IsNewResource() && d.HasChange("log_spec") {
		update = true
		upgradeLindormLogReq["UpgradeType"] = "upgrade-lindorm-engine"
		upgradeLindormLogReq["LogSpec"] = d.Get("log_spec")
	}
	if !d.IsNewResource() && d.HasChange("core_single_storage") {
		update = true
		upgradeLindormLogReq["UpgradeType"] = "upgrade-disk-size"
		upgradeLindormLogReq["CoreSingleStorage"] = d.Get("core_single_storage")
	}
	if update {
		err := upgradeLindormInstance(d, meta, upgradeLindormLogReq)
		if err != nil {
			return errs.WrapError(err)
		}
	}

	update = false
	upgradeLindormInstanceColdStorageReq := map[string]interface{}{
		"UpgradeType": "upgrade-cold-storage",
	}
	if d.HasChange("cold_storage") && !d.IsNewResource() {
		update = true
		if v, ok := d.GetOk("cold_storage"); ok {
			upgradeLindormInstanceColdStorageReq["ColdStorage"] = v
		}
	}
	if update {
		err := upgradeLindormInstance(d, meta, upgradeLindormInstanceColdStorageReq)
		if err != nil {
			return errs.WrapError(err)
		}
	}

	update = false
	upgradeLindormInstanceFilestoreNumReq := map[string]interface{}{
		"UpgradeType": "upgrade-file-core-num",
	}
	if d.HasChange("file_engine_node_count") && !d.IsNewResource() {
		update = true
		// Zero is inside the accepted validation domain (single-zone
		// instances report no file engine), so the value is read with Get
		// instead of GetOk: GetOk swallows an explicit zero and would issue
		// upgrade-file-core-num without FilestoreNum.
		upgradeLindormInstanceFilestoreNumReq["FilestoreNum"] = d.Get("file_engine_node_count")
	}
	if update {
		if v, ok := d.GetOk("instance_storage"); ok {
			upgradeLindormInstanceFilestoreNumReq["ClusterStorage"] = v
		}
		err := upgradeLindormInstance(d, meta, upgradeLindormInstanceFilestoreNumReq)
		if err != nil {
			return errs.WrapError(err)
		}
	}

	update = false
	upgradeLindormInstanceFilestoreSpecReq := map[string]interface{}{
		"UpgradeType": "upgrade-file-engine",
	}
	if d.HasChange("file_engine_specification") && !d.IsNewResource() {
		update = true
		if v, ok := d.GetOk("file_engine_specification"); ok {
			upgradeLindormInstanceFilestoreSpecReq["FilestoreSpec"] = v
		}
	}
	if update {
		if v, ok := d.GetOk("instance_storage"); ok {
			upgradeLindormInstanceFilestoreNumReq["ClusterStorage"] = v
		}
		err := upgradeLindormInstance(d, meta, upgradeLindormInstanceFilestoreSpecReq)
		if err != nil {
			return errs.WrapError(err)
		}
	}

	if (d.HasChange("search_engine_node_count") || d.HasChange("search_engine_specification")) && !d.IsNewResource() {
		newSolrSpec := d.Get("search_engine_specification")
		newSolrNum := d.Get("search_engine_node_count")
		enabled := d.Get("enabled_search_engine").(bool)
		currentInstanceStorage, currentInstanceStorageErr := convert.FormatInt(d.Get("instance_storage"))
		if currentInstanceStorageErr != nil {
			return currentInstanceStorageErr
		}
		if !enabled {
			upgradeLindormInstanceSearchReq := map[string]interface{}{}
			upgradeLindormInstanceSearchReq["UpgradeType"] = "open-search-engine"
			upgradeLindormInstanceSearchReq["SolrSpec"] = newSolrSpec
			upgradeLindormInstanceSearchReq["SolrNum"] = newSolrNum
			upgradeLindormInstanceSearchReq["ClusterStorage"] = currentInstanceStorage
			err := upgradeLindormInstance(d, meta, upgradeLindormInstanceSearchReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

		if enabled && d.HasChange("search_engine_specification") {
			upgradeLindormInstanceSearchReq := map[string]interface{}{}
			upgradeLindormInstanceSearchReq["UpgradeType"] = "upgrade-search-engine"
			upgradeLindormInstanceSearchReq["SolrSpec"] = newSolrSpec
			upgradeLindormInstanceSearchReq["ClusterStorage"] = currentInstanceStorage
			err := upgradeLindormInstance(d, meta, upgradeLindormInstanceSearchReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

		if enabled && d.HasChange("search_engine_node_count") {
			upgradeLindormInstanceSearchNumReq := map[string]interface{}{}
			upgradeLindormInstanceSearchNumReq["UpgradeType"] = "upgrade-search-core-num"
			upgradeLindormInstanceSearchNumReq["SolrNum"] = newSolrNum
			upgradeLindormInstanceSearchNumReq["ClusterStorage"] = currentInstanceStorage
			err := upgradeLindormInstance(d, meta, upgradeLindormInstanceSearchNumReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

	}

	if (d.HasChange("table_engine_node_count") || d.HasChange("table_engine_specification")) && !d.IsNewResource() {
		newLindormSpec := d.Get("table_engine_specification")
		newLindormNum := d.Get("table_engine_node_count")
		enabled := d.Get("enabled_table_engine").(bool)
		currentInstanceStorage, currentInstanceStorageErr := convert.FormatInt(d.Get("instance_storage"))
		if currentInstanceStorageErr != nil {
			return currentInstanceStorageErr
		}
		if !enabled {
			upgradeLindormInstanceTableReq := map[string]interface{}{}
			upgradeLindormInstanceTableReq["UpgradeType"] = "open-lindorm-engine"
			upgradeLindormInstanceTableReq["LindormSpec"] = newLindormSpec
			upgradeLindormInstanceTableReq["LindormNum"] = newLindormNum
			upgradeLindormInstanceTableReq["ClusterStorage"] = currentInstanceStorage
			err := upgradeLindormInstance(d, meta, upgradeLindormInstanceTableReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

		if enabled && d.HasChange("table_engine_specification") {
			upgradeLindormInstanceTableReq := map[string]interface{}{}
			upgradeLindormInstanceTableReq["UpgradeType"] = "upgrade-lindorm-engine"
			upgradeLindormInstanceTableReq["LindormSpec"] = newLindormSpec
			upgradeLindormInstanceTableReq["ClusterStorage"] = currentInstanceStorage
			err := upgradeLindormInstance(d, meta, upgradeLindormInstanceTableReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

		if enabled && d.HasChange("table_engine_node_count") {
			if !d.IsNewResource() && d.HasChange("log_num") && d.HasChange("table_engine_node_count") {
				upgradeLindormLogNumReq := map[string]interface{}{}
				upgradeLindormLogNumReq["UpgradeType"] = "upgrade-lindorm-core-num"
				upgradeLindormLogNumReq["LogNum"] = d.Get("log_num")
				upgradeLindormLogNumReq["LindormNum"] = d.Get("table_engine_node_count")
				err := upgradeLindormInstance(d, meta, upgradeLindormLogNumReq)
				if err != nil {
					return errs.WrapError(err)
				}
			} else {
				upgradeLindormInstanceTableNumReq := map[string]interface{}{}
				upgradeLindormInstanceTableNumReq["UpgradeType"] = "upgrade-lindorm-core-num"
				upgradeLindormInstanceTableNumReq["LindormNum"] = newLindormNum
				upgradeLindormInstanceTableNumReq["ClusterStorage"] = currentInstanceStorage
				err := upgradeLindormInstance(d, meta, upgradeLindormInstanceTableNumReq)
				if err != nil {
					return errs.WrapError(err)
				}
			}
		}

	}

	if (d.HasChange("time_series_engine_node_count") || d.HasChange("time_serires_engine_specification") || d.HasChange("time_series_engine_specification")) && !d.IsNewResource() {
		var newTsdbSpec interface{}

		if d.HasChange("time_serires_engine_specification") {
			newTsdbSpec = d.Get("time_serires_engine_specification")
		}

		if d.HasChange("time_series_engine_specification") {
			newTsdbSpec = d.Get("time_series_engine_specification")
		}

		newTsdbNum := d.Get("time_series_engine_node_count")
		enabled := d.Get("enabled_time_serires_engine").(bool)
		currentInstanceStorage, currentInstanceStorageErr := convert.FormatInt(d.Get("instance_storage"))
		if currentInstanceStorageErr != nil {
			return currentInstanceStorageErr
		}
		if !enabled {
			upgradeLindormInstanceSearchReq := map[string]interface{}{}
			upgradeLindormInstanceSearchReq["UpgradeType"] = "open-tsdb-engine"
			upgradeLindormInstanceSearchReq["TsdbSpec"] = newTsdbSpec
			upgradeLindormInstanceSearchReq["TsdbNum"] = newTsdbNum
			upgradeLindormInstanceSearchReq["ClusterStorage"] = currentInstanceStorage
			err := upgradeLindormInstance(d, meta, upgradeLindormInstanceSearchReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

		if enabled && (d.HasChange("time_serires_engine_specification") || d.HasChange("time_series_engine_specification")) {
			upgradeLindormInstanceSearchReq := map[string]interface{}{}
			upgradeLindormInstanceSearchReq["UpgradeType"] = "upgrade-tsdb-engine"
			upgradeLindormInstanceSearchReq["TsdbSpec"] = newTsdbSpec
			upgradeLindormInstanceSearchReq["ClusterStorage"] = currentInstanceStorage
			err := upgradeLindormInstance(d, meta, upgradeLindormInstanceSearchReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

		if enabled && d.HasChange("time_series_engine_node_count") {
			upgradeLindormInstanceSearchNumReq := map[string]interface{}{}
			upgradeLindormInstanceSearchNumReq["UpgradeType"] = "upgrade-tsdb-core-num"
			upgradeLindormInstanceSearchNumReq["TsdbNum"] = newTsdbNum
			upgradeLindormInstanceSearchNumReq["ClusterStorage"] = currentInstanceStorage
			err := upgradeLindormInstance(d, meta, upgradeLindormInstanceSearchNumReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

	}

	if d.HasChange("lts_node_count") || d.HasChange("lts_node_specification") {
		newLtsCoreSpec := d.Get("lts_node_specification")
		newLtsCoreNum := d.Get("lts_node_count")
		enabled := d.Get("enabled_lts_engine").(bool)
		currentInstanceStorage, currentInstanceStorageErr := convert.FormatInt(d.Get("instance_storage"))
		if currentInstanceStorageErr != nil {
			return currentInstanceStorageErr
		}
		if !enabled {
			upgradeLindormInstanceLtsReq := map[string]interface{}{}
			upgradeLindormInstanceLtsReq["UpgradeType"] = "open-bds-transfer-only"
			upgradeLindormInstanceLtsReq["LtsCoreSpec"] = newLtsCoreSpec
			upgradeLindormInstanceLtsReq["LtsCoreNum"] = newLtsCoreNum
			upgradeLindormInstanceLtsReq["ClusterStorage"] = currentInstanceStorage
			err := upgradeLindormInstance(d, meta, upgradeLindormInstanceLtsReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

		if enabled && d.HasChange("lts_node_specification") {
			upgradeLindormInstanceLtsReq := map[string]interface{}{}
			upgradeLindormInstanceLtsReq["UpgradeType"] = "upgrade-bds-transfer"
			upgradeLindormInstanceLtsReq["LtsCoreSpec"] = newLtsCoreSpec
			upgradeLindormInstanceLtsReq["ClusterStorage"] = currentInstanceStorage
			err := upgradeLindormInstance(d, meta, upgradeLindormInstanceLtsReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

		if enabled && d.HasChange("lts_node_count") {
			upgradeLindormInstanceLtsNumReq := map[string]interface{}{}
			upgradeLindormInstanceLtsNumReq["UpgradeType"] = "upgrade-bds-core-num"
			upgradeLindormInstanceLtsNumReq["LtsCoreNum"] = newLtsCoreNum
			upgradeLindormInstanceLtsNumReq["ClusterStorage"] = currentInstanceStorage
			err := upgradeLindormInstance(d, meta, upgradeLindormInstanceLtsNumReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

	}

	if (d.HasChange("stream_engine_node_count") || d.HasChange("stream_engine_specification")) && !d.IsNewResource() {
		newStreamCoreNum := d.Get("stream_engine_node_count")
		newStreamCoreSpec := d.Get("stream_engine_specification")
		enabled := d.Get("enabled_stream_engine").(bool)
		currentInstanceStorage, currentInstanceStorageErr := convert.FormatInt(d.Get("instance_storage"))
		if currentInstanceStorageErr != nil {
			return currentInstanceStorageErr
		}

		if !enabled {
			openStreamEngineReq := map[string]interface{}{}
			openStreamEngineReq["UpgradeType"] = "open-stream-engine"
			openStreamEngineReq["StreamNum"] = newStreamCoreNum
			openStreamEngineReq["StreamSpec"] = newStreamCoreSpec
			openStreamEngineReq["ClusterStorage"] = currentInstanceStorage

			err := upgradeLindormInstance(d, meta, openStreamEngineReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

		if enabled && d.HasChange("stream_engine_node_count") {
			upgradeStreamCoreNumReq := map[string]interface{}{}
			upgradeStreamCoreNumReq["UpgradeType"] = "upgrade-stream-core-num"
			upgradeStreamCoreNumReq["StreamNum"] = newStreamCoreNum
			upgradeStreamCoreNumReq["ClusterStorage"] = currentInstanceStorage

			err := upgradeLindormInstance(d, meta, upgradeStreamCoreNumReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

		if enabled && d.HasChange("stream_engine_specification") {
			upgradeStreamEngineReq := map[string]interface{}{}
			upgradeStreamEngineReq["UpgradeType"] = "upgrade-stream-engine"
			upgradeStreamEngineReq["StreamSpec"] = newStreamCoreSpec

			err := upgradeLindormInstance(d, meta, upgradeStreamEngineReq)
			if err != nil {
				return errs.WrapError(err)
			}
		}

	}

	update = false
	upgradeLindormInstanceClusterStorageReq := map[string]interface{}{
		"UpgradeType": "upgrade-disk-size",
	}
	if d.HasChange("instance_storage") && !d.IsNewResource() {
		object, err := lindormService.DescribeLindormInstance(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		currentInstanceStorage := fmt.Sprint(object["InstanceStorage"])
		chanageInstanceStorage := fmt.Sprint(d.Get("instance_storage"))

		if currentInstanceStorage != chanageInstanceStorage {
			update = true
			upgradeLindormInstanceClusterStorageReq["ClusterStorage"] = chanageInstanceStorage
		}
	}
	if update {
		err := upgradeLindormInstance(d, meta, upgradeLindormInstanceClusterStorageReq)
		if err != nil {
			return errs.WrapError(err)
		}
	}

	// Lindorm exposes no native API to change automatic renewal after creation,
	// so renewal changes are applied through the global BSS SetRenewal API. The
	// create path already passes the initial values to CreateLindormInstance.
	if !d.IsNewResource() && d.Get("payment_type").(string) == "Subscription" && (d.HasChange("auto_renew") || d.HasChange("auto_renew_period")) {
		// A legacy state or an imported resource may not carry auto_renew at
		// all. An unset value means the renewal intent is unknown: treating it
		// as manual renewal would silently switch renewal off, so skip the
		// renewal call and only let an explicit "false" disable it.
		if d.Get("auto_renew").(string) == "" {
			log.Printf("[WARN] skip changing the renewal setting of Lindorm instance %s: auto_renew is not set. Set auto_renew to \"false\" to disable automatic renewal", d.Id())
		} else {
			// BSS identifies a subscription by its product type as well as its ID, and
			// Lindorm is sold as several commodity codes, so read the actual billing
			// entry instead of guessing from configuration. The entry may lag behind
			// a create or upgrade, so a read policy with a bounded budget retries
			// the not-yet-visible instance instead of failing the whole update.
			billingService := bssopenapi.NewBssOpenApiService(client)
			// BSS contract marks InternalError and the 400 SystemBusyError of
			// QueryAvailableInstances as transient, but the generic classifier
			// treats a 400 as non-retryable, so retry them explicitly here.
			billingQueryPolicy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
				return errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"InternalError", "SystemBusyError"})
			})
			billing, err := helper.RetryWithPolicy(context.Background(), 5*time.Minute, billingQueryPolicy, func() (map[string]interface{}, error) {
				return billingService.QueryAvailableInstancesWithoutProductType(d.Id(), "", "hitsdb", "hitsdb")
			})
			if err != nil {
				return errs.WrapError(err)
			}
			productType, _ := billing["ProductType"].(string)
			subscriptionType, _ := billing["SubscriptionType"].(string)
			// Renewal only applies to a subscription entry: a PayAsYouGo result
			// means the billing identity does not match the configuration, which
			// must not silently fall through to a renewal request.
			if productType == "" || subscriptionType != "Subscription" {
				return fmt.Errorf("cannot confirm Lindorm billing identity before setting renewal for %s", d.Id())
			}
			renewalRequest := map[string]interface{}{
				"InstanceIDs":      d.Id(),
				"ProductCode":      "hitsdb",
				"ProductType":      productType,
				"SubscriptionType": subscriptionType,
			}
			renewalStatus, err := lindormRenewalStatus(d.Get("auto_renew").(string))
			if err != nil {
				return errs.WrapError(err)
			}
			renewalRequest["RenewalStatus"] = renewalStatus
			if renewalStatus == "AutoRenewal" {
				if v, ok := d.GetOk("auto_renew_period"); ok {
					if err := validateLindormRenewalPeriod(v.(string)); err != nil {
						return errs.WrapError(err)
					}
					renewalRequest["RenewalPeriod"] = v
				} else {
					return errs.WrapError(fmt.Errorf("auto_renew_period is required when auto_renew is true"))
				}
				// The schema exposes no renewal period unit attribute: Lindorm
				// renewal periods are counted in months.
				renewalRequest["RenewalPeriodUnit"] = "M"
			}
			action := "SetRenewal"
			var endpoint string
			// SetRenewal is an idempotent renewal switch, so the default write
			// policy applies. Besides the usual transient errors it retries two
			// BSS-specific delays: a recently created or upgraded instance whose
			// billing entry is not visible yet, and the domestic endpoint
			// rejecting an international instance, which is fixed by switching
			// the endpoint before the next attempt.
			renewalPolicy := helper.DefaultWritePolicy().WithExtraRetryable(func(err error) bool {
				// BSS contract marks InternalError and the 400 SystemBusyError of
				// SetRenewal as transient, but the generic classifier treats a
				// 400 as non-retryable, so retry them explicitly here.
				if errs.IsExpectedErrors(err, []string{"InternalError", "SystemBusyError"}) {
					return true
				}
				if errs.IsExpectedErrors(err, []string{"InvalidParameter"}) && strings.Contains(err.Error(), "without unreleased resources.") {
					return true
				}
				// The endpoint switch is one-shot: once it has moved to the
				// international endpoint a second NotApplicable is a real
				// failure, not a retry trigger.
				if !client.IsInternationalAccount() && endpoint == "" && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
					endpoint = config.BssOpenAPIEndpointInternational
					return true
				}
				return false
			})
			// The renewal switch is a single BSS call: bounding its retry budget
			// independently keeps a stuck billing endpoint from holding the whole
			// 180-minute update timeout.
			response, err = helper.RetryWithPolicy(context.Background(), 10*time.Minute, renewalPolicy, func() (map[string]interface{}, error) {
				return client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, renewalRequest, false, endpoint)
			})
			logs.AddDebug(action, response, renewalRequest)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
	}

	d.Partial(false)

	return resourceLindormInstanceRead(d, meta)
}

func resourceLindormInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	lindormService := NewService(client)
	action := "ReleaseLindormInstance"
	var response map[string]interface{}
	var err error
	object, err := lindormService.DescribeLindormInstance(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if fmt.Sprint(object["PayType"]) == "PREPAY" {
		log.Printf("[WARN] Cannot destroy resource alicloud_lindorm_instance. Terraform will remove this resource from the state file, however resources may remain.")
		return nil
	}

	request := map[string]interface{}{
		"InstanceId": d.Id(),
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), func() *retry.RetryError {
		response, err = client.RpcPost("hitsdb", "2020-06-15", action, nil, request, false)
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
		if errs.IsExpectedErrors(err, []string{"Lindorm.Errorcode.InstanceNotFound", "Instance.IsDeleted"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

// lindormRenewalStatus maps a non-empty auto_renew value to the BSS
// RenewalStatus. Only "true" and "false" (case-insensitive) carry a renewal
// intent: any other value is ambiguous, and silently treating it as manual
// renewal would turn a suspicious input into a billing-side action, so it
// is rejected instead.
func lindormRenewalStatus(autoRenew string) (string, error) {
	switch {
	case strings.EqualFold(autoRenew, "true"):
		return "AutoRenewal", nil
	case strings.EqualFold(autoRenew, "false"):
		return "ManualRenewal", nil
	default:
		return "", fmt.Errorf("\"auto_renew\": only \"true\" or \"false\" take effect, got %q; set auto_renew to \"false\" to disable automatic renewal", autoRenew)
	}
}

// validateLindormRenewalUpdate runs the full renewal validation for the
// update path before any mutating call: it mirrors the gate that guards the
// SetRenewal write, so an ambiguous auto_renew value or a legacy non-BSS
// period fails the apply before a tag or spec change can take effect and
// leave a paid change behind the failed apply. An unset auto_renew keeps the
// skip semantics of the renewal write itself, and the period is only checked
// when renewal is actually enabled, so the legacy plan domain is unchanged.
func validateLindormRenewalUpdate(d *schema.ResourceData) error {
	if d.IsNewResource() || d.Get("payment_type").(string) != "Subscription" {
		return nil
	}
	autoRenew := d.Get("auto_renew").(string)
	if autoRenew == "" || (!d.HasChange("auto_renew") && !d.HasChange("auto_renew_period")) {
		return nil
	}
	renewalStatus, err := lindormRenewalStatus(autoRenew)
	if err != nil {
		return err
	}
	if renewalStatus == "AutoRenewal" {
		if v, ok := d.GetOk("auto_renew_period"); ok {
			if err := validateLindormRenewalPeriod(v.(string)); err != nil {
				return err
			}
		}
	}
	return nil
}

// validateLindormRenewalPeriod enforces the BSS SetRenewal month-count domain
// where the value actually takes effect: the schema deliberately keeps the
// wider legacy plan acceptance domain, so a legacy value outside this set
// fails the apply that first sends it to SetRenewal with an explicit error
// instead of an opaque BSS InvalidParameter.
func validateLindormRenewalPeriod(period string) error {
	for _, p := range []string{"1", "2", "3", "6", "12"} {
		if period == p {
			return nil
		}
	}
	return fmt.Errorf("\"auto_renew_period\": only 1, 2, 3, 6 or 12 months support automatic renewal, got %q", period)
}

func convertLindormInstancePaymentTypeRequest(source interface{}) interface{} {
	switch source {
	case "PayAsYouGo":
		return "POSTPAY"
	case "Subscription":
		return "PREPAY"
	}
	return source
}

func convertLindormInstancePaymentTypeResponse(source interface{}) interface{} {
	switch source {
	case "POSTPAY":
		return "PayAsYouGo"
	case "PREPAY":
		return "Subscription"
	}
	return source
}

func upgradeLindormInstance(d *schema.ResourceData, meta interface{}, request map[string]interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	var err error
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ZoneId"] = d.Get("zone_id")

	action := "UpgradeLindormInstance"
	wait := helper.IncrementalWait(3*time.Second, 30*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
		response, err = client.RpcPost("hitsdb", "2020-06-15", action, nil, request, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"Instance.NotActive", "OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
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

	lindormService := NewService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"ACTIVATION"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, lindormService.LindormInstanceStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
