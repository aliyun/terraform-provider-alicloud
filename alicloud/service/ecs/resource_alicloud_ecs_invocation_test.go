package ecs_test

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"

	"encoding/base64"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	tfstate "github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudECSInvocation_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_invocation.default"
	ra := resourceAttrInit(resourceId, AliCloudECSInvocationMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsInvocation")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsinvocation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudECSInvocationBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id": []string{"${alicloud_instance.default.id}"},
					"command_id":  "${alicloud_ecs_command.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id.#": "1",
						"command_id":    CHECKSET,
						"working_dir":   "/root",
					}),
					checkIndependentIdenticalInvocations,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"windows_password_name", "resource_tag", "resource_group_id"},
			},
		},
	})
}

func TestAccAliCloudECSInvocation_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_invocation.default"
	ra := resourceAttrInit(resourceId, AliCloudECSInvocationMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsInvocation")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsinvocation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudECSInvocationBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id": []string{"${alicloud_instance.default.id}"},
					"command_id":  "${alicloud_ecs_command.default.id}",
					"repeat_mode": "Period",
					"timed":       "true",
					"frequency":   "0 15 10 ? * *",
					"parameters": map[string]string{
						"name": "exampleName",
					},
					"username":              "root",
					"windows_password_name": "axtSecretPassword",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id.#":   "1",
						"command_id":      CHECKSET,
						"repeat_mode":     "Period",
						"timed":           "true",
						"frequency":       "0 15 10 ? * *",
						"parameters.%":    "1",
						"parameters.name": "exampleName",
						"username":        "root",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"windows_password_name", "resource_tag", "resource_group_id"},
			},
		},
	})
}

func TestAccAliCloudECSInvocation_basic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_invocation.default"
	ra := resourceAttrInit(resourceId, AliCloudECSInvocationMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsInvocation")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsinvocation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudECSInvocationBasicDependence2)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_tag": []map[string]interface{}{
						{
							"key":   "InvocationTest",
							"value": name,
						},
					},
					"command_id": "${alicloud_ecs_command.default.id}",
					"depends_on": []string{"alicloud_instance.default"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id.#": "1",
						"command_id":    CHECKSET,
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "resource_tag.*", map[string]string{
						"key":   "InvocationTest",
						"value": name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"windows_password_name", "resource_tag", "resource_group_id"},
			},
		},
	})
}

func TestAccAliCloudECSInvocation_fieldCoverage(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_invocation.default"
	ra := resourceAttrInit(resourceId, AliCloudECSInvocationMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsInvocation")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsinvocation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudECSInvocationBasicDependence3)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":         []string{"${alicloud_instance.default.id}"},
					"command_id":          "${alicloud_ecs_command.default.id}",
					"resource_group_id":   "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"oss_output_delivery": "oss://${alicloud_oss_bucket.default.bucket}/output",
					"working_dir":         "/tmp",
					"repeat_mode":         "Period",
					"timed":               "true",
					"frequency":           "0 15 10 ? * *",
					"parameters": map[string]string{
						"name": "exampleName",
					},
					"username":              "root",
					"windows_password_name": "axtSecretPassword",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id.#":       "1",
						"command_id":          CHECKSET,
						"resource_group_id":   CHECKSET,
						"oss_output_delivery": fmt.Sprintf("oss://%s/output", name),
						"working_dir":         "/tmp",
						"repeat_mode":         "Period",
						"parameters.%":        "1",
						"parameters.name":     "exampleName",
						"username":            "root",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"windows_password_name", "resource_tag", "resource_group_id"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "",
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("resource_group_id must not be empty"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": REMOVEKEY,
					}),
					resource.TestCheckNoResourceAttr(resourceId, "resource_group_id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"windows_password_name", "resource_tag", "resource_group_id"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"oss_output_delivery": "",
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("oss_output_delivery must not be empty"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"oss_output_delivery": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"oss_output_delivery": fmt.Sprintf("oss://%s/output", name),
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"windows_password_name", "resource_tag", "resource_group_id"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"working_dir": "",
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("working_dir must not be empty"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"working_dir": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"working_dir": "/tmp",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"windows_password_name", "resource_tag", "resource_group_id"},
			},
		},
	})
}

func TestAccAliCloudECSInvocation_runtimeEffects(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_invocation.default"
	ra := resourceAttrInit(resourceId, AliCloudECSInvocationMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsInvocation")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsinvocation%d", acctest.DefaultRegionToTest, rand)
	workingDir := "/tmp"
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudECSInvocationRuntimeEffectsDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":         []string{"${alicloud_instance.default.id}"},
					"command_id":          "${alicloud_ecs_command.default.id}",
					"oss_output_delivery": "oss://${alicloud_oss_bucket.default.bucket}/${var.name}",
					"working_dir":         workingDir,
					"repeat_mode":         "Once",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id.#":       "1",
						"command_id":          CHECKSET,
						"oss_output_delivery": fmt.Sprintf("oss://%s/%s", name, name),
						"working_dir":         workingDir,
						"repeat_mode":         "Once",
						"status":              "Success",
					}),
					resource.TestCheckResourceAttr("data.alicloud_ecs_invocations.default", "invocations.0.invoke_instances.0.invocation_status", "Success"),
					resource.TestCheckResourceAttr("data.alicloud_ecs_invocations.default", "invocations.0.invoke_instances.0.exit_code", "0"),
					resource.TestCheckResourceAttrWith("data.alicloud_ecs_invocations.default", "invocations.0.invoke_instances.0.output", func(output string) error {
						return validateEcsInvocationOutput(output, name, workingDir)
					}),
					checkEcsInvocationOssOutputDelivery(resourceId, name, workingDir, fmt.Sprintf("oss://%s/%s", name, name)),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"windows_password_name", "resource_tag", "resource_group_id"},
			},
		},
	})
}

func waitForEcsInvocationOssOutput(service *ecs.Service, invokeId string, timeout time.Duration) (map[string]interface{}, error) {
	deadline := time.Now().Add(timeout)
	var lastStatus string
	for {
		object, err := service.DescribeEcsInvocation(invokeId)
		if err != nil {
			return nil, err
		}
		instance, ok := firstEcsInvocationInstance(object)
		if ok {
			lastStatus = fmt.Sprint(instance["OssOutputStatus"])
			switch lastStatus {
			case "Finished":
				if fmt.Sprint(instance["OssOutputUri"]) == "" {
					return nil, fmt.Errorf("invocation %s reported OssOutputStatus=Finished with an empty OssOutputUri", invokeId)
				}
				if exitCode, ok := instance["ExitCode"]; ok && exitCode != nil && fmt.Sprint(exitCode) != "0" {
					return nil, fmt.Errorf("invocation %s finished with exit code %s", invokeId, fmt.Sprint(exitCode))
				}
				return instance, nil
			case "Failed":
				return nil, fmt.Errorf("invocation %s OSS output delivery failed: code=%s info=%s", invokeId, fmt.Sprint(instance["OssOutputErrorCode"]), fmt.Sprint(instance["OssOutputErrorInfo"]))
			}
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("invocation %s OSS output delivery did not finish within %s (last status %q)", invokeId, timeout, lastStatus)
		}
		time.Sleep(5 * time.Second)
	}
}

func firstEcsInvocationInstance(object map[string]interface{}) (map[string]interface{}, bool) {
	invokeInstances, ok := object["InvokeInstances"].(map[string]interface{})
	if !ok {
		return nil, false
	}
	instances, ok := invokeInstances["InvokeInstance"].([]interface{})
	if !ok || len(instances) == 0 {
		return nil, false
	}
	instance, ok := instances[0].(map[string]interface{})
	return instance, ok
}

func parseOssObjectUri(uri string) (string, string, error) {
	if !strings.HasPrefix(uri, "oss://") {
		return "", "", fmt.Errorf("unexpected OSS output URI %q", uri)
	}
	parts := strings.SplitN(strings.TrimPrefix(uri, "oss://"), "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("unexpected OSS output URI %q", uri)
	}
	return parts[0], parts[1], nil
}

func validateEcsInvocationOutput(output, marker, workingDir string) error {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 2 || strings.TrimSpace(lines[0]) != marker || strings.TrimSpace(lines[1]) != workingDir {
		return fmt.Errorf("command output %q does not report marker %q and working directory %q", output, marker, workingDir)
	}
	return nil
}

func checkEcsInvocationOssOutputDelivery(resourceId, marker, workingDir, expectedUriPrefix string) resource.TestCheckFunc {
	return func(state *tfstate.State) error {
		rs, ok := state.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s is missing from state", resourceId)
		}
		aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
		instance, err := waitForEcsInvocationOssOutput(ecs.NewService(aliyunClient), rs.Primary.ID, 3*time.Minute)
		if err != nil {
			return err
		}
		uri := fmt.Sprint(instance["OssOutputUri"])
		if !strings.HasPrefix(uri, expectedUriPrefix+"/") {
			return fmt.Errorf("OSS output URI %q is outside configured prefix %q", uri, expectedUriPrefix)
		}
		bucketName, objectKey, err := parseOssObjectUri(uri)
		if err != nil {
			return err
		}
		raw, err := aliyunClient.WithOssBucketByName(bucketName, func(bucket *oss.Bucket) (interface{}, error) {
			reader, err := bucket.GetObject(objectKey)
			if err != nil {
				return nil, err
			}
			defer reader.Close()
			content, err := io.ReadAll(reader)
			if err != nil {
				return nil, err
			}
			return string(content), nil
		})
		if err != nil {
			return fmt.Errorf("read delivered OSS object %s: %s", uri, err)
		}
		content, _ := raw.(string)
		if !ossOutputContains(content, marker, workingDir) {
			return fmt.Errorf("delivered OSS object %s content %q does not contain marker %q and working directory %q", uri, content, marker, workingDir)
		}
		return nil
	}
}

func ossOutputContains(content, marker, workingDir string) bool {
	if strings.Contains(content, marker) && strings.Contains(content, workingDir) {
		return true
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(content))
	if err != nil {
		return false
	}
	return strings.Contains(string(decoded), marker) && strings.Contains(string(decoded), workingDir)
}

func TestAccAliCloudECSInvocation_instanceIDReorder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_invocation.default"
	ra := resourceAttrInit(resourceId, AliCloudECSInvocationMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsInvocation")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsinvocation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudECSInvocationBasicDependence4)
	var firstCreateInstanceIDs []string
	var appliedInstanceIDs []string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id": []string{"${alicloud_instance.default.id}", "${alicloud_instance.default2.id}"},
					"command_id":  "${alicloud_ecs_command.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id.#": "2",
						"command_id":    CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "instance_id.0", "alicloud_instance.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "instance_id.1", "alicloud_instance.default2", "id"),
					func(state *tfstate.State) error {
						res := state.RootModule().Resources[resourceId]
						if res == nil || res.Primary == nil {
							return fmt.Errorf("resource %s is missing from state", resourceId)
						}
						firstCreateInstanceIDs = []string{
							res.Primary.Attributes["instance_id.0"],
							res.Primary.Attributes["instance_id.1"],
						}
						return nil
					},
				),
			},
			{
				// Import the resource created by the first Create, before any
				// replacement; Read keeps the API order, so compare the
				// imported instance set without relying on element order.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: false,
				ImportStateCheck: func(states []*tfstate.InstanceState) error {
					return checkInvocationImportInstanceState(states, firstCreateInstanceIDs)
				},
			},
			{
				// Reapplying the unchanged configuration refreshes from the API;
				// the read path must normalize the returned order to the
				// configured order so no replacement is proposed.
				Config: testAccConfig(map[string]interface{}{}),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id": []string{"${alicloud_instance.default2.id}", "${alicloud_instance.default.id}"},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id": []string{"${alicloud_instance.default2.id}", "${alicloud_instance.default.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "instance_id.0", "alicloud_instance.default2", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "instance_id.1", "alicloud_instance.default", "id"),
					func(state *tfstate.State) error {
						res := state.RootModule().Resources[resourceId]
						if res == nil || res.Primary == nil {
							return fmt.Errorf("resource %s is missing from state", resourceId)
						}
						appliedInstanceIDs = []string{
							res.Primary.Attributes["instance_id.0"],
							res.Primary.Attributes["instance_id.1"],
						}
						return nil
					},
				),
			},
			{
				// Import has no configured reference order, so Read keeps the API
				// order; verify the imported instance set without relying on
				// element order.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: false,
				ImportStateCheck: func(states []*tfstate.InstanceState) error {
					return checkInvocationImportInstanceState(states, appliedInstanceIDs)
				},
			},
		},
	})
}

func checkInvocationImportInstanceState(states []*tfstate.InstanceState, expectedInstanceIDs []string) error {
	if len(states) != 1 || states[0] == nil {
		return fmt.Errorf("expected one imported state, got %d", len(states))
	}
	imported := states[0]
	if imported.ID == "" {
		return fmt.Errorf("imported invocation ID is empty")
	}
	if imported.Attributes["command_id"] == "" {
		return fmt.Errorf("imported command_id is empty")
	}
	if imported.Attributes["instance_id.#"] != fmt.Sprintf("%d", len(expectedInstanceIDs)) {
		return fmt.Errorf("imported instance_id count = %s, want %d", imported.Attributes["instance_id.#"], len(expectedInstanceIDs))
	}
	got := map[string]bool{}
	for index := 0; index < len(expectedInstanceIDs); index++ {
		got[imported.Attributes[fmt.Sprintf("instance_id.%d", index)]] = true
	}
	want := map[string]bool{}
	for _, instanceID := range expectedInstanceIDs {
		want[instanceID] = true
	}
	if len(want) != len(expectedInstanceIDs) || !reflect.DeepEqual(got, want) {
		return fmt.Errorf("imported instance_id set = %v, want %v", got, want)
	}
	return nil
}

func TestAccAliCloudECSInvocation_instanceTagSwitch(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_invocation.default"
	ra := resourceAttrInit(resourceId, AliCloudECSInvocationMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsInvocation")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsinvocation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudECSInvocationBasicDependence2)
	var firstInvocationID string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_tag": []map[string]interface{}{
						{
							"key":   "InvocationTest",
							"value": name,
						},
					},
					"command_id": "${alicloud_ecs_command.default.id}",
					"depends_on": []string{"alicloud_instance.default"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id.#": "1",
						"command_id":    CHECKSET,
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "resource_tag.*", map[string]string{
						"key":   "InvocationTest",
						"value": name,
					}),
					func(state *tfstate.State) error {
						res := state.RootModule().Resources[resourceId]
						if res == nil || res.Primary == nil {
							return fmt.Errorf("resource %s is missing from state", resourceId)
						}
						firstInvocationID = res.Primary.ID
						if firstInvocationID == "" {
							return fmt.Errorf("first invocation identity must be non-empty")
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"windows_password_name", "resource_tag", "resource_group_id"},
			},
			{
				// Switching the target selector from resource_tag to instance_id
				// conflicts with resource_tag and is ForceNew, so it replaces the
				// invocation.
				Config: testAccConfig(map[string]interface{}{
					"resource_tag": REMOVEKEY,
					"instance_id":  []string{"${alicloud_instance.default.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id.#": "1",
						"command_id":    CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "instance_id.0", "alicloud_instance.default", "id"),
					func(state *tfstate.State) error {
						res := state.RootModule().Resources[resourceId]
						if res == nil || res.Primary == nil {
							return fmt.Errorf("resource %s is missing after replacement", resourceId)
						}
						if res.Primary.ID == "" || res.Primary.ID == firstInvocationID {
							return fmt.Errorf("replacement invocation ID = %q, first ID = %q", res.Primary.ID, firstInvocationID)
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"windows_password_name", "resource_tag", "resource_group_id"},
			},
		},
	})
}

var AliCloudECSInvocationMap0 = map[string]string{
	"instance_id.#": CHECKSET,
}

func checkIndependentIdenticalInvocations(state *tfstate.State) error {
	first := state.RootModule().Resources["alicloud_ecs_invocation.default"]
	second := state.RootModule().Resources["alicloud_ecs_invocation.identical"]
	if first == nil || first.Primary == nil || second == nil || second.Primary == nil {
		return fmt.Errorf("both independent invocation resources must exist in state")
	}
	if first.Primary.ID == "" || second.Primary.ID == "" || first.Primary.ID == second.Primary.ID {
		return fmt.Errorf("independent identical creates returned invocation IDs %q and %q", first.Primary.ID, second.Primary.ID)
	}
	return nil
}

func AliCloudECSInvocationBasicDependence0(name string) string {
	return fmt.Sprintf(` 
	variable "name" {
			default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
			status = "OK"
	}

	data "alicloud_zones" "default" {
			available_disk_category     = "cloud_essd"
			available_resource_creation = "VSwitch"
	}

	data "alicloud_images" "default" {
			name_regex  = "^ubuntu_18_04_x64"
			most_recent = true
			owners      = "system"
	}

	data "alicloud_instance_types" "default" {
			availability_zone    = data.alicloud_zones.default.zones.0.id
			instance_type_family = "ecs.u1"
			image_id             = data.alicloud_images.default.images.0.id
	}

	resource "alicloud_vpc" "default" {
			vpc_name   = var.name
			cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
			vswitch_name = var.name
			vpc_id       = alicloud_vpc.default.id
			cidr_block   = "192.168.192.0/24"
			zone_id      = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
			name   = var.name
			vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_instance" "default" {
			image_id                   = data.alicloud_images.default.images.0.id
			instance_type              = data.alicloud_instance_types.default.instance_types.0.id
			security_groups            = alicloud_security_group.default.*.id
			internet_charge_type       = "PayByTraffic"
			internet_max_bandwidth_out = "10"
			availability_zone          = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
			instance_charge_type       = "PostPaid"
			system_disk_category       = "cloud_essd"
			vswitch_id                 = alicloud_vswitch.default.id
			instance_name              = var.name
	}

	resource "alicloud_ecs_command" "default" {
			name            = var.name
			command_content = "bHMK"
			description     = "For Terraform Test"
			type            = "RunShellScript"
			working_dir     = "/root"
	}

	resource "alicloud_ecs_invocation" "identical" {
			command_id  = alicloud_ecs_command.default.id
			instance_id = [alicloud_instance.default.id]
	}
`, name)
}

func AliCloudECSInvocationBasicDependence1(name string) string {
	return fmt.Sprintf(` 
	variable "name" {
			default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
			status = "OK"
	}

	data "alicloud_zones" "default" {
			available_disk_category     = "cloud_essd"
			available_resource_creation = "VSwitch"
	}

	data "alicloud_images" "default" {
			name_regex  = "^ubuntu_18_04_x64"
			most_recent = true
			owners      = "system"
	}

	data "alicloud_instance_types" "default" {
			availability_zone    = data.alicloud_zones.default.zones.0.id
			instance_type_family = "ecs.u1"
			image_id             = data.alicloud_images.default.images.0.id
	}

	resource "alicloud_vpc" "default" {
			vpc_name   = var.name
			cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
			vswitch_name = var.name
			vpc_id       = alicloud_vpc.default.id
			cidr_block   = "192.168.192.0/24"
			zone_id      = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
			name   = var.name
			vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_instance" "default" {
			image_id                   = data.alicloud_images.default.images.0.id
			instance_type              = data.alicloud_instance_types.default.instance_types.0.id
			security_groups            = alicloud_security_group.default.*.id
			internet_charge_type       = "PayByTraffic"
			internet_max_bandwidth_out = "10"
			availability_zone          = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
			instance_charge_type       = "PostPaid"
			system_disk_category       = "cloud_essd"
			vswitch_id                 = alicloud_vswitch.default.id
			instance_name              = var.name
	}

	resource "alicloud_ecs_command" "default" {
			name             = var.name
			command_content  = "ZWNobyBoZWxsbyx7e25hbWV9fQ=="
			description      = "For Terraform Test"
			type             = "RunShellScript"
			working_dir      = "/root"
			enable_parameter = true
	}
`, name)
}

func AliCloudECSInvocationBasicDependence2(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
		status = "OK"
	}

	data "alicloud_zones" "default" {
		available_disk_category     = "cloud_essd"
		available_resource_creation = "VSwitch"
	}

	data "alicloud_images" "default" {
		name_regex  = "^ubuntu_18_04_x64"
		most_recent = true
		owners      = "system"
	}

	data "alicloud_instance_types" "default" {
		availability_zone    = data.alicloud_zones.default.zones.0.id
		instance_type_family = "ecs.u1"
		image_id             = data.alicloud_images.default.images.0.id
	}

	resource "alicloud_vpc" "default" {
		vpc_name   = var.name
		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
		vswitch_name = var.name
		vpc_id       = alicloud_vpc.default.id
		cidr_block   = "192.168.192.0/24"
		zone_id      = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
		name   = var.name
		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_instance" "default" {
		image_id                   = data.alicloud_images.default.images.0.id
		instance_type              = data.alicloud_instance_types.default.instance_types.0.id
		security_groups            = alicloud_security_group.default.*.id
		internet_charge_type       = "PayByTraffic"
		internet_max_bandwidth_out = "10"
		availability_zone          = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
		instance_charge_type       = "PostPaid"
		system_disk_category       = "cloud_essd"
		vswitch_id                 = alicloud_vswitch.default.id
		instance_name              = var.name
		tags = {
			InvocationTest = var.name
		}
	}

	resource "alicloud_ecs_command" "default" {
		name            = var.name
		command_content = "bHMK"
		description     = "For Terraform Test"
		type            = "RunShellScript"
		working_dir     = "/root"
	}
`, name)
}

func AliCloudECSInvocationBasicDependence3(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
		status = "OK"
	}

	data "alicloud_zones" "default" {
		available_disk_category     = "cloud_essd"
		available_resource_creation = "VSwitch"
	}

	data "alicloud_images" "default" {
		name_regex  = "^ubuntu_18_04_x64"
		most_recent = true
		owners      = "system"
	}

	data "alicloud_instance_types" "default" {
		availability_zone    = data.alicloud_zones.default.zones.0.id
		instance_type_family = "ecs.u1"
		image_id             = data.alicloud_images.default.images.0.id
	}

	resource "alicloud_vpc" "default" {
		vpc_name   = var.name
		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
		vswitch_name = var.name
		vpc_id       = alicloud_vpc.default.id
		cidr_block   = "192.168.192.0/24"
		zone_id      = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
		name   = var.name
		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_instance" "default" {
		image_id                   = data.alicloud_images.default.images.0.id
		instance_type              = data.alicloud_instance_types.default.instance_types.0.id
		security_groups            = alicloud_security_group.default.*.id
		internet_charge_type       = "PayByTraffic"
		internet_max_bandwidth_out = "10"
		availability_zone          = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
		instance_charge_type       = "PostPaid"
		system_disk_category       = "cloud_essd"
		vswitch_id                 = alicloud_vswitch.default.id
		instance_name              = var.name
	}

	resource "alicloud_oss_bucket" "default" {
		bucket = var.name
	}

	resource "alicloud_ecs_command" "default" {
		name             = var.name
		command_content  = "ZWNobyBoZWxsbyx7e25hbWV9fQ=="
		description      = "For Terraform Test"
		type             = "RunShellScript"
		working_dir      = "/root"
		enable_parameter = true
	}
`, name)
}

func AliCloudECSInvocationBasicDependence4(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
		status = "OK"
	}

	data "alicloud_zones" "default" {
		available_disk_category     = "cloud_essd"
		available_resource_creation = "VSwitch"
	}

	data "alicloud_images" "default" {
		name_regex  = "^ubuntu_18_04_x64"
		most_recent = true
		owners      = "system"
	}

	data "alicloud_instance_types" "default" {
		availability_zone    = data.alicloud_zones.default.zones.0.id
		instance_type_family = "ecs.u1"
		image_id             = data.alicloud_images.default.images.0.id
	}

	resource "alicloud_vpc" "default" {
		vpc_name   = var.name
		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
		vswitch_name = var.name
		vpc_id       = alicloud_vpc.default.id
		cidr_block   = "192.168.192.0/24"
		zone_id      = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
		name   = var.name
		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_instance" "default" {
		image_id                   = data.alicloud_images.default.images.0.id
		instance_type              = data.alicloud_instance_types.default.instance_types.0.id
		security_groups            = alicloud_security_group.default.*.id
		internet_charge_type       = "PayByTraffic"
		internet_max_bandwidth_out = "10"
		availability_zone          = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
		instance_charge_type       = "PostPaid"
		system_disk_category       = "cloud_essd"
		vswitch_id                 = alicloud_vswitch.default.id
		instance_name              = var.name
	}

	resource "alicloud_instance" "default2" {
		image_id                   = data.alicloud_images.default.images.0.id
		instance_type              = data.alicloud_instance_types.default.instance_types.0.id
		security_groups            = alicloud_security_group.default.*.id
		internet_charge_type       = "PayByTraffic"
		internet_max_bandwidth_out = "10"
		availability_zone          = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
		instance_charge_type       = "PostPaid"
		system_disk_category       = "cloud_essd"
		vswitch_id                 = alicloud_vswitch.default.id
		instance_name              = format("%%s-2", var.name)
	}

	resource "alicloud_ecs_command" "default" {
		name            = var.name
		command_content = "bHMK"
		description     = "For Terraform Test"
		type            = "RunShellScript"
		working_dir     = "/root"
	}
`, name)
}

func AliCloudECSInvocationRuntimeEffectsDependence(name string) string {
	commandContent := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("echo %s && pwd", name)))
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_zones" "default" {
		available_disk_category     = "cloud_essd"
		available_resource_creation = "VSwitch"
	}

	data "alicloud_images" "default" {
		name_regex  = "^aliyun_3_x64_20G_alibase_"
		most_recent = true
		owners      = "system"
	}

	data "alicloud_instance_types" "default" {
		availability_zone    = data.alicloud_zones.default.zones.0.id
		instance_type_family = "ecs.u1"
		image_id             = data.alicloud_images.default.images.0.id
	}

	resource "alicloud_vpc" "default" {
		vpc_name   = var.name
		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
		vswitch_name = var.name
		vpc_id       = alicloud_vpc.default.id
		cidr_block   = "192.168.192.0/24"
		zone_id      = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
		name   = var.name
		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_instance" "default" {
		image_id                   = data.alicloud_images.default.images.0.id
		instance_type              = data.alicloud_instance_types.default.instance_types.0.id
		security_groups            = alicloud_security_group.default.*.id
		internet_charge_type       = "PayByTraffic"
		internet_max_bandwidth_out = "10"
		availability_zone          = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
		instance_charge_type       = "PostPaid"
		system_disk_category       = "cloud_essd"
		vswitch_id                 = alicloud_vswitch.default.id
		instance_name              = var.name
	}

	resource "alicloud_oss_bucket" "default" {
		bucket        = var.name
		force_destroy = true
	}

	resource "alicloud_ecs_command" "default" {
		name            = var.name
		command_content = "%s"
		description     = "For Terraform Test"
		type            = "RunShellScript"
		working_dir     = "/root"
	}

	data "alicloud_ecs_invocations" "default" {
		ids              = [alicloud_ecs_invocation.default.id]
		content_encoding = "PlainText"
	}
`, name, commandContent)
}
