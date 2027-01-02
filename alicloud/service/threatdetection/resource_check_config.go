package threatdetection

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudThreatDetectionCheckConfig() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceAliCloudThreatDetectionCheckConfigCreate,
		ReadContext:   resourceAliCloudThreatDetectionCheckConfigRead,
		UpdateContext: resourceAliCloudThreatDetectionCheckConfigUpdate,
		DeleteContext: resourceAliCloudThreatDetectionCheckConfigDelete,
		CustomizeDiff: threatDetectionCheckConfigCustomizeDiff,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Read:   schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"clear_selected_checks": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"configure": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"cycle_days": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeInt},
			},
			"enable_add_check": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"enable_auto_check": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"end_time": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"selected_checks": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"check_id": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"section_id": {
							Type:     schema.TypeInt,
							Optional: true,
						},
					},
				},
			},
			"start_time": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"system_config": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"vendors": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func threatDetectionCheckConfigCustomizeDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	if threatDetectionCheckConfigPlanExplicitEmptyList(d, "cycle_days") {
		old, _ := d.GetChange("cycle_days")
		if err := d.SetNew("cycle_days", old); err != nil {
			return err
		}
	}
	clearSelected, _ := d.Get("clear_selected_checks").(bool)
	if !clearSelected {
		return nil
	}
	if threatDetectionCheckConfigPlanBlockCount(d, "selected_checks") > 0 {
		return fmt.Errorf("clear_selected_checks cannot be combined with selected_checks: remove the selected_checks blocks to clear the selection")
	}
	if configure, _ := d.Get("configure").(string); configure == "all" {
		return fmt.Errorf("clear_selected_checks cannot be combined with configure = \"all\"")
	}
	if systemConfig, _ := d.Get("system_config").(bool); systemConfig {
		return fmt.Errorf("clear_selected_checks cannot be combined with system_config = true")
	}
	return nil
}

// threatDetectionCheckConfigPlanBlockCount counts the configured blocks of a
// nested block attribute. Terraform sends an empty list for zero blocks (not
// null), so only a non-zero length means the block was configured.
func threatDetectionCheckConfigPlanBlockCount(d *schema.ResourceDiff, name string) int {
	rawConfig := d.GetRawConfig()
	if !rawConfig.IsNull() && rawConfig.IsKnown() && rawConfig.Type().IsObjectType() && rawConfig.Type().HasAttribute(name) {
		value := rawConfig.GetAttr(name)
		if value.IsNull() || !value.IsKnown() {
			return 0
		}
		if value.Type().IsListType() || value.Type().IsSetType() || value.Type().IsTupleType() {
			return value.LengthInt()
		}
		return 0
	}
	// Legacy Diff callers do not populate RawConfig; fall back to the planned value.
	values, ok := d.Get(name).([]interface{})
	if !ok {
		return 0
	}
	return len(values)
}

func threatDetectionCheckConfigPlanExplicitEmptyList(d *schema.ResourceDiff, name string) bool {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute(name) {
		return false
	}
	value := rawConfig.GetAttr(name)
	if value.IsNull() || !value.IsKnown() {
		return false
	}
	if !value.Type().IsListType() && !value.Type().IsSetType() && !value.Type().IsTupleType() {
		return false
	}
	return value.LengthInt() == 0
}

func threatDetectionCheckConfigRawConfigList(rawConfig cty.Value, name string) (bool, int) {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute(name) {
		return false, 0
	}
	value := rawConfig.GetAttr(name)
	if value.IsNull() || !value.IsKnown() {
		return false, 0
	}
	if !value.Type().IsListType() && !value.Type().IsSetType() && !value.Type().IsTupleType() {
		return false, 0
	}
	return true, value.LengthInt()
}

func resourceAliCloudThreatDetectionCheckConfigCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*client.AliyunClient)
	opCtx, cancel := threatDetectionCheckConfigOperationContext(ctx, d.Timeout(schema.TimeoutCreate))
	defer cancel()

	// Resolve the singleton's identity before any remote write so a rejection
	// leaves the remote configuration untouched and the resource identifiable.
	accountId, err := client.AccountIdWithContext(opCtx)
	if err != nil {
		return diag.FromErr(errs.WrapError(err))
	}
	d.SetId(accountId)

	if err := threatDetectionCheckConfigApply(opCtx, d, client, true); err != nil {
		return diag.FromErr(err)
	}

	if err := threatDetectionCheckConfigRead(opCtx, d, client); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceAliCloudThreatDetectionCheckConfigUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*client.AliyunClient)
	opCtx, cancel := threatDetectionCheckConfigOperationContext(ctx, d.Timeout(schema.TimeoutUpdate))
	defer cancel()

	if err := threatDetectionCheckConfigApply(opCtx, d, client, false); err != nil {
		return diag.FromErr(err)
	}
	if err := threatDetectionCheckConfigRead(opCtx, d, client); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceAliCloudThreatDetectionCheckConfigRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*client.AliyunClient)
	opCtx, cancel := threatDetectionCheckConfigOperationContext(ctx, d.Timeout(schema.TimeoutRead))
	defer cancel()

	if err := threatDetectionCheckConfigRead(opCtx, d, client); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceAliCloudThreatDetectionCheckConfigDelete(_ context.Context, _ *schema.ResourceData, _ interface{}) diag.Diagnostics {
	log.Printf("[WARN] Cannot destroy resource AliCloud Resource Check Config. Terraform will remove this resource from the state file, however resources may remain.")
	return nil
}

func threatDetectionCheckConfigApply(ctx context.Context, d *schema.ResourceData, client *client.AliyunClient, isCreate bool) error {
	action := "ChangeCheckConfig"
	query := make(map[string]interface{})
	request := map[string]interface{}{"RegionId": client.RegionId}
	fallbackTimeout := d.Timeout(schema.TimeoutUpdate)
	if isCreate {
		fallbackTimeout = d.Timeout(schema.TimeoutCreate)
	}

	rawConfig := d.GetRawConfig()
	rawAvailable := !rawConfig.IsNull() && rawConfig.IsKnown() && rawConfig.Type().IsObjectType()
	fieldConfigured := func(name string) bool {
		if rawAvailable {
			if !rawConfig.Type().HasAttribute(name) {
				return false
			}
			value := rawConfig.GetAttr(name)
			return !value.IsNull() && value.IsKnown()
		}
		_, ok := d.GetOk(name)
		return ok
	}

	if fieldConfigured("cycle_days") {
		_, configuredLength := threatDetectionCheckConfigRawConfigList(rawConfig, "cycle_days")
		if !rawAvailable || configuredLength > 0 {
			cycleDays := convert.ConvertToInterfaceArray(d.Get("cycle_days"))
			if len(cycleDays) > 0 {
				request["CycleDays"] = cycleDays
			}
		}
	}
	if fieldConfigured("enable_auto_check") {
		request["EnableAutoCheck"] = d.Get("enable_auto_check")
	}
	systemConfigActive := fieldConfigured("system_config") && (isCreate || d.HasChange("system_config"))
	if systemConfigActive {
		request["SystemConfig"] = d.Get("system_config")
	}
	if fieldConfigured("enable_add_check") {
		request["EnableAddCheck"] = d.Get("enable_add_check")
	}
	if fieldConfigured("end_time") {
		request["EndTime"] = d.Get("end_time")
	}
	if fieldConfigured("start_time") {
		request["StartTime"] = d.Get("start_time")
	}
	if fieldConfigured("vendors") {
		vendors := convert.ConvertToInterfaceArray(d.Get("vendors"))
		if len(vendors) > 0 {
			request["Vendors"] = vendors
		}
	}
	configureActive := fieldConfigured("configure") && (isCreate || d.HasChange("configure"))
	if configureActive {
		request["Configure"] = d.Get("configure")
	}

	selectedPresent, selectedLength := threatDetectionCheckConfigRawConfigList(rawConfig, "selected_checks")
	selectedConfigured := selectedPresent && selectedLength > 0
	if !rawAvailable {
		_, selectedConfigured = d.GetOk("selected_checks")
	}
	clearSelected, _ := d.Get("clear_selected_checks").(bool)
	clearActive := fieldConfigured("clear_selected_checks") && clearSelected && (isCreate || d.HasChange("clear_selected_checks"))
	if clearActive {
		if selectedConfigured {
			return fmt.Errorf("clear_selected_checks cannot be combined with selected_checks: remove the selected_checks blocks to clear the selection")
		}
		if configure, _ := d.Get("configure").(string); configure == "all" {
			return fmt.Errorf("clear_selected_checks cannot be combined with configure = \"all\"")
		}
		if systemConfig, _ := d.Get("system_config").(bool); systemConfig {
			return fmt.Errorf("clear_selected_checks cannot be combined with system_config = true")
		}
	}

	configure, _ := d.Get("configure").(string)
	systemConfig, _ := d.Get("system_config").(bool)
	commandSelectionReset := selectedConfigured && (configureActive && configure == "all" || systemConfigActive && systemConfig)
	selectionActive := clearActive || commandSelectionReset || selectedConfigured && (isCreate || d.HasChange("selected_checks"))

	desired := convert.ConvertToInterfaceArray(d.Get("selected_checks"))
	if clearActive {
		desired = []interface{}{}
	} else if selectionActive {
		if err := threatDetectionCheckConfigValidateSelection(desired); err != nil {
			return err
		}
	}

	if !isCreate && len(request) == 1 && !selectionActive {
		return nil
	}

	service := ServiceV2{client}
	read := func() (map[string]interface{}, error) {
		objectRaw, err := service.DescribeThreatDetectionCheckConfigWithContext(ctx, d.Id(), client.GetRetryTimeout(threatDetectionCheckConfigRemaining(ctx, fallbackTimeout)))
		if err != nil {
			return nil, errs.WrapError(err)
		}
		return objectRaw, nil
	}
	write := func(payload map[string]interface{}) error {
		response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(threatDetectionCheckConfigRemaining(ctx, fallbackTimeout)), threatDetectionCheckConfigWritePolicy(), func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(ctx, "Sas", "2018-12-03", action, query, payload)
		})
		logs.AddDebug(action, response, payload)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_threat_detection_check_config", action, errs.AlibabaCloudSdkGoERROR)
		}
		return nil
	}

	remoteRaw, err := read()
	if err != nil {
		return err
	}
	threatDetectionCheckConfigPreserveSchedule(request, remoteRaw)

	if commandSelectionReset {
		commandLabel := threatDetectionCheckConfigCommandLabel(request)
		if err := write(request); err != nil {
			return threatDetectionCheckConfigStagedWriteError(ctx, d, client, fmt.Sprintf("ChangeCheckConfig for the one-shot command %s failed (the command may have taken effect on the remote policy)", commandLabel), err)
		}
		delete(request, "Configure")
		delete(request, "SystemConfig")

		remoteRaw, err = read()
		if err != nil {
			return threatDetectionCheckConfigStagedWriteError(ctx, d, client, fmt.Sprintf("ChangeCheckConfig applied %s, but converging selected_checks to the declared selection failed", commandLabel), err)
		}
		removedChecks, addedChecks := threatDetectionCheckConfigSelectionDelta(threatDetectionCheckConfigRemoteSelection(remoteRaw), desired)
		if len(removedChecks) == 0 && len(addedChecks) == 0 {
			return nil
		}
		if len(removedChecks) > 0 {
			request["RemovedCheck"] = removedChecks
		}
		if len(addedChecks) > 0 {
			request["AddedCheck"] = addedChecks
		}
		if err := write(request); err != nil {
			return threatDetectionCheckConfigStagedWriteError(ctx, d, client, fmt.Sprintf("ChangeCheckConfig applied %s, but converging selected_checks to the declared selection failed", commandLabel), err)
		}
		return nil
	}

	if selectionActive {
		removedChecks, addedChecks := threatDetectionCheckConfigSelectionDelta(threatDetectionCheckConfigRemoteSelection(remoteRaw), desired)
		if len(removedChecks) > 0 {
			request["RemovedCheck"] = removedChecks
		}
		if len(addedChecks) > 0 {
			request["AddedCheck"] = addedChecks
		}
	}

	if !isCreate && len(request) == 1 {
		return nil
	}
	return write(request)
}

// threatDetectionCheckConfigCommandLabel names the one-shot selection command a
// request carries so a partial two-phase failure can report what was applied.
func threatDetectionCheckConfigCommandLabel(request map[string]interface{}) string {
	labels := make([]string, 0, 2)
	if value, ok := request["Configure"]; ok {
		labels = append(labels, fmt.Sprintf("configure = %q", value))
	}
	if value, ok := request["SystemConfig"]; ok {
		if flag, _ := value.(bool); flag {
			labels = append(labels, "system_config = true")
		}
	}
	if len(labels) == 0 {
		return `configure = "all" or system_config = true`
	}
	return strings.Join(labels, " and ")
}

func threatDetectionCheckConfigStagedWriteError(ctx context.Context, d *schema.ResourceData, c *client.AliyunClient, summary string, cause error) error {
	if syncErr := threatDetectionCheckConfigRead(ctx, d, c); syncErr != nil {
		return fmt.Errorf("%s: %w. The remote selection may remain in the command-generated state instead of the declared selected_checks, and reading the live policy back into state also failed: %v. Run terraform apply again to converge the declared selected_checks", summary, cause, syncErr)
	}
	return fmt.Errorf("%s: %w. The remote selection may remain in the command-generated state instead of the declared selected_checks and has been read back into the state. Run terraform apply again to converge the declared selected_checks", summary, cause)
}

func threatDetectionCheckConfigRead(ctx context.Context, d *schema.ResourceData, client *client.AliyunClient) error {
	service := ServiceV2{client}

	objectRaw, err := service.DescribeThreatDetectionCheckConfigWithContext(ctx, d.Id(), client.GetRetryTimeout(threatDetectionCheckConfigRemaining(ctx, d.Timeout(schema.TimeoutRead))))
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_threat_detection_check_config DescribeThreatDetectionCheckConfig Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if err := d.Set("enable_add_check", objectRaw["EnableAddCheck"]); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("enable_auto_check", objectRaw["EnableAutoCheck"]); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("end_time", objectRaw["EndTime"]); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("start_time", objectRaw["StartTime"]); err != nil {
		return errs.WrapError(err)
	}

	selectedChecksListRaw := objectRaw["SelectedChecks"]
	selectedChecksListMaps := make([]map[string]interface{}, 0)
	if selectedChecksListRaw != nil {
		for _, selectedChecksChildRaw := range selectedChecksListRaw.([]interface{}) {
			selectedChecksListMap := make(map[string]interface{})
			attackPathAssetListChildRaw := selectedChecksChildRaw.(map[string]interface{})
			selectedChecksListMap["check_id"] = attackPathAssetListChildRaw["CheckId"]
			selectedChecksListMap["section_id"] = attackPathAssetListChildRaw["SectionId"]

			selectedChecksListMaps = append(selectedChecksListMaps, selectedChecksListMap)
		}
	}
	if err := d.Set("selected_checks", threatDetectionCheckConfigOrder(selectedChecksListMaps, convert.ConvertToInterfaceArray(d.Get("selected_checks")))); err != nil {
		return errs.WrapError(err)
	}

	cycleDaysRaw := make([]interface{}, 0)
	if objectRaw["CycleDays"] != nil {
		cycleDaysRaw = convert.ConvertToInterfaceArray(objectRaw["CycleDays"])
	}

	cycleDaysConfigured, cycleDaysLength := threatDetectionCheckConfigRawConfigList(d.GetRawConfig(), "cycle_days")
	if !cycleDaysConfigured || cycleDaysLength > 0 {
		if err := d.Set("cycle_days", cycleDaysRaw); err != nil {
			return errs.WrapError(err)
		}
	}

	return nil
}

func threatDetectionCheckConfigOperationContext(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if _, ok := ctx.Deadline(); ok {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, timeout)
}

func threatDetectionCheckConfigRemaining(ctx context.Context, fallback time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		return time.Until(deadline)
	}
	return fallback
}

func threatDetectionCheckConfigWritePolicy() helper.RetryPolicy {
	return helper.DefaultWritePolicy()
}

func threatDetectionCheckConfigRemoteSelection(objectRaw map[string]interface{}) []interface{} {
	if objectRaw == nil {
		return nil
	}
	raw := objectRaw["SelectedChecks"]
	if raw == nil {
		return nil
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil
	}
	return list
}

// threatDetectionCheckConfigSelectionDelta compares the remote selection with the
// desired selection by (CheckId, SectionId) so unchanged items are never resent.
func threatDetectionCheckConfigSelectionDelta(remote, desired []interface{}) (removed, added []interface{}) {
	desiredCounts := make(map[string]int, len(desired))
	for _, raw := range desired {
		item, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		desiredCounts[threatDetectionCheckConfigSelectionKey(item["check_id"], item["section_id"])]++
	}
	removed = make([]interface{}, 0)
	matchedRemote := make(map[string]int, len(remote))
	for _, raw := range remote {
		item, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		key := threatDetectionCheckConfigSelectionKey(item["CheckId"], item["SectionId"])
		if desiredCounts[key] > 0 {
			desiredCounts[key]--
			matchedRemote[key]++
			continue
		}
		removed = append(removed, map[string]interface{}{
			"CheckId":   item["CheckId"],
			"SectionId": item["SectionId"],
		})
	}
	added = make([]interface{}, 0)
	for _, raw := range desired {
		item, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		key := threatDetectionCheckConfigSelectionKey(item["check_id"], item["section_id"])
		if matchedRemote[key] > 0 {
			matchedRemote[key]--
			continue
		}
		added = append(added, map[string]interface{}{
			"CheckId":   item["check_id"],
			"SectionId": item["section_id"],
		})
	}
	return removed, added
}

func threatDetectionCheckConfigValidateSelection(selection []interface{}) error {
	for _, raw := range selection {
		item, ok := raw.(map[string]interface{})
		if !ok || item == nil {
			return fmt.Errorf("selected_checks blocks must set positive check_id and section_id values")
		}
		if !threatDetectionCheckConfigPositiveID(item["check_id"]) || !threatDetectionCheckConfigPositiveID(item["section_id"]) {
			return fmt.Errorf("selected_checks blocks must set positive check_id and section_id values")
		}
	}
	return nil
}

func threatDetectionCheckConfigPositiveID(value interface{}) bool {
	switch v := value.(type) {
	case float64:
		return v > 0 && v == float64(int64(v))
	case float32:
		return v > 0 && v == float32(int64(v))
	case int:
		return v > 0
	case int32:
		return v > 0
	case int64:
		return v > 0
	default:
		return false
	}
}

func threatDetectionCheckConfigSelectionKey(checkId, sectionId interface{}) string {
	return threatDetectionCheckConfigNumericKey(checkId) + ":" + threatDetectionCheckConfigNumericKey(sectionId)
}

func threatDetectionCheckConfigNumericKey(value interface{}) string {
	switch v := value.(type) {
	case float64:
		return strconv.FormatInt(int64(v), 10)
	case float32:
		return strconv.FormatInt(int64(v), 10)
	case int:
		return strconv.Itoa(v)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	default:
		return fmt.Sprintf("%v", value)
	}
}

func threatDetectionCheckConfigIntValue(value interface{}) interface{} {
	switch v := value.(type) {
	case float64:
		return int64(v)
	case float32:
		return int64(v)
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	default:
		return value
	}
}

// threatDetectionCheckConfigPreserveSchedule carries the policy's current effective
// cycle, time window and switches into ChangeCheckConfig so a selection write
// that omits them keeps the remote schedule unchanged.
func threatDetectionCheckConfigPreserveSchedule(request, objectRaw map[string]interface{}) {
	if objectRaw == nil {
		return
	}
	if _, ok := request["CycleDays"]; !ok {
		if raw := objectRaw["CycleDays"]; raw != nil {
			days := convert.ConvertToInterfaceArray(raw)
			normalized := make([]interface{}, 0, len(days))
			for _, day := range days {
				normalized = append(normalized, threatDetectionCheckConfigIntValue(day))
			}
			if len(normalized) > 0 {
				request["CycleDays"] = normalized
			}
		}
	}
	for _, field := range []string{"StartTime", "EndTime"} {
		if _, ok := request[field]; ok {
			continue
		}
		if raw := objectRaw[field]; raw != nil {
			request[field] = threatDetectionCheckConfigIntValue(raw)
		}
	}
	for _, field := range []string{"EnableAutoCheck", "EnableAddCheck"} {
		if _, ok := request[field]; ok {
			continue
		}
		if raw := objectRaw[field]; raw != nil {
			request[field] = raw
		}
	}
}

// Preserve known members in their existing order and append new API members.
// Consuming each match once preserves duplicate counts and remote removals.
func threatDetectionCheckConfigOrder(remote []map[string]interface{}, previous []interface{}) []map[string]interface{} {
	ordered := make([]map[string]interface{}, 0, len(remote))
	used := make([]bool, len(remote))
	key := func(item map[string]interface{}) string {
		return threatDetectionCheckConfigSelectionKey(item["check_id"], item["section_id"])
	}
	for _, raw := range previous {
		item, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		for i, candidate := range remote {
			if !used[i] && key(item) == key(candidate) {
				ordered = append(ordered, candidate)
				used[i] = true
				break
			}
		}
	}
	for i, item := range remote {
		if !used[i] {
			ordered = append(ordered, item)
		}
	}
	return ordered
}
