package fc_test

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/fc-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	fcsvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/fc"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Pre-existing TypeList reorder-coverage debt on nas_config.mount_points: the existing
// VpcAndNasUpdate case changes mount-point membership but never reorders the same set,
// and this change (empty vpc_config panic fix) does not touch nas_config at all.
// Marked per scripts/collection-order/README.md "Bypassing stock attributes".
// collection-order: bypass nas_config.mount_points -- pre-existing attribute outside this change

func init() {
	resource.AddTestSweepers("alicloud_fc_service", &resource.Sweeper{
		Name: "alicloud_fc_service",
		F:    testSweepFCServices,
		Dependencies: []string{
			"alicloud_fc_function",
		},
	})
}

func testSweepFCServices(region string) error {
	if sweep.SweepPreCheckWithRegions(region, false, connectivity.FcNoSupportedRegions) {
		log.Printf("[INFO] Skipping Function Compute unsupported region: %s", region)
		return nil
	}
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
		return fcClient.ListServices(fc.NewListServicesInput())
	})
	if err != nil {
		log.Printf("Error retrieving FC services: %s", err)
		return nil
	}
	services, _ := raw.(*fc.ListServicesOutput)
	for _, v := range services.Services {
		name := *v.ServiceName
		id := *v.ServiceID
		skip := true
		for _, prefix := range prefixes {
			if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
				skip = false
				break
			}
		}
		if skip {
			log.Printf("[INFO] Skipping FC services: %s (%s)", name, id)
			continue
		}
		// Remove functions
		nextToken := ""
		for {
			args := fc.NewListFunctionsInput(name)
			if nextToken != "" {
				args.NextToken = &nextToken
			}

			raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
				return fcClient.ListFunctions(args)
			})
			if err != nil {
				log.Printf("[ERROR] Failed to list functions of service (%s (%s)): %s", name, id, err)
			}
			resp, _ := raw.(*fc.ListFunctionsOutput)

			if resp.Functions == nil || len(resp.Functions) < 1 {
				break
			}

			for _, function := range resp.Functions {
				// Remove triggers
				triggerDeleted := false
				triggerNext := ""
				for {
					req := fc.NewListTriggersInput(name, *function.FunctionName)
					if triggerNext != "" {
						req.NextToken = &triggerNext
					}

					raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
						return fcClient.ListTriggers(req)
					})
					if err != nil {
						log.Printf("[ERROR] Failed to list triggers of functiion (%s): %s", name, err)
					}
					resp, _ := raw.(*fc.ListTriggersOutput)

					if resp == nil || resp.Triggers == nil || len(resp.Triggers) < 1 {
						break
					}
					for _, trigger := range resp.Triggers {
						triggerDeleted = true
						if _, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
							return fcClient.DeleteTrigger(&fc.DeleteTriggerInput{
								ServiceName:  helper.StringPointer(name),
								FunctionName: function.FunctionName,
								TriggerName:  trigger.TriggerName,
							})
						}); err != nil {
							log.Printf("[ERROR] Failed to delete trigger %s of function: %s.", *trigger.TriggerName, *function.FunctionName)
						}
					}

					triggerNext = ""
					if resp.NextToken != nil {
						triggerNext = *resp.NextToken
					}
					if triggerNext == "" {
						break
					}
				}
				//remove function
				if triggerDeleted {
					time.Sleep(5 * time.Second)
				}
				if _, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
					return fcClient.DeleteFunction(&fc.DeleteFunctionInput{
						ServiceName:  helper.StringPointer(name),
						FunctionName: function.FunctionName,
					})
				}); err != nil {
					log.Printf("[ERROR] Failed to delete function %s of services: %s (%s)", *function.FunctionName, name, id)
				}
			}

			nextToken = ""
			if resp.NextToken != nil {
				nextToken = *resp.NextToken
			}
			if nextToken == "" {
				break
			}
		}

		// Remove eni
		log.Printf("[INFO] Prepare to delete eni which FC created...")
		if *v.VPCConfig.VPCID != "" || len(v.VPCConfig.VSwitchIDs) > 0 {
			action := "DescribeNetworkInterfaces"
			request := make(map[string]interface{})
			request["VpcId"] = *v.VPCConfig.VPCID
			request["VSwitchId"] = v.VPCConfig.VSwitchIDs[0]
			request["RegionId"] = client.RegionId
			request["PageSize"] = helper.PageSizeLarge
			request["PageNumber"] = 1
			response, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
			if err != nil {
				return errs.WrapError(err)
			}
			logs.AddDebug(action, response, request)
			resp, err := jsonpath.Get("$.NetworkInterfaceSets.NetworkInterfaceSet", response)
			if err != nil {
				return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.NetworkInterfaceSets.NetworkInterfaceSet", response)
			}
			result, _ := resp.([]interface{})
			for _, v := range result {
				item := v.(map[string]interface{})
				if fmt.Sprint(item["NetworkInterfaceName"]) != "fc-eni" {
					continue
				}
				log.Printf("[INFO] Deleting FC eni: %s (%s)", item["NetworkInterfaceName"], item["NetworkInterfaceId"])
				action := "DeleteNetworkInterface"
				request := make(map[string]interface{})
				request["RegionId"] = client.RegionId
				request["NetworkInterfaceId"] = fmt.Sprint(item["NetworkInterfaceId"])
				_, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
				if err != nil {
					return errs.WrapError(err)
				}
			}
		}
		// Delete the service versions.
		log.Printf("[INFO] Prepare to delete FC versions...")
		input := &fc.ListServiceVersionsInput{
			ServiceName: v.ServiceName,
			Limit:       helper.Int32Pointer(100),
		}
		raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
			return fcClient.ListServiceVersions(input)
		})
		if err != nil {
			return errs.WrapError(err)
		}

		output := raw.(*fc.ListServiceVersionsOutput)
		for _, v := range output.Versions {
			log.Printf("[INFO] Deleting FC service %s version: %s", *input.ServiceName, *v.VersionID)
			input := &fc.DeleteServiceVersionInput{
				ServiceName: input.ServiceName,
				VersionID:   v.VersionID,
			}
			_, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
				return fcClient.DeleteServiceVersion(input)
			})
			if err != nil {
				return errs.WrapError(err)
			}
		}
		log.Printf("[INFO] Deleting FC services: %s (%s)", name, id)
		_, err = client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
			return fcClient.DeleteService(&fc.DeleteServiceInput{
				ServiceName: helper.StringPointer(name),
			})
		})
		if err != nil {
			log.Printf("[ERROR] Failed to delete FC services (%s (%s)): %s", name, id, err)
		}
	}
	return nil
}

func TestAccAliCloudFCServiceUpdate(t *testing.T) {
	var v *fc.GetServiceOutput
	rand := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testacc%salicloudfcservice-%d", acctest.DefaultRegionToTest, rand)
	var basicMap = map[string]string{
		"name":          name,
		"last_modified": acctest.CHECKSET,
	}
	resourceId := "alicloud_fc_service.default"
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	serviceFunc := func() interface{} {
		return fcsvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceFcServiceConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheckWithRegions(t, false, connectivity.FcNoSupportedRegions) },
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":    "${var.name}",
					"publish": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"version": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"name_prefix", "publish"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "tf unit test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "tf unit test",
						"version":     "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"internet_access": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"internet_access": "false",
						"version":         "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"role":       "${alicloud_ram_role.default.arn}",
					"depends_on": []string{"alicloud_ram_role_policy_attachment.default"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role":    acctest.CHECKSET,
						"version": "4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_config": []map[string]string{
						{
							"project":  "${alicloud_log_store.default.project}",
							"logstore": "${alicloud_log_store.default.name}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_config.0.project":  name,
						"log_config.0.logstore": name,
						"version":               "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_config": []map[string]string{
						{
							"project":                 "${alicloud_log_store.default.project}",
							"logstore":                "${alicloud_log_store.default.name}",
							"enable_request_metrics":  "true",
							"enable_instance_metrics": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_config.0.project":                 name,
						"log_config.0.logstore":                name,
						"log_config.0.enable_request_metrics":  acctest.CHECKSET,
						"log_config.0.enable_instance_metrics": acctest.CHECKSET,
						"version":                              "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_config":      acctest.REMOVEKEY,
					"role":            acctest.REMOVEKEY,
					"internet_access": acctest.REMOVEKEY,
					"description":     acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_config.0.project":                 acctest.REMOVEKEY,
						"log_config.0.logstore":                acctest.REMOVEKEY,
						"log_config.0.enable_request_metrics":  acctest.REMOVEKEY,
						"log_config.0.enable_instance_metrics": acctest.REMOVEKEY,
						"role":                                 acctest.REMOVEKEY,
						"internet_access":                      acctest.REMOVEKEY,
						"description":                          acctest.REMOVEKEY,
						"version":                              "7",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"TestKey1": "test-value1",
						"TestKey2": "test-value2",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.TestKey1": "test-value1",
						"tags.TestKey2": "test-value2",
						"version":       "8",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudFCServiceVpcAndNasUpdate(t *testing.T) {
	var v *fc.GetServiceOutput
	rand := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testacc%salicloudfcservice-%d", acctest.DefaultRegionToTest, rand)
	var basicMap = map[string]string{
		"name":          name,
		"role":          acctest.CHECKSET,
		"vpc_config.#":  "1",
		"nas_config.#":  "1",
		"last_modified": acctest.CHECKSET,
	}
	resourceId := "alicloud_fc_service.default"
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	serviceFunc := func() interface{} {
		return fcsvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceFcServiceConfigVpcDependence)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheckWithRegions(t, false, connectivity.FcNoSupportedRegions) },
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name": "${var.name}",
					"role": "${alicloud_ram_role.default.arn}",
					"vpc_config": []map[string]interface{}{
						{
							"vswitch_ids":       []string{"${alicloud_vswitch.default.id}"},
							"security_group_id": "${alicloud_security_group.default.id}",
						},
					},
					"nas_config": []map[string]interface{}{
						{
							"user_id":  "9527",
							"group_id": "9528",
							"mount_points": []map[string]interface{}{
								{
									"server_addr": "${local.mount_target_domain}",
									"mount_dir":   "/mnt/nas",
								},
							},
						},
					},
					"depends_on": []string{"alicloud_ram_role_policy_attachment.default", "alicloud_ram_role_policy_attachment.default1"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"name_prefix", "publish"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "tf unit test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "tf unit test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"internet_access": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"internet_access": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_config": []map[string]string{
						{
							"project":                 "${alicloud_log_project.default.name}",
							"logstore":                "${alicloud_log_store.default.name}",
							"enable_request_metrics":  "true",
							"enable_instance_metrics": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_config.0.project":                 name,
						"log_config.0.logstore":                name,
						"log_config.0.enable_request_metrics":  acctest.CHECKSET,
						"log_config.0.enable_instance_metrics": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_config":      acctest.REMOVEKEY,
					"internet_access": acctest.REMOVEKEY,
					"description":     acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_config.0.project":                 acctest.REMOVEKEY,
						"log_config.0.logstore":                acctest.REMOVEKEY,
						"log_config.0.enable_request_metrics":  acctest.REMOVEKEY,
						"log_config.0.enable_instance_metrics": acctest.REMOVEKEY,
						"internet_access":                      acctest.REMOVEKEY,
						"description":                          acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nas_config": []map[string]interface{}{
						{
							"user_id":  "9527",
							"group_id": "9528",
							"mount_points": []map[string]interface{}{
								{
									"server_addr": "${local.mount_target_domain1}",
									"mount_dir":   "/mnt/nas",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nas_config.0.user_id":                    "9527",
						"nas_config.0.group_id":                   "9528",
						"nas_config.0.mount_points.0.server_addr": acctest.CHECKSET,
						"nas_config.0.mount_points.0.mount_dir":   acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nas_config": []map[string]interface{}{
						{
							"user_id":  "9627",
							"group_id": "9628",
							"mount_points": []map[string]interface{}{
								{
									"server_addr": "${local.mount_target_domain}",
									"mount_dir":   "/mnt/nas",
								},
								{
									"server_addr": "${local.mount_target_domain1}",
									"mount_dir":   "/home/nas",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nas_config.0.user_id":                    "9627",
						"nas_config.0.group_id":                   "9628",
						"nas_config.0.mount_points.0.server_addr": acctest.CHECKSET,
						"nas_config.0.mount_points.0.mount_dir":   acctest.CHECKSET,
						"nas_config.0.mount_points.1.server_addr": acctest.CHECKSET,
						"nas_config.0.mount_points.1.mount_dir":   acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudFCServiceEmptyVpcConfig(t *testing.T) {
	var v *fc.GetServiceOutput
	rand := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testacc%salicloudfcservice-%d", acctest.DefaultRegionToTest, rand)
	var basicMap = map[string]string{
		"name":          name,
		"last_modified": acctest.CHECKSET,
	}
	resourceId := "alicloud_fc_service.default"
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	serviceFunc := func() interface{} {
		return fcsvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceFcServiceConfigVpcDependence)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheckWithRegions(t, false, connectivity.FcNoSupportedRegions) },
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// When the conditional selects an empty vpc_config, creation
			// should succeed and leave the service without VPC access.
			{
				Config: testFcServiceConditionalVpcConfig(name, "", false),
				// Read keeps the configured double-empty block in the state when the
				// service has no VPC binding, so re-applying the same configuration
				// converges to an empty plan instead of re-proposing the block.
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role":                           acctest.CHECKSET,
						"vpc_config.#":                   "1",
						"vpc_config.0.vswitch_ids.#":     "0",
						"vpc_config.0.security_group_id": "",
						"vpc_config.0.vpc_id":            "",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// The import Read cannot reconstruct the explicit double-empty
				// block (it reports no VPC binding as zero blocks), so skip the
				// vpc_config comparison for the import step only.
				ImportStateVerifyIgnore: []string{"name_prefix", "publish", "vpc_config"},
			},
			// The same empty vpc_config must not panic on the update path either.
			{
				Config: testFcServiceConditionalVpcConfig(name, "tf unit test", false),
				// The state already matches the double-empty configuration, so this
				// description-only update leaves the plan empty.
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "tf unit test",
					}),
				),
			},
			// A non-empty vpc_config keeps working after the fix.
			{
				Config: testFcServiceConditionalVpcConfig(name, "tf unit test", true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                    "tf unit test",
						"role":                           acctest.CHECKSET,
						"vpc_config.#":                   "1",
						"vpc_config.0.vpc_id":            acctest.CHECKSET,
						"vpc_config.0.vswitch_ids.0":     acctest.CHECKSET,
						"vpc_config.0.vswitch_ids.#":     acctest.CHECKSET,
						"vpc_config.0.security_group_id": acctest.CHECKSET,
					}),
				),
			},
			// Switching a bound service to the explicit double-empty vpc_config must
			// actually unbind on the remote: a null vpcConfig silently keeps the old
			// binding, and then Read would backfill the real VPC here. The empty
			// vpc_id below proves the remote binding was cleared, and the converged
			// plan proves the double-empty state no longer re-proposes an update.
			{
				Config: testFcServiceConditionalVpcConfig(name, "tf unit test", false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                    "tf unit test",
						"role":                           acctest.CHECKSET,
						"vpc_config.#":                   "1",
						"vpc_config.0.vpc_id":            "",
						"vpc_config.0.vswitch_ids.#":     "0",
						"vpc_config.0.vswitch_ids.0":     acctest.REMOVEKEY,
						"vpc_config.0.security_group_id": "",
					}),
				),
			},
			// A half-configured vpc_config reports an explicit validation
			// error instead of panicking or sending an invalid request.
			{
				Config:      testFcServiceHalfVpcConfig(name, "vswitch"),
				ExpectError: regexp.MustCompile(`'vswitch_ids' is required when 'vpc_config' is set`),
			},
			{
				Config:      testFcServiceHalfVpcConfig(name, "security_group"),
				ExpectError: regexp.MustCompile(`'security_group_id' is required when 'vpc_config' is set`),
			},
			// FC validates the Jaeger endpoint server-side: the only endpoint the
			// ACC account can name is a fabricated Tracing Analysis collector URL,
			// which the service rejects as not accessible. Exercise the
			// tracing_config family through that documented server-side validation
			// (an explicit negative-path apply against the real API) instead of a
			// positive round-trip the account cannot provision.
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        "${var.name}",
					"description": "tf unit test",
					"role":        "${alicloud_ram_role.default.arn}",
					"vpc_config": []map[string]interface{}{
						{
							"vswitch_ids":       []string{"${alicloud_vswitch.default.id}"},
							"security_group_id": "${alicloud_security_group.default.id}",
						},
					},
					"tracing_config": []map[string]interface{}{
						{
							"type": "Jaeger",
							"params": map[string]interface{}{
								"endpoint": "http://tracing-analysis-dc-hz.aliyuncs.com/adapt_unit_test/api/traces",
							},
						},
					},
					"depends_on": []string{"alicloud_ram_role_policy_attachment.default", "alicloud_ram_role_policy_attachment.default1"},
				}),
				ExpectError: regexp.MustCompile(`Jaeger endpoint is not accessible`),
			},
			// Recreate the service from name_prefix (ConflictsWith name) to keep the
			// ForceNew prefix path covered together with the options set above.
			{
				Config: testFcServiceNamePrefixConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                           acctest.CHECKSET,
						"name_prefix":                    "tf-testacc-fc-service-",
						"role":                           acctest.CHECKSET,
						"vpc_config.#":                   "1",
						"vpc_config.0.vpc_id":            acctest.CHECKSET,
						"vpc_config.0.vswitch_ids.#":     acctest.CHECKSET,
						"vpc_config.0.security_group_id": acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudFCServiceEmptyVpcConfigWithoutRole(t *testing.T) {
	var v *fc.GetServiceOutput
	rand := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testacc%salicloudfcservice-%d", acctest.DefaultRegionToTest, rand)
	var basicMap = map[string]string{
		"name":          name,
		"last_modified": acctest.CHECKSET,
	}
	resourceId := "alicloud_fc_service.default"
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	serviceFunc := func() interface{} {
		return fcsvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheckWithRegions(t, false, connectivity.FcNoSupportedRegions) },
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// The explicit double-empty vpc_config does not require a role: only a
			// real VPC config does, and the double-empty form neither panics nor
			// leaves a constant plan diff.
			{
				Config: testFcServiceEmptyVpcConfigWithoutRole(name, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_config.#":                   "1",
						"vpc_config.0.vswitch_ids.#":     "0",
						"vpc_config.0.security_group_id": "",
						"vpc_config.0.vpc_id":            "",
					}),
				),
			},
			// An update that keeps the double-empty vpc_config (still without a
			// role) converges to an empty plan as well.
			{
				Config: testFcServiceEmptyVpcConfigWithoutRole(name, "tf unit test"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "tf unit test",
					}),
				),
			},
		},
	})
}

func testFcServiceEmptyVpcConfigWithoutRole(name, description string) string {
	return fmt.Sprintf(`
resource "alicloud_fc_service" "default" {
  name        = "%s"
  description = "%s"
  vpc_config {
    vswitch_ids       = []
    security_group_id = ""
  }
}`, name, description)
}

func testFcServiceConditionalVpcConfig(name string, description string, isCompliance bool) string {
	return fmt.Sprintf(`
%s

variable "is_compliance" {
  type    = bool
  default = %t
}

resource "alicloud_fc_service" "default" {
  name        = "${var.name}"
  description = "%s"
  role        = "${alicloud_ram_role.default.arn}"
  vpc_config {
    vswitch_ids       = var.is_compliance ? [alicloud_vswitch.default.id] : []
    security_group_id = var.is_compliance ? alicloud_security_group.default.id : ""
  }
  depends_on = [alicloud_ram_role_policy_attachment.default, alicloud_ram_role_policy_attachment.default1]
}`, resourceFcServiceConfigVpcDependence(name), isCompliance, description)
}

func testFcServiceNamePrefixConfig(name string) string {
	return fmt.Sprintf(`
%s

variable "is_compliance" {
  type    = bool
  default = true
}

resource "alicloud_fc_service" "default" {
  name_prefix = "tf-testacc-fc-service-"
  description = "tf unit test"
  role        = "${alicloud_ram_role.default.arn}"
  vpc_config {
    vswitch_ids       = var.is_compliance ? [alicloud_vswitch.default.id] : []
    security_group_id = var.is_compliance ? alicloud_security_group.default.id : ""
  }
  depends_on = [alicloud_ram_role_policy_attachment.default, alicloud_ram_role_policy_attachment.default1]
}`, resourceFcServiceConfigVpcDependence(name))
}

func testFcServiceHalfVpcConfig(name string, emptySide string) string {
	vswitchIds := "[alicloud_vswitch.default.id]"
	securityGroupId := "alicloud_security_group.default.id"
	switch emptySide {
	case "vswitch":
		vswitchIds = "[]"
	case "security_group":
		securityGroupId = `""`
	}
	return fmt.Sprintf(`
%s

resource "alicloud_fc_service" "default" {
  name        = "${var.name}"
  description = "tf unit test"
  role        = "${alicloud_ram_role.default.arn}"
  vpc_config {
    vswitch_ids       = %s
    security_group_id = %s
  }
  depends_on = [alicloud_ram_role_policy_attachment.default, alicloud_ram_role_policy_attachment.default1]
}`, resourceFcServiceConfigVpcDependence(name), vswitchIds, securityGroupId)
}

func TestAccAliCloudFCServiceMulti(t *testing.T) {
	var v *fc.GetServiceOutput
	rand := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testacc%salicloudfcservice-%d", acctest.DefaultRegionToTest, rand)
	var basicMap = map[string]string{
		"name":          name + "_9",
		"role":          acctest.CHECKSET,
		"last_modified": acctest.CHECKSET,
	}
	resourceId := "alicloud_fc_service.default.9"
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	serviceFunc := func() interface{} {
		return fcsvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceFcServiceConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheckWithRegions(t, false, connectivity.FcNoSupportedRegions) },
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"count":      "10",
					"name":       "${var.name}_${count.index}",
					"role":       "${alicloud_ram_role.default.arn}",
					"depends_on": []string{"alicloud_ram_role_policy_attachment.default"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
		},
	})
}

func resourceFcServiceConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_log_project" "default" {
    name = "${var.name}"
}

resource "alicloud_log_store" "default" {
    project = "${alicloud_log_project.default.name}"
    name = "${var.name}"
}

resource "alicloud_ram_role" "default" {
  name = "${var.name}"
  document = <<DEFINITION
  %s
  DEFINITION
  description = "this is a test"
  force = true
}

resource "alicloud_ram_role_policy_attachment" "default" {
  role_name = "${alicloud_ram_role.default.name}"
  policy_name = "AliyunLogFullAccess"
  policy_type = "System"
}`, name, testFCRoleTemplate)
}

func resourceFcServiceConfigVpcDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_fc_zones" "default" {}

resource "alicloud_log_project" "default" {
    name = "${var.name}"
}

resource "alicloud_log_store" "default" {
    project = "${alicloud_log_project.default.name}"
    name = "${var.name}"
}

resource "alicloud_vpc" "default" {
  vpc_name   = "${var.name}"
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = "${alicloud_vpc.default.id}"
  cidr_block   = "172.16.0.0/21"
  zone_id      = "${data.alicloud_fc_zones.default.zones.0.id}"
  vswitch_name = "${var.name}"
}

resource "alicloud_security_group" "default" {
  name = "${var.name}"
  vpc_id = "${alicloud_vpc.default.id}"
}

resource "alicloud_nas_file_system" "this" {
  protocol_type = "NFS"
  storage_type = "Performance"
}

resource "alicloud_nas_access_group" "this" {
  access_group_name = "${var.name}"
  access_group_type = "Vpc"
}

resource "alicloud_nas_mount_target" "this" {
  count = 2
  access_group_name = alicloud_nas_access_group.this.access_group_name
  file_system_id = alicloud_nas_file_system.this.id
  vswitch_id = alicloud_vswitch.default.id
}

locals {
  mount_target_domain = format("%%s://mnt",split(":",alicloud_nas_mount_target.this[0].id)[1])
  mount_target_domain1 = format("%%s://mnt",split(":",alicloud_nas_mount_target.this[1].id)[1])
}

resource "alicloud_ram_role" "default" {
  name = "${var.name}"
  document = <<DEFINITION
  %s
  DEFINITION
  description = "this is a test"
  force = true
}

resource "alicloud_ram_role_policy_attachment" "default" {
  role_name = "${alicloud_ram_role.default.name}"
  policy_name = "AliyunLogFullAccess"
  policy_type = "System"
}

resource "alicloud_ram_policy" "default" {
  name = "${var.name}"
  document = <<DEFINITION
  %s
  DEFINITION
}
resource "alicloud_ram_role_policy_attachment" "default1" {
  role_name = "${alicloud_ram_role.default.name}"
  policy_name = "${alicloud_ram_policy.default.name}"
  policy_type = "Custom"
}`, name, testFCRoleTemplate, testFCVpcPolicyTemplate)
}

var testFCRoleTemplate = `
{
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "fc.aliyuncs.com"
        ]
      }
    }
  ],
  "Version": "1"
}
`

var testFCVpcPolicyTemplate = `
{
  "Version": "1",
  "Statement": [
    {
      "Action": "vpc:*",
      "Resource": "*",
      "Effect": "Allow"
    },
    {
      "Action": [
        "ecs:*NetworkInterface*"
      ],
      "Resource": "*",
      "Effect": "Allow"
    }
  ]
}
`
