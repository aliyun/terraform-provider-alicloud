package rds_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/rds"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

type dbInstanceIPArrayStateModel struct {
	Id                    types.String                       `tfsdk:"id"`
	InstanceId            types.String                       `tfsdk:"instance_id"`
	DbInstanceIpArrayName types.String                       `tfsdk:"db_instance_ip_array_name"`
	NameRegex             types.String                       `tfsdk:"name_regex"`
	Names                 types.List                         `tfsdk:"names"`
	IpArrays              []dbInstanceIPArrayGroupStateModel `tfsdk:"ip_arrays"`
}

type dbInstanceIPArrayGroupStateModel struct {
	Name           types.String `tfsdk:"name"`
	SecurityIps    types.List   `tfsdk:"security_ips"`
	SecurityIpType types.String `tfsdk:"security_ip_type"`
	Attribute      types.String `tfsdk:"attribute"`
}

func dbInstanceIPArrayStringListFromState(t *testing.T, value types.List) []string {
	t.Helper()
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	raw, err := value.ToTerraformValue(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var entries []tftypes.Value
	if err := raw.As(&entries); err != nil {
		t.Fatal(err)
	}
	values := make([]string, 0, len(entries))
	for _, entry := range entries {
		var item string
		if err := entry.As(&item); err != nil {
			t.Fatal(err)
		}
		values = append(values, item)
	}
	return values
}

func dbInstanceIPArrayRead(ctx context.Context, t *testing.T, client *tfclient.AliyunClient, config map[string]string) (*datasource.ReadResponse, *dbInstanceIPArrayStateModel) {
	t.Helper()
	ds := rds.NewDbInstanceIPArrayDataSource()

	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not support Configure")
	}
	var cresp datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, &cresp)
	if cresp.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", cresp.Diagnostics)
	}

	var sresp datasource.SchemaResponse
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &sresp)
	if sresp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", sresp.Diagnostics)
	}
	objType, ok := sresp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected data source schema type %T", sresp.Schema.Type().TerraformType(context.Background()))
	}

	raw := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range config {
		attrType, ok := objType.AttributeTypes[name]
		if !ok {
			t.Fatalf("config attribute %q is not in the schema", name)
		}
		raw[name] = tftypes.NewValue(attrType, value)
	}

	resp := &datasource.ReadResponse{
		State: tfsdk.State{
			Schema: sresp.Schema,
			Raw:    tftypes.NewValue(objType, nil),
		},
	}
	ds.Read(ctx, datasource.ReadRequest{
		Config: tfsdk.Config{Schema: sresp.Schema, Raw: tftypes.NewValue(objType, raw)},
	}, resp)
	if resp.Diagnostics.HasError() {
		return resp, nil
	}

	var state dbInstanceIPArrayStateModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("state decode diagnostics: %+v", diags)
	}
	return resp, &state
}

func dbInstanceIPArrayMockItem(name, securityIps, securityIpType, attribute string) map[string]interface{} {
	return map[string]interface{}{
		"DBInstanceIPArrayName":      name,
		"DBInstanceIPArrayAttribute": attribute,
		"SecurityIPList":             securityIps,
		"SecurityIPType":             securityIpType,
	}
}

func dbInstanceIPArrayWriteResponse(t *testing.T, w http.ResponseWriter, items []map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if items == nil {
		items = []map[string]interface{}{}
	}
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"RequestId": "mock-request-id",
		"Items":     map[string]interface{}{"DBInstanceIPArray": items},
	}); err != nil {
		t.Error(err)
	}
}

func grpByName(t *testing.T, state *dbInstanceIPArrayStateModel) map[string]dbInstanceIPArrayGroupStateModel {
	t.Helper()
	got := make(map[string]dbInstanceIPArrayGroupStateModel, len(state.IpArrays))
	for _, array := range state.IpArrays {
		got[array.Name.ValueString()] = array
	}
	return got
}

func TestUnitRdsDbInstanceIPArrayReadAll(t *testing.T) {
	client := rdsPerformanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DescribeDBInstanceIPArrayList", r.Form.Get("Action"))
		assert.Equal(t, "rm-test", r.Form.Get("DBInstanceId"))
		assert.Equal(t, "cn-hangzhou", r.Form.Get("RegionId"))
		assert.Equal(t, "203.0.113.7", r.Form.Get("SourceIp"))
		dbInstanceIPArrayWriteResponse(t, w, []map[string]interface{}{
			dbInstanceIPArrayMockItem("default", "10.0.0.1", "IPv4", ""),
			dbInstanceIPArrayMockItem("office", "10.10.10.0/24,10.10.10.0/24", "IPv4", ""),
			dbInstanceIPArrayMockItem("Office", "10.10.11.0/24", "IPv4", ""),
			dbInstanceIPArrayMockItem("partner", "172.16.0.0/24,192.168.1.10", "IPv4", ""),
			dbInstanceIPArrayMockItem("hidden-svc", "10.9.9.9", "IPv4", "hidden"),
		})
	})
	client.SourceIp = "203.0.113.7"

	resp, state := dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
		"instance_id": "rm-test",
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Equal(t, []string{"default", "Office", "office", "partner"}, dbInstanceIPArrayStringListFromState(t, state.Names))
	if !assert.Len(t, state.IpArrays, 4) {
		return
	}
	got := grpByName(t, state)
	for _, name := range []string{"default", "Office", "office", "partner"} {
		group, ok := got[name]
		if assert.True(t, ok, "summaries whose names differ only in case must stay separate: %s", name) {
			assert.Equal(t, "", group.Attribute.ValueString())
		}
	}
	assert.Equal(t, []string{"10.10.11.0/24"}, dbInstanceIPArrayStringListFromState(t, got["Office"].SecurityIps))
	assert.Equal(t, []string{"10.10.10.0/24"}, dbInstanceIPArrayStringListFromState(t, got["office"].SecurityIps))
	assert.Equal(t, []string{"172.16.0.0/24", "192.168.1.10"}, dbInstanceIPArrayStringListFromState(t, got["partner"].SecurityIps))
	_, hidden := got["hidden-svc"]
	assert.False(t, hidden, "a group with a nonempty attribute must be excluded")
	assert.NotEmpty(t, state.Id.ValueString())
}

func TestUnitRdsDbInstanceIPArrayReadDeterministicMerge(t *testing.T) {
	read := func(items []map[string]interface{}) *dbInstanceIPArrayStateModel {
		client := rdsPerformanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			dbInstanceIPArrayWriteResponse(t, w, items)
		})
		resp, state := dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
			"instance_id": "rm-test",
		})
		assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
		if !assert.NotNil(t, state) {
			return nil
		}
		return state
	}

	first := read([]map[string]interface{}{
		dbInstanceIPArrayMockItem("Office", "10.0.0.9,10.0.0.2", "IPv6", ""),
		dbInstanceIPArrayMockItem("Office", "10.0.0.3", "IPv4", ""),
		dbInstanceIPArrayMockItem("office", "10.0.0.5,10.0.0.2", "IPv4", ""),
	})
	second := read([]map[string]interface{}{
		dbInstanceIPArrayMockItem("office", "10.0.0.5,10.0.0.2", "IPv4", ""),
		dbInstanceIPArrayMockItem("Office", "10.0.0.3", "IPv4", ""),
		dbInstanceIPArrayMockItem("Office", "10.0.0.9,10.0.0.2", "IPv6", ""),
	})
	if first == nil || second == nil {
		return
	}
	for _, state := range []*dbInstanceIPArrayStateModel{first, second} {
		assert.Equal(t, []string{"Office", "office"}, dbInstanceIPArrayStringListFromState(t, state.Names))
		if !assert.Len(t, state.IpArrays, 2) {
			return
		}
		got := grpByName(t, state)
		assert.Equal(t, "IPv4", got["Office"].SecurityIpType.ValueString(), "the smallest non-empty type wins for duplicate exact names")
		assert.Equal(t, "IPv4", got["office"].SecurityIpType.ValueString())
		assert.Equal(t, []string{"10.0.0.2", "10.0.0.3", "10.0.0.9"}, dbInstanceIPArrayStringListFromState(t, got["Office"].SecurityIps))
		assert.Equal(t, []string{"10.0.0.2", "10.0.0.5"}, dbInstanceIPArrayStringListFromState(t, got["office"].SecurityIps))
	}
}

func TestUnitRdsDbInstanceIPArrayReadEmptyIpList(t *testing.T) {
	client := rdsPerformanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		dbInstanceIPArrayWriteResponse(t, w, []map[string]interface{}{
			dbInstanceIPArrayMockItem("default", "", "IPv4", ""),
		})
	})

	resp, state := dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
		"instance_id": "rm-test",
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Equal(t, []string{"default"}, dbInstanceIPArrayStringListFromState(t, state.Names))
	if assert.Len(t, state.IpArrays, 1) {
		group := state.IpArrays[0]
		assert.False(t, group.SecurityIps.IsNull(), "security_ips must be an empty list, not null")
		assert.False(t, group.SecurityIps.IsUnknown())
		assert.Empty(t, dbInstanceIPArrayStringListFromState(t, group.SecurityIps))
	}
}

func TestUnitRdsDbInstanceIPArrayNameRegexValidator(t *testing.T) {
	ds := rds.NewDbInstanceIPArrayDataSource()
	var sresp datasource.SchemaResponse
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &sresp)
	if sresp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", sresp.Diagnostics)
	}
	attr, ok := sresp.Schema.Attributes["name_regex"].(schema.StringAttribute)
	if !assert.True(t, ok) {
		return
	}
	if !assert.NotEmpty(t, attr.Validators) {
		return
	}

	validate := func(value string) bool {
		req := validator.StringRequest{Path: path.Root("name_regex"), ConfigValue: types.StringValue(value)}
		resp := &validator.StringResponse{}
		for _, v := range attr.Validators {
			v.ValidateString(context.Background(), req, resp)
		}
		return resp.Diagnostics.HasError()
	}

	assert.True(t, validate("("), "an unclosed group must be rejected")
	assert.True(t, validate("[a-"), "an invalid character class must be rejected")
	assert.False(t, validate("^part"), "a valid regex must be accepted")
}

func TestUnitRdsDbInstanceIPArrayReadNameFilter(t *testing.T) {
	client := rdsPerformanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DescribeDBInstanceIPArrayList", r.Form.Get("Action"))
		dbInstanceIPArrayWriteResponse(t, w, []map[string]interface{}{
			dbInstanceIPArrayMockItem("default", "10.0.0.1", "IPv4", ""),
			dbInstanceIPArrayMockItem("office", "10.10.10.0/24", "IPv4", ""),
			dbInstanceIPArrayMockItem("OFFICE", "10.10.11.0/24", "IPv4", ""),
			dbInstanceIPArrayMockItem("partner", "172.16.0.0/24", "IPv4", ""),
		})
	})

	resp, state := dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
		"instance_id":               "rm-test",
		"db_instance_ip_array_name": "Office",
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Equal(t, []string{"OFFICE", "office"}, dbInstanceIPArrayStringListFromState(t, state.Names))
	if assert.Len(t, state.IpArrays, 2) {
		got := grpByName(t, state)
		assert.Equal(t, []string{"10.10.10.0/24"}, dbInstanceIPArrayStringListFromState(t, got["office"].SecurityIps))
		assert.Equal(t, []string{"10.10.11.0/24"}, dbInstanceIPArrayStringListFromState(t, got["OFFICE"].SecurityIps))
	}
}

func TestUnitRdsDbInstanceIPArrayReadNameFilterIsExact(t *testing.T) {
	client := rdsPerformanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		dbInstanceIPArrayWriteResponse(t, w, []map[string]interface{}{
			dbInstanceIPArrayMockItem("office", "10.10.10.0/24", "IPv4", ""),
		})
	})

	resp, state := dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
		"instance_id":               "rm-test",
		"db_instance_ip_array_name": " office ",
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if assert.NotNil(t, state) {
		assert.Empty(t, dbInstanceIPArrayStringListFromState(t, state.Names), "the name filter must not be trimmed")
	}

	resp, state = dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
		"instance_id":               "rm-test",
		"db_instance_ip_array_name": "office",
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if assert.NotNil(t, state) {
		assert.Equal(t, []string{"office"}, dbInstanceIPArrayStringListFromState(t, state.Names))
	}
}

func TestUnitRdsDbInstanceIPArrayReadDefaultAttributeAndType(t *testing.T) {
	client := rdsPerformanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		dbInstanceIPArrayWriteResponse(t, w, []map[string]interface{}{
			{
				"DBInstanceIPArrayName": "default",
				"SecurityIPList":        "10.0.0.1",
			},
		})
	})

	resp, state := dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
		"instance_id": "rm-test",
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) || !assert.Len(t, state.IpArrays, 1) {
		return
	}
	group := state.IpArrays[0]
	assert.Equal(t, "", group.SecurityIpType.ValueString(), "a missing API type maps to an empty string")
	assert.Equal(t, "", group.Attribute.ValueString(), "a missing API attribute maps to an empty string")
	assert.Equal(t, []string{"10.0.0.1"}, dbInstanceIPArrayStringListFromState(t, group.SecurityIps))
}

func TestUnitRdsDbInstanceIPArrayReadNameRegex(t *testing.T) {
	client := rdsPerformanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		dbInstanceIPArrayWriteResponse(t, w, []map[string]interface{}{
			dbInstanceIPArrayMockItem("default", "10.0.0.1", "IPv4", ""),
			dbInstanceIPArrayMockItem("office", "10.10.10.0/24", "IPv4", ""),
			dbInstanceIPArrayMockItem("partner", "172.16.0.0/24", "IPv4", ""),
		})
	})

	resp, state := dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
		"instance_id": "rm-test",
		"name_regex":  "^part",
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if assert.NotNil(t, state) {
		assert.Equal(t, []string{"partner"}, dbInstanceIPArrayStringListFromState(t, state.Names))
	}
}

func TestUnitRdsDbInstanceIPArrayReadNoMatch(t *testing.T) {
	client := rdsPerformanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		dbInstanceIPArrayWriteResponse(t, w, []map[string]interface{}{
			dbInstanceIPArrayMockItem("default", "10.0.0.1", "IPv4", ""),
		})
	})

	resp, state := dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
		"instance_id":               "rm-test",
		"db_instance_ip_array_name": "absent",
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Empty(t, dbInstanceIPArrayStringListFromState(t, state.Names))
	assert.Empty(t, state.IpArrays)
	assert.NotEmpty(t, state.Id.ValueString(), "an empty result must still carry a stable id")
}

func TestUnitRdsDbInstanceIPArrayReadEmptyResponse(t *testing.T) {
	client := rdsPerformanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		dbInstanceIPArrayWriteResponse(t, w, nil)
	})

	resp, state := dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
		"instance_id": "rm-test",
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Empty(t, dbInstanceIPArrayStringListFromState(t, state.Names))
	assert.Empty(t, state.IpArrays)
}

func TestUnitRdsDbInstanceIPArrayReadCombinedFilters(t *testing.T) {
	client := rdsPerformanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		dbInstanceIPArrayWriteResponse(t, w, []map[string]interface{}{
			dbInstanceIPArrayMockItem("default", "10.0.0.1", "IPv4", ""),
			dbInstanceIPArrayMockItem("office", "10.10.10.0/24", "IPv4", ""),
			dbInstanceIPArrayMockItem("partner", "172.16.0.0/24", "IPv4", ""),
		})
	})

	resp, state := dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
		"instance_id":               "rm-test",
		"db_instance_ip_array_name": "office",
		"name_regex":                "^part",
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Empty(t, dbInstanceIPArrayStringListFromState(t, state.Names), "both filters must match")

	resp, state = dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
		"instance_id":               "rm-test",
		"db_instance_ip_array_name": "office",
		"name_regex":                "^off",
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if assert.NotNil(t, state) {
		assert.Equal(t, []string{"office"}, dbInstanceIPArrayStringListFromState(t, state.Names))
	}
}

func TestUnitRdsDbInstanceIPArrayReadMalformedResponse(t *testing.T) {
	cases := map[string]map[string]interface{}{
		"missing Items": {
			"RequestId": "mock-request-id",
		},
		"Items is not an object": {
			"RequestId": "mock-request-id",
			"Items":     "not-an-object",
		},
		"DBInstanceIPArray is not a list": {
			"RequestId": "mock-request-id",
			"Items":     map[string]interface{}{"DBInstanceIPArray": "not-a-list"},
		},
		"element without a group name": {
			"RequestId": "mock-request-id",
			"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
				map[string]interface{}{"DBInstanceIPArrayName": "", "SecurityIPList": "10.0.0.1"},
			}},
		},
		"element with a non-string IP list": {
			"RequestId": "mock-request-id",
			"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
				map[string]interface{}{"DBInstanceIPArrayName": "office", "SecurityIPList": 123},
			}},
		},
	}
	for name, response := range cases {
		t.Run(name, func(t *testing.T) {
			client := rdsPerformanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(response); err != nil {
					t.Error(err)
				}
			})
			resp, state := dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
				"instance_id": "rm-test",
			})
			assert.True(t, resp.Diagnostics.HasError(), "a malformed response must surface an error")
			assert.Nil(t, state)
		})
	}
}

func TestUnitRdsDbInstanceIPArrayReadNotFound(t *testing.T) {
	var calls int32
	client := rdsPerformanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		rdsPerformanceWriteError(t, w, 404, "InvalidDBInstanceName.NotFound")
	})

	resp, state := dbInstanceIPArrayRead(context.Background(), t, client, map[string]string{
		"instance_id": "rm-not-exist",
	})
	assert.True(t, resp.Diagnostics.HasError(), "a non-existent instance must surface an error")
	assert.Nil(t, state)
	assert.Equal(t, int32(1), atomic.LoadInt32(&calls), "a non-retryable NotFound must not be retried")
	found := false
	for _, e := range resp.Diagnostics.Errors() {
		if strings.Contains(e.Summary(), "InvalidDBInstanceName.NotFound") || strings.Contains(e.Detail(), "InvalidDBInstanceName.NotFound") {
			found = true
		}
	}
	assert.True(t, found, "diagnostics: %+v", resp.Diagnostics)
}

func TestAccAliCloudRdsDbInstanceIPArray_basic(t *testing.T) {
	name := fmt.Sprintf("tf-testAcc%d", tfacctest.RandInt())
	resourceId := "data.alicloud_rds_db_instance_i_p_array.default"
	baseConfig := resourceDBInstanceIpArraysConfigDependence("MySQL", "8.0", "HighAvailability", "cloud_essd")(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: baseConfig + dbInstanceIPArrayResourceConfig() + dbInstanceIPArrayDataBlock(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "names.#", "3"),
					resource.TestCheckResourceAttr(resourceId, "ip_arrays.#", "3"),
					resource.TestCheckResourceAttrPair(resourceId, "instance_id", "alicloud_db_instance.default", "id"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					checkDbInstanceIPArrayNames(resourceId, "default", "office", "partner"),
					checkDbInstanceIPArrayGroups(resourceId, map[string]dbInstanceIPArrayExpectation{
						"default": {securityIps: []string{"10.0.0.1"}},
						"office":  {securityIps: []string{"10.10.10.0/24"}},
						"partner": {securityIps: []string{"172.16.0.0/24", "192.168.1.10"}},
					}),
				),
			},
			{
				Config: baseConfig + dbInstanceIPArrayResourceConfig() + dbInstanceIPArrayDataBlock("  db_instance_ip_array_name = \"OFFICE\"\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "names.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "ip_arrays.#", "1"),
					checkDbInstanceIPArrayNames(resourceId, "office"),
					checkDbInstanceIPArrayGroups(resourceId, map[string]dbInstanceIPArrayExpectation{
						"office": {securityIps: []string{"10.10.10.0/24"}},
					}),
				),
			},
			{
				Config: baseConfig + dbInstanceIPArrayResourceConfig() + dbInstanceIPArrayDataBlock("  name_regex = \"^part\"\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "names.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "ip_arrays.#", "1"),
					checkDbInstanceIPArrayNames(resourceId, "partner"),
					checkDbInstanceIPArrayGroups(resourceId, map[string]dbInstanceIPArrayExpectation{
						"partner": {securityIps: []string{"172.16.0.0/24", "192.168.1.10"}},
					}),
				),
			},
			{
				Config: baseConfig + dbInstanceIPArrayResourceConfig() + dbInstanceIPArrayDataBlock("  db_instance_ip_array_name = \"office\"\n  name_regex                = \"^part\"\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "names.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ip_arrays.#", "0"),
				),
			},
			{
				Config: baseConfig + dbInstanceIPArrayResourceConfig() + dbInstanceIPArrayDataBlock("  name_regex = \"^no-such-group$\"\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "names.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ip_arrays.#", "0"),
				),
			},
		},
	})
}

func TestAccAliCloudRdsDbInstanceIPArray_notFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
data "alicloud_rds_db_instance_i_p_array" "default" {
  instance_id = "rm-bp1%s"
}`, tfacctest.RandString(14)),
				ExpectError: regexp.MustCompile(`InvalidDBInstance(Name|Id)\.NotFound`),
			},
		},
	})
}

func dbInstanceIPArrayResourceConfig() string {
	return `
resource "alicloud_db_instance" "default" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  db_instance_storage_type = "cloud_essd"
  instance_type            = local.ip_array_classes[0].instance_class
  instance_storage         = local.ip_array_classes[0].storage_range[0].min
  instance_charge_type     = "Postpaid"
  category                 = "HighAvailability"
  instance_name            = var.name
  vswitch_id               = local.vswitch_id
  security_ips             = ["10.0.0.1"]
  db_instance_ip_array_name = "default"

  db_instance_ip_arrays {
    name         = "office"
    security_ips = ["10.10.10.0/24"]
  }

  db_instance_ip_arrays {
    name         = "partner"
    security_ips = ["172.16.0.0/24", "192.168.1.10"]
  }
}
`
}

func dbInstanceIPArrayDataBlock(filters string) string {
	return fmt.Sprintf(`
data "alicloud_rds_db_instance_i_p_array" "default" {
  instance_id = alicloud_db_instance.default.id
%s}`, filters)
}

type dbInstanceIPArrayExpectation struct {
	securityIps []string
}

func checkDbInstanceIPArrayNames(resourceId string, want ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("data source %s was not found in the state", resourceId)
		}
		actual := make([]string, 0)
		for key, value := range rs.Primary.Attributes {
			if !strings.HasPrefix(key, "names.") || strings.HasSuffix(key, ".#") {
				continue
			}
			actual = append(actual, value)
		}
		if !dbInstanceIPArraySameStringSet(actual, want, true) {
			return fmt.Errorf("names = %v, want %v", actual, want)
		}
		return nil
	}
}

func checkDbInstanceIPArrayGroups(resourceId string, want map[string]dbInstanceIPArrayExpectation) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("data source %s was not found in the state", resourceId)
		}
		type group struct {
			name           string
			securityIps    []string
			securityIpType string
			attribute      string
		}
		groups := make(map[string]*group)
		keyPattern := regexp.MustCompile(`^ip_arrays\.(\d+)\.(.+)$`)
		for key, value := range rs.Primary.Attributes {
			match := keyPattern.FindStringSubmatch(key)
			if match == nil {
				continue
			}
			entry := groups[match[1]]
			if entry == nil {
				entry = &group{}
				groups[match[1]] = entry
			}
			switch {
			case match[2] == "name":
				entry.name = value
			case match[2] == "security_ip_type":
				entry.securityIpType = value
			case match[2] == "attribute":
				entry.attribute = value
			case strings.HasPrefix(match[2], "security_ips.") && !strings.HasSuffix(match[2], ".#"):
				entry.securityIps = append(entry.securityIps, value)
			}
		}
		if len(groups) != len(want) {
			return fmt.Errorf("ip_arrays holds %d groups, want %d", len(groups), len(want))
		}
		for index, entry := range groups {
			expected, ok := want[strings.ToLower(entry.name)]
			if !ok {
				return fmt.Errorf("unexpected whitelist group %q at ip_arrays.%s", entry.name, index)
			}
			if entry.attribute != "" {
				return fmt.Errorf("group %q attribute = %q, want the API value \"\"", entry.name, entry.attribute)
			}
			if entry.securityIpType == "" {
				return fmt.Errorf("group %q has an empty security_ip_type", entry.name)
			}
			if !dbInstanceIPArraySameStringSet(entry.securityIps, expected.securityIps, false) {
				return fmt.Errorf("group %q security_ips = %v, want %v", entry.name, entry.securityIps, expected.securityIps)
			}
		}
		return nil
	}
}

func dbInstanceIPArraySameStringSet(actual, want []string, caseInsensitive bool) bool {
	if len(actual) != len(want) {
		return false
	}
	normalize := make([]string, len(actual))
	for i, value := range actual {
		if caseInsensitive {
			value = strings.ToLower(value)
		}
		normalize[i] = value
	}
	expected := make([]string, len(want))
	for i, value := range want {
		if caseInsensitive {
			value = strings.ToLower(value)
		}
		expected[i] = value
	}
	sort.Strings(normalize)
	sort.Strings(expected)
	for i := range normalize {
		if normalize[i] != expected[i] {
			return false
		}
	}
	return true
}
