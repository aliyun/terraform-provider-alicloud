package live_test

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/live"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The private line is created on a live domain that must already belong to the
// test account; the provider cannot add an unverified domain. openapi.aliyun.com
// is the online liveVideo domain of the domestic test account used for this
// resource, and its video center is cn-shenzhen.
const (
	livePrivateLineTestDomainName        = "openapi.aliyun.com"
	livePrivateLineTestVideoCenter       = "cn-shenzhen"
	livePrivateLineTestAccelerationArea  = "cn-shanghai"
	livePrivateLineTestReplacementArea   = "cn-hangzhou"
	livePrivateLineTestMaxBandwidth      = "200"
	livePrivateLineTestDefaultResourceId = "alicloud_live_private_line.default"
)

type livePrivateLineTestAcceleratorCleanup struct {
	instanceIds map[string]struct{}
}

func newLivePrivateLineTestAcceleratorCleanup() *livePrivateLineTestAcceleratorCleanup {
	return &livePrivateLineTestAcceleratorCleanup{instanceIds: map[string]struct{}{}}
}

func (c *livePrivateLineTestAcceleratorCleanup) capture(instanceId string) {
	if instanceId != "" {
		c.instanceIds[instanceId] = struct{}{}
	}
}

func (c *livePrivateLineTestAcceleratorCleanup) cleanup(deleteAccelerator func(string) error) error {
	instanceIds := make([]string, 0, len(c.instanceIds))
	for instanceId := range c.instanceIds {
		instanceIds = append(instanceIds, instanceId)
	}
	sort.Strings(instanceIds)
	var failures []string
	for _, instanceId := range instanceIds {
		if err := deleteAccelerator(instanceId); err != nil {
			failures = append(failures, fmt.Sprintf("%s: %s", instanceId, err))
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("%s", strings.Join(failures, "; "))
	}
	return nil
}

// CheckDestroy skips empty state and cannot see IDs removed by earlier steps,
// so every captured test-created ID is also released after the test exits.
func testAccLivePrivateLineRegisterAcceleratorCleanup(t *testing.T) *livePrivateLineTestAcceleratorCleanup {
	cleanup := newLivePrivateLineTestAcceleratorCleanup()
	t.Cleanup(func() {
		if len(cleanup.instanceIds) == 0 {
			return
		}
		client, ok := acctest.Provider.Meta().(*tfclient.AliyunClient)
		if !ok || client == nil {
			t.Errorf("no Alibaba Cloud client is available to release %d captured GA instance(s)", len(cleanup.instanceIds))
			return
		}
		if err := cleanup.cleanup(func(instanceId string) error {
			return testAccDeleteLivePrivateLineAccelerator(client, instanceId)
		}); err != nil {
			t.Errorf("releasing captured GA instances after the test: %s", err)
		}
	})
	return cleanup
}

func testAccLivePrivateLineTrackStateInstances(cleanup *livePrivateLineTestAcceleratorCleanup) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type == "alicloud_live_private_line" && rs.Primary != nil {
				cleanup.capture(rs.Primary.Attributes["instance_id"])
			}
		}
		return nil
	}
}

func TestUnitLivePrivateLineAcceleratorCleanupRunsWithEmptyState(t *testing.T) {
	cleanup := newLivePrivateLineTestAcceleratorCleanup()
	cleanup.capture("ga-source")
	cleanup.capture("ga-reuse")
	cleanup.capture("ga-source")

	state := terraform.NewState()
	if got := len(state.RootModule().Resources); got != 0 {
		t.Fatalf("the regression requires empty state, got %d resources", got)
	}
	var deleted []string
	if err := cleanup.cleanup(func(instanceId string) error {
		deleted = append(deleted, instanceId)
		return nil
	}); err != nil {
		t.Fatalf("cleanup with empty state: %s", err)
	}
	if got := strings.Join(deleted, ","); got != "ga-reuse,ga-source" {
		t.Fatalf("captured instances must be released once without state, got %q", got)
	}
}

func testAccLivePrivateLineMockAcceleratorRpc(t *testing.T, client *tfclient.AliyunClient, describeErrors []error, describeCalls, deleteCalls *int) {
	patches := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		switch action {
		case "DescribeAccelerator":
			call := *describeCalls
			(*describeCalls)++
			if call < len(describeErrors) && describeErrors[call] != nil {
				return nil, describeErrors[call]
			}
			return map[string]interface{}{"State": "active"}, nil
		case "DeleteAccelerator":
			(*deleteCalls)++
			return map[string]interface{}{}, nil
		default:
			return nil, fmt.Errorf("unexpected action %s", action)
		}
	})
	t.Cleanup(patches.Reset)
}

func TestUnitLivePrivateLineAcceleratorCleanupErrorClassification(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	unknown := &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("UnknownError"), Message: tea.String("please try again later")}
	unknownWithNotExistData := &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("UnknownError"), Data: tea.String("NotExist.Accelerator"), Message: tea.String("please try again later")}
	approximateNotExist := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("NotExist"), Message: tea.String("accelerator may not exist")}
	notExist := &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotExist.Accelerator"), Message: tea.String("accelerator not exist")}
	cases := []struct {
		name              string
		describeErrors    []error
		wantError         bool
		wantDescribeCalls int
		wantDeleteCalls   int
	}{
		{"persistent entry UnknownError is not success", []error{unknown, unknown, unknown}, true, 3, 0},
		{"persistent poll UnknownError is not success", []error{nil, unknown, unknown, unknown}, true, 4, 1},
		{"approximate NotExist code is not success", []error{approximateNotExist}, true, 1, 0},
		{"NotExist text in UnknownError Data is not success", []error{unknownWithNotExistData, unknownWithNotExistData, unknownWithNotExistData}, true, 3, 0},
		{"precise NotExist is idempotent", []error{notExist}, false, 1, 0},
		{"wrapped precise NotExist is idempotent", []error{&errs.ComplexError{Cause: notExist}}, false, 1, 0},
		{"transient entry UnknownError recovers", []error{unknown, nil, notExist}, false, 3, 1},
		{"transient poll UnknownError recovers", []error{nil, unknown, notExist}, false, 3, 1},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
			describeCalls, deleteCalls := 0, 0
			testAccLivePrivateLineMockAcceleratorRpc(t, client, tt.describeErrors, &describeCalls, &deleteCalls)
			err := testAccDeleteLivePrivateLineAccelerator(client, "ga-test")
			if tt.wantError && err == nil {
				t.Fatal("an error other than precise NotExist.Accelerator must not be reported as released")
			}
			if !tt.wantError && err != nil {
				t.Fatalf("unexpected release error: %s", err)
			}
			if describeCalls != tt.wantDescribeCalls || deleteCalls != tt.wantDeleteCalls {
				t.Fatalf("unexpected call counts: Describe=%d Delete=%d", describeCalls, deleteCalls)
			}
		})
	}
}

func TestUnitLivePrivateLineAcceleratorCleanupContinuesAfterFailure(t *testing.T) {
	cleanup := newLivePrivateLineTestAcceleratorCleanup()
	cleanup.capture("ga-first")
	cleanup.capture("ga-second")
	var deleted []string
	err := cleanup.cleanup(func(instanceId string) error {
		deleted = append(deleted, instanceId)
		if instanceId == "ga-first" {
			return fmt.Errorf("release failed")
		}
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "ga-first") {
		t.Fatalf("the failed ID must be aggregated, got %v", err)
	}
	if got := strings.Join(deleted, ","); got != "ga-first,ga-second" {
		t.Fatalf("one failure must not prevent releasing other IDs, got %q", got)
	}
}

// TestAccAliCloudLivePrivateLine_basic0 covers the minimal create (reuse=no
// creates the acceleration instance), the read-back of the computed identity,
// import, the reuse/bandwidth conditional validation, replacement by an
// acceleration area change, per-type selection when play and publish share a
// stream, and destroy. Destroying the line only unbinds the instance, so the
// test releases the instances it created.
func TestAccAliCloudLivePrivateLine_basic0(t *testing.T) {
	acceleratorCleanup := testAccLivePrivateLineRegisterAcceleratorCleanup(t)
	appName := fmt.Sprintf("tf-testacc%d", tfacctest.RandIntRange(1, 999999))
	streamName := fmt.Sprintf("tf-testacc%d", tfacctest.RandIntRange(1, 999999))
	pairApp := fmt.Sprintf("tf-testacc%d", tfacctest.RandIntRange(1, 999999))
	pairStream := fmt.Sprintf("tf-testacc%d", tfacctest.RandIntRange(1, 999999))
	otherApp := fmt.Sprintf("tf-testacc%d", tfacctest.RandIntRange(1, 999999))
	otherStream := fmt.Sprintf("tf-testacc%d", tfacctest.RandIntRange(1, 999999))
	var replacedInstanceId string
	var pairPlayInstance string
	var otherInstance string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLivePrivateLineDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLivePrivateLineConfig(appName, streamName, livePrivateLineTestAccelerationArea, "no", livePrivateLineTestMaxBandwidth, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccLivePrivateLineTrackStateInstances(acceleratorCleanup),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "id", fmt.Sprintf("%s:%s:%s:play", livePrivateLineTestDomainName, appName, streamName)),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "domain_name", livePrivateLineTestDomainName),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "app_name", appName),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "stream_name", streamName),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "video_center", livePrivateLineTestVideoCenter),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "acceleration_type", "play"),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "acceleration_area", livePrivateLineTestAccelerationArea),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "reuse", "no"),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "max_bandwidth", livePrivateLineTestMaxBandwidth),
					resource.TestCheckResourceAttrSet(livePrivateLineTestDefaultResourceId, "instance_id"),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "binding_status", "yes"),
					resource.TestCheckResourceAttrSet(livePrivateLineTestDefaultResourceId, "status"),
					resource.TestCheckResourceAttrSet(livePrivateLineTestDefaultResourceId, "ip"),
					resource.TestCheckResourceAttrSet(livePrivateLineTestDefaultResourceId, "uid"),
					testAccLivePrivateLineCaptureInstance(&replacedInstanceId),
				),
			},
			{
				ResourceName:            livePrivateLineTestDefaultResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"reuse", "max_bandwidth"},
			},
			{
				// Only the official operation timeout values change. Framework must
				// select in-place Update, retain the line and converge on an empty plan.
				Config: testAccLivePrivateLineConfigWithTimeouts(appName, streamName, livePrivateLineTestAccelerationArea, "20m", "10m"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(livePrivateLineTestDefaultResourceId, plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccLivePrivateLineTrackStateInstances(acceleratorCleanup),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "id", fmt.Sprintf("%s:%s:%s:play", livePrivateLineTestDomainName, appName, streamName)),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "timeouts.create", "20m"),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "timeouts.delete", "10m"),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "binding_status", "yes"),
					resource.TestCheckResourceAttrSet(livePrivateLineTestDefaultResourceId, "instance_id"),
				),
			},
			{
				ResourceName:            livePrivateLineTestDefaultResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"reuse", "max_bandwidth", "timeouts"},
			},
			{
				Config:      testAccLivePrivateLineConfig(appName, streamName, livePrivateLineTestAccelerationArea, "no", "", ""),
				ExpectError: regexp.MustCompile("Missing max_bandwidth"),
			},
			{
				Config:      testAccLivePrivateLineConfig(appName, streamName, livePrivateLineTestAccelerationArea, "no", livePrivateLineTestMaxBandwidth, "ga-bp1x1njiu4bhue8uhbh0d"),
				ExpectError: regexp.MustCompile("Unexpected instance_id"),
			},
			{
				Config:      testAccLivePrivateLineConfig(appName, streamName, livePrivateLineTestAccelerationArea, "yes", "", ""),
				ExpectError: regexp.MustCompile("Missing instance_id"),
			},
			{
				Config:      testAccLivePrivateLineConfig(appName, streamName, livePrivateLineTestAccelerationArea, "yes", livePrivateLineTestMaxBandwidth, "ga-bp1x1njiu4bhue8uhbh0d"),
				ExpectError: regexp.MustCompile("Unexpected max_bandwidth"),
			},
			{
				// Changing acceleration_area is ForceNew: the line is destroyed
				// (unbound) and recreated with a new instance.
				Config: testAccLivePrivateLineConfig(appName, streamName, livePrivateLineTestReplacementArea, "no", livePrivateLineTestMaxBandwidth, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(livePrivateLineTestDefaultResourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccLivePrivateLineTrackStateInstances(acceleratorCleanup),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "acceleration_area", livePrivateLineTestReplacementArea),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "id", fmt.Sprintf("%s:%s:%s:play", livePrivateLineTestDomainName, appName, streamName)),
					resource.TestCheckResourceAttrSet(livePrivateLineTestDefaultResourceId, "instance_id"),
					testAccLivePrivateLineReleaseReplacedInstance(&replacedInstanceId),
					testAccLivePrivateLineIndependentIdentity(livePrivateLineTestDefaultResourceId, appName, streamName, "play"),
				),
			},
			{
				ResourceName:            livePrivateLineTestDefaultResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"reuse", "max_bandwidth"},
			},
			{
				// Removing reuse from a managed line must fail at plan time:
				// without the guard the plan would replace (unbind) the line
				// and only fail in the new create.
				Config:      testAccLivePrivateLineConfigWithoutReuse(appName, streamName, livePrivateLineTestReplacementArea, livePrivateLineTestMaxBandwidth),
				ExpectError: regexp.MustCompile("Missing reuse"),
			},
			{
				// The default line uses a different area, and "play" and
				// "other" share the acceleration type while "publish" shares
				// the app and stream with "play". The checks compare each
				// resource with an independent raw Describe lookup, so a
				// matcher that adopts another row cannot pass.
				Config: testAccLivePrivateLineTypeConfigWithOther(appName, streamName, pairApp, pairStream, otherApp, otherStream),
				Check: resource.ComposeTestCheckFunc(
					testAccLivePrivateLineTrackStateInstances(acceleratorCleanup),
					resource.TestCheckResourceAttr("alicloud_live_private_line.play", "id", fmt.Sprintf("%s:%s:%s:play", livePrivateLineTestDomainName, pairApp, pairStream)),
					resource.TestCheckResourceAttr("alicloud_live_private_line.play", "acceleration_type", "play"),
					resource.TestCheckResourceAttr("alicloud_live_private_line.play", "acceleration_area", livePrivateLineTestAccelerationArea),
					resource.TestCheckResourceAttrSet("alicloud_live_private_line.play", "instance_id"),
					resource.TestCheckResourceAttr("alicloud_live_private_line.publish", "id", fmt.Sprintf("%s:%s:%s:publish", livePrivateLineTestDomainName, pairApp, pairStream)),
					resource.TestCheckResourceAttr("alicloud_live_private_line.publish", "acceleration_type", "publish"),
					resource.TestCheckResourceAttr("alicloud_live_private_line.publish", "binding_status", "yes"),
					resource.TestCheckResourceAttrSet("alicloud_live_private_line.publish", "instance_id"),
					resource.TestCheckResourceAttr("alicloud_live_private_line.other", "id", fmt.Sprintf("%s:%s:%s:play", livePrivateLineTestDomainName, otherApp, otherStream)),
					resource.TestCheckResourceAttr("alicloud_live_private_line.other", "acceleration_area", livePrivateLineTestAccelerationArea),
					testAccLivePrivateLineDistinctInstances(),
					testAccLivePrivateLineCaptureAttribute("alicloud_live_private_line.play", "instance_id", &pairPlayInstance),
					testAccLivePrivateLineCaptureAttribute("alicloud_live_private_line.other", "instance_id", &otherInstance),
					testAccLivePrivateLineIndependentIdentity(livePrivateLineTestDefaultResourceId, appName, streamName, "play"),
					testAccLivePrivateLineIndependentIdentity("alicloud_live_private_line.play", pairApp, pairStream, "play"),
					testAccLivePrivateLineIndependentIdentity("alicloud_live_private_line.publish", pairApp, pairStream, "publish"),
					testAccLivePrivateLineIndependentIdentity("alicloud_live_private_line.other", otherApp, otherStream, "play"),
				),
			},
			{
				ResourceName:            livePrivateLineTestDefaultResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"reuse", "max_bandwidth"},
			},
			{
				ResourceName:            "alicloud_live_private_line.play",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"reuse", "max_bandwidth"},
			},
			{
				ResourceName:            "alicloud_live_private_line.publish",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"reuse", "max_bandwidth"},
			},
			{
				ResourceName:            "alicloud_live_private_line.other",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"reuse", "max_bandwidth"},
			},
			{
				// "other" is the same acceleration type as "play" but another
				// stream. Destroying it while "play" survives must converge on
				// the deleted target, not on the surviving same-type line, and
				// must leave the survivor's instance untouched.
				Config: testAccLivePrivateLineTypeConfig(appName, streamName, pairApp, pairStream),
				Check: resource.ComposeTestCheckFunc(
					testAccLivePrivateLineTrackStateInstances(acceleratorCleanup),
					testAccLivePrivateLineExpectAttribute("alicloud_live_private_line.play", "instance_id", &pairPlayInstance),
					testAccLivePrivateLineIndependentIdentity("alicloud_live_private_line.play", pairApp, pairStream, "play"),
					testAccLivePrivateLineIndependentIdentity("alicloud_live_private_line.publish", pairApp, pairStream, "publish"),
					testAccLivePrivateLineReleaseCapturedAccelerator(&otherInstance),
				),
			},
			{
				ResourceName:            livePrivateLineTestDefaultResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"reuse", "max_bandwidth"},
			},
			{
				ResourceName:            "alicloud_live_private_line.play",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"reuse", "max_bandwidth"},
			},
			{
				ResourceName:            "alicloud_live_private_line.publish",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"reuse", "max_bandwidth"},
			},
		},
	})
}

// testAccLivePrivateLineCaptureInstance records the acceleration instance of
// the current line so a replacement can release the instance it leaves behind.
func testAccLivePrivateLineCaptureInstance(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[livePrivateLineTestDefaultResourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("%s is missing from state", livePrivateLineTestDefaultResourceId)
		}
		instanceId := rs.Primary.Attributes["instance_id"]
		if instanceId == "" {
			return fmt.Errorf("%s has no instance_id", livePrivateLineTestDefaultResourceId)
		}
		*target = instanceId
		return nil
	}
}

// testAccLivePrivateLineReleaseReplacedInstance checks that the replacement
// produced a different instance and releases the previous one, which the
// service keeps after unbinding.
func testAccLivePrivateLineReleaseReplacedInstance(previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if *previous == "" {
			return fmt.Errorf("the instance of the pre-replacement line was not captured")
		}
		rs, ok := s.RootModule().Resources[livePrivateLineTestDefaultResourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("%s is missing from state after the replacement", livePrivateLineTestDefaultResourceId)
		}
		current := rs.Primary.Attributes["instance_id"]
		if current == "" {
			return fmt.Errorf("%s has no instance_id after the replacement", livePrivateLineTestDefaultResourceId)
		}
		if current == *previous {
			return fmt.Errorf("instance_id %s did not change after replacing the line", current)
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		return testAccDeleteLivePrivateLineAccelerator(client, *previous)
	}
}

func testAccLivePrivateLineDistinctInstances() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		names := []string{"alicloud_live_private_line.play", "alicloud_live_private_line.publish", "alicloud_live_private_line.other"}
		seen := map[string]string{}
		for _, name := range names {
			rs, ok := s.RootModule().Resources[name]
			if !ok || rs.Primary == nil {
				return fmt.Errorf("%s is missing from state", name)
			}
			instanceId := rs.Primary.Attributes["instance_id"]
			if instanceId == "" {
				return fmt.Errorf("%s has no instance_id", name)
			}
			if previous, exists := seen[instanceId]; exists {
				return fmt.Errorf("%s and %s unexpectedly share instance %s", previous, name, instanceId)
			}
			seen[instanceId] = name
		}
		return nil
	}
}

// testAccLivePrivateLineCaptureAttribute records a state attribute so a later
// step can prove an unrelated destroy did not change it.
func testAccLivePrivateLineCaptureAttribute(resourceName, attribute string, target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("%s is missing from state", resourceName)
		}
		value := rs.Primary.Attributes[attribute]
		if value == "" {
			return fmt.Errorf("%s has no %s", resourceName, attribute)
		}
		*target = value
		return nil
	}
}

func testAccLivePrivateLineExpectAttribute(resourceName, attribute string, want *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if *want == "" {
			return fmt.Errorf("%s of %s was not captured", attribute, resourceName)
		}
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("%s is missing from state", resourceName)
		}
		if got := rs.Primary.Attributes[attribute]; got != *want {
			return fmt.Errorf("%s of %s changed from %s to %s", attribute, resourceName, *want, got)
		}
		return nil
	}
}

// testAccLivePrivateLineReleaseCapturedAccelerator deletes an acceleration
// instance whose line was removed mid-test, because Destroy only unbinds it.
func testAccLivePrivateLineReleaseCapturedAccelerator(instanceId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if *instanceId == "" {
			return fmt.Errorf("the instance of the removed line was not captured")
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		if err := testAccDeleteLivePrivateLineAccelerator(client, *instanceId); err != nil {
			return fmt.Errorf("releasing removed line instance %s: %s", *instanceId, err)
		}
		return nil
	}
}

// testAccLivePrivateLineIndependentIdentity re-reads one binding with a raw
// Describe call and its own identity matching. It does not call the provider
// helper under test, so implementation and assertion cannot agree on the same
// wrong object, and it compares the instance ID the service reports with the
// one in state.
func testAccLivePrivateLineIndependentIdentity(resourceName, appName, streamName, accelerationType string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("%s is missing from state", resourceName)
		}
		instanceId := rs.Primary.Attributes["instance_id"]
		if instanceId == "" {
			return fmt.Errorf("%s has no instance_id", resourceName)
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		response, err := client.RpcPost("live", "2016-11-01", "DescribeLivePrivateLineAvailGA", map[string]interface{}{}, map[string]interface{}{
			"RegionId":     client.RegionId,
			"DomainName":   livePrivateLineTestDomainName,
			"AppName":      appName,
			"StreamName":   streamName,
			"IsGaInstance": "no",
		}, false)
		if err != nil {
			return fmt.Errorf("raw Describe for %s: %s", resourceName, err)
		}
		container, _ := response["LivePrivateLineAvailGAs"].(map[string]interface{})
		items, _ := container["LivePrivateLineAvailGA"].([]interface{})
		matched := 0
		for _, raw := range items {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if fmt.Sprint(item["DomainName"]) != livePrivateLineTestDomainName ||
				fmt.Sprint(item["AppName"]) != appName ||
				fmt.Sprint(item["StreamName"]) != streamName ||
				fmt.Sprint(item["AccelerationType"]) != accelerationType ||
				fmt.Sprint(item["BindingStatus"]) != "yes" {
				continue
			}
			matched++
			if got := fmt.Sprint(item["InstanceId"]); got != instanceId {
				return fmt.Errorf("raw Describe reports instance %s for %s, state has %s", got, resourceName, instanceId)
			}
		}
		if matched == 0 {
			return fmt.Errorf("raw Describe returned no bound item for %s (%s/%s/%s)", resourceName, appName, streamName, accelerationType)
		}
		if matched > 1 {
			return fmt.Errorf("raw Describe returned %d items for %s", matched, resourceName)
		}
		return nil
	}
}

// TestAccAliCloudLivePrivateLine_complete0 covers reuse=yes. The Describe API
// only lists an acceleration instance as reusable while it is not bound to a
// line, so the test creates the instance through a reuse=no line, removes that
// line (which keeps the instance), and then binds a second stream to the
// instance through reuse=yes. The instance ID crosses the steps through a
// Terraform variable supplied by the first step's check.
func TestAccAliCloudLivePrivateLine_complete0(t *testing.T) {
	acceleratorCleanup := testAccLivePrivateLineRegisterAcceleratorCleanup(t)
	appName := fmt.Sprintf("tf-testacc%d", tfacctest.RandIntRange(1, 999999))
	streamName := fmt.Sprintf("tf-testacc%d", tfacctest.RandIntRange(1, 999999))
	reuseStreamName := fmt.Sprintf("tf-testacc%d", tfacctest.RandIntRange(1, 999999))
	os.Unsetenv("TF_VAR_" + livePrivateLineReuseInstanceVar)
	defer os.Unsetenv("TF_VAR_" + livePrivateLineReuseInstanceVar)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLivePrivateLineDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLivePrivateLineSourceConfig(appName, streamName),
				Check: resource.ComposeTestCheckFunc(
					testAccLivePrivateLineTrackStateInstances(acceleratorCleanup),
					resource.TestCheckResourceAttr("alicloud_live_private_line.source", "reuse", "no"),
					resource.TestCheckResourceAttrSet("alicloud_live_private_line.source", "instance_id"),
					testAccLivePrivateLineCaptureReuseInstance(),
				),
			},
			{
				ResourceName:            "alicloud_live_private_line.source",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"reuse", "max_bandwidth"},
			},
			{
				// Removing the source line unbinds the instance, which the
				// service then lists as reusable.
				Config: "# the source line is removed so its acceleration instance becomes reusable",
				Check:  testAccLivePrivateLineWaitReusable(),
			},
			{
				Config: testAccLivePrivateLineReuseConfig(appName, reuseStreamName),
				Check: resource.ComposeTestCheckFunc(
					testAccLivePrivateLineTrackStateInstances(acceleratorCleanup),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "reuse", "yes"),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "acceleration_type", "play"),
					resource.TestCheckNoResourceAttr(livePrivateLineTestDefaultResourceId, "max_bandwidth"),
					resource.TestCheckResourceAttrSet(livePrivateLineTestDefaultResourceId, "instance_id"),
					resource.TestCheckResourceAttr(livePrivateLineTestDefaultResourceId, "binding_status", "yes"),
					resource.TestCheckResourceAttrSet(livePrivateLineTestDefaultResourceId, "status"),
				),
			},
			{
				ResourceName:            livePrivateLineTestDefaultResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"reuse"},
			},
		},
	})
}

const livePrivateLineReuseInstanceVar = "live_private_line_reuse_instance_id"

// testAccLivePrivateLineCaptureReuseInstance exports the instance created by
// the source line so the reuse step can configure instance_id.
func testAccLivePrivateLineCaptureReuseInstance() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_live_private_line.source"]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("alicloud_live_private_line.source is missing from state")
		}
		instanceId := rs.Primary.Attributes["instance_id"]
		if instanceId == "" {
			return fmt.Errorf("alicloud_live_private_line.source has no instance_id")
		}
		return os.Setenv("TF_VAR_"+livePrivateLineReuseInstanceVar, instanceId)
	}
}

// testAccLivePrivateLineWaitReusable waits until the unbound instance is
// listed by DescribeLivePrivateLineAvailGA(IsGaInstance=yes), so the reuse
// create does not race the unbind.
func testAccLivePrivateLineWaitReusable() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		instanceId := os.Getenv("TF_VAR_" + livePrivateLineReuseInstanceVar)
		if instanceId == "" {
			return fmt.Errorf("instance_id for the reuse step was not captured")
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		deadline := time.Now().Add(12 * time.Minute)
		for {
			response, err := client.RpcPost("live", "2016-11-01", "DescribeLivePrivateLineAvailGA", map[string]interface{}{}, map[string]interface{}{
				"RegionId":     client.RegionId,
				"DomainName":   livePrivateLineTestDomainName,
				"IsGaInstance": "yes",
			}, false)
			if err == nil {
				if raw, pathErr := jsonpath.Get("$.LivePrivateLineAvailGAs.LivePrivateLineAvailGA", response); pathErr == nil {
					if items, ok := raw.([]interface{}); ok {
						for _, item := range items {
							object, ok := item.(map[string]interface{})
							if !ok {
								continue
							}
							if fmt.Sprint(object["InstanceId"]) == instanceId &&
								fmt.Sprint(object["BindingStatus"]) == "no" &&
								fmt.Sprint(object["Status"]) == live.LivePrivateLineActive {
								return nil
							}
						}
					}
				}
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("acceleration instance %s did not become %s and reusable within 12m", instanceId, live.LivePrivateLineActive)
			}
			time.Sleep(10 * time.Second)
		}
	}
}

func testAccLivePrivateLineConfig(appName, streamName, accelerationArea, reuse, maxBandwidth, instanceId string) string {
	conditional := ""
	if maxBandwidth != "" {
		conditional += fmt.Sprintf("\n  max_bandwidth     = %q", maxBandwidth)
	}
	if instanceId != "" {
		conditional += fmt.Sprintf("\n  instance_id       = %q", instanceId)
	}
	return fmt.Sprintf(`
resource "alicloud_live_private_line" "default" {
  domain_name       = %q
  app_name          = %q
  stream_name       = %q
  video_center      = %q
  acceleration_type = "play"
  acceleration_area = %q
  reuse             = %q%s
}
`, livePrivateLineTestDomainName, appName, streamName, livePrivateLineTestVideoCenter, accelerationArea, reuse, conditional)
}

func testAccLivePrivateLineConfigWithTimeouts(appName, streamName, accelerationArea, createTimeout, deleteTimeout string) string {
	config := testAccLivePrivateLineConfig(appName, streamName, accelerationArea, "no", livePrivateLineTestMaxBandwidth, "")
	return fmt.Sprintf("%s\n\n  timeouts {\n    create = %q\n    delete = %q\n  }\n}\n", strings.TrimSuffix(config, "}\n"), createTimeout, deleteTimeout)
}

func testAccLivePrivateLineConfigWithoutReuse(appName, streamName, accelerationArea, maxBandwidth string) string {
	return fmt.Sprintf(`
resource "alicloud_live_private_line" "default" {
  domain_name       = %q
  app_name          = %q
  stream_name       = %q
  video_center      = %q
  acceleration_type = "play"
  acceleration_area = %q
  max_bandwidth     = %q
}
`, livePrivateLineTestDomainName, appName, streamName, livePrivateLineTestVideoCenter, accelerationArea, maxBandwidth)
}

func testAccLivePrivateLineTypeConfig(appName, streamName, pairApp, pairStream string) string {
	return fmt.Sprintf(`
resource "alicloud_live_private_line" "default" {
  domain_name       = %q
  app_name          = %q
  stream_name       = %q
  video_center      = %q
  acceleration_type = "play"
  acceleration_area = %q
  reuse             = "no"
  max_bandwidth     = %q
}

resource "alicloud_live_private_line" "play" {
  domain_name       = %q
  app_name          = %q
  stream_name       = %q
  video_center      = %q
  acceleration_type = "play"
  acceleration_area = %q
  reuse             = "no"
  max_bandwidth     = %q
}

resource "alicloud_live_private_line" "publish" {
  domain_name       = %q
  app_name          = %q
  stream_name       = %q
  video_center      = %q
  acceleration_type = "publish"
  acceleration_area = %q
  reuse             = "no"
  max_bandwidth     = %q
}
`, livePrivateLineTestDomainName, appName, streamName, livePrivateLineTestVideoCenter, livePrivateLineTestReplacementArea, livePrivateLineTestMaxBandwidth,
		livePrivateLineTestDomainName, pairApp, pairStream, livePrivateLineTestVideoCenter, livePrivateLineTestAccelerationArea, livePrivateLineTestMaxBandwidth,
		livePrivateLineTestDomainName, pairApp, pairStream, livePrivateLineTestVideoCenter, livePrivateLineTestAccelerationArea, livePrivateLineTestMaxBandwidth)
}

func testAccLivePrivateLineTypeConfigWithOther(appName, streamName, pairApp, pairStream, otherApp, otherStream string) string {
	return testAccLivePrivateLineTypeConfig(appName, streamName, pairApp, pairStream) + fmt.Sprintf(`
resource "alicloud_live_private_line" "other" {
  domain_name       = %q
  app_name          = %q
  stream_name       = %q
  video_center      = %q
  acceleration_type = "play"
  acceleration_area = %q
  reuse             = "no"
  max_bandwidth     = %q
}
`, livePrivateLineTestDomainName, otherApp, otherStream, livePrivateLineTestVideoCenter, livePrivateLineTestAccelerationArea, livePrivateLineTestMaxBandwidth)
}

func testAccLivePrivateLineSourceConfig(appName, streamName string) string {
	return fmt.Sprintf(`
resource "alicloud_live_private_line" "source" {
  domain_name       = %q
  app_name          = %q
  stream_name       = %q
  video_center      = %q
  acceleration_type = "play"
  acceleration_area = %q
  reuse             = "no"
  max_bandwidth     = %q
}
`, livePrivateLineTestDomainName, appName, streamName, livePrivateLineTestVideoCenter, livePrivateLineTestAccelerationArea, livePrivateLineTestMaxBandwidth)
}

func testAccLivePrivateLineReuseConfig(appName, reuseStreamName string) string {
	return fmt.Sprintf(`
variable "%s" {
  type = string
}

resource "alicloud_live_private_line" "default" {
  domain_name       = %q
  app_name          = %q
  stream_name       = %q
  video_center      = %q
  acceleration_type = "play"
  acceleration_area = %q
  reuse             = "yes"
  instance_id       = var.%s
}
`, livePrivateLineReuseInstanceVar, livePrivateLineTestDomainName, appName, reuseStreamName, livePrivateLineTestVideoCenter, livePrivateLineTestAccelerationArea, livePrivateLineReuseInstanceVar)
}

// testAccCheckLivePrivateLineDestroy verifies that every binding is gone and
// releases the acceleration instances the lines created. DeleteLivePrivateLine
// only unbinds the instance, so the instance would otherwise stay in the
// account after the test.
func testAccCheckLivePrivateLineDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	service := live.NewService(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_live_private_line" {
			continue
		}
		id := rs.Primary.ID
		if id == "" {
			continue
		}
		if _, err := service.DescribeLivePrivateLineWithFilters(context.Background(), id, rs.Primary.Attributes["acceleration_area"], rs.Primary.Attributes["video_center"]); err == nil {
			return fmt.Errorf("alicloud_live_private_line %s still exists after destroy", id)
		} else if !errs.IsProviderNotFound(err) {
			return fmt.Errorf("checking alicloud_live_private_line %s after destroy: %s", id, err)
		}
		instanceId := rs.Primary.Attributes["instance_id"]
		if instanceId == "" {
			continue
		}
		if err := testAccDeleteLivePrivateLineAccelerator(client, instanceId); err != nil {
			return fmt.Errorf("deleting GA accelerator %s created by alicloud_live_private_line %s: %s", instanceId, id, err)
		}
	}
	return nil
}

func testAccDescribeLivePrivateLineAccelerator(client *tfclient.AliyunClient, acceleratorId string) error {
	request := map[string]interface{}{
		"RegionId":      client.RegionId,
		"AcceleratorId": acceleratorId,
	}
	_, err := helper.RetryWithPolicy(context.Background(), 5*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("Ga", "2019-11-20", "DescribeAccelerator", nil, request, false)
	})
	return err
}

func testAccLivePrivateLineAcceleratorNotFound(err error) bool {
	const code = "NotExist.Accelerator"
	for err != nil {
		switch e := err.(type) {
		case *errs.ComplexError:
			err = e.Cause
		case *tea.SDKError:
			return tea.StringValue(e.Code) == code
		default:
			coded, ok := err.(interface{ ErrorCode() string })
			return ok && coded.ErrorCode() == code
		}
	}
	return false
}

func testAccDeleteLivePrivateLineAccelerator(client *tfclient.AliyunClient, acceleratorId string) error {
	if err := testAccDescribeLivePrivateLineAccelerator(client, acceleratorId); err != nil {
		if testAccLivePrivateLineAcceleratorNotFound(err) {
			return nil
		}
		return err
	}
	request := map[string]interface{}{
		"RegionId":      client.RegionId,
		"AcceleratorId": acceleratorId,
	}
	_, err := helper.RetryWithPolicy(context.Background(), 5*time.Minute, helper.DefaultWritePolicy().WithExtraCodes("StateError.Accelerator"), func() (map[string]interface{}, error) {
		return client.RpcPost("Ga", "2019-11-20", "DeleteAccelerator", nil, request, false)
	})
	if err != nil && !testAccLivePrivateLineAcceleratorNotFound(err) {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, acceleratorId, "DeleteAccelerator", errs.AlibabaCloudSdkGoERROR)
	}
	deadline := time.Now().Add(5 * time.Minute)
	for {
		if err := testAccDescribeLivePrivateLineAccelerator(client, acceleratorId); err != nil {
			if testAccLivePrivateLineAcceleratorNotFound(err) {
				return nil
			}
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout after 5m waiting for GA accelerator %s to be deleted", acceleratorId)
		}
		time.Sleep(5 * time.Second)
	}
}
