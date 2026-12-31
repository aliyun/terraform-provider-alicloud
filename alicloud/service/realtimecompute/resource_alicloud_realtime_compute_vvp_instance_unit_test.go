package realtimecompute

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestUnitRealtimeComputeVvpInstanceForceDelete(t *testing.T) {
	prevConvert := vvpInstanceConvertDelay
	prevDelete := vvpInstanceDeleteDelay
	vvpInstanceConvertDelay = 5 * time.Millisecond
	vvpInstanceDeleteDelay = 5 * time.Millisecond
	defer func() {
		vvpInstanceConvertDelay = prevConvert
		vvpInstanceDeleteDelay = prevDelete
	}()

	for _, tc := range []struct {
		name                       string
		forceDelete                bool
		convertStatus              int
		convertCode                string
		convertSuccessFalse        bool
		convertMessage             string
		chargeTypeSeq              []string
		deleteStatus               int
		deleteCode                 string
		deleteSuccessFalse         bool
		deleteMessage              string
		deleteOmitMessage          bool
		describeStatus             int
		describeCode               string
		describeMessage            string
		describeAfterDeleteStatus  int
		describeAfterDeleteCode    string
		describeAfterDeleteMessage string
		wantError                  string
		wantErrorParts             []string
		wantConvertCalls           int32
		wantDeleteCalls            int32
	}{
		{
			name:        "guard_without_force_delete",
			forceDelete: false,
			wantError:   "cannot be destroyed",
			wantErrorParts: []string{
				"set 'force_delete' to true",
				"unsubscribe it in the console",
				"change 'payment_type' to 'PayAsYouGo' and re-apply",
				"ForceNew",
				"terraform state rm",
			},
		},
		{
			name:             "convert_rejected_instance_still_subscription",
			forceDelete:      true,
			convertStatus:    400,
			convertCode:      "OperationDenied",
			chargeTypeSeq:    []string{"PRE"},
			wantError:        "OperationDenied",
			wantConvertCalls: 1,
		},
		{
			name:                "convert_success_flag_false_instance_still_subscription",
			forceDelete:         true,
			convertStatus:       200,
			convertSuccessFalse: true,
			convertMessage:      "",
			chargeTypeSeq:       []string{"PRE"},
			wantError:           "Success=false",
			wantConvertCalls:    1,
		},
		{
			name:                "convert_success_flag_false_with_message_still_subscription",
			forceDelete:         true,
			convertStatus:       200,
			convertSuccessFalse: true,
			convertMessage:      "conversion rejected",
			chargeTypeSeq:       []string{"PRE"},
			wantError:           "conversion rejected",
			wantConvertCalls:    1,
		},
		{
			name:                "convert_success_flag_false_with_message_already_postpaid",
			forceDelete:         true,
			convertStatus:       200,
			convertSuccessFalse: true,
			convertMessage:      "conversion rejected",
			chargeTypeSeq:       []string{"POST"},
			deleteStatus:        200,
			wantConvertCalls:    1,
			wantDeleteCalls:     1,
		},
		{
			name:             "convert_error_and_instance_absent",
			forceDelete:      true,
			convertStatus:    404,
			convertCode:      "InvalidInstanceId.NotFound",
			deleteStatus:     404,
			deleteCode:       "InvalidInstanceId.NotFound",
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:             "convert_uncertain_but_already_postpaid",
			forceDelete:      true,
			convertStatus:    400,
			convertCode:      "InvalidOrder",
			chargeTypeSeq:    []string{"POST"},
			deleteStatus:     200,
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:             "convert_success_then_delete",
			forceDelete:      true,
			convertStatus:    200,
			chargeTypeSeq:    []string{"POST"},
			deleteStatus:     200,
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:             "convert_success_then_instance_gone",
			forceDelete:      true,
			convertStatus:    200,
			deleteStatus:     404,
			deleteCode:       "InvalidInstanceId.NotFound",
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:             "convert_success_then_delete_absent_903073",
			forceDelete:      true,
			convertStatus:    200,
			chargeTypeSeq:    []string{"POST"},
			deleteStatus:     400,
			deleteCode:       "903073",
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:               "convert_success_then_delete_absent_903021_error_as_200",
			forceDelete:        true,
			convertStatus:      200,
			chargeTypeSeq:      []string{"POST"},
			deleteStatus:       200,
			deleteSuccessFalse: true,
			deleteCode:         "903021",
			deleteMessage:      "订单实例[vvp-force-delete]不存在",
			wantConvertCalls:   1,
			wantDeleteCalls:    1,
		},
		{
			name:               "convert_success_then_delete_absent_903073_error_as_200",
			forceDelete:        true,
			convertStatus:      200,
			chargeTypeSeq:      []string{"POST"},
			deleteStatus:       200,
			deleteSuccessFalse: true,
			deleteCode:         "903073",
			deleteMessage:      "the instance has been deleted",
			wantConvertCalls:   1,
			wantDeleteCalls:    1,
		},
		{
			name:             "delete_903021_english_message_absent",
			forceDelete:      true,
			convertStatus:    200,
			chargeTypeSeq:    []string{"POST"},
			deleteStatus:     400,
			deleteCode:       "903021",
			deleteMessage:    "The order instance does not exist.",
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:             "delete_903021_other_instance_stays_error",
			forceDelete:      true,
			convertStatus:    200,
			chargeTypeSeq:    []string{"POST"},
			deleteStatus:     400,
			deleteCode:       "903021",
			deleteMessage:    "订单实例[other-instance]不存在",
			wantError:        "903021",
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:               "delete_903021_missing_message_error_as_200_absent",
			forceDelete:        true,
			convertStatus:      200,
			chargeTypeSeq:      []string{"POST"},
			deleteStatus:       200,
			deleteSuccessFalse: true,
			deleteCode:         "903021",
			deleteOmitMessage:  true,
			wantConvertCalls:   1,
			wantDeleteCalls:    1,
		},
		{
			name:             "delete_error_text_with_903021_digits_stays_error",
			forceDelete:      true,
			convertStatus:    200,
			chargeTypeSeq:    []string{"POST"},
			deleteStatus:     400,
			deleteCode:       "InvalidParameter",
			deleteMessage:    "invalid request 903021",
			wantError:        "InvalidParameter",
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:             "convert_error_and_describe_absent_903073",
			forceDelete:      true,
			convertStatus:    400,
			convertCode:      "InvalidOrder",
			describeStatus:   400,
			describeCode:     "903073",
			describeMessage:  "the instance has been deleted",
			deleteStatus:     200,
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:             "convert_error_and_describe_903021_english_message_absent",
			forceDelete:      true,
			convertStatus:    400,
			convertCode:      "InvalidOrder",
			describeStatus:   400,
			describeCode:     "903021",
			describeMessage:  "The order instance does not exist.",
			deleteStatus:     200,
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:             "convert_error_and_describe_903021_other_instance_stays_error",
			forceDelete:      true,
			convertStatus:    400,
			convertCode:      "InvalidOrder",
			describeStatus:   400,
			describeCode:     "903021",
			describeMessage:  "订单实例[other-instance]不存在",
			wantError:        "InvalidOrder",
			wantConvertCalls: 1,
		},
		{
			name:             "delete_903021_english_other_instance_stays_error",
			forceDelete:      true,
			convertStatus:    200,
			chargeTypeSeq:    []string{"POST"},
			deleteStatus:     400,
			deleteCode:       "903021",
			deleteMessage:    "The order instance [other-instance] does not exist.",
			wantError:        "other-instance",
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:               "delete_903021_english_other_instance_error_as_200_stays_error",
			forceDelete:        true,
			convertStatus:      200,
			chargeTypeSeq:      []string{"POST"},
			deleteStatus:       200,
			deleteSuccessFalse: true,
			deleteCode:         "903021",
			deleteMessage:      "The order instance [other-instance] does not exist.",
			wantError:          "other-instance",
			wantConvertCalls:   1,
			wantDeleteCalls:    1,
		},
		{
			name:             "delete_903073_other_instance_stays_error",
			forceDelete:      true,
			convertStatus:    200,
			chargeTypeSeq:    []string{"POST"},
			deleteStatus:     400,
			deleteCode:       "903073",
			deleteMessage:    "订单实例[other-instance]不存在",
			wantError:        "other-instance",
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:               "delete_903073_other_instance_error_as_200_stays_error",
			forceDelete:        true,
			convertStatus:      200,
			chargeTypeSeq:      []string{"POST"},
			deleteStatus:       200,
			deleteSuccessFalse: true,
			deleteCode:         "903073",
			deleteMessage:      "订单实例[other-instance]不存在",
			wantError:          "other-instance",
			wantConvertCalls:   1,
			wantDeleteCalls:    1,
		},
		{
			name:             "delete_903021_other_instance_with_notfound_text_stays_error",
			forceDelete:      true,
			convertStatus:    200,
			chargeTypeSeq:    []string{"POST"},
			deleteStatus:     400,
			deleteCode:       "903021",
			deleteMessage:    "The order instance [other-instance] NotFound.",
			wantError:        "other-instance",
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:             "delete_903073_other_instance_with_notfound_text_stays_error",
			forceDelete:      true,
			convertStatus:    200,
			chargeTypeSeq:    []string{"POST"},
			deleteStatus:     400,
			deleteCode:       "903073",
			deleteMessage:    "订单实例[other-instance]不存在 NotFound",
			wantError:        "other-instance",
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:             "delete_903021_english_same_instance_absent",
			forceDelete:      true,
			convertStatus:    200,
			chargeTypeSeq:    []string{"POST"},
			deleteStatus:     400,
			deleteCode:       "903021",
			deleteMessage:    "The order instance [vvp-force-delete] does not exist.",
			wantConvertCalls: 1,
			wantDeleteCalls:  1,
		},
		{
			name:             "convert_error_and_describe_903021_english_other_instance_stays_error",
			forceDelete:      true,
			convertStatus:    400,
			convertCode:      "InvalidOrder",
			describeStatus:   400,
			describeCode:     "903021",
			describeMessage:  "The order instance [other-instance] does not exist.",
			wantError:        "InvalidOrder",
			wantConvertCalls: 1,
		},
		{
			name:             "convert_error_and_describe_903073_other_instance_stays_error",
			forceDelete:      true,
			convertStatus:    400,
			convertCode:      "InvalidOrder",
			describeStatus:   400,
			describeCode:     "903073",
			describeMessage:  "订单实例[other-instance]不存在",
			wantError:        "InvalidOrder",
			wantConvertCalls: 1,
		},
		{
			name:             "convert_wait_refresh_903021_english_other_instance_stays_error",
			forceDelete:      true,
			convertStatus:    200,
			deleteStatus:     200,
			describeStatus:   400,
			describeCode:     "903021",
			describeMessage:  "The order instance [other-instance] does not exist.",
			wantError:        "other-instance",
			wantConvertCalls: 1,
		},
		{
			name:             "convert_wait_refresh_903073_other_instance_stays_error",
			forceDelete:      true,
			convertStatus:    200,
			deleteStatus:     200,
			describeStatus:   400,
			describeCode:     "903073",
			describeMessage:  "订单实例[other-instance]不存在",
			wantError:        "other-instance",
			wantConvertCalls: 1,
		},
		{
			name:                       "delete_wait_refresh_903021_english_other_instance_stays_error",
			forceDelete:                true,
			convertStatus:              200,
			chargeTypeSeq:              []string{"POST"},
			deleteStatus:               200,
			describeAfterDeleteStatus:  400,
			describeAfterDeleteCode:    "903021",
			describeAfterDeleteMessage: "The order instance [other-instance] does not exist.",
			wantError:                  "other-instance",
			wantConvertCalls:           1,
			wantDeleteCalls:            1,
		},
		{
			name:                       "delete_wait_refresh_903073_other_instance_stays_error",
			forceDelete:                true,
			convertStatus:              200,
			chargeTypeSeq:              []string{"POST"},
			deleteStatus:               200,
			describeAfterDeleteStatus:  400,
			describeAfterDeleteCode:    "903073",
			describeAfterDeleteMessage: "订单实例[other-instance]不存在",
			wantError:                  "other-instance",
			wantConvertCalls:           1,
			wantDeleteCalls:            1,
		},
		{
			name:                       "delete_wait_refresh_903021_english_same_instance_absent",
			forceDelete:                true,
			convertStatus:              200,
			chargeTypeSeq:              []string{"POST"},
			deleteStatus:               200,
			describeAfterDeleteStatus:  400,
			describeAfterDeleteCode:    "903021",
			describeAfterDeleteMessage: "The order instance [vvp-force-delete] does not exist.",
			wantConvertCalls:           1,
			wantDeleteCalls:            1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var converts, deletes, describes atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				action := r.Form.Get("Action")
				if id := r.Form.Get("InstanceId"); id != "vvp-force-delete" {
					t.Errorf("unexpected instance id in %s: %q", action, id)
				}
				switch action {
				case "ConvertPrepayInstance":
					converts.Add(1)
					if r.Form.Get("Region") == "" {
						t.Errorf("ConvertPrepayInstance missing Region: %v", r.Form)
					}
					if tc.convertStatus == 200 {
						if tc.convertSuccessFalse {
							_, _ = fmt.Fprintf(w, `{"Success":false,"Message":%q}`, tc.convertMessage)
							return
						}
						_, _ = w.Write([]byte(`{"Success":true,"OrderId":123456}`))
						return
					}
					w.WriteHeader(tc.convertStatus)
					_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"convert rejected"}`, tc.convertCode)
				case "DescribeInstances":
					describes.Add(1)
					if deletes.Load() > 0 && tc.describeAfterDeleteStatus != 0 {
						describeMessage := tc.describeAfterDeleteMessage
						if describeMessage == "" {
							describeMessage = "describe rejected"
						}
						w.WriteHeader(tc.describeAfterDeleteStatus)
						_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":%q}`, tc.describeAfterDeleteCode, describeMessage)
						return
					}
					if tc.describeStatus != 0 {
						describeMessage := tc.describeMessage
						if describeMessage == "" {
							describeMessage = "describe rejected"
						}
						w.WriteHeader(tc.describeStatus)
						_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":%q}`, tc.describeCode, describeMessage)
						return
					}
					if len(tc.chargeTypeSeq) == 0 {
						_, _ = w.Write([]byte(`{"Instances":[]}`))
						return
					}
					idx := int(describes.Load()) - 1
					if idx >= len(tc.chargeTypeSeq) {
						idx = len(tc.chargeTypeSeq) - 1
					}
					chargeType := tc.chargeTypeSeq[idx]
					if tc.deleteStatus == 200 && chargeType == "POST" && deletes.Load() > 0 {
						_, _ = w.Write([]byte(`{"Instances":[]}`))
						return
					}
					_, _ = fmt.Fprintf(w, `{"Instances":[{"InstanceId":"vvp-force-delete","ChargeType":%q,"Status":"RUNNING"}]}`, chargeType)
				case "DeleteInstance":
					deletes.Add(1)
					if tc.deleteStatus == 200 {
						if tc.deleteSuccessFalse {
							if tc.deleteOmitMessage {
								_, _ = fmt.Fprintf(w, `{"Success":false,"Code":%q}`, tc.deleteCode)
								return
							}
							_, _ = fmt.Fprintf(w, `{"Success":false,"Code":%q,"Message":%q}`, tc.deleteCode, tc.deleteMessage)
							return
						}
						_, _ = w.Write([]byte(`{"Success":true}`))
						return
					}
					deleteMessage := tc.deleteMessage
					if deleteMessage == "" {
						deleteMessage = "delete rejected"
					}
					w.WriteHeader(tc.deleteStatus)
					_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":%q}`, tc.deleteCode, deleteMessage)
				default:
					t.Errorf("unexpected action %q", action)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()

			client := newVvpForceDeleteTestClient(t, server.URL)
			res := ResourceRealtimeComputeVvpInstance()
			res.Timeouts.Delete = schema.DefaultTimeout(2 * time.Second)
			d := res.Data(nil)
			d.SetId("vvp-force-delete")
			if err := d.Set("payment_type", "Subscription"); err != nil {
				t.Fatal(err)
			}
			if err := d.Set("force_delete", tc.forceDelete); err != nil {
				t.Fatal(err)
			}

			err := res.Delete(d, client)
			if tc.wantError == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Errorf("expected error containing %q, got %v", tc.wantError, err)
			}
			for _, part := range tc.wantErrorParts {
				if err == nil || !strings.Contains(err.Error(), part) {
					t.Errorf("expected error containing %q, got %v", part, err)
				}
			}
			if got := converts.Load(); got != tc.wantConvertCalls {
				t.Errorf("ConvertPrepayInstance calls = %d, want %d", got, tc.wantConvertCalls)
			}
			if got := deletes.Load(); got != tc.wantDeleteCalls {
				t.Errorf("DeleteInstance calls = %d, want %d", got, tc.wantDeleteCalls)
			}
		})
	}
}

func TestUnitRealtimeComputeVvpInstanceForceDeleteWaitDelay(t *testing.T) {
	for _, tc := range []struct {
		name      string
		remaining time.Duration
		delay     time.Duration
		want      time.Duration
	}{
		{"remaining_above_delay", time.Minute, 10 * time.Second, 10 * time.Second},
		{"remaining_equals_delay", 10 * time.Second, 10 * time.Second, 0},
		{"remaining_below_delay", 5 * time.Second, 9 * time.Minute, 0},
		{"remaining_expired", -time.Second, time.Minute, 0},
	} {
		if got := vvpInstanceWaitDelay(tc.remaining, tc.delay); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestUnitRealtimeComputeVvpInstanceForceDeleteWaitWithinRemainingBudget(t *testing.T) {
	prevConvert := vvpInstanceConvertDelay
	prevDelete := vvpInstanceDeleteDelay
	vvpInstanceConvertDelay = time.Hour
	vvpInstanceDeleteDelay = time.Hour
	defer func() {
		vvpInstanceConvertDelay = prevConvert
		vvpInstanceDeleteDelay = prevDelete
	}()

	for _, tc := range []struct {
		name         string
		subscription bool
	}{
		{"delete_wait_confirms_within_remaining_budget", false},
		{"convert_wait_confirms_within_remaining_budget", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var converts, deletes, describes atomic.Int32
			var mu sync.Mutex
			chargeType := "PRE"
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "ConvertPrepayInstance":
					converts.Add(1)
					mu.Lock()
					chargeType = "POST"
					mu.Unlock()
					_, _ = w.Write([]byte(`{"Success":true}`))
				case "DescribeInstances":
					describes.Add(1)
					if deletes.Load() > 0 {
						_, _ = w.Write([]byte(`{"Instances":[]}`))
						return
					}
					mu.Lock()
					ct := chargeType
					mu.Unlock()
					_, _ = fmt.Fprintf(w, `{"Instances":[{"InstanceId":"vvp-force-delete","ChargeType":%q,"Status":"RUNNING"}]}`, ct)
				case "DeleteInstance":
					deletes.Add(1)
					_, _ = w.Write([]byte(`{"Success":true}`))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()

			client := newVvpForceDeleteTestClient(t, server.URL)
			res := ResourceRealtimeComputeVvpInstance()
			res.Timeouts.Delete = schema.DefaultTimeout(2 * time.Second)
			d := res.Data(nil)
			d.SetId("vvp-force-delete")
			paymentType := "PayAsYouGo"
			if tc.subscription {
				paymentType = "Subscription"
			}
			if err := d.Set("payment_type", paymentType); err != nil {
				t.Fatal(err)
			}
			if err := d.Set("force_delete", tc.subscription); err != nil {
				t.Fatal(err)
			}

			if err := res.Delete(d, client); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if describes.Load() == 0 {
				t.Errorf("expected at least one confirmation poll within the remaining budget")
			}
			if got := deletes.Load(); got != 1 {
				t.Errorf("DeleteInstance calls = %d, want 1", got)
			}
			if tc.subscription && converts.Load() != 1 {
				t.Errorf("ConvertPrepayInstance calls = %d, want 1", converts.Load())
			}
		})
	}
}

func newVvpForceDeleteTestClient(t *testing.T, serverURL string) *tfclient.AliyunClient {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy", "NO_PROXY", "no_proxy"} {
		t.Setenv(name, "")
	}
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatal(err)
	}
	var endpoints sync.Map
	endpoints.Store("foasconsole", strings.TrimPrefix(serverURL, "http://"))
	client, err := tfclient.NewClient(&config.Config{
		SkipRegionValidation: true, RegionId: "cn-hangzhou", Protocol: "HTTP", AccountType: "Normal",
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-access-key-secret", Credential: credential,
		Endpoints: &endpoints, SignVersion: &sync.Map{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return client
}
