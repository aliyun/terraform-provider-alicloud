package slb

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/slb"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// slbServerCertificateInUse is the error code the SLB API returns when a
// server certificate is still referenced by one or more listeners.
var slbServerCertificateInUse = []string{"CertificateAndPrivateKeyIsRefered"}

func ResourceServerCertificate() *schema.Resource {
	return &schema.Resource{
		Create:        resourceServerCertificateCreate,
		Read:          resourceServerCertificateRead,
		Update:        resourceServerCertificateUpdate,
		Delete:        resourceServerCertificateDelete,
		CustomizeDiff: validateServerCertificateNameAliases,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"server_certificate_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"server_certificate": {
				Type:             schema.TypeString,
				Optional:         true,
				ForceNew:         true,
				DiffSuppressFunc: slbServerCertificateDiffSuppressFunc,
			},
			"private_key": {
				Type:             schema.TypeString,
				Optional:         true,
				ForceNew:         true,
				DiffSuppressFunc: slbServerCertificateDiffSuppressFunc,
			},
			"alicloud_certificate_region_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"alicloud_certifacte_id": {
				Type:       schema.TypeString,
				Optional:   true,
				ForceNew:   true,
				Deprecated: "Field 'alicloud_certifacte_id' has been deprecated from provider version 1.68.0. Use 'alicloud_certificate_id' replaces it.",
			},
			"alicloud_certificate_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"alicloud_certifacte_name": {
				Type:       schema.TypeString,
				Optional:   true,
				ForceNew:   true,
				Deprecated: "Field 'alicloud_certifacte_name' has been deprecated from provider version 1.68.0. Use 'alicloud_certificate_name' replaces it.",
			},
			"alicloud_certificate_name": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
		},
	}
}

func validateServerCertificateNameAliases(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || !rawConfig.IsKnown() || rawConfig.IsNull() {
		return nil
	}
	name := rawConfig.GetAttr("name")
	serverCertificateName := rawConfig.GetAttr("server_certificate_name")
	if name.IsKnown() && !name.IsNull() && serverCertificateName.IsKnown() && !serverCertificateName.IsNull() && name.AsString() != serverCertificateName.AsString() {
		return fmt.Errorf("name and server_certificate_name refer to the same server certificate name; configure only one of them, or the same value for both")
	}
	return nil
}

func resourceServerCertificateCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	request := slb.CreateUploadServerCertificateRequest()
	request.RegionId = client.RegionId

	if val, ok := d.GetOk("server_certificate_name"); ok && val != "" {
		request.ServerCertificateName = val.(string)
	} else if val, ok := d.GetOk("name"); ok && val != "" {
		request.ServerCertificateName = val.(string)
	}

	if val, ok := d.GetOk("server_certificate"); ok && val != "" {
		request.ServerCertificate = val.(string)
	}

	if val, ok := d.GetOk("private_key"); ok && val != "" {
		request.PrivateKey = val.(string)
	}

	if val, ok := d.GetOk("alicloud_certificate_region_id"); ok && val != "" {
		request.AliCloudCertificateRegionId = val.(string)
	}

	if val, ok := d.GetOk("alicloud_certificate_id"); ok && val != "" {
		request.AliCloudCertificateId = val.(string)
	}

	if val, ok := d.GetOk("alicloud_certificate_name"); ok && val != "" {
		request.AliCloudCertificateName = val.(string)
	}

	if val, ok := d.GetOk("resource_group_id"); ok && val != "" {
		request.ResourceGroupId = val.(string)
	}

	// check server_certificate and private_key
	if request.AliCloudCertificateId == "" {
		if val := strings.Trim(request.ServerCertificate, " "); val == "" {
			return errs.WrapError(errs.Error("UploadServerCertificate got an error, as server_certificate should be not null when alicloud_certificate_id is null."))
		}

		if val := strings.Trim(request.PrivateKey, " "); val == "" {
			return errs.WrapError(errs.Error("UploadServerCertificate got an error, as either private_key or private_file  should be not null when alicloud_certificate_id is null."))
		}
	}

	raw, err := client.WithSlbClient(func(slbClient *slb.Client) (interface{}, error) {
		return slbClient.UploadServerCertificate(request)
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	response, _ := raw.(*slb.UploadServerCertificateResponse)
	d.SetId(response.ServerCertificateId)

	return resourceServerCertificateUpdate(d, meta)
}

func resourceServerCertificateRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slbService := NewService(client)
	tagsMap, err := slbService.ListTagResources(d.Id(), "certificate")
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("tags", tags.TagsToMap(tagsMap))

	serverCertificate, err := slbService.DescribeSlbServerCertificate(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if err := d.Set("name", serverCertificate.ServerCertificateName); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("server_certificate_name", serverCertificate.ServerCertificateName); err != nil {
		return errs.WrapError(err)
	}

	if serverCertificate.AliCloudCertificateId != "" {
		if err := d.Set("alicloud_certificate_id", serverCertificate.AliCloudCertificateId); err != nil {
			return errs.WrapError(err)
		}
	}

	if serverCertificate.AliCloudCertificateName != "" {
		if err := d.Set("alicloud_certificate_name", serverCertificate.AliCloudCertificateName); err != nil {
			return errs.WrapError(err)
		}
	}

	if serverCertificate.ResourceGroupId != "" {
		if err := d.Set("resource_group_id", serverCertificate.ResourceGroupId); err != nil {
			return errs.WrapError(err)
		}
	}

	return nil
}

func resourceServerCertificateUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slbService := NewService(client)
	if err := slbService.setInstanceTags(d, tags.TagResourceCertificate); err != nil {
		return errs.WrapError(err)
	}
	if d.IsNewResource() {
		return resourceServerCertificateRead(d, meta)
	}
	var name string
	rename := false
	if d.HasChange("server_certificate_name") {
		name = d.Get("server_certificate_name").(string)
		rename = true
	} else if d.HasChange("name") {
		name = d.Get("name").(string)
		rename = true
	}
	if rename {
		request := slb.CreateSetServerCertificateNameRequest()
		request.RegionId = client.RegionId
		request.ServerCertificateId = d.Id()
		request.ServerCertificateName = name
		raw, err := client.WithSlbClient(func(slbClient *slb.Client) (interface{}, error) {
			return slbClient.SetServerCertificateName(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}
	return resourceServerCertificateRead(d, meta)
}

func resourceServerCertificateDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slbService := NewService(client)

	request := slb.CreateDeleteServerCertificateRequest()
	request.RegionId = client.RegionId
	request.ServerCertificateId = d.Id()
	// RetryWithPolicy reports only the operation deadline when the budget ends
	// while an attempt is still in flight (the abandoned attempt's result is
	// unknown), so the last completed attempt's error is tracked here to keep
	// its error code and RequestId visible when that happens.
	var lastErrMu sync.Mutex
	var lastCallErr error
	raw, err := helper.RetryWithPolicy(context.Background(), 3*time.Minute,
		helper.DefaultWritePolicy().WithExtraCodes(slbServerCertificateInUse...),
		func() (interface{}, error) {
			resp, callErr := client.WithSlbClient(func(slbClient *slb.Client) (interface{}, error) {
				return slbClient.DeleteServerCertificate(request)
			})
			lastErrMu.Lock()
			lastCallErr = callErr
			lastErrMu.Unlock()
			return resp, callErr
		})

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ServerCertificateId.NotFound"}) {
			return nil
		}
		// The certificate is still referenced by at least one listener, so the
		// server refuses to delete it. Retrying alone cannot help when the
		// listener update happens in a later apply (e.g. a ForceNew replace of
		// the certificate): point the user at the unbind/rebind path instead of
		// failing with the bare SDK error. The original SDK error is kept as
		// the cause so the error code and RequestId stay visible. When the
		// in-use retries run until the budget ends, RetryWithPolicy returns the
		// last attempt's raw error, which is the in-use code and lands here.
		if errs.IsExpectedErrors(err, slbServerCertificateInUse) {
			return errs.WrapErrorf(err, "ServerCertificate %s is still bound to one or more listeners and cannot be deleted: set a different server_certificate_id on the alicloud_slb_listener resources that reference it, remove the HTTPS listeners that still use this certificate (including those created outside of Terraform), and apply again (the delete is retried). To remove it from the state only, run 'terraform state rm'.", d.Id())
		}
		if errors.Is(err, context.DeadlineExceeded) {
			// The retry budget ended, and the deadline itself carries no error
			// code. A timeout is not evidence that the certificate is still
			// referenced: only a final CertificateAndPrivateKeyIsRefered error
			// maps to the unbind guidance, so a deadline that hit while an
			// attempt was in flight is reported as a timeout with the last
			// completed attempt's error kept as the cause.
			lastErrMu.Lock()
			cause := lastCallErr
			lastErrMu.Unlock()
			if errs.IsExpectedErrors(cause, slbServerCertificateInUse) {
				return errs.WrapErrorf(cause, "ServerCertificate %s is still bound to one or more listeners and cannot be deleted: set a different server_certificate_id on the alicloud_slb_listener resources that reference it, remove the HTTPS listeners that still use this certificate (including those created outside of Terraform), and apply again (the delete is retried). To remove it from the state only, run 'terraform state rm'.", d.Id())
			}
			if cause != nil {
				return errs.WrapErrorf(cause, "Timeout: deleting ServerCertificate %s did not complete within the retry budget; the last completed attempt's error is kept as the cause", d.Id())
			}
			return errs.WrapErrorf(err, "Timeout: deleting ServerCertificate %s did not complete within the retry budget and the last attempt was still in flight when it expired", d.Id())
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}

	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

	return errs.WrapError(slbService.WaitForSlbServerCertificate(d.Id(), Deleted, DefaultTimeoutMedium))

}
