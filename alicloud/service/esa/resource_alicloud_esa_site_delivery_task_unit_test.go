package esa

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func TestUnitEsaSiteDeliveryTaskKafkaBrokersOrderDiffSuppress(t *testing.T) {
	testCases := []struct {
		name     string
		old      string
		new      string
		expected bool
	}{
		{"ReorderOnly", "broker-a:9092,broker-b:9092,broker-a:9092", "broker-b:9092,broker-a:9092,broker-a:9092", true},
		{"MemberAdded", "broker-a:9092,broker-b:9092", "broker-a:9092,broker-b:9092,broker-c:9092", false},
		{"MemberRemoved", "broker-a:9092,broker-b:9092,broker-c:9092", "broker-a:9092,broker-b:9092", false},
		{"MemberReplaced", "broker-a:9092,broker-b:9092", "broker-a:9092,broker-c:9092", false},
		{"DuplicateCountChanged", "broker-a:9092,broker-a:9092,broker-b:9092", "broker-a:9092,broker-b:9092,broker-b:9092", false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			kafkaDelivery := resourceAliCloudEsaSiteDeliveryTask().Schema["kafka_delivery"]
			resourceUnderTest := &schema.Resource{Schema: map[string]*schema.Schema{"kafka_delivery": kafkaDelivery}}
			brokersSchema := kafkaDelivery.Elem.(*schema.Resource).Schema["brokers"]
			originalSuppressor := brokersSchema.DiffSuppressFunc
			var data *schema.ResourceData
			brokersSchema.DiffSuppressFunc = func(_, _, _ string, d *schema.ResourceData) bool {
				data = d
				return false
			}
			defer func() { brokersSchema.DiffSuppressFunc = originalSuppressor }()

			_, err := resourceUnderTest.Diff(
				context.Background(),
				testSiteDeliveryTaskKafkaBrokersState(tc.old),
				terraform.NewResourceConfigRaw(testSiteDeliveryTaskKafkaBrokersConfig(tc.new)),
				nil,
			)
			if err != nil {
				t.Fatalf("building ResourceData: %v", err)
			}
			if data == nil {
				t.Fatal("building ResourceData did not invoke the brokers diff suppressor")
			}
			if got := siteDeliveryTaskKafkaBrokersOrderDiffSuppress("kafka_delivery.0.brokers.0", tc.old, tc.new, data); got != tc.expected {
				t.Fatalf("case %s: suppressor = %v, want %v", tc.name, got, tc.expected)
			}
		})
	}
}

func testSiteDeliveryTaskKafkaBrokersState(value string) *terraform.InstanceState {
	members := strings.Split(value, ",")
	attributes := map[string]string{
		"kafka_delivery.#":           "1",
		"kafka_delivery.0.brokers.#": fmt.Sprintf("%d", len(members)),
	}
	for i, member := range members {
		attributes[fmt.Sprintf("kafka_delivery.0.brokers.%d", i)] = member
	}
	return &terraform.InstanceState{ID: "site-id:task-name", Attributes: attributes}
}

func testSiteDeliveryTaskKafkaBrokersConfig(value string) map[string]interface{} {
	members := strings.Split(value, ",")
	brokers := make([]interface{}, len(members))
	for i, member := range members {
		brokers[i] = member
	}
	return map[string]interface{}{
		"kafka_delivery": []interface{}{map[string]interface{}{"brokers": brokers}},
	}
}

const siteDeliveryTaskCoreRecoveryConfig = `
resource "alicloud_esa_site_delivery_task" "test" {
  site_id       = "123456"
  task_name     = "task"
  business_type = "dcdn_log_access_l1"
  data_center   = "global"
  delivery_type = "http"
  field_name    = "ClientRequestID,EdgeEndTimestamp"

  http_delivery {
    dest_url = "https://example.test/logs"
  }
}
`

type siteDeliveryTaskCoreRecoveryMock struct {
	taskExists           int32
	createCalls          int32
	listCalls            int32
	getCalls             int32
	updateCalls          int32
	deleteCalls          int32
	getTransientFailures int32
	getServerFailures    int32
	createStatus         int
	createSuccess        bool
	listTasks            []interface{}
	getError             bool
	getNotFound          bool
	listNotFound         bool
	getDeniedNotFound    bool
	listDeniedNotFound   bool
}

func (m *siteDeliveryTaskCoreRecoveryMock) handle(t *testing.T, w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		t.Errorf("parse RPC request: %v", err)
		return
	}
	status := http.StatusOK
	response := map[string]interface{}{"RequestId": "mock"}
	switch r.Form.Get("Action") {
	case "CreateSiteDeliveryTask":
		atomic.AddInt32(&m.createCalls, 1)
		if m.createSuccess {
			atomic.StoreInt32(&m.taskExists, 1)
			response = map[string]interface{}{
				"SiteId": "123456", "TaskName": "task", "DataCenter": "global", "RequestId": "mock-create",
			}
			break
		}
		status = m.createStatus
		if status == 0 {
			status = http.StatusBadRequest
		}
		response = map[string]interface{}{
			"Code":      "InternalError",
			"Message":   "An internal exception occurred, please try again later.",
			"RequestId": "mock-create",
		}
	case "ListSiteDeliveryTasks":
		atomic.AddInt32(&m.listCalls, 1)
		if m.listNotFound {
			status = http.StatusNotFound
			response = map[string]interface{}{"Code": "NotFound", "Message": "parent site not found", "RequestId": "mock-list-not-found"}
			break
		}
		if m.listDeniedNotFound {
			status = http.StatusForbidden
			response = map[string]interface{}{"Code": "Forbidden", "Message": "NotFound while resolving authorization", "RequestId": "mock-list-denied"}
			break
		}
		if m.listTasks != nil {
			response["Tasks"] = m.listTasks
			response["TotalCount"] = len(m.listTasks)
			break
		}
		if got := r.Form.Get("PageSize"); got != fmt.Sprint(helper.PageSizeLarge) {
			t.Errorf("List PageSize = %q, want %d", got, helper.PageSizeLarge)
		}
		tasks := make([]interface{}, 0, helper.PageSizeLarge)
		switch r.Form.Get("PageNumber") {
		case "1":
			for i := 0; i < helper.PageSizeLarge; i++ {
				tasks = append(tasks, map[string]interface{}{"TaskName": fmt.Sprintf("other-%03d", i)})
			}
		case "2":
			if atomic.LoadInt32(&m.taskExists) == 1 {
				tasks = append(tasks, map[string]interface{}{"SiteId": "123456", "TaskName": "task", "Status": "online"})
			}
		default:
			t.Errorf("unexpected List PageNumber = %q", r.Form.Get("PageNumber"))
		}
		response["Tasks"] = tasks
		response["TotalCount"] = len(tasks)
	case "GetSiteDeliveryTask":
		getCall := atomic.AddInt32(&m.getCalls, 1)
		if m.getNotFound {
			status = http.StatusNotFound
			response = map[string]interface{}{"Code": "NotFound", "Message": "parent site not found", "RequestId": "mock-get-not-found"}
			break
		}
		if m.getDeniedNotFound {
			status = http.StatusForbidden
			response = map[string]interface{}{"Code": "Forbidden", "Message": "NotFound while resolving authorization", "RequestId": "mock-get-denied"}
			break
		}
		if getCall <= atomic.LoadInt32(&m.getTransientFailures) {
			status = http.StatusBadRequest
			response = map[string]interface{}{
				"Code": "InternalError", "Message": "An internal exception occurred, please try again later.", "RequestId": "mock-get-transient",
			}
			break
		}
		if getCall <= atomic.LoadInt32(&m.getServerFailures) {
			status = http.StatusInternalServerError
			response = map[string]interface{}{
				"Code": "InternalError", "Message": "An internal exception occurred, please try again later.", "RequestId": "mock-get-server",
			}
			break
		}
		if m.getError || atomic.LoadInt32(&m.taskExists) != 1 {
			status = http.StatusBadRequest
			response = map[string]interface{}{"Code": "InternalError", "Message": "task not found", "RequestId": "mock-get"}
			break
		}
		response = map[string]interface{}{
			"SiteId":       "123456",
			"TaskName":     "task",
			"BusinessType": "dcdn_log_access_l1",
			"DataCenter":   "global",
			"DeliveryType": "http",
			"FieldList":    "ClientRequestID,EdgeEndTimestamp",
			"DiscardRate":  0,
			"Status":       "online",
			"SinkConfig":   map[string]interface{}{"DestUrl": "https://example.test/logs"},
			"RequestId":    "mock-get",
		}
	case "UpdateSiteDeliveryTask", "UpdateSiteDeliveryTaskStatus":
		atomic.AddInt32(&m.updateCalls, 1)
	case "DeleteSiteDeliveryTask":
		atomic.AddInt32(&m.deleteCalls, 1)
		atomic.StoreInt32(&m.taskExists, 0)
	default:
		t.Errorf("unexpected RPC action: %s", r.Form.Get("Action"))
		status = http.StatusBadRequest
		response = map[string]interface{}{"Code": "UnexpectedAction", "Message": "unexpected action", "RequestId": "mock-unexpected"}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		t.Errorf("write RPC response: %v", err)
	}
}

func siteDeliveryTaskCoreRecoveryClient(t *testing.T, mock *siteDeliveryTaskCoreRecoveryMock) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mock.handle(t, w, r)
	}))
	t.Cleanup(server.Close)
	staticCredential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("esa", strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	config := &config.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: staticCredential,
		RegionId: "cn-hangzhou", AccountType: "ResourceOwner", Protocol: "HTTP", SkipRegionValidation: true,
		Endpoints: endpoints, SignVersion: &sync.Map{}, ClientReadTimeout: 5000, ClientConnectTimeout: 5000,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestUnitAliCloudEsaSiteDeliveryTask(t *testing.T) {
	const siteId = "185447364102380"
	const taskName = "task"

	t.Run("SchemaProtectsSecretsAndCompatibility", func(t *testing.T) {
		resourceSchema := resourceAliCloudEsaSiteDeliveryTask().Schema
		assert.False(t, resourceSchema["business_type"].ForceNew)
		for _, path := range []struct {
			delivery string
			field    string
		}{
			{delivery: "http_delivery", field: "standard_auth_param.private_key"},
			{delivery: "kafka_delivery", field: "password"},
			{delivery: "s3_delivery", field: "secret_key"},
			{delivery: "s3_delivery", field: "access_key"},
		} {
			t.Run(path.delivery+"."+path.field, func(t *testing.T) {
				delivery := resourceSchema[path.delivery].Elem.(*schema.Resource)
				fieldPath := strings.Split(path.field, ".")
				for _, part := range fieldPath[:len(fieldPath)-1] {
					delivery = delivery.Schema[part].Elem.(*schema.Resource)
				}
				assert.True(t, delivery.Schema[fieldPath[len(fieldPath)-1]].Sensitive)
			})
		}
	})

	t.Run("SinkConfigRestoresDeliveryBlocks", func(t *testing.T) {
		resourceSchema := resourceAliCloudEsaSiteDeliveryTask().Schema
		cases := []struct {
			name         string
			deliveryType string
			sink         interface{}
			field        string
			expected     interface{}
		}{
			{
				name: "http", deliveryType: "http", field: "http_delivery",
				sink: map[string]interface{}{
					"DestUrl": "https://example.test/logs", "MaxRetry": 3,
					"HeaderParam":       map[string]interface{}{"x-source": map[string]interface{}{"StaticValue": "esa"}},
					"StandardAuthParam": map[string]interface{}{"UrlPath": "upload", "ExpiredTime": 300},
				},
				expected: []interface{}{map[string]interface{}{
					"compress": "", "log_body_suffix": "", "standard_auth_on": false, "log_body_prefix": "",
					"dest_url": "https://example.test/logs", "max_batch_size": 0, "max_retry": 3,
					"transform_timeout": 0, "max_batch_mb": 0,
					"header_param": map[string]interface{}{"x-source": "esa"}, "query_param": map[string]interface{}{},
					"standard_auth_param": []interface{}{map[string]interface{}{"private_key": "", "url_path": "upload", "expired_time": 300}},
				}},
			},
			{
				name: "kafka", deliveryType: "kafka", field: "kafka_delivery",
				sink: map[string]interface{}{"Topic": "logs", "Brokers": []interface{}{"broker:9092"}, "UserAuth": true},
				expected: []interface{}{map[string]interface{}{
					"compress": "", "user_name": "", "machanism_type": "", "brokers": []interface{}{"broker:9092"},
					"balancer": "", "topic": "logs", "user_auth": true, "password": "",
				}},
			},
			{
				name: "oss", deliveryType: "oss", field: "oss_delivery",
				sink: map[string]interface{}{"BucketName": "logs", "Region": "cn-hangzhou", "PrefixPath": "esa", "Aliuid": "123"},
				expected: []interface{}{map[string]interface{}{
					"bucket_name": "logs", "region": "cn-hangzhou", "prefix_path": "esa", "aliuid": "123",
				}},
			},
			{
				name: "s3", deliveryType: "aws3", field: "s3_delivery",
				sink: map[string]interface{}{"BucketPath": "logs", "Endpoint": "https://s3.example.test", "S3Cmpt": true},
				expected: []interface{}{map[string]interface{}{
					"secret_key": "", "endpoint": "https://s3.example.test", "vertify_type": "", "region": "",
					"bucket_path": "logs", "server_side_encryption": false, "access_key": "", "prefix_path": "", "s3_cmpt": true,
				}},
			},
			{
				name: "s3 compatible documented single-quoted string", deliveryType: "aws3cmpt", field: "s3_delivery",
				sink: `{'Region': 'cn-hangzhou', 'Endpoint': 'https://***.oss-cn-hangzhou.aliyuncs.com', 'BucketPath': 'hjy-test002/online-logs'}`,
				expected: []interface{}{map[string]interface{}{
					"secret_key": "", "endpoint": "https://***.oss-cn-hangzhou.aliyuncs.com", "vertify_type": "", "region": "cn-hangzhou",
					"bucket_path": "hjy-test002/online-logs", "server_side_encryption": false, "access_key": "", "prefix_path": "", "s3_cmpt": false,
				}},
			},
			{
				name: "sls live response JSON string", deliveryType: "sls", field: "sls_delivery",
				sink: `{"Project":"project","Endpoint":"cn-beijing.log.aliyuncs.com","Logstore":"store","Region":"cn-beijing","Aliuid":"123"}`,
				expected: []interface{}{map[string]interface{}{
					"sls_project": "project", "sls_region": "cn-beijing", "sls_log_store": "store",
				}},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				d := schema.TestResourceDataRaw(t, resourceSchema, map[string]interface{}{})
				err := siteDeliveryTaskReadDelivery(d, map[string]interface{}{"DeliveryType": tc.deliveryType, "SinkConfig": tc.sink})
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, d.Get(tc.field))
			})
		}
	})

	t.Run("SinkConfigPreservesConfiguredFieldsMissingFromResponse", func(t *testing.T) {
		cases := []struct {
			name         string
			deliveryType string
			field        string
			config       map[string]interface{}
			sink         map[string]interface{}
			expected     map[string]interface{}
		}{
			{
				name: "http zero placeholders and omitted values", deliveryType: "http", field: "http_delivery",
				config: map[string]interface{}{"http_delivery": []interface{}{map[string]interface{}{
					"dest_url": "http://old.example.test", "log_body_prefix": "old-prefix", "max_batch_size": 1000, "max_retry": 3,
					"header_param": map[string]interface{}{"x-auth": "configured-header"},
					"query_param":  map[string]interface{}{"auth_token": "configured-query"},
					"standard_auth_param": []interface{}{map[string]interface{}{
						"private_key": "configured-private-key", "url_path": "v1/log/upload", "expired_time": 300,
					}},
				}}},
				sink: map[string]interface{}{
					"DestUrl": "http://new.example.test", "LogBodyPrefix": "", "HeaderParam": map[string]interface{}{}, "MaxBatchSize": 0, "MaxRetry": 0,
					"StandardAuthParam": map[string]interface{}{"PrivateKey": "******", "ExpiredTime": 0},
				},
				expected: map[string]interface{}{
					"dest_url": "http://new.example.test", "log_body_prefix": "", "header_param": map[string]interface{}{},
					"query_param": map[string]interface{}{"auth_token": "configured-query"}, "max_batch_size": 0, "max_retry": 3,
					"standard_auth_param.0.private_key": "configured-private-key",
					"standard_auth_param.0.url_path":    "v1/log/upload", "standard_auth_param.0.expired_time": 300,
				},
			},
			{
				name: "http omitted header and explicit empty query", deliveryType: "http", field: "http_delivery",
				config: map[string]interface{}{"http_delivery": []interface{}{map[string]interface{}{
					"header_param": map[string]interface{}{"x-auth": "configured-header"},
					"query_param":  map[string]interface{}{"auth_token": "configured-query"},
				}}},
				sink: map[string]interface{}{"QueryParam": map[string]interface{}{}},
				expected: map[string]interface{}{
					"header_param": map[string]interface{}{"x-auth": "configured-header"}, "query_param": map[string]interface{}{},
				},
			},
			{
				name: "oss omitted aliuid", deliveryType: "oss", field: "oss_delivery",
				config: map[string]interface{}{"oss_delivery": []interface{}{map[string]interface{}{
					"bucket_name": "logs", "region": "cn-hongkong", "aliuid": "123",
				}}},
				sink:     map[string]interface{}{"BucketName": "logs", "Region": "cn-hongkong"},
				expected: map[string]interface{}{"aliuid": "123"},
			},
			{
				name: "kafka omitted authentication metadata", deliveryType: "kafka", field: "kafka_delivery",
				config: map[string]interface{}{"kafka_delivery": []interface{}{map[string]interface{}{
					"user_name": "kafkaadmin", "machanism_type": "plain", "topic": "access",
				}}},
				sink:     map[string]interface{}{"Topic": "access"},
				expected: map[string]interface{}{"user_name": "kafkaadmin", "machanism_type": "plain"},
			},
			{
				name: "kafka empty authentication metadata placeholders", deliveryType: "kafka", field: "kafka_delivery",
				config: map[string]interface{}{"kafka_delivery": []interface{}{map[string]interface{}{
					"user_name": "kafkaadmin", "machanism_type": "plain", "topic": "access",
				}}},
				sink:     map[string]interface{}{"UserName": "", "MachanismType": "", "Topic": "access"},
				expected: map[string]interface{}{"user_name": "kafkaadmin", "machanism_type": "plain"},
			},
			{
				name: "kafka nonempty authentication metadata remains authoritative", deliveryType: "kafka", field: "kafka_delivery",
				config: map[string]interface{}{"kafka_delivery": []interface{}{map[string]interface{}{
					"user_name": "old-user", "machanism_type": "plain", "topic": "access",
				}}},
				sink:     map[string]interface{}{"UserName": "new-user", "MachanismType": "sha512", "Topic": "access"},
				expected: map[string]interface{}{"user_name": "new-user", "machanism_type": "sha512"},
			},
			{
				name: "s3 omitted compatibility fields", deliveryType: "aws3", field: "s3_delivery",
				config: map[string]interface{}{"s3_delivery": []interface{}{map[string]interface{}{
					"endpoint": "https://old.example.test", "prefix_path": "logriver-test/log", "s3_cmpt": true,
				}}},
				sink:     map[string]interface{}{"Endpoint": "https://new.example.test", "Region": "us-east-2", "BucketPath": "openapi-test-esa/test"},
				expected: map[string]interface{}{"endpoint": "https://new.example.test", "prefix_path": "logriver-test/log", "s3_cmpt": true},
			},
			{
				name: "s3 explicit empty and false values remain authoritative", deliveryType: "aws3", field: "s3_delivery",
				config: map[string]interface{}{"s3_delivery": []interface{}{map[string]interface{}{
					"prefix_path": "logriver-test/log", "s3_cmpt": true,
				}}},
				sink:     map[string]interface{}{"PrefixPath": "", "S3Cmpt": false},
				expected: map[string]interface{}{"prefix_path": "", "s3_cmpt": false},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, tc.config)
				err := siteDeliveryTaskReadDelivery(d, map[string]interface{}{"DeliveryType": tc.deliveryType, "SinkConfig": tc.sink})
				assert.NoError(t, err)
				for path, expected := range tc.expected {
					assert.Equal(t, expected, d.Get(tc.field+".0."+path), path)
				}
			})
		}
	})

	t.Run("SinkConfigPreservesExistingSecrets", func(t *testing.T) {
		cases := []struct {
			name         string
			deliveryType string
			config       map[string]interface{}
			sink         map[string]interface{}
			field        string
			secrets      map[string]string
		}{
			{
				name: "http masked", deliveryType: "http", field: "http_delivery",
				config: map[string]interface{}{"http_delivery": []interface{}{map[string]interface{}{
					"standard_auth_param": []interface{}{map[string]interface{}{"private_key": "configured-private-key"}},
				}}},
				sink:    map[string]interface{}{"StandardAuthParam": map[string]interface{}{"PrivateKey": "******", "UrlPath": "upload"}},
				secrets: map[string]string{"standard_auth_param.0.private_key": "configured-private-key"},
			},
			{
				name: "http omitted", deliveryType: "http", field: "http_delivery",
				config: map[string]interface{}{"http_delivery": []interface{}{map[string]interface{}{
					"standard_auth_param": []interface{}{map[string]interface{}{"private_key": "configured-private-key"}},
				}}},
				sink:    map[string]interface{}{"StandardAuthParam": map[string]interface{}{"UrlPath": "upload"}},
				secrets: map[string]string{"standard_auth_param.0.private_key": "configured-private-key"},
			},
			{
				name: "kafka masked", deliveryType: "kafka", field: "kafka_delivery",
				config: map[string]interface{}{"kafka_delivery": []interface{}{map[string]interface{}{
					"password": "configured-password",
				}}},
				sink:    map[string]interface{}{"Password": "******", "Topic": "logs"},
				secrets: map[string]string{"password": "configured-password"},
			},
			{
				name: "kafka omitted", deliveryType: "kafka", field: "kafka_delivery",
				config: map[string]interface{}{"kafka_delivery": []interface{}{map[string]interface{}{
					"password": "configured-password",
				}}},
				sink:    map[string]interface{}{"Topic": "logs"},
				secrets: map[string]string{"password": "configured-password"},
			},
			{
				name: "s3 masked", deliveryType: "aws3", field: "s3_delivery",
				config: map[string]interface{}{"s3_delivery": []interface{}{map[string]interface{}{
					"secret_key": "configured-secret", "access_key": "configured-access",
				}}},
				sink:    map[string]interface{}{"SecretKey": "******", "AccessKey": "******", "BucketPath": "logs"},
				secrets: map[string]string{"secret_key": "configured-secret", "access_key": "configured-access"},
			},
			{
				name: "s3 omitted", deliveryType: "aws3", field: "s3_delivery",
				config: map[string]interface{}{"s3_delivery": []interface{}{map[string]interface{}{
					"secret_key": "configured-secret", "access_key": "configured-access",
				}}},
				sink:    map[string]interface{}{"BucketPath": "logs"},
				secrets: map[string]string{"secret_key": "configured-secret", "access_key": "configured-access"},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, tc.config)
				err := siteDeliveryTaskReadDelivery(d, map[string]interface{}{
					"DeliveryType": tc.deliveryType, "SinkConfig": tc.sink,
				})
				assert.NoError(t, err)
				for path, expected := range tc.secrets {
					assert.Equal(t, expected, d.Get(tc.field+".0."+path))
				}
			})
		}
	})

	t.Run("KafkaBrokerOrderSuppressionPreservesMemberChanges", func(t *testing.T) {
		oldBrokers := []interface{}{"broker-a:9092", "broker-b:9092", "broker-a:9092"}
		assert.True(t, siteDeliveryTaskKafkaBrokersEqualIgnoringOrder(
			oldBrokers,
			[]interface{}{"broker-b:9092", "broker-a:9092", "broker-a:9092"},
		))
		for _, changed := range [][]interface{}{
			{"broker-a:9092", "broker-b:9092"},
			{"broker-a:9092", "broker-b:9092", "broker-c:9092"},
			{"broker-a:9092", "broker-a:9092", "broker-a:9092"},
			{"broker-a:9092", "broker-b:9092", "broker-a:9092", "broker-c:9092"},
		} {
			assert.False(t, siteDeliveryTaskKafkaBrokersEqualIgnoringOrder(oldBrokers, changed))
		}
	})

	service := &EsaServiceV2{}
	taskPage := func(names ...string) map[string]interface{} {
		tasks := make([]interface{}, 0, len(names))
		for _, name := range names {
			tasks = append(tasks, map[string]interface{}{"TaskName": name})
		}
		return map[string]interface{}{"Tasks": tasks, "TotalCount": len(tasks)}
	}

	t.Run("ListPaginationFindsTargetOnLaterPage", func(t *testing.T) {
		var pages []int
		fetch := func(gotSiteId string, page int, _ time.Duration) (map[string]interface{}, error) {
			assert.Equal(t, siteId, gotSiteId)
			pages = append(pages, page)
			switch page {
			case 1:
				names := make([]string, 0, helper.PageSizeLarge)
				for i := 0; i < helper.PageSizeLarge; i++ {
					names = append(names, fmt.Sprintf("other-%d", i))
				}
				return taskPage(names...), nil
			case 2:
				return taskPage(taskName), nil
			}
			return taskPage(), nil
		}

		tasks, err := service.listSiteDeliveryTasks(siteId, fetch)
		assert.NoError(t, err)
		assert.Len(t, tasks, helper.PageSizeLarge+1)
		assert.Equal(t, []int{1, 2}, pages)
		assert.True(t, siteDeliveryTaskListed(tasks, taskName))
	})

	t.Run("ListPaginationReportsAbsenceAfterFullTraversal", func(t *testing.T) {
		var pages []int
		fetch := func(gotSiteId string, page int, _ time.Duration) (map[string]interface{}, error) {
			assert.Equal(t, siteId, gotSiteId)
			pages = append(pages, page)
			if page == 1 {
				names := make([]string, 0, helper.PageSizeLarge)
				for i := 0; i < helper.PageSizeLarge; i++ {
					names = append(names, fmt.Sprintf("other-%d", i))
				}
				return taskPage(names...), nil
			}
			return taskPage("other-on-last-page"), nil
		}

		tasks, err := service.listSiteDeliveryTasks(siteId, fetch)
		assert.NoError(t, err)
		assert.Equal(t, []int{1, 2}, pages, "every page must be requested until a short page ends the walk")
		assert.Len(t, tasks, helper.PageSizeLarge+1)
		assert.False(t, siteDeliveryTaskListed(tasks, taskName), "a completed full traversal without the task proves absence")
	})

	t.Run("ListFailureIsNotAbsence", func(t *testing.T) {
		fetch := func(string, int, time.Duration) (map[string]interface{}, error) {
			return nil, fmt.Errorf("code: 400, list denied")
		}
		tasks, err := service.listSiteDeliveryTasks(siteId, fetch)
		assert.Error(t, err)
		assert.Nil(t, tasks)
		assert.False(t, siteDeliveryTaskListed(tasks, taskName))
	})

	t.Run("ListExhaustedBudgetDoesNotStartAnotherPage", func(t *testing.T) {
		fetchCalls := 0
		fetch := func(string, int, time.Duration) (map[string]interface{}, error) {
			fetchCalls++
			return taskPage(taskName), nil
		}
		tasks, err := service.listSiteDeliveryTasks(siteId, fetch, func() time.Duration { return 0 })
		assert.ErrorContains(t, err, "timed out")
		assert.Nil(t, tasks)
		assert.Zero(t, fetchCalls)
	})

	t.Run("ListPagesShareDecreasingBudget", func(t *testing.T) {
		budgets := []time.Duration{2 * time.Minute, time.Minute, 0}
		budgetCalls := 0
		remaining := func() time.Duration {
			value := budgets[budgetCalls]
			budgetCalls++
			return value
		}
		var pages []int
		var timeouts []time.Duration
		fetch := func(_ string, page int, timeout time.Duration) (map[string]interface{}, error) {
			pages = append(pages, page)
			timeouts = append(timeouts, timeout)
			names := make([]string, 0, helper.PageSizeLarge)
			for i := 0; i < helper.PageSizeLarge; i++ {
				names = append(names, fmt.Sprintf("other-%d", i))
			}
			return taskPage(names...), nil
		}
		tasks, err := service.listSiteDeliveryTasks(siteId, fetch, remaining)
		assert.ErrorContains(t, err, "timed out")
		assert.Nil(t, tasks)
		assert.Equal(t, []int{1, 2}, pages)
		assert.Equal(t, []time.Duration{2 * time.Minute, time.Minute}, timeouts)
		assert.Equal(t, 3, budgetCalls)
	})

	t.Run("UpdateAndDeleteRejectExhaustedBudget", func(t *testing.T) {
		for _, operation := range []string{"Update", "Delete"} {
			for _, timeout := range []time.Duration{0, -time.Second} {
				t.Run(fmt.Sprintf("%s/%s", operation, timeout), func(t *testing.T) {
					writeCalls := 0
					err := siteDeliveryTaskWriteWithBudget(timeout, func() error {
						writeCalls++
						return nil
					})
					assert.ErrorContains(t, err, "timed out")
					assert.Zero(t, writeCalls)
				})
			}
		}
	})

	t.Run("StatusAndDescribeRejectExhaustedBudget", func(t *testing.T) {
		err := siteDeliveryTaskUpdateStatus(nil, "site:task", "offline", 0)
		assert.ErrorContains(t, err, "timed out")
		_, err = service.DescribeSiteDeliveryTaskWithTimeout("site:task", 0)
		assert.ErrorContains(t, err, "timed out")
	})

	t.Run("ListMalformedPageIsError", func(t *testing.T) {
		cases := []struct {
			name     string
			response map[string]interface{}
		}{
			{"missing Tasks field", map[string]interface{}{"TotalCount": 0}},
			{"Tasks is not an array", map[string]interface{}{"Tasks": "not-a-list"}},
			{"Tasks contains a non-object element", map[string]interface{}{"Tasks": []interface{}{"not-an-object"}}},
			{"TaskName is missing", map[string]interface{}{"Tasks": []interface{}{map[string]interface{}{"Status": "online"}}}},
			{"TaskName is empty", map[string]interface{}{"Tasks": []interface{}{map[string]interface{}{"TaskName": ""}}}},
			{"TaskName is not a string", map[string]interface{}{"Tasks": []interface{}{map[string]interface{}{"TaskName": float64(123)}}}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				fetch := func(string, int, time.Duration) (map[string]interface{}, error) { return tc.response, nil }
				tasks, err := service.listSiteDeliveryTasks(siteId, fetch)
				assert.Error(t, err)
				assert.Nil(t, tasks)
			})
		}
	})

	t.Run("ListLaterPageParseFailureIsError", func(t *testing.T) {
		fetch := func(_ string, page int, _ time.Duration) (map[string]interface{}, error) {
			if page == 1 {
				names := make([]string, 0, helper.PageSizeLarge)
				for i := 0; i < helper.PageSizeLarge; i++ {
					names = append(names, fmt.Sprintf("other-%d", i))
				}
				return taskPage(names...), nil
			}
			return map[string]interface{}{"TotalCount": 0}, nil
		}
		tasks, err := service.listSiteDeliveryTasks(siteId, fetch)
		assert.Error(t, err)
		assert.Nil(t, tasks)
	})

	t.Run("ListedMatchesExactTaskAndKeepsOtherTasks", func(t *testing.T) {
		fetch := func(string, int, time.Duration) (map[string]interface{}, error) {
			return taskPage("other-1", "other-2", taskName), nil
		}
		tasks, err := service.listSiteDeliveryTasks(siteId, fetch)
		assert.NoError(t, err)
		assert.True(t, siteDeliveryTaskListed(tasks, taskName))
		assert.True(t, siteDeliveryTaskListed(tasks, "other-1"))
		assert.False(t, siteDeliveryTaskListed(tasks, "absent"))
	})

	t.Run("DeleteConvergesOnlyWhenListProvesAbsence", func(t *testing.T) {
		listErr := fmt.Errorf("code: 400, list denied")
		cases := []struct {
			name     string
			after    bool
			afterErr error
			want     bool
		}{
			{"the task is gone after the failed delete", false, nil, true},
			{"the task is still listed", true, nil, false},
			{"the post-delete list failed", false, listErr, false},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				assert.Equal(t, tc.want, siteDeliveryTaskDeleteConverged(tc.after, tc.afterErr))
			})
		}
	})

	t.Run("OfflineTaskStillCountsAsExisting", func(t *testing.T) {
		fetch := func(string, int, time.Duration) (map[string]interface{}, error) {
			return map[string]interface{}{
				"Tasks": []interface{}{
					map[string]interface{}{"TaskName": taskName, "Status": "offline"},
				},
				"TotalCount": 1,
			}, nil
		}
		tasks, err := service.listSiteDeliveryTasks(siteId, fetch)
		assert.NoError(t, err)
		assert.True(t, siteDeliveryTaskListed(tasks, taskName))
	})

	t.Run("ListRetryGateRetriesInternalErrorOnly", func(t *testing.T) {
		sdkError := func(code, message string) *tea.SDKError {
			return &tea.SDKError{
				Code:       tea.String(code),
				Data:       tea.String(code),
				Message:    tea.String(message),
				StatusCode: tea.Int(400),
			}
		}
		transient := sdkError("InternalError", "code: 400, An internal exception occurred, please try again later.")
		assert.True(t, siteDeliveryTaskListRetryable(transient))
		wrapped := errs.WrapErrorf(transient, errs.DefaultErrorMsg, "id", "ListSiteDeliveryTasks", errs.AlibabaCloudSdkGoERROR)
		assert.True(t, siteDeliveryTaskListRetryable(wrapped))
		assert.False(t, siteDeliveryTaskListRetryable(sdkError("InternalError", "code: 400, Specified parameter SiteId is not valid.")))
		assert.False(t, siteDeliveryTaskListRetryable(sdkError("InvalidParameter", "code: 400, Specified parameter SiteId is not valid.")))
		serverErr := sdkError("InternalError", "code: 500, An internal exception occurred, please try again later.")
		serverErr.StatusCode = tea.Int(500)
		assert.False(t, siteDeliveryTaskListRetryable(serverErr))
		assert.Equal(t, helper.RetryClassServer5xx, helper.ClassifyRetryError(serverErr, siteDeliveryTaskListRetryable))
		plain := sdkError("InternalError", "code: 400, task not found")
		assert.False(t, siteDeliveryTaskListRetryable(plain))
		assert.Equal(t, helper.RetryClassServer5xx, helper.ClassifyRetryError(plain, siteDeliveryTaskListRetryable))
		assert.False(t, siteDeliveryTaskListRetryable(nil))
	})

	t.Run("WriteRetryGateRetriesInternalErrorOnly", func(t *testing.T) {
		sdkError := func(code, message string) *tea.SDKError {
			return &tea.SDKError{
				Code:       tea.String(code),
				Data:       tea.String(code),
				Message:    tea.String(message),
				StatusCode: tea.Int(400),
			}
		}
		assert.True(t, siteDeliveryTaskWriteRetryable(sdkError("InternalError", "code: 400, An internal exception occurred, please try again later.")))
		assert.False(t, siteDeliveryTaskWriteRetryable(sdkError("InternalError", "code: 400, Specified parameter TaskName is not valid.")))
		assert.False(t, siteDeliveryTaskWriteRetryable(sdkError("InvalidParameter", "code: 400, Specified parameter is not valid.")))
		serverErr := sdkError("InternalError", "code: 500, An internal exception occurred, please try again later.")
		serverErr.StatusCode = tea.Int(500)
		assert.False(t, siteDeliveryTaskWriteRetryable(serverErr))
		assert.Equal(t, helper.RetryClassServer5xx, helper.ClassifyRetryError(serverErr, siteDeliveryTaskWriteRetryable))
		plain := sdkError("InternalError", "code: 400, task not found")
		assert.False(t, siteDeliveryTaskWriteRetryable(plain))
		assert.Equal(t, helper.RetryClassServer5xx, helper.ClassifyRetryError(plain, siteDeliveryTaskWriteRetryable))
		assert.False(t, siteDeliveryTaskWriteRetryable(nil))
	})

	t.Run("StatusValidationRejectsUnknownValues", func(t *testing.T) {
		validate := resourceAliCloudEsaSiteDeliveryTask().Schema["status"].ValidateFunc
		for _, value := range []string{"online", "offline"} {
			_, validationErrors := validate(value, "status")
			assert.Empty(t, validationErrors)
		}
		for _, value := range []string{"invalid", "Online", ""} {
			_, validationErrors := validate(value, "status")
			assert.NotEmpty(t, validationErrors)
		}
	})

	t.Run("CreateUncertainResultFailsClosed", func(t *testing.T) {
		sdkError := func(code, message string, status int) error {
			return &tea.SDKError{
				Code:       tea.String(code),
				Data:       tea.String(code),
				Message:    tea.String(message),
				StatusCode: tea.Int(status),
			}
		}
		transientErr := sdkError("InternalError", "code: 400, An internal exception occurred, please try again later.", 400)
		conflictErr := sdkError("RealTimeLog.ProjectExistError", "code: 400, The real-time log delivery task name already exists.", 400)

		t.Run("TransientErrorKeepsRecoveryGuidanceWithoutClaimOrSetId", func(t *testing.T) {
			createCalls := 0
			setIdCalls := 0
			err := siteDeliveryTaskCreateWithApis(time.Minute, func() (map[string]interface{}, error) {
				createCalls++
				return nil, transientErr
			}, func(map[string]interface{}) {
				setIdCalls++
			})
			assert.ErrorIs(t, err, transientErr)
			assert.ErrorContains(t, err, "result is uncertain")
			assert.ErrorContains(t, err, "terraform import")
			assert.Equal(t, 1, createCalls)
			assert.Zero(t, setIdCalls)
		})

		t.Run("InitialNameConflictDoesNotReplayOrSetId", func(t *testing.T) {
			createCalls := 0
			setIdCalls := 0
			err := siteDeliveryTaskCreateWithApis(time.Minute, func() (map[string]interface{}, error) {
				createCalls++
				return nil, conflictErr
			}, func(map[string]interface{}) {
				setIdCalls++
			})
			assert.ErrorIs(t, err, conflictErr)
			assert.Equal(t, 1, createCalls)
			assert.Zero(t, setIdCalls)
		})

		t.Run("ExhaustedBudgetDoesNotStartCreateOrSetId", func(t *testing.T) {
			createCalls := 0
			setIdCalls := 0
			err := siteDeliveryTaskCreateWithApis(0, func() (map[string]interface{}, error) {
				createCalls++
				return map[string]interface{}{"SiteId": "123456", "TaskName": "task"}, nil
			}, func(map[string]interface{}) {
				setIdCalls++
			})
			assert.ErrorContains(t, err, "timed out")
			assert.Zero(t, createCalls)
			assert.Zero(t, setIdCalls)
		})

		t.Run("ServerErrorOrTimeoutDoesNotReplayOrSetId", func(t *testing.T) {
			for _, tc := range []struct {
				name string
				err  error
			}{
				{name: "ServerError", err: sdkError("InternalError", "code: 500, An internal exception occurred, please try again later.", 500)},
				{name: "Timeout", err: sdkError("Client.Timeout", "code: 500, Client.Timeout", 500)},
			} {
				t.Run(tc.name, func(t *testing.T) {
					createCalls := 0
					setIdCalls := 0
					err := siteDeliveryTaskCreateWithApis(time.Minute, func() (map[string]interface{}, error) {
						createCalls++
						return nil, tc.err
					}, func(map[string]interface{}) {
						setIdCalls++
					})
					assert.ErrorIs(t, err, tc.err)
					assert.ErrorContains(t, err, "result is uncertain")
					assert.ErrorContains(t, err, "terraform import")
					assert.Equal(t, 1, createCalls)
					assert.Zero(t, setIdCalls)
				})
			}
		})

		t.Run("ConfirmedSuccessSetsIdAfterSingleRequest", func(t *testing.T) {
			createCalls := 0
			setIdCalls := 0
			err := siteDeliveryTaskCreateWithApis(time.Minute, func() (map[string]interface{}, error) {
				createCalls++
				return map[string]interface{}{"SiteId": "123456", "TaskName": "task"}, nil
			}, func(response map[string]interface{}) {
				setIdCalls++
				assert.Equal(t, "123456", response["SiteId"])
				assert.Equal(t, "task", response["TaskName"])
			})
			assert.NoError(t, err)
			assert.Equal(t, 1, createCalls)
			assert.Equal(t, 1, setIdCalls)
		})
	})

	t.Run("GetTransientInternalErrorRetriesAndConverges", func(t *testing.T) {
		config := map[string]interface{}{
			"site_id": "123456", "task_name": "task", "business_type": "dcdn_log_access_l1",
			"data_center": "global", "delivery_type": "http", "field_name": "ClientRequestID,EdgeEndTimestamp",
			"discard_rate": "0.0", "status": "online",
			"http_delivery": []interface{}{map[string]interface{}{"dest_url": "https://example.test/logs"}},
		}

		t.Run("EstablishedRead", func(t *testing.T) {
			mock := &siteDeliveryTaskCoreRecoveryMock{taskExists: 1, getTransientFailures: 1}
			client := siteDeliveryTaskCoreRecoveryClient(t, mock)
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, config)
			d.SetId("123456:task")
			err := resourceAliCloudEsaSiteDeliveryTaskRead(d, client)
			assert.NoError(t, err)
			assert.Equal(t, "123456:task", d.Id())
			assert.Equal(t, int32(2), atomic.LoadInt32(&mock.getCalls))
			assert.Zero(t, atomic.LoadInt32(&mock.listCalls))
		})

		t.Run("CreateFinalRead", func(t *testing.T) {
			mock := &siteDeliveryTaskCoreRecoveryMock{createSuccess: true, getTransientFailures: 1}
			client := siteDeliveryTaskCoreRecoveryClient(t, mock)
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, config)
			err := resourceAliCloudEsaSiteDeliveryTaskCreate(d, client)
			assert.NoError(t, err)
			assert.Equal(t, "123456:task", d.Id())
			assert.Equal(t, int32(1), atomic.LoadInt32(&mock.createCalls))
			assert.Equal(t, int32(2), atomic.LoadInt32(&mock.getCalls))
			assert.Zero(t, atomic.LoadInt32(&mock.listCalls))
			assert.Zero(t, atomic.LoadInt32(&mock.updateCalls))
			assert.Zero(t, atomic.LoadInt32(&mock.deleteCalls))
		})

		t.Run("GetParentNotFoundRemovesStateWithoutList", func(t *testing.T) {
			mock := &siteDeliveryTaskCoreRecoveryMock{taskExists: 1, getNotFound: true}
			client := siteDeliveryTaskCoreRecoveryClient(t, mock)
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, config)
			d.SetId("123456:task")
			err := resourceAliCloudEsaSiteDeliveryTaskRead(d, client)
			assert.NoError(t, err)
			assert.Empty(t, d.Id())
			assert.Equal(t, int32(1), atomic.LoadInt32(&mock.getCalls))
			assert.Zero(t, atomic.LoadInt32(&mock.listCalls))
		})

		t.Run("ListParentNotFoundRemovesStateAfterGetFailure", func(t *testing.T) {
			mock := &siteDeliveryTaskCoreRecoveryMock{taskExists: 1, getError: true, listNotFound: true}
			client := siteDeliveryTaskCoreRecoveryClient(t, mock)
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, config)
			d.SetId("123456:task")
			err := resourceAliCloudEsaSiteDeliveryTaskRead(d, client)
			assert.NoError(t, err)
			assert.Empty(t, d.Id())
			// A plain 400 InternalError is classified server_5xx by the shared retry policy, so
			// the default read budget allows 2 retries: 3 Get attempts before the List probe.
			assert.Equal(t, int32(3), atomic.LoadInt32(&mock.getCalls))
			assert.Equal(t, int32(1), atomic.LoadInt32(&mock.listCalls))
		})

		t.Run("GetDeniedWithNotFoundTextKeepsState", func(t *testing.T) {
			mock := &siteDeliveryTaskCoreRecoveryMock{taskExists: 1, getDeniedNotFound: true}
			client := siteDeliveryTaskCoreRecoveryClient(t, mock)
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, config)
			d.SetId("123456:task")
			err := resourceAliCloudEsaSiteDeliveryTaskRead(d, client)
			assert.ErrorContains(t, err, "NotFound while resolving authorization")
			assert.Equal(t, "123456:task", d.Id())
			assert.Equal(t, int32(1), atomic.LoadInt32(&mock.getCalls))
			assert.Equal(t, int32(2), atomic.LoadInt32(&mock.listCalls))
		})

		t.Run("ListDeniedWithNotFoundTextKeepsState", func(t *testing.T) {
			mock := &siteDeliveryTaskCoreRecoveryMock{taskExists: 1, getError: true, listDeniedNotFound: true}
			client := siteDeliveryTaskCoreRecoveryClient(t, mock)
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, config)
			d.SetId("123456:task")
			err := resourceAliCloudEsaSiteDeliveryTaskRead(d, client)
			assert.ErrorContains(t, err, "NotFound while resolving authorization")
			assert.Equal(t, "123456:task", d.Id())
			// The plain 400 InternalError Get consumes the standard read server_5xx budget.
			assert.Equal(t, int32(3), atomic.LoadInt32(&mock.getCalls))
			assert.Equal(t, int32(1), atomic.LoadInt32(&mock.listCalls))
		})

		t.Run("PlainInternalErrorReplaysGetOnServer5xxBudgetThenUsesList", func(t *testing.T) {
			mock := &siteDeliveryTaskCoreRecoveryMock{getError: true}
			client := siteDeliveryTaskCoreRecoveryClient(t, mock)
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, config)
			d.SetId("123456:task")
			err := resourceAliCloudEsaSiteDeliveryTaskRead(d, client)
			assert.NoError(t, err)
			assert.Empty(t, d.Id())
			// A plain 400 InternalError is classified server_5xx by the shared retry policy, so the
			// Get phase replays twice within the default read budget before the List probe decides
			// absence (this replaces the old "no Get replay" expectation).
			assert.Equal(t, int32(3), atomic.LoadInt32(&mock.getCalls))
			assert.Equal(t, int32(2), atomic.LoadInt32(&mock.listCalls))
		})

		t.Run("TransientAbsenceUsesListAfterBoundedGetAttempts", func(t *testing.T) {
			mock := &siteDeliveryTaskCoreRecoveryMock{getTransientFailures: 10}
			client := siteDeliveryTaskCoreRecoveryClient(t, mock)
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, config)
			d.SetId("123456:task")
			err := resourceAliCloudEsaSiteDeliveryTaskRead(d, client)
			assert.NoError(t, err)
			assert.Empty(t, d.Id())
			// Two custom attempts (getAttempts < 2) followed by the standard read server_5xx
			// budget of 2 retries: 4 Get attempts before the List probe.
			assert.Equal(t, int32(4), atomic.LoadInt32(&mock.getCalls))
			assert.Equal(t, int32(2), atomic.LoadInt32(&mock.listCalls))
		})

		t.Run("ServerErrorsUseStandardReadBudgetBeforeList", func(t *testing.T) {
			t.Setenv("ALICLOUD_RETRY_MAX_5XX", "2")
			mock := &siteDeliveryTaskCoreRecoveryMock{getServerFailures: 10}
			client := siteDeliveryTaskCoreRecoveryClient(t, mock)
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, config)
			d.SetId("123456:task")
			err := resourceAliCloudEsaSiteDeliveryTaskRead(d, client)
			assert.NoError(t, err)
			assert.Empty(t, d.Id())
			assert.Equal(t, int32(3), atomic.LoadInt32(&mock.getCalls))
			assert.Equal(t, int32(2), atomic.LoadInt32(&mock.listCalls))
		})
	})

	t.Run("ListIdentityAnomaliesFailClosedThroughResourceReadAndDelete", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			task map[string]interface{}
		}{
			{name: "MissingTaskName", task: map[string]interface{}{"Status": "online"}},
			{name: "EmptyTaskName", task: map[string]interface{}{"TaskName": ""}},
			{name: "WronglyTypedTaskName", task: map[string]interface{}{"TaskName": float64(123)}},
		} {
			for _, operation := range []string{"Read", "Delete"} {
				t.Run(tc.name+"/"+operation, func(t *testing.T) {
					mock := &siteDeliveryTaskCoreRecoveryMock{
						taskExists: 1,
						getError:   true,
						listTasks:  []interface{}{tc.task},
					}
					client := siteDeliveryTaskCoreRecoveryClient(t, mock)
					d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, map[string]interface{}{})
					d.SetId("123456:task")

					var err error
					switch operation {
					case "Read":
						err = resourceAliCloudEsaSiteDeliveryTaskRead(d, client)
					case "Delete":
						err = resourceAliCloudEsaSiteDeliveryTaskDelete(d, client)
					}
					assert.ErrorContains(t, err, "TaskName")
					assert.Equal(t, "123456:task", d.Id(), "an anomalous List response must not clear state")
					assert.Zero(t, atomic.LoadInt32(&mock.deleteCalls), "an anomalous List response must not skip or perform cleanup as though absence were proven")
					assert.Zero(t, atomic.LoadInt32(&mock.updateCalls))
					assert.Equal(t, int32(1), atomic.LoadInt32(&mock.listCalls))
					if operation == "Read" {
						// The plain 400 InternalError Get consumes the standard read server_5xx budget.
						assert.Equal(t, int32(3), atomic.LoadInt32(&mock.getCalls))
					}
				})
			}
		}
	})

	t.Run("HttpHeaderParamSerializesStaticValue", func(t *testing.T) {
		got := siteDeliveryTaskHttpParamValues(map[string]interface{}{
			"x-auth": "test-header-value",
		})
		raw, err := json.Marshal(got)
		assert.NoError(t, err)
		assert.JSONEq(t, `{"x-auth":{"StaticValue":"test-header-value"}}`, string(raw))
	})

	t.Run("HttpQueryParamSerializesStaticValue", func(t *testing.T) {
		got := siteDeliveryTaskHttpParamValues(map[string]interface{}{
			"auth_token": "test-query-value",
		})
		raw, err := json.Marshal(got)
		assert.NoError(t, err)
		assert.JSONEq(t, `{"auth_token":{"StaticValue":"test-query-value"}}`, string(raw))
	})

	t.Run("DeleteSequence", func(t *testing.T) {
		repeatDelete406 := fmt.Errorf("code: 406, get project error")
		listErr := fmt.Errorf("code: 400, list denied")

		t.Run("RepeatDelete406ConvergesWhenListsProveAbsence", func(t *testing.T) {
			probes := 0
			exists := func(gotSiteId, gotTaskName string) (bool, error) {
				assert.Equal(t, siteId, gotSiteId)
				assert.Equal(t, taskName, gotTaskName)
				probes++
				return probes == 1, nil
			}
			err := siteDeliveryTaskDeleteWithApis("id", siteId, taskName, exists, func() error {
				return repeatDelete406
			})
			assert.NoError(t, err)
			assert.Equal(t, 2, probes)
		})

		t.Run("RepeatDelete406AndPostListFailureAreBothKept", func(t *testing.T) {
			probes := 0
			exists := func(string, string) (bool, error) {
				probes++
				if probes == 1 {
					return true, nil
				}
				return false, listErr
			}
			err := siteDeliveryTaskDeleteWithApis("id", siteId, taskName, exists, func() error {
				return repeatDelete406
			})
			assert.ErrorIs(t, err, repeatDelete406, "the delete error must stay observable")
			assert.Contains(t, err.Error(), "list denied", "the post-delete List error must not be dropped")
		})

		t.Run("DeleteErrorIsKeptWhenTaskIsStillListed", func(t *testing.T) {
			exists := func(string, string) (bool, error) { return true, nil }
			deleteErr := fmt.Errorf("code: 500, backend failure")
			err := siteDeliveryTaskDeleteWithApis("id", siteId, taskName, exists, func() error {
				return deleteErr
			})
			assert.ErrorIs(t, err, deleteErr)
		})

		t.Run("AbsentTaskSkipsDelete", func(t *testing.T) {
			called := false
			err := siteDeliveryTaskDeleteWithApis("id", siteId, taskName,
				func(string, string) (bool, error) { return false, nil },
				func() error { called = true; return nil })
			assert.NoError(t, err)
			assert.False(t, called)
		})

		t.Run("PreListFailureIsReturnedAndSkipsDelete", func(t *testing.T) {
			removed := false
			err := siteDeliveryTaskDeleteWithApis("id", siteId, taskName,
				func(string, string) (bool, error) { return false, listErr },
				func() error { removed = true; return nil })
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "list denied")
			assert.False(t, removed, "a failed pre-delete List must not delete, even when remove would succeed")
		})

		t.Run("PreListParentNotFoundSkipsResourceDelete", func(t *testing.T) {
			mock := &siteDeliveryTaskCoreRecoveryMock{taskExists: 1, listNotFound: true}
			client := siteDeliveryTaskCoreRecoveryClient(t, mock)
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, map[string]interface{}{})
			d.SetId("123456:task")
			err := resourceAliCloudEsaSiteDeliveryTaskDelete(d, client)
			assert.NoError(t, err)
			assert.Equal(t, int32(1), atomic.LoadInt32(&mock.listCalls))
			assert.Zero(t, atomic.LoadInt32(&mock.deleteCalls))
		})

		t.Run("PreListDeniedWithNotFoundTextSkipsDeleteAndReturnsError", func(t *testing.T) {
			mock := &siteDeliveryTaskCoreRecoveryMock{taskExists: 1, listDeniedNotFound: true}
			client := siteDeliveryTaskCoreRecoveryClient(t, mock)
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaSiteDeliveryTask().Schema, map[string]interface{}{})
			d.SetId("123456:task")
			err := resourceAliCloudEsaSiteDeliveryTaskDelete(d, client)
			assert.ErrorContains(t, err, "NotFound while resolving authorization")
			assert.Equal(t, "123456:task", d.Id())
			assert.Equal(t, int32(1), atomic.LoadInt32(&mock.listCalls))
			assert.Zero(t, atomic.LoadInt32(&mock.deleteCalls))
		})

		t.Run("PostDeleteParentNotFoundConverges", func(t *testing.T) {
			probes := 0
			err := siteDeliveryTaskDeleteWithApis("id", siteId, taskName, func(string, string) (bool, error) {
				probes++
				if probes == 1 {
					return true, nil
				}
				notFound := &tea.SDKError{StatusCode: tea.Int(http.StatusNotFound), Code: tea.String("NotFound"), Message: tea.String("parent site not found")}
				return false, errs.WrapErrorf(notFound, errs.DefaultErrorMsg, "id", "ListSiteDeliveryTasks", errs.AlibabaCloudSdkGoERROR)
			}, func() error {
				return repeatDelete406
			})
			assert.NoError(t, err)
			assert.Equal(t, 2, probes)
		})

		t.Run("PostDeleteDeniedWithNotFoundTextKeepsBothErrors", func(t *testing.T) {
			probes := 0
			err := siteDeliveryTaskDeleteWithApis("id", siteId, taskName, func(string, string) (bool, error) {
				probes++
				if probes == 1 {
					return true, nil
				}
				denied := &tea.SDKError{StatusCode: tea.Int(http.StatusForbidden), Code: tea.String("Forbidden"), Message: tea.String("NotFound while resolving authorization")}
				return false, errs.WrapErrorf(denied, errs.DefaultErrorMsg, "id", "ListSiteDeliveryTasks", errs.AlibabaCloudSdkGoERROR)
			}, func() error {
				return repeatDelete406
			})
			assert.ErrorIs(t, err, repeatDelete406)
			assert.ErrorContains(t, err, "NotFound while resolving authorization")
			assert.Equal(t, 2, probes)
		})

		t.Run("ResourceDeleteWrapKeepsBothErrors", func(t *testing.T) {
			probes := 0
			err := siteDeliveryTaskDeleteWithApis("id", siteId, taskName, func(string, string) (bool, error) {
				probes++
				if probes == 1 {
					return true, nil
				}
				return false, listErr
			}, func() error {
				return repeatDelete406
			})
			wrapped := errs.WrapErrorf(err, errs.DefaultErrorMsg, "id", "DeleteSiteDeliveryTask", errs.AlibabaCloudSdkGoERROR)
			assert.Contains(t, wrapped.Error(), "get project error", "the delete failure must stay visible after the resource wrap")
			assert.Contains(t, wrapped.Error(), "list denied", "the post-delete List failure must stay visible after the resource wrap")
		})
	})

}

// ci:terraform-cli
// The cases below drive resource.UnitTest, which runs the real Terraform CLI, so they are marked
// for Quick instead of the Compile job's go-only selector (see scripts/ci/changed-unit-tests.md).
func TestUnitAliCloudEsaSiteDeliveryTaskCreateUncertainResultThroughCore(t *testing.T) {
	for _, tc := range []struct {
		name         string
		taskExists   bool
		createStatus int
	}{
		{name: "PreexistingSameNameTaskIsNotAdoptedModifiedOrDeleted", taskExists: true},
		{name: "CompleteAbsenceDoesNotFabricateIdentityOrReplay"},
		{name: "CommittedServerErrorDoesNotTriggerSdkOrProviderReplay", taskExists: true, createStatus: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := &siteDeliveryTaskCoreRecoveryMock{createStatus: tc.createStatus}
			if tc.taskExists {
				atomic.StoreInt32(&mock.taskExists, 1)
			}
			client := siteDeliveryTaskCoreRecoveryClient(t, mock)
			provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{
				"alicloud_esa_site_delivery_task": resourceAliCloudEsaSiteDeliveryTask(),
			}}
			provider.SetMeta(client)
			factories := map[string]func() (tfprotov5.ProviderServer, error){
				"alicloud": func() (tfprotov5.ProviderServer, error) {
					return schema.NewGRPCProviderServer(provider), nil
				},
			}
			resource.UnitTest(t, resource.TestCase{ProtoV5ProviderFactories: factories, Steps: []resource.TestStep{{
				Config:      siteDeliveryTaskCoreRecoveryConfig,
				ExpectError: regexp.MustCompile("(?s)result is uncertain.*terraform import.*InternalError"),
			}}})
			if got := atomic.LoadInt32(&mock.createCalls); got != 1 {
				t.Fatalf("Create calls = %d, want exactly 1", got)
			}
			if got := atomic.LoadInt32(&mock.listCalls); got != 0 {
				t.Fatalf("List calls = %d, want 0 because a same-name entry cannot prove ownership", got)
			}
			if got := atomic.LoadInt32(&mock.getCalls); got != 0 {
				t.Fatalf("Get calls = %d, want 0 because no identity may be persisted", got)
			}
			if got := atomic.LoadInt32(&mock.updateCalls); got != 0 {
				t.Fatalf("Update calls = %d, want 0 because an existing task must not be modified", got)
			}
			if got := atomic.LoadInt32(&mock.deleteCalls); got != 0 {
				t.Fatalf("Delete calls = %d, want 0 because an existing task must not be deleted", got)
			}
			wantExists := int32(0)
			if tc.taskExists {
				wantExists = 1
			}
			if got := atomic.LoadInt32(&mock.taskExists); got != wantExists {
				t.Fatalf("preexisting task existence = %d, want %d", got, wantExists)
			}
		})
	}
}
