package ecs

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
)

// Use the internal test seam to assert the production default without a five-minute wait.
func TestUnitFwRpcPostBoundsTheAttemptByTheRetryWindow(t *testing.T) {
	productionTimeout := fwRetryTimeout
	if productionTimeout != 5*time.Minute {
		t.Fatalf("production retry window is %v, expected 5m", productionTimeout)
	}
	fwRetryTimeout = 2 * time.Second
	t.Cleanup(func() { fwRetryTimeout = productionTimeout })

	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		requests++
		select {
		case <-r.Context().Done():
		case <-time.After(8 * time.Second):
		}
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-key").
		SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("create test credential: %v", err)
	}
	endpoints := new(sync.Map)
	client, err := tfclient.NewClient(&config.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		ClientReadTimeout:    6 * 60 * 1000,
		ClientConnectTimeout: 60000,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatalf("create loopback client: %v", err)
	}
	endpoints.Store("ecs", endpoint)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	started := time.Now()
	response, err := fwRpcPost(ctx, client, "alicloud_ecs_image_pipeline_executions", "DescribeImagePipelineExecutions", map[string]interface{}{"ImagePipelineId": "pipeline-1"})
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("expected the blocked attempt to fail at the retry window")
	}
	if response != nil {
		t.Fatalf("response is %#v, expected nil", response)
	}
	if requests != 1 {
		t.Fatalf("RPC calls are %d, expected an expired attempt not to be retried", requests)
	}
	if elapsed < 1500*time.Millisecond {
		t.Fatalf("attempt stopped after %v, before the 2s retry window", elapsed)
	}
	if elapsed >= 5*time.Second {
		t.Fatalf("attempt stopped after %v, not near the 2s retry window", elapsed)
	}
}
