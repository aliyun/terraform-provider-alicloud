package hbr

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourcePolicy() *schema.Resource {
	return &schema.Resource{
		Create: ResourcePolicyCreate,
		Read:   ResourcePolicyRead,
		Update: ResourcePolicyUpdate,
		Delete: ResourcePolicyDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"policy_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"policy_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"policy_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"rules": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"keep_latest_snapshots": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"rule_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"schedule": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"tag_filters": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"operator": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"value": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"key": {
										Type:     schema.TypeString,
										Optional: true,
									},
								},
							},
						},
						"backup_type": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"COMPLETE", "INCREMENTAL"}, false),
						},
						"archive_days": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"immutable": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"rule_type": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validators.StringInSlice([]string{"BACKUP", "TRANSITION", "REPLICATION", "TAG", "SECURITY"}, false),
						},
						"data_source_filters": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"source_type": {
										Type:     schema.TypeString,
										Optional: true,
									},
								},
							},
						},
						"retention": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"vault_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"retention_rules": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"advanced_retention_type": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validators.StringInSlice([]string{"WEEKLY", "MONTHLY", "YEARLY", "DAILY"}, false),
									},
									"retention": {
										Type:     schema.TypeInt,
										Optional: true,
									},
								},
							},
						},
						"replication_region_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
		},
	}
}

func ResourcePolicyCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)

	action := "CreatePolicyV2"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	if v, ok := d.GetOk("rules"); ok {
		rulesMapsArray := make([]interface{}, 0)
		for _, dataLoop := range convert.ConvertToInterfaceArray(v) {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["ArchiveDays"] = dataLoopTmp["archive_days"]
			localMaps := make([]interface{}, 0)
			localData1 := dataLoopTmp["tag_filters"]
			for _, dataLoop1 := range convert.ConvertToInterfaceArray(localData1) {
				dataLoop1Tmp := dataLoop1.(map[string]interface{})
				dataLoop1Map := make(map[string]interface{})
				dataLoop1Map["Value"] = dataLoop1Tmp["value"]
				dataLoop1Map["Operator"] = dataLoop1Tmp["operator"]
				dataLoop1Map["Key"] = dataLoop1Tmp["key"]
				localMaps = append(localMaps, dataLoop1Map)
			}
			dataLoopMap["TagFilters"] = localMaps
			dataLoopMap["KeepLatestSnapshots"] = dataLoopTmp["keep_latest_snapshots"]
			dataLoopMap["VaultId"] = dataLoopTmp["vault_id"]
			localMaps1 := make([]interface{}, 0)
			localData2 := dataLoopTmp["data_source_filters"]
			for _, dataLoop2 := range convert.ConvertToInterfaceArray(localData2) {
				dataLoop2Tmp := dataLoop2.(map[string]interface{})
				dataLoop2Map := make(map[string]interface{})
				dataLoop2Map["SourceType"] = dataLoop2Tmp["source_type"]
				localMaps1 = append(localMaps1, dataLoop2Map)
			}
			dataLoopMap["DataSourceFilters"] = localMaps1
			localMaps2 := make([]interface{}, 0)
			localData3 := dataLoopTmp["retention_rules"]
			for _, dataLoop3 := range convert.ConvertToInterfaceArray(localData3) {
				dataLoop3Tmp := dataLoop3.(map[string]interface{})
				dataLoop3Map := make(map[string]interface{})
				dataLoop3Map["AdvancedRetentionType"] = dataLoop3Tmp["advanced_retention_type"]
				dataLoop3Map["Retention"] = dataLoop3Tmp["retention"]
				localMaps2 = append(localMaps2, dataLoop3Map)
			}
			dataLoopMap["RetentionRules"] = localMaps2
			dataLoopMap["RuleType"] = dataLoopTmp["rule_type"]
			dataLoopMap["Schedule"] = dataLoopTmp["schedule"]
			dataLoopMap["Retention"] = dataLoopTmp["retention"]
			dataLoopMap["ReplicationRegionId"] = dataLoopTmp["replication_region_id"]
			dataLoopMap["Immutable"] = dataLoopTmp["immutable"]
			if backupType, ok := dataLoopTmp["backup_type"]; ok && backupType != "" {
				dataLoopMap["BackupType"] = dataLoopTmp["backup_type"]
			}
			rulesMapsArray = append(rulesMapsArray, dataLoopMap)
		}
		rulesMapsJson, err := json.Marshal(rulesMapsArray)
		if err != nil {
			return errs.WrapError(err)
		}
		request["Rules"] = string(rulesMapsJson)
	}

	if v, ok := d.GetOk("policy_description"); ok {
		request["PolicyDescription"] = v
	}
	if v, ok := d.GetOk("policy_type"); ok {
		request["PolicyType"] = v
	}
	if v, ok := d.GetOk("policy_name"); ok {
		request["PolicyName"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("hbr", "2017-09-08", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_hbr_policy", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["PolicyId"]))

	return ResourcePolicyRead(d, meta)
}

func ResourcePolicyRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	hbrServiceV2 := HbrServiceV2{client}

	objectRaw, err := hbrServiceV2.DescribeHbrPolicy(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_hbr_policy DescribeHbrPolicy Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["CreatedTime"])
	d.Set("policy_description", objectRaw["PolicyDescription"])
	d.Set("policy_name", objectRaw["PolicyName"])
	d.Set("policy_type", objectRaw["PolicyType"])

	rulesRaw := objectRaw["Rules"]
	rulesMaps := make([]map[string]interface{}, 0)
	if rulesRaw != nil {
		trackedRules, trackAllRules := hbrPolicyTrackedRuleRefs(d)
		rulesChildren := make([]map[string]interface{}, 0)
		for _, rulesChildRaw := range convert.ConvertToInterfaceArray(rulesRaw) {
			if rulesChildMap, ok := rulesChildRaw.(map[string]interface{}); ok {
				rulesChildren = append(rulesChildren, rulesChildMap)
			}
		}
		// Pair the whole remote rule set with the whole set of rules declared
		// in state instead of matching each remote rule on its own:
		// UpdatePolicyV2 replaces the rule list without ids, so a rule whose
		// backup lock was enabled out of band comes back with the same type, a
		// regenerated id and a different lock flag, and a per-rule type-and-flag
		// match would drop the managed rule from state.
		var remoteIndexes []int
		if !trackAllRules {
			remoteRefs := make([]hbrPolicyRuleRef, 0, len(rulesChildren))
			for _, rulesChildMap := range rulesChildren {
				remoteRefs = append(remoteRefs, hbrPolicyRemoteRuleRef(rulesChildMap))
			}
			remoteIndexes = hbrPolicyPairTrackedRules(trackedRules, remoteRefs)
		}
		for i, rulesChildMap := range rulesChildren {
			if !trackAllRules && remoteIndexes[i] < 0 {
				// A locked rule that no declared rule claims was created outside
				// Terraform (for example a SECURITY rule enabled from the
				// console): it is preserved by Update and kept out of state so
				// that it does not produce a permanent diff. Other out-of-band
				// rules keep the previous behaviour and stay in state, so their
				// removal remains visible in the plan.
				if hbrPolicyRemoteRuleImmutable(rulesChildMap) {
					continue
				}
			}
			rulesMap := make(map[string]interface{})
			rulesChildRaw := rulesChildMap
			rulesMap["archive_days"] = rulesChildRaw["ArchiveDays"]
			rulesMap["backup_type"] = rulesChildRaw["BackupType"]
			rulesMap["immutable"] = rulesChildRaw["Immutable"]
			rulesMap["keep_latest_snapshots"] = rulesChildRaw["KeepLatestSnapshots"]
			rulesMap["replication_region_id"] = rulesChildRaw["ReplicationRegionId"]
			rulesMap["retention"] = rulesChildRaw["Retention"]
			rulesMap["rule_id"] = rulesChildRaw["RuleId"]
			rulesMap["rule_type"] = rulesChildRaw["RuleType"]
			rulesMap["schedule"] = rulesChildRaw["Schedule"]
			rulesMap["vault_id"] = rulesChildRaw["VaultId"]

			dataSourceFiltersRaw := rulesChildRaw["DataSourceFilters"]
			dataSourceFiltersMaps := make([]map[string]interface{}, 0)
			if dataSourceFiltersRaw != nil {
				for _, dataSourceFiltersChildRaw := range convert.ConvertToInterfaceArray(dataSourceFiltersRaw) {
					dataSourceFiltersMap := make(map[string]interface{})
					dataSourceFiltersChildRaw := dataSourceFiltersChildRaw.(map[string]interface{})
					dataSourceFiltersMap["source_type"] = dataSourceFiltersChildRaw["SourceType"]

					dataSourceFiltersMaps = append(dataSourceFiltersMaps, dataSourceFiltersMap)
				}
			}
			rulesMap["data_source_filters"] = dataSourceFiltersMaps
			retentionRulesRaw := rulesChildRaw["RetentionRules"]
			retentionRulesMaps := make([]map[string]interface{}, 0)
			if retentionRulesRaw != nil {
				for _, retentionRulesChildRaw := range convert.ConvertToInterfaceArray(retentionRulesRaw) {
					retentionRulesMap := make(map[string]interface{})
					retentionRulesChildRaw := retentionRulesChildRaw.(map[string]interface{})
					retentionRulesMap["advanced_retention_type"] = retentionRulesChildRaw["AdvancedRetentionType"]
					retentionRulesMap["retention"] = retentionRulesChildRaw["Retention"]

					retentionRulesMaps = append(retentionRulesMaps, retentionRulesMap)
				}
			}
			rulesMap["retention_rules"] = retentionRulesMaps
			tagFiltersRaw := rulesChildRaw["TagFilters"]
			tagFiltersMaps := make([]map[string]interface{}, 0)
			if tagFiltersRaw != nil {
				for _, tagFiltersChildRaw := range convert.ConvertToInterfaceArray(tagFiltersRaw) {
					tagFiltersMap := make(map[string]interface{})
					tagFiltersChildRaw := tagFiltersChildRaw.(map[string]interface{})
					tagFiltersMap["key"] = tagFiltersChildRaw["Key"]
					tagFiltersMap["operator"] = tagFiltersChildRaw["Operator"]
					tagFiltersMap["value"] = tagFiltersChildRaw["Value"]

					tagFiltersMaps = append(tagFiltersMaps, tagFiltersMap)
				}
			}
			rulesMap["tag_filters"] = tagFiltersMaps
			rulesMaps = append(rulesMaps, rulesMap)
		}
	}
	if err := d.Set("rules", rulesMaps); err != nil {
		return err
	}

	return nil
}

func ResourcePolicyUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var err error
	action := "UpdatePolicyV2"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["PolicyId"] = d.Id()

	if d.HasChange("rules") {
		update = true
		if v, ok := d.GetOk("rules"); ok || d.HasChange("rules") {
			plannedRules := convert.ConvertToInterfaceArray(v)
			plannedRefs := make([]hbrPolicyRuleRef, len(plannedRules))
			for i, dataLoop := range plannedRules {
				if dataLoopTmp, ok := dataLoop.(map[string]interface{}); ok {
					plannedRefs[i] = hbrPolicyRuleRefFromState(dataLoopTmp)
				}
			}
			oldRulesRaw, _ := d.GetChange("rules")
			oldRuleList := convert.ConvertToInterfaceArray(oldRulesRaw)
			oldRules := make([]hbrPolicyRuleRef, len(oldRuleList))
			oldImmutable := make([]bool, len(oldRuleList))
			for i, ruleRaw := range oldRuleList {
				if ruleMap, ok := ruleRaw.(map[string]interface{}); ok {
					oldRules[i] = hbrPolicyRuleRefFromState(ruleMap)
					oldImmutable[i] = oldRules[i].immutable
				}
			}

			hbrServiceV2 := HbrServiceV2{client}
			objectRaw, describeErr := hbrServiceV2.DescribeHbrPolicy(d.Id())
			if describeErr != nil {
				return errs.WrapError(describeErr)
			}
			remoteRules := convert.ConvertToInterfaceArray(objectRaw["Rules"])
			remoteRefs := make([]hbrPolicyRuleRef, len(remoteRules))
			for i, remoteRaw := range remoteRules {
				if remoteRule, ok := remoteRaw.(map[string]interface{}); ok {
					remoteRefs[i] = hbrPolicyRemoteRuleRef(remoteRule)
				}
			}
			remoteIndexes := hbrPolicyMatchRuleRefs(remoteRefs, plannedRefs)
			oldIndexes := hbrPolicyMatchRuleRefs(oldRules, plannedRefs)
			matchedRemoteRules := make([]bool, len(remoteRules))
			for _, remoteIndex := range remoteIndexes {
				if remoteIndex >= 0 {
					matchedRemoteRules[remoteIndex] = true
				}
			}

			rulesMapsArray := make([]interface{}, 0, len(plannedRules))
			for i, dataLoop := range plannedRules {
				dataLoopTmp, ok := dataLoop.(map[string]interface{})
				if !ok {
					continue
				}
				dataLoopMap := make(map[string]interface{})
				dataLoopMap["ArchiveDays"] = dataLoopTmp["archive_days"]
				localMaps := make([]interface{}, 0)
				localData1 := dataLoopTmp["tag_filters"]
				for _, dataLoop1 := range convert.ConvertToInterfaceArray(localData1) {
					dataLoop1Tmp := dataLoop1.(map[string]interface{})
					dataLoop1Map := make(map[string]interface{})
					dataLoop1Map["Value"] = dataLoop1Tmp["value"]
					dataLoop1Map["Operator"] = dataLoop1Tmp["operator"]
					dataLoop1Map["Key"] = dataLoop1Tmp["key"]
					localMaps = append(localMaps, dataLoop1Map)
				}
				dataLoopMap["TagFilters"] = localMaps
				dataLoopMap["KeepLatestSnapshots"] = dataLoopTmp["keep_latest_snapshots"]
				dataLoopMap["VaultId"] = dataLoopTmp["vault_id"]
				localMaps1 := make([]interface{}, 0)
				localData2 := dataLoopTmp["data_source_filters"]
				for _, dataLoop2 := range convert.ConvertToInterfaceArray(localData2) {
					dataLoop2Tmp := dataLoop2.(map[string]interface{})
					dataLoop2Map := make(map[string]interface{})
					dataLoop2Map["SourceType"] = dataLoop2Tmp["source_type"]
					localMaps1 = append(localMaps1, dataLoop2Map)
				}
				dataLoopMap["DataSourceFilters"] = localMaps1
				localMaps2 := make([]interface{}, 0)
				localData3 := dataLoopTmp["retention_rules"]
				for _, dataLoop3 := range convert.ConvertToInterfaceArray(localData3) {
					dataLoop3Tmp := dataLoop3.(map[string]interface{})
					dataLoop3Map := make(map[string]interface{})
					dataLoop3Map["AdvancedRetentionType"] = dataLoop3Tmp["advanced_retention_type"]
					dataLoop3Map["Retention"] = dataLoop3Tmp["retention"]
					localMaps2 = append(localMaps2, dataLoop3Map)
				}
				dataLoopMap["RetentionRules"] = localMaps2
				dataLoopMap["RuleType"] = dataLoopTmp["rule_type"]
				dataLoopMap["Schedule"] = dataLoopTmp["schedule"]
				dataLoopMap["Retention"] = dataLoopTmp["retention"]
				dataLoopMap["ReplicationRegionId"] = dataLoopTmp["replication_region_id"]
				plannedImmutable, _ := dataLoopTmp["immutable"].(bool)
				dataLoopMap["Immutable"] = dataLoopTmp["immutable"]
				if backupType, ok := dataLoopTmp["backup_type"]; ok && backupType != "" {
					dataLoopMap["BackupType"] = dataLoopTmp["backup_type"]
				}

				remoteIndex := remoteIndexes[i]
				if remoteIndex >= 0 {
					remoteRule, ok := remoteRules[remoteIndex].(map[string]interface{})
					if ok && hbrPolicyRemoteRuleImmutable(remoteRule) && !plannedImmutable {
						if oldIndexes[i] >= 0 && oldImmutable[oldIndexes[i]] {
							return hbrPolicyBackupLockDisabledError(d.Id(), hbrPolicyStringValue(dataLoopTmp["rule_type"]))
						}
						// The lock is not recorded in state as enabled, so the
						// configuration is not disabling it; keep the value that
						// is enabled on the remote policy.
						dataLoopMap["Immutable"] = true
					}
				}
				rulesMapsArray = append(rulesMapsArray, dataLoopMap)
			}

			for i, remoteRaw := range remoteRules {
				if matchedRemoteRules[i] {
					continue
				}
				remoteRule, ok := remoteRaw.(map[string]interface{})
				if !ok || !hbrPolicyRemoteRuleImmutable(remoteRule) {
					continue
				}
				remoteRef := hbrPolicyRemoteRuleRef(remoteRule)
				if hbrPolicyRuleRefsOverlap(oldRules, remoteRef) {
					return hbrPolicyBackupLockRemovalError(d.Id(), remoteRef.ruleType)
				}
				// The locked rule was created outside Terraform (for example from
				// the console). UpdatePolicyV2 replaces the whole rule list, so it
				// must be sent back to keep the backup lock enabled.
				rulesMapsArray = append(rulesMapsArray, hbrPolicyRemoteRuleToRequestRule(remoteRule))
			}

			rulesMapsJson, err := json.Marshal(rulesMapsArray)
			if err != nil {
				return errs.WrapError(err)
			}
			request["Rules"] = string(rulesMapsJson)
		}
	}

	if d.HasChange("policy_description") {
		update = true
		request["PolicyDescription"] = d.Get("policy_description")
	}

	if d.HasChange("policy_name") {
		update = true
		request["PolicyName"] = d.Get("policy_name")
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("hbr", "2017-09-08", action, query, request, true)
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
	return ResourcePolicyRead(d, meta)
}

func ResourcePolicyDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	action := "DeletePolicyV2"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["PolicyId"] = d.Id()

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("hbr", "2017-09-08", action, query, request, true)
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
	// UDM_ECS_ONLY policies are removed asynchronously by the HBR server;
	// poll DescribePoliciesV2 until the policy is gone, otherwise
	// CheckDestroy may race ahead and report the policy as not deleted.
	hbrServiceV2 := HbrServiceV2{client}
	wait = helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		_, e := hbrServiceV2.DescribeHbrPolicy(d.Id())
		if e != nil {
			if errs.NotFoundError(e) {
				return nil
			}
			if helper.NeedRetry(e) {
				wait()
				return retry.RetryableError(e)
			}
			return retry.NonRetryableError(e)
		}
		wait()
		return retry.RetryableError(fmt.Errorf("the HBR policy %s has not been deleted yet", d.Id()))
	})
	logs.AddDebug("WaitHbrPolicyGone", nil, request)
	if err != nil {
		// best-effort: DeletePolicyV2 has already been accepted; a transient
		// listing for UDM_ECS_ONLY policies does not indicate failure.
		log.Printf("[DEBUG] Resource alicloud_hbr_policy delete wait-for-gone timeout: %s", err)
	}
	return nil
}

type hbrPolicyRuleRef struct {
	ruleId    string
	ruleType  string
	immutable bool
}

func hbrPolicyStringValue(value interface{}) string {
	if value == nil {
		return ""
	}
	result := fmt.Sprint(value)
	if result == "<nil>" {
		return ""
	}
	return result
}

func hbrPolicyRuleRefFromState(rule map[string]interface{}) hbrPolicyRuleRef {
	return hbrPolicyRuleRef{
		ruleId:    hbrPolicyStringValue(rule["rule_id"]),
		ruleType:  hbrPolicyStringValue(rule["rule_type"]),
		immutable: hbrPolicyBoolValue(rule["immutable"]),
	}
}

func hbrPolicyRemoteRuleRef(rule map[string]interface{}) hbrPolicyRuleRef {
	return hbrPolicyRuleRef{
		ruleId:    hbrPolicyStringValue(rule["RuleId"]),
		ruleType:  hbrPolicyStringValue(rule["RuleType"]),
		immutable: hbrPolicyRemoteRuleImmutable(rule),
	}
}

func hbrPolicyRemoteRuleImmutable(rule map[string]interface{}) bool {
	return hbrPolicyBoolValue(rule["Immutable"])
}

// hbrPolicyBoolValue coerces a raw API or state value into a boolean: the
// server and the state may deliver the backup lock either way.
func hbrPolicyBoolValue(value interface{}) bool {
	switch value := value.(type) {
	case bool:
		return value
	case string:
		return strings.EqualFold(value, "true")
	default:
		return false
	}
}

// hbrPolicyTrackedRuleRefs returns the rules already tracked in state (or the
// planned configuration during an apply). Rules created outside Terraform are
// never written to state by Read, so they are not tracked here. An empty result
// means every remote rule must stay in state (for example after an import).
func hbrPolicyTrackedRuleRefs(d *schema.ResourceData) ([]hbrPolicyRuleRef, bool) {
	refs := make([]hbrPolicyRuleRef, 0)
	if v, ok := d.GetOk("rules"); ok {
		for _, ruleRaw := range convert.ConvertToInterfaceArray(v) {
			if ruleMap, ok := ruleRaw.(map[string]interface{}); ok {
				refs = append(refs, hbrPolicyRuleRefFromState(ruleMap))
			}
		}
	}
	if len(refs) == 0 {
		return nil, true
	}
	return refs, false
}

// hbrPolicyPairTrackedRules pairs every remote rule ref with the state rule ref
// it belongs to and returns the state index per remote rule, or -1 when no
// declared rule claims it. Ids are matched first. The lock-state pass then
// pairs remote rules with the remaining refs of the same type that record the
// same lock state, in order — for example right after create, before rule ids
// are backfilled, or when every remote id was regenerated by an update. The
// adoption pass finally lets the remaining refs adopt the remaining remote
// rules of the same type in order, whatever the lock state: UpdatePolicyV2
// regenerates every id on update, so a managed rule whose backup lock was
// enabled out of band comes back with a stale id and a different lock flag,
// and it must still be claimed by its declared ref instead of being dropped
// from state as an unclaimed out-of-band rule.
func hbrPolicyPairTrackedRules(refs []hbrPolicyRuleRef, remotes []hbrPolicyRuleRef) []int {
	indexes := make([]int, len(remotes))
	matched := make([]bool, len(refs))
	for i := range indexes {
		indexes[i] = -1
	}
	for i, target := range remotes {
		if target.ruleId == "" {
			continue
		}
		for j, ref := range refs {
			if !matched[j] && ref.ruleId != "" && ref.ruleId == target.ruleId &&
				(target.ruleType == "" || ref.ruleType == target.ruleType) {
				indexes[i] = j
				matched[j] = true
				break
			}
		}
	}
	for i, target := range remotes {
		if indexes[i] >= 0 || target.ruleType == "" {
			continue
		}
		for j, ref := range refs {
			if !matched[j] && ref.ruleType == target.ruleType && ref.immutable == target.immutable {
				indexes[i] = j
				matched[j] = true
				break
			}
		}
	}
	for j, ref := range refs {
		if ref.ruleType == "" || matched[j] {
			continue
		}
		for i, target := range remotes {
			if indexes[i] >= 0 || target.ruleType != ref.ruleType {
				continue
			}
			indexes[i] = j
			matched[j] = true
			break
		}
	}
	return indexes
}

// hbrPolicyMatchRuleRefs pairs each planned rule ref with a rule ref from the
// pool — the remote policy or the old state — and returns the pool index per
// planned ref, or -1 when it stays unmatched. Ids are matched first so a pool
// rule claimed by its own id is never stolen by another planned rule; the
// remaining planned refs then fall back to a single unmatched pool ref of the
// same type. Ambiguous types stay unmatched instead of guessing. The type
// fallback also requires the backup-lock state to agree, so same-type rules
// pair by their lock flag once the ids all went stale, and a locked remote
// rule without a locked planned rule stays unclaimed for the out-of-band
// handling. The final adoption pass then lets the remaining planned refs that
// already exist in state claim the remaining pool refs of the same type in
// order, whatever the lock state: a planned rule whose backup lock was enabled
// out of band adopts the locked pool rule instead of leaving it to the
// out-of-band handling, which would duplicate it. Rules new to the
// configuration have no rule id yet and never adopt, so a locked pool rule
// that no existing planned rule claims is still forwarded, never dropped.
func hbrPolicyMatchRuleRefs(pool []hbrPolicyRuleRef, planned []hbrPolicyRuleRef) []int {
	indexes := make([]int, len(planned))
	matched := make([]bool, len(pool))
	for i := range indexes {
		indexes[i] = -1
	}
	for i, target := range planned {
		if target.ruleId == "" {
			continue
		}
		for j, ref := range pool {
			if matched[j] || ref.ruleId == "" || ref.ruleId != target.ruleId {
				continue
			}
			if target.ruleType != "" && ref.ruleType != target.ruleType {
				continue
			}
			indexes[i] = j
			matched[j] = true
			break
		}
	}
	for i, target := range planned {
		if indexes[i] >= 0 || target.ruleType == "" {
			continue
		}
		candidate, ambiguous := -1, false
		for j, ref := range pool {
			if matched[j] || ref.ruleType != target.ruleType || ref.immutable != target.immutable {
				continue
			}
			if candidate >= 0 {
				// The type is ambiguous; do not guess which rule this is.
				ambiguous = true
				break
			}
			candidate = j
		}
		if !ambiguous && candidate >= 0 {
			indexes[i] = candidate
			matched[candidate] = true
		}
	}
	// Adoption pass: planned rules that already exist in state — their ids may
	// be stale after UpdatePolicyV2 regenerated them — adopt the remaining pool
	// rule of the same type in order, whatever the lock state. Rules new to the
	// configuration have no id yet and never adopt, so the remaining locked
	// pool rule stays unclaimed and is forwarded by the out-of-band handling.
	for i, target := range planned {
		if indexes[i] >= 0 || target.ruleType == "" || target.ruleId == "" {
			continue
		}
		for j, ref := range pool {
			if matched[j] || ref.ruleType != target.ruleType {
				continue
			}
			indexes[i] = j
			matched[j] = true
			break
		}
	}
	return indexes
}

// hbrPolicyRemoteRuleToRequestRule converts a DescribePoliciesV2 rule into the
// UpdatePolicyV2 request shape. Server-side identifiers such as RuleId are not
// sent, and the lock is always requested as a boolean true.
func hbrPolicyRemoteRuleToRequestRule(remoteRule map[string]interface{}) map[string]interface{} {
	rule := map[string]interface{}{
		"Immutable": true,
	}
	for _, key := range []string{
		"ArchiveDays",
		"BackupType",
		"DataSourceFilters",
		"KeepLatestSnapshots",
		"RetentionRules",
		"Retention",
		"ReplicationRegionId",
		"RuleType",
		"Schedule",
		"TagFilters",
		"VaultId",
	} {
		if value, ok := remoteRule[key]; ok {
			rule[key] = value
		}
	}
	return rule
}

func hbrPolicyRuleRefsOverlap(refs []hbrPolicyRuleRef, target hbrPolicyRuleRef) bool {
	for _, ref := range refs {
		if target.ruleId != "" && ref.ruleId != "" {
			if ref.ruleId == target.ruleId && (target.ruleType == "" || ref.ruleType == target.ruleType) {
				return true
			}
			continue
		}
		if target.ruleType != "" && ref.ruleType == target.ruleType {
			return true
		}
	}
	return false
}

func hbrPolicyBackupLockDisabledError(policyId, ruleType string) error {
	return errs.WrapErrorf(
		fmt.Errorf("rule type %q has the backup lock enabled and the configuration sets immutable = false; keep immutable = true to retain the lock", ruleType),
		errs.DefaultErrorMsg, policyId, "UpdatePolicyV2", "backup lock cannot be disabled by setting immutable = false",
	)
}

func hbrPolicyBackupLockRemovalError(policyId, ruleType string) error {
	return errs.WrapErrorf(
		fmt.Errorf("the locked rule type %q cannot be removed while the backup lock is enabled; add the rule back to the configuration with immutable = true (for example after an import) to keep managing this policy", ruleType),
		errs.DefaultErrorMsg, policyId, "UpdatePolicyV2", "backup lock cannot be disabled by removing a locked rule",
	)
}
