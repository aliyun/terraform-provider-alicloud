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

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func accelerateDBInstanceRetryPolicies(t *testing.T) {
	t.Helper()
	readPolicy := dbInstanceAttributeReadPolicy
	autoWritePolicy := modifyDBInstanceAutoUpgradeMinorVersionWritePolicy
	kernelWritePolicy := upgradeDBInstanceKernelVersionWritePolicy
	accelerate := func(policy helper.RetryPolicy) helper.RetryPolicy {
		policy.InitialBackoff = time.Millisecond
		policy.BackoffStep = time.Millisecond
		policy.MaxBackoff = 2 * time.Millisecond
		return policy
	}
	dbInstanceAttributeReadPolicy = accelerate(readPolicy)
	modifyDBInstanceAutoUpgradeMinorVersionWritePolicy = accelerate(autoWritePolicy)
	upgradeDBInstanceKernelVersionWritePolicy = accelerate(kernelWritePolicy)
	t.Cleanup(func() {
		dbInstanceAttributeReadPolicy = readPolicy
		modifyDBInstanceAutoUpgradeMinorVersionWritePolicy = autoWritePolicy
		upgradeDBInstanceKernelVersionWritePolicy = kernelWritePolicy
	})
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
			} else if !errs.NotFoundError(err) || strings.Contains(strings.ToLower(err.Error()), "timeout") {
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
			if err == nil || errs.NotFoundError(err) || !rdsErrorHasCode(err, code) {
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
			if err := resourceAliCloudRdsAccountDelete(d, client); err == nil || errs.NotFoundError(err) || d.Id() == "" || parents != 2 {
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

func TestUnitRdsDBInstanceAutoUpgradeMinorVersionRefreshFunc(t *testing.T) {
	accelerateDBInstanceRetryPolicies(t)
	t.Run("converges to target while running", func(t *testing.T) {
		var calls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			n := atomic.AddInt32(&calls, 1)
			if n == 1 {
				writeRdsHTTP400Error(t, w, "InvalideStatus.Format", "instance is transitioning")
				return
			}
			value := "Auto"
			if n > 2 {
				value = "Manual"
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []map[string]interface{}{{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running", "AutoUpgradeMinorVersion": value}}}})
		})
		service := RdsService{client}
		deadline := time.Now().Add(10 * time.Second)
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()
		refresh := service.dbInstanceAutoUpgradeMinorVersionRefreshFuncWithContext(ctx, "rm-test", deadline)
		stateConf := helper.BuildStateConf([]string{}, []string{"Manual"}, time.Until(deadline), time.Millisecond, refresh)
		_, err := stateConf.WaitForStateContext(ctx)
		assert.NoError(t, err)
		assert.Equal(t, int32(3), atomic.LoadInt32(&calls))
	})

	t.Run("deleting does not satisfy target", func(t *testing.T) {
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []map[string]interface{}{{"DBInstanceId": "rm-test", "DBInstanceStatus": "Deleting", "AutoUpgradeMinorVersion": "Manual"}}}})
		})
		service := RdsService{client}
		deadline := time.Now().Add(time.Second)
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()
		refresh := service.dbInstanceAutoUpgradeMinorVersionRefreshFuncWithContext(ctx, "rm-test", deadline)
		stateConf := helper.BuildStateConf([]string{}, []string{"Manual"}, time.Until(deadline), time.Millisecond, refresh)
		_, err := stateConf.WaitForStateContext(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Deleting")
	})

	t.Run("target value while not running does not satisfy", func(t *testing.T) {
		var calls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []map[string]interface{}{{"DBInstanceId": "rm-test", "DBInstanceStatus": "Creating", "AutoUpgradeMinorVersion": "Manual"}}}})
		})
		service := RdsService{client}
		deadline := time.Now().Add(20 * time.Millisecond)
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()
		refresh := service.dbInstanceAutoUpgradeMinorVersionRefreshFuncWithContext(ctx, "rm-test", deadline)
		_, state, err := refresh()
		assert.NoError(t, err)
		assert.Equal(t, "Creating", state)
		assert.Equal(t, int32(1), atomic.LoadInt32(&calls))
		stateConf := helper.BuildStateConf([]string{}, []string{"Manual"}, time.Until(deadline), time.Millisecond, refresh)
		_, err = stateConf.WaitForStateContext(ctx)
		assert.Error(t, err)
	})

	t.Run("cancellation and exhausted budget stop reads", func(t *testing.T) {
		var calls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
		})
		service := RdsService{client}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		refresh := service.dbInstanceAutoUpgradeMinorVersionRefreshFuncWithContext(ctx, "rm-test", time.Now().Add(time.Second))
		_, _, err := refresh()
		assert.Error(t, err)
		refresh = service.dbInstanceAutoUpgradeMinorVersionRefreshFuncWithContext(context.Background(), "rm-test", time.Now().Add(-time.Second))
		_, _, err = refresh()
		assert.Error(t, err)
		assert.Zero(t, atomic.LoadInt32(&calls))
	})

	t.Run("in-flight cancellation stops describe", func(t *testing.T) {
		var calls int32
		started := make(chan struct{})
		serverCancelled := make(chan struct{})
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			close(started)
			select {
			case <-r.Context().Done():
				close(serverCancelled)
			case <-time.After(1500 * time.Millisecond):
			}
		})
		service := RdsService{client}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		refresh := service.dbInstanceAutoUpgradeMinorVersionRefreshFuncWithContext(ctx, "rm-test", time.Now().Add(5*time.Second))
		result := make(chan error, 1)
		go func() {
			_, _, err := refresh()
			result <- err
		}()
		select {
		case <-started:
		case <-time.After(time.Second):
			cancel()
			t.Fatal("describe did not start")
		}
		cancel()
		select {
		case err := <-result:
			assert.Error(t, err)
			assert.Contains(t, strings.ToLower(err.Error()), "context canceled")
		case <-time.After(2 * time.Second):
			cancel()
			t.Fatal("in-flight describe did not stop after cancellation")
		}
		select {
		case <-serverCancelled:
		case <-time.After(2 * time.Second):
			t.Fatal("server did not observe cancellation")
		}
		assert.Equal(t, int32(1), atomic.LoadInt32(&calls))
	})
}

func TestUnitAliCloudDBInstanceContextReadRetriesTransientInvalidParameter(t *testing.T) {
	accelerateDBInstanceRetryPolicies(t)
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

func TestUnitAliCloudDBInstanceContextReadRetriesTransientErrors(t *testing.T) {
	accelerateDBInstanceRetryPolicies(t)
	for _, code := range []string{"ConnectTimeoutRetryLater", "TimeoutRetryLater", "InvalideStatus.Format"} {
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

func TestUnitAliCloudDBInstanceKernelVersionWaitRetriesInvalidStatus(t *testing.T) {
	accelerateDBInstanceRetryPolicies(t)
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			writeRdsHTTP400Error(t, w, "InvalideStatus.Format", "instance is transitioning")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []map[string]interface{}{{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running", "CurrentKernelVersion": "rds_20260228"}}}})
	})
	service := RdsService{client}
	deadline := time.Now().Add(8 * time.Second)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	err := waitDBInstanceKernelVersionReached(ctx, &service, "rm-test", "MySQL", "rds_20260228", deadline)
	assert.NoError(t, err)
	assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
}

func TestUnitAliCloudDBInstanceContextReadRetryLaterStopsAtDeadline(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		time.Sleep(75 * time.Millisecond)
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
	if !helper.NeedRetry(raw) {
		t.Fatal("raw error should be retryable")
	}
	if helper.NeedRetry(errs.WrapError(raw)) {
		t.Fatal("probe expected existing NeedRetry not to unwrap ComplexError")
	}
}

func TestUnitRdsSingleQueryPreservesRetryDecision(t *testing.T) {
	for _, tc := range []struct {
		query, code, message string
		retryable            bool
	}{
		{query: "parent", code: "InvalidParameter", retryable: true},
		{query: "parent", code: "ServiceUnavailable", retryable: true},
		{query: "parent", code: "InternalError", retryable: false},
		{query: "parent", code: "Forbidden.RAM", retryable: false},
		{query: "database", code: "InternalError", retryable: true},
		{query: "database", code: "SqlExecuteFailed", message: "Could not find database ID 6. Database may be in transition.", retryable: true},
		{query: "database", code: "SqlExecuteFailed", message: "SQL statement failed", retryable: false},
		{query: "database", code: "InvalidParameter", retryable: false},
		{query: "database", code: "Forbidden.RAM", retryable: false},
	} {
		t.Run(tc.query+"/"+tc.code+"/"+tc.message, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if tc.message != "" {
					writeRdsHTTP400Error(t, w, tc.code, tc.message)
					return
				}
				writeRdsError(t, w, 400, tc.code)
			})
			s := RdsService{client}
			var err error
			if tc.query == "parent" {
				_, err = s.describeDBInstance("rm-test", 0)
			} else {
				_, err = s.describeDBDatabase("rm-test:testdb", 0)
			}
			err = errs.WrapError(errs.WrapError(err))
			if isRdsRetryableQueryError(err) != tc.retryable || !rdsErrorHasCode(err, tc.code) {
				t.Fatalf("retryable=%v expected=%v code=%s err=%v", isRdsRetryableQueryError(err), tc.retryable, tc.code, err)
			}
		})
	}

	t.Run("database InternalError uses bounded 5xx budget", func(t *testing.T) {
		policy := rdsDatabaseReadPolicy()
		policy.InitialBackoff = time.Millisecond
		policy.BackoffStep = time.Millisecond
		policy.MaxBackoff = time.Millisecond
		var calls int32
		_, err := helper.RetryWithPolicy(context.Background(), time.Second, policy, func() (map[string]interface{}, error) {
			atomic.AddInt32(&calls, 1)
			return nil, newTestServerError(t, 500, "InternalError", "backend failed")
		})
		assert.Error(t, err)
		assert.Equal(t, int32(3), calls)
	})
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
					if err == nil || errs.NotFoundError(err) || d.Id() != id {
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
				if err == nil || errs.NotFoundError(err) || d.Id() == "" {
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
			err = errs.WrapError(errs.WrapError(err))
			if err == nil || errs.NotFoundError(err) != tc.gone || !strings.Contains(err.Error(), tc.code) || calls != 1 {
				t.Fatalf("unexpected parent classification: gone=%t calls=%d err=%v", tc.gone, calls, err)
			}
			// Existing instance-resource callers retain their original HTTP 404 behavior.
			_, legacyErr := s.DescribeDBInstance("rm-test")
			if !errs.NotFoundError(legacyErr) || calls != 2 {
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
				if err == nil || errs.NotFoundError(err) || d.Id() != id || parents != 1 || mutations != 0 {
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
				} else if err == nil || !rdsErrorHasCode(err, "InvalidParameter") || errs.NotFoundError(err) || mutations < 2 || confirmations != mutations || elapsed < budget || elapsed > budget+time.Second {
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
			if err == nil || errs.NotFoundError(err) || mutations != 1 || confirmations != 1 {
				t.Fatalf("failed parent query must fail deletion without retry: err=%v mutations=%d confirmations=%d", err, mutations, confirmations)
			}
		})
	}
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
	oldInstanceDelay := dbSecurityIpsInstancePollDelay
	oldInstanceInterval := dbSecurityIpsInstancePollInterval
	dbSecurityIpsAbsencePollInterval = time.Millisecond
	dbSecurityIpsCoverAbsenceWindow = 30 * time.Millisecond
	dbSecurityIpsDeleteAbsenceWindow = 30 * time.Millisecond
	dbSecurityIpsInstancePollDelay = time.Millisecond
	dbSecurityIpsInstancePollInterval = time.Millisecond
	t.Cleanup(func() {
		dbSecurityIpsAbsencePollInterval = oldInterval
		dbSecurityIpsCoverAbsenceWindow = oldCoverWindow
		dbSecurityIpsDeleteAbsenceWindow = oldDeleteWindow
		dbSecurityIpsInstancePollDelay = oldInstanceDelay
		dbSecurityIpsInstancePollInterval = oldInstanceInterval
	})
}

func UseFastDBSecurityIpsAbsencePollingForTest(t *testing.T) {
	t.Helper()
	fastAbsencePolling(t)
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
	fastAbsencePolling(t)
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
	fastAbsencePolling(t)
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
			return nil, "", errs.WrapError(fmt.Errorf("timeout budget is exhausted while waiting for DB instance %q", id))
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
			return nil, "", errs.WrapError(err)
		}

		for _, failState := range failStates {
			if object["DBInstanceStatus"] == failState {
				return object, fmt.Sprint(object["DBInstanceStatus"]), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, object["DBInstanceStatus"]))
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
	return errs.WrapErrorf(errors.NewServerError(404, `{"Code":"InvalidDBInstanceName.NotFound","Message":"instance not found"}`, ""), errs.NotFoundMsg, id, "request-id")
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
	return errs.WrapErrorf(errors.NewServerError(404, `{"Code":"InvalidClusterKms","Message":"The specified cluster kms is not found."}`, ""), errs.DefaultErrorMsg, id, "DescribeDBInstanceAttribute", errs.AlibabaCloudSdkGoERROR)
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
	emptyListNotFound := errs.WrapErrorf(errs.NotFoundErr("DBInstance", "rm-test"), errs.NotFoundMsg, errs.ProviderERROR)
	genericNotFound := dbInstanceGenericNotFoundError("rm-test")
	permissionDenied := errors.NewServerError(403, `{"Code":"Forbidden.RAM","Message":"permission denied"}`, "")
	assert.True(t, errs.NotFoundError(genericNotFound))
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

func ipArrayCloudGroup(name, ips string) map[string]interface{} {
	return map[string]interface{}{
		"DBInstanceIPArrayName":      name,
		"SecurityIPList":             ips,
		"DBInstanceIPArrayAttribute": "",
	}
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
