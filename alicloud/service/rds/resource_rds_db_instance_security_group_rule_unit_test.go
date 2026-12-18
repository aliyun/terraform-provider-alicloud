// Unit coverage for the DB instance security group rule resource and data
// source: the unexported port range comparison helpers (their boundary cases
// need an internal test) and the hermetic wire regressions that drive the
// public Framework entry points against an in-process RDS RPC fixture. The
// external tests exercise the validators end to end through the public Schema
// method and the match through the acceptance tests; the fixtures cover the
// QA rework findings (description convergence, out-of-band clearing
// visibility, the delete fallback budget, the create identity rule, the
// rollback guard and the retry gates) without a cloud account.
package rds

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	fwdschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	fwpath "github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
)

func TestUnitDbInstanceSecurityGroupRuleNormalizePortRange(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  string
	}{
		{value: "1/200", want: "1/200"},
		{value: "2383/2383", want: "2383/2383"},
		{value: "02383/02383", want: "2383/2383"},
		{value: "0080/90", want: "80/90"},
		{value: "80/+90", want: "80/90"},
		// Values that do not parse into two in-range ports are compared
		// as-is; the schema validators have already rejected such a value
		// on the config side.
		{value: "80", want: "80"},
		{value: "80/90/100", want: "80/90/100"},
		{value: "70000/80", want: "70000/80"},
		{value: "0/80", want: "0/80"},
		{value: "", want: ""},
	} {
		assert.Equal(t, tc.want, dbInstanceSecurityGroupRuleNormalizePortRange(tc.value), "value: %q", tc.value)
	}
}

func TestUnitDbInstanceSecurityGroupRuleMatchesPortRange(t *testing.T) {
	plan := &dbInstanceSecurityGroupRuleResourceModel{
		IpProtocol:   types.StringValue("TCP"),
		PortRange:    types.StringValue("2383/2383"),
		SourceCidrIp: types.StringValue("10.0.0.0/8"),
		Description:  types.StringNull(),
	}
	for _, tc := range []struct {
		name        string
		portRange   string
		wantMatched bool
	}{
		{name: "canonical echo", portRange: "2383/2383", wantMatched: true},
		{name: "leading zero echo", portRange: "02383/02383", wantMatched: true},
		{name: "other ports", portRange: "2384/2384", wantMatched: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			permission := &dbInstanceSecurityGroupRulePermission{}
			permission.Rule.IpProtocol = "TCP"
			permission.Rule.PortRange = tc.portRange
			permission.Rule.SourceCidrIp = "10.0.0.0/8"
			assert.Equal(t, tc.wantMatched, dbInstanceSecurityGroupRuleMatches(permission, plan))
		})
	}
}

type dbInstanceSecurityGroupRuleUnitFixture struct {
	t     *testing.T
	forms []url.Values
}

func (f *dbInstanceSecurityGroupRuleUnitFixture) actions() []string {
	actions := make([]string, 0, len(f.forms))
	for _, form := range f.forms {
		actions = append(actions, form.Get("Action"))
	}
	return actions
}

func (f *dbInstanceSecurityGroupRuleUnitFixture) count(action string) int {
	count := 0
	for _, form := range f.forms {
		if form.Get("Action") == action {
			count++
		}
	}
	return count
}

func (f *dbInstanceSecurityGroupRuleUnitFixture) form(action string) url.Values {
	for _, form := range f.forms {
		if form.Get("Action") == action {
			return form
		}
	}
	f.t.Fatalf("no %s request was sent; actions=%v", action, f.actions())
	return nil
}

// dbInstanceSecurityGroupRuleUnitClient starts an RPC fixture and returns a
// client whose RDS endpoint is the fixture.
func dbInstanceSecurityGroupRuleUnitClient(t *testing.T, handler func(fixture *dbInstanceSecurityGroupRuleUnitFixture, form url.Values) (int, interface{})) (*tfclient.AliyunClient, *dbInstanceSecurityGroupRuleUnitFixture) {
	t.Helper()
	fixture := &dbInstanceSecurityGroupRuleUnitFixture{t: t}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the request form: %v", err)
			return
		}
		fixture.forms = append(fixture.forms, r.Form)
		status, body := handler(fixture, r.Form)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Errorf("encoding the response: %v", err)
			}
		}
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	client, err := tfclient.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("rds", endpoint)
	return client, fixture
}

func dbInstanceSecurityGroupRuleUnitResource(t *testing.T, client *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := NewDbInstanceSecurityGroupRuleResource()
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

func dbInstanceSecurityGroupRuleUnitDataSource(t *testing.T, client *tfclient.AliyunClient) fwdatasource.DataSource {
	t.Helper()
	d := NewDbInstanceSecurityGroupRulesDataSource()
	configurable, ok := d.(fwdatasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", d)
	}
	var resp fwdatasource.ConfigureResponse
	configurable.Configure(context.Background(), fwdatasource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", resp.Diagnostics)
	}
	return d
}

func dbInstanceSecurityGroupRuleUnitResourceSchema(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var resp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", resp.Diagnostics)
	}
	objectType, ok := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T, want tftypes.Object", resp.Schema.Type().TerraformType(ctx))
	}
	return resp.Schema, objectType
}

func dbInstanceSecurityGroupRuleUnitDataSourceSchema(t *testing.T, d fwdatasource.DataSource) (fwdschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var resp fwdatasource.SchemaResponse
	d.Schema(ctx, fwdatasource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("building the data source schema: %v", resp.Diagnostics)
	}
	objectType, ok := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("data source schema type is %T, want tftypes.Object", resp.Schema.Type().TerraformType(ctx))
	}
	return resp.Schema, objectType
}

func dbInstanceSecurityGroupRuleUnitValue(objectType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objectType, values)
}

func dbInstanceSecurityGroupRuleUnitTimeouts(objectType tftypes.Object, create string) tftypes.Value {
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		return tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil)
	}
	values := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name := range timeoutsType.AttributeTypes {
		duration := "5m"
		if name == "create" {
			duration = create
		}
		values[name] = tftypes.NewValue(tftypes.String, duration)
	}
	return tftypes.NewValue(timeoutsType, values)
}

func dbInstanceSecurityGroupRuleUnitPlan(t *testing.T, objectType tftypes.Object, instanceId, portRange, protocol, sourceCidrIp string, description *string, createTimeout string) tftypes.Value {
	overrides := map[string]tftypes.Value{
		"instance_id":    tftypes.NewValue(tftypes.String, instanceId),
		"port_range":     tftypes.NewValue(tftypes.String, portRange),
		"ip_protocol":    tftypes.NewValue(tftypes.String, protocol),
		"source_cidr_ip": tftypes.NewValue(tftypes.String, sourceCidrIp),
		"timeouts":       dbInstanceSecurityGroupRuleUnitTimeouts(objectType, createTimeout),
	}
	if description == nil {
		overrides["description"] = tftypes.NewValue(tftypes.String, nil)
	} else {
		overrides["description"] = tftypes.NewValue(tftypes.String, *description)
	}
	return dbInstanceSecurityGroupRuleUnitValue(objectType, overrides)
}

func dbInstanceSecurityGroupRuleUnitState(t *testing.T, objectType tftypes.Object, id, instanceId, portRange, protocol, sourceCidrIp string, description *string) tftypes.Value {
	overrides := map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, id),
		"instance_id":    tftypes.NewValue(tftypes.String, instanceId),
		"port_range":     tftypes.NewValue(tftypes.String, portRange),
		"ip_protocol":    tftypes.NewValue(tftypes.String, protocol),
		"source_cidr_ip": tftypes.NewValue(tftypes.String, sourceCidrIp),
		"timeouts":       dbInstanceSecurityGroupRuleUnitTimeouts(objectType, "5m"),
	}
	if description == nil {
		overrides["description"] = tftypes.NewValue(tftypes.String, nil)
	} else {
		overrides["description"] = tftypes.NewValue(tftypes.String, *description)
	}
	return dbInstanceSecurityGroupRuleUnitValue(objectType, overrides)
}

func dbInstanceSecurityGroupRuleUnitDescribeBody(permissions ...map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"RequestId": "request-id",
		"Data": map[string]interface{}{
			"securityGroup": map[string]interface{}{
				"securityGroupId":   "sg-1",
				"securityGroupName": "rds-sg",
				"regionId":          "cn-hangzhou",
				"permissions":       permissions,
			},
		},
	}
}

func dbInstanceSecurityGroupRuleUnitPermission(ruleId, portRange, protocol, sourceCidrIp, description string) map[string]interface{} {
	return map[string]interface{}{
		"securityGroupRuleId": ruleId,
		"rule": map[string]interface{}{
			"description":  description,
			"ipProtocol":   protocol,
			"portRange":    portRange,
			"sourceCidrIp": sourceCidrIp,
		},
	}
}

func dbInstanceSecurityGroupRuleUnitError(code string) (int, interface{}) {
	return http.StatusBadRequest, map[string]interface{}{
		"RequestId": "request-id",
		"Code":      code,
		"Message":   code,
	}
}

func dbInstanceSecurityGroupRuleUnitStateString(t *testing.T, state tfsdk.State, name string) string {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), fwpath.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func dbInstanceSecurityGroupRuleUnitStateNull(t *testing.T, state tfsdk.State, name string) bool {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), fwpath.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value.IsNull()
}

func dbInstanceSecurityGroupRuleUnitStateIds(t *testing.T, state tfsdk.State, name string) []string {
	t.Helper()
	var value types.List
	if diags := state.GetAttribute(context.Background(), fwpath.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	ids := make([]string, 0, len(value.Elements()))
	for _, element := range value.Elements() {
		ids = append(ids, element.(types.String).ValueString())
	}
	return ids
}

// TestUnitDbInstanceSecurityGroupRuleCreateWire asserts the actual create and
// read-back wire: every rule attribute is serialized, the response identity is
// the new rule, and no idempotency token is invented for an API that has none.
func TestUnitDbInstanceSecurityGroupRuleCreateWire(t *testing.T) {
	client, fixture := dbInstanceSecurityGroupRuleUnitClient(t, func(fixture *dbInstanceSecurityGroupRuleUnitFixture, form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "DescribeDBInstanceSecurityGroupRule":
			if fixture.count("DescribeDBInstanceSecurityGroupRule") == 1 {
				return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody()
			}
			return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody(
				dbInstanceSecurityGroupRuleUnitPermission("sgr-other", "9999/9999", "TCP", "192.0.2.1/32", "other"),
				dbInstanceSecurityGroupRuleUnitPermission("sgr-new", "2383/2383", "TCP", "10.0.0.1/32", "wire rule"),
			)
		case "CreateDBInstanceSecurityGroupRule":
			return http.StatusOK, map[string]interface{}{"RequestId": "request-id", "Code": "200", "Message": "success"}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := dbInstanceSecurityGroupRuleUnitResource(t, client)
	resourceSchema, objectType := dbInstanceSecurityGroupRuleUnitResourceSchema(t, r)
	description := "wire rule"
	planValue := dbInstanceSecurityGroupRuleUnitPlan(t, objectType, "rm-wire", "2383/2383", "TCP", "10.0.0.1/32", &description, "5m")
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	if got := dbInstanceSecurityGroupRuleUnitStateString(t, resp.State, "id"); got != "rm-wire:sgr-new" {
		t.Fatalf("id = %q, want the newly appeared rule identity rm-wire:sgr-new", got)
	}
	createForm := fixture.form("CreateDBInstanceSecurityGroupRule")
	for name, want := range map[string]string{
		"DBInstanceId": "rm-wire",
		"PortRange":    "2383/2383",
		"IpProtocol":   "TCP",
		"SourceCidrIp": "10.0.0.1/32",
		"Description":  "wire rule",
		"RegionId":     "cn-hangzhou",
	} {
		if got := createForm.Get(name); got != want {
			t.Errorf("Create %s = %q, want %q", name, got, want)
		}
	}
	if got := createForm.Get("ClientToken"); got != "" {
		t.Errorf("Create sent ClientToken %q although the API contract has none", got)
	}
	describeForm := fixture.form("DescribeDBInstanceSecurityGroupRule")
	if got := describeForm.Get("DBInstanceId"); got != "rm-wire" {
		t.Errorf("Describe DBInstanceId = %q, want rm-wire", got)
	}
}

// TestUnitDbInstanceSecurityGroupRuleCreateLiteralNullConverges proves a
// literal "null" description no longer spins until the timeout: the planned
// value is compared in the same normalized form as the described echo.
func TestUnitDbInstanceSecurityGroupRuleCreateLiteralNullConverges(t *testing.T) {
	empty := true
	client, _ := dbInstanceSecurityGroupRuleUnitClient(t, func(_ *dbInstanceSecurityGroupRuleUnitFixture, form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "DescribeDBInstanceSecurityGroupRule":
			if empty {
				return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody()
			}
			// The created rule is echoed with the literal "null" sentinel.
			return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody(
				dbInstanceSecurityGroupRuleUnitPermission("sgr-null", "2383/2383", "TCP", "10.0.0.1/32", "null"),
			)
		case "CreateDBInstanceSecurityGroupRule":
			if got := form.Get("Description"); got != "null" {
				t.Errorf("Create Description = %q, want the configured literal null", got)
			}
			empty = false
			return http.StatusOK, map[string]interface{}{"RequestId": "request-id", "Code": "200", "Message": "success"}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})

	r := dbInstanceSecurityGroupRuleUnitResource(t, client)
	resourceSchema, objectType := dbInstanceSecurityGroupRuleUnitResourceSchema(t, r)
	description := "null"
	planValue := dbInstanceSecurityGroupRuleUnitPlan(t, objectType, "rm-wire", "2383/2383", "TCP", "10.0.0.1/32", &description, "2s")
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create with a literal null description returned diagnostics: %v", resp.Diagnostics)
	}
	if got := dbInstanceSecurityGroupRuleUnitStateString(t, resp.State, "id"); got != "rm-wire:sgr-null" {
		t.Fatalf("id = %q, want rm-wire:sgr-null", got)
	}
	if got := dbInstanceSecurityGroupRuleUnitStateString(t, resp.State, "description"); got != "null" {
		t.Fatalf("description = %q, want the configured literal null preserved in state", got)
	}
}

// TestUnitDbInstanceSecurityGroupRuleReadExposesOutOfBandClear proves a
// non-empty description cleared on the server is not masked by the prior
// state.
func TestUnitDbInstanceSecurityGroupRuleReadExposesOutOfBandClear(t *testing.T) {
	client, _ := dbInstanceSecurityGroupRuleUnitClient(t, func(_ *dbInstanceSecurityGroupRuleUnitFixture, form url.Values) (int, interface{}) {
		return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody(
			dbInstanceSecurityGroupRuleUnitPermission("sgr-1", "2383/2383", "TCP", "10.0.0.1/32", ""),
		)
	})
	r := dbInstanceSecurityGroupRuleUnitResource(t, client)
	resourceSchema, objectType := dbInstanceSecurityGroupRuleUnitResourceSchema(t, r)
	description := "managed description"
	stateValue := dbInstanceSecurityGroupRuleUnitState(t, objectType, "rm-wire:sgr-1", "rm-wire", "2383/2383", "TCP", "10.0.0.1/32", &description)
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	if got := dbInstanceSecurityGroupRuleUnitStateString(t, resp.State, "description"); got != "" {
		t.Fatalf("description = %q, want the empty server value so the drift is visible", got)
	}
}

// TestUnitDbInstanceSecurityGroupRuleReadKeepsConfiguredEmptyDescription proves
// an explicitly empty description still round-trips without a permadiff.
func TestUnitDbInstanceSecurityGroupRuleReadKeepsConfiguredEmptyDescription(t *testing.T) {
	client, _ := dbInstanceSecurityGroupRuleUnitClient(t, func(_ *dbInstanceSecurityGroupRuleUnitFixture, form url.Values) (int, interface{}) {
		return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody(
			dbInstanceSecurityGroupRuleUnitPermission("sgr-1", "2383/2383", "TCP", "10.0.0.1/32", "null"),
		)
	})
	r := dbInstanceSecurityGroupRuleUnitResource(t, client)
	resourceSchema, objectType := dbInstanceSecurityGroupRuleUnitResourceSchema(t, r)
	description := ""
	stateValue := dbInstanceSecurityGroupRuleUnitState(t, objectType, "rm-wire:sgr-1", "rm-wire", "2383/2383", "TCP", "10.0.0.1/32", &description)
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	if dbInstanceSecurityGroupRuleUnitStateNull(t, resp.State, "description") {
		t.Fatal("an explicitly empty description became null")
	}
	if got := dbInstanceSecurityGroupRuleUnitStateString(t, resp.State, "description"); got != "" {
		t.Fatalf("description = %q, want the configured empty value", got)
	}
}

// TestUnitDbInstanceSecurityGroupRuleUpdateWire asserts the modify wire: the
// whole rule body including the stable rule ID is sent, and the read-back keeps
// the same resource ID.
func TestUnitDbInstanceSecurityGroupRuleUpdateWire(t *testing.T) {
	client, fixture := dbInstanceSecurityGroupRuleUnitClient(t, func(_ *dbInstanceSecurityGroupRuleUnitFixture, form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "ModifyDBInstanceSecurityGroupRule":
			return http.StatusOK, map[string]interface{}{"RequestId": "request-id", "Code": "200", "Message": "success"}
		case "DescribeDBInstanceSecurityGroupRule":
			return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody(
				dbInstanceSecurityGroupRuleUnitPermission("sgr-1", "2384/2384", "UDP", "10.0.0.2/32", "updated rule"),
			)
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := dbInstanceSecurityGroupRuleUnitResource(t, client)
	resourceSchema, objectType := dbInstanceSecurityGroupRuleUnitResourceSchema(t, r)
	oldDescription := "old rule"
	stateValue := dbInstanceSecurityGroupRuleUnitState(t, objectType, "rm-wire:sgr-1", "rm-wire", "2383/2383", "TCP", "10.0.0.1/32", &oldDescription)
	newDescription := "updated rule"
	planValue := dbInstanceSecurityGroupRuleUnitPlan(t, objectType, "rm-wire", "2384/2384", "UDP", "10.0.0.2/32", &newDescription, "5m")
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}
	modifyForm := fixture.form("ModifyDBInstanceSecurityGroupRule")
	for name, want := range map[string]string{
		"SecurityGroupRuleId": "sgr-1",
		"DBInstanceId":        "rm-wire",
		"PortRange":           "2384/2384",
		"IpProtocol":          "UDP",
		"SourceCidrIp":        "10.0.0.2/32",
		"Description":         "updated rule",
	} {
		if got := modifyForm.Get(name); got != want {
			t.Errorf("Modify %s = %q, want %q", name, got, want)
		}
	}
	if got := dbInstanceSecurityGroupRuleUnitStateString(t, resp.State, "id"); got != "rm-wire:sgr-1" {
		t.Fatalf("id = %q, want the rule identity kept across the update", got)
	}
}

// TestUnitDbInstanceSecurityGroupRuleDeleteParentInstanceGone proves a delete
// whose rule describe answers an error still succeeds once the parent instance
// is confirmed gone, and that the delete wire names the rule ID.
func TestUnitDbInstanceSecurityGroupRuleDeleteParentInstanceGone(t *testing.T) {
	client, fixture := dbInstanceSecurityGroupRuleUnitClient(t, func(_ *dbInstanceSecurityGroupRuleUnitFixture, form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "DeleteDBInstanceSecurityGroupRule":
			return dbInstanceSecurityGroupRuleUnitError("InvokeProxyFailure")
		case "DescribeDBInstanceAttribute":
			return dbInstanceSecurityGroupRuleUnitError("InvalidDBInstanceId.NotFound")
		case "DescribeDBInstanceSecurityGroupRule":
			return dbInstanceSecurityGroupRuleUnitError("InvokeProxyFailure")
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := dbInstanceSecurityGroupRuleUnitResource(t, client)
	resourceSchema, objectType := dbInstanceSecurityGroupRuleUnitResourceSchema(t, r)
	stateValue := dbInstanceSecurityGroupRuleUnitState(t, objectType, "rm-wire:sgr-1", "rm-wire", "2383/2383", "TCP", "10.0.0.1/32", nil)
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete of a rule whose instance is gone returned diagnostics: %v", resp.Diagnostics)
	}
	deleteForm := fixture.form("DeleteDBInstanceSecurityGroupRule")
	if got := deleteForm.Get("SecurityGroupRuleIds"); got != "sgr-1" {
		t.Errorf("Delete SecurityGroupRuleIds = %q, want sgr-1", got)
	}
	if fixture.count("DescribeDBInstanceAttribute") == 0 {
		t.Error("the delete did not confirm the parent instance was gone")
	}
}

// TestUnitDbInstanceSecurityGroupRuleCreateDoesNotAdoptExistingRule proves a
// pre-existing rule with equal attributes is never taken over: with no new ID
// appearing before the create timeout, the create fails and leaves the existing
// rule alone.
func TestUnitDbInstanceSecurityGroupRuleCreateDoesNotAdoptExistingRule(t *testing.T) {
	client, fixture := dbInstanceSecurityGroupRuleUnitClient(t, func(_ *dbInstanceSecurityGroupRuleUnitFixture, form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "DescribeDBInstanceSecurityGroupRule":
			return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody(
				dbInstanceSecurityGroupRuleUnitPermission("sgr-old", "2383/2383", "TCP", "10.0.0.1/32", "existing rule"),
			)
		case "CreateDBInstanceSecurityGroupRule":
			return http.StatusOK, map[string]interface{}{"RequestId": "request-id", "Code": "200", "Message": "success"}
		case "DeleteDBInstanceSecurityGroupRule":
			return http.StatusOK, map[string]interface{}{"RequestId": "request-id", "Code": "200", "Message": "success"}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := dbInstanceSecurityGroupRuleUnitResource(t, client)
	resourceSchema, objectType := dbInstanceSecurityGroupRuleUnitResourceSchema(t, r)
	description := "existing rule"
	planValue := dbInstanceSecurityGroupRuleUnitPlan(t, objectType, "rm-wire", "2383/2383", "TCP", "10.0.0.1/32", &description, "1s")
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Create adopted the pre-existing rule instead of failing")
	}
	if got := dbInstanceSecurityGroupRuleUnitStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("Create admitted id %q for a rule it did not create", got)
	}
	if got := fixture.count("DeleteDBInstanceSecurityGroupRule"); got != 0 {
		t.Fatalf("rollback sent %d deletes, want 0: the pre-existing rule must not be deleted", got)
	}
}

// TestUnitDbInstanceSecurityGroupRuleCreateRollbackDeletesCreatedRule proves a
// failed read-back rolls back only the rule this create added.
func TestUnitDbInstanceSecurityGroupRuleCreateRollbackDeletesCreatedRule(t *testing.T) {
	// The pre-create snapshot must be empty, so the fixture starts by answering
	// empty and switches to the created rule after the create action.
	empty := true
	client, fixture := dbInstanceSecurityGroupRuleUnitClient(t, func(_ *dbInstanceSecurityGroupRuleUnitFixture, form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "DescribeDBInstanceSecurityGroupRule":
			if empty {
				return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody()
			}
			return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody(
				dbInstanceSecurityGroupRuleUnitPermission("sgr-created", "2383/2383", "TCP", "10.0.0.1/32", "server rewrote the description"),
			)
		case "CreateDBInstanceSecurityGroupRule":
			empty = false
			return http.StatusOK, map[string]interface{}{"RequestId": "request-id", "Code": "200", "Message": "success"}
		case "DeleteDBInstanceSecurityGroupRule":
			return http.StatusOK, map[string]interface{}{"RequestId": "request-id", "Code": "200", "Message": "success"}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})

	r := dbInstanceSecurityGroupRuleUnitResource(t, client)
	resourceSchema, objectType := dbInstanceSecurityGroupRuleUnitResourceSchema(t, r)
	description := "wanted description"
	planValue := dbInstanceSecurityGroupRuleUnitPlan(t, objectType, "rm-wire", "2383/2383", "TCP", "10.0.0.1/32", &description, "1s")
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Create with a never-matching description returned no error")
	}
	deleteForms := 0
	deletedRule := ""
	for _, form := range fixture.forms {
		if form.Get("Action") == "DeleteDBInstanceSecurityGroupRule" {
			deleteForms++
			deletedRule = form.Get("SecurityGroupRuleIds")
		}
	}
	if deleteForms != 1 || deletedRule != "sgr-created" {
		t.Fatalf("rollback deleted %d rules (last %q), want exactly the created sgr-created", deleteForms, deletedRule)
	}
}

// TestUnitDbInstanceSecurityGroupRuleCreateDoesNotRetryUnlistedCode proves the
// create does not replay an unlisted 400 concurrency code: without an
// idempotency token a replay could duplicate the rule.
func TestUnitDbInstanceSecurityGroupRuleCreateDoesNotRetryUnlistedCode(t *testing.T) {
	client, fixture := dbInstanceSecurityGroupRuleUnitClient(t, func(_ *dbInstanceSecurityGroupRuleUnitFixture, form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "DescribeDBInstanceSecurityGroupRule":
			return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody()
		case "CreateDBInstanceSecurityGroupRule":
			return dbInstanceSecurityGroupRuleUnitError("ConcurrentLimit")
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := dbInstanceSecurityGroupRuleUnitResource(t, client)
	resourceSchema, objectType := dbInstanceSecurityGroupRuleUnitResourceSchema(t, r)
	planValue := dbInstanceSecurityGroupRuleUnitPlan(t, objectType, "rm-wire", "2383/2383", "TCP", "10.0.0.1/32", nil, "2s")
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Create with an unlisted concurrency rejection returned no error")
	}
	if got := fixture.count("CreateDBInstanceSecurityGroupRule"); got != 1 {
		t.Fatalf("Create was sent %d times, want a single attempt for a non-idempotent API", got)
	}
}

// TestUnitDbInstanceSecurityGroupRuleRollbackStopsOnCancelledContext proves the
// rollback writes are guarded: a context cancelled after the describing step
// sends no delete.
func TestUnitDbInstanceSecurityGroupRuleRollbackStopsOnCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	client, fixture := dbInstanceSecurityGroupRuleUnitClient(t, func(_ *dbInstanceSecurityGroupRuleUnitFixture, form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "DescribeDBInstanceSecurityGroupRule":
			cancel()
			return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody(
				dbInstanceSecurityGroupRuleUnitPermission("sgr-created", "2383/2383", "TCP", "10.0.0.1/32", "created"),
			)
		case "DeleteDBInstanceSecurityGroupRule":
			return http.StatusOK, map[string]interface{}{"RequestId": "request-id", "Code": "200", "Message": "success"}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	plan := &dbInstanceSecurityGroupRuleResourceModel{
		InstanceId:   types.StringValue("rm-wire"),
		PortRange:    types.StringValue("2383/2383"),
		IpProtocol:   types.StringValue("TCP"),
		SourceCidrIp: types.StringValue("10.0.0.1/32"),
		Description:  types.StringValue("created"),
	}

	dbInstanceSecurityGroupRuleRollbackCreated(ctx, client, plan, map[string]struct{}{})

	if got := fixture.count("DeleteDBInstanceSecurityGroupRule"); got != 0 {
		t.Fatalf("a cancelled rollback sent %d deletes, want 0", got)
	}
}

// TestUnitDbInstanceSecurityGroupRulesDataSourceWire asserts the data source
// wire and response identity: the filters are applied on the described list and
// the reported IDs belong to the matching rules.
func TestUnitDbInstanceSecurityGroupRulesDataSourceWire(t *testing.T) {
	client, fixture := dbInstanceSecurityGroupRuleUnitClient(t, func(_ *dbInstanceSecurityGroupRuleUnitFixture, form url.Values) (int, interface{}) {
		if form.Get("Action") != "DescribeDBInstanceSecurityGroupRule" {
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
		return http.StatusOK, dbInstanceSecurityGroupRuleUnitDescribeBody(
			dbInstanceSecurityGroupRuleUnitPermission("sgr-a", "443/443", "TCP", "10.0.0.0/8", "first"),
			dbInstanceSecurityGroupRuleUnitPermission("sgr-b", "1444/1444", "UDP", "172.16.0.0/12", "second"),
		)
	})
	d := dbInstanceSecurityGroupRuleUnitDataSource(t, client)
	dsSchema, objectType := dbInstanceSecurityGroupRuleUnitDataSourceSchema(t, d)
	configValue := dbInstanceSecurityGroupRuleUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "rm-wire"),
		"port_range":  tftypes.NewValue(tftypes.String, "443/443"),
	})
	resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: dsSchema, Raw: configValue}}

	d.Read(context.Background(), fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: dsSchema, Raw: configValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("data source Read returned diagnostics: %v", resp.Diagnostics)
	}
	ids := dbInstanceSecurityGroupRuleUnitStateIds(t, resp.State, "ids")
	if len(ids) != 1 || ids[0] != "sgr-a" {
		t.Fatalf("ids = %v, want exactly the rule matching the port filter (sgr-a)", ids)
	}
	if got := dbInstanceSecurityGroupRuleUnitStateString(t, resp.State, "region_id"); got != "cn-hangzhou" {
		t.Fatalf("region_id = %q, want cn-hangzhou", got)
	}
	if got := fixture.form("DescribeDBInstanceSecurityGroupRule").Get("DBInstanceId"); got != "rm-wire" {
		t.Errorf("Describe DBInstanceId = %q, want rm-wire", got)
	}
}
