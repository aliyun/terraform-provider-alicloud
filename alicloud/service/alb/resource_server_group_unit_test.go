package alb

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestUnitAliCloudALBServerGroupSyncServersRetryPolicy(t *testing.T) {
	for _, tc := range []struct {
		name      string
		action    string
		firstCode string
		wantCalls int
	}{
		{
			name:      "add retries ResourceInConfiguring",
			action:    "AddServersToServerGroup",
			firstCode: "ResourceInConfiguring",
			wantCalls: 2,
		},
		{
			name:      "remove retries ResourceInConfiguring",
			action:    "RemoveServersFromServerGroup",
			firstCode: "ResourceInConfiguring",
			wantCalls: 2,
		},
		{
			name:      "remove retries backend server configuration conflict",
			action:    "RemoveServersFromServerGroup",
			firstCode: "ResourceInConfiguring.BackendServer",
			wantCalls: 2,
		},
		{
			name:      "add retries backend server configuration conflict",
			action:    "AddServersToServerGroup",
			firstCode: "ResourceInConfiguring.BackendServer",
			wantCalls: 2,
		},
		{
			name:      "remove keeps OperationDenied fail fast",
			action:    "RemoveServersFromServerGroup",
			firstCode: "OperationDenied.Ipv6ServerExists",
			wantCalls: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				if action != tc.action {
					t.Fatalf("unexpected action %s", action)
				}
				calls++
				code := "OperationDenied.Ipv6ServerExists"
				if calls == 1 {
					code = tc.firstCode
				}
				return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String(code), Message: tea.String(code)}
			})
			t.Cleanup(patches.Reset)
			patches.ApplyFunc(resourceServerGroupReadExWithContext, func(_ *schema.ResourceData, _ interface{}, _ context.Context, _ *error) error {
				return nil
			})

			d := testServerGroupSyncServersData(t, tc.action)
			err := resourceServerGroupSyncServers(d, &client.AliyunClient{RegionId: "cn-hangzhou"}, context.Background(), time.Now().Add(30*time.Second))
			if err == nil {
				t.Fatal("expected the terminal OperationDenied error")
			}
			if calls != tc.wantCalls {
				t.Fatalf("RpcPostWithContext calls = %d, want %d", calls, tc.wantCalls)
			}
		})
	}
}

func TestUnitAliCloudALBServerGroupIpv6DisableEniMultiIP(t *testing.T) {
	d := testServerGroupIpv6DisableEniMultiIPData(t)
	oldServers, newServers := d.GetChange("servers")
	if !serverGroupPlannedHasIpv6Backend(oldServers, newServers) {
		t.Fatal("an ambiguous computed ENI address must be treated as possibly IPv6")
	}

	var attributeCalls []string
	var serverSyncCalls []string
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, request map[string]interface{}) (map[string]interface{}, error) {
		if action != "UpdateServerGroupAttribute" {
			serverSyncCalls = append(serverSyncCalls, action)
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("UnexpectedServerSync"), Message: tea.String("UnexpectedServerSync")}
		}
		attributeCalls = append(attributeCalls, action)
		if enabled, ok := request["Ipv6Enabled"].(bool); !ok || enabled {
			t.Errorf("Ipv6Enabled = %#v, want false", request["Ipv6Enabled"])
		}
		return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("OperationDenied.Ipv6ServerExists"), Message: tea.String("OperationDenied.Ipv6ServerExists")}
	})
	t.Cleanup(patches.Reset)
	patches.ApplyFunc(resourceServerGroupReadExWithContext, func(_ *schema.ResourceData, _ interface{}, _ context.Context, _ *error) error {
		return nil
	})

	err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"})
	if err == nil || !strings.Contains(err.Error(), "OperationDenied.Ipv6ServerExists") {
		t.Fatalf("resourceServerGroupUpdate error = %v, want OperationDenied.Ipv6ServerExists", err)
	}
	if len(attributeCalls) != 1 {
		t.Fatalf("UpdateServerGroupAttribute calls = %d, want 1", len(attributeCalls))
	}
	if len(serverSyncCalls) != 0 {
		t.Fatalf("server mutations before the rejected attribute update = %v, want none", serverSyncCalls)
	}
}

func TestUnitAliCloudALBServerGroupRejectsInvalidSlowStartBeforeServerSync(t *testing.T) {
	oldServers := []map[string]interface{}{testServerGroupIPv6Backend()}
	d := testServerGroupUpdateData(t, oldServers, nil, map[string]string{
		"ipv6_enabled":                           "true",
		"scheduler":                              "Wrr",
		"slow_start_config.#":                    "1",
		"slow_start_config.0.slow_start_enabled": "false",
	}, map[string]*terraform.ResourceAttrDiff{
		"ipv6_enabled":                           {Old: "true", New: "false"},
		"scheduler":                              {Old: "Wrr", New: "Wlc"},
		"slow_start_config.#":                    {Old: "1", New: "1"},
		"slow_start_config.0.slow_start_enabled": {Old: "false", New: "true"},
	})

	rpcCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost", func(_ *client.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		rpcCalls++
		return nil, fmt.Errorf("unexpected legacy RPC")
	})
	t.Cleanup(patches.Reset)
	patches.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		rpcCalls++
		return nil, fmt.Errorf("unexpected context RPC")
	})

	err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"})
	if err == nil || !strings.Contains(err.Error(), "Mismatch.ServerGroupSchedulerAndSlowStartEnable") {
		t.Fatalf("resourceServerGroupUpdate error = %v, want local scheduler/slow-start mismatch", err)
	}
	if rpcCalls != 0 {
		t.Fatalf("RPC calls before invalid configuration rejection = %d, want 0", rpcCalls)
	}
}

func TestUnitAliCloudALBServerGroupSlowStartValidationSkipsUnchangedConfig(t *testing.T) {
	t.Run("no changes", func(t *testing.T) {
		d := testServerGroupUpdateData(t, nil, nil, map[string]string{
			"scheduler":                              "Wlc",
			"slow_start_config.#":                    "1",
			"slow_start_config.0.slow_start_enabled": "true",
		}, nil)
		if err := validateServerGroupSlowStartScheduler(d); err != nil {
			t.Fatalf("empty diff rejected existing slow_start_config: %v", err)
		}
	})

	for _, tc := range []struct {
		name             string
		diff             map[string]*terraform.ResourceAttrDiff
		wantRequestKey   string
		wantRequestValue string
	}{
		{
			name: "unrelated name update",
			diff: map[string]*terraform.ResourceAttrDiff{
				"server_group_name": {Old: "old-name", New: "new-name"},
			},
			wantRequestKey:   "ServerGroupName",
			wantRequestValue: "new-name",
		},
		{
			name: "scheduler only update",
			diff: map[string]*terraform.ResourceAttrDiff{
				"scheduler": {Old: "Wlc", New: "Sch"},
			},
			wantRequestKey:   "Scheduler",
			wantRequestValue: "Sch",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testServerGroupUpdateData(t, nil, nil, map[string]string{
				"server_group_name":                       "old-name",
				"scheduler":                               "Wlc",
				"slow_start_config.#":                     "1",
				"slow_start_config.0.slow_start_enabled":  "true",
				"slow_start_config.0.slow_start_duration": "30",
			}, tc.diff)
			if err := validateServerGroupSlowStartScheduler(d); err != nil {
				t.Fatalf("unchanged slow_start_config rejected: %v", err)
			}

			var attributeRequests []map[string]interface{}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, request map[string]interface{}) (map[string]interface{}, error) {
				switch action {
				case "UpdateServerGroupAttribute":
					attributeRequests = append(attributeRequests, request)
					return map[string]interface{}{}, nil
				case "ListServerGroups":
					return map[string]interface{}{
						"ServerGroups": []interface{}{
							map[string]interface{}{"ServerGroupId": d.Id(), "ServerGroupStatus": "Available"},
						},
					}, nil
				default:
					return nil, fmt.Errorf("unexpected context RPC action %s", action)
				}
			})
			t.Cleanup(patches.Reset)
			patches.ApplyFunc(resourceServerGroupReadExWithContext, func(_ *schema.ResourceData, _ interface{}, _ context.Context, _ *error) error {
				return nil
			})

			if err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"}); err != nil {
				t.Fatalf("resourceServerGroupUpdate error = %v", err)
			}
			if len(attributeRequests) != 1 {
				t.Fatalf("UpdateServerGroupAttribute calls = %d, want 1", len(attributeRequests))
			}
			request := attributeRequests[0]
			if got := fmt.Sprint(request[tc.wantRequestKey]); got != tc.wantRequestValue {
				t.Fatalf("%s = %q, want %q", tc.wantRequestKey, got, tc.wantRequestValue)
			}
			if _, ok := request["SlowStartConfig"]; ok {
				t.Fatal("unchanged slow_start_config was sent in UpdateServerGroupAttribute")
			}
		})
	}
}

func TestUnitAliCloudALBServerGroupRejectsAffinityModeChangeWhileIpv6Disabled(t *testing.T) {
	for _, target := range []string{"NonAffinity", "Affinity"} {
		t.Run(target, func(t *testing.T) {
			old := "Affinity"
			if target == old {
				old = "NonAffinity"
			}
			d := testServerGroupUpdateDataWithRawConfig(t, map[string]interface{}{
				"ipv6_enabled":             false,
				"ip_version_affinity_mode": target,
			}, nil, nil, map[string]string{
				"ipv6_enabled":             "false",
				"ip_version_affinity_mode": old,
			}, map[string]*terraform.ResourceAttrDiff{
				"ip_version_affinity_mode": {Old: old, New: target},
			})

			rpcCalls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost", func(_ *client.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				rpcCalls++
				return nil, fmt.Errorf("unexpected legacy RPC")
			})
			t.Cleanup(patches.Reset)
			patches.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				rpcCalls++
				return nil, fmt.Errorf("unexpected context RPC")
			})

			err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"})
			if err == nil || !strings.Contains(err.Error(), "Mismatch.IpVersionAffinityModeAndIpv6Enabled") {
				t.Fatalf("resourceServerGroupUpdate error = %v, want affinity/IPv6 mismatch", err)
			}
			if rpcCalls != 0 {
				t.Fatalf("RPC calls before invalid affinity update rejection = %d, want 0", rpcCalls)
			}
		})
	}

	t.Run("disable retains unchanged affinity", func(t *testing.T) {
		d := testServerGroupUpdateData(t, nil, nil, map[string]string{
			"ipv6_enabled":             "true",
			"ip_version_affinity_mode": "Affinity",
		}, map[string]*terraform.ResourceAttrDiff{
			"ipv6_enabled": {Old: "true", New: "false"},
		})
		if err := validateServerGroupAffinityMode(d, false); err != nil {
			t.Fatalf("unchanged affinity rejected while disabling IPv6: %v", err)
		}
	})

	t.Run("create rejects explicit affinity without ipv6", func(t *testing.T) {
		d := testServerGroupCreateDataWithRawConfig(t, map[string]interface{}{
			"server_group_name":        "sg-create-tail-update",
			"ipv6_enabled":             false,
			"ip_version_affinity_mode": "NonAffinity",
		})
		if err := validateServerGroupAffinityMode(d, true); err == nil || !strings.Contains(err.Error(), "Mismatch.IpVersionAffinityModeAndIpv6Enabled") {
			t.Fatalf("create explicit NonAffinity with IPv6 disabled error = %v, want mismatch rejection", err)
		}
	})
}

func TestUnitAliCloudALBServerGroupCreateAffinityRequiresIpv6(t *testing.T) {
	raw := func(affinity string, ipv6 *bool) map[string]interface{} {
		values := map[string]interface{}{
			"server_group_name": "sg-create-affinity",
			"health_check_config": []interface{}{map[string]interface{}{
				"health_check_enabled": false,
			}},
		}
		if affinity != "" {
			values["ip_version_affinity_mode"] = affinity
		}
		if ipv6 != nil {
			values["ipv6_enabled"] = *ipv6
		}
		return values
	}
	falseValue, trueValue := false, true
	for _, tc := range []struct {
		name     string
		affinity string
		ipv6     *bool
		wantErr  bool
	}{
		{"NonAffinity without ipv6", "NonAffinity", nil, true},
		{"Affinity without ipv6", "Affinity", nil, true},
		{"NonAffinity with ipv6 false", "NonAffinity", &falseValue, true},
		{"Affinity with ipv6 false", "Affinity", &falseValue, true},
		{"NonAffinity with ipv6 true", "NonAffinity", &trueValue, false},
		{"Affinity with ipv6 true", "Affinity", &trueValue, false},
		{"no affinity without ipv6", "", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testServerGroupCreateDataWithRawConfig(t, raw(tc.affinity, tc.ipv6))
			err := validateServerGroupAffinityMode(d, true)
			if tc.wantErr && (err == nil || !strings.Contains(err.Error(), "Mismatch.IpVersionAffinityModeAndIpv6Enabled")) {
				t.Fatalf("error = %v, want create affinity/ipv6 mismatch", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected create affinity validation error: %v", err)
			}
		})
	}
}

func TestUnitAliCloudALBServerGroupCreateRejectsAffinityWithoutRpc(t *testing.T) {
	for _, affinity := range []string{"NonAffinity", "Affinity"} {
		t.Run(affinity, func(t *testing.T) {
			d := testServerGroupCreateDataWithRawConfig(t, map[string]interface{}{
				"server_group_name": "sg-create-affinity-rpc",
				"health_check_config": []interface{}{map[string]interface{}{
					"health_check_enabled": false,
				}},
				"ip_version_affinity_mode": affinity,
			})
			rpcCalls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost", func(_ *client.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				rpcCalls++
				return nil, fmt.Errorf("unexpected legacy RPC")
			})
			t.Cleanup(patches.Reset)
			patches.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				rpcCalls++
				return nil, fmt.Errorf("unexpected context RPC")
			})

			err := resourceServerGroupCreate(d, &client.AliyunClient{RegionId: "cn-hangzhou"})
			if err == nil || !strings.Contains(err.Error(), "Mismatch.IpVersionAffinityModeAndIpv6Enabled") {
				t.Fatalf("resourceServerGroupCreate error = %v, want affinity/ipv6 mismatch", err)
			}
			if rpcCalls != 0 {
				t.Fatalf("RPC calls before rejected create = %d, want 0", rpcCalls)
			}
		})
	}
}

func TestUnitAliCloudALBServerGroupCreateAffinityCustomizeDiff(t *testing.T) {
	r := ResourceServerGroup()
	plan := func(ipv6 interface{}, affinity string) (*terraform.InstanceDiff, error) {
		raw := map[string]interface{}{
			"server_group_name": "sg-create-plan",
			"health_check_config": []interface{}{map[string]interface{}{
				"health_check_enabled": false,
			}},
			"ip_version_affinity_mode": affinity,
		}
		if ipv6 != nil {
			raw["ipv6_enabled"] = ipv6
		}
		state := &terraform.InstanceState{RawConfig: testServerGroupRawConfigValue(t, r, raw)}
		return r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(raw), nil)
	}
	for _, affinity := range []string{"NonAffinity", "Affinity"} {
		if _, err := plan(false, affinity); err == nil || !strings.Contains(err.Error(), "Mismatch.IpVersionAffinityModeAndIpv6Enabled") {
			t.Fatalf("create plan ipv6_enabled=false affinity=%s error = %v, want mismatch rejection", affinity, err)
		}
		if _, err := plan(true, affinity); err != nil {
			t.Fatalf("create plan ipv6_enabled=true affinity=%s error = %v, want accepted", affinity, err)
		}
	}
	if _, err := plan(nil, "NonAffinity"); err == nil || !strings.Contains(err.Error(), "Mismatch.IpVersionAffinityModeAndIpv6Enabled") {
		t.Fatalf("create plan with omitted ipv6_enabled error = %v, want mismatch rejection", err)
	}
	if _, err := plan("74D93920-ED26-11E3-AC10-0800200C9A66", "NonAffinity"); err != nil {
		t.Fatalf("create plan with unknown ipv6_enabled error = %v, want deferred to apply", err)
	}
}

func TestUnitAliCloudALBServerGroupAffinityModeCustomizeDiffUnknownIpv6(t *testing.T) {
	const unknownVariableValue = "74D93920-ED26-11E3-AC10-0800200C9A66"
	r := ResourceServerGroup()
	data := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"server_group_name": "sg-plan-unknown",
		"health_check_config": []interface{}{map[string]interface{}{
			"health_check_enabled": false,
		}},
		"ipv6_enabled":             true,
		"ip_version_affinity_mode": "NonAffinity",
	})
	data.SetId("sg-plan-unknown")
	state := data.State()
	plan := func(ipv6Enabled interface{}) (*terraform.InstanceDiff, error) {
		values := map[string]interface{}{
			"server_group_name": "sg-plan-unknown",
			"health_check_config": []interface{}{map[string]interface{}{
				"health_check_enabled": false,
			}},
			"ipv6_enabled":             ipv6Enabled,
			"ip_version_affinity_mode": "Affinity",
		}
		state.RawConfig = testServerGroupRawConfigValue(t, r, values)
		return r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(values), nil)
	}

	diff, err := plan(unknownVariableValue)
	if err != nil {
		t.Fatalf("unknown ipv6_enabled must not reject the affinity plan: %v", err)
	}
	if diff == nil {
		t.Fatal("unknown ipv6_enabled produced an empty affinity plan")
	}
	if attr := diff.Attributes["ipv6_enabled"]; attr == nil || !attr.NewComputed {
		t.Fatalf("ipv6_enabled plan = %#v, want NewComputed=true", attr)
	}

	if _, err := plan(true); err != nil {
		t.Fatalf("literal ipv6_enabled=true must remain a valid affinity plan: %v", err)
	}
	if _, err := plan(false); err == nil || !strings.Contains(err.Error(), "Mismatch.IpVersionAffinityModeAndIpv6Enabled") {
		t.Fatalf("literal ipv6_enabled=false must still reject the affinity plan: %v", err)
	}
}

func TestUnitAliCloudALBServerGroupReplaceAffinityCustomizeDiff(t *testing.T) {
	const unknownVariableValue = "74D93920-ED26-11E3-AC10-0800200C9A66"
	r := ResourceServerGroup()
	state := func(ipv6Enabled bool, affinity string) *terraform.InstanceState {
		values := map[string]interface{}{
			"server_group_name": "sg-replace-plan",
			"server_group_type": "Instance",
			"protocol":          "HTTP",
			"vpc_id":            "vpc-bp1existing",
			"health_check_config": []interface{}{map[string]interface{}{
				"health_check_enabled": false,
			}},
			"ipv6_enabled": ipv6Enabled,
		}
		if affinity != "" {
			values["ip_version_affinity_mode"] = affinity
		}
		d := schema.TestResourceDataRaw(t, r.Schema, values)
		d.SetId("sg-bp1existing")
		return d.State()
	}
	baseConfig := func() map[string]interface{} {
		return map[string]interface{}{
			"server_group_name": "sg-replace-plan",
			"vpc_id":            "vpc-bp1existing",
			"health_check_config": []interface{}{map[string]interface{}{
				"health_check_enabled": false,
			}},
		}
	}
	plan := func(t *testing.T, ipv6Enabled bool, affinity string, cfg map[string]interface{}) (*terraform.InstanceDiff, error) {
		t.Helper()
		s := state(ipv6Enabled, affinity)
		s.RawConfig = testServerGroupRawConfigValue(t, r, cfg)
		return r.SimpleDiff(context.Background(), s, terraform.NewResourceConfigRaw(cfg), nil)
	}

	for _, affinity := range []string{"Affinity", "NonAffinity"} {
		for field, forceNew := range map[string]map[string]interface{}{
			"protocol":          {"protocol": "HTTPS"},
			"server_group_type": {"server_group_type": "Ip"},
			"vpc_id":            {"vpc_id": "vpc-bp1replacement"},
		} {
			t.Run(fmt.Sprintf("%s_%s_explicit_retained", field, affinity), func(t *testing.T) {
				cfg := baseConfig()
				for k, v := range forceNew {
					cfg[k] = v
				}
				cfg["ipv6_enabled"] = false
				cfg["ip_version_affinity_mode"] = affinity
				if _, err := plan(t, false, affinity, cfg); err == nil || !strings.Contains(err.Error(), "Mismatch.IpVersionAffinityModeAndIpv6Enabled") {
					t.Fatalf("replace plan error = %v, want affinity/IPv6 mismatch rejection", err)
				}
			})
			t.Run(fmt.Sprintf("%s_%s_explicit_enabled", field, affinity), func(t *testing.T) {
				cfg := baseConfig()
				for k, v := range forceNew {
					cfg[k] = v
				}
				cfg["ipv6_enabled"] = true
				cfg["ip_version_affinity_mode"] = affinity
				diff, err := plan(t, false, affinity, cfg)
				if err != nil {
					t.Fatalf("replace plan with ipv6_enabled=true error = %v, want allowed", err)
				}
				if diff == nil || !diff.RequiresNew() {
					t.Fatalf("replace plan diff = %#v, want RequiresNew", diff)
				}
			})
			t.Run(fmt.Sprintf("%s_%s_inherited", field, affinity), func(t *testing.T) {
				cfg := baseConfig()
				for k, v := range forceNew {
					cfg[k] = v
				}
				cfg["ipv6_enabled"] = false
				diff, err := plan(t, false, affinity, cfg)
				if err != nil {
					t.Fatalf("replace plan with inherited affinity error = %v, want allowed", err)
				}
				if diff == nil || !diff.RequiresNew() {
					t.Fatalf("replace plan diff = %#v, want RequiresNew", diff)
				}
			})
		}
	}

	t.Run("unknown ipv6 replace with configured affinity", func(t *testing.T) {
		cfg := baseConfig()
		cfg["protocol"] = "HTTPS"
		cfg["ipv6_enabled"] = unknownVariableValue
		cfg["ip_version_affinity_mode"] = "Affinity"
		if _, err := plan(t, false, "Affinity", cfg); err == nil || !strings.Contains(err.Error(), "Mismatch.IpVersionAffinityModeAndIpv6Enabled") {
			t.Fatalf("unknown ipv6 replace plan error = %v, want affinity/IPv6 mismatch rejection", err)
		}
	})

	t.Run("replace without configured affinity", func(t *testing.T) {
		cfg := baseConfig()
		cfg["protocol"] = "HTTPS"
		diff, err := plan(t, false, "", cfg)
		if err != nil {
			t.Fatalf("replace plan without affinity error = %v, want allowed", err)
		}
		if diff == nil || !diff.RequiresNew() {
			t.Fatalf("replace plan without affinity diff = %#v, want RequiresNew", diff)
		}
	})

	t.Run("in-place update keeps retained affinity", func(t *testing.T) {
		cfg := baseConfig()
		cfg["server_group_name"] = "sg-replace-plan-renamed"
		diff, err := plan(t, false, "Affinity", cfg)
		if err != nil {
			t.Fatalf("in-place update plan error = %v, want allowed", err)
		}
		if diff == nil || diff.RequiresNew() {
			t.Fatalf("in-place update plan diff = %#v, want no replacement", diff)
		}
	})

	t.Run("explicit affinity allowed while ipv6 disabled without force new", func(t *testing.T) {
		for _, affinity := range []string{"Affinity", "NonAffinity"} {
			for name, mutate := range map[string]func(map[string]interface{}){
				"no-op":  func(map[string]interface{}) {},
				"rename": func(cfg map[string]interface{}) { cfg["server_group_name"] = "sg-replace-plan-renamed" },
			} {
				cfg := baseConfig()
				mutate(cfg)
				cfg["ipv6_enabled"] = false
				cfg["ip_version_affinity_mode"] = affinity
				diff, err := plan(t, false, affinity, cfg)
				if err != nil {
					t.Fatalf("%s/%s in-place plan error = %v, want allowed", name, affinity, err)
				}
				if diff != nil && diff.RequiresNew() {
					t.Fatalf("%s/%s in-place plan diff = %#v, want no replacement", name, affinity, diff)
				}
			}
		}
	})

	t.Run("explicit affinity change while ipv6 disabled without force new rejected", func(t *testing.T) {
		cfg := baseConfig()
		cfg["server_group_name"] = "sg-replace-plan-renamed"
		cfg["ipv6_enabled"] = false
		cfg["ip_version_affinity_mode"] = "NonAffinity"
		if _, err := plan(t, false, "Affinity", cfg); err == nil || !strings.Contains(err.Error(), "Mismatch.IpVersionAffinityModeAndIpv6Enabled") {
			t.Fatalf("affinity change plan error = %v, want affinity/IPv6 mismatch rejection", err)
		}
	})

	t.Run("disable ipv6 with explicit retained affinity allowed", func(t *testing.T) {
		cfg := baseConfig()
		cfg["ipv6_enabled"] = false
		cfg["ip_version_affinity_mode"] = "Affinity"
		diff, err := plan(t, true, "Affinity", cfg)
		if err != nil {
			t.Fatalf("explicit retained affinity disable plan error = %v, want allowed", err)
		}
		if diff != nil && diff.RequiresNew() {
			t.Fatalf("explicit retained affinity disable plan diff = %#v, want no replacement", diff)
		}
	})

	t.Run("unknown ipv6 update keeps explicit affinity plan", func(t *testing.T) {
		cfg := baseConfig()
		cfg["server_group_name"] = "sg-replace-plan-renamed"
		cfg["ipv6_enabled"] = unknownVariableValue
		cfg["ip_version_affinity_mode"] = "Affinity"
		if _, err := plan(t, true, "NonAffinity", cfg); err != nil {
			t.Fatalf("unknown ipv6 update plan error = %v, want allowed", err)
		}
	})

	t.Run("omitted ipv6 with explicit affinity on existing resource", func(t *testing.T) {
		cfg := baseConfig()
		cfg["protocol"] = "HTTPS"
		cfg["ip_version_affinity_mode"] = "Affinity"
		if _, err := plan(t, true, "Affinity", cfg); err == nil || !strings.Contains(err.Error(), "Mismatch.IpVersionAffinityModeAndIpv6Enabled") {
			t.Fatalf("force new plan error = %v, want affinity/IPv6 mismatch rejection", err)
		}
		for name, mutate := range map[string]func(map[string]interface{}){
			"no-op":  func(map[string]interface{}) {},
			"rename": func(cfg map[string]interface{}) { cfg["server_group_name"] = "sg-replace-plan-renamed" },
		} {
			planCfg := baseConfig()
			mutate(planCfg)
			planCfg["ip_version_affinity_mode"] = "Affinity"
			diff, err := plan(t, true, "Affinity", planCfg)
			if err != nil {
				t.Fatalf("%s plan error = %v, want allowed with retained ipv6_enabled=true", name, err)
			}
			if diff != nil && diff.RequiresNew() {
				t.Fatalf("%s plan diff = %#v, want no replacement", name, diff)
			}
		}
	})
}

func TestUnitAliCloudALBServerGroupUpdateAllowsExplicitAffinityInPlace(t *testing.T) {
	for _, tc := range []struct {
		name       string
		rawConfig  map[string]interface{}
		stateAttrs map[string]string
		diffAttrs  map[string]*terraform.ResourceAttrDiff
		wantKey    string
		wantValue  string
	}{
		{
			name: "rename keeps explicit default affinity with ipv6 disabled",
			rawConfig: map[string]interface{}{
				"server_group_name":        "new-name",
				"ipv6_enabled":             false,
				"ip_version_affinity_mode": "NonAffinity",
			},
			stateAttrs: map[string]string{
				"server_group_name":        "old-name",
				"ipv6_enabled":             "false",
				"ip_version_affinity_mode": "NonAffinity",
			},
			diffAttrs: map[string]*terraform.ResourceAttrDiff{
				"server_group_name": {Old: "old-name", New: "new-name"},
			},
			wantKey:   "ServerGroupName",
			wantValue: "new-name",
		},
		{
			name: "disable ipv6 keeps explicit affinity",
			rawConfig: map[string]interface{}{
				"server_group_name":        "old-name",
				"ipv6_enabled":             false,
				"ip_version_affinity_mode": "Affinity",
			},
			stateAttrs: map[string]string{
				"server_group_name":        "old-name",
				"ipv6_enabled":             "true",
				"ip_version_affinity_mode": "Affinity",
			},
			diffAttrs: map[string]*terraform.ResourceAttrDiff{
				"ipv6_enabled": {Old: "true", New: "false"},
			},
			wantKey:   "Ipv6Enabled",
			wantValue: "false",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testServerGroupUpdateDataWithRawConfig(t, tc.rawConfig, nil, nil, tc.stateAttrs, tc.diffAttrs)
			var writes []map[string]interface{}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, request map[string]interface{}) (map[string]interface{}, error) {
				switch action {
				case "UpdateServerGroupAttribute":
					writes = append(writes, request)
					return map[string]interface{}{}, nil
				case "ListServerGroups":
					return map[string]interface{}{
						"ServerGroups": []interface{}{
							map[string]interface{}{"ServerGroupId": d.Id(), "ServerGroupStatus": "Available"},
						},
					}, nil
				default:
					return nil, fmt.Errorf("unexpected RPC action %s", action)
				}
			})
			t.Cleanup(patches.Reset)
			readCalls := 0
			patches.ApplyFunc(resourceServerGroupReadExWithContext, func(_ *schema.ResourceData, _ interface{}, _ context.Context, _ *error) error {
				readCalls++
				return nil
			})

			if err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"}); err != nil {
				t.Fatalf("resourceServerGroupUpdate error = %v, want allowed", err)
			}
			if len(writes) != 1 {
				t.Fatalf("UpdateServerGroupAttribute calls = %d, want 1", len(writes))
			}
			if got := fmt.Sprint(writes[0][tc.wantKey]); got != tc.wantValue {
				t.Fatalf("%s = %q, want %q", tc.wantKey, got, tc.wantValue)
			}
			if _, ok := writes[0]["IpVersionAffinityMode"]; ok {
				t.Fatalf("unchanged affinity was sent: %#v", writes[0])
			}
			if tc.wantKey != "Ipv6Enabled" {
				if _, ok := writes[0]["Ipv6Enabled"]; ok {
					t.Fatalf("unchanged ipv6_enabled was sent: %#v", writes[0])
				}
			}
			if readCalls != 1 {
				t.Fatalf("final refresh calls = %d, want 1", readCalls)
			}
		})
	}
}

func TestUnitAliCloudALBServerGroupInheritedAffinityIgnored(t *testing.T) {
	r := ResourceServerGroup()
	attributes := func() map[string]*terraform.ResourceAttrDiff {
		return map[string]*terraform.ResourceAttrDiff{
			"ip_version_affinity_mode": {Old: "NonAffinity", New: "NonAffinity"},
			"ipv6_enabled":             {Old: "false", New: "false"},
			"protocol":                 {Old: "HTTP", New: "HTTPS", RequiresNew: true},
		}
	}
	inherited := &terraform.InstanceDiff{
		Attributes: attributes(),
		RawConfig: testServerGroupRawConfigValue(t, r, map[string]interface{}{
			"server_group_name": "sg-inherited-affinity",
		}),
	}
	d, err := schema.InternalMap(r.Schema).Data(nil, inherited)
	if err != nil {
		t.Fatalf("build inherited ResourceData: %s", err)
	}
	if err := validateServerGroupAffinityMode(d, true); err != nil {
		t.Fatalf("inherited affinity must not be treated as configured: %v", err)
	}

	explicit := &terraform.InstanceDiff{
		Attributes: attributes(),
		RawConfig: testServerGroupRawConfigValue(t, r, map[string]interface{}{
			"server_group_name":        "sg-explicit-affinity",
			"ip_version_affinity_mode": "NonAffinity",
		}),
	}
	d, err = schema.InternalMap(r.Schema).Data(nil, explicit)
	if err != nil {
		t.Fatalf("build explicit ResourceData: %s", err)
	}
	if err := validateServerGroupAffinityMode(d, true); err == nil || !strings.Contains(err.Error(), "Mismatch.IpVersionAffinityModeAndIpv6Enabled") {
		t.Fatalf("explicit affinity create error = %v, want mismatch rejection", err)
	}
}

func TestUnitAliCloudALBServerGroupResolvedFalseAffinityFailurePreservesState(t *testing.T) {
	const unknownVariableValue = "74D93920-ED26-11E3-AC10-0800200C9A66"
	r := ResourceServerGroup()
	data := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"server_group_name": "sg-apply-resolved-false",
		"health_check_config": []interface{}{map[string]interface{}{
			"health_check_enabled": false,
		}},
		"ipv6_enabled":             true,
		"ip_version_affinity_mode": "Affinity",
	})
	data.SetId("sg-apply-resolved-false")
	state := data.State()
	resolvedConfig := map[string]interface{}{
		"server_group_name": "sg-apply-resolved-false",
		"health_check_config": []interface{}{map[string]interface{}{
			"health_check_enabled": false,
		}},
		"ipv6_enabled":             unknownVariableValue,
		"ip_version_affinity_mode": "NonAffinity",
	}
	state.RawConfig = testServerGroupRawConfigValue(t, r, resolvedConfig)
	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(resolvedConfig), nil)
	if err != nil {
		t.Fatalf("build unknown ipv6_enabled plan: %v", err)
	}
	if diff == nil || diff.Attributes["ipv6_enabled"] == nil || !diff.Attributes["ipv6_enabled"].NewComputed {
		t.Fatalf("ipv6_enabled plan = %#v, want NewComputed=true", diff)
	}
	diff.Attributes["ipv6_enabled"].New = "false"
	diff.Attributes["ipv6_enabled"].NewComputed = false

	rpcCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost", func(_ *client.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		rpcCalls++
		return nil, fmt.Errorf("unexpected legacy RPC")
	})
	t.Cleanup(patches.Reset)
	patches.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		rpcCalls++
		return nil, fmt.Errorf("unexpected context RPC")
	})

	gotState, diags := r.Apply(context.Background(), state, diff, &client.AliyunClient{RegionId: "cn-hangzhou"})
	if !diags.HasError() || len(diags) == 0 || !strings.Contains(diags[0].Summary, "Mismatch.IpVersionAffinityModeAndIpv6Enabled") {
		t.Fatalf("Apply diagnostics = %#v, want resolved-false affinity/IPv6 mismatch", diags)
	}
	if rpcCalls != 0 {
		t.Fatalf("RPC calls before resolved-false rejection = %d, want 0", rpcCalls)
	}
	if gotState == nil {
		t.Fatal("Apply returned nil state after resolved-false rejection")
	}
	if gotState.Attributes["ipv6_enabled"] != "true" || gotState.Attributes["ip_version_affinity_mode"] != "Affinity" {
		t.Fatalf("state after resolved-false rejection = %#v, want old ipv6_enabled=true and affinity=Affinity", gotState.Attributes)
	}
}

func TestUnitAliCloudALBServerGroupRefreshesStateAfterPreSyncAttributeFailure(t *testing.T) {
	d := testServerGroupUpdateData(t, []map[string]interface{}{testServerGroupIPv6Backend()}, nil, map[string]string{
		"ipv6_enabled": "true",
	}, map[string]*terraform.ResourceAttrDiff{
		"ipv6_enabled": {Old: "true", New: "false"},
	})

	var calls []string
	readCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		calls = append(calls, action)
		switch action {
		case "RemoveServersFromServerGroup":
			return map[string]interface{}{}, nil
		case "ListServerGroups":
			return map[string]interface{}{
				"ServerGroups": []interface{}{
					map[string]interface{}{"ServerGroupId": d.Id(), "ServerGroupStatus": "Available"},
				},
			}, nil
		case "UpdateServerGroupAttribute":
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("TerminalAttributeFailure"), Message: tea.String("TerminalAttributeFailure")}
		default:
			return nil, fmt.Errorf("unexpected RPC action %s", action)
		}
	})
	t.Cleanup(patches.Reset)
	patches.ApplyFunc(resourceServerGroupReadExWithContext, func(d *schema.ResourceData, _ interface{}, _ context.Context, _ *error) error {
		readCalls++
		if err := d.Set("servers", []map[string]interface{}{}); err != nil {
			return err
		}
		return d.Set("ipv6_enabled", true)
	})

	err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"})
	if err == nil || !strings.Contains(err.Error(), "TerminalAttributeFailure") {
		t.Fatalf("resourceServerGroupUpdate error = %v, want TerminalAttributeFailure", err)
	}
	wantCalls := []string{"RemoveServersFromServerGroup", "ListServerGroups", "UpdateServerGroupAttribute"}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("RPC calls = %v, want %v", calls, wantCalls)
	}
	if readCalls != 1 {
		t.Fatalf("state refresh calls = %d, want 1", readCalls)
	}
	state := d.State()
	if state == nil {
		t.Fatal("state is nil after a failed update of an existing server group")
	}
	if state.Attributes["servers.#"] != "0" || state.Attributes["ipv6_enabled"] != "true" {
		t.Fatalf("state after failed update = %#v, want remote empty servers and ipv6_enabled=true", state.Attributes)
	}
}

func TestUnitAliCloudALBServerGroupReadFailureAfterPreSyncPreservesState(t *testing.T) {
	d := testServerGroupUpdateData(t, []map[string]interface{}{testServerGroupIPv6Backend()}, nil, map[string]string{
		"ipv6_enabled": "true",
	}, map[string]*terraform.ResourceAttrDiff{
		"ipv6_enabled": {Old: "true", New: "false"},
	})

	var calls []string
	readCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		calls = append(calls, action)
		switch action {
		case "RemoveServersFromServerGroup":
			return map[string]interface{}{}, nil
		case "ListServerGroups":
			return map[string]interface{}{
				"ServerGroups": []interface{}{
					map[string]interface{}{"ServerGroupId": d.Id(), "ServerGroupStatus": "Available"},
				},
			}, nil
		case "UpdateServerGroupAttribute":
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("TerminalAttributeFailure"), Message: tea.String("TerminalAttributeFailure")}
		default:
			return nil, fmt.Errorf("unexpected RPC action %s", action)
		}
	})
	t.Cleanup(patches.Reset)
	patches.ApplyFunc(resourceServerGroupReadExWithContext, func(_ *schema.ResourceData, _ interface{}, _ context.Context, _ *error) error {
		readCalls++
		return fmt.Errorf("TerminalReadFailure")
	})

	err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"})
	if err == nil || !strings.Contains(err.Error(), "TerminalAttributeFailure") || !strings.Contains(err.Error(), "TerminalReadFailure") {
		t.Fatalf("resourceServerGroupUpdate error = %v, want attribute and reconciliation read failures", err)
	}
	wantCalls := []string{"RemoveServersFromServerGroup", "ListServerGroups", "UpdateServerGroupAttribute"}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("RPC calls = %v, want %v", calls, wantCalls)
	}
	if readCalls != 1 {
		t.Fatalf("state refresh calls = %d, want 1", readCalls)
	}
	state := d.State()
	if state == nil {
		t.Fatal("state is nil after reconciliation read failure")
	}
	if state.Attributes["servers.#"] != "1" || state.Attributes["ipv6_enabled"] != "true" {
		t.Fatalf("state after reconciliation read failure = %#v, want old servers and ipv6_enabled=true", state.Attributes)
	}
}

func TestUnitAliCloudALBServerGroupHealthTemplateRetriesServerGroupConflict(t *testing.T) {
	d := testServerGroupUpdateData(t, nil, nil, map[string]string{
		"health_check_template_id": "hct-old",
	}, map[string]*terraform.ResourceAttrDiff{
		"health_check_template_id": {Old: "hct-old", New: "hct-new"},
	})

	var clientTokens []string
	readCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, request map[string]interface{}) (map[string]interface{}, error) {
		if action != "ApplyHealthCheckTemplateToServerGroup" {
			return nil, fmt.Errorf("unexpected RPC action %s", action)
		}
		if got := fmt.Sprint(request["ServerGroupId"]); got != "sg-update-unit" {
			t.Fatalf("ServerGroupId = %q, want sg-update-unit", got)
		}
		if got := fmt.Sprint(request["HealthCheckTemplateId"]); got != "hct-new" {
			t.Fatalf("HealthCheckTemplateId = %q, want hct-new", got)
		}
		clientTokens = append(clientTokens, fmt.Sprint(request["ClientToken"]))
		if len(clientTokens) == 1 {
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("IncorrectStatus.ServerGroup"), Message: tea.String("IncorrectStatus.ServerGroup")}
		}
		return map[string]interface{}{}, nil
	})
	t.Cleanup(patches.Reset)
	patches.ApplyFunc(resourceServerGroupReadExWithContext, func(_ *schema.ResourceData, _ interface{}, opCtx context.Context, _ *error) error {
		readCalls++
		if _, ok := opCtx.Deadline(); !ok {
			t.Fatal("final update read has no operation deadline")
		}
		return opCtx.Err()
	})

	if err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"}); err != nil {
		t.Fatalf("resourceServerGroupUpdate error = %v, want transient conflict retry then success", err)
	}
	if len(clientTokens) != 2 {
		t.Fatalf("ApplyHealthCheckTemplateToServerGroup calls = %d, want 2", len(clientTokens))
	}
	if clientTokens[0] == "" || clientTokens[0] != clientTokens[1] {
		t.Fatalf("ClientToken values = %q, want one stable non-empty token", clientTokens)
	}
	if readCalls != 1 {
		t.Fatalf("final update read calls = %d, want 1", readCalls)
	}
}

func TestUnitAliCloudALBServerGroupTerminalHealthTemplateFailurePreservesState(t *testing.T) {
	r := ResourceServerGroup()
	rawConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
		"server_group_name": "sg-template-failure",
		"health_check_config": []interface{}{map[string]interface{}{
			"health_check_enabled": false,
		}},
		"health_check_template_id": "hct-new",
	})
	data := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"server_group_name": "sg-template-failure",
		"health_check_config": []interface{}{map[string]interface{}{
			"health_check_enabled": false,
		}},
		"health_check_template_id": "hct-old",
	})
	data.SetId("sg-template-failure")
	state := data.State()
	diff, err := r.Diff(context.Background(), state, rawConfig, nil)
	if err != nil || diff == nil {
		t.Fatalf("build health template diff = %v, diff=%#v", err, diff)
	}

	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		if action != "ApplyHealthCheckTemplateToServerGroup" {
			return nil, fmt.Errorf("unexpected RPC action %s", action)
		}
		return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("TerminalHealthTemplateFailure"), Message: tea.String("TerminalHealthTemplateFailure")}
	})
	t.Cleanup(patches.Reset)
	patches.ApplyFunc(resourceServerGroupReadExWithContext, func(_ *schema.ResourceData, _ interface{}, _ context.Context, _ *error) error {
		return nil
	})

	gotState, diags := r.Apply(context.Background(), state, diff, &client.AliyunClient{RegionId: "cn-hangzhou"})
	if !diags.HasError() || len(diags) == 0 || !strings.Contains(diags[0].Summary, "TerminalHealthTemplateFailure") {
		t.Fatalf("Apply diagnostics = %#v, want terminal health template failure", diags)
	}
	if gotState == nil || gotState.Attributes["health_check_template_id"] != "hct-old" {
		t.Fatalf("state after terminal health template failure = %#v, want hct-old", gotState)
	}
	nextDiff, err := r.Diff(context.Background(), gotState, rawConfig, nil)
	if err != nil {
		t.Fatalf("build post-failure diff: %v", err)
	}
	if nextDiff == nil || nextDiff.Attributes["health_check_template_id"] == nil || nextDiff.Attributes["health_check_template_id"].New != "hct-new" {
		t.Fatalf("post-failure diff = %#v, want health template retry to hct-new", nextDiff)
	}
}

func TestUnitAliCloudALBServerGroupServersNotFoundDuringReconciliationPreservesState(t *testing.T) {
	d := testServerGroupUpdateData(t, []map[string]interface{}{testServerGroupIPv6Backend()}, nil, map[string]string{
		"ipv6_enabled": "true",
	}, map[string]*terraform.ResourceAttrDiff{
		"ipv6_enabled": {Old: "true", New: "false"},
	})

	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		switch action {
		case "RemoveServersFromServerGroup":
			return map[string]interface{}{}, nil
		case "ListServerGroups":
			return map[string]interface{}{
				"ServerGroups": []interface{}{
					map[string]interface{}{"ServerGroupId": d.Id(), "ServerGroupStatus": "Available"},
				},
			}, nil
		case "UpdateServerGroupAttribute":
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("TerminalAttributeFailure"), Message: tea.String("TerminalAttributeFailure")}
		default:
			return nil, fmt.Errorf("unexpected RPC action %s", action)
		}
	})
	t.Cleanup(patches.Reset)
	patches.ApplyFunc(resourceServerGroupReadExWithContext, func(d *schema.ResourceData, _ interface{}, _ context.Context, serversReadErr *error) error {
		if err := d.Set("servers", []map[string]interface{}{}); err != nil {
			return err
		}
		*serversReadErr = fmt.Errorf("ResourceNotFound.ServerGroup")
		return nil
	})

	err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"})
	if err == nil || !strings.Contains(err.Error(), "TerminalAttributeFailure") || !strings.Contains(err.Error(), "ResourceNotFound.ServerGroup") {
		t.Fatalf("resourceServerGroupUpdate error = %v, want attribute and servers read failures", err)
	}
	state := d.State()
	if state == nil || state.Attributes["servers.#"] != "1" || state.Attributes["ipv6_enabled"] != "true" {
		t.Fatalf("state after incomplete reconciliation = %#v, want old servers and ipv6_enabled=true", state)
	}
}

func TestUnitAliCloudALBServerGroupSecondReconciliationFailurePreservesState(t *testing.T) {
	d := testServerGroupUpdateData(t, nil, []map[string]interface{}{testServerGroupIPv4Backend()}, map[string]string{
		"health_check_template_id": "hct-old",
	}, map[string]*terraform.ResourceAttrDiff{
		"health_check_template_id": {Old: "hct-old", New: "hct-new"},
	})

	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		switch action {
		case "ApplyHealthCheckTemplateToServerGroup":
			return map[string]interface{}{}, nil
		case "AddServersToServerGroup":
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("TerminalServerBatchFailure"), Message: tea.String("TerminalServerBatchFailure")}
		default:
			return nil, fmt.Errorf("unexpected RPC action %s", action)
		}
	})
	t.Cleanup(patches.Reset)
	readCalls := 0
	patches.ApplyFunc(resourceServerGroupReadExWithContext, func(_ *schema.ResourceData, _ interface{}, _ context.Context, _ *error) error {
		readCalls++
		if readCalls == 2 {
			return fmt.Errorf("SecondReconciliationReadFailure")
		}
		return nil
	})

	err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"})
	if err == nil || !strings.Contains(err.Error(), "TerminalServerBatchFailure") || !strings.Contains(err.Error(), "SecondReconciliationReadFailure") {
		t.Fatalf("resourceServerGroupUpdate error = %v, want batch and second reconciliation failures", err)
	}
	if readCalls != 2 {
		t.Fatalf("reconciliation read calls = %d, want 2", readCalls)
	}
	state := d.State()
	if state == nil || state.Attributes["health_check_template_id"] != "hct-old" || state.Attributes["servers.#"] != "0" {
		t.Fatalf("state after second reconciliation failure = %#v, want old template and servers", state)
	}
}

func TestUnitAliCloudALBServerGroupMoveResourceGroupNotExistRetries(t *testing.T) {
	d := testServerGroupUpdateData(t, nil, nil, map[string]string{
		"resource_group_id": "rg-old",
	}, map[string]*terraform.ResourceAttrDiff{
		"resource_group_id": {Old: "rg-old", New: "rg-missing"},
	})

	moveCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&schema.ResourceData{}), "Timeout", func(_ *schema.ResourceData, _ string) time.Duration {
		return 5 * time.Second
	})
	t.Cleanup(patches.Reset)
	patches.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		if action != "MoveResourceGroup" {
			return nil, fmt.Errorf("unexpected RPC action %s", action)
		}
		moveCalls++
		if moveCalls == 1 {
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("NotExist.ResourceGroup"), Message: tea.String("NotExist.ResourceGroup")}
		}
		return map[string]interface{}{}, nil
	})
	patches.ApplyFunc(resourceServerGroupReadExWithContext, func(_ *schema.ResourceData, _ interface{}, _ context.Context, _ *error) error {
		return nil
	})

	if err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"}); err != nil {
		t.Fatalf("resourceServerGroupUpdate error = %v, want NotExist.ResourceGroup retried then success", err)
	}
	if moveCalls != 2 {
		t.Fatalf("MoveResourceGroup calls = %d, want 2", moveCalls)
	}
}

func TestUnitAliCloudALBServerGroupUpdateKeepsAppliedStateWhenFinalReadFails(t *testing.T) {
	oldServer := testServerGroupIPv4Backend()
	newServer := testServerGroupIPv4Backend()
	newServer["weight"] = 20
	d := testServerGroupUpdateData(t, []map[string]interface{}{oldServer}, []map[string]interface{}{newServer}, map[string]string{
		"server_group_name": "old-name",
	}, map[string]*terraform.ResourceAttrDiff{
		"server_group_name": {Old: "old-name", New: "new-name"},
	})

	var actions []string
	readCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		switch action {
		case "UpdateServerGroupAttribute", "UpdateServerGroupServersAttribute":
			actions = append(actions, action)
			return map[string]interface{}{}, nil
		case "ListServerGroups":
			return map[string]interface{}{
				"ServerGroups": []interface{}{
					map[string]interface{}{"ServerGroupId": d.Id(), "ServerGroupStatus": "Available"},
				},
			}, nil
		default:
			return nil, fmt.Errorf("unexpected RPC action %s", action)
		}
	})
	t.Cleanup(patches.Reset)
	patches.ApplyFunc(resourceServerGroupReadExWithContext, func(_ *schema.ResourceData, _ interface{}, _ context.Context, _ *error) error {
		readCalls++
		return fmt.Errorf("TerminalFinalReadFailure")
	})

	if err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"}); err != nil {
		t.Fatalf("resourceServerGroupUpdate error = %v, want nil after completed writes", err)
	}
	if !reflect.DeepEqual(actions, []string{"UpdateServerGroupAttribute", "UpdateServerGroupServersAttribute"}) {
		t.Fatalf("RPC actions = %v, want attribute and server attribute updates", actions)
	}
	if readCalls != 1 {
		t.Fatalf("final refresh calls = %d, want 1", readCalls)
	}
	state := d.State()
	if state == nil {
		t.Fatal("state is nil after completed update with failed final read")
	}
	if state.Attributes["server_group_name"] != "new-name" {
		t.Fatalf("server_group_name = %q, want new-name", state.Attributes["server_group_name"])
	}
	hash := schema.HashResource(ResourceServerGroup().Schema["servers"].Elem.(*schema.Resource))
	weightKey := fmt.Sprintf("servers.%d.weight", hash(newServer))
	if state.Attributes[weightKey] != "20" {
		t.Fatalf("%s = %q, want 20 (applied weight kept in state)", weightKey, state.Attributes[weightKey])
	}
}

func TestUnitAliCloudALBServerGroupUpdateUsesSingleDeadline(t *testing.T) {
	oldServer := testServerGroupIPv4Backend()
	newServer := testServerGroupIPv4Backend()
	newServer["weight"] = 20
	d := testServerGroupUpdateData(t, []map[string]interface{}{oldServer}, []map[string]interface{}{newServer}, map[string]string{
		"server_group_name": "old-name",
		"resource_group_id": "rg-old",
	}, map[string]*terraform.ResourceAttrDiff{
		"server_group_name": {Old: "old-name", New: "new-name"},
		"resource_group_id": {Old: "rg-old", New: "rg-new"},
	})

	attributeCalls := 0
	moveCalls := 0
	serverSyncCalls := 0
	readCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&schema.ResourceData{}), "Timeout", func(_ *schema.ResourceData, _ string) time.Duration {
		return 25 * time.Millisecond
	})
	t.Cleanup(patches.Reset)
	patches.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, ctx context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		switch action {
		case "UpdateServerGroupAttribute":
			attributeCalls++
			<-ctx.Done()
			return nil, ctx.Err()
		case "MoveResourceGroup":
			moveCalls++
			return map[string]interface{}{}, nil
		case "AddServersToServerGroup", "RemoveServersFromServerGroup":
			serverSyncCalls++
			return map[string]interface{}{}, nil
		default:
			return nil, fmt.Errorf("unexpected RPC action %s", action)
		}
	})
	patches.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost", func(_ *client.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		switch action {
		case "UpdateServerGroupAttribute":
			attributeCalls++
			time.Sleep(35 * time.Millisecond)
			return map[string]interface{}{}, nil
		case "MoveResourceGroup":
			moveCalls++
			return map[string]interface{}{}, nil
		default:
			return nil, fmt.Errorf("unexpected legacy RPC action %s", action)
		}
	})
	patches.ApplyMethod(reflect.TypeOf(&AlbServiceV2{}), "AlbServerGroupStateRefreshFuncWithContext", func(_ *AlbServiceV2, _ context.Context, _, _ string, _ []string) retry.StateRefreshFunc {
		return func() (interface{}, string, error) {
			return map[string]interface{}{}, "Available", nil
		}
	})
	patches.ApplyFunc(resourceServerGroupReadExWithContext, func(_ *schema.ResourceData, _ interface{}, opCtx context.Context, _ *error) error {
		readCalls++
		if opCtx.Err() == nil {
			t.Fatal("reconciliation read received an active context after the update deadline")
		}
		return opCtx.Err()
	})

	err := resourceServerGroupUpdate(d, &client.AliyunClient{RegionId: "cn-hangzhou"})
	if err == nil || !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("resourceServerGroupUpdate error = %v, want shared deadline exhaustion", err)
	}
	if attributeCalls != 1 {
		t.Fatalf("UpdateServerGroupAttribute calls = %d, want 1", attributeCalls)
	}
	if moveCalls != 0 {
		t.Fatalf("MoveResourceGroup calls after the operation deadline = %d, want 0", moveCalls)
	}
	if serverSyncCalls != 0 {
		t.Fatalf("server RPC calls after the operation deadline = %d, want 0", serverSyncCalls)
	}
	if readCalls != 1 {
		t.Fatalf("reconciliation read calls = %d, want 1", readCalls)
	}
}

func TestUnitAliCloudALBServerGroupReadStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, opCtx context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		calls++
		cancel()
		return nil, opCtx.Err()
	})
	t.Cleanup(patches.Reset)

	_, err := (&AlbServiceV2{client: &client.AliyunClient{RegionId: "cn-hangzhou"}}).DescribeAlbServerGroupWithContext(ctx, "sg-read-cancel")
	if err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("DescribeAlbServerGroupWithContext error = %v, want context cancellation", err)
	}
	if calls != 1 {
		t.Fatalf("ListServerGroups calls = %d, want 1", calls)
	}
}

func TestUnitAliCloudALBServerGroupUpdateWaitStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, opCtx context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		if action != "ListServerGroups" {
			return nil, fmt.Errorf("unexpected RPC action %s", action)
		}
		calls++
		cancel()
		return nil, opCtx.Err()
	})
	t.Cleanup(patches.Reset)

	deadline, _ := ctx.Deadline()
	albServiceV2 := AlbServiceV2{client: &client.AliyunClient{RegionId: "cn-hangzhou"}}
	refresh := albServiceV2.AlbServerGroupStateRefreshFuncWithContext(ctx, "sg-wait-cancel", "ServerGroupStatus", []string{})
	stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, time.Until(deadline), time.Millisecond, refresh)
	_, err := stateConf.WaitForStateContext(ctx)
	if err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("WaitForStateContext error = %v, want context cancellation", err)
	}
	if calls != 1 {
		t.Fatalf("ListServerGroups calls after cancellation = %d, want 1", calls)
	}
}

func TestUnitAliCloudALBServerGroupReadPaginationStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		if action != "ListServerGroupServers" {
			return nil, fmt.Errorf("unexpected RPC action %s", action)
		}
		calls++
		cancel()
		return map[string]interface{}{
			"Servers":   []interface{}{map[string]interface{}{"ServerId": "server-1"}},
			"NextToken": "next-page",
		}, nil
	})
	t.Cleanup(patches.Reset)

	_, err := (&AlbServiceV2{client: &client.AliyunClient{RegionId: "cn-hangzhou"}}).DescribeServerGroupListServerGroupServersWithContext(ctx, "sg-pagination-cancel")
	if err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("DescribeServerGroupListServerGroupServersWithContext error = %v, want context cancellation", err)
	}
	if calls != 1 {
		t.Fatalf("ListServerGroupServers calls after cancellation = %d, want 1", calls)
	}
}

func testServerGroupRawConfigValue(t *testing.T, resource *schema.Resource, raw map[string]interface{}) cty.Value {
	t.Helper()
	attributeTypes := resource.CoreConfigSchema().ImpliedType().AttributeTypes()
	attributes := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		attributes[name] = cty.NullVal(attributeType)
	}
	for name, value := range raw {
		attributeType, ok := attributeTypes[name]
		if !ok {
			t.Fatalf("unexpected raw config attribute %q", name)
		}
		switch v := value.(type) {
		case string:
			if attributeType == cty.String {
				attributes[name] = cty.StringVal(v)
			} else if attributeType == cty.Bool && v == "74D93920-ED26-11E3-AC10-0800200C9A66" {
				attributes[name] = cty.UnknownVal(cty.Bool)
			} else {
				t.Fatalf("unsupported raw config string for %q", name)
			}
		case bool:
			if attributeType != cty.Bool {
				t.Fatalf("raw config attribute %q is not a bool", name)
			}
			attributes[name] = cty.BoolVal(v)
		default:
			// Complex raw values are irrelevant to these assertions; keep them null.
		}
	}
	return cty.ObjectVal(attributes)
}

func testServerGroupCreateDataWithRawConfig(t *testing.T, raw map[string]interface{}) *schema.ResourceData {
	t.Helper()
	r := ResourceServerGroup()
	rawConfig := testServerGroupRawConfigValue(t, r, raw)
	sm := schema.InternalMap(r.Schema)
	diff, err := sm.Diff(context.Background(), &terraform.InstanceState{RawConfig: rawConfig}, terraform.NewResourceConfigRaw(raw), nil, nil, false)
	if err != nil {
		t.Fatalf("build create diff: %s", err)
	}
	d, err := sm.Data(nil, diff)
	if err != nil {
		t.Fatalf("build create data: %s", err)
	}
	return d
}

func testServerGroupIPv6Backend() map[string]interface{} {
	return map[string]interface{}{
		"server_id":         "2001:db8::30",
		"server_ip":         "2001:db8::30",
		"server_type":       "Ip",
		"port":              80,
		"remote_ip_enabled": false,
		"weight":            10,
		"description":       "",
	}
}

func testServerGroupIPv4Backend() map[string]interface{} {
	return map[string]interface{}{
		"server_id":         "192.0.2.30",
		"server_ip":         "192.0.2.30",
		"server_type":       "Ip",
		"port":              80,
		"remote_ip_enabled": false,
		"weight":            10,
		"description":       "",
	}
}

func testServerGroupUpdateData(t *testing.T, oldServers, newServers []map[string]interface{}, stateAttributes map[string]string, diffAttributes map[string]*terraform.ResourceAttrDiff) *schema.ResourceData {
	t.Helper()
	return testServerGroupUpdateDataWithRawConfig(t, nil, oldServers, newServers, stateAttributes, diffAttributes)
}

func testServerGroupUpdateDataWithRawConfig(t *testing.T, rawConfig map[string]interface{}, oldServers, newServers []map[string]interface{}, stateAttributes map[string]string, diffAttributes map[string]*terraform.ResourceAttrDiff) *schema.ResourceData {
	t.Helper()
	resourceSchema := ResourceServerGroup().Schema
	serverResource := resourceSchema["servers"].Elem.(*schema.Resource)
	hash := schema.HashResource(serverResource)
	if stateAttributes == nil {
		stateAttributes = map[string]string{}
	}
	if diffAttributes == nil {
		diffAttributes = map[string]*terraform.ResourceAttrDiff{}
	}
	stateAttributes["servers.#"] = fmt.Sprint(len(oldServers))
	diffAttributes["servers.#"] = &terraform.ResourceAttrDiff{Old: fmt.Sprint(len(oldServers)), New: fmt.Sprint(len(newServers))}
	for _, server := range oldServers {
		prefix := fmt.Sprintf("servers.%d.", hash(server))
		for key, value := range server {
			stateAttributes[prefix+key] = fmt.Sprint(value)
			diffAttributes[prefix+key] = &terraform.ResourceAttrDiff{Old: fmt.Sprint(value), NewRemoved: true}
		}
	}
	for _, server := range newServers {
		prefix := fmt.Sprintf("servers.%d.", hash(server))
		for key, value := range server {
			diffAttributes[prefix+key] = &terraform.ResourceAttrDiff{New: fmt.Sprint(value)}
		}
	}
	state := &terraform.InstanceState{ID: "sg-update-unit", Attributes: stateAttributes}
	if rawConfig != nil {
		state.RawConfig = testServerGroupRawConfigValue(t, ResourceServerGroup(), rawConfig)
	}
	d, err := schema.InternalMap(resourceSchema).Data(state, &terraform.InstanceDiff{Attributes: diffAttributes})
	if err != nil {
		t.Fatalf("build ResourceData: %s", err)
	}
	return d
}

func testServerGroupIpv6DisableEniMultiIPData(t *testing.T) *schema.ResourceData {
	t.Helper()
	resourceSchema := ResourceServerGroup().Schema
	serverResource := resourceSchema["servers"].Elem.(*schema.Resource)
	hash := schema.HashResource(serverResource)
	oldServers := []map[string]interface{}{
		{
			"server_id":         "eni-multi-ip",
			"server_ip":         "192.0.2.10",
			"server_type":       "Eni",
			"port":              80,
			"remote_ip_enabled": false,
			"weight":            10,
			"description":       "",
		},
		{
			"server_id":         "eni-multi-ip",
			"server_ip":         "2001:db8::20",
			"server_type":       "Eni",
			"port":              80,
			"remote_ip_enabled": false,
			"weight":            10,
			"description":       "",
		},
	}
	newServer := map[string]interface{}{
		"server_id":         "eni-multi-ip",
		"server_ip":         "",
		"server_type":       "Eni",
		"port":              80,
		"remote_ip_enabled": false,
		"weight":            20,
		"description":       "",
	}
	stateAttributes := map[string]string{
		"ipv6_enabled": "true",
		"servers.#":    "2",
	}
	diffAttributes := map[string]*terraform.ResourceAttrDiff{
		"ipv6_enabled": {Old: "true", New: "false"},
		"servers.#":    {Old: "2", New: "1"},
	}
	for _, server := range oldServers {
		prefix := fmt.Sprintf("servers.%d.", hash(server))
		for key, value := range server {
			stateAttributes[prefix+key] = fmt.Sprint(value)
			diffAttributes[prefix+key] = &terraform.ResourceAttrDiff{Old: fmt.Sprint(value), NewRemoved: true}
		}
	}
	newPrefix := fmt.Sprintf("servers.%d.", hash(newServer))
	for key, value := range newServer {
		if key == "server_ip" {
			diffAttributes[newPrefix+key] = &terraform.ResourceAttrDiff{NewComputed: true}
			continue
		}
		diffAttributes[newPrefix+key] = &terraform.ResourceAttrDiff{New: fmt.Sprint(value)}
	}

	d, err := schema.InternalMap(resourceSchema).Data(
		&terraform.InstanceState{ID: "sg-eni-multi-ip", Attributes: stateAttributes},
		&terraform.InstanceDiff{Attributes: diffAttributes},
	)
	if err != nil {
		t.Fatalf("build ResourceData: %s", err)
	}
	return d
}

func testServerGroupSyncServersData(t *testing.T, action string) *schema.ResourceData {
	t.Helper()
	resourceSchema := ResourceServerGroup().Schema
	serverResource := resourceSchema["servers"].Elem.(*schema.Resource)
	server := map[string]interface{}{
		"server_id":         "192.0.2.10",
		"server_ip":         "192.0.2.10",
		"server_type":       "Ip",
		"port":              80,
		"remote_ip_enabled": false,
		"weight":            10,
		"description":       "retry fixture",
	}
	hash := schema.HashResource(serverResource)(server)
	prefix := fmt.Sprintf("servers.%d.", hash)
	stateAttributes := map[string]string{"servers.#": "0"}
	diffAttributes := map[string]*terraform.ResourceAttrDiff{}

	if action == "RemoveServersFromServerGroup" {
		stateAttributes["servers.#"] = "1"
		diffAttributes["servers.#"] = &terraform.ResourceAttrDiff{Old: "1", New: "0"}
		for key, value := range server {
			stateAttributes[prefix+key] = fmt.Sprint(value)
			diffAttributes[prefix+key] = &terraform.ResourceAttrDiff{Old: fmt.Sprint(value), NewRemoved: true}
		}
	} else {
		diffAttributes["servers.#"] = &terraform.ResourceAttrDiff{Old: "0", New: "1"}
		for key, value := range server {
			diffAttributes[prefix+key] = &terraform.ResourceAttrDiff{New: fmt.Sprint(value)}
		}
	}

	d, err := schema.InternalMap(resourceSchema).Data(
		&terraform.InstanceState{ID: "sg-retry-fixture", Attributes: stateAttributes},
		&terraform.InstanceDiff{Attributes: diffAttributes},
	)
	if err != nil {
		t.Fatalf("build ResourceData: %s", err)
	}
	return d
}
