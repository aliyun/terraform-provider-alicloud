package nas_test

import (
	"context"
	"fmt"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/nas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	terraform "github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test Nas LogAnalysis. >>> Resource test cases.

func TestAccAliCloudNasLogAnalysis_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nas_log_analysis.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNasLogAnalysisMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nas.NewNasServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNasLogAnalysis")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snasloganalysis%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNasLogAnalysisBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckNasLogAnalysisAndFileSystemDestroyed(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"file_system_id": "${alicloud_nas_file_system.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"file_system_id": acctest.CHECKSET,
					}),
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

func TestAccAliCloudNasLogAnalysis_complete_collectionIdentity(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nas_log_analysis.second"
	firstResourceId := "alicloud_nas_log_analysis.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNasLogAnalysisMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nas.NewNasServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNasLogAnalysis")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snasloganalysis%d", acctest.DefaultRegionToTest, rand)
	var firstID string
	var firstFileSystemID string
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckNasLogAnalysisAndFileSystemDestroyed(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudNasLogAnalysisCollectionConfig(name, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(AliCloudNasLogAnalysisMap),
					testAccCaptureResourceID(firstResourceId, &firstID),
					testAccCaptureResourceID("alicloud_nas_file_system.default", &firstFileSystemID),
					resource.TestCheckResourceAttrPair(firstResourceId, "file_system_id", "alicloud_nas_file_system.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "file_system_id", "alicloud_nas_file_system.second", "id"),
					resource.TestCheckResourceAttrSet(firstResourceId, "project"),
					resource.TestCheckResourceAttrSet(firstResourceId, "logstore"),
					resource.TestCheckResourceAttrSet(firstResourceId, "region"),
					resource.TestCheckResourceAttrSet(firstResourceId, "role_arn"),
					testAccCheckNasLogAnalysisDescribeIdentity(firstResourceId),
					testAccCheckNasLogAnalysisDescribeIdentity(resourceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudNasLogAnalysisCollectionConfig(name, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(AliCloudNasLogAnalysisMap),
					testAccCheckNasLogAnalysisNotFound(&firstID),
					testAccCheckNasFileSystemNotFound(&firstFileSystemID),
					testAccCheckNasLogAnalysisDescribeIdentity(resourceId),
				),
			},
		},
	})
}

var AliCloudNasLogAnalysisMap = map[string]string{
	"file_system_id": acctest.CHECKSET,
	"logstore":       acctest.CHECKSET,
	"project":        acctest.CHECKSET,
	"region":         acctest.CHECKSET,
	"role_arn":       acctest.CHECKSET,
}

func AliCloudNasLogAnalysisBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_nas_file_system" "default" {
  protocol_type = "NFS"
  storage_type  = "Capacity"
}
`, name)
}

func testAccAliCloudNasLogAnalysisCollectionConfig(name string, withFirst bool) string {
	if !withFirst {
		return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_nas_file_system" "second" {
  protocol_type = "NFS"
  storage_type  = "Capacity"
}

resource "alicloud_nas_log_analysis" "second" {
  file_system_id = alicloud_nas_file_system.second.id
}
`, name)
	}
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_nas_file_system" "default" {
  protocol_type = "NFS"
  storage_type  = "Capacity"
}

resource "alicloud_nas_file_system" "second" {
  protocol_type = "NFS"
  storage_type  = "Capacity"
}

resource "alicloud_nas_log_analysis" "default" {
  file_system_id = alicloud_nas_file_system.default.id
}

resource "alicloud_nas_log_analysis" "second" {
  file_system_id = alicloud_nas_file_system.second.id
}
`, name)
}

func testAccCaptureResourceID(resourceAddress string, target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceAddress]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceAddress)
		}
		*target = rs.Primary.ID
		return nil
	}
}

func testAccCheckNasLogAnalysisDescribeIdentity(resourceAddress string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceAddress]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceAddress)
		}
		service := nas.NewNasServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		object, err := service.DescribeNasLogAnalysis(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("describe log analysis %s: %s", rs.Primary.ID, err)
		}
		if fmt.Sprint(object["MetaKey"]) != rs.Primary.ID {
			return fmt.Errorf("describe log analysis returned MetaKey %v, want %s", object["MetaKey"], rs.Primary.ID)
		}
		if _, ok := object["MetaValue"].(map[string]interface{}); !ok {
			return fmt.Errorf("describe log analysis %s missing MetaValue", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckNasLogAnalysisNotFound(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if id == nil || *id == "" {
			return fmt.Errorf("log analysis id to verify absent was not captured")
		}
		service := nas.NewNasServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		object, err := service.DescribeNasLogAnalysis(*id)
		if err == nil {
			return fmt.Errorf("log analysis %s still exists with MetaKey %v", *id, object["MetaKey"])
		}
		if !errs.NotFoundError(err) {
			return fmt.Errorf("describe removed log analysis %s: %s", *id, err)
		}
		return nil
	}
}

func testAccCheckNasFileSystemNotFound(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if id == nil || *id == "" {
			return fmt.Errorf("file system id to verify absent was not captured")
		}
		service := nas.NewNasServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		object, err := service.DescribeNasFileSystem(*id)
		if err == nil {
			return fmt.Errorf("file system %s still exists: %v", *id, object["FileSystemId"])
		}
		if !errs.NotFoundError(err) {
			return fmt.Errorf("describe removed file system %s: %s", *id, err)
		}
		return nil
	}
}

func testAccCheckNasLogAnalysisAndFileSystemDestroyed() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		nasServiceV2 := nas.NewNasServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		for _, rs := range s.RootModule().Resources {
			switch rs.Type {
			case "alicloud_nas_log_analysis":
				if _, err := nasServiceV2.DescribeNasLogAnalysis(rs.Primary.ID); err == nil {
					return fmt.Errorf("alicloud_nas_log_analysis %s still exists", rs.Primary.ID)
				} else if !errs.NotFoundError(err) {
					return fmt.Errorf("describe alicloud_nas_log_analysis %s: %s", rs.Primary.ID, err)
				}
			case "alicloud_nas_file_system":
				if _, err := nasServiceV2.DescribeNasFileSystem(rs.Primary.ID); err == nil {
					return fmt.Errorf("alicloud_nas_file_system %s still exists", rs.Primary.ID)
				} else if !errs.NotFoundError(err) {
					return fmt.Errorf("describe alicloud_nas_file_system %s: %s", rs.Primary.ID, err)
				}
			}
		}
		return nil
	}
}

func TestUnitAliCloudNasLogAnalysisDescribePagination(t *testing.T) {
	service := nas.NewNasServiceV2(&client.AliyunClient{})
	otherItems := func(count int) []interface{} {
		items := make([]interface{}, 0, count)
		for i := 0; i < count; i++ {
			items = append(items, map[string]interface{}{"MetaKey": fmt.Sprintf("other-%d", i)})
		}
		return items
	}
	pageResponse := func(items []interface{}, totalCount int) map[string]interface{} {
		return map[string]interface{}{
			"TotalCount": totalCount,
			"Analyses": map[string]interface{}{
				"Analysis": items,
			},
		}
	}
	targetItem := map[string]interface{}{
		"MetaKey": "target",
		"MetaValue": map[string]interface{}{
			"Project":  "target-project",
			"Logstore": "target-logstore",
			"Region":   "cn-hangzhou",
			"RoleArn":  "acs:ram::1:role/target",
		},
	}

	t.Run("target on second page", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, action string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				assert.Equal(t, "DescribeLogAnalysis", action)
				assert.Equal(t, 100, request["PageSize"])
				switch request["PageNumber"] {
				case 1:
					return pageResponse(otherItems(100), 101), nil
				case 2:
					return pageResponse([]interface{}{targetItem}, 101), nil
				default:
					return nil, fmt.Errorf("unexpected page number %v", request["PageNumber"])
				}
			})
		object, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.NoError(t, err)
		assert.Equal(t, "target", object["MetaKey"])
		assert.Equal(t, 2, calls)
	})

	t.Run("short non-final page continues using TotalCount", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				switch request["PageNumber"] {
				case 1:
					return pageResponse(otherItems(99), 100), nil
				case 2:
					return pageResponse([]interface{}{targetItem}, 100), nil
				default:
					return nil, fmt.Errorf("unexpected page number %v", request["PageNumber"])
				}
			})
		object, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.NoError(t, err)
		assert.Equal(t, "target", object["MetaKey"])
		assert.Equal(t, 2, calls)
	})

	t.Run("missing total count continues to next page", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				response := map[string]interface{}{}
				if request["PageNumber"] == 1 {
					response["Analyses"] = map[string]interface{}{"Analysis": otherItems(2)}
					return response, nil
				}
				response["Analyses"] = map[string]interface{}{"Analysis": []interface{}{targetItem}}
				return response, nil
			})
		object, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.NoError(t, err)
		assert.Equal(t, "target", object["MetaKey"])
		assert.Equal(t, 2, calls)
	})

	t.Run("target on first page among other entries", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				assert.Equal(t, 1, request["PageNumber"])
				return pageResponse([]interface{}{
					map[string]interface{}{"MetaKey": "other"},
					targetItem,
				}, 2), nil
			})
		object, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.NoError(t, err)
		assert.Equal(t, "target", object["MetaKey"])
		assert.Equal(t, 1, calls)
	})

	t.Run("multi-page miss remains incomplete", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				if request["PageNumber"] == 1 {
					return pageResponse(otherItems(100), 102), nil
				}
				return pageResponse(otherItems(2), 102), nil
			})
		_, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.Error(t, err)
		assert.False(t, errs.NotFoundError(err))
		assert.Contains(t, err.Error(), "multi-page scans cannot confirm absence")
		assert.Equal(t, 4, calls)
	})

	t.Run("unstable first scan is confirmed by a second scan", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				switch calls {
				case 1:
					assert.Equal(t, 1, request["PageNumber"])
					return pageResponse(otherItems(100), 101), nil
				case 2:
					assert.Equal(t, 2, request["PageNumber"])
					return pageResponse([]interface{}{}, 100), nil
				case 3:
					assert.Equal(t, 1, request["PageNumber"])
					return pageResponse([]interface{}{targetItem}, 100), nil
				default:
					return nil, fmt.Errorf("unexpected confirmation call %d", calls)
				}
			})
		object, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.NoError(t, err)
		assert.Equal(t, "target", object["MetaKey"])
		assert.Equal(t, 3, calls)
	})

	t.Run("repeated multi-page misses do not prove absence", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				switch calls {
				case 1:
					return pageResponse(otherItems(100), 101), nil
				case 2:
					return pageResponse([]interface{}{}, 100), nil
				case 3:
					return pageResponse(otherItems(100), 101), nil
				case 4:
					return pageResponse([]interface{}{}, 100), nil
				default:
					return nil, fmt.Errorf("unexpected confirmation call %d", calls)
				}
			})
		_, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.Error(t, err)
		assert.False(t, errs.NotFoundError(err))
		assert.Contains(t, err.Error(), "multi-page scans cannot confirm absence")
		assert.Equal(t, 4, calls)
	})

	t.Run("empty analyses", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				return pageResponse([]interface{}{}, 0), nil
			})
		_, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.Error(t, err)
		assert.True(t, errs.NotFoundError(err))
	})

	t.Run("missing analyses key", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				return map[string]interface{}{}, nil
			})
		_, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.Error(t, err)
		assert.True(t, errs.NotFoundError(err))
	})

	t.Run("repeated page is rejected as an error", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				calls++
				return pageResponse(otherItems(100), 1000), nil
			})
		_, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.Error(t, err)
		assert.False(t, errs.NotFoundError(err))
		assert.Contains(t, err.Error(), "repeated page")
		assert.Equal(t, 2, calls)
	})

	t.Run("empty page before total count fails the scan", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				if request["PageNumber"] == 1 {
					return pageResponse(otherItems(100), 150), nil
				}
				return pageResponse([]interface{}{}, 150), nil
			})
		_, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.Error(t, err)
		assert.False(t, errs.NotFoundError(err))
		assert.Contains(t, err.Error(), "empty page")
		assert.Equal(t, 2, calls)
	})

	t.Run("canceled context stops the paged scan", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				assert.Equal(t, 1, request["PageNumber"])
				cancel()
				return pageResponse(otherItems(100), 200), nil
			})
		_, err := service.DescribeNasLogAnalysisWithContext(ctx, "target")
		patches.Reset()
		assert.Error(t, err)
		assert.False(t, errs.NotFoundError(err))
		assert.Contains(t, err.Error(), "context canceled")
		assert.Equal(t, 1, calls)
	})

	t.Run("non-numeric total count returns an error", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				return map[string]interface{}{
					"TotalCount": "not-a-number",
					"Analyses":   map[string]interface{}{"Analysis": otherItems(1)},
				}, nil
			})
		_, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.Error(t, err)
		assert.False(t, errs.NotFoundError(err))
	})

	t.Run("zero total count with non-empty page scans next page", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				if request["PageNumber"] == 1 {
					return pageResponse(otherItems(1), 0), nil
				}
				return pageResponse([]interface{}{}, 0), nil
			})
		_, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.Error(t, err)
		assert.False(t, errs.NotFoundError(err))
		assert.Contains(t, err.Error(), "multi-page scans cannot confirm absence")
		assert.Equal(t, 4, calls)
	})

	t.Run("string total count is parsed", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				if request["PageNumber"] == 1 {
					return map[string]interface{}{
						"TotalCount": "101",
						"Analyses":   map[string]interface{}{"Analysis": otherItems(100)},
					}, nil
				}
				return map[string]interface{}{
					"TotalCount": "101",
					"Analyses":   map[string]interface{}{"Analysis": []interface{}{targetItem}},
				}, nil
			})
		object, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.NoError(t, err)
		assert.Equal(t, "target", object["MetaKey"])
		assert.Equal(t, 2, calls)
	})

	t.Run("unexpected item type", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
			func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				return pageResponse([]interface{}{"bad"}, 1), nil
			})
		_, err := service.DescribeNasLogAnalysis("target")
		patches.Reset()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unexpected Analyses.Analysis item type")
	})
}

func testNasLogAnalysisResourceWithTimeouts(createTimeout, readTimeout time.Duration) *schema.Resource {
	baseResource := acctest.Provider.ResourcesMap["alicloud_nas_log_analysis"]
	resourceCopy := *baseResource
	resourceCopy.Timeouts = &schema.ResourceTimeout{
		Create: schema.DefaultTimeout(createTimeout),
		Read:   schema.DefaultTimeout(readTimeout),
		Delete: schema.DefaultTimeout(time.Minute),
	}
	return &resourceCopy
}

func testNasLogAnalysisCreateData(r *schema.Resource) *schema.ResourceData {
	d := r.Data(nil)
	_ = d.Set("file_system_id", "fs-create-deadline")
	return d
}

func TestUnitAliCloudNasLogAnalysisReadServer5xxRetryBudget(t *testing.T) {
	service := nas.NewNasServiceV2(&client.AliyunClient{})
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
		func(_ *client.AliyunClient, _ context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			calls++
			assert.Equal(t, "DescribeLogAnalysis", action)
			return nil, &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("InternalError"), StatusCode: tea.Int(500)}
		})
	defer patches.Reset()
	_, err := service.DescribeNasLogAnalysis("target")
	assert.Error(t, err)
	assert.False(t, errs.NotFoundError(err))
	assert.Contains(t, err.Error(), "InternalError")
	assert.Equal(t, 3, calls)
}

func TestUnitAliCloudNasLogAnalysisRefreshRecoversAfterUnstablePage(t *testing.T) {
	r := testNasLogAnalysisResourceWithTimeouts(5*time.Second, 5*time.Second)
	testClient := &client.AliyunClient{RegionId: "cn-hangzhou"}
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
		func(_ *client.AliyunClient, _ context.Context, _ string, _ string, action string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
			calls++
			assert.Equal(t, "DescribeLogAnalysis", action)
			response := func(items []interface{}, total int) map[string]interface{} {
				return map[string]interface{}{"TotalCount": total, "Analyses": map[string]interface{}{"Analysis": items}}
			}
			switch calls {
			case 1:
				assert.Equal(t, 1, request["PageNumber"])
				return response([]interface{}{map[string]interface{}{"MetaKey": "other"}}, 2), nil
			case 2:
				assert.Equal(t, 2, request["PageNumber"])
				return response([]interface{}{}, 1), nil
			case 3:
				assert.Equal(t, 1, request["PageNumber"])
				return response([]interface{}{map[string]interface{}{
					"MetaKey": "target",
					"MetaValue": map[string]interface{}{
						"Project": "recovered-project", "Logstore": "recovered-logstore", "Region": "cn-hangzhou", "RoleArn": "arn",
					},
				}}, 1), nil
			default:
				return nil, fmt.Errorf("unexpected confirmation call %d", calls)
			}
		})
	defer patches.Reset()

	refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), &sdkterraform.InstanceState{
		ID:         "target",
		Attributes: map[string]string{"id": "target", "file_system_id": "target"},
	}, testClient)
	assert.False(t, diags.HasError(), fmt.Sprint(diags))
	require.NotNil(t, refreshed)
	assert.Equal(t, "target", refreshed.ID)
	assert.Equal(t, "recovered-project", refreshed.Attributes["project"])
	assert.Equal(t, 3, calls)
}

func TestUnitAliCloudNasLogAnalysisRefreshPreservesIdentityWhenMultiPageAbsenceIsUnconfirmed(t *testing.T) {
	r := testNasLogAnalysisResourceWithTimeouts(5*time.Second, 5*time.Second)
	testClient := &client.AliyunClient{RegionId: "cn-hangzhou"}
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
		func(_ *client.AliyunClient, _ context.Context, _ string, _ string, action string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
			calls++
			assert.Equal(t, "DescribeLogAnalysis", action)
			response := func(items []interface{}, total int) map[string]interface{} {
				return map[string]interface{}{"TotalCount": total, "Analyses": map[string]interface{}{"Analysis": items}}
			}
			if calls%2 == 1 {
				assert.Equal(t, 1, request["PageNumber"])
				return response([]interface{}{map[string]interface{}{"MetaKey": "other"}}, 2), nil
			}
			assert.Equal(t, 2, request["PageNumber"])
			return response([]interface{}{}, 1), nil
		})
	defer patches.Reset()

	refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), &sdkterraform.InstanceState{
		ID:         "target",
		Attributes: map[string]string{"id": "target", "file_system_id": "target", "project": "original"},
	}, testClient)
	assert.True(t, diags.HasError())
	assert.Contains(t, fmt.Sprint(diags), "multi-page scans cannot confirm absence")
	require.NotNil(t, refreshed)
	assert.Equal(t, "target", refreshed.ID)
	assert.Equal(t, "original", refreshed.Attributes["project"])
	assert.Equal(t, 4, calls)
}

func TestUnitAliCloudNasLogAnalysisCreateReadPreservesIdentityWhenMultiPageAbsenceIsUnconfirmed(t *testing.T) {
	r := testNasLogAnalysisResourceWithTimeouts(5*time.Second, 5*time.Second)
	d := testNasLogAnalysisCreateData(r)
	createCalls := 0
	describeCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
		func(_ *client.AliyunClient, _ context.Context, _ string, _ string, action string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
			if action == "CreateLogAnalysis" {
				createCalls++
				return map[string]interface{}{}, nil
			}
			assert.Equal(t, "DescribeLogAnalysis", action)
			describeCalls++
			response := func(items []interface{}, total int) map[string]interface{} {
				return map[string]interface{}{"TotalCount": total, "Analyses": map[string]interface{}{"Analysis": items}}
			}
			if describeCalls%2 == 1 {
				assert.Equal(t, 1, request["PageNumber"])
				return response([]interface{}{map[string]interface{}{"MetaKey": "other"}}, 2), nil
			}
			assert.Equal(t, 2, request["PageNumber"])
			return response([]interface{}{}, 1), nil
		})
	defer patches.Reset()
	diags := r.CreateContext(context.Background(), d, &client.AliyunClient{})
	assert.True(t, diags.HasError())
	assert.Contains(t, fmt.Sprint(diags), "multi-page scans cannot confirm absence")
	assert.Equal(t, "fs-create-deadline", d.Id())
	assert.Equal(t, 1, createCalls)
	assert.Equal(t, 4, describeCalls)
}

func TestUnitAliCloudNasLogAnalysisCreateReadUsesCreateDeadline(t *testing.T) {
	r := testNasLogAnalysisResourceWithTimeouts(250*time.Millisecond, 5*time.Second)
	d := testNasLogAnalysisCreateData(r)
	start := time.Now()
	createCalls := 0
	var readDeadline time.Time
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
		func(_ *client.AliyunClient, ctx context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			switch action {
			case "CreateLogAnalysis":
				createCalls++
				time.Sleep(100 * time.Millisecond)
				return map[string]interface{}{}, nil
			case "DescribeLogAnalysis":
				deadline, ok := ctx.Deadline()
				assert.True(t, ok)
				readDeadline = deadline
				<-ctx.Done()
				return nil, ctx.Err()
			default:
				return nil, fmt.Errorf("unexpected action %s", action)
			}
		})
	defer patches.Reset()
	diags := r.CreateContext(context.Background(), d, &client.AliyunClient{})
	elapsed := time.Since(start)
	assert.False(t, diags.HasError())
	assert.Len(t, diags, 1)
	assert.Equal(t, diag.Warning, diags[0].Severity)
	assert.Contains(t, fmt.Sprint(diags), "context deadline exceeded")
	assert.Equal(t, "fs-create-deadline", d.Id())
	assert.Equal(t, 1, createCalls)
	assert.Less(t, elapsed, 2*time.Second)
	assert.False(t, readDeadline.IsZero())
	assert.WithinDuration(t, start.Add(250*time.Millisecond), readDeadline, 120*time.Millisecond)
}

func TestUnitAliCloudNasLogAnalysisCreateTimeoutStateRecovery(t *testing.T) {
	const fileSystemID = "fs-create-deadline"
	r := testNasLogAnalysisResourceWithTimeouts(150*time.Millisecond, 5*time.Second)
	testClient := &client.AliyunClient{RegionId: "cn-hangzhou"}
	createCalls := 0
	describeCalls := 0
	var firstReadDeadline time.Time
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
		func(_ *client.AliyunClient, ctx context.Context, _ string, _ string, action string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
			switch action {
			case "CreateLogAnalysis":
				createCalls++
				assert.Equal(t, fileSystemID, request["FileSystemId"])
				return map[string]interface{}{}, nil
			case "DescribeLogAnalysis":
				describeCalls++
				if describeCalls == 1 {
					deadline, ok := ctx.Deadline()
					assert.True(t, ok)
					firstReadDeadline = deadline
					<-ctx.Done()
					return nil, ctx.Err()
				}
				return map[string]interface{}{
					"TotalCount": 1,
					"Analyses": map[string]interface{}{"Analysis": []interface{}{
						map[string]interface{}{
							"MetaKey": fileSystemID,
							"MetaValue": map[string]interface{}{
								"Project":  "recovered-project",
								"Logstore": "recovered-logstore",
								"Region":   "cn-hangzhou",
								"RoleArn":  "acs:ram::1:role/recovered",
							},
						},
					}},
				}, nil
			default:
				return nil, fmt.Errorf("unexpected action %s", action)
			}
		})
	defer patches.Reset()

	config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"file_system_id": fileSystemID})
	createDiff, err := r.Diff(context.Background(), nil, config, testClient)
	require.NoError(t, err)
	require.NotNil(t, createDiff)
	require.False(t, createDiff.Empty())

	applied, applyDiags := r.Apply(context.Background(), nil, createDiff, testClient)
	assert.False(t, applyDiags.HasError(), fmt.Sprint(applyDiags))
	require.Len(t, applyDiags, 1)
	assert.Equal(t, diag.Warning, applyDiags[0].Severity)
	assert.Contains(t, applyDiags[0].Summary, "post-create read did not finish")
	assert.Contains(t, applyDiags[0].Detail, context.DeadlineExceeded.Error())
	require.NotNil(t, applied)
	assert.False(t, applied.Tainted)
	assert.Equal(t, fileSystemID, applied.ID)
	assert.Equal(t, fileSystemID, applied.Attributes["file_system_id"])
	assert.Equal(t, 1, createCalls)
	assert.Equal(t, 1, describeCalls)
	assert.NotZero(t, firstReadDeadline)

	refreshed, refreshDiags := r.RefreshWithoutUpgrade(context.Background(), applied, testClient)
	assert.False(t, refreshDiags.HasError(), fmt.Sprint(refreshDiags))
	require.NotNil(t, refreshed)
	assert.Equal(t, fileSystemID, refreshed.ID)
	assert.Equal(t, "recovered-project", refreshed.Attributes["project"])
	assert.Equal(t, "recovered-logstore", refreshed.Attributes["logstore"])
	assert.Equal(t, "cn-hangzhou", refreshed.Attributes["region"])
	assert.Equal(t, "acs:ram::1:role/recovered", refreshed.Attributes["role_arn"])
	assert.Equal(t, 1, createCalls)
	assert.Equal(t, 2, describeCalls)

	plan, err := r.Diff(context.Background(), refreshed, config, testClient)
	require.NoError(t, err)
	assert.True(t, plan == nil || plan.Empty(), "expected an empty plan, got %#v", plan)
	if plan != nil {
		assert.False(t, plan.RequiresNew())
		assert.False(t, plan.Destroy)
		assert.False(t, plan.DestroyTainted)
	}
	assert.Equal(t, 1, createCalls)
	assert.Equal(t, 2, describeCalls)
}

func TestUnitAliCloudNasLogAnalysisCreateReadKeepsRemainingCreateBudget(t *testing.T) {
	createTimeout := 2 * time.Second
	readTimeout := 50 * time.Millisecond
	r := testNasLogAnalysisResourceWithTimeouts(createTimeout, readTimeout)
	d := testNasLogAnalysisCreateData(r)
	start := time.Now()
	var readDeadline time.Time
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
		func(_ *client.AliyunClient, ctx context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			switch action {
			case "CreateLogAnalysis":
				return map[string]interface{}{}, nil
			case "DescribeLogAnalysis":
				deadline, ok := ctx.Deadline()
				assert.True(t, ok)
				readDeadline = deadline
				return map[string]interface{}{
					"TotalCount": 1,
					"Analyses": map[string]interface{}{"Analysis": []interface{}{
						map[string]interface{}{
							"MetaKey":   "fs-create-deadline",
							"MetaValue": map[string]interface{}{"Project": "p", "Logstore": "l", "Region": "cn-hangzhou", "RoleArn": "arn"},
						},
					}},
				}, nil
			default:
				return nil, fmt.Errorf("unexpected action %s", action)
			}
		})
	defer patches.Reset()
	diags := r.CreateContext(context.Background(), d, &client.AliyunClient{})
	assert.False(t, diags.HasError())
	assert.False(t, readDeadline.IsZero())
	assert.WithinDuration(t, start.Add(createTimeout), readDeadline, 200*time.Millisecond)
}

func TestUnitAliCloudNasLogAnalysisCreateRetriesIdempotentTransientFailures(t *testing.T) {
	testCases := map[string]error{
		"service unavailable": &tea.SDKError{Code: tea.String("ServiceUnavailable"), Message: tea.String("ServiceUnavailable"), StatusCode: tea.Int(503)},
		"unexpected eof":      io.ErrUnexpectedEOF,
		"internal error":      &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("InternalError"), StatusCode: tea.Int(500)},
	}
	for name, firstErr := range testCases {
		t.Run(name, func(t *testing.T) {
			r := testNasLogAnalysisResourceWithTimeouts(5*time.Second, 5*time.Second)
			d := testNasLogAnalysisCreateData(r)
			createCalls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
				func(_ *client.AliyunClient, _ context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
					switch action {
					case "CreateLogAnalysis":
						createCalls++
						if createCalls == 1 {
							return nil, firstErr
						}
						return map[string]interface{}{}, nil
					case "DescribeLogAnalysis":
						return map[string]interface{}{
							"TotalCount": 1,
							"Analyses": map[string]interface{}{"Analysis": []interface{}{map[string]interface{}{
								"MetaKey": "fs-create-deadline", "MetaValue": map[string]interface{}{},
							}}},
						}, nil
					default:
						return nil, fmt.Errorf("unexpected action %s", action)
					}
				})
			defer patches.Reset()
			diags := r.CreateContext(context.Background(), d, &client.AliyunClient{})
			assert.False(t, diags.HasError(), fmt.Sprint(diags))
			assert.Equal(t, "fs-create-deadline", d.Id())
			assert.Equal(t, 2, createCalls)
		})
	}
}

func TestUnitAliCloudNasLogAnalysisCreateCancelledBeforeDispatchHasNoIdentity(t *testing.T) {
	const fileSystemID = "fs-create-deadline"
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	expiredCtx, cancelExpired := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancelExpired()
	testCases := map[string]context.Context{"canceled": canceledCtx, "expired": expiredCtx}
	for name, ctx := range testCases {
		t.Run(name, func(t *testing.T) {
			r := testNasLogAnalysisResourceWithTimeouts(5*time.Second, 5*time.Second)
			testClient := &client.AliyunClient{RegionId: "cn-hangzhou"}
			createCalls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
				func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
					createCalls++
					return map[string]interface{}{}, nil
				})
			defer patches.Reset()
			config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"file_system_id": fileSystemID})
			createDiff, err := r.Diff(context.Background(), nil, config, testClient)
			require.NoError(t, err)
			applied, diags := r.Apply(ctx, nil, createDiff, testClient)
			assert.True(t, diags.HasError())
			if applied != nil {
				assert.Empty(t, applied.ID)
			}
			assert.Zero(t, createCalls)
		})
	}
}

func TestUnitAliCloudNasLogAnalysisCreateRejectsEmptyIdentityBeforeDispatch(t *testing.T) {
	r := testNasLogAnalysisResourceWithTimeouts(5*time.Second, 5*time.Second)
	d := testNasLogAnalysisCreateData(r)
	require.NoError(t, d.Set("file_system_id", ""))
	createCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
		func(_ *client.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			createCalls++
			return nil, io.ErrUnexpectedEOF
		})
	defer patches.Reset()
	diags := r.CreateContext(context.Background(), d, &client.AliyunClient{})
	assert.True(t, diags.HasError())
	assert.Contains(t, fmt.Sprint(diags), "file_system_id must not be empty")
	assert.Empty(t, d.Id())
	assert.Zero(t, createCalls)
}

func TestUnitAliCloudNasLogAnalysisCreatePreservesIdentityFromEarlierUnknownAttempt(t *testing.T) {
	const fileSystemID = "fs-create-deadline"
	r := testNasLogAnalysisResourceWithTimeouts(5*time.Second, 5*time.Second)
	testClient := &client.AliyunClient{RegionId: "cn-hangzhou"}
	createCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
		func(_ *client.AliyunClient, _ context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			assert.Equal(t, "CreateLogAnalysis", action)
			createCalls++
			if createCalls == 1 {
				return nil, io.ErrUnexpectedEOF
			}
			return nil, &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("rejected"), StatusCode: tea.Int(400)}
		})
	defer patches.Reset()
	config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"file_system_id": fileSystemID})
	createDiff, err := r.Diff(context.Background(), nil, config, testClient)
	require.NoError(t, err)
	applied, diags := r.Apply(context.Background(), nil, createDiff, testClient)
	assert.True(t, diags.HasError())
	require.NotNil(t, applied)
	assert.Equal(t, fileSystemID, applied.ID)
	assert.Equal(t, fileSystemID, applied.Attributes["file_system_id"])
	assert.Equal(t, 2, createCalls)
}

func TestUnitAliCloudNasLogAnalysisCreateDefiniteOutcomesAtDeadlineHaveNoIdentity(t *testing.T) {
	const fileSystemID = "fs-create-deadline"
	testCases := map[string]func(context.Context) error{
		"business rejection": func(ctx context.Context) error {
			return &tea.SDKError{Code: tea.String("InvalidFileSystem.NotFound"), Message: tea.String("file system does not exist"), StatusCode: tea.Int(400)}
		},
		"request not sent": func(ctx context.Context) error {
			return fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, ctx.Err())
		},
	}
	for name, outcome := range testCases {
		t.Run(name, func(t *testing.T) {
			r := testNasLogAnalysisResourceWithTimeouts(100*time.Millisecond, 5*time.Second)
			testClient := &client.AliyunClient{RegionId: "cn-hangzhou"}
			createCalls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
				func(_ *client.AliyunClient, ctx context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
					assert.Equal(t, "CreateLogAnalysis", action)
					createCalls++
					<-ctx.Done()
					return nil, outcome(ctx)
				})
			defer patches.Reset()
			config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"file_system_id": fileSystemID})
			createDiff, err := r.Diff(context.Background(), nil, config, testClient)
			require.NoError(t, err)
			applied, diags := r.Apply(context.Background(), nil, createDiff, testClient)
			assert.True(t, diags.HasError())
			if applied != nil {
				assert.Empty(t, applied.ID)
			}
			assert.Equal(t, 1, createCalls)
		})
	}
}

func TestUnitAliCloudNasLogAnalysisCreatePreservesIdentityForUnknownOutcome(t *testing.T) {
	const fileSystemID = "fs-create-deadline"
	r := testNasLogAnalysisResourceWithTimeouts(100*time.Millisecond, 5*time.Second)
	testClient := &client.AliyunClient{RegionId: "cn-hangzhou"}
	createCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
		func(_ *client.AliyunClient, ctx context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			assert.Equal(t, "CreateLogAnalysis", action)
			createCalls++
			<-ctx.Done()
			return nil, ctx.Err()
		})
	defer patches.Reset()
	config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"file_system_id": fileSystemID})
	createDiff, err := r.Diff(context.Background(), nil, config, testClient)
	require.NoError(t, err)
	applied, diags := r.Apply(context.Background(), nil, createDiff, testClient)
	assert.True(t, diags.HasError())
	assert.Contains(t, fmt.Sprint(diags), context.DeadlineExceeded.Error())
	require.NotNil(t, applied)
	assert.Equal(t, fileSystemID, applied.ID)
	assert.Equal(t, fileSystemID, applied.Attributes["file_system_id"])
	assert.Equal(t, 1, createCalls)
}

func TestUnitAliCloudNasLogAnalysisCreateTerminalRejectionHasNoIdentity(t *testing.T) {
	r := testNasLogAnalysisResourceWithTimeouts(5*time.Second, 5*time.Second)
	d := testNasLogAnalysisCreateData(r)
	createCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
		func(_ *client.AliyunClient, _ context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			assert.Equal(t, "CreateLogAnalysis", action)
			createCalls++
			return nil, &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("invalid file system"), StatusCode: tea.Int(400)}
		})
	defer patches.Reset()
	diags := r.CreateContext(context.Background(), d, &client.AliyunClient{})
	assert.True(t, diags.HasError())
	assert.Empty(t, d.Id())
	assert.Equal(t, 1, createCalls)
}

func TestUnitAliCloudNasLogAnalysisCreateReadHonorsCallerCancellation(t *testing.T) {
	r := testNasLogAnalysisResourceWithTimeouts(5*time.Second, 5*time.Second)
	d := testNasLogAnalysisCreateData(r)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	start := time.Now()
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext",
		func(_ *client.AliyunClient, ctx context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			switch action {
			case "CreateLogAnalysis":
				return map[string]interface{}{}, nil
			case "DescribeLogAnalysis":
				cancel()
				<-ctx.Done()
				return nil, ctx.Err()
			default:
				return nil, fmt.Errorf("unexpected action %s", action)
			}
		})
	defer patches.Reset()
	diags := r.CreateContext(ctx, d, &client.AliyunClient{})
	elapsed := time.Since(start)
	assert.True(t, diags.HasError())
	assert.Contains(t, fmt.Sprint(diags), "context canceled")
	assert.Less(t, elapsed, 2*time.Second)
}

// Test Nas LogAnalysis. <<< Resource test cases.
