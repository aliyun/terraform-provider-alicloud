// Package consistency is the provider consistency engine: it compares the
// documentation of every touched resource and data source against the schema
// the provider declares. It replaces the legacy scripts/consistency gate and
// runs as an independent command and CI job, sharing the doccheck diff model
// and report vocabulary while keeping its own scope rules: the gate judges
// code changes and docs pages together, including pages deleted while their
// entity stays registered.
//
// The engine needs the code side of the provider: the Owner interface
// supplies the framework registrations and the flattened SDKv2 schemas. Both
// the split-layout resolution and the implementation/docs reads resolve paths
// relative to the process working directory, so the tool must run from the
// repository root — the same contract as the legacy gate.
package consistency

import (
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Attribute is one entry of a flattened provider schema. The docs comparison
// needs the configurability and lifecycle markers; the semantic comparison
// (defaults, value domains, timeouts) reads the scalar default, the
// statically readable enum list and the pseudo attributes under "timeouts."
// the SDKv2 adapter injects for schema.Resource.Timeouts.
type Attribute struct {
	Name         string
	Type         string
	Optional     bool
	Required     bool
	Computed     bool
	ForceNew     bool
	Deprecated   string
	FromTypeList bool
	// Default is the scalar schema default rendered as a string; HasDefault
	// reports whether the schema declares Default, HasDefaultFunc whether it
	// declares a runtime-computed DefaultFunc instead.
	Default        string
	HasDefault     bool
	HasDefaultFunc bool
	// PossibleValues is the enum domain declared by the schema when the
	// declaration is statically readable.
	PossibleValues []string
}

// Schema is the flattened attribute map of one entity, keyed by the dotted
// attribute path ("endpoints.ports.protocol").
type Schema map[string]Attribute

// Keys returns the attribute path set. The docs parser uses it to decide
// whether a "### `block`" heading names a schema attribute (or a path prefix)
// and therefore scopes the bullets below it.
func (s Schema) Keys() map[string]struct{} {
	keys := make(map[string]struct{}, len(s))
	for key := range s {
		keys[key] = struct{}{}
	}
	return keys
}

// FlattenSDKv2Schema flattens an SDKv2 schema map into dotted attribute paths,
// recursing into nested resource elements of lists, sets and maps the same
// way the legacy gate did.
func FlattenSDKv2Schema(resourceSchema map[string]*schema.Schema) Schema {
	out := make(Schema)
	flattenSDKv2("", out, resourceSchema)
	return out
}

func flattenSDKv2(rootName string, out Schema, resourceSchema map[string]*schema.Schema) {
	for key, value := range resourceSchema {
		if value == nil {
			continue
		}
		fullKey := key
		if rootName != "" {
			fullKey = rootName + "." + key
		}
		if _, ok := out[fullKey]; !ok {
			attr := Attribute{
				Name:           fullKey,
				Type:           value.Type.String(),
				Optional:       value.Optional,
				Required:       value.Required,
				Computed:       value.Computed,
				ForceNew:       value.ForceNew,
				Deprecated:     value.Deprecated,
				HasDefaultFunc: value.DefaultFunc != nil,
			}
			if rendered, ok := renderScalarDefault(value.Default); ok {
				attr.Default = rendered
				attr.HasDefault = true
			}
			out[fullKey] = attr
		}
		switch value.Type {
		case schema.TypeSet, schema.TypeList:
			if _, ok := value.Elem.(*schema.Schema); ok {
				continue
			}
			if elem, ok := value.Elem.(*schema.Resource); ok && elem != nil {
				flattenSDKv2(fullKey, out, elem.Schema)
			}
		case schema.TypeMap:
			if elem, ok := value.Elem.(*schema.Resource); ok && elem != nil {
				flattenSDKv2(fullKey, out, elem.Schema)
			}
		}
	}
}

// FlattenFrameworkSchema flattens a statically parsed framework declaration
// (frameworkschema.Parse) into the same shape FlattenSDKv2Schema produces.
// Unset Optional/Required flags mean neither, so they stay false.
func FlattenFrameworkSchema(parsed map[string]map[string]interface{}) Schema {
	out := make(Schema, len(parsed))
	for path, props := range parsed {
		attr := Attribute{Name: path}
		if v, ok := props["Type"].(string); ok {
			attr.Type = v
		}
		if v, ok := props["Optional"].(bool); ok {
			attr.Optional = v
		}
		if v, ok := props["Required"].(bool); ok {
			attr.Required = v
		}
		if v, ok := props["Computed"].(bool); ok {
			attr.Computed = v
		}
		if v, ok := props["ForceNew"].(bool); ok {
			attr.ForceNew = v
		}
		if v, ok := props["Deprecated"].(string); ok {
			attr.Deprecated = v
		}
		if v, ok := props["FromTypeList"].(bool); ok {
			attr.FromTypeList = v
		}
		if v, ok := props["Default"].(string); ok {
			attr.Default = v
			attr.HasDefault = true
		}
		if v, ok := props["PossibleValues"].([]string); ok {
			attr.PossibleValues = v
		}
		out[path] = attr
	}
	return out
}

// renderScalarDefault renders a scalar SDKv2 schema default as a string.
// Composite defaults (lists, sets, maps) and unset defaults are skipped so the
// semantic comparison never guesses a representation.
func renderScalarDefault(v interface{}) (string, bool) {
	switch t := v.(type) {
	case string:
		return t, true
	case bool:
		return strconv.FormatBool(t), true
	case int:
		return strconv.Itoa(t), true
	case int64:
		return strconv.FormatInt(t, 10), true
	case float32:
		return strconv.FormatFloat(float64(t), 'f', -1, 32), true
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64), true
	}
	return "", false
}
