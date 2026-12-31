package ecs

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	rpcutil "github.com/alibabacloud-go/tea-rpc-utils/service"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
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

func resourceAliCloudEcsLaunchTemplate() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudEcsLaunchTemplateCreate,
		Read:   resourceAliCloudEcsLaunchTemplateRead,
		Update: resourceAliCloudEcsLaunchTemplateUpdate,
		Delete: resourceAliCloudEcsLaunchTemplateDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceAliCloudEcsLaunchTemplateImport,
		},
		Schema: map[string]*schema.Schema{
			"auto_renew": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"auto_renew_period": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"auto_release_time": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"data_disks": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"category": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"delete_with_instance": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"description": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.All(validators.StringLenBetween(2, 256), validators.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\".")),
						},
						"encrypted": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"name": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.All(validators.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\"."), validators.StringMatch(regexp.MustCompile(`^[a-zA-Z\p{Han}][a-zA-Z\p{Han}_0-9\-\.\:]{1,127}$`), `It can contain A-Z, a-z, Chinese characters, numbers, periods (.), colons (:), underscores (_), and hyphens (-).`)),
						},
						"performance_level": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"size": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"snapshot_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"device": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"kms_key_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"deployment_set_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"description": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.All(validators.StringLenBetween(2, 256), validators.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\".")),
			},
			"enable_vm_os_config": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"host_name": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.All(validators.StringDoesNotMatch(regexp.MustCompile(`(^\..*)|(^\-.*)|(.*\-$)|(.*\.$)`), "It cannot begin or end with period (.), hyphen (-).")),
			},
			"image_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"image_owner_alias": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"system", "self", "others", "marketplace", ""}, false),
				Default:      "",
			},
			"instance_charge_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"PostPaid", "PrePaid"}, false),
			},
			"instance_name": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.All(validators.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\"."), validators.StringMatch(regexp.MustCompile(`^[a-zA-Z\p{Han}][a-zA-Z\p{Han}_0-9\-\.\:\,\[\]]{1,127}$`), `It must begin with an English or a Chinese character. It can contain A-Z, a-z, Chinese characters, numbers, colons (:), underscores (_), periods (.), commas (,), brackets ([]), and hyphens (-).`)),
			},
			"instance_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile(`^ecs\..*`), "prefix must be 'ecs.'"),
			},
			"internet_charge_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"PayByBandwidth", "PayByTraffic"}, false),
			},
			"internet_max_bandwidth_in": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"internet_max_bandwidth_out": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntBetween(0, 100),
			},
			"io_optimized": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"none", "optimized"}, false),
			},
			"key_pair_name": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringLenBetween(2, 128),
			},
			"launch_template_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ForceNew:      true,
				ConflictsWith: []string{"name"},
			},
			"name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ForceNew:      true,
				Deprecated:    "Field 'name' has been deprecated from provider version 1.120.0. New field 'launch_template_name' instead.",
				ConflictsWith: []string{"launch_template_name"},
			},
			// lintignore: S018
			"network_interfaces": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"description": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.All(validators.StringLenBetween(2, 256), validators.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\".")),
						},
						"instance_type": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"Primary", "Secondary"}, false),
						},
						"name": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.All(validators.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\"."), validators.StringMatch(regexp.MustCompile(`^[a-zA-Z\p{Han}][a-zA-Z\p{Han}_0-9\-\.\:]{1,127}$`), `It can contain A-Z, a-z, Chinese characters, numbers, periods (.), colons (:), underscores (_), and hyphens (-).`)),
						},
						"network_interface_traffic_mode": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"Standard", "HighPerformance"}, false),
						},
						"primary_ip": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.IsIPAddress,
						},
						"security_group_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"vswitch_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"delete_on_release": {
							Type:     schema.TypeBool,
							Optional: true,
						},
					},
				},
				MaxItems: 1,
			},
			"network_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"classic", "vpc"}, false),
			},
			"password_inherit": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"period": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"period_unit": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"private_ip_address": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"ram_role_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"security_enhancement_strategy": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Active", "Deactive"}, false),
			},
			"security_group_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"security_group_ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"security_options": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enable_secure_boot": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"trusted_system_mode": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"vTPM"}, false),
						},
					},
				},
			},
			"spot_duration": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"0", "1", "2", "3", "4", "5", "6"}, false),
				Default:      "1",
			},
			"spot_price_limit": {
				Type:     schema.TypeFloat,
				Optional: true,
			},
			"spot_strategy": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"NoSpot", "SpotAsPriceGo", "SpotWithPriceLimit"}, false),
			},
			// lintignore: S018
			"system_disk": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 1,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"category": {
							Type:          schema.TypeString,
							Optional:      true,
							Computed:      true,
							ValidateFunc:  validators.StringInSlice([]string{"all", "cloud", "ephemeral_ssd", "cloud_essd", "cloud_efficiency", "cloud_ssd", "local_disk"}, false),
							ConflictsWith: []string{"system_disk_category"},
						},
						"delete_with_instance": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  true,
						},
						"description": {
							Type:          schema.TypeString,
							Optional:      true,
							Computed:      true,
							ValidateFunc:  validation.All(validators.StringLenBetween(2, 256), validators.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\".")),
							ConflictsWith: []string{"system_disk_description"},
						},
						"iops": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"name": {
							Type:          schema.TypeString,
							Optional:      true,
							Computed:      true,
							ValidateFunc:  validation.All(validators.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\"."), validators.StringMatch(regexp.MustCompile(`^[a-zA-Z\p{Han}][a-zA-Z\p{Han}_0-9\-\.\:]{1,127}$`), `It can contain A-Z, a-z, Chinese characters, numbers, periods (.), colons (:), underscores (_), and hyphens (-).`)),
							ConflictsWith: []string{"system_disk_name"},
						},
						"performance_level": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"PL0", "PL1", "PL2", "PL3"}, false),
						},
						"size": {
							Type:          schema.TypeInt,
							Optional:      true,
							Computed:      true,
							ConflictsWith: []string{"system_disk_size"},
						},
						"encrypted": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"kms_key_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"tags":          tags.TagsSchema(),
			"template_tags": tags.TagsSchema(),
			"template_resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"default_version_number": {
				Type:          schema.TypeInt,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"update_default_version_number"},
				ValidateFunc:  validation.IntAtLeast(1),
			},
			"update_default_version_number": {
				Type:          schema.TypeBool,
				Optional:      true,
				ConflictsWith: []string{"default_version_number"},
			},
			"latest_version_number": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"user_data": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"userdata"},
			},
			"userdata": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				Deprecated:    "Field 'userdata' has been deprecated from provider version 1.120.0. New field 'user_data' instead.",
				ConflictsWith: []string{"user_data"},
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"version_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"http_endpoint": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"http_tokens": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"http_put_response_hop_limit": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"image_options": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"login_as_non_root": {
							Type:     schema.TypeBool,
							Optional: true,
						},
					},
				},
			},
			"system_disk_category": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validators.StringInSlice([]string{"all", "cloud", "ephemeral_ssd", "cloud_essd", "cloud_efficiency", "cloud_ssd", "local_disk"}, false),
				Deprecated:    "Field 'system_disk_category' has been deprecated from provider version 1.120.0. New field 'system_disk' instead.",
				ConflictsWith: []string{"system_disk"},
			},
			"system_disk_description": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validation.All(validators.StringLenBetween(2, 256), validators.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\".")),
				Deprecated:    "Field 'system_disk_description' has been deprecated from provider version 1.120.0. New field 'system_disk' instead.",
				ConflictsWith: []string{"system_disk"},
			},
			"system_disk_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validation.All(validators.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\"."), validators.StringMatch(regexp.MustCompile(`^[a-zA-Z\p{Han}][a-zA-Z\p{Han}_0-9\-\.\:]{1,127}$`), `It can contain A-Z, a-z, Chinese characters, numbers, periods (.), colons (:), underscores (_), and hyphens (-).`)),
				Deprecated:    "Field 'system_disk_name' has been deprecated from provider version 1.120.0. New field 'system_disk' instead.",
				ConflictsWith: []string{"system_disk"},
			},
			"system_disk_size": {
				Type:          schema.TypeInt,
				Optional:      true,
				Computed:      true,
				Deprecated:    "Field 'system_disk_size' has been deprecated from provider version 1.120.0. New field 'system_disk' instead.",
				ConflictsWith: []string{"system_disk"},
			},
		},
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, i interface{}) error {
			if err := validateLaunchTemplatePrimaryNetworkInterface(diff.GetRawConfig()); err != nil {
				return err
			}
			if diff.Id() == "" {
				return nil
			}
			versionTriggers := []string{
				"auto_release_time", "data_disks", "deployment_set_id", "description",
				"enable_vm_os_config", "host_name", "image_id", "image_owner_alias",
				"instance_charge_type", "instance_name", "instance_type", "internet_charge_type",
				"internet_max_bandwidth_in", "internet_max_bandwidth_out", "io_optimized",
				"key_pair_name", "launch_template_name", "name", "network_interfaces",
				"network_type", "password_inherit", "period", "private_ip_address",
				"ram_role_name", "resource_group_id", "security_enhancement_strategy",
				"security_group_id", "security_group_ids", "security_options", "spot_duration", "spot_price_limit",
				"spot_strategy", "system_disk", "system_disk_category", "system_disk_description",
				"system_disk_name", "system_disk_size", "tags", "user_data", "userdata",
				"vswitch_id", "version_description", "vpc_id", "zone_id",
				"http_endpoint", "http_tokens", "http_put_response_hop_limit", "image_options",
			}
			for _, key := range versionTriggers {
				if diff.HasChange(key) {
					diff.SetNewComputed("latest_version_number")
					break
				}
			}
			// CreateLaunchTemplateVersion does not persist
			// SecurityOptions.EnableSecureBoot, so an in-place version update while
			// Secure Boot stays enabled would silently drop it. Replace the whole template
			// instead; changing enable_secure_boot itself (including disabling it or
			// removing the block) is covered by its ForceNew and must stay plannable.
			// The guard only applies when the planned configuration keeps
			// enable_secure_boot enabled; disabling or removing it replaces the template,
			// so versioned arguments with unknown values remain plannable in that case.
			// Unknown security_options values are only rejected when the plan would be
			// an in-place version update that may enable Secure Boot; a plan already
			// replaced by another ForceNew change is applied by CreateLaunchTemplate,
			// which persists SecurityOptions.EnableSecureBoot.
			oldSecurityOptions, _ := diff.GetChange("security_options")
			oldSecureBootEnabled := launchTemplateSecureBootEnabled(oldSecurityOptions)
			plannedSecureBootMayBeEnabled := launchTemplateSecurityOptionsMayEnableSecureBoot(diff)
			replacesTemplate := launchTemplatePlanReplacesTemplate(diff)
			if launchTemplateSecureBootChangeReplaces(diff) {
				if err := diff.ForceNew("security_options.0.enable_secure_boot"); err != nil {
					return err
				}
				replacesTemplate = true
			}
			if oldSecureBootEnabled && plannedSecureBootMayBeEnabled {
				// Mark every known change and every replaceable non-nested unknown before
				// validating other unknown values. With an unknown planned Secure Boot value,
				// a known change also guarantees replacement: resolving to true preserves the
				// old enabled value and resolving to false changes it. CreateLaunchTemplate
				// resolves all of them safely once replacement is forced.
				for _, key := range versionTriggers {
					changed := diff.HasChange(key)
					unknown := launchTemplateVersionFieldUnknown(diff, key)
					if (!changed && !unknown) || (unknown && (!changed || launchTemplateNestedBlockKeys[key])) {
						continue
					}
					if err := launchTemplateForceReplaceChanged(diff, key); err != nil {
						return err
					}
					replacesTemplate = true
				}
			}
			if !replacesTemplate && launchTemplateVersionFieldUnknown(diff, "security_options") && launchTemplateSecurityOptionsMayEnableSecureBoot(diff) {
				// A planned security_options block that may enable Secure Boot cannot be
				// applied by an in-place CreateLaunchTemplateVersion update, which does not
				// persist SecurityOptions.EnableSecureBoot. Unknown values that cannot
				// enable Secure Boot (for example only trusted_system_mode) stay plannable.
				return fmt.Errorf("alicloud_ecs_launch_template: cannot plan %q because its new value is not known yet; CreateLaunchTemplateVersion does not persist SecurityOptions.EnableSecureBoot, so resolve the value first", "security_options")
			}
			if replacesTemplate {
				// CreateLaunchTemplate persists SecurityOptions.EnableSecureBoot for the
				// replacement, so versioned update guards no longer apply.
				return nil
			}
			if oldSecureBootEnabled && plannedSecureBootMayBeEnabled {
				for _, key := range versionTriggers {
					changed := diff.HasChange(key)
					unknown := launchTemplateVersionFieldUnknown(diff, key)
					if !changed && !unknown {
						continue
					}
					if unknown && (!changed || launchTemplateNestedBlockKeys[key]) {
						// An unknown new value cannot be marked as requiring replacement
						// when nothing else changed yet, and SDKv2 does not propagate a
						// block ForceNew to same-cardinality nested fields. Reject the plan
						// rather than let the update drop Secure Boot.
						return fmt.Errorf("alicloud_ecs_launch_template: cannot plan %q while security_options.enable_secure_boot is true because its new value is not known yet; CreateLaunchTemplateVersion does not persist SecurityOptions.EnableSecureBoot, so resolve the value first or remove enable_secure_boot to replace the template", key)
					}
					if err := launchTemplateForceReplaceChanged(diff, key); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
}

func launchTemplateRawAttribute(raw cty.Value, key string) (cty.Value, bool) {
	if raw.Type() == cty.NilType || raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() || !raw.Type().HasAttribute(key) {
		return cty.NilVal, false
	}
	return raw.GetAttr(key), true
}

func launchTemplateKnownConfigured(raw cty.Value, key string) bool {
	value, ok := launchTemplateRawAttribute(raw, key)
	if !ok || value.IsNull() || !value.IsKnown() {
		return false
	}
	if value.Type() == cty.String {
		return value.AsString() != ""
	}
	if value.CanIterateElements() {
		return value.LengthInt() > 0
	}
	return true
}

// Apply Config may still contain unknown values, so validation prefers the resolved plan.
func launchTemplateApplyRawConfig(d *schema.ResourceData) cty.Value {
	if rawPlan := d.GetRawPlan(); !rawPlan.IsNull() {
		return rawPlan
	}
	return d.GetRawConfig()
}

// Unknown Primary fields are deferred until Create/Update receives resolved values.
func validateLaunchTemplatePrimaryNetworkInterface(rawConfig cty.Value) error {
	networkInterfaces, ok := launchTemplateRawAttribute(rawConfig, "network_interfaces")
	if !ok || networkInterfaces.IsNull() || !networkInterfaces.IsKnown() || !networkInterfaces.CanIterateElements() {
		return nil
	}
	iterator := networkInterfaces.ElementIterator()
	for iterator.Next() {
		_, element := iterator.Element()
		if element.IsNull() || !element.IsKnown() {
			continue
		}
		instanceType, ok := launchTemplateRawAttribute(element, "instance_type")
		if !ok || instanceType.IsNull() || !instanceType.IsKnown() || instanceType.AsString() != "Primary" {
			continue
		}
		for _, key := range []string{"vswitch_id", "security_group_id"} {
			value, ok := launchTemplateRawAttribute(element, key)
			if !ok || value.IsNull() {
				return fmt.Errorf("alicloud_ecs_launch_template: network_interfaces.0.%s must be set when network_interfaces.0.instance_type is %q", key, "Primary")
			}
			if !value.IsKnown() {
				continue
			}
			if strings.TrimSpace(value.AsString()) == "" {
				return fmt.Errorf("alicloud_ecs_launch_template: network_interfaces.0.%s must not be empty when network_interfaces.0.instance_type is %q", key, "Primary")
			}
		}
		for _, key := range []string{"vswitch_id", "security_group_id", "security_group_ids"} {
			if launchTemplateKnownConfigured(rawConfig, key) {
				return fmt.Errorf("alicloud_ecs_launch_template: network_interfaces with instance_type %q conflicts with top-level %q", "Primary", key)
			}
		}
		if launchTemplateKnownConfigured(element, "primary_ip") && launchTemplateKnownConfigured(rawConfig, "private_ip_address") {
			return fmt.Errorf("alicloud_ecs_launch_template: network_interfaces.0.primary_ip conflicts with top-level %q when network_interfaces.0.instance_type is %q", "private_ip_address", "Primary")
		}
	}
	return nil
}

func launchTemplateSecureBootEnabled(value interface{}) bool {
	options, ok := value.([]interface{})
	if !ok || len(options) == 0 {
		return false
	}
	option, ok := options[0].(map[string]interface{})
	if !ok {
		return false
	}
	enabled, _ := option["enable_secure_boot"].(bool)
	return enabled
}

// launchTemplateNestedBlockKeys lists the versioned block arguments whose
// children are not visible to a parent-level ForceNew.
var launchTemplateNestedBlockKeys = map[string]bool{
	"data_disks":         true,
	"image_options":      true,
	"network_interfaces": true,
	"security_options":   true,
	"system_disk":        true,
}

// launchTemplateForceNewAttributes lists the top-level ForceNew schema
// attributes so CustomizeDiff can tell when a plan already replaces the whole
// template.
var launchTemplateForceNewAttributes = []string{
	"auto_renew",
	"auto_renew_period",
	"launch_template_name",
	"name",
	"period",
	"period_unit",
	"template_resource_group_id",
}

func launchTemplateSecureBootChangeReplaces(diff *schema.ResourceDiff) bool {
	if !diff.HasChange("security_options.0.enable_secure_boot") {
		return false
	}
	known, plannedEnabled := launchTemplateSecurityOptionsSecureBootPlanned(diff)
	if !known {
		return false
	}
	oldSecurityOptions, _ := diff.GetChange("security_options")
	return launchTemplateSecureBootEnabled(oldSecurityOptions) != plannedEnabled
}

// launchTemplatePlanReplacesTemplate reports whether the plan already turns
// into a whole-template replacement. CreateLaunchTemplate persists
// SecurityOptions.EnableSecureBoot, so unknown security_options values are
// safe to resolve at apply time in that case.
func launchTemplatePlanReplacesTemplate(diff *schema.ResourceDiff) bool {
	for _, key := range launchTemplateForceNewAttributes {
		if diff.HasChange(key) || launchTemplateVersionFieldUnknown(diff, key) {
			return true
		}
	}
	if launchTemplateSecureBootChangeReplaces(diff) {
		return true
	}
	return false
}

// launchTemplateSecurityOptionsSecureBootPlanned reports whether the planned
// enable_secure_boot value is known, and its value when known. An absent block
// counts as a known false value; an unknown block, element, or attribute is not
// known.
func launchTemplateSecurityOptionsSecureBootPlanned(diff *schema.ResourceDiff) (bool, bool) {
	rawConfig := diff.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return false, false
	}
	rawType := rawConfig.Type()
	if !rawType.IsObjectType() || !rawType.HasAttribute("security_options") {
		return true, false
	}
	raw := rawConfig.GetAttr("security_options")
	if raw.IsNull() {
		return true, false
	}
	if !raw.IsKnown() || !raw.CanIterateElements() {
		return false, false
	}
	it := raw.ElementIterator()
	if !it.Next() {
		return true, false
	}
	_, element := it.Element()
	if !element.IsKnown() {
		return false, false
	}
	elementType := element.Type()
	if !elementType.IsObjectType() || !elementType.HasAttribute("enable_secure_boot") {
		return true, false
	}
	secureBoot := element.GetAttr("enable_secure_boot")
	if !secureBoot.IsKnown() {
		return false, false
	}
	if secureBoot.IsNull() {
		return true, false
	}
	return true, secureBoot.True()
}

// launchTemplateSecurityOptionsMayEnableSecureBoot reports whether the planned
// security_options block may enable Secure Boot: it is not yet known, or
// enable_secure_boot is explicitly true.
func launchTemplateSecurityOptionsMayEnableSecureBoot(diff *schema.ResourceDiff) bool {
	known, enabled := launchTemplateSecurityOptionsSecureBootPlanned(diff)
	return !known || enabled
}

// launchTemplateVersionFieldUnknown reports whether the configured value of key
// is explicitly set but still unknown at plan time. Unconfigured Optional+Computed
// fields are null in the raw config and are not treated as unknown.
func launchTemplateVersionFieldUnknown(diff *schema.ResourceDiff, key string) bool {
	rawConfig := diff.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return false
	}
	rawType := rawConfig.Type()
	if !rawType.IsObjectType() || !rawType.HasAttribute(key) {
		return false
	}
	raw := rawConfig.GetAttr(key)
	return !raw.IsNull() && !raw.IsWhollyKnown()
}

// launchTemplateForceReplaceChanged marks every changed attribute under key as
// requiring replacement. SDKv2 only applies a parent list or set ForceNew to its
// count, so nested block fields have to be flagged individually.
func launchTemplateForceReplaceChanged(diff *schema.ResourceDiff, key string) error {
	if launchTemplateNestedBlockKeys[key] {
		for _, changedKey := range diff.GetChangedKeysPrefix(key) {
			if changedKey == key || strings.HasSuffix(changedKey, ".#") {
				continue
			}
			if !diff.HasChange(changedKey) {
				continue
			}
			if err := diff.ForceNew(changedKey); err != nil {
				return err
			}
		}
	}
	return diff.ForceNew(key)
}

// launchTemplateSecureBootState reports whether the configured enable_secure_boot
// value still describes the remote template. Only the initial version created
// by CreateLaunchTemplate persists SecureBoot; versions created by
// CreateLaunchTemplateVersion drop it; EnableSecureBoot is not persisted in later versions.
func launchTemplateSecureBootState(configured bool, latestVersionNumber int) bool {
	return configured && latestVersionNumber == 1
}

// launchTemplateNetworkInterfaceState maps a described ENI onto the state
// element. Ordinary reads keep Optional non-Computed fields only when already
// managed; import explicitly restores their public remote values.
func launchTemplateNetworkInterfaceState(described, prior map[string]interface{}, importing bool) map[string]interface{} {
	state := map[string]interface{}{
		"description":       described["Description"],
		"name":              described["NetworkInterfaceName"],
		"primary_ip":        described["PrimaryIpAddress"],
		"security_group_id": described["SecurityGroupId"],
		"vswitch_id":        described["VSwitchId"],
		"delete_on_release": described["DeleteOnRelease"],
	}
	priorInstanceType, hasPriorInstanceType := prior["instance_type"].(string)
	if importing || (hasPriorInstanceType && priorInstanceType != "") {
		state["instance_type"] = described["InstanceType"]
	}
	priorTrafficMode, hasPriorTrafficMode := prior["network_interface_traffic_mode"].(string)
	if importing || (hasPriorTrafficMode && priorTrafficMode != "") {
		state["network_interface_traffic_mode"] = described["NetworkInterfaceTrafficMode"]
	}
	return state
}

// launchTemplateSecurityOptionsState builds the security_options state block
// from the API response. When configured is nil the block is absent from state
// and configuration, and Read must not synthesize it from the remote echo:
// doing so would make an existing template plan a removal and create a version
// without SecurityOptions. The returned flags select d.Set(block), clearing the
// block, or leaving state untouched.
func launchTemplateSecurityOptionsState(securityOptionsArg, configured map[string]interface{}, latestVersionNumber int) (map[string]interface{}, bool, bool) {
	if configured == nil {
		return nil, false, false
	}
	state := map[string]interface{}{}
	if securityOptionsArg != nil {
		if v, ok := securityOptionsArg["TrustedSystemMode"]; ok && v != nil && fmt.Sprint(v) != "" {
			state["trusted_system_mode"] = v
		}
		if v, ok := securityOptionsArg["EnableSecureBoot"]; ok && v != nil {
			state["enable_secure_boot"] = v
		}
	}
	if _, ok := state["enable_secure_boot"]; !ok {
		// EnableSecureBoot is write-only: DescribeLaunchTemplateVersions does not
		// return it. Only the initial version created by CreateLaunchTemplate keeps
		// the configured value; CreateLaunchTemplateVersion does not persist it,
		// so any later version drops Secure Boot. Retain the configured
		// value while the latest version is still the initial one and report false
		// once a later version exists so the loss shows up as drift.
		if enableSecureBoot, ok := configured["enable_secure_boot"].(bool); ok && enableSecureBoot {
			state["enable_secure_boot"] = launchTemplateSecureBootState(enableSecureBoot, latestVersionNumber)
		}
	}
	if len(state) > 0 {
		return state, true, false
	}
	// The API response contained no SecurityOptions value here. Clear the state
	// only when the configured block carried trusted_system_mode, which the API
	// normally reports back; otherwise keep the configured block as-is.
	if trustedSystemMode, ok := configured["trusted_system_mode"].(string); ok && trustedSystemMode != "" {
		return nil, false, true
	}
	return nil, false, false
}

func logLaunchTemplateWireRequest(action string, request map[string]interface{}) {
	if !logs.DebugOn() {
		return
	}
	// FlattenParams is the same serializer used for the RPC form body. Only the
	// non-sensitive fields required by the acceptance evidence are retained.
	flattened, err := rpcutil.FlattenParams(request)
	if err != nil {
		log.Printf("[DEBUG] LaunchTemplate wire request action=%s serialization error=%v", action, err)
		return
	}
	evidence := map[string]string{}
	for _, key := range []string{
		"NetworkInterface.1.InstanceType",
		"NetworkInterface.1.NetworkInterfaceTrafficMode",
		"SecurityOptions.EnableSecureBoot",
		"SecurityOptions.TrustedSystemMode",
	} {
		if value, ok := flattened[key]; ok && value != nil {
			evidence[key] = *value
		}
	}
	if len(evidence) == 0 {
		return
	}
	payload, err := json.Marshal(evidence)
	if err != nil {
		log.Printf("[DEBUG] LaunchTemplate wire request action=%s evidence error=%v", action, err)
		return
	}
	log.Printf("[DEBUG] LaunchTemplate wire request action=%s fields=%s", action, payload)
}

func logLaunchTemplateDescribeResponse(object map[string]interface{}) {
	if !logs.DebugOn() {
		return
	}
	launchTemplateData, _ := object["LaunchTemplateData"].(map[string]interface{})
	evidence := map[string]interface{}{}
	if networkInterfaces, ok := launchTemplateData["NetworkInterfaces"].(map[string]interface{}); ok {
		if networkInterfaceList, ok := networkInterfaces["NetworkInterface"].([]interface{}); ok && len(networkInterfaceList) > 0 {
			if networkInterface, ok := networkInterfaceList[0].(map[string]interface{}); ok {
				for _, key := range []string{"InstanceType", "NetworkInterfaceTrafficMode"} {
					if value, ok := networkInterface[key]; ok && value != nil {
						evidence["NetworkInterface.1."+key] = value
					}
				}
			}
		}
	}
	if securityOptions, ok := launchTemplateData["SecurityOptions"].(map[string]interface{}); ok {
		if value, ok := securityOptions["TrustedSystemMode"]; ok && value != nil {
			evidence["SecurityOptions.TrustedSystemMode"] = value
		}
	}
	if len(evidence) == 0 {
		return
	}
	payload, err := json.Marshal(evidence)
	if err != nil {
		log.Printf("[DEBUG] LaunchTemplate Describe response evidence error=%v", err)
		return
	}
	log.Printf("[DEBUG] LaunchTemplate Describe response fields=%s", payload)
}

func resourceAliCloudEcsLaunchTemplateCreate(d *schema.ResourceData, meta interface{}) error {
	if err := validateLaunchTemplatePrimaryNetworkInterface(launchTemplateApplyRawConfig(d)); err != nil {
		return err
	}
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreateLaunchTemplate"
	request := make(map[string]interface{})
	var err error
	if v, ok := d.GetOk("auto_release_time"); ok {
		request["AutoReleaseTime"] = v
	}

	if v, ok := d.GetOk("data_disks"); ok {
		dataDisksMaps := make([]map[string]interface{}, 0)
		for _, dataDisks := range v.(*schema.Set).List() {
			dataDisksMap := make(map[string]interface{})
			dataDisksArg := dataDisks.(map[string]interface{})

			if category, ok := dataDisksArg["category"].(string); ok && category != "" {
				dataDisksMap["Category"] = category
			}

			if description, ok := dataDisksArg["description"].(string); ok && description != "" {
				dataDisksMap["Description"] = description
			}

			if name, ok := dataDisksArg["name"].(string); ok && name != "" {
				dataDisksMap["DiskName"] = name
			}

			if performanceLevel, ok := dataDisksArg["performance_level"].(string); ok && performanceLevel != "" {
				dataDisksMap["PerformanceLevel"] = performanceLevel
			}

			if snapshotId, ok := dataDisksArg["snapshot_id"].(string); ok && snapshotId != "" {
				dataDisksMap["SnapshotId"] = snapshotId
			}

			if device, ok := dataDisksArg["device"].(string); ok && device != "" {
				dataDisksMap["Device"] = device
			}

			if kmsKeyId, ok := dataDisksArg["kms_key_id"].(string); ok && kmsKeyId != "" {
				dataDisksMap["KMSKeyId"] = kmsKeyId
			}

			dataDisksMap["DeleteWithInstance"] = requests.NewBoolean(dataDisksArg["delete_with_instance"].(bool))
			dataDisksMap["Encrypted"] = fmt.Sprintf("%v", dataDisksArg["encrypted"].(bool))
			dataDisksMap["Size"] = requests.NewInteger(dataDisksArg["size"].(int))

			dataDisksMaps = append(dataDisksMaps, dataDisksMap)
		}
		request["DataDisk"] = dataDisksMaps

	}

	if v, ok := d.GetOk("auto_renew"); ok {
		request["AutoRenew"] = v
	}

	if v, ok := d.GetOk("auto_renew_period"); ok {
		request["AutoRenewPeriod"] = v
	}

	if v, ok := d.GetOk("deployment_set_id"); ok {
		request["DeploymentSetId"] = v
	}

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	if v, ok := d.GetOkExists("enable_vm_os_config"); ok {
		request["EnableVmOsConfig"] = v
	}

	if v, ok := d.GetOk("host_name"); ok {
		request["HostName"] = v
	}

	if v, ok := d.GetOk("image_id"); ok {
		request["ImageId"] = v
	}

	if v, ok := d.GetOk("image_owner_alias"); ok {
		request["ImageOwnerAlias"] = v
	}

	if v, ok := d.GetOk("instance_charge_type"); ok {
		request["InstanceChargeType"] = v
	}

	if v, ok := d.GetOk("instance_name"); ok {
		request["InstanceName"] = v
	}

	if v, ok := d.GetOk("instance_type"); ok {
		request["InstanceType"] = v
	}

	if v, ok := d.GetOk("internet_charge_type"); ok {
		request["InternetChargeType"] = v
	}

	if v, ok := d.GetOk("internet_max_bandwidth_in"); ok {
		request["InternetMaxBandwidthIn"] = v
	}

	if v, ok := d.GetOk("internet_max_bandwidth_out"); ok {
		request["InternetMaxBandwidthOut"] = v
	}

	if v, ok := d.GetOk("io_optimized"); ok {
		request["IoOptimized"] = v
	}

	if v, ok := d.GetOk("key_pair_name"); ok {
		request["KeyPairName"] = v
	}

	if v, ok := d.GetOk("launch_template_name"); ok {
		request["LaunchTemplateName"] = v
	} else if v, ok := d.GetOk("name"); ok {
		request["LaunchTemplateName"] = v
	} else {
		return errs.WrapError(errs.Error(`[ERROR] Argument "name" or "launch_template_name" must be set one!`))
	}

	if v, ok := d.GetOk("network_interfaces"); ok {
		networkInterfacesMaps := make([]map[string]interface{}, 0)
		for _, networkInterfaces := range v.(*schema.Set).List() {
			networkInterfacesMap := make(map[string]interface{})
			networkInterfacesArg := networkInterfaces.(map[string]interface{})
			networkInterfacesMap["Description"] = networkInterfacesArg["description"]
			networkInterfacesMap["NetworkInterfaceName"] = networkInterfacesArg["name"]
			networkInterfacesMap["PrimaryIpAddress"] = networkInterfacesArg["primary_ip"]
			networkInterfacesMap["SecurityGroupId"] = networkInterfacesArg["security_group_id"]
			networkInterfacesMap["VSwitchId"] = networkInterfacesArg["vswitch_id"]
			networkInterfacesMap["DeleteOnRelease"] = networkInterfacesArg["delete_on_release"]
			if v, ok := networkInterfacesArg["instance_type"].(string); ok && v != "" {
				networkInterfacesMap["InstanceType"] = v
			}
			if v, ok := networkInterfacesArg["network_interface_traffic_mode"].(string); ok && v != "" {
				networkInterfacesMap["NetworkInterfaceTrafficMode"] = v
			}
			networkInterfacesMaps = append(networkInterfacesMaps, networkInterfacesMap)
		}
		request["NetworkInterface"] = networkInterfacesMaps

	}

	if v, ok := d.GetOk("network_type"); ok {
		request["NetworkType"] = v
	}

	if v, ok := d.GetOkExists("password_inherit"); ok {
		request["PasswordInherit"] = v
	}

	if v, ok := d.GetOk("period_unit"); ok {
		request["PeriodUnit"] = v
	}

	if v, ok := d.GetOk("period"); ok {
		request["Period"] = v
	}

	if v, ok := d.GetOk("private_ip_address"); ok {
		request["PrivateIpAddress"] = v
	}

	if v, ok := d.GetOk("ram_role_name"); ok {
		request["RamRoleName"] = v
	}

	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v, ok := d.GetOk("security_enhancement_strategy"); ok {
		request["SecurityEnhancementStrategy"] = v
	}

	if v, ok := d.GetOk("security_group_id"); ok {
		request["SecurityGroupId"] = v
	}

	if v, ok := d.GetOk("security_group_ids"); ok {
		request["SecurityGroupIds"] = v
	}

	if v, ok := d.GetOk("security_options"); ok {
		securityOptionsMap := make(map[string]interface{})
		for _, securityOptions := range v.([]interface{}) {
			securityOptionsArg, ok := securityOptions.(map[string]interface{})
			if !ok {
				continue
			}
			if enableSecureBoot, ok := securityOptionsArg["enable_secure_boot"].(bool); ok && enableSecureBoot {
				securityOptionsMap["EnableSecureBoot"] = enableSecureBoot
			}
			if trustedSystemMode, ok := securityOptionsArg["trusted_system_mode"].(string); ok && trustedSystemMode != "" {
				securityOptionsMap["TrustedSystemMode"] = trustedSystemMode
			}
		}
		if len(securityOptionsMap) > 0 {
			request["SecurityOptions"] = securityOptionsMap
		}
	}

	if v, ok := d.GetOk("spot_duration"); ok {
		request["SpotDuration"] = v
	}

	if v, ok := d.GetOk("spot_price_limit"); ok {
		request["SpotPriceLimit"] = v
	}

	if v, ok := d.GetOk("spot_strategy"); ok {
		request["SpotStrategy"] = v
	}

	if v, ok := d.GetOk("system_disk"); ok {
		systemDiskMap := make(map[string]interface{})
		for _, systemDisk := range v.(*schema.Set).List() {
			systemDiskArg := systemDisk.(map[string]interface{})
			systemDiskMap["Category"] = systemDiskArg["category"]
			systemDiskMap["DeleteWithInstance"] = requests.NewBoolean(systemDiskArg["delete_with_instance"].(bool))
			systemDiskMap["Description"] = systemDiskArg["description"]
			systemDiskMap["Iops"] = systemDiskArg["iops"]
			systemDiskMap["DiskName"] = systemDiskArg["name"]
			systemDiskMap["PerformanceLevel"] = systemDiskArg["performance_level"]
			systemDiskMap["Size"] = requests.NewInteger(systemDiskArg["size"].(int))
			systemDiskMap["Encrypted"] = requests.NewBoolean(systemDiskArg["encrypted"].(bool))
			systemDiskMap["KMSKeyId"] = systemDiskArg["kms_key_id"]
		}
		request["SystemDisk"] = systemDiskMap

	} else {
		systemDiskMap := make(map[string]interface{})
		if v, ok := d.GetOk("system_disk_category"); ok {
			systemDiskMap["Category"] = v
		}
		if v, ok := d.GetOk("system_disk_description"); ok {
			systemDiskMap["Description"] = v
		}
		if v, ok := d.GetOk("system_disk_name"); ok {
			systemDiskMap["DiskName"] = v
		}
		if v, ok := d.GetOk("system_disk_size"); ok {
			systemDiskMap["Size"] = v
		}
		if len(systemDiskMap) > 0 {
			request["SystemDisk"] = systemDiskMap
		}

	}
	if v, ok := d.GetOk("tags"); ok {
		count := 1
		for key, value := range v.(map[string]interface{}) {
			request[fmt.Sprintf("Tag.%d.Key", count)] = key
			request[fmt.Sprintf("Tag.%d.Value", count)] = value
			count++
		}
	}
	if v, ok := d.GetOk("template_tags"); ok {
		count := 1
		for key, value := range v.(map[string]interface{}) {
			request[fmt.Sprintf("TemplateTag.%d.Key", count)] = key
			request[fmt.Sprintf("TemplateTag.%d.Value", count)] = value
			count++
		}
	}
	if v, ok := d.GetOk("template_resource_group_id"); ok {
		request["TemplateResourceGroupId"] = v
	}

	if v, ok := d.GetOk("user_data"); ok {
		request["UserData"] = v
	} else if v, ok := d.GetOk("userdata"); ok {
		request["UserData"] = v
	}

	if v, ok := d.GetOk("version_description"); ok {
		request["VersionDescription"] = v
	}

	if v, ok := d.GetOk("vpc_id"); ok {
		request["VpcId"] = v
	}

	if v, ok := d.GetOk("zone_id"); ok {
		request["ZoneId"] = v
	}

	vswitchId := helper.Trim(d.Get("vswitch_id").(string))
	if vswitchId != "" {
		vpcService := VpcService{client}
		vsw, err := vpcService.DescribeVSwitchWithTeadsl(vswitchId)
		if err != nil {
			return errs.WrapError(err)
		}
		if v, ok := request["VpcId"].(string); !ok || v == "" {
			request["VpcId"] = vsw["VpcId"]
		}
		request["VSwitchId"] = vswitchId
		if v, ok := request["ZoneId"].(string); !ok || v == "" {
			request["ZoneId"] = vsw["ZoneId"]
		}
	}

	if v, ok := d.GetOk("http_endpoint"); ok {
		request["HttpEndpoint"] = v
	}

	if v, ok := d.GetOk("http_tokens"); ok {
		request["HttpTokens"] = v
	}

	if v, ok := d.GetOkExists("http_put_response_hop_limit"); ok && v.(int) > 0 {
		request["HttpPutResponseHopLimit"] = v
	}

	if v, ok := d.GetOk("image_options"); ok {
		imageOptionsMap := make(map[string]interface{})
		for _, imageOptions := range v.([]interface{}) {
			imageOptionsArg := imageOptions.(map[string]interface{})

			if loginAsNonRoot, ok := imageOptionsArg["login_as_non_root"]; ok {
				imageOptionsMap["LoginAsNonRoot"] = loginAsNonRoot
			}
		}

		request["ImageOptions"] = imageOptionsMap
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
	logLaunchTemplateWireRequest(action, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_launch_template", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["LaunchTemplateId"]))

	return resourceAliCloudEcsLaunchTemplateRead(d, meta)
}

func resourceAliCloudEcsLaunchTemplateImport(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	if err := resourceAliCloudEcsLaunchTemplateReadWithImport(d, meta, true); err != nil {
		return nil, err
	}
	return []*schema.ResourceData{d}, nil
}

func resourceAliCloudEcsLaunchTemplateRead(d *schema.ResourceData, meta interface{}) error {
	return resourceAliCloudEcsLaunchTemplateReadWithImport(d, meta, false)
}

func resourceAliCloudEcsLaunchTemplateReadWithImport(d *schema.ResourceData, meta interface{}, importing bool) error {
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	object, err := ecsService.DescribeEcsLaunchTemplate(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_launch_template ecsService.DescribeEcsLaunchTemplate Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("launch_template_name", object["LaunchTemplateName"])
	d.Set("name", object["LaunchTemplateName"])
	d.Set("default_version_number", object["DefaultVersionNumber"])
	d.Set("latest_version_number", object["LatestVersionNumber"])

	describeLaunchTemplateVersionsObject, err := ecsService.DescribeLaunchTemplateVersions(d.Id(), object["LatestVersionNumber"])
	if err != nil {
		return errs.WrapError(err)
	}
	logLaunchTemplateDescribeResponse(describeLaunchTemplateVersionsObject)
	d.Set("auto_release_time", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["AutoReleaseTime"])

	dataDisk := make([]map[string]interface{}, 0)
	if dataDiskList, ok := describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["DataDisks"].(map[string]interface{})["DataDisk"].([]interface{}); ok {
		for _, v := range dataDiskList {
			if m1, ok := v.(map[string]interface{}); ok {
				temp1 := map[string]interface{}{
					"category":             m1["Category"],
					"delete_with_instance": m1["DeleteWithInstance"],
					"description":          m1["Description"],
					"encrypted":            m1["Encrypted"],
					"name":                 m1["DiskName"],
					"performance_level":    m1["PerformanceLevel"],
					"size":                 m1["Size"],
					"snapshot_id":          m1["SnapshotId"],
					"device":               m1["Device"],
					"kms_key_id":           m1["KMSKeyId"],
				}
				dataDisk = append(dataDisk, temp1)

			}
		}
	}
	if err := d.Set("data_disks", dataDisk); err != nil {
		return errs.WrapError(err)
	}
	d.Set("deployment_set_id", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["DeploymentSetId"])
	d.Set("description", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["Description"])
	d.Set("enable_vm_os_config", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["EnableVmOsConfig"])
	d.Set("host_name", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["HostName"])
	d.Set("image_id", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["ImageId"])
	d.Set("image_owner_alias", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["ImageOwnerAlias"])
	d.Set("instance_charge_type", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["InstanceChargeType"])
	d.Set("instance_name", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["InstanceName"])
	d.Set("instance_type", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["InstanceType"])
	d.Set("internet_charge_type", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["InternetChargeType"])
	internet_max_bandwidth_inVal, err := convert.FormatInt(describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["InternetMaxBandwidthIn"])
	if err != nil {
		return err
	}
	d.Set("internet_max_bandwidth_in", internet_max_bandwidth_inVal)
	internet_max_bandwidth_outVal, err := convert.FormatInt(describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["InternetMaxBandwidthOut"])
	if err != nil {
		return err
	}
	d.Set("internet_max_bandwidth_out", internet_max_bandwidth_outVal)
	d.Set("io_optimized", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["IoOptimized"])
	d.Set("key_pair_name", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["KeyPairName"])

	var priorNetworkInterface map[string]interface{}
	if current, ok := d.GetOk("network_interfaces"); ok {
		if networkInterfaceSet, ok := current.(*schema.Set); ok {
			for _, item := range networkInterfaceSet.List() {
				if prior, ok := item.(map[string]interface{}); ok {
					priorNetworkInterface = prior
					break
				}
			}
		}
	}
	networkInterface := make([]map[string]interface{}, 0)
	if networkInterfaceList, ok := describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["NetworkInterfaces"].(map[string]interface{})["NetworkInterface"].([]interface{}); ok {
		for _, v := range networkInterfaceList {
			if m1, ok := v.(map[string]interface{}); ok {
				networkInterface = append(networkInterface, launchTemplateNetworkInterfaceState(m1, priorNetworkInterface, importing))
			}
		}
	}
	if err := d.Set("network_interfaces", networkInterface); err != nil {
		return errs.WrapError(err)
	}
	auto_renewVal, err := convert.FormatBool(describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["AutoRenew"])
	if err != nil {
		return err
	}
	d.Set("auto_renew", auto_renewVal)
	auto_renew_periodVal, err := convert.FormatInt(describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["AutoRenewPeriod"])
	if err != nil {
		return err
	}
	d.Set("auto_renew_period", auto_renew_periodVal)
	d.Set("network_type", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["NetworkType"])
	d.Set("password_inherit", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["PasswordInherit"])
	periodVal, err := convert.FormatInt(describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["Period"])
	if err != nil {
		return err
	}
	d.Set("period", periodVal)
	d.Set("period_unit", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["PeriodUnit"])
	d.Set("private_ip_address", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["PrivateIpAddress"])
	d.Set("ram_role_name", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["RamRoleName"])
	d.Set("security_enhancement_strategy", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SecurityEnhancementStrategy"])
	d.Set("security_group_id", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SecurityGroupId"])
	if describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SecurityGroupIds"] != nil {
		d.Set("security_group_ids", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SecurityGroupIds"].(map[string]interface{})["SecurityGroupId"])
	}
	launchTemplateData, err := convert.FormatInt(describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SpotDuration"])
	if err != nil {
		return err
	}
	d.Set("spot_duration", fmt.Sprint(launchTemplateData))
	d.Set("spot_price_limit", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SpotPriceLimit"])
	d.Set("spot_strategy", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SpotStrategy"])
	d.Set("system_disk_category", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.Category"])
	d.Set("system_disk_size", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.Size"])
	d.Set("system_disk_description", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.Description"])
	d.Set("system_disk_name", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.DiskName"])

	systemDiskSli := make([]map[string]interface{}, 0)
	systemDiskMap := make(map[string]interface{})
	systemDiskMap["category"] = describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.Category"]
	systemDiskMap["delete_with_instance"] = describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.DeleteWithInstance"]
	systemDiskMap["description"] = describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.Description"]
	systemDiskMap["iops"] = describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.Iops"]
	systemDiskMap["name"] = describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.DiskName"]
	systemDiskMap["performance_level"] = describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.PerformanceLevel"]
	systemDiskMap["size"] = describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.Size"]
	systemDiskMap["encrypted"] = describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.Encrypted"]
	systemDiskMap["kms_key_id"] = describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["SystemDisk.KMSKeyId"]
	systemDiskSli = append(systemDiskSli, systemDiskMap)
	d.Set("system_disk", systemDiskSli)

	d.Set("vpc_id", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["VpcId"])
	d.Set("resource_group_id", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["ResourceGroupId"])
	if object["Tags"] != nil {
		d.Set("template_tags", tags.TagsToMap(object["Tags"].(map[string]interface{})["Tag"]))
	}

	d.Set("user_data", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["UserData"])
	d.Set("userdata", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["UserData"])
	d.Set("vswitch_id", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["VSwitchId"])
	d.Set("version_description", describeLaunchTemplateVersionsObject["VersionDescription"])
	d.Set("vpc_id", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["VpcId"])
	d.Set("zone_id", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["ZoneId"])
	d.Set("tags", tags.TagsToMap(describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["Tags"].(map[string]interface{})["InstanceTag"]))
	d.Set("http_endpoint", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["HttpEndpoint"])
	d.Set("http_tokens", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["HttpTokens"])
	d.Set("http_put_response_hop_limit", describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["HttpPutResponseHopLimit"])

	if imageOptions, ok := describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})["ImageOptions"]; ok {
		imageOptionsMaps := make([]map[string]interface{}, 0)
		imageOptionsMap := map[string]interface{}{}
		imageOptionsArg := imageOptions.(map[string]interface{})
		imageOptionsMap["login_as_non_root"] = imageOptionsArg["LoginAsNonRoot"]
		imageOptionsMaps = append(imageOptionsMaps, imageOptionsMap)

		d.Set("image_options", imageOptionsMaps)
	}

	launchTemplateDataMap := describeLaunchTemplateVersionsObject["LaunchTemplateData"].(map[string]interface{})
	var configuredSecurityOptions map[string]interface{}
	if current, ok := d.GetOk("security_options"); ok {
		if list, ok := current.([]interface{}); ok && len(list) > 0 {
			if item, ok := list[0].(map[string]interface{}); ok {
				configuredSecurityOptions = item
			}
		}
	}
	if importing && configuredSecurityOptions == nil {
		configuredSecurityOptions = map[string]interface{}{}
	}
	if configuredSecurityOptions != nil {
		var securityOptionsArg map[string]interface{}
		if securityOptionsRaw, ok := launchTemplateDataMap["SecurityOptions"]; ok && securityOptionsRaw != nil {
			securityOptionsArg, _ = securityOptionsRaw.(map[string]interface{})
		}
		latestVersionNumber := 0
		if enableSecureBoot, ok := configuredSecurityOptions["enable_secure_boot"].(bool); ok && enableSecureBoot {
			var err error
			latestVersionNumber, err = convert.FormatInt(object["LatestVersionNumber"])
			if err != nil {
				return errs.WrapError(err)
			}
		}
		securityOptionsMap, hasValue, clearState := launchTemplateSecurityOptionsState(securityOptionsArg, configuredSecurityOptions, latestVersionNumber)
		if hasValue {
			if err := d.Set("security_options", []map[string]interface{}{securityOptionsMap}); err != nil {
				return errs.WrapError(err)
			}
		} else if clearState {
			if err := d.Set("security_options", []interface{}{}); err != nil {
				return errs.WrapError(err)
			}
		}
	}

	return nil
}

func resourceAliCloudEcsLaunchTemplateUpdate(d *schema.ResourceData, meta interface{}) error {
	if err := validateLaunchTemplatePrimaryNetworkInterface(launchTemplateApplyRawConfig(d)); err != nil {
		return err
	}
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	var response map[string]interface{}
	d.Partial(true)

	if d.HasChange("template_tags") {
		if err := ecsService.SetResourceTemplateTags(d, "launchtemplate"); err != nil {
			return errs.WrapError(err)
		}
	}
	versions, err := getLaunchTemplateVersions(d.Id(), meta)
	if err != nil {
		return errs.WrapError(err)
	}
	// Remove one of the oldest and non-default version when the total number reach 30
	if len(versions) > 29 {
		var oldestVersion int
		for _, version := range versions {
			if !version.(map[string]interface{})["DefaultVersion"].(bool) {
				versionNumberVal, err := convert.FormatInt(version.(map[string]interface{})["VersionNumber"])
				if err != nil {
					return err
				}
				if oldestVersion == 0 || versionNumberVal < oldestVersion {
					oldestVersion = versionNumberVal
				}
			}
		}

		err = deleteLaunchTemplateVersion(d.Id(), oldestVersion, meta)
		if err != nil {
			return errs.WrapError(err)
		}
	}

	latestVersion := d.Get("latest_version_number")
	update := false
	request := map[string]interface{}{
		"LaunchTemplateId": d.Id(),
	}
	request["RegionId"] = client.RegionId
	if d.HasChange("auto_release_time") {
		update = true
	}
	if v, ok := d.GetOk("auto_release_time"); ok {
		request["AutoReleaseTime"] = v
	}
	if d.HasChange("data_disks") {
		update = true
	}
	if v, ok := d.GetOk("data_disks"); ok {
		DataDisks := make([]map[string]interface{}, len(v.(*schema.Set).List()))
		for i, DataDisksValue := range v.(*schema.Set).List() {
			DataDisksMap := DataDisksValue.(map[string]interface{})
			DataDisks[i] = make(map[string]interface{})

			if category, ok := DataDisksMap["category"].(string); ok && category != "" {
				DataDisks[i]["Category"] = category
			}

			if description, ok := DataDisksMap["description"].(string); ok && description != "" {
				DataDisks[i]["Description"] = description
			}

			if name, ok := DataDisksMap["name"].(string); ok && name != "" {
				DataDisks[i]["DiskName"] = name
			}

			if performanceLevel, ok := DataDisksMap["performance_level"].(string); ok && performanceLevel != "" {
				DataDisks[i]["PerformanceLevel"] = performanceLevel
			}

			if snapshotId, ok := DataDisksMap["snapshot_id"].(string); ok && snapshotId != "" {
				DataDisks[i]["SnapshotId"] = snapshotId
			}

			if device, ok := DataDisksMap["device"].(string); ok && device != "" {
				DataDisks[i]["Device"] = device
			}

			if kmsKeyId, ok := DataDisksMap["kms_key_id"].(string); ok && kmsKeyId != "" {
				DataDisks[i]["KMSKeyId"] = kmsKeyId
			}

			DataDisks[i]["DeleteWithInstance"] = DataDisksMap["delete_with_instance"]
			DataDisks[i]["Encrypted"] = fmt.Sprintf("%v", DataDisksMap["encrypted"].(bool))
			DataDisks[i]["Size"] = DataDisksMap["size"]

		}
		request["DataDisk"] = DataDisks

	}
	if d.HasChange("deployment_set_id") {
		update = true
	}
	if v, ok := d.GetOk("deployment_set_id"); ok {
		request["DeploymentSetId"] = v
	}
	if d.HasChange("description") {
		update = true
	}
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if d.HasChange("enable_vm_os_config") {
		update = true
	}
	if v, ok := d.GetOkExists("enable_vm_os_config"); ok {
		request["EnableVmOsConfig"] = v
	}
	if d.HasChange("host_name") {
		update = true
	}
	if v, ok := d.GetOk("host_name"); ok {
		request["HostName"] = v
	}
	if d.HasChange("image_id") {
		update = true
	}
	if v, ok := d.GetOk("image_id"); ok {
		request["ImageId"] = v
	}
	if d.HasChange("image_owner_alias") {
		update = true
	}
	if v, ok := d.GetOk("image_owner_alias"); ok {
		request["ImageOwnerAlias"] = v
	}
	if d.HasChange("instance_charge_type") {
		update = true
	}
	if v, ok := d.GetOk("instance_charge_type"); ok {
		request["InstanceChargeType"] = v
	}
	if d.HasChange("instance_name") {
		update = true
	}
	if v, ok := d.GetOk("instance_name"); ok {
		request["InstanceName"] = v
	}
	if d.HasChange("instance_type") {
		update = true
	}
	if v, ok := d.GetOk("instance_type"); ok {
		request["InstanceType"] = v
	}
	if d.HasChange("internet_charge_type") {
		update = true
	}
	if v, ok := d.GetOk("internet_charge_type"); ok {
		request["InternetChargeType"] = v
	}
	if d.HasChange("internet_max_bandwidth_in") {
		update = true
	}
	if v, ok := d.GetOk("internet_max_bandwidth_in"); ok {
		request["InternetMaxBandwidthIn"] = v
	}
	if d.HasChange("internet_max_bandwidth_out") {
		update = true
	}
	if v, ok := d.GetOk("internet_max_bandwidth_out"); ok {
		request["InternetMaxBandwidthOut"] = v
	}
	if d.HasChange("io_optimized") {
		update = true
	}
	if v, ok := d.GetOk("io_optimized"); ok {
		request["IoOptimized"] = v
	}
	if d.HasChange("key_pair_name") {
		update = true
	}
	if v, ok := d.GetOk("key_pair_name"); ok {
		request["KeyPairName"] = v
	}

	if d.HasChange("launch_template_name") {
		update = true
		request["LaunchTemplateName"] = d.Get("launch_template_name")
	} else if d.HasChange("name") {
		update = true
		request["LaunchTemplateName"] = d.Get("name")
	} else {
		if v, ok := d.GetOk("launch_template_name"); ok {
			request["LaunchTemplateName"] = v
		} else if v, ok := d.GetOk("name"); ok {
			request["LaunchTemplateName"] = v
		}
	}
	if d.HasChange("network_interfaces") {
		update = true
	}
	if v, ok := d.GetOk("network_interfaces"); ok {
		NetworkInterfaces := make([]map[string]interface{}, len(v.(*schema.Set).List()))
		for i, NetworkInterfacesValue := range v.(*schema.Set).List() {
			NetworkInterfacesMap := NetworkInterfacesValue.(map[string]interface{})
			NetworkInterfaces[i] = make(map[string]interface{})
			NetworkInterfaces[i]["Description"] = NetworkInterfacesMap["description"]
			NetworkInterfaces[i]["NetworkInterfaceName"] = NetworkInterfacesMap["name"]
			NetworkInterfaces[i]["PrimaryIpAddress"] = NetworkInterfacesMap["primary_ip"]
			NetworkInterfaces[i]["SecurityGroupId"] = NetworkInterfacesMap["security_group_id"]
			NetworkInterfaces[i]["VSwitchId"] = NetworkInterfacesMap["vswitch_id"]
			NetworkInterfaces[i]["DeleteOnRelease"] = NetworkInterfacesMap["delete_on_release"]
			if v, ok := NetworkInterfacesMap["instance_type"].(string); ok && v != "" {
				NetworkInterfaces[i]["InstanceType"] = v
			}
			if v, ok := NetworkInterfacesMap["network_interface_traffic_mode"].(string); ok && v != "" {
				NetworkInterfaces[i]["NetworkInterfaceTrafficMode"] = v
			}
		}
		request["NetworkInterface"] = NetworkInterfaces

	}
	if d.HasChange("network_type") {
		update = true
	}
	if v, ok := d.GetOk("network_type"); ok {
		request["NetworkType"] = v
	}
	if d.HasChange("password_inherit") {
		update = true
	}
	if v, ok := d.GetOkExists("password_inherit"); ok {
		request["PasswordInherit"] = v
	}
	if d.HasChange("period") {
		update = true
	}
	if v, ok := d.GetOk("period"); ok {
		request["Period"] = v
	}
	if d.HasChange("private_ip_address") {
		update = true
	}
	if v, ok := d.GetOk("private_ip_address"); ok {
		request["PrivateIpAddress"] = v
	}
	if d.HasChange("ram_role_name") {
		update = true
	}
	if v, ok := d.GetOk("ram_role_name"); ok {
		request["RamRoleName"] = v
	}
	if d.HasChange("resource_group_id") {
		update = true
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if d.HasChange("security_enhancement_strategy") {
		update = true
	}
	if v, ok := d.GetOk("security_enhancement_strategy"); ok {
		request["SecurityEnhancementStrategy"] = v
	}
	if d.HasChange("security_group_id") {
		update = true
	}
	if v, ok := d.GetOk("security_group_id"); ok {
		request["SecurityGroupId"] = v
	}
	if d.HasChange("security_group_ids") {
		update = true
	}
	if v, ok := d.GetOk("security_group_ids"); ok {
		request["SecurityGroupIds"] = v
	}
	if d.HasChange("security_options") {
		update = true
	}
	if v, ok := d.GetOk("security_options"); ok {
		securityOptionsMap := make(map[string]interface{})
		for _, securityOptions := range v.([]interface{}) {
			securityOptionsArg, ok := securityOptions.(map[string]interface{})
			if !ok {
				continue
			}
			// CreateLaunchTemplateVersion does not persist EnableSecureBoot,
			// so an in-place version update never carries an effective Secure Boot
			// value. Plans that change enable_secure_boot, or update a versioned field
			// while it is enabled, force a whole-template replacement instead.
			if trustedSystemMode, ok := securityOptionsArg["trusted_system_mode"].(string); ok && trustedSystemMode != "" {
				securityOptionsMap["TrustedSystemMode"] = trustedSystemMode
			}
		}
		if len(securityOptionsMap) > 0 {
			request["SecurityOptions"] = securityOptionsMap
		}
	}
	if d.HasChange("spot_duration") {
		update = true
	}
	if v, ok := d.GetOk("spot_duration"); ok {
		request["SpotDuration"] = v
	}
	if d.HasChange("spot_price_limit") {
		update = true
	}
	if v, ok := d.GetOk("spot_price_limit"); ok {
		request["SpotPriceLimit"] = v
	}
	if d.HasChange("spot_strategy") {
		update = true
	}
	if v, ok := d.GetOk("spot_strategy"); ok {
		request["SpotStrategy"] = v
	}
	if d.HasChange("system_disk") {
		update = true

		systemDiskMap := make(map[string]interface{})
		for _, systemDisk := range d.Get("system_disk").(*schema.Set).List() {
			systemDiskArg := systemDisk.(map[string]interface{})
			systemDiskMap["Category"] = systemDiskArg["category"]
			systemDiskMap["DeleteWithInstance"] = requests.NewBoolean(systemDiskArg["delete_with_instance"].(bool))
			systemDiskMap["Description"] = systemDiskArg["description"]
			systemDiskMap["Iops"] = systemDiskArg["iops"]
			systemDiskMap["DiskName"] = systemDiskArg["name"]
			systemDiskMap["PerformanceLevel"] = systemDiskArg["performance_level"]
			systemDiskMap["Size"] = requests.NewInteger(systemDiskArg["size"].(int))
			systemDiskMap["Encrypted"] = requests.NewBoolean(systemDiskArg["encrypted"].(bool))
			systemDiskMap["KMSKeyId"] = systemDiskArg["kms_key_id"]
		}
		request["SystemDisk"] = systemDiskMap
	} else {
		systemDiskMap := make(map[string]interface{})
		if d.HasChange("system_disk_category") {
			update = true
		}
		if v, ok := d.GetOk("system_disk_category"); ok {
			systemDiskMap["Category"] = v
		}
		if d.HasChange("system_disk_description") {
			update = true
		}
		if v, ok := d.GetOk("system_disk_description"); ok {
			systemDiskMap["Description"] = v
		}
		if d.HasChange("system_disk_name") {
			update = true
		}
		if v, ok := d.GetOk("system_disk_name"); ok {
			systemDiskMap["DiskName"] = v
		}
		if d.HasChange("system_disk_size") {
			update = true
		}
		if v, ok := d.GetOk("system_disk_size"); ok {
			systemDiskMap["Size"] = v
		}
		diskMap := d.Get("system_disk").(*schema.Set).List()[0].(map[string]interface{})
		systemDiskMap["DeleteWithInstance"] = diskMap["delete_with_instance"]
		systemDiskMap["Iops"] = diskMap["iops"]
		systemDiskMap["PerformanceLevel"] = diskMap["performance_level"]
		systemDiskMap["Encrypted"] = requests.NewBoolean(diskMap["encrypted"].(bool))
		systemDiskMap["KMSKeyId"] = diskMap["kms_key_id"]
		request["SystemDisk"] = systemDiskMap
	}
	if d.HasChange("tags") {
		update = true
	}
	if v, ok := d.GetOk("tags"); ok {
		count := 1
		for key, value := range v.(map[string]interface{}) {
			request[fmt.Sprintf("Tag.%d.Key", count)] = key
			request[fmt.Sprintf("Tag.%d.Value", count)] = value
			count++
		}
	}
	if d.HasChange("user_data") {
		update = true
		request["UserData"] = d.Get("user_data")
	} else if d.HasChange("userdata") {
		update = true
		request["UserData"] = d.Get("userdata")
	} else {
		if v, ok := d.GetOk("user_data"); ok {
			request["UserData"] = v
		} else if v, ok := d.GetOk("userdata"); ok {
			request["UserData"] = v
		}
	}
	if d.HasChange("vswitch_id") {
		update = true
	}
	if v, ok := d.GetOk("vswitch_id"); ok {
		request["VSwitchId"] = v
	}
	if d.HasChange("version_description") {
		update = true
	}
	if v, ok := d.GetOk("version_description"); ok {
		request["VersionDescription"] = v
	}
	if d.HasChange("vpc_id") {
		update = true
	}
	if v, ok := d.GetOk("vpc_id"); ok {
		request["VpcId"] = v
	}
	if d.HasChange("zone_id") {
		update = true
	}
	if v, ok := d.GetOk("zone_id"); ok {
		request["ZoneId"] = v
	}

	if d.HasChange("http_endpoint") {
		update = true
	}
	if v, ok := d.GetOk("http_endpoint"); ok {
		request["HttpEndpoint"] = v
	}

	if d.HasChange("http_tokens") {
		update = true
	}
	if v, ok := d.GetOk("http_tokens"); ok {
		request["HttpTokens"] = v
	}

	if d.HasChange("http_put_response_hop_limit") {
		update = true
	}
	if v, ok := d.GetOkExists("http_put_response_hop_limit"); ok && v.(int) > 0 {
		request["HttpPutResponseHopLimit"] = v
	}

	if d.HasChange("image_options") {
		update = true
	}
	if v, ok := d.GetOk("image_options"); ok {
		imageOptionsMap := make(map[string]interface{})
		for _, imageOptions := range v.([]interface{}) {
			imageOptionsArg := imageOptions.(map[string]interface{})

			if loginAsNonRoot, ok := imageOptionsArg["login_as_non_root"]; ok {
				imageOptionsMap["LoginAsNonRoot"] = loginAsNonRoot
			}
		}

		request["ImageOptions"] = imageOptionsMap
	}

	if update {
		action := "CreateLaunchTemplateVersion"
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
		logLaunchTemplateWireRequest(action, request)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		latestVersion = response["LaunchTemplateVersionNumber"]
	}

	if d.Get("update_default_version_number").(bool) || d.HasChange("default_version_number") {
		action := "ModifyLaunchTemplateDefaultVersion"
		request = map[string]interface{}{
			"LaunchTemplateId": d.Id(),
			"RegionId":         client.RegionId,
		}

		if d.Get("update_default_version_number").(bool) {
			request["DefaultVersionNumber"] = latestVersion
		} else if d.HasChange("default_version_number") {
			request["DefaultVersionNumber"] = d.Get("default_version_number")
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
	d.Partial(false)
	return resourceAliCloudEcsLaunchTemplateRead(d, meta)
}

func resourceAliCloudEcsLaunchTemplateDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	action := "DeleteLaunchTemplate"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"LaunchTemplateId": d.Id(),
	}

	if v, ok := d.GetOk("launch_template_name"); ok {
		request["LaunchTemplateName"] = v
	}
	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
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
	return nil
}

func getLaunchTemplateVersions(id string, meta interface{}) ([]interface{}, error) {
	client := meta.(*client.AliyunClient)
	action := "DescribeLaunchTemplateVersions"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"LaunchTemplateId": id,
	}
	request["PageSize"] = requests.NewInteger(50)
	request["RegionId"] = client.RegionId

	response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
	if err != nil {
		err = errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		return nil, errs.WrapError(err)
	}

	logs.AddDebug(action, response, request)
	v, err := jsonpath.Get("$.LaunchTemplateVersionSets.LaunchTemplateVersionSet", response)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.LaunchTemplateVersionSets.LaunchTemplateVersionSet", response)
	}

	if len(v.([]interface{})) < 1 {
		return nil, errs.WrapErrorf(errs.NotFoundErr("ECS", id), errs.NotFoundWithResponse, response)
	}

	return v.([]interface{}), nil
}

func deleteLaunchTemplateVersion(id string, version int, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	action := "DeleteLaunchTemplateVersion"
	var err error
	request := map[string]interface{}{
		"LaunchTemplateId": id,
	}
	request["DeleteVersion"] = &[]string{strconv.FormatInt(int64(version), 10)}
	request["RegionId"] = client.RegionId

	_, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}
