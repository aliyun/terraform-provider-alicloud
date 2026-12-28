package sls_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	slsservice "github.com/aliyun/terraform-provider-alicloud/alicloud/service/sls"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudSlsConsumerGroup_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(1000000, 9999999)
	projectName := fmt.Sprintf("tf-testacc-sls-cg-%d", rand)
	logstoreName := fmt.Sprintf("tf-testacc-sls-ls-%d", rand)
	groupName := fmt.Sprintf("tf-testacc-sls-cg-%d", rand)
	siblingName := fmt.Sprintf("tf-testacc-sls-cg-sibling-%d", rand)
	resourceId := "alicloud_sls_consumer_group.default"
	wireRecorder := newConsumerGroupCloudRecorder(t)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSlsConsumerGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccSlsConsumerGroupConfig(projectName, logstoreName, groupName, siblingName, 300, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsConsumerGroupSettings(projectName, logstoreName, groupName, 300, false),
					testAccCheckSlsConsumerGroupCloudExchange(wireRecorder, logstoreName, groupName, http.MethodPost, 300, false),
					resource.TestCheckResourceAttr(resourceId, "id", fmt.Sprintf("%s:%s:%s", projectName, logstoreName, groupName)),
					resource.TestCheckResourceAttr(resourceId, "project", projectName),
					resource.TestCheckResourceAttr(resourceId, "logstore", logstoreName),
					resource.TestCheckResourceAttr(resourceId, "name", groupName),
					resource.TestCheckResourceAttr(resourceId, "timeout", "300"),
					resource.TestCheckResourceAttr(resourceId, "order", "false"),
					testAccCheckSlsConsumerGroupExists(projectName, logstoreName, siblingName),
					resource.TestCheckResourceAttr("alicloud_sls_consumer_group.sibling", "timeout", "120"),
					resource.TestCheckResourceAttr("alicloud_sls_consumer_group.sibling", "order", "false"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccSlsConsumerGroupConfig(projectName, logstoreName, groupName, siblingName, 600, true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsConsumerGroupSettings(projectName, logstoreName, groupName, 600, true),
					testAccCheckSlsConsumerGroupCloudExchange(wireRecorder, logstoreName, groupName, http.MethodPut, 600, true),
					testAccCheckSlsConsumerGroupExists(projectName, logstoreName, siblingName),
					resource.TestCheckResourceAttr(resourceId, "id", fmt.Sprintf("%s:%s:%s", projectName, logstoreName, groupName)),
					resource.TestCheckResourceAttr(resourceId, "timeout", "600"),
					resource.TestCheckResourceAttr(resourceId, "order", "true"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Delete the consumer group outside Terraform. The post-apply
				// refresh below reads it back through ListConsumerGroup, which
				// no longer contains it, so the plan turns into a create.
				Config: testAccSlsConsumerGroupConfig(projectName, logstoreName, groupName, siblingName, 600, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsConsumerGroupRemoved(projectName, logstoreName, groupName),
					testAccCheckSlsConsumerGroupExists(projectName, logstoreName, siblingName),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// The refreshed state dropped the deleted consumer group, so
				// this step recreates it from the same configuration.
				Config: testAccSlsConsumerGroupConfig(projectName, logstoreName, groupName, siblingName, 600, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsConsumerGroupSettings(projectName, logstoreName, groupName, 600, true),
					testAccCheckSlsConsumerGroupExists(projectName, logstoreName, siblingName),
					resource.TestCheckResourceAttr(resourceId, "timeout", "600"),
					resource.TestCheckResourceAttr(resourceId, "order", "true"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccSlsConsumerGroupConfig(projectName, logstoreName, groupName, siblingName string, timeout int, order bool) string {
	return fmt.Sprintf(`
provider "alicloud" {
  protocol = "HTTP"
}

resource "alicloud_log_project" "default" {
  project_name = "%s"
  description  = "tf-testacc-sls-consumer-group"
}

resource "alicloud_log_store" "default" {
  project     = alicloud_log_project.default.project_name
  name        = "%s"
  shard_count = 2
}

resource "alicloud_sls_consumer_group" "default" {
  project  = alicloud_log_project.default.project_name
  logstore = alicloud_log_store.default.name
  name     = "%s"
  timeout  = %d
  order    = %t
}

resource "alicloud_sls_consumer_group" "sibling" {
  project  = alicloud_log_project.default.project_name
  logstore = alicloud_log_store.default.name
  name     = "%s"
  timeout  = 120
  order    = false
}
`, projectName, logstoreName, groupName, timeout, order, siblingName)
}

type consumerGroupCloudExchange struct {
	Method       string
	Path         string
	Status       int
	RequestBody  string
	ResponseBody string
}

type consumerGroupCloudRecorder struct {
	mu        sync.Mutex
	exchanges []consumerGroupCloudExchange
}

func (r *consumerGroupCloudRecorder) add(exchange consumerGroupCloudExchange) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.exchanges = append(r.exchanges, exchange)
}

func (r *consumerGroupCloudRecorder) snapshot() []consumerGroupCloudExchange {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]consumerGroupCloudExchange(nil), r.exchanges...)
}

// The local proxy records bodies but never headers; upstream HTTPS protects credentials in transit.
func newConsumerGroupCloudRecorder(t *testing.T) *consumerGroupCloudRecorder {
	t.Helper()
	recorder := &consumerGroupCloudRecorder{}
	upstream := http.DefaultTransport.(*http.Transport).Clone()
	upstream.Proxy = nil
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Scheme != "http" || !strings.HasSuffix(req.URL.Hostname(), ".aliyuncs.com") {
			http.Error(w, "proxy destination is not an Alibaba Cloud HTTP endpoint", http.StatusForbidden)
			return
		}
		var requestBody []byte
		var err error
		if req.Body != nil {
			requestBody, err = io.ReadAll(req.Body)
			if err != nil {
				http.Error(w, "reading proxy request body failed", http.StatusBadRequest)
				return
			}
		}
		upstreamURL := *req.URL
		upstreamURL.Scheme = "https"
		outbound, err := http.NewRequestWithContext(req.Context(), req.Method, upstreamURL.String(), bytes.NewReader(requestBody))
		if err != nil {
			http.Error(w, "building upstream request failed", http.StatusInternalServerError)
			return
		}
		outbound.Header = req.Header.Clone()
		outbound.Header.Del("Proxy-Authorization")
		outbound.Header.Del("Proxy-Connection")
		outbound.Host = req.Host
		resp, err := upstream.RoundTrip(outbound)
		if err != nil {
			http.Error(w, "upstream request failed", http.StatusBadGateway)
			return
		}
		responseBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			http.Error(w, "reading upstream response failed", http.StatusBadGateway)
			return
		}
		if strings.Contains(req.URL.Path, "/consumergroups") {
			recorder.add(consumerGroupCloudExchange{
				Method:       req.Method,
				Path:         req.URL.Path,
				Status:       resp.StatusCode,
				RequestBody:  string(requestBody),
				ResponseBody: string(responseBody),
			})
		}
		for key, values := range resp.Header {
			w.Header()[key] = values
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(responseBody)
	}))
	t.Cleanup(server.Close)
	t.Setenv("HTTP_PROXY", server.URL)
	t.Setenv("http_proxy", server.URL)
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	return recorder
}

func testAccCheckSlsConsumerGroupCloudExchange(recorder *consumerGroupCloudRecorder, logstoreName, groupName, method string, timeout int, order bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		collectionPath := "/logstores/" + logstoreName + "/consumergroups"
		writePath := collectionPath
		if method == http.MethodPut {
			writePath += "/" + groupName
		}
		exchanges := recorder.snapshot()
		for i, exchange := range exchanges {
			if exchange.Method != method || exchange.Path != writePath || exchange.Status != http.StatusOK {
				continue
			}
			var request map[string]interface{}
			if err := json.Unmarshal([]byte(exchange.RequestBody), &request); err != nil {
				return fmt.Errorf("decoding real-cloud %s request body %q failed: %s", method, exchange.RequestBody, err)
			}
			if request["timeout"] != float64(timeout) || request["order"] != order {
				continue
			}
			if method == http.MethodPost && request["consumerGroup"] != groupName {
				continue
			}
			for _, read := range exchanges[i+1:] {
				if read.Method != http.MethodGet || read.Path != collectionPath || read.Status != http.StatusOK {
					continue
				}
				var objects []map[string]interface{}
				if err := json.Unmarshal([]byte(read.ResponseBody), &objects); err != nil {
					continue
				}
				for _, object := range objects {
					if object["name"] == groupName && object["timeout"] == float64(timeout) && object["order"] == order {
						fmt.Printf("SLS ConsumerGroup real-cloud wire request: %s %s status=%d body=%s\n", exchange.Method, exchange.Path, exchange.Status, exchange.RequestBody)
						fmt.Printf("SLS ConsumerGroup real-cloud wire response: GET %s status=%d body=%s\n", read.Path, read.Status, read.ResponseBody)
						return nil
					}
				}
			}
		}
		return fmt.Errorf("no real-cloud %s request and subsequent List response confirmed %s with timeout=%d order=%t among %d recorded exchanges", method, groupName, timeout, order, len(exchanges))
	}
}

func testAccCheckSlsConsumerGroupExists(projectName, logstoreName, groupName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acctest.Provider.Meta().(*client.AliyunClient)
		exists, err := testAccSlsConsumerGroupExists(client, projectName, logstoreName, groupName)
		if err != nil {
			return fmt.Errorf("listing consumer group %s of %s/%s failed: %s", groupName, projectName, logstoreName, err)
		}
		if !exists {
			return fmt.Errorf("consumer group %s of %s/%s does not exist", groupName, projectName, logstoreName)
		}
		return nil
	}
}

func testAccCheckSlsConsumerGroupSettings(projectName, logstoreName, groupName string, timeout int, order bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acctest.Provider.Meta().(*client.AliyunClient)
		group, err := testAccSlsConsumerGroupRead(client, projectName, logstoreName, groupName)
		if err != nil {
			return fmt.Errorf("reading consumer group %s of %s/%s failed: %s", groupName, projectName, logstoreName, err)
		}
		if group == nil {
			return fmt.Errorf("consumer group %s of %s/%s does not exist", groupName, projectName, logstoreName)
		}
		raw, err := json.Marshal(group)
		if err != nil {
			return fmt.Errorf("encoding the independent consumer group read-back failed: %s", err)
		}
		var attributes map[string]interface{}
		if err := json.Unmarshal(raw, &attributes); err != nil {
			return fmt.Errorf("decoding the independent consumer group read-back failed: %s", err)
		}
		if attributes["timeout"] != float64(timeout) || attributes["order"] != order {
			return fmt.Errorf("consumer group %s cloud settings are timeout=%v order=%v, want %d/%t", groupName, attributes["timeout"], attributes["order"], timeout, order)
		}
		fmt.Printf("SLS ConsumerGroup independent cloud read-back: project=%s logstore=%s name=%s timeout=%v order=%v\n", projectName, logstoreName, groupName, attributes["timeout"], attributes["order"])
		return nil
	}
}

func testAccCheckSlsConsumerGroupRemoved(projectName, logstoreName, groupName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acctest.Provider.Meta().(*client.AliyunClient)
		_, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			return nil, slsClient.DeleteConsumerGroup(projectName, logstoreName, groupName)
		})
		if err != nil && !errs.IsExpectedErrors(err, []string{"ProjectNotExist", "LogStoreNotExist", "ConsumerGroupNotExist"}) && !errs.NotFoundError(err) {
			return fmt.Errorf("deleting consumer group %s of %s/%s failed: %s", groupName, projectName, logstoreName, err)
		}
		return nil
	}
}

func testAccCheckSlsConsumerGroupDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "alicloud_sls_consumer_group":
			parts := strings.SplitN(rs.Primary.ID, ":", 3)
			if len(parts) != 3 {
				return fmt.Errorf("invalid alicloud_sls_consumer_group ID %q", rs.Primary.ID)
			}
			exists, err := testAccSlsConsumerGroupExists(client, parts[0], parts[1], parts[2])
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ProjectNotExist", "LogStoreNotExist"}) || errs.NotFoundError(err) {
					continue
				}
				return fmt.Errorf("listing consumer group %s failed: %s", rs.Primary.ID, err)
			}
			if exists {
				return fmt.Errorf("consumer group %s still exists", rs.Primary.ID)
			}
		case "alicloud_log_project":
			_, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
				return slsClient.GetProject(rs.Primary.ID)
			})
			if err == nil {
				return fmt.Errorf("log project %s still exists", rs.Primary.ID)
			}
			if !errs.IsExpectedErrors(err, []string{"ProjectNotExist"}) && !errs.NotFoundError(err) {
				return fmt.Errorf("reading deleted log project %s failed: %s", rs.Primary.ID, err)
			}
			fmt.Printf("SLS dependency deletion confirmed: project=%s\n", rs.Primary.ID)
		case "alicloud_log_store":
			parts := strings.SplitN(rs.Primary.ID, ":", 2)
			if len(parts) != 2 {
				return fmt.Errorf("invalid alicloud_log_store ID %q", rs.Primary.ID)
			}
			_, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
				return slsClient.GetLogStore(parts[0], parts[1])
			})
			if err == nil {
				return fmt.Errorf("log store %s still exists", rs.Primary.ID)
			}
			if !errs.IsExpectedErrors(err, []string{"ProjectNotExist", "LogStoreNotExist"}) && !errs.NotFoundError(err) {
				return fmt.Errorf("reading deleted log store %s failed: %s", rs.Primary.ID, err)
			}
			fmt.Printf("SLS dependency deletion confirmed: logstore=%s\n", rs.Primary.ID)
		}
	}
	return nil
}

func testAccSlsConsumerGroupExists(aliyunClient *client.AliyunClient, projectName, logstoreName, groupName string) (bool, error) {
	group, err := testAccSlsConsumerGroupRead(aliyunClient, projectName, logstoreName, groupName)
	return group != nil, err
}

func testAccSlsConsumerGroupRead(aliyunClient *client.AliyunClient, projectName, logstoreName, groupName string) (*sls.ConsumerGroup, error) {
	raw, err := aliyunClient.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
		return slsClient.ListConsumerGroup(projectName, logstoreName)
	})
	if err != nil {
		return nil, err
	}
	groups, ok := raw.([]*sls.ConsumerGroup)
	if !ok {
		return nil, fmt.Errorf("unexpected ListConsumerGroup result type %T", raw)
	}
	for _, group := range groups {
		if group != nil && group.ConsumerGroupName == groupName {
			return group, nil
		}
	}
	return nil, nil
}

const consumerGroupTestEndpoint = "sls-consumer-group-unit-test.invalid"

type consumerGroupTestRequest struct {
	Method string
	Path   string
	Body   string
}

type consumerGroupTestMock struct {
	mu            sync.Mutex
	requests      []consumerGroupTestRequest
	call          int
	respond       func(call int, method, path string) (int, string)
	beforeRespond func(*http.Request)
}

func (m *consumerGroupTestMock) snapshot() []consumerGroupTestRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]consumerGroupTestRequest(nil), m.requests...)
}

// newConsumerGroupTestClient points the provider's SLS endpoint at a local
// stub through HTTP_PROXY, so the resource's real request and response handling
// runs against deterministic responses.
func newConsumerGroupTestClient(t *testing.T, respond func(call int, method, path string) (int, string)) (*client.AliyunClient, *consumerGroupTestMock) {
	t.Helper()
	return newConsumerGroupTestClientWithRequestHook(t, respond, nil)
}

func newConsumerGroupTestClientWithRequestHook(t *testing.T, respond func(call int, method, path string) (int, string), hook func(*http.Request)) (*client.AliyunClient, *consumerGroupTestMock) {
	t.Helper()
	mock := &consumerGroupTestMock{respond: respond, beforeRespond: hook}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mock.mu.Lock()
		mock.call++
		call := mock.call
		mock.requests = append(mock.requests, consumerGroupTestRequest{Method: r.Method, Path: r.URL.Path, Body: string(raw)})
		mock.mu.Unlock()
		if mock.beforeRespond != nil {
			mock.beforeRespond(r)
		}
		status, payload := mock.respond(call, r.Method, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(payload))
	}))
	t.Cleanup(server.Close)
	t.Setenv("HTTP_PROXY", server.URL)
	t.Setenv("http_proxy", server.URL)
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("https_proxy", "")
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-test-access-key").
		SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatalf("building credential: %s", err)
	}
	var endpoints, signVersion sync.Map
	endpoints.Store("log", consumerGroupTestEndpoint)
	aliyunClient, err := client.NewClient(&tfconfig.Config{
		AccessKey:            "unit-test-access-key",
		SecretKey:            "unit-test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "Domestic",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            &endpoints,
		SignVersion:          &signVersion,
		ClientReadTimeout:    5000,
		ClientConnectTimeout: 5000,
	})
	if err != nil {
		t.Fatalf("building client: %s", err)
	}
	return aliyunClient, mock
}

func newConsumerGroupTestResource(t *testing.T, ctx context.Context, aliyunClient *client.AliyunClient) (fwresource.Resource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := slsservice.NewConsumerGroupResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: aliyunClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return r, schemaResp.Schema, objectType
}

func consumerGroupTestTimeoutsValue(t *testing.T, objectType tftypes.Object, overrides map[string]string) tftypes.Value {
	t.Helper()
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts type is %T, want tftypes.Object", objectType.AttributeTypes["timeouts"])
	}
	if overrides == nil {
		return tftypes.NewValue(timeoutsType, nil)
	}
	attributes := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name := range timeoutsType.AttributeTypes {
		attributes[name] = tftypes.NewValue(tftypes.String, nil)
	}
	for name, value := range overrides {
		if _, ok := timeoutsType.AttributeTypes[name]; !ok {
			t.Fatalf("timeouts block has no %q attribute", name)
		}
		attributes[name] = tftypes.NewValue(tftypes.String, value)
	}
	return tftypes.NewValue(timeoutsType, attributes)
}

func consumerGroupTestCreatePlan(t *testing.T, objectType tftypes.Object, project string, timeout int64, order bool, createTimeout string) tftypes.Value {
	t.Helper()
	return tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":       tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"timeouts": consumerGroupTestTimeoutsValue(t, objectType, map[string]string{"create": createTimeout}),
		"project":  tftypes.NewValue(tftypes.String, project),
		"logstore": tftypes.NewValue(tftypes.String, "ls"),
		"name":     tftypes.NewValue(tftypes.String, "cg"),
		"timeout":  tftypes.NewValue(tftypes.Number, timeout),
		"order":    tftypes.NewValue(tftypes.Bool, order),
	})
}

func consumerGroupTestState(t *testing.T, objectType tftypes.Object, project string, timeout int64, order bool) tftypes.Value {
	t.Helper()
	return tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":       tftypes.NewValue(tftypes.String, project+":ls:cg"),
		"timeouts": consumerGroupTestTimeoutsValue(t, objectType, nil),
		"project":  tftypes.NewValue(tftypes.String, project),
		"logstore": tftypes.NewValue(tftypes.String, "ls"),
		"name":     tftypes.NewValue(tftypes.String, "cg"),
		"timeout":  tftypes.NewValue(tftypes.Number, timeout),
		"order":    tftypes.NewValue(tftypes.Bool, order),
	})
}

func consumerGroupTestUpdatePlan(t *testing.T, objectType tftypes.Object, project string, timeout int64, order bool, updateTimeout string) tftypes.Value {
	t.Helper()
	return tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":       tftypes.NewValue(tftypes.String, project+":ls:cg"),
		"timeouts": consumerGroupTestTimeoutsValue(t, objectType, map[string]string{"update": updateTimeout}),
		"project":  tftypes.NewValue(tftypes.String, project),
		"logstore": tftypes.NewValue(tftypes.String, "ls"),
		"name":     tftypes.NewValue(tftypes.String, "cg"),
		"timeout":  tftypes.NewValue(tftypes.Number, timeout),
		"order":    tftypes.NewValue(tftypes.Bool, order),
	})
}

func consumerGroupTestDiagnosticsText(d diag.Diagnostics) string {
	texts := make([]string, 0, len(d))
	for _, diagnostic := range d {
		if detail := diagnostic.Detail(); detail != "" {
			texts = append(texts, detail)
			continue
		}
		texts = append(texts, diagnostic.Summary())
	}
	return strings.Join(texts, "\n")
}

func consumerGroupTestStateString(t *testing.T, ctx context.Context, state tfsdk.State, name string) types.String {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(ctx, path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %s: %v", name, diags)
	}
	return value
}

func consumerGroupTestStateInt64(t *testing.T, ctx context.Context, state tfsdk.State, name string) types.Int64 {
	t.Helper()
	var value types.Int64
	if diags := state.GetAttribute(ctx, path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %s: %v", name, diags)
	}
	return value
}

func consumerGroupTestStateBool(t *testing.T, ctx context.Context, state tfsdk.State, name string) types.Bool {
	t.Helper()
	var value types.Bool
	if diags := state.GetAttribute(ctx, path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %s: %v", name, diags)
	}
	return value
}

// TestUnitAliCloudSlsConsumerGroupCreateRefusesExistingGroup pins the
// pre-create fail-closed rule: a same-name consumer group found by the
// pre-create ListConsumerGroup snapshot is a terminal conflict. No create
// request may be sent and no identity may be recorded.
func TestUnitAliCloudSlsConsumerGroupCreateRefusesExistingGroup(t *testing.T) {
	ctx := context.Background()
	project := "cg-test-existing"
	aliyunClient, mock := newConsumerGroupTestClient(t, func(_ int, method, _ string) (int, string) {
		if method == http.MethodGet {
			return http.StatusOK, `[{"name":"cg","timeout":300,"order":false}]`
		}
		return http.StatusInternalServerError, `{"errorCode":"InternalServerError","errorMessage":"unexpected write"}`
	})
	r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
	planValue := consumerGroupTestCreatePlan(t, objectType, project, 300, false, "5s")
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("creating a consumer group that already exists must fail")
	}
	text := consumerGroupTestDiagnosticsText(resp.Diagnostics)
	if !strings.Contains(text, "already exists") || !strings.Contains(text, "Import") {
		t.Fatalf("diagnostic must report the terminal conflict with the import path, got: %s", text)
	}
	if id := consumerGroupTestStateString(t, ctx, resp.State, "id"); !id.IsUnknown() {
		t.Fatalf("a conflicted create must not record an identity, got id=%q", id.ValueString())
	}
	requests := mock.snapshot()
	if len(requests) != 1 || requests[0].Method != http.MethodGet || requests[0].Path != "/logstores/ls/consumergroups" {
		t.Fatalf("only the pre-create ListConsumerGroup may be sent, got %+v", requests)
	}
}

// TestUnitAliCloudSlsConsumerGroupCreateConflictRecordsNoState pins the
// conflict rule after the pre-create snapshot: a ConsumerGroupAlreadyExist
// answer to the single create attempt is not adopted and records no state.
func TestUnitAliCloudSlsConsumerGroupCreateConflictRecordsNoState(t *testing.T) {
	ctx := context.Background()
	project := "cg-test-conflict"
	aliyunClient, mock := newConsumerGroupTestClient(t, func(_ int, method, _ string) (int, string) {
		if method == http.MethodGet {
			return http.StatusOK, `[]`
		}
		return http.StatusBadRequest, `{"errorCode":"ConsumerGroupAlreadyExist","errorMessage":"consumer group already exists"}`
	})
	r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
	planValue := consumerGroupTestCreatePlan(t, objectType, project, 300, false, "5s")
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create answered with ConsumerGroupAlreadyExist must fail")
	}
	text := consumerGroupTestDiagnosticsText(resp.Diagnostics)
	if !strings.Contains(text, "refusing to adopt") {
		t.Fatalf("diagnostic must state that the group is not adopted, got: %s", text)
	}
	if id := consumerGroupTestStateString(t, ctx, resp.State, "id"); !id.IsUnknown() {
		t.Fatalf("a conflicted create must not record an identity, got id=%q", id.ValueString())
	}
	requests := mock.snapshot()
	if len(requests) != 2 || requests[0].Method != http.MethodGet || requests[1].Method != http.MethodPost {
		t.Fatalf("expected one pre-create list and one create attempt, got %+v", requests)
	}
}

// TestUnitAliCloudSlsConsumerGroupCreateUncertainFailureRecordsNoState pins the
// single-attempt rule: a 5xx answer to CreateConsumerGroup is not retried (the
// API has no idempotency token) and, because the outcome cannot be attributed
// to this request, nothing is adopted or written to state.
func TestUnitAliCloudSlsConsumerGroupCreateUncertainFailureRecordsNoState(t *testing.T) {
	ctx := context.Background()
	project := "cg-test-uncertain"
	aliyunClient, mock := newConsumerGroupTestClient(t, func(_ int, method, _ string) (int, string) {
		if method == http.MethodGet {
			return http.StatusOK, `[]`
		}
		return http.StatusInternalServerError, `{"errorCode":"InternalServerError","errorMessage":"internal error"}`
	})
	r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
	planValue := consumerGroupTestCreatePlan(t, objectType, project, 300, false, "5s")
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create with an unknown outcome must fail")
	}
	text := consumerGroupTestDiagnosticsText(resp.Diagnostics)
	if !strings.Contains(text, "outcome is unknown") || !strings.Contains(text, "nothing has been recorded in state") {
		t.Fatalf("diagnostic must report the unknown outcome without state, got: %s", text)
	}
	if id := consumerGroupTestStateString(t, ctx, resp.State, "id"); !id.IsUnknown() {
		t.Fatalf("an unattributable create outcome must not record an identity, got id=%q", id.ValueString())
	}
	requests := mock.snapshot()
	if len(requests) != 2 || requests[0].Method != http.MethodGet || requests[1].Method != http.MethodPost {
		t.Fatalf("a 5xx create must be issued exactly once without reconciliation reads, got %+v", requests)
	}
	var body map[string]interface{}
	if err := json.Unmarshal([]byte(requests[1].Body), &body); err != nil {
		t.Fatalf("decoding create request body %q: %s", requests[1].Body, err)
	}
	if body["consumerGroup"] != "cg" || body["timeout"] != float64(300) || body["order"] != false {
		t.Fatalf("create wire body must carry the planned values, got %v", body)
	}
}

func TestUnitAliCloudSlsConsumerGroupCreateJoinsLateSuccess(t *testing.T) {
	ctx := context.Background()
	project := "cg-test-late-success"
	aliyunClient, mock := newConsumerGroupTestClient(t, func(call int, method, _ string) (int, string) {
		switch method {
		case http.MethodGet:
			if call == 1 {
				return http.StatusOK, `[]`
			}
			return http.StatusOK, `[{"name":"cg","timeout":300,"order":false}]`
		case http.MethodPost:
			time.Sleep(400 * time.Millisecond)
			return http.StatusOK, `{}`
		default:
			return http.StatusInternalServerError, `{"errorCode":"InternalServerError","errorMessage":"unexpected request"}`
		}
	})
	r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
	planValue := consumerGroupTestCreatePlan(t, objectType, project, 300, false, "200ms")
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(ctx, req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("the exact create request's late success must be recovered, got: %s", consumerGroupTestDiagnosticsText(resp.Diagnostics))
	}
	if id := consumerGroupTestStateString(t, ctx, resp.State, "id"); id.IsUnknown() || id.ValueString() != project+":ls:cg" {
		t.Fatalf("the confirmed create must record its identity, got id=%q", id.ValueString())
	}
	requests := mock.snapshot()
	if len(requests) != 3 || requests[0].Method != http.MethodGet || requests[1].Method != http.MethodPost || requests[2].Method != http.MethodGet {
		t.Fatalf("expected one pre-check, one late create and one matching read-back, got %+v", requests)
	}
}

func TestUnitAliCloudSlsConsumerGroupUpdateDeadlineCancelsHTTPRequest(t *testing.T) {
	ctx := context.Background()
	project := "cg-test-update-cancel"
	requestStarted := make(chan struct{})
	requestCanceled := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	aliyunClient, mock := newConsumerGroupTestClientWithRequestHook(t, func(_ int, _, _ string) (int, string) {
		return http.StatusOK, `{}`
	}, func(r *http.Request) {
		if r.Method != http.MethodPut {
			return
		}
		close(requestStarted)
		select {
		case <-r.Context().Done():
			close(requestCanceled)
		case <-release:
		}
	})
	r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
	planValue := consumerGroupTestUpdatePlan(t, objectType, project, 600, true, "200ms")
	stateValue := consumerGroupTestState(t, objectType, project, 300, false)
	req := fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}, State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Update(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("an update whose HTTP request exceeds the operation deadline must fail")
	}
	select {
	case <-requestStarted:
	default:
		t.Fatal("the update request must reach the HTTP server")
	}
	select {
	case <-requestCanceled:
	case <-time.After(time.Second):
		t.Fatal("the operation deadline must cancel the server-side HTTP request context")
	}
	requests := mock.snapshot()
	if len(requests) != 1 || requests[0].Method != http.MethodPut {
		t.Fatalf("cancellation must stop further API calls, got %+v", requests)
	}
}

// TestUnitAliCloudSlsConsumerGroupCreateReadBackFailureKeepsIdentity pins the
// success-path identity rule: once the server accepted the create, the identity
// stays in state even when the post-write read-back keeps failing.
func TestUnitAliCloudSlsConsumerGroupCreateReadBackFailureKeepsIdentity(t *testing.T) {
	ctx := context.Background()
	project := "cg-test-readback"
	aliyunClient, mock := newConsumerGroupTestClient(t, func(call int, method, _ string) (int, string) {
		switch method {
		case http.MethodGet:
			if call == 1 {
				return http.StatusOK, `[]`
			}
			return http.StatusInternalServerError, `{"errorCode":"InternalServerError","errorMessage":"list is down"}`
		case http.MethodPost:
			return http.StatusOK, `{}`
		default:
			return http.StatusInternalServerError, `{"errorCode":"InternalServerError","errorMessage":"unexpected request"}`
		}
	})
	r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
	planValue := consumerGroupTestCreatePlan(t, objectType, project, 300, false, "1s")
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose read-back never confirms the settings must fail")
	}
	text := consumerGroupTestDiagnosticsText(resp.Diagnostics)
	if !strings.Contains(text, "did not become readable") {
		t.Fatalf("diagnostic must report the unconfirmed read-back, got: %s", text)
	}
	if id := consumerGroupTestStateString(t, ctx, resp.State, "id"); id.IsUnknown() || id.ValueString() != project+":ls:cg" {
		t.Fatalf("an accepted create must keep its identity in state, got id=%q", id.ValueString())
	}
	if timeout := consumerGroupTestStateInt64(t, ctx, resp.State, "timeout"); timeout.IsUnknown() || timeout.ValueInt64() != 300 {
		t.Fatalf("an accepted create must keep the planned timeout, got %d", timeout.ValueInt64())
	}
	if order := consumerGroupTestStateBool(t, ctx, resp.State, "order"); order.IsUnknown() || order.ValueBool() {
		t.Fatalf("an accepted create must keep the planned order, got %t", order.ValueBool())
	}
	requests := mock.snapshot()
	if len(requests) < 3 || requests[0].Method != http.MethodGet || requests[1].Method != http.MethodPost || requests[2].Method != http.MethodGet {
		t.Fatalf("expected a pre-create list, one create and a post-write read-back, got %+v", requests)
	}
}

// TestUnitAliCloudSlsConsumerGroupLooseNotFoundIsNotAbsence pins the absence
// classification: a non-404 error whose message merely contains "NotFound"
// must not remove the resource from state, swallow a delete failure, or let
// Create skip its pre-create snapshot.
func TestUnitAliCloudSlsConsumerGroupLooseNotFoundIsNotAbsence(t *testing.T) {
	ctx := context.Background()
	notFoundMessage := `{"errorCode":"Forbidden","errorMessage":"resource NotFound while checking"}`

	t.Run("read keeps state", func(t *testing.T) {
		project := "cg-test-absent-read"
		aliyunClient, _ := newConsumerGroupTestClient(t, func(_ int, _, _ string) (int, string) {
			return http.StatusForbidden, notFoundMessage
		})
		r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
		stateValue := consumerGroupTestState(t, objectType, project, 300, false)
		req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

		r.Read(ctx, req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("a non-absence read error must not remove the resource from state")
		}
		if id := consumerGroupTestStateString(t, ctx, resp.State, "id"); id.IsUnknown() || id.ValueString() != project+":ls:cg" {
			t.Fatalf("the state identity must be kept on a non-absence read error, got id=%q", id.ValueString())
		}
	})

	t.Run("delete reports the error", func(t *testing.T) {
		project := "cg-test-absent-delete"
		aliyunClient, _ := newConsumerGroupTestClient(t, func(_ int, _, _ string) (int, string) {
			return http.StatusForbidden, notFoundMessage
		})
		r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
		stateValue := consumerGroupTestState(t, objectType, project, 300, false)
		req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

		r.Delete(ctx, req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("a non-absence delete error must not be treated as already deleted")
		}
	})

	t.Run("create pre-check fails closed", func(t *testing.T) {
		project := "cg-test-absent-create"
		aliyunClient, mock := newConsumerGroupTestClient(t, func(_ int, _, _ string) (int, string) {
			return http.StatusForbidden, notFoundMessage
		})
		r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
		planValue := consumerGroupTestCreatePlan(t, objectType, project, 300, false, "5s")
		req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

		r.Create(ctx, req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("a non-absence pre-check error must fail closed")
		}
		if id := consumerGroupTestStateString(t, ctx, resp.State, "id"); !id.IsUnknown() {
			t.Fatalf("a failed pre-check must not record an identity, got id=%q", id.ValueString())
		}
		requests := mock.snapshot()
		if len(requests) != 1 || requests[0].Method != http.MethodGet {
			t.Fatalf("a failed pre-check must not send CreateConsumerGroup, got %+v", requests)
		}
	})
}

func TestUnitAliCloudSlsConsumerGroupShortErrorCodeIsNotAbsence(t *testing.T) {
	ctx := context.Background()
	payload := `{"errorCode":"ConsumerGroup","errorMessage":"Forbidden"}`

	t.Run("read keeps state", func(t *testing.T) {
		project := "cg-test-short-code-read"
		aliyunClient, _ := newConsumerGroupTestClient(t, func(_ int, _, _ string) (int, string) {
			return http.StatusForbidden, payload
		})
		r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
		stateValue := consumerGroupTestState(t, objectType, project, 300, false)
		req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

		r.Read(ctx, req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("a contract-external short error code must not remove state")
		}
		if id := consumerGroupTestStateString(t, ctx, resp.State, "id"); id.IsUnknown() || id.ValueString() != project+":ls:cg" {
			t.Fatalf("the state identity must be kept, got id=%q", id.ValueString())
		}
	})

	t.Run("delete reports the error", func(t *testing.T) {
		project := "cg-test-short-code-delete"
		aliyunClient, _ := newConsumerGroupTestClient(t, func(_ int, _, _ string) (int, string) {
			return http.StatusForbidden, payload
		})
		r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
		stateValue := consumerGroupTestState(t, objectType, project, 300, false)
		req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

		r.Delete(ctx, req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("a contract-external short error code must not be treated as deleted")
		}
	})

	t.Run("create pre-check fails closed", func(t *testing.T) {
		project := "cg-test-short-code-create"
		aliyunClient, mock := newConsumerGroupTestClient(t, func(_ int, _, _ string) (int, string) {
			return http.StatusForbidden, payload
		})
		r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
		planValue := consumerGroupTestCreatePlan(t, objectType, project, 300, false, "5s")
		req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

		r.Create(ctx, req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("a contract-external short error code must fail the pre-check")
		}
		if id := consumerGroupTestStateString(t, ctx, resp.State, "id"); !id.IsUnknown() {
			t.Fatalf("a failed pre-check must not record an identity, got id=%q", id.ValueString())
		}
		requests := mock.snapshot()
		if len(requests) != 1 || requests[0].Method != http.MethodGet {
			t.Fatalf("a failed pre-check must not send CreateConsumerGroup, got %+v", requests)
		}
	})
}

// TestUnitAliCloudSlsConsumerGroupCreateReadBackErrorAfterMismatch pins the
// last-observation rule: once a mismatched object is seen, a later failed read
// must clear that stale object so the create reports the read error instead of
// treating the old mismatched object as the final observation.
func TestUnitAliCloudSlsConsumerGroupCreateReadBackErrorAfterMismatch(t *testing.T) {
	ctx := context.Background()
	project := "cg-test-mismatch-then-err"
	aliyunClient, mock := newConsumerGroupTestClient(t, func(call int, method, _ string) (int, string) {
		switch method {
		case http.MethodGet:
			switch call {
			case 1:
				return http.StatusOK, `[]`
			case 3:
				return http.StatusOK, `[{"name":"cg","timeout":999,"order":false}]`
			default:
				return http.StatusForbidden, `{"errorCode":"Forbidden","errorMessage":"list denied"}`
			}
		case http.MethodPost:
			return http.StatusOK, `{}`
		default:
			return http.StatusInternalServerError, `{"errorCode":"InternalServerError","errorMessage":"unexpected request"}`
		}
	})
	r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
	planValue := consumerGroupTestCreatePlan(t, objectType, project, 300, false, "3s")
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose last read failed must fail")
	}
	text := consumerGroupTestDiagnosticsText(resp.Diagnostics)
	if !strings.Contains(text, "did not become readable") {
		t.Fatalf("the stale mismatched object must not hide the later read error, got: %s", text)
	}
	if strings.Contains(text, "settings that differ from the plan") {
		t.Fatalf("a failed read must not be reported as a settings mismatch, got: %s", text)
	}
	if id := consumerGroupTestStateString(t, ctx, resp.State, "id"); id.IsUnknown() || id.ValueString() != project+":ls:cg" {
		t.Fatalf("an accepted create must keep its identity in state, got id=%q", id.ValueString())
	}
	requests := mock.snapshot()
	if len(requests) < 4 || requests[0].Method != http.MethodGet || requests[1].Method != http.MethodPost ||
		requests[2].Method != http.MethodGet || requests[3].Method != http.MethodGet {
		t.Fatalf("expected a pre-create list, one create, a mismatched read and a failed read, got %+v", requests)
	}
}

// TestUnitAliCloudSlsConsumerGroupUpdateConfirmationFailureKeepsPlan pins the
// post-update confirmation rule: when the read stays stale or fails, the update
// reports an error diagnostic (never a warning), and the planned values with
// the unchanged identity remain in state.
func TestUnitAliCloudSlsConsumerGroupUpdateConfirmationFailureKeepsPlan(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name         string
		project      string
		status       int
		listPayload  string
		wantContains string
	}{
		{
			name:         "stale read-back",
			project:      "cg-test-update-stale",
			status:       http.StatusOK,
			listPayload:  `[{"name":"cg","timeout":300,"order":false}]`,
			wantContains: "returned different settings",
		},
		{
			name:         "failed read-back",
			project:      "cg-test-update-readfail",
			status:       http.StatusInternalServerError,
			listPayload:  `{"errorCode":"InternalServerError","errorMessage":"list is down"}`,
			wantContains: "the read-back failed",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := tc.project
			aliyunClient, mock := newConsumerGroupTestClient(t, func(_ int, method, path string) (int, string) {
				switch method {
				case http.MethodPut:
					if path == "/logstores/ls/consumergroups/cg" {
						return http.StatusOK, `{}`
					}
				case http.MethodGet:
					return tc.status, tc.listPayload
				}
				return http.StatusInternalServerError, `{"errorCode":"InternalServerError","errorMessage":"unexpected request"}`
			})
			r, resourceSchema, objectType := newConsumerGroupTestResource(t, ctx, aliyunClient)
			stateValue := consumerGroupTestState(t, objectType, project, 300, false)
			planValue := consumerGroupTestUpdatePlan(t, objectType, project, 600, true, "1s")
			req := fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
				State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
			}
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Update(ctx, req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("an unconfirmed update must return an error, not a warning")
			}
			text := consumerGroupTestDiagnosticsText(resp.Diagnostics)
			if !strings.Contains(text, "UpdateConsumerGroup succeeded") || !strings.Contains(text, tc.wantContains) {
				t.Fatalf("diagnostic must explain the accepted write and the unverified confirmation, got: %s", text)
			}
			if id := consumerGroupTestStateString(t, ctx, resp.State, "id"); id.IsUnknown() || id.ValueString() != project+":ls:cg" {
				t.Fatalf("an updated consumer group must keep its identity, got id=%q", id.ValueString())
			}
			if timeout := consumerGroupTestStateInt64(t, ctx, resp.State, "timeout"); timeout.IsUnknown() || timeout.ValueInt64() != 600 {
				t.Fatalf("the planned timeout must be kept in state, got %d", timeout.ValueInt64())
			}
			if order := consumerGroupTestStateBool(t, ctx, resp.State, "order"); order.IsUnknown() || !order.ValueBool() {
				t.Fatalf("the planned order must be kept in state, got %t", order.ValueBool())
			}
			requests := mock.snapshot()
			if len(requests) < 2 || requests[0].Method != http.MethodPut || requests[0].Path != "/logstores/ls/consumergroups/cg" {
				t.Fatalf("the update must send the PUT before confirming, got %+v", requests)
			}
			var body map[string]interface{}
			if err := json.Unmarshal([]byte(requests[0].Body), &body); err != nil {
				t.Fatalf("decoding update request body %q: %s", requests[0].Body, err)
			}
			if body["timeout"] != float64(600) || body["order"] != true {
				t.Fatalf("update wire body must carry the planned values, got %v", body)
			}
		})
	}
}
