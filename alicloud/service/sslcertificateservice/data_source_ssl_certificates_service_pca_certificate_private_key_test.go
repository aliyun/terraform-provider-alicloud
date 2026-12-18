package sslcertificateservice_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sslcertificateservice"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	tfstate "github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The basic case borrows an existing exportable client certificate. Discovery is read-only:
// no CA or certificate is created, updated, or destroyed by the test configuration.
func TestAccAliCloudSslCertificatesServicePcaCertificatePrivateKeyDataSource_basic(t *testing.T) {
	privateKeyDataSourceId := "data.alicloud_ssl_certificates_service_pca_certificate_private_key.default"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)

			ctx := context.Background()
			fixtureProvider := sdkv2.Provider()
			raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{
				"region": os.Getenv("ALICLOUD_REGION"),
			})
			if diagnostics := fixtureProvider.Configure(ctx, raw); diagnostics.HasError() {
				t.Fatalf("configuring the provider to discover an exportable client certificate: %v", diagnostics)
			}
			client, ok := fixtureProvider.Meta().(*tfclient.AliyunClient)
			if !ok || client == nil {
				t.Fatal("configuring the provider to discover an exportable client certificate returned no Alibaba Cloud client")
			}
			identifiers, err := testAccPcaPrivateKeyExportableClientIdentifiers(ctx, client)
			if err != nil {
				t.Fatalf("discovering an exportable client certificate: %v", err)
			}
			if len(identifiers) == 0 {
				t.Fatal("no existing ISSUE CLIENT certificate with KeyExportable=true was found under any subordinate CA")
			}
			identifier := identifiers[0]

			const identifierEnv = "TF_VAR_certificate_identifier"
			previousIdentifier, identifierWasSet := os.LookupEnv(identifierEnv)
			t.Cleanup(func() {
				var err error
				if identifierWasSet {
					err = os.Setenv(identifierEnv, previousIdentifier)
				} else {
					err = os.Unsetenv(identifierEnv)
				}
				if err != nil {
					t.Errorf("restoring %s: %v", identifierEnv, err)
				}
			})
			if err := os.Setenv(identifierEnv, identifier); err != nil {
				t.Fatalf("setting %s: %v", identifierEnv, err)
			}
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudSslCertificatesServicePcaCertificatePrivateKeyDataSourceConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(privateKeyDataSourceId, "identifier"),
					resource.TestCheckResourceAttrSet(privateKeyDataSourceId, "encrypted_data"),
					resource.TestMatchResourceAttr(privateKeyDataSourceId, "encrypted_data", regexp.MustCompile(`-----BEGIN ENCRYPTED PRIVATE KEY-----`)),
					resource.TestCheckResourceAttrPair(privateKeyDataSourceId, "id", privateKeyDataSourceId, "identifier"),
				),
			},
		},
	})
}

func testAccPcaPrivateKeyExportableClientIdentifiers(ctx context.Context, client *tfclient.AliyunClient) ([]string, error) {
	const showSize = 50
	identifiers := []string{}
	for caPage := 1; ; caPage++ {
		caResponse, err := client.RpcPostWithContext(ctx, "cas", "2020-06-30", "DescribeCACertificateList", nil, map[string]interface{}{
			"CurrentPage": caPage,
			"ShowSize":    showSize,
		})
		if err != nil {
			return nil, fmt.Errorf("DescribeCACertificateList page %d: %w", caPage, err)
		}
		caList, err := testAccPcaPrivateKeyObjectList(caResponse, "CertificateList")
		if err != nil {
			return nil, fmt.Errorf("DescribeCACertificateList page %d: %w", caPage, err)
		}
		for _, ca := range caList {
			if fmt.Sprint(ca["CertificateType"]) != "SUB_ROOT" {
				continue
			}
			parentIdentifier, _ := ca["Identifier"].(string)
			if parentIdentifier == "" {
				continue
			}
			for certPage := 1; ; certPage++ {
				certResponse, err := client.RpcPostWithContext(ctx, "cas", "2020-06-30", "ListCert", nil, map[string]interface{}{
					"ParentIdentifier": parentIdentifier,
					"Status":           "ISSUE",
					"Type":             "CLIENT",
					"CurrentPage":      certPage,
					"ShowSize":         showSize,
				})
				if err != nil {
					return nil, fmt.Errorf("ListCert page %d for CA %s: %w", certPage, parentIdentifier, err)
				}
				certList, err := testAccPcaPrivateKeyObjectList(certResponse, "List")
				if err != nil {
					return nil, fmt.Errorf("ListCert page %d for CA %s: %w", certPage, parentIdentifier, err)
				}
				for _, certificate := range certList {
					keyExportable, _ := certificate["KeyExportable"].(bool)
					identifier, _ := certificate["Identifier"].(string)
					if fmt.Sprint(certificate["Status"]) == "ISSUE" && strings.EqualFold(fmt.Sprint(certificate["CertificateType"]), "CLIENT") && keyExportable && identifier != "" {
						identifiers = append(identifiers, identifier)
					}
				}
				pageCount, err := testAccPcaPrivateKeyPageCount(certResponse)
				if err != nil {
					return nil, fmt.Errorf("ListCert page %d for CA %s: %w", certPage, parentIdentifier, err)
				}
				if certPage >= pageCount {
					break
				}
			}
		}
		pageCount, err := testAccPcaPrivateKeyPageCount(caResponse)
		if err != nil {
			return nil, fmt.Errorf("DescribeCACertificateList page %d: %w", caPage, err)
		}
		if caPage >= pageCount {
			break
		}
	}
	return identifiers, nil
}

// testAccPcaPrivateKeyCertificateResourceGroupId reads the resource group a certificate
// belongs to, so the resource_group_id case can pass the certificate's real group to the
// export call. The read uses the same DescribeClientCertificate action as the provider.
func testAccPcaPrivateKeyCertificateResourceGroupId(ctx context.Context, client *tfclient.AliyunClient, identifier string) (string, error) {
	response, err := client.RpcPostWithContext(ctx, "cas", "2020-06-30", "DescribeClientCertificate", nil, map[string]interface{}{
		"Identifier": identifier,
	})
	if err != nil {
		return "", fmt.Errorf("DescribeClientCertificate %s: %w", identifier, err)
	}
	certificate, _ := response["Certificate"].(map[string]interface{})
	if certificate == nil {
		return "", fmt.Errorf("DescribeClientCertificate %s: the response carries no Certificate object", identifier)
	}
	resourceGroupId, _ := certificate["ResourceGroupId"].(string)
	return resourceGroupId, nil
}

func testAccPcaPrivateKeyObjectList(response map[string]interface{}, field string) ([]map[string]interface{}, error) {
	value, ok := response[field]
	if !ok {
		return nil, fmt.Errorf("response field %s is missing", field)
	}
	if value == nil {
		return nil, nil
	}
	items, ok := value.([]interface{})
	if !ok {
		return nil, fmt.Errorf("response field %s has type %T, want a list", field, value)
	}
	objects := make([]map[string]interface{}, 0, len(items))
	for i, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("response field %s item %d has type %T, want an object", field, i, item)
		}
		objects = append(objects, object)
	}
	return objects, nil
}

func testAccPcaPrivateKeyPageCount(response map[string]interface{}) (int, error) {
	value, ok := response["PageCount"]
	if !ok {
		return 0, fmt.Errorf("response field PageCount is missing")
	}
	pageCount, err := strconv.Atoi(fmt.Sprint(value))
	if err != nil || pageCount < 0 {
		return 0, fmt.Errorf("response field PageCount has invalid value %q", fmt.Sprint(value))
	}
	return pageCount, nil
}

func testAccAliCloudSslCertificatesServicePcaCertificatePrivateKeyDataSourceConfig() string {
	return `
variable "certificate_identifier" {
  type = string
}

data "alicloud_ssl_certificates_service_pca_certificate_private_key" "default" {
  identifier     = var.certificate_identifier
  encrypted_code = "tfaccPass1"
}
`
}

// The resource_group_id case passes the certificate's real, non-empty resource group through
// the DescribeCertificatePrivateKey request, the only path that exercises the optional argument.
// Like the basic case it borrows an existing exportable client certificate read-only: creating
// one in a non-default resource group needs a private CA order, which the test account cannot
// place. When no borrowable certificate belongs to a non-default group the case skips with that
// reason instead of fabricating coverage; the skip is visible in the remote run log.
func TestAccAliCloudSslCertificatesServicePcaCertificatePrivateKeyDataSource_resourceGroupId(t *testing.T) {
	privateKeyDataSourceId := "data.alicloud_ssl_certificates_service_pca_certificate_private_key.default"
	var certificateResourceGroupId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)

			ctx := context.Background()
			fixtureProvider := sdkv2.Provider()
			raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{
				"region": os.Getenv("ALICLOUD_REGION"),
			})
			if diagnostics := fixtureProvider.Configure(ctx, raw); diagnostics.HasError() {
				t.Fatalf("configuring the provider to discover an exportable client certificate: %v", diagnostics)
			}
			client, ok := fixtureProvider.Meta().(*tfclient.AliyunClient)
			if !ok || client == nil {
				t.Fatal("configuring the provider to discover an exportable client certificate returned no Alibaba Cloud client")
			}
			identifiers, err := testAccPcaPrivateKeyExportableClientIdentifiers(ctx, client)
			if err != nil {
				t.Fatalf("discovering an exportable client certificate: %v", err)
			}

			// Probe the borrowed certificates for one that belongs to a non-default resource
			// group. The bound keeps the discovery within a bounded number of reads.
			const probeLimit = 20
			probed := 0
			identifier := ""
			for _, candidate := range identifiers {
				if probed >= probeLimit {
					break
				}
				probed++
				resourceGroupId, err := testAccPcaPrivateKeyCertificateResourceGroupId(ctx, client, candidate)
				if err != nil {
					t.Fatalf("reading the resource group of certificate %s: %v", candidate, err)
				}
				if resourceGroupId != "" {
					identifier = candidate
					certificateResourceGroupId = resourceGroupId
					break
				}
			}
			if identifier == "" {
				t.Skipf("none of the %d probed exportable client certificates belongs to a non-default resource group, and issuing a new certificate in one requires a private CA order the test account cannot place", probed)
			}

			const identifierEnv = "TF_VAR_certificate_identifier"
			previousIdentifier, identifierWasSet := os.LookupEnv(identifierEnv)
			t.Cleanup(func() {
				var err error
				if identifierWasSet {
					err = os.Setenv(identifierEnv, previousIdentifier)
				} else {
					err = os.Unsetenv(identifierEnv)
				}
				if err != nil {
					t.Errorf("restoring %s: %v", identifierEnv, err)
				}
			})
			if err := os.Setenv(identifierEnv, identifier); err != nil {
				t.Fatalf("setting %s: %v", identifierEnv, err)
			}

			const resourceGroupEnv = "TF_VAR_resource_group_id"
			previousResourceGroup, resourceGroupWasSet := os.LookupEnv(resourceGroupEnv)
			t.Cleanup(func() {
				var err error
				if resourceGroupWasSet {
					err = os.Setenv(resourceGroupEnv, previousResourceGroup)
				} else {
					err = os.Unsetenv(resourceGroupEnv)
				}
				if err != nil {
					t.Errorf("restoring %s: %v", resourceGroupEnv, err)
				}
			})
			if err := os.Setenv(resourceGroupEnv, certificateResourceGroupId); err != nil {
				t.Fatalf("setting %s: %v", resourceGroupEnv, err)
			}
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudSslCertificatesServicePcaCertificatePrivateKeyDataSourceResourceGroupConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(privateKeyDataSourceId, "identifier"),
					resource.TestCheckResourceAttrSet(privateKeyDataSourceId, "encrypted_data"),
					resource.TestMatchResourceAttr(privateKeyDataSourceId, "encrypted_data", regexp.MustCompile(`-----BEGIN ENCRYPTED PRIVATE KEY-----`)),
					resource.TestCheckResourceAttrPair(privateKeyDataSourceId, "id", privateKeyDataSourceId, "identifier"),
					// Read the expected value when the check runs: PreCheck discovers the
					// certificate's resource group after this TestCase literal is built, so
					// passing certificateResourceGroupId directly would capture its empty
					// construction-time value instead.
					func(state *tfstate.State) error {
						return resource.TestCheckResourceAttr(privateKeyDataSourceId, "resource_group_id", certificateResourceGroupId)(state)
					},
				),
			},
		},
	})
}

func testAccAliCloudSslCertificatesServicePcaCertificatePrivateKeyDataSourceResourceGroupConfig() string {
	return `
variable "certificate_identifier" {
  type = string
}

variable "resource_group_id" {
  type = string
}

data "alicloud_ssl_certificates_service_pca_certificate_private_key" "default" {
  identifier        = var.certificate_identifier
  encrypted_code    = "tfaccPass1"
  resource_group_id = var.resource_group_id
}
`
}

// A valid identifier that matches no certificate must fail the read with an explicit
// not-found diagnostic instead of an empty or partial state. The fixture creates nothing,
// so the case needs no private CA order; the password is the documented example value.
func TestAccAliCloudSslCertificatesServicePcaCertificatePrivateKeyDataSource_notFound(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	missing := fmt.Sprintf("%032x", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
data "alicloud_ssl_certificates_service_pca_certificate_private_key" "default" {
  identifier     = %q
  encrypted_code = "!Demo@WS3ed"
}
`, missing),
				ExpectError: regexp.MustCompile(`(?s)(does not exist|NotFound|not exist)`),
			},
		},
	})
}

// The password validator must accept every value the service documents, the official
// `!Demo@WS3ed` example included, and enforce the 32-byte bound the API sets. The table
// drives the validators attached to the schema attribute, so a change of the attribute
// wiring fails here as well. Every failing case additionally asserts that no error
// diagnostic quotes the value: encrypted_code is a password, and a validator that echoes
// it (as stringvalidator.RegexMatches does) would leak it into plan output and CI logs
// even though the attribute is Sensitive.
func TestUnitAliCloudSslCertificatesServicePcaCertificatePrivateKeyEncryptedCodeValidator(t *testing.T) {
	d := sslcertificateservice.NewPcaCertificatePrivateKeyDataSource()
	var resp fwdatasource.SchemaResponse
	d.Schema(context.Background(), fwdatasource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", resp.Diagnostics)
	}
	attribute, ok := resp.Schema.Attributes["encrypted_code"].(dsschema.StringAttribute)
	if !ok {
		t.Fatal("encrypted_code attribute is missing or is not a string attribute")
	}
	if len(attribute.Validators) == 0 {
		t.Fatal("encrypted_code carries no validators")
	}

	cases := []struct {
		name      string
		value     string
		wantError bool
	}{
		{name: "official-example", value: "!Demo@WS3ed"},
		{name: "documented-specials", value: ",.+-_#Aa0"},
		{name: "min-1-byte", value: "a"},
		{name: "max-32-bytes", value: strings.Repeat("a", 32)},
		{name: "printable-ascii-bound", value: "!~"},
		{name: "over-32-bytes", value: strings.Repeat("a", 33), wantError: true},
		{name: "empty", value: "", wantError: true},
		{name: "space-inside", value: "abc defG1", wantError: true},
		{name: "leading-space", value: " abcdefG1", wantError: true},
		{name: "trailing-space", value: "abcdefG1 ", wantError: true},
		{name: "trailing-newline", value: "abcdefG1\n", wantError: true},
		{name: "trailing-carriage-return", value: "abcdefG1\r", wantError: true},
		{name: "embedded-tab", value: "abc\tdefG1", wantError: true},
		{name: "space-only", value: "   ", wantError: true},
		{name: "newline-only", value: "\n", wantError: true},
		{name: "non-ascii", value: "密码Passw0rd", wantError: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			hasError := false
			for _, attributeValidator := range attribute.Validators {
				var validatorResp validator.StringResponse
				attributeValidator.ValidateString(context.Background(), validator.StringRequest{
					Path:        path.Root("encrypted_code"),
					ConfigValue: types.StringValue(tt.value),
				}, &validatorResp)
				hasError = hasError || validatorResp.Diagnostics.HasError()
				for _, diagnostic := range validatorResp.Diagnostics {
					// An empty value satisfies strings.Contains(text, "") trivially, so
					// the echo assertions speak for non-empty values only; the empty
					// input is covered by the LengthBetween diagnostic and hasError.
					if tt.value == "" {
						continue
					}
					if summary := diagnostic.Summary(); strings.Contains(summary, tt.value) {
						t.Errorf("error summary quotes the encrypted_code value: %q", summary)
					}
					if detail := diagnostic.Detail(); strings.Contains(detail, tt.value) {
						t.Errorf("error detail quotes the encrypted_code value: %q", detail)
					}
				}
			}
			if hasError != tt.wantError {
				t.Fatalf("validation error = %v, want %v for %q", hasError, tt.wantError, tt.value)
			}
		})
	}
}

func TestUnitAliCloudSslCertificatesServicePcaCertificatePrivateKeyMetadata(t *testing.T) {
	d := sslcertificateservice.NewPcaCertificatePrivateKeyDataSource()
	var metadata fwdatasource.MetadataResponse
	d.Metadata(context.Background(), fwdatasource.MetadataRequest{ProviderTypeName: "alicloud"}, &metadata)
	if metadata.TypeName != "alicloud_ssl_certificates_service_pca_certificate_private_key" {
		t.Fatalf("TypeName = %q, want %q", metadata.TypeName, "alicloud_ssl_certificates_service_pca_certificate_private_key")
	}
}

func TestUnitAliCloudSslCertificatesServicePcaCertificatePrivateKeySchema(t *testing.T) {
	d := sslcertificateservice.NewPcaCertificatePrivateKeyDataSource()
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

	encryptedCode, ok := resp.Schema.Attributes["encrypted_code"].(dsschema.StringAttribute)
	if !ok {
		t.Fatal("encrypted_code attribute is missing or is not a string attribute")
	}
	if !encryptedCode.Required || !encryptedCode.Sensitive {
		t.Fatalf("encrypted_code must stay Required and Sensitive, got Required=%v Sensitive=%v", encryptedCode.Required, encryptedCode.Sensitive)
	}

	resourceGroupId, ok := resp.Schema.Attributes["resource_group_id"].(dsschema.StringAttribute)
	if !ok {
		t.Fatal("resource_group_id attribute is missing or is not a string attribute")
	}
	if !resourceGroupId.Optional || resourceGroupId.Required {
		t.Fatalf("resource_group_id must stay Optional, got Optional=%v Required=%v", resourceGroupId.Optional, resourceGroupId.Required)
	}

	encryptedData, ok := resp.Schema.Attributes["encrypted_data"].(dsschema.StringAttribute)
	if !ok {
		t.Fatal("encrypted_data attribute is missing or is not a string attribute")
	}
	if !encryptedData.Computed || !encryptedData.Sensitive {
		t.Fatalf("encrypted_data must stay Computed and Sensitive, got Computed=%v Sensitive=%v", encryptedData.Computed, encryptedData.Sensitive)
	}
}
