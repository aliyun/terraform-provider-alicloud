// Package esa. This resource is hand-written under the provider_handwritten
// route (Framework product-package layout). It manages a user/account-level
// ESA WAF ruleset through the UserWafRuleset family of ESA 2024-09-10 APIs.
//
// The API configures the whole ruleset in one dimension: Rules (an array of
// WafRuleConfig) and Shared (a WafBatchRuleShared object) are sent to the
// ruleset-level Create/Update calls as JSON strings. The resource exposes them
// as nested blocks that mirror the WafRuleConfig/WafBatchRuleShared schemas
// (the same shapes the site-level alicloud_esa_waf_rule resource uses) and
// encodes the configured values to the JSON payload inside the resource. The
// blocks — not nested attributes — are used because the provider serves every
// half behind one protocol 5 server (tf5muxserver + NewProtocol5), which cannot
// express nested attributes; nested blocks carry per-field optionality fine
// (see the sibling alicloud_esa_error_pages_redirect_rule resource and the
// privatezone inbound endpoint for the same pattern).
//
// UpdateUserWafRuleset is a partial-update API: a key that is not sent keeps
// its remote value. callUpdate therefore distinguishes removal from
// never-configured for the optional description/rules/shared attributes: an
// attribute removed from the configuration (previously in state, null/empty in
// the plan) is sent as an explicit empty value to clear the remote field, while
// an attribute that was never configured (null in both) is skipped entirely so
// an unrelated update never wipes values the configuration does not manage.
// This mirrors Create, which also skips null attributes. Position — an integer
// with no empty RPC form value — is only sent when set and is marked Computed
// so a removed attribute reads back from the API. Status is Optional+Computed
// without a schema Default: a create that omits it sends the documented
// initial value "on" once, and afterwards the attribute follows the server, so
// an out-of-band status change or an imported disabled ruleset is not
// overwritten by an apply that does not configure status.
//
// The Get API echoes Rules and Shared in a normalized, server-augmented form
// (compact encoding, sorted keys, per-rule fields the server fills in such as
// Config/Id/Status), which cannot be compared structurally with the configured
// blocks after the server rewrites rule expressions or rule ids. Description is
// a plain string and is read back from the API, so out-of-band changes and
// remote clears surface as drift. Rules keep the configured value while the
// server reports a non-empty array (Get normalizes it), but a refresh that sees
// no rules resets the state to null instead of masking an out-of-band clear.
// Shared keeps the applied configuration: the Get response was observed to
// carry no Shared payload right after a successful write, so deriving state
// from it would fail apply with an inconsistent result; the state is therefore
// not reconciled from the Shared echo. Imported resources still show
// rules/shared as unset until written.
//
// Absence is signalled in ESA-specific ways and handled in both Read and
// Delete: Get answers an absent ruleset with HTTP 200 and an empty object
// whose Id is nil/0, while Delete answers a missing target or parent instance
// with the Ruleset.NotExist/InstanceNotExist business codes (HTTP 403/400)
// instead of a 404. Read removes the resource and Delete completes
// idempotently in all of those forms.
//
// A Create is reconciled against ListUserWafRulesets only when its outcome is
// genuinely uncertain: a 2xx response without a usable Id, or an error that is
// transport/timeout, 5xx, or a 2xx whose body could not be decoded (the write
// may have taken effect). A deterministic 4xx/business error is reported as a
// failure without reconciliation. The reconciliation runs under a fresh short
// context derived from the framework ctx — independent of the create's
// operation budget, which is typically exhausted in exactly the cases
// reconciliation exists for — and also covers the position follow-up and
// read-back of a recovered create. A recovered candidate is read back and
// adopted only when its server-side fields match everything this create sent
// (expression, configured description, the status the create wrote, and every
// configured rule field through a subset match against the normalized echo),
// so an unrelated same-name ruleset with a different status or rules is never
// claimed as this create's result; a confirmed absence fails cleanly, and a
// name match whose Get answer is the not-yet-visible empty form, more than one
// name match, or a candidate whose fields differ is reported as ambiguity
// instead of adopting an arbitrary ruleset. Rule ids are Optional+Computed:
// unset ids are omitted from the payload, the server-assigned ids are read
// back into the state, and updates carry them so rules keep their identity.
package esa

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const userWafRulesetTypeName = "alicloud_esa_user_waf_ruleset"

var (
	_ resource.Resource                = (*userWafRulesetResource)(nil)
	_ resource.ResourceWithImportState = (*userWafRulesetResource)(nil)
)

// NewUserWafRulesetResource is the Framework factory registered in
// register.go ServicePackage.Resources.
func NewUserWafRulesetResource() resource.Resource {
	return &userWafRulesetResource{}
}

type userWafRulesetResource struct {
	fwadapt.ResourceBase
}

type userWafRulesetResourceModel struct {
	Id          types.String   `tfsdk:"id"`
	Timeouts    timeouts.Value `tfsdk:"timeouts"`
	InstanceId  types.String   `tfsdk:"instance_id"`
	Phase       types.String   `tfsdk:"phase"`
	Name        types.String   `tfsdk:"name"`
	Expression  types.String   `tfsdk:"expression"`
	Description types.String   `tfsdk:"description"`
	Status      types.String   `tfsdk:"status"`
	Position    types.Int64    `tfsdk:"position"`
	Rules       types.List     `tfsdk:"rules"`
	Shared      types.Object   `tfsdk:"shared"`
	RulesetId   types.String   `tfsdk:"ruleset_id"`
}

func (r *userWafRulesetResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = userWafRulesetTypeName
}

func (r *userWafRulesetResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an ESA user (account-level) WAF ruleset resource. The ruleset is the configuration " +
			"unit: the `rules` and `shared` blocks carry the WafRuleConfig entries and the WafBatchRuleShared " +
			"object that the ruleset-level API accepts as a JSON payload.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The resource ID in `instance_id:ruleset_id` format.",
			},
			"instance_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ESA instance ID. Part of the resource identity; changing it replaces the resource.",
			},
			"phase": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("http_whitelist", "http_custom", "http_managed", "http_anti_scan", "http_ratelimit"),
				},
				Description: "The runtime phase of the ruleset. Create-only: changing it replaces the resource.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The ruleset name.",
			},
			"expression": schema.StringAttribute{
				Required:    true,
				Description: "The wirefilter match expression for the ruleset.",
			},
			"description": schema.StringAttribute{
				Optional: true,
				Description: "The ruleset description. When the configuration sets it, the value is read back from " +
					"the API, so out-of-band changes and a remote clear surface as drift; removing it from the " +
					"configuration clears the remote field. Never setting it leaves any remote value untouched " +
					"(an imported or unmanaged description is not adopted).",
			},
			"status": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.OneOf("on", "off"),
				},
				Description: "Ruleset status. Valid values: `on`, `off`. A create that omits it starts from `on`; " +
					"after that the attribute follows the server, so an out-of-band status change (or an imported " +
					"disabled ruleset) is not overwritten by an apply that does not configure status.",
			},
			"position": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Description: "Ruleset ordering position. Update-only: the Create API does not accept it, so it " +
					"is applied through an Update right after creation when set. Removing it from the " +
					"configuration does not reset the remote value; the attribute is re-read from the API.",
			},
			"ruleset_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The numeric ruleset ID returned by the API.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
			"rules": schema.ListNestedBlock{
				Description: "The rules of the ruleset. Each block is one WafRuleConfig entry. Removing the block clears " +
					"the ruleset's rules; never setting it leaves any remote value untouched.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							Optional: true,
							Computed: true,
							Description: "The WAF rule ID. Set it to address an existing rule; when omitted the " +
								"service assigns one and the assigned id is read back into the state and carried on " +
								"subsequent writes, so rules keep their identity across updates.",
						},
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "The WAF rule name.",
						},
						"status": schema.StringAttribute{
							Optional:    true,
							Description: "The WAF rule status. Valid values: `on`, `off`.",
						},
						"type": schema.StringAttribute{
							Optional:    true,
							Description: "The WAF rule type, for example `http_custom`.",
						},
						"action": schema.StringAttribute{
							Optional:    true,
							Description: "The action applied when the rule matches, for example `deny`, `monitor`, `js` or `captcha`. The valid set depends on the ruleset phase.",
						},
						"managed_group_id": schema.Int64Attribute{
							Optional:    true,
							Description: "The managed rule group ID.",
						},
						"managed_list": schema.StringAttribute{
							Optional:    true,
							Description: "The managed list name.",
						},
						"expression": schema.StringAttribute{
							Optional:    true,
							Description: "The wirefilter match expression of the rule, for example `ip.src eq 10.0.0.1`.",
						},
						"sigchl": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "The token validation (signature challenge) settings.",
						},
						"value": schema.StringAttribute{
							Optional:    true,
							Description: "The IP access control value.",
						},
						"notes": schema.StringAttribute{
							Optional:    true,
							Description: "The rule notes.",
						},
					},
					Blocks: map[string]schema.Block{
						"actions": schema.SingleNestedBlock{
							Description: "Extended actions applied when the rule matches.",
							Attributes:  map[string]schema.Attribute{},
							Blocks: map[string]schema.Block{
								"response": schema.SingleNestedBlock{
									Description: "A custom response page.",
									Attributes: map[string]schema.Attribute{
										"id": schema.Int64Attribute{
											Optional:    true,
											Description: "The custom response page ID.",
										},
										"code": schema.Int64Attribute{
											Optional:    true,
											Description: "The custom response status code.",
										},
									},
								},
								"bypass": schema.SingleNestedBlock{
									Description: "The modules skipped by a whitelist rule.",
									Attributes: map[string]schema.Attribute{
										"skip": schema.StringAttribute{
											Optional:    true,
											Description: "The skip mode, for example `part`.",
										},
										"tags": schema.ListAttribute{
											Optional:    true,
											ElementType: types.StringType,
											Description: "The module stages to skip, for example `http_custom`.",
										},
										"regular_types": schema.ListAttribute{
											Optional:    true,
											ElementType: types.StringType,
											Description: "The managed rule types to skip, for example `sqli`.",
										},
										"regular_rules": schema.ListAttribute{
											Optional:    true,
											ElementType: types.Int64Type,
											Description: "The managed rule IDs to skip.",
										},
										"custom_rules": schema.ListAttribute{
											Optional:    true,
											ElementType: types.Int64Type,
											Description: "The custom rule IDs to skip.",
										},
									},
								},
							},
						},
						"rate_limit": schema.SingleNestedBlock{
							Description: "The rate limiting configuration.",
							Attributes: map[string]schema.Attribute{
								"interval": schema.Int64Attribute{
									Optional:    true,
									Description: "The counting interval in seconds.",
								},
								"ttl": schema.Int64Attribute{
									Optional:    true,
									Description: "The counting TTL in seconds.",
								},
								"on_hit": schema.BoolAttribute{
									Optional:    true,
									Description: "Whether the rule applies to requests served from cache.",
								},
							},
							Blocks: map[string]schema.Block{
								"characteristics": schema.SingleNestedBlock{
									Description: "The counting characteristics.",
									Attributes: map[string]schema.Attribute{
										"logic": schema.StringAttribute{
											Optional:    true,
											Description: "The logical relation, for example `and`.",
										},
									},
									Blocks: map[string]schema.Block{
										"criteria": schema.ListNestedBlock{
											Description: "The counting criteria.",
											NestedObject: schema.NestedBlockObject{
												Attributes: map[string]schema.Attribute{
													"logic": schema.StringAttribute{
														Optional:    true,
														Description: "The logical relation, for example `and`.",
													},
													"match_type": schema.StringAttribute{
														Optional:    true,
														Description: "The match field, for example `ip.src`.",
													},
												},
												Blocks: map[string]schema.Block{
													"criteria": schema.ListNestedBlock{
														Description: "The nested criteria.",
														NestedObject: schema.NestedBlockObject{
															Attributes: map[string]schema.Attribute{
																"logic": schema.StringAttribute{
																	Optional:    true,
																	Description: "The logical relation, for example `and`.",
																},
																"match_type": schema.StringAttribute{
																	Optional:    true,
																	Description: "The match field, for example `ip.src`.",
																},
															},
															Blocks: map[string]schema.Block{
																"criteria": schema.ListNestedBlock{
																	Description: "The innermost criteria.",
																	NestedObject: schema.NestedBlockObject{
																		Attributes: map[string]schema.Attribute{
																			"match_type": schema.StringAttribute{
																				Optional:    true,
																				Description: "The match field, for example `ip.src`.",
																			},
																		},
																	},
																},
															},
														},
													},
												},
											},
										},
									},
								},
								"threshold": schema.SingleNestedBlock{
									Description: "The counting thresholds.",
									Attributes: map[string]schema.Attribute{
										"request": schema.Int64Attribute{
											Optional:    true,
											Description: "The request count threshold.",
										},
										"traffic": schema.StringAttribute{
											Optional:    true,
											Description: "The traffic threshold (deprecated in the API).",
										},
										"managed_rules_blocked": schema.Int64Attribute{
											Optional:    true,
											Description: "The managed-rule hit count threshold.",
										},
										"distinct_managed_rules": schema.Int64Attribute{
											Optional:    true,
											Description: "The distinct managed-rule count threshold.",
										},
									},
									Blocks: map[string]schema.Block{
										"response_status": schema.SingleNestedBlock{
											Description: "The response status threshold.",
											Attributes: map[string]schema.Attribute{
												"code": schema.Int64Attribute{
													Optional:    true,
													Description: "The HTTP response status code.",
												},
												"count": schema.Int64Attribute{
													Optional:    true,
													Description: "The response count threshold.",
												},
												"ratio": schema.Int64Attribute{
													Optional:    true,
													Description: "The response percentage threshold.",
												},
											},
										},
									},
								},
							},
						},
						"timer": schema.SingleNestedBlock{
							Description: "The rule timer.",
							Attributes: map[string]schema.Attribute{
								"scopes": schema.StringAttribute{
									Optional:    true,
									Description: "The timer scope: `permanent`, `periods` or `weekly`.",
								},
								"zone": schema.Int64Attribute{
									Optional:    true,
									Description: "The timezone offset, from -12 to 14.",
								},
							},
							Blocks: map[string]schema.Block{
								"periods": schema.ListNestedBlock{
									Description: "The active time periods.",
									NestedObject: schema.NestedBlockObject{
										Attributes: map[string]schema.Attribute{
											"start": schema.StringAttribute{
												Optional:    true,
												Description: "The start time in RFC3339 format.",
											},
											"end": schema.StringAttribute{
												Optional:    true,
												Description: "The end time in RFC3339 format.",
											},
										},
									},
								},
								"weekly_periods": schema.ListNestedBlock{
									Description: "The weekly active time periods.",
									NestedObject: schema.NestedBlockObject{
										Attributes: map[string]schema.Attribute{
											"days": schema.StringAttribute{
												Optional:    true,
												Description: "The week days, for example `1,3`.",
											},
										},
										Blocks: map[string]schema.Block{
											"daily_periods": schema.ListNestedBlock{
												Description: "The daily active time periods.",
												NestedObject: schema.NestedBlockObject{
													Attributes: map[string]schema.Attribute{
														"start": schema.StringAttribute{
															Optional:    true,
															Description: "The start time in `HH:mm:ss` format.",
														},
														"end": schema.StringAttribute{
															Optional:    true,
															Description: "The end time in `HH:mm:ss` format.",
														},
													},
												},
											},
										},
									},
								},
							},
						},
						"app_sdk": schema.SingleNestedBlock{
							Description: "The APP SDK configuration.",
							Attributes: map[string]schema.Attribute{
								"feature_abnormal": schema.ListAttribute{
									Optional:    true,
									ElementType: types.StringType,
									Description: "The abnormal APP features.",
								},
								"custom_sign_status": schema.StringAttribute{
									Optional:    true,
									Description: "The custom signature switch status.",
								},
							},
							Blocks: map[string]schema.Block{
								"custom_sign": schema.SingleNestedBlock{
									Description: "The custom signature field.",
									Attributes: map[string]schema.Attribute{
										"key": schema.StringAttribute{
											Optional:    true,
											Description: "The field name.",
										},
										"value": schema.StringAttribute{
											Optional:    true,
											Description: "The field value.",
										},
									},
								},
							},
						},
						"app_package": schema.SingleNestedBlock{
							Description: "The repackaging detection configuration.",
							Blocks: map[string]schema.Block{
								"package_signs": schema.ListNestedBlock{
									Description: "The legal package names and signatures.",
									NestedObject: schema.NestedBlockObject{
										Attributes: map[string]schema.Attribute{
											"name": schema.StringAttribute{
												Optional:    true,
												Description: "The legal package name.",
											},
											"sign": schema.StringAttribute{
												Optional:    true,
												Description: "The package signature.",
											},
										},
									},
								},
							},
						},
						"managed_rulesets": schema.ListNestedBlock{
							Description: "The managed rule groups.",
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"attack_type": schema.Int64Attribute{
										Optional:    true,
										Description: "The attack type.",
									},
									"number_total": schema.Int64Attribute{
										Optional:    true,
										Description: "The total managed rule count.",
									},
									"number_enabled": schema.Int64Attribute{
										Optional:    true,
										Description: "The enabled managed rule count.",
									},
									"protection_level": schema.Int64Attribute{
										Optional:    true,
										Description: "The protection level.",
									},
									"action": schema.StringAttribute{
										Optional:    true,
										Description: "The action of the managed rule group.",
									},
								},
								Blocks: map[string]schema.Block{
									"managed_rules": schema.ListNestedBlock{
										Description: "The managed rules in the group.",
										NestedObject: schema.NestedBlockObject{
											Attributes: map[string]schema.Attribute{
												"id": schema.Int64Attribute{
													Optional:    true,
													Description: "The managed rule ID.",
												},
												"status": schema.StringAttribute{
													Optional:    true,
													Description: "The managed rule status.",
												},
												"action": schema.StringAttribute{
													Optional:    true,
													Description: "The managed rule action.",
												},
											},
										},
									},
								},
							},
						},
						"security_level": schema.SingleNestedBlock{
							Description: "The security level configuration.",
							Attributes: map[string]schema.Attribute{
								"value": schema.StringAttribute{
									Optional:    true,
									Description: "The security level: `off`, `essentially_off`, `low`, `medium`, `high` or `under_attack`.",
								},
							},
						},
					},
				},
			},
			"shared": schema.SingleNestedBlock{
				Attributes: map[string]schema.Attribute{
					"target": schema.StringAttribute{
						Optional:    true,
						Description: "The protection target type: `web` or `app`.",
					},
					"mode": schema.StringAttribute{
						Optional:    true,
						Description: "The web SDK integration mode: `automatic` or `manual`.",
					},
					"cross_site_id": schema.Int64Attribute{
						Optional:    true,
						Description: "The cross-site ID.",
					},
					"name": schema.StringAttribute{
						Optional:    true,
						Description: "The ruleset name.",
					},
					"action": schema.StringAttribute{
						Optional:    true,
						Description: "The shared action, for example `deny`.",
					},
					"expression": schema.StringAttribute{
						Optional:    true,
						Description: "The shared expression.",
					},
				},
				Blocks: map[string]schema.Block{
					"match": schema.SingleNestedBlock{
						Description: "The shared match engine.",
						Attributes: map[string]schema.Attribute{
							"logic": schema.StringAttribute{
								Optional:    true,
								Description: "The logical relation, for example `and`.",
							},
							"match_type": schema.StringAttribute{
								Optional:    true,
								Description: "The match field, for example `ip.src`.",
							},
							"match_operator": schema.StringAttribute{
								Optional:    true,
								Description: "The match operator, for example `eq`.",
							},
							"match_value": schema.StringAttribute{
								Optional:    true,
								Description: "The match value, for example `1.1.1.1`.",
							},
							"negate": schema.BoolAttribute{
								Optional:    true,
								Description: "Whether to negate the match result.",
							},
							"convert_to_lower": schema.BoolAttribute{
								Optional:    true,
								Description: "Whether the match value is case-insensitive.",
							},
						},
						Blocks: map[string]schema.Block{
							"criteria": schema.ListNestedBlock{
								Description: "The shared match criteria.",
								NestedObject: schema.NestedBlockObject{
									Attributes: map[string]schema.Attribute{
										"logic": schema.StringAttribute{
											Optional:    true,
											Description: "The logical relation, for example `and`.",
										},
										"match_type": schema.StringAttribute{
											Optional:    true,
											Description: "The match field.",
										},
										"match_operator": schema.StringAttribute{
											Optional:    true,
											Description: "The match operator.",
										},
										"match_value": schema.StringAttribute{
											Optional:    true,
											Description: "The match value.",
										},
										"negate": schema.BoolAttribute{
											Optional:    true,
											Description: "Whether to negate the match result.",
										},
										"convert_to_lower": schema.BoolAttribute{
											Optional:    true,
											Description: "Whether the match value is case-insensitive.",
										},
									},
									Blocks: map[string]schema.Block{
										"criteria": schema.ListNestedBlock{
											Description: "The nested shared match criteria.",
											NestedObject: schema.NestedBlockObject{
												Attributes: map[string]schema.Attribute{
													"logic": schema.StringAttribute{
														Optional:    true,
														Description: "The logical relation.",
													},
													"match_type": schema.StringAttribute{
														Optional:    true,
														Description: "The match field.",
													},
													"match_operator": schema.StringAttribute{
														Optional:    true,
														Description: "The match operator.",
													},
													"match_value": schema.StringAttribute{
														Optional:    true,
														Description: "The match value.",
													},
													"negate": schema.BoolAttribute{
														Optional:    true,
														Description: "Whether to negate the match result.",
													},
													"convert_to_lower": schema.BoolAttribute{
														Optional:    true,
														Description: "Whether the match value is case-insensitive.",
													},
												},
												Blocks: map[string]schema.Block{
													"criteria": schema.ListNestedBlock{
														Description: "The innermost shared match criteria.",
														NestedObject: schema.NestedBlockObject{
															Attributes: map[string]schema.Attribute{
																"match_type": schema.StringAttribute{
																	Optional:    true,
																	Description: "The match field.",
																},
																"match_operator": schema.StringAttribute{
																	Optional:    true,
																	Description: "The match operator.",
																},
																"match_value": schema.StringAttribute{
																	Optional:    true,
																	Description: "The match value.",
																},
																"negate": schema.BoolAttribute{
																	Optional:    true,
																	Description: "Whether to negate the match result.",
																},
																"convert_to_lower": schema.BoolAttribute{
																	Optional:    true,
																	Description: "Whether the match value is case-insensitive.",
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
					"actions": schema.SingleNestedBlock{
						Description: "The shared extended actions.",
						Blocks: map[string]schema.Block{
							"response": schema.SingleNestedBlock{
								Description: "A custom response page.",
								Attributes: map[string]schema.Attribute{
									"id": schema.Int64Attribute{
										Optional:    true,
										Description: "The custom response page ID.",
									},
									"code": schema.Int64Attribute{
										Optional:    true,
										Description: "The custom response status code.",
									},
								},
							},
						},
					},
				},
				Description: "Shared fields for every rule in the batch (WafBatchRuleShared): a batch-wide action, " +
					"target or expression. Removing the block sends an empty Shared payload to clear the batch-wide " +
					"fields; never setting it leaves any remote value untouched.",
			},
		},
	}
}

func (r *userWafRulesetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan userWafRulesetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiags := plan.Timeouts.Create(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	if client == nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: missing provider meta", userWafRulesetTypeName),
			"The provider meta was not injected; report this to the provider developers.")
		return
	}

	// One budget bounds the whole create: the write, the position follow-up,
	// any create reconciliation and the read-back all derive from opCtx, and
	// each step receives the remaining budget instead of the full timeout.
	opCtx, cancelOperation, remainingBudget := beginUserWafRulesetOperation(ctx, operationTimeout)
	defer cancelOperation()

	// A create whose outcome is uncertain is reconciled under a fresh, short
	// context derived from the framework ctx instead of opCtx: the operation
	// budget is typically exhausted in exactly the cases reconciliation exists
	// for (deadline-exceeded writes), and a List/Get run against an expired
	// opCtx fails on ctx.Err() before any request is issued, which made the
	// recovery dead code (F-02). The recovery context is derived from ctx (not
	// opCtx), so it is independent of the create deadline while still honouring
	// cancellation of the Terraform operation. It also covers the position
	// follow-up and the read-back of a recovered create, so the recovered
	// identity completes the apply instead of persisting state that the same
	// apply then fails to read back.
	recoverCtx, cancelRecover, recoverBudget := beginUserWafRulesetRecovery(ctx)
	defer cancelRecover()
	recovered := false

	instanceId := plan.InstanceId.ValueString()
	request := map[string]interface{}{
		"InstanceId": instanceId,
		"Phase":      plan.Phase.ValueString(),
		"Name":       plan.Name.ValueString(),
		"Expression": plan.Expression.ValueString(),
	}
	if err := mergeOptionalString(&request, "Description", plan.Description); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: invalid description", userWafRulesetTypeName), err.Error())
		return
	}
	// Status is Optional+Computed without a schema Default: an apply that omits
	// it must not carry a provider-side default into state, or the next apply
	// would force the remote value back (F-16). The create-time "on" applies
	// only to the request of this create, mirroring the Create API's documented
	// initial value.
	createStatus := userWafCreateStatus(plan.Status)
	request["Status"] = createStatus
	if !plan.Rules.IsNull() {
		raw, err := userWafRulesJSON(plan.Rules)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: invalid rules", userWafRulesetTypeName), err.Error())
			return
		}
		request["Rules"] = raw
	}
	if !plan.Shared.IsNull() {
		raw, err := userWafSharedJSON(plan.Shared)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: invalid shared", userWafRulesetTypeName), err.Error())
			return
		}
		request["Shared"] = raw
	}

	action := "CreateUserWafRuleset"
	response, err := writeUserWafRuleset(opCtx, client, action, nil, request, remainingBudget())
	rulesetId := ""
	// Create has no ClientToken and is sent with the non-idempotent policy, so a
	// transport error, timeout or 5xx can still have created the ruleset on the
	// server. Reconcile only on those ambiguous outcomes: an effective write
	// must keep a managed identity instead of becoming an orphan no state entry
	// can track (E-STATE). A deterministic 4xx/business error means the create
	// did not take effect and is reported as-is — adopting a same-name ruleset
	// after a rejected write would report a failed create as success and hide
	// that the planned fields were never written (R-ERR-02).
	if err != nil {
		if !isAmbiguousCreateError(err) {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: calling %s", userWafRulesetTypeName, action), err.Error())
			return
		}
		recoveredId, reconcileErr := r.reconcileCreatedRulesetId(recoverCtx, client, instanceId, &plan, request, recoverBudget())
		if reconcileErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: calling %s", userWafRulesetTypeName, action),
				fmt.Sprintf("%s; the create may still have taken effect, and reconciling against the instance failed: %s. Verify the instance and import or clean up the ruleset manually", err.Error(), reconcileErr.Error()))
			return
		}
		if recoveredId == "" {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: calling %s", userWafRulesetTypeName, action), err.Error())
			return
		}
		rulesetId = recoveredId
		recovered = true
		resp.Diagnostics.AddWarning(fmt.Sprintf("Creating %s: create response lost; ruleset recovered by reconciliation", userWafRulesetTypeName),
			fmt.Sprintf("%s failed with %v, but the ruleset named %q exists in phase %q of the instance; its identity was recovered by listing the instance's rulesets. The read-back below completes the state from the server", action, err, plan.Name.ValueString(), plan.Phase.ValueString()))
	} else {
		// numberToString(float64(0)) is "0", so a zero-valued Id would pass a
		// plain emptiness check and write a ghost `instance_id:0` state entry —
		// the same form getUserWafRuleset guards against. Reuse the shared
		// emptiness predicate. A 2xx response without a usable Id is also
		// ambiguous — the same-family Get answers absence with 2xx and an empty
		// identity — so reconcile against ListUserWafRulesets before failing: a
		// ruleset that was created keeps a managed identity instead of becoming
		// an orphan no state entry can track (E-STATE), and a confirmed absence
		// is a clean, retryable error.
		rulesetId = numberToString(response["Id"])
		if isEmptyRulesetId(response["Id"]) {
			recoveredId, reconcileErr := r.reconcileCreatedRulesetId(recoverCtx, client, instanceId, &plan, request, recoverBudget())
			if reconcileErr != nil {
				resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: unusable ruleset id in response", userWafRulesetTypeName),
					fmt.Sprintf("The %s response carried a nil or zero Id (%v); %s. The ruleset may have been created; verify the instance and import or clean up the ruleset manually", action, response, reconcileErr.Error()))
				return
			}
			if recoveredId == "" {
				resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: unusable ruleset id in response", userWafRulesetTypeName),
					fmt.Sprintf("The %s response carried a nil or zero Id and no ruleset named %q exists in phase %q of the instance, so the create did not take effect; retry the apply", action, plan.Name.ValueString(), plan.Phase.ValueString()))
				return
			}
			rulesetId = recoveredId
			recovered = true
			resp.Diagnostics.AddWarning(fmt.Sprintf("Creating %s: ruleset id recovered by reconciliation", userWafRulesetTypeName),
				fmt.Sprintf("The %s response carried a nil or zero Id; the created ruleset was identified by listing the instance's phase %q rulesets and matching the name %q. The read-back below completes the state from the server", action, plan.Phase.ValueString(), plan.Name.ValueString()))
		}
	}
	id := fmt.Sprintf("%s:%s", instanceId, rulesetId)

	// Persist the allocated identity before any follow-up write so a later
	// failure does not lose it. Position and status are Optional+Computed and
	// the read-back below may not run (object == nil without error), so this
	// early Set can become the final state: a plan that does not set them still
	// carries unknown values here, which Terraform rejects as an inconsistent
	// result. Normalize them to the values this create actually holds —
	// position was not sent by Create (null), status was sent as createStatus —
	// mirroring the Region handling in
	// resource_alicloud_governance_service_activation.go.
	trackedPlan := plan
	trackedPlan.Id = types.StringValue(id)
	trackedPlan.RulesetId = types.StringValue(rulesetId)
	if trackedPlan.Position.IsUnknown() {
		trackedPlan.Position = types.Int64Null()
	}
	if trackedPlan.Status.IsUnknown() || trackedPlan.Status.IsNull() {
		trackedPlan.Status = types.StringValue(createStatus)
	}
	// Rule ids are Optional+Computed and plan as unknown when unset; normalize
	// them to null here so this early Set stays consistent (the read-back
	// backfills the server-assigned ids when it runs).
	trackedPlan.Rules = userWafRuleIdsForWire(trackedPlan.Rules)
	resp.Diagnostics.Append(resp.State.Set(ctx, trackedPlan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// After a reconciliation the operation budget is often exhausted (that is
	// why the create was reconciled), so the follow-up steps of a recovered
	// create run under the recovery context; the normal path keeps the
	// operation budget.
	followCtx, followBudget := opCtx, remainingBudget
	if recovered {
		followCtx, followBudget = recoverCtx, recoverBudget
	}

	// Position is update-only in the API; when set in the plan, apply it via an
	// Update right after creation so the created resource matches the plan. A
	// position-only call is used so the follow-up neither re-sends nor clears
	// any other field of the freshly created ruleset.
	if !plan.Position.IsNull() && !plan.Position.IsUnknown() {
		if err := r.applyPosition(followCtx, client, instanceId, rulesetId, plan.Position.ValueInt64(), followBudget()); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: applying position via %s", userWafRulesetTypeName, "UpdateUserWafRuleset"), err.Error())
			return
		}
	}

	object, getErr := r.readBackUserWafRuleset(followCtx, client, instanceId, rulesetId, followBudget)
	if getErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: reading back", userWafRulesetTypeName), getErr.Error())
		return
	}
	if object == nil {
		// Create succeeded but the read-back answered an empty object (the
		// eventual-consistency form callGet folds to nil); the state keeps the
		// trackedPlan values written above. Surface it instead of passing
		// silently.
		resp.Diagnostics.AddWarning(fmt.Sprintf("Creating %s: read-back returned no ruleset", userWafRulesetTypeName),
			fmt.Sprintf("%s succeeded (id %s) but GetUserWafRuleset answered an empty object; the state was written from the plan. Run `terraform refresh` once the ruleset is visible to adopt server-side values.", action, id))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, userWafRulesetState(object, instanceId, &plan))...)
}

func (r *userWafRulesetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state userWafRulesetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	if client == nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: missing provider meta", userWafRulesetTypeName),
			"The provider meta was not injected; report this to the provider developers.")
		return
	}

	instanceId, rulesetId, ok := splitUserWafRulesetId(state.Id.ValueString())
	if !ok {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid id", userWafRulesetTypeName),
			fmt.Sprintf("The resource id %q is not in `instance_id:ruleset_id` format.", state.Id.ValueString()))
		return
	}

	object, err := r.callGet(ctx, client, instanceId, rulesetId, 5*time.Minute)
	if err != nil {
		if errs.NotFoundError(err) || errs.IsExpectedErrors(err, userWafRulesetNotExistCodes) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: calling GetUserWafRuleset", userWafRulesetTypeName), err.Error())
		return
	}
	if object == nil {
		// The Get API answers both a genuinely absent ruleset and one that is
		// not yet visible with the same 200 + empty-object form. Removing the
		// state on the not-yet-visible form loses the identity of a ruleset
		// this configuration just wrote, and the next apply would recreate it
		// (a duplicate, or a name-conflict failure). Cross-check with
		// ListUserWafRulesets before deciding: the list still carrying the
		// ruleset id means the Get answer is the not-yet-visible form, so the
		// state is kept for a later refresh.
		present, listErr := userWafRulesetListed(ctx, client, instanceId, rulesetId)
		if listErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: verifying an empty read-back with %s", userWafRulesetTypeName, userWafRulesetsAction), listErr.Error())
			return
		}
		if present {
			resp.Diagnostics.AddWarning(fmt.Sprintf("Reading %s: get returned no ruleset but the list still carries it", userWafRulesetTypeName),
				fmt.Sprintf("GetUserWafRuleset answered an empty object for id %s but %s still returns it; the state was kept. Run `terraform refresh` once the ruleset is visible to adopt server-side values.", state.Id.ValueString(), userWafRulesetsAction))
			return
		}
		resp.State.RemoveResource(ctx)
		return
	}
	newState := userWafRulesetState(object, instanceId, &state)
	newState.Rules = rulesStateAfterRead(object, state.Rules)
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *userWafRulesetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan userWafRulesetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state userWafRulesetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiags := plan.Timeouts.Update(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	if client == nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: missing provider meta", userWafRulesetTypeName),
			"The provider meta was not injected; report this to the provider developers.")
		return
	}

	// One budget bounds the whole update: the write and the read-back both
	// derive from opCtx and receive the remaining budget, so the read-back can
	// no longer double the user-configured timeout.
	opCtx, cancelOperation, remainingBudget := beginUserWafRulesetOperation(ctx, operationTimeout)
	defer cancelOperation()

	instanceId, rulesetId, ok := splitUserWafRulesetId(state.Id.ValueString())
	if !ok {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: invalid id", userWafRulesetTypeName),
			fmt.Sprintf("The resource id %q is not in `instance_id:ruleset_id` format.", state.Id.ValueString()))
		return
	}

	if err := r.callUpdate(opCtx, client, instanceId, rulesetId, &plan, &state, remainingBudget()); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: calling UpdateUserWafRuleset", userWafRulesetTypeName), err.Error())
		return
	}

	object, getErr := r.readBackUserWafRuleset(opCtx, client, instanceId, rulesetId, remainingBudget)
	if getErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: reading back", userWafRulesetTypeName), getErr.Error())
		return
	}
	if object == nil {
		// A successful Update followed by an empty read-back is the
		// eventual-consistency form the Create path already handles: the
		// ruleset was just written and its identity is still valid, so the
		// state must not be dropped (a removed state entry would recreate the
		// ruleset on the next apply and leave a duplicate remotely). Keep the
		// applied model and surface the event; the next refresh adopts the
		// server-side values once the write is visible.
		tracked := plan
		tracked.Id = state.Id
		tracked.RulesetId = state.RulesetId
		if tracked.Position.IsUnknown() {
			tracked.Position = types.Int64Null()
		}
		// Rule ids plan as unknown when unset (Optional+Computed); normalize so
		// the Set below stays consistent (a later refresh backfills the
		// server-assigned ids).
		tracked.Rules = userWafRuleIdsForWire(tracked.Rules)
		resp.Diagnostics.AddWarning(fmt.Sprintf("Updating %s: read-back returned no ruleset", userWafRulesetTypeName),
			fmt.Sprintf("%s succeeded (id %s) but GetUserWafRuleset answered an empty object; the state was written from the plan. Run `terraform refresh` once the ruleset is visible to adopt server-side values.", "UpdateUserWafRuleset", state.Id.ValueString()))
		resp.Diagnostics.Append(resp.State.Set(ctx, tracked)...)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, userWafRulesetState(object, instanceId, &plan))...)
}

func (r *userWafRulesetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state userWafRulesetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiags := state.Timeouts.Delete(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	if client == nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: missing provider meta", userWafRulesetTypeName),
			"The provider meta was not injected; report this to the provider developers.")
		return
	}

	// The single delete RPC derives from opCtx so cancellation propagates into
	// the HTTP round trip (there is no follow-up step, so the budget is only
	// the write itself).
	opCtx, cancelOperation, remainingBudget := beginUserWafRulesetOperation(ctx, operationTimeout)
	defer cancelOperation()

	instanceId, rulesetId, ok := splitUserWafRulesetId(state.Id.ValueString())
	if !ok {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: invalid id", userWafRulesetTypeName),
			fmt.Sprintf("The resource id %q is not in `instance_id:ruleset_id` format.", state.Id.ValueString()))
		return
	}

	request := map[string]interface{}{
		"InstanceId": instanceId,
		"Id":         rulesetId,
	}
	action := "DeleteUserWafRuleset"
	_, err := writeUserWafRuleset(opCtx, client, action, nil, request, remainingBudget())
	if err != nil {
		// The target or the parent instance may already be gone: the API
		// answers with the Ruleset.NotExist/InstanceNotExist business codes
		// (HTTP 403/400) rather than a 404, so both forms are checked to keep
		// Delete idempotent.
		if errs.NotFoundError(err) || errs.IsExpectedErrors(err, userWafRulesetNotExistCodes) {
			return
		}
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: calling %s", userWafRulesetTypeName, action), err.Error())
		return
	}
}

func (r *userWafRulesetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// callUpdate sends the updatable fields to UpdateUserWafRuleset. Phase and
// instance_id are not sent: Phase is create-only (RequiresReplace) and
// instance_id is part of the identity. The API applies partial updates — a
// key that is not sent keeps its remote value — so for description/rules/
// shared, callUpdate distinguishes removal from never-configured: an
// attribute that is null in the plan but present in the prior state is a
// removal and is sent as an explicit empty value, clearing the remote field;
// an attribute that is null in both the plan and the prior state was never
// managed by this configuration, so the key is skipped (mirroring Create) and
// an unrelated update never wipes a value the configuration does not own.
// Position has no empty form value and is only sent when the plan sets it; a
// removed position keeps the remote value, which the Computed attribute
// reflects by re-reading it.
func (r *userWafRulesetResource) callUpdate(ctx context.Context, client *tfclient.AliyunClient, instanceId, rulesetId string, plan, state *userWafRulesetResourceModel, timeout time.Duration) error {
	request := map[string]interface{}{
		"InstanceId": instanceId,
		"Id":         rulesetId,
		"Name":       plan.Name.ValueString(),
		"Expression": plan.Expression.ValueString(),
	}
	if err := mergePartialString(&request, "Description", plan.Description, state.Description); err != nil {
		return err
	}
	if err := mergeOptionalString(&request, "Status", plan.Status); err != nil {
		return err
	}
	if !plan.Position.IsNull() && !plan.Position.IsUnknown() {
		request["Position"] = plan.Position.ValueInt64()
	}
	if !plan.Rules.IsNull() {
		// Carry the state's rule ids into the payload before encoding: a rule
		// whose configured id is null takes the id recorded in the state (which
		// the read path backfilled from the server), so the update re-addresses
		// the same rules instead of sending id-less entries the service would
		// treat as new rules (F-13).
		raw, err := userWafRulesJSON(rulesWithCarriedStateIds(plan.Rules, state.Rules))
		if err != nil {
			return err
		}
		request["Rules"] = raw
	} else if !state.Rules.IsNull() && !state.Rules.IsUnknown() {
		// A previously managed rules block was removed: send the explicit empty
		// array to clear the remote rules.
		request["Rules"] = "[]"
	}
	if !plan.Shared.IsNull() {
		raw, err := userWafSharedJSON(plan.Shared)
		if err != nil {
			return err
		}
		request["Shared"] = raw
	} else if !state.Shared.IsNull() && !state.Shared.IsUnknown() {
		// A previously managed shared block was removed: send the explicit empty
		// object to clear the remote shared fields.
		request["Shared"] = "{}"
	}
	action := "UpdateUserWafRuleset"
	_, err := writeUserWafRuleset(ctx, client, action, nil, request, timeout)
	return err
}

// applyPosition sends a position-only UpdateUserWafRuleset call. Position is
// update-only in the API, so a plan that sets it is applied right after
// creation; only the position key is sent so the follow-up neither re-sends
// nor clears other fields of the freshly created ruleset.
func (r *userWafRulesetResource) applyPosition(ctx context.Context, client *tfclient.AliyunClient, instanceId, rulesetId string, position int64, timeout time.Duration) error {
	request := map[string]interface{}{
		"InstanceId": instanceId,
		"Id":         rulesetId,
		"Position":   position,
	}
	action := "UpdateUserWafRuleset"
	_, err := writeUserWafRuleset(ctx, client, action, nil, request, timeout)
	return err
}

// callGet reads the ruleset within the caller's timeout. Read uses the default
// 5-minute budget; Create/Update pass the remaining budget of their single
// operation deadline so a shortened `timeouts.create`/`timeouts.update` bounds
// the whole operation including the read-back, and a read-back late in the
// operation no longer restarts from the full timeout (R5.7).
func (r *userWafRulesetResource) callGet(ctx context.Context, client *tfclient.AliyunClient, instanceId, rulesetId string, timeout time.Duration) (map[string]interface{}, error) {
	return getUserWafRuleset(ctx, client, instanceId, rulesetId, timeout)
}

// reconcileCreatedRulesetId recovers the ruleset identity after an ambiguous
// Create (2xx without a usable Id, or a transport/timeout/5xx/undecodable-2xx
// error that may still have created the ruleset), keeping a ruleset that was
// created managed instead of orphaning it (E-STATE). It lists the instance's
// rulesets for the planned phase, matches the planned name exactly, and then
// reads the single candidate back and requires its server-side fields to match
// everything this create sent (see userWafRulesetMatchesPlan): only then is it
// attributed to this create. No match confirms the create did not take effect;
// a name match whose Get answer is the not-yet-visible empty form, more than
// one name match, or a candidate whose fields differ from the sent request is
// not adopted — an unrelated ruleset must never be claimed as the result of a
// create that was rejected or never executed (F-14). The recovered identity
// flows into the normal read-back, so the state still reflects the
// server-side ruleset. The ctx/timeout are the caller's recovery budget (see
// beginUserWafRulesetRecovery), independent of the create's operation budget.
func (r *userWafRulesetResource) reconcileCreatedRulesetId(ctx context.Context, client *tfclient.AliyunClient, instanceId string, plan *userWafRulesetResourceModel, request map[string]interface{}, timeout time.Duration) (string, error) {
	items, err := listUserWafRulesetsPages(ctx, client, instanceId, plan.Phase.ValueString(), "", timeout)
	if err != nil {
		return "", fmt.Errorf("listing the instance's rulesets to reconcile the create failed: %w", err)
	}
	name := plan.Name.ValueString()
	matches := make([]string, 0, 1)
	for _, item := range items {
		itemName, nameOk := item["Name"].(string)
		if !nameOk || itemName != name || isEmptyRulesetId(item["Id"]) {
			continue
		}
		matches = append(matches, numberToString(item["Id"]))
	}
	switch len(matches) {
	case 0:
		return "", nil
	case 1:
		candidate, getErr := getUserWafRuleset(ctx, client, instanceId, matches[0], timeout)
		if getErr != nil {
			return "", fmt.Errorf("reading the same-name ruleset %s to attribute the create failed: %w", matches[0], getErr)
		}
		if candidate == nil {
			// The list carries the ruleset but Get answers the empty
			// not-yet-visible form, so the create's effect cannot be proven
			// either way: report the ambiguity instead of a clean absence — a
			// clean absence makes Create report "did not take effect; retry",
			// which retries the name and duplicates the ruleset (F-12).
			return "", fmt.Errorf("a ruleset named %q (id %s) appears in the instance's phase %q rulesets but GetUserWafRuleset answered an empty object for it, so the create cannot be attributed; verify the instance and import or clean up the ruleset manually", name, matches[0], plan.Phase.ValueString())
		}
		if !userWafRulesetMatchesPlan(candidate, request) {
			return "", fmt.Errorf("a ruleset named %q exists in phase %q with id %s, but its server-side fields (expression, description, status or rules) do not match what this create sent, so it was not adopted as the result of this create; verify the instance and import or clean up the ruleset manually", name, plan.Phase.ValueString(), matches[0])
		}
		return matches[0], nil
	default:
		return "", fmt.Errorf("the create cannot be attributed to one ruleset: %d rulesets named %q exist in phase %q of the instance, so none was adopted", len(matches), name, plan.Phase.ValueString())
	}
}

// userWafRulesetMatchesPlan reports whether a server-side ruleset read back by
// GetUserWafRuleset provably carries the fields this create wrote. Attribution
// must be proven, not assumed: comparing only the expression let an unrelated
// same-name ruleset with a different status or different rules be adopted as
// the create's result, masking both the failed create and the drift (F-14).
// Every key the create request carried is therefore compared against the
// server object: expression and description as strings, status as the string
// this create sent (the create path always sends one), and the rules payload
// through userWafConfiguredFieldsMatch (every configured field must appear in
// the server echo with the same value). The shared payload is compared the
// same way but tolerates an absent echo, because the Get response was observed
// to carry no Shared payload right after a successful write (see
// passthroughShared) — a present echo must still match. Anything short of that
// is a mismatch and must be reported as ambiguity, not adopted.
func userWafRulesetMatchesPlan(object map[string]interface{}, request map[string]interface{}) bool {
	if object == nil || request == nil {
		return false
	}
	expression, _ := object["Expression"].(string)
	sentExpression, _ := request["Expression"].(string)
	if expression != sentExpression {
		return false
	}
	if sentDescription, ok := request["Description"].(string); ok {
		description, _ := object["Description"].(string)
		if description != sentDescription {
			return false
		}
	}
	if sentStatus, ok := request["Status"].(string); ok {
		status, _ := object["Status"].(string)
		if status != sentStatus {
			return false
		}
	}
	if sentRules, ok := request["Rules"]; ok {
		if !userWafConfiguredFieldsMatch(sentRules, object["Rules"]) {
			return false
		}
	}
	if sentShared, ok := request["Shared"]; ok {
		if !emptyUserWafJSONField(object["Shared"]) && !userWafConfiguredFieldsMatch(sentShared, object["Shared"]) {
			return false
		}
	}
	return true
}

// userWafConfiguredFieldsMatch decodes the JSON payload a create sent for one
// field and the server's echo of the same field, and reports whether every
// configured element appears in the echo with the same value. The echo is
// normalized and server-augmented — extra keys such as per-rule Config are
// allowed — so this is a subset match: only the keys the request carried must
// be present and equal, and numbers compare numerically so int64/float64
// round-trips do not fail the match. An echo that cannot be decoded, or a
// configured array whose echo has a different length, is a mismatch: the
// recovery then reports ambiguity instead of adopting the ruleset.
func userWafConfiguredFieldsMatch(sent, echo interface{}) bool {
	sentText, ok := sent.(string)
	if !ok {
		// The create did not carry a JSON payload for this field (it was sent
		// as a non-string or not sent at all by the caller's contract).
		return true
	}
	var sentValue interface{}
	if err := json.Unmarshal([]byte(sentText), &sentValue); err != nil {
		return false
	}
	echoText, _ := echo.(string)
	var echoValue interface{}
	if err := json.Unmarshal([]byte(echoText), &echoValue); err != nil {
		return false
	}
	return userWafValueCovered(sentValue, echoValue)
}

// userWafValueCovered is the recursive subset predicate behind
// userWafConfiguredFieldsMatch. Both values come from encoding/json decoding,
// so the dynamic types are the canonical set below; numbers compare as
// float64. A nil echo under a configured want is a mismatch, except that a
// null want is covered by anything the server omitted (the request never
// carried the value).
func userWafValueCovered(want, have interface{}) bool {
	if want == nil {
		return true
	}
	switch w := want.(type) {
	case map[string]interface{}:
		h, ok := have.(map[string]interface{})
		if !ok {
			return false
		}
		for key, child := range w {
			if !userWafValueCovered(child, h[key]) {
				return false
			}
		}
		return true
	case []interface{}:
		h, ok := have.([]interface{})
		if !ok || len(w) != len(h) {
			return false
		}
		for i := range w {
			if !userWafValueCovered(w[i], h[i]) {
				return false
			}
		}
		return true
	case string:
		h, ok := have.(string)
		return ok && h == w
	case bool:
		h, ok := have.(bool)
		return ok && h == w
	case float64:
		h, ok := have.(float64)
		return ok && h == w
	}
	return false
}

// isAmbiguousCreateError reports whether a Create error leaves the write's
// outcome uncertain. Only transport/timeout errors, 5xx responses and 2xx
// responses whose body could not be decoded qualify: the request may have been
// executed server-side before the response was lost. Deterministic
// client-side and 4xx/business errors mean the write was rejected and must not
// trigger identity reconciliation. An undecodable 3xx/4xx body is classified
// by the client as an explicit rejection (ErrRpcRejectedResponse), so only the
// unknown-outcome sentinel reconciles.
func isAmbiguousCreateError(err error) bool {
	if err == nil {
		return false
	}
	// Provider errors may be wrapped in errs.ComplexError, which does not
	// implement Unwrap, so the cause is peeled explicitly before checking for a
	// deadline.
	unwrapped := err
	for {
		complexErr, ok := unwrapped.(*errs.ComplexError)
		if !ok || complexErr.Cause == nil {
			break
		}
		unwrapped = complexErr.Cause
	}
	if errors.Is(unwrapped, context.DeadlineExceeded) {
		return true
	}
	// A 2xx response whose body could not be decoded (client.ErrUnreadableResponse)
	// leaves the outcome unknown — the request reached the service and may have
	// been applied before the response was lost, so it reconciles like a
	// transport error (F-01).
	if errors.Is(err, tfclient.ErrUnreadableResponse) || errors.Is(unwrapped, tfclient.ErrUnreadableResponse) {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx:
		return true
	}
	return false
}

// beginUserWafRulesetOperation derives one operation context from the
// framework ctx and the configured operation timeout. Every sequential RPC of
// the operation (write, position follow-up, reconcile, read-back) runs against
// opCtx, and remainingBudget() reports what is left of the single deadline so
// a mid-operation step no longer restarts from the full timeout: the whole
// create/update/delete is bounded by one user-configured budget. Cancelling
// the Terraform operation (or exhausting the budget) propagates into every
// in-flight HTTP request through RpcPostWithContext, so the transport is
// aborted instead of only the retry loop being stopped.
func beginUserWafRulesetOperation(ctx context.Context, timeout time.Duration) (opCtx context.Context, cancel context.CancelFunc, remainingBudget func() time.Duration) {
	opCtx, cancel = context.WithTimeout(ctx, timeout)
	deadline, _ := opCtx.Deadline()
	remainingBudget = func() time.Duration {
		return time.Until(deadline)
	}
	return opCtx, cancel, remainingBudget
}

// userWafCreateReconcileTimeout bounds the recovery of an ambiguous create
// (list + get + the follow-up steps of the recovered ruleset). It is a fixed
// short budget rather than the user-configured create timeout so the total
// apply time stays bounded even when the create itself burned its whole
// budget before the outcome became uncertain.
const userWafCreateReconcileTimeout = 2 * time.Minute

// beginUserWafRulesetRecovery derives the context under which an ambiguous
// create is reconciled. It is derived from the framework ctx, not from opCtx:
// the create's operation budget is often already exhausted in exactly the
// cases reconciliation exists for (a deadline-exceeded write), and List/Get
// against an expired context fail on ctx.Err() before any request is issued —
// which made the recovery dead code (F-02). Deriving from ctx keeps the
// recovery independent of the create deadline while still honouring
// cancellation of the Terraform operation.
func beginUserWafRulesetRecovery(ctx context.Context) (recoverCtx context.Context, cancel context.CancelFunc, recoverBudget func() time.Duration) {
	recoverCtx, cancel = context.WithTimeout(ctx, userWafCreateReconcileTimeout)
	deadline, _ := recoverCtx.Deadline()
	recoverBudget = func() time.Duration {
		return time.Until(deadline)
	}
	return recoverCtx, cancel, recoverBudget
}

// userWafReadBackAttempts / userWafReadBackInterval bound the bounded retry a
// write's read-back gets before falling to the warn-and-keep-plan path: right
// after a successful write the Get call can answer the eventual-consistency
// form (HTTP 200 with an empty object), and failing immediately would leave
// the state on plan values when the server just needs a moment (F-12).
const (
	userWafReadBackAttempts = 3
	userWafReadBackInterval = 2 * time.Second
)

// readBackUserWafRuleset reads a freshly written ruleset back, retrying the
// empty-object (eventual-consistency) form a few times within the caller's
// budget. A Get error is returned as-is; an object that is still empty after
// the bounded retries returns (nil, nil) so the caller keeps its warn-and-
// keep-plan handling. The retry loop is bounded by the caller's context, so a
// cancelled or expired operation aborts instead of sleeping through.
func (r *userWafRulesetResource) readBackUserWafRuleset(ctx context.Context, client *tfclient.AliyunClient, instanceId, rulesetId string, remainingBudget func() time.Duration) (map[string]interface{}, error) {
	for attempt := 1; ; attempt++ {
		object, err := r.callGet(ctx, client, instanceId, rulesetId, remainingBudget())
		if err != nil {
			return nil, err
		}
		if object != nil || attempt >= userWafReadBackAttempts {
			return object, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(userWafReadBackInterval):
		}
	}
}

// userWafCreateStatus resolves the status value a create sends. Status is
// Optional+Computed without a schema Default so an apply that omits it never
// carries a provider-side default into state (F-16); the create request still
// needs an explicit initial value, and the documented one is "on". A plan
// value that is still unknown cannot happen here (the attribute is not
// computed from a data source), but a known configured value always wins.
func userWafCreateStatus(planStatus types.String) string {
	if !planStatus.IsNull() && !planStatus.IsUnknown() {
		return planStatus.ValueString()
	}
	return "on"
}

// mapUserWafRuleIds rebuilds a rules list with each rule's id attribute
// replaced. It is the shared engine of the rule-id round-trip helpers (F-13):
// only the id attribute is touched, every other attribute and the list length
// are preserved, and a list whose ids all pass through unchanged is returned
// as-is so equality-sensitive callers keep their value. idFor returns the
// replacement and whether it applies.
func mapUserWafRuleIds(v types.List, idFor func(current attr.Value, index int) (attr.Value, bool)) types.List {
	if v.IsNull() || v.IsUnknown() {
		return v
	}
	elements := make([]attr.Value, len(v.Elements()))
	copy(elements, v.Elements())
	changed := false
	for i, element := range elements {
		rule, ok := element.(types.Object)
		if !ok {
			continue
		}
		attributes := rule.Attributes()
		current, has := attributes["id"]
		if !has {
			continue
		}
		replacement, apply := idFor(current, i)
		if !apply {
			continue
		}
		values := make(map[string]attr.Value, len(attributes))
		for key, value := range attributes {
			values[key] = value
		}
		values["id"] = replacement
		elements[i] = types.ObjectValueMust(userWafRuleAttrTypes, values)
		changed = true
	}
	if !changed {
		return v
	}
	return types.ListValueMust(userWafRuleObjectType, elements)
}

// userWafRuleIdsForWire resolves the rules' id attribute for the wire payload.
// The attribute is Optional+Computed: on create (or for a newly added rule on
// update) Terraform plans an unset id as unknown, which means "not configured
// — the service assigns one" (F-13), so it is normalized to null (and omitted
// from the payload by fwValueToInterface) instead of failing the apply as a
// genuinely unknown value. A known or already-null id passes through.
func userWafRuleIdsForWire(v types.List) types.List {
	return mapUserWafRuleIds(v, func(current attr.Value, _ int) (attr.Value, bool) {
		if current.IsUnknown() {
			return types.Int64Null(), true
		}
		return current, false
	})
}

// rulesWithServerRuleIds backfills the server-assigned rule ids into the
// state rules: the Get echo carries the id the service assigned to each rule,
// and keeping it in state lets the next Update address the same rules instead
// of re-sending id-less entries the service would treat as new rules (F-13).
// Only positions whose configured id is null/unknown take the server value; a
// configured id is the user's choice and is kept. A length mismatch (the
// server reordered or rewrote the array) backfills nothing rather than
// assigning ids to the wrong rules, and a null/unknown prior stays as it is.
func rulesWithServerRuleIds(remote interface{}, prior types.List) types.List {
	if prior.IsNull() || prior.IsUnknown() {
		return prior
	}
	raw, ok := remote.(string)
	if !ok {
		return prior
	}
	var decoded []interface{}
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		return prior
	}
	if len(prior.Elements()) != len(decoded) {
		return prior
	}
	return mapUserWafRuleIds(prior, func(current attr.Value, index int) (attr.Value, bool) {
		if !current.IsNull() && !current.IsUnknown() {
			return current, false
		}
		serverRule, ok := decoded[index].(map[string]interface{})
		if !ok {
			return current, false
		}
		serverId, ok := toInt64(serverRule["Id"])
		if !ok || serverId == 0 {
			return current, false
		}
		return types.Int64Value(serverId), true
	})
}

// rulesWithCarriedStateIds carries the state's rule ids into the planned rules
// before the update payload is encoded: a rule whose configured id is null
// takes the id recorded in the state (which the read path backfilled from the
// server), so an update re-addresses the same rules instead of letting the
// service assign new ids for the id-less entries (F-13). Length mismatch or
// null/unknown operands pass the plan through unchanged.
func rulesWithCarriedStateIds(plan, state types.List) types.List {
	if plan.IsNull() || plan.IsUnknown() || state.IsNull() || state.IsUnknown() {
		return plan
	}
	stateElements := state.Elements()
	if len(plan.Elements()) != len(stateElements) {
		return plan
	}
	return mapUserWafRuleIds(plan, func(current attr.Value, index int) (attr.Value, bool) {
		if !current.IsNull() && !current.IsUnknown() {
			return current, false
		}
		stateRule, ok := stateElements[index].(types.Object)
		if !ok {
			return current, false
		}
		stateId, has := stateRule.Attributes()["id"]
		if !has || stateId.IsNull() || stateId.IsUnknown() {
			return current, false
		}
		return stateId, true
	})
}

// writeUserWafRuleset is the shared retrying write path for the ESA
// UserWafRuleset RPC POST calls. CreateUserWafRuleset has no ClientToken, so
// it uses the non-idempotent policy (no 5xx/transport retry, which the
// create-reconciliation path handles); Update/Delete are idempotent and use
// the standard write policy. Only the documented busy/throttling rejections
// are retried as extra codes (they are issued before execution): the ESA
// validation layer answers deterministic request errors with a generic 400
// InternalException, so InternalException must not be retried — an unlimited
// extra-code budget would burn the whole operation timeout on a rejected
// request and mask the original error (R-ERR-03), and on Create it would also
// defeat the non-idempotent policy. The HTTP round trip carries ctx through
// RpcPostWithContext, so a cancelled operation aborts the request in flight.
func writeUserWafRuleset(ctx context.Context, client *tfclient.AliyunClient, action string, query, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	policy := helper.DefaultWritePolicy()
	if action == "CreateUserWafRuleset" {
		policy = helper.NonIdempotentWritePolicy()
	}
	policy = policy.WithExtraCodes("Site.ServiceBusy", "TooManyRequests")
	return helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", action, query, request)
	})
}

// userWafRulesetState maps the GetUserWafRuleset Ruleset object onto the
// resource model. Empty/absent optional strings become null to avoid drift
// against an unset plan. Description is read back only when the configuration
// manages it (prior non-null): an out-of-band change or a remote clear then
// surfaces as drift, while an unmanaged description — never configured, or
// imported — stays null so the remote value the configuration does not manage
// is preserved and never sent on an unrelated update. Rules and Shared keep
// the applied configuration value: Get answers Rules in a normalized,
// server-augmented form and was observed to return no Shared payload right
// after a write, so deriving state from the echo would either drift on every
// refresh or fail apply with an inconsistent result; Read still clears Rules
// when the server reports none (see rulesStateAfterRead).
func userWafRulesetState(object map[string]interface{}, instanceId string, prior *userWafRulesetResourceModel) userWafRulesetResourceModel {
	m := userWafRulesetResourceModel{
		Id:         types.StringValue(fmt.Sprintf("%s:%s", instanceId, numberToString(object["Id"]))),
		InstanceId: types.StringValue(instanceId),
		Phase:      nullableString(object["Phase"]),
		Name:       nullableString(object["Name"]),
		Expression: nullableString(object["Expression"]),
		Status:     nullableString(object["Status"]),
		RulesetId:  types.StringValue(numberToString(object["Id"])),
	}
	if v := object["Position"]; v != nil {
		if n, ok := toInt64(v); ok {
			m.Position = types.Int64Value(n)
		} else {
			m.Position = types.Int64Null()
		}
	} else {
		m.Position = types.Int64Null()
	}
	// Description follows the server only while the configuration manages it;
	// an unmanaged description stays null so a never-configured remote value
	// is not adopted and then cleared by the next apply. Rules and Shared keep
	// the applied value (see the function comment); Read additionally clears
	// Rules when the server reports no rules at all (rulesStateAfterRead).
	if prior != nil {
		m.Description = descriptionState(object["Description"], prior.Description)
	} else {
		m.Description = types.StringNull()
	}
	if prior != nil {
		// Unknown ids from a create plan are normalized to null first, so a
		// length mismatch (or a missing echo) still leaves a Set-able list.
		m.Rules = rulesWithServerRuleIds(object["Rules"], userWafRuleIdsForWire(passthroughRules(prior.Rules)))
		m.Shared = passthroughShared(prior.Shared)
		m.Timeouts = prior.Timeouts
	} else {
		m.Rules = types.ListNull(userWafRuleObjectType)
		m.Shared = types.ObjectNull(userWafSharedAttrTypes)
	}
	return m
}

// rulesStateAfterRead reconciles the rules attribute during a refresh: when the
// server reports no rules (nil/empty/"[]"), the state is reset to null so an
// out-of-band clear becomes visible as drift instead of staying masked by a
// stale value (R-FW-04). A non-empty payload keeps the configured value because
// Get answers a normalized, server-augmented form that cannot be compared with
// the configuration, but the server-assigned rule ids are backfilled into the
// kept value (rulesWithServerRuleIds) so subsequent updates address the same
// rules (F-13).
func rulesStateAfterRead(object map[string]interface{}, prior types.List) types.List {
	if emptyUserWafJSONField(object["Rules"]) {
		return types.ListNull(userWafRuleObjectType)
	}
	return rulesWithServerRuleIds(object["Rules"], passthroughRules(prior))
}

// mergeOptionalString adds a non-null, known string attribute to the request
// map under its API key. An unknown value is rejected: silently skipping it
// would leave the remote field untouched while the state records null — a
// silent no-op apply.
func mergeOptionalString(request *map[string]interface{}, key string, v types.String) error {
	if v.IsNull() {
		return nil
	}
	if v.IsUnknown() {
		return fmt.Errorf("%s is still unknown at apply time and cannot be sent to the API", key)
	}
	(*request)[key] = v.ValueString()
	return nil
}

// mergePartialString adds the attribute to the request map under its API key,
// distinguishing removal from never-configured. UpdateUserWafRuleset is a
// partial-update API (a key that is not sent keeps its remote value): an
// attribute removed from the configuration — null in the plan while the prior
// state still carries the configured value — is sent as an explicit empty
// string to clear the field remotely; an attribute null in both the plan and
// the prior state is skipped, so the remote value the configuration never
// managed is preserved (mirroring Create, which also skips null attributes).
func mergePartialString(request *map[string]interface{}, key string, plan, prior types.String) error {
	if !plan.IsNull() {
		return mergeOptionalString(request, key, plan)
	}
	if !prior.IsNull() && !prior.IsUnknown() {
		(*request)[key] = ""
	}
	return nil
}

// nullableString returns a String value for a present non-empty string and null
// otherwise, so optional fields that the API omits or returns empty do not drift
// against an unset plan.
func nullableString(v interface{}) types.String {
	if v == nil {
		return types.StringNull()
	}
	if s, ok := v.(string); ok && s != "" {
		return types.StringValue(s)
	}
	return types.StringNull()
}

// descriptionState keeps the description read-back consistent with the
// write path: when the configuration manages the attribute (prior non-null),
// the server value is adopted verbatim so out-of-band changes and remote
// clears surface as drift; when the attribute is unmanaged (null prior: never
// configured, or imported), it stays null so the remote value is preserved and
// mergePartial never sends the clearing empty string. A present empty string is
// kept as "" (not collapsed to null): the write path sends "" to clear the
// field and Get answers a present empty string for a cleared one, so folding
// "" back to null would make the read-back non-inverse to the write and fail
// apply with an inconsistent result (R-FW-04).
func descriptionState(remote interface{}, prior types.String) types.String {
	if prior.IsNull() || prior.IsUnknown() {
		return types.StringNull()
	}
	if s, ok := remote.(string); ok {
		return types.StringValue(s)
	}
	return types.StringNull()
}

// emptyUserWafJSONField reports whether a Get response carries no Rules or
// Shared payload. The API answers both as JSON strings; an absent or cleared
// field is nil, an empty string, "null", an empty array or an empty object.
func emptyUserWafJSONField(v interface{}) bool {
	s, ok := v.(string)
	if !ok {
		if v == nil {
			return true
		}
		s = fmt.Sprint(v)
	}
	switch strings.TrimSpace(s) {
	case "", "null", "[]", "{}":
		return true
	}
	return false
}

// passthroughRules keeps the configured rules blocks across write and refresh,
// because the Get API answers a normalized, server-augmented rules array
// (server-assigned rule ids/statuses, rewritten expressions) that cannot be
// compared with the configuration structurally. A null prior stays null.
func passthroughRules(prior types.List) types.List {
	if !prior.IsNull() && !prior.IsUnknown() {
		return prior
	}
	return types.ListNull(userWafRuleObjectType)
}

// passthroughShared keeps the configured shared block across write and
// refresh. The Get response was observed to carry no Shared payload right
// after a successful write (adopting it made apply fail with an inconsistent
// result), and the API normalizes the payload it does return, so the provider
// keeps the applied configuration instead of deriving state from the echo. A
// null prior stays null.
func passthroughShared(prior types.Object) types.Object {
	if !prior.IsNull() && !prior.IsUnknown() {
		return prior
	}
	return types.ObjectNull(userWafSharedAttrTypes)
}

// userWafRulesJSON encodes the configured rules blocks to the JSON array string
// the CreateUserWafRuleset/UpdateUserWafRuleset Rules parameter accepts. Null
// nested values are omitted, explicitly configured empty lists are kept, and a
// value that is still unknown at apply time fails instead of being silently
// dropped (which would clear or skip the field) — except the rule id, which is
// Optional+Computed and unknown exactly when it is unset (the service assigns
// one); it is omitted rather than failing the apply (F-13, see
// userWafRuleIdsForWire).
func userWafRulesJSON(v types.List) (string, error) {
	if v.IsNull() {
		return "", nil
	}
	if v.IsUnknown() {
		return "", fmt.Errorf("rules is still unknown at apply time and cannot be sent to the API")
	}
	v = userWafRuleIdsForWire(v)
	if unknown := userWafUnknownPaths(v, "rules"); len(unknown) > 0 {
		return "", fmt.Errorf("rules contains values that are still unknown at apply time (%s) and cannot be sent to the API", strings.Join(unknown, ", "))
	}
	return marshalUserWafJSON(fwValueToInterface(v, userWafRuleWireFields, false))
}

// userWafSharedJSON encodes the configured shared block to the JSON object
// string the Shared parameter accepts, with the same rules as userWafRulesJSON.
func userWafSharedJSON(v types.Object) (string, error) {
	if v.IsNull() {
		return "", nil
	}
	if v.IsUnknown() {
		return "", fmt.Errorf("shared is still unknown at apply time and cannot be sent to the API")
	}
	if unknown := userWafUnknownPaths(v, "shared"); len(unknown) > 0 {
		return "", fmt.Errorf("shared contains values that are still unknown at apply time (%s) and cannot be sent to the API", strings.Join(unknown, ", "))
	}
	return marshalUserWafJSON(fwValueToInterface(v, userWafSharedWireFields, false))
}

// marshalUserWafJSON renders the API payload without HTML escaping, so wirefilter
// expressions keep their original <, > and & characters instead of being
// rewritten into \u003c-style escapes (semantically equal JSON, but harder to
// correlate with the request the user configured).
func marshalUserWafJSON(v interface{}) (string, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

// userWafUnknownPaths walks a configured attribute value and returns the paths
// of the values that are still unknown at apply time. Blocks and nested blocks
// may carry unknown values from expressions; they must fail the apply instead
// of being dropped from the JSON payload.
func userWafUnknownPaths(value attr.Value, prefix string) []string {
	if value == nil {
		return nil
	}
	if value.IsUnknown() {
		return []string{prefix}
	}
	var paths []string
	switch v := value.(type) {
	case types.Object:
		if v.IsNull() {
			return nil
		}
		for key, child := range v.Attributes() {
			paths = append(paths, userWafUnknownPaths(child, prefix+"."+key)...)
		}
	case types.List:
		if v.IsNull() {
			return nil
		}
		for index, child := range v.Elements() {
			paths = append(paths, userWafUnknownPaths(child, fmt.Sprintf("%s.%d", prefix, index))...)
		}
	case types.Set:
		if v.IsNull() {
			return nil
		}
		for index, child := range v.Elements() {
			paths = append(paths, userWafUnknownPaths(child, fmt.Sprintf("%s.%d", prefix, index))...)
		}
	case types.Map:
		if v.IsNull() {
			return nil
		}
		for key, child := range v.Elements() {
			paths = append(paths, userWafUnknownPaths(child, prefix+"."+key)...)
		}
	}
	sort.Strings(paths)
	return paths
}

// userWafRuleWireFields maps the rules block attribute names to the
// WafRuleConfig JSON field names. It is consumed by fwValueToInterface (shared
// with the site-level error pages redirect rule) to build the API payload.
var userWafRuleWireFields = map[string]fwWireField{
	"id":               {Name: "Id"},
	"name":             {Name: "Name"},
	"status":           {Name: "Status"},
	"type":             {Name: "Type"},
	"action":           {Name: "Action"},
	"managed_group_id": {Name: "ManagedGroupId"},
	"managed_list":     {Name: "ManagedList"},
	"expression":       {Name: "Expression"},
	"sigchl":           {Name: "Sigchl"},
	"value":            {Name: "Value"},
	"notes":            {Name: "Notes"},
	"actions": {Name: "Actions", Fields: map[string]fwWireField{
		"response": {Name: "Response", Fields: map[string]fwWireField{
			"id":   {Name: "Id"},
			"code": {Name: "Code"},
		}},
		"bypass": {Name: "Bypass", Fields: map[string]fwWireField{
			"skip":          {Name: "Skip"},
			"tags":          {Name: "Tags"},
			"regular_types": {Name: "RegularTypes"},
			"regular_rules": {Name: "RegularRules"},
			"custom_rules":  {Name: "CustomRules"},
		}},
	}},
	"rate_limit": {Name: "RateLimit", Fields: map[string]fwWireField{
		"interval": {Name: "Interval"},
		"ttl":      {Name: "TTL"},
		"on_hit":   {Name: "OnHit"},
		"characteristics": {Name: "Characteristics", Fields: map[string]fwWireField{
			"logic": {Name: "Logic"},
			"criteria": {Name: "Criteria", Fields: map[string]fwWireField{
				"logic":      {Name: "Logic"},
				"match_type": {Name: "MatchType"},
				"criteria": {Name: "Criteria", Fields: map[string]fwWireField{
					"logic":      {Name: "Logic"},
					"match_type": {Name: "MatchType"},
					"criteria": {Name: "Criteria", Fields: map[string]fwWireField{
						"match_type": {Name: "MatchType"},
					}},
				}},
			}},
		}},
		"threshold": {Name: "Threshold", Fields: map[string]fwWireField{
			"request":                {Name: "Request"},
			"traffic":                {Name: "Traffic"},
			"managed_rules_blocked":  {Name: "ManagedRulesBlocked"},
			"distinct_managed_rules": {Name: "DistinctManagedRules"},
			"response_status": {Name: "ResponseStatus", Fields: map[string]fwWireField{
				"code":  {Name: "Code"},
				"count": {Name: "Count"},
				"ratio": {Name: "Ratio"},
			}},
		}},
	}},
	"timer": {Name: "Timer", Fields: map[string]fwWireField{
		"scopes": {Name: "Scopes"},
		"zone":   {Name: "Zone"},
		"periods": {Name: "Periods", Fields: map[string]fwWireField{
			"start": {Name: "Start"},
			"end":   {Name: "End"},
		}},
		"weekly_periods": {Name: "WeeklyPeriods", Fields: map[string]fwWireField{
			"days": {Name: "Days"},
			"daily_periods": {Name: "DailyPeriods", Fields: map[string]fwWireField{
				"start": {Name: "Start"},
				"end":   {Name: "End"},
			}},
		}},
	}},
	"app_sdk": {Name: "AppSdk", Fields: map[string]fwWireField{
		"feature_abnormal":   {Name: "FeatureAbnormal"},
		"custom_sign_status": {Name: "CustomSignStatus"},
		"custom_sign": {Name: "CustomSign", Fields: map[string]fwWireField{
			"key":   {Name: "Key"},
			"value": {Name: "Value"},
		}},
	}},
	"app_package": {Name: "AppPackage", Fields: map[string]fwWireField{
		"package_signs": {Name: "PackageSigns", Fields: map[string]fwWireField{
			"name": {Name: "Name"},
			"sign": {Name: "Sign"},
		}},
	}},
	"managed_rulesets": {Name: "ManagedRulesets", Fields: map[string]fwWireField{
		"attack_type":      {Name: "AttackType"},
		"number_total":     {Name: "NumberTotal"},
		"number_enabled":   {Name: "NumberEnabled"},
		"protection_level": {Name: "ProtectionLevel"},
		"action":           {Name: "Action"},
		"managed_rules": {Name: "ManagedRules", Fields: map[string]fwWireField{
			"id":     {Name: "Id"},
			"status": {Name: "Status"},
			"action": {Name: "Action"},
		}},
	}},
	"security_level": {Name: "SecurityLevel", Fields: map[string]fwWireField{
		"value": {Name: "Value"},
	}},
}

// userWafSharedWireFields maps the shared block attribute names to the
// WafBatchRuleShared JSON field names.
var userWafSharedWireFields = map[string]fwWireField{
	"target":        {Name: "Target"},
	"mode":          {Name: "Mode"},
	"cross_site_id": {Name: "CrossSiteId"},
	"name":          {Name: "Name"},
	"action":        {Name: "Action"},
	"expression":    {Name: "Expression"},
	"match": {Name: "Match", Fields: map[string]fwWireField{
		"logic":            {Name: "Logic"},
		"match_type":       {Name: "MatchType"},
		"match_operator":   {Name: "MatchOperator"},
		"match_value":      {Name: "MatchValue"},
		"negate":           {Name: "Negate"},
		"convert_to_lower": {Name: "ConvertToLower"},
		"criteria": {Name: "Criteria", Fields: map[string]fwWireField{
			"logic":            {Name: "Logic"},
			"match_type":       {Name: "MatchType"},
			"match_operator":   {Name: "MatchOperator"},
			"match_value":      {Name: "MatchValue"},
			"negate":           {Name: "Negate"},
			"convert_to_lower": {Name: "ConvertToLower"},
			"criteria": {Name: "Criteria", Fields: map[string]fwWireField{
				"logic":            {Name: "Logic"},
				"match_type":       {Name: "MatchType"},
				"match_operator":   {Name: "MatchOperator"},
				"match_value":      {Name: "MatchValue"},
				"negate":           {Name: "Negate"},
				"convert_to_lower": {Name: "ConvertToLower"},
				"criteria": {Name: "Criteria", Fields: map[string]fwWireField{
					"match_type":       {Name: "MatchType"},
					"match_operator":   {Name: "MatchOperator"},
					"match_value":      {Name: "MatchValue"},
					"negate":           {Name: "Negate"},
					"convert_to_lower": {Name: "ConvertToLower"},
				}},
			}},
		}},
	}},
	"actions": {Name: "Actions", Fields: map[string]fwWireField{
		"response": {Name: "Response", Fields: map[string]fwWireField{
			"id":   {Name: "Id"},
			"code": {Name: "Code"},
		}},
	}},
}

// The attribute type trees below mirror the block schema and the
// WafRuleConfig/WafBatchRuleShared structures; they are used to build the null
// values written to state for never-configured/imported blocks.
var (
	userWafRuleSecurityLevelAttrTypes = map[string]attr.Type{
		"value": types.StringType,
	}
	userWafRuleManagedRuleAttrTypes = map[string]attr.Type{
		"id":     types.Int64Type,
		"status": types.StringType,
		"action": types.StringType,
	}
	userWafRuleManagedRulesetsAttrTypes = map[string]attr.Type{
		"attack_type":      types.Int64Type,
		"number_total":     types.Int64Type,
		"number_enabled":   types.Int64Type,
		"protection_level": types.Int64Type,
		"action":           types.StringType,
		"managed_rules":    types.ListType{ElemType: types.ObjectType{AttrTypes: userWafRuleManagedRuleAttrTypes}},
	}
	userWafRuleAppPackageSignAttrTypes = map[string]attr.Type{
		"name": types.StringType,
		"sign": types.StringType,
	}
	userWafRuleAppPackageAttrTypes = map[string]attr.Type{
		"package_signs": types.ListType{ElemType: types.ObjectType{AttrTypes: userWafRuleAppPackageSignAttrTypes}},
	}
	userWafRuleCustomSignAttrTypes = map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	}
	userWafRuleAppSdkAttrTypes = map[string]attr.Type{
		"feature_abnormal":   types.ListType{ElemType: types.StringType},
		"custom_sign_status": types.StringType,
		"custom_sign":        types.ObjectType{AttrTypes: userWafRuleCustomSignAttrTypes},
	}
	userWafRulePeriodAttrTypes = map[string]attr.Type{
		"start": types.StringType,
		"end":   types.StringType,
	}
	userWafRuleDailyPeriodAttrTypes = map[string]attr.Type{
		"start": types.StringType,
		"end":   types.StringType,
	}
	userWafRuleWeeklyPeriodAttrTypes = map[string]attr.Type{
		"days":          types.StringType,
		"daily_periods": types.ListType{ElemType: types.ObjectType{AttrTypes: userWafRuleDailyPeriodAttrTypes}},
	}
	userWafRuleTimerAttrTypes = map[string]attr.Type{
		"scopes":         types.StringType,
		"zone":           types.Int64Type,
		"periods":        types.ListType{ElemType: types.ObjectType{AttrTypes: userWafRulePeriodAttrTypes}},
		"weekly_periods": types.ListType{ElemType: types.ObjectType{AttrTypes: userWafRuleWeeklyPeriodAttrTypes}},
	}
	userWafRuleResponseStatusAttrTypes = map[string]attr.Type{
		"code":  types.Int64Type,
		"count": types.Int64Type,
		"ratio": types.Int64Type,
	}
	userWafRuleThresholdAttrTypes = map[string]attr.Type{
		"request":                types.Int64Type,
		"traffic":                types.StringType,
		"managed_rules_blocked":  types.Int64Type,
		"distinct_managed_rules": types.Int64Type,
		"response_status":        types.ObjectType{AttrTypes: userWafRuleResponseStatusAttrTypes},
	}
	userWafRuleCriteriaLeafAttrTypes = map[string]attr.Type{
		"match_type": types.StringType,
	}
	userWafRuleCriteriaSecondAttrTypes = map[string]attr.Type{
		"logic":      types.StringType,
		"match_type": types.StringType,
		"criteria":   types.ListType{ElemType: types.ObjectType{AttrTypes: userWafRuleCriteriaLeafAttrTypes}},
	}
	userWafRuleCriteriaFirstAttrTypes = map[string]attr.Type{
		"logic":      types.StringType,
		"match_type": types.StringType,
		"criteria":   types.ListType{ElemType: types.ObjectType{AttrTypes: userWafRuleCriteriaSecondAttrTypes}},
	}
	userWafRuleCharacteristicsAttrTypes = map[string]attr.Type{
		"logic":    types.StringType,
		"criteria": types.ListType{ElemType: types.ObjectType{AttrTypes: userWafRuleCriteriaFirstAttrTypes}},
	}
	userWafRuleRateLimitAttrTypes = map[string]attr.Type{
		"characteristics": types.ObjectType{AttrTypes: userWafRuleCharacteristicsAttrTypes},
		"threshold":       types.ObjectType{AttrTypes: userWafRuleThresholdAttrTypes},
		"interval":        types.Int64Type,
		"ttl":             types.Int64Type,
		"on_hit":          types.BoolType,
	}
	userWafRuleResponseAttrTypes = map[string]attr.Type{
		"id":   types.Int64Type,
		"code": types.Int64Type,
	}
	userWafRuleBypassAttrTypes = map[string]attr.Type{
		"skip":          types.StringType,
		"tags":          types.ListType{ElemType: types.StringType},
		"regular_types": types.ListType{ElemType: types.StringType},
		"regular_rules": types.ListType{ElemType: types.Int64Type},
		"custom_rules":  types.ListType{ElemType: types.Int64Type},
	}
	userWafRuleActionsAttrTypes = map[string]attr.Type{
		"response": types.ObjectType{AttrTypes: userWafRuleResponseAttrTypes},
		"bypass":   types.ObjectType{AttrTypes: userWafRuleBypassAttrTypes},
	}
	userWafRuleAttrTypes = map[string]attr.Type{
		"id":               types.Int64Type,
		"name":             types.StringType,
		"status":           types.StringType,
		"type":             types.StringType,
		"action":           types.StringType,
		"actions":          types.ObjectType{AttrTypes: userWafRuleActionsAttrTypes},
		"managed_group_id": types.Int64Type,
		"rate_limit":       types.ObjectType{AttrTypes: userWafRuleRateLimitAttrTypes},
		"managed_list":     types.StringType,
		"timer":            types.ObjectType{AttrTypes: userWafRuleTimerAttrTypes},
		"sigchl":           types.ListType{ElemType: types.StringType},
		"app_sdk":          types.ObjectType{AttrTypes: userWafRuleAppSdkAttrTypes},
		"app_package":      types.ObjectType{AttrTypes: userWafRuleAppPackageAttrTypes},
		"expression":       types.StringType,
		"managed_rulesets": types.ListType{ElemType: types.ObjectType{AttrTypes: userWafRuleManagedRulesetsAttrTypes}},
		"value":            types.StringType,
		"notes":            types.StringType,
		"security_level":   types.ObjectType{AttrTypes: userWafRuleSecurityLevelAttrTypes},
	}
	userWafRuleObjectType = types.ObjectType{AttrTypes: userWafRuleAttrTypes}

	userWafSharedMatchLeafAttrTypes = map[string]attr.Type{
		"match_type":       types.StringType,
		"match_operator":   types.StringType,
		"match_value":      types.StringType,
		"negate":           types.BoolType,
		"convert_to_lower": types.BoolType,
	}
	userWafSharedMatchSecondAttrTypes = map[string]attr.Type{
		"logic":            types.StringType,
		"match_type":       types.StringType,
		"match_operator":   types.StringType,
		"match_value":      types.StringType,
		"negate":           types.BoolType,
		"convert_to_lower": types.BoolType,
		"criteria":         types.ListType{ElemType: types.ObjectType{AttrTypes: userWafSharedMatchLeafAttrTypes}},
	}
	userWafSharedMatchFirstAttrTypes = map[string]attr.Type{
		"logic":            types.StringType,
		"match_type":       types.StringType,
		"match_operator":   types.StringType,
		"match_value":      types.StringType,
		"negate":           types.BoolType,
		"convert_to_lower": types.BoolType,
		"criteria":         types.ListType{ElemType: types.ObjectType{AttrTypes: userWafSharedMatchSecondAttrTypes}},
	}
	userWafSharedMatchAttrTypes = map[string]attr.Type{
		"logic":            types.StringType,
		"match_type":       types.StringType,
		"match_operator":   types.StringType,
		"match_value":      types.StringType,
		"negate":           types.BoolType,
		"convert_to_lower": types.BoolType,
		"criteria":         types.ListType{ElemType: types.ObjectType{AttrTypes: userWafSharedMatchFirstAttrTypes}},
	}
	userWafSharedResponseAttrTypes = map[string]attr.Type{
		"id":   types.Int64Type,
		"code": types.Int64Type,
	}
	userWafSharedActionsAttrTypes = map[string]attr.Type{
		"response": types.ObjectType{AttrTypes: userWafSharedResponseAttrTypes},
	}
	userWafSharedAttrTypes = map[string]attr.Type{
		"target":        types.StringType,
		"mode":          types.StringType,
		"cross_site_id": types.Int64Type,
		"name":          types.StringType,
		"action":        types.StringType,
		"expression":    types.StringType,
		"match":         types.ObjectType{AttrTypes: userWafSharedMatchAttrTypes},
		"actions":       types.ObjectType{AttrTypes: userWafSharedActionsAttrTypes},
	}
)
