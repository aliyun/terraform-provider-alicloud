package pai

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	resourceLogTypeName = "alicloud_pai_resource_log"
	resourceLogProduct  = "EAS"
	resourceLogVersion  = "2021-07-01"

	// resourceLogStatusReady is the DescribeResourceLog status documented for an enabled
	// delivery ("Status 为 Ready 表示已开启"); the observed disabled status is Inactive.
	resourceLogStatusReady    = "Ready"
	resourceLogStatusInactive = "Inactive"
	resourceLogStatusDeleting = "Deleting"

	resourceLogNotFoundCode = "InvalidResource.NotFound"
)

const (
	resourceLogCreateTimeout = 5 * time.Minute
	resourceLogDeleteTimeout = 5 * time.Minute
	resourceLogReadTimeout   = 1 * time.Minute
	resourceLogPollInterval  = 5 * time.Second
)

var resourceLogSegmentPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

var (
	_ resource.Resource                = &resourceLogResource{}
	_ resource.ResourceWithImportState = &resourceLogResource{}
)

func NewResourceLogResource() resource.Resource {
	return &resourceLogResource{}
}

type resourceLogResource struct {
	fwadapt.ResourceBase
}

type resourceLogResourceModel struct {
	Id          types.String   `tfsdk:"id"`
	ClusterId   types.String   `tfsdk:"cluster_id"`
	ResourceId  types.String   `tfsdk:"resource_id"`
	ProjectName types.String   `tfsdk:"project_name"`
	LogStore    types.String   `tfsdk:"log_store"`
	Status      types.String   `tfsdk:"status"`
	Timeouts    timeouts.Value `tfsdk:"timeouts"`
}

func (r *resourceLogResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = resourceLogTypeName
}

func (r *resourceLogResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	// The service exposes no update API: CreateResourceLog enables the delivery and
	// DeleteResourceLog disables it, so every argument replaces the resource.
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Description: "Provides a PAI Resource Log resource, which enables SLS log delivery for an EAS dedicated resource group.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource, in the format `<cluster_id>:<resource_id>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"cluster_id": schema.StringAttribute{
				Required:      true,
				Description:   "The ID of the region where the EAS resource group resides, for example `cn-hangzhou`. It must match the provider `region`, because the EAS log delivery endpoint is resolved from the provider region.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.RegexMatches(resourceLogSegmentPattern, "must contain only letters, digits, `.`, `_` and `-`"),
				},
			},
			"resource_id": schema.StringAttribute{
				Required:      true,
				Description:   "The ID of the EAS dedicated resource group, for example `eas-r-xxxxxxxx`. You can obtain it with the EAS `ListResources` operation.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.RegexMatches(resourceLogSegmentPattern, "must contain only letters, digits, `.`, `_` and `-`"),
				},
			},
			"project_name": schema.StringAttribute{
				Required:      true,
				Description:   "The name of the SLS project that receives the resource group logs. The project must already exist; the log delivery does not create it.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"log_store": schema.StringAttribute{
				Required:      true,
				Description:   "The name of the SLS Logstore that receives the resource group logs. The Logstore must already exist in `project_name`.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The SLS log delivery status of the resource group. `Ready` means log delivery is enabled and `Inactive` means it is disabled.",
			},
		},
	}
}

func (r *resourceLogResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resourceLogResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, resourceLogCreateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	clusterId := plan.ClusterId.ValueString()
	resourceId := plan.ResourceId.ValueString()
	projectName := plan.ProjectName.ValueString()
	logStore := plan.LogStore.ValueString()
	if clusterId == "" || resourceId == "" || projectName == "" || logStore == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: missing identity or delivery target", resourceLogTypeName),
			"cluster_id, resource_id, project_name and log_store must all be non-empty.",
		)
		return
	}
	if err := resourceLogCheckRegion(r.Meta(), clusterId); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: cluster_id does not match the provider region", resourceLogTypeName),
			err.Error(),
		)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// CreateResourceLog carries no client token. A delivery that is already enabled with
	// the same project and Logstore is adopted instead of failing, so a retried create
	// after an unconfirmed write does not leave a resource that cannot converge.
	current, err := resourceLogGet(opCtx, r.Meta(), clusterId, resourceId, resourceLogReadBudget(opCtx))
	if err != nil {
		if resourceLogNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling DescribeResourceLog", resourceLogTypeName),
				errs.WrapErrorf(err, "the EAS resource group %q in %q or its log delivery was not found, so log delivery cannot be enabled", resourceId, clusterId).Error(),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling DescribeResourceLog", resourceLogTypeName),
			errs.WrapErrorf(err, "checking the current log delivery state of EAS resource group %q in %q", resourceId, clusterId).Error(),
		)
		return
	}

	var object map[string]interface{}
	if resourceLogStatus(current) == resourceLogStatusReady {
		if resourceLogProjectName(current) == projectName && resourceLogLogStore(current) == logStore {
			object = current
		} else {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: log delivery is already enabled", resourceLogTypeName),
				fmt.Sprintf("EAS resource group %q in %q already delivers logs to project %q and Logstore %q. Import it to manage the existing delivery, or disable it before enabling a different target.", resourceId, clusterId, resourceLogProjectName(current), resourceLogLogStore(current)),
			)
			return
		}
	}

	if object == nil {
		if _, err := resourceLogCreate(opCtx, r.Meta(), clusterId, resourceId, projectName, logStore, time.Until(deadline)); err != nil {
			// The write result can be unknown; re-read the delivery before reporting the
			// failure so an accepted request is kept in state instead of becoming an orphan.
			// The lookup uses the parent context: opCtx may be the very deadline that
			// failed the write, so reusing it would make the read fail immediately.
			reconciled, getErr := resourceLogGet(ctx, r.Meta(), clusterId, resourceId, resourceLogReadTimeout)
			if getErr == nil && resourceLogTargetMatches(reconciled, projectName, logStore) && !resourceLogClosed(reconciled) {
				if resourceLogStatus(reconciled) == resourceLogStatusReady {
					object = reconciled
				} else {
					// The write was accepted and the delivery exists for the planned target, but
					// it has not reached Ready yet; keep the identity so refresh/destroy reconcile it.
					resp.Diagnostics.Append(resp.State.Set(ctx, resourceLogKnownState(clusterId, resourceId, plan))...)
					resp.Diagnostics.AddError(
						fmt.Sprintf("Creating %s: the enable request was accepted but log delivery is not Ready", resourceLogTypeName),
						errs.WrapErrorf(err, "EAS resource group %q in %q reports status %q for project %q and Logstore %q; the resource identity is kept in state so the next refresh or destroy reconciles it", resourceId, clusterId, resourceLogStatus(reconciled), projectName, logStore).Error(),
					)
					return
				}
			} else {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: calling CreateResourceLog", resourceLogTypeName),
					errs.WrapErrorf(err, "enabling SLS log delivery for EAS resource group %q in %q", resourceId, clusterId).Error(),
				)
				return
			}
		}
	}

	if object == nil {
		object, err = resourceLogWaitForStatus(opCtx, r.Meta(), clusterId, resourceId, resourceLogStatusReady, projectName, logStore, time.Until(deadline))
		if err != nil {
			// The wait did not converge; reconcile once with the parent context before
			// deciding whether the created identity may be kept in state.
			reconciled, getErr := resourceLogGet(ctx, r.Meta(), clusterId, resourceId, resourceLogReadTimeout)
			if getErr == nil && resourceLogStatus(reconciled) == resourceLogStatusReady && resourceLogTargetMatches(reconciled, projectName, logStore) {
				object = reconciled
			} else {
				if getErr == nil && resourceLogTargetMatches(reconciled, projectName, logStore) && !resourceLogClosed(reconciled) {
					// The acknowledged enable still exists for the planned target; keep the
					// deterministic identity so refresh or destroy reconciles it.
					resp.Diagnostics.Append(resp.State.Set(ctx, resourceLogKnownState(clusterId, resourceId, plan))...)
				}
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: waiting for log delivery to become Ready", resourceLogTypeName),
					errs.WrapErrorf(err, "EAS resource group %q in %q did not report log delivery status %q for project %q and Logstore %q within %s", resourceId, clusterId, resourceLogStatusReady, projectName, logStore, operationTimeout).Error(),
				)
				return
			}
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, resourceLogState(clusterId, resourceId, object, &plan))...)
}

func (r *resourceLogResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resourceLogResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	clusterId, resourceId, ok := resourceLogIdentity(state)
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: invalid resource ID", resourceLogTypeName),
			fmt.Sprintf("The resource ID %q must be in the format <cluster_id>:<resource_id>.", state.Id.ValueString()),
		)
		return
	}
	if err := resourceLogCheckRegion(r.Meta(), clusterId); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: cluster_id does not match the provider region", resourceLogTypeName),
			err.Error(),
		)
		return
	}

	object, err := resourceLogGet(ctx, r.Meta(), clusterId, resourceId, resourceLogReadBudget(ctx))
	if err != nil {
		if resourceLogNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeResourceLog", resourceLogTypeName),
			errs.WrapErrorf(err, "reading the log delivery of EAS resource group %q in %q", resourceId, clusterId).Error(),
		)
		return
	}
	if resourceLogClosed(object) {
		// Log delivery can be disabled outside Terraform; removing the resource makes
		// the next plan recreate it instead of keeping a configuration that no longer exists.
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, resourceLogState(clusterId, resourceId, object, &state))...)
}

// Update only follows a timeouts change, because every other argument replaces the
// resource. The live delivery is read back instead of trusting the prior non-timeout state.
func (r *resourceLogResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state resourceLogResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	clusterId, resourceId, ok := resourceLogIdentity(state)
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid resource ID", resourceLogTypeName),
			fmt.Sprintf("The resource ID %q must be in the format <cluster_id>:<resource_id>.", state.Id.ValueString()),
		)
		return
	}
	if err := resourceLogCheckRegion(r.Meta(), clusterId); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: cluster_id does not match the provider region", resourceLogTypeName),
			err.Error(),
		)
		return
	}

	object, err := resourceLogGet(ctx, r.Meta(), clusterId, resourceId, resourceLogReadBudget(ctx))
	if err != nil {
		if resourceLogNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: the log delivery no longer exists", resourceLogTypeName),
				fmt.Sprintf("The log delivery of EAS resource group %q in %q was not found outside Terraform. Refresh or recreate the resource before applying the timeout change.", resourceId, clusterId),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling DescribeResourceLog", resourceLogTypeName),
			errs.WrapErrorf(err, "reading the log delivery of EAS resource group %q in %q", resourceId, clusterId).Error(),
		)
		return
	}
	if resourceLogClosed(object) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: the log delivery is disabled", resourceLogTypeName),
			fmt.Sprintf("The log delivery of EAS resource group %q in %q is disabled outside Terraform. Refresh or recreate the resource before applying the timeout change.", resourceId, clusterId),
		)
		return
	}

	// A timeout-only update must keep the planned target: the Required attributes are not
	// computed, so writing a different remote target back would make the result inconsistent
	// with the plan and silently adopt an unplanned delivery.
	remoteProject := resourceLogProjectName(object)
	remoteLogStore := resourceLogLogStore(object)
	if (!plan.ProjectName.IsUnknown() && remoteProject != "" && remoteProject != plan.ProjectName.ValueString()) ||
		(!plan.LogStore.IsUnknown() && remoteLogStore != "" && remoteLogStore != plan.LogStore.ValueString()) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: the log delivery target changed outside Terraform", resourceLogTypeName),
			fmt.Sprintf("EAS resource group %q in %q now delivers logs to project %q and Logstore %q, which differs from the planned target. Refresh or recreate the resource before applying the timeout change.", resourceId, clusterId, remoteProject, remoteLogStore),
		)
		return
	}

	next := plan
	next.Id = types.StringValue(resourceLogId(clusterId, resourceId))
	next.ClusterId = types.StringValue(clusterId)
	next.ResourceId = types.StringValue(resourceId)
	if next.ProjectName.IsUnknown() {
		next.ProjectName = types.StringValue(remoteProject)
	}
	if next.LogStore.IsUnknown() {
		next.LogStore = types.StringValue(remoteLogStore)
	}
	if status := resourceLogStatus(object); status != "" {
		next.Status = types.StringValue(status)
	} else {
		next.Status = types.StringNull()
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, next)...)
}

func (r *resourceLogResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resourceLogResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, resourceLogDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	clusterId, resourceId, ok := resourceLogIdentity(state)
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: invalid resource ID", resourceLogTypeName),
			fmt.Sprintf("The resource ID %q must be in the format <cluster_id>:<resource_id>.", state.Id.ValueString()),
		)
		return
	}
	if err := resourceLogCheckRegion(r.Meta(), clusterId); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: cluster_id does not match the provider region", resourceLogTypeName),
			err.Error(),
		)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	current, err := resourceLogGet(opCtx, r.Meta(), clusterId, resourceId, resourceLogReadBudget(opCtx))
	if err != nil {
		if resourceLogNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DescribeResourceLog", resourceLogTypeName),
			errs.WrapErrorf(err, "reading the log delivery of EAS resource group %q in %q", resourceId, clusterId).Error(),
		)
		return
	}
	if resourceLogClosed(current) {
		// The delivery is already disabled (or the resource group is gone), so there is
		// nothing to close and the delete is treated as idempotent.
		return
	}

	// A delivery that is already being deleted is left to settle: re-issuing the
	// non-idempotent DeleteResourceLog call could be rejected and pin the destroy in state.
	if resourceLogStatus(current) != resourceLogStatusDeleting {
		if _, err := resourceLogDelete(opCtx, r.Meta(), clusterId, resourceId, time.Until(deadline)); err != nil {
			// A concurrent or earlier delete may have disabled the delivery already, or the
			// write may have failed on the operation deadline; confirm the target state with a
			// fresh budget before reporting an error that would pin the resource in state.
			if reconciled, getErr := resourceLogGet(ctx, r.Meta(), clusterId, resourceId, resourceLogReadTimeout); getErr == nil {
				if resourceLogClosed(reconciled) {
					return
				}
			} else if resourceLogNotFound(getErr) {
				return
			}
			if resourceLogNotFound(err) {
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteResourceLog", resourceLogTypeName),
				errs.WrapErrorf(err, "disabling SLS log delivery for EAS resource group %q in %q", resourceId, clusterId).Error(),
			)
			return
		}
	}

	if _, err := resourceLogWaitForStatus(opCtx, r.Meta(), clusterId, resourceId, resourceLogStatusInactive, "", "", time.Until(deadline)); err != nil {
		if reconciled, getErr := resourceLogGet(ctx, r.Meta(), clusterId, resourceId, resourceLogReadTimeout); getErr == nil {
			if resourceLogClosed(reconciled) {
				return
			}
		} else if resourceLogNotFound(getErr) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for log delivery to become Inactive", resourceLogTypeName),
			errs.WrapErrorf(err, "EAS resource group %q in %q did not report log delivery status %q within %s", resourceId, clusterId, resourceLogStatusInactive, operationTimeout).Error(),
		)
	}
}

func (r *resourceLogResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	clusterId, resourceId, err := parseResourceLogId(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid import ID", resourceLogTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), resourceLogId(clusterId, resourceId))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("cluster_id"), clusterId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_id"), resourceId)...)
}

func resourceLogId(clusterId, resourceId string) string {
	return clusterId + ":" + resourceId
}

func parseResourceLogId(id string) (string, string, error) {
	parts := strings.Split(id, ":")
	if len(parts) != 2 || !resourceLogSegmentPattern.MatchString(parts[0]) || !resourceLogSegmentPattern.MatchString(parts[1]) {
		return "", "", fmt.Errorf("the import ID %q must be in the format <cluster_id>:<resource_id>, for example cn-hangzhou:eas-r-xxxxxxxx", id)
	}
	return parts[0], parts[1], nil
}

func resourceLogIdentity(state resourceLogResourceModel) (string, string, bool) {
	clusterId := state.ClusterId.ValueString()
	resourceId := state.ResourceId.ValueString()
	if clusterId != "" && resourceId != "" {
		return clusterId, resourceId, true
	}
	clusterId, resourceId, err := parseResourceLogId(state.Id.ValueString())
	if err != nil {
		return "", "", false
	}
	return clusterId, resourceId, true
}

func resourceLogPath(clusterId, resourceId string) string {
	return fmt.Sprintf("/api/v2/resources/%s/%s/log", url.PathEscape(clusterId), url.PathEscape(resourceId))
}

func resourceLogGet(ctx context.Context, client *tfclient.AliyunClient, clusterId, resourceId string, timeout time.Duration) (map[string]interface{}, error) {
	if timeout <= 0 {
		timeout = resourceLogReadTimeout
	}
	action := resourceLogPath(clusterId, resourceId)
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RoaGetNoRetry(resourceLogProduct, resourceLogVersion, action, nil, nil, nil)
	})
	logs.AddDebug(action, response, nil)
	return response, err
}

func resourceLogCreate(ctx context.Context, client *tfclient.AliyunClient, clusterId, resourceId, projectName, logStore string, timeout time.Duration) (map[string]interface{}, error) {
	if timeout <= 0 {
		timeout = resourceLogReadTimeout
	}
	action := resourceLogPath(clusterId, resourceId)
	request := map[string]interface{}{
		"ProjectName": projectName,
		"LogStore":    logStore,
	}
	// CreateResourceLog carries no client token, so an automatic retry after an
	// unknown result could enable the delivery twice; only throttling is retried.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RoaPost(resourceLogProduct, resourceLogVersion, action, nil, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	return response, err
}

func resourceLogDelete(ctx context.Context, client *tfclient.AliyunClient, clusterId, resourceId string, timeout time.Duration) (map[string]interface{}, error) {
	if timeout <= 0 {
		timeout = resourceLogReadTimeout
	}
	action := resourceLogPath(clusterId, resourceId)
	// DeleteResourceLog also carries no client token; the caller reconciles the target
	// state with DescribeResourceLog instead of retrying an unconfirmed write.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RoaDelete(resourceLogProduct, resourceLogVersion, action, nil, nil, nil, false)
	})
	logs.AddDebug(action, response, nil)
	return response, err
}

func resourceLogWaitForStatus(ctx context.Context, client *tfclient.AliyunClient, clusterId, resourceId, target, projectName, logStore string, timeout time.Duration) (map[string]interface{}, error) {
	if timeout <= 0 {
		return nil, context.DeadlineExceeded
	}
	stateConf := helper.BuildStateConf(
		[]string{"pending"},
		[]string{target},
		timeout,
		resourceLogPollInterval,
		func() (interface{}, string, error) {
			object, err := resourceLogGet(ctx, client, clusterId, resourceId, resourceLogReadBudget(ctx))
			if err != nil {
				if resourceLogNotFound(err) {
					if target == resourceLogStatusReady {
						return nil, "", err
					}
					// An absent delivery already satisfies the Inactive target.
					return map[string]interface{}{}, target, nil
				}
				return nil, "", err
			}
			if resourceLogStatus(object) == target {
				if target == resourceLogStatusReady && !resourceLogTargetMatches(object, projectName, logStore) {
					return nil, "", fmt.Errorf("log delivery reported status %q for project %q and Logstore %q, want project %q and Logstore %q", target, resourceLogProjectName(object), resourceLogLogStore(object), projectName, logStore)
				}
				return object, target, nil
			}
			return object, "pending", nil
		},
	)
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	object, _ := raw.(map[string]interface{})
	return object, nil
}

func resourceLogState(clusterId, resourceId string, object map[string]interface{}, prior *resourceLogResourceModel) resourceLogResourceModel {
	model := resourceLogResourceModel{
		Id:          types.StringValue(resourceLogId(clusterId, resourceId)),
		ClusterId:   types.StringValue(clusterId),
		ResourceId:  types.StringValue(resourceId),
		ProjectName: types.StringValue(resourceLogProjectName(object)),
		LogStore:    types.StringValue(resourceLogLogStore(object)),
		Status:      types.StringValue(resourceLogStatus(object)),
	}
	if model.ProjectName.ValueString() == "" && prior != nil {
		model.ProjectName = prior.ProjectName
	}
	if model.LogStore.ValueString() == "" && prior != nil {
		model.LogStore = prior.LogStore
	}
	if model.Status.ValueString() == "" {
		model.Status = types.StringNull()
	}
	if model.ProjectName.IsUnknown() {
		model.ProjectName = types.StringNull()
	}
	if model.LogStore.IsUnknown() {
		model.LogStore = types.StringNull()
	}
	if prior != nil {
		model.Timeouts = prior.Timeouts
	}
	return model
}

// resourceLogKnownState keeps the planned delivery target under its deterministic
// identity when the enabling request was acknowledged but convergence was not observed.
func resourceLogKnownState(clusterId, resourceId string, plan resourceLogResourceModel) resourceLogResourceModel {
	model := plan
	model.Id = types.StringValue(resourceLogId(clusterId, resourceId))
	model.ClusterId = types.StringValue(clusterId)
	model.ResourceId = types.StringValue(resourceId)
	if model.Status.IsUnknown() {
		model.Status = types.StringNull()
	}
	return model
}

// resourceLogProjectName reads the project name from either response key: the live
// response carries Project while the published definition documents ProjectName.
// A present-but-empty string is treated as absent.
func resourceLogProjectName(object map[string]interface{}) string {
	if object == nil {
		return ""
	}
	for _, key := range []string{"Project", "ProjectName"} {
		if value, ok := object[key].(string); ok && value != "" {
			return value
		}
	}
	return ""
}

func resourceLogLogStore(object map[string]interface{}) string {
	if object == nil {
		return ""
	}
	value, _ := object["LogStore"].(string)
	return value
}

func resourceLogStatus(object map[string]interface{}) string {
	if object == nil {
		return ""
	}
	value, _ := object["Status"].(string)
	return value
}

// resourceLogClosed reports whether the delivery is known to be absent or explicitly disabled.
func resourceLogClosed(object map[string]interface{}) bool {
	return object == nil || resourceLogStatus(object) == resourceLogStatusInactive
}

// resourceLogTargetMatches reports whether the response target equals the planned SLS target.
func resourceLogTargetMatches(object map[string]interface{}, projectName, logStore string) bool {
	return resourceLogProjectName(object) == projectName && resourceLogLogStore(object) == logStore
}

// resourceLogCheckRegion rejects a cluster_id that differs from the provider region, because
// the EAS endpoint is resolved from the provider region and the API addresses the region
// and resource group through the same request path.
func resourceLogCheckRegion(client *tfclient.AliyunClient, clusterId string) error {
	if client != nil && client.RegionId != "" && clusterId != client.RegionId {
		return fmt.Errorf("cluster_id %q must match the provider region %q", clusterId, client.RegionId)
	}
	return nil
}

func resourceLogNotFound(err error) bool {
	if err == nil {
		return false
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) {
		return tea.IntValue(sdkErr.StatusCode) == 404 || tea.StringValue(sdkErr.Code) == resourceLogNotFoundCode
	}
	var complexErr *errs.ComplexError
	if errors.As(err, &complexErr) {
		return resourceLogNotFound(complexErr.Cause)
	}
	return false
}

func resourceLogReadBudget(ctx context.Context) time.Duration {
	timeout := resourceLogReadTimeout
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < timeout {
			return remaining
		}
	}
	return timeout
}
