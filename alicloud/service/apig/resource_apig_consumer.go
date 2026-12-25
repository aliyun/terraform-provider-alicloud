package apig

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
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
	consumerTypeName = "alicloud_apig_consumer"
	// consumerTimeout replaces the SDKv2 resource-level create/update/delete
	// default timeouts (5 minutes each); terraform-plugin-framework does not
	// support user-configurable resource timeouts yet.
	consumerTimeout = 5 * time.Minute
)

var (
	_ resource.Resource                = &consumerResource{}
	_ resource.ResourceWithImportState = &consumerResource{}
)

// NewConsumerResource is referenced from the ServicePackage registration.
func NewConsumerResource() resource.Resource {
	return &consumerResource{}
}

type consumerResource struct {
	fwadapt.ResourceBase
}

type consumerResourceModel struct {
	Id                   types.String                       `tfsdk:"id"`
	ConsumerId           types.String                       `tfsdk:"consumer_id"`
	Name                 types.String                       `tfsdk:"name"`
	Description          types.String                       `tfsdk:"description"`
	GatewayType          types.String                       `tfsdk:"gateway_type"`
	Enable               types.Bool                         `tfsdk:"enable"`
	DeployStatus         types.String                       `tfsdk:"deploy_status"`
	CreateTimestamp      types.Int64                        `tfsdk:"create_timestamp"`
	UpdateTimestamp      types.Int64                        `tfsdk:"update_timestamp"`
	JwtIdentityConfig    *consumerJwtIdentityConfigModel    `tfsdk:"jwt_identity_config"`
	AkSkIdentityConfigs  []consumerAkSkIdentityConfigModel  `tfsdk:"ak_sk_identity_configs"`
	ApiKeyIdentityConfig *consumerApiKeyIdentityConfigModel `tfsdk:"apikey_identity_config"`
	// consumer_groups is a computed ListAttribute, so the model field must be
	// types.List: during plan Terraform sends an unknown value for computed
	// lists, which a struct-slice target cannot handle.
	ConsumerGroups types.List `tfsdk:"consumer_groups"`
}

type consumerJwtIdentityConfigModel struct {
	Type                 types.String                         `tfsdk:"type"`
	SecretType           types.String                         `tfsdk:"secret_type"`
	RemoteJwks           types.String                         `tfsdk:"remote_jwks"`
	Jwks                 types.String                         `tfsdk:"jwks"`
	JwtTokenConfig       *consumerJwtTokenConfigModel         `tfsdk:"jwt_token_config"`
	JwtPayloadConfig     *consumerJwtPayloadConfigModel       `tfsdk:"jwt_payload_config"`
	ClaimsToHeadersConfs []consumerClaimsToHeadersConfigModel `tfsdk:"claims_to_headers_configs"`
}

type consumerJwtTokenConfigModel struct {
	Position types.String `tfsdk:"position"`
	Key      types.String `tfsdk:"key"`
	Prefix   types.String `tfsdk:"prefix"`
	Pass     types.Bool   `tfsdk:"pass"`
}

type consumerJwtPayloadConfigModel struct {
	PayloadKeyName  types.String `tfsdk:"payload_key_name"`
	PayloadKeyValue types.String `tfsdk:"payload_key_value"`
}

type consumerClaimsToHeadersConfigModel struct {
	Claim    types.String `tfsdk:"claim"`
	Header   types.String `tfsdk:"header"`
	Override types.Bool   `tfsdk:"override"`
}

type consumerAkSkIdentityConfigModel struct {
	Type         types.String `tfsdk:"type"`
	GenerateMode types.String `tfsdk:"generate_mode"`
	Ak           types.String `tfsdk:"ak"`
	Sk           types.String `tfsdk:"sk"`
}

type consumerApiKeyIdentityConfigModel struct {
	Type          types.String                    `tfsdk:"type"`
	ApikeySource  *consumerApikeySourceModel      `tfsdk:"apikey_source"`
	ApikeySources []consumerApikeySourceModel     `tfsdk:"apikey_sources"`
	Credentials   []consumerApikeyCredentialModel `tfsdk:"credentials"`
}

type consumerApikeySourceModel struct {
	Source types.String `tfsdk:"source"`
	Value  types.String `tfsdk:"value"`
}

type consumerApikeyCredentialModel struct {
	GenerateMode types.String `tfsdk:"generate_mode"`
	Apikey       types.String `tfsdk:"apikey"`
}

type consumerConsumerGroupModel struct {
	ConsumerGroupId types.String `tfsdk:"consumer_group_id"`
	Name            types.String `tfsdk:"name"`
	Description     types.String `tfsdk:"description"`
	JoinTimestamp   types.Int64  `tfsdk:"join_timestamp"`
}

var consumerConsumerGroupsAttrTypes = map[string]attr.Type{
	"consumer_group_id": types.StringType,
	"name":              types.StringType,
	"description":       types.StringType,
	"join_timestamp":    types.Int64Type,
}

func (r *consumerResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = consumerTypeName
}

// consumerNonEmptyStringValidators rejects an explicit empty string on every
// string attribute of the identity blocks: the request builders drop empty
// strings (consumerStringPtr) while the read-back normalizes an empty
// response field to null (consumerString), so a planned "" could never be
// materialized — the apply would fail with an inconsistent result after the
// write instead of a plan-time message. Leaving the attribute unset (null) is
// the supported way to leave the field unconfigured, mirroring the
// gateway_type empty-string rule of the top-level attributes.
var consumerNonEmptyStringValidators = []validator.String{
	stringvalidator.LengthAtLeast(1),
}

func (r *consumerResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	// The identity configs are modeled as nested blocks rather than nested
	// attributes: the provider serves Framework resources through the protocol
	// version 5 mux (see provider/factory.go), and Terraform cannot load a
	// protocol 5 schema that mixes attributes and nested attribute objects.
	resp.Schema = schema.Schema{
		Description: "Provides an API Gateway (APIG) Consumer resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the Consumer. The value is the consumer ID.",
			},
			"consumer_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The consumer ID.",
			},
			"name": schema.StringAttribute{
				Required: true,
				Description: "The consumer name. " +
					"Changes to this field trigger replacement.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The consumer description. An explicit empty string clears the remote " +
					"description; removing `description` from the configuration keeps the current " +
					"remote value.",
			},
			"gateway_type": schema.StringAttribute{
				Optional: true,
				Description: "The type of the gateway. Valid values: `API`, `AI`. " +
					"Changes to this field trigger replacement. An explicit empty string is " +
					"not a valid value: the create request omits the field then, and GetConsumer " +
					"never echoes it back, so the field would keep forcing replacement.",
				Validators: []validator.String{
					// The CreateConsumer contract documents exactly the two
					// gateway types; oneof skips null and unknown, so leaving
					// gateway_type unset keeps working and import-seeded
					// values never pass config validation.
					stringvalidator.OneOf("API", "AI"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"enable": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable the consumer.",
			},
			"deploy_status": schema.StringAttribute{
				Computed:    true,
				Description: "The deploy status of the consumer.",
			},
			"create_timestamp": schema.Int64Attribute{
				Computed:    true,
				Description: "The creation timestamp of the consumer, in milliseconds.",
			},
			"update_timestamp": schema.Int64Attribute{
				Computed:    true,
				Description: "The update timestamp of the consumer, in milliseconds.",
			},
			"consumer_groups": schema.ListAttribute{
				Computed:    true,
				Description: "The consumer groups that the consumer belongs to.",
				ElementType: types.ObjectType{AttrTypes: consumerConsumerGroupsAttrTypes},
			},
		},
		Blocks: map[string]schema.Block{
			"jwt_identity_config": schema.SingleNestedBlock{
				Description: "The JWT identity config of the consumer. " +
					"All string attributes of this block reject an explicit empty string: set the attribute or remove it from the configuration. " +
					"The block cannot be removed once it is configured: UpdateConsumer keeps the old record when the request omits it, so the removal is rejected; recreate the consumer to drop the JWT identity.",
				Attributes: map[string]schema.Attribute{
					"type": schema.StringAttribute{
						Optional:    true,
						Description: "The type of the JWT identity config. Valid values: `Jwt`.",
						Validators:  consumerNonEmptyStringValidators,
					},
					"secret_type": schema.StringAttribute{
						Optional:    true,
						Description: "The secret type of the JWT identity config. Valid values: `Symmetry`, `Asymmetry`.",
						Validators:  consumerNonEmptyStringValidators,
					},
					"remote_jwks": schema.StringAttribute{
						Optional:    true,
						Description: "The remote JWKS config, a JSON string.",
						Validators:  consumerNonEmptyStringValidators,
					},
					"jwks": schema.StringAttribute{
						// Computed mirrors the ak/sk credentials: the plan keeps
						// the current value (known after apply) instead of a
						// removal when the configuration omits jwks, e.g. in the
						// import config generated from the state, where
						// sensitive values are never written back.
						Optional:    true,
						Computed:    true,
						Sensitive:   true,
						Description: "The JWKS config. In Symmetry mode the JWK set carries the shared secret, so the value is treated as sensitive. The value is echoed back on read; removing it from the configuration keeps the current value.",
						Validators:  consumerNonEmptyStringValidators,
					},
				},
				Blocks: map[string]schema.Block{
					"jwt_token_config": schema.SingleNestedBlock{
						Description: "The JWT token config. " +
							"All string attributes of this block reject an explicit empty string: set the attribute or remove it from the configuration.",
						Attributes: map[string]schema.Attribute{
							"position": schema.StringAttribute{
								Optional:    true,
								Description: "The position where the JWT token is stored, e.g. `HEADER`.",
								Validators:  consumerNonEmptyStringValidators,
							},
							"key": schema.StringAttribute{
								Optional:    true,
								Description: "The key of the JWT token, e.g. `Authorization`.",
								Validators:  consumerNonEmptyStringValidators,
							},
							"prefix": schema.StringAttribute{
								Optional:    true,
								Description: "The prefix of the JWT token.",
								Validators:  consumerNonEmptyStringValidators,
							},
							"pass": schema.BoolAttribute{
								Optional:    true,
								Description: "Whether to pass the JWT token to the upstream.",
							},
						},
					},
					"jwt_payload_config": schema.SingleNestedBlock{
						Description: "The JWT payload config. " +
							"All string attributes of this block reject an explicit empty string: set the attribute or remove it from the configuration.",
						Attributes: map[string]schema.Attribute{
							"payload_key_name": schema.StringAttribute{
								Optional:    true,
								Description: "The key name of the JWT payload.",
								Validators:  consumerNonEmptyStringValidators,
							},
							"payload_key_value": schema.StringAttribute{
								Optional:    true,
								Description: "The value of the JWT payload.",
								Validators:  consumerNonEmptyStringValidators,
							},
						},
					},
					"claims_to_headers_configs": schema.ListNestedBlock{
						Description: "The claim-to-header configs of the JWT identity config. " +
							"All string attributes of this block reject an explicit empty string: set the attribute or remove it from the configuration.",
						NestedObject: schema.NestedBlockObject{
							Attributes: map[string]schema.Attribute{
								"claim": schema.StringAttribute{
									Optional:    true,
									Description: "The claim name in the JWT payload.",
									Validators:  consumerNonEmptyStringValidators,
								},
								"header": schema.StringAttribute{
									Optional:    true,
									Description: "The HTTP header name after conversion.",
									Validators:  consumerNonEmptyStringValidators,
								},
								"override": schema.BoolAttribute{
									Optional:    true,
									Description: "Whether to override the existing header with the same name.",
								},
							},
						},
					},
				},
			},
			"ak_sk_identity_configs": schema.ListNestedBlock{
				Description: "The AK/SK identity configs of the consumer. " +
					"All string attributes of this block reject an explicit empty string: set the attribute or remove it from the configuration. " +
					"Removing all entries of the block clears the AK/SK identities: the update sends an explicit empty list.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							Optional:    true,
							Computed:    true,
							Description: "The type of the AK/SK identity config. Valid values: `AkSk`.",
							Validators:  consumerNonEmptyStringValidators,
						},
						"generate_mode": schema.StringAttribute{
							Optional:    true,
							Computed:    true,
							Description: "The generate mode of the AK/SK identity config. Valid values: `System`, `Custom`.",
							Validators:  consumerNonEmptyStringValidators,
						},
						"ak": schema.StringAttribute{
							Optional:    true,
							Computed:    true,
							Sensitive:   true,
							Description: "The AccessKey ID. Sensitive.",
							Validators:  consumerNonEmptyStringValidators,
						},
						"sk": schema.StringAttribute{
							Optional:    true,
							Computed:    true,
							Sensitive:   true,
							Description: "The AccessKey Secret. Sensitive.",
							Validators:  consumerNonEmptyStringValidators,
						},
					},
				},
			},
			"apikey_identity_config": schema.SingleNestedBlock{
				Description: "The API Key identity config of the consumer. " +
					"All string attributes of this and its nested blocks reject an explicit empty string: set the attribute or remove it from the configuration. " +
					"The block cannot be removed once it is configured: UpdateConsumer keeps the old record when the request omits it, so the removal is rejected; recreate the consumer to drop the API Key identity.",
				Attributes: map[string]schema.Attribute{
					"type": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "The type of the API Key identity config. Valid values: `Apikey`.",
						Validators:  consumerNonEmptyStringValidators,
					},
				},
				Blocks: map[string]schema.Block{
					"apikey_source": schema.SingleNestedBlock{
						Description: "The API key source. " +
							"All string attributes of this block reject an explicit empty string: set the attribute or remove it from the configuration.",
						Attributes: map[string]schema.Attribute{
							"source": schema.StringAttribute{
								Optional:    true,
								Computed:    true,
								Description: "The source of the API key. Valid values: `Default`, `Header`, `QueryString`.",
								Validators:  consumerNonEmptyStringValidators,
							},
							"value": schema.StringAttribute{
								Optional:    true,
								Computed:    true,
								Description: "The value of the API key source.",
								Validators:  consumerNonEmptyStringValidators,
							},
						},
					},
					"apikey_sources": schema.ListNestedBlock{
						Description: "The complete set of API key credential sources. Multiple sources are supported only for AI gateway consumers. " +
							"All string attributes of this block reject an explicit empty string: set the attribute or remove it from the configuration.",
						NestedObject: schema.NestedBlockObject{
							Attributes: map[string]schema.Attribute{
								"source": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "The source category of the credential. Valid values: `Default`, `Header`, `QueryString`.",
									Validators:  consumerNonEmptyStringValidators,
								},
								"value": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "The HTTP header or query string field name.",
									Validators:  consumerNonEmptyStringValidators,
								},
							},
						},
					},
					"credentials": schema.ListNestedBlock{
						Description: "The credentials of the API Key identity config. " +
							"All string attributes of this block reject an explicit empty string: set the attribute or remove it from the configuration.",
						NestedObject: schema.NestedBlockObject{
							Attributes: map[string]schema.Attribute{
								"generate_mode": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "The generate mode of the credential. Valid values: `System`, `Custom`, `Reference`.",
									Validators:  consumerNonEmptyStringValidators,
								},
								"apikey": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Sensitive:   true,
									Description: "The API key. Sensitive.",
									Validators:  consumerNonEmptyStringValidators,
								},
							},
						},
					},
				},
			},
		},
	}
}

func (r *consumerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan consumerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]interface{}{
		"name": plan.Name.ValueString(),
	}
	if !plan.GatewayType.IsNull() && plan.GatewayType.ValueString() != "" {
		body["gatewayType"] = plan.GatewayType.ValueString()
	}
	consumerFillMutableBody(body, &plan)

	action := "/v1/consumers"
	// CreateConsumer supports a clientToken for idempotent retries: the
	// policy-level retries replay the same token instead of creating a
	// duplicate consumer, and the token is captured once so the missing-id
	// recovery below replays the identical request. RetryWithPolicy runs the
	// closure synchronously and returns the response of the last attempt, so
	// no shared mutable variable is involved.
	clientToken := helper.BuildClientToken(action)
	query := map[string]*string{
		"clientToken": helper.StringPointer(clientToken),
	}
	response, err := helper.RetryWithPolicy(ctx, consumerTimeout, consumerWritePolicy, func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaPost("APIG", "2024-03-27", action, query, nil, body, false)
	})
	logs.AddDebug(action, consumerSanitizeLog(response), consumerSanitizeLog(body))
	id := ""
	if err != nil {
		// The write policy is exhausted or the error is not retryable, but the
		// request may still have been accepted before the failure — a timeout
		// answering a create the service already settled is the canonical case.
		// Discarding the clientToken here would orphan that consumer, and the
		// next apply mints a fresh token and creates a duplicate. Replaying the
		// identical request with the same token is contract-guaranteed to
		// return the id of the consumer the accepted request created, so the
		// error path recovers the authoritative id instead of the happy path
		// being the only one that can.
		var replay map[string]interface{}
		var replayErr error
		if ctxErr := ctx.Err(); ctxErr != nil {
			replayErr = ctxErr
		} else {
			replay, replayErr = r.replayConsumerCreateForId(ctx, action, query, body)
		}
		if replayErr == nil {
			id = consumerCreateId(replay)
		}
		if id == "" {
			// No id recovered: the create failed and the replay could not
			// prove a consumer either, so the resource is not recorded in
			// state. The consumer may still exist on the service side — the
			// diagnostic carries the requestIds to check — and the next apply
			// would create a duplicate, so the drift must be resolved manually
			// before any retry.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateConsumer", consumerTypeName),
				fmt.Sprintf("%s. CreateConsumer errored and the idempotent clientToken replay with the same token did not return a consumer id, so the resource is not recorded in state; if the request had been accepted before the error the consumer exists on the service side and the next apply would create a duplicate — capture the requestIds below before retrying. create error: %v; replay error: %v, replay requestId: %s, replay response: %v.",
					errs.WrapErrorf(err, errs.DefaultErrorMsg, consumerTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
					err, replayErr, consumerResponseRequestId(replay), consumerSanitizeLog(replay)),
			)
			return
		}
		logs.AddDebug(action+" idempotent replay recovered the consumer id", consumerSanitizeLog(replay), consumerSanitizeLog(body))
	} else {
		id = consumerCreateId(response)
	}
	if id == "" {
		// CreateConsumer was accepted but did not return the id of the
		// consumer it created. Replaying the identical request with the same
		// clientToken is contract-guaranteed to return the id of the consumer
		// the accepted request already created, without creating a duplicate,
		// so the replay recovers the authoritative id instead of orphaning
		// the consumer in the cloud. Adoption by name is deliberately not
		// attempted: ListConsumers' nameLike is a fuzzy filter and cannot
		// prove which consumer belongs to this request.
		replay, replayErr := r.replayConsumerCreateForId(ctx, action, query, body)
		id = consumerCreateId(replay)
		if id == "" {
			// Neither the accepted create nor its idempotent clientToken
			// replay returned $.data.consumerId: a CreateConsumer response
			// contract gap the provider cannot close on its own. Recording a
			// guessed id — or state without an id — would corrupt the
			// resource, so fail with both raw responses and their requestIds
			// as the evidence trail for the drift.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reading $.data.consumerId", consumerTypeName),
				fmt.Sprintf("CreateConsumer accepted the request but neither the create response nor an idempotent clientToken replay returned $.data.consumerId, so the consumer's id cannot be recovered and the resource is not recorded in state. The consumer may exist on the service side; capture the requestIds and responses below and report the CreateConsumer response contract gap to APIG support. create requestId: %s, create response: %v; replay error: %v, replay requestId: %s, replay response: %v.",
					consumerResponseRequestId(response), consumerSanitizeLog(response),
					replayErr, consumerResponseRequestId(replay), consumerSanitizeLog(replay)),
			)
			return
		}
	}

	object, err := r.describeConsumer(ctx, id)
	if err != nil {
		// The consumer exists — CreateConsumer succeeded — but the read-back
		// failed. Persist the configured values together with the ids so the
		// next apply plans against the configuration instead of against an
		// id-only skeleton. Terraform still taints the resource, so the next
		// apply re-creates it from the plan.
		consumerPersistCreatePartial(ctx, req, resp, id)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling GetConsumer", consumerTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetConsumer", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, diags := consumerState(object, id, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		// The consumer exists — CreateConsumer succeeded and GetConsumer
		// returned it — but the response drifted from the contract so it
		// could not be mapped into state. Persist the configured values with
		// the ids, mirroring the read-back failure branch: without the id
		// the errored apply records no state at all, the tainted resource
		// cannot be destroyed, and the next apply plans a re-create that
		// duplicates the consumer.
		consumerPersistCreatePartial(ctx, req, resp, id)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// consumerPersistCreatePartial writes the partial state of an errored
// create: the configuration the apply carried, plus the ids of the consumer
// the accepted request created. The plan is never persisted as-is — its
// computed attributes stay Unknown until the read-back makes them concrete,
// and an apply result that still carries Unknown cannot be saved as the
// tainted state, refreshed, or destroyed. The configuration, by contrast,
// is wholly known by the time apply runs, so this state is too.
func consumerPersistCreatePartial(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse, id string) {
	var partial consumerResourceModel
	configDiags := req.Config.Get(ctx, &partial)
	resp.Diagnostics.Append(configDiags...)
	if configDiags.HasError() {
		return
	}
	partial.Id = types.StringValue(id)
	partial.ConsumerId = types.StringValue(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &partial)...)
}

func (r *consumerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state consumerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	object, err := r.describeConsumer(ctx, id)
	if err != nil {
		if consumerIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetConsumer", consumerTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetConsumer", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// Build and validate the complete model before writing state: a
	// contract-drifted response must fail the refresh instead of replacing the
	// configured ForceNew values with empty ones.
	model, diags := consumerState(object, id, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *consumerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan consumerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state consumerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()

	// UpdateConsumer replaces the whole identity record: a credential field
	// the request omits is cleared or regenerated server-side (verified
	// against the real service: a description-only update rotated the ak/sk
	// and the apikey of consumer cs-dcl65r6m1hkrdubq66a0). Terraform plans an
	// Optional+Computed field the configuration omits as Unknown, and
	// consumerFillMutableBody drops Unknown strings, so without a backfill
	// the omission would silently rotate the credentials. Copying the prior
	// state values back into the plan first keeps the documented contract:
	// removing an Optional+Computed field from the configuration keeps the
	// current value, while an omitted Optional-only field or a removed block
	// is an explicit removal that still reaches the server.
	consumerBackfillUnknownIdentityFromState(&plan, &state)

	// UpdateConsumer keeps the old record when the request omits an identity
	// key, so removing a whole block from the configuration must not be sent
	// as an omission: the apply would report success while the read-back
	// rebuilds the block and the state diverges from the plan. The contract
	// has no "clear this single block" spelling for jwt_identity_config and
	// apikey_identity_config — only recreating the consumer can drop them —
	// so the removal is refused with guidance to recreate instead of applying
	// a state the server cannot reach.
	if plan.JwtIdentityConfig == nil && state.JwtIdentityConfig != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: jwt_identity_config cannot be removed", consumerTypeName),
			fmt.Sprintf("UpdateConsumer has no way to clear a configured jwt_identity_config: omitting the key keeps the old record, so removing the block from the configuration cannot be applied in place. Recreate the consumer instead (terraform apply -replace=%s or terraform taint) if the JWT identity must be dropped.", id),
		)
		return
	}
	if plan.ApiKeyIdentityConfig == nil && state.ApiKeyIdentityConfig != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: apikey_identity_config cannot be removed", consumerTypeName),
			fmt.Sprintf("UpdateConsumer has no way to clear a configured apikey_identity_config: omitting the key keeps the old record, so removing the block from the configuration cannot be applied in place. Recreate the consumer instead (terraform apply -replace=%s or terraform taint) if the API Key identity must be dropped.", id),
		)
		return
	}

	// UpdateConsumer does not accept name or gatewayType; both are immutable
	// and handled by RequiresReplace in the schema.
	body := map[string]interface{}{}
	consumerFillMutableBody(body, &plan)
	// ak_sk_identity_configs is the one identity the contract can clear in
	// place: an explicit empty list. consumerFillMutableBody omits the key for
	// an empty list — which the server reads as "keep the old records" — so
	// a removal that must reach the server sends the empty list here.
	if len(plan.AkSkIdentityConfigs) == 0 && len(state.AkSkIdentityConfigs) > 0 {
		body["akSkIdentityConfigs"] = []map[string]interface{}{}
	}

	action := fmt.Sprintf("/v1/consumers/%s", id)
	// UpdateConsumer is idempotent, so the default write policy applies and
	// the SDK autoRetry stays off: the policy — not the SDK — owns the
	// retry decision.
	response, err := helper.RetryWithPolicy(ctx, consumerTimeout, consumerWritePolicy, func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaPut("APIG", "2024-03-27", action, map[string]*string{}, nil, body, false)
	})
	logs.AddDebug(action, consumerSanitizeLog(response), consumerSanitizeLog(body))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateConsumer", consumerTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	object, err := r.describeConsumer(ctx, id)
	if err != nil {
		if consumerIsNotFound(err) {
			// The framework pre-populates resp.State with the prior state, so
			// leaving it untouched here keeps the consumer trackable: Update
			// must never remove the resource from state — an Update that
			// returns an empty state fails the apply with "Missing Resource
			// State After Update" — and the next refresh confirms the absence
			// through the normal Read path instead.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: consumer not found during read-back", consumerTypeName),
				fmt.Sprintf("UpdateConsumer succeeded for consumer %s, but the follow-up GetConsumer no longer finds the consumer; it may have been deleted concurrently. The prior state is kept so the consumer stays trackable, and the next refresh will remove it once Read confirms it is gone.",
					id),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: calling GetConsumer", consumerTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetConsumer", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, diags := consumerState(object, id, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *consumerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state consumerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()

	action := fmt.Sprintf("/v1/consumers/%s", id)
	// DeleteConsumer is idempotent; a NotFound verdict means the consumer
	// is already gone, so the closure maps it to success and the delete
	// finishes without dispatching further requests.
	response, err := helper.RetryWithPolicy(ctx, consumerTimeout, consumerWritePolicy, func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		resp, callErr := r.Meta().RoaDelete("APIG", "2024-03-27", action, map[string]*string{}, nil, nil, false)
		if consumerIsNotFound(callErr) {
			// The consumer is already gone: treat the delete as done.
			return resp, nil
		}
		return resp, callErr
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if consumerIsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteConsumer", consumerTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

// ImportState accepts the bare consumer id — the pre-existing form — or a
// gatewayType:consumerId pair. GetConsumer does not return gatewayType, so a
// bare import cannot fill it back into state and a configuration that declares
// the ForceNew attribute would plan a replacement right after the import. The
// composite form seeds gateway_type from the import id itself; consumerState
// keeps that source value on every refresh, so the seeded value survives and
// no replacement is planned for it. Only a bare id whose last-colon prefix
// happens to be a valid gateway type is parsed as composite — "API:" strips
// to an empty consumer id and is rejected at the boundary, and real consumer
// ids do not start with "API:" or "AI:", so the bare form stays unambiguous.
func (r *consumerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id := req.ID
	gatewayType := ""
	if idx := strings.LastIndex(id, ":"); idx > 0 {
		if candidate := id[:idx]; candidate == "API" || candidate == "AI" {
			gatewayType = candidate
			id = id[idx+1:]
		}
	}
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s", consumerTypeName),
			fmt.Sprintf("the import id %q does not carry a consumer id; import with the bare consumer id, or prefix it with the consumer's gateway type, e.g. API:consumer-id", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
	if resp.Diagnostics.HasError() {
		return
	}
	if gatewayType != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_type"), types.StringValue(gatewayType))...)
	}
}

// describeConsumer calls GetConsumer and returns the object under $.data. It
// is shared by Create/Read/Update read-backs. A 2xx answer whose $.data
// envelope is missing, null, empty, or malformed is returned as an explicit
// drift error (consumerEnvelopeDriftError) — not as a NotFound — because only
// HTTP 404 or the deletion code DatabaseError.RecordNotFound proves the
// consumer is absent, and erasing state on an unproven absence would drop a
// live consumer from Terraform.
func (r *consumerResource) describeConsumer(ctx context.Context, id string) (map[string]interface{}, error) {
	action := fmt.Sprintf("/v1/consumers/%s", id)
	// The read dispatches through RoaGetNoRetry so the shared read policy —
	// not the SDK — owns the retry decision; a NotFound verdict is terminal
	// and is returned to the caller for the not-found mapping.
	response, err := helper.RetryWithPolicy(ctx, consumerTimeout, consumerReadPolicy, func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
	})
	logs.AddDebug(action, consumerSanitizeLog(response), nil)
	if err != nil {
		return nil, err
	}

	object, err := jsonpath.Get("$.data", response)
	if err != nil || object == nil {
		return nil, consumerEnvelopeDriftError(id, "no", response)
	}
	item, ok := object.(map[string]interface{})
	if !ok || len(item) == 0 {
		return nil, consumerEnvelopeDriftError(id, "an empty or malformed", response)
	}
	return item, nil
}

// consumerEnvelopeDriftError reports a GetConsumer 2xx answer whose $.data
// envelope does not carry the consumer object. Such an answer is a response
// contract drift, not a verdict of absence — a permission shake or a gateway
// hiccup can answer the same shape while the consumer is alive — so it is
// surfaced as an explicit error and the caller keeps the resource record
// intact instead of mapping it to NotFound and erasing the state.
func consumerEnvelopeDriftError(id, shape string, response map[string]interface{}) error {
	return fmt.Errorf("GetConsumer answered HTTP 200 with %s $.data for consumer %s (requestId %s): the consumer is not proven absent — only HTTP 404 or the error code %s proves deletion — so the state is kept and the read fails; if the consumer was deleted outside Terraform, confirm the deletion and remove it from the configuration (or `terraform state rm`) and apply again", shape, id, consumerResponseRequestId(response), consumerNotFoundCode)
}

// consumerNotFoundCode is the observed GetConsumer/DeleteConsumer error code
// for a consumer that no longer exists: the service answers HTTP 404 with
// this code (verified against the live API, e.g. requestId
// 01A29D81-E44E-58C9-BB52-ED3586B2529C). The documented contract carries no
// dedicated consumer-absence code, so this is the one code-level verdict
// paired with the HTTP 404 channel.
const consumerNotFoundCode = "DatabaseError.RecordNotFound"

// consumerIsNotFound reports whether err carries a verdict that the consumer
// no longer exists: a typed tea SDK error answering HTTP 404 (or the literal
// code "404"), or the observed deletion code DatabaseError.RecordNotFound.
// Nothing broader qualifies: IsExpectedErrors would also prefix-match a
// partial code and substring-match the whole error payload, and NotFoundError
// would treat any message merely mentioning "not found" — a permission
// denial included — as proof of absence, erasing a live consumer from state.
func consumerIsNotFound(err error) bool {
	for err != nil {
		if errs.IsTypedNotFound(err) {
			return true
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			return tea.StringValue(sdkErr.Code) == consumerNotFoundCode
		}
		// ComplexError does not implement Unwrap, so stderrors.As cannot see
		// through it; walk the Cause chain manually the way errs.NotFoundError
		// does, so a wrapped call error still reaches the typed check.
		e, ok := err.(*errs.ComplexError)
		if !ok {
			return false
		}
		err = e.Cause
	}
	return false
}

// consumerWritePolicy is the retry policy of the consumer write calls:
// CreateConsumer is guarded by a clientToken, and UpdateConsumer and
// DeleteConsumer are idempotent, so the default write policy applies.
var consumerWritePolicy = helper.DefaultWritePolicy()

// consumerReadPolicy is the retry policy of the consumer read calls
// (GetConsumer read-backs and the ListConsumers walk).
var consumerReadPolicy = helper.DefaultReadPolicy()

const (
	// consumerCreateIdempotentReplayAttempts bounds the idempotent
	// clientToken replay that recovers a consumerId an accepted
	// CreateConsumer did not return. The contract answers a settled replay
	// with the id directly, so the budget only covers a first request that
	// is still processing (IdempotentProcessing).
	consumerCreateIdempotentReplayAttempts = 3
	// consumerCreateIdempotentReplayInterval spaces the idempotent replay
	// attempts apart.
	consumerCreateIdempotentReplayInterval = 2 * time.Second
)

// consumerCreateId extracts $.data.consumerId from a CreateConsumer response.
// fmt.Sprint renders a missing value as "<nil>" or ""; both normalize to ""
// so callers treat the id as absent instead of writing it into state.
func consumerCreateId(response map[string]interface{}) string {
	if response == nil {
		return ""
	}
	rawId, err := jsonpath.Get("$.data.consumerId", response)
	if err != nil {
		return ""
	}
	id := fmt.Sprint(rawId)
	if id == "<nil>" {
		return ""
	}
	return id
}

// consumerResponseRequestId extracts the top-level requestId of an APIG
// response envelope. It is reported verbatim when a drifted response must be
// escalated, so it falls back to "<unknown>" rather than an empty value.
func consumerResponseRequestId(response map[string]interface{}) string {
	if response == nil {
		return "<unknown>"
	}
	requestId := fmt.Sprint(response["requestId"])
	if requestId == "" || requestId == "<nil>" {
		return "<unknown>"
	}
	return requestId
}

// replayConsumerCreateForId replays the identical CreateConsumer request —
// same clientToken and same body — to recover the consumerId of a consumer an
// accepted create did not return. Per the CreateConsumer contract, within
// about 24 hours of a successful create the replay returns the same
// consumerId without creating a duplicate consumer, so the caller can record
// the resource instead of orphaning it. IdempotentProcessing means the first
// request is still settling and is retried after a pause; any other error —
// including IdempotentParameterMismatch, which would mean the replay no
// longer matches the recorded request — is returned to the caller for the
// drift diagnostic.
func (r *consumerResource) replayConsumerCreateForId(ctx context.Context, action string, query map[string]*string, body map[string]interface{}) (map[string]interface{}, error) {
	var replay map[string]interface{}
	for attempt := 1; attempt <= consumerCreateIdempotentReplayAttempts; attempt++ {
		if attempt > 1 {
			select {
			case <-ctx.Done():
				return replay, ctx.Err()
			case <-time.After(consumerCreateIdempotentReplayInterval):
			}
		}
		var err error
		replay, err = helper.RetryWithPolicy(ctx, consumerTimeout, consumerWritePolicy, func() (map[string]interface{}, error) {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return r.Meta().RoaPost("APIG", "2024-03-27", action, query, nil, body, false)
		})
		logs.AddDebug(action, consumerSanitizeLog(replay), consumerSanitizeLog(body))
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"IdempotentProcessing"}) && attempt < consumerCreateIdempotentReplayAttempts {
				continue
			}
			return replay, err
		}
		if consumerCreateId(replay) != "" {
			return replay, nil
		}
		// A 2xx without the id keeps drifting; try again after a pause and
		// let the caller report the contract gap when the budget is spent.
	}
	return replay, nil
}

// consumerFillMutableBody fills the body fields accepted by both CreateConsumer
// and UpdateConsumer. name and gatewayType are create-only and handled by the
// callers.
func consumerFillMutableBody(body map[string]interface{}, plan *consumerResourceModel) {
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		// An explicitly configured description is sent verbatim, empty string
		// included: UpdateConsumer clears the remote description when it
		// receives description "" (verified against the real service), so
		// omitting the key for an empty string would silently keep the remote
		// value while the state pins the configured empty one.
		body["description"] = plan.Description.ValueString()
	}
	if !plan.Enable.IsNull() && !plan.Enable.IsUnknown() {
		body["enable"] = plan.Enable.ValueBool()
	}
	if plan.JwtIdentityConfig != nil {
		body["jwtIdentityConfig"] = consumerJwtIdentityConfigBody(plan.JwtIdentityConfig)
	}
	if len(plan.AkSkIdentityConfigs) > 0 {
		configs := make([]map[string]interface{}, 0, len(plan.AkSkIdentityConfigs))
		for _, item := range plan.AkSkIdentityConfigs {
			configs = append(configs, consumerAkSkIdentityConfigBody(item))
		}
		body["akSkIdentityConfigs"] = configs
	}
	if plan.ApiKeyIdentityConfig != nil {
		body["apikeyIdentityConfig"] = consumerApiKeyIdentityConfigBody(plan.ApiKeyIdentityConfig)
	}
}

// consumerBackfillString copies a prior state value into a plan attribute the
// configuration left Unknown. The state value must itself be known: a null or
// unknown state value offers nothing to keep, and the attribute stays as
// planned so the write and the read-back treat it as unconfigured.
func consumerBackfillString(plan *types.String, state types.String) {
	if plan.IsUnknown() && !state.IsNull() && !state.IsUnknown() {
		*plan = state
	}
}

// consumerBackfillUnknownIdentityFromState copies the prior state values of
// the Optional+Computed identity fields into the plan wherever the
// configuration omitted them (plan value Unknown), so UpdateConsumer — which
// replaces the whole identity record — receives the current credentials
// instead of dropping them and silently rotating or clearing the identity.
// Only Optional+Computed fields are backfilled, and only inside blocks the
// plan still carries: an omitted Optional-only field or a removed block is an
// explicit removal that must reach the server. The backfilled plan is also
// the read-back source, so consumerState preserves the kept credentials when
// the response omits them.
func consumerBackfillUnknownIdentityFromState(plan, state *consumerResourceModel) {
	if plan.JwtIdentityConfig != nil && state.JwtIdentityConfig != nil {
		consumerBackfillString(&plan.JwtIdentityConfig.Jwks, state.JwtIdentityConfig.Jwks)
	}
	for i := range plan.AkSkIdentityConfigs {
		item := &plan.AkSkIdentityConfigs[i]
		match := consumerPairAkSkStateEntry(item, state.AkSkIdentityConfigs, i)
		if match == nil {
			continue
		}
		consumerBackfillString(&item.Type, match.Type)
		consumerBackfillString(&item.GenerateMode, match.GenerateMode)
		consumerBackfillString(&item.Ak, match.Ak)
		consumerBackfillString(&item.Sk, match.Sk)
	}
	if plan.ApiKeyIdentityConfig != nil && state.ApiKeyIdentityConfig != nil {
		planConfig, stateConfig := plan.ApiKeyIdentityConfig, state.ApiKeyIdentityConfig
		consumerBackfillString(&planConfig.Type, stateConfig.Type)
		if planConfig.ApikeySource != nil && stateConfig.ApikeySource != nil {
			consumerBackfillString(&planConfig.ApikeySource.Source, stateConfig.ApikeySource.Source)
			consumerBackfillString(&planConfig.ApikeySource.Value, stateConfig.ApikeySource.Value)
		}
		for i := range planConfig.ApikeySources {
			if i >= len(stateConfig.ApikeySources) {
				break
			}
			consumerBackfillString(&planConfig.ApikeySources[i].Source, stateConfig.ApikeySources[i].Source)
			consumerBackfillString(&planConfig.ApikeySources[i].Value, stateConfig.ApikeySources[i].Value)
		}
		for i := range planConfig.Credentials {
			if i >= len(stateConfig.Credentials) {
				break
			}
			consumerBackfillString(&planConfig.Credentials[i].GenerateMode, stateConfig.Credentials[i].GenerateMode)
			consumerBackfillString(&planConfig.Credentials[i].Apikey, stateConfig.Credentials[i].Apikey)
		}
	}
}

// consumerPairAkSkStateEntry pairs a planned ak_sk entry with its prior state
// counterpart. An entry whose ak is already known matches the state entry
// carrying the same ak — a reordered list still pairs correctly — and an
// entry carrying no known ak falls back to the same position, which covers
// the single-entry System mode where the configuration only sets
// generate_mode. A known ak that matches nothing is a newly configured
// credential, so it pairs with nothing and keeps its planned (unset)
// secrets for the server to validate.
func consumerPairAkSkStateEntry(item *consumerAkSkIdentityConfigModel, state []consumerAkSkIdentityConfigModel, index int) *consumerAkSkIdentityConfigModel {
	if !item.Ak.IsNull() && !item.Ak.IsUnknown() {
		for i := range state {
			if !state[i].Ak.IsNull() && !state[i].Ak.IsUnknown() && state[i].Ak.ValueString() == item.Ak.ValueString() {
				return &state[i]
			}
		}
		return nil
	}
	if index < len(state) {
		return &state[index]
	}
	return nil
}

func consumerJwtIdentityConfigBody(config *consumerJwtIdentityConfigModel) map[string]interface{} {
	body := map[string]interface{}{}
	if v := consumerStringPtr(config.Type); v != nil {
		body["type"] = *v
	}
	if v := consumerStringPtr(config.SecretType); v != nil {
		body["secretType"] = *v
	}
	if v := consumerStringPtr(config.RemoteJwks); v != nil {
		body["remoteJwks"] = *v
	}
	if v := consumerStringPtr(config.Jwks); v != nil {
		body["jwks"] = *v
	}
	if config.JwtTokenConfig != nil {
		token := map[string]interface{}{}
		if v := consumerStringPtr(config.JwtTokenConfig.Position); v != nil {
			token["position"] = *v
		}
		if v := consumerStringPtr(config.JwtTokenConfig.Key); v != nil {
			token["key"] = *v
		}
		if v := consumerStringPtr(config.JwtTokenConfig.Prefix); v != nil {
			token["prefix"] = *v
		}
		if !config.JwtTokenConfig.Pass.IsNull() && !config.JwtTokenConfig.Pass.IsUnknown() {
			token["pass"] = config.JwtTokenConfig.Pass.ValueBool()
		}
		body["jwtTokenConfig"] = token
	}
	if config.JwtPayloadConfig != nil {
		payload := map[string]interface{}{}
		if v := consumerStringPtr(config.JwtPayloadConfig.PayloadKeyName); v != nil {
			payload["payloadKeyName"] = *v
		}
		if v := consumerStringPtr(config.JwtPayloadConfig.PayloadKeyValue); v != nil {
			payload["payloadKeyValue"] = *v
		}
		body["jwtPayloadConfig"] = payload
	}
	if len(config.ClaimsToHeadersConfs) > 0 {
		claims := make([]map[string]interface{}, 0, len(config.ClaimsToHeadersConfs))
		for _, item := range config.ClaimsToHeadersConfs {
			claim := map[string]interface{}{}
			if v := consumerStringPtr(item.Claim); v != nil {
				claim["claim"] = *v
			}
			if v := consumerStringPtr(item.Header); v != nil {
				claim["header"] = *v
			}
			if !item.Override.IsNull() && !item.Override.IsUnknown() {
				claim["override"] = item.Override.ValueBool()
			}
			claims = append(claims, claim)
		}
		body["claimsToHeadersConfigs"] = claims
	}
	return body
}

func consumerAkSkIdentityConfigBody(config consumerAkSkIdentityConfigModel) map[string]interface{} {
	body := map[string]interface{}{}
	if v := consumerStringPtr(config.Type); v != nil {
		body["type"] = *v
	}
	if v := consumerStringPtr(config.GenerateMode); v != nil {
		body["generateMode"] = *v
	}
	if v := consumerStringPtr(config.Ak); v != nil {
		body["ak"] = *v
	}
	if v := consumerStringPtr(config.Sk); v != nil {
		body["sk"] = *v
	}
	return body
}

func consumerApiKeyIdentityConfigBody(config *consumerApiKeyIdentityConfigModel) map[string]interface{} {
	body := map[string]interface{}{}
	if v := consumerStringPtr(config.Type); v != nil {
		body["type"] = *v
	}
	if config.ApikeySource != nil {
		source := map[string]interface{}{}
		if v := consumerStringPtr(config.ApikeySource.Source); v != nil {
			source["source"] = *v
		}
		if v := consumerStringPtr(config.ApikeySource.Value); v != nil {
			source["value"] = *v
		}
		body["apikeySource"] = source
	}
	if len(config.ApikeySources) > 0 {
		sources := make([]map[string]interface{}, 0, len(config.ApikeySources))
		for _, item := range config.ApikeySources {
			source := map[string]interface{}{}
			if v := consumerStringPtr(item.Source); v != nil {
				source["source"] = *v
			}
			if v := consumerStringPtr(item.Value); v != nil {
				source["value"] = *v
			}
			sources = append(sources, source)
		}
		body["apikeySources"] = sources
	}
	if len(config.Credentials) > 0 {
		credentials := make([]map[string]interface{}, 0, len(config.Credentials))
		for _, item := range config.Credentials {
			credential := map[string]interface{}{}
			if v := consumerStringPtr(item.GenerateMode); v != nil {
				credential["generateMode"] = *v
			}
			if v := consumerStringPtr(item.Apikey); v != nil {
				credential["apikey"] = *v
			}
			credentials = append(credentials, credential)
		}
		body["credentials"] = credentials
	}
	return body
}

// consumerState maps the GetConsumer response to the resource model. Optional
// attributes that GetConsumer does not return (gatewayType) or returns empty
// (credentials) are preserved from the source model so a refresh does not
// plan spurious changes; an explicitly configured empty description is
// preserved the same way, but only when the read-back reports no description,
// so the apply result matches the plan without masking a remote value.
func consumerState(object map[string]interface{}, id string, source *consumerResourceModel) (consumerResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	name, ok := object["name"].(string)
	if !ok || name == "" {
		return consumerResourceModel{}, append(diags, consumerErrorDiagf(
			"name is required in the GetConsumer response, got %T %v", object["name"], object["name"]))
	}

	model := consumerResourceModel{
		Id:           types.StringValue(id),
		ConsumerId:   types.StringValue(id),
		Name:         types.StringValue(name),
		Description:  consumerString(object["description"]),
		GatewayType:  consumerString(object["gatewayType"]),
		Enable:       consumerBool(object["enable"]),
		DeployStatus: consumerString(object["deployStatus"]),
	}
	if consumerId, ok := object["consumerId"].(string); ok && consumerId != "" {
		model.ConsumerId = types.StringValue(consumerId)
	}

	// GetConsumer does not return gatewayType (create-only in the API
	// contract); keep the configured value, otherwise every refresh would
	// plan a replacement.
	// The source (plan) values of Optional+Computed attributes are Unknown
	// until they are read back; copying Unknown into state would fail the
	// apply with an inconsistent result, so only concrete values are kept.
	if model.GatewayType.IsNull() && source != nil && !source.GatewayType.IsNull() && !source.GatewayType.IsUnknown() {
		model.GatewayType = source.GatewayType
	}
	if model.Enable.IsNull() && source != nil && !source.Enable.IsNull() && !source.Enable.IsUnknown() {
		model.Enable = source.Enable
	}
	// An explicitly configured empty description is now sent verbatim, and
	// GetConsumer answers a cleared description with an absent or empty field
	// — which maps to null here. The plan carried the concrete "", though, and
	// the apply result must match it, so the empty string is pinned back into
	// state only when the read-back reports no description at all. A remote
	// description that survived the clear — or drifted back in out-of-band —
	// stays in state instead: the next plan reports the difference and the
	// apply clears it again, rather than the refresh masking a non-empty
	// remote description behind the pinned empty string.
	if source != nil && !source.Description.IsNull() && !source.Description.IsUnknown() && source.Description.ValueString() == "" && model.Description.IsNull() {
		model.Description = source.Description
	}

	var sourceJwt *consumerJwtIdentityConfigModel
	if source != nil {
		sourceJwt = source.JwtIdentityConfig
	}
	model.JwtIdentityConfig = consumerJwtIdentityConfigState(object["jwtIdentityConfig"], sourceJwt)

	var sourceAkSk []consumerAkSkIdentityConfigModel
	if source != nil {
		sourceAkSk = source.AkSkIdentityConfigs
	}
	model.AkSkIdentityConfigs = consumerAkSkIdentityConfigsState(object["akSkIdentityConfigs"], sourceAkSk)

	var sourceApiKey *consumerApiKeyIdentityConfigModel
	if source != nil {
		sourceApiKey = source.ApiKeyIdentityConfig
	}
	// The identity spells the key asymmetrically on purpose: the create and
	// update request body carries "apikeyIdentityConfig" (all lowercase,
	// consumerFillMutableBody) while the GetConsumer response returns
	// "apiKeyIdentityConfig" (capital K). The ACC read-back assertions on
	// apikey_identity_config.* verify the response key, so the two spellings
	// must stay as they are — normalizing either side breaks the other.
	model.ApiKeyIdentityConfig = consumerApiKeyIdentityConfigState(object["apiKeyIdentityConfig"], sourceApiKey)

	groups, groupDiags := consumerConsumerGroupsState(object["consumerGroups"])
	diags = append(diags, groupDiags...)
	model.ConsumerGroups = groups

	createTimestamp, d := consumerInt64(object["createTimestamp"], "createTimestamp")
	diags = append(diags, d...)
	model.CreateTimestamp = createTimestamp
	updateTimestamp, d := consumerInt64(object["updateTimestamp"], "updateTimestamp")
	diags = append(diags, d...)
	model.UpdateTimestamp = updateTimestamp

	return model, diags
}

func consumerJwtIdentityConfigState(raw interface{}, source *consumerJwtIdentityConfigModel) *consumerJwtIdentityConfigModel {
	object, ok := raw.(map[string]interface{})
	if !ok {
		return nil
	}
	config := &consumerJwtIdentityConfigModel{
		Type:       consumerString(object["type"]),
		SecretType: consumerString(object["secretType"]),
		RemoteJwks: consumerString(object["remoteJwks"]),
		Jwks:       consumerString(object["jwks"]),
	}
	var sourceToken *consumerJwtTokenConfigModel
	if source != nil {
		sourceToken = source.JwtTokenConfig
	}
	config.JwtTokenConfig = consumerJwtTokenConfigState(object["jwtTokenConfig"], sourceToken)
	var sourcePayload *consumerJwtPayloadConfigModel
	if source != nil {
		sourcePayload = source.JwtPayloadConfig
	}
	config.JwtPayloadConfig = consumerJwtPayloadConfigState(object["jwtPayloadConfig"], sourcePayload)
	config.ClaimsToHeadersConfs = consumerClaimsToHeadersConfigsState(object["claimsToHeadersConfigs"])
	return config
}

func consumerJwtTokenConfigState(raw interface{}, source *consumerJwtTokenConfigModel) *consumerJwtTokenConfigModel {
	object, ok := raw.(map[string]interface{})
	if !ok {
		return nil
	}
	config := &consumerJwtTokenConfigModel{
		Position: consumerString(object["position"]),
		Key:      consumerString(object["key"]),
		Prefix:   consumerString(object["prefix"]),
		Pass:     consumerBool(object["pass"]),
	}
	if config.Pass.IsNull() && source != nil && !source.Pass.IsNull() {
		config.Pass = source.Pass
	}
	return config
}

func consumerJwtPayloadConfigState(raw interface{}, source *consumerJwtPayloadConfigModel) *consumerJwtPayloadConfigModel {
	object, ok := raw.(map[string]interface{})
	if !ok {
		return nil
	}
	config := &consumerJwtPayloadConfigModel{
		PayloadKeyName:  consumerString(object["payloadKeyName"]),
		PayloadKeyValue: consumerString(object["payloadKeyValue"]),
	}
	if config.PayloadKeyName.IsNull() && source != nil && !source.PayloadKeyName.IsNull() {
		config.PayloadKeyName = source.PayloadKeyName
	}
	return config
}

// consumerClaimsToHeadersConfigsState reads claimsToHeadersConfigs from the
// GetConsumer response.
func consumerClaimsToHeadersConfigsState(raw interface{}) []consumerClaimsToHeadersConfigModel {
	items, ok := raw.([]interface{})
	if !ok || len(items) == 0 {
		return nil
	}
	configs := make([]consumerClaimsToHeadersConfigModel, 0, len(items))
	for _, raw := range items {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		configs = append(configs, consumerClaimsToHeadersConfigModel{
			Claim:    consumerString(object["claim"]),
			Header:   consumerString(object["header"]),
			Override: consumerBool(object["override"]),
		})
	}
	if len(configs) == 0 {
		return nil
	}
	return configs
}

func consumerAkSkIdentityConfigsState(raw interface{}, source []consumerAkSkIdentityConfigModel) []consumerAkSkIdentityConfigModel {
	items, ok := raw.([]interface{})
	if !ok || len(items) == 0 {
		return nil
	}
	configs := make([]consumerAkSkIdentityConfigModel, 0, len(items))
	for i, raw := range items {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		config := consumerAkSkIdentityConfigModel{
			Type:         consumerString(object["type"]),
			GenerateMode: consumerString(object["generateMode"]),
			Ak:           consumerString(object["ak"]),
			Sk:           consumerString(object["sk"]),
		}
		// The read-back may omit or mask credentials; keep the configured
		// values so the state does not drift on every refresh. Pair by the
		// returned ak when it identifies a configured entry, so a re-ordered
		// read-back does not swap ak/sk pairs; fall back to the position.
		paired := consumerPairSourceIndex(i, config.Ak, source, func(s consumerAkSkIdentityConfigModel) types.String {
			return s.Ak
		})
		if paired >= 0 {
			// Unknown (unconfigured, Optional+Computed) source values must not
			// be copied: they would fail the apply with an inconsistent state.
			if config.Ak.IsNull() && !source[paired].Ak.IsNull() && !source[paired].Ak.IsUnknown() {
				config.Ak = source[paired].Ak
			}
			if config.Sk.IsNull() && !source[paired].Sk.IsNull() && !source[paired].Sk.IsUnknown() {
				config.Sk = source[paired].Sk
			}
		}
		configs = append(configs, config)
	}
	if len(configs) == 0 {
		return nil
	}
	return configs
}

// consumerPairSourceIndex matches a read-back entry against the configured
// entries: a non-empty returned key wins when it identifies exactly one
// configured entry, otherwise the read-back position is used.
func consumerPairSourceIndex[T any](index int, returned types.String, source []T, key func(T) types.String) int {
	if len(source) == 0 {
		return -1
	}
	if !returned.IsNull() && !returned.IsUnknown() && returned.ValueString() != "" {
		matched := -1
		for i := range source {
			if k := key(source[i]); !k.IsNull() && k.ValueString() == returned.ValueString() {
				if matched >= 0 {
					// Ambiguous match: fall back to the position.
					matched = -1
					break
				}
				matched = i
			}
		}
		if matched >= 0 {
			return matched
		}
	}
	if index < len(source) {
		return index
	}
	return -1
}

func consumerApiKeyIdentityConfigState(raw interface{}, source *consumerApiKeyIdentityConfigModel) *consumerApiKeyIdentityConfigModel {
	object, ok := raw.(map[string]interface{})
	if !ok {
		return nil
	}
	config := &consumerApiKeyIdentityConfigModel{
		Type: consumerString(object["type"]),
	}
	var sourceApikeySource *consumerApikeySourceModel
	if source != nil {
		sourceApikeySource = source.ApikeySource
	}
	config.ApikeySource = consumerApikeySourceState(object["apikeySource"], sourceApikeySource)
	var sourceApikeySources []consumerApikeySourceModel
	if source != nil {
		sourceApikeySources = source.ApikeySources
	}
	config.ApikeySources = consumerApikeySourcesState(object["apikeySources"], sourceApikeySources)
	var sourceCredentials []consumerApikeyCredentialModel
	if source != nil {
		sourceCredentials = source.Credentials
	}
	config.Credentials = consumerApikeyCredentialsState(object["credentials"], sourceCredentials)
	return config
}

func consumerApikeySourceState(raw interface{}, source *consumerApikeySourceModel) *consumerApikeySourceModel {
	object, ok := raw.(map[string]interface{})
	if !ok {
		// GetConsumer dropped the configured source; keep it so a refresh
		// does not plan a spurious block removal.
		return source
	}
	if source == nil {
		// The server materialises a default apikeySource even when none was
		// configured; a block the plan does not carry would make the apply
		// state inconsistent, so it is not surfaced in the state.
		return nil
	}
	config := &consumerApikeySourceModel{
		Source: consumerString(object["source"]),
		Value:  consumerString(object["value"]),
	}
	// Unknown (unconfigured, Optional+Computed) source values must not be
	// copied: they would fail the apply with an inconsistent state.
	if config.Value.IsNull() && !source.Value.IsNull() && !source.Value.IsUnknown() {
		config.Value = source.Value
	}
	if config.Source.IsNull() && !source.Source.IsNull() && !source.Source.IsUnknown() {
		config.Source = source.Source
	}
	return config
}

func consumerApikeySourcesState(raw interface{}, source []consumerApikeySourceModel) []consumerApikeySourceModel {
	items, ok := raw.([]interface{})
	if !ok || len(items) == 0 {
		// GetConsumer dropped the configured sources; keep them so a refresh
		// does not plan a spurious block removal.
		return source
	}
	if len(source) == 0 {
		// The server materialises default sources even when none were
		// configured; blocks the plan does not carry would make the apply
		// state inconsistent, so they are not surfaced in the state.
		return nil
	}
	sources := make([]consumerApikeySourceModel, 0, len(items))
	for i, raw := range items {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		config := consumerApikeySourceModel{
			Source: consumerString(object["source"]),
			Value:  consumerString(object["value"]),
		}
		// The server echoes a default value but not the configured source;
		// keep the configured entry so an UpdateConsumer echo stays valid.
		if i < len(source) {
			// Unknown (unconfigured, Optional+Computed) source values must not
			// be copied: they would fail the apply with an inconsistent state.
			if config.Source.IsNull() && !source[i].Source.IsNull() && !source[i].Source.IsUnknown() {
				config.Source = source[i].Source
			}
			if config.Value.IsNull() && !source[i].Value.IsNull() && !source[i].Value.IsUnknown() {
				config.Value = source[i].Value
			}
		}
		sources = append(sources, config)
	}
	if len(sources) == 0 {
		return source
	}
	return sources
}

// consumerApikeyCredentialsState aligns the GetConsumer credentials with the
// configured source on both directions, the same way apikey_sources is
// aligned: GetConsumer may return an empty or missing credentials list for a
// consumer whose credentials are saved — the state then keeps the configured
// source so a refresh does not plan a spurious block removal and the apply
// result equals the known plan — while the server may also materialise
// default credentials nobody configured — those are then suppressed so the
// state does not carry blocks the plan does not.
func consumerApikeyCredentialsState(raw interface{}, source []consumerApikeyCredentialModel) []consumerApikeyCredentialModel {
	items, ok := raw.([]interface{})
	if !ok || len(items) == 0 {
		// GetConsumer dropped the configured credentials; keep them so a
		// refresh does not plan a spurious block removal.
		return source
	}
	if len(source) == 0 {
		// The server materialises default credentials even when none were
		// configured; blocks the plan does not carry would make the apply
		// state inconsistent, so they are not surfaced in the state.
		return nil
	}
	credentials := make([]consumerApikeyCredentialModel, 0, len(items))
	for i, raw := range items {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		credential := consumerApikeyCredentialModel{
			GenerateMode: consumerString(object["generateMode"]),
			Apikey:       consumerString(object["apikey"]),
		}
		// The read-back may omit or mask the API key; keep the configured
		// value so the state does not drift on every refresh, paired by the
		// returned key when it identifies a configured entry.
		paired := consumerPairSourceIndex(i, credential.Apikey, source, func(s consumerApikeyCredentialModel) types.String {
			return s.Apikey
		})
		// Unknown (unconfigured, Optional+Computed) source values must not be
		// copied: they would fail the apply with an inconsistent state.
		if paired >= 0 {
			if credential.Apikey.IsNull() && !source[paired].Apikey.IsNull() && !source[paired].Apikey.IsUnknown() {
				credential.Apikey = source[paired].Apikey
			}
			// The response may omit the generate mode of a returned
			// credential; keep the configured one so the entry does not lose
			// a field the configuration still pins.
			if credential.GenerateMode.IsNull() && !source[paired].GenerateMode.IsNull() && !source[paired].GenerateMode.IsUnknown() {
				credential.GenerateMode = source[paired].GenerateMode
			}
		}
		credentials = append(credentials, credential)
	}
	if len(credentials) == 0 {
		return source
	}
	return credentials
}

func consumerConsumerGroupsState(raw interface{}) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	items, ok := raw.([]interface{})
	if !ok || len(items) == 0 {
		return types.ListNull(types.ObjectType{AttrTypes: consumerConsumerGroupsAttrTypes}), diags
	}
	groups := make([]consumerConsumerGroupModel, 0, len(items))
	for _, raw := range items {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		group := consumerConsumerGroupModel{
			ConsumerGroupId: consumerString(object["consumerGroupId"]),
			Name:            consumerString(object["name"]),
			Description:     consumerString(object["description"]),
		}
		joinTimestamp, d := consumerInt64(object["joinTimestamp"], "joinTimestamp")
		diags = append(diags, d...)
		group.JoinTimestamp = joinTimestamp
		groups = append(groups, group)
	}
	list, d := types.ListValueFrom(context.Background(), types.ObjectType{AttrTypes: consumerConsumerGroupsAttrTypes}, groups)
	diags = append(diags, d...)
	return list, diags
}

// consumerErrorDiagf builds a validation diagnostic for contract-drifted
// GetConsumer responses.
func consumerErrorDiagf(format string, args ...interface{}) diag.Diagnostic {
	return diag.NewErrorDiagnostic(
		fmt.Sprintf("Reading %s response", consumerTypeName),
		fmt.Sprintf(format, args...),
	)
}

func consumerString(raw interface{}) types.String {
	if v, ok := raw.(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// consumerSanitizeLog deep-copies a request body or response and masks the
// credential fields (sk / ak / apikey / jwks) so debug logs never carry them
// in clear text. jwks is masked because in Symmetry mode it carries the
// shared secret.
func consumerSanitizeLog(value interface{}) interface{} {
	switch v := value.(type) {
	case map[string]interface{}:
		copied := make(map[string]interface{}, len(v))
		for key, item := range v {
			if consumerIsSensitiveKey(key) {
				copied[key] = "***"
				continue
			}
			copied[key] = consumerSanitizeLog(item)
		}
		return copied
	case []interface{}:
		copied := make([]interface{}, len(v))
		for i, item := range v {
			copied[i] = consumerSanitizeLog(item)
		}
		return copied
	case []map[string]interface{}:
		// The request builders assemble nested credential entries
		// (akSkIdentityConfigs / credentials) as typed slices, while
		// JSON-decoded responses use []interface{}. Both shapes must be
		// traversed, otherwise the credential entries are logged verbatim.
		copied := make([]interface{}, len(v))
		for i, item := range v {
			copied[i] = consumerSanitizeLog(item)
		}
		return copied
	default:
		return value
	}
}

func consumerIsSensitiveKey(key string) bool {
	switch key {
	case "sk", "ak", "apikey", "apiKey", "api_key", "jwks":
		return true
	}
	return false
}

// consumerStringPtr returns a non-nil pointer only for meaningful string
// values; it drives the request body builders.
func consumerStringPtr(value types.String) *string {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return nil
	}
	v := value.ValueString()
	return &v
}

// consumerBool accepts the plain bool encoding of the ROA client and also
// tolerates the documented string examples.
func consumerBool(raw interface{}) types.Bool {
	switch v := raw.(type) {
	case bool:
		return types.BoolValue(v)
	case string:
		switch v {
		case "true":
			return types.BoolValue(true)
		case "false":
			return types.BoolValue(false)
		}
	}
	return types.BoolNull()
}

// consumerInt64 accepts the json.Number encoding used by the ROA client.
func consumerInt64(raw interface{}, field string) (types.Int64, diag.Diagnostics) {
	switch v := raw.(type) {
	case nil:
		return types.Int64Null(), nil
	case json.Number:
		parsed, err := strconv.ParseInt(v.String(), 10, 64)
		if err != nil {
			return types.Int64Null(), append(diag.Diagnostics{}, consumerErrorDiagf("%s is not a valid int64: %v", field, raw))
		}
		return types.Int64Value(parsed), nil
	case float64:
		return types.Int64Value(int64(v)), nil
	default:
		return types.Int64Null(), append(diag.Diagnostics{}, consumerErrorDiagf("%s has unexpected type %T", field, raw))
	}
}
