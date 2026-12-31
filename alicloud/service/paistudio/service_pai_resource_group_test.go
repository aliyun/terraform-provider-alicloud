package paistudio_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/paistudio"
)

// paiStudioTestClient returns a client whose PaiStudio ROA calls hit a local
// httptest server so the create outcome handling is observable without cloud
// credentials.
func paiStudioTestClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return paiStudioTestClientWithCredential(t, handler, credential)
}

func paiStudioTestClientWithCredential(t *testing.T, handler http.HandlerFunc, credential credentials.Credential) *client.AliyunClient {
	t.Helper()
	return paiStudioTestClientWithCredentialAndRetryTimeout(t, handler, credential, 0)
}

func paiStudioTestClientWithCredentialAndRetryTimeout(t *testing.T, handler http.HandlerFunc, credential credentials.Credential, maxRetryTimeout int) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	var endpoints, signVersion sync.Map
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: &endpoints, SignVersion: &signVersion, SkipRegionValidation: true,
		MaxRetryTimeout: maxRetryTimeout,
	}
	aliyunClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("paistudio", endpoint)
	return aliyunClient
}

// failingPaiStudioCredential simulates a credential source that cannot produce
// credentials before any HTTP request is attempted.
type failingPaiStudioCredential struct{ err error }

func (c failingPaiStudioCredential) GetAccessKeyId() (*string, error)     { return nil, c.err }
func (c failingPaiStudioCredential) GetAccessKeySecret() (*string, error) { return nil, c.err }
func (c failingPaiStudioCredential) GetSecurityToken() (*string, error)   { return nil, c.err }
func (c failingPaiStudioCredential) GetBearerToken() *string              { return nil }
func (c failingPaiStudioCredential) GetType() *string                     { return nil }
func (c failingPaiStudioCredential) GetCredential() (*credentials.CredentialModel, error) {
	return nil, c.err
}

func writePaiStudioJSON(t *testing.T, w http.ResponseWriter, status int, body map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Error(err)
	}
}

func TestUnitResourceGroupRetryTimeoutUsesProviderOverride(t *testing.T) {
	var attempts atomic.Int64
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	aliyunClient := paiStudioTestClientWithCredentialAndRetryTimeout(t, func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		writePaiStudioJSON(t, w, http.StatusTooManyRequests, map[string]interface{}{"Code": "Throttling", "Message": "rate limited"})
	}, credential, 1)
	started := time.Now()
	_, err = paistudio.NewService(aliyunClient).DescribeResourceGroup(context.Background(), "rg-retry-budget")
	if err == nil {
		t.Fatal("expected the throttled read to stop at the provider retry budget")
	}
	if attempts.Load() == 0 {
		t.Fatal("the read did not reach the test server")
	}
	if elapsed := time.Since(started); elapsed > 10*time.Second {
		t.Fatalf("provider max_retry_timeout was not applied: elapsed %s with %d attempts", elapsed, attempts.Load())
	}
}

func TestUnitCreateResourceGroupMissingIDIsUncertain(t *testing.T) {
	aliyunClient := paiStudioTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writePaiStudioJSON(t, w, http.StatusOK, map[string]interface{}{"RequestId": "req-1"})
	})
	_, err := paistudio.NewService(aliyunClient).CreateResourceGroup(context.Background(), map[string]interface{}{"Name": "demo"})
	if err == nil {
		t.Fatal("expected an error when the response carries no resource group id")
	}
	message := err.Error()
	for _, want := range []string{"result is uncertain", "PAI console", "import the confirmed resource group"} {
		if !strings.Contains(message, want) {
			t.Fatalf("expected error to contain %q, got: %s", want, message)
		}
	}
}

func TestUnitCreateResourceGroupNoContentIsUncertain(t *testing.T) {
	aliyunClient := paiStudioTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	_, err := paistudio.NewService(aliyunClient).CreateResourceGroup(context.Background(), map[string]interface{}{"Name": "demo"})
	if err == nil {
		t.Fatal("expected an error for a 204 create response without an id")
	}
	if !strings.Contains(err.Error(), "result is uncertain") {
		t.Fatalf("expected an uncertain-result error, got: %s", err.Error())
	}
}

func TestUnitCreateResourceGroupRedirectIsUncertain(t *testing.T) {
	aliyunClient := paiStudioTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writePaiStudioJSON(t, w, http.StatusTemporaryRedirect, map[string]interface{}{})
	})
	_, err := paistudio.NewService(aliyunClient).CreateResourceGroup(context.Background(), map[string]interface{}{"Name": "demo"})
	if err == nil {
		t.Fatal("expected an error for an unfollowed redirect response")
	}
	message := err.Error()
	if !strings.Contains(message, "result is uncertain") || !strings.Contains(message, "import the confirmed resource group") {
		t.Fatalf("expected an uncertain-result error with check/import guidance, got: %s", message)
	}
}

func TestUnitCreateResourceGroupClientErrorNotUncertain(t *testing.T) {
	aliyunClient := paiStudioTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writePaiStudioJSON(t, w, http.StatusBadRequest, map[string]interface{}{
			"Code":    "BadRequest",
			"Message": "InvalidParameter",
		})
	})
	_, err := paistudio.NewService(aliyunClient).CreateResourceGroup(context.Background(), map[string]interface{}{"Name": "demo"})
	if err == nil {
		t.Fatal("expected an error for a 400 rejection")
	}
	if strings.Contains(err.Error(), "result is uncertain") {
		t.Fatalf("a definitive 400 rejection must not be reported as uncertain, got: %s", err.Error())
	}
}

func TestUnitCreateResourceGroupReturnsID(t *testing.T) {
	aliyunClient := paiStudioTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writePaiStudioJSON(t, w, http.StatusOK, map[string]interface{}{"ResourceGroupID": "rg-123"})
	})
	response, err := paistudio.NewService(aliyunClient).CreateResourceGroup(context.Background(), map[string]interface{}{"Name": "demo"})
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if got := response["ResourceGroupID"]; got != "rg-123" {
		t.Fatalf("expected ResourceGroupID rg-123, got %v", got)
	}
}

func TestUnitCreateResourceGroupMalformedBadRequestNotUncertain(t *testing.T) {
	aliyunClient := paiStudioTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("not-json"))
	})
	_, err := paistudio.NewService(aliyunClient).CreateResourceGroup(context.Background(), map[string]interface{}{"Name": "demo"})
	if err == nil {
		t.Fatal("expected an error for a malformed 400 rejection")
	}
	if strings.Contains(err.Error(), "result is uncertain") {
		t.Fatalf("an undecodable 400 is still a definitive rejection, got: %s", err.Error())
	}
}

func TestUnitCreateResourceGroupUndecodableSuccessIsUncertain(t *testing.T) {
	aliyunClient := paiStudioTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not-json"))
	})
	_, err := paistudio.NewService(aliyunClient).CreateResourceGroup(context.Background(), map[string]interface{}{"Name": "demo"})
	if err == nil {
		t.Fatal("expected an error for an undecodable 200 create response")
	}
	if !strings.Contains(err.Error(), "result is uncertain") || !strings.Contains(err.Error(), "import the confirmed resource group") {
		t.Fatalf("an undecodable 2xx response leaves the create result uncertain, got: %s", err.Error())
	}
}

func TestUnitCreateResourceGroupCredentialFailureNotUncertain(t *testing.T) {
	var calls int32
	aliyunClient := paiStudioTestClientWithCredential(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		writePaiStudioJSON(t, w, http.StatusOK, map[string]interface{}{"ResourceGroupID": "rg-unexpected"})
	}, failingPaiStudioCredential{err: errors.New("credential source unavailable")})
	_, err := paistudio.NewService(aliyunClient).CreateResourceGroup(context.Background(), map[string]interface{}{"Name": "demo"})
	if err == nil {
		t.Fatal("expected an error when the credential cannot be resolved")
	}
	if strings.Contains(err.Error(), "result is uncertain") {
		t.Fatalf("a preflight credential failure cannot have created the resource group, got: %s", err.Error())
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Fatalf("expected no HTTP request after a preflight credential failure, got %d", got)
	}
}

func TestUnitResourceGroupEmptyIDDoesNotCallAPI(t *testing.T) {
	var calls int32
	aliyunClient := paiStudioTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		writePaiStudioJSON(t, w, http.StatusOK, map[string]interface{}{"ResourceGroupID": "rg-unexpected"})
	})
	service := paistudio.NewService(aliyunClient)
	ctx := context.Background()
	for _, id := range []string{"", "   "} {
		if _, err := service.DescribeResourceGroup(ctx, id); err == nil {
			t.Errorf("DescribeResourceGroup(%q) should reject an empty id", id)
		}
		if _, err := service.UpdateResourceGroup(ctx, id, map[string]interface{}{"Name": "demo"}); err == nil {
			t.Errorf("UpdateResourceGroup(%q) should reject an empty id", id)
		}
		if err := service.DeleteResourceGroup(ctx, id); err == nil {
			t.Errorf("DeleteResourceGroup(%q) should reject an empty id", id)
		}
		if err := service.TagResourceGroup(ctx, id, "cn-hangzhou", map[string]string{"k": "v"}); err == nil {
			t.Errorf("TagResourceGroup(%q) should reject an empty id", id)
		}
		if err := service.UntagResourceGroup(ctx, id, "cn-hangzhou", []string{"k"}); err == nil {
			t.Errorf("UntagResourceGroup(%q) should reject an empty id", id)
		}
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Fatalf("expected no HTTP request for empty or whitespace ids, got %d", got)
	}
}

func TestUnitResourceGroupUserVpcWirePayload(t *testing.T) {
	var mu sync.Mutex
	methods := make([]string, 0, 2)
	bodies := make([]map[string]interface{}, 0, 2)
	aliyunClient := paiStudioTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decoding request body: %v", err)
		}
		mu.Lock()
		methods = append(methods, r.Method)
		bodies = append(bodies, body)
		mu.Unlock()
		writePaiStudioJSON(t, w, http.StatusOK, map[string]interface{}{"ResourceGroupID": "rg-wire"})
	})
	service := paistudio.NewService(aliyunClient)
	payload := map[string]interface{}{
		"Name": "demo",
		"UserVpc": map[string]interface{}{
			"VpcId":           "vpc-1",
			"SwitchId":        "vsw-1",
			"SecurityGroupId": "sg-1",
			"DefaultRoute":    "eth1",
			"RoleArn":         "acs:ram::1234567890:role/AliyunPAIDLCDefaultRole",
		},
	}
	if _, err := service.CreateResourceGroup(context.Background(), payload); err != nil {
		t.Fatalf("CreateResourceGroup: %v", err)
	}
	if _, err := service.UpdateResourceGroup(context.Background(), "rg-wire", payload); err != nil {
		t.Fatalf("UpdateResourceGroup: %v", err)
	}
	if len(bodies) != 2 || methods[0] != http.MethodPost || methods[1] != http.MethodPut {
		t.Fatalf("expected a POST create and a PUT update, got methods %v", methods)
	}
	for i, body := range bodies {
		userVpc, ok := body["UserVpc"].(map[string]interface{})
		if !ok {
			t.Fatalf("request %d did not carry a UserVpc object: %v", i, body)
		}
		if got := userVpc["RoleArn"]; got != "acs:ram::1234567890:role/AliyunPAIDLCDefaultRole" {
			t.Fatalf("request %d RoleArn = %v, want the configured role ARN", i, got)
		}
		if got := userVpc["DefaultRoute"]; got != "eth1" {
			t.Fatalf("request %d DefaultRoute = %v, want eth1", i, got)
		}
	}
}

func TestUnitCreateResourceGroupInflightDeadlineIsUncertain(t *testing.T) {
	release := make(chan struct{})
	var calls int32
	aliyunClient := paiStudioTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	})
	defer close(release)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := paistudio.NewService(aliyunClient).CreateResourceGroup(ctx, map[string]interface{}{"Name": "demo"})
	if err == nil {
		t.Fatal("expected a timeout error for a request that outlives the create budget")
	}
	if !strings.Contains(err.Error(), "result is uncertain") || !strings.Contains(err.Error(), "import the confirmed resource group") {
		t.Fatalf("an in-flight timeout may have created the resource group, got: %s", err.Error())
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("expected a single create attempt, got %d", got)
	}
}

func TestUnitCreateResourceGroupInflightCancelIsUncertain(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{}, 1)
	var calls int32
	aliyunClient := paiStudioTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		select {
		case started <- struct{}{}:
		default:
		}
		select {
		case <-r.Context().Done():
		case <-release:
		}
	})
	defer close(release)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		cancel()
	}()
	_, err := paistudio.NewService(aliyunClient).CreateResourceGroup(ctx, map[string]interface{}{"Name": "demo"})
	if err == nil {
		t.Fatal("expected an error for a cancelled in-flight create")
	}
	if !strings.Contains(err.Error(), "result is uncertain") {
		t.Fatalf("an in-flight cancellation may have created the resource group, got: %s", err.Error())
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("expected a single create attempt, got %d", got)
	}
}

func TestUnitCreateResourceGroupPreCanceledContextNotUncertain(t *testing.T) {
	var calls int32
	aliyunClient := paiStudioTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		writePaiStudioJSON(t, w, http.StatusOK, map[string]interface{}{"ResourceGroupID": "rg-unexpected"})
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := paistudio.NewService(aliyunClient).CreateResourceGroup(ctx, map[string]interface{}{"Name": "demo"})
	if err == nil {
		t.Fatal("expected an error for a pre-canceled context")
	}
	if strings.Contains(err.Error(), "result is uncertain") {
		t.Fatalf("a cancellation before any attempt cannot have created the resource group, got: %s", err.Error())
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Fatalf("expected no HTTP request for a pre-canceled context, got %d", got)
	}
}
