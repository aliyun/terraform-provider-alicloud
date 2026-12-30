package consistency

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/splitlayout"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// modifiedDiff builds the change list runChanges consumes. The checker only
// reads file paths and statuses — never hunks — so a file list is a faithful
// stand-in for a real diff.
func modifiedDiff(paths ...string) []doccheck.FileChange {
	changes := make([]doccheck.FileChange, 0, len(paths))
	for _, p := range paths {
		changes = append(changes, doccheck.FileChange{Path: p, OldPath: p, Status: doccheck.StatusModified})
	}
	return changes
}

func deletedDiff(paths ...string) []doccheck.FileChange {
	changes := make([]doccheck.FileChange, 0, len(paths))
	for _, p := range paths {
		changes = append(changes, doccheck.FileChange{Path: p, OldPath: p, Status: doccheck.StatusDeleted})
	}
	return changes
}

func runCheck(changes []doccheck.FileChange, names map[splitlayout.Kind]map[string]struct{}, provider *schema.Provider) (*Report, int) {
	report := runChanges(changes, NewSDKv2Owner(names, provider))
	return report, ExitCode(report)
}

func writeFiles(t *testing.T, files map[string]string) {
	t.Helper()
	for path, src := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

// The same-named framework pair: one type name registered as a managed
// resource and as a data source, each with its own factory, implementation
// file, schema and docs page.
const sameNameEntity = "alicloud_sae_load_balancer_nlb"

const sameNameRegisterResourceFirst = `package sae

func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name: "Sae",
		Resources: []conns.Resource{
			{
				TypeName: "alicloud_sae_load_balancer_nlb",
				Factory:  NewLoadBalancerNLBResource,
			},
		},
		DataSources: []conns.DataSource{
			{
				TypeName: "alicloud_sae_load_balancer_nlb",
				Factory:  NewLoadBalancerNLBDataSource,
			},
		},
	}
}
`

const sameNameRegisterDataSourceFirst = `package sae

func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name: "Sae",
		DataSources: []conns.DataSource{
			{
				TypeName: "alicloud_sae_load_balancer_nlb",
				Factory:  NewLoadBalancerNLBDataSource,
			},
		},
		Resources: []conns.Resource{
			{
				TypeName: "alicloud_sae_load_balancer_nlb",
				Factory:  NewLoadBalancerNLBResource,
			},
		},
	}
}
`

const sameNameResourceImplSrc = `package sae

func NewLoadBalancerNLBResource() *nlbResource {
	return &nlbResource{}
}

func nlbResourceSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"listener_port":   schema.Int64Attribute{Required: true},
		"server_group_id": schema.StringAttribute{Optional: true},
	}
}
`

const sameNameDataSourceImplSrc = `package sae

func NewLoadBalancerNLBDataSource() *nlbDataSource {
	return &nlbDataSource{}
}

func nlbDataSourceSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"load_balancer_id": schema.StringAttribute{Optional: true},
		"output_file":      schema.StringAttribute{Optional: true},
	}
}
`

const sameNameSharedImplSrc = `package sae

func NewLoadBalancerNLBResource() *nlbResource {
	return &nlbResource{}
}

func nlbResourceSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"listener_port":   schema.Int64Attribute{Required: true},
		"server_group_id": schema.StringAttribute{Optional: true},
	}
}

func NewLoadBalancerNLBDataSource() *nlbDataSource {
	return &nlbDataSource{}
}

func nlbDataSourceSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"load_balancer_id": schema.StringAttribute{Optional: true},
		"output_file":      schema.StringAttribute{Optional: true},
	}
}
`

const sameNameDocsR = "# alicloud_sae_load_balancer_nlb\n\nProvides an SAE NLB resource.\n\n## Argument Reference\n\nThe following arguments are supported:\n\n* `listener_port` - (Required) The port of the listener.\n* `server_group_id` - (Optional) The id of the server group.\n"

const sameNameDocsRMissingField = "# alicloud_sae_load_balancer_nlb\n\nProvides an SAE NLB resource.\n\n## Argument Reference\n\nThe following arguments are supported:\n\n* `listener_port` - (Required) The port of the listener.\n"

const sameNameDocsD = "# alicloud_sae_load_balancer_nlb\n\nThis data source provides the SAE NLB.\n\n## Argument Reference\n\n* `load_balancer_id` - (Optional) The id of the load balancer.\n* `output_file` - (Optional) The output file path.\n"

const (
	sameNameDocsRPath = "website/docs/r/sae_load_balancer_nlb.html.markdown"
	sameNameDocsDPath = "website/docs/d/sae_load_balancer_nlb.html.markdown"

	sameNameResourceImplPath = "alicloud/service/sae/resource_load_balancer_nlb.go"
	sameNameDataSourcePath   = "alicloud/service/sae/data_source_load_balancer_nlb.go"
	sameNameSharedImplPath   = "alicloud/service/sae/load_balancer_nlb.go"
)

func sameNameFrameworkNames() map[splitlayout.Kind]map[string]struct{} {
	return map[splitlayout.Kind]map[string]struct{}{
		splitlayout.KindResource:   {sameNameEntity: {}},
		splitlayout.KindDataSource: {sameNameEntity: {}},
	}
}

func writeSameNameConsistencyTree(t *testing.T, registerSrc, docsR, docsD string) {
	t.Helper()
	serviceDir := filepath.Join("alicloud", "service", "sae")
	files := map[string]string{
		filepath.Join(serviceDir, "register.go"):                      registerSrc,
		filepath.Join(serviceDir, "resource_load_balancer_nlb.go"):    sameNameResourceImplSrc,
		filepath.Join(serviceDir, "data_source_load_balancer_nlb.go"): sameNameDataSourceImplSrc,
	}
	if docsR != "" {
		files[sameNameDocsRPath] = docsR
	}
	if docsD != "" {
		files[sameNameDocsDPath] = docsD
	}
	writeFiles(t, files)
}

func writeSameNameSharedImplTree(t *testing.T, registerSrc, docsR, docsD string) {
	t.Helper()
	serviceDir := filepath.Join("alicloud", "service", "sae")
	files := map[string]string{
		filepath.Join(serviceDir, "register.go"):          registerSrc,
		filepath.Join(serviceDir, "load_balancer_nlb.go"): sameNameSharedImplSrc,
	}
	if docsR != "" {
		files[sameNameDocsRPath] = docsR
	}
	if docsD != "" {
		files[sameNameDocsDPath] = docsD
	}
	writeFiles(t, files)
}

func TestRunDiffCheckSameNameDocsOnly(t *testing.T) {
	for _, tc := range []struct {
		desc     string
		register string
		pages    []string
	}{
		{"resource first in register, r page first in diff", sameNameRegisterResourceFirst, []string{sameNameDocsRPath, sameNameDocsDPath}},
		{"data source first in register, d page first in diff", sameNameRegisterDataSourceFirst, []string{sameNameDocsDPath, sameNameDocsRPath}},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeSameNameConsistencyTree(t, tc.register, sameNameDocsR, sameNameDocsD)

			report, exitCode := runCheck(modifiedDiff(tc.pages...), sameNameFrameworkNames(), &schema.Provider{})

			if exitCode != 0 {
				t.Fatalf("exitCode = %d, want 0 (both entities documented consistently)", exitCode)
			}
			if report.Summary.Entities != 2 {
				t.Errorf("entities = %d, want 2: the same-named pair is two entities", report.Summary.Entities)
			}
			if report.Summary.FrameworkChecked != 2 {
				t.Errorf("frameworkChecked = %d, want 2: each entity must be compared once", report.Summary.FrameworkChecked)
			}
			if report.Summary.Compared != 2 || report.Summary.Passed != 2 {
				t.Errorf("compared = %d, passed = %d, want 2 and 2", report.Summary.Compared, report.Summary.Passed)
			}
			if len(report.Summary.FailedNames) != 0 {
				t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
			}
		})
	}
}

func TestRunDiffCheckSameNameSourceOnly(t *testing.T) {
	for _, tc := range []struct {
		desc  string
		files []string
	}{
		{"resource impl first", []string{sameNameResourceImplPath, sameNameDataSourcePath}},
		{"data source impl first", []string{sameNameDataSourcePath, sameNameResourceImplPath}},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeSameNameConsistencyTree(t, sameNameRegisterResourceFirst, sameNameDocsR, sameNameDocsD)

			report, exitCode := runCheck(modifiedDiff(tc.files...), sameNameFrameworkNames(), &schema.Provider{})

			if exitCode != 0 {
				t.Fatalf("exitCode = %d, want 0 (both entities documented consistently)", exitCode)
			}
			if report.Summary.Entities != 2 || report.Summary.FrameworkChecked != 2 || report.Summary.Compared != 2 || report.Summary.Passed != 2 {
				t.Errorf("entities=%d frameworkChecked=%d compared=%d passed=%d, want 2/2/2/2",
					report.Summary.Entities, report.Summary.FrameworkChecked, report.Summary.Compared, report.Summary.Passed)
			}
			if len(report.Summary.FailedNames) != 0 {
				t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
			}
		})
	}
}

func TestRunDiffCheckSameNameSingleEntityDefect(t *testing.T) {
	t.Run("resource docs page missing", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSameNameConsistencyTree(t, sameNameRegisterResourceFirst, "", sameNameDocsD)

		report, exitCode := runCheck(modifiedDiff(sameNameDocsRPath, sameNameDocsDPath), sameNameFrameworkNames(), &schema.Provider{})

		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1 (the resource page is missing)", exitCode)
		}
		if report.Summary.Entities != 2 {
			t.Errorf("entities = %d, want 2", report.Summary.Entities)
		}
		if report.Summary.Passed != 1 || report.Summary.DocsUnreadable != 1 {
			t.Errorf("passed = %d, docsUnreadable = %d, want the data source passed (1) and the resource page unreadable (1)",
				report.Summary.Passed, report.Summary.DocsUnreadable)
		}
		if len(report.Summary.FailedNames) != 1 || report.Summary.FailedNames[0] != sameNameEntity {
			t.Errorf("failedNames = %v, want [%s]", report.Summary.FailedNames, sameNameEntity)
		}
	})
	t.Run("resource docs page missing one attribute", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSameNameConsistencyTree(t, sameNameRegisterResourceFirst, sameNameDocsRMissingField, sameNameDocsD)

		report, exitCode := runCheck(modifiedDiff(sameNameDocsRPath, sameNameDocsDPath), sameNameFrameworkNames(), &schema.Provider{})

		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1 (server_group_id is undocumented)", exitCode)
		}
		if report.Summary.Entities != 2 {
			t.Errorf("entities = %d, want 2", report.Summary.Entities)
		}
		if report.Summary.Compared != 2 || report.Summary.Passed != 1 {
			t.Errorf("compared = %d, passed = %d, want both compared (2) with only the data source passing (1)",
				report.Summary.Compared, report.Summary.Passed)
		}
		if len(report.Summary.FailedNames) != 1 || report.Summary.FailedNames[0] != sameNameEntity {
			t.Errorf("failedNames = %v, want [%s]", report.Summary.FailedNames, sameNameEntity)
		}
	})
}

func TestRunDiffCheckSameNameFactoriesShareFile(t *testing.T) {
	t.Run("both factories in one file fail the entity instead of comparing the merged schema", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSameNameSharedImplTree(t, sameNameRegisterResourceFirst, sameNameDocsR, sameNameDocsD)

		report, exitCode := runCheck(modifiedDiff(sameNameDocsDPath), sameNameFrameworkNames(), &schema.Provider{})

		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1 (the shared implementation file cannot isolate the pair)", exitCode)
		}
		if report.Summary.Entities != 1 || report.Summary.FrameworkChecked != 1 {
			t.Errorf("entities = %d, frameworkChecked = %d, want 1 and 1 (the d/ page routes to the data source alone)", report.Summary.Entities, report.Summary.FrameworkChecked)
		}
		if report.Summary.Compared != 0 || report.Summary.Passed != 0 || report.Summary.SchemaUnreadable != 1 {
			t.Errorf("compared = %d, passed = %d, schemaUnreadable = %d, want 0, 0 and 1 (the guard fails before the comparison)", report.Summary.Compared, report.Summary.Passed, report.Summary.SchemaUnreadable)
		}
		if len(report.Summary.FailedNames) != 1 || report.Summary.FailedNames[0] != sameNameEntity {
			t.Errorf("failedNames = %v, want [%s]", report.Summary.FailedNames, sameNameEntity)
		}
	})
	t.Run("one factory per file keeps the same diff passing", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSameNameConsistencyTree(t, sameNameRegisterResourceFirst, sameNameDocsR, sameNameDocsD)

		report, exitCode := runCheck(modifiedDiff(sameNameDocsDPath), sameNameFrameworkNames(), &schema.Provider{})

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (the data source is documented consistently)", exitCode)
		}
		if report.Summary.Entities != 1 || report.Summary.FrameworkChecked != 1 || report.Summary.Compared != 1 || report.Summary.Passed != 1 {
			t.Errorf("entities=%d frameworkChecked=%d compared=%d passed=%d, want 1/1/1/1",
				report.Summary.Entities, report.Summary.FrameworkChecked, report.Summary.Compared, report.Summary.Passed)
		}
		if len(report.Summary.FailedNames) != 0 {
			t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
		}
	})
}

// The alias fixture: one factory registered under two type names while the
// data source of the pair keeps its own separate factory.
const aliasEntity = sameNameEntity + "_alias"

const sameNameAliasRegister = `package sae

func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name: "Sae",
		Resources: []conns.Resource{
			{
				TypeName: "alicloud_sae_load_balancer_nlb",
				Factory:  NewLoadBalancerNLBResource,
			},
			{
				TypeName: "alicloud_sae_load_balancer_nlb_alias",
				Factory:  NewLoadBalancerNLBResource,
			},
		},
		DataSources: []conns.DataSource{
			{
				TypeName: "alicloud_sae_load_balancer_nlb",
				Factory:  NewLoadBalancerNLBDataSource,
			},
		},
	}
}
`

const sameNameDocsRAlias = "# alicloud_sae_load_balancer_nlb_alias\n\nProvides an SAE NLB resource under its legacy alias.\n\n## Argument Reference\n\nThe following arguments are supported:\n\n* `listener_port` - (Required) The port of the listener.\n* `server_group_id` - (Optional) The id of the server group.\n"

const sameNameDocsRAliasMissingField = "# alicloud_sae_load_balancer_nlb_alias\n\nProvides an SAE NLB resource under its legacy alias.\n\n## Argument Reference\n\nThe following arguments are supported:\n\n* `listener_port` - (Required) The port of the listener.\n"

const sameNameDocsRAliasPath = "website/docs/r/sae_load_balancer_nlb_alias.html.markdown"

func aliasFrameworkNames() map[splitlayout.Kind]map[string]struct{} {
	return map[splitlayout.Kind]map[string]struct{}{
		splitlayout.KindResource:   {sameNameEntity: {}, aliasEntity: {}},
		splitlayout.KindDataSource: {sameNameEntity: {}},
	}
}

func writeSameNameAliasTree(t *testing.T, docsR, docsRAlias, docsD string) {
	t.Helper()
	serviceDir := filepath.Join("alicloud", "service", "sae")
	files := map[string]string{
		filepath.Join(serviceDir, "register.go"):                      sameNameAliasRegister,
		filepath.Join(serviceDir, "resource_load_balancer_nlb.go"):    sameNameResourceImplSrc,
		filepath.Join(serviceDir, "data_source_load_balancer_nlb.go"): sameNameDataSourceImplSrc,
	}
	if docsR != "" {
		files[sameNameDocsRPath] = docsR
	}
	if docsRAlias != "" {
		files[sameNameDocsRAliasPath] = docsRAlias
	}
	if docsD != "" {
		files[sameNameDocsDPath] = docsD
	}
	writeFiles(t, files)
}

func TestRunDiffCheckAliasRegistrationsShareFactory(t *testing.T) {
	t.Run("an aliased implementation file is compared once per type name", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSameNameAliasTree(t, sameNameDocsR, sameNameDocsRAlias, sameNameDocsD)

		report, exitCode := runCheck(modifiedDiff(sameNameResourceImplPath, sameNameDataSourcePath), aliasFrameworkNames(), &schema.Provider{})

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (one factory per file compares each type name against its own page)", exitCode)
		}
		if report.Summary.Entities != 3 || report.Summary.FrameworkChecked != 3 {
			t.Errorf("entities = %d, frameworkChecked = %d, want 3 and 3 (resource, alias and data source)", report.Summary.Entities, report.Summary.FrameworkChecked)
		}
		if report.Summary.Compared != 3 || report.Summary.Passed != 3 {
			t.Errorf("compared = %d, passed = %d, want 3 and 3", report.Summary.Compared, report.Summary.Passed)
		}
		if len(report.Summary.FailedNames) != 0 {
			t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
		}
	})
	t.Run("a docs-only diff checks the aliased entity with its own factory's schema", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSameNameAliasTree(t, sameNameDocsR, sameNameDocsRAlias, sameNameDocsD)

		report, exitCode := runCheck(modifiedDiff(sameNameDocsRAliasPath), aliasFrameworkNames(), &schema.Provider{})

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (the alias page documents the shared factory's schema)", exitCode)
		}
		if report.Summary.Entities != 1 || report.Summary.FrameworkChecked != 1 || report.Summary.Compared != 1 || report.Summary.Passed != 1 {
			t.Errorf("entities=%d frameworkChecked=%d compared=%d passed=%d, want 1/1/1/1",
				report.Summary.Entities, report.Summary.FrameworkChecked, report.Summary.Compared, report.Summary.Passed)
		}
		if len(report.Summary.FailedNames) != 0 {
			t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
		}
	})
	t.Run("an aliased entity's own docs defect fails that entity alone", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSameNameAliasTree(t, sameNameDocsR, sameNameDocsRAliasMissingField, sameNameDocsD)

		report, exitCode := runCheck(modifiedDiff(sameNameDocsRPath, sameNameDocsRAliasPath), aliasFrameworkNames(), &schema.Provider{})

		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1 (server_group_id is undocumented on the alias page)", exitCode)
		}
		if report.Summary.Entities != 2 || report.Summary.FrameworkChecked != 2 {
			t.Errorf("entities = %d, frameworkChecked = %d, want 2 and 2 (both pages of the shared factory are in the diff)", report.Summary.Entities, report.Summary.FrameworkChecked)
		}
		if report.Summary.Compared != 2 || report.Summary.Passed != 1 {
			t.Errorf("compared = %d, passed = %d, want both compared (2) with only the resource passing (1)",
				report.Summary.Compared, report.Summary.Passed)
		}
		if len(report.Summary.FailedNames) != 1 || report.Summary.FailedNames[0] != aliasEntity {
			t.Errorf("failedNames = %v, want [%s]", report.Summary.FailedNames, aliasEntity)
		}
	})
}

const crossProductFactoryRegister = `package ecs

func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name: "Ecs",
		DataSources: []conns.DataSource{
			{
				TypeName: "alicloud_ecs_load_balancer_nlb",
				Factory:  NewLoadBalancerNLBDataSource,
			},
		},
	}
}
`

const crossProductFactoryImplSrc = `package ecs

func NewLoadBalancerNLBDataSource() *nlbDataSource {
	return &nlbDataSource{}
}
`

func writeEcsFactoryNameCoincidence(t *testing.T) {
	t.Helper()
	ecsDir := filepath.Join("alicloud", "service", "ecs")
	writeFiles(t, map[string]string{
		filepath.Join(ecsDir, "register.go"):                      crossProductFactoryRegister,
		filepath.Join(ecsDir, "data_source_load_balancer_nlb.go"): crossProductFactoryImplSrc,
	})
}

func TestRunDiffCheckFactoryNameCoincidenceAcrossProducts(t *testing.T) {
	t.Run("data source checks alone despite the ecs name coincidence", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSameNameConsistencyTree(t, sameNameRegisterResourceFirst, sameNameDocsR, sameNameDocsD)
		writeEcsFactoryNameCoincidence(t)

		report, exitCode := runCheck(modifiedDiff(sameNameDocsDPath), sameNameFrameworkNames(), &schema.Provider{})

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (the data source file declares one factory and is compared normally)", exitCode)
		}
		if report.Summary.Entities != 1 || report.Summary.FrameworkChecked != 1 || report.Summary.Compared != 1 || report.Summary.Passed != 1 {
			t.Errorf("entities=%d frameworkChecked=%d compared=%d passed=%d, want 1/1/1/1",
				report.Summary.Entities, report.Summary.FrameworkChecked, report.Summary.Compared, report.Summary.Passed)
		}
		if len(report.Summary.FailedNames) != 0 {
			t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
		}
	})
	t.Run("the guard still fires within the file's own product", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSameNameSharedImplTree(t, sameNameRegisterResourceFirst, sameNameDocsR, sameNameDocsD)
		writeEcsFactoryNameCoincidence(t)

		report, exitCode := runCheck(modifiedDiff(sameNameDocsDPath), sameNameFrameworkNames(), &schema.Provider{})

		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1 (the sae file shares the pair's factories and cannot isolate them)", exitCode)
		}
		if report.Summary.Entities != 1 || report.Summary.FrameworkChecked != 1 {
			t.Errorf("entities = %d, frameworkChecked = %d, want 1 and 1 (the d/ page routes to the data source alone)", report.Summary.Entities, report.Summary.FrameworkChecked)
		}
		if report.Summary.SchemaUnreadable != 1 || report.Summary.Compared != 0 || report.Summary.Passed != 0 {
			t.Errorf("schemaUnreadable = %d, compared = %d, passed = %d, want 1, 0 and 0 (the guard fails before the comparison)",
				report.Summary.SchemaUnreadable, report.Summary.Compared, report.Summary.Passed)
		}
		if len(report.Summary.FailedNames) != 1 || report.Summary.FailedNames[0] != sameNameEntity {
			t.Errorf("failedNames = %v, want [%s]", report.Summary.FailedNames, sameNameEntity)
		}
	})
}

func TestRunDiffCheckSDKv2FlatLayout(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFiles(t, map[string]string{
		"website/docs/r/widget.html.markdown":  "# alicloud_widget\n\n## Argument Reference\n\nThe following arguments are supported:\n\n* `name` - (Required) The name of the widget.\n",
		"website/docs/d/widgets.html.markdown": "# alicloud_widgets\n\n## Argument Reference\n\n* `name_regex` - (Optional) A regex string to filter widgets by name.\n",
	})
	provider := &schema.Provider{
		ResourcesMap: map[string]*schema.Resource{
			"alicloud_widget": {Schema: map[string]*schema.Schema{
				"name": {Type: schema.TypeString, Required: true},
			}},
		},
		DataSourcesMap: map[string]*schema.Resource{
			"alicloud_widgets": {Schema: map[string]*schema.Schema{
				"name_regex": {Type: schema.TypeString, Optional: true},
			}},
		},
	}

	report, exitCode := runCheck(
		modifiedDiff("alicloud/resource_alicloud_widget.go", "alicloud/data_source_alicloud_widgets.go"),
		map[splitlayout.Kind]map[string]struct{}{},
		provider,
	)

	if exitCode != 0 {
		t.Fatalf("exitCode = %d, want 0 (single-type SDKv2 entities documented consistently)", exitCode)
	}
	if report.Summary.Entities != 2 || report.Summary.Compared != 2 || report.Summary.Passed != 2 {
		t.Errorf("entities=%d compared=%d passed=%d, want 2/2/2", report.Summary.Entities, report.Summary.Compared, report.Summary.Passed)
	}
	if report.Summary.FrameworkChecked != 0 {
		t.Errorf("frameworkChecked = %d, want 0: neither name is framework-native", report.Summary.FrameworkChecked)
	}
}

func TestRunDiffCheckOtherFrameworkKinds(t *testing.T) {
	t.Run("ephemeral page in its own directory", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeFrameworkKindTree(t, "kms", "ephemeral_plaintext", splitlayout.KindEphemeral,
			"NewPlaintextEphemeralResource", "payload", "ephemeral-resources")

		frameworkNames := map[splitlayout.Kind]map[string]struct{}{
			splitlayout.KindEphemeral: {"alicloud_kms_plaintext": {}},
		}
		report, exitCode := runCheck(modifiedDiff("website/docs/ephemeral-resources/kms_plaintext.html.markdown"), frameworkNames, &schema.Provider{})

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (ephemeral entity documented consistently)", exitCode)
		}
		if report.Summary.FrameworkChecked != 1 || report.Summary.Passed != 1 {
			t.Errorf("frameworkChecked=%d passed=%d, want 1/1", report.Summary.FrameworkChecked, report.Summary.Passed)
		}
	})
	t.Run("list resource page in its own directory", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeFrameworkKindTree(t, "cas", "list_certificate", splitlayout.KindListResource,
			"NewCertificateListResource", "ids", "list-resources")

		frameworkNames := map[splitlayout.Kind]map[string]struct{}{
			splitlayout.KindListResource: {"alicloud_cas_certificate": {}},
		}
		report, exitCode := runCheck(modifiedDiff("website/docs/list-resources/cas_certificate.html.markdown"), frameworkNames, &schema.Provider{})

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (list resource documented consistently)", exitCode)
		}
		if report.Summary.FrameworkChecked != 1 || report.Summary.Passed != 1 {
			t.Errorf("frameworkChecked=%d passed=%d, want 1/1: the page under list-resources/ must reach the list-resource check",
				report.Summary.FrameworkChecked, report.Summary.Passed)
		}
	})
	t.Run("list fallback yields to a same-named SDKv2 resource", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeFrameworkKindTree(t, "ecs", "list_gadget", splitlayout.KindListResource,
			"NewGadgetListResource", "name_regex", "r")
		docsPath := filepath.Join("website", "docs", "r", "ecs_gadget.html.markdown")
		docsSrc := "# alicloud_ecs_gadget\n\n## Argument Reference\n\n* `name` - (Required) The name of the gadget.\n"
		if err := os.WriteFile(docsPath, []byte(docsSrc), 0644); err != nil {
			t.Fatal(err)
		}
		provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{
			"alicloud_ecs_gadget": {Schema: map[string]*schema.Schema{
				"name": {Type: schema.TypeString, Required: true},
			}},
		}}
		frameworkNames := map[splitlayout.Kind]map[string]struct{}{
			splitlayout.KindListResource: {"alicloud_ecs_gadget": {}},
		}

		report, exitCode := runCheck(modifiedDiff("website/docs/r/ecs_gadget.html.markdown"), frameworkNames, provider)

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (the SDKv2 resource owns the r/ page)", exitCode)
		}
		if report.Summary.FrameworkChecked != 0 {
			t.Errorf("frameworkChecked = %d, want 0: the list registration must not claim the SDKv2 resource's page",
				report.Summary.FrameworkChecked)
		}
		if report.Summary.Compared != 1 || report.Summary.Passed != 1 {
			t.Errorf("compared=%d passed=%d, want 1/1", report.Summary.Compared, report.Summary.Passed)
		}
	})
}

func TestRunDiffCheckListResourceImplAndDocsSameDiff(t *testing.T) {
	implPath := "alicloud/service/cas/list_certificate.go"
	docsPath := "website/docs/list-resources/cas_certificate.html.markdown"
	frameworkNames := map[splitlayout.Kind]map[string]struct{}{
		splitlayout.KindListResource: {"alicloud_cas_certificate": {}},
	}
	for _, tc := range []struct {
		desc string
		diff []string
	}{
		{"implementation file first", []string{implPath, docsPath}},
		{"docs page first", []string{docsPath, implPath}},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeFrameworkKindTree(t, "cas", "list_certificate", splitlayout.KindListResource,
				"NewCertificateListResource", "ids", "list-resources")

			report, exitCode := runCheck(modifiedDiff(tc.diff...), frameworkNames, &schema.Provider{})

			if exitCode != 0 {
				t.Fatalf("exitCode = %d, want 0 (the list resource is documented consistently)", exitCode)
			}
			if report.Summary.Entities != 1 {
				t.Errorf("entities = %d, want 1: the implementation and the docs page are one entity",
					report.Summary.Entities)
			}
			if report.Summary.FrameworkChecked != 1 {
				t.Errorf("frameworkChecked = %d, want 1: the entity must be compared once, not once per arrival kind",
					report.Summary.FrameworkChecked)
			}
			if report.Summary.Compared != 1 || report.Summary.Passed != 1 {
				t.Errorf("compared = %d, passed = %d, want 1 and 1", report.Summary.Compared, report.Summary.Passed)
			}
			if len(report.Summary.FailedNames) != 0 {
				t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
			}
		})
	}
	t.Run("docs page missing the attribute", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeFrameworkKindTree(t, "cas", "list_certificate", splitlayout.KindListResource,
			"NewCertificateListResource", "ids", "list-resources")
		if err := os.WriteFile(docsPath, []byte("# alicloud_cas_certificate\n\n## Argument Reference\n"), 0644); err != nil {
			t.Fatal(err)
		}

		report, exitCode := runCheck(modifiedDiff(implPath, docsPath), frameworkNames, &schema.Provider{})

		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1 (the page documents no attribute)", exitCode)
		}
		if report.Summary.Entities != 1 || report.Summary.Compared != 1 || report.Summary.Passed != 0 {
			t.Errorf("entities=%d compared=%d passed=%d, want 1/1/0: the defect is reported once",
				report.Summary.Entities, report.Summary.Compared, report.Summary.Passed)
		}
		if len(report.Summary.FailedNames) != 1 || report.Summary.FailedNames[0] != "alicloud_cas_certificate" {
			t.Errorf("failedNames = %v, want [alicloud_cas_certificate]", report.Summary.FailedNames)
		}
	})
}

func TestRunDiffCheckSDKv2FlatDataSourceImplAndDocsSameDiff(t *testing.T) {
	docsPath := "website/docs/d/widgets.html.markdown"
	for _, tc := range []struct {
		desc string
		diff []string
	}{
		{"implementation file first", []string{"alicloud/data_source_alicloud_widgets.go", docsPath}},
		{"docs page first", []string{docsPath, "alicloud/data_source_alicloud_widgets.go"}},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeFiles(t, map[string]string{
				docsPath: "# alicloud_widgets\n\n## Argument Reference\n\nThe following arguments are supported:\n\n* `name_regex` - (Optional) A regex string to filter widgets by name.\n",
			})
			provider := &schema.Provider{
				DataSourcesMap: map[string]*schema.Resource{
					"alicloud_widgets": {Schema: map[string]*schema.Schema{
						"name_regex": {Type: schema.TypeString, Optional: true},
					}},
				},
			}

			report, exitCode := runCheck(modifiedDiff(tc.diff...), map[splitlayout.Kind]map[string]struct{}{}, provider)

			if exitCode != 0 {
				t.Fatalf("exitCode = %d, want 0 (the data source is documented consistently)", exitCode)
			}
			if report.Summary.Entities != 1 {
				t.Errorf("entities = %d, want 1: the flat file and the docs page are one entity however they name it",
					report.Summary.Entities)
			}
			if report.Summary.Compared != 1 || report.Summary.Passed != 1 {
				t.Errorf("compared = %d, passed = %d, want 1 and 1", report.Summary.Compared, report.Summary.Passed)
			}
			if report.Summary.FrameworkChecked != 0 {
				t.Errorf("frameworkChecked = %d, want 0: the entity is SDKv2", report.Summary.FrameworkChecked)
			}
			if len(report.Summary.FailedNames) != 0 {
				t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
			}
		})
	}
}

const sdkv2SameNameEntity = "alicloud_actiontrail_global_events_storage_region"

const (
	sdkv2SameNameDocsRPath = "website/docs/r/actiontrail_global_events_storage_region.html.markdown"
	sdkv2SameNameDocsDPath = "website/docs/d/actiontrail_global_events_storage_region.html.markdown"
)

func sdkv2SameNameProvider() *schema.Provider {
	return &schema.Provider{
		ResourcesMap: map[string]*schema.Resource{
			sdkv2SameNameEntity: {Schema: map[string]*schema.Schema{
				"actiontrail_name": {Type: schema.TypeString, Required: true},
				"storage_region":   {Type: schema.TypeString, Required: true},
			}},
		},
		DataSourcesMap: map[string]*schema.Resource{
			sdkv2SameNameEntity: {Schema: map[string]*schema.Schema{
				"storage_region": {Type: schema.TypeString, Optional: true},
				"output_file":    {Type: schema.TypeString, Optional: true},
			}},
		},
	}
}

const sdkv2SameNameDocsR = "# alicloud_actiontrail_global_events_storage_region\n\n## Argument Reference\n\nThe following arguments are supported:\n\n* `actiontrail_name` - (Required) The name of the actiontrail.\n* `storage_region` - (Required) The region storing the events.\n"

const sdkv2SameNameDocsRMissingField = "# alicloud_actiontrail_global_events_storage_region\n\n## Argument Reference\n\nThe following arguments are supported:\n\n* `actiontrail_name` - (Required) The name of the actiontrail.\n"

const sdkv2SameNameDocsD = "# alicloud_actiontrail_global_events_storage_region\n\nThis data source provides the global events storage region.\n\n## Argument Reference\n\nThe following arguments are supported:\n\n* `storage_region` - (Optional) The region storing the events.\n* `output_file` - (Optional) The output file path.\n"

const sdkv2SameNameDocsDWrongField = "# alicloud_actiontrail_global_events_storage_region\n\nThis data source provides the global events storage region.\n\n## Argument Reference\n\nThe following arguments are supported:\n\n* `storage_region` - (Optional) The region storing the events.\n* `actiontrail_name` - (Required) The name of the actiontrail.\n"

func writeSDKv2SameNameDocs(t *testing.T, docsR, docsD string) {
	t.Helper()
	files := map[string]string{}
	if docsR != "" {
		files[sdkv2SameNameDocsRPath] = docsR
	}
	if docsD != "" {
		files[sdkv2SameNameDocsDPath] = docsD
	}
	writeFiles(t, files)
}

func TestRunDiffCheckSDKv2SameNameKindDispatch(t *testing.T) {
	t.Run("touched d page consistent", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSDKv2SameNameDocs(t, sdkv2SameNameDocsR, sdkv2SameNameDocsD)

		report, exitCode := runCheck(modifiedDiff(sdkv2SameNameDocsDPath), map[splitlayout.Kind]map[string]struct{}{}, sdkv2SameNameProvider())

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (the touched d/ page matches the data source)", exitCode)
		}
		if report.Summary.Entities != 1 || report.Summary.Compared != 1 || report.Summary.Passed != 1 {
			t.Errorf("entities=%d compared=%d passed=%d, want 1/1/1: the d/ page checks the data source alone",
				report.Summary.Entities, report.Summary.Compared, report.Summary.Passed)
		}
		if report.Summary.FrameworkChecked != 0 {
			t.Errorf("frameworkChecked = %d, want 0: the pair is SDKv2", report.Summary.FrameworkChecked)
		}
	})
	t.Run("touched d page with a wrong field fails", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSDKv2SameNameDocs(t, sdkv2SameNameDocsR, sdkv2SameNameDocsDWrongField)

		report, exitCode := runCheck(modifiedDiff(sdkv2SameNameDocsDPath), map[splitlayout.Kind]map[string]struct{}{}, sdkv2SameNameProvider())

		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1 (actiontrail_name is not an argument of the data source)", exitCode)
		}
		if report.Summary.Entities != 1 || report.Summary.Compared != 1 || report.Summary.Passed != 0 {
			t.Errorf("entities=%d compared=%d passed=%d, want 1/1/0: the d/ page must be the page compared",
				report.Summary.Entities, report.Summary.Compared, report.Summary.Passed)
		}
		if len(report.Summary.FailedNames) != 1 || report.Summary.FailedNames[0] != sdkv2SameNameEntity {
			t.Errorf("failedNames = %v, want [%s]", report.Summary.FailedNames, sdkv2SameNameEntity)
		}
	})
	t.Run("untouched r page defect does not bleed into the d check", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSDKv2SameNameDocs(t, sdkv2SameNameDocsRMissingField, sdkv2SameNameDocsD)

		report, exitCode := runCheck(modifiedDiff(sdkv2SameNameDocsDPath), map[splitlayout.Kind]map[string]struct{}{}, sdkv2SameNameProvider())

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (only the d/ page is in the diff and it is consistent)", exitCode)
		}
		if report.Summary.Compared != 1 || report.Summary.Passed != 1 {
			t.Errorf("compared = %d, passed = %d, want 1 and 1: the check reads the d/ page, not the r/ one",
				report.Summary.Compared, report.Summary.Passed)
		}
	})
	t.Run("touched r page with a wrong field fails", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSDKv2SameNameDocs(t, sdkv2SameNameDocsRMissingField, sdkv2SameNameDocsD)

		report, exitCode := runCheck(modifiedDiff(sdkv2SameNameDocsRPath), map[splitlayout.Kind]map[string]struct{}{}, sdkv2SameNameProvider())

		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1 (storage_region is undocumented on the r/ page)", exitCode)
		}
		if len(report.Summary.FailedNames) != 1 || report.Summary.FailedNames[0] != sdkv2SameNameEntity {
			t.Errorf("failedNames = %v, want [%s]", report.Summary.FailedNames, sdkv2SameNameEntity)
		}
	})
	t.Run("both pages in the diff", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSDKv2SameNameDocs(t, sdkv2SameNameDocsR, sdkv2SameNameDocsD)

		report, exitCode := runCheck(modifiedDiff(sdkv2SameNameDocsRPath, sdkv2SameNameDocsDPath), map[splitlayout.Kind]map[string]struct{}{}, sdkv2SameNameProvider())

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (both entities documented consistently)", exitCode)
		}
		if report.Summary.Entities != 2 || report.Summary.Compared != 2 || report.Summary.Passed != 2 {
			t.Errorf("entities=%d compared=%d passed=%d, want 2/2/2: the same-named pair is two entities",
				report.Summary.Entities, report.Summary.Compared, report.Summary.Passed)
		}
	})
}

func TestRunDiffCheckSDKv2DataSourceOnlyBothPages(t *testing.T) {
	provider := &schema.Provider{
		DataSourcesMap: map[string]*schema.Resource{
			"alicloud_widgets": {Schema: map[string]*schema.Schema{
				"name_regex": {Type: schema.TypeString, Optional: true},
			}},
		},
	}
	docsD := "website/docs/d/widgets.html.markdown"
	docsR := "website/docs/r/widgets.html.markdown"
	pages := map[string]string{
		docsD: "# alicloud_widgets\n\nThis data source provides the widgets.\n\n## Argument Reference\n\nThe following arguments are supported:\n\n* `name_regex` - (Optional) A regex string to filter widgets by name.\n",
		docsR: "# alicloud_widgets\n\n## Argument Reference\n\nThe following arguments are supported:\n\n* `bogus_field` - (Optional) Not an argument of the data source.\n",
	}
	for _, tc := range []struct {
		desc string
		diff []string
	}{
		{"r page first", []string{docsR, docsD}},
		{"d page first", []string{docsD, docsR}},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeFiles(t, pages)

			report, exitCode := runCheck(modifiedDiff(tc.diff...), map[splitlayout.Kind]map[string]struct{}{}, provider)

			if exitCode != 0 {
				t.Fatalf("exitCode = %d, want 0 (the entity's own d/ page is consistent)", exitCode)
			}
			if report.Summary.Entities != 1 || report.Summary.Compared != 1 || report.Summary.Passed != 1 {
				t.Errorf("entities=%d compared=%d passed=%d, want 1/1/1: the fallback settles both arrivals on one data source identity",
					report.Summary.Entities, report.Summary.Compared, report.Summary.Passed)
			}
			if report.Summary.FrameworkChecked != 0 {
				t.Errorf("frameworkChecked = %d, want 0: the entity is SDKv2", report.Summary.FrameworkChecked)
			}
			if len(report.Summary.FailedNames) != 0 {
				t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
			}
		})
	}
}

func TestRunDiffCheckDocsPageUnclassifiableFails(t *testing.T) {
	t.Chdir(t.TempDir())
	deepPath := "vendor/website/docs/r/orphan.html.markdown"

	report, exitCode := runCheck(modifiedDiff(deepPath), map[splitlayout.Kind]map[string]struct{}{}, &schema.Provider{})

	if exitCode != 1 {
		t.Fatalf("exitCode = %d, want 1 (the page is in the diff and cannot be classified)", exitCode)
	}
	if report.Summary.Entities != 0 {
		t.Errorf("entities = %d, want 0: an unclassifiable page is not a checked entity", report.Summary.Entities)
	}
	if len(report.Summary.FailedNames) != 1 || report.Summary.FailedNames[0] != deepPath {
		t.Errorf("failedNames = %v, want [%s]", report.Summary.FailedNames, deepPath)
	}
}

func TestRunDiffCheckFrameworkFlatFilePrefersRegistration(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFrameworkKindTree(t, "widget", "resource_gadget", splitlayout.KindResource,
		"NewGadgetResource", "name", "r")
	frameworkNames := map[splitlayout.Kind]map[string]struct{}{
		splitlayout.KindResource: {"alicloud_widget_gadget": {}},
	}

	report, exitCode := runCheck(modifiedDiff("alicloud/resource_alicloud_widget_gadget.go"), frameworkNames, &schema.Provider{})

	if exitCode != 0 {
		t.Fatalf("exitCode = %d, want 0 (the entity compares against its registered implementation)", exitCode)
	}
	if report.Summary.FrameworkChecked != 1 || report.Summary.Compared != 1 || report.Summary.Passed != 1 {
		t.Errorf("frameworkChecked=%d compared=%d passed=%d, want 1/1/1",
			report.Summary.FrameworkChecked, report.Summary.Compared, report.Summary.Passed)
	}
	if len(report.Summary.FailedNames) != 0 {
		t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
	}
}

func TestRunDiffCheckDispatchFallbackOnlyForListResources(t *testing.T) {
	t.Run("cross-dialect same name stays SDKv2", func(t *testing.T) {
		t.Chdir(t.TempDir())
		serviceDir := filepath.Join("alicloud", "service", "gadget")
		registerSrc := "package gadget\n\nfunc ServicePackage() conns.ServicePackage {\n	return conns.ServicePackage{\n		SDKResources: []conns.SDKResource{\n			{\n				TypeName: \"alicloud_gadget\",\n				Factory:  resourceGadget,\n			},\n		},\n		EphemeralResources: []conns.EphemeralResource{\n			{\n				TypeName: \"alicloud_gadget\",\n				Factory:  NewGadgetEphemeralResource,\n			},\n		},\n	}\n}\n"
		writeFiles(t, map[string]string{
			filepath.Join(serviceDir, "register.go"):                      registerSrc,
			filepath.Join(serviceDir, "resource_gadget.go"):               "package gadget\n\nfunc resourceGadget() *schema.Resource { return nil }\n",
			filepath.Join(serviceDir, "ephemeral_gadget.go"):              "package gadget\n\nfunc NewGadgetEphemeralResource() *entity { return nil }\n\nfunc schemaDecl() map[string]schema.Attribute {\n	return map[string]schema.Attribute{\n		\"payload\": schema.StringAttribute{Optional: true},\n	}\n}\n",
			filepath.Join("website", "docs", "r", "gadget.html.markdown"): "# alicloud_gadget\n\n## Argument Reference\n\n* `name` - (Required) The name of the gadget.\n",
		})
		provider := &schema.Provider{
			ResourcesMap: map[string]*schema.Resource{
				"alicloud_gadget": {Schema: map[string]*schema.Schema{
					"name": {Type: schema.TypeString, Required: true},
				}},
			},
		}
		frameworkNames := map[splitlayout.Kind]map[string]struct{}{
			splitlayout.KindEphemeral: {"alicloud_gadget": {}},
		}

		report, exitCode := runCheck(modifiedDiff("alicloud/service/gadget/resource_gadget.go"), frameworkNames, provider)

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (the SDKv2 resource is documented consistently)", exitCode)
		}
		if report.Summary.Entities != 1 || report.Summary.Compared != 1 || report.Summary.Passed != 1 {
			t.Errorf("entities=%d compared=%d passed=%d, want 1/1/1: the SDKv2 entity is checked once",
				report.Summary.Entities, report.Summary.Compared, report.Summary.Passed)
		}
		if report.Summary.FrameworkChecked != 0 {
			t.Errorf("frameworkChecked = %d, want 0: the ephemeral registration must not claim the SDKv2 resource's arrival",
				report.Summary.FrameworkChecked)
		}
		if len(report.Summary.FailedNames) != 0 {
			t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
		}
	})
	t.Run("docs page naming an unregistered kind fails", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeFrameworkKindTree(t, "gizmo", "resource_thing", splitlayout.KindResource,
			"NewThingResource", "name", "r")
		frameworkNames := map[splitlayout.Kind]map[string]struct{}{
			splitlayout.KindResource: {"alicloud_gizmo_thing": {}},
		}

		report, exitCode := runCheck(modifiedDiff("website/docs/d/gizmo_thing.html.markdown"), frameworkNames, &schema.Provider{})

		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1 (the d/ page documents no data source)", exitCode)
		}
		if report.Summary.Unresolved != 1 {
			t.Errorf("unresolved = %d, want 1: the name must reach the SDKv2 path and be reported missing", report.Summary.Unresolved)
		}
		if len(report.Summary.FailedNames) != 1 || report.Summary.FailedNames[0] != "alicloud_gizmo_thing" {
			t.Errorf("failedNames = %v, want [alicloud_gizmo_thing]", report.Summary.FailedNames)
		}
	})
}

func writeFrameworkKindTree(t *testing.T, product, stem string, kind splitlayout.Kind, factory, attribute, docsDir string) {
	t.Helper()
	typeName := "alicloud_" + product + "_" + strings_TrimPrefixList(stem)
	typeBase := product + "_" + strings_TrimPrefixList(stem)
	serviceDir := filepath.Join("alicloud", "service", product)
	registerSrc := "package " + product + "\n\nfunc ServicePackage() conns.ServicePackage {\n	return conns.ServicePackage{\n		Name: " + `"` + title(product) + `"` + ",\n		" + kindField(kind) + ": []conns." + kindInterface(kind) + "{\n			{\n				TypeName: " + `"` + typeName + `"` + ",\n				Factory:  " + factory + ",\n			},\n		},\n	}\n}\n"
	implSrc := "package " + product + "\n\nfunc " + factory + "() *entity { return nil }\n\nfunc schemaDecl() map[string]schema.Attribute {\n	return map[string]schema.Attribute{\n		" + `"` + attribute + `"` + ": schema.StringAttribute{Optional: true},\n	}\n}\n"
	docsSrc := "# " + typeName + "\n\n## Argument Reference\n\n* `" + attribute + "` - (Optional) The " + attribute + " of the " + product + ".\n"
	writeFiles(t, map[string]string{
		filepath.Join(serviceDir, "register.go"):                             registerSrc,
		filepath.Join(serviceDir, stem+".go"):                                implSrc,
		filepath.Join("website", "docs", docsDir, typeBase+".html.markdown"): docsSrc,
	})
}

func strings_TrimPrefixList(stem string) string {
	for _, prefix := range []string{"ephemeral_", "list_", "action_", "resource_", "data_source_"} {
		if len(stem) > len(prefix) && stem[:len(prefix)] == prefix {
			return stem[len(prefix):]
		}
	}
	return stem
}

func title(product string) string {
	if product == "" {
		return product
	}
	return string(rune(product[0]-32)) + product[1:]
}

func kindField(kind splitlayout.Kind) string {
	switch kind {
	case splitlayout.KindResource:
		return "Resources"
	case splitlayout.KindDataSource:
		return "DataSources"
	case splitlayout.KindEphemeral:
		return "EphemeralResources"
	case splitlayout.KindListResource:
		return "ListResources"
	case splitlayout.KindAction:
		return "Actions"
	}
	return ""
}

func kindInterface(kind splitlayout.Kind) string {
	switch kind {
	case splitlayout.KindResource:
		return "Resource"
	case splitlayout.KindDataSource:
		return "DataSource"
	case splitlayout.KindEphemeral:
		return "EphemeralResource"
	case splitlayout.KindListResource:
		return "ListResource"
	case splitlayout.KindAction:
		return "Action"
	}
	return ""
}

func TestRunDiffCheckDeletedDocsPage(t *testing.T) {
	t.Run("entity still registered", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeSameNameConsistencyTree(t, sameNameRegisterResourceFirst, sameNameDocsR, sameNameDocsD)

		report, exitCode := runCheck(deletedDiff(sameNameDocsRPath), sameNameFrameworkNames(), &schema.Provider{})

		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1 (page deleted while the entity is registered)", exitCode)
		}
		if len(report.Summary.FailedNames) != 1 || report.Summary.FailedNames[0] != sameNameEntity {
			t.Errorf("failedNames = %v, want [%s]", report.Summary.FailedNames, sameNameEntity)
		}
	})
	t.Run("data source page renamed while same-named resource remains", func(t *testing.T) {
		t.Chdir(t.TempDir())

		provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{
			sameNameEntity: {},
		}}
		report, exitCode := runCheck(deletedDiff(sameNameDocsDPath), map[splitlayout.Kind]map[string]struct{}{}, provider)

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (a resource registration must not block a data source page rename)", exitCode)
		}
		if len(report.Summary.FailedNames) != 0 {
			t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
		}
	})
	t.Run("data source still registered", func(t *testing.T) {
		t.Chdir(t.TempDir())

		provider := &schema.Provider{DataSourcesMap: map[string]*schema.Resource{
			sameNameEntity: {},
		}}
		report, exitCode := runCheck(deletedDiff(sameNameDocsDPath), map[splitlayout.Kind]map[string]struct{}{}, provider)

		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1 (the data source page is deleted while the data source is registered)", exitCode)
		}
		if len(report.Summary.FailedNames) != 1 || report.Summary.FailedNames[0] != sameNameEntity {
			t.Errorf("failedNames = %v, want [%s]", report.Summary.FailedNames, sameNameEntity)
		}
	})
	t.Run("entity removed with its page", func(t *testing.T) {
		t.Chdir(t.TempDir())

		report, exitCode := runCheck(deletedDiff("website/docs/r/gone_entity.html.markdown"), map[splitlayout.Kind]map[string]struct{}{}, &schema.Provider{})

		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0 (entity and page are both gone)", exitCode)
		}
		if len(report.Summary.FailedNames) != 0 {
			t.Errorf("failedNames = %v, want none", report.Summary.FailedNames)
		}
	})
}

func TestRunDiffCheckDuplicateArguments(t *testing.T) {
	for _, tc := range []struct {
		name           string
		computed       bool
		wantDuplicates int
	}{
		{name: "optional computed", computed: true, wantDuplicates: 0},
		{name: "optional only", computed: false, wantDuplicates: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			docsPath := "website/docs/r/widget.html.markdown"
			docs := "## Argument Reference\n\n" +
				"* `name` - (Optional, Computed) The name.\n" +
				"## Attributes Reference\n\n" +
				"* `id` - The ID.\n" +
				"* `name` - The name.\n"
			writeFiles(t, map[string]string{docsPath: docs})
			provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{
				"alicloud_widget": {Schema: map[string]*schema.Schema{
					"name": {Type: schema.TypeString, Optional: true, Computed: tc.computed},
				}},
			}}

			report, exitCode := runCheck(modifiedDiff(docsPath), map[splitlayout.Kind]map[string]struct{}{}, provider)

			if exitCode != 0 {
				t.Fatalf("exitCode = %d, want 0", exitCode)
			}
			if report.Summary.Duplicates != tc.wantDuplicates {
				t.Errorf("duplicates = %d, want %d", report.Summary.Duplicates, tc.wantDuplicates)
			}
		})
	}
}

func TestDeletedFileEntities(t *testing.T) {
	if got := entityFromDocsPage("website/docs/r/slb_listener.html.markdown"); got != "alicloud_slb_listener" {
		t.Errorf("entityFromDocsPage = %q, want alicloud_slb_listener", got)
	}
	if got := entityFromDocsPage("website/docs/d/elasticsearch_instances.html.markdown"); got != "alicloud_elasticsearch_instances" {
		t.Errorf("entityFromDocsPage = %q, want alicloud_elasticsearch_instances", got)
	}
}

func TestResolveMode(t *testing.T) {
	cases := []struct {
		name    string
		opts    Options
		want    doccheck.Mode
		wantErr bool
	}{
		{"empty with no diff defaults to all", Options{}, doccheck.ModeAll, false},
		{"diff file selects diff", Options{DiffFile: "x.diff"}, doccheck.ModeDiff, false},
		{"base head selects diff", Options{Base: "a", Head: "b"}, doccheck.ModeDiff, false},
		{"all with diff inputs errors", Options{Mode: doccheck.ModeAll, DiffFile: "x.diff"}, "", true},
		{"diff without inputs errors", Options{Mode: doccheck.ModeDiff}, "", true},
		{"diff file and base head conflict", Options{DiffFile: "x.diff", Base: "a", Head: "b"}, "", true},
		{"unknown mode errors", Options{Mode: doccheck.Mode("bogus")}, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveMode(tc.opts)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tc.wantErr)
			}
			if err == nil && got != tc.want {
				t.Errorf("mode = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRunModeAll(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFiles(t, map[string]string{
		"website/docs/r/widget.html.markdown":  "# alicloud_widget\n\n## Argument Reference\n\n* `name` - (Required) The name of the widget.\n",
		"website/docs/d/widgets.html.markdown": "# alicloud_widgets\n\n## Argument Reference\n\n* `name_regex` - (Optional) A regex string to filter widgets by name.\n",
	})
	provider := &schema.Provider{
		ResourcesMap: map[string]*schema.Resource{
			"alicloud_widget": {Schema: map[string]*schema.Schema{
				"name": {Type: schema.TypeString, Required: true},
			}},
		},
		DataSourcesMap: map[string]*schema.Resource{
			"alicloud_widgets": {Schema: map[string]*schema.Schema{
				"name_regex": {Type: schema.TypeString, Optional: true},
			}},
		},
	}
	owner := NewSDKv2Owner(map[splitlayout.Kind]map[string]struct{}{}, provider)
	rep, err := Run(owner, Options{Mode: doccheck.ModeAll})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if rep.Mode != doccheck.ModeAll {
		t.Errorf("mode = %q, want %q", rep.Mode, doccheck.ModeAll)
	}
	if rep.Summary.Entities != 2 || rep.Summary.Passed != 2 {
		t.Errorf("entities=%d passed=%d, want 2/2", rep.Summary.Entities, rep.Summary.Passed)
	}
	if code := ExitCode(rep); code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
}

func TestRunDiffFile(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFiles(t, map[string]string{
		"website/docs/r/widget.html.markdown": "# alicloud_widget\n\n## Argument Reference\n\n* `name` - (Required) The name of the widget.\n",
	})
	diffFile := filepath.Join(t.TempDir(), "change.diff")
	diffSrc := "diff --git a/website/docs/r/widget.html.markdown b/website/docs/r/widget.html.markdown\n" +
		"--- a/website/docs/r/widget.html.markdown\n" +
		"+++ b/website/docs/r/widget.html.markdown\n" +
		"@@ -1,1 +1,1 @@\n" +
		"-# alicloud_widget\n" +
		"+# alicloud_widget\n"
	if err := os.WriteFile(diffFile, []byte(diffSrc), 0644); err != nil {
		t.Fatal(err)
	}
	provider := &schema.Provider{
		ResourcesMap: map[string]*schema.Resource{
			"alicloud_widget": {Schema: map[string]*schema.Schema{
				"name": {Type: schema.TypeString, Required: true},
			}},
		},
	}
	owner := NewSDKv2Owner(map[splitlayout.Kind]map[string]struct{}{}, provider)
	rep, err := Run(owner, Options{Mode: doccheck.ModeDiff, DiffFile: diffFile})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if rep.Mode != doccheck.ModeDiff {
		t.Errorf("mode = %q, want %q", rep.Mode, doccheck.ModeDiff)
	}
	if rep.Summary.Entities != 1 || rep.Summary.Passed != 1 {
		t.Errorf("entities=%d passed=%d, want 1/1", rep.Summary.Entities, rep.Summary.Passed)
	}
}

func TestRunSetupErrors(t *testing.T) {
	owner := NewSDKv2Owner(map[splitlayout.Kind]map[string]struct{}{}, &schema.Provider{})
	for _, tc := range []struct {
		name string
		opts Options
	}{
		{"all combined with diff", Options{Mode: doccheck.ModeAll, DiffFile: "x.diff"}},
		{"diff without inputs", Options{Mode: doccheck.ModeDiff}},
		{"missing diff file", Options{Mode: doccheck.ModeDiff, DiffFile: filepath.Join(t.TempDir(), "absent.diff")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Run(owner, tc.opts); err == nil {
				t.Fatal("expected a setup error")
			}
		})
	}
}

func TestWriteTextAndExitCode(t *testing.T) {
	rep := &Report{
		Mode: doccheck.ModeAll,
		Results: []doccheck.Result{
			{Rule: RuleID, Path: "website/docs/r/widget.html.markdown", Line: 5, Severity: doccheck.SeverityError, Message: "'name' is not found in the docs"},
			{Rule: RuleID, Path: "website/docs/r/widget.html.markdown", Line: 9, Severity: doccheck.SeverityWarning, Message: "'name' has been set in the `## Argument Reference` and it should be removed from `## Attributes Reference`"},
		},
		Summary: Summary{Entities: 1, Compared: 1, Duplicates: 1, FailedNames: []string{"alicloud_widget"}},
	}
	rep.finalize()
	if rep.Summary.Errors != 1 || rep.Summary.Warnings != 1 || rep.Summary.Failed != 1 {
		t.Errorf("summary = %+v, want errors=1 warnings=1 failed=1", rep.Summary)
	}
	if code := ExitCode(rep); code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if code := ExitCode(nil); code != 2 {
		t.Errorf("nil report exit code = %d, want 2", code)
	}
	var buf bytes.Buffer
	WriteText(&buf, rep)
	out := buf.String()
	for _, want := range []string{
		"website/docs/r/widget.html.markdown:5: error [doc/consistency] 'name' is not found in the docs",
		"doccheck-consistency summary: mode=all entities=1 compared=1 passed=0 failed=1",
		"warning: 1 attribute(s) are documented in both the `## Argument Reference` and the `## Attributes Reference`; remove them from the latter",
		"failed entities: alicloud_widget",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n%s", want, out)
		}
	}
	if rep.Results[0].Line != 5 || rep.Results[1].Line != 9 {
		t.Errorf("finalize must sort results by line, got %+v", rep.Results)
	}
	var jsonBuf bytes.Buffer
	if err := WriteJSON(&jsonBuf, rep); err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}
	if !strings.HasSuffix(jsonBuf.String(), "\n") {
		t.Error("WriteJSON must end with a newline")
	}
}
