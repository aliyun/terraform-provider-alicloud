package rds

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	cty "github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
)

// newTestServerError builds a synthetic SDK ServerError with the given HTTP status
// and Alibaba Cloud error code, mirroring how the real SDK deserializes an error
// response (the error code is parsed out of the JSON body's "Code" field). It
// keeps message text free of any code substring so IsExpectedErrors' message
// matching cannot produce false positives in the assertions below.
func newTestServerError(t *testing.T, httpStatus int, code, message string) *errors.ServerError {
	t.Helper()
	body := fmt.Sprintf(`{"Code":%q,"Message":%q}`, code, message)
	err := errors.NewServerError(httpStatus, body, "")
	se, ok := err.(*errors.ServerError)
	if !ok {
		t.Fatalf("NewServerError did not return *ServerError: %T", err)
	}
	return se
}

func writeRdsError(t *testing.T, w http.ResponseWriter, status int, code string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]string{"Code": code, "Message": "request could not be completed"}); err != nil {
		t.Error(err)
	}
}

func writeRdsParent(w http.ResponseWriter, status string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []map[string]interface{}{{"DBInstanceStatus": status, "DBInstanceId": "rm-test"}}}})
}

// Business NotFound responses can use HTTP 400 and messages that do not contain
// "NotFound" or "instance is not found". Keep the wire response independent of
// the generic HTTP 404 and message-based fallbacks.
func writeRdsHTTP400Error(t *testing.T, w http.ResponseWriter, code, message string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	if err := json.NewEncoder(w).Encode(map[string]string{"Code": code, "Message": message}); err != nil {
		t.Error(err)
	}
}

func TestRdsDatabaseReadHTTP400NotFound(t *testing.T) {
	for _, tc := range []struct {
		code, message string
		gone          bool
	}{
		{"InvalidDBInstanceId.NotFound", "DBInstanceIdentifier does not refer to an existing DB instance.", true},
		{"InvalidDBName.NotFound", "The specified database does not exist.", true},
		{"InvalidAccessKeyId.NotFound", "The specified access key does not exist.", false},
		{"Unknown", "DBInstanceIdentifier does not refer to an existing DB instance.", false},
	} {
		t.Run(tc.code, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				if r.Form.Get("Action") != "DescribeDatabases" || r.Form.Get("DBInstanceId") != "rm-test" || r.Form.Get("DBName") != "testdb" {
					t.Errorf("unexpected query: %v", r.Form)
				}
				writeRdsHTTP400Error(t, w, tc.code, tc.message)
			})
			id := "rm-test:testdb"
			d := rdsTestData(t, "alicloud_db_database", id)
			err := resourceAliCloudRdsDatabaseRead(d, client)
			if tc.gone {
				if err != nil || d.Id() != "" {
					t.Fatalf("business absence must clear existing state: id=%q err=%v", d.Id(), err)
				}
			} else if err == nil || d.Id() != id {
				t.Fatalf("query failure must preserve state: id=%q err=%v", d.Id(), err)
			}
			if calls != 1 {
				t.Fatalf("unexpected retry or parent lookup: calls=%d", calls)
			}
		})
	}
}

func TestRdsDatabaseDeleteHTTP400NotFound(t *testing.T) {
	for _, stage := range []string{"before_delete", "after_deleting", "delete_request", "completion_query"} {
		t.Run(stage, func(t *testing.T) {
			var parents, deletes, databases int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					n := atomic.AddInt32(&parents, 1)
					if n > 2 {
						// Bound the test even if a regression starts polling an absent parent.
						writeRdsError(t, w, 403, "Forbidden.RAM")
					} else if stage == "after_deleting" && n == 1 {
						writeRdsParent(w, "Deleting")
					} else if stage == "before_delete" || stage == "after_deleting" {
						writeRdsHTTP400Error(t, w, "InvalidDBInstanceName.NotFound", "The specified DB instance name does not exist.")
					} else {
						writeRdsParent(w, "Running")
					}
				case "DeleteDatabase":
					atomic.AddInt32(&deletes, 1)
					if stage == "delete_request" {
						writeRdsHTTP400Error(t, w, "InvalidDBInstanceId.NotFound", "DBInstanceIdentifier does not refer to an existing DB instance.")
					} else {
						w.Header().Set("Content-Type", "application/json")
						_, _ = w.Write([]byte(`{}`))
					}
				case "DescribeDatabases":
					atomic.AddInt32(&databases, 1)
					writeRdsHTTP400Error(t, w, "InvalidDBInstanceId.NotFound", "DBInstanceIdentifier does not refer to an existing DB instance.")
				default:
					t.Errorf("unexpected action: %s", r.Form.Get("Action"))
				}
			})
			res := resourceAliCloudRdsDatabase()
			res.Timeouts.Delete = schema.DefaultTimeout(3 * time.Second)
			d := res.Data(nil)
			d.SetId("rm-test:testdb")
			if err := res.Delete(d, client); err != nil {
				t.Fatalf("confirmed absence must complete deletion: %v", err)
			}
			wantParents, wantDeletes, wantDatabases := int32(1), int32(0), int32(0)
			if stage == "after_deleting" {
				wantParents = 2
			}
			if stage == "delete_request" || stage == "completion_query" {
				wantDeletes = 1
			}
			if stage == "completion_query" {
				wantDatabases = 1
			}
			if parents != wantParents || deletes != wantDeletes || databases != wantDatabases {
				t.Fatalf("unexpected calls: parents=%d deletes=%d databases=%d; want %d/%d/%d", parents, deletes, databases, wantParents, wantDeletes, wantDatabases)
			}
		})
	}
}

func TestRdsWaitInstanceHTTP400NotFound(t *testing.T) {
	for _, target := range []Status{Running, Deleted} {
		t.Run(string(target), func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				writeRdsHTTP400Error(t, w, "InvalidDBInstanceName.NotFound", "The specified DB instance name does not exist.")
			})
			s := RdsService{client}
			err := s.WaitForDBInstance("rm-test", target, 0)
			if target == Deleted {
				if err != nil {
					t.Fatalf("absence must satisfy Deleted: %v", err)
				}
			} else if !NotFoundError(err) || strings.Contains(strings.ToLower(err.Error()), "timeout") {
				t.Fatalf("absence must fail Running with NotFound rather than timeout: %v", err)
			}
			if calls != 1 {
				t.Fatalf("must not keep polling an absent parent: calls=%d", calls)
			}
		})
	}
}

func rdsTestData(t *testing.T, kind, id string) *schema.ResourceData {
	t.Helper()
	res := Provider().ResourcesMap[kind]
	d, err := schema.InternalMap(res.Schema).Data(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	d.SetId(id)
	return d
}

func TestRdsParentErrorsDoNotConfirmChildAbsence(t *testing.T) {
	for _, code := range []string{"OperationDenied.DBInstanceStatus", "OperationDenied.ReadDBInstanceStatus", "InvalidAccessKeyId.NotFound", "Unknown"} {
		t.Run(code, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				writeRdsError(t, w, 403, code)
			})
			service := RdsService{client}
			_, err := service.DescribeDBInstance("rm-test")
			if err == nil || NotFoundError(err) || !rdsErrorHasCode(err, code) {
				t.Fatalf("parent error must not confirm child absence: %v", err)
			}
			if calls != 1 {
				t.Fatalf("unexpected retry or mutation: calls=%d", calls)
			}
		})
	}
}

func TestRdsChildReadParentConfirmation(t *testing.T) {
	for _, kind := range []string{"alicloud_db_database", "alicloud_db_account_privilege", "alicloud_rds_account", "alicloud_db_account"} {
		for _, parent := range []string{"Running", "gone", "empty", "auth404", "OperationDenied.DBInstanceStatus", "InvalidAccessKeyId.NotFound", "Unknown"} {
			for _, stateCode := range []string{"OperationDenied.DBInstanceStatus", "OperationDenied.ReadDBInstanceStatus"} {
				t.Run(kind+"/"+parent+"/"+stateCode, func(t *testing.T) {
					var parentCalls, childCalls int32
					client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
						if r.Form.Get("Action") == "DescribeDBInstanceAttribute" {
							atomic.AddInt32(&parentCalls, 1)
							switch parent {
							case "Running":
								writeRdsParent(w, "Running")
							case "gone":
								writeRdsError(t, w, 404, "InvalidDBInstanceId.NotFound")
							case "empty":
								w.Header().Set("Content-Type", "application/json")
								_, _ = w.Write([]byte(`{"Items":{"DBInstanceAttribute":[]}}`))
							case "auth404":
								writeRdsError(t, w, 404, "InvalidAccessKeyId.NotFound")
							default:
								writeRdsError(t, w, 403, parent)
							}
						} else {
							atomic.AddInt32(&childCalls, 1)
							writeRdsError(t, w, 403, stateCode)
						}
					})
					id := "rm-test:test-account"
					if kind == "alicloud_db_account_privilege" {
						id += ":ReadOnly"
					}
					d := rdsTestData(t, kind, id)
					res := Provider().ResourcesMap[kind]
					err := res.Read(d, client)
					if parent == "gone" || parent == "empty" {
						if err != nil || d.Id() != "" {
							t.Fatalf("confirmed absence: err=%v id=%q", err, d.Id())
						}
					} else if err == nil || d.Id() != id {
						t.Fatalf("uncertain parent: err=%v id=%q", err, d.Id())
					}
					if parentCalls != 1 || childCalls != 1 {
						t.Fatalf("expected one child query and one parent check, got %d/%d", childCalls, parentCalls)
					}
				})
			}
		}
	}
}

func TestRdsDeletionWaitersConfirmParent(t *testing.T) {
	for _, waiter := range []string{"database", "revoke", "privilege"} {
		for _, parent := range []string{"Running", "gone", "auth404", "unknown404", "InvalidAccessKeyId.NotFound", "OperationDenied.DBInstanceStatus"} {
			t.Run(waiter+"/"+parent, func(t *testing.T) {
				var parentCalls int32
				client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Form.Get("Action") == "DescribeDBInstanceAttribute" {
						atomic.AddInt32(&parentCalls, 1)
						if parent == "Running" {
							writeRdsParent(w, parent)
						} else if parent == "gone" {
							writeRdsError(t, w, 404, "InvalidDBInstanceId.NotFound")
						} else if parent == "auth404" {
							writeRdsError(t, w, 404, "InvalidAccessKeyId.NotFound")
						} else if parent == "unknown404" {
							writeRdsError(t, w, 404, "Unknown")
						} else {
							writeRdsError(t, w, 403, parent)
						}
					} else {
						writeGone403(t, w)
					}
				})
				service := RdsService{client}
				var err error
				switch waiter {
				case "database":
					err = service.WaitForDBDatabase("rm-test:testdb", Deleted, 1)
				case "revoke":
					err = service.WaitForAccountPrivilegeRevoked("rm-test:account:ReadOnly", "testdb", 1)
				case "privilege":
					err = service.WaitForAccountPrivilege("rm-test:account:ReadOnly", "testdb", Deleted, 1)
				}
				if (err == nil) != (parent == "gone") || parentCalls != 1 {
					t.Fatalf("err=%v parentCalls=%d", err, parentCalls)
				}
			})
		}
	}
}

func TestRdsPostgresFallbackClearsID(t *testing.T) {
	for _, parent := range []string{"gone", "Running", "auth404", "unknown404", "InvalidAccessKeyId.NotFound"} {
		t.Run(parent, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DescribeAccounts":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Accounts": map[string]interface{}{"DBInstanceAccount": []map[string]interface{}{{"DBInstanceId": "pgm-test", "AccountName": "account", "DatabasePrivileges": map[string]interface{}{"DatabasePrivilege": []interface{}{}}}}}})
				case "DescribeDatabases":
					writeGone403(t, w)
				case "DescribeDBInstanceAttribute":
					if parent == "gone" {
						writeRdsError(t, w, 404, "InvalidDBInstanceId.NotFound")
					} else if parent == "Running" {
						writeRdsParent(w, parent)
					} else if parent == "auth404" {
						writeRdsError(t, w, 404, "InvalidAccessKeyId.NotFound")
					} else if parent == "unknown404" {
						writeRdsError(t, w, 404, "Unknown")
					} else {
						writeRdsError(t, w, 403, parent)
					}
				default:
					t.Errorf("unexpected action %s", r.Form.Get("Action"))
				}
			})
			d := rdsTestData(t, "alicloud_db_account_privilege", "pgm-test:account:DBOwner")
			_ = d.Set("db_names", []string{"testdb"})
			err := resourceAlicloudDBAccountPrivilegeRead(d, client)
			if parent == "gone" {
				if err != nil || d.Id() != "" {
					t.Fatalf("err=%v id=%q", err, d.Id())
				}
			} else if err == nil || d.Id() == "" {
				t.Fatalf("err=%v id=%q", err, d.Id())
			}
		})
	}
}

func TestRdsAccountDeleteBusinessNotFound(t *testing.T) {
	for _, code := range []string{"InvalidDBInstanceId.NotFound", "InvalidAccountName.NotFound", "InvalidAccessKeyId.NotFound", "Unknown"} {
		t.Run(code, func(t *testing.T) {
			var deletes int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					writeRdsParent(w, "Running")
				case "DeleteAccount":
					atomic.AddInt32(&deletes, 1)
					writeRdsError(t, w, 404, code)
				default:
					t.Errorf("unexpected action %s", r.Form.Get("Action"))
					w.WriteHeader(400)
				}
			})
			err := resourceAliCloudRdsAccountDelete(rdsAccountResourceData(t), client)
			wantGone := code == "InvalidDBInstanceId.NotFound" || code == "InvalidAccountName.NotFound"
			if (err == nil) != wantGone || deletes != 1 {
				t.Fatalf("err=%v deletes=%d", err, deletes)
			}
		})
	}
}

func TestRdsAccountDeletePostcheckAuthError(t *testing.T) {
	for _, status := range []int{403, 404} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			var parents int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					if atomic.AddInt32(&parents, 1) == 1 {
						writeRdsParent(w, "Running")
					} else {
						writeRdsError(t, w, status, "InvalidAccessKeyId.NotFound")
					}
				case "DeleteAccount":
					_, _ = w.Write([]byte(`{}`))
				case "DescribeAccounts":
					_, _ = w.Write([]byte(`{"Accounts":{"DBInstanceAccount":[{"AccountStatus":"Deleting"}]}}`))
				default:
					t.Errorf("unexpected action %s", r.Form.Get("Action"))
				}
			})
			d := rdsAccountResourceData(t)
			if err := resourceAliCloudRdsAccountDelete(d, client); err == nil || NotFoundError(err) || d.Id() == "" || parents != 2 {
				t.Fatalf("post-delete auth error must not be swallowed: err=%v id=%q parents=%d", err, d.Id(), parents)
			}
		})
	}
}

func TestRdsDatabaseDeleteWaitsForRelease(t *testing.T) {
	for _, gone := range []bool{false, true} {
		t.Run(fmt.Sprint(gone), func(t *testing.T) {
			var parents, deletes int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					n := atomic.AddInt32(&parents, 1)
					if n == 1 {
						writeRdsParent(w, "Running")
					} else if n == 2 || !gone {
						writeRdsParent(w, "Deleting")
					} else {
						writeRdsError(t, w, 404, "InvalidDBInstanceId.NotFound")
					}
				case "DeleteDatabase":
					atomic.AddInt32(&deletes, 1)
					writeGone403(t, w)
				default:
					t.Errorf("unexpected action %s", r.Form.Get("Action"))
				}
			})
			res := resourceAliCloudRdsDatabase()
			budget := 50 * time.Millisecond
			if gone {
				budget = 6 * time.Second
			}
			res.Timeouts.Delete = schema.DefaultTimeout(budget)
			d := res.Data(nil)
			d.SetId("rm-test:testdb")
			start := time.Now()
			err := res.Delete(d, client)
			if (err == nil) != gone {
				t.Fatalf("gone=%v err=%v", gone, err)
			}
			if time.Since(start) > budget+time.Second {
				t.Fatalf("delete exceeded shared budget: %s", time.Since(start))
			}
			if deletes != 1 {
				t.Fatalf("delete called while parent Deleting: %d", deletes)
			}
		})
	}
}

func TestRdsWaitForRunningFailsOnDeleting(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeRdsParent(w, "Deleting") })
	s := RdsService{client}
	err := s.WaitForDBInstance("rm-test", Running, 1)
	if err == nil || !strings.Contains(err.Error(), "Deleting") || strings.Contains(strings.ToLower(err.Error()), "timeout") {
		t.Fatalf("expected explicit in-progress error, got %v", err)
	}
}

func TestRdsDatabaseDeletionRequiresAbsence(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Databases":{"Database":[{"DBName":"testdb"}]}}`))
	})
	s := RdsService{client}
	if err := s.WaitForDBDatabase("rm-test:testdb", Deleted, 0); err == nil {
		t.Fatal("a present database is not deleted")
	}
	if calls != 1 {
		t.Fatalf("zero budget must not poll repeatedly: %d", calls)
	}
}

func TestRdsDatabaseInitiallyDeletingPreservesState(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") != "DescribeDBInstanceAttribute" {
			t.Errorf("unexpected mutation %s", r.Form.Get("Action"))
		}
		atomic.AddInt32(&calls, 1)
		writeRdsParent(w, "Deleting")
	})
	res := resourceAliCloudRdsDatabase()
	res.Timeouts.Delete = schema.DefaultTimeout(50 * time.Millisecond)
	d := res.Data(nil)
	d.SetId("rm-test:testdb")
	start := time.Now()
	err := res.Delete(d, client)
	if err == nil || d.Id() == "" || !strings.Contains(err.Error(), "Deleting") {
		t.Fatalf("err=%v id=%q", err, d.Id())
	}
	if time.Since(start) > time.Second || calls != 1 {
		t.Fatalf("deadline exceeded or repeated queries: calls=%d elapsed=%s", calls, time.Since(start))
	}
}

func TestRdsChildNetworkErrorPreservesState(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") == "DescribeDBInstanceAttribute" {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			_ = conn.Close()
			return
		}
		writeGone403(t, w)
	})
	d := rdsAccountResourceData(t)
	if err := resourceAliCloudRdsAccountRead(d, client); err == nil || d.Id() == "" {
		t.Fatalf("network error must preserve ID: err=%v id=%q", err, d.Id())
	}
}

func TestRdsAccountWaiterPreservesAuthError(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeRdsError(t, w, 403, "InvalidAccessKeyId.NotFound") })
	s := RdsService{client}
	_, _, err := s.RdsAccountStateRefreshFunc("rm-test:account", nil)()
	if err == nil {
		t.Fatal("account waiter swallowed auth error")
	}
}

func TestRdsRevokeBusinessNotFoundSkipsWait(t *testing.T) {
	for _, code := range []string{"InvalidDBInstanceId.NotFound", "InvalidDB.NotFound", "InvalidAccountName.NotFound", "InvalidAccessKeyId.NotFound"} {
		t.Run(code, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				if r.Form.Get("Action") != "RevokeAccountPrivilege" {
					t.Errorf("unexpected call %s", r.Form.Get("Action"))
				}
				writeRdsError(t, w, 404, code)
			})
			s := RdsService{client}
			err := s.RevokeAccountPrivilege("rm-test:account:ReadOnly", "testdb")
			if (err != nil) != (code == "InvalidAccessKeyId.NotFound") || calls != 1 {
				t.Fatalf("err=%v calls=%d", err, calls)
			}
		})
	}
}

func TestRdsWaitInstanceRetriesTransient(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			writeRdsError(t, w, 400, "InvalidParameter")
			return
		}
		writeRdsParent(w, "Running")
	})
	s := RdsService{client}
	err := s.WaitForDBInstance("rm-test", Running, 6)
	if err != nil || calls != 2 {
		t.Fatalf("want recovery after transient error: calls=%d err=%v", calls, err)
	}
}

func TestUnitAliCloudDBInstanceContextReadRetriesTransientInvalidParameter(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			writeRdsHTTP400Error(t, w, "InvalidParameter", "The request processing has failed due to some unknown error")
			return
		}
		writeRdsParent(w, "Running")
	})
	service := RdsService{client}
	object, err := service.DescribeDBInstanceWithContext(context.Background(), "rm-test", 6*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, "Running", object["DBInstanceStatus"])
	assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
}

func TestUnitAliCloudDBInstanceContextReadRetriesRetryLater(t *testing.T) {
	for _, code := range []string{"ConnectTimeoutRetryLater", "TimeoutRetryLater"} {
		t.Run(code, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if atomic.AddInt32(&calls, 1) == 1 {
					writeRdsHTTP400Error(t, w, code, "retry later")
					return
				}
				writeRdsParent(w, "Running")
			})
			service := RdsService{client}
			object, err := service.DescribeDBInstanceWithContext(context.Background(), "rm-test", 6*time.Second)
			assert.NoError(t, err)
			assert.Equal(t, "Running", object["DBInstanceStatus"])
			assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
		})
	}
}

func TestUnitAliCloudDBInstanceContextReadRetryLaterStopsAtDeadline(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		writeRdsHTTP400Error(t, w, "TimeoutRetryLater", "retry later")
	})
	service := RdsService{client}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	object, err := service.DescribeDBInstanceWithContext(ctx, "rm-test", time.Second)
	assert.Error(t, err)
	assert.Nil(t, object)
	assert.Equal(t, int32(1), atomic.LoadInt32(&calls), "a persistent RetryLater response must stop at the caller deadline")
	assert.Less(t, time.Since(start), time.Second)
}

func TestUnitAliCloudDBInstanceContextReadRejectsTerminalInvalidParameter(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		writeRdsHTTP400Error(t, w, "InvalidParameter", "The specified parameter DBInstanceId is not valid")
	})
	service := RdsService{client}
	object, err := service.DescribeDBInstanceWithContext(context.Background(), "rm-test", 6*time.Second)
	assert.Error(t, err)
	assert.Nil(t, object)
	assert.True(t, rdsErrorHasCode(err, "InvalidParameter"))
	assert.Equal(t, int32(1), atomic.LoadInt32(&calls))
}

func TestUnitAliCloudDBInstanceContextReadRejectsMalformedAttribute(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response string
	}{
		{name: "null_array", response: `{"Items":{"DBInstanceAttribute":null}}`},
		{name: "non_array", response: `{"Items":{"DBInstanceAttribute":{}}}`},
		{name: "null_element", response: `{"Items":{"DBInstanceAttribute":[null]}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				w.Header().Set("Content-Type", "application/json")
				if _, err := w.Write([]byte(tc.response)); err != nil {
					t.Error(err)
				}
			})
			service := RdsService{client}
			var object map[string]interface{}
			var err error
			assert.NotPanics(t, func() {
				object, err = service.DescribeDBInstanceWithContext(context.Background(), "rm-test", time.Second)
			})
			assert.Error(t, err)
			assert.Nil(t, object)
			assert.Equal(t, int32(1), atomic.LoadInt32(&calls), "a malformed success response must not be retried")
		})
	}
}

func TestRdsWaitDatabaseRetriesTransient(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			writeRdsError(t, w, 400, "InternalError")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Databases":{"Database":[]}}`))
	})
	s := RdsService{client}
	err := s.WaitForDBDatabase("rm-test:testdb", Deleted, 6)
	if err != nil || calls != 2 {
		t.Fatalf("want confirmed disappearance after transient error: calls=%d err=%v", calls, err)
	}
}

func TestRdsDatabaseDeleteRetriesParent(t *testing.T) {
	var parents, deletes int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			if atomic.AddInt32(&parents, 1) == 1 {
				writeRdsError(t, w, 400, "InvalidParameter")
				return
			}
			writeRdsParent(w, "Running")
		case "DeleteDatabase":
			atomic.AddInt32(&deletes, 1)
			_, _ = w.Write([]byte(`{}`))
		case "DescribeDatabases":
			_, _ = w.Write([]byte(`{"Databases":{"Database":[]}}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
		}
	})
	res := resourceAliCloudRdsDatabase()
	res.Timeouts.Delete = schema.DefaultTimeout(6 * time.Second)
	d := res.Data(nil)
	d.SetId("rm-test:testdb")
	err := res.Delete(d, client)
	if err != nil || parents != 2 || deletes != 1 {
		t.Fatalf("want delete after parent recovery: parents=%d deletes=%d err=%v", parents, deletes, err)
	}
}

func TestRdsAccountGoneSkipsParentRecheck(t *testing.T) {
	var parents, accounts int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			if atomic.AddInt32(&parents, 1) > 1 {
				writeRdsError(t, w, 403, "OperationDenied.DBInstanceStatus")
				return
			}
			writeRdsParent(w, "Running")
		case "DeleteAccount":
			_, _ = w.Write([]byte(`{}`))
		case "DescribeAccounts":
			atomic.AddInt32(&accounts, 1)
			_, _ = w.Write([]byte(`{"Accounts":{"DBInstanceAccount":[]}}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
		}
	})
	err := resourceAliCloudRdsAccountDelete(rdsAccountResourceData(t), client)
	if err != nil || parents != 1 || accounts != 1 {
		t.Fatalf("confirmed absent account must skip parent recheck: parents=%d accounts=%d err=%v", parents, accounts, err)
	}
}

func TestRdsNeedRetryWrappedError(t *testing.T) {
	raw := newTestServerError(t, 503, "ServiceUnavailable", "temporarily unavailable")
	if !NeedRetry(raw) {
		t.Fatal("raw error should be retryable")
	}
	if NeedRetry(WrapError(raw)) {
		t.Fatal("probe expected existing NeedRetry not to unwrap ComplexError")
	}
}

func TestRdsSingleQueryPreservesRetryDecision(t *testing.T) {
	for _, tc := range []struct {
		query, code string
		retryable   bool
	}{
		{"parent", "InvalidParameter", true},
		{"parent", "ServiceUnavailable", true},
		{"parent", "InternalError", false},
		{"parent", "Forbidden.RAM", false},
		{"database", "InternalError", true},
		{"database", "InvalidParameter", false},
		{"database", "Forbidden.RAM", false},
	} {
		t.Run(tc.query+"/"+tc.code, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeRdsError(t, w, 400, tc.code) })
			s := RdsService{client}
			var err error
			if tc.query == "parent" {
				_, err = s.describeDBInstance("rm-test", 0)
			} else {
				_, err = s.describeDBDatabase("rm-test:testdb", 0)
			}
			err = WrapError(WrapError(err))
			if isRdsRetryableQueryError(err) != tc.retryable || !rdsErrorHasCode(err, tc.code) {
				t.Fatalf("retryable=%v expected=%v code=%s err=%v", isRdsRetryableQueryError(err), tc.retryable, tc.code, err)
			}
		})
	}
}

func TestRdsQueryRetriesRespectDeadline(t *testing.T) {
	for _, path := range []string{"instance", "database", "delete"} {
		for _, transient := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%t", path, transient), func(t *testing.T) {
				var calls int32
				code := "Forbidden.RAM"
				if transient {
					code = "InvalidParameter"
					if path == "database" {
						code = "InternalError"
					}
				}
				client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					atomic.AddInt32(&calls, 1)
					writeRdsError(t, w, 400, code)
				})
				s := RdsService{client}
				start := time.Now()
				var err error
				switch path {
				case "instance":
					err = s.WaitForDBInstance("rm-test", Running, 1)
				case "database":
					err = s.waitForDBDatabaseUntil("rm-test:testdb", Deleted, start.Add(time.Second))
				case "delete":
					res := resourceAliCloudRdsDatabase()
					res.Timeouts.Delete = schema.DefaultTimeout(time.Second)
					d := res.Data(nil)
					d.SetId("rm-test:testdb")
					err = res.Delete(d, client)
				}
				if err == nil || !rdsErrorHasCode(err, code) {
					t.Fatalf("must retain original error: %v", err)
				}
				if strings.Contains(strings.ToLower(err.Error()), "timeout") != transient {
					t.Fatalf("unexpected timeout classification: %v", err)
				}
				maxCalls := int32(1)
				if path == "delete" && transient {
					// resource.Retry uses a 500 ms minimum backoff within this budget.
					maxCalls = 2
				}
				if calls < 1 || calls > maxCalls || time.Since(start) > 2*time.Second {
					t.Fatalf("budget exceeded or unexpected retry: calls=%d elapsed=%s", calls, time.Since(start))
				}
			})
		}
	}
}

func TestRdsDatabaseWaitRetriesParentConfirmation(t *testing.T) {
	var parents, databases int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDatabases":
			atomic.AddInt32(&databases, 1)
			writeGone403(t, w)
		case "DescribeDBInstanceAttribute":
			if atomic.AddInt32(&parents, 1) == 1 {
				writeRdsError(t, w, 400, "InvalidParameter")
			} else {
				writeRdsError(t, w, 404, "InvalidDBInstanceId.NotFound")
			}
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
		}
	})
	s := RdsService{client}
	err := s.WaitForDBDatabase("rm-test:testdb", Deleted, 6)
	if err != nil || parents != 2 || databases != 2 {
		t.Fatalf("parent retry decision was lost: parents=%d databases=%d err=%v", parents, databases, err)
	}
}

func TestRdsInstanceRetryTimeoutRetainsStatus(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			writeRdsParent(w, "Creating")
		} else {
			writeRdsError(t, w, 400, "ServiceUnavailable")
		}
	})
	s := RdsService{client}
	start := time.Now()
	err := s.WaitForDBInstance("rm-test", Running, 6)
	if err == nil || !rdsErrorHasCode(err, "ServiceUnavailable") || !strings.Contains(err.Error(), "Creating") || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("timeout must retain status and cause: %v", err)
	}
	if calls != 2 || time.Since(start) > 7*time.Second {
		t.Fatalf("unexpected calls or elapsed: %d %s", calls, time.Since(start))
	}
}

func TestRdsDatabaseDeleteSharesRetryAndWaiterBudget(t *testing.T) {
	var parents, deletes, databases int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			if atomic.AddInt32(&parents, 1) == 1 {
				writeRdsParent(w, "Creating")
				return
			}
			writeRdsParent(w, "Running")
		case "DeleteDatabase":
			atomic.AddInt32(&deletes, 1)
			_, _ = w.Write([]byte(`{}`))
		case "DescribeDatabases":
			atomic.AddInt32(&databases, 1)
			_, _ = w.Write([]byte(`{"Databases":{"Database":[{"DBName":"testdb","DBStatus":"Deleting"}]}}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
		}
	})
	res := resourceAliCloudRdsDatabase()
	budget := 1200 * time.Millisecond
	res.Timeouts.Delete = schema.DefaultTimeout(budget)
	d := res.Data(nil)
	d.SetId("rm-test:testdb")
	start := time.Now()
	err := res.Delete(d, client)
	elapsed := time.Since(start)
	if err == nil || !strings.Contains(err.Error(), "timeout") || d.Id() == "" {
		t.Fatalf("database is still present: err=%v id=%q", err, d.Id())
	}
	if parents != 2 || deletes != 1 || databases != 1 {
		t.Fatalf("unexpected request counts: parents=%d deletes=%d databases=%d", parents, deletes, databases)
	}
	// The first retry consumes at least 500 ms; the waiter must not get a fresh budget.
	if elapsed < budget || elapsed > budget+350*time.Millisecond {
		t.Fatalf("delete and waiter must share one budget: elapsed=%s budget=%s", elapsed, budget)
	}
}

func TestRdsChildReadDistinguishesParentHTTPNotFound(t *testing.T) {
	for _, kind := range []string{"alicloud_db_database", "alicloud_db_account_privilege", "alicloud_rds_account", "alicloud_db_account"} {
		for _, parentCheck := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/parent=%t", kind, parentCheck), func(t *testing.T) {
				var parentCalls, childCalls int32
				client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Form.Get("Action") == "DescribeDBInstanceAttribute" {
						atomic.AddInt32(&parentCalls, 1)
						writeRdsError(t, w, 404, "Unknown")
						return
					}
					atomic.AddInt32(&childCalls, 1)
					if parentCheck {
						writeGone403(t, w)
					} else {
						writeRdsError(t, w, 404, "Unknown")
					}
				})
				id := "rm-test:account"
				if kind == "alicloud_db_account_privilege" {
					id += ":ReadOnly"
				}
				d := rdsTestData(t, kind, id)
				err := Provider().ResourcesMap[kind].Read(d, client)
				if parentCheck {
					if err == nil || NotFoundError(err) || d.Id() != id {
						t.Fatalf("failed parent query must preserve state: err=%v id=%q", err, d.Id())
					}
				} else if err != nil || d.Id() != "" {
					t.Fatalf("direct child HTTP 404 must retain existing absence handling: err=%v id=%q", err, d.Id())
				}
				wantParents := int32(0)
				if parentCheck {
					wantParents = 1
				}
				if childCalls != 1 || parentCalls != wantParents {
					t.Fatalf("unexpected query counts: child=%d parent=%d", childCalls, parentCalls)
				}
			})
		}
	}
}

func TestRdsDatabaseDeleteDistinguishesParentHTTPNotFound(t *testing.T) {
	for _, missingAt := range []string{"DescribeDBInstanceAttribute", "DeleteDatabase", "DescribeDatabases"} {
		t.Run(missingAt, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				action := r.Form.Get("Action")
				if action == missingAt {
					writeRdsError(t, w, 404, "Unknown")
					return
				}
				if action == "DescribeDBInstanceAttribute" {
					writeRdsParent(w, "Running")
				} else if action == "DeleteDatabase" {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{}`))
				} else {
					t.Errorf("unexpected action %s", action)
				}
			})
			res := resourceAliCloudRdsDatabase()
			d := res.Data(nil)
			d.SetId("rm-test:testdb")
			err := res.Delete(d, client)
			if missingAt == "DescribeDBInstanceAttribute" {
				if err == nil || NotFoundError(err) || d.Id() == "" {
					t.Fatalf("failed parent query must not complete deletion: err=%v id=%q", err, d.Id())
				}
			} else if err != nil {
				t.Fatalf("direct child HTTP 404 at %s must complete deletion: %v", missingAt, err)
			}
			wantCalls := map[string]int32{"DescribeDBInstanceAttribute": 1, "DeleteDatabase": 2, "DescribeDatabases": 3}[missingAt]
			if calls != wantCalls {
				t.Fatalf("unexpected query count: got=%d want=%d", calls, wantCalls)
			}
		})
	}
}

func TestRdsParentLookupRequiresAbsenceEvidence(t *testing.T) {
	for _, tc := range []struct {
		code string
		gone bool
	}{
		{"Unknown", false},
		{"InvalidAccessKeyId.NotFound", false},
		{"InvalidDBInstanceId.NotFound", true},
		{"InvalidDBInstanceName.NotFound", true},
		{"InvalidDBInstanceId.NotFoundError", true},
		{"Forbidden.InstanceNotFound", true},
	} {
		t.Run(tc.code, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				writeRdsError(t, w, 404, tc.code)
			})
			s := RdsService{client}
			_, err := s.describeRdsParentInstance("rm-test", 0)
			err = WrapError(WrapError(err))
			if err == nil || NotFoundError(err) != tc.gone || !strings.Contains(err.Error(), tc.code) || calls != 1 {
				t.Fatalf("unexpected parent classification: gone=%t calls=%d err=%v", tc.gone, calls, err)
			}
			// Existing instance-resource callers retain their original HTTP 404 behavior.
			_, legacyErr := s.DescribeDBInstance("rm-test")
			if !NotFoundError(legacyErr) || calls != 2 {
				t.Fatalf("legacy instance query changed: calls=%d err=%v", calls, legacyErr)
			}
		})
	}
}

func TestRdsChildDeleteRejectsParentHTTPNotFound(t *testing.T) {
	for _, kind := range []string{"alicloud_db_database", "alicloud_db_account_privilege", "alicloud_rds_account", "alicloud_db_account"} {
		for _, code := range []string{"Unknown", "InvalidAccessKeyId.NotFound"} {
			t.Run(kind+"/"+code, func(t *testing.T) {
				var parents, mutations int32
				client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Form.Get("Action") == "DescribeDBInstanceAttribute" {
						atomic.AddInt32(&parents, 1)
						writeRdsError(t, w, 404, code)
					} else {
						atomic.AddInt32(&mutations, 1)
						writeRdsError(t, w, 400, "UnexpectedAction")
					}
				})
				id := "rm-test:account"
				if kind == "alicloud_db_account_privilege" {
					id += ":ReadOnly"
				}
				d := rdsTestData(t, kind, id)
				err := Provider().ResourcesMap[kind].Delete(d, client)
				if err == nil || NotFoundError(err) || d.Id() != id || parents != 1 || mutations != 0 {
					t.Fatalf("parent lookup failed: err=%v id=%q parents=%d mutations=%d", err, d.Id(), parents, mutations)
				}
			})
		}
	}
}

func TestRdsMutationRetriesParentConfirmation(t *testing.T) {
	for _, operation := range []string{"account", "revoke"} {
		for _, recover := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/recover=%t", operation, recover), func(t *testing.T) {
				var mutations, confirmations int32
				client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					switch r.Form.Get("Action") {
					case "DeleteAccount", "RevokeAccountPrivilege":
						n := atomic.AddInt32(&mutations, 1)
						if !recover || n <= 2 {
							writeGone403(t, w)
						} else {
							_, _ = w.Write([]byte(`{}`))
						}
					case "DescribeDBInstanceAttribute":
						if atomic.LoadInt32(&mutations) == 0 {
							writeRdsParent(w, "Running")
							return
						}
						n := atomic.AddInt32(&confirmations, 1)
						if !recover || n == 1 {
							writeRdsError(t, w, 400, "InvalidParameter")
						} else {
							writeRdsParent(w, "Running")
						}
					case "DescribeAccounts":
						_, _ = w.Write([]byte(`{"Accounts":{"DBInstanceAccount":[]}}`))
					case "DescribeDatabases":
						_, _ = w.Write([]byte(`{"Databases":{"Database":[]}}`))
					default:
						t.Errorf("unexpected action %s", r.Form.Get("Action"))
						writeRdsError(t, w, 400, "UnexpectedAction")
					}
				})
				budget := 1100 * time.Millisecond
				if recover {
					budget = 8 * time.Second
				}
				start := time.Now()
				var err error
				if operation == "account" {
					res := resourceAliCloudRdsAccount()
					res.Timeouts.Delete = schema.DefaultTimeout(budget)
					d := res.Data(nil)
					d.SetId("rm-test:account")
					err = res.Delete(d, client)
				} else {
					s := RdsService{client}
					err = s.revokeAccountPrivilege("rm-test:account:ReadOnly", "testdb", budget)
				}
				elapsed := time.Since(start)
				if recover {
					if err != nil || mutations != 3 || confirmations != 2 || elapsed > budget {
						t.Fatalf("parent retry decision lost: err=%v mutations=%d confirmations=%d elapsed=%s", err, mutations, confirmations, elapsed)
					}
				} else if err == nil || !rdsErrorHasCode(err, "InvalidParameter") || NotFoundError(err) || mutations < 2 || confirmations != mutations || elapsed < budget || elapsed > budget+time.Second {
					t.Fatalf("persistent parent failure must exhaust existing retry budget: err=%v mutations=%d confirmations=%d elapsed=%s", err, mutations, confirmations, elapsed)
				}
			})
		}
	}
}

func TestRdsMutationRejectsParentHTTPNotFound(t *testing.T) {
	for _, operation := range []string{"database", "account", "revoke"} {
		t.Run(operation, func(t *testing.T) {
			var mutations, confirmations int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					if atomic.LoadInt32(&mutations) == 0 {
						writeRdsParent(w, "Running")
					} else {
						atomic.AddInt32(&confirmations, 1)
						writeRdsError(t, w, 404, "InvalidAccessKeyId.NotFound")
					}
				case "DeleteDatabase", "DeleteAccount", "RevokeAccountPrivilege":
					atomic.AddInt32(&mutations, 1)
					writeGone403(t, w)
				default:
					t.Errorf("unexpected action %s", r.Form.Get("Action"))
					writeRdsError(t, w, 400, "UnexpectedAction")
				}
			})
			var err error
			switch operation {
			case "database":
				err = resourceAliCloudRdsDatabaseDelete(rdsTestData(t, "alicloud_db_database", "rm-test:testdb"), client)
			case "account":
				err = resourceAliCloudRdsAccountDelete(rdsAccountResourceData(t), client)
			case "revoke":
				s := RdsService{client}
				err = s.RevokeAccountPrivilege("rm-test:account:ReadOnly", "testdb")
			}
			if err == nil || NotFoundError(err) || mutations != 1 || confirmations != 1 {
				t.Fatalf("failed parent query must fail deletion without retry: err=%v mutations=%d confirmations=%d", err, mutations, confirmations)
			}
		})
	}
}

func TestUnitAliCloudDBInstanceFlattenIpArrays(t *testing.T) {
	input := []interface{}{
		map[string]interface{}{
			"DBInstanceIPArrayName":      "default",
			"DBInstanceIPArrayAttribute": "",
			"SecurityIPList":             "10.0.0.1",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "office",
			"DBInstanceIPArrayAttribute": "",
			"SecurityIPList":             "10.10.10.0/24,10.10.11.0/24",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "partner",
			"DBInstanceIPArrayAttribute": "",
			"SecurityIPList":             "",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "DMS",
			"DBInstanceIPArrayAttribute": "hidden",
			"SecurityIPList":             "100.64.0.0/10",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "template_group",
			"DBInstanceIPArrayAttribute": "template",
			"SecurityIPList":             "10.20.0.0/24",
		},
	}

	got := flattenDBInstanceIpArrays(input, "default")
	assert.Equal(t, 2, len(got))
	assert.Equal(t, "office", got[0]["name"])
	assert.Equal(t, []string{"10.10.10.0/24", "10.10.11.0/24"}, got[0]["security_ips"])
	assert.Equal(t, "partner", got[1]["name"])
	assert.Equal(t, []string{}, got[1]["security_ips"])
	assert.Equal(t, 2, len(got[0]))

	assert.Equal(t, 0, len(flattenDBInstanceIpArrays(nil, "default")))
}

func TestUnitAliCloudDBInstanceFilterIpArraysByManaged(t *testing.T) {
	input := []map[string]interface{}{
		{"name": "office", "security_ips": []string{"10.0.0.0/24"}},
		{"name": "external", "security_ips": []string{"10.1.0.0/24"}},
	}

	// No group is recorded as managed, so nothing is adopted from the API.
	tracked, record := filterDBInstanceIpArraysByManaged(input, nil)
	assert.Equal(t, 0, len(tracked))
	assert.Empty(t, record)

	// "gone" is owned but absent from the API: the record drops it and keeps
	// the refreshed address of the group that still exists.
	tracked, record = filterDBInstanceIpArraysByManaged(input, map[string]string{"office": "stale", "gone": ""})
	assert.Equal(t, 1, len(tracked))
	assert.Equal(t, "office", tracked[0]["name"])
	assert.Equal(t, map[string]string{"office": "10.0.0.0/24"}, record)
}

func testDBInstanceIpArraySet(groups ...map[string]interface{}) *schema.Set {
	return schema.NewSet(func(v interface{}) int {
		group, _ := v.(map[string]interface{})
		name, _ := group["name"].(string)
		return schema.HashString(name)
	}, toInterfaceSlice(groups))
}

func toInterfaceSlice(groups []map[string]interface{}) []interface{} {
	result := make([]interface{}, 0, len(groups))
	for _, group := range groups {
		result = append(result, group)
	}
	return result
}

func TestUnitAliCloudDBInstanceOwnershipRefusesUnmanagedExistingGroup(t *testing.T) {
	groups := testDBInstanceIpArraySet(
		map[string]interface{}{"name": "office"},
		map[string]interface{}{"name": "external"},
	)
	api := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "DBInstanceIPArrayAttribute": "", "SecurityIPList": "10.0.0.1"},
		map[string]interface{}{"DBInstanceIPArrayName": "external", "DBInstanceIPArrayAttribute": "", "SecurityIPList": "10.0.0.6"},
	}

	// office is owned and may be updated; external exists but was never
	// confirmed as managed, so the configuration must not take it over.
	err := checkDBInstanceIpArraysOwnership(groups, map[string]string{"office": "10.0.0.1"}, api, "default")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), `"external"`)
	assert.Contains(t, err.Error(), "not managed by this resource")

	// A group that does not exist yet may be created.
	err = checkDBInstanceIpArraysOwnership(
		testDBInstanceIpArraySet(map[string]interface{}{"name": "newgrp"}),
		nil,
		api,
		"default",
	)
	assert.NoError(t, err)
}

func TestUnitAliCloudDBInstanceOwnershipRefusesNonemptyAttributeGroups(t *testing.T) {
	api := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "tmpl", "DBInstanceIPArrayAttribute": "template", "SecurityIPList": "10.20.0.0/24"},
		map[string]interface{}{"DBInstanceIPArrayName": "DMS", "DBInstanceIPArrayAttribute": "hidden", "SecurityIPList": "100.64.0.0/10"},
	}

	err := checkDBInstanceIpArraysOwnership(
		testDBInstanceIpArraySet(map[string]interface{}{"name": "tmpl"}),
		map[string]string{"tmpl": "10.20.0.0/24"},
		api,
		"default",
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nonempty attribute")

	err = checkDBInstanceIpArraysOwnership(
		testDBInstanceIpArraySet(map[string]interface{}{"name": "DMS"}),
		map[string]string{"DMS": "100.64.0.0/10"},
		api,
		"default",
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nonempty attribute")
}

func TestUnitAliCloudDBInstanceManagedRecord(t *testing.T) {
	assert.Equal(t, map[string]string{"office": "10.0.0.0/24"}, dbInstanceIpArraysManaged(map[string]interface{}{
		dbInstanceIpArraysManagedStateKey("office"): "10.0.0.0/24",
		"":                                       "ignored",
		dbInstanceIpArraysManagedStateKey("bad"): 42,
	}))
	assert.Empty(t, dbInstanceIpArraysManaged(nil))
	assert.Empty(t, dbInstanceIpArraysManaged("not-a-map"))
}

func TestUnitAliCloudDBInstanceManagedRecordReadsRawKeysAndResolvesCollisions(t *testing.T) {
	assert.Equal(t, map[string]string{
		"office":  "10.0.0.2/32",
		"partner": "10.0.0.3/32",
	}, dbInstanceIpArraysManaged(map[string]string{
		"office":  "10.0.0.1/32",
		"partner": "10.0.0.3/32",
		dbInstanceIpArraysManagedStateKey("office"): "10.0.0.2/32",
		"v1:not-base64!": "ignored",
		"":               "ignored",
	}))
}

// A failed apply copies the planned block set into state, so removal must be
// computed from the ownership record alone. This is the state that the protocol
// regression below produces.
func TestUnitAliCloudDBInstanceRemovalUsesOwnershipRecord(t *testing.T) {
	newGroups := map[string]map[string]interface{}{
		"office": {"name": "office"},
	}
	assert.Empty(t, removedDBInstanceIpArrayNames(map[string]string{"office": "10.10.10.0/24"}, newGroups))

	removed := removedDBInstanceIpArrayNames(map[string]string{"office": "", "partner": ""}, newGroups)
	assert.Equal(t, []string{"partner"}, removed)
}

func TestUnitAliCloudDBInstanceProtectedIpArrayNames(t *testing.T) {
	assert.True(t, isProtectedDBInstanceIpArrayName("default", "default"))
	assert.True(t, isProtectedDBInstanceIpArrayName("Default", "mygroup"))
	assert.True(t, isProtectedDBInstanceIpArrayName("mygroup", "mygroup"))
	assert.False(t, isProtectedDBInstanceIpArrayName("office", "mygroup"))
}

// Group names that differ only in case name the same group everywhere: the
// ownership record, the API result lookup and the shared read path must all
// match them, so a case difference cannot leak, drop or double-count a group.
func TestUnitAliCloudDBInstanceIpArrayNamesMatchCaseVariants(t *testing.T) {
	assert.True(t, isProtectedDBInstanceIpArrayName("CUSTOM", "custom"))
	assert.False(t, isProtectedDBInstanceIpArrayName("office", "custom"))

	ips, ok := managedDBInstanceIpArray(map[string]string{"Office": "10.0.0.0/24"}, "OFFICE")
	assert.True(t, ok)
	assert.Equal(t, "10.0.0.0/24", ips)
	_, ok = managedDBInstanceIpArray(map[string]string{"Office": "10.0.0.0/24"}, "partner")
	assert.False(t, ok)

	group, ok := findDBInstanceIpArray([]interface{}{ipArrayCloudGroup("Default", "10.0.0.1")}, "default")
	assert.True(t, ok)
	assert.Equal(t, "10.0.0.1", group["SecurityIPList"])
	_, ok = findDBInstanceIpArray([]interface{}{ipArrayCloudGroup("Default", "10.0.0.1")}, "defaults")
	assert.False(t, ok)

	// The shared read path resolves the named group regardless of the case the
	// API returns, so a case difference must not read back as an empty list and
	// drop the group's addresses from state.
	object := []interface{}{ipArrayCloudGroup("Default", "10.0.0.1"), ipArrayCloudGroup("office", "10.0.0.2")}
	assert.ElementsMatch(t, []string{"10.0.0.1"}, FlattenSecurityIps(object, "default"))
	assert.ElementsMatch(t, []string{"10.0.0.2"}, FlattenSecurityIps(object, "OFFICE"))
}

// validateDBSecurityIpsEntry rejects whitelist entries the ModifySecurityIps
// comma-separated list contract cannot represent: an empty entry would merge
// with its neighbours and spaces around the separators are rejected.
func TestUnitAliCloudDBInstanceSecurityIpsEntryValidation(t *testing.T) {
	for _, entry := range []string{"10.0.0.1", "10.0.0.0/24", "127.0.0.1"} {
		_, errs := validateDBSecurityIpsEntry(entry, "security_ips")
		assert.Empty(t, errs, "a well-formed entry must pass: %q", entry)
	}

	_, errs := validateDBSecurityIpsEntry("", "security_ips")
	if assert.Len(t, errs, 1) {
		assert.Contains(t, errs[0].Error(), "must not be an empty string")
	}

	for _, entry := range []string{" 10.0.0.1", "10.0.0.1 ", "10.0.0.1\t"} {
		_, errs := validateDBSecurityIpsEntry(entry, "security_ips")
		if assert.Len(t, errs, 1, "entry %q must be rejected", entry) {
			assert.Contains(t, errs[0].Error(), "must not contain leading or trailing whitespace")
		}
	}

	_, errs = validateDBSecurityIpsEntry(42, "security_ips")
	if assert.Len(t, errs, 1) {
		assert.Contains(t, errs[0].Error(), "expected type of security_ips to be string")
	}
}

func TestUnitAliCloudDBInstanceDirectGroupSecurityIpsRejectPackedLists(t *testing.T) {
	directGroup := resourceAliCloudDBInstance().Schema["db_instance_ip_arrays"].Elem.(*schema.Resource)
	validate := directGroup.Schema["security_ips"].Elem.(*schema.Schema).ValidateFunc

	_, errs := validate("10.0.0.1,10.0.0.2", "db_instance_ip_arrays.0.security_ips")
	if assert.Len(t, errs, 1) {
		assert.Contains(t, errs[0].Error(), "one IP address or CIDR block per element")
	}
	for _, entry := range []string{"10.0.0.1", "10.0.0.2"} {
		_, errs = validate(entry, "db_instance_ip_arrays.0.security_ips")
		assert.Empty(t, errs)
	}

	_, errs = validateDBSecurityIpsEntry("10.0.0.1,10.0.0.2", "security_ips")
	assert.Empty(t, errs, "legacy security_ips compatibility must remain unchanged")
}

func TestUnitAliCloudDBInstanceFindIpArray(t *testing.T) {
	input := []interface{}{
		map[string]interface{}{
			"DBInstanceIPArrayName":      "office",
			"DBInstanceIPArrayAttribute": "",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "DMS",
			"DBInstanceIPArrayAttribute": "hidden",
		},
	}

	group, ok := findDBInstanceIpArray(input, "DMS")
	assert.True(t, ok)
	assert.Equal(t, "hidden", group["DBInstanceIPArrayAttribute"])

	_, ok = findDBInstanceIpArray(input, "partner")
	assert.False(t, ok)
}

func TestUnitAliCloudDBInstanceIpArrayGroupLimit(t *testing.T) {
	resource := resourceAliCloudDBInstance()
	block, ok := resource.Schema["db_instance_ip_arrays"]
	assert.True(t, ok)
	assert.Equal(t, DBInstanceIPArrayGroupLimit-1, block.MaxItems)
	assert.Equal(t, 199, block.MaxItems)
}

func TestUnitAliCloudDBInstanceModifySecurityIpsRetryGate(t *testing.T) {
	cases := []struct {
		code string
		want bool
	}{
		{"IncorrectMasterDBInstanceState", true},
		{"IncorrectDBInstanceState", true},
		{"InvalideStatus.Format", true},
		{"InvalidSecurityIps.MalFormed", false},
		{"InvalidGroupName.DuplicatedWithTemplate", false},
		{"InvalidSecurityIPListGroup.QuotaExceeded", false},
	}
	for _, item := range cases {
		err := errors.NewServerError(400, fmt.Sprintf(`{"Code":%q,"Message":"test"}`, item.code), "")
		assert.Equal(t, item.want, isRetryableModifySecurityIpsError(err), item.code)
	}
	assert.False(t, isRetryableModifySecurityIpsError(nil))
}

func TestUnitAliCloudDBInstanceDeleteRetriesEngineMigration(t *testing.T) {
	var deleteCalls int32
	var deleted int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			if atomic.LoadInt32(&deleted) == 1 {
				writeRdsHTTP400Error(t, w, "InvalidDBInstanceName.NotFound", "the instance no longer exists")
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
				map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running", "PayType": "Postpaid"},
			}}}); err != nil {
				t.Error(err)
			}
		case "DeleteDBInstance":
			if atomic.AddInt32(&deleteCalls, 1) == 1 {
				writeRdsError(t, w, 400, "EngineMigration.ActionDisabled")
				return
			}
			atomic.StoreInt32(&deleted, 1)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{"force_delete": false})
	d.SetId("rm-test")
	err := resourceAliCloudDBInstanceDelete(d, client)
	assert.NoError(t, err)
	assert.Equal(t, int32(2), atomic.LoadInt32(&deleteCalls), "the transient migration conflict must be retried before the instance disappears")
}

func TestUnitAliCloudDBInstanceDeleteInvalidStatusAndTerminalErrors(t *testing.T) {
	for _, tc := range []struct {
		name      string
		code      string
		wantCalls int32
		wantErr   bool
	}{
		{name: "retry invalid status format", code: "InvalideStatus.Format", wantCalls: 2},
		{name: "not found is not retried", code: "InvalidDBInstanceName.NotFound", wantCalls: 1},
		{name: "deletion protection is not retried", code: "OperationDenied.DeletionProtection", wantCalls: 1, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var deleteCalls int32
			var deleted int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					if atomic.LoadInt32(&deleted) == 1 {
						writeRdsHTTP400Error(t, w, "InvalidDBInstanceName.NotFound", "the instance no longer exists")
						return
					}
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
						map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running", "PayType": "Postpaid"},
					}}}); err != nil {
						t.Error(err)
					}
				case "DeleteDBInstance":
					if atomic.AddInt32(&deleteCalls, 1) == 1 {
						if tc.code == "InvalidDBInstanceName.NotFound" {
							atomic.StoreInt32(&deleted, 1)
							writeRdsError(t, w, http.StatusNotFound, tc.code)
						} else {
							writeRdsError(t, w, 400, tc.code)
						}
						return
					}
					atomic.StoreInt32(&deleted, 1)
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{"force_delete": false})
			d.SetId("rm-test")
			err := resourceAliCloudDBInstanceDelete(d, client)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tc.wantCalls, atomic.LoadInt32(&deleteCalls))
		})
	}
}

type fakeSecurityIpsGroupAccess struct {
	present                   bool
	coverErr                  error
	deleteErr                 error
	absentErr                 error
	absentErrAfterCalls       int
	absentErrAfterDelete      bool
	coverRemoves              bool
	coverRemovesDespiteError  bool
	deleteRemoves             bool
	deleteRemovesDespiteError bool
	coverDelay                time.Duration
	visibleReads              int
	visibleReadsAfterWrite    int
	modes                     []string
	ips                       []string
	absentBudgets             []time.Duration
	groupAbsentCalls          int
}

func (f *fakeSecurityIpsGroupAccess) groupAbsent(instanceId, groupName string, timeout time.Duration) (bool, error) {
	f.absentBudgets = append(f.absentBudgets, timeout)
	f.groupAbsentCalls++
	if f.absentErr != nil && f.absentErrAfterDelete && len(f.modes) > 0 && f.modes[len(f.modes)-1] == "Delete" {
		return false, f.absentErr
	}
	if f.absentErr != nil && !f.absentErrAfterDelete && (f.absentErrAfterCalls == 0 || f.groupAbsentCalls > f.absentErrAfterCalls) {
		return false, f.absentErr
	}
	if f.visibleReads > 0 {
		f.visibleReads--
		return false, nil
	}
	return !f.present, nil
}

// fastAbsencePolling shrinks the removal poll window and interval so tests do
// not spend the production grace periods in real time.
func fastAbsencePolling(t *testing.T) {
	t.Helper()
	oldInterval := dbSecurityIpsAbsencePollInterval
	oldCoverWindow := dbSecurityIpsCoverAbsenceWindow
	oldDeleteWindow := dbSecurityIpsDeleteAbsenceWindow
	dbSecurityIpsAbsencePollInterval = time.Millisecond
	dbSecurityIpsCoverAbsenceWindow = 30 * time.Millisecond
	dbSecurityIpsDeleteAbsenceWindow = 30 * time.Millisecond
	t.Cleanup(func() {
		dbSecurityIpsAbsencePollInterval = oldInterval
		dbSecurityIpsCoverAbsenceWindow = oldCoverWindow
		dbSecurityIpsDeleteAbsenceWindow = oldDeleteWindow
	})
}

func (f *fakeSecurityIpsGroupAccess) modifyGroup(instanceId, groupName, ips, mode string, timeout time.Duration) error {
	f.modes = append(f.modes, mode)
	f.ips = append(f.ips, ips)
	if mode == "Cover" {
		if f.coverDelay > 0 {
			time.Sleep(f.coverDelay)
		}
		if f.coverErr != nil {
			if f.coverRemovesDespiteError {
				f.present = false
			}
			return f.coverErr
		}
		if f.coverRemoves {
			f.present = false
			if f.visibleReadsAfterWrite > 0 {
				f.visibleReads = f.visibleReadsAfterWrite
			}
		}
		return nil
	}
	if f.deleteErr != nil {
		if f.deleteRemovesDespiteError {
			f.present = false
			if f.visibleReadsAfterWrite > 0 {
				f.visibleReads = f.visibleReadsAfterWrite
			}
		}
		return f.deleteErr
	}
	if f.deleteRemoves {
		f.present = false
		if f.visibleReadsAfterWrite > 0 {
			f.visibleReads = f.visibleReadsAfterWrite
		}
	}
	return nil
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsCoverPath(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{present: true, coverRemoves: true}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.NoError(t, err)
	assert.Equal(t, []string{"Cover"}, access.modes)
	assert.Equal(t, []string{""}, access.ips)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsCoverErrorStopsBeforeFallback(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:       true,
		coverErr:      errors.NewServerError(500, `{"Code":"InternalError","Message":"cover failed"}`, ""),
		deleteRemoves: true,
	}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cover failed", "the real Cover error must be returned")
	assert.Equal(t, []string{"Cover"}, access.modes, "a failed Cover write must not be followed by a Delete write")
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsTerminalCoverErrorReturned(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:       true,
		coverErr:      errors.NewServerError(400, `{"Code":"InvalidSecurityIps.MalFormed","Message":"malformed"}`, ""),
		deleteRemoves: true,
	}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "malformed")
	assert.Equal(t, []string{"Cover"}, access.modes)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsMalformedFallbackAbsent(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:                   true,
		coverRemoves:              false,
		deleteErr:                 errors.NewServerError(400, `{"Code":"InvalidSecurityIps.MalFormed","Message":"malformed"}`, ""),
		deleteRemovesDespiteError: true,
	}
	absent, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.True(t, absent, "read-back independently confirms the group is gone")
	assert.Error(t, err, "the original Delete error must not be swallowed")
	assert.Contains(t, err.Error(), "malformed")
	assert.Equal(t, []string{"Cover", "Delete"}, access.modes)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsStillExists(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{present: true}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "still exists after it was removed")
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsDeleteError(t *testing.T) {
	access := &fakeSecurityIpsGroupAccess{
		present:   true,
		coverErr:  errors.NewServerError(403, `{"Code":"IncorrectDBInstanceState","Message":"state"}`, ""),
		deleteErr: errors.NewServerError(400, `{"Code":"InvalidParameter","Message":"bad request"}`, ""),
	}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "IncorrectDBInstanceState", "the Cover error must not be replaced by a fallback error")
	assert.Equal(t, []string{"Cover"}, access.modes)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsCoverAppliedBeforeError(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:                  true,
		coverErr:                 errors.NewServerError(500, `{"Code":"InternalError","Message":"cover failed"}`, ""),
		coverRemovesDespiteError: true,
		deleteRemoves:            true,
	}
	absent, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.True(t, absent, "the post-error read-back must confirm the applied removal")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cover failed", "the original Cover error must be preserved")
	assert.Equal(t, []string{"Cover"}, access.modes, "a failed Cover write must not trigger Delete")
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsDeleteAppliedBeforeError(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:                   true,
		deleteErr:                 errors.NewServerError(500, `{"Code":"InternalError","Message":"delete failed"}`, ""),
		deleteRemovesDespiteError: true,
	}
	absent, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.True(t, absent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "delete failed")
	assert.Equal(t, []string{"Cover", "Delete"}, access.modes)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsCoverErrorReadBackFails(t *testing.T) {
	access := &fakeSecurityIpsGroupAccess{
		present:             true,
		coverErr:            errors.NewServerError(500, `{"Code":"InternalError","Message":"cover failed"}`, ""),
		absentErr:           errors.NewServerError(500, `{"Code":"InternalError","Message":"read failed"}`, ""),
		absentErrAfterCalls: 1,
	}
	absent, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.False(t, absent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cover failed")
	assert.Contains(t, err.Error(), "read failed")
	assert.Contains(t, err.Error(), "outside Terraform")
	assert.Equal(t, []string{"Cover"}, access.modes)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsDeleteErrorReadBackFails(t *testing.T) {
	access := &fakeSecurityIpsGroupAccess{
		present:              true,
		deleteErr:            errors.NewServerError(500, `{"Code":"InternalError","Message":"delete failed"}`, ""),
		absentErr:            errors.NewServerError(500, `{"Code":"InternalError","Message":"read failed"}`, ""),
		absentErrAfterDelete: true,
	}
	absent, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.False(t, absent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "delete failed")
	assert.Contains(t, err.Error(), "read failed")
	assert.Equal(t, []string{"Cover", "Delete"}, access.modes)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsCoverErrorGroupRemains(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:  true,
		coverErr: errors.NewServerError(500, `{"Code":"InternalError","Message":"cover failed"}`, ""),
	}
	absent, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.False(t, absent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cover failed")
	assert.Equal(t, []string{"Cover"}, access.modes)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsBudgetExhausted(t *testing.T) {
	access := &fakeSecurityIpsGroupAccess{present: true}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", 0, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.Empty(t, access.modes)
	assert.Empty(t, access.absentBudgets)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsBudgetPassedDown(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{present: true, coverRemoves: false, coverDelay: 1200 * time.Millisecond}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", 3*time.Second, access)
	assert.Error(t, err)
	assert.Equal(t, []string{"Cover", "Delete"}, access.modes)
	assert.NotEmpty(t, access.absentBudgets)
	first := access.absentBudgets[0]
	last := access.absentBudgets[len(access.absentBudgets)-1]
	assert.True(t, first <= 3*time.Second && first > 0)
	assert.True(t, last < first, "every read-back must receive the remaining budget, got %s then %s", first, last)
	for i := 1; i < len(access.absentBudgets); i++ {
		assert.LessOrEqual(t, access.absentBudgets[i], access.absentBudgets[i-1], "the budget must never be rebuilt between reads")
	}
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsNoFallbackAfterCoverError(t *testing.T) {
	access := &fakeSecurityIpsGroupAccess{
		present:    true,
		coverDelay: 400 * time.Millisecond,
		coverErr:   errors.NewServerError(500, `{"Code":"InternalError","Message":"cover failed"}`, ""),
	}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", 200*time.Millisecond, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cover failed")
	assert.Equal(t, []string{"Cover"}, access.modes)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsDelayedVisibility(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{present: true, coverRemoves: true, visibleReads: 3}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.NoError(t, err)
	assert.Equal(t, []string{"Cover"}, access.modes)
	assert.GreaterOrEqual(t, access.groupAbsentCalls, 4, "a group that stays visible briefly must be polled again")
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsAbsenceErrorPropagates(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:   true,
		absentErr: errors.NewServerError(500, `{"Code":"InternalError","Message":"read failed"}`, ""),
	}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read failed")
	assert.Empty(t, access.modes, "a failed read must stop before any write")
}

// A group removed by the Delete fallback can stay visible for a short while.
// The fallback runs when Cover was accepted but did not remove the group, and
// it must poll after the write instead of deciding on one read.
func TestUnitAliCloudDBInstanceDeleteSecurityIpsDeleteFallbackDelayedVisibility(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:                true,
		coverRemoves:           false,
		deleteRemoves:          true,
		visibleReadsAfterWrite: 3,
	}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.NoError(t, err)
	assert.Equal(t, []string{"Cover", "Delete"}, access.modes)
	assert.GreaterOrEqual(t, access.groupAbsentCalls, 5, "the Delete fallback must poll after the write until the group disappears")
	for i := 1; i < len(access.absentBudgets); i++ {
		assert.LessOrEqual(t, access.absentBudgets[i], access.absentBudgets[i-1], "the budget must never be rebuilt between reads")
	}
}

// A read error that only appears while polling after the Cover write must
// reach the caller. The old single-read implementation could not observe it.
func TestUnitAliCloudDBInstanceDeleteSecurityIpsPostCoverPollReadErrorPropagates(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:                true,
		coverRemoves:           true,
		visibleReadsAfterWrite: 2,
		absentErr:              errors.NewServerError(500, `{"Code":"InternalError","Message":"read failed"}`, ""),
		absentErrAfterCalls:    3,
	}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read failed")
	assert.Equal(t, []string{"Cover"}, access.modes, "the write happens before the failing poll read")
	assert.GreaterOrEqual(t, access.groupAbsentCalls, 4, "the poll must read again before the error is surfaced")
}

// A read error that only appears while polling after the Delete fallback write
// must reach the caller instead of being reported as the group still existing.
func TestUnitAliCloudDBInstanceDeleteSecurityIpsPostDeletePollReadErrorPropagates(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:              true,
		coverRemoves:         false,
		deleteRemoves:        true,
		absentErr:            errors.NewServerError(500, `{"Code":"InternalError","Message":"read failed"}`, ""),
		absentErrAfterDelete: true,
	}
	_, err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read failed")
	assert.Equal(t, []string{"Cover", "Delete"}, access.modes, "the fallback write happens before the failing poll read")
	assert.GreaterOrEqual(t, access.groupAbsentCalls, 3, "the poll must read again before the error is surfaced")
}

func TestUnitAliCloudDBInstanceLifecycleBudget(t *testing.T) {
	left, ok := remainingLifecycleBudget(time.Now().Add(time.Minute))
	assert.True(t, ok)
	assert.True(t, left > 0 && left <= time.Minute)

	left, ok = remainingLifecycleBudget(time.Now().Add(-time.Second))
	assert.False(t, ok)
	assert.True(t, left <= 0)
}

func TestUnitAliCloudDBInstanceGroupAbsenceRequiresConsistentReads(t *testing.T) {
	for _, tc := range []struct {
		name      string
		responses [][]interface{}
		want      bool
	}{
		{
			name: "single missing response is not absence",
			responses: [][]interface{}{
				{ipArrayCloudGroup("default", "10.0.0.1")},
				{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("office", "10.0.0.2")},
			},
			want: false,
		},
		{
			name: "consistent absence is confirmed",
			responses: [][]interface{}{
				{ipArrayCloudGroup("default", "10.0.0.1")},
				{ipArrayCloudGroup("default", "10.0.0.1")},
			},
			want: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") != "DescribeDBInstanceIPArrayList" {
					t.Errorf("unexpected action %s", r.Form.Get("Action"))
					writeRdsError(t, w, http.StatusBadRequest, "UnexpectedAction")
					return
				}
				index := int(atomic.AddInt32(&calls, 1) - 1)
				items := tc.responses[index]
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": items}}); err != nil {
					t.Error(err)
				}
			})
			service := RdsService{client}
			absent, err := service.dbSecurityIpsGroupAbsent("rm-test", "office", time.Minute)
			assert.NoError(t, err)
			assert.Equal(t, tc.want, absent)
			assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
		})
	}
}

func TestUnitAliCloudDBInstanceModifySecurityIpsWriteDeadlineCancelsInflightRequest(t *testing.T) {
	var writes int32
	var refreshes int32
	requestStarted := make(chan struct{})
	requestCancelled := make(chan struct{})
	var startedOnce sync.Once
	var cancelledOnce sync.Once
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "ModifySecurityIps":
			atomic.AddInt32(&writes, 1)
			startedOnce.Do(func() { close(requestStarted) })
			select {
			case <-r.Context().Done():
				cancelledOnce.Do(func() { close(requestCancelled) })
			case <-time.After(5 * time.Second):
				t.Error("the Modify request did not observe its write deadline")
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
					t.Error(err)
				}
			}
		case "DescribeDBInstanceAttribute":
			atomic.AddInt32(&refreshes, 1)
			writeRdsParent(w, "Running")
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
			writeRdsError(t, w, http.StatusBadRequest, "UnexpectedAction")
		}
	})
	service := RdsService{client}
	const timeout = 2 * time.Second
	deadline := time.Now().Add(timeout)
	start := time.Now()
	result := make(chan error, 1)
	go func() {
		result <- service.modifyDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", "Cover", timeout)
	}()
	select {
	case <-requestStarted:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("the Modify request did not start")
	}
	select {
	case <-requestCancelled:
	case <-time.After(1700 * time.Millisecond):
		t.Fatal("the server did not observe cancellation of the in-flight Modify request")
	}
	var err error
	select {
	case err = <-result:
	case <-time.After(time.Second):
		t.Fatal("the whitelist operation did not return after the server observed cancellation")
	}
	elapsed := time.Since(start)
	assert.Error(t, err)
	time.Sleep(100 * time.Millisecond)
	assert.Equal(t, int32(1), atomic.LoadInt32(&writes), "a cancelled write must not be retried")
	assert.Equal(t, int32(0), atomic.LoadInt32(&refreshes), "a failed write must not enter the Running wait")
	assert.Less(t, elapsed, 1700*time.Millisecond, "the write request must stop at its own subdeadline")
	assert.Greater(t, time.Until(deadline), 200*time.Millisecond, "the caller must retain time to reconcile the unknown write")
}

func TestUnitAliCloudDBInstanceModifySecurityIpsWaitDeadlineCancelsInflightRefresh(t *testing.T) {
	var describes int32
	requestStarted := make(chan struct{})
	requestCancelled := make(chan struct{})
	var startedOnce sync.Once
	var cancelledOnce sync.Once
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "ModifySecurityIps":
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceAttribute":
			atomic.AddInt32(&describes, 1)
			startedOnce.Do(func() { close(requestStarted) })
			select {
			case <-r.Context().Done():
				cancelledOnce.Do(func() { close(requestCancelled) })
			case <-time.After(6 * time.Second):
				t.Error("the Running refresh did not observe its wait deadline")
				writeRdsParent(w, "Creating")
			}
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
			writeRdsError(t, w, http.StatusBadRequest, "UnexpectedAction")
		}
	})
	service := RdsService{client}
	const timeout = 6 * time.Second
	deadline := time.Now().Add(timeout)
	start := time.Now()
	result := make(chan error, 1)
	go func() {
		result <- service.modifyDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", "Cover", timeout)
	}()
	select {
	case <-requestStarted:
	case <-time.After(2500 * time.Millisecond):
		t.Fatal("the first Running refresh did not start after the SDK Delay")
	}
	select {
	case <-requestCancelled:
	case <-time.After(3500 * time.Millisecond):
		t.Fatal("the server did not observe cancellation of the in-flight Running refresh")
	}
	var err error
	select {
	case err = <-result:
	case <-time.After(time.Second):
		t.Fatal("the whitelist operation did not return after the server observed cancellation")
	}
	elapsed := time.Since(start)
	assert.Error(t, err)
	time.Sleep(100 * time.Millisecond)
	assert.Equal(t, int32(1), atomic.LoadInt32(&describes), "a cancelled refresh must not be retried")
	assert.Less(t, elapsed, 4500*time.Millisecond, "the wait must cancel its in-flight refresh at the subdeadline")
	assert.Greater(t, time.Until(deadline), 500*time.Millisecond, "the caller must retain time for read-back and compensation")
}

// dbInstanceStateRefreshFuncWithinDeadline is the lifecycle-scoped variant of
// RdsDBInstanceStateRefreshFunc. Every refresh spends only the budget that is
// left before deadline, so a persistent retryable error cannot open a new
// five-minute window inside a wait that already has less time than that. It
// lives in the test file because production waits use the context-scoped
// variant; only the deadline-bound unit tests exercise this spelling.
func (s *RdsService) dbInstanceStateRefreshFuncWithinDeadline(id string, failStates []string, deadline time.Time) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		budget, ok := remainingLifecycleBudget(deadline)
		if !ok {
			return nil, "", WrapError(fmt.Errorf("timeout budget is exhausted while waiting for DB instance %q", id))
		}
		object, err := s.DescribeDBInstanceWithTimeout(id, budget)
		if err != nil {
			if isDBInstanceAbsent(err) {
				// Only an instance-specific absence is read as "not found". The
				// generic 404 classifier also covers unrelated 404s such as
				// InvalidClusterKms or Request.NotFound, and swallowing those as
				// an empty state would hide the real error from the caller.
				return nil, "", nil
			}
			return nil, "", WrapError(err)
		}

		for _, failState := range failStates {
			if object["DBInstanceStatus"] == failState {
				return object, fmt.Sprint(object["DBInstanceStatus"]), WrapError(Error(FailedToReachTargetStatus, object["DBInstanceStatus"]))
			}
		}
		return object, fmt.Sprint(object["DBInstanceStatus"]), nil
	}
}

func TestUnitAliCloudDBInstanceStateRefreshWithinDeadlineExhausted(t *testing.T) {
	service := &RdsService{}
	refresh := service.dbInstanceStateRefreshFuncWithinDeadline("rm-test", []string{"Deleting"}, time.Now().Add(-time.Second))
	_, _, err := refresh()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
}

type fakeSecurityIpsReader struct {
	called bool
	got    time.Duration
}

func (f *fakeSecurityIpsReader) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	f.called = true
	f.got = timeout
	return []interface{}{map[string]interface{}{"DBInstanceIPArrayName": "default", "SecurityIPList": "10.0.0.1"}}, nil
}

func (f *fakeSecurityIpsReader) DescribeInstanceLinkedWhitelistTemplateWithTimeout(instanceId string, timeout time.Duration) (map[string]interface{}, error) {
	return map[string]interface{}{"Templates": []interface{}{}}, nil
}

func TestUnitAliCloudDBInstanceEntryReadUsesRemainingBudget(t *testing.T) {
	reader := &fakeSecurityIpsReader{}
	_, err := loadDBInstanceIpArraysWithinBudget(reader, "rm-test", 2*time.Second)
	assert.NoError(t, err)
	assert.True(t, reader.called)
	assert.Equal(t, 2*time.Second, reader.got)
}

func TestUnitAliCloudDBInstanceEntryReadBudgetExhausted(t *testing.T) {
	reader := &fakeSecurityIpsReader{}
	_, err := loadDBInstanceIpArraysWithinBudget(reader, "rm-test", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.False(t, reader.called, "an exhausted budget must abort before any read or write")
}

func TestUnitAliCloudDBInstanceNonemptyAttributesAreProtected(t *testing.T) {
	ipArrays := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "DBInstanceIPArrayAttribute": "", "SecurityIPList": "10.0.0.1"},
		map[string]interface{}{"DBInstanceIPArrayName": "hidden", "DBInstanceIPArrayAttribute": "hidden", "SecurityIPList": "100.64.0.0/10"},
		map[string]interface{}{"DBInstanceIPArrayName": "partner", "DBInstanceIPArrayAttribute": "future-owner", "SecurityIPList": "10.0.0.9"},
	}

	flattened := flattenDBInstanceIpArrays(ipArrays, "default")
	assert.Len(t, flattened, 1)
	assert.Equal(t, "office", flattened[0]["name"])

	err := validateManagedDBInstanceIpArrayAttributes(ipArrays, map[string]string{"partner": "10.0.0.8"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "future-owner")
	assert.Contains(t, err.Error(), "refusing")

	err = checkDBInstanceIpArraysOwnership(testDBInstanceIpArraySet(map[string]interface{}{"name": "hidden"}), nil, ipArrays, "default")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nonempty attribute")
}

func TestUnitAliCloudDBInstanceOwnershipKeysRoundTripSpecialCharacters(t *testing.T) {
	managed := map[string]string{
		"office.prod": "10.0.0.1",
		"office":      "10.0.0.2",
		"%":           "10.0.0.3",
		"#":           "10.0.0.4",
		"100%ready":   "10.0.0.5",
		"%25":         "10.0.0.6",
		"%23":         "10.0.0.7",
		"办公室":         "10.0.0.8",
	}
	encoded := encodeDBInstanceIpArraysManaged(managed)
	assert.Len(t, encoded, len(managed))
	for name := range managed {
		assert.NotContains(t, encoded, name)
		assert.Equal(t, managed[name], encoded[dbInstanceIpArraysManagedStateKey(name)])
	}
	encoded["office"] = "stale raw duplicate"
	encoded["v1:not-base64!"] = "must not be interpreted as an ownership key"
	assert.Equal(t, managed, dbInstanceIpArraysManaged(encoded))
}

func TestUnitAliCloudDBInstanceSecurityIpsResponseCompatibilityAndStrictParsing(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "missing_items", response: map[string]interface{}{}},
		{name: "missing_array", response: map[string]interface{}{"Items": map[string]interface{}{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := parseDBSecurityIpsResponse(tc.response, false)
			assert.Error(t, err)
			assert.Nil(t, actual)
			_, err = parseDBSecurityIpsResponse(tc.response, true)
			assert.Error(t, err)
		})
	}
	t.Run("empty_array", func(t *testing.T) {
		response := map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{}}}
		actual, err := parseDBSecurityIpsResponse(response, false)
		assert.NoError(t, err)
		assert.Empty(t, actual)
		_, err = parseDBSecurityIpsResponse(response, true)
		assert.Error(t, err)
	})
	for _, tc := range []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "malformed_items", response: map[string]interface{}{"Items": "invalid"}},
		{name: "malformed_array", response: map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": "invalid"}}},
		{name: "null_element", response: map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{nil}}}},
		{name: "non_object_element", response: map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{"invalid"}}}},
		{name: "missing_group_name", response: map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{map[string]interface{}{"SecurityIPList": "10.0.0.1"}}}}},
		{name: "invalid_ip_list", response: map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{map[string]interface{}{"DBInstanceIPArrayName": "office", "SecurityIPList": nil}}}}},
		{name: "invalid_attribute", response: map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{map[string]interface{}{"DBInstanceIPArrayName": "office", "SecurityIPList": "10.0.0.1", "DBInstanceIPArrayAttribute": nil}}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseDBSecurityIpsResponse(tc.response, false)
			assert.Error(t, err)
			_, err = parseDBSecurityIpsResponse(tc.response, true)
			assert.Error(t, err)
		})
	}
}

func TestUnitAliCloudDBInstanceGetSecurityIpsRejectsMissingCollection(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") != "DescribeDBInstanceIPArrayList" {
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{})
	})
	service := RdsService{client}
	ips, err := service.GetSecurityIps("rm-test", "default")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no Items object")
	assert.Nil(t, ips)
}

type fakeDBInstanceReadResult struct {
	object map[string]interface{}
	err    error
}

type fakeDBInstanceExistenceReader struct {
	responses []fakeDBInstanceReadResult
	calls     int
	budgets   []time.Duration
}

func (f *fakeDBInstanceExistenceReader) DescribeDBInstanceWithTimeout(id string, timeout time.Duration) (map[string]interface{}, error) {
	f.budgets = append(f.budgets, timeout)
	index := f.calls
	f.calls++
	if index < len(f.responses) {
		return f.responses[index].object, f.responses[index].err
	}
	return nil, dbInstanceNotFoundError(id)
}

func dbInstanceNotFoundError(id string) error {
	return WrapErrorf(errors.NewServerError(404, `{"Code":"InvalidDBInstanceName.NotFound","Message":"instance not found"}`, ""), NotFoundMsg, id, "request-id")
}

func fastDeleteWait(t *testing.T) {
	t.Helper()
	oldInterval := dbInstanceDeletePollInterval
	dbInstanceDeletePollInterval = time.Millisecond
	t.Cleanup(func() { dbInstanceDeletePollInterval = oldInterval })
}

func TestUnitAliCloudDBInstanceDeleteWaitSucceedsOnNotFound(t *testing.T) {
	fastDeleteWait(t)
	reader := &fakeDBInstanceExistenceReader{responses: []fakeDBInstanceReadResult{{err: dbInstanceNotFoundError("rm-test")}}}
	err := waitForDBInstanceDeleted(reader, "rm-test", time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, 1, reader.calls)
}

func TestUnitAliCloudDBInstanceDeleteWaitPollsWhileInstanceExists(t *testing.T) {
	fastDeleteWait(t)
	dbInstanceDeletePollInterval = 5 * time.Millisecond
	reader := &fakeDBInstanceExistenceReader{responses: []fakeDBInstanceReadResult{
		{object: map[string]interface{}{"DBInstanceStatus": "Deleting"}},
		{object: map[string]interface{}{"DBInstanceStatus": "Deleting"}},
		{err: dbInstanceNotFoundError("rm-test")},
	}}
	err := waitForDBInstanceDeleted(reader, "rm-test", time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, 3, reader.calls)
	for i := 1; i < len(reader.budgets); i++ {
		assert.Less(t, reader.budgets[i], reader.budgets[i-1])
	}
}

func TestUnitAliCloudDBInstanceDeleteWaitErrorPropagates(t *testing.T) {
	fastDeleteWait(t)
	reader := &fakeDBInstanceExistenceReader{responses: []fakeDBInstanceReadResult{
		{err: errors.NewServerError(403, `{"Code":"Forbidden.RAM","Message":"permission denied"}`, "")},
	}}
	err := waitForDBInstanceDeleted(reader, "rm-test", time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "permission denied")
	assert.Equal(t, 1, reader.calls)
}

func dbInstanceGenericNotFoundError(id string) error {
	return WrapErrorf(errors.NewServerError(404, `{"Code":"InvalidClusterKms","Message":"The specified cluster kms is not found."}`, ""), DefaultErrorMsg, id, "DescribeDBInstanceAttribute", AlibabaCloudSdkGoERROR)
}

func TestUnitAliCloudDBInstanceDeleteWaitPropagatesNonInstanceNotFound(t *testing.T) {
	fastDeleteWait(t)
	reader := &fakeDBInstanceExistenceReader{responses: []fakeDBInstanceReadResult{
		{err: dbInstanceGenericNotFoundError("rm-test")},
	}}
	err := waitForDBInstanceDeleted(reader, "rm-test", time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "InvalidClusterKms")
	assert.Equal(t, 1, reader.calls)
}

func TestUnitAliCloudDBInstanceAbsenceEvidence(t *testing.T) {
	instanceNotFound := dbInstanceNotFoundError("rm-test")
	emptyListNotFound := WrapErrorf(NotFoundErr("DBInstance", "rm-test"), NotFoundMsg, ProviderERROR)
	genericNotFound := dbInstanceGenericNotFoundError("rm-test")
	permissionDenied := errors.NewServerError(403, `{"Code":"Forbidden.RAM","Message":"permission denied"}`, "")
	assert.True(t, NotFoundError(genericNotFound))
	assert.True(t, isDBInstanceAbsent(instanceNotFound))
	assert.True(t, isDBInstanceAbsent(emptyListNotFound))
	assert.False(t, isDBInstanceAbsent(genericNotFound))
	assert.False(t, isDBInstanceAbsent(permissionDenied))
	assert.False(t, isDBInstanceAbsent(nil))
	assert.False(t, isDBInstanceAbsent(fmt.Errorf("plain error")))
}

func TestUnitAliCloudDBInstanceDeleteWaitBudgetExhausted(t *testing.T) {
	reader := &fakeDBInstanceExistenceReader{}
	err := waitForDBInstanceDeleted(reader, "rm-test", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "timeout while waiting")
	assert.Equal(t, 0, reader.calls)
}

type fakeSecurityIpsListReader struct {
	responses [][]interface{}
	errs      []error
	calls     int
}

func (f *fakeSecurityIpsListReader) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	index := f.calls
	f.calls++
	if index < len(f.errs) && f.errs[index] != nil {
		return nil, f.errs[index]
	}
	if index < len(f.responses) {
		return f.responses[index], nil
	}
	if len(f.responses) == 0 {
		return nil, nil
	}
	return f.responses[len(f.responses)-1], nil
}

func fastConfirmPolling(t *testing.T) {
	t.Helper()
	old := dbSecurityIpsConfirmPollInterval
	dbSecurityIpsConfirmPollInterval = time.Millisecond
	t.Cleanup(func() { dbSecurityIpsConfirmPollInterval = old })
}

func TestUnitAliCloudDBInstanceConfirmWriteRequiresReadBack(t *testing.T) {
	fastConfirmPolling(t)
	missing := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "SecurityIPList": "10.10.10.0/24"},
	}
	written := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "SecurityIPList": "10.10.12.0/24,10.10.10.0/24"},
	}
	reader := &fakeSecurityIpsListReader{responses: [][]interface{}{missing, written}}
	ips, err := confirmDBInstanceIpArrayWritten(reader, "rm-test", "office", "10.10.10.0/24,10.10.12.0/24", time.Now().Add(time.Minute))
	assert.NoError(t, err)
	assert.Equal(t, "10.10.10.0/24,10.10.12.0/24", ips)
	assert.Equal(t, 2, reader.calls, "a stale read must not advance ownership")
}

func TestUnitAliCloudDBInstanceConfirmWriteTimesOutWithoutReadBack(t *testing.T) {
	fastConfirmPolling(t)
	other := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "SecurityIPList": "10.10.99.0/24"},
	}
	reader := &fakeSecurityIpsListReader{responses: [][]interface{}{other}}
	_, err := confirmDBInstanceIpArrayWritten(reader, "rm-test", "office", "10.10.10.0/24", time.Now().Add(20*time.Millisecond))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "could not be read back")
}

func TestUnitAliCloudDBInstanceConfirmWritePropagatesReadError(t *testing.T) {
	fastConfirmPolling(t)
	readErr := fmt.Errorf("network unreachable")
	reader := &fakeSecurityIpsListReader{errs: []error{readErr}}
	_, err := confirmDBInstanceIpArrayWritten(reader, "rm-test", "office", "10.10.10.0/24", time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "network unreachable")
}

func cloneCtyObject(base map[string]cty.Value) map[string]cty.Value {
	result := make(map[string]cty.Value, len(base))
	for key, value := range base {
		result[key] = value
	}
	return result
}

func dbInstanceIpArraySetValue(setType cty.Type, groups map[string][]string) cty.Value {
	elementType := setType.ElementType()
	attributeTypes := elementType.AttributeTypes()
	values := make([]cty.Value, 0, len(groups))
	for name, ips := range groups {
		ipValues := make([]cty.Value, 0, len(ips))
		for _, ip := range ips {
			ipValues = append(ipValues, cty.StringVal(ip))
		}
		attributes := make(map[string]cty.Value, len(attributeTypes))
		for attribute, attributeType := range attributeTypes {
			attributes[attribute] = cty.NullVal(attributeType)
		}
		attributes["name"] = cty.StringVal(name)
		attributes["security_ips"] = cty.SetVal(ipValues)
		values = append(values, cty.ObjectVal(attributes))
	}
	if len(values) == 0 {
		return cty.SetValEmpty(elementType)
	}
	return cty.SetVal(values)
}

func mustMsgpackValue(t *testing.T, value cty.Value, valueType cty.Type) []byte {
	t.Helper()
	raw, err := msgpack.Marshal(value, valueType)
	if err != nil {
		t.Fatalf("marshal cty value: %s", err)
	}
	return raw
}

func diagnosticsHaveError(diagnostics []*tfprotov5.Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			return true
		}
	}
	return false
}

// TestUnitAliCloudDBInstanceApplyRefusalKeepsOwnershipRecord runs the real
// provider resource through the SDK gRPC ApplyResourceChange path. It proves
// two things at the protocol boundary:
//   - a failed apply still returns the wholly-known planned block set in state
//     (SDK normalizeNullValues picks the planned value for TypeSet);
//   - the computed ownership map keeps only the previously confirmed groups,
//     so recovery never deletes the phantom unmanaged group.
func TestUnitAliCloudDBInstanceApplyRefusalKeepsOwnershipRecord(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		if action != "DescribeDBInstanceIPArrayList" {
			t.Errorf("unexpected RDS action: %s", action)
			writeRdsHTTP400Error(t, w, "UnexpectedAction", "the ownership refusal must happen before any write")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
				ipArrayCloudGroup("office", "10.10.10.0/24"),
				ipArrayCloudGroup("external", "10.0.0.6"),
			}},
		}); err != nil {
			t.Error(err)
		}
	})

	res := resourceAliCloudDBInstance()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	base := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		base[name] = cty.NullVal(attributeType)
	}
	base["id"] = cty.StringVal("rm-test")
	base["engine"] = cty.StringVal("MySQL")
	base["engine_version"] = cty.StringVal("8.0")
	base["instance_type"] = cty.StringVal("rds.mysql.s2.large")
	base["instance_storage"] = cty.NumberIntVal(20)

	prior := cloneCtyObject(base)
	prior["db_instance_ip_arrays"] = dbInstanceIpArraySetValue(attributeTypes["db_instance_ip_arrays"], map[string][]string{
		"office": {"10.10.10.0/24"},
	})
	prior["db_instance_ip_arrays_managed"] = cty.MapVal(map[string]cty.Value{
		dbInstanceIpArraysManagedStateKey("office"): cty.StringVal("10.10.10.0/24"),
	})

	planned := cloneCtyObject(base)
	planned["db_instance_ip_arrays"] = dbInstanceIpArraySetValue(attributeTypes["db_instance_ip_arrays"], map[string][]string{
		"office":   {"10.10.10.0/24"},
		"external": {"10.0.0.6"},
	})
	planned["db_instance_ip_arrays_managed"] = cty.UnknownVal(attributeTypes["db_instance_ip_arrays_managed"])

	config := cloneCtyObject(base)
	config["db_instance_ip_arrays"] = planned["db_instance_ip_arrays"]

	priorValue := cty.ObjectVal(prior)
	plannedValue := cty.ObjectVal(planned)
	configValue := cty.ObjectVal(config)

	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_db_instance",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, priorValue, valueType)},
		PlannedState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, plannedValue, valueType)},
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configValue, valueType)},
	})
	require.NoError(t, err)
	require.True(t, diagnosticsHaveError(response.Diagnostics), "the refusal must surface an error diagnostic")
	require.NotNil(t, response.NewState)
	assert.Equal(t, []string{"DescribeDBInstanceIPArrayList"}, actions, "the real Update must refuse the unmanaged group before any write")

	newValue, err := msgpack.Unmarshal(response.NewState.MsgPack, valueType)
	require.NoError(t, err)

	arrays := newValue.GetAttr("db_instance_ip_arrays")
	assert.Equal(t, 2, arrays.LengthInt(), "the planned block set is expected to reach state")
	plannedNames := make(map[string]bool, arrays.LengthInt())
	for _, item := range arrays.AsValueSlice() {
		plannedNames[item.GetAttr("name").AsString()] = true
	}
	assert.True(t, plannedNames["external"])

	managed := newValue.GetAttr("db_instance_ip_arrays_managed")
	require.False(t, managed.IsNull())
	require.Equal(t, 1, managed.LengthInt(), "only confirmed groups may be recorded as managed")
	assert.Equal(t, "10.10.10.0/24", managed.Index(cty.StringVal(dbInstanceIpArraysManagedStateKey("office"))).AsString())

	// Recovery after restoring the previous configuration: the ownership record
	// produces no removal for the phantom external group.
	restored := map[string]map[string]interface{}{"office": {"name": "office"}}
	assert.Empty(t, removedDBInstanceIpArrayNames(map[string]string{"office": "10.10.10.0/24"}, restored))
}

func TestUnitAliCloudDBInstanceIncompleteDescribeDoesNotRevokeOwnership(t *testing.T) {
	defaultGroup := []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}
	complete := []interface{}{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("office", "10.10.10.0/24")}
	managed := map[string]string{"office": "10.10.10.0/24"}
	assert.True(t, dbInstanceIpArraysResponseIncomplete(defaultGroup, managed))
	assert.False(t, dbInstanceIpArraysResponseIncomplete(complete, managed))
	assert.True(t, dbInstanceIpArraysResponseIncomplete(nil, managed))
	assert.True(t, dbInstanceIpArraysResponseIncomplete(nil, nil), "an empty response is never trusted")
}

func TestUnitAliCloudDBInstanceReadRequiresConsistentExternalDeletion(t *testing.T) {
	defaultGroup := []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}
	complete := []interface{}{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("office", "10.10.10.0/24")}
	managed := map[string]string{"office": "10.10.10.0/24"}

	t.Run("consistent absence is external deletion", func(t *testing.T) {
		reader := &fakeIpArrayWriteService{describes: [][]interface{}{defaultGroup, defaultGroup}}
		actual, err := readDBInstanceIpArraysForState(reader, "rm-test", managed, time.Minute)
		assert.NoError(t, err)
		assert.Equal(t, defaultGroup, actual)
		assert.Len(t, reader.describeBudgets, 2)
	})

	t.Run("complete second read is authoritative", func(t *testing.T) {
		reader := &fakeIpArrayWriteService{describes: [][]interface{}{defaultGroup, complete}}
		actual, err := readDBInstanceIpArraysForState(reader, "rm-test", managed, time.Minute)
		assert.NoError(t, err)
		assert.Equal(t, complete, actual)
		assert.Len(t, reader.describeBudgets, 2)
	})

	t.Run("changing responses preserve state", func(t *testing.T) {
		changedDefault := []interface{}{ipArrayCloudGroup("default", "10.0.0.2")}
		reader := &fakeIpArrayWriteService{describes: [][]interface{}{defaultGroup, changedDefault}}
		actual, err := readDBInstanceIpArraysForState(reader, "rm-test", managed, time.Minute)
		assert.Error(t, err)
		assert.Nil(t, actual)
		assert.Contains(t, err.Error(), "preserving the previous state")
		assert.Len(t, reader.describeBudgets, 2)
	})
}

func TestUnitAliCloudDBInstanceOwnershipRefusesLegacyGroupNameAtApply(t *testing.T) {
	// The legacy group name can be unknown at plan time, so the apply-time
	// check must refuse it using the value that is known at apply.
	api := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "legacygrp", "SecurityIPList": "10.0.0.9"},
	}
	err := checkDBInstanceIpArraysOwnership(
		testDBInstanceIpArraySet(map[string]interface{}{"name": "legacygrp"}),
		map[string]string{"legacygrp": "10.0.0.9"},
		api,
		"legacygrp",
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "reserved")
}

type fakeIpArrayWriteCompensator struct {
	modifyCalls              [][2]string
	deleteCalls              [][2]string
	modifyErr                error
	deleteErr                error
	deleteUnconfirmed        bool
	deleteAbsentDespiteError bool
	describes                [][]interface{}
	describeErrs             []error
	describeCalls            int
}

func (f *fakeIpArrayWriteCompensator) ModifyDBSecurityIpsGroup(instanceId, groupName, ips string, timeout time.Duration) error {
	f.modifyCalls = append(f.modifyCalls, [2]string{groupName, ips})
	return f.modifyErr
}

func (f *fakeIpArrayWriteCompensator) DeleteDBSecurityIpsGroup(instanceId, groupName, currentIps string, timeout time.Duration) (bool, error) {
	f.deleteCalls = append(f.deleteCalls, [2]string{groupName, currentIps})
	if f.deleteErr != nil {
		return f.deleteAbsentDespiteError, f.deleteErr
	}
	return !f.deleteUnconfirmed, nil
}

func (f *fakeIpArrayWriteCompensator) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	index := f.describeCalls
	f.describeCalls++
	if index < len(f.describeErrs) && f.describeErrs[index] != nil {
		return nil, f.describeErrs[index]
	}
	if index < len(f.describes) {
		return f.describes[index], nil
	}
	if len(f.describes) > 0 {
		return f.describes[len(f.describes)-1], nil
	}
	if len(f.modifyCalls) > 0 {
		last := f.modifyCalls[len(f.modifyCalls)-1]
		return []interface{}{ipArrayCloudGroup(last[0], last[1])}, nil
	}
	return []interface{}{
		ipArrayCloudGroup("default", "10.0.0.1"),
		ipArrayCloudGroup("office", "10.0.0.2"),
		ipArrayCloudGroup("newgrp", "10.0.0.2"),
	}, nil
}

func testIpArrayCompensationResource(t *testing.T) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{
		"engine":           "MySQL",
		"engine_version":   "8.0",
		"instance_type":    "rds.mysql.s2.large",
		"instance_storage": 20,
	})
	d.SetId("rm-test")
	return d
}

func TestUnitAliCloudDBInstanceCompensateRestoresPreviousContent(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{}
	cause := fmt.Errorf("whitelist group %q was written but could not be read back", "office")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "10.0.0.1", true, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "could not be read back")
	assert.Equal(t, [][2]string{{"office", "10.0.0.1"}}, compensator.modifyCalls)
	assert.Empty(t, compensator.deleteCalls)
}

func TestUnitAliCloudDBInstanceCompensateKeepsExistingGroupWithoutRecordedIps(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{}
	cause := fmt.Errorf("read back failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "", true, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Equal(t, cause, err, "the original error must be returned")
	assert.Empty(t, compensator.modifyCalls, "an existing group without recorded addresses must not be rewritten")
	assert.Empty(t, compensator.deleteCalls, "a pre-existing group must never be deleted by compensation")
}

func TestUnitAliCloudDBInstanceCompensateRemovesNewGroup(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{}
	cause := fmt.Errorf("whitelist group %q was written but could not be read back", "newgrp")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "newgrp", "", false, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Error(t, err)
	assert.Empty(t, compensator.modifyCalls)
	assert.Equal(t, [][2]string{{"newgrp", "10.0.0.2"}}, compensator.deleteCalls)
}

func TestUnitAliCloudDBInstanceCompensateDoesNotWriteProtectedGroups(t *testing.T) {
	for _, tc := range []struct {
		name          string
		group         string
		existedBefore bool
	}{
		{name: "restore existing", group: "office", existedBefore: true},
		{name: "remove new", group: "newgrp", existedBefore: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testIpArrayCompensationResource(t)
			protected := ipArrayCloudGroup(tc.group, "10.0.0.2")
			protected["DBInstanceIPArrayAttribute"] = "hidden"
			compensator := &fakeIpArrayWriteCompensator{describes: [][]interface{}{{protected}}}
			cause := fmt.Errorf("original write failed")

			err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, tc.group, "10.0.0.1", tc.existedBefore, "10.0.0.2", time.Now().Add(time.Minute), cause)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "original write failed")
			assert.Contains(t, err.Error(), "nonempty attribute")
			assert.Empty(t, compensator.modifyCalls)
			assert.Empty(t, compensator.deleteCalls)
		})
	}
}

func TestUnitAliCloudDBInstanceCompensateRefusesMissingExistingGroup(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{
		describes: [][]interface{}{{ipArrayCloudGroup("default", "10.0.0.1")}},
	}
	cause := fmt.Errorf("original write failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "10.0.0.1", true, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "original write failed")
	assert.Contains(t, err.Error(), "does not contain group")
	assert.Empty(t, compensator.modifyCalls)
	assert.Empty(t, compensator.deleteCalls)
}

func TestUnitAliCloudDBInstanceRollbackRefusesMissingGroupInNonemptyResponse(t *testing.T) {
	for _, tc := range []struct {
		name          string
		managedBefore map[string]string
		beforeIps     map[string]string
		confirmed     map[string]string
		deleted       map[string]string
		wantCheck     string
	}{
		{
			name:          "remove newly created group",
			managedBefore: map[string]string{},
			beforeIps:     map[string]string{},
			confirmed:     map[string]string{"newgrp": "10.0.0.2"},
			deleted:       map[string]string{},
			wantCheck:     "pre-removal check",
		},
		{
			name:          "restore changed existing group",
			managedBefore: map[string]string{"office": "10.0.0.1"},
			beforeIps:     map[string]string{"office": "10.0.0.1"},
			confirmed:     map[string]string{"office": "10.0.0.2"},
			deleted:       map[string]string{},
			wantCheck:     "pre-restoration check",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testIpArrayCompensationResource(t)
			svc := &fakeIpArrayWriteService{
				describes: [][]interface{}{{ipArrayCloudGroup("default", "10.0.0.1")}},
			}
			cause := fmt.Errorf("original apply failure")
			err := rollbackNewDBInstanceIpArrays(d, svc, tc.managedBefore, tc.beforeIps, tc.confirmed, tc.deleted, time.Now().Add(time.Minute), cause)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "original apply failure")
			assert.Contains(t, err.Error(), tc.wantCheck)
			assert.Contains(t, err.Error(), "does not contain group")
			assert.Empty(t, svc.modifyCalls)
			assert.Empty(t, svc.deleteCalls)
		})
	}
}

func TestUnitAliCloudDBInstanceRollbackRecreatesConfirmedDeletedGroup(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayCompensationResource(t)
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("office", "10.0.0.1")},
		},
	}
	cause := fmt.Errorf("original apply failure")
	err := rollbackNewDBInstanceIpArrays(
		d,
		svc,
		map[string]string{"office": "10.0.0.1"},
		map[string]string{"office": "10.0.0.1"},
		map[string]string{},
		map[string]string{"office": "10.0.0.1"},
		time.Now().Add(time.Minute),
		cause,
	)
	assert.Equal(t, cause, err)
	assert.Equal(t, []ipArrayWriteCall{{name: "office", ips: "10.0.0.1"}}, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

func TestUnitAliCloudDBInstanceCompensateKeepsOriginalErrorWhenRollbackFails(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{
		modifyErr:    fmt.Errorf("rollback denied"),
		describeErrs: []error{nil, fmt.Errorf("read-back denied")},
	}
	cause := fmt.Errorf("whitelist group %q was written but could not be read back", "office")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "10.0.0.1", true, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "could not be read back")
	assert.Contains(t, err.Error(), "rollback denied")
	assert.Contains(t, err.Error(), "read-back denied")
}

func TestUnitAliCloudDBInstanceCompensateRestorationConfirmedDespiteWriteError(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{modifyErr: fmt.Errorf("response lost after restore")}
	cause := fmt.Errorf("original write failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "10.0.0.1", true, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Equal(t, cause, err, "confirmed restoration returns only the original cause")
}

func TestUnitAliCloudDBInstanceCompensateRestorationContentNotConfirmed(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{
		describes: [][]interface{}{{ipArrayCloudGroup("office", "10.0.0.2")}},
	}
	cause := fmt.Errorf("original write failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "10.0.0.1", true, "10.0.0.2", time.Now().Add(20*time.Millisecond), cause)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "original write failed")
	assert.Contains(t, err.Error(), "read-back error")
	assert.Contains(t, err.Error(), "outside Terraform")
}

func TestUnitAliCloudDBInstanceCompensateNewGroupAbsenceNotConfirmed(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{
		deleteErr:         fmt.Errorf("delete response lost"),
		deleteUnconfirmed: true,
	}
	cause := fmt.Errorf("original write failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "newgrp", "", false, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "original write failed")
	assert.Contains(t, err.Error(), "delete response lost")
	assert.Contains(t, err.Error(), "did not confirm absence")
}

func TestUnitAliCloudDBInstanceCompensateNewGroupAbsenceConfirmedDespiteWriteError(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{
		deleteErr:                fmt.Errorf("delete response lost"),
		deleteAbsentDespiteError: true,
	}
	cause := fmt.Errorf("original write failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "newgrp", "", false, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Equal(t, cause, err, "confirmed absence returns only the original cause")
}

func TestUnitAliCloudDBInstanceCompensateBudgetExhausted(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{}
	cause := fmt.Errorf("read back failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "10.0.0.1", true, "10.0.0.2", time.Now().Add(-time.Second), cause)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read back failed")
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.Empty(t, compensator.modifyCalls)
	assert.Empty(t, compensator.deleteCalls)
}

type ipArrayWriteCall struct {
	name string
	ips  string
}

// fakeIpArrayWriteService records every cloud call the whitelist update makes
// and returns scripted responses, so the write/wait-failure/reconciliation
// flow can be exercised without cloud access.
type fakeIpArrayWriteService struct {
	describes          [][]interface{}
	describeErrs       []error
	describeBudgets    []time.Duration
	templateDelay      time.Duration
	linkedTemplates    []interface{}
	linkedErr          error
	linkedCalls        int
	operationDeadlines []time.Time
	modifyCalls        []ipArrayWriteCall
	modifyBudgets      []time.Duration
	modifyErrs         []error
	deleteCalls        []ipArrayWriteCall
	deleteBudgets      []time.Duration
	deleteErrs         []error
	deleteAbsence      []bool
}

func (f *fakeIpArrayWriteService) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	f.describeBudgets = append(f.describeBudgets, timeout)
	f.operationDeadlines = append(f.operationDeadlines, time.Now().Add(timeout))
	index := len(f.describeBudgets) - 1
	if index < len(f.describeErrs) && f.describeErrs[index] != nil {
		return nil, f.describeErrs[index]
	}
	if index < len(f.describes) {
		return f.describes[index], nil
	}
	if len(f.describes) == 0 {
		return nil, nil
	}
	return f.describes[len(f.describes)-1], nil
}

func (f *fakeIpArrayWriteService) DescribeDBSecurityIpsWithContext(ctx context.Context, instanceId string, timeout time.Duration) ([]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return f.DescribeDBSecurityIpsWithTimeout(instanceId, timeout)
}

func (f *fakeIpArrayWriteService) DescribeInstanceLinkedWhitelistTemplateWithTimeout(instanceId string, timeout time.Duration) (map[string]interface{}, error) {
	f.linkedCalls++
	f.operationDeadlines = append(f.operationDeadlines, time.Now().Add(timeout))
	time.Sleep(f.templateDelay)
	if f.linkedErr != nil {
		return nil, f.linkedErr
	}
	templates := f.linkedTemplates
	if templates == nil {
		templates = []interface{}{}
	}
	return map[string]interface{}{"Templates": templates}, nil
}

func (f *fakeIpArrayWriteService) ModifyDBSecurityIpsGroup(instanceId, groupName, ips string, timeout time.Duration) error {
	f.modifyCalls = append(f.modifyCalls, ipArrayWriteCall{name: groupName, ips: ips})
	f.modifyBudgets = append(f.modifyBudgets, timeout)
	f.operationDeadlines = append(f.operationDeadlines, time.Now().Add(timeout))
	index := len(f.modifyCalls) - 1
	if index < len(f.modifyErrs) {
		return f.modifyErrs[index]
	}
	return nil
}

func (f *fakeIpArrayWriteService) DeleteDBSecurityIpsGroup(instanceId, groupName, currentIps string, timeout time.Duration) (bool, error) {
	f.deleteCalls = append(f.deleteCalls, ipArrayWriteCall{name: groupName, ips: currentIps})
	f.deleteBudgets = append(f.deleteBudgets, timeout)
	index := len(f.deleteCalls) - 1
	var err error
	if index < len(f.deleteErrs) {
		err = f.deleteErrs[index]
	}
	absent := err == nil
	if index < len(f.deleteAbsence) {
		absent = f.deleteAbsence[index]
	}
	return absent, err
}

func ipArrayCloudGroup(name, ips string) map[string]interface{} {
	return map[string]interface{}{
		"DBInstanceIPArrayName":      name,
		"SecurityIPList":             ips,
		"DBInstanceIPArrayAttribute": "",
	}
}

func ipArrayConfigGroup(name string, ips ...string) map[string]interface{} {
	values := make([]interface{}, 0, len(ips))
	for _, ip := range ips {
		values = append(values, ip)
	}
	return map[string]interface{}{"name": name, "security_ips": values}
}

func testIpArrayUpdateResource(t *testing.T, groups []interface{}, managed map[string]string) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{
		"engine":                "MySQL",
		"engine_version":        "8.0",
		"instance_type":         "rds.mysql.s2.large",
		"instance_storage":      20,
		"db_instance_ip_arrays": groups,
	})
	d.SetId("rm-test")
	if managed != nil {
		if err := setDBInstanceIpArraysManaged(d, managed); err != nil {
			t.Fatalf("seed ownership record: %s", err)
		}
	}
	return d
}

// A failed apply records the prior state, so a new group is removed and a
// previously managed group whose changed addresses were confirmed is restored.
// The original error is still returned.
func TestUnitAliCloudDBInstanceFailedApplyRollsBackNewGroup(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.11.0/24"),
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24"), ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24"), ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		modifyErrs: []error{nil, fmt.Errorf("timeout while waiting for state to become 'Running'"), nil},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Running")

	managed := dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed"))
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, managed, "a failed apply must keep the prior ownership record")
	assert.Equal(t, []ipArrayWriteCall{{name: "office2", ips: "10.10.20.0/24"}}, svc.deleteCalls, "rollback must pass the confirmed addresses so the Delete fallback can run")
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office", ips: "10.10.11.0/24"},
		{name: "office2", ips: "10.10.20.0/24"},
		{name: "office", ips: "10.10.10.0/24"},
	}, svc.modifyCalls, "the confirmed change to the existing managed group must also be restored")
}

func TestUnitAliCloudDBInstanceFailedApplyRestoresRemovedGroupFromCloudBefore(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	assert.NoError(t, d.Set("db_instance_ip_arrays_managed", map[string]string{"office": "10.10.10.0/24"}), "seed the raw ownership representation written by the previous provider")

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'"), nil},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Running")
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office", ips: "10.10.11.0/24"},
		{name: "office2", ips: "10.10.20.0/24"},
	}, svc.deleteCalls)
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office2", ips: "10.10.20.0/24"},
		{name: "office", ips: "10.10.11.0/24"},
	}, svc.modifyCalls, "a deleted managed group must be recreated with its actual pre-apply cloud addresses instead of stale ownership")
}

func TestUnitAliCloudDBInstanceDeleteErrorConfirmedAbsentRestoresOldGroup(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		deleteErrs:    []error{fmt.Errorf("delete response lost")},
		deleteAbsence: []bool{true},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "delete response lost")
	assert.Equal(t, []ipArrayWriteCall{{name: "office", ips: "10.10.10.0/24"}}, svc.modifyCalls, "a confirmed deleted managed group must be recreated and read back")
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
}

func TestUnitAliCloudDBInstanceDeleteErrorUnconfirmedRestoresCloudBefore(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.10.12.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
		},
		deleteErrs:    []error{fmt.Errorf("read-back failed")},
		deleteAbsence: []bool{false},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read-back failed")
	assert.Equal(t, []ipArrayWriteCall{{name: "office", ips: "10.10.11.0/24"}}, svc.modifyCalls, "an authoritative read after the delete error must restore the actual pre-apply cloud addresses, not stale ownership or changed content")
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
}

func TestUnitAliCloudDBInstanceDeleteErrorMissingGroupIsNotRecreated(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
		},
		deleteErrs:    []error{fmt.Errorf("delete response lost")},
		deleteAbsence: []bool{false},
	}
	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "does not contain previously managed group")
	assert.Contains(t, err.Error(), "removal outcome is unknown")
	assert.Empty(t, svc.modifyCalls, "an incomplete response must not trigger recreation")
}

func TestUnitAliCloudDBInstanceDeleteErrorProtectedGroupIsNotRestored(t *testing.T) {
	d := testIpArrayUpdateResource(t, nil, map[string]string{"office": "10.10.10.0/24"})
	protected := ipArrayCloudGroup("office", "10.10.12.0/24")
	protected["DBInstanceIPArrayAttribute"] = "hidden"
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{protected},
		},
		deleteErrs:    []error{fmt.Errorf("delete response lost")},
		deleteAbsence: []bool{false},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nonempty attribute")
	assert.Empty(t, svc.modifyCalls, "a group that acquired a protected attribute must not be restored even when ownership is stale")
	assert.Empty(t, svc.deleteCalls[1:], "a protected group must not be deleted again during rollback")
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
}

func TestUnitAliCloudDBInstanceGeneralRollbackDoesNotWriteProtectedGroups(t *testing.T) {
	for _, tc := range []struct {
		name          string
		managedBefore map[string]string
		confirmed     map[string]string
		group         string
	}{
		{
			name:          "existing group restoration",
			managedBefore: map[string]string{"office": "10.10.10.0/24"},
			confirmed:     map[string]string{"office": "10.10.20.0/24"},
			group:         "office",
		},
		{
			name:      "created group cleanup",
			confirmed: map[string]string{"partner": "10.10.20.0/24"},
			group:     "partner",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testIpArrayUpdateResource(t, nil, nil)
			protected := ipArrayCloudGroup(tc.group, "10.10.20.0/24")
			protected["DBInstanceIPArrayAttribute"] = "template"
			svc := &fakeIpArrayWriteService{describes: [][]interface{}{{protected}}}
			cause := fmt.Errorf("original apply failure")

			err := rollbackNewDBInstanceIpArrays(d, svc, tc.managedBefore, map[string]string{}, tc.confirmed, map[string]string{}, time.Now().Add(time.Minute), cause)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "original apply failure")
			assert.Contains(t, err.Error(), "nonempty attribute")
			assert.Empty(t, svc.modifyCalls)
			assert.Empty(t, svc.deleteCalls)
		})
	}
}

// When the read-back cannot tell whether the write was applied, nothing may be
// claimed or deleted on the strength of the planned value; the error must say
// that the group needs an outside check.
func TestUnitAliCloudDBInstanceUnresolvedWriteIsNotClaimed(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, nil)

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
		},
		describeErrs: []error{nil, nil, fmt.Errorf("network unreachable")},
		modifyErrs:   []error{fmt.Errorf("connection reset by peer")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "connection reset by peer")
	assert.Contains(t, err.Error(), "must be checked outside Terraform")

	managed := dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed"))
	assert.Empty(t, managed, "an unresolved write must not be claimed")
	assert.Empty(t, svc.deleteCalls, "an unresolved write must not be removed")
}

// A rejected write (permission error) leaves the group absent; the original
// error is returned unchanged and nothing is claimed.
func TestUnitAliCloudDBInstanceRejectedWriteKeepsOriginalError(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, nil)

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
		},
		modifyErrs: []error{fmt.Errorf("Forbidden.RAM: you are not authorized to perform this operation")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Forbidden.RAM")
	assert.NotContains(t, err.Error(), "unknown")
	assert.NotContains(t, err.Error(), "outside Terraform")
	assert.Empty(t, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Empty(t, svc.deleteCalls)
}

// If a write for a new group leaves unexpected content, the group this update
// created is removed instead of becoming an unowned orphan.
func TestUnitAliCloudDBInstanceUnexpectedNewGroupIsRemoved(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("newgrp", "10.10.20.0/24"),
	}, nil)

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("newgrp", "10.99.99.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Empty(t, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Equal(t, []ipArrayWriteCall{{name: "newgrp", ips: "10.99.99.0/24"}}, svc.deleteCalls)
}

// If a managed group is left with unexpected content, its previous content is
// restored and the ownership record is kept unchanged.
func TestUnitAliCloudDBInstanceUnexpectedExistingGroupRestoresCloudBefore(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.99.99.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office", ips: "10.10.20.0/24"},
		{name: "office", ips: "10.10.11.0/24"},
	}, svc.modifyCalls, "rollback must restore the actual pre-apply cloud content instead of the stale ownership value")
}

func TestUnitAliCloudDBInstanceDeleteErrorUnconfirmedMissingDuringRestoreIsNotRecreated(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.12.0/24")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
		},
		deleteErrs:    []error{fmt.Errorf("delete response lost")},
		deleteAbsence: []bool{false},
	}
	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "pre-restoration check")
	assert.Contains(t, err.Error(), "does not contain group")
	assert.Empty(t, svc.modifyCalls, "an unconfirmed deletion must not authorize recreation after a later incomplete response")
	assert.Len(t, svc.deleteCalls, 1)
}

func TestUnitAliCloudDBInstancePrecheckSecondReadRejectsUnmanagedGroup(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("office", "10.0.0.2")},
		},
	}
	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not managed by this resource")
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

func TestUnitAliCloudDBInstanceWriteErrorSecondReadConfirmsDesiredGroup(t *testing.T) {
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("newgrp", "10.10.20.0/24")},
		},
	}
	cause := fmt.Errorf("write response lost")
	confirmed, written, err := resolveDBInstanceIpArrayWrite(svc, "rm-test", "newgrp", "10.10.20.0/24", "", false, time.Now().Add(time.Minute), cause)
	assert.Equal(t, cause, err)
	assert.True(t, written)
	assert.Equal(t, "10.10.20.0/24", confirmed)
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

// The apply-time ownership precheck reads with the caller's remaining budget,
// never with a fresh five-minute window.
func TestUnitAliCloudDBInstancePrecheckUsesRemainingBudget(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	reader := &fakeSecurityIpsReader{}
	deadline := time.Now().Add(90 * time.Second)

	err := precheckDBInstanceIpArraysOwnershipWithReader(reader, d, deadline)
	assert.NoError(t, err)
	assert.True(t, reader.called)
	assert.LessOrEqual(t, reader.got, 90*time.Second)
	assert.Greater(t, reader.got, 80*time.Second)
}

func TestUnitAliCloudDBInstancePrecheckBudgetExhaustedIssuesNoRead(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	reader := &fakeSecurityIpsReader{}

	err := precheckDBInstanceIpArraysOwnershipWithReader(reader, d, time.Now().Add(-time.Second))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.False(t, reader.called, "an exhausted budget must abort before any read")
}

// The precheck and the whitelist writes must share one deadline: the write can
// only receive what is left of the caller's budget, never a rebuilt full update
// timeout.
func TestUnitAliCloudDBInstanceWritesShareTheCallerDeadline(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		templateDelay: 20 * time.Millisecond,
	}

	initial := 2 * time.Second
	deadline := time.Now().Add(initial)
	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, deadline)
	assert.NoError(t, err)
	err = modifyDBInstanceIpArraysWithService(d, svc, deadline)
	assert.NoError(t, err)

	assert.GreaterOrEqual(t, len(svc.describeBudgets), 2)
	assert.GreaterOrEqual(t, len(svc.modifyBudgets), 1)
	assert.GreaterOrEqual(t, len(svc.operationDeadlines), 4)
	for _, observed := range svc.operationDeadlines {
		assert.WithinDuration(t, deadline, observed, time.Millisecond, "every phase must retain the caller's absolute deadline")
	}
}

func TestUnitAliCloudDBInstanceLinkedTemplatePrecheckRejectsBeforeWrites(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{
		describes:       [][]interface{}{{ipArrayCloudGroup("default", "10.0.0.1")}},
		linkedTemplates: []interface{}{map[string]interface{}{"TemplateId": 1}},
	}

	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "external whitelist template")
	assert.Equal(t, 1, svc.linkedCalls)
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

func TestUnitAliCloudDBInstanceFinalRemovalRunsLinkedTemplatePrecheck(t *testing.T) {
	d := testIpArrayUpdateResource(t, nil, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes:       [][]interface{}{{ipArrayCloudGroup("office", "10.10.10.0/24")}},
		linkedTemplates: []interface{}{map[string]interface{}{"TemplateId": 1}},
	}

	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "external whitelist template")
	assert.Equal(t, 1, svc.linkedCalls)
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

func TestUnitAliCloudDBInstanceLinkedTemplatePrecheckCancelsInFlightRead(t *testing.T) {
	var calls int32
	requestCancelled := make(chan struct{})
	release := make(chan struct{})
	var cancelledOnce sync.Once
	defer close(release)
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		if action != "DescribeInstanceLinkedWhitelistTemplate" {
			t.Errorf("the timed-out linked-template precheck must not issue another operation: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		atomic.AddInt32(&calls, 1)
		select {
		case <-r.Context().Done():
			cancelledOnce.Do(func() { close(requestCancelled) })
		case <-release:
		case <-time.After(3 * time.Second):
		}
	})
	service := &RdsService{client}

	start := time.Now()
	_, err := service.DescribeInstanceLinkedWhitelistTemplateWithTimeout("rm-test", time.Second)
	assert.Error(t, err)
	assert.Less(t, time.Since(start), 5*time.Second, "the in-flight template request must stop at the shared deadline")
	select {
	case <-requestCancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the template HTTP request did not observe its deadline")
	}
	time.Sleep(100 * time.Millisecond)
	assert.Equal(t, int32(1), atomic.LoadInt32(&calls), "a timed-out request must not be retried")
}

func TestUnitAliCloudDBInstanceLinkedTemplateReadRetriesWithinDeadline(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if action := r.Form.Get("Action"); action != "DescribeInstanceLinkedWhitelistTemplate" {
			t.Errorf("unexpected action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if atomic.AddInt32(&calls, 1) == 1 {
			writeRdsError(t, w, 500, "ServiceUnavailable")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Data": map[string]interface{}{"Templates": []interface{}{map[string]interface{}{"TemplateId": 1, "TemplateName": "tmpl"}}},
		}); err != nil {
			t.Error(err)
		}
	})
	service := &RdsService{client}
	linked, err := service.DescribeInstanceLinkedWhitelistTemplateWithTimeout("rm-test", 10*time.Second)
	if assert.NoError(t, err) {
		assert.Len(t, linked["Templates"], 1)
		assert.Equal(t, []int{1}, linked["TemplateIds"])
	}
	assert.Equal(t, int32(2), atomic.LoadInt32(&calls), "a transient failure must retain its retry within the deadline")
}

// A cancelled plan issues no ownership read.
func TestUnitAliCloudDBInstancePlanOwnershipReadHonorsCancellation(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		writeRdsError(t, w, 500, "ServiceUnavailable")
	})
	reader := &RdsService{client}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := describeDBSecurityIpsWithinContext(ctx, reader, "rm-test", time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cancelled")
	assert.Equal(t, int32(0), atomic.LoadInt32(&calls), "a cancelled plan must not read the cloud")
}

// An empty group list is an incomplete response, not proof that a rejected
// write changed nothing, so the outcome stays unknown for a new group too.
func TestUnitAliCloudDBInstanceEmptyGroupListLeavesOutcomeUnknown(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("newgrp", "10.10.20.0/24"),
	}, nil)

	svc := &fakeIpArrayWriteService{
		describes:  [][]interface{}{{ipArrayCloudGroup("default", "10.0.0.1")}, {ipArrayCloudGroup("default", "10.0.0.1")}, {}},
		modifyErrs: []error{fmt.Errorf("Forbidden.RAM: you are not authorized to perform this operation")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Forbidden.RAM")
	assert.Contains(t, err.Error(), "must be checked outside Terraform")
	assert.Empty(t, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Empty(t, svc.deleteCalls, "an unknown outcome must not delete anything")
}

// A failed write that left the previous content untouched claims nothing and
// rewrites nothing.
func TestUnitAliCloudDBInstanceFailedWriteWithUnchangedContentDoesNotCompensate(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Equal(t, []ipArrayWriteCall{{name: "office", ips: "10.10.20.0/24"}}, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
}

type blockingSecurityIpsReader struct {
	started   chan struct{}
	release   chan struct{}
	cancelled chan struct{}
}

func (b *blockingSecurityIpsReader) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	close(b.started)
	<-b.release
	return []interface{}{}, nil
}

// DescribeDBSecurityIpsWithContext stops as soon as the plan is cancelled, so
// the read no longer keeps running after the caller returned.
func (b *blockingSecurityIpsReader) DescribeDBSecurityIpsWithContext(ctx context.Context, instanceId string, timeout time.Duration) ([]interface{}, error) {
	close(b.started)
	select {
	case <-ctx.Done():
		if b.cancelled != nil {
			close(b.cancelled)
		}
		return nil, ctx.Err()
	case <-b.release:
		return []interface{}{}, nil
	}
}

// A plan cancelled while the ownership read is in flight returns the
// cancellation instead of waiting for the read, and the read itself observes the
// cancellation instead of retrying in the background.
func TestUnitAliCloudDBInstancePlanOwnershipReadStopsWhenCancelledInFlight(t *testing.T) {
	reader := &blockingSecurityIpsReader{started: make(chan struct{}), release: make(chan struct{}), cancelled: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		_, err := describeDBSecurityIpsWithinContext(ctx, reader, "rm-test", time.Minute)
		done <- err
	}()
	<-reader.started
	cancel()

	err := <-done
	defer close(reader.release)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cancelled while reading")

	select {
	case <-reader.cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the underlying read must observe the plan cancellation instead of continuing")
	}
}

// An empty entry read cannot be trusted: declaring a group must abort before
// any write or delete instead of assuming the instance has no groups.
func TestUnitAliCloudDBInstanceEmptyEntryReadBlocksWrites(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{describes: [][]interface{}{{}}}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "incomplete")
	assert.Empty(t, svc.modifyCalls, "an empty response must not drive a write")
	assert.Empty(t, svc.deleteCalls, "an empty response must not drive a delete")
}

// The apply precheck also refuses to judge ownership from an empty read, so a
// truncated response cannot allow an unmanaged group to be taken over.
func TestUnitAliCloudDBInstancePrecheckEmptyReadRefusesUpdate(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{describes: [][]interface{}{{}}}

	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "incomplete")
	assert.Empty(t, svc.modifyCalls)
}

// A plan cancellation must reach the read itself. The retry loop checks the
// context, so a cancelled plan issues no request instead of retrying in the
// background after the caller has returned.
func TestUnitAliCloudDBInstanceContextReadStopsRetrying(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		writeRdsError(t, w, 500, "ServiceUnavailable")
	})
	service := &RdsService{client}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := service.DescribeDBSecurityIpsWithContext(ctx, "rm-test", time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context canceled")
	assert.Equal(t, int32(0), atomic.LoadInt32(&calls), "a cancelled plan must not issue a request")
}

func TestUnitAliCloudDBInstanceContextReadCancelsInFlightHTTP(t *testing.T) {
	var calls int32
	requestStarted := make(chan struct{})
	requestCancelled := make(chan struct{})
	var startedOnce sync.Once
	var cancelledOnce sync.Once
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if action := r.Form.Get("Action"); action != "DescribeDBInstanceIPArrayList" {
			t.Errorf("unexpected action after cancellation: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		atomic.AddInt32(&calls, 1)
		startedOnce.Do(func() { close(requestStarted) })
		select {
		case <-r.Context().Done():
			cancelledOnce.Do(func() { close(requestCancelled) })
		case <-time.After(5 * time.Second):
			t.Error("the in-flight HTTP request did not observe plan cancellation")
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}},
			}); err != nil {
				t.Error(err)
			}
		}
	})
	service := &RdsService{client}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := service.DescribeDBSecurityIpsWithContext(ctx, "rm-test", time.Minute)
		done <- err
	}()
	<-requestStarted
	cancel()

	select {
	case err := <-done:
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "context canceled")
	case <-time.After(5 * time.Second):
		t.Fatal("the whitelist read did not return after plan cancellation")
	}
	select {
	case <-requestCancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the underlying HTTP request did not observe plan cancellation")
	}
	time.Sleep(4 * time.Second)
	assert.Equal(t, int32(1), atomic.LoadInt32(&calls), "a cancelled in-flight request must not be retried")
}

// Removing a group must not read a truncated group list as proof that the group
// is gone. The service refuses to judge absence from an empty list, so no delete
// write is issued and the ownership record cannot be dropped for a live group.
func TestUnitAliCloudDBInstanceDeleteEmptyListIsNotAbsence(t *testing.T) {
	var modifyCalls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceIPArrayList":
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{}}); err != nil {
				t.Error(err)
			}
		case "ModifySecurityIps":
			atomic.AddInt32(&modifyCalls, 1)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	service := &RdsService{client}

	_, err := service.DeleteDBSecurityIpsGroup("rm-test", "office", "10.10.10.0/24", time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "contains no whitelist groups")
	assert.Equal(t, int32(0), atomic.LoadInt32(&modifyCalls), "an empty read must not drive a delete write")
}

// A 404 that is not about the instance keeps its original error during the
// Running refresh. Treating it as an empty state would hide the real cause.
func TestUnitAliCloudDBInstanceRunningRefreshKeepsNonInstanceNotFound(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeRdsError(t, w, http.StatusNotFound, "InvalidClusterKms")
	})
	service := &RdsService{client}

	refresh := service.dbInstanceStateRefreshFuncWithinDeadline("rm-test", []string{"Deleting"}, time.Now().Add(time.Minute))
	object, state, err := refresh()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "InvalidClusterKms")
	assert.Nil(t, object)
	assert.Equal(t, "", state)
}

// An instance-specific not-found stays a valid absence signal for the refresh.
func TestUnitAliCloudDBInstanceRunningRefreshTreatsInstanceNotFoundAsAbsent(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeRdsError(t, w, http.StatusNotFound, "InvalidDBInstanceId.NotFound")
	})
	service := &RdsService{client}

	refresh := service.dbInstanceStateRefreshFuncWithinDeadline("rm-test", []string{"Deleting"}, time.Now().Add(time.Minute))
	object, state, err := refresh()
	assert.NoError(t, err)
	assert.Nil(t, object)
	assert.Equal(t, "", state)
}
func TestUnitAliCloudDBInstanceNewResourceOwnershipPrecheckPrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		if action != "DescribeDBInstanceIPArrayList" {
			t.Errorf("the new-resource refusal must precede every other update: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
				map[string]interface{}{"DBInstanceIPArrayName": "DMS", "DBInstanceIPArrayAttribute": "hidden", "SecurityIPList": "100.64.0.0/10"},
			}},
		}); err != nil {
			t.Error(err)
		}
	})
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("DMS", "100.64.0.0/10"),
	}, nil)
	d.MarkNewResource()
	if err := d.Set("deletion_protection", true); err != nil {
		t.Fatal(err)
	}

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nonempty attribute")
	assert.Equal(t, []string{"DescribeDBInstanceIPArrayList"}, actions, "a new instance must run the ownership check before any other field write")
}
func TestUnitAliCloudDBInstanceTemplateCoexistencePrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		w.WriteHeader(http.StatusBadRequest)
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{
		"engine":                "MySQL",
		"engine_version":        "8.0",
		"instance_type":         "rds.mysql.s2.large",
		"instance_storage":      20,
		"instance_charge_type":  "Postpaid",
		"deletion_protection":   true,
		"template_id_list":      []interface{}{1},
		"db_instance_ip_arrays": []interface{}{ipArrayConfigGroup("office", "10.20.0.0/24")},
	})
	d.SetId("rm-test")

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "mutually exclusive")
	assert.Empty(t, actions, "the invalid combination must be rejected before reads, writes and template attachment")
}
func TestUnitAliCloudDBInstanceUnsupportedEngineApplyIssuesNoWhitelistWrites(t *testing.T) {
	for _, engine := range []string{"MariaDB", "PPAS"} {
		for _, removal := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/removal_%t", engine, removal), func(t *testing.T) {
				var actions []string
				client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					actions = append(actions, r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				})
				groups := []interface{}{ipArrayConfigGroup("office", "10.10.10.0/24")}
				var managed map[string]string
				if removal {
					groups = nil
					managed = map[string]string{"office": "10.10.10.0/24"}
				}
				d := testIpArrayUpdateResource(t, groups, managed)
				if err := d.Set("engine", engine); err != nil {
					t.Fatal(err)
				}

				err := resourceAliCloudDBInstanceUpdate(d, client)
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "supports only MySQL, PostgreSQL and SQL Server")
				assert.Empty(t, actions, "an unsupported engine must be rejected before every API call, including final removal")
			})
		}
	}
}
func TestUnitAliCloudDBInstanceSQLServerPassesEngineGate(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	groups := d.Get("db_instance_ip_arrays").(*schema.Set)

	// SQL Server is the engine the multi-group requirement targets, so the
	// gate must accept it alongside the previously verified engines.
	for _, engine := range []string{"MySQL", "PostgreSQL", "SQLServer"} {
		assert.Nil(t, validateDBInstanceIpArraysEngine(engine, groups, nil), "engine %s must pass the db_instance_ip_arrays engine gate", engine)
	}
	for _, engine := range []string{"MariaDB", "PPAS", ""} {
		err := validateDBInstanceIpArraysEngine(engine, groups, nil)
		assert.Error(t, err, "engine %q must stay rejected", engine)
		assert.Contains(t, err.Error(), "supports only MySQL, PostgreSQL and SQL Server")
	}
	// An empty configuration never needs the engine gate, whatever the engine.
	assert.Nil(t, validateDBInstanceIpArraysEngine("MariaDB", schema.NewSet(schema.HashString, nil), nil))
}
func TestUnitAliCloudDBInstanceMalformedWhitelistElementPrecedesWrites(t *testing.T) {
	var describes int32
	var writes int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") == "DescribeDBInstanceIPArrayList" {
			atomic.AddInt32(&describes, 1)
			if _, err := w.Write([]byte(`{"Items":{"DBInstanceIPArray":[null]}}`)); err != nil {
				t.Error(err)
			}
			return
		}
		atomic.AddInt32(&writes, 1)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
			t.Error(err)
		}
	})
	d := testIpArrayUpdateResource(t, []interface{}{ipArrayConfigGroup("office", "10.10.10.0/24")}, nil)

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid DBInstanceIPArray element")
	assert.Equal(t, int32(1), atomic.LoadInt32(&describes))
	assert.Equal(t, int32(0), atomic.LoadInt32(&writes), "a malformed whitelist element must not be treated as consistent absence")
}

func TestUnitAliCloudDBInstanceExternalTemplateApplyPrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "DescribeDBInstanceIPArrayList":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}},
			}); err != nil {
				t.Error(err)
			}
		case "DescribeInstanceLinkedWhitelistTemplate":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Data": map[string]interface{}{"Templates": []interface{}{map[string]interface{}{"TemplateId": 1}}},
			}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("external template rejection must precede writes: %s", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	d := testIpArrayUpdateResource(t, []interface{}{ipArrayConfigGroup("office", "10.10.10.0/24")}, nil)

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "external whitelist template")
	assert.Equal(t, []string{"DescribeDBInstanceIPArrayList", "DescribeDBInstanceIPArrayList", "DescribeInstanceLinkedWhitelistTemplate"}, actions)
}
func dbInstanceReadStubPayload(action string) (map[string]interface{}, bool) {
	switch action {
	case "DescribeInstanceLinkedWhitelistTemplate":
		return map[string]interface{}{"Data": map[string]interface{}{"Templates": []interface{}{}}}, true
	case "DescribeDBInstanceAttribute":
		return map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
			map[string]interface{}{
				"DBInstanceId":            "rm-test",
				"DBInstanceStatus":        "Running",
				"Engine":                  "MySQL",
				"EngineVersion":           "8.0",
				"DBInstanceClass":         "rds.mysql.s2.large",
				"DBInstanceStorage":       20,
				"DBInstanceStorageType":   "cloud_essd",
				"DBInstanceType":          "Primary",
				"SecurityIPMode":          "normal",
				"Port":                    "3306",
				"ZoneId":                  "cn-hangzhou-h",
				"CreationTime":            "2026-11-10T00:00:00Z",
				"PayType":                 "Postpaid",
				"VpcId":                   "vpc-test",
				"VSwitchId":               "vsw-test",
				"Category":                "HighAvailability",
				"DBInstanceDescription":   "tf-testAcc-dbinstance-upgrade",
				"MaintainTime":            "18:00Z-19:00Z",
				"AutoUpgradeMinorVersion": "Auto",
				"CurrentKernelVersion":    "20240101",
				"DeletionProtection":      false,
				"ResourceGroupId":         "rg-test",
				"SlaveZones":              map[string]interface{}{"SlaveZone": []interface{}{map[string]interface{}{"ZoneId": "cn-hangzhou-h"}}},
				"Extra":                   map[string]interface{}{"RecoveryModel": "Advanced"},
				"ServerlessConfig":        map[string]interface{}{},
			},
		}}}, true
	case "DescribeTags":
		return map[string]interface{}{"Items": map[string]interface{}{"TagInfos": []interface{}{}}}, true
	case "DescribeDBInstanceMonitor":
		return map[string]interface{}{"Period": "60"}, true
	case "DescribeSQLCollectorPolicy":
		return map[string]interface{}{"SQLCollectorStatus": "Disabled"}, true
	case "DescribeSQLCollectorRetention":
		return map[string]interface{}{"ConfigValue": "0"}, true
	case "DescribeDBInstanceNetInfo":
		return map[string]interface{}{"DBInstanceNetInfos": map[string]interface{}{"DBInstanceNetInfo": []interface{}{
			map[string]interface{}{"IPType": "Private", "IPAddress": "10.0.0.1"},
		}}}, true
	case "DescribeDBInstanceHAConfig":
		return map[string]interface{}{"HostInstanceInfos": map[string]interface{}{"NodeInfo": []interface{}{
			map[string]interface{}{"NodeType": "Master", "NodeId": "rm-test"},
		}}}, true
	case "DescribeParameters":
		return map[string]interface{}{
			"RunningParameters": map[string]interface{}{"DBInstanceParameter": []interface{}{}},
			"ConfigParameters":  map[string]interface{}{"DBInstanceParameter": []interface{}{}},
		}, true
	case "DescribeHASwitchConfig":
		return map[string]interface{}{"HAConfig": "Disable", "ManualHATime": ""}, true
	case "DescribeHADiagnoseConfig":
		return map[string]interface{}{"TcpConnectionType": "proxy"}, true
	case "DescribeSecurityGroupConfiguration":
		return map[string]interface{}{"Items": map[string]interface{}{"EcsSecurityGroupRelation": []interface{}{}}}, true
	case "DescribeDBInstanceSSL":
		return map[string]interface{}{}, true
	}
	return nil, false
}

func TestUnitAliCloudDBInstanceReadRejectsIncompleteWhitelist(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{{"missing_array", true}, {"empty_array", false}} {
		t.Run(tc.name, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "DescribeDBInstanceIPArrayList" {
					items := map[string]interface{}{}
					if !tc.missing {
						items["DBInstanceIPArray"] = []interface{}{}
					}
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": items}); err != nil {
						t.Error(err)
					}
					return
				}
				payload, ok := dbInstanceReadStubPayload(r.Form.Get("Action"))
				if !ok {
					t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(payload); err != nil {
					t.Error(err)
				}
			})
			res := resourceAliCloudDBInstance()
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"engine":                        "MySQL",
				"engine_version":                "8.0",
				"instance_type":                 "rds.mysql.s2.large",
				"instance_storage":              20,
				"security_ips":                  []interface{}{"10.0.0.1"},
				"db_instance_ip_arrays_managed": map[string]interface{}{dbInstanceIpArraysManagedStateKey("office"): "10.10.10.0/24"},
			})
			d.SetId("rm-test")
			err := resourceAliCloudDBInstanceRead(d, client)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "contains no whitelist groups")
			assert.Equal(t, []interface{}{"10.0.0.1"}, d.Get("security_ips").(*schema.Set).List(), "an incomplete response must not erase the legacy whitelist")
			assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")), "an incomplete response must not erase ownership")
		})
	}
}
