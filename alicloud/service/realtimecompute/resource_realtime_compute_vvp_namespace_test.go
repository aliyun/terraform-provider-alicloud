package realtimecompute_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	fwproviderschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	ossservice "github.com/aliyun/terraform-provider-alicloud/alicloud/service/oss"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/realtimecompute"
	vpcservice "github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpc"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudRealtimeComputeVvpNamespace_basic0(t *testing.T) {
	resourceId := "alicloud_realtime_compute_vvp_namespace.default"
	// Pin Hangzhou instead of inheriting the worker default region: it is the region the
	// product's own VvpInstance test targets and where this lifecycle is known to provision.
	region := "cn-hangzhou"
	if err := os.Setenv("ALICLOUD_REGION", region); err != nil {
		t.Fatalf("setting ALICLOUD_REGION failed: %s", err)
	}
	if zone := os.Getenv("ALICLOUD_ZONE"); zone != "" {
		t.Logf("using the zone from ALICLOUD_ZONE: %s", zone)
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	// The Flink workspace and namespace names, and the OSS bucket derived from them, only accept
	// lowercase letters, digits and hyphens (foasconsole CreateInstance/CreateNamespace and OSS
	// bucket naming rules), so these tests keep the lowercase tf-testacc prefix instead of
	// emitting names the product rejects.
	name := fmt.Sprintf("tf-testacc%srtcns%d", strings.ReplaceAll(region, "-", ""), rand)
	namespace := fmt.Sprintf("tf-testacc-ns-%d", rand)
	namespaceHa := fmt.Sprintf("tf-testacc-ns-ha-%d", rand)
	namespaceMissingSpec := fmt.Sprintf("tf-testacc-ns-missing-%d", rand)
	zone := realtimeComputeTestZone(region)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccRealtimeComputeVvpRequireExplicitSharedNetwork(t, region, zone)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRealtimeComputeVvpNamespaceFixtureDestroy(false),
		Steps: []resource.TestStep{
			{
				// The first step creates the target Namespace with its required parent workspace.
				// The minimal configuration omits ha and uses explicit timeouts: the created namespace
				// must still come back with the service default (false on a single-zone workspace), and
				// the local timeouts block must be accepted without a per-apply change.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceMinimal0(name, namespace, zone, 8, 32, 2, 8),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_realtime_compute_vvp_instance.default", "id"),
					testAccRealtimeComputeVvpCheckDefaultNamespace(name, 4, 16),
					resource.TestCheckResourceAttr(resourceId, "namespace", namespace),
					resource.TestCheckResourceAttr(resourceId, "ha", "false"),
					resource.TestCheckResourceAttrSet(resourceId, "instance_id"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttrSet(resourceId, "gmt_create"),
					resource.TestCheckResourceAttrSet(resourceId, "gmt_modified"),
					resource.TestCheckResourceAttr(resourceId, "resource_used.#", "1"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_used.0.cpu"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_used.0.cu"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_used.0.memory_gb"),
					testAccRealtimeComputeVvpCheckNoTags(resourceId),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "8"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.memory_gb", "8"),
				),
			},
			{
				// Import right after the create must reproduce the created state.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceMinimal0(name, namespace, zone, 8, 32, 2, 8),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "namespace", namespace),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "8"),
				),
			},
			{
				// Import right after re-applying the same configuration must still match.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Growing the namespace is the supported update. A successful shrink is not
				// covered: ModifyNamespaceSpecV2 rejects a target below the sum of the namespace's
				// resource queues (903099), and that rejected shrink is asserted later in this test
				// as the negative case.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceMinimal0(name, namespace, zone, 8, 32, 3, 12),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "3"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "12"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.cpu", "3"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.memory_gb", "12"),
				),
			},
			{
				// Import right after the grow must reproduce the updated state.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// resource_spec is Optional+Computed and updatable. Removing it from an existing
				// configuration must keep the specification already in state: the PreApply check
				// proves the plan is a no-op (no replacement and no resize request) before anything
				// is applied, and the following import must reproduce the retained 3/12 spec.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceMinimal0WithoutSpec(name, namespace, zone, 8, 32, "30m"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "3"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "12"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.cpu", "3"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.memory_gb", "12"),
				),
			},
			{
				// Import right after removing resource_spec must still reproduce the retained state.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changing only the local update timeout must preserve the omitted Optional+Computed
				// specification instead of planning it as unknown and rejecting the apply.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceMinimal0WithoutSpec(name, namespace, zone, 8, 32, "31m"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "timeouts.update", "31m"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "3"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "12"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.cpu", "3"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.memory_gb", "12"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Shrinking below the capacity the namespace's resource queues already use is
				// rejected by the product, so the update is asserted as a negative case rather
				// than dropped: 903099 is the expected, identifiable error.
				Config:      testAccAliCloudRealtimeComputeVvpNamespaceMinimal0(name, namespace, zone, 8, 32, 2, 8),
				ExpectError: regexp.MustCompile("903099"),
			},
			{
				// An HA namespace needs HA capacity on the parent workspace. The workspace this fixture
				// creates is non-HA (the provider's workspace resource cannot provision HA capacity), so
				// the product refuses the create with 903100. Asserting that refusal keeps the ha=true
				// path exercised and pins the prerequisite instead of pretending the lifecycle ran.
				Config:      testAccAliCloudRealtimeComputeVvpNamespaceHa0(name, namespace, namespaceHa, zone, 8, 32),
				ExpectError: regexp.MustCompile("903100"),
			},
			{
				// A new Namespace without resource_spec reaches the product instead of being rejected by
				// Provider-side plan validation. The product has returned both 903038 for an invalid zero
				// allocation and 903074 with "resourceSpec can not be null" for this same omission; keep
				// both precise responses distinct from removing the attribute later, which retains state.
				Config:      testAccAliCloudRealtimeComputeVvpNamespaceMissingSpec0(name, namespace, namespaceMissingSpec, zone, 8, 32),
				ExpectError: regexp.MustCompile(`903038|903074[\s\S]*resourceSpec can not be null`),
			},
		},
	})
}

func TestAccAliCloudRealtimeComputeVvpNamespace_complete(t *testing.T) {
	resourceId := "alicloud_realtime_compute_vvp_namespace.default"
	region := "cn-hangzhou"
	if err := os.Setenv("ALICLOUD_REGION", region); err != nil {
		t.Fatalf("setting ALICLOUD_REGION failed: %s", err)
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srtcnscomplete%d", strings.ReplaceAll(region, "-", ""), rand)
	namespace := fmt.Sprintf("tf-testacc-ns-complete-%d", rand)
	zone := realtimeComputeTestZone(region)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccRealtimeComputeVvpRequireExplicitSharedNetwork(t, region, zone)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRealtimeComputeVvpNamespaceFixtureDestroy(false),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceComplete0(name, namespace, zone, 8, 32, 2, 8),
				Check: resource.ComposeTestCheckFunc(
					testAccRealtimeComputeVvpCheckDefaultNamespace(name, 4, 16),
					resource.TestCheckResourceAttr(resourceId, "namespace", namespace),
					resource.TestCheckResourceAttr(resourceId, "ha", "false"),
					resource.TestCheckResourceAttrSet(resourceId, "instance_id"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttrSet(resourceId, "gmt_create"),
					resource.TestCheckResourceAttrSet(resourceId, "gmt_modified"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "8"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.memory_gb", "8"),
					resource.TestCheckResourceAttr(resourceId, "resource_used.#", "1"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_used.0.cpu"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_used.0.cu"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_used.0.memory_gb"),
					testAccRealtimeComputeVvpCheckNoTags(resourceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceComplete0(name, namespace, zone, 8, 32, 3, 12),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "ha", "false"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "3"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "12"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.cpu", "3"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.memory_gb", "12"),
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

// TestAccAliCloudRealtimeComputeVvpNamespace_ha0 covers the positive HA lifecycle: the namespace
// is created with ha = true, read back, imported, replaced when ha flips to false and replaced
// again when it flips back. The provider's workspace resource cannot buy HA capacity and the
// product refuses HA on a pay-as-you-go X86 workspace (903100), so this test consumes a
// pre-provisioned cross-zone workspace instead of creating one; see
// testAccRealtimeComputeVvpRequireHaWorkspace for how it is located.
func TestAccAliCloudRealtimeComputeVvpNamespace_ha0(t *testing.T) {
	// This case reads a pre-provisioned workspace before resource.Test builds its steps, so it has
	// to honour the TF_ACC gate itself: without it a plain `go test` run would touch the cloud
	// instead of skipping like the other acceptance cases.
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests are skipped unless TF_ACC is set")
	}
	resourceId := "alicloud_realtime_compute_vvp_namespace.ha"
	region := "cn-hangzhou"
	if err := os.Setenv("ALICLOUD_REGION", region); err != nil {
		t.Fatalf("setting ALICLOUD_REGION failed: %s", err)
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	namespace := fmt.Sprintf("tf-testacc-ha-ns-%d", rand)
	// A test step's config is a plain string, so the workspace has to be resolved before the
	// TestCase is built; PreCheck is too late for that.
	acctest.PreCheck(t)
	instanceId := testAccRealtimeComputeVvpRequireHaWorkspace(t)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRealtimeComputeVvpNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				// The default namespace of the workspace keeps its own CU, so the HA namespace is
				// sized to the remaining cross-zone capacity.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceOnHaWorkspace(instanceId, namespace, true, 1, 4),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "instance_id", instanceId),
					resource.TestCheckResourceAttr(resourceId, "namespace", namespace),
					resource.TestCheckResourceAttr(resourceId, "ha", "true"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "4"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Re-applying the same configuration must not plan a change.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceOnHaWorkspace(instanceId, namespace, true, 1, 4),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "ha", "true"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "1"),
				),
			},
			{
				// Every successful create or update configuration is followed by its own import
				// comparison, including this no-op re-apply.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// ha is immutable at the product: changing it has to replace the namespace, which
				// frees the cross-zone CU before the non-HA namespace takes the single-zone CU.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceOnHaWorkspace(instanceId, namespace, false, 1, 4),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "ha", "false"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "1"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The reverse direction is the same replacement: false back to true re-acquires the
				// cross-zone CU.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceOnHaWorkspace(instanceId, namespace, true, 1, 4),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "ha", "true"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "1"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// ha is Optional+Computed and only forces replacement when it is configured. Dropping
				// it from the configuration must keep the value already in state (true) without a
				// replacement or any other diff. The PreApply check proves the plan is a no-op before
				// anything is applied: state assertions and the post-apply empty plan would also pass
				// if the provider replaced the namespace and then converged on the same values.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceOnHaWorkspaceWithoutHa(instanceId, namespace, 1, 4),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "ha", "true"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "1"),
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

func TestAccAliCloudRealtimeComputeVvpNamespace_prepaid0(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests are skipped unless TF_ACC is set")
	}
	acctest.PreCheck(t)
	acctest.PreCheckPrePaidResources(t)
	resourceId := "alicloud_realtime_compute_vvp_namespace.ha"
	region := "cn-hangzhou"
	if err := os.Setenv("ALICLOUD_REGION", region); err != nil {
		t.Fatalf("setting ALICLOUD_REGION failed: %s", err)
	}
	instanceId := testAccRealtimeComputeVvpRequireHaWorkspace(t)
	rand := tfacctest.RandIntRange(10000, 99999)
	namespace := fmt.Sprintf("tf-testacc-prepaid-ns-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckPrePaidResources(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRealtimeComputeVvpNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceOnHaWorkspace(instanceId, namespace, false, 1, 4),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "instance_id", instanceId),
					resource.TestCheckResourceAttr(resourceId, "namespace", namespace),
					resource.TestCheckResourceAttr(resourceId, "ha", "false"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "4"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.0.cpu", "1"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.0.memory_gb", "4"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.#", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceOnHaWorkspace(instanceId, namespace, false, 2, 8),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "8"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.0.memory_gb", "8"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.#", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceOnHaWorkspace(instanceId, namespace, false, 2, 8),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.#", "0"),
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

// TestAccAliCloudRealtimeComputeVvpNamespace_intl0 covers the international site (ap-southeast-1):
// it prepares the workspace, creates the namespace 2/8, re-applies the same configuration for an
// empty plan and destroys. The CU grow, import and 903099 negative case stay in basic0.
func TestAccAliCloudRealtimeComputeVvpNamespace_intl0(t *testing.T) {
	resourceId := "alicloud_realtime_compute_vvp_namespace.default"
	region := "ap-southeast-1"
	if err := os.Setenv("ALICLOUD_REGION", region); err != nil {
		t.Fatalf("setting ALICLOUD_REGION failed: %s", err)
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srtcnsintl%d", strings.ReplaceAll(region, "-", ""), rand)
	namespace := fmt.Sprintf("tf-testacc-ns-intl-%d", rand)
	zone := realtimeComputeTestZone(region)
	var instanceId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRealtimeComputeVvpNamespaceFixtureDestroy(true),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceBasic0(name, "", zone, 4, 16, 0, 0),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_realtime_compute_vvp_instance.default", "id"),
					testAccRealtimeComputeVvpCaptureInstanceId(&instanceId),
				),
			},
			{
				PreConfig: func() {
					if err := testAccRealtimeComputeVvpPurchaseCapacity(instanceId, 8, 32); err != nil {
						t.Fatalf("purchasing capacity for %s failed: %s", instanceId, err)
					}
				},
				Config: testAccAliCloudRealtimeComputeVvpNamespaceBasic0(name, namespace, zone, 8, 32, 2, 8),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "namespace", namespace),
					resource.TestCheckResourceAttr(resourceId, "ha", "false"),
					resource.TestCheckResourceAttrSet(resourceId, "instance_id"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "8"),
				),
			},
			{
				// Import right after the create must reproduce the created state.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Second apply of the same configuration: the plan must be empty.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceBasic0(name, namespace, zone, 8, 32, 2, 8),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "8"),
				),
			},
			{
				// Import right after re-applying the same configuration must still match.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudRealtimeComputeVvpNamespace_intlAccount repeats the ap-southeast-1 lifecycle,
// import and cleanup with the dedicated international identity selected by the managed account-site
// helper. The helper maps ALICLOUD_INTL_* credentials, including an optional STS token, onto the
// provider environment for the entire test. The case runs alone because selection mutates process
// environment and restores it when the test ends.
func TestAccAliCloudRealtimeComputeVvpNamespace_intlAccount(t *testing.T) {
	// resource.Test enforces the TF_ACC opt-in only once it runs, which is after the account
	// preflight below. Gate first so a plain `go test` never issues signed cloud requests just
	// because the dedicated credentials happen to be present.
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
	ak := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY"))
	sk := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY"))
	securityToken := strings.TrimSpace(os.Getenv("ALICLOUD_SECURITY_TOKEN"))
	region := "ap-southeast-1"
	// Selection has already installed the chosen key pair and optional STS token and cleared
	// fallback profiles before any provider or SDK client is built. Keep the region in the
	// environment so no credential-bearing provider block is rendered.
	t.Setenv("ALICLOUD_REGION", region)

	accountId := testAccRealtimeComputeVvpIntlAccountIdentity(t, region, ak, sk, securityToken)

	resourceId := "alicloud_realtime_compute_vvp_namespace.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srtcnsintlacct%d", strings.ReplaceAll(region, "-", ""), rand)
	namespace := fmt.Sprintf("tf-testacc-ns-intl-acct-%d", rand)
	zone := realtimeComputeTestZone(region)
	var instanceId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRealtimeComputeVvpNamespaceFixtureDestroy(true),
		Steps: []resource.TestStep{
			{
				// Plan-only first: the provider is configured without creating anything, so the
				// identity assertion proves the configured client is the dedicated account before
				// a single paid resource exists.
				Config:             testAccAliCloudRealtimeComputeVvpNamespaceBasic0(name, "", zone, 4, 16, 0, 0),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					testAccRealtimeComputeVvpProviderIdentity(accountId),
				),
			},
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceBasic0(name, "", zone, 4, 16, 0, 0),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_realtime_compute_vvp_instance.default", "id"),
					testAccRealtimeComputeVvpCaptureInstanceId(&instanceId),
				),
			},
			{
				PreConfig: func() {
					if err := testAccRealtimeComputeVvpPurchaseCapacity(instanceId, 8, 32); err != nil {
						t.Fatalf("purchasing capacity for %s failed: %s", instanceId, err)
					}
				},
				Config: testAccAliCloudRealtimeComputeVvpNamespaceBasic0(name, namespace, zone, 8, 32, 2, 8),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "namespace", namespace),
					resource.TestCheckResourceAttr(resourceId, "ha", "false"),
					resource.TestCheckResourceAttrSet(resourceId, "instance_id"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "8"),
				),
			},
			{
				// Import right after the create must reproduce the created state.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Second apply of the same configuration: the plan must be empty.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceBasic0(name, namespace, zone, 8, 32, 2, 8),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "8"),
				),
			},
			{
				// Import right after re-applying the same configuration must still match.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudRealtimeComputeVvpNamespace_default0 adopts the namespace a workspace creates on
// its own (the default namespace) and adjusts its CU through this resource: import, grow, read
// back, then require an empty second plan. It answers the actual business question — changing the
// CU of the default namespace — instead of only reading the default's initial spec.
func TestAccAliCloudRealtimeComputeVvpNamespace_default0(t *testing.T) {
	resourceId := "alicloud_realtime_compute_vvp_namespace.default"
	region := "cn-hangzhou"
	if err := os.Setenv("ALICLOUD_REGION", region); err != nil {
		t.Fatalf("setting ALICLOUD_REGION failed: %s", err)
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svvpnsdefault%d", strings.ReplaceAll(region, "-", ""), rand)
	zone := realtimeComputeTestZone(region)
	defaultNamespace := fmt.Sprintf("%s-default", name)
	var instanceId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccRealtimeComputeVvpRequireSharedNetwork(t, region, zone)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRealtimeComputeVvpNamespaceFixtureDestroy(false),
		Steps: []resource.TestStep{
			{
				// The workspace is created alone first, so its own default namespace is the
				// pre-existing object this test adopts instead of one Terraform created.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, "", zone, 4, 16, 0, 0),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_realtime_compute_vvp_instance.default", "id"),
					testAccRealtimeComputeVvpCaptureInstanceId(&instanceId),
					testAccRealtimeComputeVvpCheckDefaultNamespace(name, 4, 16),
				),
			},
			{
				// The workspace already holds 4/16 in its default namespace, so buying 8/32 first
				// leaves capacity for the default to grow into.
				PreConfig: func() {
					if err := testAccRealtimeComputeVvpPurchaseCapacity(instanceId, 16, 64); err != nil {
						t.Fatalf("purchasing capacity for %s failed: %s", instanceId, err)
					}
				},
				Config:            testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, defaultNamespace, zone, 16, 64, 8, 32),
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: false,
				// Keep the imported default in state so the next step grows it in place instead of
				// trying to create a namespace that already exists.
				ImportStatePersist: true,
				ImportStateIdFunc: func(*terraform.State) (string, error) {
					return fmt.Sprintf("%s:%s", instanceId, defaultNamespace), nil
				},
			},
			{
				// Pin the value the product actually holds before growing: the workspace expansion
				// bought 8/32 for the workspace, but the default namespace still owns 4/16. Reading
				// the API here is what makes the later "8/32" assertion prove that
				// ModifyNamespaceSpecV2 really grew this namespace instead of the import arriving
				// already grown.
				Config:             testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, defaultNamespace, zone, 16, 64, 8, 32),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					testAccRealtimeComputeVvpCheckNamespaceSpec(&instanceId, defaultNamespace, 4, 16),
				),
			},
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, defaultNamespace, zone, 16, 64, 8, 32),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "namespace", defaultNamespace),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "8"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "32"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.cpu", "8"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.memory_gb", "32"),
				),
			},
			{
				// Import right after the grow must reproduce the updated state; every attribute this
				// resource tracks is returned by DescribeNamespaces, so the comparison needs no
				// ignore list.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Re-applying the same configuration must produce an empty plan.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, defaultNamespace, zone, 16, 64, 8, 32),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "8"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "32"),
				),
			},
			{
				// Import right after re-applying the same configuration must still match.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the namespace while it is the workspace's last one must fail with the
				// product's 903054 refusal and must NOT be reported as a successful delete.
				Config:      testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, "", zone, 16, 64, 0, 0),
				ExpectError: regexp.MustCompile("903054|last namespace"),
			},
			{
				// The failed delete must have kept the resource in state: the same configuration plans
				// empty, which it could not do if the previous step had dropped the state entry.
				Config:   testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, defaultNamespace, zone, 16, 64, 8, 32),
				PlanOnly: true,
			},
			{
				// Terraform can only delete a namespace that is not the last one, and the destroy at
				// the end of this test has to succeed. Add one untracked namespace through the API
				// (it goes away with the workspace) so the managed default namespace is no longer the
				// workspace's last valid one when Terraform deletes it.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, defaultNamespace, zone, 16, 64, 8, 32),
				Check: resource.ComposeTestCheckFunc(
					testAccRealtimeComputeVvpCreateSideNamespace(&instanceId, fmt.Sprintf("%s-extra", name), 2, 8),
				),
			},
			{
				// Import right after the final successful configuration must still match. The side
				// namespace only exists outside Terraform, so the comparison covers the managed
				// default namespace exactly as the previous step left it.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudRealtimeComputeVvpNamespace_documentExample0(t *testing.T) {
	resourceId := "alicloud_realtime_compute_vvp_namespace.default"
	workspaceId := "alicloud_realtime_compute_vvp_instance.default"
	region := "ap-southeast-1"
	if err := os.Setenv("ALICLOUD_REGION", region); err != nil {
		t.Fatalf("setting ALICLOUD_REGION failed: %s", err)
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srtcnsdoc%d", strings.ReplaceAll(region, "-", ""), rand)
	namespace := "terraform-example-ns"
	zone := realtimeComputeTestZone(region)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRealtimeComputeVvpNamespaceFixtureDestroy(true),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceBasic0(name, "", zone, 4, 16, 0, 0),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(workspaceId, "resource_spec.0.cpu", "4"),
					resource.TestCheckResourceAttr(workspaceId, "resource_spec.0.memory_gb", "16"),
					testAccRealtimeComputeVvpCheckDefaultNamespace(name, 4, 16),
				),
			},
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceBasic0(name, namespace, zone, 8, 32, 2, 8),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(workspaceId, "resource_spec.0.cpu", "8"),
					resource.TestCheckResourceAttr(workspaceId, "resource_spec.0.memory_gb", "32"),
					resource.TestCheckResourceAttrPair(resourceId, "instance_id", workspaceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "namespace", namespace),
					resource.TestCheckResourceAttr(resourceId, "ha", "false"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.memory_gb", "8"),
					resource.TestCheckResourceAttr(resourceId, "elastic_resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(resourceId, "guaranteed_resource_spec.#", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceBasic0(name, namespace, zone, 8, 32, 2, 8),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(workspaceId, "resource_spec.0.cpu", "8"),
					resource.TestCheckResourceAttr(resourceId, "resource_spec.0.cpu", "2"),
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

// TestAccAliCloudRealtimeComputeVvpNamespace_validation0 covers the plan-time input rules: an
// invalid cpu/memory ratio, an explicitly empty resource_spec and a null resource_spec element must
// be rejected while planning (no cloud resource is created), while omitting resource_spec
// altogether or leaving its values unknown must still plan.
func TestAccAliCloudRealtimeComputeVvpNamespace_validation0(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:             testAccAliCloudRealtimeComputeVvpNamespaceNameOnly("a"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config:      testAccAliCloudRealtimeComputeVvpNamespaceNameOnly("Demo"),
				ExpectError: regexp.MustCompile("namespace must"),
			},
			{
				Config:      testAccAliCloudRealtimeComputeVvpNamespaceNameOnly("1demo"),
				ExpectError: regexp.MustCompile("namespace must"),
			},
			{
				Config:      testAccAliCloudRealtimeComputeVvpNamespaceNameOnly("demo_test"),
				ExpectError: regexp.MustCompile("namespace must"),
			},
			{
				Config:      testAccAliCloudRealtimeComputeVvpNamespaceNameOnly("demo-"),
				ExpectError: regexp.MustCompile("namespace must"),
			},
			{
				Config:      testAccAliCloudRealtimeComputeVvpNamespaceNameOnly("demo:extra"),
				ExpectError: regexp.MustCompile("namespace must"),
			},
			{
				Config:      testAccAliCloudRealtimeComputeVvpNamespaceSpecOnly("2", "9"),
				ExpectError: regexp.MustCompile("memory_gb must be 4 times"),
			},
			{
				Config:             testAccAliCloudRealtimeComputeVvpNamespaceSpecOnly("2", "8"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config:      testAccAliCloudRealtimeComputeVvpNamespaceSpecEmpty(),
				ExpectError: regexp.MustCompile("at least 1"),
			},
			{
				// [null] satisfies SizeAtLeast(1) but carries no cpu/memory_gb; the serializer would
				// skip the element and send the request without a spec, so it is rejected at plan time.
				Config:      testAccAliCloudRealtimeComputeVvpNamespaceSpecNullElement(),
				ExpectError: regexp.MustCompile(`resource_spec\[0\] is null`),
			},
			{
				// Values that are unknown at plan time are deferred to apply time, not rejected.
				Config:             testAccAliCloudRealtimeComputeVvpNamespaceSpecUnknown(),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config:             testAccAliCloudRealtimeComputeVvpNamespaceSpecOmitted(),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// testAccRealtimeComputeVvpCaptureInstanceId records the workspace id so a later step's
// PreConfig can buy capacity for it before the namespace is planned.
func testAccRealtimeComputeVvpCaptureInstanceId(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_realtime_compute_vvp_instance.default"]
		if !ok {
			return fmt.Errorf("cannot find alicloud_realtime_compute_vvp_instance.default in state")
		}
		*target = rs.Primary.ID
		return nil
	}
}

// testAccRealtimeComputeVvpCheckNamespaceSpec reads one namespace straight from the API and
// asserts its allocated CU, so a test can prove what the product holds independently of the
// Terraform state the provider writes.
func testAccRealtimeComputeVvpCheckNamespaceSpec(instanceId *string, namespace string, cpu, memoryGb int) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if *instanceId == "" {
			return fmt.Errorf("workspace id was not captured before checking namespace %s", namespace)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		object, err := realtimecompute.DescribeVvpNamespace(client, fmt.Sprintf("%s:%s", *instanceId, namespace))
		if err != nil {
			return fmt.Errorf("describing namespace %s failed: %s", namespace, err)
		}
		if object == nil {
			return fmt.Errorf("namespace %s does not exist", namespace)
		}
		spec, _ := object["ResourceSpec"].(map[string]interface{})
		if spec == nil {
			return fmt.Errorf("namespace %s has no ResourceSpec: %v", namespace, object)
		}
		if got := fmt.Sprint(spec["Cpu"]); got != fmt.Sprint(cpu) {
			return fmt.Errorf("namespace %s cpu = %s, expected %d", namespace, got, cpu)
		}
		if got := fmt.Sprint(spec["MemoryGB"]); got != fmt.Sprint(memoryGb) {
			return fmt.Errorf("namespace %s memory_gb = %s, expected %d", namespace, got, memoryGb)
		}
		return nil
	}
}

// testAccRealtimeComputeVvpCreateSideNamespace creates one namespace straight through the API,
// outside Terraform state. The product refuses to delete a workspace's last namespace (903054), so
// this untracked namespace keeps the managed default namespace deletable during teardown; it is
// removed together with the workspace.
func testAccRealtimeComputeVvpCreateSideNamespace(instanceId *string, namespace string, cpu, memoryGb int) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if *instanceId == "" {
			return fmt.Errorf("workspace id was not captured before creating namespace %s", namespace)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		specJSON, err := json.Marshal(map[string]int{"Cpu": cpu, "MemoryGB": memoryGb})
		if err != nil {
			return fmt.Errorf("encoding the side namespace spec %d/%d failed: %s", cpu, memoryGb, err)
		}
		request := map[string]interface{}{
			"Region":       client.RegionId,
			"InstanceId":   *instanceId,
			"Namespace":    namespace,
			"ResourceSpec": string(specJSON),
		}
		if _, err := client.RpcPost("foasconsole", "2021-10-28", "CreateNamespace", nil, request, true); err != nil {
			return fmt.Errorf("creating side namespace %s failed: %s", namespace, err)
		}
		// The product only counts a namespace as valid once it is usable, so wait for SUCCESS
		// before the teardown starts relying on it.
		deadline := time.Now().Add(5 * time.Minute)
		for {
			object, err := realtimecompute.DescribeVvpNamespace(client, fmt.Sprintf("%s:%s", *instanceId, namespace))
			if err == nil && object != nil && fmt.Sprint(object["Status"]) == "SUCCESS" {
				return nil
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("side namespace %s did not reach SUCCESS: last error %v", namespace, err)
			}
			time.Sleep(10 * time.Second)
		}
	}
}

// testAccRealtimeComputeVvpCheckDefaultNamespace asserts the fact behind "the default namespace
// CU equals the workspace ceiling": creating the workspace also creates its default namespace,
// which takes the whole purchased spec — so adjusting that namespace is exactly what this
// resource is for. The default namespace is named after the workspace (not after the instance
// id), and it appears shortly after the workspace turns RUNNING, so the check polls the read
// path this resource uses instead of assuming one request-time name.
func testAccRealtimeComputeVvpCheckDefaultNamespace(workspaceName string, cpu, memoryGb int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_realtime_compute_vvp_instance.default"]
		if !ok {
			return fmt.Errorf("cannot find alicloud_realtime_compute_vvp_instance.default in state")
		}
		instanceId := rs.Primary.ID
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		candidates := []string{
			fmt.Sprintf("%s-default", workspaceName),
			fmt.Sprintf("%s-default-ha", workspaceName),
		}
		deadline := time.Now().Add(5 * time.Minute)
		for {
			for _, name := range candidates {
				object, err := realtimecompute.DescribeVvpNamespace(client, fmt.Sprintf("%s:%s", instanceId, name))
				if err != nil {
					return fmt.Errorf("describing the default namespace %s failed: %s", name, err)
				}
				if object == nil {
					continue
				}
				spec, _ := object["ResourceSpec"].(map[string]interface{})
				if spec == nil {
					return fmt.Errorf("default namespace %s has no ResourceSpec: %v", name, object)
				}
				if got := fmt.Sprint(spec["Cpu"]); got != fmt.Sprint(cpu) {
					return fmt.Errorf("default namespace %s cpu = %s, expected %d", name, got, cpu)
				}
				if got := fmt.Sprint(spec["MemoryGB"]); got != fmt.Sprint(memoryGb) {
					return fmt.Errorf("default namespace %s memory_gb = %s, expected %d", name, got, memoryGb)
				}
				return nil
			}
			if time.Now().After(deadline) {
				listed, listErr := testAccRealtimeComputeVvpListNamespaces(client, instanceId)
				return fmt.Errorf("workspace %s (name %s) did not get a default namespace named any of %v; namespaces listed by the API: %v (list error: %v)",
					instanceId, workspaceName, candidates, listed, listErr)
			}
			time.Sleep(10 * time.Second)
		}
	}
}

// testAccRealtimeComputeVvpListNamespaces lists the namespace names of a workspace. It is only
// used to explain a failed default-namespace assertion, so a failing call is reported, not fatal.
func testAccRealtimeComputeVvpListNamespaces(client *connectivity.AliyunClient, instanceId string) ([]string, error) {
	response, err := client.RpcGet("foasconsole", "2021-10-28", "DescribeNamespaces", map[string]interface{}{
		"Region":     client.RegionId,
		"InstanceId": instanceId,
	}, nil)
	if err != nil {
		return nil, err
	}
	names := []string{}
	if items, ok := response["Namespaces"].([]interface{}); ok {
		for _, item := range items {
			namespace, _ := item.(map[string]interface{})
			if name, ok := namespace["Namespace"].(string); ok {
				names = append(names, name)
			}
		}
	}
	return names, nil
}

// testAccRealtimeComputeVvpPurchaseCapacity buys additional pay-as-you-go capacity for the
// workspace and waits until DescribeInstances reports it.
func testAccRealtimeComputeVvpPurchaseCapacity(instanceId string, cpu, memoryGb int) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	region := client.RegionId
	// ModifyInstanceSpec declares ResourceSpec with the json style, so it has to be sent as
	// an encoded object instead of the dotted parameters used by the flat RPC calls.
	resourceSpec, err := json.Marshal(map[string]int{"Cpu": cpu, "MemoryGB": memoryGb})
	if err != nil {
		return fmt.Errorf("encoding the capacity spec %d/%d failed: %s", cpu, memoryGb, err)
	}
	request := map[string]interface{}{
		"Region":       region,
		"InstanceId":   instanceId,
		"ResourceSpec": string(resourceSpec),
	}
	if _, err := client.RpcPost("foasconsole", "2021-10-28", "ModifyInstanceSpec", nil, request, true); err != nil {
		return fmt.Errorf("buying %d/%d failed: %s", cpu, memoryGb, err)
	}

	deadline := time.Now().Add(10 * time.Minute)
	var lastResponse map[string]interface{}
	var lastErr error
	for {
		response, err := client.RpcGet("foasconsole", "2021-10-28", "DescribeInstances",
			map[string]interface{}{"Region": region, "InstanceId": instanceId}, nil)
		lastResponse, lastErr = response, err
		if err == nil {
			if instances, ok := response["Instances"].([]interface{}); ok && len(instances) == 1 {
				instance, _ := instances[0].(map[string]interface{})
				spec, _ := instance["ResourceSpec"].(map[string]interface{})
				if spec != nil &&
					fmt.Sprint(spec["Cpu"]) == fmt.Sprint(cpu) &&
					fmt.Sprint(spec["MemoryGB"]) == fmt.Sprint(memoryGb) &&
					fmt.Sprint(instance["ClusterStatus"]) == "RUNNING" {
					return nil
				}
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("waiting for the capacity to become %d/%d: last response %v, last error %v",
				cpu, memoryGb, lastResponse, lastErr)
		}
		time.Sleep(10 * time.Second)
	}
}

// testAccRealtimeComputeVvpHaWorkspacePrefix names the cross-zone workspace the positive HA
// lifecycle consumes. It is provisioned out of band because neither the provider's workspace
// resource nor a pay-as-you-go X86 workspace can carry the cross-zone capacity the product
// requires for ha = true.
const testAccRealtimeComputeVvpHaWorkspacePrefix = "tf-acc-vvp-ha-ns"

// testAccRealtimeComputeVvpRequireHaWorkspace resolves that workspace from the account the test
// runs in. PreCheck runs before any Terraform command, so the shared provider has not been
// configured yet and Meta() is nil; configure it once from the environment to read the listing.
func testAccRealtimeComputeVvpRequireHaWorkspace(t *testing.T) string {
	t.Helper()
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"region": "cn-hangzhou"})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring the provider for the HA workspace lookup failed: %v", diagnostics)
		}
	}
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	response, err := client.RpcGet("foasconsole", "2021-10-28", "DescribeInstances",
		map[string]interface{}{"Region": "cn-hangzhou", "PageSize": 100}, nil)
	if err != nil {
		t.Fatalf("listing the workspaces for the HA lifecycle failed: %s", err)
	}
	raw, ok := response["Instances"]
	if !ok {
		t.Fatalf("listing the workspaces for the HA lifecycle returned no Instances collection")
	}
	if raw == nil {
		t.Fatalf("listing the workspaces for the HA lifecycle returned a null Instances collection")
	}
	instances, ok := raw.([]interface{})
	if !ok {
		t.Fatalf("listing the workspaces for the HA lifecycle returned Instances of type %T", raw)
	}
	for _, item := range instances {
		instance, _ := item.(map[string]interface{})
		if !strings.HasPrefix(fmt.Sprint(instance["InstanceName"]), testAccRealtimeComputeVvpHaWorkspacePrefix) {
			continue
		}
		if fmt.Sprint(instance["ChargeType"]) != "PRE" || fmt.Sprint(instance["ClusterStatus"]) != "RUNNING" {
			continue
		}
		haSpec, _ := instance["HaResourceSpec"].(map[string]interface{})
		if haSpec == nil || fmt.Sprint(haSpec["Cpu"]) == "0" {
			continue
		}
		instanceId := fmt.Sprint(instance["InstanceId"])
		t.Logf("HA lifecycle uses the pre-provisioned cross-zone workspace %s", instanceId)
		return instanceId
	}
	t.Skipf("no running PRE cross-zone workspace named %q* is available; the HA lifecycle needs one and never creates it", testAccRealtimeComputeVvpHaWorkspacePrefix)
	return ""
}

// testAccAliCloudRealtimeComputeVvpNamespaceOnHaWorkspace renders a namespace against an existing
// workspace, so the lifecycle can flip ha without provisioning another workspace.
func testAccAliCloudRealtimeComputeVvpNamespaceOnHaWorkspace(instanceId, namespace string, ha bool, cpu, memoryGb int) string {
	return fmt.Sprintf(`
resource "alicloud_realtime_compute_vvp_namespace" "ha" {
  instance_id = %q
  namespace   = %q
  ha          = %t

  resource_spec = [
    {
      cpu       = %d
      memory_gb = %d
    }
  ]
}`, instanceId, namespace, ha, cpu, memoryGb)
}

// testAccAliCloudRealtimeComputeVvpNamespaceOnHaWorkspaceWithoutHa renders the HA-workspace
// configuration with the optional ha argument omitted, so a test can prove that dropping it from the
// configuration preserves the value already in state.
func testAccAliCloudRealtimeComputeVvpNamespaceOnHaWorkspaceWithoutHa(instanceId, namespace string, cpu, memoryGb int) string {
	return fmt.Sprintf(`
resource "alicloud_realtime_compute_vvp_namespace" "ha" {
  instance_id = %q
  namespace   = %q

  resource_spec = [
    {
      cpu       = %d
      memory_gb = %d
    }
  ]
}`, instanceId, namespace, cpu, memoryGb)
}

// realtimeComputeTestZone returns a zone expression usable in HCL. Realtime Compute accepts
// only a subset of a region's zones and alicloud_zones has no filter for this product, so
// known regions use a verified zone while other regions fall back to the first VSwitch zone.
func realtimeComputeTestZone(region string) string {
	if zone := os.Getenv("ALICLOUD_ZONE"); zone != "" {
		return fmt.Sprintf("%q", zone)
	}
	switch region {
	case "cn-beijing":
		return `"cn-beijing-f"`
	case "cn-hangzhou":
		return `"cn-hangzhou-i"`
	case "ap-southeast-1":
		// DescribeSupportedZones reports ap-southeast-1b/1c; the first one is pinned so
		// the lifecycle does not depend on the zone data source ordering.
		return `"ap-southeast-1b"`
	}
	return "data.alicloud_zones.default.zones.0.id"
}

// testAccCheckRealtimeComputeVvpNamespaceFixtureDestroy verifies every object owned by a namespace
// fixture: the target, its workspace and the self-created OSS bucket, plus the VPC and VSwitch only
// when the fixture created them. Shared-VPC fixtures pass false so their borrowed network is only
// read by Terraform and is never expected to be destroyed. The HA/prepaid fixtures do not use this
// helper because their PRE/HA workspace is borrowed too.
func testAccCheckRealtimeComputeVvpNamespaceFixtureDestroy(withOwnedNetwork bool) resource.TestCheckFunc {
	var bucketObject oss.GetBucketInfoResult
	bucketCheck := acctest.ResourceCheckInit("alicloud_oss_bucket.default", &bucketObject, func() interface{} {
		return ossservice.NewOssService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	})
	checks := []resource.TestCheckFunc{
		testAccCheckRealtimeComputeVvpNamespaceDestroy,
		testAccCheckRealtimeComputeVvpDefaultWorkspaceDestroy,
		bucketCheck.CheckResourceDestroy(),
	}
	if withOwnedNetwork {
		var vpcObject, vswitchObject map[string]interface{}
		vpcCheck := acctest.ResourceCheckInit("alicloud_vpc.default", &vpcObject, func() interface{} {
			return vpcservice.NewVpcService(acctest.Provider.Meta().(*connectivity.AliyunClient))
		})
		vswitchCheck := acctest.ResourceCheckInit("alicloud_vswitch.default", &vswitchObject, func() interface{} {
			return vpcservice.NewVpcService(acctest.Provider.Meta().(*connectivity.AliyunClient))
		})
		checks = append(checks, vswitchCheck.CheckResourceDestroy(), vpcCheck.CheckResourceDestroy())
	}
	return resource.ComposeTestCheckFunc(checks...)
}

// testAccCheckRealtimeComputeVvpDefaultWorkspaceDestroy verifies cleanup for every workspace owned
// by a fixture. In the default-namespace test, one namespace is first created outside Terraform
// state, so the managed default is no longer the workspace's last valid one and Terraform really
// deletes it (DeleteNamespace + gone wait); that side namespace is then removed together with the
// workspace. Checking the workspace is gone therefore retains the strict side-namespace cleanup
// assertion instead of treating a standalone namespace deletion as sufficient.
func testAccCheckRealtimeComputeVvpDefaultWorkspaceDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_realtime_compute_vvp_instance" {
			continue
		}
		if err := testAccRealtimeComputeVvpWaitWorkspaceGone(client, rs.Primary.ID, 10*time.Second, 5*time.Minute); err != nil {
			return err
		}
	}
	return nil
}

// testAccRealtimeComputeVvpWaitWorkspaceGone polls DescribeInstances until the workspace is
// definitively gone. Only a decoded empty Instances collection or an explicit not-found error
// proves absence: an omitted, null or mistyped collection is an unreadable response, and reading it
// as "deleted" would let the destroy check pass while the workspace, and every namespace it owns
// including ones created outside state, still exists. Other errors keep the bounded wait.
func testAccRealtimeComputeVvpWaitWorkspaceGone(client *connectivity.AliyunClient, instanceId string, interval, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for {
		response, err := client.RpcGet("foasconsole", "2021-10-28", "DescribeInstances",
			map[string]interface{}{"Region": client.RegionId, "InstanceId": instanceId}, nil)
		lastErr = err
		if err != nil {
			if errs.NotFoundError(err) {
				return nil
			}
		} else {
			absent, decodeErr := testAccRealtimeComputeVvpInstancesAbsent(response)
			if decodeErr != nil {
				return fmt.Errorf("cannot tell whether workspace %s is gone after destroy: %w", instanceId, decodeErr)
			}
			if absent {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("workspace %s still exists after destroy: last error %v", instanceId, lastErr)
		}
		time.Sleep(interval)
	}
}

// testAccRealtimeComputeVvpInstancesAbsent reports whether a DescribeInstances response proves the
// workspace no longer exists. The response schema is not published in the API metadata, so an
// omitted, null or mistyped Instances field is treated as unreadable instead of empty; only an
// explicitly decoded array is accepted, and an empty array is a legal empty collection.
func testAccRealtimeComputeVvpInstancesAbsent(response map[string]interface{}) (bool, error) {
	if response == nil {
		return false, fmt.Errorf("DescribeInstances returned an empty response")
	}
	raw, ok := response["Instances"]
	if !ok {
		return false, fmt.Errorf("DescribeInstances response does not contain Instances")
	}
	if raw == nil {
		return false, fmt.Errorf("DescribeInstances response Instances is null")
	}
	items, ok := raw.([]interface{})
	if !ok {
		return false, fmt.Errorf("DescribeInstances response Instances has unexpected type %T", raw)
	}
	return len(items) == 0, nil
}

func testAccCheckRealtimeComputeVvpNamespaceDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_realtime_compute_vvp_namespace" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		object, err := realtimecompute.DescribeVvpNamespace(client, rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("describing namespace %s failed: %s", rs.Primary.ID, err)
		}
		if object != nil {
			return fmt.Errorf("namespace %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

// testAccRealtimeComputeVvpIntlAccountIdentity verifies the selected international identity and
// Realtime Compute reachability before the lifecycle spends anything. It supports both long-term
// keys and STS credentials. Only the account tail and workspace count are logged.
func testAccRealtimeComputeVvpIntlAccountIdentity(t *testing.T, region, ak, sk, securityToken string) string {
	t.Helper()
	var client *sdk.Client
	var err error
	if securityToken != "" {
		client, err = sdk.NewClientWithStsToken(region, ak, sk, securityToken)
	} else {
		client, err = sdk.NewClientWithAccessKey(region, ak, sk)
	}
	if err != nil {
		t.Fatalf("building the STS client for the international test account failed: %s", err)
	}
	identity, err := testAccRealtimeComputeVvpIntlCall(client, requests.POST, "Sts", "2015-04-01", "sts."+region+".aliyuncs.com", "GetCallerIdentity", nil)
	if err != nil {
		t.Fatalf("Sts GetCallerIdentity with the international test account failed: %s", err)
	}
	accountId := strings.TrimSpace(fmt.Sprint(identity["AccountId"]))
	if accountId == "" || accountId == "<nil>" {
		t.Fatalf("Sts GetCallerIdentity returned no AccountId for the international test account")
	}
	tail := accountId
	if len(tail) > 4 {
		tail = tail[len(tail)-4:]
	}
	t.Logf("international test account identity verified via Sts GetCallerIdentity (account tail %s)", tail)

	// Read-only product probe for the region the lifecycle runs in: reachability plus how many
	// workspaces the account already holds there.
	instances, err := testAccRealtimeComputeVvpIntlCall(client, requests.GET, "foasconsole", "2021-10-28", "foasconsole.aliyuncs.com", "DescribeInstances", map[string]string{"Region": region})
	if err != nil {
		t.Fatalf("DescribeInstances in %s with the international test account failed: %s", region, err)
	}
	count := 0
	if items, ok := instances["Instances"].([]interface{}); ok {
		count = len(items)
	}
	t.Logf("Realtime Compute answered in %s; the account currently holds %d workspace(s) there", region, count)
	return accountId
}

// testAccRealtimeComputeVvpIntlCall issues one signed common request with the dedicated
// credentials, so the preflight never falls back to the ambient account. The HTTP method follows
// the action: GetCallerIdentity accepts POST while foasconsole DescribeInstances is GET-only.
func testAccRealtimeComputeVvpIntlCall(client *sdk.Client, method, product, version, domain, action string, params map[string]string) (map[string]interface{}, error) {
	request := requests.NewCommonRequest()
	request.Method = method
	request.Scheme = "https"
	request.Domain = domain
	request.Version = version
	request.Product = product
	request.ApiName = action
	for key, value := range params {
		request.QueryParams[key] = value
	}
	request.TransToAcsRequest()

	response, err := client.ProcessCommonRequest(request)
	if err != nil {
		return nil, err
	}
	result := make(map[string]interface{})
	_ = json.Unmarshal([]byte(response.GetHttpContentString()), &result)
	if !response.IsSuccess() {
		return nil, fmt.Errorf("%s failed with %v %v", action, result["Code"], result["Message"])
	}
	return result, nil
}

// testAccRealtimeComputeVvpProviderIdentity proves the configured provider client is the same
// account the preflight verified, so the HCL resources, reads, import and CheckDestroy all run on
// that account instead of only the environment having been rewritten.
func testAccRealtimeComputeVvpProviderIdentity(expectedAccountId string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		identity, err := client.GetCallerIdentity()
		if err != nil {
			return fmt.Errorf("reading the configured provider caller identity failed: %s", err)
		}
		if identity.AccountId != expectedAccountId {
			return fmt.Errorf("the configured provider account does not match the dedicated international test account")
		}
		return nil
	}
}

const (
	testAccRealtimeComputeVvpSharedVpcEnv     = "ALICLOUD_REALTIME_COMPUTE_TEST_VPC_ID"
	testAccRealtimeComputeVvpSharedVSwitchEnv = "ALICLOUD_REALTIME_COMPUTE_TEST_VSWITCH_ID"
)

func testAccRealtimeComputeVvpSharedNetworkClient(ctx context.Context, region string) (*connectivity.AliyunClient, error) {
	provider := sdkv2.Provider()
	raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"region": region})
	if diagnostics := provider.Configure(ctx, raw); diagnostics.HasError() {
		return nil, fmt.Errorf("provider configuration failed: %v", diagnostics)
	}
	client, ok := provider.Meta().(*connectivity.AliyunClient)
	if !ok {
		return nil, fmt.Errorf("provider configuration returned unexpected client type %T", provider.Meta())
	}
	return client, nil
}

// testAccRealtimeComputeVvpRequireSharedNetwork validates the borrowed network before a paid
// workspace is created. Explicit IDs take precedence; otherwise the account's default network is
// discovered without relying on a custom VPC name. The selected IDs are passed as Terraform input
// variables, while the VPC and VSwitch themselves remain outside Terraform ownership.
func testAccRealtimeComputeVvpRequireSharedNetwork(t *testing.T, region, zoneExpression string) {
	t.Helper()
	zoneId := strings.Trim(zoneExpression, `"`)
	if zoneId == "" || strings.Contains(zoneId, "data.") {
		t.Fatalf("the shared-network precheck needs an explicit zone, got HCL expression %q", zoneExpression)
	}
	client, err := testAccRealtimeComputeVvpSharedNetworkClient(context.Background(), region)
	if err != nil {
		t.Fatalf("configuring the provider for the shared-network lookup failed: %s", err)
	}
	call := func(action string, request map[string]interface{}) map[string]interface{} {
		response, err := client.RpcPost("Vpc", "2016-04-28", action, nil, request, true)
		if err != nil {
			t.Fatalf("%s for the shared-network precheck failed: %s", action, err)
		}
		return response
	}

	vpcId := strings.TrimSpace(os.Getenv(testAccRealtimeComputeVvpSharedVpcEnv))
	vswitchId := strings.TrimSpace(os.Getenv(testAccRealtimeComputeVvpSharedVSwitchEnv))
	if (vpcId == "") != (vswitchId == "") {
		t.Fatalf("set both %s and %s to borrow a specific network, or leave both unset to discover the default network", testAccRealtimeComputeVvpSharedVpcEnv, testAccRealtimeComputeVvpSharedVSwitchEnv)
	}
	if vpcId == "" {
		response := call("DescribeVpcs", map[string]interface{}{
			"RegionId": region, "IsDefault": true, "PageNumber": 1, "PageSize": 50,
		})
		rows, err := testAccRealtimeComputeVvpNetworkRows(response, "Vpcs", "Vpc")
		if err != nil {
			t.Fatalf("reading the default VPC list failed: %s", err)
		}
		matches := make([]map[string]interface{}, 0, 1)
		for _, row := range rows {
			if fmt.Sprint(row["IsDefault"]) == "true" && fmt.Sprint(row["Status"]) == "Available" && strings.TrimSpace(fmt.Sprint(row["VpcId"])) != "" {
				matches = append(matches, row)
			}
		}
		if len(matches) != 1 {
			t.Fatalf("expected exactly one available default VPC in %s, found %d; set %s and %s explicitly", region, len(matches), testAccRealtimeComputeVvpSharedVpcEnv, testAccRealtimeComputeVvpSharedVSwitchEnv)
		}
		vpcId = fmt.Sprint(matches[0]["VpcId"])
	}

	vpc := call("DescribeVpcAttribute", map[string]interface{}{"RegionId": region, "VpcId": vpcId})
	if fmt.Sprint(vpc["VpcId"]) != vpcId || fmt.Sprint(vpc["RegionId"]) != region || fmt.Sprint(vpc["Status"]) != "Available" {
		t.Fatalf("shared VPC %s must be available in %s; DescribeVpcAttribute returned id=%q region=%q status=%q", vpcId, region, fmt.Sprint(vpc["VpcId"]), fmt.Sprint(vpc["RegionId"]), fmt.Sprint(vpc["Status"]))
	}

	if vswitchId == "" {
		response := call("DescribeVSwitches", map[string]interface{}{
			"RegionId": region, "VpcId": vpcId, "ZoneId": zoneId, "IsDefault": true, "PageNumber": 1, "PageSize": 50,
		})
		rows, err := testAccRealtimeComputeVvpNetworkRows(response, "VSwitches", "VSwitch")
		if err != nil {
			t.Fatalf("reading the default VSwitch list failed: %s", err)
		}
		matches := make([]map[string]interface{}, 0, 1)
		for _, row := range rows {
			if fmt.Sprint(row["IsDefault"]) == "true" && fmt.Sprint(row["Status"]) == "Available" &&
				fmt.Sprint(row["VpcId"]) == vpcId && fmt.Sprint(row["ZoneId"]) == zoneId && strings.TrimSpace(fmt.Sprint(row["VSwitchId"])) != "" {
				matches = append(matches, row)
			}
		}
		if len(matches) != 1 {
			t.Fatalf("expected exactly one available default VSwitch for VPC %s in zone %s, found %d; set %s and %s explicitly", vpcId, zoneId, len(matches), testAccRealtimeComputeVvpSharedVpcEnv, testAccRealtimeComputeVvpSharedVSwitchEnv)
		}
		vswitchId = fmt.Sprint(matches[0]["VSwitchId"])
	}

	vswitch := call("DescribeVSwitchAttributes", map[string]interface{}{"RegionId": region, "VSwitchId": vswitchId})
	if fmt.Sprint(vswitch["VSwitchId"]) != vswitchId || fmt.Sprint(vswitch["VpcId"]) != vpcId ||
		fmt.Sprint(vswitch["ZoneId"]) != zoneId || fmt.Sprint(vswitch["Status"]) != "Available" {
		t.Fatalf("shared VSwitch %s must be available in VPC %s and zone %s; DescribeVSwitchAttributes returned id=%q vpc=%q zone=%q status=%q",
			vswitchId, vpcId, zoneId, fmt.Sprint(vswitch["VSwitchId"]), fmt.Sprint(vswitch["VpcId"]), fmt.Sprint(vswitch["ZoneId"]), fmt.Sprint(vswitch["Status"]))
	}
	t.Setenv("TF_VAR_realtime_compute_test_vpc_id", vpcId)
	t.Setenv("TF_VAR_realtime_compute_test_vswitch_id", vswitchId)
	t.Logf("shared-network precheck selected VPC %s and VSwitch %s in %s", vpcId, vswitchId, zoneId)
}

func testAccRealtimeComputeVvpRequireExplicitSharedNetwork(t *testing.T, region, zoneExpression string) {
	t.Helper()
	testAccRealtimeComputeVvpRequireSharedNetwork(t, region, zoneExpression)
	vpcId := strings.TrimSpace(os.Getenv("TF_VAR_realtime_compute_test_vpc_id"))
	vswitchId := strings.TrimSpace(os.Getenv("TF_VAR_realtime_compute_test_vswitch_id"))
	if vpcId == "" || vswitchId == "" {
		t.Fatal("shared-network discovery did not export both validated IDs")
	}
	t.Setenv(testAccRealtimeComputeVvpSharedVpcEnv, vpcId)
	t.Setenv(testAccRealtimeComputeVvpSharedVSwitchEnv, vswitchId)
	t.Setenv("TF_VAR_realtime_compute_test_vpc_id", "")
	t.Setenv("TF_VAR_realtime_compute_test_vswitch_id", "")
	testAccRealtimeComputeVvpRequireSharedNetwork(t, region, zoneExpression)
	if os.Getenv("TF_VAR_realtime_compute_test_vpc_id") != vpcId ||
		os.Getenv("TF_VAR_realtime_compute_test_vswitch_id") != vswitchId {
		t.Fatal("explicit shared-network validation changed the selected IDs")
	}
}

func testAccRealtimeComputeVvpNetworkRows(response map[string]interface{}, collection, row string) ([]map[string]interface{}, error) {
	container, ok := response[collection].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("response field %s has unexpected type %T", collection, response[collection])
	}
	items, ok := container[row].([]interface{})
	if !ok {
		return nil, fmt.Errorf("response field %s.%s has unexpected type %T", collection, row, container[row])
	}
	rows := make([]map[string]interface{}, 0, len(items))
	for index, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("response item %s.%s[%d] has unexpected type %T", collection, row, index, item)
		}
		rows = append(rows, object)
	}
	return rows, nil
}

func TestUnitRealtimeComputeVvpSharedNetworkClientIgnoresStaleGlobalProvider(t *testing.T) {
	previousMeta := acctest.Provider.Meta()
	staleClient := &connectivity.AliyunClient{RegionId: "ap-southeast-1"}
	acctest.Provider.SetMeta(staleClient)
	t.Cleanup(func() { acctest.Provider.SetMeta(previousMeta) })

	for name, value := range map[string]string{
		"ALICLOUD_ACCESS_KEY":               "unit-test-access-key",
		"ALICLOUD_SECRET_KEY":               "unit-test-secret-key",
		"ALICLOUD_SKIP_REGION_VALIDATION":   "true",
		"ALIBABA_CLOUD_ACCOUNT_TYPE":        "Domestic",
		"ALICLOUD_PROFILE":                  "",
		"ALIBABA_CLOUD_PROFILE":             "",
		"ALICLOUD_SHARED_CREDENTIALS_FILE":  "",
		"ALIBABA_CLOUD_CREDENTIALS_FILE":    "",
		"ALICLOUD_ECS_ROLE_NAME":            "",
		"ALIBABA_CLOUD_ECS_ROLE_NAME":       "",
		"ALICLOUD_ASSUME_ROLE_ARN":          "",
		"ALIBABA_CLOUD_ROLE_ARN":            "",
		"ALICLOUD_ASSUME_ROLE_SESSION_NAME": "",
		"ALIBABA_CLOUD_ROLE_SESSION_NAME":   "",
	} {
		t.Setenv(name, value)
	}

	client, err := testAccRealtimeComputeVvpSharedNetworkClient(context.Background(), "cn-hangzhou")
	if err != nil {
		t.Fatalf("configuring an isolated shared-network client failed: %s", err)
	}
	if client == staleClient {
		t.Fatal("shared-network client reused the stale global provider client")
	}
	if client.RegionId != "cn-hangzhou" {
		t.Fatalf("shared-network client region = %q, want cn-hangzhou", client.RegionId)
	}
	if acctest.Provider.Meta() != staleClient {
		t.Fatal("shared-network client configuration changed the unrelated global provider")
	}
}

func TestUnitRealtimeComputeVvpSharedNetworkFixturesUseValidatedInputs(t *testing.T) {
	configs := map[string]string{
		"namespace fixture": testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0("tf-testacc-shared", "", `"cn-hangzhou-i"`, 4, 16, 0, 0),
		"workspace fixture": testAccAliCloudRealtimeComputeVvpNamespaceSharedVpcWorkspace("tf-testacc-shared", `"cn-hangzhou-i"`, 4, 16),
	}
	for name, config := range configs {
		t.Run(name, func(t *testing.T) {
			for _, forbidden := range []string{"default-NODELETING", "ids.0", "one(data.alicloud_vpcs.shared.ids)"} {
				if strings.Contains(config, forbidden) {
					t.Fatalf("shared fixture still contains account-specific or unchecked selection %q", forbidden)
				}
			}
			for _, required := range []string{
				`variable "realtime_compute_test_vpc_id"`,
				`variable "realtime_compute_test_vswitch_id"`,
				`shared_vpc_id     = var.realtime_compute_test_vpc_id`,
				`shared_vswitch_id = var.realtime_compute_test_vswitch_id`,
				`vpc_id            = local.shared_vpc_id`,
				`vswitch_ids       = [local.shared_vswitch_id]`,
			} {
				if !strings.Contains(config, required) {
					t.Fatalf("shared fixture does not contain validated input wiring %q", required)
				}
			}
		})
	}
}

// testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0 keeps the namespace fixtures inside the
// account's shared default VPC instead of creating a new one per run. The ACC account sits at its
// VPC quota and this resource has no VPC behaviour to verify, so reusing the shared network keeps
// the test focused and avoids failing on QuotaExceeded.Vpc before any namespace code runs.
func testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, namespace, zone string, instanceCpu, instanceMemoryGb, cpu, memoryGb int) string {
	namespaceBlock := ""
	if namespace != "" {
		namespaceBlock = fmt.Sprintf(`
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = alicloud_realtime_compute_vvp_instance.default.id
  namespace   = %q
  ha          = false

  resource_spec = [
    {
      cpu       = %d
      memory_gb = %d
    }
  ]
}`, namespace, cpu, memoryGb)
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

variable "realtime_compute_test_vpc_id" {
  type = string
}

variable "realtime_compute_test_vswitch_id" {
  type = string
}

locals {
  shared_vpc_id     = var.realtime_compute_test_vpc_id
  shared_vswitch_id = var.realtime_compute_test_vswitch_id
}

resource "alicloud_oss_bucket" "default" {
  bucket = var.name
}

resource "alicloud_realtime_compute_vvp_instance" "default" {
  storage {
    oss {
      bucket = alicloud_oss_bucket.default.bucket
    }
  }
  vvp_instance_name = var.name
  vpc_id            = local.shared_vpc_id
  zone_id           = %s
  vswitch_ids       = [local.shared_vswitch_id]
  payment_type      = "PayAsYouGo"

  resource_spec {
    cpu       = %d
    memory_gb = %d
  }
}
%s
`, name, zone, instanceCpu, instanceMemoryGb, namespaceBlock)
}

func testAccAliCloudRealtimeComputeVvpNamespaceBasic0(name, namespace, zone string, instanceCpu, instanceMemoryGb, cpu, memoryGb int) string {
	namespaceBlock := ""
	if namespace != "" {
		namespaceBlock = fmt.Sprintf(`
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = alicloud_realtime_compute_vvp_instance.default.id
  namespace   = %q
  ha          = false

  resource_spec = [
    {
      cpu       = %d
      memory_gb = %d
    }
  ]
}`, namespace, cpu, memoryGb)
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/21"
  zone_id      = %s
  vswitch_name = var.name
}

resource "alicloud_oss_bucket" "default" {
  bucket = var.name
}

resource "alicloud_realtime_compute_vvp_instance" "default" {
  storage {
    oss {
      bucket = alicloud_oss_bucket.default.bucket
    }
  }
  vvp_instance_name = var.name
  vpc_id            = alicloud_vpc.default.id
  zone_id           = %s
  vswitch_ids       = [alicloud_vswitch.default.id]
  payment_type      = "PayAsYouGo"

  resource_spec {
    cpu       = %d
    memory_gb = %d
  }
}
%s
`, name, zone, zone, instanceCpu, instanceMemoryGb, namespaceBlock)
}

// The three helpers below only exercise plan-time validation: the namespace never reaches the API,
// so no cloud resource is created for them.
func testAccAliCloudRealtimeComputeVvpNamespaceSpecOnly(cpu, memoryGb string) string {
	return fmt.Sprintf(`
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = "f-example-instance"
  namespace   = "tf-example-ns"

  resource_spec = [
    {
      cpu       = %s
      memory_gb = %s
    }
  ]
}`, cpu, memoryGb)
}

func testAccAliCloudRealtimeComputeVvpNamespaceNameOnly(namespace string) string {
	return fmt.Sprintf(`
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = "f-example-instance"
  namespace   = %q

  resource_spec = [
    {
      cpu       = 1
      memory_gb = 4
    }
  ]
}`, namespace)
}

func testAccAliCloudRealtimeComputeVvpNamespaceSpecEmpty() string {
	return `
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = "f-example-instance"
  namespace   = "tf-example-ns"

  resource_spec = []
}`
}

func testAccAliCloudRealtimeComputeVvpNamespaceSpecNullElement() string {
	return `
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = "f-example-instance"
  namespace   = "tf-example-ns"

  resource_spec = [null]
}`
}

// testAccAliCloudRealtimeComputeVvpNamespaceSpecUnknown keeps the cpu/memory_gb pair unknown at
// plan time by deriving it from a resource that does not exist yet, so the plan-time validator has
// to defer the ratio check to apply time instead of rejecting the configuration.
func testAccAliCloudRealtimeComputeVvpNamespaceSpecUnknown() string {
	return `
resource "alicloud_oss_bucket" "default" {
  bucket = "tf-example-vvp-ns-unknown"
}

resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = "f-example-instance"
  namespace   = "tf-example-ns"

  resource_spec = [
    {
      cpu       = length(alicloud_oss_bucket.default.id)
      memory_gb = 4 * length(alicloud_oss_bucket.default.id)
    }
  ]
}`
}

func testAccAliCloudRealtimeComputeVvpNamespaceSpecOmitted() string {
	return `
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = "f-example-instance"
  namespace   = "tf-example-ns"
}`
}

// testAccAliCloudRealtimeComputeVvpNamespaceMinimal0 is the shared-VPC fixture with a minimal
// namespace block: ha is omitted so the service default is exercised, and the timeouts block uses
// non-default values so the local operation budget is actually configured.
func testAccAliCloudRealtimeComputeVvpNamespaceMinimal0(name, namespace, zone string, instanceCpu, instanceMemoryGb, cpu, memoryGb int) string {
	namespaceBlock := ""
	if namespace != "" {
		namespaceBlock = fmt.Sprintf(`
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = alicloud_realtime_compute_vvp_instance.default.id
  namespace   = %q

  resource_spec = [
    {
      cpu       = %d
      memory_gb = %d
    }
  ]

  timeouts {
    create = "30m"
    update = "30m"
    delete = "30m"
  }
}`, namespace, cpu, memoryGb)
	}
	return testAccAliCloudRealtimeComputeVvpNamespaceSharedVpcWorkspace(name, zone, instanceCpu, instanceMemoryGb) + namespaceBlock
}

// testAccAliCloudRealtimeComputeVvpNamespaceComplete0 configures every user-settable Namespace
// attribute, including ha and operation timeouts, on top of the shared-VPC parent fixture.
func testAccAliCloudRealtimeComputeVvpNamespaceComplete0(name, namespace, zone string, instanceCpu, instanceMemoryGb, cpu, memoryGb int) string {
	return testAccAliCloudRealtimeComputeVvpNamespaceSharedVpcWorkspace(name, zone, instanceCpu, instanceMemoryGb) + fmt.Sprintf(`
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = alicloud_realtime_compute_vvp_instance.default.id
  namespace   = %q
  ha          = false

  resource_spec = [
    {
      cpu       = %d
      memory_gb = %d
    }
  ]

  timeouts {
    create = "30m"
    update = "30m"
    delete = "30m"
  }
}`, namespace, cpu, memoryGb)
}

// testAccAliCloudRealtimeComputeVvpNamespaceMinimal0WithoutSpec renders the same lifecycle without
// the resource_spec block: on an existing namespace the attribute is Optional+Computed, so removing
// it keeps the specification already in state instead of sending a resize.
func testAccAliCloudRealtimeComputeVvpNamespaceMinimal0WithoutSpec(name, namespace, zone string, instanceCpu, instanceMemoryGb int, updateTimeout string) string {
	return testAccAliCloudRealtimeComputeVvpNamespaceSharedVpcWorkspace(name, zone, instanceCpu, instanceMemoryGb) + fmt.Sprintf(`
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = alicloud_realtime_compute_vvp_instance.default.id
  namespace   = %q

  timeouts {
    create = "30m"
    update = %q
    delete = "30m"
  }
}`, namespace, updateTimeout)
}

// testAccAliCloudRealtimeComputeVvpNamespaceHa0 keeps the main namespace at its grown
// specification (3/12) and adds an HA namespace next to it. The non-HA workspace refuses that
// create with 903100, which is what the caller asserts.
func testAccAliCloudRealtimeComputeVvpNamespaceHa0(name, namespace, namespaceHa, zone string, instanceCpu, instanceMemoryGb int) string {
	return testAccAliCloudRealtimeComputeVvpNamespaceSharedVpcWorkspace(name, zone, instanceCpu, instanceMemoryGb) + fmt.Sprintf(`
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = alicloud_realtime_compute_vvp_instance.default.id
  namespace   = %q

  resource_spec = [
    {
      cpu       = 3
      memory_gb = 12
    }
  ]
}

resource "alicloud_realtime_compute_vvp_namespace" "ha" {
  instance_id = alicloud_realtime_compute_vvp_instance.default.id
  namespace   = %q
  ha          = true

  resource_spec = [
    {
      cpu       = 1
      memory_gb = 4
    }
  ]
}`, namespace, namespaceHa)
}

// testAccAliCloudRealtimeComputeVvpNamespaceMissingSpec0 keeps the existing managed namespace and
// adds a second namespace without resource_spec so CreateNamespace returns the real omission error.
func testAccAliCloudRealtimeComputeVvpNamespaceMissingSpec0(name, namespace, namespaceMissingSpec, zone string, instanceCpu, instanceMemoryGb int) string {
	return testAccAliCloudRealtimeComputeVvpNamespaceSharedVpcWorkspace(name, zone, instanceCpu, instanceMemoryGb) + fmt.Sprintf(`
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = alicloud_realtime_compute_vvp_instance.default.id
  namespace   = %q

  resource_spec = [
    {
      cpu       = 3
      memory_gb = 12
    }
  ]
}

resource "alicloud_realtime_compute_vvp_namespace" "missing_spec" {
  instance_id = alicloud_realtime_compute_vvp_instance.default.id
  namespace   = %q
}`, namespace, namespaceMissingSpec)
}

// testAccAliCloudRealtimeComputeVvpNamespaceSharedVpcWorkspace renders only the workspace part of
// the shared-VPC fixture. The default namespace uses half the workspace spec, leaving capacity for
// the target namespace in the first apply.
func testAccAliCloudRealtimeComputeVvpNamespaceSharedVpcWorkspace(name, zone string, instanceCpu, instanceMemoryGb int) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

variable "realtime_compute_test_vpc_id" {
  type = string
}

variable "realtime_compute_test_vswitch_id" {
  type = string
}

locals {
  shared_vpc_id     = var.realtime_compute_test_vpc_id
  shared_vswitch_id = var.realtime_compute_test_vswitch_id
}

resource "alicloud_oss_bucket" "default" {
  bucket = var.name
}

resource "alicloud_realtime_compute_vvp_instance" "default" {
  storage {
    oss {
      bucket = alicloud_oss_bucket.default.bucket
    }
  }
  vvp_instance_name = var.name
  vpc_id            = local.shared_vpc_id
  zone_id           = %s
  vswitch_ids       = [local.shared_vswitch_id]
  payment_type      = "PayAsYouGo"

  resource_spec {
    cpu       = %d
    memory_gb = %d
  }

  default_namespace_resource_spec {
    cpu       = %d
    memory_gb = %d
  }
}
`, name, zone, instanceCpu, instanceMemoryGb, instanceCpu/2, instanceMemoryGb/2)
}

// testAccRealtimeComputeVvpCheckNoTags accepts the two ways an untagged namespace can be rendered:
// the service omits Tags (the attribute is null and absent from the flat state) or returns an empty
// array (tags.% = 0). A namespace that reports tags fails the check.
func testAccRealtimeComputeVvpCheckNoTags(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("cannot find %s in state", resourceId)
		}
		if count, ok := rs.Primary.Attributes["tags.%"]; ok && count != "0" {
			return fmt.Errorf("%s reports %s tags, expected none", resourceId, count)
		}
		return nil
	}
}

// vvpNamespaceUpdateMock serves the foasconsole actions the update path can call and records the
// ordered actions plus the specification the write request carried. The DescribeNamespaces response
// follows the specification the last ModifyNamespaceSpecV2 wrote, so the refreshed state proves that
// the provider used the service answer rather than the plan.
type vvpNamespaceUpdateMock struct {
	mu               sync.Mutex
	actions          []string
	modifyCpu        string
	modifyMemory     string
	currentCpu       int64
	currentMem       int64
	unreadableModify int
	rejectedModify   int
	rejectedBody     string
	// specKind selects the billing side the mocked namespace reports: "" or "elastic" for a
	// pay-as-you-go workspace, "guaranteed" for a subscription one, and "both" for a hybrid.
	specKind        string
	guaranteedJSON  string
	elasticJSON     string
	haValue         string
	missingSide     bool
	missingHa       bool
	omitStateFields bool
	describeCalls   int
	delayReadNumber int
}

func (m *vvpNamespaceUpdateMock) snapshot() ([]string, string, string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.actions...), m.modifyCpu, m.modifyMemory
}

func (m *vvpNamespaceUpdateMock) setSpecKind(kind string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.specKind = kind
}

func (m *vvpNamespaceUpdateMock) writeRecord() (string, string, string, bool, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.guaranteedJSON, m.elasticJSON, m.haValue, m.missingSide, m.missingHa
}

func (m *vvpNamespaceUpdateMock) spec() (int64, int64, string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.currentCpu, m.currentMem, m.specKind
}

// vvpNamespaceUpdateTestServer starts a foasconsole stub. delay slows every DescribeNamespaces by
// default; setting mock.delayReadNumber limits it to that read ordinal so a case can time out at one
// exact stage. onModify runs right after the write is accepted so a case can cancel it in flight.
func vvpNamespaceUpdateTestServer(t *testing.T, failReads bool, delay time.Duration, onModify func()) (*httptest.Server, *vvpNamespaceUpdateMock) {
	t.Helper()
	mock := &vvpNamespaceUpdateMock{currentCpu: 1, currentMem: 4}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.FormValue("Action")
		mock.mu.Lock()
		mock.actions = append(mock.actions, action)
		mock.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "ModifyNamespaceSpecV2":
			mock.mu.Lock()
			guaranteedRaw := r.FormValue("GuaranteedResourceSpec")
			elasticRaw := r.FormValue("ElasticResourceSpec")
			mock.guaranteedJSON = guaranteedRaw
			mock.elasticJSON = elasticRaw
			sidePresent := guaranteedRaw != "" && elasticRaw != ""
			if !sidePresent {
				mock.missingSide = true
			}
			raw := elasticRaw
			if mock.specKind == "guaranteed" {
				raw = guaranteedRaw
			}
			_, haPresent := r.Form["Ha"]
			mock.haValue = r.FormValue("Ha")
			if !haPresent {
				mock.missingHa = true
			}
			if mock.unreadableModify > 0 {
				mock.unreadableModify--
				mock.mu.Unlock()
				w.WriteHeader(http.StatusServiceUnavailable)
				fmt.Fprint(w, `{not-json`)
				return
			}
			if mock.rejectedModify > 0 {
				status := mock.rejectedModify
				body := mock.rejectedBody
				mock.rejectedModify = 0
				mock.rejectedBody = ""
				mock.mu.Unlock()
				w.WriteHeader(status)
				if body == "" {
					body = `{not-json`
				}
				fmt.Fprint(w, body)
				return
			}
			if !sidePresent || raw == "" {
				mock.mu.Unlock()
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"RequestId":"mock","Code":"MissingSpec","Message":"ModifyNamespaceSpecV2 requires both specification objects"}`)
				return
			}
			if !haPresent {
				mock.mu.Unlock()
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"RequestId":"mock","Code":"MissingHa","Message":"ModifyNamespaceSpecV2 requires Ha"}`)
				return
			}
			var modified struct {
				Cpu      int64
				MemoryGB int64
			}
			if err := json.Unmarshal([]byte(raw), &modified); err != nil {
				mock.mu.Unlock()
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{not-json`)
				return
			}
			mock.modifyCpu = fmt.Sprint(modified.Cpu)
			mock.modifyMemory = fmt.Sprint(modified.MemoryGB)
			if modified.Cpu > 0 {
				mock.currentCpu = modified.Cpu
			}
			if modified.MemoryGB > 0 {
				mock.currentMem = modified.MemoryGB
			}
			mock.mu.Unlock()
			if onModify != nil {
				onModify()
			}
			fmt.Fprint(w, `{"RequestId":"mock"}`)
		default:
			mock.mu.Lock()
			mock.describeCalls++
			readNumber := mock.describeCalls
			delayReadNumber := mock.delayReadNumber
			mock.mu.Unlock()
			if delay > 0 && (delayReadNumber == 0 || delayReadNumber == readNumber) {
				time.Sleep(delay)
			}
			if failReads {
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprint(w, `{"RequestId":"mock","Code":"InternalError","Message":"mock read failure"}`)
				return
			}
			cpu, memory, kind := mock.spec()
			billingSpecs := ""
			if kind == "guaranteed" || kind == "both" {
				billingSpecs += fmt.Sprintf(`,"GuaranteedResourceSpec":{"Cpu":%d,"MemoryGB":%d}`, cpu, memory)
			}
			if kind != "guaranteed" && kind != "neither" {
				billingSpecs += fmt.Sprintf(`,"ElasticResourceSpec":{"Cpu":%d,"MemoryGB":%d}`, cpu, memory)
			}
			mock.mu.Lock()
			omitStateFields := mock.omitStateFields
			mock.mu.Unlock()
			stateFields := ""
			if !omitStateFields {
				stateFields = fmt.Sprintf(`"Ha":false,"ResourceSpec":{"Cpu":%d,"MemoryGB":%d},`, cpu, memory)
			}
			fmt.Fprintf(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS",%s"GmtCreate":1700000000,"GmtModified":1700000000%s,"ResourceUsed":{"Cpu":1,"Cu":1,"MemoryGB":4},"Tags":[]}]}`, stateFields, billingSpecs)
		}
	}))
	t.Cleanup(server.Close)
	return server, mock
}

// vvpNamespaceUpdateTestResource configures a fresh resource against a local foasconsole endpoint.
func vvpNamespaceUpdateTestResource(t *testing.T, endpoint string) (fwresource.Resource, fwschema.Schema) {
	t.Helper()
	client := vvpNamespaceTestClient(t, endpoint)
	res := realtimecompute.NewVvpNamespaceResource()
	configurable, ok := res.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("the resource does not implement the Configure interface")
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	res.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	return res, schemaResp.Schema
}

// vvpNamespaceTestClient builds a foasconsole client whose endpoint is the given local stub, so a
// test can drive code that takes the client directly (the acceptance destroy helpers included).
func vvpNamespaceTestClient(t *testing.T, endpoint string) *connectivity.AliyunClient {
	t.Helper()
	return vvpNamespaceTestClientWithReadTimeout(t, endpoint, 0)
}

func vvpNamespaceTestClientWithReadTimeout(t *testing.T, endpoint string, readTimeoutMs int) *connectivity.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	endpoints := new(sync.Map)
	config := connectivity.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		ClientReadTimeout:    readTimeoutMs,
	}
	client, err := connectivity.NewClient(&config)
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	// Both the tea RPC layer and the legacy SDK prepend the scheme themselves.
	endpoints.Store("foasconsole", strings.TrimPrefix(endpoint, "http://"))
	return client
}

// vvpNamespaceUpdateTestValue builds one state or plan value at the given specification with the
// given timeouts.update. The mocked namespace runs on a pay-as-you-go workspace, so its allocation
// is reported as the elastic side and the guaranteed side is empty.
func vvpNamespaceUpdateTestValue(t *testing.T, sch fwschema.Schema, updateTimeout string, cpu, memoryGb int64) tftypes.Value {
	t.Helper()
	return vvpNamespaceUpdateTestValueForSide(t, sch, updateTimeout, cpu, memoryGb, "elastic")
}

// vvpNamespaceUpdateTestValueForSide is vvpNamespaceUpdateTestValue with an explicit billing side:
// "elastic" (default), "guaranteed", "both" or "neither".
func vvpNamespaceUpdateTestValueForSide(t *testing.T, sch fwschema.Schema, updateTimeout string, cpu, memoryGb int64, side string) tftypes.Value {
	t.Helper()
	return vvpNamespaceUpdateTestValueForSideWithIdentity(t, sch, updateTimeout, cpu, memoryGb, side, "inst-unit:demo", "inst-unit")
}

func vvpNamespaceUpdateTestValueForSideWithIdentity(t *testing.T, sch fwschema.Schema, updateTimeout string, cpu, memoryGb int64, side, id, instanceId string) tftypes.Value {
	t.Helper()
	return vvpNamespaceUpdateTestValueForSideWithIdentityAndTimeouts(t, sch, updateTimeout, nil, cpu, memoryGb, side, id, instanceId)
}

func vvpNamespaceUpdateTestValueForSideWithIdentityAndTimeouts(t *testing.T, sch fwschema.Schema, updateTimeout, deleteTimeout interface{}, cpu, memoryGb int64, side, id, instanceId string) tftypes.Value {
	t.Helper()
	objectType, ok := sch.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema does not describe an object")
	}
	specListType, ok := objectType.AttributeTypes["resource_spec"].(tftypes.List)
	if !ok {
		t.Fatalf("resource_spec is not a list: %T", objectType.AttributeTypes["resource_spec"])
	}
	spec := tftypes.NewValue(specListType, []tftypes.Value{
		tftypes.NewValue(specListType.ElementType, map[string]tftypes.Value{
			"cpu":       tftypes.NewValue(tftypes.Number, cpu),
			"memory_gb": tftypes.NewValue(tftypes.Number, memoryGb),
		}),
	})
	emptySpec := tftypes.NewValue(specListType, []tftypes.Value{})
	guaranteedSpec, elasticSpec := emptySpec, emptySpec
	switch side {
	case "guaranteed":
		guaranteedSpec = spec
	case "both":
		guaranteedSpec, elasticSpec = spec, spec
	case "neither":
	default:
		elasticSpec = spec
	}
	timeouts := tftypes.NewValue(objectType.AttributeTypes["timeouts"], map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, nil),
		"update": tftypes.NewValue(tftypes.String, updateTimeout),
		"delete": tftypes.NewValue(tftypes.String, deleteTimeout),
	})
	return tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                       tftypes.NewValue(tftypes.String, id),
		"gmt_create":               tftypes.NewValue(tftypes.Number, 1700000000),
		"gmt_modified":             tftypes.NewValue(tftypes.Number, 1700000000),
		"ha":                       tftypes.NewValue(tftypes.Bool, false),
		"instance_id":              tftypes.NewValue(tftypes.String, instanceId),
		"namespace":                tftypes.NewValue(tftypes.String, "demo"),
		"resource_spec":            spec,
		"guaranteed_resource_spec": guaranteedSpec,
		"elastic_resource_spec":    elasticSpec,
		"resource_used":            tftypes.NewValue(objectType.AttributeTypes["resource_used"], nil),
		"status":                   tftypes.NewValue(tftypes.String, "SUCCESS"),
		"tags":                     tftypes.NewValue(objectType.AttributeTypes["tags"], nil),
		"timeouts":                 timeouts,
	})
}

func vvpNamespaceTestValueWithIdentity(t *testing.T, sch fwschema.Schema, id, instanceId string) tftypes.Value {
	t.Helper()
	return vvpNamespaceUpdateTestValueForSideWithIdentity(t, sch, "1m", 1, 4, "elastic", id, instanceId)
}

// TestUnitRealtimeComputeVvpNamespaceUpdateConfirmationReadBudget drives the public Update request
// path. It pins the single operation budget across the pre-write billing read and the stages that
// follow the write (the SUCCESS wait and confirmation read), in-flight cancellation, the exact
// ModifyNamespaceSpecV2 request and the refreshed state: the mock answers with the specification the
// write carried, so a successful case proves the provider stored the service answer rather than the plan.
func TestUnitRealtimeComputeVvpNamespaceUpdateConfirmationReadBudget(t *testing.T) {
	cases := []struct {
		name             string
		updateTimeout    string
		stateTimeout     string
		cancelBefore     bool
		cancelAfterWrite bool
		failReads        bool
		unreadableModify int
		rejectedModify   int
		readDelay        time.Duration
		delayReadNumber  int
		planCpu          int64
		planMemoryGb     int64
		wantErrSubstring string
		wantModifies     int
		wantReads        int
		wantModifyCpu    string
		wantModifyMem    string
		wantStateCpu     int64
		wantStateMem     int64
	}{
		{
			name:          "timeout-only update preserves the specification without a resize",
			updateTimeout: "2m",
			stateTimeout:  "1m",
			planCpu:       1,
			planMemoryGb:  4,
			wantModifies:  0,
			wantReads:     1,
			wantStateCpu:  1,
			wantStateMem:  4,
		},
		{
			name:             "exhausted budget keeps state without a read",
			updateTimeout:    "1ns",
			planCpu:          1,
			planMemoryGb:     4,
			wantErrSubstring: "timeouts.update",
			wantStateCpu:     1,
			wantStateMem:     4,
		},
		{
			name:             "exhausted budget on a cancelled lifecycle keeps state without a read",
			updateTimeout:    "1ns",
			cancelBefore:     true,
			planCpu:          1,
			planMemoryGb:     4,
			wantErrSubstring: "timeouts.update",
			wantStateCpu:     1,
			wantStateMem:     4,
		},
		{
			name:             "confirmation read after the write runs out of the same budget",
			updateTimeout:    "6s",
			readDelay:        1500 * time.Millisecond,
			delayReadNumber:  3,
			planCpu:          2,
			planMemoryGb:     8,
			wantErrSubstring: "confirmation read interrupted",
			wantModifies:     1,
			wantReads:        3,
			wantModifyCpu:    "2",
			wantModifyMem:    "8",
			wantStateCpu:     1,
			wantStateMem:     4,
		},
		{
			name:             "cancelled lifecycle interrupts the wait after the write",
			updateTimeout:    "1m",
			cancelAfterWrite: true,
			planCpu:          2,
			planMemoryGb:     8,
			wantErrSubstring: "-",
			wantModifies:     1,
			wantReads:        -1,
			wantModifyCpu:    "2",
			wantModifyMem:    "8",
			wantStateCpu:     1,
			wantStateMem:     4,
		},
		{
			name:          "remaining budget updates and refreshes the state",
			updateTimeout: "1m",
			planCpu:       2,
			planMemoryGb:  8,
			wantModifies:  1,
			wantReads:     3,
			wantModifyCpu: "2",
			wantModifyMem: "8",
			wantStateCpu:  2,
			wantStateMem:  8,
		},
		{
			name:             "unreadable modify 503 retries and refreshes the state",
			updateTimeout:    "1m",
			unreadableModify: 1,
			planCpu:          2,
			planMemoryGb:     8,
			wantModifies:     2,
			wantReads:        3,
			wantModifyCpu:    "2",
			wantModifyMem:    "8",
			wantStateCpu:     2,
			wantStateMem:     8,
		},
		{
			name:             "malformed modify 400 is rejected once",
			updateTimeout:    "1m",
			rejectedModify:   http.StatusBadRequest,
			planCpu:          2,
			planMemoryGb:     8,
			wantErrSubstring: "rpc request was rejected",
			wantModifies:     1,
			wantReads:        1,
			wantStateCpu:     1,
			wantStateMem:     4,
		},
		{
			name:             "malformed modify 302 is rejected once",
			updateTimeout:    "1m",
			rejectedModify:   http.StatusFound,
			planCpu:          2,
			planMemoryGb:     8,
			wantErrSubstring: "rpc request was rejected",
			wantModifies:     1,
			wantReads:        1,
			wantStateCpu:     1,
			wantStateMem:     4,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			var cancel context.CancelFunc
			if tc.cancelBefore || tc.cancelAfterWrite {
				ctx, cancel = context.WithCancel(ctx)
				defer cancel()
			}
			if tc.cancelBefore {
				cancel()
			}
			server, mock := vvpNamespaceUpdateTestServer(t, tc.failReads, tc.readDelay, func() {
				if tc.cancelAfterWrite {
					cancel()
				}
			})
			mock.unreadableModify = tc.unreadableModify
			mock.rejectedModify = tc.rejectedModify
			mock.delayReadNumber = tc.delayReadNumber
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			stateTimeout := tc.stateTimeout
			if stateTimeout == "" {
				stateTimeout = tc.updateTimeout
			}
			stateValue := vvpNamespaceUpdateTestValue(t, sch, stateTimeout, 1, 4)
			planValue := vvpNamespaceUpdateTestValue(t, sch, tc.updateTimeout, tc.planCpu, tc.planMemoryGb)

			req := fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: sch, Raw: planValue},
				State: tfsdk.State{Schema: sch, Raw: stateValue},
			}
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
			res.Update(ctx, req, resp)

			actions, modifyCpu, modifyMem := mock.snapshot()
			if tc.wantModifies > 0 {
				guaranteedJSON, elasticJSON, haValue, missingSide, missingHa := mock.writeRecord()
				if missingSide || guaranteedJSON != `{"Cpu":0,"MemoryGB":0}` || elasticJSON != `{"Cpu":2,"MemoryGB":8}` {
					t.Fatalf("ModifyNamespaceSpecV2 carried guaranteed=%q elastic=%q (missing side=%v), want 0/0 and 2/8", guaranteedJSON, elasticJSON, missingSide)
				}
				if missingHa || haValue != "false" {
					t.Fatalf("ModifyNamespaceSpecV2 carried Ha %q (missing=%v), want false", haValue, missingHa)
				}
			}
			modifies, reads := 0, 0
			for _, action := range actions {
				switch action {
				case "ModifyNamespaceSpecV2":
					modifies++
				case "DescribeNamespaces":
					reads++
				}
			}
			if tc.wantReads >= 0 && (modifies != tc.wantModifies || reads != tc.wantReads) {
				t.Fatalf("ModifyNamespaceSpecV2 = %d, DescribeNamespaces = %d, want %d/%d (actions: %v)",
					modifies, reads, tc.wantModifies, tc.wantReads, actions)
			}
			if tc.wantReads < 0 && modifies != tc.wantModifies {
				t.Fatalf("ModifyNamespaceSpecV2 = %d, want %d (actions: %v)", modifies, tc.wantModifies, actions)
			}
			if tc.wantModifyCpu != "" && (modifyCpu != tc.wantModifyCpu || modifyMem != tc.wantModifyMem) {
				t.Fatalf("ModifyNamespaceSpecV2 carried cpu=%q memory_gb=%q, want %q/%q", modifyCpu, modifyMem, tc.wantModifyCpu, tc.wantModifyMem)
			}
			if tc.wantErrSubstring == "" {
				if resp.Diagnostics.HasError() {
					t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
				}
				preWriteReads := 0
				if tc.wantModifies > 0 {
					preWriteReads = 1
				}
				want := make([]string, 0, tc.wantModifies+tc.wantReads)
				for i := 0; i < preWriteReads; i++ {
					want = append(want, "DescribeNamespaces")
				}
				for i := 0; i < tc.wantModifies; i++ {
					want = append(want, "ModifyNamespaceSpecV2")
				}
				for i := preWriteReads; i < tc.wantReads; i++ {
					want = append(want, "DescribeNamespaces")
				}
				if len(actions) != len(want) {
					t.Fatalf("action order = %v, want %v", actions, want)
				}
				for i := range want {
					if actions[i] != want[i] {
						t.Fatalf("action order = %v, want %v", actions, want)
					}
				}
			} else {
				if !resp.Diagnostics.HasError() {
					t.Fatalf("expected an error containing %q, got none", tc.wantErrSubstring)
				}
				detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
				if tc.wantErrSubstring != "-" && !strings.Contains(detail, tc.wantErrSubstring) {
					t.Fatalf("expected an error containing %q, got %q", tc.wantErrSubstring, detail)
				}
			}

			if resp.State.Raw.IsNull() {
				t.Fatalf("the update dropped the namespace from state")
			}
			var id types.String
			resp.State.GetAttribute(context.Background(), path.Root("id"), &id)
			if id.ValueString() != "inst-unit:demo" {
				t.Fatalf("state id = %q, want inst-unit:demo", id.ValueString())
			}
			var spec types.List
			resp.State.GetAttribute(context.Background(), path.Root("resource_spec"), &spec)
			if spec.IsNull() || len(spec.Elements()) != 1 {
				t.Fatalf("state resource_spec = %v, want one element", spec)
			}
			attrs := spec.Elements()[0].(types.Object).Attributes()
			cpu := attrs["cpu"].(types.Int64).ValueInt64()
			memory := attrs["memory_gb"].(types.Int64).ValueInt64()
			if cpu != tc.wantStateCpu || memory != tc.wantStateMem {
				t.Fatalf("state resource_spec = %d/%d, want %d/%d", cpu, memory, tc.wantStateCpu, tc.wantStateMem)
			}
		})
	}
}

// TestUnitRealtimeComputeVvpNamespaceUpdateGuaranteedSide drives the subscription branch: the
// namespace reports its allocation as guaranteed, so the update must send GuaranteedResourceSpec
// (not the elastic one) together with the required Ha.
func TestUnitRealtimeComputeVvpNamespaceUpdateGuaranteedSide(t *testing.T) {
	server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
	mock.setSpecKind("guaranteed")
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	stateValue := vvpNamespaceUpdateTestValueForSide(t, sch, "1m", 1, 4, "guaranteed")
	planValue := vvpNamespaceUpdateTestValueForSide(t, sch, "1m", 2, 8, "guaranteed")

	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: sch, Raw: planValue},
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	actions, modifyCpu, modifyMem := mock.snapshot()
	modifies := 0
	for _, action := range actions {
		if action == "ModifyNamespaceSpecV2" {
			modifies++
		}
	}
	if modifies != 1 {
		t.Fatalf("ModifyNamespaceSpecV2 = %d, want 1 (actions: %v)", modifies, actions)
	}
	if modifyCpu != "2" || modifyMem != "8" {
		t.Fatalf("ModifyNamespaceSpecV2 carried %q/%q, want 2/8", modifyCpu, modifyMem)
	}
	guaranteedJSON, elasticJSON, haValue, missingSide, missingHa := mock.writeRecord()
	if missingSide || guaranteedJSON != `{"Cpu":2,"MemoryGB":8}` || elasticJSON != `{"Cpu":0,"MemoryGB":0}` {
		t.Fatalf("ModifyNamespaceSpecV2 carried guaranteed=%q elastic=%q (missing side=%v), want 2/8 and 0/0", guaranteedJSON, elasticJSON, missingSide)
	}
	if missingHa || haValue != "false" {
		t.Fatalf("ModifyNamespaceSpecV2 carried Ha %q (missing=%v), want false", haValue, missingHa)
	}
}

// TestUnitRealtimeComputeVvpNamespaceUpdateRejectsUnmappableSpecSplit pins that a hybrid namespace
// or one whose billing split cannot be read is rejected before any write is sent.
func TestUnitRealtimeComputeVvpNamespaceUpdateRejectsUnmappableSpecSplit(t *testing.T) {
	for _, side := range []string{"both", "neither"} {
		t.Run(side, func(t *testing.T) {
			server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			stateValue := vvpNamespaceUpdateTestValueForSide(t, sch, "1m", 1, 4, side)
			planValue := vvpNamespaceUpdateTestValueForSide(t, sch, "1m", 2, 8, side)

			req := fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: sch, Raw: planValue},
				State: tfsdk.State{Schema: sch, Raw: stateValue},
			}
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
			res.Update(context.Background(), req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("an unmappable split must be reported")
			}
			detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, "cannot map resource_spec") {
				t.Fatalf("expected the split diagnostic, got %q", detail)
			}
			actions, _, _ := mock.snapshot()
			for _, action := range actions {
				if action == "ModifyNamespaceSpecV2" {
					t.Fatalf("an unmappable split must not send a write (actions: %v)", actions)
				}
			}
		})
	}
}

// TestUnitRealtimeComputeVvpNamespaceUpdateRefreshesBillingSplitBeforeWrite reproduces F-01 with a
// stale elastic-only state. A current hybrid response must be rejected instead of sending its
// guaranteed side as 0/0, and a current side change must require refresh before any write.
func TestUnitRealtimeComputeVvpNamespaceUpdateRefreshesBillingSplitBeforeWrite(t *testing.T) {
	for _, tc := range []struct {
		name        string
		currentSide string
		wantError   string
	}{
		{name: "stale empty side is now allocated", currentSide: "both", wantError: "both a guaranteed and an elastic"},
		{name: "billing side drift", currentSide: "guaranteed", wantError: "billing side changed since the last refresh"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
			mock.setSpecKind(tc.currentSide)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			stateValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
			planValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}

			res.Update(context.Background(), fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: sch, Raw: planValue},
				State: tfsdk.State{Schema: sch, Raw: stateValue},
			}, resp)

			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), tc.wantError) {
				t.Fatalf("expected %q, got diagnostics=%v", tc.wantError, resp.Diagnostics)
			}
			actions, _, _ := mock.snapshot()
			if len(actions) != 1 || actions[0] != "DescribeNamespaces" {
				t.Fatalf("the current split must be read exactly once without a write, got %v", actions)
			}
			if !resp.State.Raw.Equal(stateValue) {
				t.Fatalf("the rejected update changed the prior state")
			}
		})
	}
}

// TestUnitRealtimeComputeVvpNamespaceUpdateUnknownSpecIsRejected pins that an unknown planned
// resource_spec is reported instead of silently skipping the resize.
func TestUnitRealtimeComputeVvpNamespaceUpdateUnknownSpecIsRejected(t *testing.T) {
	server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	stateValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
	planValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
	unknown, err := tftypes.Transform(planValue, func(p *tftypes.AttributePath, value tftypes.Value) (tftypes.Value, error) {
		if p.Equal(tftypes.NewAttributePath().WithAttributeName("resource_spec")) {
			return tftypes.NewValue(value.Type(), tftypes.UnknownValue), nil
		}
		return value, nil
	})
	if err != nil {
		t.Fatalf("building the unknown-plan value: %v", err)
	}

	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: sch, Raw: unknown},
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("an unknown planned resource_spec must be reported")
	}
	detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "resource_spec is unknown") {
		t.Fatalf("expected the unknown-spec diagnostic, got %q", detail)
	}
	actions, _, _ := mock.snapshot()
	for _, action := range actions {
		if action == "ModifyNamespaceSpecV2" {
			t.Fatalf("an unknown planned resource_spec must not send a write (actions: %v)", actions)
		}
	}
}

// TestUnitRealtimeComputeVvpNamespaceUpdateUnknownElementIsRejected pins that an element-level
// unknown value (for example, a cpu that depends on another resource) is reported instead of being
// treated as an unchanged specification.
func TestUnitRealtimeComputeVvpNamespaceUpdateUnknownElementIsRejected(t *testing.T) {
	server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	stateValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
	planValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
	cpuPath := tftypes.NewAttributePath().WithAttributeName("resource_spec").WithElementKeyInt(0).WithAttributeName("cpu")
	unknown, err := tftypes.Transform(planValue, func(p *tftypes.AttributePath, value tftypes.Value) (tftypes.Value, error) {
		if p.Equal(cpuPath) {
			return tftypes.NewValue(value.Type(), tftypes.UnknownValue), nil
		}
		return value, nil
	})
	if err != nil {
		t.Fatalf("building the partially unknown plan: %v", err)
	}

	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: sch, Raw: unknown},
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("an element-level unknown resource_spec must be reported")
	}
	detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "known cpu and memory_gb") {
		t.Fatalf("expected the unknown element diagnostic, got %q", detail)
	}
	actions, _, _ := mock.snapshot()
	for _, action := range actions {
		if action == "ModifyNamespaceSpecV2" {
			t.Fatalf("an element-level unknown resource_spec must not send a write (actions: %v)", actions)
		}
	}
}

// TestUnitRealtimeComputeVvpNamespaceUpdateEmptySpecIsRejected pins that an empty planned
// resource_spec is reported instead of silently writing a zero-capacity update.
func TestUnitRealtimeComputeVvpNamespaceUpdateEmptySpecIsRejected(t *testing.T) {
	server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	stateValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
	planValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
	empty, err := tftypes.Transform(planValue, func(p *tftypes.AttributePath, value tftypes.Value) (tftypes.Value, error) {
		if p.Equal(tftypes.NewAttributePath().WithAttributeName("resource_spec")) {
			return tftypes.NewValue(value.Type(), nil), nil
		}
		return value, nil
	})
	if err != nil {
		t.Fatalf("building the null-spec plan: %v", err)
	}

	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: sch, Raw: empty},
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("an empty planned resource_spec must be reported")
	}
	detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "planned resource_spec is empty") {
		t.Fatalf("expected the empty-spec diagnostic, got %q", detail)
	}
	actions, _, _ := mock.snapshot()
	for _, action := range actions {
		if action == "ModifyNamespaceSpecV2" {
			t.Fatalf("an empty planned resource_spec must not send a write (actions: %v)", actions)
		}
	}
}

// vvpNamespaceConfirmationCancelTestServer cancels the lifecycle while the confirmation read is in
// flight: the pre-write read and first post-write DescribeNamespaces answer SUCCESS, the third read
// cancels the context from inside the handler and answers a retryable 500, so the read ends through
// the cancelled operation context instead of a lifecycle that was already cancelled beforehand.
func vvpNamespaceConfirmationCancelTestServer(t *testing.T, cancel func()) (*httptest.Server, *vvpNamespaceUpdateMock) {
	t.Helper()
	mock := &vvpNamespaceUpdateMock{currentCpu: 1, currentMem: 4}
	var reads int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.FormValue("Action")
		mock.mu.Lock()
		mock.actions = append(mock.actions, action)
		if action == "ModifyNamespaceSpecV2" {
			var modified struct {
				Cpu      int64
				MemoryGB int64
			}
			if err := json.Unmarshal([]byte(r.FormValue("ElasticResourceSpec")), &modified); err != nil {
				mock.mu.Unlock()
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{not-json`)
				return
			}
			mock.modifyCpu = fmt.Sprint(modified.Cpu)
			mock.modifyMemory = fmt.Sprint(modified.MemoryGB)
			if modified.Cpu > 0 {
				mock.currentCpu = modified.Cpu
			}
			if modified.MemoryGB > 0 {
				mock.currentMem = modified.MemoryGB
			}
			mock.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"RequestId":"mock"}`)
			return
		}
		reads++
		index := reads
		cpu, memory := mock.currentCpu, mock.currentMem
		mock.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if index <= 2 {
			fmt.Fprintf(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Ha":false,"GmtCreate":1700000000,"GmtModified":1700000000,"ResourceSpec":{"Cpu":%d,"MemoryGB":%d},"ElasticResourceSpec":{"Cpu":%d,"MemoryGB":%d},"ResourceUsed":{"Cpu":1,"Cu":1,"MemoryGB":4},"Tags":[]}]}`, cpu, memory, cpu, memory)
			return
		}
		// The confirmation read is now in flight. Cancelling here, while the handler is still
		// answering, is what distinguishes an in-flight cancellation from a pre-cancelled lifecycle.
		cancel()
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"RequestId":"mock","Code":"InternalError","Message":"mock read failure"}`)
	}))
	t.Cleanup(server.Close)
	return server, mock
}

// TestUnitRealtimeComputeVvpNamespaceCancelledConfirmationReadKeepsState cancels the lifecycle while
// the confirmation read is in flight and pins the resulting behaviour: the provider reports the
// interrupted read, keeps the previous state and ID, and returns within a bounded window instead of
// waiting for the remaining budget.
func TestUnitRealtimeComputeVvpNamespaceCancelledConfirmationReadKeepsState(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server, mock := vvpNamespaceConfirmationCancelTestServer(t, cancel)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	stateValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
	planValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)

	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: sch, Raw: planValue},
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	started := time.Now()
	res.Update(ctx, req, resp)
	elapsed := time.Since(started)

	actions, modifyCpu, modifyMem := mock.snapshot()
	modifies, reads := 0, 0
	for _, action := range actions {
		switch action {
		case "ModifyNamespaceSpecV2":
			modifies++
		case "DescribeNamespaces":
			reads++
		}
	}
	if modifies != 1 || modifyCpu != "2" || modifyMem != "8" {
		t.Fatalf("ModifyNamespaceSpecV2 = %d carrying %q/%q, want 1 carrying 2/8 (actions: %v)", modifies, modifyCpu, modifyMem, actions)
	}
	if reads != 3 {
		t.Fatalf("DescribeNamespaces = %d, want 3 (pre-write read, SUCCESS wait, confirmation read) (actions: %v)", reads, actions)
	}
	if elapsed > 30*time.Second {
		t.Fatalf("the cancelled update took %s, which is not a bounded return", elapsed)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatalf("expected the interrupted confirmation read to be reported, got none")
	}
	detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "confirmation read interrupted") {
		t.Fatalf("expected the confirmation read diagnostic, got %q", detail)
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("the cancelled update dropped the namespace from state")
	}
	var id types.String
	resp.State.GetAttribute(context.Background(), path.Root("id"), &id)
	if id.ValueString() != "inst-unit:demo" {
		t.Fatalf("state id = %q, want inst-unit:demo", id.ValueString())
	}
	var spec types.List
	resp.State.GetAttribute(context.Background(), path.Root("resource_spec"), &spec)
	if spec.IsNull() || len(spec.Elements()) != 1 {
		t.Fatalf("state resource_spec = %v, want one element", spec)
	}
	attrs := spec.Elements()[0].(types.Object).Attributes()
	if cpu := attrs["cpu"].(types.Int64).ValueInt64(); cpu != 1 {
		t.Fatalf("state resource_spec.cpu = %d, want the previous 1", cpu)
	}
	if memory := attrs["memory_gb"].(types.Int64).ValueInt64(); memory != 4 {
		t.Fatalf("state resource_spec.memory_gb = %d, want the previous 4", memory)
	}
}

func vvpNamespaceUnreadableStatusTestServer(t *testing.T, status int, failDescribe, failDelete bool) (*httptest.Server, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var actions []string
	describes, deletes := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.FormValue("Action")
		mu.Lock()
		actions = append(actions, action)
		if action == "DescribeNamespaces" {
			describes++
		} else if action == "DeleteNamespace" {
			deletes++
		}
		currentDescribe, currentDelete := describes, deletes
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "DescribeNamespaces":
			if failDescribe && currentDescribe == 1 {
				w.WriteHeader(status)
				fmt.Fprint(w, `{not-json`)
				return
			}
			if currentDelete > 0 {
				fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[]}`)
				return
			}
			fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Ha":false,"GmtCreate":1700000000,"GmtModified":1700000000,"ResourceSpec":{"Cpu":1,"MemoryGB":4},"ResourceUsed":{"Cpu":0,"Cu":0,"MemoryGB":0},"Tags":[]}]}`)
		case "DeleteNamespace":
			if failDelete && currentDelete == 1 {
				w.WriteHeader(status)
				fmt.Fprint(w, `{not-json`)
				return
			}
			fmt.Fprint(w, `{"RequestId":"mock"}`)
		default:
			fmt.Fprint(w, `{"RequestId":"mock"}`)
		}
	}))
	t.Cleanup(server.Close)
	return server, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), actions...)
	}
}

func TestUnitRealtimeComputeVvpNamespaceReadUnreadableStatus(t *testing.T) {
	for _, tc := range []struct {
		name        string
		status      int
		wantActions int
		wantError   string
	}{
		{name: "503 retries then refreshes", status: http.StatusServiceUnavailable, wantActions: 2},
		{name: "400 is rejected once", status: http.StatusBadRequest, wantActions: 1, wantError: "rpc request was rejected"},
		{name: "302 is rejected once", status: http.StatusFound, wantActions: 1, wantError: "rpc request was rejected"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, observed := vvpNamespaceUnreadableStatusTestServer(t, tc.status, true, false)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
			req := fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Read(context.Background(), req, resp)

			if tc.wantError == "" && resp.Diagnostics.HasError() {
				t.Fatalf("unexpected Read diagnostics: %v", resp.Diagnostics)
			}
			if tc.wantError != "" {
				if !resp.Diagnostics.HasError() {
					t.Fatal("expected the rejected Read to be reported")
				}
				detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
				if !strings.Contains(detail, tc.wantError) {
					t.Fatalf("Read diagnostic = %q, want %q", detail, tc.wantError)
				}
			}
			if got := len(observed()); got != tc.wantActions {
				t.Fatalf("DescribeNamespaces calls = %d, want %d (actions: %v)", got, tc.wantActions, observed())
			}
			var id types.String
			resp.State.GetAttribute(context.Background(), path.Root("id"), &id)
			if id.ValueString() != "inst-unit:demo" {
				t.Fatalf("state id = %q, want inst-unit:demo", id.ValueString())
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceDeleteUnreadableStatus(t *testing.T) {
	for _, tc := range []struct {
		name         string
		status       int
		failDescribe bool
		wantError    string
		wantActions  []string
	}{
		{
			name:         "503 retries the read and write then waits for gone",
			status:       http.StatusServiceUnavailable,
			failDescribe: true,
			wantActions:  []string{"DescribeNamespaces", "DescribeNamespaces", "DeleteNamespace", "DeleteNamespace", "DescribeNamespaces"},
		},
		{
			name:        "400 rejects the write once and keeps state",
			status:      http.StatusBadRequest,
			wantError:   "rpc request was rejected",
			wantActions: []string{"DescribeNamespaces", "DeleteNamespace"},
		},
		{
			name:        "302 rejects the write once and keeps state",
			status:      http.StatusFound,
			wantError:   "rpc request was rejected",
			wantActions: []string{"DescribeNamespaces", "DeleteNamespace"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, observed := vvpNamespaceUnreadableStatusTestServer(t, tc.status, tc.failDescribe, true)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
			req := fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Delete(context.Background(), req, resp)

			if tc.wantError == "" && resp.Diagnostics.HasError() {
				t.Fatalf("unexpected Delete diagnostics: %v", resp.Diagnostics)
			}
			if tc.wantError != "" {
				if !resp.Diagnostics.HasError() {
					t.Fatal("expected the rejected Delete to be reported")
				}
				detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
				if !strings.Contains(detail, tc.wantError) {
					t.Fatalf("Delete diagnostic = %q, want %q", detail, tc.wantError)
				}
				var id types.String
				resp.State.GetAttribute(context.Background(), path.Root("id"), &id)
				if id.ValueString() != "inst-unit:demo" {
					t.Fatalf("state id = %q, want inst-unit:demo", id.ValueString())
				}
			}
			if got := observed(); strings.Join(got, ",") != strings.Join(tc.wantActions, ",") {
				t.Fatalf("Delete actions = %v, want %v", got, tc.wantActions)
			}
		})
	}
}

// vvpNamespaceUnreadableCollectionTestServer answers every DescribeNamespaces with the given body
// and records the actions, so the public Read and Delete entry points can be driven against an
// unreadable collection without a namespace object behind it.
func vvpNamespaceUnreadableCollectionTestServer(t *testing.T, body string) (*httptest.Server, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var actions []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.FormValue("Action")
		mu.Lock()
		actions = append(actions, action)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if action == "DescribeNamespaces" {
			fmt.Fprint(w, body)
			return
		}
		fmt.Fprint(w, `{"RequestId":"mock"}`)
	}))
	t.Cleanup(server.Close)
	return server, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), actions...)
	}
}

// vvpNamespaceUnreadableCollectionCases are the three response shapes the read decoding must refuse
// instead of treating them as "the namespace is gone".
func vvpNamespaceUnreadableCollectionCases() []struct {
	name    string
	body    string
	wantErr string
} {
	return []struct {
		name    string
		body    string
		wantErr string
	}{
		{name: "missing collection", body: `{"RequestId":"mock"}`, wantErr: "does not contain Namespaces"},
		{name: "null collection", body: `{"RequestId":"mock","Namespaces":null}`, wantErr: "is null"},
		{name: "mistyped collection", body: `{"RequestId":"mock","Namespaces":"unexpected"}`, wantErr: "unexpected type"},
	}
}

// TestUnitRealtimeComputeVvpNamespaceReadKeepsStateOnUnreadableCollection drives the public Read
// entry point: an omitted, null or mistyped Namespaces field is reported and the namespace stays in
// state instead of being removed as if it no longer existed.
func TestUnitRealtimeComputeVvpNamespaceReadKeepsStateOnUnreadableCollection(t *testing.T) {
	for _, tc := range vvpNamespaceUnreadableCollectionCases() {
		t.Run(tc.name, func(t *testing.T) {
			server, _ := vvpNamespaceUnreadableCollectionTestServer(t, tc.body)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)

			req := fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Read(context.Background(), req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("expected an unreadable response to be reported, got none")
			}
			detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, tc.wantErr) {
				t.Fatalf("expected a diagnostic containing %q, got %q", tc.wantErr, detail)
			}
			if resp.State.Raw.IsNull() {
				t.Fatalf("the read dropped the namespace from state")
			}
			var id types.String
			resp.State.GetAttribute(context.Background(), path.Root("id"), &id)
			if id.ValueString() != "inst-unit:demo" {
				t.Fatalf("state id = %q, want inst-unit:demo", id.ValueString())
			}
		})
	}
}

// TestUnitRealtimeComputeVvpNamespaceDeleteKeepsStateWithoutWriteOnUnreadableCollection drives the
// public Delete entry point: when the pre-delete read cannot be decoded the provider reports it,
// keeps the resource in state and never sends DeleteNamespace.
func TestUnitRealtimeComputeVvpNamespaceDeleteKeepsStateWithoutWriteOnUnreadableCollection(t *testing.T) {
	for _, tc := range vvpNamespaceUnreadableCollectionCases() {
		t.Run(tc.name, func(t *testing.T) {
			server, observed := vvpNamespaceUnreadableCollectionTestServer(t, tc.body)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)

			req := fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Delete(context.Background(), req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("expected the unreadable pre-delete read to be reported, got none")
			}
			detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, tc.wantErr) {
				t.Fatalf("expected a diagnostic containing %q, got %q", tc.wantErr, detail)
			}
			for _, action := range observed() {
				if action == "DeleteNamespace" {
					t.Fatalf("Delete sent DeleteNamespace although the pre-delete read was unreadable: %v", observed())
				}
			}
			if resp.State.Raw.IsNull() {
				t.Fatalf("the delete dropped the namespace from state")
			}
			var id types.String
			resp.State.GetAttribute(context.Background(), path.Root("id"), &id)
			if id.ValueString() != "inst-unit:demo" {
				t.Fatalf("state id = %q, want inst-unit:demo", id.ValueString())
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceDeleteRejectsMissingBusinessCode(t *testing.T) {
	var mu sync.Mutex
	var actions []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.FormValue("Action")
		mu.Lock()
		actions = append(actions, action)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if action == "DescribeNamespaces" {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"RequestId":"mock","Message":"Forbidden"}`)
			return
		}
		fmt.Fprint(w, `{"RequestId":"mock"}`)
	}))
	t.Cleanup(server.Close)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)

	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Delete(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("expected an unknown business error to be reported, got none")
	}
	mu.Lock()
	observed := append([]string(nil), actions...)
	mu.Unlock()
	for _, action := range observed {
		if action == "DeleteNamespace" {
			t.Fatalf("Delete sent DeleteNamespace although absence was not proven: %v", observed)
		}
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("the delete dropped the namespace from state")
	}
}

func TestUnitRealtimeComputeVvpNamespaceDeleteBusinessCodeClassification(t *testing.T) {
	for _, tc := range []struct {
		name              string
		body              string
		wantNotFound      bool
		wantLastNamespace bool
	}{
		{name: "missing business code", body: `{"RequestId":"mock","Message":"Forbidden"}`},
		{name: "empty business code", body: `{"RequestId":"mock","Code":"","Message":"Forbidden"}`},
		{name: "blank code with last namespace message", body: `{"RequestId":"mock","Code":" ","Message":"903054"}`},
		{name: "explicit last namespace", body: `{"RequestId":"mock","Code":"903054","Message":"last namespace"}`, wantLastNamespace: true},
		{name: "explicit resource not found", body: `{"RequestId":"mock","Code":"ResourceNotFound","Message":"missing"}`, wantNotFound: true},
		{name: "explicit namespace not found", body: `{"RequestId":"mock","Code":"ResourceNotFound.VvpNamespace","Message":"missing"}`, wantNotFound: true},
		{name: "confirmed parent workspace not found", body: `{"RequestId":"mock","Code":"903021","Message":"code: 400, 订单实例不存在 request id: mock"}`, wantNotFound: true},
		{name: "confirmed parent workspace not found with instance id", body: `{"RequestId":"mock","Code":"903021","Message":"code: 400, 订单实例[inst-unit]不存在 request id: mock"}`, wantNotFound: true},
		{name: "parent absence for another workspace", body: `{"RequestId":"mock","Code":"903021","Message":"订单实例[other-instance]不存在"}`},
		{name: "parent code with another semantic", body: `{"RequestId":"mock","Code":"903021","Message":"workspace is locked"}`},
		{name: "parent message with another code", body: `{"RequestId":"mock","Code":"Forbidden","Message":"订单实例不存在"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deleted := false
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.FormValue("Action") {
				case "DescribeNamespaces":
					if deleted {
						fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[]}`)
						return
					}
					fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","ResourceSpec":{"Cpu":1,"MemoryGB":4}}]}`)
				case "DeleteNamespace":
					deleted = true
					if tc.wantNotFound {
						w.WriteHeader(http.StatusNotFound)
					} else {
						w.WriteHeader(http.StatusForbidden)
					}
					fmt.Fprint(w, tc.body)
				default:
					fmt.Fprint(w, `{"RequestId":"mock"}`)
				}
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
			req := fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Delete(context.Background(), req, resp)

			if tc.wantNotFound {
				if resp.Diagnostics.HasError() {
					t.Fatalf("explicit not-found Delete returned diagnostics: %v", resp.Diagnostics)
				}
				if !resp.State.Raw.IsNull() {
					t.Fatal("explicit not-found Delete retained state")
				}
			} else {
				if !resp.Diagnostics.HasError() {
					t.Fatal("rejected Delete business error returned no diagnostics")
				}
				if resp.State.Raw.IsNull() {
					t.Fatal("rejected Delete business error dropped state")
				}
				diagnostics := fmt.Sprint(resp.Diagnostics)
				if tc.wantLastNamespace && !strings.Contains(diagnostics, "last valid namespace") {
					t.Fatalf("explicit 903054 returned unrelated diagnostics: %v", resp.Diagnostics)
				}
				if !tc.wantLastNamespace && strings.Contains(diagnostics, "last valid namespace") {
					t.Fatalf("blank or unknown business code was misclassified as 903054: %v", resp.Diagnostics)
				}
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceDeletePreReadParentWorkspaceClassification(t *testing.T) {
	for _, tc := range []struct {
		name     string
		body     string
		wantGone bool
	}{
		{name: "confirmed parent workspace not found", body: `{"RequestId":"mock","Code":"903021","Message":"code: 400, 订单实例不存在 request id: mock"}`, wantGone: true},
		{name: "confirmed parent workspace not found with instance id", body: `{"RequestId":"mock","Code":"903021","Message":"code: 400, 订单实例[inst-unit]不存在 request id: mock"}`, wantGone: true},
		{name: "parent absence for another workspace", body: `{"RequestId":"mock","Code":"903021","Message":"订单实例[other-instance]不存在"}`},
		{name: "parent code with another semantic", body: `{"RequestId":"mock","Code":"903021","Message":"workspace is locked"}`},
		{name: "parent message with another code", body: `{"RequestId":"mock","Code":"Forbidden","Message":"订单实例不存在"}`},
		{name: "last namespace refusal remains an error", body: `{"RequestId":"mock","Code":"903054","Message":"last namespace"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var actions []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				action := r.FormValue("Action")
				mu.Lock()
				actions = append(actions, action)
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				if action == "DescribeNamespaces" {
					w.WriteHeader(http.StatusBadRequest)
					fmt.Fprint(w, tc.body)
					return
				}
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)

			mu.Lock()
			observed := append([]string(nil), actions...)
			mu.Unlock()
			for _, action := range observed {
				if action == "DeleteNamespace" {
					t.Fatalf("Delete sent DeleteNamespace after a failed pre-read: %v", observed)
				}
			}
			if tc.wantGone {
				if resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
					t.Fatalf("parent absence diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
				}
			} else if !resp.Diagnostics.HasError() || !resp.State.Raw.Equal(value) {
				t.Fatalf("non-parent-absence diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceDeleteGoneWaitParentWorkspaceClassification(t *testing.T) {
	for _, tc := range []struct {
		name     string
		body     string
		wantGone bool
	}{
		{name: "confirmed parent workspace not found", body: `{"RequestId":"mock","Code":"903021","Message":"code: 400, 订单实例不存在 request id: mock"}`, wantGone: true},
		{name: "confirmed parent workspace not found with instance id", body: `{"RequestId":"mock","Code":"903021","Message":"code: 400, 订单实例[inst-unit]不存在 request id: mock"}`, wantGone: true},
		{name: "parent absence for another workspace", body: `{"RequestId":"mock","Code":"903021","Message":"订单实例[other-instance]不存在"}`},
		{name: "parent code with another semantic", body: `{"RequestId":"mock","Code":"903021","Message":"workspace is locked"}`},
		{name: "parent message with another code", body: `{"RequestId":"mock","Code":"Forbidden","Message":"订单实例不存在"}`},
		{name: "last namespace refusal remains an error", body: `{"RequestId":"mock","Code":"903054","Message":"last namespace"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			describeCalls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.FormValue("Action") {
				case "DescribeNamespaces":
					describeCalls++
					if describeCalls == 1 {
						fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","ResourceSpec":{"Cpu":1,"MemoryGB":4}}]}`)
						return
					}
					w.WriteHeader(http.StatusBadRequest)
					fmt.Fprint(w, tc.body)
				case "DeleteNamespace":
					fmt.Fprint(w, `{"RequestId":"mock"}`)
				default:
					fmt.Fprint(w, `{"RequestId":"mock"}`)
				}
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)

			if describeCalls != 2 {
				t.Fatalf("DescribeNamespaces calls = %d, want pre-read and gone-wait", describeCalls)
			}
			if tc.wantGone {
				if resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
					t.Fatalf("parent absence diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
				}
			} else if !resp.Diagnostics.HasError() || !resp.State.Raw.Equal(value) {
				t.Fatalf("non-parent-absence diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceDeletePreReadParentWorkspaceIDSource(t *testing.T) {
	for _, tc := range []struct {
		name               string
		responseInstanceId string
		wantGone           bool
	}{
		{name: "current composite id converges", responseInstanceId: "inst-current", wantGone: true},
		{name: "stale attribute id preserves state", responseInstanceId: "inst-other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requestInstanceId, deleteCalls := "", 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.FormValue("Action") {
				case "DescribeNamespaces":
					requestInstanceId = r.FormValue("InstanceId")
					w.WriteHeader(http.StatusBadRequest)
					fmt.Fprintf(w, `{"RequestId":"mock","Code":"903021","Message":"订单实例[%s]不存在"}`, tc.responseInstanceId)
				case "DeleteNamespace":
					deleteCalls++
					fmt.Fprint(w, `{"RequestId":"mock"}`)
				}
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceTestValueWithIdentity(t, sch, "inst-current:demo", "inst-other")
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
			if requestInstanceId != "inst-current" || deleteCalls != 0 {
				t.Fatalf("requestInstanceId=%q deleteCalls=%d", requestInstanceId, deleteCalls)
			}
			if tc.wantGone {
				if resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
					t.Fatalf("current parent absence diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
				}
			} else if !resp.Diagnostics.HasError() || !resp.State.Raw.Equal(value) {
				t.Fatalf("stale parent error diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceDeleteErrorParentWorkspaceIDSource(t *testing.T) {
	for _, tc := range []struct {
		name               string
		responseInstanceId string
		wantGone           bool
	}{
		{name: "current composite id converges", responseInstanceId: "inst-current", wantGone: true},
		{name: "stale attribute id preserves state", responseInstanceId: "inst-other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requestInstanceId, describeCalls, deleteCalls := "", 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.FormValue("Action") {
				case "DescribeNamespaces":
					describeCalls++
					requestInstanceId = r.FormValue("InstanceId")
					if describeCalls == 1 {
						fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-current","Namespace":"demo","Status":"SUCCESS","ResourceSpec":{"Cpu":1,"MemoryGB":4}}]}`)
					} else {
						fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[]}`)
					}
				case "DeleteNamespace":
					deleteCalls++
					w.WriteHeader(http.StatusBadRequest)
					fmt.Fprintf(w, `{"RequestId":"mock","Code":"903021","Message":"订单实例[%s]不存在"}`, tc.responseInstanceId)
				}
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceTestValueWithIdentity(t, sch, "inst-current:demo", "inst-other")
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
			if requestInstanceId != "inst-current" || deleteCalls != 1 {
				t.Fatalf("requestInstanceId=%q deleteCalls=%d", requestInstanceId, deleteCalls)
			}
			if tc.wantGone {
				if resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() || describeCalls != 2 {
					t.Fatalf("current parent absence diagnostics=%v state=%v describeCalls=%d", resp.Diagnostics, resp.State.Raw, describeCalls)
				}
			} else if !resp.Diagnostics.HasError() || !resp.State.Raw.Equal(value) || describeCalls != 1 {
				t.Fatalf("stale parent error diagnostics=%v state=%v describeCalls=%d", resp.Diagnostics, resp.State.Raw, describeCalls)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceDeleteGoneWaitParentWorkspaceIDSource(t *testing.T) {
	for _, tc := range []struct {
		name               string
		responseInstanceId string
		wantGone           bool
	}{
		{name: "current composite id converges", responseInstanceId: "inst-current", wantGone: true},
		{name: "stale attribute id preserves state", responseInstanceId: "inst-other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requestInstanceId, describeCalls := "", 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.FormValue("Action") {
				case "DescribeNamespaces":
					describeCalls++
					requestInstanceId = r.FormValue("InstanceId")
					if describeCalls == 1 {
						fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-current","Namespace":"demo","Status":"SUCCESS","ResourceSpec":{"Cpu":1,"MemoryGB":4}}]}`)
					} else {
						w.WriteHeader(http.StatusBadRequest)
						fmt.Fprintf(w, `{"RequestId":"mock","Code":"903021","Message":"订单实例[%s]不存在"}`, tc.responseInstanceId)
					}
				case "DeleteNamespace":
					fmt.Fprint(w, `{"RequestId":"mock"}`)
				}
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceTestValueWithIdentity(t, sch, "inst-current:demo", "inst-other")
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
			if requestInstanceId != "inst-current" || describeCalls != 2 {
				t.Fatalf("requestInstanceId=%q describeCalls=%d", requestInstanceId, describeCalls)
			}
			if tc.wantGone {
				if resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
					t.Fatalf("current parent absence diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
				}
			} else if !resp.Diagnostics.HasError() || !resp.State.Raw.Equal(value) {
				t.Fatalf("stale parent error diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceDeleteGoneWaitRetriesPaginationCountMismatch(t *testing.T) {
	for _, tc := range []struct {
		name              string
		inconsistentReads int
		deleteTimeout     interface{}
		responseBody      string
		wantGone          bool
		wantDescribeCalls int
		wantError         string
		maxElapsed        time.Duration
	}{
		{name: "one inconsistent page then absent", inconsistentReads: 1, deleteTimeout: "1m", wantGone: true, wantDescribeCalls: 3},
		{name: "persistent inconsistent page keeps state", inconsistentReads: -1, deleteTimeout: "8s", wantDescribeCalls: 2, wantError: "reports 1 namespaces"},
		{name: "invalid total page is not retried", deleteTimeout: "8s", responseBody: `{"RequestId":"mock","TotalCount":1,"TotalPage":0,"PageSize":100,"Namespaces":[]}`, wantDescribeCalls: 2, wantError: "TotalPage is 0", maxElapsed: 7 * time.Second},
		{name: "invalid page capacity is not retried", deleteTimeout: "8s", responseBody: `{"RequestId":"mock","TotalCount":2,"TotalPage":1,"PageSize":1,"Namespaces":[]}`, wantDescribeCalls: 2, wantError: "cannot cover them", maxElapsed: 7 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			started := time.Now()
			describeCalls, deleteCalls := 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.FormValue("Action") {
				case "DescribeNamespaces":
					describeCalls++
					if describeCalls == 1 {
						fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","ResourceSpec":{"Cpu":1,"MemoryGB":4}}]}`)
						return
					}
					if tc.responseBody != "" {
						fmt.Fprint(w, tc.responseBody)
						return
					}
					if tc.inconsistentReads < 0 || describeCalls-1 <= tc.inconsistentReads {
						fmt.Fprint(w, `{"RequestId":"mock","TotalCount":1,"TotalPage":1,"PageSize":100,"Namespaces":[]}`)
						return
					}
					fmt.Fprint(w, `{"RequestId":"mock","TotalCount":0,"TotalPage":0,"PageSize":100,"Namespaces":[]}`)
				case "DeleteNamespace":
					deleteCalls++
					fmt.Fprint(w, `{"RequestId":"mock"}`)
				}
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValueForSideWithIdentityAndTimeouts(t, sch, "1m", tc.deleteTimeout, 1, 4, "elastic", "inst-unit:demo", "inst-unit")
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
			if deleteCalls != 1 || describeCalls != tc.wantDescribeCalls {
				t.Fatalf("deleteCalls=%d describeCalls=%d, want 1 and %d", deleteCalls, describeCalls, tc.wantDescribeCalls)
			}
			if tc.wantGone {
				if resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
					t.Fatalf("transient mismatch diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
				}
			} else {
				if !resp.Diagnostics.HasError() || !resp.State.Raw.Equal(value) || !strings.Contains(fmt.Sprint(resp.Diagnostics), tc.wantError) {
					t.Fatalf("persistent or invalid page diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
				}
				if tc.maxElapsed > 0 && time.Since(started) > tc.maxElapsed {
					t.Fatalf("invalid page was retried until the deadline: elapsed=%s", time.Since(started))
				}
			}
		})
	}
}

// vvpNamespaceShrinkingTotalPageServer answers page 1 with TotalPage 2 and page 2 with TotalPage 1,
// both carrying one non-target row and no TotalCount: the collection cannot shrink below the page
// the service just returned, so a complete search must not be concluded from that page.
func vvpNamespaceShrinkingTotalPageServer(t *testing.T) (*httptest.Server, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var actions []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.FormValue("Action")
		mu.Lock()
		actions = append(actions, action)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if action != "DescribeNamespaces" {
			fmt.Fprint(w, `{"RequestId":"mock"}`)
			return
		}
		if r.FormValue("PageIndex") == "2" {
			fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"other","Namespace":"other","Status":"SUCCESS"}],"TotalPage":1,"PageIndex":2}`)
			return
		}
		fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"other","Namespace":"other","Status":"SUCCESS"}],"TotalPage":2,"PageIndex":1}`)
	}))
	t.Cleanup(server.Close)
	return server, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), actions...)
	}
}

// TestUnitRealtimeComputeVvpNamespaceReadRejectsShrinkingTotalPage pins that a positive TotalPage
// below the page just read is reported instead of being taken as the last page: otherwise the read
// would conclude absence and remove a live namespace from state.
func TestUnitRealtimeComputeVvpNamespaceReadRejectsShrinkingTotalPage(t *testing.T) {
	server, _ := vvpNamespaceShrinkingTotalPageServer(t)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)

	req := fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Read(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("expected the shrinking page count to be reported, got none")
	}
	detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "TotalPage") {
		t.Fatalf("expected a TotalPage diagnostic, got %q", detail)
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("the read removed the namespace from state although the page count was contradictory")
	}
	var cpu types.Int64
	if err := resp.State.GetAttribute(context.Background(), path.Root("resource_spec").AtListIndex(0).AtName("cpu"), &cpu); err != nil {
		t.Fatalf("reading the retained spec: %v", err)
	}
	if cpu.ValueInt64() != 1 {
		t.Fatalf("state resource_spec.cpu = %d, want the previous 1", cpu.ValueInt64())
	}
}

// TestUnitRealtimeComputeVvpNamespaceDeleteRejectsShrinkingTotalPage drives the public Delete entry
// point: a pre-delete read whose page count shrinks is reported, the resource stays in state and
// DeleteNamespace is never sent.
func TestUnitRealtimeComputeVvpNamespaceDeleteRejectsShrinkingTotalPage(t *testing.T) {
	server, observed := vvpNamespaceShrinkingTotalPageServer(t)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)

	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Delete(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("expected the shrinking page count to be reported, got none")
	}
	detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "TotalPage") {
		t.Fatalf("expected a TotalPage diagnostic, got %q", detail)
	}
	for _, action := range observed() {
		if action == "DeleteNamespace" {
			t.Fatalf("Delete sent DeleteNamespace although absence was not proven: %v", observed())
		}
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("the delete dropped the namespace from state")
	}
}

// TestUnitRealtimeComputeVvpNamespaceReadSelectsRequestedParentOnSamePage pins that a same-name
// namespace of another workspace on the same page is scoped out before duplicate detection: the
// requested parent must still be selectable, while a duplicate inside the requested parent stays an
// error (covered by the walking reader tests with a single parent).
func TestUnitRealtimeComputeVvpNamespaceReadSelectsRequestedParentOnSamePage(t *testing.T) {
	body := `{"RequestId":"mock","Namespaces":[` +
		`{"InstanceId":"other-instance","Namespace":"demo","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":8,"MemoryGB":32},"Tags":[]},` +
		`{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}` +
		`],"TotalPage":1,"PageIndex":1,"TotalCount":2}`
	server, _ := vvpNamespaceUnreadableCollectionTestServer(t, body)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)

	req := fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Read(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a same-name row of another parent must not make the requested one ambiguous: %v", resp.Diagnostics)
	}
	var cpu types.Int64
	if err := resp.State.GetAttribute(context.Background(), path.Root("resource_spec").AtListIndex(0).AtName("cpu"), &cpu); err != nil {
		t.Fatalf("reading the selected spec: %v", err)
	}
	if cpu.ValueInt64() != 2 {
		t.Fatalf("state resource_spec.cpu = %d, want 2 from the requested parent", cpu.ValueInt64())
	}
	var id types.String
	if err := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); err != nil {
		t.Fatalf("reading the state id: %v", err)
	}
	if id.ValueString() != "inst-unit:demo" {
		t.Fatalf("state id = %q, want inst-unit:demo", id.ValueString())
	}
}

// TestUnitRealtimeComputeVvpNamespaceReadKeepsStateOnWrongTypedRowFields pins that a row whose
// consumed fields cannot be converted is reported and the previous state is kept: silently mapping a
// wrong type to null/empty would overwrite a valid resource_spec and cause a spurious resize.
func TestUnitRealtimeComputeVvpNamespaceReadKeepsStateOnWrongTypedRowFields(t *testing.T) {
	validRow := `{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","GmtCreate":1700000000,"GmtModified":1700000000,"Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"ResourceUsed":{"Cpu":0,"Cu":0,"MemoryGB":0},"Tags":[]}`
	cases := []struct {
		name    string
		row     string
		wantErr string
		wantCPU int64
		wantTag string
	}{
		{
			name:    "ResourceSpec is not a collection",
			row:     `{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","ResourceSpec":"unexpected"}`,
			wantErr: "ResourceSpec field has unexpected type",
		},
		{
			name:    "ResourceSpec element is not an object",
			row:     `{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","ResourceSpec":["unexpected"]}`,
			wantErr: "ResourceSpec[0] element has unexpected type",
		},
		{
			name:    "ResourceSpec cpu has the wrong type",
			row:     `{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","ResourceSpec":{"Cpu":"two","MemoryGB":8}}`,
			wantErr: `Cpu value "two" is not an integer`,
		},
		{
			name:    "ResourceUsed is not a collection",
			row:     `{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","ResourceUsed":"unexpected"}`,
			wantErr: "ResourceUsed field has unexpected type",
		},
		{
			name:    "Tags is not a collection",
			row:     `{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Tags":"unexpected"}`,
			wantErr: "Tags field has unexpected type",
		},
		{
			name:    "Tags element is not an object",
			row:     `{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Tags":["unexpected"]}`,
			wantErr: "Tags[0] element has unexpected type",
		},
		{
			name:    "Ha has the wrong type",
			row:     `{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Ha":"false"}`,
			wantErr: "Ha field has unexpected type",
		},
		{
			name:    "GmtCreate has the wrong type",
			row:     `{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","GmtCreate":"yesterday"}`,
			wantErr: `the GmtCreate value "yesterday" is not an integer`,
		},
		{
			name:    "Status has the wrong type",
			row:     `{"InstanceId":"inst-unit","Namespace":"demo","Status":1}`,
			wantErr: "Status field has unexpected type",
		},
		{
			// GmtCreate/GmtModified have been observed as numeric strings; parsing keeps the value.
			name:    "numeric string counter is accepted",
			row:     `{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","GmtCreate":"1700000000","GmtModified":"1700000000","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}`,
			wantCPU: 2,
		},
		{
			name:    "valid row with tags",
			row:     `{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","GmtCreate":1700000000,"GmtModified":1700000000,"Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[{"Key":"env","Value":"prod"}]}`,
			wantCPU: 2,
			wantTag: "env",
		},
		{
			name:    "valid control",
			row:     validRow,
			wantCPU: 2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"RequestId":"mock","Namespaces":[%s],"TotalPage":1,"PageIndex":1,"TotalCount":1}`, tc.row)
			server, _ := vvpNamespaceUnreadableCollectionTestServer(t, body)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)

			req := fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Read(context.Background(), req, resp)

			if tc.wantErr != "" {
				if !resp.Diagnostics.HasError() {
					t.Fatalf("expected a wrong-typed field to be reported, got none")
				}
				detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
				if !strings.Contains(detail, tc.wantErr) {
					t.Fatalf("expected a diagnostic containing %q, got %q", tc.wantErr, detail)
				}
				if resp.State.Raw.IsNull() {
					t.Fatalf("the read removed the namespace from state")
				}
				var cpu types.Int64
				if err := resp.State.GetAttribute(context.Background(), path.Root("resource_spec").AtListIndex(0).AtName("cpu"), &cpu); err != nil {
					t.Fatalf("reading the retained spec: %v", err)
				}
				if cpu.ValueInt64() != 1 {
					t.Fatalf("state resource_spec.cpu = %d, want the previous 1", cpu.ValueInt64())
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			var cpu types.Int64
			if err := resp.State.GetAttribute(context.Background(), path.Root("resource_spec").AtListIndex(0).AtName("cpu"), &cpu); err != nil {
				t.Fatalf("reading the decoded spec: %v", err)
			}
			if cpu.ValueInt64() != tc.wantCPU {
				t.Fatalf("state resource_spec.cpu = %d, want %d", cpu.ValueInt64(), tc.wantCPU)
			}
			if tc.wantTag != "" {
				var tagValue types.String
				if err := resp.State.GetAttribute(context.Background(), path.Root("tags").AtMapKey(tc.wantTag), &tagValue); err != nil {
					t.Fatalf("reading the decoded tag %q: %v", tc.wantTag, err)
				}
				if tagValue.ValueString() != "prod" {
					t.Fatalf("state tags[%q] = %q, want prod", tc.wantTag, tagValue.ValueString())
				}
			}
		})
	}
}

// vvpNamespaceCreateRecoveryTestServer answers CreateNamespace with an uncertain outcome while
// DescribeNamespaces lists the namespace afterwards. The provider must retain the recovered identity
// in state while reporting that the product cannot prove which request created the object.
func vvpNamespaceCreateRecoveryTestServer(t *testing.T, createStatus int, createBody string) (*httptest.Server, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var actions []string
	created := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.FormValue("Action")
		mu.Lock()
		actions = append(actions, action)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if action == "CreateNamespace" {
			mu.Lock()
			created = true
			mu.Unlock()
			w.WriteHeader(createStatus)
			fmt.Fprint(w, createBody)
			return
		}
		mu.Lock()
		present := created
		mu.Unlock()
		if !present {
			// The ownership guard reads the identity before the write; it must not exist yet. The
			// read after the injected failure therefore sees only the object the failed write may
			// have created, whose identity must remain tracked.
			fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[]}`)
			return
		}
		fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Ha":false,"GmtCreate":1700000000,"GmtModified":1700000000,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"ResourceUsed":{"Cpu":0,"Cu":0,"MemoryGB":0},"Tags":[]}]}`)
	}))
	t.Cleanup(server.Close)
	return server, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), actions...)
	}
}

// vvpNamespaceCreateTestValue builds a create plan for the unit recovery test.
func vvpNamespaceCreateTestValue(t *testing.T, sch fwschema.Schema, createTimeout string, cpu, memoryGb int64) tftypes.Value {
	t.Helper()
	objectType, ok := sch.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema does not describe an object")
	}
	specListType, ok := objectType.AttributeTypes["resource_spec"].(tftypes.List)
	if !ok {
		t.Fatalf("resource_spec is not a list: %T", objectType.AttributeTypes["resource_spec"])
	}
	spec := tftypes.NewValue(specListType, []tftypes.Value{
		tftypes.NewValue(specListType.ElementType, map[string]tftypes.Value{
			"cpu":       tftypes.NewValue(tftypes.Number, cpu),
			"memory_gb": tftypes.NewValue(tftypes.Number, memoryGb),
		}),
	})
	timeouts := tftypes.NewValue(objectType.AttributeTypes["timeouts"], map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, createTimeout),
		"update": tftypes.NewValue(tftypes.String, nil),
		"delete": tftypes.NewValue(tftypes.String, nil),
	})
	return tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                       tftypes.NewValue(tftypes.String, nil),
		"gmt_create":               tftypes.NewValue(tftypes.Number, nil),
		"gmt_modified":             tftypes.NewValue(tftypes.Number, nil),
		"ha":                       tftypes.NewValue(tftypes.Bool, false),
		"instance_id":              tftypes.NewValue(tftypes.String, "inst-unit"),
		"namespace":                tftypes.NewValue(tftypes.String, "demo"),
		"resource_spec":            spec,
		"guaranteed_resource_spec": tftypes.NewValue(objectType.AttributeTypes["guaranteed_resource_spec"], nil),
		"elastic_resource_spec":    tftypes.NewValue(objectType.AttributeTypes["elastic_resource_spec"], nil),
		"resource_used":            tftypes.NewValue(objectType.AttributeTypes["resource_used"], nil),
		"status":                   tftypes.NewValue(objectType.AttributeTypes["status"], nil),
		"tags":                     tftypes.NewValue(objectType.AttributeTypes["tags"], nil),
		"timeouts":                 timeouts,
	})
}

// TestUnitRealtimeComputeVvpNamespaceCreateUncertainExistingIdentityIsTracked drives the public
// Create path through uncertain write outcomes while the identity exists. The provider must report
// the uncertainty and retain the recovered identity so the remote object is not orphaned.
func TestUnitRealtimeComputeVvpNamespaceCreateUncertainExistingIdentityIsTracked(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "server error", status: http.StatusInternalServerError, body: `{"RequestId":"mock","Code":"InternalError","Message":"mock create failure"}`},
		{name: "unreadable server error", status: http.StatusServiceUnavailable, body: `{not-json`},
		{name: "malformed success response", status: http.StatusOK, body: `{not-json`},
		{name: "non-object success response", status: http.StatusOK, body: `[]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, observed := vvpNamespaceCreateRecoveryTestServer(t, tc.status, tc.body)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			planValue := vvpNamespaceCreateTestValue(t, sch, "5s", 2, 8)

			req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
			res.Create(context.Background(), req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("a create whose ownership cannot be proven must be reported")
			}
			detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
			for _, want := range []string{"uncertain", "workspace owner", "recorded this identity in Terraform state", "coordinate with its owner", "tainted", "destroying and recreating", "DeleteNamespace and CreateNamespace", "ownership remains unresolved", "untaint"} {
				if !strings.Contains(detail, want) {
					t.Fatalf("expected the diagnostic to contain %q, got %q", want, detail)
				}
			}
			if strings.Contains(detail, "terraform import") {
				t.Fatalf("a tracked namespace must not require manual import: %q", detail)
			}
			if resp.State.Raw.IsNull() {
				t.Fatalf("the recovered namespace identity was left out of state")
			}
			var id types.String
			if err := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); err != nil {
				t.Fatalf("reading the recovered identity: %v", err)
			}
			if id.ValueString() != "inst-unit:demo" {
				t.Fatalf("state id = %q, want inst-unit:demo", id.ValueString())
			}
			actions := observed()
			creates, reads := 0, 0
			for _, action := range actions {
				switch action {
				case "CreateNamespace":
					creates++
				case "DescribeNamespaces":
					reads++
				}
			}
			if creates != 1 {
				t.Fatalf("CreateNamespace calls = %d, want exactly 1: %v", creates, actions)
			}
			if reads < 2 {
				t.Fatalf("the ownership guard and the uncertainty lookup must both read: %v", actions)
			}
		})
	}
}

type vvpNamespaceCoreTestProvider struct {
	client *connectivity.AliyunClient
}

func (p *vvpNamespaceCoreTestProvider) Metadata(ctx context.Context, req fwprovider.MetadataRequest, resp *fwprovider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *vvpNamespaceCoreTestProvider) Schema(ctx context.Context, req fwprovider.SchemaRequest, resp *fwprovider.SchemaResponse) {
	resp.Schema = fwproviderschema.Schema{}
}

func (p *vvpNamespaceCoreTestProvider) Configure(ctx context.Context, req fwprovider.ConfigureRequest, resp *fwprovider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

func (p *vvpNamespaceCoreTestProvider) Resources(ctx context.Context) []func() fwresource.Resource {
	return []func() fwresource.Resource{realtimecompute.NewVvpNamespaceResource}
}

func (p *vvpNamespaceCoreTestProvider) DataSources(ctx context.Context) []func() fwdatasource.DataSource {
	return nil
}

type vvpNamespaceCoreCancellationServer struct {
	tfprotov5.ProviderServer
	mu     sync.Mutex
	cancel context.CancelFunc
}

func (s *vvpNamespaceCoreCancellationServer) ApplyResourceChange(ctx context.Context, req *tfprotov5.ApplyResourceChangeRequest) (*tfprotov5.ApplyResourceChangeResponse, error) {
	ctx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()
	defer func() {
		cancel()
		s.mu.Lock()
		s.cancel = nil
		s.mu.Unlock()
	}()
	return s.ProviderServer.ApplyResourceChange(ctx, req)
}

func (s *vvpNamespaceCoreCancellationServer) cancelApply() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

func vvpNamespaceCoreRecoveryTestServer(t *testing.T, cancelFirstCreate func(), failRecoveryReads int) (*httptest.Server, func() ([]string, int, int, bool)) {
	t.Helper()
	var mu sync.Mutex
	var actions []string
	creates, deletes, describeReads := 0, 0, 0
	present := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.FormValue("Action")
		w.Header().Set("Content-Type", "application/json")
		mu.Lock()
		actions = append(actions, action)
		switch action {
		case "CreateNamespace":
			creates++
			present = true
			firstCreate := creates == 1
			mu.Unlock()
			if firstCreate && cancelFirstCreate != nil {
				cancelFirstCreate()
				select {
				case <-r.Context().Done():
				case <-time.After(2 * time.Second):
					t.Errorf("client did not cancel the in-flight CreateNamespace request")
				}
				return
			}
			if firstCreate {
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprint(w, `{"RequestId":"mock","Code":"InternalError","Message":"mock create failure"}`)
				return
			}
			fmt.Fprint(w, `{"RequestId":"mock"}`)
		case "DeleteNamespace":
			deletes++
			present = false
			mu.Unlock()
			fmt.Fprint(w, `{"RequestId":"mock"}`)
		case "DescribeNamespaces":
			describeReads++
			currentRead := describeReads
			failRead := currentRead >= 2 && failRecoveryReads > 0
			if failRead {
				failRecoveryReads--
			}
			presentAtRead := present
			mu.Unlock()
			if failRead {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"RequestId":"mock","Code":"InvalidParameter","Message":"mock recovery read failure"}`)
				return
			}
			if !presentAtRead {
				fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[]}`)
				return
			}
			fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Ha":false,"GmtCreate":1700000000,"GmtModified":1700000000,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"ResourceUsed":{"Cpu":0,"Cu":0,"MemoryGB":0},"Tags":[]}]}`)
		default:
			mu.Unlock()
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"RequestId":"mock","Code":"UnexpectedAction","Message":%q}`, action)
		}
	}))
	t.Cleanup(server.Close)
	return server, func() ([]string, int, int, bool) {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), actions...), creates, deletes, present
	}
}

const vvpNamespaceCoreRecoveryConfig = `
resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = "inst-unit"
  namespace   = "demo"
  ha          = false

  resource_spec = [
    {
      cpu       = 2
      memory_gb = 8
    }
  ]

  timeouts {
    create = "1m"
    update = "1m"
    delete = "1m"
  }
}
`

// ci:terraform-cli
func TestUnitRealtimeComputeVvpNamespaceCreateUncertainCoreReplacementLifecycle(t *testing.T) {
	server, observed := vvpNamespaceCoreRecoveryTestServer(t, nil, 0)
	client := vvpNamespaceTestClient(t, server.URL)
	vvpNamespaceTestUncertainCoreReplacementLifecycle(t, observed, providerserver.NewProtocol5WithError(&vvpNamespaceCoreTestProvider{client: client}))
}

// ci:terraform-cli
func TestUnitRealtimeComputeVvpNamespaceCreateRecoveryFailureCoreReplacementLifecycle(t *testing.T) {
	server, observed := vvpNamespaceCoreRecoveryTestServer(t, nil, 1)
	client := vvpNamespaceTestClient(t, server.URL)
	vvpNamespaceTestUncertainCoreReplacementLifecycle(t, observed, providerserver.NewProtocol5WithError(&vvpNamespaceCoreTestProvider{client: client}))
}

// ci:terraform-cli
func TestUnitRealtimeComputeVvpNamespaceCreateCancellationCoreReplacementLifecycle(t *testing.T) {
	cancellationServer := &vvpNamespaceCoreCancellationServer{}
	server, observed := vvpNamespaceCoreRecoveryTestServer(t, cancellationServer.cancelApply, 0)
	client := vvpNamespaceTestClient(t, server.URL)
	providerFactory := func() (tfprotov5.ProviderServer, error) {
		providerServer, err := providerserver.NewProtocol5WithError(&vvpNamespaceCoreTestProvider{client: client})()
		cancellationServer.ProviderServer = providerServer
		return cancellationServer, err
	}
	vvpNamespaceTestUncertainCoreReplacementLifecycle(t, observed, providerFactory)
}

func vvpNamespaceTestUncertainCoreReplacementLifecycle(t *testing.T, observed func() ([]string, int, int, bool), providerFactory func() (tfprotov5.ProviderServer, error)) {
	t.Helper()
	resourceId := "alicloud_realtime_compute_vvp_namespace.default"

	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: map[string]func() (tfprotov5.ProviderServer, error){
			"alicloud": providerFactory,
		},
		Steps: []resource.TestStep{
			{
				Config:      vvpNamespaceCoreRecoveryConfig,
				ExpectError: regexp.MustCompile(`(?s)create result is uncertain.*tainted.*destroying and recreating`),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: func(s *terraform.State) error {
					rs := s.RootModule().Resources[resourceId]
					if rs == nil || rs.Primary == nil {
						return fmt.Errorf("the recovered namespace was not persisted in Core state")
					}
					if rs.Primary.ID != "inst-unit:demo" {
						return fmt.Errorf("persisted id = %q, want inst-unit:demo", rs.Primary.ID)
					}
					if !rs.Primary.Tainted {
						return fmt.Errorf("the recovered namespace was not tainted after the Create error")
					}
					actions, creates, deletes, present := observed()
					if creates != 1 || deletes != 0 || !present {
						return fmt.Errorf("after recovery: creates=%d deletes=%d present=%t actions=%v", creates, deletes, present, actions)
					}
					return nil
				},
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
			},
			{
				Config: vvpNamespaceCoreRecoveryConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: func(s *terraform.State) error {
					rs := s.RootModule().Resources[resourceId]
					if rs == nil || rs.Primary == nil {
						return fmt.Errorf("the replacement namespace is absent from Core state")
					}
					if rs.Primary.ID != "inst-unit:demo" || rs.Primary.Tainted {
						return fmt.Errorf("replacement state id=%q tainted=%t", rs.Primary.ID, rs.Primary.Tainted)
					}
					actions, creates, deletes, present := observed()
					if creates != 2 || deletes != 1 || !present {
						return fmt.Errorf("after replacement: creates=%d deletes=%d present=%t actions=%v", creates, deletes, present, actions)
					}
					return nil
				},
			},
		},
		CheckDestroy: func(s *terraform.State) error {
			actions, creates, deletes, present := observed()
			if creates != 2 || deletes != 2 || present {
				return fmt.Errorf("after cleanup: creates=%d deletes=%d present=%t actions=%v", creates, deletes, present, actions)
			}
			return nil
		},
	})
}

// TestUnitRealtimeComputeVvpNamespaceCreateAbsentIdentityClassification distinguishes uncertain
// writes from deterministic rejections. An identity that stays invisible is retained as tainted for
// uncertain outcomes; a deterministic rejection writes no state and performs no recovery read.
func TestUnitRealtimeComputeVvpNamespaceCreateAbsentIdentityClassification(t *testing.T) {
	for _, tc := range []struct {
		name      string
		status    int
		body      string
		wantError string
		wantReads int
		uncertain bool
	}{
		{name: "server error", status: http.StatusInternalServerError, body: `{"RequestId":"mock","Code":"InternalError","Message":"mock create failure"}`, wantError: "mock create failure", wantReads: 2, uncertain: true},
		{name: "unreadable server error", status: http.StatusServiceUnavailable, body: `{not-json`, wantError: "invalid character", wantReads: 2, uncertain: true},
		{name: "malformed success response", status: http.StatusOK, body: `{not-json`, wantError: "invalid character", wantReads: 2, uncertain: true},
		{name: "non-object success response", status: http.StatusOK, body: `[]`, wantError: "instead of a JSON object", wantReads: 2, uncertain: true},
		{name: "malformed rejection", status: http.StatusBadRequest, body: `{not-json`, wantError: "rpc request was rejected", wantReads: 1},
		{name: "malformed redirect", status: http.StatusFound, body: `{not-json`, wantError: "rpc request was rejected", wantReads: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			creates, reads := 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				action := r.FormValue("Action")
				mu.Lock()
				if action == "CreateNamespace" {
					creates++
				} else if action == "DescribeNamespaces" {
					reads++
				}
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				if action == "CreateNamespace" {
					w.WriteHeader(tc.status)
					fmt.Fprint(w, tc.body)
					return
				}
				fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[]}`)
			}))
			t.Cleanup(func() {
				server.CloseClientConnections()
				server.Close()
			})

			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			planValue := vvpNamespaceCreateTestValue(t, sch, "5s", 2, 8)
			req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
			res.Create(context.Background(), req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("a failed create must be reported")
			}
			detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, "CreateNamespace") || !strings.Contains(detail, tc.wantError) {
				t.Fatalf("expected the original write failure containing %q, got %q", tc.wantError, detail)
			}
			if tc.uncertain {
				if !strings.Contains(detail, "create result is uncertain") || !strings.Contains(detail, "tainted") {
					t.Fatalf("uncertain absence returned unrelated diagnostics: %s", detail)
				}
				var id types.String
				if err := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); err != nil || id.ValueString() != "inst-unit:demo" {
					t.Fatalf("uncertain absence id=%q err=%v", id.ValueString(), err)
				}
			} else if !resp.State.Raw.IsNull() {
				t.Fatalf("a deterministic rejection must not write state")
			}
			mu.Lock()
			defer mu.Unlock()
			if creates != 1 {
				t.Fatalf("CreateNamespace calls = %d, want exactly 1", creates)
			}
			if tc.uncertain && reads < tc.wantReads || !tc.uncertain && reads != tc.wantReads {
				t.Fatalf("DescribeNamespaces calls = %d, want %d (uncertain=%t)", reads, tc.wantReads, tc.uncertain)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceCreateUncertainDelayedVisibilityIsTracked(t *testing.T) {
	creates, readsAfterCreate := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.FormValue("Action")
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "CreateNamespace":
			creates++
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"RequestId":"mock","Code":"InternalError","Message":"mock lost create response"}`)
		case "DescribeNamespaces":
			if creates == 0 {
				fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[]}`)
				return
			}
			readsAfterCreate++
			if readsAfterCreate == 1 {
				fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[]}`)
				return
			}
			fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"CREATING","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}]}`)
		default:
			fmt.Fprint(w, `{"RequestId":"mock"}`)
		}
	}))
	t.Cleanup(server.Close)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	planValue := vvpNamespaceCreateTestValue(t, sch, "5s", 2, 8)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
	res.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}}, resp)

	diagnostics := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "create result is uncertain") ||
		!strings.Contains(diagnostics, "now exists") || strings.Contains(diagnostics, "could not be verified") || strings.Contains(diagnostics, "recovery lookup") {
		t.Fatalf("delayed visibility did not take the recovered branch: %v", resp.Diagnostics)
	}
	var id types.String
	if err := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); err != nil || id.ValueString() != "inst-unit:demo" {
		t.Fatalf("delayed visibility id=%q err=%v", id.ValueString(), err)
	}
	if creates != 1 || readsAfterCreate != 2 {
		t.Fatalf("creates=%d recoveryReads=%d; want one write and exactly one empty recovery read followed by one visible read", creates, readsAfterCreate)
	}
}

func TestUnitRealtimeComputeVvpNamespaceImportIdentityValidation(t *testing.T) {
	var mu sync.Mutex
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[]}`)
	}))
	t.Cleanup(server.Close)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	importer, ok := res.(fwresource.ResourceWithImportState)
	if !ok {
		t.Fatalf("the resource does not implement ImportState")
	}

	for _, id := range []string{
		":demo",
		"inst-unit",
		"inst-unit:",
		"inst-unit:demo:extra",
		" inst-unit:demo",
		"inst-unit: demo",
		"inst-unit:Demo",
		"inst-unit:demo_test",
		"inst-unit:demo-",
		"inst-unit:1demo",
	} {
		t.Run("reject "+id, func(t *testing.T) {
			resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(context.Background()), nil)}}
			importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: id}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("malformed import ID %q was accepted", id)
			}
			detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, "composite identity") {
				t.Fatalf("import ID %q returned an unrelated diagnostic: %q", id, detail)
			}
		})
	}

	for _, id := range []string{"inst-unit:a", "inst-unit:a0", "inst-unit:a-b", "inst-unit:demo"} {
		t.Run("round trip "+id, func(t *testing.T) {
			resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(context.Background()), nil)}}
			importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: id}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("valid import ID failed: %v", resp.Diagnostics)
			}
			var importedID types.String
			if err := resp.State.GetAttribute(context.Background(), path.Root("id"), &importedID); err != nil {
				t.Fatalf("reading imported ID: %v", err)
			}
			if importedID.ValueString() != id {
				t.Fatalf("imported ID = %q, want %q", importedID.ValueString(), id)
			}
		})
	}

	mu.Lock()
	defer mu.Unlock()
	if requests != 0 {
		t.Fatalf("ImportState sent %d RPC requests before Read, want 0", requests)
	}
}

func TestUnitRealtimeComputeVvpNamespaceIdentityWhitespaceValidation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field string
		value string
	}{
		{name: "instance leading space", field: "instance_id", value: " inst-unit"},
		{name: "instance trailing newline", field: "instance_id", value: "inst-unit\n"},
		{name: "namespace leading tab", field: "namespace", value: "\tdemo"},
		{name: "namespace trailing space", field: "namespace", value: "demo "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"Namespaces":[]}`)
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			attribute, ok := sch.Attributes[tc.field].(fwschema.StringAttribute)
			if !ok {
				t.Fatalf("%s is %T, want schema.StringAttribute", tc.field, sch.Attributes[tc.field])
			}
			validationResp := &validator.StringResponse{}
			for _, item := range attribute.Validators {
				item.ValidateString(context.Background(), validator.StringRequest{Path: path.Root(tc.field), ConfigValue: types.StringValue(tc.value)}, validationResp)
			}
			if !validationResp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(validationResp.Diagnostics), "leading or trailing whitespace") {
				t.Fatalf("schema accepted %s=%q: %v", tc.field, tc.value, validationResp.Diagnostics)
			}

			raw := vvpNamespaceCreateTestValue(t, sch, "1m", 2, 8)
			planValue, err := tftypes.Transform(raw, func(p *tftypes.AttributePath, value tftypes.Value) (tftypes.Value, error) {
				if p.Equal(tftypes.NewAttributePath().WithAttributeName(tc.field)) {
					return tftypes.NewValue(value.Type(), tc.value), nil
				}
				return value, nil
			})
			if err != nil {
				t.Fatalf("building whitespace plan: %v", err)
			}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
			res.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}}, resp)
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "leading or trailing whitespace") {
				t.Fatalf("Create accepted %s=%q: %v", tc.field, tc.value, resp.Diagnostics)
			}
			if requests != 0 {
				t.Fatalf("Create sent %d RPC requests for invalid identity whitespace", requests)
			}
		})
	}

	_, sch := vvpNamespaceUpdateTestResource(t, "http://127.0.0.1:1")
	for _, field := range []string{"instance_id", "namespace"} {
		attribute := sch.Attributes[field].(fwschema.StringAttribute)
		validationResp := &validator.StringResponse{}
		for _, item := range attribute.Validators {
			item.ValidateString(context.Background(), validator.StringRequest{Path: path.Root(field), ConfigValue: types.StringValue("normal-identity")}, validationResp)
		}
		if validationResp.Diagnostics.HasError() {
			t.Fatalf("normal %s was rejected: %v", field, validationResp.Diagnostics)
		}
	}
}

func TestUnitRealtimeComputeVvpNamespaceNameValidation(t *testing.T) {
	_, sch := vvpNamespaceUpdateTestResource(t, "http://127.0.0.1:1")
	attribute := sch.Attributes["namespace"].(fwschema.StringAttribute)
	for _, value := range []string{"a", "a0", "a-b", "demo"} {
		t.Run("schema accepts "+value, func(t *testing.T) {
			validationResp := &validator.StringResponse{}
			for _, item := range attribute.Validators {
				item.ValidateString(context.Background(), validator.StringRequest{Path: path.Root("namespace"), ConfigValue: types.StringValue(value)}, validationResp)
			}
			if validationResp.Diagnostics.HasError() {
				t.Fatalf("valid namespace %q was rejected: %v", value, validationResp.Diagnostics)
			}
		})
	}

	for _, namespace := range []string{"", "Demo", "1demo", "-demo", "demo-", "demo_test", "demo:extra"} {
		t.Run("create rejects "+namespace, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"Namespaces":[]}`)
			}))
			t.Cleanup(server.Close)
			res, schema := vvpNamespaceUpdateTestResource(t, server.URL)
			attribute := schema.Attributes["namespace"].(fwschema.StringAttribute)
			validationResp := &validator.StringResponse{}
			for _, item := range attribute.Validators {
				item.ValidateString(context.Background(), validator.StringRequest{Path: path.Root("namespace"), ConfigValue: types.StringValue(namespace)}, validationResp)
			}
			if !validationResp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(validationResp.Diagnostics), "namespace must") {
				t.Fatalf("schema accepted namespace=%q: %v", namespace, validationResp.Diagnostics)
			}

			raw := vvpNamespaceCreateTestValue(t, schema, "1m", 2, 8)
			planValue, err := tftypes.Transform(raw, func(p *tftypes.AttributePath, value tftypes.Value) (tftypes.Value, error) {
				if p.Equal(tftypes.NewAttributePath().WithAttributeName("namespace")) {
					return tftypes.NewValue(value.Type(), namespace), nil
				}
				return value, nil
			})
			if err != nil {
				t.Fatalf("building namespace plan: %v", err)
			}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema}}
			res.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schema, Raw: planValue}}, resp)
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "namespace must") {
				t.Fatalf("Create accepted namespace=%q: %v", namespace, resp.Diagnostics)
			}
			if requests != 0 {
				t.Fatalf("Create sent %d RPC requests for invalid namespace %q", requests, namespace)
			}
		})
	}
}

// vvpNamespaceInstancesTestServer answers DescribeInstances with the given status and body and
// counts the calls, so the destroy wait can be driven without a workspace behind it.
func vvpNamespaceInstancesTestServer(t *testing.T, status int, body string) (*httptest.Server, func() int) {
	t.Helper()
	var mu sync.Mutex
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		if r.FormValue("Action") != "DescribeInstances" {
			fmt.Fprint(w, `{"RequestId":"mock"}`)
			return
		}
		mu.Lock()
		calls++
		mu.Unlock()
		if status != http.StatusOK {
			w.WriteHeader(status)
		}
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return server, func() int {
		mu.Lock()
		defer mu.Unlock()
		return calls
	}
}

// TestUnitRealtimeComputeVvpDefaultWorkspaceDestroyRejectsUnreadableInstances pins the cleanup
// criterion the default0 acceptance case relies on: the destroy of the parent workspace is what
// removes the side namespace created outside state, so an Instances collection that cannot be
// decoded neither proves the workspace gone nor may it be retried into a timeout silently — it is
// reported as an unreadable response.
func TestUnitRealtimeComputeVvpDefaultWorkspaceDestroyRejectsUnreadableInstances(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr string
	}{
		{name: "missing collection", body: `{"RequestId":"mock"}`, wantErr: "does not contain Instances"},
		{name: "null collection", body: `{"RequestId":"mock","Instances":null}`, wantErr: "Instances is null"},
		{name: "mistyped collection", body: `{"RequestId":"mock","Instances":{}}`, wantErr: "unexpected type"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server, calls := vvpNamespaceInstancesTestServer(t, http.StatusOK, tc.body)
			client := vvpNamespaceTestClient(t, server.URL)
			started := time.Now()
			err := testAccRealtimeComputeVvpWaitWorkspaceGone(client, "inst-unit", 10*time.Millisecond, time.Minute)
			if err == nil {
				t.Fatalf("an unreadable Instances response was accepted as a destroyed workspace")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected an error containing %q, got %q", tc.wantErr, err)
			}
			if calls() != 1 {
				t.Fatalf("DescribeInstances was called %d times, want 1: an unreadable response is reported, not retried", calls())
			}
			if elapsed := time.Since(started); elapsed > 30*time.Second {
				t.Fatalf("the unreadable response took %s to be reported", elapsed)
			}
		})
	}
}

// TestUnitRealtimeComputeVvpDefaultWorkspaceDestroyAcceptsDecodedAbsence is the control for the
// counterexamples above: a decoded empty collection is a legal empty result and proves absence.
func TestUnitRealtimeComputeVvpDefaultWorkspaceDestroyAcceptsDecodedAbsence(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{name: "empty collection", status: http.StatusOK, body: `{"RequestId":"mock","Instances":[]}`},
		{name: "explicit not-found error", status: http.StatusNotFound, body: `{"RequestId":"mock","Code":"NotFound","Message":"InvalidInstanceId.NotFound: the specified instance is not found."}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server, calls := vvpNamespaceInstancesTestServer(t, tc.status, tc.body)
			client := vvpNamespaceTestClient(t, server.URL)
			if err := testAccRealtimeComputeVvpWaitWorkspaceGone(client, "inst-unit", 10*time.Millisecond, 10*time.Second); err != nil {
				t.Fatalf("decoded absence is proof the workspace is gone, got %v", err)
			}
			if calls() != 1 {
				t.Fatalf("DescribeInstances was called %d times, want 1", calls())
			}
		})
	}
}

// TestUnitRealtimeComputeVvpDefaultWorkspaceDestroyKeepsWaitingWhileWorkspaceExists is the second
// control: a decoded non-empty collection keeps the bounded wait and fails the check with the
// workspace named, so a live workspace can never be reported as destroyed.
func TestUnitRealtimeComputeVvpDefaultWorkspaceDestroyKeepsWaitingWhileWorkspaceExists(t *testing.T) {
	server, calls := vvpNamespaceInstancesTestServer(t, http.StatusOK,
		`{"RequestId":"mock","Instances":[{"InstanceId":"inst-unit","ClusterStatus":"RUNNING"}]}`)
	client := vvpNamespaceTestClient(t, server.URL)

	started := time.Now()
	err := testAccRealtimeComputeVvpWaitWorkspaceGone(client, "inst-unit", 20*time.Millisecond, 200*time.Millisecond)
	elapsed := time.Since(started)

	if err == nil {
		t.Fatalf("a workspace still listed by DescribeInstances was reported as destroyed")
	}
	if !strings.Contains(err.Error(), "still exists") || !strings.Contains(err.Error(), "inst-unit") {
		t.Fatalf("expected a still-exists error naming the workspace, got %q", err)
	}
	if calls() < 2 {
		t.Fatalf("DescribeInstances was called %d times, want at least 2: the wait must keep polling the live workspace", calls())
	}
	if elapsed < 150*time.Millisecond {
		t.Fatalf("the wait returned after %s, before its budget was spent", elapsed)
	}
	if elapsed > 30*time.Second {
		t.Fatalf("the wait took %s, which is not bounded", elapsed)
	}
}

// TestUnitRealtimeComputeVvpNamespaceUpdateInFlightWriteHonoursBudget drives the public Update path
// against a write that never answers: the update must stop at its budget, keep the namespace in
// state and never reach the stages after the write.
func TestUnitRealtimeComputeVvpNamespaceUpdateInFlightWriteHonoursBudget(t *testing.T) {
	var mu sync.Mutex
	reads := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.FormValue("Action") == "ModifyNamespaceSpecV2" {
			<-r.Context().Done()
			return
		}
		mu.Lock()
		reads++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Ha":false,"GmtCreate":1700000000,"GmtModified":1700000000,"ResourceSpec":{"Cpu":1,"MemoryGB":4},"ElasticResourceSpec":{"Cpu":1,"MemoryGB":4},"ResourceUsed":{"Cpu":1,"Cu":1,"MemoryGB":4},"Tags":[]}]}`)
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})

	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	stateValue := vvpNamespaceUpdateTestValue(t, sch, "1s", 1, 4)
	planValue := vvpNamespaceUpdateTestValue(t, sch, "1s", 2, 8)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: sch, Raw: planValue},
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}

	started := time.Now()
	res.Update(ctx, req, resp)
	if elapsed := time.Since(started); elapsed > 4*time.Second {
		t.Fatalf("the update returned after %s; the in-flight write was not bounded by timeouts.update", elapsed)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatalf("a hung write must be reported, got no diagnostics")
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("the update dropped the namespace from state")
	}
	var id types.String
	resp.State.GetAttribute(context.Background(), path.Root("id"), &id)
	if id.ValueString() != "inst-unit:demo" {
		t.Fatalf("state id = %q, want inst-unit:demo", id.ValueString())
	}
	var spec types.List
	resp.State.GetAttribute(context.Background(), path.Root("resource_spec"), &spec)
	if spec.IsNull() || len(spec.Elements()) != 1 {
		t.Fatalf("state resource_spec = %v, want one element", spec)
	}
	attrs := spec.Elements()[0].(types.Object).Attributes()
	if cpu := attrs["cpu"].(types.Int64).ValueInt64(); cpu != 1 {
		t.Fatalf("state resource_spec.cpu = %d, want the previous 1", cpu)
	}
	mu.Lock()
	defer mu.Unlock()
	if reads != 1 {
		t.Fatalf("the update reached %d read stage(s); only the pre-write billing read should run before the hung write", reads)
	}
}

// TestUnitRealtimeComputeVvpNamespaceCreateRefusesExistingIdentity pins the ownership guard: when the
// identity already exists before the request, Create reports it and never sends CreateNamespace, so
// the recovery path cannot adopt a namespace that belongs to someone else.
func TestUnitRealtimeComputeVvpNamespaceCreateRefusesExistingIdentity(t *testing.T) {
	var mu sync.Mutex
	creates := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.FormValue("Action") == "CreateNamespace" {
			mu.Lock()
			creates++
			mu.Unlock()
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Ha":false,"GmtCreate":1700000000,"GmtModified":1700000000,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"ResourceUsed":{"Cpu":0,"Cu":0,"MemoryGB":0},"Tags":[]}]}`)
	}))
	t.Cleanup(server.Close)

	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	planValue := vvpNamespaceCreateTestValue(t, sch, "1m", 2, 8)
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
	res.Create(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("creating an identity that already exists must be reported")
	}
	detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "already exists") {
		t.Fatalf("expected an already-exists diagnostic, got %q", detail)
	}
	mu.Lock()
	defer mu.Unlock()
	if creates != 0 {
		t.Fatalf("CreateNamespace was sent %d time(s); an existing identity must not be written again", creates)
	}
}

// TestUnitRealtimeComputeVvpNamespaceReadRejectsUnreadablePagination pins the page-metadata contract:
// an unreadable or contradictory page count, or a full page without any page count, is an incomplete
// search and must fail the read instead of turning into a not-found that removes a live namespace
// from state. Only a legacy response without pagination metadata whose page is not full may be
// treated as a complete single-page search.
func TestUnitRealtimeComputeVvpNamespaceReadRejectsUnreadablePagination(t *testing.T) {
	fullPage := `{"RequestId":"mock","Namespaces":[`
	for i := 0; i < 100; i++ {
		if i > 0 {
			fullPage += ","
		}
		fullPage += `{"InstanceId":"other","Namespace":"other","Status":"SUCCESS"}`
	}
	fullPage += `]}`
	cases := []struct {
		name     string
		body     string
		wantErr  string
		wantGone bool
	}{
		{name: "unreadable page count", body: `{"RequestId":"mock","Namespaces":[],"TotalPage":"oops"}`, wantErr: "TotalPage"},
		{name: "negative page count", body: `{"RequestId":"mock","Namespaces":[],"TotalPage":-2}`, wantErr: "TotalPage"},
		{name: "page count contradicts the reported total", body: `{"RequestId":"mock","Namespaces":[],"TotalPage":0,"TotalCount":5}`, wantErr: "TotalPage"},
		{name: "positive page count cannot cover the reported total", body: `{"RequestId":"mock","Namespaces":[],"TotalPage":1,"PageIndex":1,"PageSize":10,"TotalCount":11}`, wantErr: "TotalPage"},
		{name: "page capacity multiplication overflows", body: `{"RequestId":"mock","Namespaces":[],"TotalPage":4,"PageSize":4611686018427387904,"TotalCount":0}`, wantErr: "overflow the supported page capacity"},
		{name: "legacy total count above 32-bit range remains incomplete", body: `{"RequestId":"mock","Namespaces":[],"TotalCount":4294967296}`, wantErr: "within 100 DescribeNamespaces pages"},
		{name: "legacy zero total is complete", body: `{"RequestId":"mock","Namespaces":[],"TotalCount":0}`, wantGone: true},
		{name: "unreadable page index", body: `{"RequestId":"mock","PageIndex":"oops","Namespaces":[]}`, wantErr: "PageIndex"},
		{name: "response page differs from the requested page", body: `{"RequestId":"mock","PageIndex":2,"Namespaces":[]}`, wantErr: "page 2 but page 1 was requested"},
		{name: "legacy single page without metadata", body: `{"RequestId":"mock","Namespaces":[]}`, wantGone: true},
		{name: "legacy full page cannot prove absence", body: fullPage, wantErr: "within 100 DescribeNamespaces pages"},
		{name: "consistent empty result", body: `{"RequestId":"mock","Namespaces":[],"TotalPage":1,"TotalCount":0}`, wantGone: true},
		// The rows read cannot outnumber TotalCount: this page claims the collection is empty while
		// returning a row, so the metadata describes a different collection and cannot prove absence.
		{name: "reported total below the rows read", body: `{"RequestId":"mock","Namespaces":[{"InstanceId":"other","Namespace":"other","Status":"SUCCESS"}],"TotalPage":1,"PageIndex":1,"PageSize":10,"TotalCount":0}`, wantErr: "TotalCount"},
		{name: "reported total below the rows read without a page count", body: `{"RequestId":"mock","Namespaces":[{"InstanceId":"other","Namespace":"other","Status":"SUCCESS"}],"TotalCount":0}`, wantErr: "TotalCount"},
		{name: "reported total below the rows read across pages", body: `{"RequestId":"mock","Namespaces":[{"InstanceId":"other","Namespace":"other","Status":"SUCCESS"}],"TotalPage":2,"PageIndex":1,"PageSize":1,"TotalCount":0}`, wantErr: "TotalCount"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, tc.body)
			}))
			t.Cleanup(func() {
				server.CloseClientConnections()
				server.Close()
			})
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
			req := fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Read(context.Background(), req, resp)
			if tc.wantErr != "" {
				if !resp.Diagnostics.HasError() {
					t.Fatalf("expected an incomplete search to be reported")
				}
				detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
				if !strings.Contains(detail, tc.wantErr) {
					t.Fatalf("expected %q in the diagnostic, got %q", tc.wantErr, detail)
				}
				if resp.State.Raw.IsNull() {
					t.Fatalf("an incomplete search must not remove the namespace from state")
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if tc.wantGone != resp.State.Raw.IsNull() {
				t.Fatalf("gone = %t, want %t", resp.State.Raw.IsNull(), tc.wantGone)
			}
		})
	}
}

// TestUnitRealtimeComputeVvpNamespaceReadRejectsRepeatedPageIndex pins the echoed PageIndex contract:
// when the server repeats page 1 for a page-2 request, the walk must not treat the repeated page as
// the requested one. The read reports the mismatch and keeps the namespace in state instead of
// concluding absence from a page that was never received.
func TestUnitRealtimeComputeVvpNamespaceReadRejectsRepeatedPageIndex(t *testing.T) {
	var mu sync.Mutex
	var requested []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		page := r.FormValue("PageIndex")
		mu.Lock()
		requested = append(requested, page)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		// Every response claims to be page 1, even after page 2 is requested.
		fmt.Fprint(w, `{"RequestId":"mock","PageIndex":1,"TotalPage":2,"PageSize":1,"TotalCount":2,"Namespaces":[{"InstanceId":"other-instance","Namespace":"other-ns","Status":"SUCCESS"}]}`)
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})

	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Read(context.Background(), req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("a repeated page index must be reported")
	}
	detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "page 1 but page 2 was requested") {
		t.Fatalf("expected the page mismatch in the diagnostic, got %q", detail)
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("a repeated page must not remove the namespace from state")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(requested) < 2 || requested[0] != "1" || requested[1] != "2" {
		t.Fatalf("DescribeNamespaces pages = %v, want page 2 to be requested", requested)
	}
}

// TestUnitRealtimeComputeVvpNamespaceDeleteRefusesRepeatedPageIndex pins the Delete side of the same
// contract: a pre-delete search that receives a repeated page cannot prove the namespace is gone, so
// Delete reports the mismatch, keeps the resource in state and never sends DeleteNamespace.
func TestUnitRealtimeComputeVvpNamespaceDeleteRefusesRepeatedPageIndex(t *testing.T) {
	var mu sync.Mutex
	var actions []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		mu.Lock()
		actions = append(actions, r.FormValue("Action"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"RequestId":"mock","PageIndex":1,"TotalPage":2,"PageSize":1,"TotalCount":2,"Namespaces":[{"InstanceId":"other-instance","Namespace":"other-ns","Status":"SUCCESS"}]}`)
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})

	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Delete(context.Background(), req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("a delete whose pre-read receives a repeated page must be reported")
	}
	detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "page 1 but page 2 was requested") {
		t.Fatalf("expected the page mismatch in the diagnostic, got %q", detail)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, action := range actions {
		if action == "DeleteNamespace" {
			t.Fatalf("Delete sent DeleteNamespace although the search was incomplete: %v", actions)
		}
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("the delete dropped the namespace from state")
	}
}

// TestUnitRealtimeComputeVvpNamespaceReadContinuesIncompleteLegacyPagination covers a response that
// omits TotalPage (null) while PageSize/TotalCount show that another page exists: the read must walk
// page 2 instead of treating page 1 as a complete legacy response, so a namespace stored on the
// second page is found and absence is never concluded early.
func TestUnitRealtimeComputeVvpNamespaceReadContinuesIncompleteLegacyPagination(t *testing.T) {
	otherRows := ""
	for i := 0; i < 10; i++ {
		if i > 0 {
			otherRows += ","
		}
		otherRows += fmt.Sprintf(`{"InstanceId":"other-instance-%d","Namespace":"other-ns-%d","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":8,"MemoryGB":32},"Tags":[]}`, i, i)
	}
	pages := map[string]string{
		"1": fmt.Sprintf(`{"RequestId":"mock","TotalPage":null,"PageIndex":1,"PageSize":10,"TotalCount":11,"Namespaces":[%s]}`, otherRows),
		"2": `{"RequestId":"mock","TotalPage":null,"PageIndex":2,"PageSize":10,"TotalCount":11,"Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Ha":false,"GmtCreate":1700000000,"GmtModified":1700000000,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"ResourceUsed":{"Cpu":0,"Cu":0,"MemoryGB":0},"Tags":[]}]}`,
	}
	var mu sync.Mutex
	var requested []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		page := r.FormValue("PageIndex")
		mu.Lock()
		requested = append(requested, page)
		mu.Unlock()
		body, ok := pages[page]
		if !ok {
			body = `{"RequestId":"mock","Namespaces":[]}`
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})

	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Read(context.Background(), req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("an incomplete legacy page must be walked, not reported: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("the read dropped a namespace that exists on the second page")
	}
	var spec types.List
	resp.State.GetAttribute(context.Background(), path.Root("resource_spec"), &spec)
	if spec.IsNull() || len(spec.Elements()) != 1 {
		t.Fatalf("state resource_spec = %v, want one element", spec)
	}
	attrs := spec.Elements()[0].(types.Object).Attributes()
	if cpu := attrs["cpu"].(types.Int64).ValueInt64(); cpu != 2 {
		t.Fatalf("state resource_spec.cpu = %d, want 2 from the second page", cpu)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(requested) < 2 || requested[0] != "1" || requested[1] != "2" {
		t.Fatalf("DescribeNamespaces pages = %v, want page 2 to be requested", requested)
	}
}

// TestUnitRealtimeComputeVvpNamespaceDeleteRefusesIncompletePagination pins that a contradictory
// page shape keeps the resource in state and never sends DeleteNamespace: absence was not proven.
func TestUnitRealtimeComputeVvpNamespaceDeleteRefusesIncompletePagination(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr string
	}{
		{
			name:    "page count cannot cover the total",
			body:    `{"RequestId":"mock","Namespaces":[],"TotalPage":1,"PageIndex":1,"PageSize":10,"TotalCount":11}`,
			wantErr: "TotalPage",
		},
		{
			// The collection cannot hold fewer rows than this page returned. Treating the page as a
			// complete search would let the delete skip DeleteNamespace for a namespace that exists.
			name:    "reported total below the rows read",
			body:    `{"RequestId":"mock","Namespaces":[{"InstanceId":"other","Namespace":"other","Status":"SUCCESS"}],"TotalPage":1,"PageIndex":1,"PageSize":10,"TotalCount":0}`,
			wantErr: "TotalCount",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var actions []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				mu.Lock()
				actions = append(actions, r.FormValue("Action"))
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, tc.body)
			}))
			t.Cleanup(func() {
				server.CloseClientConnections()
				server.Close()
			})

			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
			req := fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Delete(context.Background(), req, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("a delete whose pre-read cannot prove absence must be reported")
			}
			detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, tc.wantErr) {
				t.Fatalf("expected the %s diagnostic, got %q", tc.wantErr, detail)
			}
			mu.Lock()
			defer mu.Unlock()
			for _, action := range actions {
				if action == "DeleteNamespace" {
					t.Fatalf("Delete sent DeleteNamespace although absence was not proven: %v", actions)
				}
			}
			if resp.State.Raw.IsNull() {
				t.Fatalf("the delete dropped the namespace from state")
			}
		})
	}
}

// TestUnitRealtimeComputeVvpNamespaceReadWalksPagesAndScopesToParent covers the documented pagination
// and the parent scope of DescribeNamespaces: a same-name namespace under another workspace is not
// this resource, and a match on a later page is still found. Exhausting the pages is a positive
// not-found.
func TestUnitRealtimeComputeVvpNamespaceReadWalksPagesAndScopesToParent(t *testing.T) {
	cases := []struct {
		name      string
		pages     map[string]string
		totalPage int
		wantCPU   int64
		wantGone  bool
		wantErr   bool
	}{
		{
			name: "match on the second page after a same-name row of another parent",
			pages: map[string]string{
				"1": `{"RequestId":"mock","TotalCount":2,"TotalPage":2,"PageIndex":1,"PageSize":1,"Namespaces":[{"InstanceId":"other-instance","Namespace":"demo","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":8,"MemoryGB":32},"Tags":[]}]}`,
				"2": `{"RequestId":"mock","TotalCount":2,"TotalPage":2,"PageIndex":2,"PageSize":1,"Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}]}`,
			},
			totalPage: 2,
			wantCPU:   2,
		},
		{
			name: "no page carries this identity",
			pages: map[string]string{
				"1": `{"RequestId":"mock","TotalCount":2,"TotalPage":2,"PageIndex":1,"PageSize":1,"Namespaces":[{"InstanceId":"other-instance","Namespace":"demo","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":8,"MemoryGB":32},"Tags":[]}]}`,
				"2": `{"RequestId":"mock","TotalCount":2,"TotalPage":2,"PageIndex":2,"PageSize":1,"Namespaces":[{"InstanceId":"other-instance-2","Namespace":"demo","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":8,"MemoryGB":32},"Tags":[]}]}`,
			},
			totalPage: 2,
			wantGone:  true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var pages []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				page := r.FormValue("PageIndex")
				mu.Lock()
				pages = append(pages, page)
				mu.Unlock()
				body, ok := tc.pages[page]
				if !ok {
					body = `{"RequestId":"mock","TotalCount":0,"TotalPage":0,"PageIndex":1,"PageSize":1,"Namespaces":[]}`
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, body)
			}))
			t.Cleanup(server.Close)

			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
			req := fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Read(context.Background(), req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if tc.wantGone {
				if !resp.State.Raw.IsNull() {
					t.Fatalf("a namespace that exists under another parent must not be adopted")
				}
			} else {
				if resp.State.Raw.IsNull() {
					t.Fatalf("the read dropped a namespace that exists on a later page")
				}
				var spec types.List
				resp.State.GetAttribute(context.Background(), path.Root("resource_spec"), &spec)
				if spec.IsNull() || len(spec.Elements()) != 1 {
					t.Fatalf("state resource_spec = %v, want one element", spec)
				}
				attrs := spec.Elements()[0].(types.Object).Attributes()
				if cpu := attrs["cpu"].(types.Int64).ValueInt64(); cpu != tc.wantCPU {
					t.Fatalf("state resource_spec.cpu = %d, want %d", cpu, tc.wantCPU)
				}
			}
			mu.Lock()
			defer mu.Unlock()
			if len(pages) < tc.totalPage {
				t.Fatalf("DescribeNamespaces pages requested = %v, want at least %d", pages, tc.totalPage)
			}
		})
	}
}

func vvpNamespaceResolvedInvalidSpecCases() []struct {
	name      string
	cpu       int64
	memoryGb  int64
	wantError string
} {
	return []struct {
		name      string
		cpu       int64
		memoryGb  int64
		wantError string
	}{
		{name: "ratio", cpu: 2, memoryGb: 9, wantError: "must be 4 times"},
		{name: "zero", cpu: 0, memoryGb: 0, wantError: "positive"},
		{name: "negative", cpu: -1, memoryGb: -4, wantError: "positive"},
		{name: "overflow", cpu: 2305843009213693952, memoryGb: 4, wantError: "too large"},
	}
}

// TestUnitRealtimeComputeVvpNamespaceCreateRejectsResolvedInvalidSpec pins the apply-time boundary:
// a value unknown during planning can resolve to an invalid known pair before CreateNamespace runs.
func TestUnitRealtimeComputeVvpNamespaceCreateRejectsResolvedInvalidSpec(t *testing.T) {
	for _, tc := range vvpNamespaceResolvedInvalidSpecCases() {
		t.Run(tc.name, func(t *testing.T) {
			server, observed := vvpNamespaceCreateRecoveryTestServer(t, http.StatusOK, `{"RequestId":"mock"}`)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			planValue := vvpNamespaceCreateTestValue(t, sch, "1m", tc.cpu, tc.memoryGb)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}

			res.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("resolved invalid resource_spec must be rejected")
			}
			detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, tc.wantError) {
				t.Fatalf("expected a diagnostic containing %q, got %q", tc.wantError, detail)
			}
			if actions := observed(); len(actions) != 0 {
				t.Fatalf("resolved invalid resource_spec must stop before all RPC calls, got %v", actions)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatalf("a rejected create must not import or fabricate a namespace in state")
			}
		})
	}
}

// TestUnitRealtimeComputeVvpNamespaceUpdateRejectsResolvedInvalidSpec proves the same apply-time
// validation on ModifyNamespaceSpecV2 and, critically, preserves the previously tracked state.
func TestUnitRealtimeComputeVvpNamespaceUpdateRejectsResolvedInvalidSpec(t *testing.T) {
	for _, tc := range vvpNamespaceResolvedInvalidSpecCases() {
		t.Run(tc.name, func(t *testing.T) {
			server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			stateValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
			planValue := vvpNamespaceUpdateTestValue(t, sch, "1m", tc.cpu, tc.memoryGb)
			req := fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}, State: tfsdk.State{Schema: sch, Raw: stateValue}}
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}

			res.Update(context.Background(), req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("resolved invalid resource_spec must be rejected")
			}
			detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, tc.wantError) {
				t.Fatalf("expected a diagnostic containing %q, got %q", tc.wantError, detail)
			}
			if actions, _, _ := mock.snapshot(); len(actions) != 0 {
				t.Fatalf("resolved invalid resource_spec must stop before all RPC calls, got %v", actions)
			}
			if !resp.State.Raw.Equal(stateValue) {
				t.Fatalf("the rejected update changed the complete prior state: got %v, want %v", resp.State.Raw, stateValue)
			}
		})
	}
}

func vvpNamespaceMalformedParentCases() []struct {
	name      string
	row       string
	wantError string
} {
	return []struct {
		name      string
		row       string
		wantError string
	}{
		{name: "numeric", row: `{"InstanceId":123,"Namespace":"demo","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}`, wantError: "unexpected type"},
		{name: "object", row: `{"InstanceId":{"other":"instance"},"Namespace":"demo","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}`, wantError: "unexpected type"},
		{name: "empty string", row: `{"InstanceId":"","Namespace":"demo","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}`, wantError: "non-empty string"},
	}
}

// TestUnitRealtimeComputeVvpNamespaceReadRejectsMalformedParentIdentity pins the difference between
// an approved missing-parent fallback and a present but malformed parent: the latter is unreadable,
// not a row that can be adopted and relabeled with the requested identity.
func TestUnitRealtimeComputeVvpNamespaceReadRejectsMalformedParentIdentity(t *testing.T) {
	for _, tc := range vvpNamespaceMalformedParentCases() {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"RequestId":"mock","Namespaces":[%s],"TotalPage":1,"PageIndex":1,"TotalCount":1}`, tc.row)
			server, _ := vvpNamespaceUnreadableCollectionTestServer(t, body)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}

			res.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("a malformed parent must be reported instead of being adopted")
			}
			detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, "InstanceId") || !strings.Contains(detail, tc.wantError) {
				t.Fatalf("expected an InstanceId diagnostic containing %q, got %q", tc.wantError, detail)
			}
			if !resp.State.Raw.Equal(value) {
				t.Fatalf("the malformed read changed the complete prior state: got %v, want %v", resp.State.Raw, value)
			}
		})
	}
}

// TestUnitRealtimeComputeVvpNamespaceImportRejectsMalformedParentIdentity drives the real import
// pass-through followed by Read, proving the remote row cannot be adopted or relabeled.
func TestUnitRealtimeComputeVvpNamespaceImportRejectsMalformedParentIdentity(t *testing.T) {
	for _, tc := range vvpNamespaceMalformedParentCases() {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"RequestId":"mock","Namespaces":[%s],"TotalPage":1,"PageIndex":1,"TotalCount":1}`, tc.row)
			server, observed := vvpNamespaceUnreadableCollectionTestServer(t, body)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			importer, ok := res.(fwresource.ResourceWithImportState)
			if !ok {
				t.Fatalf("the resource does not implement ImportState")
			}
			importResp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(context.Background()), nil)}}
			importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "inst-unit:demo"}, importResp)
			if importResp.Diagnostics.HasError() {
				t.Fatalf("the valid import identity failed before Read: %v", importResp.Diagnostics)
			}
			if actions := observed(); len(actions) != 0 {
				t.Fatalf("ImportState sent RPC calls before Read: %v", actions)
			}
			importedValue := importResp.State.Raw
			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: importedValue}}

			res.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: importedValue}}, readResp)

			if !readResp.Diagnostics.HasError() {
				t.Fatalf("a malformed parent must not be imported")
			}
			detail := readResp.Diagnostics.Errors()[0].Summary() + " " + readResp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, "InstanceId") || !strings.Contains(detail, tc.wantError) {
				t.Fatalf("expected an InstanceId diagnostic containing %q, got %q", tc.wantError, detail)
			}
			if !readResp.State.Raw.Equal(importedValue) {
				t.Fatalf("the malformed import changed the imported state: got %v, want %v", readResp.State.Raw, importedValue)
			}
			actions := observed()
			if len(actions) != 1 || actions[0] != "DescribeNamespaces" {
				t.Fatalf("import-then-Read actions = %v, want exactly one DescribeNamespaces", actions)
			}
		})
	}
}

func vvpNamespaceTestValueWithNamespace(t *testing.T, value tftypes.Value, namespace string) tftypes.Value {
	t.Helper()
	var attributes map[string]tftypes.Value
	if err := value.As(&attributes); err != nil {
		t.Fatalf("reading test state attributes: %v", err)
	}
	attributes["id"] = tftypes.NewValue(tftypes.String, "inst-unit:"+namespace)
	attributes["namespace"] = tftypes.NewValue(tftypes.String, namespace)
	return tftypes.NewValue(value.Type(), attributes)
}

func vvpNamespaceMalformedNamespaceCases() []struct {
	name string
	row  string
} {
	return []struct {
		name string
		row  string
	}{
		{name: "numeric", row: `{"InstanceId":"inst-unit","Namespace":123,"Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}`},
		{name: "object", row: `{"InstanceId":"inst-unit","Namespace":{"name":"123"},"Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}`},
	}
}

// TestUnitRealtimeComputeVvpNamespaceReadRejectsMalformedNamespaceIdentity proves the primary
// identity cannot be stringified into a match and then replaced with the requested namespace.
func TestUnitRealtimeComputeVvpNamespaceReadRejectsMalformedNamespaceIdentity(t *testing.T) {
	for _, tc := range vvpNamespaceMalformedNamespaceCases() {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"RequestId":"mock","Namespaces":[%s],"TotalPage":1,"PageIndex":1,"TotalCount":1}`, tc.row)
			server, observed := vvpNamespaceUnreadableCollectionTestServer(t, body)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceTestValueWithNamespace(t, vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4), "demo")
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}

			res.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("a malformed Namespace must be reported instead of being adopted")
			}
			detail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, "Namespace") || !strings.Contains(detail, "unexpected type") {
				t.Fatalf("expected a Namespace type diagnostic, got %q", detail)
			}
			if !resp.State.Raw.Equal(value) {
				t.Fatalf("the malformed Namespace read changed the complete prior state: got %v, want %v", resp.State.Raw, value)
			}
			actions := observed()
			if len(actions) != 1 || actions[0] != "DescribeNamespaces" {
				t.Fatalf("Read actions = %v, want exactly one DescribeNamespaces", actions)
			}
		})
	}
}

// TestUnitRealtimeComputeVvpNamespaceImportRejectsMalformedNamespaceIdentity drives pass-through
// Import followed by Read against the same malformed primary identity.
func TestUnitRealtimeComputeVvpNamespaceImportRejectsMalformedNamespaceIdentity(t *testing.T) {
	for _, tc := range vvpNamespaceMalformedNamespaceCases() {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"RequestId":"mock","Namespaces":[%s],"TotalPage":1,"PageIndex":1,"TotalCount":1}`, tc.row)
			server, observed := vvpNamespaceUnreadableCollectionTestServer(t, body)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			importer, ok := res.(fwresource.ResourceWithImportState)
			if !ok {
				t.Fatalf("the resource does not implement ImportState")
			}
			importResp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(context.Background()), nil)}}
			importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "inst-unit:ns123"}, importResp)
			if importResp.Diagnostics.HasError() {
				t.Fatalf("the valid import identity failed before Read: %v", importResp.Diagnostics)
			}
			if actions := observed(); len(actions) != 0 {
				t.Fatalf("ImportState sent RPC calls before Read: %v", actions)
			}
			importedValue := importResp.State.Raw
			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: importedValue}}

			res.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: importedValue}}, readResp)

			if !readResp.Diagnostics.HasError() {
				t.Fatalf("a malformed Namespace must not be imported")
			}
			detail := readResp.Diagnostics.Errors()[0].Summary() + " " + readResp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, "Namespace") || !strings.Contains(detail, "unexpected type") {
				t.Fatalf("expected a Namespace type diagnostic, got %q", detail)
			}
			if !readResp.State.Raw.Equal(importedValue) {
				t.Fatalf("the malformed Namespace import changed the imported state: got %v, want %v", readResp.State.Raw, importedValue)
			}
			actions := observed()
			if len(actions) != 1 || actions[0] != "DescribeNamespaces" {
				t.Fatalf("import-then-Read actions = %v, want exactly one DescribeNamespaces", actions)
			}
		})
	}
}

func vvpNamespacePublicSpecValidator(t *testing.T, value types.List) []error {
	t.Helper()
	_, sch := vvpNamespaceUpdateTestResource(t, "http://127.0.0.1:1")
	attribute, ok := sch.Attributes["resource_spec"].(fwschema.ListAttribute)
	if !ok {
		t.Fatalf("resource_spec is %T, want schema.ListAttribute", sch.Attributes["resource_spec"])
	}
	response := &validator.ListResponse{}
	for _, item := range attribute.Validators {
		item.ValidateList(context.Background(), validator.ListRequest{Path: path.Root("resource_spec"), ConfigValue: value}, response)
	}
	var result []error
	for _, diagnostic := range response.Diagnostics.Errors() {
		result = append(result, fmt.Errorf("%s: %s", diagnostic.Summary(), diagnostic.Detail()))
	}
	return result
}

func vvpNamespacePublicSpecType(t *testing.T) types.ObjectType {
	t.Helper()
	_, sch := vvpNamespaceUpdateTestResource(t, "http://127.0.0.1:1")
	attribute, ok := sch.Attributes["resource_spec"].(fwschema.ListAttribute)
	if !ok {
		t.Fatalf("resource_spec is %T, want schema.ListAttribute", sch.Attributes["resource_spec"])
	}
	objectType, ok := attribute.ElementType.(types.ObjectType)
	if !ok {
		t.Fatalf("resource_spec element is %T, want types.ObjectType", attribute.ElementType)
	}
	return objectType
}

func vvpNamespacePublicSpecList(objectType types.ObjectType, cpu, memory attr.Value) types.List {
	return types.ListValueMust(types.ObjectType{AttrTypes: objectType.AttrTypes}, []attr.Value{
		types.ObjectValueMust(objectType.AttrTypes, map[string]attr.Value{"cpu": cpu, "memory_gb": memory}),
	})
}

func TestUnitRealtimeComputeVvpNamespaceResourceSpecRatio(t *testing.T) {
	objectType := vvpNamespacePublicSpecType(t)
	for _, tc := range []struct {
		name   string
		cpu    int64
		memory int64
		want   string
	}{
		{name: "valid 2/8", cpu: 2, memory: 8},
		{name: "valid 3/12", cpu: 3, memory: 12},
		{name: "valid 4/16", cpu: 4, memory: 16},
		{name: "memory too small", cpu: 2, memory: 4, want: "must be 4 times"},
		{name: "memory too large", cpu: 2, memory: 9, want: "must be 4 times"},
		{name: "zero cpu", cpu: 0, memory: 8, want: "positive"},
		{name: "negative memory", cpu: 2, memory: -8, want: "positive"},
		{name: "cpu overflow", cpu: 4611686018427387905, memory: 4, want: "too large to validate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diagnostics := vvpNamespacePublicSpecValidator(t, vvpNamespacePublicSpecList(objectType, types.Int64Value(tc.cpu), types.Int64Value(tc.memory)))
			if tc.want == "" && len(diagnostics) != 0 {
				t.Fatalf("cpu=%d memory_gb=%d: unexpected diagnostics %v", tc.cpu, tc.memory, diagnostics)
			}
			if tc.want != "" && (len(diagnostics) == 0 || !strings.Contains(fmt.Sprint(diagnostics), tc.want)) {
				t.Fatalf("cpu=%d memory_gb=%d: diagnostics %v do not mention %q", tc.cpu, tc.memory, diagnostics, tc.want)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceResourceSpecValidator(t *testing.T) {
	objectType := vvpNamespacePublicSpecType(t)
	object := func(cpu, memory attr.Value) attr.Value {
		return types.ObjectValueMust(objectType.AttrTypes, map[string]attr.Value{"cpu": cpu, "memory_gb": memory})
	}
	for _, tc := range []struct {
		name    string
		value   types.List
		wantErr string
	}{
		{name: "valid element", value: types.ListValueMust(objectType, []attr.Value{object(types.Int64Value(2), types.Int64Value(8))})},
		{name: "null element rejected", value: types.ListValueMust(objectType, []attr.Value{types.ObjectNull(objectType.AttrTypes)}), wantErr: "is null"},
		{name: "unknown element deferred", value: types.ListValueMust(objectType, []attr.Value{types.ObjectUnknown(objectType.AttrTypes)})},
		{name: "unknown attribute values deferred", value: types.ListValueMust(objectType, []attr.Value{object(types.Int64Unknown(), types.Int64Unknown())})},
		{name: "unknown list deferred", value: types.ListUnknown(objectType)},
		{name: "null list skipped", value: types.ListNull(objectType)},
		{name: "invalid ratio rejected", value: types.ListValueMust(objectType, []attr.Value{object(types.Int64Value(2), types.Int64Value(9))}), wantErr: "must be 4 times"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diagnostics := vvpNamespacePublicSpecValidator(t, tc.value)
			if tc.wantErr == "" && len(diagnostics) != 0 {
				t.Fatalf("unexpected diagnostics: %v", diagnostics)
			}
			if tc.wantErr != "" && (len(diagnostics) == 0 || !strings.Contains(fmt.Sprint(diagnostics), tc.wantErr)) {
				t.Fatalf("diagnostics %v do not contain %q", diagnostics, tc.wantErr)
			}
		})
	}
}

func vvpNamespacePublicRead(t *testing.T, status int, body string) (*fwresource.ReadResponse, tftypes.Value, int) {
	t.Helper()
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
	return resp, value, requests
}

func TestUnitRealtimeComputeVvpNamespaceResponseRows(t *testing.T) {
	for _, tc := range []struct {
		name     string
		body     string
		wantGone bool
		wantErr  string
	}{
		{name: "decoded empty collection", body: `{"Namespaces":[]}`, wantGone: true},
		{name: "other namespace present", body: `{"Namespaces":[{"Namespace":"other"}]}`, wantGone: true},
		{name: "nil response", body: `null`, wantErr: "does not contain Namespaces"},
		{name: "missing field", body: `{}`, wantErr: "does not contain Namespaces"},
		{name: "null field", body: `{"Namespaces":null}`, wantErr: "is null"},
		{name: "mistyped field", body: `{"Namespaces":"unexpected"}`, wantErr: "unexpected type"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp, prior, requests := vvpNamespacePublicRead(t, http.StatusOK, tc.body)
			if requests != 1 {
				t.Fatalf("DescribeNamespaces requests = %d, want 1", requests)
			}
			if tc.wantErr != "" {
				if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErr, resp.Diagnostics)
				}
				if !resp.State.Raw.Equal(prior) {
					t.Fatal("an unreadable collection changed state")
				}
			} else if resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
				t.Fatalf("complete absence returned diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceReadPreservesConfiguredFieldsWhenResponseOmitsThem(t *testing.T) {
	for _, ha := range []bool{false, true} {
		for _, nullResponse := range []bool{false, true} {
			t.Run(fmt.Sprintf("ha=%t null=%t", ha, nullResponse), func(t *testing.T) {
				nullFields := ""
				if nullResponse {
					nullFields = `"Ha":null,"ResourceSpec":null,`
				}
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprintf(w, `{"Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS",%s"GmtCreate":1700000000,"GmtModified":1700000000,"GuaranteedResourceSpec":{},"ElasticResourceSpec":{"Cpu":2,"MemoryGB":8}}]}`, nullFields)
				}))
				t.Cleanup(server.Close)
				res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
				value := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
				value, err := tftypes.Transform(value, func(p *tftypes.AttributePath, current tftypes.Value) (tftypes.Value, error) {
					if p.Equal(tftypes.NewAttributePath().WithAttributeName("ha")) {
						return tftypes.NewValue(tftypes.Bool, ha), nil
					}
					return current, nil
				})
				if err != nil {
					t.Fatalf("building prior state: %v", err)
				}
				resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
				res.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
				if resp.Diagnostics.HasError() {
					t.Fatalf("Read diagnostics=%v", resp.Diagnostics)
				}
				var gotHa types.Bool
				resp.State.GetAttribute(context.Background(), path.Root("ha"), &gotHa)
				var gotSpec types.List
				resp.State.GetAttribute(context.Background(), path.Root("resource_spec"), &gotSpec)
				if gotHa.ValueBool() != ha || len(gotSpec.Elements()) != 1 {
					t.Fatalf("absent fields overwrote configured state: ha=%v spec=%v", gotHa, gotSpec)
				}
				object := gotSpec.Elements()[0].(types.Object)
				if object.Attributes()["cpu"].(types.Int64).ValueInt64() != 2 || object.Attributes()["memory_gb"].(types.Int64).ValueInt64() != 8 {
					t.Fatalf("absent fields changed configured spec: %v", object)
				}
			})
		}
	}
}

func TestUnitRealtimeComputeVvpNamespaceCreatePreservesConfiguredFieldsWhenResponseOmitsThem(t *testing.T) {
	for _, ha := range []bool{false, true} {
		t.Run(fmt.Sprintf("ha=%t", ha), func(t *testing.T) {
			created := false
			createCalls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				if r.FormValue("Action") == "CreateNamespace" {
					created = true
					createCalls++
					fmt.Fprint(w, `{"RequestId":"mock"}`)
					return
				}
				if !created {
					fmt.Fprint(w, `{"Namespaces":[]}`)
					return
				}
				fmt.Fprint(w, `{"Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","GmtCreate":1700000000,"GmtModified":1700000000,"GuaranteedResourceSpec":{},"ElasticResourceSpec":{"Cpu":2,"MemoryGB":8}}]}`)
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			planValue := vvpNamespaceCreateTestValue(t, sch, "15s", 2, 8)
			planValue, err := tftypes.Transform(planValue, func(p *tftypes.AttributePath, current tftypes.Value) (tftypes.Value, error) {
				if p.Equal(tftypes.NewAttributePath().WithAttributeName("ha")) {
					return tftypes.NewValue(tftypes.Bool, ha), nil
				}
				return current, nil
			})
			if err != nil {
				t.Fatalf("building create plan: %v", err)
			}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
			res.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}}, resp)
			if resp.Diagnostics.HasError() || createCalls != 1 {
				t.Fatalf("Create diagnostics=%v createCalls=%d", resp.Diagnostics, createCalls)
			}
			var gotHa types.Bool
			resp.State.GetAttribute(context.Background(), path.Root("ha"), &gotHa)
			var gotSpec types.List
			resp.State.GetAttribute(context.Background(), path.Root("resource_spec"), &gotSpec)
			if gotHa.ValueBool() != ha || len(gotSpec.Elements()) != 1 {
				t.Fatalf("Create lost configured fields: ha=%v spec=%v", gotHa, gotSpec)
			}
			object := gotSpec.Elements()[0].(types.Object)
			if object.Attributes()["cpu"].(types.Int64).ValueInt64() != 2 || object.Attributes()["memory_gb"].(types.Int64).ValueInt64() != 8 {
				t.Fatalf("Create changed configured spec: %v", object)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceTimeoutOnlyUpdatePreservesFieldsWhenResponseOmitsThem(t *testing.T) {
	server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
	mock.omitStateFields = true
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	stateValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
	planValue := vvpNamespaceUpdateTestValue(t, sch, "2m", 2, 8)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(context.Background(), fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}, State: tfsdk.State{Schema: sch, Raw: stateValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("timeout-only Update diagnostics=%v", resp.Diagnostics)
	}
	actions, _, _ := mock.snapshot()
	for _, action := range actions {
		if action == "ModifyNamespaceSpecV2" {
			t.Fatalf("missing response fields triggered an unexpected resize: %v", actions)
		}
	}
	var gotHa types.Bool
	resp.State.GetAttribute(context.Background(), path.Root("ha"), &gotHa)
	var gotSpec types.List
	resp.State.GetAttribute(context.Background(), path.Root("resource_spec"), &gotSpec)
	if gotHa.ValueBool() || len(gotSpec.Elements()) != 1 {
		t.Fatalf("Update lost configured fields: ha=%v spec=%v", gotHa, gotSpec)
	}
	object := gotSpec.Elements()[0].(types.Object)
	if object.Attributes()["cpu"].(types.Int64).ValueInt64() != 2 || object.Attributes()["memory_gb"].(types.Int64).ValueInt64() != 8 {
		t.Fatalf("Update changed configured spec: %v", object)
	}
}

func TestUnitRealtimeComputeVvpNamespaceRetryable(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     int
		body       string
		wantWrites int
	}{
		{name: "903047 is transient", status: 400, body: `{"Code":"903047","Message":"code: 400, a resource spec change is in progress"}`, wantWrites: 2},
		{name: "903099 is fatal", status: 400, body: `{"Code":"903099","Message":"code: 400, target is below the used capacity"}`, wantWrites: 1},
		{name: "903043 is fatal", status: 400, body: `{"Code":"903043","Message":"code: 400, cannot operate"}`, wantWrites: 1},
		{name: "InvalidParameter is fatal", status: 400, body: `{"Code":"InvalidParameter","Message":"code: 400, bad parameter"}`, wantWrites: 1},
		{name: "throttling is transient through the retry policy", status: 400, body: `{"Code":"Throttling.User","Message":"code: 400, throttled"}`, wantWrites: 2},
		{name: "dependency violation is transient", status: 400, body: `{"Code":"DependencyViolation.HaVip","Message":"code: 400, dependent resource"}`, wantWrites: 2},
		{name: "unreadable 503 is transient", status: 503, body: `{not-json`, wantWrites: 2},
		{name: "unreadable 500 is transient", status: 500, body: `{not-json`, wantWrites: 2},
		{name: "unreadable success is not retried", status: 200, body: `{not-json`, wantWrites: 1},
		{name: "unreadable 400 remains rejected", status: 400, body: `{not-json`, wantWrites: 1},
		{name: "unreadable redirect remains rejected", status: 302, body: `{not-json`, wantWrites: 1},
		{name: "nil stays fatal", status: 200, body: `{"RequestId":"mock"}`, wantWrites: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
			if tc.status != 200 || tc.body != `{"RequestId":"mock"}` {
				mock.rejectedModify = tc.status
				mock.rejectedBody = tc.body
			}
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			stateValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
			planValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
			res.Update(context.Background(), fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}, State: tfsdk.State{Schema: sch, Raw: stateValue}}, resp)
			actions, _, _ := mock.snapshot()
			writes := 0
			for _, action := range actions {
				if action == "ModifyNamespaceSpecV2" {
					writes++
				}
			}
			if writes != tc.wantWrites {
				t.Fatalf("writes = %d, want %d (actions %v, diagnostics %v)", writes, tc.wantWrites, actions, resp.Diagnostics)
			}
		})
	}
	for _, tc := range []struct {
		name    string
		cancel  bool
		timeout time.Duration
	}{{name: "cancelled context stops a transient error", cancel: true, timeout: 10 * time.Second}, {name: "expired context stops a transient error", timeout: time.Nanosecond}} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), tc.timeout)
			defer cancel()
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if err := resetVvpNamespaceTestConnection(w); err != nil {
					t.Errorf("reset GET connection: %v", err)
				}
				if tc.cancel {
					cancel()
				}
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Read(ctx, fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
			wantRequests := 0
			if tc.cancel {
				wantRequests = 1
			}
			if !resp.Diagnostics.HasError() || requests != wantRequests || !resp.State.Raw.Equal(value) {
				t.Fatalf("ended context diagnostics=%v requests=%d wantRequests=%d stateChanged=%v", resp.Diagnostics, requests, wantRequests, !resp.State.Raw.Equal(value))
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceCreateResultUncertain(t *testing.T) {
	for _, tc := range []struct {
		name      string
		status    int
		body      string
		wantReads int
		uncertain bool
	}{
		{name: "server 503", status: 503, body: `{"Code":"InternalError","Message":"service unavailable"}`, wantReads: 2, uncertain: true},
		{name: "server 500 wrapped", status: 500, body: `{"Code":"InternalError","Message":"service unavailable"}`, wantReads: 2, uncertain: true},
		{name: "unreadable response", status: 503, body: `{not-json`, wantReads: 2, uncertain: true},
		{name: "malformed success response", status: 200, body: `{not-json`, wantReads: 2, uncertain: true},
		{name: "explicit rejection remains deterministic", status: 400, body: `{not-json`, wantReads: 1},
		{name: "validation 400", status: 400, body: `{"Code":"InvalidParameter","Message":"bad parameter"}`, wantReads: 1},
		{name: "product 903038", status: 400, body: `{"Code":"903038","Message":"bad parameter"}`, wantReads: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			reads := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				if r.FormValue("Action") == "DescribeNamespaces" {
					mu.Lock()
					reads++
					mu.Unlock()
					fmt.Fprint(w, `{"Namespaces":[]}`)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
			res.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: vvpNamespaceCreateTestValue(t, sch, "5s", 2, 8)}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("failed create returned no diagnostics")
			}
			if tc.uncertain {
				var id types.String
				if err := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); err != nil || id.ValueString() != "inst-unit:demo" {
					t.Fatalf("uncertain absence id=%q err=%v diagnostics=%v", id.ValueString(), err, resp.Diagnostics)
				}
				if !strings.Contains(fmt.Sprint(resp.Diagnostics), "create result is uncertain") {
					t.Fatalf("uncertain absence diagnostics=%v", resp.Diagnostics)
				}
			} else if !resp.State.Raw.IsNull() {
				t.Fatalf("deterministic rejection retained state: %v", resp.State.Raw)
			}
			mu.Lock()
			defer mu.Unlock()
			if tc.uncertain && reads < tc.wantReads || !tc.uncertain && reads != tc.wantReads {
				t.Fatalf("recovery reads = %d, want %d (uncertain=%t)", reads, tc.wantReads, tc.uncertain)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceCreateSendsSingleAttempt(t *testing.T) {
	server, observed := vvpNamespaceCreateRecoveryTestServer(t, http.StatusServiceUnavailable, `{"Code":"ServiceUnavailable","Message":"code: 503, backend unavailable","RequestId":"req-1"}`)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
	res.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: vvpNamespaceCreateTestValue(t, sch, "5s", 2, 8)}}, resp)
	creates := 0
	for _, action := range observed() {
		if action == "CreateNamespace" {
			creates++
		}
	}
	if !resp.Diagnostics.HasError() || creates != 1 {
		t.Fatalf("CreateNamespace calls = %d, diagnostics = %v", creates, resp.Diagnostics)
	}
}

func TestUnitRealtimeComputeVvpNamespaceOperationBudget(t *testing.T) {
	server, mock := vvpNamespaceUpdateTestServer(t, false, 300*time.Millisecond, nil)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	stateValue := vvpNamespaceUpdateTestValue(t, sch, "100ms", 1, 4)
	planValue := vvpNamespaceUpdateTestValue(t, sch, "100ms", 2, 8)
	started := time.Now()
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(context.Background(), fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}, State: tfsdk.State{Schema: sch, Raw: stateValue}}, resp)
	actions, _, _ := mock.snapshot()
	if !resp.Diagnostics.HasError() || time.Since(started) > 2*time.Second || !resp.State.Raw.Equal(stateValue) {
		t.Fatalf("shared budget diagnostics=%v elapsed=%s actions=%v", resp.Diagnostics, time.Since(started), actions)
	}
}

func TestUnitRealtimeComputeVvpNamespaceRecoveryContext(t *testing.T) {
	server, observed := vvpNamespaceCreateRecoveryTestServer(t, http.StatusServiceUnavailable, `{"Code":"ServiceUnavailable","Message":"service unavailable"}`)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
	res.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: vvpNamespaceCreateTestValue(t, sch, "5s", 2, 8)}}, resp)
	if !resp.Diagnostics.HasError() || len(observed()) != 0 {
		t.Fatalf("cancelled caller diagnostics=%v actions=%v", resp.Diagnostics, observed())
	}
}

func TestUnitRealtimeComputeVvpNamespaceCreateCancellationTracksRecoveredIdentity(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	actions := []string{}
	created := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.FormValue("Action")
		w.Header().Set("Content-Type", "application/json")
		mu.Lock()
		actions = append(actions, action)
		switch action {
		case "DescribeNamespaces":
			present := created
			mu.Unlock()
			if present {
				fmt.Fprint(w, `{"RequestId":"mock","Namespaces":[{"InstanceId":"inst-unit","Namespace":"demo","Status":"SUCCESS","Ha":false,"GmtCreate":1700000000,"GmtModified":1700000000,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"ResourceUsed":{"Cpu":0,"Cu":0,"MemoryGB":0},"Tags":[]}]}`)
				return
			}
			fmt.Fprint(w, `{"Namespaces":[]}`)
		case "CreateNamespace":
			created = true
			mu.Unlock()
			cancel()
			select {
			case <-r.Context().Done():
			case <-time.After(2 * time.Second):
				t.Errorf("client did not cancel the in-flight CreateNamespace request")
			}
		default:
			mu.Unlock()
			t.Errorf("unexpected action %q", action)
		}
	}))
	t.Cleanup(server.Close)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
	res.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: vvpNamespaceCreateTestValue(t, sch, "1m", 2, 8)}}, resp)
	mu.Lock()
	observed := append([]string(nil), actions...)
	mu.Unlock()
	creates, reads := 0, 0
	for _, action := range observed {
		if action == "CreateNamespace" {
			creates++
		}
		if action == "DescribeNamespaces" {
			reads++
		}
	}
	var id types.String
	if err := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); err != nil {
		t.Fatalf("reading the identity recovered after cancellation: %v", err)
	}
	diagnostics := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || id.ValueString() != "inst-unit:demo" || creates != 1 || reads != 2 || len(observed) != 3 ||
		!strings.Contains(diagnostics, "create result is uncertain") || !strings.Contains(diagnostics, "recorded this identity in Terraform state") {
		t.Fatalf("cancelled create diagnostics=%v state=%v actions=%v", resp.Diagnostics, resp.State.Raw, observed)
	}
}

func TestUnitRealtimeComputeVvpNamespaceCreateCancellationRecoveryFailures(t *testing.T) {
	for _, tc := range []struct {
		name           string
		recoveryStatus int
		recoveryBody   string
		wantDiagnostic string
		wantReads      int
	}{
		{name: "recovered absent", recoveryStatus: http.StatusOK, recoveryBody: `{"Namespaces":[]}`, wantDiagnostic: "could not be verified", wantReads: -1},
		{name: "recovery lookup failure", recoveryStatus: http.StatusBadRequest, recoveryBody: `{"Code":"InvalidParameter","Message":"recovery failed"}`, wantDiagnostic: "could not be verified", wantReads: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var mu sync.Mutex
			creates, reads := 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				mu.Lock()
				switch r.FormValue("Action") {
				case "CreateNamespace":
					creates++
					mu.Unlock()
					cancel()
					select {
					case <-r.Context().Done():
					case <-time.After(2 * time.Second):
						t.Errorf("client did not cancel the in-flight CreateNamespace request")
					}
				case "DescribeNamespaces":
					reads++
					currentRead := reads
					mu.Unlock()
					if currentRead == 1 {
						fmt.Fprint(w, `{"Namespaces":[]}`)
						return
					}
					w.WriteHeader(tc.recoveryStatus)
					fmt.Fprint(w, tc.recoveryBody)
				default:
					mu.Unlock()
					t.Errorf("unexpected action %q", r.FormValue("Action"))
				}
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
			res.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: vvpNamespaceCreateTestValue(t, sch, "1m", 2, 8)}}, resp)
			mu.Lock()
			observedCreates, observedReads := creates, reads
			mu.Unlock()
			diagnostics := fmt.Sprint(resp.Diagnostics)
			if !resp.Diagnostics.HasError() || observedCreates != 1 ||
				!strings.Contains(diagnostics, tc.wantDiagnostic) || !strings.Contains(diagnostics, "inst-unit:demo") {
				t.Fatalf("cancelled create diagnostics=%v state=%v creates=%d reads=%d", resp.Diagnostics, resp.State.Raw, observedCreates, observedReads)
			}
			if tc.wantReads > 0 && observedReads != tc.wantReads || tc.wantReads < 0 && observedReads <= 2 {
				t.Fatalf("recovery reads=%d, wantReads=%d", observedReads, tc.wantReads)
			}
			var id types.String
			if err := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); err != nil {
				t.Fatalf("reading the identity retained after a recovery failure: %v", err)
			}
			if id.ValueString() != "inst-unit:demo" {
				t.Fatalf("state id = %q, want inst-unit:demo", id.ValueString())
			}
			for _, want := range []string{"recorded this identity in Terraform state", "tainted", "refresh", "destroying and recreating", "workspace owner"} {
				if !strings.Contains(diagnostics, want) {
					t.Fatalf("expected the recovery-failure diagnostic to contain %q, got %q", want, diagnostics)
				}
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceWaitRequiresPlannedSpec(t *testing.T) {
	server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
	mock.setSpecKind("guaranteed")
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	stateValue := vvpNamespaceUpdateTestValueForSide(t, sch, "1m", 1, 4, "guaranteed")
	planValue := vvpNamespaceUpdateTestValueForSide(t, sch, "1m", 2, 8, "guaranteed")
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(context.Background(), fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}, State: tfsdk.State{Schema: sch, Raw: stateValue}}, resp)
	var spec types.List
	if err := resp.State.GetAttribute(context.Background(), path.Root("resource_spec"), &spec); err != nil {
		t.Fatal(err)
	}
	attrs := spec.Elements()[0].(types.Object).Attributes()
	if resp.Diagnostics.HasError() || attrs["cpu"].(types.Int64).ValueInt64() != 2 || attrs["memory_gb"].(types.Int64).ValueInt64() != 8 {
		t.Fatalf("planned spec did not converge: diagnostics=%v spec=%v", resp.Diagnostics, spec)
	}
}

func TestUnitRealtimeComputeVvpNamespaceWaitAcceptsOperationTransitions(t *testing.T) {
	server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	stateValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
	planValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(context.Background(), fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}, State: tfsdk.State{Schema: sch, Raw: stateValue}}, resp)
	actions, _, _ := mock.snapshot()
	reads := 0
	for _, action := range actions {
		if action == "DescribeNamespaces" {
			reads++
		}
	}
	if resp.Diagnostics.HasError() || reads != 3 {
		t.Fatalf("modifying to SUCCESS diagnostics=%v actions=%v", resp.Diagnostics, actions)
	}
}

func TestUnitRealtimeComputeVvpNamespaceReadUsesOnePaginationDeadline(t *testing.T) {
	row := `{"Namespace":"other","InstanceId":"inst-unit"}`
	rowsJSON := "[" + strings.Repeat(row+",", 99) + row + "]"
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		page := r.URL.Query().Get("PageIndex")
		if page == "" {
			page = "1"
		}
		time.Sleep(300 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"Namespaces":%s,"PageIndex":%s,"PageSize":100,"TotalPage":10,"TotalCount":1000}`, rowsJSON, page)
	}))
	t.Cleanup(server.Close)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Read(ctx, fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
	if !resp.Diagnostics.HasError() || requests > 3 || time.Since(started) > 2*time.Second || !resp.State.Raw.Equal(value) {
		t.Fatalf("pagination diagnostics=%v requests=%d elapsed=%s", resp.Diagnostics, requests, time.Since(started))
	}
}

func TestUnitRealtimeComputeVvpNamespaceReadIdentityValidation(t *testing.T) {
	for _, id := range []string{":demo", "inst-unit", "inst-unit:", "inst-unit:demo:extra"} {
		t.Run("reject "+id, func(t *testing.T) {
			res, sch := vvpNamespaceUpdateTestResource(t, "http://127.0.0.1:1")
			importer := res.(fwresource.ResourceWithImportState)
			resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(context.Background()), nil)}}
			importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: id}, resp)
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "composite identity") {
				t.Fatalf("malformed ID %q diagnostics=%v", id, resp.Diagnostics)
			}
		})
	}
	t.Run("valid identity reaches the intended query", func(t *testing.T) {
		resp, _, requests := vvpNamespacePublicRead(t, 200, `{"Namespaces":[{"Namespace":"demo","InstanceId":"inst-unit","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}]}`)
		if resp.Diagnostics.HasError() || requests != 1 || resp.State.Raw.IsNull() {
			t.Fatalf("valid identity diagnostics=%v requests=%d", resp.Diagnostics, requests)
		}
	})
}

func TestUnitRealtimeComputeVvpNamespaceReadDeleteRejectInvalidSemanticIdentity(t *testing.T) {
	for _, id := range []string{"inst-unit:Demo", " inst-unit:demo", "inst-unit:demo ", "inst-unit:de!mo"} {
		t.Run("reject "+id, func(t *testing.T) {
			describeCalls, deleteCalls := 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				if r.FormValue("Action") == "DeleteNamespace" {
					deleteCalls++
				} else {
					describeCalls++
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"Namespaces":[]}`)
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceTestValueWithIdentity(t, sch, id, "inst-unit")

			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, readResp)
			if !readResp.Diagnostics.HasError() || !readResp.State.Raw.Equal(value) || describeCalls != 0 || deleteCalls != 0 {
				t.Fatalf("Read accepted %q: diagnostics=%v describe=%d delete=%d stateChanged=%v", id, readResp.Diagnostics, describeCalls, deleteCalls, !readResp.State.Raw.Equal(value))
			}

			deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}, deleteResp)
			if !deleteResp.Diagnostics.HasError() || !deleteResp.State.Raw.Equal(value) || describeCalls != 0 || deleteCalls != 0 {
				t.Fatalf("Delete accepted %q: diagnostics=%v describe=%d delete=%d stateChanged=%v", id, deleteResp.Diagnostics, describeCalls, deleteCalls, !deleteResp.State.Raw.Equal(value))
			}
		})
	}

	t.Run("decoded empty collection remains the legal absence control", func(t *testing.T) {
		describeCalls, deleteCalls := 0, 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = r.ParseForm()
			if r.FormValue("Action") == "DeleteNamespace" {
				deleteCalls++
			} else {
				describeCalls++
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"Namespaces":[]}`)
		}))
		t.Cleanup(server.Close)
		res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
		value := vvpNamespaceTestValueWithIdentity(t, sch, "inst-unit:demo", "inst-unit")

		readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
		res.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, readResp)
		if readResp.Diagnostics.HasError() || !readResp.State.Raw.IsNull() || describeCalls != 1 || deleteCalls != 0 {
			t.Fatalf("legal Read absence diagnostics=%v describe=%d delete=%d state=%v", readResp.Diagnostics, describeCalls, deleteCalls, readResp.State.Raw)
		}

		deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: value}}
		res.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: sch, Raw: value}}, deleteResp)
		if deleteResp.Diagnostics.HasError() || !deleteResp.State.Raw.IsNull() || describeCalls != 2 || deleteCalls != 0 {
			t.Fatalf("legal Delete absence diagnostics=%v describe=%d delete=%d state=%v", deleteResp.Diagnostics, describeCalls, deleteCalls, deleteResp.State.Raw)
		}
	})
}

func TestUnitRealtimeComputeVvpNamespaceReadBusinessCodeClassification(t *testing.T) {
	for _, tc := range []struct {
		name         string
		status       int
		body         string
		wantNotFound bool
	}{
		{name: "missing business code", status: 403, body: `{"RequestId":"mock","Message":"Forbidden"}`},
		{name: "empty business code", status: 403, body: `{"RequestId":"mock","Code":"","Message":"Forbidden"}`},
		{name: "explicit resource not found", status: 404, body: `{"RequestId":"mock","Code":"ResourceNotFound","Message":"missing"}`, wantNotFound: true},
		{name: "explicit namespace not found", status: 404, body: `{"RequestId":"mock","Code":"ResourceNotFound.VvpNamespace","Message":"missing"}`, wantNotFound: true},
		{name: "confirmed parent workspace not found", status: 400, body: `{"RequestId":"mock","Code":"903021","Message":"code: 400, 订单实例不存在 request id: mock"}`, wantNotFound: true},
		{name: "confirmed parent workspace not found with instance id", status: 400, body: `{"RequestId":"mock","Code":"903021","Message":"code: 400, 订单实例[inst-unit]不存在 request id: mock"}`, wantNotFound: true},
		{name: "parent absence for another workspace", status: 400, body: `{"RequestId":"mock","Code":"903021","Message":"订单实例[other-instance]不存在"}`},
		{name: "parent code with another semantic", status: 400, body: `{"RequestId":"mock","Code":"903021","Message":"workspace is locked"}`},
		{name: "parent message with another code", status: 403, body: `{"RequestId":"mock","Code":"Forbidden","Message":"订单实例不存在"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp, prior, requests := vvpNamespacePublicRead(t, tc.status, tc.body)
			if requests != 1 {
				t.Fatalf("DescribeNamespaces requests = %d, want 1", requests)
			}
			if tc.wantNotFound {
				if resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
					t.Fatalf("explicit not-found diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
				}
			} else if !resp.Diagnostics.HasError() || !resp.State.Raw.Equal(prior) {
				t.Fatalf("unknown business error diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceReadParentWorkspaceIDSource(t *testing.T) {
	t.Run("import ID only", func(t *testing.T) {
		requestInstanceId := ""
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = r.ParseForm()
			requestInstanceId = r.FormValue("InstanceId")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"RequestId":"mock","Code":"903021","Message":"订单实例[inst-current]不存在"}`)
		}))
		t.Cleanup(server.Close)
		res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
		importer := res.(fwresource.ResourceWithImportState)
		importResp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(context.Background()), nil)}}
		importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "inst-current:demo"}, importResp)
		if importResp.Diagnostics.HasError() {
			t.Fatalf("import failed: %v", importResp.Diagnostics)
		}
		readResp := &fwresource.ReadResponse{State: importResp.State}
		res.Read(context.Background(), fwresource.ReadRequest{State: importResp.State}, readResp)
		if readResp.Diagnostics.HasError() || !readResp.State.Raw.IsNull() || requestInstanceId != "inst-current" {
			t.Fatalf("ID-only diagnostics=%v state=%v requestInstanceId=%q", readResp.Diagnostics, readResp.State.Raw, requestInstanceId)
		}
	})

	for _, tc := range []struct {
		name               string
		responseInstanceId string
		wantGone           bool
	}{
		{name: "current composite id converges", responseInstanceId: "inst-current", wantGone: true},
		{name: "stale attribute id preserves state", responseInstanceId: "inst-other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requestInstanceId := ""
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				requestInstanceId = r.FormValue("InstanceId")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, `{"RequestId":"mock","Code":"903021","Message":"订单实例[%s]不存在"}`, tc.responseInstanceId)
			}))
			t.Cleanup(server.Close)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			value := vvpNamespaceTestValueWithIdentity(t, sch, "inst-current:demo", "inst-other")
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
			res.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
			if requestInstanceId != "inst-current" {
				t.Fatalf("Describe InstanceId=%q, want inst-current", requestInstanceId)
			}
			if tc.wantGone {
				if resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
					t.Fatalf("current parent absence diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
				}
			} else if !resp.Diagnostics.HasError() || !resp.State.Raw.Equal(value) {
				t.Fatalf("stale parent error diagnostics=%v state=%v", resp.Diagnostics, resp.State.Raw)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceArrayMemoryGB(t *testing.T) {
	resp, _, _ := vvpNamespacePublicRead(t, 200, `{"Namespaces":[{"Namespace":"demo","InstanceId":"inst-unit","Status":"SUCCESS","Ha":false,"ResourceSpec":[{"Cpu":2,"MemoryGB":8}],"ResourceUsed":[{"Cpu":1.5,"Cu":2.5,"MemoryGB":6.5}],"Tags":[]}]}`)
	if resp.Diagnostics.HasError() {
		t.Fatalf("array response failed: %v", resp.Diagnostics)
	}
	var spec, used types.List
	_ = resp.State.GetAttribute(context.Background(), path.Root("resource_spec"), &spec)
	_ = resp.State.GetAttribute(context.Background(), path.Root("resource_used"), &used)
	if spec.Elements()[0].(types.Object).Attributes()["memory_gb"].(types.Int64).ValueInt64() != 8 || used.Elements()[0].(types.Object).Attributes()["memory_gb"].(types.Float64).ValueFloat64() != 6.5 {
		t.Fatalf("array forms spec=%v used=%v", spec, used)
	}
}

func TestUnitRealtimeComputeVvpNamespaceReadRetriesUnreadableServerError(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		if requests == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprint(w, `{not-json`)
			return
		}
		fmt.Fprint(w, `{"Namespaces":[{"Namespace":"demo","InstanceId":"inst-unit","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}]}`)
	}))
	t.Cleanup(server.Close)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
	if resp.Diagnostics.HasError() || requests != 2 {
		t.Fatalf("unreadable 503 diagnostics=%v requests=%d", resp.Diagnostics, requests)
	}
}

func TestUnitRealtimeComputeVvpNamespaceReadRetriesSingleClientTimeout(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if requests == 1 {
			time.Sleep(300 * time.Millisecond)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"Namespaces":[{"Namespace":"demo","InstanceId":"inst-unit","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}]}`)
	}))
	t.Cleanup(server.Close)
	client := vvpNamespaceTestClientWithReadTimeout(t, server.URL, 100)
	res := realtimecompute.NewVvpNamespaceResource()
	res.(fwresource.ResourceWithConfigure).Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &fwresource.ConfigureResponse{})
	var schemaResp fwresource.SchemaResponse
	res.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	sch := schemaResp.Schema
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
	if resp.Diagnostics.HasError() || requests != 2 {
		t.Fatalf("client timeout diagnostics=%v requests=%d", resp.Diagnostics, requests)
	}
}

func resetVvpNamespaceTestConnection(w http.ResponseWriter) error {
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		return errors.New("test HTTP connection cannot be hijacked")
	}
	conn, _, err := hijacker.Hijack()
	if err != nil {
		return err
	}
	tcpConn, ok := conn.(*net.TCPConn)
	if !ok {
		_ = conn.Close()
		return fmt.Errorf("test connection has type %T, want *net.TCPConn", conn)
	}
	if err := tcpConn.SetLinger(0); err != nil {
		_ = conn.Close()
		return err
	}
	return conn.Close()
}

func TestUnitRealtimeComputeVvpNamespaceConnectionResetFixture(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := resetVvpNamespaceTestConnection(w); err != nil {
			t.Errorf("reset test connection: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	client := vvpNamespaceTestClient(t, server.URL)
	_, err := client.RpcGetWithContext(context.Background(), "foasconsole", "2021-10-28", "DescribeNamespaces", map[string]interface{}{"RegionId": "cn-hangzhou"}, nil)
	if !errors.Is(err, syscall.ECONNRESET) {
		t.Fatalf("native GET error = %v, want ECONNRESET", err)
	}
}

func TestUnitRealtimeComputeVvpNamespaceReadRetriesSingleConnectionReset(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if requests == 1 {
			if err := resetVvpNamespaceTestConnection(w); err != nil {
				t.Errorf("reset first GET connection: %v", err)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"Namespaces":[{"Namespace":"demo","InstanceId":"inst-unit","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}]}`)
	}))
	t.Cleanup(server.Close)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
	if resp.Diagnostics.HasError() || requests != 2 {
		t.Fatalf("connection reset diagnostics=%v requests=%d", resp.Diagnostics, requests)
	}
}

func TestUnitRealtimeComputeVvpNamespaceReadStopsAfterConnectionResetWhenContextEnds(t *testing.T) {
	requests := 0
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if requests == 1 {
			if err := resetVvpNamespaceTestConnection(w); err != nil {
				t.Errorf("reset GET connection: %v", err)
			}
			return
		}
		cancel()
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Read(ctx, fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
	if !resp.Diagnostics.HasError() || requests != 2 || !resp.State.Raw.Equal(value) {
		t.Fatalf("ended reset diagnostics=%v requests=%d", resp.Diagnostics, requests)
	}
}

func TestUnitRealtimeComputeVvpNamespaceReadStopsWhenContextEnds(t *testing.T) {
	requests := 0
	started := make(chan struct{})
	var once sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		once.Do(func() { close(started) })
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	value := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
	ctx, cancel := context.WithCancel(context.Background())
	go func() { <-started; cancel() }()
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: value}}
	res.Read(ctx, fwresource.ReadRequest{State: tfsdk.State{Schema: sch, Raw: value}}, resp)
	if !resp.Diagnostics.HasError() || requests != 1 || !resp.State.Raw.Equal(value) {
		t.Fatalf("cancelled read diagnostics=%v requests=%d", resp.Diagnostics, requests)
	}
}

func TestUnitRealtimeComputeVvpNamespaceUpdateSpecSide(t *testing.T) {
	for _, tc := range []struct {
		name    string
		side    string
		want    string
		wantErr string
	}{{name: "guaranteed only", side: "guaranteed", want: `{"Cpu":2,"MemoryGB":8}`}, {name: "elastic only", side: "elastic", want: `{"Cpu":2,"MemoryGB":8}`}, {name: "hybrid", side: "both", wantErr: "both a guaranteed and an elastic"}, {name: "neither", side: "neither", wantErr: "neither a guaranteed nor an elastic"}} {
		t.Run(tc.name, func(t *testing.T) {
			server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
			mock.setSpecKind(tc.side)
			res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
			stateValue := vvpNamespaceUpdateTestValueForSide(t, sch, "1m", 1, 4, tc.side)
			planValue := vvpNamespaceUpdateTestValueForSide(t, sch, "1m", 2, 8, tc.side)
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
			res.Update(context.Background(), fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}, State: tfsdk.State{Schema: sch, Raw: stateValue}}, resp)
			guaranteed, elastic, _, _, _ := mock.writeRecord()
			if tc.wantErr != "" {
				if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), tc.wantErr) {
					t.Fatalf("split diagnostics=%v", resp.Diagnostics)
				}
			} else if (tc.side == "guaranteed" && guaranteed != tc.want) || (tc.side == "elastic" && elastic != tc.want) {
				t.Fatalf("side=%s guaranteed=%s elastic=%s", tc.side, guaranteed, elastic)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceOptionalSpecNormalization(t *testing.T) {
	for _, tc := range []struct {
		name      string
		raw       string
		wantCount int
	}{{name: "nil", raw: `null`, wantCount: 0}, {name: "empty object", raw: `{}`, wantCount: 0}, {name: "zero object", raw: `{"Cpu":0,"MemoryGB":0,"MemoryGb":0}`, wantCount: 0}, {name: "allocated object", raw: `{"Cpu":2,"MemoryGB":8,"MemoryGb":8}`, wantCount: 1}} {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"Namespaces":[{"Namespace":"demo","InstanceId":"inst-unit","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"GuaranteedResourceSpec":%s,"Tags":[]}]}`, tc.raw)
			resp, _, _ := vvpNamespacePublicRead(t, 200, body)
			var list types.List
			_ = resp.State.GetAttribute(context.Background(), path.Root("guaranteed_resource_spec"), &list)
			if resp.Diagnostics.HasError() || list.IsNull() || len(list.Elements()) != tc.wantCount {
				t.Fatalf("normalization diagnostics=%v list=%v", resp.Diagnostics, list)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpNamespaceSpecJSON(t *testing.T) {
	var createBody string
	created := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		if r.FormValue("Action") == "CreateNamespace" {
			createBody = r.FormValue("ResourceSpec")
			created = true
			fmt.Fprint(w, `{"RequestId":"mock"}`)
			return
		}
		if !created {
			fmt.Fprint(w, `{"Namespaces":[]}`)
			return
		}
		fmt.Fprint(w, `{"Namespaces":[{"Namespace":"demo","InstanceId":"inst-unit","Status":"SUCCESS","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}]}`)
	}))
	t.Cleanup(server.Close)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
	res.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: vvpNamespaceCreateTestValue(t, sch, "15s", 2, 8)}}, resp)
	if resp.Diagnostics.HasError() || createBody != `{"Cpu":2,"MemoryGB":8}` {
		t.Fatalf("create ResourceSpec=%q diagnostics=%v", createBody, resp.Diagnostics)
	}
}

func TestUnitRealtimeComputeVvpNamespaceCreateDisappearingObjectKeepsValidIdentity(t *testing.T) {
	created := false
	describeAfterCreate := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		if r.FormValue("Action") == "CreateNamespace" {
			created = true
			fmt.Fprint(w, `{"RequestId":"mock"}`)
			return
		}
		if !created {
			fmt.Fprint(w, `{"Namespaces":[]}`)
			return
		}
		describeAfterCreate++
		if describeAfterCreate == 1 {
			fmt.Fprint(w, `{"Namespaces":[{"Namespace":"demo","InstanceId":"inst-unit","Status":"CREATING","Ha":false,"ResourceSpec":{"Cpu":2,"MemoryGB":8},"Tags":[]}]}`)
			return
		}
		fmt.Fprint(w, `{"Namespaces":[]}`)
	}))
	t.Cleanup(server.Close)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
	res.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: vvpNamespaceCreateTestValue(t, sch, "15s", 2, 8)}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("a namespace that disappeared before SUCCESS returned no diagnostic")
	}
	for attribute, want := range map[string]string{"id": "inst-unit:demo", "instance_id": "inst-unit", "namespace": "demo"} {
		var value types.String
		if err := resp.State.GetAttribute(context.Background(), path.Root(attribute), &value); err != nil {
			t.Fatalf("reading %s after the failed create: %v", attribute, err)
		}
		if value.IsNull() || value.IsUnknown() || value.ValueString() != want {
			t.Fatalf("%s = %v, want %q; diagnostics=%v", attribute, value, want, resp.Diagnostics)
		}
	}
}

func TestUnitRealtimeComputeVvpNamespaceSpecJSONOrZero(t *testing.T) {
	server, mock := vvpNamespaceUpdateTestServer(t, false, 0, nil)
	res, sch := vvpNamespaceUpdateTestResource(t, server.URL)
	stateValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 1, 4)
	planValue := vvpNamespaceUpdateTestValue(t, sch, "1m", 2, 8)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(context.Background(), fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: planValue}, State: tfsdk.State{Schema: sch, Raw: stateValue}}, resp)
	guaranteed, elastic, _, missingSide, _ := mock.writeRecord()
	if resp.Diagnostics.HasError() || missingSide || guaranteed != `{"Cpu":0,"MemoryGB":0}` || elastic != `{"Cpu":2,"MemoryGB":8}` {
		t.Fatalf("update guaranteed=%q elastic=%q missing=%v diagnostics=%v", guaranteed, elastic, missingSide, resp.Diagnostics)
	}
}
