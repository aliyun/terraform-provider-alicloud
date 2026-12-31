package ram

import (
	"context"
	"fmt"
	"regexp"
	"sort"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const mfaDevicesTypeName = "alicloud_ram_mfa_devices"

var (
	_ datasource.DataSource              = &mfaDevicesDataSource{}
	_ datasource.DataSourceWithConfigure = &mfaDevicesDataSource{}
)

func NewMfaDevicesDataSource() datasource.DataSource {
	return &mfaDevicesDataSource{}
}

type mfaDevicesDataSource struct {
	fwadapt.DataSourceBase
}

type mfaDevicesDataSourceModel struct {
	Id         types.String               `tfsdk:"id"`
	Timeouts   timeouts.Value             `tfsdk:"timeouts"`
	NameRegex  types.String               `tfsdk:"name_regex"`
	Ids        types.List                 `tfsdk:"ids"`
	MfaDevices []mfaDeviceDataSourceModel `tfsdk:"mfa_devices"`
}

type mfaDeviceDataSourceModel struct {
	SerialNumber         types.String `tfsdk:"serial_number"`
	VirtualMFADeviceName types.String `tfsdk:"virtual_mfa_device_name"`
	ActivateDate         types.String `tfsdk:"activate_date"`
}

var mfaDeviceObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"serial_number":           types.StringType,
	"virtual_mfa_device_name": types.StringType,
	"activate_date":           types.StringType,
}}

// mfaDevicesNameRegexValidator rejects a `name_regex` that cannot compile, so
// the mismatch surfaces at plan time instead of during the read.
type mfaDevicesNameRegexValidator struct{}

func (v mfaDevicesNameRegexValidator) Description(context.Context) string {
	return "The value must be a valid regular expression."
}

func (v mfaDevicesNameRegexValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v mfaDevicesNameRegexValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := regexp.Compile(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Name Regex", err.Error())
	}
}

func (d *mfaDevicesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = mfaDevicesTypeName
}

func (d *mfaDevicesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of RAM virtual MFA devices. The list API does not return the device name, so " +
			"`virtual_mfa_device_name` is derived from the serial number and `name_regex` matches that derived name.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, a hash of the matched device serial numbers.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by the MFA device name. The name is derived from the serial number. The filter is applied on the provider side after the list is read.",
				Validators: []validator.String{
					mfaDevicesNameRegexValidator{},
				},
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of MFA device serial numbers to filter results. When configured, the list is used as the serial number filter even when it is empty: an explicitly empty list matches no devices and stays empty in state, and configured values, order, and unmatched entries are preserved in state. When omitted, every matching MFA device is returned and this attribute lists the matched serial numbers.",
			},
			"mfa_devices": schema.ListAttribute{
				Computed:    true,
				ElementType: mfaDeviceObjectType,
				Description: "A list of MFA devices that match the configured filters, sorted by serial number.",
			},
		},
	}
}

func (d *mfaDevicesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model mfaDevicesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if v := model.NameRegex.ValueString(); !model.NameRegex.IsNull() && !model.NameRegex.IsUnknown() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", mfaDevicesTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	idsConfigured := !model.Ids.IsNull() && !model.Ids.IsUnknown()
	ids := make([]string, 0)
	if idsConfigured {
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	idSet := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}

	readTimeout, timeoutDiagnostics := model.Timeouts.Read(ctx, mfaDeviceReadTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	devices, err := listVirtualMFADevices(readCtx, d.Meta())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", mfaDevicesTypeName, mfaDeviceListAction),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, mfaDevicesTypeName, mfaDeviceListAction, err).Error(),
		)
		return
	}

	matched := make([]mfaDeviceDataSourceModel, 0, len(devices))
	for _, device := range devices {
		serialNumber := mfaDeviceStringField(device, mfaDeviceSerialNumberField)
		if serialNumber == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling %s", mfaDevicesTypeName, mfaDeviceListAction),
				fmt.Sprintf("The %s response contains a virtual MFA device entry without a usable %s", mfaDeviceListAction, mfaDeviceSerialNumberField),
			)
			return
		}
		name := mfaDeviceName(serialNumber)
		if idsConfigured {
			if _, ok := idSet[serialNumber]; !ok {
				continue
			}
		}
		if nameRegex != nil && !nameRegex.MatchString(name) {
			continue
		}
		matched = append(matched, mfaDeviceDataSourceModel{
			SerialNumber:         types.StringValue(serialNumber),
			VirtualMFADeviceName: types.StringValue(name),
			ActivateDate:         mfaDeviceString(device, mfaDeviceActivateDateField),
		})
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].SerialNumber.ValueString() < matched[j].SerialNumber.ValueString()
	})

	matchedIds := make([]string, 0, len(matched))
	for _, device := range matched {
		matchedIds = append(matchedIds, device.SerialNumber.ValueString())
	}
	idsList, diags := types.ListValueFrom(ctx, types.StringType, matchedIds)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(matchedIds))
	if !idsConfigured {
		model.Ids = idsList
	}
	model.MfaDevices = matched
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
