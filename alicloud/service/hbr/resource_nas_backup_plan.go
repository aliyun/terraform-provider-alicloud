package hbr

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/nas"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceNasBackupPlan() *schema.Resource {
	return &schema.Resource{
		Create: ResourceNasBackupPlanCreate,
		Read:   ResourceNasBackupPlanRead,
		Update: ResourceNasBackupPlanUpdate,
		Delete: ResourceNasBackupPlanDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		DeprecationMessage: "This resource has been deprecated since v1.249.0 and will be removed in the future. Please use 'alicloud_hbr_policy' and 'alicloud_hbr_policy_binding' instead.",
		Schema: map[string]*schema.Schema{
			"backup_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"COMPLETE"}, false),
			},
			"disabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"create_time": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: hbrNasBackupPlanTimeDiffSuppress,
				Deprecated:       "Field 'create_time' has been deprecated from provider version 1.153.0.",
			},
			"file_system_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"nas_backup_plan_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"options": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"path": {
				Type:     schema.TypeList,
				Required: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"retention": {
				Type:     schema.TypeString,
				Required: true,
			},
			"schedule": {
				Type:     schema.TypeString,
				Required: true,
			},
			"vault_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"cross_account_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"SELF_ACCOUNT", "CROSS_ACCOUNT"}, false),
			},
			"cross_account_user_id": {
				Type:     schema.TypeInt,
				Optional: true,
				ForceNew: true,
			},
			"cross_account_role_name": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
		},
	}
}

func ResourceNasBackupPlanCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreateBackupPlan"
	request := make(map[string]interface{})
	var err error
	request["BackupType"] = d.Get("backup_type")
	if v, ok := d.GetOk("create_time"); ok {
		// Reject an unparsable value instead of sending the zero time.
		createTime, parseErr := hbrNasBackupPlanParseNasCreateTime(v.(string))
		if parseErr != nil {
			return fmt.Errorf("invalid create_time %q: %w", v.(string), parseErr)
		}
		request["CreateTime"] = createTime
	}
	if v, ok := d.GetOk("file_system_id"); ok {
		request["FileSystemId"] = v
	}
	request["PlanName"] = d.Get("nas_backup_plan_name")
	if v, ok := d.GetOk("options"); ok {
		request["Options"] = v
	}
	if v, ok := d.GetOk("retention"); ok {
		request["Retention"] = v
	}
	request["Schedule"] = d.Get("schedule")
	request["SourceType"] = "NAS"
	if v, ok := d.GetOk("vault_id"); ok {
		request["VaultId"] = v
	}
	if v, ok := d.GetOk("cross_account_type"); ok {
		request["CrossAccountType"] = v
	}
	if v, ok := d.GetOk("cross_account_user_id"); ok {
		request["CrossAccountUserId"] = v
	}
	if v, ok := d.GetOk("cross_account_role_name"); ok {
		request["CrossAccountRoleName"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("hbr", "2017-09-08", action, nil, request, false)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_hbr_nas_backup_plan", action, errs.AlibabaCloudSdkGoERROR)
	}
	if fmt.Sprint(response["Success"]) == "false" {
		return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
	}

	d.SetId(fmt.Sprint(response["PlanId"]))

	return ResourceNasBackupPlanUpdate(d, meta)
}

func ResourceNasBackupPlanRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	hbrService := HbrService{client}
	object, err := hbrService.DescribeHbrNasBackupPlan(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			// Read stays side-effect free: it never detaches the shared mount
			// point. Dropping the state is only safe once nothing is left to
			// clean; while the mount point still has to be detached, the state
			// is the only handle a retried destroy has, so keep it and let the
			// destroy path (which tolerates the missing plan) finish the job.
			if hbrNasBackupPlanMountPointCleanupPending(client, d) {
				log.Printf("[DEBUG] Resource alicloud_hbr_nas_backup_plan hbrService.DescribeHbrNasBackupPlan Failed!!! %s, keep the state so a retried destroy can finish the mount point cleanup", err)
				return nil
			}
			log.Printf("[DEBUG] Resource alicloud_hbr_nas_backup_plan hbrService.DescribeHbrNasBackupPlan Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("backup_type", object["BackupType"])
	createTime, err := convert.FormatInt(object["CreateTime"])
	if err != nil {
		return err
	}
	t := int64(createTime)
	d.Set("create_time", ConvertNasFileSystemUnixToString("", t))
	d.Set("file_system_id", object["FileSystemId"])
	d.Set("nas_backup_plan_name", object["PlanName"])
	d.Set("options", object["Options"])
	if object["Paths"] != nil {
		d.Set("path", object["Paths"].(map[string]interface{})["Path"])
	}
	actualRetention, err := convert.FormatInt(object["Retention"])
	if err != nil {
		return err
	}
	d.Set("retention", fmt.Sprint(actualRetention))
	d.Set("schedule", object["Schedule"])
	d.Set("vault_id", object["VaultId"])
	d.Set("disabled", object["Disabled"])
	d.Set("cross_account_type", object["CrossAccountType"])
	cross_account_user_idVal, err := convert.FormatInt(object["CrossAccountUserId"])
	if err != nil {
		return err
	}
	d.Set("cross_account_user_id", cross_account_user_idVal)
	d.Set("cross_account_role_name", object["CrossAccountRoleName"])

	return nil
}

func ResourceNasBackupPlanUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	hbrService := HbrService{client}
	var response map[string]interface{}
	var err error
	d.Partial(true)

	update := false
	request := map[string]interface{}{
		"PlanId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("retention") {
		update = true
	}
	if v, ok := d.GetOk("retention"); ok {
		request["Retention"] = v
	}

	if v, ok := d.GetOk("vault_id"); ok {
		request["VaultId"] = v
	}
	if !d.IsNewResource() && d.HasChange("nas_backup_plan_name") {
		update = true
		request["PlanName"] = d.Get("nas_backup_plan_name")
	}
	if !d.IsNewResource() && d.HasChange("options") {
		update = true
		if v, ok := d.GetOk("options"); ok {
			request["Options"] = v
		}
	}
	if d.HasChange("path") {
		update = true
		request["UpdatePaths"] = true
		if v, ok := d.GetOk("path"); ok {
			request["Path"] = v
		}
	}
	if !d.IsNewResource() && d.HasChange("schedule") {
		update = true
		request["Schedule"] = d.Get("schedule")
	}
	request["SourceType"] = "NAS"
	if update {
		action := "UpdateBackupPlan"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("hbr", "2017-09-08", action, nil, request, false)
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		if fmt.Sprint(response["Success"]) == "false" {
			return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
		}
	}
	if d.HasChange("disabled") {
		object, err := hbrService.DescribeHbrNasBackupPlan(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		target := strconv.FormatBool(d.Get("disabled").(bool))
		if strconv.FormatBool(object["Disabled"].(bool)) != target {
			action := "EnableBackupPlan"
			if target == "false" {
				action = "EnableBackupPlan"
			} else {
				action = "DisableBackupPlan"
			}
			request := map[string]interface{}{
				"PlanId": d.Id(),
			}
			request["VaultId"] = d.Get("vault_id")
			request["SourceType"] = "NAS"
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("hbr", "2017-09-08", action, nil, request, false)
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
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			if fmt.Sprint(response["Success"]) == "false" {
				return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
			}
		}
	}
	d.Partial(false)
	return ResourceNasBackupPlanRead(d, meta)
}

func ResourceNasBackupPlanDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	// The mount point cleanup below is failable and retryable after the plan is
	// gone, so prepare every failable check before DeleteBackupPlan. A failure
	// here leaves the plan in place and the destroy can simply be retried.
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutDelete))
	defer cancel()
	deadline, _ := opCtx.Deadline()
	cleanup, err := hbrNasBackupPlanPrepareMountPointCleanup(opCtx, client, d, deadline)
	if err != nil {
		return err
	}

	action := "DeleteBackupPlan"
	var response map[string]interface{}
	request := map[string]interface{}{
		"PlanId": d.Id(),
	}

	request["SourceType"] = "NAS"
	if v, ok := d.GetOk("vault_id"); ok {
		request["VaultId"] = v
	}
	policy := helper.DefaultWritePolicy()
	response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), policy, func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContext(opCtx, "hbr", "2017-09-08", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if !hbrNasBackupPlanPlanAlreadyDeleted(err) {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		log.Printf("[DEBUG] alicloud_hbr_nas_backup_plan %s: backup plan is already deleted, continue cleaning the shared mount point: %v", d.Id(), err)
	} else if fmt.Sprint(response["Success"]) == "false" {
		return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
	}

	// DetachNasFileSystem removes the internal mount point that Cloud Backup
	// created on the NAS file system. The mount point is shared by every HBR
	// protection of that file system (other policy bindings and legacy NAS
	// backup plans), so it may only be detached once no other protection is
	// left; otherwise the remaining backups would lose their mount point.
	return hbrNasBackupPlanRunMountPointCleanup(opCtx, client, d, cleanup, deadline)
}

// hbrNasBackupPlanPlanAlreadyDeleted treats a missing backup plan as an
// already completed delete so a retried destroy still runs the remaining
// mount point cleanup instead of failing or skipping it. Only the documented
// absence codes are matched: a generic 404 or a free-text "invalid plan id"
// match could classify an unrelated error as a deleted plan and detach a mount
// point that is still in use.
func hbrNasBackupPlanPlanAlreadyDeleted(err error) bool {
	if err == nil {
		return false
	}
	if errs.IsExpectedErrors(err, []string{"InvalidPlanId.NotFound", "PlanNotExist"}) {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "invalidplanid.notfound")
}

// hbrNasBackupPlanMountPointCleanup holds the decision and parameters of the
// shared mount point cleanup prepared before the irreversible plan delete.
type hbrNasBackupPlanMountPointCleanup struct {
	fileSystemId string
	createTime   string
	mountTargets int
	nasService   *nas.NasServiceV2
	skipReason   string
}

// hbrNasBackupPlanPrepareMountPointCleanup runs the failable pre-checks of the
// mount point cleanup before DeleteBackupPlan: probing other HBR protections,
// reading the NAS file system and parsing its create time. Keeping the mount
// point because another HBR protection remains, or because the file system no
// longer exists, is a normal success branch; an error leaves the plan untouched
// so the destroy stays retryable.
func hbrNasBackupPlanPrepareMountPointCleanup(opCtx context.Context, client *client.AliyunClient, d *schema.ResourceData, deadline time.Time) (*hbrNasBackupPlanMountPointCleanup, error) {
	fileSystemId := strings.TrimSpace(fmt.Sprint(d.Get("file_system_id")))
	if fileSystemId == "" || fileSystemId == "<nil>" {
		return &hbrNasBackupPlanMountPointCleanup{skipReason: "empty file system id"}, nil
	}
	// The source account owns the file system and its creation time.
	if fmt.Sprint(d.Get("cross_account_type")) == "CROSS_ACCOUNT" {
		log.Printf("[DEBUG] alicloud_hbr_nas_backup_plan %s: cross-account NAS backup plan, skip detaching the shared mount point", d.Id())
		return &hbrNasBackupPlanMountPointCleanup{skipReason: "cross-account NAS backup plan"}, nil
	}
	hasOther, err := hbrNasBackupPlanProbeOtherNasProtection(opCtx, client, d.Id(), fileSystemId, deadline)
	if err == nil && hasOther {
		// Confirm a positive probe so a concurrently removed protection does
		// not keep the mount point on a stale entry.
		if !helper.IncrementalWaitContext(opCtx, 10*time.Second, 10*time.Second)() {
			err = opCtx.Err()
		} else {
			hasOther, err = hbrNasBackupPlanProbeOtherNasProtection(opCtx, client, d.Id(), fileSystemId, deadline)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("cannot confirm whether NAS file system %s still has other HBR protection, the shared mount point is kept and may have to be detached manually: %w", fileSystemId, err)
	}
	if hasOther {
		log.Printf("[DEBUG] alicloud_hbr_nas_backup_plan %s: NAS file system %s still has other HBR protection, keep the shared mount point", d.Id(), fileSystemId)
		return &hbrNasBackupPlanMountPointCleanup{skipReason: "other HBR protection remains"}, nil
	}
	// One read provides both the detach creation time and the mount targets.
	nasService := nas.NewNasServiceV2(client)
	object, err := nasService.DescribeNasFileSystem(fileSystemId)
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] alicloud_hbr_nas_backup_plan %s: NAS file system %s no longer exists, skip detaching the shared mount point", d.Id(), fileSystemId)
			return &hbrNasBackupPlanMountPointCleanup{skipReason: "NAS file system no longer exists"}, nil
		}
		return nil, fmt.Errorf("cannot read NAS file system %s, the shared mount point is kept and may have to be detached manually if needed: %w", fileSystemId, err)
	}
	createTime, err := hbrNasBackupPlanParseNasCreateTime(fmt.Sprint(object["CreateTime"]))
	if err != nil {
		return nil, fmt.Errorf("cannot parse the create time of NAS file system %s, the shared mount point is kept and may have to be detached manually if needed: %w", fileSystemId, err)
	}
	return &hbrNasBackupPlanMountPointCleanup{
		fileSystemId: fileSystemId,
		createTime:   fmt.Sprint(createTime),
		mountTargets: hbrNasBackupPlanNasMountTargetCount(object),
		nasService:   nasService,
	}, nil
}

// hbrNasBackupPlanRunMountPointCleanup executes the post-delete detach and
// mount point wait using the decision prepared before DeleteBackupPlan.
func hbrNasBackupPlanRunMountPointCleanup(opCtx context.Context, client *client.AliyunClient, d *schema.ResourceData, cleanup *hbrNasBackupPlanMountPointCleanup, deadline time.Time) error {
	if cleanup == nil || cleanup.skipReason != "" {
		return nil
	}
	if err := hbrNasBackupPlanDetachNasFileSystem(opCtx, client, d, cleanup.fileSystemId, cleanup.createTime, deadline); err != nil {
		return err
	}
	// A missing file system answer from DetachNasFileSystem only means the
	// request does not need to detach again; the mount point or its async
	// DetachTask may still be releasing, so always wait for convergence before
	// the destroy reports success.
	return hbrNasBackupPlanWaitMountPointRemoved(opCtx, cleanup.nasService, cleanup.fileSystemId, cleanup.mountTargets, deadline)
}

// hbrNasBackupPlanMountPointCleanupPending reports whether a gone plan still
// leaves the shared mount point to be detached. It only reads: the detach
// itself stays on the destroy path. A missing file system or a file system
// that still exists without any mount target has nothing left to clean, while
// an unconfirmed probe or read error counts as pending so a retried destroy
// can still confirm and clean up.
func hbrNasBackupPlanMountPointCleanupPending(client *client.AliyunClient, d *schema.ResourceData) bool {
	fileSystemId := strings.TrimSpace(fmt.Sprint(d.Get("file_system_id")))
	if fileSystemId == "" || fileSystemId == "<nil>" {
		return false
	}
	if fmt.Sprint(d.Get("cross_account_type")) == "CROSS_ACCOUNT" {
		return false
	}
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutRead))
	defer cancel()
	deadline, _ := opCtx.Deadline()
	hasOther, err := hbrNasBackupPlanProbeOtherNasProtection(opCtx, client, d.Id(), fileSystemId, deadline)
	if err != nil {
		return true
	}
	if hasOther {
		return false
	}
	object, err := nas.NewNasServiceV2(client).DescribeNasFileSystem(fileSystemId)
	if err != nil {
		return !errs.NotFoundError(err)
	}
	return hbrNasBackupPlanNasMountTargetCount(object) > 0
}

// hbrNasBackupPlanProbeOtherNasProtection performs one probe of both sources.
func hbrNasBackupPlanProbeOtherNasProtection(opCtx context.Context, client *client.AliyunClient, planId, fileSystemId string, deadline time.Time) (bool, error) {
	bindingQuery := map[string]interface{}{"SourceType": "NAS"}
	bindingRequest := map[string]interface{}{
		"DataSourceIds": "[\"" + fileSystemId + "\"]", "MaxResults": helper.PageSizeLarge,
	}
	for {
		response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "hbr", "2017-09-08", "DescribePolicyBindings", bindingQuery, bindingRequest)
		})
		logs.AddDebug("DescribePolicyBindings", response, bindingRequest)
		if err != nil {
			return false, errs.WrapErrorf(err, errs.DefaultErrorMsg, fileSystemId, "DescribePolicyBindings", errs.AlibabaCloudSdkGoERROR)
		}
		if fmt.Sprint(response["Success"]) == "false" {
			return false, fmt.Errorf("DescribePolicyBindings failed, response: %v", response)
		}
		bindings, ok := response["PolicyBindings"].([]interface{})
		if !ok {
			return false, fmt.Errorf("DescribePolicyBindings returned no binding list: %v", response)
		}
		for _, v := range bindings {
			item, _ := v.(map[string]interface{})
			if item == nil || fmt.Sprint(item["SourceType"]) != "NAS" || fmt.Sprint(item["DataSourceId"]) != fileSystemId {
				continue
			}
			return true, nil
		}
		nextToken, _ := response["NextToken"].(string)
		if nextToken == "" {
			break
		}
		bindingRequest["NextToken"] = nextToken
	}

	// DescribeBackupPlans has no fileSystemId filter key (only regionId, planId,
	// sourceType, vaultId, instanceName, instanceId and planName), so the plan list
	// is filtered on FileSystemId client-side below instead of relying on an
	// unsupported key that could come back as an empty page.
	planRequest := map[string]interface{}{
		"SourceType": "NAS", "PageSize": helper.PageSizeLarge, "PageNumber": 1,
	}
	for {
		response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(opCtx, "hbr", "2017-09-08", "DescribeBackupPlans", planRequest, nil)
		})
		logs.AddDebug("DescribeBackupPlans", response, planRequest)
		if err != nil {
			return false, errs.WrapErrorf(err, errs.DefaultErrorMsg, fileSystemId, "DescribeBackupPlans", errs.AlibabaCloudSdkGoERROR)
		}
		if fmt.Sprint(response["Success"]) == "false" {
			return false, fmt.Errorf("DescribeBackupPlans failed, response: %v", response)
		}
		plans, _ := response["BackupPlans"].(map[string]interface{})
		items, ok := plans["BackupPlan"].([]interface{})
		if !ok {
			return false, fmt.Errorf("DescribeBackupPlans returned no plan list: %v", response)
		}
		for _, v := range items {
			item, _ := v.(map[string]interface{})
			if item == nil || fmt.Sprint(item["FileSystemId"]) != fileSystemId {
				continue
			}
			// The plan being deleted may stay visible for a short eventual
			// consistency window; it is not another protection.
			if fmt.Sprint(item["PlanId"]) == planId {
				continue
			}
			return true, nil
		}
		if len(items) < helper.PageSizeLarge {
			break
		}
		planRequest["PageNumber"] = planRequest["PageNumber"].(int) + 1
	}
	return false, nil
}

// hbrNasBackupPlanParseNasCreateTime converts the NAS DescribeFileSystems
// CreateTime (ISO 8601 UTC; "...CST" and zone-less values mean China Standard
// Time) to UNIX seconds. An explicit RFC3339 offset, positive or negative, is
// preserved so the instant it designates is kept.
func hbrNasBackupPlanParseNasCreateTime(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, fmt.Errorf("empty create time")
	}
	if strings.HasSuffix(raw, "CST") {
		raw = strings.TrimSuffix(raw, "CST") + "+08:00"
	} else if !hbrNasBackupPlanCreateTimeHasOffset(raw) {
		raw += "+08:00"
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return 0, fmt.Errorf("unrecognized create time format %q: %w", raw, err)
	}
	return t.Unix(), nil
}

// hbrNasBackupPlanCreateTimeHasOffset reports whether the value already ends
// with an explicit RFC3339 zone designator. The date part also contains '-',
// so only the time part after the "T" separator can carry the offset sign.
func hbrNasBackupPlanCreateTimeHasOffset(raw string) bool {
	if strings.HasSuffix(raw, "Z") {
		return true
	}
	if idx := strings.Index(raw, "T"); idx >= 0 {
		return strings.ContainsAny(raw[idx+1:], "+-")
	}
	return false
}

// hbrNasBackupPlanTimeDiffSuppress treats values that represent the same
// instant as equal so comparing a state written in one create time rendering
// against a configuration or state in another zone (CST, zone-less or
// RFC3339 UTC/offset) does not produce a diff.
//
// It also absorbs the known legacy renderings of that instant. Older provider
// versions rendered the process local wall clock and appended a literal "Z"
// (Go's layout treats Z in a time format as a literal, not a zone token), so a
// state written on a CST host can store "...T16:21:04Z" for the instant now
// rendered as "...T16:21:04CST".
//
// The absorption is limited to attributes the configuration leaves unset. An
// equal wall clock with a different offset is exactly what a legacy state and
// an intentional configuration look like, so the strings alone cannot tell
// them apart; once the attribute is configured its value is authoritative and
// keeps its own diff, which is what lets an explicit target_create_time change
// still plan the replacement it asks for.
func hbrNasBackupPlanTimeDiffSuppress(key, old, new string, d *schema.ResourceData) bool {
	if old == new {
		return true
	}
	if old == "" || new == "" {
		return false
	}
	oldTime, oldErr := hbrNasBackupPlanParseNasCreateTime(old)
	newTime, newErr := hbrNasBackupPlanParseNasCreateTime(new)
	if oldErr != nil || newErr != nil {
		return false
	}
	if oldTime == newTime {
		return true
	}
	if hbrNasBackupPlanTimeConfigured(key, d) {
		return false
	}
	const wallClockLayout = "2006-01-02T15:04:05"
	oldValue := strings.TrimSpace(old)
	newValue := strings.TrimSpace(new)
	// Legacy providers rendered the local wall clock with a literal CST suffix.
	// On a UTC host the stored wall clock is the UTC time even though it says
	// CST, so compare that wall clock as UTC with the other side's parsed instant.
	legacyUTCWallTime := func(v string) (int64, bool) {
		if !strings.HasSuffix(v, "CST") || len(v) < len(wallClockLayout) {
			return 0, false
		}
		t, err := time.Parse(wallClockLayout, v[:len(wallClockLayout)])
		if err != nil {
			return 0, false
		}
		return t.Unix(), true
	}
	if oldLegacy, ok := legacyUTCWallTime(oldValue); ok && oldLegacy == newTime {
		return true
	}
	if newLegacy, ok := legacyUTCWallTime(newValue); ok && newLegacy == oldTime {
		return true
	}
	return false
}

// hbrNasBackupPlanTimeConfigured reports whether the attribute being compared
// is explicitly set in the configuration of the plan in flight. Anything it
// cannot observe (no resource data, no raw configuration such as during a
// refresh, or an unreadable attribute) counts as unset, which keeps the legacy
// absorption in charge of values the user never typed.
func hbrNasBackupPlanTimeConfigured(key string, d *schema.ResourceData) bool {
	if d == nil {
		return false
	}
	return hbrNasBackupPlanTimeRawConfigured(key, d.GetRawConfig())
}

func hbrNasBackupPlanTimeRawConfigured(key string, raw cty.Value) bool {
	if raw.Type() == cty.NilType || !raw.IsKnown() || !raw.Type().IsObjectType() || !raw.Type().HasAttribute(key) {
		return false
	}
	value := raw.GetAttr(key)
	if value.IsNull() || !value.IsKnown() {
		return false
	}
	if value.Type() == cty.String {
		return strings.TrimSpace(value.AsString()) != ""
	}
	return true
}

// hbrNasBackupPlanDetachNasFileSystem detaches the mount point in one
// RetryWithPolicy call. A missing file system answer means the mount point is
// already absent and only skips the detach call; the caller still waits for the
// mount target to converge. Any other failure is returned so the destroy fails.
func hbrNasBackupPlanDetachNasFileSystem(opCtx context.Context, client *client.AliyunClient, d *schema.ResourceData, fileSystemId, createTime string, deadline time.Time) error {
	action := "DetachNasFileSystem"
	request := map[string]interface{}{
		"FileSystemId": fileSystemId,
		"CreateTime":   createTime,
	}
	// DetachNasFileSystem publishes no error-code table; FailedToDeleteMountTarget
	// is the conflict observed while the previous mount target is still releasing.
	policy := helper.DefaultWritePolicy().WithExtraCodes("FailedToDeleteMountTarget")
	response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), policy, func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContext(opCtx, "hbr", "2017-09-08", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"NasFileSystemNotExist", "InvalidFileSystemId.NotFound"}) {
			log.Printf("[DEBUG] alicloud_hbr_nas_backup_plan %s: NAS file system %s mount point is already absent, skip detaching", d.Id(), fileSystemId)
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	if fmt.Sprint(response["Success"]) == "false" {
		return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
	}
	return nil
}

// hbrNasBackupPlanNasMountTargetCount returns the mount target count.
func hbrNasBackupPlanNasMountTargetCount(object map[string]interface{}) int {
	targets, _ := object["MountTargets"].(map[string]interface{})
	list, _ := targets["MountTarget"].([]interface{})
	return len(list)
}

// hbrNasBackupPlanWaitMountPointRemoved waits until the mount target count drops
// so a following DeleteFileSystem does not fail with MountTargetNotEmpty. A
// timeout fails the destroy instead of leaving the mount point in an unknown
// state behind a successful destroy.
func hbrNasBackupPlanWaitMountPointRemoved(opCtx context.Context, nasService *nas.NasServiceV2, fileSystemId string, before int, deadline time.Time) error {
	stateConf := helper.BuildStateConf([]string{}, []string{}, time.Until(deadline), 5*time.Second, func() (interface{}, string, error) {
		if err := opCtx.Err(); err != nil {
			return nil, "", err
		}
		object, err := nasService.DescribeNasFileSystem(fileSystemId)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		if count := hbrNasBackupPlanNasMountTargetCount(object); count == 0 || count < before {
			return nil, "", nil
		}
		return object, "Removing", nil
	})
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return fmt.Errorf("waiting for the mount point of NAS file system %s to be removed, detach it manually if needed: %w", fileSystemId, err)
	}
	return nil
}

// ConvertNasFileSystemUnixToString renders a UNIX time in the fixed China
// Standard Time zone the parser reads, independent of the host time zone.
// The first argument is kept for the existing callers and no longer selects
// the output zone, so the rendering does not depend on the previous state.
func ConvertNasFileSystemUnixToString(_ string, t int64) string {
	return time.Unix(t, 0).In(time.FixedZone("CST", 8*3600)).Format("2006-01-02T15:04:05CST")
}

// ConvertNasFileSystemStringToUnix keeps the deprecated create_time parsing
// entry point, sharing hbrNasBackupPlanParseNasCreateTime.
func ConvertNasFileSystemStringToUnix(v string) int64 {
	t, _ := hbrNasBackupPlanParseNasCreateTime(v)
	return t
}
