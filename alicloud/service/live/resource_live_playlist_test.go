package live_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

type livePlaylistTestItem struct {
	Name  string
	Type  string
	Value string
}

const livePlaylistTestResourceId = "alicloud_live_playlist.default"

func TestAccAliCloudLivePlaylist_basic0(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
	acctest.PreCheck(t)
	casterID := livePlaylistTestCreateCaster(t)
	media := livePlaylistTestPickVodMedia(t, 2)
	repeatOne := int64(1)

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLivePlaylistDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLivePlaylistConfig(casterID, "", nil, "", livePlaylistTestItem{"item1", "vod", media[0]}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(livePlaylistTestResourceId, "id"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "caster_id", casterID),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "status", "Stopped"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.#", "1"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.0.item_name", "item1"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.0.resource_type", "vod"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.0.resource_value", media[0]),
					resource.TestCheckResourceAttrSet(livePlaylistTestResourceId, "program_items.0.program_item_id"),
					resource.TestCheckResourceAttrSet(livePlaylistTestResourceId, "program_items.0.index"),
				),
			},
			{
				ResourceName:      livePlaylistTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLivePlaylistConfig(casterID, "tf-acc-live-playlist", &repeatOne, "",
					livePlaylistTestItem{"item1", "vod", media[0]},
					livePlaylistTestItem{"item2", "vod", media[1]}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(livePlaylistTestResourceId, plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_name", "tf-acc-live-playlist"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "repeat_number", "1"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "status", "Stopped"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.#", "2"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.0.item_name", "item1"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.1.item_name", "item2"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.1.resource_value", media[1]),
					resource.TestCheckResourceAttrSet(livePlaylistTestResourceId, "program_items.1.program_item_id"),
				),
			},
			{
				ResourceName:      livePlaylistTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLivePlaylistConfig(casterID, "tf-acc-live-playlist", &repeatOne, "Running",
					livePlaylistTestItem{"item1", "vod", media[0]},
					livePlaylistTestItem{"item2", "vod", media[1]}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(livePlaylistTestResourceId, plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "status", "Running"),
				),
			},
			{
				ResourceName:      livePlaylistTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLivePlaylistConfig(casterID, "tf-acc-live-playlist", &repeatOne, "Stopped",
					livePlaylistTestItem{"item1", "vod", media[0]},
					livePlaylistTestItem{"item2", "vod", media[1]}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(livePlaylistTestResourceId, plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "status", "Stopped"),
				),
			},
			{
				ResourceName:      livePlaylistTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLivePlaylistConfig(casterID, "", nil, "",
					livePlaylistTestItem{"item3", "vod", media[1]}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(livePlaylistTestResourceId, plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_name", "tf-acc-live-playlist"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "repeat_number", "1"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "status", "Stopped"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.#", "1"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.0.item_name", "item3"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.0.resource_value", media[1]),
				),
			},
			{
				ResourceName:      livePlaylistTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudLivePlaylist_complete0(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
	acctest.PreCheck(t)
	casterID := livePlaylistTestCreateCaster(t)
	media := livePlaylistTestPickVodMedia(t, 2)
	loopForever := int64(-1)
	repeatTwo := int64(2)
	repeatZero := int64(0)

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLivePlaylistDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLivePlaylistConfig(casterID, "tf-acc-live-playlist-complete", &loopForever, "Running",
					livePlaylistTestItem{"item1", "vod", media[0]},
					livePlaylistTestItem{"item2", "vod", media[1]}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_name", "tf-acc-live-playlist-complete"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "repeat_number", "-1"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "status", "Running"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.#", "2"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.0.item_name", "item1"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.1.item_name", "item2"),
				),
			},
			{
				ResourceName:      livePlaylistTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLivePlaylistConfig(casterID, "tf-acc-live-playlist-updated", &repeatTwo, "",
					livePlaylistTestItem{"item2", "vod", media[1]},
					livePlaylistTestItem{"item1", "vod", media[0]}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(livePlaylistTestResourceId, plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_name", "tf-acc-live-playlist-updated"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "repeat_number", "2"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "status", "Running"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.#", "2"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.0.item_name", "item2"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.1.item_name", "item1"),
				),
			},
			{
				ResourceName:      livePlaylistTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLivePlaylistConfig(casterID, "tf-acc-live-playlist-updated", &repeatZero, "Stopped",
					livePlaylistTestItem{"item2", "vod", media[1]},
					livePlaylistTestItem{"item1", "vod", media[0]}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(livePlaylistTestResourceId, plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "repeat_number", "0"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "status", "Stopped"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.#", "2"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.0.item_name", "item2"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.1.item_name", "item1"),
				),
			},
			{
				ResourceName:      livePlaylistTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudLivePlaylist_runningDestroy0(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
	acctest.PreCheck(t)
	casterID := livePlaylistTestCreateCaster(t)
	media := livePlaylistTestPickVodMedia(t, 1)

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLivePlaylistDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLivePlaylistConfig(casterID, "tf-acc-live-playlist-running", nil, "Running",
					livePlaylistTestItem{"item1", "vod", media[0]}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "status", "Running"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.#", "1"),
				),
			},
			{
				ResourceName:      livePlaylistTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudLivePlaylist_urlItem0(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
	acctest.PreCheck(t)
	casterID := livePlaylistTestCreateCaster(t)

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLivePlaylistDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLivePlaylistConfig(casterID, "tf-acc-live-playlist-url", nil, "Stopped",
					livePlaylistTestItem{"url-item", "url", "https://example.com/demo.mp4"}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.#", "1"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.0.item_name", "url-item"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.0.resource_type", "url"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "program_items.0.resource_value", "https://example.com/demo.mp4"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "status", "Stopped"),
				),
			},
			{
				ResourceName:      livePlaylistTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudLivePlaylist_casterReplace0(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
	acctest.PreCheck(t)
	casterID := livePlaylistTestCreateCaster(t)
	otherCasterID := livePlaylistTestCreateCaster(t)
	media := livePlaylistTestPickVodMedia(t, 1)

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLivePlaylistDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLivePlaylistConfig(casterID, "", nil, "", livePlaylistTestItem{"item1", "vod", media[0]}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(livePlaylistTestResourceId, "id"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "caster_id", casterID),
				),
			},
			{
				ResourceName:      livePlaylistTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLivePlaylistConfig(otherCasterID, "", nil, "", livePlaylistTestItem{"item1", "vod", media[0]}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(livePlaylistTestResourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(livePlaylistTestResourceId, "id"),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "caster_id", otherCasterID),
					resource.TestCheckResourceAttr(livePlaylistTestResourceId, "status", "Stopped"),
				),
			},
			{
				ResourceName:      livePlaylistTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccLivePlaylistConfig(casterID, programName string, repeatNumber *int64, status string, items ...livePlaylistTestItem) string {
	var builder strings.Builder
	builder.WriteString("resource \"alicloud_live_playlist\" \"default\" {\n")
	fmt.Fprintf(&builder, "  caster_id = %q\n", casterID)
	if programName != "" {
		fmt.Fprintf(&builder, "  program_name = %q\n", programName)
	}
	if repeatNumber != nil {
		fmt.Fprintf(&builder, "  repeat_number = %d\n", *repeatNumber)
	}
	if status != "" {
		fmt.Fprintf(&builder, "  status = %q\n", status)
	}
	for _, item := range items {
		fmt.Fprintf(&builder, "  program_items {\n    item_name = %q\n    resource_type = %q\n    resource_value = %q\n  }\n", item.Name, item.Type, item.Value)
	}
	builder.WriteString("}\n")
	return builder.String()
}

func testAccCheckLivePlaylistDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	for address, rs := range s.RootModule().Resources {
		if strings.HasPrefix(address, "data.") || rs.Type != "alicloud_live_playlist" {
			continue
		}
		programID := rs.Primary.ID
		if programID == "" {
			continue
		}
		response, err := client.RpcPost("live", "2016-11-01", "ListPlaylist", nil, map[string]interface{}{
			"RegionId":  client.RegionId,
			"ProgramId": programID,
			"Page":      1,
			"PageSize":  20,
		}, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"PlayListNotFound"}) {
				continue
			}
			return fmt.Errorf("listing playlist %s after destroy: %v", programID, err)
		}
		var list []interface{}
		switch programList := response["ProgramList"].(type) {
		case nil:
		case []interface{}:
			list = programList
		case map[string]interface{}:
			entries, ok := programList["Program"].([]interface{})
			if !ok {
				return fmt.Errorf("listing playlist %s after destroy: unexpected ProgramList.Program type %T", programID, programList["Program"])
			}
			list = entries
		default:
			return fmt.Errorf("listing playlist %s after destroy: unexpected ProgramList type %T", programID, programList)
		}
		for _, item := range list {
			entry, ok := item.(map[string]interface{})
			if !ok {
				return fmt.Errorf("listing playlist %s after destroy: unexpected ProgramList entry type %T", programID, item)
			}
			if fmt.Sprint(entry["ProgramId"]) == programID {
				return fmt.Errorf("playlist %s still exists after destroy", programID)
			}
		}
	}
	return nil
}

// The playlist acceptance tests borrow an existing ApsaraVideo VOD media asset
// (SearchMedia, at least two for basic0/complete0) and, when the account has
// one, an online live domain (DescribeLiveUserDomains) to configure the fixture
// caster. They create a lightweight carousel caster (NormType 3) through
// CreateCaster and SetCasterConfig and delete it on cleanup. A missing VOD media
// asset fails the test as an explicit account precondition.
func livePlaylistTestClient(t *testing.T) *tfclient.AliyunClient {
	t.Helper()
	if acctest.Provider.Meta() == nil {
		region := os.Getenv("ALICLOUD_REGION")
		if region == "" {
			region = "cn-shanghai"
		}
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"region": region})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring the provider for the playlist fixture: %v", diagnostics)
		}
	}
	return acctest.Provider.Meta().(*tfclient.AliyunClient)
}

func livePlaylistTestCreateCaster(t *testing.T) string {
	t.Helper()
	client := livePlaylistTestClient(t)
	name := fmt.Sprintf("tf-acc-live-playlist-caster-%d", time.Now().UnixNano())
	response, err := client.RpcPost("live", "2016-11-01", "CreateCaster", nil, map[string]interface{}{
		"RegionId":    client.RegionId,
		"CasterName":  name,
		"NormType":    3,
		"ChargeType":  "PostPaid",
		"ClientToken": name,
	}, false)
	if err != nil {
		t.Fatalf("creating the playlist caster: %v", err)
	}
	casterID, _ := response["CasterId"].(string)
	if casterID == "" {
		t.Fatalf("CreateCaster returned no CasterId: %v", response)
	}
	t.Cleanup(func() {
		livePlaylistTestDeleteCaster(t, client, casterID)
	})

	configRequest := map[string]interface{}{
		"CasterId":        casterID,
		"RegionId":        client.RegionId,
		"CasterName":      name,
		"ProgramEffect":   1,
		"ChannelEnable":   0,
		"TranscodeConfig": `{"casterTemplate":"lp_noTranscode"}`,
	}
	if domain := livePlaylistTestPickDomain(t, client); domain != "" {
		configRequest["DomainName"] = domain
	}
	if _, err := client.RpcPost("live", "2016-11-01", "SetCasterConfig", nil, configRequest, false); err != nil {
		t.Fatalf("configuring the playlist caster %s: %v", casterID, err)
	}
	return casterID
}

func livePlaylistTestDeleteCaster(t *testing.T, client *tfclient.AliyunClient, casterID string) {
	_, err := client.RpcPost("live", "2016-11-01", "DeleteCaster", nil, map[string]interface{}{
		"RegionId": client.RegionId,
		"CasterId": casterID,
	}, false)
	if err != nil && !errs.IsExpectedErrors(err, []string{"InvalidCaster.NotFound"}) {
		t.Errorf("deleting the playlist caster %s: %v", casterID, err)
	}
	for attempt := 0; attempt < 10; attempt++ {
		_, err := client.RpcPost("live", "2016-11-01", "DescribeCasterConfig", nil, map[string]interface{}{
			"RegionId": client.RegionId,
			"CasterId": casterID,
		}, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidCaster.NotFound"}) {
				return
			}
			t.Errorf("checking the playlist caster %s after delete: %v", casterID, err)
			return
		}
		time.Sleep(3 * time.Second)
	}
	t.Errorf("the playlist caster %s is still visible after DeleteCaster", casterID)
}

func livePlaylistTestPickDomain(t *testing.T, client *tfclient.AliyunClient) string {
	t.Helper()
	for page := 1; page <= 20; page++ {
		response, err := client.RpcPost("live", "2016-11-01", "DescribeLiveUserDomains", nil, map[string]interface{}{
			"PageNumber": page,
			"PageSize":   50,
		}, false)
		if err != nil {
			t.Fatalf("listing live domains of the test account (page %d): %v", page, err)
		}
		domains, ok := response["Domains"].(map[string]interface{})
		if !ok {
			break
		}
		list, ok := domains["PageData"].([]interface{})
		if !ok || len(list) == 0 {
			break
		}
		for _, item := range list {
			domain, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if status, _ := domain["LiveDomainStatus"].(string); status != "online" {
				continue
			}
			if name, _ := domain["DomainName"].(string); name != "" {
				return name
			}
		}
	}
	t.Logf("the test account has no online live domain; creating the playlist caster without a streaming domain")
	return ""
}

func livePlaylistTestPickVodMedia(t *testing.T, count int) []string {
	t.Helper()
	client := livePlaylistTestClient(t)
	response, err := client.RpcPost("vod", "2017-03-21", "SearchMedia", nil, map[string]interface{}{
		"PageSize": count,
	}, false)
	if err != nil {
		t.Fatalf("listing VOD media of the test account: %v", err)
	}
	media := make([]string, 0, count)
	if list, ok := response["MediaList"].([]interface{}); ok {
		for _, item := range list {
			entry, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if id, _ := entry["MediaId"].(string); id != "" {
				media = append(media, id)
			}
			if len(media) == count {
				break
			}
		}
	}
	if len(media) < count {
		t.Fatalf("the test account has %d VOD media assets, need %d for the playlist test", len(media), count)
	}
	return media
}
