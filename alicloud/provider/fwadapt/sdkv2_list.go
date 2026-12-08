package fwadapt

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

type SDKv2ListResourceBase struct {
	ListResourceBase

	resource *sdkschema.Resource
}

var _ interface {
	RawV5Schemas(context.Context, list.RawV5SchemaRequest, *list.RawV5SchemaResponse)
} = (*SDKv2ListResourceBase)(nil)

func (b *SDKv2ListResourceBase) SetResource(res *sdkschema.Resource) {
	if res.Identity == nil {
		panic("the SDK v2 resource bound through fwadapt.SDKv2ListResourceBase " +
			"declares no Identity schema, and every list result must carry one")
	}
	b.resource = res
}

func (b *SDKv2ListResourceBase) RawV5Schemas(ctx context.Context, _ list.RawV5SchemaRequest, resp *list.RawV5SchemaResponse) {
	resp.ProtoV5Schema = b.resource.ProtoSchema(ctx)()
	resp.ProtoV5IdentitySchema = b.resource.ProtoIdentitySchema(ctx)()
}

func (b *SDKv2ListResourceBase) ResourceData() *sdkschema.ResourceData {
	return b.resource.Data(&terraform.InstanceState{})
}
