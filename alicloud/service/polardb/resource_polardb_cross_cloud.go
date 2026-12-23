package polardb

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	crossCloudTypeName = "alicloud_polardb_cross_cloud"
	crossCloudTimeout  = 5 * time.Minute
)

var (
	_ resource.Resource = &crossCloudResource{}
)

func NewCrossCloudResource() resource.Resource {
	return &crossCloudResource{}
}

type crossCloudResource struct {
	fwadapt.ResourceBase
}

// crossCloudResourceModel is the state model of the cross-cloud proxy
// invocation resource.
type crossCloudResourceModel struct {
	Id        types.String   `tfsdk:"id"`
	Timeouts  timeouts.Value `tfsdk:"timeouts"`
	ProxyInfo types.String   `tfsdk:"proxy_info"`
	ProxyData types.String   `tfsdk:"proxy_data"`
	RequestId types.String   `tfsdk:"request_id"`
}

func (r *crossCloudResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = crossCloudTypeName
}

func (r *crossCloudResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Calls a PolarDB cross-cloud OpenAPI through the ExecuteCrossCloudOpenAPI proxy and stores the returned result as a snapshot in state. " +
			"It manages no backend object: if the proxied action is a write-class action and the apply fails after the invocation succeeded, the remote side effect is not tracked or rolled back by this resource. " +
			"The invocation is retried automatically only on throttling rejections within the create timeout; network errors, timeouts and 5xx responses are not retried, so a write-class action whose response is lost is not replayed.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the resource. It is the hash of `proxy_info`.",
			},
			"proxy_info": schema.StringAttribute{
				Required:  true,
				Sensitive: true,
				Description: "The cross-cloud OpenAPI invocation information, in JSON format, " +
					"for example `{\"Action\":\"DescribeDBClusters\"}`. Changing this triggers a new invocation " +
					"(resource replacement). The value may carry credentials of the cross-cloud account, so it " +
					"is marked sensitive and never written to debug logs. The proxied OpenAPI can be a " +
					"write-class action whose remote side effect cannot be rolled back by this resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					crossCloudProxyInfoValidator{},
				},
			},
			"proxy_data": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
				Description: "The result of the cross-cloud OpenAPI invocation, captured when the resource is created. " +
					"It is a snapshot and is not refreshed. It may carry cross-cloud account data, so it is marked " +
					"sensitive.",
			},
			"request_id": schema.StringAttribute{
				Computed:    true,
				Description: "The request ID of the cross-cloud OpenAPI invocation.",
			},
		},
	}
}

// crossCloudProxyInfoValidator rejects a `proxy_info` that is not a JSON
// object, so the mismatch surfaces at plan time and no request is sent. JSON
// `null` decodes into a nil map without an error, so the decoded object must
// also be non-nil.
type crossCloudProxyInfoValidator struct{}

func (v crossCloudProxyInfoValidator) Description(context.Context) string {
	return "The value must be a JSON object, for example {\"Action\":\"DescribeDBClusters\"}."
}

func (v crossCloudProxyInfoValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v crossCloudProxyInfoValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	var object map[string]interface{}
	if err := json.Unmarshal([]byte(req.ConfigValue.ValueString()), &object); err != nil || object == nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid proxy_info", v.Description(ctx))
	}
}

// Create executes the proxied cross-cloud OpenAPI and stores the returned
// ProxyData in state. The resource has no backend object: its ID is the hash of
// proxy_info, so a replacement is a new invocation of the same proxy.
func (r *crossCloudResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan crossCloudResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, crossCloudTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	proxyInfo := plan.ProxyInfo.ValueString()
	response, err := r.executeCrossCloudOpenAPI(opCtx, proxyInfo)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling ExecuteCrossCloudOpenAPI", crossCloudTypeName),
			err.Error(),
		)
		return
	}

	proxyData, err := crossCloudResponseValue(response, "ProxyData")
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading response", crossCloudTypeName),
			err.Error(),
		)
		return
	}
	requestId, err := crossCloudResponseValue(response, "RequestId")
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading response", crossCloudTypeName),
			err.Error(),
		)
		return
	}
	plan.ProxyData = proxyData
	plan.RequestId = requestId
	plan.Id = types.StringValue(fmt.Sprintf("%d", helper.Hashcode(proxyInfo)))
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Read is a no-op data pass-through: ExecuteCrossCloudOpenAPI proxies an
// arbitrary cross-cloud OpenAPI, so refreshing must not re-execute the
// invocation. The ProxyData captured at create time stays in state as a
// snapshot; re-running requires changing proxy_info, which replaces the
// resource.
func (r *crossCloudResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state crossCloudResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state.Id.ValueString() == "" {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Update persists a timeouts-only change: proxy_info requires replacement and
// the remaining attributes are computed, so the plan carries unknown values for
// them. The prior state is kept for every attribute except timeouts so the
// create-time snapshot remains intact and fully known.
func (r *crossCloudResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state crossCloudResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Delete is a no-op: ExecuteCrossCloudOpenAPI exposes no operation to undo a
// proxied cross-cloud OpenAPI invocation, so the resource is removed from
// state without calling the backend and a write-class proxied action leaves
// no tracked remote object to reclaim (documented limitation). Import is not
// supported for the same reason: the ID is the hash of proxy_info and the
// invocation result snapshot cannot be recovered from it.
func (r *crossCloudResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
}

func (r *crossCloudResource) executeCrossCloudOpenAPI(ctx context.Context, proxyInfo string) (map[string]interface{}, error) {
	client := r.Meta()
	action := "ExecuteCrossCloudOpenAPI"
	request := map[string]interface{}{
		"ProxyInfo": proxyInfo,
	}
	// proxy_info may carry cross-cloud credentials and ProxyData may carry
	// account data, so neither the request nor the response is written to the
	// debug logs (see the Sensitive marking in Schema).
	// ExecuteCrossCloudOpenAPI proxies an arbitrary action that may be a
	// write-class call without idempotency protection, so only pre-execution
	// throttling rejections are retried; network errors, timeouts and 5xx
	// responses fail immediately to avoid replaying a write whose response was
	// lost. The context-aware transport aborts the in-flight request when the
	// create timeout expires.
	return crossCloudRetryRPC(ctx, client, action, request, helper.NonIdempotentWritePolicy())
}

// crossCloudResponseValue captures a response value as a string snapshot: a
// string is used as-is, any other JSON value is encoded as JSON so the
// snapshot is never silently dropped. A missing or null value is an explicit
// error instead of a null state field.
func crossCloudResponseValue(response map[string]interface{}, key string) (types.String, error) {
	raw, ok := response[key]
	if !ok || raw == nil {
		return types.StringNull(), fmt.Errorf("response is missing %s", key)
	}
	if value, ok := raw.(string); ok {
		return types.StringValue(value), nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return types.StringNull(), fmt.Errorf("encoding %s: %v", key, err)
	}
	return types.StringValue(string(encoded)), nil
}
