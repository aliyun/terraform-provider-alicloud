package alikafka

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	alikafkasdk "github.com/aliyun/alibaba-cloud-sdk-go/services/alikafka"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func init() {
	resource.AddTestSweepers("alicloud_alikafka_instance", &resource.Sweeper{
		Name: "alicloud_alikafka_instance",
		F:    testSweepAlikafkaInstance,
		// When implemented, these should be removed firstly
		Dependencies: []string{
			"alicloud_alikafka_consumer_group",
			"alicloud_alikafka_sasl_acl",
			"alicloud_alikafka_topic",
			"alicloud_alikafka_sasl_user",
		},
	})
}

func testSweepAlikafkaInstance(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return errs.WrapErrorf(err, "error getting AliCloud client.")
	}
	client := rawClient.(*client.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testacc",
	}

	instanceListReq := alikafkasdk.CreateGetInstanceListRequest()
	instanceListReq.RegionId = region

	raw, err := client.WithAlikafkaClient(func(alikafkaClient *alikafkasdk.Client) (interface{}, error) {
		return alikafkaClient.GetInstanceList(instanceListReq)
	})
	if err != nil {
		log.Printf("[ERROR] Failed to retrieve alikafka instance in service list: %s", err)
	}

	instanceListResp, _ := raw.(*alikafkasdk.GetInstanceListResponse)
	service := VpcService{client}
	for _, v := range instanceListResp.InstanceList.InstanceVO {

		name := v.Name
		skip := true
		for _, prefix := range prefixes {

			// ServiceStatus equals 5 means the instance is in running status.
			if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
				skip = false
				break
			}
		}
		// If a ES description is not set successfully, it should be fetched by vswitch name and deleted.
		if skip {
			if need, err := service.needSweepVpc(v.VpcId, v.VSwitchId); err == nil {
				skip = !need
			}
		}
		if skip {
			log.Printf("[INFO] Skipping alikafka instance: %s ", name)
			continue
		}
		if v.ServiceStatus != 10 {
			log.Printf("[INFO] release alikafka instance: %s ", name)

			request := alikafkasdk.CreateReleaseInstanceRequest()
			request.InstanceId = v.InstanceId
			request.ForceDeleteInstance = requests.NewBoolean(true)
			_, err := client.WithAlikafkaClient(func(alikafkaClient *alikafkasdk.Client) (interface{}, error) {
				return alikafkaClient.ReleaseInstance(request)
			})

			if err != nil {
				log.Printf("[ERROR] Failed to release alikafka instance (%s): %s", name, err)
			}
		}

		log.Printf("[INFO] Delete alikafka instance: %s ", name)
		request2 := alikafkasdk.CreateDeleteInstanceRequest()
		request2.InstanceId = v.InstanceId
		_, err = client.WithAlikafkaClient(func(alikafkaClient *alikafkasdk.Client) (interface{}, error) {
			return alikafkaClient.DeleteInstance(request2)
		})

		if err != nil {
			log.Printf("[ERROR] Failed to delete alikafka instance (%s): %s", name, err)
		}
	}

	return nil
}

func TestUnitInstanceForceDelete(t *testing.T) {
	const instanceID = "alikafka_pre-cn-force-delete"
	billingRecord := func(productCode, productType, subscriptionType string) func(w http.ResponseWriter) {
		return func(w http.ResponseWriter) {
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprintf(w, `{"Success":true,"Code":"Success","Data":{"InstanceList":[{"InstanceID":%q,"ProductCode":%q,"ProductType":%q,"SubscriptionType":%q}]}}`,
				instanceID, productCode, productType, subscriptionType)
		}
	}
	billingRecordWithStatus := func(status, productCode, productType, subscriptionType string) func(w http.ResponseWriter) {
		return func(w http.ResponseWriter) {
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprintf(w, `{"Success":true,"Code":"Success","Data":{"InstanceList":[{"InstanceID":%q,"ProductCode":%q,"ProductType":%q,"SubscriptionType":%q,"Status":%q}]}}`,
				instanceID, productCode, productType, subscriptionType, status)
		}
	}
	emptyBilling := func(w http.ResponseWriter) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"Success":true,"Code":"Success","Data":{"InstanceList":[]}}`))
	}
	for _, tc := range []struct {
		name              string
		forceDelete       bool
		accountType       string
		billingResponse   func(w http.ResponseWriter)
		billingErrorCode  string
		billingDelay      time.Duration
		refundStatus      int
		refundCode        string
		refundDelay       time.Duration
		instanceExists    bool
		released          bool
		describeDenied    bool
		wantErrorContains string
		wantRefundCalls   int32
		wantDeleteCalls   int32
		maxElapsed        time.Duration
	}{
		{
			name:              "force_delete_disabled",
			forceDelete:       false,
			instanceExists:    true,
			wantErrorContains: "force_delete",
			wantRefundCalls:   0,
		},
		{
			name:            "refund_success",
			forceDelete:     true,
			billingResponse: billingRecord("alikafka", "alikafka_pre", "Subscription"),
			refundStatus:    http.StatusOK,
			instanceExists:  true,
			wantRefundCalls: 1,
			wantDeleteCalls: 1,
		},
		{
			name:            "refunded_instance_retry",
			forceDelete:     true,
			billingResponse: billingRecordWithStatus("Expired", "alikafka", "alikafka_pre", "Subscription"),
			instanceExists:  true,
			released:        true,
			wantRefundCalls: 0,
			wantDeleteCalls: 1,
		},
		{
			name:              "refund_resource_not_exists_instance_present",
			forceDelete:       true,
			billingResponse:   billingRecord("alikafka", "alikafka_pre", "Subscription"),
			refundStatus:      http.StatusBadRequest,
			refundCode:        "ResourceNotExists",
			instanceExists:    true,
			wantErrorContains: "ResourceNotExists",
			wantRefundCalls:   1,
		},
		{
			name:            "refund_resource_not_exists_instance_absent",
			forceDelete:     true,
			billingResponse: billingRecord("alikafka", "alikafka_pre", "Subscription"),
			refundStatus:    http.StatusBadRequest,
			refundCode:      "ResourceNotExists",
			instanceExists:  false,
			wantRefundCalls: 1,
		},
		{
			name:              "refund_resource_not_exists_describe_denied",
			forceDelete:       true,
			billingResponse:   billingRecord("alikafka", "alikafka_pre", "Subscription"),
			refundStatus:      http.StatusBadRequest,
			refundCode:        "ResourceNotExists",
			instanceExists:    true,
			describeDenied:    true,
			wantErrorContains: "failed to confirm the absence",
			wantRefundCalls:   1,
		},
		{
			name:              "refund_commodity_not_supported",
			forceDelete:       true,
			billingResponse:   billingRecord("alikafka", "alikafka_pre", "Subscription"),
			refundStatus:      http.StatusBadRequest,
			refundCode:        "CommodityNotSupported",
			instanceExists:    true,
			wantErrorContains: "CommodityNotSupported",
			wantRefundCalls:   1,
		},
		{
			name:            "refund_already_refunding",
			forceDelete:     true,
			billingResponse: billingRecord("alikafka", "alikafka_pre", "Subscription"),
			refundStatus:    http.StatusBadRequest,
			refundCode:      "ExistRefundingOrderError",
			instanceExists:  false,
			wantRefundCalls: 1,
		},
		{
			name:              "billing_identity_absent_instance_present",
			forceDelete:       true,
			accountType:       "International",
			billingResponse:   emptyBilling,
			instanceExists:    true,
			wantErrorContains: "billing identity",
			wantRefundCalls:   0,
		},
		{
			name:            "billing_identity_absent_instance_absent",
			forceDelete:     true,
			accountType:     "International",
			billingResponse: emptyBilling,
			instanceExists:  false,
			wantRefundCalls: 0,
		},
		{
			name:              "billing_subscription_type_mismatch",
			forceDelete:       true,
			billingResponse:   billingRecord("alikafka", "alikafka_post", "PayAsYouGo"),
			instanceExists:    true,
			wantErrorContains: "billing identity",
			wantRefundCalls:   0,
		},
		{
			name:              "billing_error_instance_present",
			forceDelete:       true,
			billingErrorCode:  "NotAuthorized",
			instanceExists:    true,
			wantErrorContains: "billing identity",
			wantRefundCalls:   0,
		},
		{
			name:             "billing_error_instance_absent",
			forceDelete:      true,
			billingErrorCode: "NotAuthorized",
			instanceExists:   false,
			wantRefundCalls:  0,
		},
		{
			name:              "billing_error_describe_denied",
			forceDelete:       true,
			billingErrorCode:  "NotAuthorized",
			instanceExists:    true,
			describeDenied:    true,
			wantErrorContains: "failed to confirm the absence",
			wantRefundCalls:   0,
		},
		{
			name:            "refund_budget_shared",
			forceDelete:     true,
			billingResponse: billingRecord("alikafka", "alikafka_pre", "Subscription"),
			billingDelay:    1200 * time.Millisecond,
			refundStatus:    http.StatusOK,
			refundDelay:     1200 * time.Millisecond,
			instanceExists:  false,
			// The refund stage only gets the remaining budget, so the delete
			// fails because it could not unsubscribe in time. An implementation
			// that gave the refund a fresh full budget would report the
			// confirmation error instead and finish after ~2.4s.
			wantErrorContains: "failed to unsubscribe",
			wantRefundCalls:   1,
			maxElapsed:        2800 * time.Millisecond,
		},
		{
			name:              "billing_budget_exhausted",
			forceDelete:       true,
			billingResponse:   billingRecord("alikafka", "alikafka_pre", "Subscription"),
			billingDelay:      2500 * time.Millisecond,
			instanceExists:    false,
			wantErrorContains: "failed to unsubscribe",
			wantRefundCalls:   0,
			maxElapsed:        3000 * time.Millisecond,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var refunds, billingQueries, deletes atomic.Int32
			var refundSucceeded, deleted atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "QueryAvailableInstances":
					billingQueries.Add(1)
					if r.Form.Get("InstanceIDs") != instanceID {
						t.Errorf("billing query instance ID mismatch: %v", r.Form)
					}
					if tc.billingDelay > 0 {
						time.Sleep(tc.billingDelay)
					}
					if tc.billingErrorCode != "" {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"billing rejected"}`, tc.billingErrorCode)
						return
					}
					if tc.billingResponse != nil {
						tc.billingResponse(w)
					} else {
						emptyBilling(w)
					}
				case "RefundInstance":
					refunds.Add(1)
					if r.Form.Get("InstanceId") != instanceID {
						t.Errorf("refund instance ID mismatch: %v", r.Form)
					}
					if r.Form.Get("ImmediatelyRelease") != "0" || r.Form.Get("ClientToken") == "" {
						t.Errorf("refund request missing release/token parameters: %v", r.Form)
					}
					if tc.refundStatus == http.StatusOK {
						if r.Form.Get("ProductCode") != "alikafka" || r.Form.Get("ProductType") != "alikafka_pre" {
							t.Errorf("refund billing identity mismatch: %v", r.Form)
						}
					}
					if tc.refundDelay > 0 {
						time.Sleep(tc.refundDelay)
					}
					if tc.refundStatus == http.StatusOK {
						refundSucceeded.Store(true)
						_, _ = w.Write([]byte(`{"Success":true,"Code":"Success","Data":{"HostId":"cn","OrderId":123456}}`))
						return
					}
					w.WriteHeader(tc.refundStatus)
					_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"refund rejected"}`, tc.refundCode)
				case "GetInstanceList":
					if tc.describeDenied {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = w.Write([]byte(`{"Code":"Forbidden.RAM","Message":"describe denied"}`))
						return
					}
					switch {
					case deleted.Load():
						_, _ = w.Write([]byte(`{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[]}}`))
					case refundSucceeded.Load() || tc.released:
						_, _ = fmt.Fprintf(w, `{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[{"InstanceId":%q,"ServiceStatus":15}]}}`, instanceID)
					case tc.instanceExists:
						_, _ = fmt.Fprintf(w, `{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[{"InstanceId":%q,"ServiceStatus":5}]}}`, instanceID)
					default:
						_, _ = w.Write([]byte(`{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[]}}`))
					}
				case "DeleteInstance":
					deletes.Add(1)
					deleted.Store(true)
					_, _ = w.Write([]byte(`{"Success":true,"Code":200}`))
				default:
					t.Errorf("unexpected action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()

			accountType := tc.accountType
			if accountType == "" {
				accountType = "Normal"
			}
			c := newForceDeleteClient(t, server.URL, accountType, "")
			res := ResourceInstance()
			res.Timeouts.Delete = schema.DefaultTimeout(2 * time.Second)
			d := res.Data(nil)
			d.SetId(instanceID)
			if err := d.Set("paid_type", string(PrePaid)); err != nil {
				t.Fatal(err)
			}
			if err := d.Set("force_delete", tc.forceDelete); err != nil {
				t.Fatal(err)
			}
			start := time.Now()
			err := res.Delete(d, c)
			elapsed := time.Since(start)
			if tc.wantErrorContains == "" {
				if err != nil {
					t.Errorf("expected success, got error: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantErrorContains) {
				t.Errorf("expected error containing %q, got: %v", tc.wantErrorContains, err)
			}
			if tc.maxElapsed > 0 && elapsed > tc.maxElapsed {
				t.Errorf("delete took %s, exceeding the shared budget tolerance %s", elapsed, tc.maxElapsed)
			}
			if refunds.Load() != tc.wantRefundCalls {
				t.Errorf("refund calls = %d, want %d", refunds.Load(), tc.wantRefundCalls)
			}
			if deletes.Load() != tc.wantDeleteCalls {
				t.Errorf("delete calls = %d, want %d", deletes.Load(), tc.wantDeleteCalls)
			}
			if tc.forceDelete && billingQueries.Load() != 1 {
				t.Errorf("billing queries = %d, want 1", billingQueries.Load())
			}
			if !tc.forceDelete && billingQueries.Load() != 0 {
				t.Errorf("billing queries = %d, want 0 when force_delete is disabled", billingQueries.Load())
			}
		})
	}
}

func TestUnitInstanceForceDeleteEndpointFallback(t *testing.T) {
	const instanceID = "alikafka_pre-cn-force-delete"
	var refunds atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "QueryAvailableInstances":
			_, _ = fmt.Fprintf(w, `{"Success":true,"Code":"Success","Data":{"InstanceList":[{"InstanceID":%q,"ProductCode":"alikafka","ProductType":"alikafka_pre","SubscriptionType":"Subscription"}]}}`, instanceID)
		case "RefundInstance":
			n := refunds.Add(1)
			if n == 2 && r.Host != config.BssOpenAPIEndpointInternational {
				t.Errorf("did not fall back to the international endpoint: %s", r.Host)
			}
			if n > 2 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"Code":"UnexpectedRetry","Message":"fallback repeated"}`))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"NotApplicable","Message":"account not applicable"}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	// The proxy only returns the mocked response and never forwards a request,
	// so the hard-coded international endpoint is not reached over the network.
	c := newForceDeleteClient(t, server.URL, "Normal", server.URL)
	res := ResourceInstance()
	res.Timeouts.Delete = schema.DefaultTimeout(20 * time.Second)
	d := res.Data(nil)
	d.SetId(instanceID)
	if err := d.Set("paid_type", string(PrePaid)); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("force_delete", true); err != nil {
		t.Fatal(err)
	}
	err := res.Delete(d, c)
	if err == nil || !strings.Contains(err.Error(), "NotApplicable") {
		t.Errorf("expected the international endpoint NotApplicable error, got: %v", err)
	}
	if got := refunds.Load(); got != 2 {
		t.Errorf("only one endpoint fallback is allowed: refund calls = %d, want 2", got)
	}
}

func TestUnitInstanceDeleteRetryPolicy(t *testing.T) {
	policy := deleteRetryPolicy()
	for _, tc := range []struct {
		name string
		err  error
	}{
		{
			name: "service_unavailable_503",
			err:  sdkerrors.NewServerError(http.StatusServiceUnavailable, `{"Code":"ServiceUnavailable","Message":"service unavailable"}`, ""),
		},
		{
			name: "internal_error_500",
			err:  sdkerrors.NewServerError(http.StatusInternalServerError, `{"Code":"InternalError","Message":"code: 500, internal error"}`, ""),
		},
		{
			name: "message_class_502",
			err:  sdkerrors.NewServerError(http.StatusBadRequest, `{"Code":"Unknown","Message":"code: 502, bad gateway"}`, ""),
		},
		{
			name: "structured_internal_error_http_200",
			err:  sdkerrors.NewServerError(http.StatusOK, `{"Code":"InternalError","Message":"internal error"}`, ""),
		},
		{
			name: "tea_structured_internal_error_http_200",
			err:  tea.NewSDKError(map[string]interface{}{"statusCode": http.StatusOK, "code": "InternalError", "message": "internal error"}),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := helper.ClassifyRetryError(tc.err, policy.ExtraRetryable); got != helper.RetryClassCustom {
				t.Fatalf("delete retry policy classified %v as %s, want custom so transient failures keep retrying within the delete deadline", tc.err, got)
			}
			if got := helper.ClassifyRetryError(tc.err, helper.DefaultWritePolicy().ExtraRetryable); got == helper.RetryClassCustom {
				t.Fatalf("default write policy unexpectedly classified %v as custom", tc.err)
			}
		})
	}
	rejected := sdkerrors.NewServerError(http.StatusBadRequest, `{"Code":"NotAuthorized","Message":"denied"}`, "")
	if got := helper.ClassifyRetryError(rejected, policy.ExtraRetryable); got != helper.RetryClassNonRetryable {
		t.Fatalf("NotAuthorized classified as %s, want non_retryable", got)
	}
}

func TestUnitInstanceReadRetryPolicy(t *testing.T) {
	policy := instanceReadPolicy()
	for _, tc := range []struct {
		name string
		err  error
	}{
		{
			name: "service_unavailable_503",
			err:  sdkerrors.NewServerError(http.StatusServiceUnavailable, `{"Code":"ServiceUnavailable","Message":"service unavailable"}`, ""),
		},
		{
			name: "internal_error_500",
			err:  sdkerrors.NewServerError(http.StatusInternalServerError, `{"Code":"InternalError","Message":"code: 500, internal error"}`, ""),
		},
		{
			name: "message_class_502",
			err:  sdkerrors.NewServerError(http.StatusBadRequest, `{"Code":"Unknown","Message":"code: 502, bad gateway"}`, ""),
		},
		{
			name: "ons_system_flow_control",
			err:  sdkerrors.NewServerError(http.StatusBadRequest, `{"Code":"ONS_SYSTEM_FLOW_CONTROL","Message":"flow control"}`, ""),
		},
		{
			name: "flow_control",
			err:  sdkerrors.NewServerError(http.StatusBadRequest, `{"Code":"FlowControl","Message":"Request was denied due to flow control."}`, ""),
		},
		{
			name: "ons_system_error",
			err:  sdkerrors.NewServerError(http.StatusBadRequest, `{"Code":"ONS_SYSTEM_ERROR","Message":"system error"}`, ""),
		},
		{
			name: "throttling_user",
			err:  sdkerrors.NewServerError(http.StatusTooManyRequests, `{"Code":"Throttling.User","Message":"throttled"}`, ""),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := helper.ClassifyRetryError(tc.err, policy.ExtraRetryable); got != helper.RetryClassCustom {
				t.Fatalf("instance read policy classified %v as %s, want custom so transient failures keep retrying within the caller's deadline", tc.err, got)
			}
			if got := helper.ClassifyRetryError(tc.err, helper.DefaultReadPolicy().ExtraRetryable); got == helper.RetryClassCustom {
				t.Fatalf("default read policy unexpectedly classified %v as custom", tc.err)
			}
		})
	}
	rejected := sdkerrors.NewServerError(http.StatusBadRequest, `{"Code":"NotAuthorized","Message":"denied"}`, "")
	if got := helper.ClassifyRetryError(rejected, policy.ExtraRetryable); got != helper.RetryClassNonRetryable {
		t.Fatalf("NotAuthorized classified as %s, want non_retryable", got)
	}
}

func TestUnitInstanceForceDeleteBillingRetryOnSystemBusyError(t *testing.T) {
	const instanceID = "alikafka_pre-cn-force-delete"
	var billingQueries, refunds, deletes atomic.Int32
	var refunded, deleted atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "QueryAvailableInstances":
			if billingQueries.Add(1) == 1 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"Code":"SystemBusyError","Message":"billing system busy"}`))
				return
			}
			_, _ = fmt.Fprintf(w, `{"Success":true,"Code":"Success","Data":{"InstanceList":[{"InstanceID":%q,"ProductCode":"alikafka","ProductType":"alikafka_pre","SubscriptionType":"Subscription"}]}}`, instanceID)
		case "RefundInstance":
			refunds.Add(1)
			refunded.Store(true)
			_, _ = w.Write([]byte(`{"Success":true,"Code":"Success","Data":{"HostId":"cn","OrderId":123456}}`))
		case "GetInstanceList":
			switch {
			case deleted.Load():
				_, _ = w.Write([]byte(`{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[]}}`))
			case refunded.Load():
				_, _ = fmt.Fprintf(w, `{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[{"InstanceId":%q,"ServiceStatus":15}]}}`, instanceID)
			default:
				_, _ = fmt.Fprintf(w, `{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[{"InstanceId":%q,"ServiceStatus":5}]}}`, instanceID)
			}
		case "DeleteInstance":
			deletes.Add(1)
			deleted.Store(true)
			_, _ = w.Write([]byte(`{"Success":true,"Code":200}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	c := newForceDeleteClient(t, server.URL, "Normal", "")
	if _, err := deletePrePaidInstance(t, c, instanceID, 8*time.Second); err != nil {
		t.Fatalf("expected SystemBusyError to be retried and the delete to succeed, got: %v", err)
	}
	if got := billingQueries.Load(); got != 2 {
		t.Errorf("billing queries = %d, want 2 (one SystemBusyError then one success)", got)
	}
	if refunds.Load() != 1 || deletes.Load() != 1 {
		t.Errorf("refund calls = %d, delete calls = %d, want 1 and 1", refunds.Load(), deletes.Load())
	}
}

func TestUnitInstanceForceDeleteConfirmReadBoundedByDeadline(t *testing.T) {
	const instanceID = "alikafka_pre-cn-force-delete"
	var billingQueries, describes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "QueryAvailableInstances":
			billingQueries.Add(1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"NotAuthorized","Message":"billing rejected"}`))
		case "GetInstanceList":
			describes.Add(1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"ONS_SYSTEM_FLOW_CONTROL","Message":"throttled"}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	c := newForceDeleteClient(t, server.URL, "Normal", "")
	elapsed, err := deletePrePaidInstance(t, c, instanceID, 1500*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "failed to confirm the absence") {
		t.Fatalf("expected the bounded absence confirmation error, got: %v", err)
	}
	if elapsed > 3500*time.Millisecond {
		t.Errorf("delete took %s with a 1.5s budget, want the confirmation read bounded by the delete deadline", elapsed)
	}
	if got := billingQueries.Load(); got != 1 {
		t.Errorf("billing queries = %d, want 1", got)
	}
	atReturn := describes.Load()
	time.Sleep(400 * time.Millisecond)
	if got := describes.Load(); got != atReturn {
		t.Errorf("describe calls grew from %d to %d after delete returned, want the confirmation read cancelled at the deadline", atReturn, got)
	}
}

func TestUnitInstanceForceDeleteAbandonedBillingStopsAtDeadline(t *testing.T) {
	const instanceID = "alikafka_pre-cn-force-delete"
	var billingQueries atomic.Int32
	billingCancelled := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "QueryAvailableInstances":
			billingQueries.Add(1)
			select {
			case <-r.Context().Done():
				select {
				case billingCancelled <- struct{}{}:
				default:
				}
				return
			case <-time.After(4 * time.Second):
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"Code":"Throttling","Message":"please retry"}`))
			}
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	c := newForceDeleteClient(t, server.URL, "Normal", "")
	elapsed, err := deletePrePaidInstance(t, c, instanceID, 1500*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "within the delete budget") {
		t.Fatalf("expected the delete budget error, got: %v", err)
	}
	if elapsed > 3*time.Second {
		t.Errorf("delete took %s with a 1.5s budget, want the billing query bound to the delete deadline", elapsed)
	}
	select {
	case <-billingCancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("billing request was not cancelled at the delete deadline")
	}
	time.Sleep(300 * time.Millisecond)
	if got := billingQueries.Load(); got != 1 {
		t.Errorf("billing queries = %d after the delete returned, want the abandoned attempt to stop at the deadline", got)
	}
}

func TestUnitInstanceDeleteRetriesStructuredServer5xxWithinDeadline(t *testing.T) {
	const instanceID = "alikafka_pre-cn-retry-5xx"
	for _, tc := range []struct {
		name     string
		prePaid  bool
		failures int32
	}{
		{name: "release_instance", prePaid: false, failures: 2},
		{name: "refund_instance", prePaid: true, failures: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var attempts, deletes atomic.Int32
			var succeeded atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "QueryAvailableInstances":
					_, _ = fmt.Fprintf(w, `{"Success":true,"Code":"Success","Data":{"InstanceList":[{"InstanceID":%q,"ProductCode":"alikafka","ProductType":"alikafka_pre","SubscriptionType":"Subscription"}]}}`, instanceID)
				case "ReleaseInstance", "RefundInstance":
					if attempts.Add(1) <= tc.failures {
						_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"internal error"}`))
						return
					}
					succeeded.Store(true)
					_, _ = w.Write([]byte(`{"Success":true,"Code":200,"Data":{"HostId":"cn","OrderId":123456}}`))
				case "GetInstanceList":
					switch {
					case deletes.Load() > 0:
						_, _ = w.Write([]byte(`{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[]}}`))
					case succeeded.Load():
						_, _ = fmt.Fprintf(w, `{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[{"InstanceId":%q,"ServiceStatus":15}]}}`, instanceID)
					default:
						_, _ = fmt.Fprintf(w, `{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[{"InstanceId":%q,"ServiceStatus":5}]}}`, instanceID)
					}
				case "DeleteInstance":
					deletes.Add(1)
					_, _ = w.Write([]byte(`{"Success":true,"Code":200}`))
				default:
					t.Errorf("unexpected action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()

			c := newForceDeleteClient(t, server.URL, "Normal", "")
			res := ResourceInstance()
			res.Timeouts.Delete = schema.DefaultTimeout(40 * time.Second)
			d := res.Data(nil)
			d.SetId(instanceID)
			paidType := string(PostPaid)
			if tc.prePaid {
				paidType = string(PrePaid)
				if err := d.Set("force_delete", true); err != nil {
					t.Fatal(err)
				}
			}
			if err := d.Set("paid_type", paidType); err != nil {
				t.Fatal(err)
			}
			if err := res.Delete(d, c); err != nil {
				t.Fatalf("expected the structured 5xx retries to succeed within the delete deadline, got: %v", err)
			}
			if got := attempts.Load(); got != tc.failures+1 {
				t.Errorf("write attempts = %d, want %d", got, tc.failures+1)
			}
			if got := deletes.Load(); got != 1 {
				t.Errorf("delete calls = %d, want 1", got)
			}
		})
	}
}

func TestUnitInstanceDeleteClampsRetryBudgetToDeadline(t *testing.T) {
	const instanceID = "alikafka_pre-cn-clamp-budget"
	for _, tc := range []struct {
		name            string
		prePaid         bool
		timeout         time.Duration
		maxRetryTimeout int
	}{
		{name: "release_instance", prePaid: false, timeout: 1500 * time.Millisecond, maxRetryTimeout: 30},
		{name: "refund_instance", prePaid: true, timeout: 2500 * time.Millisecond, maxRetryTimeout: 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var attempts atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "QueryAvailableInstances":
					_, _ = fmt.Fprintf(w, `{"Success":true,"Code":"Success","Data":{"InstanceList":[{"InstanceID":%q,"ProductCode":"alikafka","ProductType":"alikafka_pre","SubscriptionType":"Subscription"}]}}`, instanceID)
				case "ReleaseInstance", "RefundInstance":
					attempts.Add(1)
					w.WriteHeader(http.StatusServiceUnavailable)
					_, _ = w.Write([]byte(`{"Code":"ServiceUnavailable","Message":"service unavailable"}`))
				default:
					t.Errorf("unexpected action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()

			c := newForceDeleteClientWithMaxRetryTimeout(t, server.URL, "Normal", "", tc.maxRetryTimeout)
			res := ResourceInstance()
			res.Timeouts.Delete = schema.DefaultTimeout(tc.timeout)
			d := res.Data(nil)
			d.SetId(instanceID)
			paidType := string(PostPaid)
			if tc.prePaid {
				paidType = string(PrePaid)
				if err := d.Set("force_delete", true); err != nil {
					t.Fatal(err)
				}
			}
			if err := d.Set("paid_type", paidType); err != nil {
				t.Fatal(err)
			}
			start := time.Now()
			err := res.Delete(d, c)
			elapsed := time.Since(start)
			if err == nil {
				t.Fatal("expected the delete to fail when the write stage never recovers")
			}
			if elapsed > tc.timeout+2*time.Second {
				t.Errorf("delete took %s with a %s budget and max_retry_timeout=%ds, want the configured retry timeout clamped to the delete budget", elapsed, tc.timeout, tc.maxRetryTimeout)
			}
			if attempts.Load() < 1 {
				t.Errorf("write attempts = %d, want at least 1", attempts.Load())
			}
		})
	}
}

func TestUnitInstancePrePaidDeleteConvergesWhenReleaseDeferred(t *testing.T) {
	const instanceID = "alikafka_pre-cn-deferred-release"
	var refunds, deletes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "QueryAvailableInstances":
			_, _ = fmt.Fprintf(w, `{"Success":true,"Code":"Success","Data":{"InstanceList":[{"InstanceID":%q,"ProductCode":"alikafka","ProductType":"alikafka_pre","SubscriptionType":"Subscription"}]}}`, instanceID)
		case "RefundInstance":
			refunds.Add(1)
			_, _ = w.Write([]byte(`{"Success":true,"Code":"Success","Data":{"HostId":"cn","OrderId":123456}}`))
		case "GetInstanceList":
			_, _ = fmt.Fprintf(w, `{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[{"InstanceId":%q,"ServiceStatus":5}]}}`, instanceID)
		case "DeleteInstance":
			deletes.Add(1)
			_, _ = w.Write([]byte(`{"Success":true,"Code":200}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	c := newForceDeleteClient(t, server.URL, "Normal", "")
	elapsed, err := deletePrePaidInstance(t, c, instanceID, 2*time.Second)
	if err != nil {
		t.Fatalf("expected the destroy to converge after the confirmed unsubscribe even when release is deferred, got: %v", err)
	}
	if elapsed > 4*time.Second {
		t.Errorf("delete took %s with a 2s budget, want it to converge within the delete budget", elapsed)
	}
	if refunds.Load() != 1 {
		t.Errorf("refund calls = %d, want 1", refunds.Load())
	}
	if deletes.Load() != 0 {
		t.Errorf("delete calls = %d, want 0 while the instance is not expired", deletes.Load())
	}
}

func TestUnitInstanceDeleteWaitRetriesContractReadFlowControlCodes(t *testing.T) {
	const instanceID = "alikafka_post-cn-read-flow"
	var describes, deletes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ReleaseInstance":
			_, _ = w.Write([]byte(`{"Success":true,"Code":200}`))
		case "GetInstanceList":
			switch describes.Add(1) {
			case 1:
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"Code":"FlowControl","Message":"Request was denied due to flow control."}`))
			case 2:
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"Code":"ONS_SYSTEM_ERROR","Message":"system error"}`))
			default:
				if deletes.Load() > 0 {
					_, _ = w.Write([]byte(`{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[]}}`))
					return
				}
				_, _ = fmt.Fprintf(w, `{"Success":true,"Code":200,"InstanceList":{"InstanceVO":[{"InstanceId":%q,"ServiceStatus":15}]}}`, instanceID)
			}
		case "DeleteInstance":
			deletes.Add(1)
			_, _ = w.Write([]byte(`{"Success":true,"Code":200}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	c := newForceDeleteClient(t, server.URL, "Normal", "")
	res := ResourceInstance()
	res.Timeouts.Delete = schema.DefaultTimeout(30 * time.Second)
	d := res.Data(nil)
	d.SetId(instanceID)
	if err := d.Set("paid_type", string(PostPaid)); err != nil {
		t.Fatal(err)
	}
	if err := res.Delete(d, c); err != nil {
		t.Fatalf("expected the contract transient read codes to be retried within the delete deadline, got: %v", err)
	}
	if got := describes.Load(); got < 3 {
		t.Errorf("describe calls = %d, want at least 3 (FlowControl and ONS_SYSTEM_ERROR retried)", got)
	}
	if got := deletes.Load(); got != 1 {
		t.Errorf("delete calls = %d, want 1", got)
	}
}

func deletePrePaidInstance(t *testing.T, c *client.AliyunClient, instanceID string, timeout time.Duration) (time.Duration, error) {
	t.Helper()
	res := ResourceInstance()
	res.Timeouts.Delete = schema.DefaultTimeout(timeout)
	d := res.Data(nil)
	d.SetId(instanceID)
	if err := d.Set("paid_type", string(PrePaid)); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("force_delete", true); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	err := res.Delete(d, c)
	return time.Since(start), err
}

func newForceDeleteClient(t *testing.T, serverURL, accountType, proxyURL string) *client.AliyunClient {
	return newForceDeleteClientWithMaxRetryTimeout(t, serverURL, accountType, proxyURL, 0)
}

func newForceDeleteClientWithMaxRetryTimeout(t *testing.T, serverURL, accountType, proxyURL string, maxRetryTimeout int) *client.AliyunClient {
	t.Helper()
	if proxyURL == "" {
		for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
			t.Setenv(name, "")
		}
	} else {
		t.Setenv("HTTP_PROXY", proxyURL)
		t.Setenv("http_proxy", proxyURL)
		t.Setenv("HTTPS_PROXY", "")
		t.Setenv("https_proxy", "")
		t.Setenv("NO_PROXY", "")
		t.Setenv("no_proxy", "")
	}
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatal(err)
	}
	var endpoints sync.Map
	endpoints.Store("alikafka", strings.TrimPrefix(serverURL, "http://"))
	endpoints.Store("bssopenapi", strings.TrimPrefix(serverURL, "http://"))
	c, err := client.NewClient(&config.Config{
		SkipRegionValidation: true, RegionId: "cn-hangzhou", Protocol: "HTTP", AccountType: accountType,
		MaxRetryTimeout: maxRetryTimeout,
		AccessKey:       "unit-test-access-key", SecretKey: "unit-test-access-key-secret", Credential: credential,
		Endpoints: &endpoints, SignVersion: &sync.Map{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}
