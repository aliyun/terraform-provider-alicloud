package cs

import (
	"context"
	"fmt"
	"regexp"
	"sort"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type csKubernetesAddonListResource struct {
	fwadapt.SDKv2ListResourceBase
}

var _ list.ListResource = (*csKubernetesAddonListResource)(nil)

func NewCSKubernetesAddonListResource() list.ListResource {
	r := &csKubernetesAddonListResource{}
	r.SetResource(ResourceCSKubernetesAddon())
	return r
}

func (r *csKubernetesAddonListResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "alicloud_cs_kubernetes_addon"
}

func (r *csKubernetesAddonListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = listschema.Schema{
		Attributes: map[string]listschema.Attribute{
			"cluster_id": listschema.StringAttribute{
				Required:    true,
				Description: "The ID of the ACK cluster.",
			},
			"name_regex": listschema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter installed addons by name.",
			},
		},
	}
}

type csKubernetesAddonListConfig struct {
	ClusterID types.String `tfsdk:"cluster_id"`
	NameRegex types.String `tfsdk:"name_regex"`
}

func (r *csKubernetesAddonListResource) List(ctx context.Context, req list.ListRequest, stream *list.ListResultsStream) {
	var config csKubernetesAddonListConfig
	if diags := req.Config.Get(ctx, &config); diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	var nameRegex *regexp.Regexp
	if value := config.NameRegex.ValueString(); value != "" {
		compiled, err := regexp.Compile(value)
		if err != nil {
			stream.Results = list.ListResultsStreamDiagnostics(diag.Diagnostics{
				diag.NewErrorDiagnostic("Invalid name_regex", err.Error()),
			})
			return
		}
		nameRegex = compiled
	}

	clusterID := config.ClusterID.ValueString()
	client, err := r.Meta().NewRoaCsClient()
	if err != nil {
		stream.Results = list.ListResultsStreamDiagnostics(diag.Diagnostics{
			diag.NewErrorDiagnostic("Initializing CS client", err.Error()),
		})
		return
	}
	csClient := CsClient{client}
	addons, err := csClient.ListCsKubernetesAddonInstances(clusterID)
	if err != nil {
		stream.Results = list.ListResultsStreamDiagnostics(diag.Diagnostics{
			diag.NewErrorDiagnostic("Listing installed ACK addons", err.Error()),
		})
		return
	}

	names := make([]string, 0, len(addons))
	for name := range addons {
		if nameRegex == nil || nameRegex.MatchString(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	if req.Limit > 0 && int64(len(names)) > req.Limit {
		names = names[:req.Limit]
	}
	if len(names) == 0 {
		stream.Results = list.NoListResults
		return
	}

	stream.Results = func(push func(list.ListResult) bool) {
		for _, name := range names {
			result := req.NewListResult(ctx)
			result.DisplayName = name

			rd := r.ResourceData()
			rd.SetId(fmt.Sprintf("%s:%s", clusterID, name))
			identity, err := rd.Identity()
			if err != nil {
				result.Diagnostics.AddError("Retrieving identity data", err.Error())
				if !push(result) {
					return
				}
				continue
			}
			if err := identity.Set("cluster_id", clusterID); err != nil {
				result.Diagnostics.AddError("Setting identity data", err.Error())
				if !push(result) {
					return
				}
				continue
			}
			if err := identity.Set("name", name); err != nil {
				result.Diagnostics.AddError("Setting identity data", err.Error())
				if !push(result) {
					return
				}
				continue
			}
			identityValue, err := rd.TfTypeIdentityState()
			if err != nil {
				result.Diagnostics.AddError("Converting identity data", err.Error())
				if !push(result) {
					return
				}
				continue
			}
			result.Diagnostics.Append(result.Identity.Set(ctx, *identityValue)...)
			if result.Diagnostics.HasError() {
				if !push(result) {
					return
				}
				continue
			}

			if req.IncludeResource {
				if err := resourceCSKubernetesAddonRead(rd, r.Meta()); err != nil {
					result.Diagnostics.AddError("Reading ACK addon", err.Error())
					if !push(result) {
						return
					}
					continue
				}
				if rd.Id() == "" {
					continue
				}
				stateValue, err := rd.TfTypeResourceState()
				if err != nil {
					result.Diagnostics.AddError("Converting resource state", err.Error())
					if !push(result) {
						return
					}
					continue
				}
				result.Diagnostics.Append(result.Resource.Set(ctx, *stateValue)...)
			}

			if !push(result) {
				return
			}
		}
	}
}
