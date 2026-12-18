package hsm_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/hsm"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// hsmTestClient builds a client whose hsm endpoint is the given local stub,
// so a test can drive the resource without a real account or purchased
// instances.
func hsmTestClient(t *testing.T, endpoint string) *client.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	endpoints := new(sync.Map)
	config := config.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		ClientReadTimeout:    0,
	}
	client, err := client.NewClient(&config)
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	// Both the tea RPC layer and the legacy SDK prepend the scheme themselves.
	endpoints.Store("hsm", strings.TrimPrefix(endpoint, "http://"))
	return client
}

// hsmClusterTestResource configures a fresh cluster resource against a local
// hsm endpoint.
func hsmClusterTestResource(t *testing.T, endpoint string) (fwresource.Resource, fwschema.Schema) {
	t.Helper()
	client := hsmTestClient(t, endpoint)
	res := hsm.NewClusterResource()
	configurable, ok := res.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("the resource does not implement the Configure interface")
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	res.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	return res, schemaResp.Schema
}

// hsmClusterStubObject is the cluster fixture served by the stub; the
// whitelist mixes spacing so the split-and-trim path is exercised.
const hsmClusterStubBody = `{"RequestId":"mock","Cluster":{
	"ClusterId":"cls-unit",
	"ClusterName":"unit-name",
	"Status":"NEW",
	"CreateTime":1700000000000,
	"RegionId":"cn-hangzhou",
	"VpcId":"vpc-unit",
	"Whitelist":"10.0.0.1, 10.0.0.2",
	"Zones":[{"VSwitchId":"vsw-unit-a","ZoneId":"cn-hangzhou-a"},{"VSwitchId":"vsw-unit-b","ZoneId":"cn-hangzhou-b"}],
	"DeviceType":"t300",
	"ClusterCsr":"-----stub csr-----",
	"ClusterCertificate":"-----stub cluster certificate-----",
	"ClusterOwnerCertificate":"-----stub owner certificate-----",
	"Size":2,
	"Instances":[{"InstanceId":"hsm-unit-a","NodeId":1,"Master":true},{"InstanceId":"hsm-unit-b","NodeId":2,"Master":false}],
	"ClusterMode":0,
	"EntityCertExpireTime":"2033-11-13",
	"CertManaged":false,
	"KmsInstanceId":"kms-unit"
}}`

// hsmClusterStubServer serves the HSM RPC surface from canned fixtures and
// records every served request, so the resource lifecycle can be driven
// without the real product.
type hsmClusterStubServer struct {
	mu       sync.Mutex
	requests []map[string]string

	// Behaviour knobs, mutated only before the resource call is driven.
	deployStatus int    // HTTP answer of QuickDeployCluster
	deployBody   string // body of QuickDeployCluster
	jobBody      string // body of GetJob
	deleteStatus int
	deleteBody   string
	clusterBody  string // body served for GetCluster of "cls-unit"
	clusterGone  bool   // when set, GetCluster answers 404
	clusterIds   []string
	// goneAfterDelete flips the cluster to gone once DeleteCluster succeeded,
	// so the gone-wait observes the deletion.
	goneAfterDelete bool

	server *httptest.Server
}

func newHsmClusterStubServer(t *testing.T, mutate func(*hsmClusterStubServer)) *hsmClusterStubServer {
	t.Helper()
	stub := &hsmClusterStubServer{
		deployStatus: http.StatusOK,
		deployBody:   `{"RequestId":"mock","Job":{"JobId":"job-unit","Status":"running"}}`,
		jobBody:      `{"RequestId":"mock","Job":{"JobId":"job-unit","Status":"success","Response":"{\"ClusterId\":\"cls-unit\"}"}}`,
		deleteStatus: http.StatusOK,
		deleteBody:   `{"RequestId":"mock"}`,
		clusterBody:  hsmClusterStubBody,
		clusterIds:   []string{"cls-unit"},
	}
	if mutate != nil {
		mutate(stub)
	}
	stub.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		form := map[string]string{}
		for key, values := range r.Form {
			if len(values) > 0 {
				form[key] = values[0]
			}
		}
		stub.mu.Lock()
		stub.requests = append(stub.requests, form)
		action := form["Action"]
		deployStatus, deployBody := stub.deployStatus, stub.deployBody
		jobBody := stub.jobBody
		deleteStatus, deleteBody := stub.deleteStatus, stub.deleteBody
		clusterBody, clusterGone := stub.clusterBody, stub.clusterGone
		clusterIds := append([]string(nil), stub.clusterIds...)
		if action == "DeleteCluster" && deleteStatus == http.StatusOK && stub.goneAfterDelete {
			stub.clusterGone = true
			stub.clusterIds = nil
			clusterGone = true
			clusterIds = nil
		}
		stub.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "QuickDeployCluster":
			w.WriteHeader(deployStatus)
			fmt.Fprint(w, deployBody)
		case "GetJob":
			fmt.Fprint(w, jobBody)
		case "GetCluster":
			if clusterGone || form["ClusterId"] != "cls-unit" {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, `{"RequestId":"mock","Code":"Resource.NotFound","Message":"cluster not found"}`)
				return
			}
			fmt.Fprint(w, clusterBody)
		case "ListClusters":
			rows := make([]string, 0, len(clusterIds))
			for _, id := range clusterIds {
				rows = append(rows, fmt.Sprintf(`{"ClusterId":%q,"Status":"NEW"}`, id))
			}
			fmt.Fprintf(w, `{"RequestId":"mock","Clusters":[%s],"CurrentPage":1,"PageSize":100,"Total":%d}`,
				strings.Join(rows, ","), len(clusterIds))
		case "ConfigClusterName", "ConfigClusterWhitelist":
			fmt.Fprint(w, `{"RequestId":"mock"}`)
		case "DeleteCluster":
			if deleteStatus != http.StatusOK {
				w.WriteHeader(deleteStatus)
			}
			fmt.Fprint(w, deleteBody)
		default:
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"Code":"InternalError","Message":"unexpected action %s"}`, action)
		}
	}))
	t.Cleanup(stub.server.Close)
	return stub
}

// served returns a copy of the recorded requests.
func (s *hsmClusterStubServer) served() []map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]map[string]string(nil), s.requests...)
}

// request returns the last recorded request for the action.
func (s *hsmClusterStubServer) request(action string) (map[string]string, bool) {
	var found map[string]string
	for _, form := range s.served() {
		if form["Action"] == action {
			found = form
		}
	}
	return found, found != nil
}

// count returns how many requests were served for the action.
func (s *hsmClusterStubServer) count(action string) int {
	count := 0
	for _, form := range s.served() {
		if form["Action"] == action {
			count++
		}
	}
	return count
}

// hsmClusterTestValue builds one plan or state value. Computed attributes are
// null; id is null for a create plan and the given id for a state value.
// hsmClusterTestValue builds one full attribute value for the resource. The
// id accepts nil (an unset plan id on create) or a string.
func hsmClusterTestValue(t *testing.T, sch fwschema.Schema, id interface{}, name string, whitelist []string) tftypes.Value {
	t.Helper()
	objectType, ok := sch.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema does not describe an object")
	}
	stringList := func(values []string) tftypes.Value {
		listType, ok := objectType.AttributeTypes["whitelist"].(tftypes.List)
		if !ok {
			t.Fatalf("whitelist is not a list: %T", objectType.AttributeTypes["whitelist"])
		}
		if values == nil {
			return tftypes.NewValue(listType, nil)
		}
		elements := make([]tftypes.Value, 0, len(values))
		for _, value := range values {
			elements = append(elements, tftypes.NewValue(tftypes.String, value))
		}
		return tftypes.NewValue(listType, elements)
	}
	timeouts := tftypes.NewValue(objectType.AttributeTypes["timeouts"], map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, nil),
		"update": tftypes.NewValue(tftypes.String, nil),
		"delete": tftypes.NewValue(tftypes.String, nil),
	})
	return tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                        tftypes.NewValue(tftypes.String, id),
		"timeouts":                  timeouts,
		"cluster_name":              tftypes.NewValue(tftypes.String, name),
		"instance_id_list":          stringList([]string{"hsm-unit-a", "hsm-unit-b"}),
		"vpc_id":                    tftypes.NewValue(tftypes.String, "vpc-unit"),
		"vswitch_id_list":           stringList([]string{"vsw-unit-a", "vsw-unit-b"}),
		"whitelist":                 stringList(whitelist),
		"cert_managed":              tftypes.NewValue(tftypes.Bool, nil),
		"status":                    tftypes.NewValue(tftypes.String, nil),
		"create_time":               tftypes.NewValue(tftypes.Number, nil),
		"region_id":                 tftypes.NewValue(tftypes.String, nil),
		"device_type":               tftypes.NewValue(tftypes.String, nil),
		"cluster_csr":               tftypes.NewValue(tftypes.String, nil),
		"cluster_certificate":       tftypes.NewValue(tftypes.String, nil),
		"cluster_owner_certificate": tftypes.NewValue(tftypes.String, nil),
		"size":                      tftypes.NewValue(tftypes.Number, nil),
		"cluster_mode":              tftypes.NewValue(tftypes.Number, nil),
		"entity_cert_expire_time":   tftypes.NewValue(tftypes.String, nil),
		"kms_instance_id":           tftypes.NewValue(tftypes.String, nil),
		"zones":                     tftypes.NewValue(objectType.AttributeTypes["zones"], nil),
		"instances":                 tftypes.NewValue(objectType.AttributeTypes["instances"], nil),
	})
}

// hsmClusterCreateResponse drives one Create against the stub.
func hsmClusterCreateResponse(t *testing.T, res fwresource.Resource, sch fwschema.Schema, name string, whitelist []string) *fwresource.CreateResponse {
	t.Helper()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: sch}}
	res.Create(context.Background(), fwresource.CreateRequest{
		Plan: tfsdk.Plan{Schema: sch, Raw: hsmClusterTestValue(t, sch, nil, name, whitelist)},
	}, resp)
	return resp
}

// hsmClusterReadResponse drives one Read against the stub from the given
// state value.
func hsmClusterReadResponse(t *testing.T, res fwresource.Resource, sch fwschema.Schema, stateValue tftypes.Value) *fwresource.ReadResponse {
	t.Helper()
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Read(context.Background(), fwresource.ReadRequest{
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}, resp)
	return resp
}

// hsmStringListFromState unpacks a state list attribute into plain strings.
func hsmStringListFromState(t *testing.T, list types.List) []string {
	t.Helper()
	values := make([]string, 0, len(list.Elements()))
	for _, element := range list.Elements() {
		value, ok := element.(types.String)
		if !ok {
			t.Fatalf("list element is %T, want types.String", element)
		}
		values = append(values, value.ValueString())
	}
	return values
}

// TestUnitHsmClusterCreateDeploysThroughJob asserts the happy create path:
// the deploy form carries every request field, the job is polled to success,
// and the state is refreshed from GetCluster.
func TestUnitHsmClusterCreateDeploysThroughJob(t *testing.T) {
	stub := newHsmClusterStubServer(t, nil)
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	resp := hsmClusterCreateResponse(t, res, sch, "unit-name", []string{"10.0.0.1", "10.0.0.2"})
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}

	deploy, ok := stub.request("QuickDeployCluster")
	if !ok {
		t.Fatalf("QuickDeployCluster was not called; served=%v", stub.served())
	}
	for key, want := range map[string]string{
		"ClusterName":   "unit-name",
		"VpcId":         "vpc-unit",
		"RegionId":      "cn-hangzhou",
		"VSwitchIdList": `["vsw-unit-a","vsw-unit-b"]`,
		"InstanceList":  `["hsm-unit-a","hsm-unit-b"]`,
		"WhiteList":     `["10.0.0.1","10.0.0.2"]`,
	} {
		if got := deploy[key]; got != want {
			t.Fatalf("QuickDeployCluster %s = %q, want %q", key, got, want)
		}
	}
	if stub.count("GetJob") == 0 || stub.count("GetCluster") == 0 {
		t.Fatalf("the create must poll the job and read the cluster; served=%v", stub.served())
	}

	ctx := context.Background()
	var id types.String
	if err := resp.State.GetAttribute(ctx, path.Root("id"), &id); err != nil {
		t.Fatalf("reading the state id: %v", err)
	}
	if id.ValueString() != "cls-unit" {
		t.Fatalf("state id = %q, want cls-unit", id.ValueString())
	}
	var clusterName types.String
	if err := resp.State.GetAttribute(ctx, path.Root("cluster_name"), &clusterName); err != nil {
		t.Fatalf("reading cluster_name: %v", err)
	}
	if clusterName.ValueString() != "unit-name" {
		t.Fatalf("state cluster_name = %q, want unit-name", clusterName.ValueString())
	}
	var whitelist types.List
	if err := resp.State.GetAttribute(ctx, path.Root("whitelist"), &whitelist); err != nil {
		t.Fatalf("reading whitelist: %v", err)
	}
	if got := hsmStringListFromState(t, whitelist); strings.Join(got, "|") != "10.0.0.1|10.0.0.2" {
		t.Fatalf("state whitelist = %v, want [10.0.0.1 10.0.0.2] (split and trimmed)", got)
	}
	var status types.String
	if err := resp.State.GetAttribute(ctx, path.Root("status"), &status); err != nil {
		t.Fatalf("reading status: %v", err)
	}
	if status.ValueString() != "NEW" {
		t.Fatalf("state status = %q, want NEW", status.ValueString())
	}
	var zones types.List
	if err := resp.State.GetAttribute(ctx, path.Root("zones"), &zones); err != nil {
		t.Fatalf("reading zones: %v", err)
	}
	type zoneRow struct {
		VSwitchId string `tfsdk:"vswitch_id"`
		ZoneId    string `tfsdk:"zone_id"`
	}
	var zoneRows []zoneRow
	if diags := zones.ElementsAs(ctx, &zoneRows, false); diags.HasError() {
		t.Fatalf("decoding zones: %v", diags)
	}
	if len(zoneRows) != 2 || zoneRows[0].VSwitchId != "vsw-unit-a" || zoneRows[0].ZoneId != "cn-hangzhou-a" ||
		zoneRows[1].VSwitchId != "vsw-unit-b" || zoneRows[1].ZoneId != "cn-hangzhou-b" {
		t.Fatalf("state zones = %+v", zoneRows)
	}
	var instances types.List
	if err := resp.State.GetAttribute(ctx, path.Root("instances"), &instances); err != nil {
		t.Fatalf("reading instances: %v", err)
	}
	type instanceRow struct {
		InstanceId string `tfsdk:"instance_id"`
		NodeId     int64  `tfsdk:"node_id"`
		Master     bool   `tfsdk:"master"`
	}
	var instanceRows []instanceRow
	if diags := instances.ElementsAs(ctx, &instanceRows, false); diags.HasError() {
		t.Fatalf("decoding instances: %v", diags)
	}
	if len(instanceRows) != 2 || instanceRows[0].InstanceId != "hsm-unit-a" || instanceRows[0].NodeId != 1 || !instanceRows[0].Master ||
		instanceRows[1].InstanceId != "hsm-unit-b" || instanceRows[1].NodeId != 2 || instanceRows[1].Master {
		t.Fatalf("state instances = %+v", instanceRows)
	}
	var instanceIdList types.List
	if err := resp.State.GetAttribute(ctx, path.Root("instance_id_list"), &instanceIdList); err != nil {
		t.Fatalf("reading instance_id_list: %v", err)
	}
	if got := hsmStringListFromState(t, instanceIdList); strings.Join(got, "|") != "hsm-unit-a|hsm-unit-b" {
		t.Fatalf("state instance_id_list = %v, want the request values", got)
	}
	var vswitchIdList types.List
	if err := resp.State.GetAttribute(ctx, path.Root("vswitch_id_list"), &vswitchIdList); err != nil {
		t.Fatalf("reading vswitch_id_list: %v", err)
	}
	if got := hsmStringListFromState(t, vswitchIdList); strings.Join(got, "|") != "vsw-unit-a|vsw-unit-b" {
		t.Fatalf("state vswitch_id_list = %v, want the request values", got)
	}
}

// TestUnitHsmClusterCreateFallsBackToNameWhenJobOmitsClusterId covers the
// deploy job that succeeds without a usable ClusterId payload: the identity
// is recovered by listing clusters and matching the name.
func TestUnitHsmClusterCreateFallsBackToNameWhenJobOmitsClusterId(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.jobBody = `{"RequestId":"mock","Job":{"JobId":"job-unit","Status":"success","Response":""}}`
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	resp := hsmClusterCreateResponse(t, res, sch, "unit-name", []string{"10.0.0.1"})
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if stub.count("ListClusters") == 0 {
		t.Fatalf("the name fallback must list the clusters; served=%v", stub.served())
	}
	var id types.String
	if err := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); err != nil {
		t.Fatalf("reading the state id: %v", err)
	}
	if id.ValueString() != "cls-unit" {
		t.Fatalf("state id = %q, want cls-unit", id.ValueString())
	}
}

// TestUnitHsmClusterCreateUncertainReportsCandidateWithoutTakeOver injects a
// server error into QuickDeployCluster while a same-name cluster exists
// afterwards: the outcome is uncertain, and an uncertain failure carries no
// request correlation or idempotency token, so the same-name match cannot
// prove this request created the cluster. The provider must NOT record the
// candidate in the state (a framework create keeps state written before an
// error and Terraform would taint the resource, so the next apply would
// destroy a cluster that may belong to another request); instead the error
// lists the candidate id and the manual ownership check and import guidance,
// and the deploy is retried only once because the create write is not
// idempotent.
func TestUnitHsmClusterCreateUncertainReportsCandidateWithoutTakeOver(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.deployStatus = http.StatusInternalServerError
		s.deployBody = `{"Code":"InternalError","Message":"mock deploy failure"}`
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	resp := hsmClusterCreateResponse(t, res, sch, "unit-name", []string{"10.0.0.1"})
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the uncertain create must surface a diagnostic")
	}
	diagnosticText := fmt.Sprintf("%v", resp.Diagnostics)
	if !strings.Contains(diagnosticText, "create result is uncertain") {
		t.Fatalf("diagnostics must explain the uncertainty, got: %v", resp.Diagnostics)
	}
	if !strings.Contains(diagnosticText, "was NOT recorded in the Terraform state") || !strings.Contains(diagnosticText, "cls-unit") {
		t.Fatalf("diagnostics must report the candidate id and the missing state record, got: %v", resp.Diagnostics)
	}
	if !strings.Contains(diagnosticText, "terraform import alicloud_hsm_cluster.<name> cls-unit") {
		t.Fatalf("diagnostics must carry the import guidance for the candidate, got: %v", resp.Diagnostics)
	}
	if stub.count("QuickDeployCluster") != 1 {
		t.Fatalf("QuickDeployCluster was called %d times, want exactly 1 (non-idempotent write)", stub.count("QuickDeployCluster"))
	}
	if stub.count("ListClusters") == 0 {
		t.Fatalf("the candidate lookup must list the clusters; served=%v", stub.served())
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("a same-name cluster after an uncertain failure must not be taken over into the state, got %v", resp.State.Raw)
	}
}

// TestUnitHsmClusterCreateJobWaitFailureReportsDeployedCluster covers the job
// wait ending in a failure while the cluster actually got deployed: the
// bounded name lookup must find it, record it in the state (tainted), and
// report it in the diagnostic instead of surfacing only the job error.
func TestUnitHsmClusterCreateJobWaitFailureReportsDeployedCluster(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.jobBody = `{"RequestId":"mock","Job":{"JobId":"job-unit","Status":"fail","Error":"mock job failure"}}`
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	resp := hsmClusterCreateResponse(t, res, sch, "unit-name", []string{"10.0.0.1"})
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the failed job wait must surface a diagnostic")
	}
	diagnosticText := fmt.Sprintf("%v", resp.Diagnostics)
	if !strings.Contains(diagnosticText, "waiting for the deployment job") || !strings.Contains(diagnosticText, "mock job failure") {
		t.Fatalf("diagnostics must surface the job failure, got: %v", resp.Diagnostics)
	}
	if !strings.Contains(diagnosticText, "unit-name") || !strings.Contains(diagnosticText, "cls-unit") || !strings.Contains(diagnosticText, "marked it tainted") {
		t.Fatalf("diagnostics must report the deployed cluster, its id and the tainted state, got: %v", resp.Diagnostics)
	}
	if stub.count("ListClusters") == 0 {
		t.Fatalf("the recovery lookup must list the clusters; served=%v", stub.served())
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("the deployed cluster must be recorded in the state before the error is raised, got %v", resp.State.Raw)
	}
	var id types.String
	if err := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); err != nil {
		t.Fatalf("reading the state id: %v", err)
	}
	if id.ValueString() != "cls-unit" {
		t.Fatalf("state id = %q, want cls-unit", id.ValueString())
	}
}

// TestUnitHsmClusterCreateDeterministicRejection covers the opposite branch: a
// 4xx business rejection is certain, so no recovery read happens and no state
// is written.
func TestUnitHsmClusterCreateDeterministicRejection(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.deployStatus = http.StatusBadRequest
		s.deployBody = `{"Code":"ClusterName.Exist","Message":"the cluster name already exists"}`
		s.clusterIds = nil
		s.clusterGone = true
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	resp := hsmClusterCreateResponse(t, res, sch, "unit-name", []string{"10.0.0.1"})
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the rejected create must surface a diagnostic")
	}
	if stub.count("QuickDeployCluster") != 1 {
		t.Fatalf("QuickDeployCluster was called %d times, want exactly 1", stub.count("QuickDeployCluster"))
	}
	if stub.count("ListClusters") != 0 {
		t.Fatalf("a deterministic rejection must not trigger the recovery lookup; served=%v", stub.served())
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("a rejected create must not write state, got %v", resp.State.Raw)
	}
}

// TestUnitHsmClusterCreateUnfollowableJobTracksVisibleCluster: QuickDeployCluster
// is accepted but its response carries no readable Job object, so the job
// cannot be followed; a cluster with the requested name is already visible, so
// it must be recorded in the state (tainted) before the error is raised.
func TestUnitHsmClusterCreateUnfollowableJobTracksVisibleCluster(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.deployBody = `{"RequestId":"mock"}`
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	resp := hsmClusterCreateResponse(t, res, sch, "unit-name", []string{"10.0.0.1"})
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the unfollowable job must surface a diagnostic")
	}
	diagnosticText := fmt.Sprintf("%v", resp.Diagnostics)
	if !strings.Contains(diagnosticText, "following the deployment job") || !strings.Contains(diagnosticText, "marked it tainted") {
		t.Fatalf("diagnostics must explain the unfollowable job and the tainted state, got: %v", resp.Diagnostics)
	}
	if stub.count("ListClusters") == 0 {
		t.Fatalf("the recovery lookup must list the clusters; served=%v", stub.served())
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("the visible cluster must be recorded in the state, got %v", resp.State.Raw)
	}
	var id types.String
	if err := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); err != nil {
		t.Fatalf("reading the state id: %v", err)
	}
	if id.ValueString() != "cls-unit" {
		t.Fatalf("state id = %q, want cls-unit", id.ValueString())
	}
}

// TestUnitHsmClusterCreateUnfollowableJobReportsUnknownWhenNotVisible: when the
// job cannot be followed and no cluster with the requested name is visible
// yet, the identity cannot be recorded; the diagnostic reports the unknown
// deployment result and the state stays empty.
func TestUnitHsmClusterCreateUnfollowableJobReportsUnknownWhenNotVisible(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.deployBody = `{"RequestId":"mock","Job":{"Status":"running"}}`
		s.clusterIds = nil
		s.clusterGone = true
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	resp := hsmClusterCreateResponse(t, res, sch, "unit-name", []string{"10.0.0.1"})
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the unfollowable job must surface a diagnostic")
	}
	diagnosticText := fmt.Sprintf("%v", resp.Diagnostics)
	if !strings.Contains(diagnosticText, "deployment job cannot be followed") || !strings.Contains(diagnosticText, "deployment result is unknown") {
		t.Fatalf("diagnostics must report the unknown deployment result, got: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("no cluster is visible, so the state must stay empty, got %v", resp.State.Raw)
	}
}

// TestUnitHsmClusterReadRemovesMissingCluster: a 404 removes the cluster from
// state.
func TestUnitHsmClusterReadRemovesMissingCluster(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.clusterGone = true
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	stateValue := hsmClusterTestValue(t, sch, "cls-unit", "unit-name", []string{"10.0.0.1"})
	resp := hsmClusterReadResponse(t, res, sch, stateValue)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("the missing cluster must be removed from state, got %v", resp.State.Raw)
	}
}

// TestUnitHsmClusterReadKeepsStateOnMalformedResponse: a present field with
// an unexpected type is an error, and the state is kept untouched.
func TestUnitHsmClusterReadKeepsStateOnMalformedResponse(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.clusterBody = `{"RequestId":"mock","Cluster":{"ClusterId":"cls-unit","ClusterName":12345,"Status":"NEW"}}`
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	stateValue := hsmClusterTestValue(t, sch, "cls-unit", "unit-name", []string{"10.0.0.1"})
	resp := hsmClusterReadResponse(t, res, sch, stateValue)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the malformed response must surface a diagnostic")
	}
	if !resp.State.Raw.Equal(stateValue) {
		t.Fatalf("the state must be kept untouched on a mapping error")
	}
}

// TestUnitHsmClusterReadDerivesRequestOnlyFieldsForImport: an import has no
// prior values for the deployment lists, so Read recovers them from the
// Instances and Zones collections.
func TestUnitHsmClusterReadDerivesRequestOnlyFieldsForImport(t *testing.T) {
	stub := newHsmClusterStubServer(t, nil)
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	ctx := context.Background()
	objectType, ok := sch.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema does not describe an object")
	}
	// Import state: only the id, every other attribute null.
	raw := map[string]tftypes.Value{}
	for name, attrType := range objectType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	raw["id"] = tftypes.NewValue(tftypes.String, "cls-unit")
	stateValue := tftypes.NewValue(objectType, raw)
	resp := hsmClusterReadResponse(t, res, sch, stateValue)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	var instanceIdList types.List
	if err := resp.State.GetAttribute(ctx, path.Root("instance_id_list"), &instanceIdList); err != nil {
		t.Fatalf("reading instance_id_list: %v", err)
	}
	if got := hsmStringListFromState(t, instanceIdList); strings.Join(got, "|") != "hsm-unit-a|hsm-unit-b" {
		t.Fatalf("imported instance_id_list = %v, want the Instances members", got)
	}
	var vswitchIdList types.List
	if err := resp.State.GetAttribute(ctx, path.Root("vswitch_id_list"), &vswitchIdList); err != nil {
		t.Fatalf("reading vswitch_id_list: %v", err)
	}
	if got := hsmStringListFromState(t, vswitchIdList); strings.Join(got, "|") != "vsw-unit-a|vsw-unit-b" {
		t.Fatalf("imported vswitch_id_list = %v, want the Zones members", got)
	}
}

// TestUnitHsmClusterReadClearsWhitelistWhenOmitted: the GetCluster response
// omits the Whitelist field; during a refresh a non-empty prior list is
// cleared instead of preserved, so a whitelist emptied outside Terraform (if
// the product reports an empty whitelist by omitting the field) shows up as
// drift instead of never converging.
func TestUnitHsmClusterReadClearsWhitelistWhenOmitted(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.clusterBody = strings.ReplaceAll(hsmClusterStubBody, `"Whitelist":"10.0.0.1, 10.0.0.2",`, ``)
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	stateValue := hsmClusterTestValue(t, sch, "cls-unit", "unit-name", []string{"10.0.0.1", "10.0.0.2"})
	resp := hsmClusterReadResponse(t, res, sch, stateValue)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	var whitelist types.List
	if err := resp.State.GetAttribute(context.Background(), path.Root("whitelist"), &whitelist); err != nil {
		t.Fatalf("reading whitelist: %v", err)
	}
	if !whitelist.IsNull() {
		t.Fatalf("the omitted whitelist must clear the prior list during a refresh, got %v", whitelist)
	}
}

// TestUnitHsmClusterUpdateKeepsWhitelistWhenServerOmitsIt: the confirmation
// read omits the Whitelist field, but an apply confirmation preserves the
// planned value so the written state stays identical to the applied plan.
func TestUnitHsmClusterUpdateKeepsWhitelistWhenServerOmitsIt(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.clusterBody = strings.ReplaceAll(hsmClusterStubBody, `"Whitelist":"10.0.0.1, 10.0.0.2",`, ``)
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	ctx := context.Background()
	planValue := hsmClusterTestValue(t, sch, "cls-unit", "unit-name", []string{"10.0.0.1", "10.0.0.2"})
	stateValue := hsmClusterTestValue(t, sch, "cls-unit", "unit-name", []string{"10.0.0.1"})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(ctx, fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: sch, Raw: planValue},
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	var whitelist types.List
	if err := resp.State.GetAttribute(ctx, path.Root("whitelist"), &whitelist); err != nil {
		t.Fatalf("reading whitelist: %v", err)
	}
	if got := hsmStringListFromState(t, whitelist); strings.Join(got, "|") != "10.0.0.1|10.0.0.2" {
		t.Fatalf("state whitelist = %v, want the planned values preserved on the omitted field", got)
	}
}

// TestUnitHsmClusterUpdateKeepsStateWhenClusterGone: the cluster disappears
// outside Terraform before the confirmation read of an update. Update must not
// return a null state (the framework rejects that and the deletion must stay
// visible to the user): the state is kept and the removal is left to Read
// during the next refresh.
func TestUnitHsmClusterUpdateKeepsStateWhenClusterGone(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.clusterGone = true
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	ctx := context.Background()
	planValue := hsmClusterTestValue(t, sch, "cls-unit", "renamed-unit", []string{"10.0.0.1"})
	stateValue := hsmClusterTestValue(t, sch, "cls-unit", "unit-name", []string{"10.0.0.1"})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(ctx, fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: sch, Raw: planValue},
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the missing cluster must surface a diagnostic during the update")
	}
	if !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "no longer exists") {
		t.Fatalf("diagnostics must explain the externally deleted cluster, got: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("Update must keep the prior state when the cluster is gone, got a null state")
	}
}

// TestUnitHsmClusterUpdateAppliesNameAndWhitelist drives an update that
// changes the name and the whitelist: both configuration calls are sent, and
// the state is refreshed from the confirmation read.
func TestUnitHsmClusterUpdateAppliesNameAndWhitelist(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.clusterBody = strings.ReplaceAll(hsmClusterStubBody, `"ClusterName":"unit-name"`, `"ClusterName":"renamed-unit"`)
		s.clusterBody = strings.ReplaceAll(s.clusterBody, `"Whitelist":"10.0.0.1, 10.0.0.2"`, `"Whitelist":"10.0.0.1, 10.0.0.3"`)
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	ctx := context.Background()
	planValue := hsmClusterTestValue(t, sch, "cls-unit", "renamed-unit", []string{"10.0.0.1", "10.0.0.3"})
	stateValue := hsmClusterTestValue(t, sch, "cls-unit", "unit-name", []string{"10.0.0.1", "10.0.0.2"})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(ctx, fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: sch, Raw: planValue},
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}

	rename, ok := stub.request("ConfigClusterName")
	if !ok {
		t.Fatalf("ConfigClusterName was not called; served=%v", stub.served())
	}
	if rename["ClusterId"] != "cls-unit" || rename["ClusterName"] != "renamed-unit" {
		t.Fatalf("ConfigClusterName form = %v", rename)
	}
	whitelistCall, ok := stub.request("ConfigClusterWhitelist")
	if !ok {
		t.Fatalf("ConfigClusterWhitelist was not called; served=%v", stub.served())
	}
	if whitelistCall["ClusterId"] != "cls-unit" || whitelistCall["Whitelist"] != "10.0.0.1,10.0.0.3" {
		t.Fatalf("ConfigClusterWhitelist form = %v, want the comma-joined whitelist", whitelistCall)
	}
	var clusterName types.String
	if err := resp.State.GetAttribute(ctx, path.Root("cluster_name"), &clusterName); err != nil {
		t.Fatalf("reading cluster_name: %v", err)
	}
	if clusterName.ValueString() != "renamed-unit" {
		t.Fatalf("state cluster_name = %q, want renamed-unit", clusterName.ValueString())
	}
	var whitelist types.List
	if err := resp.State.GetAttribute(ctx, path.Root("whitelist"), &whitelist); err != nil {
		t.Fatalf("reading whitelist: %v", err)
	}
	if got := hsmStringListFromState(t, whitelist); strings.Join(got, "|") != "10.0.0.1|10.0.0.3" {
		t.Fatalf("state whitelist = %v, want the confirmation read values", got)
	}
	var id types.String
	if err := resp.State.GetAttribute(ctx, path.Root("id"), &id); err != nil {
		t.Fatalf("reading the state id: %v", err)
	}
	if id.ValueString() != "cls-unit" {
		t.Fatalf("state id = %q, want cls-unit", id.ValueString())
	}
}

// TestUnitHsmClusterUpdateSkipsUnorderedWhitelist: a whitelist that only
// changed order is not a change, so no configuration call is sent.
func TestUnitHsmClusterUpdateSkipsUnorderedWhitelist(t *testing.T) {
	stub := newHsmClusterStubServer(t, nil)
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	planValue := hsmClusterTestValue(t, sch, "cls-unit", "unit-name", []string{"10.0.0.2", "10.0.0.1"})
	stateValue := hsmClusterTestValue(t, sch, "cls-unit", "unit-name", []string{"10.0.0.1", "10.0.0.2"})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: sch, Raw: planValue},
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if stub.count("ConfigClusterName") != 0 || stub.count("ConfigClusterWhitelist") != 0 {
		t.Fatalf("an order-only whitelist change must not call the configuration APIs; served=%v", stub.served())
	}
}

// TestUnitHsmClusterUpdateKeepsPlanOrderWhenServerReordersWhitelist: the
// GetCluster whitelist string carries no contractual order, while Terraform
// compares lists element by element, so the confirmation read keeps the
// requested order whenever the entries match.
func TestUnitHsmClusterUpdateKeepsPlanOrderWhenServerReordersWhitelist(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.clusterBody = strings.ReplaceAll(hsmClusterStubBody, `"Whitelist":"10.0.0.1, 10.0.0.2"`, `"Whitelist":"10.0.0.2, 10.0.0.1"`)
		s.clusterBody = strings.ReplaceAll(s.clusterBody, `"ClusterName":"unit-name"`, `"ClusterName":"renamed-unit"`)
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	ctx := context.Background()
	planValue := hsmClusterTestValue(t, sch, "cls-unit", "renamed-unit", []string{"10.0.0.1", "10.0.0.2"})
	stateValue := hsmClusterTestValue(t, sch, "cls-unit", "unit-name", []string{"10.0.0.1", "10.0.0.2"})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Update(ctx, fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: sch, Raw: planValue},
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	var whitelist types.List
	if err := resp.State.GetAttribute(ctx, path.Root("whitelist"), &whitelist); err != nil {
		t.Fatalf("reading whitelist: %v", err)
	}
	if got := hsmStringListFromState(t, whitelist); strings.Join(got, "|") != "10.0.0.1|10.0.0.2" {
		t.Fatalf("state whitelist = %v, want the requested order [10.0.0.1 10.0.0.2] despite the reordered server string", got)
	}
}

// TestUnitHsmClusterDeleteRefusesNonEmptyCluster: the product rejects deleting
// a cluster that still holds instances, so the state is kept.
func TestUnitHsmClusterDeleteRefusesNonEmptyCluster(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.deleteStatus = http.StatusForbidden
		s.deleteBody = `{"Code":"DeleteCluster.IncorrectState","Message":"Cluster not empty, please remove all instances first"}`
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	stateValue := hsmClusterTestValue(t, sch, "cls-unit", "unit-name", []string{"10.0.0.1"})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Delete(context.Background(), fwresource.DeleteRequest{
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the refused delete must surface a diagnostic")
	}
	if !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "not empty") {
		t.Fatalf("diagnostics must explain the not-empty refusal, got: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("the refused delete must keep the state")
	}
}

// TestUnitHsmClusterDeleteRemovesCluster: a successful delete waits until the
// cluster is gone and then removes it from state.
func TestUnitHsmClusterDeleteRemovesCluster(t *testing.T) {
	stub := newHsmClusterStubServer(t, func(s *hsmClusterStubServer) {
		s.goneAfterDelete = true
	})
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	stateValue := hsmClusterTestValue(t, sch, "cls-unit", "unit-name", []string{"10.0.0.1"})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: sch, Raw: stateValue}}
	res.Delete(context.Background(), fwresource.DeleteRequest{
		State: tfsdk.State{Schema: sch, Raw: stateValue},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	deleteCall, ok := stub.request("DeleteCluster")
	if !ok {
		t.Fatalf("DeleteCluster was not called; served=%v", stub.served())
	}
	if deleteCall["ClusterId"] != "cls-unit" {
		t.Fatalf("DeleteCluster form = %v", deleteCall)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("the deleted cluster must be removed from state, got %v", resp.State.Raw)
	}
}

// TestUnitHsmClusterImportRejectsBlankId: an import with a blank id fails
// instead of importing an empty identity.
func TestUnitHsmClusterImportRejectsBlankId(t *testing.T) {
	stub := newHsmClusterStubServer(t, nil)
	res, sch := hsmClusterTestResource(t, stub.server.URL)
	resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(context.Background()), nil)}}
	importer, ok := res.(fwresource.ResourceWithImportState)
	if !ok {
		t.Fatal("the resource does not support import")
	}
	importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "  "}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the blank import id must surface a diagnostic")
	}
}

// hsmTestInstanceIds returns the pre-purchased instance ids provided through
// ALICLOUD_HSM_INSTANCE_IDS.
func hsmTestInstanceIds(t *testing.T) []string {
	t.Helper()
	raw := strings.TrimSpace(os.Getenv("ALICLOUD_HSM_INSTANCE_IDS"))
	if raw == "" {
		return nil
	}
	ids := make([]string, 0, 2)
	for _, value := range strings.Split(raw, ",") {
		if value = strings.TrimSpace(value); value != "" {
			ids = append(ids, value)
		}
	}
	return ids
}

// TestAccAliCloudHsmCluster_basic covers the create, import, update and
// destroy lifecycle. Deploying a cluster consumes pre-purchased HSM
// instances, and purchasing has no API channel (the product-side gap is
// recorded in the delivery report), so the test is gated on at least two
// existing instance ids in ALICLOUD_HSM_INSTANCE_IDS; without them it skips
// and records the account-blocked state instead of failing.
func TestAccAliCloudHsmCluster_basic(t *testing.T) {
	instances := hsmTestInstanceIds(t)
	if len(instances) < 2 {
		t.Skipf("ALICLOUD_HSM_INSTANCE_IDS must carry at least two pre-purchased HSM instance ids to deploy a cluster; got %d. Creating a cluster requires purchased instances, which this provider does not provision.", len(instances))
	}
	resourceId := "alicloud_hsm_cluster.default"
	name := fmt.Sprintf("tf-testacc-hsm-cluster-%d", tfacctest.RandIntRange(10000, 99999))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckHsmClusterDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudHsmClusterBasic(name, instances, `["10.0.0.1","10.0.0.2"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "cluster_name", name),
					resource.TestCheckResourceAttr(resourceId, "instance_id_list.#", fmt.Sprintf("%d", len(instances))),
					resource.TestCheckResourceAttr(resourceId, "vswitch_id_list.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "whitelist.#", "2"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "region_id"),
					resource.TestCheckResourceAttr(resourceId, "zones.#", "2"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.#"),
				),
			},
			{
				// The deployment lists are recovered from the Instances and
				// Zones collections on import, but the product does not
				// contract their order against the request, so the
				// verification skips the two request-only lists.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"instance_id_list", "vswitch_id_list", "timeouts"},
			},
			{
				Config: testAccAliCloudHsmClusterBasic(name, instances, `["10.0.0.1","10.0.0.3"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cluster_name", name),
					resource.TestCheckResourceAttr(resourceId, "whitelist.#", "2"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"instance_id_list", "vswitch_id_list", "timeouts"},
			},
			{
				Config: testAccAliCloudHsmClusterBasic(name, instances, `["10.0.0.1","10.0.0.3"]`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestAccAliCloudHsmCluster_complete covers the full-configuration variant of
// the cluster lifecycle: the first step configures every configurable
// attribute, including the optional cert_managed deployment setting and the
// timeouts block, so the create request and the read-back of cert_managed are
// asserted; the later steps drive the documented whitelist clearing conversion
// (an update that sets the list to empty clears the whitelist) and restore a
// non-empty whitelist afterwards. Like basic, the test is gated on at least
// two pre-purchased HSM instance ids in ALICLOUD_HSM_INSTANCE_IDS.
func TestAccAliCloudHsmCluster_complete(t *testing.T) {
	instances := hsmTestInstanceIds(t)
	if len(instances) < 2 {
		t.Skipf("ALICLOUD_HSM_INSTANCE_IDS must carry at least two pre-purchased HSM instance ids to deploy a cluster; got %d. Creating a cluster requires purchased instances, which this provider does not provision.", len(instances))
	}
	resourceId := "alicloud_hsm_cluster.default"
	name := fmt.Sprintf("tf-testacc-hsm-cluster-%d", tfacctest.RandIntRange(10000, 99999))
	// The deployment lists are request-only collections whose imported order
	// is not contractual, and timeouts are client-side settings; none of the
	// three round-trips through GetCluster.
	importVerifyIgnore := []string{"instance_id_list", "vswitch_id_list", "timeouts"}
	// The import after the clearing step additionally ignores the whitelist
	// itself: the import read maps a cleared whitelist to null while the
	// applied configuration stays a zero-element list, and that
	// representation difference is not a server-side value difference.
	importVerifyIgnoreWithWhitelist := append(append([]string{}, importVerifyIgnore...), "whitelist")
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckHsmClusterDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudHsmClusterComplete(name, instances, `["10.0.0.1","10.0.0.2"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "cluster_name", name),
					resource.TestCheckResourceAttr(resourceId, "instance_id_list.#", fmt.Sprintf("%d", len(instances))),
					resource.TestCheckResourceAttr(resourceId, "vswitch_id_list.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "whitelist.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "cert_managed", "true"),
					resource.TestCheckResourceAttr(resourceId, "size", fmt.Sprintf("%d", len(instances))),
					resource.TestCheckResourceAttrSet(resourceId, "device_type"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "region_id"),
					resource.TestCheckResourceAttr(resourceId, "zones.#", "2"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.#"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importVerifyIgnore,
			},
			{
				// The documented clearing conversion: an update that sets the
				// whitelist to an empty list clears the remote whitelist. The
				// read-back then carries no entries, either as a zero-element
				// list (the confirmation read keeps the applied empty list when
				// the response omits the field) or as null (the response
				// reports an empty whitelist string), so the custom check
				// accepts either representation of "no entries".
				Config: testAccAliCloudHsmClusterComplete(name, instances, `[]`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckHsmClusterWhitelistCleared(resourceId),
					resource.TestCheckResourceAttr(resourceId, "cert_managed", "true"),
				),
			},
			{
				// The import read maps a cleared whitelist to null (the product
				// reports it as an empty string or omits the field), while the
				// applied empty-list configuration stays a zero-element list in
				// the state; the ignore below covers only that representation
				// difference of "no entries", while the whitelist round trip
				// itself is verified by the import steps around this one.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importVerifyIgnoreWithWhitelist,
			},
			{
				// Restoring a non-empty whitelist after the clearing conversion
				// re-applies it in place.
				Config: testAccAliCloudHsmClusterComplete(name, instances, `["10.0.0.1","10.0.0.4"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "whitelist.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "cert_managed", "true"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importVerifyIgnore,
			},
			{
				Config: testAccAliCloudHsmClusterComplete(name, instances, `["10.0.0.1","10.0.0.4"]`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// testAccCheckHsmClusterDestroy verifies the cluster is gone after destroy.
func testAccCheckHsmClusterDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_hsm_cluster" {
			continue
		}
		_, err := client.RpcPostWithContext(context.Background(), "hsm", "2023-11-13", "GetCluster", nil, map[string]interface{}{
			"ClusterId": rs.Primary.ID,
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"Resource.NotFound", "ClusterIdIsNotExists.Error", "InvalidClusterId"}) {
				return nil
			}
			return fmt.Errorf("checking the cluster %s after destroy: %v", rs.Primary.ID, err)
		}
		return fmt.Errorf("the cluster %s still exists after destroy", rs.Primary.ID)
	}
	return nil
}

// testAccCheckHsmClusterWhitelistCleared verifies the whitelist carries no
// entries after the clearing update, accepting either representation of an
// empty whitelist (a zero-element list or a null attribute).
func testAccCheckHsmClusterWhitelistCleared(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if count, ok := rs.Primary.Attributes["whitelist.#"]; ok && count != "0" {
			return fmt.Errorf("whitelist still carries %s entries after the clearing update", count)
		}
		return nil
	}
}

// testAccAliCloudHsmClusterBasic builds the acceptance config with a fixture
// network and the pre-purchased instances.
func testAccAliCloudHsmClusterBasic(name string, instances []string, whitelist string) string {
	quoted := make([]string, 0, len(instances))
	for _, id := range instances {
		quoted = append(quoted, fmt.Sprintf("%q", id))
	}
	return fmt.Sprintf(`
variable "name" {
  default = %[1]q
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "a" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = "172.16.0.0/21"
  zone_id    = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_vswitch" "b" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = "172.16.8.0/21"
  zone_id    = data.alicloud_zones.default.zones.1.id
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_hsm_cluster" "default" {
  cluster_name     = var.name
  vpc_id           = alicloud_vpc.default.id
  vswitch_id_list  = [alicloud_vswitch.a.id, alicloud_vswitch.b.id]
  instance_id_list = [%[2]s]
  whitelist        = %[3]s
}
`, name, strings.Join(quoted, ", "), whitelist)
}

// testAccAliCloudHsmClusterComplete builds the full-configuration acceptance
// variant: unlike basic, it also sets the optional cert_managed deployment
// flag and the user-configurable operation timeouts block.
func testAccAliCloudHsmClusterComplete(name string, instances []string, whitelist string) string {
	quoted := make([]string, 0, len(instances))
	for _, id := range instances {
		quoted = append(quoted, fmt.Sprintf("%q", id))
	}
	return fmt.Sprintf(`
variable "name" {
  default = %[1]q
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "a" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = "172.16.0.0/21"
  zone_id    = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_vswitch" "b" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = "172.16.8.0/21"
  zone_id    = data.alicloud_zones.default.zones.1.id
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_hsm_cluster" "default" {
  cluster_name     = var.name
  vpc_id           = alicloud_vpc.default.id
  vswitch_id_list  = [alicloud_vswitch.a.id, alicloud_vswitch.b.id]
  instance_id_list = [%[2]s]
  whitelist        = %[3]s
  cert_managed     = true

  timeouts {
    create = "30m"
    update = "10m"
  }
}
`, name, strings.Join(quoted, ", "), whitelist)
}
