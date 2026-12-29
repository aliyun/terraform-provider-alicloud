package cloudmonitorservice

import (
	"context"
	"fmt"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	cloudResourceTypeName    = "alicloud_cms_cloud_resource"
	cloudResourceProduct     = "Cms"
	cloudResourceAPIVersion  = "2024-03-30"
	cloudResourcePath        = "/cloudresource"
	cloudResourceNotExistErr = "CloudResourceNotExist"
	// Create and Delete are synchronous, so the defaults only bound the retry
	// budget of a single call. DeleteCloudResource is followed by a read-back,
	// so the same budget also bounds the convergence poll.
	cloudResourceDefaultTimeout     = 5 * time.Minute
	cloudResourceDeletePollInterval = 5 * time.Second
	// The convergence wait must time out before the Delete operation context:
	// the SDK starts its timeout when the wait begins, so sharing the exact
	// deadline lets the context expire first and hides the TimeoutError.
	cloudResourceDeleteWaitMargin = time.Second
	// DeleteCloudResource can succeed just as the wait budget ends; the final
	// read-back has its own bound and follows only parent cancellation.
	cloudResourceDeleteFinalReadTimeout = 30 * time.Second
)

var (
	_ resource.Resource                = (*cloudResourceResource)(nil)
	_ resource.ResourceWithImportState = (*cloudResourceResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*cloudResourceResource)(nil)
)

func NewCloudResourceResource() resource.Resource {
	return &cloudResourceResource{}
}

type cloudResourceResource struct {
	fwadapt.ResourceBase
}

type cloudResourceResourceModel struct {
	Id       types.String   `tfsdk:"id"`
	Region   types.String   `tfsdk:"region"`
	RegionId types.String   `tfsdk:"region_id"`
	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

func (r *cloudResourceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = cloudResourceTypeName
}

func (r *cloudResourceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a CMS 2.0 cloud resource center resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the cloud resource center. It equals `region`, the activation region of the center.",
			},
			"region": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The activation region of the cloud resource center. `CreateCloudResource` and `DeleteCloudResource` only take effect through the region the center is activated in, so this must equal the region of the provider configuration; a mismatch is reported instead of acting on another region. Outside the account's default region, also set the regional Cms endpoint through the provider `endpoints` block (`cms = \"cms.<region>.aliyuncs.com\"`). It is the resource ID, so changing it forces a new resource.",
			},
			"region_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The activation region returned by `GetCloudResource` as `regionId` after a successful read. While a create outcome is unconfirmed and no activation region has been read, this temporarily contains the planned `region`; when a different activation region is returned, that actual region is stored instead. `GetCloudResource` is account-wide, so it reports the same activation region from every region.",
			},
		},
	}
}

// ModifyPlan rejects a region that differs from the provider region: the
// cloud resource center is account-wide, but CreateCloudResource and
// DeleteCloudResource only take effect through the region the center is
// activated in, so a divergent value would describe one activation region
// through another region's client.
func (r *cloudResourceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || r.Meta() == nil {
		return
	}
	var plan cloudResourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() || plan.Region.IsNull() || plan.Region.IsUnknown() {
		return
	}
	if region := plan.Region.ValueString(); region != r.Meta().RegionId {
		resp.Diagnostics.AddAttributeError(
			path.Root("region"),
			"Region must match the provider region",
			fmt.Sprintf("The cloud resource center is activated in a single region and CreateCloudResource and DeleteCloudResource only take effect there, so region must be %q (the provider region), but %q was configured. Point the provider, or the provider alias applied to this resource, at the activation region instead.", r.Meta().RegionId, region),
		)
	}
}

func (r *cloudResourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan cloudResourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, cloudResourceDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := plan.Region.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: missing identity", cloudResourceTypeName),
			"The region is empty, so the cloud resource center cannot be addressed",
		)
		return
	}
	if id != r.Meta().RegionId {
		resp.Diagnostics.AddAttributeError(
			path.Root("region"),
			"Region must match the provider region",
			r.cloudResourceRegionMismatchMessage(id, r.Meta().RegionId),
		)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	// GetCloudResource is account-wide: an existing center may be activated in
	// another region. It is only safe to adopt it idempotently when the
	// activation region is the provider region, because a create issued through
	// another region would not take effect there.
	object, found, err := cloudResourceGet(opCtx, r.Meta())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling GetCloudResource", cloudResourceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, cloudResourcePath, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if found {
		activation := cloudResourceActivationRegion(object)
		if activation == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: the activation region is unknown", cloudResourceTypeName),
				"The cloud resource center already exists, but GetCloudResource did not report its activation region, so it cannot be verified whether this provider region may manage it. The existing center was not adopted and no create request was sent.",
			)
			return
		}
		if activation != r.Meta().RegionId {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: region does not match the provider region", cloudResourceTypeName),
				r.cloudResourceActivationRegionMismatchMessage(activation),
			)
			return
		}
		model := cloudResourceState(object, plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
		return
	}

	response, createErr := helper.RetryWithPolicy(opCtx, 0, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return r.Meta().RoaPost(cloudResourceProduct, cloudResourceAPIVersion, cloudResourcePath, nil, nil, nil, false)
	})
	if logs.DebugOn() {
		logs.AddDebug("CreateCloudResource", response, nil)
	}
	// A write error is not final by itself: the center may already be
	// enabled by this call or a concurrent one, with the response lost or
	// an already-exists error. The read-back decides the outcome.
	object, found, err = cloudResourceGet(opCtx, r.Meta())
	// A create request that has been sent may already have enabled the center
	// even when the response or the read-back cannot confirm it. Persist the
	// planned identity before returning the error so the enabled center stays
	// tracked and can be refreshed, planned and destroyed instead of becoming
	// an orphan without state.
	if createErr != nil {
		if err != nil || !found {
			fallback := cloudResourceCreateFallbackModel(plan, "")
			resp.Diagnostics.Append(resp.State.Set(ctx, &fallback)...)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateCloudResource", cloudResourceTypeName),
				fmt.Sprintf("%s The create outcome is not confirmed; a state entry with id %s was recorded so the enabled cloud resource center stays tracked. Run terraform refresh or apply again to reconcile the center when it is visible.", errs.WrapErrorf(createErr, errs.DefaultErrorMsg, id, cloudResourcePath, errs.AlibabaCloudSdkGoERROR).Error(), id),
			)
			return
		}
	} else if err != nil {
		// The create was accepted but the read-back failed: keep the identity
		// so the enabled center stays manageable.
		fallback := cloudResourceCreateFallbackModel(plan, "")
		resp.Diagnostics.Append(resp.State.Set(ctx, &fallback)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling GetCloudResource", cloudResourceTypeName),
			fmt.Sprintf("%s The create was accepted; a state entry with id %s was recorded so the enabled cloud resource center stays tracked. Run terraform refresh or plan again to reconcile it.", errs.WrapErrorf(err, errs.DefaultErrorMsg, id, cloudResourcePath, errs.AlibabaCloudSdkGoERROR).Error(), id),
		)
		return
	} else if !found {
		// CreateCloudResource is synchronous, so a successful create that is
		// not visible immediately is not trusted as converged, but the
		// identity is kept so the entry can still be refreshed or destroyed.
		fallback := cloudResourceCreateFallbackModel(plan, "")
		resp.Diagnostics.Append(resp.State.Set(ctx, &fallback)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: the cloud resource center is not visible", cloudResourceTypeName),
			fmt.Sprintf("CreateCloudResource was accepted but GetCloudResource does not report the cloud resource center of %s yet. A state entry with id %s was recorded so the enabled center stays tracked; run terraform refresh or plan again to reconcile it.", id, id),
		)
		return
	}

	// The read-back must confirm the center was activated in this provider
	// region; its actual activation region stays recorded in region_id and is
	// named in the error when it differs.
	activation := cloudResourceActivationRegion(object)
	if activation == "" {
		fallback := cloudResourceCreateFallbackModel(plan, "")
		resp.Diagnostics.Append(resp.State.Set(ctx, &fallback)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: the activation region is unknown", cloudResourceTypeName),
			fmt.Sprintf("The cloud resource center of %s exists, but GetCloudResource did not report its activation region, so the create cannot be verified. A state entry with id %s was recorded so the enabled center stays tracked; run terraform refresh or plan again to re-read it.", id, id),
		)
		return
	}
	if activation != r.Meta().RegionId {
		fallback := cloudResourceCreateFallbackModel(plan, activation)
		resp.Diagnostics.Append(resp.State.Set(ctx, &fallback)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: region does not match the provider region", cloudResourceTypeName),
			fmt.Sprintf("%s A state entry with id %s was recorded so the enabled cloud resource center stays tracked; its actual activation region %s is stored in region_id. Refresh through this provider keeps reporting the mismatch. To manage the center through %s, remove this state entry (terraform state rm) and import it with a provider configured for %s. The created cloud resource center stays enabled in %s.", r.cloudResourceActivationRegionMismatchMessage(activation), id, activation, activation, activation, activation),
		)
		return
	}

	model := cloudResourceState(object, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *cloudResourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state cloudResourceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, cloudResourceDefaultTimeout)
	defer cancel()

	// GetCloudResource is account-wide, so it is read first: the activation
	// region it reports is the only region that may manage the center, and the
	// diagnostic can name it. A missing center leaves the state untouched only
	// when the recorded identity is consistent with this provider.
	object, found, err := cloudResourceGet(opCtx, r.Meta())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetCloudResource", cloudResourceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, cloudResourcePath, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	configured := cloudResourceConfiguredRegion(state.Region.ValueString(), id)
	if !found {
		if configured != "" && configured != r.Meta().RegionId {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: region does not match the provider region", cloudResourceTypeName),
				r.cloudResourceRegionMismatchMessage(configured, r.Meta().RegionId),
			)
			return
		}
		resp.State.RemoveResource(ctx)
		return
	}

	activation := cloudResourceActivationRegion(object)
	if activation == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the activation region is unknown", cloudResourceTypeName),
			"The cloud resource center exists, but GetCloudResource did not report its activation region, so it cannot be verified whether this provider region may manage it. The state was kept unchanged.",
		)
		return
	}
	if activation != r.Meta().RegionId {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: region does not match the provider region", cloudResourceTypeName),
			r.cloudResourceActivationRegionMismatchMessage(activation),
		)
		return
	}
	if configured != "" && configured != activation {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: region does not match the provider region", cloudResourceTypeName),
			r.cloudResourceRecordedRegionMismatchMessage(configured, activation),
		)
		return
	}

	model := cloudResourceState(object, state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// Update only ever follows a timeouts change, because region replaces the
// resource. The live cloud resource center is read back and the new timeouts
// are carried over from the plan.
func (r *cloudResourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state cloudResourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		id = plan.Id.ValueString()
	}
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing identity", cloudResourceTypeName),
			"cannot update the cloud resource center without an id",
		)
		return
	}
	configured := cloudResourceConfiguredRegion(state.Region.ValueString(), id)
	if configured != "" && configured != r.Meta().RegionId {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: region does not match the provider region", cloudResourceTypeName),
			r.cloudResourceRegionMismatchMessage(configured, r.Meta().RegionId),
		)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, cloudResourceDefaultTimeout)
	defer cancel()

	object, found, err := cloudResourceGet(opCtx, r.Meta())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling GetCloudResource", cloudResourceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, cloudResourcePath, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if !found {
		// The resource disappeared between the plan and this timeouts-only
		// update. Removing it from the state here would answer the non-null
		// planned state with a null applied state, so the update reports the
		// disappearance instead and the next refresh drops the resource.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: the cloud resource center no longer exists", cloudResourceTypeName),
			fmt.Sprintf("The cloud resource center of %s does not exist anymore, so the update cannot be applied. Run terraform refresh to re-read it; the next plan proposes a re-create.", id),
		)
		return
	}
	activation := cloudResourceActivationRegion(object)
	if activation == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: the activation region is unknown", cloudResourceTypeName),
			"The cloud resource center exists, but GetCloudResource did not report its activation region, so it cannot be verified whether this provider region may manage it. The state was kept unchanged.",
		)
		return
	}
	if activation != r.Meta().RegionId {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: region does not match the provider region", cloudResourceTypeName),
			r.cloudResourceActivationRegionMismatchMessage(activation),
		)
		return
	}
	if configured != "" && configured != activation {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: region does not match the provider region", cloudResourceTypeName),
			r.cloudResourceRecordedRegionMismatchMessage(configured, activation),
		)
		return
	}

	state.Timeouts = plan.Timeouts
	model := cloudResourceState(object, state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *cloudResourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state cloudResourceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, cloudResourceDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		id = state.Region.ValueString()
	}
	if id == "" {
		return
	}
	configured := cloudResourceConfiguredRegion(state.Region.ValueString(), id)
	if configured != "" && configured != r.Meta().RegionId {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: region does not match the provider region", cloudResourceTypeName),
			r.cloudResourceRegionMismatchMessage(configured, r.Meta().RegionId),
		)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// The center may be activated in another region even though this provider
	// region can see it. A delete issued through the wrong region reports
	// success without disabling anything, so the activation region is checked
	// before the request is sent.
	object, found, err := cloudResourceGet(opCtx, r.Meta())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling GetCloudResource", cloudResourceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, cloudResourcePath, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if found {
		activation := cloudResourceActivationRegion(object)
		if activation == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: the activation region is unknown", cloudResourceTypeName),
				"The cloud resource center exists, but GetCloudResource did not report its activation region, so it cannot be verified whether this provider region may delete it. No delete request was sent.",
			)
			return
		}
		if activation != r.Meta().RegionId {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: region does not match the provider region", cloudResourceTypeName),
				r.cloudResourceActivationRegionMismatchMessage(activation),
			)
			return
		}
		if configured != "" && configured != activation {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: region does not match the provider region", cloudResourceTypeName),
				r.cloudResourceRecordedRegionMismatchMessage(configured, activation),
			)
			return
		}
	} else {
		// Already gone: the Terraform state entry is dropped without a request.
		return
	}

	response, err := helper.RetryWithPolicy(opCtx, 0, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return r.Meta().RoaDelete(cloudResourceProduct, cloudResourceAPIVersion, cloudResourcePath, nil, nil, nil, false)
	})
	if logs.DebugOn() {
		logs.AddDebug("DeleteCloudResource", response, nil)
	}
	if err != nil && !cloudResourceNotExist(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteCloudResource", cloudResourceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, cloudResourcePath, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// A successful response is not proof that the center is disabled. The
	// read-back is the outcome: when the center still exists the delete fails
	// without dropping the state entry, so the next run can retry.
	if waitErr := cloudResourceWaitForDeleted(ctx, opCtx, r.Meta(), time.Until(deadline)); waitErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: reading back the cloud resource center", cloudResourceTypeName),
			errs.WrapErrorf(waitErr, errs.DefaultErrorMsg, id, cloudResourcePath, errs.AlibabaCloudSdkGoERROR).Error()+
				"\nThe state entry was kept so the delete can be retried; verify that the provider region is the activation region.",
		)
		return
	}
}

func (r *cloudResourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// cloudResourceConfiguredRegion returns the region recorded for the resource:
// the state or plan value, or the resource ID when only the ID is known (an
// import). The region is the activation region by contract, so it must equal
// the provider region.
func cloudResourceConfiguredRegion(region, id string) string {
	if region != "" {
		return region
	}
	return id
}

// cloudResourceActivationRegion returns the region the account-wide cloud
// resource center is activated in, as reported by GetCloudResource. Only a
// client configured for this region can create or delete the center.
func cloudResourceActivationRegion(object map[string]interface{}) string {
	return cloudResourceString(object["regionId"])
}

func (r *cloudResourceResource) cloudResourceRegionMismatchMessage(region, providerRegion string) string {
	return fmt.Sprintf("This resource records the cloud resource center of %s, but the provider is configured for %s. Use a provider, or a provider alias applied to this resource, configured with the region recorded for the center (%s).", region, providerRegion, region)
}

func (r *cloudResourceResource) cloudResourceActivationRegionMismatchMessage(activation string) string {
	return fmt.Sprintf("The cloud resource center is account-wide and is activated in %s, but the provider is configured for %s. CreateCloudResource and DeleteCloudResource only take effect through the activation region, so the center is never read, created, updated or deleted through another region. Configure the provider, or the provider alias applied to this resource, with region %s; if %s is not the account's default region, also use the regional Cms endpoint (cms.%s.aliyuncs.com).", activation, r.Meta().RegionId, activation, activation, activation)
}

func (r *cloudResourceResource) cloudResourceRecordedRegionMismatchMessage(recorded, activation string) string {
	return fmt.Sprintf("This resource records %s, but the cloud resource center is activated in %s. The region argument and the import ID must be the activation region, so this entry cannot manage the center. First remove this entry with terraform state rm <address>, then configure the provider for %s and import the center with its activation region %s.", recorded, activation, activation, activation)
}

// cloudResourceWaitForDeleted uses the remaining Delete budget to wait for
// GetCloudResource to report NotFound. Persistent existence keeps the state.
func cloudResourceWaitForDeleted(ctx, opCtx context.Context, client *tfclient.AliyunClient, timeout time.Duration) error {
	waitTimeout := timeout - cloudResourceDeleteWaitMargin
	if waitTimeout <= cloudResourceDeleteWaitMargin {
		// A wait window within the margin cannot fit a useful SDK poll, so read
		// back once instead of letting the waiter skip the read.
		return cloudResourceFinalReadBack(ctx, client, timeout)
	}
	// The SDK waits Delay before its first read-back; keep at least half of the
	// wait window for that read-back so it can finish before the timeout.
	delay := cloudResourceDeletePollInterval
	if delay > waitTimeout/2 {
		delay = waitTimeout / 2
	}
	stateConf := helper.BuildStateConf([]string{"Deleting"}, []string{}, waitTimeout, delay, func() (interface{}, string, error) {
		_, found, err := cloudResourceGet(opCtx, client)
		if err != nil {
			return nil, "", err
		}
		if !found {
			return nil, "", nil
		}
		return struct{}{}, "Deleting", nil
	})
	_, err := stateConf.WaitForStateContext(opCtx)
	if err != nil && ctx.Err() == nil {
		timeoutErr, isTimeout := err.(*retry.TimeoutError)
		if (isTimeout && timeoutErr.LastState == "") || err == context.DeadlineExceeded || err == context.Canceled {
			// The wait context or timer ended before a read completed; confirm
			// the outcome with the single bounded final read-back.
			return cloudResourceFinalReadBack(ctx, client, timeout)
		}
	}
	return err
}

func cloudResourceFinalReadBack(ctx context.Context, client *tfclient.AliyunClient, timeout time.Duration) error {
	readCtx, cancel := context.WithTimeout(ctx, cloudResourceDeleteFinalReadTimeout)
	defer cancel()
	_, found, err := cloudResourceGet(readCtx, client)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	return &retry.TimeoutError{LastState: "Deleting", Timeout: timeout}
}

// cloudResourceGet reads the cloud resource center of the provider region. The
// read is synchronous, and a missing center is reported as a
// CloudResourceNotExist error, which is mapped to found=false so the caller can
// express the lifecycle outcome (removed from state, or the target of a create)
// instead of failing. The caller owns the operation deadline through ctx.
func cloudResourceGet(ctx context.Context, client *tfclient.AliyunClient) (map[string]interface{}, bool, error) {
	response, err := helper.RetryWithPolicy(ctx, 0, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RoaGetNoRetry(cloudResourceProduct, cloudResourceAPIVersion, cloudResourcePath, nil, nil, nil)
	})
	if logs.DebugOn() {
		logs.AddDebug("GetCloudResource", response, nil)
	}
	if err != nil {
		if cloudResourceNotExist(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return response, true, nil
}

func cloudResourceNotExist(err error) bool {
	return errs.IsExpectedErrors(err, []string{cloudResourceNotExistErr})
}

// cloudResourceState maps the Get response onto the resource model. The region
// is the resource identity: it is taken from the plan or state, and the region
// the API reports is stored in region_id. Callers verify the activation region
// before storing state; the fallbacks below keep a missing regionId from
// producing an empty value.
func cloudResourceState(object map[string]interface{}, prior cloudResourceResourceModel) cloudResourceResourceModel {
	id := prior.Region.ValueString()
	if id == "" {
		id = prior.Id.ValueString()
	}
	regionId := cloudResourceString(object["regionId"])
	if regionId == "" {
		regionId = prior.RegionId.ValueString()
	}
	if regionId == "" {
		regionId = id
	}
	return cloudResourceResourceModel{
		Id:       types.StringValue(id),
		Region:   types.StringValue(id),
		RegionId: types.StringValue(regionId),
		Timeouts: prior.Timeouts,
	}
}

// cloudResourceCreateFallbackModel keeps the planned identity when a create
// request may have taken effect but its outcome could not be confirmed. The
// framework returns this state together with the error diagnostics, so the
// enabled center stays tracked instead of becoming an orphan.
func cloudResourceCreateFallbackModel(plan cloudResourceResourceModel, activation string) cloudResourceResourceModel {
	id := plan.Region.ValueString()
	regionId := activation
	if regionId == "" {
		regionId = id
	}
	return cloudResourceResourceModel{
		Id:       types.StringValue(id),
		Region:   types.StringValue(id),
		RegionId: types.StringValue(regionId),
		Timeouts: plan.Timeouts,
	}
}

func cloudResourceString(value interface{}) string {
	if s, ok := value.(string); ok {
		return s
	}
	return ""
}
