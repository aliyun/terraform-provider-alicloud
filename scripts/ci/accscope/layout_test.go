package main

import (
	"reflect"
	"strings"
	"testing"
)

func layoutFixture() map[string]string {
	return map[string]string{
		"alicloud/service/demo/register.go": `package demo
func ServicePackage() conns.ServicePackage { return conns.ServicePackage{
 Resources: []conns.Resource{{TypeName: "alicloud_demo", Factory: NewDemo}, {TypeName: "alicloud_demo_alias", Factory: NewDemo}},
} }`,
		"alicloud/service/demo/resource_demo.go": `package demo
type Resource struct{}
func NewDemo() Resource { return Resource{} }`,
		"alicloud/service/demo/resource_demo_test.go": `package demo
import "testing"
func TestAccDemo(t *testing.T) {}
func TestUnitDemo(t *testing.T) {}`,
	}
}

func TestLayoutNewFilesHaveActionableDestinations(t *testing.T) {
	for _, tc := range []struct{ file, code, target string }{
		{"resource_demo_helpers.go", "LAYOUT001", "resource_demo.go"},
		{"resource_demo_decode.go", "LAYOUT001", "resource_demo.go"},
		{"resource_demo_unit_test.go", "LAYOUT002", "resource_demo_test.go"},
		{"resource_demo_helpers_test.go", "LAYOUT002", "resource_demo_test.go"},
		{"resource_unknown.go", "LAYOUT004", "register.go"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			files := layoutFixture()
			before := fixture(t, files)
			file := "alicloud/service/demo/" + tc.file
			files[file] = "package demo; func helper() {}"
			issues := layoutIssues(before, fixture(t, files), []string{file})
			if len(issues) != 1 || issues[0].Code != tc.code || !strings.Contains(issues[0].Fix, tc.target) || issues[0].Guide != layoutGuide || issues[0].Line != 1 {
				t.Fatalf("not actionable: %+v", issues)
			}
		})
	}
}

func TestLayoutGrandfathersExistingSplitFiles(t *testing.T) {
	files := layoutFixture()
	file := "alicloud/service/demo/resource_demo_helpers.go"
	files[file] = "package demo; func helper() { old() }"
	before := fixture(t, files)
	files[file] = "package demo; func helper() { changed() }"
	if got := layoutIssues(before, fixture(t, files), []string{file}); len(got) != 0 {
		t.Fatal(got)
	}
	delete(files, file)
	if got := layoutIssues(before, fixture(t, files), []string{file}); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestLayoutKeepsInternalUnitExternalAcceptanceBoundary(t *testing.T) {
	for _, external := range []bool{false, true} {
		files := layoutFixture()
		if external {
			files["alicloud/service/demo/resource_demo_test.go"] = "package demo_test; import \"testing\"; func TestAccDemo(t *testing.T) {}"
		}
		before := fixture(t, files)
		file := "alicloud/service/demo/resource_demo_unit_test.go"
		files[file] = "package demo; import \"testing\"; func TestUnitDemo(t *testing.T) {}"
		issues := layoutIssues(before, fixture(t, files), []string{file})
		if (len(issues) == 0) != external {
			t.Fatalf("external=%v: %+v", external, issues)
		}
	}
}

func TestLayoutRejectsTopicSplitComplementaryTests(t *testing.T) {
	files := layoutFixture()
	files["alicloud/service/demo/resource_demo_test.go"] = "package demo_test; import \"testing\"; func TestAccDemo(t *testing.T) {}"
	before := fixture(t, files)

	body := "alicloud/service/demo/resource_demo_body_test.go"
	state := "alicloud/service/demo/resource_demo_state_test.go"
	files[body] = "package demo; import \"testing\"; func TestUnitDemoBody(t *testing.T) {}"
	files[state] = "package demo; import \"testing\"; func TestUnitDemoState(t *testing.T) {}"

	issues := layoutIssues(before, fixture(t, files), []string{body, state})
	if len(issues) != 2 {
		t.Fatalf("expected 2 LAYOUT002 issues for topic-split complementary tests, got %+v", issues)
	}
	for _, issue := range issues {
		if issue.Code != "LAYOUT002" || !strings.Contains(issue.Fix, "alicloud/service/demo/resource_demo_unit_test.go") {
			t.Fatalf("unexpected issue: %+v", issue)
		}
	}

	delete(files, body)
	delete(files, state)
	unit := "alicloud/service/demo/resource_demo_unit_test.go"
	files[unit] = "package demo; import \"testing\"; func TestUnitDemoBody(t *testing.T) {}; func TestUnitDemoState(t *testing.T) {}"
	if got := layoutIssues(before, fixture(t, files), []string{unit}); len(got) != 0 {
		t.Fatalf("canonical complementary unit test should pass: %+v", got)
	}
}

func TestLayoutServiceSplitTestsFollowSingleComplementaryUnitRule(t *testing.T) {
	files := layoutFixture()
	files["alicloud/service/demo/service.go"] = "package demo; func Shared() {}"
	files["alicloud/service/demo/service_contact.go"] = "package demo; func redact() {}"
	files["alicloud/service/demo/service_contact_test.go"] = "package demo_test; import \"testing\"; func TestUnitServiceContact(t *testing.T) {}"
	before := fixture(t, files)

	// Topic-split complementary test under named service file must converge to *_unit_test.go.
	redact := "alicloud/service/demo/service_contact_redact_test.go"
	files[redact] = "package demo; import \"testing\"; func TestUnitServiceContactRedact(t *testing.T) {}"
	issues := layoutIssues(before, fixture(t, files), []string{redact})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || !strings.Contains(issues[0].Fix, "alicloud/service/demo/service_contact_unit_test.go") {
		t.Fatalf("expected LAYOUT002 pointing to service_contact_unit_test.go, got %+v", issues)
	}

	// Canonical complementary unit test under named service file is legal.
	delete(files, redact)
	unit := "alicloud/service/demo/service_contact_unit_test.go"
	files[unit] = "package demo; import \"testing\"; func TestUnitServiceContactRedact(t *testing.T) {}"
	if got := layoutIssues(before, fixture(t, files), []string{unit}); len(got) != 0 {
		t.Fatalf("canonical complementary service unit test should pass: %+v", got)
	}

	// Same-package *_unit_test.go under named service file must merge into service_contact_test.go.
	files[unit] = "package demo_test; import \"testing\"; func TestUnitServiceContactExtra(t *testing.T) {}"
	issues = layoutIssues(before, fixture(t, files), []string{unit})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || !strings.Contains(issues[0].Fix, "alicloud/service/demo/service_contact_test.go") {
		t.Fatalf("expected LAYOUT002 pointing to service_contact_test.go, got %+v", issues)
	}

	// Supplemental test beside generic service.go should not be misattributed as a service.go split.
	delete(files, unit)
	genericExtra := "alicloud/service/demo/service_helper_test.go"
	files[genericExtra] = "package demo; import \"testing\"; func TestUnitSharedHelper(t *testing.T) {}"
	if got := layoutIssues(before, fixture(t, files), []string{genericExtra}); len(got) != 0 {
		t.Fatalf("generic service supplemental test should remain legal: %+v", got)
	}
}

func TestLayoutNamedServiceCanonicalUnitTestWithExternalCompanion(t *testing.T) {
	namedServiceFixture := func() map[string]string {
		return map[string]string{
			"alicloud/service/ga/register.go": `package ga
func ServicePackage() conns.ServicePackage { return conns.ServicePackage{
 Resources: []conns.Resource{{TypeName: "alicloud_ga_resource_attachment", Factory: NewGaResourceAttachment}},
} }`,
			"alicloud/service/ga/resource_ga_resource_attachment.go": `package ga
type ResourceAttachment struct{}
func NewGaResourceAttachment() ResourceAttachment { return ResourceAttachment{} }`,
			"alicloud/service/ga/resource_ga_resource_attachment_test.go": `package ga_test
import "testing"
func TestAccGaResourceAttachment(t *testing.T) {}`,
			"alicloud/service/ga/service_alicloud_ga_resource_attachment.go": `package ga
func privateGaHelper() {}`,
		}
	}
	unit := "alicloud/service/ga/service_alicloud_ga_resource_attachment_unit_test.go"
	unitSource := `package ga
import "testing"
func TestUnitGaResourceAttachmentRequestNotSentIsDeterminate(t *testing.T) {}`

	// Canonical internal unit test for a named service owner is legal beside an
	// external resource companion even when the service companion target is absent.
	files := namedServiceFixture()
	before := fixture(t, files)
	files[unit] = unitSource
	if issues := layoutIssues(before, fixture(t, files), []string{unit}); len(issues) != 0 {
		t.Fatalf("canonical named service unit test with external resource companion should pass: %+v", issues)
	}

	// Same-package default companion for a named service owner must converge to
	// the canonical <owner>_unit_test.go instead of bypassing the complementary check.
	files = namedServiceFixture()
	before = fixture(t, files)
	companion := "alicloud/service/ga/service_alicloud_ga_resource_attachment_test.go"
	files[companion] = unitSource
	issues := layoutIssues(before, fixture(t, files), []string{companion})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || !strings.Contains(issues[0].Fix, unit) {
		t.Fatalf("expected LAYOUT002 pointing to canonical named service unit test, got %+v", issues)
	}

	// The canonical unit test stays legal when a same-package default companion
	// target already exists and the package keeps external companion tests.
	files[unit] = unitSource
	if issues := layoutIssues(before, fixture(t, files), []string{unit}); len(issues) != 0 {
		t.Fatalf("canonical named service unit test beside same-package companion should pass: %+v", issues)
	}

	// An opposite-package service companion keeps the canonical unit test legal.
	files = namedServiceFixture()
	files["alicloud/service/ga/service_alicloud_ga_resource_attachment_test.go"] = `package ga_test
import "testing"
func TestAccServiceAttachment(t *testing.T) {}`
	before = fixture(t, files)
	files[unit] = unitSource
	if issues := layoutIssues(before, fixture(t, files), []string{unit}); len(issues) != 0 {
		t.Fatalf("canonical named service unit test with opposite-package companion should pass: %+v", issues)
	}

	// Without any opposite-package companion the canonical unit test still converges
	// to the package's default companion file.
	files = namedServiceFixture()
	files["alicloud/service/ga/resource_ga_resource_attachment_test.go"] = `package ga
import "testing"
func TestUnitGaResourceAttachment(t *testing.T) {}`
	before = fixture(t, files)
	files[unit] = unitSource
	issues = layoutIssues(before, fixture(t, files), []string{unit})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || !strings.Contains(issues[0].Fix, "alicloud/service/ga/service_alicloud_ga_resource_attachment_test.go") {
		t.Fatalf("expected LAYOUT002 pointing to default service companion, got %+v", issues)
	}
}

func TestLayoutNamedServiceRuleExcludesHistoricalSuffixAndRegisteredEntries(t *testing.T) {
	// Historical *_service.go files are not service_<purpose>.go owners: a new
	// same-package direct companion stays legal even when external tests exist.
	files := layoutFixture()
	files["alicloud/service/demo/resource_demo_test.go"] = `package demo_test
import "testing"
func TestAccDemo(t *testing.T) {}`
	files["alicloud/service/demo/demo_service.go"] = "package demo\nfunc sharedLegacy() {}"
	before := fixture(t, files)
	legacyCompanion := "alicloud/service/demo/demo_service_test.go"
	files[legacyCompanion] = "package demo\nimport \"testing\"\nfunc TestUnitLegacyService(t *testing.T) {}"
	if issues := layoutIssues(before, fixture(t, files), []string{legacyCompanion}); len(issues) != 0 {
		t.Fatalf("historical *_service.go same-package direct companion should stay legal: %+v", issues)
	}

	// A registered entry whose filename ends in _service.go is not a named
	// service owner: its same-package _unit_test.go must not be accepted through
	// an unrelated opposite-package test in the directory.
	files = layoutFixture()
	files["alicloud/service/demo/register.go"] = strings.Replace(files["alicloud/service/demo/register.go"],
		"Resources: []conns.Resource{", "Resources: []conns.Resource{{TypeName: \"alicloud_demo_route_service\", Factory: NewDemoRouteService},", 1)
	files["alicloud/service/demo/resource_demo_test.go"] = `package demo_test
import "testing"
func TestAccDemo(t *testing.T) {}`
	files["alicloud/service/demo/resource_route_service.go"] = "package demo\ntype RouteService struct{}\nfunc NewDemoRouteService() RouteService { return RouteService{} }"
	files["alicloud/service/demo/resource_route_service_test.go"] = "package demo\nimport \"testing\"\nfunc TestAccRouteService(t *testing.T) {}"
	before = fixture(t, files)
	unit := "alicloud/service/demo/resource_route_service_unit_test.go"
	files[unit] = "package demo\nimport \"testing\"\nfunc TestUnitRouteService(t *testing.T) {}"
	issues := layoutIssues(before, fixture(t, files), []string{unit})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || !strings.Contains(issues[0].Fix, "alicloud/service/demo/resource_route_service_test.go") {
		t.Fatalf("registered entry same-package unit test must converge to its default companion, got %+v", issues)
	}
}

func TestLayoutNamedServiceOwnerMayEndWithService(t *testing.T) {
	// A legitimate service_<purpose>.go owner may itself end with "_service":
	// the suffix must not be used to exclude it from the named-service rule.
	files := layoutFixture()
	files["alicloud/service/demo/resource_demo_test.go"] = `package demo_test
import "testing"
func TestAccDemo(t *testing.T) {}`
	files["alicloud/service/demo/service_route_service.go"] = "package demo\nfunc routeServiceHelper() {}"
	before := fixture(t, files)
	unit := "alicloud/service/demo/service_route_service_unit_test.go"
	files[unit] = "package demo\nimport \"testing\"\nfunc TestUnitRouteService(t *testing.T) {}"
	if issues := layoutIssues(before, fixture(t, files), []string{unit}); len(issues) != 0 {
		t.Fatalf("canonical unit test for a legitimate named service owner should pass: %+v", issues)
	}

	// A new same-package default companion for the same owner must converge to
	// the canonical unit test instead of bypassing the complementary check.
	files = layoutFixture()
	files["alicloud/service/demo/resource_demo_test.go"] = `package demo_test
import "testing"
func TestAccDemo(t *testing.T) {}`
	files["alicloud/service/demo/service_route_service.go"] = "package demo\nfunc routeServiceHelper() {}"
	before = fixture(t, files)
	companion := "alicloud/service/demo/service_route_service_test.go"
	files[companion] = "package demo\nimport \"testing\"\nfunc TestUnitRouteService(t *testing.T) {}"
	issues := layoutIssues(before, fixture(t, files), []string{companion})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || !strings.Contains(issues[0].Fix, "alicloud/service/demo/service_route_service_unit_test.go") {
		t.Fatalf("same-package companion for a legitimate named service owner should point to canonical unit: %+v", issues)
	}
}

func TestLayoutNonServiceHelperSplitTestsTriggerLAYOUT002(t *testing.T) {
	files := layoutFixture()
	files["alicloud/service/demo/kms_decrypt.go"] = "package demo; func decrypt() {}"
	files["alicloud/service/demo/kms_decrypt_test.go"] = "package demo_test; import \"testing\"; func TestUnitKmsDecrypt(t *testing.T) {}"
	files["alicloud/service/demo/resource_demo_helpers.go"] = "package demo; func decode() {}"
	before := fixture(t, files)

	// Topic-split complementary test for non-service helper must converge to *_unit_test.go.
	splitErr := "alicloud/service/demo/kms_decrypt_error_test.go"
	files[splitErr] = "package demo; import \"testing\"; func TestUnitKmsDecryptError(t *testing.T) {}"
	issues := layoutIssues(before, fixture(t, files), []string{splitErr})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || !strings.Contains(issues[0].Fix, "alicloud/service/demo/kms_decrypt_unit_test.go") {
		t.Fatalf("expected LAYOUT002 pointing to kms_decrypt_unit_test.go, got %+v", issues)
	}

	// Canonical complementary unit test for non-service helper is legal.
	delete(files, splitErr)
	unit := "alicloud/service/demo/kms_decrypt_unit_test.go"
	files[unit] = "package demo; import \"testing\"; func TestUnitKmsDecryptError(t *testing.T) {}"
	if got := layoutIssues(before, fixture(t, files), []string{unit}); len(got) != 0 {
		t.Fatalf("canonical complementary helper unit test should pass: %+v", got)
	}

	// Same-package topic-split test for non-service helper must merge into *_test.go.
	delete(files, unit)
	samePkgSplit := "alicloud/service/demo/kms_decrypt_edge_test.go"
	files[samePkgSplit] = "package demo_test; import \"testing\"; func TestUnitKmsDecryptEdge(t *testing.T) {}"
	issues = layoutIssues(before, fixture(t, files), []string{samePkgSplit})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || !strings.Contains(issues[0].Fix, "alicloud/service/demo/kms_decrypt_test.go") {
		t.Fatalf("expected LAYOUT002 pointing to kms_decrypt_test.go, got %+v", issues)
	}

	// Direct companion test for an existing non-service helper is legal.
	delete(files, samePkgSplit)
	direct := "alicloud/service/demo/resource_demo_helpers_test.go"
	files[direct] = "package demo; import \"testing\"; func TestUnitHelpers(t *testing.T) {}"
	if got := layoutIssues(before, fixture(t, files), []string{direct}); len(got) != 0 {
		t.Fatalf("direct companion test for grandfathered helper should pass: %+v", got)
	}

	// Topic-split test for grandfathered helper targets that helper's companion test.
	delete(files, direct)
	grandfatheredSplit := "alicloud/service/demo/resource_demo_helpers_decode_test.go"
	files[grandfatheredSplit] = "package demo; import \"testing\"; func TestUnitHelpersDecode(t *testing.T) {}"
	issues = layoutIssues(before, fixture(t, files), []string{grandfatheredSplit})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || !strings.Contains(issues[0].Fix, "alicloud/service/demo/resource_demo_helpers_test.go") {
		t.Fatalf("expected LAYOUT002 pointing to resource_demo_helpers_test.go, got %+v", issues)
	}
}

func TestLayoutNewIllegalHelperDoesNotExemptItsTest(t *testing.T) {
	files := layoutFixture()
	before := fixture(t, files)
	helperFile := "alicloud/service/demo/resource_demo_helpers.go"
	helperTest := "alicloud/service/demo/resource_demo_helpers_test.go"
	files[helperFile] = "package demo; func decode() {}"
	files[helperTest] = "package demo; import \"testing\"; func TestUnitDecode(t *testing.T) {}"
	issues := layoutIssues(before, fixture(t, files), []string{helperFile, helperTest})
	if len(issues) != 2 {
		t.Fatalf("expected LAYOUT001 and LAYOUT002, got %+v", issues)
	}
	if issues[0].Code != "LAYOUT001" || issues[1].Code != "LAYOUT002" || !strings.Contains(issues[1].Fix, "resource_demo_test.go") {
		t.Fatalf("unexpected issues: %+v", issues)
	}
}

func TestLayoutRootTopicSplitTestsTriggerLAYOUT002AndGrandfatherExisting(t *testing.T) {
	files := layoutFixture()
	files["alicloud/resource_alicloud_demo.go"] = "package alicloud; func demo() {}"
	files["alicloud/resource_alicloud_demo_test.go"] = "package alicloud_test; import \"testing\"; func TestAccDemo(t *testing.T) {}"
	files["alicloud/router_interface_delete_test_helpers_test.go"] = "package alicloud; import \"testing\"; func TestUnitOld(t *testing.T) {}"
	before := fixture(t, files)

	// Modifying an existing root test file stays grandfathered.
	files["alicloud/router_interface_delete_test_helpers_test.go"] = "package alicloud; import \"testing\"; func TestUnitOld(t *testing.T) { _ = 1 }"
	if got := layoutIssues(before, fixture(t, files), []string{"alicloud/router_interface_delete_test_helpers_test.go"}); len(got) != 0 {
		t.Fatalf("existing root test file should remain grandfathered: %+v", got)
	}

	// New topic-split complementary test under alicloud/ converges to *_unit_test.go.
	body := "alicloud/resource_alicloud_demo_body_test.go"
	files[body] = "package alicloud; import \"testing\"; func TestUnitDemoBody(t *testing.T) {}"
	issues := layoutIssues(before, fixture(t, files), []string{body})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || !strings.Contains(issues[0].Fix, "alicloud/resource_alicloud_demo_unit_test.go") {
		t.Fatalf("expected LAYOUT002 pointing to alicloud/resource_alicloud_demo_unit_test.go, got %+v", issues)
	}

	// Canonical complementary unit test under alicloud/ is legal.
	delete(files, body)
	unit := "alicloud/resource_alicloud_demo_unit_test.go"
	files[unit] = "package alicloud; import \"testing\"; func TestUnitDemoBody(t *testing.T) {}"
	if got := layoutIssues(before, fixture(t, files), []string{unit}); len(got) != 0 {
		t.Fatalf("canonical complementary root unit test should pass: %+v", got)
	}

	// Same-package topic-split test under alicloud/ merges into *_test.go.
	delete(files, unit)
	samePkg := "alicloud/resource_alicloud_demo_state_test.go"
	files[samePkg] = "package alicloud_test; import \"testing\"; func TestUnitDemoState(t *testing.T) {}"
	issues = layoutIssues(before, fixture(t, files), []string{samePkg})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || !strings.Contains(issues[0].Fix, "alicloud/resource_alicloud_demo_test.go") {
		t.Fatalf("expected LAYOUT002 pointing to alicloud/resource_alicloud_demo_test.go, got %+v", issues)
	}

	// Topic-split test beside an existing test-only root file triggers LAYOUT002.
	delete(files, samePkg)
	extra := "alicloud/router_interface_delete_test_helpers_extra_test.go"
	files[extra] = "package alicloud; import \"testing\"; func TestUnitExtra(t *testing.T) {}"
	issues = layoutIssues(before, fixture(t, files), []string{extra})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || !strings.Contains(issues[0].Fix, "alicloud/router_interface_delete_test_helpers_test.go") {
		t.Fatalf("expected LAYOUT002 pointing to router_interface_delete_test_helpers_test.go, got %+v", issues)
	}

	// Standalone *_unit_test.go and non-test .go under alicloud/ root.
	delete(files, extra)
	standalone := "alicloud/standalone_unit_test.go"
	rootHelper := "alicloud/helper_demo.go"
	files[standalone] = "package alicloud; import \"testing\"; func TestUnitStandalone(t *testing.T) {}"
	files[rootHelper] = "package alicloud; func helperDemo() {}"
	issues = layoutIssues(before, fixture(t, files), []string{standalone, rootHelper})
	if len(issues) != 1 || issues[0].Code != "LAYOUT002" || issues[0].File != standalone {
		t.Fatalf("expected only standalone_unit_test.go to fail with LAYOUT002, got %+v", issues)
	}
}

func TestLayoutRegisteredHelpersNameAndSharedFilesAreLegal(t *testing.T) {
	files := layoutFixture()
	before := fixture(t, files)
	files["alicloud/service/demo/register.go"] = strings.Replace(files["alicloud/service/demo/register.go"], "TypeName: \"alicloud_demo\"", "TypeName: \"alicloud_demo_helpers\"", 1)
	file := "alicloud/service/demo/resource_demo_helpers.go"
	files[file] = files["alicloud/service/demo/resource_demo.go"]
	delete(files, "alicloud/service/demo/resource_demo.go")
	files["alicloud/service/demo/service.go"] = "package demo; func Shared() {}"
	files["alicloud/service/demo/service_query.go"] = "package demo; func Query() {}"
	if got := layoutIssues(before, fixture(t, files), []string{file, "alicloud/service/demo/service.go", "alicloud/service/demo/service_query.go"}); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestLayoutNewLongEntrypointPreservesPublicNames(t *testing.T) {
	files := layoutFixture()
	before := fixture(t, map[string]string{})
	file := "alicloud/service/demo/resource_alicloud_demo.go"
	files[file] = files["alicloud/service/demo/resource_demo.go"]
	delete(files, "alicloud/service/demo/resource_demo.go")
	issues := layoutIssues(before, fixture(t, files), []string{file})
	if len(issues) != 1 || issues[0].Code != "LAYOUT003" || !strings.Contains(issues[0].Fix, "Preserve every registered TypeName") {
		t.Fatal(issues)
	}
}

func TestLayoutUnitSuffixCanBePartOfRegisteredEntityName(t *testing.T) {
	files := layoutFixture()
	before := fixture(t, map[string]string{})
	for _, suffix := range []string{".go", "_test.go"} {
		old := "alicloud/service/demo/resource_demo" + suffix
		files["alicloud/service/demo/resource_storage_unit"+suffix] = files[old]
		delete(files, old)
	}
	file := "alicloud/service/demo/resource_storage_unit_test.go"
	if issues := layoutIssues(before, fixture(t, files), []string{file}); len(issues) != 0 {
		t.Fatalf("real companion mistaken for split unit test: %+v", issues)
	}
}

func TestScopeHelperSpellingDoesNotCreateEntities(t *testing.T) {
	for _, name := range []string{"resource_demo_helpers.go", "data_source_alicloud_demo_helpers.go", "data_source_framework_helpers.go", "decode.go"} {
		t.Run(name, func(t *testing.T) {
			files := layoutFixture()
			file := "alicloud/service/demo/" + name
			files[file] = "package demo; func decode() { old() }"
			files["alicloud/service/demo/resource_demo.go"] = strings.Replace(files["alicloud/service/demo/resource_demo.go"], "return Resource{}", "decode(); return Resource{}", 1)
			before := fixture(t, files)
			files[file] = "package demo; func decode() { changed() }"
			scope := selectScope(before, fixture(t, files), []string{file})
			if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages["alicloud/service/demo"], []string{"TestAccDemo"}) || !reflect.DeepEqual(scope.ResourceFiles, []string{"alicloud/service/demo/resource_demo.go"}) {
				t.Fatalf("%+v", scope)
			}
		})
	}
}

func TestScopeUnknownHelperSelectsFullPackage(t *testing.T) {
	files := layoutFixture()
	file := "alicloud/service/demo/data_source_alicloud_demo_helpers.go"
	files[file] = "package demo; func decode() { old() }"
	before := fixture(t, files)
	files[file] = "package demo; func decode() { changed() }"
	scope := selectScope(before, fixture(t, files), []string{file})
	if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages["alicloud/service/demo"], []string{"TestAccDemo"}) ||
		!strings.Contains(strings.Join(scope.FullPackages["alicloud/service/demo"], " "), "production helper consumers") {
		t.Fatalf("%+v", scope)
	}
}

func TestLayoutPrivateSplitIsDetectedWithoutHelperSuffix(t *testing.T) {
	files := layoutFixture()
	before := fixture(t, files)
	file := "alicloud/service/demo/decoding.go"
	files[file] = "package demo; func decode() {}"
	files["alicloud/service/demo/resource_demo.go"] = strings.Replace(files["alicloud/service/demo/resource_demo.go"], "return Resource{}", "decode(); return Resource{}", 1)
	issues := layoutIssues(before, fixture(t, files), []string{file})
	if len(issues) != 1 || issues[0].Code != "LAYOUT001" || !strings.Contains(issues[0].Fix, "resource_demo.go") {
		t.Fatalf("unnamed split escaped policy: %+v", issues)
	}
}

func TestScopeFunctionAdapterMockIsUnitOnly(t *testing.T) {
	files := layoutFixture()
	files["alicloud/service/demo/resource_demo.go"] += `
type Caller interface { RpcPostWithContext(ctx context.Context) error }
func call(c Caller) error { return c.RpcPostWithContext(context.Background()) }`
	file := "alicloud/service/demo/resource_demo_test.go"
	files[file] = `package demo
import ("testing"; "context")
type rpcFunc func(context.Context) error
func(f rpcFunc) RpcPostWithContext(ctx context.Context) error { return f(ctx) }
func TestUnitDeadline(t *testing.T) { call(rpcFunc(func(context.Context) error { return nil })) }`
	before := fixture(t, files)
	files[file] = strings.Replace(files[file], "return f(ctx)", "changed(); return f(ctx)", 1)
	scope := selectScope(before, fixture(t, files), []string{file})
	if len(scope.Blocked) != 0 || len(scope.Packages) != 0 {
		t.Fatalf("mock incorrectly needs ACC: %+v", scope)
	}
}

func TestScopeRenameAndHelperMergeKeepCoverage(t *testing.T) {
	for _, rename := range []bool{false, true} {
		files := layoutFixture()
		helper := "alicloud/service/demo/resource_demo_helpers.go"
		files[helper] = "package demo; func decode() {}"
		files["alicloud/service/demo/resource_demo.go"] = strings.Replace(files["alicloud/service/demo/resource_demo.go"], "return Resource{}", "decode(); return Resource{}", 1)
		before := fixture(t, files)
		files["alicloud/service/demo/resource_demo.go"] += "\nfunc decode() {}"
		delete(files, helper)
		changed := []string{helper, "alicloud/service/demo/resource_demo.go"}
		if rename {
			for _, suffix := range []string{".go", "_test.go"} {
				old := "alicloud/service/demo/resource_demo" + suffix
				new := "alicloud/service/demo/resource_local" + suffix
				files[new] = files[old]
				delete(files, old)
				changed = append(changed, old, new)
			}
		}
		scope := selectScope(before, fixture(t, files), changed)
		if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages["alicloud/service/demo"], []string{"TestAccDemo"}) {
			t.Fatalf("rename=%v %+v", rename, scope)
		}
	}
}

func TestScopeSharedHelperRetainsEveryRegisteredConsumer(t *testing.T) {
	files := layoutFixture()
	register := "alicloud/service/demo/register.go"
	files[register] = strings.Replace(files[register], "Resources: []conns.Resource{", "Resources: []conns.Resource{{TypeName: \"alicloud_other\", Factory: NewOther},", 1)
	files["alicloud/service/demo/resource_demo.go"] += "\nfunc readDemo() { shared() }"
	files["alicloud/service/demo/resource_other.go"] = "package demo; func NewOther() Resource { shared(); return Resource{} }"
	files["alicloud/service/demo/resource_other_test.go"] = "package demo; import \"testing\"; func TestAccOther(t *testing.T) {}"
	file := "alicloud/service/demo/service.go"
	files[file] = "package demo; func shared() { old() }"
	before := fixture(t, files)
	files[file] = "package demo; func shared() { changed() }"
	scope := selectScope(before, fixture(t, files), []string{file})
	if len(scope.Blocked) != 0 || !reflect.DeepEqual(scope.Packages["alicloud/service/demo"], []string{"TestAccDemo", "TestAccOther"}) {
		t.Fatalf("%+v", scope)
	}
}

func TestScopeInvalidReplacementDoesNotHideRemovedAccTest(t *testing.T) {
	files := layoutFixture()
	before := fixture(t, files)
	old := "alicloud/service/demo/resource_demo_test.go"
	delete(files, old)
	files["alicloud/service/demo/other_test.go"] = "package demo; func TestAccDemo() {}"
	scope := selectScope(before, fixture(t, files), []string{old, "alicloud/service/demo/other_test.go"})
	if !strings.Contains(strings.Join(scope.Blocked, " "), "removed/renamed AccTest") {
		t.Fatalf("invalid replacement waived: %+v", scope)
	}
}
