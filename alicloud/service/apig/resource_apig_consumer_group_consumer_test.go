package apig_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const apigConsumerGroupConsumerResourceId = "alicloud_apig_consumer_group_consumer.default"

func TestAccAliCloudApigConsumerGroupConsumer_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-cgc-%d", rand)

	var firstId string
	var driftGroupId, driftConsumerId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerGroupConsumerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigConsumerGroupConsumerConfig(name, "default", "default", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigConsumerGroupConsumerResourceId, "id"),
					resource.TestCheckResourceAttrPair(apigConsumerGroupConsumerResourceId, "consumer_group_id", "alicloud_apig_consumer_group.default", "id"),
					resource.TestCheckResourceAttrPair(apigConsumerGroupConsumerResourceId, "consumer_id", "alicloud_apig_consumer.default", "id"),
					resource.TestCheckResourceAttr(apigConsumerGroupConsumerResourceId, "name", fmt.Sprintf("%sconsumer", name)),
					resource.TestCheckResourceAttr(apigConsumerGroupConsumerResourceId, "enable", "false"),
					resource.TestCheckResourceAttrSet(apigConsumerGroupConsumerResourceId, "join_timestamp"),
					testAccApigConsumerGroupConsumerCaptureId(&firstId),
					testAccApigConsumerGroupConsumerCaptureIDPair(&driftGroupId, &driftConsumerId),
				),
			},
			{
				ResourceName:      apigConsumerGroupConsumerResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the member outside Terraform must be visible to the next
				// plan: the refresh drops the resource from state and the plan
				// proposes to create it again instead of reporting an empty plan.
				PreConfig: func() {
					if driftGroupId == "" || driftConsumerId == "" {
						t.Fatal("the binding ids are empty before the out-of-band removal")
					}
					if err := testAccApigConsumerGroupConsumerRemoveMember(driftGroupId, driftConsumerId); err != nil {
						t.Fatalf("removing consumer %s from consumer group %s outside Terraform: %s", driftConsumerId, driftGroupId, err)
					}
					if err := testAccApigConsumerGroupConsumerConfirmMembership(driftGroupId, driftConsumerId, false); err != nil {
						t.Fatalf("confirming the out-of-band removal of consumer %s from consumer group %s: %s", driftConsumerId, driftGroupId, err)
					}
				},
				Config:             testAccApigConsumerGroupConsumerConfig(name, "default", "default", true),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectResourceAction(apigConsumerGroupConsumerResourceId, plancheck.ResourceActionCreate)},
				},
			},
			{
				Config: testAccApigConsumerGroupConsumerConfig(name, "default", "default", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(apigConsumerGroupConsumerResourceId, "consumer_group_id", "alicloud_apig_consumer_group.default", "id"),
					resource.TestCheckResourceAttrPair(apigConsumerGroupConsumerResourceId, "consumer_id", "alicloud_apig_consumer.default", "id"),
					resource.TestCheckResourceAttrSet(apigConsumerGroupConsumerResourceId, "join_timestamp"),
					testAccApigConsumerGroupConsumerAssertIdEqualsFirst(&firstId),
				),
			},
			{
				ResourceName:      apigConsumerGroupConsumerResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Switching consumer_id replaces the membership: the composite id
				// changes to the second consumer and the old membership is gone.
				Config: testAccApigConsumerGroupConsumerConfig(name, "default", "second", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(apigConsumerGroupConsumerResourceId, "consumer_id", "alicloud_apig_consumer.second", "id"),
					testAccApigConsumerGroupConsumerAssertIdChanged(&firstId),
					testAccApigConsumerGroupConsumerAssertAbsentFromGroup("alicloud_apig_consumer_group.default", "alicloud_apig_consumer.default"),
				),
			},
			{
				ResourceName:      apigConsumerGroupConsumerResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Switching consumer_group_id replaces the membership again.
				Config: testAccApigConsumerGroupConsumerConfig(name, "secondGroup", "second", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(apigConsumerGroupConsumerResourceId, "consumer_group_id", "alicloud_apig_consumer_group.secondGroup", "id"),
					resource.TestCheckResourceAttrPair(apigConsumerGroupConsumerResourceId, "consumer_id", "alicloud_apig_consumer.second", "id"),
					testAccApigConsumerGroupConsumerAssertAbsentFromGroup("alicloud_apig_consumer_group.default", "alicloud_apig_consumer.second"),
				),
			},
			{
				ResourceName:      apigConsumerGroupConsumerResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudApigConsumerGroupConsumer_existing covers the membership that
// already exists on the server: a create whose batch-add reports the consumer
// in skippedConsumerIds refuses to take the pre-existing membership over and
// points at terraform import (a lost-response retry that answers skipped lands
// in the same refusal). The membership is then imported with its composite id,
// an apply of the same configuration is a no-op, ImportStateVerify aligns the
// re-imported state, and dropping the binding from the configuration destroys
// only the membership while the parent consumer group and consumer stay.
func TestAccAliCloudApigConsumerGroupConsumer_existing(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-cgc-existing-%d", rand)

	var groupId, consumerId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigConsumerGroupConsumerResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerGroupConsumerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigConsumerGroupConsumerConfig(name, "default", "default", false),
				Check: resource.ComposeTestCheckFunc(
					testAccApigConsumerGroupConsumerCaptureIDPair(&groupId, &consumerId),
					testAccApigConsumerGroupConsumerAssertMembership("alicloud_apig_consumer_group.default", "alicloud_apig_consumer.default", false),
				),
			},
			{
				PreConfig: func() {
					if groupId == "" || consumerId == "" {
						t.Fatal("the consumer group or consumer id is empty before the out-of-band membership")
					}
					if err := testAccApigConsumerGroupConsumerAddMember(groupId, consumerId); err != nil {
						t.Fatalf("adding consumer %s to consumer group %s outside Terraform: %s", consumerId, groupId, err)
					}
					if err := testAccApigConsumerGroupConsumerConfirmMembership(groupId, consumerId, true); err != nil {
						t.Fatalf("confirming the out-of-band membership of consumer %s in consumer group %s: %s", consumerId, groupId, err)
					}
				},
				Config:      testAccApigConsumerGroupConsumerConfig(name, "default", "default", true),
				ExpectError: regexp.MustCompile(`refusing to take over a pre-existing membership`),
			},
			{
				Config:             testAccApigConsumerGroupConsumerConfig(name, "default", "default", true),
				ResourceName:       apigConsumerGroupConsumerResourceId,
				ImportState:        true,
				ImportStateIdFunc:  testAccApigConsumerGroupConsumerImportId(&groupId, &consumerId),
				ImportStatePersist: true,
			},
			{
				Config: testAccApigConsumerGroupConsumerConfig(name, "default", "default", true),
				Check: resource.ComposeTestCheckFunc(
					testAccApigConsumerGroupConsumerAssertBinding(&groupId, &consumerId),
					resource.TestCheckResourceAttr(apigConsumerGroupConsumerResourceId, "name", fmt.Sprintf("%sconsumer", name)),
					resource.TestCheckResourceAttrSet(apigConsumerGroupConsumerResourceId, "join_timestamp"),
				),
			},
			{
				ResourceName:      apigConsumerGroupConsumerResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccApigConsumerGroupConsumerConfig(name, "default", "default", false),
				Check: resource.ComposeTestCheckFunc(
					testAccApigConsumerGroupConsumerAssertMembership("alicloud_apig_consumer_group.default", "alicloud_apig_consumer.default", false),
					testAccApigConsumerGroupConsumerAssertParentsExist("alicloud_apig_consumer_group.default", "alicloud_apig_consumer.default"),
				),
			},
		},
	})
}

func TestAccAliCloudApigConsumerGroupConsumer_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-cgc-full-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigConsumerGroupConsumerResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerGroupConsumerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigConsumerGroupConsumerCompleteConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigConsumerGroupConsumerResourceId, "id"),
					resource.TestCheckResourceAttrPair(apigConsumerGroupConsumerResourceId, "consumer_group_id", "alicloud_apig_consumer_group.default", "id"),
					resource.TestCheckResourceAttrPair(apigConsumerGroupConsumerResourceId, "consumer_id", "alicloud_apig_consumer.default", "id"),
					resource.TestCheckResourceAttr(apigConsumerGroupConsumerResourceId, "name", fmt.Sprintf("%sconsumer", name)),
					resource.TestCheckResourceAttr(apigConsumerGroupConsumerResourceId, "description", "consumer complete for the consumer group consumer test"),
					resource.TestCheckResourceAttr(apigConsumerGroupConsumerResourceId, "enable", "true"),
					resource.TestCheckResourceAttrSet(apigConsumerGroupConsumerResourceId, "join_timestamp"),
					testAccApigConsumerGroupConsumerAssertDeployStatus(),
				),
			},
			{
				ResourceName:      apigConsumerGroupConsumerResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// Only the group grants access to /group-path. Keep the direct grant on a
// separate route so it cannot hide a broken membership or a stale revocation.
func TestAccAliCloudApigConsumerGroupConsumer_e2e(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-apig-cgc-e2e-%d", tfacctest.RandIntRange(10000, 99999))
	const groupRule = "alicloud_apig_consumer_authorization_rule.group"
	stableID := func(address string) resource.TestCheckFunc {
		var first string
		return resource.TestCheckResourceAttrWith(address, "id", func(id string) error {
			if id == "" || (first != "" && id != first) {
				return fmt.Errorf("%s changed across membership updates: first %q, now %q", address, first, id)
			}
			first = id
			return nil
		})
	}
	sameGrant := stableID(groupRule)
	sameConsumer := stableID("alicloud_apig_consumer.default")
	checkAccess := func(member bool) resource.TestCheckFunc {
		want := []int{http.StatusOK}
		if !member {
			// A removed AK/SK member can get 401 on the group route even
			// while the same credentials still work on the direct route.
			want = []int{http.StatusUnauthorized, http.StatusForbidden}
		}
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttrPair(groupRule, "consumer_group_id", "alicloud_apig_consumer_group.default", "id"),
			resource.TestCheckResourceAttr(groupRule, "principal_type", "ConsumerGroup"),
			resource.TestCheckNoResourceAttr(groupRule, "consumer_id"),
			sameGrant,
			sameConsumer,
			testAccApigConsumerGroupConsumerAssertMembership("alicloud_apig_consumer_group.default", "alicloud_apig_consumer.default", member),
			testAccApigConsumerGroupConsumerDataPlaneCheck(t, "group-path", false, http.StatusUnauthorized),
			testAccApigConsumerGroupConsumerDataPlaneCheck(t, "consumer-path", false, http.StatusUnauthorized),
			testAccApigConsumerGroupConsumerDataPlaneCheck(t, "consumer-path", true, http.StatusOK),
			testAccApigConsumerGroupConsumerDataPlaneCheck(t, "group-path", true, want...),
		)
	}
	joined := testAccApigConsumerGroupConsumerE2EConfig(name, true)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             resource.ComposeTestCheckFunc(testAccCheckApigConsumerGroupConsumerDestroy, testAccCheckApigConsumerAuthorizationRuleDestroy),
		Steps: []resource.TestStep{
			{Config: joined, Check: checkAccess(true)},
			{ResourceName: apigConsumerGroupConsumerResourceId, ImportState: true, ImportStateVerify: true},
			{ResourceName: groupRule, ImportState: true, ImportStateVerify: true},
			{Config: testAccApigConsumerGroupConsumerE2EConfig(name, false), Check: checkAccess(false)},
			{Config: joined, Check: checkAccess(true)},
			{ResourceName: apigConsumerGroupConsumerResourceId, ImportState: true, ImportStateVerify: true},
		},
	})
}

func testAccCheckApigConsumerGroupConsumerDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_apig_consumer_group_consumer" {
			continue
		}

		parts := strings.SplitN(rs.Primary.ID, ":", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return fmt.Errorf("invalid consumer group consumer id %q, expected format <consumer_group_id>:<consumer_id>", rs.Primary.ID)
		}
		members, err := testAccApigConsumerGroupConsumerMembers(client, parts[0])
		if err != nil {
			if testAccApigConsumerGroupConsumerExactNotFound(err, "NotFound.ConsumerGroupNotFound", "DatabaseError.RecordNotFound") {
				continue
			}
			return fmt.Errorf("CheckDestroy (ListConsumerGroupConsumers %s): %s", rs.Primary.ID, err)
		}
		if members[parts[1]] {
			return fmt.Errorf("consumer %s is still a member of consumer group %s", parts[1], parts[0])
		}
	}
	return nil
}

func testAccApigConsumerGroupConsumerCaptureId(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigConsumerGroupConsumerResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", apigConsumerGroupConsumerResourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has an empty id", apigConsumerGroupConsumerResourceId)
		}
		*id = rs.Primary.ID
		return nil
	}
}

func testAccApigConsumerGroupConsumerAssertIdEqualsFirst(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigConsumerGroupConsumerResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", apigConsumerGroupConsumerResourceId)
		}
		if rs.Primary.ID != *id {
			return fmt.Errorf("the membership was not created with the same id: expected %s, got %s", *id, rs.Primary.ID)
		}
		return nil
	}
}

func testAccApigConsumerGroupConsumerAssertIdChanged(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigConsumerGroupConsumerResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", apigConsumerGroupConsumerResourceId)
		}
		if rs.Primary.ID == *id {
			return fmt.Errorf("the membership was not replaced: id %s is unchanged", rs.Primary.ID)
		}
		return nil
	}
}

func testAccApigConsumerGroupConsumerAssertAbsentFromGroup(groupResource, consumerResource string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		groupRs, ok := s.RootModule().Resources[groupResource]
		if !ok {
			return fmt.Errorf("resource %s not found in state", groupResource)
		}
		consumerRs, ok := s.RootModule().Resources[consumerResource]
		if !ok {
			return fmt.Errorf("resource %s not found in state", consumerResource)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		members, err := testAccApigConsumerGroupConsumerMembers(client, groupRs.Primary.ID)
		if err != nil {
			return fmt.Errorf("listing the members of consumer group %s: %s", groupRs.Primary.ID, err)
		}
		if members[consumerRs.Primary.ID] {
			return fmt.Errorf("consumer %s is still a member of consumer group %s", consumerRs.Primary.ID, groupRs.Primary.ID)
		}
		return nil
	}
}

func testAccApigConsumerGroupConsumerAssertMembership(groupResource, consumerResource string, want bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		groupRs, ok := s.RootModule().Resources[groupResource]
		if !ok {
			return fmt.Errorf("resource %s not found in state", groupResource)
		}
		consumerRs, ok := s.RootModule().Resources[consumerResource]
		if !ok {
			return fmt.Errorf("resource %s not found in state", consumerResource)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		members, err := testAccApigConsumerGroupConsumerMembers(client, groupRs.Primary.ID)
		if err != nil {
			return fmt.Errorf("listing the members of consumer group %s: %s", groupRs.Primary.ID, err)
		}
		if got := members[consumerRs.Primary.ID]; got != want {
			return fmt.Errorf("membership of consumer %s in consumer group %s is %v, want %v", consumerRs.Primary.ID, groupRs.Primary.ID, got, want)
		}
		return nil
	}
}

// testAccApigConsumerGroupConsumerAssertDeployStatus pins the deploy_status
// enum: the service may report no deployment status for a consumer that has not
// been deployed yet (the attribute is then null), but any reported value must
// be one the contract lists.
func testAccApigConsumerGroupConsumerAssertDeployStatus() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigConsumerGroupConsumerResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", apigConsumerGroupConsumerResourceId)
		}
		status, present := rs.Primary.Attributes["deploy_status"]
		if !present || status == "" {
			return nil
		}
		switch status {
		case "Processing", "Failed", "Success":
			return nil
		}
		return fmt.Errorf("resource %s reports deploy_status %q, want one of Processing, Failed or Success", apigConsumerGroupConsumerResourceId, status)
	}
}

func testAccApigConsumerGroupConsumerAssertParentsExist(groupResource, consumerResource string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		groupRs, ok := s.RootModule().Resources[groupResource]
		if !ok {
			return fmt.Errorf("resource %s not found in state", groupResource)
		}
		consumerRs, ok := s.RootModule().Resources[consumerResource]
		if !ok {
			return fmt.Errorf("resource %s not found in state", consumerResource)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		groupAction := fmt.Sprintf("/v1/consumer-groups/%s", groupRs.Primary.ID)
		groupResponse, err := client.RoaGet("APIG", "2024-03-27", groupAction, map[string]*string{}, nil, nil)
		if err != nil {
			return fmt.Errorf("the consumer group %s did not survive the membership destroy: %s", groupRs.Primary.ID, err)
		}
		if err := testAccApigConsumerGroupConsumerRequireEnvelope(groupResponse, groupAction, "consumerGroupId", groupRs.Primary.ID); err != nil {
			return fmt.Errorf("the consumer group %s did not survive the membership destroy: %s", groupRs.Primary.ID, err)
		}
		consumerAction := fmt.Sprintf("/v1/consumers/%s", consumerRs.Primary.ID)
		consumerResponse, err := client.RoaGet("APIG", "2024-03-27", consumerAction, map[string]*string{}, nil, nil)
		if err != nil {
			return fmt.Errorf("the consumer %s did not survive the membership destroy: %s", consumerRs.Primary.ID, err)
		}
		if err := testAccApigConsumerGroupConsumerRequireEnvelope(consumerResponse, consumerAction, "consumerId", consumerRs.Primary.ID); err != nil {
			return fmt.Errorf("the consumer %s did not survive the membership destroy: %s", consumerRs.Primary.ID, err)
		}
		return nil
	}
}

func testAccApigConsumerGroupConsumerConfirmMembership(groupId, consumerId string, want bool) error {
	client, err := testAccApigConsumerGroupConsumerSharedClient()
	if err != nil {
		return err
	}
	deadline := time.Now().Add(60 * time.Second)
	for {
		members, err := testAccApigConsumerGroupConsumerMembers(client, groupId)
		if err != nil {
			return err
		}
		if members[consumerId] == want {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("membership of consumer %s in consumer group %s is %v, want %v after 60s", consumerId, groupId, members[consumerId], want)
		}
		time.Sleep(2 * time.Second)
	}
}

func testAccApigConsumerGroupConsumerImportId(groupId, consumerId *string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		if *groupId == "" || *consumerId == "" {
			return "", fmt.Errorf("the consumer group or consumer id is empty")
		}
		return fmt.Sprintf("%s:%s", *groupId, *consumerId), nil
	}
}

// testAccApigConsumerGroupConsumerDataPlaneCheck requests a deployed route of
// the gateway with or without the consumer credentials and asserts the status
// code the gateway answers.
func testAccApigConsumerGroupConsumerDataPlaneCheck(t *testing.T, routePath string, withCredential bool, wantStatus ...int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acctest.Provider.Meta().(*client.AliyunClient)

		gatewayRs, ok := s.RootModule().Resources["alicloud_apig_gateway.default"]
		if !ok {
			return fmt.Errorf("resource alicloud_apig_gateway.default not found in state")
		}
		gatewayId := gatewayRs.Primary.ID
		consumerRs, ok := s.RootModule().Resources["alicloud_apig_consumer.default"]
		if !ok {
			return fmt.Errorf("resource alicloud_apig_consumer.default not found in state")
		}
		host, err := testAccApigConsumerGroupConsumerGatewayHost(client, gatewayId)
		if err != nil {
			return err
		}
		url := fmt.Sprintf("http://%s/%s", host, strings.TrimPrefix(routePath, "/"))

		ak := consumerRs.Primary.Attributes["ak_sk_identity_configs.0.ak"]
		sk := consumerRs.Primary.Attributes["ak_sk_identity_configs.0.sk"]
		if withCredential && (ak == "" || sk == "") {
			return fmt.Errorf("consumer %s carries no signing credentials", consumerRs.Primary.ID)
		}
		// A route, grant or membership change may still be propagating. Re-sign
		// each attempt and never forward credentials or follow a redirect to a 200.
		httpClient := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		const timeout = 2 * time.Minute
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		var lastStatus atomic.Int32
		wait := helper.BuildStateConf([]string{"pending"}, []string{"ready"}, timeout, 0, func() (interface{}, string, error) {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
			if err != nil {
				return nil, "", err
			}
			req.Header.Set("Accept", "application/json")
			if withCredential {
				testAccApigConsumerGroupConsumerSignRequest(req, ak, sk)
			}
			resp, err := httpClient.Do(req)
			if err != nil {
				return nil, "", fmt.Errorf("requesting %s: %w", routePath, err)
			}
			resp.Body.Close()
			lastStatus.Store(int32(resp.StatusCode))
			if slices.Contains(wantStatus, resp.StatusCode) {
				return resp.StatusCode, "ready", nil
			}
			return resp.StatusCode, "pending", nil
		})
		wait.ContinuousTargetOccurence = 2
		result, err := wait.WaitForStateContext(ctx)
		if err != nil {
			return fmt.Errorf("data plane %s (signed=%t) expected HTTP %v, last result %v: %w", routePath, withCredential, wantStatus, lastStatus.Load(), err)
		}
		t.Logf("data plane %s signed=%t HTTP %v", routePath, withCredential, result)
		return nil
	}
}

// testAccApigConsumerGroupConsumerGatewayHost resolves the internet HTTP
// access host of the gateway: the preferred default sub-domain, falling back to
// the internet load balancer address.
func testAccApigConsumerGroupConsumerGatewayHost(client *client.AliyunClient, gatewayId string) (string, error) {
	action := fmt.Sprintf("/v1/gateways/%s", gatewayId)
	response, err := client.RoaGet("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
	if err != nil {
		return "", fmt.Errorf("reading gateway %s: %s", gatewayId, err)
	}
	rawSubDomains, err := jsonpath.Get("$.data.subDomainInfos[*]", response)
	if err == nil {
		for _, raw := range apigCgcRawArray(rawSubDomains) {
			object, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			protocol, _ := object["protocol"].(string)
			networkType, _ := object["networkType"].(string)
			name, _ := object["name"].(string)
			if name != "" && strings.EqualFold(protocol, "HTTP") && strings.EqualFold(networkType, "Internet") {
				return name, nil
			}
		}
	}
	rawLoadBalancers, err := jsonpath.Get("$.data.loadBalancers[*]", response)
	if err == nil {
		for _, raw := range apigCgcRawArray(rawLoadBalancers) {
			object, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			addressType, _ := object["addressType"].(string)
			address, _ := object["address"].(string)
			if address != "" && strings.EqualFold(addressType, "Internet") {
				return address, nil
			}
		}
	}
	return "", fmt.Errorf("gateway %s exposes no internet HTTP access address", gatewayId)
}

func apigCgcRawArray(raw interface{}) []interface{} {
	if items, ok := raw.([]interface{}); ok {
		return items
	}
	return nil
}

// testAccApigConsumerGroupConsumerSignRequest signs the request with the
// consumer AK/SK according to the APIG HMAC signature contract: the string to
// sign joins the method, Accept, Content-MD5, Content-Type, Date and the path,
// and the signature is the base64 encoded HMAC-SHA256 of that string.
func testAccApigConsumerGroupConsumerSignRequest(req *http.Request, ak, sk string) {
	date := time.Now().Format("2006-01-02 15:04:05")
	accept := req.Header.Get("Accept")
	stringToSign := strings.Join([]string{
		req.Method,
		accept,
		req.Header.Get("Content-MD5"),
		req.Header.Get("Content-Type"),
		date,
		req.URL.RequestURI(),
	}, "\n")
	mac := hmac.New(sha256.New, []byte(sk))
	mac.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	req.Header.Set("Date", date)
	req.Header.Set("x-ca-key", ak)
	req.Header.Set("x-ca-signature-method", "HmacSHA256")
	req.Header.Set("x-ca-signature", signature)
}

func testAccApigConsumerGroupConsumerCaptureIDPair(groupId, consumerId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		groupRs, ok := s.RootModule().Resources["alicloud_apig_consumer_group.default"]
		if !ok {
			return fmt.Errorf("resource alicloud_apig_consumer_group.default not found in state")
		}
		consumerRs, ok := s.RootModule().Resources["alicloud_apig_consumer.default"]
		if !ok {
			return fmt.Errorf("resource alicloud_apig_consumer.default not found in state")
		}
		*groupId = groupRs.Primary.ID
		*consumerId = consumerRs.Primary.ID
		return nil
	}
}

func testAccApigConsumerGroupConsumerAssertBinding(groupId, consumerId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigConsumerGroupConsumerResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", apigConsumerGroupConsumerResourceId)
		}
		wantId := fmt.Sprintf("%s:%s", *groupId, *consumerId)
		if rs.Primary.ID != wantId {
			return fmt.Errorf("resource %s has id %q, want %q", apigConsumerGroupConsumerResourceId, rs.Primary.ID, wantId)
		}
		if got := rs.Primary.Attributes["consumer_group_id"]; got != *groupId {
			return fmt.Errorf("resource %s has consumer_group_id %q, want %q", apigConsumerGroupConsumerResourceId, got, *groupId)
		}
		if got := rs.Primary.Attributes["consumer_id"]; got != *consumerId {
			return fmt.Errorf("resource %s has consumer_id %q, want %q", apigConsumerGroupConsumerResourceId, got, *consumerId)
		}
		return nil
	}
}

func testAccApigConsumerGroupConsumerMembers(client *client.AliyunClient, groupId string) (map[string]bool, error) {
	members := make(map[string]bool)
	action := fmt.Sprintf("/v1/consumer-groups/%s/consumers", groupId)
	for pageNumber := 1; pageNumber <= 1000; pageNumber++ {
		pageNumberValue := strconv.Itoa(pageNumber)
		pageSizeValue := strconv.Itoa(50)
		query := map[string]*string{
			"pageNumber": &pageNumberValue,
			"pageSize":   &pageSizeValue,
		}
		response, err := client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)
		if err != nil {
			return nil, err
		}
		if code, _ := response["code"].(string); code != "" && !strings.EqualFold(code, "Ok") {
			return nil, fmt.Errorf("listing the members of consumer group %s answered code %q: %s", groupId, code, testAccApigConsumerGroupConsumerSafeResponse(response))
		}
		data, ok := response["data"].(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("listing the members of consumer group %s answered no data envelope: %s", groupId, testAccApigConsumerGroupConsumerSafeResponse(response))
		}
		raw, present := data["items"]
		if !present || raw == nil {
			return nil, fmt.Errorf("listing the members of consumer group %s answered no data.items (data keys %v)", groupId, testAccApigConsumerGroupConsumerKeys(data))
		}
		items, ok := raw.([]interface{})
		if !ok {
			return nil, fmt.Errorf("listing the members of consumer group %s answered data.items of type %T", groupId, raw)
		}
		for _, item := range items {
			object, ok := item.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("listing the members of consumer group %s answered a non-object item %T", groupId, item)
			}
			consumerId, _ := object["consumerId"].(string)
			if consumerId == "" {
				return nil, fmt.Errorf("listing the members of consumer group %s answered an item without consumerId (item keys %v)", groupId, testAccApigConsumerGroupConsumerKeys(object))
			}
			members[consumerId] = true
		}
		totalSize := testAccApigConsumerGroupConsumerInt(data["totalSize"])
		echoedPageSize := testAccApigConsumerGroupConsumerInt(data["pageSize"])
		if totalSize > 0 {
			if len(members) >= totalSize {
				return members, nil
			}
			if len(items) == 0 {
				return nil, fmt.Errorf("listing the members of consumer group %s reported totalSize %d but page %d returned no items after %d consumers", groupId, totalSize, pageNumber, len(members))
			}
			if echoedPageSize > 0 && len(items) < echoedPageSize {
				return nil, fmt.Errorf("listing the members of consumer group %s reported totalSize %d but page %d returned only %d of the echoed page size %d after %d consumers", groupId, totalSize, pageNumber, len(items), echoedPageSize, len(members))
			}
			continue
		}
		if echoedPageSize > 0 {
			if len(items) < echoedPageSize {
				return members, nil
			}
			continue
		}
		if len(items) < 50 {
			return members, nil
		}
	}
	return nil, fmt.Errorf("listing the members of consumer group %s did not complete within 1000 pages", groupId)
}

func testAccApigConsumerGroupConsumerInt(raw interface{}) int {
	switch value := raw.(type) {
	case float64:
		return int(value)
	case int:
		return value
	case int64:
		return int(value)
	default:
		parsed, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(value)))
		if err != nil {
			return 0
		}
		return parsed
	}
}

func testAccApigConsumerGroupConsumerSharedClient() (*client.AliyunClient, error) {
	rawClient, err := sweep.SharedClientForRegion(acctest.DefaultRegionToTest)
	if err != nil {
		return nil, err
	}
	client, ok := rawClient.(*client.AliyunClient)
	if !ok {
		return nil, fmt.Errorf("shared test client has unexpected type %T", rawClient)
	}
	return client, nil
}

func testAccApigConsumerGroupConsumerAddMember(groupId, consumerId string) error {
	client, err := testAccApigConsumerGroupConsumerSharedClient()
	if err != nil {
		return err
	}
	action := fmt.Sprintf("/v1/consumer-groups/%s/consumers/batch-add", groupId)
	body := map[string]interface{}{
		"consumerIds": []string{consumerId},
	}
	if _, err := client.RoaPost("APIG", "2024-03-27", action, map[string]*string{}, nil, body, true); err != nil {
		return err
	}
	return nil
}

func testAccApigConsumerGroupConsumerRemoveMember(groupId, consumerId string) error {
	client, err := testAccApigConsumerGroupConsumerSharedClient()
	if err != nil {
		return err
	}
	action := fmt.Sprintf("/v1/consumer-groups/%s/consumers/batch-remove", groupId)
	body := map[string]interface{}{
		"consumerIds": []string{consumerId},
	}
	if _, err := client.RoaPost("APIG", "2024-03-27", action, map[string]*string{}, nil, body, true); err != nil {
		return err
	}
	return nil
}

func testAccApigConsumerGroupConsumerConfig(name, groupRef, consumerRef string, withBinding bool) string {
	groupResource := "default"
	if groupRef == "secondGroup" {
		groupResource = "secondGroup"
	}
	consumerResource := "default"
	if consumerRef == "second" {
		consumerResource = "second"
	}
	bindingBlock := ""
	if withBinding {
		bindingBlock = testAccApigConsumerGroupConsumerBindingBlock(groupResource, consumerResource)
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer_group" "default" {
  name         = "${var.name}group"
  description  = "consumer group for terraform test"
  gateway_type = "API"
}

resource "alicloud_apig_consumer_group" "secondGroup" {
  name         = "${var.name}group2"
  description  = "second consumer group for terraform test"
  gateway_type = "API"
}

resource "alicloud_apig_consumer" "default" {
  name         = "${var.name}consumer"
  description  = "consumer for terraform test"
  gateway_type = "API"

  ak_sk_identity_configs {
    generate_mode = "System"
  }
}

resource "alicloud_apig_consumer" "second" {
  name         = "${var.name}consumer2"
  description  = "second consumer for terraform test"
  gateway_type = "API"

  ak_sk_identity_configs {
    generate_mode = "System"
  }
}

%s
`, name, bindingBlock)
}

func testAccApigConsumerGroupConsumerBindingBlock(groupResource, consumerResource string) string {
	return fmt.Sprintf(`resource "alicloud_apig_consumer_group_consumer" "default" {
  consumer_group_id = alicloud_apig_consumer_group.%s.id
  consumer_id       = alicloud_apig_consumer.%s.id
}
`, groupResource, consumerResource)
}

func testAccApigConsumerGroupConsumerCompleteConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer_group" "default" {
  name         = "${var.name}group"
  description  = "consumer group complete for terraform test"
  gateway_type = "API"
}

resource "alicloud_apig_consumer" "default" {
  name         = "${var.name}consumer"
  description  = "consumer complete for the consumer group consumer test"
  gateway_type = "API"
  enable       = true

  ak_sk_identity_configs {
    generate_mode = "System"
  }
}

resource "alicloud_apig_consumer_group_consumer" "default" {
  consumer_group_id = alicloud_apig_consumer_group.default.id
  consumer_id       = alicloud_apig_consumer.default.id
}
`, name)
}

func testAccApigConsumerGroupConsumerE2EConfig(name string, withBinding bool) string {
	binding := ""
	if withBinding {
		binding = `
resource "alicloud_apig_consumer_group_consumer" "default" {
  consumer_group_id = alicloud_apig_consumer_group.default.id
  consumer_id       = alicloud_apig_consumer.default.id
}
`
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = "${var.name}vpc"
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = "${var.name}vsw"
}

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_http_api" "default" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Http"
  description   = "http api for the consumer group consumer test"
  base_path     = "/${var.name}"
}

resource "alicloud_apig_route" "consumer" {
  http_api_id = alicloud_apig_http_api.default.id
  route_name  = "${var.name}consumerroute"

  environment_info {
    environment_id = alicloud_apig_gateway.default.environments.0.environment_id
  }

  backend {
    scene = "Mock"
  }

  match {
    path {
      type  = "Prefix"
      value = "/consumer-path"
    }
    methods         = ["GET"]
    ignore_uri_case = "false"
  }

  deploy = true
}

resource "alicloud_apig_route" "group" {
  # Serialize publications to the same API before attaching authentication.
  depends_on = [alicloud_apig_route.consumer]

  http_api_id = alicloud_apig_http_api.default.id
  route_name  = "${var.name}grouproute"

  environment_info {
    environment_id = alicloud_apig_gateway.default.environments.0.environment_id
  }

  backend {
    scene = "Mock"
  }

  match {
    path {
      type  = "Prefix"
      value = "/group-path"
    }
    methods         = ["GET"]
    ignore_uri_case = "false"
  }

  deploy = true
}

resource "alicloud_apig_consumer_group" "default" {
  name         = "${var.name}group"
  description  = "consumer group for the consumer group consumer test"
  gateway_type = "API"
}

resource "alicloud_apig_consumer" "default" {
  name         = "${var.name}consumer"
  description  = "consumer for the consumer group consumer test"
  gateway_type = "API"
  enable       = true

  ak_sk_identity_configs {
    generate_mode = "System"
  }
}
%s
# Use one authentication policy per route. Publish both routes before
# configuring authentication on the shared API.
resource "alicloud_apig_policy" "consumer" {
  policy_name       = "${var.name}consumerauth"
  policy_class_name = "Authentication"
  policy_config     = jsonencode({ authenticationType = "AkSk", enable = true })
}

resource "alicloud_apig_policy_attachment" "consumer" {
  policy_id            = alicloud_apig_policy.consumer.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_type = "GatewayRoute"
  attach_resource_id   = alicloud_apig_route.consumer.route_id

  depends_on = [alicloud_apig_route.group]
}

resource "alicloud_apig_policy" "group" {
  policy_name       = "${var.name}groupauth"
  policy_class_name = "Authentication"
  policy_config     = jsonencode({ authenticationType = "AkSk", enable = true })
}

resource "alicloud_apig_policy_attachment" "group" {
  policy_id            = alicloud_apig_policy.group.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_type = "GatewayRoute"
  attach_resource_id   = alicloud_apig_route.group.route_id

  depends_on = [alicloud_apig_policy_attachment.consumer]
}

resource "alicloud_apig_consumer_authorization_rule" "group" {
  consumer_group_id  = alicloud_apig_consumer_group.default.id
  resource_type      = "HttpApiRoute"
  resource_id        = alicloud_apig_policy_attachment.group.attach_resource_id
  parent_resource_id = alicloud_apig_http_api.default.id
  environment_id     = alicloud_apig_gateway.default.environments.0.environment_id
  expire_mode        = "LongTerm"
}

resource "alicloud_apig_consumer_authorization_rule" "default" {
  consumer_id        = alicloud_apig_consumer.default.id
  resource_type      = "HttpApiRoute"
  resource_id        = alicloud_apig_policy_attachment.consumer.attach_resource_id
  parent_resource_id = alicloud_apig_http_api.default.id
  environment_id     = alicloud_apig_gateway.default.environments.0.environment_id
  expire_mode        = "LongTerm"
}
`, name, binding)
}

func testAccApigConsumerGroupConsumerExactNotFound(err error, codes ...string) bool {
	for err != nil {
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			status := tea.IntValue(sdkErr.StatusCode)
			if status >= 400 && status < 600 && status != 404 {
				return false
			}
			code := tea.StringValue(sdkErr.Code)
			for _, candidate := range codes {
				if code == candidate {
					return true
				}
			}
			return status == 404 && (code == "" || code == "404")
		}
		e, ok := err.(*errs.ComplexError)
		if !ok {
			return false
		}
		err = e.Cause
	}
	return false
}

func testAccApigConsumerGroupConsumerRequireEnvelope(response map[string]interface{}, action, idField, wantId string) error {
	if code, _ := response["code"].(string); code != "" && !strings.EqualFold(code, "Ok") {
		return fmt.Errorf("%s answered code %q: %s", action, code, testAccApigConsumerGroupConsumerSafeResponse(response))
	}
	data, ok := response["data"].(map[string]interface{})
	if !ok || len(data) == 0 {
		return fmt.Errorf("%s answered no usable $.data object: %s", action, testAccApigConsumerGroupConsumerSafeResponse(response))
	}
	if got := fmt.Sprint(data[idField]); got != wantId {
		return fmt.Errorf("%s answered %s %q, want %q", action, idField, got, wantId)
	}
	return nil
}

func testAccApigConsumerGroupConsumerSafeResponse(response map[string]interface{}) string {
	summary := map[string]interface{}{}
	for _, key := range []string{"code", "Code", "message", "Message", "requestId", "RequestId"} {
		value, present := response[key]
		if !present || value == nil {
			continue
		}
		if text, ok := value.(string); ok {
			if len(text) > 200 {
				text = text[:200] + "..."
			}
			summary[key] = text
		}
	}
	if data, ok := response["data"].(map[string]interface{}); ok {
		keys := make([]string, 0, len(data))
		for key := range data {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		summary["dataKeys"] = keys
	} else if raw, present := response["data"]; present && raw != nil {
		summary["dataType"] = fmt.Sprintf("%T", raw)
	}
	encoded, err := json.Marshal(summary)
	if err != nil {
		return "response summary unavailable"
	}
	return string(encoded)
}

func testAccApigConsumerGroupConsumerKeys(object map[string]interface{}) []string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func TestUnitApigConsumerGroupConsumerSafeResponse(t *testing.T) {
	const (
		sentinelAK = "LTAI-SENTINEL-AK-5f4e3d2c"
		sentinelSK = "SENTINEL-SK-9a8b7c6d5e4f"
	)
	cases := []struct {
		name        string
		response    map[string]interface{}
		wantSubstrs []string
	}{
		{
			name: "non-ok code keeps only the safe envelope fields",
			response: map[string]interface{}{
				"code":      "InvalidParameter.ConsumerId",
				"message":   "bad consumer",
				"requestId": "req-1",
				"data": map[string]interface{}{
					"consumerId": "cs-target",
					"akSkIdentityConfigs": []interface{}{
						map[string]interface{}{"ak": sentinelAK, "sk": sentinelSK},
					},
				},
			},
			wantSubstrs: []string{"InvalidParameter.ConsumerId", "bad consumer", "req-1", "akSkIdentityConfigs"},
		},
		{
			name: "unusable data object keeps only the safe envelope fields",
			response: map[string]interface{}{
				"code":      "Ok",
				"message":   "success",
				"requestId": "req-2",
				"data": []interface{}{
					map[string]interface{}{"ak": sentinelAK, "sk": sentinelSK},
				},
			},
			wantSubstrs: []string{"Ok", "success", "req-2", "dataType"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := testAccApigConsumerGroupConsumerRequireEnvelope(tc.response, "/v1/consumers/cs-target", "consumerId", "cs-target")
			if err == nil {
				t.Fatal("expected an error diagnostic")
			}
			text := err.Error()
			for _, secret := range []string{sentinelAK, sentinelSK} {
				if strings.Contains(text, secret) {
					t.Fatalf("error text leaked the credential sentinel: %s", text)
				}
			}
			for _, part := range tc.wantSubstrs {
				if !strings.Contains(text, part) {
					t.Fatalf("expected error text to contain %q, got %q", part, text)
				}
			}
		})
	}
}
