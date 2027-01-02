package cr_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	crsvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cr"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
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

const crPrivateLinkEndpointServiceResourceId = "alicloud_cr_private_link_endpoint_service.default"

func TestAccAliCloudCRPrivateLinkEndpointService_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-cr-pls-%d", rand)
	var originalId, originalServiceId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCRPrivateLinkEndpointServiceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCRPrivateLinkEndpointServiceConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(crPrivateLinkEndpointServiceResourceId, "id"),
					resource.TestCheckResourceAttrPair(crPrivateLinkEndpointServiceResourceId, "instance_id", "alicloud_cr_ee_instance.default", "id"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServiceResourceId, "module_name", "Registry"),
					resource.TestCheckResourceAttrSet(crPrivateLinkEndpointServiceResourceId, "service_id"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServiceResourceId, "status", "RUNNING"),
					resource.TestCheckResourceAttrSet(crPrivateLinkEndpointServiceResourceId, "region_id"),
					resource.TestCheckResourceAttrSet(crPrivateLinkEndpointServiceResourceId, "zones.#"),
					resource.TestCheckResourceAttrSet(crPrivateLinkEndpointServiceResourceId, "create_time"),
					resource.TestCheckResourceAttrSet(crPrivateLinkEndpointServiceResourceId, "modify_time"),
					testAccCRPrivateLinkEndpointServiceCaptureIdentity(&originalId, &originalServiceId),
				),
			},
			{
				ResourceName:      crPrivateLinkEndpointServiceResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccCRPrivateLinkEndpointServiceReplacementConfig(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(crPrivateLinkEndpointServiceResourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(crPrivateLinkEndpointServiceResourceId, "instance_id", "alicloud_cr_ee_instance.replacement", "id"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServiceResourceId, "status", "RUNNING"),
					testAccCRPrivateLinkEndpointServiceCheckReplacement(&originalId, &originalServiceId),
				),
			},
			{
				ResourceName:      crPrivateLinkEndpointServiceResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudCRPrivateLinkEndpointService_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-cr-pls-complete-%d", rand)
	var originalId, originalServiceId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCRPrivateLinkEndpointServiceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCRPrivateLinkEndpointServiceCompleteConfig(name, "20m", "21m", "22m"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServiceResourceId, "timeouts.create", "20m"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServiceResourceId, "timeouts.read", "21m"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServiceResourceId, "timeouts.delete", "22m"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServiceResourceId, "status", "RUNNING"),
					testAccCRPrivateLinkEndpointServiceCaptureIdentity(&originalId, &originalServiceId),
				),
			},
			{
				ResourceName:            crPrivateLinkEndpointServiceResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccCRPrivateLinkEndpointServiceCompleteConfig(name, "20m", "23m", "22m"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(crPrivateLinkEndpointServiceResourceId, plancheck.ResourceActionUpdate),
					},
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServiceResourceId, "timeouts.create", "20m"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServiceResourceId, "timeouts.read", "23m"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServiceResourceId, "timeouts.delete", "22m"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServiceResourceId, "status", "RUNNING"),
					testAccCRPrivateLinkEndpointServiceCheckTimeoutsOnlyUpdate(&originalId, &originalServiceId),
				),
			},
			{
				ResourceName:            crPrivateLinkEndpointServiceResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccCRPrivateLinkEndpointServiceConfig(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(crPrivateLinkEndpointServiceResourceId, plancheck.ResourceActionUpdate),
					},
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(crPrivateLinkEndpointServiceResourceId, "timeouts.create"),
					resource.TestCheckNoResourceAttr(crPrivateLinkEndpointServiceResourceId, "timeouts.read"),
					resource.TestCheckNoResourceAttr(crPrivateLinkEndpointServiceResourceId, "timeouts.delete"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServiceResourceId, "status", "RUNNING"),
					testAccCRPrivateLinkEndpointServiceCheckTimeoutsOnlyUpdate(&originalId, &originalServiceId),
				),
			},
			{
				ResourceName:            crPrivateLinkEndpointServiceResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

func testAccCRPrivateLinkEndpointServiceCompleteConfig(name, createTimeout, readTimeout, deleteTimeout string) string {
	config := testAccCRPrivateLinkEndpointServiceConfig(name)
	timeoutConfig := fmt.Sprintf(`  module_name = "Registry"
  timeouts {
    create = %q
    read   = %q
    delete = %q
  }
`, createTimeout, readTimeout, deleteTimeout)
	return strings.Replace(config, "  module_name = \"Registry\"\n", timeoutConfig, 1)
}

func testAccCRPrivateLinkEndpointServiceCheckTimeoutsOnlyUpdate(originalId, originalServiceId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[crPrivateLinkEndpointServiceResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", crPrivateLinkEndpointServiceResourceId)
		}
		if *originalId == "" || *originalServiceId == "" {
			return fmt.Errorf("original endpoint service identity was not captured before the change")
		}
		if rs.Primary.ID != *originalId {
			return fmt.Errorf("timeouts-only update id = %q, want unchanged id %q", rs.Primary.ID, *originalId)
		}
		if serviceId := rs.Primary.Attributes["service_id"]; serviceId != *originalServiceId {
			return fmt.Errorf("timeouts-only update service_id = %q, want unchanged id %q", serviceId, *originalServiceId)
		}
		return nil
	}
}

func testAccCRPrivateLinkEndpointServiceDescribe(client *tfclient.AliyunClient, id string) (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return crsvc.NewPrivateLinkService(client).DescribePrivateLinkEndpointService(ctx, id)
}

func testAccCRPrivateLinkEndpointServiceCaptureIdentity(id, serviceId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[crPrivateLinkEndpointServiceResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", crPrivateLinkEndpointServiceResourceId)
		}
		*id = rs.Primary.ID
		*serviceId = rs.Primary.Attributes["service_id"]
		if *id == "" || *serviceId == "" {
			return fmt.Errorf("captured empty endpoint service identity: id=%q service_id=%q", *id, *serviceId)
		}
		return nil
	}
}

func testAccCRPrivateLinkEndpointServiceCheckReplacement(originalId, originalServiceId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[crPrivateLinkEndpointServiceResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", crPrivateLinkEndpointServiceResourceId)
		}
		if *originalId == "" || *originalServiceId == "" {
			return fmt.Errorf("original endpoint service identity was not captured before replacement")
		}
		if rs.Primary.ID == "" || rs.Primary.ID == *originalId {
			return fmt.Errorf("replacement id = %q, want a new non-empty id different from %q", rs.Primary.ID, *originalId)
		}
		if serviceId := rs.Primary.Attributes["service_id"]; serviceId == "" || serviceId == *originalServiceId {
			return fmt.Errorf("replacement service_id = %q, want a new non-empty id different from %q", serviceId, *originalServiceId)
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		_, err := testAccCRPrivateLinkEndpointServiceDescribe(client, *originalId)
		if err == nil {
			return fmt.Errorf("original endpoint service %s still exists after replacement", *originalId)
		}
		if !errs.IsProviderNotFound(err) {
			return fmt.Errorf("describing original endpoint service %s failed: %s", *originalId, err)
		}
		return nil
	}
}

func testAccCheckCRPrivateLinkEndpointServiceDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cr_private_link_endpoint_service" {
			continue
		}
		_, err := testAccCRPrivateLinkEndpointServiceDescribe(client, rs.Primary.ID)
		if err == nil {
			return fmt.Errorf("CR PrivateLink endpoint service %s still exists", rs.Primary.ID)
		}
		if !errs.IsProviderNotFound(err) {
			return fmt.Errorf("describing CR PrivateLink endpoint service %s failed: %s", rs.Primary.ID, err)
		}
	}
	return nil
}

func testAccCRPrivateLinkEndpointServiceConfig(name string) string {
	return testAccCRPrivateLinkEndpointServiceConfigWithInstance(name, "default", false)
}

func testAccCRPrivateLinkEndpointServiceReplacementConfig(name string) string {
	return testAccCRPrivateLinkEndpointServiceConfigWithInstance(name, "replacement", true)
}

func testAccCRPrivateLinkEndpointServiceConfigWithInstance(name, instanceResource string, includeReplacement bool) string {
	replacementResource := ""
	if includeReplacement {
		replacementResource = `
resource "alicloud_cr_ee_instance" "replacement" {
  payment_type   = "Subscription"
  period         = 1
  renewal_status = "ManualRenewal"
  instance_type  = "Advanced"
  instance_name  = "${var.name}-replacement"
}
`
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cr_ee_instance" "default" {
  payment_type   = "Subscription"
  period         = 1
  renewal_status = "ManualRenewal"
  instance_type  = "Advanced"
  instance_name  = var.name
}
%s
resource "alicloud_cr_private_link_endpoint_service" "default" {
  instance_id = alicloud_cr_ee_instance.%s.id
  module_name = "Registry"
}
`, name, replacementResource, instanceResource)
}

func TestUnitCRPrivateLinkEndpointServiceTimeouts(t *testing.T) {
	r := crsvc.NewPrivateLinkEndpointServiceResource()
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	block, ok := resourceSchema.Blocks["timeouts"].(fwschema.SingleNestedBlock)
	if !ok {
		t.Fatalf("timeouts block has type %T, want schema.SingleNestedBlock", resourceSchema.Blocks["timeouts"])
	}
	if len(block.Attributes) != 3 {
		t.Fatalf("timeouts has %d attributes, want create/read/delete only", len(block.Attributes))
	}
	if _, ok := block.Attributes["update"]; ok {
		t.Fatal("timeouts.update must not be declared without an update API")
	}

	nullState := tfsdk.State{Schema: resourceSchema, Raw: crPrivateLinkUnitValue(objectType, nil)}
	nullTimeouts := crPrivateLinkUnitStateTimeouts(t, nullState)
	if got, diags := nullTimeouts.Create(context.Background(), 15*time.Minute); diags.HasError() || got != 15*time.Minute {
		t.Fatalf("default create timeout = %s (diags %v), want 15m", got, diags)
	}
	if got, diags := nullTimeouts.Read(context.Background(), 15*time.Minute); diags.HasError() || got != 15*time.Minute {
		t.Fatalf("default read timeout = %s (diags %v), want 15m", got, diags)
	}
	if got, diags := nullTimeouts.Delete(context.Background(), 15*time.Minute); diags.HasError() || got != 15*time.Minute {
		t.Fatalf("default delete timeout = %s (diags %v), want 15m", got, diags)
	}

	configuredState := tfsdk.State{Schema: resourceSchema, Raw: crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"timeouts": crPrivateLinkUnitRawTimeouts(t, objectType, map[string]string{"create": "2m", "read": "3m", "delete": "4m"}),
	})}
	configured := crPrivateLinkUnitStateTimeouts(t, configuredState)
	if got, diags := configured.Create(context.Background(), time.Minute); diags.HasError() || got != 2*time.Minute {
		t.Fatalf("custom create timeout = %s (diags %v), want 2m", got, diags)
	}
	if got, diags := configured.Read(context.Background(), time.Minute); diags.HasError() || got != 3*time.Minute {
		t.Fatalf("custom read timeout = %s (diags %v), want 3m", got, diags)
	}
	if got, diags := configured.Delete(context.Background(), time.Minute); diags.HasError() || got != 4*time.Minute {
		t.Fatalf("custom delete timeout = %s (diags %v), want 4m", got, diags)
	}

	updateState := tfsdk.State{Schema: resourceSchema, Raw: crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"id":       tftypes.NewValue(tftypes.String, "cri-unit:creps-unit"),
		"timeouts": crPrivateLinkUnitRawTimeouts(t, objectType, map[string]string{"create": "2m", "read": "3m", "delete": "4m"}),
	})}
	updatePlan := tfsdk.Plan{Schema: resourceSchema, Raw: crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"id":       tftypes.NewValue(tftypes.String, "cri-unit:creps-unit"),
		"timeouts": crPrivateLinkUnitRawTimeouts(t, objectType, map[string]string{"create": "5m", "read": "6m", "delete": "7m"}),
	})}
	updateResp := fwresource.UpdateResponse{State: updateState}
	r.Update(context.Background(), fwresource.UpdateRequest{Plan: updatePlan, State: updateState}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("timeouts-only Update returned diagnostics: %v", updateResp.Diagnostics)
	}
	if got := crPrivateLinkUnitStateString(t, updateResp.State, "id"); got != "cri-unit:creps-unit" {
		t.Fatalf("timeouts-only Update state id = %q, want the original id", got)
	}
	updated := crPrivateLinkUnitStateTimeouts(t, updateResp.State)
	if got, diags := updated.Delete(context.Background(), time.Minute); diags.HasError() || got != 7*time.Minute {
		t.Fatalf("updated delete timeout = %s (diags %v), want 7m", got, diags)
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateHonorsConfiguredTimeout(t *testing.T) {
	var createCalls atomic.Int32
	var listCalls atomic.Int32
	cancelled := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Form.Get("Action") {
		case "CreatePrivateLinkEndpointService":
			createCalls.Add(1)
			<-r.Context().Done()
			cancelled <- struct{}{}
			return
		case "ListPrivateLinkEndpointServices":
			listCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Services":[]}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	r := crPrivateLinkUnitResource(t, crPrivateLinkUnitClientForEndpoint(t, server.URL))
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
		"timeouts":    crPrivateLinkUnitRawTimeouts(t, objectType, map[string]string{"create": "150ms"}),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	start := time.Now()
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail when its configured timeout expires")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("Create returned after %v, want the custom 150ms timeout to cancel the RPC", elapsed)
	}
	select {
	case <-cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("the in-flight Create request was not cancelled by the configured timeout")
	}
	if got := createCalls.Load(); got != 1 {
		t.Fatalf("CreatePrivateLinkEndpointService calls = %d, want no write replay", got)
	}
	if got := listCalls.Load(); got != 0 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 0 after the shared budget expired", got)
	}
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("Create diagnostics = %v, want one unresolved create error", resp.Diagnostics)
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "terraform import") || !strings.Contains(detail, "context deadline exceeded") {
		t.Fatalf("Create error detail = %q, want import guidance and the operation deadline", detail)
	}
	configured := crPrivateLinkUnitStateTimeouts(t, resp.State)
	if got, diags := configured.Create(context.Background(), time.Minute); diags.HasError() || got != 150*time.Millisecond {
		t.Fatalf("state create timeout = %s (diags %v), want 150ms preserved", got, diags)
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateUnresolvedWhenListUsesRemainingTimeout(t *testing.T) {
	var createCalls atomic.Int32
	var listCalls atomic.Int32
	listCancelled := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Form.Get("Action") {
		case "CreatePrivateLinkEndpointService":
			createCalls.Add(1)
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("<html>gateway replaced the response</html>"))
		case "ListPrivateLinkEndpointServices":
			listCalls.Add(1)
			<-r.Context().Done()
			listCancelled <- struct{}{}
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	r := crPrivateLinkUnitResource(t, crPrivateLinkUnitClientForEndpoint(t, server.URL))
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
		"timeouts":    crPrivateLinkUnitRawTimeouts(t, objectType, map[string]string{"create": "150ms"}),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("Create diagnostics = %v, want one unresolved create error", resp.Diagnostics)
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "terraform import") || !strings.Contains(detail, "context deadline exceeded") {
		t.Fatalf("Create error detail = %q, want import guidance and the operation deadline", detail)
	}
	if got := createCalls.Load(); got != 1 {
		t.Fatalf("CreatePrivateLinkEndpointService calls = %d, want no write replay", got)
	}
	if got := listCalls.Load(); got != 1 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want one in-flight reconciliation attempt", got)
	}
	select {
	case <-listCancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("the in-flight List request was not cancelled by the shared operation timeout")
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateWaitFailurePreservesState(t *testing.T) {
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "CreatePrivateLinkEndpointService":
			return http.StatusOK, "application/json", `{"ServiceId":"creps-partial"}`
		case "GetPrivateLinkEndpointService":
			return http.StatusOK, "application/json", `{"ServiceId":"creps-partial","Status":"FAILED"}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
		"timeouts":    crPrivateLinkUnitRawTimeouts(t, objectType, map[string]string{"create": "2m", "read": "3m", "delete": "4m"}),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must report the FAILED wait result")
	}
	for name, expected := range map[string]string{
		"id":          "cri-unit:creps-partial",
		"instance_id": "cri-unit",
		"module_name": "Registry",
		"service_id":  "creps-partial",
		"region_id":   "cn-hangzhou",
	} {
		if got := crPrivateLinkUnitStateString(t, resp.State, name); got != expected {
			t.Fatalf("state %s = %q, want %q", name, got, expected)
		}
	}
	configured := crPrivateLinkUnitStateTimeouts(t, resp.State)
	if got, diags := configured.Create(context.Background(), time.Minute); diags.HasError() || got != 2*time.Minute {
		t.Fatalf("partial state create timeout = %s (diags %v), want 2m preserved", got, diags)
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateReconcilesUnverifiableResponse(t *testing.T) {
	cases := []struct {
		name        string
		status      int
		contentType string
		body        string
	}{
		{name: "unreadable 2xx", status: http.StatusOK, contentType: "text/html", body: "<html>gateway replaced the response</html>"},
		{name: "undecodable 5xx", status: http.StatusInternalServerError, contentType: "text/html", body: "<html>bad gateway</html>"},
		{name: "body timeout code", status: http.StatusOK, contentType: "application/json", body: `{"Code":"SocketTimeout.Exception","Message":"upstream request timed out"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var listCalls atomic.Int32
			client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
				switch action {
				case "CreatePrivateLinkEndpointService":
					return tc.status, tc.contentType, tc.body
				case "ListPrivateLinkEndpointServices":
					listCalls.Add(1)
					return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-reconciled","ModuleName":"Registry","Status":"RUNNING","InstanceId":"cri-unit"}]}`
				case "GetPrivateLinkEndpointService":
					return http.StatusOK, "application/json", `{"ServiceId":"creps-reconciled","ModuleName":"Registry","Status":"RUNNING","InstanceId":"cri-unit"}`
				default:
					t.Errorf("unexpected action %q", action)
					return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
				}
			})
			r := crPrivateLinkUnitResource(t, client)
			resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
			planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
				"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
				"module_name": tftypes.NewValue(tftypes.String, "Registry"),
				"timeouts":    crPrivateLinkUnitRawTimeouts(t, objectType, map[string]string{"create": "2m", "read": "3m", "delete": "4m"}),
			})
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
			}
			if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "cri-unit:creps-reconciled" {
				t.Fatalf("state id = %q, want cri-unit:creps-reconciled", got)
			}
			if got := crPrivateLinkUnitStateString(t, resp.State, "module_name"); got != "Registry" {
				t.Fatalf("state module_name = %q, want Registry", got)
			}
			configured := crPrivateLinkUnitStateTimeouts(t, resp.State)
			if got, diags := configured.Create(context.Background(), time.Minute); diags.HasError() || got != 2*time.Minute {
				t.Fatalf("Create state create timeout = %s (diags %v), want 2m preserved", got, diags)
			}
			if got := listCalls.Load(); got != 1 {
				t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 1", got)
			}
		})
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateRejectedDoesNotReconcile(t *testing.T) {
	var createCalls, listCalls atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "CreatePrivateLinkEndpointService":
			createCalls.Add(1)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter.InstanceId","Message":"The specified parameter InstanceId value is not valid."}`
		case "ListPrivateLinkEndpointServices":
			listCalls.Add(1)
			return http.StatusOK, "application/json", `{"Services":[]}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("a rejected create must report an error diagnostic")
	}
	if got := createCalls.Load(); got != 1 {
		t.Fatalf("CreatePrivateLinkEndpointService calls = %d, want 1 for a permanent rejection", got)
	}
	if got := listCalls.Load(); got != 0 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 0 for an explicit rejection", got)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("state id = %q, want empty after a rejected create", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateReconcilesWhenListLags(t *testing.T) {
	var listCalls atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "CreatePrivateLinkEndpointService":
			return http.StatusInternalServerError, "text/html", "<html>gateway replaced the response</html>"
		case "ListPrivateLinkEndpointServices":
			if listCalls.Add(1) == 1 {
				return http.StatusOK, "application/json", `{"Services":[]}`
			}
			return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-late","ModuleName":"Registry","Status":"RUNNING","InstanceId":"cri-unit"}]}`
		case "GetPrivateLinkEndpointService":
			return http.StatusOK, "application/json", `{"ServiceId":"creps-late","ModuleName":"Registry","Status":"RUNNING","InstanceId":"cri-unit"}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "cri-unit:creps-late" {
		t.Fatalf("state id = %q, want cri-unit:creps-late", got)
	}
	if got := listCalls.Load(); got != 2 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 2 reconciliation attempts", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateUnresolvedReportsImportGuidance(t *testing.T) {
	var listCalls atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "CreatePrivateLinkEndpointService":
			return http.StatusInternalServerError, "text/html", "<html>gateway replaced the response</html>"
		case "ListPrivateLinkEndpointServices":
			listCalls.Add(1)
			return http.StatusOK, "application/json", `{"Services":[]}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("Create diagnostics = %v, want one unresolved create error", resp.Diagnostics)
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "terraform import") {
		t.Fatalf("Create error detail = %q, want import guidance", detail)
	}
	if got := listCalls.Load(); got < 1 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want at least one reconciliation attempt", got)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("state id = %q, want empty when the identity is unresolved", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateReconcileFailsFastOnPermanentListError(t *testing.T) {
	var listCalls atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "CreatePrivateLinkEndpointService":
			return http.StatusInternalServerError, "text/html", "<html>gateway replaced the response</html>"
		case "ListPrivateLinkEndpointServices":
			listCalls.Add(1)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter.InstanceId","Message":"The specified parameter InstanceId value is not valid."}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("Create diagnostics = %v, want one error", resp.Diagnostics)
	}
	detail := resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "InvalidParameter.InstanceId") {
		t.Fatalf("Create error detail = %q, want the permanent rejection code surfaced", detail)
	}
	if !strings.Contains(detail, "terraform import") || !strings.Contains(detail, "may have been applied") {
		t.Fatalf("Create error detail = %q, want the unknown write and import guidance", detail)
	}
	if strings.Contains(detail, "Datasource alicloud_cr_private_link_endpoint_services") {
		t.Fatalf("Create error detail = %q, must not use the data source error prefix", detail)
	}
	if !strings.Contains(detail, "Resource alicloud_cr_private_link_endpoint_service") {
		t.Fatalf("Create error detail = %q, want the resource error prefix", detail)
	}
	if got := listCalls.Load(); got != 1 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 1 (a permanent list error must fail fast)", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateAmbiguousReconcileFailsFast(t *testing.T) {
	var listCalls atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "CreatePrivateLinkEndpointService":
			return http.StatusInternalServerError, "text/html", "<html>gateway replaced the response</html>"
		case "ListPrivateLinkEndpointServices":
			listCalls.Add(1)
			return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-a","ModuleName":"Registry","Status":"RUNNING","InstanceId":"cri-unit"},{"ServiceId":"creps-b","ModuleName":"Registry","Status":"RUNNING","InstanceId":"cri-unit"}]}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("Create diagnostics = %v, want one error", resp.Diagnostics)
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "2 endpoint services for module Registry") || !strings.Contains(detail, "terraform import") || !strings.Contains(detail, "creps-a, creps-b") {
		t.Fatalf("Create error detail = %q, want the ambiguous matches named with import guidance", detail)
	}
	if got := listCalls.Load(); got != 1 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 1 (an ambiguous match must fail fast)", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateDecodable408Reconciles(t *testing.T) {
	var listCalls atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "CreatePrivateLinkEndpointService":
			return http.StatusRequestTimeout, "application/json", `{"Code":"RequestTimeout","Message":"the request timed out"}`
		case "ListPrivateLinkEndpointServices":
			listCalls.Add(1)
			return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-408","ModuleName":"Registry","Status":"RUNNING","InstanceId":"cri-unit"}]}`
		case "GetPrivateLinkEndpointService":
			return http.StatusOK, "application/json", `{"ServiceId":"creps-408","ModuleName":"Registry","Status":"RUNNING","InstanceId":"cri-unit"}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "cri-unit:creps-408" {
		t.Fatalf("state id = %q, want cri-unit:creps-408", got)
	}
	if got := listCalls.Load(); got != 1 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 1 reconciliation", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceReadRejectsForeignRegionState(t *testing.T) {
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		t.Errorf("Read must not call %q when the recorded region differs from the provider region", action)
		return http.StatusOK, "application/json", `{}`
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	stateValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "cri-unit:creps-unit"),
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
		"region_id":   tftypes.NewValue(tftypes.String, "cn-beijing"),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("Read diagnostics = %v, want one region mismatch error", resp.Diagnostics)
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "cn-beijing") || !strings.Contains(detail, "cn-hangzhou") {
		t.Fatalf("Read error detail = %q, want both regions named", detail)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "cri-unit:creps-unit" {
		t.Fatalf("state id = %q, want the recorded id kept", got)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "region_id"); got != "cn-beijing" {
		t.Fatalf("state region_id = %q, want cn-beijing kept", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceDeleteRejectsForeignRegionState(t *testing.T) {
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		t.Errorf("Delete must not call %q when the recorded region differs from the provider region", action)
		return http.StatusOK, "application/json", `{}`
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	stateValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "cri-unit:creps-unit"),
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
		"region_id":   tftypes.NewValue(tftypes.String, "cn-beijing"),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("Delete diagnostics = %v, want one region mismatch error", resp.Diagnostics)
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "cn-beijing") || !strings.Contains(detail, "cn-hangzhou") {
		t.Fatalf("Delete error detail = %q, want both regions named", detail)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "cri-unit:creps-unit" {
		t.Fatalf("state id = %q, want the recorded id kept", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceAcceptsNumericSuccessCode(t *testing.T) {
	for _, code := range []string{`200`, `0`} {
		t.Run("Code="+code, func(t *testing.T) {
			client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
				switch action {
				case "CreatePrivateLinkEndpointService":
					return http.StatusOK, "application/json", fmt.Sprintf(`{"ServiceId":"creps-numeric","Code":%s,"Message":"success"}`, code)
				case "GetPrivateLinkEndpointService":
					return http.StatusOK, "application/json", `{"ServiceId":"creps-numeric","Status":"RUNNING","InstanceId":"cri-unit","Code":200}`
				case "ListPrivateLinkEndpointServices":
					return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-numeric","ModuleName":"Registry","Status":"RUNNING"}],"Code":200}`
				default:
					t.Errorf("unexpected action %q", action)
					return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
				}
			})
			service := crsvc.NewPrivateLinkService(client)
			id, err := service.CreatePrivateLinkEndpointService(context.Background(), "cri-unit", "Registry")
			if err != nil {
				t.Fatalf("CreatePrivateLinkEndpointService error = %v, want the numeric success Code accepted", err)
			}
			if id != "creps-numeric" {
				t.Fatalf("CreatePrivateLinkEndpointService id = %q, want creps-numeric", id)
			}
			objects, err := service.ListPrivateLinkEndpointServices(context.Background(), "cri-unit")
			if err != nil {
				t.Fatalf("ListPrivateLinkEndpointServices error = %v, want the numeric success Code accepted", err)
			}
			if len(objects) != 1 {
				t.Fatalf("ListPrivateLinkEndpointServices returned %d objects, want 1", len(objects))
			}
			if _, err := service.DescribePrivateLinkEndpointService(context.Background(), "cri-unit:creps-numeric"); err != nil {
				t.Fatalf("DescribePrivateLinkEndpointService error = %v, want the numeric success Code accepted", err)
			}
		})
	}
}

func TestUnitCRPrivateLinkEndpointServiceRejectsNumericFailureCode(t *testing.T) {
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		return http.StatusOK, "application/json", `{"Code":500,"Message":"backend failure"}`
	})
	service := crsvc.NewPrivateLinkService(client)
	if _, err := service.DescribePrivateLinkEndpointService(context.Background(), "cri-unit:creps-unit"); err == nil {
		t.Fatal("DescribePrivateLinkEndpointService must report a non-success numeric Code as an error")
	} else if !strings.Contains(err.Error(), "500") {
		t.Fatalf("DescribePrivateLinkEndpointService error = %v, want the numeric code surfaced", err)
	}
}

func TestUnitCRPrivateLinkEndpointServiceReadKeepsModuleNameWithoutEcho(t *testing.T) {
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		if action != "GetPrivateLinkEndpointService" {
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
		return http.StatusOK, "application/json", `{"ServiceId":"creps-unit","Status":"RUNNING","InstanceId":"cri-unit"}`
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	stateValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "cri-unit:creps-unit"),
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
		"timeouts":    crPrivateLinkUnitRawTimeouts(t, objectType, map[string]string{"create": "2m", "read": "3m", "delete": "4m"}),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "module_name"); got != "Registry" {
		t.Fatalf("state module_name = %q, want the prior state value Registry", got)
	}
	configured := crPrivateLinkUnitStateTimeouts(t, resp.State)
	if got, diags := configured.Read(context.Background(), time.Minute); diags.HasError() || got != 3*time.Minute {
		t.Fatalf("Read state read timeout = %s (diags %v), want 3m preserved", got, diags)
	}
}

func TestUnitCRPrivateLinkEndpointServiceEscapedIDRoundTrip(t *testing.T) {
	const instanceID = `cri:blue\east`
	const serviceID = `creps:green\west`
	const expectedID = `cri\:blue\\east:creps\:green\\west`
	var deleted atomic.Bool
	var actions []string
	client := crPrivateLinkUnitClientWithRequest(t, func(r *http.Request) (int, string, string) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		if got := r.Form.Get("InstanceId"); got != instanceID {
			t.Errorf("%s InstanceId = %q, want original %q", action, got, instanceID)
		}
		switch action {
		case "CreatePrivateLinkEndpointService":
			if got := r.Form.Get("ModuleName"); got != "Registry" {
				t.Errorf("Create ModuleName = %q, want Registry", got)
			}
			return http.StatusOK, "application/json", fmt.Sprintf(`{"ServiceId":%q}`, serviceID)
		case "GetPrivateLinkEndpointService":
			if got := r.Form.Get("ServiceId"); got != serviceID {
				t.Errorf("Get ServiceId = %q, want original %q", got, serviceID)
			}
			if deleted.Load() {
				return http.StatusNotFound, "application/json", `{"Code":"EndpointService.NotFound","Message":"not found"}`
			}
			return http.StatusOK, "application/json", fmt.Sprintf(`{"ServiceId":%q,"InstanceId":%q,"ModuleName":"Registry","Status":"RUNNING"}`, serviceID, instanceID)
		case "DeletePrivateLinkEndpointService":
			if got := r.Form.Get("ServiceId"); got != serviceID {
				t.Errorf("Delete ServiceId = %q, want original %q", got, serviceID)
			}
			deleted.Store(true)
			return http.StatusOK, "application/json", `{"Code":"success"}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, instanceID),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", createResp.Diagnostics)
	}
	if got := crPrivateLinkUnitStateString(t, createResp.State, "id"); got != expectedID {
		t.Fatalf("state id = %q, want escaped id %q", got, expectedID)
	}
	if got := crPrivateLinkUnitStateString(t, createResp.State, "instance_id"); got != instanceID {
		t.Fatalf("state instance_id = %q, want original %q", got, instanceID)
	}
	if got := crPrivateLinkUnitStateString(t, createResp.State, "service_id"); got != serviceID {
		t.Fatalf("state service_id = %q, want original %q", got, serviceID)
	}

	importer := r.(fwresource.ResourceWithImportState)
	importResp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: crPrivateLinkUnitValue(objectType, nil)}}
	importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: expectedID}, importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState returned diagnostics: %v", importResp.Diagnostics)
	}
	readResp := &fwresource.ReadResponse{State: importResp.State}
	r.Read(context.Background(), fwresource.ReadRequest{State: importResp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read after Import returned diagnostics: %v", readResp.Diagnostics)
	}
	if got := crPrivateLinkUnitStateString(t, readResp.State, "id"); got != expectedID {
		t.Fatalf("imported id = %q, want %q", got, expectedID)
	}

	deleteResp := &fwresource.DeleteResponse{State: createResp.State}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: createResp.State}, deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete returned diagnostics: %v", deleteResp.Diagnostics)
	}
	wantActions := []string{
		"CreatePrivateLinkEndpointService",
		"GetPrivateLinkEndpointService",
		"GetPrivateLinkEndpointService",
		"GetPrivateLinkEndpointService",
		"DeletePrivateLinkEndpointService",
		"GetPrivateLinkEndpointService",
	}
	if len(actions) != len(wantActions) {
		t.Fatalf("actions = %v, want %v", actions, wantActions)
	}
	for i := range wantActions {
		if actions[i] != wantActions[i] {
			t.Fatalf("actions = %v, want %v", actions, wantActions)
		}
	}
}

func TestUnitCRPrivateLinkEndpointServiceRejectsMalformedEscapedIDWithoutRPC(t *testing.T) {
	for _, malformedID := range []string{`cri-unit:creps-unit\`, `cri-unit:creps-\unit`} {
		t.Run(malformedID, func(t *testing.T) {
			var calls atomic.Int32
			client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
				calls.Add(1)
				return http.StatusInternalServerError, "application/json", `{"Code":"UnexpectedCall","Message":"no request was expected"}`
			})
			r := crPrivateLinkUnitResource(t, client)
			resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
			importer := r.(fwresource.ResourceWithImportState)
			importResp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: crPrivateLinkUnitValue(objectType, nil)}}
			importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: malformedID}, importResp)
			if len(importResp.Diagnostics.Errors()) != 1 || !strings.Contains(importResp.Diagnostics.Errors()[0].Detail(), "backslash") {
				t.Fatalf("ImportState diagnostics = %v, want a backslash format error", importResp.Diagnostics)
			}

			stateValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
				"id": tftypes.NewValue(tftypes.String, malformedID),
			})
			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, readResp)
			if len(readResp.Diagnostics.Errors()) != 1 || !strings.Contains(readResp.Diagnostics.Errors()[0].Detail(), "backslash") {
				t.Fatalf("Read diagnostics = %v, want a backslash format error", readResp.Diagnostics)
			}
			deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, deleteResp)
			if len(deleteResp.Diagnostics.Errors()) != 1 || !strings.Contains(deleteResp.Diagnostics.Errors()[0].Detail(), "backslash") {
				t.Fatalf("Delete diagnostics = %v, want a backslash format error", deleteResp.Diagnostics)
			}
			if got := calls.Load(); got != 0 {
				t.Fatalf("cloud calls = %d, want 0 for malformed identity", got)
			}
		})
	}
}

func TestUnitCRPrivateLinkEndpointServiceEscapedIDAllowsLiteralTrailingBackslash(t *testing.T) {
	const serviceID = `creps-unit\`
	const importID = `cri-unit:creps-unit\\`
	client := crPrivateLinkUnitClientWithRequest(t, func(r *http.Request) (int, string, string) {
		if got := r.Form.Get("Action"); got != "GetPrivateLinkEndpointService" {
			t.Errorf("action = %q, want GetPrivateLinkEndpointService", got)
		}
		if got := r.Form.Get("ServiceId"); got != serviceID {
			t.Errorf("ServiceId = %q, want literal trailing backslash %q", got, serviceID)
		}
		return http.StatusOK, "application/json", fmt.Sprintf(`{"ServiceId":%q,"InstanceId":"cri-unit","Status":"RUNNING"}`, serviceID)
	})
	object, err := crsvc.NewPrivateLinkService(client).DescribePrivateLinkEndpointService(context.Background(), importID)
	if err != nil {
		t.Fatalf("DescribePrivateLinkEndpointService returned an error for a valid escaped id: %v", err)
	}
	if got := object["ServiceId"]; got != serviceID {
		t.Fatalf("response ServiceId = %v, want %q", got, serviceID)
	}
}

func TestUnitCRPrivateLinkEndpointServiceImportRestoresModuleNameWithoutEcho(t *testing.T) {
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		if action != "GetPrivateLinkEndpointService" {
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
		return http.StatusOK, "application/json", `{"ServiceId":"creps-unit","Status":"RUNNING","InstanceId":"cri-unit"}`
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	importer, ok := r.(fwresource.ResourceWithImportState)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithImportState", r)
	}
	importResp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: crPrivateLinkUnitValue(objectType, nil)}}
	importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "cri-unit:creps-unit"}, importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState returned diagnostics: %v", importResp.Diagnostics)
	}
	readResp := &fwresource.ReadResponse{State: importResp.State}
	r.Read(context.Background(), fwresource.ReadRequest{State: importResp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", readResp.Diagnostics)
	}
	if got := crPrivateLinkUnitStateString(t, readResp.State, "module_name"); got != "Registry" {
		t.Fatalf("imported module_name = %q, want Registry", got)
	}
	if got := crPrivateLinkUnitStateTimeouts(t, readResp.State); !got.IsNull() {
		t.Fatal("imported timeouts must remain null when no block was configured")
	}
}

func TestUnitCRPrivateLinkCallActionCancelsInFlightRequestOnTimeout(t *testing.T) {
	entered := make(chan struct{}, 4)
	cancelled := make(chan struct{}, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		select {
		case entered <- struct{}{}:
		default:
		}
		<-r.Context().Done()
		select {
		case cancelled <- struct{}{}:
		default:
		}
	}))
	t.Cleanup(server.Close)
	service := crsvc.NewPrivateLinkService(crPrivateLinkUnitClientForEndpoint(t, server.URL))

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := service.CallAction(ctx, "GetPrivateLinkEndpointService", map[string]interface{}{
		"InstanceId": "cri-unit",
		"ServiceId":  "creps-unit",
	})
	elapsed := time.Since(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("CallAction error = %v, want context.DeadlineExceeded", err)
	}
	select {
	case <-entered:
	default:
		t.Fatal("the RPC request never reached the server")
	}
	select {
	case <-cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("the in-flight RPC request was not cancelled when the operation budget expired")
	}
	if elapsed > 3*time.Second {
		t.Fatalf("CallAction returned after %v, want it bounded by the operation budget", elapsed)
	}
}

func TestUnitCRPrivateLinkCallActionStopsThrottlingAtOperationDeadline(t *testing.T) {
	var calls atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		calls.Add(1)
		return http.StatusTooManyRequests, "application/json", `{"Code":"Throttling","Message":"request was throttled"}`
	})
	service := crsvc.NewPrivateLinkService(client)
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := service.CallAction(ctx, "GetPrivateLinkEndpointService", map[string]interface{}{
		"InstanceId": "cri-unit",
		"ServiceId":  "creps-unit",
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("CallAction error = %v, want the operation deadline", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("CallAction returned after %v, want bounded throttling retries", elapsed)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("throttled calls = %d, want the initial attempt followed by deadline termination", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateRejectsUnattributedModuleEcho(t *testing.T) {
	var createCalls, listCalls atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "CreatePrivateLinkEndpointService":
			createCalls.Add(1)
			return http.StatusOK, "application/json", `{}`
		case "ListPrivateLinkEndpointServices":
			listCalls.Add(1)
			return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-foreign","Status":"RUNNING","InstanceId":"cri-unit"}]}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("Create diagnostics = %v, want one error", resp.Diagnostics)
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "terraform import") || !strings.Contains(detail, "ModuleName") {
		t.Fatalf("Create error detail = %q, want the unattributed identity and import guidance", detail)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("state id = %q, want empty: an endpoint service without a ModuleName echo must not be adopted", got)
	}
	if got := createCalls.Load(); got != 1 {
		t.Fatalf("CreatePrivateLinkEndpointService calls = %d, want 1", got)
	}
	if got := listCalls.Load(); got != 1 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 1 (an unattributed entry must fail fast)", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateDoesNotAdoptOtherModuleEcho(t *testing.T) {
	var createCalls, listCalls atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "CreatePrivateLinkEndpointService":
			createCalls.Add(1)
			return http.StatusOK, "application/json", `{}`
		case "ListPrivateLinkEndpointServices":
			listCalls.Add(1)
			return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-chart","ModuleName":"Chart","Status":"RUNNING","InstanceId":"cri-unit"}]}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("Create diagnostics = %v, want one unresolved create error", resp.Diagnostics)
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "terraform import") {
		t.Fatalf("Create error detail = %q, want import guidance for the unresolved identity", detail)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("state id = %q, want empty: another module's endpoint service must not be adopted", got)
	}
	if got := createCalls.Load(); got != 1 {
		t.Fatalf("CreatePrivateLinkEndpointService calls = %d, want 1", got)
	}
	if got := listCalls.Load(); got < 1 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want at least one reconciliation attempt", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceRetriesActionTimeoutOnIdempotentCalls(t *testing.T) {
	cases := []struct {
		name   string
		action string
		body   string
		call   func(service *crsvc.PrivateLinkService, ctx context.Context) error
	}{
		{
			name:   "GetPrivateLinkEndpointService",
			action: "GetPrivateLinkEndpointService",
			body:   `{"ServiceId":"creps-unit","InstanceId":"cri-unit","ModuleName":"Registry","Status":"RUNNING"}`,
			call: func(service *crsvc.PrivateLinkService, ctx context.Context) error {
				_, err := service.DescribePrivateLinkEndpointService(ctx, "cri-unit:creps-unit")
				return err
			},
		},
		{
			name:   "ListPrivateLinkEndpointServices",
			action: "ListPrivateLinkEndpointServices",
			body:   `{"Services":[{"ServiceId":"creps-unit","ModuleName":"Registry","Status":"RUNNING"}]}`,
			call: func(service *crsvc.PrivateLinkService, ctx context.Context) error {
				_, err := service.ListPrivateLinkEndpointServices(ctx, "cri-unit")
				return err
			},
		},
		{
			name:   "DeletePrivateLinkEndpointService",
			action: "DeletePrivateLinkEndpointService",
			body:   `{"Code":"success"}`,
			call: func(service *crsvc.PrivateLinkService, ctx context.Context) error {
				return service.DeletePrivateLinkEndpointService(ctx, "cri-unit:creps-unit")
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
				if action != tc.action {
					t.Errorf("unexpected action %q", action)
					return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
				}
				if calls.Add(1) == 1 {
					return http.StatusRequestTimeout, "application/json", `{"Code":"RequestTimeout","Message":"the request timed out"}`
				}
				return http.StatusOK, "application/json", tc.body
			})
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := tc.call(crsvc.NewPrivateLinkService(client), ctx); err != nil {
				t.Fatalf("%s returned an error after a single 408: %v", tc.action, err)
			}
			if got := calls.Load(); got != 2 {
				t.Fatalf("%s calls = %d, want the 408 retried once", tc.action, got)
			}
		})
	}
}

func TestUnitCRPrivateLinkEndpointServiceReadRemovesAbsentObject(t *testing.T) {
	cases := []struct {
		name        string
		status      int
		contentType string
		body        string
	}{
		{name: "documented business code", status: http.StatusNotFound, contentType: "application/json", body: `{"Code":"EndpointService.NotFound","Message":"not found"}`},
		{name: "instance not found code", status: http.StatusNotFound, contentType: "application/json", body: `{"Code":"Instance.NotFound","Message":"not found"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
				if action != "GetPrivateLinkEndpointService" {
					t.Errorf("unexpected action %q", action)
					return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
				}
				return tc.status, tc.contentType, tc.body
			})
			r := crPrivateLinkUnitResource(t, client)
			resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
			stateValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
				"id":          tftypes.NewValue(tftypes.String, "cri-unit:creps-unit"),
				"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
				"module_name": tftypes.NewValue(tftypes.String, "Registry"),
			})
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read diagnostics = %v, want the absent object removed from state", resp.Diagnostics)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatal("Read must remove the resource from state when the endpoint service is absent")
			}
		})
	}
}

func TestUnitCRPrivateLinkEndpointServiceReadKeepsStateOnNonAbsence404(t *testing.T) {
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		if action != "GetPrivateLinkEndpointService" {
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
		return http.StatusNotFound, "application/json", `{"Code":"InvalidParameter","Message":"gateway rejected the request"}`
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	stateValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "cri-unit:creps-unit"),
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("Read diagnostics = %v, want one error for a non-absence 404 business code", resp.Diagnostics)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "cri-unit:creps-unit" {
		t.Fatalf("state id = %q, want the recorded id kept", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceReadKeepsStateOnUndecodable404(t *testing.T) {
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		if action != "GetPrivateLinkEndpointService" {
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
		return http.StatusNotFound, "text/html", `<html>404 Not Found</html>`
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	stateValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "cri-unit:creps-unit"),
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("Read diagnostics = %v, want one error for an undecodable 404", resp.Diagnostics)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "cri-unit:creps-unit" {
		t.Fatalf("state id = %q, want the recorded id kept: an undecodable 404 must not prove absence", got)
	}
}

func TestUnitCRPrivateLinkEndpointServiceReadKeepsStateOnUndocumentedNotFoundCode(t *testing.T) {
	for _, code := range []string{"404", "Other.NotFound"} {
		t.Run(code, func(t *testing.T) {
			client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
				if action != "GetPrivateLinkEndpointService" {
					t.Errorf("unexpected action %q", action)
					return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
				}
				return http.StatusNotFound, "application/json", fmt.Sprintf(`{"Code":%q,"Message":"not found"}`, code)
			})
			r := crPrivateLinkUnitResource(t, client)
			resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
			stateValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
				"id":          tftypes.NewValue(tftypes.String, "cri-unit:creps-unit"),
				"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
				"module_name": tftypes.NewValue(tftypes.String, "Registry"),
			})
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
			if len(resp.Diagnostics.Errors()) != 1 {
				t.Fatalf("Read diagnostics = %v, want one error for undocumented code %q", resp.Diagnostics, code)
			}
			if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "cri-unit:creps-unit" {
				t.Fatalf("state id = %q, want the recorded id kept for undocumented code %q", got, code)
			}
		})
	}
}

func TestUnitCRPrivateLinkEndpointServiceDeleteTreatsDeletingGuardAsInProgress(t *testing.T) {
	cases := []struct {
		name    string
		status  string
		wantErr bool
	}{
		{name: "deleting service continues", status: "DELETING", wantErr: false},
		{name: "running service keeps the invalid parameter error", status: "RUNNING", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
				switch action {
				case "DeletePrivateLinkEndpointService":
					return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"The specified endpoint service is not in a deletable state."}`
				case "GetPrivateLinkEndpointService":
					return http.StatusOK, "application/json", fmt.Sprintf(`{"ServiceId":"creps-unit","ModuleName":"Registry","Status":%q}`, tc.status)
				default:
					t.Errorf("unexpected action %q", action)
					return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
				}
			})
			err := crsvc.NewPrivateLinkService(client).DeletePrivateLinkEndpointService(context.Background(), "cri-unit:creps-unit")
			if tc.wantErr && err == nil {
				t.Fatal("DeletePrivateLinkEndpointService must keep an InvalidParameter error unless the service is DELETING")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("DeletePrivateLinkEndpointService returned an error for a DELETING service: %v", err)
			}
		})
	}
}

func TestUnitCRPrivateLinkEndpointServiceDeleteCompletesOnAbsentNotFoundWait(t *testing.T) {
	var deleted atomic.Bool
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "DeletePrivateLinkEndpointService":
			deleted.Store(true)
			return http.StatusOK, "application/json", `{"Code":"success"}`
		case "GetPrivateLinkEndpointService":
			if deleted.Load() {
				return http.StatusNotFound, "application/json", `{"Code":"EndpointService.NotFound","Message":"not found"}`
			}
			return http.StatusOK, "application/json", `{"ServiceId":"creps-unit","ModuleName":"Registry","Status":"DELETING"}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	stateValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "cri-unit:creps-unit"),
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics = %v, want the gone wait to converge on a decodable absent business code", resp.Diagnostics)
	}
}

func TestUnitCRPrivateLinkEndpointServiceDeleteKeepsStateOnUndecodable404Wait(t *testing.T) {
	var deleted atomic.Bool
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "DeletePrivateLinkEndpointService":
			deleted.Store(true)
			return http.StatusOK, "application/json", `{"Code":"success"}`
		case "GetPrivateLinkEndpointService":
			if deleted.Load() {
				return http.StatusNotFound, "text/html", `<html>404 Not Found</html>`
			}
			return http.StatusOK, "application/json", `{"ServiceId":"creps-unit","ModuleName":"Registry","Status":"RUNNING"}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	stateValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "cri-unit:creps-unit"),
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Delete must not report success when the gone wait only saw an undecodable 404")
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateRetriesTransientRejections(t *testing.T) {
	cases := []struct {
		code   string
		status int
	}{
		{code: "AuthenticationFailed", status: http.StatusForbidden},
		{code: "Forbidden.CreateServiceLinkedRole", status: http.StatusForbidden},
		{code: "OperationDenied.InstanceAccess", status: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			var createCalls, listCalls atomic.Int32
			client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
				switch action {
				case "CreatePrivateLinkEndpointService":
					if createCalls.Add(1) == 1 {
						return tc.status, "application/json", fmt.Sprintf(`{"Code":%q,"Message":"the request was rejected before it was executed"}`, tc.code)
					}
					return http.StatusOK, "application/json", `{"ServiceId":"creps-unit","Status":"RUNNING"}`
				case "ListPrivateLinkEndpointServices":
					listCalls.Add(1)
					return http.StatusOK, "application/json", `{"Services":[]}`
				case "GetPrivateLinkEndpointService":
					return http.StatusOK, "application/json", `{"ServiceId":"creps-unit","InstanceId":"cri-unit","ModuleName":"Registry","Status":"RUNNING"}`
				default:
					t.Errorf("unexpected action %q", action)
					return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
				}
			})
			r := crPrivateLinkUnitResource(t, client)
			resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
			planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
				"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
				"module_name": tftypes.NewValue(tftypes.String, "Registry"),
			})
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
			r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create returned diagnostics after a transient %s rejection: %v", tc.code, resp.Diagnostics)
			}
			if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "cri-unit:creps-unit" {
				t.Fatalf("state id = %q, want cri-unit:creps-unit", got)
			}
			if got := createCalls.Load(); got != 2 {
				t.Fatalf("CreatePrivateLinkEndpointService calls = %d, want 2 (one transient rejection retried once)", got)
			}
			if got := listCalls.Load(); got != 0 {
				t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 0: a retried rejection must not trigger reconciliation", got)
			}
		})
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateTransientRejectionStopsAtOperationDeadline(t *testing.T) {
	var createCalls, listCalls atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "CreatePrivateLinkEndpointService":
			createCalls.Add(1)
			return http.StatusForbidden, "application/json", `{"Code":"AuthenticationFailed","Message":"transient authentication rejection"}`
		case "ListPrivateLinkEndpointServices":
			listCalls.Add(1)
			return http.StatusOK, "application/json", `{"Services":[]}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("a create rejected until the operation deadline must report an error diagnostic")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("Create returned after %v, want transient rejection retries bounded by the operation deadline", elapsed)
	}
	if got := createCalls.Load(); got < 1 {
		t.Fatalf("CreatePrivateLinkEndpointService calls = %d, want at least the initial attempt", got)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("state id = %q, want empty when the create never succeeded", got)
	}
	if got := listCalls.Load(); got != 0 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 0 after an expired budget", got)
	}
}

func TestUnitCRPrivateLinkCallActionStopsTransientRetriesAtOperationDeadline(t *testing.T) {
	cases := []struct {
		name   string
		action string
		status int
		code   string
		body   map[string]interface{}
	}{
		{name: "CreatePrivateLinkEndpointService", action: "CreatePrivateLinkEndpointService", status: http.StatusForbidden, code: "AuthenticationFailed", body: map[string]interface{}{"InstanceId": "cri-unit", "ModuleName": "Registry"}},
		{name: "DeletePrivateLinkEndpointService", action: "DeletePrivateLinkEndpointService", status: http.StatusBadRequest, code: "OperationDenied.InstanceAccess", body: map[string]interface{}{"InstanceId": "cri-unit", "ServiceId": "creps-unit"}},
		{name: "ListPrivateLinkEndpointServices", action: "ListPrivateLinkEndpointServices", status: http.StatusBadRequest, code: "InvalidPageQuery", body: map[string]interface{}{"InstanceId": "cri-unit"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
				if action != tc.action {
					t.Errorf("unexpected action %q", action)
					return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
				}
				return tc.status, "application/json", fmt.Sprintf(`{"Code":%q,"Message":"transient rejection"}`, tc.code)
			})
			ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
			defer cancel()
			start := time.Now()
			_, err := crsvc.NewPrivateLinkService(client).CallAction(ctx, tc.action, tc.body)
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("CallAction error = %v, want the operation deadline after bounded transient retries", err)
			}
			if elapsed := time.Since(start); elapsed > 3*time.Second {
				t.Fatalf("CallAction returned after %v, want transient retries bounded by the operation deadline", elapsed)
			}
		})
	}
}

func TestUnitCRPrivateLinkEndpointServiceDeleteRetriesTransientRejections(t *testing.T) {
	cases := []struct {
		code   string
		status int
	}{
		{code: "AuthenticationFailed", status: http.StatusForbidden},
		{code: "OperationDenied.InstanceAccess", status: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			var deleteCalls atomic.Int32
			client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
				if action != "DeletePrivateLinkEndpointService" {
					t.Errorf("unexpected action %q", action)
					return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
				}
				if deleteCalls.Add(1) == 1 {
					return tc.status, "application/json", fmt.Sprintf(`{"Code":%q,"Message":"the request was rejected before it was executed"}`, tc.code)
				}
				return http.StatusOK, "application/json", `{"Code":"success"}`
			})
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := crsvc.NewPrivateLinkService(client).DeletePrivateLinkEndpointService(ctx, "cri-unit:creps-unit"); err != nil {
				t.Fatalf("DeletePrivateLinkEndpointService returned an error after a transient %s rejection: %v", tc.code, err)
			}
			if got := deleteCalls.Load(); got != 2 {
				t.Fatalf("DeletePrivateLinkEndpointService calls = %d, want 2 (one transient rejection retried once)", got)
			}
		})
	}
}

func TestUnitCRPrivateLinkEndpointServiceListRetriesTransientRejections(t *testing.T) {
	cases := []struct {
		code   string
		status int
	}{
		{code: "AuthenticationFailed", status: http.StatusForbidden},
		{code: "InvalidArgument", status: http.StatusBadRequest},
		{code: "InvalidPageQuery", status: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			var listCalls atomic.Int32
			client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
				if action != "ListPrivateLinkEndpointServices" {
					t.Errorf("unexpected action %q", action)
					return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
				}
				if listCalls.Add(1) == 1 {
					return tc.status, "application/json", fmt.Sprintf(`{"Code":%q,"Message":"the request was rejected before it was executed"}`, tc.code)
				}
				return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-unit","ModuleName":"Registry","Status":"RUNNING"}]}`
			})
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			objects, err := crsvc.NewPrivateLinkService(client).ListPrivateLinkEndpointServices(ctx, "cri-unit")
			if err != nil {
				t.Fatalf("ListPrivateLinkEndpointServices returned an error after a transient %s rejection: %v", tc.code, err)
			}
			if len(objects) != 1 {
				t.Fatalf("ListPrivateLinkEndpointServices returned %d services, want 1", len(objects))
			}
			if got := listCalls.Load(); got != 2 {
				t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 2 (one transient rejection retried once)", got)
			}
		})
	}
}

func TestUnitCRPrivateLinkEndpointServiceCreateReconcileRetriesTransientListRejection(t *testing.T) {
	var listCalls atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		switch action {
		case "CreatePrivateLinkEndpointService":
			return http.StatusInternalServerError, "text/html", "<html>gateway replaced the response</html>"
		case "ListPrivateLinkEndpointServices":
			if listCalls.Add(1) == 1 {
				return http.StatusForbidden, "application/json", `{"Code":"AuthenticationFailed","Message":"transient authentication rejection while reconciling"}`
			}
			return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-reconciled","ModuleName":"Registry","Status":"RUNNING","InstanceId":"cri-unit"}]}`
		case "GetPrivateLinkEndpointService":
			return http.StatusOK, "application/json", `{"ServiceId":"creps-reconciled","ModuleName":"Registry","Status":"RUNNING","InstanceId":"cri-unit"}`
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
	})
	r := crPrivateLinkUnitResource(t, client)
	resourceSchema, objectType := crPrivateLinkUnitSchema(t, r)
	planValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
		"module_name": tftypes.NewValue(tftypes.String, "Registry"),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	if got := crPrivateLinkUnitStateString(t, resp.State, "id"); got != "cri-unit:creps-reconciled" {
		t.Fatalf("state id = %q, want cri-unit:creps-reconciled", got)
	}
	if got := listCalls.Load(); got != 2 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 2 (the transient rejection retried before adopting the identity)", got)
	}
}

func crPrivateLinkUnitClient(t *testing.T, handler func(action string) (int, string, string)) *tfclient.AliyunClient {
	t.Helper()
	return crPrivateLinkUnitClientWithRequest(t, func(r *http.Request) (int, string, string) {
		return handler(r.Form.Get("Action"))
	})
}

func crPrivateLinkUnitClientWithRequest(t *testing.T, handler func(r *http.Request) (int, string, string)) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		status, contentType, body := handler(r)
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return crPrivateLinkUnitClientForEndpoint(t, server.URL)
}

func crPrivateLinkUnitClientForEndpoint(t *testing.T, serverURL string) *tfclient.AliyunClient {
	t.Helper()
	endpoint := strings.TrimPrefix(serverURL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoints.Store("cr", endpoint)
	client, err := tfclient.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func crPrivateLinkUnitResource(t *testing.T, client *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := crsvc.NewPrivateLinkEndpointServiceResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}

func crPrivateLinkUnitSchema(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var resp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", resp.Diagnostics)
	}
	objectType, ok := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", resp.Schema.Type().TerraformType(ctx))
	}
	return resp.Schema, objectType
}

func crPrivateLinkUnitValue(objectType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objectType, values)
}

func crPrivateLinkUnitRawTimeouts(t *testing.T, objectType tftypes.Object, configured map[string]string) tftypes.Value {
	t.Helper()
	timeoutType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts type is %T, want tftypes.Object", objectType.AttributeTypes["timeouts"])
	}
	values := make(map[string]tftypes.Value, len(timeoutType.AttributeTypes))
	for name, attributeType := range timeoutType.AttributeTypes {
		if value, ok := configured[name]; ok {
			values[name] = tftypes.NewValue(attributeType, value)
		} else {
			values[name] = tftypes.NewValue(attributeType, nil)
		}
	}
	return tftypes.NewValue(timeoutType, values)
}

func crPrivateLinkUnitStateTimeouts(t *testing.T, state tfsdk.State) timeouts.Value {
	t.Helper()
	var value timeouts.Value
	if diags := state.GetAttribute(context.Background(), path.Root("timeouts"), &value); diags.HasError() {
		t.Fatalf("reading state timeouts: %v", diags)
	}
	return value
}

func crPrivateLinkUnitStateString(t *testing.T, state tfsdk.State, name string) string {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}
