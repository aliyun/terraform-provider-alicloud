//nolint:all
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	log "github.com/sirupsen/logrus"
)

// testAttrFieldRegex mirrors the package-internal attributeFieldRegex used by
// readDoc for the Attribute phase. It is duplicated here (rather than reaching
// into readDoc's local declarations) so the test exercises the same doc-line
// shape that consistencyCheck sees in production.
var testAttrFieldRegex = regexp.MustCompile("^\\s*\\* `([a-zA-Z_0-9]*)`[ ]*-?(.*)")

func attrWords(line string) []string {
	m := testAttrFieldRegex.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	return m
}

// TestUnitParseMatchLineAttributeOptional reproduces the false positive observed
// on alicloud_nlb_load_balancers.balancers.tags: the schema marks the nested
// attribute Optional, and the doc correctly writes "(Optional)". Before the
// fix, the Attribute phase only parsed Deprecated, so attributeDocsValue.Optional
// was always "" and consistencyCheck reported "should be marked as Optional in
// the document" — a false positive, since the doc DOES mark it.
func TestUnitParseMatchLineAttributeOptional(t *testing.T) {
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
	if got.Optional != "true" {
		t.Errorf("Optional = %q, want %q (doc marks (Optional))", got.Optional, "true")
	}
	if got.Required != "" || got.ForceNew || got.Deprecated != "" {
		t.Errorf("only Optional expected, got Required=%q ForceNew=%v Deprecated=%q", got.Required, got.ForceNew, got.Deprecated)
	}
}

// TestUnitParseMatchLineAttributeRequiredForceNew verifies Required and ForceNew
// are now recognized in the Attribute phase, mirroring the Argument phase.
func TestUnitParseMatchLineAttributeRequiredForceNew(t *testing.T) {
	words := attrWords("    * `id` - (Required, ForceNew) The identifier.")
	got := parseMatchLine(words, "Attribute", "")
	if got == nil {
		t.Fatal("parseMatchLine returned nil")
	}
	if got.Required != "true" {
		t.Errorf("Required = %q, want %q", got.Required, "true")
	}
	if !got.ForceNew {
		t.Errorf("ForceNew = false, want true")
	}
	if got.Optional != "" {
		t.Errorf("Optional = %q, want empty", got.Optional)
	}
}

// TestUnitParseMatchLineAttributeDeprecatedPreserved is a regression guard: the
// fix adds Optional/Required/ForceNew parsing but must keep Deprecated working.
func TestUnitParseMatchLineAttributeDeprecatedPreserved(t *testing.T) {
	words := attrWords("    * `old_field` - (Deprecated) use `new_field` instead.")
	got := parseMatchLine(words, "Attribute", "")
	if got == nil {
		t.Fatal("parseMatchLine returned nil")
	}
	if got.Deprecated != "Deprecated since" {
		t.Errorf("Deprecated = %q, want %q", got.Deprecated, "Deprecated since")
	}
	if got.Optional != "" || got.Required != "" || got.ForceNew {
		t.Errorf("Deprecated-only line should not set Optional/Required/ForceNew, got %+v", got)
	}
}

// TestUnitParseMatchLineAttributeNoModifier verifies a plain Computed-only output
// attribute (no parenthesized modifier) sets none of the markers.
func TestUnitParseMatchLineAttributeNoModifier(t *testing.T) {
	words := attrWords("    * `status` - The status of the NLB instance.")
	got := parseMatchLine(words, "Attribute", "")
	if got == nil {
		t.Fatal("parseMatchLine returned nil")
	}
	if got.Optional != "" || got.Required != "" || got.ForceNew || got.Deprecated != "" {
		t.Errorf("plain output attribute should have no modifiers, got %+v", got)
	}
}

// TestUnitParseMatchLineAttributeRootName covers nested attribute naming when a
// rootName prefix is supplied (the balancers.tags case with root active).
func TestUnitParseMatchLineAttributeRootName(t *testing.T) {
	words := attrWords("    * `tags` - (Optional) The tag of the resource.")
	got := parseMatchLine(words, "Attribute", "balancers")
	if got == nil || got.Name != "balancers.tags" {
		t.Fatalf("Name = %v, want %q", got, "balancers.tags")
	}
}

// TestUnitParseMatchLineAttributeProseNotModifier guards the regression flagged in
// review: in the Attribute phase words[2] is the whole description tail, so a
// plain strings.Contains would mistake free-form prose for a modifier. The
// fix matches Optional/Required/ForceNew only inside a parenthesized token.
// Each line below has no parentheses and must not set any modifier.
func TestUnitParseMatchLineAttributeProseNotModifier(t *testing.T) {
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
		if got.Optional != "" || got.Required != "" || got.ForceNew || got.Deprecated != "" {
			t.Errorf("prose %q must not set modifiers, got Optional=%q Required=%q ForceNew=%v Deprecated=%q",
				line, got.Optional, got.Required, got.ForceNew, got.Deprecated)
		}
	}
}

// TestUnitParseMatchLineAttributeSimilarWordsNotModifier checks near-miss tokens
// do not satisfy the \b<modifier>\b boundary inside a parenthesized group, so
// "(Optionals)", lowercase "(optional)" and split "(force new)" stay inert.
func TestUnitParseMatchLineAttributeSimilarWordsNotModifier(t *testing.T) {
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
		if got.Optional != "" || got.Required != "" || got.ForceNew {
			t.Errorf("near-miss %q must not set modifiers, got Optional=%q Required=%q ForceNew=%v",
				line, got.Optional, got.Required, got.ForceNew)
		}
	}
}

// TestUnitParseMatchLineAttributeParenModifierWithProse verifies a real modifier in
// parentheses is still recognized when the following prose reuses the same
// modifier word — no double-counting, no false negative from the stricter
// paren-scoped match.
func TestUnitParseMatchLineAttributeParenModifierWithProse(t *testing.T) {
	cases := []struct {
		line     string
		opt, req string
		force    bool
	}{
		{"    * `field` - (Optional) This field is Optional in the config.", "true", "", false},
		{"    * `field` - (Required) The field is Required for the call.", "", "true", false},
		{"    * `field` - (Required, ForceNew) ForceNew applies on change.", "", "true", true},
		{"    * `field` - (ForceNew, Optional) Optional and ForceNew together.", "true", "", true},
	}
	for _, c := range cases {
		words := attrWords(c.line)
		if words == nil {
			t.Errorf("line did not match regex: %q", c.line)
			continue
		}
		got := parseMatchLine(words, "Attribute", "")
		if got == nil {
			t.Errorf("parseMatchLine returned nil for %q", c.line)
			continue
		}
		if got.Optional != c.opt || got.Required != c.req || got.ForceNew != c.force {
			t.Errorf("paren+prose %q: got Optional=%q Required=%q ForceNew=%v, want %q %q %v",
				c.line, got.Optional, got.Required, got.ForceNew, c.opt, c.req, c.force)
		}
	}
}

// TestUnitConsistencyCheckUnmarkedOptionalStillFails is the minimal end-to-end
// reproduction requested in review: when the schema marks a nested attribute
// Optional but the doc line has NO parenthesized modifier, parseMatchLine
// returns Optional="" and consistencyCheck reports "should be marked as
// Optional". The genuine missing-modifier failure must still fire after the
// fix — the stricter match does not relax real gaps.
func TestUnitConsistencyCheckUnmarkedOptionalStillFails(t *testing.T) {
	schemaDefined := map[string]*schema.Schema{
		"balancers.tags": {Optional: true},
	}
	unmarked := *parseMatchLine(
		attrWords("    * `tags` - The tag of the resource."), "Attribute", "balancers")
	if unmarked.Optional != "" {
		t.Fatalf("unmarked docs must parse Optional=\"\", got Optional=%q", unmarked.Optional)
	}
	docs := map[string]ResourceAttribute{"balancers.tags": unmarked}
	if consistencyCheck("alicloud_nlb_load_balancers", docs, schemaDefined) {
		t.Error("consistencyCheck should FAIL when schema Optional=true but docs has no (Optional) modifier")
	}
}

// TestUnitConsistencyCheckMarkedOptionalPasses verifies the fix end-to-end: with
// the doc line carrying "(Optional)", the same schema no longer false-flags
// the nested balancers.tags attribute (the original D1 false positive).
func TestUnitConsistencyCheckMarkedOptionalPasses(t *testing.T) {
	schemaDefined := map[string]*schema.Schema{
		"balancers.tags": {Optional: true},
	}
	marked := *parseMatchLine(
		attrWords("    * `tags` - (Optional) The tag of the resource."), "Attribute", "balancers")
	if marked.Optional != "true" {
		t.Fatalf("marked docs must parse Optional=\"true\", got Optional=%q", marked.Optional)
	}
	docs := map[string]ResourceAttribute{"balancers.tags": marked}
	if !consistencyCheck("alicloud_nlb_load_balancers", docs, schemaDefined) {
		t.Error("consistencyCheck should PASS when schema Optional=true and docs marks (Optional)")
	}
}

// TestUnitParseMatchLineAttributeParenProseAndUnclosedNotModifier guards the
// boundary flagged in the second review: the prior \([^)]*\b<modifier>\b would
// match an unclosed "(Optional" or a prose parenthesis like "(Required for
// subsequent API calls)" or "(Optional metadata returned by the service)".
// The closed-modifier-group regex rejects these: an unclosed group has no ")"
// and a prose parenthesis has non-modifier words after the token, so neither
// sets a modifier. None of these lines carry a real modifier group.
func TestUnitParseMatchLineAttributeParenProseAndUnclosedNotModifier(t *testing.T) {
	cases := []string{
		"    * `status` - (Optional metadata returned by the service).",
		"    * `id` - (Required for subsequent API calls).",
		"    * `field` - (ForceNew is not supported for this field).",
		"    * `field` - (Optional",
		"    * `field` - (Required",
		"    * `field` - note (Optional unclosed paren mid-sentence.",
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
		if got.Optional != "" || got.Required != "" || got.ForceNew || got.Deprecated != "" {
			t.Errorf("unclosed/prose paren %q must not set modifiers, got Optional=%q Required=%q ForceNew=%v Deprecated=%q",
				line, got.Optional, got.Required, got.ForceNew, got.Deprecated)
		}
	}
}

// TestUnitParseMatchLineAttributeClosedGroupStillRecognized confirms the
// stricter closed-group regex still recognizes every real modifier group
// shape: single tokens and comma-separated multi-token groups, in any order,
// with or without trailing prose, including two groups on one line. This
// guards against over-tightening that would reject the genuine "(Optional)"
// / "(Required, ForceNew)" contracts.
func TestUnitParseMatchLineAttributeClosedGroupStillRecognized(t *testing.T) {
	cases := []struct {
		line     string
		opt, req string
		force    bool
	}{
		{"    * `field` - (Optional) The tag.", "true", "", false},
		{"    * `field` - (Required) The id.", "", "true", false},
		{"    * `field` - (ForceNew) Recreates on change.", "", "", true},
		{"    * `field` - (Required, ForceNew) The id.", "", "true", true},
		{"    * `field` - (Optional, ForceNew) The tag.", "true", "", true},
		{"    * `field` - (ForceNew, Optional) The tag.", "true", "", true},
		{"    * `field` - (Optional, Required, ForceNew) compact.", "true", "true", true},
		{"    * `field` - (Optional) prose (Required) two groups.", "true", "true", false},
	}
	for _, c := range cases {
		words := attrWords(c.line)
		if words == nil {
			t.Errorf("line did not match regex: %q", c.line)
			continue
		}
		got := parseMatchLine(words, "Attribute", "")
		if got == nil {
			t.Errorf("parseMatchLine returned nil for %q", c.line)
			continue
		}
		if got.Optional != c.opt || got.Required != c.req || got.ForceNew != c.force {
			t.Errorf("closed group %q: got Optional=%q Required=%q ForceNew=%v, want %q %q %v",
				c.line, got.Optional, got.Required, got.ForceNew, c.opt, c.req, c.force)
		}
	}
}

// testArgsFieldRegex mirrors the package-internal argumentsFieldRegex used by
// parseResourceDocs for the Argument Reference phase. The original
// ssl_vpn_client_cert counterexample documented its Computed-only fields
// there, so the reverse-consistency tests must exercise that doc shape.
var testArgsFieldRegex = regexp.MustCompile("^\\* `([a-zA-Z_0-9]*)`[ ]*-? ?(\\(.*\\)) ?(.*)")

func argsWords(line string) []string {
	m := testArgsFieldRegex.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	return m
}

func TestUnitParseMatchLineArgumentProseNotModifier(t *testing.T) {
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
		if got.Optional != "" || got.Required != "" || got.ForceNew {
			t.Errorf("description prose %q must not set modifiers, got Optional=%q Required=%q ForceNew=%v",
				line, got.Optional, got.Required, got.ForceNew)
		}
	}
}

func TestUnitParseMatchLineArgumentModifierGroupPreserved(t *testing.T) {
	cases := []struct {
		line     string
		opt, req string
		force    bool
	}{
		{"* `field` - (Optional, Computed) The value.", "true", "", false},
		{"* `field` - (Required, ForceNew) The value.", "", "true", true},
		{"* `field` - (Optional, ForceNew, Available since v1.2.3) The value.", "true", "", true},
		{"* `field` - (Required，ForceNew) The value.", "", "true", true},
		{"* `field` - (Required from v1.91.0, ForceNew) The value.", "", "true", true},
		{"* `field` - (**Required**) The value.", "", "true", false},
		{"* `field` - (Optional 1.85.0) The value.", "true", "", false},
		{"* `field` - (Optional unless `source` given) The value.", "true", "", false},
	}
	for _, c := range cases {
		got := parseMatchLine(argsWords(c.line), "Argument", "")
		if got == nil {
			t.Errorf("parseMatchLine returned nil for %q", c.line)
			continue
		}
		if got.Optional != c.opt || got.Required != c.req || got.ForceNew != c.force {
			t.Errorf("modifier group %q: got Optional=%q Required=%q ForceNew=%v, want %q %q %v",
				c.line, got.Optional, got.Required, got.ForceNew, c.opt, c.req, c.force)
		}
	}
}

func TestUnitParseResourceDocsNestedHeadingSeparator(t *testing.T) {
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
			attributes := make(map[string]ResourceAttribute)
			attributePath := tc.schemaPath + ".id"
			schemaKeys := map[string]struct{}{
				tc.schemaPath: {},
				attributePath: {},
			}
			_, err := parseResourceDocs("alicloud_nested_example", dir+string(os.PathSeparator), true, attributes, schemaKeys)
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

// captureConsistencyLogs redirects the package logger to a buffer while fn
// runs, so the tests can assert that consistencyCheck names the offending
// attribute in its error output.
func captureConsistencyLogs(t *testing.T, fn func()) string {
	t.Helper()
	var buf bytes.Buffer
	old := log.StandardLogger().Out
	log.SetOutput(&buf)
	defer log.SetOutput(old)
	fn()
	return buf.String()
}

// TestUnitConsistencyCheckComputedOnlyDocsOptionalRejected is the reverse
// negative for Optional: a Computed-only schema attribute documented with
// "(Optional)" must be rejected and the failure must name the attribute.
// Before the fix only the forward branch existed (schema Optional=true ⇒
// docs must say Optional), so this direction slipped through.
func TestUnitConsistencyCheckComputedOnlyDocsOptionalRejected(t *testing.T) {
	schemaDefined := map[string]*schema.Schema{
		"status": {Type: schema.TypeString, Computed: true},
	}
	docs := map[string]ResourceAttribute{
		"status": *parseMatchLine(
			argsWords("* `status` - (Optional) The status of the client certificate."), "Argument", ""),
	}
	if docs["status"].Optional != "true" {
		t.Fatalf("counterexample docs must parse Optional=\"true\", got %q", docs["status"].Optional)
	}
	out := captureConsistencyLogs(t, func() {
		if consistencyCheck("alicloud_ssl_vpn_client_cert", docs, schemaDefined) {
			t.Error("consistencyCheck should FAIL when a Computed-only schema attribute is documented as (Optional)")
		}
	})
	if !strings.Contains(out, "'status'") {
		t.Errorf("failure output must name the offending attribute 'status', got: %s", out)
	}
}

// TestUnitConsistencyCheckComputedOnlyDocsRequiredRejected is the reverse
// negative for Required: a Computed-only schema attribute documented with
// "(Required)" must be rejected and the failure must name the attribute.
func TestUnitConsistencyCheckComputedOnlyDocsRequiredRejected(t *testing.T) {
	schemaDefined := map[string]*schema.Schema{
		"ca_cert": {Type: schema.TypeString, Computed: true},
	}
	docs := map[string]ResourceAttribute{
		"ca_cert": *parseMatchLine(
			argsWords("* `ca_cert` - (Required) The client ca cert."), "Argument", ""),
	}
	if docs["ca_cert"].Required != "true" {
		t.Fatalf("counterexample docs must parse Required=\"true\", got %q", docs["ca_cert"].Required)
	}
	out := captureConsistencyLogs(t, func() {
		if consistencyCheck("alicloud_ssl_vpn_client_cert", docs, schemaDefined) {
			t.Error("consistencyCheck should FAIL when a Computed-only schema attribute is documented as (Required)")
		}
	})
	if !strings.Contains(out, "'ca_cert'") {
		t.Errorf("failure output must name the offending attribute 'ca_cert', got: %s", out)
	}
}

// TestUnitConsistencyCheckComputedOnlyCompliantDocsPass keeps the compliant
// shapes passing after the reverse branch is added: a Computed-only attribute
// documented as a read-only attribute (Attribute phase, no modifier), a real
// Optional, an Optional+Computed and a Required attribute keep passing. This
// guards against the reverse check over-reaching into forward-consistent
// documentation.
func TestUnitConsistencyCheckComputedOnlyCompliantDocsPass(t *testing.T) {
	cases := []struct {
		name        string
		schemaField string
		schemaDef   *schema.Schema
		docLine     string
		phase       string
	}{
		{
			name:        "computed-only documented read-only",
			schemaField: "status",
			schemaDef:   &schema.Schema{Type: schema.TypeString, Computed: true},
			docLine:     "  * `status` - The status of the client certificate.",
			phase:       "Attribute",
		},
		{
			name:        "real optional",
			schemaField: "name",
			schemaDef:   &schema.Schema{Type: schema.TypeString, Optional: true},
			docLine:     "* `name` - (Optional) The name of the client certificate.",
			phase:       "Argument",
		},
		{
			name:        "optional plus computed",
			schemaField: "name",
			schemaDef:   &schema.Schema{Type: schema.TypeString, Optional: true, Computed: true},
			docLine:     "* `name` - (Optional) The name of the client certificate.",
			phase:       "Argument",
		},
		{
			name:        "required",
			schemaField: "ssl_vpn_server_id",
			schemaDef:   &schema.Schema{Type: schema.TypeString, Required: true},
			docLine:     "* `ssl_vpn_server_id` - (Required) The ID of the SSL-VPN server.",
			phase:       "Argument",
		},
	}
	for _, c := range cases {
		var words []string
		if c.phase == "Argument" {
			words = argsWords(c.docLine)
		} else {
			words = attrWords(c.docLine)
		}
		if words == nil {
			t.Errorf("%s: doc line did not match the %s-phase regex: %q", c.name, c.phase, c.docLine)
			continue
		}
		attribute := parseMatchLine(words, c.phase, "")
		if attribute == nil {
			t.Errorf("%s: parseMatchLine returned nil for %q", c.name, c.docLine)
			continue
		}
		schemaDefined := map[string]*schema.Schema{c.schemaField: c.schemaDef}
		docs := map[string]ResourceAttribute{c.schemaField: *attribute}
		out := captureConsistencyLogs(t, func() {
			if !consistencyCheck("alicloud_ssl_vpn_client_cert", docs, schemaDefined) {
				t.Error("compliant docs should PASS")
			}
		})
		if strings.Contains(out, "should not be marked") {
			t.Errorf("%s: reverse check must stay silent for compliant docs, got: %s", c.name, out)
		}
	}
}

// TestUnitConsistencyCheckComputedOnlyProseNotReverseFlagged guards the
// read-only documentation shape against prose false positives: an Attribute
// phase line whose description tail merely mentions "Optional" or "Required"
// in free-form prose sets no modifier (the closed modifier-group regex), so
// the reverse branch must not fire.
func TestUnitConsistencyCheckComputedOnlyProseNotReverseFlagged(t *testing.T) {
	schemaDefined := map[string]*schema.Schema{
		"status": {Type: schema.TypeString, Computed: true},
	}
	cases := []string{
		"  * `status` - Optional metadata returned by the service.",
		"  * `status` - Required for subsequent API calls.",
		"  * `status` - (Optional metadata returned by the service).",
	}
	for _, line := range cases {
		words := attrWords(line)
		if words == nil {
			t.Errorf("line did not match regex: %q", line)
			continue
		}
		attribute := parseMatchLine(words, "Attribute", "")
		if attribute == nil {
			t.Errorf("parseMatchLine returned nil for %q", line)
			continue
		}
		if attribute.Optional != "" || attribute.Required != "" {
			t.Errorf("prose %q must not parse modifiers, got Optional=%q Required=%q", line, attribute.Optional, attribute.Required)
			continue
		}
		docs := map[string]ResourceAttribute{"status": *attribute}
		if !consistencyCheck("alicloud_ssl_vpn_client_cert", docs, schemaDefined) {
			t.Errorf("prose %q must not trigger the reverse check", line)
		}
	}
}

// TestUnitConsistencyCheckSslVpnClientCertOriginalCounterexample reproduces
// the original counterexample from ticket 40430 / CR 31118684 at its
// pre-fix shape: five Computed-only schema attributes whose Argument
// Reference lines carried "(Optional)" (website/docs/r/ssl_vpn_client_cert.
// html.markdown on master). The reverse branch must reject the combination
// and name each of the five fields.
func TestUnitConsistencyCheckSslVpnClientCertOriginalCounterexample(t *testing.T) {
	schemaDefined := map[string]*schema.Schema{
		"ssl_vpn_server_id": {Type: schema.TypeString, Required: true, ForceNew: true},
		"name":              {Type: schema.TypeString, Optional: true},
		"status":            {Type: schema.TypeString, Computed: true},
		"ca_cert":           {Type: schema.TypeString, Computed: true},
		"client_cert":       {Type: schema.TypeString, Computed: true},
		"client_key":        {Type: schema.TypeString, Computed: true},
		"client_config":     {Type: schema.TypeString, Computed: true},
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
	docs := make(map[string]ResourceAttribute)
	for _, line := range docLines {
		words := argsWords(line)
		if words == nil {
			t.Fatalf("counterexample doc line did not match the Argument-phase regex: %q", line)
		}
		attribute := parseMatchLine(words, "Argument", "")
		if attribute == nil {
			t.Fatalf("parseMatchLine returned nil for %q", line)
		}
		docs[attribute.Name] = *attribute
	}
	var inconsistent bool
	out := captureConsistencyLogs(t, func() {
		inconsistent = !consistencyCheck("alicloud_ssl_vpn_client_cert", docs, schemaDefined)
	})
	if !inconsistent {
		t.Fatal("consistencyCheck should FAIL on the original ssl_vpn_client_cert counterexample")
	}
	for _, field := range []string{"status", "ca_cert", "client_cert", "client_key", "client_config"} {
		if !strings.Contains(out, "'"+field+"'") {
			t.Errorf("failure output must name the misdocumented attribute %q, got: %s", field, out)
		}
	}
}

// TestUnitConsistencyCheckSslVpnClientCertCorrectedDocsPass is the corrected
// counterpart of the counterexample: the five read-only attributes move to
// the Attributes Reference with no modifier while the configurable arguments
// keep theirs, and consistencyCheck passes — the shape the original CR
// 31118684 corrected the docs to.
func TestUnitConsistencyCheckSslVpnClientCertCorrectedDocsPass(t *testing.T) {
	schemaDefined := map[string]*schema.Schema{
		"ssl_vpn_server_id": {Type: schema.TypeString, Required: true, ForceNew: true},
		"name":              {Type: schema.TypeString, Optional: true},
		"status":            {Type: schema.TypeString, Computed: true},
		"ca_cert":           {Type: schema.TypeString, Computed: true},
		"client_cert":       {Type: schema.TypeString, Computed: true},
		"client_key":        {Type: schema.TypeString, Computed: true},
		"client_config":     {Type: schema.TypeString, Computed: true},
	}
	argumentLines := []string{
		"* `name` - (Optional) The name of the client certificate.",
		"* `ssl_vpn_server_id` - (Required, ForceNew) The ID of the SSL-VPN server.",
	}
	attributeLines := []string{
		"  * `status` - The status of the client certificate.",
		"  * `ca_cert` - The client ca cert.",
		"  * `client_cert` - The client cert.",
		"  * `client_key` - The client key.",
		"  * `client_config` - The vpn client config.",
	}
	docs := make(map[string]ResourceAttribute)
	for _, line := range argumentLines {
		attribute := parseMatchLine(argsWords(line), "Argument", "")
		if attribute == nil {
			t.Fatalf("parseMatchLine returned nil for %q", line)
		}
		docs[attribute.Name] = *attribute
	}
	for _, line := range attributeLines {
		attribute := parseMatchLine(attrWords(line), "Attribute", "")
		if attribute == nil {
			t.Fatalf("parseMatchLine returned nil for %q", line)
		}
		docs[attribute.Name] = *attribute
	}
	if !consistencyCheck("alicloud_ssl_vpn_client_cert", docs, schemaDefined) {
		t.Error("corrected ssl_vpn_client_cert docs should PASS")
	}
}

func TestUnitFrameworkObjectTypeFieldsInheritParentConfigurability(t *testing.T) {
	// Configurable parent (SetAttribute with Required=true, ElementType=ObjectType)
	// allows (Required)/(Optional) on its attr.Type child fields, whereas a
	// Computed-only parent still rejects (Optional)/(Required) on its children.
	schemaAttrs := frameworkSchemaAttributes(map[string]map[string]interface{}{
		"listeners":                {"Name": "listeners", "Type": "TypeSet", "Required": true},
		"listeners.port":           {"Name": "port", "Type": "TypeInt", "FromTypeList": true},
		"instances":                {"Name": "instances", "Type": "TypeList", "Computed": true},
		"instances.listeners":      {"Name": "listeners", "Type": "TypeList", "FromTypeList": true},
		"instances.listeners.port": {"Name": "port", "Type": "TypeInt", "FromTypeList": true},
	})
	validDocs := map[string]ResourceAttribute{
		"listeners":                {Name: "listeners", Required: "true"},
		"listeners.port":           {Name: "listeners.port", Required: "true"},
		"instances":                {Name: "instances"},
		"instances.listeners":      {Name: "instances.listeners"},
		"instances.listeners.port": {Name: "instances.listeners.port"},
	}
	if !consistencyCheckAttributes("alicloud_sae_load_balancer_nlb", validDocs, schemaAttrs) {
		t.Fatal("configurable ObjectType child with (Required) and computed ObjectType child without modifiers should PASS")
	}

	invalidDocs := map[string]ResourceAttribute{
		"listeners":                {Name: "listeners", Required: "true"},
		"listeners.port":           {Name: "listeners.port", Required: "true"},
		"instances":                {Name: "instances"},
		"instances.listeners":      {Name: "instances.listeners"},
		"instances.listeners.port": {Name: "instances.listeners.port", Optional: "true"},
	}
	out := captureConsistencyLogs(t, func() {
		if consistencyCheckAttributes("alicloud_sae_load_balancer_nlb", invalidDocs, schemaAttrs) {
			t.Fatal("computed ObjectType child wrongly marked (Optional) must FAIL")
		}
	})
	if !strings.Contains(out, "'instances.listeners.port'") {
		t.Errorf("expected failure naming instances.listeners.port, got: %s", out)
	}
}

// TestUnitParseMatchLineAttributeTypeTokenInModifierGroup pins the shape that
// cost the hbase instance gate its verdict: a nested block written inside the
// Attributes Reference keeps the Argument Reference's modifier group, which
// names the type as well — "(Optional, List)". The group must keep its
// modifiers instead of being discarded as unrecognized, while a prose member
// still voids the whole group.
func TestUnitParseMatchLineAttributeTypeTokenInModifierGroup(t *testing.T) {
	cases := []struct {
		line     string
		opt, req string
		force    bool
	}{
		{"    * `ip_list` - (Optional, List) The IP addresses or CIDR blocks in this group.", "true", "", false},
		{"    * `ip_list` - (Required, Set) The IP addresses.", "", "true", false},
		{"    * `field` - (Required, ForceNew, List) The list.", "", "true", true},
		{"    * `field` - (Optional, Map, ForceNew) The map.", "true", "", true},
		{"    * `field` - (Computed, List) The computed list.", "", "", false},
		// Optional-and-computed fields are documented with both markers; the
		// Computed token must not void the group and lose the Optional one.
		{"    * `field` - (Optional, Computed) The computed field.", "true", "", false},
		{"    * `field` - (Optional, ForceNew, Computed) The field.", "true", "", true},
		{"    * `field` - (Optional, Sensitive) The secret.", "true", "", false},
		{"    * `field` - (Optional, Deprecated) The field.", "true", "", false},
		{"    * `field` - (Computed, Int) The count.", "", "", false},
		// A prose member still voids the whole group, and so does an unclosed
		// paren, so the type-token tolerance cannot promote a sentence.
		{"    * `status` - (Optional metadata returned by the service).", "", "", false},
		{"    * `field` - (Optional, metadata returned by the service).", "", "", false},
		{"    * `field` - (Required for subsequent API calls).", "", "", false},
		{"    * `field` - (Optional, List", "", "", false},
		// Version metadata shares the group with a real modifier in the docs; it
		// must not void the group and lose the marker that precedes it.
		{"    * `field` - (Optional, Available since v1.283.0) The field.", "true", "", false},
		{"    * `field` - (Required, Available in 1.52.2+) The field.", "", "true", false},
		{"    * `field` - (Optional, ForceNew, Deprecated since v1.261.0) The field.", "true", "", true},
		{"    * `field` - (Computed, String, Available since 待发布) The field.", "", "", false},
		// Only version metadata is admitted as an extra member; any other tail
		// still voids the group.
		{"    * `field` - (Optional, Available since the next release) The field.", "", "", false},
		{"    * `field` - (Optional, Type: bool) The field.", "", "", false},
	}
	for _, c := range cases {
		words := attrWords(c.line)
		if words == nil {
			t.Errorf("line did not match regex: %q", c.line)
			continue
		}
		got := parseMatchLine(words, "Attribute", "")
		if got == nil {
			t.Errorf("parseMatchLine returned nil for %q", c.line)
			continue
		}
		if got.Optional != c.opt || got.Required != c.req || got.ForceNew != c.force {
			t.Errorf("group %q: got Optional=%q Required=%q ForceNew=%v, want %q %q %v",
				c.line, got.Optional, got.Required, got.ForceNew, c.opt, c.req, c.force)
		}
	}
}

// TestUnitConsistencyCheckNestedBlockTypeTokenInAttributesReference reproduces
// the alicloud_hbase_instance false positive end to end: the ip_whitelist
// argument block sits under "## Attributes Reference" and documents ip_list as
// "(Optional, List)". The docs were right; the Attribute-phase parser dropped
// the modifier group because of the type token, so the gate demanded
// "(Optional)" on a line that already said it.
func TestUnitConsistencyCheckNestedBlockTypeTokenInAttributesReference(t *testing.T) {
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
	if got := docs["ip_whitelist.ip_list"].Optional; got != "true" {
		t.Fatalf("ip_whitelist.ip_list Optional = %q, want \"true\" parsed from \"(Optional, List)\"", got)
	}
	if got := docs["ip_list"].Name; got != "" {
		t.Fatalf("the block heading must scope its bullets, got a bare %q entry", got)
	}
	schemaDefined := map[string]*schema.Schema{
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
	}
	out := captureConsistencyLogs(t, func() {
		if !consistencyCheck("alicloud_nested_type_token", docs, schemaDefined) {
			t.Fatal("a nested block documented (Optional, List) must PASS: the doc does mark the field Optional")
		}
	})
	if strings.Contains(out, "should be marked as Optional") {
		t.Errorf("no missing-modifier failure expected, got: %s", out)
	}
}

// frameworkTimeoutsFixtureBody is the R8.11 shape the reporting CR used: the
// parent entry links to a sibling `###` sub-section for timeouts, whose members
// the docs parser expands into timeouts.create/update/delete while the schema
// only declares the official timeouts block itself.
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

func frameworkTimeoutsFixtureSchema() map[string]ResourceAttribute {
	// Mirrors what the static framework parser records for an official
	// timeouts.Block: an external selector call resolves to no static
	// composite literal, so only the block name is recorded — never its
	// create/update/delete members.
	return frameworkSchemaAttributes(map[string]map[string]interface{}{
		"data_set_name": {"Name": "data_set_name", "Type": "TypeString", "Required": true},
		"timeouts":      {"Name": "timeouts"},
	})
}

// TestUnitConsistencyCheckFrameworkTimeoutsNestedDocsPass is the reverse-loop
// regression for the reported false positive. Before the fix the reverse
// docs->schema loop reported 'timeouts.create', 'timeouts.update' and
// 'timeouts.delete' as documented but absent from the schema, because the
// forward loop already skips the timeouts construct while the reverse loop had
// no symmetric exemption. The documented block is the official
// terraform-plugin-framework-timeouts Block under R8.11.
func TestUnitConsistencyCheckFrameworkTimeoutsNestedDocsPass(t *testing.T) {
	schemaAttrs := frameworkTimeoutsFixtureSchema()
	docs, err := structureFixtureDocs(t, "fixture_framework_timeouts", frameworkTimeoutsFixtureBody(""), frameworkSchemaKeySet(schemaAttrs))
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if got := docs["timeouts"].Optional; got != "true" {
		t.Fatalf("the parent timeouts entry must parse as (Optional, Object), got Optional=%q", got)
	}
	for _, member := range []string{"timeouts.create", "timeouts.update", "timeouts.delete"} {
		if _, ok := docs[member]; !ok {
			t.Fatalf("fixture must expand the `###` timeouts sub-section into %q, got %v", member, docs)
		}
	}

	out := captureConsistencyLogs(t, func() {
		if !consistencyCheckAttributes("alicloud_threat_detection_data_set", docs, schemaAttrs) {
			t.Fatal("an official timeouts.Block documented as an R8.11 `###` timeouts sub-section must PASS")
		}
	})
	if strings.Contains(out, "timeouts") {
		t.Errorf("timeouts members must not be reported as missing from the schema, got: %s", out)
	}
}

// TestUnitConsistencyCheckFrameworkTimeoutsKeepsReverseCheck guards the other
// direction: the timeouts exemption must not swallow a genuinely undocumented
// schema attribute. A non-timeouts argument that only the docs declare still
// fails the reverse comparison and is named in the log.
func TestUnitConsistencyCheckFrameworkTimeoutsKeepsReverseCheck(t *testing.T) {
	schemaAttrs := frameworkTimeoutsFixtureSchema()
	docs, err := structureFixtureDocs(t, "fixture_framework_timeouts_ghost", frameworkTimeoutsFixtureBody("* `ghost_attribute` - (Optional) A field the schema does not declare.\n\n"), frameworkSchemaKeySet(schemaAttrs))
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}

	out := captureConsistencyLogs(t, func() {
		if consistencyCheckAttributes("alicloud_threat_detection_data_set", docs, schemaAttrs) {
			t.Fatal("a documented non-timeouts attribute missing from the schema must still FAIL")
		}
	})
	if !strings.Contains(out, "'ghost_attribute' which described in the docs not found in the resource schema") {
		t.Errorf("expected the reverse failure to name ghost_attribute, got: %s", out)
	}
	if strings.Contains(out, "timeouts.") {
		t.Errorf("timeouts members must stay exempt, got: %s", out)
	}
}

// legacyTimeoutsFixtureBody is the older page shape still used by existing
// resources: a parent `timeouts` bullet linking to a `## Timeouts` section. The
// parser stops at that heading, so no member entry is recorded.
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

// TestUnitConsistencyCheckFrameworkLegacyTimeoutsSectionPasses keeps the old
// `## Timeouts` page shape working for a framework resource: the parent bullet
// is recorded, the parser stops at that heading so no member entry exists, and
// the schema-declared timeouts block must not be demanded in the docs either.
func TestUnitConsistencyCheckFrameworkLegacyTimeoutsSectionPasses(t *testing.T) {
	schemaAttrs := frameworkTimeoutsFixtureSchema()
	docs, err := structureFixtureDocs(t, "fixture_framework_timeouts_legacy", legacyTimeoutsFixtureBody(), frameworkSchemaKeySet(schemaAttrs))
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if _, ok := docs["timeouts"]; !ok {
		t.Fatalf("the legacy parent timeouts bullet must still be recorded, got %v", docs)
	}
	if _, ok := docs["timeouts.create"]; ok {
		t.Fatalf("the legacy `## Timeouts` section must not be parsed as documented attributes, got %v", docs)
	}

	out := captureConsistencyLogs(t, func() {
		if !consistencyCheckAttributes("alicloud_threat_detection_data_set", docs, schemaAttrs) {
			t.Fatal("a legacy `## Timeouts` page must keep passing for a framework resource")
		}
	})
	if strings.Contains(out, "timeouts") {
		t.Errorf("no timeouts diagnostics expected, got: %s", out)
	}
}

// TestUnitConsistencyCheckTimeoutsEntryWithoutSchemaBlockPasses covers the
// exact-key half of the exemption. SDKv2 declares timeouts on schema.Resource
// rather than inside the Schema map, so a page that lists a parent `timeouts`
// bullet has a docs entry with no matching schema key and must not be reported.
func TestUnitConsistencyCheckTimeoutsEntryWithoutSchemaBlockPasses(t *testing.T) {
	schemaAttrs := frameworkSchemaAttributes(map[string]map[string]interface{}{
		"data_set_name": {"Name": "data_set_name", "Type": "TypeString", "Required": true},
	})
	docs, err := structureFixtureDocs(t, "fixture_legacy_timeouts_no_block", legacyTimeoutsFixtureBody(), frameworkSchemaKeySet(schemaAttrs))
	if err != nil {
		t.Fatalf("parseResourceDocs failed: %s", err)
	}
	if _, ok := docs["timeouts"]; !ok {
		t.Fatalf("fixture must record the parent timeouts bullet, got %v", docs)
	}

	out := captureConsistencyLogs(t, func() {
		if !consistencyCheckAttributes("alicloud_timeouts_without_block", docs, schemaAttrs) {
			t.Fatal("a documented timeouts entry without a schema block must be tolerated")
		}
	})
	if strings.Contains(out, "'timeouts'") {
		t.Errorf("the timeouts entry must not be reported as a missing schema attribute, got: %s", out)
	}
}
