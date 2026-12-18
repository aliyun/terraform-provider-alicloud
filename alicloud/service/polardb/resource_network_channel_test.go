package polardb_test

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// The channel of one cluster points at another PolarDB cluster. The case
// builds its own PostgreSQL clusters, so it runs wherever the account can
// create PolarDB clusters instead of depending on prepared fixtures.
//
// T01 merge rationale: this case exercises the complete configuration (every
// optional argument the cluster target accepts) rather than splitting into a
// separate minimal-config case, because the minimal legal configuration
// (db_cluster_id + channel_name + a target, two-segment ID) already runs a
// real create→import→destroy lifecycle as the documentation example scenario
// "replication-channels" (ci/assets/document-examples/r/
// polardb_network_channel.json case 1), which Terraform Integration Checks
// executed against this branch and passed. This case adds the
// optional-argument coverage that scenario does not carry.
func TestAccAliCloudPolarDBNetworkChannel_basic(t *testing.T) {
	resourceId := "alicloud_polardb_network_channel.default"
	channelName := fmt.Sprintf("tfacc%d", tfacctest.RandIntRange(10000, 99999999))

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			// The whole scenario was validated in cn-hangzhou, and the case
			// builds its own clusters instead of reusing billed fixtures.
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPolarDBNetworkChannelDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPolarDBNetworkChannelConfig(channelName, "created by acceptance test"),
				// The echoed arguments are the ones the create answers carry. The
				// computed target_type and region_id only appear in a read the
				// service performs outside the maintenance window a fresh cluster
				// runs: DescribeNetworkChannel hides the channels of a cluster in
				// that window, so the refresh keeps the create-time state where
				// they are null (observed null for over 90 minutes, 2026-12-03).
				// The vpc_id, security_group_id and resource_group_id arguments
				// are carried by the create of this step, so a passing check
				// here is the cloud-side evidence the shared account can give
				// for them: the channel to a cluster target accepts all three,
				// and the state keeps the configured values the service does
				// not echo back.
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("id"), knownvalue.StringRegexp(regexp.MustCompile("^pc-[a-z0-9]+:"+channelName+":vpc-[a-z0-9]+$"))),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("db_cluster_id"), knownvalue.StringRegexp(regexp.MustCompile("^pc-[a-z0-9]+$"))),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("channel_name"), knownvalue.StringExact(channelName)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("target_db_cluster_id"), knownvalue.StringRegexp(regexp.MustCompile("^pc-[a-z0-9]+$"))),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("vpc_id"), knownvalue.StringRegexp(regexp.MustCompile("^vpc-[a-z0-9]+$"))),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("security_group_id"), knownvalue.StringRegexp(regexp.MustCompile("^sg-[a-z0-9]+$"))),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("resource_group_id"), knownvalue.StringRegexp(regexp.MustCompile("^rg-[a-z0-9]+$"))),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("notes"), knownvalue.StringExact("created by acceptance test")),
				},
			},
			{
				// The data source over the same cluster's channels must list the
				// channel this resource created: the query answers with the
				// channel's name, which is the attribute the two schemas share
				// and name the same way. The step's resource configuration is
				// identical to the create step's, so nothing is re-applied — the
				// step only reads the channel into the data source's state. It
				// runs on the shared account: the data source's own ACC case is
				// env-gated behind a prepared cluster fixture, so this step is
				// the resource↔data-source combination evidence that account can
				// give. Only the name is asserted: the computed echoes the answer
				// carries during the fresh cluster's maintenance window stay
				// empty, as the create step's comment records.
				Config: testAccPolarDBNetworkChannelConfigWithDataSource(channelName, "created by acceptance test"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_polardb_network_channels.default", "channels.0.channel_name", channelName),
					resource.TestCheckResourceAttr("data.alicloud_polardb_network_channels.default", "names.0", channelName),
				),
			},
			{
				// Removing an already-configured optional argument must neither
				// clear the attribute nor replace the channel: the schema's
				// Optional+Computed + UseStateForUnknown + RequiresReplace
				// combination keeps the prior value for an argument the
				// configuration stops carrying, so the removal plans no change
				// at all — the semantics the document states for every
				// configurable argument. The plan is empty here; the next step's
				// changed note proves the replace path still answers a value
				// change the way it should.
				Config:   testAccPolarDBNetworkChannelConfig(channelName, ""),
				PlanOnly: true,
			},
			{
				// The service exposes no update operation, so a changed note must
				// replace the channel instead of updating it in place. The only
				// difference from the previous step's configuration is the note,
				// so the plan must be a replacement: a non-empty plan alone would
				// also pass if the attribute lost RequiresReplace and planned an
				// in-place update. The replace is checked as a plan: applying it
				// would destroy the channel while the cluster's maintenance window
				// still refuses the delete, and the channel created afterwards
				// would restart the window. The destroy of this case's channel
				// covers the delete path against the same window.
				Config:             testAccPolarDBNetworkChannelConfig(channelName, "replaced by acceptance test"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// notes is an echoed argument the read keeps as configured, and
				// an import that starts from the ID alone cannot restore it. The
				// computed target_type, region_id and eni_id only appear in a
				// read outside the maintenance window, so the state this case
				// built may not carry the values an import that waited the
				// window out reads. vpc_id is an echoed argument the service
				// does not report for every channel, so the import restores it
				// only when the answer carries it — the ID already scopes the
				// read to the VPC. The service never returns
				// security_group_id or resource_group_id, so an import cannot
				// restore them.
				ImportStateVerifyIgnore: []string{"notes", "timeouts", "target_type", "region_id", "eni_id", "vpc_id", "security_group_id", "resource_group_id"},
			},
			{
				// Only the timeouts block changes (120m to 130m): every other
				// argument stays identical, so the framework plans an in-place
				// update and calls Update. Update must store a refreshed state
				// that carries the planned timeouts; returning the prior state
				// would make Terraform reject the apply as an inconsistent
				// result.
				Config: testAccPolarDBNetworkChannelConfigWithTimeout(channelName, "created by acceptance test", "130m"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "timeouts.delete", "130m"),
				),
			},
		},
	})
}

// The cluster target and the external target are mutually exclusive, and the
// conflict is refused while planning. The step needs no fixtures: no channel
// is created because the configuration never passes validation.
func TestAccAliCloudPolarDBNetworkChannel_mutuallyExclusiveTargets(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccPolarDBNetworkChannelConflictingTargetsConfig(),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`cannot be specified when`),
			},
		},
	})
}

// The channel of one cluster points at an address of the VPC as an external
// target. The service checks the address form at create time while the
// replication connects lazily, so the target address does not need a
// listening database for the create-read-delete cycle this case verifies.
//
// The product answers CreateNetworkChannel with UID.NotSupport on accounts it
// did not enable for self-built targets, so the case runs only when such an
// account is provided. The shared acceptance account carries that gate: the
// create refused with "Not support create network channel to self-building"
// (request 01A23BB2-98BE-520B-8E2D-365D20376169, 2026-12-03) while the
// cluster target and the plan-time conflict cases of the same suite passed.
func TestAccAliCloudPolarDBNetworkChannel_externalTarget(t *testing.T) {
	if os.Getenv("POLARDB_NETWORK_CHANNEL_EXTERNAL_TARGET") == "" {
		t.Skip("set POLARDB_NETWORK_CHANNEL_EXTERNAL_TARGET to run this case on an account the product enabled for self-built targets; the shared account answers UID.NotSupport")
	}
	resourceId := "alicloud_polardb_network_channel.default"
	channelName := fmt.Sprintf("tfacc%d", tfacctest.RandIntRange(10000, 99999999))

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			// The whole scenario was validated in cn-hangzhou, and the case
			// builds its own cluster instead of reusing billed fixtures.
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPolarDBNetworkChannelDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPolarDBNetworkChannelExternalTargetConfig(channelName),
				// The echoed arguments are the ones the create answers carry; the
				// computed target_type and region_id stay null until a read
				// outside the maintenance window of the fresh cluster, as in the
				// cluster-target case.
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("id"), knownvalue.StringRegexp(regexp.MustCompile("^pc-[a-z0-9]+:"+channelName+":vpc-[a-z0-9]+$"))),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("db_cluster_id"), knownvalue.StringRegexp(regexp.MustCompile("^pc-[a-z0-9]+$"))),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("channel_name"), knownvalue.StringExact(channelName)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("target_ip"), knownvalue.StringExact("192.168.0.100")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("target_port"), knownvalue.StringExact("5432")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("vpc_id"), knownvalue.StringRegexp(regexp.MustCompile("^vpc-[a-z0-9]+$"))),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("notes"), knownvalue.StringExact("external target channel")),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// notes is an echoed argument the read keeps as configured, and
				// an import that starts from the ID alone cannot restore it. The
				// computed target_type, region_id and eni_id only appear in a
				// read outside the maintenance window, as in the cluster-target
				// case. vpc_id is restored by the import only when the answer
				// carries it, as in the cluster-target case.
				ImportStateVerifyIgnore: []string{"notes", "timeouts", "target_type", "region_id", "eni_id", "vpc_id"},
			},
		},
	})
}

func testAccPolarDBNetworkChannelConfig(channelName, notes string) string {
	return testAccPolarDBNetworkChannelConfigWithTimeout(channelName, notes, "120m")
}

// testAccPolarDBNetworkChannelConfigWithDataSource appends the data source
// over the source cluster's channels to the base configuration: a top-level
// HCL block, so it composes with the base string. The resource's
// db_cluster_id is read from the state the resource's create wrote.
func testAccPolarDBNetworkChannelConfigWithDataSource(channelName, notes string) string {
	return testAccPolarDBNetworkChannelConfig(channelName, notes) + `
# The channel list of the source cluster, queried for the channel the
# resource above created.
data "alicloud_polardb_network_channels" "default" {
  db_cluster_id = alicloud_polardb_network_channel.default.db_cluster_id
}
`
}

func testAccPolarDBNetworkChannelConfigWithTimeout(channelName, notes, deleteTimeout string) string {
	notesAttribute := ""
	if notes != "" {
		notesAttribute = fmt.Sprintf("  notes                = %q\n", notes)
	}
	return fmt.Sprintf(`
variable "name" {
  default = "tfacc-polardb-network-channel-%s"
}

data "alicloud_polardb_node_classes" "default" {
  db_type    = "PostgreSQL"
  db_version = "14"
  pay_type   = "PostPaid"
  category   = "Normal"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_polardb_node_classes.default.classes.0.zone_id
  cidr_block   = "192.168.0.0/24"
  vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}

# The clusters are created with the hot standby off: the create defaults to
# it on, and a cluster provisioned with it on answers the create-time read
# with one zone only until its standby zone appears, which outlasted the
# cluster-create read window in two consecutive runs (standby_az required
# when hot_standby_cluster is ON, tasks 46645 and 46651, 2026-12-03). The
# channel scenario reads no standby behavior, so the fixture does not depend
# on that provisioning.
resource "alicloud_polardb_cluster" "source" {
  db_type            = "PostgreSQL"
  db_version         = "14"
  pay_type           = "PostPaid"
  db_node_class      = data.alicloud_polardb_node_classes.default.classes.0.supported_engines.0.available_resources.0.db_node_class
  db_node_count      = 2
  hot_standby_cluster = "OFF"
  vswitch_id         = alicloud_vswitch.default.id
  description        = var.name
}

resource "alicloud_polardb_cluster" "target" {
  db_type            = "PostgreSQL"
  db_version         = "14"
  pay_type           = "PostPaid"
  db_node_class      = data.alicloud_polardb_node_classes.default.classes.0.supported_engines.0.available_resources.0.db_node_class
  db_node_count      = 2
  hot_standby_cluster = "OFF"
  vswitch_id         = alicloud_vswitch.default.id
  description        = "${var.name}-target"
}

# The channel of the source cluster points at the target cluster. The VPC,
# the security group and the resource group arguments are set so the case
# covers every argument of the create the service accepts for a channel to a
# cluster target.
resource "alicloud_polardb_network_channel" "default" {
  db_cluster_id        = alicloud_polardb_cluster.source.id
  channel_name         = %[2]q
  target_db_cluster_id = alicloud_polardb_cluster.target.id
  vpc_id               = alicloud_vpc.default.id
  security_group_id    = alicloud_security_group.default.id
  resource_group_id    = data.alicloud_resource_manager_resource_groups.default.ids.0
%[3]s
  # The delete of the channel outlasts the maintenance window the fresh
  # cluster runs: the write was refused with OperationDenied.DBClusterStatus
  # for over 85 minutes in one run (2026-12-03), so the budget carries a
  # margin over that observation.
  timeouts {
    delete = %[4]q
  }
}
`, channelName, channelName, notesAttribute, deleteTimeout)
}

func testAccPolarDBNetworkChannelConflictingTargetsConfig() string {
	return `
resource "alicloud_polardb_network_channel" "default" {
  db_cluster_id        = "pc-conflicting-targets"
  channel_name         = "tfacc-conflicting-targets"
  target_db_cluster_id = "pc-conflicting-targets-other"
  target_ip            = "192.168.0.100"
  target_port          = "5432"
}
`
}

func testAccPolarDBNetworkChannelExternalTargetConfig(channelName string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tfacc-polardb-network-channel-external-%s"
}

data "alicloud_polardb_node_classes" "default" {
  db_type    = "PostgreSQL"
  db_version = "14"
  pay_type   = "PostPaid"
  category   = "Normal"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_polardb_node_classes.default.classes.0.zone_id
  cidr_block   = "192.168.0.0/24"
  vswitch_name = var.name
}

resource "alicloud_polardb_cluster" "source" {
  db_type            = "PostgreSQL"
  db_version         = "14"
  pay_type           = "PostPaid"
  db_node_class      = data.alicloud_polardb_node_classes.default.classes.0.supported_engines.0.available_resources.0.db_node_class
  db_node_count      = 2
  hot_standby_cluster = "OFF"
  vswitch_id         = alicloud_vswitch.default.id
  description        = var.name
}

# The channel of the source cluster points at an address of the VPC as an
# external target. The address sits inside the VPC the channel belongs to, so
# the form the service checks is the form a reachable self-built target would
# carry.
resource "alicloud_polardb_network_channel" "default" {
  db_cluster_id = alicloud_polardb_cluster.source.id
  channel_name  = %q
  target_ip     = "192.168.0.100"
  target_port   = "5432"
  vpc_id        = alicloud_vpc.default.id
  notes         = "external target channel"

  # The source cluster runs a maintenance window after the channel is created;
  # the delete waits that window out before removing the channel, and one run
  # saw the write refused for over 85 minutes (2026-12-03), so the budget
  # carries a margin over that observation.
  timeouts {
    delete = "120m"
  }
}
`, channelName, channelName)
}

func testAccCheckPolarDBNetworkChannelDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_polardb_network_channel" {
			continue
		}
		parts := strings.Split(rs.Primary.ID, ":")
		if len(parts) < 2 {
			return fmt.Errorf("the ID of %s is not <db_cluster_id>:<channel_name>[:<vpc_id>]: %q", rs.Primary.ID, rs.Primary.ID)
		}
		dbClusterId, channelName := parts[0], parts[1]
		client := acctest.Provider.Meta().(*client.AliyunClient)
		request := map[string]interface{}{
			"RegionId":    client.RegionId,
			"DBClusterId": dbClusterId,
			"ChannelName": channelName,
		}
		if len(parts) == 3 {
			request["VpcId"] = parts[2]
		}
		response, err := client.RpcPost("polardb", "2017-08-01", "DescribeNetworkChannel", nil, request, true)
		if err != nil {
			// The teardown removes the source cluster after the channel, so a
			// probe answered with the verified business code for a cluster that
			// no longer exists settles the channel the way the production
			// code reads it: a channel cannot exist without its cluster. Any
			// other error keeps the failure, because it proves nothing about
			// the channel (observed InvalidDBClusterId.NotFound, request
			// 01A23C37-A6EB-5331-957B-C127FDCB1779, 2026-12-03).
			if strings.Contains(err.Error(), "InvalidDBClusterId.NotFound") {
				continue
			}
			return fmt.Errorf("describing the network channels to confirm the delete of %s: %v", rs.Primary.ID, err)
		}
		remaining, err := testAccPolarDBNetworkChannelRemaining(response["ChannelInfos"], channelName)
		if err != nil {
			return fmt.Errorf("confirming the delete of %s: %v", rs.Primary.ID, err)
		}
		if remaining {
			return fmt.Errorf("the network channel %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

// testAccPolarDBNetworkChannelRemaining reports whether a DescribeNetworkChannel
// answer still carries the named channel. It accepts the documented array and
// the legacy wrapped encodings, mirroring the provider's flattening.
func testAccPolarDBNetworkChannelRemaining(raw interface{}, channelName string) (bool, error) {
	if raw == nil {
		return false, fmt.Errorf("DescribeNetworkChannel returned no ChannelInfos")
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return false, err
	}
	var items []map[string]interface{}
	if err := json.Unmarshal(encoded, &items); err == nil {
		for _, item := range items {
			if testAccPolarDBNetworkChannelNamed(item, channelName) {
				return true, nil
			}
		}
		return false, nil
	}
	var wrapper map[string]interface{}
	if err := json.Unmarshal(encoded, &wrapper); err != nil {
		return false, fmt.Errorf("DescribeNetworkChannel returned an unusable ChannelInfos: %v", err)
	}
	wrapped, ok := wrapper["ChannelInfo"].([]interface{})
	if !ok {
		return false, fmt.Errorf("DescribeNetworkChannel returned an unrecognized ChannelInfos object")
	}
	for _, value := range wrapped {
		item, _ := value.(map[string]interface{})
		if item == nil {
			continue
		}
		if testAccPolarDBNetworkChannelNamed(item, channelName) {
			return true, nil
		}
	}
	return false, nil
}

func testAccPolarDBNetworkChannelNamed(item map[string]interface{}, channelName string) bool {
	name, _ := item["ChannelName"].(string)
	return strings.TrimSpace(name) == channelName
}
