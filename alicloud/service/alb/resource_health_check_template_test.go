package alb_test

// collection-order: bypass health_check_codes -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/alb"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudAlbHealthCheckTemplate_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_health_check_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbHealthCheckTemplateMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeAlbHealthCheckTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbhealthchecktemplate%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlbHealthCheckTemplateBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_template_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_template_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_template_name": name + "测试",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_template_name": name + "测试",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_connect_port": "8080",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_connect_port": "8080",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_host": "tf-testAcc.com",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_host": "tf-testAcc.com",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_http_version": "HTTP1.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_http_version": "HTTP1.0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_interval": "20",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval": "20",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_method": "GET",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_method": "GET",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_path": "/tf-testAcc",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_path": "/tf-testAcc",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_timeout": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_timeout": "60",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold": "6",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"healthy_threshold": "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"unhealthy_threshold": "6",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"unhealthy_threshold": "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_codes": []string{"http_2xx", "http_3xx", "http_4xx"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_codes.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_host":         acctest.REMOVEKEY,
					"health_check_http_version": acctest.REMOVEKEY,
					"health_check_method":       acctest.REMOVEKEY,
					"health_check_path":         acctest.REMOVEKEY,
					"health_check_protocol":     "TCP",
					"health_check_codes":        acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_host":         acctest.REMOVEKEY,
						"health_check_http_version": acctest.REMOVEKEY,
						"health_check_method":       acctest.REMOVEKEY,
						"health_check_path":         acctest.REMOVEKEY,
						"health_check_protocol":     "TCP",
						"health_check_codes.#":      "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_host":         "tf-testAcc.com",
					"health_check_http_version": "HTTP1.1",
					"health_check_method":       "GET",
					"health_check_path":         "/tf-testAcc",
					"health_check_protocol":     "HTTP",
					"health_check_codes":        []string{"http_2xx", "http_3xx", "http_4xx"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_host":         "tf-testAcc.com",
						"health_check_http_version": "HTTP1.1",
						"health_check_method":       "GET",
						"health_check_path":         "/tf-testAcc",
						"health_check_protocol":     "HTTP",
						"health_check_codes.#":      "3",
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

func TestAccAliCloudAlbHealthCheckTemplate_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_health_check_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbHealthCheckTemplateMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeAlbHealthCheckTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbhealthchecktemplate%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlbHealthCheckTemplateBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_template_name": name,
					"health_check_connect_port":  "8080",
					"health_check_host":          "tf-testAcc.com",
					"health_check_http_version":  "HTTP1.0",
					"health_check_interval":      "20",
					"health_check_method":        "GET",
					"health_check_path":          "/tf-testAcc",
					"health_check_protocol":      "HTTP",
					"health_check_timeout":       "60",
					"healthy_threshold":          "6",
					"unhealthy_threshold":        "6",
					"health_check_codes":         []string{"http_2xx", "http_3xx", "http_4xx"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_template_name": name,
						"health_check_connect_port":  "8080",
						"health_check_host":          "tf-testAcc.com",
						"health_check_http_version":  "HTTP1.0",
						"health_check_interval":      "20",
						"health_check_method":        "GET",
						"health_check_path":          "/tf-testAcc",
						"health_check_protocol":      "HTTP",
						"health_check_timeout":       "60",
						"healthy_threshold":          "6",
						"unhealthy_threshold":        "6",
						"health_check_codes.#":       "3",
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

func TestAccAliCloudAlbHealthCheckTemplate_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_health_check_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbHealthCheckTemplateMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeAlbHealthCheckTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbhealthchecktemplate%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlbHealthCheckTemplateBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_template_name": name,
					"health_check_protocol":      "TCP",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_template_name": name,
						"health_check_protocol":      "TCP",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_template_name": name + "测试",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_template_name": name + "测试",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_connect_port": "8080",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_connect_port": "8080",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_interval": "20",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval": "20",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_timeout": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_timeout": "60",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold": "6",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"healthy_threshold": "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"unhealthy_threshold": "6",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"unhealthy_threshold": "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_host":         "tf-testAcc.com",
					"health_check_http_version": "HTTP1.1",
					"health_check_method":       "GET",
					"health_check_path":         "/tf-testAcc",
					"health_check_protocol":     "HTTP",
					"health_check_codes":        []string{"http_2xx", "http_3xx", "http_4xx"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_host":         "tf-testAcc.com",
						"health_check_http_version": "HTTP1.1",
						"health_check_method":       "GET",
						"health_check_path":         "/tf-testAcc",
						"health_check_protocol":     "HTTP",
						"health_check_codes.#":      "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_host":         acctest.REMOVEKEY,
					"health_check_http_version": acctest.REMOVEKEY,
					"health_check_method":       acctest.REMOVEKEY,
					"health_check_path":         acctest.REMOVEKEY,
					"health_check_protocol":     "TCP",
					"health_check_codes":        acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_host":         acctest.REMOVEKEY,
						"health_check_http_version": acctest.REMOVEKEY,
						"health_check_method":       acctest.REMOVEKEY,
						"health_check_path":         acctest.REMOVEKEY,
						"health_check_protocol":     "TCP",
						"health_check_codes.#":      "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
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

func TestAccAliCloudAlbHealthCheckTemplate_basic1_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_health_check_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbHealthCheckTemplateMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeAlbHealthCheckTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbhealthchecktemplate%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlbHealthCheckTemplateBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_template_name": name,
					"health_check_connect_port":  "8080",
					"health_check_interval":      "20",
					"health_check_protocol":      "TCP",
					"health_check_timeout":       "60",
					"healthy_threshold":          "6",
					"unhealthy_threshold":        "6",
					"resource_group_id":          "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_template_name": name,
						"health_check_connect_port":  "8080",
						"health_check_interval":      "20",
						"health_check_protocol":      "TCP",
						"health_check_timeout":       "60",
						"healthy_threshold":          "6",
						"unhealthy_threshold":        "6",
						"resource_group_id":          acctest.CHECKSET,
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

var AliCloudAlbHealthCheckTemplateMap0 = map[string]string{
	"health_check_connect_port": acctest.CHECKSET,
	"health_check_host":         acctest.CHECKSET,
	"health_check_http_version": acctest.CHECKSET,
	"health_check_interval":     acctest.CHECKSET,
	"health_check_method":       acctest.CHECKSET,
	"health_check_path":         acctest.CHECKSET,
	"health_check_protocol":     acctest.CHECKSET,
	"health_check_timeout":      acctest.CHECKSET,
	"healthy_threshold":         acctest.CHECKSET,
	"unhealthy_threshold":       acctest.CHECKSET,
	"health_check_codes.#":      acctest.CHECKSET,
}

var AliCloudAlbHealthCheckTemplateMap1 = map[string]string{
	"health_check_connect_port": acctest.CHECKSET,
	"health_check_interval":     acctest.CHECKSET,
	"health_check_protocol":     acctest.CHECKSET,
	"health_check_timeout":      acctest.CHECKSET,
	"healthy_threshold":         acctest.CHECKSET,
	"unhealthy_threshold":       acctest.CHECKSET,
}

func AliCloudAlbHealthCheckTemplateBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

`, name)
}

// startAlbUnitTestServer starts a plain-HTTP ALB endpoint for local unit tests
// and clears proxy variables so the transport reaches it directly.
func startAlbUnitTestServer(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	for _, proxy := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(proxy, "")
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	return endpoint
}

// newAlbUnitTestClient builds a client that talks to the scripted local
// endpoint with static test credentials. A non-empty AccountType keeps
// endpoint resolution local.
func newAlbUnitTestClient(t *testing.T, endpoint string) *tfclient.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	conf := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "Normal", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	httpClient, err := tfclient.NewClient(conf)
	if err != nil {
		t.Fatal(err)
	}
	if endpoint != "" {
		endpoints.Store("alb", endpoint)
	}
	return httpClient
}

func writeAlbUnitJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func countAlbUnitAction(actions []string, action string) int {
	count := 0
	for _, recorded := range actions {
		if recorded == action {
			count++
		}
	}
	return count
}

func TestUnitAliCloudAlbHealthCheckTemplate(t *testing.T) {
	p := map[string]*schema.Resource{
		"alicloud_alb_health_check_template": alb.ResourceHealthCheckTemplate(),
	}
	resourceSchema := p["alicloud_alb_health_check_template"]
	newData := func(newResource bool) *schema.ResourceData {
		d, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, nil)
		if newResource {
			d.MarkNewResource()
		}
		for key, value := range map[string]interface{}{
			"health_check_template_name": "health_check_template_name",
			"health_check_protocol":      "HTTP",
			"dry_run":                    false,
			"health_check_codes":         []string{"http_3xx", "http_4xx"},
			"health_check_connect_port":  8080,
			"health_check_host":          "www.test.com",
			"health_check_http_version":  "HTTP1.0",
			"health_check_interval":      2,
			"health_check_method":        "GET",
			"health_check_path":          "/test",
			"health_check_timeout":       50,
			"healthy_threshold":          5,
			"unhealthy_threshold":        5,
		} {
			if err := d.Set(key, value); err != nil {
				t.Fatalf("setting %s: %v", key, err)
			}
		}
		return d
	}
	updateData := func(t *testing.T) *schema.ResourceData {
		t.Helper()
		base := newData(false)
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"health_check_codes", "health_check_connect_port", "health_check_host", "health_check_http_version", "health_check_interval", "health_check_method", "health_check_path", "health_check_protocol", "health_check_template_name", "health_check_timeout", "healthy_threshold", "unhealthy_threshold", "dry_run"} {
			switch resourceSchema.Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: base.Get(key).(string), New: base.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(base.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(base.Get(key).(int)), New: strconv.Itoa(3)}
			case schema.TypeList:
				diff.Attributes[key+".#"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes[key+".0"] = &terraform.ResourceAttrDiff{Old: "", New: "http_3xx"}
				diff.Attributes[key+".1"] = &terraform.ResourceAttrDiff{Old: "", New: "http_4xx"}
			}
		}
		resourceData1, err := schema.InternalMap(resourceSchema.Schema).Data(nil, diff)
		if err != nil {
			t.Fatal(err)
		}
		resourceData1.SetId("MockHealthCheckTemplateId")
		return resourceData1
	}
	deleteData := func() *schema.ResourceData {
		d := newData(false)
		d.SetId("MockHealthCheckTemplateId")
		return d
	}
	readData := func() *schema.ResourceData {
		d := newData(false)
		d.SetId("MockHealthCheckTemplateId")
		return d
	}
	readResponse := `{"HealthCheckTemplateId":"MockHealthCheckTemplateId","HealthCheckCodes":["http_3xx","http_4xx"],"HealthCheckConnectPort":8080,"HealthCheckInterval":2,"HealthCheckProtocol":"HTTP","HealthCheckMethod":"GET","HealthCheckPath":"/test","HealthCheckHost":"www.test.com","HealthCheckHttpVersion":"HTTP1.0","HealthCheckTemplateName":"health_check_template_name","HealthCheckTimeout":50,"HealthyThreshold":5,"UnhealthyThreshold":5,"ResourceGroupId":"rg-test"}`
	const createResponse = `{"HealthCheckTemplateId":"MockHealthCheckTemplateId"}`
	const emptyResponse = `{}`
	errorBody := func(code string) string {
		return `{"Code":"` + code + `","Message":"` + code + `","RequestId":"unit-test"}`
	}
	scripted := func(t *testing.T, answer func(action string, attempt int) (int, string)) (*tfclient.AliyunClient, func() []string) {
		t.Helper()
		var mu sync.Mutex
		var actions []string
		attempts := map[string]int{}
		endpoint := startAlbUnitTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parsing request form: %v", err)
				return
			}
			action := r.Form.Get("Action")
			mu.Lock()
			actions = append(actions, action)
			attempts[action]++
			attempt := attempts[action]
			mu.Unlock()
			status, body := answer(action, attempt)
			writeAlbUnitJSON(w, status, body)
		})
		return newAlbUnitTestClient(t, endpoint), func() []string {
			mu.Lock()
			defer mu.Unlock()
			return append([]string(nil), actions...)
		}
	}

	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		client, actions := scripted(t, func(action string, _ int) (int, string) {
			return http.StatusBadRequest, errorBody("loadEndpoint error")
		})
		err := resourceSchema.Create(newData(true), client)
		assert.NotNil(t, err)
		assert.Equal(t, 1, countAlbUnitAction(actions(), "CreateHealthCheckTemplate"))
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		client, actions := scripted(t, func(action string, attempt int) (int, string) {
			if action == "CreateHealthCheckTemplate" && attempt == 1 {
				return http.StatusBadRequest, errorBody("IdempotenceProcessing")
			}
			return http.StatusBadRequest, errorBody("NonRetryableError")
		})
		err := resourceSchema.Create(newData(true), client)
		assert.NotNil(t, err)
		assert.Equal(t, 2, countAlbUnitAction(actions(), "CreateHealthCheckTemplate"))
	})
	t.Run("CreateNormal", func(t *testing.T) {
		d := newData(true)
		client, actions := scripted(t, func(action string, _ int) (int, string) {
			switch action {
			case "CreateHealthCheckTemplate":
				return http.StatusOK, createResponse
			case "GetHealthCheckTemplateAttribute":
				return http.StatusOK, readResponse
			}
			return http.StatusBadRequest, errorBody("UnexpectedAction")
		})
		err := resourceSchema.Create(d, client)
		assert.Nil(t, err)
		assert.Equal(t, "MockHealthCheckTemplateId", d.Id())
		assert.Equal(t, "www.test.com", d.Get("health_check_host"))
		assert.Equal(t, "health_check_template_name", d.Get("health_check_template_name"))
		assert.Equal(t, 1, countAlbUnitAction(actions(), "CreateHealthCheckTemplate"))
	})

	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		client, actions := scripted(t, func(action string, _ int) (int, string) {
			return http.StatusBadRequest, errorBody("loadEndpoint error")
		})
		err := resourceSchema.Update(updateData(t), client)
		assert.NotNil(t, err)
		assert.Equal(t, 1, countAlbUnitAction(actions(), "UpdateHealthCheckTemplateAttribute"))
	})
	t.Run("UpdateHealthCheckTemplateAttributeAbnormal", func(t *testing.T) {
		client, actions := scripted(t, func(action string, attempt int) (int, string) {
			if action == "UpdateHealthCheckTemplateAttribute" && attempt == 1 {
				return http.StatusBadRequest, errorBody("IdempotenceProcessing")
			}
			return http.StatusBadRequest, errorBody("NonRetryableError")
		})
		err := resourceSchema.Update(updateData(t), client)
		assert.NotNil(t, err)
		assert.Equal(t, 2, countAlbUnitAction(actions(), "UpdateHealthCheckTemplateAttribute"))
	})
	t.Run("UpdateHealthCheckTemplateAttributeNormal", func(t *testing.T) {
		client, actions := scripted(t, func(action string, _ int) (int, string) {
			switch action {
			case "UpdateHealthCheckTemplateAttribute":
				return http.StatusOK, emptyResponse
			case "GetHealthCheckTemplateAttribute":
				return http.StatusOK, readResponse
			}
			return http.StatusBadRequest, errorBody("UnexpectedAction")
		})
		err := resourceSchema.Update(updateData(t), client)
		assert.Nil(t, err)
		assert.Equal(t, 1, countAlbUnitAction(actions(), "UpdateHealthCheckTemplateAttribute"))
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		client, actions := scripted(t, func(action string, _ int) (int, string) {
			return http.StatusBadRequest, errorBody("loadEndpoint error")
		})
		err := resourceSchema.Delete(deleteData(), client)
		assert.NotNil(t, err)
		assert.Equal(t, 1, countAlbUnitAction(actions(), "DeleteHealthCheckTemplates"))
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		client, actions := scripted(t, func(action string, attempt int) (int, string) {
			if action == "DeleteHealthCheckTemplates" && attempt == 1 {
				return http.StatusBadRequest, errorBody("IdempotenceProcessing")
			}
			return http.StatusBadRequest, errorBody("NonRetryableError")
		})
		err := resourceSchema.Delete(deleteData(), client)
		assert.NotNil(t, err)
		assert.Equal(t, 2, countAlbUnitAction(actions(), "DeleteHealthCheckTemplates"))
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		client, actions := scripted(t, func(action string, _ int) (int, string) {
			if action == "DeleteHealthCheckTemplates" {
				return http.StatusOK, emptyResponse
			}
			return http.StatusBadRequest, errorBody("UnexpectedAction")
		})
		err := resourceSchema.Delete(deleteData(), client)
		assert.Nil(t, err)
		assert.Equal(t, 1, countAlbUnitAction(actions(), "DeleteHealthCheckTemplates"))
	})
	t.Run("DeleteNonRetryableError", func(t *testing.T) {
		client, actions := scripted(t, func(action string, _ int) (int, string) {
			return http.StatusBadRequest, errorBody("NonRetryableError")
		})
		err := resourceSchema.Delete(deleteData(), client)
		assert.NotNil(t, err)
		assert.Equal(t, 1, countAlbUnitAction(actions(), "DeleteHealthCheckTemplates"))
	})

	// Read
	t.Run("ReadDescribeAlbHealthCheckTemplateNotFound", func(t *testing.T) {
		d := readData()
		client, actions := scripted(t, func(action string, _ int) (int, string) {
			if action == "GetHealthCheckTemplateAttribute" {
				return http.StatusNotFound, errorBody("ResourceNotFound.HealthCheckTemplate")
			}
			return http.StatusBadRequest, errorBody("UnexpectedAction")
		})
		err := resourceSchema.Read(d, client)
		assert.Nil(t, err)
		assert.Equal(t, "", d.Id())
		assert.Equal(t, 1, countAlbUnitAction(actions(), "GetHealthCheckTemplateAttribute"))
	})
	t.Run("ReadDescribeAlbHealthCheckTemplateAbnormal", func(t *testing.T) {
		client, actions := scripted(t, func(action string, _ int) (int, string) {
			return http.StatusBadRequest, errorBody("NonRetryableError")
		})
		err := resourceSchema.Read(readData(), client)
		assert.NotNil(t, err)
		assert.Equal(t, 1, countAlbUnitAction(actions(), "GetHealthCheckTemplateAttribute"))
	})
	t.Run("ReadDescribeAlbHealthCheckTemplateNormal", func(t *testing.T) {
		d := readData()
		client, actions := scripted(t, func(action string, _ int) (int, string) {
			if action == "GetHealthCheckTemplateAttribute" {
				return http.StatusOK, readResponse
			}
			return http.StatusBadRequest, errorBody("UnexpectedAction")
		})
		err := resourceSchema.Read(d, client)
		assert.Nil(t, err)
		assert.Equal(t, "www.test.com", d.Get("health_check_host"))
		assert.Equal(t, 1, countAlbUnitAction(actions(), "GetHealthCheckTemplateAttribute"))
	})
}

// Test Alb HealthCheckTemplate. >>> Resource test cases, automatically generated.
// Case HCT_test241220_1 9647
func TestAccAliCloudAlbHealthCheckTemplate_basic9647(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_health_check_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudAlbHealthCheckTemplateMap9647)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeAlbHealthCheckTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 999)
	name := fmt.Sprintf("tfacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudAlbHealthCheckTemplateBasicDependence9647)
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
					"health_check_interval":      "2",
					"unhealthy_threshold":        "3",
					"health_check_template_name": name,
					"health_check_host":          "$SERVER_IP",
					"health_check_path":          "/testtf",
					"health_check_http_version":  "HTTP1.1",
					"health_check_timeout":       "5",
					"health_check_connect_port":  "0",
					"health_check_codes": []string{
						"http_2xx"},
					"health_check_method":   "HEAD",
					"healthy_threshold":     "3",
					"health_check_protocol": "HTTP",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval":      "2",
						"unhealthy_threshold":        "3",
						"health_check_template_name": name,
						"health_check_host":          "$SERVER_IP",
						"health_check_path":          "/testtf",
						"health_check_http_version":  "HTTP1.1",
						"health_check_timeout":       "5",
						"health_check_connect_port":  "0",
						"health_check_codes.#":       "1",
						"health_check_method":        "HEAD",
						"healthy_threshold":          "3",
						"health_check_protocol":      "HTTP",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_interval":      "5",
					"unhealthy_threshold":        "5",
					"health_check_template_name": name + "_update",
					"health_check_host":          "www.test.com",
					"health_check_path":          "/path",
					"health_check_http_version":  "HTTP1.0",
					"health_check_timeout":       "10",
					"health_check_connect_port":  "80",
					"health_check_codes": []string{
						"http_3xx"},
					"health_check_method": "GET",
					"healthy_threshold":   "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval":      "5",
						"unhealthy_threshold":        "5",
						"health_check_template_name": name + "_update",
						"health_check_host":          "www.test.com",
						"health_check_path":          "/path",
						"health_check_http_version":  "HTTP1.0",
						"health_check_timeout":       "10",
						"health_check_connect_port":  "80",
						"health_check_codes.#":       "1",
						"health_check_method":        "GET",
						"healthy_threshold":          "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_interval":     "2",
					"unhealthy_threshold":       "3",
					"health_check_host":         "$SERVER_IP",
					"health_check_http_version": "HTTP1.1",
					"health_check_timeout":      "5",
					"health_check_connect_port": "0",
					"health_check_method":       "HEAD",
					"healthy_threshold":         "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval":     "2",
						"unhealthy_threshold":       "3",
						"health_check_host":         "$SERVER_IP",
						"health_check_http_version": "HTTP1.1",
						"health_check_timeout":      "5",
						"health_check_connect_port": "0",
						"health_check_method":       "HEAD",
						"healthy_threshold":         "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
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
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

var AlicloudAlbHealthCheckTemplateMap9647 = map[string]string{}

func AlicloudAlbHealthCheckTemplateBasicDependence9647(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Case HCT_test241220_3 9691
func TestAccAliCloudAlbHealthCheckTemplate_basic9691(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_health_check_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudAlbHealthCheckTemplateMap9691)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeAlbHealthCheckTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 999)
	name := fmt.Sprintf("tfacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudAlbHealthCheckTemplateBasicDependence9691)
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
					"health_check_interval":      "2",
					"unhealthy_threshold":        "3",
					"health_check_template_name": name,
					"health_check_host":          "$SERVER_IP",
					"health_check_path":          "/testtf",
					"health_check_http_version":  "HTTP1.1",
					"health_check_timeout":       "5",
					"health_check_connect_port":  "0",
					"health_check_codes": []string{
						"http_2xx", "http_3xx", "http_4xx", "http_5xx"},
					"health_check_method":   "HEAD",
					"healthy_threshold":     "3",
					"health_check_protocol": "HTTP",
					"dry_run":               "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval":      "2",
						"unhealthy_threshold":        "3",
						"health_check_template_name": name,
						"health_check_host":          "$SERVER_IP",
						"health_check_path":          "/testtf",
						"health_check_http_version":  "HTTP1.1",
						"health_check_timeout":       "5",
						"health_check_connect_port":  "0",
						"health_check_codes.#":       "4",
						"health_check_method":        "HEAD",
						"healthy_threshold":          "3",
						"health_check_protocol":      "HTTP",
						"dry_run":                    "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_interval":      "5",
					"unhealthy_threshold":        "5",
					"health_check_template_name": name + "_update",
					"health_check_host":          "www.test.com",
					"health_check_path":          "/path",
					"health_check_http_version":  "HTTP1.0",
					"health_check_timeout":       "10",
					"health_check_connect_port":  "80",
					"health_check_codes": []string{
						"http_2xx"},
					"health_check_method":   "GET",
					"healthy_threshold":     "5",
					"health_check_protocol": "HTTPS",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval":      "5",
						"unhealthy_threshold":        "5",
						"health_check_template_name": name + "_update",
						"health_check_host":          "www.test.com",
						"health_check_path":          "/path",
						"health_check_http_version":  "HTTP1.0",
						"health_check_timeout":       "10",
						"health_check_connect_port":  "80",
						"health_check_codes.#":       "1",
						"health_check_method":        "GET",
						"healthy_threshold":          "5",
						"health_check_protocol":      "HTTPS",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_interval":     "2",
					"unhealthy_threshold":       "3",
					"health_check_host":         "$SERVER_IP",
					"health_check_http_version": "HTTP1.1",
					"health_check_timeout":      "5",
					"health_check_connect_port": "0",
					"health_check_method":       "HEAD",
					"healthy_threshold":         "3",
					"health_check_protocol":     "HTTP",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval":     "2",
						"unhealthy_threshold":       "3",
						"health_check_host":         "$SERVER_IP",
						"health_check_http_version": "HTTP1.1",
						"health_check_timeout":      "5",
						"health_check_connect_port": "0",
						"health_check_method":       "HEAD",
						"healthy_threshold":         "3",
						"health_check_protocol":     "HTTP",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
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
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

var AlicloudAlbHealthCheckTemplateMap9691 = map[string]string{}

func AlicloudAlbHealthCheckTemplateBasicDependence9691(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Test Alb HealthCheckTemplate. <<< Resource test cases, automatically generated.
