package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	roa "github.com/alibabacloud-go/tea-roa/client"
	rpc "github.com/alibabacloud-go/tea-rpc/client"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ess"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestTeaClient(t *testing.T, productCode, serverURL string) *AliyunClient {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(name, "")
	}

	cred, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("access-key").
		SetAccessKeySecret("secret-key"))
	require.NoError(t, err)

	endpoint := strings.TrimPrefix(serverURL, "http://")
	var endpoints sync.Map
	endpoints.Store(strings.ToLower(productCode), endpoint)

	var teaRpc rpc.Config
	teaRpc.SetRegionId("cn-beijing").
		SetProtocol("HTTP").
		SetReadTimeout(2000).
		SetConnectTimeout(2000)

	var teaRoa roa.Config
	teaRoa.SetRegionId("cn-beijing").
		SetProtocol("HTTP").
		SetReadTimeout(2000).
		SetConnectTimeout(2000)

	return &AliyunClient{
		accountId:       "1234567890",
		teaSdkConfig:    teaRpc,
		teaRoaSdkConfig: teaRoa,
		config: &config.Config{
			RegionId:             "cn-beijing",
			Protocol:             "HTTP",
			Credential:           cred,
			ClientReadTimeout:    2000,
			ClientConnectTimeout: 2000,
			Endpoints:            &endpoints,
			SignVersion:          &sync.Map{},
		},
	}
}

func TestUnitConcurrentRetryBudgets(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"internal failure"}`))
	}))
	defer server.Close()

	client := newTestTeaClient(t, "adb", server.URL)
	policy := helper.DefaultWritePolicy()
	policy.MaxBackoff = time.Millisecond
	const operations = 8
	var wg sync.WaitGroup
	for i := 0; i < operations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var attempts atomic.Int32
			_, err := helper.RetryWithPolicy(context.Background(), 10*time.Second, policy, func() (map[string]interface{}, error) {
				attempts.Add(1)
				return client.RpcPostWithContext(context.Background(), "adb", "2021-12-01", "CreateInstance", nil, nil)
			})
			assert.Error(t, err)
			assert.Equal(t, int32(2), attempts.Load())
		}()
	}
	wg.Wait()
	assert.Equal(t, int32(2*operations), hits.Load())
}

func testDoRetry(c *AliyunClient, enabled bool) error {
	params := new(openapi.Params).SetAction("ListTest").SetVersion("2021-12-01").
		SetStyle("RPC").SetMethod("POST").SetPathname("/").SetAuthType("AK").
		SetReqBodyType("formData").SetBodyType("json")
	_, err := c.Do("adb", params, nil, nil, nil, nil, enabled)
	return err
}

func TestUnitSDKAutoRetry(t *testing.T) {
	for _, raw := range []string{"", "invalid", "-1", "1", "0", " 00 "} {
		t.Setenv(helper.EnvRetryMax5xx, raw)
		assert.False(t, sdkAutoRetry(false))
		assert.Equal(t, raw != "0" && raw != " 00 ", sdkAutoRetry(true))
	}
}

func TestUnitNoRetryClientMethodsDoNotRetry5xxAtSDKLayer(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	testCases := []struct {
		name string
		cap  string
		call func(c *AliyunClient) error
	}{
		{
			name: "RPC zero cap",
			cap:  " 0 ",
			call: func(c *AliyunClient) error {
				_, err := c.RpcPost("adb", "2021-12-01", "ListTest", nil, nil, true)
				return err
			},
		},
		{
			name: "ROA zero cap",
			cap:  " 0 ",
			call: func(c *AliyunClient) error {
				_, err := c.RoaPost("adb", "2021-12-01", "/test", nil, nil, nil, true)
				return err
			},
		},
		{
			name: "Do zero cap",
			cap:  " 0 ",
			call: func(c *AliyunClient) error {
				return testDoRetry(c, true)
			},
		},
		{
			name: "Do disabled",
			call: func(c *AliyunClient) error {
				return testDoRetry(c, false)
			},
		},
		{
			name: "RpcPost with autoRetry=false",
			call: func(c *AliyunClient) error {
				_, err := c.RpcPost("adb", "2021-12-01", "ListTest", nil, map[string]interface{}{}, false)
				return err
			},
		},
		{
			name: "RpcGetNoRetry",
			call: func(c *AliyunClient) error {
				_, err := c.RpcGetNoRetry("adb", "2021-12-01", "ListTest", nil, nil)
				return err
			},
		},
		{
			name: "RoaGetNoRetry",
			call: func(c *AliyunClient) error {
				_, err := c.RoaGetNoRetry("adb", "2021-12-01", "/test", nil, nil, nil)
				return err
			},
		},
		{
			name: "RoaGetWithApiNameNoRetry",
			call: func(c *AliyunClient) error {
				_, err := c.RoaGetWithApiNameNoRetry("adb", "2021-12-01", "GetTest", "/test", nil, nil, nil)
				return err
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(helper.EnvRetryMax5xx, tc.cap)
			var hits atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"Code":"MDS.InternalError","Message":"internal failure"}`))
			}))
			defer server.Close()

			client := newTestTeaClient(t, "adb", server.URL)
			err := tc.call(client)
			require.Error(t, err)
			assert.Equal(t, int32(1), hits.Load(), "SDK layer must not retry when autoRetry is disabled")
		})
	}
}

func newTestEssClient(t *testing.T, serverURL string) *AliyunClient {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(name, "")
	}

	cred, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("access-key").
		SetAccessKeySecret("secret-key"))
	require.NoError(t, err)

	endpoint := strings.TrimPrefix(serverURL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	var endpoints sync.Map
	endpoints.Store("ess", endpoint)

	return &AliyunClient{
		config: &config.Config{
			RegionId:             "cn-hangzhou",
			Protocol:             "http",
			Credential:           cred,
			ClientReadTimeout:    2000,
			ClientConnectTimeout: 2000,
			Endpoints:            &endpoints,
			SignVersion:          &sync.Map{},
		},
	}
}

func TestUnitWithEssClientNoRetryDisablesSDKAutoRetry(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"internal failure","RequestId":"req-ess"}`))
	}))
	defer server.Close()

	client := newTestEssClient(t, server.URL)
	newRequest := func() *ess.ModifyLifecycleHookRequest {
		request := ess.CreateModifyLifecycleHookRequest()
		request.RegionId = "cn-hangzhou"
		request.LifecycleHookId = "ash-unit-test"
		request.LifecycleHookStatus = "InActive"
		return request
	}

	_, err := client.WithEssClientNoRetry(func(essClient *ess.Client) (interface{}, error) {
		return essClient.ModifyLifecycleHook(newRequest())
	})
	require.Error(t, err)
	assert.Equal(t, int32(1), hits.Load(), "WithEssClientNoRetry must not retry 5xx at the SDK layer")

	hits.Store(0)
	_, err = client.WithEssClient(func(essClient *ess.Client) (interface{}, error) {
		return essClient.ModifyLifecycleHook(newRequest())
	})
	require.Error(t, err)
	assert.Equal(t, int32(1+config.DefaultClientRetryCountSmall), hits.Load(), "WithEssClient must keep the SDK auto retry behavior")
}
