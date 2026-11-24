package dlfnext

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	permissionTypeName    = "alicloud_dlf_next_permission"
	permissionTimeout     = 5 * time.Minute
	permissionReadTimeout = time.Minute
)

// permissionExpireTimePattern matches the expireTime format the DlfNext
// BatchGrantPermissions API round-trips exactly ("yyyy-MM-dd'T'HH:mm:ss'Z'").
var permissionExpireTimePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$`)

var (
	_ resource.Resource                = &permissionResource{}
	_ resource.ResourceWithImportState = &permissionResource{}
)

func NewPermissionResource() resource.Resource {
	return &permissionResource{}
}

type permissionResource struct {
	fwadapt.ResourceBase
	service *permissionService
	lister  func(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error)
	grant   func(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error)
	revoke  func(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error)
	now     func() time.Time
}

func (r *permissionResource) permissionServiceInstance() *permissionService {
	if r.service != nil {
		return r.service
	}
	return newPermissionService(r.Meta())
}

func (r *permissionResource) listPermissionsPage(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error) {
	if r.lister != nil {
		return r.lister(ctx, catalogId, resourceType, pageToken, maxResults, timeout)
	}
	var service *permissionService = r.permissionServiceInstance()
	return service.ListPermissionsWithTimeout(ctx, catalogId, resourceType, pageToken, maxResults, timeout)
}

func (r *permissionResource) grantPermissions(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
	if r.grant != nil {
		return r.grant(ctx, catalogId, permissions, timeout)
	}
	var service *permissionService = r.permissionServiceInstance()
	return service.BatchGrantPermissionsWithTimeout(ctx, catalogId, permissions, timeout)
}

func (r *permissionResource) revokePermissions(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
	if r.revoke != nil {
		return r.revoke(ctx, catalogId, permissions, timeout)
	}
	var service *permissionService = r.permissionServiceInstance()
	return service.BatchRevokePermissionsWithTimeout(ctx, catalogId, permissions, timeout)
}

func (r *permissionResource) permissionNow() time.Time {
	if r.now != nil {
		return r.now()
	}
	return time.Now()
}

func (r *permissionResource) permRemainingUntil(deadline time.Time) time.Duration {
	remaining := deadline.Sub(r.permissionNow())
	if remaining < 0 {
		return 0
	}
	return remaining
}

type permissionResourceModel struct {
	Id                  types.String   `tfsdk:"id"`
	CatalogId           types.String   `tfsdk:"catalog_id"`
	Principal           types.String   `tfsdk:"principal"`
	ResourceType        types.String   `tfsdk:"resource_type"`
	Access              types.String   `tfsdk:"access"`
	Database            types.String   `tfsdk:"database"`
	Table               types.String   `tfsdk:"table"`
	Function            types.String   `tfsdk:"function"`
	View                types.String   `tfsdk:"view"`
	ExpireTime          types.String   `tfsdk:"expire_time"`
	ColumnNames         types.List     `tfsdk:"column_names"`
	ExcludedColumnNames types.List     `tfsdk:"excluded_column_names"`
	RowFilterExpression types.String   `tfsdk:"row_filter_expression"`
	RowFilterPredicate  types.String   `tfsdk:"row_filter_predicate"`
	ColumnMasking       types.Map      `tfsdk:"column_masking"`
	Timeouts            timeouts.Value `tfsdk:"timeouts"`
}

func (r *permissionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = permissionTypeName
}

func (r *permissionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resourceSchema.Schema{
		Description: "Provides a DLF Next Permission (catalog-level authorization entry) resource.",
		Blocks: map[string]resourceSchema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]resourceSchema.Attribute{
			"id": resourceSchema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The permission identity: `catalog_id|principal|resource_type|database|table|function|view|access`.",
			},
			"catalog_id": resourceSchema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The ID of the catalog (`clg-...`) the permission is granted on. The catalog must be in the RUNNING status.",
			},
			"principal": resourceSchema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The principal the permission is granted to, e.g. `acs:ram::<account-id>:user/<user-name>` or `acs:ram::<account-id>:role/<role-name>`.",
			},
			"resource_type": resourceSchema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("CATALOG", "DATABASE", "TABLE", "FUNCTION", "VIEW"),
				},
				Description: "The type of the resource the permission applies to. Valid values: `CATALOG`, `DATABASE`, `TABLE`, `FUNCTION`, `VIEW`.",
			},
			"access": resourceSchema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The access level granted, e.g. `ALL`, `SELECT`, `ALTER`, `CREATE`, `DROP`. The access is part of the permission identity: granting a different access to the same principal and resource creates a separate entry.",
			},
			"database": resourceSchema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The database the permission applies to. Required for `DATABASE`, `TABLE`, `FUNCTION` and `VIEW` resource types; must be empty for `CATALOG`.",
			},
			"table": resourceSchema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The table the permission applies to. Required for (and only valid with) `resource_type = \"TABLE\"`. Table-level grants require the table to exist.",
			},
			"function": resourceSchema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The function the permission applies to. Required for (and only valid with) `resource_type = \"FUNCTION\"`.",
			},
			"view": resourceSchema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The view the permission applies to. Required for (and only valid with) `resource_type = \"VIEW\"`.",
			},
			"expire_time": resourceSchema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(permissionExpireTimePattern, "expire_time must be in the `yyyy-MM-dd'T'HH:mm:ss'Z'` format, e.g. `2027-01-01T00:00:00Z`"),
				},
				Description: "The time the permission expires, in the `yyyy-MM-dd'T'HH:mm:ss'Z'` format (e.g. `2027-01-01T00:00:00Z`). Omitting it means the permission does not expire. Updating this field refreshes the expiry of the existing entry.",
			},
			"column_names": resourceSchema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The columns the TABLE-level permission applies to. Empty or omitted means all columns.",
			},
			"excluded_column_names": resourceSchema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The columns excluded from the TABLE-level permission.",
			},
			"row_filter_expression": resourceSchema.StringAttribute{
				Optional:    true,
				Description: "The row filter expression for TABLE-level permissions.",
			},
			"row_filter_predicate": resourceSchema.StringAttribute{
				Optional:    true,
				Description: "The row filter predicate for TABLE-level permissions.",
			},
			// Protocol 5 (the muxed provider) cannot serve nested attributes;
			// a map of objects carries the same shape.
			"column_masking": resourceSchema.MapAttribute{
				Optional:    true,
				ElementType: permissionMaskingObjectType(),
				Description: "Column masking rules for TABLE-level permissions, keyed by column name. Each rule supports `expression` and `transform`.",
			},
		},
	}
}

func (r *permissionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan permissionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, permissionTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	identity := permissionIdentityFromModel(plan)
	if qualifierErr := permissionQualifierError(identity); qualifierErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), qualifierErr.Error())
		return
	}
	deadline := r.permissionNow().Add(operationTimeout)

	// BatchGrant is an upsert keyed by the permission identity, so an existing
	// identical entry must not be silently re-created; import manages it.
	existing, findErr := r.findPermissionByIdentity(ctx, identity, r.permRemainingUntil(deadline))
	if findErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: checking the permission identity", permissionTypeName),
			errs.WrapErrorf(findErr, "listing permissions of catalog %s", identity.catalogId).Error(),
		)
		return
	}
	if existing != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", permissionTypeName),
			fmt.Sprintf("this permission already exists; run `terraform import %s.<name> %s` to manage it instead of creating it", permissionTypeName, identity.objectId()),
		)
		return
	}

	content, contentErr := permissionContentFromModel(ctx, plan)
	if contentErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), contentErr.Error())
		return
	}
	requestObject := permissionRequestObject(identity, content)

	response, err := r.grantPermissions(ctx, identity.catalogId, []interface{}{requestObject}, r.permRemainingUntil(deadline))
	if err != nil {
		// The grant call failed, but BatchGrant is an upsert: if the exact
		// permission (identity and content) is already present the grant took
		// effect and the failure is only about the response transport.
		recovered, recoverErr := r.findPermissionByIdentity(ctx, identity, r.permRemainingUntil(deadline))
		if recoverErr == nil && recovered != nil && permissionContentEqual(content, permissionContentFromObject(recovered)) {
			model, modelErr := permissionModelFromIdentityAndContent(ctx, identity, permissionContentFromObject(recovered), plan.Timeouts)
			if modelErr != nil {
				resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), modelErr.Error())
				return
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", permissionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, identity.objectId(), permissionAction(identity.catalogId, "batchgrant"), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	// The API can report per-entry failures with HTTP 200; the response body
	// is the only place they surface.
	if failureErr := permissionBatchFailureError(response, identity.describe()); failureErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), failureErr.Error())
		return
	}

	found, findErr := r.findPermissionByIdentity(ctx, identity, r.permRemainingUntil(deadline))
	if findErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", permissionTypeName),
			errs.WrapErrorf(findErr, "listing permissions of catalog %s", identity.catalogId).Error(),
		)
		return
	}
	if found == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", permissionTypeName),
			fmt.Sprintf("BatchGrantPermissions succeeded but the permission of %s is not visible in ListPermissions yet; retry Terraform or verify the remote permission", identity.describe()),
		)
		return
	}
	remoteContent := permissionContentFromObject(found)
	if !permissionContentEqual(content, remoteContent) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Verifying %s after create", permissionTypeName),
			fmt.Sprintf("the granted permission does not match the requested content: requested %s, remote %s; no state was written", content.describe(), remoteContent.describe()),
		)
		return
	}

	model, modelErr := permissionModelFromIdentityAndContent(ctx, identity, remoteContent, plan.Timeouts)
	if modelErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), modelErr.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *permissionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state permissionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, permissionReadTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	identity := permissionIdentityFromModel(state)
	if identity.catalogId == "" && !state.Id.IsNull() {
		parsed, parseErr := permissionIdentityFromObjectId(state.Id.ValueString())
		if parseErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", permissionTypeName), parseErr.Error())
			return
		}
		identity = parsed
	}

	found, err := r.findPermissionByIdentity(ctx, identity, operationTimeout)
	if err != nil {
		// The permission cannot outlive its catalog: an absent catalog means
		// the permission is gone as well.
		if isPermissionCatalogAbsentError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", permissionTypeName), errs.WrapError(err).Error())
		return
	}
	if found == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	model, modelErr := permissionModelFromIdentityAndContent(ctx, identity, permissionContentFromObject(found), state.Timeouts)
	if modelErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", permissionTypeName), modelErr.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *permissionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state permissionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, permissionTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	planIdentity := permissionIdentityFromModel(plan)
	stateIdentity := permissionIdentityFromModel(state)
	if stateIdentity.catalogId == "" && !state.Id.IsNull() {
		parsed, parseErr := permissionIdentityFromObjectId(state.Id.ValueString())
		if parseErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", permissionTypeName), parseErr.Error())
			return
		}
		stateIdentity = parsed
	}
	if planIdentity != stateIdentity {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s", permissionTypeName),
			"the permission identity fields (catalog_id, principal, resource_type, access, database, table, function, view) cannot be updated; Terraform requires the resource to be replaced",
		)
		return
	}
	identity := planIdentity
	if qualifierErr := permissionQualifierError(identity); qualifierErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", permissionTypeName), qualifierErr.Error())
		return
	}
	deadline := r.permissionNow().Add(operationTimeout)

	content, contentErr := permissionContentFromModel(ctx, plan)
	if contentErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", permissionTypeName), contentErr.Error())
		return
	}
	requestObject := permissionRequestObject(identity, content)

	// BatchGrant is an upsert keyed by the permission identity, so a single
	// call replaces the content of the existing entry.
	response, err := r.grantPermissions(ctx, identity.catalogId, []interface{}{requestObject}, r.permRemainingUntil(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s", permissionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, identity.objectId(), permissionAction(identity.catalogId, "batchgrant"), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if failureErr := permissionBatchFailureError(response, identity.describe()); failureErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", permissionTypeName), failureErr.Error())
		return
	}

	found, findErr := r.findPermissionByIdentity(ctx, identity, r.permRemainingUntil(deadline))
	if findErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update", permissionTypeName),
			errs.WrapErrorf(findErr, "listing permissions of catalog %s", identity.catalogId).Error(),
		)
		return
	}
	if found == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update", permissionTypeName),
			fmt.Sprintf("BatchGrantPermissions succeeded but the permission of %s is not visible in ListPermissions; the previous Terraform state was preserved", identity.describe()),
		)
		return
	}
	remoteContent := permissionContentFromObject(found)
	if !permissionContentEqual(content, remoteContent) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Verifying %s after update", permissionTypeName),
			fmt.Sprintf("the granted permission does not match the requested content: requested %s, remote %s; the previous Terraform state was preserved so the next plan will expose the remaining changes", content.describe(), remoteContent.describe()),
		)
		return
	}

	model, modelErr := permissionModelFromIdentityAndContent(ctx, identity, remoteContent, plan.Timeouts)
	if modelErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", permissionTypeName), modelErr.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *permissionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state permissionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, permissionTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	identity := permissionIdentityFromModel(state)
	if identity.catalogId == "" && !state.Id.IsNull() {
		parsed, parseErr := permissionIdentityFromObjectId(state.Id.ValueString())
		if parseErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", permissionTypeName), parseErr.Error())
			return
		}
		identity = parsed
	}

	// BatchRevoke matches entries by identity only; content fields are not
	// part of the revoke body.
	revokeObject := permissionRequestObject(identity, permissionContent{})
	response, err := r.revokePermissions(ctx, identity.catalogId, []interface{}{revokeObject}, operationTimeout)
	if err != nil {
		// The permission cannot outlive its catalog.
		if isPermissionCatalogAbsentError(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", permissionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, identity.objectId(), permissionAction(identity.catalogId, "batchrevoke"), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if failureErr := permissionBatchFailureError(response, identity.describe()); failureErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", permissionTypeName), failureErr.Error())
		return
	}

	found, findErr := r.findPermissionByIdentity(ctx, identity, operationTimeout)
	if findErr != nil && !isPermissionCatalogAbsentError(findErr) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: verifying the revoke", permissionTypeName),
			errs.WrapErrorf(findErr, "listing permissions of catalog %s", identity.catalogId).Error(),
		)
		return
	}
	if found != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", permissionTypeName),
			fmt.Sprintf("BatchRevokePermissions succeeded but the permission of %s is still present", identity.describe()),
		)
	}
}

func (r *permissionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// findPermissionByIdentity returns the remote permission object with exactly
// this identity, or nil when absent. ListPermissions only supports the
// resource_type server-side filter; the identity is matched client-side.
func (r *permissionResource) findPermissionByIdentity(ctx context.Context, identity permissionIdentity, timeout time.Duration) (map[string]interface{}, error) {
	objects, err := listAllPermissions(ctx, func(resourceType, pageToken string, maxResults int) ([]interface{}, string, error) {
		return r.listPermissionsPage(ctx, identity.catalogId, resourceType, pageToken, maxResults, timeout)
	}, identity.resourceType)
	if err != nil {
		return nil, err
	}
	for _, raw := range objects {
		if object, ok := raw.(map[string]interface{}); ok && identity.matches(object) {
			return object, nil
		}
	}
	return nil, nil
}

// permissionIdentity is the tuple BatchGrant/BatchRevokePermissions treat as
// the permission key: principal, resourceType, the resource qualifiers and
// access. expireTime and the fine-grained content fields are NOT part of it.
type permissionIdentity struct {
	catalogId    string
	principal    string
	resourceType string
	database     string
	table        string
	function     string
	view         string
	access       string
}

func permissionIdentityFromModel(m permissionResourceModel) permissionIdentity {
	return permissionIdentity{
		catalogId:    permissionModelString(m.CatalogId),
		principal:    permissionModelString(m.Principal),
		resourceType: permissionModelString(m.ResourceType),
		database:     permissionModelString(m.Database),
		table:        permissionModelString(m.Table),
		function:     permissionModelString(m.Function),
		view:         permissionModelString(m.View),
		access:       permissionModelString(m.Access),
	}
}

func permissionModelString(v types.String) string {
	if v.IsNull() || v.IsUnknown() {
		return ""
	}
	return v.ValueString()
}

// objectId is the Terraform resource id: the identity joined with `|`. The
// optional qualifiers contribute empty segments so the id always has 8 parts.
func (i permissionIdentity) objectId() string {
	return strings.Join([]string{i.catalogId, i.principal, i.resourceType, i.database, i.table, i.function, i.view, i.access}, "|")
}

func permissionIdentityFromObjectId(id string) (permissionIdentity, error) {
	parts := strings.Split(id, "|")
	if len(parts) != 8 {
		return permissionIdentity{}, fmt.Errorf("invalid %s id %q: expected 8 `|`-separated parts (catalog_id|principal|resource_type|database|table|function|view|access)", permissionTypeName, id)
	}
	identity := permissionIdentity{
		catalogId:    parts[0],
		principal:    parts[1],
		resourceType: parts[2],
		database:     parts[3],
		table:        parts[4],
		function:     parts[5],
		view:         parts[6],
		access:       parts[7],
	}
	if identity.catalogId == "" || identity.principal == "" || identity.resourceType == "" || identity.access == "" {
		return permissionIdentity{}, fmt.Errorf("invalid %s id %q: catalog_id, principal, resource_type and access must be non-empty", permissionTypeName, id)
	}
	return identity, nil
}

// requestObject returns the identity fields only, as the API request shape.
func (i permissionIdentity) requestObject() map[string]interface{} {
	object := map[string]interface{}{
		"principal":    i.principal,
		"resourceType": i.resourceType,
		"access":       i.access,
	}
	if i.database != "" {
		object["database"] = i.database
	}
	if i.table != "" {
		object["table"] = i.table
	}
	if i.function != "" {
		object["function"] = i.function
	}
	if i.view != "" {
		object["view"] = i.view
	}
	return object
}

func (i permissionIdentity) matches(object map[string]interface{}) bool {
	return permissionStringValue(object["principal"]) == i.principal &&
		permissionStringValue(object["resourceType"]) == i.resourceType &&
		permissionStringValue(object["access"]) == i.access &&
		permissionStringValue(object["database"]) == i.database &&
		permissionStringValue(object["table"]) == i.table &&
		permissionStringValue(object["function"]) == i.function &&
		permissionStringValue(object["view"]) == i.view
}

func (i permissionIdentity) describe() string {
	resource := i.resourceType
	switch i.resourceType {
	case "DATABASE":
		resource += "/" + i.database
	case "TABLE":
		resource += "/" + i.database + "/" + i.table
	case "FUNCTION":
		resource += "/" + i.database + "/" + i.function
	case "VIEW":
		resource += "/" + i.database + "/" + i.view
	}
	return fmt.Sprintf("principal %s on %s (access %s)", i.principal, resource, i.access)
}

// permissionQualifierError keeps the resource_type / qualifier fields
// consistent: each resource type admits exactly its own qualifier set.
func permissionQualifierError(identity permissionIdentity) error {
	qualifiers := map[string]string{
		"database": identity.database,
		"table":    identity.table,
		"function": identity.function,
		"view":     identity.view,
	}
	require := map[string][]string{
		"CATALOG":  {},
		"DATABASE": {"database"},
		"TABLE":    {"database", "table"},
		"FUNCTION": {"database", "function"},
		"VIEW":     {"database", "view"},
	}[identity.resourceType]
	if require == nil {
		return fmt.Errorf("resource_type must be one of CATALOG, DATABASE, TABLE, FUNCTION, VIEW, got %q", identity.resourceType)
	}
	for field, value := range qualifiers {
		needed := false
		for _, candidate := range require {
			if candidate == field {
				needed = true
				break
			}
		}
		if needed && value == "" {
			return fmt.Errorf("%s is required when resource_type is %s", field, identity.resourceType)
		}
		if !needed && value != "" {
			return fmt.Errorf("%s must be empty when resource_type is %s", field, identity.resourceType)
		}
	}
	return nil
}

// permissionMaskingRule is one column_masking entry.
type permissionMaskingRule struct {
	expression string
	transform  string
}

// permissionContent is the updatable part of a permission: everything the
// BatchGrant upsert replaces besides the identity.
type permissionContent struct {
	expireTime          string
	columnNames         []string
	excludedColumnNames []string
	rowFilterExpression string
	rowFilterPredicate  string
	columnMasking       map[string]permissionMaskingRule
}

func (c permissionContent) describe() string {
	return fmt.Sprintf("expireTime %q, columnNames %v, excludedColumnNames %v, rowFilter %q/%q, columnMasking %v",
		c.expireTime, c.columnNames, c.excludedColumnNames, c.rowFilterExpression, c.rowFilterPredicate, c.maskingKeys())
}

func (c permissionContent) maskingKeys() []string {
	keys := make([]string, 0, len(c.columnMasking))
	for k := range c.columnMasking {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func permissionContentFromModel(ctx context.Context, m permissionResourceModel) (permissionContent, error) {
	content := permissionContent{
		expireTime:          permissionModelString(m.ExpireTime),
		rowFilterExpression: permissionModelString(m.RowFilterExpression),
		rowFilterPredicate:  permissionModelString(m.RowFilterPredicate),
	}
	var err error
	if content.columnNames, err = permissionStringListFromFramework(ctx, m.ColumnNames); err != nil {
		return content, fmt.Errorf("reading column_names: %w", err)
	}
	if content.excludedColumnNames, err = permissionStringListFromFramework(ctx, m.ExcludedColumnNames); err != nil {
		return content, fmt.Errorf("reading excluded_column_names: %w", err)
	}
	if content.columnMasking, err = permissionMaskingFromFramework(ctx, m.ColumnMasking); err != nil {
		return content, fmt.Errorf("reading column_masking: %w", err)
	}
	return content, nil
}

func permissionStringListFromFramework(ctx context.Context, v types.List) ([]string, error) {
	if v.IsNull() || v.IsUnknown() {
		return nil, nil
	}
	var out []string
	if diags := v.ElementsAs(ctx, &out, false); diags.HasError() {
		return nil, fmt.Errorf("%v", diags)
	}
	return out, nil
}

func permissionMaskingFromFramework(ctx context.Context, v types.Map) (map[string]permissionMaskingRule, error) {
	if v.IsNull() || v.IsUnknown() {
		return nil, nil
	}
	out := map[string]permissionMaskingRule{}
	for key, raw := range v.Elements() {
		object, ok := raw.(types.Object)
		if !ok {
			return nil, fmt.Errorf("column_masking[%q] is not an object", key)
		}
		rule := permissionMaskingRule{}
		attributes := object.Attributes()
		if expression, ok := attributes["expression"].(types.String); ok && !expression.IsNull() && !expression.IsUnknown() {
			rule.expression = expression.ValueString()
		}
		if transform, ok := attributes["transform"].(types.String); ok && !transform.IsNull() && !transform.IsUnknown() {
			rule.transform = transform.ValueString()
		}
		out[key] = rule
	}
	return out, nil
}

func permissionContentFromObject(object map[string]interface{}) permissionContent {
	content := permissionContent{
		expireTime: permissionStringValue(object["expireTime"]),
	}
	if columns, ok := object["columns"].(map[string]interface{}); ok {
		content.columnNames = permissionStringSlice(columns["columnNames"])
		content.excludedColumnNames = permissionStringSlice(columns["excludedColumnNames"])
	}
	if rowFilter, ok := object["rowFilter"].(map[string]interface{}); ok {
		content.rowFilterExpression = permissionStringValue(rowFilter["expression"])
		content.rowFilterPredicate = permissionStringValue(rowFilter["predicate"])
	}
	if masking, ok := object["columnMasking"].(map[string]interface{}); ok {
		m := map[string]permissionMaskingRule{}
		for column, raw := range masking {
			if entry, ok := raw.(map[string]interface{}); ok {
				m[column] = permissionMaskingRule{
					expression: permissionStringValue(entry["expression"]),
					transform:  permissionStringValue(entry["transform"]),
				}
			}
		}
		content.columnMasking = m
	}
	return content
}

func permissionStringSlice(v interface{}) []string {
	raw, ok := v.([]interface{})
	if !ok || len(raw) == 0 {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s := permissionStringValue(item); s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// permissionRequestObject merges the identity and the content into the
// request entry of one BatchGrantPermissions permission.
func permissionRequestObject(identity permissionIdentity, content permissionContent) map[string]interface{} {
	object := identity.requestObject()
	for key, value := range content.requestObject() {
		object[key] = value
	}
	return object
}

func (c permissionContent) requestObject() map[string]interface{} {
	object := map[string]interface{}{}
	if c.expireTime != "" {
		object["expireTime"] = c.expireTime
	}
	if len(c.columnNames) > 0 || len(c.excludedColumnNames) > 0 {
		columns := map[string]interface{}{}
		if len(c.columnNames) > 0 {
			columns["columnNames"] = permissionStringInterfaceSlice(c.columnNames)
		}
		if len(c.excludedColumnNames) > 0 {
			columns["excludedColumnNames"] = permissionStringInterfaceSlice(c.excludedColumnNames)
		}
		object["columns"] = columns
	}
	if c.rowFilterExpression != "" || c.rowFilterPredicate != "" {
		rowFilter := map[string]interface{}{}
		if c.rowFilterExpression != "" {
			rowFilter["expression"] = c.rowFilterExpression
		}
		if c.rowFilterPredicate != "" {
			rowFilter["predicate"] = c.rowFilterPredicate
		}
		object["rowFilter"] = rowFilter
	}
	if len(c.columnMasking) > 0 {
		masking := map[string]interface{}{}
		for column, rule := range c.columnMasking {
			entry := map[string]interface{}{}
			if rule.expression != "" {
				entry["expression"] = rule.expression
			}
			if rule.transform != "" {
				entry["transform"] = rule.transform
			}
			masking[column] = entry
		}
		object["columnMasking"] = masking
	}
	return object
}

func permissionStringInterfaceSlice(values []string) []interface{} {
	out := make([]interface{}, 0, len(values))
	for _, v := range values {
		out = append(out, v)
	}
	return out
}

// permissionContentEqual compares the content after normalizing nil/empty
// and list order, so a remote echo re-ordered but equivalent entries does not
// read as drift.
func permissionContentEqual(want, remote permissionContent) bool {
	if want.expireTime != remote.expireTime {
		return false
	}
	if !permissionStringSlicesEqual(want.columnNames, remote.columnNames) {
		return false
	}
	if !permissionStringSlicesEqual(want.excludedColumnNames, remote.excludedColumnNames) {
		return false
	}
	if want.rowFilterExpression != remote.rowFilterExpression || want.rowFilterPredicate != remote.rowFilterPredicate {
		return false
	}
	if len(want.columnMasking) != len(remote.columnMasking) {
		return false
	}
	for column, rule := range want.columnMasking {
		remoteRule, exists := remote.columnMasking[column]
		if !exists || rule != remoteRule {
			return false
		}
	}
	return true
}

func permissionStringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	sortedA := append([]string(nil), a...)
	sortedB := append([]string(nil), b...)
	sort.Strings(sortedA)
	sort.Strings(sortedB)
	for i := range sortedA {
		if sortedA[i] != sortedB[i] {
			return false
		}
	}
	return true
}

// permissionModelFromIdentityAndContent maps the identity and the remote
// content back onto the Terraform model. Empty optional values stay null so
// an omitted field does not produce a null-vs-empty diff.
func permissionModelFromIdentityAndContent(ctx context.Context, identity permissionIdentity, content permissionContent, timeoutValue timeouts.Value) (*permissionResourceModel, error) {
	columnNames, diags := frameworkPermissionStringList(ctx, content.columnNames)
	if diags.HasError() {
		return nil, fmt.Errorf("building column_names: %v", diags)
	}
	excludedColumnNames, diags := frameworkPermissionStringList(ctx, content.excludedColumnNames)
	if diags.HasError() {
		return nil, fmt.Errorf("building excluded_column_names: %v", diags)
	}
	columnMasking, diags := frameworkPermissionMasking(ctx, content.columnMasking)
	if diags.HasError() {
		return nil, fmt.Errorf("building column_masking: %v", diags)
	}
	model := &permissionResourceModel{
		Id:                  types.StringValue(identity.objectId()),
		CatalogId:           permissionStringOrNull(identity.catalogId),
		Principal:           permissionStringOrNull(identity.principal),
		ResourceType:        permissionStringOrNull(identity.resourceType),
		Access:              permissionStringOrNull(identity.access),
		Database:            permissionStringOrNull(identity.database),
		Table:               permissionStringOrNull(identity.table),
		Function:            permissionStringOrNull(identity.function),
		View:                permissionStringOrNull(identity.view),
		ExpireTime:          permissionStringOrNull(content.expireTime),
		ColumnNames:         columnNames,
		ExcludedColumnNames: excludedColumnNames,
		RowFilterExpression: permissionStringOrNull(content.rowFilterExpression),
		RowFilterPredicate:  permissionStringOrNull(content.rowFilterPredicate),
		ColumnMasking:       columnMasking,
		Timeouts:            timeoutValue,
	}
	return model, nil
}

func permissionStringOrNull(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

func frameworkPermissionStringList(ctx context.Context, values []string) (types.List, diag.Diagnostics) {
	if values == nil {
		return types.ListNull(types.StringType), nil
	}
	return types.ListValueFrom(ctx, types.StringType, values)
}

func frameworkPermissionMasking(ctx context.Context, masking map[string]permissionMaskingRule) (types.Map, diag.Diagnostics) {
	if masking == nil {
		return types.MapNull(permissionMaskingObjectType()), nil
	}
	plain := make(map[string]map[string]string, len(masking))
	for column, rule := range masking {
		plain[column] = map[string]string{
			"expression": rule.expression,
			"transform":  rule.transform,
		}
	}
	return types.MapValueFrom(ctx, permissionMaskingObjectType(), plain)
}

func permissionMaskingObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"expression": types.StringType,
		"transform":  types.StringType,
	}}
}
