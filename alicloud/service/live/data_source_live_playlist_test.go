package live_test

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	livePlaylistDataSourceTestId        = "data.alicloud_live_playlist.default"
	livePlaylistDataSourceTestAllId     = "data.alicloud_live_playlist.all"
	livePlaylistDataSourceTestMissingId = "data.alicloud_live_playlist.missing"
)

func TestAccAliCloudLivePlaylistDataSource_basic0(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
	acctest.PreCheck(t)
	casterID := livePlaylistTestCreateCaster(t)
	media := livePlaylistTestPickVodMedia(t, 1)
	repeatOne := int64(1)
	items := []livePlaylistTestItem{{Name: "item1", Type: "vod", Value: media[0]}}

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLivePlaylistDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLivePlaylistDataSourceQueryConfig(casterID, "tf-acc-live-playlists", &repeatOne, items, false, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(livePlaylistDataSourceTestId, "playlists.#", "1"),
					resource.TestCheckResourceAttr(livePlaylistDataSourceTestId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(livePlaylistDataSourceTestId, "ids.0", livePlaylistTestResourceId, "id"),
					resource.TestCheckResourceAttrPair(livePlaylistDataSourceTestId, "playlists.0.program_id", livePlaylistTestResourceId, "id"),
					resource.TestCheckResourceAttr(livePlaylistDataSourceTestId, "playlists.0.program_name", "tf-acc-live-playlists"),
					resource.TestCheckResourceAttr(livePlaylistDataSourceTestId, "playlists.0.caster_id", casterID),
					resource.TestCheckResourceAttr(livePlaylistDataSourceTestId, "playlists.0.repeat_number", "1"),
					resource.TestCheckResourceAttr(livePlaylistDataSourceTestId, "playlists.0.status", "Stopped"),
					testAccLivePlaylistDataSourceCheckCounts(livePlaylistDataSourceTestId, 1),
				),
			},
			{
				Config: testAccLivePlaylistDataSourceQueryConfig(casterID, "tf-acc-live-playlists", &repeatOne, items, true, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(livePlaylistDataSourceTestId, "playlists.#", "1"),
					resource.TestCheckResourceAttrPair(livePlaylistDataSourceTestId, "playlists.0.program_id", livePlaylistTestResourceId, "id"),
					testAccLivePlaylistDataSourceCheckCounts(livePlaylistDataSourceTestId, 1),
					resource.TestCheckResourceAttrWith(livePlaylistDataSourceTestAllId, "ids.#", livePlaylistDataSourceTestCountAtLeastOne),
					resource.TestCheckResourceAttrWith(livePlaylistDataSourceTestAllId, "playlists.#", livePlaylistDataSourceTestCountAtLeastOne),
					resource.TestCheckResourceAttr(livePlaylistDataSourceTestMissingId, "playlists.#", "0"),
					resource.TestCheckResourceAttr(livePlaylistDataSourceTestMissingId, "ids.#", "0"),
				),
			},
		},
	})
}

func livePlaylistDataSourceTestCountAtLeastOne(value string) error {
	count, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("unexpected attribute value %q: %v", value, err)
	}
	if count < 1 {
		return fmt.Errorf("expected at least one entry, got %d", count)
	}
	return nil
}

func testAccLivePlaylistDataSourceCheckCounts(dataSourceId string, wantPlaylists int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[dataSourceId]
		if !ok {
			return fmt.Errorf("%s is not in state", dataSourceId)
		}
		playlists, err := strconv.Atoi(rs.Primary.Attributes["playlists.#"])
		if err != nil {
			return fmt.Errorf("%s playlists.# is not an integer: %v", dataSourceId, err)
		}
		if playlists != wantPlaylists {
			return fmt.Errorf("%s playlists.# = %d, want %d", dataSourceId, playlists, wantPlaylists)
		}
		ids, err := strconv.Atoi(rs.Primary.Attributes["ids.#"])
		if err != nil {
			return fmt.Errorf("%s ids.# is not an integer: %v", dataSourceId, err)
		}
		if ids != playlists {
			return fmt.Errorf("%s ids.# = %d does not match playlists.# = %d", dataSourceId, ids, playlists)
		}
		total, err := strconv.Atoi(rs.Primary.Attributes["total_count"])
		if err != nil {
			return fmt.Errorf("%s total_count is not an integer: %v", dataSourceId, err)
		}
		if total < playlists {
			return fmt.Errorf("%s total_count = %d is smaller than the matched playlist count %d", dataSourceId, total, playlists)
		}
		return nil
	}
}

func testAccLivePlaylistDataSourceQueryConfig(casterID, programName string, repeatNumber *int64, items []livePlaylistTestItem, includeAll, includeMissing bool) string {
	var builder strings.Builder
	builder.WriteString(testAccLivePlaylistConfig(casterID, programName, repeatNumber, "", items...))
	builder.WriteString("\ndata \"alicloud_live_playlist\" \"default\" {\n  program_id = alicloud_live_playlist.default.id\n}\n")
	if includeAll {
		builder.WriteString("\ndata \"alicloud_live_playlist\" \"all\" {}\n")
	}
	if includeMissing {
		builder.WriteString("\ndata \"alicloud_live_playlist\" \"missing\" {\n  program_id = \"00000000-0000-0000-0000-000000000000\"\n}\n")
	}
	return builder.String()
}
