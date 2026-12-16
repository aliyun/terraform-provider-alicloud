package dlfnext

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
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
	permissionTypeName           = "alicloud_dlf_next_permission"
	permissionTimeout            = 5 * time.Minute
	permissionReadTimeout        = time.Minute
	permissionDeletePollInterval = 5 * time.Second
)

// permissionResourceTypes is the single source of the accepted resource_type
// values: the resource schema, the data source schema and the qualifier error
// message all read it, so a new type cannot be added to one place only.
var permissionResourceTypes = []string{"CATALOG", "DATABASE", "TABLE", "FUNCTION", "VIEW", "COLUMN_MASKING"}

// permissionResourceQualifiers maps each resource_type to the identity fields
// it requires and admits; every other qualifier must be empty.
var permissionResourceQualifiers = map[string][]string{
	"CATALOG":        {},
	"DATABASE":       {"database"},
	"TABLE":          {"database", "table"},
	"FUNCTION":       {"database", "function"},
	"VIEW":           {"database", "view"},
	"COLUMN_MASKING": {"database", "table"},
}

// permissionPollWait pauses the delete-verification poll for the interval or
// until ctx is done, so a cancelled apply stops polling instead of sleeping
// through the cancellation.
func permissionPollWait(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// permDeletePollWaitDuration clamps one delete-verification poll interval to
// the remaining budget (review 266068866): the loop condition checks the
// clock, but the wait itself must not sleep past the deadline, otherwise the
// poll reads the expiry as a business "still present" failure.
func (r *permissionResource) permDeletePollWaitDuration(deadline time.Time) time.Duration {
	remaining := r.permRemainingUntil(deadline)
	if remaining > permissionDeletePollInterval {
		return permissionDeletePollInterval
	}
	return remaining
}

// permissionExpireTimePattern matches the expireTime forms the API contract
// leaves open: the `yyyy-MM-dd'T'HH:mm:ss'Z'` format the API round-trips and
// the millisecond Unix timestamp shown in the contract example. The contract
// declares no format constraint, so both are passed through for the service
// to accept or reject.
var permissionExpireTimePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$|^\d{13}$`)

var (
	_ resource.Resource                   = &permissionResource{}
	_ resource.ResourceWithImportState    = &permissionResource{}
	_ resource.ResourceWithValidateConfig = &permissionResource{}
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
	ColumnMasking       types.Set      `tfsdk:"column_masking"`
	Timeouts            timeouts.Value `tfsdk:"timeouts"`
}

func (r *permissionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = permissionTypeName
}

// permissionAccessPairingError enforces the only pairing the API requires: a
// `COLUMN_MASKING` resource type must carry the `COLUMN_MASKING` access,
// because the API stores columnMasking only on such a permission. The reverse
// combination is accepted by the API (BatchGrant stores e.g. a TABLE grant
// whose access is `COLUMN_MASKING`), so it is not rejected locally (Sonus F-08
// of review_bd74070ef0163b71bb287c2b23ea4f48).
func permissionAccessPairingError(resourceType, access string) error {
	if resourceType == "COLUMN_MASKING" && access != "COLUMN_MASKING" {
		return fmt.Errorf("access must be `COLUMN_MASKING` when resource_type is `COLUMN_MASKING`, got %q", access)
	}
	return nil
}

func (r *permissionResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config permissionResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Unknown values cannot be judged yet, and a null value is a missing
	// required argument that Terraform core already reports: judging it here
	// would add a second, misleading diagnostic about an access the user never
	// set (AI review 266247999). Create applies the same pairing to the final
	// identity.
	if config.ResourceType.IsNull() || config.ResourceType.IsUnknown() || config.Access.IsNull() || config.Access.IsUnknown() {
		return
	}
	if err := permissionAccessPairingError(permissionModelString(config.ResourceType), permissionModelString(config.Access)); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("access"), "Invalid access for resource_type", err.Error())
	}
	// The API rejects a masking rule whose expression is empty; the attribute
	// stays optional for the breaking-change gate, so the requirement is
	// enforced here at plan time instead of through the schema.
	if err := permissionMaskingExpressionError(config.ColumnMasking); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("column_masking"), "Invalid column_masking rule", err.Error())
	}
}

// permissionMaskingExpressionError requires every configured masking rule to
// carry a non-empty expression; unknown expressions are deferred to apply.
func permissionMaskingExpressionError(rules types.Set) error {
	if rules.IsNull() || rules.IsUnknown() {
		return nil
	}
	for _, raw := range rules.Elements() {
		object, ok := raw.(types.Object)
		if !ok {
			continue
		}
		column := ""
		if value, ok := object.Attributes()["column"].(types.String); ok && !value.IsNull() && !value.IsUnknown() {
			column = value.ValueString()
		}
		expression, ok := object.Attributes()["expression"].(types.String)
		if !ok || expression.IsUnknown() {
			continue
		}
		if expression.IsNull() || expression.ValueString() == "" {
			return fmt.Errorf("the rule for column %q must set a non-empty expression: the API rejects an empty mask expression", column)
		}
	}
	return nil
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
			// column_masking is a nested block, not a nested attribute: the
			// muxed provider serves protocol 5, whose schemas cannot express
			// per-attribute-optional nested attributes (protocol 6 only),
			// while nested blocks carry individually optional attributes
			// fine (see alicloud_pvtz_inbound_endpoint). The API takes either
			// rule field alone, so both must be individually optional.
			"column_masking": resourceSchema.SetNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"column": resourceSchema.StringAttribute{
							Required:    true,
							Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
							Description: "The column the masking rule applies to. Each column may appear in at most one rule.",
						},
						"expression": resourceSchema.StringAttribute{
							Optional:    true,
							Description: "The masking expression of the column rule, e.g. `CONCAT('***-**-****')`. The API rejects a rule whose expression is empty, so every rule must set it even though the attribute is optional here.",
						},
						"transform": resourceSchema.StringAttribute{
							Optional:    true,
							Description: "The structured transform of the column rule. The API echoes this form when the mask is a built-in transform; it is optional on input.",
						},
					},
				},
				Description: "Column masking rules for `COLUMN_MASKING` permissions. Each rule is a block keyed by its `column`; `expression` carries the mask expression the API requires and `transform` optionally carries the structured form.",
			},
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
					stringvalidator.OneOf(permissionResourceTypes...),
				},
				Description: "The type of the resource the permission applies to. Valid values: `CATALOG`, `DATABASE`, `TABLE`, `FUNCTION`, `VIEW`, `COLUMN_MASKING`.",
			},
			"access": resourceSchema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The access level granted, e.g. `ALL`, `SELECT`, `ALTER`, `CREATE`, `DROP`. A column masking grant uses `access = \"COLUMN_MASKING\"`: when `resource_type = \"COLUMN_MASKING\"` the access must carry that value too. The access is part of the permission identity: granting a different access to the same principal and resource creates a separate entry.",
			},
			"database": resourceSchema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The database the permission applies to. Required for `DATABASE`, `TABLE`, `FUNCTION`, `VIEW` and `COLUMN_MASKING` resource types; must be empty for `CATALOG`.",
			},
			"table": resourceSchema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The table the permission applies to. Required for (and only valid with) `resource_type = \"TABLE\"` and `resource_type = \"COLUMN_MASKING\"`. Table grants require the table to exist.",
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
					stringvalidator.RegexMatches(permissionExpireTimePattern, "expire_time must be either in the `yyyy-MM-dd'T'HH:mm:ss'Z'` format (e.g. `2027-01-01T00:00:00Z`) or a millisecond Unix timestamp (e.g. `1762398431157`)"),
				},
				Description: "The time the permission expires, either in the `yyyy-MM-dd'T'HH:mm:ss'Z'` format (e.g. `2027-01-01T00:00:00Z`) or as a millisecond Unix timestamp (e.g. `1762398431157`). Omitting it means the permission does not expire. Updating this field refreshes the expiry of the existing entry.",
			},
			"column_names": resourceSchema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The columns the permission applies to. The API stores columns only on a `COLUMN` permission, which this resource does not model: a `TABLE` or `COLUMN_MASKING` grant carrying `column_names` is rejected.",
			},
			"excluded_column_names": resourceSchema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The columns excluded from a `COLUMN` permission, which this resource does not model: a `TABLE` or `COLUMN_MASKING` grant carrying excluded columns is rejected.",
			},
			"row_filter_expression": resourceSchema.StringAttribute{
				Optional:    true,
				Description: "The row filter expression for TABLE-level permissions.",
			},
			"row_filter_predicate": resourceSchema.StringAttribute{
				Optional:    true,
				Description: "The row filter predicate for TABLE-level permissions.",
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
	if pairingErr := permissionAccessPairingError(identity.resourceType, identity.access); pairingErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), pairingErr.Error())
		return
	}
	deadline := r.permissionNow().Add(operationTimeout)

	// F-04 (formal review of review_b632a4f35a6e3296981cd831a761dfa8): a zero
	// or already-exhausted budget must fail fast instead of issuing a
	// pre-existence read and a grant whose retry loops then read the outer
	// cancel as a business failure of the create.
	if budgetErr := permissionOperationBudgetError(ctx, r.permRemainingUntil(deadline)); budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), budgetErr.Error())
		return
	}

	// BatchGrant is an upsert keyed by the permission identity, so an existing
	// identical entry must not be silently re-created; import manages it.
	existing, findErr := r.findPermissionByIdentity(ctx, identity, deadline)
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

	// Pre-grant budget self-check (review 266068865): the pre-existence read
	// above may have consumed the whole remaining budget, in which case the
	// service-layer guard would return DeadlineExceeded without the request
	// ever being issued — and the fail-closed recovery below would then write
	// phantom state for a grant that certainly did not happen. Failing here
	// keeps the create stateless when the budget is spent.
	if budgetErr := permissionOperationBudgetError(ctx, r.permRemainingUntil(deadline)); budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), budgetErr.Error())
		return
	}

	response, err := r.grantPermissions(ctx, identity.catalogId, []interface{}{requestObject}, r.permRemainingUntil(deadline))
	if err != nil {
		// An absent catalog proves the grant could not take effect: a
		// permission cannot outlive its catalog, so the create fails without
		// leaving anything behind.
		if isPermissionCatalogAbsentError(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s", permissionTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, identity.objectId(), permissionAction(identity.catalogId, "batchgrant"), errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		// The grant call failed, but BatchGrant is an upsert: a failure after
		// the server applied the request (e.g. a response transport error)
		// still leaves the entry granted. Fail closed (formal review F-02 of
		// review_1e1fc3783c9e3fa1938fd5f1704f8554): unless the entry is proven
		// absent, it is recorded in the state so the failed create keeps it
		// managed (tainted, reconciled or revoked by the next apply) instead
		// of orphaning the grant behind the error, where a retry is rejected
		// by the pre-existence check and needs a manual import.
		recovered, recoverErr := r.findPermissionByIdentity(ctx, identity, deadline)
		if recoverErr == nil && recovered != nil && permissionContentEqual(content, permissionContentFromObject(recovered)) {
			// The recovery read proves the exact entry is present: the grant
			// took effect and the failure was only about the response
			// transport.
			model, modelErr := permissionModelFromIdentityAndContent(ctx, identity, permissionContentFromObject(recovered), plan, plan.Timeouts)
			if modelErr != nil {
				resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), modelErr.Error())
				return
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
			return
		}
		if recoverErr != nil && isPermissionCatalogAbsentError(recoverErr) {
			// The catalog disappeared while recovering: nothing was granted
			// and nothing can be, so the create fails without state.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s", permissionTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, identity.objectId(), permissionAction(identity.catalogId, "batchgrant"), errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		// The entry may exist (the recovery read failed, the entry is not
		// visible yet, or it shows a different content): write what is known
		// so the next plan reconciles the difference instead of leaving the
		// possibly granted entry unmanaged.
		remoteContent := content
		if recoverErr == nil && recovered != nil {
			remoteContent = permissionContentFromObject(recovered)
		}
		model, modelErr := permissionModelFromIdentityAndContent(ctx, identity, remoteContent, plan, plan.Timeouts)
		if modelErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), modelErr.Error())
			return
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", permissionTypeName),
			fmt.Sprintf("%s; the grant may have taken effect, so the entry was written to the state to keep it managed",
				errs.WrapErrorf(err, errs.DefaultErrorMsg, identity.objectId(), permissionAction(identity.catalogId, "batchgrant"), errs.AlibabaCloudSdkGoERROR).Error()),
		)
		return
	}
	// The API can report per-entry failures with HTTP 200; the response body
	// is the only place they surface.
	if failureErr := permissionBatchFailureError(response, identity.describe()); failureErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), failureErr.Error())
		return
	}

	found, findErr := r.findPermissionByIdentity(ctx, identity, deadline)
	if findErr != nil || found == nil {
		// The grant has been applied server-side at this point (BatchGrant
		// succeeded and reported no per-entry failure): whatever fails next,
		// the granted permission must stay managed, or the failed create
		// leaves an orphaned grant whose retry is rejected by the
		// pre-existence check and needs a manual import.
		r.keepGrantedPermissionManaged(ctx, resp, plan, identity, content)
		if findErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s after create", permissionTypeName),
				errs.WrapErrorf(findErr, "listing permissions of catalog %s", identity.catalogId).Error(),
			)
		} else {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s after create", permissionTypeName),
				fmt.Sprintf("BatchGrantPermissions succeeded but the permission of %s is not visible in ListPermissions yet; the granted entry was written to the state so the next plan reconciles it", identity.describe()),
			)
		}
		return
	}
	remoteContent := permissionContentFromObject(found)
	if !permissionContentEqual(content, remoteContent) {
		// The grant took effect server-side: record the entry in the state so
		// Terraform keeps managing (and can revoke) it instead of leaving an
		// orphaned grant behind a failed create.
		model, modelErr := permissionModelFromIdentityAndContent(ctx, identity, remoteContent, plan, plan.Timeouts)
		if modelErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), modelErr.Error())
			return
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Verifying %s after create", permissionTypeName),
			fmt.Sprintf("the granted permission does not match the requested content: requested %s, remote %s; the granted entry was written to the state so the next plan exposes the remaining changes", content.describe(), remoteContent.describe()),
		)
		return
	}

	model, modelErr := permissionModelFromIdentityAndContent(ctx, identity, remoteContent, plan, plan.Timeouts)
	if modelErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", permissionTypeName), modelErr.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// keepGrantedPermissionManaged records the granted permission in the state
// when the post-grant read of a create fails or does not see the entry yet:
// the grant was applied server-side, so the entry stays managed (the failed
// create is tainted and a retry or refresh reconciles or revokes it) instead
// of being orphaned behind the error. A re-read that still returns the entry
// contributes its remote content; otherwise the planned content is used,
// which is exactly what the upsert sent.
func (r *permissionResource) keepGrantedPermissionManaged(ctx context.Context, resp *resource.CreateResponse, plan permissionResourceModel, identity permissionIdentity, content permissionContent) {
	found, err := r.findPermissionByIdentity(ctx, identity, r.permissionNow().Add(permissionReadTimeout))
	if err == nil && found != nil {
		content = permissionContentFromObject(found)
	}
	model, modelErr := permissionModelFromIdentityAndContent(ctx, identity, content, plan, plan.Timeouts)
	if modelErr != nil {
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

	deadline := r.permissionNow().Add(operationTimeout)

	identity := permissionIdentityFromModel(state)
	if identity.catalogId == "" && !state.Id.IsNull() {
		parsed, parseErr := permissionIdentityFromObjectId(state.Id.ValueString())
		if parseErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", permissionTypeName), parseErr.Error())
			return
		}
		identity = parsed
	}

	found, err := r.findPermissionByIdentity(ctx, identity, deadline)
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

	model, modelErr := permissionModelFromIdentityAndContent(ctx, identity, permissionContentFromObject(found), state, state.Timeouts)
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
	if pairingErr := permissionAccessPairingError(identity.resourceType, identity.access); pairingErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", permissionTypeName), pairingErr.Error())
		return
	}
	deadline := r.permissionNow().Add(operationTimeout)

	// F-04: same fast-fail as the create — a spent budget must surface as an
	// explicit DeadlineExceeded instead of an unbounded grant retry.
	if budgetErr := permissionOperationBudgetError(ctx, r.permRemainingUntil(deadline)); budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", permissionTypeName), budgetErr.Error())
		return
	}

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

	found, findErr := r.findPermissionByIdentity(ctx, identity, deadline)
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

	model, modelErr := permissionModelFromIdentityAndContent(ctx, identity, remoteContent, plan, plan.Timeouts)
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
	deadline := r.permissionNow().Add(operationTimeout)

	// F-04: a zero or already-exhausted budget must fail fast instead of
	// issuing an existence read and a revoke whose retry loop then reads the
	// outer cancel as a business failure of the delete.
	if budgetErr := permissionOperationBudgetError(ctx, r.permRemainingUntil(deadline)); budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", permissionTypeName), budgetErr.Error())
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

	// The destroy is idempotent: an entry already deleted outside Terraform
	// (or whose catalog is gone) is a completed destroy, not a failure.
	existing, findErr := r.findPermissionByIdentity(ctx, identity, deadline)
	if findErr != nil {
		if !isPermissionCatalogAbsentError(findErr) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: checking the permission identity", permissionTypeName),
				errs.WrapErrorf(findErr, "listing permissions of catalog %s", identity.catalogId).Error(),
			)
			return
		}
		return
	}
	if existing == nil {
		return
	}

	// BatchRevoke matches entries by identity only; content fields are not
	// part of the revoke body.
	revokeObject := permissionRequestObject(identity, permissionContent{})
	// Pre-revoke budget self-check (same class as the create-side guard of
	// review 266068865): the existence read above may have spent the whole
	// budget, and the service-layer guard would then report DeadlineExceeded
	// without the revoke being issued. Failing here attributes the error to
	// the caller's timeout instead of a misleading revoke failure.
	if budgetErr := permissionOperationBudgetError(ctx, r.permRemainingUntil(deadline)); budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", permissionTypeName), budgetErr.Error())
		return
	}
	var revokeErr error
	response, err := r.revokePermissions(ctx, identity.catalogId, []interface{}{revokeObject}, r.permRemainingUntil(deadline))
	if err != nil {
		// The permission cannot outlive its catalog.
		if isPermissionCatalogAbsentError(err) {
			return
		}
		revokeErr = err
	} else if failureErr := permissionBatchFailureError(response, identity.describe()); failureErr != nil {
		// A batch failure may only report that the entry is already gone; the
		// end state verified below decides whether the destroy completed.
		revokeErr = failureErr
	}

	// Verify the entry is actually gone, tolerating the ListPermissions
	// visibility delay the create path already waits out: revoking (or an
	// external delete racing the revoke) is only complete once the entry is
	// no longer listed.
	// F-04: the revoke above already succeeded, so a budget that is spent by
	// this point is reported as an explicit DeadlineExceeded instead of a
	// zero-iteration loop reading as the false "still present" failure. A
	// revoke that itself failed keeps its own error as the verdict.
	if revokeErr == nil && !r.permissionNow().Before(deadline) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", permissionTypeName),
			fmt.Errorf("verifying the revoke of %s: %w", identity.describe(), context.DeadlineExceeded).Error(),
		)
		return
	}
	for r.permissionNow().Before(deadline) {
		found, findErr := r.findPermissionByIdentity(ctx, identity, deadline)
		if findErr != nil {
			if isPermissionCatalogAbsentError(findErr) {
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: verifying the revoke", permissionTypeName),
				errs.WrapErrorf(findErr, "listing permissions of catalog %s", identity.catalogId).Error(),
			)
			return
		}
		if found == nil {
			return
		}
		if err := permissionPollWait(ctx, r.permDeletePollWaitDuration(deadline)); err != nil {
			// The poll is bounded by the deadline, but a cancelled or timed-out
			// apply must not keep sleeping: report the interruption so the
			// destroy re-runs and reconciles rather than waiting out the
			// remaining budget.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s", permissionTypeName),
				fmt.Sprintf("verifying the revoke of %s was interrupted before completion: %s; the revoke may still be applied, retry the destroy to reconcile", identity.describe(), err.Error()),
			)
			return
		}
	}
	if revokeErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", permissionTypeName),
			errs.WrapErrorf(revokeErr, errs.DefaultErrorMsg, identity.objectId(), permissionAction(identity.catalogId, "batchrevoke"), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	// The loop above can exit because the budget ran out mid-verification
	// (review 266068866): the clamp keeps the last wait within the deadline,
	// and an expired budget must be reported as DeadlineExceeded — the revoke
	// succeeded and only the verification was cut short — instead of the false
	// "still present" verdict. The "still present" error below remains the
	// defensive verdict for an entry that outlived a live verification window.
	if !r.permissionNow().Before(deadline) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", permissionTypeName),
			fmt.Errorf("verifying the revoke of %s: %w", identity.describe(), context.DeadlineExceeded).Error(),
		)
		return
	}
	resp.Diagnostics.AddError(
		fmt.Sprintf("Deleting %s", permissionTypeName),
		fmt.Sprintf("BatchRevokePermissions succeeded but the permission of %s is still present", identity.describe()),
	)
}

func (r *permissionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// findPermissionByIdentity returns the remote permission object with exactly
// this identity, or nil when absent. ListPermissions only supports the
// resource_type server-side filter; the identity is matched client-side. The
// deadline bounds the whole paged listing: the remaining time is recomputed
// per page so a multi-page listing cannot stretch one timeout into a
// per-page budget.
func (r *permissionResource) findPermissionByIdentity(ctx context.Context, identity permissionIdentity, deadline time.Time) (map[string]interface{}, error) {
	objects, err := listAllPermissions(ctx, func(resourceType, pageToken string, maxResults int) ([]interface{}, string, error) {
		return r.listPermissionsPage(ctx, identity.catalogId, resourceType, pageToken, maxResults, r.permRemainingUntil(deadline))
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
	case "TABLE", "COLUMN_MASKING":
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
	require := permissionResourceQualifiers[identity.resourceType]
	if require == nil {
		return fmt.Errorf("resource_type must be one of %s, got %q", strings.Join(permissionResourceTypes, ", "), identity.resourceType)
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

func permissionMaskingFromFramework(ctx context.Context, v types.Set) (map[string]permissionMaskingRule, error) {
	if v.IsNull() || v.IsUnknown() {
		return nil, nil
	}
	out := map[string]permissionMaskingRule{}
	for _, raw := range v.Elements() {
		object, ok := raw.(types.Object)
		if !ok {
			return nil, fmt.Errorf("column_masking contains a non-object element")
		}
		rule := permissionMaskingRule{}
		column := ""
		attributes := object.Attributes()
		if value, ok := attributes["column"].(types.String); ok && !value.IsNull() && !value.IsUnknown() {
			column = value.ValueString()
		}
		if column == "" {
			return nil, fmt.Errorf("column_masking requires a non-empty column")
		}
		if expression, ok := attributes["expression"].(types.String); ok && !expression.IsNull() && !expression.IsUnknown() {
			rule.expression = expression.ValueString()
		}
		if transform, ok := attributes["transform"].(types.String); ok && !transform.IsNull() && !transform.IsUnknown() {
			rule.transform = transform.ValueString()
		}
		if rule.expression == "" {
			return nil, fmt.Errorf("column_masking rule for column %q must set a non-empty expression", column)
		}
		if _, exists := out[column]; exists {
			return nil, fmt.Errorf("column_masking declares column %q more than once", column)
		}
		out[column] = rule
	}
	return out, nil
}

func permissionContentFromObject(object map[string]interface{}) permissionContent {
	content := permissionContent{
		expireTime: permissionExpireTimeValue(object["expireTime"]),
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

// permissionExpireTimeValue stringifies the remote expireTime echo. The API
// contract declares expireTime a string, but the ROA client decodes the JSON
// body with the standard library (no UseNumber), so a service that answers
// the millisecond timestamp as a JSON number hands back a float64 — and
// fmt.Sprint(1.762398431157e+12) produces scientific notation, a state string
// that then fails the expire-time equality and the attribute validation.
// F-09 (formal review of review_b632a4f35a6e3296981cd831a761dfa8): every
// numeric representation is formatted as a fixed-point integer so both remote
// representations normalize to the same state string.
func permissionExpireTimeValue(v interface{}) string {
	switch value := v.(type) {
	case nil:
		return ""
	case string:
		return value
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case json.Number:
		return value.String()
	case int:
		return strconv.Itoa(value)
	case int64:
		return strconv.FormatInt(value, 10)
	default:
		return permissionStringValue(v)
	}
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

// permissionContentEqual compares the content after normalizing nil/empty,
// list order, and the two expire_time representations, so a remote echo that
// is re-ordered, or that normalizes the configured expiry to the other
// representation, does not read as drift.
func permissionContentEqual(want, remote permissionContent) bool {
	if !permissionExpireTimeEqual(want.expireTime, remote.expireTime) {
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
		if !exists {
			return false
		}
		// transform is optional input that the API derives from the
		// expression; it only takes part in the comparison when the
		// configuration sets it, so an echoed transform does not read as a
		// mismatch of a rule that only configured the expression.
		if rule.expression != "" && rule.expression != remoteRule.expression {
			return false
		}
		if rule.transform != "" && rule.transform != remoteRule.transform {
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

// permissionExpireTimeEqual reports whether two expire_time strings denote the
// same instant. The attribute accepts both the `yyyy-MM-dd'T'HH:mm:ss'Z'`
// format and the millisecond Unix timestamp, and the service may echo the
// other representation than the one configured, so a raw string comparison
// would report an unchanged expiry as drift. Empty values only match empty
// values; values that parse as neither known form fall back to a raw
// comparison.
func permissionExpireTimeEqual(a, b string) bool {
	if a == b {
		return true
	}
	if a == "" || b == "" {
		return false
	}
	aTime, aOK := permissionParseExpireTime(a)
	bTime, bOK := permissionParseExpireTime(b)
	return aOK && bOK && aTime.Equal(bTime)
}

// permissionParseExpireTime parses one of the two accepted expire_time forms
// into an instant, reporting false for anything else.
func permissionParseExpireTime(value string) (time.Time, bool) {
	if t, err := time.Parse("2006-01-02T15:04:05Z", value); err == nil {
		return t, true
	}
	if ms, err := strconv.ParseInt(value, 10, 64); err == nil && len(value) == 13 {
		return time.UnixMilli(ms).UTC(), true
	}
	return time.Time{}, false
}

// permissionModelFromIdentityAndContent maps the identity and the remote
// content back onto the Terraform model. The null-ness of every optional
// attribute follows the configured model (the plan on create/update, the
// prior state on read): writing null for an explicit empty value (or a value
// for an omitted attribute) makes the final state differ from the plan and
// every apply fails with "Provider produced inconsistent result after apply".
// Only null configured values with an empty remote echo stay null; explicit
// values round-trip the remote echo, and a null configured value with remote
// data (the import path, whose state only carries the id) keeps the remote
// value.
func permissionModelFromIdentityAndContent(ctx context.Context, identity permissionIdentity, content permissionContent, configured permissionResourceModel, timeoutValue timeouts.Value) (*permissionResourceModel, error) {
	columnNames, diags := frameworkPermissionConfiguredStringList(ctx, configured.ColumnNames, content.columnNames)
	if diags.HasError() {
		return nil, fmt.Errorf("building column_names: %v", diags)
	}
	excludedColumnNames, diags := frameworkPermissionConfiguredStringList(ctx, configured.ExcludedColumnNames, content.excludedColumnNames)
	if diags.HasError() {
		return nil, fmt.Errorf("building excluded_column_names: %v", diags)
	}
	columnMasking, maskingDiags := frameworkPermissionConfiguredMasking(ctx, configured.ColumnMasking, content.columnMasking)
	if maskingDiags.HasError() {
		return nil, fmt.Errorf("building column_masking: %v", maskingDiags)
	}
	model := &permissionResourceModel{
		Id:                  types.StringValue(identity.objectId()),
		CatalogId:           permissionConfiguredString(configured.CatalogId, identity.catalogId),
		Principal:           permissionConfiguredString(configured.Principal, identity.principal),
		ResourceType:        permissionConfiguredString(configured.ResourceType, identity.resourceType),
		Access:              permissionConfiguredString(configured.Access, identity.access),
		Database:            permissionConfiguredString(configured.Database, identity.database),
		Table:               permissionConfiguredString(configured.Table, identity.table),
		Function:            permissionConfiguredString(configured.Function, identity.function),
		View:                permissionConfiguredString(configured.View, identity.view),
		ExpireTime:          permissionConfiguredExpireTime(configured.ExpireTime, content.expireTime),
		ColumnNames:         columnNames,
		ExcludedColumnNames: excludedColumnNames,
		RowFilterExpression: permissionConfiguredString(configured.RowFilterExpression, content.rowFilterExpression),
		RowFilterPredicate:  permissionConfiguredString(configured.RowFilterPredicate, content.rowFilterPredicate),
		ColumnMasking:       columnMasking,
		Timeouts:            timeoutValue,
	}
	return model, nil
}

// permissionConfiguredExpireTime keeps the configured representation of
// expire_time when it denotes the same instant the remote echoes: the
// attribute accepts both the ISO and the millisecond form, and a service that
// normalizes its echo to the other representation would otherwise flip the
// state on every write and read as drift against an unchanged plan. A
// null/unknown configured value keeps the remote value (the import path); a
// genuinely different instant also keeps the remote value so the drift stays
// visible instead of being silently absorbed.
func permissionConfiguredExpireTime(configured types.String, remote string) types.String {
	if configured.IsNull() || configured.IsUnknown() {
		if remote == "" {
			return types.StringNull()
		}
		return types.StringValue(remote)
	}
	if permissionExpireTimeEqual(configured.ValueString(), remote) {
		return types.StringValue(configured.ValueString())
	}
	return types.StringValue(remote)
}

// permissionConfiguredString writes the value only when the configured model
// carries the attribute explicitly; a null or unknown configured value stays
// null, and an explicit empty string stays an empty string. A configured null
// with a non-empty value is the import path (Read runs with a state holding
// only the id), where the remote value must reach the state instead of being
// dropped.
func permissionConfiguredString(configured types.String, value string) types.String {
	if configured.IsNull() || configured.IsUnknown() {
		if value == "" {
			return types.StringNull()
		}
		return types.StringValue(value)
	}
	return types.StringValue(value)
}

// frameworkPermissionConfiguredStringList writes the remote list only when
// the configured model carries the attribute explicitly; an explicit empty
// list stays an empty list instead of flipping to null. A configured null
// with a non-empty remote list is the import path, where the remote values
// must reach the state instead of being dropped.
//
// F-02 (formal review of review_b632a4f35a6e3296981cd831a761dfa8): the
// validation treats the list as a set (order-insensitive), but the state used
// to mirror the remote echo in the service's own order — a re-ordered echo
// then read as a permanent diff on every plan. The configured order is the
// authoritative one: the values the configuration lists keep their order, and
// values that only the remote carries (the import path, or a merge the next
// plan will expose) are appended sorted for determinism.
func frameworkPermissionConfiguredStringList(ctx context.Context, configured types.List, remote []string) (types.List, diag.Diagnostics) {
	if configured.IsNull() || configured.IsUnknown() {
		if len(remote) == 0 {
			return types.ListNull(types.StringType), nil
		}
		return types.ListValueFrom(ctx, types.StringType, remote)
	}
	var configuredValues []string
	if diags := configured.ElementsAs(ctx, &configuredValues, false); diags.HasError() {
		return types.ListNull(types.StringType), diags
	}
	// Multiset counting (review 266068867): a set intersection would collapse
	// duplicated remote echoes, so a configured ["a","a"] against a remote
	// echo ["a","a"] would produce ["a"] and fail the post-apply consistency
	// check. Counting occurrences keeps each configured copy matched to one
	// remote copy. F-09 (formal review of
	// review_6d4b7104bfbc3cb7b182e840ec17ac70): the schema no longer rejects
	// duplicate configurations, so this multiset path covers genuine
	// duplicated plans as well as duplicated remote echoes.
	remoteCounts := make(map[string]int, len(remote))
	for _, value := range remote {
		remoteCounts[value]++
	}
	values := make([]string, 0, len(configuredValues)+len(remote))
	for _, value := range configuredValues {
		if remoteCounts[value] > 0 {
			values = append(values, value)
			remoteCounts[value]--
		}
	}
	extras := make([]string, 0)
	for value, count := range remoteCounts {
		for i := 0; i < count; i++ {
			extras = append(extras, value)
		}
	}
	sort.Strings(extras)
	values = append(values, extras...)
	return types.ListValueFrom(ctx, types.StringType, values)
}

// frameworkPermissionConfiguredMasking writes the remote masking rules of the
// columns the configured model manages. Each rule attribute follows the same
// explicit-null rule: a field omitted in the configuration stays null instead
// of becoming an empty string.
func frameworkPermissionConfiguredMasking(ctx context.Context, configured types.Set, remote map[string]permissionMaskingRule) (types.Set, diag.Diagnostics) {
	if configured.IsNull() || configured.IsUnknown() {
		// The import path runs Read with a state holding only the id, so the
		// remote rules must reach the state instead of being dropped; an
		// omitted rule field reads back as null (an explicit empty string
		// cannot be recovered from the remote echo).
		if len(remote) == 0 {
			return types.SetNull(permissionMaskingRuleObjectType()), nil
		}
		var diags diag.Diagnostics
		columns := make([]string, 0, len(remote))
		for column := range remote {
			columns = append(columns, column)
		}
		sort.Strings(columns)
		elements := make([]attr.Value, 0, len(columns))
		for _, column := range columns {
			rule := remote[column]
			object, objectDiags := types.ObjectValue(permissionMaskingRuleObjectType().AttrTypes, map[string]attr.Value{
				"column":     types.StringValue(column),
				"expression": permissionStringOrNull(rule.expression),
				"transform":  permissionStringOrNull(rule.transform),
			})
			diags.Append(objectDiags...)
			elements = append(elements, object)
		}
		if diags.HasError() {
			return types.SetNull(permissionMaskingRuleObjectType()), diags
		}
		value, valueDiags := types.SetValue(permissionMaskingRuleObjectType(), elements)
		diags.Append(valueDiags...)
		return value, diags
	}
	var diags diag.Diagnostics
	elements := make([]attr.Value, 0, len(configured.Elements()))
	for _, raw := range configured.Elements() {
		attributes := map[string]attr.Value{}
		if object, ok := raw.(types.Object); ok {
			attributes = object.Attributes()
		}
		column := ""
		if value, ok := attributes["column"].(types.String); ok && !value.IsNull() && !value.IsUnknown() {
			column = value.ValueString()
		}
		remoteRule := remote[column]
		ruleAttributes := map[string]attr.Value{
			"column":     types.StringValue(column),
			"expression": types.StringNull(),
			"transform":  types.StringNull(),
		}
		if expression, ok := attributes["expression"].(types.String); ok && !expression.IsNull() && !expression.IsUnknown() {
			ruleAttributes["expression"] = types.StringValue(remoteRule.expression)
		}
		if transform, ok := attributes["transform"].(types.String); ok && !transform.IsNull() && !transform.IsUnknown() {
			ruleAttributes["transform"] = types.StringValue(remoteRule.transform)
		}
		object, objectDiags := types.ObjectValue(permissionMaskingRuleObjectType().AttrTypes, ruleAttributes)
		diags.Append(objectDiags...)
		if diags.HasError() {
			return types.SetNull(permissionMaskingRuleObjectType()), diags
		}
		elements = append(elements, object)
	}
	if diags.HasError() {
		return types.SetNull(permissionMaskingRuleObjectType()), diags
	}
	value, valueDiags := types.SetValue(permissionMaskingRuleObjectType(), elements)
	diags.Append(valueDiags...)
	return value, diags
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

func permissionMaskingRuleObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"column":     types.StringType,
		"expression": types.StringType,
		"transform":  types.StringType,
	}}
}
