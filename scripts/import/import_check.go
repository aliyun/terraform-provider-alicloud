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
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
)

const (
	manualImportDocPhrase = "not returned by the api and must be manually configured after import"
	importMapFilename     = "import-map.json"
	importOverrideResult  = "import-overrides.json"
)

var (
	argBulletRe = regexp.MustCompile(`^\*\s+` + "`" + `([a-zA-Z0-9_]+)` + "`" + `\s*-\s*\(([^)]*)\)(.*)$`)
	requiredRe  = regexp.MustCompile(`\bRequired\b`)
)

func main() {
	patchGenerated := flag.Bool("patch-generated", false, "patch generate.tf with documented non-importable required fields from main.tf")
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
		if len(applied) == 0 {
			return
		}
		payload, err := json.MarshalIndent(ImportOverrideReport{Applied: applied}, "", "  ")
		if err != nil {
			log.Println("marshalling import override report failed, error: ", err)
			os.Exit(1)
		}
		if err := os.WriteFile(filepath.Join(dir, importOverrideResult), payload, 0644); err != nil {
			log.Println("writing import override report failed, error: ", err)
			os.Exit(1)
		}
		return
	}

	if err := generateImportConfig(dir); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}

func generateImportConfig(stateFilePath string) error {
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
	for _, res := range resourceState.Resources {
		if res.Mode != "managed" || !strings.HasPrefix(res.Type, "alicloud_") {
			continue
		}
		if _, ok := importUnsupportedResources[res.Type]; ok {
			log.Printf("[WARNING] %s does not support import.", res.Type)
			continue
		}
		for _, instance := range res.Instances {
			item := instance.(map[string]interface{})
			id := item["attributes"].(map[string]interface{})["id"]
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
			importMap[to] = ImportSourceRef{Type: res.Type, Name: res.Name}
			appendBuf.WriteString(fmt.Sprintf(`
import {
 id = "%s"
 to = %s
}

`, id, to))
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
	return nil
}

// patchGeneratedConfig restores documented create-only Required attributes/blocks
// from main.tf into generate.tf when missing from Terraform's generated config,
// and adds only those attributes to lifecycle.ignore_changes.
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
			log.Printf("[import-override] applied documented create-only required field: %s", entry)
		}
		if len(patchedOnBlock) > 0 {
			addIgnoreChanges(block.Body(), patchedOnBlock)
		}
	}

	if len(applied) == 0 {
		return nil, nil
	}
	formatted := hclwrite.Format(genFile.Bytes())
	if err := os.WriteFile(genPath, formatted, 0644); err != nil {
		return nil, fmt.Errorf("writing patched generate.tf: %w", err)
	}
	return applied, nil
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
	return parseDocumentedManualImportFields(string(raw))
}

// parseDocumentedManualImportFields extracts top-level Required arguments in
// "## Argument Reference" whose description includes manualImportDocPhrase.
func parseDocumentedManualImportFields(markdown string) []string {
	lines := strings.Split(markdown, "\n")
	inArgRef := false
	seen := make(map[string]bool)
	var fields []string

	var curName, curFlags string
	var curText strings.Builder
	flush := func() {
		if curName == "" {
			return
		}
		if requiredRe.MatchString(curFlags) && strings.Contains(strings.ToLower(curText.String()), manualImportDocPhrase) {
			if !seen[curName] {
				seen[curName] = true
				fields = append(fields, curName)
			}
		}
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
	return fields
}

func hasField(body *hclwrite.Body, name string) bool {
	if body.GetAttribute(name) != nil {
		return true
	}
	for _, b := range body.Blocks() {
		if b.Type() == name {
			return true
		}
	}
	return false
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

var importUnsupportedResources = map[string]struct{}{
	"alicloud_ram_access_key":             {},
	"alicloud_ram_role_attachment":        {},
	"alicloud_maxcompute_project":         {},
	"alicloud_api_gateway_app_attachment": {},
	"alicloud_nas_smb_acl_attachment":     {},
	"alicloud_ots_instance_attachment":    {},
}
