package ecs

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type keyPairListResource struct {
	fwadapt.SDKv2ListResourceBase
}

var _ list.ListResource = (*keyPairListResource)(nil)

func NewKeyPairListResource() list.ListResource {
	listResource := &keyPairListResource{}
	listResource.SetResource(resourceAliCloudEcsKeyPair())
	return listResource
}

func (r *keyPairListResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "alicloud_ecs_key_pair"
}

func (r *keyPairListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = listschema.Schema{
		Attributes: map[string]listschema.Attribute{
			"name_regex": listschema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter key pairs by name.",
			},
			"resource_group_id": listschema.StringAttribute{
				Optional:    true,
				Description: "The ID of the resource group the key pairs belong to.",
			},
		},
	}
}

func (r *keyPairListResource) List(ctx context.Context, req list.ListRequest, stream *list.ListResultsStream) {
	var config keyPairListConfig
	if diags := req.Config.Get(ctx, &config); diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	client := r.Meta()
	objects, diags := describeKeyPairsForList(ctx, client, config, req.Limit)
	if diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}
	if len(objects) == 0 {
		stream.Results = list.NoListResults
		return
	}

	stream.Results = func(push func(list.ListResult) bool) {
		for _, object := range objects {
			name := fmt.Sprint(object["KeyPairName"])
			result := req.NewListResult(ctx)
			result.DisplayName = name

			rd := r.ResourceData()
			rd.SetId(name)

			identity, err := rd.Identity()
			if err != nil {
				result.Diagnostics.AddError("Retrieving identity data", err.Error())
				if !push(result) {
					return
				}
				continue
			}
			if err := identity.Set("key_pair_name", name); err != nil {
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

			if req.IncludeResource {
				setKeyPairListAttributes(rd, object)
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

type keyPairListConfig struct {
	NameRegex       types.String `tfsdk:"name_regex"`
	ResourceGroupID types.String `tfsdk:"resource_group_id"`
}

func describeKeyPairsForList(ctx context.Context, client *connectivity.AliyunClient, config keyPairListConfig, limit int64) ([]map[string]interface{}, diag.Diagnostics) {
	var nameRegex *regexp.Regexp
	if regex := config.NameRegex.ValueString(); regex != "" {
		compiled, err := regexp.Compile(regex)
		if err != nil {
			return nil, diag.Diagnostics{
				diag.NewErrorDiagnostic("Invalid name_regex", fmt.Sprintf("name_regex is not a valid regular expression: %s", err)),
			}
		}
		nameRegex = compiled
	}

	request := map[string]interface{}{
		"RegionId":   client.RegionId,
		"PageSize":   helper.PageSizeLarge,
		"PageNumber": 1,
	}
	if resourceGroupID := config.ResourceGroupID.ValueString(); resourceGroupID != "" {
		request["ResourceGroupId"] = resourceGroupID
	}

	var objects []map[string]interface{}
	for {
		if err := ctx.Err(); err != nil {
			return nil, diag.Diagnostics{
				diag.NewErrorDiagnostic("Listing ECS key pairs canceled", err.Error()),
			}
		}

		response, err := helper.RetryWithPolicy(ctx, 5*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("Ecs", "2014-05-26", "DescribeKeyPairs", nil, request, false)
		})
		logs.AddDebug("DescribeKeyPairs", response, request)
		if err != nil {
			return nil, diag.Diagnostics{
				diag.NewErrorDiagnostic("Listing ECS key pairs", err.Error()),
			}
		}

		raw, err := jsonpath.Get("$.KeyPairs.KeyPair", response)
		if err != nil {
			return nil, diag.Diagnostics{
				diag.NewErrorDiagnostic("Listing ECS key pairs", fmt.Sprintf("reading $.KeyPairs.KeyPair: %s", err)),
			}
		}
		page, _ := raw.([]interface{})

		for _, v := range page {
			object, ok := v.(map[string]interface{})
			if !ok {
				continue
			}
			if nameRegex != nil && !nameRegex.MatchString(fmt.Sprint(object["KeyPairName"])) {
				continue
			}
			objects = append(objects, object)
			if limit > 0 && int64(len(objects)) >= limit {
				return objects, nil
			}
		}

		if len(page) < request["PageSize"].(int) {
			return objects, nil
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
}

func setKeyPairListAttributes(d *schema.ResourceData, object map[string]interface{}) {
	if v := object["KeyPairFingerPrint"]; v != nil {
		d.Set("finger_print", v)
	}
	if v := object["CreationTime"]; v != nil {
		d.Set("create_time", v)
	}
	if v := object["ResourceGroupId"]; v != nil {
		d.Set("resource_group_id", v)
	}
	if v := object["KeyPairName"]; v != nil {
		d.Set("key_pair_name", v)
		d.Set("key_name", v)
	}
	tagsMaps, _ := jsonpath.Get("$.Tags.Tag", object)
	d.Set("tags", tags.TagsToMap(tagsMaps))
}
