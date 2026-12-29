package apigateway_test

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/cloudapi"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func SkipTestAccAlicloudApigatewayAppsDataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(1000000, 9999999)
	resourceId := "data.alicloud_api_gateway_apps.default"

	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId,
		fmt.Sprintf("tf_testAccApp_%d", rand),
		dataSourceApiGatewayAppsConfigDependence)

	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alicloud_api_gateway_app.default.name}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alicloud_api_gateway_app.default.name}_fake",
		}),
	}
	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alicloud_api_gateway_app.default.id}"},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alicloud_api_gateway_app.default.id}_fake"},
		}),
	}
	tagsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"tags": map[string]interface{}{
				"Created": "TF",
				"For":     "acceptance test",
			},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"tags": map[string]interface{}{
				"Created": "TF-fake",
				"For":     "acceptance test",
			},
		}),
	}
	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alicloud_api_gateway_app.default.name}",
			"ids":        []string{"${alicloud_api_gateway_app.default.id}"},
			"tags": map[string]interface{}{
				"Created": "TF",
				"For":     "acceptance test",
			},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alicloud_api_gateway_app.default.name}",
			"ids":        []string{"${alicloud_api_gateway_app.default.id}_fake"},
			"tags": map[string]interface{}{
				"Created": "TF",
				"For":     "acceptance test",
			},
		}),
	}

	var existApiGatewayAppsMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":              "1",
			"names.#":            "1",
			"names.0":            fmt.Sprintf("tf_testAccApp_%d", rand),
			"apps.#":             "1",
			"apps.0.name":        fmt.Sprintf("tf_testAccApp_%d", rand),
			"apps.0.description": "tf_testAcc api gateway description",
			"apps.0.app_code":    acctest.CHECKSET,
		}
	}

	var fakeApiGatewayAppsMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":   "0",
			"names.#": "0",
			"apps.#":  "0",
		}
	}

	var apiGatewayAppsCheckInfo = acctest.DataSourceAttr{
		ResourceId:   resourceId,
		ExistMapFunc: existApiGatewayAppsMapFunc,
		FakeMapFunc:  fakeApiGatewayAppsMapFunc,
	}

	apiGatewayAppsCheckInfo.DataSourceTestCheck(t, rand, nameRegexConf, idsConf, tagsConf, allConf)
}

func dataSourceApiGatewayAppsConfigDependence(name string) string {
	return fmt.Sprintf(`

variable "name" {
  default = "%s"
}

variable "description" {
  default = "tf_testAcc api gateway description"
}

resource "alicloud_api_gateway_app" "default" {
  name = "${var.name}"
  description = "${var.description}"
  tags 		= {
		Created = "TF"
		For 	= "acceptance test"
  }
}

`, name)
}

// apiGatewayAppsPaginationFixtureCount exceeds one DescribeAppAttributes page
// (50), so the data source must read a second page to return every fixture app.
const apiGatewayAppsPaginationFixtureCount = 60

// TestAccAliCloudApiGatewayAppsDataSource_pagination exercises the
// slightly-over-one-page path with 60 apps in the account.
func TestAccAliCloudApiGatewayAppsDataSource_pagination(t *testing.T) {
	runApiGatewayAppsPaginationCase(t, apiGatewayAppsPaginationFixtureCount, []int{50, 10}, true)
}

// TestAccAliCloudApiGatewayAppsDataSource_paginationExact50 reproduces the
// original defect: the first page is exactly full, so the read must stop only
// after the empty trailing page instead of looping on the accumulated length.
func TestAccAliCloudApiGatewayAppsDataSource_paginationExact50(t *testing.T) {
	runApiGatewayAppsPaginationCase(t, 50, []int{50, 0}, false)
}

// TestAccAliCloudApiGatewayAppsDataSource_paginationExact100 covers a second
// exact multiple of the page size, where two full pages precede the empty page.
func TestAccAliCloudApiGatewayAppsDataSource_paginationExact100(t *testing.T) {
	runApiGatewayAppsPaginationCase(t, 100, []int{50, 50, 0}, false)
}

// TestAccAliCloudApiGatewayAppsDataSource_paginationBelow50 covers the
// non-empty single-page path: the account total stays below the page size.
func TestAccAliCloudApiGatewayAppsDataSource_paginationBelow50(t *testing.T) {
	runApiGatewayAppsPaginationCase(t, 10, []int{10}, false)
}

// runApiGatewayAppsPaginationCase constructs an exact account-level app total
// out of band, proves the DescribeAppAttributes page boundaries independently,
// then runs the data source against a regex that matches every seeded app. The
// account total, not the fixture count, decides the pagination path.
func runApiGatewayAppsPaginationCase(t *testing.T, targetTotal int, wantPageSizes []int, includeNoMatchStep bool) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests are skipped unless TF_ACC is set")
	}
	rand := tfacctest.RandIntRange(1000000, 9999999)
	resourceId := "data.alicloud_api_gateway_apps.default"
	namePrefix := fmt.Sprintf("tf_testAccPage%d", rand)

	acctest.PreCheck(t)
	acctest.PreCheckWithRegions(t, false, connectivity.ApiGatewayNoSupportedRegions)
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	client := apiGatewayAppsTestClient(t, region)

	baseTotal, err := describeApiGatewayAppsTotalCount(client)
	if err != nil {
		t.Fatalf("reading the account app total before seeding: %s", err)
	}
	if baseTotal > targetTotal {
		t.Fatalf("account in %s already holds %d API Gateway apps; cannot construct an exact total of %d without deleting non-test apps", region, baseTotal, targetTotal)
	}
	seedCount := targetTotal - baseTotal
	if seedCount == 0 {
		t.Fatalf("account in %s already holds %d API Gateway apps; at least one test app is required for a non-empty match", region, baseTotal)
	}
	t.Logf("account in %s: base total %d, target total %d, seeding %d apps with prefix %q", region, baseTotal, targetTotal, seedCount, namePrefix)

	seededApps := seedApiGatewayApps(t, client, namePrefix, seedCount)
	waitApiGatewayAppsTotal(t, client, targetTotal)

	pageSizes, err := describeApiGatewayAppsPageSizes(client)
	if err != nil {
		t.Fatalf("walking DescribeAppAttributes pages at account total %d: %s", targetTotal, err)
	}
	if !reflect.DeepEqual(pageSizes, wantPageSizes) {
		t.Fatalf("account total %d returned DescribeAppAttributes page sizes %v, want %v", targetTotal, pageSizes, wantPageSizes)
	}
	t.Logf("account total %d: DescribeAppAttributes page sizes %v", targetTotal, pageSizes)

	steps := []resource.TestStep{
		{
			Config: dataSourceApiGatewayAppsPaginationConfig("^" + namePrefix + "_"),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "apps.#", strconv.Itoa(seedCount)),
				resource.TestCheckResourceAttr(resourceId, "ids.#", strconv.Itoa(seedCount)),
				resource.TestCheckResourceAttr(resourceId, "names.#", strconv.Itoa(seedCount)),
				testAccCheckApiGatewayAppsPagination(resourceId, namePrefix, seededApps),
			),
		},
	}
	if includeNoMatchStep {
		steps = append(steps, resource.TestStep{
			Config: dataSourceApiGatewayAppsPaginationConfig("^" + namePrefix + "_none$"),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "apps.#", "0"),
				resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
				resource.TestCheckResourceAttr(resourceId, "names.#", "0"),
			),
		})
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.ApiGatewayNoSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps:                    steps,
	})
}

func testAccCheckApiGatewayAppsPagination(resourceId, namePrefix string, seededApps map[string]int64) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("data source %s not found in state", resourceId)
		}
		count := len(seededApps)
		gotCount, err := strconv.Atoi(rs.Primary.Attributes["apps.#"])
		if err != nil {
			return fmt.Errorf("reading apps.# of %s: %s", resourceId, err)
		}
		if gotCount != count {
			return fmt.Errorf("expected %d apps from prefix %q, got %d", count, namePrefix, gotCount)
		}
		seenNames := make(map[string]bool, count)
		for i := 0; i < count; i++ {
			name := rs.Primary.Attributes[fmt.Sprintf("apps.%d.name", i)]
			wantID, ok := seededApps[name]
			if !ok {
				return fmt.Errorf("filtered result contains unexpected app %q", name)
			}
			if seenNames[name] {
				return fmt.Errorf("duplicate app %q in filtered result", name)
			}
			seenNames[name] = true
			if gotID := rs.Primary.Attributes[fmt.Sprintf("apps.%d.id", i)]; gotID != strconv.FormatInt(wantID, 10) {
				return fmt.Errorf("app %q reported id %s, want %d", name, gotID, wantID)
			}
		}
		for i := 0; i < count; i++ {
			name := rs.Primary.Attributes[fmt.Sprintf("names.%d", i)]
			if !seenNames[name] {
				return fmt.Errorf("names[%d] = %q does not match any apps entry", i, name)
			}
		}
		ids := make(map[string]bool, count)
		for i := 0; i < count; i++ {
			ids[rs.Primary.Attributes[fmt.Sprintf("ids.%d", i)]] = true
		}
		for name, id := range seededApps {
			if !ids[strconv.FormatInt(id, 10)] {
				return fmt.Errorf("ids output is missing %q (%d)", name, id)
			}
		}
		return nil
	}
}

func describeApiGatewayAppsTotalCount(client *cloudapi.Client) (int, error) {
	request := cloudapi.CreateDescribeAppAttributesRequest()
	request.PageSize = requests.NewInteger(helper.PageSizeLarge)
	request.PageNumber = requests.NewInteger(1)
	response, err := client.DescribeAppAttributes(request)
	if err != nil {
		return 0, err
	}
	return response.TotalCount, nil
}

// waitApiGatewayAppsTotal waits for the account-level total to settle on the
// constructed target and fails if another writer pushes it past the target.
func waitApiGatewayAppsTotal(t *testing.T, client *cloudapi.Client, target int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for {
		total, err := describeApiGatewayAppsTotalCount(client)
		if err != nil {
			t.Fatalf("reading the account app total while waiting for %d: %s", target, err)
		}
		if total == target {
			return
		}
		if total > target {
			t.Fatalf("account app total grew to %d while constructing %d; another writer is using the account", total, target)
		}
		if time.Now().After(deadline) {
			t.Fatalf("account app total stayed at %d; want %d", total, target)
		}
		time.Sleep(2 * time.Second)
	}
}

// describeApiGatewayAppsPageSizes walks pages exactly as the data source does:
// keep requesting while the current page is full, so exact multiples of the
// page size record the empty trailing page.
func describeApiGatewayAppsPageSizes(client *cloudapi.Client) ([]int, error) {
	var sizes []int
	for page := 1; ; page++ {
		if page > 20 {
			return nil, fmt.Errorf("page walk did not terminate within 20 pages")
		}
		request := cloudapi.CreateDescribeAppAttributesRequest()
		request.PageSize = requests.NewInteger(helper.PageSizeLarge)
		request.PageNumber = requests.NewInteger(page)
		response, err := client.DescribeAppAttributes(request)
		if err != nil {
			return nil, err
		}
		n := len(response.Apps.AppAttribute)
		sizes = append(sizes, n)
		if n < helper.PageSizeLarge {
			return sizes, nil
		}
	}
}

// apiGatewayAppsTestClient builds a CloudAPI client from the acceptance-test
// environment. The fixture apps live outside Terraform state because a
// 60-resource destroy exceeds the 6 QPS DeleteApp flow control.
func apiGatewayAppsTestClient(t *testing.T, region string) *cloudapi.Client {
	t.Helper()
	accessKey := os.Getenv("ALICLOUD_ACCESS_KEY")
	secretKey := os.Getenv("ALICLOUD_SECRET_KEY")
	if accessKey == "" || secretKey == "" {
		t.Fatal("ALICLOUD_ACCESS_KEY/ALICLOUD_SECRET_KEY must be set for acceptance tests")
	}
	var (
		client *cloudapi.Client
		err    error
	)
	if token := os.Getenv("ALICLOUD_SECURITY_TOKEN"); token != "" {
		client, err = cloudapi.NewClientWithStsToken(region, accessKey, secretKey, token)
	} else {
		client, err = cloudapi.NewClientWithAccessKey(region, accessKey, secretKey)
	}
	if err != nil {
		t.Fatalf("building CloudAPI test client: %s", err)
	}
	return client
}

func retryApiGatewayAppsCall(attempts int, call func() error) error {
	var err error
	for i := 0; i < attempts; i++ {
		err = call()
		if err == nil {
			return nil
		}
		if !errs.IsExpectedErrors(err, []string{"Throttling.User", "Throttling"}) {
			return err
		}
		time.Sleep(time.Duration(2*(i+1)) * time.Second)
	}
	return err
}

func seedApiGatewayApps(t *testing.T, client *cloudapi.Client, namePrefix string, count int) map[string]int64 {
	t.Helper()
	ids := make([]int64, 0, count)
	apps := make(map[string]int64, count)
	t.Cleanup(func() { cleanupApiGatewayApps(t, client, namePrefix, ids) })
	for i := 0; i < count; i++ {
		request := cloudapi.CreateCreateAppRequest()
		request.AppName = fmt.Sprintf("%s_%d", namePrefix, i)
		request.Description = "tf_testAcc api gateway apps pagination"
		var response *cloudapi.CreateAppResponse
		err := retryApiGatewayAppsCall(10, func() error {
			r, err := client.CreateApp(request)
			if err != nil {
				return err
			}
			response = r
			return nil
		})
		if err != nil {
			t.Fatalf("seeding api gateway app %q: %s", request.AppName, err)
		}
		ids = append(ids, response.AppId)
		apps[request.AppName] = response.AppId
		time.Sleep(200 * time.Millisecond)
	}
	return apps
}

func cleanupApiGatewayApps(t *testing.T, client *cloudapi.Client, namePrefix string, ids []int64) {
	for _, id := range ids {
		request := cloudapi.CreateDeleteAppRequest()
		request.AppId = requests.NewInteger64(id)
		err := retryApiGatewayAppsCall(30, func() error {
			_, err := client.DeleteApp(request)
			return err
		})
		if err != nil && !errs.IsExpectedErrors(err, []string{"NotFoundApp"}) {
			t.Errorf("deleting api gateway app %d: %s", id, err)
		}
		time.Sleep(200 * time.Millisecond)
	}
	deadline := time.Now().Add(60 * time.Second)
	for {
		left, err := listApiGatewayAppNames(client, namePrefix)
		if err != nil {
			t.Errorf("verifying api gateway app cleanup: %s", err)
			return
		}
		if len(left) == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Errorf("api gateway apps still exist after cleanup: %v", left)
			return
		}
		time.Sleep(2 * time.Second)
	}
}

func listApiGatewayAppNames(client *cloudapi.Client, namePrefix string) ([]string, error) {
	var names []string
	for page := 1; ; page++ {
		request := cloudapi.CreateDescribeAppAttributesRequest()
		request.PageSize = requests.NewInteger(helper.PageSizeLarge)
		request.PageNumber = requests.NewInteger(page)
		response, err := client.DescribeAppAttributes(request)
		if err != nil {
			return nil, err
		}
		for _, app := range response.Apps.AppAttribute {
			if strings.HasPrefix(app.AppName, namePrefix+"_") {
				names = append(names, app.AppName)
			}
		}
		if len(response.Apps.AppAttribute) == 0 || page*helper.PageSizeLarge >= response.TotalCount {
			return names, nil
		}
	}
}

func dataSourceApiGatewayAppsPaginationConfig(nameRegex string) string {
	return fmt.Sprintf(`

data "alicloud_api_gateway_apps" "default" {
  name_regex = "%s"
}

`, nameRegex)
}
