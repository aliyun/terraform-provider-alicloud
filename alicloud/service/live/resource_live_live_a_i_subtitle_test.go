package live_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// TestAccAliCloudLiveLiveAISubtitle_basic0 verifies the smallest legal subtitle
// template, its default behaviour, an in-place update, and import.
func TestAccAliCloudLiveLiveAISubtitle_basic0(t *testing.T) {
	resourceId := "alicloud_live_live_a_i_subtitle.default"
	name := fmt.Sprintf("tf-testacc-subtitle-%d", tfacctest.RandIntRange(10000, 99999))

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLiveAISubtitleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLiveAISubtitleBasic0(name, 20, 0.037),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("subtitle_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("src_language"), knownvalue.StringExact("zh-CN")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("position_normalized"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.Float64Exact(0.32),
						knownvalue.Float64Exact(0.27),
					})),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("word_per_line"), knownvalue.Int64Exact(20)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_size_normalized"), knownvalue.Float64Exact(0.037)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("show_source_lan"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("subtitle_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLiveAISubtitleBasic0(name+"-update", 30, 0.05),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("subtitle_name"), knownvalue.StringExact(name+"-update")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("word_per_line"), knownvalue.Int64Exact(30)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_size_normalized"), knownvalue.Float64Exact(0.05)),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudLiveLiveAISubtitle_complete0 verifies every configurable argument,
// an update that changes all of them, the optional argument removal semantics,
// a second template in the same scope to distinguish the identity on read and
// import, and import.
func TestAccAliCloudLiveLiveAISubtitle_complete0(t *testing.T) {
	resourceId := "alicloud_live_live_a_i_subtitle.default"
	otherId := "alicloud_live_live_a_i_subtitle.other"
	name := fmt.Sprintf("tf-testacc-subtitle-%d", tfacctest.RandIntRange(10000, 99999))

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLiveAISubtitleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLiveAISubtitleComplete0(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("subtitle_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("src_language"), knownvalue.StringExact("zh-CN")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("dst_language"), knownvalue.StringExact("en-US")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_color"), knownvalue.StringExact("0xFFFFFF")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_name"), knownvalue.StringExact("AlibabaPuHuiTi-Regular")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("bg_color"), knownvalue.StringExact("0xFF0000")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("position_normalized"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.Float64Exact(0.32),
						knownvalue.Float64Exact(0.27),
					})),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("show_source_lan"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("max_lines"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("word_per_line"), knownvalue.Int64Exact(20)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_size_normalized"), knownvalue.Float64Exact(0.037)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("border_width_normalized"), knownvalue.Float64Exact(0.05)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("bg_width_normalized"), knownvalue.Float64Exact(0.09)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("description"), knownvalue.StringExact("live ai subtitle template")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("width"), knownvalue.StringExact("1280")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("height"), knownvalue.StringExact("720")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("subtitle_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(otherId, tfjsonpath.New("subtitle_name"), knownvalue.StringExact(name+"-other")),
					statecheck.ExpectKnownValue(otherId, tfjsonpath.New("src_language"), knownvalue.StringExact("en-US")),
					statecheck.ExpectKnownValue(otherId, tfjsonpath.New("subtitle_id"), knownvalue.NotNull()),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      otherId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLiveAISubtitleComplete0Update(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("subtitle_name"), knownvalue.StringExact(name+"-update")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("src_language"), knownvalue.StringExact("en-US")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("dst_language"), knownvalue.StringExact("ru-RU")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_color"), knownvalue.StringExact("0x000000")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_name"), knownvalue.StringExact("NotoSansHans-Regular")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("bg_color"), knownvalue.StringExact("0x00FF00")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("position_normalized"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.Float64Exact(0.4),
						knownvalue.Float64Exact(0.5),
					})),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("show_source_lan"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("max_lines"), knownvalue.Int64Exact(3)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("word_per_line"), knownvalue.Int64Exact(30)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_size_normalized"), knownvalue.Float64Exact(0.05)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("border_width_normalized"), knownvalue.Float64Exact(0.1)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("bg_width_normalized"), knownvalue.Float64Exact(0.2)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("description"), knownvalue.StringExact("live ai subtitle template updated")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("width"), knownvalue.StringExact("1920")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("height"), knownvalue.StringExact("1080")),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Optional+Computed arguments removed from the configuration
				// keep their state values after an unrelated update.
				Config: testAccLiveAISubtitleComplete0Minimal(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("subtitle_name"), knownvalue.StringExact(name+"-minimal")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("src_language"), knownvalue.StringExact("zh-CN")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("position_normalized"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.Float64Exact(0.32),
						knownvalue.Float64Exact(0.27),
					})),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("word_per_line"), knownvalue.Int64Exact(20)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_size_normalized"), knownvalue.Float64Exact(0.037)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("dst_language"), knownvalue.StringExact("ru-RU")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_color"), knownvalue.StringExact("0x000000")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_name"), knownvalue.StringExact("NotoSansHans-Regular")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("bg_color"), knownvalue.StringExact("0x00FF00")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("show_source_lan"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("max_lines"), knownvalue.Int64Exact(3)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("border_width_normalized"), knownvalue.Float64Exact(0.1)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("bg_width_normalized"), knownvalue.Float64Exact(0.2)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("description"), knownvalue.StringExact("live ai subtitle template updated")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("width"), knownvalue.StringExact("1920")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("height"), knownvalue.StringExact("1080")),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The removed optional arguments can be set explicitly again
				// with a different set of legal values.
				Config: testAccLiveAISubtitleComplete0Reset(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("dst_language"), knownvalue.StringExact("es-ES")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_color"), knownvalue.StringExact("0x00FFFF")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("font_name"), knownvalue.StringExact("KaiTi")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("bg_color"), knownvalue.StringExact("0x0000FF")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("show_source_lan"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("max_lines"), knownvalue.Int64Exact(5)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("border_width_normalized"), knownvalue.Float64Exact(0.25)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("bg_width_normalized"), knownvalue.Float64Exact(0.3)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("description"), knownvalue.StringExact("live ai subtitle template b")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("width"), knownvalue.StringExact("854")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("height"), knownvalue.StringExact("480")),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A configured zero is a legitimate value and is kept once
				// tracked; the service cannot distinguish it from an unset
				// argument during import.
				Config: testAccLiveAISubtitleComplete0Zero(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("border_width_normalized"), knownvalue.Float64Exact(0)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("bg_width_normalized"), knownvalue.Float64Exact(0)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("show_source_lan"), knownvalue.Bool(true)),
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"border_width_normalized", "bg_width_normalized"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("expected 1 imported subtitle template, got %d", len(states))
					}
					imported := states[0]
					if got := imported.Attributes["subtitle_name"]; got != name+"-minimal" {
						return fmt.Errorf("imported subtitle_name = %q, want %q", got, name+"-minimal")
					}
					if got := imported.Attributes["dst_language"]; got != "es-ES" {
						return fmt.Errorf("imported dst_language = %q, want %q", got, "es-ES")
					}
					if got := imported.Attributes["width"]; got != "854" {
						return fmt.Errorf("imported width = %q, want %q", got, "854")
					}
					if got := imported.Attributes["description"]; got != "live ai subtitle template b" {
						return fmt.Errorf("imported description = %q, want %q", got, "live ai subtitle template b")
					}
					if got := imported.Attributes["show_source_lan"]; got != "true" {
						return fmt.Errorf("imported show_source_lan = %q, want %q", got, "true")
					}
					for _, key := range []string{"border_width_normalized", "bg_width_normalized"} {
						if got, ok := imported.Attributes[key]; ok {
							return fmt.Errorf("imported %s = %q, want unset", key, got)
						}
					}
					return nil
				},
			},
		},
	})
}

func testAccCheckLiveAISubtitleDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_live_live_a_i_subtitle" {
			continue
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		// DescribeLiveAISubtitle is a list operation; scan every page and match
		// on SubtitleId so a template that is still present is never mistaken
		// for a deleted one just because it is not on the first page.
		for page := 1; page <= 100; page++ {
			request := map[string]interface{}{
				"SubtitleId": rs.Primary.ID,
				"PageNumber": fmt.Sprintf("%d", page),
				"PageSize":   "100",
			}
			if client.RegionId != "" {
				request["RegionId"] = client.RegionId
			}
			response, err := client.RpcPost("live", "2016-11-01", "DescribeLiveAISubtitle", nil, request, false)
			if err != nil {
				return fmt.Errorf("reading the subtitle template %s to confirm its deletion: %v", rs.Primary.ID, err)
			}
			configs, _ := response["SubtitleConfigs"].(map[string]interface{})
			if configs == nil {
				break
			}
			items, _ := configs["SubtitleConfig"].([]interface{})
			for _, item := range items {
				object, _ := item.(map[string]interface{})
				if object == nil {
					continue
				}
				if id, _ := object["SubtitleId"].(string); id == rs.Primary.ID {
					return fmt.Errorf("the subtitle template %s still exists", rs.Primary.ID)
				}
			}
			if len(items) < 100 {
				break
			}
		}
	}
	return nil
}

func testAccLiveAISubtitleBasic0(name string, wordPerLine int, fontSize float64) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_live_live_a_i_subtitle" "default" {
  subtitle_name        = var.name
  src_language         = "zh-CN"
  position_normalized  = [0.32, 0.27]
  word_per_line        = %d
  font_size_normalized = %v
}
`, name, wordPerLine, fontSize)
}

func testAccLiveAISubtitleOtherTemplate(name string) string {
	return fmt.Sprintf(`
resource "alicloud_live_live_a_i_subtitle" "other" {
  subtitle_name        = "%s-other"
  src_language         = "en-US"
  position_normalized  = [0.7, 0.8]
  word_per_line        = 10
  font_size_normalized = 0.02
}
`, name)
}

func testAccLiveAISubtitleComplete0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_live_live_a_i_subtitle" "default" {
  subtitle_name           = var.name
  src_language            = "zh-CN"
  dst_language            = "en-US"
  font_color              = "0xFFFFFF"
  font_name               = "AlibabaPuHuiTi-Regular"
  bg_color                = "0xFF0000"
  position_normalized     = [0.32, 0.27]
  show_source_lan         = true
  max_lines               = 2
  word_per_line           = 20
  font_size_normalized    = 0.037
  border_width_normalized = 0.05
  bg_width_normalized     = 0.09
  description             = "live ai subtitle template"
  width                   = "1280"
  height                  = "720"
}
`, name) + testAccLiveAISubtitleOtherTemplate(name)
}

func testAccLiveAISubtitleComplete0Update(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_live_live_a_i_subtitle" "default" {
  subtitle_name           = "%s-update"
  src_language            = "en-US"
  dst_language            = "ru-RU"
  font_color              = "0x000000"
  font_name               = "NotoSansHans-Regular"
  bg_color                = "0x00FF00"
  position_normalized     = [0.4, 0.5]
  show_source_lan         = false
  max_lines               = 3
  word_per_line           = 30
  font_size_normalized    = 0.05
  border_width_normalized = 0.1
  bg_width_normalized     = 0.2
  description             = "live ai subtitle template updated"
  width                   = "1920"
  height                  = "1080"
}
`, name, name) + testAccLiveAISubtitleOtherTemplate(name)
}

func testAccLiveAISubtitleComplete0Minimal(name string) string {
	return fmt.Sprintf(`
resource "alicloud_live_live_a_i_subtitle" "default" {
  subtitle_name        = "%s-minimal"
  src_language         = "zh-CN"
  position_normalized  = [0.32, 0.27]
  word_per_line        = 20
  font_size_normalized = 0.037
}
`, name) + testAccLiveAISubtitleOtherTemplate(name)
}

func testAccLiveAISubtitleComplete0Reset(name string) string {
	return fmt.Sprintf(`
resource "alicloud_live_live_a_i_subtitle" "default" {
  subtitle_name           = "%s-minimal"
  src_language            = "zh-CN"
  dst_language            = "es-ES"
  font_color              = "0x00FFFF"
  font_name               = "KaiTi"
  bg_color                = "0x0000FF"
  position_normalized     = [0.32, 0.27]
  show_source_lan         = true
  max_lines               = 5
  word_per_line           = 20
  font_size_normalized    = 0.037
  border_width_normalized = 0.25
  bg_width_normalized     = 0.3
  description             = "live ai subtitle template b"
  width                   = "854"
  height                  = "480"
}
`, name) + testAccLiveAISubtitleOtherTemplate(name)
}

func testAccLiveAISubtitleComplete0Zero(name string) string {
	return fmt.Sprintf(`
resource "alicloud_live_live_a_i_subtitle" "default" {
  subtitle_name           = "%s-minimal"
  src_language            = "zh-CN"
  position_normalized     = [0.32, 0.27]
  word_per_line           = 20
  font_size_normalized    = 0.037
  border_width_normalized = 0
  bg_width_normalized     = 0
}
`, name) + testAccLiveAISubtitleOtherTemplate(name)
}
