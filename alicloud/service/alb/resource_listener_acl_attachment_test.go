package alb_test

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/alb"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudALBListenerAclAttachment_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_listener_acl_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, ListenerAclAttachmentMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeListenerAclAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sacl%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, ListenerAclAttachmentBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"acl_id":      "${alicloud_alb_acl.default.id}",
					"acl_type":    "White",
					"listener_id": "${alicloud_alb_listener.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_type":    "White",
						"listener_id": acctest.CHECKSET,
						"acl_id":      acctest.CHECKSET,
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

var ListenerAclAttachmentMap0 = map[string]string{}

func ListenerAclAttachmentBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_alb_acl" "default" {
  acl_name          = var.name
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.groups.0.id
  acl_entries {
    description = "description"
    entry       = "10.0.0.0/24"
  }
}

data "alicloud_alb_zones" "default" {}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.4.0.0/16"
}

resource "alicloud_vswitch" "default" {
  count        = 2
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = format("10.4.%%d.0/24", count.index)
  zone_id      = data.alicloud_alb_zones.default.zones[count.index].id
  vswitch_name = format("${var.name}_%%d", count.index)
}

resource "alicloud_alb_load_balancer" "default" {
  vpc_id                 = alicloud_vpc.default.id
  address_type           = "Internet"
  address_allocated_mode = "Fixed"
  load_balancer_name     = var.name
  load_balancer_edition  = "Standard"
  resource_group_id      = data.alicloud_resource_manager_resource_groups.default.groups.0.id
  load_balancer_billing_config {
    pay_type = "PayAsYouGo"
  }
  tags                   = {
    Created = "TF"
  }
  zone_mappings {
    vswitch_id = alicloud_vswitch.default.0.id
    zone_id    = alicloud_vswitch.default.0.zone_id
  }
  zone_mappings {
    vswitch_id = alicloud_vswitch.default.1.id
    zone_id    = alicloud_vswitch.default.1.zone_id
  }
  modification_protection_config {
    status = "NonProtection"
  }
}

resource "alicloud_alb_server_group" "default" {
  protocol          = "HTTP"
  vpc_id            = alicloud_vpc.default.id
  server_group_name = var.name
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.groups.0.id
  health_check_config {
    health_check_enabled = "false"
  }
  sticky_session_config {
    sticky_session_enabled = "false"
  }
  tags              = {
    Created = "TF"
  }
  connection_drain_config {
    connection_drain_enabled = "false"
    connection_drain_timeout = "300"
  }
  slow_start_config {
    slow_start_duration = "30"
    slow_start_enabled = "false"
  }
}

resource "alicloud_alb_listener" "default" {
  load_balancer_id     = alicloud_alb_load_balancer.default.id
  listener_protocol    = "HTTP"
  listener_port        = 80
  listener_description = var.name
  default_actions {
    type = "ForwardGroup"
    forward_group_config {
      server_group_tuples {
        server_group_id = alicloud_alb_server_group.default.id
      }
    }
  }
}

resource "alicloud_alb_acl" "default2" {
  acl_name          = var.name
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.groups.0.id
}

resource "alicloud_alb_listener_acl_attachment" "default2" {
  acl_id      = alicloud_alb_acl.default2.id
  listener_id = alicloud_alb_listener.default.id
  acl_type    = "White"
}

`, name)
}

func TestUnitAlicloudAlbListenerAclAttachment(t *testing.T) {
	resourceSchema := alb.ResourceListenerAclAttachment()
	attributes := map[string]interface{}{
		"acl_id":      "acl-unit",
		"acl_type":    "White",
		"listener_id": "lsn-unit",
	}
	newData := func(t *testing.T, newResource bool) *schema.ResourceData {
		t.Helper()
		d, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, nil)
		if newResource {
			d.MarkNewResource()
		}
		for key, value := range attributes {
			if err := d.Set(key, value); err != nil {
				t.Fatalf("setting %s: %v", key, err)
			}
		}
		return d
	}
	const aclAvailable = `{"TotalCount":1,"Acls":[{"AclId":"acl-unit","AclStatus":"Available"}]}`
	listenerBody := func(attached bool, status string) string {
		if !attached {
			return `{"ListenerId":"lsn-unit","ListenerStatus":"Running","AclConfig":{"AclType":"White","AclRelations":[]}}`
		}
		return `{"ListenerId":"lsn-unit","ListenerStatus":"Running","AclConfig":{"AclType":"White","AclRelations":[{"AclId":"acl-unit","Status":"` + status + `"}]}}`
	}
	const emptyResponse = `{}`
	errorBody := func(code string) string {
		return `{"Code":"` + code + `","Message":"` + code + `","RequestId":"unit-test"}`
	}
	newServer := func(t *testing.T, initialAttached bool, answer func(action string, attempt int, attached *bool) (int, string)) (*tfclient.AliyunClient, func() []string, func() bool) {
		t.Helper()
		var mu sync.Mutex
		attached := initialAttached
		attempts := map[string]int{}
		var actions []string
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
			status, body := answer(action, attempt, &attached)
			mu.Unlock()
			writeAlbUnitJSON(w, status, body)
		})
		return newAlbUnitTestClient(t, endpoint), func() []string {
				mu.Lock()
				defer mu.Unlock()
				return append([]string(nil), actions...)
			}, func() bool {
				mu.Lock()
				defer mu.Unlock()
				return attached
			}
	}
	createAnswer := func(associate func(attempt int) (int, string)) func(string, int, *bool) (int, string) {
		return func(action string, attempt int, attached *bool) (int, string) {
			switch action {
			case "ListAcls":
				return http.StatusOK, aclAvailable
			case "AssociateAclsWithListener":
				status, body := associate(attempt)
				if status == http.StatusOK {
					*attached = true
				}
				return status, body
			case "GetListenerAttribute":
				if *attached {
					return http.StatusOK, listenerBody(true, "Associated")
				}
				return http.StatusOK, listenerBody(false, "")
			}
			return http.StatusBadRequest, errorBody("UnexpectedAction")
		}
	}

	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		client, actions, _ := newServer(t, false, func(action string, _ int, _ *bool) (int, string) {
			return http.StatusBadRequest, errorBody("loadEndpoint error")
		})
		err := resourceSchema.Create(newData(t, true), client)
		assert.NotNil(t, err)
		assert.Equal(t, 1, countAlbUnitAction(actions(), "ListAcls"))
	})
	t.Run("CreateNonRetryableError", func(t *testing.T) {
		client, actions, attached := newServer(t, false, createAnswer(func(_ int) (int, string) {
			return http.StatusBadRequest, errorBody("NonRetryableError")
		}))
		err := resourceSchema.Create(newData(t, true), client)
		assert.NotNil(t, err)
		assert.False(t, attached())
		assert.Equal(t, 1, countAlbUnitAction(actions(), "AssociateAclsWithListener"))
	})
	t.Run("CreateThrottlingRetrySuccess", func(t *testing.T) {
		client, actions, _ := newServer(t, false, createAnswer(func(attempt int) (int, string) {
			if attempt == 1 {
				return http.StatusBadRequest, errorBody("Throttling")
			}
			return http.StatusOK, emptyResponse
		}))
		d := newData(t, true)
		err := resourceSchema.Create(d, client)
		assert.Nil(t, err)
		assert.Equal(t, "lsn-unit:acl-unit", d.Id())
		for key, want := range attributes {
			assert.Equal(t, want, d.Get(key))
		}
		assert.Equal(t, "Associated", d.Get("status"))
		assert.Equal(t, 2, countAlbUnitAction(actions(), "AssociateAclsWithListener"))
	})
	t.Run("CreateNormal", func(t *testing.T) {
		client, actions, _ := newServer(t, false, createAnswer(func(_ int) (int, string) {
			return http.StatusOK, emptyResponse
		}))
		d := newData(t, true)
		err := resourceSchema.Create(d, client)
		assert.Nil(t, err)
		assert.Equal(t, "lsn-unit:acl-unit", d.Id())
		assert.Equal(t, 1, countAlbUnitAction(actions(), "AssociateAclsWithListener"))
	})

	// Read
	t.Run("ReadNotFound", func(t *testing.T) {
		d := newData(t, false)
		d.SetId("lsn-unit:acl-unit")
		client, actions, _ := newServer(t, true, func(action string, _ int, _ *bool) (int, string) {
			if action == "GetListenerAttribute" {
				return http.StatusNotFound, errorBody("ResourceNotFound.Listener")
			}
			return http.StatusBadRequest, errorBody("UnexpectedAction")
		})
		err := resourceSchema.Read(d, client)
		assert.Nil(t, err)
		assert.Equal(t, "", d.Id())
		assert.Equal(t, 1, countAlbUnitAction(actions(), "GetListenerAttribute"))
	})
	t.Run("ReadMissingRelation", func(t *testing.T) {
		d := newData(t, false)
		d.SetId("lsn-unit:acl-unit")
		client, _, _ := newServer(t, false, func(action string, _ int, _ *bool) (int, string) {
			if action == "GetListenerAttribute" {
				return http.StatusOK, listenerBody(false, "")
			}
			return http.StatusBadRequest, errorBody("UnexpectedAction")
		})
		err := resourceSchema.Read(d, client)
		assert.Nil(t, err)
		assert.Equal(t, "", d.Id())
	})
	t.Run("ReadNonRetryableError", func(t *testing.T) {
		d := newData(t, false)
		d.SetId("lsn-unit:acl-unit")
		client, actions, _ := newServer(t, true, func(action string, _ int, _ *bool) (int, string) {
			if action == "GetListenerAttribute" {
				return http.StatusBadRequest, errorBody("NonRetryableError")
			}
			return http.StatusBadRequest, errorBody("UnexpectedAction")
		})
		err := resourceSchema.Read(d, client)
		assert.NotNil(t, err)
		assert.Equal(t, 1, countAlbUnitAction(actions(), "GetListenerAttribute"))
	})
	t.Run("ReadThrottlingRetrySuccess", func(t *testing.T) {
		d := newData(t, false)
		d.SetId("lsn-unit:acl-unit")
		client, actions, _ := newServer(t, true, func(action string, attempt int, attached *bool) (int, string) {
			if action != "GetListenerAttribute" {
				return http.StatusBadRequest, errorBody("UnexpectedAction")
			}
			if attempt == 1 {
				return http.StatusBadRequest, errorBody("Throttling")
			}
			return http.StatusOK, listenerBody(*attached, "Associated")
		})
		err := resourceSchema.Read(d, client)
		assert.Nil(t, err)
		assert.Equal(t, "Associated", d.Get("status"))
		assert.Equal(t, "acl-unit", d.Get("acl_id"))
		assert.Equal(t, 2, countAlbUnitAction(actions(), "GetListenerAttribute"))
	})
	t.Run("ReadNormal", func(t *testing.T) {
		d := newData(t, false)
		d.SetId("lsn-unit:acl-unit")
		client, actions, _ := newServer(t, true, func(action string, _ int, attached *bool) (int, string) {
			if action != "GetListenerAttribute" {
				return http.StatusBadRequest, errorBody("UnexpectedAction")
			}
			return http.StatusOK, listenerBody(*attached, "Associated")
		})
		err := resourceSchema.Read(d, client)
		assert.Nil(t, err)
		assert.Equal(t, "Associated", d.Get("status"))
		assert.Equal(t, 1, countAlbUnitAction(actions(), "GetListenerAttribute"))
	})

	// Delete
	deleteAnswer := func(dissociate func(attempt int) (int, string)) func(string, int, *bool) (int, string) {
		return func(action string, attempt int, attached *bool) (int, string) {
			switch action {
			case "DissociateAclsFromListener":
				status, body := dissociate(attempt)
				if status == http.StatusOK {
					*attached = false
				}
				return status, body
			case "GetListenerAttribute":
				if *attached {
					return http.StatusOK, listenerBody(true, "Associated")
				}
				return http.StatusOK, listenerBody(false, "")
			}
			return http.StatusBadRequest, errorBody("UnexpectedAction")
		}
	}
	newDeleteData := func(t *testing.T) *schema.ResourceData {
		d := newData(t, false)
		d.SetId("lsn-unit:acl-unit")
		return d
	}
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		client, actions, _ := newServer(t, true, func(action string, _ int, _ *bool) (int, string) {
			return http.StatusBadRequest, errorBody("loadEndpoint error")
		})
		err := resourceSchema.Delete(newDeleteData(t), client)
		assert.NotNil(t, err)
		assert.Equal(t, 1, countAlbUnitAction(actions(), "DissociateAclsFromListener"))
	})
	t.Run("DeleteNonRetryableError", func(t *testing.T) {
		client, actions, attached := newServer(t, true, deleteAnswer(func(_ int) (int, string) {
			return http.StatusBadRequest, errorBody("NonRetryableError")
		}))
		err := resourceSchema.Delete(newDeleteData(t), client)
		assert.NotNil(t, err)
		assert.True(t, attached())
		assert.Equal(t, 1, countAlbUnitAction(actions(), "DissociateAclsFromListener"))
	})
	t.Run("DeleteThrottlingRetrySuccess", func(t *testing.T) {
		client, actions, attached := newServer(t, true, deleteAnswer(func(attempt int) (int, string) {
			if attempt == 1 {
				return http.StatusBadRequest, errorBody("Throttling")
			}
			return http.StatusOK, emptyResponse
		}))
		err := resourceSchema.Delete(newDeleteData(t), client)
		assert.Nil(t, err)
		assert.False(t, attached())
		assert.Equal(t, 2, countAlbUnitAction(actions(), "DissociateAclsFromListener"))
	})
	t.Run("DeleteNormal", func(t *testing.T) {
		client, actions, attached := newServer(t, true, deleteAnswer(func(_ int) (int, string) {
			return http.StatusOK, emptyResponse
		}))
		err := resourceSchema.Delete(newDeleteData(t), client)
		assert.Nil(t, err)
		assert.False(t, attached())
		assert.Equal(t, 1, countAlbUnitAction(actions(), "DissociateAclsFromListener"))
	})
}
