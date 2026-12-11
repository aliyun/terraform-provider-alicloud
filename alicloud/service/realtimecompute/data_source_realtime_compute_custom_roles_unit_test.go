package realtimecompute

// Internal unit test for the private custom-role data source row decoder. It covers the element
// mapping that the public data source factory can only reach through an HTTP fixture, and it does
// not import acctest, so it stays in the product package without an import cycle. This is the single
// complementary internal test file for the custom-roles data source.

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitRealtimeComputeCustomRolesObject(t *testing.T) {
	row := map[string]interface{}{
		"roleId":      "role-1",
		"roleName":    "developer-role",
		"preDefined":  false,
		"description": "custom role",
		"createdAt":   float64(1714058507),
		"modifiedAt":  int64(1714058843),
	}
	value, err := customRolesObject(row)
	if err != nil {
		t.Fatalf("building the role object failed: %s", err)
	}
	object, ok := value.(types.Object)
	if !ok {
		t.Fatalf("unexpected object type %T", value)
	}
	attributes := object.Attributes()
	if attributes["role_id"].(types.String).ValueString() != "role-1" ||
		attributes["role_name"].(types.String).ValueString() != "developer-role" ||
		attributes["description"].(types.String).ValueString() != "custom role" {
		t.Fatalf("unexpected attributes %v", attributes)
	}
	if attributes["pre_defined"].(types.Bool).ValueBool() {
		t.Fatal("pre_defined should be false")
	}
	if attributes["created_at"].(types.Int64).ValueInt64() != 1714058507 ||
		attributes["modified_at"].(types.Int64).ValueInt64() != 1714058843 {
		t.Fatalf("unexpected timestamps %v", attributes)
	}

	// A missing description is reported as the empty string instead of null.
	value, err = customRolesObject(map[string]interface{}{"roleId": "role-2", "roleName": "second"})
	if err != nil {
		t.Fatalf("building a sparse role object failed: %s", err)
	}
	object = value.(types.Object)
	if description := object.Attributes()["description"].(types.String); description.IsNull() || description.ValueString() != "" {
		t.Fatalf("a missing description must become the empty string, got %v", description)
	}

	if _, err := customRolesObject(map[string]interface{}{"roleName": "no-id"}); err == nil {
		t.Fatal("a role without roleId must be an error")
	}
}
