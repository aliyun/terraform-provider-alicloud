package sslcertificateservice_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	config "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sslcertificateservice"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The data source only accepts SERVER certificates, so the fixture issues a real server
// certificate through alicloud_ssl_certificates_service_pca_server_certificate instead of the
// CLIENT certificate of the pca_cert resource. The positive cases borrow only the parent CA;
// the CLIENT rejection case borrows an existing CLIENT certificate without managing it.

// testAccSkipServerCertificateDataSourceWithoutResource skips the SERVER positive cases when
// the companion server certificate resource is not registered in this build. The probe asks
// the same muxed provider server the test runs against, and the cases execute when that
// resource is registered.
func testAccSkipServerCertificateDataSourceWithoutResource(t *testing.T) {
	server, err := acctest.ProtoV5ProviderFactories()["alicloud"]()
	if err != nil {
		t.Fatalf("muxing the SDK v2 and framework providers: %s", err)
	}
	resp, err := server.GetProviderSchema(context.Background(), &tfprotov5.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("GetProviderSchema on the muxed provider: %s", err)
	}
	if _, ok := resp.ResourceSchemas["alicloud_ssl_certificates_service_pca_server_certificate"]; !ok {
		t.Skip("resource alicloud_ssl_certificates_service_pca_server_certificate is not registered in this build; run this case with the companion SERVER resource registered")
	}
}

// testAccPcaServerDataSourceClient configures the shared provider when PreCheck runs before
// Terraform has configured it. Discovery uses the same environment-backed client as the test.
func testAccPcaServerDataSourceClient(t *testing.T) *tfclient.AliyunClient {
	t.Helper()
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"region": os.Getenv("ALICLOUD_REGION")})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring the provider for PCA fixture discovery: %v", diagnostics)
		}
	}
	client, ok := acctest.Provider.Meta().(*tfclient.AliyunClient)
	if !ok {
		t.Fatalf("PCA fixture discovery received provider meta of type %T", acctest.Provider.Meta())
	}
	return client
}

func testAccPcaServerDataSourceObjectList(t *testing.T, action, field string, response map[string]interface{}) []map[string]interface{} {
	t.Helper()
	raw, ok := response[field]
	if !ok {
		t.Fatalf("%s returned no %s collection: %v", action, field, response)
	}
	entries, ok := raw.([]interface{})
	if !ok {
		t.Fatalf("%s returned %s of type %T, want a list", action, field, raw)
	}
	objects := make([]map[string]interface{}, 0, len(entries))
	for index, entry := range entries {
		object, ok := entry.(map[string]interface{})
		if !ok {
			t.Fatalf("%s returned %s[%d] of type %T, want an object", action, field, index, entry)
		}
		objects = append(objects, object)
	}
	return objects
}

func testAccPcaServerDataSourcePageCount(t *testing.T, action string, response map[string]interface{}) int {
	t.Helper()
	raw, ok := response["PageCount"]
	if !ok {
		t.Fatalf("%s returned no PageCount: %v", action, response)
	}
	// The RPC decoder can expose integral fields as json.Number, float64, or strings.
	pageCount, err := convert.FormatInt(raw)
	if err != nil {
		t.Fatalf("parsing %s PageCount %v: %s", action, raw, err)
	}
	if pageCount < 0 {
		t.Fatalf("%s returned negative PageCount %d", action, pageCount)
	}
	return pageCount
}

// testAccPcaServerDataSourceSubCAs reads every page instead of assuming the first page
// contains a usable CA. The filters are also checked in the response so a malformed or
// unexpected entry cannot become a fixture accidentally.
func testAccPcaServerDataSourceSubCAs(t *testing.T) []map[string]interface{} {
	t.Helper()
	client := testAccPcaServerDataSourceClient(t)
	var subCAs []map[string]interface{}
	for page := 1; ; page++ {
		response, err := client.RpcPost("cas", "2020-06-30", "DescribeCACertificateList", nil, map[string]interface{}{
			"CurrentPage": page,
			"ShowSize":    100,
		}, true)
		if err != nil {
			t.Fatalf("describing PCA sub CAs on page %d: %s", page, err)
		}
		for _, ca := range testAccPcaServerDataSourceObjectList(t, "DescribeCACertificateList", "CertificateList", response) {
			if ca["CertificateType"] == "SUB_ROOT" && ca["Status"] == "ISSUE" {
				subCAs = append(subCAs, ca)
			}
		}
		if page >= testAccPcaServerDataSourcePageCount(t, "DescribeCACertificateList", response) {
			break
		}
	}
	return subCAs
}

func testAccPcaServerDataSourceAvailableSubCA(t *testing.T) string {
	t.Helper()
	client := testAccPcaServerDataSourceClient(t)
	for _, ca := range testAccPcaServerDataSourceSubCAs(t) {
		identifier, ok := ca["Identifier"].(string)
		if !ok || identifier == "" {
			t.Fatalf("ISSUE SUB_ROOT CA has no usable Identifier: %v", ca)
		}
		response, err := client.RpcPost("cas", "2020-06-30", "DescribeCACertificate", nil, map[string]interface{}{"Identifier": identifier}, true)
		if err != nil {
			t.Fatalf("describing sub CA %s for remaining certificate quota: %s", identifier, err)
		}
		certificate, ok := response["Certificate"].(map[string]interface{})
		if !ok {
			t.Fatalf("DescribeCACertificate for sub CA %s returned no Certificate object", identifier)
		}
		if algorithm, _ := certificate["Algorithm"].(string); algorithm != "RSA" {
			continue
		}
		afterRaw, ok := certificate["AfterDate"]
		if !ok {
			continue
		}
		after, err := convert.FormatInt(afterRaw)
		if err != nil {
			t.Fatalf("parsing AfterDate %v for sub CA %s: %s", afterRaw, identifier, err)
		}
		if int64(after) <= time.Now().Add(30*24*time.Hour).UnixMilli() {
			continue
		}
		rawRemaining, ok := certificate["CertRemainingCount"]
		if !ok {
			continue
		}
		remaining, err := convert.FormatInt(rawRemaining)
		if err != nil {
			t.Fatalf("parsing CertRemainingCount %v for sub CA %s: %s", rawRemaining, identifier, err)
		}
		if remaining > 0 {
			return identifier
		}
	}
	t.Fatal("no ISSUE SUB_ROOT CA with CertRemainingCount greater than zero was found")
	return ""
}

// testAccPcaServerDataSourceClientCertificate borrows an existing CLIENT certificate for
// the rejection case. Neither the CA nor the certificate is managed by Terraform.
func testAccPcaServerDataSourceClientCertificate(t *testing.T) string {
	t.Helper()
	client := testAccPcaServerDataSourceClient(t)
	for _, ca := range testAccPcaServerDataSourceSubCAs(t) {
		parentIdentifier, ok := ca["Identifier"].(string)
		if !ok || parentIdentifier == "" {
			t.Fatalf("ISSUE SUB_ROOT CA has no usable Identifier: %v", ca)
		}
		for page := 1; ; page++ {
			response, err := client.RpcPost("cas", "2020-06-30", "ListCert", nil, map[string]interface{}{
				"ParentIdentifier": parentIdentifier,
				"Type":             "CLIENT",
				"Status":           "ISSUE",
				"CurrentPage":      page,
				"ShowSize":         100,
			}, true)
			if err != nil {
				t.Fatalf("listing CLIENT certificates for sub CA %s on page %d: %s", parentIdentifier, page, err)
			}
			for _, certificate := range testAccPcaServerDataSourceObjectList(t, "ListCert", "List", response) {
				if certificate["CertificateType"] != "CLIENT" || certificate["Status"] != "ISSUE" {
					continue
				}
				identifier, ok := certificate["Identifier"].(string)
				if !ok || identifier == "" {
					t.Fatalf("ISSUE CLIENT certificate under sub CA %s has no usable Identifier: %v", parentIdentifier, certificate)
				}
				return identifier
			}
			if page >= testAccPcaServerDataSourcePageCount(t, "ListCert", response) {
				break
			}
		}
	}
	t.Fatal("no ISSUE CLIENT certificate was found under any ISSUE SUB_ROOT CA")
	return ""
}

func testAccPcaServerDataSourceSetTerraformVariable(t *testing.T, variable, value string) {
	t.Helper()
	name := "TF_VAR_" + variable
	previous, existed := os.LookupEnv(name)
	if err := os.Setenv(name, value); err != nil {
		t.Fatalf("setting %s: %s", name, err)
	}
	t.Cleanup(func() {
		var err error
		if existed {
			err = os.Setenv(name, previous)
		} else {
			err = os.Unsetenv(name)
		}
		if err != nil {
			t.Errorf("restoring %s: %s", name, err)
		}
	})
}

func testAccPcaServerDataSourceSetParentIdentifier(t *testing.T, identifier string) {
	t.Helper()
	testAccPcaServerDataSourceSetTerraformVariable(t, "pca_server_test_parent_identifier", identifier)
}

func TestAccAliCloudSslCertificatesServicePcaServerCertificateDataSource_basic(t *testing.T) {
	resourceId := "alicloud_ssl_certificates_service_pca_server_certificate.default"
	dataSourceId := "data.alicloud_ssl_certificates_service_pca_server_certificate.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccsslservercertds%d", rand)
	var parentIdentifier string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
			testAccSkipServerCertificateDataSourceWithoutResource(t)
			parentIdentifier = testAccPcaServerDataSourceAvailableSubCA(t)
			testAccPcaServerDataSourceSetParentIdentifier(t, parentIdentifier)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudSslCertificatesServicePcaServerCertificateDataSourceConfig(name, "alicloud_ssl_certificates_service_pca_server_certificate"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPtr(resourceId, "parent_identifier", &parentIdentifier),
					resource.TestCheckResourceAttr(resourceId, "common_name", name),
					resource.TestCheckResourceAttrPair(dataSourceId, "identifier", resourceId, "id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "common_name", resourceId, "common_name"),
					resource.TestCheckResourceAttrPair(dataSourceId, "parent_identifier", resourceId, "parent_identifier"),
					resource.TestCheckResourceAttrPair(dataSourceId, "algorithm", resourceId, "algorithm"),
					resource.TestCheckResourceAttrPair(dataSourceId, "status", resourceId, "status"),
					resource.TestCheckResourceAttr(dataSourceId, "status", "ISSUE"),
					resource.TestCheckResourceAttr(dataSourceId, "certificate_status", "good"),
					resource.TestCheckResourceAttrSet(dataSourceId, "certificate"),
					resource.TestCheckResourceAttrSet(dataSourceId, "certificate_chain"),
					resource.TestCheckResourceAttrSet(dataSourceId, "serial_number"),
					resource.TestCheckResourceAttrSet(dataSourceId, "subject_dn"),
					resource.TestCheckResourceAttrSet(dataSourceId, "before_date"),
					resource.TestCheckResourceAttrSet(dataSourceId, "after_date"),
					resource.TestCheckResourceAttrSet(dataSourceId, "sha2"),
					resource.TestCheckResourceAttrSet(dataSourceId, "md5"),
				),
			},
		},
	})
}

func testAccAliCloudSslCertificatesServicePcaServerCertificateDataSourceConfig(name string, dataSourceType string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

variable "pca_server_test_parent_identifier" {
  type = string
}

resource "alicloud_ssl_certificates_service_pca_server_certificate" "default" {
  parent_identifier = var.pca_server_test_parent_identifier
  common_name       = var.name
  algorithm         = "RSA_2048"
  days              = 1
}

data "%s" "default" {
  identifier = alicloud_ssl_certificates_service_pca_server_certificate.default.id
}
`, name, dataSourceType)
}

// A valid identifier that matches no certificate must fail the read with an explicit
// not-found diagnostic instead of an empty or partial state. The certificate store answers
// NotFound for an unknown identifier; the fixture creates nothing, so the case needs no
// private CA order.
func TestAccAliCloudSslCertificatesServicePcaServerCertificateDataSource_notFound(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	missing := fmt.Sprintf("%032x", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf("data \"alicloud_ssl_certificates_service_pca_server_certificate\" \"default\" {\n  identifier = %q\n}\n", missing),
				// The exact not-found diagnostic of this data source, not a loose
				// NotFound match that any transport or SDK error would satisfy.
				// Words are joined with \s+ because the terraform CLI wraps long
				// diagnostics at word boundaries (newline plus indentation), so a
				// single-space pattern can false-fail on real output.
				ExpectError: regexp.MustCompile(`The\s+server\s+certificate\s+[0-9a-f]+\s+does\s+not\s+exist`),
			},
			{
				Config:      fmt.Sprintf("data \"alicloud_cas_server_certificate\" \"default\" {\n  identifier = %q\n}\n", missing),
				ExpectError: regexp.MustCompile(`The\s+server\s+certificate\s+[0-9a-f]+\s+does\s+not\s+exist`),
			},
		},
	})
}

// A borrowed CLIENT certificate read through the SERVER data source must fail with the
// explicit type diagnostic. The fixture is read-only and therefore has no destroy path.
func TestAccAliCloudSslCertificatesServicePcaServerCertificateDataSource_clientTypeRejected(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
			identifier := testAccPcaServerDataSourceClientCertificate(t)
			testAccPcaServerDataSourceSetTerraformVariable(t, "pca_server_test_client_identifier", identifier)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudSslCertificatesServicePcaServerCertificateDataSourceClientConfig(),
				// The exact SERVER-only rejection diagnostic, matching the same phrasing
				// the hermetic Read regression asserts, instead of a bare exit status.
				// Words are joined with \s+ because the terraform CLI wraps long
				// diagnostics at word boundaries (newline plus indentation), so a
				// single-space pattern can false-fail on real output.
				ExpectError: regexp.MustCompile(`not\s+a\s+server\s+certificate:\s+DescribeClientCertificate\s+reports\s+CertificateType\s+"CLIENT",\s+while\s+this\s+data\s+source\s+only\s+reads\s+SERVER\s+certificates`),
			},
		},
	})
}

func testAccAliCloudSslCertificatesServicePcaServerCertificateDataSourceClientConfig() string {
	return `
variable "pca_server_test_client_identifier" {
  type = string
}

data "alicloud_ssl_certificates_service_pca_server_certificate" "default" {
  identifier = var.pca_server_test_client_identifier
}
`
}

func TestUnitAliCloudSslCertificatesServicePcaServerCertificateDataSourceMetadata(t *testing.T) {
	dataSourceCases := []struct {
		name     string
		factory  func() fwdatasource.DataSource
		typeName string
	}{
		{
			name:     "canonical",
			factory:  sslcertificateservice.NewPcaServerCertificateDataSource,
			typeName: "alicloud_ssl_certificates_service_pca_server_certificate",
		},
		{
			name:     "legacy-alias",
			factory:  sslcertificateservice.NewCasServerCertificateDataSource,
			typeName: "alicloud_cas_server_certificate",
		},
	}
	for _, tt := range dataSourceCases {
		t.Run(tt.name, func(t *testing.T) {
			d := tt.factory()
			var metadata fwdatasource.MetadataResponse
			d.Metadata(context.Background(), fwdatasource.MetadataRequest{ProviderTypeName: "alicloud"}, &metadata)
			if metadata.TypeName != tt.typeName {
				t.Fatalf("TypeName = %q, want %q", metadata.TypeName, tt.typeName)
			}
		})
	}
}

func TestUnitAliCloudSslCertificatesServicePcaServerCertificateDataSourceSchema(t *testing.T) {
	d := sslcertificateservice.NewPcaServerCertificateDataSource()
	var resp fwdatasource.SchemaResponse
	d.Schema(context.Background(), fwdatasource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", resp.Diagnostics)
	}

	identifier, ok := resp.Schema.Attributes["identifier"].(dsschema.StringAttribute)
	if !ok {
		t.Fatal("identifier attribute is missing or is not a string attribute")
	}
	if !identifier.Required {
		t.Fatal("identifier must stay Required")
	}

	for _, name := range []string{
		"certificate", "certificate_chain", "certificate_status", "certificate_type",
		"parent_identifier", "common_name", "status", "serial_number", "subject_dn",
		"sans", "algorithm", "key_size", "sign_algorithm", "before_date", "after_date",
		"days", "sha2", "md5", "resource_group_id", "tags",
	} {
		attribute, ok := resp.Schema.Attributes[name]
		if !ok {
			t.Fatalf("attribute %s is missing from the schema", name)
		}
		if !attribute.IsComputed() {
			t.Fatalf("attribute %s must stay Computed", name)
		}
	}
}
