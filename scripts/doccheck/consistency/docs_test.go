package consistency

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func attrWords(line string) []string {
	return attributeFieldRe.FindStringSubmatch(line)
}

func argsWords(line string) []string {
	return argumentFieldRe.FindStringSubmatch(line)
}

func attrNames(attrs map[string]DocsAttribute) []string {
	out := make([]string, 0, len(attrs))
	for k := range attrs {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func keySet(keys ...string) map[string]struct{} {
	out := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		out[key] = struct{}{}
	}
	return out
}

// indentFixtureDocs writes body to a temp docs page and parses it with a nil
// schema key set, keeping the historical "every block heading prefixes"
// assumption the indentation fixtures describe.
func indentFixtureDocs(t *testing.T, stem, body string) (map[string]DocsAttribute, error) {
	t.Helper()
	dir := t.TempDir()
	filePath := filepath.Join(dir, stem+".html.markdown")
	if err := os.WriteFile(filePath, []byte(body), 0o644); err != nil {
		t.Fatalf("write fixture %s: %s", filePath, err)
	}
	attrs, _, err := parseResourceDocs("alicloud_"+stem, dir+"/", true, nil)
	return attrs, err
}

func structureFixtureDocs(t *testing.T, stem, body string, schemaKeys map[string]struct{}) (map[string]DocsAttribute, error) {
	t.Helper()
	attrs, _, err := indentFixtureDocsWithKeys(t, stem, body, schemaKeys)
	return attrs, err
}

func indentFixtureDocsWithKeys(t *testing.T, stem, body string, schemaKeys map[string]struct{}) (map[string]DocsAttribute, []string, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, stem+".html.markdown"), []byte(body), 0o644); err != nil {
		t.Fatalf("write fixture: %s", err)
	}
	return parseResourceDocs("alicloud_"+stem, dir+"/", true, schemaKeys)
}

func structureFixtureDuplicates(t *testing.T, stem, body string, schemaKeys map[string]struct{}) []string {
	t.Helper()
	_, duplicates, err := indentFixtureDocsWithKeys(t, stem, body, schemaKeys)
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	return duplicates
}

func TestParseMatchLineAttributeOptional(t *testing.T) {
	words := attrWords("    * `tags` - (Optional) The tag of the resource.")
	if words == nil {
		t.Fatal("attribute line did not match")
	}
	got := parseMatchLine(words, "Attribute", "balancers")
	if got == nil {
		t.Fatal("parseMatchLine returned nil")
	}
	if got.Name != "balancers.tags" {
		t.Errorf("Name = %q, want %q", got.Name, "balancers.tags")
	}
	if !got.Optional {
		t.Error("Optional = false, want true (doc marks (Optional))")
	}
	if got.Required || got.ForceNew || got.Deprecated != "" {
		t.Errorf("only Optional expected, got Required=%v ForceNew=%v Deprecated=%q", got.Required, got.ForceNew, got.Deprecated)
	}
}

func TestParseMatchLineAttributeRequiredForceNew(t *testing.T) {
	words := attrWords("    * `id` - (Required, ForceNew) The identifier.")
	got := parseMatchLine(words, "Attribute", "")
	if got == nil {
		t.Fatal("parseMatchLine returned nil")
	}
	if !got.Required {
		t.Error("Required = false, want true")
	}
	if !got.ForceNew {
		t.Errorf("ForceNew = false, want true")
	}
	if got.Optional {
		t.Error("Optional = true, want false")
	}
}

func TestParseMatchLineAttributeDeprecatedPreserved(t *testing.T) {
	words := attrWords("    * `old_field` - (Deprecated) use `new_field` instead.")
	got := parseMatchLine(words, "Attribute", "")
	if got == nil {
		t.Fatal("parseMatchLine returned nil")
	}
	if got.Deprecated != "Deprecated since" {
		t.Errorf("Deprecated = %q, want %q", got.Deprecated, "Deprecated since")
	}
	if got.Optional || got.Required || got.ForceNew {
		t.Errorf("Deprecated-only line should not set Optional/Required/ForceNew, got %+v", got)
	}
}

func TestParseMatchLineAttributeNoModifier(t *testing.T) {
	words := attrWords("    * `status` - The status of the NLB instance.")
	got := parseMatchLine(words, "Attribute", "")
	if got == nil {
		t.Fatal("parseMatchLine returned nil")
	}
	if got.Optional || got.Required || got.ForceNew || got.Deprecated != "" {
		t.Errorf("plain output attribute should have no modifiers, got %+v", got)
	}
}

func TestParseMatchLineAttributeRootName(t *testing.T) {
	words := attrWords("    * `tags` - (Optional) The tag of the resource.")
	got := parseMatchLine(words, "Attribute", "balancers")
	if got == nil || got.Name != "balancers.tags" {
		t.Fatalf("Name = %v, want %q", got, "balancers.tags")
	}
}

func TestParseMatchLineAttributeProseNotModifier(t *testing.T) {
	cases := []string{
		"    * `status` - Optional metadata returned by the service.",
		"    * `id` - Required for subsequent API calls.",
		"    * `field` - ForceNew is not supported for this field.",
		"    * `field` - Use Optional when configuring the block.",
		"    * `field` - This is Required for the resource to work.",
		"    * `field` - The ForceNew behavior is documented elsewhere.",
	}
	for _, line := range cases {
		words := attrWords(line)
		if words == nil {
			t.Errorf("line did not match regex: %q", line)
			continue
		}
		got := parseMatchLine(words, "Attribute", "")
		if got == nil {
			t.Errorf("parseMatchLine returned nil for %q", line)
			continue
		}
		if got.Optional || got.Required || got.ForceNew || got.Deprecated != "" {
			t.Errorf("prose %q must not set modifiers, got %+v", line, got)
		}
	}
}

func TestParseMatchLineAttributeSimilarWordsNotModifier(t *testing.T) {
	cases := []string{
		"    * `field` - (Optionals) not a valid modifier.",
		"    * `field` - (Requireds) not a valid modifier.",
		"    * `field` - (optional) lowercase is not the modifier token.",
		"    * `field` - (required) lowercase is not the modifier token.",
		"    * `field` - (force new) split words are not the modifier token.",
	}
	for _, line := range cases {
		words := attrWords(line)
		if words == nil {
			t.Errorf("line did not match regex: %q", line)
			continue
		}
		got := parseMatchLine(words, "Attribute", "")
		if got == nil {
			t.Errorf("parseMatchLine returned nil for %q", line)
			continue
		}
		if got.Optional || got.Required || got.ForceNew {
			t.Errorf("near-miss %q must not set modifiers, got %+v", line, got)
		}
	}
}

func TestParseMatchLineAttributeParenModifierWithProse(t *testing.T) {
	cases := []struct {
		line           string
		opt, req, forc bool
	}{
		{"    * `field` - (Optional) This field is Optional in the config.", true, false, false},
		{"    * `field` - (Required) The field is Required for the call.", false, true, false},
		{"    * `field` - (Required, ForceNew) ForceNew applies on change.", false, true, true},
		{"    * `field` - (ForceNew, Optional) Optional and ForceNew together.", true, false, true},
	}
	for _, c := range cases {
		got := parseMatchLine(attrWords(c.line), "Attribute", "")
		if got == nil {
			t.Errorf("parseMatchLine returned nil for %q", c.line)
			continue
		}
		if got.Optional != c.opt || got.Required != c.req || got.ForceNew != c.forc {
			t.Errorf("paren+prose %q: got %+v, want opt=%v req=%v force=%v", c.line, got, c.opt, c.req, c.forc)
		}
	}
}

func TestParseMatchLineAttributeParenProseAndUnclosedNotModifier(t *testing.T) {
	cases := []string{
		"    * `status` - (Optional metadata returned by the service).",
		"    * `id` - (Required for subsequent API calls).",
		"    * `field` - (ForceNew is not supported for this field).",
		"    * `field` - (Optional",
		"    * `field` - (Required",
		"    * `field` - note (Optional unclosed paren mid-sentence.",
	}
	for _, line := range cases {
		got := parseMatchLine(attrWords(line), "Attribute", "")
		if got == nil {
			t.Errorf("parseMatchLine returned nil for %q", line)
			continue
		}
		if got.Optional || got.Required || got.ForceNew || got.Deprecated != "" {
			t.Errorf("unclosed/prose paren %q must not set modifiers, got %+v", line, got)
		}
	}
}

func TestParseMatchLineAttributeClosedGroupStillRecognized(t *testing.T) {
	cases := []struct {
		line           string
		opt, req, forc bool
	}{
		{"    * `field` - (Optional) The tag.", true, false, false},
		{"    * `field` - (Required) The id.", false, true, false},
		{"    * `field` - (ForceNew) Recreates on change.", false, false, true},
		{"    * `field` - (Required, ForceNew) The id.", false, true, true},
		{"    * `field` - (Optional, ForceNew) The tag.", true, false, true},
		{"    * `field` - (ForceNew, Optional) The tag.", true, false, true},
		{"    * `field` - (Optional, Required, ForceNew) compact.", true, true, true},
		{"    * `field` - (Optional) prose (Required) two groups.", true, true, false},
	}
	for _, c := range cases {
		got := parseMatchLine(attrWords(c.line), "Attribute", "")
		if got == nil {
			t.Errorf("parseMatchLine returned nil for %q", c.line)
			continue
		}
		if got.Optional != c.opt || got.Required != c.req || got.ForceNew != c.forc {
			t.Errorf("closed group %q: got %+v, want opt=%v req=%v force=%v", c.line, got, c.opt, c.req, c.forc)
		}
	}
}

func TestParseMatchLineArgumentProseNotModifier(t *testing.T) {
	cases := []string{
		"* `simple_escalation` - (Computed) Single-metric trigger configuration (Required when type=CLOUD_MONITORING).",
		"* `field` - (Computed) This value is Optional in the API.",
		"* `field` - (Computed) ForceNew is not supported for this field.",
		"* `field` - (Optionals) The value.",
		"* `field` - (Requireds) The value.",
		"* `field` - (ForceNewer) The value.",
	}
	for _, line := range cases {
		got := parseMatchLine(argsWords(line), "Argument", "")
		if got == nil {
			t.Errorf("parseMatchLine returned nil for %q", line)
			continue
		}
		if got.Optional || got.Required || got.ForceNew {
			t.Errorf("description prose %q must not set modifiers, got %+v", line, got)
		}
	}
}

func TestParseMatchLineArgumentModifierGroupPreserved(t *testing.T) {
	cases := []struct {
		line           string
		opt, req, forc bool
	}{
		{"* `field` - (Optional, Computed) The value.", true, false, false},
		{"* `field` - (Required, ForceNew) The value.", false, true, true},
		{"* `field` - (Optional, ForceNew, Available since v1.2.3) The value.", true, false, true},
		{"* `field` - (Required，ForceNew) The value.", false, true, true},
		{"* `field` - (Required from v1.91.0, ForceNew) The value.", false, true, true},
		{"* `field` - (**Required**) The value.", false, true, false},
		{"* `field` - (Optional 1.85.0) The value.", true, false, false},
		{"* `field` - (Optional unless `source` given) The value.", true, false, false},
	}
	for _, c := range cases {
		got := parseMatchLine(argsWords(c.line), "Argument", "")
		if got == nil {
			t.Errorf("parseMatchLine returned nil for %q", c.line)
			continue
		}
		if got.Optional != c.opt || got.Required != c.req || got.ForceNew != c.forc {
			t.Errorf("modifier group %q: got %+v, want opt=%v req=%v force=%v", c.line, got, c.opt, c.req, c.forc)
		}
	}
}

func TestParseMatchLineAttributeTypeTokenInModifierGroup(t *testing.T) {
	cases := []struct {
		line           string
		opt, req, forc bool
	}{
		{"    * `ip_list` - (Optional, List) The IP addresses or CIDR blocks in this group.", true, false, false},
		{"    * `ip_list` - (Required, Set) The IP addresses.", false, true, false},
		{"    * `field` - (Required, ForceNew, List) The list.", false, true, true},
		{"    * `field` - (Optional, Map, ForceNew) The map.", true, false, true},
		{"    * `field` - (Computed, List) The computed list.", false, false, false},
		{"    * `field` - (Optional, Computed) The computed field.", true, false, false},
		{"    * `field` - (Optional, ForceNew, Computed) The field.", true, false, true},
		{"    * `field` - (Optional, Sensitive) The secret.", true, false, false},
		{"    * `field` - (Optional, Deprecated) The field.", true, false, false},
		{"    * `field` - (Computed, Int) The count.", false, false, false},
		{"    * `status` - (Optional metadata returned by the service).", false, false, false},
		{"    * `field` - (Optional, metadata returned by the service).", false, false, false},
		{"    * `field` - (Required for subsequent API calls).", false, false, false},
		{"    * `field` - (Optional, List", false, false, false},
		{"    * `field` - (Optional, Available since v1.283.0) The field.", true, false, false},
		{"    * `field` - (Required, Available in 1.52.2+) The field.", false, true, false},
		{"    * `field` - (Optional, ForceNew, Deprecated since v1.261.0) The field.", true, false, true},
		{"    * `field` - (Computed, String, Available since 待发布) The field.", false, false, false},
		{"    * `field` - (Optional, Available since the next release) The field.", false, false, false},
		{"    * `field` - (Optional, Type: bool) The field.", false, false, false},
	}
	for _, c := range cases {
		got := parseMatchLine(attrWords(c.line), "Attribute", "")
		if got == nil {
			t.Errorf("parseMatchLine returned nil for %q", c.line)
			continue
		}
		if got.Optional != c.opt || got.Required != c.req || got.ForceNew != c.forc {
			t.Errorf("group %q: got %+v, want opt=%v req=%v force=%v", c.line, got, c.opt, c.req, c.forc)
		}
	}
}

func TestParseResourceDocsNestedHeadingSeparator(t *testing.T) {
	cases := []struct {
		name       string
		schemaPath string
		heading    string
		wantErr    bool
	}{
		{name: "two_level_hyphen", schemaPath: "rule_actions.forward_group_config", heading: "rule_actions-forward_group_config"},
		{name: "two_level_dotted", schemaPath: "rule_actions.forward_group_config", heading: "rule_actions.forward_group_config", wantErr: true},
		{name: "three_level_hyphen", schemaPath: "rule_actions.forward_group_config.server_group_tuples", heading: "rule_actions-forward_group_config-server_group_tuples"},
		{name: "three_level_dotted", schemaPath: "rule_actions.forward_group_config.server_group_tuples", heading: "rule_actions.forward_group_config.server_group_tuples", wantErr: true},
		{name: "four_level_hyphen", schemaPath: "rule_actions.forward_group_config.server_group_tuples.endpoint", heading: "rule_actions-forward_group_config-server_group_tuples-endpoint"},
		{name: "four_level_dotted", schemaPath: "rule_actions.forward_group_config.server_group_tuples.endpoint", heading: "rule_actions.forward_group_config.server_group_tuples.endpoint", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			content := "## Argument Reference\n\n### `" + tc.heading + "`\n\n* `id` - (Optional) The ID.\n"
			if err := os.WriteFile(filepath.Join(dir, "nested_example.html.markdown"), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			attributePath := tc.schemaPath + ".id"
			schemaKeys := map[string]struct{}{
				tc.schemaPath: {},
				attributePath: {},
			}
			attributes, _, err := parseResourceDocs("alicloud_nested_example", dir+string(os.PathSeparator), true, schemaKeys)
			if tc.wantErr {
				if err == nil {
					t.Fatal("dotted nested heading must be rejected")
				}
				if !strings.Contains(err.Error(), "must use '-'") {
					t.Fatalf("error should explain the required separator, got %v", err)
				}
				wantHeading := strings.ReplaceAll(tc.heading, ".", "-")
				if !strings.Contains(err.Error(), "use \""+wantHeading+"\"") {
					t.Fatalf("error should suggest the complete hyphenated path %q, got %v", wantHeading, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("hyphenated nested heading should pass: %v", err)
			}
			if _, ok := attributes[attributePath]; !ok {
				t.Fatalf("hyphenated heading produced attributes %+v, want %q", attributes, attributePath)
			}
		})
	}
}

func TestHeadingOwnsScope(t *testing.T) {
	keys := keySet("load_balancer_id", "x_forwarded_for", "x_forwarded_for.retrive_slb_ip")
	cases := []struct {
		name string
		keys map[string]struct{}
		want bool
	}{
		{"http", keys, false},
		{"x_forwarded_for", keys, true},
		{"x_forwarded_for.retrive_slb_ip", keys, true},
		{"", keys, false},
		{"http", nil, true},
	}
	for _, c := range cases {
		if got := headingOwnsScope(c.name, c.keys); got != c.want {
			t.Errorf("headingOwnsScope(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestGroupingHeadingDoesNotPrefix(t *testing.T) {
	body := "## Argument Reference\n\n" +
		"* `HTTP Listener` - See [`http`](#http) below.\n\n" +
		"---\n\n" +
		"### `http`\n\n" +
		"The HTTP Listener supports the following:\n\n" +
		"* `frontend_port` - (Required, ForceNew) The frontend port.\n" +
		"* `protocol` - (Required, ForceNew) The protocol.\n" +
		"## Attributes Reference\n"
	attrs, err := structureFixtureDocs(t, "fixture_grouping", body, keySet("frontend_port", "protocol"))
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if got := attrNames(attrs); !equalStrings(got, []string{"frontend_port", "protocol"}) {
		t.Errorf("grouping heading paths = %v, want [frontend_port protocol]", got)
	}
}

func TestAttributeHeadingStillPrefixes(t *testing.T) {
	body := "## Argument Reference\n\n" +
		"### `x_forwarded_for`\n\n" +
		"The mapping supports the following:\n\n" +
		"* `retrive_slb_ip` - (Optional) Whether the SLB-IP header is used.\n" +
		"## Attributes Reference\n"
	keys := keySet("x_forwarded_for", "x_forwarded_for.retrive_slb_ip")
	attrs, err := structureFixtureDocs(t, "fixture_attribute_heading", body, keys)
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if got := attrNames(attrs); !equalStrings(got, []string{"x_forwarded_for.retrive_slb_ip"}) {
		t.Errorf("attribute heading paths = %v, want [x_forwarded_for.retrive_slb_ip]", got)
	}
}

func TestFrameworkNestedAttributeHeadingStillPrefixes(t *testing.T) {
	schemaKeys := keySet("instances", "instances.tags", "instances.tags.key")
	body := "## Attributes Reference\n\n" +
		"### `instances-tags`\n\n" +
		"The tags support the following:\n\n" +
		"* `key` - The key of the tag.\n" +
		"## Timeouts\n"
	attrs, err := structureFixtureDocs(t, "fixture_framework_nested_heading", body, schemaKeys)
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if got := attrNames(attrs); !equalStrings(got, []string{"instances.tags.key"}) {
		t.Errorf("Framework nested heading paths = %v, want [instances.tags.key]", got)
	}
}

func TestSpacedBulletIsNotAttribute(t *testing.T) {
	words := []string{"  * `Node Pool` - See [`node_pool`](#node_pool) below.", "Node Pool", " See [`node_pool`](#node_pool) below."}
	if got := parseMatchLine(words, "Attribute", ""); got != nil {
		t.Errorf("spaced name must not parse as an attribute, got %+v", got)
	}
	if got := parseMatchLine(nil, "Argument", ""); got != nil {
		t.Errorf("nil match must not parse as an attribute, got %+v", got)
	}
	body := "## Attributes Reference\n\n" +
		"* `id` - The ID.\n" +
		"  * `Node Pool` - See [`node_pool`](#node_pool) below.\n" +
		"## Timeouts\n"
	attrs, err := structureFixtureDocs(t, "fixture_spaced_bullet", body, keySet("id", "node_pool"))
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	for name := range attrs {
		if name != "id" {
			t.Errorf("spaced bullet leaked into the docs map as %q", name)
		}
	}
}

func TestSeeAlsoBulletStaysOutOfDocsMap(t *testing.T) {
	body := "## Argument Reference\n\n" +
		"The following arguments are supported:\n\n" +
		"* `HTTP Listener` - See [`http`](#http) below.\n\n" +
		"### `http`\n\n" +
		"* `frontend_port` - (Required) The frontend port.\n" +
		"## Attributes Reference\n"
	attrs, err := structureFixtureDocs(t, "fixture_see_also", body, keySet("frontend_port"))
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if _, ok := attrs["HTTP Listener"]; ok {
		t.Error("see-also bullet leaked into the docs map")
	}
	if _, ok := attrs["frontend_port"]; !ok {
		t.Errorf("section body lost, docs map = %v", attrNames(attrs))
	}
}

func TestMissingDocsPageReturnsError(t *testing.T) {
	dir := t.TempDir()
	_, _, err := parseResourceDocs("alicloud_absent_page", dir+"/", true, keySet("id"))
	if err == nil {
		t.Fatal("parseResourceDocs must report a missing docs page")
	}
}

func TestArgumentSectionRepeatsAreNotDuplicates(t *testing.T) {
	body := "## Argument Reference\n\n" +
		"### `http`\n\n" +
		"* `frontend_port` - (Required, ForceNew) The frontend port.\n" +
		"### `https`\n\n" +
		"* `frontend_port` - (Required, ForceNew) The frontend port.\n" +
		"## Attributes Reference\n"
	if got := structureFixtureDuplicates(t, "fixture_repeat_argument", body, keySet("frontend_port")); len(got) != 0 {
		t.Errorf("repeats inside the Argument Reference = %v, want none", got)
	}
}

func TestAttributesRepeatIsDuplicate(t *testing.T) {
	body := "## Argument Reference\n\n" +
		"* `instance_name` - (Optional) The name.\n" +
		"## Attributes Reference\n\n" +
		"* `id` - The ID.\n" +
		"* `instance_name` - The name.\n" +
		"## Timeouts\n"
	got := structureFixtureDuplicates(t, "fixture_repeat_attributes", body, keySet("instance_name"))
	if len(got) != 1 || got[0] != "instance_name" {
		t.Errorf("duplicates = %v, want [instance_name]", got)
	}
}

func TestIndentParseDocsTwoSpace(t *testing.T) {
	body := "## Attributes Reference\n\n" +
		"The following attributes are exported:\n" +
		"* `id` - The ID.\n" +
		"* `endpoints` - List of endpoint details.\n" +
		"  * `computing_group_id` - The computing group ID.\n" +
		"  * `ports` - A list of port details.\n" +
		"    * `port` - The access port.\n" +
		"    * `protocol` - The protocol type.\n" +
		"  * `status` - Status.\n" +
		"  * `vpc_id` - The VPC ID.\n" +
		"* `engine_version` - The engine version.\n" +
		"## Timeouts\n"
	attrs, err := indentFixtureDocs(t, "fixture_two_space", body)
	if err != nil {
		t.Fatalf("parseResourceDocs failed for two-space fixture: %s", err)
	}
	want := []string{
		"endpoints",
		"endpoints.computing_group_id",
		"endpoints.ports",
		"endpoints.ports.port",
		"endpoints.ports.protocol",
		"endpoints.status",
		"endpoints.vpc_id",
		"engine_version",
		"id",
	}
	if got := attrNames(attrs); !equalStrings(got, want) {
		t.Errorf("two-space paths =\n  %v\nwant\n  %v", got, want)
	}
}

func TestIndentParseDocsFourSpace(t *testing.T) {
	body := "## Attributes Reference\n\n" +
		"* `id` - The ID.\n" +
		"* `endpoints` - List of endpoint details.\n" +
		"    * `computing_group_id` - The computing group ID.\n" +
		"    * `ports` - A list of port details.\n" +
		"        * `port` - The access port.\n" +
		"        * `protocol` - The protocol type.\n" +
		"    * `status` - Status.\n" +
		"* `engine_version` - The engine version.\n" +
		"## Timeouts\n"
	attrs, err := indentFixtureDocs(t, "fixture_four_space", body)
	if err != nil {
		t.Fatalf("parseResourceDocs failed for four-space fixture: %s", err)
	}
	want := []string{
		"endpoints",
		"endpoints.computing_group_id",
		"endpoints.ports",
		"endpoints.ports.port",
		"endpoints.ports.protocol",
		"endpoints.status",
		"engine_version",
		"id",
	}
	if got := attrNames(attrs); !equalStrings(got, want) {
		t.Errorf("four-space paths =\n  %v\nwant\n  %v", got, want)
	}
}

func TestIndentParseDocsNonNestedInitialIndentFails(t *testing.T) {
	for _, tc := range []struct {
		name   string
		indent string
	}{
		{"one_space", " "},
		{"six_spaces", "      "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := "## Attributes Reference\n\n* `root` - desc.\n" +
				tc.indent + "* `child` - desc.\n* `sibling` - desc.\n## Timeouts\n"
			if _, err := indentFixtureDocs(t, "fixture_"+tc.name, body); err == nil {
				t.Fatal("non-nested Markdown must not be interpreted as a nested schema attribute")
			}
		})
	}
}

func TestIndentParseDocsOtherValidIndentSteps(t *testing.T) {
	for _, tc := range []struct {
		name   string
		indent string
	}{
		{"three_spaces", "   "},
		{"five_spaces", "     "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := "## Attributes Reference\n\n* `root` - desc.\n" +
				tc.indent + "* `child` - desc.\n" +
				tc.indent + tc.indent + "* `grandchild` - desc.\n" +
				tc.indent + "* `peer` - desc.\n* `sibling` - desc.\n## Timeouts\n"
			attrs, err := indentFixtureDocs(t, "fixture_"+tc.name, body)
			if err != nil {
				t.Fatalf("valid nested list was rejected: %s", err)
			}
			want := []string{"root", "root.child", "root.child.grandchild", "root.peer", "sibling"}
			if got := attrNames(attrs); !equalStrings(got, want) {
				t.Fatalf("nested paths = %v; want %v", got, want)
			}
		})
	}
}

func TestIndentParseDocsMultipleRootsAndAncestorFallback(t *testing.T) {
	body := "## Attributes Reference\n\n" +
		"* `root1` - desc.\n" +
		"  * `child1` - desc.\n" +
		"    * `grandchild1` - desc.\n" +
		"  * `child2` - desc.\n" +
		"* `root2` - desc.\n" +
		"  * `child3` - desc.\n" +
		"* `root3` - desc.\n" +
		"## Timeouts\n"
	attrs, err := indentFixtureDocs(t, "fixture_roots", body)
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	want := []string{
		"root1",
		"root1.child1",
		"root1.child1.grandchild1",
		"root1.child2",
		"root2",
		"root2.child3",
		"root3",
	}
	if got := attrNames(attrs); !equalStrings(got, want) {
		t.Errorf("roots paths =\n  %v\nwant\n  %v", got, want)
	}
}

func TestIndentParseDocsSublistMarkers(t *testing.T) {
	body := "## Attributes Reference\n\n" +
		"* `root` - desc.\n" +
		"  - `child` - desc.\n" +
		"    * `grandchild` - desc.\n" +
		"    * `v1`: a value, not an attribute.\n" +
		"  - `peer` - desc.\n" +
		"* `sibling` - desc.\n" +
		"* `legacy` - desc.\n" +
		"  - `legacy_child` - desc.\n" +
		"    + `legacy_grandchild` - desc.\n" +
		"    + `v1`: a value, not an attribute.\n" +
		"## Timeouts\n"
	attrs, err := indentFixtureDocs(t, "fixture_sublist_markers", body)
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	want := []string{
		"legacy", "legacy.legacy_child", "legacy.legacy_child.legacy_grandchild",
		"root", "root.child", "root.child.grandchild", "root.peer", "sibling",
	}
	if got := attrNames(attrs); !equalStrings(got, want) {
		t.Fatalf("sublist paths = %v; want %v", got, want)
	}
}

func TestIndentParseDocsBlockScopeResets(t *testing.T) {
	body := "## Attributes Reference\n\n" +
		"* `top` - desc.\n" +
		"  * `child` - desc.\n" +
		"### `block`\n\n" +
		"The block supports the following:\n" +
		"* `field1` - desc.\n" +
		"  * `field2` - desc.\n" +
		"## Timeouts\n"
	attrs, err := indentFixtureDocs(t, "fixture_block", body)
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	want := []string{
		"block.field1",
		"block.field1.field2",
		"top",
		"top.child",
	}
	if got := attrNames(attrs); !equalStrings(got, want) {
		t.Errorf("block-scope paths =\n  %v\nwant\n  %v", got, want)
	}
}

func TestIndentParseDocsMalformedDescentFails(t *testing.T) {
	body := "## Attributes Reference\n\n" +
		"* `root1` - desc.\n" +
		"  * `child1` - desc.\n" +
		"   * `malformed` - desc.\n" +
		"## Timeouts\n"
	if _, err := indentFixtureDocs(t, "fixture_malformed_descent", body); err == nil {
		t.Fatal("parseResourceDocs should fail for a non-step indentation delta")
	}
}

func TestIndentParseDocsInconsistentStepFails(t *testing.T) {
	body := "## Attributes Reference\n\n" +
		"* `root1` - desc.\n" +
		"  * `child1` - desc.\n" +
		"      * `mixed` - desc.\n" +
		"## Timeouts\n"
	if _, err := indentFixtureDocs(t, "fixture_inconsistent_step", body); err == nil {
		t.Fatal("parseResourceDocs should fail for an inconsistent indentation step")
	}
}

func TestIndentParseDocsNonMultipleBackDeltaFails(t *testing.T) {
	body := "## Attributes Reference\n\n" +
		"* `root1` - desc.\n" +
		"    * `child1` - desc.\n" +
		"        * `grandchild1` - desc.\n" +
		"  * `malformed` - desc.\n" +
		"## Timeouts\n"
	if _, err := indentFixtureDocs(t, "fixture_nonmultiple_back", body); err == nil {
		t.Fatal("parseResourceDocs should fail for a non-multiple back-up delta")
	}
}
