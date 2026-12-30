package ecs

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/denverdino/aliyungo/common"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudInstanceCreate,
		Read:   resourceAliCloudInstanceRead,
		Update: resourceAliCloudInstanceUpdate,
		Delete: resourceAliCloudInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(20 * time.Minute),
		},
		CustomizeDiff: resourceAliCloudInstanceCustomizeDiff,
		Schema: map[string]*schema.Schema{
			"availability_zone": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"image_id": {
				Type:         schema.TypeString,
				AtLeastOneOf: []string{"image_id", "launch_template_id", "launch_template_name"},
				Optional:     true,
				Computed:     true,
			},
			"instance_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile(`^ecs\..*`), "prefix must be 'ecs.'"),
				AtLeastOneOf: []string{"instance_type", "launch_template_id", "launch_template_name"},
				Computed:     true,
			},
			"credit_specification": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				// CreditSpecification is only supported by burstable instance families (e.g. t5, t6).
				// The ECS API returns an empty value for other instances and ModifyInstanceAttribute
				// would fail with `Credit.NotFound`, so suppress the diff when the existing instance
				// has no credit specification in its state (e.g. after importing).
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Id() != "" && old == ""
				},
				ValidateFunc: validators.StringInSlice([]string{
					string(CreditSpecificationStandard),
					string(CreditSpecificationUnlimited),
				}, false),
			},
			"network_interface_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"security_groups": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				MaxItems: 51,
			},
			"instance_name": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringLenBetween(2, 128),
				Computed:     true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"description": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringLenBetween(2, 256),
				Computed:     true,
			},
			"internet_charge_type": {
				Type:             schema.TypeString,
				Optional:         true,
				ValidateFunc:     validators.StringInSlice([]string{"PayByBandwidth", "PayByTraffic"}, false),
				DiffSuppressFunc: ecsInternetDiffSuppressFunc,
				Computed:         true,
			},
			"internet_max_bandwidth_out": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"host_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"kms_encrypted_password": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: kmsDiffSuppressFunc,
			},
			"kms_encryption_context": {
				Type:     schema.TypeMap,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("kms_encrypted_password") == ""
				},
				Elem: schema.TypeString,
			},
			"password_inherit": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"is_outdated": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"system_disk_category": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"all", "cloud", "ephemeral_ssd", "cloud_essd", "cloud_efficiency", "cloud_ssd", "local_disk", "cloud_auto", "cloud_essd_entry", "cloud_essd_xc0", "cloud_essd_xc1"}, false),
			},
			"system_disk_name": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringLenBetween(2, 128),
			},
			"system_disk_description": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringLenBetween(2, 256),
			},
			"system_disk_size": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"system_disk_performance_level": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: ecsSystemDiskPerformanceLevelSuppressFunc,
				ValidateFunc:     validators.StringInSlice([]string{"PL0", "PL1", "PL2", "PL3"}, false),
			},
			"system_disk_auto_snapshot_policy_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"system_disk_storage_cluster_id": {
				Type:     schema.TypeString,
				ForceNew: true,
				Optional: true,
			},
			"system_disk_encrypted": {
				Type:     schema.TypeBool,
				ForceNew: true,
				Optional: true,
				Computed: true,
			},
			"system_disk_kms_key_id": {
				Type:     schema.TypeString,
				ForceNew: true,
				Optional: true,
				Computed: true,
			},
			"system_disk_encrypt_algorithm": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"system_disk_provisioned_iops": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"system_disk_bursting_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"system_disk_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"network_interface_traffic_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Standard", "HighPerformance"}, false),
			},
			"network_card_index": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"queue_pair_number": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"source_dest_check": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"data_disks": {
				Type:     schema.TypeList,
				Optional: true,
				MinItems: 1,
				MaxItems: 16,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							ValidateFunc: validators.StringLenBetween(2, 128),
						},
						"size": {
							Type:     schema.TypeInt,
							Required: true,
							ForceNew: true,
						},
						"category": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"all", "cloud", "ephemeral_ssd", "cloud_essd", "cloud_efficiency", "cloud_ssd", "local_disk", "cloud_auto", "cloud_essd_entry", "cloud_essd_xc0", "cloud_essd_xc1", "cloud_regional_disk_auto", "elastic_ephemeral_disk_standard", "elastic_ephemeral_disk_premium"}, false),
							Default:      DiskCloudEfficiency,
							ForceNew:     true,
						},
						"encrypted": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  false,
							ForceNew: true,
						},
						"kms_key_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"snapshot_id": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"auto_snapshot_policy_id": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"delete_with_instance": {
							Type:     schema.TypeBool,
							Optional: true,
							ForceNew: true,
							Default:  true,
						},
						"description": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							ValidateFunc: validators.StringLenBetween(2, 256),
						},
						"performance_level": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"PL0", "PL1", "PL2", "PL3"}, false),
						},
						"device": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"provisioned_iops": {
							Type:     schema.TypeInt,
							Optional: true,
							ForceNew: true,
						},
						"bursting_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							ForceNew: true,
						},
					},
				},
			},
			"network_interfaces": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"network_interface_id": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
						"vswitch_id": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
						"network_interface_traffic_mode": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"Standard", "HighPerformance"}, false),
						},
						"network_card_index": {
							Type:     schema.TypeInt,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
						"queue_pair_number": {
							Type:     schema.TypeInt,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
						"source_dest_check": {
							Type:     schema.TypeBool,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
						"security_group_ids": {
							Type:     schema.TypeList,
							Optional: true,
							ForceNew: true,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},

			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"private_ip": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"instance_charge_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{string(common.PrePaid), string(common.PostPaid)}, false),
			},
			"period": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				ValidateFunc: validation.Any(
					validators.IntBetween(1, 9),
					validators.IntInSlice([]int{12, 24, 36, 48, 60})),
				DiffSuppressFunc: PostPaidDiffSuppressFunc,
			},
			"period_unit": {
				Type:             schema.TypeString,
				Optional:         true,
				Default:          Month,
				ValidateFunc:     validators.StringInSlice([]string{"Week", "Month"}, false),
				DiffSuppressFunc: PostPaidDiffSuppressFunc,
			},
			"renewal_status": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  RenewNormal,
				ValidateFunc: validators.StringInSlice([]string{
					string(RenewAutoRenewal),
					string(RenewNormal),
					string(RenewNotRenewal)}, false),
				DiffSuppressFunc: PostPaidDiffSuppressFunc,
			},
			"auto_renew_period": {
				Type:             schema.TypeInt,
				Optional:         true,
				Default:          1,
				ValidateFunc:     validators.IntInSlice([]int{1, 2, 3, 6, 12}),
				DiffSuppressFunc: ecsNotAutoRenewDiffSuppressFunc,
			},
			"include_data_disks": {
				Type:             schema.TypeBool,
				Optional:         true,
				Default:          true,
				DiffSuppressFunc: PostPaidDiffSuppressFunc,
			},
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"public_ip": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Running", "Stopped"}, false),
				Computed:     true,
			},
			"user_data": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if (d.Get("user_data") != "" && new == "") && (d.Get("launch_template_name").(string) != "" ||
						d.Get("launch_template_id").(string) != "") {
						return true
					}
					return false
				},
			},
			"key_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"spot_strategy": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				ForceNew:         true,
				ValidateFunc:     validators.StringInSlice([]string{"NoSpot", "SpotAsPriceGo", "SpotWithPriceLimit"}, false),
				DiffSuppressFunc: ecsSpotStrategyDiffSuppressFunc,
			},
			"spot_price_limit": {
				Type:             schema.TypeFloat,
				Optional:         true,
				ForceNew:         true,
				Computed:         true,
				DiffSuppressFunc: ecsSpotPriceLimitDiffSuppressFunc,
			},
			"deletion_protection": {
				Type:             schema.TypeBool,
				Optional:         true,
				DiffSuppressFunc: PrePaidDiffSuppressFunc,
			},
			"force_delete": {
				Type:             schema.TypeBool,
				Optional:         true,
				Default:          false,
				Description:      descriptions["A behavior mark used to delete 'PrePaid' ECS instance forcibly."],
				DiffSuppressFunc: PostPaidDiffSuppressFunc,
			},
			"security_enhancement_strategy": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
				// SecurityEnhancementStrategy is a create-only attribute which the ECS API never
				// returns, so the state value of an imported instance is always empty. Suppress
				// the diff in that case, otherwise applying a configuration containing this field
				// after importing would force a replacement of the instance.
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Id() != "" && old == ""
				},
				ValidateFunc: validators.StringInSlice([]string{
					string(ActiveSecurityEnhancementStrategy),
					string(DeactiveSecurityEnhancementStrategy),
				}, false),
			},
			"tags":        tags.TagsSchemaWithIgnore(),
			"volume_tags": tags.TagsSchemaComputed(),
			"auto_release_time": {
				Type:     schema.TypeString,
				Optional: true,
				//ValidateFunc: ValidateRFC3339TimeString(true),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if (d.Get("auto_release_time") != "" && new == "") && (d.Get("launch_template_name").(string) != "" ||
						d.Get("launch_template_id").(string) != "") {
						return true
					}
					if d.Get("instance_charge_type").(string) == "PrePaid" {
						return true
					}
					return old != "" && new != "" && strings.HasPrefix(new, strings.Trim(old, ":00Z"))
				},
			},
			"hpc_cluster_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"secondary_private_ips": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Computed:      true,
				ConflictsWith: []string{"secondary_private_ip_address_count"},
			},
			"secondary_private_ip_address_count": {
				Type:          schema.TypeInt,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"secondary_private_ips"},
			},
			"deployment_set_id": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if (d.Get("deployment_set_id") != "" && new == "") && (d.Get("launch_template_name").(string) != "" ||
						d.Get("launch_template_id").(string) != "") {
						return true
					}
					return false
				},
			},
			"deployment_set_group_no": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"operator_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"upgrade", "downgrade"}, false),
			},
			"stopped_mode": {
				Type:         schema.TypeString,
				Computed:     true,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"StopCharging", "KeepCharging", "Not-applicable"}, false),
			},
			// lintignore: S018
			"maintenance_time": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"start_time": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"end_time": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"maintenance_action": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Stop", "AutoRecover", "AutoRedeploy"}, false),
			},
			"maintenance_notify": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"spot_duration": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(0, 6),
			},
			"spot_interruption_behavior": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Terminate", "Stop"}, false),
			},
			"http_tokens": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"optional", "required"}, false),
			},
			"http_endpoint": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"enabled", "disabled"}, false),
			},
			"http_put_response_hop_limit": {
				Type:         schema.TypeInt,
				ForceNew:     true,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(1, 64),
			},
			"instance_metadata_tags": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"enabled", "disabled"}, false),
			},
			"ipv6_address_count": {
				Type:          schema.TypeInt,
				Optional:      true,
				Computed:      true,
				ForceNew:      true,
				ValidateFunc:  validators.IntBetween(1, 10),
				ConflictsWith: []string{"ipv6_addresses"},
			},
			"ipv6_addresses": {
				Type:          schema.TypeSet,
				Optional:      true,
				Computed:      true,
				MaxItems:      10,
				Elem:          &schema.Schema{Type: schema.TypeString},
				ConflictsWith: []string{"ipv6_address_count"},
			},
			"cpu": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"memory": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"os_name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"os_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"primary_ip_address": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"dedicated_host_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				ConflictsWith: []string{"spot_strategy", "spot_price_limit", "managed_host_id"},
			},
			"managed_host_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				ConflictsWith: []string{"dedicated_host_id"},
				Description:   "The ID of the managed host on which to create the instance. It is only used for managed host scenarios and conflicts with dedicated_host_id.",
			},
			"additional_attributes": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 10,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Description: "A set of additional attributes to request when the provider queries the instance via DescribeInstances, such as DDH_CLUSTER, PRIVATE_DNS_OPTIONS or MANAGED_HOST_ID. " +
					"Configured values are merged into the default set the provider always requests, so existing reads keep working. " +
					"DescribeInstances accepts at most 10 items, 5 of which are taken by the defaults, so at most 5 additional values can be set here.",
			},
			"launch_template_name": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"launch_template_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"launch_template_version": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"enable_jumbo_frame": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"enable_network_encryption": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"private_pool_options_match_criteria": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Open", "Target", "None"}, false),
			},
			"private_pool_options_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"start_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"expired_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			// lintignore: S018
			"image_options": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"login_as_non_root": {
							Type:     schema.TypeBool,
							Optional: true,
							ForceNew: true,
						},
					},
				},
			},
			"enable_high_density_mode": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"cpu_options": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"core_count": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"threads_per_core": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"topology_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"accelerators": {
							Type:     schema.TypeList,
							Optional: true,
							ForceNew: true,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
						},
					},
				},
			},
			"allocate_public_ip": {
				Type:       schema.TypeBool,
				Optional:   true,
				Deprecated: "Field `allocate_public_ip` has been deprecated from provider version 1.7.0. Setting  `internet_max_bandwidth_out` larger than 0 will allocate public ip for instance.",
			},
			"internet_max_bandwidth_in": {
				Type:             schema.TypeInt,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: ecsInternetDiffSuppressFunc,
				Deprecated:       "The attribute is invalid and no any affect for the instance. So it has been deprecated since version v1.121.2.",
			},
			"role_name": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field `role_name` has been deprecated from provider version 1.275.0. New resource `alicloud_ecs_ram_role_attachment` instead.",
			},
		},
	}
}

// normalizeAutoReleaseTime converts the minute-precision timestamp (e.g.
// "2023-10-25T01:00Z") that DescribeInstances returns and Terraformer exports
// into the second-precision RFC3339 format (e.g. "2023-10-25T01:00:00Z")
// required by RunInstances and ModifyInstanceAutoReleaseTime, mirroring the
// read-side fixup in resourceAliCloudInstanceRead. Values that already parse
// as RFC3339, or that do not end with "Z", are returned unchanged so the API
// error for a truly malformed value still surfaces.
func normalizeAutoReleaseTime(t string) string {
	if t == "" {
		return t
	}
	if _, err := time.Parse(time.RFC3339, t); err == nil {
		return t
	}
	if strings.HasSuffix(t, "Z") {
		return fmt.Sprintf("%s:00Z", strings.TrimSuffix(t, "Z"))
	}
	return t
}

func resourceAliCloudInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	ecsService := Service{client}
	var response map[string]interface{}
	action := "RunInstances"
	request := make(map[string]interface{})
	var err error

	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOk("instance_type"); ok {
		request["InstanceType"] = v
	}

	if v, ok := d.GetOk("image_id"); ok {
		request["ImageId"] = v
	}

	if v, ok := d.GetOk("availability_zone"); ok {
		request["ZoneId"] = v
	}

	if v, ok := d.GetOk("system_disk_name"); ok {
		request["SystemDisk.DiskName"] = v
	}

	if v, ok := d.GetOk("system_disk_description"); ok {
		request["SystemDisk.Description"] = v
	}

	if v, ok := d.GetOk("system_disk_performance_level"); ok {
		request["SystemDisk.PerformanceLevel"] = v
	}

	if v, ok := d.GetOk("system_disk_category"); ok {
		request["SystemDisk.Category"] = v
	}

	if v, ok := d.GetOk("system_disk_size"); ok {
		request["SystemDisk.Size"] = v
	}

	if v, ok := d.GetOk("system_disk_auto_snapshot_policy_id"); ok {
		request["SystemDisk.AutoSnapshotPolicyId"] = v
	}

	if v, ok := d.GetOk("system_disk_storage_cluster_id"); ok {
		request["SystemDisk.StorageClusterId"] = v
	}

	if v, ok := d.GetOkExists("system_disk_encrypted"); ok {
		request["SystemDisk.Encrypted"] = v
	}

	if v, ok := d.GetOk("system_disk_kms_key_id"); ok {
		request["SystemDisk.KMSKeyId"] = v
	}

	if v, ok := d.GetOk("system_disk_encrypt_algorithm"); ok {
		request["SystemDisk.EncryptAlgorithm"] = v
	}

	if v, ok := d.GetOkExists("system_disk_provisioned_iops"); ok {
		request["SystemDisk.ProvisionedIops"] = v
	}

	if v, ok := d.GetOkExists("system_disk_bursting_enabled"); ok {
		request["SystemDisk.BurstingEnabled"] = v
	}

	if v, ok := d.GetOk("instance_name"); ok {
		request["InstanceName"] = v
	}

	if v, ok := d.GetOk("credit_specification"); ok {
		request["CreditSpecification"] = v
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	if v, ok := d.GetOk("launch_template_name"); ok {
		request["LaunchTemplateName"] = v
	}
	if v, ok := d.GetOk("launch_template_id"); ok {
		request["LaunchTemplateId"] = v
	}
	if v, ok := d.GetOk("launch_template_version"); ok {
		request["LaunchTemplateVersion"] = v
	}

	if v, ok := d.GetOk("internet_charge_type"); ok {
		request["InternetChargeType"] = v
	}

	if v, ok := d.GetOk("internet_max_bandwidth_out"); ok {
		request["InternetMaxBandwidthOut"] = v
	}

	if v, ok := d.GetOk("internet_max_bandwidth_in"); ok {
		request["InternetMaxBandwidthIn"] = v
	}

	if v, ok := d.GetOk("host_name"); ok {
		request["HostName"] = v
	}

	if v, ok := d.GetOk("password"); ok {
		request["Password"] = v
	}

	if v, ok := d.GetOk("kms_encrypted_password"); ok {
		kmsService := KmsService{client}
		decryptResp, err := kmsService.Decrypt(v.(string), d.Get("kms_encryption_context").(map[string]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}
		request["Password"] = decryptResp
	}

	if v, ok := d.GetOkExists("password_inherit"); ok {
		request["PasswordInherit"] = v
	}

	vswitchValue := d.Get("vswitch_id")

	if v, ok := d.GetOk("instance_charge_type"); ok {
		request["InstanceChargeType"] = v
	}

	if request["InstanceChargeType"] == string(PrePaid) {
		if v, ok := d.GetOk("period"); ok {
			request["Period"] = v
		}
		if v, ok := d.GetOk("period_unit"); ok {
			request["PeriodUnit"] = v
		}
		if v, ok := d.GetOk("renewal_status"); ok && v.(string) == "AutoRenewal" {
			request["AutoRenew"] = true
		}
		if v, ok := d.GetOk("auto_renew_period"); ok {
			request["AutoRenewPeriod"] = v
		}
	} else {
		if v, ok := d.GetOk("spot_strategy"); ok {
			request["SpotStrategy"] = v
		}
		if v, ok := d.GetOk("spot_price_limit"); ok {
			request["SpotPriceLimit"] = v
		}
	}

	if v, ok := d.GetOk("user_data"); ok {
		_, base64DecodeError := base64.StdEncoding.DecodeString(v.(string))
		if base64DecodeError == nil {
			request["UserData"] = v
		} else {
			request["UserData"] = base64.StdEncoding.EncodeToString([]byte(v.(string)))
		}
	}

	if v, ok := d.GetOk("role_name"); ok {
		request["RamRoleName"] = v
	}

	if v, ok := d.GetOk("key_name"); ok {
		request["KeyPairName"] = v
	}

	if v, ok := d.GetOk("security_enhancement_strategy"); ok {
		request["SecurityEnhancementStrategy"] = v
	}

	if v, ok := d.GetOk("auto_release_time"); ok && v.(string) != "" {
		request["AutoReleaseTime"] = normalizeAutoReleaseTime(v.(string))
	}

	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}

	if v, ok := d.GetOkExists("deletion_protection"); ok {
		request["DeletionProtection"] = v
	}

	if v, ok := d.GetOk("tags"); ok {
		count := 1
		for key, value := range v.(map[string]interface{}) {
			request[fmt.Sprintf("Tag.%d.Key", count)] = key
			request[fmt.Sprintf("Tag.%d.Value", count)] = value
			count++
		}
	}

	if v, ok := d.GetOk("data_disks"); ok {
		disksMaps := make([]map[string]interface{}, 0)
		disks := v.([]interface{})
		for _, rew := range disks {

			disksMap := make(map[string]interface{})
			item := rew.(map[string]interface{})

			disksMap["DeleteWithInstance"] = item["delete_with_instance"].(bool)
			disksMap["Encrypted"] = item["encrypted"].(bool)
			disksMap["Size"] = item["size"].(int)

			if category, ok := item["category"].(string); ok && category != "" {
				disksMap["Category"] = category
			}

			if name, ok := item["name"].(string); ok && name != "" {
				disksMap["DiskName"] = name
			}

			if kmsKeyId, ok := item["kms_key_id"].(string); ok && kmsKeyId != "" {
				disksMap["KMSKeyId"] = kmsKeyId
			}

			if snapshotId, ok := item["snapshot_id"].(string); ok && snapshotId != "" {
				disksMap["SnapshotId"] = snapshotId
			}

			if description, ok := item["description"].(string); ok && description != "" {
				disksMap["Description"] = description
			}

			if autoSnapshotPolicyId, ok := item["auto_snapshot_policy_id"].(string); ok && autoSnapshotPolicyId != "" {
				disksMap["AutoSnapshotPolicyId"] = autoSnapshotPolicyId
			}

			if device, ok := item["device"].(string); ok && device != "" {
				disksMap["Device"] = device
			}

			if disksMap["Category"] == string(DiskCloudAuto) {
				if v, ok := item["provisioned_iops"]; ok {
					disksMap["ProvisionedIops"] = v.(int)
				}

				if v, ok := item["bursting_enabled"]; ok {
					disksMap["BurstingEnabled"] = v.(bool)
				}
			}

			if performanceLevel, ok := item["performance_level"].(string); ok && performanceLevel != "" && disksMap["Category"] == string(DiskCloudESSD) {
				disksMap["PerformanceLevel"] = performanceLevel
			}

			if disksMap["Category"] == string(DiskEphemeralSSD) {
				disksMap["DeleteWithInstance"] = ""
			}

			disksMaps = append(disksMaps, disksMap)
		}
		request["DataDisk"] = disksMaps
	}

	networkInterfacesMaps := make([]map[string]interface{}, 0)

	_, networkInterfaceIdOk := d.GetOk("network_interface_id")
	_, networkInterfaceTrafficModeOk := d.GetOk("network_interface_traffic_mode")
	_, networkCardIndexOk := d.GetOkExists("network_card_index")
	_, queuePairNumberOk := d.GetOkExists("queue_pair_number")
	_, sourceDestCheckOk := d.GetOkExists("source_dest_check")

	if networkInterfaceIdOk || networkInterfaceTrafficModeOk || networkCardIndexOk || queuePairNumberOk || sourceDestCheckOk {
		primaryNetworkInterfacesMap := make(map[string]interface{})
		primaryNetworkInterfacesMap["InstanceType"] = "Primary"

		if networkInterfaceId, ok := d.GetOk("network_interface_id"); ok && fmt.Sprint(networkInterfaceId) != "" {
			primaryNetworkInterfacesMap["NetworkInterfaceId"] = networkInterfaceId
		} else {
			if v, ok := d.GetOk("security_groups"); ok {
				// At present, the classic network instance does not support multi sg in runInstances
				sgs := convert.ExpandStringList(v.(*schema.Set).List())
				if d.Get("vswitch_id").(string) == "" && len(sgs) > 0 {
					primaryNetworkInterfacesMap["SecurityGroupId"] = sgs[0]
				} else {
					primaryNetworkInterfacesMap["SecurityGroupIds"] = sgs
				}
			}

			if vswitchValue != "" {
				primaryNetworkInterfacesMap["VSwitchId"] = vswitchValue

				if v, ok := d.GetOk("private_ip"); ok {
					primaryNetworkInterfacesMap["PrimaryIpAddress"] = v
				}
			}

			if v, ok := d.GetOk("ipv6_addresses"); ok {
				primaryNetworkInterfacesMap["Ipv6Address"] = v.(*schema.Set).List()
			}

			if v, ok := d.GetOkExists("ipv6_address_count"); ok {
				primaryNetworkInterfacesMap["Ipv6AddressCount"] = v
			}

			if v, ok := d.GetOk("network_interface_traffic_mode"); ok {
				primaryNetworkInterfacesMap["NetworkInterfaceTrafficMode"] = v
			}

			if v, ok := d.GetOkExists("network_card_index"); ok {
				primaryNetworkInterfacesMap["NetworkCardIndex"] = v
			}

			if v, ok := d.GetOkExists("queue_pair_number"); ok {
				primaryNetworkInterfacesMap["QueuePairNumber"] = v
			}

			if v, ok := d.GetOkExists("source_dest_check"); ok {
				primaryNetworkInterfacesMap["SourceDestCheck"] = v
			}
		}

		networkInterfacesMaps = append(networkInterfacesMaps, primaryNetworkInterfacesMap)
	} else {
		if vswitchValue != "" {
			request["VSwitchId"] = vswitchValue

			if v, ok := d.GetOk("private_ip"); ok {
				request["PrivateIpAddress"] = v
			}
		}

		if v, ok := d.GetOk("security_groups"); ok {
			// At present, the classic network instance does not support multi sg in runInstances
			sgs := convert.ExpandStringList(v.(*schema.Set).List())
			if d.Get("vswitch_id").(string) == "" && len(sgs) > 0 {
				request["SecurityGroupId"] = sgs[0]
			} else {
				request["SecurityGroupIds"] = sgs
			}
		}

		if v, ok := d.GetOk("ipv6_addresses"); ok {
			request["Ipv6Address"] = v.(*schema.Set).List()
		}

		if v, ok := d.GetOkExists("ipv6_address_count"); ok {
			request["Ipv6AddressCount"] = v
		}
	}

	if v, ok := d.GetOk("network_interfaces"); ok {
		for _, networkInterfaces := range v.([]interface{}) {
			secondaryNetworkInterfacesMap := make(map[string]interface{})
			secondaryNetworkInterfacesArg := networkInterfaces.(map[string]interface{})

			if networkInterfaceId, ok := secondaryNetworkInterfacesArg["network_interface_id"]; ok && fmt.Sprint(networkInterfaceId) != "" {
				secondaryNetworkInterfacesMap["NetworkInterfaceId"] = networkInterfaceId
			} else {
				secondaryNetworkInterfacesMap["InstanceType"] = "Secondary"

				if vSwitchId, ok := secondaryNetworkInterfacesArg["vswitch_id"]; ok {
					secondaryNetworkInterfacesMap["VSwitchId"] = vSwitchId
				}

				if networkInterfaceTrafficMode, ok := secondaryNetworkInterfacesArg["network_interface_traffic_mode"]; ok {
					secondaryNetworkInterfacesMap["NetworkInterfaceTrafficMode"] = networkInterfaceTrafficMode
				}

				isSupported, err := ecsService.isSupportedNetworkCardIndex(fmt.Sprint(request["InstanceType"]))
				if err != nil {
					return errs.WrapError(err)
				}

				if networkCardIndex, ok := secondaryNetworkInterfacesArg["network_card_index"]; ok && isSupported {
					secondaryNetworkInterfacesMap["NetworkCardIndex"] = networkCardIndex
				}

				if queuePairNumber, ok := secondaryNetworkInterfacesArg["queue_pair_number"]; ok && fmt.Sprint(queuePairNumber) != "0" {
					secondaryNetworkInterfacesMap["QueuePairNumber"] = queuePairNumber
				}

				if sourceDestCheck, ok := secondaryNetworkInterfacesArg["source_dest_check"]; ok {
					secondaryNetworkInterfacesMap["SourceDestCheck"] = sourceDestCheck
				}

				if securityGroupIds, ok := secondaryNetworkInterfacesArg["security_group_ids"]; ok {
					secondaryNetworkInterfacesMap["SecurityGroupIds"] = securityGroupIds
				}
			}

			networkInterfacesMaps = append(networkInterfacesMaps, secondaryNetworkInterfacesMap)
		}
	}

	if len(networkInterfacesMaps) > 0 {
		request["NetworkInterface"] = networkInterfacesMaps
	}

	networkOptionsMap := make(map[string]interface{})

	if v, ok := d.GetOkExists("enable_jumbo_frame"); ok {
		networkOptionsMap["EnableJumboFrame"] = v
	}

	if v, ok := d.GetOkExists("enable_network_encryption"); ok {
		networkOptionsMap["EnableNetworkEncryption"] = v
	}

	if len(networkOptionsMap) > 0 {
		request["NetworkOptions"] = networkOptionsMap
	}

	if v, ok := d.GetOk("hpc_cluster_id"); ok {
		request["HpcClusterId"] = v
	}

	if v, ok := d.GetOk("deployment_set_id"); ok {
		request["DeploymentSetId"] = v
	}

	if v, ok := d.GetOk("http_tokens"); ok {
		request["HttpTokens"] = v
	}

	if v, ok := d.GetOk("http_endpoint"); ok {
		request["HttpEndpoint"] = v
	}

	if v, ok := d.GetOk("http_put_response_hop_limit"); ok {
		request["HttpPutResponseHopLimit"] = v
	}

	if d.Get("is_outdated").(bool) {
		request["IoOptimized"] = "none"
	}

	if v, ok := d.GetOkExists("spot_duration"); ok {
		request["SpotDuration"] = v
	}

	if v, ok := d.GetOk("spot_interruption_behavior"); ok {
		request["SpotInterruptionBehavior"] = v
	}

	if v, ok := d.GetOk("dedicated_host_id"); ok {
		request["DedicatedHostId"] = v
	}

	if v, ok := d.GetOk("managed_host_id"); ok {
		request["ManagedHostId"] = v
	}

	if v, ok := d.GetOk("private_pool_options_match_criteria"); ok {
		request["PrivatePoolOptions.MatchCriteria"] = v
	}

	if v, ok := d.GetOk("private_pool_options_id"); ok {
		request["PrivatePoolOptions.Id"] = v
	}

	if v, ok := d.GetOk("image_options"); ok {
		for _, raw := range v.(*schema.Set).List() {
			imageOptionsArg := raw.(map[string]interface{})
			if v, ok := imageOptionsArg["login_as_non_root"]; ok {
				request["ImageOptions.LoginAsNonRoot"] = v
			}
		}
	}

	if v, ok := d.GetOk("enable_high_density_mode"); ok {
		request["AdditionalInfo.EnableHighDensityMode"] = v
	}

	if coreCount, ok := d.GetOkExists("cpu_options.0.core_count"); ok {
		request["CpuOptions.Core"] = coreCount
	}

	if threadsPerCore, ok := d.GetOkExists("cpu_options.0.threads_per_core"); ok {
		request["CpuOptions.ThreadsPerCore"] = threadsPerCore
	}

	if topologyType, ok := d.GetOk("cpu_options.0.topology_type"); ok {
		request["CpuOptions.TopologyType"] = topologyType
	}

	if accelerators, ok := d.GetOk("cpu_options.0.accelerators"); ok {
		for index, accelerator := range accelerators.([]interface{}) {
			request[fmt.Sprintf("CpuOptions.Accelerators.%d", index+1)] = accelerator
		}
	}

	wait := helper.IncrementalWait(1*time.Second, 1*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"IncorrectVSwitchStatus"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	if instanceIdSets, ok := response["InstanceIdSets"].(map[string]interface{}); ok {
		if instanceIdSet, ok := instanceIdSets["InstanceIdSet"].([]interface{}); ok && len(instanceIdSet) > 0 {
			d.SetId(fmt.Sprint(instanceIdSet[0]))
		} else {
			return errs.WrapErrorf(err, errs.IdMsg, "alicloud_instance")
		}
	} else {
		return errs.WrapErrorf(err, errs.IdMsg, "alicloud_instance")
	}

	stateConf := helper.BuildStateConf([]string{"Pending", "Starting", "Stopped"}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 10*time.Second, ecsService.InstanceStateRefreshFunc(d.Id(), []string{"Stopping"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudInstanceUpdate(d, meta)
}

// instanceDescribeAdditionalAttributes returns the user-configured
// additional_attributes; an empty result makes the ECS service fall back to
// the default attribute set.
func instanceDescribeAdditionalAttributes(d *schema.ResourceData) []string {
	if v, ok := d.GetOk("additional_attributes"); ok {
		return convert.ExpandStringList(v.(*schema.Set).List())
	}
	return nil
}

func resourceAliCloudInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	ecsService := Service{client}

	instance, err := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...)
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_instance ecsService.DescribeInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}

		return errs.WrapError(err)
	}

	sysDisk, err := ecsService.DescribeEcsSystemDisk(d.Id())
	if err != nil {
		// if old resource happens a not found error, the system disk my have been detached
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[WARNING] describing instance %s system disk failed. Error: %v", d.Id(), err)
		} else {
			return errs.WrapError(err)
		}
	} else {
		d.Set("system_disk_category", sysDisk["Category"])
		d.Set("system_disk_name", sysDisk["DiskName"])
		d.Set("system_disk_description", sysDisk["Description"])
		d.Set("system_disk_size", sysDisk["Size"])
		d.Set("system_disk_auto_snapshot_policy_id", sysDisk["AutoSnapshotPolicyId"])
		d.Set("system_disk_storage_cluster_id", sysDisk["StorageClusterId"])
		d.Set("system_disk_encrypted", sysDisk["Encrypted"])
		d.Set("system_disk_kms_key_id", sysDisk["KMSKeyId"])
		d.Set("system_disk_provisioned_iops", sysDisk["ProvisionedIops"])
		d.Set("system_disk_id", sysDisk["DiskId"])
		d.Set("system_disk_performance_level", sysDisk["PerformanceLevel"])

		if sysDisk["BurstingEnabled"] != nil {
			d.Set("system_disk_bursting_enabled", sysDisk["BurstingEnabled"])
		}

		if v, ok := sysDisk["Tags"].(map[string]interface{}); ok {
			d.Set("volume_tags", tags.TagsToMap(v["Tag"]))
		}
	}
	d.Set("instance_name", instance.InstanceName)
	d.Set("resource_group_id", instance.ResourceGroupId)
	d.Set("description", instance.Description)
	d.Set("status", instance.Status)
	d.Set("availability_zone", instance.ZoneId)
	d.Set("host_name", instance.HostName)
	d.Set("image_id", instance.ImageId)
	d.Set("instance_type", instance.InstanceType)
	d.Set("password", d.Get("password").(string))
	d.Set("internet_max_bandwidth_out", instance.InternetMaxBandwidthOut)
	d.Set("internet_max_bandwidth_in", instance.InternetMaxBandwidthIn)
	d.Set("instance_charge_type", instance.InstanceChargeType)
	d.Set("key_name", instance.KeyPairName)
	d.Set("spot_strategy", instance.SpotStrategy)
	d.Set("spot_price_limit", instance.SpotPriceLimit)
	d.Set("internet_charge_type", instance.InternetChargeType)
	d.Set("deletion_protection", instance.DeletionProtection)
	d.Set("credit_specification", instance.CreditSpecification)
	// There is an api bug that it returns non-RFC3339 timestamp, like "2023-07-26T23:50Z"
	if _, err := time.Parse(time.RFC3339, instance.AutoReleaseTime); err != nil && strings.HasSuffix(instance.AutoReleaseTime, "Z") {
		d.Set("auto_release_time", fmt.Sprintf("%s:00Z", strings.TrimSuffix(instance.AutoReleaseTime, "Z")))
	} else {
		d.Set("auto_release_time", instance.AutoReleaseTime)
	}
	d.Set("tags", ecsService.tagsToMap(instance.Tags.Tag))
	d.Set("hpc_cluster_id", instance.HpcClusterId)
	d.Set("deployment_set_id", instance.DeploymentSetId)
	d.Set("deployment_set_group_no", fmt.Sprintf("%v", instance.DeploymentSetGroupNo))
	d.Set("stopped_mode", instance.StoppedMode)
	if len(instance.PublicIpAddress.IpAddress) > 0 {
		d.Set("public_ip", instance.PublicIpAddress.IpAddress[0])
	} else {
		d.Set("public_ip", "")
	}

	d.Set("vpc_id", instance.VpcAttributes.VpcId)
	d.Set("vswitch_id", instance.VpcAttributes.VSwitchId)
	d.Set("spot_duration", instance.SpotDuration)
	d.Set("http_tokens", instance.MetadataOptions.HttpTokens)
	d.Set("http_endpoint", instance.MetadataOptions.HttpEndpoint)
	d.Set("http_put_response_hop_limit", instance.MetadataOptions.HttpPutResponseHopLimit)
	d.Set("cpu", instance.Cpu)
	d.Set("memory", instance.Memory)
	d.Set("os_name", instance.OSName)
	d.Set("os_type", instance.OSType)
	d.Set("dedicated_host_id", instance.DedicatedHostAttribute.DedicatedHostId)
	d.Set("create_time", instance.CreationTime)
	d.Set("start_time", instance.StartTime)
	d.Set("expired_time", instance.ExpiredTime)
	d.Set("enable_high_density_mode", instance.AdditionalInfo.EnableHighDensityMode)

	imageOptionsMaps := make([]map[string]interface{}, 0)
	imageOptionsMap := make(map[string]interface{})
	imageOptionsMap["login_as_non_root"] = instance.ImageOptions.LoginAsNonRoot
	imageOptionsMaps = append(imageOptionsMaps, imageOptionsMap)
	d.Set("image_options", imageOptionsMaps)

	if len(instance.VpcAttributes.PrivateIpAddress.IpAddress) > 0 {
		d.Set("private_ip", instance.VpcAttributes.PrivateIpAddress.IpAddress[0])
	} else {
		d.Set("private_ip", strings.Join(instance.InnerIpAddress.IpAddress, ","))
	}

	sgs := make([]string, 0, len(instance.SecurityGroupIds.SecurityGroupId))
	for _, sg := range instance.SecurityGroupIds.SecurityGroupId {
		sgs = append(sgs, sg)
	}
	if err := d.Set("security_groups", sgs); err != nil {
		return errs.WrapError(err)
	}

	dataRequest := ecs.CreateDescribeUserDataRequest()
	dataRequest.RegionId = client.RegionId
	dataRequest.InstanceId = d.Id()
	raw, err := client.EcsSdkRpc(dataRequest, ecs.CreateDescribeUserDataResponse())

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), dataRequest.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(dataRequest.GetActionName(), raw, dataRequest.RpcRequest, dataRequest)
	userDataResponse, _ := raw.(*ecs.DescribeUserDataResponse)
	if userDataResponse.UserData != "" {
		if v, ok := d.GetOk("user_data"); ok {
			_, base64DecodeError := base64.StdEncoding.DecodeString(v.(string))
			if base64DecodeError == nil {
				d.Set("user_data", userDataResponse.UserData)
			} else {
				d.Set("user_data", helper.UserDataHashSum(userDataResponse.UserData))
			}
		} else {
			d.Set("user_data", userDataResponse.UserData)
		}
	} else {
		d.Set("user_data", "")
	}

	// Query the RAM role on every Read of a VPC instance. Read on refresh
	// (terraform import, or plan/refresh of an existing instance) never marks
	// the resource new, so the removed gate `!d.IsNewResource() ||
	// d.HasChange("role_name")` was open there; only the Read inside Create
	// kept it closed, because IsNewResource() is true there and, with the
	// deprecated role_name unset in the config, HasChange("role_name")
	// compares two zero-value empty strings. For an instance with no RAM role
	// DescribeInstanceRamRole still returns one entry whose RamRoleName is
	// empty, so refresh stored role_name = "" while the freshly applied state
	// carried no role_name key at all, and ImportStateVerify failed those
	// tests with `+ "role_name": ""`. Querying on every Read makes both sides
	// converge. A failure of this query still fails Read exactly as before
	// the gate removal: the instance identity read above stays untouched, and
	// the next refresh or import re-queries and converges once the error is
	// resolved.
	if len(instance.VpcAttributes.VSwitchId) > 0 {
		request := ecs.CreateDescribeInstanceRamRoleRequest()
		request.RegionId = client.RegionId
		request.InstanceIds = convert.ConvertListToJsonString([]interface{}{d.Id()})
		raw, err := client.EcsSdkRpc(request, ecs.CreateDescribeInstanceRamRoleResponse())
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		response, _ := raw.(*ecs.DescribeInstanceRamRoleResponse)
		if len(response.InstanceRamRoleSets.InstanceRamRoleSet) >= 1 {
			d.Set("role_name", response.InstanceRamRoleSets.InstanceRamRoleSet[0].RamRoleName)
		}
	}

	networkInterfaceId := ""
	networkInterfaceMaps := make([]map[string]interface{}, 0)
	existingNetworkInterfaceMaps := make(map[string]map[string]interface{})
	for _, raw := range d.Get("network_interfaces").([]interface{}) {
		networkInterfaceArg, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if existingNetworkInterfaceId, ok := networkInterfaceArg["network_interface_id"].(string); ok {
			existingNetworkInterfaceMaps[existingNetworkInterfaceId] = networkInterfaceArg
		}
	}
	for _, obj := range instance.NetworkInterfaces.NetworkInterface {
		if obj.Type == "Primary" {
			networkInterfaceId = obj.NetworkInterfaceId
			// primary_ip_address comes from the instance attachment itself,
			// so it is refreshed even when the primary ENI is not visible.
			d.Set("primary_ip_address", obj.PrimaryIpAddress)
			object, err := ecsService.DescribeEcsNetworkInterface(obj.NetworkInterfaceId)
			if err != nil {
				if !d.IsNewResource() && errs.NotFoundError(err) {
					// An ENI attached to the instance but owned by another
					// account is invisible to the instance account credentials:
					// DescribeNetworkInterfaces filters by owner and returns
					// HTTP 200 with an empty set, which DescribeEcsNetworkInterface
					// maps to NotFound. Tolerate it so refresh and destroy can
					// continue; real API errors still fail the read.
					log.Printf("[WARN] describing the primary ENI %s of the instance %s got not found: %v", obj.NetworkInterfaceId, d.Id(), err)
					continue
				}
				return errs.WrapError(err)
			}

			d.Set("network_interface_traffic_mode", object["NetworkInterfaceTrafficMode"])
			d.Set("queue_pair_number", object["QueuePairNumber"])
			d.Set("source_dest_check", object["SourceDestCheck"])

			if attachment, ok := object["Attachment"]; ok {
				attachmentArg := attachment.(map[string]interface{})

				if networkCardIndex, ok := attachmentArg["NetworkCardIndex"]; ok {
					d.Set("network_card_index", networkCardIndex)
				}
			}
		} else {
			networkInterfaceMap := make(map[string]interface{})
			networkInterfaceMap["network_interface_id"] = obj.NetworkInterfaceId

			object, err := ecsService.DescribeEcsNetworkInterface(obj.NetworkInterfaceId)
			if err != nil {
				if !d.IsNewResource() && errs.NotFoundError(err) {
					// Same as the primary branch: a secondary ENI shared from
					// another account is filtered out by owner under the
					// instance account credentials. Keep the entry pinned by
					// its network_interface_id instead of dropping it: all
					// block leaves are ForceNew, so shrinking the list would
					// turn a refresh failure into a whole-instance
					// replacement when the block is declared in config.
					// Keep the recorded entry unchanged when present: writing
					// only network_interface_id would zero the other leaves
					// and trigger the same replacement.
					log.Printf("[WARN] describing the secondary ENI %s of the instance %s got not found: %v", obj.NetworkInterfaceId, d.Id(), err)
					if existingNetworkInterfaceMap, ok := existingNetworkInterfaceMaps[obj.NetworkInterfaceId]; ok {
						networkInterfaceMaps = append(networkInterfaceMaps, existingNetworkInterfaceMap)
					} else {
						networkInterfaceMaps = append(networkInterfaceMaps, networkInterfaceMap)
					}
					continue
				}
				return errs.WrapError(err)
			}

			networkInterfaceMap["vswitch_id"] = object["VSwitchId"]
			networkInterfaceMap["network_interface_traffic_mode"] = object["NetworkInterfaceTrafficMode"]
			networkInterfaceMap["queue_pair_number"] = object["QueuePairNumber"]
			networkInterfaceMap["source_dest_check"] = object["SourceDestCheck"]

			if securityGroupIds, ok := object["SecurityGroupIds"]; ok {
				securityGroupIdsArg := securityGroupIds.(map[string]interface{})

				if securityGroupId, ok := securityGroupIdsArg["SecurityGroupId"]; ok {
					networkInterfaceMap["security_group_ids"] = securityGroupId
				}
			}

			if attachment, ok := object["Attachment"]; ok {
				attachmentArg := attachment.(map[string]interface{})

				if networkCardIndex, ok := attachmentArg["NetworkCardIndex"]; ok {
					networkInterfaceMap["network_card_index"] = networkCardIndex
				}
			}

			networkInterfaceMaps = append(networkInterfaceMaps, networkInterfaceMap)
		}
	}

	d.Set("network_interfaces", networkInterfaceMaps)

	if len(networkInterfaceId) != 0 {
		d.Set("network_interface_id", networkInterfaceId)

		object, err := ecsService.DescribeEcsNetworkInterface(networkInterfaceId)
		if err != nil {
			if !d.IsNewResource() && errs.NotFoundError(err) {
				// The primary ENI is attached but not visible to the instance
				// account credentials; skip the guarded attribute reads below,
				// which are no-ops on the nil object returned with the error.
				log.Printf("[WARN] describing the ENI %s of the instance %s got not found: %v", networkInterfaceId, d.Id(), err)
			} else {
				return errs.WrapError(err)
			}
		}

		if privateIpSets, ok := object["PrivateIpSets"].(map[string]interface{}); ok {
			if privateIpSetList, ok := privateIpSets["PrivateIpSet"].([]interface{}); ok {
				secondaryPrivateIpsSli := make([]interface{}, 0, len(privateIpSetList))

				for _, privateIpSet := range privateIpSetList {
					if privateIpSetArg, ok := privateIpSet.(map[string]interface{}); ok {
						if !privateIpSetArg["Primary"].(bool) {
							secondaryPrivateIpsSli = append(secondaryPrivateIpsSli, privateIpSetArg["PrivateIpAddress"])
						}
					}
				}

				d.Set("secondary_private_ips", secondaryPrivateIpsSli)
				d.Set("secondary_private_ip_address_count", len(secondaryPrivateIpsSli))
			}
		}

		if ipv6Sets, ok := object["Ipv6Sets"].(map[string]interface{}); ok {
			if ipv6SetList, ok := ipv6Sets["Ipv6Set"].([]interface{}); ok {
				ipv6AddressesSli := make([]interface{}, 0)

				for _, ipv6Set := range ipv6SetList {
					ipv6SetArg := ipv6Set.(map[string]interface{})
					ipv6AddressesSli = append(ipv6AddressesSli, ipv6SetArg["Ipv6Address"])
				}

				d.Set("ipv6_addresses", ipv6AddressesSli)
				d.Set("ipv6_address_count", len(ipv6AddressesSli))
			}
		}
	}

	maintenanceAttribute, err := ecsService.DescribeInstanceMaintenanceAttribute(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	if maintenanceWindows, ok := maintenanceAttribute["MaintenanceWindows"].(map[string]interface{}); ok {
		if maintenanceWindowsList, ok := maintenanceWindows["MaintenanceWindow"].([]interface{}); ok {
			maintenanceWindowsMaps := make([]map[string]interface{}, 0)
			maintenanceWindowsMap := make(map[string]interface{})

			for _, maintenanceWindowsItem := range maintenanceWindowsList {
				if maintenanceWindowsItemArg, ok := maintenanceWindowsItem.(map[string]interface{}); ok {
					maintenanceWindowsMap["start_time"] = maintenanceWindowsItemArg["StartTime"]
					maintenanceWindowsMap["end_time"] = maintenanceWindowsItemArg["EndTime"]
					maintenanceWindowsMaps = append(maintenanceWindowsMaps, maintenanceWindowsMap)
				}
			}

			d.Set("maintenance_time", maintenanceWindowsMaps)
		}
	}

	if actionOnMaintenance, ok := maintenanceAttribute["ActionOnMaintenance"]; ok {
		actionOnMaintenanceArg := actionOnMaintenance.(map[string]interface{})

		if value, ok := actionOnMaintenanceArg["Value"]; ok {
			d.Set("maintenance_action", value)
		}
	}

	d.Set("maintenance_notify", maintenanceAttribute["NotifyOnMaintenance"])

	instanceAttribute, err := ecsService.DescribeInstanceAttribute(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	enableJumboFrame := instanceAttribute["EnableJumboFrame"]
	if enableJumboFrame == nil {
		enableJumboFrame = false
	}
	if err := d.Set("enable_jumbo_frame", enableJumboFrame); err != nil {
		return errs.WrapError(err)
	}
	if value := instanceAttribute["EnableNetworkEncryption"]; value != nil {
		if err := d.Set("enable_network_encryption", value); err != nil {
			return errs.WrapError(err)
		}
	} else if d.Get("enable_network_encryption").(bool) {
		return errs.WrapError(fmt.Errorf("DescribeInstanceAttribute omitted EnableNetworkEncryption; cannot verify the enabled network encryption state"))
	}

	// move the DescribeInstanceAutoRenewAttributeRequest to final to void the unexpected error InvalidParameter
	if instance.InstanceChargeType == string(PrePaid) {
		request := ecs.CreateDescribeInstanceAutoRenewAttributeRequest()
		request.RegionId = client.RegionId
		request.InstanceId = d.Id()

		var raw interface{}
		var err error
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			raw, err = client.EcsSdkRpc(request, ecs.CreateDescribeInstanceAutoRenewAttributeResponse())
			if err != nil {
				if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"InvalidParameter"}) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}

		response, _ := raw.(*ecs.DescribeInstanceAutoRenewAttributeResponse)
		periodUnit := d.Get("period_unit").(string)
		if periodUnit == "" {
			periodUnit = "Month"
		}
		if len(response.InstanceRenewAttributes.InstanceRenewAttribute) > 0 {
			renew := response.InstanceRenewAttributes.InstanceRenewAttribute[0]
			d.Set("renewal_status", renew.RenewalStatus)
			d.Set("auto_renew_period", renew.Duration)
			if renew.RenewalStatus == "AutoRenewal" {
				periodUnit = renew.PeriodUnit
			}
			if periodUnit == "Year" {
				periodUnit = "Month"
				d.Set("auto_renew_period", renew.Duration*12)
			}
		}
		//period, err := computePeriodByUnit(instance.CreationTime, instance.ExpiredTime, d.Get("period").(int), periodUnit)
		//if err != nil {
		//	return WrapError(err)
		//}
		//thisPeriod := d.Get("period").(int)
		//if thisPeriod != 0 && thisPeriod != period {
		//	d.Set("period", thisPeriod)
		//} else {
		//	d.Set("period", period)
		//}
		d.Set("period_unit", periodUnit)
	} else {
		d.Set("renewal_status", nil)
		d.Set("auto_renew_period", nil)
		d.Set("period_unit", nil)
	}

	instanceAttachmentAttribute, err := ecsService.DescribeInstanceAttachmentAttribute(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("private_pool_options_match_criteria", instanceAttachmentAttribute["PrivatePoolOptionsMatchCriteria"])
	d.Set("private_pool_options_id", instanceAttachmentAttribute["PrivatePoolOptionsId"])

	ecsInstanceAttribute, err := ecsService.DescribeEcsInstance(d.Id(), instanceDescribeAdditionalAttributes(d))
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("spot_interruption_behavior", ecsInstanceAttribute["SpotInterruptionBehavior"])

	if cpuOptions, ok := ecsInstanceAttribute["CpuOptions"]; ok {
		cpuOptionsArg := cpuOptions.(map[string]interface{})
		cpuOptionsMaps := make([]map[string]interface{}, 0)
		cpuOptionsMap := map[string]interface{}{}

		if coreCount, ok := cpuOptionsArg["CoreCount"]; ok {
			cpuOptionsMap["core_count"] = coreCount
		}

		if threadsPerCore, ok := cpuOptionsArg["ThreadsPerCore"]; ok {
			cpuOptionsMap["threads_per_core"] = threadsPerCore
		}

		if topologyType, ok := cpuOptionsArg["TopologyType"]; ok {
			cpuOptionsMap["topology_type"] = topologyType
		}

		// CpuOptions.Accelerators is not returned by DescribeInstances, so the
		// configured value is preserved from state to keep the plan converged.
		if accelerators, ok := d.GetOk("cpu_options.0.accelerators"); ok {
			cpuOptionsMap["accelerators"] = accelerators
		}

		cpuOptionsMaps = append(cpuOptionsMaps, cpuOptionsMap)

		d.Set("cpu_options", cpuOptionsMaps)
	}

	// InstanceMetadataTags is returned by DescribeInstances under MetadataOptions when
	// AdditionalAttributes contains META_OPTIONS, but it is not present in the SDK
	// MetadataOptions struct, so read it from the raw response map.
	if metadataOptions, ok := ecsInstanceAttribute["MetadataOptions"].(map[string]interface{}); ok {
		d.Set("instance_metadata_tags", metadataOptions["InstanceMetadataTags"])
	}

	// DescribeInstances returns ManagedHostId under AdditionalInfo only when
	// AdditionalAttributes carries the MANAGED_HOST_ID query attribute, but it is
	// not present in the SDK AdditionalInfo struct, so read it from the raw
	// response map. Write it back only when managed_host_id is configured: the
	// attribute is requested only when the user configures it, and writing an
	// absent value into this Optional+ForceNew field would plan a perpetual rebuild.
	if _, ok := d.GetOk("managed_host_id"); ok {
		if additionalInfo, ok := ecsInstanceAttribute["AdditionalInfo"].(map[string]interface{}); ok {
			if managedHostId, ok := additionalInfo["ManagedHostId"].(string); ok && managedHostId != "" {
				d.Set("managed_host_id", managedHostId)
			}
		}
	}

	return nil
}

func resourceAliCloudInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	ecsService := Service{client}
	var err error
	// Target security group list of an update that combines a vswitch_id
	// change with a security_groups change; it is applied atomically only
	// after ModifyInstanceVpcAttribute succeeded (see below).
	deferredSecurityGroupIds := []string(nil)
	d.Partial(true)

	if !d.IsNewResource() {
		if err := tags.SetTags(client, tags.TagResourceInstance, d); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && d.HasChange("resource_group_id") {
		action := "JoinResourceGroup"
		request := map[string]interface{}{
			"ResourceType":    "instance",
			"ResourceId":      d.Id(),
			"RegionId":        client.RegionId,
			"ResourceGroupId": d.Get("resource_group_id"),
		}
		response, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
	}

	if err := setVolumeTags(client, tags.TagResourceDisk, d); err != nil {
		return errs.WrapError(err)
	}

	if !d.IsNewResource() && !d.HasChange("vpc_id") && d.HasChange("security_groups") {
		o, n := d.GetChange("security_groups")
		os := o.(*schema.Set)
		ns := n.(*schema.Set)

		if !os.Equal(ns) {
			currentVswitch, newVswitch := d.GetChange("vswitch_id")
			if currentVswitch.(string) != newVswitch.(string) {
				// The vswitch changes in this same apply, including a
				// classic->VPC move that does not change vpc_id explicitly.
				// The atomic whole-set replacement must not run before
				// ModifyInstanceVpcAttribute, and the legacy incremental
				// path would silently lose the update for cross-type swaps:
				// Join/Leave cannot switch the instance between normal and
				// enterprise security groups, so the instance would keep its
				// old group set while the state records the target one. Defer
				// the atomic replacement to after the vswitch migration
				// succeeded instead. Reject an empty target set up front: the
				// migration below stops the instance, and failing after it
				// would leave the instance stopped with unchanged groups.
				targetSGs := convert.ExpandStringList(ns.List())
				if len(targetSGs) == 0 {
					return errs.WrapError(errs.Error("the instance %s must join at least one security group", d.Id()))
				}
				deferredSecurityGroupIds = targetSGs
			} else if currentVswitch.(string) == "" {
				// Classic-network instances are rejected by
				// ModifyInstanceAttribute (InvalidNetworkType.NotSupported),
				// so they keep the legacy incremental Join/Leave updates.
				// Enterprise security groups are VPC-only, so the atomic
				// cross-type swap never applies to them. When the update
				// replaces the whole group set, leaving every old group first
				// would hit InvalidOperation.AtLeastInOneGroup (an instance
				// must stay in at least one group), so keep the last old
				// group until the new ones are joined; joining all new groups
				// before dropping it also respects the 5-group limit.
				rl := convert.ExpandStringList(os.Difference(ns).List())
				al := convert.ExpandStringList(ns.Difference(os).List())
				before, after := rl, []string(nil)
				if len(rl) == os.Len() && len(al) > 0 {
					before, after = rl[:len(rl)-1], rl[len(rl)-1:]
				}
				if len(before) > 0 {
					err := ecsService.LeaveSecurityGroups(d.Id(), before)
					if err != nil {
						return errs.WrapError(err)
					}
				}
				if len(al) > 0 {
					err := ecsService.JoinSecurityGroups(d.Id(), al)
					if err != nil {
						return errs.WrapError(err)
					}
				}
				if len(after) > 0 {
					err := ecsService.LeaveSecurityGroups(d.Id(), after)
					if err != nil {
						return errs.WrapError(err)
					}
				}
			} else {
				// Replace the whole security group set atomically via
				// ModifyInstanceAttribute.SecurityGroupIds. The incremental
				// LeaveSecurityGroups/JoinSecurityGroups pair cannot switch the
				// instance between normal and enterprise security groups, and a
				// failure between the two calls left the instance in a
				// half-updated group set.
				err := ecsService.ModifyInstanceSecurityGroups(d.Id(), convert.ExpandStringList(ns.List()), client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)))
				if err != nil {
					return errs.WrapError(err)
				}
			}
		}
	}

	if !d.IsNewResource() && (d.HasChange("system_disk_size") || d.HasChange("system_disk_auto_snapshot_policy_id") || d.HasChange("system_disk_name") ||
		d.HasChange("system_disk_description") || d.HasChange("system_disk_performance_level") || d.HasChange("system_disk_provisioned_iops") || d.HasChange("system_disk_bursting_enabled")) {
		disk, err := ecsService.DescribeEcsSystemDisk(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		if d.HasChange("system_disk_performance_level") || d.HasChange("system_disk_provisioned_iops") {
			action := "ModifyDiskSpec"
			var response map[string]interface{}
			request := map[string]interface{}{
				"RegionId": client.RegionId,
			}
			request["DiskId"] = disk["DiskId"].(string)
			if d.HasChange("system_disk_performance_level") {
				request["PerformanceLevel"] = d.Get("system_disk_performance_level")
			}

			if d.HasChange("system_disk_provisioned_iops") {
				if v, ok := d.GetOkExists("system_disk_provisioned_iops"); ok {
					request["ProvisionedIops"] = v
				}
			}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "Throttling.ConcurrentLimitExceeded"}) || helper.NeedRetry(err) {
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

			stateConf := helper.BuildStateConf([]string{}, []string{"Available", "In_use"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, ecsService.EcsDiskStateRefreshFunc(disk["DiskId"].(string), []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

		if d.HasChange("system_disk_size") {
			instance, errDesc := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...)
			if errDesc != nil {
				return errs.WrapError(errDesc)
			}

			request := ecs.CreateResizeDiskRequest()
			request.NewSize = requests.NewInteger(d.Get("system_disk_size").(int))
			if instance.Status == string(Stopped) {
				request.Type = "offline"
			} else {
				request.Type = "online"
			}
			request.DiskId = disk["DiskId"].(string)
			raw, err := client.EcsSdkRpc(request, ecs.CreateResizeDiskResponse())
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}
			logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		}

		if d.HasChange("system_disk_auto_snapshot_policy_id") {
			action := "ApplyAutoSnapshotPolicy"
			var response map[string]interface{}
			request := map[string]interface{}{
				"RegionId": client.RegionId,
			}
			request["autoSnapshotPolicyId"] = d.Get("system_disk_auto_snapshot_policy_id")
			request["diskIds"] = convert.ConvertListToJsonString([]interface{}{disk["DiskId"]})
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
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
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}

		if d.HasChange("system_disk_name") || d.HasChange("system_disk_description") || d.HasChange("system_disk_bursting_enabled") {
			var response map[string]interface{}
			modifyDiskAttributeReq := map[string]interface{}{
				"DiskId": disk["DiskId"],
			}
			modifyDiskAttributeReq["DiskName"] = d.Get("system_disk_name")
			modifyDiskAttributeReq["Description"] = d.Get("system_disk_description")
			if d.HasChange("system_disk_bursting_enabled") {
				if v, ok := d.GetOkExists("system_disk_bursting_enabled"); ok {
					modifyDiskAttributeReq["BurstingEnabled"] = v
				}
			}
			action := "ModifyDiskAttribute"
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, modifyDiskAttributeReq, false)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(action, response, modifyDiskAttributeReq)
				return nil
			})
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
	}

	run := false
	imageUpdate, err := modifyInstanceImage(d, meta, run)
	if err != nil {
		return errs.WrapError(err)
	}

	vpcUpdate, err := modifyVpcAttribute(d, meta, run)
	if err != nil {
		return errs.WrapError(err)
	}

	passwordUpdate, err := modifyInstanceAttribute(d, meta)
	if err != nil {
		return errs.WrapError(err)
	}

	if !d.IsNewResource() && d.HasChange("auto_release_time") {
		request := ecs.CreateModifyInstanceAutoReleaseTimeRequest()
		request.InstanceId = d.Id()
		request.RegionId = client.RegionId
		request.AutoReleaseTime = normalizeAutoReleaseTime(d.Get("auto_release_time").(string))
		_, err := client.EcsSdkRpc(request, ecs.CreateModifyInstanceAutoReleaseTimeResponse())
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
	}

	typeUpdate, err := modifyInstanceType(d, meta, run)
	if err != nil {
		return errs.WrapError(err)
	}

	cpuOptionsUpdate, err := modifyInstanceAttributeNeedStopped(d, meta, run)
	if err != nil {
		return errs.WrapError(err)
	}

	if err := modifyInstanceChargeType(d, meta, false); err != nil {
		return errs.WrapError(err)
	}

	target, targetExist := d.GetOk("status")
	statusUpdate := d.HasChange("status")
	if d.IsNewResource() && targetExist && target.(string) == string(Running) {
		statusUpdate = false
	}
	if imageUpdate || vpcUpdate || passwordUpdate || typeUpdate || cpuOptionsUpdate || statusUpdate {
		run = true
		instance, errDesc := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...)
		if errDesc != nil {
			return errs.WrapError(errDesc)
		}
		if statusUpdate && targetExist && target == string(Stopped) || instance.Status == string(Running) {
			stopRequest := ecs.CreateStopInstanceRequest()
			stopRequest.RegionId = client.RegionId
			stopRequest.InstanceId = d.Id()
			stopRequest.ForceStop = requests.NewBoolean(false)
			if v, ok := d.GetOk("stopped_mode"); ok {
				stopRequest.StoppedMode = v.(string)
			}
			err := retry.Retry(5*time.Minute, func() *retry.RetryError {
				raw, err := client.EcsSdkRpc(stopRequest, ecs.CreateStopInstanceResponse())
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"IncorrectInstanceStatus"}) {
						time.Sleep(time.Second)
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(stopRequest.GetActionName(), raw)
				return nil
			})
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), stopRequest.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}
			stateConf := helper.BuildStateConf([]string{"Pending", "Running", "Stopping"}, []string{"Stopped"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, ecsService.InstanceStateRefreshFunc(d.Id(), []string{}))

			if _, err = stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
		if _, err := modifyInstanceImage(d, meta, run); err != nil {
			return errs.WrapError(err)
		}

		if _, err := modifyVpcAttribute(d, meta, run); err != nil {
			return errs.WrapError(err)
		}

		startInstance := func() error {
			startRequest := ecs.CreateStartInstanceRequest()
			startRequest.InstanceId = d.Id()

			err := retry.Retry(5*time.Minute, func() *retry.RetryError {
				raw, err := client.EcsSdkRpc(startRequest, ecs.CreateStartInstanceResponse())
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"IncorrectInstanceStatus", "InvalidOperation.Conflict"}) || helper.NeedRetry(err) {
						time.Sleep(time.Second)
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(startRequest.GetActionName(), raw)
				return nil
			})

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), startRequest.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}
			// Start instance sometimes costs more than 8 minutes when os type is centos.
			stateConf := &retry.StateChangeConf{
				Pending:    []string{"Pending", "Starting", "Stopped"},
				Target:     []string{"Running"},
				Refresh:    ecsService.InstanceStateRefreshFunc(d.Id(), []string{}),
				Timeout:    d.Timeout(schema.TimeoutUpdate),
				Delay:      5 * time.Second,
				MinTimeout: 3 * time.Second,
			}

			if _, err = stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
			return nil
		}

		if deferredSecurityGroupIds != nil {
			// Combined vswitch_id + security_groups change: the vswitch
			// migration above has succeeded, so the instance now sits on the
			// target network and the atomic whole-set replacement can run
			// against the final network state (still stopped; the group
			// membership update does not require the instance to run).
			if err := ecsService.ModifyInstanceSecurityGroups(d.Id(), deferredSecurityGroupIds, client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate))); err != nil {
				if targetExist && target == string(Running) {
					// The vswitch migration already stopped the instance, so
					// leaving it stopped while returning the apply error
					// would silently diverge from the recorded power state;
					// restore power before failing the apply.
					if startErr := startInstance(); startErr != nil {
						logs.AddDebug("StartInstance after deferred security group failure", startErr)
					}
				}
				return errs.WrapError(err)
			}
		}

		if _, err := modifyInstanceType(d, meta, run); err != nil {
			return errs.WrapError(err)
		}

		if _, err := modifyInstanceAttributeNeedStopped(d, meta, run); err != nil {
			return errs.WrapError(err)
		}

		if targetExist && target == string(Running) {
			if err := startInstance(); err != nil {
				return err
			}
		}
	}

	if err := modifyInstanceNetworkSpec(d, meta); err != nil {
		return errs.WrapError(err)
	}

	// Only PrePaid instance can support modifying renewal attribute
	if !d.IsNewResource() && d.Get("instance_charge_type").(string) == string(PrePaid) &&
		(d.HasChange("renewal_status") || d.HasChange("auto_renew_period")) {
		status := d.Get("renewal_status").(string)
		request := ecs.CreateModifyInstanceAutoRenewAttributeRequest()
		request.InstanceId = d.Id()
		request.RenewalStatus = status

		if status == string(RenewAutoRenewal) {
			request.PeriodUnit = d.Get("period_unit").(string)
			request.Duration = requests.NewInteger(d.Get("auto_renew_period").(int))
		}

		// The instance charge type may not have fully taken effect on the billing/renewal
		// subsystem right after ModifyInstanceChargeType returns, so the auto renew call
		// can transiently fail; retry until the change is accepted.
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			raw, err := client.EcsSdkRpc(request, ecs.CreateModifyInstanceAutoRenewAttributeResponse())
			if err != nil {
				if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"ChargeTypeViolation", "IncorrectInstanceStatus"}) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("secondary_private_ips") {
		var response map[string]interface{}
		instance, err := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...)
		if err != nil {
			return errs.WrapError(err)
		}
		networkInterfaceId := ""
		for _, obj := range instance.NetworkInterfaces.NetworkInterface {
			if obj.Type == "Primary" {
				networkInterfaceId = obj.NetworkInterfaceId
				break
			}
		}
		oraw, nraw := d.GetChange("secondary_private_ips")
		remove := oraw.(*schema.Set).Difference(nraw.(*schema.Set)).List()
		create := nraw.(*schema.Set).Difference(oraw.(*schema.Set)).List()
		if len(remove) > 0 {
			action := "UnassignPrivateIpAddresses"
			request := map[string]interface{}{
				"RegionId":           client.RegionId,
				"NetworkInterfaceId": networkInterfaceId,
				"ClientToken":        helper.BuildClientToken(action),
			}

			for index, val := range remove {
				request[fmt.Sprintf("PrivateIpAddress.%d", index+1)] = val
			}

			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationConflict", "Operation.Conflict"}) {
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
			logs.AddDebug(action, response, request)
		}
		if len(create) > 0 {
			action := "AssignPrivateIpAddresses"
			request := map[string]interface{}{
				"RegionId":           client.RegionId,
				"NetworkInterfaceId": networkInterfaceId,
				"ClientToken":        helper.BuildClientToken(action),
			}
			for index, val := range create {
				request[fmt.Sprintf("PrivateIpAddress.%d", index+1)] = val
			}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationConflict", "Operation.Conflict"}) {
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

	}

	if d.HasChange("secondary_private_ip_address_count") {
		var response map[string]interface{}
		instance, err := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...)
		if err != nil {
			return errs.WrapError(err)
		}
		// query for the Primary NetworkInterfaceId
		networkInterfaceId := ""
		for _, obj := range instance.NetworkInterfaces.NetworkInterface {
			if obj.Type == "Primary" {
				networkInterfaceId = obj.NetworkInterfaceId
				break
			}
		}
		privateIpList := convert.ExpandStringList(d.Get("secondary_private_ips").(*schema.Set).List())
		oldIpsCount, newIpsCount := d.GetChange("secondary_private_ip_address_count")
		if oldIpsCount != nil && newIpsCount != nil && newIpsCount != len(privateIpList) {
			diff := newIpsCount.(int) - oldIpsCount.(int)
			if diff > 0 {
				action := "AssignPrivateIpAddresses"
				request := map[string]interface{}{
					"RegionId":                       client.RegionId,
					"NetworkInterfaceId":             networkInterfaceId,
					"ClientToken":                    helper.BuildClientToken(action),
					"SecondaryPrivateIpAddressCount": diff,
				}
				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
					response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
					if err != nil {
						if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationConflict"}) {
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
			if diff < 0 {
				diff *= -1
				action := "UnassignPrivateIpAddresses"
				request := map[string]interface{}{
					"RegionId":           client.RegionId,
					"NetworkInterfaceId": networkInterfaceId,
					"ClientToken":        helper.BuildClientToken(action),
				}
				for index, val := range privateIpList[:diff] {
					request[fmt.Sprintf("PrivateIpAddress.%d", index+1)] = val
				}
				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
					response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
					if err != nil {
						if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationConflict"}) {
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
				logs.AddDebug(action, response, request)
			}
		}
	}

	if !d.IsNewResource() && d.HasChange("deployment_set_id") {
		action := "ModifyInstanceDeployment"
		var response map[string]interface{}
		request := map[string]interface{}{
			"RegionId":    client.RegionId,
			"InstanceId":  d.Id(),
			"ClientToken": helper.BuildClientToken(action),
		}
		if v, ok := d.GetOk("deployment_set_id"); ok {
			request["DeploymentSetId"] = v
		}
		if v := d.Get("deployment_set_id"); len(v.(string)) == 0 {
			oldDeploymentSetId, _ := d.GetChange("deployment_set_id")
			request["DeploymentSetId"] = oldDeploymentSetId
			request["RemoveFromDeploymentSet"] = true
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("maintenance_time") || d.HasChange("maintenance_action") || d.HasChange("maintenance_notify") {
		var response map[string]interface{}
		action := "ModifyInstanceMaintenanceAttributes"
		request := map[string]interface{}{
			"RegionId":   client.RegionId,
			"InstanceId": []string{d.Id()},
		}

		maintenanceWindowsMaps := make([]map[string]interface{}, 0)
		for _, maintenanceWindows := range d.Get("maintenance_time").(*schema.Set).List() {
			maintenanceWindowsMap := make(map[string]interface{})
			maintenanceWindowsArg := maintenanceWindows.(map[string]interface{})

			if v, ok := maintenanceWindowsArg["start_time"].(string); ok && v != "" {
				maintenanceWindowsMap["StartTime"] = v
			}
			if v, ok := maintenanceWindowsArg["end_time"].(string); ok && v != "" {
				maintenanceWindowsMap["EndTime"] = v
			}

			maintenanceWindowsMaps = append(maintenanceWindowsMaps, maintenanceWindowsMap)
		}
		request["MaintenanceWindow"] = maintenanceWindowsMaps

		if v, ok := d.GetOk("maintenance_action"); ok {
			request["ActionOnMaintenance"] = v
		}
		if v, ok := d.GetOkExists("maintenance_notify"); ok {
			request["NotifyOnMaintenance"] = v
		}

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

	}

	if d.HasChange("http_endpoint") || d.HasChange("http_tokens") || d.HasChange("instance_metadata_tags") {
		var response map[string]interface{}
		action := "ModifyInstanceMetadataOptions"
		request := map[string]interface{}{
			"RegionId":   client.RegionId,
			"InstanceId": d.Id(),
		}

		if v, ok := d.GetOk("http_endpoint"); ok {
			request["HttpEndpoint"] = v
		} else {
			request["HttpEndpoint"] = "enabled"
		}
		if v, ok := d.GetOk("http_tokens"); ok {
			request["HttpTokens"] = v
		}
		if v, ok := d.GetOk("instance_metadata_tags"); ok {
			request["InstanceMetadataTags"] = v
		}

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

	}

	if !d.IsNewResource() && d.HasChange("ipv6_addresses") {
		var response map[string]interface{}
		instance, err := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...)
		if err != nil {
			return errs.WrapError(err)
		}

		networkInterfaceId := ""
		for _, obj := range instance.NetworkInterfaces.NetworkInterface {
			if obj.Type == "Primary" {
				networkInterfaceId = obj.NetworkInterfaceId
				break
			}
		}

		oldIpv6Addresses, newIpv6Addresses := d.GetChange("ipv6_addresses")
		removed := oldIpv6Addresses.(*schema.Set).Difference(newIpv6Addresses.(*schema.Set)).List()
		added := newIpv6Addresses.(*schema.Set).Difference(oldIpv6Addresses.(*schema.Set)).List()

		if len(removed) > 0 {
			action := "UnassignIpv6Addresses"

			unassignIpv6AddressesReq := map[string]interface{}{
				"RegionId":           client.RegionId,
				"ClientToken":        helper.BuildClientToken("UnassignIpv6Addresses"),
				"NetworkInterfaceId": networkInterfaceId,
				"Ipv6Address":        removed,
			}

			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, unassignIpv6AddressesReq, true)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, unassignIpv6AddressesReq)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}

		if len(added) > 0 {
			action := "AssignIpv6Addresses"

			assignIpv6AddressesReq := map[string]interface{}{
				"RegionId":           client.RegionId,
				"ClientToken":        helper.BuildClientToken("AssignIpv6Addresses"),
				"NetworkInterfaceId": networkInterfaceId,
				"Ipv6Address":        added,
			}

			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, assignIpv6AddressesReq, true)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, assignIpv6AddressesReq)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}

	}

	if !d.IsNewResource() && d.HasChange("key_name") {
		var response map[string]interface{}
		instance, err := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...)
		if err != nil {
			return errs.WrapError(err)
		}

		oldEntry, newEntry := d.GetChange("key_name")
		oldKeyName := oldEntry.(string)
		newKeyName := newEntry.(string)

		if oldKeyName != "" {
			action := "DetachKeyPair"

			detachKeyPairReq := map[string]interface{}{
				"RegionId":    client.RegionId,
				"InstanceIds": convert.ConvertListToJsonString([]interface{}{d.Id()}),
				"KeyPairName": oldKeyName,
			}

			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, detachKeyPairReq, true)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, detachKeyPairReq)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}

		if newKeyName != "" {
			action := "AttachKeyPair"

			attachKeyPairReq := map[string]interface{}{
				"RegionId":    client.RegionId,
				"InstanceIds": convert.ConvertListToJsonString([]interface{}{d.Id()}),
				"KeyPairName": newKeyName,
			}

			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, attachKeyPairReq, true)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, attachKeyPairReq)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}

		if instance.Status == "Stopped" {
			err := ecsService.StartEcsInstance(d.Id())
			if err != nil {
				return errs.WrapError(err)
			}
		}

		if instance.Status == "Running" {
			err := ecsService.RebootEcsInstance(d.Id())
			if err != nil {
				return errs.WrapError(err)
			}
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, ecsService.InstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update := false
	var response map[string]interface{}
	modifyInstanceAttachmentAttributesReq := map[string]interface{}{
		"RegionId":   client.RegionId,
		"InstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("private_pool_options_match_criteria") {
		update = true
	}
	if v, ok := d.GetOk("private_pool_options_match_criteria"); ok {
		modifyInstanceAttachmentAttributesReq["PrivatePoolOptions.MatchCriteria"] = v
	}

	if !d.IsNewResource() && d.HasChange("private_pool_options_id") {
		update = true
	}
	if v, ok := d.GetOk("private_pool_options_id"); ok && fmt.Sprint(modifyInstanceAttachmentAttributesReq["PrivatePoolOptions.MatchCriteria"]) != "None" {
		modifyInstanceAttachmentAttributesReq["PrivatePoolOptions.Id"] = v
	}

	if update {
		action := "ModifyInstanceAttachmentAttributes"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, modifyInstanceAttachmentAttributesReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyInstanceAttachmentAttributesReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

	}

	if !d.IsNewResource() && d.HasChange("role_name") {
		var response map[string]interface{}

		oldEntry, newEntry := d.GetChange("role_name")
		oldRoleName := oldEntry.(string)
		newRoleName := newEntry.(string)

		if oldRoleName != "" {
			action := "DetachInstanceRamRole"

			detachInstanceRamRoleReq := map[string]interface{}{
				"RegionId":    client.RegionId,
				"InstanceIds": convert.ConvertListToJsonString([]interface{}{d.Id()}),
				"RamRoleName": oldRoleName,
			}

			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, detachInstanceRamRoleReq, true)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, detachInstanceRamRoleReq)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}

		if newRoleName != "" {
			action := "AttachInstanceRamRole"

			attachInstanceRamRoleReq := map[string]interface{}{
				"RegionId":    client.RegionId,
				"InstanceIds": convert.ConvertListToJsonString([]interface{}{d.Id()}),
				"RamRoleName": newRoleName,
			}

			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, attachInstanceRamRoleReq, true)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, attachInstanceRamRoleReq)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, ecsService.InstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	d.Partial(false)

	return resourceAliCloudInstanceRead(d, meta)
}

func resourceAliCloudInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	ecsService := Service{client}

	if d.Get("instance_charge_type").(string) == string(PrePaid) {
		force := d.Get("force_delete").(bool)
		if !force {
			return errs.WrapError(errs.Error("Please convert 'PrePaid' instance to 'PostPaid' or set 'force_delete' as true before deleting 'PrePaid' instance."))
		} else if err := modifyInstanceChargeType(d, meta, force); err != nil {
			return errs.WrapError(err)
		}
	}
	stopRequest := ecs.CreateStopInstanceRequest()
	stopRequest.InstanceId = d.Id()
	stopRequest.ForceStop = requests.NewBoolean(true)

	deleteRequest := ecs.CreateDeleteInstanceRequest()
	deleteRequest.InstanceId = d.Id()
	deleteRequest.Force = requests.NewBoolean(true)

	wait := helper.IncrementalWait(1*time.Second, 1*time.Second)
	err := retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		raw, err := client.EcsSdkRpc(deleteRequest, ecs.CreateDeleteInstanceResponse())
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"IncorrectInstanceStatus", "DependencyViolation.RouteEntry", "IncorrectInstanceStatus.Initializing"}) {
				return retry.RetryableError(err)
			}
			if errs.IsExpectedErrors(err, []string{errs.Throttling, "LastTokenProcessing"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(deleteRequest.GetActionName(), raw)
		return nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, errs.EcsNotFound) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), deleteRequest.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}

	stateConf := helper.BuildStateConf([]string{"Pending", "Running", "Stopped", "Stopping"}, []string{}, d.Timeout(schema.TimeoutDelete), 10*time.Second, ecsService.InstanceStateRefreshFunc(d.Id(), []string{}))

	if _, err = stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

// resourceAliCloudInstanceCustomizeDiff turns an image_id change into a replacement when the
// provider is configured with features.ecs_instance.replace_on_image_update. Without it, such a
// change is applied in place by modifyInstanceImage, which the plan can only describe as an update.
// It also rejects additional_attributes configurations whose merge with the provider defaults
// exceeds the 10 AdditionalAttributes items DescribeInstances accepts.
func resourceAliCloudInstanceCustomizeDiff(ctx context.Context, diff *schema.ResourceDiff, meta interface{}) error {
	// The provider always merges the defaults into the query, so the user budget
	// is what remains of the 10 items DescribeInstances accepts.
	if v, ok := diff.GetOk("additional_attributes"); ok {
		merged := unionInstanceAdditionalAttributes(convert.ExpandStringList(v.(*schema.Set).List()))
		if len(merged) > 10 {
			return fmt.Errorf("additional_attributes: merged with the provider defaults the request would carry %d AdditionalAttributes items %v, but DescribeInstances accepts at most 10, so at most 5 values outside the defaults can be configured", len(merged), merged)
		}
	}

	client, ok := meta.(*tfclient.AliyunClient)
	if !ok || client == nil || !client.Features.EcsInstance.ReplaceOnImageUpdate {
		return nil
	}
	// Nothing to force on create. This also terminates the second, state-less diff pass that
	// ForceNew triggers, where Id() is empty and RequiresNew has already been carried over.
	if diff.Id() == "" {
		return nil
	}
	// ForceNew reports an error when the key it is given is not changing. A new image_id that is only
	// known at apply time cannot be compared either, so it is left to the in place path: a plan
	// cannot report a replacement for a value it does not have yet.
	if !diff.HasChange("image_id") || !diff.NewValueKnown("image_id") {
		return nil
	}
	oldRaw, newRaw := diff.GetChange("image_id")
	oldImageId, _ := oldRaw.(string)
	newImageId, _ := newRaw.(string)
	// image_id is Optional+Computed, so an empty side is a value the API filled in - for an instance
	// created from a launch template, for example - rather than user intent.
	if oldImageId == "" || newImageId == "" || oldImageId == newImageId {
		return nil
	}
	return diff.ForceNew("image_id")
}

func modifyInstanceChargeType(d *schema.ResourceData, meta interface{}, forceDelete bool) error {
	if d.IsNewResource() {
		d.Partial(false)
		return nil
	}

	client := meta.(*tfclient.AliyunClient)
	ecsService := Service{client}
	chargeType := d.Get("instance_charge_type").(string)
	if d.HasChange("instance_charge_type") || forceDelete {
		if forceDelete {
			chargeType = string(PostPaid)
		}
		request := ecs.CreateModifyInstanceChargeTypeRequest()
		request.InstanceIds = convert.ConvertListToJsonString(append(make([]interface{}, 0, 1), d.Id()))
		request.IncludeDataDisks = requests.NewBoolean(d.Get("include_data_disks").(bool))
		request.AutoPay = requests.NewBoolean(true)
		request.DryRun = requests.NewBoolean(d.Get("dry_run").(bool))
		request.ClientToken = helper.BuildClientToken(request.GetActionName())
		if chargeType == string(PrePaid) {
			if v, ok := d.GetOk("period"); ok {
				request.Period = requests.NewInteger(v.(int))
			}
			request.PeriodUnit = d.Get("period_unit").(string)
		}
		request.InstanceChargeType = chargeType
		if err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			raw, err := client.EcsSdkRpc(request, ecs.CreateModifyInstanceChargeTypeResponse())
			if err != nil {
				if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"InternalError"}) {
					time.Sleep(3 * time.Second)
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
			return nil
		}); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		// Wait for instance charge type has been changed
		if err := retry.Retry(5*time.Minute, func() *retry.RetryError {
			if instance, err := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...); err != nil {
				return retry.NonRetryableError(err)
			} else if instance.InstanceChargeType == chargeType {
				return nil
			}
			return retry.RetryableError(errs.Error("Waitting for instance %s to be %s timeout.", d.Id(), chargeType))
		}); err != nil {
			return errs.WrapError(err)
		}

		return nil
	}

	return nil
}

func modifyInstanceImage(d *schema.ResourceData, meta interface{}, run bool) (bool, error) {
	if d.IsNewResource() {
		d.Partial(false)
		return false, nil
	}
	client := meta.(*tfclient.AliyunClient)
	ecsService := Service{client}
	update := false
	if d.HasChange("image_id") {
		update = true
		if !run {
			return update, nil
		}
		instance, err := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...)
		if err != nil {
			return update, errs.WrapError(err)
		}
		keyPairName := instance.KeyPairName
		request := ecs.CreateReplaceSystemDiskRequest()
		request.InstanceId = d.Id()
		request.ImageId = d.Get("image_id").(string)
		request.SystemDiskSize = requests.NewInteger(d.Get("system_disk_size").(int))
		if v, ok := d.GetOk("system_disk_encrypted"); ok {
			request.Encrypted = requests.NewBoolean(v.(bool))
		}
		if v, ok := d.GetOk("system_disk_encrypt_algorithm"); ok {
			request.EncryptAlgorithm = v.(string)
		}
		if v, ok := d.GetOk("security_enhancement_strategy"); ok {
			request.SecurityEnhancementStrategy = v.(string)
		}
		if v, ok := d.GetOk("password"); ok {
			request.Password = v.(string)
		}
		if v, ok := d.GetOkExists("password_inherit"); ok {
			request.PasswordInherit = requests.NewBoolean(v.(bool))
		}
		if v, ok := d.GetOk("system_disk_kms_key_id"); ok {
			request.KMSKeyId = v.(string)
		}
		request.ClientToken = helper.BuildClientToken(request.GetActionName())
		raw, err := client.EcsSdkRpc(request, ecs.CreateReplaceSystemDiskResponse())
		if err != nil {
			return update, errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		response, _ := raw.(*ecs.ReplaceSystemDiskResponse)
		d.Set("system_disk_id", response.DiskId)
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		// Ensure instance's image has been replaced successfully.
		timeout := DefaultTimeoutMedium
		for {
			instance, errDesc := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...)
			if errDesc != nil {
				return update, errs.WrapError(errDesc)
			}
			disk, err := ecsService.DescribeInstanceSystemDisk(d.Id(), "", d.Get("system_disk_id").(string))
			if err != nil {
				return update, errs.WrapError(err)
			}

			if instance.ImageId == d.Get("image_id") && disk.Size == d.Get("system_disk_size").(int) {
				break
			}
			time.Sleep(helper.DefaultIntervalShort * time.Second)

			timeout = timeout - helper.DefaultIntervalShort
			if timeout <= 0 {
				return update, errs.WrapError(errs.GetTimeErrorFromString(fmt.Sprintf("Replacing instance %s system disk timeout.", d.Id())))
			}
		}

		// After updating image, it need to re-attach key pair
		if keyPairName != "" {
			if err := ecsService.AttachKeyPair(keyPairName, []interface{}{d.Id()}); err != nil {
				return update, errs.WrapError(err)
			}
		}
	}
	return update, nil
}

func modifyInstanceAttribute(d *schema.ResourceData, meta interface{}) (bool, error) {
	if d.IsNewResource() {
		d.Partial(false)
		return false, nil
	}

	update := false
	reboot := false
	client := meta.(*tfclient.AliyunClient)
	var response map[string]interface{}
	action := "ModifyInstanceAttribute"
	request := make(map[string]interface{})
	var err error

	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	request["InstanceId"] = d.Id()

	if d.HasChange("instance_name") {
		request["InstanceName"] = d.Get("instance_name").(string)
		update = true
	}

	if d.HasChange("description") {
		request["Description"] = d.Get("description").(string)
		update = true
	}

	if d.HasChange("user_data") {
		v := d.Get("user_data")
		_, base64DecodeError := base64.StdEncoding.DecodeString(v.(string))
		if base64DecodeError == nil {
			request["UserData"] = v.(string)
		} else {
			request["UserData"] = base64.StdEncoding.EncodeToString([]byte(v.(string)))
		}

		update = true
		reboot = true
	}

	if d.HasChange("host_name") {
		request["HostName"] = d.Get("host_name").(string)
		update = true
		reboot = true
	}

	if d.HasChange("password") || d.HasChange("kms_encrypted_password") {
		if v := d.Get("password").(string); v != "" {
			request["Password"] = v
			update = true
			reboot = true
		}
		if v := d.Get("kms_encrypted_password").(string); v != "" {
			kmsService := KmsService{meta.(*tfclient.AliyunClient)}
			decryptResp, err := kmsService.Decrypt(v, d.Get("kms_encryption_context").(map[string]interface{}))
			if err != nil {
				return reboot, errs.WrapError(err)
			}
			request["Password"] = decryptResp
			update = true
			reboot = true
		}
	}

	if d.HasChange("deletion_protection") {

		if v, ok := d.GetOkExists("deletion_protection"); ok {
			request["DeletionProtection"] = v
		}
		update = true
	}

	if d.HasChange("credit_specification") {
		request["CreditSpecification"] = d.Get("credit_specification").(string)
		update = true
	}

	if d.HasChange("enable_jumbo_frame") {

		if v, ok := d.GetOkExists("enable_jumbo_frame"); ok {
			request["EnableJumboFrame"] = v
		}

		update = true
	}

	if d.HasChange("enable_network_encryption") {

		if v, ok := d.GetOkExists("enable_network_encryption"); ok {
			request["EnableNetworkEncryption"] = v
		}

		update = true
	}

	if update {
		wait := helper.IncrementalWait(1*time.Minute, 1*time.Minute)
		err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
			response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"InvalidChargeType.ValueNotSupported"}) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)

		if err != nil {
			return reboot, errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_instance", action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return reboot, nil
}

func modifyVpcAttribute(d *schema.ResourceData, meta interface{}, run bool) (bool, error) {
	if d.IsNewResource() {
		d.Partial(false)
		return false, nil
	}

	update := false
	request := ecs.CreateModifyInstanceVpcAttributeRequest()
	request.InstanceId = d.Id()
	request.VSwitchId = d.Get("vswitch_id").(string)

	if d.HasChange("vswitch_id") {
		update = true
		if d.Get("vswitch_id").(string) == "" {
			return update, errs.WrapError(errs.Error("Field 'vswitch_id' is required when modifying the instance VPC attribute."))
		}
	}

	if request.VSwitchId != "" && d.HasChange("private_ip") {
		request.PrivateIpAddress = d.Get("private_ip").(string)
		update = true
	}

	if d.HasChange("vpc_id") {
		update = true

		if v, ok := d.GetOk("vpc_id"); ok {
			request.VpcId = v.(string)
		}

		if v, ok := d.GetOk("security_groups"); ok {
			securityGroupIds := convert.ExpandStringList(v.(*schema.Set).List())
			if len(securityGroupIds) > 0 {
				request.SecurityGroupId = &securityGroupIds
			}
		}
	}

	if !run {
		return update, nil
	}

	if update {
		client := meta.(*tfclient.AliyunClient)
		err := retry.Retry(1*time.Minute, func() *retry.RetryError {
			raw, err := client.EcsSdkRpc(request, ecs.CreateModifyInstanceVpcAttributeResponse())
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationConflict"}) {
					time.Sleep(1 * time.Second)
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
			return nil
		})

		if err != nil {
			return update, errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		ecsService := Service{client}
		if err := ecsService.WaitForVpcAttributesChanged(d.Id(), request.VSwitchId, request.PrivateIpAddress); err != nil {
			return update, errs.WrapError(err)
		}

	}

	return update, nil
}

func modifyInstanceType(d *schema.ResourceData, meta interface{}, run bool) (bool, error) {
	if d.IsNewResource() {
		d.Partial(false)
		return false, nil
	}
	client := meta.(*tfclient.AliyunClient)
	ecsService := Service{client}
	update := false
	if d.HasChange("instance_type") {
		update = true
		if !run {
			return update, nil
		}
		// Ensure instance_type is valid
		//zoneId, validZones, err := ecsService.DescribeAvailableResources(d, meta, InstanceTypeResource)
		//if err != nil {
		//	return update, WrapError(err)
		//}
		//if err = ecsService.InstanceTypeValidation(d.Get("instance_type").(string), zoneId, validZones); err != nil {
		//	return update, WrapError(err)
		//}

		// There should use the old instance charge type to decide API method because of instance_charge_type will be updated at last step
		oldCharge, _ := d.GetChange("instance_charge_type")
		if oldCharge.(string) == string(PrePaid) {
			request := ecs.CreateModifyPrepayInstanceSpecRequest()
			request.InstanceId = d.Id()
			request.InstanceType = d.Get("instance_type").(string)
			if v, ok := d.GetOk("operator_type"); ok {
				request.OperatorType = v.(string)
			}

			err := retry.Retry(6*time.Minute, func() *retry.RetryError {
				raw, err := client.EcsSdkRpc(request, ecs.CreateModifyPrepayInstanceSpecResponse())
				if err != nil {
					if errs.IsExpectedErrors(err, []string{errs.Throttling}) {
						time.Sleep(5 * time.Second)
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
				return nil
			})
			if err != nil {
				return update, errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}
		} else {
			//An instance that was successfully modified once cannot be modified again within 5 minutes.
			request := ecs.CreateModifyInstanceSpecRequest()
			request.InstanceId = d.Id()
			request.InstanceType = d.Get("instance_type").(string)
			request.ClientToken = helper.BuildClientToken(request.GetActionName())

			err := retry.Retry(6*time.Minute, func() *retry.RetryError {
				args := *request
				raw, err := client.EcsSdkRpc(&args, ecs.CreateModifyInstanceSpecResponse())
				if err != nil {
					if errs.IsExpectedErrors(err, []string{errs.Throttling}) {
						time.Sleep(10 * time.Second)
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
				return nil
			})
			if err != nil {
				return update, errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}
		}

		// Ensure instance's type has been replaced successfully.
		timeout := DefaultTimeoutMedium
		for {
			instance, err := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...)

			if err != nil {
				return update, errs.WrapError(err)
			}

			if instance.InstanceType == d.Get("instance_type").(string) {
				break
			}

			timeout = timeout - helper.DefaultIntervalShort
			if timeout <= 0 {
				return update, errs.WrapErrorf(err, errs.WaitTimeoutMsg, d.Id(), helper.GetFunc(1), timeout, instance.InstanceType, d.Get("instance_type"), errs.ProviderERROR)
			}

			time.Sleep(helper.DefaultIntervalShort * time.Second)
		}
	}
	return update, nil
}

func modifyInstanceAttributeNeedStopped(d *schema.ResourceData, meta interface{}, run bool) (bool, error) {
	if d.IsNewResource() {
		d.Partial(false)
		return false, nil
	}

	update := false
	reboot := false
	client := meta.(*tfclient.AliyunClient)
	var response map[string]interface{}
	action := "ModifyInstanceAttribute"
	request := make(map[string]interface{})
	var err error

	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	request["InstanceId"] = d.Id()

	if d.HasChange("cpu_options") {

		if coreCount, ok := d.GetOkExists("cpu_options.0.core_count"); ok {
			request["CpuOptions.Core"] = coreCount
		}

		if threadsPerCore, ok := d.GetOkExists("cpu_options.0.threads_per_core"); ok {
			request["CpuOptions.ThreadsPerCore"] = threadsPerCore
		}

		if topologyType, ok := d.GetOk("cpu_options.0.topology_type"); ok {
			request["CpuOptions.TopologyType"] = topologyType
		}

		update = true
	}

	if d.HasChange("enable_high_density_mode") {
		request["AdditionalInfo.EnableHighDensityMode"] = d.Get("enable_high_density_mode")
		update = true
	}

	if !run {
		return update, nil
	}

	if update {
		wait := helper.IncrementalWait(1*time.Minute, 1*time.Minute)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"InvalidChargeType.ValueNotSupported"}) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)

		if err != nil {
			return reboot, errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_instance", action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return reboot, nil
}

func modifyInstanceNetworkSpec(d *schema.ResourceData, meta interface{}) error {
	if d.IsNewResource() {
		d.Partial(false)
		return nil
	}

	allocate := false
	update := false
	request := ecs.CreateModifyInstanceNetworkSpecRequest()
	request.InstanceId = d.Id()
	request.ClientToken = helper.BuildClientToken(request.GetActionName())

	if d.HasChange("internet_charge_type") {
		request.NetworkChargeType = d.Get("internet_charge_type").(string)
		update = true
	}

	if d.HasChange("internet_max_bandwidth_out") {
		o, n := d.GetChange("internet_max_bandwidth_out")
		if o.(int) <= 0 && n.(int) > 0 {
			allocate = true
		}
		request.InternetMaxBandwidthOut = requests.NewInteger(n.(int))
		update = true
	}

	if d.HasChange("internet_max_bandwidth_in") {
		request.InternetMaxBandwidthIn = requests.NewInteger(d.Get("internet_max_bandwidth_in").(int))
		update = true
	}

	//An instance that was successfully modified once cannot be modified again within 5 minutes.
	wait := helper.IncrementalWait(2*time.Second, 2*time.Second)
	client := meta.(*tfclient.AliyunClient)
	if update {
		if err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			raw, err := client.EcsSdkRpc(request, ecs.CreateModifyInstanceNetworkSpecResponse())
			if err != nil {
				if errs.IsExpectedErrors(err, []string{errs.Throttling, "LastOrderProcessing", "LastRequestProcessing", "LastTokenProcessing"}) {
					wait()
					return retry.RetryableError(err)
				}
				if errs.IsExpectedErrors(err, []string{"InternalError", "UnknownError"}) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
			return nil
		}); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		ecsService := Service{client: client}

		deadline := time.Now().Add(DefaultTimeout * time.Second)
		for {
			instance, err := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...)
			if err != nil {
				return errs.WrapError(err)
			}

			if instance.InternetMaxBandwidthOut == d.Get("internet_max_bandwidth_out").(int) &&
				instance.InternetChargeType == d.Get("internet_charge_type").(string) {
				break
			}

			if time.Now().After(deadline) {
				return errs.WrapError(errs.Error(`Wait for internet update timeout! Expected internet_charge_type value %s, get %s
					expect internet_max_bandwidth_out value %d, get %d`,
					d.Get("internet_charge_type").(string), instance.InternetChargeType, d.Get("internet_max_bandwidth_out").(int),
					instance.InternetMaxBandwidthOut))
			}

			time.Sleep(1 * time.Second)
		}

		// For PrePaid instance modify internet_max_bandwidth_out
		deadline = time.Now().Add(DefaultTimeout * time.Second)
		if d.Get("instance_charge_type").(string) == string(PrePaid) && d.Get("internet_max_bandwidth_out").(int) > 0 {
			for {
				instance, err := ecsService.DescribeInstance(d.Id(), instanceDescribeAdditionalAttributes(d)...)
				if err != nil {
					return errs.WrapError(err)
				}

				if len(instance.PublicIpAddress.IpAddress) > 0 {
					break
				}

				if time.Now().After(deadline) {
					return errs.WrapError(errs.Error(`Wait for PrePaid internet update timeout! Expected public_ip's length %d, got %d`, 1, len(instance.PublicIpAddress.IpAddress)))
				}

				time.Sleep(1 * time.Second)
			}
		}

		/**
		Only PostPaid Instance need to call AllocatePublicIpAddress
		https://www.alibabacloud.com/help/en/ecs/developer-reference/api-ecs-2014-05-26-modifyinstancenetworkspec
		*/
		if allocate && d.Get("instance_charge_type").(string) == string(PostPaid) {
			request := ecs.CreateAllocatePublicIpAddressRequest()
			request.InstanceId = d.Id()
			raw, err := client.EcsSdkRpc(request, ecs.CreateAllocatePublicIpAddressResponse())
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}
			logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		}
	}
	return nil
}
