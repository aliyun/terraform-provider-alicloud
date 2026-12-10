package rds

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var postgresExtensionsResourceTestTimeoutsType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
	"create": tftypes.String,
	"read":   tftypes.String,
	"update": tftypes.String,
	"delete": tftypes.String,
}}

func postgresExtensionsResourceTestTimeouts(create, read, update, delete interface{}) tftypes.Value {
	return tftypes.NewValue(postgresExtensionsResourceTestTimeoutsType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, create),
		"read":   tftypes.NewValue(tftypes.String, read),
		"update": tftypes.NewValue(tftypes.String, update),
		"delete": tftypes.NewValue(tftypes.String, delete),
	})
}

func postgresExtensionsResourceTestPlan(t *testing.T, extensionNames []string, timeouts tftypes.Value) tfsdk.Plan {
	t.Helper()
	var schemaResponse resource.SchemaResponse
	NewPostgresExtensionsResource().Schema(context.Background(), resource.SchemaRequest{}, &schemaResponse)
	objectType := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	values := make([]tftypes.Value, 0, len(extensionNames))
	for _, name := range extensionNames {
		values = append(values, tftypes.NewValue(tftypes.String, name))
	}
	return tfsdk.Plan{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, map[string]tftypes.Value{
		"db_instance_id": tftypes.NewValue(tftypes.String, "pgm-test"),
		"db_name":        tftypes.NewValue(tftypes.String, "appdb"),
		"extensions":     tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, values),
		"account_name":   tftypes.NewValue(tftypes.String, "extensionadmin"),
		"timeouts":       timeouts,
	})}
}

func postgresExtensionsResourceTestState(t *testing.T, extensionNames []string) tfsdk.State {
	t.Helper()
	plan := postgresExtensionsResourceTestPlan(t, extensionNames, tftypes.NewValue(postgresExtensionsResourceTestTimeoutsType, nil))
	return tfsdk.State{Schema: plan.Schema, Raw: plan.Raw}
}

func postgresExtensionsResourceTestEmptyState(t *testing.T) tfsdk.State {
	t.Helper()
	plan := postgresExtensionsResourceTestPlan(t, []string{"pgcrypto"}, tftypes.NewValue(postgresExtensionsResourceTestTimeoutsType, nil))
	return tfsdk.State{Schema: plan.Schema, Raw: tftypes.NewValue(plan.Raw.Type(), nil)}
}

func postgresExtensionsResourceForTest(t *testing.T, handler http.HandlerFunc) resource.Resource {
	t.Helper()
	r := NewPostgresExtensionsResource()
	var response resource.ConfigureResponse
	r.(resource.ResourceWithConfigure).Configure(context.Background(), resource.ConfigureRequest{ProviderData: rdsAccountTestClient(t, handler)}, &response)
	if response.Diagnostics.HasError() {
		t.Fatal(response.Diagnostics)
	}
	return r
}

func postgresExtensionsTestIdentity(t *testing.T) *tfsdk.ResourceIdentity {
	t.Helper()
	var response resource.IdentitySchemaResponse
	NewPostgresExtensionsResource().(resource.ResourceWithIdentity).IdentitySchema(context.Background(), resource.IdentitySchemaRequest{}, &response)
	if response.Diagnostics.HasError() {
		t.Fatal(response.Diagnostics)
	}
	objectType := response.IdentitySchema.Type().TerraformType(context.Background()).(tftypes.Object)
	return &tfsdk.ResourceIdentity{Schema: response.IdentitySchema, Raw: tftypes.NewValue(objectType, nil)}
}

func postgresExtensionsResourceNames(t *testing.T, state tfsdk.State) []string {
	t.Helper()
	var model postgresExtensionsResourceModel
	if diagnostics := state.Get(context.Background(), &model); diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	var names []string
	if diagnostics := model.Extensions.ElementsAs(context.Background(), &names, false); diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	sort.Strings(names)
	return names
}

func postgresExtensionsAssertIdentity(t *testing.T, identity *tfsdk.ResourceIdentity) {
	t.Helper()
	if identity == nil {
		t.Fatal("resource identity must be populated")
	}
	var model postgresExtensionsIdentityModel
	if diagnostics := identity.Get(context.Background(), &model); diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	if model.DBInstanceID.ValueString() != "pgm-test" || model.DBName.ValueString() != "appdb" {
		t.Fatalf("unexpected resource identity: %#v", model)
	}
}

func postgresExtensionsWriteInstance(w http.ResponseWriter, status string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"Items": map[string]interface{}{"DBInstanceAttribute": []map[string]interface{}{{
			"DBInstanceId": "pgm-test", "Engine": "PostgreSQL", "EngineVersion": "18.0",
			"CurrentKernelVersion": "rds_postgres_1800_20261030", "DBInstanceStatus": status,
		}}},
	})
}

func postgresExtensionsWriteInstalled(w http.ResponseWriter, installed map[string]string) {
	extensions := make([]map[string]string, 0, len(installed))
	for name, owner := range installed {
		extensions = append(extensions, map[string]string{"Name": name, "InstalledVersion": "1.3", "Owner": owner})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"InstalledExtensions": extensions, "UninstalledExtensions": []interface{}{}})
}

func TestUnitRdsPostgresExtensionsResourceCreateAndRead(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		requested []string
		wire      string
	}{
		{name: "single", requested: []string{"pgcrypto"}, wire: "pgcrypto"},
		{name: "multiple", requested: []string{"pg_trgm", "pgcrypto"}, wire: "pg_trgm,pgcrypto"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			installed := map[string]string{"plpgsql": "postgres"}
			var creates, parameterReads atomic.Int32
			r := postgresExtensionsResourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
				switch req.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					postgresExtensionsWriteInstance(w, "Running")
				case "DescribeParameters":
					parameterReads.Add(1)
					writeRdsError(t, w, http.StatusBadRequest, "UnexpectedPreloadRead")
				case "DescribePostgresExtensions":
					postgresExtensionsWriteInstalled(w, installed)
				case "CreatePostgresExtensions":
					creates.Add(1)
					if req.Form.Get("DBNames") != "appdb" || req.Form.Get("Extensions") != testCase.wire || req.Form.Get("AccountName") != "extensionadmin" || req.Form.Get("ClientToken") == "" {
						t.Errorf("invalid create request: %v", req.Form)
					}
					for _, name := range testCase.requested {
						installed[name] = "extensionadmin"
					}
					_, _ = w.Write([]byte(`{"RequestId":"create"}`))
				default:
					t.Errorf("unexpected API: %s", req.Form.Get("Action"))
				}
			})
			plan := postgresExtensionsResourceTestPlan(t, testCase.requested, tftypes.NewValue(postgresExtensionsResourceTestTimeoutsType, nil))
			response := resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}, Identity: postgresExtensionsTestIdentity(t)}
			r.Create(context.Background(), resource.CreateRequest{Plan: plan}, &response)
			if response.Diagnostics.HasError() || creates.Load() != 1 || parameterReads.Load() != 0 {
				t.Fatalf("create failed: creates=%d parameterReads=%d diagnostics=%v", creates.Load(), parameterReads.Load(), response.Diagnostics)
			}
			want := append([]string(nil), testCase.requested...)
			sort.Strings(want)
			if got := postgresExtensionsResourceNames(t, response.State); !reflect.DeepEqual(got, want) {
				t.Fatalf("created extensions=%v, want %v", got, want)
			}
			postgresExtensionsAssertIdentity(t, response.Identity)

			idempotent := resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}, Identity: postgresExtensionsTestIdentity(t)}
			r.Create(context.Background(), resource.CreateRequest{Plan: plan}, &idempotent)
			if idempotent.Diagnostics.HasError() || creates.Load() != 1 {
				t.Fatalf("installed extensions must be adopted without another write: creates=%d diagnostics=%v", creates.Load(), idempotent.Diagnostics)
			}
			readResponse := resource.ReadResponse{State: response.State, Identity: postgresExtensionsTestIdentity(t)}
			r.Read(context.Background(), resource.ReadRequest{State: response.State}, &readResponse)
			if readResponse.Diagnostics.HasError() {
				t.Fatal(readResponse.Diagnostics)
			}
			postgresExtensionsAssertIdentity(t, readResponse.Identity)
			if testCase.name == "multiple" {
				delete(installed, "pgcrypto")
				drift := resource.ReadResponse{State: readResponse.State, Identity: postgresExtensionsTestIdentity(t)}
				r.Read(context.Background(), resource.ReadRequest{State: readResponse.State}, &drift)
				if drift.Diagnostics.HasError() {
					t.Fatal(drift.Diagnostics)
				}
				if got := postgresExtensionsResourceNames(t, drift.State); !reflect.DeepEqual(got, []string{"pg_trgm"}) {
					t.Fatalf("read must retain only still-installed managed extensions: %v", got)
				}
				postgresExtensionsAssertIdentity(t, drift.Identity)
			}
		})
	}
}

func TestUnitRdsPostgresExtensionsResourceUpdateAndDrift(t *testing.T) {
	installed := map[string]string{"pgcrypto": "extensionadmin"}
	var creates, deletes atomic.Int32
	r := postgresExtensionsResourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
		switch req.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			postgresExtensionsWriteInstance(w, "Running")
		case "DescribePostgresExtensions":
			postgresExtensionsWriteInstalled(w, installed)
		case "CreatePostgresExtensions":
			creates.Add(1)
			if req.Form.Get("Extensions") != "pg_trgm" {
				t.Errorf("update must create only additions: %v", req.Form)
			}
			installed["pg_trgm"] = "extensionadmin"
			_, _ = w.Write([]byte(`{"RequestId":"create"}`))
		case "DeletePostgresExtensions":
			deletes.Add(1)
			if req.Form.Get("Extensions") != "pg_trgm" {
				t.Errorf("update must delete only removals: %v", req.Form)
			}
			delete(installed, "pg_trgm")
			_, _ = w.Write([]byte(`{"RequestId":"delete"}`))
		default:
			t.Errorf("unexpected API: %s", req.Form.Get("Action"))
		}
	})
	state := postgresExtensionsResourceTestState(t, []string{"pgcrypto"})
	plan := postgresExtensionsResourceTestPlan(t, []string{"pg_trgm", "pgcrypto"}, tftypes.NewValue(postgresExtensionsResourceTestTimeoutsType, nil))
	response := resource.UpdateResponse{State: state, Identity: postgresExtensionsTestIdentity(t)}
	r.Update(context.Background(), resource.UpdateRequest{State: state, Plan: plan}, &response)
	if response.Diagnostics.HasError() || creates.Load() != 1 || deletes.Load() != 0 {
		t.Fatalf("adding an extension failed: creates=%d deletes=%d diagnostics=%v", creates.Load(), deletes.Load(), response.Diagnostics)
	}
	if got := postgresExtensionsResourceNames(t, response.State); !reflect.DeepEqual(got, []string{"pg_trgm", "pgcrypto"}) {
		t.Fatalf("unexpected extensions after addition: %v", got)
	}

	removalPlan := postgresExtensionsResourceTestPlan(t, []string{"pgcrypto"}, tftypes.NewValue(postgresExtensionsResourceTestTimeoutsType, nil))
	removal := resource.UpdateResponse{State: response.State, Identity: postgresExtensionsTestIdentity(t)}
	r.Update(context.Background(), resource.UpdateRequest{State: response.State, Plan: removalPlan}, &removal)
	if removal.Diagnostics.HasError() || creates.Load() != 1 || deletes.Load() != 1 {
		t.Fatalf("removing an extension failed: creates=%d deletes=%d diagnostics=%v", creates.Load(), deletes.Load(), removal.Diagnostics)
	}

	delete(installed, "pgcrypto")
	drift := resource.ReadResponse{State: removal.State, Identity: postgresExtensionsTestIdentity(t)}
	r.Read(context.Background(), resource.ReadRequest{State: removal.State}, &drift)
	if drift.Diagnostics.HasError() || !drift.State.Raw.IsNull() {
		t.Fatalf("resource with no remaining managed extensions must leave state: raw=%v diagnostics=%v", drift.State.Raw, drift.Diagnostics)
	}
}

func TestUnitRdsPostgresExtensionsResourcePgAuditSkipsPrerequisitesWhenInstalled(t *testing.T) {
	for _, operation := range []string{"create", "update"} {
		t.Run(operation, func(t *testing.T) {
			installed := map[string]string{"plpgsql": "postgres", "pgcrypto": "extensionadmin", "pgaudit": "extensionadmin"}
			var creates, prerequisiteReads atomic.Int32
			r := postgresExtensionsResourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
				switch req.Form.Get("Action") {
				case "DescribePostgresExtensions":
					postgresExtensionsWriteInstalled(w, installed)
				case "DescribeDBInstanceAttribute", "DescribeParameters":
					prerequisiteReads.Add(1)
					writeRdsError(t, w, http.StatusBadRequest, "UnexpectedPrerequisiteRead")
				case "CreatePostgresExtensions":
					creates.Add(1)
					writeRdsError(t, w, http.StatusBadRequest, "UnexpectedCreate")
				default:
					t.Errorf("unexpected API: %s", req.Form.Get("Action"))
				}
			})
			plan := postgresExtensionsResourceTestPlan(t, []string{"pgcrypto", "pgaudit"}, tftypes.NewValue(postgresExtensionsResourceTestTimeoutsType, nil))
			switch operation {
			case "create":
				response := resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}, Identity: postgresExtensionsTestIdentity(t)}
				r.Create(context.Background(), resource.CreateRequest{Plan: plan}, &response)
				if response.Diagnostics.HasError() {
					t.Fatalf("installed pgAudit must be adopted without prerequisite checks: %v", response.Diagnostics)
				}
			case "update":
				state := postgresExtensionsResourceTestState(t, []string{"pgcrypto"})
				response := resource.UpdateResponse{State: state, Identity: postgresExtensionsTestIdentity(t)}
				r.Update(context.Background(), resource.UpdateRequest{State: state, Plan: plan}, &response)
				if response.Diagnostics.HasError() {
					t.Fatalf("an already-installed pgAudit addition must not trigger prerequisite checks: %v", response.Diagnostics)
				}
			}
			if prerequisiteReads.Load() != 0 || creates.Load() != 0 {
				t.Fatalf("installed pgAudit must not be checked or recreated: prerequisiteReads=%d creates=%d", prerequisiteReads.Load(), creates.Load())
			}
		})
	}
}

func TestUnitRdsPostgresExtensionsResourcePgAuditRejectsMissingPreload(t *testing.T) {
	var creates atomic.Int32
	r := postgresExtensionsResourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
		switch req.Form.Get("Action") {
		case "DescribePostgresExtensions":
			postgresExtensionsWriteInstalled(w, nil)
		case "DescribeDBInstanceAttribute":
			postgresExtensionsWriteInstance(w, "Running")
		case "DescribeParameters":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RunningParameters": map[string]interface{}{"DBInstanceParameter": []map[string]interface{}{{"ParameterName": "shared_preload_libraries", "ParameterValue": "pg_stat_statements"}}}})
		case "CreatePostgresExtensions":
			creates.Add(1)
		default:
			t.Errorf("unexpected API after failed prerequisite: %s", req.Form.Get("Action"))
		}
	})
	plan := postgresExtensionsResourceTestPlan(t, []string{"pgcrypto", "pgaudit"}, tftypes.NewValue(postgresExtensionsResourceTestTimeoutsType, nil))
	response := resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}}
	r.Create(context.Background(), resource.CreateRequest{Plan: plan}, &response)
	if !response.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(response.Diagnostics), "`shared_preload_libraries` must already include `pgaudit`") || creates.Load() != 0 {
		t.Fatalf("missing preload must block the whole batch before writing: creates=%d diagnostics=%v", creates.Load(), response.Diagnostics)
	}
}

func TestUnitRdsPostgresExtensionsResourceDeleteBatchWithoutPreload(t *testing.T) {
	installed := map[string]string{"plpgsql": "postgres", "pgcrypto": "extensionadmin", "pgaudit": "extensionadmin"}
	var deletes, prerequisiteReads atomic.Int32
	r := postgresExtensionsResourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
		switch req.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			postgresExtensionsWriteInstance(w, "Running")
		case "DescribeParameters":
			prerequisiteReads.Add(1)
			writeRdsError(t, w, http.StatusBadRequest, "UnexpectedPrerequisiteRead")
		case "DescribePostgresExtensions":
			postgresExtensionsWriteInstalled(w, installed)
		case "DeletePostgresExtensions":
			deletes.Add(1)
			if req.Form.Get("DBNames") != "appdb" || req.Form.Get("Extensions") != "pgaudit,pgcrypto" || req.Form.Has("AccountName") || req.Form.Get("ClientToken") == "" {
				t.Errorf("invalid batch delete request: %v", req.Form)
				writeRdsError(t, w, http.StatusBadRequest, "UnexpectedDeleteRequest")
				return
			}
			delete(installed, "pgcrypto")
			delete(installed, "pgaudit")
			_, _ = w.Write([]byte(`{"RequestId":"delete"}`))
		default:
			t.Errorf("unexpected API: %s", req.Form.Get("Action"))
		}
	})
	state := postgresExtensionsResourceTestState(t, []string{"pgcrypto", "pgaudit", "plpgsql"})
	response := resource.DeleteResponse{State: state}
	r.Delete(context.Background(), resource.DeleteRequest{State: state}, &response)
	if response.Diagnostics.HasError() || deletes.Load() != 1 || prerequisiteReads.Load() != 0 {
		t.Fatalf("batch delete failed: deletes=%d prerequisiteReads=%d diagnostics=%v", deletes.Load(), prerequisiteReads.Load(), response.Diagnostics)
	}
	idempotent := resource.DeleteResponse{State: state}
	r.Delete(context.Background(), resource.DeleteRequest{State: state}, &idempotent)
	if idempotent.Diagnostics.HasError() || deletes.Load() != 1 {
		t.Fatalf("delete must be idempotent: deletes=%d diagnostics=%v", deletes.Load(), idempotent.Diagnostics)
	}
}

func TestUnitRdsPostgresExtensionsResourceDeleteWaitAcceptsMissingDatabase(t *testing.T) {
	r := postgresExtensionsResourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
		switch req.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			postgresExtensionsWriteInstance(w, "Running")
		case "DescribePostgresExtensions":
			writeRdsError(t, w, http.StatusBadRequest, "InvalidDBName.NotFound")
		default:
			t.Errorf("unexpected API: %s", req.Form.Get("Action"))
		}
	}).(*postgresExtensionsResource)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := postgresExtensionsWait(ctx, r.Meta(), "pgm-test", "appdb", []string{"pgcrypto"}, false, time.Second); err != nil {
		t.Fatalf("a missing database must complete the delete wait immediately: %v", err)
	}
}

func TestUnitRdsPostgresExtensionsResourceWaitForInstanceRunning(t *testing.T) {
	var instanceReads, extensionReads atomic.Int32
	r := postgresExtensionsResourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
		switch req.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			status := "InstanceMaintaining"
			if instanceReads.Add(1) > 1 {
				status = "Running"
			}
			postgresExtensionsWriteInstance(w, status)
		case "DescribePostgresExtensions":
			extensionReads.Add(1)
			postgresExtensionsWriteInstalled(w, map[string]string{"pg_trgm": "extensionadmin"})
		default:
			t.Errorf("unexpected API: %s", req.Form.Get("Action"))
		}
	}).(*postgresExtensionsResource)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := postgresExtensionsWait(ctx, r.Meta(), "pgm-test", "appdb", []string{"pg_trgm"}, true, 5*time.Second); err != nil {
		t.Fatalf("wait must complete after the instance is Running and the extension is installed: %v", err)
	}
	if instanceReads.Load() != 2 || extensionReads.Load() != 1 {
		t.Fatalf("wait must hold the completed extension until the instance is Running: instanceReads=%d extensionReads=%d", instanceReads.Load(), extensionReads.Load())
	}
}

func TestUnitRdsPostgresExtensionsResourceParentErrors(t *testing.T) {
	for _, testCase := range []struct {
		code     string
		notFound bool
	}{
		{code: "InvalidDBInstance.NotFound", notFound: true},
		{code: "Forbidden.InstanceNotFound"},
		{code: "InvalidDB.NotFound", notFound: true},
		{code: "InstanceConnectTimeoutFault"},
		{code: "InternalError"},
		{code: "InvalidDBName.Format"},
	} {
		t.Run(testCase.code, func(t *testing.T) {
			r := postgresExtensionsResourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
				if req.Form.Get("Action") != "DescribePostgresExtensions" {
					t.Errorf("unexpected API: %s", req.Form.Get("Action"))
				}
				writeRdsError(t, w, http.StatusBadRequest, testCase.code)
			}).(*postgresExtensionsResource)
			state := postgresExtensionsResourceTestState(t, []string{"pgcrypto"})
			readResponse := resource.ReadResponse{State: state, Identity: postgresExtensionsTestIdentity(t)}
			r.Read(context.Background(), resource.ReadRequest{State: state}, &readResponse)
			deleteResponse := resource.DeleteResponse{State: state}
			r.Delete(context.Background(), resource.DeleteRequest{State: state}, &deleteResponse)
			if testCase.notFound {
				if readResponse.Diagnostics.HasError() || !readResponse.State.Raw.IsNull() {
					t.Fatalf("missing parent must remove the resource without an error: raw=%v diagnostics=%v", readResponse.State.Raw, readResponse.Diagnostics)
				}
				if deleteResponse.Diagnostics.HasError() {
					t.Fatalf("missing parent must make delete idempotent: %v", deleteResponse.Diagnostics)
				}
				return
			}
			if !readResponse.Diagnostics.HasError() || !deleteResponse.Diagnostics.HasError() {
				t.Fatalf("non-not-found errors must remain visible: read=%v delete=%v", readResponse.Diagnostics, deleteResponse.Diagnostics)
			}
		})
	}
}

func TestUnitRdsPostgresExtensionsResourceSchemaAndTimeouts(t *testing.T) {
	var schemaResponse resource.SchemaResponse
	NewPostgresExtensionsResource().Schema(context.Background(), resource.SchemaRequest{}, &schemaResponse)
	for _, name := range []string{"id", "extension_name", "extension_version", "extension_owner"} {
		if _, ok := schemaResponse.Schema.Attributes[name]; ok {
			t.Fatalf("plural resource must not expose %s", name)
		}
	}
	if _, ok := schemaResponse.Schema.Blocks["timeouts"]; !ok {
		t.Fatal("resource schema must expose timeouts")
	}
	plan := postgresExtensionsResourceTestPlan(t, []string{"pgcrypto"}, postgresExtensionsResourceTestTimeouts("20m", "3m", "21m", "11m"))
	var model postgresExtensionsResourceModel
	if diagnostics := plan.Get(context.Background(), &model); diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	checks := []struct {
		got  time.Duration
		want time.Duration
	}{}
	created, _ := model.Timeouts.Create(context.Background(), time.Minute)
	read, _ := model.Timeouts.Read(context.Background(), time.Minute)
	updated, _ := model.Timeouts.Update(context.Background(), time.Minute)
	deleted, _ := model.Timeouts.Delete(context.Background(), time.Minute)
	checks = append(checks,
		struct{ got, want time.Duration }{created, 20 * time.Minute},
		struct{ got, want time.Duration }{read, 3 * time.Minute},
		struct{ got, want time.Duration }{updated, 21 * time.Minute},
		struct{ got, want time.Duration }{deleted, 11 * time.Minute},
	)
	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("timeout=%s, want %s", check.got, check.want)
		}
	}
}

func TestUnitRdsPostgresExtensionsResourceIdentityAndImport(t *testing.T) {
	r := NewPostgresExtensionsResource().(resource.ResourceWithImportState)
	var identityResponse resource.IdentitySchemaResponse
	r.(resource.ResourceWithIdentity).IdentitySchema(context.Background(), resource.IdentitySchemaRequest{}, &identityResponse)
	if identityResponse.Diagnostics.HasError() || len(identityResponse.IdentitySchema.Attributes) != 2 {
		t.Fatalf("unexpected identity schema: %#v", identityResponse)
	}
	for _, name := range []string{"db_instance_id", "db_name"} {
		attribute, ok := identityResponse.IdentitySchema.Attributes[name]
		if !ok || !attribute.IsRequiredForImport() {
			t.Fatalf("identity attribute %s must be required for import", name)
		}
	}
	for _, id := range []string{"", "pgm-test", "pgm-test:appdb", "pgm-test:appdb:", "pgm-test:appdb:pgcrypto,", ":appdb:pgcrypto", "pgm-test:appdb:pgcrypto:extra"} {
		response := resource.ImportStateResponse{State: postgresExtensionsResourceTestEmptyState(t)}
		r.ImportState(context.Background(), resource.ImportStateRequest{ID: id}, &response)
		if !response.Diagnostics.HasError() {
			t.Fatalf("invalid import ID %q must be rejected", id)
		}
	}
	t.Run("ID", func(t *testing.T) {
		response := resource.ImportStateResponse{State: postgresExtensionsResourceTestEmptyState(t), Identity: postgresExtensionsTestIdentity(t)}
		r.ImportState(context.Background(), resource.ImportStateRequest{ID: "pgm-test:appdb:pg_trgm,pgcrypto", Identity: response.Identity}, &response)
		if response.Diagnostics.HasError() {
			t.Fatal(response.Diagnostics)
		}
		if got := postgresExtensionsResourceNames(t, response.State); !reflect.DeepEqual(got, []string{"pg_trgm", "pgcrypto"}) {
			t.Fatalf("unexpected imported extensions: %v", got)
		}
		postgresExtensionsAssertIdentity(t, response.Identity)
	})
	t.Run("identity", func(t *testing.T) {
		r := postgresExtensionsResourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
			if req.Form.Get("Action") != "DescribePostgresExtensions" || req.Form.Get("DBInstanceId") != "pgm-test" || req.Form.Get("DBName") != "appdb" {
				t.Errorf("unexpected identity import request: %v", req.Form)
			}
			postgresExtensionsWriteInstalled(w, map[string]string{"plpgsql": "postgres", "pg_trgm": "extensionadmin", "pgcrypto": "extensionadmin"})
		}).(resource.ResourceWithImportState)
		identity := postgresExtensionsTestIdentity(t)
		if diagnostics := identity.Set(context.Background(), postgresExtensionsIdentityModel{
			DBInstanceID: types.StringValue("pgm-test"), DBName: types.StringValue("appdb"),
		}); diagnostics.HasError() {
			t.Fatal(diagnostics)
		}
		response := resource.ImportStateResponse{State: postgresExtensionsResourceTestEmptyState(t), Identity: identity}
		r.ImportState(context.Background(), resource.ImportStateRequest{Identity: identity}, &response)
		if response.Diagnostics.HasError() {
			t.Fatal(response.Diagnostics)
		}
		if got := postgresExtensionsResourceNames(t, response.State); !reflect.DeepEqual(got, []string{"pg_trgm", "pgcrypto"}) {
			t.Fatalf("identity import must exclude the system extension plpgsql: %v", got)
		}
		postgresExtensionsAssertIdentity(t, response.Identity)
	})
}
