package ots

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ots"
	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore"
	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore/search"
	otsTunnel "github.com/aliyun/aliyun-tablestore-go-sdk/tunnel"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

type Service struct {
	client *tfclient.AliyunClient
}

// NewService constructs the OTS (Tablestore) Service from a connectivity client.
func NewService(client *tfclient.AliyunClient) *Service {
	return &Service{client: client}
}

func (s *Service) getPrimaryKeyType(primaryKeyType string) tablestore.PrimaryKeyType {
	var keyType tablestore.PrimaryKeyType
	t := PrimaryKeyTypeString(primaryKeyType)
	switch t {
	case IntegerType:
		keyType = tablestore.PrimaryKeyType_INTEGER
	case StringType:
		keyType = tablestore.PrimaryKeyType_STRING
	case BinaryType:
		keyType = tablestore.PrimaryKeyType_BINARY
	}
	return keyType
}

func ParseDefinedColumnType(colType string) (tablestore.DefinedColumnType, error) {
	switch DefinedColumnTypeString(colType) {
	case DefinedColumnInteger:
		return tablestore.DefinedColumn_INTEGER, nil
	case DefinedColumnString:
		return tablestore.DefinedColumn_STRING, nil
	case DefinedColumnBinary:
		return tablestore.DefinedColumn_BINARY, nil
	case DefinedColumnDouble:
		return tablestore.DefinedColumn_DOUBLE, nil
	case DefinedColumnBoolean:
		return tablestore.DefinedColumn_BOOLEAN, nil
	}
	return 0, errs.WrapError(fmt.Errorf("unsupported defined column type: %s", colType))
}

func (s *Service) ListOtsTable(instanceName string) (table *tablestore.ListTableResponse, err error) {
	if _, err := s.DescribeOtsInstance(instanceName); err != nil {
		return nil, errs.WrapError(err)
	}
	var raw interface{}
	var requestInfo *tablestore.TableStoreClient
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err = s.client.WithTableStoreClient(instanceName, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
			requestInfo = tableStoreClient
			return tableStoreClient.ListTable()
		})
		if err != nil {
			if strings.HasSuffix(err.Error(), "no such host") {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug("ListTable", raw, requestInfo)
		return nil
	})
	if err != nil {
		if strings.HasPrefix(err.Error(), "OTSObjectNotExist") {
			return table, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AliyunTablestoreGoSdk)
		}
		return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, instanceName, "ListTable", errs.AliyunTablestoreGoSdk)
	}
	table, _ = raw.(*tablestore.ListTableResponse)
	if table == nil {
		return table, errs.WrapErrorf(errs.NotFoundErr("OtsTable", instanceName), errs.NotFoundMsg, errs.ProviderERROR)
	}
	return
}

func (s *Service) DescribeOtsTable(id string) (*tablestore.DescribeTableResponse, error) {
	table := &tablestore.DescribeTableResponse{}
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return table, errs.WrapError(err)
	}
	instanceName, tableName := parts[0], parts[1]
	request := new(tablestore.DescribeTableRequest)
	request.TableName = tableName

	if _, err := s.DescribeOtsInstance(instanceName); err != nil {
		return table, errs.WrapError(err)
	}
	var raw interface{}
	var requestInfo *tablestore.TableStoreClient
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err = s.client.WithTableStoreClient(instanceName, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
			requestInfo = tableStoreClient
			return tableStoreClient.DescribeTable(request)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, errs.OtsTableIsTemporarilyUnavailable) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug("DescribeTable", raw, requestInfo, request)
		return nil
	})
	if err != nil {
		if strings.HasPrefix(err.Error(), "OTSObjectNotExist") {
			return table, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AliyunTablestoreGoSdk)
		}
		return table, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeTable", errs.AliyunTablestoreGoSdk)
	}
	table, _ = raw.(*tablestore.DescribeTableResponse)
	if table == nil || table.TableMeta == nil || table.TableMeta.TableName != tableName {
		return table, errs.WrapErrorf(errs.NotFoundErr("OtsTable", id), errs.NotFoundMsg, errs.ProviderERROR)
	}
	return table, nil
}

func (s *Service) WaitForOtsTable(instanceName, tableName string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	id := fmt.Sprintf("%s%s%s", instanceName, COLON_SEPARATED, tableName)

	for {
		object, err := s.DescribeOtsTable(id)
		if err != nil {
			if errs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return errs.WrapError(err)
			}
		}
		if object.TableMeta.TableName == tableName && status != Deleted {
			return nil
		}
		if time.Now().After(deadline) {
			return errs.WrapErrorf(err, errs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, object.TableMeta.TableName, tableName, errs.ProviderERROR)
		}

	}
}

// Convert tablestore.PrimaryKeyType to PrimaryKeyTypeString
func (s *Service) convertPrimaryKeyType(t tablestore.PrimaryKeyType) PrimaryKeyTypeString {
	var typeString PrimaryKeyTypeString
	switch t {
	case tablestore.PrimaryKeyType_INTEGER:
		typeString = IntegerType
	case tablestore.PrimaryKeyType_BINARY:
		typeString = BinaryType
	case tablestore.PrimaryKeyType_STRING:
		typeString = StringType
	}
	return typeString
}

func ConvertDefinedColumnType(t tablestore.DefinedColumnType) (DefinedColumnTypeString, error) {
	switch t {
	case tablestore.DefinedColumn_INTEGER:
		return DefinedColumnInteger, nil
	case tablestore.DefinedColumn_STRING:
		return DefinedColumnString, nil
	case tablestore.DefinedColumn_BINARY:
		return DefinedColumnBinary, nil
	case tablestore.DefinedColumn_DOUBLE:
		return DefinedColumnDouble, nil
	case tablestore.DefinedColumn_BOOLEAN:
		return DefinedColumnBoolean, nil
	}
	return "", errs.WrapError(fmt.Errorf("unsupported defined column type: %v", t))
}

func FindDefinedColumn(columns []*tablestore.DefinedColumnSchema, target *tablestore.DefinedColumnSchema) ColumnFindResult {
	for _, column := range columns {
		if column.Name == target.Name {
			if column.ColumnType == target.ColumnType {
				return ExistEqual
			}
			return ExistNotEqual
		}
	}
	return NotExist
}

type ColumnFindResult int32

const (
	ExistEqual    ColumnFindResult = 1
	ExistNotEqual ColumnFindResult = 2
	NotExist      ColumnFindResult = 3
)

func (s *Service) ListOtsInstance(maxResults int) (allInstanceNames []string, err error) {
	actionPath := "/v2/openapi/listinstances"
	request := make(map[string]*string)
	request["RegionId"] = helper.StringPointer(s.client.RegionId)
	request["MaxResults"] = helper.StringPointer(strconv.Itoa(maxResults))
	seenTokens := make(map[string]struct{})

	for {
		resp, err := OtsRestApiGetWithRetry(s.client, "tablestore", "2020-12-09", actionPath, request)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ots_instances", actionPath, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(actionPath, resp, request)

		// resp struct: {"_headers": {...}, "body": {...}}
		respBody, ok := resp["body"].(map[string]interface{})
		if !ok {
			return allInstanceNames, errs.WrapErrorf(errors.New("parse resp body to map[string]interface{} failed"), errs.DefaultErrorMsg, "instance:*", actionPath, errs.AlibabaCloudSdkGoERROR)
		}
		// respBody["Instances"] struct: [{}, {}, {}]
		instanceMaps := respBody["Instances"]
		// Convert map to json string
		instancesJSON, err := json.Marshal(instanceMaps)
		if err != nil {
			return allInstanceNames, errs.WrapErrorf(err, errs.DefaultErrorMsg, "instance:*", actionPath, errs.AlibabaCloudSdkGoERROR)
		}
		// Convert json string to obj
		var instances []RestOtsInstanceInfo
		if err := json.Unmarshal(instancesJSON, &instances); err != nil {
			return allInstanceNames, errs.WrapErrorf(err, errs.DefaultErrorMsg, "instance:*", actionPath, errs.AlibabaCloudSdkGoERROR)
		}

		for _, instance := range instances {
			allInstanceNames = append(allInstanceNames, instance.InstanceName)
		}

		nextToken, _ := respBody["NextToken"].(string)
		if nextToken == "" {
			break
		}
		if _, seen := seenTokens[nextToken]; seen {
			return allInstanceNames, errs.WrapErrorf(errors.New("repeated NextToken in listinstances response"), errs.DefaultErrorMsg, "alicloud_ots_instances", actionPath, errs.AlibabaCloudSdkGoERROR)
		}
		seenTokens[nextToken] = struct{}{}
		request["NextToken"] = &nextToken
	}
	return allInstanceNames, nil
}

func (s *Service) DescribeOtsInstance(instanceName string) (inst RestOtsInstanceInfo, err error) {
	actionPath := "/v2/openapi/getinstance"
	request := make(map[string]*string)
	request["RegionId"] = helper.StringPointer(s.client.RegionId)
	request["InstanceName"] = helper.StringPointer(instanceName)

	//client := meta.(*connectivity.AliyunClient)
	resp, err := OtsRestApiGetWithRetry(s.client, "tablestore", "2020-12-09", actionPath, request)
	if err != nil {
		if errs.NotFoundError(err) {
			return inst, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return inst, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceName, actionPath, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(actionPath, resp, request)

	// resp struct: {"_headers": {...}, "body": {...}}
	instMap := resp["body"]
	// Convert map to json string
	instJSON, err := json.Marshal(instMap)
	if err != nil {
		return inst, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceName, actionPath, errs.AlibabaCloudSdkGoERROR)
	}
	// Convert json string to obj
	if err := json.Unmarshal(instJSON, &inst); err != nil {
		return inst, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceName, actionPath, errs.AlibabaCloudSdkGoERROR)
	}

	if inst.InstanceName != instanceName {
		return inst, errs.WrapErrorf(errs.NotFoundErr("OtsInstance", instanceName), errs.NotFoundMsg, errs.ProviderERROR)
	}

	return inst, nil
}

// listVpcInfoByInstance calls the OTS control-plane ListVpcInfoByInstance API
// and returns the legacy POP SDK response struct both describe paths consume.
// Under sign_version.default = v4 the legacy POP client cannot sign, so the
// request goes through the common V4 RPC path instead and the raw response is
// converted into the same struct.
func (s *Service) listVpcInfoByInstance(id string) (*ots.ListVpcInfoByInstanceResponse, error) {
	if s.client.UseOtsV4() {
		data, err := s.client.OtsPopV4("GET", "ListVpcInfoByInstance", map[string]interface{}{
			"InstanceName": id,
		})
		if err != nil {
			return nil, err
		}
		logs.AddDebug("ListVpcInfoByInstance", data)
		resp := ots.CreateListVpcInfoByInstanceResponse()
		if err := dara.Convert(data, resp); err != nil {
			return nil, err
		}
		return resp, nil
	}
	request := ots.CreateListVpcInfoByInstanceRequest()
	request.RegionId = s.client.RegionId
	request.Method = "GET"
	request.InstanceName = id
	raw, err := s.client.WithOtsClient(func(otsClient *ots.Client) (interface{}, error) {
		return otsClient.ListVpcInfoByInstance(request)
	})
	if err != nil {
		return nil, err
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	resp, _ := raw.(*ots.ListVpcInfoByInstanceResponse)
	return resp, nil
}

func (s *Service) DescribeOtsInstanceAttachment(id string) (inst ots.VpcInfo, err error) {
	resp, err := s.listVpcInfoByInstance(id)
	if err != nil {
		if errs.NotFoundError(err) {
			return inst, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return inst, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListVpcInfoByInstance", errs.AlibabaCloudSdkGoERROR)
	}
	if resp.TotalCount < 1 {
		return inst, errs.WrapErrorf(errs.NotFoundErr("OtsInstanceAttachment", id), errs.NotFoundMsg, errs.ProviderERROR)
	}
	return resp.VpcInfos.VpcInfo[0], nil
}

func (s *Service) WaitForOtsInstanceVpc(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)

	for {
		object, err := s.DescribeOtsInstanceAttachment(id)
		if err != nil {
			if errs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return errs.WrapError(err)
			}
		}
		if object.InstanceName == id && status != Deleted {
			return nil
		}
		if time.Now().After(deadline) {
			return errs.WrapErrorf(err, errs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, object.InstanceName, id, errs.ProviderERROR)
		}

	}
}

func (s *Service) ListOtsInstanceVpc(id string) (inst []ots.VpcInfo, err error) {
	resp, err := s.listVpcInfoByInstance(id)
	if err != nil {
		return inst, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_ots_instance_attachments", "ListVpcInfoByInstance", errs.AlibabaCloudSdkGoERROR)
	}
	if resp.TotalCount < 1 {
		return inst, errs.WrapErrorf(errs.NotFoundErr("OtsInstanceAttachment", id), errs.NotFoundMsg, errs.ProviderERROR)
	}

	var retInfos []ots.VpcInfo
	for _, vpcInfo := range resp.VpcInfos.VpcInfo {
		vpcInfo.InstanceName = id
		retInfos = append(retInfos, vpcInfo)
	}
	return retInfos, nil
}

func (s *Service) WaitForOtsInstance(id string, instanceInnerStatus string, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)

	for {
		instance, err := s.DescribeOtsInstance(id)
		if err != nil {
			if errs.NotFoundError(err) {
				if instanceInnerStatus == string(Deleted) {
					return nil
				}
			} else {
				return errs.WrapError(err)
			}
		}
		if instance.InstanceStatus == instanceInnerStatus {
			break
		}
		if time.Now().After(deadline) {
			return errs.WrapErrorf(err, errs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, fmt.Sprint(instance.InstanceStatus), instanceInnerStatus, errs.ProviderERROR)
		}
		time.Sleep(helper.DefaultIntervalShort * time.Second)
	}
	return nil
}

func (s *Service) DescribeOtsInstanceTypes() (types []string, err error) {
	actionPath := "/v2/openapi/listclustertype"
	request := make(map[string]*string)

	resp, err := OtsRestApiGetWithRetry(s.client, "tablestore", "2020-12-09", actionPath, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ots_instance", actionPath, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(actionPath, resp, request)

	respBody, ok := resp["body"].(map[string]interface{})
	if !ok {
		return nil, errs.WrapErrorf(errors.New("parse resp body failed"), errs.DefaultErrorMsg, "alicloud_ots_instance", actionPath, errs.AlibabaCloudSdkGoERROR)
	}

	clusterTypes, ok := respBody["ClusterTypes"]
	if !ok || clusterTypes == nil {
		return nil, nil
	}

	clusterTypesJSON, err := json.Marshal(clusterTypes)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ots_instance", actionPath, errs.AlibabaCloudSdkGoERROR)
	}

	if err := json.Unmarshal(clusterTypesJSON, &types); err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ots_instance", actionPath, errs.AlibabaCloudSdkGoERROR)
	}

	return types, nil
}

func isOtsTunnelNotFound(err error) bool {
	if e, ok := err.(*otsTunnel.TunnelError); ok {
		if e.Code == otsTunnel.ErrCodeParamInvalid && strings.Contains(e.Message, "tunnel not exist") {
			return true
		}
		if e.Code == otsTunnel.ErrCodePermissionDenied {
			lowerMsg := strings.ToLower(e.Message)
			if strings.Contains(lowerMsg, "is not found") || strings.Contains(lowerMsg, "instance is not running") {
				return true
			}
		}
	}
	return false
}

func (s *Service) DescribeOtsTunnel(id string) (resp *otsTunnel.DescribeTunnelResponse, err error) {
	parts, err := helper.ParseResourceId(id, 3)
	if err != nil {
		return nil, errs.WrapError(err)
	}

	instanceName, tableName, tunnelName := parts[0], parts[1], parts[2]
	request := new(otsTunnel.DescribeTunnelRequest)
	request.TableName = tableName
	request.TunnelName = tunnelName
	var raw interface{}
	var requestInfo otsTunnel.TunnelClient
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err = s.client.WithTableStoreTunnelClient(instanceName, func(tunnelClient otsTunnel.TunnelClient) (interface{}, error) {
			requestInfo = tunnelClient
			return tunnelClient.DescribeTunnel(request)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, errs.OtsTunnelIsTemporarilyUnavailable) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		resp, _ := raw.(*otsTunnel.DescribeTunnelResponse)
		if resp != nil && resp.Tunnel != nil && resp.Tunnel.Stage == "InitBaseDataAndStreamShard" {
			return retry.RetryableError(errs.WrapError(errs.Error("ots tunnel is initial")))
		}
		logs.AddDebug("DescribeTunnel", raw, requestInfo, request)
		return nil
	})
	if err != nil {
		if isOtsTunnelNotFound(err) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AliyunTablestoreGoSdk)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeTunnel", errs.AliyunTablestoreGoSdk)
	}
	resp, _ = raw.(*otsTunnel.DescribeTunnelResponse)
	if resp == nil || resp.Tunnel == nil || resp.Tunnel.TableName != tableName || resp.Tunnel.TunnelName != tunnelName {
		return nil, errs.WrapErrorf(errs.NotFoundErr("OtsTunnel", id), errs.NotFoundMsg, errs.ProviderERROR)
	}
	return resp, nil
}

func (s *Service) ListOtsTunnels(instanceName string, tableName string) (resp *otsTunnel.ListTunnelResponse, err error) {
	// check table exists
	id := ID(instanceName, tableName)
	if _, err := s.DescribeOtsTable(id); err != nil {
		return nil, errs.WrapError(err)
	}

	var raw interface{}
	var requestInfo otsTunnel.TunnelClient
	request := new(otsTunnel.ListTunnelRequest)
	request.TableName = tableName
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err = s.client.WithTableStoreTunnelClient(instanceName, func(tunnelClient otsTunnel.TunnelClient) (interface{}, error) {
			requestInfo = tunnelClient
			return tunnelClient.ListTunnel(request)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, errs.OtsTunnelIsTemporarilyUnavailable) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug("ListTunnel", raw, requestInfo, request)
		return nil
	})
	if err != nil {
		if isOtsTunnelNotFound(err) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AliyunTablestoreGoSdk)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeTunnel", errs.AliyunTablestoreGoSdk)
	}
	resp, _ = raw.(*otsTunnel.ListTunnelResponse)
	if resp == nil {
		return nil, errs.WrapErrorf(errs.NotFoundErr("OtsTunnel", id), errs.NotFoundMsg, errs.ProviderERROR)
	}
	return resp, nil
}

func (s *Service) WaitForOtsTunnel(id string, status Status, timeout int) error {
	parts, err := helper.ParseResourceId(id, 3)
	if err != nil {
		return errs.WrapError(err)
	}
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)

	for {
		object, err := s.DescribeOtsTunnel(id)
		if err != nil {
			if errs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return errs.WrapError(err)
			}
		}
		if object.Tunnel.TunnelName == parts[2] && status != Deleted {
			return nil
		}
		if time.Now().After(deadline) {
			return errs.WrapErrorf(err, errs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, object.Tunnel.TunnelName, parts[2], errs.ProviderERROR)
		}
	}
}

func ID(segName ...string) string {
	return strings.Join(segName, COLON_SEPARATED)
}

func (s *Service) ListOtsSecondaryIndex(instanceName string, tableName string) ([]*tablestore.IndexMeta, error) {
	tableResp, err := s.DescribeOtsTable(ID(instanceName, tableName))
	if err != nil {
		return nil, errs.WrapError(err)
	}
	if tableResp == nil {
		return nil, nil
	}

	return tableResp.IndexMetas, nil
}

// DescribeOtsSecondaryIndex The describe method is depended on by AccTest,
// and the second return value of the describe method needs `error` type
func (s *Service) DescribeOtsSecondaryIndex(id string) (index *TableIndex, err error) {
	instanceName, tableName, indexName, _, err := ParseIndexId(id)
	if err != nil {
		return
	}
	tableResp, err := s.DescribeOtsTable(ID(instanceName, tableName))
	if err != nil {
		return
	}
	if tableResp == nil {
		err = errs.WrapError(fmt.Errorf("table not exist: %s", tableName))
		return
	}

	for _, idx := range tableResp.IndexMetas {
		if idx.IndexName == indexName {
			index = &TableIndex{
				InstanceName: instanceName,
				TableName:    tableName,
				Index:        idx,
			}
			return
		}
	}
	err = errs.WrapError(fmt.Errorf("index not exist: %s.%s", tableName, indexName))
	return
}

type TableIndex struct {
	InstanceName string
	TableName    string
	Index        *tablestore.IndexMeta
}

func ConvertSecIndexType(indexType tablestore.IndexType) (SecondaryIndexTypeString, error) {
	switch indexType {
	case tablestore.IT_GLOBAL_INDEX:
		return Global, nil
	case tablestore.IT_LOCAL_INDEX:
		return Local, nil
	default:
		return "", errs.WrapError(fmt.Errorf("unexpected secondary index type: %v", indexType))
	}
}
func ConvertSecIndexTypeString(typeStr SecondaryIndexTypeString) (tablestore.IndexType, error) {
	switch typeStr {
	case Global:
		return tablestore.IT_GLOBAL_INDEX, nil
	case Local:
		return tablestore.IT_LOCAL_INDEX, nil
	default:
		return 0, errs.WrapError(fmt.Errorf("unexpected secondary index type: %v", typeStr))
	}
}

type RegxFilter struct {
	regx           *regexp.Regexp
	getSourceValue func(sourceObj interface{}) interface{}
}

func (f *RegxFilter) filter(sourceObj interface{}) bool {
	return f.regx.MatchString(f.getSourceValue(sourceObj).(string))
}

type ValuesFilter struct {
	allowedValues  []interface{}
	getSourceValue func(sourceObj interface{}) interface{}
}

func (f *ValuesFilter) filter(sourceObj interface{}) bool {
	for _, allowed := range f.allowedValues {
		if allowed != nil && allowed == f.getSourceValue(sourceObj) {
			return true
		}
	}
	// source value not in the enumerated values
	return false
}

type DataFilter interface {
	filter(sourceObj interface{}) bool
}
type InputDataSource struct {
	inputs  []interface{}
	filters []DataFilter
}

func (ds *InputDataSource) doFilters() []interface{} {
	var outputs []interface{}
	for _, input := range ds.inputs {
		pass := true
		for _, filter := range ds.filters {
			if !filter.filter(input) {
				pass = false
				break
			}
		}
		if pass {
			outputs = append(outputs, input)
		}
	}
	return outputs
}

func (s *Service) LoopWaitTable(instanceName string, tableName string) (table *tablestore.DescribeTableResponse, err error) {
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		t, e := s.DescribeOtsTable(ID(instanceName, tableName))
		if e != nil {
			if errs.NotFoundError(e) {
				return retry.RetryableError(e)
			}
			return retry.NonRetryableError(e)
		}

		table = t
		return nil
	})
	return
}

func (s *Service) WaitForSecondaryIndex(instance string, table string, index string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	id := ID(instance, table)
	for {
		tableResp, err := s.DescribeOtsTable(id)
		if err != nil {
			if errs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			}
		}
		// table exists and index does not exist
		indexFind := helper.IsSubCollection([]string{index}, simplifySecIndex(tableResp.IndexMetas))
		switch {
		case status == Deleted, !indexFind:
			return nil
		case status != Deleted, indexFind:
			// Non-deleted states cannot be distinguished precisely. If the index exists,
			// it is considered that the index successfully matches the non-deleted state, and end waiting
			return nil
		default:
			break
		}

		if time.Now().After(deadline) {
			return errs.WrapErrorf(err, errs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, tableResp.TableMeta.TableName, index, errs.ProviderERROR)
		}
	}
}

// ParseIndexId both secondary index IDs and search index IDs will use this method, they consist of the same fields
func ParseIndexId(indexId string) (instanceName, tableName, indexName, indexTypeStr string, err error) {
	splits := strings.Split(indexId, COLON_SEPARATED)
	if len(splits) >= 4 {
		instanceName = splits[0]
		tableName = splits[1]
		indexName = splits[2]
		indexTypeStr = splits[3]
	} else {
		err = errs.WrapError(fmt.Errorf("invalid index id(instanceName:tableName:indexName:indexType): %s", indexId))
	}
	return
}

func (s *Service) ListOtsSearchIndex(instanceName string, tableName string) (indexes []*tablestore.IndexInfo, err error) {
	// check table exists
	id := ID(instanceName, tableName)
	if _, err := s.DescribeOtsTable(id); err != nil {
		return nil, errs.WrapError(err)
	}

	req := &tablestore.ListSearchIndexRequest{
		TableName: tableName,
	}
	var raw interface{}
	var reqClient *tablestore.TableStoreClient
	err = retry.Retry(2*time.Minute, func() *retry.RetryError {
		raw, err = s.client.WithTableStoreClient(instanceName, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
			reqClient = tableStoreClient
			return tableStoreClient.ListSearchIndex(req)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, errs.OtsSearchIndexIsTemporarilyUnavailable) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug("ListSearchIndex", raw, reqClient, req)
		return nil
	})
	if err != nil {
		if strings.HasPrefix(err.Error(), "OTSObjectNotExist") {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AliyunTablestoreGoSdk)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListOtsSearchIndex", errs.AliyunTablestoreGoSdk)
	}
	resp, _ := raw.(*tablestore.ListSearchIndexResponse)
	if resp == nil {
		return nil, errs.WrapErrorf(errs.NotFoundErr("SearchIndex", id), errs.NotFoundMsg, errs.ProviderERROR)
	}
	// IndexInfo slice can be nil when table not has search index
	return resp.IndexInfo, nil
}

func (s *Service) DescribeOtsSearchIndex(id string) (indexResp *tablestore.DescribeSearchIndexResponse, err error) {
	instanceName, tableName, indexName, _, err := ParseIndexId(id)
	if err != nil {
		return nil, errs.WrapError(err)
	}
	if _, err = s.DescribeOtsInstance(instanceName); err != nil {
		return nil, errs.WrapError(err)
	}

	if _, err := s.DescribeOtsTable(ID(instanceName, tableName)); err != nil {
		if errs.NotFoundError(err) {
			return nil, errs.WrapError(err)
		}
	}

	req := &tablestore.DescribeSearchIndexRequest{
		TableName: tableName,
		IndexName: indexName,
	}

	var raw interface{}
	var reqClient *tablestore.TableStoreClient
	err = retry.Retry(2*time.Minute, func() *retry.RetryError {
		raw, err = s.client.WithTableStoreClient(instanceName, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
			reqClient = tableStoreClient
			return tableStoreClient.DescribeSearchIndex(req)
		})
		defer func() {
			logs.AddDebug("DescribeSearchIndex", raw, reqClient, req)
		}()

		if err != nil {
			if errs.IsExpectedErrors(err, errs.OtsSearchIndexIsTemporarilyUnavailable) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}

		return nil
	})

	if err != nil {
		if strings.HasPrefix(err.Error(), "OTSObjectNotExist") {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AliyunTablestoreGoSdk)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeSearchIndex", errs.AliyunTablestoreGoSdk)
	}

	indexResp, _ = raw.(*tablestore.DescribeSearchIndexResponse)
	if indexResp == nil || indexResp.SyncStat == nil || indexResp.Schema == nil {
		return nil, errs.WrapErrorf(errs.NotFoundErr("OtsSearchIndex", id), errs.NotFoundMsg, errs.ProviderERROR)
	}
	return indexResp, nil
}

func ConvertSearchIndexSyncPhase(syncPhase tablestore.SyncPhase) (OtsSearchIndexSyncPhaseString, error) {
	switch syncPhase {
	case tablestore.SyncPhase_FULL:
		return Full, nil
	case tablestore.SyncPhase_INCR:
		return Incr, nil
	default:
		return "", errs.WrapError(fmt.Errorf("unexpected search index sync phase: %v", syncPhase))
	}
}

func ConvertSearchIndexFieldTypeString(typeStr SearchIndexFieldTypeString) (tablestore.FieldType, error) {
	switch typeStr {
	case "Long":
		return tablestore.FieldType_LONG, nil
	case "Double":
		return tablestore.FieldType_DOUBLE, nil
	case "Boolean":
		return tablestore.FieldType_BOOLEAN, nil
	case "Keyword":
		return tablestore.FieldType_KEYWORD, nil
	case "Text":
		return tablestore.FieldType_TEXT, nil
	case "Date":
		return tablestore.FieldType_DATE, nil
	case "GeoPoint":
		return tablestore.FieldType_GEO_POINT, nil
	case "Nested":
		return tablestore.FieldType_NESTED, nil
	case "Vector":
		return tablestore.FieldType_VECTOR, nil
	case "FuzzyKeyword":
		return tablestore.FieldType_FUZZY_KEYWORD, nil
	default:
		return 0, errs.WrapError(fmt.Errorf("unexpected search index field type string: %s", typeStr))
	}
}

func ConvertSearchIndexVectorDataTypeString(dataTypeStr SearchIndexVectorDataTypeString) (tablestore.VectorDataType, error) {
	switch dataTypeStr {
	case "float32":
		return tablestore.VectorDataType_FLOAT_32, nil
	default:
		return "", errs.WrapError(fmt.Errorf("unexpected search index vector data type string: %s", dataTypeStr))
	}
}

func ConvertSearchIndexVectorMetricTypeString(metricTypeStr SearchIndexVectorMetricTypeString) (tablestore.VectorMetricType, error) {
	switch metricTypeStr {
	case "euclidean":
		return tablestore.VectorMetricType_EUCLIDEAN, nil
	case "cosine":
		return tablestore.VectorMetricType_COSINE, nil
	case "dot_product":
		return tablestore.VectorMetricType_DOT_PRODUCT, nil
	default:
		return "", errs.WrapError(fmt.Errorf("unexpected search index vector metric type string: %s", metricTypeStr))
	}
}

func ConvertSearchIndexAnalyzerTypeString(typeStr SearchIndexAnalyzerTypeString) (tablestore.Analyzer, error) {
	switch typeStr {
	case "SingleWord":
		return tablestore.Analyzer_SingleWord, nil
	case "Split":
		return tablestore.Analyzer_Split, nil
	case "MinWord":
		return tablestore.Analyzer_MinWord, nil
	case "MaxWord":
		return tablestore.Analyzer_MaxWord, nil
	case "Fuzzy":
		return tablestore.Analyzer_Fuzzy, nil
	default:
		return "", errs.WrapError(fmt.Errorf("unexpected search index analyzer type string: %s", typeStr))
	}
}

func ConvertSearchIndexSortFieldTypeString(typeStr SearchIndexSortFieldTypeString) (search.Sorter, error) {
	switch typeStr {
	case "PrimaryKeySort":
		return &search.PrimaryKeySort{}, nil
	case "FieldSort":
		return &search.FieldSort{}, nil
	default:
		return nil, errs.WrapError(fmt.Errorf("unexpected search index sort field type string [PrimaryKeySort|FieldSort]: %s", typeStr))
	}
}

func ConvertSearchIndexOrderTypeString(typeStr SearchIndexOrderTypeString) (search.SortOrder, error) {
	switch typeStr {
	case "Asc":
		return search.SortOrder_ASC, nil
	case "Desc":
		return search.SortOrder_DESC, nil
	default:
		return 0, errs.WrapError(fmt.Errorf("unexpected search index sort order string [Asc|Desc]: %s", typeStr))
	}
}

func ConvertSearchIndexSortModeString(typeStr SearchIndexSortModeString) (search.SortMode, error) {
	switch typeStr {
	case "Min":
		return search.SortMode_Min, nil
	case "Max":
		return search.SortMode_Max, nil
	case "Avg":
		return search.SortMode_Avg, nil
	default:
		return 0, errs.WrapError(fmt.Errorf("unexpected search index sort mode string [Min|Max|Avg]: %s", typeStr))
	}
}

func (s *Service) WaitForSearchIndex(instance string, table string, indexName string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	id := ID(instance, table, indexName, SearchIndexTypeHolder)
	for {
		index, err := s.DescribeOtsSearchIndex(id)
		if err != nil {
			if errs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return errs.WrapError(err)
			}
		}

		if index.SyncStat != nil && status != Deleted {
			return nil
		}

		if time.Now().After(deadline) {
			return errs.WrapErrorf(err, errs.WaitTimeoutMsg, id, helper.GetFunc(1), timeout, table, indexName, errs.ProviderERROR)
		}
	}
}

func (s *Service) DeleteSearchIndex(instanceName string, tableName string, indexName string) error {
	request := &tablestore.DeleteSearchIndexRequest{
		TableName: tableName,
		IndexName: indexName,
	}
	err := retry.Retry(2*time.Minute, func() *retry.RetryError {
		var requestCli *tablestore.TableStoreClient
		raw, err := s.client.WithTableStoreClient(instanceName, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
			requestCli = tableStoreClient

			return tableStoreClient.DeleteSearchIndex(request)
		})
		defer func() {
			logs.AddDebug("DeleteSearchIndex", raw, requestCli, request)
		}()

		if err != nil {
			if errs.IsExpectedErrors(err, errs.OtsTableIsTemporarilyUnavailable) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	return err
}

// OtsRestApiPostWithRetry send POST request by CommonSDK(roa/restful) with retry.
// This method directly passes OpenAPI parameters such as product and version, without relying on SDK version upgrades.
// Retry policy: 3, 3+5, 3+5+5…, retry timeout: d.Timeout(schema.TimeoutCreate)
// product is openapi product code, version is openapi version, actionPath is restful openapi backend api path, requestBody is request body content
func OtsRestApiPostWithRetry(client *tfclient.AliyunClient, product string, version string, actionPath string, requestBody map[string]interface{}) (map[string]interface{}, error) {
	return invokeOtsRestApiWithRetry(client, product, version, actionPath, "POST", nil, nil, requestBody)
}

// OtsRestApiGetWithRetry send GET request by CommonSDK(roa/restful) with retry.
// This method directly passes OpenAPI parameters such as product and version, without relying on SDK version upgrades.
// Retry policy: 3, 3+5, 3+5+5…, retry timeout: d.Timeout(schema.TimeoutCreate)
// product is openapi product code, version is openapi version, actionPath is restful openapi backend api path, urlQuery is url param
func OtsRestApiGetWithRetry(client *tfclient.AliyunClient, product string, version string, actionPath string, urlQuery map[string]*string) (map[string]interface{}, error) {
	return invokeOtsRestApiWithRetry(client, product, version, actionPath, "GET", urlQuery, nil, nil)
}

func invokeOtsRestApiWithRetry(client *tfclient.AliyunClient, product string, version string, actionPath string, httpMethod string, urlQuery map[string]*string, headers map[string]*string, requestBody map[string]interface{}) (map[string]interface{}, error) {
	var response map[string]interface{}
	// sign_version.default = v4 signs the REST data plane through the common
	// V4 layer; otherwise the legacy ROA client is constructed once outside
	// the retry loop, exactly as before.
	var invoke func() (map[string]interface{}, error)
	if client.UseOtsV4() {
		invoke = func() (map[string]interface{}, error) {
			body, err := client.OtsRestV4(product, version, actionPath, httpMethod, urlQuery, headers, requestBody)
			if err != nil {
				return nil, err
			}
			// OtsRestV4/commonV4 already unwraps the Tea response; re-wrap it so the
			// callers keep reading resp["body"] as with the legacy ROA client.
			return map[string]interface{}{"body": body}, nil
		}
	} else {
		otsClient, err := client.NewOtsRoaClient(product)
		if err != nil {
			return nil, errs.WrapError(err)
		}
		invoke = func() (map[string]interface{}, error) {
			return otsClient.DoRequest(helper.StringPointer(version), nil, helper.StringPointer(httpMethod), helper.StringPointer("AK"), helper.StringPointer(actionPath), urlQuery, headers, requestBody, &util.RuntimeOptions{})
		}
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err := retry.Retry(20*time.Minute, func() *retry.RetryError {
		var err error
		response, err = invoke()
		if err != nil {
			if errs.IsExpectedErrors(err, errs.OtsTableIsTemporarilyUnavailable) ||
				errs.IsExpectedErrors(err, errs.OtsTunnelIsTemporarilyUnavailable) ||
				errs.IsExpectedErrors(err, errs.OtsSecondaryIndexIsTemporarilyUnavailable) ||
				errs.IsExpectedErrors(err, errs.OtsSearchIndexIsTemporarilyUnavailable) ||
				helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(actionPath, response, requestBody)
		return nil
	})

	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, product, actionPath, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// ACLString2Slice aclPattern: A,B,C
func ACLString2Slice(aclStr string) (s []string) {
	if aclStr == "" {
		return s
	}
	return strings.Split(aclStr, ",")
}
