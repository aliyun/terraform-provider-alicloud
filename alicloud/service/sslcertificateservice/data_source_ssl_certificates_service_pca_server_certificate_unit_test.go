package sslcertificateservice

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestUnitPcaServerCertificateDataSourceState pins the response-to-state mapping of the
// server certificate data source: the field names the API answers with
// (X509Certificate, CertChain, FullAlgorithm, SubjectDN, ...) and the null
// semantics of the missing ones are only observable against a real private CA
// otherwise, so the mapping is asserted deterministically here.
func TestUnitPcaServerCertificateDataSourceState(t *testing.T) {
	complete := map[string]interface{}{
		"Identifier":        "1fd0d1fd-9f7a-5fdf-9d34-3b6f1c2f9a01",
		"ParentIdentifier":  "1c4f3e83-8f5f-4b0a-a9a0-0e4f6e1f2c3c",
		"CommonName":        "example.com",
		"Status":            "ISSUE",
		"CertificateStatus": "good",
		"SerialNumber":      "12345678",
		"X509Certificate":   "-----BEGIN CERTIFICATE-----server-----END CERTIFICATE-----",
		"CertChain":         "-----BEGIN CERTIFICATE-----chain-----END CERTIFICATE-----",
		"SubjectDN":         "CN=example.com",
		// The API documents `sans` as a JSON array string; the SDK decoding may
		// hand back the composite instead, which the mapping re-serializes.
		"Sans":             []interface{}{"a.example.com", "b.example.com"},
		"FullAlgorithm":    "RSA_2048",
		"KeySize":          json.Number("2048"),
		"SignAlgorithm":    "SHA256WITHRSA",
		"BeforeDate":       json.Number("1700000000000"),
		"AfterDate":        1731536000000,
		"Days":             365,
		"CertificateType":  "SERVER",
		"Organization":     "Alibaba",
		"OrganizationUnit": "Terraform",
		"CountryCode":      "CN",
		"State":            "Zhejiang",
		"Locality":         "Hangzhou",
		"Sha2":             "sha2-fingerprint",
		"Md5":              "md5-fingerprint",
		"CustomIdentifier": "custom-1",
		"ResourceGroupId":  "rg-acfmz2v2b4",
		"Tags": []interface{}{
			map[string]interface{}{"Key": "team", "Value": "cas"},
			// RPC responses omit empty string fields, so a tag created with an
			// empty value arrives with a null entry.
			map[string]interface{}{"Key": "note", "Value": nil},
		},
	}
	state, diags := pcaServerCertificateDataSourceState(complete, "1fd0d1fd-9f7a-5fdf-9d34-3b6f1c2f9a01")
	if diags.HasError() {
		t.Fatalf("expected no diagnostics for a well-formed response, got %v", diags)
	}
	assertString(t, "id", state.Id, "1fd0d1fd-9f7a-5fdf-9d34-3b6f1c2f9a01")
	assertString(t, "identifier", state.Identifier, "1fd0d1fd-9f7a-5fdf-9d34-3b6f1c2f9a01")
	assertString(t, "parent_identifier", state.ParentIdentifier, "1c4f3e83-8f5f-4b0a-a9a0-0e4f6e1f2c3c")
	assertString(t, "common_name", state.CommonName, "example.com")
	assertString(t, "status", state.Status, "ISSUE")
	assertString(t, "certificate_status", state.CertificateStatus, "good")
	assertString(t, "serial_number", state.SerialNumber, "12345678")
	assertString(t, "certificate", state.Certificate, "-----BEGIN CERTIFICATE-----server-----END CERTIFICATE-----")
	assertString(t, "certificate_chain", state.CertificateChain, "-----BEGIN CERTIFICATE-----chain-----END CERTIFICATE-----")
	assertString(t, "subject_dn", state.SubjectDn, "CN=example.com")
	assertString(t, "sans", state.Sans, `["a.example.com","b.example.com"]`)
	assertString(t, "algorithm", state.Algorithm, "RSA_2048")
	assertString(t, "sign_algorithm", state.SignAlgorithm, "SHA256WITHRSA")
	assertString(t, "certificate_type", state.CertificateType, "SERVER")
	assertString(t, "organization", state.Organization, "Alibaba")
	assertString(t, "organization_unit", state.OrganizationUnit, "Terraform")
	assertString(t, "country_code", state.CountryCode, "CN")
	assertString(t, "state", state.State, "Zhejiang")
	assertString(t, "locality", state.Locality, "Hangzhou")
	assertString(t, "sha2", state.Sha2, "sha2-fingerprint")
	assertString(t, "md5", state.Md5, "md5-fingerprint")
	assertString(t, "custom_identifier", state.CustomIdentifier, "custom-1")
	assertString(t, "resource_group_id", state.ResourceGroupId, "rg-acfmz2v2b4")
	assertInt64(t, "key_size", state.KeySize, 2048)
	assertInt64(t, "before_date", state.BeforeDate, 1700000000000)
	assertInt64(t, "after_date", state.AfterDate, 1731536000000)
	assertInt64(t, "days", state.Days, 365)
	if state.Tags.IsUnknown() || state.Tags.IsNull() {
		t.Fatalf("expected known tags for a tagged certificate, got %v", state.Tags)
	}
	tagTeam, ok := state.Tags.Elements()["team"]
	if !ok {
		t.Fatalf("expected the team tag to survive the mapping, got %v", state.Tags)
	}
	assertString(t, "tags.team", tagTeam.(types.String), "cas")
	tagNote, ok := state.Tags.Elements()["note"]
	if !ok {
		t.Fatalf("expected the null-valued note tag to survive the mapping, got %v", state.Tags)
	}
	assertString(t, "tags.note", tagNote.(types.String), "")

	sparse := map[string]interface{}{
		"CommonName":      "example.com",
		"Status":          "ISSUE",
		"X509Certificate": "-----BEGIN CERTIFICATE-----server-----END CERTIFICATE-----",
		"FullAlgorithm":   "RSA_2048",
	}
	state, diags = pcaServerCertificateDataSourceState(sparse, "sparse-id")
	if diags.HasError() {
		t.Fatalf("expected no diagnostics for a sparse response, got %v", diags)
	}
	assertString(t, "id", state.Id, "sparse-id")
	assertString(t, "common_name", state.CommonName, "example.com")
	assertString(t, "status", state.Status, "ISSUE")
	assertString(t, "algorithm", state.Algorithm, "RSA_2048")
	if !state.Sans.IsNull() {
		t.Errorf("expected sans to stay null when the API omits it, got %v", state.Sans)
	}
	if !state.KeySize.IsNull() {
		t.Errorf("expected key_size to stay null when the API omits it, got %v", state.KeySize)
	}
	if !state.CertificateChain.IsNull() {
		t.Errorf("expected certificate_chain to stay null when the API omits it, got %v", state.CertificateChain)
	}
	if !state.Tags.IsNull() {
		t.Errorf("expected tags to stay null for an untagged certificate, got %v", state.Tags)
	}
}

func assertString(t *testing.T, name string, got types.String, want string) {
	t.Helper()
	if got.IsUnknown() || got.IsNull() || got.ValueString() != want {
		t.Errorf("%s: want %q, got %v", name, want, got)
	}
}

func assertInt64(t *testing.T, name string, got types.Int64, want int64) {
	t.Helper()
	if got.IsUnknown() || got.IsNull() || got.ValueInt64() != want {
		t.Errorf("%s: want %d, got %v", name, want, got)
	}
}

type pcaServerCertificateStatusFixture struct {
	name       string
	httpStatus int
	response   interface{}
	wantStatus string
	wantError  string
}

func pcaServerCertificateStatusFixtures() []pcaServerCertificateStatusFixture {
	// The status entries below use the fields of the real DescribeClientCertificateStatus
	// contract — SerialNumber, Status, RevokeTime — and the entry of the requested certificate
	// is selected by matching the SerialNumber the main DescribeClientCertificate answer
	// carries (pcaServerCertificateStatusSerial in the stub below).
	return []pcaServerCertificateStatusFixture{
		{
			// The contract classifies the status query's NotFound as locate_desc absence
			// of the certificate itself: with the main describe answered, the read must
			// fail as "does not exist" instead of silently omitting the status.
			name:       "not found means the certificate is gone",
			httpStatus: http.StatusNotFound,
			response:   map[string]interface{}{"Code": "NotFound", "Message": "status record does not exist"},
			wantError:  "does not exist",
		},
		{
			name:       "terminal non-not-found error",
			httpStatus: http.StatusForbidden,
			response:   map[string]interface{}{"Code": "Forbidden.RAM", "Message": "status read denied"},
			wantError:  "Forbidden.RAM",
		},
		{
			// A 404 whose body carries another NotFound-suffixed code is a real
			// failure, not absence: only the exact NotFound code means the status
			// record is absent.
			name:       "other not-found code on 404 is not absence",
			httpStatus: http.StatusNotFound,
			response:   map[string]interface{}{"Code": "InvalidAccessKeyId.NotFound", "Message": "access key not found"},
			wantError:  "InvalidAccessKeyId.NotFound",
		},
		{
			// Out-of-order multi-entry answer: the matching entry is listed last, so
			// positional selection would report the first, revoked, entry.
			name:       "selects the entry of the requested serial number out of order",
			httpStatus: http.StatusOK,
			response: map[string]interface{}{
				"CertificateStatus": []interface{}{
					map[string]interface{}{"SerialNumber": "0a1b2c3d", "Status": "revoked", "RevokeTime": 1700000000000},
					map[string]interface{}{"SerialNumber": "1e2f3a4b", "Status": "revoked", "RevokeTime": 1700000000000},
					map[string]interface{}{"SerialNumber": pcaServerCertificateStatusSerial, "Status": "good"},
				},
			},
			wantStatus: "good",
		},
		{
			// A single entry of another serial number must not be selected.
			name:       "single mismatched serial number",
			httpStatus: http.StatusOK,
			response: map[string]interface{}{
				"CertificateStatus": []interface{}{
					map[string]interface{}{"SerialNumber": "0a1b2c3d", "Status": "revoked", "RevokeTime": 1700000000000},
				},
			},
			wantError: "no entry of the certificate",
		},
		{
			// Entries without a SerialNumber are not the requested certificate either;
			// the pre-contract Identifier form is one such entry and must not match.
			name:       "entry without a serial number does not match",
			httpStatus: http.StatusOK,
			response: map[string]interface{}{
				"CertificateStatus": []interface{}{
					map[string]interface{}{"Identifier": "pca-server-status-id", "Status": "revoked"},
				},
			},
			wantError: "no entry of the certificate",
		},
		{
			name:       "malformed success payload",
			httpStatus: http.StatusOK,
			response: map[string]interface{}{
				"CertificateStatus": []interface{}{map[string]interface{}{"SerialNumber": pcaServerCertificateStatusSerial, "Status": 42}},
			},
			wantError: "CertificateStatus entry carries no Status string",
		},
		{
			name:       "empty status string is malformed",
			httpStatus: http.StatusOK,
			response: map[string]interface{}{
				"CertificateStatus": []interface{}{map[string]interface{}{"SerialNumber": pcaServerCertificateStatusSerial, "Status": ""}},
			},
			wantError: "empty Status",
		},
		{
			// The contract requires the status rows to be non-empty once the certificate
			// exists, so an empty list is the same stale-answer signal as NotFound: the
			// read fails as "does not exist" rather than silently dropping the status.
			name:       "empty entry list means the certificate is gone",
			httpStatus: http.StatusOK,
			response:   map[string]interface{}{"CertificateStatus": []interface{}{}},
			wantError:  "does not exist",
		},
		{
			name:       "single-object answer with the matching serial number",
			httpStatus: http.StatusOK,
			response: map[string]interface{}{
				"CertificateStatus": map[string]interface{}{"SerialNumber": pcaServerCertificateStatusSerial, "Status": "good"},
			},
			wantStatus: "good",
		},
		{
			name:       "good",
			httpStatus: http.StatusOK,
			response: map[string]interface{}{
				"CertificateStatus": []interface{}{map[string]interface{}{"SerialNumber": pcaServerCertificateStatusSerial, "Status": "good"}},
			},
			wantStatus: "good",
		},
		{
			name:       "revoked",
			httpStatus: http.StatusOK,
			response: map[string]interface{}{
				"CertificateStatus": []interface{}{map[string]interface{}{"SerialNumber": pcaServerCertificateStatusSerial, "Status": "revoked", "RevokeTime": 1700000000000}},
			},
			wantStatus: "revoked",
		},
		{
			name:       "unknown",
			httpStatus: http.StatusOK,
			response: map[string]interface{}{
				"CertificateStatus": []interface{}{map[string]interface{}{"SerialNumber": pcaServerCertificateStatusSerial, "Status": "unknown"}},
			},
			wantStatus: "unknown",
		},
	}
}

// pcaServerCertificateStatusSerial is the serial number the stub DescribeClientCertificate
// answer carries; the status fixtures select the entry of this serial number.
const pcaServerCertificateStatusSerial = "1a2b3c4d5e6f"

func pcaServerCertificateStatusTestClient(t *testing.T, fixture pcaServerCertificateStatusFixture, certificateType string) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		if got := r.Form.Get("Identifier"); got != "pca-server-status-id" {
			t.Errorf("Identifier = %q, want pca-server-status-id", got)
		}
		w.Header().Set("Content-Type", "application/json")
		switch action := r.Form.Get("Action"); action {
		case "DescribeClientCertificate":
			if certificateType == "" {
				t.Error("status helper unexpectedly called DescribeClientCertificate")
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
				return
			}
			certificate := map[string]interface{}{
				"CommonName": "status-test.example",
			}
			// The sentinel "!absent" answers a certificate without CertificateType
			// to pin the malformed-answer diagnostic of Read; "!noserial" answers a
			// SERVER certificate without SerialNumber to pin the correlation-key
			// diagnostic of Read.
			if certificateType == "!absent" {
				// no CertificateType, no SerialNumber
			} else if certificateType == "!noserial" {
				certificate["CertificateType"] = "SERVER"
			} else {
				certificate["CertificateType"] = certificateType
				certificate["SerialNumber"] = pcaServerCertificateStatusSerial
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Certificate": certificate,
			})
		case "DescribeClientCertificateStatus":
			w.WriteHeader(fixture.httpStatus)
			_ = json.NewEncoder(w).Encode(fixture.response)
		default:
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	client, err := tfclient.NewClient(&tfconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cas", endpoint)
	return client
}

func pcaServerCertificateReadForStatusTest(t *testing.T, client *tfclient.AliyunClient) (*datasource.ReadResponse, *pcaServerCertificateDataSourceModel) {
	t.Helper()
	ctx := context.Background()
	d := NewPcaServerCertificateDataSource()
	configurable, ok := d.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement DataSourceWithConfigure", d)
	}
	var configureResp datasource.ConfigureResponse
	configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring data source: %v", configureResp.Diagnostics)
	}
	var schemaResp datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building data source schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("data source schema type is %T", schemaResp.Schema.Type().TerraformType(ctx))
	}
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	values["identifier"] = tftypes.NewValue(tftypes.String, "pca-server-status-id")
	config := tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)}
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
	d.Read(ctx, datasource.ReadRequest{Config: config}, resp)
	if resp.Diagnostics.HasError() {
		return resp, nil
	}
	var state pcaServerCertificateDataSourceModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("decoding state: %v", diags)
	}
	return resp, &state
}

func TestUnitPcaServerCertificateDataSourceReadStatusHandling(t *testing.T) {
	for _, fixture := range pcaServerCertificateStatusFixtures() {
		t.Run(fixture.name, func(t *testing.T) {
			client := pcaServerCertificateStatusTestClient(t, fixture, "SERVER")
			resp, state := pcaServerCertificateReadForStatusTest(t, client)
			if fixture.wantError != "" {
				if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), fixture.wantError) {
					t.Fatalf("Read diagnostics = %v, want an error containing %q", resp.Diagnostics, fixture.wantError)
				}
				return
			}
			if len(resp.Diagnostics) != 0 {
				t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
			}
			if state == nil {
				t.Fatal("successful Read returned no state")
			}
			assertString(t, "id", state.Id, "pca-server-status-id")
			assertString(t, "certificate_type", state.CertificateType, "SERVER")
			if fixture.wantStatus == "" {
				if !state.CertificateStatus.IsNull() {
					t.Fatalf("certificate_status = %v, want null for an absent status", state.CertificateStatus)
				}
			} else {
				assertString(t, "certificate_status", state.CertificateStatus, fixture.wantStatus)
			}
		})
	}
}

func TestUnitPcaServerCertificateDataSourceRejectsClientCertificate(t *testing.T) {
	fixture := pcaServerCertificateStatusFixtures()[0]
	client := pcaServerCertificateStatusTestClient(t, fixture, "CLIENT")
	resp, _ := pcaServerCertificateReadForStatusTest(t, client)
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), `not a server certificate: DescribeClientCertificate reports CertificateType "CLIENT", while this data source only reads SERVER certificates`) {
		t.Fatalf("Read diagnostics = %v, want the exact SERVER-only rejection", resp.Diagnostics)
	}
}

func TestUnitPcaServerCertificateDataSourceRevocationStatus(t *testing.T) {
	for _, fixture := range pcaServerCertificateStatusFixtures() {
		t.Run(fixture.name, func(t *testing.T) {
			client := pcaServerCertificateStatusTestClient(t, fixture, "")
			status, err := pcaServerCertificateDataSourceRevocationStatus(context.Background(), client, "pca-server-status-id", pcaServerCertificateStatusSerial)
			if fixture.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), fixture.wantError) {
					t.Fatalf("status error = %v, want an error containing %q", err, fixture.wantError)
				}
				return
			}
			if err != nil {
				t.Fatalf("status query returned error: %v", err)
			}
			if status != fixture.wantStatus {
				t.Fatalf("status = %q, want %q", status, fixture.wantStatus)
			}
		})
	}
}

func TestUnitPcaServerCertificateDataSourceReadRejectsTypelessAnswer(t *testing.T) {
	fixture := pcaServerCertificateStatusFixtures()[0]
	client := pcaServerCertificateStatusTestClient(t, fixture, "!absent")
	resp, _ := pcaServerCertificateReadForStatusTest(t, client)
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "carries no CertificateType") {
		t.Fatalf("Read diagnostics = %v, want an error reporting the missing CertificateType", resp.Diagnostics)
	}
}

// TestUnitPcaServerCertificateDataSourceReadRequiresSerialNumber pins the correlation-key
// contract of the revocation status: a SERVER answer without a SerialNumber cannot select a
// status entry and fails the read instead of guessing one.
func TestUnitPcaServerCertificateDataSourceReadRequiresSerialNumber(t *testing.T) {
	fixture := pcaServerCertificateStatusFixtures()[0]
	client := pcaServerCertificateStatusTestClient(t, fixture, "!noserial")
	resp, _ := pcaServerCertificateReadForStatusTest(t, client)
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "carries no SerialNumber to correlate the revocation status with") {
		t.Fatalf("Read diagnostics = %v, want an error reporting the missing SerialNumber correlation key", resp.Diagnostics)
	}
}

// TestUnitPcaServerCertificateDataSourceTagsSkipsMalformedEntries pins the panic safety of
// the tags conversion: a nil entry, a null TagKey, a non-string Key or a bare string would
// each panic inside tags.TagsToMap, taking the whole data source read down.
func TestUnitPcaServerCertificateDataSourceTagsSkipsMalformedEntries(t *testing.T) {
	raw := []interface{}{
		nil,
		map[string]interface{}{"TagKey": nil, "TagValue": "x"},
		map[string]interface{}{"Key": 42, "Value": "x"},
		"not-an-object",
		map[string]interface{}{"Key": "team", "Value": "cas"},
		map[string]interface{}{"Key": "acs:ignored", "Value": "system"},
	}
	got := pcaServerCertificateDataSourceTags(raw)
	if len(got) != 1 {
		t.Fatalf("tags = %v, want exactly the healthy team entry", got)
	}
	if got["team"] != "cas" {
		t.Fatalf("tags[team] = %v, want cas", got["team"])
	}

	if got := pcaServerCertificateDataSourceTags(nil); len(got) != 0 {
		t.Fatalf("tags(nil) = %v, want an empty map", got)
	}
	if got := pcaServerCertificateDataSourceTags(map[string]interface{}{"team": "cas", "": "dropped", "acs:ignored": "system"}); len(got) != 1 || got["team"] != "cas" {
		t.Fatalf("map-form tags = %v, want the healthy entry only", got)
	}
}

// TestUnitPcaServerCertificateDataSourceNilMetaGuard pins the nil meta guard of Read:
// a Configure that ends without provider meta must surface a diagnostic instead of
// dereferencing a nil client inside the first RPC's retry goroutine and crashing the
// provider process. The alias alicloud_cas_server_certificate shares this Read, so
// the guard covers both registered data sources.
func TestUnitPcaServerCertificateDataSourceNilMetaGuard(t *testing.T) {
	ctx := context.Background()
	d := NewPcaServerCertificateDataSource()
	var schemaResp datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building data source schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("data source schema type is %T", schemaResp.Schema.Type().TerraformType(ctx))
	}
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	values["identifier"] = tftypes.NewValue(tftypes.String, "pca-server-nil-meta-id")
	config := tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)}
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
	d.Read(ctx, datasource.ReadRequest{Config: config}, resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "Provider Meta Not Injected") {
		t.Fatalf("Read diagnostics = %v, want the Provider Meta Not Injected guard", resp.Diagnostics)
	}
}

// TestUnitPcaServerCertificateDataSourceIdentifierValidator pins the character-count
// semantics of the identifier bound: the CRM domain is 1..128 characters, so a
// contract-legal multi-byte identifier (43 Chinese characters are 129 bytes) must
// pass, while 129 characters and the empty string must be rejected.
func TestUnitPcaServerCertificateDataSourceIdentifierValidator(t *testing.T) {
	v := stringvalidator.UTF8LengthBetween(1, 128)

	valid := []string{
		strings.Repeat("汉", 43), // 129 bytes, 43 characters: inside the character domain
		strings.Repeat("a", 128),
		"1fd0d1fd-9f7a-5fdf-9d34-3b6f1c2f9a01",
	}
	for _, value := range valid {
		var resp validator.StringResponse
		v.ValidateString(context.Background(), validator.StringRequest{
			ConfigValue: types.StringValue(value),
			Path:        path.Root("identifier"),
		}, &resp)
		if resp.Diagnostics.HasError() {
			t.Errorf("identifier of %d characters (%d bytes) rejected: %v", utf8.RuneCountInString(value), len(value), resp.Diagnostics)
		}
	}

	invalid := []string{
		"",
		strings.Repeat("a", 129),
		strings.Repeat("汉", 129), // outside the domain by characters and by bytes alike
	}
	for _, value := range invalid {
		var resp validator.StringResponse
		v.ValidateString(context.Background(), validator.StringRequest{
			ConfigValue: types.StringValue(value),
			Path:        path.Root("identifier"),
		}, &resp)
		if !resp.Diagnostics.HasError() {
			t.Errorf("identifier of %d characters (%d bytes) accepted", utf8.RuneCountInString(value), len(value))
		}
	}
}
