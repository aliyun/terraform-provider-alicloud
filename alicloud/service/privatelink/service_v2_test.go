package privatelink_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	privatelink "github.com/aliyun/terraform-provider-alicloud/alicloud/service/privatelink"
)

// privateLinkPaginationTestClient routes the Privatelink endpoint to a local
// server so the pagination contract is exercised without cloud credentials.
func privateLinkPaginationTestClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	conf := &tfconfig.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	}
	apiClient, err := client.NewClient(conf)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("privatelink", endpoint)
	return apiClient
}

func TestUnitPrivateLinkServiceResourcePagination(t *testing.T) {
	const targetId = "epsrv-test:lb-target:cn-hangzhou-b"

	t.Run("target_on_second_page", func(t *testing.T) {
		var calls int32
		var tokens []string
		client := privateLinkPaginationTestClient(t, func(w http.ResponseWriter, req *http.Request) {
			if req.Method != http.MethodPost {
				t.Errorf("unexpected method %s", req.Method)
			}
			if err := req.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			if action := req.Form.Get("Action"); action != "ListVpcEndpointServiceResources" {
				t.Errorf("unexpected action %q", action)
			}
			if serviceId := req.Form.Get("ServiceId"); serviceId != "epsrv-test" {
				t.Errorf("unexpected ServiceId %q", serviceId)
			}
			if pageSize := req.Form.Get("MaxResults"); pageSize != "50" {
				t.Errorf("unexpected MaxResults %q", pageSize)
			}
			tokens = append(tokens, req.Form.Get("NextToken"))
			w.Header().Set("Content-Type", "application/json")
			switch atomic.AddInt32(&calls, 1) {
			case 1:
				_, _ = w.Write([]byte(`{"RequestId":"page-1","NextToken":"token-2","Resources":[{"ResourceId":"lb-other","ZoneId":"cn-hangzhou-b","VpcId":"vpc-other"}]}`))
			case 2:
				_, _ = w.Write([]byte(`{"RequestId":"page-2","Resources":[{"ResourceId":"lb-target","ZoneId":"cn-hangzhou-b","VpcId":"vpc-target","VSwitchId":"vsw-target","Ip":"192.168.1.10","AutoAllocatedEnabled":true,"ResourceSupportIPv6":false,"RelatedEndpointCount":0,"RelatedDeprecatedEndpointCount":0}]}`))
			default:
				t.Errorf("unexpected extra request")
			}
		})

		object, err := privatelink.NewPrivateLinkServiceV2(client).DescribePrivateLinkVpcEndpointServiceResource(targetId)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := object["ResourceId"]; got != "lb-target" {
			t.Errorf("ResourceId = %v, want lb-target", got)
		}
		if got := object["VpcId"]; got != "vpc-target" {
			t.Errorf("VpcId = %v, want vpc-target", got)
		}
		if calls != 2 {
			t.Errorf("requests = %d, want 2", calls)
		}
		if len(tokens) != 2 || tokens[0] != "" || tokens[1] != "token-2" {
			t.Errorf("NextToken sequence = %#v, want [\"\" \"token-2\"]", tokens)
		}
	})

	t.Run("not_found_after_all_pages", func(t *testing.T) {
		var calls int32
		client := privateLinkPaginationTestClient(t, func(w http.ResponseWriter, req *http.Request) {
			if err := req.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch atomic.AddInt32(&calls, 1) {
			case 1:
				_, _ = w.Write([]byte(`{"RequestId":"page-1","NextToken":"token-2","Resources":[{"ResourceId":"lb-other","ZoneId":"cn-hangzhou-b"}]}`))
			case 2:
				// The last page omits Resources entirely: an empty service is
				// not an error, it ends the traversal with no match.
				_, _ = w.Write([]byte(`{"RequestId":"page-2"}`))
			default:
				t.Errorf("unexpected extra request")
			}
		})

		_, err := privatelink.NewPrivateLinkServiceV2(client).DescribePrivateLinkVpcEndpointServiceResource(targetId)
		if err == nil {
			t.Fatal("expected a NotFound error")
		}
		if !errs.NotFoundError(err) {
			t.Errorf("error = %v, want NotFound", err)
		}
		if calls != 2 {
			t.Errorf("requests = %d, want 2", calls)
		}
	})

	t.Run("repeated_token_is_an_error", func(t *testing.T) {
		var calls int32
		client := privateLinkPaginationTestClient(t, func(w http.ResponseWriter, req *http.Request) {
			if err := req.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			if page := atomic.AddInt32(&calls, 1); page > 2 {
				t.Errorf("pagination did not stop on the repeated token")
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"RequestId":"stuck","NextToken":"token-stuck","Resources":[{"ResourceId":"lb-other","ZoneId":"cn-hangzhou-b"}]}`))
		})

		_, err := privatelink.NewPrivateLinkServiceV2(client).DescribePrivateLinkVpcEndpointServiceResource(targetId)
		if err == nil {
			t.Fatal("expected an error for a repeated NextToken")
		}
		if errs.NotFoundError(err) {
			t.Errorf("a stuck cursor must not become NotFound: %v", err)
		}
		if !strings.Contains(err.Error(), "repeated NextToken") {
			t.Errorf("error = %v, want it to mention the repeated NextToken", err)
		}
		if calls != 2 {
			t.Errorf("requests = %d, want 2", calls)
		}
	})
}
