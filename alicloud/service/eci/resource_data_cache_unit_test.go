package eci

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitEciDataCacheImportID(t *testing.T) {
	id, importPath, err := dataCacheParseImportID("edc-1")
	if err != nil || id != "edc-1" || importPath != "" {
		t.Fatalf("plain import ID: id=%q path=%q err=%v", id, importPath, err)
	}
	id, importPath, err = dataCacheParseImportID("edc-1:/eci/a")
	if err != nil || id != "edc-1" || importPath != "/eci/a" {
		t.Fatalf("import ID with path: id=%q path=%q err=%v", id, importPath, err)
	}
	id, importPath, err = dataCacheParseImportID("edc-1: /eci/a ")
	if err != nil || id != "edc-1" || importPath != " /eci/a " {
		t.Fatalf("import must preserve exact path bytes: id=%q path=%q err=%v", id, importPath, err)
	}
	if _, _, err := dataCacheParseImportID(":/eci/a"); err == nil {
		t.Fatalf("an empty import ID must be rejected")
	}
	if _, _, err := dataCacheParseImportID("edc-1:"); err == nil {
		t.Fatalf("an empty path after the separator must be rejected")
	}
}

func TestUnitEciDataCacheImportMissingPathRetainsSuppliedValue(t *testing.T) {
	object := map[string]interface{}{"DataCacheId": "edc-1", "Bucket": "default"}
	prior := &dataCacheResourceModel{Path: types.StringValue("/eci/a")}
	state, diags := dataCacheStateFromObject(context.Background(), object, prior, "edc-1", "cn-hangzhou")
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if state.Path.IsNull() || state.Path.ValueString() != "/eci/a" {
		t.Fatalf("an explicitly supplied import path must be retained when Describe omits Path, got %v", state.Path)
	}

	object["Path"] = "/actual/path"
	state, diags = dataCacheStateFromObject(context.Background(), object, prior, "edc-1", "cn-hangzhou")
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if state.Path.ValueString() != "/actual/path" {
		t.Fatalf("an API-returned path must remain authoritative, got %v", state.Path)
	}

	state, diags = dataCacheStateFromObject(context.Background(), map[string]interface{}{"DataCacheId": "edc-1"}, &dataCacheResourceModel{}, "edc-1", "cn-hangzhou")
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !state.Path.IsNull() {
		t.Fatalf("without an explicit import path the missing API value stays null, got %v", state.Path)
	}
}

func TestUnitEciDataCacheRequiredOnCreateString(t *testing.T) {
	nullState := tftypes.NewValue(tftypes.Object{}, nil)
	nonNullState := tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})
	tests := []struct {
		name    string
		state   tftypes.Value
		config  types.String
		wantErr bool
	}{
		{name: "create omitted", state: nullState, config: types.StringNull(), wantErr: true},
		{name: "create unknown reference", state: nullState, config: types.StringUnknown()},
		{name: "create empty", state: nullState, config: types.StringValue(""), wantErr: true},
		{name: "create configured", state: nullState, config: types.StringValue("sg-1")},
		{name: "update omitted", state: nonNullState, config: types.StringNull()},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := planmodifier.StringRequest{
				Path:        path.Root("security_group_id"),
				State:       tfsdk.State{Raw: test.state},
				ConfigValue: test.config,
			}
			resp := &planmodifier.StringResponse{PlanValue: test.config}
			dataCacheRequiredOnCreateStringPlanModifier{}.PlanModifyString(context.Background(), req, resp)
			if resp.Diagnostics.HasError() != test.wantErr {
				t.Fatalf("diagnostics=%v, wantErr=%t", resp.Diagnostics, test.wantErr)
			}
		})
	}
}

func TestUnitEciDataCacheRetainedPlanModifiers(t *testing.T) {
	nonNullState := tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})
	nullState := tftypes.NewValue(tftypes.Object{}, nil)
	for _, test := range []struct {
		name       string
		state      tftypes.Value
		config     types.String
		wantString string
		wantKnown  bool
	}{
		{name: "omitted update", state: nonNullState, config: types.StringNull(), wantString: "old", wantKnown: true},
		{name: "explicit update", state: nonNullState, config: types.StringValue("new"), wantString: "new", wantKnown: true},
		{name: "unknown reference", state: nonNullState, config: types.StringUnknown()},
		{name: "create omission", state: nullState, config: types.StringNull()},
	} {
		t.Run(test.name, func(t *testing.T) {
			planValue := types.StringUnknown()
			if !test.config.IsNull() && !test.config.IsUnknown() {
				planValue = test.config
			}
			resp := &planmodifier.StringResponse{PlanValue: planValue}
			dataCacheRetainedStringPlanModifier{}.PlanModifyString(context.Background(), planmodifier.StringRequest{
				State: tfsdk.State{Raw: test.state}, StateValue: types.StringValue("old"), ConfigValue: test.config,
			}, resp)
			if test.wantKnown == resp.PlanValue.IsUnknown() {
				t.Fatalf("unexpected plan retention: %v", resp.PlanValue)
			}
			if test.wantKnown && resp.PlanValue.ValueString() != test.wantString {
				t.Fatalf("omitted argument must retain state: %v", resp.PlanValue)
			}
		})
	}
	for _, test := range []struct {
		name      string
		state     tftypes.Value
		config    types.Int64
		wantValue int64
		wantKnown bool
	}{
		{name: "omitted update", state: nonNullState, config: types.Int64Null(), wantValue: 20, wantKnown: true},
		{name: "explicit update", state: nonNullState, config: types.Int64Value(30), wantValue: 30, wantKnown: true},
		{name: "unknown reference", state: nonNullState, config: types.Int64Unknown()},
		{name: "create omission", state: nullState, config: types.Int64Null()},
	} {
		t.Run("int64 "+test.name, func(t *testing.T) {
			planValue := types.Int64Unknown()
			if !test.config.IsNull() && !test.config.IsUnknown() {
				planValue = test.config
			}
			resp := &planmodifier.Int64Response{PlanValue: planValue}
			dataCacheRetainedInt64PlanModifier{}.PlanModifyInt64(context.Background(), planmodifier.Int64Request{
				State: tfsdk.State{Raw: test.state}, StateValue: types.Int64Value(20), ConfigValue: test.config,
			}, resp)
			if test.wantKnown && (resp.PlanValue.IsUnknown() || resp.PlanValue.ValueInt64() != test.wantValue) {
				t.Fatalf("omitted argument must retain state: %v", resp.PlanValue)
			}
			if !test.wantKnown && !resp.PlanValue.IsUnknown() {
				t.Fatalf("configured or creating values must not copy state: %v", resp.PlanValue)
			}
		})
	}
}

func TestUnitEciDataCacheLoaderNetworkIdentityBackfill(t *testing.T) {
	original := dataCacheDescribeLoaderGroupCall
	defer func() { dataCacheDescribeLoaderGroupCall = original }()
	c := &client.AliyunClient{RegionId: "cn-hangzhou"}

	calls := 0
	dataCacheDescribeLoaderGroupCall = func(ctx context.Context, c *client.AliyunClient, containerGroupID string) (map[string]interface{}, error) {
		calls++
		if containerGroupID != "eci-loader" {
			return nil, nil
		}
		return map[string]interface{}{"ContainerGroupId": "eci-loader", "SecurityGroupId": "sg-loader", "VSwitchId": "vsw-loader"}, nil
	}
	securityGroup, vswitch, err := dataCacheBackfillLoaderNetworkIdentity(context.Background(), c, "eci-loader", types.StringNull(), types.StringNull())
	if err != nil || securityGroup.ValueString() != "sg-loader" || vswitch.ValueString() != "vsw-loader" {
		t.Fatalf("a visible loader group must backfill the network identity: sg=%v vsw=%v err=%v", securityGroup, vswitch, err)
	}
	securityGroup, vswitch, err = dataCacheBackfillLoaderNetworkIdentity(context.Background(), c, "eci-loader", types.StringValue("sg-config"), types.StringNull())
	if err != nil || securityGroup.ValueString() != "sg-config" || vswitch.ValueString() != "vsw-loader" {
		t.Fatalf("configured values must be kept while missing fields are backfilled: sg=%v vsw=%v err=%v", securityGroup, vswitch, err)
	}
	securityGroup, vswitch, err = dataCacheBackfillLoaderNetworkIdentity(context.Background(), c, "eci-gone", types.StringNull(), types.StringNull())
	if err != nil || !securityGroup.IsNull() || !vswitch.IsNull() {
		t.Fatalf("an unavailable loader group must leave the fields null: sg=%v vsw=%v err=%v", securityGroup, vswitch, err)
	}
	dataCacheDescribeLoaderGroupCall = func(ctx context.Context, c *client.AliyunClient, containerGroupID string) (map[string]interface{}, error) {
		return nil, errors.New("describe loader failed")
	}
	securityGroup, vswitch, err = dataCacheBackfillLoaderNetworkIdentity(context.Background(), c, "eci-loader", types.StringNull(), types.StringNull())
	if err == nil || !securityGroup.IsNull() || !vswitch.IsNull() {
		t.Fatalf("a loader lookup error must surface and leave configured state untouched: sg=%v vsw=%v err=%v", securityGroup, vswitch, err)
	}
	dataCacheDescribeLoaderGroupCall = original
	securityGroup, vswitch, err = dataCacheBackfillLoaderNetworkIdentity(context.Background(), c, "", types.StringNull(), types.StringNull())
	if err != nil || !securityGroup.IsNull() || !vswitch.IsNull() {
		t.Fatalf("a missing loader group id must not trigger backfill: sg=%v vsw=%v err=%v", securityGroup, vswitch, err)
	}
	if calls < 3 {
		t.Fatalf("expected loader lookups for visible and missing groups, got %d", calls)
	}
}

func TestUnitEciDataCacheZeroValueValidators(t *testing.T) {
	emptyString := &validator.StringResponse{}
	dataCacheNonEmptyStringValidator{}.ValidateString(context.Background(), validator.StringRequest{
		Path: path.Root("bucket"), ConfigValue: types.StringValue(""),
	}, emptyString)
	if !emptyString.Diagnostics.HasError() || !strings.Contains(emptyString.Diagnostics.Errors()[0].Detail(), "bucket must not be empty") {
		t.Fatalf("an explicit empty bucket must be rejected: %v", emptyString.Diagnostics)
	}
	for _, value := range []types.String{types.StringNull(), types.StringUnknown(), types.StringValue("default")} {
		resp := &validator.StringResponse{}
		dataCacheNonEmptyStringValidator{}.ValidateString(context.Background(), validator.StringRequest{
			Path: path.Root("bucket"), ConfigValue: value,
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("bucket value %v must be accepted: %v", value, resp.Diagnostics)
		}
	}
	for _, value := range []types.Int64{types.Int64Value(0), types.Int64Value(-1)} {
		resp := &validator.Int64Response{}
		dataCachePositiveInt64Validator{}.ValidateInt64(context.Background(), validator.Int64Request{
			Path: path.Root("size"), ConfigValue: value,
		}, resp)
		if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "size must be greater than 0") {
			t.Fatalf("size %v must be rejected: %v", value, resp.Diagnostics)
		}
	}
	for _, value := range []types.Int64{types.Int64Null(), types.Int64Unknown(), types.Int64Value(20)} {
		resp := &validator.Int64Response{}
		dataCachePositiveInt64Validator{}.ValidateInt64(context.Background(), validator.Int64Request{
			Path: path.Root("size"), ConfigValue: value,
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("size value %v must be accepted: %v", value, resp.Diagnostics)
		}
	}
}

func TestUnitEciDataCacheConfiguredChanges(t *testing.T) {
	config := dataCacheResourceModel{
		Path: types.StringValue("/eci/a"), Name: types.StringValue("cache-a"), Bucket: types.StringValue("default"),
		Size: types.Int64Value(20), RetentionDays: types.Int64Value(7), SecurityGroupId: types.StringValue("sg-a"),
		VSwitchId: types.StringValue("vsw-a"), EipInstanceId: types.StringValue("eip-a"), ResourceGroupId: types.StringValue("rg-a"),
		DataSource: testUnitDataCacheDataSourceList(map[string]string{"url": "https://old.example.com"}),
		Tags:       types.MapValueMust(types.StringType, map[string]attr.Value{"Created": types.StringValue("TF")}),
	}
	if dataCacheConfiguredChanges(config, config) {
		t.Fatalf("identical configuration and state must not invalidate computed values")
	}
	for _, test := range []struct {
		name   string
		mutate func(*dataCacheResourceModel)
	}{
		{name: "path replacement", mutate: func(m *dataCacheResourceModel) { m.Path = types.StringValue("/eci/b") }},
		{name: "retention update", mutate: func(m *dataCacheResourceModel) { m.RetentionDays = types.Int64Value(10) }},
		{name: "data source update", mutate: func(m *dataCacheResourceModel) {
			m.DataSource = testUnitDataCacheDataSourceList(map[string]string{"url": "https://new.example.com"})
		}},
		{name: "tag removal", mutate: func(m *dataCacheResourceModel) { m.Tags = types.MapNull(types.StringType) }},
		{name: "unknown reference", mutate: func(m *dataCacheResourceModel) { m.SecurityGroupId = types.StringUnknown() }},
	} {
		t.Run(test.name, func(t *testing.T) {
			changed := config
			test.mutate(&changed)
			if !dataCacheConfiguredChanges(changed, config) {
				t.Fatalf("lifecycle change must allow refreshed computed values")
			}
		})
	}
	omitted := config
	omitted.Name = types.StringNull()
	omitted.RetentionDays = types.Int64Null()
	omitted.DataSource = types.ListNull(dataCacheDataSourceObjectType)
	omitted.ResourceGroupId = types.StringNull()
	if dataCacheConfiguredChanges(omitted, config) {
		t.Fatalf("retained omissions must not invalidate computed state")
	}
}

func TestUnitEciDataCacheDataSourceRequiredOnCreate(t *testing.T) {
	nullState := tftypes.NewValue(tftypes.Object{}, nil)
	nonNullState := tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})
	tests := []struct {
		name    string
		state   tftypes.Value
		config  types.List
		wantErr bool
	}{
		{name: "create omitted", state: nullState, config: types.ListNull(dataCacheDataSourceObjectType), wantErr: true},
		{name: "create unknown reference", state: nullState, config: types.ListUnknown(dataCacheDataSourceObjectType)},
		{name: "update omitted", state: nonNullState, config: types.ListNull(dataCacheDataSourceObjectType)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := planmodifier.ListRequest{
				Path:        path.Root("data_source"),
				State:       tfsdk.State{Raw: test.state},
				StateValue:  types.ListNull(dataCacheDataSourceObjectType),
				ConfigValue: test.config,
			}
			resp := &planmodifier.ListResponse{PlanValue: types.ListUnknown(dataCacheDataSourceObjectType)}
			dataCacheRetainedListPlanModifier{}.PlanModifyList(context.Background(), req, resp)
			if resp.Diagnostics.HasError() != test.wantErr {
				t.Fatalf("diagnostics=%v, wantErr=%t", resp.Diagnostics, test.wantErr)
			}
		})
	}
}

func testUnitDataCacheDataSourceList(options map[string]string) types.List {
	return testUnitDataCacheDataSourceListWithType("URL", options)
}

func testUnitDataCacheDataSourceListWithType(dsType string, options map[string]string) types.List {
	optionValues := make(map[string]attr.Value, len(options))
	for key, value := range options {
		optionValues[key] = types.StringValue(value)
	}
	return types.ListValueMust(dataCacheDataSourceObjectType, []attr.Value{
		types.ObjectValueMust(dataCacheDataSourceAttrTypes, map[string]attr.Value{
			"type":    types.StringValue(dsType),
			"options": types.MapValueMust(types.StringType, optionValues),
		}),
	})
}

func testUnitDataCacheDataSourceOptions(t *testing.T, list types.List) map[string]string {
	t.Helper()
	_, options, diags := dataCacheDataSourceFromList(context.Background(), list)
	if diags.HasError() {
		t.Fatalf("unexpected data_source diagnostics: %v", diags)
	}
	return options
}

func TestUnitEciDataCacheDataSourceStateMergesPrior(t *testing.T) {
	prior := testUnitDataCacheDataSourceList(map[string]string{
		"accessToken": "secret-token",
		"url":         "https://old.example.com",
		"revision":    "main",
		"":            "",
	})
	object := map[string]interface{}{
		"DataSource": map[string]interface{}{
			"Type":    "URL",
			"Options": `{"url":"https://new.example.com","accessToken":"******","#0#":""}`,
		},
	}
	state, diags := dataCacheDataSourceState(context.Background(), object, prior)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	options := testUnitDataCacheDataSourceOptions(t, state)
	if options["accessToken"] != "secret-token" || options["url"] != "https://new.example.com" || options["revision"] != "main" {
		t.Fatalf("masked and omitted options must retain prior values: %v", options)
	}
	if value, ok := options[""]; !ok || value != "" {
		t.Fatalf("an empty option key must survive the read round trip: %v", options)
	}

	state, diags = dataCacheDataSourceState(context.Background(), map[string]interface{}{}, prior)
	if diags.HasError() || !state.Equal(prior) {
		t.Fatalf("an omitted DataSource must retain prior state: state=%v diags=%v", state, diags)
	}
}

func TestUnitEciDataCacheDataSourceStateRecognizesMaskedValues(t *testing.T) {
	for _, mask := range []string{"***", "******", "********"} {
		t.Run(mask, func(t *testing.T) {
			prior := testUnitDataCacheDataSourceList(map[string]string{"accessToken": "secret-token"})
			state, diags := dataCacheDataSourceState(context.Background(), map[string]interface{}{
				"DataSource": map[string]interface{}{"Type": "URL", "Options": `{"accessToken":"` + mask + `"}`},
			}, prior)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			options := testUnitDataCacheDataSourceOptions(t, state)
			if options["accessToken"] != "secret-token" {
				t.Fatalf("masked credentials must retain prior state")
			}
		})
	}
}

func TestUnitEciDataCacheOptionComparisonScope(t *testing.T) {
	if !dataCacheOptionValuesEqual("OSS", "path", "/one", "one") {
		t.Fatalf("OSS bucket-root notation must be equivalent")
	}
	if dataCacheOptionValuesEqual("NAS", "path", "/share/data", "share/data") {
		t.Fatalf("NAS absolute paths must remain byte-exact")
	}
	if dataCacheOptionValuesEqual("OSS", "path", "one", "two") {
		t.Fatalf("different OSS paths must remain observable")
	}
	if !dataCacheOptionValuesEqual("oss", "path", "/one", "one") {
		t.Fatalf("OSS path equivalence must not depend on the configured type case")
	}
	if !dataCacheOptionValuesEqual("URL", "repoSource", "modelscope/model", "ModelScope/Model") {
		t.Fatalf("documented repoSource enum values must compare case-insensitively")
	}
	if dataCacheOptionValuesEqual("URL", "url", "https://www.example.com", "https://www.example.org") {
		t.Fatalf("URL values must remain byte-exact")
	}
	if dataCacheOptionMasked("path", "***") {
		t.Fatalf("a legal path made of asterisks must not be treated as a credential mask")
	}
	if !dataCacheOptionMasked("accessToken", "***") {
		t.Fatalf("credential masks must be recognized")
	}
}

func TestUnitEciDataCacheDataSourceStatePreservesEquivalentMountPaths(t *testing.T) {
	for _, test := range []struct {
		name   string
		prior  string
		remote string
	}{
		{name: "trailing slash removed", prior: "one/", remote: "one"},
		{name: "trailing slash added", prior: "one", remote: "one/"},
		{name: "leading slash removed", prior: "/one", remote: "one"},
		{name: "leading slash added", prior: "one", remote: "/one"},
		{name: "root slash omitted", prior: "/", remote: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			prior := testUnitDataCacheDataSourceList(map[string]string{"path": test.prior})
			state, diags := dataCacheDataSourceState(context.Background(), map[string]interface{}{
				"DataSource": map[string]interface{}{"Type": "OSS", "Options": `{"path":"` + test.remote + `"}`},
			}, prior)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			options := testUnitDataCacheDataSourceOptions(t, state)
			if options["path"] != test.prior {
				t.Fatalf("equivalent mount paths must preserve configuration bytes: got %q, want %q", options["path"], test.prior)
			}
		})
	}
}

func TestUnitEciDataCacheDataSourceUpdateRequired(t *testing.T) {
	before := testUnitDataCacheDataSourceList(map[string]string{"url": "https://old.example.com"})
	after := testUnitDataCacheDataSourceList(map[string]string{"url": "https://new.example.com"})
	if dataCacheDataSourceUpdateRequired(types.ListNull(dataCacheDataSourceObjectType), after, before) {
		t.Fatalf("an omitted data_source must not be rewritten from state")
	}
	if dataCacheDataSourceUpdateRequired(before, before, before) {
		t.Fatalf("an unchanged configured data_source must not be sent during unrelated updates")
	}
	if !dataCacheDataSourceUpdateRequired(after, after, before) {
		t.Fatalf("an explicitly changed data_source must be updated")
	}
	ossBefore := testUnitDataCacheDataSourceListWithType("OSS", map[string]string{"path": "one/"})
	ossEquivalent := testUnitDataCacheDataSourceListWithType("OSS", map[string]string{"path": "/one/"})
	if dataCacheDataSourceUpdateRequired(ossBefore, ossBefore, ossEquivalent) {
		t.Fatalf("an equivalent OSS mount path must not trigger a no-op update after import")
	}
	ossChanged := testUnitDataCacheDataSourceListWithType("OSS", map[string]string{"path": "two/"})
	if !dataCacheDataSourceUpdateRequired(ossChanged, ossChanged, ossEquivalent) {
		t.Fatalf("a genuinely different OSS mount path must be updated")
	}
}

func TestUnitEciDataCacheDataSourceNormalizedTypeEquivalence(t *testing.T) {
	lower := testUnitDataCacheDataSourceListWithType("url", map[string]string{"url": "https://www.example.com"})
	upper := testUnitDataCacheDataSourceListWithType("URL", map[string]string{"url": "https://www.example.com"})
	if dataCacheDataSourceUpdateRequired(lower, lower, upper) {
		t.Fatalf("a case-normalized data source type must not require an update")
	}
	changedURL := testUnitDataCacheDataSourceListWithType("url", map[string]string{"url": "https://www.example.org"})
	if !dataCacheDataSourceUpdateRequired(changedURL, changedURL, upper) {
		t.Fatalf("a genuinely different data source option must still require an update")
	}
	nas := testUnitDataCacheDataSourceListWithType("NAS", map[string]string{"url": "https://www.example.com"})
	if !dataCacheDataSourceUpdateRequired(nas, nas, upper) {
		t.Fatalf("a genuinely different data source type must still require an update")
	}

	object := map[string]interface{}{
		"DataSource": map[string]interface{}{"Type": "URL", "Options": `{"url":"https://www.example.com"}`},
	}
	state, diags := dataCacheDataSourceState(context.Background(), object, lower)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	stateType, stateOptions, listDiags := dataCacheDataSourceFromList(context.Background(), state)
	if listDiags.HasError() || stateType != "url" || stateOptions["url"] != "https://www.example.com" {
		t.Fatalf("state must preserve the configured type spelling for a normalized echo: type=%q options=%v", stateType, stateOptions)
	}
	imported, diags := dataCacheDataSourceState(context.Background(), object, types.ListNull(dataCacheDataSourceObjectType))
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	importedType, _, listDiags := dataCacheDataSourceFromList(context.Background(), imported)
	if listDiags.HasError() || importedType != "URL" {
		t.Fatalf("an import without prior state must keep the API type echo: %q", importedType)
	}
	drifted, diags := dataCacheDataSourceState(context.Background(), map[string]interface{}{
		"DataSource": map[string]interface{}{"Type": "NAS", "Options": `{"server":"10.0.0.1"}`},
	}, lower)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	driftedType, _, listDiags := dataCacheDataSourceFromList(context.Background(), drifted)
	if listDiags.HasError() || driftedType != "NAS" {
		t.Fatalf("a genuinely different API type must remain visible in state: %q", driftedType)
	}
}

func TestUnitEciDataCacheResolveCreatedID(t *testing.T) {
	original := dataCacheCreateCall
	defer func() { dataCacheCreateCall = original }()
	request := map[string]interface{}{
		"Name":        "cache-a",
		"Bucket":      "bucket-a",
		"Path":        "/eci/a",
		"ClientToken": "token-a",
	}
	calls := 0
	dataCacheCreateCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		calls++
		if err := ctx.Err(); err != nil {
			t.Fatalf("recovery must use a live bounded context: %v", err)
		}
		if request["ClientToken"] != "token-a" {
			t.Fatalf("recovery must replay the same ClientToken: %v", request)
		}
		return map[string]interface{}{"DataCacheId": "edc-recovered"}, nil
	}
	id, err := dataCacheResolveCreatedID(context.Background(), &client.AliyunClient{RegionId: "cn-hangzhou"}, request, nil, context.DeadlineExceeded)
	if err != nil || id != "edc-recovered" || calls != 1 {
		t.Fatalf("an uncertain create must recover by same-token replay: id=%q err=%v calls=%d", id, err, calls)
	}

	id, err = dataCacheResolveCreatedID(context.Background(), &client.AliyunClient{RegionId: "cn-hangzhou"}, request, map[string]interface{}{"DataCacheId": "edc-direct"}, errors.New("ignored"))
	if err != nil || id != "edc-direct" || calls != 1 {
		t.Fatalf("a returned ID must be used directly: id=%q err=%v calls=%d", id, err, calls)
	}

	_, err = dataCacheResolveCreatedID(context.Background(), &client.AliyunClient{RegionId: "cn-hangzhou"}, request, nil, errors.New("terminal rejection"))
	if err == nil || calls != 1 || !strings.Contains(err.Error(), "no recovery Create was sent") {
		t.Fatalf("a terminal rejection must not replay Create: err=%v calls=%d", err, calls)
	}

	dataCacheCreateCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		return nil, errors.New("recovery timeout")
	}
	_, err = dataCacheResolveCreatedID(context.Background(), &client.AliyunClient{RegionId: "cn-hangzhou"}, request, nil, context.DeadlineExceeded)
	if err == nil || !strings.Contains(err.Error(), "context deadline exceeded") || !strings.Contains(err.Error(), `path="/eci/a"`) || !strings.Contains(err.Error(), "recovery timeout") {
		t.Fatalf("unrecovered create errors must retain the cause and identity clues: %v", err)
	}
}

func TestUnitEciDataCacheCreateOutcomeUncertain(t *testing.T) {
	if !dataCacheCreateOutcomeUncertain(context.DeadlineExceeded) || !dataCacheCreateOutcomeUncertain(nil) {
		t.Fatalf("deadlines and missing IDs must leave the create outcome uncertain")
	}
	if dataCacheCreateOutcomeUncertain(errors.New("terminal rejection")) || dataCacheCreateOutcomeUncertain(client.ErrRpcRequestNotSent) {
		t.Fatalf("terminal rejections and unsent requests must not trigger Create replay")
	}
	if !dataCacheCreateOutcomeUncertain(&errs.ComplexError{Cause: context.DeadlineExceeded}) || !dataCacheCreateOutcomeUncertain(&errs.ComplexError{Cause: client.ErrUnreadableResponse}) {
		t.Fatalf("wrapped deadlines and unreadable responses must remain uncertain")
	}
	if dataCacheCreateOutcomeUncertain(&errs.ComplexError{Cause: errors.New("terminal rejection")}) || dataCacheCreateOutcomeUncertain(&errs.ComplexError{Cause: client.ErrRpcRequestNotSent}) {
		t.Fatalf("wrapped terminal rejections and unsent requests must not trigger Create replay")
	}
}
