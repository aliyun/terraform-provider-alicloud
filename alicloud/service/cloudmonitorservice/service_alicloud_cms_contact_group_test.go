package cloudmonitorservice_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
)

// The unit scenarios below drive the contact group service against a real
// *connectivity.AliyunClient whose CMS ROA transport is pointed at an
// in-process httptest server, following the contacts harness on the contact
// branch: the server emits the canned ListContactGroups responses the
// scenarios need, so the absent-group error is asserted on genuine wire
// behaviour without touching the cloud.

// cmsContactGroupTestClient stands up a credential-free AliyunClient whose
// CMS endpoint is an httptest server. The respond callback returns the canned
// JSON payload for each request, and an unexpected path fails the scenario
// instead of returning a misleading success.
func cmsContactGroupTestClient(t *testing.T, respond func(r *http.Request) map[string]interface{}) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(respond(r)); err != nil {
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
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cms", endpoint)
	return client
}

// TestUnitCmsContactGroupFindAbsentReportsId covers the absent-group error:
// the contactGroupIds filter matches nothing, and the NotFound message must
// carry the requested id instead of a nil placeholder, mirroring the contact
// counterpart on the contact branch.
func TestUnitCmsContactGroupFindAbsentReportsId(t *testing.T) {
	missing := "group-missing"
	client := cmsContactGroupTestClient(t, func(r *http.Request) map[string]interface{} {
		if !strings.HasSuffix(r.URL.Path, "/contactGroups") {
			t.Errorf("unexpected request to %s", r.URL.Path)
			return map[string]interface{}{}
		}
		// One short page without the requested id: the read exhausts it and
		// reports the group as absent.
		return map[string]interface{}{"contactGroups": []interface{}{
			map[string]interface{}{"contactGroupId": "group-001", "name": "one"},
			map[string]interface{}{"contactGroupId": "group-002", "name": "two"},
		}}
	})

	object, err := cloudmonitorservice.NewCmsServiceV2(client).DescribeCmsContactGroupWithId(context.Background(), missing)
	if err == nil {
		t.Fatalf("DescribeCmsContactGroupWithId returned %+v with no error, want a NotFound error", object)
	}
	if object != nil {
		t.Fatalf("DescribeCmsContactGroupWithId returned %+v, want nil", object)
	}
	if !strings.Contains(err.Error(), "ResourceNotfound!!! "+missing) {
		t.Fatalf("the NotFound message %q does not report the requested id %q", err.Error(), missing)
	}
}

// TestUnitCmsContactGroupFindReturnsMatch is the positive control for the
// absent-group scenario: with the requested id in the returned page the read
// resolves the group, so the absence above proves the filter rather than a
// harness that never returns groups.
func TestUnitCmsContactGroupFindReturnsMatch(t *testing.T) {
	target := "group-target"
	client := cmsContactGroupTestClient(t, func(r *http.Request) map[string]interface{} {
		if !strings.HasSuffix(r.URL.Path, "/contactGroups") {
			t.Errorf("unexpected request to %s", r.URL.Path)
			return map[string]interface{}{}
		}
		return map[string]interface{}{"contactGroups": []interface{}{
			map[string]interface{}{
				"contactGroupId": target,
				"name":           fmt.Sprintf("group-%s", target),
			},
		}}
	})

	object, err := cloudmonitorservice.NewCmsServiceV2(client).DescribeCmsContactGroupWithId(context.Background(), target)
	if err != nil {
		t.Fatalf("DescribeCmsContactGroupWithId: %v", err)
	}
	if got, _ := object["contactGroupId"].(string); got != target {
		t.Fatalf("DescribeCmsContactGroupWithId returned contactGroupId %q, want %q", got, target)
	}
}
