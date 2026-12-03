package rds

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var pgAuditTestTimeoutsType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
	"invoke": tftypes.String,
}}

func pgAuditTestTimeouts(invoke interface{}) tftypes.Value {
	return tftypes.NewValue(pgAuditTestTimeoutsType, map[string]tftypes.Value{
		"invoke": tftypes.NewValue(tftypes.String, invoke),
	})
}

func pgAuditTestConfig(t *testing.T, overrides map[string]tftypes.Value) tfsdk.Config {
	t.Helper()
	var schema action.SchemaResponse
	NewPgAuditAction().Schema(context.Background(), action.SchemaRequest{}, &schema)
	objectType := schema.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	values := map[string]tftypes.Value{
		"db_instance_id": tftypes.NewValue(tftypes.String, "pgm-test"),
		"db_name":        tftypes.NewValue(tftypes.String, "appdb"),
		"enabled":        tftypes.NewValue(tftypes.Bool, true),
		"account_name":   tftypes.NewValue(tftypes.String, "auditadmin"),
	}
	if _, ok := objectType.AttributeTypes["timeouts"]; ok {
		values["timeouts"] = tftypes.NewValue(pgAuditTestTimeoutsType, nil)
	}
	for key, value := range overrides {
		values[key] = value
	}
	return tfsdk.Config{Schema: schema.Schema, Raw: tftypes.NewValue(objectType, values)}
}

func TestUnitRdsPgAuditActionValidateConfig(t *testing.T) {
	for _, tc := range []struct {
		name      string
		overrides map[string]tftypes.Value
		wantError bool
	}{
		{name: "enable"},
		{name: "disable without account", overrides: map[string]tftypes.Value{"enabled": tftypes.NewValue(tftypes.Bool, false), "account_name": tftypes.NewValue(tftypes.String, nil)}},
		{name: "missing account", overrides: map[string]tftypes.Value{"account_name": tftypes.NewValue(tftypes.String, nil)}, wantError: true},
		{name: "blank account", overrides: map[string]tftypes.Value{"account_name": tftypes.NewValue(tftypes.String, " ")}, wantError: true},
		{name: "multiple databases", overrides: map[string]tftypes.Value{"db_name": tftypes.NewValue(tftypes.String, "appdb,otherdb")}, wantError: true},
		{name: "empty database", overrides: map[string]tftypes.Value{"db_name": tftypes.NewValue(tftypes.String, "")}, wantError: true},
		{name: "empty instance", overrides: map[string]tftypes.Value{"db_instance_id": tftypes.NewValue(tftypes.String, "")}, wantError: true},
		{name: "unknown account", overrides: map[string]tftypes.Value{"account_name": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)}},
		{name: "unknown direction", overrides: map[string]tftypes.Value{"enabled": tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue), "account_name": tftypes.NewValue(tftypes.String, nil)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var response action.ValidateConfigResponse
			NewPgAuditAction().(action.ActionWithValidateConfig).ValidateConfig(context.Background(), action.ValidateConfigRequest{Config: pgAuditTestConfig(t, tc.overrides)}, &response)
			if response.Diagnostics.HasError() != tc.wantError {
				t.Fatalf("unexpected validation diagnostics: %v", response.Diagnostics)
			}
		})
	}
}

func TestUnitRdsPgAuditActionTimeouts(t *testing.T) {
	var schemaResponse action.SchemaResponse
	NewPgAuditAction().Schema(context.Background(), action.SchemaRequest{}, &schemaResponse)
	if _, ok := schemaResponse.Schema.Blocks["timeouts"]; !ok {
		t.Fatal("action schema must expose a timeouts block")
	}
	for _, tc := range []struct {
		name      string
		enabled   bool
		timeouts  tftypes.Value
		want      time.Duration
		wantError bool
	}{
		{name: "null enable", enabled: true, timeouts: tftypes.NewValue(pgAuditTestTimeoutsType, nil), want: 20 * time.Minute},
		{name: "null disable", enabled: false, timeouts: tftypes.NewValue(pgAuditTestTimeoutsType, nil), want: 10 * time.Minute},
		{name: "null invoke", enabled: true, timeouts: pgAuditTestTimeouts(nil), want: 20 * time.Minute},
		{name: "unknown invoke", enabled: true, timeouts: pgAuditTestTimeouts(tftypes.UnknownValue), want: 20 * time.Minute},
		{name: "unknown object", enabled: true, timeouts: tftypes.NewValue(pgAuditTestTimeoutsType, tftypes.UnknownValue), want: 20 * time.Minute},
		{name: "explicit enable", enabled: true, timeouts: pgAuditTestTimeouts("45m"), want: 45 * time.Minute},
		{name: "explicit disable", enabled: false, timeouts: pgAuditTestTimeouts("30m"), want: 30 * time.Minute},
		{name: "invalid", enabled: true, timeouts: pgAuditTestTimeouts("eventually"), wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overrides := map[string]tftypes.Value{
				"enabled":  tftypes.NewValue(tftypes.Bool, tc.enabled),
				"timeouts": tc.timeouts,
			}
			if !tc.enabled {
				overrides["account_name"] = tftypes.NewValue(tftypes.String, nil)
			}
			config := pgAuditTestConfig(t, overrides)
			var model pgAuditConfigModel
			if diagnostics := config.Get(context.Background(), &model); diagnostics.HasError() {
				t.Fatalf("decoding config: %v", diagnostics)
			}
			timeout, diagnostics := model.invokeTimeout(context.Background())
			if diagnostics.HasError() != tc.wantError {
				t.Fatalf("unexpected timeout diagnostics: %v", diagnostics)
			}
			if !tc.wantError && timeout != tc.want {
				t.Fatalf("timeout = %s, want %s", timeout, tc.want)
			}
		})
	}
}

func TestUnitRdsPgAuditActionInvokeHonorsTimeout(t *testing.T) {
	a := pgAuditTestAction(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			pgAuditWriteInstance(w, "PostgreSQL", "Running")
		case "DescribeParameters":
			pgAuditWriteParameters(w, true)
		case "DescribePostgresExtensions":
			pgAuditWriteExtensions(w, true)
		default:
			t.Errorf("unexpected API: %s", r.Form.Get("Action"))
		}
	})
	var response action.InvokeResponse
	a.Invoke(context.Background(), action.InvokeRequest{Config: pgAuditTestConfig(t, map[string]tftypes.Value{
		"timeouts": pgAuditTestTimeouts("1ns"),
	})}, &response)
	if !response.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(response.Diagnostics), "context deadline exceeded") {
		t.Fatalf("configured timeout must bound Invoke: %v", response.Diagnostics)
	}
}

func TestUnitRdsPgAuditActionInvokeHonorsCallerDeadline(t *testing.T) {
	a := pgAuditTestAction(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			pgAuditWriteInstance(w, "PostgreSQL", "Running")
		case "DescribeParameters":
			pgAuditWriteParameters(w, true)
		case "DescribePostgresExtensions":
			pgAuditWriteExtensions(w, true)
		default:
			t.Errorf("unexpected API: %s", r.Form.Get("Action"))
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	var response action.InvokeResponse
	a.Invoke(ctx, action.InvokeRequest{Config: pgAuditTestConfig(t, nil)}, &response)
	if !response.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(response.Diagnostics), "context deadline exceeded") {
		t.Fatalf("caller deadline must take precedence over the default timeout: %v", response.Diagnostics)
	}
}

func pgAuditTestAction(t *testing.T, handler http.HandlerFunc) action.Action {
	t.Helper()
	a := NewPgAuditAction()
	var response action.ConfigureResponse
	a.(action.ActionWithConfigure).Configure(context.Background(), action.ConfigureRequest{ProviderData: rdsAccountTestClient(t, handler)}, &response)
	if response.Diagnostics.HasError() {
		t.Fatal(response.Diagnostics)
	}
	return a
}

func pgAuditWriteInstance(w http.ResponseWriter, engine, status string) {
	pgAuditWriteInstanceVersion(w, engine, "18.0", "rds_postgres_1800_20261030", status)
}

func pgAuditWriteInstanceVersion(w http.ResponseWriter, engine, engineVersion, kernelVersion, status string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"Items": map[string]interface{}{"DBInstanceAttribute": []map[string]interface{}{{
			"DBInstanceId": "pgm-test", "Engine": engine, "EngineVersion": engineVersion,
			"CurrentKernelVersion": kernelVersion, "DBInstanceStatus": status,
		}}},
	})
}

func pgAuditWriteParameters(w http.ResponseWriter, preloaded bool) {
	value := "'pg_stat_statements,auth_delay,auto_explain'"
	if preloaded {
		value = "'pg_stat_statements,auth_delay,auto_explain,pgaudit'"
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"RunningParameters": map[string]interface{}{"DBInstanceParameter": []map[string]string{{
			"ParameterName": "shared_preload_libraries", "ParameterValue": value,
		}}},
	})
}

func pgAuditWriteExtensions(w http.ResponseWriter, installed bool) {
	extensions := []map[string]string{{"Name": "plpgsql"}}
	if installed {
		extensions = append(extensions, map[string]string{"Name": "pgaudit", "InstalledVersion": "18.0"})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"InstalledExtensions":   extensions,
		"UninstalledExtensions": []interface{}{},
	})
}

func TestUnitRdsPgAuditActionInvokeLifecycle(t *testing.T) {
	var installed atomic.Bool
	var creates, deletes atomic.Int32
	var tokens, progressMessages []string
	a := pgAuditTestAction(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("DBInstanceId") != "pgm-test" {
			t.Errorf("unexpected instance: %s", r.Form.Get("DBInstanceId"))
		}
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			pgAuditWriteInstance(w, "PostgreSQL", "Running")
		case "DescribeParameters":
			pgAuditWriteParameters(w, true)
		case "DescribePostgresExtensions":
			if r.Form.Get("DBName") != "appdb" {
				t.Errorf("unexpected database: %s", r.Form.Get("DBName"))
			}
			pgAuditWriteExtensions(w, installed.Load())
		case "CreatePostgresExtensions", "DeletePostgresExtensions":
			if r.Form.Get("DBNames") != "appdb" || r.Form.Get("Extensions") != "pgaudit" {
				t.Errorf("unexpected extension request: %v", r.Form)
			}
			token := r.Form.Get("ClientToken")
			if token == "" || len(token) > 64 {
				t.Errorf("invalid client token: %q", token)
			}
			tokens = append(tokens, token)
			if r.Form.Get("Action") == "CreatePostgresExtensions" {
				if r.Form.Get("AccountName") != "auditadmin" {
					t.Errorf("missing account: %v", r.Form)
				}
				creates.Add(1)
				installed.Store(true)
			} else {
				if r.Form.Has("AccountName") {
					t.Error("disable must not send AccountName")
				}
				deletes.Add(1)
				installed.Store(false)
			}
			_, _ = w.Write([]byte(`{"RequestId":"test-request"}`))
		default:
			t.Errorf("unexpected API (must not change parameters): %s", r.Form.Get("Action"))
			writeRdsError(t, w, http.StatusBadRequest, "UnexpectedAction")
		}
	})
	for _, enabled := range []bool{true, true, false, false, true} {
		overrides := map[string]tftypes.Value{"enabled": tftypes.NewValue(tftypes.Bool, enabled)}
		if !enabled {
			overrides["account_name"] = tftypes.NewValue(tftypes.String, nil)
		}
		response := action.InvokeResponse{SendProgress: func(event action.InvokeProgressEvent) {
			progressMessages = append(progressMessages, event.Message)
		}}
		a.Invoke(context.Background(), action.InvokeRequest{Config: pgAuditTestConfig(t, overrides)}, &response)
		if response.Diagnostics.HasError() || installed.Load() != enabled {
			t.Fatalf("enabled=%t: %v", enabled, response.Diagnostics)
		}
	}
	if creates.Load() != 2 || deletes.Load() != 1 {
		t.Fatalf("idempotency failed: creates=%d deletes=%d", creates.Load(), deletes.Load())
	}
	if len(tokens) != 3 || tokens[0] == tokens[1] || tokens[0] == tokens[2] || tokens[1] == tokens[2] {
		t.Fatalf("different operations must use different tokens: %v", tokens)
	}
	wantProgress := []string{
		"Enabling pgAudit extension in database appdb",
		"pgAudit extension is enabled in database appdb",
		"pgAudit extension is enabled in database appdb",
		"Disabling pgAudit extension in database appdb",
		"pgAudit extension is disabled in database appdb",
		"pgAudit extension is disabled in database appdb",
		"Enabling pgAudit extension in database appdb",
		"pgAudit extension is enabled in database appdb",
	}
	if strings.Join(progressMessages, "\n") != strings.Join(wantProgress, "\n") {
		t.Fatalf("unexpected progress messages:\n%s", strings.Join(progressMessages, "\n"))
	}
}

func TestUnitRdsPgAuditActionInvokeErrors(t *testing.T) {
	for _, tc := range []struct {
		name, stage, body, message string
		status                     int
	}{
		{"permission", "DescribePostgresExtensions", `{"Code":"Forbidden.RAM","Message":"permission denied"}`, "Forbidden.RAM", 403},
		{"preload permission", "DescribeParameters", `{"Code":"Forbidden.RAM","Message":"permission denied"}`, "Forbidden.RAM", 403},
		{"missing running parameters", "DescribeParameters", `{}`, "`RunningParameters`", 200},
		{"missing database", "DescribePostgresExtensions", `{"Code":"InvalidDBName.NotFound","Message":"database absent"}`, "InvalidDBName.NotFound", 400},
		{"missing list", "DescribePostgresExtensions", `{}`, "`InstalledExtensions`", 200},
		{"malformed list", "DescribePostgresExtensions", `{"InstalledExtensions":"invalid"}`, "`InstalledExtensions`", 200},
		{"malformed entry", "DescribePostgresExtensions", `{"InstalledExtensions":[{}]}`, "`Name`", 200},
		{"missing instance", "DescribeDBInstanceAttribute", `{"Items":{"DBInstanceAttribute":[]}}`, "`DBInstanceAttribute`", 200},
		{"create rejected", "CreatePostgresExtensions", `{"Code":"SqlExecuteFailedOrTimeout","Message":"SQL rejected"}`, "SqlExecuteFailedOrTimeout", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var creates atomic.Int32
			a := pgAuditTestAction(t, func(w http.ResponseWriter, r *http.Request) {
				api := r.Form.Get("Action")
				if api == "CreatePostgresExtensions" {
					creates.Add(1)
				}
				if api == tc.stage {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(tc.status)
					_, _ = w.Write([]byte(tc.body))
					return
				}
				switch api {
				case "DescribeDBInstanceAttribute":
					pgAuditWriteInstance(w, "PostgreSQL", "Running")
				case "DescribeParameters":
					pgAuditWriteParameters(w, true)
				case "DescribePostgresExtensions":
					pgAuditWriteExtensions(w, false)
				default:
					t.Errorf("unexpected API: %s", api)
				}
			})
			var response action.InvokeResponse
			a.Invoke(context.Background(), action.InvokeRequest{Config: pgAuditTestConfig(t, nil)}, &response)
			diagnostics := fmt.Sprint(response.Diagnostics)
			if !response.Diagnostics.HasError() || !strings.Contains(diagnostics, tc.message) ||
				!strings.Contains(diagnostics, "Instance `pgm-test`, database `appdb`, enabled=`true`") {
				t.Fatalf("expected %s with readable invocation context, got %v", tc.message, response.Diagnostics)
			}
			if tc.stage != "CreatePostgresExtensions" && creates.Load() != 0 {
				t.Fatal("must not write after a failed preflight")
			}
		})
	}
}

func TestUnitRdsPgAuditActionInvokeWaitsForCompletion(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		t.Run(fmt.Sprint(enabled), func(t *testing.T) {
			var writes atomic.Int32
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			a := pgAuditTestAction(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					pgAuditWriteInstance(w, "PostgreSQL", "Running")
				case "DescribeParameters":
					pgAuditWriteParameters(w, true)
				case "DescribePostgresExtensions":
					pgAuditWriteExtensions(w, !enabled)
					if writes.Load() > 0 {
						cancel()
					}
				case "CreatePostgresExtensions", "DeletePostgresExtensions":
					writes.Add(1)
					_, _ = w.Write([]byte(`{}`))
				default:
					t.Errorf("unexpected API: %s", r.Form.Get("Action"))
				}
			})
			var response action.InvokeResponse
			a.Invoke(ctx, action.InvokeRequest{Config: pgAuditTestConfig(t, map[string]tftypes.Value{"enabled": tftypes.NewValue(tftypes.Bool, enabled)})}, &response)
			if !response.Diagnostics.HasError() || writes.Load() != 1 {
				t.Fatalf("accepted request must not count as completion: writes=%d diagnostics=%v", writes.Load(), response.Diagnostics)
			}
		})
	}
}

func TestUnitRdsPgAuditActionInvokeRejectsNonRunningInstance(t *testing.T) {
	var writes atomic.Int32
	a := pgAuditTestAction(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") != "DescribeDBInstanceAttribute" {
			writes.Add(1)
			t.Errorf("must not operate during maintenance: %s", r.Form.Get("Action"))
		}
		pgAuditWriteInstance(w, "PostgreSQL", "InstanceMaintaining")
	})
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	var response action.InvokeResponse
	a.Invoke(ctx, action.InvokeRequest{Config: pgAuditTestConfig(t, nil)}, &response)
	if !response.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(response.Diagnostics), "instance status is `InstanceMaintaining`") || writes.Load() != 0 {
		t.Fatalf("expected an immediate non-Running prerequisite error: %v", response.Diagnostics)
	}
}

func TestUnitRdsPgAuditActionInvokeRejectsUnmetPrerequisites(t *testing.T) {
	for _, tc := range []struct {
		name, engineVersion, kernelVersion, want string
		preloaded                                bool
	}{
		{name: "engine major", engineVersion: "9.6", kernelVersion: "rds_postgres_9600_20210531", want: "PostgreSQL `10` or later"},
		{name: "minor version", engineVersion: "10.0", kernelVersion: "rds_postgres_1000_20210530", want: "`20210531` or later"},
		{name: "PostgreSQL 17 minor version", engineVersion: "17.0", kernelVersion: "rds_postgres_1700_20241029", want: "`20241030` or later"},
		{name: "preload missing", engineVersion: "18.0", kernelVersion: "rds_postgres_1800_20261030", want: "`shared_preload_libraries` must already include `pgaudit`"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := pgAuditTestAction(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					pgAuditWriteInstanceVersion(w, "PostgreSQL", tc.engineVersion, tc.kernelVersion, "Running")
				case "DescribeParameters":
					pgAuditWriteParameters(w, tc.preloaded)
				default:
					t.Errorf("unexpected API after failed prerequisite: %s", r.Form.Get("Action"))
				}
			})
			var response action.InvokeResponse
			a.Invoke(context.Background(), action.InvokeRequest{Config: pgAuditTestConfig(t, nil)}, &response)
			if !response.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(response.Diagnostics), tc.want) {
				t.Fatalf("expected prerequisite error containing %q, got %v", tc.want, response.Diagnostics)
			}
		})
	}
}

func TestUnitRdsPgAuditActionInvokeRejectsWrongEngine(t *testing.T) {
	a := pgAuditTestAction(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") != "DescribeDBInstanceAttribute" {
			t.Errorf("must reject engine before other APIs: %s", r.Form.Get("Action"))
		}
		pgAuditWriteInstance(w, "MySQL", "Running")
	})
	var response action.InvokeResponse
	a.Invoke(context.Background(), action.InvokeRequest{Config: pgAuditTestConfig(t, nil)}, &response)
	if !response.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(response.Diagnostics), "got Engine `MySQL`") {
		t.Fatalf("expected engine error: %v", response.Diagnostics)
	}
}

func TestUnitRdsPgAuditActionInvokeDisableRejectsMissingEngineExtension(t *testing.T) {
	var installed atomic.Bool
	installed.Store(true)
	var deletes, parameterReads atomic.Int32
	a := pgAuditTestAction(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			pgAuditWriteInstance(w, "PostgreSQL", "Running")
		case "DescribeParameters":
			parameterReads.Add(1)
			pgAuditWriteParameters(w, false)
		case "DescribePostgresExtensions":
			pgAuditWriteExtensions(w, installed.Load())
		case "DeletePostgresExtensions":
			deletes.Add(1)
			installed.Store(false)
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected API: %s", r.Form.Get("Action"))
		}
	})
	var response action.InvokeResponse
	a.Invoke(context.Background(), action.InvokeRequest{Config: pgAuditTestConfig(t, map[string]tftypes.Value{
		"enabled":      tftypes.NewValue(tftypes.Bool, false),
		"account_name": tftypes.NewValue(tftypes.String, nil),
	})}, &response)
	if !response.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(response.Diagnostics), "`shared_preload_libraries`") || deletes.Load() != 0 || parameterReads.Load() != 1 {
		t.Fatalf("disable must reject an engine without pgaudit before writing: deletes=%d parameterReads=%d diagnostics=%v", deletes.Load(), parameterReads.Load(), response.Diagnostics)
	}
}

func TestUnitRdsPgAuditActionInvokeWithoutMeta(t *testing.T) {
	var response action.InvokeResponse
	NewPgAuditAction().Invoke(context.Background(), action.InvokeRequest{Config: pgAuditTestConfig(t, nil)}, &response)
	if !response.Diagnostics.HasError() {
		t.Fatal("unconfigured action must fail without panicking")
	}
}
