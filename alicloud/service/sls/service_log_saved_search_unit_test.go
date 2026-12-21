package sls

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

func savedSearchUnitItems(n int) []interface{} {
	items := make([]interface{}, n)
	for i := range items {
		items[i] = i
	}
	return items
}

func TestUnitSavedSearchPageDone(t *testing.T) {
	cases := []struct {
		name      string
		itemCount int
		pageSize  int
		seen      int
		total     int
		want      bool
	}{
		{name: "empty page ends the list", itemCount: 0, pageSize: 500, seen: 0, total: 0, want: true},
		{name: "empty page ends even with reported total", itemCount: 0, pageSize: 500, seen: 10, total: 600, want: true},
		{name: "short page without total ends the list", itemCount: 100, pageSize: 500, seen: 100, total: 0, want: true},
		{name: "full page without total keeps paging", itemCount: 500, pageSize: 500, seen: 500, total: 0, want: false},
		{name: "full page below reported total keeps paging", itemCount: 500, pageSize: 500, seen: 500, total: 600, want: false},
		{name: "short page below reported total keeps paging", itemCount: 100, pageSize: 500, seen: 100, total: 600, want: false},
		{name: "reported total reached ends the list", itemCount: 100, pageSize: 500, seen: 600, total: 600, want: true},
		{name: "reported total exceeded ends the list", itemCount: 500, pageSize: 500, seen: 600, total: 600, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := savedSearchPageDone(tc.itemCount, tc.pageSize, tc.seen, tc.total); got != tc.want {
				t.Fatalf("savedSearchPageDone(%d, %d, %d, %d) = %v, want %v", tc.itemCount, tc.pageSize, tc.seen, tc.total, got, tc.want)
			}
		})
	}
}

func TestUnitSavedSearchTotalValue(t *testing.T) {
	cases := []struct {
		name string
		raw  interface{}
		want int
	}{
		{name: "json number", raw: json.Number("600"), want: 600},
		{name: "invalid json number", raw: json.Number("bad"), want: 0},
		{name: "float64", raw: float64(42), want: 42},
		{name: "nil", raw: nil, want: 0},
		{name: "string is not numeric", raw: "600", want: 0},
		{name: "int is not decoded by the roa client", raw: 7, want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := savedSearchTotalValue(tc.raw); got != tc.want {
				t.Fatalf("savedSearchTotalValue(%#v) = %d, want %d", tc.raw, got, tc.want)
			}
		})
	}
}

func TestUnitListLogSavedSearchesPages(t *testing.T) {
	t.Run("empty page ends", func(t *testing.T) {
		var offsets []int
		objects, err := listLogSavedSearchesPages("p", func(offset int) ([]interface{}, int, error) {
			offsets = append(offsets, offset)
			return savedSearchUnitItems(0), 0, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(objects) != 0 || fmt.Sprint(offsets) != "[0]" {
			t.Fatalf("objects=%d offsets=%v, want 0 objects and offsets [0]", len(objects), offsets)
		}
	})

	t.Run("short page without total ends", func(t *testing.T) {
		var offsets []int
		objects, err := listLogSavedSearchesPages("p", func(offset int) ([]interface{}, int, error) {
			offsets = append(offsets, offset)
			return savedSearchUnitItems(100), 0, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(objects) != 100 || fmt.Sprint(offsets) != "[0]" {
			t.Fatalf("objects=%d offsets=%v, want 100 objects and offsets [0]", len(objects), offsets)
		}
	})

	t.Run("full page without total keeps paging", func(t *testing.T) {
		var offsets []int
		sizeByOffset := map[int]int{0: logSavedSearchesPageSize, logSavedSearchesPageSize: 100}
		objects, err := listLogSavedSearchesPages("p", func(offset int) ([]interface{}, int, error) {
			offsets = append(offsets, offset)
			return savedSearchUnitItems(sizeByOffset[offset]), 0, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(objects) != 600 || fmt.Sprint(offsets) != "[0 500]" {
			t.Fatalf("objects=%d offsets=%v, want 600 objects and offsets [0 500]", len(objects), offsets)
		}
	})

	t.Run("reported total drives completeness", func(t *testing.T) {
		var offsets []int
		sizeByOffset := map[int]int{0: logSavedSearchesPageSize, logSavedSearchesPageSize: 100}
		objects, err := listLogSavedSearchesPages("p", func(offset int) ([]interface{}, int, error) {
			offsets = append(offsets, offset)
			return savedSearchUnitItems(sizeByOffset[offset]), 600, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(objects) != 600 || fmt.Sprint(offsets) != "[0 500]" {
			t.Fatalf("objects=%d offsets=%v, want 600 objects and offsets [0 500]", len(objects), offsets)
		}
	})

	t.Run("short page below reported total keeps paging", func(t *testing.T) {
		var offsets []int
		sizeByOffset := map[int]int{0: 100, 100: logSavedSearchesPageSize}
		objects, err := listLogSavedSearchesPages("p", func(offset int) ([]interface{}, int, error) {
			offsets = append(offsets, offset)
			return savedSearchUnitItems(sizeByOffset[offset]), 600, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(objects) != 600 || fmt.Sprint(offsets) != "[0 100]" {
			t.Fatalf("objects=%d offsets=%v, want 600 objects and offsets [0 100]", len(objects), offsets)
		}
	})

	t.Run("page bound fails explicitly", func(t *testing.T) {
		calls := 0
		objects, err := listLogSavedSearchesPages("tf-unit-test", func(offset int) ([]interface{}, int, error) {
			calls++
			return savedSearchUnitItems(logSavedSearchesPageSize), 0, nil
		})
		if err == nil || !strings.Contains(err.Error(), "did not complete within 100 pages") {
			t.Fatalf("expected explicit page bound error, got %v", err)
		}
		if calls != logSavedSearchesMaxPages {
			t.Fatalf("calls=%d, want %d", calls, logSavedSearchesMaxPages)
		}
		if len(objects) != logSavedSearchesPageSize*logSavedSearchesMaxPages {
			t.Fatalf("objects=%d, want %d", len(objects), logSavedSearchesPageSize*logSavedSearchesMaxPages)
		}
	})

	t.Run("fetch error stops with collected objects", func(t *testing.T) {
		boom := errors.New("boom")
		calls := 0
		objects, err := listLogSavedSearchesPages("p", func(offset int) ([]interface{}, int, error) {
			calls++
			if offset == 0 {
				return savedSearchUnitItems(logSavedSearchesPageSize), 0, nil
			}
			return nil, 0, boom
		})
		if !errors.Is(err, boom) {
			t.Fatalf("expected fetch error, got %v", err)
		}
		if calls != 2 || len(objects) != logSavedSearchesPageSize {
			t.Fatalf("calls=%d objects=%d, want 2 calls and %d objects", calls, len(objects), logSavedSearchesPageSize)
		}
	})
}

func TestUnitIsLogSavedSearchNotFoundError(t *testing.T) {
	sdkErr := func(status int, code, message, data string) error {
		e := &tea.SDKError{StatusCode: tea.Int(status), Message: tea.String(message)}
		if code != "" {
			e.Code = tea.String(code)
		}
		if data != "" {
			e.Data = tea.String(data)
		}
		return e
	}
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil is not absent", err: nil, want: false},
		{name: "404 ProjectNotExist is absent because the parent project is gone", err: sdkErr(404, "ProjectNotExist", "project not exist", ""), want: true},
		{name: "http 404 with Forbidden code is not absent", err: sdkErr(404, "Forbidden", "forbidden", ""), want: false},
		{name: "http 404 without code is not absent", err: sdkErr(404, "", "not found", ""), want: false},
		{name: "business code is absent", err: sdkErr(400, "SavedSearchNotExist", "not exist", ""), want: true},
		{name: "404 with business code is absent", err: sdkErr(404, "SavedSearchNotExist", "saved search not exist", ""), want: true},
		{name: "403 with NotFound text is not absent", err: sdkErr(403, "Forbidden", "NotFound in message only", ""), want: false},
		{name: "403 with business code text in data is not absent", err: sdkErr(403, "Forbidden", "denied", `{"errorCode":"SavedSearchNotExist"}`), want: false},
		{name: "500 with NotFound text is not absent", err: sdkErr(500, "InternalError", "NotFound", ""), want: false},
		{name: "plain NotFound text is not absent", err: errors.New("NotFound"), want: false},
		{name: "provider wrapped not found is absent", err: errs.WrapErrorf(errs.NotFoundErr("LogSavedSearch", "p:n"), errs.NotFoundMsg, "resp"), want: true},
		{name: "provider wrapped 403 is not absent", err: errs.WrapErrorf(sdkErr(403, "Forbidden", "NotFound", ""), errs.DefaultErrorMsg, "p:n", "/savedsearches", errs.AlibabaCloudSdkGoERROR), want: false},
		{name: "provider wrapped 404 Forbidden is not absent", err: errs.WrapErrorf(sdkErr(404, "Forbidden", "forbidden", ""), errs.DefaultErrorMsg, "p:n", "/savedsearches", errs.AlibabaCloudSdkGoERROR), want: false},
		{name: "provider wrapped ProjectNotExist is absent", err: errs.WrapErrorf(sdkErr(404, "ProjectNotExist", "project not exist", ""), errs.DefaultErrorMsg, "p:n", "/savedsearches", errs.AlibabaCloudSdkGoERROR), want: true},
		{name: "provider wrapped business code is absent", err: errs.WrapErrorf(sdkErr(404, "SavedSearchNotExist", "missing", ""), errs.DefaultErrorMsg, "p:n", "/savedsearches", errs.AlibabaCloudSdkGoERROR), want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsLogSavedSearchNotFoundError(tc.err); got != tc.want {
				t.Fatalf("IsLogSavedSearchNotFoundError(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}
