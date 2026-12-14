package cms_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sls "github.com/aliyun/aliyun-log-go-sdk"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cms"
	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/terraform-exec/tfexec"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	sdkplugin "github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudCmsSubscription_basic(t *testing.T) {
	resourceId := "alicloud_cms_subscription.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc-cmssubscription-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSubscriptionDependenciesDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccSubscriptionConfigMinimal(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "subscription_name", name),
					resource.TestCheckResourceAttr(resourceId, "workspace", strings.ToLower(name)),
					resource.TestCheckResourceAttr(resourceId, "enable", "true"),
					resource.TestCheckResourceAttr(resourceId, "region_id", "cn-hangzhou"),
					resource.TestCheckResourceAttrSet(resourceId, "user_id"),
					resource.TestCheckResourceAttrSet(resourceId, "subscription_type"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
					resource.TestCheckNoResourceAttr(resourceId, "description"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.#", "0"),
					testAccSubscriptionCheckRawDefaultEnable(t, resourceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// A declared but empty optional block is rejected during plan,
				// before any request is built. It is placed before a valid
				// configuration so the post-test destroy still has one.
				Config:      testAccSubscriptionConfigEmptyBlock(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("Empty pushing_setting block"),
			},
			{
				Config: testAccSubscriptionConfigFiltered(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", "created by terraform"),
					resource.TestCheckResourceAttr(resourceId, "enable", "false"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.relation", "AND"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.field", "labels.alertname"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.op", "EQ"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.value", "HighCPUUsage"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// relation is a writable enum: only it changes here, so an AND to OR
				// update proves the field is sent and echoed rather than defaulted.
				Config: testAccSubscriptionConfigFilteredOr(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", "created by terraform"),
					resource.TestCheckResourceAttr(resourceId, "enable", "false"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.relation", "OR"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.field", "labels.alertname"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.value", "HighCPUUsage"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// Same condition count with different content: a count-only waiter
				// would accept the stale response here.
				Config: testAccSubscriptionConfigFilteredUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", "updated by terraform"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.value", "CriticalCPUUsage"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// Two distinguishable conditions referenced by position: the swap
				// changes the expression semantics, so a set-based waiter would
				// accept the pre-update order.
				Config: testAccSubscriptionConfigTwoConditions(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.expression", "1 and 2"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.field", "labels.alertname"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.value", "HighCPUUsage"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.1.field", "labels.severity"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.1.value", "P1,P2"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				Config: testAccSubscriptionConfigTwoConditionsSwapped(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.expression", "1 and 2"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.field", "labels.severity"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.value", "P1,P2"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.1.field", "labels.alertname"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.1.value", "HighCPUUsage"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// Removing every optional value must clear it remotely, and the
				// explicit false must survive the round trip.
				Config: testAccSubscriptionConfigCleared(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable", "true"),
					resource.TestCheckResourceAttr(resourceId, "subscribe_legacy_event", "false"),
					resource.TestCheckNoResourceAttr(resourceId, "description"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.#", "0"),
				),
			},
			{
				// The cleared state must survive import as well.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudCmsSubscription_deleteFailure(t *testing.T) {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skipf("%s must be set before the independent Terraform context creates cloud resources", resource.EnvTfAcc)
	}
	acctest.PreCheck(t)

	resourceId := "alicloud_cms_subscription.default"
	name := fmt.Sprintf("tf-testacc-cmssub-del-%d", tfacctest.RandIntRange(10000, 99999))
	workspace := strings.ToLower(name)
	project := workspace
	workDir := t.TempDir()
	config := `terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}
` + testAccSubscriptionConfigMinimal(name)
	if err := os.WriteFile(filepath.Join(workDir, "main.tf"), []byte(config), 0600); err != nil {
		t.Fatalf("write the isolated configuration: %v", err)
	}

	terraformBinary := os.Getenv("TF_ACC_TERRAFORM_PATH")
	if terraformBinary == "" {
		var err error
		terraformBinary, err = exec.LookPath("terraform")
		if err != nil {
			t.Fatalf("locate Terraform for the independent state negative case: %v", err)
		}
	}
	tf, err := tfexec.NewTerraform(workDir, terraformBinary)
	if err != nil {
		t.Fatalf("initialize the Terraform executor: %v", err)
	}
	if err := tf.SetWaitDelay(time.Millisecond); err != nil {
		t.Fatalf("bound Terraform process shutdown after cancellation: %v", err)
	}

	providerServer, err := acctest.ProtoV5ProviderFactories()["alicloud"]()
	if err != nil {
		t.Fatalf("create the provider server: %v", err)
	}
	serverCtx, stopServer := context.WithCancel(context.Background())
	serveConfig, closeCh, err := sdkplugin.DebugServe(serverCtx, &sdkplugin.ServeOpts{
		GRPCProviderFunc: func() tfprotov5.ProviderServer { return providerServer },
		Logger: hclog.New(&hclog.LoggerOptions{
			Name:   "cms-subscription-delete-failure",
			Level:  hclog.Trace,
			Output: io.Discard,
		}),
		NoLogOutputOverride: true,
		UseTFLogSink:        t,
		ProviderAddr:        "registry.terraform.io/aliyun/alicloud",
	})
	if err != nil {
		stopServer()
		t.Fatalf("serve the provider for the independent state negative case: %v", err)
	}
	t.Cleanup(func() {
		stopServer()
		<-closeCh
	})
	reattach := tfexec.ReattachInfo{
		"registry.terraform.io/aliyun/alicloud": {
			Protocol:        serveConfig.Protocol,
			ProtocolVersion: serveConfig.ProtocolVersion,
			Pid:             serveConfig.Pid,
			Test:            serveConfig.Test,
			Addr: tfexec.ReattachConfigAddr{
				Network: serveConfig.Addr.Network,
				String:  serveConfig.Addr.String,
			},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	if err := tf.Init(ctx, tfexec.Reattach(reattach), tfexec.Upgrade(true)); err != nil {
		t.Fatalf("initialize the isolated Terraform working directory: %v", err)
	}

	originalStatePath := filepath.Join(workDir, "terraform.tfstate")
	var client *connectivity.AliyunClient
	object := subscriptionObject{workspace: workspace}
	applySucceeded := false
	cleanupAttempted := false
	cleanup := func() {
		if cleanupAttempted {
			return
		}
		cleanupAttempted = true
		if !applySucceeded {
			raw, err := os.ReadFile(originalStatePath)
			if err != nil {
				t.Errorf("setup failed before a readable state was produced; no further writes were issued and residual objects are UNKNOWN: %v", err)
				return
			}
			t.Errorf("setup failed; no further writes were issued. The original state retained for residual analysis is: %s", raw)
			return
		}

		if object.id == "" {
			_, attributes, err := testAccSubscriptionReadState(originalStatePath, resourceId)
			if err == nil {
				object.id, _ = attributes["id"].(string)
				object.workspace = workspace
			}
		}
		deadline := time.Now().Add(5 * time.Minute)
		cleanupCtx, stopCleanup := context.WithDeadline(context.Background(), deadline)
		defer stopCleanup()
		if err := tf.Destroy(cleanupCtx, tfexec.Reattach(reattach), tfexec.Refresh(false)); err != nil {
			t.Errorf("restore and destroy the original valid state returned an error; all three objects will still be checked read-only: %v", err)
		}
		if client == nil {
			t.Errorf("Subscription, Workspace and SLS Project ABSENT checks are UNKNOWN because the shared cloud client is unavailable")
			return
		}
		if err := testAccSubscriptionWaitCleanup(cleanupCtx, t, client, object, project); err != nil {
			t.Errorf("verify subscription, Workspace and SLS Project cleanup: %v", err)
		}
	}
	t.Cleanup(cleanup)

	if err := tf.Apply(ctx, tfexec.Reattach(reattach)); err != nil {
		t.Fatalf("create the minimal subscription fixture; subsequent writes are stopped because the apply outcome may be unknown: %v", err)
	}
	applySucceeded = true
	originalState, attributes, err := testAccSubscriptionReadState(originalStatePath, resourceId)
	if err != nil {
		t.Fatalf("read the original state: %v", err)
	}
	stateId, _ := attributes["id"].(string)
	subscriptionId := testAccSubscriptionSplitId(stateId)
	if subscriptionId == "" || stateId == "" || attributes["workspace"] != workspace {
		t.Fatalf("unexpected created identity: id=%q workspace=%v", stateId, attributes["workspace"])
	}
	configuredClient, ok := acctest.Provider.Meta().(*connectivity.AliyunClient)
	if ok {
		client = configuredClient
	}
	if client == nil {
		t.Fatal("the configured Aliyun client is unavailable for independent cloud read-back")
	}
	object = subscriptionObject{id: subscriptionId, workspace: workspace}

	negativeDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(negativeDir, "main.tf"), []byte(config), 0600); err != nil {
		t.Fatalf("write the independent negative working directory configuration: %v", err)
	}
	attributes["workspace"] = "invalid/workspace"
	negativeStatePath := filepath.Join(negativeDir, "terraform.tfstate")
	negativeState, err := json.MarshalIndent(originalState, "", "  ")
	if err != nil {
		t.Fatalf("encode the independent negative state: %v", err)
	}
	if err := os.WriteFile(negativeStatePath, negativeState, 0600); err != nil {
		t.Fatalf("write the independent negative state: %v", err)
	}
	negativeTf, err := tfexec.NewTerraform(negativeDir, terraformBinary)
	if err != nil {
		t.Fatalf("initialize the negative Terraform executor: %v", err)
	}
	if err := negativeTf.SetWaitDelay(time.Millisecond); err != nil {
		t.Fatalf("bound negative Terraform process shutdown after cancellation: %v", err)
	}
	if err := negativeTf.Init(ctx, tfexec.Reattach(reattach), tfexec.Upgrade(true)); err != nil {
		t.Fatalf("initialize the independent negative working directory: %v", err)
	}

	destroyErr := negativeTf.Destroy(ctx,
		tfexec.Reattach(reattach),
		tfexec.Refresh(false),
		tfexec.Target(resourceId),
	)
	if destroyErr == nil {
		t.Fatal("the invalid-workspace targeted destroy unexpectedly succeeded")
	}
	diagnostic := destroyErr.Error()
	start := strings.Index(diagnostic, "DeleteSubscription")
	if start < 0 {
		t.Fatalf("the targeted destroy did not return a DeleteSubscription Provider diagnostic: %v", destroyErr)
	}
	providerDiagnostic := diagnostic[start:]
	if end := strings.Index(providerDiagnostic, "\nError:"); end >= 0 {
		providerDiagnostic = providerDiagnostic[:end]
	}
	t.Logf("targeted DeleteSubscription Provider diagnostic: %s", providerDiagnostic)
	// The verified service behavior (real-cloud probes and the ACC runs that
	// reproduced it): DeleteSubscription answers 500 InternalUnknownError
	// instead of the documented 400 InvalidParameterValue when the workspace
	// value is malformed, so the provider retries the idempotent delete until
	// the operation deadline and the diagnostic reports the deadline together
	// with the last server answer. A definite 400 rejection stays acceptable in
	// case the product aligns with its documented contract; either outcome
	// proves the destroy did not silently succeed and surfaced a diagnosable
	// Provider error.
	statusPattern := regexp.MustCompile(`(?i)["']?(status[ _]?code|http[ _]?status)["'\s:=]+400\b`)
	codePattern := regexp.MustCompile(`(?i)(?:^|[\s,{])["']?code["'\s:=]+InvalidParameterValue\b`)
	deadlinePattern := regexp.MustCompile(`context deadline exceeded`)
	rejected := statusPattern.MatchString(providerDiagnostic) && codePattern.MatchString(providerDiagnostic)
	exhausted := deadlinePattern.MatchString(providerDiagnostic)
	if !rejected && !exhausted {
		t.Fatalf("the negative path must report either the documented 400 InvalidParameterValue rejection or the bounded retry-window failure: %s", providerDiagnostic)
	}
	requestPattern := regexp.MustCompile(`(?i)["']?request[ _]?id["'\s:=]+([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})\b`)
	requestMatch := requestPattern.FindStringSubmatch(providerDiagnostic)
	requestId := ""
	if len(requestMatch) == 2 {
		requestId = requestMatch[1]
	}
	// A definite 400 rejection always carries a labeled RequestId; the
	// retry-window branch carries one whenever the last attempt was a server
	// answer, which the log records for diagnosis without making the assert
	// fragile against a transport-level last attempt.
	if rejected && requestId == "" {
		t.Fatalf("the DeleteSubscription diagnostic did not expose a labeled RequestId: %s", providerDiagnostic)
	}
	if requestId != "" {
		t.Logf("DeleteSubscription RequestId=%s", requestId)
	}

	_, retained, err := testAccSubscriptionReadState(negativeStatePath, resourceId)
	if err != nil {
		t.Fatalf("read the independent state after the rejected destroy: %v", err)
	}
	if retained["id"] != stateId || retained["workspace"] != "invalid/workspace" {
		t.Fatalf("the rejected destroy did not retain the real ID in the independent state: id=%v workspace=%v", retained["id"], retained["workspace"])
	}
	t.Logf("independent state retains subscriptionId=%s with workspace=invalid/workspace", subscriptionId)

	readCtx, stopRead := context.WithTimeout(ctx, 2*time.Minute)
	response, err := testAccSubscriptionRawGet(readCtx, client, subscriptionId, workspace)
	stopRead()
	if err != nil {
		t.Fatalf("read the surviving subscription with its correct workspace: %v", err)
	}
	raw, _ := json.Marshal(response)
	t.Logf("correct-workspace GetSubscription proves the object survives: %s", raw)
	subscription, _ := response["subscription"].(map[string]interface{})
	if subscription["subscriptionId"] != subscriptionId {
		t.Fatalf("correct-workspace GetSubscription returned identity %v, want %s", subscription["subscriptionId"], subscriptionId)
	}

	cleanup()
}

func testAccSubscriptionCheckRawDefaultEnable(t *testing.T, resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		workspace := rs.Primary.Attributes["workspace"]
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		subscriptionId := testAccSubscriptionSplitId(rs.Primary.ID)
		response, err := testAccSubscriptionRawGet(ctx, client, subscriptionId, workspace)
		if err != nil {
			return fmt.Errorf("read the raw default-enable GetSubscription response: %w", err)
		}
		raw, _ := json.Marshal(response)
		t.Logf("CreateSubscription omitted enable in the minimal configuration; raw GetSubscription response: %s", raw)
		subscription, ok := response["subscription"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("GetSubscription response has no subscription object: %s", raw)
		}
		if subscription["subscriptionId"] != subscriptionId {
			return fmt.Errorf("GetSubscription subscriptionId=%v, want the created ID %s", subscription["subscriptionId"], subscriptionId)
		}
		enable, ok := subscription["enable"].(bool)
		if !ok || !enable {
			return fmt.Errorf("raw GetSubscription enable=%v (%T), want JSON boolean true", subscription["enable"], subscription["enable"])
		}
		return nil
	}
}

func testAccSubscriptionRawGet(ctx context.Context, client *connectivity.AliyunClient, subscriptionId, workspace string) (map[string]interface{}, error) {
	query := map[string]*string{"workspace": helper.StringPointer(workspace)}
	return client.RoaWithContext(ctx, "GET", "Cms", "2024-03-30", "/subscriptions/"+strings.ReplaceAll(url.PathEscape(subscriptionId), ":", "%3A"), query, nil, nil)
}

func testAccSubscriptionReadState(path, resourceId string) (map[string]interface{}, map[string]interface{}, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var state map[string]interface{}
	if err := json.Unmarshal(raw, &state); err != nil {
		return nil, nil, err
	}
	resources, _ := state["resources"].([]interface{})
	for _, rawResource := range resources {
		resourceMap, _ := rawResource.(map[string]interface{})
		address := fmt.Sprintf("%v.%v", resourceMap["type"], resourceMap["name"])
		if resourceMap["mode"] != "managed" || address != resourceId {
			continue
		}
		instances, _ := resourceMap["instances"].([]interface{})
		if len(instances) != 1 {
			return nil, nil, fmt.Errorf("%s has %d instances, want one", resourceId, len(instances))
		}
		instance, _ := instances[0].(map[string]interface{})
		attributes, _ := instance["attributes"].(map[string]interface{})
		if attributes == nil {
			return nil, nil, fmt.Errorf("%s has no attributes", resourceId)
		}
		return state, attributes, nil
	}
	return nil, nil, fmt.Errorf("%s not found in state %s", resourceId, path)
}

func testAccSubscriptionWaitCleanup(ctx context.Context, t *testing.T, client *connectivity.AliyunClient, object subscriptionObject, project string) error {
	checks := []struct {
		name string
		call func(context.Context) (bool, error)
	}{
		{
			name: "Subscription " + object.id,
			call: func(ctx context.Context) (bool, error) {
				if object.id == "" {
					return false, errors.New("the subscription ID is unavailable in the original state")
				}
				readCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
				defer cancel()
				_, err := cms.NewSubscriptionService(client).DescribeSubscription(readCtx, object.id, object.workspace)
				return subscriptionDestroyed(err)
			},
		},
		{
			name: "Workspace " + object.workspace,
			call: func(ctx context.Context) (bool, error) {
				_, err := client.RoaWithContext(ctx, "GET", "Cms", "2024-03-30", "/workspace/"+object.workspace, nil, nil, nil)
				if workspaceAbsentAfterDelete(err) {
					return true, nil
				}
				return dependencyDestroyed(err, "WorkspaceNotExist")
			},
		},
		{
			name: "SLS Project " + project,
			call: func(ctx context.Context) (bool, error) {
				return testAccSubscriptionProjectAbsent(ctx, client, project)
			},
		},
	}
	failures := make([]string, 0)
	for _, check := range checks {
		// lastUnknown records the newest unconverged 404 answer for the deadline
		// report; a converged absence or a definitive rejection supersedes it.
		lastUnknown := ""
		for {
			if err := ctx.Err(); err != nil {
				failures = append(failures, fmt.Sprintf("%s was not confirmed ABSENT before the cleanup deadline: %v", check.name, err))
				break
			}
			gone, err := check.call(ctx)
			if err != nil {
				var unknown *dependencyAbsenceUnknownError
				if errors.As(err, &unknown) && ctx.Err() == nil {
					// A 404 whose code is neither the documented absence code nor
					// the post-delete spelling accepted by
					// workspaceAbsentAfterDelete is not proof of presence, so keep
					// polling until the deadline instead of failing immediately.
					lastUnknown = unknown.Error()
					t.Logf("cleanup %s absence is not confirmed yet: %v", check.name, unknown)
				} else {
					failures = append(failures, fmt.Sprintf("%s cleanup is UNKNOWN: %v", check.name, err))
					break
				}
			} else {
				lastUnknown = ""
				if gone {
					t.Logf("cleanup %s ABSENT", check.name)
					break
				}
				t.Logf("cleanup %s is still PRESENT", check.name)
			}
			timer := time.NewTimer(5 * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
			case <-timer.C:
			}
			if ctx.Err() != nil {
				if lastUnknown != "" {
					failures = append(failures, fmt.Sprintf("%s was not confirmed ABSENT before the cleanup deadline; the lookup kept answering an undocumented 404 code: %s", check.name, lastUnknown))
				} else {
					failures = append(failures, fmt.Sprintf("%s was still PRESENT when the cleanup deadline expired: %v", check.name, ctx.Err()))
				}
				break
			}
		}
	}
	if len(failures) > 0 {
		return errors.New(strings.Join(failures, "; "))
	}
	return nil
}

func testAccSubscriptionProjectAbsent(ctx context.Context, client *connectivity.AliyunClient, project string) (bool, error) {
	_, err := client.WithLogClient(func(logClient *sls.Client) (interface{}, error) {
		remaining := time.Duration(0)
		if deadline, ok := ctx.Deadline(); ok {
			remaining = time.Until(deadline)
		}
		if remaining <= 0 {
			remaining = time.Nanosecond
		}
		logClient.RequestTimeOut = remaining
		logClient.RetryTimeOut = remaining
		logClient.SetHTTPClient(&http.Client{Transport: subscriptionContextTransport{ctx: ctx, base: http.DefaultTransport}})
		return logClient.GetProject(project)
	})
	if err == nil {
		return false, nil
	}
	var slsErr *sls.Error
	if errors.As(err, &slsErr) && slsErr.HTTPCode == http.StatusNotFound && slsErr.Code == "ProjectNotExist" {
		return true, nil
	}
	return false, err
}

type subscriptionContextTransport struct {
	ctx  context.Context
	base http.RoundTripper
}

func (t subscriptionContextTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.ctx.Err(); err != nil {
		return nil, err
	}
	return t.base.RoundTrip(req.WithContext(t.ctx))
}

func TestAccAliCloudCmsSubscription_timeouts(t *testing.T) {
	resourceId := "alicloud_cms_subscription.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc-cmssubscription-timeouts-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSubscriptionDependenciesDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccSubscriptionConfigTimeouts(name, "created with operation timeouts"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", "created with operation timeouts"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "6m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.read", "7m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.update", "8m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.delete", "9m"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateIdFunc:       testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccSubscriptionConfigTimeouts(name, "updated with operation timeouts"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", "updated with operation timeouts"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "6m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.read", "7m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.update", "8m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.delete", "9m"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateIdFunc:       testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

func testAccSubscriptionConfigTimeouts(name, description string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
  description       = %q

  timeouts {
    create = "6m"
    read   = "7m"
    update = "8m"
    delete = "9m"
  }
}
`, testAccSubscriptionDependence(name), description)
}

func TestAccAliCloudCmsSubscription_complete(t *testing.T) {
	resourceId := "alicloud_cms_subscription.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc-cmssubscription-full-%d", rand)
	var boundId string
	// Every subscription this test creates is recorded, including the one each
	// replacement removes, so the destroy check covers the objects the final
	// state no longer references.
	var objects []subscriptionObject
	var dependencies []subscriptionDependency

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(s *terraform.State) error {
			return testAccCheckSubscriptionAllDestroy(s, objects, dependencies)
		},
		Steps: []resource.TestStep{
			{
				Config: testAccSubscriptionConfigComplete(name),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					testAccSubscriptionRecordDependency("alicloud_cms_workspace.default", &dependencies),
					testAccSubscriptionRecordDependency("alicloud_log_project.default", &dependencies),
					testAccSubscriptionCaptureId(resourceId, &boundId),
					testAccSubscriptionCheckPolicyReceiver(t, "alicloud_cms_event_notify_policy.default", "alicloud_cms_alert_webhook.default"),
					resource.TestCheckResourceAttr(resourceId, "description", "complete subscription"),
					resource.TestCheckResourceAttr(resourceId, "enable", "true"),
					resource.TestCheckResourceAttr(resourceId, "subscribe_legacy_event", "true"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.expression", "1 and 2"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.field", "labels.alertname"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.op", "EQ"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.0.value", "HighCPUUsage"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.1.field", "labels.severity"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.1.op", "IN"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.1.value", "P1,P2"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// A name/description/filter update on the bound subscription: the
				// binding stays, the identity stays and the changed members must be
				// visible remotely.
				Config: testAccSubscriptionConfigCompleteUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					testAccSubscriptionCheckIdUnchanged(resourceId, &boundId),
					resource.TestCheckResourceAttr(resourceId, "subscription_name", name+"-updated"),
					resource.TestCheckResourceAttr(resourceId, "description", "complete subscription updated"),
					resource.TestCheckResourceAttr(resourceId, "filter_setting.0.conditions.1.value", "P1"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// Omitting subscribe_legacy_event falls back to the provider default
				// and the service normalizes the cleared member to false.
				Config: testAccSubscriptionConfigCompleteLegacyOmitted(name),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					testAccSubscriptionCheckIdUnchanged(resourceId, &boundId),
					resource.TestCheckResourceAttr(resourceId, "subscribe_legacy_event", "false"),
					resource.TestCheckResourceAttr(resourceId, "description", "complete subscription updated"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// Moving the subscription to another workspace replaces it: the
				// replacement must return a different identity.
				Config: testAccSubscriptionConfigCompleteOtherWorkspace(name),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					testAccSubscriptionRecordDependency("alicloud_cms_workspace.second", &dependencies),
					testAccSubscriptionRecordDependency("alicloud_log_project.second", &dependencies),
					testAccSubscriptionCheckIdChanged(resourceId, &boundId),
					resource.TestCheckResourceAttr(resourceId, "workspace", strings.ToLower(name)+"-second"),
					resource.TestCheckResourceAttr(resourceId, "description", "complete subscription updated"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
		},
	})
}

// subscriptionObject is one subscription observed during a test.
type subscriptionObject struct {
	id        string
	workspace string
}

func testAccSubscriptionRecordObject(resourceId string, records *[]subscriptionObject) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		// The state id is the composite <workspace>:<subscription_id>; the
		// destroy check calls the API with the bare subscription id, so the
		// record keeps the split form the dependency helper expects.
		object := subscriptionObject{id: testAccSubscriptionSplitId(rs.Primary.ID), workspace: rs.Primary.Attributes["workspace"]}
		for _, existing := range *records {
			if existing == object {
				return nil
			}
		}
		*records = append(*records, object)
		return nil
	}
}

// testAccSubscriptionCheckPolicyReceiver reads the notification policy back
// from the service and asserts a channel returns the test-owned webhook id, so
// the receiver value is proven against the API instead of the state layer.
func testAccSubscriptionCheckPolicyReceiver(t *testing.T, policyId, webhookResourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		webhook, ok := s.RootModule().Resources[webhookResourceId]
		if !ok || webhook.Primary.ID == "" {
			return fmt.Errorf("resource %s has no webhook ID", webhookResourceId)
		}
		receiverId := webhook.Primary.ID
		policy, ok := s.RootModule().Resources[policyId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", policyId)
		}
		uuid := policy.Primary.Attributes["uuid"]
		workspace := policy.Primary.Attributes["workspace"]
		if uuid == "" || workspace == "" {
			return fmt.Errorf("policy %s has no uuid or workspace in state", policyId)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		object, err := cloudmonitorservice.NewCmsServiceV2(client).DescribeCmsEventNotifyPolicy(fmt.Sprintf("%s:%s", uuid, workspace))
		if err != nil {
			return fmt.Errorf("read the notification policy %s back: %s", uuid, err)
		}
		strategy, _ := object["notifyStrategy"].(map[string]interface{})
		routes, _ := strategy["routes"].([]interface{})
		for _, route := range routes {
			routeMap, _ := route.(map[string]interface{})
			channels, _ := routeMap["channels"].([]interface{})
			for _, channel := range channels {
				channelMap, _ := channel.(map[string]interface{})
				receivers, _ := channelMap["receivers"].([]interface{})
				for _, receiver := range receivers {
					if value, _ := receiver.(string); value == receiverId {
						channelType, _ := channelMap["channelType"].(string)
						t.Logf("notification policy %s channelType %q returns the receiver %s", uuid, channelType, receiverId)
						return nil
					}
				}
			}
		}
		return fmt.Errorf("notification policy %s does not return the receiver %s", uuid, receiverId)
	}
}

// testAccSubscriptionCheckWorkspaceFilterNames reads the subscription back
// from the service and asserts the workspace filter carries exactly the
// configured workspace names, regardless of order, so the documented name
// semantics do not depend on the Terraform state layer alone.
func testAccSubscriptionCheckWorkspaceFilterNames(resourceId string, workspaceNames ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		object, err := cms.NewSubscriptionService(client).DescribeSubscription(ctx, testAccSubscriptionSplitId(rs.Primary.ID), rs.Primary.Attributes["workspace"])
		if err != nil {
			return err
		}
		setting, _ := object["workspaceFilterSetting"].(map[string]interface{})
		raw, _ := setting["workspaceUuids"].([]interface{})
		got := make([]string, 0, len(raw))
		for _, item := range raw {
			if v, ok := item.(string); ok {
				got = append(got, v)
			}
		}
		if len(got) != len(workspaceNames) {
			return fmt.Errorf("workspaceFilterSetting.workspaceUuids = %v, want %v", got, workspaceNames)
		}
		remaining := make(map[string]int, len(got))
		for _, value := range got {
			remaining[value]++
		}
		for _, want := range workspaceNames {
			remaining[want]--
			if remaining[want] < 0 {
				return fmt.Errorf("workspaceFilterSetting.workspaceUuids = %v, want %v", got, workspaceNames)
			}
		}
		return nil
	}
}

func testAccCheckSubscriptionAllDestroy(s *terraform.State, objects []subscriptionObject, recorded []subscriptionDependency) error {
	dependencies := append([]subscriptionDependency(nil), recorded...)
	for _, object := range objects {
		dependencies = append(dependencies, subscriptionDependency{
			resourceType: "alicloud_cms_subscription",
			id:           object.id,
			workspace:    object.workspace,
		})
	}
	for _, rs := range s.RootModule().Resources {
		if dependency, ok := testAccSubscriptionDependencyFromState(rs); ok {
			dependencies = append(dependencies, dependency)
		}
	}
	return testAccCheckSubscriptionRecordedDependenciesDestroy(dependencies)
}

func testAccSubscriptionCaptureId(resourceId string, captured *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		*captured = rs.Primary.ID
		return nil
	}
}

func testAccSubscriptionCheckIdUnchanged(resourceId string, captured *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if rs.Primary.ID != *captured {
			return fmt.Errorf("subscription id changed from %q to %q; this update must stay in place", *captured, rs.Primary.ID)
		}
		return nil
	}
}

func testAccSubscriptionCheckIdChanged(resourceId string, captured *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if rs.Primary.ID == *captured {
			return fmt.Errorf("subscription id %q did not change; a workspace change must replace the subscription", *captured)
		}
		return nil
	}
}

// testAccSubscriptionCompositeId mirrors the provider-side composite state id
// <workspace>:<subscription_id> with URL-path-encoded components.
func testAccSubscriptionCompositeId(workspace, subscriptionId string) string {
	return strings.ReplaceAll(url.PathEscape(workspace), ":", "%3A") + ":" + strings.ReplaceAll(url.PathEscape(subscriptionId), ":", "%3A")
}

// testAccSubscriptionSplitId returns the bare subscription id of a composite
// state id, or the value itself when it carries no separator.
func testAccSubscriptionSplitId(stateId string) string {
	parts := strings.SplitN(stateId, ":", 2)
	if len(parts) != 2 {
		return stateId
	}
	subscriptionId, err := url.PathUnescape(parts[1])
	if err != nil {
		return stateId
	}
	return subscriptionId
}

func testAccSubscriptionImportStateIdFunc(resourceId string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return "", fmt.Errorf("resource %s not found in state", resourceId)
		}
		// The state id is already the composite <workspace>:<subscription_id>
		// import ID, so it is passed through unchanged.
		return rs.Primary.ID, nil
	}
}

// testAccSubscriptionCheckImportedSubscriptionType asserts the subscription
// type on the state that terraform import produced, before any refresh of the
// configuration can fill it in.
func testAccSubscriptionCheckImportedSubscriptionType(subscriptionType string) resource.ImportStateCheckFunc {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected one imported state, got %d", len(states))
		}
		if got := states[0].Attributes["subscription_type"]; got != subscriptionType {
			return fmt.Errorf("expected imported subscription_type %q, got %q", subscriptionType, got)
		}
		return nil
	}
}

// testAccSubscriptionDescribePushingSetting reads the subscription back from
// the service and returns its raw pushingSetting member map.
func testAccSubscriptionDescribePushingSetting(s *terraform.State, resourceId string) (map[string]interface{}, error) {
	rs, ok := s.RootModule().Resources[resourceId]
	if !ok {
		return nil, fmt.Errorf("resource %s not found in state", resourceId)
	}
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	object, err := cms.NewSubscriptionService(client).DescribeSubscription(ctx, testAccSubscriptionSplitId(rs.Primary.ID), rs.Primary.Attributes["workspace"])
	if err != nil {
		return nil, err
	}
	setting, _ := object["pushingSetting"].(map[string]interface{})
	return setting, nil
}

// testAccSubscriptionCheckResponsePlanBinding reads the notification policy
// and the subscription from the service. The state comparison confirms that the
// exported attribute aliases the policy uuid; the independent proof is the raw
// GetSubscription pushingSetting.responsePlanId against the GetNotifyPolicy uuid,
// which does not depend on the Terraform state layer. The observed ids are logged
// so the acceptance log carries the id source and the real binding.
func testAccSubscriptionCheckResponsePlanBinding(t *testing.T, resourceId, policyId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		policy, ok := s.RootModule().Resources[policyId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", policyId)
		}
		uuid := policy.Primary.Attributes["uuid"]
		responsePlanId := policy.Primary.Attributes["response_plan_id"]
		if uuid == "" || responsePlanId == "" {
			return fmt.Errorf("policy %s has no uuid or response_plan_id in state", policyId)
		}
		if responsePlanId != uuid {
			return fmt.Errorf("policy %s response_plan_id %q does not equal uuid %q", policyId, responsePlanId, uuid)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		policyObject, err := cloudmonitorservice.NewCmsServiceV2(client).DescribeCmsEventNotifyPolicy(fmt.Sprintf("%s:%s", uuid, policy.Primary.Attributes["workspace"]))
		if err != nil {
			return fmt.Errorf("read the notification policy %s back: %s", uuid, err)
		}
		policyUuid, _ := policyObject["uuid"].(string)
		if policyUuid != responsePlanId {
			return fmt.Errorf("GetNotifyPolicy uuid %q does not equal the exported response_plan_id %q", policyUuid, responsePlanId)
		}
		if _, ok := policyObject["responsePlan"].(map[string]interface{}); !ok {
			return fmt.Errorf("GetNotifyPolicy returned no responsePlan for policy %s", uuid)
		}
		setting, err := testAccSubscriptionDescribePushingSetting(s, resourceId)
		if err != nil {
			return err
		}
		gotPlan, _ := setting["responsePlanId"].(string)
		if gotPlan != responsePlanId {
			return fmt.Errorf("GetSubscription pushingSetting.responsePlanId = %q, want the exported response_plan_id %q", gotPlan, responsePlanId)
		}
		t.Logf("response plan binding: GetNotifyPolicy uuid=%s, exported response_plan_id=%s, GetSubscription pushingSetting.responsePlanId=%s", policyUuid, responsePlanId, gotPlan)
		return nil
	}
}

// testAccSubscriptionCheckResponsePlanCleared reads the subscription back and
// asserts only responsePlanId is gone while the other pushing_setting members are
// still returned by the service.
func testAccSubscriptionCheckResponsePlanCleared(t *testing.T, resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		setting, err := testAccSubscriptionDescribePushingSetting(s, resourceId)
		if err != nil {
			return err
		}
		if raw, ok := setting["responsePlanId"]; ok {
			if value, _ := raw.(string); value != "" {
				return fmt.Errorf("GetSubscription pushingSetting.responsePlanId = %q after response_plan_id was cleared", value)
			}
		}
		alerts, _ := setting["alertActionIds"].([]interface{})
		restores, _ := setting["restoreActionIds"].([]interface{})
		template, _ := setting["templateUuid"].(string)
		if len(alerts) == 0 || len(restores) == 0 || template == "" {
			return fmt.Errorf("GetSubscription pushingSetting lost other members after response_plan_id was cleared: alertActionIds=%v restoreActionIds=%v templateUuid=%q", alerts, restores, template)
		}
		t.Logf("response plan cleared: GetSubscription pushingSetting.responsePlanId absent, alertActionIds=%d restoreActionIds=%d templateUuid=%s", len(alerts), len(restores), template)
		return nil
	}
}

type subscriptionDependency struct {
	resourceType string
	id           string
	workspace    string
}

func testAccSubscriptionDependencyFromState(rs *terraform.ResourceState) (subscriptionDependency, bool) {
	dependency := subscriptionDependency{resourceType: rs.Type, id: rs.Primary.ID}
	switch rs.Type {
	case "alicloud_cms_subscription":
		// The state id is the composite <workspace>:<subscription_id>; the
		// dependency owns the bare subscription id.
		dependency.id = testAccSubscriptionSplitId(rs.Primary.ID)
		dependency.workspace = rs.Primary.Attributes["workspace"]
	case "alicloud_cms_event_notify_policy":
		dependency.id = rs.Primary.Attributes["uuid"]
		dependency.workspace = rs.Primary.Attributes["workspace"]
	case "alicloud_cms_workspace", "alicloud_log_project", "alicloud_cms_alert_webhook":
	default:
		return subscriptionDependency{}, false
	}
	return dependency, true
}

func testAccSubscriptionRecordDependency(resourceId string, records *[]subscriptionDependency) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		dependency, ok := testAccSubscriptionDependencyFromState(rs)
		if !ok {
			return fmt.Errorf("resource %s has unsupported dependency type %s", resourceId, rs.Type)
		}
		for _, recorded := range *records {
			if recorded == dependency {
				return nil
			}
		}
		*records = append(*records, dependency)
		return nil
	}
}

func testAccSubscriptionDependencyAbsent(client *connectivity.AliyunClient, dependency subscriptionDependency) func() (bool, error) {
	switch dependency.resourceType {
	case "alicloud_cms_subscription":
		return func() (bool, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			_, err := cms.NewSubscriptionService(client).DescribeSubscription(ctx, dependency.id, dependency.workspace)
			return subscriptionDestroyed(err)
		}
	case "alicloud_cms_alert_webhook":
		return func() (bool, error) {
			return testAccAlertWebhookAbsent(client, dependency.id)
		}
	case "alicloud_cms_workspace":
		return func() (bool, error) {
			_, err := client.RoaGet("Cms", "2024-03-30", "/workspace/"+dependency.id, nil, nil, nil)
			if workspaceAbsentAfterDelete(err) {
				return true, nil
			}
			return dependencyDestroyed(err, "WorkspaceNotExist")
		}
	case "alicloud_cms_event_notify_policy":
		query := map[string]*string{
			"uuid":      helper.StringPointer(dependency.id),
			"workspace": helper.StringPointer(dependency.workspace),
			"regionId":  helper.StringPointer(client.RegionId),
		}
		return func() (bool, error) {
			_, err := client.RoaGet("Cms", "2024-03-30", "/api/eventbase/notify-policy", query, nil, nil)
			return dependencyDestroyed(err, "NotFound")
		}
	case "alicloud_log_project":
		hostMap := map[string]*string{"project": helper.StringPointer(dependency.id)}
		return func() (bool, error) {
			_, err := client.Do("Sls", helper.RoaParam("GET", "2020-12-30", "GetProject", "/"), nil, nil, nil, hostMap, false)
			return dependencyDestroyed(err, "ProjectNotExist")
		}
	default:
		return func() (bool, error) {
			return false, fmt.Errorf("unsupported dependency type %s", dependency.resourceType)
		}
	}
}

// testAccCheckSubscriptionRecordedDependenciesDestroy checks every recorded
// object in dependency order, including objects removed by intermediate steps.
func testAccCheckSubscriptionRecordedDependenciesDestroy(dependencies []subscriptionDependency) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	ordered := make([]subscriptionDependency, 0, len(dependencies))
	seen := make(map[subscriptionDependency]struct{}, len(dependencies))
	for _, dependency := range dependencies {
		if _, ok := seen[dependency]; ok {
			continue
		}
		seen[dependency] = struct{}{}
		ordered = append(ordered, dependency)
	}
	order := map[string]int{
		"alicloud_cms_subscription":        0,
		"alicloud_cms_event_notify_policy": 1,
		"alicloud_cms_alert_webhook":       2,
		"alicloud_cms_workspace":           3,
		"alicloud_log_project":             4,
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		return order[ordered[i].resourceType] < order[ordered[j].resourceType]
	})
	for _, dependency := range ordered {
		if err := waitForDependencyDestroy(testAccSubscriptionDependencyAbsent(client, dependency)); err != nil {
			return fmt.Errorf("%s %s is not confirmed deleted: %s", dependency.resourceType, dependency.id, err)
		}
	}
	return nil
}

func testAccCheckSubscriptionDependenciesDestroy(s *terraform.State) error {
	dependencies := make([]subscriptionDependency, 0, len(s.RootModule().Resources))
	for _, rs := range s.RootModule().Resources {
		if dependency, ok := testAccSubscriptionDependencyFromState(rs); ok {
			dependencies = append(dependencies, dependency)
		}
	}
	return testAccCheckSubscriptionRecordedDependenciesDestroy(dependencies)
}

// subscriptionDestroyed accepts only the contract-level ResourceNotFound the
// service documents for GetSubscription; any other failure, including a
// permission or workspace error whose text mentions not-found, propagates.
func subscriptionDestroyed(err error) (bool, error) {
	if err == nil {
		return false, nil
	}
	if cms.IsSubscriptionNotFound(err) {
		return true, nil
	}
	return false, err
}

// dependencyDestroyed accepts only the documented absence code returned by
// the dependency lookup itself. An authorization or server error is never a
// deletion, even when its message or data happens to contain "NotFound", and
// the code must match the contract for the object that was queried. The HTTP
// status is read from the SDK error, or from the error payload when the product
// gateway reports it there (SLS does).
func dependencyDestroyed(err error, codes ...string) (bool, error) {
	if err == nil {
		return false, nil
	}
	sdkErr, ok := err.(*tea.SDKError)
	if !ok {
		return false, err
	}
	status := dependencyHTTPStatus(sdkErr)
	code := dependencyErrorCode(sdkErr)
	if status == http.StatusUnauthorized || status == http.StatusForbidden || status >= http.StatusInternalServerError {
		return false, fmt.Errorf("the dependency lookup was rejected with HTTP %d and code %q", status, code)
	}
	if status == 0 {
		return false, fmt.Errorf("the dependency lookup returned code %q without a verifiable HTTP status", code)
	}
	if status != http.StatusNotFound {
		return false, fmt.Errorf("the dependency lookup returned HTTP %d with code %q, not the documented absence response", status, code)
	}
	for _, expected := range codes {
		if code == expected {
			return true, nil
		}
	}
	// A 404 whose code is not the documented absence answer and not the
	// post-delete answer accepted by workspaceAbsentAfterDelete is treated as
	// unknown rather than present, so the caller keeps polling instead of
	// failing the cleanup immediately.
	return false, &dependencyAbsenceUnknownError{code: code}
}

// dependencyAbsenceUnknownError reports a 404 answer whose code is not the
// documented absence code. It stays retryable in the cleanup poller until the
// deadline; it only becomes the reported failure when the answer never
// resolves to a known absence spelling.
type dependencyAbsenceUnknownError struct {
	code string
}

func (e *dependencyAbsenceUnknownError) Error() string {
	return fmt.Sprintf("the dependency lookup returned code %q, which is not the documented absence code", e.code)
}

// workspaceAbsentAfterDelete accepts the answer the Cms gateway gives for a
// workspace that DeleteWorkspace removed: the same 404 status as the
// documented WorkspaceNotExist answer, with the error code left unset and
// decoded as the literal "<nil>". Real-cloud observation (ACC run 60702): the
// answer is stable for the whole cleanup window after deletion and does not
// converge to the documented code, while a never-existing name answers the
// documented code. Both spellings prove the workspace is gone, so the cleanup
// treats either as absence instead of polling until the deadline.
func workspaceAbsentAfterDelete(err error) bool {
	if err == nil {
		return false
	}
	sdkErr, ok := err.(*tea.SDKError)
	if !ok {
		return false
	}
	code := dependencyErrorCode(sdkErr)
	return dependencyHTTPStatus(sdkErr) == http.StatusNotFound &&
		(code == "" || code == "<nil>")
}

// dependencyHTTPStatus returns the HTTP status of a dependency lookup. Some
// product gateways (SLS) answer with a 200 envelope and put the real status in
// the error payload, so a status inside that payload takes precedence over a
// success status on the SDK error.
func dependencyHTTPStatus(sdkErr *tea.SDKError) int {
	status := tea.IntValue(sdkErr.StatusCode)
	if data := tea.StringValue(sdkErr.Data); data != "" {
		var payload struct {
			HttpCode   int `json:"httpCode"`
			StatusCode int `json:"statusCode"`
		}
		if json.Unmarshal([]byte(data), &payload) == nil {
			if payload.HttpCode >= http.StatusBadRequest {
				return payload.HttpCode
			}
			if payload.StatusCode >= http.StatusBadRequest {
				return payload.StatusCode
			}
		}
	}
	return status
}

// dependencyErrorCode returns the error code from the SDK error, or from the
// error payload when the code is only reported there.
func dependencyErrorCode(sdkErr *tea.SDKError) string {
	if code := tea.StringValue(sdkErr.Code); code != "" {
		return code
	}
	if data := tea.StringValue(sdkErr.Data); data != "" {
		var payload struct {
			ErrorCode string `json:"errorCode"`
			Code      string `json:"Code"`
		}
		if json.Unmarshal([]byte(data), &payload) == nil {
			if payload.ErrorCode != "" {
				return payload.ErrorCode
			}
			return payload.Code
		}
	}
	return ""
}

// waitForDependencyDestroy polls because Cms and SLS delete asynchronously:
// a workspace that is still being deleted reports its own transient error
// instead of the documented not-found signal.
func waitForDependencyDestroy(check func() (bool, error)) error {
	deadline := time.Now().Add(5 * time.Minute)
	var lastErr error
	for {
		gone, err := check()
		if gone {
			return nil
		}
		lastErr = err
		if time.Now().After(deadline) {
			if lastErr != nil {
				return lastErr
			}
			return fmt.Errorf("the object still exists after the destroy wait")
		}
		time.Sleep(5 * time.Second)
	}
}

// subscriptionExternalFixturesEnabled reports whether the pushing_setting
// fixtures may configure the provider and create cloud objects. plugin-testing
// checks TF_ACC only inside resource.Test, so the fixture setup has to opt in
// before its first provider or network call.
func subscriptionExternalFixturesEnabled() bool {
	return os.Getenv(resource.EnvTfAcc) != ""
}

// testAccCreateAlertAction creates the webhook action integration that the
// pushing_setting coverage references. Cms exposes no Terraform resource for an
// action integration, so the test creates the object through the public API and
// removes it after the subscription is destroyed.
func testAccCreateAlertAction(t *testing.T, client *connectivity.AliyunClient, name string) string {
	t.Helper()
	body := map[string]interface{}{
		"type":            "WEBHOOK",
		"alertActionName": name,
		"webhookParam": map[string]interface{}{
			"method":      "POST",
			"url":         "https://example.invalid/cms-subscription",
			"contentType": "JSON",
		},
	}
	response, err := client.RoaPost("Cms", "2024-03-30", "/alertAction", nil, nil, body, false)
	if err != nil {
		t.Fatalf("create the action integration %s: %s", name, err)
	}
	id, _ := response["alertActionId"].(string)
	if id == "" {
		t.Fatalf("create the action integration %s returned no alertActionId: %v", name, response)
	}
	return id
}

func testAccDeleteAlertActions(t *testing.T, client *connectivity.AliyunClient, ids ...string) {
	t.Helper()
	if len(ids) == 0 {
		return
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		t.Fatalf("encode the action integration ids: %s", err)
	}
	query := map[string]*string{"alertActionIds": helper.StringPointer(string(encoded))}
	_, deleteErr := client.RoaDelete("Cms", "2024-03-30", "/alertActions", query, nil, nil, false)
	if deleteErr != nil {
		t.Logf("delete the action integrations %v returned an error; verifying each object: %s", ids, deleteErr)
	}
	for _, id := range ids {
		_, readErr := client.RoaGet("Cms", "2024-03-30", fmt.Sprintf("/alertAction/%s", id), nil, nil, nil)
		if readErr == nil {
			t.Errorf("action integration %s is still returned by GetAlertAction after deletion (delete error: %v)", id, deleteErr)
			continue
		}
		gone, verifyErr := dependencyDestroyed(readErr, "ResourceNotFound")
		if !gone {
			t.Errorf("action integration %s deletion is not confirmed by GetAlertAction: %v (delete error: %v)", id, verifyErr, deleteErr)
			continue
		}
		t.Logf("action integration %s is confirmed absent by GetAlertAction ResourceNotFound", id)
	}
}

func testAccParseAlertWebhooks(raw []byte, ids []string) (bool, error) {
	var payload struct {
		Webhooks *[]json.RawMessage `json:"webhooks"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false, err
	}
	if payload.Webhooks == nil {
		return false, fmt.Errorf("ListAlertWebhooks returned no verifiable webhooks array")
	}
	requested := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		requested[id] = struct{}{}
	}
	found := false
	for _, rawWebhook := range *payload.Webhooks {
		var webhook struct {
			WebhookId *string `json:"webhookId"`
		}
		if err := json.Unmarshal(rawWebhook, &webhook); err != nil {
			return false, fmt.Errorf("decode a ListAlertWebhooks element: %w", err)
		}
		if webhook.WebhookId == nil || *webhook.WebhookId == "" {
			return false, fmt.Errorf("ListAlertWebhooks returned an element without a webhookId")
		}
		if _, ok := requested[*webhook.WebhookId]; !ok {
			return false, fmt.Errorf("ListAlertWebhooks ignored the exact-id filter and returned %q", *webhook.WebhookId)
		}
		found = true
	}
	return found, nil
}

// testAccCreateAlertNotifyTemplate creates the message template that the
// pushing_setting coverage references. Cms exposes no Terraform resource for a
// message template either, so the object is created and removed by the test.
func testAccCreateAlertNotifyTemplate(t *testing.T, client *connectivity.AliyunClient, name string) string {
	t.Helper()
	body := map[string]interface{}{
		"alertNotifyTemplateName": name,
		"type":                    "DING",
		"programLang":             "GO",
		"templates": map[string]interface{}{
			"zh": map[string]interface{}{
				"title":   "subscription test {{.incident.title}}",
				"content": "subscription test {{.incident.severity}}",
			},
		},
	}
	response, err := client.RoaPost("Cms", "2024-03-30", "/alertNotifyTemplate", nil, nil, body, false)
	if err != nil {
		t.Fatalf("create the message template %s: %s", name, err)
	}
	id, _ := response["alertNotifyTemplateId"].(string)
	if id == "" {
		t.Fatalf("create the message template %s returned no alertNotifyTemplateId: %v", name, response)
	}
	return id
}

func testAccDeleteAlertNotifyTemplates(t *testing.T, client *connectivity.AliyunClient, ids ...string) {
	t.Helper()
	if len(ids) == 0 {
		return
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		t.Fatalf("encode the message template ids: %s", err)
	}
	query := map[string]*string{"alertNotifyTemplateIds": helper.StringPointer(string(encoded))}
	_, deleteErr := client.RoaDelete("Cms", "2024-03-30", "/alertNotifyTemplates", query, nil, nil, false)
	exist, listErr := testAccAlertNotifyTemplatesExist(t, client, ids, string(encoded))
	if listErr != nil {
		t.Errorf("message template %v deletion is not confirmed by ListAlertNotifyTemplates: %s (delete error: %v)", ids, listErr, deleteErr)
		return
	}
	if exist {
		t.Errorf("message templates %v are still returned by ListAlertNotifyTemplates after deletion (delete error: %v)", ids, deleteErr)
		return
	}
	if deleteErr != nil {
		t.Logf("delete the message templates %v returned an error, but ListAlertNotifyTemplates confirmed every id absent: %s", ids, deleteErr)
		return
	}
	t.Logf("message templates %v are confirmed absent by ListAlertNotifyTemplates", ids)
}

func testAccAlertNotifyTemplatesExist(t *testing.T, client *connectivity.AliyunClient, ids []string, encodedIds string) (bool, error) {
	t.Helper()
	query := map[string]*string{"alertNotifyTemplateIds": helper.StringPointer(encodedIds)}
	response, err := client.RoaGet("Cms", "2024-03-30", "/alertNotifyTemplate", query, nil, nil)
	if err != nil {
		return false, err
	}
	raw, err := json.Marshal(response)
	if err != nil {
		return false, err
	}
	return testAccParseAlertNotifyTemplates(raw, ids)
}

func testAccParseAlertNotifyTemplates(raw []byte, ids []string) (bool, error) {
	var payload struct {
		Templates *[]json.RawMessage `json:"alertNotifyTemplates"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false, err
	}
	if payload.Templates == nil {
		return false, fmt.Errorf("ListAlertNotifyTemplates returned no verifiable alertNotifyTemplates array")
	}
	requested := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		requested[id] = struct{}{}
	}
	found := false
	for _, rawTemplate := range *payload.Templates {
		var template struct {
			AlertNotifyTemplateId *string `json:"alertNotifyTemplateId"`
		}
		if err := json.Unmarshal(rawTemplate, &template); err != nil {
			return false, fmt.Errorf("decode a ListAlertNotifyTemplates element: %w", err)
		}
		if template.AlertNotifyTemplateId == nil || *template.AlertNotifyTemplateId == "" {
			return false, fmt.Errorf("ListAlertNotifyTemplates returned an element without an alertNotifyTemplateId")
		}
		if _, ok := requested[*template.AlertNotifyTemplateId]; !ok {
			return false, fmt.Errorf("ListAlertNotifyTemplates ignored the exact-id filter and returned %q", *template.AlertNotifyTemplateId)
		}
		found = true
	}
	return found, nil
}

func TestUnitSubscriptionCleanupListParsers(t *testing.T) {
	parsers := []struct {
		name      string
		parse     func([]byte, []string) (bool, error)
		empty     string
		present   string
		null      string
		missingId string
		emptyId   string
		unrelated string
	}{
		{
			name:      "webhooks",
			parse:     testAccParseAlertWebhooks,
			empty:     `{"webhooks":[]}`,
			present:   `{"webhooks":[{"webhookId":"target"}]}`,
			null:      `{"webhooks":[null]}`,
			missingId: `{"webhooks":[{}]}`,
			emptyId:   `{"webhooks":[{"webhookId":""}]}`,
			unrelated: `{"webhooks":[{"webhookId":"other"}]}`,
		},
		{
			name:      "notify templates",
			parse:     testAccParseAlertNotifyTemplates,
			empty:     `{"alertNotifyTemplates":[]}`,
			present:   `{"alertNotifyTemplates":[{"alertNotifyTemplateId":"target"}]}`,
			null:      `{"alertNotifyTemplates":[null]}`,
			missingId: `{"alertNotifyTemplates":[{}]}`,
			emptyId:   `{"alertNotifyTemplates":[{"alertNotifyTemplateId":""}]}`,
			unrelated: `{"alertNotifyTemplates":[{"alertNotifyTemplateId":"other"}]}`,
		},
	}
	for _, parser := range parsers {
		t.Run(parser.name, func(t *testing.T) {
			tests := []struct {
				name      string
				payload   string
				wantExist bool
				wantErr   bool
			}{
				{name: "valid empty", payload: parser.empty},
				{name: "target present", payload: parser.present, wantExist: true},
				{name: "null element", payload: parser.null, wantErr: true},
				{name: "missing id", payload: parser.missingId, wantErr: true},
				{name: "empty id", payload: parser.emptyId, wantErr: true},
				{name: "unrelated id", payload: parser.unrelated, wantErr: true},
				{name: "malformed payload", payload: `{"webhooks":`, wantErr: true},
			}
			for _, test := range tests {
				t.Run(test.name, func(t *testing.T) {
					exist, err := parser.parse([]byte(test.payload), []string{"target"})
					if (err != nil) != test.wantErr {
						t.Fatalf("error = %v, wantErr %t", err, test.wantErr)
					}
					if exist != test.wantExist {
						t.Fatalf("exist = %t, want %t", exist, test.wantExist)
					}
				})
			}
		})
	}
}

func testAccSubscriptionDependence(name string) string {
	// SLS project names only accept lowercase letters, digits and hyphens, so the
	// dependency name cannot carry the mixed-case tf-testAcc prefix verbatim.
	baseName := strings.ToLower(name)
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

variable "base_name" {
  default = "%s"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_log_project" "default" {
  project_name = var.base_name
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.base_name
  sls_project    = alicloud_log_project.default.project_name
}
`, name, baseName)
}

// testAccSubscriptionDualWorkspaceDependence adds a second, distinct
// workspace so the workspace filter can select between two real workspace
// names and the assertions can tell which one the subscription carries.
func testAccSubscriptionDualWorkspaceDependence(name string) string {
	baseName := strings.ToLower(name)
	return fmt.Sprintf(`%s
resource "alicloud_log_project" "other" {
  project_name = "%s-other"
}

resource "alicloud_cms_workspace" "other" {
  workspace_name = "%s-other"
  sls_project    = alicloud_log_project.other.project_name
}
`, testAccSubscriptionDependence(name), baseName, baseName)
}

// TestAccAliCloudCmsSubscription_pushingSetting writes the push settings with
// real action integrations and a real message template. Cms exposes no
// Terraform resource for either object, so the test creates them through the
// public API before the configuration runs and removes them afterwards.
func TestAccAliCloudCmsSubscription_pushingSetting(t *testing.T) {
	// The fixtures below configure the provider and create cloud objects before
	// resource.Test runs, so mirror its TF_ACC gate here first.
	if !subscriptionExternalFixturesEnabled() {
		t.Skipf("%s must be set before the external fixtures configure the provider", resource.EnvTfAcc)
	}
	resourceId := "alicloud_cms_subscription.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-cmssub-push-%d", rand)
	var objects []subscriptionObject

	if diags := acctest.Provider.Configure(context.Background(), sdktf.NewResourceConfigRaw(map[string]interface{}{"region": "cn-hangzhou"})); diags.HasError() {
		t.Fatalf("configure the provider for the external fixtures: %v", diags)
	}
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	var alertActionId, restoreActionId, templateId string
	// The cleanup is registered before the first create so a failure in the
	// middle of the setup still removes the objects that were already created.
	t.Cleanup(func() {
		testAccDeleteAlertActions(t, client, alertActionId, restoreActionId)
		testAccDeleteAlertNotifyTemplates(t, client, templateId)
	})
	alertActionId = testAccCreateAlertAction(t, client, name+"-alert")
	restoreActionId = testAccCreateAlertAction(t, client, name+"-restore")
	templateId = testAccCreateAlertNotifyTemplate(t, client, name+"-template")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(s *terraform.State) error {
			return testAccCheckSubscriptionAllDestroy(s, objects, nil)
		},
		Steps: []resource.TestStep{
			{
				Config: testAccSubscriptionConfigPushing(name, alertActionId, restoreActionId, templateId),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.alert_action_ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.alert_action_ids.0", alertActionId),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.restore_action_ids.0", restoreActionId),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.template_uuid", templateId),
					resource.TestCheckResourceAttrPair(resourceId, "pushing_setting.0.response_plan_id", "alicloud_cms_event_notify_policy.default", "uuid"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// Dropping the block must clear it remotely.
				Config: testAccSubscriptionConfigPushingCleared(name),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.#", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudCmsSubscription_responsePlanReference combines the workspace
// notification policy with the subscription that references its response plan.
// The subscription takes the value from the exported response_plan_id attribute,
// not from a literal, a variable or the policy uuid, and the raw GetNotifyPolicy
// and GetSubscription payloads are compared so the id source and the binding are
// proven by the service rather than by the Terraform state alone. The update step
// keeps the reference while other members change; the last step removes only
// response_plan_id and keeps the other pushing_setting members.
func TestAccAliCloudCmsSubscription_responsePlanReference(t *testing.T) {
	if !subscriptionExternalFixturesEnabled() {
		t.Skipf("%s must be set before the external fixtures configure the provider", resource.EnvTfAcc)
	}
	resourceId := "alicloud_cms_subscription.default"
	policyId := "alicloud_cms_event_notify_policy.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-cmssub-plan-%d", rand)
	var objects []subscriptionObject
	var subscriptionId string

	if diags := acctest.Provider.Configure(context.Background(), sdktf.NewResourceConfigRaw(map[string]interface{}{"region": "cn-hangzhou"})); diags.HasError() {
		t.Fatalf("configure the provider for the external fixtures: %v", diags)
	}
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	var alertActionId, restoreActionId, templateId string
	t.Cleanup(func() {
		testAccDeleteAlertActions(t, client, alertActionId, restoreActionId)
		testAccDeleteAlertNotifyTemplates(t, client, templateId)
	})
	alertActionId = testAccCreateAlertAction(t, client, name+"-alert")
	restoreActionId = testAccCreateAlertAction(t, client, name+"-restore")
	templateId = testAccCreateAlertNotifyTemplate(t, client, name+"-template")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(s *terraform.State) error {
			return testAccCheckSubscriptionAllDestroy(s, objects, nil)
		},
		Steps: []resource.TestStep{
			{
				// The documented example configures response_plan_id as the only
				// pushing_setting member, so that exact shape is created first.
				Config: testAccSubscriptionConfigResponsePlanReferenceOnly(name),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					testAccSubscriptionCaptureId(resourceId, &subscriptionId),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.#", "1"),
					resource.TestCheckResourceAttrPair(resourceId, "pushing_setting.0.response_plan_id", policyId, "response_plan_id"),
					testAccCheckEventNotifyPolicyResponsePlanId(policyId),
					testAccSubscriptionCheckResponsePlanBinding(t, resourceId, policyId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// Adding the other members must keep the exported plan id bound
				// and update the subscription in place.
				Config: testAccSubscriptionConfigResponsePlanReference(name, alertActionId, restoreActionId, templateId),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					testAccSubscriptionCheckIdUnchanged(resourceId, &subscriptionId),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.alert_action_ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.alert_action_ids.0", alertActionId),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.restore_action_ids.0", restoreActionId),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.template_uuid", templateId),
					resource.TestCheckResourceAttrPair(resourceId, "pushing_setting.0.response_plan_id", policyId, "response_plan_id"),
					testAccSubscriptionCheckResponsePlanBinding(t, resourceId, policyId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// Changing other members must keep the exported plan id bound.
				Config: testAccSubscriptionConfigResponsePlanReferenceUpdated(name, alertActionId, restoreActionId, templateId),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					testAccSubscriptionCheckIdUnchanged(resourceId, &subscriptionId),
					resource.TestCheckResourceAttr(resourceId, "description", "response plan reference updated"),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.alert_action_ids.#", "1"),
					resource.TestCheckResourceAttrPair(resourceId, "pushing_setting.0.response_plan_id", policyId, "response_plan_id"),
					testAccSubscriptionCheckResponsePlanBinding(t, resourceId, policyId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// Clearing only response_plan_id must keep the other members.
				Config: testAccSubscriptionConfigResponsePlanCleared(name, alertActionId, restoreActionId, templateId),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					testAccSubscriptionCheckIdUnchanged(resourceId, &subscriptionId),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.alert_action_ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.alert_action_ids.0", alertActionId),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.restore_action_ids.0", restoreActionId),
					resource.TestCheckResourceAttr(resourceId, "pushing_setting.0.template_uuid", templateId),
					resource.TestCheckNoResourceAttr(resourceId, "pushing_setting.0.response_plan_id"),
					testAccSubscriptionCheckResponsePlanCleared(t, resourceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudCmsSubscription_workspaceFilterSetting writes the workspace
// filter with two distinct workspaces and checks both the Terraform state and
// the raw service response. The published API calls the member workspaceUuids,
// but the only identifier a public Cms API exposes is the workspace name, so
// the service must store and return the configured names.
func TestAccAliCloudCmsSubscription_workspaceFilterSetting(t *testing.T) {
	resourceId := "alicloud_cms_subscription.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-cmssub-filter-%d", rand)
	baseName := strings.ToLower(name)
	var objects []subscriptionObject
	var dependencies []subscriptionDependency
	var subscriptionId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(s *terraform.State) error {
			return testAccCheckSubscriptionAllDestroy(s, objects, dependencies)
		},
		Steps: []resource.TestStep{
			{
				// Two distinct real workspaces prove the filter carries the
				// configured members, not just the subscription workspace.
				Config: testAccSubscriptionConfigWorkspaceFilterBoth(name),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					testAccSubscriptionRecordDependency("alicloud_cms_workspace.default", &dependencies),
					testAccSubscriptionRecordDependency("alicloud_cms_workspace.other", &dependencies),
					testAccSubscriptionRecordDependency("alicloud_log_project.default", &dependencies),
					testAccSubscriptionRecordDependency("alicloud_log_project.other", &dependencies),
					testAccSubscriptionCaptureId(resourceId, &subscriptionId),
					resource.TestCheckResourceAttr(resourceId, "workspace_filter_setting.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "workspace_filter_setting.0.workspace_uuids.#", "2"),
					testAccSubscriptionCheckWorkspaceFilterNames(resourceId, baseName, baseName+"-other"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// Keeping only the second workspace distinguishes the selected
				// member and must stay in place.
				Config: testAccSubscriptionConfigWorkspaceFilterOther(name),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					testAccSubscriptionCheckIdUnchanged(resourceId, &subscriptionId),
					resource.TestCheckResourceAttr(resourceId, "workspace_filter_setting.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "workspace_filter_setting.0.workspace_uuids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "workspace_filter_setting.0.workspace_uuids.0", baseName+"-other"),
					testAccSubscriptionCheckWorkspaceFilterNames(resourceId, baseName+"-other"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
			{
				// Dropping the block must clear it remotely.
				Config: testAccSubscriptionConfigMinimal(name),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					resource.TestCheckResourceAttr(resourceId, "workspace_filter_setting.#", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudCmsSubscription_agentConfig binds the subscription to one of
// the preset agents the Cms 2.0 console offers. Cms exposes no API that creates
// or lists agents, so agent_uuid carries the preset identifier the console shows
// instead of a value the provider can look up. The case proves the request, the
// service read-back of the agent routing, the derived AI_AGENT subscription type
// and the clear path.
func TestAccAliCloudCmsSubscription_agentConfig(t *testing.T) {
	resourceId := "alicloud_cms_subscription.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-cmssub-agent-%d", rand)
	agentUuid := "agent-nis"
	var objects []subscriptionObject

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(s *terraform.State) error {
			return testAccCheckSubscriptionAllDestroy(s, objects, nil)
		},
		Steps: []resource.TestStep{
			{
				Config: testAccSubscriptionConfigAgent(name, agentUuid),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					resource.TestCheckResourceAttr(resourceId, "agent_config.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "agent_config.0.agent_uuid", agentUuid),
					resource.TestCheckResourceAttr(resourceId, "agent_config.0.routes.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "agent_config.0.routes.0.channels.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "agent_config.0.routes.0.channels.0.channel_type", "WEBHOOK"),
					resource.TestCheckResourceAttr(resourceId, "agent_config.0.routes.0.effect_time_range.0.time_zone", "Asia/Shanghai"),
					resource.TestCheckResourceAttr(resourceId, "subscription_type", "AI_AGENT"),
				),
			},
			{
				// ImportStateCheck reads the state produced by terraform import
				// itself, so the derived type is asserted on the imported state
				// rather than on a later refresh of the configuration.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
				ImportStateCheck:  testAccSubscriptionCheckImportedSubscriptionType("AI_AGENT"),
			},
			{
				// Dropping the block must clear it remotely.
				Config: testAccSubscriptionConfigMinimal(name),
				Check: resource.ComposeTestCheckFunc(
					testAccSubscriptionRecordObject(resourceId, &objects),
					resource.TestCheckResourceAttr(resourceId, "agent_config.#", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccSubscriptionImportStateIdFunc(resourceId),
				ImportStateVerify: true,
			},
		},
	})
}

func testAccSubscriptionConfigMinimal(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
}
`, testAccSubscriptionDependence(name))
}

func testAccSubscriptionConfigFiltered(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
  description       = "created by terraform"
  enable            = false

  filter_setting {
    relation = "AND"

    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "HighCPUUsage"
    }
  }
}
`, testAccSubscriptionDependence(name))
}

func testAccSubscriptionConfigFilteredOr(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
  description       = "created by terraform"
  enable            = false

  filter_setting {
    relation = "OR"

    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "HighCPUUsage"
    }
  }
}
`, testAccSubscriptionDependence(name))
}

func testAccSubscriptionConfigFilteredUpdated(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
  description       = "updated by terraform"
  enable            = false

  filter_setting {
    relation = "AND"

    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CriticalCPUUsage"
    }
  }
}
`, testAccSubscriptionDependence(name))
}

func testAccSubscriptionConfigTwoConditions(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
  description       = "ordered conditions"

  filter_setting {
    expression = "1 and 2"

    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "HighCPUUsage"
    }

    conditions {
      field = "labels.severity"
      op    = "IN"
      value = "P1,P2"
    }
  }
}
`, testAccSubscriptionDependence(name))
}

func testAccSubscriptionConfigTwoConditionsSwapped(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
  description       = "ordered conditions"

  filter_setting {
    expression = "1 and 2"

    conditions {
      field = "labels.severity"
      op    = "IN"
      value = "P1,P2"
    }

    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "HighCPUUsage"
    }
  }
}
`, testAccSubscriptionDependence(name))
}

func testAccSubscriptionConfigEmptyBlock(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name

  pushing_setting {}
}
`, testAccSubscriptionDependence(name))
}

func testAccSubscriptionConfigCleared(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name      = var.name
  workspace              = alicloud_cms_workspace.default.workspace_name
  enable                 = true
  subscribe_legacy_event = false
}
`, testAccSubscriptionDependence(name))
}

// testAccSubscriptionConfigPushing references the action integrations and the
// message template created by the test, and the response plan of the workspace
// notification policy, which the Cms contract shares with the policy uuid.
func testAccSubscriptionConfigPushing(name, alertActionId, restoreActionId, templateId string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name

  pushing_setting {
    alert_action_ids   = ["%s"]
    restore_action_ids = ["%s"]
    template_uuid      = "%s"
    response_plan_id   = alicloud_cms_event_notify_policy.default.uuid
  }
}
`, testAccSubscriptionCompleteDependence(name), alertActionId, restoreActionId, templateId)
}

// testAccSubscriptionConfigPushingCleared keeps the policy dependency so the
// policy is not destroyed while the subscription still references its plan.
func testAccSubscriptionConfigPushingCleared(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
}
`, testAccSubscriptionCompleteDependence(name))
}

// testAccSubscriptionConfigResponsePlanReferenceOnly mirrors the documented
// example: response_plan_id is the only pushing_setting member.
func testAccSubscriptionConfigResponsePlanReferenceOnly(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name

  pushing_setting {
    response_plan_id = alicloud_cms_event_notify_policy.default.response_plan_id
  }
}
`, testAccSubscriptionCompleteDependence(name))
}

// testAccSubscriptionConfigResponsePlanReference wires the subscription to the
// response plan of the workspace notification policy through the exported
// response_plan_id attribute.
func testAccSubscriptionConfigResponsePlanReference(name, alertActionId, restoreActionId, templateId string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name

  pushing_setting {
    alert_action_ids   = ["%s"]
    restore_action_ids = ["%s"]
    template_uuid      = "%s"
    response_plan_id   = alicloud_cms_event_notify_policy.default.response_plan_id
  }
}
`, testAccSubscriptionCompleteDependence(name), alertActionId, restoreActionId, templateId)
}

// testAccSubscriptionConfigResponsePlanReferenceUpdated changes the
// description while keeping the exported response plan reference.
func testAccSubscriptionConfigResponsePlanReferenceUpdated(name, alertActionId, restoreActionId, templateId string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
  description       = "response plan reference updated"

  pushing_setting {
    alert_action_ids   = ["%s"]
    restore_action_ids = ["%s"]
    template_uuid      = "%s"
    response_plan_id   = alicloud_cms_event_notify_policy.default.response_plan_id
  }
}
`, testAccSubscriptionCompleteDependence(name), alertActionId, restoreActionId, templateId)
}

// testAccSubscriptionConfigResponsePlanCleared removes only response_plan_id
// and keeps the other pushing_setting members.
func testAccSubscriptionConfigResponsePlanCleared(name, alertActionId, restoreActionId, templateId string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
  description       = "response plan reference updated"

  pushing_setting {
    alert_action_ids   = ["%s"]
    restore_action_ids = ["%s"]
    template_uuid      = "%s"
  }
}
`, testAccSubscriptionCompleteDependence(name), alertActionId, restoreActionId, templateId)
}

// testAccSubscriptionConfigWorkspaceFilterBoth selects two distinct real
// workspaces so the filter coverage is not limited to the subscription's own
// workspace.
func testAccSubscriptionConfigWorkspaceFilterBoth(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name

  workspace_filter_setting {
    workspace_uuids = [
      alicloud_cms_workspace.default.workspace_name,
      alicloud_cms_workspace.other.workspace_name,
    ]
  }
}
`, testAccSubscriptionDualWorkspaceDependence(name))
}

// testAccSubscriptionConfigWorkspaceFilterOther keeps only the second
// workspace, which distinguishes the selected member from the first one.
func testAccSubscriptionConfigWorkspaceFilterOther(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name

  workspace_filter_setting {
    workspace_uuids = [alicloud_cms_workspace.other.workspace_name]
  }
}
`, testAccSubscriptionDualWorkspaceDependence(name))
}

func testAccSubscriptionConfigAgent(name, agentUuid string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name

  agent_config {
    agent_uuid = "%s"

    routes {
      channels {
        channel_type = "WEBHOOK"
      }

      effect_time_range {
        time_zone            = "Asia/Shanghai"
        day_in_week          = [1, 2, 3, 4, 5]
        start_time_in_minute = 0
        end_time_in_minute   = 1439
      }
    }
  }
}
`, testAccSubscriptionDependence(name), agentUuid)
}

func testAccSubscriptionCompleteDependence(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_alert_webhook" "default" {
  name      = "${var.name}-receiver"
  url       = "https://example.invalid/cms-subscription"
  workspace = alicloud_cms_workspace.default.workspace_name
}

resource "alicloud_cms_event_notify_policy" "default" {
  workspace   = alicloud_cms_workspace.default.workspace_name
  name        = var.name
  description = "Event notification policy managed by Terraform"

  response_plan {
    repeat_notify_setting {
      end_incident_state = "resolved"
      repeat_interval    = "30"
    }
    auto_recover_seconds = "600"
  }

  notify_strategy {
    description                  = "Notify strategy for subscription test"
    ignore_restored_notification = false

    grouping_setting {
      grouping_keys = ["severity"]
      period_min    = "5"
      times         = "1"
      silence_sec   = "300"
    }

    routes {
      effect_time_range {
        time_zone            = "Asia/Shanghai"
        start_time_in_minute = "0"
        end_time_in_minute   = "1439"
        day_in_week          = ["1", "2", "3", "4", "5"]
      }

      channels {
        receivers            = [alicloud_cms_alert_webhook.default.id]
        channel_type         = "WEBHOOK"
        enabled_sub_channels = []
      }
    }
  }
}
`, testAccSubscriptionDependence(name))
}

func testAccSubscriptionSecondWorkspaceDependence(name string) string {
	baseName := strings.ToLower(name)
	return fmt.Sprintf(`%s
resource "alicloud_log_project" "second" {
  project_name = "%s-second"
}

resource "alicloud_cms_workspace" "second" {
  workspace_name = alicloud_log_project.second.project_name
  sls_project    = alicloud_log_project.second.project_name
}
`, testAccSubscriptionCompleteDependence(name), baseName)
}

func testAccSubscriptionConfigCompleteOtherWorkspace(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name = "${var.name}-updated"
  workspace         = alicloud_cms_workspace.second.workspace_name
  description       = "complete subscription updated"
  enable            = true

  filter_setting {
    expression = "1 and 2"

    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "HighCPUUsage"
    }

    conditions {
      field = "labels.severity"
      op    = "IN"
      value = "P1"
    }
  }
}
`, testAccSubscriptionSecondWorkspaceDependence(name))
}

func testAccSubscriptionConfigComplete(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name      = var.name
  workspace              = alicloud_cms_workspace.default.workspace_name
  description            = "complete subscription"
  enable                 = true
  subscribe_legacy_event = true

  filter_setting {
    expression = "1 and 2"

    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "HighCPUUsage"
    }

    conditions {
      field = "labels.severity"
      op    = "IN"
      value = "P1,P2"
    }
  }
}
`, testAccSubscriptionCompleteDependence(name))
}

func testAccSubscriptionConfigCompleteUpdated(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name      = "${var.name}-updated"
  workspace              = alicloud_cms_workspace.default.workspace_name
  description            = "complete subscription updated"
  enable                 = true
  subscribe_legacy_event = true

  filter_setting {
    expression = "1 and 2"

    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "HighCPUUsage"
    }

    conditions {
      field = "labels.severity"
      op    = "IN"
      value = "P1"
    }
  }
}
`, testAccSubscriptionCompleteDependence(name))
}

func testAccSubscriptionConfigCompleteLegacyOmitted(name string) string {
	return fmt.Sprintf(`%s
resource "alicloud_cms_subscription" "default" {
  subscription_name  = "${var.name}-updated"
  workspace          = alicloud_cms_workspace.default.workspace_name
  description        = "complete subscription updated"
  enable             = true

  filter_setting {
    expression = "1 and 2"

    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "HighCPUUsage"
    }

    conditions {
      field = "labels.severity"
      op    = "IN"
      value = "P1"
    }
  }
}
`, testAccSubscriptionCompleteDependence(name))
}

// The tests below drive the resource through its public factory, schema and
// lifecycle entry points against a local Cms endpoint, so the assertions cover
// the request the resource would send and the state it produces.

const subscriptionUnitServerId = "sub-unit-123"

type subscriptionUnitRecorder struct {
	mu       sync.Mutex
	methods  []string
	paths    []string
	queries  []string
	bodies   []map[string]interface{}
	response func(method, path string, body map[string]interface{}) (int, interface{})
}

func (r *subscriptionUnitRecorder) handle(w http.ResponseWriter, req *http.Request) {
	var body map[string]interface{}
	if req.Body != nil {
		_ = json.NewDecoder(req.Body).Decode(&body)
	}
	r.mu.Lock()
	r.methods = append(r.methods, req.Method)
	r.paths = append(r.paths, req.URL.EscapedPath())
	r.queries = append(r.queries, req.URL.RawQuery)
	r.bodies = append(r.bodies, body)
	handler := r.response
	r.mu.Unlock()

	status, payload := handler(req.Method, req.URL.EscapedPath(), body)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func (r *subscriptionUnitRecorder) requests(method string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	paths := make([]string, 0)
	for i, recorded := range r.methods {
		if recorded == method {
			paths = append(paths, r.paths[i])
		}
	}
	return paths
}

func (r *subscriptionUnitRecorder) requestQueries(method string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	queries := make([]string, 0)
	for i, recorded := range r.methods {
		if recorded == method {
			queries = append(queries, r.queries[i])
		}
	}
	return queries
}

func (r *subscriptionUnitRecorder) bodiesFor(method string) []map[string]interface{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	bodies := make([]map[string]interface{}, 0)
	for i, recorded := range r.methods {
		if recorded == method {
			bodies = append(bodies, r.bodies[i])
		}
	}
	return bodies
}

func subscriptionUnitClient(t *testing.T, response func(method, path string, body map[string]interface{}) (int, interface{})) (*connectivity.AliyunClient, *subscriptionUnitRecorder) {
	t.Helper()
	recorder := &subscriptionUnitRecorder{response: response}
	return subscriptionUnitHTTPClient(t, http.HandlerFunc(recorder.handle)), recorder
}

// subscriptionUnitHTTPClient starts a local Cms endpoint with the given handler
// so a test can also produce a transport-level failure.
func subscriptionUnitHTTPClient(t *testing.T, handler http.Handler) *connectivity.AliyunClient {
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
	endpoints.Store("cms", endpoint)
	return client
}

func subscriptionUnitResource(t *testing.T, apiClient *connectivity.AliyunClient) fwresource.Resource {
	t.Helper()
	r := cms.NewSubscriptionResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}

func subscriptionUnitSchema(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return schemaResp.Schema, objType
}

type subscriptionUnitUnknown struct{}

func subscriptionUnitValue(t *testing.T, valueType tftypes.Type, raw interface{}) tftypes.Value {
	t.Helper()
	if prepared, ok := raw.(tftypes.Value); ok {
		return prepared
	}
	if _, ok := raw.(subscriptionUnitUnknown); ok {
		return tftypes.NewValue(valueType, tftypes.UnknownValue)
	}
	if raw == nil {
		return tftypes.NewValue(valueType, nil)
	}
	switch {
	case valueType.Is(tftypes.String):
		return tftypes.NewValue(valueType, raw.(string))
	case valueType.Is(tftypes.Bool):
		return tftypes.NewValue(valueType, raw.(bool))
	case valueType.Is(tftypes.Number):
		return tftypes.NewValue(valueType, raw.(float64))
	}
	switch typed := valueType.(type) {
	case tftypes.List:
		items := raw.([]interface{})
		values := make([]tftypes.Value, 0, len(items))
		for _, item := range items {
			values = append(values, subscriptionUnitValue(t, typed.ElementType, item))
		}
		return tftypes.NewValue(valueType, values)
	case tftypes.Object:
		attributes := raw.(map[string]interface{})
		values := make(map[string]tftypes.Value, len(typed.AttributeTypes))
		for name, attributeType := range typed.AttributeTypes {
			attributeRaw, present := attributes[name]
			if !present {
				values[name] = tftypes.NewValue(attributeType, nil)
				continue
			}
			values[name] = subscriptionUnitValue(t, attributeType, attributeRaw)
		}
		return tftypes.NewValue(valueType, values)
	}
	t.Fatalf("unsupported tftypes type %T", valueType)
	return tftypes.Value{}
}

func subscriptionUnitObject(t *testing.T, objType tftypes.Object, attributes map[string]interface{}) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attributeType := range objType.AttributeTypes {
		raw, present := attributes[name]
		if !present {
			values[name] = tftypes.NewValue(attributeType, nil)
			continue
		}
		values[name] = subscriptionUnitValue(t, attributeType, raw)
	}
	return tftypes.NewValue(objType, values)
}

func subscriptionUnitObjectType(t *testing.T, objType tftypes.Object, name string) tftypes.Object {
	t.Helper()
	listType, ok := objType.AttributeTypes[name].(tftypes.List)
	if !ok {
		t.Fatalf("%s is %T, want a list", name, objType.AttributeTypes[name])
	}
	elementType, ok := listType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("%s element is %T, want an object", name, listType.ElementType)
	}
	return elementType
}

func subscriptionUnitStringAttribute(t *testing.T, state tfsdk.State, name string) types.String {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value
}

func TestUnitSubscriptionNotifyStrategyBinding(t *testing.T) {
	t.Run("readImport", func(t *testing.T) {
		apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": map[string]interface{}{
				"subscriptionId":   "sub-1",
				"subscriptionName": "name",
				"workspace":        "ws-1",
				"notifyStrategyId": "policy-1",
			}}
		})
		r := subscriptionUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id":        "sub-1",
			"workspace": "ws-1",
		})
		req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
		}
		if got := subscriptionUnitStringAttribute(t, resp.State, "notify_strategy_id").ValueString(); got != "policy-1" {
			t.Fatalf("notify_strategy_id = %q, want policy-1", got)
		}
	})

	t.Run("unrelatedUpdate", func(t *testing.T) {
		var updated map[string]interface{}
		apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
			if method == http.MethodPut {
				updated = body
				return http.StatusOK, map[string]interface{}{"requestId": "req-1"}
			}
			return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
				"subscriptionId":   "sub-1",
				"subscriptionName": "name",
				"workspace":        "ws-1",
				"description":      "after",
				"notifyStrategyId": "policy-1",
				"enable":           true,
			}}
		})
		r := subscriptionUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id":                 "sub-1",
			"subscription_name":  "name",
			"workspace":          "ws-1",
			"description":        "before",
			"notify_strategy_id": "policy-1",
			"enable":             true,
		})
		planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id":                 "sub-1",
			"subscription_name":  "name",
			"workspace":          "ws-1",
			"description":        "after",
			"notify_strategy_id": subscriptionUnitUnknown{},
			"enable":             true,
		})
		req := fwresource.UpdateRequest{
			Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
			State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
		}
		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Update(context.Background(), req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
		}
		if len(recorder.bodiesFor(http.MethodPut)) != 1 || updated["notifyStrategyId"] != "policy-1" {
			t.Fatalf("update body = %v, want notifyStrategyId preserved", updated)
		}
		if got := subscriptionUnitStringAttribute(t, resp.State, "notify_strategy_id").ValueString(); got != "policy-1" {
			t.Fatalf("state notify_strategy_id = %q, want policy-1", got)
		}
	})
}

func TestUnitSubscriptionTimeoutsSchema(t *testing.T) {
	ctx := context.Background()
	r := cms.NewSubscriptionResource()
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	block, ok := resourceSchema.Blocks["timeouts"].(fwschema.SingleNestedBlock)
	if !ok {
		t.Fatalf("timeouts block has type %T", resourceSchema.Blocks["timeouts"])
	}
	if _, ok := block.CustomType.(timeouts.Type); !ok {
		t.Fatalf("timeouts CustomType = %T, want timeouts.Type", block.CustomType)
	}
	if len(block.Attributes) != 4 {
		t.Fatalf("timeouts has %d attributes, want create/read/update/delete", len(block.Attributes))
	}
	for _, operation := range []string{"create", "read", "update", "delete"} {
		attribute, ok := block.Attributes[operation].(fwschema.StringAttribute)
		if !ok {
			t.Fatalf("timeouts.%s has type %T", operation, block.Attributes[operation])
		}
		for _, testCase := range []struct {
			value     string
			wantError bool
		}{
			{value: "10m"},
			{value: "0s"},
			{value: "-1m"},
			{value: "soon", wantError: true},
		} {
			var validatorResp validator.StringResponse
			for _, attributeValidator := range attribute.Validators {
				attributeValidator.ValidateString(ctx, validator.StringRequest{
					Path:        path.Root("timeouts").AtName(operation),
					ConfigValue: types.StringValue(testCase.value),
				}, &validatorResp)
			}
			if validatorResp.Diagnostics.HasError() != testCase.wantError {
				t.Fatalf("timeouts.%s=%q validation error = %v, want %v", operation, testCase.value, validatorResp.Diagnostics.HasError(), testCase.wantError)
			}
		}
	}

	nullState := tfsdk.State{Schema: resourceSchema, Raw: subscriptionUnitObject(t, objType, map[string]interface{}{
		"id": "sub-1", "workspace": "ws-1",
	})}
	var nullTimeouts timeouts.Value
	if diags := nullState.GetAttribute(ctx, path.Root("timeouts"), &nullTimeouts); diags.HasError() {
		t.Fatalf("decoding null timeouts: %v", diags)
	}
	if !nullTimeouts.IsNull() {
		t.Fatal("legacy null timeouts did not remain null")
	}
	defaultTimeout, diags := nullTimeouts.Create(ctx, 5*time.Minute)
	if diags.HasError() || defaultTimeout != 5*time.Minute {
		t.Fatalf("default create timeout = %s, diagnostics = %v", defaultTimeout, diags)
	}

	configuredState := tfsdk.State{Schema: resourceSchema, Raw: subscriptionUnitObject(t, objType, map[string]interface{}{
		"id": "sub-1", "workspace": "ws-1",
		"timeouts": map[string]interface{}{"create": "10m", "read": "11m", "update": "12m", "delete": "13m"},
	})}
	var configured timeouts.Value
	if diags := configuredState.GetAttribute(ctx, path.Root("timeouts"), &configured); diags.HasError() {
		t.Fatalf("decoding configured timeouts: %v", diags)
	}
	for operation, want := range map[string]time.Duration{"create": 10 * time.Minute, "read": 11 * time.Minute, "update": 12 * time.Minute, "delete": 13 * time.Minute} {
		var got time.Duration
		var timeoutDiags diag.Diagnostics
		switch operation {
		case "create":
			got, timeoutDiags = configured.Create(ctx, 5*time.Minute)
		case "read":
			got, timeoutDiags = configured.Read(ctx, 5*time.Minute)
		case "update":
			got, timeoutDiags = configured.Update(ctx, 5*time.Minute)
		case "delete":
			got, timeoutDiags = configured.Delete(ctx, 5*time.Minute)
		}
		if timeoutDiags.HasError() || got != want {
			t.Fatalf("%s timeout = %s, want %s; diagnostics = %v", operation, got, want, timeoutDiags)
		}
	}
}

func TestUnitSubscriptionReadPreservesTimeouts(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": map[string]interface{}{
			"subscriptionId": "sub-1", "subscriptionName": "name", "workspace": "ws-1",
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id": "sub-1", "subscription_name": "name", "workspace": "ws-1",
		"timeouts": map[string]interface{}{"create": "10m", "read": "11m", "update": "12m", "delete": "13m"},
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	var preserved timeouts.Value
	if diags := resp.State.GetAttribute(context.Background(), path.Root("timeouts"), &preserved); diags.HasError() {
		t.Fatalf("reading preserved timeouts: %v", diags)
	}
	readTimeout, diags := preserved.Read(context.Background(), 5*time.Minute)
	if diags.HasError() || readTimeout != 11*time.Minute {
		t.Fatalf("preserved read timeout = %s, diagnostics = %v", readTimeout, diags)
	}
}

func TestUnitSubscriptionConfiguredTimeoutCancellation(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		time.Sleep(20 * time.Millisecond)
		return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": map[string]interface{}{
			"subscriptionId": "sub-1", "subscriptionName": "name", "workspace": "ws-1",
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id": "sub-1", "subscription_name": "name", "workspace": "ws-1",
		"timeouts": map[string]interface{}{"read": "1ms"},
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the configured 1ms read timeout to cancel the operation")
	}
}

// TestUnitSubscriptionCreateRequestShape proves that a legal zero value is
// sent explicitly and that unset values stay absent on the wire. An empty
// string is not a legal value: it is rejected by validation and reads back as
// null, so it is never part of a request.
func TestUnitSubscriptionCreateRequestShape(t *testing.T) {
	created := map[string]interface{}{}
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			for key, value := range body {
				created[key] = value
			}
			return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
		}
		subscription := map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"workspace":        "ws-1",
			"enable":           false,
			"userId":           "1",
			"subscriptionType": "NORMAL",
			"createTime":       "1",
			"updateTime":       "1",
		}
		for key, value := range created {
			subscription[key] = value
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": subscription}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)

	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                     subscriptionUnitUnknown{},
		"subscription_name":      "zero-values",
		"workspace":              "ws-1",
		"enable":                 false,
		"subscribe_legacy_event": false,
		"filter_setting": []interface{}{
			map[string]interface{}{
				"conditions": []interface{}{
					map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"},
				},
			},
		},
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}

	bodies := recorder.bodiesFor(http.MethodPost)
	if len(bodies) != 1 {
		t.Fatalf("expected exactly one CreateSubscription call, got %v", recorder.requests(http.MethodPost))
	}
	body := bodies[0]
	if got, ok := body["description"]; ok {
		t.Fatalf("an unset description must stay absent from the request, got %v", got)
	}
	if got, ok := body["subscribeLegacyEvent"]; !ok || got != false {
		t.Fatalf("subscribeLegacyEvent must be sent explicitly as false, got %v (present=%t)", got, ok)
	}
	filter, ok := body["filterSetting"].(map[string]interface{})
	if !ok {
		t.Fatalf("filterSetting missing from the request: %v", body)
	}
	if got, ok := filter["expression"]; ok {
		t.Fatalf("an unset expression must stay absent from the request, got %v", got)
	}
	conditions, ok := filter["conditions"].([]interface{})
	if !ok || len(conditions) != 1 {
		t.Fatalf("conditions must carry the configured member, got %v", filter["conditions"])
	}
	condition := conditions[0].(map[string]interface{})
	if condition["field"] != "labels.alertname" || condition["op"] != "EQ" || condition["value"] != "CPU" {
		t.Fatalf("unexpected condition payload: %v", condition)
	}

	if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != testAccSubscriptionCompositeId("ws-1", subscriptionUnitServerId) {
		t.Fatalf("id = %q, want %q", got, testAccSubscriptionCompositeId("ws-1", subscriptionUnitServerId))
	}
	if got := subscriptionUnitStringAttribute(t, resp.State, "region_id").ValueString(); got != "cn-hangzhou" {
		t.Fatalf("region_id = %q, want the provider region", got)
	}
}

// TestUnitSubscriptionCreateKeepsIdentityOnWaitFailure proves that a failure
// after CreateSubscription returned an id still leaves a destroyable state.
func TestUnitSubscriptionCreateKeepsIdentityOnWaitFailure(t *testing.T) {
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
		}
		return http.StatusForbidden, map[string]interface{}{"requestId": "req-2", "Code": "Forbidden", "Message": "denied"}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "identity",
		"workspace":         "ws-1",
		"enable":            true,
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to fail when the first read never succeeds")
	}
	if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != testAccSubscriptionCompositeId("ws-1", subscriptionUnitServerId) {
		t.Fatalf("state id = %q, want the created composite id to be persisted before the failing read", got)
	}
	if got := subscriptionUnitStringAttribute(t, resp.State, "workspace").ValueString(); got != "ws-1" {
		t.Fatalf("state workspace = %q, want ws-1", got)
	}
	if len(recorder.requests(http.MethodGet)) == 0 {
		t.Fatal("no read was recorded")
	}
}

// TestUnitSubscriptionCreateRejectsIdentityConflict proves a response that
// reports another subscription id is an error instead of overwriting the
// identity returned by CreateSubscription.
func TestUnitSubscriptionCreateRejectsIdentityConflict(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
			"subscriptionId":   "another-id",
			"subscriptionName": "identity",
			"workspace":        "ws-1",
			"enable":           true,
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "identity",
		"workspace":         "ws-1",
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to fail when the read reports a different subscription id")
	}
	if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != testAccSubscriptionCompositeId("ws-1", subscriptionUnitServerId) {
		t.Fatalf("state id = %q, want the confirmed composite id %q", got, testAccSubscriptionCompositeId("ws-1", subscriptionUnitServerId))
	}
}

// TestUnitSubscriptionReadFlattensLists proves list attributes rebuild with
// the proper scalar element type instead of nested lists.
func TestUnitSubscriptionReadFlattensLists(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": map[string]interface{}{
			"subscriptionId":   "sub-1",
			"subscriptionName": "name",
			"workspace":        "ws-1",
			"pushingSetting": map[string]interface{}{
				"alertActionIds":   []interface{}{"a1"},
				"restoreActionIds": []interface{}{"a2"},
			},
			"workspaceFilterSetting": map[string]interface{}{
				"workspaceUuids": []interface{}{"w1"},
			},
			"agentConfig": map[string]interface{}{
				"agentUuid": "agent-1",
				"routes": []interface{}{
					map[string]interface{}{
						"channels": []interface{}{
							map[string]interface{}{
								"channelType":        "WEBHOOK",
								"receivers":          []interface{}{"r1"},
								"enabledSubChannels": []interface{}{"EMAIL"},
							},
						},
						"effectTimeRange": map[string]interface{}{
							"dayInWeek": []interface{}{1, 2},
						},
					},
				},
			},
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":        "sub-1",
		"workspace": "ws-1",
		"enable":    true,
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics for valid list values: %v", resp.Diagnostics)
	}

	assertStringList := func(name string, attributePath path.Path, want []string) {
		t.Helper()
		var list types.List
		if diags := resp.State.GetAttribute(context.Background(), attributePath, &list); diags.HasError() {
			t.Fatalf("reading %s: %v", name, diags)
		}
		if list.IsNull() {
			t.Fatalf("%s is null", name)
		}
		elements := list.Elements()
		if len(elements) != len(want) {
			t.Fatalf("%s has %d elements, want %d", name, len(elements), len(want))
		}
		for i, element := range elements {
			value, ok := element.(types.String)
			if !ok {
				t.Fatalf("%s[%d] is %T, want types.String (nested list element type)", name, i, element)
			}
			if value.ValueString() != want[i] {
				t.Fatalf("%s[%d] = %q, want %q", name, i, value.ValueString(), want[i])
			}
		}
	}

	assertStringList("pushing_setting.alert_action_ids",
		path.Root("pushing_setting").AtListIndex(0).AtName("alert_action_ids"), []string{"a1"})
	assertStringList("pushing_setting.restore_action_ids",
		path.Root("pushing_setting").AtListIndex(0).AtName("restore_action_ids"), []string{"a2"})
	assertStringList("workspace_filter_setting.workspace_uuids",
		path.Root("workspace_filter_setting").AtListIndex(0).AtName("workspace_uuids"), []string{"w1"})
	channelPath := path.Root("agent_config").AtListIndex(0).AtName("routes").AtListIndex(0).
		AtName("channels").AtListIndex(0)
	assertStringList("agent_config.routes.channels.receivers", channelPath.AtName("receivers"), []string{"r1"})
	assertStringList("agent_config.routes.channels.enabled_sub_channels", channelPath.AtName("enabled_sub_channels"), []string{"EMAIL"})
}

// TestUnitSubscriptionReadHandlesMissingLists proves an omitted list reads
// back as null without a state diagnostic; this is the empty-list path that
// previously built a list of the wrong element type.
func TestUnitSubscriptionReadHandlesMissingLists(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": map[string]interface{}{
			"subscriptionId":   "sub-1",
			"subscriptionName": "name",
			"workspace":        "ws-1",
			"agentConfig": map[string]interface{}{
				"agentUuid": "agent-1",
				"routes": []interface{}{
					map[string]interface{}{
						"channels": []interface{}{
							map[string]interface{}{"channelType": "WEBHOOK"},
						},
					},
				},
			},
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":        "sub-1",
		"workspace": "ws-1",
		"enable":    true,
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics for missing lists: %v", resp.Diagnostics)
	}

	var receivers types.List
	channelPath := path.Root("agent_config").AtListIndex(0).AtName("routes").AtListIndex(0).
		AtName("channels").AtListIndex(0)
	if diags := resp.State.GetAttribute(context.Background(), channelPath.AtName("receivers"), &receivers); diags.HasError() {
		t.Fatalf("reading receivers: %v", diags)
	}
	if !receivers.IsNull() {
		t.Fatalf("receivers = %v, want null", receivers)
	}
}

// TestUnitSubscriptionReadRejectsNullSubscription proves an off-contract
// null payload keeps state and reports an error instead of deleting the
// resource.
func TestUnitSubscriptionReadRejectsNullSubscription(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": nil}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":        "sub-1",
		"workspace": "ws-1",
		"enable":    true,
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to fail for a null subscription payload")
	}
	if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != "sub-1" {
		t.Fatalf("state id = %q, want the resource to keep its state", got)
	}
}

// TestUnitSubscriptionReadDropsRemovedBlocks proves Refresh no longer hides
// a remote block removal behind the previous state, so Refresh and a bare
// import see the same configuration.
func TestUnitSubscriptionReadDropsRemovedBlocks(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": map[string]interface{}{
			"subscriptionId":   "sub-1",
			"subscriptionName": "name",
			"workspace":        "ws-1",
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	filterType := subscriptionUnitObjectType(t, objType, "filter_setting")
	conditionType := subscriptionUnitObjectType(t, filterType, "conditions")
	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":        "sub-1",
		"workspace": "ws-1",
		"enable":    true,
		"filter_setting": []interface{}{
			map[string]interface{}{
				"relation": "AND",
				"conditions": []interface{}{
					subscriptionUnitObject(t, conditionType, map[string]interface{}{
						"field": "labels.alertname", "op": "EQ", "value": "CPU",
					}),
				},
			},
		},
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}

	var filterSetting types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("filter_setting"), &filterSetting); diags.HasError() {
		t.Fatalf("reading filter_setting: %v", diags)
	}
	if !filterSetting.IsNull() && len(filterSetting.Elements()) != 0 {
		t.Fatalf("filter_setting = %v, want an empty state after the service dropped the block", filterSetting)
	}
}

// TestUnitSubscriptionUpdateEnableOnlySkipsBody proves a toggle-only update
// does not rewrite the subscription body.
func TestUnitSubscriptionUpdateEnableOnlySkipsBody(t *testing.T) {
	cases := map[string]struct {
		fullResponse bool
		wantError    bool
	}{
		// A read that carries the stored configuration and the target switch
		// converges and keeps every confirmed member in state.
		"fullResponse": {fullResponse: true, wantError: false},
		// A response that only carries the name and the switch must not be
		// accepted: accepting it would drop the description and the filter.
		"partialResponse": {fullResponse: false, wantError: true},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			disabled := false
			apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				mu.Lock()
				defer mu.Unlock()
				if method == http.MethodPut {
					disabled = true
					return http.StatusOK, map[string]interface{}{"requestId": "req-1"}
				}
				subscription := map[string]interface{}{
					"subscriptionId":   "sub-1",
					"subscriptionName": "name",
					"workspace":        "ws-1",
					"enable":           !disabled,
				}
				if testCase.fullResponse {
					subscription["description"] = "keep me"
					subscription["filterSetting"] = map[string]interface{}{
						"relation": "AND",
						"conditions": []interface{}{
							map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"},
						},
					}
				}
				return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": subscription}
			})
			r := subscriptionUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			filterType := subscriptionUnitObjectType(t, objType, "filter_setting")
			conditionType := subscriptionUnitObjectType(t, filterType, "conditions")
			attributes := func(enable bool) map[string]interface{} {
				return map[string]interface{}{
					"id":                "sub-1",
					"subscription_name": "name",
					"workspace":         "ws-1",
					"description":       "keep me",
					"enable":            enable,
					"filter_setting": []interface{}{
						subscriptionUnitObject(t, filterType, map[string]interface{}{
							"relation": "AND",
							"conditions": []interface{}{
								subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"}),
							},
						}),
					},
				}
			}
			stateValue := subscriptionUnitObject(t, objType, attributes(true))
			planValue := subscriptionUnitObject(t, objType, attributes(false))

			ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
			defer cancel()
			req := fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
				State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
			}
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Update(ctx, req, resp)

			puts := recorder.requests(http.MethodPut)
			if len(puts) != 1 || !strings.HasSuffix(puts[0], "/disable") {
				t.Fatalf("put requests = %v, want only the disable action", puts)
			}
			if got := subscriptionUnitStringAttribute(t, resp.State, "description").ValueString(); got != "keep me" {
				t.Fatalf("state description = %q, want the confirmed configuration to survive", got)
			}
			if testCase.wantError {
				if !resp.Diagnostics.HasError() {
					t.Fatal("expected Update to fail while the read never returns the stored configuration")
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
			}
		})
	}
}

// TestUnitSubscriptionSubscriptionTypeFollowsAgentConfig proves the computed
// subscription_type is never pinned to the prior state. The Cms contract keeps
// the type out of both write models while agent_config is updatable, so the
// service may answer with a different type than the one in state; the planned
// value must stay unknown and the update must adopt the value the read reports
// instead of failing with an inconsistent planned value.
func TestUnitSubscriptionSubscriptionTypeFollowsAgentConfig(t *testing.T) {
	r := cms.NewSubscriptionResource()
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	typeAttribute, ok := resourceSchema.Attributes["subscription_type"].(fwschema.StringAttribute)
	if !ok {
		t.Fatalf("subscription_type is %T, want fwschema.StringAttribute", resourceSchema.Attributes["subscription_type"])
	}
	if len(typeAttribute.PlanModifiers) != 0 {
		t.Fatalf("subscription_type has %d plan modifiers, want none: the type follows agent_config and must not be copied from the prior state", len(typeAttribute.PlanModifiers))
	}

	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			return http.StatusOK, map[string]interface{}{"requestId": "req-1"}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
			"subscriptionId":   "sub-1",
			"subscriptionName": "name",
			"workspace":        "ws-1",
			"agentConfig": map[string]interface{}{
				"agentUuid": "agent-1",
			},
			"subscriptionType": "AI_AGENT",
		}}
	})
	r = subscriptionUnitResource(t, apiClient)
	resourceSchema, objType = subscriptionUnitSchema(t, r)
	agentType := subscriptionUnitObjectType(t, objType, "agent_config")

	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
		"subscription_type": "NORMAL",
	})
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
		"agent_config": []interface{}{
			subscriptionUnitObject(t, agentType, map[string]interface{}{"agent_uuid": "agent-1"}),
		},
	})

	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}
	if got := subscriptionUnitStringAttribute(t, resp.State, "subscription_type").ValueString(); got != "AI_AGENT" {
		t.Fatalf("state subscription_type = %q, want the value reported by the service", got)
	}
}

// TestUnitSubscriptionUpdateRequiresOrderedConditions proves the update
// waiter compares conditions by position: a stale response with the previous
// order must not converge.
func TestUnitSubscriptionUpdateRequiresOrderedConditions(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			return http.StatusOK, map[string]interface{}{"requestId": "req-1"}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
			"subscriptionId":   "sub-1",
			"subscriptionName": "name",
			"workspace":        "ws-1",
			"filterSetting": map[string]interface{}{
				"expression": "1 and 2",
				"conditions": []interface{}{
					map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"},
					map[string]interface{}{"field": "labels.severity", "op": "IN", "value": "P1,P2"},
				},
			},
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	filterType := subscriptionUnitObjectType(t, objType, "filter_setting")
	conditionType := subscriptionUnitObjectType(t, filterType, "conditions")

	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
		"filter_setting": []interface{}{
			map[string]interface{}{
				"expression": "1 and 2",
				"conditions": []interface{}{
					subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"}),
					subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.severity", "op": "IN", "value": "P1,P2"}),
				},
			},
		},
	})
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
		"filter_setting": []interface{}{
			map[string]interface{}{
				"expression": "1 and 2",
				"conditions": []interface{}{
					subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.severity", "op": "IN", "value": "P1,P2"}),
					subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"}),
				},
			},
		},
	})

	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(ctx, req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Update to fail while the service still returns the previous condition order")
	}
}

// TestUnitSubscriptionUpdateRequiresMemberRemoval proves a same-length
// channel whose removed member is still returned does not converge.
func TestUnitSubscriptionUpdateRequiresMemberRemoval(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			return http.StatusOK, map[string]interface{}{"requestId": "req-1"}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
			"subscriptionId":   "sub-1",
			"subscriptionName": "name",
			"workspace":        "ws-1",
			"agentConfig": map[string]interface{}{
				"agentUuid": "agent-1",
				"routes": []interface{}{
					map[string]interface{}{
						"channels": []interface{}{
							map[string]interface{}{
								"channelType": "WEBHOOK",
								"receivers":   []interface{}{"r1"},
							},
						},
					},
				},
			},
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	agentType := subscriptionUnitObjectType(t, objType, "agent_config")
	routeType := subscriptionUnitObjectType(t, agentType, "routes")
	channelType := subscriptionUnitObjectType(t, routeType, "channels")

	buildAgent := func(withReceivers bool) []interface{} {
		channel := map[string]interface{}{"channel_type": "WEBHOOK"}
		if withReceivers {
			channel["receivers"] = []interface{}{"r1"}
		}
		route := subscriptionUnitObject(t, routeType, map[string]interface{}{
			"channels": []interface{}{subscriptionUnitObject(t, channelType, channel)},
		})
		return []interface{}{
			subscriptionUnitObject(t, agentType, map[string]interface{}{
				"agent_uuid": "agent-1",
				"routes":     []interface{}{route},
			}),
		}
	}

	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
		"agent_config":      buildAgent(true),
	})
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
		"agent_config":      buildAgent(false),
	})

	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(ctx, req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Update to fail while the service still returns the removed receivers")
	}
}

// TestUnitSubscriptionChannelValidation proves the public config validator
// distinguishes unknown, null and empty enabled_sub_channels.
func TestUnitSubscriptionChannelValidation(t *testing.T) {
	r := cms.NewSubscriptionResource()
	configValidators, ok := r.(fwresource.ResourceWithConfigValidators)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigValidators", r)
	}
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	agentType := subscriptionUnitObjectType(t, objType, "agent_config")
	routeType := subscriptionUnitObjectType(t, agentType, "routes")
	channelType := subscriptionUnitObjectType(t, routeType, "channels")

	cases := map[string]struct {
		channel   map[string]interface{}
		wantError bool
	}{
		"contactWithoutSubChannels": {
			channel:   map[string]interface{}{"channel_type": "CONTACT", "receivers": []interface{}{"c1"}},
			wantError: true,
		},
		"contactWithNullSubChannels": {
			channel:   map[string]interface{}{"channel_type": "CONTACT", "enabled_sub_channels": nil},
			wantError: true,
		},
		"groupWithEmptySubChannels": {
			channel:   map[string]interface{}{"channel_type": "GROUP", "enabled_sub_channels": []interface{}{}},
			wantError: true,
		},
		"contactWithUnknownSubChannels": {
			channel:   map[string]interface{}{"channel_type": "CONTACT", "enabled_sub_channels": subscriptionUnitUnknown{}},
			wantError: false,
		},
		"dutyWithSubChannels": {
			channel:   map[string]interface{}{"channel_type": "DUTY", "enabled_sub_channels": []interface{}{"SMS"}},
			wantError: false,
		},
		"webhookWithoutSubChannels": {
			channel:   map[string]interface{}{"channel_type": "WEBHOOK", "receivers": []interface{}{"w1"}},
			wantError: false,
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			channelValue := subscriptionUnitObject(t, channelType, testCase.channel)
			routeValue := subscriptionUnitObject(t, routeType, map[string]interface{}{
				"channels": []interface{}{channelValue},
			})
			configValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"subscription_name": "name",
				"workspace":         "ws-1",
				"agent_config": []interface{}{
					subscriptionUnitObject(t, agentType, map[string]interface{}{
						"agent_uuid": "agent-1",
						"routes":     []interface{}{routeValue},
					}),
				},
			})
			req := fwresource.ValidateConfigRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue}}
			resp := &fwresource.ValidateConfigResponse{}
			for _, validator := range configValidators.ConfigValidators(context.Background()) {
				// Each validator owns its response in the framework; some
				// validators assign the diagnostics, so isolate them here.
				validatorResp := &fwresource.ValidateConfigResponse{}
				validator.ValidateResource(context.Background(), req, validatorResp)
				resp.Diagnostics.Append(validatorResp.Diagnostics...)
			}
			if testCase.wantError {
				if !resp.Diagnostics.HasError() {
					t.Fatal("expected a local validation error for a conditional channel type without enabled_sub_channels")
				}
				if !strings.Contains(fmt.Sprint(resp.Diagnostics), "enabled_sub_channels") {
					t.Fatalf("diagnostics %v do not point at enabled_sub_channels", resp.Diagnostics)
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
		})
	}
}

// TestUnitSubscriptionConditionsLimitMatchesContract proves the conditions
// block accepts the contract maximum of 100 and rejects more. Eleven conditions
// distinguish the current limit from the old, incorrect cap of 10: the API
// allows 11-100 conditions, so a local cap of 10 would reject a legal request.
func TestUnitSubscriptionConditionsLimitMatchesContract(t *testing.T) {
	ctx := context.Background()
	r := cms.NewSubscriptionResource()
	resourceSchema, _ := subscriptionUnitSchema(t, r)
	filterBlock, ok := resourceSchema.Blocks["filter_setting"].(fwschema.ListNestedBlock)
	if !ok {
		t.Fatalf("filter_setting block has type %T", resourceSchema.Blocks["filter_setting"])
	}
	conditionsBlock, ok := filterBlock.NestedObject.Blocks["conditions"].(fwschema.ListNestedBlock)
	if !ok {
		t.Fatalf("conditions block has type %T", filterBlock.NestedObject.Blocks["conditions"])
	}

	conditionAttrTypes := map[string]attr.Type{
		"field": types.StringType,
		"op":    types.StringType,
		"value": types.StringType,
	}
	buildConditions := func(count int) types.List {
		items := make([]attr.Value, 0, count)
		for i := 0; i < count; i++ {
			items = append(items, types.ObjectValueMust(conditionAttrTypes, map[string]attr.Value{
				"field": types.StringValue(fmt.Sprintf("labels.field%d", i)),
				"op":    types.StringValue("EQ"),
				"value": types.StringValue(fmt.Sprintf("value%d", i)),
			}))
		}
		value, diags := types.ListValue(types.ObjectType{AttrTypes: conditionAttrTypes}, items)
		if diags.HasError() {
			t.Fatalf("building %d conditions: %v", count, diags)
		}
		return value
	}

	for _, testCase := range []struct {
		count     int
		wantError bool
	}{
		{count: 11, wantError: false},
		{count: 100, wantError: false},
		{count: 101, wantError: true},
	} {
		var validatorResp validator.ListResponse
		for _, blockValidator := range conditionsBlock.Validators {
			blockValidator.ValidateList(ctx, validator.ListRequest{
				Path:        path.Root("filter_setting").AtListIndex(0).AtName("conditions"),
				ConfigValue: buildConditions(testCase.count),
			}, &validatorResp)
		}
		if validatorResp.Diagnostics.HasError() != testCase.wantError {
			t.Fatalf("%d conditions validation error = %v, want %v (diagnostics: %v)", testCase.count, validatorResp.Diagnostics.HasError(), testCase.wantError, validatorResp.Diagnostics)
		}
	}
}

// TestUnitSubscriptionDescribeRejectsOffContractPayload proves a payload
// that is neither the documented object nor the ResourceNotFound code stays an
// error instead of being read as a deletion.
func TestUnitSubscriptionDescribeRejectsOffContractPayload(t *testing.T) {
	cases := map[string]interface{}{
		"nullPayload":   nil,
		"stringPayload": "not-an-object",
		"numberPayload": 42.0,
	}
	for name, subscription := range cases {
		t.Run(name, func(t *testing.T) {
			apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": subscription}
			})
			_, err := cms.NewSubscriptionService(apiClient).DescribeSubscription(context.Background(), "sub-1", "ws-1")
			if err == nil {
				t.Fatal("expected an error for an off-contract subscription payload")
			}
			if cms.IsSubscriptionNotFound(err) {
				t.Fatal("an off-contract payload must not be reported as a missing resource")
			}
		})
	}
}

// TestUnitSubscriptionDescribeRejectsObjectWithoutName proves a successful
// payload that is empty or has no usable name is rejected instead of being
// flattened into state, while the contract ResourceNotFound still reads as a
// deletion and a normal object still succeeds.
func TestUnitSubscriptionDescribeRejectsObjectWithoutName(t *testing.T) {
	cases := map[string]struct {
		statusCode   int
		subscription interface{}
		wantErr      bool
		wantNotFound bool
	}{
		"emptyObject": {
			statusCode:   http.StatusOK,
			subscription: map[string]interface{}{},
			wantErr:      true,
		},
		"missingName": {
			statusCode:   http.StatusOK,
			subscription: map[string]interface{}{"subscriptionId": "sub-1", "workspace": "ws-1"},
			wantErr:      true,
		},
		"emptyName": {
			statusCode:   http.StatusOK,
			subscription: map[string]interface{}{"subscriptionId": "sub-1", "subscriptionName": ""},
			wantErr:      true,
		},
		"resourceNotFound": {
			statusCode:   http.StatusNotFound,
			subscription: map[string]interface{}{"Code": "ResourceNotFound", "Message": "not found"},
			wantErr:      true,
			wantNotFound: true,
		},
		"normalObject": {
			statusCode:   http.StatusOK,
			subscription: map[string]interface{}{"subscriptionId": "sub-1", "subscriptionName": "name", "workspace": "ws-1"},
			wantErr:      false,
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				if testCase.statusCode != http.StatusOK {
					return testCase.statusCode, testCase.subscription
				}
				return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": testCase.subscription}
			})
			_, err := cms.NewSubscriptionService(apiClient).DescribeSubscription(context.Background(), "sub-1", "ws-1")
			if !testCase.wantErr {
				if err != nil {
					t.Fatalf("unexpected error for a usable object: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected DescribeSubscription to reject the payload")
			}
			if cms.IsSubscriptionNotFound(err) != testCase.wantNotFound {
				t.Fatalf("IsSubscriptionNotFound = %t, want %t (err: %v)", cms.IsSubscriptionNotFound(err), testCase.wantNotFound, err)
			}
		})
	}
}

func TestUnitSubscriptionResourceNotFoundRequires404(t *testing.T) {
	for _, status := range []int{http.StatusFound, http.StatusNotFound} {
		t.Run(fmt.Sprintf("read%d", status), func(t *testing.T) {
			apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				return status, map[string]interface{}{"Code": "ResourceNotFound", "Message": "redirected or absent"}
			})
			r := subscriptionUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"id": "sub-1", "subscription_name": "name", "workspace": "ws-1",
			})
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
			if status == http.StatusFound {
				if !resp.Diagnostics.HasError() {
					t.Fatal("302 ResourceNotFound must remain an error")
				}
				if resp.State.Raw.IsNull() {
					t.Fatal("302 ResourceNotFound removed state")
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("404 ResourceNotFound returned diagnostics: %v", resp.Diagnostics)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatal("404 ResourceNotFound did not remove state")
			}
		})

		t.Run(fmt.Sprintf("delete%d", status), func(t *testing.T) {
			apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				return status, map[string]interface{}{"Code": "ResourceNotFound", "Message": "redirected or absent"}
			})
			r := subscriptionUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"id": "sub-1", "subscription_name": "name", "workspace": "ws-1",
			})
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
			if status == http.StatusFound && !resp.Diagnostics.HasError() {
				t.Fatal("302 ResourceNotFound must not confirm Delete")
			}
			if status == http.StatusNotFound && resp.Diagnostics.HasError() {
				t.Fatalf("404 ResourceNotFound returned diagnostics: %v", resp.Diagnostics)
			}
		})
	}
}

// TestUnitSubscriptionEmptyConfigurationRejected proves an empty block and
// an explicit empty optional string are rejected before a request is built;
// an omitted member is the only way to express "unset".
func TestUnitSubscriptionEmptyConfigurationRejected(t *testing.T) {
	r := cms.NewSubscriptionResource()
	configValidators, ok := r.(fwresource.ResourceWithConfigValidators)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigValidators", r)
	}
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	agentType := subscriptionUnitObjectType(t, objType, "agent_config")
	routeType := subscriptionUnitObjectType(t, agentType, "routes")
	channelType := subscriptionUnitObjectType(t, routeType, "channels")
	windowType := subscriptionUnitObjectType(t, routeType, "effect_time_range")
	filterType := subscriptionUnitObjectType(t, objType, "filter_setting")
	conditionType := subscriptionUnitObjectType(t, filterType, "conditions")

	base := func(extra map[string]interface{}) map[string]interface{} {
		attributes := map[string]interface{}{
			"subscription_name": "name",
			"workspace":         "ws-1",
		}
		for key, value := range extra {
			attributes[key] = value
		}
		return attributes
	}
	agentWith := func(attributes map[string]interface{}) []interface{} {
		return []interface{}{subscriptionUnitObject(t, agentType, attributes)}
	}

	cases := map[string]struct {
		attributes map[string]interface{}
		wantError  bool
	}{
		"emptyFilterSetting": {
			attributes: base(map[string]interface{}{
				"filter_setting": []interface{}{subscriptionUnitObject(t, subscriptionUnitObjectType(t, objType, "filter_setting"), map[string]interface{}{})},
			}),
			wantError: true,
		},
		"emptyPushingSetting": {
			attributes: base(map[string]interface{}{
				"pushing_setting": []interface{}{subscriptionUnitObject(t, subscriptionUnitObjectType(t, objType, "pushing_setting"), map[string]interface{}{})},
			}),
			wantError: true,
		},
		"emptyWorkspaceFilterSetting": {
			attributes: base(map[string]interface{}{
				"workspace_filter_setting": []interface{}{subscriptionUnitObject(t, subscriptionUnitObjectType(t, objType, "workspace_filter_setting"), map[string]interface{}{})},
			}),
			wantError: true,
		},
		"emptyAgentConfig": {
			attributes: base(map[string]interface{}{
				"agent_config": agentWith(map[string]interface{}{}),
			}),
			wantError: true,
		},
		"emptyRoute": {
			attributes: base(map[string]interface{}{
				"agent_config": agentWith(map[string]interface{}{
					"agent_uuid": "agent-1",
					"routes":     []interface{}{subscriptionUnitObject(t, routeType, map[string]interface{}{})},
				}),
			}),
			wantError: true,
		},
		"emptyChannel": {
			attributes: base(map[string]interface{}{
				"agent_config": agentWith(map[string]interface{}{
					"routes": []interface{}{subscriptionUnitObject(t, routeType, map[string]interface{}{
						"channels": []interface{}{subscriptionUnitObject(t, channelType, map[string]interface{}{})},
					})},
				}),
			}),
			wantError: true,
		},
		"emptyEffectTimeRange": {
			attributes: base(map[string]interface{}{
				"agent_config": agentWith(map[string]interface{}{
					"routes": []interface{}{subscriptionUnitObject(t, routeType, map[string]interface{}{
						"effect_time_range": []interface{}{subscriptionUnitObject(t, windowType, map[string]interface{}{})},
					})},
				}),
			}),
			wantError: true,
		},
		"omittedValues": {
			attributes: base(map[string]interface{}{
				"filter_setting": []interface{}{subscriptionUnitObject(t, subscriptionUnitObjectType(t, objType, "filter_setting"), map[string]interface{}{"relation": "AND"})},
			}),
			wantError: false,
		},
		// The service ignores relation when expression is set, so the combination
		// cannot round-trip and is rejected at plan time.
		"expressionWithRelation": {
			attributes: base(map[string]interface{}{
				"filter_setting": []interface{}{subscriptionUnitObject(t, filterType, map[string]interface{}{
					"expression": "1",
					"relation":   "AND",
					"conditions": []interface{}{subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"})},
				})},
			}),
			wantError: true,
		},
		// A complementary pair whose values are only known after apply is not a
		// plan-time conflict: the conflict check waits until both are known.
		"dynamicExpressionAndRelation": {
			attributes: base(map[string]interface{}{
				"filter_setting": []interface{}{subscriptionUnitObject(t, filterType, map[string]interface{}{
					"expression": subscriptionUnitUnknown{},
					"relation":   subscriptionUnitUnknown{},
				})},
			}),
			wantError: false,
		},
		"dynamicRelationWithKnownExpression": {
			attributes: base(map[string]interface{}{
				"filter_setting": []interface{}{subscriptionUnitObject(t, filterType, map[string]interface{}{
					"expression": "1",
					"relation":   subscriptionUnitUnknown{},
				})},
			}),
			wantError: false,
		},
		// A block whose only member is resolved at apply is not empty: a dynamic
		// value must not be mistaken for an omitted one.
		"dynamicFilterSettingExpression": {
			attributes: base(map[string]interface{}{
				"filter_setting": []interface{}{subscriptionUnitObject(t, subscriptionUnitObjectType(t, objType, "filter_setting"), map[string]interface{}{"expression": subscriptionUnitUnknown{}})},
			}),
			wantError: false,
		},
		"dynamicPushingTemplateUuid": {
			attributes: base(map[string]interface{}{
				"pushing_setting": []interface{}{subscriptionUnitObject(t, subscriptionUnitObjectType(t, objType, "pushing_setting"), map[string]interface{}{"template_uuid": subscriptionUnitUnknown{}})},
			}),
			wantError: false,
		},
		"dynamicEffectTimeRangeMember": {
			attributes: base(map[string]interface{}{
				"agent_config": agentWith(map[string]interface{}{
					"routes": []interface{}{subscriptionUnitObject(t, routeType, map[string]interface{}{
						"effect_time_range": []interface{}{subscriptionUnitObject(t, windowType, map[string]interface{}{"start_time_in_minute": subscriptionUnitUnknown{}})},
					})},
				}),
			}),
			wantError: false,
		},
		// A nested collection that is entirely unknown cannot be judged at plan
		// time and must not be rejected.
		"unknownAgentConfig": {
			attributes: base(map[string]interface{}{
				"agent_config": subscriptionUnitUnknown{},
			}),
			wantError: false,
		},
		"unknownRoutes": {
			attributes: base(map[string]interface{}{
				"agent_config": agentWith(map[string]interface{}{
					"agent_uuid": "agent-1",
					"routes":     subscriptionUnitUnknown{},
				}),
			}),
			wantError: false,
		},
		"unknownConditions": {
			attributes: base(map[string]interface{}{
				"filter_setting": []interface{}{subscriptionUnitObject(t, subscriptionUnitObjectType(t, objType, "filter_setting"), map[string]interface{}{
					"conditions": subscriptionUnitUnknown{},
				})},
			}),
			wantError: false,
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			configValue := subscriptionUnitObject(t, objType, testCase.attributes)
			req := fwresource.ValidateConfigRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue}}
			resp := &fwresource.ValidateConfigResponse{}
			for _, validator := range configValidators.ConfigValidators(context.Background()) {
				// Each validator owns its response in the framework; some
				// validators assign the diagnostics, so isolate them here.
				validatorResp := &fwresource.ValidateConfigResponse{}
				validator.ValidateResource(context.Background(), req, validatorResp)
				resp.Diagnostics.Append(validatorResp.Diagnostics...)
			}
			if testCase.wantError {
				if !resp.Diagnostics.HasError() {
					t.Fatal("expected the configuration to be rejected")
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
		})
	}
}

// TestUnitSubscriptionEmptyOptionalStringRejected proves every optional
// string attribute rejects an explicit empty value and accepts both a non-empty
// value and omission.
func TestUnitSubscriptionEmptyOptionalStringRejected(t *testing.T) {
	r := cms.NewSubscriptionResource()
	resourceSchema, _ := subscriptionUnitSchema(t, r)

	nestedBlock := func(blocks map[string]fwschema.Block, name string) fwschema.ListNestedBlock {
		t.Helper()
		block, ok := blocks[name].(fwschema.ListNestedBlock)
		if !ok {
			t.Fatalf("%s is %T, want a list nested block", name, blocks[name])
		}
		return block
	}
	filterBlock := nestedBlock(resourceSchema.Blocks, "filter_setting")
	pushingBlock := nestedBlock(resourceSchema.Blocks, "pushing_setting")
	agentBlock := nestedBlock(resourceSchema.Blocks, "agent_config")
	routeBlock := nestedBlock(agentBlock.NestedObject.Blocks, "routes")
	channelBlock := nestedBlock(routeBlock.NestedObject.Blocks, "channels")
	windowBlock := nestedBlock(routeBlock.NestedObject.Blocks, "effect_time_range")

	stringValidators := func(attributes map[string]fwschema.Attribute, name string) []validator.String {
		t.Helper()
		attribute, ok := attributes[name].(fwschema.StringAttribute)
		if !ok {
			t.Fatalf("%s is %T, want a string attribute", name, attributes[name])
		}
		return attribute.Validators
	}
	channelsPath := path.Root("agent_config").AtListIndex(0).AtName("routes").AtListIndex(0).
		AtName("channels").AtListIndex(0)
	windowsPath := path.Root("agent_config").AtListIndex(0).AtName("routes").AtListIndex(0).
		AtName("effect_time_range").AtListIndex(0)

	cases := map[string]struct {
		path       path.Path
		validators []validator.String
	}{
		"description":    {path.Root("description"), stringValidators(resourceSchema.Attributes, "description")},
		"expression":     {path.Root("filter_setting").AtListIndex(0).AtName("expression"), stringValidators(filterBlock.NestedObject.Attributes, "expression")},
		"templateUuid":   {path.Root("pushing_setting").AtListIndex(0).AtName("template_uuid"), stringValidators(pushingBlock.NestedObject.Attributes, "template_uuid")},
		"responsePlanId": {path.Root("pushing_setting").AtListIndex(0).AtName("response_plan_id"), stringValidators(pushingBlock.NestedObject.Attributes, "response_plan_id")},
		"agentUuid":      {path.Root("agent_config").AtListIndex(0).AtName("agent_uuid"), stringValidators(agentBlock.NestedObject.Attributes, "agent_uuid")},
		"channelType":    {channelsPath.AtName("channel_type"), stringValidators(channelBlock.NestedObject.Attributes, "channel_type")},
		"timeZone":       {windowsPath.AtName("time_zone"), stringValidators(windowBlock.NestedObject.Attributes, "time_zone")},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			if len(testCase.validators) == 0 {
				t.Fatal("the attribute carries no validator")
			}
			rejected := func(value types.String) bool {
				resp := &validator.StringResponse{}
				for _, attributeValidator := range testCase.validators {
					attributeValidator.ValidateString(context.Background(), validator.StringRequest{ConfigValue: value, Path: testCase.path}, resp)
				}
				return resp.Diagnostics.HasError()
			}
			if !rejected(types.StringValue("")) {
				t.Fatal("an explicit empty string must be rejected")
			}
			if rejected(types.StringNull()) {
				t.Fatal("an omitted value must be accepted")
			}
			if rejected(types.StringValue("value")) {
				t.Fatal("a non-empty value must be accepted")
			}
		})
	}
}

// TestUnitSubscriptionUpdateRequiresConvergedEnable proves a combined update
// whose final read confirms the new body but still reports the previous enabled
// switch does not converge.
func TestUnitSubscriptionUpdateRequiresConvergedEnable(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			return http.StatusOK, map[string]interface{}{"requestId": "req"}
		}
		// Every read carries the new body but still reports the previous switch.
		return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": map[string]interface{}{
			"subscriptionId":   "sub-1",
			"subscriptionName": "name",
			"workspace":        "ws-1",
			"description":      "new description",
			"enable":           true,
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)

	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
		"description":       "old description",
		"enable":            true,
	})
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
		"description":       "new description",
		"enable":            false,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(ctx, req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Update to fail while the read still reports the previous enabled switch")
	}
}

// TestUnitSubscriptionCreateCancellationKeepsLateIdentity proves a create
// cancelled while the request is on the wire stops at once: exactly one create
// attempt, no follow-up read and an error. The aborted exchange cannot observe a
// response written after the cancellation, so no id is confirmed here; a
// response received before a later step fails is covered by
// TestUnitSubscriptionCreateKeepsIdentityOnWaitFailure.
func TestUnitSubscriptionCreateCancellationKeepsLateIdentity(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			started <- struct{}{}
			<-release
			return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"subscriptionName": "identity",
			"workspace":        "ws-1",
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "identity",
		"workspace":         "ws-1",
		"enable":            true,
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.Create(ctx, req, resp)
	}()
	<-started
	cancel()
	close(release)
	<-done

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to stop once the operation context is cancelled")
	}
	if posts := len(recorder.requests(http.MethodPost)); posts != 1 {
		t.Fatalf("create requests = %d, want exactly one attempt", posts)
	}
	if gets := len(recorder.requests(http.MethodGet)); gets != 0 {
		t.Fatalf("follow-up reads = %d, want none after cancellation", gets)
	}
	if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != "" {
		t.Fatalf("state id = %q, want no confirmed id after an aborted request", got)
	}
}

func TestUnitSubscriptionImportStateDecodesComponents(t *testing.T) {
	for _, tc := range []struct {
		name          string
		importId      string
		wantWorkspace string
		wantStateId   string
		wantError     bool
	}{
		{name: "ordinary", importId: "ws-1:sub-1", wantWorkspace: "ws-1", wantStateId: "ws-1:sub-1"},
		{name: "encoded colons", importId: "team%3Aprod:sub%3A1", wantWorkspace: "team:prod", wantStateId: "team%3Aprod:sub%3A1"},
		{name: "encoded percent and slash", importId: "team%25prod:sub%2F1", wantWorkspace: "team%prod", wantStateId: "team%25prod:sub%2F1"},
		{name: "invalid escape", importId: "team%ZZ:sub-1", wantError: true},
		{name: "missing component", importId: "team%3Aprod:", wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := cms.NewSubscriptionResource()
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			importer, ok := r.(fwresource.ResourceWithImportState)
			if !ok {
				t.Fatalf("%T does not implement ResourceWithImportState", r)
			}
			resp := fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
			importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: tc.importId}, &resp)
			if resp.Diagnostics.HasError() != tc.wantError {
				t.Fatalf("ImportState diagnostics = %v, wantError = %v", resp.Diagnostics, tc.wantError)
			}
			if tc.wantError {
				return
			}
			if got := subscriptionUnitStringAttribute(t, resp.State, "workspace").ValueString(); got != tc.wantWorkspace {
				t.Fatalf("workspace = %q, want %q", got, tc.wantWorkspace)
			}
			// The state id is the composite import id itself, so the import
			// block regenerated from the state id round-trips.
			if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != tc.wantStateId {
				t.Fatalf("id = %q, want %q", got, tc.wantStateId)
			}
		})
	}
}

// TestUnitSubscriptionImportStateRejectsBareID proves a bare subscription id is
// rejected without any request: GetSubscription answers a call without the
// workspace query with InvalidParameterValue, so the id alone cannot resolve the
// object and the import must carry the workspace explicitly.
func TestUnitSubscriptionImportStateRejectsBareID(t *testing.T) {
	for _, tc := range []struct {
		name     string
		importId string
	}{
		{name: "ordinary", importId: "sub-1"},
		{name: "encoded colon", importId: "sub%3A1"},
		{name: "encoded percent and slash", importId: "sub%25%2F1"},
		{name: "invalid escape", importId: "sub%ZZ1"},
		{name: "empty", importId: ""},
		{name: "workspace only", importId: "ws-1:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"requestId": "req-unexpected", "subscription": map[string]interface{}{
					"subscriptionId": "sub-1", "subscriptionName": "name", "workspace": "ws-1",
				}}
			})
			r := subscriptionUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			importer, ok := r.(fwresource.ResourceWithImportState)
			if !ok {
				t.Fatalf("%T does not implement ResourceWithImportState", r)
			}
			importResp := fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
			importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: tc.importId}, &importResp)
			if !importResp.Diagnostics.HasError() {
				t.Fatal("expected ImportState to reject an id without the workspace component")
			}
			if got := recorder.requests(http.MethodGet); len(got) != 0 {
				t.Fatalf("Import requests = %#v, want none for a rejected id", got)
			}
			diagnostic := fmt.Sprintf("%v", importResp.Diagnostics)
			if !strings.Contains(diagnostic, "workspace") {
				t.Fatalf("ImportState diagnostics = %v, want an explanation that the workspace is required", importResp.Diagnostics)
			}
		})
	}
}

func TestUnitSubscriptionEscapesSubscriptionIDPath(t *testing.T) {
	pathCases := []struct {
		name     string
		id       string
		wantPath string
	}{
		{name: "slash", id: "sub/1", wantPath: "/subscriptions/sub%2F1"},
		{name: "colon", id: "sub:1", wantPath: "/subscriptions/sub%3A1"},
	}

	for _, tc := range pathCases {
		t.Run("read_"+tc.name, func(t *testing.T) {
			apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": map[string]interface{}{
					"subscriptionId": tc.id, "subscriptionName": "name", "workspace": "ws-1",
				}}
			})
			r := subscriptionUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"id": testAccSubscriptionCompositeId("ws-1", tc.id), "subscription_name": "name", "workspace": "ws-1", "enable": true,
			})
			req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Read(context.Background(), req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read diagnostics = %v", resp.Diagnostics)
			}
			if got := recorder.requests(http.MethodGet); len(got) != 1 || got[0] != tc.wantPath {
				t.Fatalf("Read requests = %#v, want exactly one %q", got, tc.wantPath)
			}
		})
	}

	t.Run("compositeImportRead", func(t *testing.T) {
		apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": map[string]interface{}{
				"subscriptionId": "sub:1", "subscriptionName": "name", "workspace": "team:prod",
			}}
		})
		r := subscriptionUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		importer := r.(fwresource.ResourceWithImportState)
		importResp := fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
		importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "team%3Aprod:sub%3A1"}, &importResp)
		if importResp.Diagnostics.HasError() {
			t.Fatalf("ImportState diagnostics = %v", importResp.Diagnostics)
		}
		readResp := &fwresource.ReadResponse{State: importResp.State}
		r.Read(context.Background(), fwresource.ReadRequest{State: importResp.State}, readResp)
		if readResp.Diagnostics.HasError() {
			t.Fatalf("Read diagnostics = %v", readResp.Diagnostics)
		}
		if got := recorder.requests(http.MethodGet); len(got) != 1 || got[0] != "/subscriptions/sub%3A1" {
			t.Fatalf("composite Import Read requests = %#v, want encoded subscription ID", got)
		}
		if got := recorder.requestQueries(http.MethodGet); len(got) != 1 || got[0] != "workspace=team%3Aprod" {
			t.Fatalf("composite Import Read queries = %#v, want encoded workspace", got)
		}
	})

	t.Run("update", func(t *testing.T) {
		apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
			if method == http.MethodPut {
				return http.StatusOK, map[string]interface{}{"requestId": "req-update"}
			}
			return http.StatusOK, map[string]interface{}{"requestId": "req-read", "subscription": map[string]interface{}{
				"subscriptionId": "sub:1", "subscriptionName": "name", "workspace": "ws-1", "description": "after", "enable": true,
			}}
		})
		r := subscriptionUnitResource(t, apiClient)
		resourceSchema, objType := subscriptionUnitSchema(t, r)
		stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id": testAccSubscriptionCompositeId("ws-1", "sub:1"), "subscription_name": "name", "workspace": "ws-1", "description": "before", "enable": true,
		})
		planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
			"id": testAccSubscriptionCompositeId("ws-1", "sub:1"), "subscription_name": "name", "workspace": "ws-1", "description": "after", "enable": true,
		})
		req := fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}, State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Update(context.Background(), req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update diagnostics = %v", resp.Diagnostics)
		}
		if got := recorder.requests(http.MethodPut); len(got) != 1 || got[0] != "/subscriptions/sub%3A1" {
			t.Fatalf("Update requests = %#v, want encoded subscription ID", got)
		}
	})

	for _, tc := range pathCases {
		t.Run("delete_"+tc.name, func(t *testing.T) {
			apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				return http.StatusNoContent, nil
			})
			r := subscriptionUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"id": testAccSubscriptionCompositeId("ws-1", tc.id), "subscription_name": "name", "workspace": "ws-1", "enable": true,
			})
			req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Delete(context.Background(), req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Delete diagnostics = %v", resp.Diagnostics)
			}
			if got := recorder.requests(http.MethodDelete); len(got) != 1 || got[0] != tc.wantPath {
				t.Fatalf("Delete requests = %#v, want exactly one %q", got, tc.wantPath)
			}
		})
	}

	for _, tc := range []struct {
		name   string
		before bool
		after  bool
		suffix string
	}{
		{name: "enable", before: false, after: true, suffix: "enable"},
		{name: "disable", before: true, after: false, suffix: "disable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				if method == http.MethodPut {
					return http.StatusOK, map[string]interface{}{"requestId": "req-switch"}
				}
				return http.StatusOK, map[string]interface{}{"requestId": "req-read", "subscription": map[string]interface{}{
					"subscriptionId": "sub:1", "subscriptionName": "name", "workspace": "ws-1", "enable": tc.after,
				}}
			})
			r := subscriptionUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"id": testAccSubscriptionCompositeId("ws-1", "sub:1"), "subscription_name": "name", "workspace": "ws-1", "enable": tc.before,
			})
			planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"id": testAccSubscriptionCompositeId("ws-1", "sub:1"), "subscription_name": "name", "workspace": "ws-1", "enable": tc.after,
			})
			req := fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}, State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Update(context.Background(), req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("%s diagnostics = %v", tc.name, resp.Diagnostics)
			}
			wantPath := "/subscriptions/sub%3A1/" + tc.suffix
			if got := recorder.requests(http.MethodPut); len(got) != 1 || got[0] != wantPath {
				t.Fatalf("%s requests = %#v, want exactly one %q", tc.name, got, wantPath)
			}
		})
	}
}

// TestUnitSubscriptionCreateCancellationKeepsConfirmedIdentity proves a
// successful response remains authoritative when cancellation races its receipt.
func TestUnitSubscriptionCreateCancellationKeepsConfirmedIdentity(t *testing.T) {
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method != http.MethodPost {
			return http.StatusInternalServerError, map[string]interface{}{"Code": "UnexpectedFollowUp"}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "identity",
		"workspace":         "ws-1",
		"enable":            true,
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	var cancel context.CancelFunc
	trace := &httptrace.ClientTrace{PutIdleConn: func(error) { cancel() }}
	ctx, cancel := context.WithCancel(httptrace.WithClientTrace(context.Background(), trace))
	defer cancel()
	r.Create(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to report cancellation after saving the confirmed identity")
	}
	if posts := len(recorder.requests(http.MethodPost)); posts != 1 {
		t.Fatalf("create requests = %d, want exactly one attempt", posts)
	}
	if gets := len(recorder.requests(http.MethodGet)); gets != 0 {
		t.Fatalf("follow-up reads = %d, want none after cancellation", gets)
	}
	if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != testAccSubscriptionCompositeId("ws-1", subscriptionUnitServerId) {
		t.Fatalf("state id = %q, want confirmed composite id %q", got, testAccSubscriptionCompositeId("ws-1", subscriptionUnitServerId))
	}
}

// TestUnitSubscriptionCreateKeepsIdentityWithUnknownRelation proves a failed
// create of an expression configuration whose computed relation is not planned
// yet returns a state with the confirmed identity and no unknown values.
func TestUnitSubscriptionCreateKeepsIdentityWithUnknownRelation(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
		}
		return http.StatusForbidden, map[string]interface{}{"requestId": "req-2", "Code": "Forbidden", "Message": "denied"}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	filterType := subscriptionUnitObjectType(t, objType, "filter_setting")
	conditionType := subscriptionUnitObjectType(t, filterType, "conditions")

	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "identity",
		"workspace":         "ws-1",
		"filter_setting": []interface{}{
			subscriptionUnitObject(t, filterType, map[string]interface{}{
				"expression": "1",
				"relation":   subscriptionUnitUnknown{},
				"conditions": []interface{}{
					subscriptionUnitObject(t, conditionType, map[string]interface{}{
						"field": "labels.alertname", "op": "EQ", "value": "CPU",
					}),
				},
			}),
		},
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to fail when the first read never succeeds")
	}
	if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != testAccSubscriptionCompositeId("ws-1", subscriptionUnitServerId) {
		t.Fatalf("state id = %q, want the confirmed composite id", got)
	}
	if got := subscriptionUnitStringAttribute(t, resp.State, "workspace").ValueString(); got != "ws-1" {
		t.Fatalf("state workspace = %q, want ws-1", got)
	}
	subscriptionUnitAssertKnown(t, resp.State.Raw, "state")
}

func subscriptionUnitAssertKnown(t *testing.T, value tftypes.Value, at string) {
	t.Helper()
	if value.IsNull() {
		return
	}
	if !value.IsKnown() {
		t.Fatalf("%s is unknown; the failed create must not return unknown nested values", at)
	}
	switch value.Type().(type) {
	case tftypes.Object:
		var attributes map[string]tftypes.Value
		if err := value.As(&attributes); err != nil {
			t.Fatalf("%s: %v", at, err)
		}
		for name, attribute := range attributes {
			subscriptionUnitAssertKnown(t, attribute, at+"."+name)
		}
	case tftypes.List:
		var items []tftypes.Value
		if err := value.As(&items); err != nil {
			t.Fatalf("%s: %v", at, err)
		}
		for index, item := range items {
			subscriptionUnitAssertKnown(t, item, fmt.Sprintf("%s[%d]", at, index))
		}
	}
}

// TestUnitSubscriptionReadUnifiesOmittedListState proves the same response
// produces the same state through Refresh and a bare Import: an omitted or
// empty list reads back as null instead of reusing the previous state.
func TestUnitSubscriptionReadUnifiesOmittedListState(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": map[string]interface{}{
			"subscriptionId":   "sub-1",
			"subscriptionName": "name",
			"workspace":        "ws-1",
			"pushingSetting": map[string]interface{}{
				"templateUuid": "tpl-1",
			},
			"workspaceFilterSetting": map[string]interface{}{
				"workspaceUuids": []interface{}{},
			},
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	pushingType := subscriptionUnitObjectType(t, objType, "pushing_setting")
	workspaceFilterType := subscriptionUnitObjectType(t, objType, "workspace_filter_setting")

	refreshed := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
		"enable":            true,
		"pushing_setting": []interface{}{
			subscriptionUnitObject(t, pushingType, map[string]interface{}{
				"alert_action_ids":   []interface{}{"previous"},
				"restore_action_ids": []interface{}{"previous"},
				"template_uuid":      "tpl-1",
			}),
		},
		"workspace_filter_setting": []interface{}{
			subscriptionUnitObject(t, workspaceFilterType, map[string]interface{}{
				"workspace_uuids": []interface{}{"previous"},
			}),
		},
	})
	imported := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":        "sub-1",
		"workspace": "ws-1",
		"enable":    true,
	})

	read := func(stateValue tftypes.Value) *fwresource.ReadResponse {
		req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
		}
		return resp
	}

	states := map[string]*fwresource.ReadResponse{"refresh": read(refreshed), "import": read(imported)}
	for name, resp := range states {
		for label, attributePath := range map[string]path.Path{
			"pushing_setting.alert_action_ids":         path.Root("pushing_setting").AtListIndex(0).AtName("alert_action_ids"),
			"pushing_setting.restore_action_ids":       path.Root("pushing_setting").AtListIndex(0).AtName("restore_action_ids"),
			"workspace_filter_setting.workspace_uuids": path.Root("workspace_filter_setting").AtListIndex(0).AtName("workspace_uuids"),
		} {
			var list types.List
			if diags := resp.State.GetAttribute(context.Background(), attributePath, &list); diags.HasError() {
				t.Fatalf("%s: reading %s: %v", name, label, diags)
			}
			if !list.IsNull() {
				t.Fatalf("%s: %s = %v, want null for an omitted member", name, label, list)
			}
		}
	}
}

// TestUnitSubscriptionCreateVerifiesConfigurationWithDisable proves the
// initial disable wait requires the requested configuration and the switch
// together: a response that only reports the switch does not converge.
func TestUnitSubscriptionCreateVerifiesConfigurationWithDisable(t *testing.T) {
	cases := map[string]struct {
		keepConfiguration bool
		wantError         bool
	}{
		"switchOnly":  {keepConfiguration: false, wantError: true},
		"fullPayload": {keepConfiguration: true, wantError: false},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			created := map[string]interface{}{}
			disabled := false
			apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				mu.Lock()
				defer mu.Unlock()
				if method == http.MethodPost {
					for key, value := range body {
						created[key] = value
					}
					return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
				}
				if method == http.MethodPut && strings.HasSuffix(path, "/disable") {
					disabled = true
					return http.StatusOK, map[string]interface{}{"requestId": "req-2"}
				}
				subscription := map[string]interface{}{
					"subscriptionId":   subscriptionUnitServerId,
					"subscriptionName": "disable",
					"workspace":        "ws-1",
					"enable":           !disabled,
				}
				// Before the disable the configuration is complete; after it a
				// switch-only response must not be accepted.
				if !disabled || testCase.keepConfiguration {
					for key, value := range created {
						subscription[key] = value
					}
				}
				return http.StatusOK, map[string]interface{}{"requestId": "req-3", "subscription": subscription}
			})
			r := subscriptionUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"id":                subscriptionUnitUnknown{},
				"subscription_name": "disable",
				"workspace":         "ws-1",
				"description":       "keep me",
				"enable":            false,
			})
			ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
			defer cancel()
			req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
			r.Create(ctx, req, resp)

			if len(recorder.requests(http.MethodPut)) == 0 {
				t.Fatal("the disable action was never called")
			}
			if testCase.wantError {
				if !resp.Diagnostics.HasError() {
					t.Fatal("expected Create to fail while the read never confirms the requested configuration")
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
			}
			if got := subscriptionUnitStringAttribute(t, resp.State, "description").ValueString(); got != "keep me" {
				t.Fatalf("state description = %q, want the confirmed configuration", got)
			}
		})
	}
}

// TestUnitSubscriptionCreateStopsAfterCancellationOnRetryableFailure proves
// a retryable failure does not produce another attempt once the operation is
// cancelled: the SDK-level retry is disabled and the provider-level loop
// observes the same context.
func TestUnitSubscriptionCreateStopsAfterCancellationOnRetryableFailure(t *testing.T) {
	attempted := make(chan struct{}, 1)
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			attempted <- struct{}{}
			return http.StatusInternalServerError, map[string]interface{}{"requestId": "req-1", "Code": "InternalError", "Message": "code: 500, internal error"}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2"}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "retryable",
		"workspace":         "ws-1",
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.Create(ctx, req, resp)
	}()
	<-attempted
	cancel()
	<-done

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to stop once the operation context is cancelled")
	}
	if posts := len(recorder.requests(http.MethodPost)); posts != 1 {
		t.Fatalf("create requests = %d, want exactly one attempt after cancellation", posts)
	}
	if gets := len(recorder.requests(http.MethodGet)); gets != 0 {
		t.Fatalf("follow-up reads = %d, want none after cancellation", gets)
	}
}

// TestUnitSubscriptionPushingSettingRequiresOptIn pins the gate that runs
// before the pushing_setting fixtures touch the provider, so an unset TF_ACC
// keeps configure and cloud writes unreachable.
func TestUnitSubscriptionPushingSettingRequiresOptIn(t *testing.T) {
	t.Setenv(resource.EnvTfAcc, "")
	if subscriptionExternalFixturesEnabled() {
		t.Fatal("external fixtures must stay disabled when TF_ACC is not set")
	}
	t.Setenv(resource.EnvTfAcc, "1")
	if !subscriptionExternalFixturesEnabled() {
		t.Fatal("external fixtures must be enabled once TF_ACC is set")
	}
}

// TestUnitSubscriptionRequestCoversExternalFixtures records the request and
// the read-back state for the pushing, workspace-filter and agent blocks. Their
// referenced action, template, response plan and agent objects have no
// Terraform resource, so the wire contract is the evidence for these members.
func TestUnitSubscriptionRequestCoversExternalFixtures(t *testing.T) {
	var mu sync.Mutex
	created := map[string]interface{}{}
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		if method == http.MethodPost {
			for key, value := range body {
				created[key] = value
			}
			return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
		}
		subscription := map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"subscriptionName": "fixtures",
			"workspace":        "ws-1",
			"enable":           true,
			"userId":           "1",
			"subscriptionType": "NORMAL",
			"createTime":       "1",
			"updateTime":       "1",
		}
		for key, value := range created {
			subscription[key] = value
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": subscription}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	pushingType := subscriptionUnitObjectType(t, objType, "pushing_setting")
	workspaceFilterType := subscriptionUnitObjectType(t, objType, "workspace_filter_setting")
	agentType := subscriptionUnitObjectType(t, objType, "agent_config")
	routeType := subscriptionUnitObjectType(t, agentType, "routes")
	channelType := subscriptionUnitObjectType(t, routeType, "channels")
	windowType := subscriptionUnitObjectType(t, routeType, "effect_time_range")

	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "fixtures",
		"workspace":         "ws-1",
		"pushing_setting": []interface{}{
			subscriptionUnitObject(t, pushingType, map[string]interface{}{
				"alert_action_ids":   []interface{}{"action-1"},
				"restore_action_ids": []interface{}{"action-2"},
				"template_uuid":      "template-1",
				"response_plan_id":   "plan-1",
			}),
		},
		"workspace_filter_setting": []interface{}{
			subscriptionUnitObject(t, workspaceFilterType, map[string]interface{}{
				"workspace_uuids": []interface{}{"workspace-uuid-1"},
			}),
		},
		"agent_config": []interface{}{
			subscriptionUnitObject(t, agentType, map[string]interface{}{
				"agent_uuid": "agent-1",
				"routes": []interface{}{
					subscriptionUnitObject(t, routeType, map[string]interface{}{
						"channels": []interface{}{
							subscriptionUnitObject(t, channelType, map[string]interface{}{
								"channel_type":         "WEBHOOK",
								"receivers":            []interface{}{"receiver-1"},
								"enabled_sub_channels": []interface{}{"EMAIL"},
							}),
						},
						"effect_time_range": []interface{}{
							subscriptionUnitObject(t, windowType, map[string]interface{}{
								"time_zone":            "Asia/Shanghai",
								"day_in_week":          []interface{}{float64(1), float64(2)},
								"start_time_in_minute": float64(0),
								"end_time_in_minute":   float64(1439),
							}),
						},
					}),
				},
			}),
		},
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}

	bodies := recorder.bodiesFor(http.MethodPost)
	if len(bodies) != 1 {
		t.Fatalf("expected one CreateSubscription call, got %v", recorder.requests(http.MethodPost))
	}
	body := bodies[0]
	pushing, ok := body["pushingSetting"].(map[string]interface{})
	if !ok || pushing["templateUuid"] != "template-1" || pushing["responsePlanId"] != "plan-1" {
		t.Fatalf("unexpected pushingSetting payload: %v", body["pushingSetting"])
	}
	workspaceFilter, ok := body["workspaceFilterSetting"].(map[string]interface{})
	if !ok || fmt.Sprint(workspaceFilter["workspaceUuids"]) != "[workspace-uuid-1]" {
		t.Fatalf("unexpected workspaceFilterSetting payload: %v", body["workspaceFilterSetting"])
	}
	agent, ok := body["agentConfig"].(map[string]interface{})
	if !ok || agent["agentUuid"] != "agent-1" {
		t.Fatalf("unexpected agentConfig payload: %v", body["agentConfig"])
	}

	stringList := func(attributePath path.Path) []string {
		t.Helper()
		var list types.List
		if diags := resp.State.GetAttribute(context.Background(), attributePath, &list); diags.HasError() {
			t.Fatalf("reading %s: %v", attributePath, diags)
		}
		result := make([]string, 0)
		for _, element := range list.Elements() {
			result = append(result, element.(types.String).ValueString())
		}
		return result
	}
	if got := fmt.Sprint(stringList(path.Root("pushing_setting").AtListIndex(0).AtName("alert_action_ids"))); got != "[action-1]" {
		t.Fatalf("state alert_action_ids = %s, want [action-1]", got)
	}
	if got := fmt.Sprint(stringList(path.Root("workspace_filter_setting").AtListIndex(0).AtName("workspace_uuids"))); got != "[workspace-uuid-1]" {
		t.Fatalf("state workspace_uuids = %s, want [workspace-uuid-1]", got)
	}
	if got := subscriptionUnitStringAttribute(t, resp.State, "subscription_name").ValueString(); got != "fixtures" {
		t.Fatalf("state subscription_name = %q", got)
	}
	channelPath := path.Root("agent_config").AtListIndex(0).AtName("routes").AtListIndex(0).AtName("channels").AtListIndex(0)
	var channelTypeValue types.String
	if diags := resp.State.GetAttribute(context.Background(), channelPath.AtName("channel_type"), &channelTypeValue); diags.HasError() {
		t.Fatalf("reading channel_type: %v", diags)
	}
	if channelTypeValue.ValueString() != "WEBHOOK" {
		t.Fatalf("state channel_type = %q, want WEBHOOK", channelTypeValue.ValueString())
	}
	if got := fmt.Sprint(stringList(channelPath.AtName("enabled_sub_channels"))); got != "[EMAIL]" {
		t.Fatalf("state enabled_sub_channels = %s, want [EMAIL]", got)
	}
}

// TestUnitSubscriptionEmptyOptionalListRejected proves every optional list
// rejects an explicitly empty value and accepts omission, matching the
// documented "omit the argument to unset it" rule.
func TestUnitSubscriptionEmptyOptionalListRejected(t *testing.T) {
	r := cms.NewSubscriptionResource()
	resourceSchema, _ := subscriptionUnitSchema(t, r)

	nestedBlock := func(blocks map[string]fwschema.Block, name string) fwschema.ListNestedBlock {
		t.Helper()
		block, ok := blocks[name].(fwschema.ListNestedBlock)
		if !ok {
			t.Fatalf("%s is %T, want a list nested block", name, blocks[name])
		}
		return block
	}
	pushingBlock := nestedBlock(resourceSchema.Blocks, "pushing_setting")
	workspaceFilterBlock := nestedBlock(resourceSchema.Blocks, "workspace_filter_setting")
	agentBlock := nestedBlock(resourceSchema.Blocks, "agent_config")
	routeBlock := nestedBlock(agentBlock.NestedObject.Blocks, "routes")
	channelBlock := nestedBlock(routeBlock.NestedObject.Blocks, "channels")
	windowBlock := nestedBlock(routeBlock.NestedObject.Blocks, "effect_time_range")

	listValidators := func(attributes map[string]fwschema.Attribute, name string) []validator.List {
		t.Helper()
		attribute, ok := attributes[name].(fwschema.ListAttribute)
		if !ok {
			t.Fatalf("%s is %T, want a list attribute", name, attributes[name])
		}
		return attribute.Validators
	}
	channelsPath := path.Root("agent_config").AtListIndex(0).AtName("routes").AtListIndex(0).AtName("channels").AtListIndex(0)
	cases := map[string]struct {
		validators    []validator.List
		element       attr.Type
		nullMember    attr.Value
		unknownMember attr.Value
	}{
		"alertActionIds":     {listValidators(pushingBlock.NestedObject.Attributes, "alert_action_ids"), types.StringType, types.StringNull(), types.StringUnknown()},
		"restoreActionIds":   {listValidators(pushingBlock.NestedObject.Attributes, "restore_action_ids"), types.StringType, types.StringNull(), types.StringUnknown()},
		"workspaceUuids":     {listValidators(workspaceFilterBlock.NestedObject.Attributes, "workspace_uuids"), types.StringType, types.StringNull(), types.StringUnknown()},
		"receivers":          {listValidators(channelBlock.NestedObject.Attributes, "receivers"), types.StringType, types.StringNull(), types.StringUnknown()},
		"enabledSubChannels": {listValidators(channelBlock.NestedObject.Attributes, "enabled_sub_channels"), types.StringType, types.StringNull(), types.StringUnknown()},
		"dayInWeek":          {listValidators(windowBlock.NestedObject.Attributes, "day_in_week"), types.Int64Type, types.Int64Null(), types.Int64Unknown()},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			if len(testCase.validators) == 0 {
				t.Fatal("the attribute carries no validator")
			}
			rejected := func(value types.List) bool {
				resp := &validator.ListResponse{}
				for _, attributeValidator := range testCase.validators {
					attributeValidator.ValidateList(context.Background(), validator.ListRequest{ConfigValue: value, Path: channelsPath}, resp)
				}
				return resp.Diagnostics.HasError()
			}
			if !rejected(types.ListValueMust(testCase.element, []attr.Value{})) {
				t.Fatal("an explicit empty list must be rejected")
			}
			if rejected(types.ListNull(testCase.element)) {
				t.Fatal("an omitted list must be accepted")
			}
			// A null member satisfies the size validator but is dropped when the
			// request is built, so the wire value would differ from the plan.
			if !rejected(types.ListValueMust(testCase.element, []attr.Value{testCase.nullMember})) {
				t.Fatal("a list whose only member is null must be rejected")
			}
			// A dynamic member is resolved before apply and must be accepted.
			if rejected(types.ListValueMust(testCase.element, []attr.Value{testCase.unknownMember})) {
				t.Fatal("a list with a dynamic member must be accepted")
			}
			if testCase.element == types.StringType {
				if !rejected(types.ListValueMust(testCase.element, []attr.Value{types.StringValue("")})) {
					t.Fatal("an empty string member must be rejected")
				}
				if rejected(types.ListValueMust(testCase.element, []attr.Value{types.StringValue("value")})) {
					t.Fatal("a non-empty member must be accepted")
				}
			}
		})
	}
}

// TestUnitSubscriptionDestroyCheckUsesStructuredSignal proves the destroy
// check only accepts the documented absence code of the object it queried: a
// permission error whose text mentions not-found, an answer for another object
// or free text never counts as a successful deletion.
func TestUnitSubscriptionDestroyCheckUsesStructuredSignal(t *testing.T) {
	if gone, err := dependencyDestroyed(nil, "WorkspaceNotExist"); gone || err != nil {
		t.Fatalf("existing object = (%t, %v), want (false, nil)", gone, err)
	}
	missing := &tea.SDKError{
		StatusCode: tea.Int(http.StatusNotFound),
		Code:       tea.String("WorkspaceNotExist"),
		Message:    tea.String("code: 404, the workspace does not exist"),
	}
	if gone, err := dependencyDestroyed(missing, "WorkspaceNotExist"); !gone || err != nil {
		t.Fatalf("contract absence = (%t, %v), want (true, nil)", gone, err)
	}
	redirect := &tea.SDKError{
		StatusCode: tea.Int(http.StatusFound),
		Code:       tea.String("ResourceNotFound"),
		Message:    tea.String("redirected"),
	}
	if gone, err := dependencyDestroyed(redirect, "ResourceNotFound"); gone || err == nil {
		t.Fatalf("302 ResourceNotFound = (%t, %v), want (false, err)", gone, err)
	}
	forbidden := &tea.SDKError{
		StatusCode: tea.Int(http.StatusForbidden),
		Code:       tea.String("NotFound"),
		Message:    tea.String("code: 403, NotFound: the caller is not authorized"),
	}
	if gone, err := dependencyDestroyed(forbidden, "NotFound"); gone || err == nil {
		t.Fatalf("403 mentioning NotFound = (%t, %v), want (false, err)", gone, err)
	}
	otherObject := &tea.SDKError{
		StatusCode: tea.Int(http.StatusNotFound),
		Code:       tea.String("ProjectNotExist"),
		Message:    tea.String("code: 404, the project does not exist"),
	}
	if gone, err := dependencyDestroyed(otherObject, "WorkspaceNotExist"); gone || err == nil {
		t.Fatalf("absence of another object = (%t, %v), want (false, err)", gone, err)
	}
	textual := fmt.Errorf("the workspace not found because the request was denied")
	if gone, err := dependencyDestroyed(textual, "WorkspaceNotExist"); gone || err == nil {
		t.Fatalf("textual not-found = (%t, %v), want (false, err)", gone, err)
	}

	subscriptionTextual := fmt.Errorf("subscription not found")
	if gone, err := subscriptionDestroyed(subscriptionTextual); gone || err == nil {
		t.Fatalf("textual subscription not-found = (%t, %v), want (false, err)", gone, err)
	}

	// The SLS gateway returns the real HTTP status inside the error payload; a
	// 403 there is a rejection even though the code is the documented one.
	slsForbidden := &tea.SDKError{
		StatusCode: tea.Int(http.StatusOK),
		Code:       tea.String("ProjectNotExist"),
		Data:       tea.String(`{"httpCode":403,"errorCode":"ProjectNotExist","message":"the caller is not authorized"}`),
	}
	if gone, err := dependencyDestroyed(slsForbidden, "ProjectNotExist"); gone || err == nil {
		t.Fatalf("SLS 403 payload = (%t, %v), want (false, err)", gone, err)
	}
	slsMissing := &tea.SDKError{
		StatusCode: tea.Int(http.StatusOK),
		Code:       tea.String("ProjectNotExist"),
		Data:       tea.String(`{"httpCode":404,"errorCode":"ProjectNotExist"}`),
	}
	if gone, err := dependencyDestroyed(slsMissing, "ProjectNotExist"); !gone || err != nil {
		t.Fatalf("SLS 404 payload = (%t, %v), want (true, nil)", gone, err)
	}
	slsRedirect := &tea.SDKError{
		StatusCode: tea.Int(http.StatusOK),
		Code:       tea.String("ProjectNotExist"),
		Data:       tea.String(`{"httpCode":302,"errorCode":"ProjectNotExist"}`),
	}
	if gone, err := dependencyDestroyed(slsRedirect, "ProjectNotExist"); gone || err == nil {
		t.Fatalf("SLS 302 payload = (%t, %v), want (false, err)", gone, err)
	}
	// A transport failure without any status is never a deletion.
	if gone, err := dependencyDestroyed(&tea.SDKError{Code: tea.String("ProjectNotExist")}, "ProjectNotExist"); gone || err == nil {
		t.Fatalf("status-less error = (%t, %v), want (false, err)", gone, err)
	}

	// The workspace lookup after DeleteWorkspace: a 404 whose code is unset
	// (decoded as the literal "<nil>") or literally "<nil>" is the verified
	// post-delete absence answer; a documented code, another status, or a
	// non-SDK error is not.
	deletedNilCode := &tea.SDKError{
		StatusCode: tea.Int(http.StatusNotFound),
		Message:    tea.String("code: 404, request id: req"),
	}
	if !workspaceAbsentAfterDelete(deletedNilCode) {
		t.Fatalf("post-delete 404 without a code = false, want true")
	}
	deletedNilLiteral := &tea.SDKError{
		StatusCode: tea.Int(http.StatusNotFound),
		Code:       tea.String("<nil>"),
		Message:    tea.String("code: 404, request id: req"),
	}
	if !workspaceAbsentAfterDelete(deletedNilLiteral) {
		t.Fatalf("post-delete 404 with code \"<nil>\" = false, want true")
	}
	if workspaceAbsentAfterDelete(missing) {
		t.Fatalf("documented WorkspaceNotExist answer handled as post-delete spelling")
	}
	if workspaceAbsentAfterDelete(otherObject) {
		t.Fatalf("absence of another object handled as post-delete spelling")
	}
	if workspaceAbsentAfterDelete(textual) {
		t.Fatalf("textual error handled as post-delete spelling")
	}
}

// TestUnitSubscriptionReadDropsBlocksWithoutMembers proves a response block
// whose members are all empty is not written to state: keeping it would show a
// block that the configuration does not declare. Refresh and a bare Import see
// the same response and must agree.
func TestUnitSubscriptionReadDropsBlocksWithoutMembers(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"requestId": "req", "subscription": map[string]interface{}{
			"subscriptionId":   "sub-1",
			"subscriptionName": "name",
			"workspace":        "ws-1",
			"filterSetting": map[string]interface{}{
				"expression": "",
				"relation":   "",
				"conditions": []interface{}{},
			},
			"pushingSetting": map[string]interface{}{
				"alertActionIds": []interface{}{},
				"templateUuid":   "",
			},
			"workspaceFilterSetting": map[string]interface{}{
				"workspaceUuids": []interface{}{""},
			},
			"agentConfig": map[string]interface{}{
				"agentUuid": "",
				"routes":    []interface{}{map[string]interface{}{}},
			},
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	pushingType := subscriptionUnitObjectType(t, objType, "pushing_setting")

	refreshed := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
		"enable":            true,
		"pushing_setting": []interface{}{
			subscriptionUnitObject(t, pushingType, map[string]interface{}{
				"alert_action_ids": []interface{}{"previous"},
			}),
		},
	})
	imported := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":        "sub-1",
		"workspace": "ws-1",
		"enable":    true,
	})

	for name, stateValue := range map[string]tftypes.Value{"refresh": refreshed, "import": imported} {
		req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("%s: Read returned diagnostics: %v", name, resp.Diagnostics)
		}
		for _, attribute := range []string{"filter_setting", "pushing_setting", "workspace_filter_setting", "agent_config"} {
			var blocks types.List
			if diags := resp.State.GetAttribute(context.Background(), path.Root(attribute), &blocks); diags.HasError() {
				t.Fatalf("%s: reading %s: %v", name, attribute, diags)
			}
			if !blocks.IsNull() || len(blocks.Elements()) != 0 {
				t.Fatalf("%s: %s = %v, want no block for an empty response object", name, attribute, blocks)
			}
		}
	}
}

// TestUnitSubscriptionReadStopsRetryingAfterCancellation proves a retryable
// read failure does not produce another request once the operation is
// cancelled: the SDK automatic retry is disabled, so no retry can outlive the
// caller's context.
func TestUnitSubscriptionReadStopsRetryingAfterCancellation(t *testing.T) {
	var mu sync.Mutex
	gets := 0
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		mu.Lock()
		gets++
		mu.Unlock()
		return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "code: 500, internal error"}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(ctx, req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to fail while the service keeps returning a retryable error")
	}
	if calls := len(recorder.requests(http.MethodGet)); calls != 1 {
		t.Fatalf("read requests = %d, want exactly one attempt: the cancelled operation must not retry", calls)
	}
	if gets != 1 {
		t.Fatalf("handler calls = %d, want exactly one", gets)
	}
}

func TestUnitSubscriptionCreateRedirectIsUnknownAndNotReplayed(t *testing.T) {
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusFound, map[string]interface{}{"Code": "ResourceNotFound", "Message": "redirected"}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id": subscriptionUnitUnknown{}, "subscription_name": "redirected", "workspace": "ws-1",
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to fail on an unfollowed redirect")
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "server-side result of the write is unknown") {
		t.Fatalf("diagnostics = %v, want unknown write outcome", resp.Diagnostics)
	}
	if posts := len(recorder.bodiesFor(http.MethodPost)); posts != 1 {
		t.Fatalf("Create request count = %d, want exactly one", posts)
	}
}

// TestUnitSubscriptionCreateDoesNotReplayTransportFailure proves a create
// whose response is lost is not sent again: the request may already have
// created the subscription and the API has no idempotency token, so the result
// is reported as unknown instead of producing a second object.
func TestUnitSubscriptionCreateDoesNotReplayTransportFailure(t *testing.T) {
	var mu sync.Mutex
	posts := 0
	apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		posts++
		mu.Unlock()
		// Drop the connection without a response, as if the request had been
		// accepted but its response never reached the client.
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		connection, _, err := hijacker.Hijack()
		if err == nil {
			_ = connection.Close()
		}
	}))
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "lost-response",
		"workspace":         "ws-1",
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	// The deadline is longer than the first retry backoff but far below the
	// five-minute operation timeout, so a regression that replays the POST fails
	// this test quickly instead of waiting for the operation deadline.
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	r.Create(ctx, req, resp)

	mu.Lock()
	defer mu.Unlock()
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to fail when the response is lost")
	}
	if posts != 1 {
		t.Fatalf("create requests = %d, want exactly one: a lost response must not be replayed", posts)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "unknown") {
		t.Fatalf("diagnostics = %v, want the unknown write outcome to be reported", resp.Diagnostics)
	}
}

func TestUnitSubscriptionCreateRejectsPreRequestFailure(t *testing.T) {
	requests := 0
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		requests++
		return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
	})
	t.Setenv("HTTP_PROXY", "://invalid-proxy")
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "not-sent",
		"workspace":         "ws-1",
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to reject the invalid proxy before sending")
	}
	if requests != 0 {
		t.Fatalf("requests = %d, want none for a pre-request configuration failure", requests)
	}
	if strings.Contains(fmt.Sprint(resp.Diagnostics), "unknown") {
		t.Fatalf("diagnostics = %v, a pre-request failure must not report an unknown server write", resp.Diagnostics)
	}
}

// TestUnitSubscriptionUpdateExternalFixtures proves the pushing,
// workspace-filter and agent blocks are written on update and cleared when the
// configuration omits them. Their referenced objects have no Terraform
// resource, so the request and the resulting state are the evidence; the mock
// echoes the last body, which makes the request and the read distinguishable
// from the create payload.
func TestUnitSubscriptionUpdateExternalFixtures(t *testing.T) {
	var mu sync.Mutex
	stored := map[string]interface{}{}
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		if method == http.MethodPut {
			stored = body
			return http.StatusOK, map[string]interface{}{"requestId": "req-1"}
		}
		subscription := map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"subscriptionName": "fixtures",
			"workspace":        "ws-1",
			"enable":           true,
		}
		for key, value := range stored {
			subscription[key] = value
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": subscription}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	pushingType := subscriptionUnitObjectType(t, objType, "pushing_setting")
	workspaceFilterType := subscriptionUnitObjectType(t, objType, "workspace_filter_setting")
	agentType := subscriptionUnitObjectType(t, objType, "agent_config")
	routeType := subscriptionUnitObjectType(t, agentType, "routes")
	channelType := subscriptionUnitObjectType(t, routeType, "channels")
	windowType := subscriptionUnitObjectType(t, routeType, "effect_time_range")

	externalBlocks := func(alertActionId, restoreActionId, workspaceUuid, agentUuid, receiver string) map[string]interface{} {
		return map[string]interface{}{
			"pushing_setting": []interface{}{
				subscriptionUnitObject(t, pushingType, map[string]interface{}{
					"alert_action_ids":   []interface{}{alertActionId},
					"restore_action_ids": []interface{}{restoreActionId},
					"template_uuid":      "template-" + alertActionId,
					"response_plan_id":   "plan-" + alertActionId,
				}),
			},
			"workspace_filter_setting": []interface{}{
				subscriptionUnitObject(t, workspaceFilterType, map[string]interface{}{
					"workspace_uuids": []interface{}{workspaceUuid},
				}),
			},
			"agent_config": []interface{}{
				subscriptionUnitObject(t, agentType, map[string]interface{}{
					"agent_uuid": agentUuid,
					"routes": []interface{}{
						subscriptionUnitObject(t, routeType, map[string]interface{}{
							"channels": []interface{}{
								subscriptionUnitObject(t, channelType, map[string]interface{}{
									"channel_type":         "WEBHOOK",
									"receivers":            []interface{}{receiver},
									"enabled_sub_channels": []interface{}{"EMAIL"},
								}),
							},
							"effect_time_range": []interface{}{
								subscriptionUnitObject(t, windowType, map[string]interface{}{
									"time_zone":            "Asia/Shanghai",
									"day_in_week":          []interface{}{float64(1)},
									"start_time_in_minute": float64(0),
									"end_time_in_minute":   float64(1439),
								}),
							},
						}),
					},
				}),
			},
		}
	}
	attributes := func(extra map[string]interface{}) map[string]interface{} {
		result := map[string]interface{}{
			"id":                subscriptionUnitServerId,
			"subscription_name": "fixtures",
			"workspace":         "ws-1",
		}
		for key, value := range extra {
			result[key] = value
		}
		return result
	}

	// The state carries the values that a previous read returned.
	mu.Lock()
	for key, value := range externalBlocks("alert-1", "restore-1", "workspace-uuid-1", "agent-1", "receiver-1") {
		stored[key] = value
	}
	stored["subscriptionName"] = "fixtures"
	mu.Unlock()
	stateValue := subscriptionUnitObject(t, objType, attributes(externalBlocks("alert-1", "restore-1", "workspace-uuid-1", "agent-1", "receiver-1")))

	update := func(planAttributes map[string]interface{}) *fwresource.UpdateResponse {
		t.Helper()
		planValue := subscriptionUnitObject(t, objType, planAttributes)
		req := fwresource.UpdateRequest{
			Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
			State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
		}
		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Update(context.Background(), req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
		}
		return resp
	}

	updated := update(attributes(externalBlocks("alert-2", "restore-2", "workspace-uuid-2", "agent-2", "receiver-2")))
	putBodies := recorder.bodiesFor(http.MethodPut)
	if len(putBodies) != 1 {
		t.Fatalf("update requests = %d, want one", len(putBodies))
	}
	body := putBodies[0]
	if pushing, ok := body["pushingSetting"].(map[string]interface{}); !ok || fmt.Sprint(pushing["alertActionIds"]) != "[alert-2]" ||
		fmt.Sprint(pushing["restoreActionIds"]) != "[restore-2]" || pushing["templateUuid"] != "template-alert-2" {
		t.Fatalf("unexpected pushingSetting payload: %v", body["pushingSetting"])
	}
	if filter, ok := body["workspaceFilterSetting"].(map[string]interface{}); !ok || fmt.Sprint(filter["workspaceUuids"]) != "[workspace-uuid-2]" {
		t.Fatalf("unexpected workspaceFilterSetting payload: %v", body["workspaceFilterSetting"])
	}
	agent, ok := body["agentConfig"].(map[string]interface{})
	if !ok || agent["agentUuid"] != "agent-2" || !strings.Contains(fmt.Sprint(agent["routes"]), "receiver-2") {
		t.Fatalf("unexpected agentConfig payload: %v", body["agentConfig"])
	}
	if got := subscriptionUnitStringAttribute(t, updated.State, "subscription_name").ValueString(); got != "fixtures" {
		t.Fatalf("state subscription_name = %q", got)
	}
	// The read echoes the last update, so every distinguishable member must be
	// written back: a name-only assertion would accept a response that drops or
	// keeps the previous external references.
	for _, assertion := range []struct {
		attributePath path.Path
		want          string
		description   string
	}{
		{path.Root("pushing_setting").AtListIndex(0).AtName("template_uuid"), "template-alert-2", "pushing_setting.template_uuid"},
		{path.Root("pushing_setting").AtListIndex(0).AtName("response_plan_id"), "plan-alert-2", "pushing_setting.response_plan_id"},
		{path.Root("pushing_setting").AtListIndex(0).AtName("alert_action_ids").AtListIndex(0), "alert-2", "pushing_setting.alert_action_ids[0]"},
		{path.Root("pushing_setting").AtListIndex(0).AtName("restore_action_ids").AtListIndex(0), "restore-2", "pushing_setting.restore_action_ids[0]"},
		{path.Root("workspace_filter_setting").AtListIndex(0).AtName("workspace_uuids").AtListIndex(0), "workspace-uuid-2", "workspace_filter_setting.workspace_uuids[0]"},
		{path.Root("agent_config").AtListIndex(0).AtName("agent_uuid"), "agent-2", "agent_config.agent_uuid"},
		{path.Root("agent_config").AtListIndex(0).AtName("routes").AtListIndex(0).AtName("channels").AtListIndex(0).AtName("receivers").AtListIndex(0), "receiver-2", "agent_config.routes[0].channels[0].receivers[0]"},
		{path.Root("agent_config").AtListIndex(0).AtName("routes").AtListIndex(0).AtName("channels").AtListIndex(0).AtName("enabled_sub_channels").AtListIndex(0), "EMAIL", "agent_config.routes[0].channels[0].enabled_sub_channels[0]"},
	} {
		if got := subscriptionUnitStringAt(t, updated.State, assertion.attributePath); got.ValueString() != assertion.want {
			t.Fatalf("state %s = %q, want %q from the update response", assertion.description, got.ValueString(), assertion.want)
		}
	}

	// Omitting the blocks clears them: the request must not carry them and the
	// read-back state must not keep a block without members.
	cleared := update(attributes(nil))
	clearBodies := recorder.bodiesFor(http.MethodPut)
	if len(clearBodies) != 2 {
		t.Fatalf("update requests = %d, want two", len(clearBodies))
	}
	clearBody := clearBodies[1]
	for _, key := range []string{"pushingSetting", "workspaceFilterSetting", "agentConfig"} {
		if _, exists := clearBody[key]; exists {
			t.Fatalf("clear request still carries %s: %v", key, clearBody[key])
		}
	}
	for _, attribute := range []string{"pushing_setting", "workspace_filter_setting", "agent_config"} {
		var blocks types.List
		if diags := cleared.State.GetAttribute(context.Background(), path.Root(attribute), &blocks); diags.HasError() {
			t.Fatalf("reading %s: %v", attribute, diags)
		}
		if !blocks.IsNull() || len(blocks.Elements()) != 0 {
			t.Fatalf("%s = %v, want no block after clearing", attribute, blocks)
		}
	}
}

// TestUnitSubscriptionCreateToleratesStoredRelationWithExpression proves a
// filter whose relation and expression only resolve at apply time does not
// stall: the request still carries relation (the service keeps the filter only
// when it is present), while the waiter accepts the relation the service
// stores, because the service ignores the requested value for the matching
// logic.
func TestUnitSubscriptionCreateToleratesStoredRelationWithExpression(t *testing.T) {
	var mu sync.Mutex
	var createBody map[string]interface{}
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		if method == http.MethodPost {
			createBody = body
			return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"subscriptionName": "dynamic-filter",
			"workspace":        "ws-1",
			"enable":           true,
			"filterSetting": map[string]interface{}{
				"expression": "1 and 2",
				// The service stores its own relation although expression is set.
				"relation": "AND",
				"conditions": []interface{}{
					map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"},
					map[string]interface{}{"field": "labels.severity", "op": "IN", "value": "P1"},
				},
			},
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	filterType := subscriptionUnitObjectType(t, objType, "filter_setting")
	conditionType := subscriptionUnitObjectType(t, filterType, "conditions")
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "dynamic-filter",
		"workspace":         "ws-1",
		"filter_setting": []interface{}{
			subscriptionUnitObject(t, filterType, map[string]interface{}{
				"expression": "1 and 2",
				"relation":   "OR",
				"conditions": []interface{}{
					subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"}),
					subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.severity", "op": "IN", "value": "P1"}),
				},
			}),
		},
	})
	configValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "dynamic-filter",
		"workspace":         "ws-1",
		"filter_setting": []interface{}{
			subscriptionUnitObject(t, filterType, map[string]interface{}{
				"expression": "1 and 2",
				// The configuration does not set relation; the service stores it and
				// the resolved plan carries that stored value.
				"conditions": []interface{}{
					subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"}),
					subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.severity", "op": "IN", "value": "P1"}),
				},
			}),
		},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req := fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
	}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}

	mu.Lock()
	filter, ok := createBody["filterSetting"].(map[string]interface{})
	mu.Unlock()
	if !ok || filter["expression"] != "1 and 2" || filter["relation"] != "OR" {
		t.Fatalf("unexpected filterSetting payload: %v", filter)
	}
	var relation types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("filter_setting").AtListIndex(0).AtName("relation"), &relation); diags.HasError() {
		t.Fatalf("reading relation: %v", diags)
	}
	if relation.ValueString() != "AND" {
		t.Fatalf("state relation = %q, want the value the service stores", relation.ValueString())
	}
}

// TestUnitSubscriptionCreateDoesNotReplayThrottling proves a throttled create
// is not resent: a throttling rejection does not prove the first attempt was
// never processed, so resending could duplicate the subscription. The write
// outcome is reported as unknown instead of being retried.
func TestUnitSubscriptionCreateDoesNotReplayThrottling(t *testing.T) {
	var mu sync.Mutex
	posts := 0
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		if method == http.MethodPost {
			posts++
			return http.StatusTooManyRequests, map[string]interface{}{"Code": "Throttling", "Message": "code: 429, Throttling"}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"subscriptionName": "throttled",
			"workspace":        "ws-1",
			"enable":           true,
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "throttled",
		"workspace":         "ws-1",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to fail when the service answers 429")
	}
	if calls := len(recorder.requests(http.MethodPost)); calls != 1 {
		t.Fatalf("create requests = %d, want exactly one: a throttling rejection must not be replayed", calls)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "unknown") {
		t.Fatalf("diagnostics = %v, want the unknown write outcome to be reported", resp.Diagnostics)
	}
}

// subscriptionUnitStringAt reads one string value from state at an arbitrary
// path, including a list member or a nested block member.
func subscriptionUnitStringAt(t *testing.T, state tfsdk.State, attributePath path.Path) types.String {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), attributePath, &value); diags.HasError() {
		t.Fatalf("reading state attribute %s: %v", attributePath, diags)
	}
	return value
}

// TestUnitSubscriptionCreateDoesNotReplayThrottling5xx proves a 5xx answer
// whose body mentions throttling is not replayed: a server error may follow a
// request the service already processed, so resending it cannot be proven safe
// and could create a duplicate subscription.
func TestUnitSubscriptionCreateDoesNotReplayThrottling5xx(t *testing.T) {
	var mu sync.Mutex
	posts := 0
	apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		posts++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"requestId": "req-1",
			"Code":      "Throttling",
			"Message":   "code: 503, the request was throttled",
		})
	}))
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "throttling-5xx",
		"workspace":         "ws-1",
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	r.Create(ctx, req, resp)

	mu.Lock()
	defer mu.Unlock()
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to fail when the service answers 503")
	}
	if posts != 1 {
		t.Fatalf("create requests = %d, want exactly one: a 5xx answer must not be replayed", posts)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "unknown") {
		t.Fatalf("diagnostics = %v, want the unknown write outcome to be reported", resp.Diagnostics)
	}
}

// TestUnitSubscriptionCreateReportsKnownRejection proves a definitive 4xx
// rejection is reported as a failure, not as an unknown write outcome, and is
// not resent.
func TestUnitSubscriptionCreateReportsKnownRejection(t *testing.T) {
	var mu sync.Mutex
	posts := 0
	apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		posts++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"requestId": "req-1",
			"Code":      "InvalidParameterValue",
			"Message":   "the workspace does not exist",
		})
	}))
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "rejected",
		"workspace":         "ws-1",
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	r.Create(ctx, req, resp)

	mu.Lock()
	defer mu.Unlock()
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to fail on a rejected request")
	}
	if posts != 1 {
		t.Fatalf("create requests = %d, want exactly one: a definitive rejection must not be resent", posts)
	}
	if strings.Contains(fmt.Sprint(resp.Diagnostics), "unknown") {
		t.Fatalf("diagnostics = %v, want a definitive rejection, not an unknown write outcome", resp.Diagnostics)
	}
}

// TestUnitSubscriptionCreateBoundsSlowResponseByDeadline proves the
// operation deadline reaches the HTTP transport: a server that does not answer
// before the deadline is aborted instead of holding the operation open, and the
// aborted create is not replayed.
func TestUnitSubscriptionCreateBoundsSlowResponseByDeadline(t *testing.T) {
	var mu sync.Mutex
	posts := 0
	release := make(chan struct{})
	apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		posts++
		mu.Unlock()
		select {
		case <-release:
		case <-time.After(5 * time.Second):
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId})
	}))
	defer close(release)

	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "slow",
		"workspace":         "ws-1",
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()

	started := time.Now()
	r.Create(ctx, req, resp)
	elapsed := time.Since(started)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to fail when the response outlives the operation deadline")
	}
	if elapsed > 3*time.Second {
		t.Fatalf("Create returned after %s; the operation deadline must bound the HTTP request", elapsed)
	}
	mu.Lock()
	defer mu.Unlock()
	if posts != 1 {
		t.Fatalf("create requests = %d, want exactly one: an aborted create must not be replayed", posts)
	}
}

// TestUnitSubscriptionCreateConfirmsTargetEnable proves a successful create
// does not accept a read that still omits the enabled switch or still reports it
// as false: the default true and an explicit true both wait for the service to
// report the requested state, and a switch that never converges fails the
// create instead of being written to state.
func TestUnitSubscriptionCreateConfirmsTargetEnable(t *testing.T) {
	cases := map[string]struct {
		planEnable   interface{}
		enableValues []interface{}
		wantError    bool
	}{
		"default-missing-then-enabled": {planEnable: nil, enableValues: []interface{}{nil, true}, wantError: false},
		"explicit-false-then-enabled":  {planEnable: true, enableValues: []interface{}{false, true}, wantError: false},
		"never-confirmed":              {planEnable: true, enableValues: []interface{}{false}, wantError: true},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			gets := 0
			created := map[string]interface{}{}
			apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				mu.Lock()
				defer mu.Unlock()
				if method == http.MethodPost {
					for key, value := range body {
						created[key] = value
					}
					return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
				}
				subscription := map[string]interface{}{
					"subscriptionId":   subscriptionUnitServerId,
					"subscriptionName": "enable",
					"workspace":        "ws-1",
				}
				for key, value := range created {
					subscription[key] = value
				}
				index := gets
				if index >= len(testCase.enableValues) {
					index = len(testCase.enableValues) - 1
				}
				gets++
				// A nil entry omits the switch, as a lagging read does.
				if enable, ok := testCase.enableValues[index].(bool); ok {
					subscription["enable"] = enable
				}
				return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": subscription}
			})

			r := subscriptionUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			plan := map[string]interface{}{
				"id":                subscriptionUnitUnknown{},
				"subscription_name": "enable",
				"workspace":         "ws-1",
			}
			if testCase.planEnable != nil {
				plan["enable"] = testCase.planEnable
			}
			planValue := subscriptionUnitObject(t, objType, plan)
			req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
			// The waiter polls every three seconds, so a converging case needs a
			// deadline that covers one poll; a never-confirmed case only has to
			// survive the first read.
			timeout := 10 * time.Second
			if testCase.wantError {
				timeout = 400 * time.Millisecond
			}
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			r.Create(ctx, req, resp)

			if testCase.wantError {
				if !resp.Diagnostics.HasError() {
					t.Fatal("expected Create to fail while the switch never converges")
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
			}
			if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != testAccSubscriptionCompositeId("ws-1", subscriptionUnitServerId) {
				t.Fatalf("state id = %q, want the created composite id", got)
			}
			if got := subscriptionUnitBoolAttribute(t, resp.State, "enable"); !got.ValueBool() {
				t.Fatalf("state enable = %v, want the confirmed true", got)
			}
			mu.Lock()
			defer mu.Unlock()
			if calls := len(recorder.requests(http.MethodGet)); calls != 2 {
				t.Fatalf("read requests = %d, want the lagging read to be retried until the switch is confirmed", calls)
			}
		})
	}
}

func subscriptionUnitBoolAttribute(t *testing.T, state tfsdk.State, name string) types.Bool {
	t.Helper()
	var value types.Bool
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value
}

// TestUnitSubscriptionCreateDoesNotReplayUnprovenThrottlingCode proves a 4xx
// code that merely contains the word "Throttling" is not a proven
// pre-acceptance rejection, so the non-idempotent create is not replayed.
func TestUnitSubscriptionCreateDoesNotReplayUnprovenThrottlingCode(t *testing.T) {
	var mu sync.Mutex
	posts := 0
	apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		posts++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"RequestId": "req-1",
			"Code":      "GatewayThrottlingLimit",
			"Message":   "the request was throttled",
		})
	}))
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "throttle-like",
		"workspace":         "ws-1",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	mu.Lock()
	defer mu.Unlock()
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to fail on a rejected request")
	}
	if posts != 1 {
		t.Fatalf("create requests = %d, want exactly one: an unproven throttling-looking code must not be replayed", posts)
	}
	if strings.Contains(fmt.Sprint(resp.Diagnostics), "unknown") {
		t.Fatalf("diagnostics = %v, want a definitive rejection", resp.Diagnostics)
	}
}

// TestUnitSubscriptionCreateReportsUnknownOnDecodeFailure proves a success
// status with an undecodable body is reported as an unknown write outcome: the
// service may have created the subscription even though the response was lost.
func TestUnitSubscriptionCreateReportsUnknownOnDecodeFailure(t *testing.T) {
	var mu sync.Mutex
	posts := 0
	apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		posts++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"subscriptionId":`))
	}))
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "truncated",
		"workspace":         "ws-1",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	mu.Lock()
	defer mu.Unlock()
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to fail when the response cannot be decoded")
	}
	if posts != 1 {
		t.Fatalf("create requests = %d, want exactly one", posts)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "unknown") {
		t.Fatalf("diagnostics = %v, want the unknown write outcome to be reported", resp.Diagnostics)
	}
}

// TestUnitSubscriptionCreateRejectsResolvedConflict proves a dynamic pair
// that resolves to expression plus relation is rejected before any request.
func TestUnitSubscriptionCreateRejectsResolvedConflict(t *testing.T) {
	requests := 0
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		requests++
		return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "unexpected request"}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	filterType := subscriptionUnitObjectType(t, objType, "filter_setting")
	conditionType := subscriptionUnitObjectType(t, filterType, "conditions")
	block := func() map[string]interface{} {
		return map[string]interface{}{
			"expression": "1 and 2",
			"relation":   "OR",
			"conditions": []interface{}{
				subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"}),
			},
		}
	}
	attributes := map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "conflict",
		"workspace":         "ws-1",
		"filter_setting":    []interface{}{subscriptionUnitObject(t, filterType, block())},
	}
	value := subscriptionUnitObject(t, objType, attributes)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: value}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: value},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: value},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to reject a resolved expression and relation pair")
	}
	if calls := len(recorder.requests(http.MethodPost)); calls != 0 || requests != 0 {
		t.Fatalf("requests = %d, want zero: an invalid resolved configuration must not reach the service", calls)
	}
}

// TestUnitSubscriptionCreateRejectsResolvedEmptyListMember proves a dynamic
// list member that resolves to an empty string is rejected before any request.
func TestUnitSubscriptionCreateRejectsResolvedEmptyListMember(t *testing.T) {
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "unexpected request"}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	pushingType := subscriptionUnitObjectType(t, objType, "pushing_setting")
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "empty-member",
		"workspace":         "ws-1",
		"pushing_setting": []interface{}{
			subscriptionUnitObject(t, pushingType, map[string]interface{}{
				"alert_action_ids": []interface{}{""},
			}),
		},
	})
	configValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "empty-member",
		"workspace":         "ws-1",
		"pushing_setting": []interface{}{
			subscriptionUnitObject(t, pushingType, map[string]interface{}{
				"alert_action_ids": []interface{}{subscriptionUnitUnknown{}},
			}),
		},
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to reject an empty resolved list member")
	}
	if calls := len(recorder.requests(http.MethodPost)); calls != 0 {
		t.Fatalf("requests = %d, want zero", calls)
	}
}

// TestUnitSubscriptionCreateRejectsResolvedMissingSubChannels proves a
// channel that resolves to CONTACT without enabled_sub_channels is rejected
// before any request.
func TestUnitSubscriptionCreateRejectsResolvedMissingSubChannels(t *testing.T) {
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "unexpected request"}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	agentType := subscriptionUnitObjectType(t, objType, "agent_config")
	routeType := subscriptionUnitObjectType(t, agentType, "routes")
	channelType := subscriptionUnitObjectType(t, routeType, "channels")
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "missing-sub-channels",
		"workspace":         "ws-1",
		"agent_config": []interface{}{
			subscriptionUnitObject(t, agentType, map[string]interface{}{
				"agent_uuid": "agent-1",
				"routes": []interface{}{
					subscriptionUnitObject(t, routeType, map[string]interface{}{
						"channels": []interface{}{
							subscriptionUnitObject(t, channelType, map[string]interface{}{
								"channel_type": "CONTACT",
								"receivers":    []interface{}{"contact-1"},
							}),
						},
					}),
				},
			}),
		},
	})
	configValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "missing-sub-channels",
		"workspace":         "ws-1",
		"agent_config": []interface{}{
			subscriptionUnitObject(t, agentType, map[string]interface{}{
				"agent_uuid": "agent-1",
				"routes": []interface{}{
					subscriptionUnitObject(t, routeType, map[string]interface{}{
						"channels": []interface{}{
							subscriptionUnitObject(t, channelType, map[string]interface{}{
								"channel_type":         "CONTACT",
								"receivers":            []interface{}{"contact-1"},
								"enabled_sub_channels": subscriptionUnitUnknown{},
							}),
						},
					}),
				},
			}),
		},
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to reject CONTACT without enabled_sub_channels")
	}
	if calls := len(recorder.requests(http.MethodPost)); calls != 0 {
		t.Fatalf("requests = %d, want zero", calls)
	}
}

// TestUnitSubscriptionReadRejectsWrongMemberTypes proves a response member
// with the wrong JSON type keeps the current state and reports a diagnostic
// instead of being flattened into an empty default.
func TestUnitSubscriptionReadRejectsWrongMemberTypes(t *testing.T) {
	cases := map[string]map[string]interface{}{
		"enable-string": {
			"subscriptionId": "sub-1", "subscriptionName": "name", "workspace": "ws-1", "enable": "true",
		},
		"alert-action-ids-string": {
			"subscriptionId": "sub-1", "subscriptionName": "name", "workspace": "ws-1", "enable": true,
			"pushingSetting": map[string]interface{}{"alertActionIds": "action-1"},
		},
		"routes-object": {
			"subscriptionId": "sub-1", "subscriptionName": "name", "workspace": "ws-1", "enable": true,
			"agentConfig": map[string]interface{}{"agentUuid": "agent-1", "routes": map[string]interface{}{}},
		},
	}
	for name, subscription := range cases {
		t.Run(name, func(t *testing.T) {
			apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscription": subscription}
			})
			r := subscriptionUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"id": "sub-1", "subscription_name": "name", "workspace": "ws-1",
			})
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("expected Read to reject a member with the wrong type")
			}
			if got := subscriptionUnitStringAttribute(t, resp.State, "id").ValueString(); got != "sub-1" {
				t.Fatalf("state id = %q, want the existing state to be kept", got)
			}
		})
	}
}

// TestUnitSubscriptionReadReflectsOutOfBandLegacyChange proves an out-of-band
// change of subscribe_legacy_event is visible after Refresh.
func TestUnitSubscriptionReadReflectsOutOfBandLegacyChange(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscription": map[string]interface{}{
			"subscriptionId": "sub-1", "subscriptionName": "name", "workspace": "ws-1",
			"enable": true, "subscribeLegacyEvent": true,
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id": "sub-1", "subscription_name": "name", "workspace": "ws-1",
		"subscribe_legacy_event": false,
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	if got := subscriptionUnitBoolAttribute(t, resp.State, "subscribe_legacy_event"); !got.ValueBool() {
		t.Fatalf("state subscribe_legacy_event = %v, want the out-of-band true", got)
	}
}

// TestUnitSubscriptionUpdateKeepsLegacyFlagOnUnrelatedChange proves an update
// that only changes an unrelated field still sends and keeps describe the same
// legacy flag.
func TestUnitSubscriptionUpdateKeepsLegacyFlagOnUnrelatedChange(t *testing.T) {
	var mu sync.Mutex
	var putBody map[string]interface{}
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		if method == http.MethodPut {
			putBody = body
			return http.StatusOK, map[string]interface{}{"requestId": "req-1"}
		}
		subscription := map[string]interface{}{
			"subscriptionId": "sub-1", "subscriptionName": "name", "workspace": "ws-1",
			"enable": true, "subscribeLegacyEvent": true,
		}
		for key, value := range putBody {
			subscription[key] = value
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": subscription}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id": "sub-1", "subscription_name": "name", "workspace": "ws-1",
		"description": "before", "enable": true, "subscribe_legacy_event": true,
	})
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id": "sub-1", "subscription_name": "name", "workspace": "ws-1",
		"description": "after", "enable": true, "subscribe_legacy_event": true,
	})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue},
		State:  tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}
	mu.Lock()
	legacy, present := putBody["subscribeLegacyEvent"]
	mu.Unlock()
	if !present || legacy != true {
		t.Fatalf("request subscribeLegacyEvent = %v (present=%t), want the true legacy flag", legacy, present)
	}
	if got := subscriptionUnitBoolAttribute(t, resp.State, "subscribe_legacy_event"); !got.ValueBool() {
		t.Fatalf("state subscribe_legacy_event = %v, want true", got)
	}
	if calls := len(recorder.requests(http.MethodPut)); calls != 1 {
		t.Fatalf("update requests = %d, want one", calls)
	}
}

// TestUnitSubscriptionUpdateReportsEnableActionFailure proves both switch
// directions surface a failure that points at the action that was called.
func TestUnitSubscriptionUpdateReportsEnableActionFailure(t *testing.T) {
	cases := map[string]struct {
		stateEnable bool
		planEnable  bool
		suffix      string
	}{
		"enable":  {stateEnable: false, planEnable: true, suffix: "/enable"},
		"disable": {stateEnable: true, planEnable: false, suffix: "/disable"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			var putPaths []string
			apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				mu.Lock()
				defer mu.Unlock()
				if method == http.MethodPut {
					putPaths = append(putPaths, path)
					return http.StatusBadRequest, map[string]interface{}{"RequestId": "req-1", "Code": "InvalidParameterValue", "Message": "switch rejected"}
				}
				return http.StatusOK, map[string]interface{}{"requestId": "req-2"}
			})
			r := subscriptionUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"id": "sub-1", "subscription_name": "name", "workspace": "ws-1",
				"enable": testCase.stateEnable,
			})
			planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"id": "sub-1", "subscription_name": "name", "workspace": "ws-1",
				"enable": testCase.planEnable,
			})
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Update(context.Background(), fwresource.UpdateRequest{
				Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
				Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue},
				State:  tfsdk.State{Schema: resourceSchema, Raw: stateValue},
			}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("expected Update to fail when the switch request is rejected")
			}
			if !strings.Contains(fmt.Sprint(resp.Diagnostics), testCase.suffix) {
				t.Fatalf("diagnostics = %v, want the %s action named", resp.Diagnostics, testCase.suffix)
			}
			mu.Lock()
			defer mu.Unlock()
			if len(putPaths) != 1 || !strings.HasSuffix(putPaths[0], testCase.suffix) {
				t.Fatalf("PUT paths = %v, want only the %s action", putPaths, testCase.suffix)
			}
		})
	}
}

// TestUnitSubscriptionCreateAcceptsReorderedUnorderedLists proves a service
// reorder of a list whose order the contract does not define still converges;
// conditions keep positional semantics and are covered separately.
func TestUnitSubscriptionCreateAcceptsReorderedUnorderedLists(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"subscriptionName": "reordered",
			"workspace":        "ws-1",
			"enable":           true,
			// The service returns the action ids in the opposite order.
			"pushingSetting": map[string]interface{}{
				"alertActionIds": []interface{}{"a2", "a1"},
			},
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	pushingType := subscriptionUnitObjectType(t, objType, "pushing_setting")
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "reordered",
		"workspace":         "ws-1",
		"pushing_setting": []interface{}{
			subscriptionUnitObject(t, pushingType, map[string]interface{}{
				"alert_action_ids": []interface{}{"a1", "a2"},
			}),
		},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	// The response order is service-defined; the state must keep the order the
	// configuration planned, otherwise the protocol reports an inconsistent
	// result after apply and every later plan proposes the reorder again.
	var alertIds types.List
	if diags := resp.State.GetAttribute(ctx, path.Root("pushing_setting").AtListIndex(0).AtName("alert_action_ids"), &alertIds); diags.HasError() {
		t.Fatalf("reading created alert_action_ids: %v", diags)
	}
	got := make([]string, 0, len(alertIds.Elements()))
	for _, element := range alertIds.Elements() {
		got = append(got, element.(types.String).ValueString())
	}
	if strings.Join(got, ",") != "a1,a2" {
		t.Fatalf("created alert_action_ids = %v, want the planned order a1,a2", got)
	}
}

// TestUnitSubscriptionReadKeepsReferenceListOrder proves a refresh restores
// the prior state order of an unordered list, so a service-side reorder cannot
// produce a diff on the next plan.
func TestUnitSubscriptionReadKeepsReferenceListOrder(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscription": map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"subscriptionName": "reordered",
			"workspace":        "ws-1",
			"enable":           true,
			"pushingSetting": map[string]interface{}{
				"alertActionIds": []interface{}{"a2", "a1"},
			},
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	pushingType := subscriptionUnitObjectType(t, objType, "pushing_setting")
	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":        subscriptionUnitServerId,
		"workspace": "ws-1",
		"enable":    true,
		"pushing_setting": []interface{}{
			subscriptionUnitObject(t, pushingType, map[string]interface{}{
				"alert_action_ids": []interface{}{"a1", "a2"},
			}),
		},
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	var alertIds types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("pushing_setting").AtListIndex(0).AtName("alert_action_ids"), &alertIds); diags.HasError() {
		t.Fatalf("reading refreshed alert_action_ids: %v", diags)
	}
	got := make([]string, 0, len(alertIds.Elements()))
	for _, element := range alertIds.Elements() {
		got = append(got, element.(types.String).ValueString())
	}
	if strings.Join(got, ",") != "a1,a2" {
		t.Fatalf("refreshed alert_action_ids = %v, want the prior state order a1,a2", got)
	}
}

// TestUnitSubscriptionReadKeepsConfirmedEnableWhenAbsent proves an absent
// enable member keeps the confirmed switch instead of writing null (which would
// make every later plan propose null -> true).
func TestUnitSubscriptionReadKeepsConfirmedEnableWhenAbsent(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscription": map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"subscriptionName": "no-switch",
			"workspace":        "ws-1",
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":        subscriptionUnitServerId,
		"workspace": "ws-1",
		"enable":    false,
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics for an absent switch with a confirmed value: %v", resp.Diagnostics)
	}
	var enable types.Bool
	if diags := resp.State.GetAttribute(context.Background(), path.Root("enable"), &enable); diags.HasError() {
		t.Fatalf("reading enable: %v", diags)
	}
	if enable.IsNull() || enable.ValueBool() {
		t.Fatalf("enable = %v, want the confirmed false kept", enable)
	}
}

// TestUnitSubscriptionReadDefaultsAbsentEnableOnImport proves a read with no
// confirmed switch adopts the documented default when the response omits the
// member, so a valid subscription can still be imported instead of failing.
func TestUnitSubscriptionReadDefaultsAbsentEnableOnImport(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscription": map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"subscriptionName": "no-switch",
			"workspace":        "ws-1",
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":        subscriptionUnitServerId,
		"workspace": "ws-1",
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics for an import without a confirmed switch: %v", resp.Diagnostics)
	}
	var enable types.Bool
	if diags := resp.State.GetAttribute(context.Background(), path.Root("enable"), &enable); diags.HasError() {
		t.Fatalf("reading enable: %v", diags)
	}
	if enable.IsNull() || !enable.ValueBool() {
		t.Fatalf("enable = %v, want the documented default true", enable)
	}
}

// TestUnitSubscriptionCreateDoesNotReplayThrottlingStatus proves a bare 429
// answer is not resent even when the gateway omits the Throttling code: the
// status alone does not prove the first attempt was never processed, so the
// create is not replayed and the outcome is reported as unknown.
func TestUnitSubscriptionCreateDoesNotReplayThrottlingStatus(t *testing.T) {
	var mu sync.Mutex
	posts := 0
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		if method == http.MethodPost {
			posts++
			return http.StatusTooManyRequests, map[string]interface{}{"RequestId": "req-1", "Code": "TooManyRequests", "Message": "the request was rejected"}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-3", "subscription": map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"subscriptionName": "status-throttled",
			"workspace":        "ws-1",
			"enable":           true,
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "status-throttled",
		"workspace":         "ws-1",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to fail when the service answers 429")
	}
	if calls := len(recorder.requests(http.MethodPost)); calls != 1 {
		t.Fatalf("create requests = %d, want exactly one: a bare 429 rejection must not be replayed", calls)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "unknown") {
		t.Fatalf("diagnostics = %v, want the unknown write outcome to be reported", resp.Diagnostics)
	}
}

// TestUnitSubscriptionCreateMatchesSubsetRoutesByBacktracking proves the
// unordered matching backtracks: the simple route is a subset of both response
// routes, so only a one-to-one assignment can accept the reordered response.
func TestUnitSubscriptionCreateMatchesSubsetRoutesByBacktracking(t *testing.T) {
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"subscriptionName": "backtracking",
			"workspace":        "ws-1",
			"enable":           true,
			"agentConfig": map[string]interface{}{
				"agentUuid": "agent-1",
				"routes": []interface{}{
					// The full route comes first, so a greedy match would spend it
					// on the simple request route and leave the full one unmatched.
					map[string]interface{}{
						"channels":        []interface{}{map[string]interface{}{"channelType": "default", "receivers": []interface{}{"r1"}}},
						"effectTimeRange": map[string]interface{}{"timeZone": "UTC", "dayInWeek": []interface{}{1}},
					},
					map[string]interface{}{
						"channels": []interface{}{map[string]interface{}{"channelType": "default", "receivers": []interface{}{"r1"}}},
					},
				},
			},
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	agentType := subscriptionUnitObjectType(t, objType, "agent_config")
	routeType := subscriptionUnitObjectType(t, agentType, "routes")
	channelType := subscriptionUnitObjectType(t, routeType, "channels")
	effectType := subscriptionUnitObjectType(t, routeType, "effect_time_range")

	channel := subscriptionUnitObject(t, channelType, map[string]interface{}{
		"channel_type": "default",
		"receivers":    []interface{}{"r1"},
	})
	simple := subscriptionUnitObject(t, routeType, map[string]interface{}{
		"channels": []interface{}{channel},
	})
	full := subscriptionUnitObject(t, routeType, map[string]interface{}{
		"channels": []interface{}{channel},
		"effect_time_range": []interface{}{
			subscriptionUnitObject(t, effectType, map[string]interface{}{
				"time_zone":   "UTC",
				"day_in_week": []interface{}{float64(1)},
			}),
		},
	})
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "backtracking",
		"workspace":         "ws-1",
		"agent_config": []interface{}{
			subscriptionUnitObject(t, agentType, map[string]interface{}{
				"agent_uuid": "agent-1",
				"routes":     []interface{}{simple, full},
			}),
		},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
}

// TestUnitSubscriptionUpdateClearsRemovedMemberWhenRoutesReorder proves the
// update waiter tracks a removed member by content: the service returns the
// updated route second, so an old-index check would inspect the wrong route and
// wait until the operation deadline.
func TestUnitSubscriptionUpdateClearsRemovedMemberWhenRoutesReorder(t *testing.T) {
	apiClient, recorder := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			return http.StatusOK, map[string]interface{}{"requestId": "req-1"}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
			"subscriptionId":   "sub-1",
			"subscriptionName": "name",
			"workspace":        "ws-1",
			"enable":           true,
			"agentConfig": map[string]interface{}{
				"agentUuid": "agent-1",
				"routes": []interface{}{
					// The unchanged route comes first, the updated route second.
					map[string]interface{}{
						"channels": []interface{}{map[string]interface{}{"channelType": "default", "receivers": []interface{}{"r3", "r4"}}},
					},
					map[string]interface{}{
						"channels": []interface{}{map[string]interface{}{"channelType": "default", "receivers": []interface{}{"r1"}}},
					},
				},
			},
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	agentType := subscriptionUnitObjectType(t, objType, "agent_config")
	routeType := subscriptionUnitObjectType(t, agentType, "routes")
	channelType := subscriptionUnitObjectType(t, routeType, "channels")

	buildRoutes := func(changedReceivers, otherReceivers []interface{}) []interface{} {
		first := subscriptionUnitObject(t, routeType, map[string]interface{}{
			"channels": []interface{}{
				subscriptionUnitObject(t, channelType, map[string]interface{}{
					"channel_type": "default",
					"receivers":    changedReceivers,
				}),
			},
		})
		second := subscriptionUnitObject(t, routeType, map[string]interface{}{
			"channels": []interface{}{
				subscriptionUnitObject(t, channelType, map[string]interface{}{
					"channel_type": "default",
					"receivers":    otherReceivers,
				}),
			},
		})
		return []interface{}{first, second}
	}

	stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
		"enable":            true,
		"agent_config": []interface{}{
			subscriptionUnitObject(t, agentType, map[string]interface{}{
				"agent_uuid": "agent-1",
				"routes":     buildRoutes([]interface{}{"r1", "r2"}, []interface{}{"r3", "r4"}),
			}),
		},
	})
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                "sub-1",
		"subscription_name": "name",
		"workspace":         "ws-1",
		"enable":            true,
		"agent_config": []interface{}{
			subscriptionUnitObject(t, agentType, map[string]interface{}{
				"agent_uuid": "agent-1",
				"routes":     buildRoutes([]interface{}{"r1"}, []interface{}{"r3", "r4"}),
			}),
		},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		for _, body := range recorder.bodiesFor(http.MethodPut) {
			t.Logf("PUT body: %v", body)
		}
		t.Logf("GET requests: %d", len(recorder.requests(http.MethodGet)))
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}
}

// TestUnitSubscriptionCreateSendsRelationDefaultForExpression proves the
// create request carries the documented AND default when the configuration only
// sets expression: the service keeps the filter only when relation is present.
func TestUnitSubscriptionCreateSendsRelationDefaultForExpression(t *testing.T) {
	var mu sync.Mutex
	var createBody map[string]interface{}
	apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		if method == http.MethodPost {
			createBody = body
			return http.StatusOK, map[string]interface{}{"requestId": "req-1", "subscriptionId": subscriptionUnitServerId}
		}
		return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
			"subscriptionId":   subscriptionUnitServerId,
			"subscriptionName": "expression-only",
			"workspace":        "ws-1",
			"enable":           true,
			"filterSetting": map[string]interface{}{
				"expression": "1 and 2",
				"relation":   "AND",
				"conditions": []interface{}{
					map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"},
					map[string]interface{}{"field": "labels.severity", "op": "IN", "value": "P1"},
				},
			},
		}}
	})
	r := subscriptionUnitResource(t, apiClient)
	resourceSchema, objType := subscriptionUnitSchema(t, r)
	filterType := subscriptionUnitObjectType(t, objType, "filter_setting")
	conditionType := subscriptionUnitObjectType(t, filterType, "conditions")
	planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "expression-only",
		"workspace":         "ws-1",
		"filter_setting": []interface{}{
			subscriptionUnitObject(t, filterType, map[string]interface{}{
				"expression": "1 and 2",
				"relation":   subscriptionUnitUnknown{},
				"conditions": []interface{}{
					subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"}),
					subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.severity", "op": "IN", "value": "P1"}),
				},
			}),
		},
	})
	configValue := subscriptionUnitObject(t, objType, map[string]interface{}{
		"id":                subscriptionUnitUnknown{},
		"subscription_name": "expression-only",
		"workspace":         "ws-1",
		"filter_setting": []interface{}{
			subscriptionUnitObject(t, filterType, map[string]interface{}{
				"expression": "1 and 2",
				"conditions": []interface{}{
					subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.alertname", "op": "EQ", "value": "CPU"}),
					subscriptionUnitObject(t, conditionType, map[string]interface{}{"field": "labels.severity", "op": "IN", "value": "P1"}),
				},
			}),
		},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req := fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
	}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	mu.Lock()
	filter, ok := createBody["filterSetting"].(map[string]interface{})
	mu.Unlock()
	if !ok {
		t.Fatalf("create body has no filterSetting: %v", createBody)
	}
	if filter["relation"] != "AND" {
		t.Fatalf("filterSetting = %v, want the documented AND default", filter)
	}
}

// TestUnitSubscriptionDescribeRetriesThrottlingStatus proves the read path
// retries a bare 429 within the same operation context instead of failing:
// the poll continues with another read request.
func TestUnitSubscriptionDescribeRetriesThrottlingStatus(t *testing.T) {
	var mu sync.Mutex
	gets := 0
	apiClient := subscriptionUnitHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		gets++
		count := gets
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if count == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "req-1",
				"Code":      "TooManyRequests",
				"Message":   "the request was rejected",
			})
			return
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
			"subscriptionId":   "sub-1",
			"subscriptionName": "name",
			"workspace":        "ws-1",
		}})
	}))
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	object, err := cms.NewSubscriptionService(apiClient).DescribeSubscription(ctx, "sub-1", "ws-1")
	if err != nil {
		t.Fatalf("DescribeSubscription returned an error after a bare 429: %v", err)
	}
	if object["subscriptionName"] != "name" {
		t.Fatalf("unexpected subscription payload: %v", object)
	}
	mu.Lock()
	defer mu.Unlock()
	if gets != 2 {
		t.Fatalf("read requests = %d, want a retry after the bare 429 rejection", gets)
	}
}

// TestUnitSubscriptionUpdateClearsRemovedActionId proves a removed element of
// an unordered string list is verified by content: the stale response still
// carrying it cannot converge, and the updated response clears the update.
func TestUnitSubscriptionUpdateClearsRemovedActionId(t *testing.T) {
	cases := map[string]struct {
		stale        bool
		wantError    bool
		wantActionId string
	}{
		"updated": {stale: false, wantError: false, wantActionId: "a2"},
		"stale":   {stale: true, wantError: true, wantActionId: "a2"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			apiClient, _ := subscriptionUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				if method == http.MethodPut {
					return http.StatusOK, map[string]interface{}{"requestId": "req-1"}
				}
				actionIds := []interface{}{testCase.wantActionId}
				if testCase.stale {
					actionIds = []interface{}{"a1", "a2"}
				}
				return http.StatusOK, map[string]interface{}{"requestId": "req-2", "subscription": map[string]interface{}{
					"subscriptionId":   "sub-1",
					"subscriptionName": "name",
					"workspace":        "ws-1",
					"enable":           true,
					"pushingSetting": map[string]interface{}{
						"alertActionIds": actionIds,
					},
				}}
			})
			r := subscriptionUnitResource(t, apiClient)
			resourceSchema, objType := subscriptionUnitSchema(t, r)
			pushingType := subscriptionUnitObjectType(t, objType, "pushing_setting")
			stateValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"id":                "sub-1",
				"subscription_name": "name",
				"workspace":         "ws-1",
				"enable":            true,
				"pushing_setting": []interface{}{
					subscriptionUnitObject(t, pushingType, map[string]interface{}{
						"alert_action_ids": []interface{}{"a1", "a2"},
					}),
				},
			})
			planValue := subscriptionUnitObject(t, objType, map[string]interface{}{
				"id":                "sub-1",
				"subscription_name": "name",
				"workspace":         "ws-1",
				"enable":            true,
				"pushing_setting": []interface{}{
					subscriptionUnitObject(t, pushingType, map[string]interface{}{
						"alert_action_ids": []interface{}{"a2"},
					}),
				},
			})
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			req := fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
				State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
			}
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Update(ctx, req, resp)
			if testCase.wantError && !resp.Diagnostics.HasError() {
				t.Fatal("expected Update to fail while the removed action id is still returned")
			}
			if !testCase.wantError && resp.Diagnostics.HasError() {
				t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
			}
		})
	}
}

func testAccCheckEventNotifyPolicyResponsePlanId(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("can't find resource by id: %s", resourceId)
		}
		responsePlanId := rs.Primary.Attributes["response_plan_id"]
		uuid := rs.Primary.Attributes["uuid"]
		if responsePlanId == "" {
			return fmt.Errorf("response_plan_id is not set on %s", resourceId)
		}
		if responsePlanId != uuid {
			return fmt.Errorf("expected response_plan_id %q to equal uuid %q", responsePlanId, uuid)
		}
		parts := strings.SplitN(rs.Primary.ID, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("expected id in the form <uuid>:<workspace>, got %q", rs.Primary.ID)
		}
		if parts[0] != responsePlanId {
			return fmt.Errorf("expected response_plan_id %q to equal the uuid part of id %q", responsePlanId, rs.Primary.ID)
		}
		return nil
	}
}
