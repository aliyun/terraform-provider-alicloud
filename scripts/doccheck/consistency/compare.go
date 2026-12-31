package consistency

import (
	"fmt"
	"sort"
	"strings"
)

// skippedSchemaKeys are read-only pagination fields the docs never document.
var skippedSchemaKeys = map[string]struct{}{
	"page_size":   {},
	"page_number": {},
	"total_count": {},
	"max_results": {},
}

// finding is one attribute-level verdict of the comparison; the caller emits
// it as an error result against the docs page.
type finding struct {
	Line    int
	Message string
}

// compareAttributes compares one flattened schema against the parsed docs in
// both directions and returns the findings. The timeouts construct and the
// implicit id attribute are exempt in both directions: SDKv2 declares timeouts
// on schema.Resource rather than inside the Schema map, the framework parser
// cannot see an external timeouts block's members, and id is implicit in both
// dialects and optional in the docs.
func compareAttributes(docs map[string]DocsAttribute, schema Schema) []finding {
	var findings []finding

	schemaKeys := make([]string, 0, len(schema))
	for key := range schema {
		schemaKeys = append(schemaKeys, key)
	}
	sort.Strings(schemaKeys)
	for _, key := range schemaKeys {
		attr := schema[key]
		if _, ok := skippedSchemaKeys[key]; ok {
			continue
		}
		if key == "id" || key == "timeouts" || strings.HasPrefix(key, "timeouts.") {
			continue
		}
		doc, documented := docs[key]
		line := 0
		if documented {
			line = doc.Line
		}
		if !documented {
			findings = append(findings, finding{Line: line, Message: fmt.Sprintf("'%s' is not found in the docs", key)})
		}
		if attr.Deprecated != "" {
			if doc.Deprecated == "" {
				findings = append(findings, finding{Line: line, Message: fmt.Sprintf("'%s' should be marked as Deprecated in the document description", key)})
			}
			continue
		}
		if attr.Optional && !doc.Optional {
			findings = append(findings, finding{Line: line, Message: fmt.Sprintf("'%s' should be marked as Optional in the document", key)})
		}
		if attr.Required && !doc.Required {
			findings = append(findings, finding{Line: line, Message: fmt.Sprintf("'%s' should be marked as Required in the document", key)})
		}
		if attr.ForceNew && !doc.ForceNew {
			findings = append(findings, finding{Line: line, Message: fmt.Sprintf("'%s' should be marked as ForceNew in the document description", key)})
		}
		// Reverse configurability: the branches above only verify that a
		// schema-declared Optional/Required attribute is documented as such.
		// A Computed-only attribute advertised as configurable in the docs
		// must be rejected too, so the docs cannot grant capabilities the
		// schema does not have.
		if !isConfigurableAttribute(key, attr, schema) {
			if doc.Optional {
				findings = append(findings, finding{Line: line, Message: fmt.Sprintf("'%s' is not configurable in the schema and should not be marked as Optional in the document", key)})
			}
			if doc.Required {
				findings = append(findings, finding{Line: line, Message: fmt.Sprintf("'%s' is not configurable in the schema and should not be marked as Required in the document", key)})
			}
		}
	}

	docsKeys := make([]string, 0, len(docs))
	for key := range docs {
		docsKeys = append(docsKeys, key)
	}
	sort.Strings(docsKeys)
	for _, key := range docsKeys {
		if key == "timeouts" || strings.HasPrefix(key, "timeouts.") {
			continue
		}
		if _, ok := schema[key]; !ok && key != "id" {
			doc := docs[key]
			findings = append(findings, finding{Line: doc.Line, Message: fmt.Sprintf("'%s' which described in the docs not found in the resource schema", key)})
		}
	}
	return findings
}

// isConfigurableAttribute reports whether an attribute can be set in HCL
// config. Fields declared inside a framework map[string]attr.Type
// (FromTypeList=true) cannot carry per-field Optional/Required markers in Go
// source; their configurability is inherited from their nearest enclosing
// schema attribute.
func isConfigurableAttribute(path string, attr Attribute, all Schema) bool {
	if attr.Optional || attr.Required {
		return true
	}
	if !attr.FromTypeList {
		return false
	}
	for dot := strings.LastIndex(path, "."); dot > 0; dot = strings.LastIndex(path, ".") {
		path = path[:dot]
		parent, ok := all[path]
		if !ok {
			continue
		}
		if parent.Optional || parent.Required {
			return true
		}
		if !parent.FromTypeList {
			return false
		}
	}
	return false
}
