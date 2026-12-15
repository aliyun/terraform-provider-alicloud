package vpc_test

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	vpcservice "github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpc"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers("alicloud_route_table_attachment", &resource.Sweeper{
		Name: "alicloud_route_table_attachment",
		F:    testSweepRouteTableAttachment,
	})
}

func testSweepRouteTableAttachment(region string) error {
	if testSweepPreCheckWithRegions(region, false, connectivity.RouteTableNoSupportedRegions) {
		log.Printf("[INFO] Skipping Route Table unsupported region: %s", region)
		return nil
	}
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	var routeTables []vpc.RouterTableListType
	req := vpc.CreateDescribeRouteTableListRequest()
	req.RegionId = client.RegionId
	req.PageSize = requests.NewInteger(helper.PageSizeLarge)
	req.PageNumber = requests.NewInteger(1)
	for {
		raw, err := client.WithVpcClient(func(vpcClient *vpc.Client) (interface{}, error) {
			return vpcClient.DescribeRouteTableList(req)
		})
		if err != nil {
			return fmt.Errorf("Error retrieving RouteTables: %s", err)
		}
		resp, _ := raw.(*vpc.DescribeRouteTableListResponse)
		if resp == nil || len(resp.RouterTableList.RouterTableListType) < 1 {
			break
		}
		routeTables = append(routeTables, resp.RouterTableList.RouterTableListType...)

		if len(resp.RouterTableList.RouterTableListType) < helper.PageSizeLarge {
			break
		}

		page, err := helper.GetNextpageNumber(req.PageNumber)
		if err != nil {
			return err
		}
		req.PageNumber = page
	}

	for _, vtb := range routeTables {
		name := vtb.RouteTableName
		id := vtb.RouteTableId
		for _, vswitch := range vtb.VSwitchIds.VSwitchId {
			skip := true
			if !sweepAll() {
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
						skip = false
						break
					}
				}
				if skip {
					log.Printf("[INFO] Skipping Route Table: %s (%s)", name, id)
					continue
				}
			}
			log.Printf("[INFO] Unassociating Route Table: %s (%s)", name, id)
			req := vpc.CreateUnassociateRouteTableRequest()
			req.RouteTableId = id
			req.VSwitchId = vswitch
			_, err := client.WithVpcClient(func(vpcClient *vpc.Client) (interface{}, error) {
				return vpcClient.UnassociateRouteTable(req)
			})
			if err != nil {
				log.Printf("[ERROR] Failed to unassociate Route Table (%s (%s)): %s", name, id, err)
			}
		}
	}
	return nil
}

func testAccCheckRouteTableAttachmentDestroy(s *terraform.State) error {
	client := testAccProvider.Meta().(*connectivity.AliyunClient)
	vpcService := NewVpcService(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_route_table_attachment" {
			continue
		}
		parts := strings.Split(rs.Primary.ID, COLON_SEPARATED)

		if len(parts) != 2 {
			return fmt.Errorf("invalid resource id")
		}
		_, err := vpcService.DescribeRouteTableAttachment(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("Describe Route Table attachment error %#v", err)
		}
	}
	return nil
}

func TestAccAliCloudVPCRouteTableAttachmentBasic(t *testing.T) {
	var v vpc.RouterTableListType
	resourceId := "alicloud_route_table_attachment.default"
	rand := tfacctest.RandIntRange(1000, 9999)
	ra := acctest.ResourceAttrInit(resourceId, testAccRouteTableAttachmentBasicCheckMap)
	serviceFunc := func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckWithRegions(t, false, connectivity.RouteTableNoSupportedRegions)
		},
		// module name
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      testAccCheckRouteTableAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccRouteTableAttachmentConfigBasic(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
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

func TestAccAliCloudVPCRouteTableAttachmentMulti(t *testing.T) {
	var v vpc.RouterTableListType
	resourceId := "alicloud_route_table_attachment.default.1"
	rand := tfacctest.RandIntRange(1000, 9999)
	ra := acctest.ResourceAttrInit(resourceId, testAccRouteTableAttachmentBasicCheckMap)
	serviceFunc := func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckWithRegions(t, false, connectivity.RouteTableNoSupportedRegions)
		},
		// module name
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      testAccCheckRouteTableAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccRouteTableAttachmentConfigMulti(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
		},
	})
}

func TestAccAliCloudVPCRouteTableAttachmentMulti_bugfix(t *testing.T) {
	var v vpc.RouterTableListType
	resourceId := "alicloud_route_table_attachment.default.1"
	rand := tfacctest.RandIntRange(1000, 9999)
	ra := acctest.ResourceAttrInit(resourceId, testAccRouteTableAttachmentBasicCheckMap)
	serviceFunc := func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckWithRegions(t, false, connectivity.RouteTableNoSupportedRegions)
		},
		// module name
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      testAccCheckRouteTableAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccRouteTableAttachmentConfigMultiBugFix(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
		},
	})
}

func TestAccAliCloudVPCRouteTableAttachmentWithEcsNetworkInterface(t *testing.T) {
	var v vpc.RouterTableListType
	resourceId := "alicloud_route_table_attachment.default"
	rand := tfacctest.RandIntRange(1000, 9999)
	ra := acctest.ResourceAttrInit(resourceId, testAccRouteTableAttachmentBasicCheckMap)
	serviceFunc := func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckWithRegions(t, false, connectivity.RouteTableNoSupportedRegions)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      testAccCheckRouteTableAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				// The attachment and the ENI are created in one apply: the ENI
				// depends on the attachment, so it starts as soon as the
				// attachment reports completion.
				Config: testAccRouteTableAttachmentWithEniConfig(rand, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
					testAccCheckVSwitchAvailable("alicloud_vswitch.default"),
					resource.TestCheckResourceAttrSet("alicloud_ecs_network_interface.default", "id"),
					resource.TestCheckResourceAttrPair("alicloud_ecs_network_interface.default", "vswitch_id", "alicloud_vswitch.default", "id"),
					resource.TestCheckResourceAttr("alicloud_ecs_network_interface.default", "security_group_ids.#", "1"),
					resource.TestCheckResourceAttr("alicloud_ecs_network_interface.default", "source_dest_check", "true"),
				),
			},
			{
				ResourceName:      "alicloud_route_table_attachment.default",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "alicloud_ecs_network_interface.default",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Unbind only: the vSwitch stays, so the Delete wait for the
				// vSwitch to return to Available is exercised and asserted.
				Config: testAccRouteTableAttachmentWithEniConfig(rand, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVSwitchAvailable("alicloud_vswitch.default"),
					resource.TestCheckResourceAttrSet("alicloud_ecs_network_interface.default", "id"),
				),
			},
		},
	})
}

func testAccCheckVSwitchAvailable(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("not found: %s", resourceName)
		}
		client := testAccProvider.Meta().(*connectivity.AliyunClient)
		v, err := NewVpcService(client).DescribeVSwitch(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("describe vSwitch %s: %s", rs.Primary.ID, err)
		}
		if v.Status != "Available" {
			return fmt.Errorf("vSwitch %s is %s after the route table attachment completed, expected Available", rs.Primary.ID, v.Status)
		}
		return nil
	}
}

func testAccRouteTableAttachmentConfigBasic(rand int) string {
	return fmt.Sprintf(
		`
variable "name" {
	default = "tf-testAccRouteTableAttachment%d"
}
resource "alicloud_vpc" "default" {
	cidr_block = "172.16.0.0/12"
	vpc_name = "${var.name}"
}
 data "alicloud_zones" "default" {
	available_resource_creation= "VSwitch"
}
 resource "alicloud_vswitch" "default" {
	vpc_id = "${alicloud_vpc.default.id}"
	cidr_block = "172.16.0.0/21"
	availability_zone = "${data.alicloud_zones.default.zones.0.id}"
	vswitch_name = "${var.name}"
}

resource "alicloud_route_table" "default" {
	vpc_id = "${alicloud_vpc.default.id}"
    route_table_name = "${var.name}"
    description = "${var.name}_description"
}

resource "alicloud_route_table_attachment" "default" {
	vswitch_id = "${alicloud_vswitch.default.id}"
	route_table_id = "${alicloud_route_table.default.id}"
}
`, rand)
}

func testAccRouteTableAttachmentWithEniConfig(rand int, withAttachment bool) string {
	attachment := ""
	dependsOn := ""
	if withAttachment {
		attachment = `
resource "alicloud_route_table" "default" {
	vpc_id = "${alicloud_vpc.default.id}"
	route_table_name = "${var.name}"
	description = "${var.name}_description"
}
resource "alicloud_route_table_attachment" "default" {
	vswitch_id = "${alicloud_vswitch.default.id}"
	route_table_id = "${alicloud_route_table.default.id}"
}
`
		dependsOn = "	depends_on = [alicloud_route_table_attachment.default]\n"
	}
	eni := fmt.Sprintf(`
resource "alicloud_security_group" "default" {
	vpc_id = "${alicloud_vpc.default.id}"
	security_group_name = "${var.name}"
}

resource "alicloud_ecs_network_interface" "default" {
	network_interface_name = "${var.name}"
	vswitch_id = "${alicloud_vswitch.default.id}"
	security_group_ids = ["${alicloud_security_group.default.id}"]
	source_dest_check = true
%s}
`, dependsOn)
	return fmt.Sprintf(
		`
variable "name" {
	default = "tf-testAccRouteTableAttachmentEni%d"
}
resource "alicloud_vpc" "default" {
	cidr_block = "172.16.0.0/12"
	vpc_name = "${var.name}"
}
data "alicloud_zones" "default" {
	available_resource_creation = "VSwitch"
}
resource "alicloud_vswitch" "default" {
	vpc_id = "${alicloud_vpc.default.id}"
	cidr_block = "172.16.0.0/21"
	availability_zone = "${data.alicloud_zones.default.zones.0.id}"
	vswitch_name = "${var.name}"
}
%s%s`, rand, attachment, eni)
}

func testAccRouteTableAttachmentConfigMulti(rand int) string {
	return fmt.Sprintf(
		`
variable "name" {
	default = "tf-testAccRouteTableAttachment%d"
}

variable "number" {
	default = "2"
}

resource "alicloud_vpc" "default" {
	cidr_block = "172.16.0.0/12"
	vpc_name = "${var.name}"
}
 data "alicloud_zones" "default" {
	available_resource_creation= "VSwitch"
}

resource "alicloud_vswitch" "default" {
  count = "${var.number}"
  vpc_id = "${ alicloud_vpc.default.id }"
  cidr_block = "172.16.${count.index}.0/24"
  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
  vswitch_name = "${var.name}"
}

resource "alicloud_route_table" "default" {
	count = "${var.number}"
	vpc_id = "${alicloud_vpc.default.id}"
    route_table_name = "${var.name}"
    description = "${var.name}_description"
}

resource "alicloud_route_table_attachment" "default" {
    count = "${var.number}"
	vswitch_id = "${element(alicloud_vswitch.default.*.id,count.index)}"
	route_table_id = "${element(alicloud_route_table.default.*.id,count.index)}"
}
`, rand)
}

func testAccRouteTableAttachmentConfigMultiBugFix(rand int) string {
	return fmt.Sprintf(
		`
variable "name" {
	default = "tf-testAccRouteTableAttachment%d"
}

variable "number" {
	default = "2"
}

resource "alicloud_vpc" "default" {
	cidr_block = "172.16.0.0/12"
	vpc_name = "${var.name}"
}
 data "alicloud_zones" "default" {
	available_resource_creation= "VSwitch"
}

resource "alicloud_vswitch" "default" {
  count = "${var.number}"
  vpc_id = "${ alicloud_vpc.default.id }"
  cidr_block = "172.16.${count.index}.0/24"
  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
  vswitch_name = "${var.name}"
}

resource "alicloud_route_table" "default" {
	vpc_id = "${alicloud_vpc.default.id}"
    route_table_name = "${var.name}"
    description = "${var.name}_description"
}

resource "alicloud_route_table_attachment" "default" {
    count = "${var.number}"
	vswitch_id = "${element(alicloud_vswitch.default.*.id,count.index)}"
	route_table_id = "${alicloud_route_table.default.id}"
}
`, rand)
}

var testAccRouteTableAttachmentBasicCheckMap = map[string]string{
	"vswitch_id":     acctest.CHECKSET,
	"route_table_id": acctest.CHECKSET,
}

// newRouteTableAttachmentMockClient points the Vpc product at an isolated HTTP
// server so Delete can be exercised through the public resource entry.
func newRouteTableAttachmentMockClient(t *testing.T, handler http.HandlerFunc) *connectivity.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	config := &connectivity.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := connectivity.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("vpc", endpoint)
	return client
}

func routeTableAttachmentDeleteState(t *testing.T) *schema.ResourceData {
	t.Helper()
	res := vpcservice.ResourceAliCloudVpcRouteTableAttachment()
	timeout := 30 * time.Second
	res.Timeouts.Delete = &timeout
	return res.Data(&sdkterraform.InstanceState{
		ID: "vtb-test:vsw-test",
		Attributes: map[string]string{
			"route_table_id": "vtb-test",
			"vswitch_id":     "vsw-test",
		},
	})
}

// TestUnitAliCloudVPCRouteTableAttachmentDeleteVSwitchGoneDuringWait locks the
// Delete completion contract for a vSwitch deleted between Available wait
// refreshes: the official 400 InvalidVSwitchId.NotFound raised by a subsequent
// refresh must count as an idempotent completion, because the route table
// attachment is already gone.
func TestUnitAliCloudVPCRouteTableAttachmentDeleteVSwitchGoneDuringWait(t *testing.T) {
	describeCalls := 0
	client := newRouteTableAttachmentMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeVSwitchAttributes":
			describeCalls++
			if describeCalls == 1 {
				_, _ = w.Write([]byte(`{"VSwitchId":"vsw-test","Status":"Pending"}`))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidVSwitchId.NotFound","Message":"The specified VSwitch does not exist."}`))
		case "DescribeRouteTableList":
			_, _ = w.Write([]byte(`{"RouterTableList":{"RouterTableListType":[{"RouteTableId":"vtb-test","VSwitchIds":{"VSwitchId":[]},"Status":"Available"}]}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	})

	d := routeTableAttachmentDeleteState(t)
	if err := vpcservice.ResourceAliCloudVpcRouteTableAttachment().Delete(d, client); err != nil {
		t.Fatalf("Delete must treat a vSwitch deleted during the wait as an idempotent completion, got: %s", err)
	}
	if describeCalls < 2 {
		t.Fatalf("expected the first and subsequent wait refreshes to call DescribeVSwitchAttributes, got %d", describeCalls)
	}
}

// TestUnitAliCloudVPCRouteTableAttachmentDeleteVSwitchAlreadyGone locks the
// case where the vSwitch is already gone when Delete starts and the API
// reports it with the documented 400 error code.
func TestUnitAliCloudVPCRouteTableAttachmentDeleteVSwitchAlreadyGone(t *testing.T) {
	describeCalls := 0
	client := newRouteTableAttachmentMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeVSwitchAttributes":
			describeCalls++
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidVSwitchId.NotFound","Message":"The specified VSwitch does not exist."}`))
		case "DescribeRouteTableList":
			_, _ = w.Write([]byte(`{"RouterTableList":{"RouterTableListType":[{"RouteTableId":"vtb-test","VSwitchIds":{"VSwitchId":[]},"Status":"Available"}]}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	})

	d := routeTableAttachmentDeleteState(t)
	if err := vpcservice.ResourceAliCloudVpcRouteTableAttachment().Delete(d, client); err != nil {
		t.Fatalf("Delete must complete when the vSwitch is already gone, got: %s", err)
	}
	assert.Equal(t, 1, describeCalls)
}

// TestUnitAliCloudVPCRouteTableAttachmentDeleteVSwitchGone404 locks the other
// absence form: an HTTP 404 response must complete the delete wait instead of
// polling until the timeout.
func TestUnitAliCloudVPCRouteTableAttachmentDeleteVSwitchGone404(t *testing.T) {
	describeCalls := 0
	client := newRouteTableAttachmentMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeVSwitchAttributes":
			describeCalls++
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"Code":"InvalidVSwitchId.NotFound","Message":"The specified VSwitch does not exist."}`))
		case "DescribeRouteTableList":
			_, _ = w.Write([]byte(`{"RouterTableList":{"RouterTableListType":[{"RouteTableId":"vtb-test","VSwitchIds":{"VSwitchId":[]},"Status":"Available"}]}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	})

	d := routeTableAttachmentDeleteState(t)
	if err := vpcservice.ResourceAliCloudVpcRouteTableAttachment().Delete(d, client); err != nil {
		t.Fatalf("Delete must complete when DescribeVSwitchAttributes returns 404, got: %s", err)
	}
	assert.Equal(t, 1, describeCalls)
}

// TestUnitAliCloudVPCRouteTableAttachmentDeleteVSwitchGoneWithoutId locks the
// third absence form: a successful response without a VSwitchId, which the
// resource-local absence helper maps to NotFound. This missing-key path is
// distinct from the service layer's empty-string handling.
func TestUnitAliCloudVPCRouteTableAttachmentDeleteVSwitchGoneWithoutId(t *testing.T) {
	describeCalls := 0
	client := newRouteTableAttachmentMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeVSwitchAttributes":
			describeCalls++
			_, _ = w.Write([]byte(`{}`))
		case "DescribeRouteTableList":
			_, _ = w.Write([]byte(`{"RouterTableList":{"RouterTableListType":[{"RouteTableId":"vtb-test","VSwitchIds":{"VSwitchId":[]},"Status":"Available"}]}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	})

	d := routeTableAttachmentDeleteState(t)
	if err := vpcservice.ResourceAliCloudVpcRouteTableAttachment().Delete(d, client); err != nil {
		t.Fatalf("Delete must complete when the vSwitch response has no VSwitchId, got: %s", err)
	}
	assert.Equal(t, 1, describeCalls)
}

// TestUnitAliCloudVPCRouteTableAttachmentDeleteVSwitchWaitUnexpectedError locks
// the other side of the error exit: a non-not-found vSwitch error during the
// wait must still fail Delete instead of being swallowed.
func TestUnitAliCloudVPCRouteTableAttachmentDeleteVSwitchWaitUnexpectedError(t *testing.T) {
	describeCalls := 0
	client := newRouteTableAttachmentMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeVSwitchAttributes":
			describeCalls++
			if describeCalls == 1 {
				_, _ = w.Write([]byte(`{"VSwitchId":"vsw-test","Status":"Pending"}`))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"Forbidden.RiskControl","Message":"The operation is forbidden."}`))
		case "DescribeRouteTableList":
			_, _ = w.Write([]byte(`{"RouterTableList":{"RouterTableListType":[{"RouteTableId":"vtb-test","VSwitchIds":{"VSwitchId":[]},"Status":"Available"}]}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	})

	d := routeTableAttachmentDeleteState(t)
	err := vpcservice.ResourceAliCloudVpcRouteTableAttachment().Delete(d, client)
	if err == nil {
		t.Fatal("Delete must propagate a non-not-found vSwitch error")
	}
	if !errs.IsExpectedErrors(err, []string{"Forbidden.RiskControl"}) {
		t.Fatalf("Delete must keep the original non-not-found error, got: %s", err)
	}
}

func routeTableAttachmentCreateState(t *testing.T) *schema.ResourceData {
	t.Helper()
	res := vpcservice.ResourceAliCloudVpcRouteTableAttachment()
	timeout := 30 * time.Second
	res.Timeouts.Create = &timeout
	d := res.Data(&sdkterraform.InstanceState{})
	d.MarkNewResource()
	if err := d.Set("route_table_id", "vtb-test"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("vswitch_id", "vsw-test"); err != nil {
		t.Fatal(err)
	}
	return d
}

// TestUnitAliCloudVPCRouteTableAttachmentCreateVSwitchGone404 locks the Create
// contract when the vSwitch disappears while Create waits for it: the wait
// must end promptly with an error instead of polling until the Create timeout.
func TestUnitAliCloudVPCRouteTableAttachmentCreateVSwitchGone404(t *testing.T) {
	client := newRouteTableAttachmentMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeVSwitchAttributes":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"Code":"InvalidVSwitchId.NotFound","Message":"The specified VSwitch does not exist."}`))
		case "DescribeRouteTableList":
			_, _ = w.Write([]byte(`{"RouterTableList":{"RouterTableListType":[{"RouteTableId":"vtb-test","VSwitchIds":{"VSwitchId":["vsw-test"]},"Status":"Available"}]}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	})

	start := time.Now()
	err := vpcservice.ResourceAliCloudVpcRouteTableAttachment().Create(routeTableAttachmentCreateState(t), client)
	if err == nil {
		t.Fatal("Create must fail when the vSwitch disappears")
	}
	if elapsed := time.Since(start); elapsed > 25*time.Second {
		t.Fatalf("Create must fail fast on a missing vSwitch, took %s", elapsed)
	}
}

// TestUnitAliCloudVPCRouteTableAttachmentCreateVSwitchGoneWithoutId locks the
// Create contract when DescribeVSwitchAttributes answers without a VSwitchId.
func TestUnitAliCloudVPCRouteTableAttachmentCreateVSwitchGoneWithoutId(t *testing.T) {
	client := newRouteTableAttachmentMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeVSwitchAttributes":
			_, _ = w.Write([]byte(`{}`))
		case "DescribeRouteTableList":
			_, _ = w.Write([]byte(`{"RouterTableList":{"RouterTableListType":[{"RouteTableId":"vtb-test","VSwitchIds":{"VSwitchId":["vsw-test"]},"Status":"Available"}]}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	})

	start := time.Now()
	err := vpcservice.ResourceAliCloudVpcRouteTableAttachment().Create(routeTableAttachmentCreateState(t), client)
	if err == nil {
		t.Fatal("Create must fail when the vSwitch response has no VSwitchId")
	}
	if elapsed := time.Since(start); elapsed > 25*time.Second {
		t.Fatalf("Create must fail fast on a missing vSwitch, took %s", elapsed)
	}
}
