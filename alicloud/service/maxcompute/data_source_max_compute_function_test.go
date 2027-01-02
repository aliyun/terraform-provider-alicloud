package maxcompute_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudMaxComputeFunctionDataSource_basic(t *testing.T) {
	projectName := os.Getenv("MAX_COMPUTE_FUNCTION_PROJECT_NAME")
	functionName := os.Getenv("MAX_COMPUTE_FUNCTION_NAME")
	resourceId := "data.alicloud_max_compute_function.default"
	functionConfig := fmt.Sprintf(`
data "alicloud_max_compute_function" "default" {
  project_name  = %q
  function_name = %q
}
`, projectName, functionName)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
			if projectName == "" || functionName == "" {
				t.Skip("MAX_COMPUTE_FUNCTION_PROJECT_NAME and MAX_COMPUTE_FUNCTION_NAME are not set; MaxCompute 2022-01-04 exposes no API to create a function, so the positive case requires an existing Java UDF that has a schema, an implementation class, and referenced resources")
			}
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: functionConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "id", projectName+":"+functionName),
					resource.TestCheckResourceAttr(resourceId, "project_name", projectName),
					resource.TestCheckResourceAttr(resourceId, "function_name", functionName),
					resource.TestCheckResourceAttrSet(resourceId, "owner"),
					resource.TestCheckResourceAttrSet(resourceId, "schema"),
					resource.TestCheckResourceAttrSet(resourceId, "class"),
					resource.TestCheckResourceAttrSet(resourceId, "resources"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrWith(resourceId, "create_time", maxComputeFunctionCheckCreateTime),
				),
			},
		},
	})
}

func TestAccAliCloudMaxComputeFunctionDataSource_notFound(t *testing.T) {
	functionConfig := `
data "alicloud_max_compute_function" "default" {
  project_name  = "tfaccmcfnmissingproj"
  function_name = "tfacc_missing_fn"
}
`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      functionConfig,
				ExpectError: regexp.MustCompile(`(?s)Reading alicloud_max_compute_function: function not found.*does not exist`),
			},
		},
	})
}

func maxComputeFunctionCheckCreateTime(value string) error {
	if _, err := time.Parse("2006-01-02T15:04:05.000Z07:00", value); err != nil {
		return fmt.Errorf("create_time %q is not in RFC3339 UTC format with millisecond precision: %w", value, err)
	}
	return nil
}
