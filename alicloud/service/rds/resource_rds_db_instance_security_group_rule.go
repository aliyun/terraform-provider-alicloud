package rds

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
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

const dbInstanceSecurityGroupRuleTypeName = "alicloud_rds_db_instance_security_group_rule"

const (
	dbInstanceSecurityGroupRuleCreateTimeout = 5 * time.Minute
	dbInstanceSecurityGroupRuleUpdateTimeout = 5 * time.Minute
	dbInstanceSecurityGroupRuleDeleteTimeout = 5 * time.Minute
	// The rollback of a failed create runs after the create operation
	// deadline is consumed, so it gets its own bounded budget instead of the
	// operation timeouts.
	dbInstanceSecurityGroupRuleRollbackTimeout = 5 * time.Minute
)

// dbInstanceSecurityGroupRuleIdSeparator joins the instance ID and the rule ID
// (sgr-xxx) into the Terraform resource ID "DBInstanceId:sgr-xxx".
const dbInstanceSecurityGroupRuleIdSeparator = ":"

// dbInstanceSecurityGroupRuleConditionPending reports a poll probe that has not
// observed its target state yet; it is a retryable condition, not a failure.
var dbInstanceSecurityGroupRuleConditionPending = errors.New("security group rule condition not met yet")

var (
	_ resource.Resource                = &dbInstanceSecurityGroupRuleResource{}
	_ resource.ResourceWithImportState = &dbInstanceSecurityGroupRuleResource{}
)

func NewDbInstanceSecurityGroupRuleResource() resource.Resource {
	return &dbInstanceSecurityGroupRuleResource{}
}

type dbInstanceSecurityGroupRuleResource struct {
	fwadapt.ResourceBase
}

type dbInstanceSecurityGroupRuleResourceModel struct {
	Id           types.String   `tfsdk:"id"`
	Timeouts     timeouts.Value `tfsdk:"timeouts"`
	InstanceId   types.String   `tfsdk:"instance_id"`
	PortRange    types.String   `tfsdk:"port_range"`
	IpProtocol   types.String   `tfsdk:"ip_protocol"`
	SourceCidrIp types.String   `tfsdk:"source_cidr_ip"`
	Description  types.String   `tfsdk:"description"`
}

func (r *dbInstanceSecurityGroupRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = dbInstanceSecurityGroupRuleTypeName
}

func (r *dbInstanceSecurityGroupRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an RDS DB instance security group rule.",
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
				Description: "The ID of the security group rule. It is formatted as `<db_instance_id>:<security_group_rule_id>`.",
			},
			"instance_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the RDS instance. Rules are bound to the instance's security group, so changing the instance requires a new rule.",
			},
			"port_range": schema.StringAttribute{
				Required:    true,
				Description: "The range of ports the rule opens, in the format `startPort/endPort`, for example `1/200`. Each port must be between 1 and 65535 and written in canonical decimal form (a leading zero is rejected), and the start port must not exceed the end port.",
				Validators: []validator.String{
					dbInstanceSecurityGroupRulePortRangeValidator{},
				},
			},
			"ip_protocol": schema.StringAttribute{
				Required:    true,
				Description: "The transport layer protocol. Valid values: `TCP` and `UDP`. The create API tolerates an omitted protocol, but ModifyDBInstanceSecurityGroupRule requires it, so the resource requires it up front to keep every later update expressible.",
				Validators: []validator.String{
					stringvalidator.OneOf("TCP", "UDP"),
				},
			},
			"source_cidr_ip": schema.StringAttribute{
				Required:    true,
				Description: "The source IP address range in IPv4 CIDR format (for example `10.0.0.0/8`); a single address is written as its `/32` CIDR form (for example `10.0.0.1/32`). The value must be the masked form of the block.",
				Validators: []validator.String{
					dbInstanceSecurityGroupRuleCidrValidator{},
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "The description of the security group rule. The create API accepts an omitted description, but the provider always sends the configured value (an unset one as an empty string) because the modify API requires the parameter. The API stores an empty description as the literal string `null` and echoes it back, so the provider reads it as empty; a description deliberately set to the literal `null` is read back as empty too.",
			},
		},
	}
}

// dbInstanceSecurityGroupRulePortRangeValidator checks the "startPort/endPort"
// contract (each port 1~65535, start <= end, canonical decimal form) at plan
// time. The canonical form is required because the read-back and the data
// source filter compare port ranges as strings: strconv.Atoi also accepts a
// plus sign and leading zeros, so a plan value like "02383/02383" that the API
// echoes as "2383/2383" would never compare equal again.
type dbInstanceSecurityGroupRulePortRangeValidator struct{}

func (v dbInstanceSecurityGroupRulePortRangeValidator) Description(context.Context) string {
	return "The value must be startPort/endPort with each port between 1 and 65535 written in canonical decimal form."
}

func (v dbInstanceSecurityGroupRulePortRangeValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v dbInstanceSecurityGroupRulePortRangeValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	value := req.ConfigValue.ValueString()
	parts := strings.Split(value, "/")
	if len(parts) != 2 {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid port range", fmt.Sprintf("The port range %q must be formatted as startPort/endPort, for example 1/200.", value))
		return
	}
	ports := make([]int, 0, len(parts))
	for _, part := range parts {
		port, err := strconv.Atoi(part)
		if err != nil || port < 1 || port > 65535 || strconv.Itoa(port) != part {
			resp.Diagnostics.AddAttributeError(req.Path, "Invalid port range", fmt.Sprintf("The port %q in %q is not an integer between 1 and 65535 written in canonical decimal form (no leading zeros, plus sign or spaces).", part, value))
			return
		}
		ports = append(ports, port)
	}
	if ports[0] > ports[1] {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid port range", fmt.Sprintf("The start port %d in %q is greater than the end port %d.", ports[0], value, ports[1]))
	}
}

// dbInstanceSecurityGroupRuleCidrValidator accepts only an IPv4 CIDR block in
// its masked form. A required attribute cannot be rewritten by the provider
// between config and plan, so values the API would echo differently (a bare
// address, or a prefix with host bits set) are rejected up front instead of
// being normalized at plan time.
type dbInstanceSecurityGroupRuleCidrValidator struct{}

func (v dbInstanceSecurityGroupRuleCidrValidator) Description(context.Context) string {
	return "The value must be an IPv4 CIDR block in its masked form."
}

func (v dbInstanceSecurityGroupRuleCidrValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v dbInstanceSecurityGroupRuleCidrValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	value := req.ConfigValue.ValueString()
	prefix, err := netip.ParsePrefix(value)
	if err != nil || !prefix.Addr().Is4() {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid source CIDR", fmt.Sprintf("The value %q is not a valid IPv4 CIDR block; a single IPv4 address must be written as its /32 form, for example 10.0.0.1/32.", value))
		return
	}
	if prefix != prefix.Masked() {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid source CIDR", fmt.Sprintf("The value %q has host bits set; use the masked form %q.", value, prefix.Masked().String()))
	}
}

func (r *dbInstanceSecurityGroupRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dbInstanceSecurityGroupRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, dbInstanceSecurityGroupRuleCreateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the create write and the read-back that locates the
	// new rule: CreateDBInstanceSecurityGroupRule returns only Code/Message, so
	// the rule's sgr-xxx ID must be discovered through Describe.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	client := r.Meta()

	// Snapshot the rule IDs that already exist so the read-back can prefer the
	// rule this create added over a pre-existing one with equal attributes, and
	// a failed read-back can roll back only the newly created rule. Describing
	// before the create keeps a rule from being written whose existence cannot
	// be verified afterwards.
	preExisting := map[string]struct{}{}
	if permissions, _, describeErr := dbInstanceSecurityGroupRuleDescribe(opCtx, client, plan.InstanceId.ValueString()); describeErr == nil {
		for i := range permissions {
			preExisting[permissions[i].SecurityGroupRuleId] = struct{}{}
		}
	} else {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", dbInstanceSecurityGroupRuleTypeName, dbInstanceSecurityGroupRuleDescribeAction),
			describeErr.Error(),
		)
		return
	}

	// The description is always sent, even when unset: a create that omits the
	// parameter leaves the rule with the literal description "null" (observed
	// via the Describe response), and ModifyDBInstanceSecurityGroupRule
	// requires the parameter anyway. The read-back comparison normalizes that
	// echo, so the created rule matches whether the API keeps the empty string
	// or materializes "null" for it.
	request := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": plan.InstanceId.ValueString(),
		"PortRange":    plan.PortRange.ValueString(),
		"IpProtocol":   plan.IpProtocol.ValueString(),
		"SourceCidrIp": plan.SourceCidrIp.ValueString(),
		"Description":  dbInstanceSecurityGroupRulePlannedDescription(&plan),
	}

	// The create API has no ClientToken, so a retried create can duplicate the
	// rule: only the non-idempotent preset is used, which retries nothing that
	// may follow the write.
	response, err := helper.RetryWithPolicy(opCtx, operationTimeout, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPost("Rds", "2014-08-15", dbInstanceSecurityGroupRuleCreateAction, nil, request, false)
	})
	logs.AddDebug(dbInstanceSecurityGroupRuleCreateAction, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", dbInstanceSecurityGroupRuleTypeName, dbInstanceSecurityGroupRuleCreateAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, plan.InstanceId.ValueString(), dbInstanceSecurityGroupRuleCreateAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// The rule may not be visible in Describe immediately after the create is
	// accepted, so poll until it matches the created attributes.
	permission, err := dbInstanceSecurityGroupRuleWaitForMatch(opCtx, client, &plan, preExisting)
	if err != nil {
		// The create write may have taken effect even though the read-back
		// failed, so delete the rules this create added; an orphan rule the
		// resource no longer manages would be recreated on the next apply.
		// The rollback runs on its own context: the read-back that just
		// failed consumed the operation deadline, and a rollback started on
		// that expired context would fail before describing anything, so the
		// cleanup would never run. The rollback budget is bounded so a hung
		// cleanup cannot extend the failed create beyond one more window.
		rollbackCtx, rollbackCancel := context.WithTimeout(ctx, dbInstanceSecurityGroupRuleRollbackTimeout)
		defer rollbackCancel()
		dbInstanceSecurityGroupRuleRollbackCreated(rollbackCtx, client, &plan, preExisting)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading back the new rule via %s", dbInstanceSecurityGroupRuleTypeName, dbInstanceSecurityGroupRuleDescribeAction),
			err.Error(),
		)
		return
	}
	state := dbInstanceSecurityGroupRuleState(plan.InstanceId.ValueString(), permission, plan.Description)
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *dbInstanceSecurityGroupRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dbInstanceSecurityGroupRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId, ruleId, err := dbInstanceSecurityGroupRuleParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing the resource ID", dbInstanceSecurityGroupRuleTypeName),
			err.Error(),
		)
		return
	}

	permission, found, err := dbInstanceSecurityGroupRuleFindById(ctx, r.Meta(), instanceId, ruleId)
	if err != nil {
		if dbInstanceSecurityGroupRuleIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		if dbInstanceSecurityGroupRuleInstanceDeleted(ctx, r.Meta(), instanceId) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", dbInstanceSecurityGroupRuleTypeName, dbInstanceSecurityGroupRuleDescribeAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, dbInstanceSecurityGroupRuleDescribeAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	// The API echoes an empty description both for an unset one and for a
	// removed one, and may materialize an unset one as the literal "null"; the
	// echo is normalized, so the prior state's description is carried over: an
	// explicitly configured empty (or literal "null") description stays as
	// configured instead of re-proposing a change on every plan. A prior
	// description with real content is not carried over an empty echo: the
	// rule was cleared out of band, and the empty value exposes the drift so
	// the next plan proposes the configured description again.
	model := dbInstanceSecurityGroupRuleState(instanceId, permission, state.Description)
	if dbInstanceSecurityGroupRuleEchoDescription(permission.Rule.Description) == "" &&
		!state.Description.IsNull() &&
		dbInstanceSecurityGroupRuleEchoDescription(state.Description.ValueString()) != "" {
		model.Description = types.StringValue("")
	}
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *dbInstanceSecurityGroupRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state dbInstanceSecurityGroupRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, dbInstanceSecurityGroupRuleUpdateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the modify write and the read-back that confirms the
	// new attributes, so the total update time stays within the configured
	// timeout instead of doubling it.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	instanceId, ruleId, err := dbInstanceSecurityGroupRuleParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: parsing the resource ID", dbInstanceSecurityGroupRuleTypeName),
			err.Error(),
		)
		return
	}

	// ModifyDBInstanceSecurityGroupRule requires every rule attribute, so the
	// whole rule body is always sent; an unset description is sent as "".
	client := r.Meta()
	request := map[string]interface{}{
		"RegionId":            client.RegionId,
		"DBInstanceId":        instanceId,
		"SecurityGroupRuleId": ruleId,
		"PortRange":           plan.PortRange.ValueString(),
		"IpProtocol":          plan.IpProtocol.ValueString(),
		"SourceCidrIp":        plan.SourceCidrIp.ValueString(),
		"Description":         dbInstanceSecurityGroupRulePlannedDescription(&plan),
	}

	policy := helper.DefaultWritePolicy()
	response, err := helper.RetryWithPolicy(opCtx, operationTimeout, policy, func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPost("Rds", "2014-08-15", dbInstanceSecurityGroupRuleModifyAction, nil, request, false)
	})
	logs.AddDebug(dbInstanceSecurityGroupRuleModifyAction, response, request)
	if err != nil {
		if dbInstanceSecurityGroupRuleIsNotFound(err) {
			// Update must not remove the state: returning a null object here
			// fails the framework contract. The rule or instance is gone, so
			// the error tells the user to refresh, and the next Read removes
			// the resource.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", dbInstanceSecurityGroupRuleTypeName, dbInstanceSecurityGroupRuleModifyAction),
				fmt.Sprintf("the security group rule %s%s%s or its instance no longer exists; refresh the state so the resource is removed: %s", instanceId, dbInstanceSecurityGroupRuleIdSeparator, ruleId, err.Error()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling %s", dbInstanceSecurityGroupRuleTypeName, dbInstanceSecurityGroupRuleModifyAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, dbInstanceSecurityGroupRuleModifyAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// Read the rule back after the modify. The rule is located by its ID: the
	// instance may hold several rules with equal attributes, and a plan-based
	// match could rebind this resource to another rule's sgr ID. The attributes
	// settle asynchronously, so the poll waits until the described rule equals
	// the planned one, including the description.
	permission, err := dbInstanceSecurityGroupRulePollForModify(opCtx, client, operationTimeout, instanceId, ruleId, &plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading back the modified rule via %s", dbInstanceSecurityGroupRuleTypeName, dbInstanceSecurityGroupRuleDescribeAction),
			err.Error(),
		)
		return
	}
	model := dbInstanceSecurityGroupRuleState(instanceId, permission, plan.Description)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *dbInstanceSecurityGroupRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dbInstanceSecurityGroupRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, dbInstanceSecurityGroupRuleDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the delete write and the wait for the rule to
	// disappear from Describe, so the total delete time stays within the
	// configured timeout instead of doubling it.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	instanceId, ruleId, err := dbInstanceSecurityGroupRuleParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: parsing the resource ID", dbInstanceSecurityGroupRuleTypeName),
			err.Error(),
		)
		return
	}

	client := r.Meta()
	request := map[string]interface{}{
		"RegionId":             client.RegionId,
		"DBInstanceId":         instanceId,
		"SecurityGroupRuleIds": ruleId,
		"ClientToken":          helper.BuildClientToken(dbInstanceSecurityGroupRuleDeleteAction),
	}

	policy := helper.DefaultWritePolicy()
	response, err := helper.RetryWithPolicy(opCtx, operationTimeout, policy, func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPost("Rds", "2014-08-15", dbInstanceSecurityGroupRuleDeleteAction, nil, request, false)
	})
	if dbInstanceSecurityGroupRuleIsNotFound(err) {
		// The rule or its instance is already gone; the delete is done.
		err = nil
	}
	if err != nil && dbInstanceSecurityGroupRuleInstanceDeleted(opCtx, client, instanceId) {
		// The parent instance is gone, so the rule is gone with it; the rule
		// describe answers a deleted instance with a sustained 500 instead of
		// a not-found error, which must not block a destroy. The check runs on
		// the delete operation context so it spends the remaining delete
		// budget instead of extending the operation with a fresh one.
		err = nil
	}
	logs.AddDebug(dbInstanceSecurityGroupRuleDeleteAction, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", dbInstanceSecurityGroupRuleTypeName, dbInstanceSecurityGroupRuleDeleteAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, dbInstanceSecurityGroupRuleDeleteAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// Confirm the rule is gone from the instance's permission list; the delete
	// write is accepted before the rule disappears from Describe.
	waitErr := dbInstanceSecurityGroupRulePoll(opCtx, operationTimeout, func() (bool, error) {
		_, found, err := dbInstanceSecurityGroupRuleFindById(opCtx, client, instanceId, ruleId)
		if err != nil {
			if dbInstanceSecurityGroupRuleIsNotFound(err) {
				return true, nil
			}
			if dbInstanceSecurityGroupRuleInstanceDeleted(opCtx, client, instanceId) {
				return true, nil
			}
			return false, err
		}
		return !found, nil
	})
	if waitErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the rule to disappear", dbInstanceSecurityGroupRuleTypeName),
			waitErr.Error(),
		)
		return
	}
}

func (r *dbInstanceSecurityGroupRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// dbInstanceSecurityGroupRuleState maps a described permission onto the
// resource model. plannedDescription carries the planned (or, in Read, prior
// state) description for the empty-echo case: the API echoes an empty
// description both for an unset one and for a removed one, so the state
// mirrors the plan (null stays null) instead of materializing an empty string
// that Terraform rejects after apply. The timeouts block is carried over by
// the caller because it follows the plan or the prior state rather than the
// API response.
func dbInstanceSecurityGroupRuleState(instanceId string, permission *dbInstanceSecurityGroupRulePermission, plannedDescription types.String) dbInstanceSecurityGroupRuleResourceModel {
	description := types.StringNull()
	if echo := dbInstanceSecurityGroupRuleEchoDescription(permission.Rule.Description); echo != "" {
		description = types.StringValue(echo)
	} else if !plannedDescription.IsNull() {
		description = types.StringValue(plannedDescription.ValueString())
	}
	return dbInstanceSecurityGroupRuleResourceModel{
		Id:           types.StringValue(fmt.Sprintf("%s%s%s", instanceId, dbInstanceSecurityGroupRuleIdSeparator, permission.SecurityGroupRuleId)),
		InstanceId:   types.StringValue(instanceId),
		PortRange:    types.StringValue(permission.Rule.PortRange),
		IpProtocol:   types.StringValue(permission.Rule.IpProtocol),
		SourceCidrIp: types.StringValue(dbInstanceSecurityGroupRuleNormalizeCidr(permission.Rule.SourceCidrIp)),
		Description:  description,
	}
}

// dbInstanceSecurityGroupRuleParseId splits "DBInstanceId:sgr-xxx" back into
// its two parts.
func dbInstanceSecurityGroupRuleParseId(id string) (string, string, error) {
	parts := strings.SplitN(id, dbInstanceSecurityGroupRuleIdSeparator, 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid resource ID %q: the ID must be formatted as <db_instance_id>:<security_group_rule_id>", id)
	}
	return parts[0], parts[1], nil
}

// dbInstanceSecurityGroupRulePoll retries the probe until it returns true, the
// timeout expires or the probe fails terminally.
func dbInstanceSecurityGroupRulePoll(ctx context.Context, timeout time.Duration, probe func() (bool, error)) error {
	policy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return errors.Is(err, dbInstanceSecurityGroupRuleConditionPending)
	})
	return helper.Retry(ctx, timeout, policy, func() error {
		done, err := probe()
		if err != nil {
			return err
		}
		if done {
			return nil
		}
		return dbInstanceSecurityGroupRuleConditionPending
	})
}

// dbInstanceSecurityGroupRulePollForModify waits until the rule with the given
// sgr ID exists and its described attributes equal the planned ones. Locating
// the rule by ID keeps the managed identity stable when the instance holds
// several rules with equal attributes.
func dbInstanceSecurityGroupRulePollForModify(ctx context.Context, client *connectivity.AliyunClient, timeout time.Duration, instanceId, ruleId string, plan *dbInstanceSecurityGroupRuleResourceModel) (*dbInstanceSecurityGroupRulePermission, error) {
	expectedDescription := dbInstanceSecurityGroupRuleExpectedDescription(plan)
	var permission *dbInstanceSecurityGroupRulePermission
	err := dbInstanceSecurityGroupRulePoll(ctx, timeout, func() (bool, error) {
		found, _, err := dbInstanceSecurityGroupRuleFindById(ctx, client, instanceId, ruleId)
		if err != nil {
			return false, err
		}
		if found == nil {
			return false, nil
		}
		permission = found
		return dbInstanceSecurityGroupRuleMatches(found, plan) && dbInstanceSecurityGroupRuleEchoDescription(found.Rule.Description) == expectedDescription, nil
	})
	if err != nil {
		return nil, err
	}
	if permission == nil {
		return nil, fmt.Errorf("the modified rule %s%s%s was not found via %s", instanceId, dbInstanceSecurityGroupRuleIdSeparator, ruleId, dbInstanceSecurityGroupRuleDescribeAction)
	}
	return permission, nil
}

// dbInstanceSecurityGroupRuleWaitForMatch polls Describe until the newly
// created rule appears. The create API returns no rule ID, so the rule is
// located by matching the created attributes, including the description; both
// the planned and the described description are normalized, so a planned value
// the API stores as the literal "null" (an unset or literal-"null" one)
// matches its empty echo. The rule IDs captured before the create decide which
// match is the created rule: only a match whose ID is new is bound, because a
// pre-existing rule with equal attributes may belong to another resource, and
// binding it could silently take over a rule this resource did not create.
// Without a new match the create fails (and the caller rolls the created rules
// back); an existing rule can be managed through `terraform import` instead.
func dbInstanceSecurityGroupRuleWaitForMatch(ctx context.Context, client *connectivity.AliyunClient, plan *dbInstanceSecurityGroupRuleResourceModel, preExisting map[string]struct{}) (*dbInstanceSecurityGroupRulePermission, error) {
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(dbInstanceSecurityGroupRuleCreateTimeout)
	}
	expectedDescription := dbInstanceSecurityGroupRuleExpectedDescription(plan)
	var lastErr error
	for {
		permissions, _, err := dbInstanceSecurityGroupRuleDescribe(ctx, client, plan.InstanceId.ValueString())
		if err == nil {
			var created *dbInstanceSecurityGroupRulePermission
			for i := range permissions {
				permission := &permissions[i]
				if !dbInstanceSecurityGroupRuleMatches(permission, plan) || dbInstanceSecurityGroupRuleEchoDescription(permission.Rule.Description) != expectedDescription {
					continue
				}
				if _, ok := preExisting[permission.SecurityGroupRuleId]; ok {
					continue
				}
				created = permission
				break
			}
			if created != nil {
				return created, nil
			}
			lastErr = fmt.Errorf("%s returned no new rule matching ipProtocol=%q, portRange=%q, sourceCidrIp=%q, description=%q", dbInstanceSecurityGroupRuleDescribeAction, plan.IpProtocol.ValueString(), plan.PortRange.ValueString(), plan.SourceCidrIp.ValueString(), expectedDescription)
		} else {
			// A terminal describe error cannot become visible by waiting; fail
			// with the real cause instead of polling until the create timeout.
			if helper.ClassifyRetryError(err, nil) == helper.RetryClassNonRetryable {
				return nil, err
			}
			lastErr = err
		}
		if time.Until(deadline) <= 0 {
			return nil, fmt.Errorf("the created rule did not become visible via %s within the create timeout: %s", dbInstanceSecurityGroupRuleDescribeAction, lastErr)
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("waiting for the created rule was cancelled: %s", lastErr)
		case <-time.After(3 * time.Second):
		}
	}
}

// dbInstanceSecurityGroupRuleRollbackCreated deletes the rules the failed
// create added: those matching the planned rule attributes whose IDs were
// absent before the create. The description is deliberately not part of the
// match: the write may have materialized the unset description as the literal
// "null", and a rule left behind by this create stays visible to every
// instance of the VPC-wide security group, so an orphan must not survive a
// failed read-back on an echo quirk. Failures are logged rather than raised,
// because the read-back error that triggered the rollback is the actionable
// one.
func dbInstanceSecurityGroupRuleRollbackCreated(ctx context.Context, client *connectivity.AliyunClient, plan *dbInstanceSecurityGroupRuleResourceModel, preExisting map[string]struct{}) {
	// Bound the describe so a slow rule list leaves time for the deletes.
	describeCtx, describeCancel := context.WithTimeout(ctx, 1*time.Minute)
	permissions, _, err := dbInstanceSecurityGroupRuleDescribe(describeCtx, client, plan.InstanceId.ValueString())
	describeCancel()
	if err != nil {
		logs.AddDebug(dbInstanceSecurityGroupRuleDescribeAction, map[string]interface{}{
			"note":         "rolling back the created rule failed: the rule list could not be described",
			"dbInstanceId": plan.InstanceId.ValueString(),
			"error":        err.Error(),
		})
		return
	}
	for i := range permissions {
		permission := &permissions[i]
		if _, ok := preExisting[permission.SecurityGroupRuleId]; ok {
			continue
		}
		if !dbInstanceSecurityGroupRuleMatches(permission, plan) {
			continue
		}
		// A cancelled rollback must not send more writes: the parent operation
		// is already gone, and the delete would run on borrowed time.
		if err := ctx.Err(); err != nil {
			logs.AddDebug(dbInstanceSecurityGroupRuleDeleteAction, map[string]interface{}{
				"note":   "the rollback stopped before deleting the remaining created rules because the rollback context is done",
				"ruleId": permission.SecurityGroupRuleId,
				"error":  err.Error(),
			})
			return
		}
		request := map[string]interface{}{
			"RegionId":             client.RegionId,
			"DBInstanceId":         plan.InstanceId.ValueString(),
			"SecurityGroupRuleIds": permission.SecurityGroupRuleId,
		}
		policy := helper.DefaultWritePolicy()
		if _, rpcErr := helper.RetryWithPolicy(ctx, 0, policy, func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPost("Rds", "2014-08-15", dbInstanceSecurityGroupRuleDeleteAction, nil, request, false)
		}); rpcErr != nil {
			logs.AddDebug(dbInstanceSecurityGroupRuleDeleteAction, map[string]interface{}{
				"note":   "rolling back the created rule failed",
				"ruleId": permission.SecurityGroupRuleId,
				"error":  rpcErr.Error(),
			})
		}
	}
}

// dbInstanceSecurityGroupRuleMatches compares a described permission with the
// planned rule attributes. The protocol comparison is case-insensitive because
// the response uses the same casing as the request but the contract only
// names the two values. The port range and source CIDR comparisons are
// semantic: a port range the API echoes with leading zeros compares equal to
// its canonical decimal form, and a bare IPv4 address and its /32 form, or a
// prefix with host bits set and its masked form, describe the same source
// range, which the API may echo in either form.
func dbInstanceSecurityGroupRuleMatches(permission *dbInstanceSecurityGroupRulePermission, plan *dbInstanceSecurityGroupRuleResourceModel) bool {
	return strings.EqualFold(permission.Rule.IpProtocol, plan.IpProtocol.ValueString()) &&
		dbInstanceSecurityGroupRuleNormalizePortRange(permission.Rule.PortRange) == dbInstanceSecurityGroupRuleNormalizePortRange(plan.PortRange.ValueString()) &&
		dbInstanceSecurityGroupRuleNormalizeCidr(permission.Rule.SourceCidrIp) == dbInstanceSecurityGroupRuleNormalizeCidr(plan.SourceCidrIp.ValueString())
}

// dbInstanceSecurityGroupRuleNormalizePortRange renders a port range in its
// canonical "startPort/endPort" decimal form so equal ranges compare equal
// even when one side carries a non-canonical form, for example a leading zero
// the API kept from the request. Values that do not parse into two
// in-range ports are compared as-is; the schema validators have already
// rejected such a config side.
func dbInstanceSecurityGroupRuleNormalizePortRange(value string) string {
	parts := strings.Split(value, "/")
	if len(parts) != 2 {
		return value
	}
	start, startErr := strconv.Atoi(parts[0])
	end, endErr := strconv.Atoi(parts[1])
	if startErr != nil || endErr != nil || start < 1 || start > 65535 || end < 1 || end > 65535 {
		return value
	}
	return fmt.Sprintf("%d/%d", start, end)
}

// dbInstanceSecurityGroupRuleNormalizeCidr renders a source CIDR in its
// canonical masked form so that equal ranges compare equal. Values that do
// not parse are compared as-is; the schema validator has already rejected
// the config side.
func dbInstanceSecurityGroupRuleNormalizeCidr(value string) string {
	if !strings.Contains(value, "/") {
		value = value + "/32"
	}
	prefix, err := netip.ParsePrefix(value)
	if err != nil {
		return value
	}
	return prefix.Masked().String()
}

// dbInstanceSecurityGroupRulePlannedDescription renders the planned
// description as the string the write APIs send: an unset description is an
// empty one.
func dbInstanceSecurityGroupRulePlannedDescription(plan *dbInstanceSecurityGroupRuleResourceModel) string {
	if plan.Description.IsNull() {
		return ""
	}
	return plan.Description.ValueString()
}

// dbInstanceSecurityGroupRuleExpectedDescription renders the planned
// description in the same normalized form the described echo takes, so the
// read-back comparisons treat a planned literal "null" as the empty
// description the API stores and echoes for it.
func dbInstanceSecurityGroupRuleExpectedDescription(plan *dbInstanceSecurityGroupRuleResourceModel) string {
	return dbInstanceSecurityGroupRuleEchoDescription(dbInstanceSecurityGroupRulePlannedDescription(plan))
}
