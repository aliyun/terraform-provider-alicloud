package privatezone_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// pvtzMock is an in-memory stand-in for the PrivateZone (pvtz) API. It keeps
// state between calls and takes the strict reading of two points the API
// reference leaves open: UpdateZoneRecord puts a record back on the default
// line when Line is missing, and DescribeCustomLines can return a single
// address as a "start-end" range.
type pvtzMock struct {
	mu          sync.Mutex
	nextId      int
	records     map[string]map[string]string
	lines       map[string][]string
	lineNames   map[string]string
	singleAsRng bool
	calls       []pvtzCall
}

type pvtzCall struct {
	Action string
	Params map[string]string
}

func newPvtzMock() *pvtzMock {
	return &pvtzMock{nextId: 1000, records: map[string]map[string]string{}, lines: map[string][]string{}, lineNames: map[string]string{}}
}

func (m *pvtzMock) lastCall(action string) *pvtzCall {
	for i := len(m.calls) - 1; i >= 0; i-- {
		if m.calls[i].Action == action {
			return &m.calls[i]
		}
	}
	return nil
}

func (m *pvtzMock) countCalls(action string) int {
	n := 0
	for _, c := range m.calls {
		if c.Action == action {
			n++
		}
	}
	return n
}

func ipv4sFromParams(p map[string]string) []string {
	var out []string
	for i := 1; ; i++ {
		v, ok := p["Ipv4s."+strconv.Itoa(i)]
		if !ok {
			return out
		}
		out = append(out, v)
	}
}

func (m *pvtzMock) handle(action string, body map[string]interface{}) (map[string]interface{}, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p := map[string]string{}
	for k, v := range body {
		p[k] = fmt.Sprint(v)
	}
	m.calls = append(m.calls, pvtzCall{Action: action, Params: p})
	apiErr := func(code string) error {
		return &tea.SDKError{Code: tea.String(code), Message: tea.String(code), Data: tea.String(code), StatusCode: tea.Int(400)}
	}
	switch action {
	case "AddZoneRecord":
		m.nextId++
		id := strconv.Itoa(m.nextId)
		line := p["Line"]
		if line == "" {
			line = "default"
		}
		ttl := p["Ttl"]
		if ttl == "" {
			ttl = "60"
		}
		m.records[id] = map[string]string{"Rr": p["Rr"], "Type": p["Type"], "Value": p["Value"], "Ttl": ttl, "Line": line, "ZoneId": p["ZoneId"], "Status": "ENABLE", "Priority": "1", "Remark": ""}
		return map[string]interface{}{"RecordId": int64(m.nextId)}, nil
	case "UpdateZoneRecord":
		r, ok := m.records[p["RecordId"]]
		if !ok {
			return nil, apiErr("Zone.NotExists")
		}
		r["Rr"], r["Type"], r["Value"] = p["Rr"], p["Type"], p["Value"]
		if v, ok := p["Ttl"]; ok {
			r["Ttl"] = v
		}
		if v, ok := p["Priority"]; ok {
			r["Priority"] = v
		}
		r["Line"] = "default"
		if v, ok := p["Line"]; ok {
			r["Line"] = v
		}
		return map[string]interface{}{}, nil
	case "SetZoneRecordStatus":
		m.records[p["RecordId"]]["Status"] = p["Status"]
		return map[string]interface{}{}, nil
	case "DeleteZoneRecord":
		delete(m.records, p["RecordId"])
		return map[string]interface{}{}, nil
	case "DescribeZoneRecords":
		ids := make([]string, 0)
		for id, r := range m.records {
			if r["ZoneId"] == p["ZoneId"] {
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		list := make([]interface{}, 0)
		for _, id := range ids {
			r := m.records[id]
			rid, _ := strconv.ParseInt(id, 10, 64)
			ttl, _ := strconv.ParseInt(r["Ttl"], 10, 64)
			prio, _ := strconv.ParseInt(r["Priority"], 10, 64)
			list = append(list, map[string]interface{}{"RecordId": rid, "Rr": r["Rr"], "Type": r["Type"], "Value": r["Value"], "Ttl": ttl, "Line": r["Line"], "ZoneId": r["ZoneId"], "Status": r["Status"], "Priority": prio, "Remark": r["Remark"]})
		}
		return map[string]interface{}{"Records": map[string]interface{}{"Record": list}}, nil
	case "AddCustomLine":
		m.nextId++
		id := strconv.Itoa(m.nextId)
		m.lines[id] = ipv4sFromParams(p)
		m.lineNames[id] = p["Name"]
		return map[string]interface{}{"LineId": id, "Name": p["Name"]}, nil
	case "UpdateCustomLine":
		if _, ok := m.lines[p["LineId"]]; !ok {
			return nil, apiErr("CustomLine.NotExists")
		}
		m.lines[p["LineId"]] = ipv4sFromParams(p)
		if v, ok := p["Name"]; ok {
			m.lineNames[p["LineId"]] = v
		}
		return map[string]interface{}{}, nil
	case "DeleteCustomLine":
		delete(m.lines, p["LineId"])
		delete(m.lineNames, p["LineId"])
		return map[string]interface{}{}, nil
	case "DescribeCustomLines":
		ids := make([]string, 0)
		for id := range m.lines {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		list := make([]interface{}, 0)
		for _, id := range ids {
			ranges := make([]interface{}, 0)
			for _, r := range m.lines[id] {
				if m.singleAsRng && !strings.Contains(r, "-") {
					r = r + "-" + r
				}
				ranges = append(ranges, r)
			}
			list = append(list, map[string]interface{}{"LineId": id, "Name": m.lineNames[id], "Ipv4s": map[string]interface{}{"Ipv4": ranges}})
		}
		return map[string]interface{}{"CustomLines": map[string]interface{}{"CustomLine": list}}, nil
	}
	return nil, apiErr("InvalidAction.NotFound")
}

// serve starts an HTTP server for the mock and returns a client of the real provider that talks to it.
func (m *pvtzMock) serve(t *testing.T) *client.AliyunClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		body := map[string]interface{}{}
		for k, v := range req.Form {
			body[k] = v[0]
		}
		out, err := m.handle(req.Form.Get("Action"), body)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			var sdkErr *tea.SDKError
			code := "InternalError"
			if errors.As(err, &sdkErr) {
				code = tea.StringValue(sdkErr.Code)
			}
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": code, "Message": code, "RequestId": "mock"})
			return
		}
		out["RequestId"] = "mock"
		_ = json.NewEncoder(w).Encode(out)
	}))
	t.Cleanup(srv.Close)
	p := sdkv2.Provider()
	d := schema.TestResourceDataRaw(t, p.Schema, map[string]interface{}{
		"access_key":             "mock-ak",
		"secret_key":             "mock-sk",
		"region":                 "cn-hangzhou",
		"protocol":               "HTTP",
		"skip_region_validation": true,
		"endpoints":              []interface{}{map[string]interface{}{"pvtz": strings.TrimPrefix(srv.URL, "http://")}},
	})
	meta, diags := p.ConfigureContextFunc(context.Background(), d)
	if diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	return meta.(*client.AliyunClient)
}

// planOf returns the diff Terraform would show for config against state; nil means no change.
func planOf(t *testing.T, r *schema.Resource, state *terraform.InstanceState, cfg map[string]interface{}, meta interface{}) *terraform.InstanceDiff {
	t.Helper()
	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(cfg), meta)
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	if diff != nil && diff.Empty() {
		return nil
	}
	return diff
}

// applyOf plans and applies config against state, like terraform apply does.
func applyOf(t *testing.T, r *schema.Resource, state *terraform.InstanceState, cfg map[string]interface{}, meta interface{}) *terraform.InstanceState {
	t.Helper()
	if state == nil {
		state = &terraform.InstanceState{}
	}
	diff := planOf(t, r, state, cfg, meta)
	if diff == nil {
		return state
	}
	out, diags := r.Apply(context.Background(), state, diff, meta)
	if diags.HasError() {
		t.Fatalf("apply: %v", diags)
	}
	return out
}

func refreshOf(t *testing.T, r *schema.Resource, state *terraform.InstanceState, meta interface{}) *terraform.InstanceState {
	t.Helper()
	out, diags := r.RefreshWithoutUpgrade(context.Background(), state, meta)
	if diags.HasError() {
		t.Fatalf("refresh: %v", diags)
	}
	return out
}
