// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package ecs

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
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

func resourceAliCloudEcsElasticityAssurance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudEcsElasticityAssuranceCreate,
		Read:   resourceAliCloudEcsElasticityAssuranceRead,
		Update: resourceAliCloudEcsElasticityAssuranceUpdate,
		Delete: resourceAliCloudEcsElasticityAssuranceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, v interface{}) error {
			periodUnitKnown := d.NewValueKnown("period_unit")
			periodKnown := d.NewValueKnown("period")
			if d.Id() != "" {
				oldPeriodUnit, newPeriodUnit := d.GetChange("period_unit")
				oldPeriod, _ := d.GetChange("period")
				periodDerived, _ := d.Get("period_derived").(bool)
				// Explicit configuration adopts a derived period even while its value is unknown.
				if periodDerived && elasticityAssurancePeriodConfigured(d.GetRawConfig()) {
					if err := d.SetNew("period_derived", false); err != nil {
						return err
					}
				}
				// Replacement requires known values; Update still rejects a resolved in-place change.
				if periodKnown && periodUnitKnown {
					periodChanged := d.HasChange("period") && !elasticityAssurancePeriodReplaceable(oldPeriod, periodDerived)
					if err := elasticityAssuranceForcePeriodReplacement(d, oldPeriodUnit, newPeriodUnit, periodChanged, d.HasChange("period_unit")); err != nil {
						return err
					}
				}
			}
			if !periodUnitKnown || !periodKnown {
				return nil
			}
			periodUnit, _ := d.Get("period_unit").(string)
			if periodUnit == "Day" {
				period, _ := d.Get("period").(int)
				// An imported time-division assurance whose remote interval cannot be represented as
				// a valid purchase period keeps period unset; omitting period must stay plannable.
				if period != 0 || d.Id() == "" {
					if err := validateElasticityAssurancePeriod(periodUnit, period); err != nil {
						return err
					}
				}
			} else if period, ok := d.GetOk("period"); ok {
				if err := validateElasticityAssurancePeriod(periodUnit, period.(int)); err != nil {
					return err
				}
			}

			if !elasticityAssuranceRecurrenceRulesWhollyKnown(d) {
				return nil
			}
			if err := validateElasticityAssuranceRecurrenceRuleAttributes(d.GetRawConfig()); err != nil {
				return err
			}
			return validateElasticityAssuranceRecurrenceRules(periodUnit, elasticityAssuranceRecurrenceRules(d.Get("recurrence_rules")))
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"assurance_times": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"auto_renew": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"auto_renew_period": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"auto_renew_period_unit": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"elasticity_assurance_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"end_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"instance_amount": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"instance_charge_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"instance_type": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"period": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntBetween(1, 365),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return old != "" && old != "0" && new == "0" &&
						fmt.Sprint(d.Get("period_unit")) == "Day" && elasticityAssurancePeriodOmitted(d.GetRawConfig())
				},
			},
			"period_derived": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"period_unit": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Month", "Year", "Day"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return old == "Day" && new == "" && elasticityAssurancePeriodUnitOmitted(d.GetRawConfig())
				},
			},
			"private_pool_options_match_criteria": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"private_pool_options_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"recurrence_rules": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 20,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"start_hour": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validators.IntBetween(0, 24),
						},
						"recurrence_type": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"Daily", "Weekly", "Monthly"}, false),
						},
						"end_hour": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validators.IntBetween(0, 24),
						},
						"recurrence_value": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"start_time": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return old != "" && new != "" && strings.HasPrefix(new, strings.Trim(old, "00Z"))
				},
			},
			"start_time_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"used_assurance_times": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"zone_ids": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func resourceAliCloudEcsElasticityAssuranceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateElasticityAssurance"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOk("instance_type"); ok {
		instanceTypeMapsArray := v.([]interface{})
		request["InstanceType"] = instanceTypeMapsArray
	}

	if v, ok := d.GetOkExists("auto_renew"); ok {
		request["AutoRenew"] = v
	}
	if v, ok := d.GetOk("period_unit"); ok {
		request["PeriodUnit"] = v
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	if v, ok := d.GetOk("private_pool_options_name"); ok {
		request["PrivatePoolOptions.Name"] = v
	}
	if v, ok := d.GetOk("assurance_times"); ok {
		request["AssuranceTimes"] = v
	}
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if v, ok := d.GetOk("start_time"); ok {
		request["StartTime"] = v
	}
	if v, ok := d.GetOk("private_pool_options_match_criteria"); ok {
		request["PrivatePoolOptions.MatchCriteria"] = v
	}
	if v, ok := d.GetOkExists("auto_renew_period"); ok {
		request["AutoRenewPeriod"] = v
	}
	if v, ok := d.GetOkExists("instance_amount"); ok {
		request["InstanceAmount"] = v
	}
	if v, ok := d.GetOkExists("period"); ok {
		request["Period"] = v
	}
	periodUnit := fmt.Sprint(d.Get("period_unit"))
	if periodUnit == "Day" {
		period, _ := d.Get("period").(int)
		if err := validateElasticityAssurancePeriod(periodUnit, period); err != nil {
			return errs.WrapError(err)
		}
	} else if period, ok := d.GetOk("period"); ok {
		if err := validateElasticityAssurancePeriod(periodUnit, period.(int)); err != nil {
			return errs.WrapError(err)
		}
	}
	recurrenceRules := elasticityAssuranceRecurrenceRules(d.Get("recurrence_rules"))
	if err := validateElasticityAssuranceRecurrenceRuleAttributes(d.GetRawConfig()); err != nil {
		return errs.WrapError(err)
	}
	if err := validateElasticityAssuranceRecurrenceRules(periodUnit, recurrenceRules); err != nil {
		return errs.WrapError(err)
	}
	if v, ok := d.GetOk("recurrence_rules"); ok {
		recurrenceRulesMapsArray, expandErr := expandElasticityAssuranceRecurrenceRules(elasticityAssuranceRecurrenceRules(v))
		if expandErr != nil {
			return errs.WrapError(expandErr)
		}
		request["RecurrenceRules"] = recurrenceRulesMapsArray
	}
	if v, ok := d.GetOk("zone_ids"); ok {
		zoneIdMapsArray := v.([]interface{})
		request["ZoneId"] = zoneIdMapsArray
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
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
		if isElasticityAssurancePeriodTooShortError(err) {
			return errs.WrapError(fmt.Errorf("cannot create alicloud_ecs_elasticity_assurance: the service rejects the time-division schedule because its total active time is too short (InvalidOperation.ElasticityAssuranceActiveTimeTooShort); period must be 1 to 365 days and the cumulative assured time must be at least 10%% of the total period; check both the purchase duration and recurrence schedule: %w", err))
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_elasticity_assurance", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["PrivatePoolOptionsId"]))

	ecsServiceV2 := ServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Active", "Prepared"}, d.Timeout(schema.TimeoutCreate), 20*time.Second, ecsServiceV2.EcsElasticityAssuranceStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudEcsElasticityAssuranceUpdate(d, meta)
}

func expandElasticityAssuranceRecurrenceRules(recurrenceRules []interface{}) ([]interface{}, error) {
	recurrenceRulesMapsArray := make([]interface{}, 0, len(recurrenceRules))
	for i, recurrenceRuleRaw := range recurrenceRules {
		recurrenceRule, ok := recurrenceRuleRaw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid recurrence_rules.%d: expected an object, got %T", i, recurrenceRuleRaw)
		}
		recurrenceRulesMapsArray = append(recurrenceRulesMapsArray, map[string]interface{}{
			"StartHour":       recurrenceRule["start_hour"],
			"EndHour":         recurrenceRule["end_hour"],
			"RecurrenceType":  recurrenceRule["recurrence_type"],
			"RecurrenceValue": recurrenceRule["recurrence_value"],
		})
	}
	return recurrenceRulesMapsArray, nil
}

func elasticityAssuranceRecurrenceRules(v interface{}) []interface{} {
	switch rules := v.(type) {
	case *schema.Set:
		return rules.List()
	case []interface{}:
		return rules
	}
	return nil
}

// elasticityAssuranceRecurrenceRulesWhollyKnown reports whether every recurrence rule attribute
// already has its final value. The block is a set, so a single unknown attribute makes the whole set
// unknown at plan time; validation is then deferred to Create, which re-runs the same checks.
func elasticityAssuranceRecurrenceRulesWhollyKnown(d *schema.ResourceDiff) bool {
	if !d.NewValueKnown("recurrence_rules") {
		return false
	}
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("recurrence_rules") {
		return false
	}
	return rawConfig.GetAttr("recurrence_rules").IsWhollyKnown()
}

// The attributes of a recurrence rule are declared Optional so that adding the block is not treated as a
// breaking change by scripts/compatibility (new required attributes are rejected). They remain mandatory for
// every rule, which is checked against the raw config because a missing attribute is null there, while the
// zero value of the decoded rule is indistinguishable from an omitted one.
func validateElasticityAssuranceRecurrenceRuleAttributes(rawConfig cty.Value) error {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("recurrence_rules") {
		return nil
	}
	recurrenceRules := rawConfig.GetAttr("recurrence_rules")
	if recurrenceRules.IsNull() || !recurrenceRules.IsKnown() || !recurrenceRules.CanIterateElements() {
		return nil
	}
	index := 0
	for iterator := recurrenceRules.ElementIterator(); iterator.Next(); {
		_, recurrenceRule := iterator.Element()
		if recurrenceRule.IsKnown() && !recurrenceRule.IsNull() && recurrenceRule.Type().IsObjectType() {
			for _, attribute := range []string{"start_hour", "end_hour", "recurrence_type", "recurrence_value"} {
				if recurrenceRule.GetAttr(attribute).IsNull() {
					return fmt.Errorf("invalid recurrence_rules.%d: %s must be specified", index, attribute)
				}
			}
		}
		index++
	}
	return nil
}

// A day-based period below the time-division minimum is refused by the service; the documented
// refusal is 400 InvalidOperation.ElasticityAssuranceActiveTimeTooShort. That error is already
// non-retryable and is mapped to an explicit message after the retry loop.
func isElasticityAssurancePeriodTooShortError(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	return strings.Contains(message, "InvalidOperation.ElasticityAssuranceActiveTimeTooShort") ||
		strings.Contains(message, "less than the minimum requirement for TimeDivision")
}

// The service refuses in-place schedule changes that alter the total assured duration of a
// prepaid time-division assurance. Surface that documented refusal as a distinct, actionable
// error instead of a generic request failure.
func isElasticityAssuranceTotalActiveTimeUnsupportedError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "InvalidOperation.ModifyTotalActiveTimeUnsupported")
}

func validateElasticityAssurancePeriodImmutable(oldPeriodUnit, newPeriodUnit interface{}, periodChanged, periodUnitChanged bool) error {
	if fmt.Sprint(oldPeriodUnit) != "Day" && fmt.Sprint(newPeriodUnit) != "Day" {
		return nil
	}
	if periodChanged {
		return fmt.Errorf("period cannot be changed in place; recreate the elasticity assurance to purchase a different period")
	}
	if periodUnitChanged {
		return fmt.Errorf("period_unit cannot be changed in place; recreate the elasticity assurance to use a different duration unit")
	}
	return nil
}

// A period derived from the remote start and end interval (for example after a renewal) is only a
// best-effort reconstruction, and an unset period means the state carries none, so the first
// configured period may replace it once without being treated as an in-place change.
func elasticityAssurancePeriodReplaceable(oldPeriod interface{}, periodDerived bool) bool {
	if periodDerived {
		return true
	}
	oldValue, _ := oldPeriod.(int)
	return oldValue <= 0
}

// The purchase period and unit of an existing time-division assurance cannot change in place.
// Express the change as a replacement so a single plan/apply recreates the assurance with the
// requested purchase duration instead of rejecting the plan whenever another replacement is
// already in progress (or the user runs terraform plan -replace).
func elasticityAssuranceForcePeriodReplacement(d *schema.ResourceDiff, oldPeriodUnit, newPeriodUnit interface{}, periodChanged, periodUnitChanged bool) error {
	if fmt.Sprint(oldPeriodUnit) != "Day" && fmt.Sprint(newPeriodUnit) != "Day" {
		return nil
	}
	if periodChanged {
		if err := d.ForceNew("period"); err != nil {
			return err
		}
	}
	if periodUnitChanged {
		if err := d.ForceNew("period_unit"); err != nil {
			return err
		}
	}
	return nil
}

// A non-null numeric period is explicitly configured even while its value is unknown.
func elasticityAssurancePeriodConfigured(rawConfig cty.Value) bool {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("period") {
		return false
	}
	period := rawConfig.GetAttr("period")
	return !period.IsNull() && period.Type().Equals(cty.Number)
}

func validateElasticityAssurancePeriod(periodUnit string, period int) error {
	switch strings.ToUpper(periodUnit) {
	case "DAY":
		if period < 1 || period > 365 {
			return fmt.Errorf("invalid period %d: when period_unit is Day, the value must be between 1 and 365", period)
		}
	case "MONTH":
		if period < 1 || period > 9 {
			return fmt.Errorf("invalid period %d: when period_unit is Month, the value must be between 1 and 9", period)
		}
	default:
		// Keep the base plan-time acceptance domain for Year (1..9) so existing configurations
		// are not rejected earlier than before; the service still enforces its 1..5 contract.
		if period < 1 || period > 9 {
			return fmt.Errorf("invalid period %d: when period_unit is Year, the value must be between 1 and 9", period)
		}
	}
	return nil
}

func validateElasticityAssuranceRecurrenceValue(recurrenceType, recurrenceValue string) error {
	switch recurrenceType {
	case "Daily":
		value, err := strconv.Atoi(recurrenceValue)
		if err != nil || value < 1 || value > 31 {
			return fmt.Errorf("recurrence_value %q must be a single integer between 1 and 31 when recurrence_type is Daily", recurrenceValue)
		}
	case "Weekly":
		for _, part := range strings.Split(recurrenceValue, ",") {
			value, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil || value < 0 || value > 6 {
				return fmt.Errorf("recurrence_value %q must be comma-separated integers between 0 and 6 when recurrence_type is Weekly", recurrenceValue)
			}
		}
	case "Monthly":
		parts := strings.Split(recurrenceValue, "-")
		if len(parts) != 2 {
			return fmt.Errorf("recurrence_value %q must be in the form A-B when recurrence_type is Monthly", recurrenceValue)
		}
		start, startErr := strconv.Atoi(strings.TrimSpace(parts[0]))
		end, endErr := strconv.Atoi(strings.TrimSpace(parts[1]))
		if startErr != nil || endErr != nil || start < 1 || end > 31 || start > end {
			return fmt.Errorf("recurrence_value %q must be in the form A-B with 1 <= A <= B <= 31 when recurrence_type is Monthly", recurrenceValue)
		}
	default:
		return fmt.Errorf("recurrence_type must be one of Daily, Weekly and Monthly")
	}
	return nil
}

func validateElasticityAssuranceRecurrenceRules(periodUnit string, recurrenceRules []interface{}) error {
	if len(recurrenceRules) == 0 {
		if periodUnit == "Day" {
			return fmt.Errorf("recurrence_rules must be specified when period_unit is Day")
		}
		return nil
	}
	if periodUnit != "Day" {
		return fmt.Errorf("recurrence_rules can only be specified when period_unit is Day")
	}
	for i, recurrenceRuleRaw := range recurrenceRules {
		recurrenceRule, ok := recurrenceRuleRaw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("invalid recurrence_rules.%d: expected an object, got %T", i, recurrenceRuleRaw)
		}
		startHour, startHourOk := recurrenceRule["start_hour"].(int)
		endHour, endHourOk := recurrenceRule["end_hour"].(int)
		if !startHourOk || !endHourOk {
			return fmt.Errorf("invalid recurrence_rules.%d: start_hour and end_hour must be specified", i)
		}
		if endHour-startHour < 4 {
			return fmt.Errorf("invalid recurrence_rules.%d: the difference between end_hour and start_hour must be at least 4 hours", i)
		}
		recurrenceType, _ := recurrenceRule["recurrence_type"].(string)
		recurrenceValue, _ := recurrenceRule["recurrence_value"].(string)
		if err := validateElasticityAssuranceRecurrenceValue(recurrenceType, recurrenceValue); err != nil {
			return fmt.Errorf("invalid recurrence_rules.%d: %s", i, err)
		}
	}
	return nil
}

func elasticityAssurancePeriodOmitted(rawConfig cty.Value) bool {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("period") {
		return false
	}
	period := rawConfig.GetAttr("period")
	return period.IsKnown() && period.IsNull()
}

func elasticityAssurancePeriodUnitOmitted(rawConfig cty.Value) bool {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("period_unit") {
		return false
	}
	periodUnit := rawConfig.GetAttr("period_unit")
	return periodUnit.IsKnown() && periodUnit.IsNull()
}

func elasticityAssuranceRemainingTimeout(ctx context.Context, fallback time.Duration) time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return fallback
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return 0
	}
	return remaining
}

func parseElasticityAssuranceTime(value interface{}, field string) (time.Time, error) {
	text := fmt.Sprint(value)
	var parseErr error
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04Z07:00"} {
		parsed, err := time.Parse(layout, text)
		if err == nil {
			return parsed, nil
		}
		parseErr = err
	}
	return time.Time{}, fmt.Errorf("cannot derive period for time-division elasticity assurance: invalid %s %q: %w", field, text, parseErr)
}

func elasticityAssuranceTimeDivisionPeriod(object map[string]interface{}) (int, error) {
	startValue, startOK := object["StartTime"]
	endValue, endOK := object["EndTime"]
	if !startOK || startValue == nil || fmt.Sprint(startValue) == "" || !endOK || endValue == nil || fmt.Sprint(endValue) == "" {
		return 0, fmt.Errorf("cannot derive period for time-division elasticity assurance: StartTime and EndTime must be present")
	}
	startTime, err := parseElasticityAssuranceTime(startValue, "StartTime")
	if err != nil {
		return 0, err
	}
	endTime, err := parseElasticityAssuranceTime(endValue, "EndTime")
	if err != nil {
		return 0, err
	}
	duration := endTime.Sub(startTime)
	if duration <= 0 {
		return 0, fmt.Errorf("cannot derive period for time-division elasticity assurance: EndTime must be after StartTime")
	}
	period := int(duration / (24 * time.Hour))
	if err := validateElasticityAssurancePeriod("Day", period); err != nil {
		return 0, fmt.Errorf("cannot derive period for time-division elasticity assurance: %w", err)
	}
	return period, nil
}

func resourceAliCloudEcsElasticityAssuranceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	return resourceAliCloudEcsElasticityAssuranceReadWithContext(context.Background(), d, meta, client.GetRetryTimeout(1*time.Minute))
}

func resourceAliCloudEcsElasticityAssuranceReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}, timeout time.Duration) error {
	client := meta.(*client.AliyunClient)
	ecsServiceV2 := ServiceV2{client}
	readCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	objectRaw, err := ecsServiceV2.DescribeEcsElasticityAssuranceWithContext(readCtx, d.Id(), elasticityAssuranceRemainingTimeout(readCtx, 0))
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_elasticity_assurance DescribeEcsElasticityAssurance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("assurance_times", objectRaw["TotalAssuranceTimes"])
	d.Set("description", objectRaw["Description"])
	d.Set("end_time", objectRaw["EndTime"])
	d.Set("instance_charge_type", objectRaw["InstanceChargeType"])
	d.Set("private_pool_options_match_criteria", objectRaw["PrivatePoolOptionsMatchCriteria"])
	d.Set("private_pool_options_name", objectRaw["PrivatePoolOptionsName"])
	d.Set("region_id", objectRaw["RegionId"])
	d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	d.Set("start_time_type", objectRaw["StartTimeType"])
	d.Set("status", objectRaw["Status"])
	d.Set("used_assurance_times", objectRaw["UsedAssuranceTimes"])
	d.Set("elasticity_assurance_id", objectRaw["PrivatePoolOptionsId"])
	d.Set("start_time", objectRaw["StartTime"])

	if fmt.Sprint(objectRaw["PackageType"]) == "TimeDivisionElasticityAssurance" {
		if err := d.Set("period_unit", "Day"); err != nil {
			return errs.WrapError(err)
		}
		// The remote EndTime can extend beyond the purchased duration (for example after a
		// renewal), so the derived interval is only authoritative when the state has no period yet
		// (import or omitted configuration). Keeping an already known period avoids treating a
		// remote extension as an in-place period change on the next plan.
		if currentPeriod, ok := d.GetOk("period"); !ok || currentPeriod.(int) <= 0 {
			// Deriving the period is best effort: a renewed assurance can span more than the
			// 365-day purchase limit (or report an unparseable interval), and import or refresh
			// must still succeed and keep the object in state instead of failing.
			if period, err := elasticityAssuranceTimeDivisionPeriod(objectRaw); err != nil {
				log.Printf("[WARN] alicloud_ecs_elasticity_assurance %s: keeping period unset: %s", d.Id(), err)
			} else {
				if err := d.Set("period", period); err != nil {
					return errs.WrapError(err)
				}
				// Mark the value as derived so a configured purchase period can replace it once
				// instead of being rejected as an in-place change to an immutable period.
				if err := d.Set("period_derived", true); err != nil {
					return errs.WrapError(err)
				}
			}
		}
	}

	if v, ok := objectRaw["Tags"].(map[string]interface{}); ok {
		d.Set("tags", tags.TagsToMap(v["Tag"]))
	}

	if v, ok := objectRaw["AllocatedResources"]; ok {
		allocatedResources := v.(map[string]interface{})
		if v, ok := allocatedResources["AllocatedResource"]; ok && len(v.([]interface{})) > 0 {
			allocatedResourceMap := v.([]interface{})[0].(map[string]interface{})
			d.Set("instance_type", []string{fmt.Sprint(allocatedResourceMap["InstanceType"])})
			d.Set("instance_amount", allocatedResourceMap["TotalAmount"])
			d.Set("zone_ids", []string{fmt.Sprint(allocatedResourceMap["zoneId"])})
		}
	}

	recurrenceRulesMaps := make([]map[string]interface{}, 0)
	if v, ok := objectRaw["RecurrenceRules"].(map[string]interface{}); ok {
		for _, recurrenceRuleChildRaw := range convert.ConvertToInterfaceArray(v["RecurrenceRule"]) {
			recurrenceRule, ok := recurrenceRuleChildRaw.(map[string]interface{})
			if !ok {
				continue
			}
			recurrenceRulesMap := make(map[string]interface{})
			recurrenceRulesMap["start_hour"] = recurrenceRule["StartHour"]
			recurrenceRulesMap["end_hour"] = recurrenceRule["EndHour"]
			recurrenceRulesMap["recurrence_type"] = convertElasticityAssuranceRecurrenceTypeResponse(recurrenceRule["RecurrenceType"])
			recurrenceRulesMap["recurrence_value"] = recurrenceRule["RecurrenceValue"]
			recurrenceRulesMaps = append(recurrenceRulesMaps, recurrenceRulesMap)
		}
	}
	if err := d.Set("recurrence_rules", recurrenceRulesMaps); err != nil {
		return errs.WrapError(err)
	}

	objectRaw, err = ecsServiceV2.DescribeElasticityAssuranceAutoRenewAttributeWithContext(readCtx, d.Id(), elasticityAssuranceRemainingTimeout(readCtx, 0))
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	auto_renewVal, err := convert.FormatBool(convertEcsElasticityAssuranceElasticityAssuranceRenewAttributesElasticityAssuranceRenewAttributeRenewalStatusResponse(objectRaw["RenewalStatus"]))
	if err != nil {
		return err
	}
	d.Set("auto_renew", auto_renewVal)
	d.Set("auto_renew_period", objectRaw["Period"])
	d.Set("auto_renew_period_unit", objectRaw["PeriodUnit"])
	d.Set("elasticity_assurance_id", objectRaw["PrivatePoolOptionsId"])

	return nil
}

func resourceAliCloudEcsElasticityAssuranceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	// Keep early validation failures from publishing unresolved planned values as state.
	d.Partial(true)
	if !d.IsNewResource() {
		oldPeriodUnit, newPeriodUnit := d.GetChange("period_unit")
		oldPeriod, _ := d.GetChange("period")
		oldPeriodDerived, _ := d.GetChange("period_derived")
		periodDerived, _ := oldPeriodDerived.(bool)
		// Apply does not rerun CustomizeDiff, so validate an explicit resolved value before state changes or writes.
		if fmt.Sprint(newPeriodUnit) == "Day" && elasticityAssurancePeriodConfigured(d.GetRawConfig()) {
			period, _ := d.Get("period").(int)
			if err := validateElasticityAssurancePeriod("Day", period); err != nil {
				return errs.WrapError(err)
			}
		}
		periodChanged := d.HasChange("period") && !elasticityAssurancePeriodReplaceable(oldPeriod, periodDerived)
		if err := validateElasticityAssurancePeriodImmutable(oldPeriodUnit, newPeriodUnit, periodChanged, d.HasChange("period_unit")); err != nil {
			return errs.WrapError(err)
		}
		if d.HasChange("period") || d.HasChange("period_derived") {
			if err := d.Set("period_derived", false); err != nil {
				return errs.WrapError(err)
			}
		}
	}
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	operationTimeout := d.Timeout(schema.TimeoutUpdate)
	operationCtx, cancel := context.WithTimeout(context.Background(), operationTimeout)
	defer cancel()
	deadline, _ := operationCtx.Deadline()

	var err error
	action := "ModifyElasticityAssurance"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["PrivatePoolOptions.Id"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() && d.HasChange("private_pool_options_name") {
		update = true
		request["PrivatePoolOptions.Name"] = d.Get("private_pool_options_name")
	}

	if !d.IsNewResource() && d.HasChange("description") {
		update = true
		request["Description"] = d.Get("description")
	}

	if !d.IsNewResource() && d.HasChange("recurrence_rules") {
		periodUnit, _ := d.Get("period_unit").(string)
		recurrenceRules := elasticityAssuranceRecurrenceRules(d.Get("recurrence_rules"))
		if err := validateElasticityAssuranceRecurrenceRuleAttributes(d.GetRawConfig()); err != nil {
			return errs.WrapError(err)
		}
		if err := validateElasticityAssuranceRecurrenceRules(periodUnit, recurrenceRules); err != nil {
			return errs.WrapError(err)
		}
		recurrenceRulesMapsArray, expandErr := expandElasticityAssuranceRecurrenceRules(recurrenceRules)
		if expandErr != nil {
			return errs.WrapError(expandErr)
		}
		update = true
		request["RecurrenceRules"] = recurrenceRulesMapsArray
	}

	if update {
		if err := operationCtx.Err(); err != nil {
			return errs.WrapError(err)
		}
		response, err = helper.RetryWithPolicy(operationCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			if ctxErr := operationCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return client.RpcPostWithContext(operationCtx, "Ecs", "2014-05-26", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			if isElasticityAssuranceTotalActiveTimeUnsupportedError(err) {
				return errs.WrapError(fmt.Errorf("cannot update alicloud_ecs_elasticity_assurance %s in place: the total assured duration of the time-division schedule cannot be changed (InvalidOperation.ModifyTotalActiveTimeUnsupported); keep the previous total assured duration or replace the assurance: %w", d.Id(), err))
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	// InstanceAmount cannot be modified together with other attributes, so the capacity
	// change is always sent in its own request.
	action = "ModifyElasticityAssurance"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["PrivatePoolOptions.Id"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	update = false

	capacityUpdate := !d.IsNewResource() && d.HasChange("instance_amount")
	if capacityUpdate {
		update = true
		request["InstanceAmount"] = d.Get("instance_amount")
	}

	if update {
		response, err = helper.RetryWithPolicy(operationCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			if ctxErr := operationCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return client.RpcPostWithContext(operationCtx, "Ecs", "2014-05-26", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	action = "ModifyElasticityAssuranceAutoRenewAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["PrivatePoolOptions.Id.1"] = d.Id()
	request["RegionId"] = client.RegionId

	if !d.IsNewResource() && d.HasChange("auto_renew") {
		update = true
	}
	isAutoRenew := d.Get("auto_renew").(bool)
	request["RenewalStatus"] = convertEcsElasticityAssuranceRenewalStatusRequest(isAutoRenew)

	if isAutoRenew && d.HasChange("auto_renew_period_unit") {
		update = true
	}
	request["PeriodUnit"] = d.Get("auto_renew_period_unit")

	if !d.IsNewResource() && d.HasChange("auto_renew_period") {
		update = true
	}
	request["Period"] = d.Get("auto_renew_period")

	if update {
		response, err = helper.RetryWithPolicy(operationCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			if ctxErr := operationCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return client.RpcPostWithContext(operationCtx, "Ecs", "2014-05-26", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("tags") {
		if err := updateElasticityAssuranceTags(operationCtx, client, d, client.GetRetryTimeout(time.Until(deadline))); err != nil {
			return errs.WrapError(err)
		}
	}
	if capacityUpdate {
		// Wait after all requested writes so capacity convergence cannot consume their shared budget.
		ecsServiceV2 := ServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("instance_amount"))}, time.Until(deadline), 10*time.Second, ecsServiceV2.EcsElasticityAssuranceStateRefreshFuncWithContext(operationCtx, d.Id(), "InstanceAmount", []string{}))
		if _, err := stateConf.WaitForStateContext(operationCtx); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	d.Partial(false)
	readTimeout := client.GetRetryTimeout(time.Until(deadline))
	if operationCtx.Err() != nil || readTimeout <= 0 {
		// Every write already succeeded and the remote state is converged; refresh the state
		// with a bounded standalone read budget so a spent update budget does not surface as a
		// failed apply after the remote change took effect.
		return resourceAliCloudEcsElasticityAssuranceReadWithContext(context.Background(), d, meta, client.GetRetryTimeout(1*time.Minute))
	}
	if err := resourceAliCloudEcsElasticityAssuranceReadWithContext(operationCtx, d, meta, readTimeout); err != nil {
		if operationCtx.Err() != nil {
			return resourceAliCloudEcsElasticityAssuranceReadWithContext(context.Background(), d, meta, client.GetRetryTimeout(1*time.Minute))
		}
		return err
	}
	return nil
}

// updateElasticityAssuranceTags applies tag changes with the same request shapes and error messages as
// the shared ECS tag helper, while running inside the caller's single update budget.
func updateElasticityAssuranceTags(ctx context.Context, client *client.AliyunClient, d *schema.ResourceData, timeout time.Duration) error {
	var action string
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})

	added, removed := tags.ParsingTags(d)
	removedTagKeys := make([]string, 0)
	for _, v := range removed {
		if !tags.IgnoredTags(v, "") {
			removedTagKeys = append(removedTagKeys, v)
		}
	}
	if len(removedTagKeys) > 0 {
		action = "UntagResources"
		request = make(map[string]interface{})
		query = make(map[string]interface{})
		request["ResourceId.1"] = d.Id()
		request["RegionId"] = client.RegionId
		for i, key := range removedTagKeys {
			request[fmt.Sprintf("TagKey.%d", i+1)] = key
		}
		request["ResourceType"] = "ELASTICITYASSURANCE"
		err := helper.Retry(ctx, timeout, helper.DefaultWritePolicy(), func() error {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			var callErr error
			response, callErr = client.RpcPostWithContext(ctx, "Ecs", "2014-05-26", action, query, request)
			return callErr
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if len(added) > 0 {
		action = "TagResources"
		request = make(map[string]interface{})
		query = make(map[string]interface{})
		request["ResourceId.1"] = d.Id()
		request["RegionId"] = client.RegionId
		count := 1
		for key, value := range added {
			request[fmt.Sprintf("Tag.%d.Key", count)] = key
			request[fmt.Sprintf("Tag.%d.Value", count)] = value
			count++
		}
		request["ResourceType"] = "ELASTICITYASSURANCE"
		err := helper.Retry(ctx, timeout, helper.DefaultWritePolicy(), func() error {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			var callErr error
			response, callErr = client.RpcPostWithContext(ctx, "Ecs", "2014-05-26", action, query, request)
			return callErr
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	return nil
}

func resourceAliCloudEcsElasticityAssuranceDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "RefundInstance"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["InstanceId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)

	request["ProductCode"] = "ecsrep"
	request["ImmediatelyRelease"] = "1"
	var endpoint string
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, query, request, true, endpoint)
		request["ClientToken"] = helper.BuildClientToken(action)

		if err != nil {
			if errs.IsExpectedErrors(err, []string{"ServiceUnavailable"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{""}) {
				endpoint = config.BssOpenAPIEndpointInternational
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

	ecsServiceV2 := ServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, ecsServiceV2.EcsElasticityAssuranceStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}

func convertEcsElasticityAssuranceElasticityAssuranceRenewAttributesElasticityAssuranceRenewAttributeRenewalStatusResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "AutoRenewal":
		return "true"
	case "Normal":
		return "false"
	case "NotRenewal":
		return "false"
	}
	return source
}
func convertEcsElasticityAssuranceRenewalStatusRequest(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "true":
		return "AutoRenewal"
	case "false":
		return "Normal"
	}
	return source
}

func convertElasticityAssuranceRecurrenceTypeResponse(source interface{}) interface{} {
	recurrenceType := fmt.Sprint(source)
	switch strings.ToUpper(recurrenceType) {
	case "DAILY":
		return "Daily"
	case "WEEKLY":
		return "Weekly"
	case "MONTHLY":
		return "Monthly"
	}
	return recurrenceType
}
