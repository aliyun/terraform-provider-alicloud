package polardb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

func TestUnitPolarDBNetworkChannelVpcEchoFilter(t *testing.T) {
	// F-01 regression: the service does not echo VpcId for every channel, so
	// the vpcId filter of networkChannelDescribe must keep a channel whose
	// echo is empty and drop one only when a non-empty echo differs.
	for _, tc := range []struct {
		name     string
		echoed   interface{}
		wantHits int
	}{
		{"missing_echo", nil, 1},
		{"empty_echo", "", 1},
		{"same_echo", "vpc-unit", 1},
		{"other_echo", "vpc-other", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{map[string]interface{}{"ChannelName": "ch-one", "VpcId": tc.echoed}}})
			})
			channels, err := networkChannelDescribe(context.Background(), client, networkChannelTypeName, "pc-source", "ch-one", "vpc-unit", "")
			if err != nil {
				t.Fatal(err)
			}
			if len(channels) != tc.wantHits {
				t.Fatalf("channels = %d, want %d", len(channels), tc.wantHits)
			}
		})
	}
	t.Run("same_named_without_echo_cannot_be_told_apart", func(t *testing.T) {
		client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{
				map[string]interface{}{"ChannelName": "ch-one"},
				map[string]interface{}{"ChannelName": "ch-one"},
			}})
		})
		if _, err := networkChannelFind(context.Background(), client, "pc-source", "ch-one", "vpc-unit"); err == nil || !strings.Contains(err.Error(), "cannot be told apart") {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

// TestUnitPolarDBNetworkChannelClusterStatusShape pins that a
// DescribeDBClusters answer the code cannot read is an error rather than
// evidence that the cluster and its channel disappeared: the absence
// settlement must never clear the state on an unreadable answer.
func TestUnitPolarDBNetworkChannelClusterStatusShape(t *testing.T) {
	for _, tc := range []struct {
		name string
		body map[string]interface{}
	}{
		{"missing_items", map[string]interface{}{}},
		{"missing_db_cluster", map[string]interface{}{"Items": map[string]interface{}{}}},
		{"object_shape", map[string]interface{}{"Items": map[string]interface{}{"DBCluster": map[string]interface{}{"DBClusterId": "pc-source"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(tc.body)
			})
			if _, _, err := networkChannelClusterStatus(context.Background(), client, "pc-source"); err == nil {
				t.Fatal("expected an error for an unreadable DescribeDBClusters answer, got nil")
			}
		})
	}
	t.Run("empty_list_means_not_listed", func(t *testing.T) {
		client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{}}})
		})
		status, found, err := networkChannelClusterStatus(context.Background(), client, "pc-source")
		if err != nil || found || status != "" {
			t.Fatalf("got status=%q found=%v err=%v, want an empty not-found answer", status, found, err)
		}
	})
}

// TestUnitPolarDBNetworkChannelNotSentWriteIsDefiniteFailure pins the
// review_50c52c95 F-04 regression: an error carrying the
// ErrRpcRequestNotSent sentinel proves the request never reached the transport,
// so the write classification must treat it as a definite failure the way a 4xx
// refusal is treated, while a transport failure or an abandoned in-flight
// context error stays an unconfirmed write.
func TestUnitPolarDBNetworkChannelNotSentWriteIsDefiniteFailure(t *testing.T) {
	wrapped := func(err error) error {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, networkChannelTypeName, "CreateNetworkChannel", errs.AlibabaCloudSdkGoERROR)
	}
	notSent := wrapped(fmt.Errorf("%w: %s was not sent: %w", connectivity.ErrRpcRequestNotSent, "CreateNetworkChannel", context.Canceled))
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"not_sent_is_definite", notSent},
		{"transport_failure_is_unknown", wrapped(errors.New("connection reset by peer"))},
		{"abandoned_context_is_unknown", wrapped(context.DeadlineExceeded)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			definite := tc.name == "not_sent_is_definite"
			if got := networkChannelRefused(tc.err); got != definite {
				t.Fatalf("refused = %v, want %v", got, definite)
			}
			if got := networkChannelUnconfirmedWrite(tc.err); got == definite {
				t.Fatalf("unconfirmed = %v, want %v", got, !definite)
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelClusterStatusDeniedRequiresRefusalStatus pins
// the review_5f0b14af F-03 regression: the cluster-status denial releases
// Create's and Delete's outer loops to re-send the write with a fresh
// ClientToken, so it must prove the write was not applied. Only a decoded
// refusal counts — a 4xx answer, or a verdict decoded without an HTTP status —
// while a 5xx answer carrying OperationDenied.DBClusterStatus leaves the
// write's outcome unknown and must not release a re-send.
func TestUnitPolarDBNetworkChannelClusterStatusDeniedRequiresRefusalStatus(t *testing.T) {
	sdkError := func(code string, status int) error {
		return tea.NewSDKError(map[string]interface{}{
			"code":       code,
			"statusCode": status,
			"message":    fmt.Sprintf("code: %d, %s request id: unit-test", status, code),
		})
	}
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"forbidden_with_code_is_denied", sdkError(networkChannelClusterStatusDeniedCode, 403), true},
		{"bad_request_with_code_is_denied", sdkError(networkChannelClusterStatusDeniedCode, 400), true},
		{"decoded_without_status_is_denied", sdkError(networkChannelClusterStatusDeniedCode, 0), true},
		{"internal_error_with_code_is_not_denied", sdkError(networkChannelClusterStatusDeniedCode, 500), false},
		{"bad_gateway_with_code_is_not_denied", sdkError(networkChannelClusterStatusDeniedCode, 502), false},
		{"forbidden_without_code_is_not_denied", sdkError("Forbidden.RAM", 403), false},
		{"plain_failure_is_not_denied", errors.New("connection reset by peer"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := networkChannelClusterStatusDenied(tc.err); got != tc.want {
				t.Fatalf("clusterStatusDenied = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelAbsenceCorroboration pins the review_d3f50489
// F-02 regression: once the cluster is Running, its channel list settles the
// question — a list that reports the channels without ours proves the
// absence, and an empty one is the service's honest report that the cluster
// holds none (the only channel's delete leaves exactly that answer). Counting
// the honest empty answer as unproven left the last channel's delete, refresh
// and import structurally unable to converge. A cluster that is not Running,
// or a list that still reports the channel, keeps the state.
func TestUnitPolarDBNetworkChannelAbsenceCorroboration(t *testing.T) {
	runningCluster := func(status string) map[string]interface{} {
		return map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{
			map[string]interface{}{"DBClusterId": "pc-source", "DBClusterStatus": status},
		}}}
	}
	goneCluster := map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{}}}
	for _, tc := range []struct {
		name     string
		cluster  map[string]interface{}
		channels []interface{}
		want     bool
	}{
		{"cluster_gone", goneCluster, []interface{}{}, true},
		{"running_and_empty_reports_absence", runningCluster("Running"), []interface{}{}, true},
		{"running_with_other_channel_confirms", runningCluster("Running"), []interface{}{map[string]interface{}{"ChannelName": "ch-other"}}, true},
		{"running_with_the_channel_keeps", runningCluster("Running"), []interface{}{map[string]interface{}{"ChannelName": "ch-one"}}, false},
		{"maintaining_keeps", runningCluster("Maintaining"), []interface{}{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				if r.Form.Get("Action") == "DescribeDBClusters" {
					_ = json.NewEncoder(w).Encode(tc.cluster)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": tc.channels})
			})
			got, err := networkChannelAbsenceCorroborated(context.Background(), client, "pc-source", "ch-one", "")
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("corroborated = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelClusterGoneRequiresRefusalStatus pins the
// review_d3f50489 F-03 regression: the cluster-gone verdict clears the state
// and completes deletes, so it must be proven to be the service's own
// decision. Only a decoded refusal counts — a 4xx answer, or a verdict
// decoded without an HTTP status — while a 5xx answer carrying
// InvalidDBClusterId.NotFound leaves the outcome unknown and must not remove
// the channel's state or complete the destroy.
func TestUnitPolarDBNetworkChannelClusterGoneRequiresRefusalStatus(t *testing.T) {
	sdkError := func(code string, status int) error {
		return tea.NewSDKError(map[string]interface{}{
			"code":       code,
			"statusCode": status,
			"message":    fmt.Sprintf("code: %d, %s request id: unit-test", status, code),
		})
	}
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"not_found_with_404_is_gone", sdkError(networkChannelClusterNotFoundCode, 404), true},
		{"bad_request_with_code_is_gone", sdkError(networkChannelClusterNotFoundCode, 400), true},
		{"decoded_without_status_is_gone", sdkError(networkChannelClusterNotFoundCode, 0), true},
		{"internal_error_with_code_is_not_gone", sdkError(networkChannelClusterNotFoundCode, 500), false},
		{"bad_gateway_with_code_is_not_gone", sdkError(networkChannelClusterNotFoundCode, 502), false},
		{"other_code_is_not_gone", sdkError("InvalidChannel.NotFound", 404), false},
		{"plain_failure_is_not_gone", errors.New("connection reset by peer"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := networkChannelClusterGone(tc.err); got != tc.want {
				t.Fatalf("clusterGone = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelBudgetExhaustionKeepsFinalRefusal pins the
// review_6f3fc769 F-01 regression: when the call budget ends between attempts,
// the retry loop reports the context error and discards the last attempt's
// answer, and a write the service kept refusing must not be misjudged as an
// unknown outcome on that replacement — the final refusal still proves the
// write was not applied. An attempt still in flight when the budget ends keeps
// the outcome unknown, because it may complete after the last refusal.
func TestUnitPolarDBNetworkChannelBudgetExhaustionKeepsFinalRefusal(t *testing.T) {
	previousBudget := networkChannelCallBudget
	networkChannelCallBudget = 250 * time.Millisecond
	t.Cleanup(func() {
		networkChannelCallBudget = previousBudget
	})
	refusal := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"Code":"LockTimeout","Message":"lock timeout","RequestId":"unit-test"}`))
	}
	t.Run("final_refusal_survives_budget_exhaustion", func(t *testing.T) {
		client := networkChannelsUnitClient(t, refusal)
		_, err := networkChannelRpcPostWithPolicy(context.Background(), client, networkChannelTypeName, "CreateNetworkChannel", map[string]interface{}{}, networkChannelWritePolicy())
		if err == nil {
			t.Fatal("expected an error from the exhausted write")
		}
		if networkChannelUnconfirmedWrite(err) {
			t.Fatalf("the budget's context error must not turn a proven refusal into an unknown write: %v", err)
		}
		if !networkChannelRefused(err) {
			t.Fatalf("the final refusal must decide the write's classification: %v", err)
		}
		if !strings.Contains(err.Error(), "the final refusal still proves it was not applied") {
			t.Fatalf("the error must carry the recovered refusal: %v", err)
		}
	})
	t.Run("in_flight_attempt_stays_unknown", func(t *testing.T) {
		client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			// The attempt outlives the budget, so the retry loop abandons it in
			// flight and no completed answer may decide the write either way.
			time.Sleep(600 * time.Millisecond)
			refusal(w, r)
		})
		_, err := networkChannelRpcPostWithPolicy(context.Background(), client, networkChannelTypeName, "CreateNetworkChannel", map[string]interface{}{}, networkChannelWritePolicy())
		if err == nil {
			t.Fatal("expected an error from the exhausted write")
		}
		if !networkChannelUnconfirmedWrite(err) {
			t.Fatalf("an attempt abandoned in flight must keep the write's outcome unknown: %v", err)
		}
	})
}
