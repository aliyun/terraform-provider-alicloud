package ros_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ros"
	"github.com/hashicorp/terraform-plugin-framework/action"
	actionschema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

const importStacksAccOperationDescription = "Terraform acceptance import"

func TestAccAliCloudROSImportStacksToStackGroup_basic(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-ros-import-%d", tfacctest.RandIntRange(10000, 99999))
	var fixtureStackID string
	defer func() {
		meta := acctest.Provider.Meta()
		if meta == nil {
			return
		}
		if err := cleanupImportStacksToStackGroupFixture(meta.(*client.AliyunClient), name, fixtureStackID); err != nil {
			t.Logf("cleanup of ROS import action fixture %s reported: %s", name, err)
		}
	}()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudROSImportStacksToStackGroupBasicConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("terraform_data.trigger", "id"),
					recordImportStacksToStackGroupFixtureStackID("alicloud_ros_stack.default", &fixtureStackID),
					testAccCheckImportStacksToStackGroupImportedAndCleaned("alicloud_ros_stack_group.default", "alicloud_ros_stack.default"),
				),
			},
		},
	})
}

func recordImportStacksToStackGroupFixtureStackID(resourceName string, target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if ok && rs.Primary != nil {
			*target = rs.Primary.ID
		}
		return nil
	}
}

// The import operation runs asynchronously after the action returns, and the
// imported stack instance is not owned by any resource, so the stack group
// delete cannot remove it. This check waits for the import operation to finish,
// asserts the imported stack instance exists, and then removes the imported
// instances before returning so the fixture destroy can delete the stack group.
func testAccCheckImportStacksToStackGroupImportedAndCleaned(stackGroupResource, stackResource string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		stackGroupName, err := importStacksToStackGroupNameFromState(s, stackGroupResource)
		if err != nil {
			return err
		}
		stackID, err := importStacksToStackGroupNameFromState(s, stackResource)
		if err != nil {
			return err
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		importErr := waitImportStacksToStackGroupImportSucceeded(client, stackGroupName, stackID)
		cleanupErr := deleteImportStacksToStackGroupInstances(client, stackGroupName, true)
		if importErr != nil {
			return importErr
		}
		return cleanupErr
	}
}

func waitImportStacksToStackGroupImportSucceeded(client *client.AliyunClient, stackGroupName, stackID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	return retry.RetryContext(ctx, 5*time.Minute, func() *retry.RetryError {
		response, err := client.RpcPost("ROS", "2019-09-10", "ListStackGroupOperations", nil, map[string]interface{}{
			"RegionId":       client.RegionId,
			"StackGroupName": stackGroupName,
			"PageNumber":     1,
			"PageSize":       50,
		}, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"StackGroupNotFound"}) || !helper.NeedRetry(err) {
				return retry.NonRetryableError(err)
			}
			return retry.RetryableError(err)
		}
		raw, ok := response["StackGroupOperations"].([]interface{})
		if !ok || len(raw) == 0 {
			return retry.RetryableError(fmt.Errorf("stack group %s has no operation yet", stackGroupName))
		}
		operation := selectImportStacksToStackGroupOperation(raw)
		if operation == nil {
			return retry.RetryableError(fmt.Errorf("stack group %s has no operation matching the import description yet", stackGroupName))
		}
		status, _ := operation["Status"].(string)
		switch status {
		case "SUCCEEDED":
			instances, listErr := listImportStacksToStackGroupInstances(client, stackGroupName)
			if listErr != nil {
				return retry.RetryableError(listErr)
			}
			for _, instance := range instances {
				if instanceStackID, _ := instance["StackId"].(string); instanceStackID == stackID {
					return nil
				}
			}
			return retry.RetryableError(fmt.Errorf("stack group %s import operation succeeded but stack %s is not imported yet", stackGroupName, stackID))
		case "FAILED", "STOPPED":
			return retry.NonRetryableError(fmt.Errorf("stack group %s import operation %v ended with status %s%s", stackGroupName, operation["OperationId"], status, importStacksToStackGroupOperationResultDetail(client, operation["OperationId"])))
		}
		return retry.RetryableError(fmt.Errorf("stack group %s import operation is still running", stackGroupName))
	})
}

func importStacksToStackGroupOperationResultDetail(client *client.AliyunClient, operationId interface{}) string {
	response, err := client.RpcPost("ROS", "2019-09-10", "ListStackGroupOperationResults", nil, map[string]interface{}{
		"RegionId":    client.RegionId,
		"OperationId": fmt.Sprint(operationId),
		"PageNumber":  1,
		"PageSize":    50,
	}, true)
	if err != nil {
		return fmt.Sprintf(" (operation results unavailable: %s)", err)
	}
	raw, ok := response["StackGroupOperationResults"].([]interface{})
	if !ok || len(raw) == 0 {
		return " (no operation results reported)"
	}
	results := make([]string, 0, len(raw))
	for _, item := range raw {
		result, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		results = append(results, fmt.Sprintf("account=%v region=%v status=%v reason=%v", result["AccountId"], result["RegionId"], result["Status"], result["StatusReason"]))
	}
	return " (" + strings.Join(results, "; ") + ")"
}

func selectImportStacksToStackGroupOperation(operations []interface{}) map[string]interface{} {
	var single map[string]interface{}
	count := 0
	for _, item := range operations {
		operation, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		count++
		single = operation
		if description, _ := operation["OperationDescription"].(string); description == importStacksAccOperationDescription {
			return operation
		}
	}
	if count == 1 {
		return single
	}
	return nil
}

func deleteImportStacksToStackGroupInstances(client *client.AliyunClient, stackGroupName string, retainStacks bool) error {
	instances, err := listImportStacksToStackGroupInstances(client, stackGroupName)
	if err != nil {
		return fmt.Errorf("listing imported stack instances of stack group %s: %w", stackGroupName, err)
	}
	if len(instances) == 0 {
		return nil
	}
	accounts, regions := importStacksToStackGroupInstanceTargets(instances)
	if len(accounts) == 0 || len(regions) == 0 {
		return fmt.Errorf("imported stack instances of stack group %s lack account or region identity", stackGroupName)
	}
	request := map[string]interface{}{
		"RegionId":       client.RegionId,
		"StackGroupName": stackGroupName,
		"RetainStacks":   retainStacks,
		"AccountIds":     convert.ConvertListToJsonString(convert.ConvertListStringToListInterface(accounts)),
		"RegionIds":      convert.ConvertListToJsonString(convert.ConvertListStringToListInterface(regions)),
	}
	deleteCtx, cancelDelete := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancelDelete()
	var response map[string]interface{}
	err = retry.RetryContext(deleteCtx, 5*time.Minute, func() *retry.RetryError {
		var callErr error
		response, callErr = client.RpcPost("ROS", "2019-09-10", "DeleteStackInstances", nil, request, true)
		if callErr == nil {
			return nil
		}
		if errs.IsExpectedErrors(callErr, []string{"StackGroupNotFound", "InstanceNotFound", "ResourceNotFound"}) {
			return nil
		}
		if errs.IsExpectedErrors(callErr, []string{"StackGroupOperationInProgress"}) || helper.NeedRetry(callErr) {
			return retry.RetryableError(callErr)
		}
		return retry.NonRetryableError(callErr)
	})
	if err != nil {
		return fmt.Errorf("deleting imported stack instances of stack group %s: %w", stackGroupName, err)
	}
	operationId := fmt.Sprint(response["OperationId"])
	if operationId == "" || operationId == "<nil>" {
		return nil
	}
	return waitImportStacksToStackGroupDeleteOperation(client, stackGroupName, operationId)
}

func importStacksToStackGroupInstanceTargets(instances []map[string]interface{}) ([]string, []string) {
	var accounts, regions []string
	seenAccounts := map[string]struct{}{}
	seenRegions := map[string]struct{}{}
	for _, instance := range instances {
		if account, ok := instance["AccountId"].(string); ok && account != "" {
			if _, existed := seenAccounts[account]; !existed {
				seenAccounts[account] = struct{}{}
				accounts = append(accounts, account)
			}
		}
		if region, ok := instance["RegionId"].(string); ok && region != "" {
			if _, existed := seenRegions[region]; !existed {
				seenRegions[region] = struct{}{}
				regions = append(regions, region)
			}
		}
	}
	return accounts, regions
}

func waitImportStacksToStackGroupDeleteOperation(client *client.AliyunClient, stackGroupName, operationId string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	err := retry.RetryContext(ctx, 5*time.Minute, func() *retry.RetryError {
		operationResponse, err := client.RpcPost("ROS", "2019-09-10", "GetStackGroupOperation", nil, map[string]interface{}{
			"RegionId":    client.RegionId,
			"OperationId": operationId,
		}, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"StackGroupNotFound"}) || !helper.NeedRetry(err) {
				return retry.NonRetryableError(err)
			}
			return retry.RetryableError(err)
		}
		operation, ok := operationResponse["StackGroupOperation"].(map[string]interface{})
		if !ok {
			return retry.RetryableError(fmt.Errorf("stack group operation %s has no StackGroupOperation object", operationId))
		}
		status, _ := operation["Status"].(string)
		switch status {
		case "SUCCEEDED":
			return nil
		case "FAILED", "STOPPED":
			return retry.NonRetryableError(fmt.Errorf("stack group operation %s ended with status %s", operationId, status))
		default:
			return retry.RetryableError(fmt.Errorf("stack group operation %s still %s", operationId, status))
		}
	})
	if err != nil {
		return fmt.Errorf("waiting for stack group %s delete operation %s: %w", stackGroupName, operationId, err)
	}
	instances, listErr := listImportStacksToStackGroupInstances(client, stackGroupName)
	if listErr != nil {
		return fmt.Errorf("listing stack instances of stack group %s after cleanup: %w", stackGroupName, listErr)
	}
	if len(instances) != 0 {
		return fmt.Errorf("stack group %s still has %d stack instance(s) after the delete operation", stackGroupName, len(instances))
	}
	return nil
}

// cleanupImportStacksToStackGroupFixture removes whatever an interrupted run left
// behind so the shared test account does not keep the imported stack instance,
// stack, or stack group.
func cleanupImportStacksToStackGroupFixture(client *client.AliyunClient, stackGroupName, stackID string) error {
	var failures []string
	if err := deleteImportStacksToStackGroupInstances(client, stackGroupName, false); err != nil {
		if retryErr := deleteImportStacksToStackGroupInstances(client, stackGroupName, true); retryErr != nil {
			failures = append(failures, err.Error(), retryErr.Error())
		}
	}
	if stackID != "" {
		if _, err := client.RpcPost("ROS", "2019-09-10", "DeleteStack", nil, map[string]interface{}{
			"RegionId": client.RegionId,
			"StackId":  stackID,
		}, true); err != nil && !errs.IsExpectedErrors(err, []string{"StackNotFound"}) {
			failures = append(failures, fmt.Sprintf("deleting stack %s: %s", stackID, err))
		}
	}
	if _, err := client.RpcPost("ROS", "2019-09-10", "DeleteStackGroup", nil, map[string]interface{}{
		"RegionId":       client.RegionId,
		"StackGroupName": stackGroupName,
	}, true); err != nil && !errs.IsExpectedErrors(err, []string{"StackGroupNotFound"}) && !errs.NotFoundError(err) {
		failures = append(failures, fmt.Sprintf("deleting stack group %s: %s", stackGroupName, err))
	}
	if len(failures) > 0 {
		return fmt.Errorf("%s", strings.Join(failures, "; "))
	}
	return nil
}

func importStacksToStackGroupNameFromState(s *terraform.State, resourceName string) (string, error) {
	rs, ok := s.RootModule().Resources[resourceName]
	if !ok {
		return "", fmt.Errorf("resource %s not found in state", resourceName)
	}
	if rs.Primary.ID == "" {
		return "", fmt.Errorf("resource %s has an empty ID", resourceName)
	}
	return rs.Primary.ID, nil
}

func listImportStacksToStackGroupInstances(client *client.AliyunClient, stackGroupName string) ([]map[string]interface{}, error) {
	response, err := client.RpcPost("ROS", "2019-09-10", "ListStackInstances", nil, map[string]interface{}{
		"RegionId":       client.RegionId,
		"StackGroupName": stackGroupName,
		"PageNumber":     1,
		"PageSize":       50,
	}, true)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"StackGroupNotFound"}) {
			return nil, nil
		}
		return nil, err
	}
	raw, ok := response["StackInstances"].([]interface{})
	if !ok {
		return nil, nil
	}
	instances := make([]map[string]interface{}, 0, len(raw))
	for _, item := range raw {
		if instance, ok := item.(map[string]interface{}); ok {
			instances = append(instances, instance)
		}
	}
	return instances, nil
}

func testAccAliCloudROSImportStacksToStackGroupBasicConfig(name string) string {
	return fmt.Sprintf(`
data "alicloud_account" "current" {}

data "alicloud_regions" "current" {
  current = true
}

resource "alicloud_ros_stack_group" "default" {
  stack_group_name = "%s"
  template_body = jsonencode({
    "ROSTemplateFormatVersion" = "2015-09-01"
    "Resources"                = {}
  })
}

resource "alicloud_ros_stack" "default" {
  stack_name = "%s-stack"
  template_body = jsonencode({
    "ROSTemplateFormatVersion" = "2015-09-01"
    "Resources"                = {}
  })
}

resource "terraform_data" "trigger" {
  depends_on = [
    alicloud_ros_stack_group.default,
    alicloud_ros_stack.default,
  ]
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.alicloud_ros_import_stacks_to_stack_group.import]
    }
  }
}

action "alicloud_ros_import_stacks_to_stack_group" "import" {
  config {
    stack_group_name = alicloud_ros_stack_group.default.stack_group_name
    stack_arns = [
      "acs:ros:${data.alicloud_regions.current.regions.0.region_id}:${data.alicloud_account.current.id}:stack/${alicloud_ros_stack.default.id}",
    ]
    region_id             = data.alicloud_regions.current.regions.0.region_id
    client_token          = "%s-token"
    operation_description = "%s"

    operation_preferences {
      failure_tolerance_count = 0
      max_concurrent_count    = 1
      region_concurrency_type = "PARALLEL"
    }
  }
}
`, name, name, name, importStacksAccOperationDescription)
}

func TestAccAliCloudROSImportStacksToStackGroup_notFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccAliCloudROSImportStacksToStackGroupNotFoundConfig(),
				ExpectError: regexp.MustCompile(`StackGroupNotFound`),
			},
		},
	})
}

func testAccAliCloudROSImportStacksToStackGroupNotFoundConfig() string {
	return `
data "alicloud_regions" "current" {
  current = true
}

resource "terraform_data" "trigger" {
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.alicloud_ros_import_stacks_to_stack_group.import]
    }
  }
}

action "alicloud_ros_import_stacks_to_stack_group" "import" {
  config {
    stack_group_name = "tf-acc-ros-import-not-exists"
    stack_arns = [
      "acs:ros:${data.alicloud_regions.current.regions.0.region_id}:1234567890123456:stack/00000000-0000-0000-0000-000000000000",
    ]
  }
}
`
}

func newImportStacksToStackGroupUnitClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	unitClient, err := client.NewClient(&clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("ros", endpoint)
	return unitClient
}

func newImportStacksToStackGroupUnitAction(t *testing.T, unitClient *client.AliyunClient) (action.Action, actionschema.Schema, tftypes.Object) {
	t.Helper()
	unitAction := ros.NewImportStacksToStackGroupAction()
	configurable, ok := unitAction.(action.ActionWithConfigure)
	if !ok {
		t.Fatalf("import stacks to stack group action does not accept provider meta")
	}
	var configureResp action.ConfigureResponse
	configurable.Configure(context.Background(), action.ConfigureRequest{ProviderData: unitClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring action: %v", configureResp.Diagnostics)
	}
	var schemaResp action.SchemaResponse
	unitAction.Schema(context.Background(), action.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type())
	}
	return unitAction, schemaResp.Schema, objType
}

type importStacksToStackGroupUnitInput struct {
	regionId             string
	stackGroupName       string
	stackArns            []string
	folderIds            []string
	clientToken          string
	operationDescription string
	preferences          map[string]interface{}
}

func importStacksToStackGroupUnitConfig(t *testing.T, objType tftypes.Object, input importStacksToStackGroupUnitInput) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	if input.regionId != "" {
		values["region_id"] = tftypes.NewValue(tftypes.String, input.regionId)
	}
	values["stack_group_name"] = tftypes.NewValue(tftypes.String, input.stackGroupName)
	values["stack_arns"] = importStacksToStackGroupUnitStringList(objType.AttributeTypes["stack_arns"], input.stackArns)
	if input.folderIds != nil {
		values["resource_directory_folder_ids"] = importStacksToStackGroupUnitStringList(objType.AttributeTypes["resource_directory_folder_ids"], input.folderIds)
	}
	if input.clientToken != "" {
		values["client_token"] = tftypes.NewValue(tftypes.String, input.clientToken)
	}
	if input.operationDescription != "" {
		values["operation_description"] = tftypes.NewValue(tftypes.String, input.operationDescription)
	}
	if input.preferences != nil {
		values["operation_preferences"] = importStacksToStackGroupUnitPreferences(t, objType.AttributeTypes["operation_preferences"], input.preferences)
	}
	return tftypes.NewValue(objType, values)
}

func importStacksToStackGroupUnitStringList(listType tftypes.Type, values []string) tftypes.Value {
	elements := make([]tftypes.Value, len(values))
	for i, value := range values {
		elements[i] = tftypes.NewValue(tftypes.String, value)
	}
	return tftypes.NewValue(listType, elements)
}

func importStacksToStackGroupUnitPreferences(t *testing.T, objectType tftypes.Type, preference map[string]interface{}) tftypes.Value {
	t.Helper()
	typedObject, ok := objectType.(tftypes.Object)
	if !ok {
		t.Fatalf("operation_preferences type is %T, want tftypes.Object", objectType)
	}
	attributes := make(map[string]tftypes.Value, len(typedObject.AttributeTypes))
	for name, attrType := range typedObject.AttributeTypes {
		attributes[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range preference {
		if _, ok := typedObject.AttributeTypes[name]; !ok {
			t.Fatalf("unknown operation_preferences attribute %q", name)
		}
		switch typed := value.(type) {
		case int:
			attributes[name] = tftypes.NewValue(tftypes.Number, int64(typed))
		case int64:
			attributes[name] = tftypes.NewValue(tftypes.Number, typed)
		case string:
			attributes[name] = tftypes.NewValue(tftypes.String, typed)
		default:
			t.Fatalf("unsupported operation_preferences attribute value type %T", value)
		}
	}
	return tftypes.NewValue(typedObject, attributes)
}

func invokeImportStacksToStackGroup(t *testing.T, unitAction action.Action, schema actionschema.Schema, objType tftypes.Object, raw tftypes.Value) (*action.InvokeResponse, []string) {
	t.Helper()
	return invokeImportStacksToStackGroupContext(t, context.Background(), unitAction, schema, objType, raw)
}

func invokeImportStacksToStackGroupContext(t *testing.T, ctx context.Context, unitAction action.Action, schema actionschema.Schema, objType tftypes.Object, raw tftypes.Value) (*action.InvokeResponse, []string) {
	t.Helper()
	var progress []string
	resp := &action.InvokeResponse{
		SendProgress: func(event action.InvokeProgressEvent) {
			progress = append(progress, event.Message)
		},
	}
	unitAction.Invoke(ctx, action.InvokeRequest{
		Config: tfsdk.Config{Schema: schema, Raw: raw},
	}, resp)
	return resp, progress
}

func importStacksToStackGroupUnitWriteJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func TestUnitAliCloudRosImportStacksToStackGroupSchema(t *testing.T) {
	unitAction := ros.NewImportStacksToStackGroupAction()
	var metaResp action.MetadataResponse
	unitAction.Metadata(context.Background(), action.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "alicloud_ros_import_stacks_to_stack_group" {
		t.Fatalf("action type name = %q, want alicloud_ros_import_stacks_to_stack_group", metaResp.TypeName)
	}

	var schemaResp action.SchemaResponse
	unitAction.Schema(context.Background(), action.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	for name, required := range map[string]bool{
		"region_id":                     false,
		"stack_group_name":              true,
		"stack_arns":                    true,
		"resource_directory_folder_ids": false,
		"client_token":                  false,
		"operation_description":         false,
	} {
		attr, ok := schemaResp.Schema.Attributes[name]
		if !ok {
			t.Fatalf("schema is missing attribute %q", name)
		}
		switch typed := attr.(type) {
		case actionschema.StringAttribute:
			if typed.Required != required || typed.Optional == required {
				t.Fatalf("attribute %q required=%t optional=%t, want required=%t", name, typed.Required, typed.Optional, required)
			}
		case actionschema.ListAttribute:
			if typed.Required != required || typed.Optional == required {
				t.Fatalf("attribute %q required=%t optional=%t, want required=%t", name, typed.Required, typed.Optional, required)
			}
			if typed.ElementType != types.StringType {
				t.Fatalf("attribute %q element type = %v, want string", name, typed.ElementType)
			}
		default:
			t.Fatalf("attribute %q is %T, want a string or list attribute", name, attr)
		}
	}

	preferencesBlock, ok := schemaResp.Schema.Blocks["operation_preferences"]
	if !ok {
		t.Fatal("schema is missing block operation_preferences")
	}
	singleBlock, ok := preferencesBlock.(actionschema.SingleNestedBlock)
	if !ok {
		t.Fatalf("operation_preferences block is %T, want actionschema.SingleNestedBlock", preferencesBlock)
	}
	for name, wantString := range map[string]bool{
		"failure_tolerance_count":      false,
		"failure_tolerance_percentage": false,
		"max_concurrent_count":         false,
		"max_concurrent_percentage":    false,
		"region_concurrency_type":      true,
	} {
		attr, ok := singleBlock.Attributes[name]
		if !ok {
			t.Fatalf("operation_preferences is missing attribute %q", name)
		}
		if wantString {
			typed, ok := attr.(actionschema.StringAttribute)
			if !ok {
				t.Fatalf("operation_preferences attribute %q is %T, want actionschema.StringAttribute", name, attr)
			}
			if typed.Required || !typed.Optional {
				t.Fatalf("operation_preferences attribute %q required=%t optional=%t, want optional", name, typed.Required, typed.Optional)
			}
			continue
		}
		typed, ok := attr.(actionschema.Int64Attribute)
		if !ok {
			t.Fatalf("operation_preferences attribute %q is %T, want actionschema.Int64Attribute", name, attr)
		}
		if typed.Required || !typed.Optional {
			t.Fatalf("operation_preferences attribute %q required=%t optional=%t, want optional", name, typed.Required, typed.Optional)
		}
	}

	_, _, objType := newImportStacksToStackGroupUnitAction(t, newImportStacksToStackGroupUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("schema inspection must not issue a request")
	}))
	unconfigured := ros.NewImportStacksToStackGroupAction()
	resp, _ := invokeImportStacksToStackGroup(t, unconfigured, schemaResp.Schema, objType,
		importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
			stackGroupName: "sg-unit",
			stackArns:      []string{"acs:ros:cn-hangzhou:1234567890123456:stack/stack-unit"},
		}))
	if !resp.Diagnostics.HasError() {
		t.Fatal("an action without provider meta must report an error diagnostic")
	}
}

type importStacksToStackGroupCapturedRequest struct {
	form  url.Values
	body  url.Values
	query url.Values
}

func TestUnitAliCloudRosImportStacksToStackGroupInvokeWire(t *testing.T) {
	var requestsMu sync.Mutex
	var requests []importStacksToStackGroupCapturedRequest
	capturedRequests := func() []importStacksToStackGroupCapturedRequest {
		requestsMu.Lock()
		defer requestsMu.Unlock()
		return append([]importStacksToStackGroupCapturedRequest(nil), requests...)
	}
	unitClient := newImportStacksToStackGroupUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requestsMu.Lock()
		requests = append(requests, importStacksToStackGroupCapturedRequest{form: r.Form, body: r.PostForm, query: r.URL.Query()})
		count := len(requests)
		requestsMu.Unlock()
		importStacksToStackGroupUnitWriteJSON(w, http.StatusOK, map[string]interface{}{
			"RequestId":   fmt.Sprintf("req-ros-%d", count),
			"OperationId": fmt.Sprintf("op-ros-%d", count),
		})
	})
	unitAction, schema, objType := newImportStacksToStackGroupUnitAction(t, unitClient)

	resp, progress := invokeImportStacksToStackGroup(t, unitAction, schema, objType,
		importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
			stackGroupName: "sg-unit",
			stackArns:      []string{"acs:ros:cn-hangzhou:1234567890123456:stack/stack-1", "acs:ros:cn-hangzhou:1234567890123456:stack/stack-2"},
		}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke failed: %v", resp.Diagnostics)
	}
	captured := capturedRequests()
	if len(captured) != 1 {
		t.Fatalf("ImportStacksToStackGroup calls = %d, want 1", len(captured))
	}
	minimal := captured[0]
	if minimal.form.Get("Action") != "ImportStacksToStackGroup" {
		t.Fatalf("Action = %q, want ImportStacksToStackGroup", minimal.form.Get("Action"))
	}
	if minimal.form.Get("Version") != "2019-09-10" {
		t.Fatalf("Version = %q, want 2019-09-10", minimal.form.Get("Version"))
	}
	if minimal.body.Get("RegionId") != "cn-hangzhou" {
		t.Fatalf("body RegionId = %q, want the provider region cn-hangzhou", minimal.body.Get("RegionId"))
	}
	if minimal.body.Get("StackGroupName") != "sg-unit" {
		t.Fatalf("body StackGroupName = %q, want sg-unit", minimal.body.Get("StackGroupName"))
	}
	if minimal.body.Get("StackArns") != `["acs:ros:cn-hangzhou:1234567890123456:stack/stack-1","acs:ros:cn-hangzhou:1234567890123456:stack/stack-2"]` {
		t.Fatalf("body StackArns = %q, want the JSON array of stack ARNs", minimal.body.Get("StackArns"))
	}
	for _, name := range []string{"RegionId", "StackGroupName", "StackArns"} {
		if minimal.query.Get(name) != "" {
			t.Fatalf("parameter %s must be sent in the body slot, found query value %q", name, minimal.query.Get(name))
		}
	}
	for _, name := range []string{"ResourceDirectoryFolderIds", "ClientToken", "OperationDescription", "OperationPreferences"} {
		if _, ok := minimal.form[name]; ok {
			t.Fatalf("optional parameter %s must be omitted when not configured, got %q", name, minimal.form.Get(name))
		}
	}
	if len(progress) != 2 || !strings.Contains(progress[1], "req-ros-1") || !strings.Contains(progress[1], "op-ros-1") {
		t.Fatalf("progress events = %v, want a final event with RequestId req-ros-1 and OperationId op-ros-1", progress)
	}

	resp, progress = invokeImportStacksToStackGroup(t, unitAction, schema, objType,
		importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
			regionId:             "cn-hangzhou",
			stackGroupName:       "sg-complete",
			stackArns:            []string{"acs:ros:cn-hangzhou:1234567890123456:stack/stack-3"},
			folderIds:            []string{"fd-1", "fd-2"},
			clientToken:          "token-complete",
			operationDescription: "Import complete",
			preferences: map[string]interface{}{
				"failure_tolerance_count": 1,
				"max_concurrent_count":    2,
				"region_concurrency_type": "PARALLEL",
			},
		}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke with all optional arguments failed: %v", resp.Diagnostics)
	}
	captured = capturedRequests()
	if len(captured) != 2 {
		t.Fatalf("ImportStacksToStackGroup calls after the complete invocation = %d, want 2", len(captured))
	}
	complete := captured[1].body
	if complete.Get("RegionId") != "cn-hangzhou" || complete.Get("StackGroupName") != "sg-complete" {
		t.Fatalf("complete body RegionId %q StackGroupName %q", complete.Get("RegionId"), complete.Get("StackGroupName"))
	}
	if complete.Get("ResourceDirectoryFolderIds") != `["fd-1","fd-2"]` {
		t.Fatalf("body ResourceDirectoryFolderIds = %q, want the JSON array of folder IDs", complete.Get("ResourceDirectoryFolderIds"))
	}
	if complete.Get("ClientToken") != "token-complete" || complete.Get("OperationDescription") != "Import complete" {
		t.Fatalf("complete body ClientToken %q OperationDescription %q", complete.Get("ClientToken"), complete.Get("OperationDescription"))
	}
	if complete.Get("OperationPreferences") != `{"FailureToleranceCount":1,"MaxConcurrentCount":2,"RegionConcurrencyType":"PARALLEL"}` {
		t.Fatalf("body OperationPreferences = %q, want the JSON object with the configured preferences", complete.Get("OperationPreferences"))
	}

	resp, _ = invokeImportStacksToStackGroup(t, unitAction, schema, objType,
		importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
			stackGroupName: "sg-percentage-preference",
			stackArns:      []string{"acs:ros:cn-hangzhou:1234567890123456:stack/stack-3b"},
			preferences: map[string]interface{}{
				"failure_tolerance_percentage": 50,
				"max_concurrent_percentage":    80,
			},
		}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke with percentage preferences failed: %v", resp.Diagnostics)
	}
	captured = capturedRequests()
	if len(captured) != 3 {
		t.Fatalf("ImportStacksToStackGroup calls after the percentage preference invocation = %d, want 3", len(captured))
	}
	if got := captured[2].body.Get("OperationPreferences"); got != `{"FailureTolerancePercentage":50,"MaxConcurrentPercentage":80}` {
		t.Fatalf("body OperationPreferences = %q, want the percentage fields serialized with their own API keys", got)
	}

	resp, _ = invokeImportStacksToStackGroup(t, unitAction, schema, objType,
		importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
			stackGroupName: "sg-zero-preference",
			stackArns:      []string{"acs:ros:cn-hangzhou:1234567890123456:stack/stack-4"},
			preferences: map[string]interface{}{
				"failure_tolerance_count": 0,
			},
		}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke with an explicit zero preference failed: %v", resp.Diagnostics)
	}
	captured = capturedRequests()
	if len(captured) != 4 {
		t.Fatalf("ImportStacksToStackGroup calls after the zero preference invocation = %d, want 4", len(captured))
	}
	if got := captured[3].body.Get("OperationPreferences"); got != `{"FailureToleranceCount":0}` {
		t.Fatalf("body OperationPreferences = %q, want the explicit zero failure_tolerance_count to be preserved", got)
	}

	resp, _ = invokeImportStacksToStackGroup(t, unitAction, schema, objType,
		importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
			stackGroupName: "sg-empty-collections",
			stackArns:      []string{"acs:ros:cn-hangzhou:1234567890123456:stack/stack-4b"},
			folderIds:      []string{},
			preferences:    map[string]interface{}{},
		}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke with empty collections failed: %v", resp.Diagnostics)
	}
	captured = capturedRequests()
	if len(captured) != 5 {
		t.Fatalf("ImportStacksToStackGroup calls after the empty collections invocation = %d, want 5", len(captured))
	}
	for _, name := range []string{"ResourceDirectoryFolderIds", "OperationPreferences"} {
		if _, ok := captured[4].form[name]; ok {
			t.Fatalf("empty %s must be omitted from the request, got %q", name, captured[4].form.Get(name))
		}
	}

	resp, progress = invokeImportStacksToStackGroup(t, unitAction, schema, objType,
		importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
			regionId:       "cn-beijing",
			stackGroupName: "sg-region-mismatch",
			stackArns:      []string{"acs:ros:cn-hangzhou:1234567890123456:stack/stack-5"},
		}))
	if !resp.Diagnostics.HasError() {
		t.Fatal("an action region_id that differs from the provider region must be rejected")
	}
	detail := resp.Diagnostics[0].Detail()
	if !strings.Contains(detail, "cn-beijing") || !strings.Contains(detail, "cn-hangzhou") {
		t.Fatalf("region mismatch detail = %q, want both the region_id and the provider region", detail)
	}
	if len(capturedRequests()) != 5 {
		t.Fatalf("ImportStacksToStackGroup calls after a region mismatch = %d, want 5 without sending a request", len(capturedRequests()))
	}
	if len(progress) != 0 {
		t.Fatalf("progress events after a region mismatch = %v, want none", progress)
	}

	elevenArns := make([]string, 11)
	for i := range elevenArns {
		elevenArns[i] = fmt.Sprintf("acs:ros:cn-hangzhou:1234567890123456:stack/stack-%d", i)
	}
	resp, _ = invokeImportStacksToStackGroup(t, unitAction, schema, objType,
		importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
			stackGroupName: "sg-too-many-arns",
			stackArns:      elevenArns,
		}))
	if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics[0].Detail(), "between 1 and 10") {
		t.Fatalf("eleven stack_arns must be rejected with a limit diagnostic, got %v", resp.Diagnostics)
	}

	resp, _ = invokeImportStacksToStackGroup(t, unitAction, schema, objType,
		importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
			stackGroupName: "sg-empty-arns",
			stackArns:      []string{},
		}))
	if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics[0].Detail(), "between 1 and 10") {
		t.Fatalf("an empty stack_arns list must be rejected with a limit diagnostic, got %v", resp.Diagnostics)
	}

	elevenFolders := make([]string, 11)
	for i := range elevenFolders {
		elevenFolders[i] = fmt.Sprintf("fd-%d", i)
	}
	resp, _ = invokeImportStacksToStackGroup(t, unitAction, schema, objType,
		importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
			stackGroupName: "sg-too-many-folders",
			stackArns:      []string{"acs:ros:cn-hangzhou:1234567890123456:stack/stack-6"},
			folderIds:      elevenFolders,
		}))
	if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics[0].Detail(), "at most 10") {
		t.Fatalf("eleven resource_directory_folder_ids must be rejected with a limit diagnostic, got %v", resp.Diagnostics)
	}

	if len(capturedRequests()) != 5 {
		t.Fatalf("ImportStacksToStackGroup calls after rejected invocations = %d, want 5", len(capturedRequests()))
	}
}

func TestUnitAliCloudRosImportStacksToStackGroupAPIError(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		code    string
		message string
	}{
		{name: "stack group not found", status: http.StatusNotFound, code: "StackGroupNotFound", message: "The specified stack group not exists."},
		{name: "invalid parameter", status: http.StatusBadRequest, code: "InvalidParameter", message: "The specified parameter is invalid."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			unitClient := newImportStacksToStackGroupUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				importStacksToStackGroupUnitWriteJSON(w, tc.status, map[string]interface{}{
					"RequestId": "req-ros-err",
					"Code":      tc.code,
					"Message":   tc.message,
				})
			})
			unitAction, schema, objType := newImportStacksToStackGroupUnitAction(t, unitClient)

			resp, _ := invokeImportStacksToStackGroup(t, unitAction, schema, objType,
				importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
					stackGroupName: "sg-unit-error",
					stackArns:      []string{"acs:ros:cn-hangzhou:1234567890123456:stack/stack-missing"},
				}))
			if !resp.Diagnostics.HasError() {
				t.Fatal("a failed ImportStacksToStackGroup call must surface an error diagnostic")
			}
			if !strings.Contains(resp.Diagnostics[0].Summary(), "ImportStacksToStackGroup") {
				t.Fatalf("error summary = %q, want the API action name", resp.Diagnostics[0].Summary())
			}
			if !strings.Contains(resp.Diagnostics[0].Detail(), tc.code) {
				t.Fatalf("error detail = %q, want the API error code %s", resp.Diagnostics[0].Detail(), tc.code)
			}
			if got := calls.Load(); got != 1 {
				t.Fatalf("ImportStacksToStackGroup calls = %d, want 1 without retry for the terminal error %s", got, tc.code)
			}
		})
	}
}

func TestUnitAliCloudRosImportStacksToStackGroupRetryPolicy(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	t.Run("does not retry a generic 5xx without a client token", func(t *testing.T) {
		var attempts atomic.Int32
		unitClient := newImportStacksToStackGroupUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			importStacksToStackGroupUnitWriteJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"RequestId": "req-ros-5xx",
				"Code":      "InternalError",
				"Message":   "internal error",
			})
		})
		unitAction, schema, objType := newImportStacksToStackGroupUnitAction(t, unitClient)

		resp, _ := invokeImportStacksToStackGroup(t, unitAction, schema, objType,
			importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
				stackGroupName: "sg-unit-5xx",
				stackArns:      []string{"acs:ros:cn-hangzhou:1234567890123456:stack/stack-5xx"},
			}))
		if !resp.Diagnostics.HasError() {
			t.Fatal("a generic 5xx response must fail the action when no client token makes it idempotent")
		}
		if got := attempts.Load(); got != 1 {
			t.Fatalf("attempts = %d, want 1 for a non-idempotent write without ClientToken", got)
		}
	})

	t.Run("retries a generic 5xx once with a client token", func(t *testing.T) {
		var attempts atomic.Int32
		unitClient := newImportStacksToStackGroupUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			if attempts.Add(1) == 1 {
				importStacksToStackGroupUnitWriteJSON(w, http.StatusInternalServerError, map[string]interface{}{
					"RequestId": "req-ros-5xx-token",
					"Code":      "InternalError",
					"Message":   "internal error",
				})
				return
			}
			importStacksToStackGroupUnitWriteJSON(w, http.StatusOK, map[string]interface{}{
				"RequestId":   "req-ros-token-2",
				"OperationId": "op-ros-token-2",
			})
		})
		unitAction, schema, objType := newImportStacksToStackGroupUnitAction(t, unitClient)

		resp, progress := invokeImportStacksToStackGroup(t, unitAction, schema, objType,
			importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
				stackGroupName: "sg-unit-token",
				stackArns:      []string{"acs:ros:cn-hangzhou:1234567890123456:stack/stack-token"},
				clientToken:    "idempotent-token",
			}))
		if resp.Diagnostics.HasError() {
			t.Fatalf("a retried idempotent request must allow the action to succeed: %v", resp.Diagnostics)
		}
		if got := attempts.Load(); got != 2 {
			t.Fatalf("attempts = %d, want 2 with the client token retry budget", got)
		}
		if len(progress) != 2 || !strings.Contains(progress[1], "op-ros-token-2") {
			t.Fatalf("progress events = %v, want a final event with OperationId op-ros-token-2", progress)
		}
	})

	t.Run("retries a stack group operation conflict without a client token", func(t *testing.T) {
		var attempts atomic.Int32
		unitClient := newImportStacksToStackGroupUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			if attempts.Add(1) == 1 {
				importStacksToStackGroupUnitWriteJSON(w, http.StatusConflict, map[string]interface{}{
					"RequestId": "req-ros-conflict",
					"Code":      "StackGroupOperationInProgress",
					"Message":   "Another operation on stack group is in progress.",
				})
				return
			}
			importStacksToStackGroupUnitWriteJSON(w, http.StatusOK, map[string]interface{}{
				"RequestId":   "req-ros-conflict-2",
				"OperationId": "op-ros-conflict-2",
			})
		})
		unitAction, schema, objType := newImportStacksToStackGroupUnitAction(t, unitClient)

		resp, progress := invokeImportStacksToStackGroup(t, unitAction, schema, objType,
			importStacksToStackGroupUnitConfig(t, objType, importStacksToStackGroupUnitInput{
				stackGroupName: "sg-unit-conflict",
				stackArns:      []string{"acs:ros:cn-hangzhou:1234567890123456:stack/stack-conflict"},
			}))
		if resp.Diagnostics.HasError() {
			t.Fatalf("a stack group operation conflict must be retried: %v", resp.Diagnostics)
		}
		if got := attempts.Load(); got != 2 {
			t.Fatalf("attempts = %d, want 2 after one StackGroupOperationInProgress conflict", got)
		}
		if len(progress) != 2 || !strings.Contains(progress[1], "op-ros-conflict-2") {
			t.Fatalf("progress events = %v, want a final event with OperationId op-ros-conflict-2", progress)
		}
	})
}
