package fc

import (
	"reflect"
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
