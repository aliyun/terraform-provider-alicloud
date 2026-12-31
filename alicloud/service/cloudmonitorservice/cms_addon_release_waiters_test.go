package cloudmonitorservice_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// cmsAddonReleaseTestClient stands up a credential-free AliyunClient whose CMS
// endpoint is an httptest server, mirroring the contact service harness. The
// respond callback returns the canned JSON payload for the n-th request.
func cmsAddonReleaseTestClient(t *testing.T, respond func(path string, index int) map[string]interface{}) *client.AliyunClient {
	t.Helper()
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		index := int(atomic.AddInt32(&calls, 1)) - 1
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(respond(r.URL.Path, index)); err != nil {
			t.Errorf("encoding response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	aliyunClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cms", endpoint)
	return aliyunClient
}

func TestUnitCmsAddonReleaseInstallStateRefreshFunc(t *testing.T) {
	service := cloudmonitorservice.NewCmsServiceV2(nil)

	release := func(conditions []interface{}) map[string]interface{} {
		object := map[string]interface{}{"releaseName": "cloud-acs-oss"}
		if conditions != nil {
			object["conditions"] = conditions
		}
		return object
	}
	callReturning := func(object map[string]interface{}) retry.StateRefreshFunc {
		return service.CmsAddonReleaseInstallStateRefreshFuncWithApi("policy-1:cloud-acs-oss", func(string) (map[string]interface{}, error) {
			return object, nil
		})
	}

	expectPending := func(t *testing.T, refresh retry.StateRefreshFunc) {
		t.Helper()
		_, status, err := refresh()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if status != "" {
			t.Fatalf("status = %q, want empty pending state", status)
		}
	}
	expectError := func(t *testing.T, refresh retry.StateRefreshFunc, fragments ...string) {
		t.Helper()
		_, status, err := refresh()
		if err == nil {
			t.Fatalf("expected an error, got status %q", status)
		}
		for _, fragment := range fragments {
			if !strings.Contains(err.Error(), fragment) {
				t.Fatalf("error %q does not contain %q", err.Error(), fragment)
			}
		}
	}

	t.Run("loaded installed and ready true succeeds", func(t *testing.T) {
		refresh := callReturning(release([]interface{}{
			map[string]interface{}{"type": "Loaded", "status": "True", "message": "The addon loaded successfully"},
			map[string]interface{}{"type": "Installed", "status": "True", "message": "ready without the metric checking"},
			map[string]interface{}{"type": "Ready", "status": "True", "message": "ready"},
		}))
		_, status, err := refresh()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if status != "True" {
			t.Fatalf("status = %q, want True", status)
		}
	})

	t.Run("ready true succeeds", func(t *testing.T) {
		refresh := callReturning(release([]interface{}{
			map[string]interface{}{"type": "Ready", "status": "True", "message": "ready"},
		}))
		_, status, err := refresh()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if status != "True" {
			t.Fatalf("status = %q, want True", status)
		}
	})

	t.Run("installed false returns message and request id", func(t *testing.T) {
		message := "Please retry or submit a ticket, RequestID: 01A2A226-2B9D-3472-BD0E-24729A0BE5CF"
		refresh := callReturning(release([]interface{}{
			map[string]interface{}{"type": "Loaded", "status": "True", "message": "The addon loaded successfully"},
			map[string]interface{}{"type": "Installed", "status": "False", "message": message},
		}))
		expectError(t, refresh, "Installed", message, "RequestID: 01A2A226-2B9D-3472-BD0E-24729A0BE5CF")
	})

	t.Run("loaded false returns message", func(t *testing.T) {
		message := "load failed, RequestID: 11111111-2222-3333-4444-555555555555"
		refresh := callReturning(release([]interface{}{
			map[string]interface{}{"type": "Loaded", "status": "False", "message": message},
		}))
		expectError(t, refresh, "Loaded", message)
	})

	t.Run("ready false returns message", func(t *testing.T) {
		message := "readiness check failed, RequestID: 22222222-3333-4444-5555-666666666666"
		refresh := callReturning(release([]interface{}{
			map[string]interface{}{"type": "Loaded", "status": "True", "message": "The addon loaded successfully"},
			map[string]interface{}{"type": "Installed", "status": "True", "message": "installed"},
			map[string]interface{}{"type": "Ready", "status": "False", "message": message},
		}))
		expectError(t, refresh, "Ready", message)
	})

	t.Run("installed true with ready false returns error", func(t *testing.T) {
		message := "readiness check failed"
		refresh := callReturning(release([]interface{}{
			map[string]interface{}{"type": "Installed", "status": "True", "message": "installed"},
			map[string]interface{}{"type": "Ready", "status": "False", "message": message},
		}))
		expectError(t, refresh, "Ready", message)
	})

	t.Run("loaded false after ready true returns error", func(t *testing.T) {
		message := "load failed after ready"
		refresh := callReturning(release([]interface{}{
			map[string]interface{}{"type": "Installed", "status": "True", "message": "installed"},
			map[string]interface{}{"type": "Ready", "status": "True", "message": "ready"},
			map[string]interface{}{"type": "Loaded", "status": "False", "message": message},
		}))
		expectError(t, refresh, "Loaded", message)
	})

	t.Run("missing conditions is pending", func(t *testing.T) {
		expectPending(t, callReturning(release(nil)))
	})

	t.Run("empty conditions is pending", func(t *testing.T) {
		expectPending(t, callReturning(release([]interface{}{})))
	})

	t.Run("missing installed condition is pending", func(t *testing.T) {
		expectPending(t, callReturning(release([]interface{}{
			map[string]interface{}{"type": "Loaded", "status": "True", "message": "The addon loaded successfully"},
		})))
	})

	t.Run("installed true with ready unknown is pending", func(t *testing.T) {
		expectPending(t, callReturning(release([]interface{}{
			map[string]interface{}{"type": "Loaded", "status": "True", "message": "The addon loaded successfully"},
			map[string]interface{}{"type": "Installed", "status": "True", "message": "installed"},
			map[string]interface{}{"type": "Ready", "status": "Unknown", "message": "checking"},
		})))
	})

	t.Run("installed true with ready absent is pending", func(t *testing.T) {
		expectPending(t, callReturning(release([]interface{}{
			map[string]interface{}{"type": "Loaded", "status": "True", "message": "The addon loaded successfully"},
			map[string]interface{}{"type": "Installed", "status": "True", "message": "installed"},
		})))
	})

	t.Run("ready true with uninstalled unknown is pending", func(t *testing.T) {
		expectPending(t, callReturning(release([]interface{}{
			map[string]interface{}{"type": "Loaded", "status": "True", "message": "The addon loaded successfully"},
			map[string]interface{}{"type": "Installed", "status": "True", "message": "installed"},
			map[string]interface{}{"type": "Ready", "status": "True", "message": "ready"},
			map[string]interface{}{"type": "UnInstalled", "status": "Unknown", "message": "uninstalling"},
		})))
	})

	t.Run("uninstalled false returns error", func(t *testing.T) {
		message := "uninstall failed, RequestID: 33333333-4444-5555-6666-777777777777"
		expectError(t, callReturning(release([]interface{}{
			map[string]interface{}{"type": "UnInstalled", "status": "False", "message": message},
		})), "UnInstalled", message)
	})

	t.Run("uninstalled unknown is pending", func(t *testing.T) {
		expectPending(t, callReturning(release([]interface{}{
			map[string]interface{}{"type": "Loaded", "status": "True", "message": "The addon loaded successfully"},
			map[string]interface{}{"type": "Installed", "status": "True", "message": "installed"},
			map[string]interface{}{"type": "UnInstalled", "status": "Unknown", "message": "uninstalling"},
		})))
	})

	t.Run("uninstalled true returns error", func(t *testing.T) {
		message := "uninstalled"
		expectError(t, callReturning(release([]interface{}{
			map[string]interface{}{"type": "Ready", "status": "True", "message": "ready"},
			map[string]interface{}{"type": "UnInstalled", "status": "True", "message": message},
		})), "UnInstalled", message)
	})
}

func TestUnitCmsAddonReleaseReadSetsConditions(t *testing.T) {
	var registered *schema.Resource
	for _, res := range cloudmonitorservice.ServicePackage().SDKResources {
		if res.TypeName == "alicloud_cms_addon_release" {
			registered = res.Factory()
			break
		}
	}
	if registered == nil {
		t.Fatal("alicloud_cms_addon_release is not declared in cloudmonitorservice.ServicePackage")
	}

	failedMessage := "Please retry or submit a ticket, RequestID: 01A2A226-2B9D-3472-BD0E-24729A0BE5CF"
	aliyunClient := cmsAddonReleaseTestClient(t, func(path string, index int) map[string]interface{} {
		if !strings.HasSuffix(path, "/integration-policies/policy-1/addon-releases/cloud-acs-oss") {
			t.Errorf("unexpected request to %s", path)
			return map[string]interface{}{}
		}
		return map[string]interface{}{
			"release": map[string]interface{}{
				"addonName":   "cloud-acs-oss",
				"version":     "1.0.1",
				"releaseName": "cloud-acs-oss",
				"policyId":    "policy-1",
				"conditions": []interface{}{
					map[string]interface{}{
						"type":                "Loaded",
						"status":              "True",
						"message":             "The addon loaded successfully",
						"firstTransitionTime": "2026-12-23T17:05:41Z",
						"lastTransitionTime":  "2026-12-23T17:05:41Z",
					},
					map[string]interface{}{
						"type":                "Installed",
						"status":              "False",
						"message":             failedMessage,
						"firstTransitionTime": "2026-12-23T17:05:41Z",
						"lastTransitionTime":  "2026-12-23T17:05:41Z",
					},
				},
			},
		}
	})

	d := schema.TestResourceDataRaw(t, registered.Schema, map[string]interface{}{
		"integration_policy_id": "policy-1",
		"addon_name":            "cloud-acs-oss",
		"addon_version":         "1.0.1",
	})
	d.SetId("policy-1:cloud-acs-oss")

	if err := registered.Read(d, aliyunClient); err != nil {
		t.Fatalf("Read: %v", err)
	}

	raw := d.Get("conditions").([]interface{})
	if len(raw) != 2 {
		t.Fatalf("conditions length = %d, want 2", len(raw))
	}
	first := raw[0].(map[string]interface{})
	if first["type"] != "Loaded" || first["status"] != "True" {
		t.Fatalf("conditions[0] = %#v, want Loaded/True", first)
	}
	second := raw[1].(map[string]interface{})
	if second["type"] != "Installed" || second["status"] != "False" {
		t.Fatalf("conditions[1] = %#v, want Installed/False", second)
	}
	if second["message"] != failedMessage {
		t.Fatalf("conditions[1].message = %q, want %q", second["message"], failedMessage)
	}
}

func TestUnitCmsIntegrationPolicyDeleteWaitConverges(t *testing.T) {
	service := cloudmonitorservice.NewCmsServiceV2(nil)
	calls := 0
	refresh := service.CmsIntegrationPolicyStateRefreshFuncWithApi("policy-1", "$.policy.policyId", []string{}, func(id string) (map[string]interface{}, error) {
		calls++
		if calls == 1 {
			return map[string]interface{}{
				"policy": map[string]interface{}{"policyId": "policy-1"},
			}, nil
		}
		return nil, errs.WrapErrorf(errs.NotFoundErr("IntegrationPolicy", id), errs.NotFoundMsg, nil)
	})

	stateConf := &retry.StateChangeConf{
		Pending:      []string{},
		Target:       []string{""},
		Refresh:      refresh,
		Timeout:      5 * time.Second,
		Delay:        0,
		PollInterval: 10 * time.Millisecond,
		MinTimeout:   10 * time.Millisecond,
	}
	if _, err := stateConf.WaitForState(); err != nil {
		t.Fatalf("WaitForState: %v", err)
	}
	if calls < 2 {
		t.Fatalf("refresh called %d times, want at least 2", calls)
	}
}
