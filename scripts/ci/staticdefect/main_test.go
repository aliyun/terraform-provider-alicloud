package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSchemaKeyNotFound(t *testing.T) {
	src := `package sample

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func ResourceSample() *schema.Resource {
	return &schema.Resource{
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta interface{}) error {
			_ = diff.Get("category")
			_ = diff.Get("BadDiffKey")
			return nil
		},
		Schema: map[string]*schema.Schema{
			"category": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"name", "typo_conflict"},
			},
			"name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"tags": {
				Type:     schema.TypeMap,
				Optional: true,
			},
		},
	}
}

func resourceSampleCreate(d *schema.ResourceData, meta interface{}) error {
	_ = d.Get("id")
	_ = d.Get("category")
	_ = d.Get("tags.env")
	_, _ = d.GetOk("Category")
	_ = d.HasChanges("name", "dsec")
	_ = d.Set("missing_attr", "v")
	_, _ = d.GetOk("bad_nested.0.field")
	// static-defect-guard:ignore intentional test escape hatch
	_, _ = d.GetOk("ignored_attr")
	_, _ = d.GetOk("inline_ignored") // static-defect-guard:ignore inline exception
	_, _ = d.GetOk("after_inline_must_report")
	// static-defect-guard:ignore
	_, _ = d.GetOk("missing_reason_must_report")
	if true {
		d := map[string]string{}
		_ = d
		// Shadowed receiver must not be treated as *schema.ResourceData.
		type getter interface{ Get(string) string }
		var g getter
		_ = g
	}
	return nil
}

func resourceSampleShadow(d *schema.ResourceData, meta interface{}) error {
	type values struct{}
	_ = func() {
		var d struct{ Get func(string) string }
		_ = d.Get("not_a_schema_key")
	}
	_ = d.Get("category")
	return nil
}
`
	findings, err := analyzeFile("alicloud/service/sample/resource_sample.go", []byte(src), nil)
	if err != nil {
		t.Fatalf("analyzeFile failed: %v", err)
	}
	if len(findings) != 8 {
		t.Fatalf("expected 8 findings, got %d: %+v", len(findings), findings)
	}
	wantSubstrings := []string{
		`diff.Get("BadDiffKey") references top-level key "BadDiffKey"`,
		`ConflictsWith references top-level key "typo_conflict"`,
		`d.GetOk("Category") references top-level key "Category"`,
		`(did you mean "category"?)`,
		`d.HasChanges("dsec") references top-level key "dsec"`,
		`d.Set("missing_attr") references top-level key "missing_attr"`,
		`d.GetOk("bad_nested.0.field") references top-level key "bad_nested"`,
		`d.GetOk("after_inline_must_report")`,
		`d.GetOk("missing_reason_must_report")`,
	}
	var combined strings.Builder
	for _, f := range findings {
		if f.Rule != "SCHEMA_KEY_NOT_FOUND" {
			t.Errorf("unexpected rule %s: %+v", f.Rule, f)
		}
		combined.WriteString(f.Message)
		combined.WriteByte('\n')
	}
	for _, want := range wantSubstrings {
		if !strings.Contains(combined.String(), want) {
			t.Errorf("missing expected diagnostic %q in:\n%s", want, combined.String())
		}
	}
}

func TestSchemaKeyNotFoundSkipsDynamicSchema(t *testing.T) {
	src := `package sample

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func ResourceSample() *schema.Resource {
	s := map[string]*schema.Schema{
		"name": {Type: schema.TypeString, Optional: true},
	}
	return &schema.Resource{Schema: s}
}

func resourceSampleRead(d *schema.ResourceData, meta interface{}) error {
	_ = d.Get("dynamically_added_key")
	return nil
}
`
	findings, err := analyzeFile("alicloud/service/sample/resource_sample.go", []byte(src), nil)
	if err != nil {
		t.Fatalf("analyzeFile failed: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings for dynamic schema, got %+v", findings)
	}
}

func TestSchemaContradiction(t *testing.T) {
	src := `package sample

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func ResourceSample() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"req_and_opt": {
				Type:     schema.TypeString,
				Required: true,
				Optional: true,
			},
			"req_and_comp": {
				Type:     schema.TypeString,
				Required: true,
				Computed: true,
			},
			"req_and_default": {
				Type:     schema.TypeString,
				Required: true,
				Default:  "bad",
			},
			"req_and_default_func_valid": {
				Type:        schema.TypeString,
				Required:    true,
				DefaultFunc: schema.EnvDefaultFunc("SAMPLE", nil),
			},
			"comp_only_default": {
				Type:     schema.TypeString,
				Computed: true,
				Default:  "bad",
			},
			"comp_only_validate": {
				Type:         schema.TypeString,
				Computed:     true,
				ValidateFunc: myValidate,
			},
			"opt_comp_validate_valid": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: myValidate,
			},
			"opt_comp_default_invalid": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				Default:  "bad",
			},
			"comp_only_required_with_allowed": {
				Type:         schema.TypeString,
				Computed:     true,
				RequiredWith: []string{"valid_list"},
			},
			"comp_only_empty_conflicts_allowed": {
				Type:          schema.TypeString,
				Computed:      true,
				ConflictsWith: []string{},
			},
			"list_without_elem": {
				Type:     schema.TypeList,
				Optional: true,
			},
			"valid_list": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}
`
	findings, err := analyzeFile("alicloud/service/sample/resource_sample.go", []byte(src), nil)
	if err != nil {
		t.Fatalf("analyzeFile failed: %v", err)
	}
	if len(findings) != 7 {
		t.Fatalf("expected 7 SCHEMA_CONTRADICTION findings, got %d: %+v", len(findings), findings)
	}
	for _, f := range findings {
		if f.Rule != "SCHEMA_CONTRADICTION" {
			t.Errorf("unexpected rule %s: %+v", f.Rule, f)
		}
	}

	// Verify editing only a child inside Elem or only the parent header line does not
	// re-trigger an untouched contradiction, while adding Optional: true anchors on that added line.
	nestedSrc := `package sample

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func ResourceNested() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"parent": {
				Type:     schema.TypeList,
				Required: true,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"child": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
		},
	}
}
`
	for _, untouched := range []map[int]bool{{8: true}, {16: true}} {
		nestedFindings, err := analyzeFile("alicloud/service/sample/resource_nested.go", []byte(nestedSrc), untouched)
		if err != nil {
			t.Fatalf("analyzeFile failed: %v", err)
		}
		if len(nestedFindings) != 0 {
			t.Fatalf("editing %v should not report untouched parent contradiction, got %+v", untouched, nestedFindings)
		}
	}
	addedOptional := map[int]bool{11: true}
	anchored, err := analyzeFile("alicloud/service/sample/resource_nested.go", []byte(nestedSrc), addedOptional)
	if err != nil {
		t.Fatalf("analyzeFile failed: %v", err)
	}
	if len(anchored) != 1 || anchored[0].Line != 11 {
		t.Fatalf("expected 1 finding anchored on added line 11, got %+v", anchored)
	}

	// Verify ignore on header line does not suppress a newly added conflicting field,
	// and explicit Elem: nil on an added line is caught even when Type line is untouched.
	edgeSrc := `package sample

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func ResourceEdge() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"foo": { // static-defect-guard:ignore legacy header comment
				Type:     schema.TypeString,
				Required: true, // static-defect-guard:ignore old field
				Optional: true,
			},
			"bar": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     nil,
			},
		},
	}
}
`
	edgeAdded := map[int]bool{11: true, 16: true}
	edgeFindings, err := analyzeFile("alicloud/service/sample/resource_edge.go", []byte(edgeSrc), edgeAdded)
	if err != nil {
		t.Fatalf("analyzeFile failed: %v", err)
	}
	if len(edgeFindings) != 2 || edgeFindings[0].Line != 11 || edgeFindings[1].Line != 16 {
		t.Fatalf("expected 2 findings on lines 11 and 16, got %+v", edgeFindings)
	}
}

func TestNonRetryableNilError(t *testing.T) {
	src := `package sample

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"

func sampleRetry() error {
	return retry.Retry(0, func() *retry.RetryError {
		response, err := callA()
		if err != nil {
			if needRetry(err) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		_, err1 := callB(response)
		if err1 != nil {
			return retry.NonRetryableError(err)
		}
		_, err2 := callC(response)
		if err2 != nil {
			err = err2
			return retry.NonRetryableError(err)
		}
		if response == nil {
			return retry.NonRetryableError(nil)
		}
		return nil
	})
}

func sampleShadowedIfInitDoesNotPolluteOuterErr() error {
	return retry.Retry(0, func() *retry.RetryError {
		err := callOuterFailure()
		if err := validate(); err != nil {
			return retry.NonRetryableError(err)
		}
		if innerErr := callInner(); innerErr != nil {
			return retry.NonRetryableError(err)
		}
		return nil
	})
}

func sampleClosureMutatedErrDoesNotFalsePositive(err, cause error) *retry.RetryError {
	setErr := func(e error) { err = e }
	if err != nil {
		return retry.NonRetryableError(err)
	}
	if cause != nil {
		setErr(cause)
		return retry.NonRetryableError(err)
	}
	return nil
}
`
	findings, err := analyzeFile("alicloud/service/sample/resource_sample.go", []byte(src), nil)
	if err != nil {
		t.Fatalf("analyzeFile failed: %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("expected 2 NON_RETRYABLE_NIL_ERROR findings, got %d: %+v", len(findings), findings)
	}
	if !strings.Contains(findings[0].Message, "retry.NonRetryableError(nil)") && !strings.Contains(findings[1].Message, "retry.NonRetryableError(nil)") {
		t.Errorf("expected literal nil finding, got %+v", findings)
	}
	if !strings.Contains(findings[0].Message, `did you mean "err1"?`) && !strings.Contains(findings[1].Message, `did you mean "err1"?`) {
		t.Errorf("expected known-nil outer err finding, got %+v", findings)
	}
}

func TestScanGitDiffScopesToAddedLinesOnly(t *testing.T) {
	dir := t.TempDir()
	runGit := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=CI",
			"GIT_AUTHOR_EMAIL=ci@example.invalid",
			"GIT_COMMITTER_NAME=CI",
			"GIT_COMMITTER_EMAIL=ci@example.invalid",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}

	runGit("init", "-q", "-b", "master")
	runGit("config", "core.hooksPath", "/dev/null")
	runGit("config", "commit.gpgsign", "false")

	target := filepath.Join(dir, "alicloud/service/demo/resource_demo.go")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}

	baseSrc := `package demo

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func ResourceDemo() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"category": {Type: schema.TypeString, Optional: true},
		},
	}
}

func resourceDemoCreate(d *schema.ResourceData, meta interface{}) error {
	_, _ = d.GetOk("legacy_missing_key")
	return nil
}
`
	if err := os.WriteFile(target, []byte(baseSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", ".")
	runGit("commit", "-qm", "base")
	baseSHA := runGit("rev-parse", "HEAD")

	headSrc := `package demo

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func ResourceDemo() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"category": {Type: schema.TypeString, Optional: true},
		},
	}
}

func resourceDemoCreate(d *schema.ResourceData, meta interface{}) error {
	_, _ = d.GetOk("legacy_missing_key")
	_, _ = d.GetOk("Category")
	return nil
}
`
	if err := os.WriteFile(target, []byte(headSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", ".")
	runGit("commit", "-qm", "head")
	headSHA := runGit("rev-parse", "HEAD")

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origDir) }()

	findings, err := scanGitDiff(baseSHA, headSHA)
	if err != nil {
		t.Fatalf("scanGitDiff failed: %v", err)
	}
	if len(findings) != 1 {
		t.Fatalf("expected exactly 1 newly added finding (legacy line ignored), got %d: %+v", len(findings), findings)
	}
	if !strings.Contains(findings[0].Message, `d.GetOk("Category")`) {
		t.Errorf("unexpected finding: %+v", findings[0])
	}
}
