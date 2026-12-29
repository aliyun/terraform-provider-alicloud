package nas_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/nas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudNASProtocolsDataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(100000, 999999)
	AllConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudNasDataSource(map[string]string{
			"type":    `"Performance"`,
			"zone_id": `"${data.alicloud_zones.default.zones.0.id}"`,
		}),
		FakeConfig: testAccCheckAlicloudNasDataSource(map[string]string{
			"type":    `"Performance"`,
			"zone_id": `"${data.alicloud_zones.default.zones.0.id}_fake"`,
		}),
	}
	TypeConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudNasDataSource(map[string]string{
			"type": `"Performance"`,
		}),
	}
	nasRecordsCheckInfo.DataSourceTestCheck(t, rand, AllConf, TypeConf)
}

func testAccCheckAlicloudNasDataSource(attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}
	return fmt.Sprintf(`
data "alicloud_zones" "default" {} 

data "alicloud_nas_protocols" "default" {
	%s
}`, strings.Join(pairs, "\n	"))
}

var existNasRecordsMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"protocols.#": acctest.CHECKSET,
	}
}

var fakeNasRecordsMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"protocols.#": "0",
	}
}

var nasRecordsCheckInfo = acctest.DataSourceAttr{
	ResourceId:   "data.alicloud_nas_protocols.default",
	ExistMapFunc: existNasRecordsMapFunc,
	FakeMapFunc:  fakeNasRecordsMapFunc,
}

func nasProtocolsUnitDataSource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, ds := range nas.ServicePackage().SDKDataSources {
		if ds.TypeName == "alicloud_nas_protocols" {
			return ds.Factory()
		}
	}
	t.Fatal("alicloud_nas_protocols data source is not registered in nas.ServicePackage")
	return nil
}

func nasFileSystemUnitResource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, r := range nas.ServicePackage().SDKResources {
		if r.TypeName == "alicloud_nas_file_system" {
			return r.Factory()
		}
	}
	t.Fatal("alicloud_nas_file_system resource is not registered in nas.ServicePackage")
	return nil
}

func runNasProtocolsUnitRead(t *testing.T, config map[string]interface{}, response map[string]interface{}) (*schema.ResourceData, error) {
	t.Helper()
	resource := nasProtocolsUnitDataSource(t)
	d := schema.TestResourceDataRaw(t, resource.Schema, config)
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	var actions []string
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, apiProductCode, apiVersion, apiName string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		actions = append(actions, apiName)
		if apiProductCode != "NAS" || apiVersion != "2017-06-26" || apiName != "DescribeZones" {
			return nil, fmt.Errorf("unexpected request %s/%s/%s", apiProductCode, apiVersion, apiName)
		}
		return response, nil
	})
	defer patches.Reset()
	err := resource.Read(d, rawClient)
	if len(actions) != 1 || actions[0] != "DescribeZones" {
		t.Fatalf("expected exactly one DescribeZones request, got %v", actions)
	}
	return d, err
}

func TestUnitAliCloudNasProtocolsReadOutputProtocolValues(t *testing.T) {
	response := map[string]interface{}{
		"Zones": map[string]interface{}{
			"Zone": []interface{}{
				map[string]interface{}{
					"ZoneId": "cn-hangzhou-a",
					"Performance": map[string]interface{}{
						"Protocol": []interface{}{"nfs", "smb"},
					},
					"Capacity": map[string]interface{}{
						"Protocol": []interface{}{"nfs"},
					},
				},
				map[string]interface{}{
					"ZoneId": "cn-hangzhou-b",
					"Performance": map[string]interface{}{
						"Protocol": []interface{}{"cpfs"},
					},
					"Capacity": map[string]interface{}{
						"Protocol": []interface{}{"cpfs", "smb"},
					},
				},
			},
		},
	}

	t.Run("Performance", func(t *testing.T) {
		d, err := runNasProtocolsUnitRead(t, map[string]interface{}{"type": "Performance"}, response)
		assert.NoError(t, err)
		assert.Equal(t, []interface{}{"NFS", "SMB", "cpfs"}, d.Get("protocols"))
		assert.Equal(t, helper.DataResourceIdHash([]string{"nfs", "smb", "cpfs"}), d.Id())
	})

	t.Run("Capacity", func(t *testing.T) {
		d, err := runNasProtocolsUnitRead(t, map[string]interface{}{"type": "Capacity"}, response)
		assert.NoError(t, err)
		assert.Equal(t, []interface{}{"NFS", "cpfs", "SMB"}, d.Get("protocols"))
		assert.Equal(t, helper.DataResourceIdHash([]string{"nfs", "cpfs", "smb"}), d.Id())
	})
}

func TestUnitAliCloudNasProtocolsOutputAcceptedByProtocolTypeValidator(t *testing.T) {
	response := map[string]interface{}{
		"Zones": map[string]interface{}{
			"Zone": []interface{}{
				map[string]interface{}{
					"ZoneId": "cn-hangzhou-a",
					"Performance": map[string]interface{}{
						"Protocol": []interface{}{"nfs", "smb", "cpfs", "CPFS"},
					},
				},
			},
		},
	}

	d, err := runNasProtocolsUnitRead(t, map[string]interface{}{"type": "Performance"}, response)
	assert.NoError(t, err)
	assert.Equal(t, []interface{}{"NFS", "SMB", "cpfs", "cpfs"}, d.Get("protocols"))
	assert.Equal(t, helper.DataResourceIdHash([]string{"nfs", "smb", "cpfs", "CPFS"}), d.Id())

	validate := nasFileSystemUnitResource(t).Schema["protocol_type"].ValidateFunc
	assert.NotNil(t, validate)
	for _, protocol := range d.Get("protocols").([]interface{}) {
		_, errors := validate(protocol, "protocol_type")
		assert.Empty(t, errors, "protocol %v should be accepted as alicloud_nas_file_system.protocol_type", protocol)
	}
	_, errors := validate("CPFS", "protocol_type")
	assert.NotEmpty(t, errors)
	assert.Contains(t, errors[0].Error(), "expected protocol_type to be one of [NFS SMB cpfs], got CPFS")
}

func TestUnitAliCloudNasProtocolsReadNonCpfsProtocolsKeepUpperOutput(t *testing.T) {
	response := map[string]interface{}{
		"Zones": map[string]interface{}{
			"Zone": []interface{}{
				map[string]interface{}{
					"ZoneId": "cn-hangzhou-a",
					"Performance": map[string]interface{}{
						"Protocol": []interface{}{"nasplus", "NFS", "Smb"},
					},
				},
			},
		},
	}

	d, err := runNasProtocolsUnitRead(t, map[string]interface{}{"type": "Performance"}, response)
	assert.NoError(t, err)
	assert.Equal(t, []interface{}{"NASPLUS", "NFS", "SMB"}, d.Get("protocols"))
	assert.Equal(t, helper.DataResourceIdHash([]string{"nasplus", "NFS", "Smb"}), d.Id())
}
