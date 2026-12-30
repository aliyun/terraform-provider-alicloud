package consistency

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/splitlayout"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestExtractDocDefault(t *testing.T) {
	cases := map[string]struct {
		value string
		ok    bool
	}{
		"A mode. Default value: `standard`.":                       {"standard", true},
		"Defaults to `true`.":                                      {"true", true},
		"Default to `cn-hangzhou`":                                 {"cn-hangzhou", true},
		"Default: `vpc`":                                           {"vpc", true},
		"Defaults to 10.":                                          {"10", true},
		"Defaults to `10` minutes":                                 {"10", true},
		"Default value is `fast`.":                                 {"fast", true},
		"Parameter must be `default`. Default value is `default`.": {"default", true},
		"Valid values: `default`, `telecom`.":                      {"", false},
		"No default here.":                                         {"", false},
		"Defaults to the size of the image":                        {"", false},
	}
	for desc, want := range cases {
		got, ok := extractDocDefault(desc)
		if ok != want.ok || got != want.value {
			t.Errorf("extractDocDefault(%q) = (%q, %t), want (%q, %t)", desc, got, ok, want.value, want.ok)
		}
	}
}

func TestDefaultValuesEqual(t *testing.T) {
	cases := []struct {
		schemaVal string
		docVal    string
		want      bool
	}{
		{"x86_64", "x86\\_64", true},
		{"default", "default.", true},
		{"true", "TRUE", true},
		{"10", "10.0", true},
		{"PayByTraffic", "PayByTraffic", true},
		{"default", "Default", false},
		{"10", "20", false},
	}
	for _, tc := range cases {
		if got := defaultValuesEqual(tc.schemaVal, tc.docVal); got != tc.want {
			t.Errorf("defaultValuesEqual(%q, %q) = %t, want %t", tc.schemaVal, tc.docVal, got, tc.want)
		}
	}
}

func TestCompareDefaults(t *testing.T) {
	schemaAttrs := Schema{
		"mode":      {Name: "mode", Optional: true, HasDefault: true, Default: "standard"},
		"flag":      {Name: "flag", Optional: true, HasDefault: true, Default: "true"},
		"count":     {Name: "count", Optional: true, HasDefault: true, Default: "10"},
		"size":      {Name: "size", Optional: true, HasDefault: true, Default: "10"},
		"retention": {Name: "retention", Optional: true, HasDefault: true, Default: "30"},
		"zone":      {Name: "zone", Optional: true},
		"computed":  {Name: "computed", Optional: true, Computed: true, HasDefaultFunc: true},
		"server":    {Name: "server", Optional: true, Computed: true},
	}
	docs := map[string]DocsAttribute{
		"mode":      {Name: "mode", Line: 5, Description: "The mode. Default value: `standard`."},
		"flag":      {Name: "flag", Line: 6, Description: "A flag. Defaults to `true`."},
		"count":     {Name: "count", Line: 7, Description: "A count. Defaults to `10`."},
		"size":      {Name: "size", Line: 8, Description: "A size. Defaults to `20`."},
		"retention": {Name: "retention", Line: 9, Description: "How long to keep data."},
		"zone":      {Name: "zone", Line: 10, Description: "The zone. Defaults to `cn-hangzhou`."},
		"computed":  {Name: "computed", Line: 11, Description: "Computed value. Defaults to `auto`."},
		"server":    {Name: "server", Line: 12, Description: "Server value. Defaults to `auto`."},
	}
	findings := compareDefaults(schemaAttrs, docs)
	if len(findings) != 3 {
		t.Fatalf("findings = %+v, want 3", findings)
	}
	want := map[int]string{
		8:  "'size' default value mismatch: schema \"10\", docs \"20\"",
		9:  "'retention' schema declares default \"30\" but the docs do not document it",
		10: "'zone' docs declare default \"cn-hangzhou\" but the schema declares no default",
	}
	for _, f := range findings {
		if msg, ok := want[f.Line]; !ok || msg != f.Message {
			t.Errorf("unexpected finding %+v", f)
		}
	}
}

func TestParseTimeoutDefault(t *testing.T) {
	cases := map[string]struct {
		want time.Duration
		ok   bool
	}{
		"(Defaults to 5 mins) Used when create the Instance.": {5 * time.Minute, true},
		"(Defaults to 1 min) Used when updating.":             {time.Minute, true},
		"(Defaults to `5m`.) Used when create the Trail.":     {5 * time.Minute, true},
		"(Defaults to `5 mins`) Used when delete.":            {5 * time.Minute, true},
		"(Defaults to 30 seconds) Used when foo.":             {30 * time.Second, true},
		"(Defaults to `10` mines) Used when bar.":             {10 * time.Minute, true},
		"Used when create the Instance.":                      {0, false},
	}
	for rest, want := range cases {
		got, ok := parseTimeoutDefault(rest)
		if ok != want.ok || got != want.want {
			t.Errorf("parseTimeoutDefault(%q) = (%s, %t), want (%s, %t)", rest, got, ok, want.want, want.ok)
		}
	}
}

func TestParseTimeoutsDocs(t *testing.T) {
	dir := t.TempDir()
	body := `# alicloud_widget

## Argument Reference

* ` + "`name`" + ` - (Required) The name.

## Timeouts

The ` + "`timeouts`" + ` block allows you to specify timeouts:

* ` + "`create`" + ` - (Defaults to 5 mins) Used when create the Widget.
* ` + "`update`" + ` - (Defaults to ` + "`10m`" + `.) Used when update the Widget.

## Import

* ` + "`create`" + ` - (Defaults to 99 mins) Not a timeout bullet.
`
	if err := os.WriteFile(filepath.Join(dir, "widget.html.markdown"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := parseTimeoutsDocs("alicloud_widget", dir+"/")
	if err != nil {
		t.Fatalf("parseTimeoutsDocs: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("timeouts = %+v, want 2 entries", got)
	}
	if got["create"].Default != 5*time.Minute || !got["create"].HasDefault {
		t.Errorf("create = %+v", got["create"])
	}
	if got["update"].Default != 10*time.Minute || !got["update"].HasDefault {
		t.Errorf("update = %+v", got["update"])
	}
	if _, ok := got["delete"]; ok {
		t.Errorf("unexpected delete entry: %+v", got["delete"])
	}
}

func TestCompareTimeouts(t *testing.T) {
	schemaAttrs := Schema{
		"timeouts.create": {Name: "timeouts.create", Type: "timeout", Default: "5m0s", HasDefault: true},
		"timeouts.read":   {Name: "timeouts.read", Type: "timeout", Default: "2m0s", HasDefault: true},
		"timeouts.update": {Name: "timeouts.update", Type: "timeout", Default: "10m0s", HasDefault: true},
	}
	docs := map[string]DocsTimeout{
		"create": {Line: 12, Default: 5 * time.Minute, HasDefault: true},
		"update": {Line: 13, Default: 15 * time.Minute, HasDefault: true},
		"delete": {Line: 14, Default: time.Minute, HasDefault: true},
	}
	findings := compareTimeouts(schemaAttrs, docs)
	if len(findings) != 3 {
		t.Fatalf("findings = %+v, want 3", findings)
	}
	msgs := make([]string, 0, len(findings))
	for _, f := range findings {
		msgs = append(msgs, f.Message)
	}
	joined := strings.Join(msgs, "\n")
	for _, want := range []string{
		"timeout operation 'read' is declared by the schema but missing from the docs Timeouts section",
		"timeout operation 'delete' is documented in the Timeouts section but not declared by the schema",
		"timeout operation 'update' default mismatch: schema 10m0s, docs 15m0s",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("findings missing %q:\n%s", want, joined)
		}
	}
}

func TestExtractDocValueDomain(t *testing.T) {
	cases := []struct {
		desc string
		want []string
		ok   bool
	}{
		{"Mode. Valid values: `fast`, `slow`. Default to `fast`.", []string{"fast", "slow"}, true},
		{"Supported values: `true` and `false`.", []string{"true", "false"}, true},
		{"Valid values: `a` to `z`.", nil, false},
		{"Valid values: `1~9`.", nil, false},
		{"No domain documented.", nil, false},
	}
	for _, tc := range cases {
		got, ok := extractDocValueDomain(tc.desc)
		if ok != tc.ok || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("extractDocValueDomain(%q) = (%v, %t), want (%v, %t)", tc.desc, got, ok, tc.want, tc.ok)
		}
	}
}

func TestComparePossibleValues(t *testing.T) {
	schemaAttrs := Schema{
		"mode": {Name: "mode", PossibleValues: []string{"fast", "slow"}},
		"tier": {Name: "tier", PossibleValues: []string{"basic", "pro"}},
	}
	docs := map[string]DocsAttribute{
		"mode": {Name: "mode", Line: 5, Description: "Valid values: `slow`, `fast`."},
		"tier": {Name: "tier", Line: 6, Description: "Valid values: `basic`, `enterprise`."},
	}
	findings := comparePossibleValues(schemaAttrs, docs)
	if len(findings) != 1 {
		t.Fatalf("findings = %+v, want 1", findings)
	}
	if findings[0].Line != 6 || !strings.Contains(findings[0].Message, "tier") ||
		!strings.Contains(findings[0].Message, "schema [basic, pro]") ||
		!strings.Contains(findings[0].Message, "docs [basic, enterprise]") {
		t.Errorf("unexpected finding %+v", findings[0])
	}
}

func TestParseSDKv2PossibleValues(t *testing.T) {
	source := `package demo

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

func ResourceWidget() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"fast", "slow"}, false),
			},
			"count": {
				Type:         schema.TypeInt,
				ValidateFunc: validation.IntInSlice([]int{1, 2, 4}, false),
			},
			"dynamic": {
				Type:         schema.TypeString,
				ValidateFunc: validation.StringInSlice(allowedValues, false),
			},
			"tags": {
				Type: schema.TypeSet,
				Elem: &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.StringInSlice([]string{"a", "b"}, false)},
			},
			"config": {
				Type: schema.TypeList,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"protocol": {
							Type:         schema.TypeString,
							ValidateFunc: validation.StringInSlice([]string{"tcp", "udp"}, false),
						},
					},
				},
			},
		},
	}
}
`
	got := parseSDKv2PossibleValues([]byte(source))
	want := map[string][]string{
		"mode":            {"fast", "slow"},
		"count":           {"1", "2", "4"},
		"tags":            {"a", "b"},
		"config.protocol": {"tcp", "udp"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseSDKv2PossibleValues = %v, want %v", got, want)
	}
}

func TestSDKv2OwnerTimeoutsPseudoAttributes(t *testing.T) {
	provider := &schema.Provider{
		ResourcesMap: map[string]*schema.Resource{
			"alicloud_widget": {
				Schema: map[string]*schema.Schema{
					"name": {Type: schema.TypeString, Required: true},
				},
				Timeouts: &schema.ResourceTimeout{
					Create: schema.DefaultTimeout(5 * time.Minute),
					Delete: schema.DefaultTimeout(2 * time.Minute),
				},
			},
		},
	}
	owner := NewSDKv2Owner(map[splitlayout.Kind]map[string]struct{}{}, provider)
	attrs, ok := owner.SDKv2Resource("alicloud_widget")
	if !ok {
		t.Fatal("alicloud_widget not found")
	}
	create, ok := attrs["timeouts.create"]
	if !ok || !create.HasDefault || create.Default != "5m0s" {
		t.Errorf("timeouts.create = %+v (ok=%t)", create, ok)
	}
	if _, ok := attrs["timeouts.read"]; ok {
		t.Error("nil read timeout must not produce a pseudo attribute")
	}
	if del, ok := attrs["timeouts.delete"]; !ok || del.Default != "2m0s" {
		t.Errorf("timeouts.delete = %+v (ok=%t)", del, ok)
	}
}

func TestRunSemanticEndToEnd(t *testing.T) {
	t.Chdir(t.TempDir())
	docsPage := "# alicloud_widget\n\n## Argument Reference\n\n" +
		"* `name` - (Required) The name of the widget.\n" +
		"* `mode` - (Optional) The mode. Valid values: `fast`, `slow`. Default value: `fast`.\n" +
		"* `size` - (Optional, Int) The size. Defaults to `20`.\n\n" +
		"## Timeouts\n\n" +
		"* `create` - (Defaults to 5 mins) Used when create the Widget.\n"
	source := `package alicloud

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

func ResourceWidget() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {Type: schema.TypeString, Required: true},
			"mode": {Type: schema.TypeString, Optional: true, Default: "fast", ValidateFunc: validation.StringInSlice([]string{"fast", "slow"}, false)},
			"size": {Type: schema.TypeInt, Optional: true, Default: 10},
		},
	}
}
`
	writeFiles(t, map[string]string{
		"website/docs/r/widget.html.markdown":  docsPage,
		"alicloud/resource_alicloud_widget.go": source,
	})
	provider := &schema.Provider{
		ResourcesMap: map[string]*schema.Resource{
			"alicloud_widget": {
				Schema: map[string]*schema.Schema{
					"name": {Type: schema.TypeString, Required: true},
					"mode": {Type: schema.TypeString, Optional: true, Default: "fast"},
					"size": {Type: schema.TypeInt, Optional: true, Default: 10},
				},
				Timeouts: &schema.ResourceTimeout{
					Create: schema.DefaultTimeout(5 * time.Minute),
				},
			},
		},
	}
	owner := NewSDKv2Owner(map[splitlayout.Kind]map[string]struct{}{}, provider)
	changes := modifiedDiff("alicloud/resource_alicloud_widget.go")

	legacy := runChanges(changes, owner)
	if legacy.Summary.Semantic != 0 || legacy.Summary.Errors != 0 {
		t.Fatalf("legacy run must not include semantic findings: %+v", legacy.Summary)
	}

	rep := runChangesWith(changes, owner, true)
	if rep.Summary.Semantic != 1 {
		t.Fatalf("semantic findings = %d, want 1; results=%+v", rep.Summary.Semantic, rep.Results)
	}
	var semantic []doccheck.Result
	for _, res := range rep.Results {
		if res.Rule == SemanticRuleID {
			semantic = append(semantic, res)
		}
	}
	if len(semantic) != 1 {
		t.Fatalf("semantic results = %+v, want 1", semantic)
	}
	got := semantic[0]
	if got.Severity != doccheck.SeverityWarning || got.Path != "website/docs/r/widget.html.markdown" ||
		!strings.Contains(got.Message, "'size' default value mismatch: schema \"10\", docs \"20\"") {
		t.Errorf("semantic result = %+v", got)
	}
	if ExitCode(rep) != 0 {
		t.Errorf("semantic warnings must stay report-only, exit = %d", ExitCode(rep))
	}
}
