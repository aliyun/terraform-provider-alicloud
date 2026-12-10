package rds

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func postgresExtensionsDataSourceTestConfig(t *testing.T) (datasource.DataSource, tfsdk.Config) {
	t.Helper()
	d := NewPostgresExtensionsDataSource()
	var schemaResponse datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResponse)
	objectType := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	config := tfsdk.Config{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"db_instance_id":         tftypes.NewValue(tftypes.String, "pgm-test"),
		"db_name":                tftypes.NewValue(tftypes.String, "appdb"),
		"names":                  tftypes.NewValue(objectType.AttributeTypes["names"], tftypes.UnknownValue),
		"installed_extensions":   tftypes.NewValue(objectType.AttributeTypes["installed_extensions"], tftypes.UnknownValue),
		"uninstalled_extensions": tftypes.NewValue(objectType.AttributeTypes["uninstalled_extensions"], tftypes.UnknownValue),
	})}
	return d, config
}

func postgresExtensionsDataSourceForTest(t *testing.T, handler http.HandlerFunc) (datasource.DataSource, tfsdk.Config) {
	t.Helper()
	d, config := postgresExtensionsDataSourceTestConfig(t)
	var response datasource.ConfigureResponse
	d.(datasource.DataSourceWithConfigure).Configure(context.Background(), datasource.ConfigureRequest{ProviderData: rdsAccountTestClient(t, handler)}, &response)
	if response.Diagnostics.HasError() {
		t.Fatal(response.Diagnostics)
	}
	return d, config
}

func TestUnitRdsPostgresExtensionsDataSourceSchema(t *testing.T) {
	d := NewPostgresExtensionsDataSource()
	var response datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &response)
	if response.Diagnostics.HasError() {
		t.Fatal(response.Diagnostics)
	}
	got := make([]string, 0, len(response.Schema.Attributes))
	for name := range response.Schema.Attributes {
		got = append(got, name)
	}
	sort.Strings(got)
	want := []string{"db_instance_id", "db_name", "id", "installed_extensions", "names", "uninstalled_extensions"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("list data source must not expose extension_name or other filters: got %v, want %v", got, want)
	}
	for _, name := range []string{"db_instance_id", "db_name"} {
		if !response.Schema.Attributes[name].IsRequired() {
			t.Fatalf("%s must be required", name)
		}
	}
	for _, name := range []string{"id", "names", "installed_extensions", "uninstalled_extensions"} {
		if !response.Schema.Attributes[name].IsComputed() {
			t.Fatalf("%s must be computed", name)
		}
	}
}

func TestUnitRdsPostgresExtensionsDataSourceRead(t *testing.T) {
	d, config := postgresExtensionsDataSourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
		if req.Form.Get("Action") != "DescribePostgresExtensions" || req.Form.Get("DBInstanceId") != "pgm-test" || req.Form.Get("DBName") != "appdb" {
			t.Errorf("unexpected list request: %v", req.Form)
		}
		for _, name := range []string{"ExtensionName", "Extensions", "Name", "NameRegex"} {
			if req.Form.Has(name) {
				t.Errorf("list request must not contain filter %s: %v", name, req.Form)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"InstalledExtensions": []map[string]interface{}{{
				"Category": "encrypt_secure", "Comment": "cryptographic functions", "DefaultVersion": "1.3",
				"InstalledVersion": "1.3", "Name": "pgcrypto", "Owner": "extensionadmin", "Priority": "0",
				"Requires": "{dblink,plpgsql}", "Uid": "123456",
			}},
			"UninstalledExtensions": []map[string]interface{}{{
				"Category": "timing_engine", "Comment": "job scheduler", "DefaultVersion": "1.6",
				"Name": "pg_cron", "Priority": "1",
			}},
		})
	})
	response := datasource.ReadResponse{State: tfsdk.State{Schema: config.Schema}}
	d.Read(context.Background(), datasource.ReadRequest{Config: config}, &response)
	if response.Diagnostics.HasError() {
		t.Fatal(response.Diagnostics)
	}
	var model postgresExtensionsDataSourceModel
	if diagnostics := response.State.Get(context.Background(), &model); diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	if model.Id.ValueString() != "pgm-test:appdb" {
		t.Fatalf("unexpected data source ID: %s", model.Id.ValueString())
	}
	var names []string
	if diagnostics := model.Names.ElementsAs(context.Background(), &names, false); diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	if !reflect.DeepEqual(names, []string{"pgcrypto", "pg_cron"}) {
		t.Fatalf("unexpected extension names: %v", names)
	}
	var installedObjects, uninstalledObjects []postgresExtensionsObjectModel
	if diagnostics := model.InstalledExtensions.ElementsAs(context.Background(), &installedObjects, false); diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	if diagnostics := model.UninstalledExtensions.ElementsAs(context.Background(), &uninstalledObjects, false); diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	if len(installedObjects) != 1 || len(uninstalledObjects) != 1 {
		t.Fatalf("unexpected extension lists: %#v", model)
	}
	installed := installedObjects[0]
	if installed.Name.ValueString() != "pgcrypto" || installed.Category.ValueString() != "encrypt_secure" || installed.Comment.ValueString() != "cryptographic functions" || installed.DefaultVersion.ValueString() != "1.3" || installed.InstalledVersion.ValueString() != "1.3" || installed.Owner.ValueString() != "extensionadmin" || installed.Priority.ValueString() != "0" || installed.Requires.ValueString() != "{dblink,plpgsql}" || installed.Uid.ValueString() != "123456" {
		t.Fatalf("installed extension fields were not preserved: %#v", installed)
	}
	uninstalled := uninstalledObjects[0]
	if uninstalled.Name.ValueString() != "pg_cron" || uninstalled.DefaultVersion.ValueString() != "1.6" || uninstalled.Priority.ValueString() != "1" || !uninstalled.InstalledVersion.IsNull() || !uninstalled.Owner.IsNull() || !uninstalled.Requires.IsNull() || !uninstalled.Uid.IsNull() {
		t.Fatalf("uninstalled extension fields were not preserved: %#v", uninstalled)
	}
}

func TestUnitRdsPostgresExtensionsDataSourceEmptyLists(t *testing.T) {
	d, config := postgresExtensionsDataSourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
		_, _ = w.Write([]byte(`{"InstalledExtensions":[],"UninstalledExtensions":[]}`))
	})
	response := datasource.ReadResponse{State: tfsdk.State{Schema: config.Schema}}
	d.Read(context.Background(), datasource.ReadRequest{Config: config}, &response)
	if response.Diagnostics.HasError() {
		t.Fatal(response.Diagnostics)
	}
	var model postgresExtensionsDataSourceModel
	if diagnostics := response.State.Get(context.Background(), &model); diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	if model.Names.IsNull() || len(model.Names.Elements()) != 0 || model.InstalledExtensions.IsNull() || len(model.InstalledExtensions.Elements()) != 0 || model.UninstalledExtensions.IsNull() || len(model.UninstalledExtensions.Elements()) != 0 {
		t.Fatalf("empty API lists must remain known empty lists: %#v", model)
	}
}

func TestUnitRdsPostgresExtensionsDataSourceErrors(t *testing.T) {
	t.Run("API", func(t *testing.T) {
		d, config := postgresExtensionsDataSourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
			writeRdsError(t, w, http.StatusForbidden, "Forbidden.RAM")
		})
		response := datasource.ReadResponse{State: tfsdk.State{Schema: config.Schema}}
		d.Read(context.Background(), datasource.ReadRequest{Config: config}, &response)
		if !response.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(response.Diagnostics), "Forbidden.RAM") {
			t.Fatalf("API errors must be returned: %v", response.Diagnostics)
		}
	})
	t.Run("missing list", func(t *testing.T) {
		d, config := postgresExtensionsDataSourceForTest(t, func(w http.ResponseWriter, req *http.Request) {
			_, _ = w.Write([]byte(`{"InstalledExtensions":[]}`))
		})
		response := datasource.ReadResponse{State: tfsdk.State{Schema: config.Schema}}
		d.Read(context.Background(), datasource.ReadRequest{Config: config}, &response)
		if !response.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(response.Diagnostics), "UninstalledExtensions") {
			t.Fatalf("a missing response list must be returned as an error: %v", response.Diagnostics)
		}
	})
	t.Run("provider meta", func(t *testing.T) {
		d, config := postgresExtensionsDataSourceTestConfig(t)
		response := datasource.ReadResponse{State: tfsdk.State{Schema: config.Schema}}
		d.Read(context.Background(), datasource.ReadRequest{Config: config}, &response)
		if !response.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(response.Diagnostics), "Provider Meta Not Injected") {
			t.Fatalf("missing provider meta must be returned as an error: %v", response.Diagnostics)
		}
	})
}
