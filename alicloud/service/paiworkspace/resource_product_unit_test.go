package paiworkspace

import (
	"context"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitPaiWorkspaceProductInstancePropertyKeyDisambiguatesNUL(t *testing.T) {
	left := productInstancePropertyKey(productInstancePropertyModel{
		Code: types.StringValue("a"), Name: types.StringValue("b\x00c"), Value: types.StringNull(),
	})
	right := productInstancePropertyKey(productInstancePropertyModel{
		Code: types.StringValue("a\x00b"), Name: types.StringValue("c"), Value: types.StringNull(),
	})
	if left == right {
		t.Fatalf("different property tuples produced the same key: %v", left)
	}
}

func TestUnitPaiWorkspaceProductInstancePropertiesRejectNULCollision(t *testing.T) {
	propertyType := types.ObjectType{AttrTypes: map[string]attr.Type{
		"code": types.StringType, "name": types.StringType, "value": types.StringType,
	}}
	leftProperty := types.ObjectValueMust(propertyType.AttrTypes, map[string]attr.Value{
		"code": types.StringValue("a"), "name": types.StringValue("b\x00c"), "value": types.StringNull(),
	})
	rightProperty := types.ObjectValueMust(propertyType.AttrTypes, map[string]attr.Value{
		"code": types.StringValue("a\x00b"), "name": types.StringValue("c"), "value": types.StringNull(),
	})
	left := types.ListValueMust(propertyType, []attr.Value{leftProperty})
	right := types.ListValueMust(propertyType, []attr.Value{rightProperty})

	equivalent, diags := productInstancePropertiesEquivalent(context.Background(), left, right)
	if diags.HasError() {
		t.Fatalf("comparing property lists: %v", diags)
	}
	if equivalent {
		t.Fatal("different property lists were classified as equivalent")
	}
}

func TestUnitPaiWorkspaceProductCreateReadUsesRemainingBudget(t *testing.T) {
	const operationBudget = 2 * time.Second
	deadline := time.Now().Add(operationBudget)
	time.Sleep(100 * time.Millisecond)

	state := productResourceModel{Id: types.StringValue("PAI_share")}
	var remaining time.Duration
	_, err := productReadWithRemainingBudget(context.Background(), state, deadline, func(ctx context.Context, prior productResourceModel, timeout time.Duration) (productResourceModel, error) {
		remaining = timeout
		return prior, nil
	})
	if err != nil {
		t.Fatalf("reading with remaining budget: %v", err)
	}
	if remaining <= 0 || remaining >= operationBudget {
		t.Fatalf("post-create read timeout = %s, want less than the original %s budget after elapsed work", remaining, operationBudget)
	}
}
