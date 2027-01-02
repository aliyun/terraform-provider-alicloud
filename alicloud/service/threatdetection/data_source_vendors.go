package threatdetection

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	threatDetectionVendorsDataSourceTypeName = "alicloud_threat_detection_vendors"
	threatDetectionVendorsDataSourceTimeout  = 5 * time.Minute
)

var (
	_ datasource.DataSource = &vendorsDataSource{}
)

func NewVendorsDataSource() datasource.DataSource {
	return &vendorsDataSource{}
}

type vendorsDataSource struct {
	fwadapt.DataSourceBase
}

type vendorsDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	Ids        types.List   `tfsdk:"ids"`
	NameRegex  types.String `tfsdk:"name_regex"`
	VendorType types.String `tfsdk:"vendor_type"`
	RoleFor    types.Int64  `tfsdk:"role_for"`
	Names      types.List   `tfsdk:"names"`
	Vendors    types.List   `tfsdk:"vendors"`
}

type vendorSummaryModel struct {
	VendorId   types.String `tfsdk:"vendor_id"`
	VendorName types.String `tfsdk:"vendor_name"`
	VendorType types.String `tfsdk:"vendor_type"`
	CreateTime types.Int64  `tfsdk:"create_time"`
	UpdateTime types.Int64  `tfsdk:"update_time"`
}

func vendorSummaryObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"vendor_id":   types.StringType,
		"vendor_name": types.StringType,
		"vendor_type": types.StringType,
		"create_time": types.Int64Type,
		"update_time": types.Int64Type,
	}}
}

// vendorsDataSourceRoleFor converts the Optional role_for into a request pointer
// and omits the zero value, which the cloud-siem API rejects.
func vendorsDataSourceRoleFor(model vendorsDataSourceModel) *int64 {
	if model.RoleFor.IsNull() || model.RoleFor.IsUnknown() {
		return nil
	}
	value := model.RoleFor.ValueInt64()
	if value == 0 {
		return nil
	}
	return &value
}

func (d *vendorsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = threatDetectionVendorsDataSourceTypeName
}

func (d *vendorsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a collection of Threat Analysis (cloud-siem) Vendors.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the matched vendor IDs so that it stays stable across refreshes.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of vendor IDs to filter results. An explicitly empty list applies no ID restriction. When omitted, every matching vendor is returned and this attribute lists the matched vendor IDs.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by vendor name. The filter is applied on the provider side after all pages are read.",
			},
			"vendor_type": schema.StringAttribute{
				Optional:    true,
				Description: "The vendor type to filter results. Valid values: `preset` and `custom`.",
				Validators: []validator.String{
					stringvalidator.OneOf("preset", "custom"),
				},
			},
			"role_for": schema.Int64Attribute{
				Optional:    true,
				Description: "The user ID the administrator switches to when the vendor list is read. Use the member account's Alibaba Cloud account UID from the Threat Analysis multi-account management member list. A non-zero member user ID is forwarded to the API; `0` means the administrator's own view and is not sent.",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of vendor names that match the configured filters.",
			},
			"vendors": schema.ListAttribute{
				Computed:    true,
				ElementType: vendorSummaryObjectType(),
				Description: "A list of vendors that match the configured filters, sorted by vendor ID.",
			},
		},
	}
}

func (d *vendorsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model vendorsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if !model.NameRegex.IsNull() && !model.NameRegex.IsUnknown() && model.NameRegex.ValueString() != "" {
		compiled, err := regexp.Compile(model.NameRegex.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", threatDetectionVendorsDataSourceTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	idSet := make(map[string]struct{})
	idsConfigured := !model.Ids.IsNull() && !model.Ids.IsUnknown()
	if idsConfigured {
		var ids []string
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, id := range ids {
			idSet[id] = struct{}{}
		}
	}
	vendorType := ""
	if !model.VendorType.IsNull() && !model.VendorType.IsUnknown() {
		vendorType = model.VendorType.ValueString()
	}

	vendors, err := listThreatDetectionVendors(ctx, d.Meta(), threatDetectionVendorBaseRequest(d.Meta(), vendorsDataSourceRoleFor(model)), threatDetectionVendorsDataSourceTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListVendors", threatDetectionVendorsDataSourceTypeName),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, threatDetectionVendorsDataSourceTypeName, "ListVendors", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	matched := make([]map[string]interface{}, 0, len(vendors))
	for _, vendor := range vendors {
		id := threatDetectionVendorString(vendor["VendorId"])
		if len(idSet) > 0 {
			if _, ok := idSet[id]; !ok {
				continue
			}
		}
		if vendorType != "" && threatDetectionVendorString(vendor["VendorType"]) != vendorType {
			continue
		}
		if nameRegex != nil && !nameRegex.MatchString(threatDetectionVendorString(vendor["VendorName"])) {
			continue
		}
		matched = append(matched, vendor)
	}
	sortThreatDetectionVendors(matched)

	matchedIds := make([]string, 0, len(matched))
	matchedNames := make([]string, 0, len(matched))
	items := make([]vendorSummaryModel, 0, len(matched))
	for _, vendor := range matched {
		id := threatDetectionVendorString(vendor["VendorId"])
		matchedIds = append(matchedIds, id)
		matchedNames = append(matchedNames, threatDetectionVendorString(vendor["VendorName"]))
		items = append(items, vendorSummaryModel{
			VendorId:   types.StringValue(id),
			VendorName: types.StringValue(threatDetectionVendorString(vendor["VendorName"])),
			VendorType: types.StringValue(threatDetectionVendorString(vendor["VendorType"])),
			CreateTime: types.Int64Value(threatDetectionVendorInt64(vendor["CreateTime"])),
			UpdateTime: types.Int64Value(threatDetectionVendorInt64(vendor["UpdateTime"])),
		})
	}

	namesList, diags := types.ListValueFrom(ctx, types.StringType, matchedNames)
	resp.Diagnostics.Append(diags...)
	vendorsList, diags := types.ListValueFrom(ctx, vendorSummaryObjectType(), items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(matchedIds))
	if !idsConfigured {
		// ids is Optional+Computed: when omitted the provider fills it with the
		// matched IDs, while a configured value must be echoed back unchanged so
		// Terraform does not report an inconsistent result when a configured ID
		// no longer exists.
		idsList, diags := types.ListValueFrom(ctx, types.StringType, matchedIds)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		model.Ids = idsList
	}
	model.Names = namesList
	model.Vendors = vendorsList
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// sortThreatDetectionVendors sorts vendors by VendorId so list output is stable
// across pagination and API ordering changes. It is private to the data source.
func sortThreatDetectionVendors(vendors []map[string]interface{}) {
	sort.SliceStable(vendors, func(i, j int) bool {
		return threatDetectionVendorString(vendors[i]["VendorId"]) < threatDetectionVendorString(vendors[j]["VendorId"])
	})
}
