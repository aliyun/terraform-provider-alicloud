package rds

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	retry "github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

// The DB instance security group rule APIs are shared by the
// alicloud_rds_db_instance_security_group_rule resource and the matching data
// source, so their actions, error codes, response types and describe helper
// live here rather than in either consumer's file.
const (
	dbInstanceSecurityGroupRuleCreateAction   = "CreateDBInstanceSecurityGroupRule"
	dbInstanceSecurityGroupRuleDescribeAction = "DescribeDBInstanceSecurityGroupRule"
	dbInstanceSecurityGroupRuleModifyAction   = "ModifyDBInstanceSecurityGroupRule"
	dbInstanceSecurityGroupRuleDeleteAction   = "DeleteDBInstanceSecurityGroupRule"
)

// dbInstanceSecurityGroupRuleNotFoundErrorCodes marks a describe/delete whose
// target instance no longer exists, so the resource is removed instead of
// surfacing an error. InvalidDBInstanceId.NotFound is the only not-found code
// in the OpenAPI error catalog of all four rule APIs; a deleted rule is
// detected through the permission list instead, and errs.NotFoundError keeps
// covering unlisted not-exist messages as a safety net.
var dbInstanceSecurityGroupRuleNotFoundErrorCodes = []string{
	"InvalidDBInstanceId.NotFound",
}

// dbInstanceSecurityGroupRuleRetryableErrorCodes are the transient 400 codes
// of the rule APIs: the request concurrency limit was reached (the same code
// is retried for DescribeDatabases in this package) or the generic RDS
// internal error (retried by the account and cross backup policy resources in
// this package). Throttling and 5xx are covered separately by helper.NeedRetry.
var dbInstanceSecurityGroupRuleRetryableErrorCodes = []string{
	"ConcurrentLimit",
	"InternalError",
}

// dbInstanceSecurityGroupRuleDecodeJSON decodes a Describe response field that
// the OpenAPI catalog documents as a JSON string but that the POP gateway
// returns already parsed into an object: RpcPost hands the caller the parsed
// response body, and on this API the documented Data string arrives as a map.
// Both forms carry the same payload, so both decode into the same destination,
// and encoding/json's case-insensitive field matching absorbs any casing drift
// between the two forms. A nil or empty value decodes to the zero value.
func dbInstanceSecurityGroupRuleDecodeJSON(raw interface{}, dst interface{}) error {
	switch v := raw.(type) {
	case nil:
		return nil
	case string:
		if v == "" {
			return nil
		}
		return json.Unmarshal([]byte(v), dst)
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return json.Unmarshal(b, dst)
	}
}

// dbInstanceSecurityGroupData mirrors the nested securityGroup payload.
// RDS 2014-08-15 returns one security group per instance for this feature.
type dbInstanceSecurityGroupData struct {
	Description       string                                  `json:"description"`
	Permissions       []dbInstanceSecurityGroupRulePermission `json:"permissions"`
	RegionId          string                                  `json:"regionId"`
	SecurityGroupId   string                                  `json:"securityGroupId"`
	SecurityGroupName string                                  `json:"securityGroupName"`
}

type dbInstanceSecurityGroupRulePermission struct {
	Rule struct {
		Description  string `json:"description"`
		IpProtocol   string `json:"ipProtocol"`
		PortRange    string `json:"portRange"`
		SourceCidrIp string `json:"sourceCidrIp"`
	} `json:"rule"`
	SecurityGroupRuleId string `json:"securityGroupRuleId"`
}

// dbInstanceSecurityGroupRuleEchoDescription renders a described rule
// description as the value the resource's read-back comparisons, the state
// and the data source report. The rule APIs materialize an unset description
// as the literal string "null" (observed via DescribeDBInstanceSecurityGroupRule
// for a create without the parameter), so "null" is read back as an unset
// description; a description deliberately set to the literal "null" cannot be
// told apart from an unset one by these APIs.
func dbInstanceSecurityGroupRuleEchoDescription(description string) string {
	if description == "null" {
		return ""
	}
	return description
}

// dbInstanceSecurityGroupRuleIsNotFound reports whether an error means the
// instance or the rule no longer exists.
func dbInstanceSecurityGroupRuleIsNotFound(err error) bool {
	return errs.NotFoundError(err) || IsExpectedErrors(err, dbInstanceSecurityGroupRuleNotFoundErrorCodes)
}

// dbInstanceSecurityGroupRuleFindById finds the permission with the given
// securityGroupRuleId.
func dbInstanceSecurityGroupRuleFindById(ctx context.Context, client *connectivity.AliyunClient, instanceId, ruleId string) (*dbInstanceSecurityGroupRulePermission, bool, error) {
	permissions, _, err := dbInstanceSecurityGroupRuleDescribe(ctx, client, instanceId)
	if err != nil {
		return nil, false, err
	}
	for i := range permissions {
		if permissions[i].SecurityGroupRuleId == ruleId {
			return &permissions[i], true, nil
		}
	}
	return nil, false, nil
}

// dbInstanceSecurityGroupRuleDescribe calls DescribeDBInstanceSecurityGroupRule
// and decodes the double-encoded Data field into the permission list plus the
// security group it belongs to. An instance without a security group yields an
// empty list, not an error.
func dbInstanceSecurityGroupRuleDescribe(ctx context.Context, client *connectivity.AliyunClient, instanceId string) ([]dbInstanceSecurityGroupRulePermission, dbInstanceSecurityGroupData, error) {
	request := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": instanceId,
		"SourceIp":     client.SourceIp,
	}
	var group dbInstanceSecurityGroupData
	var response map[string]interface{}
	// Cancellation can return before the RPC callback finishes.
	var responseMu sync.Mutex
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err := retry.RetryContext(ctx, 5*time.Minute, func() *retry.RetryError {
		result, rpcErr := client.RpcPost("Rds", "2014-08-15", dbInstanceSecurityGroupRuleDescribeAction, nil, request, true)
		responseMu.Lock()
		response = result
		responseMu.Unlock()
		if rpcErr != nil {
			if helper.NeedRetry(rpcErr) || IsExpectedErrors(rpcErr, dbInstanceSecurityGroupRuleRetryableErrorCodes) {
				wait()
				return retry.RetryableError(rpcErr)
			}
			return retry.NonRetryableError(rpcErr)
		}
		return nil
	})
	responseMu.Lock()
	defer responseMu.Unlock()
	logs.AddDebug(dbInstanceSecurityGroupRuleDescribeAction, response, request)
	if err != nil {
		return nil, group, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, dbInstanceSecurityGroupRuleDescribeAction, errs.AlibabaCloudSdkGoERROR)
	}

	// An absent or null Data means the instance has no security group. The
	// OpenAPI catalog documents Data as a JSON string whose securityGroup
	// field is another JSON string, but the gateway returns it as an already
	// parsed object; both forms are accepted, and an absent or empty
	// securityGroup inside it still means no security group.
	raw, present := response["Data"]
	if !present || raw == nil {
		return nil, group, nil
	}
	var outer map[string]interface{}
	if err := dbInstanceSecurityGroupRuleDecodeJSON(raw, &outer); err != nil {
		return nil, group, errs.WrapErrorf(err, "decoding the Data field of %s", dbInstanceSecurityGroupRuleDescribeAction)
	}
	if outer == nil {
		return nil, group, nil
	}
	sgRaw, ok := outer["securityGroup"]
	if !ok {
		sgRaw, ok = outer["SecurityGroup"]
	}
	if !ok || sgRaw == nil {
		return nil, group, nil
	}
	if s, ok := sgRaw.(string); ok && s == "" {
		return nil, group, nil
	}
	if err := dbInstanceSecurityGroupRuleDecodeJSON(sgRaw, &group); err != nil {
		return nil, group, errs.WrapErrorf(err, "decoding the securityGroup field of %s", dbInstanceSecurityGroupRuleDescribeAction)
	}
	return group.Permissions, group, nil
}
