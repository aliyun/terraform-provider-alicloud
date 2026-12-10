package rds_test

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/rds"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	fwpath "github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

// The security group rule APIs only apply to RDS SQL Server instances, so both
// tests bootstrap their own SQL Server instance. The dependence reads the
// account's default VPC but always creates the test's own vswitch in it; the
// test account's VPC quota is shared with concurrently running tests, so
// per-run VPC creation fails on quota. Reusing an existing vswitch of the
// zone instead is not deterministic: sibling tests of the same suite run
// concurrently in the same VPC and create their vswitches while this test
// applies, so a vswitch-list data source read flips from empty to non-empty
// between the apply and the post-apply plan, flips the vswitch count and
// forces an instance replacement in that plan. The own vswitch takes a random
// /20 slot of the VPC block, so concurrent creations do not collide.
// The bootstrap must not match VPCs by a name from one specific test account:
// the ACC runner and the plain terraform runs sit on different accounts, and
// only one of them carries the conventionally named VPCs, so the name match
// came back empty on the other. The default VPC exists on both, and the
// unfiltered first page is a last-resort fallback for accounts without one;
// it is bounded by page_size so it does not paginate the whole inventory.
// The instance class is pinned to mssql.x4.medium.s2 because the legacy
// mem2 family, which DescribeAvailableClasses still lists first, no longer
// has allocatable capacity in cn-beijing (InsufficientResourceCapacity for
// mssql.mem2.large.s2 in every zone, while x4.medium.s2 provisions).
func resourceRdsDbInstanceSecurityGroupRuleConfigDependence(name string) string {
	// The fallback vswitch CIDR picks a random /20 slot of the VPC block:
	// tests of this suite and of other resources run concurrently in the same
	// default VPC, and a fixed slot collides with both concurrent creations
	// and pre-existing vswitches of other tests.
	vswitchNetnum := tfacctest.RandIntRange(16, 255)
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

variable "vswitch_netnum" {
	default = "%d"
}

data "alicloud_db_zones" "default" {
	engine = "SQLServer"
	engine_version = "2017_std_ha"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
	db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
	zone_id = data.alicloud_db_zones.default.zones.0.id
	engine = "SQLServer"
	engine_version = "2017_std_ha"
	category = "HighAvailability"
	db_instance_storage_type = "cloud_essd"
	instance_charge_type = "PostPaid"
	db_instance_class = "mssql.x4.medium.s2"
}

data "alicloud_vpcs" "default" {
	is_default = true
}

data "alicloud_vpcs" "any" {
	page_number = 1
	page_size = 10
}

locals {
	vpc_id = try(data.alicloud_vpcs.default.ids[0], data.alicloud_vpcs.any.ids[0])
	vpc_cidr_block = try(data.alicloud_vpcs.default.vpcs.0.cidr_block, data.alicloud_vpcs.any.vpcs.0.cidr_block)
}

resource "alicloud_vswitch" "this" {
	vpc_id = local.vpc_id
	zone_id = data.alicloud_db_zones.default.ids.0
	cidr_block = cidrsubnet(local.vpc_cidr_block, 8, var.vswitch_netnum)
	vswitch_name = var.name
}

resource "alicloud_db_instance" "default" {
	engine = "SQLServer"
	engine_version = "2017_std_ha"
	db_instance_storage_type = "cloud_essd"
	instance_type = "mssql.x4.medium.s2"
	instance_storage = data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min
	vswitch_id = alicloud_vswitch.this.id
	instance_name = var.name
}
`, name, vswitchNetnum)
}

func TestAccAliCloudRdsDbInstanceSecurityGroupRule_basic(t *testing.T) {
	resourceId := "alicloud_rds_db_instance_security_group_rule.default"
	name := fmt.Sprintf("tf-testAccRdsDbInstanceSgrRule%d", tfacctest.RandIntRange(10000, 999999))
	dependence := resourceRdsDbInstanceSecurityGroupRuleConfigDependence(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRdsDbInstanceSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				// A start port greater than the end port is rejected at plan
				// time, before any resource is created.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_rds_db_instance_security_group_rule" "default" {
	instance_id = alicloud_db_instance.default.id
	port_range = "200/1"
	ip_protocol = "TCP"
	source_cidr_ip = "0.0.0.0/0"
}
`),
				ExpectError: regexp.MustCompile(`greater than the end port`),
			},
			{
				// A bare IPv4 address is rejected at plan time: the attribute
				// is required, so the provider cannot rewrite the configured
				// value into the /32 form the API echoes; the user writes the
				// CIDR form directly.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_rds_db_instance_security_group_rule" "default" {
	instance_id = alicloud_db_instance.default.id
	port_range = "2383/2383"
	ip_protocol = "TCP"
	source_cidr_ip = "10.0.0.1"
}
`),
				ExpectError: regexp.MustCompile(`must be written as its /32 form`),
			},
			{
				// A single address in its /32 CIDR form is accepted and
				// echoed back unchanged.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_rds_db_instance_security_group_rule" "default" {
	instance_id = alicloud_db_instance.default.id
	port_range = "2383/2383"
	ip_protocol = "TCP"
	source_cidr_ip = "10.0.0.1/32"
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(resourceId, "id", regexp.MustCompile(`^[a-z0-9-]+:sgr-[a-z0-9]+$`)),
					resource.TestCheckResourceAttrPair(resourceId, "instance_id", "alicloud_db_instance.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "port_range", "2383/2383"),
					resource.TestCheckResourceAttr(resourceId, "ip_protocol", "TCP"),
					resource.TestCheckResourceAttr(resourceId, "source_cidr_ip", "10.0.0.1/32"),
					// The description is Optional without Computed: an unset
					// description is planned null and stored null, so the
					// attribute is absent from the state rather than an empty
					// string. (Marking it Computed would break removal, because
					// a null config would keep planning the previous value.)
					resource.TestCheckNoResourceAttr(resourceId, "description"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: dependence + fmt.Sprintf(`
resource "alicloud_rds_db_instance_security_group_rule" "default" {
	instance_id = alicloud_db_instance.default.id
	port_range = "2384/2384"
	ip_protocol = "TCP"
	source_cidr_ip = "0.0.0.0/0"
	description = "terraform test rule"
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "port_range", "2384/2384"),
					resource.TestCheckResourceAttr(resourceId, "description", "terraform test rule"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A literal "null" description is stored by the API as its
				// empty-description sentinel and read back normalized, so the
				// create and the follow-up update must still converge instead of
				// timing out on a value the read-back can never reproduce.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_rds_db_instance_security_group_rule" "default" {
	instance_id = alicloud_db_instance.default.id
	port_range = "2384/2384"
	ip_protocol = "TCP"
	source_cidr_ip = "0.0.0.0/0"
	description = "null"
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", "null"),
				),
			},
			{
				// The import cannot restore a literal "null": the API echoes it
				// exactly like an unset description.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"description"},
			},
			{
				// The optional description is removed again; ModifyDBInstanceSecurityGroupRule
				// requires the parameter, so the removal must send an empty description.
				// The stored state is null again, as in the unset-create step above.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_rds_db_instance_security_group_rule" "default" {
	instance_id = alicloud_db_instance.default.id
	port_range = "2384/2384"
	ip_protocol = "TCP"
	source_cidr_ip = "0.0.0.0/0"
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceId, "description"),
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

func TestAccAliCloudRdsDbInstanceSecurityGroupRule_complete(t *testing.T) {
	resourceId := "alicloud_rds_db_instance_security_group_rule.default"
	name := fmt.Sprintf("tf-testAccRdsDbInstanceSgrRule%d", tfacctest.RandIntRange(10000, 999999))
	dependence := resourceRdsDbInstanceSecurityGroupRuleConfigDependence(name)
	// completeRuleId keeps the resource ID across the in-place updates and the
	// sibling destroy, so a rebind to another rule fails the test.
	completeRuleId := ""

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRdsDbInstanceSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: dependence + fmt.Sprintf(`
resource "alicloud_rds_db_instance_security_group_rule" "default" {
	instance_id = alicloud_db_instance.default.id
	port_range = "443/443"
	ip_protocol = "TCP"
	source_cidr_ip = "10.0.0.0/8"
	description = "terraform test complete rule"
	timeouts {
		create = "10m"
		update = "10m"
		delete = "10m"
	}
}

resource "alicloud_rds_db_instance_security_group_rule" "sibling" {
	instance_id = alicloud_db_instance.default.id
	port_range = "1444/1444"
	ip_protocol = "UDP"
	source_cidr_ip = "172.16.0.0/12"
	description = "terraform test sibling rule"
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(resourceId, "id", regexp.MustCompile(`^[a-z0-9-]+:sgr-[a-z0-9]+$`)),
					resource.TestCheckResourceAttrPair(resourceId, "instance_id", "alicloud_db_instance.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "port_range", "443/443"),
					resource.TestCheckResourceAttr(resourceId, "ip_protocol", "TCP"),
					resource.TestCheckResourceAttr(resourceId, "source_cidr_ip", "10.0.0.0/8"),
					resource.TestCheckResourceAttr(resourceId, "description", "terraform test complete rule"),
					testAccCheckRdsDbInstanceSecurityGroupRuleStableId(resourceId, &completeRuleId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: dependence + fmt.Sprintf(`
resource "alicloud_rds_db_instance_security_group_rule" "default" {
	instance_id = alicloud_db_instance.default.id
	port_range = "1433/1433"
	ip_protocol = "UDP"
	source_cidr_ip = "192.168.0.0/16"
	description = "terraform test updated rule"
	timeouts {
		create = "10m"
		update = "10m"
		delete = "10m"
	}
}

resource "alicloud_rds_db_instance_security_group_rule" "sibling" {
	instance_id = alicloud_db_instance.default.id
	port_range = "1444/1444"
	ip_protocol = "UDP"
	source_cidr_ip = "172.16.0.0/12"
	description = "terraform test sibling rule"
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "port_range", "1433/1433"),
					resource.TestCheckResourceAttr(resourceId, "ip_protocol", "UDP"),
					resource.TestCheckResourceAttr(resourceId, "source_cidr_ip", "192.168.0.0/16"),
					resource.TestCheckResourceAttr(resourceId, "description", "terraform test updated rule"),
					testAccCheckRdsDbInstanceSecurityGroupRuleStableId(resourceId, &completeRuleId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// A timeouts-only change still reaches Update, which must send the
				// unchanged rule attributes and read them back unchanged.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_rds_db_instance_security_group_rule" "default" {
	instance_id = alicloud_db_instance.default.id
	port_range = "1433/1433"
	ip_protocol = "UDP"
	source_cidr_ip = "192.168.0.0/16"
	description = "terraform test updated rule"
	timeouts {
		create = "15m"
		update = "15m"
		delete = "15m"
	}
}

resource "alicloud_rds_db_instance_security_group_rule" "sibling" {
	instance_id = alicloud_db_instance.default.id
	port_range = "1444/1444"
	ip_protocol = "UDP"
	source_cidr_ip = "172.16.0.0/12"
	description = "terraform test sibling rule"
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "port_range", "1433/1433"),
					resource.TestCheckResourceAttr(resourceId, "ip_protocol", "UDP"),
					resource.TestCheckResourceAttr(resourceId, "source_cidr_ip", "192.168.0.0/16"),
					resource.TestCheckResourceAttr(resourceId, "description", "terraform test updated rule"),
					testAccCheckRdsDbInstanceSecurityGroupRuleStableId(resourceId, &completeRuleId),
				),
			},
			{
				// Destroy only the sibling rule, keeping the instance and the
				// default rule: this is the case where the destroy check running
				// after the whole stack is gone cannot prove that Delete worked.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_rds_db_instance_security_group_rule" "default" {
	instance_id = alicloud_db_instance.default.id
	port_range = "1433/1433"
	ip_protocol = "UDP"
	source_cidr_ip = "192.168.0.0/16"
	description = "terraform test updated rule"
	timeouts {
		create = "15m"
		update = "15m"
		delete = "15m"
	}
}
`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckRdsDbInstanceSecurityGroupRuleStableId(resourceId, &completeRuleId),
				),
			},
			{
				// The following step reads the rules after the previous step has
				// destroyed the sibling, so the data sources cannot race the
				// destroy: the sibling filter is empty while the default rule is
				// still listed with its original ID.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_rds_db_instance_security_group_rule" "default" {
	instance_id = alicloud_db_instance.default.id
	port_range = "1433/1433"
	ip_protocol = "UDP"
	source_cidr_ip = "192.168.0.0/16"
	description = "terraform test updated rule"
	timeouts {
		create = "15m"
		update = "15m"
		delete = "15m"
	}
}

data "alicloud_rds_db_instance_security_group_rules" "sibling" {
	instance_id = alicloud_db_instance.default.id
	depends_on = [alicloud_rds_db_instance_security_group_rule.default]
	port_range = "1444/1444"
	name_regex = "^terraform test sibling rule$"
}

data "alicloud_rds_db_instance_security_group_rules" "kept" {
	instance_id = alicloud_db_instance.default.id
	depends_on = [alicloud_rds_db_instance_security_group_rule.default]
	port_range = "1433/1433"
	name_regex = "^terraform test updated rule$"
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_rds_db_instance_security_group_rules.sibling", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_rds_db_instance_security_group_rules.kept", "rules.#", "1"),
					testAccCheckRdsDbInstanceSecurityGroupRuleStableId(resourceId, &completeRuleId),
					testAccCheckRdsDbInstanceSecurityGroupRuleListId("data.alicloud_rds_db_instance_security_group_rules.kept", "ids.0", resourceId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

// testAccCheckRdsDbInstanceSecurityGroupRuleStableId records the resource ID on
// the first step and fails when a later in-place update rebinds the resource to
// another rule.
func testAccCheckRdsDbInstanceSecurityGroupRuleStableId(resourceId string, want *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("%s not found in state", resourceId)
		}
		if *want == "" {
			*want = rs.Primary.ID
			return nil
		}
		if rs.Primary.ID != *want {
			return fmt.Errorf("%s changed ID from %q to %q", resourceId, *want, rs.Primary.ID)
		}
		return nil
	}
}

// testAccCheckRdsDbInstanceSecurityGroupRuleListId proves the data source still
// lists the given resource's rule by its bare sgr ID.
func testAccCheckRdsDbInstanceSecurityGroupRuleListId(dataSourceId, attribute, resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("%s not found in state", resourceId)
		}
		parts := strings.SplitN(rs.Primary.ID, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid security group rule ID %q", rs.Primary.ID)
		}
		ds, ok := s.RootModule().Resources[dataSourceId]
		if !ok {
			return fmt.Errorf("%s not found in state", dataSourceId)
		}
		if got := ds.Primary.Attributes[attribute]; got != parts[1] {
			return fmt.Errorf("%s[%s] = %q, want the rule %q of %s", dataSourceId, attribute, got, parts[1], resourceId)
		}
		return nil
	}
}

// testAccCheckRdsDbInstanceSecurityGroupRuleDestroy verifies the deleted rule is
// absent from the instance's permission list. The Describe response is decoded
// directly because the rule helper types are unexported; after the whole stack
// is destroyed the describe fails with a not-found error. The RDS API
// intermittently answers this describe with a transient server error (a 500
// InvokeProxyFailure or a throttling rejection) while the stack teardown is
// still in progress, which would fail the whole test even though the rule is
// gone, so transient errors are retried a few times before the check fails.
// For a sustained InvokeProxyFailure the check falls back to verifying the
// instance itself is deleted; see
// testAccRdsDbInstanceSecurityGroupRuleInstanceDeleted.
func testAccCheckRdsDbInstanceSecurityGroupRuleDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_rds_db_instance_security_group_rule" {
			continue
		}
		parts := strings.SplitN(rs.Primary.ID, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid security group rule ID %q", rs.Primary.ID)
		}
		instanceId, ruleId := parts[0], parts[1]
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": instanceId,
			"SourceIp":     client.SourceIp,
		}
		var response map[string]interface{}
		var err error
		for attempt := 0; ; attempt++ {
			response, err = client.RpcPost("Rds", "2014-08-15", "DescribeDBInstanceSecurityGroupRule", nil, request, true)
			if err == nil || attempt == 4 || !testAccRdsDbInstanceSecurityGroupRuleTransientError(err) {
				break
			}
			time.Sleep(20 * time.Second)
		}
		if err != nil {
			// The whole stack is destroyed at this point, so the instance is
			// gone; the message fallback mirrors the resource's IsNotFound.
			if errs.NotFoundError(err) || strings.Contains(err.Error(), "InvalidDBInstanceId.NotFound") {
				continue
			}
			// DescribeDBInstanceSecurityGroupRule answers deleted instances
			// with a server-side 500 InvokeProxyFailure instead of a
			// not-found error, and that failure persists long past the
			// deletion (observed for more than 45 minutes), while a
			// never-existing instance id answers InvalidDBInstanceId.NotFound.
			// The describe of the instance itself does report the deletion,
			// so the rule is verified gone through that call: the rule lives
			// in the instance's security group, which no longer exists.
			if testAccRdsDbInstanceSecurityGroupRuleTransientError(err) &&
				testAccRdsDbInstanceSecurityGroupRuleInstanceDeleted(client, instanceId) {
				continue
			}
			return fmt.Errorf("describing security group rules of instance %s failed: %s", instanceId, err)
		}
		// The gateway may return the documented JSON string or an already
		// parsed object, and the nested securityGroup field has the same two
		// shapes; accept both so a populated rule list is never skipped.
		data, err := testAccRdsDbInstanceSecurityGroupRuleJSON(response["Data"])
		if err != nil {
			return fmt.Errorf("decoding the Data field of the security group rule describe for instance %s: %s", instanceId, err)
		}
		if len(data) == 0 {
			continue
		}
		var outer struct {
			SecurityGroup json.RawMessage `json:"securityGroup"`
		}
		if err := json.Unmarshal(data, &outer); err != nil {
			return fmt.Errorf("decoding the Data field of the security group rule describe for instance %s: %s", instanceId, err)
		}
		groupBytes := []byte(outer.SecurityGroup)
		if len(groupBytes) > 0 && groupBytes[0] == '"' {
			var securityGroup string
			if err := json.Unmarshal(groupBytes, &securityGroup); err != nil {
				return fmt.Errorf("decoding the securityGroup field of the security group rule describe for instance %s: %s", instanceId, err)
			}
			groupBytes = []byte(securityGroup)
		}
		if len(groupBytes) == 0 {
			continue
		}
		var group struct {
			Permissions []struct {
				SecurityGroupRuleId string `json:"securityGroupRuleId"`
			} `json:"permissions"`
		}
		if err := json.Unmarshal(groupBytes, &group); err != nil {
			return fmt.Errorf("decoding the securityGroup field of the security group rule describe for instance %s: %s", instanceId, err)
		}
		for _, permission := range group.Permissions {
			if permission.SecurityGroupRuleId == ruleId {
				return fmt.Errorf("security group rule %s still exists", rs.Primary.ID)
			}
		}
	}
	return nil
}

// testAccRdsDbInstanceSecurityGroupRuleJSON returns the JSON bytes of a
// Describe field that the gateway may deliver as the documented string or as
// an already parsed object; a nil or empty field yields no bytes.
func testAccRdsDbInstanceSecurityGroupRuleJSON(raw interface{}) ([]byte, error) {
	switch value := raw.(type) {
	case nil:
		return nil, nil
	case string:
		return []byte(value), nil
	case map[string]interface{}:
		return json.Marshal(value)
	default:
		return nil, fmt.Errorf("unexpected field type %T", raw)
	}
}

// testAccRdsDbInstanceSecurityGroupRuleInstanceDeleted reports whether the
// instance itself is gone. DescribeDBInstanceSecurityGroupRule fails with a
// sustained server-side 500 InvokeProxyFailure for deleted instances instead
// of a not-found error, so the destroy check falls back to describing the
// instance: the rule lives in the instance's security group, so once the
// instance is gone the rule is gone too.
func testAccRdsDbInstanceSecurityGroupRuleInstanceDeleted(client *connectivity.AliyunClient, instanceId string) bool {
	request := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": instanceId,
		"SourceIp":     client.SourceIp,
	}
	_, err := client.RpcPost("Rds", "2014-08-15", "DescribeDBInstanceAttribute", nil, request, true)
	if err == nil {
		return false
	}
	message := err.Error()
	return errs.NotFoundError(err) ||
		strings.Contains(message, "InvalidDBInstanceName.NotFound") ||
		strings.Contains(message, "InvalidDBInstanceId.NotFound")
}

// testAccRdsDbInstanceSecurityGroupRuleTransientError reports whether the
// describe of the destroy check failed with a transient server-side error
// worth retrying; not-found errors are not transient, they are the success
// outcome of the check.
func testAccRdsDbInstanceSecurityGroupRuleTransientError(err error) bool {
	if err == nil {
		return false
	}
	if errs.NotFoundError(err) || strings.Contains(err.Error(), "InvalidDBInstanceId.NotFound") {
		return false
	}
	message := err.Error()
	return strings.Contains(message, "Throttling") ||
		strings.Contains(message, "InvokeProxyFailure") ||
		strings.Contains(message, "InternalError")
}

// dbInstanceSecurityGroupRulePortRangeValidators returns the plan-stage
// validators declared on `port_range`, read through the public Schema method
// of the factory.
func dbInstanceSecurityGroupRulePortRangeValidators(t *testing.T) []validator.String {
	t.Helper()
	response := fwresource.SchemaResponse{}
	rds.NewDbInstanceSecurityGroupRuleResource().Schema(context.Background(), fwresource.SchemaRequest{}, &response)
	attribute, ok := response.Schema.Attributes["port_range"].(fwschema.StringAttribute)
	if !assert.True(t, ok, "port_range must be a string attribute") {
		return nil
	}
	if !assert.NotEmpty(t, attribute.Validators, "port_range must declare a plan-stage validator") {
		return nil
	}
	return attribute.Validators
}

func TestUnitRdsDbInstanceSecurityGroupRulePortRangeValidator(t *testing.T) {
	validators := dbInstanceSecurityGroupRulePortRangeValidators(t)
	if validators == nil {
		return
	}
	for _, tc := range []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "range", value: "1/200"},
		{name: "single port", value: "2383/2383"},
		{name: "max port", value: "65535/65535"},
		{name: "leading zeros", value: "02383/02383", wantErr: true},
		{name: "plus sign", value: "+80/90", wantErr: true},
		{name: "space", value: "80/ 90", wantErr: true},
		{name: "start after end", value: "200/1", wantErr: true},
		{name: "port below range", value: "0/200", wantErr: true},
		{name: "port above range", value: "1/65536", wantErr: true},
		{name: "missing end port", value: "80", wantErr: true},
		{name: "three parts", value: "80/90/100", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var diagnostics diag.Diagnostics
			for _, portRangeValidator := range validators {
				response := validator.StringResponse{}
				portRangeValidator.ValidateString(context.Background(), validator.StringRequest{
					Path:        fwpath.Root("port_range"),
					ConfigValue: types.StringValue(tc.value),
				}, &response)
				diagnostics = append(diagnostics, response.Diagnostics...)
			}
			if !tc.wantErr {
				assert.False(t, diagnostics.HasError(), "diagnostics: %+v", diagnostics)
				return
			}
			assert.True(t, diagnostics.HasError(), "expected the validator to reject %q", tc.value)
		})
	}
}
