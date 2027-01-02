package cr_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	crsvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cr"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const crPrivateLinkEndpointServicesDataSourceId = "data.alicloud_cr_private_link_endpoint_services.default"

func TestAccAliCloudCRPrivateLinkEndpointServices_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-cr-pls-ds-%d", rand)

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
			},
			{
				Config: testAccCRPrivateLinkEndpointServiceConfig(name) + testAccCRPrivateLinkEndpointServicesQuery(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "services.#", "1"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(crPrivateLinkEndpointServicesDataSourceId, "services.0.id", crPrivateLinkEndpointServiceResourceId, "id"),
					resource.TestCheckResourceAttrPair(crPrivateLinkEndpointServicesDataSourceId, "services.0.instance_id", crPrivateLinkEndpointServiceResourceId, "instance_id"),
					resource.TestCheckResourceAttrPair(crPrivateLinkEndpointServicesDataSourceId, "services.0.service_id", crPrivateLinkEndpointServiceResourceId, "service_id"),
					resource.TestCheckResourceAttrPair(crPrivateLinkEndpointServicesDataSourceId, "ids.0", crPrivateLinkEndpointServiceResourceId, "service_id"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "services.0.module_name", "Registry"),
					resource.TestCheckResourceAttrSet(crPrivateLinkEndpointServicesDataSourceId, "services.0.status"),
					resource.TestCheckResourceAttrSet(crPrivateLinkEndpointServicesDataSourceId, "services.0.create_time"),
					resource.TestCheckResourceAttrSet(crPrivateLinkEndpointServicesDataSourceId, "services.0.modify_time"),
				),
			},
			{
				Config: testAccCRPrivateLinkEndpointServiceConfig(name) + testAccCRPrivateLinkEndpointServicesQueryModuleFilter(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "services.#", "1"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "services.0.module_name", "Registry"),
					resource.TestCheckResourceAttrPair(crPrivateLinkEndpointServicesDataSourceId, "services.0.id", crPrivateLinkEndpointServiceResourceId, "id"),
				),
			},
			{
				Config: testAccCRPrivateLinkEndpointServiceConfig(name) + testAccCRPrivateLinkEndpointServicesQueryModuleNoMatch(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "services.#", "0"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "ids.#", "0"),
				),
			},
			{
				Config: testAccCRPrivateLinkEndpointServiceConfig(name) + testAccCRPrivateLinkEndpointServicesQueryModuleNearMatch(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "services.#", "0"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "ids.#", "0"),
				),
			},
			{
				Config: testAccCRPrivateLinkEndpointServiceConfig(name) + testAccCRPrivateLinkEndpointServicesQueryModuleEmpty(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "services.#", "0"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "ids.#", "0"),
				),
			},
			{
				Config: testAccCRPrivateLinkEndpointServiceConfig(name) + testAccCRPrivateLinkEndpointServicesQueryIdsFilter(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "services.#", "1"),
					resource.TestCheckResourceAttrPair(crPrivateLinkEndpointServicesDataSourceId, "services.0.id", crPrivateLinkEndpointServiceResourceId, "id"),
					resource.TestCheckResourceAttrPair(crPrivateLinkEndpointServicesDataSourceId, "services.0.service_id", crPrivateLinkEndpointServiceResourceId, "service_id"),
					resource.TestCheckResourceAttrPair(crPrivateLinkEndpointServicesDataSourceId, "ids.0", crPrivateLinkEndpointServiceResourceId, "service_id"),
				),
			},
			{
				Config: testAccCRPrivateLinkEndpointServiceConfig(name) + testAccCRPrivateLinkEndpointServicesQueryNoMatch(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "services.#", "0"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "ids.#", "0"),
				),
			},
			{
				Config: testAccCRPrivateLinkEndpointServiceConfig(name) + testAccCRPrivateLinkEndpointServicesQueryIdsNearMatch(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "services.#", "0"),
					resource.TestCheckResourceAttr(crPrivateLinkEndpointServicesDataSourceId, "ids.#", "0"),
				),
			},
		},
	})
}

func testAccCRPrivateLinkEndpointServicesQuery() string {
	return `
data "alicloud_cr_private_link_endpoint_services" "default" {
  instance_id = alicloud_cr_ee_instance.default.id
  depends_on  = [alicloud_cr_private_link_endpoint_service.default]
}
`
}

func testAccCRPrivateLinkEndpointServicesQueryModuleFilter() string {
	return `
data "alicloud_cr_private_link_endpoint_services" "default" {
  instance_id = alicloud_cr_ee_instance.default.id
  module_name = "Registry"
  depends_on  = [alicloud_cr_private_link_endpoint_service.default]
}
`
}

func testAccCRPrivateLinkEndpointServicesQueryModuleNoMatch() string {
	return `
data "alicloud_cr_private_link_endpoint_services" "default" {
  instance_id = alicloud_cr_ee_instance.default.id
  module_name = "UnsupportedModule"
  depends_on  = [alicloud_cr_private_link_endpoint_service.default]
}
`
}

func testAccCRPrivateLinkEndpointServicesQueryModuleNearMatch() string {
	return `
data "alicloud_cr_private_link_endpoint_services" "default" {
  instance_id = alicloud_cr_ee_instance.default.id
  module_name = "Reg"
  depends_on  = [alicloud_cr_private_link_endpoint_service.default]
}
`
}

func testAccCRPrivateLinkEndpointServicesQueryModuleEmpty() string {
	return `
data "alicloud_cr_private_link_endpoint_services" "default" {
  instance_id = alicloud_cr_ee_instance.default.id
  module_name = ""
  depends_on  = [alicloud_cr_private_link_endpoint_service.default]
}
`
}

func testAccCRPrivateLinkEndpointServicesQueryIdsFilter() string {
	return `
data "alicloud_cr_private_link_endpoint_services" "default" {
  instance_id = alicloud_cr_ee_instance.default.id
  ids         = [alicloud_cr_private_link_endpoint_service.default.service_id]
  depends_on  = [alicloud_cr_private_link_endpoint_service.default]
}
`
}

func testAccCRPrivateLinkEndpointServicesQueryNoMatch() string {
	return `
data "alicloud_cr_private_link_endpoint_services" "default" {
  instance_id = alicloud_cr_ee_instance.default.id
  ids         = ["creps-nonexistent"]
  depends_on  = [alicloud_cr_private_link_endpoint_service.default]
}
`
}

func testAccCRPrivateLinkEndpointServicesQueryIdsNearMatch() string {
	return `
data "alicloud_cr_private_link_endpoint_services" "default" {
  instance_id = alicloud_cr_ee_instance.default.id
  ids         = [substr(alicloud_cr_private_link_endpoint_service.default.service_id, 0, length(alicloud_cr_private_link_endpoint_service.default.service_id) - 1)]
  depends_on  = [alicloud_cr_private_link_endpoint_service.default]
}
`
}

func TestUnitCRPrivateLinkEndpointServicesListFollowsNextToken(t *testing.T) {
	var pages atomic.Int32
	requests := make(chan string, 3)
	client := crPrivateLinkUnitClientWithRequest(t, func(r *http.Request) (int, string, string) {
		if action := r.Form.Get("Action"); action != "ListPrivateLinkEndpointServices" {
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
		requests <- r.Form.Encode()
		if pages.Add(1) == 1 {
			return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-a","ModuleName":"Registry","Status":"RUNNING"}],"NextToken":"page-2","TotalCount":2}`
		}
		return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-b","ModuleName":"Registry","Status":"RUNNING"}],"TotalCount":2}`
	})
	objects, err := crsvc.NewPrivateLinkService(client).ListPrivateLinkEndpointServices(context.Background(), "cri-unit")
	if err != nil {
		t.Fatalf("ListPrivateLinkEndpointServices returned an error: %v", err)
	}
	if len(objects) != 2 {
		t.Fatalf("ListPrivateLinkEndpointServices returned %d services, want 2", len(objects))
	}
	if got := objects[0]["ServiceId"]; got != "creps-a" {
		t.Fatalf("first service id = %v, want creps-a", got)
	}
	if got := objects[1]["ServiceId"]; got != "creps-b" {
		t.Fatalf("second service id = %v, want creps-b", got)
	}
	if got := pages.Load(); got != 2 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 2", got)
	}
	for page, expectedToken := range []string{"", "page-2"} {
		form, err := url.ParseQuery(<-requests)
		if err != nil {
			t.Fatalf("parsing page %d request: %v", page+1, err)
		}
		if got := form.Get("Action"); got != "ListPrivateLinkEndpointServices" {
			t.Fatalf("page %d Action = %q", page+1, got)
		}
		if got := form.Get("InstanceId"); got != "cri-unit" {
			t.Fatalf("page %d InstanceId = %q, want cri-unit", page+1, got)
		}
		if got := form.Get("MaxResults"); got != "30" {
			t.Fatalf("page %d MaxResults = %q, want 30", page+1, got)
		}
		if expectedToken == "" {
			if _, present := form["NextToken"]; present {
				t.Fatalf("page 1 unexpectedly sent NextToken %q", form.Get("NextToken"))
			}
		} else if got := form.Get("NextToken"); got != expectedToken {
			t.Fatalf("page %d NextToken = %q, want %q", page+1, got, expectedToken)
		}
	}
	if len(requests) != 0 {
		t.Fatal("ListPrivateLinkEndpointServices sent an unexpected extra request")
	}
}

func TestUnitCRPrivateLinkEndpointServicesListDeduplicatesServiceIds(t *testing.T) {
	var pages atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		if pages.Add(1) == 1 {
			return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-a","ModuleName":"Registry","Status":"RUNNING"}],"NextToken":"page-2"}`
		}
		return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-a","ModuleName":"Registry","Status":"RUNNING"},{"ServiceId":"creps-b","ModuleName":"Registry","Status":"RUNNING"}]}`
	})
	objects, err := crsvc.NewPrivateLinkService(client).ListPrivateLinkEndpointServices(context.Background(), "cri-unit")
	if err != nil {
		t.Fatalf("ListPrivateLinkEndpointServices returned an error: %v", err)
	}
	if len(objects) != 2 {
		t.Fatalf("ListPrivateLinkEndpointServices returned %d services, want 2 unique services", len(objects))
	}
	if got := pages.Load(); got != 2 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 2", got)
	}
}

func TestUnitCRPrivateLinkEndpointServicesListRejectsRepeatedNextToken(t *testing.T) {
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-a","ModuleName":"Registry","Status":"RUNNING"}],"NextToken":"same-token"}`
	})
	_, err := crsvc.NewPrivateLinkService(client).ListPrivateLinkEndpointServices(context.Background(), "cri-unit")
	if err == nil || !strings.Contains(err.Error(), "repeated NextToken") {
		t.Fatalf("ListPrivateLinkEndpointServices error = %v, want a repeated NextToken diagnostic", err)
	}
}

func TestUnitCRPrivateLinkEndpointServicesListRejectsNonStringNextToken(t *testing.T) {
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		return http.StatusOK, "application/json", `{"Services":[],"NextToken":42}`
	})
	_, err := crsvc.NewPrivateLinkService(client).ListPrivateLinkEndpointServices(context.Background(), "cri-unit")
	if err == nil || !strings.Contains(err.Error(), "NextToken") {
		t.Fatalf("ListPrivateLinkEndpointServices error = %v, want a NextToken type diagnostic", err)
	}
}

func TestUnitCRPrivateLinkEndpointServicesReadRetriesTransientListRejection(t *testing.T) {
	var listCalls atomic.Int32
	client := crPrivateLinkUnitClient(t, func(action string) (int, string, string) {
		if action != "ListPrivateLinkEndpointServices" {
			t.Errorf("unexpected action %q", action)
			return http.StatusBadRequest, "application/json", `{"Code":"InvalidParameter","Message":"unexpected action"}`
		}
		if listCalls.Add(1) == 1 {
			return http.StatusForbidden, "application/json", `{"Code":"AuthenticationFailed","Message":"the request was rejected before it was executed"}`
		}
		return http.StatusOK, "application/json", `{"Services":[{"ServiceId":"creps-unit","ModuleName":"Registry","Status":"RUNNING"}]}`
	})
	d := crsvc.NewPrivateLinkEndpointServicesDataSource()
	configurable, ok := d.(fwdatasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", d)
	}
	var configureResp fwdatasource.ConfigureResponse
	configurable.Configure(context.Background(), fwdatasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", configureResp.Diagnostics)
	}
	var schemaResp fwdatasource.SchemaResponse
	d.Schema(context.Background(), fwdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the data source schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	configValue := crPrivateLinkUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "cri-unit"),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	d.Read(ctx, fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics after a transient List rejection: %v", resp.Diagnostics)
	}
	if got := listCalls.Load(); got != 2 {
		t.Fatalf("ListPrivateLinkEndpointServices calls = %d, want 2 (one transient rejection retried once)", got)
	}
	var services types.List
	if diags := resp.State.GetAttribute(ctx, path.Root("services"), &services); diags.HasError() {
		t.Fatalf("reading state services: %v", diags)
	}
	if len(services.Elements()) != 1 {
		t.Fatalf("state services = %d entries, want 1", len(services.Elements()))
	}
}
