package consistency

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func docsFromArgumentLine(t *testing.T, line string) DocsAttribute {
	t.Helper()
	attribute := parseMatchLine(argsWords(line), "Argument", "")
	if attribute == nil {
		t.Fatalf("parseMatchLine returned nil for %q", line)
	}
	return *attribute
}

func docsFromAttributeLine(t *testing.T, line string) DocsAttribute {
	t.Helper()
	attribute := parseMatchLine(attrWords(line), "Attribute", "")
	if attribute == nil {
		t.Fatalf("parseMatchLine returned nil for %q", line)
	}
	return *attribute
}

func findingMessages(findings []finding) []string {
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		out = append(out, f.Message)
	}
	return out
}

func hasContains(messages []string, substr string) bool {
	for _, m := range messages {
		if strings.Contains(m, substr) {
			return true
		}
	}
	return false
}

func TestConsistencyCheckUnmarkedOptionalStillFails(t *testing.T) {
	docs := map[string]DocsAttribute{
		"balancers.tags": docsFromAttributeLine(t, "    * `tags` - The tag of the resource."),
	}
	if docs["balancers.tags"].Optional {
		t.Fatal("unmarked docs must parse Optional=false")
	}
	findings := compareAttributes(docs, Schema{
		"balancers.tags": {Name: "balancers.tags", Optional: true},
	})
	if len(findings) == 0 {
		t.Error("should FAIL when schema Optional=true but docs has no (Optional) modifier")
	}
}

func TestConsistencyCheckMarkedOptionalPasses(t *testing.T) {
	docs := map[string]DocsAttribute{
		"balancers.tags": docsFromAttributeLine(t, "    * `tags` - (Optional) The tag of the resource."),
	}
	if !docs["balancers.tags"].Optional {
		t.Fatal("marked docs must parse Optional=true")
	}
	findings := compareAttributes(docs, Schema{
		"balancers.tags": {Name: "balancers.tags", Optional: true},
	})
	if len(findings) != 0 {
		t.Errorf("should PASS when schema Optional=true and docs marks (Optional), got %v", findingMessages(findings))
	}
}

func TestConsistencyCheckComputedOnlyDocsOptionalRejected(t *testing.T) {
	docs := map[string]DocsAttribute{
		"status": docsFromArgumentLine(t, "* `status` - (Optional) The status of the client certificate."),
	}
	if !docs["status"].Optional {
		t.Fatalf("counterexample docs must parse Optional=true")
	}
	findings := compareAttributes(docs, Schema{
		"status": {Name: "status", Computed: true},
	})
	msgs := findingMessages(findings)
	if len(msgs) == 0 {
		t.Fatal("should FAIL when a Computed-only schema attribute is documented as (Optional)")
	}
	if !hasContains(msgs, "'status'") {
		t.Errorf("failure output must name the offending attribute 'status', got: %v", msgs)
	}
}

func TestConsistencyCheckComputedOnlyDocsRequiredRejected(t *testing.T) {
	docs := map[string]DocsAttribute{
		"ca_cert": docsFromArgumentLine(t, "* `ca_cert` - (Required) The client ca cert."),
	}
	if !docs["ca_cert"].Required {
		t.Fatal("counterexample docs must parse Required=true")
	}
	findings := compareAttributes(docs, Schema{
		"ca_cert": {Name: "ca_cert", Computed: true},
	})
	msgs := findingMessages(findings)
	if len(msgs) == 0 {
		t.Fatal("should FAIL when a Computed-only schema attribute is documented as (Required)")
	}
	if !hasContains(msgs, "'ca_cert'") {
		t.Errorf("failure output must name the offending attribute 'ca_cert', got: %v", msgs)
	}
}

func TestConsistencyCheckComputedOnlyCompliantDocsPass(t *testing.T) {
	cases := []struct {
		name        string
		schemaField string
		schemaDef   Attribute
		doc         DocsAttribute
	}{
		{"computed-only documented read-only", "status", Attribute{Name: "status", Computed: true}, docsFromAttributeLine(t, "  * `status` - The status of the client certificate.")},
		{"real optional", "name", Attribute{Name: "name", Optional: true}, docsFromArgumentLine(t, "* `name` - (Optional) The name of the client certificate.")},
		{"optional plus computed", "name", Attribute{Name: "name", Optional: true, Computed: true}, docsFromArgumentLine(t, "* `name` - (Optional) The name of the client certificate.")},
		{"required", "ssl_vpn_server_id", Attribute{Name: "ssl_vpn_server_id", Required: true}, docsFromArgumentLine(t, "* `ssl_vpn_server_id` - (Required) The ID of the SSL-VPN server.")},
	}
	for _, c := range cases {
		findings := compareAttributes(
			map[string]DocsAttribute{c.schemaField: c.doc},
			Schema{c.schemaField: c.schemaDef},
		)
		msgs := findingMessages(findings)
		if hasContains(msgs, "should not be marked") {
			t.Errorf("%s: reverse check must stay silent for compliant docs, got: %v", c.name, msgs)
		}
		if len(findings) != 0 {
			t.Errorf("%s: compliant docs should PASS, got %v", c.name, msgs)
		}
	}
}

func TestConsistencyCheckComputedOnlyProseNotReverseFlagged(t *testing.T) {
	schemaAttr := Schema{"status": {Name: "status", Computed: true}}
	cases := []string{
		"  * `status` - Optional metadata returned by the service.",
		"  * `status` - Required for subsequent API calls.",
		"  * `status` - (Optional metadata returned by the service).",
	}
	for _, line := range cases {
		attribute := docsFromAttributeLine(t, line)
		if attribute.Optional || attribute.Required {
			t.Errorf("prose %q must not parse modifiers, got %+v", line, attribute)
			continue
		}
		findings := compareAttributes(map[string]DocsAttribute{"status": attribute}, schemaAttr)
		if len(findings) != 0 {
			t.Errorf("prose %q must not trigger the reverse check, got %v", line, findingMessages(findings))
		}
	}
}

func TestConsistencyCheckSslVpnClientCertOriginalCounterexample(t *testing.T) {
	schemaAttrs := Schema{
		"ssl_vpn_server_id": {Name: "ssl_vpn_server_id", Required: true, ForceNew: true},
		"name":              {Name: "name", Optional: true},
		"status":            {Name: "status", Computed: true},
		"ca_cert":           {Name: "ca_cert", Computed: true},
		"client_cert":       {Name: "client_cert", Computed: true},
		"client_key":        {Name: "client_key", Computed: true},
		"client_config":     {Name: "client_config", Computed: true},
	}
	docLines := []string{
		"* `name` - (Optional) The name of the client certificate.",
		"* `ssl_vpn_server_id` - (Required, ForceNew) The ID of the SSL-VPN server.",
		"* `status` - (Optional) The status of the client certificate.",
		"* `ca_cert` - (Optional) The client ca cert.",
		"* `client_cert` - (Optional) The client cert.",
		"* `client_key` - (Optional) The client key.",
		"* `client_config` - (Optional) The vpn client config.",
	}
	docs := make(map[string]DocsAttribute, len(docLines))
	for _, line := range docLines {
		attribute := docsFromArgumentLine(t, line)
		docs[attribute.Name] = attribute
	}
	findings := compareAttributes(docs, schemaAttrs)
	if len(findings) == 0 {
		t.Fatal("should FAIL on the original ssl_vpn_client_cert counterexample")
	}
	msgs := findingMessages(findings)
	for _, field := range []string{"status", "ca_cert", "client_cert", "client_key", "client_config"} {
		if !hasContains(msgs, "'"+field+"'") {
			t.Errorf("failure output must name the misdocumented attribute %q, got: %v", field, msgs)
		}
	}
}

func TestConsistencyCheckSslVpnClientCertCorrectedDocsPass(t *testing.T) {
	schemaAttrs := Schema{
		"ssl_vpn_server_id": {Name: "ssl_vpn_server_id", Required: true, ForceNew: true},
		"name":              {Name: "name", Optional: true},
		"status":            {Name: "status", Computed: true},
		"ca_cert":           {Name: "ca_cert", Computed: true},
		"client_cert":       {Name: "client_cert", Computed: true},
		"client_key":        {Name: "client_key", Computed: true},
		"client_config":     {Name: "client_config", Computed: true},
	}
	docs := make(map[string]DocsAttribute)
	for _, line := range []string{
		"* `name` - (Optional) The name of the client certificate.",
		"* `ssl_vpn_server_id` - (Required, ForceNew) The ID of the SSL-VPN server.",
	} {
		attribute := docsFromArgumentLine(t, line)
		docs[attribute.Name] = attribute
	}
	for _, line := range []string{
		"  * `status` - The status of the client certificate.",
		"  * `ca_cert` - The client ca cert.",
		"  * `client_cert` - The client cert.",
		"  * `client_key` - The client key.",
		"  * `client_config` - The vpn client config.",
	} {
		attribute := docsFromAttributeLine(t, line)
		docs[attribute.Name] = attribute
	}
	if findings := compareAttributes(docs, schemaAttrs); len(findings) != 0 {
		t.Errorf("corrected ssl_vpn_client_cert docs should PASS, got %v", findingMessages(findings))
	}
}

func TestFrameworkObjectTypeFieldsInheritParentConfigurability(t *testing.T) {
	schemaAttrs := FlattenFrameworkSchema(map[string]map[string]interface{}{
		"listeners":                {"Name": "listeners", "Type": "TypeSet", "Required": true},
		"listeners.port":           {"Name": "port", "Type": "TypeInt", "FromTypeList": true},
		"instances":                {"Name": "instances", "Type": "TypeList", "Computed": true},
		"instances.listeners":      {"Name": "listeners", "Type": "TypeList", "FromTypeList": true},
		"instances.listeners.port": {"Name": "port", "Type": "TypeInt", "FromTypeList": true},
	})
	validDocs := map[string]DocsAttribute{
		"listeners":                {Name: "listeners", Required: true},
		"listeners.port":           {Name: "listeners.port", Required: true},
		"instances":                {Name: "instances"},
		"instances.listeners":      {Name: "instances.listeners"},
		"instances.listeners.port": {Name: "instances.listeners.port"},
	}
	if findings := compareAttributes(validDocs, schemaAttrs); len(findings) != 0 {
		t.Fatalf("configurable ObjectType child with (Required) and computed ObjectType child without modifiers should PASS, got %v", findingMessages(findings))
	}

	invalidDocs := map[string]DocsAttribute{
		"listeners":                {Name: "listeners", Required: true},
		"listeners.port":           {Name: "listeners.port", Required: true},
		"instances":                {Name: "instances"},
		"instances.listeners":      {Name: "instances.listeners"},
		"instances.listeners.port": {Name: "instances.listeners.port", Optional: true},
	}
	findings := compareAttributes(invalidDocs, schemaAttrs)
	if len(findings) == 0 {
		t.Fatal("computed ObjectType child wrongly marked (Optional) must FAIL")
	}
	if !hasContains(findingMessages(findings), "'instances.listeners.port'") {
		t.Errorf("expected failure naming instances.listeners.port, got: %v", findingMessages(findings))
	}
}

func TestConsistencyCheckNestedBlockTypeTokenInAttributesReference(t *testing.T) {
	body := "## Argument Reference\n\n" +
		"* `ip_whitelist` - (Optional, Set) The ip whitelist. See below.\n\n" +
		"## Attributes Reference\n\n" +
		"* `id` - The ID.\n\n" +
		"---\n\n" +
		"### `ip_whitelist`\n\n" +
		"The `ip_whitelist` block supports the following:\n\n" +
		"* `group_name` - (Optional) The name of the whitelist group.\n" +
		"* `ip_version` - (Optional) The IP version of the group.\n" +
		"* `ip_list` - (Optional, List) The IP addresses or CIDR blocks in this group.\n" +
		"## Timeouts\n"
	docs, err := indentFixtureDocs(t, "fixture_nested_type_token", body)
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if !docs["ip_whitelist.ip_list"].Optional {
		t.Fatalf("ip_whitelist.ip_list Optional = false, want true parsed from \"(Optional, List)\"")
	}
	if got := docs["ip_list"].Name; got != "" {
		t.Fatalf("the block heading must scope its bullets, got a bare %q entry", got)
	}
	schemaAttrs := FlattenSDKv2Schema(map[string]*schema.Schema{
		"ip_whitelist": {
			Type:     schema.TypeSet,
			Optional: true,
			Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"group_name": {Type: schema.TypeString, Optional: true},
				"ip_version": {Type: schema.TypeString, Optional: true},
				"ip_list": {
					Type:     schema.TypeSet,
					Optional: true,
					MinItems: 1,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
			}},
		},
	})
	findings := compareAttributes(docs, schemaAttrs)
	if len(findings) != 0 {
		t.Fatalf("a nested block documented (Optional, List) must PASS: the doc does mark the field Optional, got %v", findingMessages(findings))
	}
}

func frameworkTimeoutsFixtureBody(extraArgumentLine string) string {
	return "## Argument Reference\n\n" +
		"* `data_set_name` - (Required) The name of the data set.\n\n" +
		extraArgumentLine +
		"* `timeouts` - (Optional, Object) See [timeouts](#timeouts) below.\n\n" +
		"---\n\n" +
		"### `timeouts`\n\n" +
		"The `timeouts` block supports the following:\n\n" +
		"* `create` - (Optional, String) Used when creating the data set.\n" +
		"* `update` - (Optional, String) Used when updating the data set.\n" +
		"* `delete` - (Optional, String) Used when deleting the data set.\n\n" +
		"## Attributes Reference\n\n" +
		"* `id` - The ID of the data set.\n"
}

func frameworkTimeoutsFixtureSchema() Schema {
	return FlattenFrameworkSchema(map[string]map[string]interface{}{
		"data_set_name": {"Name": "data_set_name", "Type": "TypeString", "Required": true},
		"timeouts":      {"Name": "timeouts"},
	})
}

func TestConsistencyCheckFrameworkTimeoutsNestedDocsPass(t *testing.T) {
	schemaAttrs := frameworkTimeoutsFixtureSchema()
	docs, err := structureFixtureDocs(t, "fixture_framework_timeouts", frameworkTimeoutsFixtureBody(""), schemaAttrs.Keys())
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if !docs["timeouts"].Optional {
		t.Fatal("the parent timeouts entry must parse as (Optional, Object)")
	}
	for _, member := range []string{"timeouts.create", "timeouts.update", "timeouts.delete"} {
		if _, ok := docs[member]; !ok {
			t.Fatalf("fixture must expand the `###` timeouts sub-section into %q, got %v", member, docs)
		}
	}
	findings := compareAttributes(docs, schemaAttrs)
	if len(findings) != 0 {
		t.Fatalf("an official timeouts.Block documented as an R8.11 `###` timeouts sub-section must PASS, got %v", findingMessages(findings))
	}
	for _, f := range findings {
		if strings.Contains(f.Message, "timeouts") {
			t.Errorf("timeouts members must not be reported, got: %s", f.Message)
		}
	}
}

func TestConsistencyCheckFrameworkTimeoutsKeepsReverseCheck(t *testing.T) {
	schemaAttrs := frameworkTimeoutsFixtureSchema()
	docs, err := structureFixtureDocs(t, "fixture_framework_timeouts_ghost", frameworkTimeoutsFixtureBody("* `ghost_attribute` - (Optional) A field the schema does not declare.\n\n"), schemaAttrs.Keys())
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	findings := compareAttributes(docs, schemaAttrs)
	msgs := findingMessages(findings)
	if !hasContains(msgs, "'ghost_attribute' which described in the docs not found in the resource schema") {
		t.Errorf("expected the reverse failure to name ghost_attribute, got: %v", msgs)
	}
	for _, m := range msgs {
		if strings.Contains(m, "timeouts.") {
			t.Errorf("timeouts members must stay exempt, got: %s", m)
		}
	}
}

func legacyTimeoutsFixtureBody() string {
	return "## Argument Reference\n\n" +
		"* `data_set_name` - (Required) The name of the data set.\n\n" +
		"* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.\n\n" +
		"## Attributes Reference\n\n" +
		"* `id` - The ID of the data set.\n\n" +
		"## Timeouts\n\n" +
		"* `create` - (Optional) Used when creating the data set.\n" +
		"* `update` - (Optional) Used when updating the data set.\n" +
		"* `delete` - (Optional) Used when deleting the data set.\n"
}

func TestConsistencyCheckFrameworkLegacyTimeoutsSectionPasses(t *testing.T) {
	schemaAttrs := frameworkTimeoutsFixtureSchema()
	docs, err := structureFixtureDocs(t, "fixture_framework_timeouts_legacy", legacyTimeoutsFixtureBody(), schemaAttrs.Keys())
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if _, ok := docs["timeouts"]; !ok {
		t.Fatalf("the legacy parent timeouts bullet must still be recorded, got %v", docs)
	}
	if _, ok := docs["timeouts.create"]; ok {
		t.Fatalf("the legacy `## Timeouts` section must not be parsed as documented attributes, got %v", docs)
	}
	if findings := compareAttributes(docs, schemaAttrs); len(findings) != 0 {
		t.Fatalf("a legacy `## Timeouts` page must keep passing for a framework resource, got %v", findingMessages(findings))
	}
}

func TestConsistencyCheckTimeoutsEntryWithoutSchemaBlockPasses(t *testing.T) {
	schemaAttrs := FlattenFrameworkSchema(map[string]map[string]interface{}{
		"data_set_name": {"Name": "data_set_name", "Type": "TypeString", "Required": true},
	})
	docs, err := structureFixtureDocs(t, "fixture_legacy_timeouts_no_block", legacyTimeoutsFixtureBody(), schemaAttrs.Keys())
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if _, ok := docs["timeouts"]; !ok {
		t.Fatalf("fixture must record the parent timeouts bullet, got %v", docs)
	}
	if findings := compareAttributes(docs, schemaAttrs); len(findings) != 0 {
		t.Fatalf("a documented timeouts entry without a schema block must be tolerated, got %v", findingMessages(findings))
	}
}

func schemaForTwoSpaceFixture() Schema {
	sdk := map[string]*schema.Schema{
		"id":             {Type: schema.TypeString},
		"engine_version": {Type: schema.TypeString},
		"endpoints": {
			Type: schema.TypeList,
			Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"computing_group_id": {Type: schema.TypeString},
				"ports": {
					Type: schema.TypeList,
					Elem: &schema.Resource{Schema: map[string]*schema.Schema{
						"port":     {Type: schema.TypeString},
						"protocol": {Type: schema.TypeString},
					}},
				},
				"status": {Type: schema.TypeString},
				"vpc_id": {Type: schema.TypeString},
			}},
		},
	}
	return FlattenSDKv2Schema(sdk)
}

func twoSpaceFixtureBody(extraLine string) string {
	return "## Attributes Reference\n\n" +
		"* `id` - The ID.\n" +
		"* `endpoints` - List of endpoint details.\n" +
		"  * `computing_group_id` - The computing group ID.\n" +
		"  * `ports` - A list of port details.\n" +
		"    * `port` - The access port.\n" +
		"    * `protocol` - The protocol type.\n" +
		"  * `status` - Status.\n" +
		"  * `vpc_id` - The VPC ID.\n" + extraLine +
		"* `engine_version` - The engine version.\n" +
		"## Timeouts\n"
}

func TestIndentConsistencyCheckMatchingPasses(t *testing.T) {
	attrs, err := indentFixtureDocs(t, "fixture_consistency_pass", twoSpaceFixtureBody(""))
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if findings := compareAttributes(attrs, schemaForTwoSpaceFixture()); len(findings) != 0 {
		t.Errorf("should PASS for a two-space nested doc with a matching schema, got %v", findingMessages(findings))
	}
}

func TestIndentConsistencyCheckMissingFieldFails(t *testing.T) {
	body := "## Attributes Reference\n\n" +
		"* `id` - The ID.\n" +
		"* `endpoints` - List of endpoint details.\n" +
		"  * `computing_group_id` - The computing group ID.\n" +
		"  * `status` - Status.\n" +
		"* `engine_version` - The engine version.\n" +
		"## Timeouts\n"
	attrs, err := indentFixtureDocs(t, "fixture_missing_field", body)
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if findings := compareAttributes(attrs, schemaForTwoSpaceFixture()); len(findings) == 0 {
		t.Error("should FAIL when a schema field is missing from the docs")
	}
}

func TestIndentConsistencyCheckExtraDocFieldFails(t *testing.T) {
	attrs, err := indentFixtureDocs(t, "fixture_extra_field", twoSpaceFixtureBody("  * `ghost_field` - Not in schema.\n"))
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if findings := compareAttributes(attrs, schemaForTwoSpaceFixture()); len(findings) == 0 {
		t.Error("should FAIL when the docs describe a field absent from the schema")
	}
}

func TestIndentConsistencyCheckOptionalMismatchFails(t *testing.T) {
	attrs, err := indentFixtureDocs(t, "fixture_optional_mismatch", twoSpaceFixtureBody(""))
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	sch := schemaForTwoSpaceFixture()
	port := sch["endpoints.ports.port"]
	port.Optional = true
	sch["endpoints.ports.port"] = port
	if findings := compareAttributes(attrs, sch); len(findings) == 0 {
		t.Error("should FAIL when schema Optional is unmarked in the docs")
	}
}
