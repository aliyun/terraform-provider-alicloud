package frameworkschema

import "testing"

func TestUnitParseResolvesFunctionReturnedObjectTypes(t *testing.T) {
	source := `package sae

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func listenerObjectType() attr.Type {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"protocol":    types.StringType,
		"port":        types.Int64Type,
		"target_port": types.Int64Type,
		"status":      types.StringType,
		"cert_ids":    types.StringType,
	}}
}

func instanceObjectType() attr.Type {
	attrs := map[string]attr.Type{
		"nlb_id":         types.StringType,
		"dns_name":       types.StringType,
		"created_by_sae": types.BoolType,
		"listeners":      types.ListType{ElemType: listenerObjectType()},
	}
	return types.ObjectType{AttrTypes: attrs}
}

func (d *nlbDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true},
			"app_id": schema.StringAttribute{Required: true},
			"instances": schema.ListAttribute{
				Computed:    true,
				ElementType: instanceObjectType(),
			},
		},
	}
}
`
	fields := Parse(source)
	wantTypes := map[string]string{
		"id":                              "TypeString",
		"app_id":                          "TypeString",
		"instances":                       "TypeList",
		"instances.nlb_id":                "TypeString",
		"instances.dns_name":              "TypeString",
		"instances.created_by_sae":        "TypeBool",
		"instances.listeners":             "TypeList",
		"instances.listeners.protocol":    "TypeString",
		"instances.listeners.port":        "TypeInt",
		"instances.listeners.target_port": "TypeInt",
		"instances.listeners.status":      "TypeString",
		"instances.listeners.cert_ids":    "TypeString",
	}
	for path, wantType := range wantTypes {
		props, ok := fields[path]
		if !ok {
			t.Errorf("missing field %q in parsed schema; got keys=%v", path, keys(fields))
			continue
		}
		if gotType, _ := props["Type"].(string); gotType != wantType {
			t.Errorf("field %q Type = %q, want %q", path, gotType, wantType)
		}
	}
	if len(fields) != len(wantTypes) {
		t.Errorf("unexpected extra fields: got %d (%v), want %d", len(fields), keys(fields), len(wantTypes))
	}
}

func TestUnitParseHelperReturningSchemaAttributesDoesNotLeakAtRoot(t *testing.T) {
	source := `package demo

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

func (r *demoResource) listenerAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"port":     schema.Int64Attribute{Required: true},
		"protocol": schema.StringAttribute{Optional: true, Computed: true},
	}
}

func (r *demoResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true},
			"listeners": schema.SetNestedAttribute{
				Required: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: r.listenerAttributes(),
				},
			},
		},
	}
}
`
	fields := Parse(source)
	for _, want := range []string{"id", "listeners", "listeners.port", "listeners.protocol"} {
		if _, ok := fields[want]; !ok {
			t.Errorf("missing field %q; got keys=%v", want, keys(fields))
		}
	}
	for _, leaked := range []string{"port", "protocol"} {
		if _, ok := fields[leaked]; ok {
			t.Errorf("helper attribute %q leaked to top-level schema", leaked)
		}
	}
	if got := fields["listeners.port"]["Required"]; got != true {
		t.Errorf("listeners.port Required = %v, want true", got)
	}
}

func TestUnitParseCyclicHelperFunctionsTerminate(t *testing.T) {
	source := `package demo

import "github.com/hashicorp/terraform-plugin-framework/resource/schema"

func a() attr.Type { return b() }
func b() attr.Type { return a() }

func (r *demoResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"loop": schema.ListAttribute{ElementType: a()},
		},
	}
}
`
	fields := Parse(source)
	if _, ok := fields["loop"]; !ok {
		t.Fatalf("expected top-level field loop, got %v", keys(fields))
	}
}

func keys(m map[string]map[string]interface{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
