// Package cdn. Handwritten framework resource for alicloud_cdn_preload_object_cache.
// The resource submits one CDN object-cache preload task (PushObjectCache) and tracks it
// through DescribeRefreshTaskById until it completes. The API family exposes no update
// and no cancel for preload tasks, so every writable attribute is ForceNew, update only
// refreshes the tracked task, and delete removes the task from Terraform state: the
// preload itself keeps warming the CDN nodes until the content expires per the domain's
// caching rules.
package cdn

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const cdnPreloadObjectCacheTypeName = "alicloud_cdn_preload_object_cache"

// cdnPreloadObjectCacheCreateTimeout is the default create timeout: the submit itself is
// fast, but a preload with L2 warming can take many minutes to finish on the CDN nodes.
const cdnPreloadObjectCacheCreateTimeout = 60 * time.Minute

var (
	_ resource.Resource                = &cdnPreloadObjectCacheResource{}
	_ resource.ResourceWithImportState = &cdnPreloadObjectCacheResource{}
)

func NewCdnPreloadObjectCacheResource() resource.Resource {
	return &cdnPreloadObjectCacheResource{}
}

type cdnPreloadObjectCacheResource struct {
	fwadapt.ResourceBase
}

type cdnPreloadObjectCacheResourceModel struct {
	Id           types.String   `tfsdk:"id"`
	Timeouts     timeouts.Value `tfsdk:"timeouts"`
	ObjectPath   types.String   `tfsdk:"object_path"`
	Area         types.String   `tfsdk:"area"`
	L2Preload    types.Bool     `tfsdk:"l2_preload"`
	Status       types.String   `tfsdk:"status"`
	Process      types.String   `tfsdk:"process"`
	CreationTime types.String   `tfsdk:"creation_time"`
}

func (r *cdnPreloadObjectCacheResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = cdnPreloadObjectCacheTypeName
}

func (r *cdnPreloadObjectCacheResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Submits one CDN object-cache preload task and tracks it until completion. A preload task cannot be updated or canceled after submission: changing any argument replaces the task, and removing the resource from the configuration only drops it from Terraform state while the preload keeps running on the CDN nodes.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the preload task in Terraform. It is the task id returned by PushObjectCache.",
				// The id keeps UseStateForUnknown — unlike the volatile live-row
				// attributes below, it is stable identity that Update re-writes
				// unchanged, so carrying it into the update plan is consistent.
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"object_path": schema.StringAttribute{
				Required:    true,
				Description: "The path of the origin content to preload onto the CDN nodes. The value is a file URL (`http://example.com/example/file01.file`); one path is preloaded per task and up to 1000 URLs can be submitted per day per account.",
				PlanModifiers: []planmodifier.String{
					// Declared before RequiresReplace so the replacement check
					// runs on the normalized value: the echo normalization must
					// win over the replace decision, not compete with it.
					preloadObjectCacheEchoPlanModifier{},
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					// PushObjectCache also accepts a newline-separated batch of
					// paths, but such a submission answers a comma-separated list
					// of task ids: this resource tracks exactly one task id and
					// cannot follow the batch. Reject the batch form at plan time
					// so the tasks are never submitted half-managed.
					stringvalidator.RegexMatches(regexp.MustCompile(`^[^\n\r]+$`),
						"object_path accepts exactly one URL per resource; the newline-separated batch form of PushObjectCache is not supported here, submit one alicloud_cdn_preload_object_cache resource per path (use `count` or `for_each` for multiple paths)"),
				},
			},
			"area": schema.StringAttribute{
				Optional:    true,
				Description: "The region whose CDN nodes the content is preloaded onto. Valid values: `domestic` (only the Chinese mainland) and `overseas` (worldwide except the Chinese mainland). Omitted, the content is preloaded onto the nodes of the CDN acceleration region configured for the domain. Changing this creates a new preload task.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("domestic", "overseas"),
				},
			},
			// No Computed/Default: the task APIs never answer l2_preload, so an unset
			// (null) value must stay null in the state. A schema default would apply
			// false to a null import state and plan a replacement right after import.
			"l2_preload": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to also preload the content onto the L2 CDN nodes. Omitted, only the L1 CDN nodes are preloaded. Changing this creates a new preload task.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the preload task. Valid values: `Complete`, `Refreshing` (executing), `Timeout` (not executed in time), `Canceled` and `Failed`. The resource creation waits for `Complete`.",
				// Deliberately no UseStateForUnknown (the F-03 pattern fixed on the
				// refresh side, discussion 267931605): the value is the live task
				// status Update re-reads and writes back. With the modifier, a
				// timeouts-only update carries the stale state value into the plan
				// while Update writes the fresh row value, and the framework rejects
				// that difference as "Provider produced inconsistent result after
				// apply". Leaving the attribute unknown in the update plan lets
				// Update write the live value.
			},
			"process": schema.StringAttribute{
				Computed:    true,
				Description: "The progress of the preload task, in percent (for example `100%`).",
				// Same live-row volatility as status above: no UseStateForUnknown,
				// so a timeouts-only update accepts the freshly read progress (the
				// F-03 pattern fixed on the refresh side, discussion 267931605).
			},
			"creation_time": schema.StringAttribute{
				Computed:    true,
				Description: "The creation time of the preload task.",
				// Same live-row volatility as status above: no UseStateForUnknown,
				// so a timeouts-only update accepts the freshly read creation time
				// (the F-03 pattern fixed on the refresh side, discussion 267931605).
			},
		},
	}
}

func (r *cdnPreloadObjectCacheResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan cdnPreloadObjectCacheResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, cdnPreloadObjectCacheCreateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the whole create: the submit, every task query and the
	// completion wait all spend from it, and no query keeps retrying once it expired.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	area := ""
	if !plan.Area.IsNull() && !plan.Area.IsUnknown() {
		area = plan.Area.ValueString()
	}
	service := newPreloadObjectCacheService(r.Meta())
	id, err := service.submitPreloadObjectCache(opCtx, plan.ObjectPath.ValueString(), area, plan.L2Preload.ValueBool(), time.Until(preloadObjectCacheDeadlineOf(opCtx)))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling PushObjectCache", cdnPreloadObjectCacheTypeName),
			errs.WrapErrorf(err, "Creating %s: calling PushObjectCache", cdnPreloadObjectCacheTypeName).Error(),
		)
		return
	}

	// Persist the task identity before the completion wait so a cancelled wait still
	// leaves a trackable task id in the state instead of an empty resource.
	trackedPlan := plan
	trackedPlan.Id = types.StringValue(id)
	trackedPlan.Status = types.StringNull()
	trackedPlan.Process = types.StringNull()
	trackedPlan.CreationTime = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, trackedPlan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := service.waitPreloadObjectCacheComplete(opCtx, id, plan.ObjectPath.ValueString(), time.Until(preloadObjectCacheDeadlineOf(opCtx)))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for Complete", cdnPreloadObjectCacheTypeName),
			errs.WrapErrorf(err, "Waiting for the CDN preload task %s to complete", id).Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, cdnPreloadObjectCacheState(object, &plan))...)
}

func (r *cdnPreloadObjectCacheResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state cdnPreloadObjectCacheResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := newPreloadObjectCacheService(r.Meta())
	// The task store can share one TaskId between same-second preloads of the same
	// domain, so the row is located by the TaskId+ObjectPath pair, and only a preload
	// row of that pair identifies the task (a refresh task id or row cannot be adopted:
	// that guard lives in preloadObjectCacheSelectRow). A null object_path only occurs
	// right after an import (the id passthrough leaves every other attribute null). An
	// id that still answers preload rows for other object paths fails the read with an
	// explicit error instead of removing the resource (formal-review F-03, discussion
	// 267906124): such an id is live — a same-second sibling share of it — and not the
	// tracked task, so removing the resource would break the task out of the state and
	// the next apply would re-submit it.
	objectPath := ""
	importing := state.ObjectPath.IsNull()
	if !importing {
		objectPath = state.ObjectPath.ValueString()
	}
	object, err := service.describePreloadTask(ctx, state.Id.ValueString(), objectPath)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeRefreshTaskById", cdnPreloadObjectCacheTypeName),
			errs.WrapErrorf(err, "Reading %s: calling DescribeRefreshTaskById", cdnPreloadObjectCacheTypeName).Error(),
		)
		return
	}
	if object == nil {
		if importing {
			// A missing row at import time is an unknown id, not a gone resource:
			// reporting the import failure beats silently importing nothing.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: preload task not found", cdnPreloadObjectCacheTypeName),
				fmt.Sprintf("No CDN task with id %s exists in the task history the API keeps (about 3 days): check the id, or the task already fell out of the window and cannot be imported.", state.Id.ValueString()),
			)
			return
		}
		if !preloadObjectCacheTaskRowMaybeGone(state) {
			// A nil row does not prove the task is gone: a freshly submitted task's
			// row becomes visible in the task store with a delay (the probe behind
			// formal review round 2, F-04, discussion 269466819, first saw its row
			// 13 s after the submit answered the task id), so a read that runs in
			// that gap — the refresh after a cancelled completion wait, or the plan
			// right after the tracked state was persisted — keeps the state, the
			// same pending semantics the completion waiter's placeholder row
			// carries. Removing the resource here would break the task out of the
			// state and the next apply would re-submit it (a duplicate preload and
			// spent quota). Only a row provably outside the task history window is
			// removed (preloadObjectCacheTaskRowMaybeGone).
			resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
			return
		}
		// The task history window is bounded server-side: an id outside it (or whose
		// rows all answer another object type) is a gone resource, and preload leaves
		// nothing behind that Terraform should keep tracking.
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, cdnPreloadObjectCacheState(object, &state))...)
}

// Update only ever follows a timeouts change, because every other argument replaces the
// resource. The task is read back so the refreshes keep the live status, and the new
// timeouts travel with the plan.
func (r *cdnPreloadObjectCacheResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state cdnPreloadObjectCacheResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := newPreloadObjectCacheService(r.Meta())
	object, err := service.describePreloadTask(ctx, state.Id.ValueString(), state.ObjectPath.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling DescribeRefreshTaskById", cdnPreloadObjectCacheTypeName),
			errs.WrapErrorf(err, "Updating %s: calling DescribeRefreshTaskById", cdnPreloadObjectCacheTypeName).Error(),
		)
		return
	}
	if object == nil {
		// Update must answer a non-null state: the framework rejects a null Update
		// state as a provider bug (Missing Resource State After Update), so a task
		// that fell out of the history window fails the update explicitly instead of
		// being removed here. The next Read (plan/refresh) is what removes a gone
		// task from the state.
		//
		// A nil row a freshly submitted task can still produce is not that case
		// (formal review round 2, F-04, discussion 269466819): the row becomes
		// visible in the task store with a delay, and failing the update with the
		// gone-resource error would tell the user to remove a task that exists.
		// Such a pending row keeps the current values — the same semantics Read
		// carries — and the live row value follows on the next refresh. The state
		// written back is the plan (formal review round 3, F-01, discussion
		// 269561310), not the prior state: Update only ever follows a timeouts
		// change, so writing the prior state would drop the planned timeouts from
		// the answer and fail the framework's apply consistency check ("Provider
		// produced inconsistent result after apply"); the plan carries every
		// attribute, and the live row value follows on the next refresh.
		if !preloadObjectCacheTaskRowMaybeGone(state) {
			resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: preload task not found", cdnPreloadObjectCacheTypeName),
			fmt.Sprintf("The CDN preload task %s no longer exists: the server keeps about 3 days of task history, so an id outside the window is a gone resource. Run terraform plan or refresh so Read removes the task from the state, or remove the resource from the configuration.", state.Id.ValueString()),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, cdnPreloadObjectCacheState(object, &plan))...)
}

func (r *cdnPreloadObjectCacheResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// PushObjectCache has no cancel or delete API, so the delete only removes the task
	// from Terraform state: the preload already submitted keeps warming the CDN nodes
	// until the content expires per the domain's caching rules.
	resp.State.RemoveResource(ctx)
}

// ImportState takes the task id, and the Read the framework runs right after is what
// validates the id: the row must exist, must answer ObjectType preload (a refresh task
// id is rejected there), and must resolve to a single object path — several paths share
// one TaskId only when same-second sibling preloads collide, which is an ambiguous
// import the Read reports.
func (r *cdnPreloadObjectCacheResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// preloadObjectCacheEchoPlanModifier normalizes the plan value against the echo
// normalization of the CDN task store (formal-review F-01, discussion 267917381):
// a path submitted without a URL scheme is echoed back with an `http://` prefix,
// and the state of an imported scheme-less task carries that prefixed form. The
// import exception therefore used to plan a replacement on the first apply after
// import even though the configuration did not change — the submitted form and
// the echoed form identify the same task row (preloadObjectCacheObjectPathEchoes),
// so a difference that is only the echoed prefix is normalized away here by
// keeping the state value. Any other difference — host, path, or a scheme the
// configuration actually changed — still differs beyond the prefix and keeps the
// replacement the RequiresReplace modifier plans below this one.
type preloadObjectCacheEchoPlanModifier struct{}

func (m preloadObjectCacheEchoPlanModifier) Description(ctx context.Context) string {
	return "Keeps the prior value when the only difference from the configuration is the URL scheme prefix the API echoes for a scheme-less submission."
}

func (m preloadObjectCacheEchoPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m preloadObjectCacheEchoPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() || req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}
	if preloadObjectCacheObjectPathEchoes(req.PlanValue.ValueString(), req.StateValue.ValueString()) {
		resp.PlanValue = req.StateValue
	}
}

// preloadObjectCacheDeadlineOf returns the deadline of a context carrying one.
func preloadObjectCacheDeadlineOf(ctx context.Context) time.Time {
	deadline, _ := ctx.Deadline()
	return deadline
}

// cdnPreloadObjectCacheState maps a DescribeRefreshTaskById row onto the resource model.
// The row keys are the API response keys; area and l2_preload are not part of any task
// answer, so both carry over from the prior plan or state. object_path also carries over
// from the prior plan or state whenever one is set: the server echoes a scheme-less
// submission with an http:// prefix (formal-review F-01), and storing that echoed value
// would plan a replacement on every apply for a scheme-less configuration — the
// configured value is the identity, and the row echo only identifies the task row (see
// preloadObjectCacheObjectPathEchoes) and fills in the import case, where the echoed
// state it leaves behind is normalized by preloadObjectCacheEchoPlanModifier on the next
// plan. The timeouts block travels the same way.
func cdnPreloadObjectCacheState(object map[string]interface{}, prior *cdnPreloadObjectCacheResourceModel) cdnPreloadObjectCacheResourceModel {
	m := cdnPreloadObjectCacheResourceModel{
		Id:           preloadObjectCacheString(object, "TaskId"),
		ObjectPath:   preloadObjectCacheString(object, "ObjectPath"),
		Area:         types.StringNull(),
		L2Preload:    types.BoolNull(),
		Status:       preloadObjectCacheString(object, "Status"),
		Process:      preloadObjectCacheString(object, "Process"),
		CreationTime: preloadObjectCacheString(object, "CreationTime"),
	}
	if prior != nil {
		m.Timeouts = prior.Timeouts
		m.Area = prior.Area
		m.L2Preload = prior.L2Preload
		if !prior.ObjectPath.IsNull() {
			m.ObjectPath = prior.ObjectPath
		}
	}
	return m
}

// preloadObjectCacheTaskHistoryWindow is how long the CDN task store keeps a
// task row the read can still find — the "about 3 days" of the API docs, with
// a margin under the boundary so a row just inside the window is not judged
// gone by clock skew alone. It bounds the pending-vs-gone decision of
// preloadObjectCacheTaskRowMaybeGone (formal review round 2, F-04, discussion
// 269466819): a nil row is only a gone resource once the tracked task's
// creation time proves it cannot be in the store anymore.
const preloadObjectCacheTaskHistoryWindow = 72 * time.Hour

// preloadObjectCacheTaskRowMaybeGone reports whether a nil task row means the
// tracked preload task is really gone, rather than merely not visible yet
// (formal review round 2, F-04, discussion 269466819). A freshly accepted task
// becomes visible in the task store with a delay — the probe behind the
// finding first saw its row 13 s after the submit answered the task id — so
// the decision leans toward keeping the resource:
//
//   - A state that has never seen the row (status and creation_time both null:
//     the tracked plan Create persists before the completion wait) is a
//     freshly accepted task whose row may simply not be there yet — pending.
//   - A creation time that cannot be parsed (or is missing while the row was
//     seen before) proves nothing either way — pending.
//   - Only a creation time older than the task history window puts the row
//     provably outside the store — gone. A boundary-age row errs pending: the
//     naive layouts below read the clock as UTC, and a few hours of skew only
//     matters near the boundary, where keeping the state is the safe side.
//
// The same predicate guards Update's nil-row branch, so both reads answer a
// not-yet-visible row identically instead of the update telling the user to
// remove a task that exists.
func preloadObjectCacheTaskRowMaybeGone(state cdnPreloadObjectCacheResourceModel) bool {
	if state.Status.IsNull() && state.CreationTime.IsNull() {
		return false
	}
	created, ok := preloadObjectCacheParseCreationTime(state.CreationTime)
	if !ok {
		return false
	}
	return time.Since(created) > preloadObjectCacheTaskHistoryWindow
}

// preloadObjectCacheParseCreationTime parses the creation_time the task rows
// carry into a time.Time. The server reports UTC in the ISO 8601 shape
// `yyyy-MM-ddTHH:mm:ssZ` (the layout time.RFC3339 reads); the lenient layouts
// cover an answer without the zone marker or with a space separator, read as
// UTC the same way. A null, unknown or unparseable value answers false — the
// caller treats it as "cannot prove the row is outside the window".
func preloadObjectCacheParseCreationTime(value types.String) (time.Time, bool) {
	if value.IsNull() || value.IsUnknown() {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05"} {
		if parsed, err := time.Parse(layout, value.ValueString()); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}
