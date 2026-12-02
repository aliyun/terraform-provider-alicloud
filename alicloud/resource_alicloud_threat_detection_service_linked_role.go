package alicloud

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/hashicorp/terraform-plugin-sdk/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
)

func resourceAliCloudThreatDetectionServiceLinkedRole() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudThreatDetectionServiceLinkedRoleCreate,
		Read:   resourceAliCloudThreatDetectionServiceLinkedRoleRead,
		Delete: resourceAliCloudThreatDetectionServiceLinkedRoleDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"role_status": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"service_linked_role": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Default:      "AliyunServiceRoleForSas",
				ValidateFunc: StringInSlice([]string{"AliyunServiceRoleForSas", "AliyunServiceRoleForSasCspm", "AliyunServiceRoleForSasAgentless", "AliyunServiceRoleForOssMfd", "AliyunServiceRoleForAntiRansomwareMssp", "AliyunServiceRoleForSasSecllm", "AliyunServiceRoleForSasAI", "AliyunLogETLRole"}, false),
			},
		},
	}
}

func resourceAliCloudThreatDetectionServiceLinkedRoleCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	action := "CreateServiceLinkedRole"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	roleName := d.Get("service_linked_role").(string)
	request["ServiceLinkedRole"] = roleName
	request["ClientToken"] = buildClientToken(action)

	threatDetectionServiceV2 := ThreatDetectionServiceV2{client}
	if _, checkErr := threatDetectionServiceV2.DescribeThreatDetectionServiceLinkedRole(roleName); checkErr == nil {
		return fmt.Errorf("the service linked role %s already exists, import it with: "+
			"terraform import alicloud_threat_detection_service_linked_role.example %s", roleName, roleName)
	} else if !NotFoundError(checkErr) {
		return WrapErrorf(checkErr, DefaultErrorMsg, "alicloud_threat_detection_service_linked_role", "DescribeServiceLinkedRoleStatus", AlibabaCloudSdkGoERROR)
	}

	wait := incrementalWait(3*time.Second, 5*time.Second)
	err = resource.Retry(d.Timeout(schema.TimeoutCreate), func() *resource.RetryError {
		response, err = client.RpcPost("Sas", "2018-12-03", action, query, request, true)
		if err != nil {
			if IsExpectedErrors(err, []string{"IdempotentRequestInProgress"}) || NeedRetry(err) {
				wait()
				return resource.RetryableError(err)
			}
			return resource.NonRetryableError(err)
		}
		return nil
	})
	addDebug(action, response, request)

	if err != nil {
		return WrapErrorf(err, DefaultErrorMsg, "alicloud_threat_detection_service_linked_role", action, AlibabaCloudSdkGoERROR)
	}

	stateConf := BuildStateConf([]string{}, []string{"true"}, d.Timeout(schema.TimeoutCreate), 5*time.Second,
		threatDetectionServiceV2.DescribeAsyncThreatDetectionServiceLinkedRoleStateRefreshFunc(roleName, response, "$.RoleStatus.Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return WrapErrorf(err, IdMsg, roleName)
	}
	if err := waitThreatDetectionServiceLinkedRoleStatus(threatDetectionServiceV2, roleName, true); err != nil {
		return WrapErrorf(err, IdMsg, roleName)
	}
	d.SetId(roleName)
	return resourceAliCloudThreatDetectionServiceLinkedRoleRead(d, meta)
}

func resourceAliCloudThreatDetectionServiceLinkedRoleRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	threatDetectionServiceV2 := ThreatDetectionServiceV2{client}

	objectRaw, err := threatDetectionServiceV2.DescribeThreatDetectionServiceLinkedRole(d.Id())
	if err != nil {
		if NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_threat_detection_service_linked_role DescribeThreatDetectionServiceLinkedRole Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return WrapError(err)
	}

	d.Set("role_status", objectRaw["Status"])
	d.Set("service_linked_role", d.Id())
	return nil
}

func resourceAliCloudThreatDetectionServiceLinkedRoleDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	action := "DeleteServiceLinkedRole"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RoleName"] = d.Id()

	wait := incrementalWait(3*time.Second, 5*time.Second)
	err = resource.Retry(d.Timeout(schema.TimeoutDelete), func() *resource.RetryError {
		response, err = client.RpcPost("ResourceManager", "2020-03-31", action, query, request, true)
		if err != nil {
			if NeedRetry(err) {
				wait()
				return resource.RetryableError(err)
			}
			return resource.NonRetryableError(err)
		}
		return nil
	})
	addDebug(action, response, request)

	if err != nil {
		if !NotFoundError(err) {
			return WrapErrorf(err, DefaultErrorMsg, d.Id(), action, AlibabaCloudSdkGoERROR)
		}
		if err = waitThreatDetectionServiceLinkedRoleStatus(ThreatDetectionServiceV2{client}, d.Id(), false); err != nil {
			return WrapErrorf(err, "the service linked role %s was already deleted but its status did not settle", d.Id())
		}
		return nil
	}

	deletionTaskId, ok := response["DeletionTaskId"].(string)
	if !ok || deletionTaskId == "" {
		return fmt.Errorf("the %s for %s returned no deletion task id: %v", action, d.Id(), response)
	}
	resourceManagerService := ResourceManagerService{client}
	stateConf := BuildStateConf([]string{}, []string{"SUCCEEDED"}, d.Timeout(schema.TimeoutDelete), 0*time.Second, resourceManagerService.ResourceManagerServiceLinkedRoleStateRefreshFunc(deletionTaskId, []string{"FAILED", "INTERNAL_ERROR"}))
	if _, err := stateConf.WaitForState(); err != nil {
		deletionTask, taskErr := resourceManagerService.GetServiceLinkedRoleDeletionStatus(deletionTaskId)
		if taskErr != nil {
			return WrapErrorf(err, FailedToReachTargetStatusWithError, d.Id(), taskErr)
		}
		return WrapErrorf(err, "%s", serviceLinkedRoleDeletionMessage(d.Id(), deletionTask))
	}

	if err := waitThreatDetectionServiceLinkedRoleStatus(ThreatDetectionServiceV2{client}, d.Id(), false); err != nil {
		return WrapErrorf(err, "the service linked role %s was deleted but its status did not settle", d.Id())
	}
	return nil
}

const serviceLinkedRoleStatusSettleTimeout = 1 * time.Minute

func waitThreatDetectionServiceLinkedRoleStatus(service ThreatDetectionServiceV2, roleName string, enabled bool) error {
	const settleWindow = 10 * time.Second
	var matchedSince time.Time

	wait := incrementalWait(1*time.Second, 3*time.Second)
	return resource.Retry(serviceLinkedRoleStatusSettleTimeout, func() *resource.RetryError {
		_, describeErr := service.DescribeThreatDetectionServiceLinkedRole(roleName)
		switch {
		case describeErr != nil && !NotFoundError(describeErr):
			return resource.NonRetryableError(WrapErrorf(describeErr, DefaultErrorMsg, roleName, "DescribeServiceLinkedRoleStatus", AlibabaCloudSdkGoERROR))
		case describeErr == nil && enabled, describeErr != nil && !enabled:
			if matchedSince.IsZero() {
				matchedSince = time.Now()
			}
			if time.Since(matchedSince) >= settleWindow {
				return nil
			}
		default:
			matchedSince = time.Time{}
		}

		wait()
		return resource.RetryableError(fmt.Errorf("the service linked role %s has not settled to the expected status yet", roleName))
	})
}

func serviceLinkedRoleDeletionMessage(roleName string, deletionTask map[string]interface{}) string {
	reason, _ := deletionTask["Reason"].(map[string]interface{})
	message, _ := reason["Message"].(string)
	usages := serviceLinkedRoleDeletionUsages(deletionTask)

	switch {
	case message != "" && len(usages) > 0:
		return fmt.Sprintf("%s (still used by: %s)", message, strings.Join(usages, ", "))
	case message != "":
		return message
	case len(usages) > 0:
		return fmt.Sprintf("the service linked role %s cannot be deleted because it is still used by %s", roleName, strings.Join(usages, ", "))
	}
	return fmt.Sprintf(FailedToReachTargetStatusWithResponse, roleName, deletionTask)
}

func serviceLinkedRoleDeletionUsages(deletionTask map[string]interface{}) []string {
	reason, _ := deletionTask["Reason"].(map[string]interface{})
	roleUsages, _ := reason["RoleUsages"].(map[string]interface{})

	rawUsages := roleUsages["RoleUsage"]
	usages, ok := rawUsages.([]interface{})
	if !ok && rawUsages != nil {
		usages = []interface{}{rawUsages}
	}

	var resourceIds []string
	for _, usage := range usages {
		usageMap, ok := usage.(map[string]interface{})
		if !ok {
			continue
		}

		resources, _ := usageMap["Resources"].(map[string]interface{})
		rawResources := resources["Resource"]
		resourceList, ok := rawResources.([]interface{})
		if !ok && rawResources != nil {
			resourceList = []interface{}{rawResources}
		}

		for _, resourceId := range resourceList {
			resourceIds = append(resourceIds, fmt.Sprint(resourceId))
		}
	}
	return resourceIds
}
