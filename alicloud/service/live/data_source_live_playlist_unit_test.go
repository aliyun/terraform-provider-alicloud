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

	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// White-box tests for the private pagination of alicloud_live_playlist.
// livePlaylistListAll is unexported, and its multi-page, duplicate-page,
// Total-mismatch and page-bound branches cannot be reached from acceptance tests
// that run against a single small account, so they are exercised here with fixed
// HTTP responses. This is the single internal test file for the data source
// implementation.
func livePlaylistDataSourceUnitClient(t *testing.T, handler http.Handler) *tfclient.AliyunClient {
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

func livePlaylistUnitListPage(w http.ResponseWriter, entries []map[string]interface{}, total int, includeTotal bool) {
	payload := map[string]interface{}{"RequestId": "req", "ProgramList": entries}
	if includeTotal {
		payload["Total"] = total
	}
	encoded, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(encoded)
}

func livePlaylistUnitEntries(prefix string, count int) []map[string]interface{} {
	entries := make([]map[string]interface{}, 0, count)
	for i := 1; i <= count; i++ {
		entries = append(entries, map[string]interface{}{
			"ProgramId": fmt.Sprintf("%s-%02d", prefix, i),
			"Status":    0,
		})
	}
	return entries
}

func TestUnitLivePlaylistListAllPagination(t *testing.T) {
	type pageResponse struct {
		entries []map[string]interface{}
		total   int
	}
	cases := []struct {
		name      string
		programID string
		pages     []pageResponse
		wantLen   int
		wantTotal int64
		wantCalls int32
		wantErr   string
	}{
		{
			name:      "multi page reaches total",
			pages:     []pageResponse{{entries: livePlaylistUnitEntries("p", 20), total: 23}, {entries: livePlaylistUnitEntries("q", 3), total: 23}},
			wantLen:   23,
			wantTotal: 23,
			wantCalls: 2,
		},
		{
			name:      "short page with remaining total continues",
			pages:     []pageResponse{{entries: livePlaylistUnitEntries("p", 5), total: 7}, {entries: []map[string]interface{}{{"ProgramId": "p-06", "Status": 0}, {"ProgramId": "p-07", "Status": 0}}, total: 7}},
			wantLen:   7,
			wantTotal: 7,
			wantCalls: 2,
		},
		{
			name:      "short page ends paging",
			pages:     []pageResponse{{entries: livePlaylistUnitEntries("p", 5), total: 5}},
			wantLen:   5,
			wantTotal: 5,
			wantCalls: 1,
		},
		{
			name:      "empty page ends paging",
			pages:     []pageResponse{{entries: []map[string]interface{}{}, total: 0}},
			wantLen:   0,
			wantTotal: 0,
			wantCalls: 1,
		},
		{
			name:      "total lower than one full page stops",
			pages:     []pageResponse{{entries: livePlaylistUnitEntries("p", 20), total: 1}},
			wantLen:   20,
			wantTotal: 1,
			wantCalls: 1,
		},
		{
			name:      "total larger but server empties",
			pages:     []pageResponse{{entries: livePlaylistUnitEntries("p", 20), total: 100}, {entries: []map[string]interface{}{}, total: 100}},
			wantErr:   "empty page after 20 of 100 unique playlists",
			wantCalls: 2,
		},
		{
			name: "overlapping pages continue until unique total is reached",
			pages: []pageResponse{
				{entries: livePlaylistUnitEntries("p", 20), total: 25},
				{entries: append(livePlaylistUnitEntries("p", 2), livePlaylistUnitEntries("n", 3)...), total: 25},
				{entries: livePlaylistUnitEntries("m", 2), total: 25},
			},
			wantLen:   25,
			wantTotal: 25,
			wantCalls: 3,
		},
		{
			name: "overlapping pages that cannot reach total fail instead of truncating",
			pages: []pageResponse{
				{entries: livePlaylistUnitEntries("p", 20), total: 25},
				{entries: append(livePlaylistUnitEntries("p", 2), livePlaylistUnitEntries("n", 3)...), total: 25},
			},
			wantErr:   "pagination did not advance",
			wantCalls: 3,
		},
		{
			name: "partial overlap then empty page fails instead of truncating",
			pages: []pageResponse{
				{entries: livePlaylistUnitEntries("p", 20), total: 30},
				{entries: append(livePlaylistUnitEntries("p", 2), livePlaylistUnitEntries("n", 3)...), total: 30},
				{entries: []map[string]interface{}{}, total: 30},
			},
			wantErr:   "empty page after 23 of 30 unique playlists",
			wantCalls: 3,
		},
		{
			name:      "empty first page with positive total fails",
			pages:     []pageResponse{{entries: []map[string]interface{}{}, total: 5}},
			wantErr:   "empty page after 0 of 5 unique playlists",
			wantCalls: 1,
		},
		{
			name:      "repeated page fails",
			pages:     []pageResponse{{entries: livePlaylistUnitEntries("p", 20), total: 40}, {entries: livePlaylistUnitEntries("p", 20), total: 40}},
			wantErr:   "pagination did not advance",
			wantCalls: 2,
		},
		{
			name:      "missing total fails",
			pages:     []pageResponse{{entries: livePlaylistUnitEntries("p", 1), total: 0}},
			wantErr:   "does not contain Total",
			wantCalls: 1,
		},
		{
			name:      "filtered query returns target on first page",
			programID: "program-a",
			pages:     []pageResponse{{entries: []map[string]interface{}{{"ProgramId": "program-a", "Status": 0}}, total: 1}},
			wantLen:   1,
			wantTotal: 1,
			wantCalls: 1,
		},
		{
			name:      "filtered query with unfiltered total stops once found",
			programID: "program-a",
			pages: []pageResponse{
				{entries: livePlaylistUnitEntries("other", 20), total: 25},
				{entries: append([]map[string]interface{}{{"ProgramId": "program-a", "Status": 0}}, livePlaylistUnitEntries("tail", 4)...), total: 25},
			},
			wantLen:   1,
			wantTotal: 25,
			wantCalls: 2,
		},
		{
			name:      "filtered query does not stop at duplicate-inflated total before reaching target page",
			programID: "program-a",
			pages: []pageResponse{
				{entries: livePlaylistUnitEntries("other", 20), total: 25},
				{entries: append(livePlaylistUnitEntries("other", 2), livePlaylistUnitEntries("new", 3)...), total: 25},
				{entries: append([]map[string]interface{}{{"ProgramId": "program-a", "Status": 0}}, livePlaylistUnitEntries("tail", 2)...), total: 25},
			},
			wantLen:   1,
			wantTotal: 25,
			wantCalls: 3,
		},
		{
			name:      "filtered query absent after scanning unique total returns empty",
			programID: "program-a",
			pages: []pageResponse{
				{entries: livePlaylistUnitEntries("other", 20), total: 25},
				{entries: append(livePlaylistUnitEntries("other", 2), livePlaylistUnitEntries("new", 5)...), total: 25},
			},
			wantLen:   0,
			wantTotal: 25,
			wantCalls: 2,
		},
		{
			name:      "filtered query server-side empty page returns empty",
			programID: "program-a",
			pages:     []pageResponse{{entries: []map[string]interface{}{}, total: 0}},
			wantLen:   0,
			wantTotal: 0,
			wantCalls: 1,
		},
		{
			name:      "filtered query empty page after partial scan reports absent",
			programID: "program-a",
			pages: []pageResponse{
				{entries: livePlaylistUnitEntries("other", 5), total: 10},
				{entries: []map[string]interface{}{}, total: 10},
			},
			wantLen:   0,
			wantTotal: 10,
			wantCalls: 2,
		},
		{
			name:      "filtered query empty first page with positive total returns empty",
			programID: "program-a",
			pages:     []pageResponse{{entries: []map[string]interface{}{}, total: 5}},
			wantLen:   0,
			wantTotal: 5,
			wantCalls: 1,
		},
		{
			name:      "filtered query low total does not stop before target page",
			programID: "program-a",
			pages: []pageResponse{
				{entries: livePlaylistUnitEntries("other", 20), total: 20},
				{entries: []map[string]interface{}{{"ProgramId": "program-a", "Status": 0}}, total: 20},
			},
			wantLen:   1,
			wantTotal: 20,
			wantCalls: 2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			client := livePlaylistDataSourceUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parsing the request form: %v", err)
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				if action := r.Form.Get("Action"); action != "ListPlaylist" {
					t.Errorf("Action = %q, want ListPlaylist", action)
				}
				if tc.programID != "" && r.Form.Get("ProgramId") != tc.programID {
					t.Errorf("ProgramId = %q, want %q", r.Form.Get("ProgramId"), tc.programID)
				}
				index := int(atomic.AddInt32(&calls, 1)) - 1
				if index >= len(tc.pages) {
					index = len(tc.pages) - 1
				}
				page := tc.pages[index]
				livePlaylistUnitListPage(w, page.entries, page.total, !strings.Contains(tc.wantErr, "does not contain Total"))
			}))

			entries, total, err := livePlaylistListAll(context.Background(), client, tc.programID)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tc.wantErr)
				}
			} else {
				if err != nil {
					t.Fatalf("listing playlists: %v", err)
				}
				if len(entries) != tc.wantLen {
					t.Fatalf("got %d entries, want %d", len(entries), tc.wantLen)
				}
				if total != tc.wantTotal {
					t.Fatalf("total = %d, want %d", total, tc.wantTotal)
				}
			}
			if got := atomic.LoadInt32(&calls); got != tc.wantCalls {
				t.Fatalf("ListPlaylist calls = %d, want %d", got, tc.wantCalls)
			}
		})
	}
}

func TestUnitLivePlaylistListAllPaginationBound(t *testing.T) {
	var calls int32
	client := livePlaylistDataSourceUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the request form: %v", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		page := atomic.AddInt32(&calls, 1) - 1
		entries := make([]map[string]interface{}, 0, livePlaylistPageSize)
		for i := 0; i < livePlaylistPageSize; i++ {
			entries = append(entries, map[string]interface{}{
				"ProgramId": fmt.Sprintf("p-%03d-%02d", page, i),
				"Status":    0,
			})
		}
		livePlaylistUnitListPage(w, entries, 1000000, true)
	}))
	_, _, err := livePlaylistListAll(context.Background(), client, "")
	if err == nil || !strings.Contains(err.Error(), "pagination did not terminate") {
		t.Fatalf("error = %v, want the pagination bound error", err)
	}
	if got := atomic.LoadInt32(&calls); got != livePlaylistMaxPages {
		t.Fatalf("ListPlaylist calls = %d, want %d", got, livePlaylistMaxPages)
	}
}

func TestUnitLivePlaylistDataSourceProgramIdValidator(t *testing.T) {
	d := NewLivePlaylistDataSource()
	var schemaResp datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the data source schema: %v", schemaResp.Diagnostics)
	}
	attr, ok := schemaResp.Schema.Attributes["program_id"].(datasourceschema.StringAttribute)
	if !ok {
		t.Fatal("program_id is not a string attribute")
	}
	validate := func(value string) bool {
		rejected := false
		for _, v := range attr.Validators {
			var resp validator.StringResponse
			v.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("program_id"),
				ConfigValue: types.StringValue(value),
			}, &resp)
			if resp.Diagnostics.HasError() {
				rejected = true
			}
		}
		return rejected
	}
	if !validate("") {
		t.Fatal("program_id must reject an explicit empty string")
	}
	if validate("program-a") {
		t.Fatal("program_id must accept a non-empty value")
	}
}

func TestUnitLivePlaylistDataSourceRead(t *testing.T) {
	client := livePlaylistDataSourceUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the request form: %v", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if action := r.Form.Get("Action"); action != "ListPlaylist" {
			t.Errorf("Action = %q, want ListPlaylist", action)
		}
		if programID := r.Form.Get("ProgramId"); programID != "program-a" {
			t.Errorf("ProgramId = %q, want program-a", programID)
		}
		livePlaylistUnitListPage(w, []map[string]interface{}{{
			"ProgramId":    "program-a",
			"ProgramName":  "playlist-a",
			"CasterId":     "caster-a",
			"DomainName":   "example.com",
			"RepeatNumber": 2,
			"Status":       1,
		}}, 1, true)
	}))

	d := NewLivePlaylistDataSource()
	configurable, ok := d.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", d)
	}
	var configureResp datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", configureResp.Diagnostics)
	}
	var schemaResp datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the data source schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected data source schema type %T", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	configAttributes := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		configAttributes[name] = tftypes.NewValue(attributeType, nil)
	}
	configAttributes["program_id"] = tftypes.NewValue(tftypes.String, "program-a")
	configValue := tftypes.NewValue(objectType, configAttributes)
	req := datasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configValue}}
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
	d.Read(context.Background(), req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source: %v", resp.Diagnostics)
	}
	var state livePlaylistDataSourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("decoding the state: %v", diags)
	}
	if state.TotalCount.ValueInt64() != 1 {
		t.Fatalf("total_count = %d, want 1", state.TotalCount.ValueInt64())
	}
	ids := make([]string, 0, len(state.Ids.Elements()))
	for _, element := range state.Ids.Elements() {
		ids = append(ids, element.(types.String).ValueString())
	}
	if strings.Join(ids, ",") != "program-a" {
		t.Fatalf("ids = %v, want [program-a]", ids)
	}
	playlists := state.Playlists.Elements()
	if len(playlists) != 1 {
		t.Fatalf("playlists count = %d, want 1", len(playlists))
	}
	object, ok := playlists[0].(types.Object)
	if !ok {
		t.Fatalf("playlist element type = %T, want types.Object", playlists[0])
	}
	attributes := object.Attributes()
	if got := attributes["program_name"].(types.String).ValueString(); got != "playlist-a" {
		t.Fatalf("program_name = %q, want playlist-a", got)
	}
	if got := attributes["caster_id"].(types.String).ValueString(); got != "caster-a" {
		t.Fatalf("caster_id = %q, want caster-a", got)
	}
	if got := attributes["domain_name"].(types.String).ValueString(); got != "example.com" {
		t.Fatalf("domain_name = %q, want example.com", got)
	}
	if got := attributes["repeat_number"].(types.Int64).ValueInt64(); got != 2 {
		t.Fatalf("repeat_number = %d, want 2", got)
	}
	if got := attributes["status"].(types.String).ValueString(); got != livePlaylistStatusRunning {
		t.Fatalf("status = %q, want %s", got, livePlaylistStatusRunning)
	}
}

func TestUnitLivePlaylistListAllNotFoundPages(t *testing.T) {
	t.Run("first page not found returns empty", func(t *testing.T) {
		var calls int32
		client := livePlaylistDataSourceUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"Code":"PlayListNotFound","Message":"missing","RequestId":"req"}`)
		}))
		entries, total, err := livePlaylistListAll(context.Background(), client, "")
		if err != nil {
			t.Fatalf("listing playlists: %v", err)
		}
		if len(entries) != 0 || total != 0 {
			t.Fatalf("entries=%d total=%d, want empty", len(entries), total)
		}
		if got := atomic.LoadInt32(&calls); got != 1 {
			t.Fatalf("ListPlaylist calls = %d, want 1", got)
		}
	})

	t.Run("mid pagination not found fails as incomplete", func(t *testing.T) {
		var calls int32
		client := livePlaylistDataSourceUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			page := atomic.AddInt32(&calls, 1)
			w.Header().Set("Content-Type", "application/json")
			if page == 1 {
				payload, _ := json.Marshal(map[string]interface{}{"RequestId": "req", "ProgramList": livePlaylistUnitEntries("p", 20), "Total": 25})
				_, _ = w.Write(payload)
				return
			}
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"Code":"PlayListNotFound","Message":"missing","RequestId":"req"}`)
		}))
		_, _, err := livePlaylistListAll(context.Background(), client, "")
		if err == nil || !strings.Contains(err.Error(), "PlayListNotFound on page 2 after 20 unique playlists") {
			t.Fatalf("error = %v, want the incomplete pagination error", err)
		}
		if got := atomic.LoadInt32(&calls); got != 2 {
			t.Fatalf("ListPlaylist calls = %d, want 2", got)
		}
	})
}
