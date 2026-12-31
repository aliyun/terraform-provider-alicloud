package esa_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudEsaRoutineEnvironmentVariablesDataSource_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccrvd%d", rand)

	allId := "data.alicloud_esa_routine_environment_variables.all"
	kwId := "data.alicloud_esa_routine_environment_variables.keyword"
	noMatchId := "data.alicloud_esa_routine_environment_variables.nomatch"
	otherId := "data.alicloud_esa_routine_environment_variables.other"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaRoutineEnvironmentVariablesDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEsaRoutineEnvironmentVariablesDataSourceConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(allId, "id", name+"a:production"),
					resource.TestCheckResourceAttr(allId, "environment_variable_count", "2"),
					resource.TestCheckResourceAttr(allId, "environment_variables.FOO.type", "plain_text"),
					resource.TestCheckResourceAttr(allId, "environment_variables.FOO.value", "bar"),
					resource.TestCheckResourceAttr(allId, "environment_variables.BAR.type", "plain_text"),
					resource.TestCheckResourceAttr(allId, "environment_variables.BAR.value", "qux"),
					resource.TestCheckResourceAttr(kwId, "id", name+"a:production"),
					resource.TestCheckResourceAttr(kwId, "environment_variable_count", "1"),
					resource.TestCheckResourceAttr(kwId, "environment_variables.FOO.type", "plain_text"),
					resource.TestCheckResourceAttr(kwId, "environment_variables.FOO.value", "bar"),
					resource.TestCheckResourceAttr(kwId, "environment_variables.%", "1"),
					resource.TestCheckResourceAttr(noMatchId, "id", name+"a:production"),
					resource.TestCheckResourceAttr(noMatchId, "environment_variable_count", "0"),
					resource.TestCheckResourceAttr(noMatchId, "environment_variables.%", "0"),
					resource.TestCheckResourceAttr(otherId, "id", name+"b:production"),
					resource.TestCheckResourceAttr(otherId, "environment_variable_count", "1"),
					resource.TestCheckResourceAttr(otherId, "environment_variables.OTHER.type", "plain_text"),
					resource.TestCheckResourceAttr(otherId, "environment_variables.OTHER.value", "boundary"),
				),
			},
			{
				ResourceName:      "alicloud_esa_routine_environment_variables.a",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccEsaRoutineEnvironmentVariablesDataSourceConfigWithFooValue(name, "after"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(allId, "id", name+"a:production"),
					resource.TestCheckResourceAttr(allId, "environment_variable_count", "2"),
					resource.TestCheckResourceAttr(allId, "environment_variables.FOO.type", "plain_text"),
					resource.TestCheckResourceAttr(allId, "environment_variables.FOO.value", "after"),
					resource.TestCheckResourceAttr(allId, "environment_variables.BAR.value", "qux"),
					resource.TestCheckResourceAttr(kwId, "id", name+"a:production"),
					resource.TestCheckResourceAttr(kwId, "environment_variable_count", "1"),
					resource.TestCheckResourceAttr(kwId, "environment_variables.FOO.type", "plain_text"),
					resource.TestCheckResourceAttr(kwId, "environment_variables.FOO.value", "after"),
					resource.TestCheckResourceAttr(noMatchId, "environment_variable_count", "0"),
					resource.TestCheckResourceAttr(otherId, "id", name+"b:production"),
					resource.TestCheckResourceAttr(otherId, "environment_variables.OTHER.value", "boundary"),
				),
			},
			{
				ResourceName:      "alicloud_esa_routine_environment_variables.a",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccEsaRoutineEnvironmentVariablesDataSourceOtherConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(otherId, "id", name+"b:production"),
					resource.TestCheckResourceAttr(otherId, "environment_variable_count", "1"),
					resource.TestCheckResourceAttr(otherId, "environment_variables.OTHER.type", "plain_text"),
					resource.TestCheckResourceAttr(otherId, "environment_variables.OTHER.value", "boundary"),
					testAccCheckEsaRoutineEnvironmentVariablesIsolation(name+"a", name+"b"),
				),
			},
			{
				ResourceName:      "alicloud_esa_routine_environment_variables.b",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudEsaRoutineEnvironmentVariablesDataSource_pagination(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccrvdp%d", rand)
	resourceId := "alicloud_esa_routine_environment_variables.default"
	keywordId := "data.alicloud_esa_routine_environment_variables.keyword"
	noMatchId := "data.alicloud_esa_routine_environment_variables.nomatch"

	var builder strings.Builder
	for i := 0; i < 51; i++ {
		builder.WriteString(fmt.Sprintf("    KEY_%02d = { type = \"plain_text\"\n      value = \"v%02d\" }\n", i, i))
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaRoutineEnvironmentVariablesDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEsaRoutineEnvironmentVariablesDataSourcePaginationConfig(name, builder.String()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "environment_variable_count", "51"),
					resource.TestCheckResourceAttr(keywordId, "id", name+":production"),
					resource.TestCheckResourceAttr(keywordId, "environment_variable_count", "51"),
					resource.TestCheckResourceAttr(keywordId, "environment_variables.KEY_00.type", "plain_text"),
					resource.TestCheckResourceAttr(keywordId, "environment_variables.KEY_00.value", "v00"),
					resource.TestCheckResourceAttr(keywordId, "environment_variables.KEY_50.type", "plain_text"),
					resource.TestCheckResourceAttr(keywordId, "environment_variables.KEY_50.value", "v50"),
					resource.TestCheckResourceAttr(keywordId, "environment_variables.%", "51"),
					resource.TestCheckResourceAttr(noMatchId, "id", name+":production"),
					resource.TestCheckResourceAttr(noMatchId, "environment_variable_count", "0"),
					resource.TestCheckResourceAttr(noMatchId, "environment_variables.%", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckEsaRoutineEnvironmentVariablesIsolation(removedName, retainedName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acctest.Provider.Meta().(*client.AliyunClient)
		_, err := client.RpcPost("ESA", "2024-09-10", "GetRoutine", nil, map[string]interface{}{"Name": removedName}, false)
		if err == nil || !testAccEsaRoutineNotFound(err) {
			return fmt.Errorf("removed Routine %s was not confirmed absent: %v", removedName, err)
		}
		if _, err := client.RpcPost("ESA", "2024-09-10", "GetRoutine", nil, map[string]interface{}{"Name": retainedName}, false); err != nil {
			return fmt.Errorf("retained Routine %s is unavailable: %w", retainedName, err)
		}
		remaining, err := testAccEsaRoutineEnvironmentVariablesRemaining(client, retainedName, "production")
		if err != nil {
			return fmt.Errorf("reading retained Routine %s variables: %w", retainedName, err)
		}
		if remaining != 1 {
			return fmt.Errorf("retained Routine %s has %d variables, want 1", retainedName, remaining)
		}
		fmt.Printf("destroy verification: removed Routine %s is absent; retained Routine %s still has its variable\n", removedName, retainedName)
		return nil
	}
}

func testAccEsaRoutineEnvironmentVariablesDataSourceConfig(name string) string {
	return testAccEsaRoutineEnvironmentVariablesDataSourceConfigWithFooValue(name, "bar")
}

func testAccEsaRoutineEnvironmentVariablesDataSourceConfigWithFooValue(name, fooValue string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_esa_routine" "a" {
  name        = "${var.name}a"
  description = "${var.name}a"
}

resource "alicloud_esa_routine" "b" {
  name        = "${var.name}b"
  description = "${var.name}b"
}

resource "alicloud_esa_routine_environment_variables" "a" {
  routine_name = alicloud_esa_routine.a.name
  env          = "production"
  environment_variables = {
    FOO = {
      type  = "plain_text"
      value = "%s"
    }
    BAR = {
      type  = "plain_text"
      value = "qux"
    }
  }
}

resource "alicloud_esa_routine_environment_variables" "b" {
  routine_name = alicloud_esa_routine.b.name
  env          = "production"
  environment_variables = {
    OTHER = {
      type  = "plain_text"
      value = "boundary"
    }
  }
}

data "alicloud_esa_routine_environment_variables" "all" {
  routine_name = alicloud_esa_routine.a.name
  env          = "production"
  depends_on   = [alicloud_esa_routine_environment_variables.a]
}

data "alicloud_esa_routine_environment_variables" "keyword" {
  routine_name = alicloud_esa_routine.a.name
  env          = "production"
  keyword      = "FOO"
  depends_on   = [alicloud_esa_routine_environment_variables.a]
}

data "alicloud_esa_routine_environment_variables" "nomatch" {
  routine_name = alicloud_esa_routine.a.name
  env          = "production"
  keyword      = "NO_SUCH_VARIABLE"
  depends_on   = [alicloud_esa_routine_environment_variables.a]
}

data "alicloud_esa_routine_environment_variables" "other" {
  routine_name = alicloud_esa_routine.b.name
  env          = "production"
  depends_on   = [alicloud_esa_routine_environment_variables.b]
}
`, name, fooValue)
}

func testAccEsaRoutineEnvironmentVariablesDataSourceOtherConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_esa_routine" "b" {
  name        = "${var.name}b"
  description = "${var.name}b"
}

resource "alicloud_esa_routine_environment_variables" "b" {
  routine_name = alicloud_esa_routine.b.name
  env          = "production"
  environment_variables = {
    OTHER = {
      type  = "plain_text"
      value = "boundary"
    }
  }
}

data "alicloud_esa_routine_environment_variables" "other" {
  routine_name = alicloud_esa_routine.b.name
  env          = "production"
  depends_on   = [alicloud_esa_routine_environment_variables.b]
}
`, name)
}

func testAccEsaRoutineEnvironmentVariablesDataSourcePaginationConfig(name, environmentVariables string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_esa_routine" "default" {
  name        = var.name
  description = var.name
}

resource "alicloud_esa_routine_environment_variables" "default" {
  routine_name = alicloud_esa_routine.default.name
  env          = "production"
  environment_variables = {
%s
  }
}

data "alicloud_esa_routine_environment_variables" "keyword" {
  routine_name = alicloud_esa_routine.default.name
  env          = "production"
  keyword      = "KEY_"
  depends_on   = [alicloud_esa_routine_environment_variables.default]
}

data "alicloud_esa_routine_environment_variables" "nomatch" {
  routine_name = alicloud_esa_routine.default.name
  env          = "production"
  keyword      = "NO_SUCH_VARIABLE"
  depends_on   = [alicloud_esa_routine_environment_variables.default]
}
`, name, environmentVariables)
}
