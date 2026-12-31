package fc

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	fcsdk "github.com/aliyun/fc-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// TestUnitAlicloudFCCustomDomainsDataSourceNilFields verifies the data source
// Read does not panic when the FC ListCustomDomains response omits domain-level
// and route pointer string fields — the root cause of the nil pointer panic in
// GitHub issue #9166. It also asserts empty fields surface as empty strings and
// that the existing domains/ids/names output semantics are preserved.
//
// The test is network-free: gomonkey patches AliyunClient.WithFcClient to return
// a forged *fc.ListCustomDomainsOutput. The CustomDomains slice element type is
// the SDK's unexported customDomainMetadata, so the two test elements are built
// via reflection; the exported RouteConfig/PathConfig values are constructed
// normally.
func TestUnitAlicloudFCCustomDomainsDataSourceNilFields(t *testing.T) {
	// Keep logs.AddDebug from dereferencing the typed-nil requestInfo client
	// captured below when a developer runs tests with DEBUG=terraform.
	t.Setenv("DEBUG", "")

	// fc-go-sdk defines ListCustomDomainsOutput.CustomDomains as
	// []*customDomainMetadata where customDomainMetadata is unexported. Build the
	// two test elements via reflection so the test compiles without naming that
	// type, while constructing the exported RouteConfig/PathConfig values directly.
	output := &fcsdk.ListCustomDomainsOutput{}
	outVal := reflect.ValueOf(output).Elem()
	cdField := outVal.FieldByName("CustomDomains") // []*customDomainMetadata
	elemPtrType := cdField.Type().Elem()           // *customDomainMetadata
	elemType := elemPtrType.Elem()                 // customDomainMetadata

	// First domain: every domain-level pointer field is nil and both RouteConfig
	// and CertConfig are nil. Pre-fix this triggered the panic at *domain.DomainName,
	// *domain.AccountID, *domain.Protocol and *domain.APIVersion.
	allNilDomain := reflect.New(elemType) // *customDomainMetadata with all nil fields

	// Second domain: DomainName/Protocol set, RouteConfig present but its PathConfig
	// has all-nil pointer fields. Pre-fix this triggered the panic at *v.Path,
	// *v.ServiceName, *v.FunctionName and *v.Qualifier.
	routeNilFieldsDomain := reflect.New(elemType)
	rnfd := routeNilFieldsDomain.Elem()
	foo := "foo.com"
	rnfd.FieldByName("DomainName").Set(reflect.ValueOf(&foo))
	httpProto := "HTTP"
	rnfd.FieldByName("Protocol").Set(reflect.ValueOf(&httpProto))
	rnfd.FieldByName("RouteConfig").Set(reflect.ValueOf(&fcsdk.RouteConfig{
		Routes: []fcsdk.PathConfig{{}},
	}))

	// Third domain: RouteConfig nil and CertConfig present with CertName set but
	// Certificate nil. Pre-fix this triggered the panic at
	// *domain.CertConfig.Certificate; post-fix the certificate must surface as an
	// empty string while cert_name is preserved.
	certNilFieldDomain := reflect.New(elemType)
	cnfd := certNilFieldDomain.Elem()
	bar := "bar.com"
	cnfd.FieldByName("DomainName").Set(reflect.ValueOf(&bar))
	certName := "test"
	cnfd.FieldByName("CertConfig").Set(reflect.ValueOf(&fcsdk.CertConfig{CertName: &certName}))

	// A nil array element (JSON null) is skipped instead of dereferenced.
	customDomains := reflect.MakeSlice(cdField.Type(), 4, 4)
	customDomains.Index(0).Set(allNilDomain)
	customDomains.Index(1).Set(routeNilFieldsDomain)
	customDomains.Index(2).Set(certNilFieldDomain)
	cdField.Set(customDomains)

	patches := gomonkey.NewPatches()
	defer patches.Reset()
	patches.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "WithFcClient",
		func(_ *client.AliyunClient, _ func(*fcsdk.Client) (interface{}, error)) (interface{}, error) {
			return output, nil
		})

	d, _ := schema.InternalMap(dataSourceAlicloudFcCustomDomains().Schema).Data(nil, nil)
	meta := &client.AliyunClient{}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("dataSourceAlicloudFcCustomDomainsRead panicked on nil pointer fields: %v", r)
		}
	}()
	if err := dataSourceAlicloudFcCustomDomainsRead(d, meta); err != nil {
		t.Fatalf("dataSourceAlicloudFcCustomDomainsRead returned unexpected error: %v", err)
	}

	domains := d.Get("domains").([]interface{})
	if len(domains) != 3 {
		t.Fatalf("expected 3 domains, got %d", len(domains))
	}

	// AC1: domain-level nil pointer fields surface as empty strings; nil
	// RouteConfig / CertConfig yield empty lists instead of a panic.
	first := domains[0].(map[string]interface{})
	for _, key := range []string{"id", "domain_name", "account_id", "protocol", "api_version"} {
		if v := first[key].(string); v != "" {
			t.Errorf("domain[0].%s: expected empty string for nil pointer, got %q", key, v)
		}
	}
	if rc := first["route_config"].([]interface{}); len(rc) != 0 {
		t.Errorf("domain[0].route_config: expected empty list for nil RouteConfig, got %d", len(rc))
	}
	if cc := first["cert_config"].([]interface{}); len(cc) != 0 {
		t.Errorf("domain[0].cert_config: expected empty list for nil CertConfig, got %d", len(cc))
	}

	// AC1 (route fields): DomainName preserved; nil route pointer fields surface
	// as empty strings with no panic.
	second := domains[1].(map[string]interface{})
	if v := second["domain_name"].(string); v != "foo.com" {
		t.Errorf("domain[1].domain_name: expected foo.com, got %q", v)
	}
	rc2 := second["route_config"].([]interface{})
	if len(rc2) != 1 {
		t.Fatalf("domain[1].route_config: expected 1 route, got %d", len(rc2))
	}
	route := rc2[0].(map[string]interface{})
	for _, key := range []string{"path", "service_name", "function_name", "qualifier"} {
		if v := route[key].(string); v != "" {
			t.Errorf("route[0].%s: expected empty string for nil pointer, got %q", key, v)
		}
	}

	// AC1 (cert fields): CertName preserved; nil Certificate surfaces as an empty
	// string instead of panicking.
	third := domains[2].(map[string]interface{})
	if v := third["domain_name"].(string); v != "bar.com" {
		t.Errorf("domain[2].domain_name: expected bar.com, got %q", v)
	}
	cc2 := third["cert_config"].([]interface{})
	if len(cc2) != 1 {
		t.Fatalf("domain[2].cert_config: expected 1 cert, got %d", len(cc2))
	}
	cert := cc2[0].(map[string]interface{})
	if v := cert["cert_name"].(string); v != "test" {
		t.Errorf("cert[0].cert_name: expected test, got %q", v)
	}
	if v := cert["certificate"].(string); v != "" {
		t.Errorf("cert[0].certificate: expected empty string for nil pointer, got %q", v)
	}

	// AC2: ids/names output semantics preserved — with no name_regex/ids filter
	// set, all three domains survive, empty domain name first then foo.com/bar.com.
	ids := d.Get("ids").([]interface{})
	names := d.Get("names").([]interface{})
	if len(ids) != 3 || len(names) != 3 {
		t.Fatalf("expected 3 ids and 3 names, got ids=%d names=%d", len(ids), len(names))
	}
	if names[1].(string) != "foo.com" {
		t.Errorf("names[1]: expected foo.com, got %q", names[1])
	}
	if names[2].(string) != "bar.com" {
		t.Errorf("names[2]: expected bar.com, got %q", names[2])
	}
	if ids[1].(string) != "foo.com" {
		t.Errorf("ids[1]: expected foo.com, got %q", ids[1])
	}
	if ids[2].(string) != "bar.com" {
		t.Errorf("ids[2]: expected bar.com, got %q", ids[2])
	}
}

// newListCustomDomainsOutput builds a *fcsdk.ListCustomDomainsOutput the same
// way the FC SDK does: by unmarshalling a JSON payload into the exported output
// whose CustomDomains elements have an unexported type.
func newListCustomDomainsOutput(t *testing.T, payload string) *fcsdk.ListCustomDomainsOutput {
	t.Helper()
	output := &fcsdk.ListCustomDomainsOutput{}
	if err := json.Unmarshal([]byte(payload), output); err != nil {
		t.Fatalf("unmarshal forged ListCustomDomains response: %v", err)
	}
	return output
}

// patchFcListCustomDomains routes ListCustomDomains calls through the forged
// client to handler while keeping the production WithFcClient callback chain.
func patchFcListCustomDomains(handler func(*fcsdk.ListCustomDomainsInput) (*fcsdk.ListCustomDomainsOutput, error)) *gomonkey.Patches {
	patches := gomonkey.NewPatches()
	patches.ApplyMethod(reflect.TypeOf(&fcsdk.Client{}), "ListCustomDomains",
		func(_ *fcsdk.Client, input *fcsdk.ListCustomDomainsInput) (*fcsdk.ListCustomDomainsOutput, error) {
			return handler(input)
		})
	patches.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "WithFcClient",
		func(_ *client.AliyunClient, do func(*fcsdk.Client) (interface{}, error)) (interface{}, error) {
			return do(&fcsdk.Client{})
		})
	return patches
}

// TestUnitAlicloudFCCustomDomainsDataSourcePagination covers F-17: the Read
// loop must terminate only when NextToken is empty/nil. An empty CustomDomains
// page that still carries a NextToken must not stop pagination, otherwise the
// following pages are silently dropped from domains/ids/names.
func TestUnitAlicloudFCCustomDomainsDataSourcePagination(t *testing.T) {
	t.Setenv("DEBUG", "")

	// Page 1: one domain + nextToken; page 2: empty array + nextToken;
	// page 3: one domain + empty nextToken.
	pages := []*fcsdk.ListCustomDomainsOutput{
		newListCustomDomainsOutput(t, `{"customDomains":[{"domainName":"first.example.com","accountId":"123","protocol":"HTTP","apiVersion":"1"}],"nextToken":"page-2"}`),
		newListCustomDomainsOutput(t, `{"customDomains":[],"nextToken":"page-3"}`),
		newListCustomDomainsOutput(t, `{"customDomains":[{"domainName":"third.example.com","accountId":"123","protocol":"HTTP","apiVersion":"1"}]}`),
	}

	var requestTokens []string
	patches := patchFcListCustomDomains(func(input *fcsdk.ListCustomDomainsInput) (*fcsdk.ListCustomDomainsOutput, error) {
		token := ""
		if input != nil && input.NextToken != nil {
			token = *input.NextToken
		}
		requestTokens = append(requestTokens, token)
		idx := len(requestTokens) - 1
		if idx >= len(pages) {
			t.Fatalf("unexpected ListCustomDomains request #%d with NextToken %q", idx+1, token)
		}
		return pages[idx], nil
	})
	defer patches.Reset()

	d, _ := schema.InternalMap(dataSourceAlicloudFcCustomDomains().Schema).Data(nil, nil)
	meta := &client.AliyunClient{}
	if err := dataSourceAlicloudFcCustomDomainsRead(d, meta); err != nil {
		t.Fatalf("dataSourceAlicloudFcCustomDomainsRead returned unexpected error: %v", err)
	}

	if len(requestTokens) != 3 {
		t.Fatalf("expected 3 ListCustomDomains requests, got %d (tokens: %v)", len(requestTokens), requestTokens)
	}
	for i, want := range []string{"", "page-2", "page-3"} {
		if requestTokens[i] != want {
			t.Errorf("request[%d] NextToken: expected %q, got %q", i, want, requestTokens[i])
		}
	}

	domains := d.Get("domains").([]interface{})
	if len(domains) != 2 {
		t.Fatalf("expected 2 domains across pages, got %d", len(domains))
	}
	ids := d.Get("ids").([]interface{})
	names := d.Get("names").([]interface{})
	if len(ids) != 2 || len(names) != 2 {
		t.Fatalf("expected 2 ids and 2 names, got ids=%d names=%d", len(ids), len(names))
	}
	for i, want := range []string{"first.example.com", "third.example.com"} {
		if names[i].(string) != want {
			t.Errorf("names[%d]: expected %q, got %q", i, want, names[i])
		}
		if ids[i].(string) != want {
			t.Errorf("ids[%d]: expected %q, got %q", i, want, ids[i])
		}
		if got := domains[i].(map[string]interface{})["domain_name"].(string); got != want {
			t.Errorf("domains[%d].domain_name: expected %q, got %q", i, want, got)
		}
	}
}

// TestUnitAlicloudFCCustomDomainsDataSourcePaginationSinglePage verifies the
// termination control: an empty/nil NextToken ends pagination after a single
// request, whether the field is absent (nil) or explicitly an empty string.
func TestUnitAlicloudFCCustomDomainsDataSourcePaginationSinglePage(t *testing.T) {
	t.Setenv("DEBUG", "")

	for _, tc := range []struct {
		name    string
		payload string
	}{
		{
			name:    "absent nextToken is nil",
			payload: `{"customDomains":[{"domainName":"only.example.com","accountId":"123","protocol":"HTTP","apiVersion":"1"}]}`,
		},
		{
			name:    "empty-string nextToken terminates",
			payload: `{"customDomains":[{"domainName":"only.example.com","accountId":"123","protocol":"HTTP","apiVersion":"1"}],"nextToken":""}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := newListCustomDomainsOutput(t, tc.payload)
			var requestTokens []string
			patches := patchFcListCustomDomains(func(input *fcsdk.ListCustomDomainsInput) (*fcsdk.ListCustomDomainsOutput, error) {
				token := ""
				if input != nil && input.NextToken != nil {
					token = *input.NextToken
				}
				requestTokens = append(requestTokens, token)
				return page, nil
			})
			defer patches.Reset()

			d, _ := schema.InternalMap(dataSourceAlicloudFcCustomDomains().Schema).Data(nil, nil)
			meta := &client.AliyunClient{}
			if err := dataSourceAlicloudFcCustomDomainsRead(d, meta); err != nil {
				t.Fatalf("dataSourceAlicloudFcCustomDomainsRead returned unexpected error: %v", err)
			}

			if len(requestTokens) != 1 {
				t.Fatalf("expected a single ListCustomDomains request, got %d (tokens: %v)", len(requestTokens), requestTokens)
			}
			if requestTokens[0] != "" {
				t.Errorf("request[0] NextToken: expected empty token, got %q", requestTokens[0])
			}
			if names := d.Get("names").([]interface{}); len(names) != 1 || names[0].(string) != "only.example.com" {
				t.Fatalf("names: expected [only.example.com], got %v", names)
			}
		})
	}
}

// TestUnitAlicloudFCCustomDomainsDataSourcePaginationGuard verifies that a
// non-terminating NextToken sequence stops at fcCustomDomainsMaxPages with an
// error instead of looping forever or returning a silently partial result.
func TestUnitAlicloudFCCustomDomainsDataSourcePaginationGuard(t *testing.T) {
	t.Setenv("DEBUG", "")

	page := newListCustomDomainsOutput(t, `{"customDomains":[{"domainName":"looping.example.com","accountId":"123","protocol":"HTTP","apiVersion":"1"}],"nextToken":"stuck-token"}`)
	calls := 0
	patches := patchFcListCustomDomains(func(_ *fcsdk.ListCustomDomainsInput) (*fcsdk.ListCustomDomainsOutput, error) {
		calls++
		return page, nil
	})
	defer patches.Reset()

	d, _ := schema.InternalMap(dataSourceAlicloudFcCustomDomains().Schema).Data(nil, nil)
	meta := &client.AliyunClient{}
	err := dataSourceAlicloudFcCustomDomainsRead(d, meta)
	if err == nil {
		t.Fatalf("expected a pagination guard error, got nil")
	}
	if calls != fcCustomDomainsMaxPages {
		t.Errorf("expected %d ListCustomDomains requests before the guard fires, got %d", fcCustomDomainsMaxPages, calls)
	}
	if !strings.Contains(err.Error(), "pagination did not terminate") {
		t.Errorf("expected pagination guard error message, got: %v", err)
	}
	if !strings.Contains(err.Error(), "ListCustomDomains") {
		t.Errorf("expected wrapped ListCustomDomains error message, got: %v", err)
	}
}

// TestUnitAlicloudFCCustomDomainsDataSourcePaginationErrors verifies the error
// and nil-response paths still terminate after a single request without
// panicking or swallowing the wrapped ListCustomDomains error.
func TestUnitAlicloudFCCustomDomainsDataSourcePaginationErrors(t *testing.T) {
	t.Setenv("DEBUG", "")
	meta := &client.AliyunClient{}

	t.Run("nil response terminates", func(t *testing.T) {
		calls := 0
		patches := patchFcListCustomDomains(func(_ *fcsdk.ListCustomDomainsInput) (*fcsdk.ListCustomDomainsOutput, error) {
			calls++
			return nil, nil
		})
		defer patches.Reset()

		d, _ := schema.InternalMap(dataSourceAlicloudFcCustomDomains().Schema).Data(nil, nil)
		if err := dataSourceAlicloudFcCustomDomainsRead(d, meta); err != nil {
			t.Fatalf("dataSourceAlicloudFcCustomDomainsRead returned unexpected error: %v", err)
		}
		if calls != 1 {
			t.Errorf("expected 1 ListCustomDomains request, got %d", calls)
		}
		if domains := d.Get("domains").([]interface{}); len(domains) != 0 {
			t.Errorf("domains: expected empty list, got %d element(s)", len(domains))
		}
	})

	t.Run("ListCustomDomains error is wrapped", func(t *testing.T) {
		calls := 0
		sdkErr := errors.New("ListCustomDomains boom")
		patches := patchFcListCustomDomains(func(_ *fcsdk.ListCustomDomainsInput) (*fcsdk.ListCustomDomainsOutput, error) {
			calls++
			return nil, sdkErr
		})
		defer patches.Reset()

		d, _ := schema.InternalMap(dataSourceAlicloudFcCustomDomains().Schema).Data(nil, nil)
		err := dataSourceAlicloudFcCustomDomainsRead(d, meta)
		if err == nil {
			t.Fatalf("expected an error from ListCustomDomains, got nil")
		}
		if !strings.Contains(err.Error(), "ListCustomDomains boom") {
			t.Errorf("expected wrapped error to contain the SDK error, got: %v", err)
		}
		if !strings.Contains(err.Error(), "Datasource alicloud_fc_custom_domains ListCustomDomains Failed") {
			t.Errorf("expected wrapped DataDefault error message, got: %v", err)
		}
		if calls != 1 {
			t.Errorf("expected 1 ListCustomDomains request, got %d", calls)
		}
	})
}
