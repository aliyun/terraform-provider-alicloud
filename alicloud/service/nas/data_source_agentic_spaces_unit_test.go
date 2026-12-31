package nas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	fschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitAgenticSpacesCollectPages(t *testing.T) {
	pages := map[string]struct {
		items []map[string]interface{}
		next  string
	}{
		"":        {items: []map[string]interface{}{{"AgenticSpaceId": "agentic-1"}}, next: "token-1"},
		"token-1": {items: []map[string]interface{}{{"AgenticSpaceId": "agentic-2"}}, next: "token-2"},
		"token-2": {items: []map[string]interface{}{{"AgenticSpaceId": "agentic-3"}}, next: ""},
	}
	calls := 0
	items, err := agenticSpacesCollectPages(10, func(nextToken string) ([]map[string]interface{}, string, error) {
		calls++
		page, ok := pages[nextToken]
		if !ok {
			t.Fatalf("unexpected NextToken %q", nextToken)
		}
		return page.items, page.next, nil
	})
	if err != nil {
		t.Fatalf("agenticSpacesCollectPages unexpected error: %s", err)
	}
	if calls != 3 {
		t.Fatalf("agenticSpacesCollectPages called fetch %d times, want 3", calls)
	}
	if len(items) != 3 {
		t.Fatalf("agenticSpacesCollectPages returned %d items, want 3", len(items))
	}
	for i, want := range []string{"agentic-1", "agentic-2", "agentic-3"} {
		if got := items[i]["AgenticSpaceId"]; got != want {
			t.Fatalf("agenticSpacesCollectPages item %d = %v, want %s", i, got, want)
		}
	}
}

func TestUnitAgenticSpacesCollectPagesNonTerminating(t *testing.T) {
	calls := 0
	_, err := agenticSpacesCollectPages(3, func(nextToken string) ([]map[string]interface{}, string, error) {
		calls++
		return []map[string]interface{}{{"AgenticSpaceId": "agentic-loop"}}, "loop-token", nil
	})
	if err == nil || !strings.Contains(err.Error(), "did not terminate") {
		t.Fatalf("agenticSpacesCollectPages expected non-terminating error, got %v", err)
	}
	if calls != 3 {
		t.Fatalf("agenticSpacesCollectPages called fetch %d times, want 3", calls)
	}
}

func TestUnitAgenticSpacesCollectPagesFetchError(t *testing.T) {
	calls := 0
	_, err := agenticSpacesCollectPages(10, func(nextToken string) ([]map[string]interface{}, string, error) {
		calls++
		if nextToken == "" {
			return []map[string]interface{}{{"AgenticSpaceId": "agentic-1"}}, "token-1", nil
		}
		return nil, "", errors.New("boom")
	})
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("agenticSpacesCollectPages expected fetch error, got %v", err)
	}
	if calls != 2 {
		t.Fatalf("agenticSpacesCollectPages called fetch %d times, want 2", calls)
	}
}

func TestUnitAgenticSpacesItems(t *testing.T) {
	items, err := agenticSpacesItems(nil)
	if err != nil || len(items) != 0 {
		t.Fatalf("agenticSpacesItems(nil) = (%v, %v), want empty nil error", items, err)
	}
	items, err = agenticSpacesItems(map[string]interface{}{})
	if err != nil || len(items) != 0 {
		t.Fatalf("agenticSpacesItems({}) = (%v, %v), want empty nil error", items, err)
	}
	items, err = agenticSpacesItems(map[string]interface{}{"AgenticSpaces": map[string]interface{}{}})
	if err != nil || len(items) != 0 {
		t.Fatalf("agenticSpacesItems(empty container) = (%v, %v), want empty nil error", items, err)
	}
	items, err = agenticSpacesItems(map[string]interface{}{
		"AgenticSpaces": map[string]interface{}{
			"AgenticSpace": []interface{}{
				map[string]interface{}{"AgenticSpaceId": "agentic-1"},
				map[string]interface{}{"AgenticSpaceId": "agentic-2"},
			},
		},
	})
	if err != nil || len(items) != 2 {
		t.Fatalf("agenticSpacesItems(valid) = (%v, %v), want 2 items nil error", items, err)
	}
	if _, err := agenticSpacesItems(map[string]interface{}{"AgenticSpaces": "invalid"}); err == nil {
		t.Fatal("agenticSpacesItems expected error for non-object AgenticSpaces")
	}
	if _, err := agenticSpacesItems(map[string]interface{}{
		"AgenticSpaces": map[string]interface{}{"AgenticSpace": "invalid"},
	}); err == nil {
		t.Fatal("agenticSpacesItems expected error for non-list AgenticSpace")
	}
	if _, err := agenticSpacesItems(map[string]interface{}{
		"AgenticSpaces": map[string]interface{}{"AgenticSpace": []interface{}{"invalid"}},
	}); err == nil {
		t.Fatal("agenticSpacesItems expected error for non-object AgenticSpace element")
	}
}

func TestUnitAgenticSpacesNextToken(t *testing.T) {
	token, err := agenticSpacesNextToken(nil)
	if err != nil || token != "" {
		t.Fatalf("agenticSpacesNextToken(nil) = (%q, %v), want empty nil error", token, err)
	}
	token, err = agenticSpacesNextToken(map[string]interface{}{})
	if err != nil || token != "" {
		t.Fatalf("agenticSpacesNextToken({}) = (%q, %v), want empty nil error", token, err)
	}
	token, err = agenticSpacesNextToken(map[string]interface{}{"NextToken": "abc"})
	if err != nil || token != "abc" {
		t.Fatalf("agenticSpacesNextToken = (%q, %v), want abc", token, err)
	}
	if _, err := agenticSpacesNextToken(map[string]interface{}{"NextToken": 42}); err == nil {
		t.Fatal("agenticSpacesNextToken expected error for non-string NextToken")
	}
}

func TestUnitAgenticSpacesRequest(t *testing.T) {
	model := &agenticSpacesModel{FileSystemId: types.StringValue("fs-1")}
	request := agenticSpacesRequest(model)
	if request["FileSystemId"] != "fs-1" {
		t.Fatalf("request FileSystemId = %v, want fs-1", request["FileSystemId"])
	}
	if request["MaxResults"] != helper.PageSizeXLarge {
		t.Fatalf("request MaxResults = %v, want %d", request["MaxResults"], helper.PageSizeXLarge)
	}
	if _, ok := request["Filters"]; ok {
		t.Fatalf("request must omit Filters without configured filters, got %v", request["Filters"])
	}

	model.Filters = []agenticSpaceFilterModel{
		{Key: types.StringValue("AgenticSpaceIds"), Value: types.StringValue("agentic-1")},
		{Key: types.StringValue("FileSystemPath"), Value: types.StringValue("/data/")},
	}
	request = agenticSpacesRequest(model)
	filters, ok := request["Filters"].([]interface{})
	if !ok || len(filters) != 2 {
		t.Fatalf("request Filters = %#v, want 2 entries", request["Filters"])
	}
	first, ok := filters[0].(map[string]interface{})
	if !ok || first["Key"] != "AgenticSpaceIds" || first["Value"] != "agentic-1" {
		t.Fatalf("first filter = %#v, want AgenticSpaceIds=agentic-1", filters[0])
	}
	second, ok := filters[1].(map[string]interface{})
	if !ok || second["Key"] != "FileSystemPath" || second["Value"] != "/data/" {
		t.Fatalf("second filter = %#v, want FileSystemPath=/data/", filters[1])
	}
}

func TestUnitAgenticSpacesItemMatchesFilters(t *testing.T) {
	item := map[string]interface{}{
		"FileSystemId":   "fs-1",
		"AgenticSpaceId": "agentic-1",
		"FileSystemPath": "/data/",
	}
	if !agenticSpacesItemMatchesFilters(item, "fs-1", nil) {
		t.Fatal("item of the requested file system must match without filters")
	}
	if agenticSpacesItemMatchesFilters(item, "fs-2", nil) {
		t.Fatal("item of another file system must not match")
	}
	if !agenticSpacesItemMatchesFilters(item, "fs-1", []agenticSpaceFilterModel{
		{Key: types.StringValue("AgenticSpaceIds"), Value: types.StringValue("agentic-1")},
	}) {
		t.Fatal("AgenticSpaceIds filter must match the item")
	}
	if agenticSpacesItemMatchesFilters(item, "fs-1", []agenticSpaceFilterModel{
		{Key: types.StringValue("AgenticSpaceIds"), Value: types.StringValue("agentic-2")},
	}) {
		t.Fatal("AgenticSpaceIds filter must not match another id")
	}
	if !agenticSpacesItemMatchesFilters(item, "fs-1", []agenticSpaceFilterModel{
		{Key: types.StringValue("FileSystemPath"), Value: types.StringValue("/data/")},
	}) {
		t.Fatal("FileSystemPath filter must match the item")
	}
	if agenticSpacesItemMatchesFilters(item, "fs-1", []agenticSpaceFilterModel{
		{Key: types.StringValue("FileSystemPath"), Value: types.StringValue("/other/")},
	}) {
		t.Fatal("FileSystemPath filter must not match another path")
	}
	if !agenticSpacesItemMatchesFilters(item, "fs-1", []agenticSpaceFilterModel{
		{Key: types.StringValue("UnknownKey"), Value: types.StringValue("x")},
	}) {
		t.Fatal("unknown filter keys are left to the server and must not drop items locally")
	}
}

func TestUnitAgenticSpacesItemMatchesFiltersMultipleBlocks(t *testing.T) {
	itemOne := map[string]interface{}{
		"FileSystemId":   "fs-1",
		"AgenticSpaceId": "agentic-1",
		"FileSystemPath": "/data/",
	}
	itemTwo := map[string]interface{}{
		"FileSystemId":   "fs-1",
		"AgenticSpaceId": "agentic-2",
		"FileSystemPath": "/other/",
	}

	spaceIdFilters := []agenticSpaceFilterModel{
		{Key: types.StringValue("AgenticSpaceIds"), Value: types.StringValue("agentic-1")},
		{Key: types.StringValue("AgenticSpaceIds"), Value: types.StringValue("agentic-2")},
	}
	if !agenticSpacesItemMatchesFilters(itemOne, "fs-1", spaceIdFilters) {
		t.Fatal("a space matching any AgenticSpaceIds value must be kept")
	}
	if !agenticSpacesItemMatchesFilters(itemTwo, "fs-1", spaceIdFilters) {
		t.Fatal("the second space matching another AgenticSpaceIds value must be kept")
	}
	if agenticSpacesItemMatchesFilters(map[string]interface{}{
		"FileSystemId":   "fs-1",
		"AgenticSpaceId": "agentic-3",
		"FileSystemPath": "/data/",
	}, "fs-1", spaceIdFilters) {
		t.Fatal("a space matching no AgenticSpaceIds value must be dropped")
	}

	pathFilters := []agenticSpaceFilterModel{
		{Key: types.StringValue("FileSystemPath"), Value: types.StringValue("/data/")},
		{Key: types.StringValue("FileSystemPath"), Value: types.StringValue("/other/")},
	}
	if !agenticSpacesItemMatchesFilters(itemOne, "fs-1", pathFilters) {
		t.Fatal("a space matching any FileSystemPath value must be kept")
	}
	if !agenticSpacesItemMatchesFilters(itemTwo, "fs-1", pathFilters) {
		t.Fatal("the second space matching another FileSystemPath value must be kept")
	}

	mixedFilters := []agenticSpaceFilterModel{
		{Key: types.StringValue("AgenticSpaceIds"), Value: types.StringValue("agentic-1")},
		{Key: types.StringValue("FileSystemPath"), Value: types.StringValue("/other/")},
	}
	if agenticSpacesItemMatchesFilters(itemOne, "fs-1", mixedFilters) {
		t.Fatal("different filter keys must all match")
	}

	normalized := []agenticSpaceFilterModel{
		{Key: types.StringValue("FileSystemPath"), Value: types.StringValue("/data")},
	}
	if !agenticSpacesItemMatchesFilters(itemOne, "fs-1", normalized) {
		t.Fatal("a FileSystemPath filter differing only in the trailing slash must match")
	}
	bareId := []agenticSpaceFilterModel{
		{Key: types.StringValue("AgenticSpaceIds"), Value: types.StringValue(" agentic-1 ")},
	}
	if !agenticSpacesItemMatchesFilters(itemOne, "fs-1", bareId) {
		t.Fatal("a padded AgenticSpaceIds value must match the bare space id")
	}
}

func TestUnitAgenticSpacesItemState(t *testing.T) {
	item := map[string]interface{}{
		"AgenticSpaceId": "agentic-1",
		"FileSystemId":   "fs-1",
		"Azone":          "cn-hangzhou-i",
		"FileSystemPath": "/data/",
		"Description":    "example space",
		"Status":         "Running",
		"CreateTimeUtc":  "2026-06-10T10:08:08Z",
		"UpdateTimeUtc":  "2026-06-10T10:08:09Z",
		"Quota": map[string]interface{}{
			"FileCountLimit": json.Number("10000"),
			"SizeLimit":      json.Number("10737418240"),
		},
		"FileCountUsage": json.Number("1"),
		"SpaceUsage":     json.Number("1024"),
	}
	state, err := agenticSpacesItemState(item, "cn-hangzhou")
	if err != nil {
		t.Fatalf("agenticSpacesItemState unexpected error: %s", err)
	}
	if state.Id.ValueString() != "fs-1:agentic-1" {
		t.Fatalf("state id = %q, want fs-1:agentic-1", state.Id.ValueString())
	}
	if state.AgenticSpaceId.ValueString() != "agentic-1" || state.FileSystemId.ValueString() != "fs-1" {
		t.Fatalf("state identity = (%q, %q), want (agentic-1, fs-1)", state.AgenticSpaceId.ValueString(), state.FileSystemId.ValueString())
	}
	if state.Azone.ValueString() != "cn-hangzhou-i" || state.FileSystemPath.ValueString() != "/data/" {
		t.Fatalf("state zone/path = (%q, %q)", state.Azone.ValueString(), state.FileSystemPath.ValueString())
	}
	if state.Description.ValueString() != "example space" || state.Status.ValueString() != "Running" {
		t.Fatalf("state description/status = (%q, %q)", state.Description.ValueString(), state.Status.ValueString())
	}
	if state.FileCountUsage.ValueInt64() != 1 || state.SpaceUsage.ValueInt64() != 1024 {
		t.Fatalf("state usage = (%d, %d), want (1, 1024)", state.FileCountUsage.ValueInt64(), state.SpaceUsage.ValueInt64())
	}
	if state.RegionId.ValueString() != "cn-hangzhou" {
		t.Fatalf("state region = %q, want cn-hangzhou", state.RegionId.ValueString())
	}
	quota := state.Quota.Attributes()
	if quota["file_count_limit"].(types.Int64).ValueInt64() != 10000 {
		t.Fatalf("state quota.file_count_limit = %v, want 10000", quota["file_count_limit"])
	}
	if quota["size_limit"].(types.Int64).ValueInt64() != 10737418240 {
		t.Fatalf("state quota.size_limit = %v, want 10737418240", quota["size_limit"])
	}

	delete(item, "AgenticSpaceId")
	if _, err := agenticSpacesItemState(item, "cn-hangzhou"); err == nil {
		t.Fatal("agenticSpacesItemState expected error when AgenticSpaceId is missing")
	}
}

func TestUnitAgenticSpacesListEmptyOnError(t *testing.T) {
	if agenticSpacesListEmptyOnError(nil) {
		t.Fatal("nil error must not be treated as an empty result")
	}
	if agenticSpacesListEmptyOnError(errors.New("boom")) {
		t.Fatal("plain error must not be treated as an empty result")
	}
	if !agenticSpacesListEmptyOnError(errs.NewProviderError("InvalidAgenticSpace.NotFound", "missing")) {
		t.Fatal("InvalidAgenticSpace.NotFound must converge to an empty result")
	}
	if agenticSpacesListEmptyOnError(errs.NewProviderError("InvalidFileSystem.NotFound", "missing")) {
		t.Fatal("InvalidFileSystem.NotFound must not be treated as an empty result")
	}
	if agenticSpacesListEmptyOnError(errs.NewProviderError("InvalidAgenticSpace", "missing")) {
		t.Fatal("a prefix of the NotFound code must not be treated as an empty result")
	}
	if agenticSpacesListEmptyOnError(tea.NewSDKError(map[string]interface{}{
		"code":       "InvalidParameter",
		"statusCode": 400,
		"message":    "InvalidAgenticSpace.NotFound",
	})) {
		t.Fatal("the NotFound code inside a message must not be treated as an empty result")
	}
	if agenticSpacesListEmptyOnError(tea.NewSDKError(map[string]interface{}{
		"code":       "InvalidParameter",
		"statusCode": 404,
		"message":    "bad filter",
	})) {
		t.Fatal("an HTTP 404 for an invalid filter must not be treated as an empty result")
	}
	if !agenticSpacesListEmptyOnError(tea.NewSDKError(map[string]interface{}{
		"code":       "InvalidAgenticSpace.NotFound",
		"statusCode": 404,
		"message":    "missing",
	})) {
		t.Fatal("the exact InvalidAgenticSpace.NotFound code must converge to an empty result")
	}
}

func TestUnitAgenticSpacesContinuationPageNotFound(t *testing.T) {
	notFound := errs.NewProviderError("InvalidAgenticSpace.NotFound", "missing")
	calls := 0
	items, err := agenticSpacesCollectPages(10, func(nextToken string) ([]map[string]interface{}, string, error) {
		calls++
		if nextToken == "" {
			return []map[string]interface{}{{"AgenticSpaceId": "agentic-1"}}, "token-1", nil
		}
		return agenticSpacesNormalizePageError(nextToken, nil, "", notFound)
	})
	if err == nil || !errs.IsExpectedErrors(err, []string{"InvalidAgenticSpace.NotFound"}) {
		t.Fatalf("continuation page NotFound error = %v, want InvalidAgenticSpace.NotFound", err)
	}
	if len(items) != 0 {
		t.Fatalf("continuation page NotFound returned %d partial items, want none", len(items))
	}
	if calls != 2 {
		t.Fatalf("continuation page NotFound called fetch %d times, want 2", calls)
	}
}

func TestUnitAgenticSpacesFirstPageNotFound(t *testing.T) {
	calls := 0
	items, err := agenticSpacesCollectPages(10, func(nextToken string) ([]map[string]interface{}, string, error) {
		calls++
		return agenticSpacesNormalizePageError(nextToken, nil, "token-1", errs.NewProviderError("InvalidAgenticSpace.NotFound", "missing"))
	})
	if err != nil || len(items) != 0 || calls != 1 {
		t.Fatalf("first page NotFound = (%v items, %v, %d calls), want empty result without error", len(items), err, calls)
	}
}

func TestUnitAgenticSpacesNormalizePageError(t *testing.T) {
	if _, _, err := agenticSpacesNormalizePageError("", nil, "", errors.New("boom")); err == nil {
		t.Fatal("first page plain error must propagate")
	}
	if _, next, err := agenticSpacesNormalizePageError("token-1", nil, "", errs.NewProviderError("InvalidAgenticSpace.NotFound", "missing")); err == nil || next != "" {
		t.Fatalf("continuation page NotFound = (next %q, err %v), want error", next, err)
	}
	if _, next, err := agenticSpacesNormalizePageError("", nil, "", errs.NewProviderError("InvalidAgenticSpace.NotFound", "missing")); err != nil || next != "" {
		t.Fatalf("first page NotFound = (next %q, err %v), want empty success", next, err)
	}
}

func agenticSpacesUnitSchema(t *testing.T) fschema.Schema {
	t.Helper()
	var schemaResponse datasource.SchemaResponse
	NewAgenticSpacesDataSource().Schema(context.Background(), datasource.SchemaRequest{}, &schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", schemaResponse.Diagnostics)
	}
	return schemaResponse.Schema
}

func agenticSpacesUnitFiltersValue(t *testing.T, schema fschema.Schema, filters []map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	objectType, ok := schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected schema type %T", schema.Type().TerraformType(ctx))
	}
	listType, ok := objectType.AttributeTypes["filters"].(tftypes.List)
	if !ok {
		t.Fatalf("filters attribute type = %T, want tftypes.List", objectType.AttributeTypes["filters"])
	}
	elemType, ok := listType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("filters element type = %T, want tftypes.Object", listType.ElementType)
	}
	elems := make([]tftypes.Value, 0, len(filters))
	for _, filter := range filters {
		raw := map[string]tftypes.Value{
			"key":   tftypes.NewValue(tftypes.String, nil),
			"value": tftypes.NewValue(tftypes.String, nil),
		}
		for name, value := range filter {
			raw[name] = value
		}
		elems = append(elems, tftypes.NewValue(elemType, raw))
	}
	return tftypes.NewValue(listType, elems)
}

func agenticSpacesUnitRawConfig(t *testing.T, schema fschema.Schema, fileSystemId, filters tftypes.Value) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	objectType, ok := schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected schema type %T", schema.Type().TerraformType(ctx))
	}
	raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attrType := range objectType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	raw["file_system_id"] = fileSystemId
	raw["filters"] = filters
	return tftypes.NewValue(objectType, raw)
}

func newAgenticSpacesUnitTestClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	endpoints.Store("nas", endpoint)
	testClient, err := tfclient.NewClient(&tfconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		ClientReadTimeout: 2000, ClientConnectTimeout: 2000,
	})
	if err != nil {
		t.Fatal(err)
	}
	return testClient
}

func readAgenticSpacesDataSourceForTest(t *testing.T, ctx context.Context, client *tfclient.AliyunClient, schema fschema.Schema, raw tftypes.Value, deferralAllowed bool) *datasource.ReadResponse {
	t.Helper()
	dataSource := NewAgenticSpacesDataSource()
	configurable, ok := dataSource.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not support provider meta")
	}
	var configureResponse datasource.ConfigureResponse
	configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("configure diagnostics: %v", configureResponse.Diagnostics)
	}
	objectType, ok := schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected schema type %T", schema.Type().TerraformType(ctx))
	}
	response := &datasource.ReadResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}}
	dataSource.Read(ctx, datasource.ReadRequest{
		Config:             tfsdk.Config{Schema: schema, Raw: raw},
		ClientCapabilities: datasource.ReadClientCapabilities{DeferralAllowed: deferralAllowed},
	}, response)
	return response
}

func agenticSpacesDiagnosticsText(response *datasource.ReadResponse) string {
	var builder strings.Builder
	for _, diagnostic := range response.Diagnostics.Errors() {
		builder.WriteString(diagnostic.Summary())
		builder.WriteString(" ")
		builder.WriteString(diagnostic.Detail())
		builder.WriteString(" ")
	}
	return builder.String()
}

func agenticSpacesStateList(t *testing.T, response *datasource.ReadResponse, name string) types.List {
	t.Helper()
	var value types.List
	if diags := response.State.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("read state attribute %s: %v", name, diags)
	}
	return value
}

func TestUnitAgenticSpacesFiltersSchemaValidators(t *testing.T) {
	ctx := context.Background()
	schema := agenticSpacesUnitSchema(t)
	filtersBlock, ok := schema.Blocks["filters"].(fschema.ListNestedBlock)
	if !ok {
		t.Fatalf("filters block has type %T", schema.Blocks["filters"])
	}

	filterObjectType := types.ObjectType{AttrTypes: map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	}}
	buildFilters := func(count int) types.List {
		items := make([]attr.Value, 0, count)
		for i := 0; i < count; i++ {
			items = append(items, types.ObjectValueMust(filterObjectType.AttrTypes, map[string]attr.Value{
				"key":   types.StringValue("FileSystemPath"),
				"value": types.StringValue(fmt.Sprintf("/path-%d/", i)),
			}))
		}
		return types.ListValueMust(filterObjectType, items)
	}
	for _, testCase := range []struct {
		count     int
		wantError bool
	}{
		{count: 5, wantError: false},
		{count: 6, wantError: true},
	} {
		var response validator.ListResponse
		for _, blockValidator := range filtersBlock.Validators {
			blockValidator.ValidateList(ctx, validator.ListRequest{
				Path:        path.Root("filters"),
				ConfigValue: buildFilters(testCase.count),
			}, &response)
		}
		if response.Diagnostics.HasError() != testCase.wantError {
			t.Fatalf("%d filters validation error = %v, want %v (diagnostics: %v)", testCase.count, response.Diagnostics.HasError(), testCase.wantError, response.Diagnostics)
		}
	}

	keyAttribute, ok := filtersBlock.NestedObject.Attributes["key"].(fschema.StringAttribute)
	if !ok {
		t.Fatalf("filters.key attribute has type %T", filtersBlock.NestedObject.Attributes["key"])
	}
	for _, testCase := range []struct {
		value     string
		wantError bool
	}{
		{value: "AgenticSpaceIds", wantError: false},
		{value: "FileSystemPath", wantError: false},
		{value: "AgenticSpaceId", wantError: true},
		{value: "FileSystemPaths", wantError: true},
		{value: "", wantError: true},
	} {
		var response validator.StringResponse
		for _, attributeValidator := range keyAttribute.Validators {
			attributeValidator.ValidateString(ctx, validator.StringRequest{
				Path:        path.Root("filters").AtListIndex(0).AtName("key"),
				ConfigValue: types.StringValue(testCase.value),
			}, &response)
		}
		if response.Diagnostics.HasError() != testCase.wantError {
			t.Fatalf("key %q validation error = %v, want %v (diagnostics: %v)", testCase.value, response.Diagnostics.HasError(), testCase.wantError, response.Diagnostics)
		}
	}
}

func TestUnitAgenticSpacesFilterValueValidator(t *testing.T) {
	ctx := context.Background()
	schema := agenticSpacesUnitSchema(t)
	filtersBlock, ok := schema.Blocks["filters"].(fschema.ListNestedBlock)
	if !ok {
		t.Fatalf("filters block has type %T", schema.Blocks["filters"])
	}
	valueAttribute, ok := filtersBlock.NestedObject.Attributes["value"].(fschema.StringAttribute)
	if !ok {
		t.Fatalf("filters.value attribute has type %T", filtersBlock.NestedObject.Attributes["value"])
	}

	cases := []struct {
		name      string
		key       string
		value     string
		wantError bool
	}{
		{name: "single agentic space id", key: "AgenticSpaceIds", value: "agentic-1", wantError: false},
		{name: "file system path", key: "FileSystemPath", value: "/data/", wantError: false},
		{name: "comma separated ids", key: "AgenticSpaceIds", value: "agentic-1,agentic-2", wantError: true},
		{name: "composite space id", key: "AgenticSpaceIds", value: "fs-1:agentic-1", wantError: true},
		{name: "space separated ids", key: "AgenticSpaceIds", value: "agentic-1 agentic-2", wantError: true},
		{name: "wildcard agentic space id", key: "AgenticSpaceIds", value: "agentic-*", wantError: true},
		{name: "wildcard path", key: "FileSystemPath", value: "/data/*", wantError: true},
		{name: "question mark wildcard", key: "FileSystemPath", value: "/data/?", wantError: true},
		{name: "blank value", key: "FileSystemPath", value: " ", wantError: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			filters := agenticSpacesUnitFiltersValue(t, schema, []map[string]tftypes.Value{
				{
					"key":   tftypes.NewValue(tftypes.String, tc.key),
					"value": tftypes.NewValue(tftypes.String, tc.value),
				},
			})
			raw := agenticSpacesUnitRawConfig(t, schema, tftypes.NewValue(tftypes.String, "fs-1"), filters)
			var response validator.StringResponse
			for _, attributeValidator := range valueAttribute.Validators {
				attributeValidator.ValidateString(ctx, validator.StringRequest{
					Path:        path.Root("filters").AtListIndex(0).AtName("value"),
					Config:      tfsdk.Config{Schema: schema, Raw: raw},
					ConfigValue: types.StringValue(tc.value),
				}, &response)
			}
			if response.Diagnostics.HasError() != tc.wantError {
				t.Fatalf("value %q validation error = %v, want %v (diagnostics: %v)", tc.value, response.Diagnostics.HasError(), tc.wantError, response.Diagnostics)
			}
		})
	}
}

func TestUnitAgenticSpacesReadHandlesUnknownConfig(t *testing.T) {
	ctx := context.Background()
	schema := agenticSpacesUnitSchema(t)
	var requests int
	var mu sync.Mutex
	client := newAgenticSpacesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		t.Error("unknown configuration must not send a request")
	})

	cases := map[string]tftypes.Value{
		"unknown file_system_id": agenticSpacesUnitRawConfig(
			t, schema,
			tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			tftypes.NewValue(mustAgenticSpacesFiltersListType(t, schema), nil),
		),
		"unknown filters value": agenticSpacesUnitRawConfig(
			t, schema,
			tftypes.NewValue(tftypes.String, "fs-1"),
			agenticSpacesUnitFiltersValue(t, schema, []map[string]tftypes.Value{
				{
					"key":   tftypes.NewValue(tftypes.String, "FileSystemPath"),
					"value": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				},
			}),
		),
		"unknown filters list": agenticSpacesUnitRawConfig(
			t, schema,
			tftypes.NewValue(tftypes.String, "fs-1"),
			tftypes.NewValue(mustAgenticSpacesFiltersListType(t, schema), tftypes.UnknownValue),
		),
	}
	for name, raw := range cases {
		t.Run(name+" defers", func(t *testing.T) {
			response := readAgenticSpacesDataSourceForTest(t, ctx, client, schema, raw, true)
			if response.Diagnostics.HasError() {
				t.Fatalf("defer diagnostics: %s", agenticSpacesDiagnosticsText(response))
			}
			if response.Deferred == nil || response.Deferred.Reason != datasource.DeferredReasonDataSourceConfigUnknown {
				t.Fatalf("deferred = %#v", response.Deferred)
			}
			if !response.State.Raw.IsNull() {
				t.Fatal("state was written")
			}
		})
		t.Run(name+" rejects", func(t *testing.T) {
			response := readAgenticSpacesDataSourceForTest(t, ctx, client, schema, raw, false)
			if !response.Diagnostics.HasError() || response.Deferred != nil {
				t.Fatalf("response = %#v", response)
			}
			if !response.State.Raw.IsNull() {
				t.Fatal("state was written")
			}
		})
	}
	mu.Lock()
	defer mu.Unlock()
	if requests != 0 {
		t.Fatalf("requests = %d, want 0", requests)
	}
}

func mustAgenticSpacesFiltersListType(t *testing.T, schema fschema.Schema) tftypes.List {
	t.Helper()
	objectType, ok := schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected schema type %T", schema.Type().TerraformType(context.Background()))
	}
	listType, ok := objectType.AttributeTypes["filters"].(tftypes.List)
	if !ok {
		t.Fatalf("filters attribute type = %T, want tftypes.List", objectType.AttributeTypes["filters"])
	}
	return listType
}

func TestUnitAgenticSpacesReadKeepsUnionOfDuplicateKeyFilters(t *testing.T) {
	ctx := context.Background()
	schema := agenticSpacesUnitSchema(t)
	client := newAgenticSpacesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if got := r.Form.Get("Action"); got != agenticSpacesAction {
			t.Errorf("Action = %q, want %s", got, agenticSpacesAction)
		}
		if got := r.Form.Get("FileSystemId"); got != "fs-1" {
			t.Errorf("FileSystemId = %q, want fs-1", got)
		}
		filterFields := 0
		for key := range r.Form {
			if strings.HasPrefix(key, "Filters.") {
				filterFields++
			}
		}
		if filterFields == 0 {
			t.Error("expected filter fields in the request")
		}
		fmt.Fprint(w, `{
  "RequestId": "req-1",
  "AgenticSpaces": {
    "AgenticSpace": [
      {
        "AgenticSpaceId": "agentic-1",
        "FileSystemId": "fs-1",
        "Azone": "cn-hangzhou-k",
        "FileSystemPath": "/one/",
        "Description": "one",
        "Status": "Running",
        "CreateTimeUtc": "2026-06-10T10:08:08Z",
        "UpdateTimeUtc": "2026-06-10T10:08:09Z",
        "Quota": {"FileCountLimit": 10000, "SizeLimit": 10737418240},
        "FileCountUsage": 0,
        "SpaceUsage": 0
      },
      {
        "AgenticSpaceId": "agentic-2",
        "FileSystemId": "fs-1",
        "Azone": "cn-hangzhou-k",
        "FileSystemPath": "/two/",
        "Description": "two",
        "Status": "Running",
        "CreateTimeUtc": "2026-06-10T10:08:08Z",
        "UpdateTimeUtc": "2026-06-10T10:08:09Z",
        "Quota": {"FileCountLimit": 10000, "SizeLimit": 10737418240},
        "FileCountUsage": 0,
        "SpaceUsage": 0
      }
    ]
  }
}`)
	})

	filters := agenticSpacesUnitFiltersValue(t, schema, []map[string]tftypes.Value{
		{
			"key":   tftypes.NewValue(tftypes.String, "AgenticSpaceIds"),
			"value": tftypes.NewValue(tftypes.String, "agentic-1"),
		},
		{
			"key":   tftypes.NewValue(tftypes.String, "AgenticSpaceIds"),
			"value": tftypes.NewValue(tftypes.String, "agentic-2"),
		},
	})
	raw := agenticSpacesUnitRawConfig(t, schema, tftypes.NewValue(tftypes.String, "fs-1"), filters)
	response := readAgenticSpacesDataSourceForTest(t, ctx, client, schema, raw, false)
	if response.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %s", agenticSpacesDiagnosticsText(response))
	}
	ids := agenticSpacesStateList(t, response, "ids")
	if len(ids.Elements()) != 2 {
		t.Fatalf("ids = %v, want 2 entries", ids.Elements())
	}
	if ids.Elements()[0].(types.String).ValueString() != "fs-1:agentic-1" || ids.Elements()[1].(types.String).ValueString() != "fs-1:agentic-2" {
		t.Fatalf("ids = %v, want fs-1:agentic-1 and fs-1:agentic-2", ids.Elements())
	}
	if got := len(agenticSpacesStateList(t, response, "agentic_spaces").Elements()); got != 2 {
		t.Fatalf("agentic_spaces count = %d, want 2", got)
	}
}
