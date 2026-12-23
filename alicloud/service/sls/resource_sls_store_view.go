package sls

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/denverdino/aliyungo/common"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	storeViewTypeName = "alicloud_sls_store_view"

	// storeViewHTTPRequestTimeout mirrors the log SDK's default per-request
	// HTTP timeout for the context-aware transport installed by this resource.
	storeViewHTTPRequestTimeout = 60 * time.Second

	storeViewIdSeparator = ":"

	// A data view is gone when SLS reports StoreViewNotExist in the project it
	// belongs to. ProjectNotExist is ambiguous: SLS also answers it for a
	// request sent to a region or endpoint that does not host the project, so
	// it only proves the parent project is gone when the request targets the
	// placement the data view was last managed from (see storeViewGone).
	storeViewNotFoundCode       = "StoreViewNotExist"
	storeViewParentNotFoundCode = "ProjectNotExist"
	storeViewAlreadyExistCode   = "StoreViewAlreadyExist"

	// SLS projects live in a single region. The resource remembers the
	// provider region and resolved SLS endpoint that last managed it, so a
	// changed provider configuration is reported instead of being mistaken
	// for a deleted data view or parent project.
	storeViewPlacementKey = "store_view_placement"
)

// storeViewOperationTimeout is the single lifecycle budget of one Create or
// Update operation (write plus read-back). It is a variable so unit tests can
// shrink the budget instead of waiting for the default.
var (
	storeViewOperationTimeout   = 5 * time.Minute
	storeViewProjectNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*[a-z0-9]$`)
	storeViewNamePattern        = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

var (
	_ resource.Resource                = &storeViewResource{}
	_ resource.ResourceWithImportState = &storeViewResource{}
)

func NewStoreViewResource() resource.Resource {
	return &storeViewResource{}
}

type storeViewResource struct {
	fwadapt.ResourceBase
}

type storeViewResourceModel struct {
	Id            types.String     `tfsdk:"id"`
	ProjectName   types.String     `tfsdk:"project_name"`
	StoreViewName types.String     `tfsdk:"store_view_name"`
	StoreType     types.String     `tfsdk:"store_type"`
	Stores        []storeViewModel `tfsdk:"stores"`
}

type storeViewModel struct {
	Project   types.String `tfsdk:"project"`
	StoreName types.String `tfsdk:"store_name"`
	Query     types.String `tfsdk:"query"`
}

func (r *storeViewResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = storeViewTypeName
}

func (r *storeViewResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Simple Log Service (SLS) data view (StoreView) resource. A data view presents the logstores or metricstores of one or more projects as a single queryable view; it belongs to the project given by `project_name`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The resource ID in the format of `<project_name>:<store_view_name>`.",
			},
			"project_name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(3, 63),
					stringvalidator.RegexMatches(storeViewProjectNamePattern, "The project name can contain only lowercase letters, digits and hyphens (-), and must start and end with a lowercase letter or digit."),
				},
				Description: "The name of the SLS project that owns the data view. The project must already exist. The name must be 3 to 63 characters long, contain only lowercase letters, digits and hyphens (-), and start and end with a lowercase letter or digit. Changing this creates a new data view.",
			},
			"store_view_name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(3, 62),
					stringvalidator.RegexMatches(storeViewNamePattern, "The data view name must start with a lowercase letter and can contain only lowercase letters, digits and underscores (_)."),
				},
				Description: "The name of the data view. The name must be 3 to 62 characters long, start with a lowercase letter, and contain only lowercase letters, digits and underscores (_). Changing this creates a new data view.",
			},
			"store_type": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(sls.STORE_VIEW_STORE_TYPE_LOGSTORE, sls.STORE_VIEW_STORE_TYPE_METRICSTORE),
				},
				Description: "The type of the underlying stores, valid values are `logstore` and `metricstore`. All entries of `stores` must reference stores of this type. Changing this creates a new data view.",
			},
		},
		Blocks: map[string]schema.Block{
			"stores": schema.ListNestedBlock{
				// The provider serves protocol version 5, which cannot carry a
				// NestedAttribute; the list is declared as a block so nested
				// attributes can keep their Optional marker.
				Description: "The logstores or metricstores aggregated by the data view. At least one store must be configured. See [`stores`](#stores) below.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"project": schema.StringAttribute{
							Required: true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(3, 63),
								stringvalidator.RegexMatches(storeViewProjectNamePattern, "The project name can contain only lowercase letters, digits and hyphens (-), and must start and end with a lowercase letter or digit."),
							},
							Description: "The name of the project that owns the referenced store. The name must be 3 to 63 characters long, contain only lowercase letters, digits and hyphens (-), and start and end with a lowercase letter or digit.",
						},
						"store_name": schema.StringAttribute{
							Required:    true,
							Description: "The name of the referenced logstore or metricstore. The store type must match `store_type`.",
						},
						"query": schema.StringAttribute{
							Optional:    true,
							Description: "The query statement applied when the store is read through the data view, for example `*`. If omitted, the store is read without an extra query condition.",
						},
					},
				},
			},
		},
	}
}

// ConfigValidators rejects a configuration without any stores block at plan
// time. A block cannot declare a minimum item count, and the provider serves
// protocol 5, where the list cannot be declared as a nested attribute.
func (r *storeViewResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{storeViewStoresRequiredValidator{}}
}

var _ resource.ConfigValidator = storeViewStoresRequiredValidator{}

type storeViewStoresRequiredValidator struct{}

func (v storeViewStoresRequiredValidator) Description(context.Context) string {
	return "At least one stores block must be configured."
}

func (v storeViewStoresRequiredValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v storeViewStoresRequiredValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var stores types.List
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("stores"), &stores)...)
	if resp.Diagnostics.HasError() || stores.IsUnknown() {
		return
	}
	if stores.IsNull() || len(stores.Elements()) == 0 {
		resp.Diagnostics.AddAttributeError(path.Root("stores"), "Missing stores block", "At least one stores block must be configured.")
	}
}

func (r *storeViewResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan storeViewResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(plan.Stores) == 0 {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", storeViewTypeName), "at least one stores block must be configured")
		return
	}

	project := plan.ProjectName.ValueString()
	name := plan.StoreViewName.ValueString()

	opCtx, cancel := context.WithTimeout(ctx, storeViewOperationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	var writeTracker storeViewWriteTracker
	placement, _, err := r.call(opCtx, deadline, helper.NonIdempotentWritePolicy(), nil, &writeTracker, func(client *sls.Client) (interface{}, error) {
		return nil, client.CreateStoreView(project, &sls.StoreView{
			Name:      name,
			StoreType: plan.StoreType.ValueString(),
			Stores:    expandStoreViewStores(plan.Stores),
		})
	})
	if err != nil {
		if isStoreViewAlreadyExist(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s", storeViewTypeName),
				fmt.Sprintf("project %q, data view %q: %s. The existing data view was not adopted; import it with `terraform import` using the ID %q to manage it, or remove it before retrying.", project, name, err, project+storeViewIdSeparator+name),
			)
			return
		}
		if !storeViewCreateRecoveryAllowed(&writeTracker) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s", storeViewTypeName),
				fmt.Sprintf("project %q, data view %q: %s", project, name, err),
			)
			return
		}
		// Only an uncertain write is eligible for recovery. The detached read
		// retains the original deadline.
		readCtx, readCancel := context.WithDeadline(context.WithoutCancel(ctx), deadline)
		defer readCancel()
		if readState, readPlacement, readErr := r.refresh(readCtx, deadline, project, name, plan.Stores, nil); readErr == nil {
			if storeViewStateMatchesPlan(plan, readState) {
				resp.Diagnostics.AddWarning(
					fmt.Sprintf("Adopted existing %s after create error", storeViewTypeName),
					fmt.Sprintf("CreateStoreView returned %s, but the data view %s:%s exists; it was adopted into state.", err, project, name),
				)
				resp.Diagnostics.Append(resp.State.Set(ctx, readState)...)
				if resp.Diagnostics.HasError() {
					return
				}
				if resp.Private != nil {
					resp.Diagnostics.Append(writeStoreViewPlacement(ctx, resp.Private, readPlacement)...)
				}
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s", storeViewTypeName),
				fmt.Sprintf("project %q, data view %q: %s. A data view with this ID already exists but its store type or stores differ from the configuration; destroy it or import it with `terraform import` using the ID %q to manage the existing view instead.", project, name, err, project+storeViewIdSeparator+name),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", storeViewTypeName),
			fmt.Sprintf("project %q, data view %q: %s. CreateStoreView is not idempotent; if the request reached the server the data view may already exist, in which case import it with `terraform import` using the ID %q before retrying.", project, name, err, project+storeViewIdSeparator+name),
		)
		return
	}

	// The remote data view exists from here on. Persist its identity before the
	// read-back so a read failure leaves Terraform managing the created object
	// instead of orphaning it.
	state := plan
	state.Id = types.StringValue(project + storeViewIdSeparator + name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if resp.Private != nil {
		resp.Diagnostics.Append(writeStoreViewPlacement(ctx, resp.Private, placement)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	readCtx, readCancel := context.WithDeadline(context.WithoutCancel(ctx), deadline)
	defer readCancel()
	readState, readPlacement, err := r.refresh(readCtx, deadline, project, name, plan.Stores, placement)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after creation", storeViewTypeName),
			fmt.Sprintf("project %q, data view %q: %s", project, name, err),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, readState)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if resp.Private != nil {
		resp.Diagnostics.Append(writeStoreViewPlacement(ctx, resp.Private, readPlacement)...)
	}
}

func (r *storeViewResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state storeViewResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	project, name, err := parseStoreViewId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", storeViewTypeName), err.Error())
		return
	}

	recorded, diags := readStoreViewPlacement(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, storeViewOperationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	readState, current, err := r.refresh(opCtx, deadline, project, name, state.Stores, recorded)
	if err != nil {
		var mismatch *storeViewPlacementMismatchError
		switch {
		case errors.As(err, &mismatch):
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: provider region or endpoint mismatch", storeViewTypeName), mismatch.Error())
		case storeViewGone(err, recorded, current):
			resp.State.RemoveResource(ctx)
		case isStoreViewParentNotFound(err):
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: cannot verify the parent project is gone", storeViewTypeName),
				storeViewUnverifiableParentError(project, name, err),
			)
		default:
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s", storeViewTypeName),
				fmt.Sprintf("project %q, data view %q: %s", project, name, err),
			)
		}
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, readState)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if resp.Private != nil {
		resp.Diagnostics.Append(writeStoreViewPlacement(ctx, resp.Private, current)...)
	}
}

func (r *storeViewResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state storeViewResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(plan.Stores) == 0 {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", storeViewTypeName), "at least one stores block must be configured")
		return
	}

	project, name, err := parseStoreViewId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", storeViewTypeName), err.Error())
		return
	}

	recorded, diags := readStoreViewPlacement(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, storeViewOperationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// UpdateStoreView replaces the whole object: store_type is resent even
	// though it is ForceNew, and every store entry is resent.
	_, _, err = r.call(opCtx, deadline, helper.DefaultWritePolicy(), recorded, nil, func(client *sls.Client) (interface{}, error) {
		return nil, client.UpdateStoreView(project, &sls.StoreView{
			Name:      name,
			StoreType: plan.StoreType.ValueString(),
			Stores:    expandStoreViewStores(plan.Stores),
		})
	})
	if err != nil {
		var mismatch *storeViewPlacementMismatchError
		if errors.As(err, &mismatch) {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: provider region or endpoint mismatch", storeViewTypeName), mismatch.Error())
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s", storeViewTypeName),
			fmt.Sprintf("project %q, data view %q: %s", project, name, err),
		)
		return
	}

	// The update already committed, so the read-back keeps the operation's
	// remaining budget without inheriting parent cancellation.
	readCtx, readCancel := context.WithDeadline(context.WithoutCancel(ctx), deadline)
	defer readCancel()
	readState, current, err := r.refresh(readCtx, deadline, project, name, plan.Stores, recorded)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update", storeViewTypeName),
			fmt.Sprintf("project %q, data view %q: %s", project, name, err),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, readState)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if resp.Private != nil {
		resp.Diagnostics.Append(writeStoreViewPlacement(ctx, resp.Private, current)...)
	}
}

func (r *storeViewResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state storeViewResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	project, name, err := parseStoreViewId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", storeViewTypeName), err.Error())
		return
	}

	recorded, diags := readStoreViewPlacement(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, storeViewOperationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	current, _, err := r.call(opCtx, deadline, helper.DefaultWritePolicy(), recorded, nil, func(client *sls.Client) (interface{}, error) {
		return nil, client.DeleteStoreView(project, name)
	})
	if err != nil {
		var mismatch *storeViewPlacementMismatchError
		switch {
		case errors.As(err, &mismatch):
			resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: provider region or endpoint mismatch", storeViewTypeName), mismatch.Error())
		case storeViewGone(err, recorded, current):
			// The remote view is gone; drop it from state explicitly instead of
			// relying only on the successful Delete response.
			resp.State.RemoveResource(ctx)
		case isStoreViewParentNotFound(err):
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: cannot verify the parent project is gone", storeViewTypeName),
				storeViewUnverifiableParentError(project, name, err),
			)
		default:
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s", storeViewTypeName),
				fmt.Sprintf("project %q, data view %q: %s", project, name, err),
			)
		}
		return
	}
	resp.State.RemoveResource(ctx)
}

func (r *storeViewResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	project, name, err := parseStoreViewId(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Importing %s", storeViewTypeName), err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_name"), project)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("store_view_name"), name)...)
	// Record the importing provider placement so the read that follows the
	// import treats not-found responses from this placement as authoritative.
	if resp.Private == nil {
		return
	}
	_, placementErr := r.Meta().WithLogClientContext(ctx, func(client *sls.Client) (interface{}, error) {
		resp.Diagnostics.Append(writeStoreViewPlacement(ctx, resp.Private, r.currentPlacement(client))...)
		return nil, nil
	})
	if placementErr != nil {
		// The import read reports the real endpoint or credential error.
		return
	}
}

// refresh reads the data view and maps it onto the resource model. prior keeps
// the configured representation of the store list (explicit empty query and
// configured order) when the API does not echo those details. It also returns
// the placement the request was sent from.
func (r *storeViewResource) refresh(ctx context.Context, deadline time.Time, project, name string, prior []storeViewModel, recorded *storeViewPlacement) (*storeViewResourceModel, *storeViewPlacement, error) {
	current, raw, err := r.call(ctx, deadline, helper.DefaultReadPolicy(), recorded, nil, func(client *sls.Client) (interface{}, error) {
		return client.GetStoreView(project, name)
	})
	if err != nil {
		return nil, current, err
	}
	object, _ := raw.(*sls.StoreView)
	if object == nil {
		return nil, current, fmt.Errorf("GetStoreView returned no data for project %q, data view %q", project, name)
	}

	return &storeViewResourceModel{
		Id:            types.StringValue(project + storeViewIdSeparator + name),
		ProjectName:   types.StringValue(project),
		StoreViewName: types.StringValue(name),
		StoreType:     types.StringValue(object.StoreType),
		Stores:        flattenStoreViewStores(object.Stores, prior),
	}, current, nil
}

// storeViewCallResult carries one attempt's placement and response so the retry
// executor hands them back through its own return value instead of a variable
// shared with the attempt goroutine (which may still be running after a
// cancelled context returns).
type storeViewCallResult struct {
	placement *storeViewPlacement
	raw       interface{}
}

// call runs one SLS StoreView request under the given retry policy, spending
// only the remaining budget of the enclosing operation deadline. The log SDK
// performs no retries of its own, so this is the single retry layer. It
// returns the placement the request ran from and refuses to send the request
// when the current provider region or endpoint differs from the placement
// recorded in state: an SLS data view is reachable only from the region that
// hosts its parent project, and a request sent elsewhere would answer 404
// ProjectNotExist or act on an unrelated project with the same name.
//
// The log SDK builds every HTTP request with http.NewRequest (no context) and
// runs it while holding the client mutex. To let cancellation and the operation
// deadline reach the actual transfer, each attempt runs under a copy of the
// log client whose transport binds the request to ctx; the shared client is
// restored before the mutex is released.
func (r *storeViewResource) call(ctx context.Context, deadline time.Time, policy helper.RetryPolicy, recorded *storeViewPlacement, writeTracker *storeViewWriteTracker, do func(*sls.Client) (interface{}, error)) (*storeViewPlacement, interface{}, error) {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return nil, nil, context.DeadlineExceeded
	}
	result, err := helper.RetryWithPolicy(ctx, remaining, policy, func() (storeViewCallResult, error) {
		if err := ctx.Err(); err != nil {
			return storeViewCallResult{}, err
		}
		var placement *storeViewPlacement
		raw, err := r.Meta().WithLogClientContext(ctx, func(client *sls.Client) (interface{}, error) {
			placement = r.currentPlacement(client)
			if recorded != nil && !recorded.matches(placement) {
				return nil, &storeViewPlacementMismatchError{recorded: recorded, current: placement}
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			previousHTTPClient := client.HTTPClient
			client.HTTPClient = storeViewHTTPClient(ctx, previousHTTPClient, writeTracker)
			defer func() { client.HTTPClient = previousHTTPClient }()
			return do(client)
		})
		normalized := normalizeStoreViewError(err)
		if writeTracker != nil {
			writeTracker.complete(normalized)
		}
		return storeViewCallResult{placement: placement, raw: raw}, normalized
	})
	return result.placement, result.raw, err
}

// storeViewHTTPClient returns a copy of base whose transport binds every
// request to ctx. The log SDK creates requests without a context, so without
// this wrapper a cancelled operation would leave the HTTP transfer (and the
// shared SLS client mutex it holds) running after the retry loop returned.
func storeViewHTTPClient(ctx context.Context, base *http.Client, writeTracker *storeViewWriteTracker) *http.Client {
	client := http.Client{Timeout: storeViewHTTPRequestTimeout}
	transport := http.RoundTripper(http.DefaultTransport)
	if base != nil {
		client = *base
		if base.Transport != nil {
			transport = base.Transport
		}
	}
	client.Transport = storeViewContextTransport{ctx: ctx, base: transport, writeTracker: writeTracker}
	return &client
}

type storeViewWriteTracker struct {
	started        atomic.Bool
	outcomeUnknown atomic.Bool
}

func (t *storeViewWriteTracker) complete(err error) {
	// A success must stay recoverable until RetryWithPolicy has received its
	// result; otherwise cancellation in that handoff window can orphan the view.
	if t.started.Load() && err != nil {
		t.outcomeUnknown.Store(storeViewWriteOutcomeUnknown(err))
	}
}

type storeViewContextTransport struct {
	ctx          context.Context
	base         http.RoundTripper
	writeTracker *storeViewWriteTracker
}

func (t storeViewContextTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.ctx.Err(); err != nil {
		return nil, err
	}
	if t.writeTracker != nil {
		t.writeTracker.started.Store(true)
		t.writeTracker.outcomeUnknown.Store(true)
	}
	return t.base.RoundTrip(req.WithContext(t.ctx))
}

func (r *storeViewResource) currentPlacement(client *sls.Client) *storeViewPlacement {
	region := ""
	if meta := r.Meta(); meta != nil {
		region = meta.RegionId
		if region == "" {
			region = string(meta.Region)
		}
	}
	endpoint := ""
	if client != nil {
		endpoint = client.Endpoint
	}
	return &storeViewPlacement{Region: region, Endpoint: endpoint}
}

func expandStoreViewStores(models []storeViewModel) []*sls.StoreViewStore {
	stores := make([]*sls.StoreViewStore, 0, len(models))
	for _, model := range models {
		stores = append(stores, &sls.StoreViewStore{
			Project:   model.Project.ValueString(),
			StoreName: model.StoreName.ValueString(),
			Query:     model.Query.ValueString(),
		})
	}
	return stores
}

// flattenStoreViewStores maps the API response onto the model and keeps the
// configured representation where the API cannot distinguish it: an empty query
// is omitted by the API, so a query explicitly configured as "" is restored
// from the entry with the same project and store name. When the remote list
// still matches the prior entries, the configured order is kept so a
// server-side reorder does not produce a permanent diff; any other difference
// is reported in the server order as drift.
func flattenStoreViewStores(stores []*sls.StoreViewStore, prior []storeViewModel) []storeViewModel {
	models := make([]storeViewModel, 0, len(stores))
	for _, store := range stores {
		if store == nil {
			continue
		}
		query := types.StringNull()
		if store.Query != "" {
			query = types.StringValue(store.Query)
		}
		models = append(models, storeViewModel{
			Project:   types.StringValue(store.Project),
			StoreName: types.StringValue(store.StoreName),
			Query:     query,
		})
	}

	if len(prior) != len(models) {
		return models
	}
	// Match exact entries first (identity plus query equivalence) so duplicate
	// project/store_name pairs with different queries cannot be cross-paired
	// when the server reorders them; identity alone is a fallback.
	used := make([]bool, len(models))
	ordered := make([]storeViewModel, len(prior))
	remaining := make([]bool, len(prior))
	for i := range prior {
		remaining[i] = true
	}
	for i, previous := range prior {
		for j, remote := range models {
			if used[j] || !remote.Project.Equal(previous.Project) || !remote.StoreName.Equal(previous.StoreName) || !storeViewQueryEqual(remote.Query, previous.Query) {
				continue
			}
			used[j] = true
			remaining[i] = false
			ordered[i] = storeViewPreserveQuery(remote, previous)
			break
		}
	}
	for i, previous := range prior {
		if !remaining[i] {
			continue
		}
		found := false
		for j, remote := range models {
			if used[j] || !remote.Project.Equal(previous.Project) || !remote.StoreName.Equal(previous.StoreName) {
				continue
			}
			used[j] = true
			ordered[i] = storeViewPreserveQuery(remote, previous)
			found = true
			break
		}
		if !found {
			return models
		}
	}
	return ordered
}

// storeViewQueryEqual treats an unset query and an explicit empty string as
// equivalent: the API omits an empty query, so both mean "no query".
func storeViewQueryEqual(left, right types.String) bool {
	if left.IsUnknown() || right.IsUnknown() {
		return false
	}
	if left.IsNull() || right.IsNull() {
		return left.ValueString() == "" && right.ValueString() == ""
	}
	return left.Equal(right)
}

// storeViewPreserveQuery keeps an explicitly configured empty query when the
// API omits it, because the configured form is what the plan compares against.
func storeViewPreserveQuery(remote, previous storeViewModel) storeViewModel {
	if remote.Query.IsNull() && !previous.Query.IsNull() && !previous.Query.IsUnknown() && previous.Query.ValueString() == "" {
		remote.Query = previous.Query
	}
	return remote
}

// storeViewStateMatchesPlan reports whether an existing remote view read back
// after a failed Create describes the same object the plan asked for, so an
// unrelated view with the same name is never adopted silently.
func storeViewStateMatchesPlan(plan storeViewResourceModel, remote *storeViewResourceModel) bool {
	if remote == nil || !plan.StoreType.Equal(remote.StoreType) {
		return false
	}
	if len(plan.Stores) != len(remote.Stores) {
		return false
	}
	for i := range plan.Stores {
		if !plan.Stores[i].Project.Equal(remote.Stores[i].Project) ||
			!plan.Stores[i].StoreName.Equal(remote.Stores[i].StoreName) ||
			!storeViewQueryEqual(plan.Stores[i].Query, remote.Stores[i].Query) {
			return false
		}
	}
	return true
}

func parseStoreViewId(id string) (string, string, error) {
	parts := strings.Split(id, storeViewIdSeparator)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("expected resource ID in the format of <project_name>:<store_view_name>, got %q", id)
	}
	project, name := parts[0], parts[1]
	if len(project) < 3 || len(project) > 63 || !storeViewProjectNamePattern.MatchString(project) {
		return "", "", fmt.Errorf("invalid project name %q: must be 3 to 63 characters of lowercase letters, digits and hyphens, and must start and end with a lowercase letter or digit", project)
	}
	if len(name) < 3 || len(name) > 62 || !storeViewNamePattern.MatchString(name) {
		return "", "", fmt.Errorf("invalid data view name %q: must be 3 to 62 characters of lowercase letters, digits and underscores, and must start with a lowercase letter", name)
	}
	return project, name, nil
}

// normalizeStoreViewError converts an SLS SDK error into the shared
// aliyungo *common.Error shape so the shared retry classifier can consume the
// HTTP status, business code and message together (throttling and
// ServiceUnavailable codes on HTTP 400/403 must retry like 429/5xx). The raw
// SDK error is kept when it does not match a known SLS type.
func normalizeStoreViewError(err error) error {
	if err == nil {
		return nil
	}
	var apiErr *sls.Error
	if errors.As(err, &apiErr) {
		return &common.Error{
			ErrorResponse: common.ErrorResponse{
				Response: common.Response{RequestId: apiErr.RequestID},
				Code:     apiErr.Code,
				Message:  apiErr.Message,
			},
			StatusCode: int(apiErr.HTTPCode),
		}
	}
	var badResponse *sls.BadResponseError
	if errors.As(err, &badResponse) {
		return &common.Error{
			ErrorResponse: common.ErrorResponse{
				Code:    "BadResponse",
				Message: badResponse.ErrorMessage,
			},
			StatusCode: badResponse.HTTPCode,
		}
	}
	return err
}

// storeViewPlacement is the provider region and resolved SLS endpoint that
// last managed a data view. It is kept in resource private state so a later
// read can tell a modified provider configuration apart from a deleted parent
// project.
type storeViewPlacement struct {
	Region   string `json:"region"`
	Endpoint string `json:"endpoint"`
}

func (p *storeViewPlacement) matches(other *storeViewPlacement) bool {
	if p == nil || other == nil {
		return false
	}
	return p.Region == other.Region && p.Endpoint == other.Endpoint
}

func describeStoreViewPlacement(p *storeViewPlacement) string {
	region := "unknown"
	endpoint := "unknown"
	if p != nil {
		if p.Region != "" {
			region = p.Region
		}
		if p.Endpoint != "" {
			endpoint = p.Endpoint
		}
	}
	return fmt.Sprintf("region %q at endpoint %q", region, endpoint)
}

// storeViewPlacementMismatchError is returned before any request is sent when
// the provider region or endpoint differs from the recorded placement.
type storeViewPlacementMismatchError struct {
	recorded *storeViewPlacement
	current  *storeViewPlacement
}

func (e *storeViewPlacementMismatchError) Error() string {
	return fmt.Sprintf(
		"provider region or endpoint mismatch: the data view was last managed through %s, but the current provider resolves to %s. SLS projects live in a single region, so a request sent to another region or endpoint can answer 404 ProjectNotExist while the data view still exists in its own region; no request was sent and the resource state is kept. Restore the provider region and endpoint recorded for this data view.",
		describeStoreViewPlacement(e.recorded),
		describeStoreViewPlacement(e.current),
	)
}

type storeViewPlacementReader interface {
	GetKey(context.Context, string) ([]byte, diag.Diagnostics)
}

type storeViewPlacementWriter interface {
	SetKey(context.Context, string, []byte) diag.Diagnostics
}

func decodeStoreViewPlacement(raw []byte) (*storeViewPlacement, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var placement storeViewPlacement
	if err := json.Unmarshal(raw, &placement); err != nil {
		return nil, fmt.Errorf("decoding the recorded store view region and endpoint: %w", err)
	}
	return &placement, nil
}

func readStoreViewPlacement(ctx context.Context, private storeViewPlacementReader) (*storeViewPlacement, diag.Diagnostics) {
	if private == nil {
		return nil, nil
	}
	raw, diags := private.GetKey(ctx, storeViewPlacementKey)
	if diags.HasError() || len(raw) == 0 {
		return nil, diags
	}
	placement, err := decodeStoreViewPlacement(raw)
	if err != nil {
		diags.AddError("Decoding recorded store view placement", err.Error())
		return nil, diags
	}
	return placement, diags
}

func writeStoreViewPlacement(ctx context.Context, private storeViewPlacementWriter, placement *storeViewPlacement) diag.Diagnostics {
	if private == nil || placement == nil {
		return nil
	}
	raw, err := json.Marshal(placement)
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError("Encoding store view placement", err.Error())
		return diags
	}
	return private.SetKey(ctx, storeViewPlacementKey, raw)
}

// storeViewUnverifiableParentError explains a ProjectNotExist response that
// cannot be trusted because the state has no placement to compare against.
func storeViewUnverifiableParentError(project, name string, err error) string {
	return fmt.Sprintf(
		"project %q, data view %q returned %s, but this state records no provider region and endpoint for the data view. SLS also answers 404 ProjectNotExist for a request sent to a region that does not host the project, so Terraform cannot prove the parent project was deleted instead of the provider region or endpoint being wrong; the resource state is kept. Verify the provider region and endpoint; if the parent project was deleted, remove the resource from state with `terraform state rm` and re-import it if needed.",
		project, name, err)
}

func storeViewCreateRecoveryAllowed(tracker *storeViewWriteTracker) bool {
	return tracker != nil && tracker.started.Load() && tracker.outcomeUnknown.Load()
}

func storeViewWriteOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx:
		return true
	default:
		return false
	}
}

func isStoreViewAlreadyExist(err error) bool {
	var apiErr *common.Error
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusBadRequest && apiErr.Code == storeViewAlreadyExistCode
}

func isStoreViewNotFound(err error) bool {
	return isStoreViewErrorCode(err, storeViewNotFoundCode)
}

func isStoreViewParentNotFound(err error) bool {
	return isStoreViewErrorCode(err, storeViewParentNotFoundCode)
}

func isStoreViewErrorCode(err error, code string) bool {
	var apiErr *common.Error
	if !errors.As(err, &apiErr) {
		return false
	}
	return apiErr.StatusCode == http.StatusNotFound && apiErr.Code == code
}

// storeViewGone reports whether a not-found response proves the data view no
// longer exists. A 404 StoreViewNotExist identifies the data view itself and
// always means it is gone (a request from a different placement is rejected
// before it is sent). A 404 ProjectNotExist can also answer a request sent to
// a region that does not host the project, so it proves the parent project is
// gone only when the answer comes from the placement the data view was last
// managed from.
func storeViewGone(err error, recorded, current *storeViewPlacement) bool {
	if isStoreViewNotFound(err) {
		return true
	}
	if isStoreViewParentNotFound(err) {
		return recorded != nil && current != nil && recorded.matches(current)
	}
	return false
}
