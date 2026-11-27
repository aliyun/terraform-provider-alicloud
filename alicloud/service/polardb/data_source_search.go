// Package polardb. This file implements the framework-native
// alicloud_polardb_search data source: a read-only view of the PolarDB Search
// engine attached to one cluster, sourced from the eight read APIs of the
// CloudSpec Search model (polardb 2017-08-01) — the AutoETL status and link
// list, the whitelist, the global security IP group relations, the upload
// access status, the dictionary file list, the plugin list and the Search
// version. Scalar response values are exposed as strings exactly as the API
// returns them; only the AutoETL link total is a number. A cluster reported
// gone by the status query fails the read; a section whose query answers a
// not-found error stays null, and every other error fails the read, so the
// Private-API failures reach the user verbatim.
package polardb

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource = &searchDataSource{}
)

func NewSearchDataSource() datasource.DataSource {
	return &searchDataSource{}
}

type searchDataSource struct {
	fwadapt.DataSourceBase
}

var (
	searchWhitelistGroupAttrTypes = map[string]attr.Type{
		"group_name":       types.StringType,
		"group_tag":        types.StringType,
		"security_ip_list": types.StringType,
	}
	searchGlobalSecurityIPGroupRelationAttrTypes = map[string]attr.Type{
		"g_ip_list":                types.StringType,
		"global_security_group_id": types.StringType,
		"region_id":                types.StringType,
		"net_type":                 types.StringType,
		"global_ig_name":           types.StringType,
	}
	searchAutoETLLinkAttrTypes = map[string]attr.Type{
		"sync_id":            types.StringType,
		"name":               types.StringType,
		"status":             types.StringType,
		"type":               types.StringType,
		"flink_sql":          types.StringType,
		"source_tables":      types.StringType,
		"sink_tables":        types.StringType,
		"external_instances": types.StringType,
		"gdn_cluster":        types.StringType,
		"multi_instance":     types.StringType,
		"create_time":        types.StringType,
		"update_time":        types.StringType,
		"message":            types.StringType,
		"sync_definition":    types.StringType,
	}
	searchPluginAttrTypes = map[string]attr.Type{
		"plugin_name":        types.StringType,
		"display_name":       types.StringType,
		"description":        types.StringType,
		"status":             types.StringType,
		"source_type":        types.StringType,
		"can_upload_package": types.StringType,
	}
	searchDictionaryFileAttrTypes = map[string]attr.Type{
		"file_name":    types.StringType,
		"file_id":      types.StringType,
		"category":     types.StringType,
		"object_key":   types.StringType,
		"size":         types.StringType,
		"status":       types.StringType,
		"gmt_created":  types.StringType,
		"gmt_modified": types.StringType,
	}
)

type searchWhitelistGroup struct {
	GroupName      types.String `tfsdk:"group_name"`
	GroupTag       types.String `tfsdk:"group_tag"`
	SecurityIPList types.String `tfsdk:"security_ip_list"`
}

type searchGlobalSecurityIPGroupRelation struct {
	GIpList               types.String `tfsdk:"g_ip_list"`
	GlobalSecurityGroupId types.String `tfsdk:"global_security_group_id"`
	RegionId              types.String `tfsdk:"region_id"`
	NetType               types.String `tfsdk:"net_type"`
	GlobalIgName          types.String `tfsdk:"global_ig_name"`
}

type searchAutoETLLink struct {
	SyncId            types.String `tfsdk:"sync_id"`
	Name              types.String `tfsdk:"name"`
	Status            types.String `tfsdk:"status"`
	Type              types.String `tfsdk:"type"`
	FlinkSQL          types.String `tfsdk:"flink_sql"`
	SourceTables      types.String `tfsdk:"source_tables"`
	SinkTables        types.String `tfsdk:"sink_tables"`
	ExternalInstances types.String `tfsdk:"external_instances"`
	GdnCluster        types.String `tfsdk:"gdn_cluster"`
	MultiInstance     types.String `tfsdk:"multi_instance"`
	CreateTime        types.String `tfsdk:"create_time"`
	UpdateTime        types.String `tfsdk:"update_time"`
	Message           types.String `tfsdk:"message"`
	SyncDefinition    types.String `tfsdk:"sync_definition"`
}

type searchPlugin struct {
	PluginName       types.String `tfsdk:"plugin_name"`
	DisplayName      types.String `tfsdk:"display_name"`
	Description      types.String `tfsdk:"description"`
	Status           types.String `tfsdk:"status"`
	SourceType       types.String `tfsdk:"source_type"`
	CanUploadPackage types.String `tfsdk:"can_upload_package"`
}

type searchDictionaryFile struct {
	FileName    types.String `tfsdk:"file_name"`
	FileId      types.String `tfsdk:"file_id"`
	Category    types.String `tfsdk:"category"`
	ObjectKey   types.String `tfsdk:"object_key"`
	Size        types.String `tfsdk:"size"`
	Status      types.String `tfsdk:"status"`
	GmtCreated  types.String `tfsdk:"gmt_created"`
	GmtModified types.String `tfsdk:"gmt_modified"`
}

type searchDataSourceModel struct {
	Id                 types.String `tfsdk:"id"`
	RegionId           types.String `tfsdk:"region_id"`
	DBClusterId        types.String `tfsdk:"db_cluster_id"`
	DbName             types.String `tfsdk:"db_name"`
	Type               types.String `tfsdk:"type"`
	Status             types.String `tfsdk:"status"`
	WhiteListType      types.String `tfsdk:"white_list_type"`
	PluginName         types.String `tfsdk:"plugin_name"`
	DictionaryCategory types.String `tfsdk:"dictionary_category"`
	FileNames          types.String `tfsdk:"file_names"`
	PageNumber         types.Int64  `tfsdk:"page_number"`
	PageSize           types.Int64  `tfsdk:"page_size"`

	// AutoETL status (DescribeSearchAutoETLStatus)
	Enabled        types.String `tfsdk:"enabled"`
	EnabledAt      types.String `tfsdk:"enabled_at"`
	CurrentCluster types.String `tfsdk:"current_cluster"`
	SearchCluster  types.String `tfsdk:"search_cluster"`
	FlinkCluster   types.String `tfsdk:"flink_cluster"`
	Gdn            types.String `tfsdk:"gdn"`
	LinkSummary    types.String `tfsdk:"link_summary"`

	// AutoETL links (DescribeSearchAutoETLLinks)
	TotalCount   types.Int64 `tfsdk:"total_count"`
	AutoETLLinks types.List  `tfsdk:"auto_etl_links"`

	// Whitelist (DescribeSearchAccessWhiteList)
	DbSearchClusterId  types.String `tfsdk:"db_search_cluster_id"`
	Locked             types.String `tfsdk:"locked"`
	GroupItems         types.List   `tfsdk:"group_items"`
	SecurityGroupNames types.List   `tfsdk:"security_group_names"`

	// Global security IP group relations (DescribeSearchGlobalSecurityIPGroupRelation)
	GlobalSecurityIPGroupRelations types.List `tfsdk:"global_security_ip_group_relations"`

	// Upload access status (DescribeSearchUploadAccessStatus)
	UploadEnabled        types.String `tfsdk:"upload_enabled"`
	UploadType           types.String `tfsdk:"upload_type"`
	Bucket               types.String `tfsdk:"bucket"`
	Prefix               types.String `tfsdk:"prefix"`
	OssRegion            types.String `tfsdk:"oss_region"`
	HasScope             types.String `tfsdk:"has_scope"`
	Scope                types.String `tfsdk:"scope"`
	ScopeLabel           types.String `tfsdk:"scope_label"`
	ScopeDisplayName     types.String `tfsdk:"scope_display_name"`
	ScopeDescription     types.String `tfsdk:"scope_description"`
	PluginScope          types.String `tfsdk:"plugin_scope"`
	ResourceType         types.String `tfsdk:"resource_type"`
	ResourceUploadPrefix types.String `tfsdk:"resource_upload_prefix"`
	MaxEnabledFiles      types.String `tfsdk:"max_enabled_files"`
	AuthorizedUserIds    types.String `tfsdk:"authorized_user_ids"`

	// Dictionary files (DescribeSearchDictionaryFileList)
	DictionaryFiles types.List `tfsdk:"dictionary_files"`

	// Plugins (DescribeSearchPluginList)
	Plugins types.List `tfsdk:"plugins"`

	// Search version (DescribeSearchVersion)
	Engine                types.String `tfsdk:"engine"`
	DBVersion             types.String `tfsdk:"db_version"`
	DBMinorVersion        types.String `tfsdk:"db_minor_version"`
	DBRevisionVersion     types.String `tfsdk:"db_revision_version"`
	DBVersionStatus       types.String `tfsdk:"db_version_status"`
	DBVersionType         types.String `tfsdk:"db_version_type"`
	DBLatestVersion       types.String `tfsdk:"db_latest_version"`
	DBLatestStableVersion types.String `tfsdk:"db_latest_stable_version"`
	IsLatestVersion       types.String `tfsdk:"is_latest_version"`
}

func (d *searchDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = searchTypeName
}

func (d *searchDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the PolarDB Search engine information attached to a cluster: the AutoETL status and links, the access whitelist, the global security IP group relations, the upload access status, the dictionary files, the plugins and the Search version.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, set to the cluster ID the Search engine is keyed on.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The region of the cluster.",
			},
			"db_cluster_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the PolarDB cluster the Search engine belongs to.",
			},
			"db_name": schema.StringAttribute{
				Optional:    true,
				Description: "The database the AutoETL status and link list are filtered to. It is sent to DescribeSearchAutoETLStatus and DescribeSearchAutoETLLinks when set.",
			},
			"type": schema.StringAttribute{
				Optional:    true,
				Description: "The AutoETL link type filter sent to the status and link queries.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "The AutoETL link status filter sent to DescribeSearchAutoETLLinks.",
			},
			"white_list_type": schema.StringAttribute{
				Optional:    true,
				Description: "The whitelist type filter sent to DescribeSearchAccessWhiteList.",
			},
			"plugin_name": schema.StringAttribute{
				Optional:    true,
				Description: "The plugin filter sent to DescribeSearchDictionaryFileList.",
			},
			"dictionary_category": schema.StringAttribute{
				Optional:    true,
				Description: "The dictionary category filter sent to DescribeSearchDictionaryFileList.",
			},
			"file_names": schema.StringAttribute{
				Optional:    true,
				Description: "The file name filter sent to DescribeSearchDictionaryFileList.",
			},
			"page_number": schema.Int64Attribute{
				Optional:    true,
				Description: "The page number of the DescribeSearchAutoETLLinks result.",
			},
			"page_size": schema.Int64Attribute{
				Optional:    true,
				Description: "The page size of the DescribeSearchAutoETLLinks result.",
			},
			"enabled": schema.StringAttribute{
				Computed:    true,
				Description: "Whether the AutoETL of the database is enabled.",
			},
			"enabled_at": schema.StringAttribute{
				Computed:    true,
				Description: "The time the AutoETL was enabled.",
			},
			"current_cluster": schema.StringAttribute{
				Computed:    true,
				Description: "The current PolarDB cluster information reported by the AutoETL status.",
			},
			"search_cluster": schema.StringAttribute{
				Computed:    true,
				Description: "The associated PolarSearch node information reported by the AutoETL status.",
			},
			"flink_cluster": schema.StringAttribute{
				Computed:    true,
				Description: "The Flink deployment information reported by the AutoETL status.",
			},
			"gdn": schema.StringAttribute{
				Computed:    true,
				Description: "The GDN information reported by the AutoETL status.",
			},
			"link_summary": schema.StringAttribute{
				Computed:    true,
				Description: "The AutoETL link summary reported by the status query.",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The total number of AutoETL links matching the filters.",
			},
			"auto_etl_links": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"sync_id":            schema.StringAttribute{Computed: true, Description: "The ID of the AutoETL link."},
						"name":               schema.StringAttribute{Computed: true, Description: "The name of the AutoETL link."},
						"status":             schema.StringAttribute{Computed: true, Description: "The status of the AutoETL link."},
						"type":               schema.StringAttribute{Computed: true, Description: "The type of the AutoETL link."},
						"flink_sql":          schema.StringAttribute{Computed: true, Description: "The Flink SQL of the AutoETL link."},
						"source_tables":      schema.StringAttribute{Computed: true, Description: "The source tables of the AutoETL link, as returned."},
						"sink_tables":        schema.StringAttribute{Computed: true, Description: "The sink tables of the AutoETL link, as returned."},
						"external_instances": schema.StringAttribute{Computed: true, Description: "The external instances of the AutoETL link, as returned."},
						"gdn_cluster":        schema.StringAttribute{Computed: true, Description: "The GDN cluster of the AutoETL link."},
						"multi_instance":     schema.StringAttribute{Computed: true, Description: "Whether the AutoETL link spans multiple instances."},
						"create_time":        schema.StringAttribute{Computed: true, Description: "The creation time of the AutoETL link."},
						"update_time":        schema.StringAttribute{Computed: true, Description: "The last update time of the AutoETL link."},
						"message":            schema.StringAttribute{Computed: true, Description: "The message of the AutoETL link."},
						"sync_definition":    schema.StringAttribute{Computed: true, Description: "The sync definition of the AutoETL link, as returned."},
					},
				},
				Description: "The AutoETL links returned by DescribeSearchAutoETLLinks.",
			},
			"db_search_cluster_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the Search cluster serving the whitelist.",
			},
			"locked": schema.StringAttribute{
				Computed:    true,
				Description: "Whether the whitelist is locked.",
			},
			"group_items": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"group_name":       schema.StringAttribute{Computed: true, Description: "The name of the whitelist group."},
						"group_tag":        schema.StringAttribute{Computed: true, Description: "The tag of the whitelist group."},
						"security_ip_list": schema.StringAttribute{Computed: true, Description: "The IP list of the whitelist group."},
					},
				},
				Description: "The whitelist groups returned by DescribeSearchAccessWhiteList.",
			},
			"security_group_names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The names of the security groups bound to the Search cluster.",
			},
			"global_security_ip_group_relations": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"g_ip_list":                schema.StringAttribute{Computed: true, Description: "The IP list of the global security IP group."},
						"global_security_group_id": schema.StringAttribute{Computed: true, Description: "The ID of the global security IP group."},
						"region_id":                schema.StringAttribute{Computed: true, Description: "The region of the global security IP group."},
						"net_type":                 schema.StringAttribute{Computed: true, Description: "The network type of the relation."},
						"global_ig_name":           schema.StringAttribute{Computed: true, Description: "The name of the global security IP group."},
					},
				},
				Description: "The global security IP group relations returned by DescribeSearchGlobalSecurityIPGroupRelation.",
			},
			"upload_enabled": schema.StringAttribute{
				Computed:    true,
				Description: "Whether data upload to the Search engine is enabled.",
			},
			"upload_type": schema.StringAttribute{
				Computed:    true,
				Description: "The upload type reported by the upload access status.",
			},
			"bucket": schema.StringAttribute{
				Computed:    true,
				Description: "The upload bucket reported by the upload access status.",
			},
			"prefix": schema.StringAttribute{
				Computed:    true,
				Description: "The upload prefix reported by the upload access status.",
			},
			"oss_region": schema.StringAttribute{
				Computed:    true,
				Description: "The region of the upload bucket.",
			},
			"has_scope": schema.StringAttribute{
				Computed:    true,
				Description: "Whether a scope is attached to the upload access.",
			},
			"scope": schema.StringAttribute{
				Computed:    true,
				Description: "The scope reported by the upload access status.",
			},
			"scope_label": schema.StringAttribute{
				Computed:    true,
				Description: "The label of the upload scope.",
			},
			"scope_display_name": schema.StringAttribute{
				Computed:    true,
				Description: "The display name of the upload scope.",
			},
			"scope_description": schema.StringAttribute{
				Computed:    true,
				Description: "The description of the upload scope.",
			},
			"plugin_scope": schema.StringAttribute{
				Computed:    true,
				Description: "The plugin scope reported by the upload access status.",
			},
			"resource_type": schema.StringAttribute{
				Computed:    true,
				Description: "The resource type reported by the upload access status.",
			},
			"resource_upload_prefix": schema.StringAttribute{
				Computed:    true,
				Description: "The resource upload prefix reported by the upload access status.",
			},
			"max_enabled_files": schema.StringAttribute{
				Computed:    true,
				Description: "The maximum number of enabled files reported by the upload access status.",
			},
			"authorized_user_ids": schema.StringAttribute{
				Computed:    true,
				Description: "The authorized user IDs reported by the upload access status, as returned.",
			},
			"dictionary_files": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"file_name":    schema.StringAttribute{Computed: true, Description: "The name of the dictionary file."},
						"file_id":      schema.StringAttribute{Computed: true, Description: "The ID of the dictionary file."},
						"category":     schema.StringAttribute{Computed: true, Description: "The category of the dictionary file."},
						"object_key":   schema.StringAttribute{Computed: true, Description: "The object key of the dictionary file."},
						"size":         schema.StringAttribute{Computed: true, Description: "The size of the dictionary file."},
						"status":       schema.StringAttribute{Computed: true, Description: "The status of the dictionary file."},
						"gmt_created":  schema.StringAttribute{Computed: true, Description: "The creation time of the dictionary file."},
						"gmt_modified": schema.StringAttribute{Computed: true, Description: "The last modification time of the dictionary file."},
					},
				},
				Description: "The dictionary files returned by DescribeSearchDictionaryFileList.",
			},
			"plugins": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"plugin_name":        schema.StringAttribute{Computed: true, Description: "The name of the Search plugin."},
						"display_name":       schema.StringAttribute{Computed: true, Description: "The display name of the Search plugin."},
						"description":        schema.StringAttribute{Computed: true, Description: "The description of the Search plugin."},
						"status":             schema.StringAttribute{Computed: true, Description: "The status of the Search plugin."},
						"source_type":        schema.StringAttribute{Computed: true, Description: "The source type of the Search plugin."},
						"can_upload_package": schema.StringAttribute{Computed: true, Description: "Whether the Search plugin accepts uploaded packages."},
					},
				},
				Description: "The plugins returned by DescribeSearchPluginList.",
			},
			"engine": schema.StringAttribute{
				Computed:    true,
				Description: "The engine of the Search version.",
			},
			"db_version": schema.StringAttribute{
				Computed:    true,
				Description: "The version of the Search engine.",
			},
			"db_minor_version": schema.StringAttribute{
				Computed:    true,
				Description: "The minor version of the Search engine.",
			},
			"db_revision_version": schema.StringAttribute{
				Computed:    true,
				Description: "The revision version of the Search engine.",
			},
			"db_version_status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the Search engine version.",
			},
			"db_version_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the Search engine version.",
			},
			"db_latest_version": schema.StringAttribute{
				Computed:    true,
				Description: "The latest version of the Search engine.",
			},
			"db_latest_stable_version": schema.StringAttribute{
				Computed:    true,
				Description: "The latest stable version of the Search engine.",
			},
			"is_latest_version": schema.StringAttribute{
				Computed:    true,
				Description: "Whether the current Search engine version is the latest.",
			},
		},
	}
}

func (d *searchDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config searchDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dbClusterId := config.DBClusterId.ValueString()
	if dbClusterId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s data source: missing cluster", searchTypeName),
			"db_cluster_id is required to query the Search engine of a cluster.",
		)
		return
	}
	client := d.Meta()
	state := config

	// AutoETL status: DescribeSearchAutoETLStatus. The data source is keyed on
	// the cluster, so the status query doubles as the target lookup: a cluster
	// reported gone fails the read instead of returning an all-null result with
	// a filled id, the same target-missing semantics a by-ID data source
	// reports. The auxiliary sections below keep the null-on-not-found
	// contract, because a missing section means the feature is absent, not
	// that the cluster is.
	statusData, err := searchAutoETLStatus(ctx, client, dbClusterId, config.DbName.ValueString(), config.Type.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s data source: calling DescribeSearchAutoETLStatus", searchTypeName),
			errs.WrapErrorf(err, "Reading %s data source: calling DescribeSearchAutoETLStatus for cluster %s", searchTypeName, dbClusterId).Error(),
		)
		return
	}
	state.fillAutoETLStatus(statusData)

	// AutoETL links: DescribeSearchAutoETLLinks.
	linksQuery := map[string]interface{}{"DBClusterId": dbClusterId}
	if config.DbName.ValueString() != "" {
		linksQuery["DbName"] = config.DbName.ValueString()
	}
	if config.Type.ValueString() != "" {
		linksQuery["Type"] = config.Type.ValueString()
	}
	if config.Status.ValueString() != "" {
		linksQuery["Status"] = config.Status.ValueString()
	}
	if !config.PageNumber.IsNull() {
		linksQuery["PageNumber"] = config.PageNumber.ValueInt64()
	}
	if !config.PageSize.IsNull() {
		linksQuery["PageSize"] = config.PageSize.ValueInt64()
	}
	linksResponse, err := searchRpcGet(ctx, client, "DescribeSearchAutoETLLinks", linksQuery, searchStatusQueryBudget)
	if err != nil {
		if !searchNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: calling DescribeSearchAutoETLLinks", searchTypeName),
				errs.WrapErrorf(err, "Reading %s data source: calling DescribeSearchAutoETLLinks for cluster %s", searchTypeName, dbClusterId).Error(),
			)
			return
		}
	} else {
		linksData, dataErr := searchData("DescribeSearchAutoETLLinks", linksResponse)
		if dataErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: reading the DescribeSearchAutoETLLinks response", searchTypeName),
				dataErr.Error(),
			)
			return
		}
		state.fillAutoETLLinks(ctx, linksData, &resp.Diagnostics)
	}

	// Whitelist: DescribeSearchAccessWhiteList.
	whitelistQuery := map[string]interface{}{"DBClusterId": dbClusterId}
	if config.WhiteListType.ValueString() != "" {
		whitelistQuery["WhiteListType"] = config.WhiteListType.ValueString()
	}
	whitelistResponse, err := searchRpcGet(ctx, client, "DescribeSearchAccessWhiteList", whitelistQuery, searchStatusQueryBudget)
	if err != nil {
		if !searchNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: calling DescribeSearchAccessWhiteList", searchTypeName),
				errs.WrapErrorf(err, "Reading %s data source: calling DescribeSearchAccessWhiteList for cluster %s", searchTypeName, dbClusterId).Error(),
			)
			return
		}
	} else {
		whitelistData, dataErr := searchData("DescribeSearchAccessWhiteList", whitelistResponse)
		if dataErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: reading the DescribeSearchAccessWhiteList response", searchTypeName),
				dataErr.Error(),
			)
			return
		}
		state.fillWhitelist(ctx, whitelistData, &resp.Diagnostics)
	}

	// Global security IP group relations: DescribeSearchGlobalSecurityIPGroupRelation.
	relationResponse, err := searchRpcGet(ctx, client, "DescribeSearchGlobalSecurityIPGroupRelation", map[string]interface{}{"DBClusterId": dbClusterId}, searchStatusQueryBudget)
	if err != nil {
		if !searchNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: calling DescribeSearchGlobalSecurityIPGroupRelation", searchTypeName),
				errs.WrapErrorf(err, "Reading %s data source: calling DescribeSearchGlobalSecurityIPGroupRelation for cluster %s", searchTypeName, dbClusterId).Error(),
			)
			return
		}
	} else {
		relationData, dataErr := searchData("DescribeSearchGlobalSecurityIPGroupRelation", relationResponse)
		if dataErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: reading the DescribeSearchGlobalSecurityIPGroupRelation response", searchTypeName),
				dataErr.Error(),
			)
			return
		}
		state.fillGlobalSecurityIPGroupRelations(ctx, relationData, &resp.Diagnostics)
	}

	// Upload access: DescribeSearchUploadAccessStatus.
	uploadResponse, err := searchRpcGet(ctx, client, "DescribeSearchUploadAccessStatus", map[string]interface{}{"DBClusterId": dbClusterId}, searchStatusQueryBudget)
	if err != nil {
		if !searchNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: calling DescribeSearchUploadAccessStatus", searchTypeName),
				errs.WrapErrorf(err, "Reading %s data source: calling DescribeSearchUploadAccessStatus for cluster %s", searchTypeName, dbClusterId).Error(),
			)
			return
		}
	} else {
		uploadData, dataErr := searchData("DescribeSearchUploadAccessStatus", uploadResponse)
		if dataErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: reading the DescribeSearchUploadAccessStatus response", searchTypeName),
				dataErr.Error(),
			)
			return
		}
		state.fillUploadAccess(uploadData)
	}

	// Dictionary files: DescribeSearchDictionaryFileList.
	dictionaryQuery := map[string]interface{}{"DBClusterId": dbClusterId}
	if config.PluginName.ValueString() != "" {
		dictionaryQuery["PluginName"] = config.PluginName.ValueString()
	}
	if config.DictionaryCategory.ValueString() != "" {
		dictionaryQuery["DictionaryCategory"] = config.DictionaryCategory.ValueString()
	}
	if config.FileNames.ValueString() != "" {
		dictionaryQuery["FileNames"] = config.FileNames.ValueString()
	}
	dictionaryResponse, err := searchRpcGet(ctx, client, "DescribeSearchDictionaryFileList", dictionaryQuery, searchStatusQueryBudget)
	if err != nil {
		if !searchNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: calling DescribeSearchDictionaryFileList", searchTypeName),
				errs.WrapErrorf(err, "Reading %s data source: calling DescribeSearchDictionaryFileList for cluster %s", searchTypeName, dbClusterId).Error(),
			)
			return
		}
	} else {
		dictionaryData, dataErr := searchData("DescribeSearchDictionaryFileList", dictionaryResponse)
		if dataErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: reading the DescribeSearchDictionaryFileList response", searchTypeName),
				dataErr.Error(),
			)
			return
		}
		state.fillDictionaryFiles(ctx, dictionaryData, &resp.Diagnostics)
	}

	// Plugins: DescribeSearchPluginList.
	pluginResponse, err := searchRpcGet(ctx, client, "DescribeSearchPluginList", map[string]interface{}{"DBClusterId": dbClusterId}, searchStatusQueryBudget)
	if err != nil {
		if !searchNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: calling DescribeSearchPluginList", searchTypeName),
				errs.WrapErrorf(err, "Reading %s data source: calling DescribeSearchPluginList for cluster %s", searchTypeName, dbClusterId).Error(),
			)
			return
		}
	} else {
		pluginData, dataErr := searchData("DescribeSearchPluginList", pluginResponse)
		if dataErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: reading the DescribeSearchPluginList response", searchTypeName),
				dataErr.Error(),
			)
			return
		}
		state.fillPlugins(ctx, pluginData, &resp.Diagnostics)
	}

	// Search version: DescribeSearchVersion.
	versionResponse, err := searchRpcGet(ctx, client, "DescribeSearchVersion", map[string]interface{}{"DBClusterId": dbClusterId}, searchStatusQueryBudget)
	if err != nil {
		if !searchNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: calling DescribeSearchVersion", searchTypeName),
				errs.WrapErrorf(err, "Reading %s data source: calling DescribeSearchVersion for cluster %s", searchTypeName, dbClusterId).Error(),
			)
			return
		}
	} else {
		versionData, dataErr := searchData("DescribeSearchVersion", versionResponse)
		if dataErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s data source: reading the DescribeSearchVersion response", searchTypeName),
				dataErr.Error(),
			)
			return
		}
		state.fillVersion(versionData)
	}

	state.Id = types.StringValue(dbClusterId)
	state.RegionId = types.StringValue(client.RegionId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// fillAutoETLStatus copies the DescribeSearchAutoETLStatus data onto the model.
func (s *searchDataSourceModel) fillAutoETLStatus(data map[string]interface{}) {
	s.Enabled = searchFieldString(data, "enabled")
	s.EnabledAt = searchFieldString(data, "enabledAt")
	s.CurrentCluster = searchFieldString(data, "currentCluster")
	s.SearchCluster = searchFieldString(data, "searchCluster")
	s.FlinkCluster = searchFieldString(data, "flinkCluster")
	s.Gdn = searchFieldString(data, "gdn")
	s.LinkSummary = searchFieldString(data, "linkSummary")
}

// fillAutoETLLinks copies the DescribeSearchAutoETLLinks data onto the model.
func (s *searchDataSourceModel) fillAutoETLLinks(ctx context.Context, data map[string]interface{}, diagnostics *diag.Diagnostics) {
	s.TotalCount = searchFieldInt64(data, "totalCount")
	links := make([]searchAutoETLLink, 0)
	for _, item := range searchObjectSlice(data, "links") {
		links = append(links, searchAutoETLLink{
			SyncId:            searchFieldString(item, "syncId"),
			Name:              searchFieldString(item, "name"),
			Status:            searchFieldString(item, "status"),
			Type:              searchFieldString(item, "type"),
			FlinkSQL:          searchFieldString(item, "flinkSQL"),
			SourceTables:      searchFieldString(item, "sourceTables"),
			SinkTables:        searchFieldString(item, "sinkTables"),
			ExternalInstances: searchFieldString(item, "externalInstances"),
			GdnCluster:        searchFieldString(item, "gdnCluster"),
			MultiInstance:     searchFieldString(item, "multiInstance"),
			CreateTime:        searchFieldString(item, "createTime"),
			UpdateTime:        searchFieldString(item, "updateTime"),
			Message:           searchFieldString(item, "message"),
			SyncDefinition:    searchFieldString(item, "syncDefinition"),
		})
	}
	list, listDiagnostics := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: searchAutoETLLinkAttrTypes}, links)
	diagnostics.Append(listDiagnostics...)
	s.AutoETLLinks = list
}

// fillWhitelist copies the DescribeSearchAccessWhiteList data onto the model.
func (s *searchDataSourceModel) fillWhitelist(ctx context.Context, data map[string]interface{}, diagnostics *diag.Diagnostics) {
	s.DbSearchClusterId = searchFieldString(data, "dbSearchClusterId")
	s.Locked = searchFieldString(data, "locked")
	groups := make([]searchWhitelistGroup, 0)
	for _, item := range searchObjectSlice(data, "groupItems") {
		groups = append(groups, searchWhitelistGroup{
			GroupName:      searchFieldString(item, "groupName"),
			GroupTag:       searchFieldString(item, "groupTag"),
			SecurityIPList: searchFieldString(item, "securityIPList"),
		})
	}
	list, listDiagnostics := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: searchWhitelistGroupAttrTypes}, groups)
	diagnostics.Append(listDiagnostics...)
	s.GroupItems = list

	names := make([]string, 0)
	for _, item := range searchObjectSlice(data, "securityGroupRel") {
		if name := searchFieldString(item, "securityGroupName"); !name.IsNull() {
			names = append(names, name.ValueString())
		}
	}
	namesList, namesDiagnostics := types.ListValueFrom(ctx, types.StringType, names)
	diagnostics.Append(namesDiagnostics...)
	s.SecurityGroupNames = namesList
}

// fillGlobalSecurityIPGroupRelations copies the
// DescribeSearchGlobalSecurityIPGroupRelation data onto the model.
func (s *searchDataSourceModel) fillGlobalSecurityIPGroupRelations(ctx context.Context, data map[string]interface{}, diagnostics *diag.Diagnostics) {
	relations := make([]searchGlobalSecurityIPGroupRelation, 0)
	for _, item := range searchObjectSlice(data, "globalSecurityIPGroupRel") {
		relations = append(relations, searchGlobalSecurityIPGroupRelation{
			GIpList:               searchFieldString(item, "gIpList"),
			GlobalSecurityGroupId: searchFieldString(item, "globalSecurityGroupId"),
			RegionId:              searchFieldString(item, "regionId"),
			NetType:               searchFieldString(item, "netType"),
			GlobalIgName:          searchFieldString(item, "globalIgName"),
		})
	}
	list, listDiagnostics := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: searchGlobalSecurityIPGroupRelationAttrTypes}, relations)
	diagnostics.Append(listDiagnostics...)
	s.GlobalSecurityIPGroupRelations = list
}

// fillUploadAccess copies the DescribeSearchUploadAccessStatus data onto the
// model.
func (s *searchDataSourceModel) fillUploadAccess(data map[string]interface{}) {
	s.UploadEnabled = searchFieldString(data, "uploadEnabled")
	s.UploadType = searchFieldString(data, "uploadType")
	s.Bucket = searchFieldString(data, "bucket")
	s.Prefix = searchFieldString(data, "prefix")
	s.OssRegion = searchFieldString(data, "ossRegion")
	s.HasScope = searchFieldString(data, "hasScope")
	s.Scope = searchFieldString(data, "scope")
	s.ScopeLabel = searchFieldString(data, "scopeLabel")
	s.ScopeDisplayName = searchFieldString(data, "scopeDisplayName")
	s.ScopeDescription = searchFieldString(data, "scopeDescription")
	s.PluginScope = searchFieldString(data, "pluginScope")
	s.ResourceType = searchFieldString(data, "resourceType")
	s.ResourceUploadPrefix = searchFieldString(data, "resourceUploadPrefix")
	s.MaxEnabledFiles = searchFieldString(data, "maxEnabledFiles")
	s.AuthorizedUserIds = searchFieldString(data, "authorizedUserIds")
}

// fillDictionaryFiles copies the DescribeSearchDictionaryFileList data onto
// the model.
func (s *searchDataSourceModel) fillDictionaryFiles(ctx context.Context, data map[string]interface{}, diagnostics *diag.Diagnostics) {
	files := make([]searchDictionaryFile, 0)
	for _, item := range searchObjectSlice(data, "files") {
		files = append(files, searchDictionaryFile{
			FileName:    searchFieldString(item, "fileName"),
			FileId:      searchFieldString(item, "fileId"),
			Category:    searchFieldString(item, "category"),
			ObjectKey:   searchFieldString(item, "objectKey"),
			Size:        searchFieldString(item, "size"),
			Status:      searchFieldString(item, "status"),
			GmtCreated:  searchFieldString(item, "gmtCreated"),
			GmtModified: searchFieldString(item, "gmtModified"),
		})
	}
	list, listDiagnostics := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: searchDictionaryFileAttrTypes}, files)
	diagnostics.Append(listDiagnostics...)
	s.DictionaryFiles = list
}

// fillPlugins copies the DescribeSearchPluginList data onto the model.
func (s *searchDataSourceModel) fillPlugins(ctx context.Context, data map[string]interface{}, diagnostics *diag.Diagnostics) {
	plugins := make([]searchPlugin, 0)
	for _, item := range searchObjectSlice(data, "plugins") {
		plugins = append(plugins, searchPlugin{
			PluginName:       searchFieldString(item, "pluginName"),
			DisplayName:      searchFieldString(item, "displayName"),
			Description:      searchFieldString(item, "description"),
			Status:           searchFieldString(item, "status"),
			SourceType:       searchFieldString(item, "sourceType"),
			CanUploadPackage: searchFieldString(item, "canUploadPackage"),
		})
	}
	list, listDiagnostics := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: searchPluginAttrTypes}, plugins)
	diagnostics.Append(listDiagnostics...)
	s.Plugins = list
}

// fillVersion copies the DescribeSearchVersion data onto the model.
func (s *searchDataSourceModel) fillVersion(data map[string]interface{}) {
	s.Engine = searchFieldString(data, "engine")
	s.DBVersion = searchFieldString(data, "dbVersion")
	s.DBMinorVersion = searchFieldString(data, "dbMinorVersion")
	s.DBRevisionVersion = searchFieldString(data, "dbRevisionVersion")
	s.DBVersionStatus = searchFieldString(data, "dbVersionStatus")
	s.DBVersionType = searchFieldString(data, "dbVersionType")
	s.DBLatestVersion = searchFieldString(data, "dbLatestVersion")
	s.DBLatestStableVersion = searchFieldString(data, "dbLatestStableVersion")
	s.IsLatestVersion = searchFieldString(data, "isLatestVersion")
}

// searchFieldString reads one response value as a string attribute: scalars
// are stringified, and composite values are kept as their JSON encoding so no
// field is silently dropped; a missing key stays null.
func searchFieldString(data map[string]interface{}, key string) types.String {
	value, ok := data[key]
	if !ok || value == nil {
		return types.StringNull()
	}
	switch typed := value.(type) {
	case string:
		return types.StringValue(typed)
	case []interface{}, map[string]interface{}:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return types.StringValue(fmt.Sprint(typed))
		}
		return types.StringValue(string(encoded))
	default:
		return types.StringValue(fmt.Sprint(typed))
	}
}

// searchFieldInt64 reads one response value as an int64 attribute; a missing
// or non-numeric value stays null.
func searchFieldInt64(data map[string]interface{}, key string) types.Int64 {
	value, ok := data[key]
	if !ok || value == nil {
		return types.Int64Null()
	}
	switch typed := value.(type) {
	case float64:
		return types.Int64Value(int64(typed))
	case int64:
		return types.Int64Value(typed)
	default:
		return types.Int64Null()
	}
}

// searchObjectSlice reads one response value as the list of objects the Search
// list APIs return; a missing or differently shaped value reads as empty.
func searchObjectSlice(data map[string]interface{}, key string) []map[string]interface{} {
	raw, ok := data[key].([]interface{})
	if !ok {
		return nil
	}
	items := make([]map[string]interface{}, 0, len(raw))
	for _, item := range raw {
		if object, isObject := item.(map[string]interface{}); isObject {
			items = append(items, object)
		}
	}
	return items
}
