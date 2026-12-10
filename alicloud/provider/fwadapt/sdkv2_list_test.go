package fwadapt

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
)

type stubSdkv2BackedList struct {
	SDKv2ListResourceBase
}

func (s *stubSdkv2BackedList) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "alicloud_unit_test"
}

func (s *stubSdkv2BackedList) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = listschema.Schema{
		Attributes: map[string]listschema.Attribute{
			"name_regex": listschema.StringAttribute{Optional: true},
		},
	}
}

func (s *stubSdkv2BackedList) List(_ context.Context, _ list.ListRequest, stream *list.ListResultsStream) {
	stream.Results = list.NoListResults
}

func sdkv2ListTestResource(withIdentity bool) *sdkschema.Resource {
	res := &sdkschema.Resource{
		Schema: map[string]*sdkschema.Schema{
			"key_pair_name": {Type: sdkschema.TypeString, Optional: true, Computed: true},
		},
		Read: func(_ *sdkschema.ResourceData, _ interface{}) error { return nil },
	}
	if withIdentity {
		res.Identity = &sdkschema.ResourceIdentity{
			SchemaFunc: func() map[string]*sdkschema.Schema {
				return map[string]*sdkschema.Schema{
					// lintignore: S013
					"key_pair_name": {Type: sdkschema.TypeString, RequiredForImport: true},
				}
			},
		}
	}
	return res
}

func TestUnitSDKv2ListResourceBaseLeavesTheConfigSchemaToTheImplementation(t *testing.T) {
	ctx := context.Background()
	lr := &stubSdkv2BackedList{}
	lr.SetResource(sdkv2ListTestResource(true))

	var schemaResp list.ListResourceSchemaResponse
	lr.ListResourceConfigSchema(ctx, list.ListResourceSchemaRequest{}, &schemaResp)
	if _, ok := schemaResp.Schema.Attributes["name_regex"]; !ok {
		t.Fatalf("config schema = %v", schemaResp.Schema.Attributes)
	}
}

func TestUnitSDKv2ListResourceBaseRawV5SchemasComeFromTheResource(t *testing.T) {
	ctx := context.Background()
	res := sdkv2ListTestResource(true)
	lr := &stubSdkv2BackedList{}
	lr.SetResource(res)

	withRaw, ok := list.ListResource(lr).(list.ListResourceWithRawV5Schemas)
	if !ok {
		t.Fatalf("%T does not implement ListResourceWithRawV5Schemas", lr)
	}

	var resp list.RawV5SchemaResponse
	withRaw.RawV5Schemas(ctx, list.RawV5SchemaRequest{}, &resp)

	if want := res.ProtoSchema(ctx)(); !reflect.DeepEqual(resp.ProtoV5Schema, want) {
		t.Fatal("ProtoV5Schema is not the resource's ProtoSchema")
	}
	if identitySchema := res.ProtoIdentitySchema(ctx); identitySchema == nil {
		t.Fatal("the resource declares an Identity but ProtoIdentitySchema returned nil")
	} else if want := identitySchema(); !reflect.DeepEqual(resp.ProtoV5IdentitySchema, want) {
		t.Fatal("ProtoV5IdentitySchema is not the resource's ProtoIdentitySchema")
	}

	names := make([]string, 0, len(resp.ProtoV5Schema.Block.Attributes))
	for _, attr := range resp.ProtoV5Schema.Block.Attributes {
		names = append(names, attr.Name)
	}
	for _, want := range []string{"id", "key_pair_name"} {
		found := false
		for _, name := range names {
			if name == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("ProtoV5Schema has no %q attribute, only %v", want, names)
		}
	}

	if got := resp.ProtoV5IdentitySchema.IdentityAttributes[0].Name; got != "key_pair_name" {
		t.Fatalf("identity schema attribute = %q", got)
	}
}

func TestUnitSDKv2ListResourceBaseRejectsAResourceWithoutIdentity(t *testing.T) {
	lr := &stubSdkv2BackedList{}

	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("binding a resource without an Identity did not fail")
		}
		message, ok := recovered.(string)
		if !ok {
			t.Fatalf("recovered %T, want a string", recovered)
		}
		for _, want := range []string{"SDKv2ListResourceBase", "Identity schema"} {
			if !strings.Contains(message, want) {
				t.Fatalf("message %q does not mention %q", message, want)
			}
		}
	}()

	lr.SetResource(sdkv2ListTestResource(false))
}

func TestUnitSDKv2ListResourceBaseBuildsResultStateFromTheBoundSchema(t *testing.T) {
	lr := &stubSdkv2BackedList{}
	lr.SetResource(sdkv2ListTestResource(true))

	rd := lr.ResourceData()
	if rd == nil {
		t.Fatal("ResourceData returned nil")
	}
	if err := rd.Set("key_pair_name", "kp-unit"); err != nil {
		t.Fatalf("setting key_pair_name: %s", err)
	}
	if got := rd.Get("key_pair_name"); got != "kp-unit" {
		t.Fatalf("key_pair_name = %v", got)
	}
}

func TestUnitSDKv2ListResourceBaseKeepsTheInjectedMeta(t *testing.T) {
	ctx := context.Background()
	lr := &stubSdkv2BackedList{}
	lr.SetResource(sdkv2ListTestResource(true))

	client := &connectivity.AliyunClient{}
	var resp resource.ConfigureResponse
	lr.Configure(ctx, resource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diags: %v", resp.Diagnostics)
	}
	if lr.Meta() != client {
		t.Fatal("Configure did not inject the meta")
	}
}

func TestUnitSDKv2ListResourceBaseLeavesProtoV6ToTheImplementation(t *testing.T) {
	lr := &stubSdkv2BackedList{}
	lr.SetResource(sdkv2ListTestResource(true))

	if _, ok := list.ListResource(lr).(list.ListResourceWithRawV6Schemas); ok {
		t.Fatalf("%T advertises raw proto6 schemas it cannot produce", lr)
	}
}
