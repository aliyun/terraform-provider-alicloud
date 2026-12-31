package nas

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlicloudNasDataFlow() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceAlicloudNasDataFlowCreateContext,
		ReadContext:   resourceAlicloudNasDataFlowReadContext,
		UpdateContext: resourceAlicloudNasDataFlowUpdateContext,
		DeleteContext: resourceAlicloudNasDataFlowDeleteContext,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			// Adding auto refresh directories to a Stopped data flow needs
			// StartDataFlow -> ApplyDataFlowAutoRefresh -> StopDataFlow, each
			// typically taking 2 to 5 minutes.
			Update: schema.DefaultTimeout(20 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		CustomizeDiff: nasDataFlowCustomizeDiff,
		Schema: map[string]*schema.Schema{
			"auto_refresh": {
				Type: schema.TypeSet,
				// Attr mode keeps the omitted (null) and explicitly empty
				// collection distinguishable, so omitting the argument keeps
				// the computed server directories while an explicit empty
				// list removes them. Block syntax remains accepted.
				ConfigMode: schema.SchemaConfigModeAttr,
				Optional:   true,
				Computed:   true,
				MaxItems:   10,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"refresh_path": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validateNasDataFlowRefreshPath,
						},
					},
				},
			},
			"auto_refresh_interval": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntBetween(5, 525600),
			},
			"auto_refresh_policy": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"None", "ImportChanged"}, false),
			},
			"data_flow_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"description": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.All(validation.StringLenBetween(2, 256), validation.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\".")),
			},
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"file_system_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"file_system_path": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validateNasDataFlowDirectoryPath,
			},
			"fset_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"source_security_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"SSL", "NONE"}, false),
			},
			"source_storage": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"source_storage_path": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validateNasDataFlowDirectoryPath,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"Running", "Stopped"}, false),
			},
			"throughput": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntInSlice([]int{600, 1200, 1500}),
			},
		},
	}
}

// nasDataFlowWaitFailStates lists the documented terminal failure state of a
// NAS data flow (DescribeDataFlows Status). Waits that expect Running or
// Stopped fail fast on Misconfigured instead of polling until the deadline.
var nasDataFlowWaitFailStates = []string{"Misconfigured"}

// nasDataFlowAutoRefreshApplyChunkSize is the per-request limit of
// ApplyDataFlowAutoRefresh, while the resource accepts up to 10 directories.
const nasDataFlowAutoRefreshApplyChunkSize = 5

// nasDataFlowWritePolicy is the standard idempotent-write retry policy extended
// with the documented transient state-conflict codes of the NAS data flow write
// APIs, so an operation that is still processing or conflicts with another
// ongoing operation is retried within the lifecycle deadline.
func nasDataFlowWritePolicy() helper.RetryPolicy {
	return helper.DefaultWritePolicy().WithExtraCodes("OperationDenied.InvalidState", "OperationDenied.ConflictOperation")
}

// rejectNasDataFlowDryRun keeps the configuration accepted during validate and
// plan (as in previous provider versions) and fails at apply time before any
// API request is sent, because dry-run prechecks cannot be represented by a
// Terraform-managed lifecycle.
func rejectNasDataFlowDryRun(d *schema.ResourceData) error {
	if v, ok := d.GetOk("dry_run"); ok && v.(bool) {
		return fmt.Errorf("dry_run = true is not supported for Terraform-managed lifecycle operations: a Terraform resource must perform real create, update, or delete requests; set dry_run = false or remove it")
	}
	return nil
}

func validateNasDataFlowDirectoryPath(v interface{}, k string) (ws []string, es []error) {
	value, ok := v.(string)
	if !ok {
		es = append(es, fmt.Errorf("expected type of %q to be string", k))
		return
	}
	if length := utf8.RuneCountInString(value); length < 1 || length > 1023 {
		es = append(es, fmt.Errorf("expected length of %q to be in the range [1, 1023], got %d", k, length))
	}
	if !strings.HasPrefix(value, "/") || !strings.HasSuffix(value, "/") {
		es = append(es, fmt.Errorf("%q must start and end with a slash (/)", k))
	}
	return
}

// validateNasDataFlowRefreshPath matches the service contract of RefreshPath:
// 1 to 1023 characters, starting and ending with a slash.
func validateNasDataFlowRefreshPath(v interface{}, k string) (ws []string, es []error) {
	value, ok := v.(string)
	if !ok {
		es = append(es, fmt.Errorf("expected type of %q to be string", k))
		return
	}
	if length := utf8.RuneCountInString(value); length < 1 || length > 1023 {
		es = append(es, fmt.Errorf("expected length of %q to be in the range [1, 1023], got %d", k, length))
	}
	if !strings.HasPrefix(value, "/") || !strings.HasSuffix(value, "/") {
		es = append(es, fmt.Errorf("%q must start and end with a slash (/)", k))
	}
	return
}

func resourceAlicloudNasDataFlowCreate(d *schema.ResourceData, meta interface{}) error {
	return resourceAlicloudNasDataFlowCreateWithContext(context.Background(), d, meta)
}

func resourceAlicloudNasDataFlowCreateContext(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if err := resourceAlicloudNasDataFlowCreateWithContext(ctx, d, meta); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceAlicloudNasDataFlowCreateWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	if err := rejectNasDataFlowDryRun(d); err != nil {
		return err
	}
	client := meta.(*client.AliyunClient)
	action := "CreateDataFlow"
	request := make(map[string]interface{})
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	request["FileSystemId"] = d.Get("file_system_id")
	if v, ok := d.GetOk("fset_id"); ok {
		request["FsetId"] = v
	}
	if v, ok := d.GetOk("source_security_type"); ok {
		request["SourceSecurityType"] = v
	}
	if v, ok := d.GetOk("source_storage_path"); ok {
		request["SourceStoragePath"] = v
	}
	if v, ok := d.GetOk("file_system_path"); ok {
		request["FileSystemPath"] = v
	}
	autoRefreshs := make([]map[string]interface{}, 0)
	if v, ok := d.GetOk("auto_refresh"); ok {
		autoRefreshs = expandNasDataFlowAutoRefreshs(v.(*schema.Set).List())
	}
	if err := nasDataFlowValidateAutoRefreshOptionsApply(d, len(autoRefreshs)); err != nil {
		return err
	}
	if err := nasDataFlowValidateResolvedAutoRefreshPaths(d); err != nil {
		return err
	}
	if len(autoRefreshs) > 0 {
		request["AutoRefreshs"] = autoRefreshs
		// The service only keeps the policy and interval while auto refresh
		// directories exist, so they are sent together with the directories.
		if v, ok := d.GetOk("auto_refresh_policy"); ok {
			request["AutoRefreshPolicy"] = v
		}
		if v, ok := d.GetOk("auto_refresh_interval"); ok {
			request["AutoRefreshInterval"] = v
		}
	}
	if v, ok := request["SourceStoragePath"]; ok && fmt.Sprint(v) != "" && !strings.HasPrefix(fmt.Sprint(request["FileSystemId"]), "bmcpfs-") {
		return fmt.Errorf("source_storage_path is only supported for CPFS for LINGJUN (bmcpfs-) file systems")
	}
	if strings.HasPrefix(fmt.Sprint(request["FileSystemId"]), "bmcpfs-") {
		if _, ok := request["FileSystemPath"]; !ok {
			return fmt.Errorf("file_system_path is required when file_system_id is a CPFS for LINGJUN (bmcpfs-) file system")
		}
		if _, ok := request["SourceStoragePath"]; !ok {
			return fmt.Errorf("source_storage_path is required when file_system_id is a CPFS for LINGJUN (bmcpfs-) file system")
		}
	} else {
		if _, ok := request["FsetId"]; !ok {
			return fmt.Errorf("fset_id is required when file_system_id is a CPFS file system")
		}
		if v, ok := d.GetOk("throughput"); !ok || v.(int) == 0 {
			return fmt.Errorf("throughput is required when file_system_id is a CPFS file system")
		}
	}
	request["SourceStorage"] = d.Get("source_storage")
	if v, ok := d.GetOk("throughput"); ok {
		request["Throughput"] = v
	}
	request["ClientToken"] = helper.BuildClientToken("CreateDataFlow")

	opCtx, cancel := context.WithTimeout(ctx, d.Timeout(schema.TimeoutCreate))
	defer cancel()
	deadline, _ := opCtx.Deadline()
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), nasDataFlowWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return client.RpcPostWithContext(opCtx, "NAS", "2017-06-26", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_nas_data_flow", action, errs.AlibabaCloudSdkGoERROR)
	}

	dataFlowId := ""
	if v := response["DataFlowId"]; v != nil {
		dataFlowId = strings.TrimSpace(fmt.Sprint(v))
	}
	if dataFlowId == "" {
		return errs.WrapErrorf(fmt.Errorf("CreateDataFlow response does not contain a DataFlowId"), errs.DefaultErrorMsg, "alicloud_nas_data_flow", action, errs.AlibabaCloudSdkGoERROR)
	}
	d.SetId(fmt.Sprint(request["FileSystemId"], ":", dataFlowId))
	nasService := NasService{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, time.Until(deadline), 5*time.Second, nasService.NasDataFlowStateRefreshFuncWithContext(opCtx, d.Id(), nasDataFlowWaitFailStates))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAlicloudNasDataFlowReadWithContext(opCtx, d, meta)
}
func resourceAlicloudNasDataFlowReadContext(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if err := resourceAlicloudNasDataFlowReadWithContext(ctx, d, meta); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceAlicloudNasDataFlowRead(d *schema.ResourceData, meta interface{}) error {
	return resourceAlicloudNasDataFlowReadWithContext(context.Background(), d, meta)
}

func resourceAlicloudNasDataFlowReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	nasService := NasService{client}
	object, err := nasService.DescribeNasDataFlowWithContext(ctx, d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_nas_data_flow nasService.DescribeNasDataFlow Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("data_flow_id", object["DataFlowId"])
	d.Set("file_system_id", object["FileSystemId"])
	d.Set("description", object["Description"])
	d.Set("fset_id", object["FsetId"])
	d.Set("source_security_type", object["SourceSecurityType"])
	d.Set("source_storage", object["SourceStorage"])
	sourceStoragePath := ""
	if v := object["SourceStoragePath"]; v != nil {
		sourceStoragePath = fmt.Sprint(v)
	}
	d.Set("source_storage_path", sourceStoragePath)
	fileSystemPath := ""
	if v := object["FileSystemPath"]; v != nil {
		fileSystemPath = fmt.Sprint(v)
	}
	d.Set("file_system_path", fileSystemPath)
	autoRefreshPolicy := ""
	if v := object["AutoRefreshPolicy"]; v != nil {
		autoRefreshPolicy = fmt.Sprint(v)
	}
	if autoRefreshPolicy == "" {
		autoRefreshPolicy = "None"
	}
	d.Set("auto_refresh_policy", autoRefreshPolicy)
	autoRefreshInterval := 0
	if v, ok := object["AutoRefreshInterval"]; ok && v != nil && fmt.Sprint(v) != "" {
		autoRefreshInterval, err = convert.FormatInt(v)
		if err != nil {
			return err
		}
	}
	if autoRefreshInterval == 0 {
		autoRefreshInterval = 10
	}
	d.Set("auto_refresh_interval", autoRefreshInterval)
	if autoRefresh, err := jsonpath.Get("$.AutoRefresh.AutoRefresh", object); err == nil {
		if items, ok := autoRefresh.([]interface{}); ok {
			refreshPaths := make([]map[string]interface{}, 0, len(items))
			for _, item := range items {
				if itemMap, ok := item.(map[string]interface{}); ok && itemMap["RefreshPath"] != nil && fmt.Sprint(itemMap["RefreshPath"]) != "" {
					refreshPaths = append(refreshPaths, map[string]interface{}{
						"refresh_path": fmt.Sprint(itemMap["RefreshPath"]),
					})
				}
			}
			d.Set("auto_refresh", refreshPaths)
		} else {
			d.Set("auto_refresh", nil)
		}
	} else {
		d.Set("auto_refresh", nil)
	}
	d.Set("status", object["Status"])
	if v := object["Throughput"]; v != nil && fmt.Sprint(v) != "" {
		throughputVal, formatErr := convert.FormatInt(v)
		if formatErr != nil {
			return formatErr
		}
		// bmcpfs responses omit this CPFS-only field. Preserve the prior value
		// instead of materializing an invalid zero that a later update could send.
		if throughputVal != 0 {
			d.Set("throughput", throughputVal)
		}
	}
	return nil
}
func resourceAlicloudNasDataFlowUpdate(d *schema.ResourceData, meta interface{}) error {
	return resourceAlicloudNasDataFlowUpdateWithContext(context.Background(), d, meta)
}

func resourceAlicloudNasDataFlowUpdateContext(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if err := resourceAlicloudNasDataFlowUpdateWithContext(ctx, d, meta); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceAlicloudNasDataFlowUpdateWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) (err error) {
	if err := rejectNasDataFlowDryRun(d); err != nil {
		return err
	}
	client := meta.(*client.AliyunClient)
	rawConfig := d.GetRawConfig()
	if rawConfig.IsKnown() && !rawConfig.IsNull() && rawConfig.Type().IsObjectType() {
		// Plan-time unknown values are resolved before Update. Enforce the same
		// CPFS conditional requirement before any unrelated write can succeed.
		if err := nasDataFlowValidateCpfsRequiredFields(rawConfig); err != nil {
			return err
		}
	}
	nasService := NasService{client}
	var response map[string]interface{}
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	opCtx, cancel := context.WithTimeout(ctx, d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	deadline, _ := opCtx.Deadline()
	d.Partial(true)

	targetStatus := ""
	if d.HasChange("status") {
		targetStatus = d.Get("status").(string)
	}
	autoRefreshChanged := d.HasChange("auto_refresh") || d.HasChange("auto_refresh_policy") || d.HasChange("auto_refresh_interval")
	if autoRefreshChanged {
		_, newRaw := d.GetChange("auto_refresh")
		newRefreshPathCount := len(nasDataFlowAutoRefreshPaths(newRaw))
		if validateErr := nasDataFlowValidateAutoRefreshOptionsApply(d, newRefreshPathCount); validateErr != nil {
			return validateErr
		}
		if validateErr := nasDataFlowValidateResolvedAutoRefreshPaths(d); validateErr != nil {
			return validateErr
		}
	}

	update := false
	modifyDataFlowReq := map[string]interface{}{
		"DataFlowId":   parts[1],
		"FileSystemId": parts[0],
	}
	if d.HasChange("description") {
		update = true
		if v, ok := d.GetOk("description"); ok {
			modifyDataFlowReq["Description"] = v
		}
	}
	if d.HasChange("throughput") {
		// Removing throughput from bmcpfs configuration preserves the remote
		// value. ModifyDataFlow rejects the SDK zero value for an omitted int.
		if v, ok := d.GetOk("throughput"); ok {
			update = true
			modifyDataFlowReq["Throughput"] = v
		}
	}
	if update {
		action := "ModifyDataFlow"
		modifyDataFlowReq["ClientToken"] = helper.BuildClientToken("ModifyDataFlow")
		response, err = helper.RetryWithPolicy(opCtx, time.Until(deadline), nasDataFlowWritePolicy(), func() (map[string]interface{}, error) {
			if ctxErr := opCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return client.RpcPostWithContext(opCtx, "NAS", "2017-06-26", action, nil, modifyDataFlowReq)
		})
		logs.AddDebug(action, response, modifyDataFlowReq)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		// ModifyDataFlow keeps the status the flow already had (a stopped flow
		// stays Stopped after the modification converges), so wait for either
		// stable status instead of requiring Running.
		if err := waitNasDataFlowStable(opCtx, deadline, nasService, d.Id()); err != nil {
			return err
		}
	}

	// Observed Stopped ModifyDataFlowAutoRefresh and CancelDataFlowAutoRefresh
	// calls can be rejected with OperationDenied.InvalidDataFlowState, so all
	// auto refresh changes temporarily start the flow and restore it afterwards.
	restoreStopped := false
	defer func() {
		if !restoreStopped {
			return
		}
		// Rollback uses its own bounded deadline covering the status read and
		// StopDataFlow, which typically takes 2 to 5 minutes.
		restoreCtx, restoreCancel := context.WithTimeout(context.Background(), 11*time.Minute)
		defer restoreCancel()
		restoreDeadline, _ := restoreCtx.Deadline()
		// A start request that failed before the flow changed leaves it Stopped;
		// StopDataFlow only accepts a Running flow, so only stop when needed.
		if object, describeErr := nasService.DescribeNasDataFlowWithContext(restoreCtx, d.Id()); describeErr == nil && fmt.Sprint(object["Status"]) == "Stopped" {
			return
		}
		if stopErr := updateNasDataFlowStatus(restoreCtx, restoreDeadline, client, nasService, d.Id(), parts, "Stopped"); stopErr != nil {
			if err == nil {
				err = stopErr
			} else {
				err = fmt.Errorf("%v; additionally failed to restore %s to Stopped: %v", err, d.Id(), stopErr)
			}
		}
	}()
	if autoRefreshChanged || targetStatus != "" {
		object, describeErr := nasService.DescribeNasDataFlowWithContext(opCtx, d.Id())
		if describeErr != nil {
			return errs.WrapError(describeErr)
		}
		currentStatus := fmt.Sprint(object["Status"])
		if currentStatus != "Running" && currentStatus != "Stopped" {
			if err := waitNasDataFlowStable(opCtx, deadline, nasService, d.Id()); err != nil {
				return err
			}
			object, describeErr = nasService.DescribeNasDataFlowWithContext(opCtx, d.Id())
			if describeErr != nil {
				return errs.WrapError(describeErr)
			}
			currentStatus = fmt.Sprint(object["Status"])
		}
		startNeeded, restore := nasDataFlowStatusPlan(currentStatus, targetStatus, autoRefreshChanged)
		if restore {
			// Mark before starting so a start request followed by a failed status
			// wait is also rolled back to Stopped.
			restoreStopped = true
		}
		if startNeeded {
			if err := updateNasDataFlowStatus(opCtx, deadline, client, nasService, d.Id(), parts, "Running"); err != nil {
				return err
			}
		}
	}

	if autoRefreshChanged {
		if err := updateNasDataFlowAutoRefresh(opCtx, deadline, d, client, parts[0], parts[1]); err != nil {
			return err
		}
	}

	if targetStatus == "Stopped" || restoreStopped {
		object, describeErr := nasService.DescribeNasDataFlowWithContext(opCtx, d.Id())
		if describeErr != nil {
			return errs.WrapError(describeErr)
		}
		if fmt.Sprint(object["Status"]) != "Stopped" {
			if err := updateNasDataFlowStatus(opCtx, deadline, client, nasService, d.Id(), parts, "Stopped"); err != nil {
				return err
			}
		}
		restoreStopped = false
	}
	d.Partial(false)
	return resourceAlicloudNasDataFlowReadWithContext(opCtx, d, meta)
}

// nasDataFlowStatusPlan reports whether the data flow must be started for an
// explicit Running target or any auto refresh change, and whether it must be
// restored to Stopped afterwards.
func nasDataFlowStatusPlan(currentStatus, targetStatus string, needsAutoRefreshChange bool) (startNeeded, restoreStopped bool) {
	if targetStatus == "Running" && currentStatus != "Running" {
		return true, false
	}
	if needsAutoRefreshChange && currentStatus != "Running" {
		// Restored to Stopped afterwards unless the requested target is Running;
		// an explicit Stopped target is also restored by this flag on failure.
		return true, targetStatus != "Running"
	}
	return false, false
}

// waitNasDataFlowStable waits until the data flow reaches either stable status.
func waitNasDataFlowStable(opCtx context.Context, deadline time.Time, nasService NasService, id string) error {
	stateConf := helper.BuildStateConf([]string{}, []string{"Running", "Stopped"}, time.Until(deadline), 5*time.Second, nasService.NasDataFlowStateRefreshFuncWithContext(opCtx, id, nasDataFlowWaitFailStates))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, id)
	}
	return nil
}

func updateNasDataFlowStatus(opCtx context.Context, deadline time.Time, client *client.AliyunClient, nasService NasService, id string, parts []string, target string) error {
	action := "StartDataFlow"
	if target == "Stopped" {
		action = "StopDataFlow"
	}
	request := map[string]interface{}{
		"DataFlowId":   parts[1],
		"FileSystemId": parts[0],
	}
	request["ClientToken"] = helper.BuildClientToken(action)
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), nasDataFlowWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return client.RpcPostWithContext(opCtx, "NAS", "2017-06-26", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	stateConf := helper.BuildStateConf([]string{}, []string{target}, time.Until(deadline), 5*time.Second, nasService.NasDataFlowStateRefreshFuncWithContext(opCtx, id, nasDataFlowWaitFailStates))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, id)
	}
	return nil
}

func resourceAlicloudNasDataFlowDelete(d *schema.ResourceData, meta interface{}) error {
	return resourceAlicloudNasDataFlowDeleteWithContext(context.Background(), d, meta)
}

func resourceAlicloudNasDataFlowDeleteContext(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if err := resourceAlicloudNasDataFlowDeleteWithContext(ctx, d, meta); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceAlicloudNasDataFlowDeleteWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	if err := rejectNasDataFlowDryRun(d); err != nil {
		return err
	}
	client := meta.(*client.AliyunClient)
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	opCtx, cancel := context.WithTimeout(ctx, d.Timeout(schema.TimeoutDelete))
	defer cancel()
	deadline, _ := opCtx.Deadline()
	action := "DeleteDataFlow"
	request := map[string]interface{}{
		"DataFlowId":   parts[1],
		"FileSystemId": parts[0],
	}
	request["ClientToken"] = helper.BuildClientToken("DeleteDataFlow")
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), nasDataFlowWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return client.RpcPostWithContext(opCtx, "NAS", "2017-06-26", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	nasService := NasService{client}
	stateConf := helper.BuildStateConf([]string{}, []string{}, time.Until(deadline), 5*time.Second, nasService.NasDataFlowStateRefreshFuncWithContext(opCtx, d.Id(), []string{}))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func expandNasDataFlowAutoRefreshs(items []interface{}) []map[string]interface{} {
	entries := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		refreshPath, ok := itemMap["refresh_path"]
		if !ok || refreshPath == nil || fmt.Sprint(refreshPath) == "" {
			continue
		}
		entries = append(entries, map[string]interface{}{
			"RefreshPath": refreshPath,
		})
	}
	return entries
}

func nasDataFlowAutoRefreshPaths(raw interface{}) []string {
	paths := make([]string, 0)
	var items []interface{}
	switch v := raw.(type) {
	case *schema.Set:
		items = v.List()
	case []interface{}:
		items = v
	default:
		return paths
	}
	for _, item := range items {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		refreshPath, ok := itemMap["refresh_path"]
		if !ok || refreshPath == nil || fmt.Sprint(refreshPath) == "" {
			continue
		}
		paths = append(paths, fmt.Sprint(refreshPath))
	}
	return paths
}

func nasDataFlowStringSliceDiff(left, right []string) []string {
	rightSet := make(map[string]struct{}, len(right))
	for _, v := range right {
		rightSet[v] = struct{}{}
	}
	diff := make([]string, 0)
	for _, v := range left {
		if _, ok := rightSet[v]; !ok {
			diff = append(diff, v)
		}
	}
	return diff
}

func nasDataFlowAutoRefreshChanges(oldPaths, newPaths []string) (removed, added []string) {
	return nasDataFlowStringSliceDiff(oldPaths, newPaths), nasDataFlowStringSliceDiff(newPaths, oldPaths)
}

// nasDataFlowApplyChunks splits refresh paths into batches accepted by a single
// ApplyDataFlowAutoRefresh request.
func nasDataFlowApplyChunks(paths []string) [][]string {
	chunks := make([][]string, 0, (len(paths)+nasDataFlowAutoRefreshApplyChunkSize-1)/nasDataFlowAutoRefreshApplyChunkSize)
	for len(paths) > 0 {
		size := len(paths)
		if size > nasDataFlowAutoRefreshApplyChunkSize {
			size = nasDataFlowAutoRefreshApplyChunkSize
		}
		chunks = append(chunks, paths[:size])
		paths = paths[size:]
	}
	return chunks
}

func nasDataFlowRefreshPathsFromObject(object map[string]interface{}) []string {
	paths := make([]string, 0)
	raw, err := jsonpath.Get("$.AutoRefresh.AutoRefresh", object)
	if err != nil {
		return paths
	}
	items, ok := raw.([]interface{})
	if !ok {
		return paths
	}
	for _, item := range items {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if refreshPath, ok := itemMap["RefreshPath"]; ok && refreshPath != nil && fmt.Sprint(refreshPath) != "" {
			paths = append(paths, fmt.Sprint(refreshPath))
		}
	}
	return paths
}

func updateNasDataFlowAutoRefresh(opCtx context.Context, deadline time.Time, d *schema.ResourceData, client *client.AliyunClient, fileSystemId, dataFlowId string) error {
	oldRaw, newRaw := d.GetChange("auto_refresh")
	oldPaths := nasDataFlowAutoRefreshPaths(oldRaw)
	newPaths := nasDataFlowAutoRefreshPaths(newRaw)
	removed, added := nasDataFlowAutoRefreshChanges(oldPaths, newPaths)
	policyChanged := d.HasChange("auto_refresh_policy") || d.HasChange("auto_refresh_interval")

	baseRequest := map[string]interface{}{
		"FileSystemId": fileSystemId,
		"DataFlowId":   dataFlowId,
	}

	nasService := NasService{client}
	waitForStable := func() error {
		return waitNasDataFlowStable(opCtx, deadline, nasService, d.Id())
	}
	for _, refreshPath := range removed {
		action := "CancelDataFlowAutoRefresh"
		request := make(map[string]interface{}, len(baseRequest)+2)
		for k, v := range baseRequest {
			request[k] = v
		}
		request["RefreshPath"] = refreshPath
		request["ClientToken"] = helper.BuildClientToken(action)
		response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), nasDataFlowWritePolicy(), func() (map[string]interface{}, error) {
			if ctxErr := opCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return client.RpcPostWithContext(opCtx, "NAS", "2017-06-26", action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			// The directory is already absent on the server: removal converged.
			if !errs.IsExpectedErrors(err, []string{"InvalidRefreshPath.NotFound"}) {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			log.Printf("[DEBUG] CancelDataFlowAutoRefresh: refresh path %q is already absent on %s, treating as converged", refreshPath, d.Id())
		}
		// Each cancel moves the data flow into a transient state; wait before
		// the next cancel or the following apply/modify call.
		if err := waitForStable(); err != nil {
			return err
		}
	}

	applied := false
	if len(added) > 0 {
		pending := append([]string(nil), added...)
		for len(pending) > 0 {
			action := "ApplyDataFlowAutoRefresh"
			// A single ApplyDataFlowAutoRefresh request accepts at most 5
			// refresh paths while the resource allows up to 10 directories, so
			// larger additions are sent in batches.
			chunk := nasDataFlowApplyChunks(pending)[0]
			chunkSize := len(chunk)
			request := make(map[string]interface{}, len(baseRequest)+4)
			for k, v := range baseRequest {
				request[k] = v
			}
			entries := make([]map[string]interface{}, 0, len(chunk))
			for _, refreshPath := range chunk {
				entries = append(entries, map[string]interface{}{"RefreshPath": refreshPath})
			}
			request["AutoRefreshs"] = entries
			// The service only keeps the policy/interval while auto refresh
			// directories exist, so the write always carries the current values.
			request["AutoRefreshPolicy"] = d.Get("auto_refresh_policy")
			request["AutoRefreshInterval"] = d.Get("auto_refresh_interval")
			request["ClientToken"] = helper.BuildClientToken(action)
			response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), nasDataFlowWritePolicy(), func() (map[string]interface{}, error) {
				if ctxErr := opCtx.Err(); ctxErr != nil {
					return nil, ctxErr
				}
				return client.RpcPostWithContext(opCtx, "NAS", "2017-06-26", action, nil, request)
			})
			logs.AddDebug(action, response, request)
			if err == nil {
				applied = true
				pending = pending[chunkSize:]
				if len(pending) > 0 {
					if err := waitForStable(); err != nil {
						return err
					}
				}
				continue
			}
			// A directory that already exists on the server converged; re-read
			// the server state and apply only the paths that are still missing.
			if !errs.IsExpectedErrors(err, []string{"InvalidRefreshPath.AlreadyExist"}) {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			object, describeErr := nasService.DescribeNasDataFlowWithContext(opCtx, d.Id())
			if describeErr != nil {
				return errs.WrapError(describeErr)
			}
			remaining := nasDataFlowStringSliceDiff(pending, nasDataFlowRefreshPathsFromObject(object))
			if len(remaining) == len(pending) {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			pending = remaining
		}
	}

	if !applied && policyChanged && len(newPaths) > 0 {
		action := "ModifyDataFlowAutoRefresh"
		request := make(map[string]interface{}, len(baseRequest)+3)
		for k, v := range baseRequest {
			request[k] = v
		}
		// The service only keeps the policy/interval while auto refresh
		// directories exist, so the write always carries the current values.
		request["AutoRefreshPolicy"] = d.Get("auto_refresh_policy")
		request["AutoRefreshInterval"] = d.Get("auto_refresh_interval")
		request["ClientToken"] = helper.BuildClientToken(action)
		response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), nasDataFlowWritePolicy(), func() (map[string]interface{}, error) {
			if ctxErr := opCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return client.RpcPostWithContext(opCtx, "NAS", "2017-06-26", action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return waitForStable()
}

// nasDataFlowCustomizeDiff rejects an empty auto_refresh block (no
// refresh_path), whose element would be silently dropped by expand/Read, and
// clears the prior directories for an explicit empty auto_refresh collection
// even though the attribute is Optional+Computed.
func nasDataFlowCustomizeDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	raw := d.GetRawConfig()
	if raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() {
		return nil
	}
	if err := nasDataFlowValidateCpfsRequiredFields(raw); err != nil {
		return err
	}

	if raw.Type().HasAttribute("source_storage_path") && raw.Type().HasAttribute("file_system_id") {
		sourceStoragePath := raw.GetAttr("source_storage_path")
		fileSystemId := raw.GetAttr("file_system_id")
		if sourceStoragePath.IsKnown() && !sourceStoragePath.IsNull() && strings.TrimSpace(sourceStoragePath.AsString()) != "" &&
			fileSystemId.IsKnown() && !fileSystemId.IsNull() && !strings.HasPrefix(fileSystemId.AsString(), "bmcpfs-") {
			return fmt.Errorf("source_storage_path is only supported for CPFS for LINGJUN (bmcpfs-) file systems")
		}
		if fileSystemId.IsKnown() && !fileSystemId.IsNull() && strings.HasPrefix(fileSystemId.AsString(), "bmcpfs-") {
			rawState := d.GetRawState()
			for _, attr := range []string{"file_system_path", "source_storage_path"} {
				if !raw.Type().HasAttribute(attr) {
					continue
				}
				value := raw.GetAttr(attr)
				if !value.IsKnown() {
					// The value is only resolved during apply (for example a
					// reference to another resource); Create validates the
					// resolved value.
					continue
				}
				if !value.IsNull() && strings.TrimSpace(value.AsString()) != "" {
					continue
				}
				// Optional+Computed attributes may carry their value in prior state.
				if !rawState.IsNull() && rawState.IsKnown() && rawState.Type().IsObjectType() && rawState.Type().HasAttribute(attr) {
					stateValue := rawState.GetAttr(attr)
					if stateValue.IsKnown() && !stateValue.IsNull() && strings.TrimSpace(stateValue.AsString()) != "" {
						continue
					}
				}
				return fmt.Errorf("%s is required when file_system_id is a CPFS for LINGJUN (bmcpfs-) file system", attr)
			}
		}
	}

	if !raw.Type().HasAttribute("auto_refresh") {
		return nil
	}
	rawAutoRefresh := raw.GetAttr("auto_refresh")
	rawState := d.GetRawState()
	if rawAutoRefresh.IsKnown() && !rawAutoRefresh.IsNull() && rawAutoRefresh.CanIterateElements() {
		if rawAutoRefresh.LengthInt() > 0 {
			for it := rawAutoRefresh.ElementIterator(); it.Next(); {
				_, elem := it.Element()
				if !elem.IsKnown() || elem.IsNull() || !elem.Type().IsObjectType() || !elem.Type().HasAttribute("refresh_path") {
					continue
				}
				refreshPath := elem.GetAttr("refresh_path")
				if refreshPath.IsNull() || (refreshPath.IsKnown() && strings.TrimSpace(refreshPath.AsString()) == "") {
					return fmt.Errorf("auto_refresh.refresh_path must be set for each auto_refresh block")
				}
			}
		} else {
			// An explicit empty auto_refresh collection clears the prior directories
			// even though the attribute is Optional+Computed.
			if !rawState.IsNull() && rawState.IsKnown() && rawState.Type().IsObjectType() && rawState.Type().HasAttribute("auto_refresh") {
				stateRefresh := rawState.GetAttr("auto_refresh")
				if !stateRefresh.IsNull() && stateRefresh.IsKnown() && stateRefresh.CanIterateElements() && stateRefresh.LengthInt() > 0 {
					if err := d.SetNew("auto_refresh", []interface{}{}); err != nil {
						return err
					}
				}
			}
		}
	}
	if err := nasDataFlowValidateAutoRefreshOptions(raw, rawState); err != nil {
		return err
	}
	// The service drops the policy and interval once no directory exists. Plan
	// the normalized defaults for values left unset in the configuration so the
	// planned state matches the read-back state.
	if dirCount, known := nasDataFlowRawAutoRefreshDirCount(raw, rawState); known && dirCount == 0 {
		if err := nasDataFlowPlanDefaultAutoRefreshOptions(d, raw, rawState); err != nil {
			return err
		}
	}
	return nil
}

func nasDataFlowValidateCpfsRequiredFields(raw cty.Value) error {
	if !raw.Type().HasAttribute("file_system_id") {
		return nil
	}
	fileSystemId := raw.GetAttr("file_system_id")
	if !fileSystemId.IsKnown() || fileSystemId.IsNull() || strings.HasPrefix(fileSystemId.AsString(), "bmcpfs-") {
		return nil
	}
	if raw.Type().HasAttribute("fset_id") {
		value := raw.GetAttr("fset_id")
		if value.IsKnown() && (value.IsNull() || strings.TrimSpace(value.AsString()) == "") {
			return fmt.Errorf("fset_id is required when file_system_id is a CPFS file system")
		}
	}
	if raw.Type().HasAttribute("throughput") {
		value := raw.GetAttr("throughput")
		if value.IsKnown() && value.IsNull() {
			return fmt.Errorf("throughput is required when file_system_id is a CPFS file system")
		}
		if value.IsKnown() && !value.IsNull() {
			number, _ := value.AsBigFloat().Int64()
			if number == 0 {
				return fmt.Errorf("throughput is required when file_system_id is a CPFS file system")
			}
		}
	}
	return nil
}

// nasDataFlowRawAutoRefreshDirCount returns the number of auto refresh
// directories in the planned configuration; an omitted auto_refresh keeps the
// directories recorded in prior state because the attribute is
// Optional+Computed.
func nasDataFlowRawAutoRefreshDirCount(raw, rawState cty.Value) (int, bool) {
	if !raw.Type().IsObjectType() || !raw.Type().HasAttribute("auto_refresh") {
		return 0, true
	}
	rawAutoRefresh := raw.GetAttr("auto_refresh")
	switch {
	case rawAutoRefresh.IsNull():
		if !rawState.IsNull() && rawState.IsKnown() && rawState.Type().IsObjectType() && rawState.Type().HasAttribute("auto_refresh") {
			stateRefresh := rawState.GetAttr("auto_refresh")
			if stateRefresh.IsKnown() && !stateRefresh.IsNull() && stateRefresh.CanIterateElements() {
				return stateRefresh.LengthInt(), true
			}
		}
		return 0, true
	case rawAutoRefresh.IsKnown() && rawAutoRefresh.CanIterateElements():
		return rawAutoRefresh.LengthInt(), true
	default:
		return 0, false
	}
}

func nasDataFlowPlanDefaultAutoRefreshOptions(d *schema.ResourceDiff, raw, rawState cty.Value) error {
	if rawState.IsNull() || !rawState.IsKnown() || !rawState.Type().IsObjectType() {
		return nil
	}
	if raw.Type().HasAttribute("auto_refresh_policy") && rawState.Type().HasAttribute("auto_refresh_policy") {
		policy := raw.GetAttr("auto_refresh_policy")
		statePolicy := rawState.GetAttr("auto_refresh_policy")
		if policy.IsNull() && statePolicy.IsKnown() && !statePolicy.IsNull() && statePolicy.AsString() != "" && statePolicy.AsString() != "None" {
			if err := d.SetNew("auto_refresh_policy", "None"); err != nil {
				return err
			}
		}
	}
	if raw.Type().HasAttribute("auto_refresh_interval") && rawState.Type().HasAttribute("auto_refresh_interval") {
		interval := raw.GetAttr("auto_refresh_interval")
		stateInterval := rawState.GetAttr("auto_refresh_interval")
		if interval.IsNull() && stateInterval.IsKnown() && !stateInterval.IsNull() {
			if value, _ := stateInterval.AsBigFloat().Int64(); value != 0 && value != 10 {
				if err := d.SetNew("auto_refresh_interval", 10); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// nasDataFlowValidateAutoRefreshOptions rejects a non-default auto refresh
// policy or interval when the resource has no auto refresh directory, because
// the service only keeps these settings while directories exist. Unknown
// values are left for apply, where the resolved configuration is checked.
func nasDataFlowValidateAutoRefreshOptions(raw, rawState cty.Value) error {
	var offending []string
	if raw.Type().IsObjectType() && raw.Type().HasAttribute("auto_refresh_policy") {
		policy := raw.GetAttr("auto_refresh_policy")
		if policy.IsKnown() && !policy.IsNull() && strings.TrimSpace(policy.AsString()) != "" && policy.AsString() != "None" {
			offending = append(offending, "auto_refresh_policy")
		}
	}
	if raw.Type().IsObjectType() && raw.Type().HasAttribute("auto_refresh_interval") {
		interval := raw.GetAttr("auto_refresh_interval")
		if interval.IsKnown() && !interval.IsNull() {
			if value, _ := interval.AsBigFloat().Int64(); value != 10 {
				offending = append(offending, "auto_refresh_interval")
			}
		}
	}
	if len(offending) == 0 {
		return nil
	}
	dirCount, known := nasDataFlowRawAutoRefreshDirCount(raw, rawState)
	if !known || dirCount > 0 {
		return nil
	}
	return fmt.Errorf("%s requires at least one auto_refresh directory: the service only keeps auto refresh policy and interval while auto refresh directories exist", strings.Join(offending, " and "))
}

// nasDataFlowValidateResolvedAutoRefreshPaths rejects an auto_refresh element
// whose refresh_path resolved to an empty value during apply; the plan-time
// check skips unknown values, so the resolved configuration is checked here
// before any request (or any directory removal) is issued.
func nasDataFlowValidateResolvedAutoRefreshPaths(d *schema.ResourceData) error {
	raw := d.GetRawConfig()
	if raw.IsKnown() && !raw.IsNull() && raw.Type().IsObjectType() && raw.Type().HasAttribute("auto_refresh") {
		v := raw.GetAttr("auto_refresh")
		if v.IsKnown() && !v.IsNull() && v.CanIterateElements() {
			for it := v.ElementIterator(); it.Next(); {
				_, elem := it.Element()
				if !elem.IsKnown() || elem.IsNull() || !elem.Type().IsObjectType() || !elem.Type().HasAttribute("refresh_path") {
					continue
				}
				refreshPath := elem.GetAttr("refresh_path")
				if !refreshPath.IsKnown() {
					continue
				}
				if refreshPath.IsNull() || strings.TrimSpace(refreshPath.AsString()) == "" {
					return fmt.Errorf("auto_refresh.refresh_path must be set for each auto_refresh block")
				}
			}
		}
		return nil
	}
	// No raw configuration (direct unit use): validate the resolved set.
	if v, ok := d.GetOk("auto_refresh"); ok {
		if set, ok := v.(*schema.Set); ok {
			for _, item := range set.List() {
				itemMap, ok := item.(map[string]interface{})
				if !ok {
					continue
				}
				refreshPath, exists := itemMap["refresh_path"]
				if !exists || refreshPath == nil || strings.TrimSpace(fmt.Sprint(refreshPath)) == "" {
					return fmt.Errorf("auto_refresh.refresh_path must be set for each auto_refresh block")
				}
			}
		}
	}
	return nil
}

// nasDataFlowValidateAutoRefreshOptionsApply performs the same check as
// nasDataFlowValidateAutoRefreshOptions after unknown values are resolved for
// apply, so a value that was unknown at plan time is still checked against the
// resolved configuration.
func nasDataFlowValidateAutoRefreshOptionsApply(d *schema.ResourceData, dirCount int) error {
	if dirCount > 0 {
		return nil
	}
	var offending []string
	add := func(name string) {
		for _, existing := range offending {
			if existing == name {
				return
			}
		}
		offending = append(offending, name)
	}
	raw := d.GetRawConfig()
	if raw.IsKnown() && !raw.IsNull() && raw.Type().IsObjectType() {
		if raw.Type().HasAttribute("auto_refresh_policy") {
			policy := raw.GetAttr("auto_refresh_policy")
			if policy.IsKnown() && !policy.IsNull() && strings.TrimSpace(policy.AsString()) != "" && policy.AsString() != "None" {
				add("auto_refresh_policy")
			}
		}
		if raw.Type().HasAttribute("auto_refresh_interval") {
			interval := raw.GetAttr("auto_refresh_interval")
			if interval.IsKnown() && !interval.IsNull() {
				if value, _ := interval.AsBigFloat().Int64(); value != 0 && value != 10 {
					add("auto_refresh_interval")
				}
			}
		}
		// Values inherited from prior state while the configuration leaves them
		// unset (for example when auto_refresh resolved to an empty set): once
		// the last directory is gone the service drops them, so the resolved
		// values must already be the defaults.
		if v, ok := d.GetOk("auto_refresh_policy"); ok {
			if policy := fmt.Sprint(v); policy != "" && policy != "None" {
				add("auto_refresh_policy")
			}
		}
		if v, ok := d.GetOk("auto_refresh_interval"); ok {
			if value, err := convert.FormatInt(v); err == nil && value != 0 && value != 10 {
				add("auto_refresh_interval")
			}
		}
	} else {
		// No raw configuration (direct unit use): fall back to resolved values.
		if v, ok := d.GetOk("auto_refresh_policy"); ok {
			if policy := fmt.Sprint(v); policy != "" && policy != "None" {
				add("auto_refresh_policy")
			}
		}
		if v, ok := d.GetOk("auto_refresh_interval"); ok {
			if value, err := convert.FormatInt(v); err == nil && value != 0 && value != 10 {
				add("auto_refresh_interval")
			}
		}
	}
	if len(offending) == 0 {
		return nil
	}
	return fmt.Errorf("%s requires at least one auto_refresh directory: the service only keeps auto refresh policy and interval while auto refresh directories exist", strings.Join(offending, " and "))
}
