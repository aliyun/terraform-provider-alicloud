package paillmtrace

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	evaluationTemplatesDataSourceTypeName = "alicloud_pai_llm_trace_evaluation_templates"

	evaluationTemplatesProduct     = "PaiLLMTrace"
	evaluationTemplatesAPIVersion  = "2024-03-11"
	evaluationTemplatesPath        = "/api/v1/PAILLMTrace/eval/templates"
	evaluationTemplatesReadTimeout = 5 * time.Minute
)

var (
	_ datasource.DataSource              = &evaluationTemplatesDataSource{}
	_ datasource.DataSourceWithConfigure = &evaluationTemplatesDataSource{}
)

func NewEvaluationTemplatesDataSource() datasource.DataSource {
	return &evaluationTemplatesDataSource{}
}

type evaluationTemplatesDataSource struct {
	fwadapt.DataSourceBase
}

type evaluationTemplatesModel struct {
	Id        types.String `tfsdk:"id"`
	RegionId  types.String `tfsdk:"region_id"`
	Templates types.List   `tfsdk:"templates"`
}

func (d *evaluationTemplatesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = evaluationTemplatesDataSourceTypeName
}

func (d *evaluationTemplatesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the read-only PAI-LLMTrace evaluation templates of the current region.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source. The evaluation templates are a singleton collection per region, so the value is the region ID.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the region where the evaluation templates are read.",
			},
			"templates": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The evaluation templates returned by `GetEvaluationTemplates`, in the order returned by the API. Each element is a JSON-encoded representation of one array element.",
			},
		},
	}
}

func (d *evaluationTemplatesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	meta := d.Meta()
	if meta == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", evaluationTemplatesDataSourceTypeName),
			"The provider client is not configured.",
		)
		return
	}

	templates, err := listEvaluationTemplates(ctx, meta)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetEvaluationTemplates", evaluationTemplatesDataSourceTypeName),
			err.Error(),
		)
		return
	}

	templateValues, diags := types.ListValueFrom(ctx, types.StringType, templates)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model := evaluationTemplatesModel{
		Id:        types.StringValue(meta.RegionId),
		RegionId:  types.StringValue(meta.RegionId),
		Templates: templateValues,
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// listEvaluationTemplates reads the public evaluation templates once under the
// standard read retry policy. GetEvaluationTemplates accepts no parameters.
func listEvaluationTemplates(ctx context.Context, client *client.AliyunClient) ([]string, error) {
	opCtx, cancel := context.WithTimeout(ctx, evaluationTemplatesReadTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := "GetEvaluationTemplates"
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RoaWithContext(opCtx, "GET", evaluationTemplatesProduct, evaluationTemplatesAPIVersion, evaluationTemplatesPath, nil, nil, nil)
	})
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, evaluationTemplatesDataSourceTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}

	templates, err := evaluationTemplatesFromResponse(response)
	if err != nil {
		return nil, err
	}
	logs.AddDebug(action, map[string]interface{}{"count": len(templates)})
	return templates, nil
}

// evaluationTemplatesFromResponse returns each template as a JSON-encoded
// string, preserving the API order. The published schema is array<any>. A JSON
// string containing the array is also accepted for response serializers that
// encode the array as text. Error responses are converted by the shared
// client's formatError before this helper runs.
func evaluationTemplatesFromResponse(response map[string]interface{}) ([]string, error) {
	raw, ok := response["EvaluationTemplates"]
	if !ok {
		return nil, fmt.Errorf("GetEvaluationTemplates response does not contain EvaluationTemplates")
	}
	if raw == nil {
		return []string{}, nil
	}

	switch value := raw.(type) {
	case string:
		return evaluationTemplatesFromJSONString(value)
	case []interface{}:
		templates := make([]string, 0, len(value))
		for i, item := range value {
			encoded, err := evaluationTemplatesJSONElement(item)
			if err != nil {
				return nil, fmt.Errorf("GetEvaluationTemplates returned an unencodable element at EvaluationTemplates[%d]: %w", i, err)
			}
			templates = append(templates, encoded)
		}
		return templates, nil
	default:
		return nil, fmt.Errorf("GetEvaluationTemplates returned EvaluationTemplates as %T, expected a JSON string or an array", raw)
	}
}

// evaluationTemplatesJSONElement encodes one array element without HTML
// escaping so template text keeps its original literal characters.
func evaluationTemplatesJSONElement(item interface{}) (string, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(item); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buffer.String(), "\n"), nil
}

func evaluationTemplatesFromJSONString(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return []string{}, nil
	}

	var items []json.RawMessage
	if err := json.Unmarshal([]byte(value), &items); err != nil {
		return nil, fmt.Errorf("GetEvaluationTemplates returned an invalid EvaluationTemplates JSON string: %w", err)
	}

	templates := make([]string, 0, len(items))
	for _, item := range items {
		templates = append(templates, string(item))
	}
	return templates, nil
}
