package apig_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	apigPolicyClassAPIVersion = "2024-03-27"
	apigPolicyClassAPIAction  = "/v1/policy-classes"
	apigPolicyClassPageSize   = 50
)

func TestAccAliCloudApigPolicyClassDataSource(t *testing.T) {
	resourceId := "data.alicloud_apig_policy_class.default"
	outputFile := filepath.Join(t.TempDir(), "policy-classes.json")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCheckAliCloudApigPolicyClassDataSourceConfig(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					testAccCheckAliCloudApigPolicyClassMatchesAPI(resourceId, nil, apigPolicyClassPageSize, "", true),
					resource.TestCheckResourceAttrSet(resourceId, "classes.0.policy_class_id"),
					resource.TestCheckResourceAttrSet(resourceId, "classes.0.policy_class_name"),
					resource.TestCheckResourceAttrSet(resourceId, "classes.0.region_id"),
					testAccCheckAliCloudApigPolicyClassListNonEmpty(resourceId, "classes.0.attachable_resource_types.#"),
				),
			},
			{
				Config: testAccCheckAliCloudApigPolicyClassDataSourceConfig(`type = "FlowControl"`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAliCloudApigPolicyClassMatchesAPI(resourceId, map[string]string{"type": "FlowControl"}, apigPolicyClassPageSize, "", false),
					testAccCheckAliCloudApigPolicyClassAttributeAllEqual(resourceId, "type", "FlowControl"),
				),
			},
			{
				Config: testAccCheckAliCloudApigPolicyClassDataSourceConfig(fmt.Sprintf("type = \"FlowControl\"\noutput_file = %q", outputFile)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAliCloudApigPolicyClassMatchesAPI(resourceId, map[string]string{"type": "FlowControl"}, apigPolicyClassPageSize, "", false),
					testAccCheckAliCloudApigPolicyClassOutputFile(resourceId, outputFile),
				),
			},
			{
				Config: testAccCheckAliCloudApigPolicyClassDataSourceConfig(`direction = "InBound"`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAliCloudApigPolicyClassMatchesAPI(resourceId, map[string]string{"direction": "InBound"}, apigPolicyClassPageSize, "", false),
					testAccCheckAliCloudApigPolicyClassAttributeAllIn(resourceId, "direction", "InBound", "Both"),
				),
			},
			{
				Config: testAccCheckAliCloudApigPolicyClassDataSourceConfig(`attach_resource_type = "HttpApi"`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAliCloudApigPolicyClassMatchesAPI(resourceId, map[string]string{"attachResourceType": "HttpApi"}, apigPolicyClassPageSize, "", false),
					testAccCheckAliCloudApigPolicyClassListContains(resourceId, "attachable_resource_types", "HttpApi"),
				),
			},
			{
				Config: testAccCheckAliCloudApigPolicyClassDataSourceConfig(`type       = "FlowControl"
  name_regex = "^ConcurrencyLimit$"`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAliCloudApigPolicyClassMatchesAPI(resourceId, map[string]string{"type": "FlowControl"}, apigPolicyClassPageSize, "^ConcurrencyLimit$", false),
					resource.TestCheckResourceAttr(resourceId, "classes.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "classes.0.policy_class_name", "ConcurrencyLimit"),
					resource.TestCheckResourceAttr(resourceId, "classes.0.type", "FlowControl"),
				),
			},
			{
				Config: testAccCheckAliCloudApigPolicyClassDataSourceByIDConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "classes.#", "1"),
					testAccCheckAliCloudApigPolicyClassIDMatchesAPI(resourceId, "data.alicloud_apig_policy_class.flow"),
				),
			},
			{
				Config: testAccCheckAliCloudApigPolicyClassDataSourceConfig(`ids = []`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "classes.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "names.#", "0"),
				),
			},
			{
				Config: testAccCheckAliCloudApigPolicyClassDataSourceConfig(`ids        = ["pc-fake000000000"]
  name_regex = "^tfacc-no-such-policy-class$"
  page_size  = 1`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "classes.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "names.#", "0"),
				),
			},
			{
				Config: testAccCheckAliCloudApigPolicyClassDataSourceConfig(`page_size = 5`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAliCloudApigPolicyClassMultiPageMatchesAPI(resourceId, 5),
				),
			},
		},
	})
}

func testAccCheckAliCloudApigPolicyClassDataSourceConfig(attributes string) string {
	return fmt.Sprintf(`
data "alicloud_apig_policy_class" "default" {
  %s
}
`, attributes)
}

func testAccCheckAliCloudApigPolicyClassDataSourceByIDConfig() string {
	return `
data "alicloud_apig_policy_class" "flow" {
  type      = "FlowControl"
  page_size = 1
}

data "alicloud_apig_policy_class" "default" {
  ids       = [data.alicloud_apig_policy_class.flow.classes[length(data.alicloud_apig_policy_class.flow.classes) - 1].policy_class_id]
  page_size = 1
}
`
}

func testAccApigPolicyClassClient() (*tfclient.AliyunClient, error) {
	if acctest.Provider == nil || acctest.Provider.Meta() == nil {
		return nil, fmt.Errorf("the alicloud provider is not configured")
	}
	client, ok := acctest.Provider.Meta().(*tfclient.AliyunClient)
	if !ok || client == nil {
		return nil, fmt.Errorf("the provider meta is not an *client.AliyunClient")
	}
	return client, nil
}

// testAccApigPolicyClassListPages walks ListPolicyClasses with an explicit
// page size, independently of the data source implementation, until the
// service returns an empty page. It returns the visible items and the number
// of non-empty pages observed.
func testAccApigPolicyClassListPages(filters map[string]string, pageSize int) ([]map[string]interface{}, int, error) {
	client, err := testAccApigPolicyClassClient()
	if err != nil {
		return nil, 0, err
	}
	items := make([]map[string]interface{}, 0)
	nonEmptyPages := 0
	for page := 1; page <= 20; page++ {
		query := map[string]*string{
			"pageNumber": helper.StringPointer(strconv.Itoa(page)),
			"pageSize":   helper.StringPointer(strconv.Itoa(pageSize)),
		}
		for key, value := range filters {
			query[key] = helper.StringPointer(value)
		}
		response, err := client.RoaGet("APIG", apigPolicyClassAPIVersion, apigPolicyClassAPIAction, query, nil, nil)
		if err != nil {
			return nil, 0, fmt.Errorf("calling ListPolicyClasses page %d: %w", page, err)
		}
		data, ok := response["data"].(map[string]interface{})
		if !ok || data == nil {
			return nil, 0, fmt.Errorf("ListPolicyClasses page %d returned no data object", page)
		}
		rawItems, _ := data["items"].([]interface{})
		if len(rawItems) == 0 {
			return items, nonEmptyPages, nil
		}
		nonEmptyPages++
		for _, raw := range rawItems {
			if item, ok := raw.(map[string]interface{}); ok {
				items = append(items, item)
			}
		}
	}
	return nil, 0, fmt.Errorf("ListPolicyClasses paging exceeded 20 pages")
}

func testAccCheckAliCloudApigPolicyClassMatchesAPI(resourceId string, filters map[string]string, pageSize int, nameRegex string, requireOmittedFields bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		expected, _, err := testAccApigPolicyClassListPages(filters, pageSize)
		if err != nil {
			return err
		}
		if nameRegex != "" {
			re, err := regexp.Compile(nameRegex)
			if err != nil {
				return fmt.Errorf("compiling name regex %q: %w", nameRegex, err)
			}
			filtered := make([]map[string]interface{}, 0, len(expected))
			for _, item := range expected {
				if re.MatchString(testAccPolicyClassString(item["name"])) {
					filtered = append(filtered, item)
				}
			}
			expected = filtered
		}
		return testAccCheckAliCloudApigPolicyClassMatchExpected(s, resourceId, expected, pageSize, requireOmittedFields)
	}
}

func testAccCheckAliCloudApigPolicyClassMultiPageMatchesAPI(resourceId string, pageSize int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		expected, nonEmptyPages, err := testAccApigPolicyClassListPages(map[string]string{}, pageSize)
		if err != nil {
			return err
		}
		if nonEmptyPages < 2 {
			return fmt.Errorf("independent ListPolicyClasses with pageSize=%d returned %d non-empty pages, the multi-page scenario requires at least 2", pageSize, nonEmptyPages)
		}
		if len(expected) <= pageSize {
			return fmt.Errorf("independent ListPolicyClasses with pageSize=%d returned %d visible items, the multi-page scenario requires more than one page", pageSize, len(expected))
		}
		return testAccCheckAliCloudApigPolicyClassMatchExpected(s, resourceId, expected, pageSize, false)
	}
}

func testAccCheckAliCloudApigPolicyClassIDMatchesAPI(resourceId, sourceResourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		source, ok := s.RootModule().Resources[sourceResourceId]
		if !ok {
			return fmt.Errorf("resource not found: %s", sourceResourceId)
		}
		sourceCount, err := strconv.Atoi(source.Primary.Attributes["classes.#"])
		if err != nil {
			return fmt.Errorf("reading %s.classes.#: %w", sourceResourceId, err)
		}
		if sourceCount < 2 {
			return fmt.Errorf("%s returned %d items; the later-page filter scenario requires at least two", sourceResourceId, sourceCount)
		}
		sourceId := source.Primary.Attributes[fmt.Sprintf("classes.%d.policy_class_id", sourceCount-1)]
		if sourceId == "" {
			return fmt.Errorf("%s.classes.%d.policy_class_id is empty", sourceResourceId, sourceCount-1)
		}
		items, _, err := testAccApigPolicyClassListPages(map[string]string{"type": "FlowControl"}, 1)
		if err != nil {
			return err
		}
		expected := make([]map[string]interface{}, 0, 1)
		for _, item := range items {
			if testAccPolicyClassString(item["classId"]) == sourceId {
				expected = append(expected, item)
			}
		}
		if len(expected) != 1 {
			return fmt.Errorf("independent FlowControl ListPolicyClasses returned %d items for id %q, expected 1", len(expected), sourceId)
		}
		return testAccCheckAliCloudApigPolicyClassMatchExpected(s, resourceId, expected, 1, false)
	}
}

func testAccCheckAliCloudApigPolicyClassMatchExpected(s *terraform.State, resourceId string, expected []map[string]interface{}, pageSize int, requireOmittedFields bool) error {
	client, err := testAccApigPolicyClassClient()
	if err != nil {
		return err
	}
	rs, ok := s.RootModule().Resources[resourceId]
	if !ok {
		return fmt.Errorf("resource not found: %s", resourceId)
	}
	attrs := rs.Primary.Attributes
	count, err := strconv.Atoi(attrs["classes.#"])
	if err != nil {
		return fmt.Errorf("reading %s.classes.#: %w", resourceId, err)
	}
	if count != len(expected) {
		return fmt.Errorf("%s.classes.# = %d, independent ListPolicyClasses returned %d visible entries (pageSize=%d)", resourceId, count, len(expected), pageSize)
	}
	for _, countKey := range []string{"ids.#", "names.#"} {
		got, err := strconv.Atoi(attrs[countKey])
		if err != nil {
			return fmt.Errorf("reading %s.%s: %w", resourceId, countKey, err)
		}
		if got != count {
			return fmt.Errorf("%s.%s = %d, classes.# = %d", resourceId, countKey, got, count)
		}
	}
	expectedById := make(map[string]map[string]interface{}, len(expected))
	for _, item := range expected {
		classId := testAccPolicyClassString(item["classId"])
		if classId == "" {
			return fmt.Errorf("independent ListPolicyClasses returned an item without classId")
		}
		if _, duplicate := expectedById[classId]; duplicate {
			return fmt.Errorf("independent ListPolicyClasses returned duplicate classId %q across pages", classId)
		}
		expectedById[classId] = item
	}
	observed := make(map[string]struct{}, count)
	omittedConfigExample := 0
	omittedEnableLog := 0
	omittedDeprecated := 0
	for i := 0; i < count; i++ {
		prefix := fmt.Sprintf("classes.%d.", i)
		classId := attrs[prefix+"policy_class_id"]
		if classId == "" {
			return fmt.Errorf("%s.classes.%d.policy_class_id is empty", resourceId, i)
		}
		if _, duplicate := observed[classId]; duplicate {
			return fmt.Errorf("%s returned duplicate policy class %q", resourceId, classId)
		}
		observed[classId] = struct{}{}
		item, ok := expectedById[classId]
		if !ok {
			return fmt.Errorf("%s returned policy class %q that the independent ListPolicyClasses response does not contain", resourceId, classId)
		}
		name := testAccPolicyClassString(item["name"])
		checks := []struct {
			key  string
			want string
		}{
			{"id", classId},
			{"policy_class_name", name},
			{"region_id", client.RegionId},
			{"alias", testAccPolicyClassString(item["alias"])},
			{"version", testAccPolicyClassString(item["version"])},
			{"description", testAccPolicyClassString(item["description"])},
			{"type", testAccPolicyClassString(item["type"])},
			{"direction", testAccPolicyClassString(item["direction"])},
			{"execute_stage", testAccPolicyClassString(item["executeStage"])},
			{"execute_priority", testAccPolicyClassString(item["executePriority"])},
			{"enable_log", strconv.FormatBool(testAccPolicyClassBool(item["enableLog"]))},
			{"config_example", testAccPolicyClassString(item["configExample"])},
			{"deprecated", strconv.FormatBool(testAccPolicyClassBool(item["deprecated"]))},
		}
		for _, check := range checks {
			if got := attrs[prefix+check.key]; got != check.want {
				return fmt.Errorf("%s.%s%s = %q, expected %q from the independent ListPolicyClasses response", resourceId, prefix, check.key, got, check.want)
			}
		}
		if _, present := item["configExample"]; !present || item["configExample"] == nil {
			omittedConfigExample++
		}
		if _, present := item["enableLog"]; !present || item["enableLog"] == nil {
			omittedEnableLog++
		}
		if _, present := item["deprecated"]; !present || item["deprecated"] == nil {
			omittedDeprecated++
		}
		expectedAttachable := testAccPolicyClassStringSlice(item["attachableResourceTypes"])
		gotAttachableCount, err := strconv.Atoi(attrs[prefix+"attachable_resource_types.#"])
		if err != nil {
			return fmt.Errorf("reading %s.%sattachable_resource_types.#: %w", resourceId, prefix, err)
		}
		if gotAttachableCount != len(expectedAttachable) {
			return fmt.Errorf("%s.%sattachable_resource_types.# = %d, expected %d from the independent ListPolicyClasses response", resourceId, prefix, gotAttachableCount, len(expectedAttachable))
		}
		for j := 0; j < len(expectedAttachable); j++ {
			key := fmt.Sprintf("%sattachable_resource_types.%d", prefix, j)
			if got := attrs[key]; got != expectedAttachable[j] {
				return fmt.Errorf("%s.%s = %q, expected %q from the independent ListPolicyClasses response", resourceId, key, got, expectedAttachable[j])
			}
		}
		if got := attrs[fmt.Sprintf("ids.%d", i)]; got != classId {
			return fmt.Errorf("%s.ids.%d = %q, expected %q", resourceId, i, got, classId)
		}
		if got := attrs[fmt.Sprintf("names.%d", i)]; got != name {
			return fmt.Errorf("%s.names.%d = %q, expected %q", resourceId, i, got, name)
		}
	}
	if count != len(expectedById) {
		for classId := range expectedById {
			if _, ok := observed[classId]; !ok {
				return fmt.Errorf("%s omitted policy class %q returned by the independent ListPolicyClasses response", resourceId, classId)
			}
		}
	}
	if requireOmittedFields && (omittedConfigExample == 0 || omittedEnableLog == 0 || omittedDeprecated == 0) {
		return fmt.Errorf("the independent ListPolicyClasses response did not omit configExample/enableLog/deprecated (omitted configExample=%d enableLog=%d deprecated=%d); the omitted-field tolerance was not exercised", omittedConfigExample, omittedEnableLog, omittedDeprecated)
	}
	return nil
}

func testAccPolicyClassString(value interface{}) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func testAccPolicyClassBool(value interface{}) bool {
	if v, ok := value.(bool); ok {
		return v
	}
	if value == nil {
		return false
	}
	return strings.EqualFold(fmt.Sprint(value), "true")
}

func testAccPolicyClassStringSlice(value interface{}) []string {
	raw, _ := value.([]interface{})
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		out = append(out, testAccPolicyClassString(item))
	}
	return out
}

func testAccCheckAliCloudApigPolicyClassListNonEmpty(resourceId, key string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		value, err := policyClassAttribute(s, resourceId, key)
		if err != nil {
			return err
		}
		count, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("reading %s.%s: %w", resourceId, key, err)
		}
		if count == 0 {
			return fmt.Errorf("%s.%s is empty", resourceId, key)
		}
		return nil
	}
}

func testAccCheckAliCloudApigPolicyClassAttributeAllEqual(resourceId, attribute, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		count, err := policyClassCount(s, resourceId)
		if err != nil {
			return err
		}
		if count == 0 {
			return fmt.Errorf("%s returned no policy classes", resourceId)
		}
		for i := 0; i < count; i++ {
			key := fmt.Sprintf("classes.%d.%s", i, attribute)
			got, err := policyClassAttribute(s, resourceId, key)
			if err != nil {
				return err
			}
			if got != expected {
				return fmt.Errorf("%s.%s = %q, expected %q", resourceId, key, got, expected)
			}
		}
		return nil
	}
}

func testAccCheckAliCloudApigPolicyClassAttributeAllIn(resourceId, attribute string, expected ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		count, err := policyClassCount(s, resourceId)
		if err != nil {
			return err
		}
		if count == 0 {
			return fmt.Errorf("%s returned no policy classes", resourceId)
		}
		allowed := make(map[string]struct{}, len(expected))
		for _, value := range expected {
			allowed[value] = struct{}{}
		}
		for i := 0; i < count; i++ {
			key := fmt.Sprintf("classes.%d.%s", i, attribute)
			got, err := policyClassAttribute(s, resourceId, key)
			if err != nil {
				return err
			}
			if _, ok := allowed[got]; !ok {
				return fmt.Errorf("%s.%s = %q, expected one of %v", resourceId, key, got, expected)
			}
		}
		return nil
	}
}

func testAccCheckAliCloudApigPolicyClassListContains(resourceId, attribute, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		count, err := policyClassCount(s, resourceId)
		if err != nil {
			return err
		}
		if count == 0 {
			return fmt.Errorf("%s returned no policy classes", resourceId)
		}
		for i := 0; i < count; i++ {
			lengthKey := fmt.Sprintf("classes.%d.%s.#", i, attribute)
			lengthValue, err := policyClassAttribute(s, resourceId, lengthKey)
			if err != nil {
				return err
			}
			length, err := strconv.Atoi(lengthValue)
			if err != nil {
				return fmt.Errorf("reading %s.%s: %w", resourceId, lengthKey, err)
			}
			found := false
			for j := 0; j < length; j++ {
				value, err := policyClassAttribute(s, resourceId, fmt.Sprintf("classes.%d.%s.%d", i, attribute, j))
				if err != nil {
					return err
				}
				if value == expected {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("%s.%s does not contain %q", resourceId, lengthKey, expected)
			}
		}
		return nil
	}
}

func policyClassCount(s *terraform.State, resourceId string) (int, error) {
	value, err := policyClassAttribute(s, resourceId, "classes.#")
	if err != nil {
		return 0, err
	}
	count, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("reading %s.classes.#: %w", resourceId, err)
	}
	return count, nil
}

func policyClassAttribute(s *terraform.State, resourceId, key string) (string, error) {
	rs, ok := s.RootModule().Resources[resourceId]
	if !ok {
		return "", fmt.Errorf("resource not found: %s", resourceId)
	}
	return rs.Primary.Attributes[key], nil
}

func testAccCheckAliCloudApigPolicyClassOutputFile(resourceId, outputFile string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceId)
		}
		attrs := rs.Primary.Attributes
		count, err := strconv.Atoi(attrs["classes.#"])
		if err != nil {
			return fmt.Errorf("reading %s.classes.#: %w", resourceId, err)
		}
		expected := make([]map[string]interface{}, 0, count)
		for i := 0; i < count; i++ {
			prefix := fmt.Sprintf("classes.%d.", i)
			attachableCount, err := strconv.Atoi(attrs[prefix+"attachable_resource_types.#"])
			if err != nil {
				return fmt.Errorf("reading %s.%sattachable_resource_types.#: %w", resourceId, prefix, err)
			}
			attachable := make([]interface{}, 0, attachableCount)
			for j := 0; j < attachableCount; j++ {
				attachable = append(attachable, attrs[fmt.Sprintf("%sattachable_resource_types.%d", prefix, j)])
			}
			enableLog, err := strconv.ParseBool(attrs[prefix+"enable_log"])
			if err != nil {
				return fmt.Errorf("reading %s.%senable_log: %w", resourceId, prefix, err)
			}
			deprecated, err := strconv.ParseBool(attrs[prefix+"deprecated"])
			if err != nil {
				return fmt.Errorf("reading %s.%sdeprecated: %w", resourceId, prefix, err)
			}
			expected = append(expected, map[string]interface{}{
				"id":                        attrs[prefix+"id"],
				"policy_class_id":           attrs[prefix+"policy_class_id"],
				"policy_class_name":         attrs[prefix+"policy_class_name"],
				"region_id":                 attrs[prefix+"region_id"],
				"alias":                     attrs[prefix+"alias"],
				"version":                   attrs[prefix+"version"],
				"description":               attrs[prefix+"description"],
				"type":                      attrs[prefix+"type"],
				"direction":                 attrs[prefix+"direction"],
				"attachable_resource_types": attachable,
				"execute_stage":             attrs[prefix+"execute_stage"],
				"execute_priority":          attrs[prefix+"execute_priority"],
				"enable_log":                enableLog,
				"config_example":            attrs[prefix+"config_example"],
				"deprecated":                deprecated,
			})
		}
		content, err := os.ReadFile(outputFile)
		if err != nil {
			return fmt.Errorf("reading %s output_file: %w", resourceId, err)
		}
		actual := make([]map[string]interface{}, 0)
		if err := json.Unmarshal(content, &actual); err != nil {
			return fmt.Errorf("decoding %s output_file: %w", resourceId, err)
		}
		if !reflect.DeepEqual(actual, expected) {
			return fmt.Errorf("%s output_file does not match state classes; expected %#v, got %#v", resourceId, expected, actual)
		}
		return nil
	}
}
