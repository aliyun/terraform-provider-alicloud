package fc

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	fcsdk "github.com/aliyun/fc-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// TestUnitAlicloudFCCustomDomainResourceReadRouteFields verifies the resource
// Read behaviour for routes whose pointer fields are omitted by the FC API
// (formal review F-11): a route missing any Required sub-attribute
// (path/service_name/function_name) must surface an explicit error instead of
// writing "" into state, which violated the Required constraint and left a
// persistent plan diff that repeatedly called UpdateCustomDomain. A complete
// route with an omitted qualifier (Optional) must still read back with the
// qualifier as an empty string.
//
// The test is network-free: gomonkey patches AliyunClient.WithFcClient to
// return a forged *fc.GetCustomDomainOutput. The SDK output embeds the
// unexported customDomainMetadata, so its fields cannot be set in a struct
// literal; the SDK itself fills the output by unmarshalling the HTTP response
// body, and the forged output is built the same way.
func TestUnitAlicloudFCCustomDomainResourceReadRouteFields(t *testing.T) {
	// Keep logs.AddDebug from dereferencing the typed-nil requestInfo client
	// captured below when a developer runs tests with DEBUG=terraform.
	t.Setenv("DEBUG", "")

	newOutput := func(t *testing.T, routes []fcsdk.PathConfig) *fcsdk.GetCustomDomainOutput {
		t.Helper()
		routeJSON, err := json.Marshal(&fcsdk.RouteConfig{Routes: routes})
		if err != nil {
			t.Fatalf("marshal forged route config: %v", err)
		}
		payload := fmt.Sprintf(`{"domainName":"foo.com","accountId":"12345","protocol":"HTTP","apiVersion":"1","createdTime":"2026-01-01T00:00:00Z","lastModifiedTime":"2026-01-01T00:00:00Z","routeConfig":%s}`, routeJSON)
		output := &fcsdk.GetCustomDomainOutput{}
		if err := json.Unmarshal([]byte(payload), output); err != nil {
			t.Fatalf("unmarshal forged GetCustomDomain response: %v", err)
		}
		return output
	}

	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := &client.AliyunClient{}

	// AC1: a route missing a Required field (service_name) returns an explicit
	// error and never writes "" into state for that route.
	badOutput := newOutput(t, []fcsdk.PathConfig{{Path: strPtr("/*"), FunctionName: strPtr("fn")}})
	patches.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "WithFcClient",
		func(_ *client.AliyunClient, _ func(*fcsdk.Client) (interface{}, error)) (interface{}, error) {
			return badOutput, nil
		})
	d, _ := schema.InternalMap(resourceAlicloudFCCustomDomain().Schema).Data(nil, nil)
	d.SetId("foo.com")

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("resourceAlicloudFCCustomDomainRead panicked: %v", r)
		}
	}()
	err := resourceAlicloudFCCustomDomainRead(d, meta)
	if err == nil {
		t.Fatalf("expected an error for a route missing required service_name, got nil")
	}
	if !strings.Contains(err.Error(), "Illegal route config") {
		t.Errorf("expected 'Illegal route config' error, got: %v", err)
	}
	if rc := d.Get("route_config").([]interface{}); len(rc) != 0 {
		t.Errorf("route_config: expected empty list on error, got %d element(s)", len(rc))
	}

	// AC2: a complete route with an omitted qualifier (Optional) reads back with
	// the route fields preserved and qualifier as an empty string.
	goodOutput := newOutput(t, []fcsdk.PathConfig{{
		Path:         strPtr("/*"),
		ServiceName:  strPtr("svc"),
		FunctionName: strPtr("fn"),
	}})
	patches.Reset()
	patches.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "WithFcClient",
		func(_ *client.AliyunClient, _ func(*fcsdk.Client) (interface{}, error)) (interface{}, error) {
			return goodOutput, nil
		})
	d2, _ := schema.InternalMap(resourceAlicloudFCCustomDomain().Schema).Data(nil, nil)
	d2.SetId("foo.com")

	if err := resourceAlicloudFCCustomDomainRead(d2, meta); err != nil {
		t.Fatalf("resourceAlicloudFCCustomDomainRead returned unexpected error: %v", err)
	}
	rc := d2.Get("route_config").([]interface{})
	if len(rc) != 1 {
		t.Fatalf("route_config: expected 1 route, got %d", len(rc))
	}
	route := rc[0].(map[string]interface{})
	for key, want := range map[string]string{
		"path":          "/*",
		"service_name":  "svc",
		"function_name": "fn",
		"qualifier":     "",
	} {
		if v := route[key].(string); v != want {
			t.Errorf("route[0].%s: expected %q, got %q", key, want, v)
		}
	}
}

func strPtr(v string) *string { return &v }
