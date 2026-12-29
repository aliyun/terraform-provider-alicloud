package nlb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func nlbListenerUnitRawConfigTopLevel(r *schema.Resource, values map[string]cty.Value) (cty.Value, *sdkterraform.ResourceConfig) {
	block := r.CoreConfigSchema()
	attributes := map[string]cty.Value{}
	for name, attributeType := range block.ImpliedType().AttributeTypes() {
		attributes[name] = cty.NullVal(attributeType)
	}
	attributes["listener_protocol"] = cty.StringVal("TCP")
	attributes["listener_port"] = cty.NumberIntVal(80)
	attributes["load_balancer_id"] = cty.StringVal("nlb-test")
	attributes["server_group_id"] = cty.StringVal("sgp-test")
	for name, value := range values {
		attributes[name] = value
	}
	raw := cty.ObjectVal(attributes)
	return raw, sdkterraform.NewResourceConfigShimmed(raw, block)
}

func nlbListenerUnitRawConfig(r *schema.Resource, proxyConfig map[string]cty.Value) (cty.Value, *sdkterraform.ResourceConfig) {
	values := map[string]cty.Value{}
	if proxyConfig != nil {
		nested := map[string]cty.Value{
			"proxy_protocol_config_private_link_eps_id_enabled": cty.NullVal(cty.Bool),
			"proxy_protocol_config_private_link_ep_id_enabled":  cty.NullVal(cty.Bool),
			"proxy_protocol_config_vpc_id_enabled":              cty.NullVal(cty.Bool),
			"proxy_protocol_config_cn_id_enabled":               cty.NullVal(cty.Bool),
		}
		for key, value := range proxyConfig {
			nested[key] = value
		}
		values["proxy_protocol_config"] = cty.ListVal([]cty.Value{cty.ObjectVal(nested)})
	}
	return nlbListenerUnitRawConfigTopLevel(r, values)
}

func nlbListenerWireClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	return nlbListenerWireClientWithRetry(t, handler, 0)
}

func nlbListenerWireClientWithRetry(t *testing.T, handler http.HandlerFunc, maxRetryTimeout int) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	endpoints := new(sync.Map)
	cfg := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-beijing", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		MaxRetryTimeout: maxRetryTimeout,
	}
	wireClient, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("nlb", endpoint)
	return wireClient
}

func TestUnitAlicloudNlbListener(t *testing.T) {
	t.Setenv("ALICLOUD_ACCESS_KEY", "mock-access-key")
	t.Setenv("ALICLOUD_SECRET_KEY", "mock-secret-key")
	t.Setenv("ALICLOUD_REGION", "cn-beijing")
	dInit, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"listener_description":   "CreateListenerValue",
		"listener_port":          10,
		"listener_protocol":      "CreateListenerValue",
		"load_balancer_id":       "CreateListenerValue",
		"server_group_id":        "CreateListenerValue",
		"idle_timeout":           10,
		"cps":                    10,
		"proxy_protocol_enabled": true,
		"mss":                    10,
		"sec_sensor_enabled":     true,
		"ca_enabled":             true,
		"end_port":               20,
		"start_port":             10,
		"alpn_policy":            "CreateListenerValue",
		"alpn_enabled":           true,
		"ca_certificate_ids":     []string{"CreateListenerValue"},
		"certificate_ids":        []string{"CreateListenerValue"},
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		err = dExisted.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := nlbTestClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// GetListenerAttribute
		"CaCertificateIds":     []interface{}{"CreateListenerValue"},
		"CertificateIds":       []interface{}{"CreateListenerValue"},
		"EndPort":              "20",
		"ListenerDescription":  "CreateListenerValue",
		"ListenerId":           "CreateListenerValue",
		"ListenerPort":         10,
		"ListenerProtocol":     "CreateListenerValue",
		"LoadBalancerId":       "CreateListenerValue",
		"ServerGroupId":        "CreateListenerValue",
		"StartPort":            "10",
		"ListenerStatus":       "Running",
		"Status":               "Succeeded",
		"Cps":                  10,
		"IdleTimeout":          10,
		"Mss":                  10,
		"ProxyProtocolEnabled": true,
		"SecSensorEnabled":     true,
		"CaEnabled":            true,
		"Listeners":            []interface{}{},
		"AlpnPolicy":           "CreateListenerValue",
		"AlpnEnabled":          true,
	}
	CreateMockResponse := map[string]interface{}{
		// CreateListener
		"ListenerId": "CreateListenerValue",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String(errorCode),
			Data:       tea.String(errorCode),
			Message:    tea.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_nlb_listener", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:    tea.String("loadEndpoint error"),
			Data:    tea.String("loadEndpoint error"),
			Message: tea.String("loadEndpoint error"),
		}
	})
	err = resourceListenerCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// GetListenerAttribute Response
		"ListenerId": "CreateListenerValue",
	}
	errorCodes := []string{"NonRetryableError", "IncorrectStatus.loadbalancer", "SystemBusy", "Conflict.Lock", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		createCalls := 0
		clientTokens := []string{}
		legacyPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			return ReadMockResponse, nil
		})
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, ctx context.Context, _, _, action string, _, request map[string]interface{}) (map[string]interface{}, error) {
			if action == "CreateListener" {
				createCalls++
				token, _ := request["ClientToken"].(string)
				clientTokens = append(clientTokens, token)
				if ctx == nil {
					t.Error("CreateListener context is nil")
				} else {
					if _, ok := ctx.Deadline(); !ok {
						t.Error("CreateListener context has no deadline")
					}
					assert.NoError(t, ctx.Err())
				}
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						successResponseMock(ReadMockResponseDiff)
						return CreateMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceListenerCreate(dInit, rawClient)
		patches.Reset()
		legacyPatches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
			assert.Equal(t, 1, createCalls)
		default:
			assert.Nil(t, err)
			assert.GreaterOrEqual(t, createCalls, 2)
			dCompare, _ := schema.InternalMap(ResourceListener().Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		assert.NotEmpty(t, clientTokens)
		for _, token := range clientTokens {
			assert.NotEmpty(t, token)
			assert.Equal(t, clientTokens[0], token)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	for _, testCase := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "200 empty", status: http.StatusOK},
		{name: "200 truncated", status: http.StatusOK, body: `{"ListenerId":`},
		{name: "408 empty", status: http.StatusRequestTimeout},
	} {
		t.Run("create treats unreadable response as unknown outcome: "+testCase.name, func(t *testing.T) {
			d, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
			d.MarkNewResource()
			for key, value := range map[string]interface{}{
				"listener_protocol": "TCP",
				"listener_port":     80,
				"load_balancer_id":  "nlb-test",
				"server_group_id":   "sgp-test",
			} {
				assert.NoError(t, d.Set(key, value))
			}
			createCalls := 0
			clientToken := ""
			wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
				createCalls++
				assert.Equal(t, "CreateListener", r.Form.Get("Action"))
				clientToken = r.Form.Get("ClientToken")
				w.WriteHeader(testCase.status)
				_, _ = w.Write([]byte(testCase.body))
			})
			err := resourceListenerCreate(d, wireClient)
			assert.ErrorContains(t, err, tfclient.ErrUnreadableResponse.Error())
			assert.ErrorContains(t, err, "outcome is unknown")
			assert.NotEmpty(t, clientToken)
			assert.ErrorContains(t, err, clientToken)
			assert.ErrorContains(t, err, "import")
			assert.Empty(t, d.Id())
			assert.Equal(t, 1, createCalls)
		})
	}

	t.Run("create retry joins late success", func(t *testing.T) {
		response, err := retryNlbListenerWriteAndJoin(context.Background(), 10*time.Millisecond, helper.DefaultWritePolicy(), func(_ context.Context) (map[string]interface{}, error) {
			time.Sleep(30 * time.Millisecond)
			return map[string]interface{}{"ListenerId": "lsn-late-success"}, nil
		})
		assert.NoError(t, err)
		assert.Equal(t, "lsn-late-success", response["ListenerId"])
	})
	t.Run("create retry joins success after operation deadline", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		response, err := retryNlbListenerWriteAndJoin(ctx, 10*time.Millisecond, helper.DefaultWritePolicy(), func(_ context.Context) (map[string]interface{}, error) {
			time.Sleep(40 * time.Millisecond)
			return map[string]interface{}{"ListenerId": "lsn-after-deadline"}, nil
		})
		assert.NoError(t, err)
		assert.Equal(t, "lsn-after-deadline", response["ListenerId"])
	})
	t.Run("create retry joins late success after cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		started := make(chan struct{})
		go func() {
			<-started
			cancel()
		}()
		response, err := retryNlbListenerWriteAndJoin(ctx, time.Second, helper.DefaultWritePolicy(), func(_ context.Context) (map[string]interface{}, error) {
			close(started)
			time.Sleep(30 * time.Millisecond)
			return map[string]interface{}{"ListenerId": "lsn-after-cancel"}, nil
		})
		assert.NoError(t, err)
		assert.Equal(t, "lsn-after-cancel", response["ListenerId"])
	})
	t.Run("create retry cancels the in-flight write before the bounded join expires", func(t *testing.T) {
		originalGrace := listenerWriteJoinGrace
		listenerWriteJoinGrace = 10 * time.Millisecond
		defer func() { listenerWriteJoinGrace = originalGrace }()
		finished := make(chan struct{})
		start := time.Now()
		response, err := retryNlbListenerWriteAndJoin(context.Background(), 5*time.Millisecond, helper.DefaultWritePolicy(), func(ctx context.Context) (map[string]interface{}, error) {
			defer close(finished)
			select {
			case <-time.After(80 * time.Millisecond):
				return map[string]interface{}{"ListenerId": "lsn-after-grace"}, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		})
		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Nil(t, response)
		assert.Less(t, time.Since(start), 60*time.Millisecond)
		<-finished
	})
	t.Run("create retry joins late failure and preserves deadline", func(t *testing.T) {
		response, err := retryNlbListenerWriteAndJoin(context.Background(), 10*time.Millisecond, helper.DefaultWritePolicy(), func(_ context.Context) (map[string]interface{}, error) {
			time.Sleep(30 * time.Millisecond)
			return nil, &tea.SDKError{Code: tea.String("InvalidParameter"), StatusCode: tea.Int(400)}
		})
		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Nil(t, response)
	})
	t.Run("listener write uses the standard bounded retry budgets", func(t *testing.T) {
		for _, testCase := range []struct {
			errorCode     string
			expectedCalls int
		}{
			{errorCode: "InternalError", expectedCalls: 2},
			{errorCode: "ServiceUnavailable", expectedCalls: 4},
		} {
			policy := helper.DefaultWritePolicy()
			policy.InitialBackoff = time.Millisecond
			policy.BackoffStep = time.Millisecond
			policy.MaxBackoff = time.Millisecond
			calls := 0
			_, err := helper.RetryWithPolicy(context.Background(), time.Second, policy, func() (map[string]interface{}, error) {
				calls++
				if calls < testCase.expectedCalls {
					return nil, &tea.SDKError{Code: tea.String(testCase.errorCode), StatusCode: tea.Int(500)}
				}
				return map[string]interface{}{"ListenerId": "lsn-retry"}, nil
			})
			assert.NoError(t, err, testCase.errorCode)
			assert.Equal(t, testCase.expectedCalls, calls, testCase.errorCode)

			calls = 0
			_, err = helper.RetryWithPolicy(context.Background(), time.Second, policy, func() (map[string]interface{}, error) {
				calls++
				return nil, &tea.SDKError{Code: tea.String(testCase.errorCode), StatusCode: tea.Int(500)}
			})
			assert.Error(t, err, testCase.errorCode)
			assert.Equal(t, testCase.expectedCalls, calls, testCase.errorCode+" exhaustion")
		}
	})
	t.Run("listener business conflicts stop at the operation budget", func(t *testing.T) {
		policy := helper.DefaultWritePolicy().WithExtraCodes("IncorrectStatus.listener")
		policy.InitialBackoff = time.Millisecond
		policy.BackoffStep = time.Millisecond
		policy.MaxBackoff = time.Millisecond
		calls := 0
		start := time.Now()
		_, err := retryNlbListenerWriteAndJoin(context.Background(), 20*time.Millisecond, policy, func(context.Context) (map[string]interface{}, error) {
			calls++
			return nil, &tea.SDKError{Code: tea.String("IncorrectStatus.listener"), StatusCode: tea.Int(400)}
		})
		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Greater(t, calls, 1)
		assert.Less(t, time.Since(start), 100*time.Millisecond)
	})
	t.Run("state wait does not refresh after the operation deadline", func(t *testing.T) {
		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancel()
		deadline, _ := ctx.Deadline()
		refreshes := 0
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, time.Until(deadline), 5*time.Millisecond, func() (interface{}, string, error) {
			refreshes++
			return map[string]interface{}{"ListenerStatus": "Running"}, "Running", nil
		})
		_, err := stateConf.WaitForStateContext(ctx)
		var timeoutError *retry.TimeoutError
		assert.True(t, errors.Is(err, context.DeadlineExceeded) || errors.As(err, &timeoutError), "expected deadline or SDK timeout, got %v", err)
		assert.Zero(t, refreshes)
	})
	t.Run("update wait normalizes transitional status targets", func(t *testing.T) {
		for status, expected := range map[string]string{
			"":         "Running",
			"Running":  "Running",
			"Starting": "Running",
			"Stopped":  "Stopped",
			"Stopping": "Stopped",
		} {
			assert.Equal(t, expected, nlbListenerStableTargetStatus(status), status)
		}
	})
	t.Run("listener read attempts use isolated request maps", func(t *testing.T) {
		base := map[string]interface{}{"ListenerId": "lsn-map-isolation", "ClientToken": "original"}
		attempt := nlbListenerReadAttemptRequest(base)
		attempt["ClientToken"] = "replacement"
		assert.Equal(t, "original", base["ClientToken"])
		assert.Equal(t, "lsn-map-isolation", attempt["ListenerId"])
	})

	t.Run("listener refresh cancellation stops in-flight read and retries", func(t *testing.T) {
		var calls atomic.Int32
		started := make(chan struct{})
		handlerDone := make(chan struct{})
		var startOnce sync.Once
		wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			startOnce.Do(func() { close(started) })
			<-r.Context().Done()
			close(handlerDone)
		})
		ctx, cancel := context.WithCancel(context.Background())
		refresh := NewService(wireClient).NlbListenerStateRefreshFuncWithContext(ctx, "lsn-cancel-read", "ListenerStatus", nil)
		result := make(chan error, 1)
		go func() {
			_, _, err := refresh()
			result <- err
		}()
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("listener refresh did not start")
		}
		cancel()
		select {
		case err := <-result:
			assert.ErrorContains(t, err, context.Canceled.Error())
		case <-time.After(2 * time.Second):
			t.Fatal("listener refresh did not stop after cancellation")
		}
		select {
		case <-handlerDone:
		case <-time.After(2 * time.Second):
			t.Fatal("in-flight HTTP handler did not observe cancellation")
		}
		time.Sleep(50 * time.Millisecond)
		assert.Equal(t, int32(1), calls.Load())
	})

	t.Run("create response before the retry deadline persists listener id through public apply", func(t *testing.T) {
		createCalls := 0
		wireClient := nlbListenerWireClientWithRetry(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "CreateListener":
				createCalls++
				time.Sleep(1500 * time.Millisecond)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"ListenerId": "lsn-late-core@80", "JobId": "create-job"})
			case "GetListenerAttribute":
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"ListenerId": "lsn-late-core@80", "ListenerStatus": "Running", "ListenerProtocol": "TCP", "ListenerPort": 80,
					"LoadBalancerId": "nlb-test", "ServerGroupId": "sgp-test",
				})
			case "ListListeners":
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Listeners": []interface{}{}})
			default:
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
			}
		}, 2)
		r := ResourceListener()
		raw, config := nlbListenerUnitRawConfig(r, nil)
		diff, err := r.Diff(context.Background(), nil, config, nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a create diff")
		}
		diff.RawConfig = raw
		state, diags := r.Apply(context.Background(), nil, diff, wireClient)
		assert.False(t, diags.HasError(), fmt.Sprint(diags))
		assert.Equal(t, 1, createCalls)
		if state != nil {
			assert.Equal(t, "lsn-late-core@80", state.ID)
		} else {
			t.Fatal("expected a state containing the late listener ID")
		}
	})
	t.Run("create beyond the join grace cancels the wire request without persisting an id", func(t *testing.T) {
		originalGrace := listenerWriteJoinGrace
		listenerWriteJoinGrace = 10 * time.Millisecond
		defer func() { listenerWriteJoinGrace = originalGrace }()
		var createCalls atomic.Int32
		requestCanceled := make(chan struct{})
		var cancelOnce sync.Once
		wireClient := nlbListenerWireClientWithRetry(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Form.Get("Action") == "ListListeners" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Listeners": []interface{}{}})
				return
			}
			if r.Form.Get("Action") != "CreateListener" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
				return
			}
			createCalls.Add(1)
			select {
			case <-time.After(1500 * time.Millisecond):
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"ListenerId": "lsn-after-grace@80"})
			case <-r.Context().Done():
				cancelOnce.Do(func() { close(requestCanceled) })
			}
		}, 1)
		r := ResourceListener()
		raw, config := nlbListenerUnitRawConfig(r, nil)
		diff, err := r.Diff(context.Background(), nil, config, nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a create diff")
		}
		diff.RawConfig = raw
		state, diags := r.Apply(context.Background(), nil, diff, wireClient)
		assert.True(t, diags.HasError(), "expected the short retry deadline to fail Apply")
		assert.Equal(t, int32(1), createCalls.Load())
		if state != nil {
			assert.Empty(t, state.ID)
		}
		select {
		case <-requestCanceled:
		case <-time.After(2 * time.Second):
			t.Fatal("the in-flight CreateListener request did not observe cancellation")
		}
	})
	t.Run("create committed before cancellation returns an explicit unknown outcome without adoption or a follow-up write", func(t *testing.T) {
		originalGrace := listenerWriteJoinGrace
		listenerWriteJoinGrace = 10 * time.Millisecond
		defer func() { listenerWriteJoinGrace = originalGrace }()
		var createCalls atomic.Int32
		var stopCalls atomic.Int32
		wireClient := nlbListenerWireClientWithRetry(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "CreateListener":
				createCalls.Add(1)
				<-r.Context().Done()
			case "StopListener":
				stopCalls.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			case "GetListenerAttribute":
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"ListenerId": "lsn-committed-create@80", "ListenerStatus": "Running", "ListenerProtocol": "TCP", "ListenerPort": 80,
					"LoadBalancerId": "nlb-test", "ServerGroupId": "sgp-test",
				})
			}
		}, 1)
		r := ResourceListener()
		raw, config := nlbListenerUnitRawConfigTopLevel(r, map[string]cty.Value{"status": cty.StringVal("Stopped")})
		diff, err := r.Diff(context.Background(), nil, config, nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a create diff")
		}
		diff.RawConfig = raw
		state, diags := r.Apply(context.Background(), nil, diff, wireClient)
		assert.True(t, diags.HasError(), "an unproven identity must not be adopted or reported as success")
		assert.Contains(t, fmt.Sprint(diags), "ClientToken")
		assert.Contains(t, fmt.Sprint(diags), "import")
		assert.Equal(t, int32(1), createCalls.Load())
		assert.Zero(t, stopCalls.Load(), "the unknown Create result must not trigger a follow-up write")
		if state != nil {
			assert.Empty(t, state.ID)
		}
	})
	t.Run("create EOF after server commit returns an explicit unknown outcome with a stable client token", func(t *testing.T) {
		var createCalls atomic.Int32
		var mu sync.Mutex
		clientTokens := []string{}
		wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Form.Get("Action") != "CreateListener" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			createCalls.Add(1)
			mu.Lock()
			clientTokens = append(clientTokens, r.PostForm.Get("ClientToken"))
			mu.Unlock()
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				t.Error("the test server does not support hijacking")
				return
			}
			conn, _, err := hijacker.Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			_ = conn.Close()
		})
		r := ResourceListener()
		raw, config := nlbListenerUnitRawConfig(r, nil)
		diff, err := r.Diff(context.Background(), nil, config, nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a create diff")
		}
		diff.RawConfig = raw
		state, diags := r.Apply(context.Background(), nil, diff, wireClient)
		assert.True(t, diags.HasError())
		assert.Contains(t, fmt.Sprint(diags), "ClientToken")
		assert.Contains(t, fmt.Sprint(diags), "import")
		assert.Equal(t, int32(4), createCalls.Load())
		if state != nil {
			assert.Empty(t, state.ID)
		}
		mu.Lock()
		defer mu.Unlock()
		if assert.Len(t, clientTokens, 4) {
			for _, token := range clientTokens {
				assert.Equal(t, clientTokens[0], token)
			}
		}
	})
	t.Run("create reconciliation does not adopt a preexisting listener", func(t *testing.T) {
		originalGrace := listenerWriteJoinGrace
		listenerWriteJoinGrace = 10 * time.Millisecond
		defer func() { listenerWriteJoinGrace = originalGrace }()
		var createCalls atomic.Int32
		var readCalls atomic.Int32
		wireClient := nlbListenerWireClientWithRetry(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "CreateListener":
				createCalls.Add(1)
				<-r.Context().Done()
			case "ListListeners":
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Listeners": []interface{}{
					map[string]interface{}{
						"ListenerId": "lsn-preexisting@80", "ListenerStatus": "Running", "ListenerProtocol": "TCP", "ListenerPort": 80,
						"LoadBalancerId": "nlb-test", "ServerGroupId": "sgp-test",
					},
				}})
			case "GetListenerAttribute":
				readCalls.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			}
		}, 1)
		r := ResourceListener()
		raw, config := nlbListenerUnitRawConfig(r, nil)
		diff, err := r.Diff(context.Background(), nil, config, nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a create diff")
		}
		diff.RawConfig = raw
		state, diags := r.Apply(context.Background(), nil, diff, wireClient)
		assert.True(t, diags.HasError())
		assert.Equal(t, int32(1), createCalls.Load())
		assert.Zero(t, readCalls.Load())
		if state != nil {
			assert.Empty(t, state.ID)
		}
	})
	t.Run("update committed before cancellation confirms the applied attributes without a duplicate write", func(t *testing.T) {
		originalGrace := listenerWriteJoinGrace
		listenerWriteJoinGrace = 10 * time.Millisecond
		defer func() { listenerWriteJoinGrace = originalGrace }()
		oldAttributes := map[string]interface{}{
			"listener_protocol": "TCP", "listener_port": 80, "load_balancer_id": "nlb-test", "server_group_id": "sgp-test",
			"tags": map[string]interface{}{"env": "old"},
		}
		dOld, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
		dOld.SetId("lsn-committed-update@80")
		for key, value := range oldAttributes {
			assert.NoError(t, dOld.Set(key, value))
		}
		diff, err := newInstanceDiff("alicloud_nlb_listener", oldAttributes, map[string]interface{}{
			"listener_description": "committed-update", "tags": map[string]interface{}{"env": "new"},
		}, dOld.State())
		assert.NoError(t, err)
		dUpdate, _ := schema.InternalMap(ResourceListener().Schema).Data(dOld.State(), diff)
		var committed atomic.Bool
		var updateCalls atomic.Int32
		var tagCalls atomic.Int32
		var untagCalls atomic.Int32
		wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "UpdateListenerAttribute":
				updateCalls.Add(1)
				committed.Store(true)
				hijacker, ok := w.(http.Hijacker)
				if !ok {
					t.Error("the test server does not support hijacking")
					return
				}
				conn, _, err := hijacker.Hijack()
				if err != nil {
					t.Error(err)
					return
				}
				_ = conn.Close()
			case "TagResources":
				tagCalls.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			case "UntagResources":
				untagCalls.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			case "GetListenerAttribute":
				description := ""
				if committed.Load() {
					description = "committed-update"
				}
				tagValue := "old"
				if tagCalls.Load() > 0 {
					tagValue = "new"
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"ListenerId": "lsn-committed-update@80", "ListenerStatus": "Running", "ListenerDescription": description,
					"ListenerProtocol": "TCP", "ListenerPort": 80, "LoadBalancerId": "nlb-test", "ServerGroupId": "sgp-test",
					"Tags": []interface{}{map[string]interface{}{"Key": "env", "Value": tagValue}},
				})
			}
		})
		err = resourceListenerUpdate(dUpdate, wireClient)
		assert.NoError(t, err)
		assert.Equal(t, int32(4), updateCalls.Load())
		assert.Equal(t, int32(1), untagCalls.Load())
		assert.Equal(t, int32(1), tagCalls.Load())
		assert.Equal(t, "committed-update", dUpdate.Get("listener_description"))
		assert.Equal(t, map[string]interface{}{"env": "new"}, dUpdate.Get("tags"))
	})
	t.Run("update beyond the join grace cancels the wire request and rejects an unconfirmed result", func(t *testing.T) {
		originalGrace := listenerWriteJoinGrace
		listenerWriteJoinGrace = 10 * time.Millisecond
		defer func() { listenerWriteJoinGrace = originalGrace }()
		oldAttributes := map[string]interface{}{
			"listener_protocol": "TCP",
			"listener_port":     80,
			"load_balancer_id":  "nlb-test",
			"server_group_id":   "sgp-test",
		}
		dOld, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
		dOld.SetId("lsn-late-update@80")
		for key, value := range oldAttributes {
			assert.NoError(t, dOld.Set(key, value))
		}
		diff, err := newInstanceDiff("alicloud_nlb_listener", oldAttributes, map[string]interface{}{"listener_description": "late-update"}, dOld.State())
		assert.NoError(t, err)
		dUpdate, _ := schema.InternalMap(ResourceListener().Schema).Data(dOld.State(), diff)
		var updateCalls atomic.Int32
		var readCalls atomic.Int32
		requestCanceled := make(chan struct{})
		var cancelOnce sync.Once
		wireClient := nlbListenerWireClientWithRetry(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "UpdateListenerAttribute":
				updateCalls.Add(1)
				select {
				case <-time.After(1500 * time.Millisecond):
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"JobId": "late-update-job"})
				case <-r.Context().Done():
					cancelOnce.Do(func() { close(requestCanceled) })
				}
			case "GetListenerAttribute":
				readCalls.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"ListenerId": "lsn-late-update@80", "ListenerStatus": "Running"})
			default:
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
			}
		}, 1)
		err = resourceListenerUpdate(dUpdate, wireClient)
		assert.ErrorContains(t, err, context.DeadlineExceeded.Error())
		assert.Equal(t, int32(1), updateCalls.Load())
		assert.Equal(t, int32(1), readCalls.Load(), "one bounded reconciliation read is allowed, with no second write")
		assert.Equal(t, "lsn-late-update@80", dUpdate.Id())
		select {
		case <-requestCanceled:
		case <-time.After(2 * time.Second):
			t.Fatal("the in-flight UpdateListenerAttribute request did not observe cancellation")
		}
	})
	t.Run("update does not start a new budget after the live read exhausts the operation timeout", func(t *testing.T) {
		r := ResourceListener()
		updateTimeout := 50 * time.Millisecond
		r.Timeouts.Update = &updateTimeout
		dOld, _ := schema.InternalMap(r.Schema).Data(nil, nil)
		dOld.SetId("lsn-update-budget@80")
		for key, value := range map[string]interface{}{
			"listener_protocol": "TCP",
			"listener_port":     80,
			"load_balancer_id":  "nlb-test",
			"server_group_id":   "sgp-test",
		} {
			assert.NoError(t, dOld.Set(key, value))
		}
		raw, config := nlbListenerUnitRawConfig(r, map[string]cty.Value{
			"proxy_protocol_config_cn_id_enabled": cty.BoolVal(true),
		})
		diff, err := r.Diff(context.Background(), dOld.State(), config, nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected an update diff")
		}
		diff.RawConfig = raw
		var updateCalls atomic.Int32
		wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "GetListenerAttribute":
				time.Sleep(100 * time.Millisecond)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"ListenerId": "lsn-update-budget@80", "ListenerStatus": "Running", "ListenerProtocol": "TCP", "ListenerPort": 80,
					"LoadBalancerId": "nlb-test", "ServerGroupId": "sgp-test",
					"ProxyProtocolV2Config": map[string]interface{}{"Ppv2CnIdEnabled": false},
				})
			case "UpdateListenerAttribute":
				updateCalls.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"JobId": "unexpected-new-budget"})
			default:
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
			}
		})
		state, diags := r.Apply(context.Background(), dOld.State(), diff, wireClient)
		assert.True(t, diags.HasError(), "expected the operation deadline to stop the update")
		assert.Zero(t, updateCalls.Load(), "UpdateListenerAttribute must not receive a new budget")
		if state != nil {
			assert.Equal(t, "lsn-update-budget@80", state.ID)
		}
	})
	t.Run("update attribute deadline prevents job polling and trailing reads", func(t *testing.T) {
		r := ResourceListener()
		updateTimeout := 50 * time.Millisecond
		r.Timeouts.Update = &updateTimeout
		dOld, _ := schema.InternalMap(r.Schema).Data(nil, nil)
		dOld.SetId("lsn-attribute-budget@80")
		for key, value := range map[string]interface{}{
			"listener_protocol": "TCP", "listener_port": 80, "load_balancer_id": "nlb-test", "server_group_id": "sgp-test",
		} {
			assert.NoError(t, dOld.Set(key, value))
		}
		raw, config := nlbListenerUnitRawConfigTopLevel(r, map[string]cty.Value{
			"listener_description": cty.StringVal("after-attribute"),
		})
		diff, err := r.Diff(context.Background(), dOld.State(), config, nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected an update diff")
		}
		diff.RawConfig = raw
		var updateCalls atomic.Int32
		var jobCalls atomic.Int32
		var readCalls atomic.Int32
		wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "UpdateListenerAttribute":
				updateCalls.Add(1)
				time.Sleep(100 * time.Millisecond)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"JobId": "unexpected-after-attribute"})
			case "GetJobStatus":
				jobCalls.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			case "GetListenerAttribute":
				readCalls.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			}
		})
		_, diags := r.Apply(context.Background(), dOld.State(), diff, wireClient)
		assert.True(t, diags.HasError())
		assert.Equal(t, int32(1), updateCalls.Load())
		assert.Zero(t, jobCalls.Load())
		assert.Equal(t, int32(1), readCalls.Load(), "only the bounded reconciliation read is allowed")
	})
	t.Run("update status deadline prevents a later attribute write", func(t *testing.T) {
		r := ResourceListener()
		updateTimeout := 50 * time.Millisecond
		r.Timeouts.Update = &updateTimeout
		dOld, _ := schema.InternalMap(r.Schema).Data(nil, nil)
		dOld.SetId("lsn-status-budget@80")
		for key, value := range map[string]interface{}{
			"listener_protocol": "TCP", "listener_port": 80, "load_balancer_id": "nlb-test", "server_group_id": "sgp-test",
			"status": "Running", "listener_description": "before-status",
		} {
			assert.NoError(t, dOld.Set(key, value))
		}
		raw, config := nlbListenerUnitRawConfigTopLevel(r, map[string]cty.Value{
			"status": cty.StringVal("Stopped"), "listener_description": cty.StringVal("after-status"),
		})
		diff, err := r.Diff(context.Background(), dOld.State(), config, nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected an update diff")
		}
		diff.RawConfig = raw
		var stopCalls atomic.Int32
		var updateCalls atomic.Int32
		wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "GetListenerAttribute":
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"ListenerId": "lsn-status-budget@80", "ListenerStatus": "Running"})
			case "StopListener":
				stopCalls.Add(1)
				time.Sleep(100 * time.Millisecond)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			case "UpdateListenerAttribute":
				updateCalls.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"JobId": "unexpected-after-status"})
			}
		})
		_, diags := r.Apply(context.Background(), dOld.State(), diff, wireClient)
		assert.True(t, diags.HasError())
		assert.Equal(t, int32(1), stopCalls.Load())
		assert.Zero(t, updateCalls.Load())
	})
	t.Run("tags-only update and trailing read do not start another budget", func(t *testing.T) {
		r := ResourceListener()
		updateTimeout := 50 * time.Millisecond
		r.Timeouts.Update = &updateTimeout
		dOld, _ := schema.InternalMap(r.Schema).Data(nil, nil)
		dOld.SetId("lsn-tags-budget@80")
		for key, value := range map[string]interface{}{
			"listener_protocol": "TCP", "listener_port": 80, "load_balancer_id": "nlb-test", "server_group_id": "sgp-test",
			"tags": map[string]interface{}{"env": "old"},
		} {
			assert.NoError(t, dOld.Set(key, value))
		}
		raw, config := nlbListenerUnitRawConfigTopLevel(r, map[string]cty.Value{
			"tags": cty.MapVal(map[string]cty.Value{"env": cty.StringVal("new")}),
		})
		diff, err := r.Diff(context.Background(), dOld.State(), config, nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected an update diff")
		}
		diff.RawConfig = raw
		var tagCalls atomic.Int32
		var untagCalls atomic.Int32
		var readCalls atomic.Int32
		wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "TagResources":
				tagCalls.Add(1)
				time.Sleep(100 * time.Millisecond)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			case "UntagResources":
				untagCalls.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			case "GetListenerAttribute":
				readCalls.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"ListenerId": "lsn-tags-budget@80", "ListenerStatus": "Running"})
			}
		})
		_, diags := r.Apply(context.Background(), dOld.State(), diff, wireClient)
		assert.True(t, diags.HasError())
		assert.Equal(t, int32(1), untagCalls.Load())
		assert.Equal(t, int32(1), tagCalls.Load())
		assert.Zero(t, readCalls.Load())

		cancelledCtx, cancel := context.WithCancel(context.Background())
		cancel()
		err = resourceListenerReadWithContext(cancelledCtx, dOld, wireClient)
		assert.ErrorContains(t, err, context.Canceled.Error())
		assert.Zero(t, readCalls.Load())
	})
	for _, testCase := range []struct {
		name        string
		proxyConfig map[string]interface{}
		expected    map[string]interface{}
		absent      []string
	}{
		{
			name: "create restores omitted ep id false and omits cn id",
			proxyConfig: map[string]interface{}{
				"proxy_protocol_config_vpc_id_enabled": true,
			},
			expected: map[string]interface{}{"Ppv2PrivateLinkEpIdEnabled": false},
			absent:   []string{"Ppv2CnIdEnabled"},
		},
		{
			name: "create preserves explicit false",
			proxyConfig: map[string]interface{}{
				"proxy_protocol_config_private_link_ep_id_enabled": false,
				"proxy_protocol_config_cn_id_enabled":              false,
			},
			expected: map[string]interface{}{"Ppv2PrivateLinkEpIdEnabled": false, "Ppv2CnIdEnabled": false},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			d, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
			d.MarkNewResource()
			for key, value := range map[string]interface{}{
				"listener_protocol": "TCP",
				"listener_port":     80,
				"load_balancer_id":  "nlb-test",
				"server_group_id":   "sgp-test",
			} {
				assert.NoError(t, d.Set(key, value))
			}
			assert.NoError(t, d.Set("proxy_protocol_config", []map[string]interface{}{testCase.proxyConfig}))
			wireCalls := 0
			wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
				wireCalls++
				assert.Equal(t, "CreateListener", r.Form.Get("Action"))
				serialized := r.PostForm.Get("ProxyProtocolV2Config")
				assert.NotEmpty(t, serialized)
				var payload map[string]interface{}
				assert.NoError(t, json.Unmarshal([]byte(serialized), &payload))
				for key, expected := range testCase.expected {
					value, exists := payload[key]
					assert.True(t, exists, key)
					assert.Equal(t, expected, value, key)
				}
				for _, key := range testCase.absent {
					_, exists := payload[key]
					assert.False(t, exists, key)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "StopAfterCapture", "Message": "request captured"})
			})
			err := resourceListenerCreate(d, wireClient)
			assert.Error(t, err)
			assert.Equal(t, 1, wireCalls)
		})
	}

	// Update
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:    tea.String("loadEndpoint error"),
			Data:    tea.String("loadEndpoint error"),
			Message: tea.String("loadEndpoint error"),
		}
	})
	err = resourceListenerUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	// UpdateListenerAttribute
	attributesDiff := map[string]interface{}{
		"alpn_enabled":           false,
		"alpn_policy":            "UpdateListenerAttributeValue",
		"ca_certificate_ids":     []interface{}{"UpdateListenerAttributeValue3"},
		"ca_enabled":             false,
		"certificate_ids":        []interface{}{"UpdateListenerAttributeValue3"},
		"cps":                    15,
		"idle_timeout":           15,
		"listener_description":   "UpdateListenerAttributeValue",
		"mss":                    15,
		"proxy_protocol_enabled": false,
		"sec_sensor_enabled":     false,
		"security_policy_id":     "UpdateListenerAttributeValue",
		"server_group_id":        "UpdateListenerAttributeValue",
	}
	diff, err := newInstanceDiff("alicloud_nlb_listener", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(ResourceListener().Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetListenerAttribute Response
		"AlpnEnabled": false,
		"AlpnPolicy":  "UpdateListenerAttributeValue",
		"CaCertificateIds": []interface{}{
			"UpdateListenerAttributeValue3",
		},
		"CaEnabled": false,
		"CertificateIds": []interface{}{
			"UpdateListenerAttributeValue3",
		},
		"Cps":                  15,
		"IdleTimeout":          15,
		"ListenerDescription":  "UpdateListenerAttributeValue",
		"Mss":                  15,
		"ProxyProtocolEnabled": false,
		"SecSensorEnabled":     false,
		"SecurityPolicyId":     "UpdateListenerAttributeValue",
		"ServerGroupId":        "UpdateListenerAttributeValue",
		"JobId":                "update-listener-job-id",
	}
	errorCodes = []string{"NonRetryableError", "SystemBusy", "IncorrectStatus.listener", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		updateCalls := 0
		clientTokens := []string{}
		legacyPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			return ReadMockResponse, nil
		})
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, ctx context.Context, _, _, action string, _, request map[string]interface{}) (map[string]interface{}, error) {
			if action == "UpdateListenerAttribute" {
				updateCalls++
				token, _ := request["ClientToken"].(string)
				clientTokens = append(clientTokens, token)
				if ctx == nil {
					t.Error("UpdateListenerAttribute context is nil")
				} else {
					if _, ok := ctx.Deadline(); !ok {
						t.Error("UpdateListenerAttribute context has no deadline")
					}
					assert.NoError(t, ctx.Err())
				}
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceListenerUpdate(dExisted, rawClient)
		patches.Reset()
		legacyPatches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
			assert.Equal(t, 1, updateCalls)
		default:
			assert.Nil(t, err)
			assert.GreaterOrEqual(t, updateCalls, 2)
			dCompare, _ := schema.InternalMap(ResourceListener().Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		assert.NotEmpty(t, clientTokens)
		for _, token := range clientTokens {
			assert.NotEmpty(t, token)
			assert.Equal(t, clientTokens[0], token)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	for _, testCase := range []struct {
		name            string
		oldCnId         *bool
		newCnId         *bool
		oldVpc          bool
		newVpc          bool
		expectVpcExists bool
		expectCnId      bool
		expectExists    bool
	}{
		{name: "update never-set cn id stays absent", oldVpc: false, newVpc: true, expectVpcExists: true},
		{name: "update removal after false stays absent", oldCnId: func() *bool { v := false; return &v }(), oldVpc: false, newVpc: true, expectVpcExists: true},
		{name: "update removal after true stays absent", oldCnId: func() *bool { v := true; return &v }(), oldVpc: false, newVpc: true, expectVpcExists: true},
		{name: "update explicit true to false", oldCnId: func() *bool { v := true; return &v }(), newCnId: func() *bool { v := false; return &v }(), oldVpc: false, newVpc: false, expectVpcExists: true, expectCnId: false, expectExists: true},
		{name: "update unchanged configured cn id retained on sibling change", oldCnId: func() *bool { v := true; return &v }(), newCnId: func() *bool { v := true; return &v }(), oldVpc: false, newVpc: true, expectVpcExists: true, expectCnId: true, expectExists: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			r := ResourceListener()
			oldBlock := map[string]interface{}{
				"proxy_protocol_config_vpc_id_enabled": testCase.oldVpc,
			}
			if testCase.oldCnId != nil {
				oldBlock["proxy_protocol_config_cn_id_enabled"] = *testCase.oldCnId
			}
			dOld, _ := schema.InternalMap(r.Schema).Data(nil, nil)
			dOld.SetId("lsn-test")
			for key, value := range map[string]interface{}{
				"listener_protocol":     "TCP",
				"listener_port":         80,
				"load_balancer_id":      "nlb-test",
				"server_group_id":       "sgp-test",
				"proxy_protocol_config": []map[string]interface{}{oldBlock},
			} {
				assert.NoError(t, dOld.Set(key, value))
			}
			newBlock := map[string]cty.Value{
				"proxy_protocol_config_vpc_id_enabled": cty.BoolVal(testCase.newVpc),
			}
			if testCase.newCnId != nil {
				newBlock["proxy_protocol_config_cn_id_enabled"] = cty.BoolVal(*testCase.newCnId)
			}
			raw, config := nlbListenerUnitRawConfig(r, newBlock)
			diff, err := r.Diff(context.Background(), dOld.State(), config, nil)
			assert.NoError(t, err)
			if diff == nil {
				t.Fatal("expected an update diff")
			}
			diff.RawConfig = raw
			wireCalls := 0
			wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "GetListenerAttribute" {
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"ListenerStatus": "Running", "ProxyProtocolV2Config": map[string]interface{}{}})
					return
				}
				wireCalls++
				assert.Equal(t, "UpdateListenerAttribute", r.Form.Get("Action"))
				serialized := r.PostForm.Get("ProxyProtocolV2Config")
				assert.NotEmpty(t, serialized)
				var payload map[string]interface{}
				assert.NoError(t, json.Unmarshal([]byte(serialized), &payload))
				vpcValue, vpcExists := payload["Ppv2VpcIdEnabled"]
				assert.Equal(t, testCase.expectVpcExists, vpcExists)
				if testCase.expectVpcExists {
					assert.Equal(t, testCase.newVpc, vpcValue)
				}
				for _, key := range []string{"Ppv2PrivateLinkEpIdEnabled", "Ppv2PrivateLinkEpsIdEnabled"} {
					_, exists := payload[key]
					assert.False(t, exists, key)
				}
				assert.Empty(t, r.PostForm.Get("ProxyProtocolEnabled"))
				value, exists := payload["Ppv2CnIdEnabled"]
				assert.Equal(t, testCase.expectExists, exists)
				if testCase.expectExists {
					assert.Equal(t, testCase.expectCnId, value)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "StopAfterCapture", "Message": "request captured"})
			})
			_, diags := r.Apply(context.Background(), dOld.State(), diff, wireClient)
			assert.True(t, diags.HasError())
			assert.Equal(t, 1, wireCalls)
		})
	}

	t.Run("update writes configured fields and preserves live omitted values", func(t *testing.T) {
		r := ResourceListener()
		dOld, _ := schema.InternalMap(r.Schema).Data(nil, nil)
		dOld.SetId("lsn-live-merge")
		for key, value := range map[string]interface{}{
			"listener_protocol":      "TCP",
			"listener_port":          80,
			"load_balancer_id":       "nlb-test",
			"server_group_id":        "sgp-test",
			"proxy_protocol_enabled": true,
			"proxy_protocol_config": []map[string]interface{}{{
				"proxy_protocol_config_vpc_id_enabled":              false,
				"proxy_protocol_config_cn_id_enabled":               true,
				"proxy_protocol_config_private_link_ep_id_enabled":  false,
				"proxy_protocol_config_private_link_eps_id_enabled": false,
			}},
		} {
			assert.NoError(t, dOld.Set(key, value))
		}
		raw, config := nlbListenerUnitRawConfig(r, map[string]cty.Value{
			"proxy_protocol_config_vpc_id_enabled":             cty.BoolVal(true),
			"proxy_protocol_config_cn_id_enabled":              cty.BoolVal(true),
			"proxy_protocol_config_private_link_ep_id_enabled": cty.BoolVal(false),
		})
		diff, err := r.Diff(context.Background(), dOld.State(), config, nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected an update diff")
		}
		diff.RawConfig = raw
		liveConfig := map[string]interface{}{
			"Ppv2VpcIdEnabled":              false,
			"Ppv2CnIdEnabled":               false,
			"Ppv2PrivateLinkEpIdEnabled":    true,
			"Ppv2PrivateLinkEpsIdEnabled":   true,
			"Ppv2FutureServerOwnedProperty": "preserve",
		}
		updateCalls := 0
		wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Form.Get("Action") == "GetListenerAttribute" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"ListenerStatus": "Running", "ProxyProtocolEnabled": false, "ProxyProtocolV2Config": liveConfig})
				return
			}
			updateCalls++
			assert.Equal(t, "UpdateListenerAttribute", r.Form.Get("Action"))
			assert.Equal(t, "false", r.PostForm.Get("ProxyProtocolEnabled"))
			var payload map[string]interface{}
			assert.NoError(t, json.Unmarshal([]byte(r.PostForm.Get("ProxyProtocolV2Config")), &payload))
			assert.Equal(t, true, payload["Ppv2VpcIdEnabled"])
			assert.Equal(t, true, payload["Ppv2CnIdEnabled"])
			assert.Equal(t, false, payload["Ppv2PrivateLinkEpIdEnabled"])
			assert.Equal(t, true, payload["Ppv2PrivateLinkEpsIdEnabled"])
			assert.Equal(t, "preserve", payload["Ppv2FutureServerOwnedProperty"])
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "StopAfterCapture", "Message": "request captured"})
		})
		_, diags := r.Apply(context.Background(), dOld.State(), diff, wireClient)
		assert.True(t, diags.HasError())
		assert.Equal(t, 1, updateCalls)
	})

	t.Run("proxy config read failure precedes status mutation", func(t *testing.T) {
		oldAttributes := map[string]interface{}{
			"listener_protocol": "TCP",
			"listener_port":     80,
			"load_balancer_id":  "nlb-test",
			"server_group_id":   "sgp-test",
			"status":            "Running",
			"proxy_protocol_config": []map[string]interface{}{{
				"proxy_protocol_config_cn_id_enabled": false,
			}},
		}
		dOld, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
		dOld.SetId("lsn-read-before-stop")
		for key, value := range oldAttributes {
			assert.NoError(t, dOld.Set(key, value))
		}
		diff, err := newInstanceDiff("alicloud_nlb_listener", oldAttributes, map[string]interface{}{
			"status": "Stopped",
			"proxy_protocol_config": []map[string]interface{}{{
				"proxy_protocol_config_cn_id_enabled": true,
			}},
		}, dOld.State())
		assert.NoError(t, err)
		dUpdate, _ := schema.InternalMap(ResourceListener().Schema).Data(dOld.State(), diff)
		statusCalls := 0
		updateCalls := 0
		wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "GetListenerAttribute":
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "Forbidden.NoPermission"})
			case "StopListener":
				statusCalls++
			case "UpdateListenerAttribute":
				updateCalls++
			}
		})
		err = resourceListenerUpdate(dUpdate, wireClient)
		assert.ErrorContains(t, err, "Forbidden.NoPermission")
		assert.Zero(t, statusCalls)
		assert.Zero(t, updateCalls)
	})

	for _, priorCnId := range []bool{false, true} {
		t.Run(fmt.Sprintf("update removal without raw config stays absent after %t", priorCnId), func(t *testing.T) {
			oldAttributes := map[string]interface{}{
				"listener_protocol": "TCP",
				"listener_port":     80,
				"load_balancer_id":  "nlb-test",
				"server_group_id":   "sgp-test",
				"proxy_protocol_config": []map[string]interface{}{{
					"proxy_protocol_config_vpc_id_enabled": false,
					"proxy_protocol_config_cn_id_enabled":  priorCnId,
				}},
			}
			dOld, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
			dOld.SetId("lsn-test")
			for key, value := range oldAttributes {
				assert.NoError(t, dOld.Set(key, value))
			}
			diff, err := newInstanceDiff("alicloud_nlb_listener", oldAttributes, map[string]interface{}{
				"proxy_protocol_config": []map[string]interface{}{{
					"proxy_protocol_config_vpc_id_enabled": true,
				}},
			}, dOld.State())
			assert.NoError(t, err)
			dUpdate, _ := schema.InternalMap(ResourceListener().Schema).Data(dOld.State(), diff)
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, request map[string]interface{}) (map[string]interface{}, error) {
				if action == "GetListenerAttribute" {
					return map[string]interface{}{"ListenerStatus": "Running", "ProxyProtocolV2Config": map[string]interface{}{}}, nil
				}
				var payload map[string]interface{}
				assert.NoError(t, json.Unmarshal([]byte(request["ProxyProtocolV2Config"].(string)), &payload))
				_, exists := payload["Ppv2CnIdEnabled"]
				assert.False(t, exists)
				return nil, &tea.SDKError{Code: tea.String("StopAfterCapture"), StatusCode: tea.Int(400)}
			})
			err = resourceListenerUpdate(dUpdate, rawClient)
			patches.Reset()
			assert.Error(t, err)
		})
	}

	for _, testCase := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "200 empty", status: http.StatusOK},
		{name: "200 truncated", status: http.StatusOK, body: `{"JobId":`},
		{name: "408 empty", status: http.StatusRequestTimeout},
	} {
		t.Run("update reconciles unreadable response: "+testCase.name, func(t *testing.T) {
			oldAttributes := map[string]interface{}{
				"listener_protocol": "TCP",
				"listener_port":     80,
				"load_balancer_id":  "nlb-test",
				"server_group_id":   "sgp-test",
				"idle_timeout":      10,
			}
			dOld, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
			dOld.SetId("lsn-unreadable-update")
			for key, value := range oldAttributes {
				assert.NoError(t, dOld.Set(key, value))
			}
			diff, err := newInstanceDiff("alicloud_nlb_listener", oldAttributes, map[string]interface{}{"idle_timeout": 25}, dOld.State())
			assert.NoError(t, err)
			dUpdate, _ := schema.InternalMap(ResourceListener().Schema).Data(dOld.State(), diff)
			updateCalls := 0
			listenerReads := 0
			wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "UpdateListenerAttribute":
					updateCalls++
					w.WriteHeader(testCase.status)
					_, _ = w.Write([]byte(testCase.body))
				case "GetListenerAttribute":
					listenerReads++
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"ListenerId":     "lsn-unreadable-update",
						"ListenerStatus": "Running",
						"IdleTimeout":    25,
						"ServerGroupId":  "sgp-test",
					})
				default:
					t.Errorf("unexpected action %s", r.Form.Get("Action"))
				}
			})
			err = resourceListenerUpdate(dUpdate, wireClient)
			assert.NoError(t, err)
			assert.Equal(t, 1, updateCalls)
			assert.GreaterOrEqual(t, listenerReads, 2)
			assert.Equal(t, 25, dUpdate.Get("idle_timeout"))
		})
	}

	t.Run("update propagates terminal job polling error", func(t *testing.T) {
		oldAttributes := map[string]interface{}{
			"listener_protocol": "TCP",
			"listener_port":     80,
			"load_balancer_id":  "nlb-test",
			"server_group_id":   "sgp-test",
			"proxy_protocol_config": []map[string]interface{}{{
				"proxy_protocol_config_cn_id_enabled": false,
			}},
		}
		dOld, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
		dOld.SetId("lsn-test")
		for key, value := range oldAttributes {
			assert.NoError(t, dOld.Set(key, value))
		}
		diff, err := newInstanceDiff("alicloud_nlb_listener", oldAttributes, map[string]interface{}{
			"proxy_protocol_config": []map[string]interface{}{{
				"proxy_protocol_config_cn_id_enabled": true,
			}},
		}, dOld.State())
		assert.NoError(t, err)
		dUpdate, _ := schema.InternalMap(ResourceListener().Schema).Data(dOld.State(), diff)
		jobCalls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			switch action {
			case "UpdateListenerAttribute":
				return map[string]interface{}{"JobId": "job-terminal-error"}, nil
			case "GetListenerAttribute":
				return map[string]interface{}{"ListenerStatus": "Running", "ProxyProtocolV2Config": map[string]interface{}{}}, nil
			case "GetJobStatus":
				jobCalls++
				return nil, &tea.SDKError{Code: tea.String("Forbidden.NoPermission"), Message: tea.String("terminal job polling error"), StatusCode: tea.Int(403)}
			default:
				return nil, &tea.SDKError{Code: tea.String("UnexpectedAction"), StatusCode: tea.Int(400)}
			}
		})
		err = resourceListenerUpdate(dUpdate, rawClient)
		patches.Reset()
		assert.ErrorContains(t, err, "Forbidden.NoPermission")
		assert.Equal(t, 1, jobCalls)
	})
	t.Run("update rechecks listener after job not found", func(t *testing.T) {
		oldAttributes := map[string]interface{}{
			"listener_protocol": "TCP",
			"listener_port":     80,
			"load_balancer_id":  "nlb-test",
			"server_group_id":   "sgp-test",
			"idle_timeout":      10,
		}
		dOld, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
		dOld.SetId("lsn-job-not-found")
		for key, value := range oldAttributes {
			assert.NoError(t, dOld.Set(key, value))
		}
		diff, err := newInstanceDiff("alicloud_nlb_listener", oldAttributes, map[string]interface{}{"idle_timeout": 25}, dOld.State())
		assert.NoError(t, err)
		dUpdate, _ := schema.InternalMap(ResourceListener().Schema).Data(dOld.State(), diff)
		jobCalls := 0
		listenerReads := 0
		contextPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			switch action {
			case "UpdateListenerAttribute":
				return map[string]interface{}{"JobId": "job-already-absent"}, nil
			case "GetJobStatus":
				jobCalls++
				return nil, &tea.SDKError{Code: tea.String("ResourceNotFound.JobId"), Message: tea.String("job not found"), StatusCode: tea.Int(404)}
			case "GetListenerAttribute":
				listenerReads++
				idleTimeout := 10
				if listenerReads > 1 {
					idleTimeout = 25
				}
				return map[string]interface{}{
					"ListenerStatus":   "Running",
					"IdleTimeout":      idleTimeout,
					"ServerGroupId":    "sgp-test",
					"CaCertificateIds": []interface{}{},
					"CertificateIds":   []interface{}{},
				}, nil
			default:
				return nil, &tea.SDKError{Code: tea.String("UnexpectedAction"), StatusCode: tea.Int(400)}
			}
		})
		err = resourceListenerUpdate(dUpdate, rawClient)
		contextPatches.Reset()
		assert.NoError(t, err)
		assert.Equal(t, 1, jobCalls)
		assert.GreaterOrEqual(t, listenerReads, 3)
		assert.Equal(t, 25, dUpdate.Get("idle_timeout"))
	})
	t.Run("listener refreshes return untyped nil on not found", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			return notFoundResponseMock("ResourceNotFound.listener")
		})
		service := NewService(rawClient.(*tfclient.AliyunClient))
		object, status, err := nlbListenerUpdateStateRefreshFunc(context.Background(), service, "lsn-absent-update", map[string]interface{}{"IdleTimeout": 25})()
		assert.NoError(t, err)
		assert.Nil(t, object)
		assert.Empty(t, status)
		object, status, err = service.NlbListenerStateRefreshFuncWithContext(context.Background(), "lsn-absent-read", "ListenerStatus", nil)()
		assert.NoError(t, err)
		assert.Nil(t, object)
		assert.Empty(t, status)
		patches.Reset()
	})
	t.Run("job not found fallback rejects stale listener attributes", func(t *testing.T) {
		listenerReads := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			if action != "GetListenerAttribute" {
				return nil, &tea.SDKError{Code: tea.String("UnexpectedAction"), StatusCode: tea.Int(400)}
			}
			listenerReads++
			return map[string]interface{}{"ListenerStatus": "Running", "IdleTimeout": 10}, nil
		})
		refresh := nlbListenerUpdateStateRefreshFunc(context.Background(), NewService(rawClient.(*tfclient.AliyunClient)), "lsn-stale-update", map[string]interface{}{"IdleTimeout": 25})
		for i := 0; i < 2; i++ {
			_, status, err := refresh()
			assert.NoError(t, err)
			assert.Equal(t, listenerUpdateResultUnconfirmed, status)
		}
		patches.Reset()
		assert.Equal(t, 2, listenerReads)
	})
	t.Run("job not found fallback normalizes values and requires explicit confirmation", func(t *testing.T) {
		request := map[string]interface{}{
			"ListenerId":            "lsn-request-only",
			"RegionId":              "cn-beijing",
			"ClientToken":           "request-only",
			"IdleTimeout":           25,
			"CertificateIds":        []string{"cert-old", "cert-new"},
			"ProxyProtocolV2Config": `{"Ppv2CnIdEnabled":true}`,
		}
		object := map[string]interface{}{
			"IdleTimeout":           "25",
			"CertificateIds":        []interface{}{"cert-new", "cert-old"},
			"ListenerStatus":        "Running",
			"ProxyProtocolV2Config": map[string]interface{}{"Ppv2CnIdEnabled": true},
		}
		matches, err := nlbListenerUpdateRequestMatches(object, request)
		assert.NoError(t, err)
		assert.True(t, matches)
		object["CertificateIds"] = []interface{}{"cert-new", "cert-new"}
		matches, err = nlbListenerUpdateRequestMatches(object, request)
		assert.NoError(t, err)
		assert.False(t, matches)
		object["CertificateIds"] = []interface{}{"cert-new", "cert-old"}
		object["ProxyProtocolV2Config"] = map[string]interface{}{"Ppv2CnIdEnabled": false}
		matches, err = nlbListenerUpdateRequestMatches(object, request)
		assert.NoError(t, err)
		assert.False(t, matches)
		object["ProxyProtocolV2Config"] = map[string]interface{}{"Ppv2CnIdEnabled": true}
		delete(object, "IdleTimeout")
		matches, err = nlbListenerUpdateRequestMatches(object, request)
		assert.NoError(t, err)
		assert.False(t, matches)
		delete(object, "CertificateIds")
		matches, err = nlbListenerUpdateRequestMatches(object, request)
		assert.NoError(t, err)
		assert.False(t, matches)
		delete(object, "ProxyProtocolV2Config")
		matches, err = nlbListenerUpdateRequestMatches(object, request)
		assert.NoError(t, err)
		assert.False(t, matches)
		object["ProxyProtocolV2Config"] = map[string]interface{}{}
		matches, err = nlbListenerUpdateRequestMatches(object, request)
		assert.NoError(t, err)
		assert.False(t, matches)
		object["IdleTimeout"] = float64(30)
		matches, err = nlbListenerUpdateRequestMatches(object, request)
		assert.NoError(t, err)
		assert.False(t, matches)

		clearRequest := map[string]interface{}{
			"ListenerDescription":   "",
			"CertificateIds":        []string{},
			"Cps":                   0,
			"Mss":                   float64(0),
			"ProxyProtocolV2Config": `{"Ppv2CnIdEnabled":false}`,
		}
		clearObject := map[string]interface{}{
			"ListenerDescription":   "",
			"CertificateIds":        []interface{}{},
			"Cps":                   "0",
			"Mss":                   float64(0),
			"ProxyProtocolV2Config": map[string]interface{}{"Ppv2CnIdEnabled": false},
		}
		matches, err = nlbListenerUpdateRequestMatches(clearObject, clearRequest)
		assert.NoError(t, err)
		assert.True(t, matches)
		delete(clearObject, "Cps")
		matches, err = nlbListenerUpdateRequestMatches(clearObject, clearRequest)
		assert.NoError(t, err)
		assert.False(t, matches)
	})
	t.Run("update propagates listener read failure after job not found", func(t *testing.T) {
		oldAttributes := map[string]interface{}{
			"listener_protocol": "TCP",
			"listener_port":     80,
			"load_balancer_id":  "nlb-test",
			"server_group_id":   "sgp-test",
			"idle_timeout":      10,
		}
		dOld, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
		dOld.SetId("lsn-job-not-found-read-error")
		for key, value := range oldAttributes {
			assert.NoError(t, dOld.Set(key, value))
		}
		diff, err := newInstanceDiff("alicloud_nlb_listener", oldAttributes, map[string]interface{}{"idle_timeout": 25}, dOld.State())
		assert.NoError(t, err)
		dUpdate, _ := schema.InternalMap(ResourceListener().Schema).Data(dOld.State(), diff)
		jobCalls := 0
		listenerReads := 0
		contextPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			switch action {
			case "UpdateListenerAttribute":
				return map[string]interface{}{"JobId": "job-absent-read-error"}, nil
			case "GetJobStatus":
				jobCalls++
				return nil, &tea.SDKError{Code: tea.String("ResourceNotFound.JobId"), Message: tea.String("job not found"), StatusCode: tea.Int(404)}
			case "GetListenerAttribute":
				listenerReads++
				return nil, &tea.SDKError{Code: tea.String("Forbidden.NoPermission"), Message: tea.String("listener read failed"), StatusCode: tea.Int(403)}
			default:
				return nil, &tea.SDKError{Code: tea.String("UnexpectedAction"), StatusCode: tea.Int(400)}
			}
		})
		err = resourceListenerUpdate(dUpdate, rawClient)
		contextPatches.Reset()
		assert.ErrorContains(t, err, "Forbidden.NoPermission")
		assert.Equal(t, 1, jobCalls)
		assert.Equal(t, 1, listenerReads)
	})
	t.Run("job polling honors canceled operation context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := NewService(rawClient.(*tfclient.AliyunClient)).DescribeAsyncGetJobStatusWithContext(ctx, time.Second, map[string]interface{}{"JobId": "job-canceled"})
		assert.ErrorIs(t, err, context.Canceled)
	})
	t.Run("job polling retries system busy and sends job id in body", func(t *testing.T) {
		jobCalls := 0
		wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			jobCalls++
			assert.Equal(t, "GetJobStatus", r.Form.Get("Action"))
			assert.Equal(t, "job-wire", r.PostForm.Get("JobId"))
			assert.Empty(t, r.URL.Query().Get("JobId"))
			w.Header().Set("Content-Type", "application/json")
			if jobCalls == 1 {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "SystemBusy", "Message": "retry"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Status": "Succeeded"})
		})
		response, err := NewService(wireClient).DescribeAsyncGetJobStatusWithContext(context.Background(), 10*time.Second, map[string]interface{}{"JobId": "job-wire"})
		assert.NoError(t, err)
		assert.Equal(t, "Succeeded", response["Status"])
		assert.Equal(t, 2, jobCalls)
	})
	t.Run("listener read retries system busy and preserves the listener id", func(t *testing.T) {
		readCalls := 0
		wireClient := nlbListenerWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			readCalls++
			assert.Equal(t, "GetListenerAttribute", r.Form.Get("Action"))
			assert.Equal(t, "lsn-system-busy", r.PostForm.Get("ListenerId"))
			assert.Empty(t, r.URL.Query().Get("ListenerId"))
			w.Header().Set("Content-Type", "application/json")
			if readCalls == 1 {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "SystemBusy", "Message": "retry"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ListenerId": "lsn-system-busy", "ListenerStatus": "Running"})
		})
		response, err := NewService(wireClient).DescribeNlbListenerWithContext(context.Background(), "lsn-system-busy")
		assert.NoError(t, err)
		assert.Equal(t, "lsn-system-busy", response["ListenerId"])
		assert.Equal(t, 2, readCalls)
	})
	t.Run("listener read honors the configured retry timeout", func(t *testing.T) {
		readCalls := 0
		wireClient := nlbListenerWireClientWithRetry(t, func(w http.ResponseWriter, r *http.Request) {
			readCalls++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "SystemBusy", "Message": "retry"})
		}, 1)
		start := time.Now()
		_, err := NewService(wireClient).DescribeNlbListenerWithContext(context.Background(), "lsn-retry-timeout")
		assert.Error(t, err)
		assert.Positive(t, readCalls)
		assert.Less(t, time.Since(start), 2*time.Second)
	})

	// StopListener
	attributesDiff = map[string]interface{}{
		"status": "Stopped",
	}
	diff, err = newInstanceDiff("alicloud_nlb_listener", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(ResourceListener().Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetListenerAttribute Response
		"ListenerStatus": "Stopped",
	}
	errorCodes = []string{"NonRetryableError", "SystemBusy", "IncorrectStatus.listener", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		stopCalls := 0
		contextPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, ctx context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			if action == "StopListener" {
				stopCalls++
				if _, ok := ctx.Deadline(); !ok {
					t.Error("StopListener context has no deadline")
				}
				assert.NoError(t, ctx.Err())
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceListenerUpdate(dExisted, rawClient)
		contextPatches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
			assert.Equal(t, 1, stopCalls)
		case "nil":
			assert.Nil(t, err)
			assert.Equal(t, 1, stopCalls)
		default:
			assert.Nil(t, err)
			assert.Equal(t, len(errorCodes)-index, stopCalls)
			dCompare, _ := schema.InternalMap(ResourceListener().Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// StartListener
	attributesDiff = map[string]interface{}{
		"status": "Running",
	}
	diff, err = newInstanceDiff("alicloud_nlb_listener", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(ResourceListener().Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetListenerAttribute Response
		"ListenerStatus": "Running",
	}
	errorCodes = []string{"NonRetryableError", "IncorrectStatus.listener", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		startCalls := 0
		contextPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, ctx context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			if action == "StartListener" {
				startCalls++
				if _, ok := ctx.Deadline(); !ok {
					t.Error("StartListener context has no deadline")
				}
				assert.NoError(t, ctx.Err())
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceListenerUpdate(dExisted, rawClient)
		contextPatches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
			assert.Equal(t, 1, startCalls)
		case "nil":
			assert.Nil(t, err)
			assert.Equal(t, 1, startCalls)
		default:
			assert.Nil(t, err)
			assert.Equal(t, len(errorCodes)-index, startCalls)
			dCompare, _ := schema.InternalMap(ResourceListener().Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "ResourceNotFound.listener", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			if action == "GetListenerAttribute" {
				switch errorCode {
				case "{}", "ResourceNotFound.listener":
					return notFoundResponseMock(errorCode)
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceListenerRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}", "ResourceNotFound.listener":
			assert.Nil(t, err)
		}
	}

	for _, testCase := range []struct {
		name         string
		responseBody map[string]interface{}
		expected     bool
	}{
		{
			name: "read preserves prior cn id when response omits it",
			responseBody: map[string]interface{}{
				"ListenerStatus": "Stopped",
				"ProxyProtocolV2Config": map[string]interface{}{
					"Ppv2VpcIdEnabled": true,
				},
			},
			expected: true,
		},
		{
			name: "read applies explicit false cn id",
			responseBody: map[string]interface{}{
				"ListenerStatus": "Stopped",
				"ProxyProtocolV2Config": map[string]interface{}{
					"Ppv2VpcIdEnabled": true,
					"Ppv2CnIdEnabled":  false,
				},
			},
			expected: false,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			d, _ := schema.InternalMap(ResourceListener().Schema).Data(nil, nil)
			d.SetId("lsn-test")
			assert.NoError(t, d.Set("proxy_protocol_config", []map[string]interface{}{{
				"proxy_protocol_config_cn_id_enabled": true,
			}}))
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				assert.Equal(t, "GetListenerAttribute", action)
				return testCase.responseBody, nil
			})
			err := resourceListenerRead(d, rawClient)
			patches.Reset()
			assert.NoError(t, err)
			assert.Equal(t, testCase.expected, d.Get("proxy_protocol_config.0.proxy_protocol_config_cn_id_enabled"))
		})
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:    tea.String("loadEndpoint error"),
			Data:    tea.String("loadEndpoint error"),
			Message: tea.String("loadEndpoint error"),
		}
	})
	err = resourceListenerDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			if action == "DeleteListener" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						return map[string]interface{}{"JobId": "delete-job-id"}, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			if action == "GetJobStatus" {
				return map[string]interface{}{"Status": "Succeeded"}, nil
			}
			return ReadMockResponse, nil
		})
		err := resourceListenerDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		}
	}
}

// Test Nlb Listener. >>> Resource test cases, automatically generated.
// Case 4673
