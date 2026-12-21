package sls

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
)

// TestUnitSlsServiceReadBudgetCancelsInFlightRequest verifies the shared read budget:
// the fixed read budget is derived once and shared by the retry loop and the
// HTTP request, so an in-flight GetSlsService is cancelled when that budget
// expires instead of outliving the retryer.
func TestUnitSlsServiceReadBudgetCancelsInFlightRequest(t *testing.T) {
	for _, proxy := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(proxy, "")
	}
	arrived := make(chan struct{})
	cancelled := make(chan struct{})
	release := make(chan struct{})
	var arrivedOnce, cancelledOnce, releaseOnce sync.Once
	releaseFn := func() { releaseOnce.Do(func() { close(release) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/slsservice" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		arrivedOnce.Do(func() { close(arrived) })
		select {
		case <-r.Context().Done():
			cancelledOnce.Do(func() { close(cancelled) })
		case <-release:
		}
	}))
	defer server.Close()
	defer releaseFn()

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("building test credential: %v", err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	endpoints := new(sync.Map)
	endpoints.Store("log", endpoint)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-shanghai", AccountType: "Normal", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		StsEndpoint: endpoint, ClientConnectTimeout: 1000, ClientReadTimeout: 60000,
	}
	apiClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatalf("building test client: %v", err)
	}

	r := NewSlsServiceResource().(*slsServiceResource)
	var configureResp fwresource.ConfigureResponse
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}

	start := time.Now()
	_, err = r.readService(context.Background(), 300*time.Millisecond)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("readService succeeded although the server never answered")
	}
	if elapsed > 3*time.Second {
		t.Fatalf("readService exceeded its budget in %s despite the 300ms read budget", elapsed)
	}
	select {
	case <-arrived:
	default:
		t.Fatal("the GetSlsService request never reached the server")
	}
	select {
	case <-cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("the in-flight GetSlsService request was not cancelled when the read budget expired")
	}
}
