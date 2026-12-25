package autoscaling

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

// TestUnitAlarmTaskNotFoundClassification pins the absence classification used
// by Read probes and Delete: only responses that prove this alarm task is
// missing may clear state or make a failed delete succeed. Authentication,
// permission and routing errors (including 404s or codes that merely contain
// "NotFound") must stay errors.
func TestUnitAlarmTaskNotFoundClassification(t *testing.T) {
	sdk := func(status int, code, message string) error {
		return &tea.SDKError{StatusCode: tea.Int(status), Code: tea.String(code), Message: tea.String(message)}
	}
	providerNotFound := func(cause error) error {
		return &errs.ComplexError{Cause: cause, Err: fmt.Errorf("%s!!! wrapped", errs.ResourceNotfound)}
	}
	cases := []struct {
		name         string
		err          error
		wantExplicit bool
		wantRead     bool
	}{
		{"explicit InvalidAlarmTaskId.NotFound", sdk(404, "InvalidAlarmTaskId.NotFound", "alarm task not found"), true, true},
		{"explicit InvalidAlarmTask.NotFound", sdk(400, "InvalidAlarmTask.NotFound", "alarm task not found"), true, true},
		{"explicit underscore code", sdk(400, "InvalidAlarmTask_NotFound", "alarm task not found"), true, true},
		{"provider not-found wrap", providerNotFound(sdk(400, "InvalidParameter", "wrapped")), true, true},
		{"auth InvalidAccessKeyId.NotFound 404", sdk(404, "InvalidAccessKeyId.NotFound", "Specified access key is not found."), false, false},
		{"auth 403 Forbidden.RAM", sdk(403, "Forbidden.RAM", "User not authorized to operate on the specified resource."), false, false},
		{"routing InvalidRegionId.NotFound 404", sdk(404, "InvalidRegionId.NotFound", "The specified RegionId does not exist."), false, false},
		{"routing InvalidAction.NotFound 404", sdk(404, "InvalidAction.NotFound", "Specified api is not found, please check your url and method."), false, false},
		{"generic 404 NotFound", sdk(404, "NotFound", "resource not found"), false, false},
		{"server 500", sdk(500, "InternalError", "internal error"), false, false},
		{"DescribeAlarms 400 couldn't find resource", sdk(400, "InvalidParameter", "couldn't find resource"), false, true},
		{"DescribeAlarms 404 couldn't find resource", sdk(404, "NotFound", "couldn't find resource"), false, true},
		{"Unrelated 400 message", sdk(400, "InvalidParameter", "InvalidParameter"), false, false},
		{"wrapped auth 404", &errs.ComplexError{Cause: sdk(404, "InvalidAccessKeyId.NotFound", "Specified access key is not found."), Err: fmt.Errorf("wrapped")}, false, false},
		{"nil error", nil, false, false},
	}
	for _, tc := range cases {
		if got := alarmTaskIsExplicitNotFound(tc.err); got != tc.wantExplicit {
			t.Fatalf("%s: alarmTaskIsExplicitNotFound = %v, want %v", tc.name, got, tc.wantExplicit)
		}
		if got := alarmTaskIsNotFound(tc.err); got != tc.wantRead {
			t.Fatalf("%s: alarmTaskIsNotFound = %v, want %v", tc.name, got, tc.wantRead)
		}
	}
}

// alarmTaskUnitAlarmEntry builds a DescribeAlarms AlarmList entry that carries
// the attributes a single-metric alarm task returns.
func alarmTaskUnitAlarmEntry(id, name string, threshold float64) map[string]interface{} {
	return map[string]interface{}{
		"AlarmTaskId":              id,
		"ScalingGroupId":           "sg-1",
		"Name":                     name,
		"MetricType":               "system",
		"MetricName":               "CpuUtilization",
		"Period":                   float64(300),
		"Statistics":               "Average",
		"Threshold":                threshold,
		"ComparisonOperator":       ">=",
		"Effective":                "* * * * * ?",
		"ExpressionsLogicOperator": "&&",
		"Enable":                   true,
		"AlarmActions":             []interface{}{"arn:acs:ess:rule"},
	}
}

func alarmTaskUnitPageSized(items []interface{}, total, pageSize int) map[string]interface{} {
	return map[string]interface{}{
		"PageSize":   float64(pageSize),
		"TotalCount": float64(total),
		"AlarmList":  map[string]interface{}{"Alarm": items},
	}
}

func alarmTaskUnitPage(items []interface{}, total int) map[string]interface{} {
	return alarmTaskUnitPageSized(items, total, alarmTaskDescribePageSize)
}

// TestUnitAlarmTaskFindMatchesExactId proves the collection lookup returns the
// entry whose primary key equals the requested id, never another task in the
// same response, and reports absence when the requested id is not present.
func TestUnitAlarmTaskFindMatchesExactId(t *testing.T) {
	a := alarmTaskUnitAlarmEntry("at-a", "alarm-a", 60)
	b := alarmTaskUnitAlarmEntry("at-b", "alarm-b", 90)
	shapes := map[string]map[string]interface{}{
		"nested legacy shape": {"AlarmList": map[string]interface{}{"Alarm": []interface{}{a, b}}},
		"direct array shape":  {"AlarmList": []interface{}{a, b}},
	}
	for name, response := range shapes {
		found := alarmTaskFind(response, "at-b")
		if found == nil || found["AlarmTaskId"] != "at-b" || found["Name"] != "alarm-b" || found["Threshold"] != 90.0 {
			t.Fatalf("%s: find B returned %v", name, found)
		}
		found = alarmTaskFind(response, "at-a")
		if found == nil || found["AlarmTaskId"] != "at-a" || found["Name"] != "alarm-a" {
			t.Fatalf("%s: find A returned %v", name, found)
		}
		if found := alarmTaskFind(response, "at-missing"); found != nil {
			t.Fatalf("%s: find missing returned %v", name, found)
		}
	}
	odd := map[string]interface{}{"AlarmList": []interface{}{
		map[string]interface{}{"AlarmTaskId": 7},
		map[string]interface{}{"Name": "no-id"},
	}}
	if found := alarmTaskFind(odd, "7"); found != nil {
		t.Fatalf("non-string AlarmTaskId must not match: %v", found)
	}
}

// TestUnitAlarmTaskPageComplete pins the pagination termination rules,
// including the missing, invalid and zero numeric representations.
func TestUnitAlarmTaskPageComplete(t *testing.T) {
	cases := []struct {
		name     string
		response map[string]interface{}
		page     int
		items    int
		want     bool
	}{
		{"total reached on the last page", map[string]interface{}{"PageSize": float64(50), "TotalCount": float64(120)}, 3, 20, true},
		{"total not reached on a full page", map[string]interface{}{"PageSize": float64(50), "TotalCount": float64(120)}, 2, 50, false},
		{"numeric strings are accepted", map[string]interface{}{"PageSize": "50", "TotalCount": "120"}, 2, 50, false},
		{"json numbers are accepted", map[string]interface{}{"PageSize": json.Number("50"), "TotalCount": json.Number("120")}, 3, 20, true},
		{"missing total keeps a full page open", map[string]interface{}{"PageSize": float64(50)}, 1, 50, false},
		{"missing total ends a short page", map[string]interface{}{"PageSize": float64(50)}, 1, 49, true},
		{"missing page size uses the requested size", map[string]interface{}{}, 1, alarmTaskDescribePageSize, false},
		{"genuine zero total finishes the scan", map[string]interface{}{"PageSize": float64(50), "TotalCount": float64(0)}, 1, 0, true},
		{"invalid total falls back to the item count", map[string]interface{}{"PageSize": float64(50), "TotalCount": "not-a-number"}, 1, 50, false},
		{"invalid total ends a short page", map[string]interface{}{"PageSize": float64(50), "TotalCount": "not-a-number"}, 1, 3, true},
	}
	for _, tc := range cases {
		if got := alarmTaskPageComplete(tc.response, tc.page, tc.items); got != tc.want {
			t.Fatalf("%s: alarmTaskPageComplete = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestUnitAlarmTaskResponseInt(t *testing.T) {
	cases := []struct {
		name  string
		raw   interface{}
		want  int
		valid bool
	}{
		{"float64", float64(42), 42, true},
		{"int", 42, 42, true},
		{"int64", int64(42), 42, true},
		{"json number", json.Number("42"), 42, true},
		{"numeric string", "42", 42, true},
		{"invalid json number", json.Number("4x"), 0, false},
		{"non numeric string", "forty-two", 0, false},
		{"nil", nil, 0, false},
	}
	for _, tc := range cases {
		got, ok := alarmTaskResponseInt(tc.raw)
		if ok != tc.valid || (ok && got != tc.want) {
			t.Fatalf("%s: alarmTaskResponseInt = (%d, %v), want (%d, %v)", tc.name, got, ok, tc.want, tc.valid)
		}
	}
}

// TestUnitAlarmTaskFindInPages covers the multi-page scan: a hit on a later
// page, scans that finish without a match, a fetch error, and page-guard
// exhaustion reported as an error instead of absence.
func TestUnitAlarmTaskFindInPages(t *testing.T) {
	target := alarmTaskUnitAlarmEntry("at-target", "target", 85)
	neighbour := alarmTaskUnitAlarmEntry("at-neighbour", "neighbour", 60)

	t.Run("later page hit", func(t *testing.T) {
		calls := 0
		object, err := alarmTaskFindInPages("at-target", "DescribeAlarms", func(page int) (map[string]interface{}, error) {
			calls++
			if page == 1 {
				return alarmTaskUnitPageSized([]interface{}{neighbour}, 2, 1), nil
			}
			return alarmTaskUnitPageSized([]interface{}{target}, 2, 1), nil
		})
		if err != nil || object == nil || object["AlarmTaskId"] != "at-target" || object["Name"] != "target" {
			t.Fatalf("later page hit: object=%v err=%v", object, err)
		}
		if calls != 2 {
			t.Fatalf("later page hit: fetch called %d times, want 2", calls)
		}
	})

	t.Run("completed scan without match", func(t *testing.T) {
		calls := 0
		object, err := alarmTaskFindInPages("at-missing", "DescribeAlarms", func(page int) (map[string]interface{}, error) {
			calls++
			return alarmTaskUnitPage([]interface{}{neighbour}, 1), nil
		})
		if err != nil || object != nil || calls != 1 {
			t.Fatalf("completed scan: object=%v err=%v calls=%d", object, err, calls)
		}
	})

	t.Run("empty continuation page ends the scan", func(t *testing.T) {
		calls := 0
		object, err := alarmTaskFindInPages("at-missing", "DescribeAlarms", func(page int) (map[string]interface{}, error) {
			calls++
			if page == 1 {
				return alarmTaskUnitPageSized([]interface{}{neighbour}, 2, 1), nil
			}
			return alarmTaskUnitPageSized(nil, 2, 1), nil
		})
		if err != nil || object != nil || calls != 2 {
			t.Fatalf("empty continuation: object=%v err=%v calls=%d", object, err, calls)
		}
	})

	t.Run("fetch error propagates", func(t *testing.T) {
		fail := errors.New("network down")
		object, err := alarmTaskFindInPages("at-target", "DescribeAlarms", func(page int) (map[string]interface{}, error) {
			return nil, fail
		})
		if object != nil || !errors.Is(err, fail) {
			t.Fatalf("fetch error: object=%v err=%v", object, err)
		}
	})

	t.Run("page guard exhaustion errors", func(t *testing.T) {
		calls := 0
		object, err := alarmTaskFindInPages("at-target", "DescribeAlarms", func(page int) (map[string]interface{}, error) {
			calls++
			items := make([]interface{}, 0, alarmTaskDescribePageSize)
			for i := 0; i < alarmTaskDescribePageSize; i++ {
				items = append(items, alarmTaskUnitAlarmEntry(fmt.Sprintf("at-%d-%d", page, i), "other", 10))
			}
			return alarmTaskUnitPage(items, 100000), nil
		})
		if object != nil || err == nil {
			t.Fatalf("page guard: object=%v err=%v", object, err)
		}
		if calls != alarmTaskDescribeMaxPages {
			t.Fatalf("page guard: fetch called %d times, want %d", calls, alarmTaskDescribeMaxPages)
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("did not finish within %d pages", alarmTaskDescribeMaxPages)) {
			t.Fatalf("page guard error text: %v", err)
		}
		if alarmTaskIsNotFound(err) {
			t.Fatal("page guard exhaustion must not be classified as absence")
		}
	})
}

// TestUnitAlarmTaskListInPages covers the scaling-group listing: entries are
// accumulated across pages and page-guard exhaustion is an error.
func TestUnitAlarmTaskListInPages(t *testing.T) {
	a := alarmTaskUnitAlarmEntry("at-a", "a", 60)
	b := alarmTaskUnitAlarmEntry("at-b", "b", 70)

	t.Run("collects every page", func(t *testing.T) {
		calls := 0
		objects, err := alarmTaskListInPages("sg-1", "DescribeAlarms", func(page int) (map[string]interface{}, error) {
			calls++
			if page == 1 {
				return alarmTaskUnitPageSized([]interface{}{a}, 2, 1), nil
			}
			return alarmTaskUnitPageSized([]interface{}{b}, 2, 1), nil
		})
		if err != nil || len(objects) != 2 || calls != 2 {
			t.Fatalf("multi page list: objects=%v err=%v calls=%d", objects, err, calls)
		}
		if objects[0]["AlarmTaskId"] != "at-a" || objects[1]["AlarmTaskId"] != "at-b" {
			t.Fatalf("multi page list identities: %v", objects)
		}
	})

	t.Run("single page finishes on total", func(t *testing.T) {
		calls := 0
		objects, err := alarmTaskListInPages("sg-1", "DescribeAlarms", func(page int) (map[string]interface{}, error) {
			calls++
			return alarmTaskUnitPage([]interface{}{a, b}, 2), nil
		})
		if err != nil || len(objects) != 2 || calls != 1 {
			t.Fatalf("single page list: objects=%v err=%v calls=%d", objects, err, calls)
		}
	})

	t.Run("page guard exhaustion errors", func(t *testing.T) {
		calls := 0
		objects, err := alarmTaskListInPages("sg-1", "DescribeAlarms", func(page int) (map[string]interface{}, error) {
			calls++
			items := make([]interface{}, 0, alarmTaskDescribePageSize)
			for i := 0; i < alarmTaskDescribePageSize; i++ {
				items = append(items, alarmTaskUnitAlarmEntry(fmt.Sprintf("at-%d-%d", page, i), "other", 10))
			}
			return alarmTaskUnitPage(items, 100000), nil
		})
		if objects != nil || err == nil || calls != alarmTaskDescribeMaxPages {
			t.Fatalf("page guard list: objects=%v err=%v calls=%d", objects, err, calls)
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("did not finish within %d pages", alarmTaskDescribeMaxPages)) {
			t.Fatalf("page guard list error text: %v", err)
		}
	})
}
