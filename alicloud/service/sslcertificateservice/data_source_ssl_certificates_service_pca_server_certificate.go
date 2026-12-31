package sslcertificateservice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// errPcaServerCertificateEntityAbsent signals that the supplementary revocation
// status query answered the not-found code or an empty entry list. The contract
// classifies both as locate_desc absence of the certificate itself, so a main
// describe answer that already succeeded is stale (TOCTOU) and Read reports the
// certificate as gone instead of silently omitting the status.
var errPcaServerCertificateEntityAbsent = errors.New("the certificate does not exist: it was answered by the main describe but is reported absent by DescribeClientCertificateStatus")

// pcaServerCertificateDataSourceTypeName is the canonical framework type name of the private
// CA server certificate data source; alicloud_cas_server_certificate is registered as its
// legacy alias. The name lives in the data source namespace, so it coexists with the framework
// alicloud_ssl_certificates_service_pca_server_certificate resource that issues server certificates.
const pcaServerCertificateDataSourceTypeName = "alicloud_ssl_certificates_service_pca_server_certificate"

var (
	_ datasource.DataSource              = &pcaServerCertificateDataSource{}
	_ datasource.DataSourceWithConfigure = &pcaServerCertificateDataSource{}
)

func NewPcaServerCertificateDataSource() datasource.DataSource {
	return &pcaServerCertificateDataSource{typeName: pcaServerCertificateDataSourceTypeName}
}

type pcaServerCertificateDataSource struct {
	fwadapt.DataSourceBase
	typeName string
}

type pcaServerCertificateDataSourceModel struct {
	Id                types.String `tfsdk:"id"`
	Identifier        types.String `tfsdk:"identifier"`
	ParentIdentifier  types.String `tfsdk:"parent_identifier"`
	CommonName        types.String `tfsdk:"common_name"`
	Status            types.String `tfsdk:"status"`
	CertificateStatus types.String `tfsdk:"certificate_status"`
	SerialNumber      types.String `tfsdk:"serial_number"`
	Certificate       types.String `tfsdk:"certificate"`
	CertificateChain  types.String `tfsdk:"certificate_chain"`
	SubjectDn         types.String `tfsdk:"subject_dn"`
	Sans              types.String `tfsdk:"sans"`
	Algorithm         types.String `tfsdk:"algorithm"`
	KeySize           types.Int64  `tfsdk:"key_size"`
	SignAlgorithm     types.String `tfsdk:"sign_algorithm"`
	BeforeDate        types.Int64  `tfsdk:"before_date"`
	AfterDate         types.Int64  `tfsdk:"after_date"`
	Days              types.Int64  `tfsdk:"days"`
	CertificateType   types.String `tfsdk:"certificate_type"`
	Organization      types.String `tfsdk:"organization"`
	OrganizationUnit  types.String `tfsdk:"organization_unit"`
	CountryCode       types.String `tfsdk:"country_code"`
	State             types.String `tfsdk:"state"`
	Locality          types.String `tfsdk:"locality"`
	Sha2              types.String `tfsdk:"sha2"`
	Md5               types.String `tfsdk:"md5"`
	CustomIdentifier  types.String `tfsdk:"custom_identifier"`
	ResourceGroupId   types.String `tfsdk:"resource_group_id"`
	Tags              types.Map    `tfsdk:"tags"`
}

func (d *pcaServerCertificateDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = d.typeName
}

func (d *pcaServerCertificateDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a private CA server certificate of the SSL Certificates Service, by its identifier.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The identifier of the server certificate, same as `identifier`.",
			},
			"identifier": schema.StringAttribute{
				Required:    true,
				Description: "The identifier of the server certificate.",
				Validators: []validator.String{
					// The contract bounds the identifier to 1..128 characters, counted
					// the way the service counts them: by characters, not by bytes. An
					// out-of-range value is rejected at plan time instead of being sent
					// to the API, where the service answers a 400 validation failure
					// whose NotFound code the absence classifier would otherwise
					// misreport as "the certificate does not exist".
					stringvalidator.UTF8LengthBetween(1, 128),
				},
			},
			"parent_identifier": schema.StringAttribute{
				Computed:    true,
				Description: "The identifier of the private sub CA that issued the certificate.",
			},
			"common_name": schema.StringAttribute{
				Computed:    true,
				Description: "The common name of the certificate.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the certificate: `ISSUE` for normally issued, `REVOKE` for revoked.",
			},
			"certificate_status": schema.StringAttribute{
				Computed:    true,
				Description: "The revocation status reported by DescribeClientCertificateStatus, e.g. `good` or `revoked`.",
			},
			"serial_number": schema.StringAttribute{
				Computed:    true,
				Description: "The serial number of the certificate.",
			},
			"certificate": schema.StringAttribute{
				Computed:    true,
				Description: "The content of the certificate, in PEM format.",
			},
			"certificate_chain": schema.StringAttribute{
				Computed:    true,
				Description: "The certificate chain, in PEM format.",
			},
			"subject_dn": schema.StringAttribute{
				Computed:    true,
				Description: "The distinguished name of the certificate subject.",
			},
			"sans": schema.StringAttribute{
				Computed:    true,
				Description: "The SAN extensions of the certificate, as the JSON array string reported by the API.",
			},
			"algorithm": schema.StringAttribute{
				Computed:    true,
				Description: "The key algorithm of the certificate, in `<algorithm>_<key size>` format, e.g. `RSA_2048`.",
			},
			"key_size": schema.Int64Attribute{
				Computed:    true,
				Description: "The key size of the certificate, in bits.",
			},
			"sign_algorithm": schema.StringAttribute{
				Computed:    true,
				Description: "The signature algorithm of the certificate, e.g. `SHA256WITHRSA`.",
			},
			"before_date": schema.Int64Attribute{
				Computed:    true,
				Description: "The issue date of the certificate, as a unix timestamp in milliseconds.",
			},
			"after_date": schema.Int64Attribute{
				Computed:    true,
				Description: "The expiry date of the certificate, as a unix timestamp in milliseconds.",
			},
			"days": schema.Int64Attribute{
				Computed:    true,
				Description: "The validity of the certificate, in days.",
			},
			"certificate_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the certificate; `SERVER` for this family.",
			},
			"organization": schema.StringAttribute{
				Computed:    true,
				Description: "The organization name of the certificate subject.",
			},
			"organization_unit": schema.StringAttribute{
				Computed:    true,
				Description: "The organization unit name of the certificate subject.",
			},
			"country_code": schema.StringAttribute{
				Computed:    true,
				Description: "The country code of the certificate subject.",
			},
			"state": schema.StringAttribute{
				Computed:    true,
				Description: "The province or state of the certificate subject.",
			},
			"locality": schema.StringAttribute{
				Computed:    true,
				Description: "The city of the certificate subject.",
			},
			"sha2": schema.StringAttribute{
				Computed:    true,
				Description: "The SHA256 fingerprint of the certificate.",
			},
			"md5": schema.StringAttribute{
				Computed:    true,
				Description: "The MD5 fingerprint of the certificate.",
			},
			"custom_identifier": schema.StringAttribute{
				Computed:    true,
				Description: "The custom identifier of the certificate.",
			},
			"resource_group_id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource group the certificate belongs to.",
			},
			"tags": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "The tags of the certificate.",
			},
		},
	}
}

func (d *pcaServerCertificateDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config pcaServerCertificateDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A nil meta must not reach pcaServerCertificateDataSourceDescribe: fwadapt accepts a
	// nil provider data silently, and the first RPC call would then dereference a nil
	// client inside the retry goroutine and crash the provider process instead of
	// surfacing a diagnostic. The same guard as data_source_ssl_certificates_service_pca_certificate_private_key.go,
	// and the alias alicloud_cas_server_certificate shares this Read, so one guard covers both.
	client := d.Meta()
	if client == nil {
		resp.Diagnostics.AddError(
			"Provider Meta Not Injected",
			fmt.Sprintf("The %s data source ended Configure without the provider meta. Please report this issue to the provider developers.", d.typeName),
		)
		return
	}

	identifier := config.Identifier.ValueString()
	object, err := pcaServerCertificateDataSourceDescribe(ctx, client, identifier)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", d.typeName),
			err.Error(),
		)
		return
	}
	if object == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", d.typeName),
			fmt.Sprintf("The server certificate %s does not exist", identifier),
		)
		return
	}

	// DescribeClientCertificate serves the client and the server certificates of a private CA
	// alike, so the response type decides whether the identifier addresses an object of this
	// data source at all. A CLIENT certificate answered as a regular result would make the
	// data source report a certificate of the wrong family; fail the read instead. A missing
	// or non-string CertificateType is a malformed answer of its own, not a certificate of
	// an empty family, so it gets a dedicated diagnostic instead of the not-a-server phrasing.
	certificateTypeRaw, hasType := object["CertificateType"]
	if !hasType || certificateTypeRaw == nil {
		// The raw answer is deliberately not echoed here: the diagnostic keeps the
		// contract violation and the identifier, not the payload the service sent.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", d.typeName),
			fmt.Sprintf("The DescribeClientCertificate answer of the certificate %s carries no CertificateType", identifier),
		)
		return
	}
	certificateType, ok := certificateTypeRaw.(string)
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", d.typeName),
			fmt.Sprintf("The CertificateType of the certificate %s must be a string, got %T", identifier, certificateTypeRaw),
		)
		return
	}
	if certificateType != "SERVER" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", d.typeName),
			fmt.Sprintf("The certificate %s is not a server certificate: DescribeClientCertificate reports CertificateType %q, while this data source only reads SERVER certificates.", identifier, certificateType),
		)
		return
	}

	// The revocation status entries of the DescribeClientCertificateStatus contract are keyed
	// by SerialNumber, so the correlation key comes from the main query answer. An answer
	// without a usable serial number cannot be correlated and fails the read instead of
	// letting the status query guess an entry.
	serialNumberRaw, hasSerial := object["SerialNumber"]
	if !hasSerial || serialNumberRaw == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", d.typeName),
			fmt.Sprintf("The DescribeClientCertificate answer of the certificate %s carries no SerialNumber to correlate the revocation status with", identifier),
		)
		return
	}
	serialNumber, ok := serialNumberRaw.(string)
	if !ok || serialNumber == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", d.typeName),
			fmt.Sprintf("The SerialNumber of the certificate %s must be a non-empty string, got %T", identifier, serialNumberRaw),
		)
		return
	}

	// The data source reports the same revocation status attribute as the client certificate
	// data source, so a certificate consumed through either family sees one picture. A status
	// query that reports the certificate itself absent (not-found code or empty entry list)
	// means the main describe answer is stale: the read fails as "does not exist" instead of
	// silently dropping the status; request and payload failures are reported as errors too,
	// never left indistinguishable from an unset status.
	if status, statusErr := pcaServerCertificateDataSourceRevocationStatus(ctx, client, identifier, serialNumber); statusErr != nil {
		if errors.Is(statusErr, errPcaServerCertificateEntityAbsent) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s", d.typeName),
				fmt.Sprintf("The server certificate %s does not exist", identifier),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", d.typeName),
			fmt.Sprintf("The revocation status of the server certificate %s could not be read: %s", identifier, statusErr.Error()),
		)
		return
	} else if status != "" {
		object["CertificateStatus"] = status
	}

	newState, stateDiags := pcaServerCertificateDataSourceState(object, identifier)
	resp.Diagnostics.Append(stateDiags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

// pcaServerCertificateDataSourceAbsence reports whether err is the exact NotFound code the
// cas APIs answer for a missing certificate. The comparison is exact on the business Code
// and ignores the HTTP status: errs.IsExpectedErrors falls back to matching any error text
// containing "NotFound", but a real-cloud InvalidAccessKeyId.NotFound carries HTTP 404 with
// its own code, so the substring fallback would read an authentication failure as absence
// and answer "does not exist" for a certificate the caller cannot currently see. The rule
// also sees through the ComplexError the error wrapping builds, which has no Unwrap method.
func pcaServerCertificateDataSourceAbsence(err error) bool {
	for candidate := err; candidate != nil; {
		if sdkErr, ok := candidate.(*tea.SDKError); ok {
			return tea.StringValue(sdkErr.Code) == errs.NotFound
		}
		if providerErr, ok := candidate.(*errs.ProviderError); ok {
			return providerErr.ErrorCode() == errs.NotFound
		}
		if complexErr, ok := candidate.(*errs.ComplexError); ok {
			candidate = complexErr.Cause
			continue
		}
		break
	}
	return false
}

// pcaServerCertificateDataSourceDescribe loads the certificate object through DescribeClientCertificate.
// It returns (nil, nil) when the certificate does not exist.
func pcaServerCertificateDataSourceDescribe(ctx context.Context, client *tfclient.AliyunClient, identifier string) (map[string]interface{}, error) {
	request := map[string]interface{}{"Identifier": identifier}
	// RetryWithPolicy applies the budget to its backoff waits only, so the request
	// deadline is derived from the context passed to RpcPostWithContext itself.
	attemptCtx, cancel := context.WithTimeout(ctx, pcaServerCertificateDataSourceReadBudget)
	defer cancel()
	response, err := helper.RetryWithPolicy(attemptCtx, pcaServerCertificateDataSourceReadBudget, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(attemptCtx, "cas", "2020-06-30", "DescribeClientCertificate", nil, request)
	})
	logs.AddDebug("DescribeClientCertificate", response, request)
	if err != nil {
		if pcaServerCertificateDataSourceAbsence(err) {
			return nil, nil
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, identifier, "DescribeClientCertificate", errs.AlibabaCloudSdkGoERROR)
	}
	certificate, pathErr := jsonpath.Get("$.Certificate", response)
	if pathErr != nil {
		// The raw response is not echoed into the error: a payload-decoding failure is
		// reported by path and cause, and the full answer stays in the debug log.
		return nil, fmt.Errorf("reading certificate %s: the DescribeClientCertificate response carries no certificate at path $.Certificate: %s", identifier, pathErr)
	}
	object, ok := certificate.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("reading certificate %s: the DescribeClientCertificate response carries no certificate object, got %T", identifier, certificate)
	}
	return object, nil
}

// pcaServerCertificateDataSourceRevocationStatus reads the OCSP-style status of the certificate
// from DescribeClientCertificateStatus. The entries of the real contract carry SerialNumber,
// Status and RevokeTime — no Identifier — so the entry of this certificate is selected by
// matching the SerialNumber the main DescribeClientCertificate query answered, never by list
// position: an out-of-order, mismatched or malformed answer is an explicit error instead of a
// silently wrong status. The contract classifies the status query's not-found code and an empty
// entry list as locate_desc absence of the certificate itself: with the main describe already
// answered, both mean the certificate is gone, so errPcaServerCertificateEntityAbsent is
// returned for Read to report "does not exist"; every other request or payload failure is
// returned to Read as an error of the status query.
func pcaServerCertificateDataSourceRevocationStatus(ctx context.Context, client *tfclient.AliyunClient, identifier, serialNumber string) (string, error) {
	request := map[string]interface{}{"Identifier": identifier}
	// RetryWithPolicy applies the budget to its backoff waits only; the request
	// deadline is derived from the context passed to RpcPostWithContext itself.
	attemptCtx, cancel := context.WithTimeout(ctx, pcaServerCertificateDataSourceStatusBudget)
	defer cancel()
	response, err := helper.RetryWithPolicy(attemptCtx, pcaServerCertificateDataSourceStatusBudget, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(attemptCtx, "cas", "2020-06-30", "DescribeClientCertificateStatus", nil, request)
	})
	logs.AddDebug("DescribeClientCertificateStatus", response, request)
	if err != nil {
		if pcaServerCertificateDataSourceAbsence(err) {
			return "", errPcaServerCertificateEntityAbsent
		}
		return "", errs.WrapErrorf(err, errs.DefaultErrorMsg, identifier, "DescribeClientCertificateStatus", errs.AlibabaCloudSdkGoERROR)
	}
	entries, pathErr := jsonpath.Get("$.CertificateStatus", response)
	if pathErr != nil {
		return "", fmt.Errorf("reading the revocation status of certificate %s: the response carries no CertificateStatus", identifier)
	}
	list, ok := entries.([]interface{})
	if !ok {
		// The documented shape is a list with one entry per identifier; accept the
		// single-object form as well so an API that answers the certificate directly
		// still resolves through the same SerialNumber matching.
		if entry, isObject := entries.(map[string]interface{}); isObject {
			list = []interface{}{entry}
		} else {
			return "", fmt.Errorf("reading the revocation status of certificate %s: the CertificateStatus payload is neither a list nor an object (%T)", identifier, entries)
		}
	}
	if len(list) == 0 {
		return "", errPcaServerCertificateEntityAbsent
	}
	var entry map[string]interface{}
	for _, element := range list {
		candidate, ok := element.(map[string]interface{})
		if !ok {
			return "", fmt.Errorf("reading the revocation status of certificate %s: every CertificateStatus entry must be an object, got %T", identifier, element)
		}
		// Only an exact SerialNumber match selects an entry; an entry without a serial
		// number is somebody else's, and no-match and mismatch are errors rather than a
		// fallback to whatever the answer listed first.
		if entrySerial, ok := candidate["SerialNumber"].(string); ok && entrySerial != "" && entrySerial == serialNumber {
			entry = candidate
			break
		}
	}
	if entry == nil {
		return "", fmt.Errorf("reading the revocation status of certificate %s: the CertificateStatus answer carries no entry of the certificate (serial number %s)", identifier, serialNumber)
	}
	if status, ok := entry["Status"].(string); ok {
		if status == "" {
			return "", fmt.Errorf("reading the revocation status of certificate %s: the CertificateStatus entry carries an empty Status", identifier)
		}
		return status, nil
	}
	return "", fmt.Errorf("reading the revocation status of certificate %s: the CertificateStatus entry carries no Status string", identifier)
}

// pcaServerCertificateDataSourceReadBudget bounds the query budget of the describe call: the read side
// of a data source has no operation timeouts block, so one attempt context bounds both retry
// waits and the HTTP round trip.
const pcaServerCertificateDataSourceReadBudget = 1 * time.Minute

// The supplementary revocation status query uses a shorter budget so its transient retry
// latency is bounded independently of the main describe call.
const pcaServerCertificateDataSourceStatusBudget = 15 * time.Second

// pcaServerCertificateDataSourceTags converts the Tags answer of DescribeClientCertificate
// into the map the state expects without the panics tags.TagsToMap incurs on malformed
// entries: the []interface{} branch of that helper asserts every element is an object and
// every TagKey/Key is a string, so a null element or a non-string key of the raw response
// takes the whole data source read down. Malformed entries are skipped instead, the
// ignored-tag prefixes keep their tags.TagIgnored filter, and the map form of the answer is
// accepted as-is.
func pcaServerCertificateDataSourceTags(raw interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	if raw == nil {
		return result
	}
	collect := func(entry map[string]interface{}) {
		var key string
		var value interface{}
		for _, field := range []string{"TagKey", "Key", "tag_key", "tagKey", "key"} {
			if rawKey, present := entry[field]; present && rawKey != nil {
				if text, ok := rawKey.(string); ok {
					key = text
					break
				}
			}
		}
		for _, field := range []string{"TagValue", "Value", "tag_value", "tagValue", "value"} {
			if rawValue, present := entry[field]; present {
				value = rawValue
				break
			}
		}
		if key == "" {
			return
		}
		if tags.TagIgnored(key, value) {
			return
		}
		result[key] = value
	}
	switch typed := raw.(type) {
	case map[string]interface{}:
		// The map form answers tag key -> tag value directly.
		for key, value := range typed {
			if key == "" || tags.TagIgnored(key, value) {
				continue
			}
			result[key] = value
		}
	case []interface{}:
		for _, element := range typed {
			if entry, ok := element.(map[string]interface{}); ok {
				collect(entry)
			}
		}
	case []map[string]interface{}:
		for _, entry := range typed {
			collect(entry)
		}
	}
	return result
}

func pcaServerCertificateDataSourceState(object map[string]interface{}, identifier string) (pcaServerCertificateDataSourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	stringv := func(key string) types.String {
		if v, ok := object[key]; ok && v != nil {
			if s, ok := v.(string); ok {
				return types.StringValue(s)
			}
			// Some attributes, most notably `sans`, are documented as the JSON array
			// string the API reports; when the response decoding yields a composite
			// value instead, re-serialize it so the state keeps a valid JSON string
			// rather than the Go literal form.
			switch v := v.(type) {
			case map[string]interface{}, []interface{}:
				if encoded, err := json.Marshal(v); err == nil {
					return types.StringValue(string(encoded))
				}
			}
			return types.StringValue(fmt.Sprint(v))
		}
		return types.StringNull()
	}
	int64v := func(key string) types.Int64 {
		if v, ok := object[key]; ok && v != nil {
			if n, ok := v.(int64); ok {
				return types.Int64Value(n)
			}
			if n, ok := v.(int); ok {
				return types.Int64Value(int64(n))
			}
			if f, ok := v.(float64); ok {
				return types.Int64Value(int64(f))
			}
			// Accept integer fields whether response decoding yields float64,
			// an integer, a string, or json.Number.
			if n, ok := v.(json.Number); ok {
				if parsed, err := n.Int64(); err == nil {
					return types.Int64Value(parsed)
				}
			}
			if s, ok := v.(string); ok {
				if parsed, err := strconv.ParseInt(s, 10, 64); err == nil {
					return types.Int64Value(parsed)
				}
			}
		}
		return types.Int64Null()
	}

	state := pcaServerCertificateDataSourceModel{
		Id:                types.StringValue(identifier),
		Identifier:        types.StringValue(identifier),
		ParentIdentifier:  stringv("ParentIdentifier"),
		CommonName:        stringv("CommonName"),
		Status:            stringv("Status"),
		CertificateStatus: stringv("CertificateStatus"),
		SerialNumber:      stringv("SerialNumber"),
		Certificate:       stringv("X509Certificate"),
		CertificateChain:  stringv("CertChain"),
		SubjectDn:         stringv("SubjectDN"),
		Sans:              stringv("Sans"),
		Algorithm:         stringv("FullAlgorithm"),
		KeySize:           int64v("KeySize"),
		SignAlgorithm:     stringv("SignAlgorithm"),
		BeforeDate:        int64v("BeforeDate"),
		AfterDate:         int64v("AfterDate"),
		Days:              int64v("Days"),
		CertificateType:   stringv("CertificateType"),
		Organization:      stringv("Organization"),
		OrganizationUnit:  stringv("OrganizationUnit"),
		CountryCode:       stringv("CountryCode"),
		State:             stringv("State"),
		Locality:          stringv("Locality"),
		Sha2:              stringv("Sha2"),
		Md5:               stringv("Md5"),
		CustomIdentifier:  stringv("CustomIdentifier"),
		ResourceGroupId:   stringv("ResourceGroupId"),
	}

	// A computed map attribute must never stay at the zero value: without an element
	// type the framework cannot marshal it and State.Set fails with a value conversion
	// error. Certificates without tags report an explicit null, and a failed map
	// conversion is surfaced to the caller through the returned diagnostics while the
	// attribute falls back to the same typed null.
	state.Tags = types.MapNull(types.StringType)
	if objectTags := pcaServerCertificateDataSourceTags(object["Tags"]); len(objectTags) > 0 {
		tagValues := make(map[string]attr.Value, len(objectTags))
		for key, value := range objectTags {
			if value == nil {
				// The SDKv2 path writes an empty string for a null tag value; keep the
				// two paths consistent instead of storing the Go literal "<nil>".
				tagValues[key] = types.StringValue("")
				continue
			}
			tagValues[key] = types.StringValue(fmt.Sprint(value))
		}
		tagMap, mapDiags := types.MapValue(types.StringType, tagValues)
		if mapDiags.HasError() {
			diags.Append(mapDiags...)
		} else {
			state.Tags = tagMap
		}
	}
	return state, diags
}
