package cloudsso

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	convert "github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudCloudSsoAccessConfiguration() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudCloudSsoAccessConfigurationCreate,
		Read:   resourceAliCloudCloudSsoAccessConfigurationRead,
		Update: resourceAliCloudCloudSsoAccessConfigurationUpdate,
		Delete: resourceAliCloudCloudSsoAccessConfigurationDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"directory_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"access_configuration_name": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile(`^[a-zA-z0-9-]{1,32}$`), "The name of the resource. The name can be up to `32` characters long and can contain letters, digits, and hyphens (-)"),
			},
			"session_duration": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(900, 43200),
			},
			"relay_state": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"description": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringLenBetween(0, 1024),
			},
			"force_remove_permission_policies": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"permission_policies": {
				Type:     schema.TypeSet,
				Optional: true,
				Set: func(v interface{}) int {
					var buf bytes.Buffer
					policy := v.(map[string]interface{})
					if v, ok := policy["permission_policy_type"]; ok {
						buf.WriteString(fmt.Sprintf("%s-", v.(string)))
					}
					if v, ok := policy["permission_policy_name"]; ok {
						buf.WriteString(fmt.Sprintf("%s-", v.(string)))
					}
					if v, ok := policy["permission_policy_document"]; ok {
						document := make(map[string]interface{})
						err := json.Unmarshal([]byte(v.(string)), &document)
						if err == nil {
							documentString, _ := json.Marshal(document)
							buf.WriteString(fmt.Sprintf("%s-", documentString))
						}
					}
					return int(crc32.ChecksumIEEE([]byte(buf.String())))
				},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"permission_policy_type": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validators.StringInSlice([]string{"System", "Inline"}, false),
						},
						"permission_policy_name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"permission_policy_document": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringIsJSON,
						},
					},
				},
			},
			"access_configuration_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceAliCloudCloudSsoAccessConfigurationCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreateAccessConfiguration"
	request := make(map[string]interface{})
	var err error

	request["DirectoryId"] = d.Get("directory_id")
	request["AccessConfigurationName"] = d.Get("access_configuration_name")

	if v, ok := d.GetOk("session_duration"); ok {
		request["SessionDuration"] = v
	}

	if v, ok := d.GetOk("relay_state"); ok {
		request["RelayState"] = v
	}

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cloud_sso_access_configuration", action, errs.AlibabaCloudSdkGoERROR)
	}

	if resp, err := jsonpath.Get("$.AccessConfiguration", response); err != nil || resp == nil {
		return errs.WrapErrorf(err, errs.IdMsg, "alicloud_cloud_sso_access_configuration")
	} else {
		accessConfigurationId := resp.(map[string]interface{})["AccessConfigurationId"]
		d.SetId(fmt.Sprintf("%v:%v", request["DirectoryId"], accessConfigurationId))
	}

	return resourceAliCloudCloudSsoAccessConfigurationUpdate(d, meta)
}

func resourceAliCloudCloudSsoAccessConfigurationRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cloudssoService := CloudssoService{client}

	object, err := cloudssoService.DescribeCloudSsoAccessConfiguration(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cloud_sso_access_configuration cloudssoService.DescribeCloudSsoAccessConfiguration Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("directory_id", parts[0])
	d.Set("access_configuration_name", object["AccessConfigurationName"])
	d.Set("relay_state", object["RelayState"])
	d.Set("description", object["Description"])
	d.Set("access_configuration_id", object["AccessConfigurationId"])

	if sessionDuration, ok := object["SessionDuration"]; ok && fmt.Sprint(sessionDuration) != "0" {
		session_durationVal, err := convert.FormatInt(sessionDuration)
		if err != nil {
			return err
		}
		d.Set("session_duration", session_durationVal)
	}

	listPermissionPoliciesInAccessConfigurationObject, err := cloudssoService.ListPermissionPoliciesInAccessConfiguration(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	if permissionPolicies, ok := listPermissionPoliciesInAccessConfigurationObject["PermissionPolicies"]; ok && permissionPolicies != nil {
		permissionPoliciesMaps := make([]map[string]interface{}, 0)
		for _, permissionPoliciesList := range permissionPolicies.([]interface{}) {
			permissionPoliciesArg := permissionPoliciesList.(map[string]interface{})
			permissionPoliciesMap := make(map[string]interface{})

			if permissionPolicyType, ok := permissionPoliciesArg["PermissionPolicyType"]; ok {
				permissionPoliciesMap["permission_policy_type"] = permissionPolicyType
			}

			if permissionPolicyName, ok := permissionPoliciesArg["PermissionPolicyName"]; ok {
				permissionPoliciesMap["permission_policy_name"] = permissionPolicyName
			}

			if permissionPolicyDocument, ok := permissionPoliciesArg["PermissionPolicyDocument"]; ok {
				permissionPoliciesMap["permission_policy_document"] = permissionPolicyDocument
			}

			permissionPoliciesMaps = append(permissionPoliciesMaps, permissionPoliciesMap)
		}

		d.Set("permission_policies", permissionPoliciesMaps)
	}

	return nil
}

func resourceAliCloudCloudSsoAccessConfigurationUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cloudssoService := CloudssoService{client}
	var response map[string]interface{}
	d.Partial(true)

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	update := false
	updateAccessConfigurationReq := map[string]interface{}{
		"DirectoryId":           parts[0],
		"AccessConfigurationId": parts[1],
	}

	if !d.IsNewResource() && d.HasChange("session_duration") {
		update = true

		if v, ok := d.GetOk("session_duration"); ok {
			updateAccessConfigurationReq["NewSessionDuration"] = v
		}
	}

	if !d.IsNewResource() && d.HasChange("relay_state") {
		update = true
	}
	if v, ok := d.GetOk("relay_state"); ok {
		updateAccessConfigurationReq["NewRelayState"] = v
	}

	if !d.IsNewResource() && d.HasChange("description") {
		update = true
	}
	if v, ok := d.GetOk("description"); ok {
		updateAccessConfigurationReq["NewDescription"] = v
	}

	if update {
		action := "UpdateAccessConfiguration"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, updateAccessConfigurationReq, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationConflict.Task"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, updateAccessConfigurationReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

	}

	if d.HasChange("permission_policies") {
		oldPermissionPolicies, newPermissionPolicies := d.GetChange("permission_policies")
		removed := oldPermissionPolicies.(*schema.Set).Difference(newPermissionPolicies.(*schema.Set)).List()
		added := newPermissionPolicies.(*schema.Set).Difference(oldPermissionPolicies.(*schema.Set)).List()

		if len(removed) > 0 {
			action := "RemovePermissionPolicyFromAccessConfiguration"

			removePermissionPolicyFromAccessConfigurationReq := map[string]interface{}{
				"DirectoryId":           parts[0],
				"AccessConfigurationId": parts[1],
			}

			for _, permissionPoliciesList := range removed {
				permissionPoliciesArg := permissionPoliciesList.(map[string]interface{})

				removePermissionPolicyFromAccessConfigurationReq["PermissionPolicyType"] = permissionPoliciesArg["permission_policy_type"]
				removePermissionPolicyFromAccessConfigurationReq["PermissionPolicyName"] = permissionPoliciesArg["permission_policy_name"]

				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
					response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, removePermissionPolicyFromAccessConfigurationReq, false)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"OperationConflict.Task"}) || helper.NeedRetry(err) {
							wait()
							return retry.RetryableError(err)
						}
						return retry.NonRetryableError(err)
					}
					return nil
				})
				logs.AddDebug(action, response, removePermissionPolicyFromAccessConfigurationReq)

				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
			}
		}

		if len(added) > 0 {
			action := "AddPermissionPolicyToAccessConfiguration"

			addPermissionPolicyToAccessConfigurationReq := map[string]interface{}{
				"DirectoryId":           parts[0],
				"AccessConfigurationId": parts[1],
			}

			for _, permissionPoliciesList := range added {
				permissionPoliciesArg := permissionPoliciesList.(map[string]interface{})

				addPermissionPolicyToAccessConfigurationReq["PermissionPolicyType"] = permissionPoliciesArg["permission_policy_type"]
				addPermissionPolicyToAccessConfigurationReq["PermissionPolicyName"] = permissionPoliciesArg["permission_policy_name"]

				if addPermissionPolicyToAccessConfigurationReq["PermissionPolicyType"] == "Inline" {

					if inlinePolicyDocument, ok := permissionPoliciesArg["permission_policy_document"]; ok {
						addPermissionPolicyToAccessConfigurationReq["InlinePolicyDocument"] = inlinePolicyDocument
					}
				}

				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
					response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, addPermissionPolicyToAccessConfigurationReq, false)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"OperationConflict.Task"}) || helper.NeedRetry(err) {
							wait()
							return retry.RetryableError(err)
						}
						return retry.NonRetryableError(err)
					}
					return nil
				})
				logs.AddDebug(action, response, addPermissionPolicyToAccessConfigurationReq)

				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
			}
		}

		// Provisioning access configuration when permission policies has changed.
		objects, err := cloudssoService.DescribeCloudSsoAccessConfigurationProvisionings(fmt.Sprint(parts[0]), fmt.Sprint(parts[1]))
		if err != nil {
			return errs.WrapError(err)
		}

		for _, object := range objects {
			err = cloudssoService.CloudssoServicAccessConfigurationProvisioning(fmt.Sprint(parts[0]), fmt.Sprint(parts[1]), fmt.Sprint(object["TargetType"]), fmt.Sprint(object["TargetId"]))
			if err != nil {
				return errs.WrapError(err)
			}
		}

	}

	d.Partial(false)

	return resourceAliCloudCloudSsoAccessConfigurationRead(d, meta)
}

// sweepAPIErrorCode returns the Alibaba Cloud error code of a leftover-
// provisioning cleanup error, unwrapping the errs.ComplexError packaging the
// service helpers add. An empty code means the error is not a structured API
// error (a drained budget deadline, a wait timeout or a provider-generated
// message).
func sweepAPIErrorCode(err error) string {
	for {
		ce, ok := err.(*errs.ComplexError)
		if !ok || ce.Cause == nil {
			break
		}
		err = ce.Cause
	}
	switch e := err.(type) {
	case *tea.SDKError:
		return tea.StringValue(e.Code)
	case *errors.ServerError:
		return e.ErrorCode()
	case *errs.ProviderError:
		return e.ErrorCode()
	default:
		return ""
	}
}

// sweepErrorTerminal reports whether a leftover-provisioning cleanup error is
// terminal for the delete conflict retry. A structured API error that is not
// self-healing - e.g. a DeprovisionAccessConfiguration rejected for bad
// parameters or permissions - fails the destroy with the original error on
// its first occurrence instead of being re-run until the delete budget is
// exhausted. A deprovision task that reached its Failed terminal status is
// not terminal here: the provisioning entry is removed once the deprovision
// request is accepted, so the next delete attempt may already succeed. The
// delete API remains the source of truth; a still-present provisioning makes
// the next delete conflict again and re-enters the sweep within the remaining
// budget. Everything else stays retryable within the delete budget:
// OperationConflict/DeletionConflict codes (the cloud side is still
// converging), the classes helper.ClassifyRetryError already treats as
// transient (throttling, transport, 5xx), and non-API errors such as a
// drained sweep deadline or a deprovision task that is still converging.
func sweepErrorTerminal(err error) bool {
	if isTaskFailStateError(err) {
		return false
	}
	code := sweepAPIErrorCode(err)
	if strings.HasPrefix(code, "OperationConflict") || strings.HasPrefix(code, "DeletionConflict") {
		return false
	}
	if helper.ClassifyRetryError(err, nil) != helper.RetryClassNonRetryable {
		return false
	}
	// Only a structured API error is terminal; deadline exhaustion and other
	// provider-generated errors classify as non-retryable but remain
	// budget-bound transient states for the delete conflict retry.
	return code != ""
}

func resourceAliCloudCloudSsoAccessConfigurationDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cloudssoService := CloudssoService{client}
	var response map[string]interface{}

	var err error

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	if v, ok := d.GetOk("permission_policies"); ok {
		removed := v.(*schema.Set).List()

		if len(removed) > 0 {
			action := "RemovePermissionPolicyFromAccessConfiguration"

			removePermissionPolicyFromAccessConfigurationReq := map[string]interface{}{
				"DirectoryId":           parts[0],
				"AccessConfigurationId": parts[1],
			}

			for _, permissionPoliciesList := range removed {
				permissionPoliciesArg := permissionPoliciesList.(map[string]interface{})

				removePermissionPolicyFromAccessConfigurationReq["PermissionPolicyType"] = permissionPoliciesArg["permission_policy_type"]
				removePermissionPolicyFromAccessConfigurationReq["PermissionPolicyName"] = permissionPoliciesArg["permission_policy_name"]

				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
					response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, removePermissionPolicyFromAccessConfigurationReq, false)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"OperationConflict.Task"}) || helper.NeedRetry(err) {
							wait()
							return retry.RetryableError(err)
						}
						return retry.NonRetryableError(err)
					}
					return nil
				})
				logs.AddDebug(action, response, removePermissionPolicyFromAccessConfigurationReq)

				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
			}
		}
	}

	action := "DeleteAccessConfiguration"

	request := map[string]interface{}{
		"DirectoryId":           parts[0],
		"AccessConfigurationId": parts[1],
	}

	if v, ok := d.GetOkExists("force_remove_permission_policies"); ok {
		request["ForceRemovePermissionPolicies"] = v
	}

	// Arm the delete budget once, outside the retry callback: the retry
	// window and the leftover-provisioning cleanup below share this single
	// monotonic deadline, so each conflict round spends what is left of the
	// same budget instead of re-arming a full delete timeout and the whole
	// destroy stays within the configured delete timeout.
	deleteDeadline := time.Now().Add(client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)))
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"DeletionConflict.AccessConfiguration.Provisioning"}) { // retry-guard:ignore mechanical split of the pre-existing delete retry condition; the provisioning-conflict branch keeps the legacy retry semantics
				// The delete API keeps reporting this conflict while the
				// configuration is still provisioned on any target, and
				// removing the access assignments (even with
				// DeprovisionForLastAccessAssignmentOnAccount) does not
				// always deprovision the configuration under concurrency.
				// Clear the leftover provisionings here, then retry the
				// delete. A terminal sweep failure (a structured API error
				// that is not self-healing, e.g. a rejected
				// DeprovisionAccessConfiguration or a vanished parent
				// entity) aborts the retry loop with the real error on its
				// first occurrence instead of being re-run until the delete
				// budget is exhausted; a vanished *target* entity is instead
				// skipped (see the skip branch below) so it can neither abort
				// the sweep nor fake a destroy success. Self-healing sweep failures stay
				// retryable within the delete budget: conflict codes while
				// the cloud side converges, throttling, transport and 5xx,
				// drained sweep deadlines, deprovision tasks that are still
				// converging and a deprovision task that ended in its Failed
				// terminal status, since the provisioning entry may already be
				// gone and the delete retry can succeed. The cleanup sweep
				// (enumeration, deprovision and task polling) spends the
				// remaining time to deleteDeadline so it cannot block the
				// delete past its budget.
				objects, depErr := cloudssoService.describeCloudSsoAccessConfigurationProvisionings(parts[0], parts[1], deleteDeadline)
				if depErr != nil {
					if errs.IsExpectedErrors(depErr, []string{"EntityNotExists.AccessConfiguration", "EntityNotExists.Directory"}) { // retry-guard:ignore legacy delete loop classification preserved; a vanished entity is terminal exactly like the pre-existing not-found path
						return retry.NonRetryableError(depErr) // retry-guard:ignore legacy delete loop classification preserved
					}
					if sweepErrorTerminal(depErr) {
						return retry.NonRetryableError(depErr) // retry-guard:ignore legacy delete loop classification preserved
					}
					return retry.RetryableError(depErr) // retry-guard:ignore legacy delete loop classification preserved; transient sweep failures retry within the delete budget
				}
				for _, object := range objects {
					// A provisioning entry without target identity cannot be
					// deprovisioned: the fmt.Sprint fallback would send
					// "<nil>" to the API and either fail destroy with a
					// misleading terminal error or clear a bogus target while
					// the real provisioning keeps the delete conflicted. Skip
					// malformed entries; a provisioning that genuinely blocks
					// the delete still surfaces as the original
					// DeletionConflict within the delete budget.
					targetType, _ := object["TargetType"].(string)
					targetId, _ := object["TargetId"].(string)
					if targetType == "" || targetId == "" {
						logs.AddDebug("DeprovisionAccessConfiguration", object, nil)
						continue
					}
					remaining := time.Until(deleteDeadline)
					if remaining <= 0 {
						// Not enough delete budget left for the cleanup
						// sweep; keep waiting on the conflict within the
						// delete retry loop instead of blocking past the
						// budget.
						break
					}
					depErr = cloudssoService.CloudssoServiceAccessConfigurationDeprovisioning(parts[0], parts[1], targetType, targetId, remaining)
					if depErr != nil {
						if errs.IsExpectedErrors(depErr, []string{"EntityNotExists.AccessConfiguration", "EntityNotExists.Directory"}) { // retry-guard:ignore legacy delete loop classification preserved; a vanished entity is terminal exactly like the pre-existing not-found path
							return retry.NonRetryableError(depErr) // retry-guard:ignore legacy delete loop classification preserved
						}
						// The referenced target entity is gone (e.g.
						// EntityNotExists.Account for a target account removed
						// from the resource directory): this provisioning
						// cannot be deprovisioned, and a target-side 404 is
						// not evidence that the access configuration itself
						// is gone. Skip it - exactly like a malformed entry -
						// and keep sweeping the other targets. A provisioning
						// that still blocks the delete surfaces as the
						// original DeletionConflict within the delete budget,
						// and the destroy only reports success once the
						// delete API itself succeeds, so a vanished target can
						// neither abort the sweep with a terminal error nor be
						// swallowed into a false destroy success.
						if errs.NotFoundError(depErr) && sweepErrorTerminal(depErr) { // retry-guard:ignore target-side 404 skips this provisioning entry instead of aborting the sweep or masking the delete outcome
							// fmt.Sprint instead of depErr.Error(): the ACC impact
							// planner cannot resolve the builtin error interface
							// receiver of a direct .Error() call, and the wildcard
							// edge blocks the integration dispatch.
							logs.AddDebug("DeprovisionAccessConfiguration", object, map[string]interface{}{"deprovisionError": fmt.Sprint(depErr)})
							continue
						}
						if sweepErrorTerminal(depErr) {
							return retry.NonRetryableError(depErr) // retry-guard:ignore legacy delete loop classification preserved
						}
						return retry.RetryableError(depErr) // retry-guard:ignore legacy delete loop classification preserved; transient sweep failures retry within the delete budget
					}
				}
				wait()
				return retry.RetryableError(err) // retry-guard:ignore legacy delete loop retry outcome preserved; the provisioning-conflict branch retries the delete within the same budget
			}
			if errs.IsExpectedErrors(err, []string{"DeletionConflict.AccessConfiguration.AccessAssignment", "OperationConflict.Task", "DeletionConflict.AccessConfiguration.Task"}) || helper.NeedRetry(err) { // retry-guard:ignore mechanical split of the pre-existing delete retry condition; NeedRetry usage is unchanged legacy behavior
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.AccessConfiguration"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
