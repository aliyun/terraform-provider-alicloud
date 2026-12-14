package cms_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cms"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestAccAliCloudCmsAlertWebhook_basic(t *testing.T) {
	resourceId := "alicloud_cms_alert_webhook.default"
	name := fmt.Sprintf("tf-testacc-cmswebhook-%d", tfacctest.RandIntRange(10000, 99999))
	var id string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAlertWebhookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAlertWebhookConfigBasic(name, "https://example.invalid/cms-before", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccAlertWebhookCaptureId(resourceId, &id),
					resource.TestCheckResourceAttr(resourceId, "name", name),
					resource.TestCheckResourceAttr(resourceId, "url", "https://example.invalid/cms-before"),
					resource.TestCheckResourceAttr(resourceId, "method", "POST"),
					resource.TestCheckResourceAttr(resourceId, "content_type", "JSON"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAlertWebhookConfigBasic(name+"-updated", "https://example.invalid/cms-after", "GET"),
				Check: resource.ComposeTestCheckFunc(
					testAccAlertWebhookCheckIdUnchanged(resourceId, &id),
					resource.TestCheckResourceAttr(resourceId, "name", name+"-updated"),
					resource.TestCheckResourceAttr(resourceId, "url", "https://example.invalid/cms-after"),
					resource.TestCheckResourceAttr(resourceId, "method", "GET"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAlertWebhookConfigBasic(name+"-updated", "https://example.invalid/cms-after", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccAlertWebhookCheckIdUnchanged(resourceId, &id),
					resource.TestCheckResourceAttr(resourceId, "method", "POST"),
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

func TestAccAliCloudCmsAlertWebhook_complete(t *testing.T) {
	resourceId := "alicloud_cms_alert_webhook.default"
	otherId := "alicloud_cms_alert_webhook.other"
	name := fmt.Sprintf("tf-testacc-cmswebhook-full-%d", tfacctest.RandIntRange(10000, 99999))
	var id string
	var ids []string
	var dependencies []subscriptionDependency

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(s *terraform.State) error {
			if err := testAccCheckAlertWebhookDestroyIds(s, ids); err != nil {
				return err
			}
			return testAccCheckSubscriptionAllDestroy(s, nil, dependencies)
		},
		Steps: []resource.TestStep{
			{
				Config: testAccAlertWebhookConfigComplete(name, false),
				Check: resource.ComposeTestCheckFunc(
					testAccAlertWebhookCaptureId(resourceId, &id),
					testAccAlertWebhookRecordId(resourceId, &ids),
					testAccSubscriptionRecordDependency("alicloud_cms_workspace.default", &dependencies),
					testAccSubscriptionRecordDependency("alicloud_log_project.default", &dependencies),
					resource.TestCheckResourceAttr(resourceId, "name", name),
					resource.TestCheckResourceAttr(resourceId, "url", "https://example.invalid/cms-complete"),
					resource.TestCheckResourceAttr(resourceId, "workspace", strings.ToLower(name)),
					resource.TestCheckResourceAttr(resourceId, "method", "GET"),
					resource.TestCheckResourceAttr(resourceId, "content_type", "FORM"),
					resource.TestCheckResourceAttr(resourceId, "headers.X-First", "one"),
					resource.TestCheckResourceAttr(resourceId, "lang", "zh_CN"),
					resource.TestCheckResourceAttr(otherId, "name", name+"-other"),
					resource.TestCheckResourceAttr(otherId, "url", "https://example.invalid/cms-other"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      otherId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAlertWebhookConfigComplete(name, true),
				Check: resource.ComposeTestCheckFunc(
					testAccAlertWebhookCheckIdUnchanged(resourceId, &id),
					resource.TestCheckResourceAttr(resourceId, "name", name+"-updated"),
					resource.TestCheckResourceAttr(resourceId, "url", "https://example.invalid/cms-updated"),
					resource.TestCheckResourceAttr(resourceId, "method", "POST"),
					resource.TestCheckResourceAttr(resourceId, "content_type", "JSON"),
					resource.TestCheckResourceAttr(resourceId, "headers.X-Updated", "two"),
					resource.TestCheckResourceAttr(resourceId, "lang", "en_US"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAlertWebhookConfigCompleteOptionalOmitted(name),
				Check: resource.ComposeTestCheckFunc(
					testAccAlertWebhookCheckIdUnchanged(resourceId, &id),
					resource.TestCheckResourceAttr(resourceId, "name", name+"-omission"),
					resource.TestCheckResourceAttr(resourceId, "headers.X-Updated", "two"),
					resource.TestCheckResourceAttr(resourceId, "lang", "en_US"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAlertWebhookConfigComplete(name, true),
				Check: resource.ComposeTestCheckFunc(
					testAccAlertWebhookCheckIdUnchanged(resourceId, &id),
					resource.TestCheckResourceAttr(resourceId, "headers.X-Updated", "two"),
					resource.TestCheckResourceAttr(resourceId, "lang", "en_US"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAlertWebhookConfigCompleteHeadersCleared(name),
				Check: resource.ComposeTestCheckFunc(
					testAccAlertWebhookCheckIdUnchanged(resourceId, &id),
					resource.TestCheckResourceAttr(resourceId, "headers.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "lang", "en_US"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAlertWebhookConfigCompleteWorkspaceReplacement(name),
				Check: resource.ComposeTestCheckFunc(
					testAccAlertWebhookCheckIdChanged(resourceId, &id),
					testAccAlertWebhookRecordId(resourceId, &ids),
					testAccSubscriptionRecordDependency("alicloud_cms_workspace.second", &dependencies),
					testAccSubscriptionRecordDependency("alicloud_log_project.second", &dependencies),
					resource.TestCheckResourceAttr(resourceId, "workspace", strings.ToLower(name)+"-second"),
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

func testAccAlertWebhookConfigBasic(name, url, method string) string {
	methodConfig := ""
	if method != "" {
		methodConfig = fmt.Sprintf("method = %q", method)
	}
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_cms_alert_webhook" "default" {
  name = %q
  url  = %q
  %s
}
`, name, url, methodConfig)
}

func testAccAlertWebhookConfigComplete(name string, updated bool) string {
	webhookName := name
	url := "https://example.invalid/cms-complete"
	method := "GET"
	contentType := "FORM"
	headers := `{"X-First" = "one"}`
	lang := "zh_CN"
	if updated {
		webhookName += "-updated"
		url = "https://example.invalid/cms-updated"
		method = "POST"
		contentType = "JSON"
		headers = `{"X-Updated" = "two"}`
		lang = "en_US"
	}
	return fmt.Sprintf(`%s
resource "alicloud_cms_alert_webhook" "default" {
  name         = %q
  url          = %q
  workspace    = alicloud_cms_workspace.default.workspace_name
  method       = %q
  content_type = %q
  headers      = %s
  lang         = %q
}

resource "alicloud_cms_alert_webhook" "other" {
  name      = "${var.name}-other"
  url       = "https://example.invalid/cms-other"
  workspace = alicloud_cms_workspace.default.workspace_name
}
`, testAccSubscriptionDependence(name), webhookName, url, method, contentType, headers, lang)
}

func testAccAlertWebhookConfigCompleteHeadersCleared(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_alert_webhook" "default" {
  name         = "${var.name}-updated"
  url          = "https://example.invalid/cms-updated"
  workspace    = alicloud_cms_workspace.default.workspace_name
  method       = "POST"
  content_type = "JSON"
  headers      = {}
  lang         = "en_US"
}

resource "alicloud_cms_alert_webhook" "other" {
  name      = "${var.name}-other"
  url       = "https://example.invalid/cms-other"
  workspace = alicloud_cms_workspace.default.workspace_name
}
`, testAccSubscriptionDependence(name))
}

func testAccAlertWebhookConfigCompleteOptionalOmitted(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_alert_webhook" "default" {
  name         = "${var.name}-omission"
  url          = "https://example.invalid/cms-updated"
  workspace    = alicloud_cms_workspace.default.workspace_name
  method       = "POST"
  content_type = "JSON"
}

resource "alicloud_cms_alert_webhook" "other" {
  name      = "${var.name}-other"
  url       = "https://example.invalid/cms-other"
  workspace = alicloud_cms_workspace.default.workspace_name
}
`, testAccSubscriptionDependence(name))
}

func testAccAlertWebhookConfigCompleteWorkspaceReplacement(name string) string {
	baseName := strings.ToLower(name)
	return fmt.Sprintf(`%s
resource "alicloud_log_project" "second" {
  project_name = "%s-second"
}

resource "alicloud_cms_workspace" "second" {
  workspace_name = "%s-second"
  sls_project    = alicloud_log_project.second.project_name
}

resource "alicloud_cms_alert_webhook" "default" {
  name         = "${var.name}-updated"
  url          = "https://example.invalid/cms-updated"
  workspace    = alicloud_cms_workspace.second.workspace_name
  method       = "POST"
  content_type = "JSON"
}

resource "alicloud_cms_alert_webhook" "other" {
  name      = "${var.name}-other"
  url       = "https://example.invalid/cms-other"
  workspace = alicloud_cms_workspace.default.workspace_name
}
`, testAccSubscriptionDependence(name), baseName, baseName)
}

func testAccAlertWebhookCaptureId(resourceId string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary.ID == "" {
			return fmt.Errorf("%s has no resource ID", resourceId)
		}
		*id = rs.Primary.ID
		return nil
	}
}

func testAccAlertWebhookCheckIdUnchanged(resourceId string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary.ID == "" {
			return fmt.Errorf("%s has no resource ID", resourceId)
		}
		if *id == "" || rs.Primary.ID != *id {
			return fmt.Errorf("%s ID changed from %q to %q", resourceId, *id, rs.Primary.ID)
		}
		return nil
	}
}

func testAccAlertWebhookRecordId(resourceId string, ids *[]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary.ID == "" {
			return fmt.Errorf("%s has no resource ID", resourceId)
		}
		for _, existing := range *ids {
			if existing == rs.Primary.ID {
				return nil
			}
		}
		*ids = append(*ids, rs.Primary.ID)
		return nil
	}
}

func testAccAlertWebhookCheckIdChanged(resourceId string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary.ID == "" {
			return fmt.Errorf("%s has no resource ID", resourceId)
		}
		if *id == "" || rs.Primary.ID == *id {
			return fmt.Errorf("%s ID did not change from %q", resourceId, *id)
		}
		*id = rs.Primary.ID
		return nil
	}
}

func testAccCheckAlertWebhookDestroy(s *terraform.State) error {
	return testAccCheckAlertWebhookDestroyIds(s, nil)
}

func testAccCheckAlertWebhookDestroyIds(s *terraform.State, ids []string) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	allIds := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		allIds[id] = struct{}{}
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type == "alicloud_cms_alert_webhook" {
			allIds[rs.Primary.ID] = struct{}{}
		}
	}
	for id := range allIds {
		absent, err := testAccAlertWebhookAbsent(client, id)
		if err != nil {
			return fmt.Errorf("checking webhook %s after destroy: %w", id, err)
		}
		if !absent {
			return fmt.Errorf("webhook %s still exists after destroy", id)
		}
	}
	return nil
}

func testAccAlertWebhookAbsent(client *connectivity.AliyunClient, id string) (bool, error) {
	encoded, err := json.Marshal([]string{id})
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	query := map[string]*string{
		"webhookIds": helper.StringPointer(string(encoded)),
		"pageNumber": helper.StringPointer("1"),
		"pageSize":   helper.StringPointer("100"),
	}
	response, err := client.RoaWithContext(ctx, "GET", "Cms", "2024-03-30", "/webhooks", query, nil, nil)
	if err != nil {
		return false, err
	}
	raw, exists := response["webhooks"]
	if !exists || raw == nil {
		return false, fmt.Errorf("ListAlertWebhooks returned no verifiable webhooks array")
	}
	items, ok := raw.([]interface{})
	if !ok {
		return false, fmt.Errorf("ListAlertWebhooks webhooks has type %T", raw)
	}
	for _, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			return false, fmt.Errorf("ListAlertWebhooks element has type %T", item)
		}
		returnedId, _ := object["webhookId"].(string)
		if returnedId == id {
			return false, nil
		}
		return false, fmt.Errorf("ListAlertWebhooks ignored the exact-id filter and returned %q", returnedId)
	}
	return true, nil
}

func alertWebhookUnitResource(t *testing.T, apiClient *connectivity.AliyunClient) fwresource.Resource {
	t.Helper()
	r := cms.NewAlertWebhookResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}

func alertWebhookTimeoutForOperation(t *testing.T, value timeouts.Value, operation string, fallback time.Duration) time.Duration {
	t.Helper()
	var got time.Duration
	var diags diag.Diagnostics
	switch operation {
	case "create":
		got, diags = value.Create(context.Background(), fallback)
	case "read":
		got, diags = value.Read(context.Background(), fallback)
	case "update":
		got, diags = value.Update(context.Background(), fallback)
	case "delete":
		got, diags = value.Delete(context.Background(), fallback)
	default:
		t.Fatalf("unknown timeout operation %q", operation)
	}
	if diags.HasError() {
		t.Fatalf("%s timeout diagnostics = %v", operation, diags)
	}
	return got
}

func TestUnitAlertWebhookTimeoutsSchema(t *testing.T) {
	ctx := context.Background()
	r := cms.NewAlertWebhookResource()
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	block, ok := resourceSchema.Blocks["timeouts"].(fwschema.SingleNestedBlock)
	if !ok {
		t.Fatalf("timeouts block has type %T", resourceSchema.Blocks["timeouts"])
	}
	if _, ok := block.CustomType.(timeouts.Type); !ok {
		t.Fatalf("timeouts CustomType = %T, want timeouts.Type", block.CustomType)
	}
	if len(block.Attributes) != 4 {
		t.Fatalf("timeouts has %d attributes, want create/read/update/delete", len(block.Attributes))
	}
	for _, operation := range []string{"create", "read", "update", "delete"} {
		attribute, ok := block.Attributes[operation].(fwschema.StringAttribute)
		if !ok {
			t.Fatalf("timeouts.%s has type %T", operation, block.Attributes[operation])
		}
		for _, testCase := range []struct {
			value     string
			wantError bool
		}{
			{value: "10m"},
			{value: "0s"},
			{value: "-1m"},
			{value: "soon", wantError: true},
		} {
			var validatorResp validator.StringResponse
			for _, attributeValidator := range attribute.Validators {
				attributeValidator.ValidateString(ctx, validator.StringRequest{
					Path:        path.Root("timeouts").AtName(operation),
					ConfigValue: types.StringValue(testCase.value),
				}, &validatorResp)
			}
			if validatorResp.Diagnostics.HasError() != testCase.wantError {
				t.Fatalf("timeouts.%s=%q validation error = %v, want %v", operation, testCase.value, validatorResp.Diagnostics.HasError(), testCase.wantError)
			}
		}
	}

	nullState := tfsdk.State{Schema: resourceSchema, Raw: subscriptionUnitObject(t, objType, map[string]interface{}{
		"id": "wh-1",
	})}
	var nullTimeouts timeouts.Value
	if diags := nullState.GetAttribute(ctx, path.Root("timeouts"), &nullTimeouts); diags.HasError() {
		t.Fatalf("decoding null timeouts: %v", diags)
	}
	if !nullTimeouts.IsNull() {
		t.Fatal("legacy null timeouts did not remain null")
	}
	for _, operation := range []string{"create", "read", "update", "delete"} {
		if got := alertWebhookTimeoutForOperation(t, nullTimeouts, operation, 5*time.Minute); got != 5*time.Minute {
			t.Fatalf("default %s timeout = %s, want 5m", operation, got)
		}
	}

	configuredState := tfsdk.State{Schema: resourceSchema, Raw: subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":       "wh-1",
		"timeouts": map[string]interface{}{"create": "10m", "read": "11m", "update": "12m", "delete": "13m"},
	})}
	var configured timeouts.Value
	if diags := configuredState.GetAttribute(ctx, path.Root("timeouts"), &configured); diags.HasError() {
		t.Fatalf("decoding configured timeouts: %v", diags)
	}
	for operation, want := range map[string]time.Duration{"create": 10 * time.Minute, "read": 11 * time.Minute, "update": 12 * time.Minute, "delete": 13 * time.Minute} {
		if got := alertWebhookTimeoutForOperation(t, configured, operation, 5*time.Minute); got != want {
			t.Fatalf("configured %s timeout = %s, want %s", operation, got, want)
		}
	}
}

func TestUnitAlertWebhookReadPreservesTimeouts(t *testing.T) {
	apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"requestId": "req-read",
			"total":     1,
			"webhooks": []interface{}{map[string]interface{}{
				"webhookId": "wh-unit", "name": "unit-name", "url": "https://example.invalid/unit",
				"workspace": "unit-workspace", "method": "POST", "contentType": "JSON",
			}},
		})
	}))
	r := alertWebhookUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)

	t.Run("refresh", func(t *testing.T) {
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id": "wh-unit", "name": "unit-name", "url": "https://example.invalid/unit", "workspace": "unit-workspace",
			"method": "POST", "content_type": "JSON",
			"timeouts": map[string]interface{}{"create": "10m", "read": "11m", "update": "12m", "delete": "13m"},
		})
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
		}
		var preserved timeouts.Value
		if diags := resp.State.GetAttribute(context.Background(), path.Root("timeouts"), &preserved); diags.HasError() {
			t.Fatalf("reading preserved timeouts: %v", diags)
		}
		for operation, want := range map[string]time.Duration{"create": 10 * time.Minute, "read": 11 * time.Minute, "update": 12 * time.Minute, "delete": 13 * time.Minute} {
			if got := alertWebhookTimeoutForOperation(t, preserved, operation, 5*time.Minute); got != want {
				t.Fatalf("preserved %s timeout = %s, want %s", operation, got, want)
			}
		}
	})

	t.Run("bareImport", func(t *testing.T) {
		importer, ok := r.(fwresource.ResourceWithImportState)
		if !ok {
			t.Fatalf("%T does not implement resource.ResourceWithImportState", r)
		}
		importResp := fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
		importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "wh-unit"}, &importResp)
		if importResp.Diagnostics.HasError() {
			t.Fatalf("ImportState returned diagnostics: %v", importResp.Diagnostics)
		}
		resp := &fwresource.ReadResponse{State: importResp.State}
		r.Read(context.Background(), fwresource.ReadRequest{State: importResp.State}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read after import returned diagnostics: %v", resp.Diagnostics)
		}
		var preserved timeouts.Value
		if diags := resp.State.GetAttribute(context.Background(), path.Root("timeouts"), &preserved); diags.HasError() {
			t.Fatalf("reading imported timeouts: %v", diags)
		}
		if !preserved.IsNull() {
			t.Fatal("bare import changed null timeouts into a configured value")
		}
	})
}

func TestUnitAlertWebhookConfiguredTimeoutCancellation(t *testing.T) {
	type requestCounts struct {
		deletes           int32
		gets              int32
		absentGets        int32
		deleteSeen        chan struct{}
		mu                sync.Mutex
		postDeleteQueries []string
	}
	newClient := func(t *testing.T, getDelay time.Duration, postDeleteStatus int) (*connectivity.AliyunClient, *requestCounts) {
		t.Helper()
		counts := &requestCounts{deleteSeen: make(chan struct{}, 1)}
		var deleted int32
		return subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case http.MethodPost:
				time.Sleep(20 * time.Millisecond)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"requestId": "req-create", "alertWebhookId": "wh-unit"})
			case http.MethodPatch:
				time.Sleep(20 * time.Millisecond)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"requestId": "req-update"})
			case http.MethodDelete:
				atomic.AddInt32(&counts.deletes, 1)
				select {
				case counts.deleteSeen <- struct{}{}:
				default:
				}
				atomic.StoreInt32(&deleted, 1)
				w.WriteHeader(http.StatusNoContent)
			default:
				atomic.AddInt32(&counts.gets, 1)
				time.Sleep(getDelay)
				if atomic.LoadInt32(&deleted) == 1 {
					counts.mu.Lock()
					counts.postDeleteQueries = append(counts.postDeleteQueries, req.URL.Query().Get("webhookIds"))
					counts.mu.Unlock()
					if postDeleteStatus != http.StatusOK {
						w.WriteHeader(postDeleteStatus)
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"requestId": "req-read-denied", "Code": "Forbidden", "Message": "read denied"})
						return
					}
					atomic.AddInt32(&counts.absentGets, 1)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"requestId": "req-absent", "webhooks": []interface{}{}})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"requestId": "req-read",
					"total":     1,
					"webhooks": []interface{}{map[string]interface{}{
						"webhookId": "wh-unit", "name": "unit-name", "url": "https://example.invalid/unit",
						"workspace": "unit-workspace", "method": "POST", "contentType": "JSON",
					}},
				})
			}
		})), counts
	}
	assertWhUnitPostDeleteQuery := func(t *testing.T, requests *requestCounts) {
		t.Helper()
		requests.mu.Lock()
		defer requests.mu.Unlock()
		if len(requests.postDeleteQueries) != 1 {
			t.Fatalf("post-delete exact-ID query count = %d, want one", len(requests.postDeleteQueries))
		}
		if got := requests.postDeleteQueries[0]; got != `["wh-unit"]` {
			t.Fatalf("post-delete webhookIds query = %q, want exact wh-unit identity", got)
		}
	}
	assertSingleDelete := func(t *testing.T, requests *requestCounts) {
		t.Helper()
		select {
		case <-requests.deleteSeen:
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for the DELETE request to reach the fixture")
		}
		if got := atomic.LoadInt32(&requests.deletes); got != 1 {
			t.Fatalf("Delete request count = %d, want exactly one", got)
		}
	}

	t.Run("create", func(t *testing.T) {
		apiClient, _ := newClient(t, 20*time.Millisecond, http.StatusOK)
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"name": "unit-name", "url": "https://example.invalid/unit", "workspace": "unit-workspace",
			"method": "POST", "content_type": "JSON", "timeouts": map[string]interface{}{"create": "1ms"},
		})
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
		r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected the configured 1ms create timeout to cancel the operation")
		}
	})

	t.Run("read", func(t *testing.T) {
		apiClient, _ := newClient(t, 20*time.Millisecond, http.StatusOK)
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id": "wh-unit", "name": "unit-name", "url": "https://example.invalid/unit",
			"timeouts": map[string]interface{}{"read": "1ms"},
		})
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected the configured 1ms read timeout to cancel the operation")
		}
	})

	t.Run("update", func(t *testing.T) {
		apiClient, _ := newClient(t, 20*time.Millisecond, http.StatusOK)
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		value := func(name string) tftypes.Value {
			return subscriptionUnitObject(t, objType, map[string]interface{}{
				"id": "wh-unit", "name": name, "url": "https://example.invalid/unit", "workspace": "unit-workspace",
				"method": "POST", "content_type": "JSON", "timeouts": map[string]interface{}{"update": "1ms"},
			})
		}
		stateValue := value("unit-name")
		planValue := value("unit-name-updated")
		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
		r.Update(context.Background(), fwresource.UpdateRequest{
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
			State:  tfsdk.State{Schema: resourceSchema, Raw: stateValue},
			Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected the configured 1ms update timeout to cancel the operation")
		}
	})

	t.Run("delete", func(t *testing.T) {
		apiClient, _ := newClient(t, 20*time.Millisecond, http.StatusOK)
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id": "wh-unit", "name": "unit-name", "url": "https://example.invalid/unit",
			"timeouts": map[string]interface{}{"delete": "1ms"},
		})
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected the configured 1ms delete timeout to cancel the operation")
		}
	})

	t.Run("deleteDefaultDeadlineSuccess", func(t *testing.T) {
		apiClient, requests := newClient(t, 20*time.Millisecond, http.StatusOK)
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id": "wh-unit", "name": "unit-name", "url": "https://example.invalid/unit",
		})
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete with the default deadline returned diagnostics: %v", resp.Diagnostics)
		}
		assertWhUnitPostDeleteQuery(t, requests)
		assertSingleDelete(t, requests)
		if got := atomic.LoadInt32(&requests.gets); got != 1 {
			t.Fatalf("absence-confirmation GET count = %d, want exactly one", got)
		}
		if got := atomic.LoadInt32(&requests.absentGets); got != 1 {
			t.Fatalf("ABSENT response count = %d, want exactly one", got)
		}
	})

	t.Run("deletePostDeleteReadFailure", func(t *testing.T) {
		apiClient, requests := newClient(t, 0, http.StatusForbidden)
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id": "wh-unit", "name": "unit-name", "url": "https://example.invalid/unit",
			"timeouts": map[string]interface{}{"delete": "5s"},
		})
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected a non-timeout absence-confirmation Read failure")
		}
		diagnostics := fmt.Sprintf("%v", resp.Diagnostics)
		if !strings.Contains(diagnostics, "Deleting alicloud_cms_alert_webhook: confirming absence with ListAlertWebhooks") {
			t.Fatalf("Delete diagnostics = %v, want the absence-confirmation category", resp.Diagnostics)
		}
		if !strings.Contains(diagnostics, "read denied") {
			t.Fatalf("Delete diagnostics = %v, want the non-timeout Read error", resp.Diagnostics)
		}
		if strings.Contains(diagnostics, "context deadline exceeded") {
			t.Fatalf("Delete diagnostics = %v, must distinguish a non-timeout Read error", resp.Diagnostics)
		}
		assertWhUnitPostDeleteQuery(t, requests)
		assertSingleDelete(t, requests)
		if got := atomic.LoadInt32(&requests.gets); got != 1 {
			t.Fatalf("absence-confirmation GET count = %d, want exactly one", got)
		}
		if got := atomic.LoadInt32(&requests.absentGets); got != 0 {
			t.Fatalf("ABSENT response count = %d, want no success response for the Read error", got)
		}
		if resp.State.Raw.IsNull() {
			t.Fatal("a non-timeout absence-confirmation Read error removed state")
		}
		if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != "wh-unit" {
			t.Fatalf("state ID = %q, want preserved wh-unit identity", got)
		}
	})

	t.Run("deleteAbsenceConfirmationDeadline", func(t *testing.T) {
		apiClient, requests := newClient(t, 4*time.Second, http.StatusOK)
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id": "wh-unit", "name": "unit-name", "url": "https://example.invalid/unit",
			"timeouts": map[string]interface{}{"delete": "2s"},
		})
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		started := time.Now()
		r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		elapsed := time.Since(started)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected the configured 2s delete timeout to cancel absence confirmation")
		}
		diagnostics := fmt.Sprintf("%v", resp.Diagnostics)
		if !strings.Contains(diagnostics, "Deleting alicloud_cms_alert_webhook: confirming absence with ListAlertWebhooks") {
			t.Fatalf("Delete diagnostics = %v, want the absence-confirmation category", resp.Diagnostics)
		}
		if !strings.Contains(diagnostics, "context deadline exceeded") {
			t.Fatalf("Delete diagnostics = %v, want the configured deadline", resp.Diagnostics)
		}
		if elapsed >= 10*time.Second {
			t.Fatalf("Delete elapsed = %s, want the configured 2s deadline to bound execution", elapsed)
		}
		assertSingleDelete(t, requests)
		if got := atomic.LoadInt32(&requests.gets); got != 1 {
			t.Fatalf("absence-confirmation GET count = %d, want exactly one", got)
		}
	})
}

func TestUnitAlertWebhookCreateRequestShape(t *testing.T) {
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			return http.StatusOK, map[string]interface{}{"requestId": "req-create", "alertWebhookId": "wh-unit"}
		}
		return http.StatusOK, map[string]interface{}{
			"requestId": "req-read",
			"total":     1,
			"webhooks": []interface{}{map[string]interface{}{
				"webhookId": "wh-unit", "name": "unit-name", "url": "https://example.invalid/unit",
				"workspace": "unit-workspace", "method": "POST", "contentType": "JSON",
			}},
		}
	})
	r := alertWebhookUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"name": "unit-name", "url": "https://example.invalid/unit", "workspace": "unit-workspace",
		"method": "POST", "content_type": "JSON",
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	bodies := recorder.bodiesFor(http.MethodPost)
	if len(bodies) != 1 {
		t.Fatalf("Create request count = %d, want 1", len(bodies))
	}
	body := bodies[0]
	for key, want := range map[string]interface{}{"name": "unit-name", "url": "https://example.invalid/unit", "workspace": "unit-workspace", "method": "POST", "contentType": "JSON"} {
		if body[key] != want {
			t.Fatalf("Create request %s = %#v, want %#v", key, body[key], want)
		}
	}
	for _, key := range []string{"headers", "lang"} {
		if _, exists := body[key]; exists {
			t.Fatalf("Create request unexpectedly contains %s: %#v", key, body[key])
		}
	}
	if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != "wh-unit" {
		t.Fatalf("state ID = %q, want wh-unit", got)
	}
}

func TestUnitAlertWebhookUpdateHeaders(t *testing.T) {
	originalHeaders := map[string]string{"X-Updated": "two"}
	testCases := []struct {
		name              string
		configureHeaders  bool
		plannedHeaders    map[string]string
		wantHeadersInBody bool
		wantStateHeaders  int
	}{
		{
			name:             "omittedDuringNameOnlyUpdate",
			plannedHeaders:   originalHeaders,
			wantStateHeaders: 1,
		},
		{
			name:              "explicitEmptyClears",
			configureHeaders:  true,
			plannedHeaders:    map[string]string{},
			wantHeadersInBody: true,
			wantStateHeaders:  0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				if method == http.MethodPatch {
					return http.StatusOK, map[string]interface{}{"requestId": "req-update"}
				}
				remoteHeaders := map[string]interface{}{}
				for key, value := range tc.plannedHeaders {
					remoteHeaders[key] = value
				}
				return http.StatusOK, map[string]interface{}{
					"requestId": "req-read",
					"total":     1,
					"webhooks": []interface{}{map[string]interface{}{
						"webhookId": "wh-unit", "name": "unit-name-updated", "url": "https://example.invalid/unit",
						"workspace": "unit-workspace", "method": "POST", "contentType": "JSON", "headers": remoteHeaders, "lang": "en_US",
					}},
				}
			})
			r := alertWebhookUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			headersValue := func(headers map[string]string) tftypes.Value {
				elements := make(map[string]tftypes.Value, len(headers))
				for key, value := range headers {
					elements[key] = tftypes.NewValue(tftypes.String, value)
				}
				return tftypes.NewValue(objType.AttributeTypes["headers"], elements)
			}
			attributes := func(name string, headers tftypes.Value) map[string]interface{} {
				return map[string]interface{}{
					"id": "wh-unit", "name": name, "url": "https://example.invalid/unit", "workspace": "unit-workspace",
					"method": "POST", "content_type": "JSON", "headers": headers, "lang": "en_US",
				}
			}

			stateValue := subscriptionUnitObject(t, objType, attributes("unit-name", headersValue(originalHeaders)))
			plannedHeaders := headersValue(tc.plannedHeaders)
			planValue := subscriptionUnitObject(t, objType, attributes("unit-name-updated", plannedHeaders))
			configuredHeaders := tftypes.NewValue(objType.AttributeTypes["headers"], nil)
			if tc.configureHeaders {
				configuredHeaders = plannedHeaders
			}
			configValue := subscriptionUnitObject(t, objType, attributes("unit-name-updated", configuredHeaders))
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
			r.Update(context.Background(), fwresource.UpdateRequest{
				Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
				State:  tfsdk.State{Schema: resourceSchema, Raw: stateValue},
				Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
			}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
			}

			bodies := recorder.bodiesFor(http.MethodPatch)
			if len(bodies) != 1 {
				t.Fatalf("Update request count = %d, want 1", len(bodies))
			}
			headers, exists := bodies[0]["headers"]
			if exists != tc.wantHeadersInBody {
				t.Fatalf("Update request headers presence = %t, want %t; body=%#v", exists, tc.wantHeadersInBody, bodies[0])
			}
			if exists && len(headers.(map[string]interface{})) != 0 {
				t.Fatalf("Update request headers = %#v, want explicit empty map", headers)
			}
			if got := subscriptionUnitStringAttribute(t, resp.State, "name").ValueString(); got != "unit-name-updated" {
				t.Fatalf("state name = %q, want unit-name-updated", got)
			}
			var stateHeaders types.Map
			if diags := resp.State.GetAttribute(context.Background(), path.Root("headers"), &stateHeaders); diags.HasError() {
				t.Fatalf("reading state headers: %v", diags)
			}
			if len(stateHeaders.Elements()) != tc.wantStateHeaders {
				t.Fatalf("state headers = %#v, want %d entries", stateHeaders.Elements(), tc.wantStateHeaders)
			}
			if !tc.wantHeadersInBody {
				header, ok := stateHeaders.Elements()["X-Updated"].(types.String)
				if !ok || header.ValueString() != "two" {
					t.Fatalf("state headers = %#v, want preserved X-Updated=two", stateHeaders.Elements())
				}
			}
		})
	}
}

func TestUnitAlertWebhookCreateOutcomes(t *testing.T) {
	newPlan := func(t *testing.T, r fwresource.Resource) (fwschema.Schema, tfsdk.Plan) {
		t.Helper()
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"name": "unit-name", "url": "https://example.invalid/unit", "workspace": "unit-workspace",
			"method": "POST", "content_type": "JSON",
		})
		return resourceSchema, tfsdk.Plan{Schema: resourceSchema, Raw: planValue}
	}

	t.Run("redirectCreateIsUnknownAndNotReplayed", func(t *testing.T) {
		requests := 0
		apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			requests++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusFound)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "ResourceNotFound", "Message": "redirected"})
		}))
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, plan := newPlan(t, r)
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan.Raw}}
		r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, resp)
		if !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "server-side result of the write is unknown") {
			t.Fatalf("Create diagnostics = %v, want unknown write outcome", resp.Diagnostics)
		}
		if requests != 1 {
			t.Fatalf("Create request count = %d, want 1", requests)
		}
	})

	t.Run("preCancelledCreateIsNotUnknown", func(t *testing.T) {
		requests := 0
		apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			requests++
			w.WriteHeader(http.StatusInternalServerError)
		}))
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, plan := newPlan(t, r)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan.Raw}}
		r.Create(ctx, fwresource.CreateRequest{Plan: plan}, resp)
		if strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "server-side result of the write is unknown") {
			t.Fatalf("Create diagnostics = %v, must not mark a zero-request failure unknown", resp.Diagnostics)
		}
		if requests != 0 {
			t.Fatalf("Create request count = %d, want 0", requests)
		}
	})

	t.Run("postStartCancellationIsUnknown", func(t *testing.T) {
		requests := 0
		ctx, cancel := context.WithCancel(context.Background())
		apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			requests++
			cancel()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalUnknownError"})
		}))
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, plan := newPlan(t, r)
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan.Raw}}
		r.Create(ctx, fwresource.CreateRequest{Plan: plan}, resp)
		if !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "server-side result of the write is unknown") {
			t.Fatalf("Create diagnostics = %v, want unknown write outcome", resp.Diagnostics)
		}
		if requests != 1 {
			t.Fatalf("Create request count = %d, want 1", requests)
		}
	})

	for _, testCase := range []struct {
		name           string
		status         int
		response       map[string]interface{}
		rawResponse    string
		dropConnection bool
	}{
		{
			name:     "throttlingStatusIsUnknownAndNotReplayed",
			status:   http.StatusTooManyRequests,
			response: map[string]interface{}{"Code": "Throttling", "Message": "code: 429, Throttling"},
		},
		{
			name:     "explicitThrottlingCodeIsUnknownAndNotReplayed",
			status:   http.StatusBadRequest,
			response: map[string]interface{}{"Code": "Throttling", "Message": "the request was throttled"},
		},
		{
			name:     "serverErrorIsUnknownAndNotReplayed",
			status:   http.StatusServiceUnavailable,
			response: map[string]interface{}{"Code": "InternalUnknownError", "Message": "temporary server failure"},
		},
		{
			name:           "transportFailureIsUnknownAndNotReplayed",
			dropConnection: true,
		},
		{
			name:        "malformedSuccessIsUnknownAndNotReplayed",
			status:      http.StatusOK,
			rawResponse: `{"alertWebhookId":`,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var requests int32
			apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				atomic.AddInt32(&requests, 1)
				if testCase.dropConnection {
					hijacker, ok := w.(http.Hijacker)
					if !ok {
						t.Error("test server does not support hijacking")
						return
					}
					connection, _, err := hijacker.Hijack()
					if err == nil {
						_ = connection.Close()
					}
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(testCase.status)
				if testCase.rawResponse != "" {
					_, _ = w.Write([]byte(testCase.rawResponse))
					return
				}
				_ = json.NewEncoder(w).Encode(testCase.response)
			}))
			r := alertWebhookUnitResource(t, apiClient)
			resourceSchema, plan := newPlan(t, r)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan.Raw}}
			ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			r.Create(ctx, fwresource.CreateRequest{Plan: plan}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("expected Create to report the uncertain or failed outcome")
			}
			if !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "server-side result of the write is unknown") {
				t.Fatalf("Create diagnostics = %v, want unknown write outcome", resp.Diagnostics)
			}
			if got := atomic.LoadInt32(&requests); got != 1 {
				t.Fatalf("Create request count = %d, want exactly one", got)
			}
		})
	}
}

func TestUnitAlertWebhookCreateKeepsConfirmedIdentityAfterLateReadFailure(t *testing.T) {
	var posts int32
	var gets int32
	var deletes int32
	apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case http.MethodPost:
			atomic.AddInt32(&posts, 1)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"requestId": "req-create", "alertWebhookId": "wh-late"})
		case http.MethodDelete:
			atomic.AddInt32(&deletes, 1)
			w.WriteHeader(http.StatusNoContent)
		default:
			get := atomic.AddInt32(&gets, 1)
			if get == 1 {
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"requestId": "req-read-denied", "Code": "Forbidden", "Message": "temporary read denial"})
				return
			}
			if get == 2 {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"requestId": "req-read",
					"total":     1,
					"webhooks": []interface{}{map[string]interface{}{
						"webhookId": "wh-late", "name": "unit-name", "url": "https://example.invalid/unit",
						"workspace": "unit-workspace", "method": "POST", "contentType": "JSON",
					}},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"requestId": "req-absent", "webhooks": []interface{}{}})
		}
	}))
	r := alertWebhookUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"name": "unit-name", "url": "https://example.invalid/unit", "workspace": "unit-workspace",
		"method": "POST", "content_type": "JSON",
	})
	createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, createResp)
	if !createResp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", createResp.Diagnostics), "after create") {
		t.Fatalf("Create diagnostics = %v, want the confirmed-ID late Read failure", createResp.Diagnostics)
	}
	if got := subscriptionUnitStringAttribute(t, createResp.State, "id").ValueString(); got != "wh-late" {
		t.Fatalf("state ID after late failure = %q, want wh-late", got)
	}

	readResp := &fwresource.ReadResponse{State: createResp.State}
	r.Read(context.Background(), fwresource.ReadRequest{State: createResp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read after recovering the confirmed ID returned diagnostics: %v", readResp.Diagnostics)
	}
	if got := subscriptionUnitStringAttribute(t, readResp.State, "id").ValueString(); got != "wh-late" {
		t.Fatalf("state ID after refresh = %q, want wh-late", got)
	}

	deleteResp := &fwresource.DeleteResponse{State: readResp.State}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: readResp.State}, deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete after recovering the confirmed ID returned diagnostics: %v", deleteResp.Diagnostics)
	}
	if got := atomic.LoadInt32(&posts); got != 1 {
		t.Fatalf("Create request count = %d, want exactly one", got)
	}
	if got := atomic.LoadInt32(&deletes); got != 1 {
		t.Fatalf("Delete request count = %d, want exactly one", got)
	}
	if got := atomic.LoadInt32(&gets); got != 3 {
		t.Fatalf("Read request count = %d, want failed create-read, refresh, and delete confirmation", got)
	}
}

func TestUnitAlertWebhookRedirectDoesNotEraseState(t *testing.T) {
	newState := func(t *testing.T, r fwresource.Resource) (fwschema.Schema, tfsdk.State) {
		t.Helper()
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id": "wh-target", "name": "target", "url": "https://example.invalid/target", "method": "POST", "content_type": "JSON",
		})
		return resourceSchema, tfsdk.State{Schema: resourceSchema, Raw: stateValue}
	}
	newClient := func(t *testing.T) *connectivity.AliyunClient {
		t.Helper()
		return subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusFound)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "ResourceNotFound", "Message": "redirected"})
		}))
	}

	t.Run("read", func(t *testing.T) {
		r := alertWebhookUnitResource(t, newClient(t))
		_, state := newState(t, r)
		resp := &fwresource.ReadResponse{State: state}
		r.Read(context.Background(), fwresource.ReadRequest{State: state}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected 302 ResourceNotFound to remain an error")
		}
		if resp.State.Raw.IsNull() {
			t.Fatal("302 ResourceNotFound removed state")
		}
	})

	t.Run("delete", func(t *testing.T) {
		r := alertWebhookUnitResource(t, newClient(t))
		_, state := newState(t, r)
		resp := &fwresource.DeleteResponse{State: state}
		r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected 302 ResourceNotFound to remain an error")
		}
	})
}

func TestUnitAlertWebhookReadPaginationAndIdentity(t *testing.T) {
	t.Run("laterPageHit", func(t *testing.T) {
		pages := []string{}
		apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			page := req.URL.Query().Get("pageNumber")
			pages = append(pages, page)
			w.Header().Set("Content-Type", "application/json")
			if page != "1" && page != "2" {
				t.Errorf("unexpected page %s", page)
				return
			}
			if page == "1" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"total": 2,
					"webhooks": []interface{}{map[string]interface{}{
						"webhookId": "wh-other", "name": "other", "url": "https://example.invalid/other", "method": "POST", "contentType": "JSON",
					}},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"total": 2,
				"webhooks": []interface{}{map[string]interface{}{
					"webhookId": "wh-target", "name": "target", "url": "https://example.invalid/target", "method": "POST", "contentType": "JSON",
				}},
			})
		}))
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id": "wh-target", "name": "target", "url": "https://example.invalid/target", "method": "POST", "content_type": "JSON",
		})
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
		}
		if strings.Join(pages, ",") != "1,2" {
			t.Fatalf("requested pages = %v, want [1 2]", pages)
		}
		if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != "wh-target" {
			t.Fatalf("state ID = %q, want wh-target", got)
		}
	})

	t.Run("exhaustedMiss", func(t *testing.T) {
		pages := []string{}
		apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			query := req.URL.Query()
			pages = append(pages, query.Get("pageNumber"))
			if query.Get("webhookIds") != `["wh-target"]` || query.Get("pageSize") != "1" {
				t.Errorf("unexpected ListAlertWebhooks query: %s", req.URL.RawQuery)
			}
			w.Header().Set("Content-Type", "application/json")
			switch query.Get("pageNumber") {
			case "1":
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"total":    2,
					"webhooks": []interface{}{map[string]interface{}{"webhookId": "wh-other", "name": "other", "url": "https://example.invalid/other"}},
				})
			case "2":
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"webhooks": []interface{}{}})
			default:
				t.Errorf("unexpected extra page %s", query.Get("pageNumber"))
			}
		}))
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id": "wh-target", "name": "target", "url": "https://example.invalid/target", "method": "POST", "content_type": "JSON",
		})
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
		}
		if strings.Join(pages, ",") != "1,2" {
			t.Fatalf("requested pages = %v, want [1 2]", pages)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatal("an exhausted search without the target must remove state")
		}
	})

	t.Run("unrelatedObjectNotBound", func(t *testing.T) {
		apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if req.URL.Query().Get("pageNumber") == "1" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"webhooks": []interface{}{map[string]interface{}{"webhookId": "wh-other", "name": "other", "url": "https://example.invalid/other"}}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"webhooks": []interface{}{}})
		}))
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{"id": "wh-target", "name": "target", "url": "https://example.invalid/target"})
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatal("an unrelated ListAlertWebhooks result must not be bound to state")
		}
	})

	t.Run("absentRemovesState", func(t *testing.T) {
		apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"webhooks": []interface{}{}})
		}))
		r := alertWebhookUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{"id": "wh-target", "name": "target", "url": "https://example.invalid/target"})
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatal("expected an empty exact-id result to remove state")
		}
	})
}
