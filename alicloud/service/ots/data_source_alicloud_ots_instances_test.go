package ots_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ots"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAlicloudOtsInstancesDataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	resourceId := "data.alicloud_ots_instances.default"

	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId,
		fmt.Sprintf("tf-testAcc%d", rand),
		dataSourceOtsInstancesConfigDependence)

	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alicloud_ots_instance.default.id}"},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alicloud_ots_instance.default.id}-fake"},
		}),
	}

	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alicloud_ots_instance.default.name}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alicloud_ots_instance.default.name}-fake",
		}),
	}

	tagsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"tags": "${alicloud_ots_instance.default.tags}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"tags": map[string]string{
				"Created": "TF-fake",
				"For":     "acceptance test fake",
			},
		}),
	}

	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"ids":        []string{"${alicloud_ots_instance.default.id}"},
			"name_regex": "${alicloud_ots_instance.default.name}",
			"tags":       "${alicloud_ots_instance.default.tags}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"ids":        []string{"${alicloud_ots_instance.default.id}"},
			"name_regex": "${alicloud_ots_instance.default.name}",
			"tags": map[string]string{
				"Created": "TF-fake",
				"For":     "acceptance test fake",
			},
		}),
	}

	var existOtsInstancesMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"names.#":                       "1",
			"names.0":                       fmt.Sprintf("tf-testAcc%d", rand),
			"instances.#":                   "1",
			"instances.0.name":              fmt.Sprintf("tf-testAcc%d", rand),
			"instances.0.id":                fmt.Sprintf("tf-testAcc%d", rand),
			"instances.0.status":            string(ots.Running),
			"instances.0.cluster_type":      acctest.CHECKSET,
			"instances.0.create_time":       acctest.CHECKSET,
			"instances.0.user_id":           acctest.CHECKSET,
			"instances.0.description":       fmt.Sprintf("tf-testAcc%d", rand),
			"instances.0.table_quota":       acctest.CHECKSET,
			"instances.0.resource_group_id": acctest.CHECKSET,
			"instances.0.tags.%":            "2",
		}
	}

	var fakeOtsInstancesMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"names.#":  "0",
			"topics.#": "0",
		}
	}

	var otsInstancesCheckInfo = acctest.DataSourceAttr{
		ResourceId:   resourceId,
		ExistMapFunc: existOtsInstancesMapFunc,
		FakeMapFunc:  fakeOtsInstancesMapFunc,
	}

	preCheck := func() {
		acctest.PreCheckWithRegions(t, false, config.OtsCapacityNoSupportedRegions)
	}
	otsInstancesCheckInfo.DataSourceTestCheckWithPreCheck(t, rand, preCheck, idsConf, nameRegexConf, tagsConf, allConf)
}

func dataSourceOtsInstancesConfigDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
	  default = "%s"
	}
	resource "alicloud_ots_instance" "default" {
	  name = "${var.name}"
	  description = "${var.name}"
	  instance_type = "Capacity"
	  tags = {
		Created = "TF-${var.name}"
		For = "acceptance test"
	  }
	}
	`, name)
}

type otsInstancesUnitFailure struct {
	status  int
	code    string
	message string
}

type otsInstancesUnitResponse struct {
	status int
	body   string
}

type otsInstancesUnitGateway struct {
	mu          sync.Mutex
	listed      []string
	notFound    map[string]bool
	getFailures map[string]*otsInstancesUnitFailure
	getBodies   map[string]*otsInstancesUnitResponse
	listFailure *otsInstancesUnitFailure
	getRequests []string
}

func (g *otsInstancesUnitGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/v2/openapi/listinstances":
		if g.listFailure != nil {
			writeOtsInstancesUnitFailure(w, g.listFailure)
			return
		}
		instances := make([]map[string]interface{}, 0, len(g.listed))
		for _, name := range g.listed {
			instances = append(instances, map[string]interface{}{
				"InstanceName":   name,
				"InstanceStatus": "normal",
			})
		}
		writeOtsInstancesUnitJSON(w, http.StatusOK, map[string]interface{}{"Instances": instances})
	case "/v2/openapi/getinstance":
		name := r.URL.Query().Get("InstanceName")
		g.mu.Lock()
		g.getRequests = append(g.getRequests, name)
		g.mu.Unlock()
		if g.notFound[name] {
			writeOtsInstancesUnitFailure(w, &otsInstancesUnitFailure{status: http.StatusNotFound, code: "NotFound", message: "Resource not found"})
			return
		}
		if failure := g.getFailures[name]; failure != nil {
			writeOtsInstancesUnitFailure(w, failure)
			return
		}
		if body := g.getBodies[name]; body != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(body.status)
			_, _ = w.Write([]byte(body.body))
			return
		}
		writeOtsInstancesUnitJSON(w, http.StatusOK, map[string]interface{}{
			"InstanceName":   name,
			"InstanceStatus": "normal",
		})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (g *otsInstancesUnitGateway) requestedInstances() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.getRequests...)
}

func writeOtsInstancesUnitJSON(w http.ResponseWriter, status int, payload interface{}) {
	body, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func writeOtsInstancesUnitFailure(w http.ResponseWriter, failure *otsInstancesUnitFailure) {
	writeOtsInstancesUnitJSON(w, failure.status, map[string]interface{}{
		"Code":      failure.code,
		"Message":   failure.message,
		"RequestId": "unit-request-id",
	})
}

func readOtsInstancesDataSource(t *testing.T, raw map[string]interface{}, client interface{}) (*schema.ResourceData, error) {
	t.Helper()
	dataSource := ots.DataSourceOtsInstances()
	d := schema.TestResourceDataRaw(t, dataSource.Schema, raw)
	return d, dataSource.Read(d, client)
}

func otsInstancesListOfStrings(t *testing.T, d *schema.ResourceData, key string) []string {
	t.Helper()
	raw, ok := d.Get(key).([]interface{})
	if !ok {
		t.Fatalf("%s is not a list: %#v", key, d.Get(key))
	}
	result := make([]string, 0, len(raw))
	for _, item := range raw {
		value, ok := item.(string)
		if !ok {
			t.Fatalf("%s contains a non-string item: %#v", key, item)
		}
		result = append(result, value)
	}
	return result
}

func otsInstancesInstanceNames(t *testing.T, d *schema.ResourceData) []string {
	t.Helper()
	raw, ok := d.Get("instances").([]interface{})
	if !ok {
		t.Fatalf("instances is not a list: %#v", d.Get("instances"))
	}
	names := make([]string, 0, len(raw))
	for _, item := range raw {
		mapping, ok := item.(map[string]interface{})
		if !ok {
			t.Fatalf("instances contains a non-map item: %#v", item)
		}
		name, ok := mapping["name"].(string)
		if !ok {
			t.Fatalf("instances item has no string name: %#v", mapping)
		}
		names = append(names, name)
	}
	return names
}

func TestUnitOtsInstancesDataSourceSkipsNotFoundInstance(t *testing.T) {
	gateway := &otsInstancesUnitGateway{
		listed:   []string{"unit-keep-a", "unit-gone", "unit-keep-b"},
		notFound: map[string]bool{"unit-gone": true},
	}
	server := httptest.NewServer(gateway)
	defer server.Close()

	var logs bytes.Buffer
	previousOutput := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(previousOutput)

	d, err := readOtsInstancesDataSource(t, map[string]interface{}{}, newUnitClient(t, server))
	if err != nil {
		t.Fatalf("Read with a concurrently deleted instance: %s", err)
	}
	if got := strings.Join(otsInstancesListOfStrings(t, d, "names"), ","); got != "unit-keep-a,unit-keep-b" {
		t.Fatalf("names = %q, want only the existing instances", got)
	}
	if got := strings.Join(otsInstancesListOfStrings(t, d, "ids"), ","); got != "unit-keep-a,unit-keep-b" {
		t.Fatalf("ids = %q, want only the existing instances", got)
	}
	if got := strings.Join(otsInstancesInstanceNames(t, d), ","); got != "unit-keep-a,unit-keep-b" {
		t.Fatalf("instances = %q, want only the existing instances", got)
	}
	if got := strings.Join(gateway.requestedInstances(), ","); got != "unit-keep-a,unit-gone,unit-keep-b" {
		t.Fatalf("GetInstance requests = %q, want every listed instance attempted", got)
	}
	if !strings.Contains(logs.String(), "unit-gone") {
		t.Fatalf("logs do not record the skipped instance: %q", logs.String())
	}
}

func TestUnitOtsInstancesDataSourceAllInstancesNotFound(t *testing.T) {
	gateway := &otsInstancesUnitGateway{
		listed:   []string{"unit-gone-a", "unit-gone-b"},
		notFound: map[string]bool{"unit-gone-a": true, "unit-gone-b": true},
	}
	server := httptest.NewServer(gateway)
	defer server.Close()

	d, err := readOtsInstancesDataSource(t, map[string]interface{}{}, newUnitClient(t, server))
	if err != nil {
		t.Fatalf("Read with all instances deleted: %s", err)
	}
	if got := len(otsInstancesListOfStrings(t, d, "names")); got != 0 {
		t.Fatalf("names length = %d, want 0", got)
	}
	if got := len(otsInstancesListOfStrings(t, d, "ids")); got != 0 {
		t.Fatalf("ids length = %d, want 0", got)
	}
	if got := len(otsInstancesInstanceNames(t, d)); got != 0 {
		t.Fatalf("instances length = %d, want 0", got)
	}
}

func TestUnitOtsInstancesDataSourcePropagatesNonNotFoundError(t *testing.T) {
	gateway := &otsInstancesUnitGateway{
		listed: []string{"unit-keep", "unit-denied"},
		getFailures: map[string]*otsInstancesUnitFailure{
			"unit-denied": {status: http.StatusForbidden, code: "Forbidden.RAM", message: "User not authorized to operate on the specified resource."},
		},
	}
	server := httptest.NewServer(gateway)
	defer server.Close()

	_, err := readOtsInstancesDataSource(t, map[string]interface{}{}, newUnitClient(t, server))
	if err == nil {
		t.Fatal("Read with a non-NotFound GetInstance error succeeded, want failure")
	}
	if !strings.Contains(err.Error(), "unit-denied") {
		t.Fatalf("error = %s, want the failing instance name", err)
	}
}

func TestUnitOtsInstancesDataSourcePropagatesListError(t *testing.T) {
	gateway := &otsInstancesUnitGateway{
		listFailure: &otsInstancesUnitFailure{status: http.StatusForbidden, code: "Forbidden.RAM", message: "User not authorized to operate on the specified resource."},
	}
	server := httptest.NewServer(gateway)
	defer server.Close()

	if _, err := readOtsInstancesDataSource(t, map[string]interface{}{}, newUnitClient(t, server)); err == nil {
		t.Fatal("Read with a ListInstances error succeeded, want failure")
	}
}

func TestUnitOtsInstancesDataSourceFiltersBeforeDescribe(t *testing.T) {
	t.Run("ids filter limits GetInstance calls", func(t *testing.T) {
		gateway := &otsInstancesUnitGateway{
			listed:   []string{"unit-keep", "unit-gone"},
			notFound: map[string]bool{"unit-gone": true},
		}
		server := httptest.NewServer(gateway)
		defer server.Close()

		d, err := readOtsInstancesDataSource(t, map[string]interface{}{
			"ids": []interface{}{"unit-keep"},
		}, newUnitClient(t, server))
		if err != nil {
			t.Fatalf("Read with ids filter: %s", err)
		}
		if got := strings.Join(gateway.requestedInstances(), ","); got != "unit-keep" {
			t.Fatalf("GetInstance requests = %q, want only the ids match", got)
		}
		if got := strings.Join(otsInstancesListOfStrings(t, d, "names"), ","); got != "unit-keep" {
			t.Fatalf("names = %q, want only the ids match", got)
		}
	})

	t.Run("name_regex filter limits GetInstance calls", func(t *testing.T) {
		gateway := &otsInstancesUnitGateway{
			listed:   []string{"unit-prefix-a", "unit-other", "unit-prefix-b"},
			notFound: map[string]bool{"unit-prefix-a": true},
		}
		server := httptest.NewServer(gateway)
		defer server.Close()

		d, err := readOtsInstancesDataSource(t, map[string]interface{}{
			"name_regex": "^unit-prefix-",
		}, newUnitClient(t, server))
		if err != nil {
			t.Fatalf("Read with name_regex filter: %s", err)
		}
		if got := strings.Join(gateway.requestedInstances(), ","); got != "unit-prefix-a,unit-prefix-b" {
			t.Fatalf("GetInstance requests = %q, want only the name_regex matches", got)
		}
		if got := strings.Join(otsInstancesListOfStrings(t, d, "names"), ","); got != "unit-prefix-b" {
			t.Fatalf("names = %q, want only the matching existing instance", got)
		}
	})
}

func newV4OtsInstancesUnitClient(t *testing.T, server *httptest.Server) *client.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(name, "")
	}
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-access-key").
		SetAccessKeySecret("unit-secret-key"))
	if err != nil {
		t.Fatalf("create unit v4 credential: %s", err)
	}
	host := strings.TrimPrefix(server.URL, "http://")
	endpoints := &sync.Map{}
	endpoints.Store("ots", host)
	endpoints.Store("tablestore", host)
	signVersion := &sync.Map{}
	signVersion.Store("default", "v4")
	v4Client, err := client.NewClient(&config.Config{
		AccessKey:            "unit-access-key",
		SecretKey:            "unit-secret-key",
		Region:               config.Hangzhou,
		RegionId:             "cn-hangzhou",
		AccountType:          "Domestic",
		Protocol:             "HTTP",
		ClientReadTimeout:    5000,
		ClientConnectTimeout: 5000,
		SkipRegionValidation: true,
		OtsEndpoint:          server.URL,
		Endpoints:            endpoints,
		SignVersion:          signVersion,
		Credential:           credential,
	})
	if err != nil {
		t.Fatalf("create unit v4 client: %s", err)
	}
	return v4Client
}

func TestUnitOtsInstancesDataSourceRejectsPseudoNotFound(t *testing.T) {
	cases := []struct {
		name     string
		response *otsInstancesUnitResponse
	}{
		{
			name:     "200 empty object",
			response: &otsInstancesUnitResponse{status: http.StatusOK, body: "{}"},
		},
		{
			name:     "200 null body",
			response: &otsInstancesUnitResponse{status: http.StatusOK, body: "null"},
		},
		{
			name:     "200 missing instance name",
			response: &otsInstancesUnitResponse{status: http.StatusOK, body: `{"InstanceStatus":"normal"}`},
		},
		{
			name:     "200 mismatched instance name",
			response: &otsInstancesUnitResponse{status: http.StatusOK, body: `{"InstanceName":"unit-other","InstanceStatus":"normal"}`},
		},
		{
			name:     "403 message contains NotFound",
			response: &otsInstancesUnitResponse{status: http.StatusForbidden, body: `{"Code":"Forbidden.RAM","Message":"Instance NotFound for current user","RequestId":"unit-request-id"}`},
		},
		{
			name:     "400 message contains NotFound",
			response: &otsInstancesUnitResponse{status: http.StatusBadRequest, body: `{"Code":"InvalidParameter","Message":"InstanceName NotFound","RequestId":"unit-request-id"}`},
		},
		{
			name:     "403 Forbidden.InstanceNotFound",
			response: &otsInstancesUnitResponse{status: http.StatusForbidden, body: `{"Code":"Forbidden.InstanceNotFound","Message":"instance is not found","RequestId":"unit-request-id"}`},
		},
		{
			name:     "403 literal code 404",
			response: &otsInstancesUnitResponse{status: http.StatusForbidden, body: `{"Code":"404","Message":"Resource not found","RequestId":"unit-request-id"}`},
		},
		{
			name:     "400 literal code 404",
			response: &otsInstancesUnitResponse{status: http.StatusBadRequest, body: `{"Code":"404","Message":"Resource not found","RequestId":"unit-request-id"}`},
		},
		{
			name:     "200 literal code 404",
			response: &otsInstancesUnitResponse{status: http.StatusOK, body: `{"Code":"404","Message":"Resource not found","RequestId":"unit-request-id"}`},
		},
		{
			name:     "200 literal code 404 with body status 404",
			response: &otsInstancesUnitResponse{status: http.StatusOK, body: `{"Code":"404","StatusCode":404,"Message":"Resource not found","RequestId":"unit-request-id"}`},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gateway := &otsInstancesUnitGateway{
				listed:    []string{"unit-keep", "unit-impostor"},
				getBodies: map[string]*otsInstancesUnitResponse{"unit-impostor": tc.response},
			}
			server := httptest.NewServer(gateway)
			defer server.Close()

			if _, err := readOtsInstancesDataSource(t, map[string]interface{}{}, newUnitClient(t, server)); err == nil {
				t.Fatal("Read swallowed a GetInstance failure that is not a typed 404, want failure")
			}
		})
	}
}

func TestUnitOtsInstancesDataSourceV4NotFoundHandling(t *testing.T) {
	t.Run("403 Forbidden.InstanceNotFound is propagated", func(t *testing.T) {
		gateway := &otsInstancesUnitGateway{
			listed: []string{"unit-keep", "unit-denied"},
			getFailures: map[string]*otsInstancesUnitFailure{
				"unit-denied": {status: http.StatusForbidden, code: "Forbidden.InstanceNotFound", message: "instance is not found"},
			},
		}
		server := httptest.NewServer(gateway)
		defer server.Close()

		if _, err := readOtsInstancesDataSource(t, map[string]interface{}{}, newV4OtsInstancesUnitClient(t, server)); err == nil {
			t.Fatal("Read swallowed the V4-mapped Forbidden.InstanceNotFound, want failure")
		}
	})

	t.Run("typed 404 skips only the missing instance", func(t *testing.T) {
		gateway := &otsInstancesUnitGateway{
			listed: []string{"unit-keep", "unit-gone"},
			getBodies: map[string]*otsInstancesUnitResponse{
				"unit-gone": {status: http.StatusNotFound, body: `{"Code":"NotFound","Message":"Resource not found","RequestId":"unit-request-id"}`},
			},
		}
		server := httptest.NewServer(gateway)
		defer server.Close()

		d, err := readOtsInstancesDataSource(t, map[string]interface{}{}, newV4OtsInstancesUnitClient(t, server))
		if err != nil {
			t.Fatalf("Read with a V4 typed 404 instance: %s", err)
		}
		if got := strings.Join(otsInstancesListOfStrings(t, d, "names"), ","); got != "unit-keep" {
			t.Fatalf("names = %q, want only the existing instance", got)
		}
	})

	t.Run("200 mismatched instance name is propagated", func(t *testing.T) {
		gateway := &otsInstancesUnitGateway{
			listed: []string{"unit-keep", "unit-anomaly"},
			getBodies: map[string]*otsInstancesUnitResponse{
				"unit-anomaly": {status: http.StatusOK, body: `{"InstanceName":"unit-other","InstanceStatus":"normal"}`},
			},
		}
		server := httptest.NewServer(gateway)
		defer server.Close()

		if _, err := readOtsInstancesDataSource(t, map[string]interface{}{}, newV4OtsInstancesUnitClient(t, server)); err == nil {
			t.Fatal("Read swallowed the V4 mismatched instance name response, want failure")
		}
	})

	t.Run("200 body status 404 is propagated", func(t *testing.T) {
		gateway := &otsInstancesUnitGateway{
			listed: []string{"unit-keep", "unit-anomaly"},
			getBodies: map[string]*otsInstancesUnitResponse{
				"unit-anomaly": {status: http.StatusOK, body: `{"Code":"404","StatusCode":404,"Message":"Resource not found","RequestId":"unit-request-id"}`},
			},
		}
		server := httptest.NewServer(gateway)
		defer server.Close()

		if _, err := readOtsInstancesDataSource(t, map[string]interface{}{}, newV4OtsInstancesUnitClient(t, server)); err == nil {
			t.Fatal("Read swallowed the V4 2xx envelope whose body self-reports status 404, want failure")
		}
	})

	t.Run("200 body status 404 with headers is propagated", func(t *testing.T) {
		gateway := &otsInstancesUnitGateway{
			listed: []string{"unit-keep", "unit-anomaly"},
			getBodies: map[string]*otsInstancesUnitResponse{
				"unit-anomaly": {status: http.StatusOK, body: `{"Code":"404","StatusCode":404,"Message":"Resource not found","RequestId":"unit-request-id","_headers":{"X-Unit-Test":"spoofed"}}`},
			},
		}
		server := httptest.NewServer(gateway)
		defer server.Close()

		if _, err := readOtsInstancesDataSource(t, map[string]interface{}{}, newV4OtsInstancesUnitClient(t, server)); err == nil {
			t.Fatal("Read swallowed the V4 2xx envelope whose body carries status 404 and _headers, want failure")
		}
	})
}

func TestUnitOtsInstancesDataSourceReadsAllPages(t *testing.T) {
	pages := []otsListPaginationPage{
		{instances: []string{"tf-ots-01", "tf-ots-02"}, nextToken: "page-2"},
		{instances: []string{"tf-ots-03"}, nextToken: "page-3"},
		{instances: []string{"tf-ots-04"}},
	}
	instances := map[string]map[string]interface{}{
		"tf-ots-01": otsInstancesUnitDescribeResponse("tf-ots-01", map[string]string{"env": "prod"}),
		"tf-ots-02": otsInstancesUnitDescribeResponse("tf-ots-02", map[string]string{"env": "prod", "team": "a"}),
		"tf-ots-03": otsInstancesUnitDescribeResponse("tf-ots-03", map[string]string{"env": "dev"}),
		"tf-ots-04": otsInstancesUnitDescribeResponse("tf-ots-04", map[string]string{"env": "prod"}),
	}
	allNames := []string{"tf-ots-01", "tf-ots-02", "tf-ots-03", "tf-ots-04"}
	cases := []struct {
		name         string
		raw          map[string]interface{}
		wantDescribe []string
		wantNames    []string
	}{
		{
			name:         "all instances across pages",
			raw:          map[string]interface{}{},
			wantDescribe: allNames,
			wantNames:    allNames,
		},
		{
			name:         "ids filter across pages",
			raw:          map[string]interface{}{"ids": []interface{}{"tf-ots-02", "tf-ots-04"}},
			wantDescribe: []string{"tf-ots-02", "tf-ots-04"},
			wantNames:    []string{"tf-ots-02", "tf-ots-04"},
		},
		{
			name:         "name_regex filter across pages",
			raw:          map[string]interface{}{"name_regex": "^tf-ots-0[12]$"},
			wantDescribe: []string{"tf-ots-01", "tf-ots-02"},
			wantNames:    []string{"tf-ots-01", "tf-ots-02"},
		},
		{
			name:         "tags filter across pages",
			raw:          map[string]interface{}{"tags": map[string]interface{}{"env": "prod"}},
			wantDescribe: allNames,
			wantNames:    []string{"tf-ots-01", "tf-ots-04"},
		},
	}

	for _, tc := range cases {
		for _, useV4 := range []bool{false, true} {
			label := tc.name + "/legacy"
			if useV4 {
				label = tc.name + "/v4"
			}
			t.Run(label, func(t *testing.T) {
				fixture := newOtsListPaginationFixture(t, pages, instances)
				var c *client.AliyunClient
				if useV4 {
					c = fixture.v4Client()
				} else {
					c = fixture.legacyClient()
				}
				outputFile := filepath.Join(t.TempDir(), "ots-instances.json")
				raw := make(map[string]interface{}, len(tc.raw)+1)
				for k, v := range tc.raw {
					raw[k] = v
				}
				raw["output_file"] = outputFile

				ds := ots.DataSourceOtsInstances()
				d := schema.TestResourceDataRaw(t, ds.Schema, raw)
				if err := ds.Read(d, c); err != nil {
					t.Fatalf("data source read returned error: %v", err)
				}

				listRequests := fixture.recordedListRequests()
				if len(listRequests) != 3 {
					t.Fatalf("listinstances request count = %d, want 3", len(listRequests))
				}
				wantTokens := []string{"", "page-2", "page-3"}
				for i, request := range listRequests {
					if got := request.query.Get("NextToken"); got != wantTokens[i] {
						t.Errorf("request #%d NextToken = %q, want %q", i+1, got, wantTokens[i])
					}
					if got := request.query.Get("MaxResults"); got != strconv.Itoa(helper.PageSizeLarge) {
						t.Errorf("request #%d MaxResults = %q, want %d", i+1, got, helper.PageSizeLarge)
					}
				}

				if got := fixture.recordedDescribeRequests(); !reflect.DeepEqual(got, tc.wantDescribe) {
					t.Errorf("getinstance requests = %v, want %v", got, tc.wantDescribe)
				}
				if got := otsInstancesUnitStringList(t, d.Get("names")); !reflect.DeepEqual(got, tc.wantNames) {
					t.Errorf("names = %v, want %v", got, tc.wantNames)
				}
				if got := otsInstancesUnitStringList(t, d.Get("ids")); !reflect.DeepEqual(got, tc.wantNames) {
					t.Errorf("ids = %v, want %v", got, tc.wantNames)
				}
				instancesValue, ok := d.Get("instances").([]interface{})
				if !ok {
					t.Fatalf("instances type = %T, want []interface{}", d.Get("instances"))
				}
				if len(instancesValue) != len(tc.wantNames) {
					t.Fatalf("instances length = %d, want %d", len(instancesValue), len(tc.wantNames))
				}
				for i, wantName := range tc.wantNames {
					item, ok := instancesValue[i].(map[string]interface{})
					if !ok {
						t.Fatalf("instances[%d] type = %T, want map[string]interface{}", i, instancesValue[i])
					}
					if item["id"] != wantName || item["name"] != wantName {
						t.Errorf("instances[%d] id/name = %v/%v, want %s", i, item["id"], item["name"], wantName)
					}
					if item["status"] != string(ots.Running) {
						t.Errorf("instances[%d] status = %v, want %s", i, item["status"], ots.Running)
					}
					if item["description"] != "description-"+wantName {
						t.Errorf("instances[%d] description = %v, want description-%s", i, item["description"], wantName)
					}
				}
				if d.Id() == "" {
					t.Error("data source id is empty")
				}

				content, err := os.ReadFile(outputFile)
				if err != nil {
					t.Fatalf("read output_file: %v", err)
				}
				var written []map[string]interface{}
				if err := json.Unmarshal(content, &written); err != nil {
					t.Fatalf("unmarshal output_file: %v", err)
				}
				if len(written) != len(tc.wantNames) {
					t.Fatalf("output_file entries = %d, want %d", len(written), len(tc.wantNames))
				}
				for i, wantName := range tc.wantNames {
					if written[i]["name"] != wantName {
						t.Errorf("output_file[%d] name = %v, want %s", i, written[i]["name"], wantName)
					}
				}
			})
		}
	}
}

func otsInstancesUnitDescribeResponse(name string, tags map[string]string) map[string]interface{} {
	tagList := make([]map[string]interface{}, 0, len(tags))
	for k, v := range tags {
		tagList = append(tagList, map[string]interface{}{"Key": k, "Value": v})
	}
	return map[string]interface{}{
		"InstanceName":          name,
		"InstanceStatus":        "normal",
		"InstanceSpecification": "Capacity",
		"InstanceDescription":   "description-" + name,
		"CreateTime":            "2026-01-01T00:00:00Z",
		"UserId":                "1234567890",
		"ResourceGroupId":       "rg-test",
		"Quota":                 map[string]interface{}{"TableQuota": 10},
		"Tags":                  tagList,
	}
}

func otsInstancesUnitStringList(t *testing.T, value interface{}) []string {
	t.Helper()
	items, ok := value.([]interface{})
	if !ok {
		t.Fatalf("value type = %T, want []interface{}", value)
	}
	result := make([]string, 0, len(items))
	for i, item := range items {
		str, ok := item.(string)
		if !ok {
			t.Fatalf("item %d type = %T, want string", i, item)
		}
		result = append(result, str)
	}
	return result
}
