// Framework resource for alicloud_realtime_compute_vvp_namespace.
// Object-valued attributes use list of object types to stay compatible with Terraform Plugin Protocol 5.
package realtimecompute

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper/wire"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const vvpNamespaceTypeName = "alicloud_realtime_compute_vvp_namespace"

var (
	_ resource.Resource                = &vvpNamespaceResource{}
	_ resource.ResourceWithImportState = &vvpNamespaceResource{}
)

func NewVvpNamespaceResource() resource.Resource {
	return &vvpNamespaceResource{}
}

type vvpNamespaceResource struct {
	fwadapt.ResourceBase
}

type vvpNamespaceResourceModel struct {
	Id                     types.String   `tfsdk:"id"`
	Timeouts               timeouts.Value `tfsdk:"timeouts"`
	GmtCreate              types.Int64    `tfsdk:"gmt_create"`
	GmtModified            types.Int64    `tfsdk:"gmt_modified"`
	Ha                     types.Bool     `tfsdk:"ha"`
	InstanceId             types.String   `tfsdk:"instance_id"`
	Namespace              types.String   `tfsdk:"namespace"`
	ResourceSpec           types.List     `tfsdk:"resource_spec"`
	GuaranteedResourceSpec types.List     `tfsdk:"guaranteed_resource_spec"`
	ElasticResourceSpec    types.List     `tfsdk:"elastic_resource_spec"`
	ResourceUsed           types.List     `tfsdk:"resource_used"`
	Status                 types.String   `tfsdk:"status"`
	Tags                   types.Map      `tfsdk:"tags"`
}

func (r *vvpNamespaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = vvpNamespaceTypeName
}

func (r *vvpNamespaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"gmt_create": schema.Int64Attribute{
				Computed:    true,
				Description: "The creation time",
			},
			"gmt_modified": schema.Int64Attribute{
				Computed:    true,
				Description: "The modification time",
			},
			"ha": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplaceIfConfigured(),
				},
				Description: "High availability, set at creation, immutable",
			},
			"instance_id": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					vvpNamespaceIdentityValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The instance id of the parent vvp instance; leading or trailing whitespace is rejected and is not silently trimmed",
			},
			"namespace": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					vvpNamespaceNameValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The namespace name; it must start with a lowercase letter, contain only lowercase letters, digits and hyphens, and cannot end with a hyphen; it must be unique within the workspace and cannot be changed after creation, so changing it forces replacement; leading or trailing whitespace is rejected and is not silently trimmed; the workspace default namespace is named <workspace_name>-default (or <workspace_name>-default-ha for a multi-availability-zone workspace)",
			},
			"resource_spec": schema.ListAttribute{
				ElementType: vvpNamespaceResourceSpecObjType,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.SizeAtMost(1),
					vvpNamespaceResourceSpecValidator{},
				},
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
				Description: "Resource specification (CU) of the namespace; at least 1 CU is required, with cpu at least 1 and memory_gb exactly 4 times cpu",
			},
			"guaranteed_resource_spec": schema.ListAttribute{
				ElementType: vvpNamespaceResourceSpecObjType,
				Computed:    true,
				Description: "The subscription (prepaid) capacity allocated to the namespace; empty for a pay-as-you-go namespace",
			},
			"elastic_resource_spec": schema.ListAttribute{
				ElementType: vvpNamespaceResourceSpecObjType,
				Computed:    true,
				Description: "The pay-as-you-go capacity ceiling of the namespace; empty for a subscription namespace",
			},
			"resource_used": schema.ListAttribute{
				ElementType: vvpNamespaceResourceUsedObjType,
				Computed:    true,
				Description: "Resource usage of the namespace",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the namespace",
			},
			"tags": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "Tags of the namespace",
			},
		},
	}
}

type vvpNamespaceIdentityValidator struct{}

func (vvpNamespaceIdentityValidator) Description(context.Context) string {
	return "identity must not have leading or trailing whitespace"
}

func (vvpNamespaceIdentityValidator) MarkdownDescription(context.Context) string {
	return "identity must not have leading or trailing whitespace"
}

func (vvpNamespaceIdentityValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if err := validateVvpNamespaceInstanceID(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid instance identity", err.Error())
	}
}

var vvpNamespaceNamePattern = regexp.MustCompile(`^[a-z](?:[a-z0-9-]*[a-z0-9])?$`)

func validateVvpNamespaceInstanceID(value string) error {
	if value == "" {
		return fmt.Errorf("instance_id must not be empty.")
	}
	if value != strings.TrimSpace(value) {
		return fmt.Errorf("instance_id must not have leading or trailing whitespace.")
	}
	return nil
}

func validateVvpNamespaceName(value string) error {
	if value == "" {
		return fmt.Errorf("namespace must not be empty.")
	}
	if value != strings.TrimSpace(value) {
		return fmt.Errorf("namespace must not have leading or trailing whitespace.")
	}
	if !vvpNamespaceNamePattern.MatchString(value) {
		return fmt.Errorf("namespace must start with a lowercase letter, contain only lowercase letters, digits and hyphens, and cannot end with a hyphen.")
	}
	return nil
}

type vvpNamespaceNameValidator struct{}

func (vvpNamespaceNameValidator) Description(context.Context) string {
	return "namespace must start with a lowercase letter, contain only lowercase letters, digits and hyphens, and cannot end with a hyphen"
}

func (v vvpNamespaceNameValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (vvpNamespaceNameValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if err := validateVvpNamespaceName(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid namespace name", err.Error())
	}
}

// vvpNamespaceResourceSpecValidator enforces the required cpu/memory_gb pair inside every
// resource_spec element. Protocol 5 cannot carry nested attributes, so the per-field
// required-ness declared by the CloudSpec model is checked here instead of in the schema.
type vvpNamespaceResourceSpecValidator struct{}

func (vvpNamespaceResourceSpecValidator) Description(context.Context) string {
	return "resource_spec requires cpu and memory_gb in every element"
}

func (vvpNamespaceResourceSpecValidator) MarkdownDescription(context.Context) string {
	return "resource_spec requires cpu and memory_gb in every element"
}

func (vvpNamespaceResourceSpecValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	for i, element := range req.ConfigValue.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(i),
				"Invalid resource specification",
				fmt.Sprintf("resource_spec[%d] must be an object carrying cpu and memory_gb.", i),
			)
			continue
		}
		// An unknown element is deferred to apply time. A known null element is rejected here: the
		// serializer skips null elements, so accepting it would send Create/Update without a spec
		// even though SizeAtLeast(1) already counted the list as non-empty.
		if object.IsUnknown() {
			continue
		}
		if object.IsNull() {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(i),
				"Missing required value",
				fmt.Sprintf("resource_spec[%d] is null; resource_spec elements must be objects carrying cpu and memory_gb.", i),
			)
			continue
		}
		attributes := object.Attributes()
		for _, name := range []string{"cpu", "memory_gb"} {
			if value, present := attributes[name]; !present || value.IsNull() {
				resp.Diagnostics.AddAttributeError(
					req.Path.AtListIndex(i).AtName(name),
					"Missing required value",
					fmt.Sprintf("resource_spec[%d].%s is required.", i, name),
				)
			}
		}
		cpu, okCPU := attributes["cpu"].(types.Int64)
		memory, okMemory := attributes["memory_gb"].(types.Int64)
		if !okCPU || !okMemory || cpu.IsNull() || cpu.IsUnknown() || memory.IsNull() || memory.IsUnknown() {
			continue
		}
		if reason := vvpNamespaceResourceSpecRatioError(cpu.ValueInt64(), memory.ValueInt64()); reason != "" {
			resp.Diagnostics.AddAttributeError(req.Path.AtListIndex(i).AtName("memory_gb"), "Invalid resource specification", reason)
		}
	}
}

// vvpNamespaceResourceSpecRatioError returns a non-empty reason when the pair violates the product
// contract documented on foasconsole ResourceSpec: memory must be exactly four times the CPU count.
// Unknown values are filtered by the caller; known pairs are checked at both plan and apply time.
func vvpNamespaceResourceSpecRatioError(cpu, memoryGb int64) string {
	if cpu <= 0 || memoryGb <= 0 {
		return fmt.Sprintf("resource_spec requires positive cpu and memory_gb, got cpu=%d memory_gb=%d", cpu, memoryGb)
	}
	// 4*cpu must not wrap around: cpu values above MaxInt64/4 would turn the product into a small
	// positive number and pass the ratio check even though the pair does not hold 4:1.
	if cpu > math.MaxInt64/4 {
		return fmt.Sprintf("resource_spec.cpu %d is too large to validate against resource_spec.memory_gb", cpu)
	}
	if memoryGb != 4*cpu {
		return fmt.Sprintf("resource_spec.memory_gb must be 4 times resource_spec.cpu, got cpu=%d memory_gb=%d", cpu, memoryGb)
	}
	return ""
}

// vvpNamespaceSpecChanged reports whether the planned specification needs a write. An unknown
// plan, at the top level or inside a list element, is reported as an error: PlannedChanged treats
// an unknown value as unchanged, so relying on it would silently skip a resize whose value is only
// resolved at apply time.
func vvpNamespaceSpecChanged(plan, state types.List) (bool, error) {
	if plan.IsUnknown() {
		return false, fmt.Errorf("resource_spec is unknown at apply time, so the provider cannot send the new capacity; resolve the unknown value (for example, use a concrete cpu and memory_gb) and apply again")
	}
	if plan.IsNull() {
		return !state.IsNull(), nil
	}
	if state.IsNull() || state.IsUnknown() {
		return true, nil
	}
	if vvpNamespaceSpecHasUnknown(plan) {
		return true, nil
	}
	return !plan.Equal(state), nil
}

// vvpNamespaceSpecHasUnknown reports whether any element or field of a known list is unknown.
func vvpNamespaceSpecHasUnknown(spec types.List) bool {
	for _, element := range spec.Elements() {
		if element.IsUnknown() {
			return true
		}
		object, ok := element.(types.Object)
		if !ok {
			continue
		}
		for _, value := range object.Attributes() {
			if value.IsUnknown() {
				return true
			}
		}
	}
	return false
}

// vvpNamespaceSpecJSON encodes a resource_spec list into the json-style parameter used by
// CreateNamespace and ModifyNamespaceSpecV2. The element is validated by the schema validator, so a
// known element always carries both fields.
func vvpNamespaceSpecJSON(spec types.List) (string, bool, error) {
	if spec.IsNull() || spec.IsUnknown() {
		return "", false, nil
	}
	for _, element := range spec.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			return "", false, fmt.Errorf("the resource_spec element has unexpected type %T", element)
		}
		attributes := object.Attributes()
		cpu, cpuOK := attributes["cpu"].(types.Int64)
		memory, memoryOK := attributes["memory_gb"].(types.Int64)
		if !cpuOK || !memoryOK || cpu.IsNull() || cpu.IsUnknown() || memory.IsNull() || memory.IsUnknown() {
			return "", false, fmt.Errorf("resource_spec requires known cpu and memory_gb values")
		}
		if reason := vvpNamespaceResourceSpecRatioError(cpu.ValueInt64(), memory.ValueInt64()); reason != "" {
			return "", false, fmt.Errorf("resource_spec is invalid: %s", reason)
		}
		encoded, err := json.Marshal(map[string]int64{"Cpu": cpu.ValueInt64(), "MemoryGB": memory.ValueInt64()})
		if err != nil {
			return "", false, fmt.Errorf("encoding resource_spec: %w", err)
		}
		return string(encoded), true, nil
	}
	return "", false, nil
}

// vvpNamespaceSpecJSONOrZero encodes a specification list, using the zero object when the side has
// no allocation. ModifyNamespaceSpecV2 rejects a null side even though its metadata marks both
// parameters optional, so every update carries both sides and the unused one is sent as 0/0.
func vvpNamespaceSpecJSONOrZero(spec types.List) (string, error) {
	if !spec.IsNull() && !spec.IsUnknown() {
		for _, element := range spec.Elements() {
			object, ok := element.(types.Object)
			if !ok {
				continue
			}
			attributes := object.Attributes()
			cpu, cpuOK := attributes["cpu"].(types.Int64)
			memory, memoryOK := attributes["memory_gb"].(types.Int64)
			if cpuOK && memoryOK && !cpu.IsNull() && !cpu.IsUnknown() && !memory.IsNull() && !memory.IsUnknown() && cpu.ValueInt64() == 0 && memory.ValueInt64() == 0 {
				return `{"Cpu":0,"MemoryGB":0}`, nil
			}
		}
	}
	encoded, present, err := vvpNamespaceSpecJSON(spec)
	if err != nil {
		return "", err
	}
	if !present {
		return `{"Cpu":0,"MemoryGB":0}`, nil
	}
	return encoded, nil
}

// vvpNamespaceSpecAllocated reports whether a specification list carries a positive allocation.
// Update uses it to decide which side of the billing split the new total belongs to.
func vvpNamespaceSpecAllocated(spec types.List) bool {
	if spec.IsNull() || spec.IsUnknown() {
		return false
	}
	for _, element := range spec.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			continue
		}
		attributes := object.Attributes()
		if cpu, ok := attributes["cpu"].(types.Int64); ok && !cpu.IsNull() && !cpu.IsUnknown() && cpu.ValueInt64() > 0 {
			return true
		}
		if memory, ok := attributes["memory_gb"].(types.Int64); ok && !memory.IsNull() && !memory.IsUnknown() && memory.ValueInt64() > 0 {
			return true
		}
	}
	return false
}

// vvpNamespaceUpdateSpecSide picks the ModifyNamespaceSpecV2 parameter that carries the namespace's
// capacity. A namespace on a pay-as-you-go workspace reports its allocation as elastic; one on a
// subscription workspace reports it as guaranteed. A hybrid namespace reports both sides, and a
// total without a side cannot be mapped without guessing, so both cases are rejected instead of
// silently changing the billing mix.
func vvpNamespaceUpdateSpecSide(guaranteed, elastic types.List) (string, error) {
	guaranteedAllocated := vvpNamespaceSpecAllocated(guaranteed)
	elasticAllocated := vvpNamespaceSpecAllocated(elastic)
	switch {
	case guaranteedAllocated && elasticAllocated:
		return "", fmt.Errorf("the namespace reports both a guaranteed and an elastic specification, so the new total cannot be assigned to either side without changing the billing mix; resize this hybrid namespace through the Realtime Compute console or API, then rerun terraform refresh")
	case guaranteedAllocated:
		return "GuaranteedResourceSpec", nil
	case elasticAllocated:
		return "ElasticResourceSpec", nil
	default:
		return "", fmt.Errorf("the namespace reports neither a guaranteed nor an elastic specification, so the new total cannot be applied; run terraform refresh and retry")
	}
}

func (r *vvpNamespaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vvpNamespaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One budget for the whole create: the RPC, the visibility wait and the SUCCESS wait all spend
	// the same deadline instead of restarting a full timeout each time.
	operationCtx, remaining, cancelOperation := vvpNamespaceOperationBudget(ctx, operationTimeout)
	defer cancelOperation()

	// The composite identity is built from the required plan fields that are mapped into the
	// request below, so it is known before the call and can be used to recover an uncertain result.
	instanceId := plan.InstanceId.ValueString()
	if err := validateVvpNamespaceInstanceID(instanceId); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("instance_id"), "Creating alicloud_realtime_compute_vvp_namespace: invalid identity", err.Error())
		return
	}
	namespaceName := plan.Namespace.ValueString()
	if err := validateVvpNamespaceName(namespaceName); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("namespace"), "Creating alicloud_realtime_compute_vvp_namespace: invalid identity", err.Error())
		return
	}
	id := strings.Join([]string{instanceId, namespaceName}, ":")

	// foasconsole 2021-10-28 declares the CreateNamespace parameters at the top level and ResourceSpec
	// with the json style, so the specification is sent as an encoded object instead of dotted
	// parameters.
	request := map[string]interface{}{
		"Region":     r.Meta().RegionId,
		"InstanceId": instanceId,
		"Namespace":  namespaceName,
	}
	if !plan.Ha.IsNull() && !plan.Ha.IsUnknown() {
		request["Ha"] = plan.Ha.ValueBool()
	}
	specJSON, hasSpec, specErr := vvpNamespaceSpecJSON(plan.ResourceSpec)
	if specErr != nil {
		resp.Diagnostics.AddError("Building create request", specErr.Error())
		return
	}
	if hasSpec {
		request["ResourceSpec"] = specJSON
	}

	// Ownership guard. An identity that already exists before the write cannot be claimed by this
	// create, so it is reported as already exists and the write is never sent. If the identity appears
	// after an uncertain result, tracking it prevents an orphan but does not prove ownership; the
	// returned error taints it so the subsequent lifecycle requires an explicit replacement decision.
	existing, existingErr := vvpNamespaceGetWithTimeout(operationCtx, r.Meta(), id, remaining())
	if existingErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: checking the existing namespace", vvpNamespaceTypeName), existingErr.Error())
		return
	}
	if existing != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: already exists", vvpNamespaceTypeName),
			fmt.Sprintf("The namespace %s already exists in this workspace; import it into state instead of creating it again.", id),
		)
		return
	}

	if _, budgetErr := vvpNamespaceBudgetForCall(remaining); budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: operation budget", vvpNamespaceTypeName), budgetErr.Error())
		return
	}

	// Persist the allocated identity before any asynchronous or configuration stage.
	trackedPlan := plan
	trackedPlan.Id = types.StringValue(id)
	trackedPlan.GmtCreate = wire.KnownValue(trackedPlan.GmtCreate).(types.Int64)
	trackedPlan.GmtModified = wire.KnownValue(trackedPlan.GmtModified).(types.Int64)
	trackedPlan.Ha = wire.KnownValue(trackedPlan.Ha).(types.Bool)
	trackedPlan.InstanceId = wire.KnownValue(trackedPlan.InstanceId).(types.String)
	trackedPlan.Namespace = wire.KnownValue(trackedPlan.Namespace).(types.String)
	trackedPlan.ResourceSpec = wire.KnownValue(trackedPlan.ResourceSpec).(types.List)
	trackedPlan.GuaranteedResourceSpec = wire.KnownValue(trackedPlan.GuaranteedResourceSpec).(types.List)
	trackedPlan.ElasticResourceSpec = wire.KnownValue(trackedPlan.ElasticResourceSpec).(types.List)
	trackedPlan.ResourceUsed = wire.KnownValue(trackedPlan.ResourceUsed).(types.List)
	trackedPlan.Status = wire.KnownValue(trackedPlan.Status).(types.String)
	trackedPlan.Tags = wire.KnownValue(trackedPlan.Tags).(types.Map)

	if _, err := vvpNamespaceCreate(operationCtx, r.Meta(), request); err != nil {
		recovered, recoveryErr := vvpNamespaceRecoverCreate(ctx, operationCtx, r.Meta(), id, err)
		if recoveryErr != nil {
			resp.Diagnostics.Append(resp.State.Set(ctx, trackedPlan)...)
			if resp.Diagnostics.HasError() {
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: the create result is uncertain", vvpNamespaceTypeName),
				fmt.Sprintf("CreateNamespace failed with %v, and the recovery lookup for identity %s also failed: %v. The provider recorded this identity in Terraform state so a potentially created namespace is not left untracked. The result could not be verified. The provider cannot prove whether the namespace exists or whether this request created it. This error marks the resource as tainted; refresh will check the identity, and if it exists the next terraform plan is expected to propose destroying and recreating the namespace. If it is absent, refresh removes the state entry and the next plan proposes a fresh create. Resolve ownership with the workspace owner before applying any plan. If the namespace belongs to another operator or a concurrent request, coordinate with its owner before changing or removing the state entry. Before every apply, inspect and explicitly approve the proposed DeleteNamespace and CreateNamespace actions; do not apply while ownership remains unresolved. If you confirm that this configuration owns the namespace and must preserve an existing object instead of replacing it, do not apply the replacement plan: coordinate with the workspace owner and use the Terraform state/taint commands to untaint the tracked identity only after that ownership decision, then run terraform plan again and inspect the result.", err, id, recoveryErr),
			)
			return
		}
		if recovered == nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateNamespace", vvpNamespaceTypeName),
				errs.WrapErrorf(err, "Creating %s: CreateNamespace failed for identity %s", vvpNamespaceTypeName, id).Error(),
			)
			return
		}
		// The write failed after the identity became visible. Preserve the identity so the remote
		// object remains manageable even though the product cannot prove which request created it.
		resp.Diagnostics.Append(resp.State.Set(ctx, trackedPlan)...)
		if resp.Diagnostics.HasError() {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: the create result is uncertain", vvpNamespaceTypeName),
			fmt.Sprintf("CreateNamespace failed with %v, and a namespace with the identity %s now exists. The provider recorded this identity in Terraform state so the namespace is not left untracked. Realtime Compute exposes no request correlation or idempotency token, so the provider cannot prove this request created it. This error marks the resource as tainted; after refresh, the next terraform plan is expected to propose destroying and recreating the namespace. Resolve ownership with the workspace owner before applying that plan. If the namespace belongs to another operator or a concurrent request, coordinate with its owner before changing or removing the state entry. Before every apply, inspect and explicitly approve the proposed DeleteNamespace and CreateNamespace actions; do not apply while ownership remains unresolved. If you confirm that this configuration owns the namespace and must preserve the existing object instead of replacing it, do not apply the replacement plan: coordinate with the workspace owner and use the Terraform state/taint commands to untaint the tracked identity only after that ownership decision, then run terraform plan again and inspect the result.", err, id),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, trackedPlan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The model's create async detection is assertNotEmpty on $.Namespace, so poll until
	// DescribeNamespaces returns the namespace instead of waiting for a status string.
	visibilityBudget, budgetErr := vvpNamespaceBudgetForCall(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: operation budget", vvpNamespaceTypeName), budgetErr.Error())
		return
	}
	object, err := vvpNamespaceWaitForState(operationCtx, r.Meta(), id, "#$.Namespace", []string{"#CHECKSET"}, nil, nil, visibilityBudget)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the namespace to become visible", vvpNamespaceTypeName),
			errs.WrapErrorf(err, "Creating %s: waiting for the namespace to become visible (%s)", vvpNamespaceTypeName, id).Error(),
		)
		return
	}
	if object == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: after create", vvpNamespaceTypeName),
			fmt.Sprintf("The resource %s is not visible via DescribeNamespaces right after creation", id),
		)
		return
	}
	// The namespace is listed as soon as the create request is accepted, while its capacity
	// allocation still runs in the background; any follow-up call fails with 903047 until that
	// allocation settles, so wait for SUCCESS before reporting the create as done.
	successBudget, budgetErr := vvpNamespaceBudgetForCall(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: operation budget", vvpNamespaceTypeName), budgetErr.Error())
		return
	}
	if object, err = vvpNamespaceWaitForState(operationCtx, r.Meta(), id, "Status", []string{"SUCCESS"}, []string{"FAILED"}, nil, successBudget); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for SUCCESS", vvpNamespaceTypeName),
			errs.WrapErrorf(err, "Creating %s: waiting for SUCCESS (%s)", vvpNamespaceTypeName, id).Error(),
		)
		return
	}
	if object == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: after create", vvpNamespaceTypeName),
			fmt.Sprintf("The resource %s disappeared from DescribeNamespaces before reaching SUCCESS", id),
		)
		return
	}
	model, stateErr := vvpNamespaceState(object, &plan)
	if stateErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: decoding the created namespace", vvpNamespaceTypeName),
			errs.WrapErrorf(stateErr, "Creating %s: decoding the created namespace (%s)", vvpNamespaceTypeName, id).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func vvpNamespaceParentID(id, instanceId string) string {
	if parts := strings.SplitN(id, ":", 2); len(parts) > 0 && parts[0] != "" {
		return parts[0]
	}
	return instanceId
}

func (r *vvpNamespaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vvpNamespaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := vvpNamespaceGet(ctx, r.Meta(), state.Id.ValueString())
	if err != nil {
		if vvpNamespaceIsParentWorkspaceNotFoundError(err, vvpNamespaceParentID(state.Id.ValueString(), state.InstanceId.ValueString())) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeNamespaces", vvpNamespaceTypeName),
			errs.WrapErrorf(err, "Reading %s: calling DescribeNamespaces", vvpNamespaceTypeName).Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	model, stateErr := vvpNamespaceState(object, &state)
	if stateErr != nil {
		// A malformed row must not overwrite valid state: report it and keep what is tracked.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: decoding DescribeNamespaces", vvpNamespaceTypeName),
			errs.WrapErrorf(stateErr, "Reading %s: decoding DescribeNamespaces", vvpNamespaceTypeName).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *vvpNamespaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.State = req.State
	var plan, state vvpNamespaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One budget for the whole update: the pre-write read, ModifyNamespaceSpecV2 RPC, SUCCESS wait
	// and final read share the configured timeouts.update instead of restarting it per stage.
	operationCtx, remaining, cancelOperation := vvpNamespaceOperationBudget(ctx, operationTimeout)
	defer cancelOperation()

	resourceSpecChanged, specChangeErr := vvpNamespaceSpecChanged(plan.ResourceSpec, state.ResourceSpec)
	if specChangeErr != nil {
		resp.Diagnostics.AddError("Updating alicloud_realtime_compute_vvp_namespace: resource_spec cannot be sent", specChangeErr.Error())
		return
	}
	if resourceSpecChanged {
		// State can predate an out-of-band billing change. Validate the locally known split first so
		// unmappable state and invalid planned values still fail without any RPC, then refresh the split
		// immediately before writing so an absent side in stale state cannot clear a live allocation.
		stateSpecSide, sideErr := vvpNamespaceUpdateSpecSide(state.GuaranteedResourceSpec, state.ElasticResourceSpec)
		if sideErr != nil {
			resp.Diagnostics.AddError("Updating alicloud_realtime_compute_vvp_namespace: cannot map resource_spec to ModifyNamespaceSpecV2", sideErr.Error())
			return
		}
		ha := plan.Ha
		if ha.IsNull() || ha.IsUnknown() {
			ha = state.Ha
		}
		if ha.IsNull() || ha.IsUnknown() {
			resp.Diagnostics.AddError("Updating alicloud_realtime_compute_vvp_namespace: missing ha", "ModifyNamespaceSpecV2 requires ha, but neither the plan nor the state carries a known value")
			return
		}
		request0 := map[string]interface{}{
			"Region":     r.Meta().RegionId,
			"InstanceId": plan.InstanceId.ValueString(),
			"Namespace":  plan.Namespace.ValueString(),
			"Ha":         ha.ValueBool(),
		}
		chosenJSON, chosenPresent, specErr := vvpNamespaceSpecJSON(plan.ResourceSpec)
		if specErr != nil {
			resp.Diagnostics.AddError("Building ModifyNamespaceSpecV2 request", specErr.Error())
			return
		}
		if !chosenPresent {
			resp.Diagnostics.AddError(
				"Building ModifyNamespaceSpecV2 request",
				"the planned resource_spec is empty, so the new capacity cannot be sent; set resource_spec before applying",
			)
			return
		}

		preWriteReadBudget, budgetErr := vvpNamespaceBudgetForCall(remaining)
		if budgetErr != nil {
			resp.Diagnostics.AddError("Updating alicloud_realtime_compute_vvp_namespace: operation budget", budgetErr.Error())
			return
		}
		currentObject, currentErr := vvpNamespaceGetWithTimeout(operationCtx, r.Meta(), state.Id.ValueString(), preWriteReadBudget)
		if currentErr != nil {
			resp.Diagnostics.AddError("Updating alicloud_realtime_compute_vvp_namespace: checking the current billing specification", currentErr.Error())
			return
		}
		if currentObject == nil {
			resp.Diagnostics.AddError(
				"Updating alicloud_realtime_compute_vvp_namespace: checking the current billing specification",
				fmt.Sprintf("The namespace %s no longer exists, so no resize was sent. The previous state remains tracked; run terraform refresh before applying again.", state.Id.ValueString()),
			)
			return
		}
		currentState, currentStateErr := vvpNamespaceState(currentObject, &state)
		if currentStateErr != nil {
			resp.Diagnostics.AddError("Updating alicloud_realtime_compute_vvp_namespace: decoding the current billing specification", currentStateErr.Error())
			return
		}
		currentSpecSide, currentSideErr := vvpNamespaceUpdateSpecSide(currentState.GuaranteedResourceSpec, currentState.ElasticResourceSpec)
		if currentSideErr != nil {
			resp.Diagnostics.AddError("Updating alicloud_realtime_compute_vvp_namespace: cannot map the current resource_spec to ModifyNamespaceSpecV2", currentSideErr.Error())
			return
		}
		if currentSpecSide != stateSpecSide {
			resp.Diagnostics.AddError(
				"Updating alicloud_realtime_compute_vvp_namespace: billing side changed since the last refresh",
				fmt.Sprintf("Terraform state uses %s, but the namespace currently uses %s. No resize was sent; run terraform refresh and review the billing drift before applying again.", stateSpecSide, currentSpecSide),
			)
			return
		}

		// ModifyNamespaceSpecV2 rejects a null side, so the unused side is always sent too. Take both
		// sides from the pre-write read, never from the potentially stale state that triggered Update.
		otherSpec := currentState.ElasticResourceSpec
		otherKey := "ElasticResourceSpec"
		if currentSpecSide == "ElasticResourceSpec" {
			otherSpec = currentState.GuaranteedResourceSpec
			otherKey = "GuaranteedResourceSpec"
		}
		otherJSON, otherErr := vvpNamespaceSpecJSONOrZero(otherSpec)
		if otherErr != nil {
			resp.Diagnostics.AddError("Building ModifyNamespaceSpecV2 request", otherErr.Error())
			return
		}
		request0[currentSpecSide] = chosenJSON
		request0[otherKey] = otherJSON
		updateBudget, budgetErr := vvpNamespaceBudgetForCall(remaining)
		if budgetErr != nil {
			resp.Diagnostics.AddError("Updating alicloud_realtime_compute_vvp_namespace: operation budget", budgetErr.Error())
			return
		}
		if _, err := retryRpcPost(operationCtx, r.Meta(), "foasconsole", "2021-10-28", "ModifyNamespaceSpecV2", request0, updateBudget); err != nil {
			resp.Diagnostics.AddError("Updating alicloud_realtime_compute_vvp_namespace: ModifyNamespaceSpecV2", err.Error())
			return
		}
		// ModifyNamespaceSpecV2 returns before the new capacity is in place; wait for SUCCESS so the
		// state written below and the next operation see a settled namespace.
		updateWaitBudget, budgetErr := vvpNamespaceBudgetForCall(remaining)
		if budgetErr != nil {
			resp.Diagnostics.AddError("Updating alicloud_realtime_compute_vvp_namespace: operation budget", budgetErr.Error())
			return
		}
		if _, err := vvpNamespaceWaitForState(operationCtx, r.Meta(), state.Id.ValueString(), "Status", []string{"SUCCESS"}, []string{"FAILED"}, &plan.ResourceSpec, updateWaitBudget); err != nil {
			resp.Diagnostics.AddError(
				"Updating alicloud_realtime_compute_vvp_namespace: waiting for SUCCESS",
				errs.WrapErrorf(err, "Updating %s: waiting for SUCCESS (%s)", vvpNamespaceTypeName, state.Id.ValueString()).Error(),
			)
			return
		}
	}
	// The confirmation read is the last stage of the same update: it spends what is left of
	// timeouts.update and stays attached to the caller's cancellation. Restarting a fresh deadline
	// here would let an update that already ran out of budget keep talking to the service after
	// Terraform stopped waiting for it.
	readBudget, budgetErr := vvpNamespaceBudgetForCall(remaining)
	if budgetErr != nil {
		// The namespace stays tracked with the state this apply started from, instead of being
		// dropped because the refresh did not run.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: operation budget exhausted", vvpNamespaceTypeName),
			fmt.Sprintf("The update of %s consumed timeouts.update before the confirmation read could run, so the state was not refreshed. The namespace remains tracked; run terraform refresh (or apply again with a larger timeouts.update) to confirm the applied specification.", state.Id.ValueString()),
		)
		return
	}
	object, err := vvpNamespaceGetWithTimeout(operationCtx, r.Meta(), state.Id.ValueString(), readBudget)
	if err != nil {
		if operationCtx.Err() != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: confirmation read interrupted", vvpNamespaceTypeName),
				errs.WrapErrorf(err, "Updating %s: the confirmation read for %s did not finish within timeouts.update or was cancelled, so the state was not refreshed. The namespace remains tracked; run terraform refresh (or apply again with a larger timeouts.update) to confirm the applied specification", vvpNamespaceTypeName, state.Id.ValueString()).Error(),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeNamespaces", vvpNamespaceTypeName),
			errs.WrapErrorf(err, "Reading %s: calling DescribeNamespaces", vvpNamespaceTypeName).Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	model, stateErr := vvpNamespaceState(object, &plan)
	if stateErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: decoding the confirmation read", vvpNamespaceTypeName),
			errs.WrapErrorf(stateErr, "Updating %s: decoding the confirmation read (%s)", vvpNamespaceTypeName, state.Id.ValueString()).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *vvpNamespaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vvpNamespaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One budget for the whole delete: the pre-delete read, the DeleteNamespace RPC and the gone
	// wait consume the configured timeouts.delete instead of each starting a fresh one.
	operationCtx, remaining, cancelOperation := vvpNamespaceOperationBudget(ctx, operationTimeout)
	defer cancelOperation()

	// Delete drops the state entry only when the pre-delete read proves the namespace is gone: an
	// explicit namespace-not-found response (ResourceNotFound.VvpNamespace or ResourceNotFound), a
	// decoded DescribeNamespaces list without the stored identity, or the confirmed 903021 parent-
	// workspace absence response. An unreadable response or any other error keeps the resource in state.
	if state.Id.ValueString() != "" {
		readBudget, budgetErr := vvpNamespaceBudgetForCall(remaining)
		if budgetErr != nil {
			resp.Diagnostics.AddError("Deleting alicloud_realtime_compute_vvp_namespace: operation budget", budgetErr.Error())
			return
		}
		existing, err := vvpNamespaceGetWithTimeout(operationCtx, r.Meta(), state.Id.ValueString(), readBudget)
		if err != nil {
			if vvpNamespaceIsParentWorkspaceNotFoundError(err, vvpNamespaceParentID(state.Id.ValueString(), state.InstanceId.ValueString())) {
				resp.State.RemoveResource(ctx)
				return
			}
			resp.Diagnostics.AddError("Deleting alicloud_realtime_compute_vvp_namespace: DescribeNamespaces", err.Error())
			return
		}
		if existing == nil {
			resp.State.RemoveResource(ctx)
			return
		}
	}

	identityParts := strings.Split(state.Id.ValueString(), ":")
	if state.InstanceId.ValueString() == "" || state.Namespace.ValueString() == "" {
		resp.Diagnostics.AddError("Deleting alicloud_realtime_compute_vvp_namespace", "The namespace identity is incomplete; the resource remains tracked")
		return
	}
	request0 := map[string]interface{}{
		"Region":     r.Meta().RegionId,
		"InstanceId": state.InstanceId.ValueString(),
		"Namespace":  state.Namespace.ValueString(),
	}
	if len(identityParts) > 0 && identityParts[0] != "" {
		request0["InstanceId"] = identityParts[0]
	}
	if len(identityParts) > 1 && identityParts[1] != "" {
		request0["Namespace"] = identityParts[1]
	}
	deleteBudget, budgetErr := vvpNamespaceBudgetForCall(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError("Deleting alicloud_realtime_compute_vvp_namespace: operation budget", budgetErr.Error())
		return
	}
	if _, err := retryRpcPost(operationCtx, r.Meta(), "foasconsole", "2021-10-28", "DeleteNamespace", request0, deleteBudget); err != nil {
		if vvpNamespaceIsNotFoundError(err) || vvpNamespaceIsParentWorkspaceNotFoundError(err, vvpNamespaceParentID(state.Id.ValueString(), state.InstanceId.ValueString())) {
			// Already gone; fall through to the gone-wait so the state entry is dropped.
		} else if vvpNamespaceIsLastNamespaceError(err) {
			// 903054: the namespace is the last valid one in its workspace, so the product refuses
			// to delete it on its own and the object still exists. Dropping it from state here would
			// make Terraform forget a live resource and hide the drift, so keep the state and hand
			// the decision back to the user.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: the workspace keeps its last namespace", vvpNamespaceTypeName),
				fmt.Sprintf("%s is the last valid namespace of workspace %s, and Realtime Compute refuses to delete it on its own (903054). The namespace still exists and stays in Terraform state. Delete the parent workspace instead, or remove this resource from state with `terraform state rm` once you have confirmed the namespace should disappear with the workspace.",
					state.Namespace.ValueString(), state.InstanceId.ValueString()),
			)
			return
		} else {
			resp.Diagnostics.AddError("Deleting alicloud_realtime_compute_vvp_namespace: DeleteNamespace", err.Error())
			return
		}
	}
	// The gone-wait polls until the namespace disappears. An empty target list is the gone
	// condition: the helper treats a nil object with no target as done, while a non-empty target
	// would be compared literally. DescribeVvpNamespace returns (nil, nil) when the namespace is
	// gone, so a completed delete converges immediately instead of waiting for a status string.
	goneBudget, budgetErr := vvpNamespaceBudgetForCall(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError("Deleting alicloud_realtime_compute_vvp_namespace: operation budget", budgetErr.Error())
		return
	}
	if _, err := vvpNamespaceWaitForDeleteGone(operationCtx, r.Meta(), state.Id.ValueString(), goneBudget); err != nil {
		if vvpNamespaceIsParentWorkspaceNotFoundError(err, vvpNamespaceParentID(state.Id.ValueString(), state.InstanceId.ValueString())) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for gone", vvpNamespaceTypeName),
			errs.WrapErrorf(err, "Deleting %s: waiting for gone (%s)", vvpNamespaceTypeName, state.Id.ValueString()).Error(),
		)
		return
	}
	resp.State.RemoveResource(ctx)
}

func (r *vvpNamespaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := wire.GetIdentityParts(req.ID, ":", 2, map[int]string{}, []int{0, 1})
	if err == nil {
		err = validateVvpNamespaceInstanceID(parts[0])
	}
	if err == nil {
		err = validateVvpNamespaceName(parts[1])
	}
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Importing %s: invalid composite identity", vvpNamespaceTypeName), err.Error())
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// vvpNamespaceState maps the Get response object onto the resource model. Fields present in the
// response are read via their responseKey (e.g. status -> ListenerStatus); request-only fields
// (responseKey empty, e.g. dry_run) are preserved from the prior plan/state instead.
func vvpNamespaceState(object map[string]interface{}, prior *vvpNamespaceResourceModel) (vvpNamespaceResourceModel, error) {
	// Get has already merged and normalized every response mapping. A field that is present but has
	// an unexpected type is an error: mapping it to null or empty would silently overwrite a valid
	// state value with a wrong one (and can trigger a spurious resize on the next apply).
	navigate := func(key string) (interface{}, bool) {
		cur := interface{}(object)
		for _, seg := range strings.Split(key, ".") {
			m, ok := cur.(map[string]interface{})
			if !ok {
				return nil, false
			}
			cur, ok = m[seg]
			if !ok {
				return nil, false
			}
		}
		return cur, true
	}
	str := func(key string) (types.String, error) {
		cur, present := navigate(key)
		if !present || cur == nil {
			return types.StringNull(), nil
		}
		// A present but empty string stays "" rather than null: the API did return the field, and
		// the state keeps that distinction. Absent fields still return null from the branches above.
		if v, ok := cur.(string); ok {
			return types.StringValue(v), nil
		}
		return types.StringNull(), fmt.Errorf("the %s field has unexpected type %T", key, cur)
	}
	boolVal := func(key string) (types.Bool, error) {
		cur, present := navigate(key)
		if !present || cur == nil {
			return types.BoolNull(), nil
		}
		if v, ok := cur.(bool); ok {
			return types.BoolValue(v), nil
		}
		return types.BoolNull(), fmt.Errorf("the %s field has unexpected type %T", key, cur)
	}
	intVal := func(key string) (types.Int64, error) {
		cur, present := navigate(key)
		if !present || cur == nil {
			return types.Int64Null(), nil
		}
		value, err := vvpNamespaceStrictIntValue(cur, key)
		if err != nil {
			return types.Int64Null(), err
		}
		return types.Int64Value(value), nil
	}
	// lookup traverses a dotted responseKey (e.g. "RegionStatuses.RegionStatus") segment by segment
	// from the Get response object, returning the raw value (array/map/scalar) or nil. Array
	// response keys can be nested under their collection (for example Tags[*] under Tags), which a
	// literal object[key] lookup cannot reach; single-segment keys traverse one step.
	lookup := func(key string) interface{} {
		cur, present := navigate(key)
		if !present {
			return nil
		}
		return cur
	}
	instanceId, err := str("InstanceId")
	if err != nil {
		return vvpNamespaceResourceModel{}, err
	}
	namespace, err := str("Namespace")
	if err != nil {
		return vvpNamespaceResourceModel{}, err
	}
	status, err := str("Status")
	if err != nil {
		return vvpNamespaceResourceModel{}, err
	}
	gmtCreate, err := intVal("GmtCreate")
	if err != nil {
		return vvpNamespaceResourceModel{}, err
	}
	gmtModified, err := intVal("GmtModified")
	if err != nil {
		return vvpNamespaceResourceModel{}, err
	}
	ha, err := boolVal("Ha")
	if err != nil {
		return vvpNamespaceResourceModel{}, err
	}
	resourceSpec, err := vvpNamespaceResourceSpecToTypeList(lookup("ResourceSpec"))
	if err != nil {
		return vvpNamespaceResourceModel{}, err
	}
	guaranteedResourceSpec, err := vvpNamespaceOptionalResourceSpecToTypeList(lookup("GuaranteedResourceSpec"))
	if err != nil {
		return vvpNamespaceResourceModel{}, err
	}
	elasticResourceSpec, err := vvpNamespaceOptionalResourceSpecToTypeList(lookup("ElasticResourceSpec"))
	if err != nil {
		return vvpNamespaceResourceModel{}, err
	}
	resourceUsed, err := vvpNamespaceResourceUsedToTypeList(lookup("ResourceUsed"))
	if err != nil {
		return vvpNamespaceResourceModel{}, err
	}
	tagMap, err := tagsToTypeMap(lookup("Tags"))
	if err != nil {
		return vvpNamespaceResourceModel{}, err
	}
	// The composite ID is rebuilt from the response fields so Read and Delete always query the
	// <instance_id>:<namespace> identity, including after an import that only supplied the ID.
	m := vvpNamespaceResourceModel{
		Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		})},
		Id:                     types.StringValue(strings.Join([]string{instanceId.ValueString(), namespace.ValueString()}, ":")),
		GmtCreate:              gmtCreate,
		GmtModified:            gmtModified,
		Ha:                     ha,
		InstanceId:             instanceId,
		Namespace:              namespace,
		ResourceSpec:           resourceSpec,
		GuaranteedResourceSpec: guaranteedResourceSpec,
		ElasticResourceSpec:    elasticResourceSpec,
		ResourceUsed:           resourceUsed,
		Status:                 status,
		Tags:                   tagMap,
	}
	if prior != nil {
		m.Timeouts = prior.Timeouts
		if raw, present := navigate("Ha"); !present || raw == nil {
			if prior.Ha.IsNull() || prior.Ha.IsUnknown() {
				return vvpNamespaceResourceModel{}, fmt.Errorf("the Ha field is absent and no known prior value is available")
			}
			m.Ha = prior.Ha
		}
		if raw, present := navigate("ResourceSpec"); !present || raw == nil {
			if prior.ResourceSpec.IsNull() || prior.ResourceSpec.IsUnknown() {
				return vvpNamespaceResourceModel{}, fmt.Errorf("the ResourceSpec field is absent and no known prior value is available")
			}
			m.ResourceSpec = prior.ResourceSpec
		}
		m.ResourceSpec = wire.PreserveRequestValues(m.ResourceSpec, prior.ResourceSpec, map[string]wire.WireField{"cpu": {Name: "Cpu", Single: false, Read: true, Input: true, Fields: map[string]wire.WireField{}}, "memory_gb": {Name: "MemoryGb", Single: false, Read: true, Input: true, Fields: map[string]wire.WireField{}}}).(types.List)
		m.ResourceUsed = wire.PreserveRequestValues(m.ResourceUsed, prior.ResourceUsed, map[string]wire.WireField{}).(types.List)
	}
	return m, nil
}

// vvpNamespaceStrictIntValue converts an already-navigated response value to an integer. A
// non-integral or non-numeric value is an error rather than a silent null, because silently mapping
// it would overwrite a valid state value with a wrong one.
func vvpNamespaceStrictIntValue(raw interface{}, name string) (int64, error) {
	switch value := raw.(type) {
	case float64:
		if float64(int64(value)) != value {
			return 0, fmt.Errorf("the %s value %v is not an integer", name, value)
		}
		return int64(value), nil
	case float32:
		if float32(int64(value)) != value {
			return 0, fmt.Errorf("the %s value %v is not an integer", name, value)
		}
		return int64(value), nil
	case int:
		return int64(value), nil
	case int32:
		return int64(value), nil
	case int64:
		return value, nil
	case json.Number:
		parsed, err := value.Int64()
		if err != nil {
			return 0, fmt.Errorf("the %s value %v is not an integer", name, value)
		}
		return parsed, nil
	case string:
		// The service has returned these counters as numeric strings; parse them rather than losing
		// the value, but a non-numeric string stays an error.
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("the %s value %q is not an integer", name, value)
		}
		return parsed, nil
	}
	return 0, fmt.Errorf("the %s field has unexpected type %T", name, raw)
}

// vvpNamespaceStrictFloatValue converts an already-navigated response value to a float. A
// non-numeric value is an error for the same reason as vvpNamespaceStrictIntValue.
func vvpNamespaceStrictFloatValue(raw interface{}, name string) (float64, error) {
	switch value := raw.(type) {
	case float64:
		return value, nil
	case float32:
		return float64(value), nil
	case int:
		return float64(value), nil
	case int32:
		return float64(value), nil
	case int64:
		return float64(value), nil
	case json.Number:
		parsed, err := value.Float64()
		if err != nil {
			return 0, fmt.Errorf("the %s value %v is not a number", name, value)
		}
		return parsed, nil
	case string:
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return 0, fmt.Errorf("the %s value %q is not a number", name, value)
		}
		return parsed, nil
	}
	return 0, fmt.Errorf("the %s field has unexpected type %T", name, raw)
}

// tagsToTypeMap wraps an API tags payload ([]interface{} of {"Key","Value"}) into types.Map.
// Known empty API arrays/maps remain empty and omitted or null API values remain null; an element or
// value whose type cannot be read is an error instead of being silently skipped or nulled.
func tagsToTypeMap(raw interface{}) (types.Map, error) {
	keyNames := []string{"TagKey", "tag_key", "tagKey", "key", "Key"}
	valueNames := []string{"TagValue", "tag_value", "tagValue", "value", "Value"}
	out := map[string]attr.Value{}
	switch value := raw.(type) {
	case nil:
		return types.MapNull(types.StringType), nil
	case []interface{}:
		for index, item := range value {
			t, ok := item.(map[string]interface{})
			if !ok {
				return types.MapNull(types.StringType), fmt.Errorf("the Tags[%d] element has unexpected type %T", index, item)
			}
			key, readable, err := vvpNamespaceTagField(t, keyNames)
			if err != nil {
				return types.MapNull(types.StringType), fmt.Errorf("Tags[%d]: %w", index, err)
			}
			if !readable {
				return types.MapNull(types.StringType), fmt.Errorf("the Tags[%d] element has no readable tag key", index)
			}
			tagValue, _, err := vvpNamespaceTagField(t, valueNames)
			if err != nil {
				return types.MapNull(types.StringType), fmt.Errorf("Tags[%d]: %w", index, err)
			}
			if key != "" && !tags.TagIgnored(key, nil) {
				out[key] = types.StringValue(tagValue)
			}
		}
	case map[string]string:
		for key, item := range value {
			if !tags.TagIgnored(key, nil) {
				out[key] = types.StringValue(item)
			}
		}
	case map[string]interface{}:
		for key, item := range value {
			if tags.TagIgnored(key, nil) {
				continue
			}
			text, ok := item.(string)
			if !ok {
				return types.MapNull(types.StringType), fmt.Errorf("the Tags[%q] value has unexpected type %T", key, item)
			}
			out[key] = types.StringValue(text)
		}
	default:
		return types.MapNull(types.StringType), fmt.Errorf("the Tags field has unexpected type %T", raw)
	}
	mapped, diags := types.MapValue(types.StringType, out)
	if diags.HasError() {
		return types.MapNull(types.StringType), fmt.Errorf("building the Tags map: %v", diags)
	}
	return mapped, nil
}

// vvpNamespaceTagField reads the first recognised tag field spelling. readable=false means none of
// the spellings is present; a present field of another type is an error.
func vvpNamespaceTagField(t map[string]interface{}, names []string) (string, bool, error) {
	for _, name := range names {
		raw, present := t[name]
		if !present {
			continue
		}
		text, ok := raw.(string)
		if !ok {
			return "", false, fmt.Errorf("the tag field %q has unexpected type %T", name, raw)
		}
		return text, true, nil
	}
	return "", false, nil
}

// vvpNamespaceOptionalStrictInt reads an optional integer field of a response element. A missing or
// null value reports present=false; a present value of another type is an error.
func vvpNamespaceOptionalStrictInt(object map[string]interface{}, name string) (int64, bool, error) {
	raw, present := object[name]
	if !present || raw == nil {
		return 0, false, nil
	}
	value, err := vvpNamespaceStrictIntValue(raw, name)
	if err != nil {
		return 0, false, err
	}
	return value, true, nil
}

// vvpNamespaceOptionalStrictFloat is the float counterpart of vvpNamespaceOptionalStrictInt.
func vvpNamespaceOptionalStrictFloat(object map[string]interface{}, name string) (float64, bool, error) {
	raw, present := object[name]
	if !present || raw == nil {
		return 0, false, nil
	}
	value, err := vvpNamespaceStrictFloatValue(raw, name)
	if err != nil {
		return 0, false, err
	}
	return value, true, nil
}

// vvpNamespaceResourceSpecToTypeList wraps the API object array into a framework types.List of
// nested objects. A nil/absent value stays an empty list (.#=0) to match the earlier behaviour; a
// present value of another type, or an element/field that cannot be read, is an error so a
// malformed row cannot replace a valid resource_spec with an empty one.
func vvpNamespaceResourceSpecToTypeList(raw interface{}) (types.List, error) {
	objType := vvpNamespaceResourceSpecObjType
	elems := make([]attr.Value, 0)
	// Handle both an array (nested list) and a single object (object type)
	if raw != nil {
		var arr []interface{}
		switch v := raw.(type) {
		case []interface{}:
			arr = v
		case map[string]interface{}:
			arr = []interface{}{v}
		default:
			return types.ListNull(objType), fmt.Errorf("the ResourceSpec field has unexpected type %T", raw)
		}
		for index, item := range arr {
			m, ok := item.(map[string]interface{})
			if !ok {
				return types.ListNull(objType), fmt.Errorf("the ResourceSpec[%d] element has unexpected type %T", index, item)
			}
			values, err := vvpNamespaceResourceSpecObjectValues(m)
			if err != nil {
				return types.ListNull(objType), fmt.Errorf("ResourceSpec[%d]: %w", index, err)
			}
			obj, diags := types.ObjectValue(vvpNamespaceResourceSpecAttrTypes, values)
			if diags.HasError() {
				return types.ListNull(objType), fmt.Errorf("building ResourceSpec[%d]: %v", index, diags)
			}
			elems = append(elems, obj)
		}
	}
	list, diags := types.ListValue(objType, elems)
	if diags.HasError() {
		return types.ListNull(objType), fmt.Errorf("building the ResourceSpec list: %v", diags)
	}
	return list, nil
}

// vvpNamespaceOptionalResourceSpecToTypeList wraps the guaranteed/elastic specification objects.
// The service reports an unused side either as an empty object or as an object whose cpu and
// memory are both zero, so both shapes become an empty list (.#=0) instead of one element with
// null or zero fields. A side with a positive allocation becomes the usual single-element list.
func vvpNamespaceOptionalResourceSpecToTypeList(raw interface{}) (types.List, error) {
	objType := vvpNamespaceResourceSpecObjType
	if raw == nil {
		return types.ListValueMust(objType, []attr.Value{}), nil
	}
	if m, ok := raw.(map[string]interface{}); ok {
		if len(m) == 0 {
			return types.ListValueMust(objType, []attr.Value{}), nil
		}
		cpu, _, cpuErr := vvpNamespaceOptionalStrictInt(m, "Cpu")
		if cpuErr != nil {
			return types.ListNull(objType), cpuErr
		}
		memory, _, memoryErr := vvpNamespaceOptionalStrictInt(m, "MemoryGb")
		if memoryErr != nil {
			return types.ListNull(objType), memoryErr
		}
		if cpu <= 0 && memory <= 0 {
			return types.ListValueMust(objType, []attr.Value{}), nil
		}
	}
	return vvpNamespaceResourceSpecToTypeList(raw)
}

// vvpNamespaceResourceSpecAttrTypes contains the framework attr types for each nested field.
var vvpNamespaceResourceSpecAttrTypes = map[string]attr.Type{
	"cpu":       types.Int64Type,
	"memory_gb": types.Int64Type,
}

// vvpNamespaceResourceSpecObjType is the element ObjectType for the nested list.
var vvpNamespaceResourceSpecObjType = types.ObjectType{AttrTypes: vvpNamespaceResourceSpecAttrTypes}

// vvpNamespaceResourceSpecObjectValues maps a single API object (map) to framework attr
// values. Scalars are converted strictly by the helpers above.
func vvpNamespaceResourceSpecObjectValues(m map[string]interface{}) (map[string]attr.Value, error) {
	out := map[string]attr.Value{}
	cpu, present, err := vvpNamespaceOptionalStrictInt(m, "Cpu")
	if err != nil {
		return nil, err
	}
	if present {
		out["cpu"] = types.Int64Value(cpu)
	} else {
		out["cpu"] = types.Int64Null()
	}
	memoryGb, present, err := vvpNamespaceOptionalStrictInt(m, "MemoryGb")
	if err != nil {
		return nil, err
	}
	if !present {
		memoryGb, present, err = vvpNamespaceOptionalStrictInt(m, "MemoryGB")
		if err != nil {
			return nil, err
		}
	}
	if present {
		out["memory_gb"] = types.Int64Value(memoryGb)
	} else {
		out["memory_gb"] = types.Int64Null()
	}
	return out, nil
}

// vvpNamespaceResourceUsedToTypeList wraps the API object array into a framework types.List of
// nested objects. A nil/absent value stays an empty list (.#=0) to match the earlier behaviour; a
// present value of another type, or an element/field that cannot be read, is an error.
func vvpNamespaceResourceUsedToTypeList(raw interface{}) (types.List, error) {
	objType := vvpNamespaceResourceUsedObjType
	elems := make([]attr.Value, 0)
	// Handle both an array (nested list) and a single object (object type)
	if raw != nil {
		var arr []interface{}
		switch v := raw.(type) {
		case []interface{}:
			arr = v
		case map[string]interface{}:
			arr = []interface{}{v}
		default:
			return types.ListNull(objType), fmt.Errorf("the ResourceUsed field has unexpected type %T", raw)
		}
		for index, item := range arr {
			m, ok := item.(map[string]interface{})
			if !ok {
				return types.ListNull(objType), fmt.Errorf("the ResourceUsed[%d] element has unexpected type %T", index, item)
			}
			values, err := vvpNamespaceResourceUsedObjectValues(m)
			if err != nil {
				return types.ListNull(objType), fmt.Errorf("ResourceUsed[%d]: %w", index, err)
			}
			obj, diags := types.ObjectValue(vvpNamespaceResourceUsedAttrTypes, values)
			if diags.HasError() {
				return types.ListNull(objType), fmt.Errorf("building ResourceUsed[%d]: %v", index, diags)
			}
			elems = append(elems, obj)
		}
	}
	list, diags := types.ListValue(objType, elems)
	if diags.HasError() {
		return types.ListNull(objType), fmt.Errorf("building the ResourceUsed list: %v", diags)
	}
	return list, nil
}

// vvpNamespaceResourceUsedAttrTypes contains the framework attr types for each nested field.
var vvpNamespaceResourceUsedAttrTypes = map[string]attr.Type{
	"cpu":       types.Float64Type,
	"cu":        types.Float64Type,
	"memory_gb": types.Float64Type,
}

// vvpNamespaceResourceUsedObjType is the element ObjectType for the nested list.
var vvpNamespaceResourceUsedObjType = types.ObjectType{AttrTypes: vvpNamespaceResourceUsedAttrTypes}

// vvpNamespaceResourceUsedObjectValues maps a single API object (map) to framework attr
// values. Scalars are converted strictly by the helpers above.
func vvpNamespaceResourceUsedObjectValues(m map[string]interface{}) (map[string]attr.Value, error) {
	out := map[string]attr.Value{}
	cpu, present, err := vvpNamespaceOptionalStrictFloat(m, "Cpu")
	if err != nil {
		return nil, err
	}
	if present {
		out["cpu"] = types.Float64Value(cpu)
	} else {
		out["cpu"] = types.Float64Null()
	}
	cu, present, err := vvpNamespaceOptionalStrictFloat(m, "Cu")
	if err != nil {
		return nil, err
	}
	if present {
		out["cu"] = types.Float64Value(cu)
	} else {
		out["cu"] = types.Float64Null()
	}
	memoryGb, present, err := vvpNamespaceOptionalStrictFloat(m, "MemoryGb")
	if err != nil {
		return nil, err
	}
	if !present {
		memoryGb, present, err = vvpNamespaceOptionalStrictFloat(m, "MemoryGB")
		if err != nil {
			return nil, err
		}
	}
	if present {
		out["memory_gb"] = types.Float64Value(memoryGb)
	} else {
		out["memory_gb"] = types.Float64Null()
	}
	return out, nil
}
