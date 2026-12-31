package paistudio_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/paistudio"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// GetResourceGroup declares computing_resource_provider but returned it empty in
// a verified live Ecs response, so import leaves it unset while configuration
// sets Ecs; ignore only that non-round-trip case. unbind is write-only.
var paiResourceGroupTestImportIgnore = []string{"unbind", "computing_resource_provider", "timeouts"}

const paiResourceGroupHTTPProviderConfig = `provider "alicloud" {
  protocol = "HTTP"
}
`

const paiResourceGroupHTTPSFixtureProviderConfig = `provider "alicloud" {
  alias = "https"
}
`

type paiResourceGroupWriteSpy struct {
	creates atomic.Int64
	updates atomic.Int64
}

func (s *paiResourceGroupWriteSpy) Total() int64 {
	return s.creates.Load() + s.updates.Load()
}

// The forwarding proxy counts only PAI Create/Update writes while allowing real ACC traffic.
func newPaiResourceGroupWriteSpy(t *testing.T) *paiResourceGroupWriteSpy {
	t.Helper()
	writes := &paiResourceGroupWriteSpy{}
	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		t.Fatalf("unexpected default HTTP transport %T", http.DefaultTransport)
	}
	forwardTransport := defaultTransport.Clone()
	forwardTransport.Proxy = nil
	t.Cleanup(forwardTransport.CloseIdleConnections)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isCreate := r.Method == http.MethodPost && r.URL.Path == "/api/v1/resources"
		isUpdate := r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/api/v1/resources/")
		if isCreate {
			writes.creates.Add(1)
		}
		if isUpdate {
			writes.updates.Add(1)
		}

		forwarded := r.Clone(r.Context())
		forwarded.RequestURI = ""
		forwarded.URL.Scheme = "http"
		forwarded.URL.Host = r.Host
		forwarded.Header = r.Header.Clone()
		forwarded.Header.Del("Proxy-Connection")
		forwarded.Header.Del("Proxy-Authorization")
		response, err := forwardTransport.RoundTrip(forwarded)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer response.Body.Close()
		for key, values := range response.Header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		w.WriteHeader(response.StatusCode)
		if _, err := io.Copy(w, response.Body); err != nil {
			t.Errorf("forwarding PAI response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	t.Setenv("HTTP_PROXY", server.URL)
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	return writes
}

func TestAccAliCloudPaiResourceGroup_basic(t *testing.T) {
	resourceId := "alicloud_pai_resource_group.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacc_prg_%d", rand)
	updatedName := fmt.Sprintf("tfacc_prgu_%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiResourceGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPaiResourceGroupConfigBasicNoDescription(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "resource_group_name", name),
					resource.TestCheckNoResourceAttr(resourceId, "description"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttrSet(resourceId, "region_id"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "gmt_modified_time"),
					resource.TestCheckResourceAttrSet(resourceId, "creator_id"),
					resource.TestCheckResourceAttr(resourceId, "resource_type_name", "ResourceGroup"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				Config: testAccPaiResourceGroupConfigBasic(updatedName, "updated description"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "resource_group_name", updatedName),
					resource.TestCheckResourceAttr(resourceId, "description", "updated description"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Removing description clears it server-side.
				Config: testAccPaiResourceGroupConfigBasicNoDescription(updatedName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "resource_group_name", updatedName),
					resource.TestCheckNoResourceAttr(resourceId, "description"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
		},
	})
}

// TestAccAliCloudPaiResourceGroup_complete binds the resource group to a VPC.
// Connecting a VPC requires the test account to have the PAI service role
// AliyunPAIDLCDefaultRole; the shared domestic account slot 1 has it.
func TestAccAliCloudPaiResourceGroup_complete(t *testing.T) {
	resourceId := "alicloud_pai_resource_group.default"
	vpcId := "alicloud_vpc.default"
	firstSwitchId := "alicloud_vswitch.default"
	secondSwitchId := "alicloud_vswitch.second"
	securityGroupId := "alicloud_security_group.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacc_prgc_%d", rand)
	vpcName := fmt.Sprintf("tfacc_pai_vpc_%d", rand)
	roleName := fmt.Sprintf("tfacc-pai-rg-%d", rand)
	roleArnPattern := regexp.MustCompile(`^acs:ram::\d+:role/tfacc-pai-rg-\d+$`)
	serviceRoleArnPattern := regexp.MustCompile(`^acs:ram::\d+:role/AliyunPAIDLCDefaultRole$`)
	booleanAttrPresent := func(value string) error {
		if value != "true" && value != "false" {
			return fmt.Errorf("expected a boolean attribute value, got %q", value)
		}
		return nil
	}
	var writes *paiResourceGroupWriteSpy
	var updatesBeforeRejectedApply int64
	var createsBeforeRejectedApply int64
	withUnbindExpression := func(withVpc bool, probeName, expression string) string {
		config := strings.Replace(
			testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "final description", "1.0", "alicloud_vswitch.second.id", "eth0", map[string]string{}, nil, withVpc),
			"\n  timeouts {",
			"\n  unbind = "+expression+"\n\n  timeouts {",
			1,
		)
		return config + fmt.Sprintf(`
resource "alicloud_pai_resource_group" %q {
  resource_group_name = %q
  resource_type       = "Ecs"
}
`, probeName, name+"-"+probeName)
	}
	unknownUnbindConfig := withUnbindExpression(false, "unbind_probe", "alicloud_pai_resource_group.unbind_probe.support_rdma")
	unknownFalseUnbindConfig := withUnbindExpression(false, "unbind_false_probe", "alicloud_pai_resource_group.unbind_false_probe.support_rdma ? false : false")
	unknownTrueConflictConfig := withUnbindExpression(true, "unbind_true_probe", "alicloud_pai_resource_group.unbind_true_probe.support_rdma ? true : true")
	withVpcOptions := func(roleArnRef, defaultRoute, description string) string {
		config := testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, description, "1.0", "alicloud_vswitch.default.id", "eth1", map[string]string{"Created": "TF2", "Owner": "team"}, nil, true)
		if roleArnRef != "alicloud_ram_role.default.arn" {
			replacement := ""
			if roleArnRef != "" {
				replacement = "\n    role_arn          = " + roleArnRef
			}
			config = strings.Replace(config, "\n    role_arn          = alicloud_ram_role.default.arn", replacement, 1)
		}
		if defaultRoute != "eth1" {
			replacement := ""
			if defaultRoute != "" {
				replacement = fmt.Sprintf("\n    default_route     = %q", defaultRoute)
			}
			config = strings.Replace(config, "\n    default_route     = \"eth1\"", replacement, 1)
		}
		return config
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			writes = newPaiResourceGroupWriteSpy(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiResourceGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "created by terraform", "1.0", "alicloud_vswitch.default.id", "eth0", map[string]string{
					"Created":     "TF",
					"Environment": "alpha",
				}, nil, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "resource_group_name", name),
					resource.TestCheckResourceAttr(resourceId, "description", "created by terraform"),
					resource.TestCheckResourceAttr(resourceId, "resource_type", "Ecs"),
					resource.TestCheckResourceAttr(resourceId, "computing_resource_provider", "Ecs"),
					resource.TestCheckResourceAttr(resourceId, "version", "1.0"),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.vpc_id", vpcId, "id"),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.switch_id", firstSwitchId, "id"),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.security_group_id", securityGroupId, "id"),
					resource.TestCheckResourceAttr(resourceId, "user_vpc.default_route", "eth0"),
					resource.TestMatchResourceAttr(resourceId, "user_vpc.role_arn", roleArnPattern),
					resource.TestCheckResourceAttrSet(resourceId, "user_vpc.extended_cidrs.0"),
					resource.TestCheckResourceAttr(resourceId, "tags.%", "2"),
					resource.TestCheckResourceAttr(resourceId, "tags.Created", "TF"),
					resource.TestCheckResourceAttr(resourceId, "tags.Environment", "alpha"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "6m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.read", "4m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.update", "3m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.delete", "8m"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "gmt_modified_time"),
					resource.TestCheckResourceAttrSet(resourceId, "creator_id"),
					resource.TestCheckResourceAttrWith(resourceId, "support_rdma", booleanAttrPresent),
					resource.TestCheckResourceAttr(resourceId, "resource_type_name", "ResourceGroup"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Update the description and tags in place. The tag change
				// updates Created, adds Owner and removes Environment, so both
				// the TagResources and UntagResources paths run.
				Config: testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "updated description", "1.0", "alicloud_vswitch.default.id", "eth0", map[string]string{
					"Created": "TF2",
					"Owner":   "team",
				}, nil, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "resource_group_name", name),
					resource.TestCheckResourceAttr(resourceId, "description", "updated description"),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.switch_id", firstSwitchId, "id"),
					resource.TestCheckResourceAttr(resourceId, "user_vpc.default_route", "eth0"),
					resource.TestMatchResourceAttr(resourceId, "user_vpc.role_arn", roleArnPattern),
					resource.TestCheckResourceAttrSet(resourceId, "user_vpc.extended_cidrs.0"),
					resource.TestCheckResourceAttr(resourceId, "tags.%", "2"),
					resource.TestCheckResourceAttr(resourceId, "tags.Created", "TF2"),
					resource.TestCheckResourceAttr(resourceId, "tags.Owner", "team"),
					resource.TestCheckNoResourceAttr(resourceId, "tags.Environment"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// An update while bound changes default_route and sends the
				// configured role_arn with the full UserVpc object.
				Config: testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "updated description", "1.0", "alicloud_vswitch.default.id", "eth1", map[string]string{
					"Created": "TF2",
					"Owner":   "team",
				}, nil, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "description", "updated description"),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.switch_id", firstSwitchId, "id"),
					resource.TestCheckResourceAttr(resourceId, "user_vpc.default_route", "eth1"),
					resource.TestMatchResourceAttr(resourceId, "user_vpc.role_arn", roleArnPattern),
					resource.TestCheckResourceAttrSet(resourceId, "user_vpc.extended_cidrs.0"),
					resource.TestCheckResourceAttr(resourceId, "tags.%", "2"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Change role_arn to another valid role while preserving the binding.
				Config: withVpcOptions("alicloud_ram_role.second.arn", "eth1", "final description"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.role_arn", "alicloud_ram_role.second", "arn"),
					resource.TestCheckResourceAttr(resourceId, "user_vpc.default_route", "eth1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Removing role_arn without another change keeps the selected role.
				Config: withVpcOptions("", "eth1", "final description"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.role_arn", "alicloud_ram_role.second", "arn"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Removing default_route without another change keeps both prior values.
				Config: withVpcOptions("", "", "final description"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.role_arn", "alicloud_ram_role.second", "arn"),
					resource.TestCheckResourceAttr(resourceId, "user_vpc.default_route", "eth1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Keep both computed attributes omitted while changing only description;
				// the unrelated update applies the default role and clears default_route.
				Config: withVpcOptions("", "", "description with omitted computed VPC attributes"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "description", "description with omitted computed VPC attributes"),
					resource.TestMatchResourceAttr(resourceId, "user_vpc.role_arn", serviceRoleArnPattern),
					resource.TestCheckNoResourceAttr(resourceId, "user_vpc.default_route"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Explicitly restore both optional+computed attributes.
				Config: withVpcOptions("alicloud_ram_role.default.arn", "eth0", "final description"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.role_arn", "alicloud_ram_role.default", "arn"),
					resource.TestCheckResourceAttr(resourceId, "user_vpc.default_route", "eth0"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Omitting tags from the configuration keeps the remote tags
				// while another attribute changes.
				Config: testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "description with retained tags", "1.0", "alicloud_vswitch.default.id", "eth1", nil, nil, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "description", "description with retained tags"),
					resource.TestCheckResourceAttr(resourceId, "user_vpc.default_route", "eth1"),
					resource.TestMatchResourceAttr(resourceId, "user_vpc.role_arn", roleArnPattern),
					resource.TestCheckResourceAttrSet(resourceId, "user_vpc.extended_cidrs.0"),
					resource.TestCheckResourceAttr(resourceId, "tags.%", "2"),
					resource.TestCheckResourceAttr(resourceId, "tags.Created", "TF2"),
					resource.TestCheckResourceAttr(resourceId, "tags.Owner", "team"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Unbind: remove the user_vpc block and set unbind=true. The
				// VPC state is cleared from state so later updates do not bind
				// the removed VPC again.
				Config: testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "description with retained tags", "1.0", "alicloud_vswitch.second.id", "eth0", nil, boolPointer(true), false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "unbind", "true"),
					resource.TestCheckResourceAttr(resourceId, "resource_group_name", name),
					resource.TestCheckResourceAttr(resourceId, "description", "description with retained tags"),
					resource.TestCheckNoResourceAttr(resourceId, "user_vpc.vpc_id"),
					resource.TestCheckResourceAttr(resourceId, "tags.%", "2"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// A later unrelated update must not re-send the removed VPC.
				Config: testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "final description", "1.0", "alicloud_vswitch.second.id", "eth0", nil, boolPointer(true), false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "unbind", "true"),
					resource.TestCheckResourceAttr(resourceId, "description", "final description"),
					resource.TestCheckNoResourceAttr(resourceId, "user_vpc.vpc_id"),
					resource.TestCheckResourceAttr(resourceId, "tags.%", "2"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Explicit unbind=false clears the write-only flag and
				// `tags = {}` removes every tag through UntagResources.
				Config: testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "final description", "1.0", "alicloud_vswitch.second.id", "eth0", map[string]string{}, boolPointer(false), false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "description", "final description"),
					resource.TestCheckResourceAttr(resourceId, "unbind", "false"),
					resource.TestCheckResourceAttr(resourceId, "tags.%", "0"),
					resource.TestCheckNoResourceAttr(resourceId, "tags.Created"),
					resource.TestCheckNoResourceAttr(resourceId, "user_vpc.vpc_id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Removing unbind from the configuration clears it from state.
				Config: testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "final description", "1.0", "alicloud_vswitch.second.id", "eth0", map[string]string{}, nil, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "description", "final description"),
					resource.TestCheckNoResourceAttr(resourceId, "unbind"),
					resource.TestCheckResourceAttr(resourceId, "tags.%", "0"),
					resource.TestCheckNoResourceAttr(resourceId, "user_vpc.vpc_id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Rebind the unbound resource group to a second vSwitch in the
				// same VPC. The API forbids changing a binding while it is
				// connected, so binding is applied after the unbind steps above.
				Config: testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "final description", "1.0", "alicloud_vswitch.second.id", "eth0", map[string]string{}, nil, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.vpc_id", vpcId, "id"),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.switch_id", secondSwitchId, "id"),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.security_group_id", securityGroupId, "id"),
					resource.TestCheckResourceAttr(resourceId, "user_vpc.default_route", "eth0"),
					resource.TestMatchResourceAttr(resourceId, "user_vpc.role_arn", roleArnPattern),
					resource.TestCheckNoResourceAttr(resourceId, "unbind"),
					resource.TestCheckResourceAttr(resourceId, "tags.%", "0"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// An imported or refreshed binding must not be detached merely
				// because the configuration omits user_vpc: explicit unbind=true
				// is required. The rejected plan preserves the binding for the
				// following bound-to-bound and restore steps.
				Config:      testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "final description", "1.0", "alicloud_vswitch.second.id", "eth0", map[string]string{}, nil, false),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Missing explicit VPC unbind`),
			},
			{
				// An unknown unbind value is resolved by the Update guard at apply;
				// PlanOnly proves it no longer causes a premature planning error.
				Config:             unknownUnbindConfig,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				PreConfig: func() {
					updatesBeforeRejectedApply = writes.updates.Load()
					createsBeforeRejectedApply = writes.creates.Load()
				},
				// Once unknown resolves to false, Update rejects the detach before any PUT.
				Config:      unknownFalseUnbindConfig,
				ExpectError: regexp.MustCompile(`Missing explicit VPC unbind`),
			},
			{
				// Once unknown resolves to true with a retained block, the apply-time
				// conflict guard rejects it before any PUT and preserves the binding.
				Config:      unknownTrueConflictConfig,
				ExpectError: regexp.MustCompile(`unbind conflicts with user_vpc`),
			},
			{
				PreConfig: func() {
					if got := writes.updates.Load(); got != updatesBeforeRejectedApply {
						t.Fatalf("rejected unknown-unbind applies changed PAI Update count from %d to %d", updatesBeforeRejectedApply, got)
					}
					if got := writes.creates.Load(); got != createsBeforeRejectedApply+2 {
						t.Fatalf("independent unknown probes changed PAI Create count from %d to %d, want %d", createsBeforeRejectedApply, got, createsBeforeRejectedApply+2)
					}
				},
				// Restore the accepted bound configuration so the post-test
				// destroy runs against a valid configuration.
				Config: testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "final description", "1.0", "alicloud_vswitch.second.id", "eth0", map[string]string{}, nil, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.switch_id", secondSwitchId, "id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// Changing a bound VPC binding without unbinding first is
				// rejected locally with the unbind-first guidance.
				Config:      testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "final description", "1.0", "alicloud_vswitch.default.id", "eth0", map[string]string{}, nil, true),
				ExpectError: regexp.MustCompile(`user_vpc cannot be changed while bound`),
			},
			{
				// unbind=true cannot be combined with a configured user_vpc
				// block: the plan is rejected locally before any API call.
				Config:      testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "final description", "1.0", "alicloud_vswitch.second.id", "eth0", map[string]string{}, boolPointer(true), true),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`unbind conflicts with user_vpc`),
			},
			{
				// Restore the accepted bound configuration so the post-test
				// destroy runs against a valid configuration.
				Config: testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, "final description", "1.0", "alicloud_vswitch.second.id", "eth0", map[string]string{}, nil, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttrPair(resourceId, "user_vpc.switch_id", secondSwitchId, "id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
		},
	})
}

func TestAccAliCloudPaiResourceGroup_unbindUserVpcConflict(t *testing.T) {
	resourceId := "alicloud_pai_resource_group.default"
	name := fmt.Sprintf("tfacc_prgf_%d", tfacctest.RandIntRange(10000, 99999))
	var writes *paiResourceGroupWriteSpy
	var writesBeforeRejectedUpdate int64
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			writes = newPaiResourceGroupWriteSpy(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiResourceGroupDestroy,
		Steps: []resource.TestStep{
			{
				// Initial configuration combining user_vpc with unbind=true is
				// rejected at plan time: Create has no Unbind parameter, so the
				// create path must not accept the combination either.
				Config: paiResourceGroupHTTPProviderConfig + fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q
  unbind              = true

  user_vpc {
    vpc_id            = "vpc-plan-only"
    switch_id         = "vsw-plan-only"
    security_group_id = "sg-plan-only"
  }
}
`, name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`unbind conflicts with user_vpc`),
			},
			{
				PreConfig: func() {
					if got := writes.Total(); got != 0 {
						t.Fatalf("initial rejected plan sent %d PAI Create/Update requests, want 0", got)
					}
				},
				Config: paiResourceGroupHTTPProviderConfig + fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q
  unbind              = true
}
`, name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "unbind", "true"),
				),
			},
			{
				PreConfig: func() {
					if got := writes.Total(); got == 0 {
						t.Fatal("write spy did not observe the successful PAI Create")
					}
				},
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				PreConfig: func() {
					writesBeforeRejectedUpdate = writes.Total()
				},
				// Adding a user_vpc block to an existing unbind=true state is
				// rejected at plan time without an update request.
				Config: paiResourceGroupHTTPProviderConfig + fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q
  unbind              = true

  user_vpc {
    vpc_id            = "vpc-plan-only"
    switch_id         = "vsw-plan-only"
    security_group_id = "sg-plan-only"
  }
}
`, name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`unbind conflicts with user_vpc`),
			},
			{
				PreConfig: func() {
					if got := writes.Total(); got != writesBeforeRejectedUpdate {
						t.Fatalf("rejected update plan changed PAI Create/Update request count from %d to %d", writesBeforeRejectedUpdate, got)
					}
				},
				// Restore the valid configuration so the post-test destroy runs
				// against the accepted state instead of the rejected config.
				Config: paiResourceGroupHTTPProviderConfig + fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q
  unbind              = true
}
`, name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "unbind", "true"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
		},
	})
}

func TestAccAliCloudPaiResourceGroup_versionReplacement(t *testing.T) {
	resourceId := "alicloud_pai_resource_group.default"
	name := fmt.Sprintf("tfacc_prgv_%d", tfacctest.RandIntRange(10000, 99999))
	var idBeforeReplace string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiResourceGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPaiResourceGroupConfigVersion(name, "1.0"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "version", "1.0"),
					testAccCapturePaiResourceGroupID(resourceId, &idBeforeReplace),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// version is ForceNew: changing it replaces the resource group,
				// and the previous identity is removed.
				Config: testAccPaiResourceGroupConfigVersion(name, "2.0"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "version", "2.0"),
					testAccCheckPaiResourceGroupReplaced(resourceId, &idBeforeReplace),
					testAccCapturePaiResourceGroupID(resourceId, &idBeforeReplace),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
			{
				// resource_type and computing_resource_provider are ForceNew:
				// changing both to Lingjun replaces the group and removes the old ID.
				Config: testAccPaiResourceGroupConfigLingjun(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "resource_type", "Lingjun"),
					resource.TestCheckResourceAttr(resourceId, "computing_resource_provider", "Lingjun"),
					testAccCheckPaiResourceGroupReplaced(resourceId, &idBeforeReplace),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
		},
	})
}

func TestAccAliCloudPaiResourceGroup_emptyUserVpcRejected(t *testing.T) {
	name := fmt.Sprintf("tfacc_prge_%d", tfacctest.RandIntRange(10000, 99999))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q

  user_vpc {}
}
`, name),
				ExpectError: regexp.MustCompile(`must be specified when`),
			},
			{
				Config: fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q

  user_vpc {
    vpc_id = "vpc-partial"
  }
}
`, name),
				ExpectError: regexp.MustCompile(`must be specified when`),
			},
			{
				Config: fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q

  user_vpc {
    vpc_id            = ""
    switch_id         = ""
    security_group_id = ""
  }
}
`, name),
				ExpectError: regexp.MustCompile(`string length must be at least 1`),
			},
			{
				Config: fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q

  user_vpc {
    vpc_id            = alicloud_pai_resource_group.unbind_probe.id
    switch_id         = alicloud_pai_resource_group.unbind_probe.id
    security_group_id = alicloud_pai_resource_group.unbind_probe.id
  }
}

resource "alicloud_pai_resource_group" "unbind_probe" {
  resource_group_name = "%s-probe"
  resource_type       = "Ecs"
}
`, name, name),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccAliCloudPaiResourceGroup_invalidEnumRejected(t *testing.T) {
	name := fmt.Sprintf("tfacc_prgi_%d", tfacctest.RandIntRange(10000, 99999))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// version is ForceNew: an out-of-enum value must be rejected at
				// validate time instead of triggering a destroy/create replacement.
				Config: fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q
  version             = "9.9"
}
`, name),
				ExpectError: regexp.MustCompile(`Attribute version value must be one of`),
			},
			{
				Config: fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q

  user_vpc {
    vpc_id            = "vpc-invalid-enum"
    switch_id         = "vsw-invalid-enum"
    security_group_id = "sg-invalid-enum"
    default_route     = "eth2"
  }
}
`, name),
				ExpectError: regexp.MustCompile(`Attribute user_vpc\.default_route value must be one of`),
			},
		},
	})
}

func TestAccAliCloudPaiResourceGroup_createWithUnbindIgnored(t *testing.T) {
	resourceId := "alicloud_pai_resource_group.default"
	name := fmt.Sprintf("tfacc_prgu_%d", tfacctest.RandIntRange(10000, 99999))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiResourceGroupDestroy,
		Steps: []resource.TestStep{
			{
				// CreateResourceGroup has no unbind parameter: a new resource
				// group has no bound VPC, so the configured value is ignored
				// and kept in state without being sent.
				Config: fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q
  unbind              = true
}
`, name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPaiResourceGroupExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "resource_group_name", name),
					resource.TestCheckResourceAttr(resourceId, "unbind", "true"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: paiResourceGroupTestImportIgnore,
			},
		},
	})
}

func boolPointer(value bool) *bool {
	return &value
}

func testAccPaiResourceGroupConfigBasic(name, description string) string {
	return fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q
  description         = %q
}
`, name, description)
}

func testAccPaiResourceGroupConfigBasicNoDescription(name string) string {
	return fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name = %q
}
`, name)
}

func testAccPaiResourceGroupTestFixture(vpcName, roleName string) string {
	return fmt.Sprintf(`
data "alicloud_zones" "default" {
  provider                    = alicloud.https
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  provider   = alicloud.https
  vpc_name   = %q
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  provider     = alicloud.https
  vswitch_name = %q
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_vswitch" "second" {
  provider     = alicloud.https
  vswitch_name = "%s-2"
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 9)
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_security_group" "default" {
  provider            = alicloud.https
  security_group_name = %q
  vpc_id              = alicloud_vpc.default.id
}

resource "alicloud_ram_role" "default" {
  provider    = alicloud.https
  role_name   = %q
  description = "role for pai resource group acceptance test"
  document    = <<DEFINITION
{
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "pai.aliyuncs.com"
        ]
      }
    }
  ],
  "Version": "1"
}
DEFINITION
}

resource "alicloud_ram_role" "second" {
  provider    = alicloud.https
  role_name   = "%s-2"
  description = "second role for pai resource group acceptance test"
  document    = <<DEFINITION
{
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "pai.aliyuncs.com"
        ]
      }
    }
  ],
  "Version": "1"
}
DEFINITION
}

`, vpcName, vpcName, vpcName, vpcName, roleName, roleName)
}

func testAccPaiResourceGroupRenderTags(tags map[string]string) string {
	if tags == nil {
		return ""
	}
	if len(tags) == 0 {
		return "\n  tags = {}"
	}
	keys := make([]string, 0, len(tags))
	for key := range tags {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var builder strings.Builder
	builder.WriteString("\n  tags = {")
	for _, key := range keys {
		fmt.Fprintf(&builder, "\n    %s = %q", key, tags[key])
	}
	builder.WriteString("\n  }")
	return builder.String()
}

func testAccPaiResourceGroupConfigComplete(name, vpcName, roleName, description, version, switchRef, defaultRoute string, tags map[string]string, unbind *bool, withVpc bool) string {
	unbindLine := ""
	if unbind != nil {
		unbindLine = fmt.Sprintf("\n  unbind = %t", *unbind)
	}
	vpcBlock := ""
	if withVpc {
		vpcBlock = fmt.Sprintf(`

  user_vpc {
    vpc_id            = alicloud_vpc.default.id
    switch_id         = %s
    security_group_id = alicloud_security_group.default.id
    default_route     = %q
    role_arn          = alicloud_ram_role.default.arn
  }`, switchRef, defaultRoute)
	}
	return fmt.Sprintf(`%s
resource "alicloud_pai_resource_group" "default" {
  resource_group_name         = %q
  description                 = %q
  resource_type               = "Ecs"
  computing_resource_provider = "Ecs"
  version                     = %q%s%s%s

  timeouts {
    create = "6m"
    read   = "4m"
    update = "3m"
    delete = "8m"
  }
}
`, paiResourceGroupHTTPProviderConfig+paiResourceGroupHTTPSFixtureProviderConfig+testAccPaiResourceGroupTestFixture(vpcName, roleName), name, description, version, vpcBlock, testAccPaiResourceGroupRenderTags(tags), unbindLine)
}

func testAccPaiResourceGroupConfigVersion(name, version string) string {
	return fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name         = %q
  resource_type               = "Ecs"
  computing_resource_provider = "Ecs"
  version                     = %q
}
`, name, version)
}

func testAccPaiResourceGroupConfigLingjun(name string) string {
	return fmt.Sprintf(`
resource "alicloud_pai_resource_group" "default" {
  resource_group_name         = %q
  resource_type               = "Lingjun"
  computing_resource_provider = "Lingjun"
}
`, name)
}

func testAccCapturePaiResourceGroupID(resourceName string, target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("not found: %s", resourceName)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("pai resource group id is empty")
		}
		*target = rs.Primary.ID
		return nil
	}
}

func testAccCheckPaiResourceGroupReplaced(resourceName string, previousID *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("not found: %s", resourceName)
		}
		if *previousID == "" {
			return fmt.Errorf("previous resource group id was not captured")
		}
		if rs.Primary.ID == *previousID {
			return fmt.Errorf("expected a replacement, but the resource group id remained %s", *previousID)
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		if _, err := paistudio.NewService(client).DescribeResourceGroup(context.Background(), *previousID); err != nil {
			if errs.IsProviderNotFound(err) {
				return nil
			}
			return fmt.Errorf("describing replaced resource group %s failed: %s", *previousID, err)
		}
		return fmt.Errorf("replaced resource group %s still exists", *previousID)
	}
}

func testAccCheckPaiResourceGroupExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("not found: %s", resourceName)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("pai resource group id is empty")
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		if _, err := paistudio.NewService(client).DescribeResourceGroup(context.Background(), rs.Primary.ID); err != nil {
			if errs.IsProviderNotFound(err) {
				return fmt.Errorf("pai resource group %s does not exist", rs.Primary.ID)
			}
			return fmt.Errorf("describing pai resource group %s failed: %s", rs.Primary.ID, err)
		}
		return nil
	}
}

func testAccCheckPaiResourceGroupDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_pai_resource_group" {
			continue
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		if _, err := paistudio.NewService(client).DescribeResourceGroup(context.Background(), rs.Primary.ID); err != nil {
			if errs.IsProviderNotFound(err) {
				continue
			}
			return fmt.Errorf("describing pai resource group %s failed: %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("pai resource group %s still exists", rs.Primary.ID)
	}
	return nil
}

func TestUnitImportStateRejectsEmptyID(t *testing.T) {
	ctx := context.Background()
	resource := paistudio.NewResourceGroupResource()
	schemaResp := frameworkresource.SchemaResponse{}
	resource.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("unexpected schema diagnostics: %v", schemaResp.Diagnostics)
	}
	importer, ok := resource.(frameworkresource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement ResourceWithImportState")
	}
	for _, id := range []string{"", "   ", "\t"} {
		resp := frameworkresource.ImportStateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
		importer.ImportState(ctx, frameworkresource.ImportStateRequest{ID: id}, &resp)
		if !resp.Diagnostics.HasError() {
			t.Fatalf("expected a diagnostic for import id %q", id)
		}
	}
}
