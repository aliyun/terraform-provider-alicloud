package nas_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/nas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudNASZonesDataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(100, 999)
	regionIdConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudNasZonesDataSourceName(rand, map[string]string{}),
		FakeConfig:  "",
	}

	fileSystemTypeConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudNasZonesDataSourceName(rand, map[string]string{
			"file_system_type": `"extreme"`,
		}),
		FakeConfig: "",
	}

	var existAlicloudNasZoneDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"zones.#": acctest.CHECKSET,
		}
	}
	var fakeNasZonesMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"zones.#": "0",
		}
	}
	var alicloudNasZonesAccountBusesCheckInfo = acctest.DataSourceAttr{
		ResourceId:   "data.alicloud_nas_zones.default",
		ExistMapFunc: existAlicloudNasZoneDataSourceNameMapFunc,
		FakeMapFunc:  fakeNasZonesMapFunc,
	}

	preCheck := func() {
		acctest.PreCheck(t)
	}

	alicloudNasZonesAccountBusesCheckInfo.DataSourceTestCheckWithPreCheck(t, rand, preCheck, regionIdConf, fileSystemTypeConf)
}

func TestAccAliCloudNASZonesDataSourceProtocolType(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCheckAlicloudNasZonesDataSourceName(0, map[string]string{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAlicloudNasZonesProtocolTypes("data.alicloud_nas_zones.default"),
				),
			},
			{
				Config: testAccCheckAlicloudNasZonesDataSourceName(0, map[string]string{
					"file_system_type": `"extreme"`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAlicloudNasZonesProtocolTypes("data.alicloud_nas_zones.default"),
				),
			},
		},
	})
}

func testAccCheckAlicloudNasZonesProtocolTypes(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("Can't find data source: %s", name)
		}
		checked := 0
		for key, value := range rs.Primary.Attributes {
			if !strings.HasSuffix(key, ".protocol_type") {
				continue
			}
			checked++
			switch value {
			case "NFS", "SMB", "cpfs":
			default:
				return fmt.Errorf("unexpected protocol_type %q at %s", value, key)
			}
		}
		if checked == 0 {
			return fmt.Errorf("no protocol_type attribute found in %s", name)
		}
		return nil
	}
}

func nasZonesUnitRead(t *testing.T, response map[string]interface{}, rawConfig map[string]interface{}) ([]string, []string, map[string]interface{}) {
	t.Helper()
	var capturedRequest map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, apiProductCode, apiVersion, apiName string, _ map[string]interface{}, request map[string]interface{}, _ bool) (map[string]interface{}, error) {
		if apiProductCode != "NAS" || apiVersion != "2017-06-26" || apiName != "DescribeZones" {
			t.Fatalf("unexpected API call %s %s %s", apiProductCode, apiVersion, apiName)
		}
		capturedRequest = request
		return response, nil
	})
	defer patches.Reset()

	var resourceSchema map[string]*schema.Schema
	var readFunc schema.ReadFunc
	for _, dataSource := range nas.ServicePackage().SDKDataSources {
		if dataSource.TypeName != "alicloud_nas_zones" {
			continue
		}
		dataSourceResource := dataSource.Factory()
		resourceSchema = dataSourceResource.Schema
		readFunc = dataSourceResource.Read
		break
	}
	if resourceSchema == nil || readFunc == nil {
		t.Fatalf("data source alicloud_nas_zones is not registered")
	}

	d := schema.TestResourceDataRaw(t, resourceSchema, rawConfig)
	if err := readFunc(d, &tfclient.AliyunClient{RegionId: "cn-hangzhou"}); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	zones, ok := d.Get("zones").([]interface{})
	if !ok {
		t.Fatalf("expected zones to be a list, got %T", d.Get("zones"))
	}
	protocolTypes := make([]string, 0)
	storageTypes := make([]string, 0)
	for _, zone := range zones {
		zoneMap, ok := zone.(map[string]interface{})
		if !ok {
			t.Fatalf("expected zone to be an object, got %T", zone)
		}
		instanceTypes, ok := zoneMap["instance_types"].([]interface{})
		if !ok {
			t.Fatalf("expected instance_types to be a list, got %T", zoneMap["instance_types"])
		}
		for _, item := range instanceTypes {
			itemMap, ok := item.(map[string]interface{})
			if !ok {
				t.Fatalf("expected instance type to be an object, got %T", item)
			}
			protocolTypes = append(protocolTypes, itemMap["protocol_type"].(string))
			storageTypes = append(storageTypes, itemMap["storage_type"].(string))
		}
	}
	return protocolTypes, storageTypes, capturedRequest
}

func TestUnitAliCloudNasZonesProtocolType(t *testing.T) {
	buildResponse := func(items ...map[string]interface{}) map[string]interface{} {
		instanceTypes := make([]interface{}, 0, len(items))
		for _, item := range items {
			instanceTypes = append(instanceTypes, item)
		}
		return map[string]interface{}{
			"Zones": map[string]interface{}{
				"Zone": []interface{}{
					map[string]interface{}{
						"ZoneId": "cn-hangzhou-b",
						"InstanceTypes": map[string]interface{}{
							"InstanceType": instanceTypes,
						},
					},
				},
			},
		}
	}

	cases := []struct {
		name                 string
		rawConfig            map[string]interface{}
		response             map[string]interface{}
		wantProtocolTypes    []string
		wantStorageTypes     []string
		wantFileSystemType   interface{}
		expectFileSystemType bool
	}{
		{
			name: "normalizes documented protocol casing",
			response: buildResponse(
				map[string]interface{}{"StorageType": "Capacity", "ProtocolType": "nfs"},
				map[string]interface{}{"StorageType": "Performance", "ProtocolType": "smb"},
				map[string]interface{}{"StorageType": "Performance", "ProtocolType": "cpfs"},
				map[string]interface{}{"StorageType": "Capacity", "ProtocolType": "NFS"},
				map[string]interface{}{"StorageType": "Performance", "ProtocolType": "SMB"},
				map[string]interface{}{"StorageType": "Performance", "ProtocolType": "CPFS"},
			),
			wantProtocolTypes: []string{"NFS", "SMB", "cpfs", "NFS", "SMB", "cpfs"},
			wantStorageTypes:  []string{"Capacity", "Performance", "Performance", "Capacity", "Performance", "Performance"},
		},
		{
			name: "excludes undocumented protocol values",
			response: buildResponse(
				map[string]interface{}{"StorageType": "Capacity", "ProtocolType": "NASPLUS"},
				map[string]interface{}{"StorageType": "Capacity", "ProtocolType": "nfs"},
				map[string]interface{}{"StorageType": "Capacity", "ProtocolType": nil},
				map[string]interface{}{"StorageType": "Capacity", "ProtocolType": 1},
			),
			wantProtocolTypes: []string{"NFS"},
			wantStorageTypes:  []string{"Capacity"},
		},
		{
			name:      "normalizes extreme file system type response",
			rawConfig: map[string]interface{}{"file_system_type": "extreme"},
			response: buildResponse(
				map[string]interface{}{"StorageType": "Performance", "ProtocolType": "NFS"},
				map[string]interface{}{"StorageType": "Capacity", "ProtocolType": "nfs"},
			),
			wantProtocolTypes:    []string{"NFS", "NFS"},
			wantStorageTypes:     []string{"Performance", "Capacity"},
			wantFileSystemType:   "extreme",
			expectFileSystemType: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotProtocolTypes, gotStorageTypes, gotRequest := nasZonesUnitRead(t, tc.response, tc.rawConfig)
			if !reflect.DeepEqual(gotProtocolTypes, tc.wantProtocolTypes) {
				t.Fatalf("unexpected protocol types: got %v, want %v", gotProtocolTypes, tc.wantProtocolTypes)
			}
			if !reflect.DeepEqual(gotStorageTypes, tc.wantStorageTypes) {
				t.Fatalf("unexpected storage types: got %v, want %v", gotStorageTypes, tc.wantStorageTypes)
			}
			if gotRequest["RegionId"] != "cn-hangzhou" {
				t.Fatalf("unexpected RegionId in request: %v", gotRequest["RegionId"])
			}
			gotFileSystemType, ok := gotRequest["FileSystemType"]
			if ok != tc.expectFileSystemType {
				t.Fatalf("unexpected FileSystemType presence: got (%v, %v), want presence %v", gotFileSystemType, ok, tc.expectFileSystemType)
			}
			if tc.expectFileSystemType && gotFileSystemType != tc.wantFileSystemType {
				t.Fatalf("unexpected FileSystemType: got %v, want %v", gotFileSystemType, tc.wantFileSystemType)
			}
		})
	}
}

func testAccCheckAlicloudNasZonesDataSourceName(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}

	config := fmt.Sprintf(`
data "alicloud_nas_zones" "default" {  
   %s
}
`, strings.Join(pairs, " \n "))
	return config
}

func zonesTestClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("nas", endpoint)
	return client
}

func zonesDataSourceForTest(t *testing.T) *schema.Resource {
	t.Helper()
	for _, dataSource := range nas.ServicePackage().SDKDataSources {
		if dataSource.TypeName == "alicloud_nas_zones" {
			return dataSource.Factory()
		}
	}
	t.Fatal("alicloud_nas_zones must be registered in the NAS service package")
	return nil
}

func TestUnitAlicloudZonesDataSourceResponseShape(t *testing.T) {
	tests := []struct {
		name      string
		response  string
		wantErr   bool
		wantZones int
	}{
		{
			name:      "contract array",
			response:  `{"Zones":{"Zone":[{"ZoneId":"cn-hangzhou-a","InstanceTypes":{"InstanceType":[{"StorageType":"capacity","ProtocolType":"NFS"}]}},{"ZoneId":"cn-hangzhou-b"}]}}`,
			wantZones: 2,
		},
		{
			name:      "contract empty array",
			response:  `{"Zones":{"Zone":[]}}`,
			wantZones: 0,
		},
		{
			name:     "single object",
			response: `{"Zones":{"Zone":{"ZoneId":"cn-hangzhou-a"}}}`,
			wantErr:  true,
		},
		{
			name:     "string value",
			response: `{"Zones":{"Zone":"cn-hangzhou-a"}}`,
			wantErr:  true,
		},
		{
			name:     "null value",
			response: `{"Zones":{"Zone":null}}`,
			wantErr:  true,
		},
		{
			name:     "non-object element",
			response: `{"Zones":{"Zone":["cn-hangzhou-a"]}}`,
			wantErr:  true,
		},
		{
			name:     "missing zone list",
			response: `{"Zones":{}}`,
			wantErr:  true,
		},
		{
			name:     "missing zones",
			response: `{}`,
			wantErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var action string
			client := zonesTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				action = r.Form.Get("Action")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.response))
			})
			dataSource := zonesDataSourceForTest(t)
			d := schema.TestResourceDataRaw(t, dataSource.Schema, map[string]interface{}{})
			err := dataSource.Read(d, client)
			if action != "DescribeZones" {
				t.Fatalf("expected DescribeZones request, got %q", action)
			}
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected a wrapped error for response %s, got nil (zones=%v)", tt.response, d.Get("zones"))
				}
				if !strings.Contains(err.Error(), "$.Zones.Zone") {
					t.Fatalf("error must point at $.Zones.Zone, got %v", err)
				}
				if zones, ok := d.Get("zones").([]interface{}); ok && len(zones) != 0 {
					t.Fatalf("failed read must not populate zones, got %v", zones)
				}
				if d.Id() != "" {
					t.Fatalf("failed read must not set an ID, got %q", d.Id())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			zones, ok := d.Get("zones").([]interface{})
			if !ok {
				t.Fatalf("zones has unexpected type %T", d.Get("zones"))
			}
			if len(zones) != tt.wantZones {
				t.Fatalf("zones count = %d, want %d", len(zones), tt.wantZones)
			}
			if d.Id() == "" {
				t.Fatal("successful read must set a data source ID")
			}
			if tt.wantZones == 2 {
				first, ok := zones[0].(map[string]interface{})
				if !ok {
					t.Fatalf("first zone has unexpected type %T", zones[0])
				}
				if first["zone_id"] != "cn-hangzhou-a" {
					t.Fatalf("first zone_id = %v, want cn-hangzhou-a", first["zone_id"])
				}
				instanceTypes, ok := first["instance_types"].([]interface{})
				if !ok || len(instanceTypes) != 1 {
					t.Fatalf("first zone instance_types = %#v, want one entry", first["instance_types"])
				}
				instanceType, ok := instanceTypes[0].(map[string]interface{})
				if !ok {
					t.Fatalf("instance type entry has unexpected type %T", instanceTypes[0])
				}
				if instanceType["storage_type"] != "capacity" || instanceType["protocol_type"] != "NFS" {
					t.Fatalf("instance type entry = %#v, want storage_type=capacity protocol_type=NFS", instanceType)
				}
				second, ok := zones[1].(map[string]interface{})
				if !ok {
					t.Fatalf("second zone has unexpected type %T", zones[1])
				}
				if second["zone_id"] != "cn-hangzhou-b" {
					t.Fatalf("second zone_id = %v, want cn-hangzhou-b", second["zone_id"])
				}
			}
		})
	}
}
