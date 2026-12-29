package adb

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/action"
	actionschema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dbClusterLakeVersionSslCertificateRenewAction is a terraform-plugin-framework
// Action (alicloud_adb_db_cluster_lake_version_ssl_certificate_renew) that
// renews the SSL certificate of an AnalyticDB for MySQL Lake version cluster.
// Actions are imperative operations invoked from configuration (Terraform >=
// 1.14) and do not manage state: every invocation sends ModifyDBClusterSSL with
// SSLEnabled=Update, so the certificate can be renewed repeatedly. Renewal
// deliberately does not live on the cluster resource: a converged resource
// attribute would only trigger one renewal per state transition, while
// toggling the enable_ssl boolean is reserved for enabling/disabling SSL.

var _ action.Action = &dbClusterLakeVersionSslCertificateRenewAction{}

// NewDbClusterLakeVersionSslCertificateRenewAction returns the alicloud_adb_db_cluster_lake_version_ssl_certificate_renew action.
func NewDbClusterLakeVersionSslCertificateRenewAction() action.Action {
	return &dbClusterLakeVersionSslCertificateRenewAction{}
}

type dbClusterLakeVersionSslCertificateRenewAction struct {
	fwadapt.ActionBase
}

type dbClusterLakeVersionSslCertificateRenewConfigModel struct {
	DbClusterId types.String `tfsdk:"db_cluster_id"`
}

func (a *dbClusterLakeVersionSslCertificateRenewAction) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = "alicloud_adb_db_cluster_lake_version_ssl_certificate_renew"
}

func (a *dbClusterLakeVersionSslCertificateRenewAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = actionschema.Schema{
		Description: "Renews the SSL certificate of an AnalyticDB for MySQL Lake version (ADB Lake) cluster.",
		Attributes: map[string]actionschema.Attribute{
			"db_cluster_id": actionschema.StringAttribute{
				Required:    true,
				Description: "The ID of the cluster whose SSL certificate is renewed.",
			},
		},
	}
}

func (a *dbClusterLakeVersionSslCertificateRenewAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config dbClusterLakeVersionSslCertificateRenewConfigModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dbClusterId := config.DbClusterId.ValueString()

	client := a.Meta()
	if client == nil {
		resp.Diagnostics.AddError(
			"Provider Meta Not Injected",
			"The alicloud_adb_db_cluster_lake_version_ssl_certificate_renew action ended Configure without the provider meta. Please report this issue to the provider developers.",
		)
		return
	}

	if resp.SendProgress != nil {
		resp.SendProgress(action.InvokeProgressEvent{
			Message: fmt.Sprintf("Renewing the SSL certificate of ADB Lake cluster %s", dbClusterId),
		})
	}

	const actionName = "ModifyDBClusterSSL"

	request := map[string]interface{}{
		"DBClusterId": dbClusterId,
		"SSLEnabled":  "Update",
	}
	// ctxErr guard: never send the ModifyDBClusterSSL write on a context
	// that is already cancelled or expired.
	response, err := helper.RetryWithPolicy(ctx, 1*time.Minute, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return client.RpcPost("adb", "2021-12-01", actionName, nil, request, false)
	})
	logs.AddDebug(actionName, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error invoking %s: calling %s", "alicloud_adb_db_cluster_lake_version_ssl_certificate_renew", actionName),
			err.Error(),
		)
		return
	}

	if resp.SendProgress != nil {
		resp.SendProgress(action.InvokeProgressEvent{
			Message: fmt.Sprintf("Certificate renewal requested for cluster %s with RequestId %v", dbClusterId, response["RequestId"]),
		})
	}
}
