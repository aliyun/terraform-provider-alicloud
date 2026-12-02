package alicloud

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/hashicorp/terraform-plugin-sdk/helper/resource"
)

const (
	threatDetectionServiceLinkedRoleId     = "alicloud_threat_detection_service_linked_role.default"
	threatDetectionServiceLinkedRoleMssp   = "AliyunServiceRoleForAntiRansomwareMssp"
	threatDetectionServiceLinkedRoleOssMfd = "AliyunServiceRoleForOssMfd"
)

var aliCloudThreatDetectionServiceLinkedRoleMap = map[string]string{
	"role_status": CHECKSET,
}

func threatDetectionServiceLinkedRoleTestCheck() (*resourceAttrCheck, func(map[string]string) resource.TestCheckFunc) {
	var v map[string]interface{}
	ra := resourceAttrInit(threatDetectionServiceLinkedRoleId, aliCloudThreatDetectionServiceLinkedRoleMap)
	rc := resourceCheckInitWithDescribeMethod(threatDetectionServiceLinkedRoleId, &v, func() interface{} {
		return &ThreatDetectionServiceV2{testAccProvider.Meta().(*connectivity.AliyunClient)}
	}, "DescribeThreatDetectionServiceLinkedRole")
	rac := resourceAttrCheckInit(rc, ra)
	return rac, rac.resourceAttrMapUpdateSet()
}

func TestAccAliCloudThreatDetectionServiceLinkedRole_basic(t *testing.T) {
	rac, testAccCheck := threatDetectionServiceLinkedRoleTestCheck()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		IDRefreshName: threatDetectionServiceLinkedRoleId,
		Providers:     testAccProviders,
		CheckDestroy:  rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: threatDetectionServiceLinkedRoleConfig(threatDetectionServiceLinkedRoleOssMfd),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_linked_role": threatDetectionServiceLinkedRoleOssMfd,
					}),
				),
			},
			{
				ResourceName:      threatDetectionServiceLinkedRoleId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudThreatDetectionServiceLinkedRole_replace(t *testing.T) {
	rac, testAccCheck := threatDetectionServiceLinkedRoleTestCheck()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		IDRefreshName: threatDetectionServiceLinkedRoleId,
		Providers:     testAccProviders,
		CheckDestroy:  rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: threatDetectionServiceLinkedRoleConfig(threatDetectionServiceLinkedRoleOssMfd),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_linked_role": threatDetectionServiceLinkedRoleOssMfd,
					}),
				),
			},
			{
				Config: threatDetectionServiceLinkedRoleConfig(threatDetectionServiceLinkedRoleMssp),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_linked_role": threatDetectionServiceLinkedRoleMssp,
					}),
				),
			},
			{
				ResourceName:      threatDetectionServiceLinkedRoleId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudThreatDetectionServiceLinkedRole_alreadyExists(t *testing.T) {
	rac, testAccCheck := threatDetectionServiceLinkedRoleTestCheck()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		IDRefreshName: threatDetectionServiceLinkedRoleId,
		Providers:     testAccProviders,
		CheckDestroy:  rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: threatDetectionServiceLinkedRoleConfig(threatDetectionServiceLinkedRoleMssp),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_linked_role": threatDetectionServiceLinkedRoleMssp,
					}),
				),
			},
			{
				Config:      threatDetectionServiceLinkedRoleDuplicateConfig(threatDetectionServiceLinkedRoleMssp),
				ExpectError: regexp.MustCompile("already exists, import it with: terraform import alicloud_threat_detection_service_linked_role"),
			},
		},
	})
}

func threatDetectionServiceLinkedRoleConfig(roleName string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_service_linked_role" "default" {
  service_linked_role = "%s"
}
`, roleName)
}

func threatDetectionServiceLinkedRoleDuplicateConfig(roleName string) string {
	return threatDetectionServiceLinkedRoleConfig(roleName) + fmt.Sprintf(`
resource "alicloud_threat_detection_service_linked_role" "duplicate" {
  service_linked_role = "%s"
}
`, roleName)
}

func TestUnitThreatDetectionServiceLinkedRoleDeletionMessage(t *testing.T) {
	const roleName = "AliyunServiceRoleForSas"

	cases := []struct {
		name         string
		deletionTask map[string]interface{}
		expected     string
		prefix       string
	}{
		{
			name: "api message and usages are both reported",
			deletionTask: map[string]interface{}{
				"Reason": map[string]interface{}{
					"Message": "Service-Linked Role cannot be deleted as it is in use by hdr.aliyuncs.com.",
					"RoleUsages": map[string]interface{}{
						"RoleUsage": []interface{}{
							map[string]interface{}{
								"Resources": map[string]interface{}{
									"Resource": []interface{}{"acs:hdr::1511928242963727:sitepair/s-000h0y6kld0zwk8l"},
								},
							},
						},
					},
				},
			},
			expected: "Service-Linked Role cannot be deleted as it is in use by hdr.aliyuncs.com. (still used by: acs:hdr::1511928242963727:sitepair/s-000h0y6kld0zwk8l)",
		},
		{
			name: "api message is returned verbatim when no usage is listed",
			deletionTask: map[string]interface{}{
				"Reason": map[string]interface{}{
					"Message": "Service-Linked Role cannot be deleted as it is in use by sas.aliyuncs.com.",
				},
			},
			expected: "Service-Linked Role cannot be deleted as it is in use by sas.aliyuncs.com.",
		},
		{
			name: "message is not treated as a format string",
			deletionTask: map[string]interface{}{
				"Reason": map[string]interface{}{
					"Message": "delete failed: 100% of the request was rejected (%s)",
				},
			},
			expected: "delete failed: 100% of the request was rejected (%s)",
		},
		{
			name: "usages are reported when the api message is missing",
			deletionTask: map[string]interface{}{
				"Reason": map[string]interface{}{
					"RoleUsages": map[string]interface{}{
						"RoleUsage": map[string]interface{}{
							"Resources": map[string]interface{}{
								"Resource": "acs:sas::1511928242963727:instance/i-1",
							},
						},
					},
				},
			},
			expected: "the service linked role AliyunServiceRoleForSas cannot be deleted because it is still used by acs:sas::1511928242963727:instance/i-1",
		},
		{
			name:         "task without reason falls back to the raw response",
			deletionTask: map[string]interface{}{"Status": "FAILED"},
			prefix:       "Resource AliyunServiceRoleForSas failed to reach target status. Last response:",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual := serviceLinkedRoleDeletionMessage(roleName, c.deletionTask)
			if c.prefix != "" {
				if !strings.HasPrefix(actual, c.prefix) {
					t.Fatalf("expected prefix %q, got %q", c.prefix, actual)
				}
				return
			}
			if actual != c.expected {
				t.Fatalf("expected %q, got %q", c.expected, actual)
			}
		})
	}
}

func TestUnitThreatDetectionServiceLinkedRoleDeletionUsages(t *testing.T) {
	cases := []struct {
		name         string
		deletionTask map[string]interface{}
		expected     []string
	}{
		{
			name: "failed deletion task reports the resources still using the role",
			deletionTask: map[string]interface{}{
				"Status": "FAILED",
				"Reason": map[string]interface{}{
					"Message": "Service-Linked Role cannot be deleted as it is in use by hdr.aliyuncs.com.",
					"RoleUsages": map[string]interface{}{
						"RoleUsage": []interface{}{
							map[string]interface{}{
								"Region": "global",
								"Resources": map[string]interface{}{
									"Resource": []interface{}{
										"acs:hdr::1511928242963727:sitepair/s-000h0y6kld0zwk8l",
									},
								},
							},
						},
					},
				},
			},
			expected: []string{"acs:hdr::1511928242963727:sitepair/s-000h0y6kld0zwk8l"},
		},
		{
			name: "multiple usages keep the order returned by the api",
			deletionTask: map[string]interface{}{
				"Status": "FAILED",
				"Reason": map[string]interface{}{
					"RoleUsages": map[string]interface{}{
						"RoleUsage": []interface{}{
							map[string]interface{}{
								"Region": "ap-southeast-1",
								"Resources": map[string]interface{}{
									"Resource": []interface{}{
										"acs:sas::1511928242963727:instance/i-1",
										"acs:sas::1511928242963727:instance/i-2",
									},
								},
							},
							map[string]interface{}{
								"Region": "cn-hangzhou",
								"Resources": map[string]interface{}{
									"Resource": []interface{}{
										"acs:sas::1511928242963727:instance/i-3",
									},
								},
							},
						},
					},
				},
			},
			expected: []string{
				"acs:sas::1511928242963727:instance/i-1",
				"acs:sas::1511928242963727:instance/i-2",
				"acs:sas::1511928242963727:instance/i-3",
			},
		},
		{
			name: "single usage and single resource collapsed into objects",
			deletionTask: map[string]interface{}{
				"Status": "FAILED",
				"Reason": map[string]interface{}{
					"RoleUsages": map[string]interface{}{
						"RoleUsage": map[string]interface{}{
							"Region": "ap-southeast-1",
							"Resources": map[string]interface{}{
								"Resource": "acs:sas::1511928242963727:instance/i-1",
							},
						},
					},
				},
			},
			expected: []string{"acs:sas::1511928242963727:instance/i-1"},
		},
		{
			name: "successful deletion task carries no reason",
			deletionTask: map[string]interface{}{
				"Status": "SUCCEEDED",
				"Reason": nil,
			},
			expected: nil,
		},
		{
			name:         "empty deletion task",
			deletionTask: map[string]interface{}{},
			expected:     nil,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual := serviceLinkedRoleDeletionUsages(c.deletionTask)
			if len(actual) != len(c.expected) {
				t.Fatalf("expected %v, got %v", c.expected, actual)
			}
			for i := range c.expected {
				if actual[i] != c.expected[i] {
					t.Fatalf("expected %v, got %v", c.expected, actual)
				}
			}
		})
	}
}
