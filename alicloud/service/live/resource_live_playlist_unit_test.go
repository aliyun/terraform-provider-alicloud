package live

import (
	"context"
	"encoding/json"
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
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// White-box tests for the private helpers of alicloud_live_playlist.
// livePlaylistListItems, livePlaylistFind, livePlaylistProgramConfigJSON,
// livePlaylistProgramItemsJSON, livePlaylistFailedItems,
// livePlaylistWriteWhenStopped and livePlaylistLoggableResponse are unexported,
// and the public ACC file can only observe real service responses, so request
// encoding, identity filtering, pagination, failed-item parsing and in-use retry
// boundaries are covered here with fixed HTTP responses. This is the single
// internal test file for the resource implementation.
func livePlaylistUnitClient(t *testing.T, handler http.Handler) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(name, "")
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-test-access-key").
		SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatalf("building the credential: %s", err)
	}
	endpoints := new(sync.Map)
	endpoints.Store("live", endpoint)
	client, err := tfclient.NewClient(&config.Config{
		AccessKey:            "unit-test-access-key",
		SecretKey:            "unit-test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-shanghai",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	})
	if err != nil {
		t.Fatalf("building the client: %s", err)
	}
	return client
}

func TestUnitLivePlaylistSchemaValidators(t *testing.T) {
	r := NewLivePlaylistResource()
	var schemaResp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", schemaResp.Diagnostics)
	}
	check := func(name string, validators []validator.String) {
		t.Helper()
		rejected := false
		for _, v := range validators {
			var resp validator.StringResponse
			v.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root(name),
				ConfigValue: types.StringValue(""),
			}, &resp)
			if resp.Diagnostics.HasError() {
				rejected = true
			}
		}
		if !rejected {
			t.Fatalf("%s must reject an explicit empty string", name)
		}
		for _, v := range validators {
			var resp validator.StringResponse
			v.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root(name),
				ConfigValue: types.StringValue("value"),
			}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("%s must accept a non-empty value: %v", name, resp.Diagnostics)
			}
		}
	}
	for _, name := range []string{"caster_id", "program_name"} {
		attr, ok := schemaResp.Schema.Attributes[name].(schema.StringAttribute)
		if !ok {
			t.Fatalf("%s is not a string attribute", name)
		}
		check(name, attr.Validators)
	}
	block, ok := schemaResp.Schema.Blocks["program_items"].(schema.ListNestedBlock)
	if !ok {
		t.Fatalf("program_items is not a ListNestedBlock")
	}
	for _, name := range []string{"item_name", "resource_type", "resource_value"} {
		attr, ok := block.NestedObject.Attributes[name].(schema.StringAttribute)
		if !ok {
			t.Fatalf("program_items.%s is not a string attribute", name)
		}
		check(name, attr.Validators)
	}
	resourceValueAttr, ok := block.NestedObject.Attributes["resource_value"].(schema.StringAttribute)
	if !ok {
		t.Fatal("program_items.resource_value is not a string attribute")
	}
	if !resourceValueAttr.Sensitive {
		t.Fatal("program_items.resource_value must be marked Sensitive")
	}
	statusAttr, ok := schemaResp.Schema.Attributes["status"].(schema.StringAttribute)
	if !ok {
		t.Fatal("status is not a string attribute")
	}
	statusRejected := false
	for _, v := range statusAttr.Validators {
		var resp validator.StringResponse
		v.ValidateString(context.Background(), validator.StringRequest{
			Path:        path.Root("status"),
			ConfigValue: types.StringValue("Bogus"),
		}, &resp)
		if resp.Diagnostics.HasError() {
			statusRejected = true
		}
	}
	if !statusRejected {
		t.Fatal("status must reject values outside Running and Stopped")
	}
	for _, value := range []string{livePlaylistStatusRunning, livePlaylistStatusStopped} {
		for _, v := range statusAttr.Validators {
			var resp validator.StringResponse
			v.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("status"),
				ConfigValue: types.StringValue(value),
			}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("status must accept %s: %v", value, resp.Diagnostics)
			}
		}
	}
}

func TestUnitLivePlaylistListItemsIdentityAndOrder(t *testing.T) {
	client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the request form: %v", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if action := r.Form.Get("Action"); action != "ListPlaylistItems" {
			t.Errorf("Action = %q, want ListPlaylistItems", action)
		}
		if programID := r.Form.Get("ProgramId"); programID != "program-a" {
			t.Errorf("ProgramId = %q, want program-a", programID)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"RequestId":"req","Total":3,"ProgramItems":[
			{"ProgramId":"program-a","ProgramItemId":"item-a1","ProgramItemName":"a1","ResourceType":"vod","ResourceValue":"media-a1","Index":2},
			{"ProgramId":"program-b","ProgramItemId":"item-b1","ProgramItemName":"b1","ResourceType":"vod","ResourceValue":"media-b1","Index":1},
			{"ProgramId":"program-a","ProgramItemId":"item-a2","ProgramItemName":"a2","ResourceType":"vod","ResourceValue":"media-a2","Index":1}
		]}`)
	}))

	items, err := livePlaylistListItems(context.Background(), client, "program-a")
	if err != nil {
		t.Fatalf("listing playlist items: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2 items of program-a", len(items))
	}
	if items[0].ItemName.ValueString() != "a2" || items[0].ProgramItemId.ValueString() != "item-a2" {
		t.Fatalf("items[0] = %+v, want the item with Index 1 (a2)", items[0])
	}
	if items[1].ItemName.ValueString() != "a1" || items[1].ResourceValue.ValueString() != "media-a1" {
		t.Fatalf("items[1] = %+v, want the item with Index 2 (a1)", items[1])
	}
	if items[0].Index.ValueInt64() != 1 || items[1].Index.ValueInt64() != 2 {
		t.Fatalf("item indexes = %v/%v, want 1/2", items[0].Index, items[1].Index)
	}
}

func TestUnitLivePlaylistListItemsIdentityRejection(t *testing.T) {
	t.Run("missing ProgramId", func(t *testing.T) {
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"RequestId":"req","Total":1,"ProgramItems":[
				{"ProgramItemId":"item-1","ProgramItemName":"a1","ResourceType":"vod","ResourceValue":"media-a1","Index":1}
			]}`)
		}))
		if _, err := livePlaylistListItems(context.Background(), client, "program-a"); err == nil || !strings.Contains(err.Error(), "without ProgramId") {
			t.Fatalf("error = %v, want an error about the missing ProgramId", err)
		}
	})
	t.Run("other playlist only", func(t *testing.T) {
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"RequestId":"req","Total":1,"ProgramItems":[
				{"ProgramId":"program-b","ProgramItemId":"item-b1","ProgramItemName":"b1","ResourceType":"vod","ResourceValue":"media-b1","Index":1}
			]}`)
		}))
		items, err := livePlaylistListItems(context.Background(), client, "program-a")
		if err != nil {
			t.Fatalf("listing playlist items: %v", err)
		}
		if len(items) != 0 {
			t.Fatalf("got %d items, want none of another playlist to enter the state", len(items))
		}
	})
}

func TestUnitLivePlaylistFindAcrossPages(t *testing.T) {
	var calls int32
	client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the request form: %v", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		atomic.AddInt32(&calls, 1)
		if action := r.Form.Get("Action"); action != "ListPlaylist" {
			t.Errorf("Action = %q, want ListPlaylist", action)
		}
		page := r.Form.Get("Page")
		list := make([]map[string]interface{}, 0)
		total := 25
		if page == "1" {
			for i := 0; i < 20; i++ {
				list = append(list, map[string]interface{}{
					"ProgramId": fmt.Sprintf("other-%02d", i),
					"Status":    0,
				})
			}
		} else {
			list = append(list, map[string]interface{}{
				"ProgramId":   "program-a",
				"ProgramName": "target-name",
				"CasterId":    "caster-a",
				"Status":      1,
			})
			for i := 0; i < 4; i++ {
				list = append(list, map[string]interface{}{"ProgramId": fmt.Sprintf("tail-%d", i), "Status": 0})
			}
		}
		payload, _ := json.Marshal(map[string]interface{}{"RequestId": "req", "ProgramList": list, "Total": total})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(payload)
	}))

	entry, found, err := livePlaylistFind(context.Background(), client, "program-a")
	if err != nil {
		t.Fatalf("finding playlist: %v", err)
	}
	if !found {
		t.Fatal("playlist not found across pages")
	}
	if name, _ := livePlaylistRawString(entry, "ProgramName"); name != "target-name" {
		t.Fatalf("ProgramName = %q, want target-name", name)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("ListPlaylist calls = %d, want 2", got)
	}
}

func TestUnitLivePlaylistDescribeListItemsNotFound(t *testing.T) {
	t.Run("list items not found reports playlist disappearance", func(t *testing.T) {
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parsing the request form: %v", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "ListPlaylist":
				fmt.Fprint(w, `{"RequestId":"req","ProgramList":[{"ProgramId":"program-a","Status":0,"CasterId":"caster-a"}],"Total":1}`)
			case "ListPlaylistItems":
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, `{"Code":"PlayListNotFound","Message":"missing","RequestId":"req"}`)
			default:
				t.Errorf("unexpected action %q", r.Form.Get("Action"))
			}
		}))
		_, found, err := livePlaylistDescribe(context.Background(), client, "program-a")
		if err != nil || found {
			t.Fatalf("found=%v err=%v, want playlist disappearance without error", found, err)
		}
	})

	t.Run("list items other errors keep the list items action context", func(t *testing.T) {
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parsing the request form: %v", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "ListPlaylist":
				fmt.Fprint(w, `{"RequestId":"req","ProgramList":[{"ProgramId":"program-a","Status":0,"CasterId":"caster-a"}],"Total":1}`)
			case "ListPlaylistItems":
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprint(w, `{"Code":"InternalError","Message":"boom","RequestId":"req"}`)
			default:
				t.Errorf("unexpected action %q", r.Form.Get("Action"))
			}
		}))
		_, found, err := livePlaylistDescribe(context.Background(), client, "program-a")
		if err == nil || !strings.Contains(err.Error(), "ListPlaylistItems") {
			t.Fatalf("error = %v, want the ListPlaylistItems failure", err)
		}
		if found {
			t.Fatal("found must be false on describe error")
		}
	})
}

func TestUnitLivePlaylistFindPaginationIntegrity(t *testing.T) {
	t.Run("overlapping pages reach target on later page", func(t *testing.T) {
		var calls int32
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parsing the request form: %v", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			page := int(atomic.AddInt32(&calls, 1))
			var entries []map[string]interface{}
			switch page {
			case 1:
				entries = livePlaylistUnitEntries("other", 20)
			case 2:
				entries = append(livePlaylistUnitEntries("other", 2), livePlaylistUnitEntries("new", 3)...)
			default:
				entries = []map[string]interface{}{
					{"ProgramId": "program-a", "ProgramName": "target-name", "Status": 1},
					{"ProgramId": "tail-01", "Status": 0},
					{"ProgramId": "tail-02", "Status": 0},
				}
			}
			payload, _ := json.Marshal(map[string]interface{}{"RequestId": "req", "ProgramList": entries, "Total": 25})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(payload)
		}))

		entry, found, err := livePlaylistFind(context.Background(), client, "program-a")
		if err != nil {
			t.Fatalf("finding playlist: %v", err)
		}
		if !found {
			t.Fatal("playlist not found on page 3")
		}
		if name, _ := livePlaylistRawString(entry, "ProgramName"); name != "target-name" {
			t.Fatalf("ProgramName = %q, want target-name", name)
		}
		if got := atomic.LoadInt32(&calls); got != 3 {
			t.Fatalf("ListPlaylist calls = %d, want 3", got)
		}
	})

	t.Run("empty page after partial scan reports absent", func(t *testing.T) {
		var calls int32
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			page := atomic.AddInt32(&calls, 1)
			var entries []map[string]interface{}
			if page == 1 {
				entries = livePlaylistUnitEntries("other", 20)
			}
			payload, _ := json.Marshal(map[string]interface{}{"RequestId": "req", "ProgramList": entries, "Total": 40})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(payload)
		}))
		_, found, err := livePlaylistFind(context.Background(), client, "program-a")
		if err != nil || found {
			t.Fatalf("found=%v err=%v, want absent without error", found, err)
		}
		if got := atomic.LoadInt32(&calls); got != 2 {
			t.Fatalf("ListPlaylist calls = %d, want 2", got)
		}
	})

	t.Run("low total does not stop before target on later page", func(t *testing.T) {
		var calls int32
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			page := int(atomic.AddInt32(&calls, 1))
			var entries []map[string]interface{}
			if page == 1 {
				entries = livePlaylistUnitEntries("other", 20)
			} else {
				entries = []map[string]interface{}{{"ProgramId": "program-a", "ProgramName": "target-name", "Status": 0}}
			}
			payload, _ := json.Marshal(map[string]interface{}{"RequestId": "req", "ProgramList": entries, "Total": 20})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(payload)
		}))
		entry, found, err := livePlaylistFind(context.Background(), client, "program-a")
		if err != nil {
			t.Fatalf("finding playlist: %v", err)
		}
		if !found {
			t.Fatal("playlist not found on page 2 despite low Total")
		}
		if name, _ := livePlaylistRawString(entry, "ProgramName"); name != "target-name" {
			t.Fatalf("ProgramName = %q, want target-name", name)
		}
		if got := atomic.LoadInt32(&calls); got != 2 {
			t.Fatalf("ListPlaylist calls = %d, want 2", got)
		}
	})

	t.Run("short page with total met reports absent", func(t *testing.T) {
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			payload, _ := json.Marshal(map[string]interface{}{"RequestId": "req", "ProgramList": livePlaylistUnitEntries("other", 5), "Total": 5})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(payload)
		}))
		_, found, err := livePlaylistFind(context.Background(), client, "program-a")
		if err != nil || found {
			t.Fatalf("found=%v err=%v, want absent without error", found, err)
		}
	})

	t.Run("repeated page fails", func(t *testing.T) {
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			payload, _ := json.Marshal(map[string]interface{}{"RequestId": "req", "ProgramList": livePlaylistUnitEntries("other", 20), "Total": 40})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(payload)
		}))
		_, found, err := livePlaylistFind(context.Background(), client, "program-a")
		if err == nil || !strings.Contains(err.Error(), "pagination did not advance") {
			t.Fatalf("error = %v, want the pagination did not advance error", err)
		}
		if found {
			t.Fatal("found must be false on pagination error")
		}
	})

	t.Run("first empty page with positive total reports absent", func(t *testing.T) {
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			payload, _ := json.Marshal(map[string]interface{}{"RequestId": "req", "ProgramList": []map[string]interface{}{}, "Total": 5})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(payload)
		}))
		_, found, err := livePlaylistFind(context.Background(), client, "program-a")
		if err != nil || found {
			t.Fatalf("found=%v err=%v, want absent without error", found, err)
		}
	})

	t.Run("empty page with zero total reports absent", func(t *testing.T) {
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			payload, _ := json.Marshal(map[string]interface{}{"RequestId": "req", "ProgramList": []map[string]interface{}{}, "Total": 0})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(payload)
		}))
		_, found, err := livePlaylistFind(context.Background(), client, "program-a")
		if err != nil || found {
			t.Fatalf("found=%v err=%v, want absent without error", found, err)
		}
	})

	t.Run("entry without ProgramId fails", func(t *testing.T) {
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			payload, _ := json.Marshal(map[string]interface{}{"RequestId": "req", "ProgramList": []map[string]interface{}{{"Status": 0}}, "Total": 1})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(payload)
		}))
		_, found, err := livePlaylistFind(context.Background(), client, "program-a")
		if err == nil || !strings.Contains(err.Error(), "without ProgramId") {
			t.Fatalf("error = %v, want the missing ProgramId error", err)
		}
		if found {
			t.Fatal("found must be false on malformed response")
		}
	})
}

func TestUnitLivePlaylistFindAbsentResults(t *testing.T) {
	t.Run("not found code", func(t *testing.T) {
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"Code":"PlayListNotFound","Message":"missing","RequestId":"req"}`)
		}))
		_, found, err := livePlaylistFind(context.Background(), client, "program-a")
		if err != nil || found {
			t.Fatalf("found=%v err=%v, want not found without error", found, err)
		}
	})
	t.Run("no matching entry", func(t *testing.T) {
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"RequestId":"req","ProgramList":[{"ProgramId":"other","Status":0}],"Total":1}`)
		}))
		_, found, err := livePlaylistFind(context.Background(), client, "program-a")
		if err != nil || found {
			t.Fatalf("found=%v err=%v, want not found without error", found, err)
		}
	})
}

func TestUnitLivePlaylistRequestEncoding(t *testing.T) {
	items, err := livePlaylistProgramItemsJSON([]livePlaylistProgramItemModel{{
		ItemName:      types.StringValue("item1"),
		ResourceType:  types.StringValue("vod"),
		ResourceValue: types.StringValue("media-a"),
	}})
	if err != nil {
		t.Fatalf("encoding items: %v", err)
	}
	if items != `[{"ItemName":"item1","ResourceType":"vod","ResourceValue":"media-a"}]` {
		t.Fatalf("items json = %s", items)
	}
	if _, err := livePlaylistProgramItemsJSON([]livePlaylistProgramItemModel{{ItemName: types.StringNull()}}); err == nil {
		t.Fatal("unknown item fields must be rejected")
	}

	configWithZero, err := livePlaylistProgramConfigJSON(types.StringValue("playlist"), types.Int64Value(0))
	if err != nil {
		t.Fatalf("encoding program config: %v", err)
	}
	if configWithZero != `{"ProgramName":"playlist","RepeatNumber":0}` {
		t.Fatalf("program config json = %s", configWithZero)
	}
	repeatOnly, err := livePlaylistProgramConfigJSON(types.StringUnknown(), types.Int64Value(-1))
	if err != nil {
		t.Fatalf("encoding program config: %v", err)
	}
	if repeatOnly != `{"RepeatNumber":-1}` {
		t.Fatalf("program config json = %s", repeatOnly)
	}
	omitted, err := livePlaylistProgramConfigJSON(types.StringUnknown(), types.Int64Unknown())
	if err != nil || omitted != "" {
		t.Fatalf("omitted program config = %q, err=%v", omitted, err)
	}

	plan := livePlaylistResourceModel{ProgramName: types.StringValue("playlist"), RepeatNumber: types.Int64Value(1)}
	state := livePlaylistResourceModel{ProgramName: types.StringValue("playlist"), RepeatNumber: types.Int64Value(1)}
	if livePlaylistProgramConfigChanged(plan, state) {
		t.Fatal("equal program name and repeat number must not report a change")
	}
	state.RepeatNumber = types.Int64Value(2)
	if !livePlaylistProgramConfigChanged(plan, state) {
		t.Fatal("a changed repeat number must report a change")
	}
	unknownPlan := livePlaylistResourceModel{ProgramName: types.StringUnknown(), RepeatNumber: types.Int64Unknown()}
	if livePlaylistProgramConfigChanged(unknownPlan, livePlaylistResourceModel{ProgramName: types.StringValue("x"), RepeatNumber: types.Int64Value(1)}) {
		t.Fatal("unknown planned values must not report a change")
	}
}

func TestUnitLivePlaylistProgramItemsEqual(t *testing.T) {
	item := livePlaylistProgramItemModel{
		ItemName:      types.StringValue("item1"),
		ResourceType:  types.StringValue("vod"),
		ResourceValue: types.StringValue("media-a"),
		ProgramItemId: types.StringValue("computed-id"),
		Index:         types.Int64Value(1),
	}
	same := item
	same.ProgramItemId = types.StringValue("other-computed-id")
	if !livePlaylistProgramItemsEqual([]livePlaylistProgramItemModel{item}, []livePlaylistProgramItemModel{same}) {
		t.Fatal("computed subfields must not affect the items comparison")
	}
	changed := item
	changed.ResourceValue = types.StringValue("media-b")
	if livePlaylistProgramItemsEqual([]livePlaylistProgramItemModel{item}, []livePlaylistProgramItemModel{changed}) {
		t.Fatal("a changed resource value must report a difference")
	}
	if livePlaylistProgramItemsEqual([]livePlaylistProgramItemModel{item}, nil) {
		t.Fatal("item count changes must report a difference")
	}
}

func TestUnitLivePlaylistFailedItems(t *testing.T) {
	response := map[string]interface{}{
		"Items": map[string]interface{}{
			"FailedItems": []interface{}{
				map[string]interface{}{"ItemId": "id-1", "ItemName": "item1"},
			},
			"SuccessItems": []interface{}{
				map[string]interface{}{"ItemId": "id-2", "ItemName": "item2"},
			},
		},
	}
	failed, err := livePlaylistFailedItems(response)
	if err != nil {
		t.Fatalf("parsing failed items: %v", err)
	}
	if len(failed) != 1 || failed[0] != "item1 (id-1)" {
		t.Fatalf("failed items = %v, want [item1 (id-1)]", failed)
	}
	if failed, err := livePlaylistFailedItems(map[string]interface{}{"ProgramId": "program-a"}); err != nil || len(failed) != 0 {
		t.Fatalf("missing Items node: failed=%v err=%v, want no failures", failed, err)
	}
	single := map[string]interface{}{
		"Items": map[string]interface{}{
			"FailedItems": map[string]interface{}{
				"FailedItem": []interface{}{
					map[string]interface{}{"ItemName": "item9"},
				},
			},
		},
	}
	failed, err = livePlaylistFailedItems(single)
	if err != nil || len(failed) != 1 || failed[0] != "item9" {
		t.Fatalf("single-item failed list: failed=%v err=%v", failed, err)
	}
}

func TestUnitLivePlaylistWriteWhenStoppedRetriesInUse(t *testing.T) {
	t.Run("stop then retry succeeds", func(t *testing.T) {
		var actions []string
		var mu sync.Mutex
		var editCalls int32
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parsing the request form: %v", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			action := r.Form.Get("Action")
			mu.Lock()
			actions = append(actions, action)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			switch action {
			case "EditPlaylist":
				if atomic.AddInt32(&editCalls, 1) == 1 {
					w.WriteHeader(http.StatusBadRequest)
					fmt.Fprint(w, `{"Code":"IncorrectPlaylistStatus.Inuse","Message":"busy","RequestId":"req"}`)
					return
				}
				fmt.Fprint(w, `{"ProgramId":"program-a","RequestId":"req"}`)
			case "StopPlaylist":
				fmt.Fprint(w, `{"ProgramId":"program-a","RequestId":"req"}`)
			case "ListPlaylist":
				fmt.Fprint(w, `{"RequestId":"req","Total":1,"ProgramList":[{"ProgramId":"program-a","Status":0,"CasterId":"caster-a"}]}`)
			default:
				t.Errorf("unexpected action %q", action)
			}
		}))
		response, err := livePlaylistWriteWhenStopped(context.Background(), client, "program-a", "EditPlaylist",
			map[string]interface{}{"ProgramId": "program-a"}, time.Now().Add(20*time.Second))
		if err != nil {
			t.Fatalf("retrying after stop: %v", err)
		}
		if programID, _ := livePlaylistRawString(response, "ProgramId"); programID != "program-a" {
			t.Fatalf("response ProgramId = %q", programID)
		}
		mu.Lock()
		got := strings.Join(actions, ",")
		mu.Unlock()
		if got != "EditPlaylist,StopPlaylist,ListPlaylist,EditPlaylist" {
			t.Fatalf("actions = %s, want stop and one retry", got)
		}
	})
	t.Run("internal error on a stale running playlist stops and retries", func(t *testing.T) {
		var actions []string
		var mu sync.Mutex
		var editCalls int32
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parsing the request form: %v", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			action := r.Form.Get("Action")
			mu.Lock()
			actions = append(actions, action)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			switch action {
			case "EditPlaylist":
				// The write retry policy retries one generic 500 before the
				// stop-and-retry loop takes over.
				if atomic.AddInt32(&editCalls, 1) <= 2 {
					w.WriteHeader(http.StatusInternalServerError)
					fmt.Fprint(w, `{"Code":"InternalError","Message":"null, please try again later.","RequestId":"req"}`)
					return
				}
				fmt.Fprint(w, `{"ProgramId":"program-a","RequestId":"req"}`)
			case "StopPlaylist":
				fmt.Fprint(w, `{"ProgramId":"program-a","RequestId":"req"}`)
			case "ListPlaylist":
				fmt.Fprint(w, `{"RequestId":"req","Total":1,"ProgramList":[{"ProgramId":"program-a","Status":0,"CasterId":"caster-a"}]}`)
			default:
				t.Errorf("unexpected action %q", action)
			}
		}))
		response, err := livePlaylistWriteWhenStopped(context.Background(), client, "program-a", "EditPlaylist",
			map[string]interface{}{"ProgramId": "program-a"}, time.Now().Add(30*time.Second))
		if err != nil {
			t.Fatalf("retrying after internal error: %v", err)
		}
		if programID, _ := livePlaylistRawString(response, "ProgramId"); programID != "program-a" {
			t.Fatalf("response ProgramId = %q", programID)
		}
		mu.Lock()
		got := strings.Join(actions, ",")
		mu.Unlock()
		if got != "EditPlaylist,EditPlaylist,StopPlaylist,ListPlaylist,EditPlaylist" {
			t.Fatalf("actions = %s, want two failed edits, stop, one stopped read and a successful retry", got)
		}
	})
	t.Run("persistent in use is bounded", func(t *testing.T) {
		var editCalls int32
		client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parsing the request form: %v", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "EditPlaylist":
				atomic.AddInt32(&editCalls, 1)
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"Code":"IncorrectPlaylistStatus.Inuse","Message":"busy","RequestId":"req"}`)
			case "StopPlaylist":
				fmt.Fprint(w, `{"ProgramId":"program-a","RequestId":"req"}`)
			case "ListPlaylist":
				fmt.Fprint(w, `{"RequestId":"req","Total":1,"ProgramList":[{"ProgramId":"program-a","Status":0,"CasterId":"caster-a"}]}`)
			}
		}))
		_, err := livePlaylistWriteWhenStopped(context.Background(), client, "program-a", "EditPlaylist",
			map[string]interface{}{"ProgramId": "program-a"}, time.Now().Add(20*time.Second))
		if err == nil || !strings.Contains(err.Error(), "still in use") {
			t.Fatalf("error = %v, want actionable persistent in-use guidance", err)
		}
		if got := atomic.LoadInt32(&editCalls); got != 3 {
			t.Fatalf("EditPlaylist calls = %d, want 3 (initial plus two bounded retries)", got)
		}
	})
}

func TestUnitLivePlaylistLogRedaction(t *testing.T) {
	t.Run("request media urls", func(t *testing.T) {
		request := map[string]interface{}{
			"RegionId":     "cn-shanghai",
			"CasterId":     "caster-a",
			"ProgramItems": `[{"ItemName":"url-item","ResourceType":"url","ResourceValue":"https://user:secret@example.com/video.mp4?auth_key=abc123"},{"ItemName":"vod-item","ResourceType":"vod","ResourceValue":"media-a"}]`,
		}
		logged := livePlaylistLoggableRequest(livePlaylistActionAddPlaylistItems, request)
		items, ok := logged["ProgramItems"].(string)
		if !ok {
			t.Fatalf("logged ProgramItems type = %T, want string", logged["ProgramItems"])
		}
		if strings.Contains(items, "auth_key") || strings.Contains(items, "secret") {
			t.Fatalf("logged ProgramItems leaked the media url: %s", items)
		}
		if !strings.Contains(items, "url-item") || !strings.Contains(items, "media-a") {
			t.Fatalf("logged ProgramItems lost non-secret fields: %s", items)
		}
		raw, _ := request["ProgramItems"].(string)
		if !strings.Contains(raw, "auth_key") {
			t.Fatal("the original request must not be modified")
		}
		if got := livePlaylistLoggableRequest(livePlaylistActionListPlaylist, request); got["ProgramItems"] != request["ProgramItems"] {
			t.Fatal("actions without media items must log the request unchanged")
		}
		if got := livePlaylistLoggableRequest(livePlaylistActionEditPlaylist, map[string]interface{}{"ProgramItems": "not-json"}); got["ProgramItems"] != livePlaylistRedactedURL {
			t.Fatalf("unparsable ProgramItems must be redacted, got %v", got["ProgramItems"])
		}
	})
	t.Run("response media urls", func(t *testing.T) {
		response := map[string]interface{}{
			"RequestId": "req",
			"ProgramItems": []interface{}{
				map[string]interface{}{"ProgramId": "program-a", "ProgramItemName": "url-item", "ResourceType": "url", "ResourceValue": "https://example.com/video.mp4?token=secret", "Index": 0},
				map[string]interface{}{"ProgramId": "program-a", "ProgramItemName": "vod-item", "ResourceType": "vod", "ResourceValue": "media-a", "Index": 1},
			},
		}
		logged := livePlaylistLoggableResponse(livePlaylistActionListPlaylistItems, response)
		items, ok := logged["ProgramItems"].([]interface{})
		if !ok || len(items) != 2 {
			t.Fatalf("logged ProgramItems = %#v, want two entries", logged["ProgramItems"])
		}
		first := items[0].(map[string]interface{})
		if first["ResourceValue"] != livePlaylistRedactedURL {
			t.Fatalf("url ResourceValue was not redacted: %v", first["ResourceValue"])
		}
		second := items[1].(map[string]interface{})
		if second["ResourceValue"] != "media-a" {
			t.Fatalf("vod ResourceValue must be preserved, got %v", second["ResourceValue"])
		}
		original := response["ProgramItems"].([]interface{})[0].(map[string]interface{})
		if original["ResourceValue"] != "https://example.com/video.mp4?token=secret" {
			t.Fatal("the original response must not be modified")
		}
	})
	t.Run("start response stream info", func(t *testing.T) {
		response := map[string]interface{}{
			"ProgramId": "program-a",
			"StreamInfo": map[string]interface{}{
				"DomainName": "example.com",
				"StreamName": "liveStream",
			},
		}
		filtered := livePlaylistLoggableResponse(livePlaylistActionStartPlaylist, response)
		if _, ok := filtered["StreamInfo"]; ok {
			t.Fatal("StartPlaylist StreamInfo must not be logged")
		}
		if filtered["ProgramId"] != "program-a" {
			t.Fatalf("ProgramId was dropped from the loggable response: %v", filtered)
		}
		other := livePlaylistLoggableResponse(livePlaylistActionListPlaylist, response)
		if _, ok := other["StreamInfo"]; !ok {
			t.Fatal("responses of other actions must be logged unchanged")
		}
	})
}

func TestUnitLivePlaylistDeleteWaitIgnoresUnrelatedNotFound(t *testing.T) {
	client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the request form: %v", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DeletePlaylist":
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"Code":"InternalError","Message":"null, please try again later.","RequestId":"req"}`)
		case "StopPlaylist":
			fmt.Fprint(w, `{"ProgramId":"program-a","RequestId":"req"}`)
		case "ListPlaylist":
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"Code":"Other.NotFound","Message":"related configuration is not found","RequestId":"req"}`)
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
		}
	}))
	_, err := livePlaylistWriteWhenStopped(context.Background(), client, "program-a", livePlaylistActionDeletePlaylist,
		map[string]interface{}{"ProgramId": "program-a"}, time.Now().Add(30*time.Second))
	if err == nil || !strings.Contains(err.Error(), "waiting for playlist program-a to stop") {
		t.Fatalf("error = %v, want the stop-wait failure not treated as disappearance", err)
	}
}

func TestUnitLivePlaylistDeleteWhenPlaylistDisappearsDuringWait(t *testing.T) {
	client := livePlaylistUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the request form: %v", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DeletePlaylist":
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"Code":"InternalError","Message":"null, please try again later.","RequestId":"req"}`)
		case "StopPlaylist":
			fmt.Fprint(w, `{"ProgramId":"program-a","RequestId":"req"}`)
		case "ListPlaylist":
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"Code":"PlayListNotFound","Message":"gone","RequestId":"req"}`)
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
		}
	}))
	if _, err := livePlaylistWriteWhenStopped(context.Background(), client, "program-a", livePlaylistActionDeletePlaylist,
		map[string]interface{}{"ProgramId": "program-a"}, time.Now().Add(30*time.Second)); err != nil {
		t.Fatalf("Delete must converge when the playlist disappears during the stop wait, got %v", err)
	}
}
