package client

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	roa "github.com/alibabacloud-go/tea-roa/client"
	rpc "github.com/alibabacloud-go/tea-rpc/client"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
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

func TestUnitNoRetryClientMethodsDoNotRetry5xxAtSDKLayer(t *testing.T) {
	testCases := []struct {
		name string
		call func(c *AliyunClient) error
	}{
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
