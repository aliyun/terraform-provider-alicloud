package cloudmonitorservice_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const cmsCloudResourceResourceId = "alicloud_cms_cloud_resource.default"

// The provider and the resource are pinned to this region: the cloud resource
// center is addressed through the provider configuration, so the provider
// region must be known before the configuration is rendered instead of being
// taken from the package-level default, which can be captured before the test
// environment settles the region.
const cmsCloudResourceTestRegionEnv = "ALICLOUD_CMS_CLOUD_RESOURCE_TEST_REGION"

func cmsCloudResourceTestRegion() string {
	for _, name := range []string{cmsCloudResourceTestRegionEnv, "ALICLOUD_REGION"} {
		if region := strings.TrimSpace(os.Getenv(name)); region != "" {
			return region
		}
	}
	return "cn-hangzhou"
}

// TestAccAliCloudCmsCloudResource_basic covers the lifecycles of the region-level
// CMS 2.0 cloud resource center: an actual CreateCloudResource, the same-region
// idempotent adoption of a center enabled outside Terraform, the timeouts-only
// Update, the delete read-back, Import, and the guards that reject a provider
// region that is not the activation region. The complete variant separately
// covers both configurable operation timeouts. Each apply is followed by the framework's
// implicit empty-plan check, which proves the read-back converges and that a
// repeated apply is a no-op. The resource is a per-region singleton: destroying
// it disables the cloud resource center of the test region, which CheckDestroy
// confirms.
func cmsCloudResourceOtherRegion(region string) string {
	if region == "cn-beijing" {
		return "cn-shanghai"
	}
	return "cn-beijing"
}

func TestAccAliCloudCmsCloudResource_basic(t *testing.T) {
	region := cmsCloudResourceTestRegion()
	// A region other than the provider region for the ModifyPlan rejection
	// step; the value only has to differ, because the plan is rejected before
	// any request is issued.
	otherRegion := cmsCloudResourceOtherRegion(region)

	runCmsCloudResourceTest(t, region, []resource.TestStep{
		{
			// Start from a disabled cloud resource center so the apply
			// exercises CreateCloudResource instead of taking the
			// already-enabled shortcut of the idempotent create.
			PreConfig: func() { prepareCmsCloudResourceCreateState(t) },
			Config:    testAccAliCloudCmsCloudResourceConfig(region),
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("id"), knownvalue.StringExact(region)),
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("region"), knownvalue.StringExact(region)),
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("region_id"), knownvalue.StringExact(region)),
			},
		},
		{
			ResourceName:      cmsCloudResourceResourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
		// timeouts is the only mutable argument: changing it reaches Update,
		// which must read the live cloud resource center instead of
		// persisting an unknown value.
		{
			Config: testAccAliCloudCmsCloudResourceConfigWithCreateTimeout(region, "10m"),
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("id"), knownvalue.StringExact(region)),
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("region"), knownvalue.StringExact(region)),
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("region_id"), knownvalue.StringExact(region)),
			},
		},
		{
			// timeouts is local configuration with no cloud counterpart; the
			// test framework excludes it from the import comparison, so the
			// import validates the remaining state.
			ResourceName:      cmsCloudResourceResourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
		{
			// Removing the local timeouts block returns to the defaults and
			// reaches Update again; the center itself is unchanged.
			Config: testAccAliCloudCmsCloudResourceConfig(region),
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("id"), knownvalue.StringExact(region)),
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("region"), knownvalue.StringExact(region)),
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("region_id"), knownvalue.StringExact(region)),
			},
		},
		{
			ResourceName:      cmsCloudResourceResourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
		{
			// The cloud resource center is activated in a single region and
			// addressed through the provider configuration, so a region that
			// differs from the provider region is rejected at plan time
			// instead of managing another region through this client.
			Config:      testAccAliCloudCmsCloudResourceConfigWithMismatchedRegion(region, otherRegion),
			ExpectError: regexp.MustCompile(`Region must match the provider region`),
		},
		{
			// Destroy and refresh bypass ModifyPlan, so the Read guard must
			// reject an import whose region differs from the activation
			// region instead of reading another region's center.
			ResourceName:  cmsCloudResourceResourceId,
			ImportState:   true,
			ImportStateId: otherRegion,
			ExpectError:   regexp.MustCompile(`region does not match the provider region`),
		},
		{
			// Import through a provider configured for another region while
			// the center is activated in the test region. GetCloudResource
			// is account-wide, so the import reaches Read with the wrong
			// provider region and must report the actual activation region.
			Config:        testAccAliCloudCmsCloudResourceConfig(otherRegion),
			ResourceName:  cmsCloudResourceResourceId,
			ImportState:   true,
			ImportStateId: region,
			ExpectError:   regexp.MustCompile(`region does not match the provider region`),
		},
		{
			// Destroy in the middle of the lifecycle: Delete must read the
			// center back and only succeed when GetCloudResource stops
			// reporting it.
			Destroy: true,
			Config:  testAccAliCloudCmsCloudResourceConfig(region),
		},
		{
			// The center is enabled in another region before the apply, so
			// Create reports the activation region instead of adopting or
			// creating an object it cannot manage.
			PreConfig:   func() { prepareCmsCloudResourceForeignRegionState(t, otherRegion) },
			Config:      testAccAliCloudCmsCloudResourceConfig(region),
			ExpectError: regexp.MustCompile(`region does not match the provider region`),
		},
		{
			// The center is enabled outside Terraform before the apply, so
			// the create adopts it idempotently instead of calling
			// CreateCloudResource.
			PreConfig: func() { prepareCmsCloudResourceTakeoverState(t, otherRegion) },
			Config:    testAccAliCloudCmsCloudResourceConfig(region),
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("id"), knownvalue.StringExact(region)),
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("region"), knownvalue.StringExact(region)),
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("region_id"), knownvalue.StringExact(region)),
			},
		},
		{
			ResourceName:      cmsCloudResourceResourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
	})
}

func TestAccAliCloudCmsCloudResource_complete(t *testing.T) {
	region := cmsCloudResourceTestRegion()
	otherRegion := cmsCloudResourceOtherRegion(region)
	establishCmsCloudResourceForeignBaseline(t, region, otherRegion)
	runCmsCloudResourceTest(t, region, []resource.TestStep{
		{
			PreConfig: func() { prepareCmsCloudResourceCreateState(t) },
			Config:    testAccAliCloudCmsCloudResourceConfigWithTimeouts(region, "10m", "10m"),
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("id"), knownvalue.StringExact(region)),
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("region"), knownvalue.StringExact(region)),
				statecheck.ExpectKnownValue(cmsCloudResourceResourceId, tfjsonpath.New("region_id"), knownvalue.StringExact(region)),
			},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(cmsCloudResourceResourceId, "timeouts.create", "10m"),
				resource.TestCheckResourceAttr(cmsCloudResourceResourceId, "timeouts.delete", "10m"),
			),
		},
		{
			ResourceName:      cmsCloudResourceResourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
		{
			Config: testAccAliCloudCmsCloudResourceConfigWithTimeouts(region, "20m", "20m"),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(cmsCloudResourceResourceId, "id", region),
				resource.TestCheckResourceAttr(cmsCloudResourceResourceId, "region_id", region),
				resource.TestCheckResourceAttr(cmsCloudResourceResourceId, "timeouts.create", "20m"),
				resource.TestCheckResourceAttr(cmsCloudResourceResourceId, "timeouts.delete", "20m"),
			),
		},
		{
			ResourceName:      cmsCloudResourceResourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
		{
			Config: testAccAliCloudCmsCloudResourceConfig(region),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(cmsCloudResourceResourceId, "id", region),
				resource.TestCheckResourceAttr(cmsCloudResourceResourceId, "region_id", region),
				resource.TestCheckNoResourceAttr(cmsCloudResourceResourceId, "timeouts.create"),
				resource.TestCheckNoResourceAttr(cmsCloudResourceResourceId, "timeouts.delete"),
			),
		},
		{
			ResourceName:      cmsCloudResourceResourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
	})
}

func TestAccAliCloudCmsCloudResource_foreignBaseline(t *testing.T) {
	region := cmsCloudResourceTestRegion()
	otherRegion := cmsCloudResourceOtherRegion(region)
	establishCmsCloudResourceForeignBaseline(t, region, otherRegion)
	runCmsCloudResourceTest(t, region, []resource.TestStep{
		{
			Config:      testAccAliCloudCmsCloudResourceConfig(region),
			ExpectError: regexp.MustCompile(`region does not match the provider region`),
		},
	})
}

func runCmsCloudResourceTest(t *testing.T, region string, steps []resource.TestStep) {
	t.Helper()
	t.Cleanup(func() {
		client := cmsCloudResourceCapturedClient()
		if client == nil {
			return
		}
		if err := restoreCmsCloudResourceBaseline(client); err != nil {
			t.Errorf("restoring the pre-test CMS cloud resource center state: %v", err)
		}
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			captureCmsCloudResourceBaseline(t, region)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCmsCloudResourceDestroy,
		Steps:                    steps,
	})
}

// testAccCheckCmsCloudResourceDestroy verifies the cloud resource center of the
// test region is disabled: GetCloudResource reports CloudResourceNotExist once
// the singleton is deleted. The pre-test state is restored afterwards so a
// green run does not change the shared account. The client captured by PreCheck
// is used instead of the shared provider meta, because a step may configure the
// provider for another region.
func testAccCheckCmsCloudResourceDestroy(s *terraform.State) error {
	client := cmsCloudResourceCapturedClient()
	if client == nil {
		client = acctest.Provider.Meta().(*tfclient.AliyunClient)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cms_cloud_resource" {
			continue
		}
		enabled, err := cmsCloudResourceEnabled(ctx, client)
		if err != nil {
			return fmt.Errorf("checking destroy of %s %s: %w", rs.Type, rs.Primary.ID, err)
		}
		if enabled {
			return fmt.Errorf("the resource %s %s was not destroyed: the CMS cloud resource center is still enabled", rs.Type, rs.Primary.ID)
		}
	}
	return restoreCmsCloudResourceBaseline(client)
}

// The cloud resource center is a region-level singleton, so the test records
// the pre-test state and puts it back after the destroy step: a green run must
// not change the shared account.
var (
	cmsCloudResourceBaselineMu            sync.Mutex
	cmsCloudResourceBaselineEnabled       bool
	cmsCloudResourceBaselineRegion        string
	cmsCloudResourceBaselineRestoreClient *tfclient.AliyunClient
	cmsCloudResourceBaselineTestClient    *tfclient.AliyunClient
)

func cmsCloudResourceCapturedClient() *tfclient.AliyunClient {
	cmsCloudResourceBaselineMu.Lock()
	defer cmsCloudResourceBaselineMu.Unlock()
	return cmsCloudResourceBaselineTestClient
}

func cmsCloudResourceBaselineSnapshot() (bool, string, *tfclient.AliyunClient) {
	cmsCloudResourceBaselineMu.Lock()
	defer cmsCloudResourceBaselineMu.Unlock()
	return cmsCloudResourceBaselineEnabled, cmsCloudResourceBaselineRegion, cmsCloudResourceBaselineRestoreClient
}

func captureCmsCloudResourceBaseline(t *testing.T, region string) {
	t.Helper()
	client := configureCmsCloudResourceClient(t, region)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	baseline, err := readCmsCloudResourceBaseline(ctx, client)
	cancel()
	if err != nil {
		t.Fatalf("reading the pre-test CMS cloud resource center state: %v", err)
	}
	cmsCloudResourceBaselineMu.Lock()
	cmsCloudResourceBaselineEnabled = baseline.enabled
	cmsCloudResourceBaselineRegion = baseline.region
	cmsCloudResourceBaselineRestoreClient = baseline.client
	cmsCloudResourceBaselineTestClient = client
	cmsCloudResourceBaselineMu.Unlock()
	t.Logf("pre-test CMS cloud resource center enabled=%t activation=%q", baseline.enabled, baseline.region)
}

type cmsCloudResourceBaselineState struct {
	enabled bool
	region  string
	client  *tfclient.AliyunClient
}

func readCmsCloudResourceBaseline(ctx context.Context, client *tfclient.AliyunClient) (cmsCloudResourceBaselineState, error) {
	object, enabled, err := cmsCloudResourceDescribe(ctx, client)
	if err != nil {
		return cmsCloudResourceBaselineState{}, err
	}
	baseline := cmsCloudResourceBaselineState{enabled: enabled, client: client}
	if !enabled {
		return baseline, nil
	}
	baseline.region = cmsCloudResourceRegionId(object)
	if baseline.region == "" {
		return cmsCloudResourceBaselineState{}, fmt.Errorf("the enabled cloud resource center has no activation region")
	}
	if baseline.region != client.RegionId {
		baseline.client, err = newCmsCloudResourceActivationClient(baseline.region)
		if err != nil {
			return cmsCloudResourceBaselineState{}, fmt.Errorf("configuring the activation-region client for %s: %w", baseline.region, err)
		}
	}
	return baseline, nil
}

func establishCmsCloudResourceForeignBaseline(t *testing.T, region, otherRegion string) {
	t.Helper()
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("skipping CMS cloud resource center baseline setup without TF_ACC")
	}
	acctest.PreCheck(t)
	client := configureCmsCloudResourceClient(t, region)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	original, err := readCmsCloudResourceBaseline(ctx, client)
	cancel()
	if err != nil {
		t.Fatalf("reading the outer CMS cloud resource center baseline: %v", err)
	}
	t.Cleanup(func() {
		if err := restoreCmsCloudResourceBaselineState(client, original); err != nil {
			t.Errorf("restoring the outer CMS cloud resource center baseline: %v", err)
		}
	})
	foreignClient, err := newCmsCloudResourceActivationClient(otherRegion)
	if err != nil {
		t.Fatalf("configuring the foreign baseline client for %s: %v", otherRegion, err)
	}
	foreign := cmsCloudResourceBaselineState{enabled: true, region: otherRegion, client: foreignClient}
	if err := restoreCmsCloudResourceBaselineState(client, foreign); err != nil {
		t.Fatalf("establishing the initial foreign-region baseline in %s: %v", otherRegion, err)
	}
	t.Logf("established initial foreign-region CMS cloud resource center baseline: enabled=true activation=%q", otherRegion)
}

// configureCmsCloudResourceClient builds a private provider instance for the
// given region and returns its client. It never reconfigures the shared
// acctest.Provider, which Terraform configures for the commands under test.
func configureCmsCloudResourceClient(t *testing.T, region string) *tfclient.AliyunClient {
	t.Helper()
	client, err := newCmsCloudResourceClient(region)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func configureCmsCloudResourceActivationClient(t *testing.T, region string) *tfclient.AliyunClient {
	t.Helper()
	client, err := newCmsCloudResourceActivationClient(region)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func newCmsCloudResourceClient(region string) (*tfclient.AliyunClient, error) {
	return newCmsCloudResourceClientWithEndpoint(region, "")
}

func newCmsCloudResourceClientWithEndpoint(region, endpoint string) (*tfclient.AliyunClient, error) {
	// Use a private provider instance: the shared acctest.Provider is also the
	// object Terraform configures, and reconfiguring it from a test helper would
	// race with the commands under test.
	p := sdkv2.Provider()
	rawConfig := map[string]interface{}{"region": region}
	if endpoint != "" {
		rawConfig["endpoints"] = []interface{}{map[string]interface{}{"cms": endpoint}}
	}
	raw := sdkterraform.NewResourceConfigRaw(rawConfig)
	if diagnostics := p.Configure(context.Background(), raw); diagnostics.HasError() {
		return nil, fmt.Errorf("configuring a provider client for %s: %v", region, diagnostics)
	}
	client, ok := p.Meta().(*tfclient.AliyunClient)
	if !ok || client == nil {
		return nil, fmt.Errorf("the provider did not expose a client for %s", region)
	}
	if client.RegionId != region {
		return nil, fmt.Errorf("the provider resolved the client to %s instead of the requested %s", client.RegionId, region)
	}
	return client, nil
}

func newCmsCloudResourceActivationClient(region string) (*tfclient.AliyunClient, error) {
	return newCmsCloudResourceClientWithEndpoint(region, fmt.Sprintf("cms.%s.aliyuncs.com", region))
}

// prepareCmsCloudResourceCreateState disables a cloud resource center that was
// enabled before the test, so the first apply takes the CreateCloudResource
// path. The recorded baseline is restored by CheckDestroy and the test cleanup.
func prepareCmsCloudResourceCreateState(t *testing.T) {
	t.Helper()
	client := cmsCloudResourceCapturedClient()
	if client == nil {
		t.Fatal("the pre-test baseline client was not captured")
	}
	baselineEnabled, _, baselineClient := cmsCloudResourceBaselineSnapshot()
	if baselineEnabled {
		if baselineClient == nil {
			t.Fatal("the original activation-region client was not captured")
		}
		client = baselineClient
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	disabled, err := cmsCloudResourceDisable(ctx, client)
	if err != nil {
		t.Fatalf("disabling the cloud resource center before the create step: %v", err)
	}
	if disabled {
		t.Log("the pre-test cloud resource center was enabled; disabled it so the create step exercises CreateCloudResource")
	}
}

func cmsCloudResourceDisable(ctx context.Context, client *tfclient.AliyunClient) (bool, error) {
	enabled, err := cmsCloudResourceEnabled(ctx, client)
	if err != nil {
		return false, err
	}
	if !enabled {
		return false, nil
	}
	_, err = helper.RetryWithPolicy(ctx, 0, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RoaDelete("Cms", "2024-03-30", "/cloudresource", nil, nil, nil, false)
	})
	if err != nil && !errs.IsExpectedErrors(err, []string{"CloudResourceNotExist"}) {
		return true, err
	}
	// A delete through a region that is not the activation region reports
	// success without disabling anything, so the read-back decides.
	deleted, err := cmsCloudResourceWaitDisabled(ctx, client)
	if err != nil {
		return true, err
	}
	if !deleted {
		return true, fmt.Errorf("the cloud resource center is still enabled after DeleteCloudResource through %s; it may be activated in another region", client.RegionId)
	}
	return true, nil
}

// cmsCloudResourceWaitDisabled polls until the center is gone or the context
// deadline expires, mirroring the resource's delete read-back.
func cmsCloudResourceWaitDisabled(ctx context.Context, client *tfclient.AliyunClient) (bool, error) {
	for {
		enabled, err := cmsCloudResourceEnabled(ctx, client)
		if err != nil {
			return false, err
		}
		if !enabled {
			return true, nil
		}
		select {
		case <-ctx.Done():
			return false, nil
		case <-time.After(3 * time.Second):
		}
	}
}

// prepareCmsCloudResourceForeignRegionState enables the cloud resource center in
// another region before an apply configured for the test region, so the create
// has to reject the activation region it cannot manage.
func prepareCmsCloudResourceForeignRegionState(t *testing.T, otherRegion string) {
	t.Helper()
	foreignClient := configureCmsCloudResourceActivationClient(t, otherRegion)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	before, enabledBefore, err := cmsCloudResourceDescribe(ctx, foreignClient)
	if err != nil {
		t.Fatalf("reading the cloud resource center before enabling it in %s: %v", otherRegion, err)
	}
	t.Logf("cloud resource center before enabling it in %s: enabled=%t activation=%q", otherRegion, enabledBefore, cmsCloudResourceRegionId(before))
	if err := cmsCloudResourceEnable(ctx, foreignClient); err != nil {
		t.Fatalf("enabling the cloud resource center in %s before the cross-region create step: %v", otherRegion, err)
	}
	object, found, err := cmsCloudResourceDescribe(ctx, foreignClient)
	if err != nil {
		t.Fatalf("reading the cloud resource center after enabling it in %s: %v", otherRegion, err)
	}
	activation := cmsCloudResourceRegionId(object)
	if !found || activation != otherRegion {
		t.Fatalf("the cross-region precondition was not established: enabled=%t activation=%q, want %s", found, activation, otherRegion)
	}
	t.Logf("cloud resource center enabled and activated in %s before the cross-region create step", activation)
}

// prepareCmsCloudResourceTakeoverState clears the center enabled in another
// region by the previous step and enables it in the test region, so the create
// adopts an existing center idempotently instead of calling CreateCloudResource.
func prepareCmsCloudResourceTakeoverState(t *testing.T, otherRegion string) {
	t.Helper()
	testClient := cmsCloudResourceCapturedClient()
	if testClient == nil {
		t.Fatal("the pre-test baseline client was not captured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	foreignClient := configureCmsCloudResourceActivationClient(t, otherRegion)
	if before, enabled, err := cmsCloudResourceDescribe(ctx, foreignClient); err != nil {
		t.Fatalf("reading the cloud resource center before the takeover step: %v", err)
	} else {
		t.Logf("cloud resource center before the takeover step: enabled=%t activation=%q", enabled, cmsCloudResourceRegionId(before))
	}
	_, foreignErr := cmsCloudResourceDisable(ctx, foreignClient)
	if foreignErr != nil {
		t.Fatalf("disabling the cloud resource center before the takeover step: %v", foreignErr)
	}
	if err := cmsCloudResourceEnable(ctx, testClient); err != nil {
		t.Fatalf("enabling the cloud resource center before the takeover step: %v", err)
	}
	object, found, err := cmsCloudResourceDescribe(ctx, testClient)
	if err != nil {
		t.Fatalf("reading the cloud resource center after enabling it before the takeover step: %v", err)
	}
	activation := cmsCloudResourceRegionId(object)
	if !found || activation != testClient.RegionId {
		t.Fatalf("the takeover precondition was not established: enabled=%t activation=%q, want %s", found, activation, testClient.RegionId)
	}
	t.Logf("cloud resource center enabled and activated in %s before the takeover step", activation)
}

// cmsCloudResourceEnable enables the cloud resource center and verifies the
// outcome through a read-back, because a concurrent enable may have landed while
// the call reported an error.
func cmsCloudResourceEnable(ctx context.Context, client *tfclient.AliyunClient) error {
	_, err := helper.RetryWithPolicy(ctx, 0, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RoaPost("Cms", "2024-03-30", "/cloudresource", nil, nil, nil, false)
	})
	if err != nil {
		if enabled, getErr := cmsCloudResourceEnabled(ctx, client); getErr != nil || !enabled {
			return err
		}
	}
	return nil
}

// restoreCmsCloudResourceBaseline restores both existence and the original
// activation region, including when the test moved an initially foreign center.
func restoreCmsCloudResourceBaseline(client *tfclient.AliyunClient) error {
	enabled, region, baselineClient := cmsCloudResourceBaselineSnapshot()
	return restoreCmsCloudResourceBaselineState(client, cmsCloudResourceBaselineState{
		enabled: enabled, region: region, client: baselineClient,
	})
}

func restoreCmsCloudResourceBaselineState(client *tfclient.AliyunClient, baseline cmsCloudResourceBaselineState) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	object, currentEnabled, err := cmsCloudResourceDescribe(ctx, client)
	if err != nil {
		return fmt.Errorf("reading the current state: %w", err)
	}
	if currentEnabled {
		currentRegion := cmsCloudResourceRegionId(object)
		if currentRegion == "" {
			return fmt.Errorf("the current cloud resource center has no activation region")
		}
		if !baseline.enabled || currentRegion != baseline.region {
			currentClient := client
			if currentRegion != client.RegionId {
				currentClient, err = newCmsCloudResourceActivationClient(currentRegion)
				if err != nil {
					return fmt.Errorf("configuring the current activation-region client for %s: %w", currentRegion, err)
				}
			}
			if _, err := cmsCloudResourceDisable(ctx, currentClient); err != nil {
				return fmt.Errorf("disabling the cloud resource center activated in %s: %w", currentRegion, err)
			}
			currentEnabled = false
		}
	}

	if baseline.enabled && !currentEnabled {
		if baseline.client == nil || baseline.region == "" {
			return fmt.Errorf("the original activation-region baseline is incomplete")
		}
		if err := cmsCloudResourceEnable(ctx, baseline.client); err != nil {
			return fmt.Errorf("re-enabling the cloud resource center in %s: %w", baseline.region, err)
		}
	}

	object, currentEnabled, err = cmsCloudResourceDescribe(ctx, client)
	if err != nil {
		return fmt.Errorf("verifying the restored state: %w", err)
	}
	if currentEnabled != baseline.enabled {
		return fmt.Errorf("the cloud resource center enabled state is %t, want %t", currentEnabled, baseline.enabled)
	}
	if currentEnabled && cmsCloudResourceRegionId(object) != baseline.region {
		return fmt.Errorf("the cloud resource center activation region is %q, want %q", cmsCloudResourceRegionId(object), baseline.region)
	}
	log.Printf("CMS cloud resource center restored: enabled=%t activation=%q", currentEnabled, cmsCloudResourceRegionId(object))
	return nil
}

func cmsCloudResourceEnabled(ctx context.Context, client *tfclient.AliyunClient) (bool, error) {
	_, found, err := cmsCloudResourceDescribe(ctx, client)
	return found, err
}

func cmsCloudResourceDescribe(ctx context.Context, client *tfclient.AliyunClient) (map[string]interface{}, bool, error) {
	object, err := helper.RetryWithPolicy(ctx, 0, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RoaGetNoRetry("Cms", "2024-03-30", "/cloudresource", nil, nil, nil)
	})
	if err == nil {
		return object, true, nil
	}
	if errs.IsExpectedErrors(err, []string{"CloudResourceNotExist"}) {
		return nil, false, nil
	}
	return nil, false, err
}

func cmsCloudResourceRegionId(object map[string]interface{}) string {
	if regionId, ok := object["regionId"].(string); ok {
		return regionId
	}
	return ""
}

// ci:terraform-cli
func TestUnitCmsCloudResourceCrossRegionReadDeleteThroughCore(t *testing.T) {
	for _, operation := range []string{"refresh", "destroy"} {
		t.Run(operation, func(t *testing.T) {
			mock := &cmsCloudResourceCoreMock{}
			client := newCmsCloudResourceMockClient(t, cmsCloudResourceUnitRegion, mock.handle(t, cmsCloudResourceUnitRegion))
			mock.client = client
			config := testUnitCmsCloudResourceConfig("")
			failureStep := resource.TestStep{
				PreConfig: func() {
					client.RegionId = cmsCloudResourceUnitOtherRegion
				},
				RefreshState: operation == "refresh",
				Destroy:      operation == "destroy",
				ExpectError:  regexp.MustCompile(`region does not match the provider region`),
			}
			if operation == "destroy" {
				failureStep.Config = config
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV5ProviderFactories: cmsCloudResourceCoreProviderFactories(t, client),
				Steps: []resource.TestStep{
					{Config: config},
					failureStep,
					{
						PreConfig: func() { client.RegionId = cmsCloudResourceUnitRegion },
						Config:    config,
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
						},
					},
				},
			})
			if got := mock.postCallsSnapshot(); got != 1 {
				t.Fatalf("CreateCloudResource calls = %d, want 1 so the recovery step reused the retained state", got)
			}
			deleteCalls, deleteRegions, object := mock.deleteSnapshot()
			if deleteCalls != 1 {
				t.Fatalf("DeleteCloudResource calls = %d, want only the final cleanup call", deleteCalls)
			}
			if len(deleteRegions) != 1 || deleteRegions[0] != cmsCloudResourceUnitRegion {
				t.Fatalf("DeleteCloudResource provider regions = %v, want [%s]", deleteRegions, cmsCloudResourceUnitRegion)
			}
			if object != nil {
				t.Fatalf("the final cleanup did not remove the mock center: %v", object)
			}
		})
	}
}

// ci:terraform-cli
func TestUnitCmsCloudResourceDeletePersistentThroughCore(t *testing.T) {
	mock := &cmsCloudResourceCoreMock{acceptedDeletesWithoutEffect: 1}
	client := newCmsCloudResourceMockClient(t, cmsCloudResourceUnitRegion, mock.handle(t, cmsCloudResourceUnitRegion))
	mock.client = client
	config := testUnitCmsCloudResourceConfig("8s")
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: cmsCloudResourceCoreProviderFactories(t, client),
		Steps: []resource.TestStep{
			{Config: config},
			{
				Config:      config,
				Destroy:     true,
				ExpectError: regexp.MustCompile(`timeout while waiting for resource to be gone`),
			},
		},
	})
	deleteCalls, deleteRegions, object := mock.deleteSnapshot()
	if deleteCalls != 2 {
		t.Fatalf("DeleteCloudResource calls = %d, want the failed destroy and successful retry", deleteCalls)
	}
	if mock.getCallsAfterDeleteSnapshot() < 2 {
		t.Fatal("GetCloudResource did not observe both the persistent center and the converged retry")
	}
	for _, region := range deleteRegions {
		if region != cmsCloudResourceUnitRegion {
			t.Fatalf("DeleteCloudResource used provider region %q, want %q", region, cmsCloudResourceUnitRegion)
		}
	}
	if object != nil {
		t.Fatalf("the retry did not remove the mock center: %v", object)
	}
}

// ci:terraform-cli
func TestUnitCmsCloudResourceDeleteShortBudgetThroughCore(t *testing.T) {
	mock := &cmsCloudResourceCoreMock{}
	client := newCmsCloudResourceMockClient(t, cmsCloudResourceUnitRegion, mock.handle(t, cmsCloudResourceUnitRegion))
	mock.client = client
	config := testUnitCmsCloudResourceConfig("4s")
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: cmsCloudResourceCoreProviderFactories(t, client),
		Steps: []resource.TestStep{
			{Config: config},
			{
				Config:  config,
				Destroy: true,
			},
		},
	})
	deleteCalls, deleteRegions, object := mock.deleteSnapshot()
	if deleteCalls != 1 {
		t.Fatalf("DeleteCloudResource calls = %d, want 1", deleteCalls)
	}
	if len(deleteRegions) != 1 || deleteRegions[0] != cmsCloudResourceUnitRegion {
		t.Fatalf("DeleteCloudResource provider regions = %v, want [%s]", deleteRegions, cmsCloudResourceUnitRegion)
	}
	if mock.getCallsAfterDeleteSnapshot() < 1 {
		t.Fatal("GetCloudResource was not called to read back the center inside the short delete budget")
	}
	if object != nil {
		t.Fatalf("the destroy did not remove the mock center: %v", object)
	}
}

// ci:terraform-cli
func TestUnitCmsCloudResourceDeleteWithinWaitMarginThroughCore(t *testing.T) {
	for _, persistent := range []bool{false, true} {
		name := "removed"
		if persistent {
			name = "persistent"
		}
		t.Run(name, func(t *testing.T) {
			mock := &cmsCloudResourceCoreMock{}
			if persistent {
				mock.acceptedDeletesWithoutEffect = 1
			}
			client := newCmsCloudResourceMockClient(t, cmsCloudResourceUnitRegion, mock.handle(t, cmsCloudResourceUnitRegion))
			mock.client = client
			config := testUnitCmsCloudResourceConfig("1s")
			destroyStep := resource.TestStep{
				Config:  config,
				Destroy: true,
			}
			if persistent {
				destroyStep.ExpectError = regexp.MustCompile(`timeout while waiting for resource to be gone`)
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV5ProviderFactories: cmsCloudResourceCoreProviderFactories(t, client),
				Steps: []resource.TestStep{
					{Config: config},
					destroyStep,
				},
			})
			deleteCalls, deleteRegions, object := mock.deleteSnapshot()
			wantDeletes := 1
			wantReads := 1
			if persistent {
				wantDeletes = 2
				wantReads = 2
			}
			if deleteCalls != wantDeletes {
				t.Fatalf("DeleteCloudResource calls = %d, want %d", deleteCalls, wantDeletes)
			}
			if len(deleteRegions) != wantDeletes {
				t.Fatalf("DeleteCloudResource providers = %v, want %d calls in %q", deleteRegions, wantDeletes, cmsCloudResourceUnitRegion)
			}
			for _, region := range deleteRegions {
				if region != cmsCloudResourceUnitRegion {
					t.Fatalf("DeleteCloudResource used provider region %q, want %q", region, cmsCloudResourceUnitRegion)
				}
			}
			if got := mock.getCallsAfterDeleteSnapshot(); got < wantReads {
				t.Fatalf("GetCloudResource calls after DeleteCloudResource = %d, want at least %d", got, wantReads)
			}
			if object != nil {
				t.Fatalf("the destroy did not remove the mock center: %v", object)
			}
		})
	}
}

// ci:terraform-cli
func TestUnitCmsCloudResourceDeleteFinalReadAfterBudgetExpiryThroughCore(t *testing.T) {
	for _, persistent := range []bool{false, true} {
		name := "removed"
		if persistent {
			name = "persistent"
		}
		t.Run(name, func(t *testing.T) {
			mock := &cmsCloudResourceCoreMock{
				deleteDelay:   1200 * time.Millisecond,
				readBackDelay: 1000 * time.Millisecond,
			}
			if persistent {
				mock.acceptedDeletesWithoutEffect = 1
			}
			client := newCmsCloudResourceMockClient(t, cmsCloudResourceUnitRegion, mock.handle(t, cmsCloudResourceUnitRegion))
			mock.client = client
			config := testUnitCmsCloudResourceConfig("2s")
			destroyStep := resource.TestStep{
				Config:  config,
				Destroy: true,
			}
			if persistent {
				destroyStep.ExpectError = regexp.MustCompile(`timeout while waiting for resource to be gone`)
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV5ProviderFactories: cmsCloudResourceCoreProviderFactories(t, client),
				Steps: []resource.TestStep{
					{Config: config},
					destroyStep,
				},
			})
			deleteCalls, deleteRegions, object := mock.deleteSnapshot()
			wantDeletes := 1
			wantReads := 1
			if persistent {
				wantDeletes = 2
				wantReads = 2
			}
			if deleteCalls != wantDeletes {
				t.Fatalf("DeleteCloudResource calls = %d, want %d", deleteCalls, wantDeletes)
			}
			if len(deleteRegions) != wantDeletes {
				t.Fatalf("DeleteCloudResource providers = %v, want %d calls in %q", deleteRegions, wantDeletes, cmsCloudResourceUnitRegion)
			}
			for _, region := range deleteRegions {
				if region != cmsCloudResourceUnitRegion {
					t.Fatalf("DeleteCloudResource used provider region %q, want %q", region, cmsCloudResourceUnitRegion)
				}
			}
			if got := mock.getCallsAfterDeleteSnapshot(); got < wantReads {
				t.Fatalf("GetCloudResource calls after DeleteCloudResource = %d, want at least %d", got, wantReads)
			}
			if object != nil {
				t.Fatalf("the destroy did not remove the mock center: %v", object)
			}
		})
	}
}

// ci:terraform-cli
func TestUnitCmsCloudResourceDeleteTinyWaitBudgetThroughCore(t *testing.T) {
	for _, persistent := range []bool{false, true} {
		name := "removed"
		if persistent {
			name = "persistent"
		}
		t.Run(name, func(t *testing.T) {
			mock := &cmsCloudResourceCoreMock{readBackDelay: 1500 * time.Millisecond}
			if persistent {
				mock.acceptedDeletesWithoutEffect = 1
			}
			client := newCmsCloudResourceMockClient(t, cmsCloudResourceUnitRegion, mock.handle(t, cmsCloudResourceUnitRegion))
			mock.client = client
			config := testUnitCmsCloudResourceConfig("1200ms")
			destroyStep := resource.TestStep{
				Config:  config,
				Destroy: true,
			}
			if persistent {
				destroyStep.ExpectError = regexp.MustCompile(`timeout while waiting for resource to be gone`)
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV5ProviderFactories: cmsCloudResourceCoreProviderFactories(t, client),
				Steps: []resource.TestStep{
					{Config: config},
					destroyStep,
				},
			})
			deleteCalls, deleteRegions, object := mock.deleteSnapshot()
			wantDeletes := 1
			wantReads := 1
			if persistent {
				wantDeletes = 2
				wantReads = 2
			}
			if deleteCalls != wantDeletes {
				t.Fatalf("DeleteCloudResource calls = %d, want %d", deleteCalls, wantDeletes)
			}
			if len(deleteRegions) != wantDeletes {
				t.Fatalf("DeleteCloudResource providers = %v, want %d calls in %q", deleteRegions, wantDeletes, cmsCloudResourceUnitRegion)
			}
			for _, region := range deleteRegions {
				if region != cmsCloudResourceUnitRegion {
					t.Fatalf("DeleteCloudResource used provider region %q, want %q", region, cmsCloudResourceUnitRegion)
				}
			}
			if got := mock.getCallsAfterDeleteSnapshot(); got < wantReads {
				t.Fatalf("GetCloudResource calls after DeleteCloudResource = %d, want at least %d", got, wantReads)
			}
			if object != nil {
				t.Fatalf("the destroy did not remove the mock center: %v", object)
			}
		})
	}
}

func TestUnitCmsCloudResourceRestoreForeignBaseline(t *testing.T) {
	for _, movedToTestRegion := range []bool{false, true} {
		name := "failure_before_create"
		if movedToTestRegion {
			name = "cleanup_after_region_change"
		}
		t.Run(name, func(t *testing.T) {
			mock := &cmsCloudResourceCoreMock{
				object: map[string]interface{}{"regionId": cmsCloudResourceUnitOtherRegion},
			}
			testClient := newCmsCloudResourceMockClient(t, cmsCloudResourceUnitRegion, mock.handle(t, cmsCloudResourceUnitRegion))
			baselineClient := newCmsCloudResourceMockClient(t, cmsCloudResourceUnitOtherRegion, mock.handle(t, cmsCloudResourceUnitOtherRegion))
			previousEnabled, previousRegion, previousRestoreClient := cmsCloudResourceBaselineSnapshot()
			previousTestClient := cmsCloudResourceCapturedClient()
			t.Cleanup(func() {
				cmsCloudResourceBaselineMu.Lock()
				cmsCloudResourceBaselineEnabled = previousEnabled
				cmsCloudResourceBaselineRegion = previousRegion
				cmsCloudResourceBaselineRestoreClient = previousRestoreClient
				cmsCloudResourceBaselineTestClient = previousTestClient
				cmsCloudResourceBaselineMu.Unlock()
			})
			cmsCloudResourceBaselineMu.Lock()
			cmsCloudResourceBaselineEnabled = true
			cmsCloudResourceBaselineRegion = cmsCloudResourceUnitOtherRegion
			cmsCloudResourceBaselineRestoreClient = baselineClient
			cmsCloudResourceBaselineTestClient = testClient
			cmsCloudResourceBaselineMu.Unlock()

			prepareCmsCloudResourceCreateState(t)
			if movedToTestRegion {
				mock.setObject(map[string]interface{}{"regionId": cmsCloudResourceUnitRegion})
			}
			if err := restoreCmsCloudResourceBaseline(testClient); err != nil {
				t.Fatalf("restoring the foreign baseline: %v", err)
			}
			object := mock.getObject()
			if got := cmsCloudResourceRegionId(object); got != cmsCloudResourceUnitOtherRegion {
				t.Fatalf("restored activation region = %q, want %q", got, cmsCloudResourceUnitOtherRegion)
			}
		})
	}
}

func testAccAliCloudCmsCloudResourceConfig(region string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = %[1]q
}

resource "alicloud_cms_cloud_resource" "default" {
  region = %[1]q
}
`, region)
}

func testAccAliCloudCmsCloudResourceConfigWithCreateTimeout(region, createTimeout string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = %[1]q
}

resource "alicloud_cms_cloud_resource" "default" {
  region = %[1]q

  timeouts {
    create = %[2]q
  }
}
`, region, createTimeout)
}

func testAccAliCloudCmsCloudResourceConfigWithTimeouts(region, createTimeout, deleteTimeout string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = %[1]q
}

resource "alicloud_cms_cloud_resource" "default" {
  region = %[1]q

  timeouts {
    create = %[2]q
    delete = %[3]q
  }
}
`, region, createTimeout, deleteTimeout)
}

func testAccAliCloudCmsCloudResourceConfigWithMismatchedRegion(providerRegion, resourceRegion string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = %[1]q
}

resource "alicloud_cms_cloud_resource" "default" {
  region = %[2]q
}
`, providerRegion, resourceRegion)
}

func testUnitCmsCloudResourceConfig(deleteTimeout string) string {
	timeouts := ""
	if deleteTimeout != "" {
		timeouts = fmt.Sprintf(`
  timeouts {
    create = "10m"
    delete = %q
  }
`, deleteTimeout)
	}
	return fmt.Sprintf(`
resource "alicloud_cms_cloud_resource" "default" {
  region = %q
%s
}
`, cmsCloudResourceUnitRegion, timeouts)
}

const (
	cmsCloudResourceUnitRegion      = "cn-hangzhou"
	cmsCloudResourceUnitOtherRegion = "cn-beijing"
)

func cmsCloudResourceCoreProviderFactories(t *testing.T, client *tfclient.AliyunClient) map[string]func() (tfprotov5.ProviderServer, error) {
	t.Helper()
	primary := &sdkschema.Provider{}
	primary.SetMeta(client)
	factory, err := provider.ProtoV5ProviderServerFactory(context.Background(), primary)
	if err != nil {
		t.Fatalf("building the muxed provider server: %v", err)
	}
	return map[string]func() (tfprotov5.ProviderServer, error){
		"alicloud": func() (tfprotov5.ProviderServer, error) {
			return factory(), nil
		},
	}
}

func newCmsCloudResourceMockClient(t *testing.T, region string, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("cms", strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	client, err := tfclient.NewClient(&config.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: credential,
		RegionId: region, AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: &sync.Map{}, SkipRegionValidation: true,
		ClientReadTimeout: 20000, ClientConnectTimeout: 5000,
	})
	if err != nil {
		t.Fatalf("building the local Cms client: %v", err)
	}
	return client
}

type cmsCloudResourceCoreMock struct {
	mu sync.Mutex

	client                       *tfclient.AliyunClient
	object                       map[string]interface{}
	postCalls                    int
	acceptedDeletesWithoutEffect int
	getCallsAfterDelete          int
	deleteCalls                  int
	deleteProviderRegions        []string
	deleteDelay                  time.Duration
	readBackDelay                time.Duration
	readBackDelayPending         bool
}

func (m *cmsCloudResourceCoreMock) handle(t *testing.T, writeRegion string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		if strings.TrimSuffix(r.URL.Path, "/") != "/cloudresource" {
			t.Errorf("unexpected Cms request path: %s", r.URL.Path)
			cmsCloudResourceWriteJSON(t, w, http.StatusBadRequest, map[string]interface{}{"code": "UnexpectedRequest"})
			return
		}
		switch r.Method {
		case http.MethodGet:
			if m.deleteCalls > 0 {
				m.getCallsAfterDelete++
			}
			if m.readBackDelayPending {
				m.readBackDelayPending = false
				time.Sleep(m.readBackDelay)
			}
			if m.object == nil {
				cmsCloudResourceWriteJSON(t, w, http.StatusNotFound, map[string]interface{}{
					"code": "CloudResourceNotExist", "message": "CloudResourceNotExist",
				})
				return
			}
			cmsCloudResourceWriteJSON(t, w, http.StatusOK, m.object)
		case http.MethodPost:
			m.postCalls++
			if m.object == nil {
				m.object = map[string]interface{}{"regionId": writeRegion}
			}
			cmsCloudResourceWriteJSON(t, w, http.StatusOK, m.object)
		case http.MethodDelete:
			time.Sleep(m.deleteDelay)
			m.deleteCalls++
			if m.client != nil {
				m.deleteProviderRegions = append(m.deleteProviderRegions, m.client.RegionId)
			}
			if m.deleteCalls > m.acceptedDeletesWithoutEffect {
				m.object = nil
			}
			if m.readBackDelay > 0 {
				m.readBackDelayPending = true
			}
			cmsCloudResourceWriteJSON(t, w, http.StatusOK, map[string]interface{}{})
		default:
			t.Errorf("unexpected Cms request method: %s", r.Method)
			cmsCloudResourceWriteJSON(t, w, http.StatusBadRequest, map[string]interface{}{"code": "UnexpectedRequest"})
		}
	}
}

func (m *cmsCloudResourceCoreMock) postCallsSnapshot() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.postCalls
}

func (m *cmsCloudResourceCoreMock) deleteSnapshot() (int, []string, map[string]interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.deleteCalls, append([]string(nil), m.deleteProviderRegions...), m.object
}

func (m *cmsCloudResourceCoreMock) getCallsAfterDeleteSnapshot() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.getCallsAfterDelete
}

func (m *cmsCloudResourceCoreMock) setObject(object map[string]interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.object = object
}

func (m *cmsCloudResourceCoreMock) getObject() map[string]interface{} {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.object
}

func cmsCloudResourceWriteJSON(t *testing.T, w http.ResponseWriter, status int, body map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("encoding the mock Cms response: %v", err)
	}
}
