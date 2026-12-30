// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package nas

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudNasLogAnalysis() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceAliCloudNasLogAnalysisCreateContext,
		ReadContext:   resourceAliCloudNasLogAnalysisReadContext,
		Delete:        resourceAliCloudNasLogAnalysisDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Read:   schema.DefaultTimeout(logAnalysisReadTimeout),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"file_system_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"logstore": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"project": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"region": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"role_arn": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

var logAnalysisCreateDefiniteErrorCodes = []string{
	"SubAccount.NoLogSLRPermission",
	"InvalidFilesystemType.NotSupport",
	"InvalidFileSystem.NotFound",
	"InvalidParameter",
}

type logAnalysisCreateAttempts struct {
	mu            sync.Mutex
	cond          *sync.Cond
	retryFinished bool
	active        int
	stateRequired bool
}

func newLogAnalysisCreateAttempts() *logAnalysisCreateAttempts {
	attempts := &logAnalysisCreateAttempts{}
	attempts.cond = sync.NewCond(&attempts.mu)
	return attempts
}

func (a *logAnalysisCreateAttempts) begin(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if a.retryFinished {
		return context.Canceled
	}
	a.active++
	return nil
}

func (a *logAnalysisCreateAttempts) finish(ctx context.Context, err error) {
	outcomeUnknown := client.RpcWriteOutcomeUnknown(ctx, err, logAnalysisCreateDefiniteErrorCodes...)
	a.mu.Lock()
	defer a.mu.Unlock()
	if err == nil || outcomeUnknown {
		a.stateRequired = true
	}
	a.active--
	a.cond.Broadcast()
}

func (a *logAnalysisCreateAttempts) finishRetry() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.retryFinished = true
	for a.active > 0 {
		a.cond.Wait()
	}
}

func (a *logAnalysisCreateAttempts) shouldPreserveState() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.stateRequired
}

func resourceAliCloudNasLogAnalysisCreateContext(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if ctx == nil {
		ctx = context.Background()
	}
	client := meta.(*client.AliyunClient)

	action := "CreateLogAnalysis"
	fileSystemID := d.Get("file_system_id").(string)
	if fileSystemID == "" {
		return diag.FromErr(fmt.Errorf("file_system_id must not be empty"))
	}
	request := map[string]interface{}{
		"FileSystemId": fileSystemID,
		"RegionId":     client.RegionId,
	}

	opCtx, cancel := context.WithTimeout(ctx, d.Timeout(schema.TimeoutCreate))
	defer cancel()
	deadline, _ := opCtx.Deadline()
	createAttempts := newLogAnalysisCreateAttempts()
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := createAttempts.begin(opCtx); err != nil {
			return nil, err
		}
		response, err := client.RpcPostWithContext(opCtx, "NAS", "2017-06-26", action, nil, request)
		createAttempts.finish(opCtx, err)
		return response, err
	})
	createAttempts.finishRetry()
	logs.AddDebug(action, response, request)

	if err == nil || createAttempts.shouldPreserveState() {
		d.SetId(fileSystemID)
	}
	if err != nil {
		return diag.FromErr(errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_nas_log_analysis", action, errs.AlibabaCloudSdkGoERROR))
	}

	if err := resourceAliCloudNasLogAnalysisReadWithContext(opCtx, d, meta); err != nil {
		if strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
			return diag.Diagnostics{{
				Severity: diag.Warning,
				Summary:  "NAS Log Analysis was created but the post-create read did not finish within the create timeout",
				Detail:   err.Error(),
			}}
		}
		return diag.FromErr(err)
	}
	return nil
}

func resourceAliCloudNasLogAnalysisReadContext(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if err := resourceAliCloudNasLogAnalysisReadWithContext(ctx, d, meta); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceAliCloudNasLogAnalysisReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	if ctx == nil {
		ctx = context.Background()
	}
	client := meta.(*client.AliyunClient)
	nasServiceV2 := NasServiceV2{client}

	objectRaw, err := nasServiceV2.DescribeNasLogAnalysisWithContext(ctx, d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_nas_log_analysis DescribeNasLogAnalysis Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	metaValueRawObj, _ := jsonpath.Get("$.MetaValue", objectRaw)
	metaValueRaw := make(map[string]interface{})
	if metaValueRawObj != nil {
		metaValueRaw = metaValueRawObj.(map[string]interface{})
	}
	d.Set("logstore", metaValueRaw["Logstore"])
	d.Set("project", metaValueRaw["Project"])
	d.Set("region", metaValueRaw["Region"])
	d.Set("role_arn", metaValueRaw["RoleArn"])

	d.Set("file_system_id", d.Id())

	return nil
}

func resourceAliCloudNasLogAnalysisDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteLogAnalysis"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["FileSystemId"] = d.Id()
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("NAS", "2017-06-26", action, query, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
