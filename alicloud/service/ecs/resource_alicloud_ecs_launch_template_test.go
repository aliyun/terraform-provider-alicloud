package ecs_test

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"

	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func captureLaunchTemplateId(resourceId string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		*id = rs.Primary.ID
		return nil
	}
}

func checkLaunchTemplateReplaced(resourceId string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if *id == "" {
			return fmt.Errorf("previous launch template ID was not captured")
		}
		if rs.Primary.ID == *id {
			return fmt.Errorf("launch template %q was not replaced", rs.Primary.ID)
		}
		*id = rs.Primary.ID
		return nil
	}
}

func checkLaunchTemplateNotReplaced(resourceId string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if *id != "" && rs.Primary.ID != *id {
			return fmt.Errorf("launch template ID changed from %q to %q", *id, rs.Primary.ID)
		}
		*id = rs.Primary.ID
		return nil
	}
}

// createLaunchTemplateVersionOutOfBand creates a new template version directly
// through the ECS API with values that the Terraform configuration does not
// declare, simulating an out-of-band change on an existing template.
func createLaunchTemplateVersionOutOfBand(resourceId string, eni map[string]string, trustedSystemMode string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		securityGroup, ok := s.RootModule().Resources["alicloud_security_group.default"]
		if !ok || securityGroup.Primary == nil || securityGroup.Primary.ID == "" {
			return fmt.Errorf("security group fixture not found in state")
		}
		vswitch, ok := s.RootModule().Resources["alicloud_vswitch.shareVswitch1"]
		if !ok || vswitch.Primary == nil || vswitch.Primary.ID == "" {
			return fmt.Errorf("vswitch fixture not found in state")
		}
		aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
		request := map[string]interface{}{
			"RegionId":           aliyunClient.RegionId,
			"LaunchTemplateId":   rs.Primary.ID,
			"LaunchTemplateName": rs.Primary.Attributes["launch_template_name"],
			"Description":        rs.Primary.Attributes["description"],
			"ImageId":            rs.Primary.Attributes["image_id"],
			"NetworkType":        "vpc",
			"SpotDuration":       "1",
			"NetworkInterface": []interface{}{
				map[string]interface{}{
					"NetworkInterfaceName":        eni["name"],
					"Description":                 eni["description"],
					"PrimaryIpAddress":            eni["primary_ip"],
					"SecurityGroupId":             securityGroup.Primary.ID,
					"VSwitchId":                   vswitch.Primary.ID,
					"DeleteOnRelease":             true,
					"InstanceType":                eni["instance_type"],
					"NetworkInterfaceTrafficMode": eni["network_interface_traffic_mode"],
				},
			},
			"SecurityOptions": map[string]interface{}{
				"TrustedSystemMode": trustedSystemMode,
			},
		}
		response, err := aliyunClient.RpcPost("Ecs", "2014-05-26", "CreateLaunchTemplateVersion", nil, request, true)
		if err != nil {
			return fmt.Errorf("create out-of-band launch template version: %w", err)
		}
		if version := fmt.Sprint(response["LaunchTemplateVersionNumber"]); version == "1" || version == "" {
			return fmt.Errorf("out-of-band launch template version did not advance: %v", response["LaunchTemplateVersionNumber"])
		}
		return nil
	}
}

func checkLaunchTemplateNoInjectedOptionalFields(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		for key, value := range rs.Primary.Attributes {
			if strings.HasPrefix(key, "network_interfaces.") &&
				(strings.HasSuffix(key, ".instance_type") || strings.HasSuffix(key, ".network_interface_traffic_mode")) &&
				value != "" {
				return fmt.Errorf("unexpected read-back value for %s: %q", key, value)
			}
		}
		if count := rs.Primary.Attributes["security_options.#"]; count != "" && count != "0" {
			return fmt.Errorf("unexpected security_options read-back in state: count=%s", count)
		}
		return nil
	}
}

func captureLaunchTemplateNetworkFixtureIds(securityGroupId, vswitchId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		securityGroup, ok := s.RootModule().Resources["alicloud_security_group.default"]
		if !ok || securityGroup.Primary == nil || securityGroup.Primary.ID == "" {
			return fmt.Errorf("security group fixture not found in state")
		}
		vswitch, ok := s.RootModule().Resources["alicloud_vswitch.shareVswitch1"]
		if !ok || vswitch.Primary == nil || vswitch.Primary.ID == "" {
			return fmt.Errorf("vswitch fixture not found in state")
		}
		*securityGroupId = securityGroup.Primary.ID
		*vswitchId = vswitch.Primary.ID
		return nil
	}
}

func captureLaunchTemplatePostUpdateEniDefaults(resourceId string, instanceType, trafficMode *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		service := ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		object, err := service.DescribeLaunchTemplateVersions(rs.Primary.ID, rs.Primary.Attributes["latest_version_number"])
		if err != nil {
			return fmt.Errorf("describe post-update launch template version: %w", err)
		}
		launchTemplateData, ok := object["LaunchTemplateData"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("post-update LaunchTemplateData is missing")
		}
		*instanceType = ""
		*trafficMode = ""
		if networkInterfaces, ok := launchTemplateData["NetworkInterfaces"].(map[string]interface{}); ok {
			if networkInterfaceList, ok := networkInterfaces["NetworkInterface"].([]interface{}); ok && len(networkInterfaceList) > 0 {
				if networkInterface, ok := networkInterfaceList[0].(map[string]interface{}); ok {
					if value, ok := networkInterface["InstanceType"]; ok && value != nil {
						*instanceType = fmt.Sprint(value)
					}
					if value, ok := networkInterface["NetworkInterfaceTrafficMode"]; ok && value != nil {
						*trafficMode = fmt.Sprint(value)
					}
				}
			}
		}
		return nil
	}
}

func checkLaunchTemplateImportState(eni map[string]string, securityGroupId, vswitchId *string, trustedSystemMode string, includeOutOfBand bool, defaultInstanceType, defaultTrafficMode *string) func([]*terraform.InstanceState) error {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 || states[0] == nil {
			return fmt.Errorf("expected one imported launch template state, got %d", len(states))
		}
		if securityGroupId == nil || vswitchId == nil || *securityGroupId == "" || *vswitchId == "" {
			return fmt.Errorf("network fixture IDs were not captured before import")
		}
		if defaultInstanceType == nil || defaultTrafficMode == nil {
			return fmt.Errorf("post-update ENI defaults were not captured")
		}
		attributes := states[0].Attributes
		expectedSecurityGroupId := *securityGroupId
		if value := eni["security_group_id"]; value != "" && !strings.Contains(value, "${") {
			expectedSecurityGroupId = value
		}
		expectedVswitchId := *vswitchId
		if value := eni["vswitch_id"]; value != "" && !strings.Contains(value, "${") {
			expectedVswitchId = value
		}
		expected := map[string]string{
			"description":                    eni["description"],
			"name":                           eni["name"],
			"primary_ip":                     eni["primary_ip"],
			"security_group_id":              expectedSecurityGroupId,
			"vswitch_id":                     expectedVswitchId,
			"delete_on_release":              "true",
			"instance_type":                  "",
			"network_interface_traffic_mode": "",
		}
		if includeOutOfBand {
			expected["instance_type"] = eni["instance_type"]
			expected["network_interface_traffic_mode"] = eni["network_interface_traffic_mode"]
		} else {
			expected["instance_type"] = *defaultInstanceType
			expected["network_interface_traffic_mode"] = *defaultTrafficMode
		}
		if got := attributes["network_interfaces.#"]; got != "1" {
			return fmt.Errorf("imported network_interfaces count = %q, want 1", got)
		}
		actual := map[string]string{}
		for attribute, value := range attributes {
			if attribute == "network_interfaces.#" {
				continue
			}
			parts := strings.Split(attribute, ".")
			if len(parts) == 3 && parts[0] == "network_interfaces" && parts[2] != "%" {
				actual[parts[2]] = value
			}
		}
		for key, want := range expected {
			if got := actual[key]; got != want {
				return fmt.Errorf("imported network_interfaces.%s = %q, want %q", key, got, want)
			}
		}
		for key := range actual {
			if _, ok := expected[key]; !ok {
				return fmt.Errorf("imported network_interfaces contains unexpected field %s=%q", key, actual[key])
			}
		}
		if trustedSystemMode == "" {
			if got := attributes["security_options.#"]; got != "" && got != "0" {
				return fmt.Errorf("imported security_options count = %q, want no block after the full-snapshot update", got)
			}
			return nil
		}
		if got := attributes["security_options.#"]; got != "1" {
			return fmt.Errorf("imported security_options count = %q, want 1", got)
		}
		if got := attributes["security_options.0.trusted_system_mode"]; got != trustedSystemMode {
			return fmt.Errorf("imported trusted_system_mode = %q, want %q", got, trustedSystemMode)
		}
		if got := attributes["security_options.0.enable_secure_boot"]; got != "" && got != "false" {
			return fmt.Errorf("imported enable_secure_boot = %q, want the unreadable field to stay absent or materialize as false", got)
		}
		return nil
	}
}

func TestUnitAliCloudECSLaunchTemplateImportStateNormalization(t *testing.T) {
	eni := map[string]string{
		"name":                           "eth0",
		"description":                    "hello1",
		"primary_ip":                     "172.16.1.5",
		"instance_type":                  "Primary",
		"network_interface_traffic_mode": "Standard",
	}
	securityGroupId, vswitchId := "sg-test", "vsw-test"
	postUpdateInstanceType, postUpdateTrafficMode := "", ""
	checker := checkLaunchTemplateImportState(eni, &securityGroupId, &vswitchId, "vTPM", true, &postUpdateInstanceType, &postUpdateTrafficMode)
	states := []*terraform.InstanceState{{
		Attributes: map[string]string{
			"network_interfaces.#":                                        "1",
			"network_interfaces.123456789.%":                              "8",
			"network_interfaces.123456789.description":                    "hello1",
			"network_interfaces.123456789.name":                           "eth0",
			"network_interfaces.123456789.primary_ip":                     "172.16.1.5",
			"network_interfaces.123456789.security_group_id":              "sg-test",
			"network_interfaces.123456789.vswitch_id":                     "vsw-test",
			"network_interfaces.123456789.delete_on_release":              "true",
			"network_interfaces.123456789.instance_type":                  "Primary",
			"network_interfaces.123456789.network_interface_traffic_mode": "Standard",
			"security_options.#":                                          "1",
			"security_options.0.trusted_system_mode":                      "vTPM",
			"security_options.0.enable_secure_boot":                       "false",
		},
	}}
	if err := checker(states); err != nil {
		t.Fatalf("normalized ImportStateCheck failed: %v", err)
	}

	literalEni := map[string]string{}
	for key, value := range eni {
		literalEni[key] = value
	}
	literalEni["security_group_id"] = "xxxx"
	literalEni["vswitch_id"] = "xxxxxxx"
	literalAttributes := map[string]string{}
	for key, value := range states[0].Attributes {
		literalAttributes[key] = value
	}
	literalAttributes["network_interfaces.123456789.security_group_id"] = "xxxx"
	literalAttributes["network_interfaces.123456789.vswitch_id"] = "xxxxxxx"
	literalChecker := checkLaunchTemplateImportState(literalEni, &securityGroupId, &vswitchId, "vTPM", true, &postUpdateInstanceType, &postUpdateTrafficMode)
	if err := literalChecker([]*terraform.InstanceState{{Attributes: literalAttributes}}); err != nil {
		t.Fatalf("literal ImportStateCheck failed: %v", err)
	}

	postUpdateInstanceType, postUpdateTrafficMode = "", ""
	defaultAttributes := map[string]string{}
	for key, value := range states[0].Attributes {
		defaultAttributes[key] = value
	}
	delete(defaultAttributes, "network_interfaces.123456789.instance_type")
	delete(defaultAttributes, "network_interfaces.123456789.network_interface_traffic_mode")
	delete(defaultAttributes, "security_options.#")
	delete(defaultAttributes, "security_options.0.trusted_system_mode")
	delete(defaultAttributes, "security_options.0.enable_secure_boot")
	defaultChecker := checkLaunchTemplateImportState(eni, &securityGroupId, &vswitchId, "", false, &postUpdateInstanceType, &postUpdateTrafficMode)
	if err := defaultChecker([]*terraform.InstanceState{{Attributes: defaultAttributes}}); err != nil {
		t.Fatalf("default ImportStateCheck failed: %v", err)
	}
}

// collection-order: bypass security_group_ids -- pre-existing stock TypeList attribute outside this change

func TestAccAliCloudECSLaunchTemplateBasic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_launch_template.default"
	ra := resourceAttrInit(resourceId, testAccLaunchTemplateCheckMap)
	serviceFunc := func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccLaunchTemplateBasic%v", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceLaunchTemplateConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                          name,
					"description":                   name,
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"host_name":                     name,
					"instance_charge_type":          "PrePaid",
					"instance_name":                 name,
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"internet_charge_type":          "PayByBandwidth",
					"internet_max_bandwidth_in":     "5",
					"internet_max_bandwidth_out":    "0",
					"io_optimized":                  "optimized",
					"key_pair_name":                 name,
					"ram_role_name":                 name,
					"network_type":                  "vpc",
					"security_enhancement_strategy": "Active",
					"spot_price_limit":              "5",
					"spot_strategy":                 "SpotWithPriceLimit",
					"security_group_ids":            []string{"${alicloud_security_group.default.id}"},
					"system_disk": []map[string]interface{}{
						{
							"category":             "cloud_ssd",
							"description":          name,
							"name":                 name,
							"size":                 "40",
							"delete_with_instance": "false",
							"encrypted":            "false",
						},
					},
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"user_data":         "xxxxxxx",
					"vswitch_id":        "${alicloud_vswitch.shareVswitch1.id}",
					"vpc_id":            "vpc-asdfnbg0as8dfk1nb2",
					"zone_id":           "cn-hangzhou-i",

					"tags": map[string]string{
						"tag1": "hello",
						"tag2": "world",
					},
					"template_tags": map[string]string{
						"tag1": "hello",
						"tag2": "world",
					},
					"data_disks": []map[string]string{
						{
							"name":                 "disk1",
							"description":          "test1",
							"delete_with_instance": "true",
							"category":             "cloud",
							"encrypted":            "false",
							"performance_level":    "PL0",
							"size":                 "20",
						},
						{
							"name":                 "disk2",
							"description":          "test2",
							"delete_with_instance": "true",
							"category":             "cloud",
							"encrypted":            "false",
							"performance_level":    "PL0",
							"size":                 "20",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                   name,
						"description":            name,
						"host_name":              name,
						"instance_name":          name,
						"key_pair_name":          name,
						"ram_role_name":          name,
						"default_version_number": "1",
						"latest_version_number":  "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_resource_group_id"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk": []map[string]interface{}{
						{
							"category":             "cloud_ssd",
							"description":          name + "Update",
							"name":                 name + "Update",
							"size":                 "50",
							"delete_with_instance": "true",
							"encrypted":            "true",
							"kms_key_id":           "${local.kms_key_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk.#":         "1",
						"latest_version_number": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk": []map[string]interface{}{
						{
							"encrypted": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk.#":         "1",
						"latest_version_number": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"io_optimized": "none",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"io_optimized":          "none",
						"latest_version_number": "4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": name + ":_.-,[]" + name + "_change",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":         name + ":_.-,[]" + name + "_change",
						"latest_version_number": "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"internet_charge_type": "PayByTraffic",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"internet_charge_type":  "PayByTraffic",
						"latest_version_number": "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"data_disks": []map[string]string{
						{
							"name":                 "disk1update",
							"description":          "test1 update",
							"delete_with_instance": "true",
							"category":             "cloud_ssd",
							"encrypted":            "true",
							"performance_level":    "PL1",
							"size":                 "25",
						},
						{
							"name":                 "disk2update",
							"description":          "test2 update",
							"delete_with_instance": "true",
							"category":             "cloud_ssd",
							"encrypted":            "true",
							"performance_level":    "PL1",
							"size":                 "25",
							"kms_key_id":           "${local.kms_key_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"data_disks.#":          "2",
						"latest_version_number": "7",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"key_pair_name": name + "_change",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"key_pair_name":         name + "_change",
						"latest_version_number": "8",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": []string{"${alicloud_security_group.update.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_ids.#":  "1",
						"latest_version_number": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type": "ecs.g6.xlarge",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type":         "ecs.g6.xlarge",
						"latest_version_number": "10",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"spot_strategy": "NoSpot",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"spot_strategy":         "NoSpot",
						"latest_version_number": "11",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "dGhpcyBpcyBhIGV4YW1wbGU=",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data":             CHECKSET,
						"latest_version_number": "12",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch_id": "${alicloud_vswitch.shareVswitch2.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vswitch_id":            CHECKSET,
						"latest_version_number": "13",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"network_type": "classic",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_type":          "classic",
						"latest_version_number": "14",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"spot_price_limit": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"spot_price_limit":      "1",
						"latest_version_number": "15",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ram_role_name": name + "_change",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ram_role_name":         name + "_change",
						"latest_version_number": "16",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"host_name": name + "_change",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"host_name":             name + "_change",
						"latest_version_number": "17",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "rg-zkdfjahg9zxxxx",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id":     CHECKSET,
						"latest_version_number": "18",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "_change",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":           name + "_change",
						"latest_version_number": "19",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id": "cn-hangzhou-f",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":               "cn-hangzhou-f",
						"latest_version_number": "20",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_enhancement_strategy": "Deactive",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_enhancement_strategy": "Deactive",
						"latest_version_number":         "21",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"internet_max_bandwidth_out": "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"internet_max_bandwidth_out": "5",
						"latest_version_number":      "22",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"internet_max_bandwidth_in": "6",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"internet_max_bandwidth_in": "6",
						"latest_version_number":     "23",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"tag1": "tag1",
						"tag2": "tag2",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":                "2",
						"tags.tag1":             "tag1",
						"tags.tag2":             "tag2",
						"latest_version_number": "24",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"network_interfaces": []map[string]string{
						{
							"name":              "eth0",
							"description":       "hello",
							"primary_ip":        "10.0.0.6",
							"security_group_id": "xxxxx",
							"vswitch_id":        "xxxxx",
							"delete_on_release": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interfaces.#":  "1",
						"latest_version_number": "25",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"network_interfaces": []map[string]string{
						{
							"name":              "eth0",
							"description":       "hello",
							"primary_ip":        "10.0.0.6",
							"security_group_id": "xxxxx",
							"vswitch_id":        "xxxxx",
							"delete_on_release": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interfaces.#":  "1",
						"latest_version_number": "26",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"default_version_number": "26",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_version_number": "26",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"default_version_number":        REMOVEKEY,
					"update_default_version_number": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_version_number": "26",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_options": []map[string]string{
						{
							"login_as_non_root": "true",
						},
					}}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_options.#":        "1",
						"default_version_number": "27",
						"latest_version_number":  "27",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_tags": map[string]string{
						"tag1": "updated",
						"tag2": "updated",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_tags.tag1":    "updated",
						"template_tags.tag2":    "updated",
						"latest_version_number": "27",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                          name,
					"description":                   name,
					"host_name":                     name,
					"instance_name":                 name,
					"instance_type":                 "ecs.g6.large",
					"internet_charge_type":          "PayByBandwidth",
					"internet_max_bandwidth_in":     "5",
					"internet_max_bandwidth_out":    "0",
					"io_optimized":                  "none",
					"key_pair_name":                 name,
					"ram_role_name":                 name,
					"network_type":                  "vpc",
					"security_enhancement_strategy": "Active",
					"spot_price_limit":              "5",
					"spot_strategy":                 "SpotWithPriceLimit",
					"security_group_ids":            []string{"${alicloud_security_group.default.id}"},
					"resource_group_id":             "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"user_data":                     "xxxxxxx",
					"vswitch_id":                    "${alicloud_vswitch.shareVswitch1.id}",
					"vpc_id":                        "vpc-asdfnbg0as8dfk1nb2",
					"zone_id":                       "cn-hangzhou-i",

					"tags": map[string]string{
						"tag1": "hello",
						"tag2": "world",
					},
					"network_interfaces": []map[string]string{
						{
							"name":              "eth0",
							"description":       "hello1",
							"primary_ip":        "10.0.0.2",
							"security_group_id": CHECKSET,
							"vswitch_id":        CHECKSET,
							"delete_on_release": "true",
						},
					},
					"system_disk": []map[string]interface{}{
						{
							"category":             "cloud_ssd",
							"description":          name,
							"name":                 name,
							"size":                 "40",
							"delete_with_instance": "false",
							"encrypted":            "false",
						},
					},
					"data_disks": []map[string]string{
						{
							"name":                 "disk1",
							"description":          "test1",
							"delete_with_instance": "true",
							"category":             "cloud",
							"encrypted":            "false",
							"performance_level":    "PL0",
							"size":                 "20",
						},
						{
							"name":                 "disk2",
							"description":          "test2",
							"delete_with_instance": "true",
							"category":             "cloud",
							"encrypted":            "false",
							"performance_level":    "PL0",
							"size":                 "20",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                          name,
						"description":                   name,
						"host_name":                     name,
						"instance_name":                 name,
						"key_pair_name":                 name,
						"ram_role_name":                 name,
						"image_id":                      CHECKSET,
						"instance_type":                 CHECKSET,
						"internet_charge_type":          "PayByBandwidth",
						"internet_max_bandwidth_in":     "5",
						"internet_max_bandwidth_out":    "0",
						"io_optimized":                  "none",
						"network_type":                  "vpc",
						"security_enhancement_strategy": "Active",
						"spot_price_limit":              "5",
						"spot_strategy":                 "SpotWithPriceLimit",
						"security_group_ids.#":          "1",
						"resource_group_id":             CHECKSET,
						"user_data":                     "xxxxxxx",
						"vswitch_id":                    CHECKSET,
						"vpc_id":                        CHECKSET,
						"zone_id":                       CHECKSET,
						"tags.%":                        "2",
						"tags.tag1":                     "hello",
						"tags.tag2":                     "world",
						"system_disk.#":                 "1",
						"network_interfaces.#":          "1",
						"data_disks.#":                  "2",
						"latest_version_number":         "28",
						"default_version_number":        "28",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "m-tfacc-placeholder",
					"image_owner_alias":    "marketplace",
					"instance_charge_type": "PostPaid",
					"auto_release_time":    "2026-01-01T12:05:05Z",
					"deployment_set_id":    "ds-tfacc-placeholder",
					"enable_vm_os_config":  "true",
					"password_inherit":     "true",
					"private_ip_address":   "192.168.0.10",
					"version_description":  "tfacc-version-desc",
					"security_group_id":    "sg-tfacc-placeholder",
					"vpc_id":               "vpc-tfacc-placeholder",
					"spot_duration":        "2",
					"system_disk": []map[string]string{
						{
							"category":          "cloud_efficiency",
							"iops":              "100",
							"performance_level": "PL2",
						},
					},
					"data_disks": []map[string]string{
						{
							"snapshot_id": "s-tfacc-placeholder",
						},
					},
					"instance_type": REMOVEKEY,
				}),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "m-tfacc-placeholder",
					"image_owner_alias":    "marketplace",
					"instance_charge_type": "PostPaid",
					"auto_release_time":    "2026-01-01T12:05:05Z",
					"deployment_set_id":    "ds-tfacc-placeholder",
					"enable_vm_os_config":  "true",
					"password_inherit":     "true",
					"private_ip_address":   "192.168.0.10",
					"version_description":  "tfacc-version-desc",
					"security_group_id":    "sg-tfacc-placeholder",
					"vpc_id":               "vpc-tfacc-placeholder",
					"spot_duration":        "2",
					"system_disk": []map[string]string{
						{
							"category":          "cloud_efficiency",
							"iops":              "100",
							"performance_level": "PL2",
						},
					},
					"data_disks": []map[string]string{
						{
							"snapshot_id": "s-tfacc-placeholder",
						},
					},
				}),
				PlanOnly: true,
			},
		},
	})
}

func TestAccAliCloudECSLaunchTemplateBasic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_launch_template.default"
	ra := resourceAttrInit(resourceId, testAccLaunchTemplateCheckMap1)
	serviceFunc := func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testaccLaunchTemplateBasic%v", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceLaunchTemplateConfigDependence1)
	eni := map[string]string{
		"name":              "eth0",
		"description":       "hello1",
		"primary_ip":        "10.0.0.2",
		"security_group_id": "xxxx",
		"vswitch_id":        "xxxxxxx",
		"delete_on_release": "true",
	}
	var securityGroupId, vswitchId string
	var importedInstanceType, importedTrafficMode string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"launch_template_name":          name,
					"description":                   name,
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"host_name":                     name,
					"instance_charge_type":          "PrePaid",
					"instance_name":                 name + ":_.-,[]" + name,
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"internet_charge_type":          "PayByBandwidth",
					"internet_max_bandwidth_in":     "5",
					"internet_max_bandwidth_out":    "5",
					"io_optimized":                  "optimized",
					"key_pair_name":                 name,
					"ram_role_name":                 name,
					"network_type":                  "vpc",
					"security_enhancement_strategy": "Active",
					"spot_price_limit":              "5",
					"spot_strategy":                 "SpotWithPriceLimit",
					"security_group_ids":            []string{"${alicloud_security_group.default.id}"},
					"auto_release_time":             time.Now().Add(10 * time.Hour).Format("2021-12-30T12:05:05Z"),
					"deployment_set_id":             "${alicloud_ecs_deployment_set.default.id}",
					"enable_vm_os_config":           "false",
					"image_owner_alias":             "system",
					"password_inherit":              "false",
					"period":                        "1",
					"private_ip_address":            "172.16.0.10",
					"template_resource_group_id":    "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"version_description":           name,
					"system_disk_category":          "cloud_ssd",
					"system_disk_description":       name,
					"system_disk_name":              name,
					"system_disk_size":              "40",
					"resource_group_id":             "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"userdata":                      "xxxxxxx",
					"vswitch_id":                    "${alicloud_vswitch.shareVswitch1.id}",
					"tags": map[string]string{
						"tag1": "hello",
						"tag2": "world",
					},
					"template_tags": map[string]string{
						"tag1": "hello",
						"tag2": "world",
					},
					"network_interfaces": []map[string]string{eni},
					"data_disks": []map[string]string{
						{
							"name":                 "disk1",
							"description":          "test1",
							"delete_with_instance": "true",
							"category":             "cloud",
							"encrypted":            "false",
							"performance_level":    "PL0",
							"size":                 "20",
						},
						{
							"name":                 "disk2",
							"description":          "test2",
							"delete_with_instance": "true",
							"category":             "cloud",
							"encrypted":            "false",
							"performance_level":    "PL0",
							"size":                 "20",
						},
						{
							"name":              "disk2",
							"description":       "test2",
							"category":          "cloud",
							"performance_level": "PL0",
						},
						{
							"delete_with_instance": "true",
							"encrypted":            "false",
							"size":                 "20",
						},
					},
					"image_options": []map[string]string{
						{
							"login_as_non_root": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"launch_template_name":   name,
						"description":            name,
						"host_name":              name,
						"instance_name":          name + ":_.-,[]" + name,
						"key_pair_name":          name,
						"ram_role_name":          name,
						"auto_release_time":      CHECKSET,
						"deployment_set_id":      CHECKSET,
						"enable_vm_os_config":    CHECKSET,
						"image_owner_alias":      CHECKSET,
						"period":                 "1",
						"private_ip_address":     CHECKSET,
						"version_description":    name,
						"data_disks.#":           "4",
						"network_interfaces.#":   "1",
						"latest_version_number":  "1",
						"default_version_number": "1",
						"image_options.#":        "1",
					}),
					captureLaunchTemplateNetworkFixtureIds(&securityGroupId, &vswitchId),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"data_disks": []map[string]string{
						{
							"name":                 "disk1_update",
							"description":          "test1",
							"delete_with_instance": "true",
							"category":             "cloud",
							"encrypted":            "false",
							"performance_level":    "PL0",
							"size":                 "20",
							"device":               "/dev/xvdb",
						},
						{
							"name":                 "disk2",
							"description":          "test2_update",
							"delete_with_instance": "true",
							"category":             "cloud",
							"encrypted":            "false",
							"performance_level":    "PL0",
							"size":                 "20",
							"device":               "/dev/xvdc",
						},
						{
							"name":              "disk2",
							"description":       "test2",
							"category":          "cloud",
							"performance_level": "PL1",
							"device":            "/dev/xvdd",
						},
						{
							"delete_with_instance": "false",
							"encrypted":            "true",
							"size":                 "30",
							"device":               "/dev/xvde",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"data_disks.#":           "4",
						"latest_version_number":  "2",
						"default_version_number": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"http_endpoint": "enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"http_endpoint":         "enabled",
						"latest_version_number": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"http_tokens": "optional",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"http_tokens":           "optional",
						"latest_version_number": "4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"http_put_response_hop_limit": "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"http_put_response_hop_limit": "3",
						"latest_version_number":       "5",
					}),
					captureLaunchTemplatePostUpdateEniDefaults(resourceId, &importedInstanceType, &importedTrafficMode),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateCheck:        checkLaunchTemplateImportState(eni, &securityGroupId, &vswitchId, "", false, &importedInstanceType, &importedTrafficMode),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_resource_group_id", "network_interfaces"},
			},
		},
	})
}

func TestAccAliCloudECSLaunchTemplateProperties(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_ecs_launch_template.default"
	ra := resourceAttrInit(resourceId, nil)
	serviceFunc := func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testaccLaunchTemplateProps%v", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceLaunchTemplateConfigDependenceNetwork)
	unmanagedEni := map[string]string{
		"name":              "eth0",
		"description":       "hello1",
		"primary_ip":        "172.16.1.5",
		"security_group_id": "${alicloud_security_group.default.id}",
		"vswitch_id":        "${alicloud_vswitch.shareVswitch1.id}",
		"delete_on_release": "true",
	}
	var securityGroupId, vswitchId string
	var importedInstanceType, importedTrafficMode string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"launch_template_name": name,
					"description":          name,
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"network_type":         "vpc",
					"network_interfaces": []map[string]string{
						{
							"name":                           "eth0",
							"description":                    "hello1",
							"primary_ip":                     "172.16.1.5",
							"security_group_id":              "${alicloud_security_group.default.id}",
							"vswitch_id":                     "${alicloud_vswitch.shareVswitch1.id}",
							"delete_on_release":              "true",
							"instance_type":                  "Primary",
							"network_interface_traffic_mode": "Standard",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interfaces.#":  "1",
						"latest_version_number": "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "network_interfaces.*", map[string]string{
						"name":                           "eth0",
						"instance_type":                  "Primary",
						"network_interface_traffic_mode": "Standard",
					}),
					captureLaunchTemplateNetworkFixtureIds(&securityGroupId, &vswitchId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"network_interfaces": []map[string]string{
						{
							"name":                           "eth0",
							"description":                    "hello1",
							"primary_ip":                     "172.16.1.5",
							"security_group_id":              "${alicloud_security_group.default.id}",
							"vswitch_id":                     "${alicloud_vswitch.shareVswitch1.id}",
							"delete_on_release":              "true",
							"instance_type":                  "Secondary",
							"network_interface_traffic_mode": "HighPerformance",
						},
					},
					"security_options": []map[string]string{
						{
							"trusted_system_mode": "vTPM",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interfaces.#":                   "1",
						"security_options.#":                     "1",
						"security_options.0.trusted_system_mode": "vTPM",
						"latest_version_number":                  "2",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "network_interfaces.*", map[string]string{
						"name":                           "eth0",
						"instance_type":                  "Secondary",
						"network_interface_traffic_mode": "HighPerformance",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_options.0.enable_secure_boot"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                            name + "-update",
						"security_options.#":                     "1",
						"security_options.0.trusted_system_mode": "vTPM",
						"latest_version_number":                  "3",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "network_interfaces.*", map[string]string{
						"name":                           "eth0",
						"instance_type":                  "Secondary",
						"network_interface_traffic_mode": "HighPerformance",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_options.0.enable_secure_boot"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"network_interfaces": []map[string]string{unmanagedEni},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interfaces.#":  "1",
						"latest_version_number": "4",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "network_interfaces.*", map[string]string{
						"name": "eth0",
					}),
					captureLaunchTemplatePostUpdateEniDefaults(resourceId, &importedInstanceType, &importedTrafficMode),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateCheck:        checkLaunchTemplateImportState(unmanagedEni, &securityGroupId, &vswitchId, "vTPM", false, &importedInstanceType, &importedTrafficMode),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_options.0.enable_secure_boot", "network_interfaces"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_options": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_options.#":                     "0",
						"security_options.0.trusted_system_mode": REMOVEKEY,
						"latest_version_number":                  "5",
					}),
					captureLaunchTemplatePostUpdateEniDefaults(resourceId, &importedInstanceType, &importedTrafficMode),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateCheck:        checkLaunchTemplateImportState(unmanagedEni, &securityGroupId, &vswitchId, "", false, &importedInstanceType, &importedTrafficMode),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interfaces"},
			},
		},
	})
}

func TestAccAliCloudECSLaunchTemplateSecurityOptions(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_ecs_launch_template.default"
	ra := resourceAttrInit(resourceId, nil)
	serviceFunc := func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testaccLaunchTemplateSecOpt%v", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceLaunchTemplateConfigDependenceNetwork)
	var templateId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"launch_template_name": name,
					"description":          name,
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"network_type":         "vpc",
					"security_options": []map[string]string{
						{
							"enable_secure_boot":  "true",
							"trusted_system_mode": "vTPM",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_options.#":                     "1",
						"security_options.0.enable_secure_boot":  "true",
						"security_options.0.trusted_system_mode": "vTPM",
						"latest_version_number":                  "1",
					}),
					captureLaunchTemplateId(resourceId, &templateId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_options.0.enable_secure_boot"},
			},
			{
				// Updating a versioned field while Secure Boot is enabled must replace the template.
				Config: testAccConfig(map[string]interface{}{
					"description": name + "-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                            name + "-update",
						"security_options.#":                     "1",
						"security_options.0.enable_secure_boot":  "true",
						"security_options.0.trusted_system_mode": "vTPM",
						"latest_version_number":                  "1",
					}),
					checkLaunchTemplateReplaced(resourceId, &templateId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_options.0.enable_secure_boot"},
			},
			{
				// Disabling enable_secure_boot replaces the template.
				Config: testAccConfig(map[string]interface{}{
					"security_options": []map[string]string{
						{
							"enable_secure_boot":  "false",
							"trusted_system_mode": "vTPM",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_options.#":                     "1",
						"security_options.0.enable_secure_boot":  "false",
						"security_options.0.trusted_system_mode": "vTPM",
						"latest_version_number":                  "1",
					}),
					checkLaunchTemplateReplaced(resourceId, &templateId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_options.0.enable_secure_boot"},
			},
			{
				// With Secure Boot disabled a versioned update stays in place and creates a new version.
				Config: testAccConfig(map[string]interface{}{
					"description": name + "-update2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                            name + "-update2",
						"security_options.#":                     "1",
						"security_options.0.enable_secure_boot":  "false",
						"security_options.0.trusted_system_mode": "vTPM",
						"latest_version_number":                  "2",
					}),
					checkLaunchTemplateNotReplaced(resourceId, &templateId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_options.0.enable_secure_boot"},
			},
			{
				// Enabling enable_secure_boot replaces the template.
				Config: testAccConfig(map[string]interface{}{
					"security_options": []map[string]string{
						{
							"enable_secure_boot":  "true",
							"trusted_system_mode": "vTPM",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_options.#":                     "1",
						"security_options.0.enable_secure_boot":  "true",
						"security_options.0.trusted_system_mode": "vTPM",
						"latest_version_number":                  "1",
					}),
					checkLaunchTemplateReplaced(resourceId, &templateId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_options.0.enable_secure_boot"},
			},
			{
				// Adding a nested versioned block while Secure Boot is enabled must replace the template.
				Config: testAccConfig(map[string]interface{}{
					"network_interfaces": []map[string]string{
						{
							"name":                           "eth0",
							"description":                    "hello1",
							"security_group_id":              "${alicloud_security_group.default.id}",
							"vswitch_id":                     "${alicloud_vswitch.shareVswitch1.id}",
							"delete_on_release":              "true",
							"instance_type":                  "Primary",
							"network_interface_traffic_mode": "Standard",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interfaces.#":                   "1",
						"security_options.#":                     "1",
						"security_options.0.enable_secure_boot":  "true",
						"security_options.0.trusted_system_mode": "vTPM",
						"latest_version_number":                  "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "network_interfaces.*", map[string]string{
						"name":                           "eth0",
						"instance_type":                  "Primary",
						"network_interface_traffic_mode": "Standard",
					}),
					checkLaunchTemplateReplaced(resourceId, &templateId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_options.0.enable_secure_boot"},
			},
			{
				// Updating nested block fields with the same cardinality while Secure Boot is
				// enabled must also replace the template instead of creating a version without Secure Boot.
				Config: testAccConfig(map[string]interface{}{
					"network_interfaces": []map[string]string{
						{
							"name":                           "eth0",
							"description":                    "hello1",
							"security_group_id":              "${alicloud_security_group.default.id}",
							"vswitch_id":                     "${alicloud_vswitch.shareVswitch1.id}",
							"delete_on_release":              "true",
							"instance_type":                  "Secondary",
							"network_interface_traffic_mode": "HighPerformance",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interfaces.#":                   "1",
						"security_options.#":                     "1",
						"security_options.0.enable_secure_boot":  "true",
						"security_options.0.trusted_system_mode": "vTPM",
						"latest_version_number":                  "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "network_interfaces.*", map[string]string{
						"name":                           "eth0",
						"instance_type":                  "Secondary",
						"network_interface_traffic_mode": "HighPerformance",
					}),
					checkLaunchTemplateReplaced(resourceId, &templateId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_options.0.enable_secure_boot"},
			},
			{
				// Removing the block while Secure Boot is enabled replaces the template as well.
				Config: testAccConfig(map[string]interface{}{
					"security_options": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_options.#":                     "0",
						"security_options.0.enable_secure_boot":  REMOVEKEY,
						"security_options.0.trusted_system_mode": REMOVEKEY,
						"latest_version_number":                  "1",
					}),
					checkLaunchTemplateReplaced(resourceId, &templateId),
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

func TestAccAliCloudECSLaunchTemplateSecurityOptionsWriteOnly(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_launch_template.default"
	ra := resourceAttrInit(resourceId, nil)
	serviceFunc := func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testaccLaunchTemplateSecOptWO%v", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceLaunchTemplateConfigDependenceNetwork)
	var templateId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"launch_template_name": name,
					"description":          name,
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"network_type":         "vpc",
					"security_options": []map[string]string{
						{
							"enable_secure_boot": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_options.#":                    "1",
						"security_options.0.enable_secure_boot": "true",
						"latest_version_number":                 "1",
					}),
					captureLaunchTemplateId(resourceId, &templateId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// Only the unreadable Secure Boot value and its otherwise empty parent block are ignored.
				ImportStateVerifyIgnore: []string{"security_options"},
			},
			{
				// Changing enable_secure_boot replaces the template instead of creating a version without Secure Boot.
				Config: testAccConfig(map[string]interface{}{
					"security_options": []map[string]string{
						{
							"enable_secure_boot": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_options.#":                    "1",
						"security_options.0.enable_secure_boot": "false",
						"latest_version_number":                 "1",
					}),
					checkLaunchTemplateReplaced(resourceId, &templateId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// Only the unreadable Secure Boot value and its otherwise empty parent block are ignored.
				ImportStateVerifyIgnore: []string{"security_options"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                           name + "-update",
						"security_options.#":                    "1",
						"security_options.0.enable_secure_boot": "false",
						"latest_version_number":                 "2",
					}),
					checkLaunchTemplateNotReplaced(resourceId, &templateId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// Only the unreadable Secure Boot value and its otherwise empty parent block are ignored.
				ImportStateVerifyIgnore: []string{"security_options"},
			},
		},
	})
}

// ImportStateCheck proves the out-of-band values are restored before
// ImportStateVerifyIgnore excludes their intentional managed-state differences.
func TestAccAliCloudECSLaunchTemplateReadStability(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_launch_template.default"
	ra := resourceAttrInit(resourceId, nil)
	serviceFunc := func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testaccLaunchTemplateReadStability%v", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceLaunchTemplateConfigDependenceNetwork)
	eni := map[string]string{
		"name":                           "eth0",
		"description":                    "hello1",
		"primary_ip":                     "172.16.1.5",
		"instance_type":                  "Primary",
		"network_interface_traffic_mode": "Standard",
	}
	var securityGroupId, vswitchId string
	var postUpdateInstanceType, postUpdateTrafficMode string
	config := func() map[string]interface{} {
		return map[string]interface{}{
			"launch_template_name": name,
			"description":          name,
			"image_id":             "${data.alicloud_images.default.images.0.id}",
			"network_type":         "vpc",
			"network_interfaces": []map[string]string{
				{
					"name":              "eth0",
					"description":       "hello1",
					"primary_ip":        "172.16.1.5",
					"security_group_id": "${alicloud_security_group.default.id}",
					"vswitch_id":        "${alicloud_vswitch.shareVswitch1.id}",
					"delete_on_release": "true",
				},
			},
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// Create a template without security_options and without the ENI
				// instance_type/network_interface_traffic_mode fields, then create a
				// version carrying those values out of band.
				Config: testAccConfig(config()),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interfaces.#":  "1",
						"latest_version_number": "1",
					}),
					captureLaunchTemplateNetworkFixtureIds(&securityGroupId, &vswitchId),
					createLaunchTemplateVersionOutOfBand(resourceId, eni, "vTPM"),
					checkLaunchTemplateNoInjectedOptionalFields(resourceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateCheck:  checkLaunchTemplateImportState(eni, &securityGroupId, &vswitchId, "vTPM", true, &postUpdateInstanceType, &postUpdateTrafficMode),
				ImportStateVerify: true,
				// The out-of-band version intentionally advances latest_version_number before the first Import.
				ImportStateVerifyIgnore: []string{"network_interfaces", "security_options", "latest_version_number"},
			},
			{
				// Refresh reads the out-of-band version; Read must not inject the
				// unconfigured fields or security_options block into state, so the
				// plan stays empty.
				Config: testAccConfig(config()),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interfaces.#":  "1",
						"latest_version_number": "2",
					}),
					checkLaunchTemplateNoInjectedOptionalFields(resourceId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateCheck:        checkLaunchTemplateImportState(eni, &securityGroupId, &vswitchId, "vTPM", true, &postUpdateInstanceType, &postUpdateTrafficMode),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interfaces", "security_options"},
			},
			{
				// Updating another field converges without injecting the unmanaged
				// out-of-band fields into state.
				Config: testAccConfig(map[string]interface{}{
					"description": name + "-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":           name + "-update",
						"latest_version_number": "3",
					}),
					checkLaunchTemplateNoInjectedOptionalFields(resourceId),
					captureLaunchTemplatePostUpdateEniDefaults(resourceId, &postUpdateInstanceType, &postUpdateTrafficMode),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateCheck:        checkLaunchTemplateImportState(eni, &securityGroupId, &vswitchId, "", false, &postUpdateInstanceType, &postUpdateTrafficMode),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interfaces", "security_options"},
			},
		},
	})
}

func TestAccAliCloudECSLaunchTemplateBasic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_launch_template.default"
	ra := resourceAttrInit(resourceId, testAccLaunchTemplateCheckMap1)
	serviceFunc := func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testaccLaunchTemplateBasic%v", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceLaunchTemplateConfigDependence1)
	eni := map[string]string{
		"name":              "eth0",
		"description":       "hello1",
		"primary_ip":        "10.0.0.2",
		"security_group_id": "xxxx",
		"vswitch_id":        "xxxxxxx",
		"delete_on_release": "true",
	}
	var securityGroupId, vswitchId string
	var importedInstanceType, importedTrafficMode string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":                    "true",
					"auto_renew_period":             "1",
					"launch_template_name":          name,
					"description":                   name,
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"host_name":                     name,
					"instance_charge_type":          "PrePaid",
					"instance_name":                 name,
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"internet_charge_type":          "PayByBandwidth",
					"internet_max_bandwidth_in":     "5",
					"internet_max_bandwidth_out":    "5",
					"io_optimized":                  "optimized",
					"key_pair_name":                 name,
					"ram_role_name":                 name,
					"network_type":                  "vpc",
					"security_enhancement_strategy": "Active",
					"spot_price_limit":              "5",
					"spot_strategy":                 "SpotWithPriceLimit",
					"security_group_ids":            []string{"${alicloud_security_group.default.id}"},
					"auto_release_time":             time.Now().Add(10 * time.Hour).Format("2021-12-30T12:05:05Z"),
					"deployment_set_id":             "${alicloud_ecs_deployment_set.default.id}",
					"enable_vm_os_config":           "false",
					"image_owner_alias":             "system",
					"password_inherit":              "false",
					"period":                        "1",
					"period_unit":                   "Month",
					"private_ip_address":            "172.16.0.10",
					"template_resource_group_id":    "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"version_description":           name,
					"system_disk_category":          "cloud_ssd",
					"system_disk_description":       name,
					"system_disk_name":              name,
					"system_disk_size":              "40",
					"resource_group_id":             "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"userdata":                      "xxxxxxx",
					"http_endpoint":                 "enabled",
					"http_tokens":                   "optional",
					"http_put_response_hop_limit":   "3",
					"vswitch_id":                    "${alicloud_vswitch.shareVswitch1.id}",
					"tags": map[string]string{
						"tag1": "hello",
						"tag2": "world",
					},
					"template_tags": map[string]string{
						"tag1": "hello",
						"tag2": "world",
					},
					"network_interfaces": []map[string]string{eni},
					"data_disks": []map[string]string{
						{
							"name":                 "disk1",
							"description":          "test1",
							"delete_with_instance": "true",
							"category":             "cloud",
							"encrypted":            "false",
							"performance_level":    "PL0",
							"size":                 "20",
							"device":               "/dev/xvdb",
						},
						{
							"name":                 "disk2",
							"description":          "test2",
							"delete_with_instance": "true",
							"category":             "cloud",
							"encrypted":            "false",
							"performance_level":    "PL0",
							"size":                 "20",
							"device":               "/dev/xvdc",
						},
						{
							"name":              "disk2",
							"description":       "test2",
							"category":          "cloud",
							"performance_level": "PL0",
							"device":            "/dev/xvdd",
						},
						{
							"delete_with_instance": "true",
							"encrypted":            "false",
							"size":                 "20",
							"device":               "/dev/xvde",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"launch_template_name":        name,
						"description":                 name,
						"host_name":                   name,
						"instance_name":               name,
						"key_pair_name":               name,
						"ram_role_name":               name,
						"auto_release_time":           CHECKSET,
						"deployment_set_id":           CHECKSET,
						"enable_vm_os_config":         CHECKSET,
						"image_owner_alias":           CHECKSET,
						"period":                      "1",
						"private_ip_address":          CHECKSET,
						"version_description":         name,
						"http_endpoint":               "enabled",
						"http_tokens":                 "optional",
						"http_put_response_hop_limit": "3",
						"data_disks.#":                "4",
						"network_interfaces.#":        "1",
						"latest_version_number":       "1",
						"default_version_number":      "1",
					}),
					captureLaunchTemplateNetworkFixtureIds(&securityGroupId, &vswitchId),
					captureLaunchTemplatePostUpdateEniDefaults(resourceId, &importedInstanceType, &importedTrafficMode),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateCheck:        checkLaunchTemplateImportState(eni, &securityGroupId, &vswitchId, "", false, &importedInstanceType, &importedTrafficMode),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_resource_group_id", "data_disks", "network_interfaces"},
			},
		},
	})
}

func TestAccAliCloudECSLaunchTemplateMulti(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_launch_template.default.4"
	ra := resourceAttrInit(resourceId, testAccLaunchTemplateCheckMap)
	serviceFunc := func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testaccLaunchTemplateMulti%v", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceLaunchTemplateConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"count":                         "5",
					"name":                          name + "${count.index}",
					"description":                   name,
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"host_name":                     name,
					"instance_charge_type":          "PrePaid",
					"instance_name":                 name,
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"internet_charge_type":          "PayByBandwidth",
					"internet_max_bandwidth_in":     "5",
					"internet_max_bandwidth_out":    "0",
					"io_optimized":                  "optimized",
					"key_pair_name":                 name,
					"ram_role_name":                 name,
					"network_type":                  "vpc",
					"security_enhancement_strategy": "Active",
					"spot_price_limit":              "5",
					"spot_strategy":                 "SpotWithPriceLimit",
					"security_group_ids":            []string{"${alicloud_security_group.default.id}", "${alicloud_security_group.update.id}"},
					"system_disk": []map[string]interface{}{
						{
							"category":             "cloud_ssd",
							"description":          name,
							"name":                 name,
							"size":                 "40",
							"delete_with_instance": "false",
							"encrypted":            "true",
							"kms_key_id":           "${local.kms_key_id}",
						},
					},
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"user_data":         "xxxxxxxxxxxxxx",
					"vswitch_id":        "${alicloud_vswitch.shareVswitch1.id}",
					"vpc_id":            "${alicloud_vpc.shareVPC.id}",
					"zone_id":           "cn-hangzhou-i",
					"tags": map[string]string{
						"tag1": "hello",
						"tag2": "world",
					},
					"network_interfaces": []map[string]string{
						{
							"name":              "eth0",
							"description":       "hello1",
							"primary_ip":        "10.0.0.2",
							"security_group_id": "xxxx",
							"vswitch_id":        "xxxxxxx",
						},
					},
					"data_disks": []map[string]string{
						{
							"name":        "disk1",
							"description": "test1",
						},
						{
							"name":        "disk2",
							"description": "test2",
							"kms_key_id":  "${local.kms_key_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                   name + "4",
						"description":            name,
						"host_name":              name,
						"instance_name":          name,
						"key_pair_name":          name,
						"ram_role_name":          name,
						"security_group_ids.#":   "2",
						"network_interfaces.#":   "1",
						"latest_version_number":  "1",
						"default_version_number": "1",
					}),
				),
			},
		},
	})
}

// TestAccAliCloudECSLaunchTemplateSystemDiskEncryptedPreserved reproduces
// https://github.com/aliyun/terraform-provider-alicloud/issues/11594: when the
// system_disk block is left unchanged while another attribute (description) is
// updated, CreateLaunchTemplateVersion must still carry SystemDisk.Encrypted and
// SystemDisk.KMSKeyId, otherwise the new template version drops disk encryption
// and ESS-created instances get an unencrypted system disk.
func TestAccAliCloudECSLaunchTemplateSystemDiskEncryptedPreserved(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_launch_template.default"
	serviceFunc := func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccLaunchTemplateEnc%v", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceLaunchTemplateConfigDependence)
	systemDiskEncryptedChecks := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(resourceId, "system_disk.#", "1"),
		resource.TestCheckResourceAttr(resourceId, "system_disk.0.encrypted", "true"),
		resource.TestCheckResourceAttrSet(resourceId, "system_disk.0.kms_key_id"),
	)
	commonConfig := func(description string) map[string]interface{} {
		return map[string]interface{}{
			"name":               name,
			"description":        description,
			"image_id":           "${data.alicloud_images.default.images.0.id}",
			"instance_type":      "${data.alicloud_instance_types.default.instance_types.0.id}",
			"network_type":       "vpc",
			"security_group_ids": []string{"${alicloud_security_group.default.id}"},
			"system_disk": []map[string]interface{}{
				{
					"category":             "cloud_ssd",
					"size":                 "40",
					"delete_with_instance": "false",
					"encrypted":            "true",
					"kms_key_id":           "${local.kms_key_id}",
				},
			},
			"vswitch_id": "${alicloud_vswitch.shareVswitch1.id}",
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rc.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(commonConfig(name)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "latest_version_number", "1"),
					systemDiskEncryptedChecks,
				),
			},
			{
				// description changes while the system_disk block is unchanged, so the
				// Update else branch runs and must preserve Encrypted/KMSKeyId on the
				// new template version.
				Config: testAccConfig(commonConfig(name + "-update")),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "latest_version_number", "2"),
					systemDiskEncryptedChecks,
				),
			},
		},
	})
}

var testAccLaunchTemplateCheckMap = map[string]string{
	"image_id":                      CHECKSET,
	"instance_charge_type":          "PrePaid",
	"instance_type":                 CHECKSET,
	"internet_charge_type":          "PayByBandwidth",
	"internet_max_bandwidth_in":     "5",
	"internet_max_bandwidth_out":    "0",
	"io_optimized":                  "optimized",
	"network_type":                  "vpc",
	"security_enhancement_strategy": "Active",
	"spot_price_limit":              "5",
	"spot_strategy":                 "SpotWithPriceLimit",
	"security_group_ids.#":          "1",
	"system_disk.#":                 "1",
	"resource_group_id":             CHECKSET,
	"userdata":                      CHECKSET,
	"vswitch_id":                    CHECKSET,
	"vpc_id":                        CHECKSET,
	"zone_id":                       CHECKSET,
	"data_disks.#":                  "2",
}

var testAccLaunchTemplateCheckMap1 = map[string]string{
	"image_id":                      CHECKSET,
	"instance_charge_type":          "PrePaid",
	"instance_type":                 CHECKSET,
	"internet_charge_type":          "PayByBandwidth",
	"internet_max_bandwidth_in":     "5",
	"internet_max_bandwidth_out":    "5",
	"io_optimized":                  "optimized",
	"network_type":                  "vpc",
	"security_enhancement_strategy": "Active",
	"spot_price_limit":              "5",
	"spot_strategy":                 "SpotWithPriceLimit",
	"security_group_ids.#":          "1",
	"system_disk.#":                 "1",
	"resource_group_id":             CHECKSET,
	"userdata":                      CHECKSET,
	"vswitch_id":                    CHECKSET,
	"network_interfaces.#":          "1",
	"data_disks.#":                  "2",
}

func resourceLaunchTemplateConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}
data "alicloud_instance_types" "default" {
  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
}
data "alicloud_images" "default" {
  name_regex  = "^ubuntu"
  most_recent = true
  owners      = "system"
}
data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_vpc" "shareVPC" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "shareVswitch1" {
  vpc_id     = alicloud_vpc.shareVPC.id
  zone_id    = data.alicloud_zones.default.zones.0.id
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_vswitch" "shareVswitch2" {
  vpc_id     = alicloud_vpc.shareVPC.id
  zone_id    = data.alicloud_zones.default.zones.1.id
  cidr_block = "172.16.2.0/24"
}

resource "alicloud_security_group" "default" {
  security_group_name = "${var.name}"
  vpc_id              = "${data.alicloud_vpcs.default.ids.0}"
}
resource "alicloud_security_group" "update" {
  security_group_name = "${var.name}1"
  vpc_id              = "${data.alicloud_vpcs.default.ids.0}"
}

resource "alicloud_resource_manager_resource_group" "test" {
  resource_group_name = var.name
  display_name        = var.name
}
`, name) + testAccKMSKeyConfig
}

func resourceLaunchTemplateConfigDependenceNetwork(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

data "alicloud_images" "default" {
  name_regex  = "^ubuntu"
  most_recent = true
  owners      = "system"
}

resource "alicloud_vpc" "shareVPC" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "shareVswitch1" {
  vpc_id     = alicloud_vpc.shareVPC.id
  zone_id    = data.alicloud_zones.default.zones.0.id
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.shareVPC.id
}
`, name)
}

func resourceLaunchTemplateConfigDependence1(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

data "alicloud_instance_types" "default" {
  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
}

data "alicloud_images" "default" {
  name_regex  = "^ubuntu"
  most_recent = true
  owners      = "system"
}
data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_vpc" "shareVPC" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "shareVswitch1" {
  vpc_id     = alicloud_vpc.shareVPC.id
  zone_id    = data.alicloud_zones.default.zones.0.id
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_vswitch" "shareVswitch2" {
  vpc_id     = alicloud_vpc.shareVPC.id
  zone_id    = data.alicloud_zones.default.zones.1.id
  cidr_block = "172.16.2.0/24"
}

resource "alicloud_resource_manager_resource_group" "test" {
  resource_group_name = var.name
  display_name        = var.name
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = "${data.alicloud_vpcs.default.ids.0}"
}

resource "alicloud_security_group" "update" {
  name   = "${var.name}1"
  vpc_id = "${data.alicloud_vpcs.default.ids.0}"
}

resource "alicloud_ecs_deployment_set" "default" {
  strategy            = "Availability"
  domain              = "Default"
  granularity         = "Host"
  deployment_set_name = var.name
  description         = var.name
}
`, name)
}
