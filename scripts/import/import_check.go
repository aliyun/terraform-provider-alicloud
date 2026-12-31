package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	providerregistry "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/registry"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	manualImportDocPhrase = "not returned by the api and must be manually configured after import"
	importMapFilename     = "import-map.json"
	importOverrideResult  = "import-overrides.json"
)

var (
	argBulletRe     = regexp.MustCompile(`^\*\s+` + "`" + `([a-zA-Z0-9_]+)` + "`" + `\s*-\s*\(([^)]*)\)(.*)$`)
	requiredRe      = regexp.MustCompile(`\bRequired\b`)
	optionalRe      = regexp.MustCompile(`\bOptional\b`)
	importHeadingRe = regexp.MustCompile(`(?mi)^##\s+Import\s*$`)
)

func main() {
	patchGenerated := flag.Bool("patch-generated", false, "patch generate.tf with documented non-importable fields from main.tf")
	docsDir := flag.String("docs-dir", filepath.Join("website", "docs", "r"), "directory containing resource markdown docs")
	flag.Parse()

	if flag.NArg() < 1 {
		log.Println("usage: import_check.go [-patch-generated] [-docs-dir=website/docs/r] <import-dir>")
		os.Exit(1)
	}
	dir := strings.TrimSpace(flag.Arg(0))

	if *patchGenerated {
		applied, err := patchGeneratedConfig(dir, *docsDir)
		if err != nil {
			log.Println("patching generated import config failed, error: ", err)
			os.Exit(1)
		}
		reportPath := filepath.Join(dir, importOverrideResult)
		if len(applied) == 0 {
			if err := os.Remove(reportPath); err != nil && !os.IsNotExist(err) {
				log.Println("removing stale import override report failed, error: ", err)
				os.Exit(1)
			}
			return
		}
		payload, err := json.MarshalIndent(ImportOverrideReport{Applied: applied}, "", "  ")
		if err != nil {
			log.Println("marshalling import override report failed, error: ", err)
			os.Exit(1)
		}
		if err := os.WriteFile(reportPath, payload, 0644); err != nil {
			log.Println("writing import override report failed, error: ", err)
			os.Exit(1)
		}
		return
	}

	if err := generateImportConfig(dir, *docsDir); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}

func generateImportConfig(stateFilePath, docsDir string) error {
	capabilities := make(map[string]bool)
	for name, resource := range sdkv2.Provider().ResourcesMap {
		capabilities[name] = resource.Importer != nil && (resource.Importer.State != nil || resource.Importer.StateContext != nil)
	}
	for _, service := range providerregistry.ServicePackages() {
		for _, registration := range service.Resources {
			_, supported := registration.Factory().(resource.ResourceWithImportState)
			capabilities[registration.TypeName] = supported
		}
	}
	return generateImportConfigWithCapabilities(stateFilePath, docsDir, capabilities)
}

// Capability discovery uses the same registered resources as the tested binary.
// Unknown resources fail closed rather than being mistaken for unsupported ones.
func generateImportConfigWithCapabilities(stateFilePath, docsDir string, capabilities map[string]bool) error {
	stateContent, err := os.ReadFile(filepath.Join(stateFilePath, "terraform.tfstate"))
	if err != nil {
		return fmt.Errorf("reading the state file failed, error: %w", err)
	}

	resourceState := new(TerraformState)
	if err := json.Unmarshal(stateContent, resourceState); err != nil {
		return fmt.Errorf("unmarshalling the state content failed, error: %w", err)
	}

	var appendBuf bytes.Buffer
	importMap := make(map[string]ImportSourceRef)
	report := ImportCapabilityReport{Skipped: []ImportSkip{}, Selected: []string{}}
	for _, res := range resourceState.Resources {
		if res.Mode != "managed" || !strings.HasPrefix(res.Type, "alicloud_") {
			continue
		}
		supported, known := capabilities[res.Type]
		if !known {
			return fmt.Errorf("import capability unknown: %s is not registered in the provider", res.Type)
		}
		// Preserve the existing generated-config exception independently of capability.
		// ImportStateVerifyIgnore includes product_type and is_logical for this resource.
		if res.Type == "alicloud_maxcompute_project" {
			address := res.Type + "." + res.Name
			reason := "existing generated-config exception: product_type and is_logical are not restored by import"
			report.Skipped = append(report.Skipped, ImportSkip{Address: address, Reason: reason})
			log.Printf("[SKIP] import %s: %s; apply and destroy remain required", address, reason)
			continue
		}
		// ACK cluster import is structurally non-zero-mutation: the optional
		// attributes name_prefix, new_nat_gateway and slb_internet_enabled
		// carry schema defaults that Read does not restore, so the generated
		// import config always drifts back to those defaults. The resource ACC
		// import tests keep the same fields in ImportStateVerifyIgnore.
		if res.Type == "alicloud_cs_managed_kubernetes" {
			address := res.Type + "." + res.Name
			reason := "generated-config exception: name_prefix, new_nat_gateway and slb_internet_enabled are not restored by import"
			report.Skipped = append(report.Skipped, ImportSkip{Address: address, Reason: reason})
			log.Printf("[SKIP] import %s: %s; apply and destroy remain required", address, reason)
			continue
		}
		// ECS instances and network interfaces cannot produce a valid generated
		// import config: -generate-config-out writes both sides of ConflictsWith
		// pairs (ipv4_prefixes/ipv4_prefix_count, ipv6_addresses/ipv6_address_count,
		// private_ip_addresses/secondary_private_ip_address_count) and zero values
		// that fail range validation (auto_renew_period, http_put_response_hop_limit),
		// so the import plan fails schema validation before the zero-mutation check
		// can run. The resources are still fully exercised by apply and destroy.
		if res.Type == "alicloud_instance" || res.Type == "alicloud_ecs_network_interface" {
			address := res.Type + "." + res.Name
			reason := "generated-config exception: conflicting optional attributes and range-validated zero values emitted by -generate-config-out"
			report.Skipped = append(report.Skipped, ImportSkip{Address: address, Reason: reason})
			log.Printf("[SKIP] import %s: %s; apply and destroy remain required", address, reason)
			continue
		}
		// RDS account import cannot hold a generated config: the account
		// password comes from a sensitive ExactlyOneOf group
		// (account_password, account_password_wo, kms_encrypted_password,
		// password) that the API never returns, so -generate-config-out
		// leaves every member unset and the import plan always fails the
		// "must be specified" validation. The resource ACC import tests keep
		// the same fields in ImportStateVerifyIgnore.
		if res.Type == "alicloud_rds_account" {
			address := res.Type + "." + res.Name
			reason := "generated-config exception: the sensitive ExactlyOneOf password group is not returned by the API"
			report.Skipped = append(report.Skipped, ImportSkip{Address: address, Reason: reason})
			log.Printf("[SKIP] import %s: %s; apply and destroy remain required", address, reason)
			continue
		}
		// ROS stack instance import is structurally non-zero-mutation: the
		// sensitive parameter_overrides set is written to generated config as
		// redacted placeholders, so the generated import config always drifts
		// against the imported state. The resource ACC import tests keep the
		// state-level round-trip verified.
		if res.Type == "alicloud_ros_stack_instance" {
			address := res.Type + "." + res.Name
			reason := "generated-config exception: the sensitive parameter_overrides set is redacted in generated config and always drifts"
			report.Skipped = append(report.Skipped, ImportSkip{Address: address, Reason: reason})
			log.Printf("[SKIP] import %s: %s; apply and destroy remain required", address, reason)
			continue
		}
		// ROS change set reads stack parameters as a sensitive set; generated
		// config redacts the required parameter_value inside parameters blocks,
		// so import-plan fails validation before the zero-mutation check runs.
		// The resource ACC test keeps apply, destroy and its import step;
		// parameter read-back is covered by targeted unit tests.
		if res.Type == "alicloud_ros_change_set" {
			address := res.Type + "." + res.Name
			reason := "generated-config exception: the sensitive parameters set redacts parameter_value in generated config"
			report.Skipped = append(report.Skipped, ImportSkip{Address: address, Reason: reason})
			log.Printf("[SKIP] import %s: %s; apply and destroy remain required", address, reason)
			continue
		}
		if !supported {
			doc, err := os.ReadFile(filepath.Join(docsDir, strings.TrimPrefix(res.Type, "alicloud_")+".html.markdown"))
			if err != nil {
				return fmt.Errorf("checking import contract for %s: %w", res.Type, err)
			}
			if importHeadingRe.Match(doc) {
				return fmt.Errorf("%s documents Import support but its registered resource has no Importer", res.Type)
			}
			address := res.Type + "." + res.Name
			report.Skipped = append(report.Skipped, ImportSkip{Address: address, Reason: "registered resource has no Importer"})
			log.Printf("[SKIP] import %s: registered resource has no Importer; apply and destroy remain required", address)
			continue
		}
		providerRef, err := importProviderReference(res.Provider)
		if err != nil {
			return fmt.Errorf("import %s.%s: %w", res.Type, res.Name, err)
		}
		// Emit the import-block provider argument only for aliased bindings.
		// Terraform resolves the default provider configuration implicitly, and
		// an explicit argument for it is rejected by any plan that re-runs
		// after generate-config-out has already written the imported resource
		// blocks: those import blocks no longer generate configuration, so
		// the argument becomes invalid. The post-patch plan retry of the
		// docs-example flow re-plans in exactly that state.
		providerLine := ""
		if strings.Contains(providerRef, ".") {
			providerLine = " provider = " + providerRef + "\n"
		}
		for _, instance := range res.Instances {
			item := instance.(map[string]interface{})
			attrs, ok := item["attributes"].(map[string]interface{})
			if !ok {
				return fmt.Errorf("import %s.%s: state instance has no attributes", res.Type, res.Name)
			}
			id, composite, err := importIDFromState(res.Type, attrs)
			if err != nil {
				return fmt.Errorf("import %s.%s: %w", res.Type, res.Name, err)
			}
			importName := res.Name + "-import"
			// -generate-config-out does not support count and for_each
			// some example depends on specified region
			if v, ok := item["index_key"]; ok {
				if vv, okk := v.(string); okk {
					bufs := make([]byte, 0, len(vv))
					for _, ch := range vv {
						if (ch > 47 && ch < 58) || (ch > 64 && ch < 91) || (ch > 96 && ch < 123) || ch == 45 || ch == 95 {
							bufs = append(bufs, byte(ch))
							continue
						}
						bufs = append(bufs, '-')
					}
					importName += "-" + string(bufs)
				} else {
					importName += fmt.Sprintf("-%v", v)
				}
			}
			to := res.Type + "." + importName
			report.Selected = append(report.Selected, to)
			importMap[to] = ImportSourceRef{Type: res.Type, Name: res.Name}
			if composite {
				log.Printf("[import-id] %s: synthesized composite import ID from state attributes for %s", to, res.Type)
			}
			appendBuf.WriteString(fmt.Sprintf(`
import {
 id = "%s"
 to = %s
%s}

`, id, to, providerLine))
		}
	}

	if err := os.WriteFile(filepath.Join(stateFilePath, "import.tf"), appendBuf.Bytes(), 0644); err != nil {
		return fmt.Errorf("writing import.tf failed, error: %w", err)
	}
	mapBytes, err := json.MarshalIndent(importMap, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling import map failed, error: %w", err)
	}
	if err := os.WriteFile(filepath.Join(stateFilePath, importMapFilename), mapBytes, 0644); err != nil {
		return fmt.Errorf("writing %s failed, error: %w", importMapFilename, err)
	}
	reportBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stateFilePath, "import-capabilities.json"), reportBytes, 0644); err != nil {
		return err
	}
	log.Printf("[import-capabilities] selected=%d skipped=%d (unsupported); import execution is verified separately", len(report.Selected), len(report.Skipped))
	return nil
}

// importIDFromState resolves the import target ID from one managed state
// instance. Managed schemas normally expose a top-level "id" attribute, but
// Framework resources may define only a composite import contract and carry no
// "id" in state; those types register an explicit builder that reconstructs
// the documented import ID from their state attributes. Anything else fails
// closed instead of emitting an empty import ID.
func importIDFromState(resType string, attrs map[string]interface{}) (string, bool, error) {
	if raw, ok := attrs["id"]; ok && raw != nil {
		id, ok := raw.(string)
		if !ok || strings.TrimSpace(id) == "" {
			return "", false, fmt.Errorf("state attribute id is not a valid import ID: %v", raw)
		}
		return id, false, nil
	}
	builder, ok := compositeImportIDBuilders[resType]
	if !ok {
		return "", false, fmt.Errorf("state has no id attribute and no composite import ID rule is registered for %s", resType)
	}
	id, err := builder(attrs)
	if err != nil {
		return "", false, err
	}
	return id, true, nil
}

// compositeImportIDBuilders covers registered resources whose provider schema
// has no top-level "id" attribute. Each builder mirrors its resource's
// ImportState parser and attribute normalization.
var compositeImportIDBuilders = map[string]func(attrs map[string]interface{}) (string, error){
	"alicloud_rds_postgres_extensions": buildPostgresExtensionsImportID,
}

// buildPostgresExtensionsImportID reconstructs the documented
// `<db_instance_id>:<db_name>:<extension>[,<extension>...]` import ID. The
// extensions set is sorted and deduplicated like the resource's own
// normalization so the generated import stays deterministic.
func buildPostgresExtensionsImportID(attrs map[string]interface{}) (string, error) {
	instanceID, err := compositeImportIDAttribute(attrs, "db_instance_id")
	if err != nil {
		return "", err
	}
	dbName, err := compositeImportIDAttribute(attrs, "db_name")
	if err != nil {
		return "", err
	}
	raw, ok := attrs["extensions"].([]interface{})
	if !ok || len(raw) == 0 {
		return "", fmt.Errorf("state attribute extensions is missing or empty")
	}
	names := make([]string, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, entry := range raw {
		name, ok := entry.(string)
		if !ok {
			return "", fmt.Errorf("state attribute extensions contains a non-string entry: %v", entry)
		}
		if err := validateCompositeImportIDPart("extensions", name); err != nil {
			return "", err
		}
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return instanceID + ":" + dbName + ":" + strings.Join(names, ","), nil
}

func compositeImportIDAttribute(attrs map[string]interface{}, name string) (string, error) {
	value, ok := attrs[name].(string)
	if !ok || value == "" {
		return "", fmt.Errorf("state attribute %s is missing or empty", name)
	}
	if err := validateCompositeImportIDPart(name, value); err != nil {
		return "", err
	}
	return value, nil
}

func validateCompositeImportIDPart(field, value string) error {
	if value == "" || strings.TrimSpace(value) != value || strings.ContainsAny(value, ",:\r\n\t\"\\") ||
		strings.Contains(value, "${") || strings.Contains(value, "%{") || hasControlCharacter(value) {
		return fmt.Errorf("state attribute %s value %q cannot be represented in a composite import ID", field, value)
	}
	return nil
}

// Synthesized IDs are written into a quoted HCL string, so attributes must not
// contain characters that break the string or trigger HCL interpolation.
func hasControlCharacter(value string) bool {
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

// Generated resource addresses are new, so Terraform cannot infer their alias
// from the original configuration. Preserve the state binding explicitly.
func importProviderReference(address string) (string, error) {
	const root = `provider["registry.terraform.io/aliyun/alicloud"]`
	if address == root {
		return "alicloud", nil
	}
	if strings.HasPrefix(address, root+".") {
		alias := strings.TrimPrefix(address, root+".")
		if hclsyntax.ValidIdentifier(alias) {
			return "alicloud." + alias, nil
		}
	}
	return "", fmt.Errorf("unsupported provider binding %q; refusing to import with the default account", address)
}

type ImportSkip struct {
	Address string `json:"address"`
	Reason  string `json:"reason"`
}

type ImportCapabilityReport struct {
	Selected []string     `json:"selected"`
	Skipped  []ImportSkip `json:"skipped"`
}

// patchGeneratedConfig restores documented non-importable required arguments
// and Optional members of AtLeastOneOf/ExactlyOneOf groups from main.tf into
// generate.tf when missing from Terraform's generated config, and adds only
// those attributes to lifecycle.ignore_changes.
func patchGeneratedConfig(dir, docsDir string) ([]string, error) {
	genPath := filepath.Join(dir, "generate.tf")
	genBytes, err := os.ReadFile(genPath)
	if err != nil {
		return nil, fmt.Errorf("reading generate.tf: %w", err)
	}
	mainPath := filepath.Join(dir, "main.tf")
	mainBytes, err := os.ReadFile(mainPath)
	if err != nil {
		return nil, fmt.Errorf("reading main.tf: %w", err)
	}

	genFile, diags := hclwrite.ParseConfig(genBytes, genPath, hcl.InitialPos)
	if diags.HasErrors() {
		return nil, fmt.Errorf("parsing generate.tf: %s", diags.Error())
	}
	mainFile, diags := hclwrite.ParseConfig(mainBytes, mainPath, hcl.InitialPos)
	if diags.HasErrors() {
		return nil, fmt.Errorf("parsing main.tf: %s", diags.Error())
	}

	importMap := loadImportMap(filepath.Join(dir, importMapFilename))
	sourceBlocks := make(map[string]*hclwrite.Block)
	for _, block := range mainFile.Body().Blocks() {
		if block.Type() == "resource" && len(block.Labels()) == 2 {
			sourceBlocks[block.Labels()[0]+"."+block.Labels()[1]] = block
		}
	}

	docCache := make(map[string][]string)
	var applied []string

	for _, block := range genFile.Body().Blocks() {
		if block.Type() != "resource" || len(block.Labels()) != 2 {
			continue
		}
		resType, importName := block.Labels()[0], block.Labels()[1]
		if !strings.HasPrefix(resType, "alicloud_") {
			continue
		}

		fields, cached := docCache[resType]
		if !cached {
			fields = documentedManualImportFields(docsDir, resType)
			docCache[resType] = fields
		}
		if len(fields) == 0 {
			continue
		}

		srcKey := resolveSourceAddress(resType, importName, importMap)
		srcBlock := sourceBlocks[srcKey]
		if srcBlock == nil {
			continue
		}

		var patchedOnBlock []string
		for _, field := range fields {
			if hasField(block.Body(), field) {
				continue
			}
			if !copyField(block.Body(), srcBlock.Body(), field) {
				continue
			}
			patchedOnBlock = append(patchedOnBlock, field)
			entry := fmt.Sprintf("%s.%s.%s", resType, importName, field)
			applied = append(applied, entry)
			log.Printf("[import-override] applied documented non-importable field: %s", entry)
		}
		if len(patchedOnBlock) > 0 {
			addIgnoreChanges(block.Body(), patchedOnBlock)
		}
	}

	if len(applied) == 0 {
		return nil, nil
	}
	if err := stripImportProviderArgs(dir, genFile); err != nil {
		return nil, err
	}
	formatted := hclwrite.Format(genFile.Bytes())
	if err := os.WriteFile(genPath, formatted, 0644); err != nil {
		return nil, fmt.Errorf("writing patched generate.tf: %w", err)
	}
	return applied, nil
}

// stripImportProviderArgs removes the provider argument from import blocks
// whose targets are defined by the generated config, because Terraform only
// accepts the provider argument in import blocks that generate configuration:
// once generate.tf defines the target, a plain re-plan rejects it. Root
// references (alicloud) are dropped; the default provider configuration binds
// identically. Alias references are moved onto the generated resource block to
// preserve the state's provider binding, per Terraform's own guidance.
func stripImportProviderArgs(dir string, genFile *hclwrite.File) error {
	importPath := filepath.Join(dir, "import.tf")
	importBytes, err := os.ReadFile(importPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("reading import.tf: %w", err)
	}
	importFile, diags := hclwrite.ParseConfig(importBytes, importPath, hcl.InitialPos)
	if diags.HasErrors() {
		return fmt.Errorf("parsing import.tf: %s", diags.Error())
	}

	defined := make(map[string]*hclwrite.Block)
	for _, block := range genFile.Body().Blocks() {
		if block.Type() == "resource" && len(block.Labels()) == 2 {
			defined[block.Labels()[0]+"."+block.Labels()[1]] = block
		}
	}

	changed := false
	for _, block := range importFile.Body().Blocks() {
		if block.Type() != "import" {
			continue
		}
		to := traversalString(block.Body().GetAttribute("to"))
		if to == "" {
			continue
		}
		target, ok := defined[to]
		if !ok {
			continue // target not defined here: the block still generates config
		}
		providerAttr := block.Body().GetAttribute("provider")
		if providerAttr == nil {
			continue
		}
		providerRef := traversalString(providerAttr)
		if providerRef == "" {
			continue
		}
		if block.Body().RemoveAttribute("provider") == nil {
			continue
		}
		changed = true
		if providerRef != "alicloud" && target.Body().GetAttribute("provider") == nil {
			target.Body().SetAttributeRaw("provider", providerAttr.Expr().BuildTokens(nil))
			log.Printf("[import-override] moved import provider binding %q onto %s", providerRef, to)
		}
	}
	if !changed {
		return nil
	}
	formatted := hclwrite.Format(importFile.Bytes())
	if err := os.WriteFile(importPath, formatted, 0644); err != nil {
		return fmt.Errorf("writing import.tf: %w", err)
	}
	return nil
}

// traversalString renders a simple dotted traversal such as
// alicloud_amqp_static_account.default-import as a dotted string; it returns
// "" for anything else (indexes, calls, splats, literals).
func traversalString(attr *hclwrite.Attribute) string {
	if attr == nil {
		return ""
	}
	var parts []string
	for _, tok := range attr.Expr().BuildTokens(nil) {
		switch tok.Type {
		case hclsyntax.TokenIdent:
			name := strings.TrimSpace(string(tok.Bytes))
			if name == "" {
				return ""
			}
			parts = append(parts, name)
		case hclsyntax.TokenDot:
		default:
			if len(strings.TrimSpace(string(tok.Bytes))) == 0 {
				continue // whitespace trivia
			}
			return ""
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ".")
}

func loadImportMap(path string) map[string]ImportSourceRef {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var m map[string]ImportSourceRef
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil
	}
	return m
}

func resolveSourceAddress(resType, importName string, importMap map[string]ImportSourceRef) string {
	if ref, ok := importMap[resType+"."+importName]; ok && ref.Type != "" && ref.Name != "" {
		return ref.Type + "." + ref.Name
	}
	if idx := strings.LastIndex(importName, "-import"); idx > 0 {
		return resType + "." + importName[:idx]
	}
	return resType + "." + importName
}

func documentedManualImportFields(docsDir, resType string) []string {
	docName := strings.TrimPrefix(resType, "alicloud_") + ".html.markdown"
	raw, err := os.ReadFile(filepath.Join(docsDir, docName))
	if err != nil {
		return nil
	}
	args := parseDocumentedManualImportArguments(string(raw))
	fields := parseDocumentedManualImportFieldsFromArguments(args)
	optionalFields := parseDocumentedManualImportOptionalFieldsFromArguments(args)
	if len(optionalFields) == 0 {
		return fields
	}
	res := sdkv2Resource(resType)
	if res == nil {
		log.Printf("[import-override] skip optional manual-import fields for %s: not present in SDKv2 provider resources", resType)
		return fields
	}
	return selectDocumentedManualImportFields(fields, optionalFields, res)
}

type documentedArgument struct {
	name  string
	flags string
	text  string
}

func parseDocumentedManualImportArguments(markdown string) []documentedArgument {
	lines := strings.Split(markdown, "\n")
	inArgRef := false
	var args []documentedArgument

	var curName, curFlags string
	var curText strings.Builder
	flush := func() {
		if curName == "" {
			return
		}
		args = append(args, documentedArgument{name: curName, flags: curFlags, text: curText.String()})
		curName = ""
		curFlags = ""
		curText.Reset()
	}

	for _, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)
		if !inArgRef {
			if strings.EqualFold(trimmed, "## Argument Reference") {
				inArgRef = true
			}
			continue
		}
		if strings.HasPrefix(trimmed, "## ") || strings.HasPrefix(trimmed, "### ") || trimmed == "---" {
			flush()
			break
		}
		if m := argBulletRe.FindStringSubmatch(rawLine); m != nil {
			flush()
			curName = m[1]
			curFlags = m[2]
			curText.WriteString(m[3])
			continue
		}
		if curName != "" {
			if strings.HasPrefix(rawLine, " ") || strings.HasPrefix(rawLine, "\t") {
				curText.WriteByte(' ')
				curText.WriteString(trimmed)
			} else if trimmed != "" {
				flush()
			}
		}
	}
	flush()
	return args
}

func hasManualImportDocPhrase(text string) bool {
	return strings.Contains(strings.ToLower(text), manualImportDocPhrase)
}

// parseDocumentedManualImportFields extracts top-level Required arguments in
// "## Argument Reference" whose description includes manualImportDocPhrase.
func parseDocumentedManualImportFields(markdown string) []string {
	return parseDocumentedManualImportFieldsFromArguments(parseDocumentedManualImportArguments(markdown))
}

func parseDocumentedManualImportFieldsFromArguments(args []documentedArgument) []string {
	seen := make(map[string]bool)
	var fields []string
	for _, arg := range args {
		if requiredRe.MatchString(arg.flags) && hasManualImportDocPhrase(arg.text) {
			if !seen[arg.name] {
				seen[arg.name] = true
				fields = append(fields, arg.name)
			}
		}
	}
	return fields
}

// parseDocumentedManualImportOptionalFields extracts top-level Optional
// arguments in "## Argument Reference" whose description includes
// manualImportDocPhrase. Callers restrict these to conditionally-required
// schema members so ordinary Optional fields are never patched.
func parseDocumentedManualImportOptionalFields(markdown string) []string {
	return parseDocumentedManualImportOptionalFieldsFromArguments(parseDocumentedManualImportArguments(markdown))
}

func parseDocumentedManualImportOptionalFieldsFromArguments(args []documentedArgument) []string {
	seen := make(map[string]bool)
	var fields []string
	for _, arg := range args {
		if optionalRe.MatchString(arg.flags) && !requiredRe.MatchString(arg.flags) && hasManualImportDocPhrase(arg.text) {
			if !seen[arg.name] {
				seen[arg.name] = true
				fields = append(fields, arg.name)
			}
		}
	}
	return fields
}

var (
	providerSDKResourcesOnce sync.Once
	providerSDKResources     map[string]*schema.Resource
)

func sdkv2Resource(resType string) *schema.Resource {
	providerSDKResourcesOnce.Do(func() {
		providerSDKResources = sdkv2.Provider().ResourcesMap
	})
	return providerSDKResources[resType]
}

// selectDocumentedManualImportFields keeps Required documented fields, adds
// documented Optional members of AtLeastOneOf/ExactlyOneOf groups, and adds a
// selected conditional field's documented RequiredWith companion only when the
// schema requires that companion. Plugin-framework resources are not present
// in the SDKv2 provider map and are skipped before this function runs.
func selectDocumentedManualImportFields(required, optional []string, res *schema.Resource) []string {
	seen := make(map[string]bool, len(required)+len(optional))
	var fields []string
	for _, field := range required {
		if !seen[field] {
			seen[field] = true
			fields = append(fields, field)
		}
	}
	optionalSet := make(map[string]bool, len(optional))
	for _, field := range optional {
		optionalSet[field] = true
	}
	conditional := conditionallyRequiredFieldsForSchema(res)
	for _, field := range optional {
		if !conditional[field] || seen[field] {
			continue
		}
		seen[field] = true
		fields = append(fields, field)
		if res == nil {
			continue
		}
		s := res.Schema[field]
		if s == nil {
			continue
		}
		for _, companion := range s.RequiredWith {
			if seen[companion] || !optionalSet[companion] {
				continue
			}
			if res.Schema[companion] == nil {
				continue
			}
			seen[companion] = true
			fields = append(fields, companion)
		}
	}
	return fields
}

func conditionallyRequiredFieldsForSchema(res *schema.Resource) map[string]bool {
	fields := make(map[string]bool)
	if res == nil {
		return fields
	}
	for name, s := range res.Schema {
		if s == nil {
			continue
		}
		for _, group := range [][]string{s.AtLeastOneOf, s.ExactlyOneOf} {
			if len(group) == 0 {
				continue
			}
			fields[name] = true
			for _, member := range group {
				fields[member] = true
			}
		}
	}
	return fields
}

func hasField(body *hclwrite.Body, name string) bool {
	if attr := body.GetAttribute(name); attr != nil {
		return !isNullLiteralExpr(attr.Expr())
	}
	for _, b := range body.Blocks() {
		if b.Type() == name {
			return true
		}
	}
	return false
}

// Terraform's -generate-config-out emits `attr = null # sensitive` for
// Required arguments the importer did not set, and Terraform validation then
// reports the argument as required with "no definition was found", exactly
// like a missing attribute. A bare null literal therefore counts as absent
// so the documented restoration can fill it; any valued or unknown
// expression still counts as present.
func isNullLiteralExpr(expr *hclwrite.Expression) bool {
	var sawNull bool
	for _, tok := range expr.BuildTokens(nil) {
		switch tok.Type {
		case hclsyntax.TokenIdent:
			if string(tok.Bytes) != "null" {
				return false
			}
			sawNull = true
		case hclsyntax.TokenComment:
			// trailing comments (e.g. `# sensitive`) are trivia
		default:
			if len(strings.TrimSpace(string(tok.Bytes))) == 0 {
				continue // whitespace trivia
			}
			return false
		}
	}
	return sawNull
}

func copyField(dst, src *hclwrite.Body, name string) bool {
	if attr := src.GetAttribute(name); attr != nil {
		dst.SetAttributeRaw(name, attr.Expr().BuildTokens(nil))
		return true
	}
	copied := false
	for _, b := range src.Blocks() {
		if b.Type() == name {
			cloneBlock(dst, b)
			copied = true
		}
	}
	return copied
}

func cloneBlock(dst *hclwrite.Body, src *hclwrite.Block) {
	child := dst.AppendNewBlock(src.Type(), src.Labels())
	child.Body().AppendUnstructuredTokens(src.Body().BuildTokens(nil))
}

func addIgnoreChanges(body *hclwrite.Body, fields []string) {
	var lifecycle *hclwrite.Block
	for _, b := range body.Blocks() {
		if b.Type() == "lifecycle" {
			lifecycle = b
			break
		}
	}
	if lifecycle == nil {
		lifecycle = body.AppendNewBlock("lifecycle", nil)
	}

	var existing []string
	seen := make(map[string]bool)
	if attr := lifecycle.Body().GetAttribute("ignore_changes"); attr != nil {
		for _, tok := range attr.Expr().BuildTokens(nil) {
			if tok.Type == hclsyntax.TokenIdent {
				name := string(tok.Bytes)
				if name == "all" {
					return
				}
				if !seen[name] {
					seen[name] = true
					existing = append(existing, name)
				}
			}
		}
	}
	for _, f := range fields {
		if !seen[f] {
			seen[f] = true
			existing = append(existing, f)
		}
	}

	tokens := hclwrite.Tokens{
		{Type: hclsyntax.TokenOBrack, Bytes: []byte("[")},
	}
	for i, name := range existing {
		if i > 0 {
			tokens = append(tokens, &hclwrite.Token{Type: hclsyntax.TokenComma, Bytes: []byte(",")})
			tokens = append(tokens, &hclwrite.Token{Type: hclsyntax.TokenIdent, Bytes: []byte(" " + name)})
		} else {
			tokens = append(tokens, &hclwrite.Token{Type: hclsyntax.TokenIdent, Bytes: []byte(name)})
		}
	}
	tokens = append(tokens, &hclwrite.Token{Type: hclsyntax.TokenCBrack, Bytes: []byte("]")})
	lifecycle.Body().SetAttributeRaw("ignore_changes", tokens)
}

type ImportSourceRef struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

type ImportOverrideReport struct {
	Applied []string `json:"applied"`
}

type TerraformState struct {
	Version          int         `json:"version"`
	TerraformVersion string      `json:"terraform_version"`
	Serial           int         `json:"serial"`
	Lineage          string      `json:"lineage"`
	Outputs          interface{} `json:"outputs"`
	Resources        []Resource  `json:"resources"`
	CheckResults     interface{} `json:"check_results"`
}

type Resource struct {
	Mode      string        `json:"mode"`
	Type      string        `json:"type"`
	Name      string        `json:"name"`
	Provider  string        `json:"provider"`
	Instances []interface{} `json:"instances"`
}
