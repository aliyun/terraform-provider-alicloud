package mscopensubscription

import (
	"context"
	"fmt"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	actionschema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// contactVerificationMessageAction is the framework Action form of
// alicloud_msc_sub_contact_verification_message: it sends the mobile/email
// verification message of a Message Center contact on explicit invoke only.
// Actions are imperative operations (Terraform >= 1.14) and manage no state, so
// unlike the deprecated data source the message is never sent during
// `terraform plan`; use data.alicloud_msc_sub_contacts to poll the resulting
// verification status.

var _ action.Action = &contactVerificationMessageAction{}

// NewContactVerificationMessageAction returns the
// alicloud_msc_sub_contact_verification_message action.
func NewContactVerificationMessageAction() action.Action {
	return &contactVerificationMessageAction{}
}

type contactVerificationMessageAction struct {
	fwadapt.ActionBase
}

type contactVerificationMessageConfigModel struct {
	ContactId types.String `tfsdk:"contact_id"`
	Type      types.Int64  `tfsdk:"type"`
}

func (a *contactVerificationMessageAction) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = "alicloud_msc_sub_contact_verification_message"
}

func (a *contactVerificationMessageAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = actionschema.Schema{
		Description: "Sends the verification message of a Message Center contact.",
		Attributes: map[string]actionschema.Attribute{
			"contact_id": actionschema.StringAttribute{
				Required:    true,
				Description: "The ID of the contact that receives the verification message.",
			},
			"type": actionschema.Int64Attribute{
				Required:    true,
				Description: "The channel of the verification message. Valid values: `1` (mobile) and `2` (email).",
				Validators: []validator.Int64{
					int64validator.OneOf(1, 2),
				},
			},
		},
	}
}

func (a *contactVerificationMessageAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config contactVerificationMessageConfigModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.ContactId.IsNull() || config.ContactId.IsUnknown() {
		resp.Diagnostics.AddError(
			"Missing contact_id",
			"The alicloud_msc_sub_contact_verification_message action requires a known contact_id.",
		)
		return
	}
	if config.Type.IsNull() || config.Type.IsUnknown() {
		resp.Diagnostics.AddError(
			"Missing type",
			"The alicloud_msc_sub_contact_verification_message action requires a known type.",
		)
		return
	}

	client := a.Meta()
	if client == nil {
		resp.Diagnostics.AddError(
			"Provider Meta Not Injected",
			"The alicloud_msc_sub_contact_verification_message action ended Configure without the provider meta. Please report this issue to the provider developers.",
		)
		return
	}

	channel := "email"
	if config.Type.ValueInt64() == 1 {
		channel = "mobile"
	}

	if resp.SendProgress != nil {
		resp.SendProgress(action.InvokeProgressEvent{
			Message: fmt.Sprintf("Sending the %s verification message to contact %s", channel, config.ContactId.ValueString()),
		})
	}

	response, err := NewService(client).SendContactVerificationMessage(ctx, config.ContactId.ValueString(), int(config.Type.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error invoking %s: calling SendVerificationMessage", "alicloud_msc_sub_contact_verification_message"),
			err.Error(),
		)
		return
	}

	if resp.SendProgress != nil {
		resp.SendProgress(action.InvokeProgressEvent{
			Message: fmt.Sprintf("Verification message requested with RequestId %v", response["RequestId"]),
		})
	}
}
