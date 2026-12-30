package threatdetection

import (
	"context"
	"crypto/tls"
	stderrors "errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

func TestUnitThreatDetectionProductCreateOutcomeUnknown(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "request not sent", err: fmt.Errorf("calling CreateProduct: %w: %w", client.ErrRpcRequestNotSent, context.DeadlineExceeded), want: false},
		{name: "rejected response", err: fmt.Errorf("calling CreateProduct: %w: status 403", client.ErrRpcRejectedResponse), want: false},
		{name: "throttled sdk error", err: &tea.SDKError{StatusCode: tea.Int(429), Code: tea.String("Throttling")}, want: false},
		{name: "validation sdk error", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidParameter")}, want: false},
		{name: "decodable request timeout", err: &tea.SDKError{StatusCode: tea.Int(http.StatusRequestTimeout), Code: tea.String("RequestTimeout")}, want: true},
		{name: "throttling rejection on 200", err: &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("Throttling"), Message: tea.String("Request was denied due to request throttling")}, want: false},
		{name: "validation rejection on 200", err: &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("InvalidParameter"), Message: tea.String("bad product name")}, want: false},
		{name: "internal error on 200", err: &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("InternalError"), Message: tea.String("internal failure")}, want: true},
		{name: "server sdk error", err: &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError")}, want: true},
		{name: "connection refused during dial", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}}, want: false},
		{name: "dns resolution failure", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: &net.DNSError{Err: "no such host", Name: "example.invalid"}}, want: false},
		{name: "tls handshake failure", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: tls.RecordHeaderError{Msg: "first record does not look like a TLS handshake"}}, want: false},
		{name: "tls response record version error", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: tls.RecordHeaderError{Msg: "tls: record header version mismatch"}}, want: true},
		{name: "tls response oversized record", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: tls.RecordHeaderError{Msg: "tls: oversized record received"}}, want: true},
		{name: "tls handshake timeout", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: stderrors.New("net/http: TLS handshake timeout")}, want: false},
		{name: "unreadable response", err: fmt.Errorf("calling CreateProduct: %w", client.ErrUnreadableResponse), want: true},
		{name: "deadline exceeded", err: fmt.Errorf("calling CreateProduct: %w", context.DeadlineExceeded), want: true},
		{name: "canceled", err: context.Canceled, want: true},
		{name: "unexpected eof", err: fmt.Errorf("calling CreateProduct: %w", io.ErrUnexpectedEOF), want: true},
		{name: "url error", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: stderrors.New("connection refused")}, want: true},
		{name: "complex error with rejected cause", err: &errs.ComplexError{Cause: client.ErrRpcRejectedResponse}, want: false},
		{name: "complex error with unknown cause", err: &errs.ComplexError{Cause: client.ErrUnreadableResponse}, want: true},
		{name: "plain error", err: stderrors.New("unexpected local failure"), want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := threatDetectionProductCreateOutcomeUnknown(tc.err); got != tc.want {
				t.Fatalf("CreateOutcomeUnknown(%v) = %t, want %t", tc.err, got, tc.want)
			}
		})
	}
}

func TestUnitThreatDetectionProductRequestKnownNotApplied(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{name: "not sent", err: client.ErrRpcRequestNotSent, want: true},
		{name: "wrapped not sent", err: fmt.Errorf("calling: %w", client.ErrRpcRequestNotSent), want: true},
		{name: "rejected", err: fmt.Errorf("calling: %w: status 302", client.ErrRpcRejectedResponse), want: true},
		{name: "throttled", err: &tea.SDKError{StatusCode: tea.Int(429)}, want: true},
		{name: "bad request", err: &tea.SDKError{StatusCode: tea.Int(400)}, want: true},
		{name: "decodable request timeout", err: &tea.SDKError{StatusCode: tea.Int(http.StatusRequestTimeout), Code: tea.String("RequestTimeout")}, want: false},
		{name: "throttled business code on 200", err: &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("Throttling"), Message: tea.String("throttled")}, want: true},
		{name: "non-throttling business code on 200", err: &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("InvalidParameter"), Message: tea.String("bad name")}, want: true},
		{name: "tls response record version error", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: tls.RecordHeaderError{Msg: "tls: record header version mismatch"}}, want: false},
		{name: "tls response oversized record", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: tls.RecordHeaderError{Msg: "tls: oversized record received"}}, want: false},
		{name: "internal business code on 200", err: &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("InternalError"), Message: tea.String("boom")}, want: false},
		{name: "success code on 200", err: &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("Success")}, want: false},
		{name: "server error", err: &tea.SDKError{StatusCode: tea.Int(503)}, want: false},
		{name: "dial connection refused", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}}, want: true},
		{name: "tls handshake timeout", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: stderrors.New("net/http: TLS handshake timeout")}, want: true},
		{name: "deadline", err: context.DeadlineExceeded, want: false},
		{name: "unreadable", err: client.ErrUnreadableResponse, want: false},
		{name: "plain", err: stderrors.New("generic"), want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := threatDetectionProductRequestKnownNotApplied(tc.err); got != tc.want {
				t.Fatalf("RequestKnownNotApplied(%v) = %t, want %t", tc.err, got, tc.want)
			}
		})
	}
}

func TestUnitThreatDetectionProductNextToken(t *testing.T) {
	for _, tc := range []struct {
		name        string
		response    map[string]interface{}
		wantToken   string
		wantHasNext bool
		wantErr     bool
	}{
		{name: "missing", response: map[string]interface{}{}, wantHasNext: false},
		{name: "null", response: map[string]interface{}{"NextToken": nil}, wantHasNext: false},
		{name: "empty string", response: map[string]interface{}{"NextToken": ""}, wantHasNext: false},
		{name: "string token", response: map[string]interface{}{"NextToken": "page-2"}, wantToken: "page-2", wantHasNext: true},
		{name: "number token", response: map[string]interface{}{"NextToken": float64(2)}, wantErr: true},
		{name: "boolean token", response: map[string]interface{}{"NextToken": true}, wantErr: true},
		{name: "list token", response: map[string]interface{}{"NextToken": []interface{}{"page-2"}}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token, hasNext, err := threatDetectionProductNextToken(tc.response)
			if (err != nil) != tc.wantErr {
				t.Fatalf("NextToken(%v) error = %v, want error %t", tc.response, err, tc.wantErr)
			}
			if token != tc.wantToken || hasNext != tc.wantHasNext {
				t.Fatalf("NextToken(%v) = (%q, %t), want (%q, %t)", tc.response, token, hasNext, tc.wantToken, tc.wantHasNext)
			}
		})
	}
}

func TestUnitThreatDetectionProductFindByIdRequestUsesCommaSimpleStyle(t *testing.T) {
	request := threatDetectionProductFindByIdRequest("product-1", "cn-hangzhou", "zh")
	value, ok := request["ProductIds"]
	if !ok {
		t.Fatal("find-by-id request has no ProductIds member")
	}
	if _, isSlice := value.([]string); isSlice {
		t.Fatalf("ProductIds = %#v, want a comma-separated simple-style string", value)
	}
	if text, ok := value.(string); !ok || text != "product-1" {
		t.Fatalf("ProductIds = %#v, want the single product ID string", value)
	}
	if request["RegionId"] != "cn-hangzhou" || request["Lang"] != "zh" {
		t.Fatalf("request = %#v, want RegionId and Lang", request)
	}
}

func TestUnitThreatDetectionProductRegionMapping(t *testing.T) {
	for _, tc := range []struct {
		providerRegion string
		wantRegion     string
		wantEndpoint   string
	}{
		{providerRegion: "cn-hangzhou", wantRegion: "cn-hangzhou", wantEndpoint: "cloud-siem.cn-shanghai.aliyuncs.com"},
		{providerRegion: "cn-shanghai", wantRegion: "cn-hangzhou", wantEndpoint: "cloud-siem.cn-shanghai.aliyuncs.com"},
		{providerRegion: "cn-hongkong", wantRegion: "cn-hangzhou", wantEndpoint: "cloud-siem.cn-shanghai.aliyuncs.com"},
		{providerRegion: "ap-southeast-1", wantRegion: "ap-southeast-1", wantEndpoint: "cloud-siem.ap-southeast-1.aliyuncs.com"},
		{providerRegion: "eu-west-1", wantRegion: "ap-southeast-1", wantEndpoint: "cloud-siem.ap-southeast-1.aliyuncs.com"},
	} {
		t.Run(tc.providerRegion, func(t *testing.T) {
			c := &client.AliyunClient{RegionId: tc.providerRegion}
			if got := threatDetectionProductRegionId(c); got != tc.wantRegion {
				t.Fatalf("RegionId = %q, want %q", got, tc.wantRegion)
			}
			if got := threatDetectionProductEndpoint(c); got != tc.wantEndpoint {
				t.Fatalf("endpoint = %q, want %q", got, tc.wantEndpoint)
			}
		})
	}
}

func TestUnitThreatDetectionProductAppendUniqueDedupesProductId(t *testing.T) {
	seen := map[string]struct{}{}
	page1 := []map[string]interface{}{{"ProductId": "p-1"}, {"ProductId": "p-2"}}
	page2 := []map[string]interface{}{{"ProductId": "p-1"}, {"ProductId": "p-3"}, {"ProductId": " p-2 "}}
	all := threatDetectionProductAppendUnique(nil, page1, seen)
	all = threatDetectionProductAppendUnique(all, page2, seen)
	if len(all) != 3 {
		t.Fatalf("AppendUnique = %d entries (%v), want 3", len(all), all)
	}
	got := []string{}
	for _, object := range all {
		got = append(got, threatDetectionProductString(object, "ProductId"))
	}
	want := []string{"p-1", "p-2", "p-3"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("AppendUnique ids = %v, want %v", got, want)
		}
	}
}

func TestUnitThreatDetectionProductUpdateConverged(t *testing.T) {
	for _, tc := range []struct {
		name         string
		object       map[string]interface{}
		wantName     string
		wantVendor   string
		priorName    string
		priorVendor  string
		priorTime    int64
		priorKnown   bool
		wantConverge bool
	}{
		{name: "stale name", object: map[string]interface{}{"ProductName": "old-name", "UpdateTime": float64(2000)}, wantName: "new-name", priorName: "old-name", priorTime: 1000, priorKnown: true, wantConverge: false},
		{name: "updated name", object: map[string]interface{}{"ProductName": "new-name", "UpdateTime": float64(2000)}, wantName: "new-name", priorName: "old-name", priorTime: 1000, priorKnown: true, wantConverge: true},
		{name: "name and vendor changed omitted vendor old time", object: map[string]interface{}{"ProductName": "new-name", "UpdateTime": float64(1000)}, wantName: "new-name", wantVendor: "new-vendor", priorName: "old-name", priorVendor: "old-vendor", priorTime: 1000, priorKnown: true, wantConverge: false},
		{name: "name and vendor changed omitted vendor advanced time", object: map[string]interface{}{"ProductName": "new-name", "UpdateTime": float64(2000)}, wantName: "new-name", wantVendor: "new-vendor", priorName: "old-name", priorVendor: "old-vendor", priorTime: 1000, priorKnown: true, wantConverge: true},
		{name: "name and vendor changed target vendor visible", object: map[string]interface{}{"ProductName": "new-name", "VendorName": "new-vendor", "UpdateTime": float64(1000)}, wantName: "new-name", wantVendor: "new-vendor", priorName: "old-name", priorVendor: "old-vendor", priorTime: 1000, priorKnown: true, wantConverge: true},
		{name: "same name unchanged update_time", object: map[string]interface{}{"ProductName": "same-name", "UpdateTime": float64(1000)}, wantName: "same-name", priorName: "same-name", priorTime: 1000, priorKnown: true, wantConverge: false},
		{name: "same name advanced update_time", object: map[string]interface{}{"ProductName": "same-name", "UpdateTime": float64(2000)}, wantName: "same-name", priorName: "same-name", priorTime: 1000, priorKnown: true, wantConverge: true},
		{name: "prior known missing update_time", object: map[string]interface{}{"ProductName": "same-name"}, wantName: "same-name", priorName: "same-name", priorTime: 1000, priorKnown: true, wantConverge: false},
		{name: "prior known unparsable update_time", object: map[string]interface{}{"ProductName": "same-name", "UpdateTime": "not-a-time"}, wantName: "same-name", priorName: "same-name", priorTime: 1000, priorKnown: true, wantConverge: false},
		{name: "prior known regressed update_time", object: map[string]interface{}{"ProductName": "same-name", "UpdateTime": float64(500)}, wantName: "same-name", priorName: "same-name", priorTime: 1000, priorKnown: true, wantConverge: false},
		{name: "prior unknown old object with update_time", object: map[string]interface{}{"ProductName": "same-name", "UpdateTime": float64(1000)}, wantName: "same-name", priorName: "same-name", priorKnown: false, wantConverge: false},
		{name: "prior unknown missing update_time", object: map[string]interface{}{"ProductName": "same-name"}, wantName: "same-name", priorName: "same-name", priorKnown: false, wantConverge: false},
		{name: "prior unknown changed target name", object: map[string]interface{}{"ProductName": "new-name", "UpdateTime": float64(1000)}, wantName: "new-name", priorName: "old-name", priorKnown: false, wantConverge: true},
		{name: "vendor mismatch", object: map[string]interface{}{"ProductName": "same-name", "VendorName": "other"}, wantName: "same-name", wantVendor: "new-vendor", priorName: "same-name", wantConverge: false},
		{name: "prior unknown vendor omitted with old update_time", object: map[string]interface{}{"ProductName": "same-name", "UpdateTime": float64(1000)}, wantName: "same-name", wantVendor: "new-vendor", priorName: "same-name", priorKnown: false, wantConverge: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := threatDetectionProductUpdateConverged(tc.object, tc.wantName, tc.wantVendor, tc.priorName, tc.priorVendor, tc.priorTime, tc.priorKnown); got != tc.wantConverge {
				t.Fatalf("UpdateConverged = %t, want %t", got, tc.wantConverge)
			}
		})
	}
}

func newThreatDetectionProductWireClient(t *testing.T) *client.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	wireClient, err := client.NewClient(&clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: new(sync.Map), SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return wireClient
}

func TestUnitThreatDetectionProductPaginationFindById(t *testing.T) {
	var mu sync.Mutex
	requests := []map[string]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		mu.Lock()
		requests = append(requests, map[string]string{
			"Action":    r.Form.Get("Action"),
			"NextToken": r.Form.Get("NextToken"),
		})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		token := r.Form.Get("NextToken")
		if token == "" {
			_, _ = w.Write([]byte(`{"Products":[{"ProductId":"other","ProductType":"custom","ProductName":"other"}],"NextToken":"page-2"}`))
			return
		}
		_, _ = w.Write([]byte(`{"Products":[{"ProductId":"p-target","ProductType":"custom","ProductName":"target"}]}`))
	}))
	t.Cleanup(server.Close)
	previous := threatDetectionProductEndpoint
	threatDetectionProductEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { threatDetectionProductEndpoint = previous })

	objects, err := threatDetectionProductListAll(context.Background(), newThreatDetectionProductWireClient(t), threatDetectionProductsDataSourceTypeName, map[string]interface{}{"RegionId": "cn-hangzhou", "Lang": "zh"})
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if len(objects) != 2 {
		t.Fatalf("ListAll returned %d entries, want 2", len(objects))
	}
	object, err := threatDetectionProductFindById(context.Background(), newThreatDetectionProductWireClient(t), threatDetectionProductsDataSourceTypeName, "p-target", "cn-hangzhou", "zh")
	if err != nil || object == nil {
		t.Fatalf("FindById(p-target) = (%v, %v), want hit", object, err)
	}
	if threatDetectionProductString(object, "ProductId") != "p-target" {
		t.Fatalf("FindById returned %v, want p-target", object)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(requests) < 2 {
		t.Fatalf("expected at least 2 ListProducts calls, got %v", requests)
	}
	var secondNext string
	for _, req := range requests {
		if req["Action"] == "ListProducts" && req["NextToken"] != "" {
			secondNext = req["NextToken"]
		}
	}
	if secondNext != "page-2" {
		t.Fatalf("pagination did not send NextToken=page-2: %v", requests)
	}
}

func TestUnitThreatDetectionProductPaginationExhaustedAndErrors(t *testing.T) {
	for _, tc := range []struct {
		name       string
		pages      []string
		wantObject bool
		wantErr    bool
	}{
		{
			name: "exhausted without target",
			pages: []string{
				`{"Products":[{"ProductId":"other-1","ProductType":"custom"}],"NextToken":"next"}`,
				`{"Products":[{"ProductId":"other-2","ProductType":"custom"}]}`,
			},
			wantObject: false,
		},
		{
			name:    "repeated token",
			pages:   []string{`{"Products":[],"NextToken":"same"}`, `{"Products":[],"NextToken":"same"}`},
			wantErr: true,
		},
		{
			name:    "non-string token",
			pages:   []string{`{"Products":[],"NextToken":123}`},
			wantErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				idx := calls
				calls++
				if idx >= len(tc.pages) {
					idx = len(tc.pages) - 1
				}
				_, _ = w.Write([]byte(tc.pages[idx]))
			}))
			t.Cleanup(server.Close)
			previous := threatDetectionProductEndpoint
			threatDetectionProductEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
			t.Cleanup(func() { threatDetectionProductEndpoint = previous })
			objects, err := threatDetectionProductListAll(context.Background(), newThreatDetectionProductWireClient(t), threatDetectionProductsDataSourceTypeName, map[string]interface{}{"RegionId": "cn-hangzhou", "Lang": "zh"})
			if (err != nil) != tc.wantErr {
				t.Fatalf("ListAll error = %v, wantErr=%t (objects=%v)", err, tc.wantErr, objects)
			}
			if tc.wantErr {
				return
			}
			object, findErr := threatDetectionProductFindById(context.Background(), newThreatDetectionProductWireClient(t), threatDetectionProductsDataSourceTypeName, "p-missing", "cn-hangzhou", "zh")
			if findErr != nil || object != nil {
				t.Fatalf("FindById(missing) = (%v, %v), want nil, nil", object, findErr)
			}
			if len(objects) != 2 {
				t.Fatalf("exhausted listing returned %d entries, want 2 distinct products", len(objects))
			}
		})
	}
}
