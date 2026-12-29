package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func fixture(t *testing.T, sources map[string]string) *snapshot {
	t.Helper()
	s := &snapshot{decls: map[string]*declaration{}, files: map[string]bool{}, assets: map[string]string{}}
	for file, source := range sources {
		s.files[file] = true
		if strings.HasSuffix(file, ".go") {
			if err := parseSource(s, file, []byte(source)); err != nil {
				t.Fatal(err)
			}
		} else {
			s.assets[file] = source
		}
	}
	return s
}

func TestAccScopeAccountSites(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/account_test.go"
	const source = `package demo
import at "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
import other "example.com/not-provider"
type AccountSite string
const IntlSite = AccountSite("International")
func testAccPreCheckWithAccountSiteType(t *testing.T, site AccountSite) {
	at.PreCheckWithAccountSiteType(t, at.AccountSite(site))
}
func TestAccDomestic(t *testing.T) { at.PreCheckWithAccountSiteType(t, at.DomesticSite) }
func TestAccDeclared(t *testing.T) { run(func() { at.PreCheckWithAccountSiteType(t, at.IntlSite) }) }
func TestAccLegacy(t *testing.T) { testAccPreCheckWithAccountSiteType(t, IntlSite) }
func TestAccIntlRegion(t *testing.T) { other.PreCheckWithAccountSiteType(t, other.IntlSite) }
func TestUnitAccountSite(t *testing.T) { at.PreCheckWithAccountSiteType(t, at.IntlSite) }
`
	before := fixture(t, map[string]string{file: "package demo"})
	scope := selectScope(before, fixture(t, map[string]string{file: source}), []string{file})
	wantCases := []string{"TestAccDeclared", "TestAccDomestic", "TestAccIntlRegion", "TestAccLegacy"}
	if !reflect.DeepEqual(scope.Packages[dir], wantCases) || len(scope.Blocked) != 0 {
		t.Fatalf("unexpected scope: %+v", scope)
	}
	if want := []string{"TestAccDeclared", "TestAccLegacy"}; !reflect.DeepEqual(scope.InternationalCases[dir], want) {
		t.Fatalf("international cases = %v, want %v", scope.InternationalCases[dir], want)
	}
	for _, check := range []string{
		"at.PreCheckWithAccountSiteType(t, selectedSite())",
		"at.PreCheckWithAccountSiteType(t, at.DomesticSite); at.PreCheckWithAccountSiteType(t, at.IntlSite)",
	} {
		after := fixture(t, map[string]string{file: source + "func TestAccUnknown(t *testing.T) { " + check + " }"})
		scope := selectScope(before, after, []string{file})
		if len(scope.Blocked) != 1 || !reflect.DeepEqual(scope.Blocked, scope.AccOnlyBlockers) ||
			!strings.Contains(scope.Blocked[0], "Cannot determine AccTest account site for "+file+":TestAccUnknown") {
			t.Fatalf("unexpected scope for %s: %+v", check, scope)
		}
	}
}

func TestAccScopePackageAccountSites(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/account_test.go"
	const aliasFile = dir + "/compat_enums_test.go"
	const helperFile = dir + "/precheck_test.go"
	const aliases = `package demo
import "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
var DomesticSite = acctest.DomesticSite
const internationalSite = acctest.IntlSite
`
	const helpers = `package demo
import at "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
const helperSite = internationalSite
func preCheck(t *testing.T) { configure(t) }
func configure(t *testing.T) {
	if t == nil { preCheck(t) }
	at.PreCheckWithAccountSiteType(t, helperSite)
}
func callback() { at.PreCheckWithAccountSiteType(nil, internationalSite) }
func dynamic(t *testing.T) { at.PreCheckWithAccountSiteType(t, selectedSite()) }
`
	const cases = `package demo
import at "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
func TestAccAlias(t *testing.T) { at.PreCheckWithAccountSiteType(t, DomesticSite) }
func TestAccHelper(t *testing.T) { run(TestCase{PreCheck: func() { preCheck(t) }}) }
func TestAccCallback(t *testing.T) { run(TestCase{PreCheck: callback}) }
func TestAccDefault(t *testing.T) {}
`
	before := fixture(t, map[string]string{file: "package demo", aliasFile: aliases, helperFile: helpers})
	check := func(source string) accScope {
		after := fixture(t, map[string]string{file: source, aliasFile: aliases, helperFile: helpers})
		return selectScope(before, after, []string{file})
	}
	scope := check(cases)
	if want := []string{"TestAccAlias", "TestAccCallback", "TestAccDefault", "TestAccHelper"}; !reflect.DeepEqual(scope.Packages[dir], want) || len(scope.Blocked) != 0 {
		t.Fatalf("unexpected scope: %+v", scope)
	}
	if want := []string{"TestAccCallback", "TestAccHelper"}; !reflect.DeepEqual(scope.InternationalCases[dir], want) {
		t.Fatalf("international cases = %v, want %v", scope.InternationalCases[dir], want)
	}
	for _, body := range []string{"dynamic(t)", "at.PreCheckWithAccountSiteType(t, DomesticSite); preCheck(t)"} {
		scope := check(cases + "func TestAccUnresolved(t *testing.T) { " + body + " }")
		if len(scope.Blocked) != 1 || !reflect.DeepEqual(scope.Blocked, scope.AccOnlyBlockers) ||
			!strings.Contains(scope.Blocked[0], "TestAccUnresolved") {
			t.Fatalf("unexpected scope for %s: %+v", body, scope)
		}
	}
	for _, body := range []string{"DomesticSite = at.IntlSite", "_ = &DomesticSite"} {
		writes := helpers + "func override() { " + body + " }"
		before := fixture(t, map[string]string{file: "package demo", aliasFile: aliases, helperFile: writes})
		after := fixture(t, map[string]string{file: cases, aliasFile: aliases, helperFile: writes})
		scope := selectScope(before, after, []string{file})
		if len(scope.AccOnlyBlockers) != 1 || !strings.Contains(scope.AccOnlyBlockers[0], "TestAccAlias") {
			t.Fatalf("unexpected scope for %s: %+v", body, scope)
		}
	}
}

func TestAccScopeChangedTestAndTransitiveHelper(t *testing.T) {
	file := "alicloud/service/demo/resource_demo_test.go"
	old := `package demo_test
import "fmt"
func TestAccDemo_basic(t *testing.T) { config() }
func TestAccDemo_complete(t *testing.T) { unrelated() }
func config() string { return wrapper() }
func wrapper() string { return fmt.Sprintf("old") }
func unrelated() string { return "fixed" }
func TestUnitDemo(t *testing.T) { unrelated() }
`
	for _, tc := range []struct {
		name, source string
		want         []string
	}{
		{"one test", strings.Replace(old, "config() }", "config(); check() }", 1), []string{"TestAccDemo_basic"}},
		{"transitive helper", strings.Replace(old, `Sprintf("old")`, `Sprintf("new")`, 1), []string{"TestAccDemo_basic"}},
		{"unit only", strings.Replace(old, "func TestUnitDemo(t *testing.T) { unrelated() }", "func TestUnitDemo(t *testing.T) { unrelated(); check() }", 1), nil},
		{"comment only", old + "// ordinary comment\n", nil},
		{"new import for new test", strings.Replace(old, "import \"fmt\"", "import (\"fmt\"; \"os\")", 1) + "func TestAccDemo_new(t *testing.T) { os.Getenv(\"TEST\") }", []string{"TestAccDemo_new"}},
		{"test-like factory variable", old + "\nvar TestAccFactories = factory()\nfunc factory() int { return 1 }\nfunc TestUnitFactories(t *testing.T) { use(TestAccFactories) }\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := selectScope(fixture(t, map[string]string{file: old}), fixture(t, map[string]string{file: tc.source}), []string{file})
			if !reflect.DeepEqual(result.Packages["alicloud/service/demo"], tc.want) || len(result.Blocked) != 0 {
				t.Fatalf("unexpected scope: %+v", result)
			}
		})
	}
}

func TestAccScopeUnusedPrivateTestFunction(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/data_source_demo_test.go"
	const helper = "\nfunc privateHelper() { use(\"old\") }"
	const base = "package demo\nfunc TestAccDemo(t *testing.T) {}"
	for _, tc := range []struct {
		name, before, after string
		wantTest, blocked   bool
	}{
		{"added alongside new AccTest", "package demo", base + helper, true, false},
		{"edited", base + helper, base + strings.Replace(helper, "old", "new", 1), false, false},
		{"removed", base + helper, base, false, false},
		{"old caller", strings.Replace(base, "{}", "{ privateHelper() }", 1) + helper, base, true, false},
		{"function value caller", base + helper, strings.Replace(base, "{}", "{ use(privateHelper) }", 1) + helper, true, false},
		{"reference without a test", base, base + helper + "\nvar callback = privateHelper", true, false},
		{"method", base, base + "\ntype mock struct{}\nfunc (mock) privateHelper() {}", true, false},
		{"initializer", base, base + "\nvar config = loadConfig()", true, false},
		{"directive", base, base + "\n  //go:noinline" + helper, true, true},
		{"unresolved receiver", base, base + "\ntype mock struct{}\nfunc (mock) call() {}\nfunc TestAccMock(t *testing.T) { makeMock().call() }", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := selectScope(fixture(t, map[string]string{file: tc.before}),
				fixture(t, map[string]string{file: tc.after}), []string{file})
			gotTest := false
			for _, name := range result.Packages[dir] {
				gotTest = gotTest || name == "TestAccDemo"
			}
			if gotTest != tc.wantTest || (len(result.Blocked) != 0) != tc.blocked {
				t.Fatalf("unexpected scope: %+v", result)
			}
		})
	}
}

func TestAccScopeServiceAndImplementation(t *testing.T) {
	files := map[string]string{
		"alicloud/service/demo/service_demo.go": `package demo
type DemoService struct{}
func (s DemoService) DescribeDemo() string { return "old" }
func (s DemoService) DescribeOther() string { return "unrelated" }`,
		"alicloud/service/demo/resource_demo.go": `package demo
func resourceDemo() { resourceReadDemo() }
func resourceReadDemo() { s := DemoService{}; s.DescribeDemo() }`,
		"alicloud/service/demo/resource_other.go": `package demo
func resourceOther() { s := DemoService{}; s.DescribeOther() }`,
		"alicloud/service/demo/resource_demo_test.go": `package demo_test
func TestAccDemo_basic(t *testing.T) {}
func TestAccDemo_complete(t *testing.T) {}`,
		"alicloud/service/demo/resource_other_test.go": `package demo_test
func TestAccOther_basic(t *testing.T) {}`,
	}
	before := fixture(t, files)
	file := "alicloud/service/demo/service_demo.go"
	files[file] = strings.Replace(files[file], `"old"`, `"new"`, 1)
	result := selectScope(before, fixture(t, files), []string{file})
	if !reflect.DeepEqual(result.Packages["alicloud/service/demo"], []string{"TestAccDemo_basic", "TestAccDemo_complete"}) || len(result.Blocked) != 0 {
		t.Fatalf("service selected unrelated cases or missed callers: %+v", result)
	}
	if !reflect.DeepEqual(result.ResourceFiles, []string{"alicloud/service/demo/resource_demo.go"}) {
		t.Fatalf("wrong document scope: %+v", result)
	}
}

func TestAccScopeSharedImportedHelperAndFixture(t *testing.T) {
	files := map[string]string{
		"alicloud/acctest/config.go": `package acctest
func Config() string { return "old" }`,
		"alicloud/service/demo/resource_demo_test.go": `package demo_test
import shared "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
func TestAccDemo_basic(t *testing.T) { shared.Config() }
func TestAccDemo_fixture(t *testing.T) { os.ReadFile(filepath.Join("testdata", "demo.tf")) }
func TestAccDemo_other(t *testing.T) {}`,
		"alicloud/service/demo/testdata/demo.tf": "old fixture",
	}
	before := fixture(t, files)
	file := "alicloud/acctest/config.go"
	files[file] = strings.Replace(files[file], `"old"`, `"new"`, 1)
	result := selectScope(before, fixture(t, files), []string{file})
	// Production files in the explicit test-support packages are test helpers.
	if len(result.Blocked) != 0 || !reflect.DeepEqual(result.Packages["alicloud/service/demo"], []string{"TestAccDemo_basic"}) {
		t.Fatalf("imported test helper was not traced: %+v", result)
	}
	before = fixture(t, files)
	file = "alicloud/service/demo/testdata/demo.tf"
	files[file] = "new fixture"
	result = selectScope(before, fixture(t, files), []string{file})
	if len(result.Blocked) != 0 || !reflect.DeepEqual(result.Packages["alicloud/service/demo"], []string{"TestAccDemo_fixture"}) {
		t.Fatalf("fixture was not traced: %+v", result)
	}
}

func TestAccScopeDoesNotWaiveUnresolvedOrDeletedCoverage(t *testing.T) {
	for _, tc := range []struct{ name, file, before, after string }{
		{"service without caller", "alicloud/service/demo/service_demo.go", `package demo; func Describe() { old() }`, `package demo; func Describe() { changed() }`},
		{"removed test", "alicloud/resource_demo_test.go", `package alicloud; func TestAccDemo(t *testing.T) {}`, `package alicloud`},
		{"removed implementation", "alicloud/resource_demo.go", `package alicloud; func resourceDemo() {}`, `package alicloud`},
		{"side-effect import", "alicloud/import_test.go", `package alicloud`, "package alicloud\nimport _ \"example.invalid/setup\""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := selectScope(fixture(t, map[string]string{tc.file: tc.before}), fixture(t, map[string]string{tc.file: tc.after}), []string{tc.file})
			if len(result.Blocked) == 0 {
				t.Fatalf("unresolved change silently waived: %+v", result)
			}
			if tc.name == "removed test" && !reflect.DeepEqual(result.AccOnlyBlockers, result.Blocked) {
				t.Fatalf("removed AccTest should only block acceptance: %+v", result)
			}
		})
	}
}

func TestAccScopeIndependentConfigConstantsDoNotSelectUnchangedCases(t *testing.T) {
	file := "alicloud/resource_demo_test.go"
	old := `package alicloud
const (
  configA = "old"
  configB = "unchanged"
)
func TestAccA(t *testing.T) { use(configA) }
func TestAccB(t *testing.T) { use(configB) }`
	result := selectScope(fixture(t, map[string]string{file: old}),
		fixture(t, map[string]string{file: strings.Replace(old, `"old"`, `"new"`, 1)}), []string{file})
	if len(result.Blocked) != 0 || !reflect.DeepEqual(result.Packages["alicloud"], []string{"TestAccA"}) {
		t.Fatalf("independent configs incorrectly grouped: %+v", result)
	}
}

func TestAccScopeSAEFrameworkAndRecorder(t *testing.T) {
	const file = "alicloud/service/sae/resource_demo_test.go"
	const source = `package sae_test
import (
 "testing"
 state "github.com/hashicorp/terraform-plugin-testing/terraform"
 fw "github.com/hashicorp/terraform-plugin-framework/provider"
 res "github.com/hashicorp/terraform-plugin-framework/resource"
 server "github.com/hashicorp/terraform-plugin-framework/providerserver"
)
type recorder struct{}
type client struct{}
func setup() (*client, *recorder) { return nil, nil }
func (r *recorder) captured() { recordOld() }
type provider struct{}
func (*provider) Configure(ctx Context, req fw.ConfigureRequest, resp *fw.ConfigureResponse) { providerOld() }
func (*provider) Resources(ctx Context) []Factory { resourcesOld(); return nil }
type resource struct{}
func (*resource) Configure(ctx Context, req res.ConfigureRequest, resp *res.ConfigureResponse) { resourceOld() }
func TestUnitProtocol(t *testing.T) { server.NewProtocol5(&provider{})() }
func TestAccRecorder(t *testing.T) { _, r := setup(); r.captured() }
func TestAccState(t *testing.T) { var s *state.State; root := s.RootModule(); use(root.Resources["x"]) }
func TestAccResource(t *testing.T) { r, ok := fromFactory().(res.ResourceWithConfigure); if ok { r.Configure(ctx, res.ConfigureRequest{}, nil) } }
`
	for _, tc := range []struct {
		change string
		want   []string
	}{
		{"recordOld()", []string{"TestAccRecorder"}},
		{"providerOld()", nil},
		{"resourcesOld()", nil},
		{"resourceOld()", []string{"TestAccResource"}},
	} {
		t.Run(tc.change, func(t *testing.T) {
			before := fixture(t, map[string]string{file: source})
			after := fixture(t, map[string]string{file: strings.Replace(source, tc.change, "updated()", 1)})
			scope := selectScope(before, after, []string{file})
			if len(scope.Blocked) != 0 || len(scope.FullPackages) != 0 || !reflect.DeepEqual(scope.Packages["alicloud/service/sae"], tc.want) {
				t.Fatalf("incorrect framework/recorder impact: %+v", scope)
			}
		})
	}
}

func TestProtocolOptionalCallbacksReachAcceptanceTests(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	const template = `package demo_test
import (
 fw "github.com/hashicorp/terraform-plugin-framework/provider"
 server "github.com/hashicorp/terraform-plugin-framework/providerserver"
)
type probe struct{ fw.Provider }
type other struct{ fw.Provider }
func (*probe) CALLBACK() { original() }
func TestUnitDirect(t *testing.T) { p := &probe{}; p.CALLBACK() }
func TestAccRegistered(t *testing.T) { server.CONSTRUCTOR(&probe{})() }
func TestAccUnrelated(t *testing.T) { server.CONSTRUCTOR(&other{})() }`
	for _, ctor := range []string{"NewProtocol5", "NewProtocol6", "NewProtocol5WithError", "NewProtocol6WithError"} {
		for _, method := range []string{"Functions", "EphemeralResources", "ListResources", "Actions", "StateStores", "MetaSchema", "ConfigValidators", "ValidateConfig"} {
			t.Run(ctor+"/"+method, func(t *testing.T) {
				source := strings.NewReplacer("CALLBACK", method, "CONSTRUCTOR", ctor).Replace(template)
				before := fixture(t, map[string]string{file: source})
				after := fixture(t, map[string]string{file: strings.Replace(source, "original()", "changed()", 1)})
				s := selectScope(before, after, []string{file})
				if len(s.Blocked) != 0 || len(s.FullPackages) != 0 || !reflect.DeepEqual(s.Packages[dir], []string{"TestAccRegistered"}) {
					t.Fatalf("optional callback lost or matched an unrelated provider: %+v", s)
				}
			})
		}
	}
}

func TestOptionalCallbackViaEmbeddedProviderOrFactory(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	const source = `package demo_test
import (
 "context"
 "testing"
 "github.com/hashicorp/terraform-plugin-framework/function"
 fw "github.com/hashicorp/terraform-plugin-framework/provider"
 server "github.com/hashicorp/terraform-plugin-framework/providerserver"
)
type probe struct{ fw.Provider }
func (*probe) Functions(context.Context) []func() function.Function { return nil }
type wrapper struct{ *probe }
func factory() fw.Provider { return &probe{} }
func TestUnitDirect(t *testing.T) { p := &probe{}; p.Functions(context.Background()) }
func TestAccRegistered(t *testing.T) { server.NewProtocol6(ARG)() }
func TestAccSibling(t *testing.T) {}`
	for _, arg := range []string{"&wrapper{}", "factory()"} {
		t.Run(arg, func(t *testing.T) {
			old := strings.Replace(source, "ARG", arg, 1)
			newSource := strings.Replace(old, "return nil", "return []func() function.Function{}", 1)
			scope := selectScope(fixture(t, map[string]string{file: old}), fixture(t, map[string]string{file: newSource}), []string{file})
			if len(scope.Blocked) != 0 || len(scope.FullPackages[dir]) == 0 ||
				!reflect.DeepEqual(scope.Packages[dir], []string{"TestAccRegistered", "TestAccSibling"}) {
				t.Fatalf("unresolved provider must include the entire candidate suite: %+v", scope)
			}
		})
	}
}

func TestChainedFrameworkRPCSelectsTheFailingAcceptanceCase(t *testing.T) {
	const dir = "alicloud/service/probe"
	const file = dir + "/resource_demo_test.go"
	const source = `package probe_test
import (
 "context"
 "testing"
 fw "github.com/hashicorp/terraform-plugin-framework/provider"
 "github.com/hashicorp/terraform-plugin-framework/function"
 "github.com/hashicorp/terraform-plugin-framework/providerserver"
 "github.com/hashicorp/terraform-plugin-go/tfprotov5"
)
type probe struct { fw.Provider; called bool }
func (*probe) Metadata(ctx context.Context, req fw.MetadataRequest, resp *fw.MetadataResponse) { resp.TypeName = "probe" }
func (p *probe) Functions(context.Context) []func() function.Function { p.called = true; return nil }
func TestUnitDirect(t *testing.T) {
 p := &probe{}
 if len(p.Functions(context.Background())) != 0 { t.Fatal("unexpected function") }
}
func TestAccProtocol(t *testing.T) {
 p := &probe{}
 _, err := providerserver.NewProtocol5(p)().GetFunctions(context.Background(), &tfprotov5.GetFunctionsRequest{})
 if err != nil || !p.called { t.Fatal("callback not observed", err) }
}`
	before := fixture(t, map[string]string{file: source})
	after := fixture(t, map[string]string{file: strings.Replace(source, "p.called = true", "p.called = false", 1)})
	scope := selectScope(before, after, []string{file})
	if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages[dir], []string{"TestAccProtocol"}) {
		t.Fatalf("chained RPC lost its provider callback: %+v", scope)
	}
}

func TestUnitHelperSelectionUsesRunnableGoEntrypoints(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	const source = `package demo
import "testing"
type T = testing.T
type testArg = *testing.T
type probe struct{}
func (probe) check() { old() }
func TESTNAME(t ARG) { probe{}.check() }
func TestAccSibling(t *testing.T) {}`
	for _, tc := range []struct {
		name, arg string
		unit      bool
	}{
		{"TestUnitAlias", "*T", true},
		{"TestUnitQualified", "*testing.T", true},
		{"TestUnitInvalid", "testArg", false},
		{"Testhelper", "*T", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := strings.NewReplacer("TESTNAME", tc.name, "ARG", tc.arg).Replace(source)
			changed := strings.Replace(old, "old()", "changed()", 1)
			scope := selectScope(fixture(t, map[string]string{file: old}), fixture(t, map[string]string{file: changed}), []string{file})
			if len(scope.Blocked) != 0 || (len(scope.FullPackages[dir]) == 0) != tc.unit {
				t.Fatalf("incorrect unit-only classification: %+v", scope)
			}
		})
	}
}

func TestFactoryReturningExternalInterfaceKeepsMethodConsumers(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	const source = `package demo_test
import (
 "context"
 "testing"
 res "github.com/hashicorp/terraform-plugin-framework/resource"
)
type probe struct{ res.Resource }
func (*probe) Metadata(ctx context.Context, req res.MetadataRequest, resp *res.MetadataResponse) { resp.TypeName = "old" }
func newThing() (int, res.Resource) { return 1, &probe{} }
func TestUnitDirect(t *testing.T) { p := &probe{}; p.Metadata(context.Background(), res.MetadataRequest{}, &res.MetadataResponse{}) }
func TestAccViaInterface(t *testing.T) { _, r := newThing(); r.Metadata(context.Background(), res.MetadataRequest{}, &res.MetadataResponse{}) }
func TestAccSibling(t *testing.T) {}`
	before := fixture(t, map[string]string{file: source})
	after := fixture(t, map[string]string{file: strings.Replace(source, `"old"`, `"new"`, 1)})
	scope := selectScope(before, after, []string{file})
	if len(scope.Blocked) != 0 || len(scope.FullPackages[dir]) == 0 ||
		!reflect.DeepEqual(scope.Packages[dir], []string{"TestAccSibling", "TestAccViaInterface"}) {
		t.Fatalf("external interface result silently lost its consumers: %+v", scope)
	}
}

func TestExternalFactoryDoesNotConflateSchemaFieldsAndMethodContracts(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	const source = `package demo_test
import (
 "context"
 "testing"
 fw "github.com/hashicorp/terraform-plugin-framework/provider"
 ds "github.com/hashicorp/terraform-plugin-framework/datasource"
 sdk "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)
type probe struct{ fw.Provider }
func (*probe) Schema(ctx context.Context, req fw.SchemaRequest, resp *fw.SchemaResponse) { old() }
func TestUnitProvider(t *testing.T) { p := &probe{}; p.Schema(context.Background(), fw.SchemaRequest{}, &fw.SchemaResponse{}) }
func sdkResource() *sdk.Resource { return &sdk.Resource{} }
func dataSource() ds.DataSource { return nil }
func TestAccSDKField(t *testing.T) { _ = sdkResource().Schema }
func TestAccDataSource(t *testing.T) { dataSource().Schema(context.Background(), ds.SchemaRequest{}, &ds.SchemaResponse{}) }`
	before := fixture(t, map[string]string{file: source})
	after := fixture(t, map[string]string{file: strings.Replace(source, "old()", "changed()", 1)})
	scope := selectScope(before, after, []string{file})
	if len(scope.Blocked) != 0 || len(scope.Packages) != 0 {
		t.Fatalf("unrelated Schema contracts selected: %+v", scope)
	}
}

func TestRepeatedAmbiguityProducesOnePackageReason(t *testing.T) {
	const dir = "alicloud/service/demo"
	a, b := dir+"/service_a.go", dir+"/service_b.go"
	files := map[string]string{
		a:                     "package demo; type A struct{}; func (A) Probe() int {return 1}",
		b:                     "package demo; type B struct{}; func (B) Probe() int {return 1}",
		dir + "/case_test.go": "package demo; func pick() interface{Probe() int} {return A{}}; func TestAccDemo(t *testing.T) {_ = pick().Probe()}",
	}
	before := fixture(t, files)
	for _, f := range []string{a, b} {
		files[f] = strings.Replace(files[f], "return 1", "return 2", 1)
	}
	scope := selectScope(before, fixture(t, files), []string{a, b})
	if reasons := scope.FullPackages[dir]; len(reasons) != 1 || !strings.Contains(reasons[0], "Probe") {
		t.Fatalf("expected one shared ambiguity: %v", reasons)
	}
}

func TestExpandedTestPackageKeepsDeletedCaseBlocked(t *testing.T) {
	const file = "alicloud/service/one/resource_demo_test.go"
	files := map[string]string{
		file:                                 "package one; func TestAccRemoved(t *testing.T) {}; func TestAccRemaining(t *testing.T) {}",
		"alicloud/service/two/other_test.go": `package two; import _ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/one"; func TestAccUnrelated(t *testing.T) {}`,
	}
	before := fixture(t, files)
	files[file] = "package one; type helper struct{}; func (helper) Unknown() {}; func TestAccRemaining(t *testing.T) {}"
	s := selectScope(before, fixture(t, files), []string{file})
	if len(s.Blocked) != 1 || !strings.Contains(s.Blocked[0], "removed/renamed AccTest") ||
		len(s.FullPackages) != 1 || !reflect.DeepEqual(s.Packages, map[string][]string{"alicloud/service/one": {"TestAccRemaining"}}) {
		t.Fatalf("incorrect test-only fallback: %+v", s)
	}
}

func TestFallbackRetainsOldImportersAndStopsAtTestBinaries(t *testing.T) {
	const source = "alicloud/service/product/service.go"
	const bridge = "alicloud/service/bridge/imports.go"
	files := map[string]string{
		source:                              "package product; type Public struct{}; func Changed() int { return 1 }",
		bridge:                              `package bridge; import p "github.com/aliyun/terraform-provider-alicloud/alicloud/service/product"; type Public = p.Public`,
		"alicloud/service/client/client.go": "package client; type Public struct{}",
		"alicloud/service/client/client_test.go": `package client_test
import ("testing"; b "github.com/aliyun/terraform-provider-alicloud/alicloud/service/bridge")
type testArg = *testing.T
func TestAccClient(t testArg) { _ = b.Public{} }`,
		"alicloud/service/unrelated/demo_test.go": `package unrelated; import ("testing"; c "github.com/aliyun/terraform-provider-alicloud/alicloud/service/client"); func TestAccUnrelated(t *testing.T) { _ = c.Public{} }`,
	}
	before := fixture(t, files)
	files[source] = "package product; type Public struct{}; func Changed() int { return 2 }"
	files[bridge] = "package bridge; type Public struct{}"
	after := fixture(t, files)
	scope := selectScope(before, after, []string{source, bridge})
	want := map[string][]string{"alicloud/service/client": {"TestAccClient"}}
	if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages, want) ||
		!strings.Contains(strings.Join(scope.FullPackages["alicloud/service/client"], " "), "service.go:Changed") {
		t.Fatalf("lost old importer or followed a test-only import transitively: %+v", scope)
	}
}

func TestAccScopeUnknownReceiverBlocksCrossServiceExpansion(t *testing.T) {
	files := map[string]string{
		"alicloud/service/demo/service.go": `package demo
type Service struct{}
func (s *Service) Describe() string { return "old" }`,
		"alicloud/service/demo/resource_demo.go": `package demo
func resourceDemo() { svc := factory(); svc.Describe() }`,
		"alicloud/service/demo/resource_demo_test.go": `package demo_test
func TestAccDemo(t *testing.T) {}
func TestAccOtherInPackage(t *testing.T) {}`,
		"alicloud/service/wrapper/service.go":     `package wrapper; import _ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"`,
		"alicloud/service/consumer/demo_test.go":  `package consumer; import _ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/wrapper"; func TestAccConsumer(t *testing.T) {}`,
		"alicloud/service/unrelated/demo_test.go": `package unrelated; func TestAccUnrelated(t *testing.T) {}`,
	}
	before := fixture(t, files)
	file := "alicloud/service/demo/service.go"
	files[file] = strings.Replace(files[file], `"old"`, `"new"`, 1)
	result := selectScope(before, fixture(t, files), []string{file})
	message := strings.Join(result.Blocked, "\n")
	if len(result.Packages) != 0 || len(result.FullPackages) != 0 ||
		!strings.Contains(message, "would expand to 2 service packages") || !strings.Contains(message, "resource_demo.go:2") ||
		!strings.Contains(message, "receiver type could not be resolved") ||
		!strings.Contains(message, "Service.Describe (alicloud/service/demo/service.go)") {
		t.Fatalf("unknown receiver incorrectly treated as proven: %+v", result)
	}
}

func TestUnitFixtureSweeperScope(t *testing.T) {
	const dir = "alicloud/service/foo"
	const file = dir + "/bar_fixture_test.go"
	files := map[string]string{
		dir + "/register.go":              `package foo; func ServicePackage() conns.ServicePackage { return conns.ServicePackage{SDKResources: []conns.SDKResource{{TypeName:"alicloud_foo_bar",Factory: NewBar}}} }`,
		dir + "/resource_foo_bar.go":      `package foo; func NewBar() *Resource { return nil }`,
		dir + "/resource_foo_bar_test.go": `package foo_test; func TestAccBar(t *testing.T) {}`,
		dir + "/resource_other_test.go":   `package foo_test; func TestAccOther(t *testing.T) {}`,
	}
	before := fixture(t, files)
	for _, address := range []string{"alicloud_foo_bar", "alicloud_missing"} {
		files[file] = strings.ReplaceAll(`package foo_test
import res "github.com/hashicorp/terraform-plugin-testing/helper/resource"
func init() { res.AddTestSweepers("ADDRESS", &res.Sweeper{Name:"ADDRESS", F:sweepBar}) }
func sweepBar() {}`, "ADDRESS", address)
		s := selectScope(before, fixture(t, files), []string{file})
		want := []string{"TestAccBar"}
		if address == "alicloud_missing" {
			want = append(want, "TestAccOther")
		}
		if len(s.Blocked) != 0 || (len(s.FullPackages) > 0) != (address == "alicloud_missing") || !reflect.DeepEqual(s.Packages[dir], want) {
			t.Fatalf("%s: %+v", address, s)
		}
	}
}

func TestUnitAccScopeTestPlanCheckConsumers(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	for _, use := range []string{"runPlanChecks(explicitProxyInstanceNoopPlan{})", ""} {
		files := map[string]string{file: `package demo_test
type explicitProxyInstanceNoopPlan struct{}
func (c explicitProxyInstanceNoopPlan) CheckPlan(ctx context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	explicitProxyInstancePlanAttrs()
}
func explicitProxyInstancePlanAttrs() { old() }
func TestAccProxy(t *testing.T) { ` + use + ` }
func TestAccOther(t *testing.T) {}`}
		before := fixture(t, files)
		files[file] = strings.Replace(files[file], "old()", "changed()", 1)
		s := selectScope(before, fixture(t, files), []string{file})
		if use == "" {
			if len(s.FullPackages[dir]) == 0 {
				t.Fatalf("orphan callback must expand: %+v", s)
			}
		} else if len(s.Blocked) != 0 || len(s.FullPackages) != 0 || !reflect.DeepEqual(s.Packages[dir], []string{"TestAccProxy"}) {
			t.Fatalf("unexpected callback scope: %+v", s)
		}
	}
}

func TestResourceSweeperDoesNotConnectOtherInitializers(t *testing.T) {
	const dir = "alicloud/service/demo/"
	const svc = dir + "service.go"
	const test = dir + "resource_demo_test.go"
	const registration = `func init() { res.AddTestSweepers("alicloud_demo", &res.Sweeper{Name:"alicloud_demo", F:sweepDemo}) }`
	files := map[string]string{
		dir + "register.go":      `package demo; func ServicePackage() conns.ServicePackage { return conns.ServicePackage{SDKResources: []conns.SDKResource{{TypeName:"alicloud_demo",Factory: NewDemo}}} }`,
		dir + "resource_demo.go": `package demo; func NewDemo() *Resource { return nil }`,
		svc:                      `package demo; func Sweep() { old() }`,
		test: `package demo_test
import (d "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"; res "github.com/hashicorp/terraform-plugin-testing/helper/resource")
func init() {}
` + registration + `
func sweepDemo() { d.Sweep() }
func TestAccDemo(t *testing.T) {}`,
		dir + "resource_other_test.go":            `package demo_test; func init() {}; func TestAccOther(t *testing.T) {}`,
		"alicloud/service/unrelated/case_test.go": `package unrelated; import _ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"; func TestAccUnrelated(t *testing.T) {}`,
	}
	before := fixture(t, files)
	files[svc] = strings.Replace(files[svc], "old()", "changed()", 1)
	s := selectScope(before, fixture(t, files), []string{svc})
	if len(s.Blocked) != 0 || len(s.FullPackages) != 0 || !reflect.DeepEqual(s.ResourceFiles, []string{dir + "resource_demo.go"}) ||
		!reflect.DeepEqual(s.Packages["alicloud/service/demo"], []string{"TestAccDemo"}) {
		t.Fatalf("sweeper must select the registered resource: %+v", s)
	}
	before = fixture(t, files)
	files[test] = strings.Replace(files[test], registration, strings.Replace(registration, "{ res.", "{ sideEffect(); res.", 1), 1)
	s = selectScope(before, fixture(t, files), []string{test})
	if len(s.FullPackages) != 1 || !reflect.DeepEqual(s.Packages["alicloud/service/demo"], []string{"TestAccDemo", "TestAccOther"}) {
		t.Fatalf("unknown initialization must retain the package suite: %+v", s)
	}
}

func TestFallbackInServiceWithMultipleResourceOwners(t *testing.T) {
	const dir = "alicloud/service/demo"
	const helper = dir + "/service.go"
	files := map[string]string{
		helper:                        "package demo; func Changed() { old() }",
		dir + "/resource_one.go":      "package demo; func One() {}",
		dir + "/resource_one_test.go": "package demo_test; func TestAccOne(t *testing.T) {}",
		dir + "/resource_two.go":      "package demo; func Two() {}",
		dir + "/resource_two_test.go": "package demo_test; func TestAccTwo(t *testing.T) {}",
	}
	before := fixture(t, files)
	files[helper] = strings.Replace(files[helper], "old()", "changed()", 1)
	s := selectScope(before, fixture(t, files), []string{helper})
	if len(s.Packages) != 0 || len(s.FullPackages) != 0 || !strings.Contains(strings.Join(s.Blocked, " "), "unproven resource suites") {
		t.Fatalf("speculative multi-resource fallback must block: %+v", s)
	}
	testHelper := dir + "/mock_test.go"
	before = fixture(t, files)
	files[testHelper] = "package demo_test; var mock = unknownFactory()"
	s = selectScope(before, fixture(t, files), []string{testHelper})
	if len(s.Blocked) == 0 || !reflect.DeepEqual(s.AccOnlyBlockers, s.Blocked) {
		t.Fatalf("test-only ambiguity must not block documentation: %+v", s)
	}
	files[dir+"/resource_one.go"] = "package demo; func One() { Changed() }"
	files[dir+"/resource_two.go"] = "package demo; func Two() { Changed() }"
	files["alicloud/service/other/resource_three.go"] = `package other; import d "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"; func Three() { d.Changed() }`
	files["alicloud/service/other/resource_three_test.go"] = "package other; func TestAccThree(t *testing.T) {}"
	before = fixture(t, files)
	files[helper] = strings.Replace(files[helper], "changed()", "newBody()", 1)
	s = selectScope(before, fixture(t, files), []string{helper})
	want := map[string][]string{dir: {"TestAccOne", "TestAccTwo"}, "alicloud/service/other": {"TestAccThree"}}
	if len(s.Blocked) != 0 || len(s.FullPackages) != 0 || !reflect.DeepEqual(s.Packages, want) {
		t.Fatalf("all proven same- and cross-package consumers must run: %+v", s)
	}
}

func TestInternalTestExportIsVisibleOnlyInItsExternalTestPackage(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/export_test.go"
	const use = `import d "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"; `
	files := map[string]string{
		file:                                  "package demo; var Exported = internal",
		dir + "/demo_test.go":                 "package demo_test; " + use + "func TestAccActual(t *testing.T) { d.Exported() }; func TestAccOther(t *testing.T) {}",
		"alicloud/service/other/demo_test.go": "package other; " + use + "func TestAccElsewhere(t *testing.T) { d.Exported() }",
	}
	before := fixture(t, files)
	files[file] = strings.Replace(files[file], "internal", "changed", 1)
	s := selectScope(before, fixture(t, files), []string{file})
	if len(s.Blocked) != 0 || len(s.FullPackages) != 0 || !reflect.DeepEqual(s.Packages, map[string][]string{dir: {"TestAccActual"}}) {
		t.Fatalf("wrong external test consumers: %+v", s)
	}
}

func TestProtocolMethodOnUnitOnlyReceiver(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/demo_test.go"
	const src = `package demo_test
type stub struct{}
func (*stub) ApplyResourceChange() { old() }
func TestUnitProtocol(t *testing.T) { runServer(&stub{}) }
func TestAccOther(t *testing.T) {}`
	for _, sibling := range []string{"",
		"func TestAccViaUnit(t *testing.T) { TestUnitProtocol(t) }",
		"func TestAccAssert(t *testing.T) { _ = server().(*stub) }",
		"var shared = &stub{}; func TestAccShared(t *testing.T) { runServer(shared) }",
	} {
		files := map[string]string{file: src, dir + "/other_test.go": "package demo_test\n" + sibling}
		before := fixture(t, files)
		files[file] = strings.Replace(src, "old()", "changed()", 1)
		s := selectScope(before, fixture(t, files), []string{file})
		if len(s.Blocked) != 0 || (len(s.Packages[dir]) != 0) != (sibling != "") {
			t.Fatalf("incorrect protocol callback scope with sibling %q: %+v", sibling, s)
		}
	}
}

// TestUnit prefix: these regression cases must be collected by the remote
// quick unit gate (scripts/ci/changed-unit-tests.go only collects TestUnit*).
func TestUnitAccScopeNamedFuncTypeCallbackMatchesStructReceiver(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	const other = dir + "/other_test.go"
	const imports = `import (
	"context"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"
	plancheck "github.com/hashicorp/terraform-plugin-testing/helper/plancheck"
)
`
	const funcTypeSrc = `package demo_test
` + imports + `type accountPlanCheckFunc func(*tfjson.Plan) error

// The named function type carries a plancheck.PlanCheck callback for both the
// PostApplyPostRefresh and PreApply phases; every construction site is a
// conversion on the type name inside the unit test below.
func (f accountPlanCheckFunc) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	resp.Error = f(req.Plan)
}

func TestUnitAccountCallback(t *testing.T) {
	postApply := accountPlanCheckFunc(func(*tfjson.Plan) error { return nil })
	preApply := accountPlanCheckFunc(func(*tfjson.Plan) error { return nil })
	runPlanChecks(postApply, preApply)
}
`
	const structSrc = `package demo_test
` + imports + `type accountPlanCheck struct {
	check func(*tfjson.Plan) error
}

func (f accountPlanCheck) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	resp.Error = f.check(req.Plan)
}

func TestUnitAccountCallback(t *testing.T) {
	postApply := accountPlanCheck{check: func(*tfjson.Plan) error { return nil }}
	preApply := accountPlanCheck{check: func(*tfjson.Plan) error { return nil }}
	runPlanChecks(postApply, preApply)
}
`
	shapes := []struct {
		name      string
		source    string
		body      string
		mutated   string
		cbType    string
		construct string
	}{
		{
			name:      "named function type",
			source:    funcTypeSrc,
			body:      "resp.Error = f(req.Plan)",
			mutated:   "resp.Error = changed(f(req.Plan))",
			cbType:    "accountPlanCheckFunc",
			construct: "accountPlanCheckFunc(nil)",
		},
		{
			name:      "struct",
			source:    structSrc,
			body:      "resp.Error = f.check(req.Plan)",
			mutated:   "resp.Error = changed(f.check(req.Plan))",
			cbType:    "accountPlanCheck",
			construct: "accountPlanCheck{check: nil}",
		},
	}
	scenarios := []struct {
		name      string
		sibling   func(cbType, construct string) string
		full      bool
		wantCases []string
	}{
		{
			name:      "unit-only construction",
			sibling:   nil,
			full:      false,
			wantCases: nil,
		},
		{
			name: "acceptance invokes the unit test",
			sibling: func(cbType, construct string) string {
				return "package demo_test\n\nfunc TestAccViaUnit(t *testing.T) { TestUnitAccountCallback(t) }"
			},
			full:      true,
			wantCases: []string{"TestAccExisting", "TestAccViaUnit"},
		},
		{
			name: "acceptance consumes the callback directly",
			sibling: func(cbType, construct string) string {
				return "package demo_test\n\nimport \"context\"\n\nfunc TestAccDirect(t *testing.T) {\n\tvar cb " + cbType + "\n\tcb.CheckPlan(context.Background(), nil)\n}"
			},
			full:      false,
			wantCases: []string{"TestAccDirect"},
		},
		{
			name: "acceptance passes the callback to the framework",
			sibling: func(cbType, construct string) string {
				return "package demo_test\n\nfunc TestAccFramework(t *testing.T) { runPlanChecks(" + construct + ", nil) }"
			},
			full:      false,
			wantCases: []string{"TestAccFramework"},
		},
		{
			name: "callback escapes to a package variable",
			sibling: func(cbType, construct string) string {
				return "package demo_test\n\nvar shared = " + construct + "\n\nfunc TestAccShared(t *testing.T) { runPlanChecks(shared, nil) }"
			},
			full:      true,
			wantCases: []string{"TestAccExisting", "TestAccShared"},
		},
	}
	for _, scenario := range scenarios {
		var scopes []accScope
		for _, shape := range shapes {
			files := map[string]string{file: shape.source + "func TestAccExisting(t *testing.T) {}\n"}
			if scenario.sibling != nil {
				files[other] = scenario.sibling(shape.cbType, shape.construct)
			}
			before := fixture(t, files)
			files[file] = strings.Replace(files[file], shape.body, shape.mutated, 1)
			s := selectScope(before, fixture(t, files), []string{file})
			scopes = append(scopes, s)
			if len(s.Blocked) != 0 {
				t.Fatalf("%s / %s: unexpected blockers: %+v", scenario.name, shape.name, s)
			}
			if (len(s.FullPackages[dir]) != 0) != scenario.full {
				t.Fatalf("%s / %s: full-package expansion = %v, want %v: %+v", scenario.name, shape.name, s.FullPackages, scenario.full, s)
			}
			if !reflect.DeepEqual(s.Packages[dir], scenario.wantCases) {
				t.Fatalf("%s / %s: cases = %v, want %v", scenario.name, shape.name, s.Packages[dir], scenario.wantCases)
			}
		}
		if !reflect.DeepEqual(scopes[0], scopes[1]) {
			t.Fatalf("%s: named function type and struct receivers disagree: %+v vs %+v", scenario.name, scopes[0], scopes[1])
		}
	}
	// A wholly added test file mirrors the original failure: the file's own new
	// acceptance test is selected, but the unit-only callback must not expand the
	// package selection.
	for _, shape := range shapes {
		before := fixture(t, map[string]string{file: "package demo_test\n\nfunc TestAccDemo(t *testing.T) {}\n"})
		after := fixture(t, map[string]string{file: shape.source + "func TestAccDemo(t *testing.T) {}\n"})
		s := selectScope(before, after, []string{file})
		if len(s.Blocked) != 0 || len(s.FullPackages) != 0 || !reflect.DeepEqual(s.Packages, map[string][]string{dir: {"TestAccDemo"}}) {
			t.Fatalf("%s: newly added callback file must only select its own new test: %+v", shape.name, s)
		}
	}
}

func TestUnitAccScopeExportedNamedFuncTypeCallbackStaysFailClosed(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	const source = `package demo_test
import (
	"context"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"
	plancheck "github.com/hashicorp/terraform-plugin-testing/helper/plancheck"
)
type AccountPlanCheckFunc func(*tfjson.Plan) error
func (f AccountPlanCheckFunc) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	resp.Error = f(req.Plan)
}
func TestUnitAccountCallback(t *testing.T) {
	runPlanChecks(AccountPlanCheckFunc(func(*tfjson.Plan) error { return nil }), nil)
}
func TestAccExisting(t *testing.T) {}
`
	before := fixture(t, map[string]string{file: source})
	after := fixture(t, map[string]string{file: strings.Replace(source, "resp.Error = f(req.Plan)", "resp.Error = changed(f(req.Plan))", 1)})
	s := selectScope(before, after, []string{file})
	if len(s.Blocked) != 0 || len(s.FullPackages[dir]) == 0 {
		t.Fatalf("exported callback receiver must stay fail-closed: %+v", s)
	}
}

// A unit consumer that stores the callback into interface-typed package state
// breaks the unit-only receiver proof: the stored value can reach an
// acceptance test through storage the reference graph never connects. Both
// the named function type and the struct carrier must stay fail-closed with
// the consuming acceptance test selected, never a silent empty scope.
func TestUnitAccScopeInterfaceStateEscapeStaysFailClosed(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	const other = dir + "/other_test.go"
	const imports = `import (
	"context"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"
	plancheck "github.com/hashicorp/terraform-plugin-testing/helper/plancheck"
)
`
	const funcTypeSrc = `package demo_test
` + imports + `type accountPlanCheckFunc func(*tfjson.Plan) error

func (f accountPlanCheckFunc) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	resp.Error = f(req.Plan)
}
`
	const structSrc = `package demo_test
` + imports + `type accountPlanCheck struct {
	check func(*tfjson.Plan) error
}

func (f accountPlanCheck) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	resp.Error = f.check(req.Plan)
}
`
	shapes := []struct {
		name      string
		source    string
		body      string
		mutated   string
		construct string
	}{
		{
			name:      "named function type",
			source:    funcTypeSrc,
			body:      "resp.Error = f(req.Plan)",
			mutated:   "resp.Error = changed(f(req.Plan))",
			construct: "accountPlanCheckFunc(func(*tfjson.Plan) error { return nil })",
		},
		{
			name:      "struct",
			source:    structSrc,
			body:      "resp.Error = f.check(req.Plan)",
			mutated:   "resp.Error = changed(f.check(req.Plan))",
			construct: "accountPlanCheck{check: func(*tfjson.Plan) error { return nil }}",
		},
	}
	scenarios := []struct {
		name    string
		write   func(construct string) string
		sibling string
	}{
		{
			name: "unit test stores the callback in a package-level interface variable",
			write: func(construct string) string {
				return "func TestUnitAccountCallback(t *testing.T) {\n\tpc = " + construct + "\n}"
			},
			sibling: "package demo_test\n\nimport (\n\t\"testing\"\n\n\tplancheck \"github.com/hashicorp/terraform-plugin-testing/helper/plancheck\"\n)\n\nvar pc plancheck.PlanCheck\n\nfunc TestAccEscape(t *testing.T) { runPlanChecks(pc) }\n",
		},
		{
			name: "unit test stores the callback in an interface field of package-level state",
			write: func(construct string) string {
				return "func TestUnitAccountCallback(t *testing.T) {\n\tshared.check = " + construct + "\n}"
			},
			sibling: "package demo_test\n\nimport (\n\t\"testing\"\n\n\tplancheck \"github.com/hashicorp/terraform-plugin-testing/helper/plancheck\"\n)\n\ntype sharedState struct {\n\tcheck plancheck.PlanCheck\n}\n\nvar shared sharedState\n\nfunc TestAccEscape(t *testing.T) { runPlanChecks(shared.check) }\n",
		},
	}
	for _, scenario := range scenarios {
		var scopes []accScope
		for _, shape := range shapes {
			source := shape.source + scenario.write(shape.construct)
			files := map[string]string{
				file:  source + "\nfunc TestAccExisting(t *testing.T) {}\n",
				other: scenario.sibling,
			}
			before := fixture(t, files)
			files[file] = strings.Replace(files[file], shape.body, shape.mutated, 1)
			s := selectScope(before, fixture(t, files), []string{file})
			scopes = append(scopes, s)
			if len(s.Blocked) != 0 {
				t.Fatalf("%s / %s: unexpected blockers: %+v", scenario.name, shape.name, s)
			}
			if len(s.FullPackages[dir]) == 0 {
				t.Fatalf("%s / %s: interface state escape must stay fail-closed (full-package expansion), got %+v", scenario.name, shape.name, s)
			}
			found := false
			for _, name := range s.Packages[dir] {
				if name == "TestAccEscape" {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s / %s: consuming acceptance test must be selected: %+v", scenario.name, shape.name, s)
			}
		}
		if !reflect.DeepEqual(scopes[0], scopes[1]) {
			t.Fatalf("%s: named function type and struct receivers disagree: %+v vs %+v", scenario.name, scopes[0], scopes[1])
		}
	}
}

// A unit consumer can hand the callback to a same-package helper that stores
// it into package-level interface state. The direct-write guard only inspects
// the consumer's own assignments, so a write made inside a callee leaves no
// evidence in the reference graph and the certification used to produce a
// silent empty scope. Consumers whose same-package call chain reaches a
// package state write — directly or through further helpers — must stay
// fail-closed with the consuming acceptance test selected, for both carriers;
// a defined helper without state writes keeps the unit-only proof.
func TestUnitAccScopeHelperIndirectStateEscapeStaysFailClosed(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	const other = dir + "/other_test.go"
	const imports = `import (
	"context"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"
	plancheck "github.com/hashicorp/terraform-plugin-testing/helper/plancheck"
)
`
	const funcTypeSrc = `package demo_test
` + imports + `type accountPlanCheckFunc func(*tfjson.Plan) error

func (f accountPlanCheckFunc) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	resp.Error = f(req.Plan)
}
`
	const structSrc = `package demo_test
` + imports + `type accountPlanCheck struct {
	check func(*tfjson.Plan) error
}

func (f accountPlanCheck) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	resp.Error = f.check(req.Plan)
}
`
	shapes := []struct {
		name      string
		source    string
		body      string
		mutated   string
		construct string
	}{
		{
			name:      "named function type",
			source:    funcTypeSrc,
			body:      "resp.Error = f(req.Plan)",
			mutated:   "resp.Error = changed(f(req.Plan))",
			construct: "accountPlanCheckFunc(func(_ *tfjson.Plan) error { return nil })",
		},
		{
			name:      "struct",
			source:    structSrc,
			body:      "resp.Error = f.check(req.Plan)",
			mutated:   "resp.Error = changed(f.check(req.Plan))",
			construct: "accountPlanCheck{check: func(_ *tfjson.Plan) error { return nil }}",
		},
	}
	scenarios := []struct {
		name    string
		helper  string
		sibling string
		full    bool
	}{
		{
			name:    "helper stores the callback in a package-level interface variable",
			helper:  "func install(c plancheck.PlanCheck) {\n\tpc = c\n}",
			sibling: "package demo_test\n\nimport (\n\t\"testing\"\n\n\tplancheck \"github.com/hashicorp/terraform-plugin-testing/helper/plancheck\"\n)\n\nvar pc plancheck.PlanCheck\n\nfunc TestAccEscape(t *testing.T) { runPlanChecks(pc) }\n",
			full:    true,
		},
		{
			name:    "helper chain stores the callback in an interface field of package-level state",
			helper:  "func install(c plancheck.PlanCheck) { store(c) }\nfunc store(c plancheck.PlanCheck) { shared.check = c }",
			sibling: "package demo_test\n\nimport (\n\t\"testing\"\n\n\tplancheck \"github.com/hashicorp/terraform-plugin-testing/helper/plancheck\"\n)\n\ntype sharedState struct {\n\tcheck plancheck.PlanCheck\n}\n\nvar shared sharedState\n\nfunc TestAccEscape(t *testing.T) { runPlanChecks(shared.check) }\n",
			full:    true,
		},
		{
			name:    "defined helper without state writes keeps the unit-only proof",
			helper:  "func keep(c plancheck.PlanCheck) { _ = c }",
			sibling: "package demo_test\n\nimport (\n\t\"testing\"\n\n\tplancheck \"github.com/hashicorp/terraform-plugin-testing/helper/plancheck\"\n)\n\nfunc TestAccEscape(t *testing.T) { runPlanChecks(nil) }\n",
			full:    false,
		},
	}
	for _, scenario := range scenarios {
		var scopes []accScope
		for _, shape := range shapes {
			source := shape.source + scenario.helper + "\nfunc TestUnitAccountCallback(t *testing.T) {\n\tinstall(" + shape.construct + ")\n}\n"
			files := map[string]string{
				file:  source + "\nfunc TestAccExisting(t *testing.T) {}\n",
				other: scenario.sibling,
			}
			before := fixture(t, files)
			files[file] = strings.Replace(files[file], shape.body, shape.mutated, 1)
			s := selectScope(before, fixture(t, files), []string{file})
			scopes = append(scopes, s)
			if len(s.Blocked) != 0 {
				t.Fatalf("%s / %s: unexpected blockers: %+v", scenario.name, shape.name, s)
			}
			if (len(s.FullPackages[dir]) != 0) != scenario.full {
				t.Fatalf("%s / %s: full-package expansion = %v, want %v: %+v", scenario.name, shape.name, s.FullPackages, scenario.full, s)
			}
			found := false
			for _, name := range s.Packages[dir] {
				if name == "TestAccEscape" {
					found = true
				}
			}
			if found != scenario.full {
				t.Fatalf("%s / %s: consuming acceptance test selection = %v, want %v: %+v", scenario.name, shape.name, found, scenario.full, s)
			}
		}
		if !reflect.DeepEqual(scopes[0], scopes[1]) {
			t.Fatalf("%s: named function type and struct receivers disagree: %+v vs %+v", scenario.name, scopes[0], scopes[1])
		}
	}
}

// A unit consumer can hand the callback to a same-package helper's method
// instead of a plain function. The callee recording used to follow only plain
// identifier calls, so a write made inside a helper-struct method left the
// consumer's state-write guard empty and the certification produced a silent
// empty scope. Method-mediated writes — made directly by the method, delegated
// to another method or a plain function, or reached through a receiver whose
// type stays unresolved — must stay fail-closed with the consuming acceptance
// test selected, for both carriers; a helper method without state writes keeps
// the unit-only proof.
func TestUnitAccScopeHelperMethodStateEscapeStaysFailClosed(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	const other = dir + "/other_test.go"
	const imports = `import (
	"context"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"
	plancheck "github.com/hashicorp/terraform-plugin-testing/helper/plancheck"
)
`
	const funcTypeSrc = `package demo_test
` + imports + `type accountPlanCheckFunc func(*tfjson.Plan) error

func (f accountPlanCheckFunc) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	resp.Error = f(req.Plan)
}
`
	const structSrc = `package demo_test
` + imports + `type accountPlanCheck struct {
	check func(*tfjson.Plan) error
}

func (f accountPlanCheck) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	resp.Error = f.check(req.Plan)
}
`
	shapes := []struct {
		name      string
		source    string
		body      string
		mutated   string
		construct string
	}{
		{
			name:      "named function type",
			source:    funcTypeSrc,
			body:      "resp.Error = f(req.Plan)",
			mutated:   "resp.Error = changed(f(req.Plan))",
			construct: "accountPlanCheckFunc(func(_ *tfjson.Plan) error { return nil })",
		},
		{
			name:      "struct",
			source:    structSrc,
			body:      "resp.Error = f.check(req.Plan)",
			mutated:   "resp.Error = changed(f.check(req.Plan))",
			construct: "accountPlanCheck{check: func(_ *tfjson.Plan) error { return nil }}",
		},
	}
	const stateConsumer = "package demo_test\n\nimport (\n\t\"testing\"\n\n\tplancheck \"github.com/hashicorp/terraform-plugin-testing/helper/plancheck\"\n)\n\nvar pc plancheck.PlanCheck\n\nfunc TestAccEscape(t *testing.T) { runPlanChecks(pc) }\n"
	const cleanConsumer = "package demo_test\n\nimport (\n\t\"testing\"\n\n\tplancheck \"github.com/hashicorp/terraform-plugin-testing/helper/plancheck\"\n)\n\nfunc TestAccEscape(t *testing.T) { runPlanChecks(nil) }\n"
	scenarios := []struct {
		name    string
		helper  string
		consume func(construct string) string
		sibling string
		full    bool
	}{
		{
			name:    "helper method stores the callback in a package-level interface variable",
			helper:  "type helper struct{}\n\nfunc (h helper) save(c plancheck.PlanCheck) { pc = c }",
			consume: func(construct string) string { return "var h helper\n\th.save(" + construct + ")" },
			sibling: stateConsumer,
			full:    true,
		},
		{
			name:    "helper method delegates to another method that stores the callback",
			helper:  "type helper struct{}\n\nfunc (h helper) save(c plancheck.PlanCheck) { h.stash(c) }\n\nfunc (h helper) stash(c plancheck.PlanCheck) { pc = c }",
			consume: func(construct string) string { return "var h helper\n\th.save(" + construct + ")" },
			sibling: stateConsumer,
			full:    true,
		},
		{
			name:    "helper method delegates to a plain function that stores the callback",
			helper:  "type helper struct{}\n\nfunc (h helper) save(c plancheck.PlanCheck) { stash(c) }\n\nfunc stash(c plancheck.PlanCheck) { pc = c }",
			consume: func(construct string) string { return "var h helper\n\th.save(" + construct + ")" },
			sibling: stateConsumer,
			full:    true,
		},
		{
			name:    "receiver resolved through a factory still reaches the state-writing method",
			helper:  "type helper struct{}\n\nfunc (h helper) save(c plancheck.PlanCheck) { pc = c }\n\nfunc newHelper() helper { return helper{} }",
			consume: func(construct string) string { return "newHelper().save(" + construct + ")" },
			sibling: stateConsumer,
			full:    true,
		},
		{
			name:    "defined helper method without state writes keeps the unit-only proof",
			helper:  "type helper struct{}\n\nfunc (h helper) keep(c plancheck.PlanCheck) { _ = c }",
			consume: func(construct string) string { return "var h helper\n\th.keep(" + construct + ")" },
			sibling: cleanConsumer,
			full:    false,
		},
	}
	for _, scenario := range scenarios {
		var scopes []accScope
		for _, shape := range shapes {
			source := shape.source + scenario.helper + "\nfunc TestUnitAccountCallback(t *testing.T) {\n\t" + scenario.consume(shape.construct) + "\n}\n"
			files := map[string]string{
				file:  source + "\nfunc TestAccExisting(t *testing.T) {}\n",
				other: scenario.sibling,
			}
			before := fixture(t, files)
			files[file] = strings.Replace(files[file], shape.body, shape.mutated, 1)
			s := selectScope(before, fixture(t, files), []string{file})
			scopes = append(scopes, s)
			if len(s.Blocked) != 0 {
				t.Fatalf("%s / %s: unexpected blockers: %+v", scenario.name, shape.name, s)
			}
			if (len(s.FullPackages[dir]) != 0) != scenario.full {
				t.Fatalf("%s / %s: full-package expansion = %v, want %v: %+v", scenario.name, shape.name, s.FullPackages, scenario.full, s)
			}
			found := false
			for _, name := range s.Packages[dir] {
				if name == "TestAccEscape" {
					found = true
				}
			}
			if found != scenario.full {
				t.Fatalf("%s / %s: consuming acceptance test selection = %v, want %v: %+v", scenario.name, shape.name, found, scenario.full, s)
			}
		}
		if !reflect.DeepEqual(scopes[0], scopes[1]) {
			t.Fatalf("%s: named function type and struct receivers disagree: %+v vs %+v", scenario.name, scopes[0], scopes[1])
		}
	}
}

// A unit consumer can hand the callback to a helper living in another module
// package. The state-write guard closes over the consumer's own package, so a
// write into the other package's state left no evidence in the reference graph
// and the certification produced a silent empty scope. Any import-qualified
// call into another module package must keep the unit-only proof fail-closed
// for both carriers; a cross-package reference that is not a call keeps the
// proof.
func TestUnitAccScopeCrossPackageHelperEscapeStaysFailClosed(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	const other = dir + "/other_test.go"
	const ext = "alicloud/service/demoext/helper.go"
	const extImport = "demoext \"github.com/aliyun/terraform-provider-alicloud/alicloud/service/demoext\""
	const extSrc = `package demoext

import (
	plancheck "github.com/hashicorp/terraform-plugin-testing/helper/plancheck"
)

var Stored plancheck.PlanCheck

func Save(c plancheck.PlanCheck) { Stored = c }
`
	const imports = `import (
	"context"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"
	plancheck "github.com/hashicorp/terraform-plugin-testing/helper/plancheck"

	` + extImport + `
)
`
	const funcTypeSrc = `package demo_test
` + imports + `type accountPlanCheckFunc func(*tfjson.Plan) error

func (f accountPlanCheckFunc) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	resp.Error = f(req.Plan)
}
`
	const structSrc = `package demo_test
` + imports + `type accountPlanCheck struct {
	check func(*tfjson.Plan) error
}

func (f accountPlanCheck) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	resp.Error = f.check(req.Plan)
}
`
	shapes := []struct {
		name      string
		source    string
		body      string
		mutated   string
		construct string
	}{
		{
			name:      "named function type",
			source:    funcTypeSrc,
			body:      "resp.Error = f(req.Plan)",
			mutated:   "resp.Error = changed(f(req.Plan))",
			construct: "accountPlanCheckFunc(func(_ *tfjson.Plan) error { return nil })",
		},
		{
			name:      "struct",
			source:    structSrc,
			body:      "resp.Error = f.check(req.Plan)",
			mutated:   "resp.Error = changed(f.check(req.Plan))",
			construct: "accountPlanCheck{check: func(_ *tfjson.Plan) error { return nil }}",
		},
	}
	scenarios := []struct {
		name    string
		consume func(construct string) string
		sibling string
		full    bool
	}{
		{
			name:    "cross-package helper stores the callback in its own package state",
			consume: func(construct string) string { return "demoext.Save(" + construct + ")" },
			sibling: "package demo_test\n\nimport (\n\t\"testing\"\n\n\t" + extImport + "\n)\n\nfunc TestAccEscape(t *testing.T) { runPlanChecks(demoext.Stored) }\n",
			full:    true,
		},
		{
			name:    "cross-package reference that is not a call keeps the unit-only proof",
			consume: func(construct string) string { return "_ = " + construct },
			sibling: "package demo_test\n\nimport \"testing\"\n\nfunc TestAccEscape(t *testing.T) { runPlanChecks(nil) }\n",
			full:    false,
		},
	}
	for _, scenario := range scenarios {
		var scopes []accScope
		for _, shape := range shapes {
			source := shape.source + "\nfunc TestUnitAccountCallback(t *testing.T) {\n\t" + scenario.consume(shape.construct) + "\n}\n"
			files := map[string]string{
				file:  source + "\nfunc TestAccExisting(t *testing.T) {}\n",
				other: scenario.sibling,
				ext:   extSrc,
			}
			before := fixture(t, files)
			files[file] = strings.Replace(files[file], shape.body, shape.mutated, 1)
			s := selectScope(before, fixture(t, files), []string{file})
			scopes = append(scopes, s)
			if len(s.Blocked) != 0 {
				t.Fatalf("%s / %s: unexpected blockers: %+v", scenario.name, shape.name, s)
			}
			if (len(s.FullPackages[dir]) != 0) != scenario.full {
				t.Fatalf("%s / %s: full-package expansion = %v, want %v: %+v", scenario.name, shape.name, s.FullPackages, scenario.full, s)
			}
			found := false
			for _, name := range s.Packages[dir] {
				if name == "TestAccEscape" {
					found = true
				}
			}
			if found != scenario.full {
				t.Fatalf("%s / %s: consuming acceptance test selection = %v, want %v: %+v", scenario.name, shape.name, found, scenario.full, s)
			}
		}
		if !reflect.DeepEqual(scopes[0], scopes[1]) {
			t.Fatalf("%s: named function type and struct receivers disagree: %+v vs %+v", scenario.name, scopes[0], scopes[1])
		}
	}
}

func TestAccScopeResolvesNamedPointerAssertion(t *testing.T) {
	const dir = "alicloud/service/demo"
	const file = dir + "/resource_demo_test.go"
	const source = `package demo
import (
	"sync"
	"testing"
)
type fixtureManager struct{}
func (*fixtureManager) cleanup() int { return 1 }
type otherManager struct{}
func (*otherManager) cleanup() int { return 2 }
var fixtures sync.Map
func TestAccDemo(t *testing.T) {
	if value, ok := fixtures.Load(t); ok {
		_ = value.(*fixtureManager).cleanup()
	}
}
func TestAccOther(t *testing.T) {
	if value, ok := fixtures.Load(t); ok {
		_ = value.(*otherManager).cleanup()
	}
}`
	before := fixture(t, map[string]string{file: source})
	after := fixture(t, map[string]string{file: strings.Replace(source, "return 1", "return 3", 1)})
	result := selectScope(before, after, []string{file})
	if len(result.Blocked) != 0 || len(result.FullPackages) != 0 ||
		!reflect.DeepEqual(result.Packages[dir], []string{"TestAccDemo"}) {
		t.Fatalf("pointer assertion did not isolate the affected test: %+v", result)
	}
}

func TestAccScopeTestOnlyTypesCannotBeCalledByOtherPackageTests(t *testing.T) {
	files := map[string]string{
		"alicloud/service/demo/resource_demo_test.go": `package demo_test
type provider struct{}
func (p provider) Schema() { old() }
func TestAccDemo(t *testing.T) { p := provider{}; p.Schema() }
var TestAccFactories = factory
func factory() {}`,
		"alicloud/service/other/resource_other_test.go": `package other_test
func TestAccUnrelated(t *testing.T) { unknown.Schema() }`,
	}
	before := fixture(t, files)
	file := "alicloud/service/demo/resource_demo_test.go"
	files[file] = strings.Replace(files[file], "old()", "changed()", 1)
	result := selectScope(before, fixture(t, files), []string{file})
	if len(result.Blocked) != 0 || !reflect.DeepEqual(result.Packages, map[string][]string{"alicloud/service/demo": {"TestAccDemo"}}) {
		t.Fatalf("test-only method escaped its package: %+v", result)
	}
}

func TestAccScopeTestMainAndLocalShadow(t *testing.T) {
	file := "alicloud/resource_demo_test.go"
	old := `package alicloud
func TestMain(m *testing.M) { setup() }
func shared() string { return "old" }
func TestAccDemo(t *testing.T) { shared := func(){}; shared() }
func TestAccOther(t *testing.T) {}`
	before := fixture(t, map[string]string{file: old})
	result := selectScope(before, fixture(t, map[string]string{file: strings.Replace(old, `"old"`, `"new"`, 1)}), []string{file})
	if len(result.Packages) != 0 || len(result.Blocked) != 0 {
		t.Fatalf("local variable mistaken for shared helper: %+v", result)
	}
	result = selectScope(before, fixture(t, map[string]string{file: strings.Replace(old, "setup()", "newSetup()", 1)}), []string{file})
	if !reflect.DeepEqual(result.Packages["alicloud"], []string{"TestAccDemo", "TestAccOther"}) {
		t.Fatalf("TestMain did not select package cases: %+v", result)
	}
}

func TestAccScopeReadsCommittedSnapshotsAndDeletedPaths(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	run := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-c", "core.hooksPath=/dev/null", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s: %v", args, out, err)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	run("config", "user.name", "Scope fixture")
	run("config", "user.email", "scope@example.invalid")
	file := "alicloud/resource_demo_test.go"
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	old := "package alicloud\nfunc TestAccDemo(t *testing.T) { old() }\nfunc TestAccUnchanged(t *testing.T) {}\n"
	if err := os.WriteFile(file, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("alicloud/keep.go", []byte("package alicloud\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-qm", "base")
	base := run("rev-parse", "HEAD")
	if err := os.WriteFile(file, []byte(strings.Replace(old, "old()", "newCall()", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-qm", "change one test")
	head := run("rev-parse", "HEAD")
	before, err := readSnapshot(base)
	if err != nil {
		t.Fatal(err)
	}
	after, err := readSnapshot(head)
	if err != nil {
		t.Fatal(err)
	}
	files, err := command("diff", "--no-renames", "--name-only", base, head)
	if err != nil {
		t.Fatal(err)
	}
	result := selectScope(before, after, strings.Fields(string(files)))
	if !reflect.DeepEqual(result.Packages["alicloud"], []string{"TestAccDemo"}) || len(result.Blocked) != 0 {
		t.Fatalf("committed change lost exact selection: %+v", result)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-qm", "remove coverage")
	deleted := run("rev-parse", "HEAD")
	files, err = command("diff", "--no-renames", "--name-only", head, "HEAD")
	if err != nil || !strings.Contains(string(files), file) {
		t.Fatalf("deleted path omitted: %s %v", files, err)
	}
	after, err = readSnapshot(deleted)
	if err != nil {
		t.Fatal(err)
	}
	result = selectScope(before, after, strings.Fields(string(files)))
	if len(result.Blocked) != 2 {
		t.Fatalf("deleted cases were silently waived: %+v", result)
	}
}

func TestAccScopeResolvesCrossPackageReceiversWithoutSelectingOtherTypes(t *testing.T) {
	files := map[string]string{
		"alicloud/service/demo/service.go": `package demo
type Service struct{}
func (s *Service) Describe() string { return "old" }
type OtherService struct{}
func (s OtherService) Describe() string { return "unrelated" }`,
		"alicloud/service/consumer/resource_demo.go": `package consumer
import api "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"
func resourceDemo() { svc := &api.Service{}; svc.Describe() }`,
		"alicloud/service/consumer/resource_other.go": `package consumer
import api "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"
func resourceOther() { svc := api.OtherService{}; svc.Describe() }`,
		"alicloud/service/consumer/resource_demo_test.go": `package consumer_test
func TestAccDemo(t *testing.T) {}`,
		"alicloud/service/consumer/resource_other_test.go": `package consumer_test
func TestAccOther(t *testing.T) {}`,
	}
	before := fixture(t, files)
	file := "alicloud/service/demo/service.go"
	files[file] = strings.Replace(files[file], `"old"`, `"new"`, 1)
	result := selectScope(before, fixture(t, files), []string{file})
	if len(result.Blocked) != 0 || !reflect.DeepEqual(result.Packages["alicloud/service/consumer"], []string{"TestAccDemo"}) {
		t.Fatalf("static receiver was not resolved: %+v", result)
	}
}

func TestAccScopeUsesConstructorResultsForSameNamedMethods(t *testing.T) {
	files := map[string]string{
		"alicloud/service/cr/service.go": `package cr
type CrServiceV2 struct{}
func NewCrServiceV2() *CrServiceV2 { return &CrServiceV2{} }
func (s *CrServiceV2) Describe() string { return "old" }`,
		"alicloud/service/cr/resource_cr.go": `package cr
func resourceCr() { svc := NewCrServiceV2(); svc.Describe() }`,
		"alicloud/service/cr/resource_cr_test.go": `package cr
import "testing"
func TestAccCr(t *testing.T) {}
func TestUnitCr(t *testing.T) { svc := NewCrServiceV2(); svc.Describe() }`,
		"alicloud/service/amqpopen/service.go": `package amqpopen
type AmqpServiceV2 struct{}
func NewAmqpServiceV2() *AmqpServiceV2 { return &AmqpServiceV2{} }
func (s *AmqpServiceV2) Describe() string { return "unrelated" }`,
		"alicloud/service/amqpopen/resource_amqp.go": `package amqpopen
func resourceAmqp() { svc := NewAmqpServiceV2(); svc.Describe() }`,
		"alicloud/service/amqpopen/resource_amqp_test.go": `package amqpopen
import "testing"
func TestAccAmqp(t *testing.T) {}`,
	}
	before := fixture(t, files)
	file := "alicloud/service/cr/service.go"
	files[file] = strings.Replace(files[file], `"old"`, `"new"`, 1)
	result := selectScope(before, fixture(t, files), []string{file})
	want := map[string][]string{"alicloud/service/cr": {"TestAccCr"}}
	if len(result.Blocked) != 0 || !reflect.DeepEqual(result.Packages, want) {
		t.Fatalf("constructor receiver scope = %+v, want only %v", result, want)
	}
}

func TestNewStaticRegistration(t *testing.T) {
	const dir = "alicloud/service/demo"
	const register = dir + "/register.go"
	const source = `package demo
import c "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
func ServicePackage() c.ServicePackage {
	return c.ServicePackage{Name: "Demo",
		Resources: []c.Resource{{TypeName: "alicloud_demo", Factory: NewDemo}},
		DataSources: []c.DataSource{{TypeName: "alicloud_demos", Factory: NewDemos}},
	}
}`
	files := map[string]string{
		dir + "/resource_demo.go":          `package demo; import "example.invalid/resource"; func NewDemo() resource.Resource { return nil }`,
		dir + "/resource_demo_test.go":     "package demo; func TestAccDemo(t *testing.T) {}",
		dir + "/data_source_demos.go":      `package demo; import "example.invalid/datasource"; func NewDemos() datasource.DataSource { return nil }`,
		dir + "/data_source_demos_test.go": "package demo; func TestAccDemos(t *testing.T) {}",
	}
	before := fixture(t, files)
	files[register] = source
	after := fixture(t, files)
	scope := selectScope(before, after, []string{register})
	if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages, map[string][]string{dir: {"TestAccDemo", "TestAccDemos"}}) ||
		!reflect.DeepEqual(scope.ResourceFiles, []string{dir + "/data_source_demos.go", dir + "/resource_demo.go"}) {
		t.Fatalf("new static registration: %+v", scope)
	}
	for _, tc := range []struct{ old, new, blocker string }{
		{`Name: "Demo"`, "Name: productName()", "unsupported registration change"},
		{"return c.ServicePackage", "initialize(); return c.ServicePackage", "unsupported registration change"},
		{"Factory: NewDemos", "Factory: selectFactory()", "unsupported registration change"},
		{"Factory: NewDemos", "Factory: Missing", "cannot resolve AccTest scope"},
	} {
		files[register] = strings.Replace(source, tc.old, tc.new, 1)
		scope := selectScope(before, fixture(t, files), []string{register})
		if !strings.Contains(strings.Join(scope.Blocked, "\n"), tc.blocker) {
			t.Errorf("%s: missing blocker %q: %+v", tc.new, tc.blocker, scope)
		}
	}
	files[register] = strings.Replace(source, `"Demo"`, `"Renamed"`, 1)
	if scope := selectScope(after, fixture(t, files), []string{register}); len(scope.Blocked) == 0 {
		t.Fatal("changing an existing product name requires review")
	}
	// The document gate requires every package that registers types to declare a
	// literal Category; a new package that satisfies it is still a static
	// registration that selects the factories' tests.
	withCategory := strings.Replace(source, `Name: "Demo"`, `Name: "Demo", Category: "Demo Group"`, 1)
	for _, registration := range []string{
		withCategory,
		strings.Replace(withCategory, `"Demo Group"`, `"Renamed Group"`, 1),
		strings.Replace(source, `Name: "Demo"`, `Category: "Demo Group", Name: "Demo"`, 1),
	} {
		files[register] = registration
		got := selectScope(before, fixture(t, files), []string{register})
		if len(got.Blocked) != 0 || !reflect.DeepEqual(got.Packages, scope.Packages) || !reflect.DeepEqual(got.ResourceFiles, scope.ResourceFiles) {
			t.Fatalf("new static registration with Category changed selection: %+v", got)
		}
	}
	for _, tc := range []struct{ old, new, blocker string }{
		{`Name: "Demo"`, "Name: productName()", "unsupported registration change"},
		{"Factory: NewDemos", "Factory: selectFactory()", "unsupported registration change"},
		{`Category: "Demo Group"`, "Category: groupName()", "unsupported registration change"},
		{`Category: "Demo Group"`, "Category: groupName", "unsupported registration change"},
		{`Category: "Demo Group"`, `Category: "One", Category: "Two"`, "unsupported registration change"},
		{`Category: "Demo Group"`, `Category: groupName(), Category: "Two"`, "unsupported registration change"},
		{`Name: "Demo"`, `Name: "Demo", Name: "Other"`, "unsupported registration change"},
		{`Name: "Demo", `, "", "unsupported registration change"},
		{"return c.ServicePackage", "initialize(); return c.ServicePackage", "unsupported registration change"},
		{`Category: "Demo Group"`, `Category: "Demo Group", Priority: 1`, "unsupported registration change"},
	} {
		files[register] = strings.Replace(withCategory, tc.old, tc.new, 1)
		scope := selectScope(before, fixture(t, files), []string{register})
		if !strings.Contains(strings.Join(scope.Blocked, "\n"), tc.blocker) {
			t.Errorf("with Category, %s: missing blocker %q: %+v", tc.new, tc.blocker, scope)
		}
	}
}

func TestCategoryOnlyRegistrationEditNeedsNoReview(t *testing.T) {
	const dir = "alicloud/service/demo"
	const register = dir + "/register.go"
	const source = `package demo
import c "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
func ServicePackage() c.ServicePackage {
	return c.ServicePackage{Name: "Demo", Category: "Demo Group",
		Resources: []c.Resource{{TypeName: "alicloud_demo", Factory: NewDemo}},
	}
}`
	const withoutCategory = `package demo
import c "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
func ServicePackage() c.ServicePackage {
	return c.ServicePackage{Name: "Demo",
		Resources: []c.Resource{{TypeName: "alicloud_demo", Factory: NewDemo}},
	}
}`
	// gofmt realigns Name around the new Category field; that whitespace alone must
	// not look like a registration change.
	const aligned = `package demo
import c "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
func ServicePackage() c.ServicePackage {
	return c.ServicePackage{
		Name:     "Demo",
		Category: "Demo Group",
		Resources: []c.Resource{
			{TypeName: "alicloud_demo", Factory: NewDemo},
		},
	}
}`
	const alignedWithoutCategory = `package demo
import c "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
func ServicePackage() c.ServicePackage {
	return c.ServicePackage{
		Name: "Demo",
		Resources: []c.Resource{
			{TypeName: "alicloud_demo", Factory: NewDemo},
		},
	}
}`
	files := map[string]string{
		dir + "/resource_demo.go":      `package demo; import "example.invalid/resource"; func NewDemo() resource.Resource { return nil }`,
		dir + "/resource_demo_test.go": "package demo; func TestAccDemo(t *testing.T) {}",
		register:                       source,
	}
	before := fixture(t, files)
	for _, tc := range []struct{ name, old, new string }{
		{"rename category", source, strings.Replace(source, `Category: "Demo Group"`, `Category: "Renamed Group"`, 1)},
		{"declare category", withoutCategory, source},
		{"drop category", source, withoutCategory},
		{"declare category on aligned layout", alignedWithoutCategory, aligned},
	} {
		files[register] = tc.old
		prior := fixture(t, files)
		files[register] = tc.new
		scope := selectScope(prior, fixture(t, files), []string{register})
		if len(scope.Blocked) != 0 {
			t.Errorf("%s: category is documentation-only, want no blocker: %+v", tc.name, scope)
		}
	}
	// A category edit cannot mask a real registration change in the same file.
	files[register] = strings.Replace(source, `Factory: NewDemo`, `Factory: selectFactory()`, 1)
	if scope := selectScope(before, fixture(t, files), []string{register}); len(scope.Blocked) == 0 {
		t.Fatal("category-shaped file must still block an unresolved factory")
	}
	// The exemption names ServicePackage, not the file: a helper added next to an
	// unchanged registration still receives the manual-review blocker.
	files[register] = source + "\nfunc initialize() int { return 1 }"
	if scope := selectScope(before, fixture(t, files), []string{register}); len(scope.Blocked) == 0 {
		t.Fatal("a non-ServicePackage declaration in register.go requires review")
	}
}

// Everything that can redirect a registration stays inside the fingerprint: type
// arguments pick the resource kind, a spread changes the call, and an alias may be
// rebound to another package without touching a single character of the literal.
func TestRegistrationShapeTracksTypeArgumentsSpreadsAndImportBinding(t *testing.T) {
	const register = "alicloud/service/demo/register.go"
	shape := func(t *testing.T, source string) string {
		t.Helper()
		return fixture(t, map[string]string{register: source}).registrationShapes[register]
	}
	const source = `package demo
import c "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
func ServicePackage() c.ServicePackage {
	return c.ServicePackage{Name: "Demo", Category: "Demo Group",
		Resources: []c.Resource{{TypeName: "alicloud_demo", Factory: newFactory[c.Resource](items)}},
	}
}`
	base := shape(t, source)
	if base == "" {
		t.Fatal("a literal ServicePackage must have a fingerprint")
	}
	for _, tc := range []struct{ name, old, new string }{
		{"type argument", "newFactory[c.Resource](items)", "newFactory[c.DataSource](items)"},
		{"type argument list", "newFactory[c.Resource](items)", "newFactory[c.Resource, c.DataSource](items)"},
		{"slice spread", "newFactory[c.Resource](items)", "newFactory[c.Resource](items...)"},
		{"import binding", `import c "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"`, `import c "example.invalid/conns"`},
	} {
		if changed := shape(t, strings.Replace(source, tc.old, tc.new, 1)); changed == "" || changed == base {
			t.Errorf("%s must change the fingerprint, got %q", tc.name, changed)
		}
	}
	if unchanged := shape(t, strings.Replace(source, `Category: "Demo Group"`, `Category: "Renamed Group"`, 1)); unchanged != base {
		t.Errorf("category stays outside the fingerprint: %q vs %q", unchanged, base)
	}
}

func TestRegistrationAndHelperSelectOnlyActualDataSource(t *testing.T) {
	const dir = "alicloud/service/ecs/"
	const register = dir + "register.go"
	const helper = dir + "data_source_framework_helpers.go"
	const implementation = dir + "data_source_image_pipeline_executions.go"
	const shared = "alicloud/connectivity/client.go"
	files := map[string]string{
		register: `package ecs
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{DataSources: []conns.DataSource{
		{TypeName: "alicloud_other", Factory: NewOther},
	}}
}`,
		helper:         `package ecs; func decode() { old() }`,
		implementation: `package ecs; import "example.invalid/datasource"; func NewExecutions() datasource.DataSource { decode(); return nil }`,
		implementation[:len(implementation)-3] + "_test.go": `package ecs; func TestAccExecutions(t *testing.T) {}`,
		dir + "data_source_other.go":                        `package ecs; import "example.invalid/datasource"; func NewOther() datasource.DataSource { return nil }`,
		dir + "data_source_other_test.go":                   `package ecs; func TestAccOther(t *testing.T) {}`,
		shared:                                              `package connectivity; func Do() { old() }`,
	}
	before := fixture(t, files)
	files[register] = strings.Replace(files[register], "{TypeName:", "{TypeName: \"alicloud_executions\", Factory: NewExecutions}, {TypeName:", 1)
	files[helper] = strings.Replace(files[helper], "old()", "changed()", 1)
	files[shared] = strings.Replace(files[shared], "old()", "changed()", 1)
	after := fixture(t, files)
	for _, changed := range [][]string{{register}, {helper}, {register, helper, shared}} {
		result := selectScope(before, after, changed)
		if len(result.Blocked) != 0 || !reflect.DeepEqual(result.Packages, map[string][]string{dir[:len(dir)-1]: {"TestAccExecutions"}}) ||
			!reflect.DeepEqual(result.ResourceFiles, []string{implementation}) {
			t.Fatalf("changes %v selected %+v", changed, result)
		}
	}
	result := selectScope(before, after, []string{shared})
	if len(result.Blocked) != 0 || len(result.Packages) != 0 || len(result.ResourceFiles) != 0 {
		t.Fatalf("shared change selected %+v", result)
	}
}

func TestAccScopeResolvesEmbeddedLocalInterfaceAndStructField(t *testing.T) {
	const service = "alicloud/service/demo/service.go"
	files := map[string]string{
		service: `package demo
type Reader interface { Describe(id string) error }
type Service interface { Reader; Update(string) error }
type Client struct{}
func (*Client) Update(string) error { return nil }
func (*Client) Describe(string) error { return old() }
type Other struct{}
func (*Other) Describe(string) error { return nil }
type Wrapper struct { client *Client }
func (w Wrapper) Read() error { return w.client.Describe("id") }
func (Wrapper) Update(string) error { return nil }
func (w Wrapper) Describe(id string) error { return w.Read() }`,
		"alicloud/service/demo/resource_demo.go": `package demo
func resourceDemo(service Service) { service.Describe("id") }`,
		"alicloud/service/demo/resource_demo_test.go": `package demo
import "testing"
func TestAccDemo(t *testing.T) {}`,
		"alicloud/service/demo/resource_other.go": `package demo
func resourceOther(client *Other) { client.Describe("id") }`,
		"alicloud/service/demo/resource_other_test.go": `package demo
import "testing"
func TestAccOther(t *testing.T) {}`,
	}
	before := fixture(t, files)
	files[service] = strings.Replace(files[service], "old()", "changed()", 1)
	result := selectScope(before, fixture(t, files), []string{service})
	if len(result.Blocked) != 0 || !reflect.DeepEqual(result.Packages["alicloud/service/demo"], []string{"TestAccDemo"}) {
		t.Fatalf("unexpected interface impact: %+v", result)
	}
}

func TestAccScopeTracesHTTPTestHandlerAndItsHelpers(t *testing.T) {
	const file = "alicloud/service/demo/resource_demo_test.go"
	source := `package demo
import (
	"net/http"
	servers "net/http/httptest"
	"testing"
)
type fixture struct{}
func (f *fixture) ServeHTTP(w http.ResponseWriter, r *http.Request) { body() }
func body() { old() }
func read(f *fixture) { servers.NewServer(f) }
func TestUnitDemo(t *testing.T) { read(&fixture{}) }
func TestAccDemo(t *testing.T) {}
`
	before := fixture(t, map[string]string{file: source})
	changed := strings.NewReplacer("body() }", "body(); extra() }", "old()", "updated()").Replace(source)
	result := selectScope(before, fixture(t, map[string]string{file: changed}), []string{file})
	if len(result.Blocked) != 0 || len(result.Packages) != 0 {
		t.Fatalf("handler is only used by the unit test: %+v", result)
	}

	shadowed := strings.ReplaceAll(changed, "servers.NewServer(f)", "servers := otherFactory(); servers.NewServer(f)")
	// Compare two snapshots with the shadow in place to avoid passing via the old edge.
	prior := strings.ReplaceAll(source, "servers.NewServer(f)", "servers := otherFactory(); servers.NewServer(f)")
	result = selectScope(fixture(t, map[string]string{file: prior}), fixture(t, map[string]string{file: shadowed}), []string{file})
	if len(result.Blocked) != 0 || len(result.FullPackages["alicloud/service/demo"]) == 0 {
		t.Fatalf("shadowed alias established handler coverage: %+v", result)
	}
}

func TestAccScopeReportsIndirectCoverageGapWithoutBlockingOtherCases(t *testing.T) {
	const dir = "alicloud/service/rds/"
	const serviceFile = dir + "service.go"
	const legacy = dir + "resource_alicloud_rds_ddr_instance.go"
	sources := map[string]string{
		serviceFile:                              `package rds; type RdsService struct{}; func (s *RdsService) GetSecurityIps() int { return 1 }`,
		legacy:                                   `package rds; func readLegacy(s *RdsService) { s.GetSecurityIps() }`,
		dir + "resource_alicloud_db_instance.go": `package rds; func readInstance(s *RdsService) { s.GetSecurityIps() }`,
		dir + "resource_alicloud_db_instance_test.go": `package rds; func TestAccInstance(t *testing.T) {}`,
	}
	before := fixture(t, sources)
	sources[serviceFile] = strings.Replace(sources[serviceFile], "return 1", "return 2", 1)
	indirect := selectScope(before, fixture(t, sources), []string{serviceFile})
	if !reflect.DeepEqual(indirect.Packages[strings.TrimSuffix(dir, "/")], []string{"TestAccInstance"}) ||
		len(indirect.Blocked) != 0 || len(indirect.UnverifiedCoverage) != 1 ||
		!strings.Contains(indirect.UnverifiedCoverage[0], legacy) {
		t.Fatalf("expected runnable case and nonblocking legacy coverage diagnostic, got %+v", indirect)
	}

	sources[legacy] = strings.Replace(sources[legacy], "s.GetSecurityIps()", "s.GetSecurityIps(); s.GetSecurityIps()", 1)
	direct := selectScope(before, fixture(t, sources), []string{serviceFile, legacy})
	if len(direct.Blocked) != 1 || len(direct.CoverageBlockers) != 1 || len(direct.UnverifiedCoverage) != 0 ||
		!strings.Contains(direct.Blocked[0], legacy) {
		t.Fatalf("expected missing coverage on directly modified legacy resource to block, got %+v", direct)
	}
}

func TestFirstStaticListAndCompanionRepair(t *testing.T) {
	const dir = "alicloud/service/demo/"
	const register = dir + "register.go"
	const impl = dir + "data_source_things.go"
	const misplaced = dir + "resource_thing_test.go"
	const companion = dir + "data_source_things_test.go"
	const list = `DataSources: []conns.DataSource{{TypeName:"alicloud_things",Factory: NewThings}},`
	files := map[string]string{
		register:  `package demo; func ServicePackage() conns.ServicePackage { return conns.ServicePackage{Name:"Demo"} }`,
		impl:      `package demo; import "example.invalid/datasource"; func NewThings() datasource.DataSource { return nil }`,
		misplaced: `package demo_test; import "github.com/hashicorp/terraform-plugin-testing/helper/resource"; func TestAccThings(t *testing.T) { resource.TestCheckResourceAttr("data.alicloud_things.default","id","1") }`,
	}
	before := fixture(t, files)
	original := files[register]
	files[register] = strings.Replace(original, "Name:", list+"Name:", 1)
	scope := selectScope(before, fixture(t, files), []string{register})
	if len(scope.Blocked) != 1 || !strings.Contains(scope.Blocked[0], companion) || !strings.Contains(scope.Blocked[0], misplaced+":TestAccThings") || !strings.Contains(scope.Blocked[0], "data.alicloud_things") {
		t.Fatalf("missing actionable coverage diagnostic: %+v", scope)
	}
	files[companion] = files[misplaced]
	delete(files, misplaced)
	scope = selectScope(before, fixture(t, files), []string{register})
	if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages["alicloud/service/demo"], []string{"TestAccThings"}) {
		t.Fatalf("companion repair: %+v", scope)
	}
	files[register] = strings.Replace(original, "Name:", "DataSources: dynamic(), Name:", 1)
	scope = selectScope(before, fixture(t, files), []string{register})
	if len(scope.Blocked) == 0 || !strings.Contains(strings.Join(scope.Blocked, " "), "ServicePackage (DataSources)") {
		t.Fatalf("dynamic field: %+v", scope)
	}
	files[register] = strings.Replace(original, "Name:", list+"Name:", 1)
	files[register] = strings.Replace(files[register], `"Demo"`, `"other"`, 1)
	scope = selectScope(before, fixture(t, files), []string{register})
	if len(scope.Blocked) == 0 {
		t.Fatalf("mixed edit was not blocked: %+v", scope)
	}
}

func TestAccScopeTracesResourceCheckInitDescribeMethod(t *testing.T) {
	const dir = "alicloud/service/demo"
	const svcFile = dir + "/cross_service.go"
	files := map[string]string{
		svcFile: `package demo
type RamService struct{}
func NewRamService() *RamService { return &RamService{} }
func (s *RamService) DescribeRamRoleAttachment(id string) error { return oldRam() }
type Service struct{}
func NewService() *Service { return &Service{} }
func (s *Service) DescribeDemoItem(id string) error { return oldItem() }`,
		dir + "/resource_ram_test.go": `package demo_test
import (
	"testing"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"
	tfa "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
)
func TestAccRamAttachment(t *testing.T) {
	var v map[string]interface{}
	rc := resourceCheckInitWithDescribeMethod("alicloud_ram_role_attachment.default", &v, func() interface{} {
		return demo.NewRamService()
	}, "DescribeRamRoleAttachment")
	_ = rc
}
func TestAccDemoItem(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_demo_item.default"
	serviceFunc := func() interface{} {
		return demo.NewService()
	}
	rc := tfa.ResourceCheckInit(resourceId, &v, serviceFunc)
	_ = rc
}
func TestAccUnrelated(t *testing.T) {}`,
	}
	before := fixture(t, files)

	afterRam := map[string]string{}
	for k, v := range files {
		afterRam[k] = v
	}
	afterRam[svcFile] = strings.Replace(files[svcFile], "oldRam()", "newRam()", 1)
	scope := selectScope(before, fixture(t, afterRam), []string{svcFile})
	if len(scope.Blocked) != 0 || len(scope.FullPackages) != 0 ||
		!reflect.DeepEqual(scope.Packages, map[string][]string{dir: {"TestAccRamAttachment"}}) {
		t.Fatalf("resourceCheckInitWithDescribeMethod was not traced accurately: %+v", scope)
	}

	afterItem := map[string]string{}
	for k, v := range files {
		afterItem[k] = v
	}
	afterItem[svcFile] = strings.Replace(files[svcFile], "oldItem()", "newItem()", 1)
	scope = selectScope(before, fixture(t, afterItem), []string{svcFile})
	if len(scope.Blocked) != 0 || len(scope.FullPackages) != 0 ||
		!reflect.DeepEqual(scope.Packages, map[string][]string{dir: {"TestAccDemoItem"}}) {
		t.Fatalf("acctest.ResourceCheckInit was not traced accurately: %+v", scope)
	}
}

func TestAccScopeStandaloneSweepPackageDoesNotExpandOrBlock(t *testing.T) {
	const dir = "alicloud/service/demo"
	const svc = dir + "/service_alicloud_demo.go"
	const sweeper = "alicloud/sweep/sweeper_demo_test.go"
	const sweepInit = `func init() {
	res.AddTestSweepers("alicloud_demo", &res.Sweeper{
		Name: "alicloud_demo",
		F:    testSweepDemo,
		Dependencies: []string{"alicloud_dep"},
	})
}`
	files := map[string]string{
		dir + "/register.go":           `package demo; func ServicePackage() conns.ServicePackage { return conns.ServicePackage{SDKResources: []conns.SDKResource{{TypeName:"alicloud_demo",Factory: NewDemo}}} }`,
		dir + "/resource_demo.go":      `package demo; func NewDemo() *Resource { return nil }`,
		dir + "/resource_demo_test.go": `package demo_test; func TestAccDemo(t *testing.T) {}`,
		svc: `package demo
type Service struct{}
func NewService() *Service { return &Service{} }
func (s *Service) SweepDemo() { oldSweep() }`,
		sweeper: `package sweep_test
import (
	demo "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"
	res "github.com/hashicorp/terraform-plugin-testing/helper/resource"
)
` + sweepInit + `
func testSweepDemo(region string) error { demo.NewService().SweepDemo(); return nil }`,
	}
	before := fixture(t, files)
	after := map[string]string{}
	for k, v := range files {
		after[k] = v
	}
	after[svc] = strings.Replace(files[svc], "oldSweep()", "newSweep()", 1)
	scope := selectScope(before, fixture(t, after), []string{svc})
	if len(scope.Blocked) != 0 || len(scope.Packages) != 0 || len(scope.FullPackages) != 0 {
		t.Fatalf("standalone sweeper must not block or expand to resource AccTests: %+v", scope)
	}

	// If a resource also calls SweepDemo, that resource's AccTests must still be selected.
	withResourceCaller := map[string]string{}
	for k, v := range files {
		withResourceCaller[k] = v
	}
	withResourceCaller[dir+"/resource_demo.go"] = `package demo; func NewDemo() *Resource { NewService().SweepDemo(); return nil }`
	beforeWithRes := fixture(t, withResourceCaller)
	withResourceCaller[svc] = strings.Replace(withResourceCaller[svc], "oldSweep()", "newSweep()", 1)
	scope = selectScope(beforeWithRes, fixture(t, withResourceCaller), []string{svc})
	if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages, map[string][]string{dir: {"TestAccDemo"}}) {
		t.Fatalf("resource caller must still be selected alongside standalone sweeper: %+v", scope)
	}

	// Side effects or dynamic dependencies in alicloud/sweep init() must still block.
	for _, tc := range []struct {
		name, old, repl string
	}{
		{"side effect", "res.AddTestSweepers", "sideEffect(); res.AddTestSweepers"},
		{"dynamic deps", `[]string{"alicloud_dep"}`, "dynamicDeps()"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dirty := map[string]string{}
			for k, v := range files {
				dirty[k] = v
			}
			dirty[sweeper] = strings.Replace(files[sweeper], tc.old, tc.repl, 1)
			dirtyBefore := fixture(t, dirty)
			dirty[svc] = strings.Replace(dirty[svc], "oldSweep()", "newSweep()", 1)
			s := selectScope(dirtyBefore, fixture(t, dirty), []string{svc})
			if len(s.Blocked) == 0 {
				t.Fatalf("non-pure sweep init (%s) must remain blocked: %+v", tc.name, s)
			}
		})
	}
}

func TestAccScopeSkipsUnreferencedServiceMethodsSafely(t *testing.T) {
	const dir = "alicloud/service/demo"
	const svc = dir + "/service_alicloud_demo.go"
	base := map[string]string{
		svc: `package demo
type Service struct{}
func (s *Service) DescribeDead() string { return "old" }
func (s *Service) WaitForDead() string { return s.DescribeDead() }
func (s *Service) String() string { return "oldStr" }`,
		dir + "/resource_one.go":                  `package demo; func One() {}`,
		dir + "/resource_one_test.go":             `package demo_test; func TestAccOne(t *testing.T) {}`,
		dir + "/resource_two.go":                  `package demo; func Two() {}`,
		dir + "/resource_two_test.go":             `package demo_test; func TestAccTwo(t *testing.T) {}`,
		"alicloud/service/other/resource_test.go": `package other; import _ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"; func TestAccOther(t *testing.T) {}`,
	}
	before := fixture(t, base)

	// Transitive dead service method chain with 0 external callers is skipped without expanding scope.
	deadAfter := map[string]string{}
	for k, v := range base {
		deadAfter[k] = v
	}
	deadAfter[svc] = strings.Replace(base[svc], `"old"`, `"new"`, 1)
	scope := selectScope(before, fixture(t, deadAfter), []string{svc})
	if len(scope.Blocked) != 0 || len(scope.Packages) != 0 || len(scope.FullPackages) != 0 ||
		!reflect.DeepEqual(scope.UnreferencedDeclarations, []string{svc + ":DescribeDead"}) {
		t.Fatalf("unreferenced dead service method should be skipped cleanly: %+v", scope)
	}

	// Standard/external interface method names (e.g. String) must NOT be waived.
	strAfter := map[string]string{}
	for k, v := range base {
		strAfter[k] = v
	}
	strAfter[svc] = strings.Replace(base[svc], `"oldStr"`, `"newStr"`, 1)
	scope = selectScope(before, fixture(t, strAfter), []string{svc})
	if len(scope.Blocked) == 0 {
		t.Fatalf("external interface method String() must not be waived as dead: %+v", scope)
	}

	// Unresolved/ambiguous caller on the same method name must still block.
	ambig := map[string]string{}
	for k, v := range base {
		ambig[k] = v
	}
	ambig[dir+"/resource_one.go"] = `package demo; func One() { unknown().DescribeDead() }`
	beforeAmbig := fixture(t, ambig)
	ambig[svc] = strings.Replace(ambig[svc], `"old"`, `"new"`, 1)
	scope = selectScope(beforeAmbig, fixture(t, ambig), []string{svc})
	if len(scope.Blocked) == 0 {
		t.Fatalf("ambiguous caller must not be waived as dead: %+v", scope)
	}

	// Service method referenced only by a disabled SkipTestAcc* helper chain is skipped cleanly.
	skipOnly := map[string]string{}
	for k, v := range base {
		skipOnly[k] = v
	}
	skipOnly[dir+"/resource_one_test.go"] = `package demo_test
import demo "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"
func checkDeadDestroy() { (&demo.Service{}).DescribeDead() }
func SkipTestAccDead(t *testing.T) { checkDeadDestroy() }
func TestAccOne(t *testing.T) {}`
	beforeSkip := fixture(t, skipOnly)
	skipOnly[svc] = strings.Replace(skipOnly[svc], `"old"`, `"new"`, 1)
	scope = selectScope(beforeSkip, fixture(t, skipOnly), []string{svc})
	if len(scope.Blocked) != 0 || len(scope.Packages) != 0 ||
		!reflect.DeepEqual(scope.UnreferencedDeclarations, []string{svc + ":DescribeDead"}) {
		t.Fatalf("dead service method only reached by SkipTestAcc* should be skipped: %+v", scope)
	}
}

func serviceConstFixture(dir string) map[string]string {
	other := "alicloud/service/other"
	files := map[string]string{
		dir + "/root_compat.go": `package ecs
type NetworkType string
const (
	PUBLIC  = NetworkType("PUBLIC")
	PRIVATE = NetworkType("PRIVATE")
	Vpc     = NetworkType("Vpc")
)`,
		dir + "/register.go": `package ecs
func ServicePackage() conns.ServicePackage { return conns.ServicePackage{
	Resources: []conns.Resource{{TypeName: "alicloud_demo", Factory: NewDemo}},
} }`,
		dir + "/resource_demo.go":      `package ecs; type Resource struct{}; func NewDemo() Resource { _ = Vpc; return Resource{} }`,
		dir + "/resource_demo_test.go": `package ecs; import "testing"; func TestAccDemo(t *testing.T) {}`,
		other + "/register.go": `package other
func ServicePackage() conns.ServicePackage { return conns.ServicePackage{
	Resources: []conns.Resource{{TypeName: "alicloud_other", Factory: NewOther}},
} }`,
		other + "/resource_other.go": `package other; type Resource struct{}; func NewOther() Resource { return Resource{} }`,
		// A sibling service test that imports the package keeps the multi-package
		// fallback expansion of an unresolved consumer observable.
		other + "/resource_other_test.go": `package other_test
import (
	"testing"
	_ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
)
func TestAccOther(t *testing.T) {}`,
	}
	return files
}

func cloneSources(files map[string]string) map[string]string {
	cloned := make(map[string]string, len(files))
	for file, source := range files {
		cloned[file] = source
	}
	return cloned
}

const serviceConstHead = `package ecs
type NetworkType string
const (
	Vpc = NetworkType("Vpc")
)`

func TestUnitAccScopeDeletedUnreferencedServiceConst(t *testing.T) {
	const dir = "alicloud/service/ecs"
	const compat = dir + "/root_compat.go"

	t.Run("zero consumers is an empty scope", func(t *testing.T) {
		files := serviceConstFixture(dir)
		before := fixture(t, files)
		head := cloneSources(files)
		head[compat] = serviceConstHead
		scope := selectScope(before, fixture(t, head), []string{compat})
		if len(scope.Blocked) != 0 || len(scope.FullPackages) != 0 || len(scope.Packages) != 0 || len(scope.ResourceFiles) != 0 {
			t.Fatalf("deleted zero-consumer exported constants must not block or expand: %+v", scope)
		}
		if !reflect.DeepEqual(scope.UnreferencedDeclarations, []string{compat + ":PRIVATE", compat + ":PUBLIC"}) {
			t.Fatalf("unreferenced declarations = %v", scope.UnreferencedDeclarations)
		}
	})

	t.Run("resource consumer keeps the affected tests", func(t *testing.T) {
		files := serviceConstFixture(dir)
		files[dir+"/resource_demo.go"] = `package ecs; type Resource struct{}; func NewDemo() Resource { _ = PUBLIC; return Resource{} }`
		before := fixture(t, files)
		head := cloneSources(files)
		head[compat] = serviceConstHead
		scope := selectScope(before, fixture(t, head), []string{compat})
		if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages, map[string][]string{dir: {"TestAccDemo"}}) ||
			!reflect.DeepEqual(scope.ResourceFiles, []string{dir + "/resource_demo.go"}) {
			t.Fatalf("resource consumer was not tracked: %+v", scope)
		}
	})

	t.Run("cross-package consumer keeps the affected tests", func(t *testing.T) {
		const other = "alicloud/service/other"
		files := serviceConstFixture(dir)
		files[other+"/resource_other.go"] = `package other
import ecs "github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
type Resource struct{}
func NewOther() Resource { _ = ecs.PUBLIC; return Resource{} }`
		before := fixture(t, files)
		head := cloneSources(files)
		head[compat] = serviceConstHead
		scope := selectScope(before, fixture(t, head), []string{compat})
		if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages, map[string][]string{other: {"TestAccOther"}}) {
			t.Fatalf("cross-package consumer was not tracked: %+v", scope)
		}
	})

	t.Run("live helper consumer stays fail-closed", func(t *testing.T) {
		files := serviceConstFixture(dir)
		files[dir+"/helper.go"] = `package ecs; func readVisibility() string { return string(PUBLIC) }`
		before := fixture(t, files)
		head := cloneSources(files)
		head[compat] = serviceConstHead
		scope := selectScope(before, fixture(t, head), []string{compat})
		if len(scope.Packages) != 0 || len(scope.Blocked) == 0 ||
			!strings.Contains(strings.Join(scope.Blocked, " "), "cannot resolve production helper consumers for "+compat+":PUBLIC") {
			t.Fatalf("live helper consumer must remain fail-closed: %+v", scope)
		}
	})

	t.Run("deleted variable stays fail-closed", func(t *testing.T) {
		files := serviceConstFixture(dir)
		files[compat] = `package ecs
type NetworkType string
var PUBLIC = NetworkType("PUBLIC")
const Vpc = NetworkType("Vpc")`
		before := fixture(t, files)
		head := cloneSources(files)
		head[compat] = `package ecs
type NetworkType string
const Vpc = NetworkType("Vpc")`
		scope := selectScope(before, fixture(t, head), []string{compat})
		if len(scope.Packages) != 0 || len(scope.Blocked) == 0 ||
			!strings.Contains(strings.Join(scope.Blocked, " "), "cannot resolve production helper consumers for "+compat+":PUBLIC") {
			t.Fatalf("deleted package variable must remain fail-closed: %+v", scope)
		}
	})

	t.Run("modified constant stays fail-closed", func(t *testing.T) {
		files := serviceConstFixture(dir)
		before := fixture(t, files)
		head := cloneSources(files)
		head[compat] = `package ecs
type NetworkType string
const (
	PUBLIC  = NetworkType("PUBLIC_CHANGED")
	PRIVATE = NetworkType("PRIVATE")
	Vpc     = NetworkType("Vpc")
)`
		scope := selectScope(before, fixture(t, head), []string{compat})
		if len(scope.Packages) != 0 || len(scope.Blocked) == 0 ||
			!strings.Contains(strings.Join(scope.Blocked, " "), "cannot resolve production helper consumers for "+compat+":PUBLIC") {
			t.Fatalf("modified constant must remain fail-closed: %+v", scope)
		}
	})

	t.Run("deleted service file constant is an empty scope", func(t *testing.T) {
		const serviceFile = dir + "/service_demo.go"
		files := serviceConstFixture(dir)
		files[serviceFile] = "package ecs\nconst MaxRetries = 3\n"
		before := fixture(t, files)
		head := cloneSources(files)
		delete(head, serviceFile)
		scope := selectScope(before, fixture(t, head), []string{serviceFile})
		if len(scope.Blocked) != 0 || len(scope.FullPackages) != 0 || len(scope.Packages) != 0 || len(scope.ResourceFiles) != 0 {
			t.Fatalf("deleted zero-consumer service constant must not block or expand: %+v", scope)
		}
		if !reflect.DeepEqual(scope.UnreferencedDeclarations, []string{serviceFile + ":MaxRetries"}) {
			t.Fatalf("unreferenced declarations = %v", scope.UnreferencedDeclarations)
		}
	})
}

func TestAccScopeCrossPackageFallbackPrunesUnexportedReceivers(t *testing.T) {
	const demoSvc = "alicloud/service/demo/service_demo.go"
	base := map[string]string{
		demoSvc: `package demo
type privValidator struct{}
func (v privValidator) ValidateString() string { return "old" }
type Exported struct{}
func (e *Exported) Describe() string { return "old" }`,
		"alicloud/service/demo/resource_one.go":      `package demo; func One() {}`,
		"alicloud/service/demo/resource_one_test.go": `package demo_test; func TestAccOne(t *testing.T) {}`,
		"alicloud/service/other/resource_two_test.go": `package other
import _ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"
func TestAccOther(t *testing.T) { unknown().ValidateString() }`,
	}
	before := fixture(t, base)

	// Deleting methods on an unexported receiver must not inherit ambiguity from
	// cross-package fallback calls whose receivers cannot be resolved: values of
	// an unexported type cannot originate outside its package.
	head := map[string]string{}
	for k, v := range base {
		head[k] = v
	}
	head[demoSvc] = `package demo
type Exported struct{}
func (e *Exported) Describe() string { return "old" }`
	scope := selectScope(before, fixture(t, head), []string{demoSvc})
	if len(scope.Blocked) != 0 {
		t.Fatalf("cross-package fallback on unexported receivers must be pruned: %+v", scope.Blocked)
	}

	// A same-package unresolved caller on the same method name must still block.
	// Both snapshots keep resource_one.go identical so only the service file is
	// in the changed set, isolating the deletion from caller-file edits.
	ambig := map[string]string{}
	for k, v := range base {
		ambig[k] = v
	}
	ambig["alicloud/service/demo/resource_one.go"] = `package demo; func One() { unknown().ValidateString() }`
	ambigHead := map[string]string{}
	for k, v := range ambig {
		ambigHead[k] = v
	}
	ambigHead[demoSvc] = `package demo
type Exported struct{}
func (e *Exported) Describe() string { return "old" }`
	scope = selectScope(fixture(t, ambig), fixture(t, ambigHead), []string{demoSvc})
	if len(scope.Blocked) != 1 || !strings.Contains(scope.Blocked[0], "expand to 2 service packages") {
		t.Fatalf("same-package ambiguous caller must remain blocked: %+v", scope.Blocked)
	}
	if !strings.Contains(scope.Blocked[0], "privValidator.ValidateString") {
		t.Fatalf("same-package ambiguous caller block must name the deleted candidate: %+v", scope.Blocked)
	}

	// Methods on exported receivers keep the repo-wide fail-closed fallback.
	// Both snapshots keep resource_two_test.go identical; the only change is
	// the Describe method body in the service file.
	exportedBase := map[string]string{}
	for k, v := range base {
		exportedBase[k] = v
	}
	exportedBase["alicloud/service/other/resource_two_test.go"] = `package other
import _ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"
func TestAccOther(t *testing.T) { unknown().Describe() }`
	exportedHead := map[string]string{}
	for k, v := range exportedBase {
		exportedHead[k] = v
	}
	exportedHead[demoSvc] = `package demo
type privValidator struct{}
func (v privValidator) ValidateString() string { return "old" }
type Exported struct{}
func (e *Exported) Describe() string { return "new" }`
	scope = selectScope(fixture(t, exportedBase), fixture(t, exportedHead), []string{demoSvc})
	if len(scope.Blocked) != 1 || !strings.Contains(scope.Blocked[0], "expand to 2 service packages") {
		t.Fatalf("exported receiver method change must remain blocked: %+v", scope.Blocked)
	}
	if !strings.Contains(scope.Blocked[0], "Exported.Describe") {
		t.Fatalf("exported receiver method change block must name the candidate: %+v", scope.Blocked)
	}

	// An exported function returning the unexported type exposes it, so
	// cross-package callers may hold such a value and the fallback stays
	// fail-closed. Only the method body changes; the type, the factory and the
	// cross-package caller file are identical across both snapshots.
	exposedBase := map[string]string{}
	for k, v := range base {
		exposedBase[k] = v
	}
	exposedBase[demoSvc] = `package demo
type privValidator struct{}
func (v privValidator) ValidateString() string { return "old" }
func NewPriv() *privValidator { return &privValidator{} }
type Exported struct{}
func (e *Exported) Describe() string { return "old" }`
	exposedHead := map[string]string{}
	for k, v := range exposedBase {
		exposedHead[k] = v
	}
	exposedHead[demoSvc] = `package demo
type privValidator struct{}
func (v privValidator) ValidateString() string { return "new" }
func NewPriv() *privValidator { return &privValidator{} }
type Exported struct{}
func (e *Exported) Describe() string { return "old" }`
	scope = selectScope(fixture(t, exposedBase), fixture(t, exposedHead), []string{demoSvc})
	if len(scope.Blocked) != 1 || !strings.Contains(scope.Blocked[0], "expand to 2 service packages") {
		t.Fatalf("exposed unexported receiver must remain blocked: %+v", scope.Blocked)
	}
	if !strings.Contains(scope.Blocked[0], "privValidator.ValidateString") {
		t.Fatalf("exposed unexported receiver block must name the candidate: %+v", scope.Blocked)
	}
}

func TestAccScopeCrossPackageFallbackKeepsExposedUnexportedReceiverMethods(t *testing.T) {
	const demoSvc = "alicloud/service/demo/service_demo.go"
	base := map[string]string{
		demoSvc: `package demo
type privValidator struct{}
func (v privValidator) ValidateString() string { return "old" }
func NewPriv() *privValidator { return &privValidator{} }`,
		"alicloud/service/demo/resource_one.go":      `package demo; func One() {}`,
		"alicloud/service/demo/resource_one_test.go": `package demo_test; func TestAccOne(t *testing.T) {}`,
		"alicloud/service/other/resource_two_test.go": `package other
import _ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"
func TestAccOther(t *testing.T) { unknown().ValidateString() }`,
	}
	head := map[string]string{}
	for k, v := range base {
		head[k] = v
	}
	// Only the method is deleted: the unexported type and its exported factory
	// stay, so cross-package callers may hold a value of the unexported receiver
	// and the same-named fallback candidate must stay fail-closed, not pruned.
	head[demoSvc] = `package demo
type privValidator struct{}
func NewPriv() *privValidator { return &privValidator{} }`
	scope := selectScope(fixture(t, base), fixture(t, head), []string{demoSvc})
	if len(scope.Blocked) == 0 {
		t.Fatalf("method deletion on a factory-exposed unexported receiver must remain blocked: %+v", scope)
	}
	if len(scope.UnreferencedDeclarations) != 0 {
		t.Fatalf("exposed receiver method deletion must not be waived as unreferenced: %+v", scope.UnreferencedDeclarations)
	}
}

// The GAD-style validator chain: a framework-interface validator defined in a
// service file is only reachable through the resource's Schema method calling
// the unexported block helper that constructs it, and the resource is
// registered through ServicePackage. Changing a validator method body must
// select exactly the AccTests of that resource, not its package siblings and
// not unrelated packages.
func TestAccScopeGadStyleValidatorChainSelectsResourceTests(t *testing.T) {
	const dir = "alicloud/service/demo"
	const gadSvc = dir + "/service_gad_instance.go"
	svcOld := `package demo
import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)
type fwTimeoutDurationValidator struct{}
func (v fwTimeoutDurationValidator) Description(_ context.Context) string { return "old" }
func (v fwTimeoutDurationValidator) MarkdownDescription(_ context.Context) string { return "old" }
func (v fwTimeoutDurationValidator) ValidateString(_ context.Context, _ validator.StringRequest, _ *validator.StringResponse) {}
func fwTimeoutBlock() validator.StringValidator { return fwTimeoutDurationValidator{} }`
	base := map[string]string{
		dir + "/register.go": `package demo
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{Resources: []conns.Resource{
		{TypeName: "alicloud_gad_instance", Factory: NewGadInstanceResource},
		{TypeName: "alicloud_other", Factory: NewOther},
	}}
}`,
		dir + "/resource_gad_instance.go": `package demo
import "context"
type gadInstanceResource struct{}
func NewGadInstanceResource() *gadInstanceResource { return &gadInstanceResource{} }
func (r *gadInstanceResource) Schema(_ context.Context) { _ = fwTimeoutBlock() }`,
		dir + "/resource_gad_instance_test.go": `package demo_test
func TestAccGadInstanceBasic(t *testing.T) {}
func TestAccGadInstancePromote(t *testing.T) {}
func TestUnitGadSchema(t *testing.T) {}`,
		dir + "/resource_other.go":      `package demo; type otherResource struct{}; func NewOther() *otherResource { return &otherResource{} }`,
		dir + "/resource_other_test.go": `package demo_test; func TestAccOther(t *testing.T) {}`,
		gadSvc:                          svcOld,
	}
	want := map[string][]string{dir: {"TestAccGadInstanceBasic", "TestAccGadInstancePromote"}}

	// Description body change: the receiver type walk must cover the resource
	// file through fwTimeoutBlock -> Schema -> registration.
	head := map[string]string{}
	for k, v := range base {
		head[k] = v
	}
	head[gadSvc] = strings.Replace(svcOld, `Description(_ context.Context) string { return "old" }`,
		`Description(_ context.Context) string { return "new" }`, 1)
	scope := selectScope(fixture(t, base), fixture(t, head), []string{gadSvc})
	if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages, want) ||
		!reflect.DeepEqual(scope.ResourceFiles, []string{dir + "/resource_gad_instance.go"}) {
		t.Fatalf("GAD-style validator body change must select exactly the resource AccTests: %+v", scope)
	}
	if len(scope.UnreferencedDeclarations) != 0 {
		t.Fatalf("GAD-style validator must not be waived as unreferenced: %+v", scope.UnreferencedDeclarations)
	}

	// MarkdownDescription body change with foreign-pointer field access sites in
	// another package: resp.Definition.MarkdownDescription is a field access on
	// a foreign pointer, not a method call on the demo validator, so it must
	// not add candidates or select the other package.
	base2 := map[string]string{}
	for k, v := range base {
		base2[k] = v
	}
	base2["alicloud/service/other/resource_two.go"] = `package other
import fw "github.com/hashicorp/terraform-plugin-framework/function"
func definitionSummary(resp *fw.DefinitionResponse) string {
	if resp.Definition.Description == "" {
		return resp.Definition.MarkdownDescription
	}
	return resp.Definition.Description
}`
	base2["alicloud/service/other/resource_two_test.go"] = `package other_test
import (
	_ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"
	fw "github.com/hashicorp/terraform-plugin-framework/function"
)
func TestAccTwo(t *testing.T) { _ = definitionSummary(nil) }
func TestUnitTwoDefinition(t *testing.T) {
	resp := &fw.DefinitionResponse{}
	_ = resp.Definition.MarkdownDescription
}`
	head2 := map[string]string{}
	for k, v := range base2 {
		head2[k] = v
	}
	head2[gadSvc] = strings.Replace(svcOld, `MarkdownDescription(_ context.Context) string { return "old" }`,
		`MarkdownDescription(_ context.Context) string { return "new" }`, 1)
	scope = selectScope(fixture(t, base2), fixture(t, head2), []string{gadSvc})
	if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages, want) {
		t.Fatalf("GAD-style MarkdownDescription change must ignore foreign field access: %+v", scope)
	}
}

// The rds-style noise shape: test files in another package range over a
// []validator.String and call ValidateString on the loop variable. Those
// possible calls are name-matched candidates of the changed service validator,
// but their only callers are test declarations, so they must stay bounded:
// no cross-package block, no expansion, and the real registration chain in the
// home package still selects its own AccTests.
func TestAccScopeRdsStyleTestOnlyCallersStayBounded(t *testing.T) {
	const dir = "alicloud/service/demo"
	const gadSvc = dir + "/service_gad_instance.go"
	otherSites := `package other
import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)
func otherValidators(t *testing.T) []validator.String { return nil }
func TestUnitOtherFilter(t *testing.T) {
	for _, v := range otherValidators(t) {
		response := validator.StringResponse{}
		v.ValidateString(context.Background(), validator.StringRequest{}, &response)
	}
}
func checkFilterValues(t *testing.T, attributeName string) {
	validators := otherValidators(t)
	for _, filterValidator := range validators {
		response := validator.StringResponse{}
		filterValidator.ValidateString(context.Background(), validator.StringRequest{}, &response)
	}
}
func TestUnitOtherHelper(t *testing.T) { checkFilterValues(t, "ip_protocol") }
func TestAccOther(t *testing.T) {}`

	// Cross-package sites plus a demo-side registration chain: the changed
	// validator is reachable from the registered resource, so its AccTests are
	// selected precisely while the other package stays untouched.
	base := map[string]string{
		dir + "/register.go": `package demo
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{Resources: []conns.Resource{
		{TypeName: "alicloud_gad_instance", Factory: NewGadInstanceResource},
	}}
}`,
		dir + "/resource_gad_instance.go": `package demo
import "context"
type gadInstanceResource struct{}
func NewGadInstanceResource() *gadInstanceResource { return &gadInstanceResource{} }
func (r *gadInstanceResource) Schema(_ context.Context) { _ = fwFilterBlock() }`,
		dir + "/resource_gad_instance_test.go": `package demo_test
func TestAccGadInstanceBasic(t *testing.T) {}`,
		gadSvc: `package demo
type filterValidator struct{}
func (v filterValidator) ValidateString() string { return "old" }
func fwFilterBlock() filterValidator { return filterValidator{} }`,
		"alicloud/service/other/resource_two_test.go": otherSites,
	}
	head := map[string]string{}
	for k, v := range base {
		head[k] = v
	}
	head[gadSvc] = `package demo
type filterValidator struct{}
func (v filterValidator) ValidateString() string { return "new" }
func fwFilterBlock() filterValidator { return filterValidator{} }`
	scope := selectScope(fixture(t, base), fixture(t, head), []string{gadSvc})
	if len(scope.Blocked) != 0 ||
		!reflect.DeepEqual(scope.Packages, map[string][]string{dir: {"TestAccGadInstanceBasic"}}) ||
		!reflect.DeepEqual(scope.ResourceFiles, []string{dir + "/resource_gad_instance.go"}) {
		t.Fatalf("cross-package test-only candidates must stay bounded while the chain selects: %+v", scope)
	}

	// Same-package shape without any chain: the changed validator is only
	// referenced by same-package unit tests and helpers, so the walk is bounded
	// to unit coverage and selects nothing — no package-wide fan-out.
	svc := dir + "/service_demo.go"
	sameBase := map[string]string{
		svc: `package demo
type filterValidator struct{}
func (v filterValidator) ValidateString() string { return "old" }
type siblingValidator struct{}
func (v siblingValidator) ValidateString() string { return "x" }`,
		dir + "/resource_one_test.go": `package demo
import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)
func demoValidators(t *testing.T) []validator.String { return nil }
func TestUnitDemoFilter(t *testing.T) {
	for _, v := range demoValidators(t) {
		response := validator.StringResponse{}
		v.ValidateString(context.Background(), validator.StringRequest{}, &response)
	}
}
func checkDemoFilter(t *testing.T) {
	for _, v := range demoValidators(t) {
		v.ValidateString(context.Background(), validator.StringRequest{}, nil)
	}
}
func TestUnitDemoHelper(t *testing.T) { checkDemoFilter(t) }
func TestAccOne(t *testing.T) {}`,
	}
	sameHead := map[string]string{}
	for k, v := range sameBase {
		sameHead[k] = v
	}
	sameHead[svc] = `package demo
type filterValidator struct{}
func (v filterValidator) ValidateString() string { return "new" }
type siblingValidator struct{}
func (v siblingValidator) ValidateString() string { return "x" }`
	scope = selectScope(fixture(t, sameBase), fixture(t, sameHead), []string{svc})
	if len(scope.Packages) != 0 || len(scope.Blocked) != 0 || len(scope.FullPackages) != 0 ||
		len(scope.UnreferencedDeclarations) != 0 {
		t.Fatalf("same-package test-only callers must stay bounded to unit coverage: %+v", scope)
	}
}

// A validator referenced only from init() or from a package-level variable
// initializer has no callable owners, but the package still runs that code, so
// the method change must expand fail-closed to the package AccTests instead of
// being waived as unreferenced.
func TestAccScopeInitAndPackageVarExposureSeeds(t *testing.T) {
	const dir = "alicloud/service/demo"
	const svc = dir + "/service_demo.go"
	resFiles := map[string]string{
		dir + "/resource_one.go":      `package demo; func One() {}`,
		dir + "/resource_one_test.go": `package demo_test; func TestAccOne(t *testing.T) {}`,
	}

	baseInit := map[string]string{
		svc: `package demo
type seededValidator struct{}
func (v seededValidator) ValidateString() string { return "old" }
var slot *seededValidator
func init() { slot = &seededValidator{} }`,
	}
	for k, v := range resFiles {
		baseInit[k] = v
	}
	headInit := map[string]string{}
	for k, v := range baseInit {
		headInit[k] = v
	}
	headInit[svc] = `package demo
type seededValidator struct{}
func (v seededValidator) ValidateString() string { return "new" }
var slot *seededValidator
func init() { slot = &seededValidator{} }`
	scope := selectScope(fixture(t, baseInit), fixture(t, headInit), []string{svc})
	if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages, map[string][]string{dir: {"TestAccOne"}}) {
		t.Fatalf("init()-seeded validator change must expand fail-closed: %+v", scope)
	}
	if len(scope.UnreferencedDeclarations) != 0 {
		t.Fatalf("init()-seeded validator must not be waived as unreferenced: %+v", scope.UnreferencedDeclarations)
	}
	if reasons := strings.Join(scope.FullPackages[dir], " "); !strings.Contains(reasons, "cannot resolve service impact for "+svc+":ValidateString") {
		t.Fatalf("init()-seeded validator change must record the fail-closed reason: %+v", scope.FullPackages)
	}

	baseVar := map[string]string{
		svc: `package demo
type seededValidator struct{}
func (v seededValidator) ValidateString() string { return "old" }
var registered = seededValidator{}`,
	}
	for k, v := range resFiles {
		baseVar[k] = v
	}
	headVar := map[string]string{}
	for k, v := range baseVar {
		headVar[k] = v
	}
	headVar[svc] = `package demo
type seededValidator struct{}
func (v seededValidator) ValidateString() string { return "new" }
var registered = seededValidator{}`
	scope = selectScope(fixture(t, baseVar), fixture(t, headVar), []string{svc})
	if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages, map[string][]string{dir: {"TestAccOne"}}) {
		t.Fatalf("package-variable-seeded validator change must expand fail-closed: %+v", scope)
	}
	if len(scope.UnreferencedDeclarations) != 0 {
		t.Fatalf("package-variable-seeded validator must not be waived as unreferenced: %+v", scope.UnreferencedDeclarations)
	}
	if reasons := strings.Join(scope.FullPackages[dir], " "); !strings.Contains(reasons, "cannot resolve service impact for "+svc+":ValidateString") {
		t.Fatalf("package-variable-seeded validator change must record the fail-closed reason: %+v", scope.FullPackages)
	}
}

func TestAccScopeExposurePropagatesThroughReachableDeclarations(t *testing.T) {
	const demoSvc = "alicloud/service/demo/service_demo.go"
	caller := map[string]string{
		"alicloud/service/demo/resource_one.go":      `package demo; func One() {}`,
		"alicloud/service/demo/resource_one_test.go": `package demo_test; func TestAccOne(t *testing.T) {}`,
		"alicloud/service/other/resource_two_test.go": `package other
import _ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"
func TestAccOther(t *testing.T) { unknown().ValidateString() }`,
	}
	// An exported factory returning an unexported wrapper whose method returns
	// the unexported validator keeps the validator reachable from the exported
	// surface, so cross-package fallback candidates must stay fail-closed.
	base := map[string]string{}
	for k, v := range caller {
		base[k] = v
	}
	base[demoSvc] = `package demo
type privValidator struct{}
func (v privValidator) ValidateString() string { return "old" }
type wrapper struct{}
func NewWrapper() *wrapper { return &wrapper{} }
func (w *wrapper) Priv() privValidator { return privValidator{} }`
	head := map[string]string{}
	for k, v := range base {
		head[k] = v
	}
	head[demoSvc] = `package demo
type privValidator struct{}
type wrapper struct{}
func NewWrapper() *wrapper { return &wrapper{} }
func (w *wrapper) Priv() privValidator { return privValidator{} }`
	scope := selectScope(fixture(t, base), fixture(t, head), []string{demoSvc})
	if len(scope.Blocked) == 0 {
		t.Fatalf("transitively exposed unexported receiver must remain blocked: %+v", scope)
	}

	// An exported method on an exported receiver is itself part of the exported
	// surface, so its results expose the unexported type they mention.
	direct := map[string]string{}
	for k, v := range caller {
		direct[k] = v
	}
	direct[demoSvc] = `package demo
type privValidator struct{}
func (v privValidator) ValidateString() string { return "old" }
type Exported struct{}
func (e *Exported) Get() privValidator { return privValidator{} }`
	directHead := map[string]string{}
	for k, v := range direct {
		directHead[k] = v
	}
	directHead[demoSvc] = `package demo
type privValidator struct{}
type Exported struct{}
func (e *Exported) Get() privValidator { return privValidator{} }`
	scope = selectScope(fixture(t, direct), fixture(t, directHead), []string{demoSvc})
	if len(scope.Blocked) == 0 {
		t.Fatalf("exported method results must expose the unexported receiver: %+v", scope)
	}
}

func TestAccScopeDynamicFallbackKeepsCrossDirectoryTestMocks(t *testing.T) {
	const demoSvc = "alicloud/service/demo/service_demo.go"
	base := map[string]string{
		demoSvc: `package demo
type privValidator struct{}
func (v privValidator) ValidateString() string { return "old" }
func UseIt() { unknown().ValidateString() }`,
		"alicloud/service/demo/resource_one.go":      `package demo; func One() {}`,
		"alicloud/service/demo/resource_one_test.go": `package demo_test; func TestAccOne(t *testing.T) {}`,
		"alicloud/service/other/resource_two_test.go": `package other
import _ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"
type fakeValidator struct{}
func (f fakeValidator) ValidateString() string { return "fake" }
func TestAccOther(t *testing.T) {}`,
	}
	head := map[string]string{}
	for k, v := range base {
		head[k] = v
	}
	head[demoSvc] = `package demo
type privValidator struct{}
func UseIt() { unknown().ValidateString() }`
	// A production dynamic call resolves its fallback candidates repo-wide, so a
	// same-named test mock in another directory belongs to the impact analysis.
	scope := selectScope(fixture(t, base), fixture(t, head), []string{demoSvc})
	if len(scope.Blocked) == 0 {
		t.Fatalf("dynamic fallback method deletion must stay blocked: %+v", scope)
	}
	joined := strings.Join(scope.Blocked, "\n")
	if !strings.Contains(joined, "fakeValidator.ValidateString") {
		t.Fatalf("cross-directory test mock must be listed as a fallback candidate: %+v", scope.Blocked)
	}
}

func TestAccScopeServiceInitDeletionStaysFailClosed(t *testing.T) {
	const demoSvc = "alicloud/service/demo/service_demo.go"
	base := map[string]string{
		demoSvc: `package demo
func init() { _ = 1 }`,
		"alicloud/service/demo/resource_one.go":      `package demo; func One() {}`,
		"alicloud/service/demo/resource_one_test.go": `package demo_test; func TestAccOne(t *testing.T) {}`,
		"alicloud/service/other/resource_two_test.go": `package other
import _ "github.com/aliyun/terraform-provider-alicloud/alicloud/service/demo"
func TestAccOther(t *testing.T) {}`,
	}
	head := map[string]string{}
	for k, v := range base {
		head[k] = v
	}
	head[demoSvc] = `package demo`
	// A package initializer cannot be referenced by name, so an absence of
	// callers is no proof of safety: deleting it must stay fail-closed.
	scope := selectScope(fixture(t, base), fixture(t, head), []string{demoSvc})
	if len(scope.UnreferencedDeclarations) != 0 {
		t.Fatalf("service init deletion must not be waived as unreferenced: %+v", scope.UnreferencedDeclarations)
	}
	if len(scope.Blocked) == 0 && len(scope.FullPackages) == 0 {
		t.Fatalf("service init deletion must stay fail-closed: %+v", scope)
	}
}

func TestAccScopeResolvesFactoryAliasesAndConcreteStructMismatch(t *testing.T) {
	const dir = "alicloud/service/vpc"
	const svc = dir + "/service_alicloud_vpc.go"
	files := map[string]string{
		svc: `package vpc
type VpcService struct{}
func NewVpcService() *VpcService { return &VpcService{} }
func (s *VpcService) WaitForRouteEntry() error { return oldWait() }
func (s *VpcService) DescribeRouteEntry() error { return oldDesc() }
type VpcServiceV2 struct{}
func NewVpcServiceV2() *VpcServiceV2 { return &VpcServiceV2{} }
type OtherService struct{}
func (s *OtherService) DescribeLegacy() error { return oldLegacy() }`,
		dir + "/acc_typealiases_test.go": `package vpc_test
import vpc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpc"
var NewVpcService = vpc.NewVpcService
var NewVpcServiceV2 = vpc.NewVpcServiceV2`,
		dir + "/resource_route_entry_test.go": `package vpc_test
import (
	"testing"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
)
func TestAccRouteEntry_wait(t *testing.T) {
	svc := NewVpcService()
	_ = svc.WaitForRouteEntry()
}
func TestAccRouteEntry_desc(t *testing.T) {
	var v map[string]interface{}
	_ = acctest.ResourceCheckInitWithDescribeMethod("alicloud_route_entry.default", &v, func() interface{} {
		return NewVpcService()
	}, "DescribeRouteEntry")
}
func TestAccRouteEntry_typoOnV2(t *testing.T) {
	var v map[string]interface{}
	_ = acctest.ResourceCheckInitWithDescribeMethod("alicloud_legacy.default", &v, func() interface{} {
		return NewVpcServiceV2()
	}, "DescribeLegacy")
}
func TestAccRouteEntry_unrelated(t *testing.T) {}`,
	}
	before := fixture(t, files)

	afterWait := map[string]string{}
	for k, v := range files {
		afterWait[k] = v
	}
	afterWait[svc] = strings.Replace(files[svc], "oldWait()", "newWait()", 1)
	scope := selectScope(before, fixture(t, afterWait), []string{svc})
	if len(scope.Blocked) != 0 || len(scope.FullPackages) != 0 ||
		!reflect.DeepEqual(scope.Packages, map[string][]string{dir: {"TestAccRouteEntry_wait"}}) {
		t.Fatalf("factory alias direct call was not resolved: %+v", scope)
	}

	afterDesc := map[string]string{}
	for k, v := range files {
		afterDesc[k] = v
	}
	afterDesc[svc] = strings.Replace(files[svc], "oldDesc()", "newDesc()", 1)
	scope = selectScope(before, fixture(t, afterDesc), []string{svc})
	if len(scope.Blocked) != 0 || len(scope.FullPackages) != 0 ||
		!reflect.DeepEqual(scope.Packages, map[string][]string{dir: {"TestAccRouteEntry_desc"}}) {
		t.Fatalf("factory alias inside ResourceCheckInitWithDescribeMethod was not resolved: %+v", scope)
	}

	// A concrete struct (*VpcServiceV2) missing DescribeLegacy must NOT create an ambiguity edge onto OtherService.DescribeLegacy.
	afterLegacy := map[string]string{}
	for k, v := range files {
		afterLegacy[k] = v
	}
	afterLegacy[svc] = strings.Replace(files[svc], "oldLegacy()", "newLegacy()", 1)
	scope = selectScope(before, fixture(t, afterLegacy), []string{svc})
	if len(scope.Blocked) != 0 || len(scope.Packages) != 0 ||
		!reflect.DeepEqual(scope.UnreferencedDeclarations, []string{svc + ":DescribeLegacy"}) {
		t.Fatalf("concrete struct mismatch leaked ambiguity onto another receiver: %+v", scope)
	}
}

func TestUnitGoModIndirectPromotionIsSemanticallyUnchanged(t *testing.T) {
	base := `module github.com/aliyun/terraform-provider-alicloud

go 1.22

toolchain go1.22.7

require (
	github.com/alibabacloud-go/tea-roa-utils v1.1.5 // indirect
	github.com/alibabacloud-go/tea v1.2.0
)

require github.com/hashicorp/terraform-plugin-framework v1.9.0
`
	head := `module github.com/aliyun/terraform-provider-alicloud

go 1.22

toolchain go1.22.7

require (
	// ROA root context client is now a direct dependency.
	github.com/alibabacloud-go/tea v1.2.0
	github.com/hashicorp/terraform-plugin-framework v1.9.0
)

require github.com/alibabacloud-go/tea-roa-utils v1.1.5
`
	if !goModSemanticallyUnchanged(parseGoMod([]byte(base)), parseGoMod([]byte(head))) {
		t.Fatal("indirect promotion plus reordering and comments flagged as a dependency change")
	}
}

func TestUnitGoModRealChangesStillRequireManualReview(t *testing.T) {
	const base = `module github.com/aliyun/terraform-provider-alicloud

go 1.22

require github.com/alibabacloud-go/tea v1.2.0

require github.com/alibabacloud-go/tea-roa-utils v1.1.5 // indirect

replace github.com/alibabacloud-go/tea => github.com/alibabacloud-go/tea v1.2.1

exclude github.com/alibabacloud-go/old v0.9.0

retract v1.0.0
`
	cases := map[string]string{
		"version bump":              strings.Replace(base, "tea v1.2.0", "tea v1.3.0", 1),
		"new dependency":            base + "\nrequire github.com/alibabacloud-go/new v2.0.0\n",
		"removed dependency":        strings.Replace(base, "require github.com/alibabacloud-go/tea v1.2.0\n\n", "", 1),
		"replace target change":     strings.Replace(base, "tea v1.2.1", "tea v1.2.2", 1),
		"replace removed":           strings.Replace(base, "\nreplace github.com/alibabacloud-go/tea => github.com/alibabacloud-go/tea v1.2.1\n", "", 1),
		"go version change":         strings.Replace(base, "go 1.22", "go 1.23", 1),
		"module change":             strings.Replace(base, "module github.com/aliyun/terraform-provider-alicloud", "module github.com/aliyun/terraform-provider-alicloud/v2", 1),
		"toolchain change":          strings.Replace(base, "go 1.22\n", "go 1.22\n\ntoolchain go1.23.0\n", 1),
		"exclude added":             base + "\nexclude github.com/alibabacloud-go/old v0.8.0\n",
		"retract added":             base + "\nretract [v1.1.0, v1.2.0]\n",
		"unknown directive added":   base + "\ngodebug default=go1.22\n",
		"conflicting duplicates":    base + "\nrequire github.com/alibabacloud-go/tea v1.3.0\n",
		"unterminated quoted token": strings.Replace(base, "tea v1.2.0", `tea "v1.2.0`, 1),
		"unterminated block":        strings.Replace(base, "retract v1.0.0", "retract (\n\tv1.0.0", 1),
	}
	for name, head := range cases {
		if goModSemanticallyUnchanged(parseGoMod([]byte(base)), parseGoMod([]byte(head))) {
			t.Fatalf("%s waived a real dependency change", name)
		}
	}
}

func TestUnitGoModFormattingOnlyChangesAreUnchanged(t *testing.T) {
	const base = `module github.com/aliyun/terraform-provider-alicloud

go 1.22

require (
	github.com/alibabacloud-go/tea v1.2.0 // indirect
	github.com/alibabacloud-go/tea-roa-utils v1.1.5
)

retract [v1.0.0,v1.2.0]
`
	head := `module github.com/aliyun/terraform-provider-alicloud

go 1.22

// only comments, marker position and block layout differ
require (
	github.com/alibabacloud-go/tea-roa-utils v1.1.5
	github.com/alibabacloud-go/tea v1.2.0
)

retract [v1.0.0, v1.2.0]
`
	if !goModSemanticallyUnchanged(parseGoMod([]byte(base)), parseGoMod([]byte(head))) {
		t.Fatal("formatting-only go.mod change flagged as a dependency change")
	}
}

func TestUnitModuleFilesLeaveCallGraphSelectionToDependencyGate(t *testing.T) {
	const dir = "alicloud/service/cloudmonitorservice"
	const file = dir + "/resource_cms_subscription_test.go"
	const source = `package cloudmonitorservice
import at "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
func TestAccCmsSubscription_basic(t *testing.T) { at.Region(t, at.Steps()) }
`
	before := fixture(t, map[string]string{file: source})
	after := fixture(t, map[string]string{file: strings.Replace(source, "at.Steps()", "at.Steps(resourceCmsSubscription)", 1)})
	scope := selectScope(before, after, []string{file, "go.mod"})
	if len(scope.Blocked) != 0 || len(scope.Packages[dir]) != 1 {
		t.Fatalf("module file blanket-blocked call graph selection: %+v", scope)
	}
}

// accscopeSourceDir resolves the on-disk directory holding main.go and
// layout.go. -trimpath builds record module-relative paths in
// runtime.Caller, so that directory is only used when it really exists on
// disk; otherwise fall back to paths reachable from the test binary's
// working directory, which go test sets to the package source directory.
func accscopeSourceDir(t *testing.T) string {
	t.Helper()
	if _, thisFile, _, ok := runtime.Caller(0); ok {
		if dir := filepath.Dir(thisFile); fileExists(filepath.Join(dir, "main.go")) {
			return dir
		}
	}
	for _, dir := range []string{".", filepath.Join("scripts", "ci", "accscope")} {
		if fileExists(filepath.Join(dir, "main.go")) {
			if abs, err := filepath.Abs(dir); err == nil {
				return abs
			}
		}
	}
	t.Fatal("cannot locate accscope source directory for the subprocess gate test")
	return ""
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestUnitDependencyGate(t *testing.T) {
	sourceDir := accscopeSourceDir(t)
	dir := t.TempDir()
	t.Chdir(dir)
	run := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-c", "core.hooksPath=/dev/null", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s: %v", args, out, err)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	run("config", "user.name", "Scope fixture")
	run("config", "user.email", "scope@example.invalid")
	const testFile = "alicloud/service/cloudmonitorservice/resource_cms_subscription_test.go"
	const testSource = `package cloudmonitorservice
import at "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
func TestAccCmsSubscription_basic(t *testing.T) { at.Region(t, at.Steps()) }
`
	const baseMod = `module github.com/aliyun/terraform-provider-alicloud

go 1.22

require (
	github.com/alibabacloud-go/tea v1.2.0
	github.com/alibabacloud-go/tea-roa-utils v1.1.5 // indirect
)
`
	indirectPromotion := `module github.com/aliyun/terraform-provider-alicloud

go 1.22

require (
	github.com/alibabacloud-go/tea v1.2.0
)

require github.com/alibabacloud-go/tea-roa-utils v1.1.5
`
	realChange := strings.Replace(baseMod, "tea v1.2.0", "tea v1.3.0", 1)
	sumBase := "hash a\n"
	sumChanged := "hash b\n"
	changedTestSource := strings.Replace(testSource, "at.Steps()", "at.Steps(resourceCmsSubscription)", 1)
	commit := func(mod, sum, test string) {
		t.Helper()
		if err := os.WriteFile("go.mod", []byte(mod), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile("go.sum", []byte(sum), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(testFile), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(testFile, []byte(test), 0600); err != nil {
			t.Fatal(err)
		}
		run("add", ".")
		run("commit", "-qm", "snapshot")
	}
	commit(baseMod, sumBase, testSource)
	base := run("rev-parse", "HEAD")
	scopes := func(base, head string) accScope {
		t.Helper()
		cmd := exec.Command("go", "run", filepath.Join(sourceDir, "main.go"), filepath.Join(sourceDir, "layout.go"), "-base", base, "-head", head)
		cmd.Env = append(os.Environ(), "GO111MODULE=off", "GOWORK=off")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("accscope run: %v: %s", err, stderr.String())
		}
		var scope accScope
		if err := json.Unmarshal(out, &scope); err != nil {
			t.Fatalf("accscope output: %v: %s", err, out)
		}
		return scope
	}
	t.Run("indirect promotion derives ACC scope from the call graph", func(t *testing.T) {
		commit(indirectPromotion, sumBase, changedTestSource)
		head := run("rev-parse", "HEAD")
		scope := scopes(base, head)
		if len(scope.Blocked) != 0 {
			t.Fatalf("semantically unchanged go.mod still blocked: %v", scope.Blocked)
		}
		if len(scope.Packages["alicloud/service/cloudmonitorservice"]) != 1 {
			t.Fatalf("call graph selection missing: %+v", scope)
		}
		if len(dependencyBlockers(base, head, []string{"go.mod"})) != 0 {
			t.Fatal("dependencyBlockers disagreed with the end-to-end gate")
		}
	})
	t.Run("real dependency change stays blocked", func(t *testing.T) {
		commit(realChange, sumBase, changedTestSource)
		head := run("rev-parse", "HEAD")
		want := "manual ACC scope decision required for shared dependency change: go.mod"
		scope := scopes(base, head)
		if !reflect.DeepEqual(scope.Blocked, []string{want}) {
			t.Fatalf("real dependency change not blocked: %v", scope.Blocked)
		}
		if blockers := dependencyBlockers(base, head, []string{"go.mod"}); !reflect.DeepEqual(blockers, []string{want}) {
			t.Fatalf("dependencyBlockers missed the real change: %v", blockers)
		}
	})
	t.Run("go.sum change stays blocked", func(t *testing.T) {
		commit(indirectPromotion, sumChanged, changedTestSource)
		head := run("rev-parse", "HEAD")
		want := "manual ACC scope decision required for shared dependency change: go.sum"
		scope := scopes(base, head)
		if !reflect.DeepEqual(scope.Blocked, []string{want}) {
			t.Fatalf("go.sum change not blocked: %v", scope.Blocked)
		}
	})
	t.Run("missing module file fails closed", func(t *testing.T) {
		if err := os.Remove("go.mod"); err != nil {
			t.Fatal(err)
		}
		run("add", ".")
		run("commit", "-qm", "drop go.mod")
		head := run("rev-parse", "HEAD")
		want := "manual ACC scope decision required for shared dependency change: go.mod"
		if blockers := dependencyBlockers(base, head, []string{"go.mod"}); !reflect.DeepEqual(blockers, []string{want}) {
			t.Fatalf("removed go.mod not blocked: %v", blockers)
		}
	})
}

func TestUnitGoModQuotedReplacementPathsStayDistinct(t *testing.T) {
	const base = `module example.com/m

go 1.22

require github.com/x/y v1.0.0 // indirect

replace example.com/a => "./fixture one"
`
	// The quoted replacement target is identical on both sides, so removing
	// only the indirect marker stays semantically unchanged.
	head := strings.Replace(base, " // indirect", "", 1)
	if !goModSemanticallyUnchanged(parseGoMod([]byte(base)), parseGoMod([]byte(head))) {
		t.Fatal("identical quoted replacement plus indirect promotion flagged as a dependency change")
	}
	// A second space inside the quoted path selects a different local module
	// directory: the two targets must not collapse into one semantic entry.
	wider := strings.Replace(base, `replace example.com/a => "./fixture one"`, `replace example.com/a => "./fixture  one"`, 1)
	if goModSemanticallyUnchanged(parseGoMod([]byte(base)), parseGoMod([]byte(wider))) {
		t.Fatal("quoted replacement paths differing in inner whitespace collapsed into one entry")
	}
	// `//` inside a quoted string is part of the path, not a comment, so a
	// different quoted path is still a real change.
	slashy := strings.Replace(base, `replace example.com/a => "./fixture one"`, `replace example.com/a => "./fixture//two"`, 1)
	if goModSemanticallyUnchanged(parseGoMod([]byte(base)), parseGoMod([]byte(slashy))) {
		t.Fatal("quoted replacement path containing slashes collapsed into a comment")
	}
}

func TestUnitGoModUnsupportedLexicalConstructsFailClosed(t *testing.T) {
	const clean = `module example.com/m

go 1.22

require github.com/x/y v1.0.0 // indirect

replace example.com/a => ./fixture
`
	// Each construct appears identically on both sides and only the indirect
	// marker moves. The lexer does not fully support these constructs, so the
	// gate cannot prove the module graph is unchanged and must fail closed.
	unsupported := []string{
		`replace example.com/a => "./x\"y"`,
		"replace example.com/a => `./x y`",
		`replace example.com/a => "./unterminated`,
		`replace example.com/a => "glued"extra`,
		`require example.com/ab"cd v1.0.0`,
		`godebug default=go1.22`,
	}
	for _, construct := range unsupported {
		base := strings.Replace(clean, `replace example.com/a => ./fixture`, construct, 1)
		head := strings.Replace(base, " // indirect", "", 1)
		if goModSemanticallyUnchanged(parseGoMod([]byte(base)), parseGoMod([]byte(head))) {
			t.Fatalf("unsupported construct waved through as semantically unchanged: %q", construct)
		}
	}
}

func TestUnitGoModUnknownDirectivesNeverPassTheGate(t *testing.T) {
	const base = `module example.com/m

go 1.22

require github.com/x/y v1.0.0 // indirect

tool golang.org/x/tools/cmd/stringer
`
	// The unknown directive is byte-identical on both sides and only the
	// indirect marker moves; the parser does not understand the directive's
	// semantics or ordering, so the manual blocker must stay.
	head := strings.Replace(base, " // indirect", "", 1)
	if goModSemanticallyUnchanged(parseGoMod([]byte(base)), parseGoMod([]byte(head))) {
		t.Fatal("identical unknown directive plus indirect promotion waved through as unchanged")
	}
}

func TestUnitGoModDuplicateDirectivesFailClosed(t *testing.T) {
	const base = `module example.com/m

go 1.22

require github.com/x/y v1.0.0

replace example.com/a => ./fixture

exclude example.com/old v0.9.0

retract v1.0.0
`
	// Even entries that duplicate an identical value are malformed module
	// files; normalizing them into the same map entry would treat an invalid
	// file as proof that nothing changed.
	duplicates := map[string]string{
		"require": base + "\nrequire github.com/x/y v1.0.0\n",
		"replace": base + "\nreplace example.com/a => ./fixture\n",
		"exclude": base + "\nexclude example.com/old v0.9.0\n",
		"retract": base + "\nretract v1.0.0\n",
	}
	for name, head := range duplicates {
		if goModSemanticallyUnchanged(parseGoMod([]byte(base)), parseGoMod([]byte(head))) {
			t.Fatalf("identical duplicate %s entry normalized away as a no-op", name)
		}
	}
}

func TestUnitGoModGluedCommentSuffixesFailClosed(t *testing.T) {
	const base = `module example.com/m

go 1.22

require github.com/x/y v1.0.0 // indirect

replace example.com/a => "./fixture one"
`
	promoted := strings.Replace(base, " // indirect", "", 1)
	// Control: removing only the indirect marker stays semantically unchanged.
	if !goModSemanticallyUnchanged(parseGoMod([]byte(base)), parseGoMod([]byte(promoted))) {
		t.Fatal("indirect promotion flagged as a dependency change")
	}
	// A `//` glued to a token is not a comment in go.mod grammar: the module
	// file is malformed, so the gate must fail closed instead of silently
	// truncating the token and comparing the stripped values as equal.
	heads := map[string]string{
		"glued version suffix":     strings.Replace(promoted, "github.com/x/y v1.0.0", "github.com/x/y v1.0.0//canary", 1),
		"glued indirect comment":   strings.Replace(promoted, "v1.0.0\n", "v1.0.0// indirect\n", 1),
		"glued suffix after quote": strings.Replace(promoted, `=> "./fixture one"`, `=> "./fixture one"//x`, 1),
	}
	for name, head := range heads {
		if goModSemanticallyUnchanged(parseGoMod([]byte(base)), parseGoMod([]byte(head))) {
			t.Fatalf("glued // suffix waved through as semantically unchanged: %s", name)
		}
	}
	// Even when the same glued suffix appears on both sides, both files are
	// malformed: identical junk must not become proof that nothing changed.
	gluedBase := strings.Replace(base, "github.com/x/y v1.0.0", "github.com/x/y v1.0.0//canary", 1)
	gluedHead := strings.Replace(gluedBase, " // indirect", "", 1)
	if goModSemanticallyUnchanged(parseGoMod([]byte(gluedBase)), parseGoMod([]byte(gluedHead))) {
		t.Fatal("identical glued // suffix on both sides normalized away as a no-op")
	}
}
