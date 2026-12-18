package alb_test

import (
	"context"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/alb"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudALBServerGroupAttachment_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupAttachmentMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroupAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroupattachment%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupAttachmentBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_id":   "${alicloud_alb_server_group.default.id}",
					"server_type":       "Ip",
					"server_id":         "172.16.0.2",
					"server_ip":         "172.16.0.2",
					"port":              "80",
					"weight":            "10",
					"remote_ip_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"weight":            "10",
						"port":              "80",
						"remote_ip_enabled": "false",
						"server_ip":         acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
						"weight":      "10",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"weight": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"weight":      "0",
						"description": name,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"weight": "100",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"weight":      "100",
						"description": name,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "-update",
						"weight":      "100",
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

func TestAccAliCloudALBServerGroupAttachment_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupAttachmentMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroupAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroupattachment%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupAttachmentBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_id":   "${alicloud_alb_server_group.default.id}",
					"server_type":       "Ip",
					"server_id":         "172.16.0.2",
					"server_ip":         "172.16.0.2",
					"port":              "80",
					"weight":            "90",
					"remote_ip_enabled": "false",
					"description":       name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"weight":            "90",
						"port":              "80",
						"remote_ip_enabled": "false",
						"server_ip":         acctest.CHECKSET,
						"description":       name,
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

func TestAccAliCloudALBServerGroupAttachment_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupAttachmentMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroupAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroupattachment%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupAttachmentBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_id":   "${alicloud_alb_server_group.default.id}",
					"server_type":       "Ecs",
					"server_id":         "${alicloud_instance.default.id}",
					"server_ip":         "${alicloud_instance.default.private_ip}",
					"port":              "80",
					"weight":            "50",
					"remote_ip_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"weight":            "50",
						"port":              "80",
						"remote_ip_enabled": "false",
						"server_ip":         acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"weight": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"weight": "60",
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

func TestAccAliCloudALBServerGroupAttachment_basic1_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupAttachmentMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroupAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroupattachment%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupAttachmentBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_id":   "${alicloud_alb_server_group.default.id}",
					"server_type":       "Ecs",
					"server_id":         "${alicloud_instance.default.id}",
					"server_ip":         "${alicloud_instance.default.private_ip}",
					"port":              "80",
					"weight":            "70",
					"remote_ip_enabled": "false",
					"description":       name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"weight":            "70",
						"port":              "80",
						"remote_ip_enabled": "false",
						"server_ip":         acctest.CHECKSET,
						"description":       name,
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

var AliCloudALBServerGroupAttachmentMap0 = map[string]string{
	"server_group_id": acctest.CHECKSET,
	"server_id":       acctest.CHECKSET,
	"server_type":     acctest.CHECKSET,
	"server_ip":       acctest.CHECKSET,
	"port":            acctest.CHECKSET,
	"status":          acctest.CHECKSET,
}

// AliCloudALBServerGroupAttachmentBasicDependence0 creates a dedicated VPC with
// a vSwitch and an Ip-type server group in it; the attachment under test adds
// the second host of the VPC CIDR block as an Ip backend. The dedicated network
// keeps the fixture independent of the account's default VPCs, and the vSwitch
// is required: the add API rejects Ip backends of vSwitch-less VPCs. The group
// carries an explicit depends_on for the vSwitch: the attachment references
// only the group and the VPC CIDR block, so without it the vSwitch and the
// group/attachment branches can run in parallel and the add can hit the vSwitch
// before it becomes available (OperationDenied.NoAvailableVSwitch). The
// attachment resource block itself is assembled by the shared acctest config
// builder, so the dependency is established transitively through the group.
func AliCloudALBServerGroupAttachmentBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_alb_server_group" "default" {
  server_group_name = var.name
  server_group_type = "Ip"
  vpc_id            = alicloud_vpc.default.id
  sticky_session_config {
    sticky_session_enabled = "false"
  }
  health_check_config {
    health_check_enabled = "false"
  }
  # The attachment under test owns the group's backend servers, and the
  # group read back-fills the attached servers into this block, so the
  # fixture keeps the attribute out of the group's plan.
  lifecycle {
    ignore_changes = [servers]
  }
  # Order-only prerequisite of the attachment's add: without this edge the
  # vSwitch and the group/attachment branches can run in parallel and the
  # add can hit the vSwitch before it becomes available
  # (OperationDenied.NoAvailableVSwitch). See the fixture comment above.
  depends_on = [alicloud_vswitch.default]
}
`, name)
}

// AliCloudALBServerGroupAttachmentBasicDependence1 creates a dedicated VPC with
// a vSwitch, an ECS instance in that vSwitch and an Instance-type HTTP server
// group in the same VPC; the attachment under test adds the instance as an Ecs
// backend. The dedicated network keeps the fixture independent of the account's
// default VPCs.
func AliCloudALBServerGroupAttachmentBasicDependence1(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

data "alicloud_instance_types" "default" {
  availability_zone    = data.alicloud_zones.default.zones.0.id
  instance_type_family = "ecs.sn1ne"
}

data "alicloud_images" "default" {
  name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  most_recent = true
  owners      = "system"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.17.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.17.0.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_instance" "default" {
  image_id                   = data.alicloud_images.default.images.0.id
  instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  instance_name              = var.name
  security_groups            = alicloud_security_group.default.*.id
  internet_charge_type       = "PayByTraffic"
  internet_max_bandwidth_out = "10"
  availability_zone          = data.alicloud_zones.default.zones.0.id
  instance_charge_type       = "PostPaid"
  system_disk_category       = "cloud_efficiency"
  vswitch_id                 = alicloud_vswitch.default.id
}

resource "alicloud_alb_server_group" "default" {
  server_group_name = var.name
  protocol          = "HTTP"
  vpc_id            = alicloud_vpc.default.id
  sticky_session_config {
    sticky_session_enabled = "false"
  }
  health_check_config {
    health_check_enabled = "false"
  }
  # The attachment under test owns the group's backend servers, and the
  # group read back-fills the attached servers into this block, so the
  # fixture keeps the attribute out of the group's plan.
  lifecycle {
    ignore_changes = [servers]
  }
}
`, name)
}

// The unit suites below cover the Create failure contract of this resource
// around an ambiguous AddServersToServerGroup outcome: a write whose receipt
// is lost must keep the planned identity when the reconciliation lookup
// proves the backend landed, and must keep the plan without an id when it
// provably did not; a pre-existing entry is never adopted. They live in this
// file because they are regressions of this resource, not of a review round.
//
// Contract gap note: AddServersToServerGroup accepts a ClientToken but offers
// no receipt echo API, so the token cannot prove ownership of an entry. The
// strongest ownership evidence available is "absent before the write,
// present after an ambiguous write", which is what the reconciliation
// lookup relies on; a concurrent add of the same identity inside that
// window cannot be distinguished and keeping the identity is the deliberate
// trade-off to avoid orphaned backends.

// serverGroupAttachmentUnitListEmpty is the ListServerGroupServers page of
// the empty server group.
const serverGroupAttachmentUnitListEmpty = `{"RequestId":"r-list","TotalCount":0,"Servers":[],"NextToken":""}`

// serverGroupAttachmentUnitListEntry is the ListServerGroupServers page that
// contains the backend the unit plans create.
const serverGroupAttachmentUnitListEntry = `{"RequestId":"r-list","TotalCount":1,"Servers":[{"ServerGroupId":"sgp-unit","ServerId":"172.16.0.2","ServerIp":"172.16.0.2","ServerType":"Ip","Port":80,"Weight":10,"Status":"Available","RemoteIpEnabled":false}],"NextToken":""}`

// serverGroupAttachmentUnitId is the identity of the unit attachment.
const serverGroupAttachmentUnitId = "sgp-unit_172.16.0.2_172.16.0.2_Ip_80"

// serverGroupAttachmentUnitRefused is a decodable refusal of the add request.
const serverGroupAttachmentUnitRefused = `{"Code":"InvalidParameter","Message":"code: 400, parameter invalid","RequestId":"r-9"}`

// serverGroupAttachmentUnitFcArn is the Function Compute ARN serving as the
// server ID of the Fc unit attachment: the underscores and colons of the
// function name stress the ID parsing.
const serverGroupAttachmentUnitFcArn = "acs:fc:cn-hangzhou:1234567890:services/my_func/functions/handler"

// serverGroupAttachmentUnitFcId is the identity of the Fc unit attachment: the
// ARN is embedded as-is, the empty server IP leaves two adjacent separators
// and the Fc port is 0.
const serverGroupAttachmentUnitFcId = "sgp-unit_" + serverGroupAttachmentUnitFcArn + "__Fc_0"

// serverGroupAttachmentUnitFcListEntry is the ListServerGroupServers page that
// contains the attached Fc backend: the entry carries neither a port nor a
// weight, and reports the server IP the group assigned to the function.
const serverGroupAttachmentUnitFcListEntry = `{"RequestId":"r-list","TotalCount":1,"Servers":[{"ServerGroupId":"sgp-unit","ServerId":"acs:fc:cn-hangzhou:1234567890:services/my_func/functions/handler","ServerIp":"10.0.1.5","ServerType":"Fc","Status":"Available"}],"NextToken":""}`

// serverGroupAttachmentUnitListEntryRemoteIpTrue is the ListServerGroupServers
// page of the Ip backend with remote IP preservation enabled: the weight
// carries the API default of a configuration that leaves it unset.
const serverGroupAttachmentUnitListEntryRemoteIpTrue = `{"RequestId":"r-list","TotalCount":1,"Servers":[{"ServerGroupId":"sgp-unit","ServerId":"172.16.0.2","ServerIp":"172.16.0.2","ServerType":"Ip","Port":80,"Weight":100,"Status":"Available","RemoteIpEnabled":true}],"NextToken":""}`

// serverGroupAttachmentUnitListEntryKept is the ListServerGroupServers page of
// the unit backend whose weight and description were removed from the
// configuration: the group still reports both values.
const serverGroupAttachmentUnitListEntryKept = `{"RequestId":"r-list","TotalCount":1,"Servers":[{"ServerGroupId":"sgp-unit","ServerId":"172.16.0.2","ServerIp":"172.16.0.2","ServerType":"Ip","Port":80,"Weight":70,"Description":"kept-desc","Status":"Available","RemoteIpEnabled":false}],"NextToken":""}`

// serverGroupAttachmentUnitListEntryReattached is the ListServerGroupServers
// page that contains the reattached backend: a replace detaches 172.16.0.2
// and attaches 172.16.0.3 instead.
const serverGroupAttachmentUnitListEntryReattached = `{"RequestId":"r-list","TotalCount":1,"Servers":[{"ServerGroupId":"sgp-unit","ServerId":"172.16.0.3","ServerIp":"172.16.0.3","ServerType":"Ip","Port":80,"Weight":10,"Status":"Available","RemoteIpEnabled":false}],"NextToken":""}`

// serverGroupAttachmentUnitReattachedId is the identity of the attachment
// after the replace: the backend moved from 172.16.0.2 to 172.16.0.3.
const serverGroupAttachmentUnitReattachedId = "sgp-unit_172.16.0.3_172.16.0.3_Ip_80"

// serverGroupAttachmentUnitPunctuatedListPage is the ListServerGroupServers
// page that carries the three punctuated identities of the ID round-trip test:
// the ARN server ID of the Fc backend, a server ID that ends in an underscore
// and a backend whose ID carries no server IP.
const serverGroupAttachmentUnitPunctuatedListPage = `{"RequestId":"r-list","TotalCount":3,"Servers":[{"ServerGroupId":"sgp-unit","ServerId":"acs:fc:cn-hangzhou:1234567890:services/my_func/functions/handler","ServerType":"Fc","Status":"Available"},{"ServerGroupId":"sgp-unit","ServerId":"my_func_","ServerType":"Fc","Status":"Available"},{"ServerGroupId":"sgp","ServerId":"i-abc","ServerType":"Ecs","Port":80,"Status":"Available"}],"NextToken":""}`

// serverGroupAttachmentUnitTrailingUnderscoreId is the ID form of an Fc backend
// whose server ID itself ends in an underscore: the empty server IP leaves
// three consecutive separators before the server type.
const serverGroupAttachmentUnitTrailingUnderscoreId = "sgp-unit_my_func___Fc_0"

// serverGroupAttachmentUnitEmptyServerIpId is the ID form of an Ecs backend
// whose entry carries no server IP: the separators around the empty part stay
// adjacent. A split on every underscore would mis-cut this ID.
const serverGroupAttachmentUnitEmptyServerIpId = "sgp_i-abc__Ecs_80"

// serverGroupAttachmentTestServer scripts one ALB endpoint for a unit test
// and records what it served. answer returns the HTTP status, the body to
// answer with and whether the connection must be dropped instead of
// answered; a dropped connection reproduces a lost receipt for a request
// that was fully sent. answer runs inside the server mutex together with the
// request recording, because every connection - including each retry after a
// drop - is served by its own goroutine and scenario state must stay
// race-free.
type serverGroupAttachmentTestServer struct {
	mu          sync.Mutex
	actions     []string
	addForms    []map[string]string
	updateForms []map[string]string
	removeForms []map[string]string
	answer      func(action string) (int, string, bool)
	// delays optionally parks a request of the given action outside the
	// recording mutex before it is answered. A deadline race scenario uses
	// it to hold one attempt in flight past the operation timeout, the way
	// a slow service holds the connection; the handler gives up as soon as
	// the abandoned client cancels the request. It is set before the server
	// starts, like answer, and read only by the handler goroutines.
	delays map[string]time.Duration
}

// startServerGroupAttachmentServer starts the scripted endpoint and returns
// its host:port. Proxy environment variables are neutralized so the client
// transport reaches the test endpoint directly.
func startServerGroupAttachmentServer(t *testing.T, script *serverGroupAttachmentTestServer) string {
	t.Helper()
	for _, proxy := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(proxy, "")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing form: %s", err)
			return
		}
		form := map[string]string{}
		for key, values := range r.Form {
			if len(values) > 0 {
				form[key] = values[0]
			}
		}
		script.mu.Lock()
		script.actions = append(script.actions, form["Action"])
		switch form["Action"] {
		case "AddServersToServerGroup":
			script.addForms = append(script.addForms, form)
		case "UpdateServerGroupServersAttribute":
			script.updateForms = append(script.updateForms, form)
		case "RemoveServersFromServerGroup":
			script.removeForms = append(script.removeForms, form)
		}
		status, body, drop := script.answer(form["Action"])
		script.mu.Unlock()
		if delay, ok := script.delays[form["Action"]]; ok && delay > 0 {
			select {
			case <-time.After(delay):
			case <-r.Context().Done():
				// The client gave up on the request; writing the answer
				// would only fail on the dead connection.
				return
			}
		}
		if drop {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = conn.Close()
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("writing response: %s", err)
		}
	}))
	t.Cleanup(server.Close)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	return endpoint
}

// actionList returns a copy of the recorded action sequence.
func (s *serverGroupAttachmentTestServer) actionList() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.actions...)
}

// addFormsSnapshot returns a copy of the recorded add request forms.
func (s *serverGroupAttachmentTestServer) addFormsSnapshot() []map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]map[string]string(nil), s.addForms...)
}

// removeFormsSnapshot returns a copy of the recorded remove request forms.
func (s *serverGroupAttachmentTestServer) removeFormsSnapshot() []map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]map[string]string(nil), s.removeForms...)
}

// updateFormsSnapshot returns a copy of the recorded attribute update request
// forms.
func (s *serverGroupAttachmentTestServer) updateFormsSnapshot() []map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]map[string]string(nil), s.updateForms...)
}

// requireServerGroupAttachmentActions asserts the exact RPC action sequence
// the resource issued, in order.
func requireServerGroupAttachmentActions(t *testing.T, script *serverGroupAttachmentTestServer, want ...string) {
	t.Helper()
	got := script.actionList()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("RPC actions = %v, want %v", got, want)
	}
}

// requireServerGroupAttachmentAddTokens asserts how many add attempts were
// served and that every one carried the same non-empty ClientToken, so the
// token stays stable across the retries of one apply.
func requireServerGroupAttachmentAddTokens(t *testing.T, script *serverGroupAttachmentTestServer, attempts int) string {
	t.Helper()
	adds := script.addFormsSnapshot()
	if len(adds) != attempts {
		t.Fatalf("AddServersToServerGroup attempts = %d, want %d", len(adds), attempts)
	}
	token := adds[0]["ClientToken"]
	if token == "" {
		t.Fatal("AddServersToServerGroup was sent without a ClientToken")
	}
	for _, form := range adds {
		if form["ClientToken"] != token {
			t.Fatalf("AddServersToServerGroup ClientToken changed between attempts: %q then %q", token, form["ClientToken"])
		}
	}
	return token
}

// newServerGroupAttachmentUnitClient builds a client that talks to the
// scripted endpoint over plain HTTP with static test credentials. A
// non-empty AccountType keeps endpoint resolution local.
func newServerGroupAttachmentUnitClient(t *testing.T, endpoint string) *client.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "Normal", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("alb", endpoint)
	return client
}

// serverGroupAttachmentUnitResource starts the scripted endpoint, builds the
// client for it and returns the configured resource with its schema and
// Terraform object type.
func serverGroupAttachmentUnitResource(t *testing.T, script *serverGroupAttachmentTestServer) (fwresource.Resource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	endpoint := startServerGroupAttachmentServer(t, script)
	client := newServerGroupAttachmentUnitClient(t, endpoint)
	r := alb.NewServerGroupAttachmentResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return r, schemaResp.Schema, objectType
}

// serverGroupAttachmentUnitPlanCreateTimeout builds the unit plan with a
// create timeout the test controls, spelled the way a timeouts block of the
// configuration would set it. A timeout short enough to fire while the add
// is still in flight reproduces the deadline abandonment of the retry chain.
func serverGroupAttachmentUnitPlanCreateTimeout(t *testing.T, objectType tftypes.Object, create string) tftypes.Value {
	t.Helper()
	plan := serverGroupAttachmentUnitPlan(objectType)
	var values map[string]tftypes.Value
	if err := plan.As(&values); err != nil {
		t.Fatalf("decoding the unit plan: %s", err)
	}
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objectType.AttributeTypes["timeouts"])
	}
	values["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, create),
		"update": tftypes.NewValue(tftypes.String, nil),
		"delete": tftypes.NewValue(tftypes.String, nil),
	})
	return tftypes.NewValue(objectType, values)
}

// serverGroupAttachmentUnitPlan builds the plan of the unit attachment: all
// attributes null except the identity and the weight.
func serverGroupAttachmentUnitPlan(objectType tftypes.Object) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	values["server_group_id"] = tftypes.NewValue(tftypes.String, "sgp-unit")
	values["server_id"] = tftypes.NewValue(tftypes.String, "172.16.0.2")
	values["server_ip"] = tftypes.NewValue(tftypes.String, "172.16.0.2")
	values["server_type"] = tftypes.NewValue(tftypes.String, "Ip")
	values["port"] = tftypes.NewValue(tftypes.Number, 80)
	values["weight"] = tftypes.NewValue(tftypes.Number, 10)
	return tftypes.NewValue(objectType, values)
}

// serverGroupAttachmentUnitPlanOmitted builds the plan of the unit attachment
// the way Terraform core hands it to the provider when the configuration
// leaves every optional argument out: the Optional+Computed and Computed
// attributes are unknown, not null, because their values are only settled by
// the apply. Only the identity a user must spell out is known, and the
// unconfigured timeouts block stays null.
func serverGroupAttachmentUnitPlanOmitted(objectType tftypes.Object) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, tftypes.UnknownValue)
	}
	values["timeouts"] = tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil)
	values["server_group_id"] = tftypes.NewValue(tftypes.String, "sgp-unit")
	values["server_id"] = tftypes.NewValue(tftypes.String, "172.16.0.2")
	values["server_type"] = tftypes.NewValue(tftypes.String, "Ip")
	values["port"] = tftypes.NewValue(tftypes.Number, 80)
	return tftypes.NewValue(objectType, values)
}

// serverGroupAttachmentUnitObject builds a value of the unit attachment with
// every attribute null except the given overrides. Tests use it to spell out
// states and plans that the dedicated plan helpers do not model.
func serverGroupAttachmentUnitObject(objectType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objectType, values)
}

// serverGroupAttachmentUnitFcPlan builds the plan of the Fc unit attachment:
// every value Terraform core cannot settle before the apply is unknown, and
// only the Fc identity — the server group, the function ARN and the server
// type — is known. An Fc configuration sets neither a port nor a weight.
func serverGroupAttachmentUnitFcPlan(objectType tftypes.Object) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, tftypes.UnknownValue)
	}
	values["timeouts"] = tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil)
	values["server_group_id"] = tftypes.NewValue(tftypes.String, "sgp-unit")
	values["server_id"] = tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn)
	values["server_type"] = tftypes.NewValue(tftypes.String, "Fc")
	return tftypes.NewValue(objectType, values)
}

// serverGroupAttachmentUnitCreate runs one Create apply of the unit plan and
// returns the response as the framework would hand it to Terraform.
func serverGroupAttachmentUnitCreate(t *testing.T, r fwresource.Resource, resourceSchema fwschema.Schema, objectType tftypes.Object) *fwresource.CreateResponse {
	t.Helper()
	return serverGroupAttachmentUnitCreatePlan(t, r, resourceSchema, objectType, serverGroupAttachmentUnitPlan(objectType))
}

// serverGroupAttachmentUnitCreatePlan runs one Create apply of the given plan
// so tests can hand the provider the plan Terraform core would build for an
// incomplete configuration instead of the fully null one.
func serverGroupAttachmentUnitCreatePlan(t *testing.T, r fwresource.Resource, resourceSchema fwschema.Schema, objectType tftypes.Object, plan tftypes.Value) *fwresource.CreateResponse {
	t.Helper()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}}, resp)
	return resp
}

// serverGroupAttachmentUnitStateId extracts the id from a state object,
// reporting whether it is set.
func serverGroupAttachmentUnitStateId(t *testing.T, raw tftypes.Value) (string, bool) {
	t.Helper()
	if raw.IsNull() {
		return "", false
	}
	var values map[string]tftypes.Value
	if err := raw.As(&values); err != nil {
		t.Fatalf("decoding state attributes: %s", err)
	}
	if values["id"].IsNull() {
		return "", false
	}
	var id string
	if err := values["id"].As(&id); err != nil {
		t.Fatalf("decoding state id: %s", err)
	}
	return id, true
}

// serverGroupAttachmentUnitStateString extracts a string attribute from a
// state object.
func serverGroupAttachmentUnitStateString(t *testing.T, raw tftypes.Value, attribute string) string {
	t.Helper()
	var values map[string]tftypes.Value
	if err := raw.As(&values); err != nil {
		t.Fatalf("decoding state attributes: %s", err)
	}
	var value string
	if err := values[attribute].As(&value); err != nil {
		t.Fatalf("decoding state %s: %s", attribute, err)
	}
	return value
}

// serverGroupAttachmentUnitStateNumber extracts a number attribute from a
// state object. tftypes only decodes numbers into a big.Float.
func serverGroupAttachmentUnitStateNumber(t *testing.T, raw tftypes.Value, attribute string) int64 {
	t.Helper()
	var values map[string]tftypes.Value
	if err := raw.As(&values); err != nil {
		t.Fatalf("decoding state attributes: %s", err)
	}
	var number big.Float
	if err := values[attribute].As(&number); err != nil {
		t.Fatalf("decoding state %s: %s", attribute, err)
	}
	value, _ := number.Int64()
	return value
}

// serverGroupAttachmentUnitStateBool extracts a boolean attribute from a
// state object.
func serverGroupAttachmentUnitStateBool(t *testing.T, raw tftypes.Value, attribute string) bool {
	t.Helper()
	var values map[string]tftypes.Value
	if err := raw.As(&values); err != nil {
		t.Fatalf("decoding state attributes: %s", err)
	}
	var value bool
	if err := values[attribute].As(&value); err != nil {
		t.Fatalf("decoding state %s: %s", attribute, err)
	}
	return value
}

// serverGroupAttachmentUnitDiagnosticsText flattens one diagnostics set into
// searchable text.
func serverGroupAttachmentUnitDiagnosticsText(diags diag.Diagnostics) string {
	var text strings.Builder
	for _, diagnostic := range diags {
		text.WriteString(diagnostic.Summary())
		text.WriteString(diagnostic.Detail())
	}
	return text.String()
}

// serverGroupAttachmentUnitRequireKnownState asserts that every attribute of
// the stored state is known. Null is the settled value of an attribute the
// failed apply did not learn, but an unknown is a plan value leaking into
// persisted state, which Terraform core rejects at the end of the apply.
func serverGroupAttachmentUnitRequireKnownState(t *testing.T, raw tftypes.Value) {
	t.Helper()
	if raw.IsNull() {
		t.Fatalf("state object is null: the failed create must store the planned identity")
	}
	var values map[string]tftypes.Value
	if err := raw.As(&values); err != nil {
		t.Fatalf("decoding state attributes: %s", err)
	}
	var unknown []string
	for name, value := range values {
		if !value.IsKnown() {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		t.Fatalf("state attributes still unknown after a failed create: %s", strings.Join(unknown, ", "))
	}
}

// serverGroupAttachmentUnitErrorCount counts the error diagnostics of one
// response: a failed create must carry its original failure and nothing else.
func serverGroupAttachmentUnitErrorCount(diags diag.Diagnostics) int {
	count := 0
	for _, d := range diags {
		if d.Severity() == diag.SeverityError {
			count++
		}
	}
	return count
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateLandedButResponseLost(t *testing.T) {
	script := &serverGroupAttachmentTestServer{}
	lookups := 0
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			lookups++
			if lookups == 1 {
				return http.StatusOK, serverGroupAttachmentUnitListEmpty, false
			}
			return http.StatusOK, serverGroupAttachmentUnitListEntry, false
		case "AddServersToServerGroup":
			// The add lands, but the receipt cannot be decoded.
			return http.StatusOK, "not json at all", false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	resp := serverGroupAttachmentUnitCreate(t, r, resourceSchema, objectType)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded despite an undecodable add receipt")
	}
	if text := serverGroupAttachmentUnitDiagnosticsText(resp.Diagnostics); !strings.Contains(text, "AddServersToServerGroup") {
		t.Fatalf("Create diagnostics do not mention the failed action: %s", text)
	}
	id, ok := serverGroupAttachmentUnitStateId(t, resp.State.Raw)
	if !ok || id != serverGroupAttachmentUnitId {
		t.Fatalf("Create state id = %q (present %t), want %q: the landed backend must stay managed", id, ok, serverGroupAttachmentUnitId)
	}
	requireServerGroupAttachmentAddTokens(t, script, 1)
	requireServerGroupAttachmentActions(t, script, "ListServerGroupServers", "AddServersToServerGroup", "ListServerGroupServers")
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateLandedThenTimeoutThen4xx(t *testing.T) {
	// The first add lands but its receipt is lost (dropped connection); the
	// retry is refused with a definite 4xx. The final error alone looks like
	// a plain refusal, yet the write already landed, so the identity must be
	// kept: this is the cross-retry ambiguity a single error class cannot
	// decide. The transient retry backs off ~3s before the refused attempt.
	script := &serverGroupAttachmentTestServer{}
	lookups, adds := 0, 0
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			lookups++
			if lookups == 1 {
				return http.StatusOK, serverGroupAttachmentUnitListEmpty, false
			}
			return http.StatusOK, serverGroupAttachmentUnitListEntry, false
		case "AddServersToServerGroup":
			adds++
			if adds == 1 {
				return 0, "", true
			}
			return http.StatusBadRequest, serverGroupAttachmentUnitRefused, false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	resp := serverGroupAttachmentUnitCreate(t, r, resourceSchema, objectType)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded despite a lost receipt followed by a refusal")
	}
	if text := serverGroupAttachmentUnitDiagnosticsText(resp.Diagnostics); !strings.Contains(text, "InvalidParameter") {
		t.Fatalf("Create diagnostics do not report the refusal code: %s", text)
	}
	id, ok := serverGroupAttachmentUnitStateId(t, resp.State.Raw)
	if !ok || id != serverGroupAttachmentUnitId {
		t.Fatalf("Create state id = %q (present %t), want %q: a landed write behind a final 4xx must not become an orphan", id, ok, serverGroupAttachmentUnitId)
	}
	requireServerGroupAttachmentAddTokens(t, script, 2)
	requireServerGroupAttachmentActions(t, script, "ListServerGroupServers", "AddServersToServerGroup", "AddServersToServerGroup", "ListServerGroupServers")
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateRefusedBeforeApply(t *testing.T) {
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			return http.StatusOK, serverGroupAttachmentUnitListEmpty, false
		case "AddServersToServerGroup":
			return http.StatusBadRequest, serverGroupAttachmentUnitRefused, false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	resp := serverGroupAttachmentUnitCreate(t, r, resourceSchema, objectType)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded despite a definite refusal")
	}
	if text := serverGroupAttachmentUnitDiagnosticsText(resp.Diagnostics); !strings.Contains(text, "InvalidParameter") {
		t.Fatalf("Create diagnostics do not report the refusal code: %s", text)
	}
	if id, ok := serverGroupAttachmentUnitStateId(t, resp.State.Raw); ok {
		t.Fatalf("Create state id = %q after a refused and unlanded add, want no identity", id)
	}
	requireServerGroupAttachmentAddTokens(t, script, 1)
	requireServerGroupAttachmentActions(t, script, "ListServerGroupServers", "AddServersToServerGroup")
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateRefusesAdoption(t *testing.T) {
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			return http.StatusOK, serverGroupAttachmentUnitListEntry, false
		case "AddServersToServerGroup":
			t.Error("an add was attempted over an entry that existed before the write")
			return http.StatusOK, "{}", false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	resp := serverGroupAttachmentUnitCreate(t, r, resourceSchema, objectType)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded over a pre-existing backend")
	}
	if text := serverGroupAttachmentUnitDiagnosticsText(resp.Diagnostics); !strings.Contains(text, "already exists") {
		t.Fatalf("Create diagnostics do not report the refused adoption: %s", text)
	}
	// The refusal must guide the composite id import of the attachment
	// itself: importing the server group would not adopt this entry, and
	// without inline servers blocks its next update would remove the
	// backend server.
	wantImport := fmt.Sprintf("terraform import alicloud_alb_server_group_attachment.example %q", serverGroupAttachmentUnitId)
	if text := serverGroupAttachmentUnitDiagnosticsText(resp.Diagnostics); !strings.Contains(text, wantImport) {
		t.Fatalf("Create refusal does not guide the composite id import of the attachment: %s", text)
	}
	if id, ok := serverGroupAttachmentUnitStateId(t, resp.State.Raw); ok {
		t.Fatalf("Create state id = %q over a pre-existing backend, want no identity", id)
	}
	requireServerGroupAttachmentActions(t, script, "ListServerGroupServers")
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateDeadlineAbandonedMidAttempt(t *testing.T) {
	// The operation deadline fires while the add is still in flight:
	// RetryWithPolicy abandons the attempt and returns the operation
	// context's bare DeadlineExceeded, an error that never passes through
	// the closure's per-attempt classification. The abandoned call may
	// still land on the service, so Create must read that bare error as an
	// uncertain write, run the reconciliation lookup and keep the identity
	// of a backend the lookup finds.
	script := &serverGroupAttachmentTestServer{
		delays: map[string]time.Duration{"AddServersToServerGroup": 10 * time.Second},
	}
	lookups := 0
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			lookups++
			if lookups == 1 {
				return http.StatusOK, serverGroupAttachmentUnitListEmpty, false
			}
			// The abandoned add landed before the reconciliation lookup.
			return http.StatusOK, serverGroupAttachmentUnitListEntry, false
		case "AddServersToServerGroup":
			return http.StatusOK, `{"RequestId":"r-add"}`, false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	resp := serverGroupAttachmentUnitCreatePlan(t, r, resourceSchema, objectType, serverGroupAttachmentUnitPlanCreateTimeout(t, objectType, "1s"))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded despite the deadline abandoning the add")
	}
	if text := serverGroupAttachmentUnitDiagnosticsText(resp.Diagnostics); !strings.Contains(text, "AddServersToServerGroup") {
		t.Fatalf("Create diagnostics do not mention the abandoned action: %s", text)
	}
	id, ok := serverGroupAttachmentUnitStateId(t, resp.State.Raw)
	if !ok || id != serverGroupAttachmentUnitId {
		t.Fatalf("Create state id = %q (present %t), want %q: a deadline-abandoned add that landed must not become an orphan", id, ok, serverGroupAttachmentUnitId)
	}
	requireServerGroupAttachmentAddTokens(t, script, 1)
	requireServerGroupAttachmentActions(t, script, "ListServerGroupServers", "AddServersToServerGroup", "ListServerGroupServers")
}

// lintignore: R001
func TestUnitServerGroupAttachmentIdentityPlanModifiers(t *testing.T) {
	// server_ip, port and remote_ip_enabled are Optional+Computed identity
	// arguments. On an in-place update Terraform core hands an unset one to
	// the provider as unknown, so the modifier set must carry the settled
	// state value over (UseStateForUnknown) and demand a reattach only when
	// the configuration itself changes (RequiresReplaceIfConfigured). A
	// plain RequiresReplace compares that unknown against the state and
	// reattaches the server on every weight or description update.
	script := &serverGroupAttachmentTestServer{}
	_, resourceSchema, _ := serverGroupAttachmentUnitResource(t, script)
	modifierTypeNames := func(t *testing.T, attributeName string) string {
		t.Helper()
		attribute, ok := resourceSchema.Attributes[attributeName]
		if !ok {
			t.Fatalf("schema has no %s attribute", attributeName)
		}
		var names []string
		switch typed := attribute.(type) {
		case fwschema.StringAttribute:
			for _, modifier := range typed.PlanModifiers {
				names = append(names, fmt.Sprintf("%T", modifier))
			}
		case fwschema.Int64Attribute:
			for _, modifier := range typed.PlanModifiers {
				names = append(names, fmt.Sprintf("%T", modifier))
			}
		case fwschema.BoolAttribute:
			for _, modifier := range typed.PlanModifiers {
				names = append(names, fmt.Sprintf("%T", modifier))
			}
		default:
			t.Fatalf("attribute %s has unexpected schema type %T", attributeName, attribute)
		}
		return strings.Join(names, ",")
	}
	for _, attributeName := range []string{"server_ip", "port", "remote_ip_enabled"} {
		names := strings.Split(modifierTypeNames(t, attributeName), ",")
		if len(names) != 2 {
			t.Fatalf("%s has %d plan modifiers (%s), want exactly the state carry-over and the configured-change reattach", attributeName, len(names), strings.Join(names, ","))
		}
		carries, reattaches := false, false
		for _, name := range names {
			switch {
			case strings.Contains(strings.ToLower(name), "usestateforunknown"):
				carries = true
			case strings.Contains(strings.ToLower(name), "requiresreplaceif"):
				// RequiresReplaceIfConfigured renders as an unexported
				// requiresReplaceIfModifier; a plain requiresReplaceModifier
				// lacks the If and still fails the case below.
				reattaches = true
			default:
				t.Fatalf("%s carries an unexpected plan modifier %s", attributeName, name)
			}
		}
		if !carries || !reattaches {
			t.Fatalf("%s plan modifiers %s must pair UseStateForUnknown with RequiresReplaceIfConfigured", attributeName, strings.Join(names, ","))
		}
	}
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateUncertainButNotLanded(t *testing.T) {
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			return http.StatusOK, serverGroupAttachmentUnitListEmpty, false
		case "AddServersToServerGroup":
			return http.StatusOK, "not json at all", false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	resp := serverGroupAttachmentUnitCreate(t, r, resourceSchema, objectType)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded despite an undecodable add receipt")
	}
	if id, ok := serverGroupAttachmentUnitStateId(t, resp.State.Raw); ok {
		t.Fatalf("Create state id = %q although the reconciliation lookup found nothing, want no identity", id)
	}
	requireServerGroupAttachmentAddTokens(t, script, 1)
	requireServerGroupAttachmentActions(t, script, "ListServerGroupServers", "AddServersToServerGroup", "ListServerGroupServers")
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateRecoverThenReadAndDestroy(t *testing.T) {
	// An ambiguous create that kept the identity must converge: Read
	// refreshes the backend from the group, and Delete detaches it, so the
	// recovered attachment never strands. The absent-waiter's first poll
	// runs ~5s after the remove, which the delete timeout (5m) covers.
	script := &serverGroupAttachmentTestServer{}
	landed, removed := false, false
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			if landed && !removed {
				return http.StatusOK, serverGroupAttachmentUnitListEntry, false
			}
			return http.StatusOK, serverGroupAttachmentUnitListEmpty, false
		case "AddServersToServerGroup":
			landed = true
			return http.StatusOK, "not json at all", false
		case "RemoveServersFromServerGroup":
			removed = true
			return http.StatusOK, `{"RequestId":"r-remove"}`, false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	createResp := serverGroupAttachmentUnitCreate(t, r, resourceSchema, objectType)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create succeeded despite an undecodable add receipt")
	}
	id, ok := serverGroupAttachmentUnitStateId(t, createResp.State.Raw)
	if !ok || id != serverGroupAttachmentUnitId {
		t.Fatalf("Create state id = %q (present %t), want %q", id, ok, serverGroupAttachmentUnitId)
	}
	requireServerGroupAttachmentAddTokens(t, script, 1)

	state := tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw}
	readResp := fwresource.ReadResponse{State: state}
	r.Read(context.Background(), fwresource.ReadRequest{State: state}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("reading the recovered attachment: %v", readResp.Diagnostics)
	}
	if got := serverGroupAttachmentUnitStateString(t, readResp.State.Raw, "status"); got != "Available" {
		t.Fatalf("read status = %q, want %q", got, "Available")
	}

	deleteResp := fwresource.DeleteResponse{}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: readResp.State.Raw}}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("destroying the recovered attachment: %v", deleteResp.Diagnostics)
	}
	removes := script.removeFormsSnapshot()
	if len(removes) != 1 {
		t.Fatalf("RemoveServersFromServerGroup calls = %d, want 1", len(removes))
	}
	removeForm := removes[0]
	if removeForm["ServerGroupId"] != "sgp-unit" {
		t.Fatalf("remove ServerGroupId = %q, want %q", removeForm["ServerGroupId"], "sgp-unit")
	}
	// RPC flattens the server list into dot-separated form keys, one entry
	// per add: Servers.1.ServerId, Servers.1.Port, ...
	if removeForm["Servers.1.ServerId"] != "172.16.0.2" || removeForm["Servers.1.Port"] != "80" {
		t.Fatalf("remove Servers entry = ServerId %q Port %q, want the unit backend 172.16.0.2:80",
			removeForm["Servers.1.ServerId"], removeForm["Servers.1.Port"])
	}
	if removeForm["Servers.2.ServerId"] != "" {
		t.Fatalf("remove carried a second server entry: Servers.2.ServerId = %q", removeForm["Servers.2.ServerId"])
	}
	for _, action := range script.actionList() {
		switch action {
		case "ListServerGroupServers", "AddServersToServerGroup", "RemoveServersFromServerGroup":
		default:
			t.Fatalf("unexpected RPC action %q", action)
		}
	}
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateLandedButResponseLostUnknownComputed(t *testing.T) {
	// The add lands but its receipt cannot be decoded, and the plan came from
	// a configuration that left every optional argument out. The failed create
	// must still store a usable resource identity whose every attribute is
	// known, not the unknowns Terraform core handed the provider.
	script := &serverGroupAttachmentTestServer{}
	lookups := 0
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			lookups++
			if lookups == 1 {
				return http.StatusOK, serverGroupAttachmentUnitListEmpty, false
			}
			return http.StatusOK, serverGroupAttachmentUnitListEntry, false
		case "AddServersToServerGroup":
			// The add lands, but the receipt cannot be decoded.
			return http.StatusOK, "not json at all", false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	resp := serverGroupAttachmentUnitCreatePlan(t, r, resourceSchema, objectType, serverGroupAttachmentUnitPlanOmitted(objectType))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded despite an undecodable add receipt")
	}
	if text := serverGroupAttachmentUnitDiagnosticsText(resp.Diagnostics); !strings.Contains(text, "AddServersToServerGroup") {
		t.Fatalf("Create diagnostics do not report the failed add: %s", text)
	}
	if count := serverGroupAttachmentUnitErrorCount(resp.Diagnostics); count != 1 {
		t.Fatalf("Create error diagnostics = %d, want the single original failure", count)
	}
	id, ok := serverGroupAttachmentUnitStateId(t, resp.State.Raw)
	if !ok || id != serverGroupAttachmentUnitId {
		t.Fatalf("Create state id = %q (present %t), want %q", id, ok, serverGroupAttachmentUnitId)
	}
	serverGroupAttachmentUnitRequireKnownState(t, resp.State.Raw)
	var stateValues map[string]tftypes.Value
	if err := resp.State.Raw.As(&stateValues); err != nil {
		t.Fatalf("decoding state attributes: %s", err)
	}
	if !stateValues["description"].IsNull() {
		t.Fatalf("state description = %v, want null: an omitted description must not leak its unknown plan value", stateValues["description"])
	}
	requireServerGroupAttachmentAddTokens(t, script, 1)
	requireServerGroupAttachmentActions(t, script, "ListServerGroupServers", "AddServersToServerGroup", "ListServerGroupServers")
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateAcknowledgedButWaitFailedUnknownComputed(t *testing.T) {
	// The add is acknowledged, but the follow-up read fails with a
	// non-retryable error, so the waiter aborts on its first poll. The plan
	// came from a configuration that left every optional argument out, and the
	// failed create must still store a usable identity with no unknown
	// attributes. The waiter waits its 5s delay before the first poll, which
	// the create timeout (5m) covers.
	script := &serverGroupAttachmentTestServer{}
	lookups := 0
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			lookups++
			if lookups == 1 {
				return http.StatusOK, serverGroupAttachmentUnitListEmpty, false
			}
			// Every wait-poll read fails with a decodable InvalidParameter:
			// the read policy classifies it as non-retryable and the waiter
			// aborts immediately with that error.
			return http.StatusBadRequest, serverGroupAttachmentUnitRefused, false
		case "AddServersToServerGroup":
			return http.StatusOK, `{"RequestId":"r-add"}`, false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	resp := serverGroupAttachmentUnitCreatePlan(t, r, resourceSchema, objectType, serverGroupAttachmentUnitPlanOmitted(objectType))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded although waiting for the server failed")
	}
	if text := serverGroupAttachmentUnitDiagnosticsText(resp.Diagnostics); !strings.Contains(text, "waiting for the server to appear in the server group") {
		t.Fatalf("Create diagnostics do not report the failed wait: %s", text)
	}
	if count := serverGroupAttachmentUnitErrorCount(resp.Diagnostics); count != 1 {
		t.Fatalf("Create error diagnostics = %d, want the single original failure", count)
	}
	id, ok := serverGroupAttachmentUnitStateId(t, resp.State.Raw)
	if !ok || id != serverGroupAttachmentUnitId {
		t.Fatalf("Create state id = %q (present %t), want %q", id, ok, serverGroupAttachmentUnitId)
	}
	serverGroupAttachmentUnitRequireKnownState(t, resp.State.Raw)
	var stateValues map[string]tftypes.Value
	if err := resp.State.Raw.As(&stateValues); err != nil {
		t.Fatalf("decoding state attributes: %s", err)
	}
	if !stateValues["description"].IsNull() {
		t.Fatalf("state description = %v, want null: an omitted description must not leak its unknown plan value", stateValues["description"])
	}
	requireServerGroupAttachmentAddTokens(t, script, 1)
	requireServerGroupAttachmentActions(t, script, "ListServerGroupServers", "AddServersToServerGroup", "ListServerGroupServers")
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateFcBackend(t *testing.T) {
	// An Fc backend attaches without a port and a weight: the add form must
	// carry the function ARN and the server type only, the entry reports the
	// server IP the group assigned to the function, and the state reads it
	// back while port, weight and description stay null. The waiter waits its
	// 5s delay before the first poll, which the create timeout (5m) covers.
	script := &serverGroupAttachmentTestServer{}
	lookups := 0
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			lookups++
			if lookups == 1 {
				return http.StatusOK, serverGroupAttachmentUnitListEmpty, false
			}
			return http.StatusOK, serverGroupAttachmentUnitFcListEntry, false
		case "AddServersToServerGroup":
			return http.StatusOK, `{"RequestId":"r-add"}`, false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	resp := serverGroupAttachmentUnitCreatePlan(t, r, resourceSchema, objectType, serverGroupAttachmentUnitFcPlan(objectType))
	if resp.Diagnostics.HasError() {
		t.Fatalf("creating the Fc attachment: %v", resp.Diagnostics)
	}
	id, ok := serverGroupAttachmentUnitStateId(t, resp.State.Raw)
	if !ok || id != serverGroupAttachmentUnitFcId {
		t.Fatalf("Create state id = %q (present %t), want %q", id, ok, serverGroupAttachmentUnitFcId)
	}
	adds := script.addFormsSnapshot()
	if len(adds) != 1 {
		t.Fatalf("AddServersToServerGroup calls = %d, want 1", len(adds))
	}
	// The Fc plan leaves the port, the weight, the server IP, the description
	// and remote IP preservation unset, so the add form must carry none of
	// them: Fc backends are attached by their ARN alone.
	addForm := adds[0]
	if addForm["Servers.1.ServerId"] != serverGroupAttachmentUnitFcArn {
		t.Fatalf("add Servers.1.ServerId = %q, want the function ARN %q", addForm["Servers.1.ServerId"], serverGroupAttachmentUnitFcArn)
	}
	if addForm["Servers.1.ServerType"] != "Fc" {
		t.Fatalf("add Servers.1.ServerType = %q, want Fc", addForm["Servers.1.ServerType"])
	}
	for _, key := range []string{"Servers.1.Port", "Servers.1.Weight", "Servers.1.ServerIp", "Servers.1.RemoteIpEnabled", "Servers.1.Description"} {
		if addForm[key] != "" {
			t.Fatalf("add form carries %s = %q for an Fc backend, want it absent", key, addForm[key])
		}
	}
	requireServerGroupAttachmentAddTokens(t, script, 1)

	if got := serverGroupAttachmentUnitStateString(t, resp.State.Raw, "server_id"); got != serverGroupAttachmentUnitFcArn {
		t.Fatalf("state server_id = %q, want the function ARN %q", got, serverGroupAttachmentUnitFcArn)
	}
	if got := serverGroupAttachmentUnitStateString(t, resp.State.Raw, "status"); got != "Available" {
		t.Fatalf("state status = %q, want %q", got, "Available")
	}
	// The group assigns the function an IP, which the state reads back.
	if got := serverGroupAttachmentUnitStateString(t, resp.State.Raw, "server_ip"); got != "10.0.1.5" {
		t.Fatalf("state server_ip = %q, want the assigned %q", got, "10.0.1.5")
	}
	var stateValues map[string]tftypes.Value
	if err := resp.State.Raw.As(&stateValues); err != nil {
		t.Fatalf("decoding state attributes: %s", err)
	}
	for _, attribute := range []string{"port", "weight", "description"} {
		if !stateValues[attribute].IsNull() {
			t.Fatalf("state %s = %v, want null: an Fc backend carries none of it", attribute, stateValues[attribute])
		}
	}
	if serverGroupAttachmentUnitStateBool(t, resp.State.Raw, "remote_ip_enabled") {
		t.Fatal("state remote_ip_enabled = true, want false: only Ip backends preserve remote IPs")
	}

	// The stored identity must survive a refresh: the Fc entry matches the
	// parsed ID, so the read keeps the attachment instead of removing it.
	state := tfsdk.State{Schema: resourceSchema, Raw: resp.State.Raw}
	readResp := fwresource.ReadResponse{State: state}
	r.Read(context.Background(), fwresource.ReadRequest{State: state}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("reading the Fc attachment: %v", readResp.Diagnostics)
	}
	if got := serverGroupAttachmentUnitStateString(t, readResp.State.Raw, "server_id"); got != serverGroupAttachmentUnitFcArn {
		t.Fatalf("read state server_id = %q, want the function ARN %q", got, serverGroupAttachmentUnitFcArn)
	}
	requireServerGroupAttachmentActions(t, script, "ListServerGroupServers", "AddServersToServerGroup", "ListServerGroupServers", "ListServerGroupServers")
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateFcRejectsPortAndWeight(t *testing.T) {
	// A configuration that pairs server_type Fc with a port or a weight is
	// rejected before any RPC leaves: both cross-field violations are reported
	// together. The answer refuses to serve any action, so an unexpected call
	// fails the test instead of passing silently.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		t.Errorf("unexpected RPC action %q: the Fc cross-field validation must reject the plan before any call", action)
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	plan := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn),
		"server_type":     tftypes.NewValue(tftypes.String, "Fc"),
		"port":            tftypes.NewValue(tftypes.Number, 80),
		"weight":          tftypes.NewValue(tftypes.Number, 50),
	})
	resp := serverGroupAttachmentUnitCreatePlan(t, r, resourceSchema, objectType, plan)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded although the Fc plan sets both a port and a weight")
	}
	if count := serverGroupAttachmentUnitErrorCount(resp.Diagnostics); count != 2 {
		t.Fatalf("Create error diagnostics = %d, want one error per violated argument", count)
	}
	text := serverGroupAttachmentUnitDiagnosticsText(resp.Diagnostics)
	for _, want := range []string{
		"port must not be set when server_type is Fc",
		"weight must not be set when server_type is Fc",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("Create diagnostics do not report %q: %s", want, text)
		}
	}
	if actions := script.actionList(); len(actions) != 0 {
		t.Fatalf("RPC actions = %v, want none: the invalid plan must be rejected before any call", actions)
	}
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateFcRejectsServerIp(t *testing.T) {
	// The apply-side last line of defense for the Fc server_ip: a plan that
	// pairs the Fc identity with a server_ip is rejected before any RPC leaves.
	// The add of an Fc backend sends no ServerIp while the resource ID embeds
	// the configured one, and ListServerGroupServers reports no ServerIp for the
	// Fc entry, so the identity could never be matched back — the backend would
	// drift out of management with a real cloud residue.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		t.Errorf("unexpected RPC action %q: the Fc cross-field validation must reject the plan before any call", action)
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	plan := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn),
		"server_type":     tftypes.NewValue(tftypes.String, "Fc"),
		"server_ip":       tftypes.NewValue(tftypes.String, "10.0.1.5"),
	})
	resp := serverGroupAttachmentUnitCreatePlan(t, r, resourceSchema, objectType, plan)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded although the Fc plan sets a server_ip")
	}
	if count := serverGroupAttachmentUnitErrorCount(resp.Diagnostics); count != 1 {
		t.Fatalf("Create error diagnostics = %d, want the single violated argument", count)
	}
	if text := serverGroupAttachmentUnitDiagnosticsText(resp.Diagnostics); !strings.Contains(text, "server_ip must not be set when server_type is Fc") {
		t.Fatalf("Create diagnostics do not report the Fc server_ip violation: %s", text)
	}
	if actions := script.actionList(); len(actions) != 0 {
		t.Fatalf("RPC actions = %v, want none: the invalid plan must be rejected before any call", actions)
	}
}

// lintignore: R001
func TestUnitServerGroupAttachmentValidateConfigRejectsFcArguments(t *testing.T) {
	// The plan-stage refusal: a configuration that pairs server_type Fc with
	// any of server_ip, port or weight fails inside terraform plan, before any
	// write request can leave. This is exactly the reported defect: adding a
	// port to the configuration of an existing Fc binding is otherwise planned
	// as a detach of the live backend followed by a reattach, and the
	// create-side check would only refuse the rebuild after the backend is
	// already removed; a configured server_ip builds an identity the list can
	// never match back. The answer refuses to serve any action, so an
	// unexpected Delete or Update call fails the test instead of passing.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		t.Errorf("unexpected RPC action %q: the Fc cross-field validation must reject the configuration inside terraform plan", action)
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	config := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn),
		"server_type":     tftypes.NewValue(tftypes.String, "Fc"),
		"server_ip":       tftypes.NewValue(tftypes.String, "10.0.1.5"),
		"port":            tftypes.NewValue(tftypes.Number, 80),
		"weight":          tftypes.NewValue(tftypes.Number, 50),
	})
	validator, ok := r.(fwresource.ResourceWithValidateConfig)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithValidateConfig", r)
	}
	validateResp := fwresource.ValidateConfigResponse{}
	validator.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, &validateResp)
	if !validateResp.Diagnostics.HasError() {
		t.Fatal("ValidateConfig succeeded although the Fc configuration sets server_ip, port and weight")
	}
	if count := serverGroupAttachmentUnitErrorCount(validateResp.Diagnostics); count != 3 {
		t.Fatalf("ValidateConfig error diagnostics = %d, want one error per violated argument", count)
	}
	text := serverGroupAttachmentUnitDiagnosticsText(validateResp.Diagnostics)
	for _, want := range []string{
		"server_ip must not be set when server_type is Fc",
		"port must not be set when server_type is Fc",
		"weight must not be set when server_type is Fc",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("ValidateConfig diagnostics do not report %q: %s", want, text)
		}
	}
	if actions := script.actionList(); len(actions) != 0 {
		t.Fatalf("RPC actions = %v, want none: the invalid configuration must be rejected inside the plan, before any Delete or Update request", actions)
	}
}

// lintignore: R001
func TestUnitServerGroupAttachmentValidateConfigAcceptsFcWithoutArguments(t *testing.T) {
	// The counterpart: an Fc configuration that leaves server_ip, port and
	// weight out is the only supported shape, and the validate-time guard must
	// not refuse it.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		t.Errorf("unexpected RPC action %q: config validation never talks to the API", action)
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	config := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn),
		"server_type":     tftypes.NewValue(tftypes.String, "Fc"),
	})
	validator, ok := r.(fwresource.ResourceWithValidateConfig)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithValidateConfig", r)
	}
	validateResp := fwresource.ValidateConfigResponse{}
	validator.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, &validateResp)
	if count := serverGroupAttachmentUnitErrorCount(validateResp.Diagnostics); count != 0 {
		t.Fatalf("ValidateConfig error diagnostics = %d, want none: an Fc configuration without the reserved arguments is valid: %s", count, serverGroupAttachmentUnitDiagnosticsText(validateResp.Diagnostics))
	}
	if actions := script.actionList(); len(actions) != 0 {
		t.Fatalf("RPC actions = %v, want none: config validation never talks to the API", actions)
	}
}

// lintignore: R001
func TestUnitServerGroupAttachmentModifyPlanRejectsFcArgumentsOnResolvedType(t *testing.T) {
	// server_type references another resource's computed attribute, so the
	// configuration carries it unknown and ValidateConfig cannot see it; only
	// the plan resolves it to Fc. The plan-time guard must still refuse the
	// configured port and weight before any write request can leave: the
	// reattach the port change schedules on the existing Fc binding must fail
	// inside the plan, not after the live backend was detached. The answer
	// refuses to serve any action, so an unexpected Delete or Update call fails
	// the test instead of passing.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		t.Errorf("unexpected RPC action %q: the plan-time guard must reject the change inside terraform plan", action)
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	config := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn),
		"server_type":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"port":            tftypes.NewValue(tftypes.Number, 80),
		"weight":          tftypes.NewValue(tftypes.Number, 50),
	})
	plan := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn),
		"server_type":     tftypes.NewValue(tftypes.String, "Fc"),
		"port":            tftypes.NewValue(tftypes.Number, 80),
		"weight":          tftypes.NewValue(tftypes.Number, 50),
	})
	state := tfsdk.State{
		Schema: resourceSchema,
		Raw: serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
			"id":              tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcId),
			"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
			"server_id":       tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn),
			"server_type":     tftypes.NewValue(tftypes.String, "Fc"),
			"server_ip":       tftypes.NewValue(tftypes.String, "10.0.1.5"),
			"status":          tftypes.NewValue(tftypes.String, "Available"),
		}),
	}
	planner, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	modifyResp := fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}}
	planner.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		State:  state,
	}, &modifyResp)
	if !modifyResp.Diagnostics.HasError() {
		t.Fatal("ModifyPlan succeeded although the resolved Fc plan sets a port and a weight")
	}
	if count := serverGroupAttachmentUnitErrorCount(modifyResp.Diagnostics); count != 2 {
		t.Fatalf("ModifyPlan error diagnostics = %d, want one error per violated argument", count)
	}
	text := serverGroupAttachmentUnitDiagnosticsText(modifyResp.Diagnostics)
	for _, want := range []string{
		"port must not be set when server_type is Fc",
		"weight must not be set when server_type is Fc",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("ModifyPlan diagnostics do not report %q: %s", want, text)
		}
	}
	if actions := script.actionList(); len(actions) != 0 {
		t.Fatalf("RPC actions = %v, want none: the reattach must be rejected inside the plan, before any Delete or Update request", actions)
	}
}

// lintignore: R001
func TestUnitServerGroupAttachmentModifyPlanAcceptsFcCarryOver(t *testing.T) {
	// An in-place update of an existing Fc binding that changes only the
	// description: the plan resolves the referenced server_type to Fc and
	// carries the state's assigned server IP over, while port and weight stay
	// unknown. None of the carried-over values may be mistaken for a
	// violation — only arguments the configuration itself spells out count.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		t.Errorf("unexpected RPC action %q: the plan-time guard never talks to the API", action)
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	config := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn),
		"server_type":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"description":     tftypes.NewValue(tftypes.String, "updated description"),
	})
	plan := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn),
		"server_type":     tftypes.NewValue(tftypes.String, "Fc"),
		// The state carry-over of an unset argument: the assigned server IP is
		// known in the plan although the configuration does not set it.
		"server_ip":   tftypes.NewValue(tftypes.String, "10.0.1.5"),
		"description": tftypes.NewValue(tftypes.String, "updated description"),
		"port":        tftypes.NewValue(tftypes.Number, tftypes.UnknownValue),
		"weight":      tftypes.NewValue(tftypes.Number, tftypes.UnknownValue),
	})
	state := tfsdk.State{
		Schema: resourceSchema,
		Raw: serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
			"id":              tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcId),
			"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
			"server_id":       tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn),
			"server_type":     tftypes.NewValue(tftypes.String, "Fc"),
			"server_ip":       tftypes.NewValue(tftypes.String, "10.0.1.5"),
			"status":          tftypes.NewValue(tftypes.String, "Available"),
		}),
	}
	planner, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	modifyResp := fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}}
	planner.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		State:  state,
	}, &modifyResp)
	if count := serverGroupAttachmentUnitErrorCount(modifyResp.Diagnostics); count != 0 {
		t.Fatalf("ModifyPlan error diagnostics = %d, want none: the state carry-over of an Fc binding is not a violation: %s", count, serverGroupAttachmentUnitDiagnosticsText(modifyResp.Diagnostics))
	}
	if actions := script.actionList(); len(actions) != 0 {
		t.Fatalf("RPC actions = %v, want none: the plan-time guard never talks to the API", actions)
	}
}

func TestUnitServerGroupAttachmentValidateConfigRejectsRemoteIpEnabledOnNonIp(t *testing.T) {
	// The plan-stage refusal for the non Ip contract: the add API accepts
	// RemoteIpEnabled for ServerType Ip only, and the list always reports false
	// for the other backends, so a configured true never converges — the
	// reattach its plan modifier schedules would detach the live backend server
	// and re-add it on every apply, and the plan would keep asking for the
	// replacement. The refusal must land inside terraform plan, before any write
	// request can leave. The answer refuses to serve any action, so an
	// unexpected Delete or Update call fails the test instead of passing.
	for _, serverType := range []string{"Ecs", "Eni", "Eci", "Fc"} {
		t.Run(serverType, func(t *testing.T) {
			script := &serverGroupAttachmentTestServer{}
			script.answer = func(action string) (int, string, bool) {
				t.Errorf("unexpected RPC action %q: the remote_ip_enabled cross-field validation must reject the configuration inside terraform plan", action)
				return http.StatusOK, "{}", false
			}
			r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
			// The port is spelled out for the backends that take one, so the
			// Fc subtest reports the remote_ip_enabled violation alone — the
			// Fc reserved-arguments guard is covered by its own tests.
			configValues := map[string]tftypes.Value{
				"server_group_id":   tftypes.NewValue(tftypes.String, "sgp-unit"),
				"server_id":         tftypes.NewValue(tftypes.String, "i-unit"),
				"server_type":       tftypes.NewValue(tftypes.String, serverType),
				"remote_ip_enabled": tftypes.NewValue(tftypes.Bool, true),
			}
			if serverType != "Fc" {
				configValues["port"] = tftypes.NewValue(tftypes.Number, 80)
			}
			config := serverGroupAttachmentUnitObject(objectType, configValues)
			validator, ok := r.(fwresource.ResourceWithValidateConfig)
			if !ok {
				t.Fatalf("%T does not implement resource.ResourceWithValidateConfig", r)
			}
			validateResp := fwresource.ValidateConfigResponse{}
			validator.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{
				Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
			}, &validateResp)
			if !validateResp.Diagnostics.HasError() {
				t.Fatal("ValidateConfig succeeded although a non Ip backend enables remote_ip_enabled")
			}
			if count := serverGroupAttachmentUnitErrorCount(validateResp.Diagnostics); count != 1 {
				t.Fatalf("ValidateConfig error diagnostics = %d, want exactly the remote_ip_enabled violation: %s", count, serverGroupAttachmentUnitDiagnosticsText(validateResp.Diagnostics))
			}
			text := serverGroupAttachmentUnitDiagnosticsText(validateResp.Diagnostics)
			want := fmt.Sprintf("remote_ip_enabled must not be set to true when server_type is %s", serverType)
			if !strings.Contains(text, want) {
				t.Fatalf("ValidateConfig diagnostics do not report %q: %s", want, text)
			}
			if actions := script.actionList(); len(actions) != 0 {
				t.Fatalf("RPC actions = %v, want none: the invalid configuration must be rejected inside the plan, before any Delete or Update request", actions)
			}
		})
	}
}

func TestUnitServerGroupAttachmentValidateConfigAcceptsRemoteIpEnabled(t *testing.T) {
	// The counterpart: remote_ip_enabled true stays valid for the Ip backend
	// it belongs to, and an explicit false — the value the server group reports
	// for non Ip backends anyway — stays valid for a non Ip backend. The guard
	// refuses neither shape.
	cases := []struct {
		name         string
		serverType   string
		remoteIpTrue bool
	}{
		{"Ip true", "Ip", true},
		{"Ecs false", "Ecs", false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			script := &serverGroupAttachmentTestServer{}
			script.answer = func(action string) (int, string, bool) {
				t.Errorf("unexpected RPC action %q: config validation never talks to the API", action)
				return http.StatusOK, "{}", false
			}
			r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
			config := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
				"server_group_id":   tftypes.NewValue(tftypes.String, "sgp-unit"),
				"server_id":         tftypes.NewValue(tftypes.String, "i-unit"),
				"server_type":       tftypes.NewValue(tftypes.String, testCase.serverType),
				"port":              tftypes.NewValue(tftypes.Number, 80),
				"remote_ip_enabled": tftypes.NewValue(tftypes.Bool, testCase.remoteIpTrue),
			})
			validator, ok := r.(fwresource.ResourceWithValidateConfig)
			if !ok {
				t.Fatalf("%T does not implement resource.ResourceWithValidateConfig", r)
			}
			validateResp := fwresource.ValidateConfigResponse{}
			validator.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{
				Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
			}, &validateResp)
			if count := serverGroupAttachmentUnitErrorCount(validateResp.Diagnostics); count != 0 {
				t.Fatalf("ValidateConfig error diagnostics = %d, want none: this remote_ip_enabled shape is valid: %s", count, serverGroupAttachmentUnitDiagnosticsText(validateResp.Diagnostics))
			}
			if actions := script.actionList(); len(actions) != 0 {
				t.Fatalf("RPC actions = %v, want none: config validation never talks to the API", actions)
			}
		})
	}
}

func TestUnitServerGroupAttachmentModifyPlanRejectsRemoteIpEnabledOnResolvedNonIp(t *testing.T) {
	// server_type references another resource's computed attribute, so the
	// configuration carries it unknown and ValidateConfig cannot see it; only
	// the plan resolves it to Ecs. The plan-time guard must still refuse the
	// configured remote_ip_enabled true before any write request can leave:
	// on the existing binding the reattach the change schedules — detach the
	// live backend server, then re-add it with the same unreachable
	// configuration — must fail inside the plan, not after the backend was
	// detached. The answer refuses to serve any action, so an unexpected
	// Delete or Update call fails the test instead of passing.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		t.Errorf("unexpected RPC action %q: the plan-time guard must reject the change inside terraform plan", action)
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	config := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id":   tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":         tftypes.NewValue(tftypes.String, "i-unit"),
		"server_type":       tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"port":              tftypes.NewValue(tftypes.Number, 80),
		"remote_ip_enabled": tftypes.NewValue(tftypes.Bool, true),
	})
	plan := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id":   tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":         tftypes.NewValue(tftypes.String, "i-unit"),
		"server_type":       tftypes.NewValue(tftypes.String, "Ecs"),
		"port":              tftypes.NewValue(tftypes.Number, 80),
		"remote_ip_enabled": tftypes.NewValue(tftypes.Bool, true),
	})
	state := tfsdk.State{
		Schema: resourceSchema,
		Raw: serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
			"id":              tftypes.NewValue(tftypes.String, "sgp-unit_i-unit_10.0.1.5_Ecs_80"),
			"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
			"server_id":       tftypes.NewValue(tftypes.String, "i-unit"),
			"server_type":     tftypes.NewValue(tftypes.String, "Ecs"),
			"server_ip":       tftypes.NewValue(tftypes.String, "10.0.1.5"),
			"port":            tftypes.NewValue(tftypes.Number, 80),
			"status":          tftypes.NewValue(tftypes.String, "Available"),
		}),
	}
	planner, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	modifyResp := fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}}
	planner.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		State:  state,
	}, &modifyResp)
	if !modifyResp.Diagnostics.HasError() {
		t.Fatal("ModifyPlan succeeded although the resolved non Ip plan enables remote_ip_enabled")
	}
	if count := serverGroupAttachmentUnitErrorCount(modifyResp.Diagnostics); count != 1 {
		t.Fatalf("ModifyPlan error diagnostics = %d, want exactly the remote_ip_enabled violation: %s", count, serverGroupAttachmentUnitDiagnosticsText(modifyResp.Diagnostics))
	}
	text := serverGroupAttachmentUnitDiagnosticsText(modifyResp.Diagnostics)
	if want := "remote_ip_enabled must not be set to true when server_type is Ecs"; !strings.Contains(text, want) {
		t.Fatalf("ModifyPlan diagnostics do not report %q: %s", want, text)
	}
	if actions := script.actionList(); len(actions) != 0 {
		t.Fatalf("RPC actions = %v, want none: the reattach must be rejected inside the plan, before any Delete or Update request", actions)
	}
}

func TestUnitServerGroupAttachmentModifyPlanAcceptsRemoteIpEnabledOnIp(t *testing.T) {
	// The counterpart: the configuration references the server type of the
	// group's Ip backend and enables remote_ip_enabled — the only backend the
	// argument takes effect on. The resolved plan keeps the configuration and
	// the plan-time guard must not refuse it. A carried-over false on a non Ip
	// binding is covered by the Fc carry-over test: the guard reads the
	// configuration, and an argument the configuration leaves out is never a
	// violation.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		t.Errorf("unexpected RPC action %q: the plan-time guard never talks to the API", action)
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	config := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id":   tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":         tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"server_type":       tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"port":              tftypes.NewValue(tftypes.Number, 80),
		"remote_ip_enabled": tftypes.NewValue(tftypes.Bool, true),
	})
	plan := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id":   tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":         tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"server_type":       tftypes.NewValue(tftypes.String, "Ip"),
		"port":              tftypes.NewValue(tftypes.Number, 80),
		"remote_ip_enabled": tftypes.NewValue(tftypes.Bool, true),
	})
	state := tfsdk.State{
		Schema: resourceSchema,
		Raw: serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
			"id":              tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitId),
			"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
			"server_id":       tftypes.NewValue(tftypes.String, "172.16.0.2"),
			"server_type":     tftypes.NewValue(tftypes.String, "Ip"),
			"server_ip":       tftypes.NewValue(tftypes.String, "172.16.0.2"),
			"port":            tftypes.NewValue(tftypes.Number, 80),
			"status":          tftypes.NewValue(tftypes.String, "Available"),
		}),
	}
	planner, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	modifyResp := fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}}
	planner.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		State:  state,
	}, &modifyResp)
	if count := serverGroupAttachmentUnitErrorCount(modifyResp.Diagnostics); count != 0 {
		t.Fatalf("ModifyPlan error diagnostics = %d, want none: remote_ip_enabled true on the resolved Ip backend is valid: %s", count, serverGroupAttachmentUnitDiagnosticsText(modifyResp.Diagnostics))
	}
	if actions := script.actionList(); len(actions) != 0 {
		t.Fatalf("RPC actions = %v, want none: the plan-time guard never talks to the API", actions)
	}
}

func TestUnitServerGroupAttachmentCreateRejectsRemoteIpEnabledOnNonIp(t *testing.T) {
	// The apply-side last line of defense: an SDK-driven apply or a hand-built
	// plan can reach Create with a configuration the plan-time guards never
	// saw. The refusal must land before any write request can leave — the
	// re-add would repeat the unreachable configuration, and the pre-write
	// lookup before it is wasted all the same. The answer refuses to serve any
	// action, so an unexpected List or Add call fails the test instead of
	// passing.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		t.Errorf("unexpected RPC action %q: Create must refuse a non Ip backend that enables remote_ip_enabled before any write request", action)
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	plan := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id":   tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":         tftypes.NewValue(tftypes.String, "i-unit"),
		"server_type":       tftypes.NewValue(tftypes.String, "Ecs"),
		"port":              tftypes.NewValue(tftypes.Number, 80),
		"remote_ip_enabled": tftypes.NewValue(tftypes.Bool, true),
	})
	resp := serverGroupAttachmentUnitCreatePlan(t, r, resourceSchema, objectType, plan)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded although a non Ip backend enables remote_ip_enabled")
	}
	text := serverGroupAttachmentUnitDiagnosticsText(resp.Diagnostics)
	if want := "remote_ip_enabled must not be set to true when server_type is Ecs"; !strings.Contains(text, want) {
		t.Fatalf("Create diagnostics do not report %q: %s", want, text)
	}
	if actions := script.actionList(); len(actions) != 0 {
		t.Fatalf("RPC actions = %v, want none: the refusal must land before the pre-write lookup", actions)
	}
}

func TestUnitServerGroupAttachmentValidateConfigRejectsMissingPortOnNonFc(t *testing.T) {
	// The plan-stage refusal for the port contract: the port is part of the
	// backend identity — the resource ID and the add request both carry it —
	// and no computed source settles it for a non Fc backend, so a
	// configuration that leaves it out cannot describe the backend it manages.
	// The refusal must land inside terraform plan, before any write request
	// can leave: the create-side check would fail the apply only after the
	// identity change the missing port schedules already destroyed the old
	// binding. The answer refuses to serve any action, so an unexpected
	// Delete or Update call fails the test instead of passing.
	for _, serverType := range []string{"Ecs", "Eni", "Eci", "Ip"} {
		t.Run(serverType, func(t *testing.T) {
			serverId := "i-unit"
			if serverType == "Ip" {
				serverId = "172.16.0.2"
			}
			script := &serverGroupAttachmentTestServer{}
			script.answer = func(action string) (int, string, bool) {
				t.Errorf("unexpected RPC action %q: the missing-port cross-field validation must reject the configuration inside terraform plan", action)
				return http.StatusOK, "{}", false
			}
			r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
			config := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
				"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
				"server_id":       tftypes.NewValue(tftypes.String, serverId),
				"server_type":     tftypes.NewValue(tftypes.String, serverType),
			})
			validator, ok := r.(fwresource.ResourceWithValidateConfig)
			if !ok {
				t.Fatalf("%T does not implement resource.ResourceWithValidateConfig", r)
			}
			validateResp := fwresource.ValidateConfigResponse{}
			validator.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{
				Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
			}, &validateResp)
			if !validateResp.Diagnostics.HasError() {
				t.Fatalf("ValidateConfig succeeded although the %s configuration leaves the port out", serverType)
			}
			text := serverGroupAttachmentUnitDiagnosticsText(validateResp.Diagnostics)
			if count := serverGroupAttachmentUnitErrorCount(validateResp.Diagnostics); count != 1 {
				t.Fatalf("ValidateConfig error diagnostics = %d, want exactly the missing-port error: %s", count, text)
			}
			if want := fmt.Sprintf("port is required when server_type is %s", serverType); !strings.Contains(text, want) {
				t.Fatalf("ValidateConfig diagnostics do not report %q: %s", want, text)
			}
			if actions := script.actionList(); len(actions) != 0 {
				t.Fatalf("RPC actions = %v, want none: the invalid configuration must be rejected inside the plan, before any write request", actions)
			}
		})
	}
}

func TestUnitServerGroupAttachmentValidateConfigAcceptsUnknownPort(t *testing.T) {
	// The counterpart: an unknown port — a dynamic expression such as
	// cidrhost(...) or a referenced value the apply settles — is not a missing
	// port. The guard refuses only the null port, so a configuration that
	// computes its port stays valid.
	for _, serverType := range []string{"Ecs", "Ip"} {
		t.Run(serverType, func(t *testing.T) {
			serverId := "i-unit"
			if serverType == "Ip" {
				serverId = "172.16.0.2"
			}
			script := &serverGroupAttachmentTestServer{}
			script.answer = func(action string) (int, string, bool) {
				t.Errorf("unexpected RPC action %q: config validation never talks to the API", action)
				return http.StatusOK, "{}", false
			}
			r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
			config := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
				"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
				"server_id":       tftypes.NewValue(tftypes.String, serverId),
				"server_type":     tftypes.NewValue(tftypes.String, serverType),
				"port":            tftypes.NewValue(tftypes.Number, tftypes.UnknownValue),
			})
			validator, ok := r.(fwresource.ResourceWithValidateConfig)
			if !ok {
				t.Fatalf("%T does not implement resource.ResourceWithValidateConfig", r)
			}
			validateResp := fwresource.ValidateConfigResponse{}
			validator.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{
				Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
			}, &validateResp)
			if count := serverGroupAttachmentUnitErrorCount(validateResp.Diagnostics); count != 0 {
				t.Fatalf("ValidateConfig error diagnostics = %d, want none: an unknown port is a dynamic expression, not a missing argument: %s", count, serverGroupAttachmentUnitDiagnosticsText(validateResp.Diagnostics))
			}
			if actions := script.actionList(); len(actions) != 0 {
				t.Fatalf("RPC actions = %v, want none: config validation never talks to the API", actions)
			}
		})
	}
}

// lintignore: R001
func TestUnitServerGroupAttachmentModifyPlanRejectsMissingPortOnResolvedNonFc(t *testing.T) {
	// server_type references another resource's computed attribute, so the
	// configuration carries it unknown and ValidateConfig cannot see it; only
	// the plan resolves it to Ip. The configuration leaves the port out: the
	// plan still carries the state's port over, but the carry-over is not the
	// configuration's answer — the guard reads the port from the
	// configuration, so the missing argument fails inside terraform plan,
	// before any write request can leave, instead of the apply failing after
	// the change already detached the old binding. The answer refuses to
	// serve any action, so an unexpected Delete or Update call fails the test
	// instead of passing.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		t.Errorf("unexpected RPC action %q: the missing-port guard must reject the change inside terraform plan", action)
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	config := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"server_type":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})
	plan := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"server_type":     tftypes.NewValue(tftypes.String, "Ip"),
		// The state carry-over of the port: known in the plan although the
		// configuration does not spell it out.
		"server_ip": tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"port":      tftypes.NewValue(tftypes.Number, 80),
	})
	state := tfsdk.State{
		Schema: resourceSchema,
		Raw: serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
			"id":              tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitId),
			"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
			"server_id":       tftypes.NewValue(tftypes.String, "172.16.0.2"),
			"server_type":     tftypes.NewValue(tftypes.String, "Ip"),
			"server_ip":       tftypes.NewValue(tftypes.String, "172.16.0.2"),
			"port":            tftypes.NewValue(tftypes.Number, 80),
			"status":          tftypes.NewValue(tftypes.String, "Available"),
		}),
	}
	planner, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	modifyResp := fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}}
	planner.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		State:  state,
	}, &modifyResp)
	if !modifyResp.Diagnostics.HasError() {
		t.Fatal("ModifyPlan succeeded although the resolved Ip plan's configuration leaves the port out")
	}
	if count := serverGroupAttachmentUnitErrorCount(modifyResp.Diagnostics); count != 1 {
		t.Fatalf("ModifyPlan error diagnostics = %d, want exactly the missing-port error: %s", count, serverGroupAttachmentUnitDiagnosticsText(modifyResp.Diagnostics))
	}
	if want := "port is required when server_type is Ip"; !strings.Contains(serverGroupAttachmentUnitDiagnosticsText(modifyResp.Diagnostics), want) {
		t.Fatalf("ModifyPlan diagnostics do not report %q: %s", want, serverGroupAttachmentUnitDiagnosticsText(modifyResp.Diagnostics))
	}
	if actions := script.actionList(); len(actions) != 0 {
		t.Fatalf("RPC actions = %v, want none: the change must be rejected inside the plan, before any Delete or Update request", actions)
	}
}

// lintignore: R001
func TestUnitServerGroupAttachmentModifyPlanAcceptsUnknownPortOnResolvedNonFc(t *testing.T) {
	// The counterpart of the missing-port refusal: the configuration spells
	// the port out as a dynamic expression — unknown until the apply settles
	// it — while the referenced server_type resolves to Ecs. Only the null
	// port proves the argument missing, so the plan-time guard must not
	// refuse this shape.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		t.Errorf("unexpected RPC action %q: the plan-time guard never talks to the API", action)
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	config := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, "i-unit"),
		"server_type":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"port":            tftypes.NewValue(tftypes.Number, tftypes.UnknownValue),
	})
	plan := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, "i-unit"),
		"server_type":     tftypes.NewValue(tftypes.String, "Ecs"),
		"port":            tftypes.NewValue(tftypes.Number, tftypes.UnknownValue),
	})
	planner, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	modifyResp := fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}}
	planner.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		State:  tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)},
	}, &modifyResp)
	if count := serverGroupAttachmentUnitErrorCount(modifyResp.Diagnostics); count != 0 {
		t.Fatalf("ModifyPlan error diagnostics = %d, want none: an unknown port is a dynamic expression, not a missing argument: %s", count, serverGroupAttachmentUnitDiagnosticsText(modifyResp.Diagnostics))
	}
	if actions := script.actionList(); len(actions) != 0 {
		t.Fatalf("RPC actions = %v, want none: the plan-time guard never talks to the API", actions)
	}
}

// lintignore: R001
func TestUnitServerGroupAttachmentValidateConfigRejectsFcToIpReplacementWithoutPort(t *testing.T) {
	// The reported failure mode: an existing Fc binding — attached by its ARN,
	// without a port — is replaced by an Ip one. The identity change
	// (server_id, server_type) schedules a detach of the live Fc backend
	// followed by the re-add, and the new configuration leaves the port out.
	// The create-side check would refuse the re-add only after the Fc backend
	// is already detached; the validate-time guard fails the replacement
	// inside terraform plan instead, before the detach request can leave. The
	// answer refuses to serve any action, so an unexpected Delete call fails
	// the test instead of passing.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		t.Errorf("unexpected RPC action %q: the Fc-to-Ip replacement without a port must be rejected inside terraform plan", action)
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	config := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"server_type":     tftypes.NewValue(tftypes.String, "Ip"),
	})
	validator, ok := r.(fwresource.ResourceWithValidateConfig)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithValidateConfig", r)
	}
	validateResp := fwresource.ValidateConfigResponse{}
	validator.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, &validateResp)
	if !validateResp.Diagnostics.HasError() {
		t.Fatal("ValidateConfig succeeded although the Fc-to-Ip replacement leaves the port out")
	}
	if count := serverGroupAttachmentUnitErrorCount(validateResp.Diagnostics); count != 1 {
		t.Fatalf("ValidateConfig error diagnostics = %d, want exactly the missing-port error: %s", count, serverGroupAttachmentUnitDiagnosticsText(validateResp.Diagnostics))
	}
	if want := "port is required when server_type is Ip"; !strings.Contains(serverGroupAttachmentUnitDiagnosticsText(validateResp.Diagnostics), want) {
		t.Fatalf("ValidateConfig diagnostics do not report %q: %s", want, serverGroupAttachmentUnitDiagnosticsText(validateResp.Diagnostics))
	}
	if actions := script.actionList(); len(actions) != 0 {
		t.Fatalf("RPC actions = %v, want none: the replacement must be rejected inside the plan, before the Fc backend is detached", actions)
	}
}

// lintignore: R001
func TestUnitServerGroupAttachmentIdRoundTripWithPunctuatedServerIds(t *testing.T) {
	// The composite ID embeds a server ID that may itself contain underscores:
	// a Function Compute ARN, a server ID that ends in an underscore and an
	// Ecs ID with an empty server IP part. Each form must parse back to the
	// server ID it was built from and still match its entry, which a plain
	// split on every underscore would mis-cut.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		if action == "ListServerGroupServers" {
			return http.StatusOK, serverGroupAttachmentUnitPunctuatedListPage, false
		}
		return http.StatusOK, "{}", false
	}
	endpoint := startServerGroupAttachmentServer(t, script)
	service := alb.NewAlbServiceV2(newServerGroupAttachmentUnitClient(t, endpoint))
	roundTrips := []struct {
		id       string
		wantUuid string
	}{
		{serverGroupAttachmentUnitFcId, serverGroupAttachmentUnitFcArn},
		{serverGroupAttachmentUnitTrailingUnderscoreId, "my_func_"},
		{serverGroupAttachmentUnitEmptyServerIpId, "i-abc"},
	}
	for _, roundTrip := range roundTrips {
		entry, err := service.DescribeAlbServerGroupAttachment(roundTrip.id)
		if err != nil {
			t.Fatalf("describing %q: %s", roundTrip.id, err)
		}
		if got := fmt.Sprint(entry["ServerId"]); got != roundTrip.wantUuid {
			t.Fatalf("ID %q resolved to ServerId %q, want %q: the parser must anchor on the trailing parts, not split on every underscore", roundTrip.id, got, roundTrip.wantUuid)
		}
	}
}

// lintignore: R001
func TestUnitServerGroupAttachmentCreateRemoteIpEnabledTrue(t *testing.T) {
	// remote_ip_enabled true is sent on the add and read back from the entry.
	// The weight stays unset, so the add form carries no Weight and the state
	// reports the API default the group settles on. The waiter waits its 5s
	// delay before the first poll, which the create timeout (5m) covers.
	script := &serverGroupAttachmentTestServer{}
	lookups := 0
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			lookups++
			if lookups == 1 {
				return http.StatusOK, serverGroupAttachmentUnitListEmpty, false
			}
			return http.StatusOK, serverGroupAttachmentUnitListEntryRemoteIpTrue, false
		case "AddServersToServerGroup":
			return http.StatusOK, `{"RequestId":"r-add"}`, false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	plan := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id":   tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":         tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"server_type":       tftypes.NewValue(tftypes.String, "Ip"),
		"port":              tftypes.NewValue(tftypes.Number, 80),
		"remote_ip_enabled": tftypes.NewValue(tftypes.Bool, true),
	})
	resp := serverGroupAttachmentUnitCreatePlan(t, r, resourceSchema, objectType, plan)
	if resp.Diagnostics.HasError() {
		t.Fatalf("creating the attachment with remote IP preservation: %v", resp.Diagnostics)
	}
	id, ok := serverGroupAttachmentUnitStateId(t, resp.State.Raw)
	if !ok || id != serverGroupAttachmentUnitId {
		t.Fatalf("Create state id = %q (present %t), want %q", id, ok, serverGroupAttachmentUnitId)
	}
	adds := script.addFormsSnapshot()
	if len(adds) != 1 {
		t.Fatalf("AddServersToServerGroup calls = %d, want 1", len(adds))
	}
	addForm := adds[0]
	if addForm["Servers.1.RemoteIpEnabled"] != "true" {
		t.Fatalf("add Servers.1.RemoteIpEnabled = %q, want true", addForm["Servers.1.RemoteIpEnabled"])
	}
	// The configuration leaves the weight out, so the add must not send one.
	if addForm["Servers.1.Weight"] != "" {
		t.Fatalf("add Servers.1.Weight = %q, want it absent: an unset weight is not sent", addForm["Servers.1.Weight"])
	}
	if addForm["Servers.1.ServerId"] != "172.16.0.2" || addForm["Servers.1.Port"] != "80" || addForm["Servers.1.ServerIp"] != "172.16.0.2" {
		t.Fatalf("add Servers entry = ServerId %q Port %q ServerIp %q, want the unit backend 172.16.0.2:80 with the Ip default",
			addForm["Servers.1.ServerId"], addForm["Servers.1.Port"], addForm["Servers.1.ServerIp"])
	}
	requireServerGroupAttachmentAddTokens(t, script, 1)
	if !serverGroupAttachmentUnitStateBool(t, resp.State.Raw, "remote_ip_enabled") {
		t.Fatal("state remote_ip_enabled = false, want true: the entry reports the enabled preservation")
	}
	if got := serverGroupAttachmentUnitStateNumber(t, resp.State.Raw, "weight"); got != 100 {
		t.Fatalf("state weight = %d, want the API default 100 the group settled on", got)
	}
	requireServerGroupAttachmentActions(t, script, "ListServerGroupServers", "AddServersToServerGroup", "ListServerGroupServers")
}

// lintignore: R001
func TestUnitServerGroupAttachmentUpdateKeepsOmittedWeightAndDescription(t *testing.T) {
	// Removing weight and description from the configuration unloads them as
	// Optional+Computed arguments, and without UseStateForUnknown the
	// framework plans unconfigured Computed attributes as unknown on update —
	// never as a copy of the prior state. The update therefore leaves both
	// attributes out of the request (the unknown guards skip them), and the
	// read-back entry settles the state on the values the server group still
	// reports, which is how the removal keeps them. The waiter waits its 5s
	// delay before the first poll, which the update timeout (5m) covers.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			return http.StatusOK, serverGroupAttachmentUnitListEntryKept, false
		case "UpdateServerGroupServersAttribute":
			return http.StatusOK, `{"RequestId":"r-update"}`, false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	current := map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitId),
		"server_group_id":   tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":         tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"server_ip":         tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"server_type":       tftypes.NewValue(tftypes.String, "Ip"),
		"port":              tftypes.NewValue(tftypes.Number, 80),
		"weight":            tftypes.NewValue(tftypes.Number, 70),
		"description":       tftypes.NewValue(tftypes.String, "kept-desc"),
		"remote_ip_enabled": tftypes.NewValue(tftypes.Bool, false),
		"status":            tftypes.NewValue(tftypes.String, "Available"),
	}
	stateValue := serverGroupAttachmentUnitObject(objectType, current)
	// The removal plan carries the two unloaded arguments as unknown, the way
	// Terraform core plans an unconfigured Computed attribute without
	// UseStateForUnknown; every configured argument stays known.
	planAttributes := make(map[string]tftypes.Value, len(current))
	for name, value := range current {
		planAttributes[name] = value
	}
	planAttributes["weight"] = tftypes.NewValue(tftypes.Number, tftypes.UnknownValue)
	planAttributes["description"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	plan := serverGroupAttachmentUnitObject(objectType, planAttributes)
	updateResp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("updating the attachment with omitted weight and description: %v", updateResp.Diagnostics)
	}
	updates := script.updateFormsSnapshot()
	if len(updates) != 1 {
		t.Fatalf("UpdateServerGroupServersAttribute calls = %d, want 1", len(updates))
	}
	updateForm := updates[0]
	if updateForm["ClientToken"] == "" {
		t.Fatal("UpdateServerGroupServersAttribute was sent without a ClientToken")
	}
	// The identity entry is still sent in full: only weight and description
	// left the configuration.
	if updateForm["Servers.1.ServerId"] != "172.16.0.2" || updateForm["Servers.1.Port"] != "80" || updateForm["Servers.1.ServerIp"] != "172.16.0.2" {
		t.Fatalf("update Servers entry = ServerId %q Port %q ServerIp %q, want the unit backend 172.16.0.2:80",
			updateForm["Servers.1.ServerId"], updateForm["Servers.1.Port"], updateForm["Servers.1.ServerIp"])
	}
	// An unknown planned weight must not be sent: the removal keeps the
	// current value by leaving it alone instead of writing a zero over it.
	if _, ok := updateForm["Servers.1.Weight"]; ok {
		t.Fatalf("update carried Servers.1.Weight = %q: a weight removed from the configuration is not sent", updateForm["Servers.1.Weight"])
	}
	// An unknown planned description must not be sent either: the API rejects
	// empty values, so an unknown plan must not degrade into one.
	if _, ok := updateForm["Servers.1.Description"]; ok {
		t.Fatalf("update carried Servers.1.Description = %q: a description removed from the configuration is not sent", updateForm["Servers.1.Description"])
	}
	if updateForm["Servers.2.ServerId"] != "" {
		t.Fatalf("update carried a second server entry: Servers.2.ServerId = %q", updateForm["Servers.2.ServerId"])
	}
	if id, ok := serverGroupAttachmentUnitStateId(t, updateResp.State.Raw); !ok || id != serverGroupAttachmentUnitId {
		t.Fatalf("Update state id = %q (present %t), want %q: an in-place attribute update keeps the identity", id, ok, serverGroupAttachmentUnitId)
	}
	// The state settles on the read-back entry, which is what keeps the
	// current values of the removed arguments.
	if got := serverGroupAttachmentUnitStateString(t, updateResp.State.Raw, "description"); got != "kept-desc" {
		t.Fatalf("state description = %q, want kept-desc: the removed description keeps the current value through the read-back", got)
	}
	if got := serverGroupAttachmentUnitStateNumber(t, updateResp.State.Raw, "weight"); got != 70 {
		t.Fatalf("state weight = %d, want 70: the removed weight keeps the current value through the read-back", got)
	}
	if got := serverGroupAttachmentUnitStateString(t, updateResp.State.Raw, "status"); got != "Available" {
		t.Fatalf("state status = %q, want %q", got, "Available")
	}
	requireServerGroupAttachmentActions(t, script, "UpdateServerGroupServersAttribute", "ListServerGroupServers")
}

// lintignore: R001
func TestUnitServerGroupAttachmentUpdateSendsUnchangedWeightAndDescription(t *testing.T) {
	// The counterpart of the removal case: an update whose plan carries known
	// weight and description — the configuration holds both values, unchanged
	// from the state — sends them. The plan and the state are therefore built
	// from the same values, exactly the way core hands them to the provider.
	// The waiter waits its 5s delay before the first poll, which the update
	// timeout (5m) covers.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			return http.StatusOK, serverGroupAttachmentUnitListEntryKept, false
		case "UpdateServerGroupServersAttribute":
			return http.StatusOK, `{"RequestId":"r-update"}`, false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	attributes := map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitId),
		"server_group_id":   tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":         tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"server_ip":         tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"server_type":       tftypes.NewValue(tftypes.String, "Ip"),
		"port":              tftypes.NewValue(tftypes.Number, 80),
		"weight":            tftypes.NewValue(tftypes.Number, 70),
		"description":       tftypes.NewValue(tftypes.String, "kept-desc"),
		"remote_ip_enabled": tftypes.NewValue(tftypes.Bool, false),
		"status":            tftypes.NewValue(tftypes.String, "Available"),
	}
	plan := serverGroupAttachmentUnitObject(objectType, attributes)
	stateValue := serverGroupAttachmentUnitObject(objectType, attributes)
	updateResp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("updating the attachment with unchanged weight and description: %v", updateResp.Diagnostics)
	}
	updates := script.updateFormsSnapshot()
	if len(updates) != 1 {
		t.Fatalf("UpdateServerGroupServersAttribute calls = %d, want 1", len(updates))
	}
	updateForm := updates[0]
	if updateForm["ClientToken"] == "" {
		t.Fatal("UpdateServerGroupServersAttribute was sent without a ClientToken")
	}
	// The configured arguments keep their values on the wire.
	if updateForm["Servers.1.ServerId"] != "172.16.0.2" || updateForm["Servers.1.Port"] != "80" || updateForm["Servers.1.ServerIp"] != "172.16.0.2" {
		t.Fatalf("update Servers entry = ServerId %q Port %q ServerIp %q, want the unit backend 172.16.0.2:80",
			updateForm["Servers.1.ServerId"], updateForm["Servers.1.Port"], updateForm["Servers.1.ServerIp"])
	}
	if updateForm["Servers.1.Weight"] != "70" {
		t.Fatalf("update Servers.1.Weight = %q, want 70: a known planned weight is sent", updateForm["Servers.1.Weight"])
	}
	if updateForm["Servers.1.Description"] != "kept-desc" {
		t.Fatalf("update Servers.1.Description = %q, want kept-desc: a known planned description is sent", updateForm["Servers.1.Description"])
	}
	if updateForm["Servers.2.ServerId"] != "" {
		t.Fatalf("update carried a second server entry: Servers.2.ServerId = %q", updateForm["Servers.2.ServerId"])
	}
	if id, ok := serverGroupAttachmentUnitStateId(t, updateResp.State.Raw); !ok || id != serverGroupAttachmentUnitId {
		t.Fatalf("Update state id = %q (present %t), want %q: an in-place attribute update keeps the identity", id, ok, serverGroupAttachmentUnitId)
	}
	if got := serverGroupAttachmentUnitStateString(t, updateResp.State.Raw, "description"); got != "kept-desc" {
		t.Fatalf("state description = %q, want kept-desc: the description is kept, not cleared", got)
	}
	if got := serverGroupAttachmentUnitStateNumber(t, updateResp.State.Raw, "weight"); got != 70 {
		t.Fatalf("state weight = %d, want 70: the weight is kept, not reset", got)
	}
	if got := serverGroupAttachmentUnitStateString(t, updateResp.State.Raw, "status"); got != "Available" {
		t.Fatalf("state status = %q, want %q", got, "Available")
	}
	requireServerGroupAttachmentActions(t, script, "UpdateServerGroupServersAttribute", "ListServerGroupServers")
}

// lintignore: R001
func TestUnitServerGroupAttachmentReplaceDetachesThenReattaches(t *testing.T) {
	// Changing the backend identity reattaches the server: the destroy of the
	// old attachment detaches 172.16.0.2, and the create of the replacement
	// attaches 172.16.0.3. The attribute update API never appears, and the
	// waits settle on their first poll 5s after each write, which the 5m
	// timeouts cover.
	script := &serverGroupAttachmentTestServer{}
	removed, added := false, false
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			switch {
			case added:
				return http.StatusOK, serverGroupAttachmentUnitListEntryReattached, false
			case removed:
				return http.StatusOK, serverGroupAttachmentUnitListEmpty, false
			default:
				return http.StatusOK, serverGroupAttachmentUnitListEntry, false
			}
		case "AddServersToServerGroup":
			added = true
			return http.StatusOK, `{"RequestId":"r-add"}`, false
		case "RemoveServersFromServerGroup":
			removed = true
			return http.StatusOK, `{"RequestId":"r-remove"}`, false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	oldState := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitId),
		"server_group_id":   tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":         tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"server_ip":         tftypes.NewValue(tftypes.String, "172.16.0.2"),
		"server_type":       tftypes.NewValue(tftypes.String, "Ip"),
		"port":              tftypes.NewValue(tftypes.Number, 80),
		"weight":            tftypes.NewValue(tftypes.Number, 10),
		"remote_ip_enabled": tftypes.NewValue(tftypes.Bool, false),
		"status":            tftypes.NewValue(tftypes.String, "Available"),
	})
	deleteResp := fwresource.DeleteResponse{}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: oldState}}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("destroying the replaced attachment: %v", deleteResp.Diagnostics)
	}
	removes := script.removeFormsSnapshot()
	if len(removes) != 1 {
		t.Fatalf("RemoveServersFromServerGroup calls = %d, want 1", len(removes))
	}
	removeForm := removes[0]
	if removeForm["Servers.1.ServerId"] != "172.16.0.2" || removeForm["Servers.1.Port"] != "80" {
		t.Fatalf("remove Servers entry = ServerId %q Port %q, want the old backend 172.16.0.2:80",
			removeForm["Servers.1.ServerId"], removeForm["Servers.1.Port"])
	}

	newPlan := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, "172.16.0.3"),
		"server_type":     tftypes.NewValue(tftypes.String, "Ip"),
		"port":            tftypes.NewValue(tftypes.Number, 80),
		"weight":          tftypes.NewValue(tftypes.Number, 10),
	})
	createResp := serverGroupAttachmentUnitCreatePlan(t, r, resourceSchema, objectType, newPlan)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("creating the replacement attachment: %v", createResp.Diagnostics)
	}
	id, ok := serverGroupAttachmentUnitStateId(t, createResp.State.Raw)
	if !ok || id != serverGroupAttachmentUnitReattachedId {
		t.Fatalf("Create state id = %q (present %t), want %q", id, ok, serverGroupAttachmentUnitReattachedId)
	}
	if got := serverGroupAttachmentUnitStateString(t, createResp.State.Raw, "server_id"); got != "172.16.0.3" {
		t.Fatalf("state server_id = %q, want the reattached 172.16.0.3", got)
	}
	adds := script.addFormsSnapshot()
	if len(adds) != 1 {
		t.Fatalf("AddServersToServerGroup calls = %d, want 1", len(adds))
	}
	addForm := adds[0]
	if addForm["Servers.1.ServerId"] != "172.16.0.3" || addForm["Servers.1.ServerIp"] != "172.16.0.3" || addForm["Servers.1.Port"] != "80" {
		t.Fatalf("add Servers entry = ServerId %q ServerIp %q Port %q, want the new backend 172.16.0.3:80 with the Ip default",
			addForm["Servers.1.ServerId"], addForm["Servers.1.ServerIp"], addForm["Servers.1.Port"])
	}
	requireServerGroupAttachmentAddTokens(t, script, 1)
	// The exact sequence pins the reattach shape: a lookup before the remove,
	// the remove, one poll of the absent wait, a lookup before the add, the
	// add and one poll of the present wait. No attribute update ever runs.
	requireServerGroupAttachmentActions(t, script,
		"ListServerGroupServers", "RemoveServersFromServerGroup", "ListServerGroupServers",
		"ListServerGroupServers", "AddServersToServerGroup", "ListServerGroupServers")
}

// lintignore: R001
func TestUnitServerGroupAttachmentUpdateFcOmitsWeight(t *testing.T) {
	// The Fc update guard: even a plan that carries a weight — a
	// misconfigured Fc backend — must not send it, because Fc backends carry
	// no weight. The waiter waits its 5s delay before the first poll, which
	// the update timeout (5m) covers.
	script := &serverGroupAttachmentTestServer{}
	script.answer = func(action string) (int, string, bool) {
		switch action {
		case "ListServerGroupServers":
			return http.StatusOK, serverGroupAttachmentUnitFcListEntry, false
		case "UpdateServerGroupServersAttribute":
			return http.StatusOK, `{"RequestId":"r-update"}`, false
		}
		return http.StatusOK, "{}", false
	}
	r, resourceSchema, objectType := serverGroupAttachmentUnitResource(t, script)
	stateValue := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcId),
		"server_group_id":   tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":         tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn),
		"server_type":       tftypes.NewValue(tftypes.String, "Fc"),
		"remote_ip_enabled": tftypes.NewValue(tftypes.Bool, false),
		"status":            tftypes.NewValue(tftypes.String, "Available"),
	})
	// The plan pairs the Fc identity with a weight: the update must drop it.
	plan := serverGroupAttachmentUnitObject(objectType, map[string]tftypes.Value{
		"id":              tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcId),
		"server_group_id": tftypes.NewValue(tftypes.String, "sgp-unit"),
		"server_id":       tftypes.NewValue(tftypes.String, serverGroupAttachmentUnitFcArn),
		"server_type":     tftypes.NewValue(tftypes.String, "Fc"),
		"weight":          tftypes.NewValue(tftypes.Number, 100),
	})
	updateResp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("updating the Fc attachment: %v", updateResp.Diagnostics)
	}
	updates := script.updateFormsSnapshot()
	if len(updates) != 1 {
		t.Fatalf("UpdateServerGroupServersAttribute calls = %d, want 1", len(updates))
	}
	updateForm := updates[0]
	if updateForm["Servers.1.ServerId"] != serverGroupAttachmentUnitFcArn {
		t.Fatalf("update Servers.1.ServerId = %q, want the function ARN %q", updateForm["Servers.1.ServerId"], serverGroupAttachmentUnitFcArn)
	}
	if updateForm["Servers.1.ServerType"] != "Fc" {
		t.Fatalf("update Servers.1.ServerType = %q, want Fc", updateForm["Servers.1.ServerType"])
	}
	for _, key := range []string{"Servers.1.Port", "Servers.1.ServerIp", "Servers.1.Weight", "Servers.1.Description"} {
		if updateForm[key] != "" {
			t.Fatalf("update form carries %s = %q for an Fc backend, want it absent", key, updateForm[key])
		}
	}
	var stateValues map[string]tftypes.Value
	if err := updateResp.State.Raw.As(&stateValues); err != nil {
		t.Fatalf("decoding state attributes: %s", err)
	}
	if !stateValues["weight"].IsNull() {
		t.Fatalf("state weight = %v, want null: an Fc backend carries no weight", stateValues["weight"])
	}
	if got := serverGroupAttachmentUnitStateString(t, updateResp.State.Raw, "server_id"); got != serverGroupAttachmentUnitFcArn {
		t.Fatalf("state server_id = %q, want the function ARN %q", got, serverGroupAttachmentUnitFcArn)
	}
	requireServerGroupAttachmentActions(t, script, "UpdateServerGroupServersAttribute", "ListServerGroupServers")
}
