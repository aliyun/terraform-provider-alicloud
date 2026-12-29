package pai_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/pai"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudPaiService_basic7678_modified(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_pai_service.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudPaiServiceMap7678_modified)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return pai.NewPaiServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePaiService")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacc7678%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudPaiServiceBasicDependence7678_modified)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					//"labels": map[string]interface{}{
					//	"\"0\"": "{\\\"LabelKey\\\":\\\"testkey\\\",\\\"LabelValue\\\":\\\"testvalue\\\"}",
					//},
					"develop":        "false",
					"service_config": "{\\\"metadata\\\":{\\\"cpu\\\":1,\\\"gpu\\\":0,\\\"instance\\\":1,\\\"memory\\\":2000,\\\"name\\\":\\\"${var.name}\\\",\\\"rpc\\\":{\\\"keepalive\\\":70000},\\\"workspace_id\\\":\\\"${alicloud_pai_workspace_workspace.default.id}\\\"},\\\"workspace_id\\\":\\\"${alicloud_pai_workspace_workspace.default.id}\\\",\\\"model_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_entry\\\":\\\"libecho.so\\\",\\\"processor_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_type\\\":\\\"cpp\\\"}",
					"workspace_id":   "${alicloud_pai_workspace_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"develop":        "false",
						"service_config": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_config": "{\\\"metadata\\\":{\\\"cpu\\\":1,\\\"gpu\\\":0,\\\"instance\\\":1,\\\"memory\\\":2000,\\\"name\\\":\\\"${var.name}\\\",\\\"rpc\\\":{\\\"keepalive\\\":70000},\\\"workspace_id\\\":\\\"${alicloud_pai_workspace_workspace.update.id}\\\"},\\\"workspace_id\\\":\\\"${alicloud_pai_workspace_workspace.update.id}\\\",\\\"model_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_entry\\\":\\\"libecho.so\\\",\\\"processor_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_type\\\":\\\"cpp\\\"}",
					"workspace_id":   "${alicloud_pai_workspace_workspace.update.id}",
					//"labels": map[string]interface{}{
					//	"\"0\"": "{\\\"LabelKey\\\":\\\"testkeyupdate\\\",\\\"LabelValue\\\":\\\"testvalueupdate\\\"}",
					//	"\"1\"": "{\\\"LabelKey\\\":\\\"testkeyupdate1\\\",\\\"LabelValue\\\":\\\"testvalueupdate1\\\"}",
					//},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_config": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_config": "{\\\"metadata\\\":{\\\"cpu\\\":1,\\\"gpu\\\":0,\\\"instance\\\":1,\\\"memory\\\":2000,\\\"name\\\":\\\"${var.name}\\\",\\\"rpc\\\":{\\\"keepalive\\\":70000},\\\"workspace_id\\\":\\\"${alicloud_pai_workspace_workspace.update.id}\\\"},\\\"workspace_id\\\":\\\"${alicloud_pai_workspace_workspace.update.id}\\\",\\\"model_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_entry\\\":\\\"libecho.so\\\",\\\"processor_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_type\\\":\\\"cpp\\\"}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"develop"},
			},
		},
	})
}

var AlicloudPaiServiceMap7678_modified = map[string]string{
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
	"service_uid": acctest.CHECKSET,
}

func AlicloudPaiServiceBasicDependence7678_modified(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%[1]s"
}

variable "space_name" {
  default = "%[1]s"
}

variable "space_name_update" {
  default = "%[1]s_update"
}

provider "alicloud" {
  region = "cn-hangzhou"
}


resource "alicloud_pai_workspace_workspace" "default" {
  description    = var.space_name
  workspace_name = var.space_name
  display_name   = var.space_name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_workspace" "update" {
  description    = var.space_name_update
  workspace_name = var.space_name_update
  display_name   = var.space_name_update
  env_types      = ["prod"]
}


`, name)
}

// Case Service 3213
func TestAccAliCloudPaiService_basic3213(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_pai_service.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudPaiServiceMap3213)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return pai.NewPaiServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePaiService")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testacc%spaiservice%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudPaiServiceBasicDependence3213)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"develop":        "false",
					"service_config": fmt.Sprintf("{\\\"metadata\\\":{\\\"cpu\\\":1,\\\"gpu\\\":0,\\\"instance\\\":1,\\\"memory\\\":2000,\\\"name\\\":\\\"tftestacc234%d\\\",\\\"rpc\\\":{\\\"keepalive\\\":70000}},\\\"model_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_entry\\\":\\\"libecho.so\\\",\\\"processor_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_type\\\":\\\"cpp\\\"}", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"develop":        "false",
						"service_config": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Running",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Stopped",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Stopped",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"develop"},
			},
		},
	})
}

var AlicloudPaiServiceMap3213 = map[string]string{
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
	"service_uid": acctest.CHECKSET,
}

func AlicloudPaiServiceBasicDependence3213(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

func TestAccAliCloudPaiService_explicitLabels(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_pai_service.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudPaiServiceMap7678_modified)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return pai.NewPaiServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePaiService")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacclabels%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudPaiServiceBasicDependence7678_modified)
	serviceConfigWithLabels := "{\\\"metadata\\\":{\\\"cpu\\\":1,\\\"gpu\\\":0,\\\"instance\\\":1,\\\"memory\\\":2000,\\\"name\\\":\\\"${var.name}\\\",\\\"rpc\\\":{\\\"keepalive\\\":70000},\\\"workspace_id\\\":\\\"${alicloud_pai_workspace_workspace.default.id}\\\"},\\\"workspace_id\\\":\\\"${alicloud_pai_workspace_workspace.default.id}\\\",\\\"labels\\\":{\\\"env\\\":\\\"prod\\\"},\\\"model_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_entry\\\":\\\"libecho.so\\\",\\\"processor_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_type\\\":\\\"cpp\\\"}"
	serviceConfigWithoutLabels := "{\\\"metadata\\\":{\\\"cpu\\\":1,\\\"gpu\\\":0,\\\"instance\\\":1,\\\"memory\\\":2000,\\\"name\\\":\\\"${var.name}\\\",\\\"rpc\\\":{\\\"keepalive\\\":70000},\\\"workspace_id\\\":\\\"${alicloud_pai_workspace_workspace.default.id}\\\"},\\\"workspace_id\\\":\\\"${alicloud_pai_workspace_workspace.default.id}\\\",\\\"model_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_entry\\\":\\\"libecho.so\\\",\\\"processor_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_type\\\":\\\"cpp\\\"}"
	serviceConfigWithLabelsProd2 := "{\\\"metadata\\\":{\\\"cpu\\\":1,\\\"gpu\\\":0,\\\"instance\\\":1,\\\"memory\\\":2000,\\\"name\\\":\\\"${var.name}\\\",\\\"rpc\\\":{\\\"keepalive\\\":70000},\\\"workspace_id\\\":\\\"${alicloud_pai_workspace_workspace.default.id}\\\"},\\\"workspace_id\\\":\\\"${alicloud_pai_workspace_workspace.default.id}\\\",\\\"labels\\\":{\\\"env\\\":\\\"prod2\\\"},\\\"model_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_entry\\\":\\\"libecho.so\\\",\\\"processor_path\\\":\\\"http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz\\\",\\\"processor_type\\\":\\\"cpp\\\"}"
	explicitLabelsPattern := regexp.MustCompile(`"labels"\s*:\s*\{\s*"env"\s*:\s*"prod"\s*\}`)
	explicitLabelsPatternProd2 := regexp.MustCompile(`"labels"\s*:\s*\{\s*"env"\s*:\s*"prod2"\s*\}`)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"develop":        "false",
					"service_config": serviceConfigWithLabels,
					"tags": map[string]string{
						"env": "prod",
					},
					"workspace_id": "${alicloud_pai_workspace_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"develop":                      "false",
						"service_config":               acctest.CHECKSET,
						"service_config_labels_origin": "configured",
						"tags.%":                       "1",
						"tags.env":                     "prod",
					}),
					resource.TestMatchResourceAttr(resourceId, "service_config", explicitLabelsPattern),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"develop"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_config": serviceConfigWithLabelsProd2,
					"tags": map[string]string{
						"env": "prod2",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":                       "1",
						"tags.env":                     "prod2",
						"service_config_labels_origin": "configured",
					}),
					resource.TestMatchResourceAttr(resourceId, "service_config", explicitLabelsPatternProd2),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_config": serviceConfigWithoutLabels,
					"tags": map[string]string{
						"env": "prod2",
					},
				}),
				Check: testAccCheck(map[string]string{
					"tags.%":                       "1",
					"tags.env":                     "prod2",
					"service_config_labels_origin": "derived",
				}),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_config": serviceConfigWithoutLabels,
					"tags":           acctest.REMOVEKEY,
				}),
				Check: testAccCheck(map[string]string{
					"tags.%":                       "0",
					"tags.env":                     acctest.REMOVEKEY,
					"service_config_labels_origin": "derived",
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"develop"},
			},
		},
	})
}

func TestUnitPaiServiceConfigDiffSuppressTagDerivedLabels(t *testing.T) {
	r := acctest.Provider.ResourcesMap["alicloud_pai_service"]
	if r == nil {
		t.Fatal("alicloud_pai_service resource is not registered")
	}
	tags := map[string]interface{}{"Created": "TF", "For": "Test"}
	updatedTags := map[string]interface{}{"Created": "TF-update", "For": "Test-update"}
	cases := []struct {
		name                    string
		oldConfig               string
		newConfig               string
		oldTags                 map[string]interface{}
		newTags                 map[string]interface{}
		oldOrigin               string
		expectServiceConfigDiff bool
		expectOriginDiff        string
		expectTagDiffs          map[string][2]string
	}{
		{
			name:                    "derived state ignores tag labels missing from config",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"Created":"TF","For":"Test"}}`,
			newConfig:               `{"metadata":{"cpu":1}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "derived",
			expectServiceConfigDiff: false,
		},
		{
			name:                    "derived state ignores tag labels alongside ignored system labels",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"Created":"TF","For":"Test","aliyun.system":"x"}}`,
			newConfig:               `{"metadata":{"cpu":1}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "derived",
			expectServiceConfigDiff: false,
		},
		{
			name:                    "derived state matches old state tags when tags change",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"Created":"TF","For":"Test"}}`,
			newConfig:               `{"metadata":{"cpu":1}}`,
			oldTags:                 tags,
			newTags:                 updatedTags,
			oldOrigin:               "derived",
			expectServiceConfigDiff: false,
			expectTagDiffs: map[string][2]string{
				"tags.Created": {"TF", "TF-update"},
				"tags.For":     {"Test", "Test-update"},
			},
		},
		{
			name:                    "derived state keeps real service config change",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"Created":"TF","For":"Test"}}`,
			newConfig:               `{"metadata":{"cpu":2}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "derived",
			expectServiceConfigDiff: true,
		},
		{
			name:                    "derived state keeps nested metadata labels difference",
			oldConfig:               `{"metadata":{"labels":{"k":"v"}},"labels":{"Created":"TF","For":"Test"}}`,
			newConfig:               `{"metadata":{"labels":{"k":"other"}}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "derived",
			expectServiceConfigDiff: true,
		},
		{
			name:                    "derived state suppresses ignored system labels without tags",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"aliyun.system":"x"}}`,
			newConfig:               `{"metadata":{"cpu":1}}`,
			oldOrigin:               "derived",
			expectServiceConfigDiff: false,
		},
		{
			name:                    "configured state keeps removal of explicit labels equal to tags",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"Created":"TF","For":"Test"}}`,
			newConfig:               `{"metadata":{"cpu":1}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "configured",
			expectServiceConfigDiff: true,
		},
		{
			name:                    "unknown legacy state keeps removal of labels equal to tags",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"Created":"TF","For":"Test"}}`,
			newConfig:               `{"metadata":{"cpu":1}}`,
			oldTags:                 tags,
			newTags:                 tags,
			expectServiceConfigDiff: true,
		},
		{
			name:                    "configured state keeps removal of reserved prefix labels without tags",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"aliyun.system":"x"}}`,
			newConfig:               `{"metadata":{"cpu":1}}`,
			oldOrigin:               "configured",
			expectServiceConfigDiff: true,
		},
		{
			name:                    "configured state keeps removal of non tag labels",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"env":"prod"}}`,
			newConfig:               `{"metadata":{"cpu":1}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "configured",
			expectServiceConfigDiff: true,
		},
		{
			name:                    "keeps explicit labels added to config",
			oldConfig:               `{"metadata":{"cpu":1}}`,
			newConfig:               `{"metadata":{"cpu":1},"labels":{"env":"prod"}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "derived",
			expectServiceConfigDiff: true,
		},
		{
			name:                    "keeps explicitly configured labels matching tags added to config",
			oldConfig:               `{"metadata":{"cpu":1}}`,
			newConfig:               `{"metadata":{"cpu":1},"labels":{"Created":"TF","For":"Test"}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "derived",
			expectServiceConfigDiff: true,
		},
		{
			name:                    "derived state records explicit declaration of mirrored labels in origin",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"Created":"TF","For":"Test"}}`,
			newConfig:               `{"metadata":{"cpu":1},"labels":{"Created":"TF","For":"Test"}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "derived",
			expectServiceConfigDiff: false,
			expectOriginDiff:        "configured",
		},
		{
			name:                    "configured state keeps changed explicit label value",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"env":"prod"}}`,
			newConfig:               `{"metadata":{"cpu":1},"labels":{"env":"staging"}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "configured",
			expectServiceConfigDiff: true,
		},
		{
			name:                    "configured state keeps explicit label value type change",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"k":1}}`,
			newConfig:               `{"metadata":{"cpu":1},"labels":{"k":"1"}}`,
			oldTags:                 map[string]interface{}{"k": "1"},
			newTags:                 map[string]interface{}{"k": "1"},
			oldOrigin:               "configured",
			expectServiceConfigDiff: true,
		},
		{
			name:                    "configured state keeps explicit labels and tags steady",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"Created":"TF","For":"Test"}}`,
			newConfig:               `{"metadata":{"cpu":1},"labels":{"Created":"TF","For":"Test"}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "configured",
			expectServiceConfigDiff: false,
		},
		{
			name:                    "configured state keeps explicit labels when tags change",
			oldConfig:               `{"metadata":{"cpu":1},"labels":{"env":"prod"}}`,
			newConfig:               `{"metadata":{"cpu":1},"labels":{"env":"prod"}}`,
			oldTags:                 tags,
			newTags:                 updatedTags,
			oldOrigin:               "configured",
			expectServiceConfigDiff: false,
			expectTagDiffs: map[string][2]string{
				"tags.Created": {"TF", "TF-update"},
				"tags.For":     {"Test", "Test-update"},
			},
		},
		{
			name:                    "derived state keeps diff when old labels is null",
			oldConfig:               `{"metadata":{"cpu":1},"labels":null}`,
			newConfig:               `{"metadata":{"cpu":1}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "derived",
			expectServiceConfigDiff: true,
		},
		{
			name:                    "keeps diff for invalid old json",
			oldConfig:               `not-json`,
			newConfig:               `{"metadata":{"cpu":1}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "derived",
			expectServiceConfigDiff: true,
		},
		{
			name:                    "derived state keeps service config change without labels",
			oldConfig:               `{"metadata":{"cpu":1}}`,
			newConfig:               `{"metadata":{"cpu":2}}`,
			oldTags:                 tags,
			newTags:                 tags,
			oldOrigin:               "derived",
			expectServiceConfigDiff: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			oldData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"service_config": tc.oldConfig,
			})
			if tc.oldTags != nil {
				if err := oldData.Set("tags", tc.oldTags); err != nil {
					t.Fatal(err)
				}
			}
			if tc.oldOrigin != "" {
				if err := oldData.Set("service_config_labels_origin", tc.oldOrigin); err != nil {
					t.Fatal(err)
				}
			}
			oldData.SetId("test-pai-service")
			state := oldData.State()

			config := map[string]interface{}{"service_config": tc.newConfig}
			if tc.newTags != nil {
				config["tags"] = tc.newTags
			}
			diff, err := r.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			var attributes map[string]*sdktf.ResourceAttrDiff
			if diff != nil {
				attributes = diff.Attributes
			}
			hasServiceConfigDiff := attributes["service_config"] != nil
			if hasServiceConfigDiff != tc.expectServiceConfigDiff {
				t.Fatalf("service_config diff = %v, want %v (attributes: %#v)", hasServiceConfigDiff, tc.expectServiceConfigDiff, attributes)
			}
			if tc.expectOriginDiff != "" {
				originAttr := attributes["service_config_labels_origin"]
				if originAttr == nil || originAttr.New != tc.expectOriginDiff {
					t.Fatalf("service_config_labels_origin diff = %#v, want new %q (attributes: %#v)", originAttr, tc.expectOriginDiff, attributes)
				}
			}
			for key, expected := range tc.expectTagDiffs {
				attr := attributes[key]
				if attr == nil {
					t.Fatalf("expected tag diff %s, attributes: %#v", key, attributes)
				}
				if attr.Old != expected[0] || attr.New != expected[1] {
					t.Fatalf("tag diff %s old/new = %q/%q, want %q/%q", key, attr.Old, attr.New, expected[0], expected[1])
				}
			}
		})
	}
}
