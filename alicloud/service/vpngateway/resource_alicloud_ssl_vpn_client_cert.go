package vpngateway

import (
	"regexp"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
)

// sslVpnClientCertNameRegexp matches the prefixes forbidden by the
// CreateSslVpnClientCert/ModifySslVpnClientCert Name contract:
// "长度为1～100个字符,不能以 http:// 或 https:// 开头".
var sslVpnClientCertNameRegexp = regexp.MustCompile(`(^http://.*)|(^https://.*)`)

func resourceAliyunSslVpnClientCert() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliyunSslVpnClientCertCreate,
		Read:   resourceAliyunSslVpnClientCertRead,
		Update: resourceAliyunSslVpnClientCertUpdate,
		Delete: resourceAliyunSslVpnClientCertDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Schema: map[string]*schema.Schema{
			"ssl_vpn_server_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"ssl_vpn_client_cert_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"name"},
				ValidateFunc: validation.All(
					validators.StringLenBetweenRune(1, 100),
					validation.StringDoesNotMatch(sslVpnClientCertNameRegexp, "It must be `1` to `100` characters in length and cannot start with `http://` or `https://`."),
				),
			},
			"name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ValidateFunc: validation.All(
					validators.StringLenBetweenRune(1, 100),
					validation.StringDoesNotMatch(sslVpnClientCertNameRegexp, "It must be `1` to `100` characters in length and cannot start with `http://` or `https://`."),
				),
				Deprecated: "Field 'name' has been deprecated since provider version 2.9.0. New field 'ssl_vpn_client_cert_name' instead.",
			},

			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ca_cert": {
				Type:      schema.TypeString,
				Computed:  true,
				Sensitive: true,
			},
			"client_cert": {
				Type:      schema.TypeString,
				Computed:  true,
				Sensitive: true,
			},
			"client_key": {
				Type:      schema.TypeString,
				Computed:  true,
				Sensitive: true,
			},
			"client_config": {
				Type:      schema.TypeString,
				Computed:  true,
				Sensitive: true,
			},
		},
	}
}

func resourceAliyunSslVpnClientCertCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	vpnGatewayService := VpnGatewayService{client}
	request := vpc.CreateCreateSslVpnClientCertRequest()
	request.RegionId = string(client.Region)
	request.SslVpnServerId = d.Get("ssl_vpn_server_id").(string)
	if v, ok := d.GetOk("ssl_vpn_client_cert_name"); ok {
		request.Name = v.(string)
	} else if v, ok := d.GetOk("name"); ok {
		request.Name = v.(string)
	}
	request.ClientToken = helper.BuildClientToken(request.GetActionName())

	var response *vpc.CreateSslVpnClientCertResponse
	err := retry.Retry(3*time.Minute, func() *retry.RetryError {
		args := *request
		raw, err := client.VpcSdkRpc(&args, vpc.CreateCreateSslVpnClientCertResponse())
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"VpnGateway.Configuring"}) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		response, _ = raw.(*vpc.CreateSslVpnClientCertResponse)
		return nil
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ssl_vpn_client_cert", request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(response.SslVpnClientCertId)

	err = vpnGatewayService.WaitForSslVpnClientCert(d.Id(), Ssl_Cert_Normal, DefaultTimeout)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}

	return resourceAliyunSslVpnClientCertRead(d, meta)
}

func resourceAliyunSslVpnClientCertRead(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	vpnGatewayService := VpnGatewayService{client}

	object, err := vpnGatewayService.DescribeSslVpnClientCert(d.Id())

	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("ssl_vpn_client_cert_name", object.Name)
	d.Set("name", object.Name)
	d.Set("status", object.Status)
	d.Set("ssl_vpn_server_id", object.SslVpnServerId)
	d.Set("ca_cert", object.CaCert)
	d.Set("client_cert", object.ClientCert)
	d.Set("client_key", object.ClientKey)
	d.Set("client_config", object.ClientConfig)

	return nil
}

func resourceAliyunSslVpnClientCertUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	request := vpc.CreateModifySslVpnClientCertRequest()
	request.RegionId = client.RegionId
	request.SslVpnClientCertId = d.Id()

	// Both attributes are Optional+Computed and Read stores the same value in
	// both, so only a changed new field wins; otherwise renaming via `name`
	// would resend the stale state value and never converge.
	if v, ok := d.GetOk("ssl_vpn_client_cert_name"); ok && d.HasChange("ssl_vpn_client_cert_name") {
		request.Name = v.(string)
	} else if v, ok := d.GetOk("name"); ok {
		request.Name = v.(string)
	}
	raw, err := client.VpcSdkRpc(request, vpc.CreateModifySslVpnClientCertResponse())
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

	return resourceAliyunSslVpnClientCertRead(d, meta)
}

func resourceAliyunSslVpnClientCertDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	vpnGatewayService := VpnGatewayService{client}
	request := vpc.CreateDeleteSslVpnClientCertRequest()
	request.RegionId = client.RegionId
	request.SslVpnClientCertId = d.Id()

	err := retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err := client.VpcSdkRpc(request, vpc.CreateDeleteSslVpnClientCertResponse())

		if err != nil {
			if errs.IsExpectedErrors(err, []string{"VpnGateway.Configuring"}) {
				return retry.RetryableError(err)
			} else {
				return retry.NonRetryableError(err)
			}
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		return nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidSslVpnClientCertId.NotFound"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	return errs.WrapError(vpnGatewayService.WaitForSslVpnClientCert(d.Id(), Deleted, DefaultTimeout))
}
