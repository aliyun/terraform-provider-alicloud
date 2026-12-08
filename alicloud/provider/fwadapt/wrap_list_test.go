package fwadapt

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/intercept"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

type stubListResource struct {
	results        []list.ListResult
	events         *[]string
	listCalled     bool
	configuredWith interface{}
	ctxSeen        context.Context
	validators     []list.ConfigValidator
	validateCalled bool
}

func (s *stubListResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "test_stub"
}

func (s *stubListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema.Attributes = map[string]listschema.Attribute{
		"name_regex": listschema.StringAttribute{Optional: true},
	}
}

func (s *stubListResource) List(ctx context.Context, _ list.ListRequest, stream *list.ListResultsStream) {
	s.listCalled = true
	s.ctxSeen = ctx
	stream.Results = func(push func(list.ListResult) bool) {
		for _, result := range s.results {
			if s.events != nil {
				*s.events = append(*s.events, "emit:"+result.DisplayName)
			}
			if !push(result) {
				return
			}
		}
	}
}

func (s *stubListResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	s.configuredWith = req.ProviderData
}

func (s *stubListResource) ListResourceConfigValidators(context.Context) []list.ConfigValidator {
	return s.validators
}

func (s *stubListResource) ValidateListResourceConfig(context.Context, list.ValidateConfigRequest, *list.ValidateConfigResponse) {
	s.validateCalled = true
}

type nativeListStub struct {
	ListResourceBase
	validators     []list.ConfigValidator
	validateCalled bool
}

func (s *nativeListStub) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "test_native"
}

func (s *nativeListStub) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema.Attributes = map[string]listschema.Attribute{
		"name_regex": listschema.StringAttribute{Optional: true},
	}
}

func (s *nativeListStub) List(_ context.Context, _ list.ListRequest, stream *list.ListResultsStream) {
	stream.Results = list.NoListResults
}

func (s *nativeListStub) ListResourceConfigValidators(context.Context) []list.ConfigValidator {
	return s.validators
}

func (s *nativeListStub) ValidateListResourceConfig(context.Context, list.ValidateConfigRequest, *list.ValidateConfigResponse) {
	s.validateCalled = true
}

type rawV5ListStub struct{ stubListResource }

func (s *rawV5ListStub) RawV5Schemas(_ context.Context, _ list.RawV5SchemaRequest, resp *list.RawV5SchemaResponse) {
	resp.ProtoV5Schema = &tfprotov5.Schema{}
	resp.ProtoV5IdentitySchema = &tfprotov5.ResourceIdentitySchema{}
}

type rawV6ListStub struct{ stubListResource }

func (s *rawV6ListStub) RawV6Schemas(_ context.Context, _ list.RawV6SchemaRequest, resp *list.RawV6SchemaResponse) {
	resp.ProtoV6Schema = &tfprotov6.Schema{}
	resp.ProtoV6IdentitySchema = &tfprotov6.ResourceIdentitySchema{}
}

type rawV5AndV6ListStub struct{ stubListResource }

func (s *rawV5AndV6ListStub) RawV5Schemas(_ context.Context, _ list.RawV5SchemaRequest, resp *list.RawV5SchemaResponse) {
	resp.ProtoV5Schema = &tfprotov5.Schema{}
	resp.ProtoV5IdentitySchema = &tfprotov5.ResourceIdentitySchema{}
}

func (s *rawV5AndV6ListStub) RawV6Schemas(_ context.Context, _ list.RawV6SchemaRequest, resp *list.RawV6SchemaResponse) {
	resp.ProtoV6Schema = &tfprotov6.Schema{}
	resp.ProtoV6IdentitySchema = &tfprotov6.ResourceIdentitySchema{}
}

type listInterceptor struct {
	events    *[]string
	beforeErr error
	afterErr  error
	errSeen   error
	callSeen  intercept.Call
	metaSeen  interface{}
}

func (i *listInterceptor) Before(_ context.Context, call intercept.Call) error {
	if i.events != nil {
		*i.events = append(*i.events, "before")
	}
	i.callSeen = call
	i.metaSeen = call.Meta
	return i.beforeErr
}

func (i *listInterceptor) After(_ context.Context, call intercept.Call, err error) error {
	if i.events != nil {
		*i.events = append(*i.events, "after")
	}
	i.callSeen = call
	i.errSeen = err
	if i.afterErr != nil {
		return i.afterErr
	}
	return err
}

type stubListConfigValidator struct{}

func (stubListConfigValidator) Description(context.Context) string         { return "stub" }
func (stubListConfigValidator) MarkdownDescription(context.Context) string { return "stub" }
func (stubListConfigValidator) ValidateListResourceConfig(context.Context, list.ValidateConfigRequest, *list.ValidateConfigResponse) {
}

func collectWrappedListResults(t *testing.T, wrapped list.ListResource) []list.ListResult {
	t.Helper()
	var stream list.ListResultsStream
	wrapped.List(context.Background(), list.ListRequest{}, &stream)
	if stream.Results == nil {
		t.Fatal("wrapper did not provide a results iterator")
	}
	var results []list.ListResult
	stream.Results(func(result list.ListResult) bool {
		results = append(results, result)
		return true
	})
	return results
}

func TestUnitWrapListResourceNilChainIsIdentity(t *testing.T) {
	inner := &stubListResource{}
	if got := WrapListResource("test", inner, nil, nil); got != list.ListResource(inner) {
		t.Fatal("nil chain and bootstrap must return the same list resource")
	}
	if got := WrapListResource("test", inner, []intercept.Interceptor{}, nil); got != list.ListResource(inner) {
		t.Fatal("empty chain and nil bootstrap must return the same list resource")
	}
}

func TestUnitWrapListResourceRunsAfterResultIteration(t *testing.T) {
	var events []string
	inner := &stubListResource{
		events: &events,
		results: []list.ListResult{{
			DisplayName: "one",
			Diagnostics: diag.Diagnostics{diag.NewErrorDiagnostic("inner error", "detail")},
		}},
	}
	rec := &listInterceptor{events: &events, afterErr: errors.New("rewritten")}
	wrapped := WrapListResource("test", inner, []intercept.Interceptor{rec}, nil)

	results := collectWrappedListResults(t, wrapped)

	if want := []string{"before", "emit:one", "after"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	if rec.callSeen.Name != "test" || rec.callSeen.Op != intercept.OpRead {
		t.Fatalf("call = %#v, want test/Read", rec.callSeen)
	}
	if rec.errSeen == nil || rec.errSeen.Error() != "inner error: detail" {
		t.Fatalf("After error = %v, want inner error: detail", rec.errSeen)
	}
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want the original result and the rewritten error", len(results))
	}
	if got := results[0].Diagnostics[0].Summary(); got != "inner error" {
		t.Fatalf("original diagnostic = %q, want inner error", got)
	}
	if got := results[1].Diagnostics[0].Summary(); got != "rewritten" {
		t.Fatalf("additional diagnostic = %q, want rewritten", got)
	}
}

func TestUnitWrapListResourceBeforeAbortSkipsInner(t *testing.T) {
	var events []string
	inner := &stubListResource{
		events:  &events,
		results: []list.ListResult{{DisplayName: "must not run"}},
	}
	rec := &listInterceptor{events: &events, beforeErr: errors.New("abort")}
	wrapped := WrapListResource("test", inner, []intercept.Interceptor{rec}, nil)

	results := collectWrappedListResults(t, wrapped)

	if inner.listCalled {
		t.Fatal("inner List must not be called after Before aborts")
	}
	if want := []string{"before", "after"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	if len(results) != 1 || !results[0].Diagnostics.HasError() {
		t.Fatalf("results = %v, want one error result", results)
	}
	if got := results[0].Diagnostics[0].Summary(); got != "abort" {
		t.Fatalf("diagnostic = %q, want abort", got)
	}
}

func TestUnitWrapListResourceConfigureAndBootstrap(t *testing.T) {
	type contextKey struct{}
	inner := &stubListResource{}
	rec := &listInterceptor{}
	meta := &struct{ name string }{name: "provider"}
	bootstrapCalled := false
	wrapped := WrapListResource("test", inner, []intercept.Interceptor{rec}, func(ctx context.Context, call intercept.Call) context.Context {
		bootstrapCalled = true
		if call.Name != "test" || call.Op != intercept.OpRead {
			t.Fatalf("bootstrap call = %#v, want test/Read", call)
		}
		return context.WithValue(ctx, contextKey{}, "bootstrapped")
	})

	withConfigure := wrapped.(list.ListResourceWithConfigure)
	withConfigure.Configure(context.Background(), resource.ConfigureRequest{ProviderData: meta}, &resource.ConfigureResponse{})
	results := collectWrappedListResults(t, wrapped)

	if len(results) != 0 {
		t.Fatalf("results = %v, want none", results)
	}
	if !bootstrapCalled {
		t.Fatal("bootstrap was not called")
	}
	if inner.configuredWith != meta || rec.metaSeen != meta {
		t.Fatalf("inner meta = %v, interceptor meta = %v, want %v", inner.configuredWith, rec.metaSeen, meta)
	}
	if got := inner.ctxSeen.Value(contextKey{}); got != "bootstrapped" {
		t.Fatalf("inner context value = %v, want bootstrapped", got)
	}
}

func TestUnitWrapListResourceStopsWhenDownstreamStops(t *testing.T) {
	var events []string
	inner := &stubListResource{
		events: &events,
		results: []list.ListResult{
			{DisplayName: "first", Diagnostics: diag.Diagnostics{diag.NewErrorDiagnostic("inner error", "")}},
			{DisplayName: "second"},
		},
	}
	rec := &listInterceptor{events: &events, afterErr: errors.New("must not be emitted")}
	wrapped := WrapListResource("test", inner, []intercept.Interceptor{rec}, nil)
	var stream list.ListResultsStream
	wrapped.List(context.Background(), list.ListRequest{}, &stream)
	if inner.listCalled || len(events) != 0 {
		t.Fatalf("List started work before iteration: listCalled = %t, events = %v", inner.listCalled, events)
	}

	var results []list.ListResult
	stream.Results(func(result list.ListResult) bool {
		results = append(results, result)
		return false
	})

	if len(results) != 1 || results[0].DisplayName != "first" {
		t.Fatalf("results = %v, want only first", results)
	}
	if want := []string{"before", "emit:first", "after"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestUnitWrapListResourceForwardsMetadataSchemaAndValidation(t *testing.T) {
	validator := stubListConfigValidator{}
	inner := &stubListResource{validators: []list.ConfigValidator{validator}}
	wrapped := WrapListResource("test", inner, []intercept.Interceptor{&listInterceptor{}}, nil)

	var metadata resource.MetadataResponse
	wrapped.Metadata(context.Background(), resource.MetadataRequest{}, &metadata)
	if metadata.TypeName != "test_stub" {
		t.Fatalf("TypeName = %q, want test_stub", metadata.TypeName)
	}
	var schemaResp list.ListResourceSchemaResponse
	wrapped.ListResourceConfigSchema(context.Background(), list.ListResourceSchemaRequest{}, &schemaResp)
	if _, ok := schemaResp.Schema.Attributes["name_regex"]; !ok {
		t.Fatal("ListResourceConfigSchema did not forward the inner schema")
	}
	validators := wrapped.(list.ListResourceWithConfigValidators).ListResourceConfigValidators(context.Background())
	if len(validators) != 1 {
		t.Fatalf("len(validators) = %d, want 1", len(validators))
	}
	wrapped.(list.ListResourceWithValidateConfig).ValidateListResourceConfig(context.Background(), list.ValidateConfigRequest{}, &list.ValidateConfigResponse{})
	if !inner.validateCalled {
		t.Fatal("ValidateListResourceConfig was not forwarded")
	}
}

func TestUnitWrapListResourcePreservesRawSchemaCapabilities(t *testing.T) {
	for _, tc := range []struct {
		name  string
		inner list.ListResource
		v5    bool
		v6    bool
	}{
		{name: "neither", inner: &stubListResource{}},
		{name: "v5", inner: &rawV5ListStub{}, v5: true},
		{name: "v6", inner: &rawV6ListStub{}, v6: true},
		{name: "both", inner: &rawV5AndV6ListStub{}, v5: true, v6: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wrapped := WrapListResource("test", tc.inner, []intercept.Interceptor{&listInterceptor{}}, nil)
			withV5, hasV5 := wrapped.(list.ListResourceWithRawV5Schemas)
			withV6, hasV6 := wrapped.(list.ListResourceWithRawV6Schemas)
			if hasV5 != tc.v5 || hasV6 != tc.v6 {
				t.Fatalf("RawV5 = %t, RawV6 = %t; want %t/%t", hasV5, hasV6, tc.v5, tc.v6)
			}
			if hasV5 {
				var resp list.RawV5SchemaResponse
				withV5.RawV5Schemas(context.Background(), list.RawV5SchemaRequest{}, &resp)
				if resp.ProtoV5Schema == nil || resp.ProtoV5IdentitySchema == nil {
					t.Fatal("RawV5Schemas was not forwarded")
				}
			}
			if hasV6 {
				var resp list.RawV6SchemaResponse
				withV6.RawV6Schemas(context.Background(), list.RawV6SchemaRequest{}, &resp)
				if resp.ProtoV6Schema == nil || resp.ProtoV6IdentitySchema == nil {
					t.Fatal("RawV6Schemas was not forwarded")
				}
			}
		})
	}
}

func TestUnitWrapListResourceNativeBaseDoesNotGainRawSchemas(t *testing.T) {
	inner := &nativeListStub{}
	wrapped := WrapListResource("test_native", inner, []intercept.Interceptor{&listInterceptor{}}, nil)

	if _, ok := wrapped.(*wrappedListResource); !ok {
		t.Fatalf("native list wrapper = %T, want *wrappedListResource", wrapped)
	}
	if _, ok := wrapped.(list.ListResourceWithRawV5Schemas); ok {
		t.Fatalf("%T unexpectedly gained RawV5 schemas", wrapped)
	}
	if _, ok := wrapped.(list.ListResourceWithRawV6Schemas); ok {
		t.Fatalf("%T unexpectedly gained RawV6 schemas", wrapped)
	}
}

func TestUnitWrapListResourceNativeBaseInjectsMeta(t *testing.T) {
	ctx := context.Background()
	inner := &nativeListStub{}
	rec := &listInterceptor{}
	client := &connectivity.AliyunClient{}
	wrapped := WrapListResource("test_native", inner, []intercept.Interceptor{rec}, nil)

	var configureResp resource.ConfigureResponse
	wrapped.(list.ListResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %v", configureResp.Diagnostics)
	}
	if inner.Meta() != client {
		t.Fatalf("native Meta = %v, want %v", inner.Meta(), client)
	}

	results := collectWrappedListResults(t, wrapped)
	if len(results) != 0 {
		t.Fatalf("results = %v, want none", results)
	}
	if rec.metaSeen != client {
		t.Fatalf("interceptor Meta = %v, want %v", rec.metaSeen, client)
	}
}

func TestUnitWrapListResourceNativeBaseForwardsConfigValidation(t *testing.T) {
	ctx := context.Background()
	validator := stubListConfigValidator{}
	inner := &nativeListStub{validators: []list.ConfigValidator{validator}}
	wrapped := WrapListResource("test_native", inner, []intercept.Interceptor{&listInterceptor{}}, nil)

	var schemaResp list.ListResourceSchemaResponse
	wrapped.ListResourceConfigSchema(ctx, list.ListResourceSchemaRequest{}, &schemaResp)
	if _, ok := schemaResp.Schema.Attributes["name_regex"]; !ok {
		t.Fatal("native ListResourceConfigSchema was not forwarded")
	}
	validators := wrapped.(list.ListResourceWithConfigValidators).ListResourceConfigValidators(ctx)
	if len(validators) != 1 {
		t.Fatalf("len(validators) = %d, want 1", len(validators))
	}
	wrapped.(list.ListResourceWithValidateConfig).ValidateListResourceConfig(ctx, list.ValidateConfigRequest{}, &list.ValidateConfigResponse{})
	if !inner.validateCalled {
		t.Fatal("native ValidateListResourceConfig was not forwarded")
	}
}
