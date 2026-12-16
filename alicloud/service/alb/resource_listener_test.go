package alb_test

// collection-order: bypass ca_certificates -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR
// collection-order: bypass certificates -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR
// collection-order: bypass default_actions -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR
// collection-order: bypass default_actions.forward_group_config.server_group_tuples -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/alb"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestUnitAlicloudAlbListenerIdleTimeout(t *testing.T) {
	idleTimeoutSchema := alb.ResourceListener().Schema["idle_timeout"]
	if idleTimeoutSchema.ValidateFunc == nil {
		t.Fatal("expected idle_timeout to have a ValidateFunc")
	}
	for _, value := range []int{1, 15, 600} {
		if _, errors := idleTimeoutSchema.ValidateFunc(value, "idle_timeout"); len(errors) > 0 {
			t.Fatalf("expected idle_timeout=%d to be valid, got: %v", value, errors)
		}
	}
	for _, value := range []int{-1, 601} {
		if _, errors := idleTimeoutSchema.ValidateFunc(value, "idle_timeout"); len(errors) == 0 {
			t.Fatalf("expected idle_timeout=%d to be rejected", value)
		}
	}
	warnings, errors := idleTimeoutSchema.ValidateFunc(0, "idle_timeout")
	if len(errors) > 0 {
		t.Fatalf("expected legacy idle_timeout=0 to stay valid for existing configurations, got: %v", errors)
	}
	if len(warnings) == 0 {
		t.Fatal("expected legacy idle_timeout=0 to emit a warning")
	}
	if idleTimeoutSchema.DiffSuppressFunc == nil {
		t.Fatal("expected idle_timeout to have a DiffSuppressFunc")
	}
	testCases := []struct {
		oldValue string
		newValue string
		expected bool
	}{
		{oldValue: "15", newValue: "0", expected: true},
		{oldValue: "", newValue: "0", expected: true},
		{oldValue: "15", newValue: "20", expected: false},
		{oldValue: "15", newValue: "", expected: false},
	}
	for _, testCase := range testCases {
		if actual := idleTimeoutSchema.DiffSuppressFunc("idle_timeout", testCase.oldValue, testCase.newValue, nil); actual != testCase.expected {
			t.Fatalf("expected idle_timeout diff suppress for old=%q new=%q to be %v, got %v", testCase.oldValue, testCase.newValue, testCase.expected, actual)
		}
	}
}

func TestUnitAlicloudAlbListenerIdleTimeoutRequestLifecycle(t *testing.T) {
	type recordedRequest struct {
		action string
		form   map[string]string
	}
	var mu sync.Mutex
	var requests []recordedRequest
	currentIdleTimeout := "15"
	currentDescription := ""

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
			return
		}
		form := map[string]string{}
		for key, values := range r.Form {
			if len(values) > 0 {
				form[key] = values[0]
			}
		}
		action := form["Action"]
		mu.Lock()
		requests = append(requests, recordedRequest{action: action, form: form})
		response := map[string]interface{}{}
		switch action {
		case "CreateListener":
			if v, ok := form["IdleTimeout"]; ok {
				currentIdleTimeout = v
			} else {
				currentIdleTimeout = "15"
			}
			if v, ok := form["ListenerDescription"]; ok {
				currentDescription = v
			} else {
				currentDescription = ""
			}
			response["ListenerId"] = "lsn-test"
			response["JobId"] = "job-create"
		case "UpdateListenerAttribute":
			if v, ok := form["IdleTimeout"]; ok {
				currentIdleTimeout = v
			}
			if v, ok := form["ListenerDescription"]; ok {
				currentDescription = v
			}
			response["JobId"] = "job-update"
		case "ListAsynJobs":
			response["Jobs"] = []interface{}{map[string]interface{}{"Status": "Succeeded"}}
		case "GetListenerAttribute":
			idle, err := strconv.Atoi(currentIdleTimeout)
			if err != nil {
				t.Errorf("invalid current idle timeout %q: %v", currentIdleTimeout, err)
			}
			response["IdleTimeout"] = idle
			response["ListenerPort"] = 80
			response["ListenerProtocol"] = "HTTP"
			response["LoadBalancerId"] = "alb-test"
			if currentDescription != "" {
				response["ListenerDescription"] = currentDescription
			}
			response["DefaultActions"] = []interface{}{map[string]interface{}{
				"Type": "Forward",
				"ForwardGroupConfig": map[string]interface{}{
					"ServerGroupTuples": []interface{}{map[string]interface{}{"ServerGroupId": "sgp-test"}},
				},
			}}
		default:
			response["JobId"] = "job-other"
		}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("writing response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	config := &connectivity.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := connectivity.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("alb", endpoint)

	listener := alb.ResourceListener()
	listener.Timeouts = &schema.ResourceTimeout{
		Create: schema.DefaultTimeout(time.Minute),
		Update: schema.DefaultTimeout(time.Minute),
		Read:   schema.DefaultTimeout(time.Minute),
		Delete: schema.DefaultTimeout(time.Minute),
	}

	takeRequests := func() []recordedRequest {
		mu.Lock()
		defer mu.Unlock()
		copied := append([]recordedRequest(nil), requests...)
		requests = nil
		return copied
	}
	requestsForAction := func(recorded []recordedRequest, action string) []recordedRequest {
		var matched []recordedRequest
		for _, request := range recorded {
			if request.action == action {
				matched = append(matched, request)
			}
		}
		return matched
	}
	baseConfig := func(extras map[string]interface{}) map[string]interface{} {
		cfg := map[string]interface{}{
			"load_balancer_id":  "alb-test",
			"listener_port":     80,
			"listener_protocol": "HTTP",
			"default_actions": []interface{}{map[string]interface{}{
				"type": "Forward",
				"forward_group_config": []interface{}{map[string]interface{}{
					"server_group_tuples": []interface{}{map[string]interface{}{"server_group_id": "sgp-test"}},
				}},
			}},
		}
		for key, value := range extras {
			cfg[key] = value
		}
		return cfg
	}

	t.Run("create without idle_timeout omits the request field and reads the API default", func(t *testing.T) {
		takeRequests()
		cfg := baseConfig(nil)
		diff, err := listener.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(cfg), client)
		if err != nil || diff == nil {
			t.Fatalf("diff for create without idle_timeout failed: %v", err)
		}
		state, diags := listener.Apply(context.Background(), nil, diff, client)
		if diags.HasError() {
			t.Fatalf("create without idle_timeout failed: %v", diags)
		}
		creates := requestsForAction(takeRequests(), "CreateListener")
		if len(creates) != 1 {
			t.Fatalf("expected one CreateListener request, got %d", len(creates))
		}
		if value, ok := creates[0].form["IdleTimeout"]; ok {
			t.Fatalf("expected IdleTimeout to be absent for an omitted configuration, got %q", value)
		}
		if got := state.Attributes["idle_timeout"]; got != "15" {
			t.Fatalf("expected state idle_timeout to read the API default 15, got %q", got)
		}
	})

	t.Run("legacy zero is suppressed, not sent, and reads the API default on create", func(t *testing.T) {
		takeRequests()
		cfg := baseConfig(map[string]interface{}{"idle_timeout": 0})
		diff, err := listener.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(cfg), client)
		if err != nil || diff == nil {
			t.Fatalf("diff for create with legacy idle_timeout=0 failed: %v", err)
		}
		if attr, ok := diff.Attributes["idle_timeout"]; ok {
			t.Fatalf("expected legacy idle_timeout=0 to be suppressed in plan, got %#v", attr)
		}
		state, diags := listener.Apply(context.Background(), nil, diff, client)
		if diags.HasError() {
			t.Fatalf("create with legacy idle_timeout=0 failed: %v", diags)
		}
		creates := requestsForAction(takeRequests(), "CreateListener")
		if len(creates) != 1 {
			t.Fatalf("expected one CreateListener request, got %d", len(creates))
		}
		if value, ok := creates[0].form["IdleTimeout"]; ok {
			t.Fatalf("expected legacy idle_timeout=0 not to be sent, got %q", value)
		}
		if got := state.Attributes["idle_timeout"]; got != "15" {
			t.Fatalf("expected state idle_timeout to read the API default 15, got %q", got)
		}
		replan, err := listener.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(cfg), client)
		if err != nil {
			t.Fatalf("replan with legacy idle_timeout=0 failed: %v", err)
		}
		if replan != nil {
			if attr, ok := replan.Attributes["idle_timeout"]; ok {
				t.Fatalf("expected legacy idle_timeout=0 not to produce a permanent diff, got %#v", attr)
			}
		}
	})

	t.Run("explicit values, unrelated update, update to 1, legacy zero on existing, and removal", func(t *testing.T) {
		takeRequests()
		ctx := context.Background()
		createCfg := baseConfig(map[string]interface{}{"idle_timeout": 600, "listener_description": "desc-a"})
		diff, err := listener.Diff(ctx, nil, sdktf.NewResourceConfigRaw(createCfg), client)
		if err != nil || diff == nil {
			t.Fatalf("diff for create with idle_timeout=600 failed: %v", err)
		}
		state, diags := listener.Apply(ctx, nil, diff, client)
		if diags.HasError() {
			t.Fatalf("create with idle_timeout=600 failed: %v", diags)
		}
		creates := requestsForAction(takeRequests(), "CreateListener")
		if len(creates) != 1 || creates[0].form["IdleTimeout"] != "600" {
			t.Fatalf("expected CreateListener to carry IdleTimeout=600, got %#v", creates)
		}
		if got := state.Attributes["idle_timeout"]; got != "600" {
			t.Fatalf("expected state idle_timeout=600, got %q", got)
		}

		descCfg := baseConfig(map[string]interface{}{"idle_timeout": 600, "listener_description": "desc-b"})
		diff, err = listener.Diff(ctx, state, sdktf.NewResourceConfigRaw(descCfg), client)
		if err != nil || diff == nil {
			t.Fatalf("diff for listener_description update failed: %v", err)
		}
		state, diags = listener.Apply(ctx, state, diff, client)
		if diags.HasError() {
			t.Fatalf("listener_description update failed: %v", diags)
		}
		updates := requestsForAction(takeRequests(), "UpdateListenerAttribute")
		if len(updates) == 0 {
			t.Fatalf("expected UpdateListenerAttribute for listener_description change")
		}
		for _, update := range updates {
			if value, ok := update.form["IdleTimeout"]; ok {
				t.Fatalf("expected unrelated update not to send IdleTimeout, got %q", value)
			}
		}
		if updates[len(updates)-1].form["ListenerDescription"] != "desc-b" {
			t.Fatalf("expected listener_description=desc-b in update request, got %#v", updates)
		}

		boundaryCfg := baseConfig(map[string]interface{}{"idle_timeout": 1, "listener_description": "desc-b"})
		diff, err = listener.Diff(ctx, state, sdktf.NewResourceConfigRaw(boundaryCfg), client)
		if err != nil || diff == nil {
			t.Fatalf("diff for idle_timeout=1 update failed: %v", err)
		}
		state, diags = listener.Apply(ctx, state, diff, client)
		if diags.HasError() {
			t.Fatalf("idle_timeout=1 update failed: %v", diags)
		}
		updates = requestsForAction(takeRequests(), "UpdateListenerAttribute")
		if len(updates) == 0 || updates[len(updates)-1].form["IdleTimeout"] != "1" {
			t.Fatalf("expected UpdateListenerAttribute to carry IdleTimeout=1, got %#v", updates)
		}
		if got := state.Attributes["idle_timeout"]; got != "1" {
			t.Fatalf("expected state idle_timeout=1, got %q", got)
		}

		legacyZeroCfg := baseConfig(map[string]interface{}{"idle_timeout": 0, "listener_description": "desc-b"})
		diff, err = listener.Diff(ctx, state, sdktf.NewResourceConfigRaw(legacyZeroCfg), client)
		if err != nil {
			t.Fatalf("diff for legacy idle_timeout=0 on existing resource failed: %v", err)
		}
		if diff != nil {
			if attr, ok := diff.Attributes["idle_timeout"]; ok {
				t.Fatalf("expected legacy 0 on an existing resource to keep the current value without a diff, got %#v", attr)
			}
			if len(diff.Attributes) > 0 {
				state, diags = listener.Apply(ctx, state, diff, client)
				if diags.HasError() {
					t.Fatalf("apply with legacy idle_timeout=0 failed: %v", diags)
				}
				for _, update := range requestsForAction(takeRequests(), "UpdateListenerAttribute") {
					if value, ok := update.form["IdleTimeout"]; ok {
						t.Fatalf("expected legacy idle_timeout=0 not to be sent, got %q", value)
					}
				}
			}
		}
		if got := state.Attributes["idle_timeout"]; got != "1" {
			t.Fatalf("expected existing idle_timeout to keep 1 after legacy 0, got %q", got)
		}

		removedCfg := baseConfig(map[string]interface{}{"listener_description": "desc-b"})
		diff, err = listener.Diff(ctx, state, sdktf.NewResourceConfigRaw(removedCfg), client)
		if err != nil {
			t.Fatalf("diff for removing idle_timeout failed: %v", err)
		}
		if diff != nil {
			if attr, ok := diff.Attributes["idle_timeout"]; ok {
				t.Fatalf("expected removing idle_timeout to keep the current value without a diff, got %#v", attr)
			}
		}
	})
}

func TestAccAliCloudALBListener_basic0(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, connectivity.TestSalveRegions)
	var v map[string]interface{}
	resourceId := "alicloud_alb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBListenerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testaccalblistener%d", rand)
	port := fmt.Sprintf("%d", tfacctest.RandIntRange(1, 1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBListenerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":  "${local.load_balancer_id}",
					"listener_protocol": "HTTPS",
					"listener_port":     port,
					"default_actions": []map[string]interface{}{
						{
							"type": "ForwardGroup",
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${local.server_group_id}",
										},
									},
								},
							},
						},
					},
					"certificates": []map[string]interface{}{
						{
							"certificate_id": "${local.certificate_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":  acctest.CHECKSET,
						"listener_protocol": "HTTPS",
						"listener_port":     port,
						"default_actions.#": "1",
						"certificates.#":    "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"xforwarded_for_config": []map[string]interface{}{
						{
							"xforwardedforclientcertclientverifyalias":   "test_client-verify-alias_123451",
							"xforwardedforclientcertclientverifyenabled": "true",
							"xforwardedforclientcertfingerprintalias":    "test_client-verify-alias_123452",
							"xforwardedforclientcertfingerprintenabled":  "true",
							"xforwardedforclientcert_issuerdnalias":      "test_client-verify-alias_123453",
							"xforwardedforclientcert_issuerdnenabled":    "true",
							"xforwardedforclientcertsubjectdnalias":      "test_client-verify-alias_123454",
							"xforwardedforclientcertsubjectdnenabled":    "true",
							"xforwardedforclientsrcportenabled":          "true",
							"xforwardedforenabled":                       "true",
							"xforwardedforprotoenabled":                  "true",
							"xforwardedforslbidenabled":                  "true",
							"xforwardedforslbportenabled":                "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"xforwarded_for_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Stopped",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Stopped",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Running",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"http2_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"http2_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"http2_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"http2_enabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_policy_id": "tls_cipher_policy_1_0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_policy_id": "tls_cipher_policy_1_0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_description": "tf-testAccListener_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_description": "tf-testAccListener_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"request_timeout": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"request_timeout": "60",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"request_timeout": "70",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"request_timeout": "70",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"gzip_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gzip_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"gzip_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gzip_enabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"default_actions": []map[string]interface{}{
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${local.server_group_id_update}",
										},
									},
								},
							},
							"type": "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_actions.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"idle_timeout": "20",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"idle_timeout": "20",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_log_record_customized_headers_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_log_record_customized_headers_enabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_log_tracing_config": []map[string]interface{}{
						{
							"tracing_enabled": "true",
							"tracing_sample":  "800",
							"tracing_type":    "Zipkin",
						},
					},
				}),

				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_log_tracing_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"http2_enabled": "true",
					"quic_config": []map[string]interface{}{
						{
							"quic_upgrade_enabled": "false",
						},
					},
					"security_policy_id":   "tls_cipher_policy_1_0",
					"listener_description": "tf-testAccListener",
					"request_timeout":      "60",
					"gzip_enabled":         "true",
					"certificates": []map[string]interface{}{
						{
							"certificate_id": "${local.certificate_id_update}",
						},
					},
					"default_actions": []map[string]interface{}{
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${local.server_group_id}",
										},
									},
								},
							},
							"type": "ForwardGroup",
						},
					},
					"idle_timeout": "15",
					"xforwarded_for_config": []map[string]interface{}{
						{
							"xforwardedforclientcertclientverifyalias":   "test_client-verify-alias_223451",
							"xforwardedforclientcertclientverifyenabled": "true",
							"xforwardedforclientcertfingerprintalias":    "test_client-verify-alias_223452",
							"xforwardedforclientcertfingerprintenabled":  "true",
							"xforwardedforclientcert_issuerdnalias":      "test_client-verify-alias_223453",
							"xforwardedforclientcert_issuerdnenabled":    "true",
							"xforwardedforclientcertsubjectdnalias":      "test_client-verify-alias_223454",
							"xforwardedforclientcertsubjectdnenabled":    "true",
							"xforwardedforclientsrcportenabled":          "true",
							"xforwardedforenabled":                       "true",
							"xforwardedforprotoenabled":                  "true",
							"xforwardedforslbidenabled":                  "true",
							"xforwardedforslbportenabled":                "true",
						},
					},
					"access_log_record_customized_headers_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"http2_enabled":        "true",
						"security_policy_id":   "tls_cipher_policy_1_0",
						"listener_description": "tf-testAccListener",
						"request_timeout":      "60",
						"gzip_enabled":         "true",
						"certificates.#":       "1",
						"default_actions.#":    "1",
						"idle_timeout":         "15",
						"access_log_record_customized_headers_enabled": "false",
						"xforwarded_for_config.#":                      "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Listener",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Listener",
					}),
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

func TestAccAliCloudALBListener_basic1(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, connectivity.TestSalveRegions)
	var v map[string]interface{}
	resourceId := "alicloud_alb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBListenerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testaccalblistener%d", rand)
	port := fmt.Sprintf("%d", tfacctest.RandIntRange(1, 1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBListenerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":     "${local.load_balancer_id}",
					"listener_protocol":    "HTTPS",
					"listener_port":        port,
					"listener_description": "tf-testAccListener_new",
					"default_actions": []map[string]interface{}{
						{
							"type": "ForwardGroup",
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${local.server_group_id}",
										},
									},
								},
							},
						},
					},
					"certificates": []map[string]interface{}{
						{
							"certificate_id": "${local.certificate_id}",
						},
					},
					"acl_config": []map[string]interface{}{
						{
							"acl_type": "White",
							"acl_relations": []map[string]interface{}{
								{
									"acl_id": "${alicloud_alb_acl.default.0.id}",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":     acctest.CHECKSET,
						"listener_protocol":    "HTTPS",
						"listener_port":        port,
						"listener_description": "tf-testAccListener_new",
						"default_actions.#":    "1",
						"certificates.#":       "1",
						"acl_config.#":         "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"acl_config": []map[string]interface{}{
						{
							"acl_type": "Black",
							"acl_relations": []map[string]interface{}{
								{
									"acl_id": "${alicloud_alb_acl.default.0.id}",
								},
								{
									"acl_id": "${alicloud_alb_acl.default.1.id}",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"acl_config": []map[string]interface{}{
						{
							"acl_type": "White",
							"acl_relations": []map[string]interface{}{
								{
									"acl_id": "${alicloud_alb_acl.default.0.id}",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_config.#": "1",
					}),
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

func TestAccAliCloudALBListener_basic2(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, connectivity.TestSalveRegions)
	var v map[string]interface{}
	resourceId := "alicloud_alb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBListenerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testaccalblistener%d", rand)
	port := fmt.Sprintf("%d", tfacctest.RandIntRange(1, 1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBListenerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":     "${local.load_balancer_id}",
					"listener_protocol":    "HTTPS",
					"listener_port":        port,
					"listener_description": "tf-testAccListener_new",
					"default_actions": []map[string]interface{}{
						{
							"type": "ForwardGroup",
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${local.server_group_id}",
										},
									},
								},
							},
						},
					},
					"certificates": []map[string]interface{}{
						{
							"certificate_id": "${local.certificate_id}",
						},
					},
					"acl_config": []map[string]interface{}{
						{
							"acl_type": "White",
							"acl_relations": []map[string]interface{}{
								{
									"acl_id": "${alicloud_alb_acl.default.0.id}",
								},
							},
						},
					},
					"gzip_enabled":       "true",
					"http2_enabled":      "true",
					"idle_timeout":       "20",
					"request_timeout":    "60",
					"security_policy_id": "tls_cipher_policy_1_0",
					"xforwarded_for_config": []map[string]interface{}{
						{
							"xforwardedforclientcertclientverifyalias":   "test_client-verify-alias_223451",
							"xforwardedforclientcertclientverifyenabled": "true",
							"xforwardedforclientcertfingerprintalias":    "test_client-verify-alias_223452",
							"xforwardedforclientcertfingerprintenabled":  "true",
							"xforwardedforclientcert_issuerdnalias":      "test_client-verify-alias_223453",
							"xforwardedforclientcert_issuerdnenabled":    "true",
							"xforwardedforclientcertsubjectdnalias":      "test_client-verify-alias_223454",
							"xforwardedforclientcertsubjectdnenabled":    "true",
							"xforwardedforclientsrcportenabled":          "true",
							"xforwardedforenabled":                       "true",
							"xforwardedforprotoenabled":                  "true",
							"xforwardedforslbidenabled":                  "true",
							"xforwardedforslbportenabled":                "true",
						},
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Listener",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":        acctest.CHECKSET,
						"listener_protocol":       "HTTPS",
						"listener_port":           port,
						"listener_description":    "tf-testAccListener_new",
						"default_actions.#":       "1",
						"certificates.#":          "1",
						"acl_config.#":            "1",
						"gzip_enabled":            "true",
						"http2_enabled":           "true",
						"idle_timeout":            "20",
						"request_timeout":         "60",
						"security_policy_id":      "tls_cipher_policy_1_0",
						"xforwarded_for_config.#": "1",
						"tags.%":                  "2",
						"tags.Created":            "TF",
						"tags.For":                "Listener",
					}),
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

func TestAccAliCloudALBListener_basic3(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, connectivity.TestSalveRegions)
	var v map[string]interface{}
	resourceId := "alicloud_alb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBListenerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 1000)
	name := fmt.Sprintf("tf-testaccalblistener%d", rand)
	port := fmt.Sprintf("%d", tfacctest.RandIntRange(1, 1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBListenerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":     "${local.load_balancer_id}",
					"listener_protocol":    "HTTPS",
					"listener_port":        port,
					"listener_description": "tf-testAccListener_new",
					"default_actions": []map[string]interface{}{
						{
							"type": "ForwardGroup",
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${local.server_group_id}",
										},
									},
								},
							},
						},
					},
					"certificates": []map[string]interface{}{
						{
							"certificate_id": "${local.certificate_id}",
						},
					},
					"acl_config": []map[string]interface{}{
						{
							"acl_type": "White",
							"acl_relations": []map[string]interface{}{
								{
									"acl_id": "${alicloud_alb_acl.default.0.id}",
								},
							},
						},
					},
					"ca_enabled": "true",
					"ca_certificates": []map[string]interface{}{
						{
							"certificate_id": "${var.ca_certificate_id}",
						},
					},
					"gzip_enabled":       "true",
					"http2_enabled":      "true",
					"idle_timeout":       "20",
					"request_timeout":    "60",
					"security_policy_id": "tls_cipher_policy_1_0",
					"x_forwarded_for_config": []map[string]interface{}{
						{
							"x_forwarded_for_client_cert_client_verify_alias":   "test_client-verify-alias_223451",
							"x_forwarded_for_client_cert_client_verify_enabled": "true",
							"x_forwarded_for_client_cert_finger_print_alias":    "test_client-verify-alias_223452",
							"x_forwarded_for_client_cert_finger_print_enabled":  "true",
							"x_forwarded_for_client_cert_issuer_dn_alias":       "test_client-verify-alias_223453",
							"x_forwarded_for_client_cert_issuer_dn_enabled":     "true",
							"x_forwarded_for_client_cert_subject_dn_alias":      "test_client-verify-alias_223454",
							"x_forwarded_for_client_cert_subject_dn_enabled":    "true",
							"x_forwarded_for_client_src_port_enabled":           "true",
							"x_forwarded_for_enabled":                           "true",
							"x_forwarded_for_proto_enabled":                     "true",
							"x_forwarded_for_slb_id_enabled":                    "true",
							"x_forwarded_for_slb_port_enabled":                  "true",
							"x_forwarded_for_client_source_ips_enabled":         "true",
							"x_forwarded_for_client_source_ips_trusted":         "192.168.1.0/24",
							"x_forwarded_for_host_enabled":                      "true",
							"x_forwarded_for_processing_mode":                   "append",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":         acctest.CHECKSET,
						"listener_protocol":        "HTTPS",
						"listener_port":            port,
						"listener_description":     "tf-testAccListener_new",
						"default_actions.#":        "1",
						"certificates.#":           "1",
						"acl_config.#":             "1",
						"gzip_enabled":             "true",
						"http2_enabled":            "true",
						"idle_timeout":             "20",
						"request_timeout":          "60",
						"security_policy_id":       "tls_cipher_policy_1_0",
						"x_forwarded_for_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ca_enabled": "false",
					"ca_certificates": []map[string]interface{}{
						{
							"certificate_id": "${var.ca_certificate_id}",
						},
					},
					"x_forwarded_for_config": []map[string]interface{}{
						{
							"x_forwarded_for_client_cert_client_verify_alias":   "test_client-verify-alias_123451",
							"x_forwarded_for_client_cert_client_verify_enabled": "true",
							"x_forwarded_for_client_cert_finger_print_alias":    "test_client-verify-alias_123452",
							"x_forwarded_for_client_cert_finger_print_enabled":  "true",
							"x_forwarded_for_client_cert_issuer_dn_alias":       "test_client-verify-alias_123453",
							"x_forwarded_for_client_cert_issuer_dn_enabled":     "true",
							"x_forwarded_for_client_cert_subject_dn_alias":      "test_client-verify-alias_123454",
							"x_forwarded_for_client_cert_subject_dn_enabled":    "true",
							"x_forwarded_for_client_src_port_enabled":           "true",
							"x_forwarded_for_enabled":                           "true",
							"x_forwarded_for_proto_enabled":                     "true",
							"x_forwarded_for_slb_id_enabled":                    "true",
							"x_forwarded_for_slb_port_enabled":                  "true",
							"x_forwarded_for_client_source_ips_enabled":         "false",
							"x_forwarded_for_client_source_ips_trusted":         "192.168.1.0/24",
							"x_forwarded_for_host_enabled":                      "true",
							"x_forwarded_for_processing_mode":                   "remove",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"x_forwarded_for_config.#": "1",
					}),
				),
			},
			//x_forwarded_for_enabled cannot be set to false
			{
				Config: testAccConfig(map[string]interface{}{
					"ca_enabled": "true",
					"ca_certificates": []map[string]interface{}{
						{
							"certificate_id": "${var.ca_certificate_id_update}",
						},
					},
					"x_forwarded_for_config": []map[string]interface{}{
						{
							"x_forwarded_for_client_cert_client_verify_alias":   "test_client-verify-alias_123451",
							"x_forwarded_for_client_cert_client_verify_enabled": "false",
							"x_forwarded_for_client_cert_finger_print_alias":    "test_client-verify-alias_123452",
							"x_forwarded_for_client_cert_finger_print_enabled":  "false",
							"x_forwarded_for_client_cert_issuer_dn_alias":       "test_client-verify-alias_123453",
							"x_forwarded_for_client_cert_issuer_dn_enabled":     "false",
							"x_forwarded_for_client_cert_subject_dn_alias":      "test_client-verify-alias_123454",
							"x_forwarded_for_client_cert_subject_dn_enabled":    "false",
							"x_forwarded_for_client_src_port_enabled":           "false",
							"x_forwarded_for_enabled":                           "false",
							"x_forwarded_for_proto_enabled":                     "false",
							"x_forwarded_for_slb_id_enabled":                    "false",
							"x_forwarded_for_slb_port_enabled":                  "false",
							"x_forwarded_for_client_source_ips_enabled":         "true",
							"x_forwarded_for_client_source_ips_trusted":         "192.168.2.0/24",
							"x_forwarded_for_host_enabled":                      "false",
							"x_forwarded_for_processing_mode":                   "remove",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"x_forwarded_for_config.#": "1",
					}),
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

func TestAccAliCloudALBListener_basic4(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, connectivity.TestSalveRegions)
	var v map[string]interface{}
	resourceId := "alicloud_alb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBListenerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 1000)
	name := fmt.Sprintf("tf-testaccalblistener%d", rand)
	port := fmt.Sprintf("%d", tfacctest.RandIntRange(1, 1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBListenerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":     "${local.load_balancer_id}",
					"listener_protocol":    "HTTPS",
					"listener_port":        port,
					"listener_description": "tf-testAccListener_new",
					"default_actions": []map[string]interface{}{
						{
							"type": "ForwardGroup",
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${local.server_group_id}",
										},
									},
								},
							},
						},
					},
					"certificates": []map[string]interface{}{
						{
							"certificate_id": "${local.certificate_id}",
						},
					},
					"acl_config": []map[string]interface{}{
						{
							"acl_type": "White",
							"acl_relations": []map[string]interface{}{
								{
									"acl_id": "${alicloud_alb_acl.default.0.id}",
								},
							},
						},
					},
					"gzip_enabled":       "true",
					"http2_enabled":      "true",
					"idle_timeout":       "20",
					"request_timeout":    "60",
					"security_policy_id": "tls_cipher_policy_1_0",
					"x_forwarded_for_config": []map[string]interface{}{
						{
							"x_forwarded_for_client_cert_client_verify_alias":   "test_client-verify-alias_223451",
							"x_forwarded_for_client_cert_client_verify_enabled": "true",
							"x_forwarded_for_client_cert_finger_print_alias":    "test_client-verify-alias_223452",
							"x_forwarded_for_client_cert_finger_print_enabled":  "true",
							"x_forwarded_for_client_cert_issuer_dn_alias":       "test_client-verify-alias_223453",
							"x_forwarded_for_client_cert_issuer_dn_enabled":     "true",
							"x_forwarded_for_client_cert_subject_dn_alias":      "test_client-verify-alias_223454",
							"x_forwarded_for_client_cert_subject_dn_enabled":    "true",
							"x_forwarded_for_client_src_port_enabled":           "true",
							"x_forwarded_for_enabled":                           "true",
							"x_forwarded_for_proto_enabled":                     "true",
							"x_forwarded_for_slb_id_enabled":                    "true",
							"x_forwarded_for_slb_port_enabled":                  "true",
							"x_forwarded_for_client_source_ips_enabled":         "true",
							"x_forwarded_for_client_source_ips_trusted":         "192.168.1.0/24",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":         acctest.CHECKSET,
						"listener_protocol":        "HTTPS",
						"listener_port":            port,
						"listener_description":     "tf-testAccListener_new",
						"default_actions.#":        "1",
						"certificates.#":           "1",
						"acl_config.#":             "1",
						"gzip_enabled":             "true",
						"http2_enabled":            "true",
						"idle_timeout":             "20",
						"request_timeout":          "60",
						"security_policy_id":       "tls_cipher_policy_1_0",
						"x_forwarded_for_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"x_forwarded_for_config": []map[string]interface{}{
						{
							"x_forwarded_for_client_cert_client_verify_alias":   "test_client-verify-alias_123451",
							"x_forwarded_for_client_cert_client_verify_enabled": "true",
							"x_forwarded_for_client_cert_finger_print_alias":    "test_client-verify-alias_123452",
							"x_forwarded_for_client_cert_finger_print_enabled":  "true",
							"x_forwarded_for_client_cert_issuer_dn_alias":       "test_client-verify-alias_123453",
							"x_forwarded_for_client_cert_issuer_dn_enabled":     "true",
							"x_forwarded_for_client_cert_subject_dn_alias":      "test_client-verify-alias_123454",
							"x_forwarded_for_client_cert_subject_dn_enabled":    "true",
							"x_forwarded_for_client_src_port_enabled":           "true",
							"x_forwarded_for_enabled":                           "true",
							"x_forwarded_for_proto_enabled":                     "true",
							"x_forwarded_for_slb_id_enabled":                    "true",
							"x_forwarded_for_slb_port_enabled":                  "true",
							"x_forwarded_for_client_source_ips_enabled":         "false",
							"x_forwarded_for_client_source_ips_trusted":         "192.168.1.0/24",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"x_forwarded_for_config.#": "1",
					}),
				),
			},
			//x_forwarded_for_enabled cannot be set to false
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"x_forwarded_for_config": []map[string]interface{}{
			//			{
			//				"x_forwarded_for_client_cert_client_verify_alias":   "test_client-verify-alias_123451",
			//				"x_forwarded_for_client_cert_client_verify_enabled": "false",
			//				"x_forwarded_for_client_cert_finger_print_alias":    "test_client-verify-alias_123452",
			//				"x_forwarded_for_client_cert_finger_print_enabled":  "false",
			//				"x_forwarded_for_client_cert_issuer_dn_alias":       "test_client-verify-alias_123453",
			//				"x_forwarded_for_client_cert_issuer_dn_enabled":     "false",
			//				"x_forwarded_for_client_cert_subject_dn_alias":      "test_client-verify-alias_123454",
			//				"x_forwarded_for_client_cert_subject_dn_enabled":    "false",
			//				"x_forwarded_for_client_src_port_enabled":           "false",
			//				"x_forwarded_for_enabled":                           "false",
			//				"x_forwarded_for_proto_enabled":                     "false",
			//				"x_forwarded_for_slb_id_enabled":                    "false",
			//				"x_forwarded_for_slb_port_enabled":                  "false",
			//				"x_forwarded_for_client_source_ips_enabled":         "true",
			//				"x_forwarded_for_client_source_ips_trusted":         "192.168.2.0/24",
			//			},
			//		},
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"x_forwarded_for_config.#": "1",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"quic_config": []map[string]interface{}{
						{
							"quic_upgrade_enabled": "true",
							"quic_listener_id":     "${alicloud_alb_listener.quic.id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"quic_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"quic_config": []map[string]interface{}{
						{
							"quic_upgrade_enabled": "false",
							"quic_listener_id":     "",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"quic_config.#": "1",
					}),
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

var AliCloudALBListenerMap0 = map[string]string{
	"access_log_record_customized_headers_enabled": acctest.CHECKSET,
	"gzip_enabled":       acctest.CHECKSET,
	"http2_enabled":      acctest.CHECKSET,
	"idle_timeout":       acctest.CHECKSET,
	"request_timeout":    acctest.CHECKSET,
	"security_policy_id": acctest.CHECKSET,
	"status":             acctest.CHECKSET,
}

func AliCloudALBListenerBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	variable "ca_certificate_id" {
		default = "1efd3cac-e8c1-611d-b971-f96e5e432aba"
	}

	variable "ca_certificate_id_update" {
		default = "1efd3caf-3cc7-6f42-be33-29ca9cecdfd3"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

	data "alicloud_alb_zones" "default" {
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "172.16.0.0/16"
	}

	resource "alicloud_vswitch" "vswitch_1" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  		zone_id      = data.alicloud_alb_zones.default.zones.0.id
  		vswitch_name = var.name
	}

	resource "alicloud_vswitch" "vswitch_2" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 4)
  		zone_id      = data.alicloud_alb_zones.default.zones.1.id
  		vswitch_name = var.name
	}

	resource "alicloud_log_project" "default" {
  		name        = var.name
  		description = "created by terraform"
	}

	resource "alicloud_log_store" "default" {
  		project               = alicloud_log_project.default.name
  		name                  = var.name
  		shard_count           = 3
  		auto_split            = true
  		max_split_shard_count = 60
  		append_meta           = true
	}

	resource "alicloud_alb_load_balancer" "default_3" {
  		vpc_id                 = alicloud_vpc.default.id
  		address_type           = "Internet"
  		address_allocated_mode = "Fixed"
  		load_balancer_name     = var.name
  		load_balancer_edition  = "Standard"
  		resource_group_id      = data.alicloud_resource_manager_resource_groups.default.groups.0.id
  		load_balancer_billing_config {
    		pay_type = "PayAsYouGo"
  		}
  		tags = {
    		Created = "TF"
  		}
  		zone_mappings {
    		vswitch_id = alicloud_vswitch.vswitch_1.id
    		zone_id    = data.alicloud_alb_zones.default.zones.0.id
  		}
  		zone_mappings {
    		vswitch_id = alicloud_vswitch.vswitch_2.id
    		zone_id    = data.alicloud_alb_zones.default.zones.1.id
  		}
  		modification_protection_config {
    		status = "NonProtection"
  		}
  		access_log_config {
    		log_project = alicloud_log_project.default.name
    		log_store   = alicloud_log_store.default.name
  		}
	}

	resource "alicloud_alb_server_group" "default_4" {
  		count             = 2
  		protocol          = "HTTP"
  		vpc_id            = alicloud_vpc.default.id
  		server_group_name = var.name
  		resource_group_id = data.alicloud_resource_manager_resource_groups.default.groups.0.id
  		health_check_config {
    		health_check_enabled = "false"
  		}
  		sticky_session_config {
    		sticky_session_enabled = "false"
  		}
  		tags = {
    		Created = "TF"
  		}
	}

	resource "alicloud_ssl_certificates_service_certificate" "default" {
  		certificate_name = var.name
  		cert             = <<EOF
-----BEGIN CERTIFICATE-----
MIID1zCCAr+gAwIBAgIRAOrWWz1qmkcSg90JDHjuzFwwDQYJKoZIhvcNAQELBQAw
XjELMAkGA1UEBhMCQ04xDjAMBgNVBAoTBU15U1NMMSswKQYDVQQLEyJNeVNTTCBU
ZXN0IFJTQSAtIEZvciB0ZXN0IHVzZSBvbmx5MRIwEAYDVQQDEwlNeVNTTC5jb20w
HhcNMjQxMTI2MDczNjA4WhcNMjkxMTI1MDczNjA4WjAgMQswCQYDVQQGEwJDTjER
MA8GA1UEAxMIdGVzdC5jb20wggEiMA0GCSqGSIb3DQEBAQUAA4IBDwAwggEKAoIB
AQDa7HDGbQ1Km0f4ZaFzYbjVN0q8KkvZ+oQUd4naGOZnlH5k0XFwmjg+TWf88YX3
5IF8c45/rXrTWucPLg7FeqR96Wq9HZEmzEhs6VG031V9Hqa32saRScCOAyhiW7Hj
OWf6BZveuxbZNbgQCR59QzX4CeAIC68xavIDAy3wcTAH9cIkD71BxEPJGGR7BIVH
9DcWXaMAnJqQfrkth0xHBjflZABHAI0wPYPfaw8fd9DRkMYOIkfjwrrcL5IvhI1u
D3wdHJQWA2vR8hjoU4dHiJLbUtQ+xV1UGVkF67CpQ6LDjSQdX7xlZ7WJMc/7dCJ9
a7tr0ZTwq4/3KSgcRvm62oGvAgMBAAGjgc0wgcowDgYDVR0PAQH/BAQDAgWgMB0G
A1UdJQQWMBQGCCsGAQUFBwMBBggrBgEFBQcDAjAfBgNVHSMEGDAWgBQogSYF0TQa
P8FzD7uTzxUcPwO/fzBjBggrBgEFBQcBAQRXMFUwIQYIKwYBBQUHMAGGFWh0dHA6
Ly9vY3NwLm15c3NsLmNvbTAwBggrBgEFBQcwAoYkaHR0cDovL2NhLm15c3NsLmNv
bS9teXNzbHRlc3Ryc2EuY3J0MBMGA1UdEQQMMAqCCHRlc3QuY29tMA0GCSqGSIb3
DQEBCwUAA4IBAQAxPOlK5WBA9kITzxYyjqe/YvWzfMlsmj0yvpyHrPeZf7HZTTFz
ebYkzrHL8ZLyOHBhag0nL7Poj6ek98NoXTuCYCi8LspdadapOeYQzLce3beu/frk
sqU0A6WLHG9Ol9yUDMCX7xvLoAY/LDrcOM3Z87C/u/ykB4wKfFN2XfR3EZx3PQqw
sV77LOnyQixB4FMHpHlKuDoUkSN9uvxwEPOeGnLZXm96hPsjPwk1bDM8qerNPpVI
CwJ6kNuZ2eLz2Umqu2Gh3l4aADdIwxRY1OOjjZNut8STosABKWVGIwQbbAdRPQze
qHZ05oVTjFy9L1DAzhQ5Zn3oUjLl5KW4tYBA
-----END CERTIFICATE-----
EOF
  		key              = <<EOF
-----BEGIN RSA PRIVATE KEY-----
MIIEpAIBAAKCAQEA2uxwxm0NSptH+GWhc2G41TdKvCpL2fqEFHeJ2hjmZ5R+ZNFx
cJo4Pk1n/PGF9+SBfHOOf61601rnDy4OxXqkfelqvR2RJsxIbOlRtN9VfR6mt9rG
kUnAjgMoYlux4zln+gWb3rsW2TW4EAkefUM1+AngCAuvMWryAwMt8HEwB/XCJA+9
QcRDyRhkewSFR/Q3Fl2jAJyakH65LYdMRwY35WQARwCNMD2D32sPH3fQ0ZDGDiJH
48K63C+SL4SNbg98HRyUFgNr0fIY6FOHR4iS21LUPsVdVBlZBeuwqUOiw40kHV+8
ZWe1iTHP+3QifWu7a9GU8KuP9ykoHEb5utqBrwIDAQABAoIBAQCErEfIKOymKybZ
pZXLnAxswt563FMtngGPecZEM1TmrvpOVROffwbY0wZTJ3fd/FBwwIM6Y0MNdYiU
DYCMM0AewmeahqGh1qmJv3hx2eswMXQt9driz8RvDADcYt+SagbWYbHNsKovJrwO
k8gzd5jsYeewWIxqsXpLUxDzJ1VJbIqoHgkrirRRPo0onpixPWeA0RbElSwjwIUw
y43cC4WF8N7wot3cTST8yeKM8ujtqpN22ZtKnbkHTd03vnwQTMeUMJeDQmSmY5aJ
yFr7yw/Z66+7Amh6pkWhzZSDHsjI4y/S3CCdpwFlMA7ID590umJB6HFxWsmVacSe
MSs2vIJZAoGBAOiecPH1HVDQqH6PcrN/X9E3pDKSyAj+nHsVDGIZsie9f5g/qA0A
tcJtQLS0CzrpMTLsAnsfdh2T7Lg6pYFz5jnOUyMjOImAEbCtgvqBxqgFea//OhdP
8s/RmxKIAenBsk7Wbwx8/KPhbZLUNe8OnILVHDfS6kLSa49Iu+4UvrpNAoGBAPDt
mky5MMHKdHwbqxPo9jYrz1m3gqqIvv+VihO4t/DE6t2Zg43ctfFm1BVEDSwPjYs/
YV69KfVrVRUnzMZVdtHZ/dBK784YTY0OujemoaIzMKFIL8tbJFldVv2IgB+IelTX
e675hVdHjNUqZhHwccd8X6d/8icohZw62SNHb/HrAoGBAN1HSt1/c6Gau42Y212Q
fw9ARLuvEQYtXaFfxmXTV7uh8axccXndAQmwb+r1kfE6PojYJQwGQ4+jVX1ynFnm
bEz0zfUQ3gk+gJV2mK+/n7/ZZYZb3WCrtqimFUOtiVRZ40pHhV91zcX+/QK9R4je
d1elbbBUvG9QRu0IHW0+4qfJAoGAOmlQvIM1l/ZOsXw/yO71KoMKnXTJYDERJYQK
2ucw6VXEn39FjtJQ5jsI9jLugp0usvDl2YNBNfgUw7FHi1pTGWOhjqtsYmov+x/z
8+QZUerZQnDu7X2mXWgs3AEJFxwOlJ09pllmg5ecRF4oKvdBjpzP0BtMCURgyFTY
Kh56vIsCgYBMbneMvFY6PCESKIAXj16BF4lqYVXFqHVoxyfxIuVlAy3TMNwxvpbS
yDETk05Ux9yNES0WyTb1SWVG1o1wXc0dnDXCwJqLC1tzJUNUSD1AYvktoNIFErcN
gs3ercrzBTX5ezORPj9ErRAPrSq+V3z1Lge5Gl+EqgDvAfnknww75w==
-----END RSA PRIVATE KEY-----
EOF
	}

	resource "alicloud_ssl_certificates_service_certificate" "update" {
  		certificate_name = "${var.name}-update"
  		cert             = <<EOF
-----BEGIN CERTIFICATE-----
MIID1jCCAr6gAwIBAgIQGKYS2rt7QuCbV3mpxs2D9DANBgkqhkiG9w0BAQsFADBe
MQswCQYDVQQGEwJDTjEOMAwGA1UEChMFTXlTU0wxKzApBgNVBAsTIk15U1NMIFRl
c3QgUlNBIC0gRm9yIHRlc3QgdXNlIG9ubHkxEjAQBgNVBAMTCU15U1NMLmNvbTAe
Fw0yNDExMjYwNzM3NTFaFw0yOTExMjUwNzM3NTFaMCAxCzAJBgNVBAYTAkNOMREw
DwYDVQQDEwh0ZXN0LmNvbTCCASIwDQYJKoZIhvcNAQEBBQADggEPADCCAQoCggEB
ANqXuMEuRfqQ94tlv44PmYbbuJN6d1qaYu5DozPfOrqKMUD5TRkY1+hZtmC+36Ze
EuwQplYK6O+eaMXAloXL9Ofo4oz5Ny6fo6vjN32dcwD3iCYuQY6YpNQlnpl2jb7K
yh8CQYWbkGQ+U3Yg7K2ewp2HjWLBR0ODzGrcej0csbQ2WJtVzm5ptAbRfdLQADQ0
Q9ZmQ2RU4vmCqHGN7xZdnCEoWUMlvec++DsRB94URyAEsU+Z7hDzRR7723HSszry
Q+3aZfqlu4iq852lRQGUYJ8KoGyUWGlynnREB93KyGchG+x/lgADAYWlJh/19CgM
ElY4s1bqTbCUrltlgSA5qZMCAwEAAaOBzTCByjAOBgNVHQ8BAf8EBAMCBaAwHQYD
VR0lBBYwFAYIKwYBBQUHAwEGCCsGAQUFBwMCMB8GA1UdIwQYMBaAFCiBJgXRNBo/
wXMPu5PPFRw/A79/MGMGCCsGAQUFBwEBBFcwVTAhBggrBgEFBQcwAYYVaHR0cDov
L29jc3AubXlzc2wuY29tMDAGCCsGAQUFBzAChiRodHRwOi8vY2EubXlzc2wuY29t
L215c3NsdGVzdHJzYS5jcnQwEwYDVR0RBAwwCoIIdGVzdC5jb20wDQYJKoZIhvcN
AQELBQADggEBABhk5x58ctbUkoM5z18bT8Ny0Ko9p0P6wn5XduK7JWD9QwjM5ZKr
kA39pHQU9D4sGhEhLR9SlWvSmrVQmSRn5tn03eHRXhhGv87IWmkTPHBYkoz8LP4L
ArYjAZpo9odmWpH6C+IkhqUw9nPg31na9wwVdUBCYxuIlL36PoII16FNsWwBnKMi
X81UCm+1UHp4qF3dT6s34ttEVNRoYw/u3rnwqVtnwTDs4svcLMaRyyNZrgV2RG5L
LC5tM9mrqvbKQIvQRxc47V1FV+t4jNun7se4St5nWEAavdLwmS1K/1QLb9UmYJOv
Nw8ocKgnHvrCoI59SQSO+oin+weDMchDK6U=
-----END CERTIFICATE-----
EOF
  		key              = <<EOF
-----BEGIN RSA PRIVATE KEY-----
MIIEpAIBAAKCAQEA2pe4wS5F+pD3i2W/jg+Zhtu4k3p3Wppi7kOjM986uooxQPlN
GRjX6Fm2YL7fpl4S7BCmVgro755oxcCWhcv05+jijPk3Lp+jq+M3fZ1zAPeIJi5B
jpik1CWemXaNvsrKHwJBhZuQZD5TdiDsrZ7CnYeNYsFHQ4PMatx6PRyxtDZYm1XO
bmm0BtF90tAANDRD1mZDZFTi+YKocY3vFl2cIShZQyW95z74OxEH3hRHIASxT5nu
EPNFHvvbcdKzOvJD7dpl+qW7iKrznaVFAZRgnwqgbJRYaXKedEQH3crIZyEb7H+W
AAMBhaUmH/X0KAwSVjizVupNsJSuW2WBIDmpkwIDAQABAoIBAQCK4uuYknYUBhfC
khtrf63kaaaUzbMX9g/1ozQGuUbvTu6MgdnioE5OavHd9mjTo+IR62JEORpXZSbc
vsjkqfopf2aye4X8MaIkjHGtdmSjsKLo32r31zSjNmPWzeSx3NcfbKeE5JqRlqgg
3jqC9eRhgsbqgDNvSkaPfxaLzbd67/+KSdituRNqMGvKCgyZAT63yLiO7ArdtEaY
Ij+BSECjABmhue+sBWtObmovI+MGJ7RetnBRaFh5/3I6rd0bY3dyhwab0A2rWuM7
T1usQSZ/Z8c4s1V2anQ8AgvcAe2bAfSSRoCUNwuPMtyj1LJVk2MaxaiLfpUNpKb7
r5P3fP2BAoGBAN18C/Tp9duDoAf+LYUtV4riXQ1CeCw/wxL6g9X0e+dnP7L4kLe4
m+/YSZUkv7IlRf56p4t9r0if2+w7u95zzXt3k7PLuFRigjSpxnZ1hrYKKctNY2Oj
urEUV+dkoekplFC0kSFtOFYaNwewaTV/fkWa0Apd/ZnccbViLB2zYOIZAoGBAPyo
ThxDE69gAOEiQm8B29bAi1lM98Dx69KSrOXP8Yf/mOUJyRnRphYVmYHKA/T5Gubt
Rn6o849Le4mJNWyyrgllg5QEMfShBBzndc5tL4ltsIrzQTKu/we/GlwxqRVccJ1B
Tn4+76gvMKpFvFEDtHQp9/XWy/FhYY3/VO7qTtaLAoGAUe/TKI7pIoVmTa6tvmgQ
y9OEYyRk+tG35CyDW0KwF+JtgVNNjnogTjGwvxkyRcBeTY+orgUYNIDXRmSu0tP6
f6O0I77I+Ybb7omkXyyJYo0N+yUtEK6AoYQKJRNohq6YLOcwDbKvNcNK+nA768u3
th5Yuo0dBa+07UpdUbuLqvkCgYEApLKN4Gx1S5AYYqmzhqs+hDoVXEwJANRytlx4
qoIn31BleYAsgFEipCjGXU2z0KAFwl0P5Ab8Zf99c0Vm9wlu258562XkrqO7i5/y
MnMIVtyTBbDWYlSi2IjhhRG2N79/hXMJ2M/r58WDQqucu27f1g15nt67KQkiz66O
zgMdC0sCgYAd3QLHQfHBxqlHBokcjdHxWoX2fkKwdQlKlKuk6Q+quyrY0dIF2dxr
/suURAMr4407dP4cjrG9LfWGGYfpcqt79/QDa7rbp9z6zdu6CU+RzqZyfgAtcd6r
1LeiSMDF5dMPJoxkrA9/aKMmp4UbYv/UTexUQ41tK/PFTG6fye44pA==
-----END RSA PRIVATE KEY-----
EOF
	}

	resource "alicloud_alb_acl" "default" {
  		count    = 2
  		acl_name = var.name
	}

	locals {
  		load_balancer_id       = alicloud_alb_load_balancer.default_3.id
  		server_group_id        = alicloud_alb_server_group.default_4.0.id
  		server_group_id_update = alicloud_alb_server_group.default_4.1.id
  		certificate_id         = join("", [alicloud_ssl_certificates_service_certificate.default.id, "-%s"])
  		certificate_id_update  = join("-", [alicloud_ssl_certificates_service_certificate.update.id, "%s"])
	}

	resource "alicloud_alb_listener" "quic" {
	  load_balancer_id     = local.load_balancer_id
	  listener_protocol    = "QUIC"
	  listener_port        = 443
	  listener_description = var.name
	  certificates {
		certificate_id = local.certificate_id_update
	  }
	  default_actions {
		type = "ForwardGroup"
		forward_group_config {
		  server_group_tuples {
			server_group_id = local.server_group_id
		  }
		}
	  }
	}

`, name, acctest.DefaultRegionToTest, acctest.DefaultRegionToTest)
}
