package nas_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudNasAgenticSpaces_basic(t *testing.T) {
	dataSourceId := "data.alicloud_nas_agentic_spaces.default"
	name := fmt.Sprintf("tf-testacc-nas-agentic-spaces-%d", tfacctest.RandIntRange(100000, 999999))
	twoPath := fmt.Sprintf("/%s-two/", name)
	missingPath := fmt.Sprintf("/%s-missing/", name)
	missingAgenticSpaceId := "agentic-000000000000"

	spaceOne := "alicloud_nas_agentic_space.one"
	spaceTwo := "alicloud_nas_agentic_space.two"
	fileSystem := "alicloud_nas_file_system.default"
	acctest.CheckoutSupportedRegions(t, true, []config.Region{config.Hangzhou})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAgenticSpaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAgenticSpacesDataSourceConfig(name, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgenticSpacesResult(dataSourceId, []string{spaceOne, spaceTwo}, fileSystem),
				),
			},
			{
				Config: testAccAgenticSpacesDataSourceConfig(name, fmt.Sprintf(`
  filters {
    key   = "AgenticSpaceIds"
    value = alicloud_nas_agentic_space.one.agentic_space_id
  }
`)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgenticSpacesResult(dataSourceId, []string{spaceOne}, fileSystem),
				),
			},
			{
				Config: testAccAgenticSpacesDataSourceConfig(name, fmt.Sprintf(`
  filters {
    key   = "FileSystemPath"
    value = %q
  }
`, twoPath)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgenticSpacesResult(dataSourceId, []string{spaceTwo}, fileSystem),
				),
			},
			{
				Config: testAccAgenticSpacesDataSourceConfig(name, fmt.Sprintf(`
  filters {
    key   = "FileSystemPath"
    value = %q
  }
`, missingPath)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgenticSpacesResult(dataSourceId, nil, fileSystem),
				),
			},
			{
				Config: testAccAgenticSpacesDataSourceConfig(name, fmt.Sprintf(`
  filters {
    key   = "AgenticSpaceIds"
    value = %q
  }
`, missingAgenticSpaceId)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgenticSpacesResult(dataSourceId, nil, fileSystem),
				),
			},
		},
	})
}

func testAccAgenticSpacesDataSourceConfig(name, filterBlock string) string {
	return fmt.Sprintf(`
variable "zone_id" {
  default = "cn-hangzhou-k"
}

resource "alicloud_nas_file_system" "default" {
  protocol_type    = "NFS"
  storage_type     = "Agentic"
  file_system_type = "standard"
  zone_id          = var.zone_id

  lifecycle {
    ignore_changes = [zone_id]
  }
}

resource "alicloud_nas_agentic_space" "one" {
  file_system_id   = alicloud_nas_file_system.default.id
  azone            = var.zone_id
  file_system_path = "/%[1]s-one/"
  quota {
    file_count_limit = 10000
    size_limit       = 10737418240
  }
}

resource "alicloud_nas_agentic_space" "two" {
  file_system_id   = alicloud_nas_file_system.default.id
  azone            = var.zone_id
  file_system_path = "/%[1]s-two/"
  quota {
    file_count_limit = 10000
    size_limit       = 10737418240
  }
}

data "alicloud_nas_agentic_spaces" "default" {
  file_system_id = alicloud_nas_file_system.default.id
  depends_on     = [alicloud_nas_agentic_space.one, alicloud_nas_agentic_space.two]
%[2]s
}
`, name, filterBlock)
}

func testAccCheckAgenticSpacesResult(dataSourceId string, spaceResources []string, fileSystemResource string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[dataSourceId]
		if !ok {
			return fmt.Errorf("data source %s not found in state", dataSourceId)
		}
		fileSystem, ok := s.RootModule().Resources[fileSystemResource]
		if !ok {
			return fmt.Errorf("resource %s not found in state", fileSystemResource)
		}
		wantSpaces := make(map[string]*terraform.ResourceState, len(spaceResources))
		for _, name := range spaceResources {
			space, ok := s.RootModule().Resources[name]
			if !ok {
				return fmt.Errorf("resource %s not found in state", name)
			}
			wantSpaces[space.Primary.ID] = space
		}
		attrs := rs.Primary.Attributes
		count, err := strconv.Atoi(attrs["agentic_spaces.#"])
		if err != nil {
			return fmt.Errorf("%s agentic_spaces.# is missing or invalid: %q", dataSourceId, attrs["agentic_spaces.#"])
		}
		if count != len(wantSpaces) {
			return fmt.Errorf("%s returned %d agentic_spaces, want %d", dataSourceId, count, len(wantSpaces))
		}
		if got := attrs["ids.#"]; got != strconv.Itoa(len(wantSpaces)) {
			return fmt.Errorf("%s ids.# = %q, want %d", dataSourceId, got, len(wantSpaces))
		}
		seen := make(map[string]struct{}, count)
		for i := 0; i < count; i++ {
			prefix := fmt.Sprintf("agentic_spaces.%d.", i)
			id := attrs[prefix+"id"]
			space, ok := wantSpaces[id]
			if !ok {
				return fmt.Errorf("%s returned unexpected AgenticSpace %q", dataSourceId, id)
			}
			seen[id] = struct{}{}
			if got := attrs[fmt.Sprintf("ids.%d", i)]; got != id {
				return fmt.Errorf("%s ids.%d = %q, want %q", dataSourceId, i, got, id)
			}
			if got := attrs[prefix+"file_system_id"]; got != fileSystem.Primary.ID {
				return fmt.Errorf("%s %sfile_system_id = %q, want %q", dataSourceId, prefix, got, fileSystem.Primary.ID)
			}
			if got := attrs[prefix+"status"]; got != "Running" {
				return fmt.Errorf("%s %sstatus = %q, want Running", dataSourceId, prefix, got)
			}
			if got := attrs[prefix+"quota.file_count_limit"]; got != "10000" {
				return fmt.Errorf("%s %squota.file_count_limit = %q, want 10000", dataSourceId, prefix, got)
			}
			if got := attrs[prefix+"quota.size_limit"]; got != "10737418240" {
				return fmt.Errorf("%s %squota.size_limit = %q, want 10737418240", dataSourceId, prefix, got)
			}
			for _, field := range []string{"agentic_space_id", "azone", "file_system_path", "description", "region_id", "create_time", "update_time", "file_count_usage", "space_usage"} {
				if got, want := attrs[prefix+field], space.Primary.Attributes[field]; got != want {
					return fmt.Errorf("%s %s%s = %q, want %q", dataSourceId, prefix, field, got, want)
				}
			}
			for _, field := range []string{"agentic_space_id", "azone", "file_system_path", "region_id", "create_time", "update_time"} {
				if got := attrs[prefix+field]; got == "" {
					return fmt.Errorf("%s %s%s is empty, want a value", dataSourceId, prefix, field)
				}
			}
			if got := attrs[prefix+"azone"]; got != agenticSpaceTestZoneId {
				return fmt.Errorf("%s %sazone = %q, want %q", dataSourceId, prefix, got, agenticSpaceTestZoneId)
			}
		}
		if len(seen) != len(wantSpaces) {
			return fmt.Errorf("%s returned %d unique AgenticSpaces, want %d", dataSourceId, len(seen), len(wantSpaces))
		}
		return nil
	}
}
