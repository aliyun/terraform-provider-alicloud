package alikafka

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestUnitAlikafkaTopicConfigValueValidation(t *testing.T) {
	testCases := []struct {
		name              string
		localTopic        cty.Value
		plannedLocalTopic bool
		configKey         string
		configValue       string
		wantErr           string
	}{
		{name: "unknown local_topic defers retention.ms check", localTopic: cty.UnknownVal(cty.Bool), configKey: "retention.ms", configValue: "3600000"},
		{name: "unknown local_topic still checks value range", localTopic: cty.UnknownVal(cty.Bool), configKey: "retention.ms", configValue: "1000", wantErr: "must be an integer between 3600000 and 31536000000"},
		{name: "local_topic true allows retention.ms", localTopic: cty.True, configKey: "retention.ms", configValue: "3600000"},
		{name: "local_topic false rejects retention.ms", localTopic: cty.False, configKey: "retention.ms", configValue: "3600000", wantErr: "available only for a topic that uses Local storage"},
		{name: "local_topic unset rejects retention.ms", localTopic: cty.NullVal(cty.Bool), configKey: "retention.ms", configValue: "3600000", wantErr: "available only for a topic that uses Local storage"},
		{name: "imported local_topic state allows retention.ms when config omits local_topic", localTopic: cty.NullVal(cty.Bool), plannedLocalTopic: true, configKey: "retention.ms", configValue: "3600000"},
		{name: "local_topic true allows retention.hours at plan", localTopic: cty.True, configKey: "retention.hours", configValue: "72"},
		{name: "local_topic unset allows retention.hours", localTopic: cty.NullVal(cty.Bool), configKey: "retention.hours", configValue: "72"},
		{name: "unknown local_topic defers retention.hours check", localTopic: cty.UnknownVal(cty.Bool), configKey: "retention.hours", configValue: "72"},
		{name: "retention.hours out of range", localTopic: cty.False, configKey: "retention.hours", configValue: "1", wantErr: "must be an integer between 24 and 8760"},
		{name: "max.message.bytes out of range", localTopic: cty.True, configKey: "max.message.bytes", configValue: "100", wantErr: "must be an integer between 1048576 and 10485760"},
		{name: "message.timestamp.type invalid", localTopic: cty.True, configKey: "message.timestamp.type", configValue: "bad", wantErr: "must be CreateTime or LogAppendTime"},
		{name: "min.insync.replicas is managed by min_insync_replicas", localTopic: cty.True, configKey: "min.insync.replicas", configValue: "1", wantErr: `managed by the "min_insync_replicas" argument`},
		{name: "replication-factor is managed by replication_factor", localTopic: cty.True, configKey: "replication-factor", configValue: "3", wantErr: `managed by the "replication_factor" argument`},
		{name: "unsupported single key is rejected", localTopic: cty.True, configKey: "unexpected.key", configValue: "1", wantErr: "not a supported single-key setting"},
		{name: "message.timestamp.difference.max.ms is accepted", localTopic: cty.True, configKey: "message.timestamp.difference.max.ms", configValue: "1000"},
		{name: "message.timestamp.difference.max.ms rejects negative", localTopic: cty.True, configKey: "message.timestamp.difference.max.ms", configValue: "-1", wantErr: "must be an integer between 1 and 9223372036854775807"},
		{name: "message.timestamp.difference.max.ms rejects zero", localTopic: cty.True, configKey: "message.timestamp.difference.max.ms", configValue: "0", wantErr: "must be an integer between 1 and 9223372036854775807"},
		{name: "message.timestamp.difference.max.ms rejects decimal", localTopic: cty.True, configKey: "message.timestamp.difference.max.ms", configValue: "1.5", wantErr: "must be an integer between 1 and 9223372036854775807"},
		{name: "message.timestamp.difference.max.ms rejects text", localTopic: cty.True, configKey: "message.timestamp.difference.max.ms", configValue: "abc", wantErr: "must be an integer between 1 and 9223372036854775807"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			rawConfig := cty.ObjectVal(map[string]cty.Value{
				"config":      cty.StringVal(testCase.configKey),
				"value":       cty.StringVal(testCase.configValue),
				"local_topic": testCase.localTopic,
			})
			err := validateTopicConfigValue(rawConfig, testCase.plannedLocalTopic)
			if testCase.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("expected error containing %q, got %v", testCase.wantErr, err)
			}
		})
	}
}

func TestUnitAlikafkaTopicConfigInstanceValidation(t *testing.T) {
	testCases := []struct {
		name         string
		instanceType string
		configKey    string
		localTopic   bool
		wantErr      string
	}{
		{name: "reserved local topic allows retention.ms", instanceType: "alikafka", configKey: "retention.ms", localTopic: true},
		{name: "reserved cloud topic rejects retention.hours", instanceType: "alikafka", configKey: "retention.hours", localTopic: false, wantErr: "available only for a serverless instance"},
		{name: "reserved local topic rejects retention.hours", instanceType: "alikafka", configKey: "retention.hours", localTopic: true, wantErr: "available only for a serverless instance"},
		{name: "reserved cloud topic rejects retention.ms", instanceType: "alikafka", configKey: "retention.ms", localTopic: false, wantErr: "available only for a topic that uses Local storage"},
		{name: "serverless allows retention.hours", instanceType: "alikafka_serverless", configKey: "retention.hours", localTopic: false},
		{name: "serverless rejects retention.ms", instanceType: "alikafka_serverless", configKey: "retention.ms", localTopic: true, wantErr: "available only for a topic that uses Local storage"},
		{name: "confluent rejects retention.ms", instanceType: "alikafka_confluent", configKey: "retention.ms", localTopic: true, wantErr: "is not supported on a confluent instance"},
		{name: "confluent rejects retention.hours", instanceType: "alikafka_confluent", configKey: "retention.hours", localTopic: false, wantErr: "is not supported on a confluent instance"},
		{name: "confluent rejects max.message.bytes", instanceType: "alikafka_confluent", configKey: "max.message.bytes", localTopic: true, wantErr: "is not supported on a confluent instance"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := validateTopicConfigForInstanceType(testCase.instanceType, testCase.configKey, testCase.localTopic)
			if testCase.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("expected error containing %q, got %v", testCase.wantErr, err)
			}
		})
	}
}

func TestUnitAlikafkaTopicWriteRetryPolicy(t *testing.T) {
	policy := alikafkaTopicWritePolicy()
	if policy.MaxThrottlingRetries != helper.RetryUnlimited {
		t.Fatalf("throttling retries = %d, want unlimited", policy.MaxThrottlingRetries)
	}
	if policy.MaxTransientInfraRetries != 3 {
		t.Fatalf("transient infra retries = %d, want 3", policy.MaxTransientInfraRetries)
	}
	if policy.MaxServer5xxRetries != 1 {
		t.Fatalf("structured 5xx retries = %d, want 1", policy.MaxServer5xxRetries)
	}
	if policy.ExtraRetryable != nil {
		t.Fatal("write policy must not classify extra error classes for every call")
	}
	nonIdempotent := alikafkaTopicNonIdempotentWritePolicy()
	if nonIdempotent.MaxThrottlingRetries != helper.RetryUnlimited {
		t.Fatalf("non-idempotent throttling retries = %d, want unlimited", nonIdempotent.MaxThrottlingRetries)
	}
	if nonIdempotent.MaxTransientInfraRetries != 0 {
		t.Fatalf("non-idempotent transient infra retries = %d, want 0", nonIdempotent.MaxTransientInfraRetries)
	}
	if nonIdempotent.MaxServer5xxRetries != 0 {
		t.Fatalf("non-idempotent structured 5xx retries = %d, want 0", nonIdempotent.MaxServer5xxRetries)
	}
	transientCodes := []string{
		"ONS_SYSTEM_FLOW_CONTROL",
		"FlowControl",
		"ONS_SYSTEM_ERROR",
		"Topic.StatusNotRunning",
		"BIZ_INSTANCE_CANNOT_OPERATE",
		"Topic.RebalanceOperationForbidden",
	}
	writePolicy := policy.WithExtraCodes(transientCodes...)
	testCases := []struct {
		name string
		err  error
		want helper.RetryErrorClass
	}{
		{name: "message-class 5xx stays bounded 5xx", err: &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")}, want: helper.RetryClassServer5xx},
		{name: "structured 5xx", err: &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}, want: helper.RetryClassServer5xx},
		{name: "transport failure", err: fmt.Errorf("Post \"https://alikafka.cn-hangzhou.aliyuncs.com\": EOF"), want: helper.RetryClassTransientInfra},
		{name: "service unavailable", err: &tea.SDKError{Code: tea.String(helper.ServiceUnavailable), StatusCode: tea.Int(503)}, want: helper.RetryClassTransientInfra},
		{name: "throttling", err: &tea.SDKError{Code: tea.String("Throttling.User"), Message: tea.String("request throttled"), StatusCode: tea.Int(400)}, want: helper.RetryClassThrottling},
		{name: "unknown parameter error", err: &tea.SDKError{Code: tea.String("BIZ_FIELD_CHECK_INVALID"), StatusCode: tea.Int(400)}, want: helper.RetryClassNonRetryable},
	}
	for _, code := range transientCodes {
		testCases = append(testCases, struct {
			name string
			err  error
			want helper.RetryErrorClass
		}{name: "business transient " + code, err: &tea.SDKError{Code: tea.String(code), StatusCode: tea.Int(400)}, want: helper.RetryClassCustom})
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := helper.ClassifyRetryError(testCase.err, writePolicy.ExtraRetryable); got != testCase.want {
				t.Fatalf("classify %s = %s, want %s", testCase.name, got, testCase.want)
			}
		})
	}
}

type alikafkaTopicRecordedRequest struct {
	Action string
	Form   map[string]string
}

type alikafkaTopicRequestLog struct {
	mu       sync.Mutex
	requests []alikafkaTopicRecordedRequest
}

func (l *alikafkaTopicRequestLog) record(action string, form map[string]string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.requests = append(l.requests, alikafkaTopicRecordedRequest{Action: action, Form: form})
}

func (l *alikafkaTopicRequestLog) actions() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	actions := make([]string, 0, len(l.requests))
	for _, request := range l.requests {
		actions = append(actions, request.Action)
	}
	return actions
}

func (l *alikafkaTopicRequestLog) count(action string) int {
	count := 0
	for _, recorded := range l.actions() {
		if recorded == action {
			count++
		}
	}
	return count
}

func (l *alikafkaTopicRequestLog) first(action string) alikafkaTopicRecordedRequest {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, request := range l.requests {
		if request.Action == action {
			return request
		}
	}
	return alikafkaTopicRecordedRequest{}
}

func alikafkaTopicUnitTestClient(t *testing.T, server *httptest.Server) *tfclient.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"NO_PROXY", "no_proxy"} {
		value := "127.0.0.1,localhost"
		if current := os.Getenv(key); current != "" {
			value = current + "," + value
		}
		t.Setenv(key, value)
	}
	endpoints := new(sync.Map)
	endpoints.Store("alikafka", strings.TrimPrefix(server.URL, "http://"))
	aiClient, err := tfclient.NewClient(&clientconfig.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountId:            "1234567890123456",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return aiClient
}

func alikafkaTopicWriteMockResponse(t *testing.T, w http.ResponseWriter, status int, payload map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Errorf("encoding mock response: %v", err)
	}
}

func alikafkaTopicMockHandler(t *testing.T, log *alikafkaTopicRequestLog, deleted *atomic.Bool, failDelete bool) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		action := r.Form.Get("Action")
		form := make(map[string]string, len(r.Form))
		for key := range r.Form {
			form[key] = r.Form.Get(key)
		}
		log.record(action, form)
		switch action {
		case "GetInstanceList":
			alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{
				"Success": true,
				"InstanceList": map[string]interface{}{
					"InstanceVO": []interface{}{
						map[string]interface{}{"InstanceId": "instance-a", "PaidType": "1", "ServiceStatus": "5"},
					},
				},
			})
		case "CreateTopic":
			alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{"Success": true, "RequestId": "req-create"})
		case "GetTopicList":
			if deleted.Load() {
				alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{"Success": true, "TopicList": map[string]interface{}{"TopicVO": []interface{}{}}})
				return
			}
			alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{
				"Success": true,
				"TopicList": map[string]interface{}{
					"TopicVO": []interface{}{
						map[string]interface{}{
							"InstanceId":   "instance-a",
							"Topic":        "topic-a",
							"Status":       0,
							"LocalTopic":   true,
							"Remark":       "remark-a",
							"PartitionNum": 1,
							"RegionId":     "cn-hangzhou",
							"TopicConfig":  `{"retention.ms":"3600000"}`,
							"CreateTime":   1700000000,
						},
					},
				},
			})
		case "UpdateTopicConfig":
			alikafkaTopicWriteMockResponse(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "BIZ_FIELD_CHECK_INVALID", "Message": "invalid config value for retention.ms", "RequestId": "req-update"})
		case "DeleteTopic":
			if failDelete {
				alikafkaTopicWriteMockResponse(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "delete rejected by service", "RequestId": "req-delete"})
				return
			}
			deleted.Store(true)
			alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{"Success": true, "RequestId": "req-delete"})
		default:
			t.Errorf("unexpected action %q", action)
			http.Error(w, "unexpected action", http.StatusBadRequest)
		}
	}
}

func TestUnitAlikafkaTopicCreateTailFailureRollback(t *testing.T) {
	log := &alikafkaTopicRequestLog{}
	var deleted atomic.Bool
	server := httptest.NewServer(alikafkaTopicMockHandler(t, log, &deleted, false))
	defer server.Close()
	aiClient := alikafkaTopicUnitTestClient(t, server)
	d := schema.TestResourceDataRaw(t, ResourceTopic().Schema, map[string]interface{}{
		"instance_id":         "instance-a",
		"topic":               "topic-a",
		"remark":              "remark-a",
		"local_topic":         true,
		"replication_factor":  3,
		"min_insync_replicas": 1,
		"config":              "retention.ms",
		"value":               "3600000",
	})
	err := ResourceTopic().Create(d, aiClient)
	if err == nil {
		t.Fatal("expected the failed config request to fail the create")
	}
	if !strings.Contains(err.Error(), "BIZ_FIELD_CHECK_INVALID") || !strings.Contains(err.Error(), "invalid config value for retention.ms") {
		t.Fatalf("create error does not carry the config failure: %v", err)
	}
	if got := d.Id(); got != "" {
		t.Fatalf("resource id after rollback = %q, want empty so the resource is not left tainted", got)
	}
	wantOrder := []string{"GetInstanceList", "CreateTopic", "GetTopicList", "UpdateTopicConfig", "DeleteTopic", "GetTopicList"}
	if got := log.actions(); strings.Join(got, ",") != strings.Join(wantOrder, ",") {
		t.Fatalf("action order = %v, want %v", got, wantOrder)
	}
	if got := log.count("UpdateTopicConfig"); got != 1 {
		t.Fatalf("UpdateTopicConfig attempts = %d, want 1", got)
	}
	deleteRequest := log.first("DeleteTopic")
	if deleteRequest.Form["InstanceId"] != "instance-a" || deleteRequest.Form["Topic"] != "topic-a" {
		t.Fatalf("DeleteTopic identity = %v", deleteRequest.Form)
	}
}

func TestUnitAlikafkaTopicCreateRollbackFailureKeepsId(t *testing.T) {
	log := &alikafkaTopicRequestLog{}
	var deleted atomic.Bool
	server := httptest.NewServer(alikafkaTopicMockHandler(t, log, &deleted, true))
	defer server.Close()
	aiClient := alikafkaTopicUnitTestClient(t, server)
	d := schema.TestResourceDataRaw(t, ResourceTopic().Schema, map[string]interface{}{
		"instance_id":         "instance-a",
		"topic":               "topic-a",
		"remark":              "remark-a",
		"local_topic":         true,
		"replication_factor":  3,
		"min_insync_replicas": 1,
		"config":              "retention.ms",
		"value":               "3600000",
	})
	err := ResourceTopic().Create(d, aiClient)
	if err == nil {
		t.Fatal("expected the failed rollback to fail the create")
	}
	message := err.Error()
	for _, want := range []string{"BIZ_FIELD_CHECK_INVALID", "invalid config value for retention.ms", "delete rejected by service", "stays tainted"} {
		if !strings.Contains(message, want) {
			t.Fatalf("create error missing %q: %v", want, err)
		}
	}
	if got := d.Id(); got != "instance-a:topic-a" {
		t.Fatalf("resource id after failed rollback = %q, want the created topic id retained", got)
	}
	wantOrder := []string{"GetInstanceList", "CreateTopic", "GetTopicList", "UpdateTopicConfig", "DeleteTopic"}
	if got := log.actions(); strings.Join(got, ",") != strings.Join(wantOrder, ",") {
		t.Fatalf("action order = %v, want %v", got, wantOrder)
	}
	if got := log.count("DeleteTopic"); got != 1 {
		t.Fatalf("DeleteTopic attempts = %d, want 1", got)
	}
}

func TestUnitAlikafkaTopicCreateRejectsConfigBeforeCreate(t *testing.T) {
	log := &alikafkaTopicRequestLog{}
	var deleted atomic.Bool
	server := httptest.NewServer(alikafkaTopicMockHandler(t, log, &deleted, false))
	defer server.Close()
	aiClient := alikafkaTopicUnitTestClient(t, server)
	d := schema.TestResourceDataRaw(t, ResourceTopic().Schema, map[string]interface{}{
		"instance_id": "instance-a",
		"topic":       "topic-a",
		"remark":      "remark-a",
		"config":      "retention.hours",
		"value":       "72",
	})
	err := ResourceTopic().Create(d, aiClient)
	if err == nil || !strings.Contains(err.Error(), `config "retention.hours" is available only for a serverless instance`) {
		t.Fatalf("expected the pre-create instance family rejection, got %v", err)
	}
	if got := log.actions(); strings.Join(got, ",") != "GetInstanceList" {
		t.Fatalf("actions = %v, want only the pre-create instance read", got)
	}
	if got := d.Id(); got != "" {
		t.Fatalf("resource id = %q, want empty", got)
	}
}

func TestUnitAlikafkaTopicConfluentRejectsConfigBeforeWrite(t *testing.T) {
	instance := func(int) map[string]interface{} {
		return map[string]interface{}{"InstanceId": "instance-a", "PaidType": "4", "ServiceStatus": "5"}
	}
	t.Run("create", func(t *testing.T) {
		log := &alikafkaTopicRequestLog{}
		var deleted atomic.Bool
		server := httptest.NewServer(alikafkaTopicInstanceMockHandler(t, log, instance, nil, &deleted))
		defer server.Close()
		aiClient := alikafkaTopicUnitTestClient(t, server)
		d := schema.TestResourceDataRaw(t, ResourceTopic().Schema, map[string]interface{}{
			"instance_id": "instance-a",
			"topic":       "topic-a",
			"remark":      "remark-a",
			"local_topic": true,
			"config":      "retention.ms",
			"value":       "3600000",
		})
		err := ResourceTopic().Create(d, aiClient)
		if err == nil || !strings.Contains(err.Error(), `config "retention.ms" is not supported on a confluent instance`) {
			t.Fatalf("expected the confluent instance rejection, got %v", err)
		}
		if got := log.actions(); strings.Join(got, ",") != "GetInstanceList" {
			t.Fatalf("actions = %v, want only the pre-create instance read", got)
		}
		if got := d.Id(); got != "" {
			t.Fatalf("resource id = %q, want empty", got)
		}
	})
	t.Run("update", func(t *testing.T) {
		log := &alikafkaTopicRequestLog{}
		var deleted atomic.Bool
		server := httptest.NewServer(alikafkaTopicInstanceMockHandler(t, log, instance, nil, &deleted))
		defer server.Close()
		aiClient := alikafkaTopicUnitTestClient(t, server)
		prior := map[string]string{
			"instance_id":         "instance-a",
			"topic":               "topic-a",
			"remark":              "remark-a",
			"local_topic":         "true",
			"partition_num":       "1",
			"replication_factor":  "3",
			"min_insync_replicas": "1",
			"status":              "0",
			"region_id":           "cn-hangzhou",
			"create_time":         "1700000000",
			"config":              "retention.ms",
			"value":               "3600000",
			"tags.%":              "0",
		}
		diff := sdktf.NewInstanceDiff()
		diff.Attributes["value"] = &sdktf.ResourceAttrDiff{Old: "3600000", New: "10800000"}
		d, err := schema.InternalMap(ResourceTopic().Schema).Data(&sdktf.InstanceState{ID: "instance-a:topic-a", Attributes: prior}, diff)
		if err != nil {
			t.Fatalf("building update data: %v", err)
		}
		err = ResourceTopic().Update(d, aiClient)
		if err == nil || !strings.Contains(err.Error(), `config "retention.ms" is not supported on a confluent instance`) {
			t.Fatalf("expected the confluent instance rejection on update, got %v", err)
		}
		if got := log.count("GetInstanceList"); got != 1 {
			t.Fatalf("GetInstanceList attempts = %d, want 1", got)
		}
		if got := log.count("UpdateTopicConfig"); got != 0 {
			t.Fatalf("UpdateTopicConfig attempts = %d, want 0", got)
		}
	})
}

func TestUnitAlikafkaTopicCreateDeadlineStopsNormalStages(t *testing.T) {
	newData := func() *schema.ResourceData {
		return schema.TestResourceDataRaw(t, ResourceTopic().Schema, map[string]interface{}{
			"instance_id":         "instance-a",
			"topic":               "topic-a",
			"remark":              "remark-a",
			"local_topic":         true,
			"replication_factor":  3,
			"min_insync_replicas": 1,
			"config":              "retention.ms",
			"value":               "3600000",
		})
	}

	t.Run("expired budget issues no request", func(t *testing.T) {
		log := &alikafkaTopicRequestLog{}
		var deleted atomic.Bool
		server := httptest.NewServer(alikafkaTopicMockHandler(t, log, &deleted, false))
		defer server.Close()
		aiClient := alikafkaTopicUnitTestClient(t, server)
		d := newData()
		expiredCtx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancel()
		err := createTopicWithContext(expiredCtx, d, aiClient)
		if err == nil || !strings.Contains(err.Error(), "context deadline exceeded") {
			t.Fatalf("expected the expired Create budget to fail the pre-check, got %v", err)
		}
		if got := log.actions(); len(got) != 0 {
			t.Fatalf("actions with an expired Create budget = %v, want none", got)
		}
		if got := d.Id(); got != "" {
			t.Fatalf("resource id = %q, want empty", got)
		}
	})

	t.Run("deadline expiry during the status wait stops the tail write", func(t *testing.T) {
		log := &alikafkaTopicRequestLog{}
		var deleted atomic.Bool
		server := httptest.NewServer(alikafkaTopicMockHandler(t, log, &deleted, false))
		defer server.Close()
		aiClient := alikafkaTopicUnitTestClient(t, server)
		d := newData()
		opCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		err := createTopicWithContext(opCtx, d, aiClient)
		if err == nil {
			t.Fatal("expected the Create deadline to end the status wait")
		}
		if message := err.Error(); !strings.Contains(message, "context deadline exceeded") && !strings.Contains(message, "timeout while waiting for state") {
			t.Fatalf("status wait error does not report the expired Create budget: %v", err)
		}
		if got := log.count("CreateTopic"); got != 1 {
			t.Fatalf("CreateTopic attempts = %d, want 1", got)
		}
		if got := log.count("UpdateTopicConfig"); got != 0 {
			t.Fatalf("UpdateTopicConfig attempts after the deadline = %d, want 0", got)
		}
		if got := log.count("DeleteTopic"); got != 0 {
			t.Fatalf("DeleteTopic attempts = %d, want 0 because only the tail failure rolls back", got)
		}
	})
}

func TestUnitAlikafkaTopicCreateRecoveryBudget(t *testing.T) {
	t.Run("recovery keeps its own bounded budget when the create budget expired", func(t *testing.T) {
		log := &alikafkaTopicRequestLog{}
		var deleted atomic.Bool
		server := httptest.NewServer(alikafkaTopicMockHandler(t, log, &deleted, false))
		defer server.Close()
		aiClient := alikafkaTopicUnitTestClient(t, server)
		normalCtx, normalCancel := context.WithTimeout(context.Background(), time.Millisecond)
		defer normalCancel()
		<-normalCtx.Done()
		recoveryCtx, recoveryCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer recoveryCancel()
		if err := rollbackCreatedTopic(recoveryCtx, aiClient, "instance-a:topic-a"); err != nil {
			t.Fatalf("rollback with an independent recovery budget failed: %v", err)
		}
		if got := log.actions(); strings.Join(got, ",") != "DeleteTopic,GetTopicList" {
			t.Fatalf("recovery actions = %v, want DeleteTopic then the disappearance wait", got)
		}
	})

	t.Run("expired recovery budget stops the delete", func(t *testing.T) {
		log := &alikafkaTopicRequestLog{}
		var deleted atomic.Bool
		server := httptest.NewServer(alikafkaTopicMockHandler(t, log, &deleted, false))
		defer server.Close()
		aiClient := alikafkaTopicUnitTestClient(t, server)
		expiredCtx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancel()
		if err := rollbackCreatedTopic(expiredCtx, aiClient, "instance-a:topic-a"); err == nil {
			t.Fatal("expected the expired recovery budget to fail the rollback")
		}
		if got := log.actions(); len(got) != 0 {
			t.Fatalf("recovery actions with an expired budget = %v, want none", got)
		}
	})
}

func TestUnitAlikafkaTopicWritePolicyBoundsAttempts(t *testing.T) {
	testCases := []struct {
		name     string
		status   int
		code     string
		message  string
		attempts int
	}{
		{name: "message-class 5xx retries once", status: http.StatusInternalServerError, code: "InternalError", message: "backend failure", attempts: 2},
		{name: "transient infra retries three times", status: http.StatusServiceUnavailable, code: helper.ServiceUnavailable, message: "service unavailable", attempts: 4},
		{name: "non-retryable parameter error stops immediately", status: http.StatusBadRequest, code: "BIZ_FIELD_CHECK_INVALID", message: "invalid config value", attempts: 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var attempts int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&attempts, 1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(testCase.status)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": testCase.code, "Message": testCase.message, "RequestId": "req-bounded"})
			}))
			defer server.Close()
			aiClient := alikafkaTopicUnitTestClient(t, server)
			policy := alikafkaTopicWritePolicy()
			policy.InitialBackoff = time.Millisecond
			policy.BackoffStep = time.Millisecond
			policy.MaxBackoff = time.Millisecond
			_, err := helper.RetryWithPolicy(context.Background(), 5*time.Second, policy.WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL", "FlowControl", "ONS_SYSTEM_ERROR", "Topic.StatusNotRunning", "BIZ_INSTANCE_CANNOT_OPERATE", "Topic.RebalanceOperationForbidden"), func() (map[string]interface{}, error) {
				return aiClient.RpcPostWithContext(context.Background(), "alikafka", "2019-09-16", "UpdateTopicConfig", nil, map[string]interface{}{
					"InstanceId": "instance-a",
					"Topic":      "topic-a",
					"RegionId":   "cn-hangzhou",
					"Config":     "retention.ms",
					"Value":      "3600000",
				})
			})
			if err == nil {
				t.Fatal("expected the mock failure to be returned")
			}
			if got := int(atomic.LoadInt32(&attempts)); got != testCase.attempts {
				t.Fatalf("attempts = %d, want %d", got, testCase.attempts)
			}
		})
	}
}

func TestUnitAlikafkaTopicNonIdempotentWriteBoundsAttempts(t *testing.T) {
	testCases := []struct {
		name        string
		status      int
		code        string
		message     string
		attempts    int
		expectError bool
	}{
		{name: "message-class 5xx stops immediately", status: http.StatusInternalServerError, code: "InternalError", message: "backend failure", attempts: 1, expectError: true},
		{name: "transient infra stops immediately", status: http.StatusServiceUnavailable, code: helper.ServiceUnavailable, message: "service unavailable", attempts: 1, expectError: true},
		{name: "transient business code still retries", status: http.StatusBadRequest, code: "FlowControl", message: "request throttled", attempts: 2},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var attempts int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attempt := atomic.AddInt32(&attempts, 1)
				w.Header().Set("Content-Type", "application/json")
				if !testCase.expectError && attempt > 1 {
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true, "RequestId": "req-ok"})
					return
				}
				w.WriteHeader(testCase.status)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": testCase.code, "Message": testCase.message, "RequestId": "req-bounded"})
			}))
			defer server.Close()
			aiClient := alikafkaTopicUnitTestClient(t, server)
			policy := alikafkaTopicNonIdempotentWritePolicy()
			policy.InitialBackoff = time.Millisecond
			policy.BackoffStep = time.Millisecond
			policy.MaxBackoff = time.Millisecond
			_, err := helper.RetryWithPolicy(context.Background(), 5*time.Second, policy.WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL", "FlowControl", "ONS_SYSTEM_ERROR", "Topic.StatusNotRunning", "BIZ_INSTANCE_CANNOT_OPERATE", "Topic.RebalanceOperationForbidden"), func() (map[string]interface{}, error) {
				return aiClient.RpcPostWithContext(context.Background(), "alikafka", "2019-09-16", "CreateTopic", nil, map[string]interface{}{
					"InstanceId": "instance-a",
					"Topic":      "topic-a",
					"RegionId":   "cn-hangzhou",
				})
			})
			if testCase.expectError && err == nil {
				t.Fatal("expected the mock failure to be returned")
			}
			if !testCase.expectError && err != nil {
				t.Fatalf("expected the transient code retry to succeed, got %v", err)
			}
			if got := int(atomic.LoadInt32(&attempts)); got != testCase.attempts {
				t.Fatalf("attempts = %d, want %d", got, testCase.attempts)
			}
		})
	}
}

func alikafkaTopicTransientMockHandler(t *testing.T, log *alikafkaTopicRequestLog, transient map[string]string, deleted *atomic.Bool) http.HandlerFunc {
	t.Helper()
	var mu sync.Mutex
	attempts := map[string]int{}
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		action := r.Form.Get("Action")
		form := make(map[string]string, len(r.Form))
		for key := range r.Form {
			form[key] = r.Form.Get(key)
		}
		log.record(action, form)
		mu.Lock()
		attempts[action]++
		attempt := attempts[action]
		mu.Unlock()
		if code, ok := transient[action]; ok && attempt == 1 {
			alikafkaTopicWriteMockResponse(t, w, http.StatusBadRequest, map[string]interface{}{"Code": code, "Message": "transient service conflict", "RequestId": "req-transient"})
			return
		}
		switch action {
		case "GetInstanceList":
			alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{
				"Success": true,
				"InstanceList": map[string]interface{}{
					"InstanceVO": []interface{}{
						map[string]interface{}{"InstanceId": "instance-a", "PaidType": "1", "ServiceStatus": "5"},
					},
				},
			})
		case "CreateTopic", "ModifyTopicRemark", "UpdateTopicConfig", "ModifyPartitionNum", "TagResources", "UntagResources":
			alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{"Success": true, "RequestId": "req-ok"})
		case "GetTopicList":
			if deleted.Load() {
				alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{"Success": true, "TopicList": map[string]interface{}{"TopicVO": []interface{}{}}})
				return
			}
			alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{
				"Success": true,
				"TopicList": map[string]interface{}{
					"TopicVO": []interface{}{
						map[string]interface{}{
							"InstanceId":   "instance-a",
							"Topic":        "topic-a",
							"Status":       0,
							"LocalTopic":   true,
							"Remark":       "remark-a",
							"PartitionNum": 1,
							"RegionId":     "cn-hangzhou",
							"TopicConfig":  `{"retention.ms":"3600000"}`,
							"CreateTime":   1700000000,
						},
					},
				},
			})
		case "DeleteTopic":
			deleted.Store(true)
			alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{"Success": true, "RequestId": "req-delete"})
		default:
			t.Errorf("unexpected action %q", action)
			http.Error(w, "unexpected action", http.StatusBadRequest)
		}
	}
}

func TestUnitAlikafkaTopicCreateRetriesTransientCodes(t *testing.T) {
	log := &alikafkaTopicRequestLog{}
	var deleted atomic.Bool
	transient := map[string]string{"GetInstanceList": "FlowControl", "CreateTopic": "Topic.RebalanceOperationForbidden"}
	server := httptest.NewServer(alikafkaTopicTransientMockHandler(t, log, transient, &deleted))
	defer server.Close()
	aiClient := alikafkaTopicUnitTestClient(t, server)
	d := schema.TestResourceDataRaw(t, ResourceTopic().Schema, map[string]interface{}{
		"instance_id":         "instance-a",
		"topic":               "topic-a",
		"remark":              "remark-a",
		"local_topic":         true,
		"replication_factor":  3,
		"min_insync_replicas": 1,
		"config":              "retention.ms",
		"value":               "3600000",
	})
	if err := ResourceTopic().Create(d, aiClient); err != nil {
		t.Fatalf("create failed although both transient codes must be retried: %v", err)
	}
	if got := log.count("GetInstanceList"); got != 2 {
		t.Fatalf("GetInstanceList attempts = %d, want 2 (transient FlowControl retried)", got)
	}
	if got := log.count("CreateTopic"); got != 2 {
		t.Fatalf("CreateTopic attempts = %d, want 2 (transient code retried)", got)
	}
	if got := d.Id(); got != "instance-a:topic-a" {
		t.Fatalf("resource id = %q, want instance-a:topic-a", got)
	}
}

func TestUnitAlikafkaTopicReadRetriesTransientCodes(t *testing.T) {
	log := &alikafkaTopicRequestLog{}
	var deleted atomic.Bool
	transient := map[string]string{"GetTopicList": "ONS_SYSTEM_ERROR"}
	server := httptest.NewServer(alikafkaTopicTransientMockHandler(t, log, transient, &deleted))
	defer server.Close()
	aiClient := alikafkaTopicUnitTestClient(t, server)
	d := schema.TestResourceDataRaw(t, ResourceTopic().Schema, map[string]interface{}{
		"instance_id": "instance-a",
		"topic":       "topic-a",
		"remark":      "remark-a",
	})
	d.SetId("instance-a:topic-a")
	if err := ResourceTopic().Read(d, aiClient); err != nil {
		t.Fatalf("read failed although the transient code must be retried: %v", err)
	}
	if got := log.count("GetTopicList"); got != 2 {
		t.Fatalf("GetTopicList attempts = %d, want 2 (transient ONS_SYSTEM_ERROR retried)", got)
	}
	if got := d.Get("topic"); got != "topic-a" {
		t.Fatalf("topic after read = %v, want topic-a", got)
	}
}

func TestUnitAlikafkaTopicUpdateRetriesTransientCodes(t *testing.T) {
	log := &alikafkaTopicRequestLog{}
	var deleted atomic.Bool
	transient := map[string]string{"ModifyTopicRemark": "ONS_SYSTEM_ERROR", "ModifyPartitionNum": "Instance.StatusNotRunning", "TagResources": "FlowControl"}
	server := httptest.NewServer(alikafkaTopicTransientMockHandler(t, log, transient, &deleted))
	defer server.Close()
	aiClient := alikafkaTopicUnitTestClient(t, server)

	prior := map[string]string{
		"instance_id":         "instance-a",
		"topic":               "topic-a",
		"remark":              "remark-a",
		"local_topic":         "true",
		"partition_num":       "1",
		"replication_factor":  "3",
		"min_insync_replicas": "1",
		"status":              "0",
		"region_id":           "cn-hangzhou",
		"create_time":         "1700000000",
		"tags.%":              "0",
	}
	diff := sdktf.NewInstanceDiff()
	diff.Attributes["remark"] = &sdktf.ResourceAttrDiff{Old: "remark-a", New: "remark-b"}
	diff.Attributes["partition_num"] = &sdktf.ResourceAttrDiff{Old: "1", New: "2"}
	diff.Attributes["tags.%"] = &sdktf.ResourceAttrDiff{Old: "0", New: "1"}
	diff.Attributes["tags.Created"] = &sdktf.ResourceAttrDiff{Old: "", New: "TF"}
	d, err := schema.InternalMap(ResourceTopic().Schema).Data(&sdktf.InstanceState{ID: "instance-a:topic-a", Attributes: prior}, diff)
	if err != nil {
		t.Fatalf("building update data: %v", err)
	}
	if err := ResourceTopic().Update(d, aiClient); err != nil {
		t.Fatalf("update failed although the transient codes must be retried: %v", err)
	}
	for _, action := range []string{"ModifyTopicRemark", "ModifyPartitionNum", "TagResources"} {
		if got := log.count(action); got != 2 {
			t.Fatalf("%s attempts = %d, want 2 (transient code retried)", action, got)
		}
	}
	if got := log.count("GetTopicList"); got != 1 {
		t.Fatalf("GetTopicList attempts = %d, want 1", got)
	}
}

func TestUnitAlikafkaTopicDeleteRetriesTransientCodes(t *testing.T) {
	log := &alikafkaTopicRequestLog{}
	var deleted atomic.Bool
	transient := map[string]string{"DeleteTopic": "Topic.StatusNotRunning", "GetTopicList": "AsyncTask.DeleteTopic"}
	server := httptest.NewServer(alikafkaTopicTransientMockHandler(t, log, transient, &deleted))
	defer server.Close()
	aiClient := alikafkaTopicUnitTestClient(t, server)
	d := schema.TestResourceDataRaw(t, ResourceTopic().Schema, map[string]interface{}{
		"instance_id": "instance-a",
		"topic":       "topic-a",
		"remark":      "remark-a",
	})
	d.SetId("instance-a:topic-a")
	if err := ResourceTopic().Delete(d, aiClient); err != nil {
		t.Fatalf("delete failed although the transient codes must be retried: %v", err)
	}
	if got := log.count("DeleteTopic"); got != 2 {
		t.Fatalf("DeleteTopic attempts = %d, want 2 (transient Topic.StatusNotRunning retried)", got)
	}
	if got := log.count("GetTopicList"); got != 2 {
		t.Fatalf("GetTopicList attempts = %d, want 2 (transient AsyncTask.DeleteTopic in the wait refresh retried)", got)
	}
}

func TestUnitAlikafkaTopicSchemaContract(t *testing.T) {
	schemaMap := ResourceTopic().Schema
	localTopic := schemaMap["local_topic"]
	if !localTopic.Optional || !localTopic.Computed || !localTopic.ForceNew {
		t.Fatalf("local_topic flags = optional:%v computed:%v forcenew:%v, want all true", localTopic.Optional, localTopic.Computed, localTopic.ForceNew)
	}
	for _, key := range []string{"replication_factor", "min_insync_replicas"} {
		field := schemaMap[key]
		if len(field.ConflictsWith) != 0 {
			t.Fatalf("%s ConflictsWith = %v, want none so the config generated on import stays valid", key, field.ConflictsWith)
		}
		if !field.Optional || !field.Computed || !field.ForceNew {
			t.Fatalf("%s flags = optional:%v computed:%v forcenew:%v, want all true", key, field.Optional, field.Computed, field.ForceNew)
		}
	}
}

func TestUnitAlikafkaTopicConfigsReplicaKeysConsistency(t *testing.T) {
	newConfig := func(configs string, replicationFactor, minInsyncReplicas cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			"configs":             cty.StringVal(configs),
			"replication_factor":  replicationFactor,
			"min_insync_replicas": minInsyncReplicas,
		})
	}
	testCases := []struct {
		name    string
		configs string
		rf      cty.Value
		mir     cty.Value
		wantErr string
	}{
		{name: "matching values are accepted", configs: `{"replication-factor":"3","min.insync.replicas":"1"}`, rf: cty.NumberIntVal(3), mir: cty.NumberIntVal(1)},
		{name: "matching numeric values are accepted", configs: `{"replication-factor":3,"min.insync.replicas":1}`, rf: cty.NumberIntVal(3), mir: cty.NumberIntVal(1)},
		{name: "configs without replica keys is accepted", configs: `{"retention.ms":"3600000"}`, rf: cty.NumberIntVal(3), mir: cty.NumberIntVal(1)},
		{name: "replication_factor mismatch is rejected", configs: `{"replication-factor":"2"}`, rf: cty.NumberIntVal(3), mir: cty.NullVal(cty.Number), wantErr: "replication_factor (3) conflicts with the replication-factor value (2) declared in configs"},
		{name: "min_insync_replicas mismatch is rejected", configs: `{"min.insync.replicas":"1"}`, rf: cty.NullVal(cty.Number), mir: cty.NumberIntVal(2), wantErr: "min_insync_replicas (2) conflicts with the min.insync.replicas value (1) declared in configs"},
		{name: "declared only in configs is accepted", configs: `{"replication-factor":"2","min.insync.replicas":"1"}`, rf: cty.NullVal(cty.Number), mir: cty.NullVal(cty.Number)},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateTopicConfigsReplicaKeys(newConfig(tc.configs, tc.rf, tc.mir))
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestUnitAlikafkaTopicInstanceStateClassification(t *testing.T) {
	testCases := []struct {
		name     string
		instance map[string]interface{}
		want     alikafkaInstanceState
	}{
		{name: "view status serving", instance: map[string]interface{}{"ViewInstanceStatusCode": "2"}, want: alikafkaInstanceStateReady},
		{name: "view status releasing", instance: map[string]interface{}{"ViewInstanceStatusCode": 23}, want: alikafkaInstanceStateInFlight},
		{name: "view status migrating", instance: map[string]interface{}{"ViewInstanceStatusCode": "8"}, want: alikafkaInstanceStateInFlight},
		{name: "view status released", instance: map[string]interface{}{"ViewInstanceStatusCode": "6"}, want: alikafkaInstanceStateTerminal},
		{name: "view status deploy failed", instance: map[string]interface{}{"ViewInstanceStatusCode": "101"}, want: alikafkaInstanceStateTerminal},
		{name: "service status serving fallback", instance: map[string]interface{}{"ServiceStatus": "5"}, want: alikafkaInstanceStateReady},
		{name: "service status changing fallback", instance: map[string]interface{}{"ServiceStatus": 11}, want: alikafkaInstanceStateInFlight},
		{name: "service status released fallback", instance: map[string]interface{}{"ServiceStatus": "10"}, want: alikafkaInstanceStateTerminal},
		{name: "service status expired fallback", instance: map[string]interface{}{"ServiceStatus": "15"}, want: alikafkaInstanceStateTerminal},
		{name: "unknown state", instance: map[string]interface{}{}, want: alikafkaInstanceStateUnknown},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := classifyAlikafkaInstanceState(testCase.instance); got != testCase.want {
				t.Fatalf("classify %s = %v, want %v", testCase.name, got, testCase.want)
			}
		})
	}
}

func TestUnitAlikafkaTopicAsyncDeleteBoundedRetries(t *testing.T) {
	retryable := alikafkaTopicStateDependentRetryable(context.Background(), nil, "instance-a")
	var decisions []bool
	for i := 0; i < alikafkaTopicDeleteInFlightRetryBudget+2; i++ {
		err := &tea.SDKError{Code: tea.String("AsyncTask.DeleteTopic"), StatusCode: tea.Int(400)}
		decisions = append(decisions, retryable(err))
	}
	for i := 0; i < alikafkaTopicDeleteInFlightRetryBudget; i++ {
		if !decisions[i] {
			t.Fatalf("decision[%d] = false, want true within the bounded in-flight budget", i)
		}
	}
	if decisions[alikafkaTopicDeleteInFlightRetryBudget] {
		t.Fatalf("decision[%d] = true, want false after the bounded budget %d", alikafkaTopicDeleteInFlightRetryBudget, alikafkaTopicDeleteInFlightRetryBudget)
	}
}

func alikafkaTopicInstanceMockHandler(t *testing.T, log *alikafkaTopicRequestLog, instance func(call int) map[string]interface{}, actionCodes map[string]string, deleted *atomic.Bool) http.HandlerFunc {
	t.Helper()
	var mu sync.Mutex
	counts := map[string]int{}
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		action := r.Form.Get("Action")
		form := make(map[string]string, len(r.Form))
		for key := range r.Form {
			form[key] = r.Form.Get(key)
		}
		log.record(action, form)
		mu.Lock()
		counts[action]++
		call := counts[action]
		mu.Unlock()
		if code, ok := actionCodes[action]; ok {
			alikafkaTopicWriteMockResponse(t, w, http.StatusBadRequest, map[string]interface{}{"Code": code, "Message": "mocked failure", "RequestId": "req-mock"})
			return
		}
		switch action {
		case "GetInstanceList":
			instanceVO := instance(call)
			items := []interface{}{}
			if instanceVO != nil {
				items = append(items, instanceVO)
			}
			alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{
				"Success":      true,
				"InstanceList": map[string]interface{}{"InstanceVO": items},
			})
		case "CreateTopic", "ModifyTopicRemark", "UpdateTopicConfig", "ModifyPartitionNum", "TagResources", "UntagResources":
			alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{"Success": true, "RequestId": "req-ok"})
		case "GetTopicList":
			if deleted.Load() {
				alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{"Success": true, "TopicList": map[string]interface{}{"TopicVO": []interface{}{}}})
				return
			}
			alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{
				"Success": true,
				"TopicList": map[string]interface{}{
					"TopicVO": []interface{}{
						map[string]interface{}{
							"InstanceId":   "instance-a",
							"Topic":        "topic-a",
							"Status":       0,
							"LocalTopic":   true,
							"Remark":       "remark-a",
							"PartitionNum": 1,
							"RegionId":     "cn-hangzhou",
							"TopicConfig":  `{"retention.ms":"3600000"}`,
							"CreateTime":   1700000000,
						},
					},
				},
			})
		case "DeleteTopic":
			deleted.Store(true)
			alikafkaTopicWriteMockResponse(t, w, http.StatusOK, map[string]interface{}{"Success": true, "RequestId": "req-delete"})
		default:
			t.Errorf("unexpected action %q", action)
			http.Error(w, "unexpected action", http.StatusBadRequest)
		}
	}
}

func TestUnitAlikafkaTopicStateDependentTerminalStopsRetries(t *testing.T) {
	t.Run("create stops on a released instance", func(t *testing.T) {
		log := &alikafkaTopicRequestLog{}
		var deleted atomic.Bool
		instance := func(int) map[string]interface{} {
			return map[string]interface{}{"InstanceId": "instance-a", "PaidType": "1", "ViewInstanceStatusCode": "6"}
		}
		server := httptest.NewServer(alikafkaTopicInstanceMockHandler(t, log, instance, map[string]string{"CreateTopic": "InstanceStatus.Released"}, &deleted))
		defer server.Close()
		aiClient := alikafkaTopicUnitTestClient(t, server)
		d := schema.TestResourceDataRaw(t, ResourceTopic().Schema, map[string]interface{}{
			"instance_id": "instance-a",
			"topic":       "topic-a",
			"remark":      "remark-a",
			"local_topic": true,
		})
		err := ResourceTopic().Create(d, aiClient)
		if err == nil || !strings.Contains(err.Error(), "InstanceStatus.Released") {
			t.Fatalf("expected the terminal instance code to be returned, got %v", err)
		}
		if got := log.count("CreateTopic"); got != 1 {
			t.Fatalf("CreateTopic attempts = %d, want 1 for a terminal instance", got)
		}
		if got := log.count("GetInstanceList"); got != 1 {
			t.Fatalf("GetInstanceList probe attempts = %d, want 1", got)
		}
	})

	t.Run("delete stops on a stopped instance", func(t *testing.T) {
		log := &alikafkaTopicRequestLog{}
		var deleted atomic.Bool
		instance := func(int) map[string]interface{} {
			return map[string]interface{}{"InstanceId": "instance-a", "PaidType": "1", "ServiceStatus": "10"}
		}
		server := httptest.NewServer(alikafkaTopicInstanceMockHandler(t, log, instance, map[string]string{"DeleteTopic": "Instance.StatusNotRunning"}, &deleted))
		defer server.Close()
		aiClient := alikafkaTopicUnitTestClient(t, server)
		d := schema.TestResourceDataRaw(t, ResourceTopic().Schema, map[string]interface{}{
			"instance_id": "instance-a",
			"topic":       "topic-a",
			"remark":      "remark-a",
		})
		d.SetId("instance-a:topic-a")
		err := ResourceTopic().Delete(d, aiClient)
		if err == nil || !strings.Contains(err.Error(), "Instance.StatusNotRunning") {
			t.Fatalf("expected the state-dependent delete error to be returned, got %v", err)
		}
		if got := log.count("DeleteTopic"); got != 1 {
			t.Fatalf("DeleteTopic attempts = %d, want 1 for a terminal instance", got)
		}
	})
}

func TestUnitAlikafkaTopicStateDependentInFlightRetries(t *testing.T) {
	log := &alikafkaTopicRequestLog{}
	var deleted atomic.Bool
	var attempts int32
	instance := func(int) map[string]interface{} {
		return map[string]interface{}{"InstanceId": "instance-a", "PaidType": "1", "ViewInstanceStatusCode": "23"}
	}
	inner := alikafkaTopicInstanceMockHandler(t, log, instance, nil, &deleted)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		if r.Form.Get("Action") == "CreateTopic" && atomic.AddInt32(&attempts, 1) == 1 {
			log.record("CreateTopic", map[string]string{})
			alikafkaTopicWriteMockResponse(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "InstanceStatus.Released", "Message": "instance is releasing", "RequestId": "req-inflight"})
			return
		}
		inner(w, r)
	}))
	defer server.Close()
	aiClient := alikafkaTopicUnitTestClient(t, server)
	d := schema.TestResourceDataRaw(t, ResourceTopic().Schema, map[string]interface{}{
		"instance_id": "instance-a",
		"topic":       "topic-a",
		"remark":      "remark-a",
		"local_topic": true,
	})
	if err := ResourceTopic().Create(d, aiClient); err != nil {
		t.Fatalf("create failed although the instance is in an in-flight state: %v", err)
	}
	if got := log.count("CreateTopic"); got != 2 {
		t.Fatalf("CreateTopic attempts = %d, want 2 for an in-flight instance", got)
	}
}

func TestUnitAlikafkaTopicCreatePrecheckInstanceState(t *testing.T) {
	newData := func() *schema.ResourceData {
		return schema.TestResourceDataRaw(t, ResourceTopic().Schema, map[string]interface{}{
			"instance_id": "instance-a",
			"topic":       "topic-a",
			"remark":      "remark-a",
			"local_topic": true,
			"config":      "retention.ms",
			"value":       "3600000",
		})
	}

	t.Run("terminal instance is reported by state and not as not found", func(t *testing.T) {
		log := &alikafkaTopicRequestLog{}
		var deleted atomic.Bool
		instance := func(int) map[string]interface{} {
			return map[string]interface{}{"InstanceId": "instance-a", "PaidType": "1", "ServiceStatus": "10"}
		}
		server := httptest.NewServer(alikafkaTopicInstanceMockHandler(t, log, instance, nil, &deleted))
		defer server.Close()
		aiClient := alikafkaTopicUnitTestClient(t, server)
		err := ResourceTopic().Create(newData(), aiClient)
		if err == nil {
			t.Fatal("expected the terminal instance to reject the pre-create check")
		}
		message := err.Error()
		if strings.Contains(message, "is not found") {
			t.Fatalf("terminal instance must not be reported as not found: %v", err)
		}
		if !strings.Contains(message, "not available") || !strings.Contains(message, "released") {
			t.Fatalf("unexpected terminal instance error: %v", err)
		}
		if got := log.count("GetInstanceList"); got != 1 {
			t.Fatalf("GetInstanceList attempts = %d, want 1", got)
		}
		if got := log.count("CreateTopic"); got != 0 {
			t.Fatalf("CreateTopic attempts = %d, want 0", got)
		}
	})

	t.Run("releasing instance is waited for until serving", func(t *testing.T) {
		log := &alikafkaTopicRequestLog{}
		var deleted atomic.Bool
		instance := func(call int) map[string]interface{} {
			if call == 1 {
				return map[string]interface{}{"InstanceId": "instance-a", "PaidType": "1", "ViewInstanceStatusCode": "23"}
			}
			return map[string]interface{}{"InstanceId": "instance-a", "PaidType": "1", "ViewInstanceStatusCode": "2"}
		}
		server := httptest.NewServer(alikafkaTopicInstanceMockHandler(t, log, instance, nil, &deleted))
		defer server.Close()
		aiClient := alikafkaTopicUnitTestClient(t, server)
		if err := ResourceTopic().Create(newData(), aiClient); err != nil {
			t.Fatalf("create failed although the instance becomes serving within the budget: %v", err)
		}
		if got := log.count("GetInstanceList"); got != 2 {
			t.Fatalf("GetInstanceList attempts = %d, want 2", got)
		}
		if got := log.count("CreateTopic"); got != 1 {
			t.Fatalf("CreateTopic attempts = %d, want 1", got)
		}
	})

	t.Run("missing instance is still reported as not found", func(t *testing.T) {
		log := &alikafkaTopicRequestLog{}
		var deleted atomic.Bool
		instance := func(int) map[string]interface{} { return nil }
		server := httptest.NewServer(alikafkaTopicInstanceMockHandler(t, log, instance, nil, &deleted))
		defer server.Close()
		aiClient := alikafkaTopicUnitTestClient(t, server)
		err := ResourceTopic().Create(newData(), aiClient)
		if err == nil || !strings.Contains(err.Error(), "is not found") {
			t.Fatalf("expected the malformed or missing instance to be reported as not found, got %v", err)
		}
		if got := log.count("GetInstanceList"); got != 1 {
			t.Fatalf("GetInstanceList attempts = %d, want 1", got)
		}
	})
}

func TestUnitAlikafkaTopicUpdateValidatesConfigAgainstInstanceType(t *testing.T) {
	log := &alikafkaTopicRequestLog{}
	var deleted atomic.Bool
	instance := func(int) map[string]interface{} {
		return map[string]interface{}{"InstanceId": "instance-a", "PaidType": "1", "ServiceStatus": "5"}
	}
	server := httptest.NewServer(alikafkaTopicInstanceMockHandler(t, log, instance, nil, &deleted))
	defer server.Close()
	aiClient := alikafkaTopicUnitTestClient(t, server)
	prior := map[string]string{
		"instance_id":         "instance-a",
		"topic":               "topic-a",
		"remark":              "remark-a",
		"local_topic":         "true",
		"partition_num":       "1",
		"replication_factor":  "3",
		"min_insync_replicas": "1",
		"status":              "0",
		"region_id":           "cn-hangzhou",
		"create_time":         "1700000000",
		"config":              "retention.ms",
		"value":               "3600000",
		"tags.%":              "0",
	}
	diff := sdktf.NewInstanceDiff()
	diff.Attributes["config"] = &sdktf.ResourceAttrDiff{Old: "retention.ms", New: "retention.hours"}
	diff.Attributes["value"] = &sdktf.ResourceAttrDiff{Old: "3600000", New: "72"}
	d, err := schema.InternalMap(ResourceTopic().Schema).Data(&sdktf.InstanceState{ID: "instance-a:topic-a", Attributes: prior}, diff)
	if err != nil {
		t.Fatalf("building update data: %v", err)
	}
	err = ResourceTopic().Update(d, aiClient)
	if err == nil || !strings.Contains(err.Error(), "available only for a serverless instance") {
		t.Fatalf("expected the update family check to reject retention.hours on a reserved instance, got %v", err)
	}
	if got := log.count("GetInstanceList"); got != 1 {
		t.Fatalf("GetInstanceList attempts = %d, want 1", got)
	}
	if got := log.count("UpdateTopicConfig"); got != 0 {
		t.Fatalf("UpdateTopicConfig attempts = %d, want 0", got)
	}
}
