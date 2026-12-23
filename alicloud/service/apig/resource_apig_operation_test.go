package apig_test

import (
	stderrors "errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const apigOperationResourceName = "alicloud_apig_operation.default"

func TestAccAliCloudApigOperation_basic(t *testing.T) {
	r := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapigop%d", r)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigOperationDestroy,
		Steps: []resource.TestStep{
			{
				// Minimal configuration: description and mock omitted.
				Config: testAccAliCloudApigOperationConfig(r, name, "GET", "/tf-acc-operation", "", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigOperationResourceName, "id"),
					resource.TestCheckResourceAttrSet(apigOperationResourceName, "operation_id"),
					resource.TestCheckResourceAttrSet(apigOperationResourceName, "create_time"),
					resource.TestCheckResourceAttrPair(apigOperationResourceName, "http_api_id", "alicloud_apig_http_api.default", "id"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "operation_name", name),
					resource.TestCheckResourceAttr(apigOperationResourceName, "method", "GET"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "path", "/tf-acc-operation"),
					resource.TestCheckNoResourceAttr(apigOperationResourceName, "description"),
					resource.TestCheckNoResourceAttr(apigOperationResourceName, "mock.#"),
				),
			},
			{
				ResourceName:      apigOperationResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Add the optional description on an existing operation.
				Config: testAccAliCloudApigOperationConfig(r, name, "GET", "/tf-acc-operation", "tf acc operation", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationResourceName, "description", "tf acc operation"),
					resource.TestCheckNoResourceAttr(apigOperationResourceName, "mock.#"),
				),
			},
			{
				ResourceName:      apigOperationResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing description clears it on the server (Update sends "").
				Config: testAccAliCloudApigOperationConfig(r, name, "GET", "/tf-acc-operation", "", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(apigOperationResourceName, "description"),
				),
			},
			{
				ResourceName:      apigOperationResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A later update with description still absent must not resurrect it.
				Config: testAccAliCloudApigOperationConfig(r, name, "GET", "/tf-acc-operation-upd", "", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationResourceName, "path", "/tf-acc-operation-upd"),
					resource.TestCheckNoResourceAttr(apigOperationResourceName, "description"),
				),
			},
			{
				ResourceName:      apigOperationResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudApigOperation_complete(t *testing.T) {
	r := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapigop%d", r)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigOperationDestroy,
		Steps: []resource.TestStep{
			{
				// Complete configuration: description and mock (value A).
				Config: testAccAliCloudApigOperationConfig(r, name, "GET", "/tf-acc-operation", "tf acc operation", apigOperationMockBlock(true, 200, `{"code":200}`)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigOperationResourceName, "id"),
					resource.TestCheckResourceAttrSet(apigOperationResourceName, "operation_id"),
					resource.TestCheckResourceAttrSet(apigOperationResourceName, "create_time"),
					resource.TestCheckResourceAttrPair(apigOperationResourceName, "http_api_id", "alicloud_apig_http_api.default", "id"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "operation_name", name),
					resource.TestCheckResourceAttr(apigOperationResourceName, "method", "GET"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "path", "/tf-acc-operation"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "description", "tf acc operation"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "mock.#", "1"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "mock.0.enable", "true"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "mock.0.response_code", "200"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "mock.0.response_content", `{"code":200}`),
				),
			},
			{
				ResourceName:      apigOperationResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the mock block clears the remote mock configuration while
				// another attribute is updated independently.
				Config: testAccAliCloudApigOperationConfig(r, name+"-kept", "GET", "/tf-acc-operation", "tf acc operation updated", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationResourceName, "operation_name", name+"-kept"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "description", "tf acc operation updated"),
					resource.TestCheckNoResourceAttr(apigOperationResourceName, "mock.#"),
				),
			},
			{
				ResourceName:      apigOperationResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A later update with mock still absent must not resurrect it.
				Config: testAccAliCloudApigOperationConfig(r, name+"-kept", "GET", "/tf-acc-operation", "tf acc operation updated v2", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationResourceName, "description", "tf acc operation updated v2"),
					resource.TestCheckNoResourceAttr(apigOperationResourceName, "mock.#"),
				),
			},
			{
				ResourceName:      apigOperationResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Explicitly set mock to value B together with path/method changes.
				Config: testAccAliCloudApigOperationConfig(r, name+"-kept", "POST", "/tf-acc-operation-upd", "tf acc operation updated v2", apigOperationMockBlock(false, 201, `{"code":201}`)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationResourceName, "method", "POST"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "path", "/tf-acc-operation-upd"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "mock.#", "1"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "mock.0.enable", "false"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "mock.0.response_code", "201"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "mock.0.response_content", `{"code":201}`),
				),
			},
			{
				ResourceName:      apigOperationResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An empty mock list is rejected at plan time.
				Config:      testAccAliCloudApigOperationConfig(r, name+"-kept", "POST", "/tf-acc-operation-upd", "tf acc operation updated v2", "\n  mock = []"),
				ExpectError: regexp.MustCompile(`mock list must contain at least 1 elements and at most 1 elements`),
			},
			{
				// A null mock member is rejected at plan time by the resource validator.
				Config:      testAccAliCloudApigOperationConfig(r, name+"-kept", "POST", "/tf-acc-operation-upd", "tf acc operation updated v2", "\n  mock = [\n    {\n      enable           = true\n      response_code    = 200\n      response_content = null\n    }\n  ]"),
				ExpectError: regexp.MustCompile(`response_content is required when the mock block is set`),
			},
			{
				// A null mock element is rejected at plan time by the resource validator.
				Config:      testAccAliCloudApigOperationConfig(r, name+"-kept", "POST", "/tf-acc-operation-upd", "tf acc operation updated v2", "\n  mock = [null]"),
				ExpectError: regexp.MustCompile(`mock element must be a non-null object`),
			},
			{
				// Restore a valid configuration so the post-test destroy can clean up.
				Config: testAccAliCloudApigOperationConfig(r, name+"-kept", "POST", "/tf-acc-operation-upd", "tf acc operation updated v3", apigOperationMockBlock(false, 201, `{"code":201}`)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationResourceName, "description", "tf acc operation updated v3"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "mock.#", "1"),
					resource.TestCheckResourceAttr(apigOperationResourceName, "mock.0.enable", "false"),
				),
			},
			{
				ResourceName:      apigOperationResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func apigOperationMockBlock(enable bool, responseCode int, responseContent string) string {
	return fmt.Sprintf("\n  mock = [\n    {\n      enable           = %t\n      response_code    = %d\n      response_content = %q\n    }\n  ]", enable, responseCode, responseContent)
}

func testAccAliCloudApigOperationConfig(r int, name, method, path, description, mock string) string {
	descriptionLine := ""
	if description != "" {
		descriptionLine = fmt.Sprintf("\n  description     = %q", description)
	}
	return fmt.Sprintf(`
resource "alicloud_apig_http_api" "default" {
  http_api_name = "tfaccapig%d"
  protocols     = ["HTTP"]
  type          = "Rest"
  base_path     = "/tf-acc"
}

resource "alicloud_apig_operation" "default" {
  http_api_id     = alicloud_apig_http_api.default.id
  operation_name  = %q
  method          = %q
  path            = %q%s%s
}
`, r, name, method, path, descriptionLine, mock)
}

func apigOperationErrorStatus(err error) int {
	var teaErr *tea.SDKError
	if stderrors.As(err, &teaErr) {
		return tea.IntValue(teaErr.StatusCode)
	}
	var serverErr *sdkerrors.ServerError
	if stderrors.As(err, &serverErr) {
		return serverErr.HttpStatus()
	}
	return 0
}

func testAccCheckApigOperationDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_apig_operation" {
			continue
		}
		parts := strings.Split(rs.Primary.ID, ":")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return fmt.Errorf("unexpected operation id %q during CheckDestroy", rs.Primary.ID)
		}
		action := fmt.Sprintf("/v1/http-apis/%s/operations/%s", url.PathEscape(parts[0]), url.PathEscape(parts[1]))
		response, err := client.RoaGetNoRetry("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"DatabaseError.RecordNotFound", "Error.DatabaseError.RecordNotFound"}) || apigOperationErrorStatus(err) == 404 {
				continue
			}
			return fmt.Errorf("CheckDestroy (GetHttpApiOperation %s): %s", rs.Primary.ID, err)
		}
		code := apigOperationResponseCode(response)
		if code == "DatabaseError.RecordNotFound" || strings.HasSuffix(code, ".DatabaseError.RecordNotFound") {
			continue
		}
		if code != "" && !strings.EqualFold(code, "ok") && !strings.EqualFold(code, "success") && code != "200" && code != "0" {
			return fmt.Errorf("CheckDestroy (GetHttpApiOperation %s): unexpected response code %s", rs.Primary.ID, code)
		}
		if _, ok := response["data"].(map[string]interface{}); !ok {
			continue
		}
		return fmt.Errorf("operation %s still exists", rs.Primary.ID)
	}
	return nil
}

func apigOperationResponseCode(response map[string]interface{}) string {
	value, ok := response["code"]
	if !ok {
		value, ok = response["Code"]
	}
	if !ok || value == nil {
		return ""
	}
	if code, ok := value.(string); ok {
		return code
	}
	switch v := value.(type) {
	case float64:
		return fmt.Sprintf("%d", int64(v))
	case int:
		return fmt.Sprintf("%d", v)
	case int64:
		return fmt.Sprintf("%d", v)
	}
	return ""
}
