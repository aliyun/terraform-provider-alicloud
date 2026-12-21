package threatdetection_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var playbookRegions = []tfconfig.Region{tfconfig.Shanghai}

func TestAccAliCloudThreatDetectionPlaybook_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_playbook.default"
	acctest.CheckoutSupportedRegions(t, true, playbookRegions)
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_test_threat_detection_playbook_%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionPlaybookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionPlaybookMinimal(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					testAccCheckThreatDetectionPlaybookParamType(&v, "custom"),
					resource.TestCheckResourceAttr(resourceId, "playbook_name", name),
					resource.TestCheckResourceAttr(resourceId, "playbook_param_type", "custom"),
					resource.TestCheckResourceAttr(resourceId, "playbook_status", "0"),
					resource.TestCheckResourceAttrSet(resourceId, "playbook_type"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybookBasic0(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "playbook_name", name+"_update"),
					resource.TestCheckResourceAttr(resourceId, "playbook_description", "tf test description"),
					resource.TestCheckResourceAttr(resourceId, "playbook_param_type", "template-ip"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Dropping the optional arguments keeps the last applied values
				// because they are Optional+Computed; no update request is sent.
				Config: testAccAliCloudThreatDetectionPlaybookMinimal(name + "_update"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "playbook_name", name+"_update"),
					resource.TestCheckResourceAttr(resourceId, "playbook_description", "tf test description"),
					resource.TestCheckResourceAttr(resourceId, "playbook_param_type", "template-ip"),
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

func TestAccAliCloudThreatDetectionPlaybook_complete0(t *testing.T) {
	var v map[string]interface{}
	var importAttributes map[string]string
	resourceId := "alicloud_threat_detection_playbook.default"
	acctest.CheckoutSupportedRegions(t, true, playbookRegions)
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_test_threat_detection_playbook_complete_%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionPlaybookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionPlaybookComplete0(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					testAccCheckThreatDetectionPlaybookConfigReadBack(&v,
						map[string]string{"appName": "[a-zA-Z0-9_-]{2,128}", "count": "^[0-9]+$"},
						map[string]map[string]string{
							"ip":    {"FieldType": "String", "FieldDescription": "Single IP", "DefaultValue": "1.1.1.1", "FieldExample": "2.2.2.2"},
							"score": {"FieldType": "Integer", "FieldDescription": "Score", "DefaultValue": "1", "FieldExample": "2"},
						}),
					resource.TestCheckResourceAttr(resourceId, "playbook_name", name),
					resource.TestCheckResourceAttr(resourceId, "playbook_description", "tf complete description"),
					resource.TestCheckResourceAttr(resourceId, "playbook_param_type", "custom"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_name", "appName"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_type", "String"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.required", "true"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_check_regex", "[a-zA-Z0-9_-]{2,128}"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_name", "count"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.arrayed", "true"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_class", "custom"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_check_regex", "^[0-9]+$"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.field_name", "ip"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.field_type", "String"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.default_value", "1.1.1.1"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.field_name", "score"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.field_type", "Integer"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.default_value", "1"),
					resource.TestCheckResourceAttr(resourceId, "playbook_status", "0"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"playbook_input_configs.0.field_path", "playbook_input_configs.1.field_path"},
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybookComplete0Update(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					testAccCheckThreatDetectionPlaybookConfigReadBack(&v,
						map[string]string{"appName": "^[a-zA-Z0-9_-]{2,128}$", "count": "^[0-9]{1,3}$"},
						map[string]map[string]string{
							"ip":    {"FieldType": "String", "FieldDescription": "Single IP updated", "DefaultValue": "3.3.3.3", "FieldExample": "4.4.4.4"},
							"score": {"FieldType": "Integer", "FieldDescription": "Score updated", "DefaultValue": "3", "FieldExample": "4"},
						}),
					resource.TestCheckResourceAttr(resourceId, "playbook_name", name+"_update"),
					resource.TestCheckResourceAttr(resourceId, "playbook_description", "tf complete description updated"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_name", "appName"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_description", "application name"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_check_regex", "^[a-zA-Z0-9_-]{2,128}$"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_name", "count"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_class", "custom"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_check_regex", "^[0-9]{1,3}$"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.field_name", "score"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.default_value", "3"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.field_name", "ip"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.default_value", "3.3.3.3"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"playbook_input_configs.0.field_path", "playbook_input_configs.1.field_path"},
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybookComplete0Published(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					testAccCheckThreatDetectionPlaybookConfigReadBack(&v,
						map[string]string{"appName": "^[a-zA-Z0-9_-]{2,128}$", "count": "^[0-9]{1,3}$"},
						map[string]map[string]string{
							"ip":    {"FieldType": "String", "FieldDescription": "Single IP updated", "DefaultValue": "3.3.3.3", "FieldExample": "4.4.4.4"},
							"score": {"FieldType": "Integer", "FieldDescription": "Score updated", "DefaultValue": "3", "FieldExample": "4"},
						}),
					resource.TestCheckResourceAttr(resourceId, "playbook_status", "1"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_check_regex", "^[a-zA-Z0-9_-]{2,128}$"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_class", "custom"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_check_regex", "^[0-9]{1,3}$"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.field_name", "score"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.default_value", "3"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.field_name", "ip"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.default_value", "3.3.3.3"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"playbook_input_configs.0.field_path", "playbook_input_configs.1.field_path"},
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybookComplete0Published(name, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "playbook_status", "1"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.field_name", "ip"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.field_name", "score"),
					resource.TestCheckResourceAttrSet(resourceId, "playbook_version"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
					testAccCaptureThreatDetectionPlaybookImportAttributes(resourceId, &importAttributes),
				),
			},
			{
				ResourceName:     resourceId,
				ImportState:      true,
				ImportStateCheck: testAccCheckThreatDetectionPlaybookReorderedImport(&importAttributes),
			},
		},
	})
}

func TestAccAliCloudThreatDetectionPlaybookCreatePublished0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_playbook.default"
	acctest.CheckoutSupportedRegions(t, true, playbookRegions)
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_test_threat_detection_playbook_create_published_%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionPlaybookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionPlaybookComplete0Published(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					testAccCheckThreatDetectionPlaybookConfigReadBack(&v,
						map[string]string{"appName": "^[a-zA-Z0-9_-]{2,128}$", "count": "^[0-9]{1,3}$"},
						map[string]map[string]string{
							"ip":    {"FieldType": "String", "FieldDescription": "Single IP updated", "DefaultValue": "3.3.3.3", "FieldExample": "4.4.4.4"},
							"score": {"FieldType": "Integer", "FieldDescription": "Score updated", "DefaultValue": "3", "FieldExample": "4"},
						}),
					resource.TestCheckResourceAttr(resourceId, "playbook_status", "1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"playbook_input_configs.0.field_path", "playbook_input_configs.1.field_path"},
			},
		},
	})
}

func TestAccAliCloudThreatDetectionPlaybookUpdate0(t *testing.T) {
	var v map[string]interface{}
	var importAttributes map[string]string
	resourceId := "alicloud_threat_detection_playbook.default"
	acctest.CheckoutSupportedRegions(t, true, playbookRegions)
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_test_threat_detection_playbook_update_%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionPlaybookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionPlaybookUpdate0Config(name, "initial"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					testAccCheckThreatDetectionPlaybookConfigReadBack(&v,
						map[string]string{"appName": "[a-zA-Z0-9_-]{2,128}", "count": "^[0-9]+$"},
						map[string]map[string]string{
							"ip":    {"FieldType": "String", "FieldDescription": "Single IP", "DefaultValue": "1.1.1.1", "FieldExample": "2.2.2.2"},
							"score": {"FieldType": "Integer", "FieldDescription": "Score", "DefaultValue": "1", "FieldExample": "2"},
						}),
					resource.TestCheckResourceAttr(resourceId, "playbook_description", "initial description"),
					resource.TestCheckResourceAttr(resourceId, "playbook_task_flow", testAccThreatDetectionPlaybookTaskFlow("initial")),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_name", "appName"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_type", "String"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.required", "true"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.arrayed", "false"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_class", "normal"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_name", "count"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_type", "Integer"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.required", "false"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.arrayed", "true"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_class", "custom"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.field_name", "ip"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.field_type", "String"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.field_name", "score"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.field_type", "Integer"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"playbook_input_configs.0.field_path", "playbook_input_configs.1.field_path"},
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybookUpdate0Config(name, "initial_reordered"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "playbook_status", "0"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.field_name", "score"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.field_name", "ip"),
					testAccCaptureThreatDetectionPlaybookImportAttributes(resourceId, &importAttributes),
				),
			},
			{
				ResourceName:     resourceId,
				ImportState:      true,
				ImportStateCheck: testAccCheckThreatDetectionPlaybookReorderedImport(&importAttributes),
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybookUpdate0Config(name, "updated"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					testAccCheckThreatDetectionPlaybookConfigReadBack(&v,
						map[string]string{"appNameUpdated": "^[a-zA-Z0-9_-]{2,128}$", "countUpdated": "^[0-9]{1,3}$"},
						map[string]map[string]string{
							"ip":           {"FieldType": "String", "FieldDescription": "Single IP updated", "DefaultValue": "3.3.3.3", "FieldExample": "4.4.4.4"},
							"scoreUpdated": {"FieldType": "Long", "FieldDescription": "Score updated", "DefaultValue": "3", "FieldExample": "4"},
						}),
					resource.TestCheckResourceAttr(resourceId, "playbook_name", name+"_update"),
					resource.TestCheckResourceAttr(resourceId, "playbook_description", "updated description"),
					resource.TestCheckResourceAttr(resourceId, "playbook_task_flow", testAccThreatDetectionPlaybookTaskFlow("updated")),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_name", "appNameUpdated"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_type", "String"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.required", "false"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.arrayed", "true"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_class", "custom"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_name", "countUpdated"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_type", "Double"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.required", "true"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.arrayed", "false"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.1.field_class", "normal"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.field_name", "scoreUpdated"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.0.field_type", "Long"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.field_name", "ip"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.1.field_type", "String"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"playbook_input_configs.0.field_path", "playbook_input_configs.1.field_path"},
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybookUpdate0Config(name, "default_class"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_class", "normal"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.default_value", "test2"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_path", "xx.appName.updated"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"playbook_input_configs.0.field_path", "playbook_input_configs.1.field_path"},
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybookUpdate0Config(name, "cleared"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					testAccCheckThreatDetectionPlaybookConfigReadBack(&v, map[string]string{}, map[string]map[string]string{}),
					resource.TestCheckResourceAttr(resourceId, "playbook_description", "updated description"),
					resource.TestCheckResourceAttr(resourceId, "playbook_task_flow", testAccThreatDetectionPlaybookTaskFlow("updated")),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.#", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybookUpdate0Config(name, "published"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					testAccCheckThreatDetectionPlaybookConfigReadBack(&v,
						map[string]string{"appNameUpdated": "^[a-zA-Z0-9_-]{2,128}$", "countUpdated": "^[0-9]{1,3}$"},
						map[string]map[string]string{
							"ip":           {"FieldType": "String", "FieldDescription": "Single IP updated", "DefaultValue": "3.3.3.3", "FieldExample": "4.4.4.4"},
							"scoreUpdated": {"FieldType": "Long", "FieldDescription": "Score updated", "DefaultValue": "3", "FieldExample": "4"},
						}),
					resource.TestCheckResourceAttr(resourceId, "playbook_status", "1"),
					resource.TestCheckResourceAttr(resourceId, "playbook_task_flow", testAccThreatDetectionPlaybookTaskFlowPretty("updated")),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "playbook_output_configs.#", "2"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"playbook_input_configs.0.field_path", "playbook_input_configs.1.field_path"},
			},
		},
	})
}

func TestAccAliCloudThreatDetectionPlaybookTaskFlowLargeNumber0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_playbook.default"
	acctest.CheckoutSupportedRegions(t, true, playbookRegions)
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_test_threat_detection_playbook_large_number_%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionPlaybookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionPlaybookTaskFlowNumber(name, "9007199254740993"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					testAccCheckThreatDetectionPlaybookTaskFlowLargeNumber(&v, "9007199254740993"),
					resource.TestCheckResourceAttr(resourceId, "playbook_task_flow", `[{"n":9007199254740993}]`),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybookTaskFlowNumber(name, "9007199254740992"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					testAccCheckThreatDetectionPlaybookTaskFlowLargeNumber(&v, "9007199254740992"),
					resource.TestCheckResourceAttr(resourceId, "playbook_task_flow", `[{"n":9007199254740992}]`),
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

func TestAccAliCloudThreatDetectionPlaybookImportPresetRejected0(t *testing.T) {
	dataSourceId := "data.alicloud_threat_detection_playbooks.preset"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionPlaybookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionPlaybookPresetDataSource(),
				Check: resource.TestCheckResourceAttrWith(dataSourceId, "playbooks.#", func(value string) error {
					if value == "" || value == "0" {
						return fmt.Errorf("no preset playbook is available for the import rejection regression")
					}
					return nil
				}),
			},
			{
				Config:      testAccAliCloudThreatDetectionPlaybookPresetImport(),
				ExpectError: regexp.MustCompile(`only user playbooks can be imported and managed; playbook_type is "preset"`),
			},
		},
	})
}

func TestAccAliCloudThreatDetectionPlaybookInputConfigs0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_playbook.default"
	acctest.CheckoutSupportedRegions(t, true, playbookRegions)
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_test_threat_detection_playbook_cfg_%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionPlaybookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionPlaybookInputConfigs0(name, "1", "first"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					testAccCheckThreatDetectionPlaybookInputRuntimeDefaults(&v),
					resource.TestCheckResourceAttrSet(resourceId, "playbook_task_flow"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_name", "appName"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.default_value", "1"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.required", "false"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.arrayed", "false"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_description", "first"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_class", "normal"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"playbook_input_configs.0.field_path"},
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybookInputConfigs0(name, "2", "second"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					resource.TestCheckResourceAttrSet(resourceId, "playbook_task_flow"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.default_value", "2"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.required", "false"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.arrayed", "false"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_description", "second"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"playbook_input_configs.0.field_path"},
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybookInputConfigs0WithoutFieldPath(name, "2", "second"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionPlaybookExists(resourceId, &v),
					resource.TestCheckNoResourceAttr(resourceId, "playbook_input_configs.0.field_path"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.required", "false"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.arrayed", "false"),
					resource.TestCheckResourceAttr(resourceId, "playbook_input_configs.0.field_class", "normal"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"playbook_input_configs.0.field_path"},
			},
		},
	})
}

func testAccCaptureThreatDetectionPlaybookImportAttributes(resourceId string, target *map[string]string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		item, ok := state.RootModule().Resources[resourceId]
		if !ok || item.Primary == nil {
			return fmt.Errorf("resource %s was not found before import", resourceId)
		}
		attributes := make(map[string]string, len(item.Primary.Attributes))
		for key, value := range item.Primary.Attributes {
			attributes[key] = value
		}
		*target = attributes
		return nil
	}
}

func testAccCheckThreatDetectionPlaybookReorderedImport(expected *map[string]string) func([]*terraform.InstanceState) error {
	return func(imported []*terraform.InstanceState) error {
		if expected == nil || *expected == nil {
			return fmt.Errorf("no pre-import attributes were captured")
		}
		if len(imported) != 1 || imported[0] == nil {
			return fmt.Errorf("expected one imported playbook, got %d", len(imported))
		}
		expectedScalars, expectedLists := testAccPlaybookCanonicalImportAttributes(*expected)
		actualScalars, actualLists := testAccPlaybookCanonicalImportAttributes(imported[0].Attributes)
		if !reflect.DeepEqual(expectedScalars, actualScalars) || !reflect.DeepEqual(expectedLists, actualLists) {
			return fmt.Errorf("imported playbook differs after ignoring list order and the documented field_path read limitation")
		}
		return nil
	}
}

func testAccPlaybookCanonicalImportAttributes(attributes map[string]string) (map[string]string, map[string][]string) {
	scalars := make(map[string]string)
	lists := make(map[string]map[string]map[string]string)
	for key, value := range attributes {
		parts := strings.Split(key, ".")
		if len(parts) == 3 && (parts[0] == "playbook_input_configs" || parts[0] == "playbook_output_configs") {
			if parts[0] == "playbook_input_configs" && parts[2] == "field_path" {
				continue
			}
			if lists[parts[0]] == nil {
				lists[parts[0]] = make(map[string]map[string]string)
			}
			if lists[parts[0]][parts[1]] == nil {
				lists[parts[0]][parts[1]] = make(map[string]string)
			}
			lists[parts[0]][parts[1]][parts[2]] = value
			continue
		}
		if len(parts) == 2 && parts[1] == "#" && (parts[0] == "playbook_input_configs" || parts[0] == "playbook_output_configs") {
			continue
		}
		scalars[key] = value
	}
	canonicalLists := make(map[string][]string)
	for name, items := range lists {
		for _, item := range items {
			pairs := make([]string, 0, len(item))
			for field, value := range item {
				pairs = append(pairs, field+"="+value)
			}
			sort.Strings(pairs)
			canonicalLists[name] = append(canonicalLists[name], strings.Join(pairs, ","))
		}
		sort.Strings(canonicalLists[name])
	}
	return scalars, canonicalLists
}

func testAccCheckThreatDetectionPlaybookInputRuntimeDefaults(v *map[string]interface{}) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if v == nil || *v == nil {
			return fmt.Errorf("no GetPlaybook response was captured")
		}
		inputConfigs, ok := (*v)["PlaybookInputConfigs"].([]interface{})
		if !ok || len(inputConfigs) != 1 {
			return fmt.Errorf("GetPlaybook returned %d input configurations, expected 1", len(inputConfigs))
		}
		item, ok := inputConfigs[0].(map[string]interface{})
		if !ok || item["FieldName"] != "appName" {
			return fmt.Errorf("GetPlaybook did not return the appName input configuration")
		}
		rawFieldPath, exists := item["FieldPath"]
		if exists && rawFieldPath != nil {
			fieldPath, ok := rawFieldPath.(string)
			if !ok || fieldPath != "" {
				return fmt.Errorf("GetPlaybook returned top-level FieldPath %#v, expected omission, null, or an empty string", rawFieldPath)
			}
		}
		if fieldClass, _ := item["FieldClass"].(string); fieldClass != "normal" {
			return fmt.Errorf("GetPlaybook returned FieldClass %q when omitted, expected the normal default", fieldClass)
		}
		return nil
	}
}

func testAccCheckThreatDetectionPlaybookConfigReadBack(v *map[string]interface{}, expectedInputRegex map[string]string, expectedOutputs map[string]map[string]string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if v == nil || *v == nil {
			return fmt.Errorf("no GetPlaybook response was captured")
		}
		var inputConfigs []interface{}
		if raw, exists := (*v)["PlaybookInputConfigs"]; exists && raw != nil {
			var ok bool
			inputConfigs, ok = raw.([]interface{})
			if !ok {
				return fmt.Errorf("GetPlaybook returned PlaybookInputConfigs with type %T", raw)
			}
		}
		if len(inputConfigs) != len(expectedInputRegex) {
			return fmt.Errorf("GetPlaybook returned %d input configurations, expected %d", len(inputConfigs), len(expectedInputRegex))
		}
		for fieldName, expectedRegex := range expectedInputRegex {
			found := false
			for _, raw := range inputConfigs {
				item, ok := raw.(map[string]interface{})
				if !ok || item["FieldName"] != fieldName {
					continue
				}
				found = true
				if actual, _ := item["FieldCheckRegex"].(string); actual != expectedRegex {
					return fmt.Errorf("GetPlaybook returned field_check_regex %q for %s, expected %q", actual, fieldName, expectedRegex)
				}
				break
			}
			if !found {
				return fmt.Errorf("GetPlaybook did not return input configuration %s", fieldName)
			}
		}

		var outputConfigs []interface{}
		if raw, exists := (*v)["PlaybookOutputConfigs"]; exists && raw != nil {
			var ok bool
			outputConfigs, ok = raw.([]interface{})
			if !ok {
				return fmt.Errorf("GetPlaybook returned PlaybookOutputConfigs with type %T", raw)
			}
		}
		if len(outputConfigs) != len(expectedOutputs) {
			return fmt.Errorf("GetPlaybook returned %d output configurations, expected %d", len(outputConfigs), len(expectedOutputs))
		}
		for fieldName, expectedFields := range expectedOutputs {
			found := false
			for _, raw := range outputConfigs {
				item, ok := raw.(map[string]interface{})
				if !ok || item["FieldName"] != fieldName {
					continue
				}
				found = true
				for key, expected := range expectedFields {
					if actual, _ := item[key].(string); actual != expected {
						return fmt.Errorf("GetPlaybook returned %s %q for output %s, expected %q", key, actual, fieldName, expected)
					}
				}
				break
			}
			if !found {
				return fmt.Errorf("GetPlaybook did not return output configuration %s", fieldName)
			}
		}
		return nil
	}
}

func testAccCheckThreatDetectionPlaybookExists(n string, v *map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no playbook ID is set")
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		object, err := threatdetection.NewService(client).DescribePlaybook(context.Background(), rs.Primary.ID, time.Now().Add(5*time.Minute))
		if err != nil {
			return err
		}
		*v = object
		if _, ok := object["PlaybookUuid"]; !ok {
			return fmt.Errorf("GetPlaybook response does not contain PlaybookUuid, response: %v", object)
		}
		return nil
	}
}

func testAccCheckThreatDetectionPlaybookParamType(v *map[string]interface{}, expected string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if v == nil || *v == nil {
			return fmt.Errorf("no GetPlaybook response was captured")
		}
		if actual, _ := (*v)["PlaybookParamType"].(string); actual != expected {
			return fmt.Errorf("GetPlaybook returned PlaybookParamType %q, expected %q", actual, expected)
		}
		return nil
	}
}

func testAccCheckThreatDetectionPlaybookTaskFlowLargeNumber(v *map[string]interface{}, expected string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		raw, ok := (*v)["PlaybookTaskFlow"].(string)
		if !ok || raw == "" {
			return fmt.Errorf("PlaybookTaskFlow is missing from the remote playbook")
		}
		decoder := json.NewDecoder(strings.NewReader(raw))
		decoder.UseNumber()
		var flow []map[string]interface{}
		if err := decoder.Decode(&flow); err != nil {
			return fmt.Errorf("decoding remote PlaybookTaskFlow: %w", err)
		}
		if len(flow) != 1 {
			return fmt.Errorf("remote PlaybookTaskFlow has %d root members, want 1", len(flow))
		}
		number, ok := flow[0]["n"].(json.Number)
		if !ok || number.String() != expected {
			return fmt.Errorf("remote n=%v, want %s", flow[0]["n"], expected)
		}
		return nil
	}
}

func testAccCheckThreatDetectionPlaybookDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_threat_detection_playbook" {
			continue
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		_, err := threatdetection.NewService(client).DescribePlaybook(context.Background(), rs.Primary.ID, time.Now().Add(5*time.Minute))
		if err != nil {
			if errs.IsProviderNotFound(err) {
				continue
			}
			return fmt.Errorf("describing playbook %s failed: %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("playbook %s still exists", rs.Primary.ID)
	}
	return nil
}

func testAccAliCloudThreatDetectionPlaybookMinimal(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_playbook" "default" {
  playbook_name = var.name
}
`, name)
}

func testAccAliCloudThreatDetectionPlaybookBasic0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_playbook" "default" {
  playbook_name        = "${var.name}_update"
  playbook_description = "tf test description"
  playbook_param_type  = "template-ip"
}
`, name)
}

func testAccAliCloudThreatDetectionPlaybookComplete0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_playbook" "default" {
  playbook_name        = var.name
  playbook_description = "tf complete description"
  playbook_param_type  = "custom"
  playbook_task_flow   = <<-EOT
[{"id":"58d87b7d-28d9-4f0e-b135-4adc4f1a70e4","zIndex":1,"data":{"nodeType":"startEvent","appType":"basic","nodeName":"start","icon":"icon-circle","description":"start"},"position":{"x":-440,"y":-170}},{"id":"5293c3f9-e1c9-4a49-b0eb-635067dc67e8","zIndex":1,"data":{"nodeType":"sequenceFlow","appType":"basic","icon":"icon-upper-right-arrow","isRequired":true},"source":{"cell":"58d87b7d-28d9-4f0e-b135-4adc4f1a70e4"},"target":{"cell":"f9d6d1f5-b0cd-45b6-93d0-02cd4b2a6fa2"},"vertices":[]},{"id":"317dd1be-2d20-460e-977e-1fc936ffb583","zIndex":1,"data":{"nodeType":"endEvent","appType":"basic","nodeName":"end","icon":"icon-radio-off-full","description":"end"},"position":{"x":-140,"y":-170}},{"id":"f9d6d1f5-b0cd-45b6-93d0-02cd4b2a6fa2","zIndex":1,"data":{"isDebug":false,"nodeType":"action","appType":"component","nodeName":"data","valueData":{"outputFields":"[{\"fieldName\":\"ip\",\"fieldValue\":\"$${event.ip}\"}]"},"icon":"https://img.alicdn.com/imgextra/i2/O1CN01NCKmL026m1z8o0DeN_!!6000000007703-2-tps-248-248.png","description":"","advance":{"inputParamMode":false,"onError":"stop_cur_flow","rspStatusType":3,"rspStatusThreshold":0},"componentName":"DataFormat","actionName":"formatdata"},"position":{"x":-340,"y":-185}},{"id":"1c7f0021-fb93-4478-b10f-af78dd5a69d6","zIndex":1,"data":{"nodeType":"sequenceFlow","appType":"basic","icon":"icon-upper-right-arrow","isRequired":true},"source":{"cell":"f9d6d1f5-b0cd-45b6-93d0-02cd4b2a6fa2"},"target":{"cell":"317dd1be-2d20-460e-977e-1fc936ffb583"},"vertices":[]}]
EOT

  playbook_input_configs {
    field_name        = "appName"
    field_type        = "String"
    default_value     = "test"
    required          = true
    field_path        = "xx.appName"
    field_check_regex = "[a-zA-Z0-9_-]{2,128}"
    field_example     = "test"
    field_class       = "normal"
    field_description = "app name"
  }

  playbook_input_configs {
    field_name        = "count"
    field_type        = "Integer"
    default_value     = "1"
    arrayed           = true
    field_path        = "xx.count"
    field_check_regex = "^[0-9]+$"
    field_class       = "custom"
  }

  playbook_output_configs {
    field_name        = "ip"
    field_type        = "String"
    field_description = "Single IP"
    default_value     = "1.1.1.1"
    field_example     = "2.2.2.2"
  }

  playbook_output_configs {
    field_name        = "score"
    field_type        = "Integer"
    field_description = "Score"
    default_value     = "1"
    field_example     = "2"
  }
}
`, name)
}

func testAccAliCloudThreatDetectionPlaybookComplete0Update(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_playbook" "default" {
  playbook_name        = "${var.name}_update"
  playbook_description = "tf complete description updated"
  playbook_param_type  = "custom"
  playbook_input_configs {
    field_name        = "appName"
    field_type        = "String"
    default_value     = "test2"
    required          = true
    field_path        = "xx.appName"
    field_check_regex = "^[a-zA-Z0-9_-]{2,128}$"
    field_example     = "test2"
    field_class       = "normal"
    field_description = "application name"
  }

  playbook_input_configs {
    field_name        = "count"
    field_type        = "Integer"
    default_value     = "2"
    arrayed           = true
    field_path        = "xx.count"
    field_check_regex = "^[0-9]{1,3}$"
    field_class       = "custom"
  }

  playbook_output_configs {
    field_name        = "score"
    field_type        = "Integer"
    field_description = "Score updated"
    default_value     = "3"
    field_example     = "4"
  }

  playbook_output_configs {
    field_name        = "ip"
    field_type        = "String"
    field_description = "Single IP updated"
    default_value     = "3.3.3.3"
    field_example     = "4.4.4.4"
  }
}
`, name)
}

func testAccAliCloudThreatDetectionPlaybookComplete0Published(name string, reorderOutputs ...bool) string {
	outputConfigs := `
  playbook_output_configs {
    field_name        = "score"
    field_type        = "Integer"
    field_description = "Score updated"
    default_value     = "3"
    field_example     = "4"
  }

  playbook_output_configs {
    field_name        = "ip"
    field_type        = "String"
    field_description = "Single IP updated"
    default_value     = "3.3.3.3"
    field_example     = "4.4.4.4"
  }
`
	if len(reorderOutputs) > 0 && reorderOutputs[0] {
		outputConfigs = `
  playbook_output_configs {
    field_name        = "ip"
    field_type        = "String"
    field_description = "Single IP updated"
    default_value     = "3.3.3.3"
    field_example     = "4.4.4.4"
  }

  playbook_output_configs {
    field_name        = "score"
    field_type        = "Integer"
    field_description = "Score updated"
    default_value     = "3"
    field_example     = "4"
  }
`
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_playbook" "default" {
  playbook_name        = "${var.name}_update"
  playbook_description = "tf complete description updated"
  playbook_param_type  = "custom"
  playbook_status      = 1
  playbook_task_flow   = %q
  playbook_input_configs {
    field_name        = "appName"
    field_type        = "String"
    default_value     = "test2"
    required          = true
    field_path        = "xx.appName"
    field_check_regex = "^[a-zA-Z0-9_-]{2,128}$"
    field_example     = "test2"
    field_class       = "normal"
    field_description = "application name"
  }

  playbook_input_configs {
    field_name        = "count"
    field_type        = "Integer"
    default_value     = "2"
    arrayed           = true
    field_path        = "xx.count"
    field_check_regex = "^[0-9]{1,3}$"
    field_class       = "custom"
  }
%s
}
`, name, testAccThreatDetectionPlaybookTaskFlow("published"), outputConfigs)
}

func testAccAliCloudThreatDetectionPlaybookInputConfigs0(name, defaultValue, description string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_playbook" "default" {
  playbook_name       = var.name
  playbook_param_type = "custom"

  timeouts {
    create = "30m"
    update = "30m"
    delete = "30m"
  }

  playbook_input_configs {
    field_name        = "appName"
    field_type        = "String"
    default_value     = "%s"
    required          = false
    arrayed           = false
    field_path        = "xx.appName"
    field_description = "%s"
  }
}
`, name, defaultValue, description)
}

func testAccAliCloudThreatDetectionPlaybookInputConfigs0WithoutFieldPath(name, defaultValue, description string) string {
	config := testAccAliCloudThreatDetectionPlaybookInputConfigs0(name, defaultValue, description)
	withoutFieldPath := strings.Replace(config, "\n    field_path        = \"xx.appName\"", "", 1)
	if withoutFieldPath == config {
		panic("playbook input fixture field_path line was not found")
	}
	return withoutFieldPath
}

func testAccAliCloudThreatDetectionPlaybookTaskFlowNumber(name, number string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_playbook" "default" {
  playbook_name       = %q
  playbook_param_type = "custom"
  playbook_task_flow  = %q
}
`, name, fmt.Sprintf(`[{"n":%s}]`, number))
}

func testAccAliCloudThreatDetectionPlaybookPresetDataSource() string {
	return `
data "alicloud_threat_detection_playbooks" "preset" {
  playbook_type = "preset"
}
`
}

func testAccAliCloudThreatDetectionPlaybookPresetImport() string {
	return testAccAliCloudThreatDetectionPlaybookPresetDataSource() + `
resource "alicloud_threat_detection_playbook" "preset" {
  playbook_name       = "tf_test_import_preset_rejected"
  playbook_param_type = "custom"
  playbook_task_flow  = "[]"
}

import {
  to = alicloud_threat_detection_playbook.preset
  id = data.alicloud_threat_detection_playbooks.preset.playbooks[0].playbook_uuid
}
`
}

func testAccThreatDetectionPlaybookTaskFlow(marker string) string {
	return fmt.Sprintf(`[{"id":"58d87b7d-28d9-4f0e-b135-4adc4f1a70e4","zIndex":1,"data":{"nodeType":"startEvent","appType":"basic","nodeName":"start","icon":"icon-circle","description":%q},"position":{"x":-440,"y":-170}},{"id":"5293c3f9-e1c9-4a49-b0eb-635067dc67e8","zIndex":1,"data":{"nodeType":"sequenceFlow","appType":"basic","icon":"icon-upper-right-arrow","isRequired":true},"source":{"cell":"58d87b7d-28d9-4f0e-b135-4adc4f1a70e4"},"target":{"cell":"317dd1be-2d20-460e-977e-1fc936ffb583"},"vertices":[]},{"id":"317dd1be-2d20-460e-977e-1fc936ffb583","zIndex":1,"data":{"nodeType":"endEvent","appType":"basic","nodeName":"end","icon":"icon-radio-off-full","description":"end"},"position":{"x":-140,"y":-170}}]`, marker)
}

func testAccThreatDetectionPlaybookTaskFlowPretty(marker string) string {
	var value interface{}
	if err := json.Unmarshal([]byte(testAccThreatDetectionPlaybookTaskFlow(marker)), &value); err != nil {
		panic(err)
	}
	formatted, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(formatted)
}

func testAccAliCloudThreatDetectionPlaybookUpdate0Config(name, stage string) string {
	playbookName := name
	description := "initial description"
	descriptionAttribute := fmt.Sprintf("playbook_description = %q", description)
	taskFlow := testAccThreatDetectionPlaybookTaskFlow("initial")
	taskFlowAttribute := fmt.Sprintf("playbook_task_flow = %q", taskFlow)
	status := ""
	inputConfigs := `
  playbook_input_configs {
    field_name        = "appName"
    field_type        = "String"
    default_value     = "test"
    required          = true
    arrayed           = false
    field_path        = "xx.appName"
    field_check_regex = "[a-zA-Z0-9_-]{2,128}"
    field_example     = "test"
    field_class       = "normal"
    field_description = "app name"
  }

  playbook_input_configs {
    field_name        = "count"
    field_type        = "Integer"
    default_value     = "1"
    required          = false
    arrayed           = true
    field_path        = "xx.count"
    field_check_regex = "^[0-9]+$"
    field_example     = "1"
    field_class       = "custom"
    field_description = "count"
  }
`
	outputConfigs := `
  playbook_output_configs {
    field_name        = "ip"
    field_type        = "String"
    field_description = "Single IP"
    default_value     = "1.1.1.1"
    field_example     = "2.2.2.2"
  }

  playbook_output_configs {
    field_name        = "score"
    field_type        = "Integer"
    field_description = "Score"
    default_value     = "1"
    field_example     = "2"
  }
`
	if stage == "initial_reordered" {
		outputConfigs = `
  playbook_output_configs {
    field_name        = "score"
    field_type        = "Integer"
    field_description = "Score"
    default_value     = "1"
    field_example     = "2"
  }

  playbook_output_configs {
    field_name        = "ip"
    field_type        = "String"
    field_description = "Single IP"
    default_value     = "1.1.1.1"
    field_example     = "2.2.2.2"
  }
`
	}
	if stage == "updated" || stage == "published" || stage == "default_class" {
		playbookName = name + "_update"
		description = "updated description"
		descriptionAttribute = fmt.Sprintf("playbook_description = %q", description)
		taskFlow = testAccThreatDetectionPlaybookTaskFlow("updated")
		taskFlowAttribute = fmt.Sprintf("playbook_task_flow = %q", taskFlow)
		inputConfigs = `
  playbook_input_configs {
    field_name        = "appNameUpdated"
    field_type        = "String"
    default_value     = "test2"
    required          = false
    arrayed           = true
    field_path        = "xx.appName.updated"
    field_check_regex = "^[a-zA-Z0-9_-]{2,128}$"
    field_example     = "test2"
    field_class       = "custom"
    field_description = "application name updated"
  }

  playbook_input_configs {
    field_name        = "countUpdated"
    field_type        = "Double"
    default_value     = "2"
    required          = true
    arrayed           = false
    field_path        = "xx.count.updated"
    field_check_regex = "^[0-9]{1,3}$"
    field_example     = "2"
    field_class       = "normal"
    field_description = "count updated"
  }
`
		outputConfigs = `
  playbook_output_configs {
    field_name        = "scoreUpdated"
    field_type        = "Long"
    field_description = "Score updated"
    default_value     = "3"
    field_example     = "4"
  }

  playbook_output_configs {
    field_name        = "ip"
    field_type        = "String"
    field_description = "Single IP updated"
    default_value     = "3.3.3.3"
    field_example     = "4.4.4.4"
  }
`
	}
	if stage == "default_class" {
		before := inputConfigs
		inputConfigs = strings.Replace(inputConfigs, "\n    field_class       = \"custom\"", "", 1)
		if inputConfigs == before || strings.Contains(inputConfigs, "field_class       = \"custom\"") {
			panic("updated playbook fixture custom field_class removal failed")
		}
	}
	if stage == "cleared" {
		playbookName = name + "_update"
		descriptionAttribute = ""
		taskFlowAttribute = ""
		inputConfigs = ""
		outputConfigs = ""
	}
	if stage == "published" {
		status = "playbook_status = 1"
		taskFlow = testAccThreatDetectionPlaybookTaskFlowPretty("updated")
		taskFlowAttribute = fmt.Sprintf("playbook_task_flow = %q", taskFlow)
	}
	return fmt.Sprintf(`
resource "alicloud_threat_detection_playbook" "default" {
  playbook_name       = %q
  %s
  playbook_param_type = "custom"
  %s
  %s
%s
%s
}
`, playbookName, descriptionAttribute, taskFlowAttribute, status, inputConfigs, outputConfigs)
}
