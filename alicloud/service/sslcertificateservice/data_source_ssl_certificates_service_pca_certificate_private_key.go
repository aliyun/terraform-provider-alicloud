package sslcertificateservice

import (
	"context"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// pcaPrivateKeyEncryptedCodeCharsetValidator keeps the printable-ASCII check of the former
// stringvalidator.RegexMatches without its echo: the stock validator renders the raw attribute
// value into the error detail, and encrypted_code is a password, so a failed validation must
// never leak it into diagnostics or CI logs, Sensitive or not. The diagnostics below are fixed
// text; they do not quote the value, its length or any other derived form.
type pcaPrivateKeyEncryptedCodeCharsetValidator struct{}

var _ validator.String = pcaPrivateKeyEncryptedCodeCharsetValidator{}

func (v pcaPrivateKeyEncryptedCodeCharsetValidator) Description(_ context.Context) string {
	return "must consist of printable ASCII characters only"
}

func (v pcaPrivateKeyEncryptedCodeCharsetValidator) MarkdownDescription(_ context.Context) string {
	return v.Description(context.Background())
}

func (v pcaPrivateKeyEncryptedCodeCharsetValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	// Null and unknown values are the job of the Required flag and of the length validator;
	// the charset check only speaks for concrete strings.
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	for _, char := range req.ConfigValue.ValueString() {
		// '!' and '~' bound the printable ASCII range that the documented password examples
		// cover; anything else — spaces, tabs, newlines, other control characters and
		// non-ASCII runes — is rejected before it reaches the service.
		if char < '!' || char > '~' {
			resp.Diagnostics.AddAttributeError(
				req.Path,
				"Invalid Encrypted Code",
				"The encrypted_code attribute must consist of printable ASCII characters only: English letters, digits and special characters such as `!`, `@`, `#`, `,`, `.`, `+`, `-`, `_`. Spaces, tabs, newlines, control and non-ASCII characters are not accepted. The value is not shown here because it is a password.",
			)
			return
		}
	}
}

// pcaPrivateKeyDataSourceTypeName is the canonical framework type name of the private CA
// certificate private key data source. It exports the encrypted private key of a CLIENT or
// SERVER certificate issued by a private CA, decrypted and re-encrypted by the
// DescribeCertificatePrivateKey API with the caller-supplied password.
const pcaPrivateKeyDataSourceTypeName = "alicloud_ssl_certificates_service_pca_certificate_private_key"

var (
	_ datasource.DataSource              = &pcaPrivateKeyDataSource{}
	_ datasource.DataSourceWithConfigure = &pcaPrivateKeyDataSource{}
)

func NewPcaCertificatePrivateKeyDataSource() datasource.DataSource {
	return &pcaPrivateKeyDataSource{typeName: pcaPrivateKeyDataSourceTypeName}
}

type pcaPrivateKeyDataSource struct {
	fwadapt.DataSourceBase
	typeName string
}

type pcaPrivateKeyDataSourceModel struct {
	Id              types.String `tfsdk:"id"`
	Identifier      types.String `tfsdk:"identifier"`
	EncryptedCode   types.String `tfsdk:"encrypted_code"`
	ResourceGroupId types.String `tfsdk:"resource_group_id"`
	EncryptedData   types.String `tfsdk:"encrypted_data"`
}

func (d *pcaPrivateKeyDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = d.typeName
}

func (d *pcaPrivateKeyDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the encrypted private key of a private CA client or server certificate, re-encrypted with the given password.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The identifier of the certificate, same as `identifier`.",
			},
			"identifier": schema.StringAttribute{
				Required:    true,
				Description: "The identifier of the client or server certificate whose private key is exported.",
			},
			"encrypted_code": schema.StringAttribute{
				Required:  true,
				Sensitive: true,
				// The contract documents at most 32 bytes of letters, digits and special
				// characters, gives `,.+-_#` only as examples ("例如") and ships the
				// `!Demo@WS3ed` example, so the character set is not closed: restricting
				// it to the example characters would reject passwords the service
				// accepts. The local check keeps the byte bound and rejects characters
				// outside printable ASCII, the only set the documented examples cover.
				// The charset check is the echo-free custom validator above, not
				// stringvalidator.RegexMatches, because the stock validator would paste
				// the raw password into its error detail.
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 32),
					pcaPrivateKeyEncryptedCodeCharsetValidator{},
				},
				Description: "The password used to encrypt the private key. Up to 32 bytes of letters, digits and special characters (for example `,.+-_#`, `!` and `@`); the API documents the character set with examples rather than a closed list. If you forget it, the encrypted private key cannot be decrypted and the API must be called again with a new password.",
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "The resource group of the certificate. Optional; only needed when the certificate belongs to a specific resource group.",
			},
			"encrypted_data": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "The encrypted private key, in `-----BEGIN ENCRYPTED PRIVATE KEY-----` PEM format.",
			},
		},
	}
}

func (d *pcaPrivateKeyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config pcaPrivateKeyDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A nil meta must not reach pcaPrivateKeyDescribe: fwadapt accepts a nil provider
	// data silently, and the first RPC call would then panic the provider process
	// instead of surfacing a diagnostic. The same guard as action_pca_cert_sync.go.
	client := d.Meta()
	if client == nil {
		resp.Diagnostics.AddError(
			"Provider Meta Not Injected",
			fmt.Sprintf("The %s data source ended Configure without the provider meta. Please report this issue to the provider developers.", d.typeName),
		)
		return
	}

	identifier := config.Identifier.ValueString()
	encryptedData, err := pcaPrivateKeyDescribe(ctx, client, identifier, config.EncryptedCode.ValueString(), config.ResourceGroupId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", d.typeName),
			err.Error(),
		)
		return
	}

	// The state keeps the request arguments so the data source is self-describing; the
	// encrypted key itself is sensitive and never rendered in plans or logs.
	newState := pcaPrivateKeyDataSourceModel{
		Id:              types.StringValue(identifier),
		Identifier:      types.StringValue(identifier),
		EncryptedCode:   config.EncryptedCode,
		ResourceGroupId: config.ResourceGroupId,
		EncryptedData:   types.StringValue(encryptedData),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

// pcaPrivateKeyDescribe exports the private key of the certificate through
// DescribeCertificatePrivateKey. The API reports NotFound for END_ENTITY certificates and
// OperationDenied.NotSupport for certificates covered by the isolation policy; both surface as
// errors because neither produces an exportable key.
func pcaPrivateKeyDescribe(ctx context.Context, client *connectivity.AliyunClient, identifier, encryptedCode, resourceGroupId string) (string, error) {
	request := map[string]interface{}{
		"Identifier":    identifier,
		"EncryptedCode": encryptedCode,
	}
	if resourceGroupId != "" {
		request["ResourceGroupId"] = resourceGroupId
	}
	response, err := helper.RetryWithPolicy(ctx, pcaPrivateKeyReadBudget, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "cas", "2020-06-30", "DescribeCertificatePrivateKey", nil, request)
	})
	logs.AddDebug("DescribeCertificatePrivateKey", response, request)
	if err != nil {
		// The data-source wording, so the error does not read as a resource write.
		return "", errs.WrapErrorf(err, errs.DataDefaultErrorMsg, identifier, "DescribeCertificatePrivateKey", errs.AlibabaCloudSdkGoERROR)
	}
	encryptedData, pathErr := jsonpath.Get("$.EncryptedData", response)
	if pathErr != nil {
		// The full response is deliberately kept out of the message: it carries the
		// encrypted private key, which does not belong in an error string.
		return "", fmt.Errorf("reading the private key of certificate %s: the DescribeCertificatePrivateKey response carries no EncryptedData", identifier)
	}
	pem, ok := encryptedData.(string)
	if !ok || pem == "" {
		// jsonpath.Get answers (nil, nil) for a JSON null, and fmt.Sprint would render
		// that as "<nil>"; assert the shape so an empty export fails loudly here.
		return "", fmt.Errorf("DescribeCertificatePrivateKey returned no encrypted private key for certificate %s", identifier)
	}
	return pem, nil
}

// pcaPrivateKeyReadBudget bounds the query budget of the export call: the read side of a data
// source has no operation timeouts block, so the budget covers transient throttling.
const pcaPrivateKeyReadBudget = 1 * time.Minute
