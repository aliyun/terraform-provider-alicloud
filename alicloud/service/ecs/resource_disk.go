package ecs

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceDisk() *schema.Resource {
	return &schema.Resource{
		Create: resourceDiskCreate,
		Read:   resourceDiskRead,
		Update: resourceDiskUpdate,
		Delete: resourceDiskDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		CustomizeDiff: resourceDiskCustomizeDiff,
		Schema: map[string]*schema.Schema{
			"advanced_features": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"auto_snapshot_policy_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"bursting_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"category": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"cloud", "cloud_efficiency", "cloud_essd", "cloud_ssd", "cloud_auto", "cloud_essd_entry", "cloud_regional_disk_auto", "elastic_ephemeral_disk_standard", "elastic_ephemeral_disk_premium", "cloud_agentic_disk"}, false),
				Default:      "cloud_efficiency",
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"delete_auto_snapshot": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"delete_with_instance": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"disk_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"name"},
			},
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"enable_auto_snapshot": {
				Type:       schema.TypeBool,
				Optional:   true,
				Computed:   true,
				Deprecated: "This field is deprecated. The automatic snapshot policy feature is enabled by default for a cloud disk after it is created. To use the automatic snapshot policy, apply one to the cloud disk.",
			},
			"encrypt_algorithm": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"encrypted": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"force_delete": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"image_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"instance_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"iops": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"iops_write": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"kms_key_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"multi_attach": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"payment_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"PayAsYouGo", "Subscription"}, false),
			},
			"performance_level": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"PL0", "PL1", "PL2", "PL3"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("category").(string) != "cloud_essd"
				},
			},
			"provisioned_iops": {
				Type:     schema.TypeInt,
				Optional: true,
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
			"size": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"snapshot_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"source_disk_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			// Optional+Computed: omitting storage_cluster_id keeps the current
			// placement (no implicit migrate-out); an explicit value, including
			// "" to return to the public cloud cluster, drives ModifyDiskDeployment
			// in place for ordinary disks. Agentic DiskPool changes still replace.
			"storage_cluster_id": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"storage_set_id", "storage_set_partition_number"},
			},
			"storage_set_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				ConflictsWith: []string{"storage_cluster_id"},
			},
			"storage_set_partition_number": {
				Type:          schema.TypeInt,
				Optional:      true,
				ForceNew:      true,
				ConflictsWith: []string{"storage_cluster_id"},
			},
			"tags": tags.TagsSchema(),
			"type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"offline", "online"}, false),
			},
			"zone_id": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ForceNew:      true,
				ConflictsWith: []string{"availability_zone"},
			},
			"availability_zone": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ForceNew:      true,
				Deprecated:    "Field `availability_zone` has been deprecated from provider version 1.122.0. New field `zone_id` instead",
				ConflictsWith: []string{"zone_id"},
			},
			"name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				Deprecated:    "Field `name` has been deprecated from provider version 1.122.0. New field `disk_name` instead.",
				ConflictsWith: []string{"disk_name"},
			},
		},
	}
}

// diskRawConfigString returns the raw configured string for name and whether the
// argument is present in the raw configuration. An unresolved reference is
// reported as present with known=false.
func diskRawConfigString(raw cty.Value, name string) (value string, present bool, known bool) {
	if raw == cty.NilVal || raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() || !raw.Type().HasAttribute(name) {
		return "", false, false
	}
	attr := raw.GetAttr(name)
	if attr.IsNull() {
		return "", false, false
	}
	if !attr.IsKnown() {
		return "", true, false
	}
	if !attr.Type().Equals(cty.String) {
		return "", false, false
	}
	return attr.AsString(), true, true
}

// diskRawConfigPresence reports whether name is explicitly set in the raw
// configuration and whether its value is known. Null and absent values are not
// present; an unresolved reference is present with known=false. Unlike
// diskRawConfigString it accepts any attribute type.
func diskRawConfigPresence(raw cty.Value, name string) (present bool, known bool) {
	if raw == cty.NilVal || raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() || !raw.Type().HasAttribute(name) {
		return false, false
	}
	attr := raw.GetAttr(name)
	if attr.IsNull() {
		return false, false
	}
	return true, attr.IsKnown()
}

// diskResolvedString reads a resolved string attribute from ResourceData.
func diskResolvedString(d *schema.ResourceData, key string) string {
	if v, ok := d.Get(key).(string); ok {
		return v
	}
	return ""
}

// resourceDiskCustomizeDiff enforces the cloud_agentic_disk contract at plan
// time for known target values: an Agentic Disk must be created empty in an
// Agentic DiskPool (storage_cluster_id), only supports pay-as-you-go billing and
// cannot convert its category in place — changes to or from cloud_agentic_disk
// always replace the disk. Values that are unknown at plan time are validated
// against the resolved data at apply time (validateAgenticDiskCreate and
// validateAgenticDiskUpdate).
func resourceDiskCustomizeDiff(ctx context.Context, diff *schema.ResourceDiff, meta interface{}) error {
	category, _ := diff.Get("category").(string)
	categoryKnown := diff.NewValueKnown("category")
	if categoryKnown && category == "cloud_agentic_disk" {
		if err := validateAgenticDiskPlan(diff); err != nil {
			return err
		}
		if diff.Id() != "" && diff.HasChange("storage_cluster_id") {
			if err := diff.ForceNew("storage_cluster_id"); err != nil {
				return err
			}
		}
	}
	// CreateDisk rejects storage_cluster_id together with instance_id
	// (InvalidStorageClusterId.ConflictWithInstanceId). Both arguments are read
	// from the raw configuration only: instance_id written into the state by
	// alicloud_ecs_disk_attachment must not be mistaken for a conflict. The
	// conflict only applies when CreateDisk will run (create or replacement):
	// an existing ordinary disk may keep instance_id configured while changing
	// storage_cluster_id, because that update migrates in place.
	raw := diff.GetRawConfig()
	cluster, clusterPresent, clusterKnown := diskRawConfigString(raw, "storage_cluster_id")
	instance, instancePresent, instanceKnown := diskRawConfigString(raw, "instance_id")
	if clusterPresent && instancePresent && (diff.Id() == "" || diskPlanReplacesDisk(diff)) {
		if clusterKnown && instanceKnown {
			if cluster != "" && instance != "" {
				return fmt.Errorf("invalid combination of arguments: \"storage_cluster_id\" and \"instance_id\" are mutually exclusive (CreateDisk rejects them with InvalidStorageClusterId.ConflictWithInstanceId); create the disk without instance_id and attach it with alicloud_ecs_disk_attachment instead")
			}
		} else if diff.Id() != "" {
			if (clusterKnown && cluster != "") || (instanceKnown && instance != "") || (!clusterKnown && !instanceKnown) {
				return fmt.Errorf("invalid combination of arguments: \"storage_cluster_id\" and \"instance_id\" are mutually exclusive and at least one of them is still unknown at plan time (CreateDisk rejects them with InvalidStorageClusterId.ConflictWithInstanceId); remove one of them, or apply the resources it depends on first and plan again, because the replacement would destroy the existing disk before CreateDisk runs")
			}
		}
	}
	// An explicit empty storage_cluster_id must reach Update to migrate an
	// ordinary disk back to the public cloud cluster. SDKv2 treats an empty
	// string on a Computed attribute as "unset" and drops the diff, so keep the
	// explicit empty value for an existing disk that currently tracks a cluster.
	if diff.Id() != "" && clusterPresent && clusterKnown && cluster == "" {
		if oldCluster, _ := diff.GetChange("storage_cluster_id"); fmt.Sprint(oldCluster) != "" && fmt.Sprint(oldCluster) != "<nil>" {
			if err := diff.SetNew("storage_cluster_id", ""); err != nil {
				return err
			}
		}
	}
	if diff.Id() == "" {
		return nil
	}
	// Only pay-as-you-go disks can be migrated by ModifyDiskDeployment. A disk
	// that remains Subscription cannot change its placement: reject at plan
	// time and point to an explicit billing conversion first.
	if diff.HasChange("storage_cluster_id") && categoryKnown && category != "cloud_agentic_disk" && diff.NewValueKnown("payment_type") {
		oldCategory, newCategory := diff.GetChange("category")
		if fmt.Sprint(oldCategory) != "cloud_agentic_disk" && fmt.Sprint(newCategory) != "cloud_agentic_disk" {
			oldPayment, _ := diff.GetChange("payment_type")
			if fmt.Sprint(diff.Get("payment_type")) == "Subscription" && fmt.Sprint(oldPayment) == "Subscription" {
				return fmt.Errorf("storage_cluster_id cannot be changed while payment_type is %q: only pay-as-you-go disks can be migrated; convert the disk to PayAsYouGo first and apply the placement change separately", "Subscription")
			}
		}
	}
	oldRaw, newRaw := diff.GetChange("category")
	oldCategory, _ := oldRaw.(string)
	newCategory, _ := newRaw.(string)
	if !diff.HasChange("category") {
		return nil
	}
	if !categoryKnown {
		if oldCategory == "cloud_agentic_disk" {
			return fmt.Errorf("category must be known at plan time when replacing an existing %q disk: apply the resources it depends on first and then plan again; changes to or from %q require disk replacement", "cloud_agentic_disk", "cloud_agentic_disk")
		}
		// A non-Agentic disk with an unknown target category is allowed at plan
		// time; the resolved value is validated at apply time.
		return nil
	}
	if oldCategory == "cloud_agentic_disk" || newCategory == "cloud_agentic_disk" {
		if err := diff.ForceNew("category"); err != nil {
			return err
		}
	}
	return nil
}

func diskUnfinishedOrderError(err error) bool {
	for err != nil {
		if complexError, ok := err.(*errs.ComplexError); ok && complexError.Cause != nil {
			err = complexError.Cause
			continue
		}
		sdkError, ok := err.(*tea.SDKError)
		return ok && tea.StringValue(sdkError.Code) == "OperationDenied.UnfinishedOrder"
	}
	return false
}

// diskDeploymentFirst reports whether the placement migration must run before
// the billing conversion within one apply: only pay-as-you-go disks can be
// migrated, so converting PayAsYouGo to Subscription migrates first, while
// converting Subscription to PayAsYouGo converts billing first.
func diskDeploymentFirst(oldPayment, newPayment string, chargeTypeChange, deploymentChange bool) bool {
	return deploymentChange && chargeTypeChange && newPayment == "Subscription" && oldPayment == "PayAsYouGo"
}

// diskPlanReplacesDisk reports whether the planned diff replaces the existing
// disk, which means CreateDisk will run for the new disk.
func diskPlanReplacesDisk(diff *schema.ResourceDiff) bool {
	for _, key := range []string{"encrypted", "kms_key_id", "multi_attach", "snapshot_id", "storage_set_id", "storage_set_partition_number", "zone_id", "availability_zone"} {
		if diff.HasChange(key) {
			return true
		}
	}
	if diff.HasChange("category") {
		oldRaw, newRaw := diff.GetChange("category")
		if fmt.Sprint(oldRaw) == "cloud_agentic_disk" || fmt.Sprint(newRaw) == "cloud_agentic_disk" {
			return true
		}
	}
	return false
}

// validateAgenticDiskPlan enforces the cloud_agentic_disk contract at plan time
// when the target category is known. payment_type, instance_id, snapshot_id and
// performance_level are Optional+Computed, so their planned values are merged
// with prior state for existing disks; they are therefore checked through the
// raw configuration to avoid rejecting a state value the user did not set.
// Explicit zero values (provisioned_iops=0, bursting_enabled=false, empty
// strings) are allowed. Unknown values are deferred to apply-time validation.
func validateAgenticDiskPlan(diff *schema.ResourceDiff) error {
	raw := diff.GetRawConfig()
	// Replacing an existing disk destroys it before the new one is created, so
	// a forbidden argument that is still unknown at plan time is rejected here
	// instead of being deferred to apply-time validation: the old disk would
	// already be gone when CreateDisk fails. storage_cluster_id stays exempt —
	// it is required (not forbidden) and unknown references such as
	// alicloud_ebs_disk_pool.default.id must keep working. Arguments removed from the
	// configuration (absent or null) keep being merged from prior state and are
	// not rejected.
	if diff.Id() != "" {
		for _, field := range []string{"payment_type", "instance_id", "snapshot_id", "performance_level", "provisioned_iops", "bursting_enabled"} {
			if present, known := diskRawConfigPresence(raw, field); present && !known {
				return fmt.Errorf("%s is not supported when category is %q and its value is still unknown at plan time: remove the argument, or apply the resources it depends on first and plan again, before the existing disk is replaced", field, "cloud_agentic_disk")
			}
		}
	}
	if paymentType, present, known := diskRawConfigString(raw, "payment_type"); present && known && paymentType == "Subscription" {
		return fmt.Errorf("payment_type %q is not supported when category is %q: Agentic Disks only support pay-as-you-go billing", "Subscription", "cloud_agentic_disk")
	}
	if instanceID, present, known := diskRawConfigString(raw, "instance_id"); present && known && instanceID != "" {
		return fmt.Errorf("instance_id is not supported when category is %q: Agentic Disks are pay-as-you-go only and can be attached with alicloud_ecs_disk_attachment after creation", "cloud_agentic_disk")
	}
	if snapshotID, present, known := diskRawConfigString(raw, "snapshot_id"); present && known && snapshotID != "" {
		return fmt.Errorf("snapshot_id is not supported when category is %q: an Agentic Disk must be created empty in an Agentic DiskPool", "cloud_agentic_disk")
	}
	if performanceLevel, present, known := diskRawConfigString(raw, "performance_level"); present && known && performanceLevel != "" {
		return fmt.Errorf("performance_level is not supported when category is %q: it is only valid for cloud_essd disks", "cloud_agentic_disk")
	}
	if storageClusterID, present, known := diskRawConfigString(raw, "storage_cluster_id"); !present || (known && storageClusterID == "") {
		return fmt.Errorf("storage_cluster_id is required when category is %q: an Agentic Disk must be created in an Agentic DiskPool", "cloud_agentic_disk")
	}
	if diff.NewValueKnown("provisioned_iops") {
		if v, ok := diff.Get("provisioned_iops").(int); ok && v != 0 {
			return fmt.Errorf("provisioned_iops is not supported when category is %q: it is only valid for cloud_auto disks", "cloud_agentic_disk")
		}
	}
	if diff.NewValueKnown("bursting_enabled") {
		if v, ok := diff.Get("bursting_enabled").(bool); ok && v {
			return fmt.Errorf("bursting_enabled is not supported when category is %q: it is only valid for cloud_auto disks", "cloud_agentic_disk")
		}
	}
	return nil
}

// validateAgenticDiskCreate re-checks the resolved cloud_agentic_disk contract
// right before CreateDisk so values that were unknown at plan time cannot reach
// the API with an invalid combination. The SDKv2 replacement flow re-derives
// ResourceData from the diff alone (prior state cleared), so these resolved
// values reflect the planned target only.
func validateAgenticDiskCreate(d *schema.ResourceData) error {
	if diskResolvedString(d, "category") != "cloud_agentic_disk" {
		return nil
	}
	if diskResolvedString(d, "storage_cluster_id") == "" {
		return fmt.Errorf("storage_cluster_id is required when category is %q: an Agentic Disk must be created in an Agentic DiskPool", "cloud_agentic_disk")
	}
	if instanceID := diskResolvedString(d, "instance_id"); instanceID != "" {
		return fmt.Errorf("instance_id is not supported when category is %q: Agentic Disks are pay-as-you-go only and can be attached with alicloud_ecs_disk_attachment after creation", "cloud_agentic_disk")
	}
	if paymentType := diskResolvedString(d, "payment_type"); paymentType == "Subscription" {
		return fmt.Errorf("payment_type %q is not supported when category is %q: Agentic Disks only support pay-as-you-go billing", "Subscription", "cloud_agentic_disk")
	}
	if performanceLevel := diskResolvedString(d, "performance_level"); performanceLevel != "" {
		return fmt.Errorf("performance_level is not supported when category is %q: it is only valid for cloud_essd disks", "cloud_agentic_disk")
	}
	if snapshotID := diskResolvedString(d, "snapshot_id"); snapshotID != "" {
		return fmt.Errorf("snapshot_id is not supported when category is %q: an Agentic Disk must be created empty in an Agentic DiskPool", "cloud_agentic_disk")
	}
	if _, ok := d.GetOk("provisioned_iops"); ok {
		return fmt.Errorf("provisioned_iops is not supported when category is %q: it is only valid for cloud_auto disks", "cloud_agentic_disk")
	}
	if _, ok := d.GetOk("bursting_enabled"); ok {
		return fmt.Errorf("bursting_enabled is not supported when category is %q: it is only valid for cloud_auto disks", "cloud_agentic_disk")
	}
	return nil
}

// validateAgenticDiskUpdate blocks in-place updates that would send an
// unsupported request when the current or resolved target category is
// cloud_agentic_disk. It runs before any write RPC. instance_id, snapshot_id and
// performance_level are not re-checked here: they either force a replacement or
// have no in-place write path, and their resolved values merge prior state.
func validateAgenticDiskUpdate(d *schema.ResourceData) error {
	if d.IsNewResource() {
		return nil
	}
	oldRaw, newRaw := d.GetChange("category")
	wasAgentic := fmt.Sprint(oldRaw) == "cloud_agentic_disk"
	isAgentic := fmt.Sprint(newRaw) == "cloud_agentic_disk"
	if !wasAgentic && !isAgentic {
		return nil
	}
	if d.HasChange("category") {
		return fmt.Errorf("category change to or from %q must replace the disk and cannot be applied in place", "cloud_agentic_disk")
	}
	if d.HasChange("storage_cluster_id") {
		return fmt.Errorf("storage_cluster_id cannot be changed in place when category is %q: an Agentic Disk must be replaced in its Agentic DiskPool", "cloud_agentic_disk")
	}
	if paymentType := diskResolvedString(d, "payment_type"); paymentType == "Subscription" {
		return fmt.Errorf("payment_type %q is not supported when category is %q: Agentic Disks only support pay-as-you-go billing", "Subscription", "cloud_agentic_disk")
	}
	if _, ok := d.GetOk("provisioned_iops"); ok {
		return fmt.Errorf("provisioned_iops is not supported when category is %q: it is only valid for cloud_auto disks", "cloud_agentic_disk")
	}
	if _, ok := d.GetOk("bursting_enabled"); ok {
		return fmt.Errorf("bursting_enabled is not supported when category is %q: it is only valid for cloud_auto disks", "cloud_agentic_disk")
	}
	return nil
}

func resourceDiskCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	if err := validateAgenticDiskCreate(d); err != nil {
		return err
	}
	// CreateDisk rejects storage_cluster_id together with instance_id
	// (InvalidStorageClusterId.ConflictWithInstanceId); fail before sending the
	// RPC instead of relying on the API error. Agentic Disks are already covered
	// by validateAgenticDiskCreate above; this guard mainly protects ordinary
	// disks whose arguments were unknown at plan time.
	if diskResolvedString(d, "storage_cluster_id") != "" && diskResolvedString(d, "instance_id") != "" {
		return fmt.Errorf("invalid combination of arguments: \"storage_cluster_id\" and \"instance_id\" are mutually exclusive (CreateDisk rejects them with InvalidStorageClusterId.ConflictWithInstanceId); create the disk in the disk pool first and attach it with alicloud_ecs_disk_attachment instead")
	}

	action := "CreateDisk"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if v, ok := d.GetOk("encrypt_algorithm"); ok {
		request["EncryptAlgorithm"] = v
	}
	if v, ok := d.GetOkExists("encrypted"); ok {
		request["Encrypted"] = v
	}
	if v, ok := d.GetOk("instance_id"); ok {
		request["InstanceId"] = v
	}
	if v, ok := d.GetOk("category"); ok {
		request["DiskCategory"] = v
	}
	if v, ok := d.GetOkExists("size"); ok {
		request["Size"] = v
	}
	if v, ok := d.GetOk("disk_name"); ok {
		request["DiskName"] = v
	} else if v, ok := d.GetOk("name"); ok {
		request["DiskName"] = v
	}
	if v, ok := d.GetOk("performance_level"); ok {
		request["PerformanceLevel"] = v
	}
	if v, ok := d.GetOk("snapshot_id"); ok {
		request["SnapshotId"] = v
	}
	if v, ok := d.GetOk("zone_id"); ok {
		request["ZoneId"] = v
	} else if v, ok := d.GetOk("availability_zone"); ok {
		request["ZoneId"] = v
	}
	if v, ok := d.GetOk("kms_key_id"); ok {
		request["KMSKeyId"] = v
	}
	if v, ok := d.GetOk("multi_attach"); ok {
		request["MultiAttach"] = v
	}
	isAgenticCreate := diskResolvedString(d, "category") == "cloud_agentic_disk"
	// Agentic Disks do not support ProvisionedIops or BurstingEnabled; skip the
	// explicit zero/false values so they are not sent to the API.
	if v, ok := d.GetOkExists("provisioned_iops"); ok && !isAgenticCreate {
		request["ProvisionedIops"] = v
	}
	if v, ok := d.GetOkExists("bursting_enabled"); ok && !isAgenticCreate {
		request["BurstingEnabled"] = v
	}
	if v, ok := d.GetOk("storage_cluster_id"); ok {
		request["StorageClusterId"] = v
	}
	if v, ok := d.GetOk("storage_set_id"); ok {
		request["StorageSetId"] = v
	}
	if v, ok := d.GetOkExists("storage_set_partition_number"); ok {
		request["StorageSetPartitionNumber"] = v
	}
	if v, ok := d.GetOk("advanced_features"); ok {
		request["AdvancedFeatures"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "UnknownError", "LastTokenProcessing"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_disk", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["DiskId"]))

	// Setting instanceId aims to creating the PrePaid disk and the job is async
	if fmt.Sprint(request["InstanceId"]) != "" {
		service := NewService(client)
		stateConf := helper.BuildStateConf([]string{}, []string{"Available", "In_use"}, d.Timeout(schema.TimeoutCreate), 10*time.Second, service.DiskStateRefreshFunc(d.Id(), "Status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	return resourceDiskUpdate(d, meta)
}

func resourceDiskRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	service := NewService(client)

	// storage_cluster_id is Optional+Computed: omitting it from the config keeps
	// the refreshed state value (no implicit migrate-in/migrate-out), so a Read
	// can always backfill the placement reported by DescribeDisks. This makes
	// placement drift visible for legacy disks whose state never tracked the
	// field and lets an explicit storage_cluster_id = "" plan an in-place
	// migrate-out. Missing or null responses keep the known state; an explicit
	// empty response clears a stale placement.
	objectRaw, err := service.DescribeDisk(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_disk DescribeDisk Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if objectRaw["AutoSnapshotPolicyId"] != nil {
		d.Set("auto_snapshot_policy_id", objectRaw["AutoSnapshotPolicyId"])
	} else {
		d.Set("auto_snapshot_policy_id", "")
	}
	if objectRaw["BurstingEnabled"] != nil {
		d.Set("bursting_enabled", objectRaw["BurstingEnabled"])
	}
	if objectRaw["Category"] != nil {
		d.Set("category", objectRaw["Category"])
	}
	if objectRaw["CreationTime"] != nil {
		d.Set("create_time", objectRaw["CreationTime"])
	}
	if objectRaw["DeleteAutoSnapshot"] != nil {
		d.Set("delete_auto_snapshot", objectRaw["DeleteAutoSnapshot"])
	}
	if objectRaw["DeleteWithInstance"] != nil {
		d.Set("delete_with_instance", objectRaw["DeleteWithInstance"])
	}
	if objectRaw["Description"] != nil {
		d.Set("description", objectRaw["Description"])
	}
	if objectRaw["DiskName"] != nil {
		d.Set("disk_name", objectRaw["DiskName"])
		d.Set("name", objectRaw["DiskName"])
	}
	if objectRaw["EnableAutoSnapshot"] != nil {
		d.Set("enable_auto_snapshot", objectRaw["EnableAutoSnapshot"])
	}
	if objectRaw["Encrypted"] != nil {
		d.Set("encrypted", objectRaw["Encrypted"])
	}
	if objectRaw["ImageId"] != nil {
		d.Set("image_id", objectRaw["ImageId"])
	} else {
		d.Set("image_id", "")
	}
	if objectRaw["InstanceId"] != nil {
		d.Set("instance_id", objectRaw["InstanceId"])
	}
	if objectRaw["IOPS"] != nil {
		d.Set("iops", objectRaw["IOPS"])
	} else {
		d.Set("iops", 0)
	}
	if objectRaw["IOPSWrite"] != nil {
		d.Set("iops_write", objectRaw["IOPSWrite"])
	} else {
		d.Set("iops_write", 0)
	}
	if objectRaw["KMSKeyId"] != nil {
		d.Set("kms_key_id", objectRaw["KMSKeyId"])
	}
	if objectRaw["MultiAttach"] != nil {
		d.Set("multi_attach", objectRaw["MultiAttach"])
	}
	if objectRaw["DiskChargeType"] != nil {
		d.Set("payment_type", convertDiskPaymentTypeResponse(objectRaw["DiskChargeType"]))
	}
	if objectRaw["PerformanceLevel"] != nil {
		d.Set("performance_level", objectRaw["PerformanceLevel"])
	}
	if objectRaw["ProvisionedIops"] != nil {
		d.Set("provisioned_iops", objectRaw["ProvisionedIops"])
	}
	if objectRaw["RegionId"] != nil {
		d.Set("region_id", objectRaw["RegionId"])
	}
	if objectRaw["ResourceGroupId"] != nil {
		d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	}
	if objectRaw["Size"] != nil {
		d.Set("size", objectRaw["Size"])
	}
	if objectRaw["SourceDiskId"] != nil {
		d.Set("source_disk_id", objectRaw["SourceDiskId"])
	} else {
		d.Set("source_disk_id", "")
	}
	if objectRaw["SourceSnapshotId"] != nil {
		d.Set("snapshot_id", objectRaw["SourceSnapshotId"])
	}
	if objectRaw["Status"] != nil {
		d.Set("status", objectRaw["Status"])
	}
	if storageClusterID, present := objectRaw["StorageClusterId"]; present && storageClusterID != nil {
		// Missing or null values keep the known state unchanged.
		d.Set("storage_cluster_id", storageClusterID)
	}
	if objectRaw["StorageSetId"] != nil {
		d.Set("storage_set_id", objectRaw["StorageSetId"])
	}
	if objectRaw["StorageSetPartitionNumber"] != nil {
		d.Set("storage_set_partition_number", objectRaw["StorageSetPartitionNumber"])
	}
	if objectRaw["ZoneId"] != nil {
		d.Set("zone_id", objectRaw["ZoneId"])
		d.Set("availability_zone", objectRaw["ZoneId"])
	}

	tagsMaps, _ := jsonpath.Get("$.Tags.Tag", objectRaw)
	d.Set("tags", tags.TagsToMap(tagsMaps))

	return nil
}

func resourceDiskUpdate(d *schema.ResourceData, meta interface{}) error {
	if err := validateAgenticDiskUpdate(d); err != nil {
		return err
	}
	// ModifyDiskDeployment only accepts pay-as-you-go disks. When the same
	// apply also changes payment_type, run the placement change while the disk
	// is still pay-as-you-go: migrate first when converting to Subscription,
	// and after the conversion when converting to PayAsYouGo. A disk that
	// stays Subscription cannot be migrated; reject before any write RPC.
	oldPayment, _ := d.GetChange("payment_type")
	newPayment := fmt.Sprint(d.Get("payment_type"))
	chargeTypeChange := !d.IsNewResource() && d.HasChange("payment_type")
	deploymentChange := !d.IsNewResource() && d.HasChange("storage_cluster_id")
	if deploymentChange && newPayment == "Subscription" && !(chargeTypeChange && fmt.Sprint(oldPayment) == "PayAsYouGo") {
		return fmt.Errorf("storage_cluster_id cannot be changed while payment_type is %q: only pay-as-you-go disks can be migrated; convert the disk to PayAsYouGo first and apply the placement change separately", "Subscription")
	}
	instanceId := d.Get("instance_id").(string)
	client := meta.(*tfclient.AliyunClient)
	service := NewService(client)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	// needBurstingPost defers the BurstingEnabled API call to after ModifyDiskSpec +
	// WaitForState when category is being changed to cloud_auto in the same apply.
	// BurstingEnabled is only valid on cloud_auto disks (OpenAPI returns an error if
	// specified on a disk that does not support performance burst).
	needBurstingPost := false
	d.Partial(true)

	action := "ModifyDiskAttribute"
	var err error
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DiskId"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChange("delete_auto_snapshot") {
		update = true
		request["DeleteAutoSnapshot"] = d.Get("delete_auto_snapshot")
	}

	objectRaw, err := service.DescribeDisk(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	if v, present := objectRaw["InstanceId"]; present && v != nil {
		instanceId = fmt.Sprint(v)
	}
	if chargeTypeChange && instanceId == "" {
		return fmt.Errorf("instance_id is required when changing payment_type: ModifyDiskChargeType requires the ID of the instance to which the disk is attached")
	}
	if fmt.Sprint(objectRaw["DeleteWithInstance"]) != fmt.Sprint(d.Get("delete_with_instance")) {
		update = true
		request["DeleteWithInstance"] = d.Get("delete_with_instance")
	}

	if !d.IsNewResource() && d.HasChange("description") {
		update = true
		request["Description"] = d.Get("description")
	}

	if !d.IsNewResource() && d.HasChange("disk_name") {
		update = true
		request["DiskName"] = d.Get("disk_name")
	}

	if !d.IsNewResource() && d.HasChange("name") {
		update = true
		request["DiskName"] = d.Get("name")
	}

	enableAutoSnapshot, ok := d.GetOkExists("enable_auto_snapshot")
	if ok && fmt.Sprint(objectRaw["EnableAutoSnapshot"]) != fmt.Sprint(enableAutoSnapshot) {
		update = true
		request["EnableAutoSnapshot"] = enableAutoSnapshot
	}

	if !d.IsNewResource() && d.HasChange("bursting_enabled") {
		// When category is being changed to cloud_auto in the same apply, the disk is
		// still on its previous category (e.g. cloud_essd) at this point, so setting
		// BurstingEnabled here would fail. Defer it to after ModifyDiskSpec +
		// WaitForState so the disk is already cloud_auto. When category is unchanged
		// or transitions away from cloud_auto, setting it here is safe because the
		// disk is still cloud_auto at this point when disabling the burst feature.
		if d.HasChange("category") && d.Get("category").(string) == "cloud_auto" {
			needBurstingPost = true
		} else if d.Get("category").(string) != "cloud_agentic_disk" {
			update = true
			request["BurstingEnabled"] = d.Get("bursting_enabled")
		}
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	update = false
	action = "ResizeDisk"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DiskId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() && d.HasChange("size") {
		update = true
	}
	request["NewSize"] = d.Get("size")
	if v, ok := d.GetOk("type"); ok {
		request["Type"] = v
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"LastTokenProcessing", "InternalError"}) || helper.NeedRetry(err) {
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
	action = "JoinResourceGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ResourceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	request["ResourceType"] = "disk"
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"InternalError"}) || helper.NeedRetry(err) {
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
	action = "ModifyDiskSpec"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DiskId"] = d.Id()

	if !d.IsNewResource() && d.HasChange("performance_level") {
		update = true
		request["PerformanceLevel"] = d.Get("performance_level")
	}

	if !d.IsNewResource() && d.HasChange("category") {
		update = true
		request["DiskCategory"] = d.Get("category")
	}

	if !d.IsNewResource() && d.HasChange("provisioned_iops") {
		// ProvisionedIops is only valid on cloud_auto disks. When category is
		// transitioning to a non-cloud_auto value, ModifyDiskSpec rejects
		// ProvisionedIops (any value, including 0) with
		// ProvisionedIopsForDiskCategoryUnsupported; the disk's ProvisionedIops
		// is implicitly cleared by the category change, so skip the explicit
		// set in that case. When category is unchanged or transitions to
		// cloud_auto, the target category supports ProvisionedIops and the
		// direct set is safe.
		if category := d.Get("category").(string); category != "cloud_agentic_disk" && (!d.HasChange("category") || category == "cloud_auto") {
			update = true
			request["ProvisionedIops"] = d.Get("provisioned_iops")
		}
	}

	if update {
		if v, ok := d.GetOk("dry_run"); ok {
			request["DryRun"] = v
		}
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "Throttling.ConcurrentLimitExceeded", "DiskInCoolingPeriod"}) || helper.NeedRetry(err) {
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

		// Category conversion (e.g. cloud_essd -> cloud_auto) is applied asynchronously
		// by ECS: after ModifyDiskSpec returns, DescribeDisks may report Status
		// "Modifying" during the transition, and even after Status returns to
		// "Available" the Category field can still report the previous value. Two
		// separate waits cannot exclude such interleavings (e.g. a response reading
		// Status=Available with the old category followed by one reading
		// Modifying with the new category), so on the category-change path both
		// fields are checked within one DescribeDisks response: the wait completes
		// only when Status is Available/In_use AND Category equals the requested
		// value, so the deferred BurstingEnabled update below, which is only valid
		// on cloud_auto disks, is not issued while the disk is still converting
		// (BurstingEnabledForModifyingDiskUnsupported). Conversion duration depends
		// on the disk (throughput, capacity, previous category) and comes with no
		// completion guarantee, so the wait uses the configured update timeout as-is
		// instead of a multiplied budget; set `timeouts.update` explicitly for large
		// disks whose conversion may take longer.
		if d.HasChange("category") {
			targetCategory := d.Get("category").(string)
			categoryConf := helper.BuildStateConf([]string{"Modifying", "CategoryConverting"}, []string{"Available", "In_use"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, func() (interface{}, string, error) {
				objectRaw, err := service.DescribeDisk(d.Id())
				return diskCategoryTransitionRefresh(objectRaw, err, targetCategory)
			})
			if _, err := categoryConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		} else {
			// With an empty Pending list the state machine keeps polling through any
			// unknown state (including "Modifying" on non-category updates) until the
			// target or the timeout.
			stateConf := helper.BuildStateConf([]string{}, []string{"Available", "In_use"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, service.DiskStateRefreshFunc(d.Id(), "Status", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}
	// Deferred BurstingEnabled set: category has just been changed to cloud_auto and
	// the Status + Category WaitForState above confirmed the disk reached the target
	// category, so BurstingEnabled is valid.
	if needBurstingPost {
		update = true
		action = "ModifyDiskAttribute"
		request = make(map[string]interface{})
		query = make(map[string]interface{})
		request["DiskId"] = d.Id()
		request["RegionId"] = client.RegionId
		request["BurstingEnabled"] = d.Get("bursting_enabled")
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	billingDeploymentDeadline := time.Now().Add(d.Timeout(schema.TimeoutUpdate))
	runChargeType := func() error {
		if !chargeTypeChange {
			return nil
		}
		action := "ModifyDiskChargeType"
		request := map[string]interface{}{}
		query := map[string]interface{}{}
		request["DiskIds"] = convert.ConvertListToJsonString([]interface{}{d.Id()})
		request["RegionId"] = client.RegionId
		request["ClientToken"] = helper.BuildClientToken(action)
		request["AutoPay"] = true
		request["InstanceId"] = instanceId
		request["DiskChargeType"] = convertDiskPaymentTypeRequest(d.Get("payment_type").(string))
		remaining := time.Until(billingDeploymentDeadline)
		if remaining <= 0 {
			return context.DeadlineExceeded
		}
		response, err := helper.RetryWithPolicy(context.Background(), remaining, helper.DefaultWritePolicy().WithExtraCodes("LastOrderProcessing", "OrderCreationFailed").WithExtraRetryable(diskUnfinishedOrderError), func() (map[string]interface{}, error) {
			return client.RpcPost("Ecs", "2014-05-26", action, query, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(request["DiskChargeType"])}, time.Until(billingDeploymentDeadline), 1*time.Second, service.DiskStateRefreshFunc(d.Id(), "DiskChargeType", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		return nil
	}

	runDeployment := func() error {
		if !deploymentChange {
			return nil
		}
		action := "ModifyDiskDeployment"
		request := map[string]interface{}{}
		query := map[string]interface{}{}
		request["DiskId"] = d.Id()
		request["RegionId"] = client.RegionId
		// An empty StorageClusterId migrates the disk from a dedicated block
		// storage cluster back to the public cloud block storage cluster.
		targetCluster := d.Get("storage_cluster_id").(string)
		request["StorageClusterId"] = targetCluster
		if v, ok := d.GetOk("dry_run"); ok {
			request["DryRun"] = v
		}
		// ModifyDiskDeployment has no ClientToken, so only pre-execution
		// throttling and the transient DiskCreatingSnapshot conflict are
		// retried. Quota/state errors (DiskLimitExceeded, IncorrectDiskStatus)
		// surface immediately instead of retrying for the whole update timeout.
		remaining := time.Until(billingDeploymentDeadline)
		if remaining <= 0 {
			return context.DeadlineExceeded
		}
		response, err := helper.RetryWithPolicy(context.Background(), remaining, helper.NonIdempotentWritePolicy().WithExtraCodes("DiskCreatingSnapshot"), func() (map[string]interface{}, error) {
			return client.RpcPost("Ecs", "2014-05-26", action, query, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		taskId := ""
		if v, ok := response["TaskId"]; ok && v != nil {
			taskId = fmt.Sprint(v)
		}
		if taskId == "" || taskId == "<nil>" {
			// No TaskId returned: wait until the reported placement matches the
			// requested cluster instead of accepting the pre-deployment state.
			stateConf := helper.BuildStateConf([]string{}, []string{"done"}, time.Until(billingDeploymentDeadline), 1*time.Second, func() (interface{}, string, error) {
				objectRaw, err := service.DescribeDisk(d.Id())
				return diskPlacementRefresh(objectRaw, err, targetCluster)
			})
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, "Resource %s: waiting for %s without TaskId failed", d.Id(), action)
			}
		} else {
			stateConf := helper.BuildStateConf([]string{}, []string{"Finished"}, time.Until(billingDeploymentDeadline), 1*time.Second, service.AsyncTaskStateRefreshFunc(taskId, []string{"Failed"}, time.Until(billingDeploymentDeadline)))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, "Resource %s: waiting for %s task %s failed", d.Id(), action, taskId)
			}
		}
		return nil
	}

	deploymentFirst := diskDeploymentFirst(fmt.Sprint(oldPayment), newPayment, chargeTypeChange, deploymentChange)
	if deploymentFirst {
		if err := runDeployment(); err != nil {
			return err
		}
		if err := runChargeType(); err != nil {
			return err
		}
	} else {
		if err := runChargeType(); err != nil {
			return err
		}
		if err := runDeployment(); err != nil {
			return err
		}
	}

	if !d.IsNewResource() && d.HasChange("tags") {
		if err := service.SetResourceTags(d, "disk"); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Partial(false)
	return resourceDiskRead(d, meta)
}

func resourceDiskDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	service := NewService(client)

	objectRaw, err := service.DescribeDisk(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_disk DescribeDisk Failed!!! %s", err)
			return nil
		}
		return errs.WrapError(err)
	}

	switch diskDeleteDecisionFor(d.Get("force_delete").(bool), objectRaw) {
	case diskDeleteForce:
		return resourceDiskForceDelete(d, client, service, objectRaw)
	case diskDeleteDropState:
		log.Printf("[DEBUG] Resource alicloud_ecs_disk %s charge type is PrePaid and its attribute DeleteWithInstance is true, so it will remove from state.", d.Id())
		return nil
	default:
		return resourceDiskRelease(d, client)
	}
}

type diskDeleteDecision int

const (
	diskDeleteRelease diskDeleteDecision = iota
	diskDeleteDropState
	diskDeleteForce
)

// diskDeleteDecisionFor picks the delete behavior: an explicit force_delete
// takes priority over the legacy PrePaid + DeleteWithInstance=true branch,
// which only removes the disk from state without destroying it.
func diskDeleteDecisionFor(forceDelete bool, objectRaw map[string]interface{}) diskDeleteDecision {
	if forceDelete {
		return diskDeleteForce
	}
	if fmt.Sprint(objectRaw["DiskChargeType"]) == "PrePaid" && fmt.Sprint(objectRaw["DeleteWithInstance"]) == "true" {
		return diskDeleteDropState
	}
	return diskDeleteRelease
}

// diskForceDeletePlan lists the steps still required to force delete a disk
// according to the latest DescribeDisks response, so a destroy that is retried
// after a partial failure skips the steps a previous attempt already completed
// (for example the PrePaid to PostPaid conversion, which is rate limited to one
// successful call per disk every five minutes).
type diskForceDeletePlan struct {
	convertChargeType bool
	detach            bool
	instanceId        string
}

func newDiskForceDeletePlan(id string, objectRaw map[string]interface{}, stateInstanceId string) (*diskForceDeletePlan, error) {
	if fmt.Sprint(objectRaw["MultiAttach"]) == "Enabled" {
		return nil, fmt.Errorf("cannot force delete the multi-attach disk %s: multi-attach disks do not support charge type conversion or detaching with DeleteWithInstance=false, so release the disk manually or disable multi-attach first", id)
	}

	describeInstanceId := ""
	if v, ok := objectRaw["InstanceId"]; ok && v != nil {
		describeInstanceId = fmt.Sprint(v)
	}
	plan := &diskForceDeletePlan{
		convertChargeType: fmt.Sprint(objectRaw["DiskChargeType"]) == "PrePaid",
		detach:            fmt.Sprint(objectRaw["Status"]) == "In_use" || describeInstanceId != "",
		instanceId:        describeInstanceId,
	}
	if plan.instanceId == "" {
		plan.instanceId = stateInstanceId
	}
	if plan.instanceId == "" {
		if plan.convertChargeType {
			return nil, fmt.Errorf("cannot force delete the PrePaid disk %s: converting it to PayAsYouGo requires the ID of the instance it is attached to, but DescribeDisks neither reports one nor is instance_id set in the resource state; attach the disk to an instance or release it manually", id)
		}
		if plan.detach {
			return nil, fmt.Errorf("cannot force delete the disk %s: it is in use but DescribeDisks neither reports an instance ID nor is instance_id set in the resource state, so it cannot be detached", id)
		}
	}
	return plan, nil
}

// resourceDiskForceDelete releases a disk even when it is a PrePaid data disk:
// it converts the disk to PostPaid, detaches it with DeleteWithInstance=false
// and releases it once it is Available.
func resourceDiskForceDelete(d *schema.ResourceData, client *tfclient.AliyunClient, service *Service, objectRaw map[string]interface{}) error {
	stateInstanceId, _ := d.Get("instance_id").(string)
	return forceDeleteDisk(d.Id(), d.Timeout(schema.TimeoutDelete), client, service, objectRaw, stateInstanceId)
}

// forceDeleteDisk implements the forced release sequence. A disk that is
// already gone when the conversion runs (ModifyDiskChargeType returns
// InvalidDiskIds.NotFound) ends the sequence successfully: the target is
// released and there is nothing left to detach or delete.
func forceDeleteDisk(id string, timeout time.Duration, client *tfclient.AliyunClient, service *Service, objectRaw map[string]interface{}, stateInstanceId string) error {
	plan, err := newDiskForceDeletePlan(id, objectRaw, stateInstanceId)
	if err != nil {
		return err
	}

	if plan.convertChargeType {
		vanished, err := convertDiskToPostPaid(id, timeout, client, plan.instanceId)
		if err != nil {
			return err
		}
		if vanished {
			return nil
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"PostPaid"}, timeout, 1*time.Second, func() (interface{}, string, error) {
			object, err := service.DescribeDisk(id)
			if err != nil {
				if errs.NotFoundError(err) {
					// An untyped nil result reports the disk as not found; see
					// the same idiom in the Available wait below.
					return nil, "", nil
				}
				return nil, "", errs.WrapError(err)
			}
			return object, fmt.Sprint(object["DiskChargeType"]), nil
		})
		if _, err := stateConf.WaitForState(); err != nil {
			// The disk can be released out of band between the conversion and
			// this wait; a confirmed absence ends the flow successfully.
			var notFound *retry.NotFoundError
			if errors.As(err, &notFound) {
				return nil
			}
			return errs.WrapErrorf(err, errs.IdMsg, id)
		}
	}

	if plan.detach {
		if err := detachDiskForDelete(id, timeout, client, service); err != nil {
			return err
		}
	}

	stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, timeout, 1*time.Second, func() (interface{}, string, error) {
		object, err := service.DescribeDisk(id)
		if err != nil {
			if errs.NotFoundError(err) {
				// Return an untyped nil result so the state machine reports the
				// disk as not found; a nil map stored in the interface would be
				// polled as an unknown state instead.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		return object, fmt.Sprint(object["Status"]), nil
	})
	if _, err := stateConf.WaitForState(); err != nil {
		// The disk can disappear while it is waited for, for example when it is
		// released together with its instance; an already absent disk is deleted.
		var notFound *retry.NotFoundError
		if errors.As(err, &notFound) {
			return nil
		}
		return errs.WrapErrorf(err, errs.IdMsg, id)
	}

	return releaseDisk(id, timeout, client)
}

// convertDiskToPostPaid requests the PrePaid to PostPaid conversion. It reports
// vanished=true only when ECS confirms that the requested disk no longer
// exists; errors that concern the attached instance or the region are returned
// so a destroy does not hide a broken dependency.
func convertDiskToPostPaid(id string, timeout time.Duration, client *tfclient.AliyunClient, instanceId string) (bool, error) {
	action := "ModifyDiskChargeType"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	request = make(map[string]interface{})
	request["DiskIds"] = convert.ConvertListToJsonString([]interface{}{id})
	request["RegionId"] = client.RegionId
	// Built once, so every retry of this request reuses the same token.
	request["ClientToken"] = helper.BuildClientToken(action)
	request["AutoPay"] = true
	request["InstanceId"] = instanceId
	request["DiskChargeType"] = "PostPaid"

	var err error
	var vanished bool
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(timeout, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidDiskIds.NotFound"}) {
				vanished = true
				return retry.NonRetryableError(err)
			}
			// OrderCreationFailed is documented as "try again later"; the other
			// codes are the documented internal, in-process-order and throttling
			// cases. Status codes such as IncorrectDiskStatus are terminal here.
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"InternalError", "LastOrderProcessing", "OrderCreationFailed", "Throttling"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if vanished {
			return true, nil
		}
		return false, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return false, nil
}

func resourceDiskDetachForDelete(d *schema.ResourceData, client *tfclient.AliyunClient, service *Service) error {
	return detachDiskForDelete(d.Id(), d.Timeout(schema.TimeoutDelete), client, service)
}

func detachDiskForDelete(id string, timeout time.Duration, client *tfclient.AliyunClient, service *Service) error {
	action := "DetachDisk"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})

	var err error
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(timeout, func() *retry.RetryError {
		object, describeErr := service.DescribeDisk(id)
		if describeErr != nil {
			if errs.NotFoundError(describeErr) {
				return nil
			}
			return retry.NonRetryableError(errs.WrapError(describeErr))
		}
		attachedInstanceId := ""
		if v, ok := object["InstanceId"]; ok && v != nil {
			attachedInstanceId = fmt.Sprint(v)
		}
		if attachedInstanceId == "" {
			// An earlier attempt may already have detached the disk, for example
			// when only the following wait failed.
			return nil
		}
		request = make(map[string]interface{})
		request["DiskId"] = id
		request["InstanceId"] = attachedInstanceId
		request["DeleteWithInstance"] = false
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, false)
		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"DependencyViolation", "DisksDetachingOnEcsExceeded", "IncorrectDiskStatus", "IncorrectInstanceStatus", "InvalidOperation.DiskDetachingFromThisEcs", "InternalError"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDisk.AlreadyDetached", "InvalidDiskId.NotFound", "InvalidInstanceId.NotFound"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func resourceDiskRelease(d *schema.ResourceData, client *tfclient.AliyunClient) error {
	return releaseDisk(d.Id(), d.Timeout(schema.TimeoutDelete), client)
}

func releaseDisk(id string, timeout time.Duration, client *tfclient.AliyunClient) error {
	action := "DeleteDisk"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	request = make(map[string]interface{})
	request["DiskId"] = id

	var err error
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(timeout, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

		if err != nil {
			if errs.IsExpectedErrors(err, []string{"IncorrectDiskStatus.Initializing", "DiskCreatingSnapshot"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDiskId.NotFound"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

func convertDiskPaymentTypeResponse(source interface{}) interface{} {
	switch source {
	case "PostPaid":
		return "PayAsYouGo"
	case "PrePaid":
		return "Subscription"
	}
	return source
}

func convertDiskPaymentTypeRequest(source interface{}) interface{} {
	switch source {
	case "PayAsYouGo":
		return "PostPaid"
	case "Subscription":
		return "PrePaid"
	}
	return source
}

// diskCategoryTransitionState maps one DescribeDisks response into the state of
// the combined Status/Category wait on the category-change path. The wait targets
// Status Available/In_use and only completes when Category already equals the
// requested value in the same response; "Modifying" and "CategoryConverting" keep
// polling, and any other status is returned as-is so the state machine fails fast
// instead of polling until the timeout.
func diskCategoryTransitionState(status, category, targetCategory string) string {
	switch {
	case status == "Modifying":
		return "Modifying"
	case status == "Available" || status == "In_use":
		if category == targetCategory {
			return status
		}
		return "CategoryConverting"
	default:
		return status
	}
}

// diskCategoryTransitionRefresh converts one DescribeDisk result into a refresh
// result for the combined Status/Category wait. A disk that DescribeDisk reports
// as NotFound must surface as a nil result: StateChangeConf only treats a nil
// result as "not found, keep polling", while a typed nil map boxed in interface{}
// is non-nil and its empty state would match neither Pending nor Target, failing
// the wait with an unexpected state.
func diskCategoryTransitionRefresh(objectRaw map[string]interface{}, err error, targetCategory string) (interface{}, string, error) {
	if err != nil {
		if errs.NotFoundError(err) {
			return nil, "", nil
		}
		return nil, "", errs.WrapError(err)
	}
	return objectRaw, diskCategoryTransitionState(fmt.Sprint(objectRaw["Status"]), fmt.Sprint(objectRaw["Category"]), targetCategory), nil
}

// diskPlacementRefresh waits for a ModifyDiskDeployment without a TaskId: it
// reports "done" only once DescribeDisks reports the requested placement (an
// explicit empty StorageClusterId for migrate-out). Temporary NotFound responses
// surface as an untyped nil so StateChangeConf keeps polling.
func diskPlacementRefresh(objectRaw map[string]interface{}, err error, targetCluster string) (interface{}, string, error) {
	if err != nil {
		if errs.NotFoundError(err) {
			return nil, "", nil
		}
		return nil, "", errs.WrapError(err)
	}
	actual := ""
	if v, ok := objectRaw["StorageClusterId"]; ok && v != nil {
		actual = fmt.Sprint(v)
	}
	if actual == targetCluster {
		return objectRaw, "done", nil
	}
	return objectRaw, fmt.Sprint(objectRaw["Status"]), nil
}
