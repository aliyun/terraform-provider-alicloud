package rds

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ram"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	tftags "github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/denverdino/aliyungo/common"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type RdsService struct {
	client *client.AliyunClient
}

//	_______________                      _______________                       _______________
//	|              | ______param______\  |              |  _____request_____\  |              |
//	|   Business   |                     |    Service   |                      |    SDK/API   |
//	|              | __________________  |              |  __________________  |              |
//	|______________| \    (obj, err)     |______________|  \ (status, cont)    |______________|
//	                    |                                    |
//	                    |A. {instance, nil}                  |a. {200, content}
//	                    |B. {nil, error}                     |b. {200, nil}
//	               					  |c. {4xx, nil}
//
// The API return 200 for resource not found.
// When getInstance is empty, then throw InstanceNotfound error.
// That the business layer only need to check error.
var DBInstanceStatusCatcher = helper.Catcher{Reason: "OperationDenied.DBInstanceStatus", RetryCount: 60, RetryWaitSeconds: 5}

// State errors require a parent lookup; they do not establish that an instance
// has been released. In particular, a locked instance may still be recoverable.
var dbInstanceStatusErrorCodes = []string{"OperationDenied.DBInstanceStatus", "OperationDenied.ReadDBInstanceStatus"}

// rdsRetryableQueryError preserves the query's retry decision when its caller
// owns the deadline. The decision is made against the original SDK error.
type rdsRetryableQueryError struct {
	cause error
}

func (e *rdsRetryableQueryError) Error() string { return e.cause.Error() }
func (e *rdsRetryableQueryError) Unwrap() error { return e.cause }

func rdsSingleQueryError(result *retry.RetryError) error {
	if result.Retryable && !errs.NotFoundError(result.Err) {
		return &rdsRetryableQueryError{cause: result.Err}
	}
	return result.Err
}

func isRdsRetryableQueryError(err error) bool {
	for {
		switch e := err.(type) {
		case *errs.ComplexError:
			err = e.Cause
		case *rdsRetryableQueryError:
			return true
		default:
			return false
		}
	}
}

// rdsParentQueryError keeps a failed parent lookup from being interpreted as
// child-resource absence by the existing NotFoundError handling. The cause is
// intentionally opaque to absence classifiers; its diagnostic text is retained.
type rdsParentQueryError struct {
	cause error
}

func (e *rdsParentQueryError) Error() string {
	return fmt.Sprintf("failed to confirm RDS parent instance: %s", e.cause)
}

// confirmRdsChildError preserves the original state error when the parent exists.
// A failed parent lookup is propagated, and only confirmed absence becomes gone.
func (s *RdsService) confirmRdsChildError(instanceID string, err error) error {
	if !rdsErrorHasCode(err, dbInstanceStatusErrorCodes...) {
		return err
	}
	_, parentErr := s.describeRdsParentInstance(instanceID, 0)
	if parentErr != nil {
		return parentErr
	}
	return err
}

func (s *RdsService) DescribeDBInstance(id string) (object map[string]interface{}, err error) {
	return s.describeDBInstance(id, 5*time.Minute)
}

// DescribeDBInstanceWithTimeout reads the instance with the caller's remaining
// lifecycle budget instead of opening a fresh five-minute retry window.
func (s *RdsService) DescribeDBInstanceWithTimeout(id string, timeout time.Duration) (object map[string]interface{}, err error) {
	return s.describeDBInstance(id, timeout)
}

func (s *RdsService) DescribeDBInstanceWithContext(ctx context.Context, id string, timeout time.Duration) (object map[string]interface{}, err error) {
	return s.queryDBInstanceWithContext(ctx, id, timeout)
}

func (s *RdsService) describeDBInstance(id string, retryTimeout time.Duration) (object map[string]interface{}, err error) {
	return s.queryDBInstance(id, retryTimeout, false)
}

// describeRdsParentInstance requires instance-specific absence evidence when
// the lookup is used to decide whether a child resource has disappeared.
func (s *RdsService) describeRdsParentInstance(id string, retryTimeout time.Duration) (object map[string]interface{}, err error) {
	return s.queryDBInstance(id, retryTimeout, true)
}

func parseDBInstanceAttributeResponse(response map[string]interface{}, id string) (map[string]interface{}, error) {
	v, err := jsonpath.Get("$.Items.DBInstanceAttribute", response)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Items.DBInstanceAttribute", response)
	}
	attributes, ok := v.([]interface{})
	if !ok {
		return nil, errs.WrapErrorf(fmt.Errorf("DBInstanceAttribute has invalid type %T", v), errs.FailedGetAttributeMsg, id, "$.Items.DBInstanceAttribute", response)
	}
	if len(attributes) < 1 {
		return nil, errs.WrapErrorf(errs.NotFoundErr("DBInstance", id), errs.NotFoundMsg, errs.ProviderERROR)
	}
	object, ok := attributes[0].(map[string]interface{})
	if !ok || object == nil {
		return nil, errs.WrapErrorf(fmt.Errorf("DBInstanceAttribute has invalid element type %T", attributes[0]), errs.FailedGetAttributeMsg, id, "$.Items.DBInstanceAttribute[0]", response)
	}
	return object, nil
}

func (s *RdsService) queryDBInstance(id string, retryTimeout time.Duration, parentCheck bool) (object map[string]interface{}, err error) {
	client := s.client
	action := "DescribeDBInstanceAttribute"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	var response map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	attempt := func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if parentCheck && errs.NotFoundError(err) && !rdsErrorHasCode(err, "InvalidDBInstanceId.NotFound", "InvalidDBInstanceName.NotFound", "InvalidDBInstanceId.NotFoundError", "Forbidden.InstanceNotFound") {
				return retry.NonRetryableError(&rdsParentQueryError{cause: err})
			}
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"InvalidParameter"}) {
				if retryTimeout > 0 {
					wait()
				}
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	}
	if retryTimeout > 0 {
		err = retry.Retry(retryTimeout, attempt)
	} else if result := attempt(); result != nil {
		err = rdsSingleQueryError(result)
	}

	if err != nil {
		if rdsErrorHasCode(err, "InvalidDBInstanceId.NotFound", "InvalidDBInstanceName.NotFound", "InvalidDBInstanceId.NotFoundError") {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return parseDBInstanceAttributeResponse(response, id)
}

var dbInstanceAttributeReadPolicy = rdsReadPolicy().WithExtraCodes("InvalideStatus.Format").WithExtraRetryable(func(err error) bool {
	return errs.IsExpectedErrors(err, []string{"InvalidParameter"}) && strings.Contains(err.Error(), "The request processing has failed due to some unknown error")
})

func (s *RdsService) queryDBInstanceWithContext(ctx context.Context, id string, retryTimeout time.Duration) (object map[string]interface{}, err error) {
	action := "DescribeDBInstanceAttribute"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	if retryTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, retryTimeout)
		defer cancel()
	}
	call := func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RpcPostWithContext(ctx, "Rds", "2014-08-15", action, nil, request)
	}
	var response map[string]interface{}
	if retryTimeout > 0 {
		response, err = helper.RetryWithPolicy(ctx, retryTimeout, dbInstanceAttributeReadPolicy, func() (map[string]interface{}, error) {
			response, err := call()
			if errs.IsExpectedErrors(err, []string{"ConnectTimeoutRetryLater", "TimeoutRetryLater", "SqlExecuteFailedOrTimeout"}) {
				return response, rdsReadTimeoutError{err}
			}
			return response, err
		})
	} else {
		response, err = call()
	}
	if err != nil {
		if rdsErrorHasCode(err, "InvalidDBInstanceId.NotFound", "InvalidDBInstanceName.NotFound", "InvalidDBInstanceId.NotFoundError") {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return parseDBInstanceAttributeResponse(response, id)
}

func (s *RdsService) DescribeTasks(id string) (object map[string]interface{}, err error) {
	action := "DescribeTasks"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.ProviderERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

func (s *RdsService) DescribeDBReadonlyInstance(id string) (object map[string]interface{}, err error) {
	action := "DescribeDBInstanceAttribute"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	dBInstanceAttributes := response["Items"].(map[string]interface{})["DBInstanceAttribute"].([]interface{})
	if len(dBInstanceAttributes) < 1 {
		return nil, errs.WrapErrorf(errs.NotFoundErr("DBInstance", id), errs.NotFoundMsg, errs.ProviderERROR)
	}

	return dBInstanceAttributes[0].(map[string]interface{}), nil
}

func (s *RdsService) DescribeDBAccountPrivilege(id string) (object map[string]interface{}, err error) {
	var ds map[string]interface{}
	parts, err := helper.ParseResourceId(id, 3)
	if err != nil {
		return ds, errs.WrapError(err)
	}
	action := "DescribeAccounts"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": parts[0],
		"AccountName":  parts[1],
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	var response map[string]interface{}
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			// Check the parent before retrying a child state error.
			if rdsErrorHasCode(err, dbInstanceStatusErrorCodes...) {
				return retry.NonRetryableError(s.confirmRdsChildError(parts[0], err))
			}
			if helper.NeedRetry(err) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if errs.NotFoundError(err) || rdsErrorHasCode(err, "InvalidDBInstanceId.NotFound", "InvalidAccountName.NotFound") {
			return ds, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return ds, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	dBInstanceAccounts := response["Accounts"].(map[string]interface{})["DBInstanceAccount"].([]interface{})
	if len(dBInstanceAccounts) < 1 {
		return ds, errs.WrapErrorf(errs.NotFoundErr("DBAccountPrivilege", id), errs.NotFoundMsg, errs.ProviderERROR)
	}
	return dBInstanceAccounts[0].(map[string]interface{}), nil
}

func (s *RdsService) DescribeDBDatabase(id string) (object map[string]interface{}, err error) {
	return s.describeDBDatabase(id, 5*time.Minute)
}

func isDBDatabaseTransitionError(err error) bool {
	return rdsErrorHasCode(err, "SqlExecuteFailed") && strings.Contains(err.Error(), "Could not find database ID")
}

func isRetryableDBDatabaseQueryError(err error) bool {
	return errs.IsExpectedErrors(err, []string{"InternalError"}) || isDBDatabaseTransitionError(err)
}

func rdsDatabaseReadPolicy() helper.RetryPolicy {
	return helper.DefaultReadPolicy().WithExtraRetryable(isDBDatabaseTransitionError)
}

func (s *RdsService) describeDBDatabase(id string, retryTimeout time.Duration) (map[string]interface{}, error) {
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return nil, errs.WrapError(err)
	}
	dbName := parts[1]
	action := "DescribeDatabases"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": parts[0],
		"DBName":       dbName,
		"SourceIp":     s.client.SourceIp,
	}
	call := func() (map[string]interface{}, error) {
		response, err := s.client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			if rdsErrorHasCode(err, dbInstanceStatusErrorCodes...) {
				return nil, s.confirmRdsChildError(parts[0], err)
			}
			if errs.NotFoundError(err) || rdsErrorHasCode(err, "InvalidDBName.NotFound", "InvalidDBInstanceId.NotFound", "InvalidDBInstanceId.NotFoundError") {
				return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
			}
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		v, err := jsonpath.Get("$.Databases.Database", response)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Databases.Database", response)
		}
		if len(v.([]interface{})) < 1 {
			return nil, errs.WrapErrorf(errs.NotFoundErr("DBDatabase", dbName), errs.NotFoundMsg, errs.ProviderERROR)
		}
		return v.([]interface{})[0].(map[string]interface{}), nil
	}
	if retryTimeout > 0 {
		return helper.RetryWithPolicy(context.Background(), retryTimeout, rdsDatabaseReadPolicy(), call)
	}
	object, err := call()
	if err != nil && isRetryableDBDatabaseQueryError(err) {
		return nil, &rdsRetryableQueryError{cause: err}
	}
	return object, err
}

func (s *RdsService) DescribeParameters(id string) (object map[string]interface{}, err error) {
	client := s.client
	action := "DescribeParameters"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	runtime := util.RuntimeOptions{}
	runtime.SetAutoretry(true)
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, err
}

func (s *RdsService) DescribeInstanceLinkedWhitelistTemplate(id string) (map[string]interface{}, error) {
	return s.describeInstanceLinkedWhitelistTemplate(id, func(action string, request map[string]interface{}) (map[string]interface{}, error) {
		return s.client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	})
}

func (s *RdsService) DescribeInstanceLinkedWhitelistTemplateWithTimeout(id string, timeout time.Duration) (map[string]interface{}, error) {
	return s.DescribeInstanceLinkedWhitelistTemplateWithContext(context.Background(), id, timeout)
}

func (s *RdsService) DescribeInstanceLinkedWhitelistTemplateWithContext(ctx context.Context, id string, timeout time.Duration) (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return s.describeInstanceLinkedWhitelistTemplate(id, func(action string, request map[string]interface{}) (map[string]interface{}, error) {
		return helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return s.client.RpcPostWithContext(ctx, "Rds", "2014-08-15", action, nil, request)
		}, timeout, helper.NeedRetry)
	})
}

func (s *RdsService) describeInstanceLinkedWhitelistTemplate(id string, post func(string, map[string]interface{}) (map[string]interface{}, error)) (map[string]interface{}, error) {
	action := "DescribeInstanceLinkedWhitelistTemplate"
	request := map[string]interface{}{
		"RegionId": s.client.RegionId,
		"InsName":  id,
	}
	response, err := post(action, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)

	v, err := jsonpath.Get("$.Data.Templates", response)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Data.Templates", response)
	}
	templates, ok := v.([]interface{})
	if !ok {
		return nil, errs.WrapErrorf(errs.Error("Failed to parse Templates as array"), errs.FailedGetAttributeMsg, action, "$.Data.Templates", response)
	}

	templateIds := make([]int, 0, len(templates))
	for _, item := range templates {
		templateMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if templateId, ok := templateMap["TemplateId"].(json.Number); ok {
			if id, err := strconv.Atoi(templateId.String()); err == nil {
				templateIds = append(templateIds, id)
			} else {
				log.Printf("[WARN] Failed to convert json.Number TemplateId to int: %s", templateId.String())
			}
		} else if templateIdStr, ok := templateMap["TemplateId"].(string); ok {
			if id, err := strconv.Atoi(templateIdStr); err == nil {
				templateIds = append(templateIds, id)
			} else {
				log.Printf("[WARN] Failed to convert string TemplateId to int: %s", templateIdStr)
			}
		} else if templateId, ok := templateMap["TemplateId"].(float64); ok {
			if id, err := strconv.Atoi(strconv.FormatFloat(templateId, 'f', -1, 64)); err == nil {
				templateIds = append(templateIds, id)
			} else {
				log.Printf("[WARN] Failed to convert float64 TemplateId to int: %v", templateId)
			}
		} else {
			log.Printf("[WARN] Invalid TemplateId type in response: %T", templateMap["TemplateId"])
		}
	}
	return map[string]interface{}{"Templates": templates, "TemplateIds": templateIds}, nil
}

func (s *RdsService) SetTimeZone(d *schema.ResourceData) error {
	targetParameterName := ""
	engine := d.Get("engine")
	if engine == string(MySQL) {
		targetParameterName = "default_time_zone"
	} else if engine == string(PostgreSQL) {
		targetParameterName = "timezone"
	}

	if targetParameterName != "" {
		paramsRes, err := s.DescribeParameters(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		parameters := paramsRes["RunningParameters"].(map[string]interface{})["DBInstanceParameter"].([]interface{})
		for _, item := range parameters {
			item := item.(map[string]interface{})
			parameterName := item["ParameterName"]

			if parameterName == targetParameterName {
				d.Set("db_time_zone", item["ParameterValue"])
				break
			}
		}
	}
	return nil
}

// lintignore: ALICLOUDR001
func (s *RdsService) RefreshParameters(d *schema.ResourceData, attribute string) error {
	var param []map[string]interface{}
	documented, ok := d.GetOk(attribute)
	if !ok {
		return nil
	}
	object, err := s.DescribeParameters(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	var parameters = make(map[string]interface{})
	dBInstanceParameters := object["RunningParameters"].(map[string]interface{})["DBInstanceParameter"].([]interface{})
	for _, i := range dBInstanceParameters {
		i := i.(map[string]interface{})
		if i["ParameterName"] != "" {
			parameter := map[string]interface{}{
				"name":  i["ParameterName"],
				"value": i["ParameterValue"],
			}
			parameters[i["ParameterName"].(string)] = parameter
		}
	}
	dBInstanceParameters = object["ConfigParameters"].(map[string]interface{})["DBInstanceParameter"].([]interface{})
	for _, i := range dBInstanceParameters {
		i := i.(map[string]interface{})
		if i["ParameterName"] != "" {
			parameter := map[string]interface{}{
				"name":  i["ParameterName"],
				"value": i["ParameterValue"],
			}
			parameters[i["ParameterName"].(string)] = parameter
		}
	}

	for _, parameter := range documented.(*schema.Set).List() {
		name := parameter.(map[string]interface{})["name"]
		for _, value := range parameters {
			if value.(map[string]interface{})["name"] == name {
				param = append(param, value.(map[string]interface{}))
				break
			}
		}
	}
	if len(param) > 0 {
		if err := d.Set(attribute, param); err != nil {
			return errs.WrapError(err)
		}
	}
	return nil
}

// lintignore: ALICLOUDR001
func (s *RdsService) RefreshPgHbaConf(d *schema.ResourceData, attribute string) error {
	response, err := s.DescribePGHbaConfig(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	runningHbaItems := make([]interface{}, 0)
	if v, exist := response["RunningHbaItems"].(map[string]interface{})["HbaItem"]; exist {
		runningHbaItems = v.([]interface{})
	}

	var items []map[string]interface{}

	documented, ok := d.GetOk(attribute)
	if !ok {
		return nil
	}

	for _, item := range documented.(*schema.Set).List() {
		item := item.(map[string]interface{})
		for _, item2 := range runningHbaItems {
			item2 := item2.(map[string]interface{})
			priorityId, err := convert.FormatInt(item2["PriorityId"])
			if err != nil {
				return err
			}
			if item["priority_id"] == priorityId {

				priority_idVal, err := convert.FormatInt(item2["PriorityId"])
				if err != nil {
					return err
				}
				mapping := map[string]interface{}{
					"type":        item2["Type"],
					"database":    item2["Database"],
					"priority_id": priority_idVal,
					"address":     item2["Address"],
					"user":        item2["User"],
					"method":      item2["Method"],
					"option":      item2["Option"],
					"mask":        item2["Mask"],
				}
				if item2["mask"] != nil && item2["mask"] != "" {
					mapping["mask"] = item2["mask"]
				}
				if item2["option"] != nil && item2["option"] != "" {
					mapping["option"] = item2["option"]
				}
				items = append(items, mapping)
			}
		}
	}
	if len(items) > 0 {
		if err := d.Set(attribute, items); err != nil {
			return errs.WrapError(err)
		}
	}
	return nil
}

func (s *RdsService) ModifyPgHbaConfig(d *schema.ResourceData, attribute string) error {
	client := s.client
	var err error
	action := "ModifyPGHbaConfig"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": d.Id(),
		"SourceIp":     s.client.SourceIp,
	}
	request["OpsType"] = "update"
	pgHbaConfig := d.Get("pg_hba_conf")
	count := 1
	for _, i := range pgHbaConfig.(*schema.Set).List() {
		i := i.(map[string]interface{})
		request[fmt.Sprint("HbaItem.", count, ".Type")] = i["type"]
		if i["mask"] != nil && i["mask"] != "" {
			request[fmt.Sprint("HbaItem.", count, ".Mask")] = i["mask"]
		}
		request[fmt.Sprint("HbaItem.", count, ".Database")] = i["database"]
		request[fmt.Sprint("HbaItem.", count, ".PriorityId")] = i["priority_id"]
		request[fmt.Sprint("HbaItem.", count, ".Address")] = i["address"]
		request[fmt.Sprint("HbaItem.", count, ".User")] = i["user"]
		request[fmt.Sprint("HbaItem.", count, ".Method")] = i["method"]
		if i["option"] != nil && i["mask"] != "" {
			request[fmt.Sprint("HbaItem.", count, ".Option")] = i["option"]
		}
		count = count + 1
	}
	var response map[string]interface{}
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InternalError"}) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return errs.WrapError(err)
	}
	if err := s.WaitForDBInstance(d.Id(), Running, DefaultLongTimeout); err != nil {
		return errs.WrapError(err)
	}

	desResponse, err := s.DescribePGHbaConfig(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	if desResponse["LastModifyStatus"] == "failed" {
		return errs.WrapError(errs.Error("%v", desResponse["ModifyStatusReason"].(string)))
	}
	return nil
}

func (s *RdsService) ModifyDBInstanceDeletionProtection(d *schema.ResourceData, attribute string) error {
	client := s.client
	var err error
	action := "ModifyDBInstanceDeletionProtection"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": d.Id(),
		"SourceIp":     s.client.SourceIp,
	}
	request["DeletionProtection"] = d.Get("deletion_protection")
	var response map[string]interface{}
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InternalError"}) || helper.NeedRetry(err) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return errs.WrapError(err)
	}
	if err := s.WaitForDBInstance(d.Id(), Running, DefaultLongTimeout); err != nil {
		return errs.WrapError(err)
	}
	return nil
}

func (s *RdsService) ModifyHADiagnoseConfig(d *schema.ResourceData, attribute string) error {
	client := s.client
	action := "ModifyHADiagnoseConfig"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": d.Id(),
		"SourceIp":     s.client.SourceIp,
	}
	request["TcpConnectionType"] = d.Get("tcp_connection_type")
	var response map[string]interface{}
	var err error
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InternalError"}) || helper.NeedRetry(err) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return errs.WrapError(err)
	}
	if err := s.WaitForDBInstance(d.Id(), Running, DefaultLongTimeout); err != nil {
		return errs.WrapError(err)
	}
	return nil
}

func (s *RdsService) ModifyParameters(d *schema.ResourceData, attribute string) error {
	client := s.client
	action := "ModifyParameter"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": d.Id(),
		"Forcerestart": d.Get("force_restart"),
		"SourceIp":     s.client.SourceIp,
	}
	config := make(map[string]string)
	allConfig := make(map[string]string)
	o, n := d.GetChange(attribute)
	os, ns := o.(*schema.Set), n.(*schema.Set)
	add := ns.Difference(os).List()
	if len(add) > 0 {
		for _, i := range add {
			key := i.(map[string]interface{})["name"].(string)
			value := i.(map[string]interface{})["value"].(string)
			config[key] = value
		}
		cfg, _ := json.Marshal(config)
		request["Parameters"] = string(cfg)
		// wait instance status is Normal before modifying
		if err := s.WaitForDBInstance(d.Id(), Running, DefaultLongTimeout); err != nil {
			return errs.WrapError(err)
		}
		// Need to check whether some parameter needs restart
		if !d.Get("force_restart").(bool) {
			action := "DescribeParameterTemplates"
			request := map[string]interface{}{
				"RegionId":      s.client.RegionId,
				"DBInstanceId":  d.Id(),
				"Engine":        d.Get("engine"),
				"EngineVersion": d.Get("engine_version"),
				"ClientToken":   helper.BuildClientToken(action),
				"SourceIp":      s.client.SourceIp,
			}
			forceRestartMap := make(map[string]string)
			response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			logs.AddDebug(action, response, request)
			stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, s.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
			templateRecords := response["Parameters"].(map[string]interface{})["TemplateRecord"].([]interface{})
			for _, para := range templateRecords {
				para := para.(map[string]interface{})
				if para["ForceRestart"] == "true" {
					forceRestartMap[para["ParameterName"].(string)] = para["ForceRestart"].(string)
				}
			}
			if len(forceRestartMap) > 0 {
				for key := range config {
					if _, ok := forceRestartMap[key]; ok {
						return errs.WrapError(fmt.Errorf("Modifying RDS instance's parameter '%s' requires setting 'force_restart = true'.", key))
					}
				}
			}
		}
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		// wait instance parameter expect after modifying
		for _, i := range ns.List() {
			key := i.(map[string]interface{})["name"].(string)
			value := i.(map[string]interface{})["value"].(string)
			allConfig[key] = value
		}
		if err := s.WaitForDBParameter(d.Id(), DefaultLongTimeout, allConfig, map[string]string{"max_connections": "max_connections"}); err != nil {
			return errs.WrapError(err)
		}
		// wait instance status is Normal after modifying
		if err := s.WaitForDBInstance(d.Id(), Running, DefaultLongTimeout); err != nil {
			return errs.WrapError(err)
		}
	}
	return nil
}

func (s *RdsService) DescribeDBInstanceRwNetInfoByMssql(id string) ([]interface{}, error) {
	action := "DescribeDBInstanceNetInfo"
	request := map[string]interface{}{
		"RegionId":                 s.client.RegionId,
		"DBInstanceId":             id,
		"SourceIp":                 s.client.SourceIp,
		"DBInstanceNetRWSplitType": "ReadWriteSplitting",
	}
	client := s.client
	var response map[string]interface{}
	var err error
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InternalError"}) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
				return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
			}
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	return response["DBInstanceNetInfos"].(map[string]interface{})["DBInstanceNetInfo"].([]interface{}), nil
}

func (s *RdsService) DescribeDBInstanceNetInfo(id string) ([]interface{}, error) {
	action := "DescribeDBInstanceNetInfo"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	var response map[string]interface{}
	var err error
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InternalError"}) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
				return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
			}
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	return response["DBInstanceNetInfos"].(map[string]interface{})["DBInstanceNetInfo"].([]interface{}), nil
}

func (s *RdsService) DescribeDBConnection(id string) (map[string]interface{}, error) {
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return nil, errs.WrapError(err)
	}
	object, err := s.DescribeDBInstanceNetInfo(parts[0])

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidCurrentConnectionString.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapError(err)
	}

	if object != nil {
		for _, o := range object {
			o := o.(map[string]interface{})
			if strings.HasPrefix(o["ConnectionString"].(string), parts[1]) {
				return o, nil
			}
		}
	}

	return nil, errs.WrapErrorf(errs.NotFoundErr("DBConnection", id), errs.NotFoundMsg, errs.ProviderERROR)
}
func (s *RdsService) DescribeDBReadWriteSplittingConnection(id string) (map[string]interface{}, error) {
	object, err := s.DescribeDBInstanceRwNetInfoByMssql(id)
	if err != nil && !errs.NotFoundError(err) {
		return nil, err
	}

	if object != nil {
		for _, conn := range object {
			conn := conn.(map[string]interface{})
			if conn["ConnectionStringType"] != "ReadWriteSplitting" {
				continue
			}
			if _, ok := conn["MaxDelayTime"]; ok {
				if conn["MaxDelayTime"] == nil {
					continue
				}
				if _, err := strconv.Atoi(conn["MaxDelayTime"].(string)); err != nil {
					return nil, err
				}
			}
			return conn, nil
		}
	}

	return nil, errs.WrapErrorf(errs.NotFoundErr("ReadWriteSplittingConnection", id), errs.NotFoundMsg, errs.ProviderERROR)
}

func (s *RdsService) GrantAccountPrivilege(id, dbName string) error {
	parts, err := helper.ParseResourceId(id, 3)
	if err != nil {
		return errs.WrapError(err)
	}
	action := "GrantAccountPrivilege"
	request := map[string]interface{}{
		"RegionId":         s.client.RegionId,
		"DBInstanceId":     parts[0],
		"AccountName":      parts[1],
		"DBName":           dbName,
		"AccountPrivilege": parts[2],
		"SourceIp":         s.client.SourceIp,
	}
	var response map[string]interface{}
	client := s.client
	err = retry.Retry(3*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			if errs.IsExpectedErrors(err, errs.OperationDeniedDBStatus) || errs.IsExpectedErrors(err, []string{"InvalidDB.NotFound"}) || helper.NeedRetry(err) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if err := s.WaitForAccountPrivilege(id, dbName, Available, DefaultTimeoutMedium); err != nil {
		return errs.WrapError(err)
	}

	return nil
}

func (s *RdsService) RevokeAccountPrivilege(id, dbName string) error {
	return s.revokeAccountPrivilege(id, dbName, 3*time.Minute)
}

func (s *RdsService) revokeAccountPrivilege(id, dbName string, retryTimeout time.Duration) error {
	parts, err := helper.ParseResourceId(id, 3)
	if err != nil {
		return errs.WrapError(err)
	}
	action := "RevokeAccountPrivilege"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": parts[0],
		"AccountName":  parts[1],
		"DBName":       dbName,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	gone := false
	err = retry.Retry(retryTimeout, func() *retry.RetryError {
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			if rdsErrorHasCode(err, "InvalidDBInstanceId.NotFound", "InvalidDB.NotFound", "InvalidAccountName.NotFound") {
				gone = true
				return nil
			}
			if rdsErrorHasCode(err, dbInstanceStatusErrorCodes...) {
				confirmed := s.confirmRdsChildError(parts[0], err)
				if errs.NotFoundError(confirmed) {
					gone = true
					return nil
				}
				if isRdsRetryableQueryError(confirmed) {
					return retry.RetryableError(confirmed)
				}
				if confirmed != err {
					return retry.NonRetryableError(confirmed)
				}
				return retry.RetryableError(err)
			}
			if errs.IsExpectedErrors(err, errs.OperationDeniedDBStatus) || helper.NeedRetry(err) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	if gone {
		return nil
	}
	if err := s.WaitForAccountPrivilegeRevoked(id, dbName, DefaultTimeoutMedium); err != nil {
		return errs.WrapError(err)
	}

	return nil
}

func (s *RdsService) ReleaseDBPublicConnection(instanceId, connection string) error {
	action := "ReleaseInstancePublicConnection"
	request := map[string]interface{}{
		"RegionId":                s.client.RegionId,
		"DBInstanceId":            instanceId,
		"CurrentConnectionString": connection,
		"SourceIp":                s.client.SourceIp,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return nil
}

func (s *RdsService) ModifyDBBackupPolicy(d *schema.ResourceData, updateForData, updateForLog bool) error {
	enableBackupLog := "1"
	backupPeriod := ""
	if v, ok := d.GetOk("preferred_backup_period"); ok && v.(*schema.Set).Len() > 0 {
		periodList := convert.ExpandStringList(v.(*schema.Set).List())
		backupPeriod = fmt.Sprintf("%s", strings.Join(periodList[:], helper.CommaSeparated))
	} else {
		periodList := convert.ExpandStringList(d.Get("backup_period").(*schema.Set).List())
		backupPeriod = fmt.Sprintf("%s", strings.Join(periodList[:], helper.CommaSeparated))
	}

	backupTime := "02:00Z-03:00Z"
	if v, ok := d.GetOk("preferred_backup_time"); ok && v.(string) != "02:00Z-03:00Z" {
		backupTime = v.(string)
	} else if v, ok := d.GetOk("backup_time"); ok && v.(string) != "" {
		backupTime = v.(string)
	}

	retentionPeriod := "7"
	if v, ok := d.GetOk("backup_retention_period"); ok {
		retentionPeriod = strconv.Itoa(v.(int))
	}

	logBackupRetentionPeriod := ""
	if v, ok := d.GetOk("log_backup_retention_period"); ok && v.(int) != 0 {
		logBackupRetentionPeriod = strconv.Itoa(v.(int))
	} else if v, ok := d.GetOk("log_retention_period"); ok && v.(int) != 0 {
		logBackupRetentionPeriod = strconv.Itoa(v.(int))
	}

	localLogRetentionHours := ""
	if v, ok := d.GetOk("local_log_retention_hours"); ok {
		localLogRetentionHours = strconv.Itoa(v.(int))
	}

	localLogRetentionSpace := ""
	if v, ok := d.GetOk("local_log_retention_space"); ok {
		localLogRetentionSpace = strconv.Itoa(v.(int))
	}

	highSpaceUsageProtection := d.Get("high_space_usage_protection").(string)

	if !d.Get("enable_backup_log").(bool) {
		enableBackupLog = "0"
	}

	if d.HasChange("log_backup_retention_period") {
		if d.Get("log_backup_retention_period").(int) > d.Get("backup_retention_period").(int) {
			logBackupRetentionPeriod = retentionPeriod
		}
	}

	logBackupFrequency := ""
	if v, ok := d.GetOk("log_backup_frequency"); ok {
		logBackupFrequency = v.(string)
	}

	compressType := ""
	if v, ok := d.GetOk("compress_type"); ok {
		compressType = v.(string)
	}

	archiveBackupRetentionPeriod := "0"
	if v, ok := d.GetOk("archive_backup_retention_period"); ok {
		archiveBackupRetentionPeriod = strconv.Itoa(v.(int))
	}

	archiveBackupKeepCount := "1"
	if v, ok := d.GetOk("archive_backup_keep_count"); ok {
		archiveBackupKeepCount = strconv.Itoa(v.(int))
	}

	archiveBackupKeepPolicy := "0"
	if v, ok := d.GetOk("archive_backup_keep_policy"); ok {
		archiveBackupKeepPolicy = v.(string)
	}

	releasedKeepPolicy := ""
	if v, ok := d.GetOk("released_keep_policy"); ok {
		releasedKeepPolicy = v.(string)
	}

	category := ""
	if v, ok := d.GetOk("category"); ok {
		category = v.(string)
	}
	backupInterval := "-1"
	if v, ok := d.GetOk("backup_interval"); ok {
		backupInterval = v.(string)
	}
	enableIncrementDataBackup := false
	if v, ok := d.GetOkExists("enable_increment_data_backup"); ok {
		enableIncrementDataBackup = v.(bool)
	}
	backupMethod := "Physical"
	if v, ok := d.GetOk("backup_method"); ok {
		backupMethod = v.(string)
	}
	logBackupLocalRetentionNumber := 60
	if v, ok := d.GetOk("log_backup_local_retention_number"); ok {
		logBackupLocalRetentionNumber = v.(int)
	}
	runtime := util.RuntimeOptions{}
	runtime.SetAutoretry(true)
	instance, err := s.DescribeDBInstance(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	if updateForData {
		client := s.client
		action := "ModifyBackupPolicy"
		request := map[string]interface{}{
			"RegionId":              s.client.RegionId,
			"DBInstanceId":          d.Id(),
			"PreferredBackupPeriod": backupPeriod,
			"PreferredBackupTime":   backupTime,
			"BackupRetentionPeriod": retentionPeriod,
			"CompressType":          compressType,
			"BackupPolicyMode":      "DataBackupPolicy",
			"SourceIp":              s.client.SourceIp,
			"ReleasedKeepPolicy":    releasedKeepPolicy,
		}
		// MySQL local disk instances do not support the flash backup feature and reject Category
		// whatever its value. Category is Computed, so once Read has stored the queried value it
		// would otherwise be sent back on every subsequent update
		if !(instance["Engine"] == "MySQL" && instance["DBInstanceStorageType"] == "local_ssd") {
			request["Category"] = category
		}
		if instance["Engine"] == "MySQL" && instance["DBInstanceStorageType"] == "local_ssd" {
			// Incremental backup applies to SQL Server cloud disk and MySQL local disk instances,
			// and IncBackupInterval only takes effect once it is enabled
			request["EnableIncrementDataBackup"] = enableIncrementDataBackup
			if v, ok := d.GetOk("inc_backup_interval"); ok {
				request["IncBackupInterval"] = v.(int)
			}
		}
		if instance["Engine"] == "SQLServer" && instance["Category"] == "AlwaysOn" {
			if v, ok := d.GetOk("backup_priority"); ok {
				request["BackupPriority"] = v.(int)
			}

		}
		if instance["Engine"] == "SQLServer" && instance["DBInstanceStorageType"] != "local_ssd" {
			request["EnableIncrementDataBackup"] = enableIncrementDataBackup
			request["BackupMethod"] = backupMethod
		}
		if instance["Engine"] == "SQLServer" && logBackupFrequency == "LogInterval" {
			request["LogBackupFrequency"] = logBackupFrequency
		}
		if instance["Engine"] == "MySQL" && instance["DBInstanceStorageType"] == "local_ssd" {
			request["ArchiveBackupRetentionPeriod"] = archiveBackupRetentionPeriod
			request["ArchiveBackupKeepCount"] = archiveBackupKeepCount
			request["ArchiveBackupKeepPolicy"] = archiveBackupKeepPolicy
		}

		// handle backup_interval
		if instance["Engine"] == "MySQL" {
			// Only MySQL 5.7 and 8.0 High-availability or Cluster Edition instances with cloud disk storage support setting the backup interval
			engineVersion := fmt.Sprint(instance["EngineVersion"])
			category := fmt.Sprint(instance["Category"])
			if (engineVersion == "5.7" || engineVersion == "8.0") &&
				(category == "HighAvailability" || category == "cluster") &&
				instance["DBInstanceStorageType"] != "local_ssd" {
				request["BackupInterval"] = backupInterval
			}
		}
		if instance["Engine"] == "PostgreSQL" && instance["DBInstanceStorageType"] != "local_ssd" {
			// Basic version cannot set backup interval
			if v, ok := instance["Category"].(string); ok && v != "Basic" {
				request["BackupInterval"] = backupInterval
			}
		}
		if instance["Engine"] == "MySQL" && d.Get("enable_backup_log").(bool) {
			if v, ok := d.GetOkExists("enable_pitr_protection"); ok {
				request["EnablePitrProtection"] = v.(bool)
			}
		}

		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		if err := s.WaitForDBInstance(d.Id(), Running, DefaultTimeoutMedium); err != nil {
			return errs.WrapError(err)
		}
	}

	// At present, the sql server database does not support setting logBackupRetentionPeriod
	if updateForLog && instance["Engine"] != "SQLServer" {
		client := s.client
		action := "ModifyBackupPolicy"
		request := map[string]interface{}{
			"RegionId":                      s.client.RegionId,
			"DBInstanceId":                  d.Id(),
			"EnableBackupLog":               enableBackupLog,
			"LocalLogRetentionHours":        localLogRetentionHours,
			"LocalLogRetentionSpace":        localLogRetentionSpace,
			"HighSpaceUsageProtection":      highSpaceUsageProtection,
			"BackupPolicyMode":              "LogBackupPolicy",
			"LogBackupRetentionPeriod":      logBackupRetentionPeriod,
			"LogBackupLocalRetentionNumber": logBackupLocalRetentionNumber,
			"SourceIp":                      s.client.SourceIp,
		}
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		if err := s.WaitForDBInstance(d.Id(), Running, DefaultTimeoutMedium); err != nil {
			return errs.WrapError(err)
		}
	}
	return nil
}

func (s *RdsService) ModifyDBSecurityIps(instanceId, ips string) error {
	client := s.client
	action := "ModifySecurityIps"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": instanceId,
		"SecurityIps":  ips,
		"SourceIp":     s.client.SourceIp,
	}
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)

	if err := s.WaitForDBInstance(instanceId, Running, DefaultTimeoutMedium); err != nil {
		return errs.WrapError(err)
	}
	return nil
}

// modifySecurityIpsStateErrors lists the transient instance-state errors that
// the official ModifySecurityIps error table returns while the instance is still
// changing state. Terminal parameter, quota or template conflicts are not
// retried.
var modifySecurityIpsStateErrors = []string{
	"IncorrectMasterDBInstanceState",
	"IncorrectDBInstanceState",
	"InvalideStatus.Format",
}

// isRetryableModifySecurityIpsError reports whether a ModifySecurityIps call may
// succeed later.
func isRetryableModifySecurityIpsError(err error) bool {
	return helper.NeedRetry(err) || errs.IsExpectedErrors(err, modifySecurityIpsStateErrors)
}

// ModifyDBSecurityIpsGroup creates or overwrites one named whitelist group.
func (s *RdsService) ModifyDBSecurityIpsGroup(instanceId, groupName, ips string, timeout time.Duration) error {
	return s.modifyDBSecurityIpsGroup(instanceId, groupName, ips, "Cover", timeout)
}

// DeleteDBSecurityIpsGroup removes a custom whitelist group. The
// ModifySecurityIps contract (RDS 2014-08-15, MySQL/PostgreSQL/SQL Server/
// MariaDB editions) documents no delete-group operation: its Delete mode only
// removes the specified IP addresses from a group and requires at least one
// address to remain. Removal therefore relies on observed server behaviour:
// a custom group disappears once its IP list is emptied. This behaviour was
// observed on the PostgreSQL and MySQL instances used by this resource's
// acceptance tests; the same removal sequence is applied to SQL Server, but
// it has not yet been exercised by a successful real-cloud acceptance run on
// that engine, and the behaviour is not a documented API contract for any
// engine. Cover mode with an empty SecurityIps is tried first, and Delete mode
// with the group's current IP list is used as a fallback when the group
// survives. A removal is only reported as done when the group list is read
// back and the group is really absent.
func (s *RdsService) DeleteDBSecurityIpsGroup(instanceId, groupName, currentIps string, timeout time.Duration) (bool, error) {
	return deleteDBSecurityIpsGroup(instanceId, groupName, currentIps, timeout, serviceSecurityIpsGroupAccess{service: s})
}

// securityIpsGroupAccess is the minimal API surface the removal decision needs.
// It keeps the decision testable without issuing cloud calls. Every call takes
// the remaining update budget so a long Cover step cannot hand the fallback a
// fresh full timeout.
type securityIpsGroupAccess interface {
	modifyGroup(instanceId, groupName, ips, mode string, timeout time.Duration) error
	groupAbsent(instanceId, groupName string, timeout time.Duration) (bool, error)
}

type serviceSecurityIpsGroupAccess struct {
	service *RdsService
}

func (a serviceSecurityIpsGroupAccess) modifyGroup(instanceId, groupName, ips, mode string, timeout time.Duration) error {
	return a.service.modifyDBSecurityIpsGroup(instanceId, groupName, ips, mode, timeout)
}

func (a serviceSecurityIpsGroupAccess) groupAbsent(instanceId, groupName string, timeout time.Duration) (bool, error) {
	return a.service.dbSecurityIpsGroupAbsent(instanceId, groupName, timeout)
}

// dbSecurityIpsAbsencePollInterval bounds how often a removal check re-reads the
// group list. Tests override it so the poll runs deterministically.
var dbSecurityIpsAbsencePollInterval = 2 * time.Second

// dbSecurityIpsCoverAbsenceWindow caps how long a group may stay visible after
// Cover mode before Delete mode is used as the fallback. The window never
// extends past the remaining update budget, and it is capped at half of that
// budget so the fallback still has time to run.
var dbSecurityIpsCoverAbsenceWindow = 30 * time.Second

// dbSecurityIpsDeleteAbsenceWindow caps the read-back wait after Delete mode.
// A group that never disappears then fails with the removal error instead of a
// generic timeout. The window never extends past the remaining update budget.
var dbSecurityIpsDeleteAbsenceWindow = 60 * time.Second

var dbSecurityIpsInstancePollDelay = time.Second
var dbSecurityIpsInstancePollInterval = 3 * time.Second

// remainingLifecycleBudget reports the budget left before deadline and whether
// any time remains.
func remainingLifecycleBudget(deadline time.Time) (time.Duration, bool) {
	left := time.Until(deadline)
	return left, left > 0
}

func deleteDBSecurityIpsGroup(instanceId, groupName, currentIps string, timeout time.Duration, access securityIpsGroupAccess) (bool, error) {
	deadline := time.Now().Add(timeout)
	remaining := func() (time.Duration, error) {
		left, ok := remainingLifecycleBudget(deadline)
		if !ok {
			return 0, errs.WrapErrorf(fmt.Errorf("update timeout budget is exhausted while removing whitelist group %q", groupName), errs.DefaultErrorMsg, instanceId, "ModifySecurityIps", errs.AlibabaCloudSdkGoERROR)
		}
		return left, nil
	}

	budget, err := remaining()
	if err != nil {
		return false, err
	}
	absent, err := access.groupAbsent(instanceId, groupName, budget)
	if err != nil {
		return false, err
	}
	if absent {
		return true, nil
	}

	budget, err = remaining()
	if err != nil {
		return false, err
	}
	coverErr := access.modifyGroup(instanceId, groupName, "", "Cover", budget)
	// A failed Cover write must not trigger a second write. Its outcome is
	// reconciled by read-back because the request may have been accepted.
	if coverErr != nil {
		return reconcileDBSecurityIpsGroupWriteError(access, instanceId, groupName, remaining, coverErr)
	}
	// A removed group can stay visible for a short while, so poll for it
	// inside the shared budget instead of deciding on a single read.
	coverWindow := dbSecurityIpsCoverAbsenceWindow
	if left, budgetErr := remaining(); budgetErr == nil && left/2 < coverWindow {
		coverWindow = left / 2
	}
	absent, err = pollDBSecurityIpsGroupAbsent(access, instanceId, groupName, remaining, coverWindow)
	if err != nil {
		return false, err
	}
	if absent {
		return true, nil
	}

	if currentIps != "" {
		budget, err = remaining()
		if err != nil {
			return false, err
		}
		deleteErr := access.modifyGroup(instanceId, groupName, currentIps, "Delete", budget)
		if deleteErr != nil {
			return reconcileDBSecurityIpsGroupWriteError(access, instanceId, groupName, remaining, deleteErr)
		}
		absent, err = pollDBSecurityIpsGroupAbsent(access, instanceId, groupName, remaining, dbSecurityIpsDeleteAbsenceWindow)
		if err != nil {
			return false, err
		}
		if absent {
			return true, nil
		}
	}

	return false, errs.WrapErrorf(fmt.Errorf("whitelist group %q still exists after it was removed", groupName), errs.DefaultErrorMsg, instanceId, "ModifySecurityIps", errs.AlibabaCloudSdkGoERROR)
}

func reconcileDBSecurityIpsGroupWriteError(access securityIpsGroupAccess, instanceId, groupName string, remaining func() (time.Duration, error), cause error) (bool, error) {
	absent, readErr := pollDBSecurityIpsGroupAbsent(access, instanceId, groupName, remaining, dbSecurityIpsDeleteAbsenceWindow)
	if readErr != nil {
		return false, errs.WrapError(fmt.Errorf("%v; reading group %q back after the write error also failed: %v; check the group outside Terraform before the next apply", cause, groupName, readErr))
	}
	return absent, cause
}

// pollDBSecurityIpsGroupAbsent re-reads the group list until the named group is
// gone or the wait window closes. Every read uses the shared remaining budget,
// so a slow API cannot extend the lifecycle deadline. A read error is returned
// unchanged so the caller keeps the real cause.
func pollDBSecurityIpsGroupAbsent(access securityIpsGroupAccess, instanceId, groupName string, remaining func() (time.Duration, error), window time.Duration) (bool, error) {
	end := time.Now().Add(window)
	for {
		budget, err := remaining()
		if err != nil {
			return false, err
		}
		absent, err := access.groupAbsent(instanceId, groupName, budget)
		if err != nil {
			return false, err
		}
		if absent {
			return true, nil
		}
		pause := dbSecurityIpsAbsencePollInterval
		if left := time.Until(end); left <= 0 {
			return false, nil
		} else if left < pause {
			pause = left
		}
		if left, err := remaining(); err != nil {
			return false, err
		} else if left < pause {
			pause = left
		}
		if pause > 0 {
			time.Sleep(pause)
		}
	}
}

// dbSecurityIpsGroupAbsent reports whether a named whitelist group no longer
// exists on the instance.
func (s *RdsService) dbSecurityIpsGroupAbsent(instanceId, groupName string, timeout time.Duration) (bool, error) {
	deadline := time.Now().Add(timeout)
	first, err := s.DescribeDBSecurityIpsWithTimeout(instanceId, timeout)
	if err != nil {
		return false, errs.WrapError(err)
	}
	if _, found := findDBInstanceIpArray(first, groupName); found {
		return false, nil
	}
	left, ok := remainingLifecycleBudget(deadline)
	if !ok {
		return false, errs.WrapError(fmt.Errorf("update timeout budget is exhausted while confirming whitelist group %q absence", groupName))
	}
	second, err := s.DescribeDBSecurityIpsWithTimeout(instanceId, left)
	if err != nil {
		return false, errs.WrapError(err)
	}
	if _, found := findDBInstanceIpArray(second, groupName); found {
		return false, nil
	}
	if !dbInstanceIpArraysResponsesEqual(first, second) {
		return false, errs.WrapError(fmt.Errorf("two whitelist responses disagree while confirming group %q absence", groupName))
	}
	return true, nil
}

// modifyDBSecurityIpsGroup writes one named whitelist group with the given
// ModifyMode. An empty ips value with Cover mode removes the group.
func (s *RdsService) modifyDBSecurityIpsGroup(instanceId, groupName, ips, modifyMode string, timeout time.Duration) error {
	action := "ModifySecurityIps"
	request := map[string]interface{}{
		"RegionId":              s.client.RegionId,
		"DBInstanceId":          instanceId,
		"DBInstanceIPArrayName": groupName,
		"SecurityIps":           ips,
		"ModifyMode":            modifyMode,
		"SourceIp":              s.client.SourceIp,
	}

	deadline := time.Now().Add(timeout)
	remaining, ok := remainingLifecycleBudget(deadline)
	if !ok {
		return errs.WrapErrorf(fmt.Errorf("no time left to write the whitelist group"), errs.IdMsg, instanceId)
	}
	writeBudget := remaining / 2
	if writeBudget <= 0 {
		writeBudget = remaining
	}
	writeDeadline := time.Now().Add(writeBudget)
	writeContext, writeCancel := context.WithDeadline(context.Background(), writeDeadline)
	response, err := helper.RetryRpcPost(writeContext, action, func() (map[string]interface{}, error) {
		return s.client.RpcPostWithContext(writeContext, "Rds", "2014-08-15", action, nil, request)
	}, writeBudget, isRetryableModifySecurityIpsError)
	writeCancel()
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)

	remaining, ok = remainingLifecycleBudget(deadline)
	if !ok {
		return errs.WrapErrorf(fmt.Errorf("no time left to wait for the instance after ModifySecurityIps"), errs.IdMsg, instanceId)
	}
	// Reserve half of the remaining budget for the caller's read-back. A wait
	// that consumes everything would leave an accepted write unverified, and an
	// unverified write cannot be claimed or cleaned up by the caller.
	waitBudget := remaining / 2
	if waitBudget <= 0 {
		waitBudget = remaining
	}
	waitDeadline := time.Now().Add(waitBudget)
	waitContext, cancel := context.WithDeadline(context.Background(), waitDeadline)
	defer cancel()
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, waitBudget, dbSecurityIpsInstancePollDelay, s.dbInstanceStateRefreshFuncWithContext(waitContext, instanceId, []string{"Deleting"}, waitDeadline))
	stateConf.MinTimeout = dbSecurityIpsInstancePollInterval
	if _, err := stateConf.WaitForStateContext(waitContext); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, instanceId)
	}
	return nil
}

func (s *RdsService) DescribeDBSecurityIps(instanceId string) ([]interface{}, error) {
	action := "DescribeDBInstanceIPArrayList"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": instanceId,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, action, errs.AlibabaCloudSdkGoERROR)
	}
	ipArrays, err := parseDBSecurityIpsResponse(response, false)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, action, errs.AlibabaCloudSdkGoERROR)
	}
	return ipArrays, nil
}

func parseDBSecurityIpsResponse(response map[string]interface{}, requireNonempty bool) ([]interface{}, error) {
	itemsValue, exists := response["Items"]
	if !exists || itemsValue == nil {
		return nil, fmt.Errorf("describe response has no Items object")
	}
	items, ok := itemsValue.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("describe response has an invalid Items value")
	}
	arrayValue, exists := items["DBInstanceIPArray"]
	if !exists || arrayValue == nil {
		return nil, fmt.Errorf("describe response contains no whitelist groups")
	}
	ipArrays, ok := arrayValue.([]interface{})
	if !ok {
		return nil, fmt.Errorf("describe response has an invalid DBInstanceIPArray value")
	}
	if requireNonempty && len(ipArrays) == 0 {
		return nil, fmt.Errorf("describe response contains no whitelist groups")
	}
	for index, item := range ipArrays {
		group, ok := item.(map[string]interface{})
		if !ok || group == nil {
			return nil, fmt.Errorf("describe response has an invalid DBInstanceIPArray element at index %d", index)
		}
		name, ok := group["DBInstanceIPArrayName"].(string)
		if !ok || name == "" {
			return nil, fmt.Errorf("describe response has an invalid DBInstanceIPArrayName at index %d", index)
		}
		if _, ok := group["SecurityIPList"].(string); !ok {
			return nil, fmt.Errorf("describe response has an invalid SecurityIPList at index %d", index)
		}
		if attribute, exists := group["DBInstanceIPArrayAttribute"]; exists {
			if _, ok := attribute.(string); !ok {
				return nil, fmt.Errorf("describe response has an invalid DBInstanceIPArrayAttribute at index %d", index)
			}
		}
	}
	return ipArrays, nil
}

// DescribeDBSecurityIpsWithTimeout reads the whitelist groups with the caller's
// remaining update budget instead of a fresh fixed retry window.
func (s *RdsService) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	return s.describeDBSecurityIps(context.Background(), instanceId, timeout)
}

// DescribeDBSecurityIpsWithContext reads the whitelist groups and stops
// retrying as soon as ctx is cancelled. A plan-time read is the caller's
// cancellation signal, so an abandoned plan must not keep retrying in the
// background after the caller has returned.
func (s *RdsService) DescribeDBSecurityIpsWithContext(ctx context.Context, instanceId string, timeout time.Duration) ([]interface{}, error) {
	return s.describeDBSecurityIps(ctx, instanceId, timeout)
}

func (s *RdsService) describeDBSecurityIps(ctx context.Context, instanceId string, timeout time.Duration) ([]interface{}, error) {
	action := "DescribeDBInstanceIPArrayList"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": instanceId,
		"SourceIp":     s.client.SourceIp,
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	response, err := helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RpcPostWithContext(ctx, "Rds", "2014-08-15", action, nil, request)
	}, timeout, helper.NeedRetry)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	ipArrays, err := parseDBSecurityIpsResponse(response, true)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, action, errs.AlibabaCloudSdkGoERROR)
	}
	return ipArrays, nil
}

func (s *RdsService) DescribeParameterTemplates(instanceId, engine, engineVersion string) ([]interface{}, error) {
	action := "DescribeParameterTemplates"
	request := map[string]interface{}{
		"RegionId":      s.client.RegionId,
		"DBInstanceId":  instanceId,
		"Engine":        engine,
		"EngineVersion": engineVersion,
		"SourceIp":      s.client.SourceIp,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response["Parameters"].(map[string]interface{})["TemplateRecord"].([]interface{}), nil
}

func (s *RdsService) GetSecurityIps(instanceId string, dbInstanceIpArrayName string) ([]string, error) {
	object, err := s.DescribeDBSecurityIps(instanceId)
	if err != nil {
		return nil, errs.WrapError(err)
	}
	return FlattenSecurityIps(object, dbInstanceIpArrayName), nil
}

// FlattenSecurityIps collects the IP list of one named whitelist group from a
// DescribeDBInstanceIPArrayList result so callers can reuse a single describe.
// The group name is matched case-insensitively: the ModifySecurityIps contract
// documents the default group as "Default" while its own examples and the
// console use "default", so names differing only in case name the same group
// here and must not produce an empty read-back that drops the addresses from
// state.
func FlattenSecurityIps(object []interface{}, dbInstanceIpArrayName string) []string {
	var ips, separator string
	ipsMap := make(map[string]string)
	for _, ip := range object {
		ip := ip.(map[string]interface{})
		if sameDBInstanceIpArrayName(ip["DBInstanceIPArrayName"].(string), dbInstanceIpArrayName) {
			ips += separator + ip["SecurityIPList"].(string)
			separator = helper.CommaSeparated
		}
	}

	for _, ip := range strings.Split(ips, helper.CommaSeparated) {
		ipsMap[ip] = ip
	}

	var finalIps []string
	if len(ipsMap) > 0 {
		for key := range ipsMap {
			finalIps = append(finalIps, key)
		}
	}

	return finalIps
}

func (s *RdsService) DescribeSecurityGroupConfiguration(id string) ([]string, error) {
	action := "DescribeSecurityGroupConfiguration"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	groupIds := make([]string, 0)
	ecsSecurityGroupRelations := response["Items"].(map[string]interface{})["EcsSecurityGroupRelation"].([]interface{})
	for _, v := range ecsSecurityGroupRelations {
		v := v.(map[string]interface{})
		groupIds = append(groupIds, v["SecurityGroupId"].(string))
	}
	return groupIds, nil
}

func (s *RdsService) DescribeDBInstanceSSL(id string) (object map[string]interface{}, err error) {
	action := "DescribeDBInstanceSSL"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	var response map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

func (s *RdsService) DescribeDBInstanceEncryptionKey(id string) (object map[string]interface{}, err error) {
	action := "DescribeDBInstanceEncryptionKey"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

func (s *RdsService) DescribeDBInstanceEncryptionKeyWithContext(ctx context.Context, id string, timeout time.Duration) (map[string]interface{}, error) {
	if timeout <= 0 {
		return nil, fmt.Errorf("DescribeDBInstanceEncryptionKey budget is exhausted for instance %s", id)
	}
	action := "DescribeDBInstanceEncryptionKey"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, rdsReadPolicy().WithExtraCodes(rdsTDEReadTransientCodes...), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		response, err := s.client.RpcPostWithContext(ctx, "Rds", "2014-08-15", action, nil, request)
		if errs.IsExpectedErrors(err, []string{"SqlExecuteFailedOrTimeout"}) {
			return response, rdsReadTimeoutError{err}
		}
		return response, err
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

func (s *RdsService) DescribeHASwitchConfig(id string) (object map[string]interface{}, err error) {
	action := "DescribeHASwitchConfig"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	var response map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

func (s *RdsService) DescribeRdsTDEInfo(id string) (object map[string]interface{}, err error) {
	action := "DescribeDBInstanceTDE"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	statErr := s.WaitForDBInstance(id, Running, DefaultLongTimeout)
	if statErr != nil {
		return nil, errs.WrapError(statErr)
	}
	client := s.client
	var response map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

var rdsTDEReadTransientCodes = []string{"OperationDenied.DBInstanceStatus", "ConcurrentLimit"}
var rdsTDEReadTimeoutCodes = []string{"Connect.Timeout", "NetworkOrSqlTimeoutError", "SqlExcutionFailed", "SqlExecuteFailedOrTimeout"}

var rdsReadInitialBackoff = 3 * time.Second
var rdsReadBackoffStep = 5 * time.Second
var rdsReadMaxBackoff = 20 * time.Second

func rdsReadPolicy() helper.RetryPolicy {
	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = rdsReadInitialBackoff
	policy.BackoffStep = rdsReadBackoffStep
	policy.MaxBackoff = rdsReadMaxBackoff
	return policy
}

type rdsReadTimeoutError struct {
	error
}

func (e rdsReadTimeoutError) Timeout() bool   { return true }
func (e rdsReadTimeoutError) Temporary() bool { return true }

func (s *RdsService) DescribeRdsTDEInfoWithContext(ctx context.Context, id string, timeout time.Duration) (map[string]interface{}, error) {
	if timeout <= 0 {
		return nil, fmt.Errorf("DescribeDBInstanceTDE budget is exhausted for instance %s", id)
	}
	deadline := time.Now().Add(timeout)
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, timeout, 0, s.dbInstanceStateRefreshFuncWithContext(ctx, id, []string{"Deleting"}, deadline))
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return nil, errs.WrapError(err)
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return nil, fmt.Errorf("DescribeDBInstanceTDE budget is exhausted for instance %s", id)
	}
	action := "DescribeDBInstanceTDE"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	response, err := helper.RetryWithPolicy(ctx, remaining, rdsReadPolicy().WithExtraCodes(rdsTDEReadTransientCodes...), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		response, err := s.client.RpcPostWithContext(ctx, "Rds", "2014-08-15", action, nil, request)
		if errs.IsExpectedErrors(err, rdsTDEReadTimeoutCodes) {
			return response, rdsReadTimeoutError{err}
		}
		return response, err
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

func (s *RdsService) ModifySecurityGroupConfiguration(id string, groupid string) error {
	client := s.client
	action := "ModifySecurityGroupConfiguration"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	//openapi required that input "Empty" if groupid is ""
	if len(groupid) == 0 {
		groupid = "Empty"
	}
	request["SecurityGroupId"] = groupid
	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"ServiceUnavailable"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return nil
}

// return multiIZ list of current region
func (s *RdsService) DescribeMultiIZByRegion() (izs []string, err error) {
	action := "DescribeRegions"
	request := map[string]interface{}{
		"RegionId": s.client.RegionId,
		"SourceIp": s.client.SourceIp,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "MultiIZByRegion", action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	regions := response["Regions"].(map[string]interface{})["RDSRegion"].([]interface{})
	zoneIds := []string{}
	for _, r := range regions {
		r := r.(map[string]interface{})
		if r["RegionId"] == string(s.client.Region) && strings.Contains(r["ZoneId"].(string), helper.MultiIzSymbol) {
			zoneIds = append(zoneIds, r["ZoneId"].(string))
		}
	}

	return zoneIds, nil
}

func (s *RdsService) DescribeBackupPolicy(id string) (object map[string]interface{}, err error) {
	action := "DescribeBackupPolicy"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

func (s *RdsService) DescribeDbInstanceMonitor(id string) (monitoringPeriod int, err error) {
	action := "DescribeDBInstanceMonitor"
	request := map[string]interface{}{
		"DBInstanceId": id,
		"RegionId":     s.client.RegionId,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	var response map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	monPeriod, err := strconv.Atoi(response["Period"].(string))
	if err != nil {
		return 0, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return monPeriod, nil
}

func (s *RdsService) DescribeSQLCollectorPolicy(id string) (object map[string]interface{}, err error) {
	action := "DescribeSQLCollectorPolicy"
	request := map[string]interface{}{
		"DBInstanceId": id,
		"RegionId":     s.client.RegionId,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	var response map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

func (s *RdsService) DescribeSQLCollectorRetention(id string) (object map[string]interface{}, err error) {
	action := "DescribeSQLCollectorRetention"
	request := map[string]interface{}{
		"DBInstanceId": id,
		"RegionId":     s.client.RegionId,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	var response map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)

		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// WaitForInstance waits for instance to given status
func (s *RdsService) WaitForDBInstance(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	var currentStatus string
	var lastErr error
	for {
		object, err := s.describeDBInstance(id, 0)
		if err != nil {
			if errs.NotFoundError(err) && status == Deleted {
				return nil
			}
			if !isRdsRetryableQueryError(err) {
				return errs.WrapError(err)
			}
			lastErr = err
		} else {
			currentStatus = fmt.Sprint(object["DBInstanceStatus"])
			if status != Deleted && strings.EqualFold(currentStatus, string(status)) {
				return nil
			}
			if status != Deleted && currentStatus == "Deleting" {
				return fmt.Errorf("RDS instance %s is Deleting; cannot reach %s", id, status)
			}
		}
		if !rdsWaitBefore(deadline, helper.DefaultIntervalShort*time.Second) {
			return errs.WrapErrorf(lastErr, "timeout waiting for RDS instance %s to reach %s; last status: %s", id, status, currentStatus)
		}
	}
}

// rdsWaitBefore caps polling sleeps at the operation deadline.
func rdsWaitBefore(deadline time.Time, interval time.Duration) bool {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return false
	}
	if interval > remaining {
		interval = remaining
	}
	time.Sleep(interval)
	return time.Now().Before(deadline)
}

func (s *RdsService) RdsDBInstanceStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeDBInstance(id)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		for _, failState := range failStates {
			if object["DBInstanceStatus"] == failState {
				return object, fmt.Sprint(object["DBInstanceStatus"]), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, object["DBInstanceStatus"]))
			}
		}
		return object, fmt.Sprint(object["DBInstanceStatus"]), nil
	}
}

func (s *RdsService) dbInstanceAutoUpgradeMinorVersionRefreshFuncWithContext(ctx context.Context, id string, deadline time.Time) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		if err := ctx.Err(); err != nil {
			return nil, "", errs.WrapError(err)
		}
		budget, ok := remainingLifecycleBudget(deadline)
		if !ok {
			return nil, "", errs.WrapError(fmt.Errorf("timeout budget is exhausted while waiting for DB instance %q", id))
		}
		object, err := s.DescribeDBInstanceWithContext(ctx, id, budget)
		if err != nil {
			return nil, "", errs.WrapError(err)
		}
		status := fmt.Sprint(object["DBInstanceStatus"])
		if status == "Deleting" {
			return object, status, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, status))
		}
		if status != "Running" {
			return object, status, nil
		}
		return object, fmt.Sprint(object["AutoUpgradeMinorVersion"]), nil
	}
}

func (s *RdsService) dbInstanceStateRefreshFuncWithContext(ctx context.Context, id string, failStates []string, deadline time.Time) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		if err := ctx.Err(); err != nil {
			return nil, "", errs.WrapError(err)
		}
		budget, ok := remainingLifecycleBudget(deadline)
		if !ok {
			return nil, "", errs.WrapError(fmt.Errorf("timeout budget is exhausted while waiting for DB instance %q", id))
		}
		object, err := s.DescribeDBInstanceWithContext(ctx, id, budget)
		if err != nil {
			if isDBInstanceAbsent(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		for _, failState := range failStates {
			if object["DBInstanceStatus"] == failState {
				return object, fmt.Sprint(object["DBInstanceStatus"]), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, object["DBInstanceStatus"]))
			}
		}
		return object, fmt.Sprint(object["DBInstanceStatus"]), nil
	}
}

var dbInstanceDeletePollInterval = 10 * time.Second

type dbInstanceExistenceReader interface {
	DescribeDBInstanceWithTimeout(id string, timeout time.Duration) (map[string]interface{}, error)
}

func isDBInstanceAbsent(err error) bool {
	for {
		e, ok := err.(*errs.ComplexError)
		if !ok {
			return false
		}
		if e.Err != nil {
			return strings.HasPrefix(e.Err.Error(), errs.ResourceNotfound)
		}
		err = e.Cause
	}
}

func waitForDBInstanceDeleted(reader dbInstanceExistenceReader, id string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		budget, ok := remainingLifecycleBudget(deadline)
		if !ok {
			return errs.WrapError(errs.Error("timeout while waiting for DB instance %s to be deleted", id))
		}
		if _, err := reader.DescribeDBInstanceWithTimeout(id, budget); err != nil {
			if isDBInstanceAbsent(err) {
				return nil
			}
			return errs.WrapError(err)
		}
		if !rdsWaitBefore(deadline, dbInstanceDeletePollInterval) {
			return errs.WrapError(errs.Error("timeout while waiting for DB instance %s to be deleted", id))
		}
	}
}

func (s *RdsService) RdsDBInstanceNodeIdRefreshFunc(id string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		describeDBInstanceHAConfigObject, err := s.DescribeDBInstanceHAConfig(id)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		hostInstanceInfos := describeDBInstanceHAConfigObject["HostInstanceInfos"].(map[string]interface{})["NodeInfo"].([]interface{})
		var nodeId string
		for _, val := range hostInstanceInfos {
			item := val.(map[string]interface{})
			nodeType := item["NodeType"].(string)
			if nodeType == "Master" {
				nodeId = item["NodeId"].(string)
				break // 停止遍历
			}
		}
		return describeDBInstanceHAConfigObject, fmt.Sprint(nodeId), nil
	}

}
func (s *RdsService) RdsTaskStateRefreshFunc(id string, taskAction string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeTasks(id)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		taskProgressInfos := object["Items"].(map[string]interface{})["TaskProgressInfo"].([]interface{})
		for _, t := range taskProgressInfos {
			t := t.(map[string]interface{})
			if t["TaskAction"] == taskAction {
				return object, t["Status"].(string), nil
			}
		}

		return object, "Pending", nil
	}
}

// WaitForDBParameter waits for instance parameter to given value.
// Status of DB instance is Running after ModifyParameters API was
// call, so we can not just wait for instance status become
// Running, we should wait until parameters have expected values.
func (s *RdsService) WaitForDBParameter(instanceId string, timeout int, expects, ignoreParams map[string]string) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	for {
		object, err := s.DescribeParameters(instanceId)
		if err != nil {
			return errs.WrapError(err)
		}
		var actuals = make(map[string]string)
		dBInstanceParameters := object["RunningParameters"].(map[string]interface{})["DBInstanceParameter"].([]interface{})
		for _, i := range dBInstanceParameters {
			i := i.(map[string]interface{})
			if i["ParameterName"] == nil || i["ParameterValue"] == nil {
				continue
			}
			actuals[i["ParameterName"].(string)] = i["ParameterValue"].(string)
		}
		dBInstanceParameters = object["ConfigParameters"].(map[string]interface{})["DBInstanceParameter"].([]interface{})
		for _, i := range dBInstanceParameters {
			i := i.(map[string]interface{})
			if i["ParameterName"] == nil || i["ParameterValue"] == nil {
				continue
			}
			actuals[i["ParameterName"].(string)] = i["ParameterValue"].(string)
		}

		match := true

		gotValue := ""
		expectedValue := ""

		for name, expect := range expects {
			if _, ok := ignoreParams[name]; ok {
				log.Printf("Sync DB instance parameters. Ignore parameter: %s", name)
				continue
			} else {
				if actual, ok := actuals[name]; ok {
					if expect != actual {
						match = false
						gotValue = actual
						expectedValue = expect
						break
					}
				} else {
					match = false
				}
			}
		}

		if match {
			break
		}

		time.Sleep(helper.DefaultIntervalShort * time.Second)

		if time.Now().After(deadline) {
			return errs.WrapErrorf(err, errs.WaitTimeoutMsg, instanceId, helper.GetFunc(1), timeout, gotValue, expectedValue, errs.ProviderERROR)
		}
	}
	return nil
}

func (s *RdsService) WaitForDBConnection(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	for {
		object, err := s.DescribeDBConnection(id)
		if err != nil {
			if errs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return errs.WrapError(err)
			}
		}
		if object != nil && object["ConnectionString"] != "" {
			return nil
		}
		if time.Now().After(deadline) {
			return errs.WrapErrorf(err, errs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, object["ConnectionString"], id, errs.ProviderERROR)
		}
	}
}

func (s *RdsService) WaitForDBReadWriteSplitting(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	for {
		object, err := s.DescribeDBReadWriteSplittingConnection(id)
		if err != nil {
			if errs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return errs.WrapError(err)
			}
		}
		if err == nil {
			break
		}
		time.Sleep(helper.DefaultIntervalShort * time.Second)
		if time.Now().After(deadline) {
			return errs.WrapErrorf(err, errs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, object["ConnectionString"], id, errs.ProviderERROR)
		}
	}
	return nil
}

func (s *RdsService) WaitForAccountPrivilege(id, dbName string, status Status, timeout int) error {
	parts, err := helper.ParseResourceId(id, 3)
	if err != nil {
		return errs.WrapError(err)
	}
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	for {
		object, err := s.DescribeDBDatabase(parts[0] + ":" + dbName)
		if err != nil {
			if errs.NotFoundError(err) && status == Deleted {
				return nil
			}
			return errs.WrapError(err)
		}

		ready := false
		if object != nil {
			accountPrivilegeInfos := object["Accounts"].(map[string]interface{})["AccountPrivilegeInfo"].([]interface{})
			for _, account := range accountPrivilegeInfos {
				// At present, postgresql response has a bug, DBOwner will be changed to ALL
				// At present, sqlserver response has a bug, DBOwner will be changed to DbOwner
				account := account.(map[string]interface{})
				if account["Account"] == parts[1] && (account["AccountPrivilege"] == parts[2] || (parts[2] == "DBOwner" && (account["AccountPrivilege"] == "ALL" || account["AccountPrivilege"] == "DbOwner"))) {
					ready = true
					break
				}
			}
		}
		if status == Deleted && !ready {
			break
		}
		if status != Deleted && ready {
			break
		}
		if !rdsWaitBefore(deadline, helper.DefaultIntervalShort*time.Second) {
			return errs.WrapErrorf(err, errs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, "", id, errs.ProviderERROR)
		}
	}
	return nil
}

func (s *RdsService) WaitForAccountPrivilegeRevoked(id, dbName string, timeout int) error {
	parts, err := helper.ParseResourceId(id, 3)
	if err != nil {
		return errs.WrapError(err)
	}
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	for {
		object, err := s.DescribeDBDatabase(parts[0] + ":" + dbName)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil
			}
			return errs.WrapError(err)
		}

		exist := false
		if object != nil {
			accountPrivilegeInfo := object["Accounts"].(map[string]interface{})["AccountPrivilegeInfo"].([]interface{})
			for _, account := range accountPrivilegeInfo {
				account := account.(map[string]interface{})
				if account["Account"] == parts[1] && (account["AccountPrivilege"] == parts[2] || (parts[2] == "DBOwner" && account["AccountPrivilege"] == "ALL")) {
					exist = true
					break
				}
			}
		}

		if !exist {
			break
		}
		if !rdsWaitBefore(deadline, helper.DefaultIntervalShort*time.Second) {
			return errs.WrapErrorf(err, errs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, "", dbName, errs.ProviderERROR)
		}

	}
	return nil
}

func (s *RdsService) WaitForDBDatabase(id string, status Status, timeout int) error {
	return s.waitForDBDatabaseUntil(id, status, time.Now().Add(time.Duration(timeout)*time.Second))
}

func (s *RdsService) waitForDBDatabaseUntil(id string, status Status, deadline time.Time) error {
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return errs.WrapError(err)
	}
	var lastErr error
	var currentStatus string
	for {
		object, err := s.describeDBDatabase(id, 0)
		if err != nil {
			if errs.NotFoundError(err) && status == Deleted {
				return nil
			}
			if !isRdsRetryableQueryError(err) && !(status == Deleted && rdsErrorHasCode(err, dbInstanceStatusErrorCodes...)) {
				return errs.WrapError(err)
			}
			lastErr = err
		} else if object != nil {
			currentStatus = fmt.Sprint(object["DBStatus"])
			if status != Deleted && object["DBName"] == parts[1] {
				return nil
			}
		}
		if !rdsWaitBefore(deadline, helper.DefaultIntervalShort*time.Second) {
			return errs.WrapErrorf(lastErr, "timeout waiting for RDS database %s to reach %s; last status: %s", id, status, currentStatus)
		}
	}
}

// turn period to TimeType
func (s *RdsService) TransformPeriod2Time(period int, chargeType string) (ut int, tt common.TimeType) {
	if chargeType == string(Postpaid) {
		return 1, common.Day
	}

	if period >= 1 && period <= 9 {
		return period, common.Month
	}

	if period == 12 {
		return 1, common.Year
	}

	if period == 24 {
		return 2, common.Year
	}
	return 0, common.Day

}

// turn TimeType to Period
func (s *RdsService) TransformTime2Period(ut int, tt common.TimeType) (period int) {
	if tt == common.Year {
		return 12 * ut
	}

	return ut

}

func (s *RdsService) flattenDBSecurityIPs(list []interface{}) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(list))
	for _, i := range list {
		i := i.(map[string]interface{})
		l := map[string]interface{}{
			"security_ips": i["SecurityIPList"],
		}
		result = append(result, l)
	}
	return result
}

// FlattenDBSecurityIPs is the exported wrapper for the unexported
// flattenDBSecurityIPs helper. The RDS product migration moved the ACC check
// helper that calls it into the external rds_test package, which cannot refer
// to the unexported method. It is a 1:1 delegation that changes no behavior.
func (s *RdsService) FlattenDBSecurityIPs(list []interface{}) []map[string]interface{} {
	return s.flattenDBSecurityIPs(list)
}

func (s *RdsService) setInstanceTags(d *schema.ResourceData) error {
	if d.HasChange("tags") {
		added, removed := tftags.ParsingTags(d)
		client := s.client
		var err error
		removedTagKeys := make([]string, 0)
		for _, v := range removed {
			if !tftags.IgnoredTags(v, "") {
				removedTagKeys = append(removedTagKeys, v)
			}
		}
		if len(removedTagKeys) > 0 {
			action := "UnTagResources"
			request := map[string]interface{}{
				"RegionId":     s.client.RegionId,
				"ResourceType": "INSTANCE",
				"ResourceId.1": d.Id(),
				"SourceIp":     s.client.SourceIp,
			}
			for i, key := range removedTagKeys {
				request[fmt.Sprintf("TagKey.%d", i+1)] = key
			}
			wait := helper.IncrementalWait(1*time.Second, 2*time.Second)
			err = retry.Retry(10*time.Minute, func() *retry.RetryError {
				response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(action, response, request)
				return nil
			})
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}

		if len(added) > 0 {
			action := "TagResources"
			request := map[string]interface{}{
				"RegionId":     s.client.RegionId,
				"ResourceType": "INSTANCE",
				"ResourceId.1": d.Id(),
			}
			count := 1
			for key, value := range added {
				request[fmt.Sprintf("Tag.%d.Key", count)] = key
				request[fmt.Sprintf("Tag.%d.Value", count)] = value
				count++
			}

			wait := helper.IncrementalWait(1*time.Second, 2*time.Second)
			err = retry.Retry(10*time.Minute, func() *retry.RetryError {
				response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(action, response, request)
				return nil
			})
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
		if err := s.WaitForDBInstance(d.Id(), Running, DefaultLongTimeout); err != nil {
			return errs.WrapError(err)
		}
	}

	return nil
}

func (s *RdsService) describeTags(d *schema.ResourceData) (tags []tftags.Tag, err error) {
	action := "DescribeTags"
	request := map[string]interface{}{
		"DBInstanceId": d.Id(),
		"RegionId":     s.client.RegionId,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	var response map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return s.respToTags(response["Items"].(map[string]interface{})["TagInfos"].([]interface{})), nil
}

func (s *RdsService) respToTags(tagSet []interface{}) (tags []tftags.Tag) {
	result := make([]tftags.Tag, 0, len(tagSet))
	for _, t := range tagSet {
		t := t.(map[string]interface{})
		tag := tftags.Tag{
			Key:   t["TagKey"].(string),
			Value: t["TagValue"].(string),
		}
		result = append(result, tag)
	}

	return result
}

func (s *RdsService) tagsToMap(tags []tftags.Tag) map[string]string {
	result := make(map[string]string)
	for _, t := range tags {
		if !s.ignoreTag(t) {
			result[t.Key] = t.Value
		}
	}

	return result
}

func (s *RdsService) ignoreTag(t tftags.Tag) bool {
	filter := []string{"^aliyun", "^acs:", "^http://", "^https://"}
	for _, v := range filter {
		log.Printf("[DEBUG] Matching prefix %v with %v\n", v, t.Key)
		ok, _ := regexp.MatchString(v, t.Key)
		if ok {
			log.Printf("[DEBUG] Found Alibaba Cloud specific t %s (val: %s), ignoring.\n", t.Key, t.Value)
			return true
		}
	}
	return false
}

func (s *RdsService) tagsToString(tags []tftags.Tag) string {
	v, _ := json.Marshal(s.tagsToMap(tags))

	return string(v)
}

func (s *RdsService) DescribeDBProxy(id string) (object map[string]interface{}, err error) {
	action := "DescribeDBProxy"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	object = make(map[string]interface{})
	v, err := jsonpath.Get("$.DBProxyConnectStringItems", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.DBProxyConnectStringItems", response)
	}
	if dbProxyInstanceType, ok := response["DBProxyInstanceType"]; ok {
		object["DBProxyInstanceType"] = dbProxyInstanceType
	}
	object["DBProxyInstanceStatus"] = response["DBProxyInstanceStatus"]
	if dBProxyInstanceNum, ok := response["DBProxyInstanceNum"]; ok {
		object["DBProxyInstanceNum"] = dBProxyInstanceNum
	}
	if dBProxyPersistentConnectionStatus, ok := response["DBProxyPersistentConnectionStatus"]; ok {
		object["DBProxyPersistentConnectionStatus"] = dBProxyPersistentConnectionStatus
	}
	if dBProxyInstanceCurrentMinorVersion, ok := response["DBProxyInstanceCurrentMinorVersion"]; ok {
		object["DBProxyInstanceCurrentMinorVersion"] = dBProxyInstanceCurrentMinorVersion
	}
	if dBProxyInstanceLatestMinorVersion, ok := response["DBProxyInstanceLatestMinorVersion"]; ok {
		object["DBProxyInstanceLatestMinorVersion"] = dBProxyInstanceLatestMinorVersion
	}
	if dBProxyServiceStatus, ok := response["DBProxyServiceStatus"]; ok {
		object["DBProxyServiceStatus"] = dBProxyServiceStatus
	}
	if dBProxyServiceStatus, ok := response["DBProxyInstanceName"]; ok {
		object["DBProxyInstanceName"] = dBProxyServiceStatus
	}
	if dBProxyConnectStringItems, ok := v.(map[string]interface{})["DBProxyConnectStringItems"].([]interface{}); ok {
		var innerItem, outerItem map[string]interface{}
		for _, item := range dBProxyConnectStringItems {
			if itemMap, ok := item.(map[string]interface{}); ok {
				netTypeStr, okStr := itemMap["DBProxyConnectStringNetType"].(string)
				netTypeInt, okInt := itemMap["DBProxyConnectStringNetWorkType"].(float64)

				if (okStr && netTypeStr == "InnerString") || (okInt && int(netTypeInt) == 2) {
					innerItem = itemMap
				} else if (okStr && netTypeStr == "OuterString") || (okInt && int(netTypeInt) == 0) {
					outerItem = itemMap
				}
			}
		}

		if innerItem == nil {
			return nil, errs.WrapErrorf(errs.NotFoundErr("DBProxyConnectStringItems", id), errs.NotFoundMsg, errs.ProviderERROR)
		}

		object["DBProxyVpcId"] = innerItem["DBProxyVpcId"]
		object["DBProxyVswitchId"] = innerItem["DBProxyVswitchId"]

		if outerItem != nil {
			object["DBProxyConnectString"] = outerItem["DBProxyConnectString"]
			object["DBProxyConnectStringPort"] = outerItem["DBProxyConnectStringPort"]
		} else {
			log.Printf("[WARN] No OuterString item found for resource %s", id)
		}
	}

	return object, nil
}

func (s *RdsService) DescribeDBProxyEndpoint(id string, endpointName string) (object map[string]interface{}, err error) {
	action := "DescribeDBProxyEndpoint"
	request := map[string]interface{}{
		"RegionId":          s.client.RegionId,
		"DBInstanceId":      id,
		"DBProxyEndpointId": endpointName,
		"SourceIp":          s.client.SourceIp,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound", "Endpoint.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

func (s *RdsService) DescribeRdsProxyEndpoint(id string) (object map[string]interface{}, err error) {
	action := "DescribeDBProxyEndpoint"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound", "Endpoint.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

func (s *RdsService) DescribeRdsParameterGroup(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeParameterGroup"
	request := map[string]interface{}{
		"RegionId":         s.client.RegionId,
		"ParameterGroupId": id,
	}
	response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ParamGroupsNotExistError"}) {
			err = errs.WrapErrorf(errs.NotFoundErr("RdsParameterGroup", id), errs.NotFoundMsg, errs.ProviderERROR)
			return object, err
		}
		err = errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		return object, err
	}
	logs.AddDebug(action, response, request)
	v, err := jsonpath.Get("$.ParamGroup.ParameterGroup", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.ParamGroup.ParameterGroup", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, errs.WrapErrorf(errs.NotFoundErr("RDS", id), errs.NotFoundWithResponse, response)
	} else {
		if v.([]interface{})[0].(map[string]interface{})["ParameterGroupId"].(string) != id {
			return object, errs.WrapErrorf(errs.NotFoundErr("RDS", id), errs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *RdsService) DescribeRdsAccount(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeAccounts"
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		err = errs.WrapError(err)
		return
	}
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"SourceIp":     s.client.SourceIp,
		"AccountName":  parts[1],
		"DBInstanceId": parts[0],
	}
	response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		if rdsErrorHasCode(err, "InvalidDBInstanceId.NotFound", "InvalidAccountName.NotFound") {
			err = errs.WrapErrorf(errs.NotFoundErr("RdsAccount", id), errs.NotFoundMsg, errs.ProviderERROR)
			return object, err
		}
		if rdsErrorHasCode(err, dbInstanceStatusErrorCodes...) {
			err = s.confirmRdsChildError(parts[0], err)
		}
		err = errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		return object, err
	}
	logs.AddDebug(action, response, request)
	v, err := jsonpath.Get("$.Accounts.DBInstanceAccount", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Accounts.DBInstanceAccount", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, errs.WrapErrorf(errs.NotFoundErr("RDS", id), errs.NotFoundWithResponse, response)
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *RdsService) RdsAccountStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeRdsAccount(id)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		for _, failState := range failStates {
			if object["AccountStatus"].(string) == failState {
				return object, object["AccountStatus"].(string), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, object["AccountStatus"].(string)))
			}
		}
		return object, object["AccountStatus"].(string), nil
	}
}

func (s *RdsService) DescribeRdsBackup(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeBackups"
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		err = errs.WrapError(err)
		return
	}
	request := map[string]interface{}{
		"SourceIp":     s.client.SourceIp,
		"BackupId":     parts[1],
		"DBInstanceId": parts[0],
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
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
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Items.Backup", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Items.Backup", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, errs.WrapErrorf(errs.NotFoundErr("RDS", id), errs.NotFoundWithResponse, response)
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *RdsService) DescribeBackupTasks(id string, backupJobId string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeBackupTasks"
	request := map[string]interface{}{
		"SourceIp":     s.client.SourceIp,
		"DBInstanceId": id,
		"BackupJobId":  backupJobId,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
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
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Items.BackupJob", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Items.BackupJob", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, errs.WrapErrorf(errs.NotFoundErr("RDS", id), errs.NotFoundWithResponse, response)
	} else {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["BackupJobId"]) != backupJobId {
			return object, errs.WrapErrorf(errs.NotFoundErr("RDS", id), errs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *RdsService) RdsBackupStateRefreshFunc(id string, backupJobId string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeBackupTasks(id, backupJobId)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		for _, failState := range failStates {
			if object["BackupStatus"] == failState {
				return object, object["BackupStatus"].(string), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, object["BackupStatus"]))
			}
		}
		return object, object["BackupStatus"].(string), nil
	}
}

func (s *RdsService) DescribeDBInstanceHAConfig(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeDBInstanceHAConfig"
	request := map[string]interface{}{
		"SourceIp":     s.client.SourceIp,
		"DBInstanceId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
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
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}

func (s *RdsService) DescribeRdsCloneDbInstance(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeDBInstanceAttribute"
	request := map[string]interface{}{
		"SourceIp":     s.client.SourceIp,
		"DBInstanceId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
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
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Items.DBInstanceAttribute", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Items.DBInstanceAttribute", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, errs.WrapErrorf(errs.NotFoundErr("RDS", id), errs.NotFoundWithResponse, response)
	} else {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["DBInstanceId"]) != id {
			return object, errs.WrapErrorf(errs.NotFoundErr("RDS", id), errs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}
func (s *RdsService) DescribePGHbaConfig(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribePGHbaConfig"
	request := map[string]interface{}{
		"SourceIp":     s.client.SourceIp,
		"DBInstanceId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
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
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}

func (s *RdsService) DescribeHADiagnoseConfig(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeHADiagnoseConfig"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"SourceIp":     s.client.SourceIp,
		"DBInstanceId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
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
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}

func (s *RdsService) DescribeUpgradeMajorVersionPrecheckTask(id string, taskId int) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "DescribeUpgradeMajorVersionPrecheckTask"
	request := map[string]interface{}{
		"SourceIp":     s.client.SourceIp,
		"DBInstanceId": id,
		"TaskId":       taskId,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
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
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Items", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Items", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, errs.WrapErrorf(errs.NotFoundErr("RDS", id), errs.NotFoundWithResponse, response)
	} else {
		actualTaskId, err := convert.FormatInt(v.([]interface{})[0].(map[string]interface{})["TaskId"])
		if err != nil {
			return nil, err
		}
		if actualTaskId != taskId {
			return object, errs.WrapErrorf(errs.NotFoundErr("RDS", id), errs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *RdsService) RdsUpgradeMajorVersionRefreshFunc(id string, taskId int, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeUpgradeMajorVersionPrecheckTask(id, taskId)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		for _, failState := range failStates {
			if object["Result"] == failState {
				return object, object["Result"].(string), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, object["Result"]))
			}
		}
		return object, object["Result"].(string), nil
	}
}

func (s *RdsService) DescribeRdsServiceLinkedRole(id string) (*ram.GetRoleResponse, error) {
	response := &ram.GetRoleResponse{}
	request := ram.CreateGetRoleRequest()
	request.RegionId = s.client.RegionId
	request.RoleName = id
	err := retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err := s.client.WithRamClient(func(ramClient *ram.Client) (interface{}, error) {
			return ramClient.GetRole(request)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{errs.ThrottlingUser}) {
				time.Sleep(2 * time.Second)
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		response, _ = raw.(*ram.GetRoleResponse)
		return nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"EntityNotExist.Role"}) {
			return response, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return response, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

func (s *RdsService) RdsDBProxyStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeDBProxy(id)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		for _, failState := range failStates {
			if object["DBProxyInstanceStatus"] == failState {
				return object, fmt.Sprint(object["DBProxyInstanceStatus"]), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, object["DBProxyInstanceStatus"]))
			}
		}
		return object, fmt.Sprint(object["DBProxyInstanceStatus"]), nil
	}
}

func (s *RdsService) GetDbProxyInstanceSsl(id string) (object map[string]interface{}, err error) {
	action := "GetDbProxyInstanceSsl"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("RDS", id), errs.NotFoundWithResponse, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	v, err := jsonpath.Get("$.DbProxyCertListItems.DbProxyCertListItems", response)
	if err != nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("RDS", id), errs.NotFoundWithResponse, response)
	}
	if len(v.([]interface{})) < 1 {
		return object, nil
	}
	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *RdsService) DescribeInstanceCrossBackupPolicy(id string) (object map[string]interface{}, err error) {
	action := "DescribeInstanceCrossBackupPolicy"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": id,
		"SourceIp":     s.client.SourceIp,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if v, ok := response["BackupEnabled"]; ok && v.(string) == "Disabled" {
		return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

func (s *RdsService) FindKmsRoleArnDdr(k string) (string, error) {
	action := "DescribeKey"
	var response map[string]interface{}
	var err error
	client := s.client
	request := make(map[string]interface{})
	request["KeyId"] = k
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Kms", "2016-01-20", action, nil, request, true)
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
		return "", errs.WrapErrorf(err, errs.DataDefaultErrorMsg, k, action, errs.AlibabaCloudSdkGoERROR)
	}
	resp, err := jsonpath.Get("$.KeyMetadata.Creator", response)
	if err != nil {
		return "", errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.VersionIds.VersionId", response)
	}
	return strings.Join([]string{"acs:ram::", fmt.Sprint(resp), ":role/aliyunrdsinstanceencryptiondefaultrole"}, ""), nil
}

func (s *RdsService) DescribeRdsNode(id string) (object map[string]interface{}, err error) {
	client := s.client
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return nil, errs.WrapError(err)
	}
	action := "DescribeDBInstanceAttribute"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DBInstanceId": parts[0],
		"SourceIp":     s.client.SourceIp,
	}
	var response map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Items.DBInstanceAttribute", response)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Items.DBInstanceAttribute", response)
	}
	if len(v.([]interface{})) < 1 {
		return nil, errs.WrapErrorf(errs.NotFoundErr("DBAccount", id), errs.NotFoundMsg, errs.ProviderERROR)
	}

	dbNodeList := v.([]interface{})[0].(map[string]interface{})
	if dbNodesList, ok := dbNodeList["DBClusterNodes"]; ok && dbNodesList != nil {
		if nodeList, ok := dbNodesList.(map[string]interface{})["DBClusterNode"].([]interface{}); ok {
			if len(nodeList) < 3 {
				return nil, errs.WrapErrorf(errs.NotFoundErr("DBAccount", id), errs.NotFoundMsg, errs.ProviderERROR)
			}
			for _, node := range nodeList {
				nodeId := node.(map[string]interface{})["NodeId"]
				if nodeId.(string) == parts[1] {
					object = node.(map[string]interface{})
					object["DBInstanceId"] = dbNodeList["DBInstanceId"]
					break
				}
			}
		}
	}
	return object, nil
}

func (s *RdsService) DescribeDBInstanceEndpoints(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return nil, errs.WrapError(err)
	}
	_, err = s.DescribeDBInstance(parts[0])
	if err != nil {
		return nil, errs.WrapError(err)
	}
	action := "DescribeDBInstanceEndpoints"
	request := map[string]interface{}{
		"SourceIp":             s.client.SourceIp,
		"DBInstanceId":         parts[0],
		"DBInstanceEndpointId": parts[1],
		"RegionId":             s.client.RegionId,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(3*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstance.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Data.DBInstanceEndpoints", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Data.DBInstanceEndpoints", response)
	}
	if endpoints, ok := v.(map[string]interface{})["DBInstanceEndpoint"].([]interface{}); ok {
		if len(endpoints) < 1 {
			return nil, errs.WrapErrorf(errs.NotFoundErr("DBInstanceEndpoint", id), errs.NotFoundMsg, errs.ProviderERROR)
		}
		endpoint := endpoints[0].(map[string]interface{})
		object = make(map[string]interface{})
		object["EndpointDescription"] = endpoint["EndpointDescription"]
		object["EndpointType"] = endpoint["EndpointType"]
		object["DBInstanceId"] = parts[0]
		object["DBInstanceEndpointId"] = parts[1]
		nodeList := endpoint["NodeItems"]
		nodeItems := nodeList.(map[string]interface{})["NodeItem"].([]interface{})
		dbNodesMaps := make([]map[string]interface{}, 0)
		if nodeItems != nil && len(nodeItems) > 0 {
			for _, nodeItem := range nodeItems {
				dbNodesListItemMap := map[string]interface{}{}
				dbNodesListItemMap["node_id"] = nodeItem.(map[string]interface{})["NodeId"]
				dbNodesListItemMap["weight"] = nodeItem.(map[string]interface{})["Weight"]
				dbNodesMaps = append(dbNodesMaps, dbNodesListItemMap)
			}
			object["NodeItems"] = dbNodesMaps
		}
		addressList := endpoint["AddressItems"]
		addressItems := addressList.(map[string]interface{})["AddressItem"].([]interface{})
		if addressItems != nil && len(addressItems) > 0 {
			for _, addressItem := range addressItems {
				ipType := addressItem.(map[string]interface{})["IpType"]
				if ipType.(string) == "Private" {
					object["VpcId"] = addressItem.(map[string]interface{})["VpcId"]
					object["IpType"] = addressItem.(map[string]interface{})["IpType"]
					object["IpAddress"] = addressItem.(map[string]interface{})["IpAddress"]
					object["VSwitchId"] = addressItem.(map[string]interface{})["VSwitchId"]
					object["Port"] = addressItem.(map[string]interface{})["Port"]
					object["ConnectionString"] = addressItem.(map[string]interface{})["ConnectionString"]
					object["ConnectionStringPrefix"] = strings.Split(fmt.Sprint(object["ConnectionString"]), ".")[0]
					break
				}
			}
		}
	}
	return object, nil
}

func (s *RdsService) DescribeDBInstanceEndpointPublicAddress(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return nil, errs.WrapError(err)
	}
	action := "DescribeDBInstanceEndpoints"
	request := map[string]interface{}{
		"SourceIp":             s.client.SourceIp,
		"DBInstanceId":         parts[0],
		"DBInstanceEndpointId": parts[1],
		"RegionId":             s.client.RegionId,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(3*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstance.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Data.DBInstanceEndpoints", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Data.DBInstanceEndpoints", response)
	}
	if endpoints, ok := v.(map[string]interface{})["DBInstanceEndpoint"].([]interface{}); ok {
		if len(endpoints) < 1 {
			return nil, errs.WrapErrorf(errs.NotFoundErr("DBInstanceEndpoint", id), errs.NotFoundMsg, errs.ProviderERROR)
		}
		endpoint := endpoints[0].(map[string]interface{})
		object = make(map[string]interface{})
		object["DBInstanceId"] = parts[0]
		object["DBInstanceEndpointId"] = parts[1]
		addressList := endpoint["AddressItems"]
		addressItems := addressList.(map[string]interface{})["AddressItem"].([]interface{})
		if addressItems != nil && len(addressItems) > 0 {
			for _, addressItem := range addressItems {
				ipType := addressItem.(map[string]interface{})["IpType"]
				if ipType.(string) == "Public" {
					object["IpType"] = addressItem.(map[string]interface{})["IpType"]
					object["IpAddress"] = addressItem.(map[string]interface{})["IpAddress"]
					object["Port"] = addressItem.(map[string]interface{})["Port"]
					object["ConnectionString"] = addressItem.(map[string]interface{})["ConnectionString"]
					object["ConnectionStringPrefix"] = strings.Split(fmt.Sprint(object["ConnectionString"]), ".")[0]
					break
				}
			}
		}
		if _, ok := object["IpType"]; !ok {
			return nil, errs.WrapErrorf(errs.NotFoundErr("DBInstanceEndpointPublicAddress", id), errs.NotFoundMsg, errs.ProviderERROR)
		}
	}
	return object, nil
}

func (s *RdsService) DescribeAllWhitelistTemplate(name string) (object map[string]interface{}, err error) {
	action := "DescribeAllWhitelistTemplate"
	request := map[string]interface{}{
		"RegionId":          s.client.RegionId,
		"MaxRecordsPerPage": 1000,
		"PageNumbers":       1,
	}
	client := s.client
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	object = make(map[string]interface{})
	v, err := jsonpath.Get("$.Data.Templates", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Data.Templates", response)
	}
	if templatesList, ok := v.([]interface{}); ok {
		for _, item := range templatesList {
			if itemMap, ok := item.(map[string]interface{}); ok {
				templateName, ok := itemMap["TemplateName"].(string)
				if !ok {
					continue
				}

				if templateName == name {
					object["UserId"] = itemMap["UserId"]
					object["TemplateName"] = itemMap["TemplateName"]
					object["Id"] = itemMap["Id"]
					object["Ips"] = itemMap["Ips"]
					object["TemplateId"] = itemMap["TemplateId"]
					return object, nil
				}
			} else {
				log.Printf("[WARN] Unexpected template item type: %T", item)
			}
		}
	} else {
		log.Printf("[WARN] Templates is not an array: %T", v)
	}
	return nil, errs.WrapErrorf(errs.NotFoundErr("TemplateName", "test02"), errs.NotFoundMsg, errs.ProviderERROR)
}

func (s *RdsService) DescribeWhitelistTemplate(name string) (object map[string]interface{}, err error) {
	return s.describeWhitelistTemplate(name, func(action string, request map[string]interface{}) (map[string]interface{}, error) {
		return s.client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	})
}

func (s *RdsService) describeWhitelistTemplate(name string, post func(string, map[string]interface{}) (map[string]interface{}, error)) (object map[string]interface{}, err error) {
	action := "DescribeWhitelistTemplate"
	request := map[string]interface{}{
		"RegionId":   s.client.RegionId,
		"TemplateId": name,
	}
	response, err := post(action, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"WhitelistTemplateId.NotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	object = make(map[string]interface{})
	v, err := jsonpath.Get("$.Data.Template", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Data.Template", response)
	}
	templateMap, ok := v.(map[string]interface{})
	if !ok {
		return nil, errs.WrapErrorf(errs.Error("Failed to parse Template as map"), errs.FailedGetAttributeMsg, action, "$.Data.Template", response)
	}

	object["UserId"] = templateMap["UserId"]
	object["TemplateName"] = templateMap["TemplateName"]
	object["Id"] = templateMap["Id"]
	object["Ips"] = templateMap["Ips"]
	object["TemplateId"] = templateMap["TemplateId"]

	return object, nil
}
