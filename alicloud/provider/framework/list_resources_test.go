package framework

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestListResourcesWiresTheKeyPairList(t *testing.T) {
	ctx := context.Background()

	var keyPair list.ListResource
	for _, factory := range (&alicloudProvider{}).ListResources(ctx) {
		lr := factory()
		var metadata resource.MetadataResponse
		lr.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "alicloud"}, &metadata)
		if metadata.TypeName == "alicloud_ecs_key_pair" {
			keyPair = lr
			break
		}
	}
	if keyPair == nil {
		t.Fatal("alicloud_ecs_key_pair is not registered as a list resource")
	}
	if got := reflect.TypeOf(keyPair).String(); got != "*fwadapt.listResourceWithRawV5Schemas" {
		t.Fatalf("key pair list type = %s, want the RawV5 wrapper", got)
	}
	if _, ok := keyPair.(list.ListResourceWithConfigure); !ok {
		t.Fatalf("%T carries no Configure capability", keyPair)
	}

	raw, ok := keyPair.(list.ListResourceWithRawV5Schemas)
	if !ok {
		t.Fatalf("%T carries no raw proto5 schemas", keyPair)
	}
	var resp list.RawV5SchemaResponse
	raw.RawV5Schemas(ctx, list.RawV5SchemaRequest{}, &resp)
	if resp.ProtoV5Schema == nil {
		t.Fatal("ProtoV5Schema is empty")
	}
	if resp.ProtoV5IdentitySchema == nil || len(resp.ProtoV5IdentitySchema.IdentityAttributes) != 1 {
		t.Fatalf("ProtoV5IdentitySchema = %v", resp.ProtoV5IdentitySchema)
	}
	if got := resp.ProtoV5IdentitySchema.IdentityAttributes[0].Name; got != "key_pair_name" {
		t.Fatalf("identity attribute = %q", got)
	}
}
