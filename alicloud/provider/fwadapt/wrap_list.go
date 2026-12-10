package fwadapt

import (
	"context"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/intercept"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func WrapListResource(name string, inner list.ListResource, chain []intercept.Interceptor, bootstrap intercept.ContextBootstrap) list.ListResource {
	if inner == nil || (len(chain) == 0 && bootstrap == nil) {
		return inner
	}
	core := &wrappedListResource{name: name, inner: inner, chain: chain, bootstrap: bootstrap}
	_, withRawV5 := inner.(list.ListResourceWithRawV5Schemas)
	_, withRawV6 := inner.(list.ListResourceWithRawV6Schemas)
	switch {
	case withRawV5 && withRawV6:
		return &listResourceWithRawV5AndV6Schemas{wrappedListResource: core}
	case withRawV5:
		return &listResourceWithRawV5Schemas{wrappedListResource: core}
	case withRawV6:
		return &listResourceWithRawV6Schemas{wrappedListResource: core}
	default:
		return core
	}
}

type wrappedListResource struct {
	name      string
	inner     list.ListResource
	chain     []intercept.Interceptor
	bootstrap intercept.ContextBootstrap

	providerData interface{}
}

var (
	_ list.ListResource                     = (*wrappedListResource)(nil)
	_ list.ListResourceWithConfigure        = (*wrappedListResource)(nil)
	_ list.ListResourceWithConfigValidators = (*wrappedListResource)(nil)
	_ list.ListResourceWithValidateConfig   = (*wrappedListResource)(nil)
)

func (w *wrappedListResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	w.inner.Metadata(ctx, req, resp)
}

func (w *wrappedListResource) ListResourceConfigSchema(ctx context.Context, req list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	w.inner.ListResourceConfigSchema(ctx, req, resp)
}

func (w *wrappedListResource) List(ctx context.Context, req list.ListRequest, stream *list.ListResultsStream) {
	stream.Results = func(push func(list.ListResult) bool) {
		var diags diag.Diagnostics
		innerDiagCount := 0
		stopped := false
		runIntercepted(ctx, w.name, intercept.OpRead, w.chain, w.bootstrap, &diags, w.providerData,
			func(ctx context.Context) {
				var innerStream list.ListResultsStream
				w.inner.List(ctx, req, &innerStream)
				if innerStream.Results == nil {
					return
				}
				innerStream.Results(func(result list.ListResult) bool {
					diags.Append(result.Diagnostics...)
					if !push(result) {
						stopped = true
						return false
					}
					return true
				})
				innerDiagCount = len(diags)
			})
		if stopped || len(diags) == innerDiagCount {
			return
		}
		push(list.ListResult{Diagnostics: diags[innerDiagCount:]})
	}
}

func (w *wrappedListResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	w.providerData = req.ProviderData
	if c, ok := w.inner.(list.ListResourceWithConfigure); ok {
		c.Configure(ctx, req, resp)
	}
	resp.Diagnostics.Append(metaNotInjected(w.name, w.inner, req.ProviderData, resp.Diagnostics)...)
}

func (w *wrappedListResource) ListResourceConfigValidators(ctx context.Context) []list.ConfigValidator {
	if c, ok := w.inner.(list.ListResourceWithConfigValidators); ok {
		return c.ListResourceConfigValidators(ctx)
	}
	return nil
}

func (w *wrappedListResource) ValidateListResourceConfig(ctx context.Context, req list.ValidateConfigRequest, resp *list.ValidateConfigResponse) {
	if c, ok := w.inner.(list.ListResourceWithValidateConfig); ok {
		c.ValidateListResourceConfig(ctx, req, resp)
	}
}

type listResourceWithRawV5Schemas struct {
	*wrappedListResource
}

var _ list.ListResourceWithRawV5Schemas = (*listResourceWithRawV5Schemas)(nil)

func (w *listResourceWithRawV5Schemas) RawV5Schemas(ctx context.Context, req list.RawV5SchemaRequest, resp *list.RawV5SchemaResponse) {
	w.inner.(list.ListResourceWithRawV5Schemas).RawV5Schemas(ctx, req, resp)
}

type listResourceWithRawV6Schemas struct {
	*wrappedListResource
}

var _ list.ListResourceWithRawV6Schemas = (*listResourceWithRawV6Schemas)(nil)

func (w *listResourceWithRawV6Schemas) RawV6Schemas(ctx context.Context, req list.RawV6SchemaRequest, resp *list.RawV6SchemaResponse) {
	w.inner.(list.ListResourceWithRawV6Schemas).RawV6Schemas(ctx, req, resp)
}

type listResourceWithRawV5AndV6Schemas struct {
	*wrappedListResource
}

var (
	_ list.ListResourceWithRawV5Schemas = (*listResourceWithRawV5AndV6Schemas)(nil)
	_ list.ListResourceWithRawV6Schemas = (*listResourceWithRawV5AndV6Schemas)(nil)
)

func (w *listResourceWithRawV5AndV6Schemas) RawV5Schemas(ctx context.Context, req list.RawV5SchemaRequest, resp *list.RawV5SchemaResponse) {
	w.inner.(list.ListResourceWithRawV5Schemas).RawV5Schemas(ctx, req, resp)
}

func (w *listResourceWithRawV5AndV6Schemas) RawV6Schemas(ctx context.Context, req list.RawV6SchemaRequest, resp *list.RawV6SchemaResponse) {
	w.inner.(list.ListResourceWithRawV6Schemas).RawV6Schemas(ctx, req, resp)
}
