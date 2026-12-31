package apig

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitApigOperationsNameValidatorRejectsEmpty(t *testing.T) {
	ds := &operationsDataSource{}
	var schemaResp datasource.SchemaResponse
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics: %v", schemaResp.Diagnostics)
	}
	attr, ok := schemaResp.Schema.Attributes["name"].(datasourceschema.StringAttribute)
	if !ok {
		t.Fatalf("name attribute type = %T, want datasource/schema.StringAttribute", schemaResp.Schema.Attributes["name"])
	}
	for _, tc := range []struct {
		name  string
		value types.String
		want  bool
	}{
		{"empty name is rejected", types.StringValue(""), true},
		{"non-empty name passes", types.StringValue("GetUser"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var resp validator.StringResponse
			for _, v := range attr.Validators {
				v.ValidateString(context.Background(), validator.StringRequest{
					Path:        path.Root("name"),
					ConfigValue: tc.value,
				}, &resp)
			}
			if got := resp.Diagnostics.HasError(); got != tc.want {
				t.Fatalf("name validator diagnostics = %v, want error=%v", resp.Diagnostics, tc.want)
			}
		})
	}
}

func TestUnitApigOperationsItemMatches(t *testing.T) {
	item := map[string]interface{}{
		"operationId": "op-1",
		"name":        "GetUser",
		"method":      "GET",
		"path":        "/users/detail",
	}
	for _, tc := range []struct {
		name    string
		filters operationListFilters
		want    bool
	}{
		{"no filters keep the item", operationListFilters{httpApiId: "api-1"}, true},
		{"composite id match", operationListFilters{httpApiId: "api-1", ids: map[string]bool{"api-1:op-1": true}}, true},
		{"composite id mismatch", operationListFilters{httpApiId: "api-1", ids: map[string]bool{"api-1:op-2": true}}, false},
		{"ids from another api do not match", operationListFilters{httpApiId: "api-2", ids: map[string]bool{"api-1:op-1": true}}, false},
		{"method match", operationListFilters{httpApiId: "api-1", method: "GET"}, true},
		{"method mismatch", operationListFilters{httpApiId: "api-1", method: "POST"}, false},
		{"exact name match", operationListFilters{httpApiId: "api-1", name: "GetUser"}, true},
		{"exact name rejects a prefix", operationListFilters{httpApiId: "api-1", name: "Get"}, false},
		{"name_like prefix", operationListFilters{httpApiId: "api-1", nameLike: "Get"}, true},
		{"name_like rejects a non-prefix substring", operationListFilters{httpApiId: "api-1", nameLike: "User"}, false},
		{"name_like miss", operationListFilters{httpApiId: "api-1", nameLike: "Order"}, false},
		{"path_like prefix", operationListFilters{httpApiId: "api-1", pathLike: "/users"}, true},
		{"path_like rejects a non-prefix substring", operationListFilters{httpApiId: "api-1", pathLike: "/detail"}, false},
		{"path_like miss", operationListFilters{httpApiId: "api-1", pathLike: "/orders"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := operationItemMatches(item, tc.filters); got != tc.want {
				t.Errorf("operationItemMatches() = %v, want %v", got, tc.want)
			}
		})
	}
}

type fakeOperationListPages struct {
	pages     map[string][]interface{}
	totals    map[string]int
	badPage   string
	pagesRead []string
}

func (f *fakeOperationListPages) fetch(query map[string]*string) (map[string]interface{}, error) {
	page := ""
	if query != nil && query["pageNumber"] != nil {
		page = *query["pageNumber"]
	}
	f.pagesRead = append(f.pagesRead, page)
	if page == f.badPage {
		return map[string]interface{}{}, nil
	}
	items := f.pages[page]
	if items == nil {
		items = []interface{}{}
	}
	data := map[string]interface{}{"items": items}
	if total, ok := f.totals[page]; ok {
		data["totalSize"] = total
	}
	return map[string]interface{}{"data": data}, nil
}

func fakeOperationItem(id, method string) map[string]interface{} {
	return map[string]interface{}{
		"operationId": id,
		"name":        "name-" + id,
		"method":      method,
		"path":        "/" + id,
	}
}

func TestUnitApigOperationsListItems(t *testing.T) {
	ctx := context.Background()

	t.Run("short page stops paging and applies every filter", func(t *testing.T) {
		pages := &fakeOperationListPages{pages: map[string][]interface{}{
			"1": {
				fakeOperationItem("op-1", "GET"),
				fakeOperationItem("op-2", "POST"),
			},
		}}
		got, err := operationListItems(ctx, pages.fetch, map[string]*string{}, operationListFilters{httpApiId: "api-1", method: "GET"})
		if err != nil {
			t.Fatalf("operationListItems() error = %v", err)
		}
		if len(got) != 1 || operationRawString(got[0], "operationId") != "op-1" {
			t.Fatalf("operationListItems() = %v, want only op-1", got)
		}
		if len(pages.pagesRead) != 1 {
			t.Fatalf("pagesRead = %v, want a single page", pages.pagesRead)
		}
	})

	t.Run("full pages continue and duplicates across pages are dropped", func(t *testing.T) {
		page1 := make([]interface{}, 0, helper.PageSizeLarge)
		for i := 0; i < helper.PageSizeLarge; i++ {
			page1 = append(page1, fakeOperationItem(fmt.Sprintf("op-%d", i), "GET"))
		}
		pages := &fakeOperationListPages{pages: map[string][]interface{}{
			"1": page1,
			"2": {
				fakeOperationItem("op-0", "GET"),
				fakeOperationItem("op-new", "GET"),
			},
		}}
		got, err := operationListItems(ctx, pages.fetch, map[string]*string{}, operationListFilters{httpApiId: "api-1"})
		if err != nil {
			t.Fatalf("operationListItems() error = %v", err)
		}
		if len(got) != helper.PageSizeLarge+1 {
			t.Fatalf("len(operationListItems()) = %d, want %d", len(got), helper.PageSizeLarge+1)
		}
		if len(pages.pagesRead) != 2 {
			t.Fatalf("pagesRead = %v, want two pages", pages.pagesRead)
		}
	})

	t.Run("short pages continue while totalSize is not reached", func(t *testing.T) {
		pages := &fakeOperationListPages{
			pages: map[string][]interface{}{
				"1": {fakeOperationItem("op-1", "GET"), fakeOperationItem("op-2", "GET")},
				"2": {fakeOperationItem("op-3", "GET"), fakeOperationItem("op-4", "GET")},
				"3": {fakeOperationItem("op-5", "GET")},
			},
			totals: map[string]int{"1": 5, "2": 5, "3": 5},
		}
		got, err := operationListItems(ctx, pages.fetch, map[string]*string{}, operationListFilters{httpApiId: "api-1"})
		if err != nil {
			t.Fatalf("operationListItems() error = %v", err)
		}
		if len(got) != 5 {
			t.Fatalf("len(operationListItems()) = %d, want 5", len(got))
		}
		if len(pages.pagesRead) != 3 {
			t.Fatalf("pagesRead = %v, want three pages", pages.pagesRead)
		}
	})

	t.Run("duplicates across pages do not stop pagination before totalSize is covered", func(t *testing.T) {
		page1 := make([]interface{}, 0, 60)
		for i := 0; i < 60; i++ {
			page1 = append(page1, fakeOperationItem(fmt.Sprintf("op-%d", i), "GET"))
		}
		page2 := make([]interface{}, 0, 40)
		for i := 0; i < 10; i++ {
			page2 = append(page2, fakeOperationItem(fmt.Sprintf("op-%d", i), "GET"))
		}
		for i := 60; i < 90; i++ {
			page2 = append(page2, fakeOperationItem(fmt.Sprintf("op-%d", i), "GET"))
		}
		page3 := make([]interface{}, 0, 10)
		for i := 90; i < 100; i++ {
			page3 = append(page3, fakeOperationItem(fmt.Sprintf("op-%d", i), "GET"))
		}
		pages := &fakeOperationListPages{
			pages:  map[string][]interface{}{"1": page1, "2": page2, "3": page3},
			totals: map[string]int{"1": 100, "2": 100, "3": 100},
		}
		got, err := operationListItems(ctx, pages.fetch, map[string]*string{}, operationListFilters{httpApiId: "api-1"})
		if err != nil {
			t.Fatalf("operationListItems() error = %v", err)
		}
		if len(got) != 100 {
			t.Fatalf("len(operationListItems()) = %d, want 100", len(got))
		}
		if len(pages.pagesRead) != 3 {
			t.Fatalf("pagesRead = %v, want three pages", pages.pagesRead)
		}
	})

	t.Run("a page of repeated operation IDs still advances to later pages", func(t *testing.T) {
		page1 := make([]interface{}, 0, 50)
		for i := 0; i < 50; i++ {
			page1 = append(page1, fakeOperationItem(fmt.Sprintf("op-%d", i), "GET"))
		}
		page2 := make([]interface{}, 0, 50)
		for i := 0; i < 50; i++ {
			page2 = append(page2, fakeOperationItem(fmt.Sprintf("op-%d", i), "GET"))
		}
		page3 := make([]interface{}, 0, 50)
		for i := 50; i < 100; i++ {
			page3 = append(page3, fakeOperationItem(fmt.Sprintf("op-%d", i), "GET"))
		}
		pages := &fakeOperationListPages{
			pages:  map[string][]interface{}{"1": page1, "2": page2, "3": page3},
			totals: map[string]int{"1": 100, "2": 100, "3": 100},
		}
		got, err := operationListItems(ctx, pages.fetch, map[string]*string{}, operationListFilters{httpApiId: "api-1"})
		if err != nil {
			t.Fatalf("operationListItems() error = %v", err)
		}
		if len(got) != 100 {
			t.Fatalf("len(operationListItems()) = %d, want 100", len(got))
		}
		if len(pages.pagesRead) != 3 {
			t.Fatalf("pagesRead = %v, want three pages", pages.pagesRead)
		}
	})

	t.Run("ids filter uses the composite id", func(t *testing.T) {
		pages := &fakeOperationListPages{pages: map[string][]interface{}{
			"1": {
				fakeOperationItem("op-1", "GET"),
				fakeOperationItem("op-2", "GET"),
			},
		}}
		filters := operationListFilters{httpApiId: "api-1", ids: map[string]bool{"api-1:op-2": true}}
		got, err := operationListItems(ctx, pages.fetch, map[string]*string{}, filters)
		if err != nil {
			t.Fatalf("operationListItems() error = %v", err)
		}
		if len(got) != 1 || operationRawString(got[0], "operationId") != "op-2" {
			t.Fatalf("operationListItems() = %v, want only op-2", got)
		}
	})

	t.Run("items without an operationId are skipped", func(t *testing.T) {
		pages := &fakeOperationListPages{pages: map[string][]interface{}{
			"1": {
				map[string]interface{}{"name": "name-missing-id", "method": "GET", "path": "/missing"},
				fakeOperationItem("op-1", "GET"),
			},
		}}
		got, err := operationListItems(ctx, pages.fetch, map[string]*string{}, operationListFilters{httpApiId: "api-1"})
		if err != nil {
			t.Fatalf("operationListItems() error = %v", err)
		}
		if len(got) != 1 || operationRawString(got[0], "operationId") != "op-1" {
			t.Fatalf("operationListItems() = %v, want only op-1", got)
		}
	})

	t.Run("empty result yields no operations", func(t *testing.T) {
		pages := &fakeOperationListPages{}
		got, err := operationListItems(ctx, pages.fetch, map[string]*string{}, operationListFilters{httpApiId: "api-1"})
		if err != nil {
			t.Fatalf("operationListItems() error = %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("len(operationListItems()) = %d, want 0", len(got))
		}
	})

	t.Run("missing data object fails the read", func(t *testing.T) {
		pages := &fakeOperationListPages{badPage: "1"}
		_, err := operationListItems(ctx, pages.fetch, map[string]*string{}, operationListFilters{httpApiId: "api-1"})
		if err == nil || !strings.Contains(err.Error(), "no data object") {
			t.Fatalf("operationListItems() error = %v, want missing data object", err)
		}
	})

	t.Run("non-array items fail the read", func(t *testing.T) {
		fetch := func(map[string]*string) (map[string]interface{}, error) {
			return map[string]interface{}{"data": map[string]interface{}{"items": "not-an-array"}}, nil
		}
		_, err := operationListItems(ctx, fetch, map[string]*string{}, operationListFilters{httpApiId: "api-1"})
		if err == nil || !strings.Contains(err.Error(), "non-array items") {
			t.Fatalf("operationListItems() error = %v, want non-array items error", err)
		}
	})

	t.Run("missing items fail the read", func(t *testing.T) {
		fetch := func(map[string]*string) (map[string]interface{}, error) {
			return map[string]interface{}{"data": map[string]interface{}{"totalSize": 0}}, nil
		}
		_, err := operationListItems(ctx, fetch, map[string]*string{}, operationListFilters{httpApiId: "api-1"})
		if err == nil || !strings.Contains(err.Error(), "no items array") {
			t.Fatalf("operationListItems() error = %v, want missing items error", err)
		}
	})

	t.Run("page size is sent with the page number", func(t *testing.T) {
		pages := &fakeOperationListPages{pages: map[string][]interface{}{}}
		query := map[string]*string{}
		if _, err := operationListItems(ctx, pages.fetch, query, operationListFilters{httpApiId: "api-1"}); err != nil {
			t.Fatalf("operationListItems() error = %v", err)
		}
		if query["pageSize"] == nil || *query["pageSize"] != strconv.Itoa(helper.PageSizeLarge) {
			t.Fatalf("query pageSize = %v, want %d", query["pageSize"], helper.PageSizeLarge)
		}
	})
}
