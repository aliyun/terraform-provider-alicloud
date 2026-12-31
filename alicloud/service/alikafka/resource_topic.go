// Package alikafka. This file is generated automatically. Please do not modify it manually, thank you!
package alikafka

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceTopic() *schema.Resource {
	return &schema.Resource{
		Create:        resourceTopicCreate,
		Read:          resourceTopicRead,
		Update:        resourceTopicUpdate,
		Delete:        resourceTopicDelete,
		CustomizeDiff: resourceTopicCustomizeDiff,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(16 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"compact_topic": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
			},
			"config": {
				Type:          schema.TypeString,
				Optional:      true,
				ValidateFunc:  validation.StringIsNotEmpty,
				ConflictsWith: []string{"configs"},
				RequiredWith:  []string{"value"},
			},
			"configs": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringIsJSON,
				// The service reports server-managed keys the configuration never declares, so the
				// generated whole-document comparison never converges. The subset comparator lives in
				// diff_suppress_funcs.go to keep the generated file's diff minimal.
				DiffSuppressFunc: alikafkaTopicConfigsDiffSuppressFunc,
			},
			"create_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"instance_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"local_topic": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"min_insync_replicas": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(1, 3),
			},
			"partition_num": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"remark": {
				Type:     schema.TypeString,
				Required: true,
			},
			"replication_factor": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(1, 3),
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"topic": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"value": {
				Type:          schema.TypeString,
				Optional:      true,
				ValidateFunc:  validation.StringIsNotEmpty,
				ConflictsWith: []string{"configs"},
				RequiredWith:  []string{"config"},
			},
		},
	}
}

func resourceTopicCustomizeDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return nil
	}
	if err := validateTopicReplicationFactor(rawConfig); err != nil {
		return err
	}
	if err := validateTopicConfigsReplicaKeys(rawConfig); err != nil {
		return err
	}
	plannedLocalTopic, _ := d.Get("local_topic").(bool)
	return validateTopicConfigValue(rawConfig, plannedLocalTopic)
}

// validateTopicConfigsReplicaKeys keeps the two forms that manage the replica keys consistent:
// replication_factor/min_insync_replicas and the same keys inside the configs JSON may both be
// declared (the config generated on import declares both), but when they disagree the plan fails
// instead of letting Read backfill one from the other and replace the topic repeatedly.
func validateTopicConfigsReplicaKeys(rawConfig cty.Value) error {
	configsRaw := rawConfig.GetAttr("configs")
	if configsRaw.IsNull() || !configsRaw.IsKnown() {
		return nil
	}
	declared, err := decodeJsonObjectKeepingNumbers(configsRaw.AsString())
	if err != nil {
		return nil
	}
	if replicationFactor := rawConfig.GetAttr("replication_factor"); !replicationFactor.IsNull() && replicationFactor.IsKnown() {
		if value, ok := declared["replication-factor"]; ok {
			if declaredRF, convErr := strconv.Atoi(formatJsonConfigValue(value)); convErr == nil {
				rf, _ := replicationFactor.AsBigFloat().Int64()
				if int(rf) != declaredRF {
					return fmt.Errorf("replication_factor (%d) conflicts with the replication-factor value (%d) declared in configs; set the same value in both forms", rf, declaredRF)
				}
			}
		}
	}
	if minInsync := rawConfig.GetAttr("min_insync_replicas"); !minInsync.IsNull() && minInsync.IsKnown() {
		if value, ok := declared["min.insync.replicas"]; ok {
			if declaredMIR, convErr := strconv.Atoi(formatJsonConfigValue(value)); convErr == nil {
				mir, _ := minInsync.AsBigFloat().Int64()
				if int(mir) != declaredMIR {
					return fmt.Errorf("min_insync_replicas (%d) conflicts with the min.insync.replicas value (%d) declared in configs; set the same value in both forms", mir, declaredMIR)
				}
			}
		}
	}
	return nil
}

func validateTopicReplicationFactor(rawConfig cty.Value) error {
	replicationFactor := rawConfig.GetAttr("replication_factor")
	minInsyncReplicas := rawConfig.GetAttr("min_insync_replicas")
	if replicationFactor.IsNull() || !replicationFactor.IsKnown() || minInsyncReplicas.IsNull() || !minInsyncReplicas.IsKnown() {
		return nil
	}
	rfBig, _ := replicationFactor.AsBigFloat().Int64()
	mirBig, _ := minInsyncReplicas.AsBigFloat().Int64()
	rf := int(rfBig)
	mir := int(mirBig)
	if mir >= rf {
		return fmt.Errorf("min_insync_replicas (%d) must be less than replication_factor (%d)", mir, rf)
	}
	return nil
}

func validateTopicConfigValue(rawConfig cty.Value, plannedLocalTopic bool) error {
	configKey := rawConfig.GetAttr("config")
	configValue := rawConfig.GetAttr("value")
	if configKey.IsNull() || !configKey.IsKnown() || configValue.IsNull() || !configValue.IsKnown() {
		return nil
	}
	key, value := configKey.AsString(), configValue.AsString()
	if err := validateTopicConfigKeyForSingleConfig(key); err != nil {
		return err
	}
	if localTopic, known := topicPlanLocalTopic(rawConfig, plannedLocalTopic); known {
		if err := validateTopicConfigKeyForLocalTopic(key, localTopic); err != nil {
			return err
		}
	}
	switch key {
	case "retention.ms":
		v, err := strconv.ParseInt(value, 10, 64)
		if err != nil || v < 3600000 || v > 31536000000 {
			return fmt.Errorf("value for config %q must be an integer between 3600000 and 31536000000", key)
		}
	case "retention.hours":
		v, err := strconv.ParseInt(value, 10, 64)
		if err != nil || v < 24 || v > 8760 {
			return fmt.Errorf("value for config %q must be an integer between 24 and 8760", key)
		}
	case "max.message.bytes":
		v, err := strconv.ParseInt(value, 10, 64)
		if err != nil || v < 1048576 || v > 10485760 {
			return fmt.Errorf("value for config %q must be an integer between 1048576 and 10485760", key)
		}
	case "message.timestamp.type":
		if value != "CreateTime" && value != "LogAppendTime" {
			return fmt.Errorf("value for config %q must be CreateTime or LogAppendTime", key)
		}
	case "message.timestamp.difference.max.ms":
		v, err := strconv.ParseInt(value, 10, 64)
		if err != nil || v < 1 {
			return fmt.Errorf("value for config %q must be an integer between 1 and 9223372036854775807", key)
		}
	}
	return nil
}

var alikafkaTopicSingleConfigKeys = map[string]bool{
	"retention.ms":                        true,
	"retention.hours":                     true,
	"max.message.bytes":                   true,
	"message.timestamp.type":              true,
	"message.timestamp.difference.max.ms": true,
}

func validateTopicConfigKeyForSingleConfig(key string) error {
	switch key {
	case "min.insync.replicas":
		return fmt.Errorf("config %q is managed by the %q argument; use that argument or declare the key in %q", key, "min_insync_replicas", "configs")
	case "replication-factor":
		return fmt.Errorf("config %q is managed by the %q argument; use that argument or declare the key in %q", key, "replication_factor", "configs")
	}
	if !alikafkaTopicSingleConfigKeys[key] {
		return fmt.Errorf("config %q is not a supported single-key setting; declare it in %q instead", key, "configs")
	}
	return nil
}

func topicPlanLocalTopic(rawConfig cty.Value, plannedLocalTopic bool) (bool, bool) {
	localTopicRaw := rawConfig.GetAttr("local_topic")
	if !localTopicRaw.IsKnown() {
		return false, false
	}
	if !localTopicRaw.IsNull() {
		return localTopicRaw.True(), true
	}
	return plannedLocalTopic, true
}

func validateTopicConfigKeyForLocalTopic(key string, localTopic bool) error {
	if key == "retention.ms" && !localTopic {
		return fmt.Errorf("config %q is available only for a topic that uses Local storage (set local_topic to true)", key)
	}
	return nil
}

func validateTopicConfigAgainstInstance(opCtx context.Context, aiClient *client.AliyunClient, instanceID, configKey string, localTopic bool) error {
	instance, err := describeAliKafkaInstanceForTopicCreate(opCtx, aiClient, instanceID)
	if err != nil {
		return errs.WrapError(err)
	}
	instanceType := fmt.Sprint(convertAliKafkaInstanceTypeResponse(fmt.Sprint(instance["PaidType"])))
	return validateTopicConfigForInstanceType(instanceType, configKey, localTopic)
}

type alikafkaInstanceState int

const (
	alikafkaInstanceStateUnknown alikafkaInstanceState = iota
	alikafkaInstanceStateReady
	alikafkaInstanceStateInFlight
	alikafkaInstanceStateTerminal
)

var alikafkaViewInstanceStatusDescriptions = map[string]string{
	"0":   "pending deployment",
	"1":   "deploying",
	"2":   "serving",
	"3":   "stopped",
	"4":   "expiring",
	"5":   "expired",
	"6":   "released",
	"7":   "upgrading",
	"8":   "migrating",
	"21":  "stopping",
	"22":  "enabling",
	"23":  "releasing",
	"24":  "stock locking",
	"30":  "auto scaling",
	"36":  "stock lock failed",
	"101": "deploy failed",
	"102": "upgrade failed",
	"103": "migration failed",
}

var alikafkaServiceStatusDescriptions = map[string]string{
	"0":  "pending deployment",
	"1":  "preparing resource",
	"2":  "initializing",
	"3":  "starting",
	"5":  "serving",
	"6":  "migrating",
	"7":  "preparing upgrade",
	"8":  "upgrading",
	"9":  "preparing change",
	"10": "released",
	"11": "changing",
	"15": "expired",
	"30": "scaling",
}

func alikafkaInstanceStateCode(instance map[string]interface{}, key string) string {
	value, ok := instance[key]
	if !ok || value == nil {
		return ""
	}
	code := strings.TrimSpace(fmt.Sprint(value))
	if code == "<nil>" {
		return ""
	}
	return code
}

// classifyAlikafkaInstanceState keeps the new ViewInstanceStatusCode enum first and falls back
// to the deprecated ServiceStatus field. Only clearly terminal states stop retries early; an
// unknown state is handled by the caller as transient.
func classifyAlikafkaInstanceState(instance map[string]interface{}) alikafkaInstanceState {
	if code := alikafkaInstanceStateCode(instance, "ViewInstanceStatusCode"); code != "" {
		switch code {
		case "2", "4":
			return alikafkaInstanceStateReady
		case "0", "1", "7", "8", "21", "22", "23", "24", "30":
			return alikafkaInstanceStateInFlight
		case "3", "5", "6", "36", "101", "102", "103":
			return alikafkaInstanceStateTerminal
		}
		return alikafkaInstanceStateUnknown
	}
	switch alikafkaInstanceStateCode(instance, "ServiceStatus") {
	case "5":
		return alikafkaInstanceStateReady
	case "0", "1", "2", "3", "6", "7", "8", "9", "11", "30":
		return alikafkaInstanceStateInFlight
	case "10", "15":
		return alikafkaInstanceStateTerminal
	}
	return alikafkaInstanceStateUnknown
}

func alikafkaInstanceStateDescription(instance map[string]interface{}) string {
	if code := alikafkaInstanceStateCode(instance, "ViewInstanceStatusCode"); code != "" {
		if description, ok := alikafkaViewInstanceStatusDescriptions[code]; ok {
			return fmt.Sprintf("%s (ViewInstanceStatusCode=%s)", description, code)
		}
		return "ViewInstanceStatusCode=" + code
	}
	if code := alikafkaInstanceStateCode(instance, "ServiceStatus"); code != "" {
		if description, ok := alikafkaServiceStatusDescriptions[code]; ok {
			return fmt.Sprintf("%s (ServiceStatus=%s)", description, code)
		}
		return "ServiceStatus=" + code
	}
	return "unknown state"
}

func findAlikafkaInstanceInResponse(response map[string]interface{}, instanceID string) (map[string]interface{}, bool) {
	resp, err := jsonpath.Get("$.InstanceList.InstanceVO", response)
	if err != nil {
		return nil, false
	}
	instances, ok := resp.([]interface{})
	if !ok {
		return nil, false
	}
	for _, v := range instances {
		instance, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		if fmt.Sprint(instance["InstanceId"]) == instanceID {
			return instance, true
		}
	}
	return nil, false
}

type alikafkaTopicInstanceTransitioningError struct {
	instanceID  string
	description string
}

func (e *alikafkaTopicInstanceTransitioningError) Error() string {
	return fmt.Sprintf("alikafka instance %s is still transitioning (%s)", e.instanceID, e.description)
}

// describeAliKafkaInstanceForTopicCreate runs the pre-create read on the Create budget and waits
// while the instance is still transitioning; a released or expired instance is reported as a
// state error instead of the generic not-found message that hides the real cause.
func describeAliKafkaInstanceForTopicCreate(opCtx context.Context, aiClient *client.AliyunClient, instanceID string) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"RegionId":   aiClient.RegionId,
		"InstanceId": []string{instanceID},
	}
	policy := helper.DefaultReadPolicy().
		WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL", "FlowControl", "ONS_SYSTEM_ERROR", "Topic.StatusNotRunning", "BIZ_INSTANCE_CANNOT_OPERATE", "Topic.RebalanceOperationForbidden").
		WithExtraRetryable(func(err error) bool {
			var transitioning *alikafkaTopicInstanceTransitioningError
			return errors.As(err, &transitioning)
		})
	var instance map[string]interface{}
	lastTransitioning := ""
	_, err := helper.RetryWithPolicy(opCtx, remainingBudget(opCtx), policy, func() (map[string]interface{}, error) {
		response, err := aiClient.RpcPostWithContext(opCtx, "alikafka", "2019-09-16", "GetInstanceList", nil, request)
		if err != nil {
			return nil, err
		}
		found, ok := findAlikafkaInstanceInResponse(response, instanceID)
		if !ok {
			return nil, errs.WrapErrorf(errs.NotFoundErr("AliKafka:Instance", instanceID), errs.NotFoundWithResponse, response)
		}
		switch classifyAlikafkaInstanceState(found) {
		case alikafkaInstanceStateReady:
			instance = found
			return response, nil
		case alikafkaInstanceStateTerminal:
			return nil, fmt.Errorf("the alikafka instance %s is not available: %s", instanceID, alikafkaInstanceStateDescription(found))
		default:
			lastTransitioning = alikafkaInstanceStateDescription(found)
			return nil, &alikafkaTopicInstanceTransitioningError{instanceID: instanceID, description: lastTransitioning}
		}
	})
	if err != nil {
		if lastTransitioning != "" && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) {
			return nil, fmt.Errorf("timed out waiting for the alikafka instance %s to become ready (%s): %w", instanceID, lastTransitioning, err)
		}
		return nil, err
	}
	return instance, nil
}

var alikafkaTopicInstanceStateCodes = []string{
	"Instance.StatusNotRunning",
	"InstanceStatus.Released",
}

const (
	alikafkaTopicInstanceStateRetryBudget  = 2
	alikafkaTopicDeleteInFlightRetryBudget = 3
	alikafkaTopicInstanceStateProbeTimeout = 15 * time.Second
)

// alikafkaTopicProbeInstanceState reads the live instance state before deciding whether a
// state-dependent code is retried; unknown or unreadable states stop the retry early.
func alikafkaTopicProbeInstanceState(opCtx context.Context, aiClient *client.AliyunClient, instanceID string) alikafkaInstanceState {
	probeCtx, cancel := context.WithTimeout(opCtx, alikafkaTopicInstanceStateProbeTimeout)
	defer cancel()
	request := map[string]interface{}{
		"RegionId":   aiClient.RegionId,
		"InstanceId": []string{instanceID},
	}
	response, err := aiClient.RpcPostWithContext(probeCtx, "alikafka", "2019-09-16", "GetInstanceList", nil, request)
	if err != nil {
		return alikafkaInstanceStateUnknown
	}
	instance, ok := findAlikafkaInstanceInResponse(response, instanceID)
	if !ok {
		return alikafkaInstanceStateTerminal
	}
	return classifyAlikafkaInstanceState(instance)
}

// alikafkaTopicStateDependentRetryable decides retries for codes whose meaning depends on the
// live instance state or on an asynchronous deletion: terminal instances stop at once, in-flight
// instances may retry within the operation budget, and states that cannot prove an in-flight
// transition are retried only a bounded number of times.
func alikafkaTopicStateDependentRetryable(opCtx context.Context, aiClient *client.AliyunClient, instanceID string) func(error) bool {
	var lastErr error
	var lastDecision bool
	stateRetries := 0
	deleteRetries := 0
	return func(err error) bool {
		if err == nil {
			return false
		}
		if err == lastErr {
			return lastDecision
		}
		decision := false
		switch {
		case errs.IsExpectedErrors(err, alikafkaTopicInstanceStateCodes):
			switch alikafkaTopicProbeInstanceState(opCtx, aiClient, instanceID) {
			case alikafkaInstanceStateTerminal:
				decision = false
			case alikafkaInstanceStateInFlight:
				decision = true
			default:
				stateRetries++
				decision = stateRetries <= alikafkaTopicInstanceStateRetryBudget
			}
		case errs.IsExpectedErrors(err, []string{"AsyncTask.DeleteTopic"}):
			deleteRetries++
			decision = deleteRetries <= alikafkaTopicDeleteInFlightRetryBudget
		}
		lastErr, lastDecision = err, decision
		return decision
	}
}

func alikafkaTopicCallPolicy(base helper.RetryPolicy, opCtx context.Context, aiClient *client.AliyunClient, instanceID string) helper.RetryPolicy {
	return base.WithExtraRetryable(alikafkaTopicStateDependentRetryable(opCtx, aiClient, instanceID))
}

func alikafkaTopicInstanceID(id string) string {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) == 0 {
		return id
	}
	return parts[0]
}

func validateTopicConfigForInstanceType(instanceType, configKey string, localTopic bool) error {
	switch instanceType {
	case "alikafka_serverless":
		if configKey == "retention.ms" {
			return fmt.Errorf("config %q is available only for a topic that uses Local storage", configKey)
		}
	case "alikafka":
		if configKey == "retention.hours" {
			return fmt.Errorf("config %q is available only for a serverless instance", configKey)
		}
		if !localTopic {
			return fmt.Errorf("config %q is available only for a topic that uses Local storage (set local_topic to true)", configKey)
		}
	case "alikafka_confluent":
		return fmt.Errorf("config %q is not supported on a confluent instance", configKey)
	}
	return nil
}

// alikafkaTopicWritePolicy keeps every error class bounded (R5.8): throttling retries within
// the timeout, transient infrastructure errors and generic/message-class 5xx each get a finite
// budget, and the retryable business codes are attached per call.
func alikafkaTopicWritePolicy() helper.RetryPolicy {
	return helper.DefaultWritePolicy()
}

// alikafkaTopicNonIdempotentWritePolicy skips transport and 5xx retries for writes without an
// idempotency token (CreateTopic, ModifyPartitionNum) while keeping throttling and the
// transient business codes attached per call.
func alikafkaTopicNonIdempotentWritePolicy() helper.RetryPolicy {
	return helper.NonIdempotentWritePolicy()
}

func remainingBudget(ctx context.Context) time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return 0
	}
	return time.Until(deadline)
}

func rollbackCreatedTopic(opCtx context.Context, aiClient *client.AliyunClient, id string) error {
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		return fmt.Errorf("invalid topic resource id %q", id)
	}
	request := map[string]interface{}{
		"InstanceId": parts[0],
		"Topic":      parts[1],
		"RegionId":   aiClient.RegionId,
	}
	response, err := helper.RetryWithPolicy(opCtx, remainingBudget(opCtx), alikafkaTopicCallPolicy(alikafkaTopicWritePolicy().WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL", "FlowControl", "ONS_SYSTEM_ERROR", "Topic.StatusNotRunning", "BIZ_INSTANCE_CANNOT_OPERATE", "Topic.RebalanceOperationForbidden"), opCtx, aiClient, parts[0]), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return aiClient.RpcPostWithContext(opCtx, "alikafka", "2019-09-16", "DeleteTopic", nil, request)
	})
	logs.AddDebug("DeleteTopic", response, request)
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapError(err)
	}
	alikafkaServiceV2 := NewAlikafkaServiceV2(aiClient)
	stateConf := helper.BuildStateConf([]string{}, []string{}, remainingBudget(opCtx), 5*time.Second, alikafkaServiceV2.AlikafkaTopicStateRefreshFunc(id, "Topic", []string{}))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapError(err)
	}
	return nil
}

func resourceTopicCreate(d *schema.ResourceData, meta interface{}) error {
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutCreate))
	defer cancel()
	return createTopicWithContext(opCtx, d, meta)
}

func createTopicWithContext(opCtx context.Context, d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateTopic"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	request = make(map[string]interface{})
	request["InstanceId"] = d.Get("instance_id")
	request["Topic"] = d.Get("topic")
	request["RegionId"] = client.RegionId

	request["Remark"] = d.Get("remark")
	if v, ok := d.GetOkExists("compact_topic"); ok {
		request["CompactTopic"] = v
	}
	if v, ok := d.GetOkExists("partition_num"); ok {
		request["PartitionNum"] = v
	}
	if v, ok := d.GetOkExists("local_topic"); ok {
		request["LocalTopic"] = v
	}
	if v, ok := d.GetOk("replication_factor"); ok {
		request["ReplicationFactor"] = v
	}
	if v, ok := d.GetOk("min_insync_replicas"); ok {
		if replicationFactor, ok := d.GetOk("replication_factor"); ok && v.(int) >= replicationFactor.(int) {
			return fmt.Errorf("min_insync_replicas (%d) must be less than replication_factor (%d)", v.(int), replicationFactor.(int))
		}
		request["MinInsyncReplicas"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	if v, ok := d.GetOk("configs"); ok {
		request["Config"] = v
	}
	if v, ok := d.GetOk("config"); ok {
		localTopic, _ := d.Get("local_topic").(bool)
		if err := validateTopicConfigAgainstInstance(opCtx, client, fmt.Sprint(request["InstanceId"]), fmt.Sprint(v), localTopic); err != nil {
			return err
		}
	}
	if err := opCtx.Err(); err != nil {
		return errs.WrapError(err)
	}
	response, err = helper.RetryWithPolicy(opCtx, remainingBudget(opCtx), alikafkaTopicCallPolicy(alikafkaTopicNonIdempotentWritePolicy().WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL", "FlowControl", "ONS_SYSTEM_ERROR", "Topic.StatusNotRunning", "BIZ_INSTANCE_CANNOT_OPERATE", "Topic.RebalanceOperationForbidden"), opCtx, client, fmt.Sprint(request["InstanceId"])), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContext(opCtx, "alikafka", "2019-09-16", action, nil, request)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_alikafka_topic", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprintf("%v:%v", request["InstanceId"], request["Topic"]))

	alikafkaServiceV2 := NewAlikafkaServiceV2(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"0"}, remainingBudget(opCtx), 10*time.Second, alikafkaServiceV2.AlikafkaTopicStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	// CreateTopic cannot carry the single key/value pair, so a topic configured with
	// config/value receives it once the topic is in service.
	if v, ok := d.GetOk("config"); ok {
		action = "UpdateTopicConfig"
		configRequest := map[string]interface{}{
			"InstanceId": request["InstanceId"],
			"Topic":      request["Topic"],
			"RegionId":   client.RegionId,
			"Config":     v,
			"Value":      d.Get("value"),
		}
		var configResponse map[string]interface{}
		configResponse, err = helper.RetryWithPolicy(opCtx, remainingBudget(opCtx), alikafkaTopicCallPolicy(alikafkaTopicWritePolicy().WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL", "FlowControl", "ONS_SYSTEM_ERROR", "Topic.StatusNotRunning", "BIZ_INSTANCE_CANNOT_OPERATE", "Topic.RebalanceOperationForbidden"), opCtx, client, fmt.Sprint(request["InstanceId"])), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "alikafka", "2019-09-16", action, nil, configRequest)
		})
		logs.AddDebug(action, configResponse, configRequest)
		if err != nil {
			// Recovery keeps its own bounded budget: the normal Create deadline may already be
			// exhausted by the failed config request, and the whole delete-and-wait fits in it.
			recoveryCtx, recoveryCancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutCreate))
			defer recoveryCancel()
			if rollbackErr := rollbackCreatedTopic(recoveryCtx, client, d.Id()); rollbackErr != nil {
				return errs.WrapErrorf(fmt.Errorf("%w; the created topic could not be removed, the resource stays tainted: %v", err, rollbackErr), errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			d.SetId("")
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, fmt.Sprintf("%v:%v", request["InstanceId"], request["Topic"]), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceTopicRead(d, meta)
}

func resourceTopicRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	alikafkaServiceV2 := NewAlikafkaServiceV2(client)

	objectRaw, err := alikafkaServiceV2.DescribeAlikafkaTopic(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_alikafka_topic DescribeAlikafkaTopic Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("compact_topic", objectRaw["CompactTopic"])
	d.Set("configs", objectRaw["TopicConfig"])
	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("local_topic", objectRaw["LocalTopic"])
	d.Set("partition_num", objectRaw["PartitionNum"])
	d.Set("region_id", objectRaw["RegionId"])
	d.Set("remark", objectRaw["Remark"])
	d.Set("status", objectRaw["Status"])
	d.Set("instance_id", objectRaw["InstanceId"])
	d.Set("topic", objectRaw["Topic"])

	if topicConfig, ok := objectRaw["TopicConfig"].(string); ok && topicConfig != "" {
		if reported, err := decodeJsonObjectKeepingNumbers(topicConfig); err == nil {
			if v, ok := reported["replication-factor"]; ok {
				if n, err := strconv.Atoi(formatJsonConfigValue(v)); err == nil {
					d.Set("replication_factor", n)
				}
			}
			if v, ok := reported["min.insync.replicas"]; ok {
				if n, err := strconv.Atoi(formatJsonConfigValue(v)); err == nil {
					d.Set("min_insync_replicas", n)
				}
			}
		}
	}

	tagsMaps, _ := jsonpath.Get("$.Tags.TagVO", objectRaw)
	d.Set("tags", tags.TagsToMap(tagsMaps))

	return nil
}

func resourceTopicUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	var err error
	parts := strings.Split(d.Id(), ":")
	action := "ModifyTopicRemark"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = parts[0]
	request["Topic"] = parts[1]
	request["RegionId"] = client.RegionId
	if d.HasChange("remark") {
		update = true
	}
	request["Remark"] = d.Get("remark")
	if update {
		response, err = helper.RetryWithPolicy(opCtx, remainingBudget(opCtx), alikafkaTopicCallPolicy(alikafkaTopicWritePolicy().WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL", "FlowControl", "ONS_SYSTEM_ERROR", "Topic.StatusNotRunning", "BIZ_INSTANCE_CANNOT_OPERATE", "Topic.RebalanceOperationForbidden"), opCtx, client, parts[0]), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "alikafka", "2019-09-16", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	parts = strings.Split(d.Id(), ":")
	action = "UpdateTopicConfig"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = parts[0]
	request["Topic"] = parts[1]
	request["RegionId"] = client.RegionId

	// UpdateTopicConfig requires the Config and Value fields. The config/value pair conflicts
	// with configs in the schema, so the placeholder pair is only sent on the configs-only path.
	request["Config"] = "skipConfig"
	request["Value"] = "skipValue"

	if d.HasChange("configs") {
		update = true
		if v, ok := d.GetOk("configs"); ok {
			request["Configs"] = v
		}
	} else if d.HasChange("config") || d.HasChange("value") {
		// The update merges the submitted key and cannot reset it, so only a non-empty pair is sent.
		if v, ok := d.GetOk("config"); ok {
			localTopic, _ := d.Get("local_topic").(bool)
			if err := validateTopicConfigAgainstInstance(opCtx, client, parts[0], fmt.Sprint(v), localTopic); err != nil {
				return err
			}
			request["Config"] = v
			request["Value"] = d.Get("value")
			update = true
		}
	}
	if update {
		response, err = helper.RetryWithPolicy(opCtx, remainingBudget(opCtx), alikafkaTopicCallPolicy(alikafkaTopicWritePolicy().WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL", "FlowControl", "ONS_SYSTEM_ERROR", "Topic.StatusNotRunning", "BIZ_INSTANCE_CANNOT_OPERATE", "Topic.RebalanceOperationForbidden"), opCtx, client, parts[0]), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "alikafka", "2019-09-16", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("partition_num") {
		o, n := d.GetChange("partition_num")
		oldPartitionNum := o.(int)
		newPartitionNum := n.(int)

		if newPartitionNum < oldPartitionNum {
			return errs.WrapError(errors.New("partition_num only support adjust to a greater value"))
		} else {
			action = "ModifyPartitionNum"
			request = make(map[string]interface{})
			request["InstanceId"] = parts[0]
			request["Topic"] = parts[1]
			request["RegionId"] = client.RegionId
			request["AddPartitionNum"] = newPartitionNum - oldPartitionNum

			response, err = helper.RetryWithPolicy(opCtx, remainingBudget(opCtx), alikafkaTopicCallPolicy(alikafkaTopicNonIdempotentWritePolicy().WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL", "FlowControl", "ONS_SYSTEM_ERROR", "Topic.StatusNotRunning", "BIZ_INSTANCE_CANNOT_OPERATE", "Topic.RebalanceOperationForbidden"), opCtx, client, parts[0]), func() (map[string]interface{}, error) {
				if err := opCtx.Err(); err != nil {
					return nil, err
				}
				return client.RpcPostWithContext(opCtx, "alikafka", "2019-09-16", action, nil, request)
			})
			logs.AddDebug(action, response, request)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
	}

	if d.HasChange("tags") {
		if err := setAlikafkaTopicTags(opCtx, d, client); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Partial(false)
	return resourceTopicRead(d, meta)
}

func setAlikafkaTopicTags(opCtx context.Context, d *schema.ResourceData, client *client.AliyunClient) error {
	resourceIdNum := strings.Count(d.Id(), ":")
	added, removed := tags.ParsingTags(d)
	removedTagKeys := make([]string, 0)
	for _, v := range removed {
		if !tags.IgnoredTags(v, "") {
			removedTagKeys = append(removedTagKeys, v)
		}
	}
	if len(removedTagKeys) > 0 {
		parts := strings.Split(d.Id(), ":")
		action := "UntagResources"
		request := make(map[string]interface{})
		request["RegionId"] = client.RegionId
		request["ResourceType"] = "TOPIC"
		if resourceIdNum == 0 {
			request["ResourceId.1"] = parts[0]
		} else {
			resourceId := strings.Replace(d.Id(), ":", "_", -1)
			request["ResourceId.1"] = fmt.Sprintf("%v_%v", "Kafka", resourceId)
		}
		for i, key := range removedTagKeys {
			request[fmt.Sprintf("TagKey.%d", i+1)] = key
		}
		response, err := helper.RetryWithPolicy(opCtx, remainingBudget(opCtx), alikafkaTopicCallPolicy(alikafkaTopicWritePolicy().WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL", "FlowControl", "ONS_SYSTEM_ERROR", "Topic.StatusNotRunning", "BIZ_INSTANCE_CANNOT_OPERATE", "Topic.RebalanceOperationForbidden"), opCtx, client, alikafkaTopicInstanceID(d.Id())), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "alikafka", "2019-09-16", action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	if len(added) > 0 {
		parts := strings.Split(d.Id(), ":")
		action := "TagResources"
		request := make(map[string]interface{})
		request["InstanceId"] = parts[0]
		request["RegionId"] = client.RegionId
		if resourceIdNum == 0 {
			request["ResourceId.1"] = parts[0]
		} else {
			resourceId := strings.Replace(d.Id(), ":", "_", -1)
			request["ResourceId.1"] = fmt.Sprintf("%v_%v", "Kafka", resourceId)
		}
		count := 1
		for key, value := range added {
			request[fmt.Sprintf("Tag.%d.Key", count)] = key
			request[fmt.Sprintf("Tag.%d.Value", count)] = value
			count++
		}
		request["ResourceType"] = "TOPIC"
		response, err := helper.RetryWithPolicy(opCtx, remainingBudget(opCtx), alikafkaTopicCallPolicy(alikafkaTopicWritePolicy().WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL", "FlowControl", "ONS_SYSTEM_ERROR", "Topic.StatusNotRunning", "BIZ_INSTANCE_CANNOT_OPERATE", "Topic.RebalanceOperationForbidden"), opCtx, client, alikafkaTopicInstanceID(d.Id())), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "alikafka", "2019-09-16", action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	return nil
}

func resourceTopicDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutDelete))
	defer cancel()
	parts := strings.Split(d.Id(), ":")
	action := "DeleteTopic"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	request = make(map[string]interface{})
	request["InstanceId"] = parts[0]
	request["Topic"] = parts[1]
	request["RegionId"] = client.RegionId

	response, err = helper.RetryWithPolicy(opCtx, remainingBudget(opCtx), alikafkaTopicCallPolicy(alikafkaTopicWritePolicy().WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL", "FlowControl", "ONS_SYSTEM_ERROR", "Topic.StatusNotRunning", "BIZ_INSTANCE_CANNOT_OPERATE", "Topic.RebalanceOperationForbidden"), opCtx, client, parts[0]), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContext(opCtx, "alikafka", "2019-09-16", action, nil, request)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	alikafkaServiceV2 := NewAlikafkaServiceV2(client)
	stateConf := helper.BuildStateConf([]string{}, []string{}, remainingBudget(opCtx), 30*time.Second, alikafkaServiceV2.AlikafkaTopicStateRefreshFunc(d.Id(), "Topic", []string{}))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
