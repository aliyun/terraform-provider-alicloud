package expressconnect_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAliCloudExpressConnectAccessPointsDataSource(t *testing.T) {

	rand := tfacctest.RandInt()
	resourceId := "data.alicloud_express_connect_access_points.default"
	name := fmt.Sprintf("tf-testacc-expressConnectAccessPoints%v", rand)

	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId, name, dataSourceExpressConnectAccessPointsConfigDependence)

	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"name_regex": getAccessPointNamePrefix(),
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"name_regex": "fake_",
		}),
	}

	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"ids": []string{getAccessPointId()},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"fake"},
		}),
	}
	statusConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"ids":    []string{getAccessPointId()},
			"status": "recommended",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"ids":    []string{"fake"},
			"status": "full",
		}),
	}

	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"name_regex": getAccessPointNamePrefix(),
			"ids":        []string{getAccessPointId()},
			"status":     "recommended",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"name_regex": "fake",
			"ids":        []string{"fake"},
			"status":     "full",
		}),
	}

	var existExpressConnectAccessPointsMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                                  "1",
			"names.#":                                "1",
			"points.#":                               "1",
			"points.0.access_point_feature_models.#": acctest.CHECKSET,
			//"points.0.access_point_feature_models.0.feature_key":   acctest.CHECKSET,
			//"points.0.access_point_feature_models.0.feature_value": acctest.CHECKSET,
			"points.0.id":                 acctest.CHECKSET,
			"points.0.access_point_id":    getAccessPointId(),
			"points.0.access_point_name":  acctest.CHECKSET,
			"points.0.attached_region_no": acctest.CHECKSET,
			"points.0.description":        acctest.CHECKSET,
			"points.0.host_operator":      acctest.CHECKSET,
			"points.0.location":           "",
			"points.0.status":             "recommended",
			"points.0.type":               "VPC",
		}
	}

	var fakeExpressConnectAccessPointsMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"points.#": "0",
			"names.#":  "0",
			"ids.#":    "0",
		}
	}

	var ExpressConnectAccessPointsCheckInfo = acctest.DataSourceAttr{
		ResourceId:   resourceId,
		ExistMapFunc: existExpressConnectAccessPointsMapFunc,
		FakeMapFunc:  fakeExpressConnectAccessPointsMapFunc,
	}

	ExpressConnectAccessPointsCheckInfo.DataSourceTestCheck(t, rand, nameRegexConf, idsConf, statusConf, allConf)
}

func dataSourceExpressConnectAccessPointsConfigDependence(name string) string {
	return fmt.Sprintf(`
		variable "name" {
		 default = "%v"
		}
		`, name)
}

var AccessPointNamePrefixMap = map[string]string{
	string(config.Hangzhou):     "杭州-余杭-B",
	string(config.Beijing):      "北京-朝阳-A",
	string(config.Shanghai):     "上海-宝山-D",
	string(config.APSouthEast1): "新加坡-A",
	string(config.EUCentral1):   "^欧洲-法兰克福-B",
}
var AccessPointIdMap = map[string]string{
	string(config.Hangzhou):     "ap-cn-hangzhou-yh-B",
	string(config.Beijing):      "ap-cn-beijing-cy-A",
	string(config.Shanghai):     "ap-cn-shanghai-pd-D",
	string(config.APSouthEast1): "ap-sg-singpore-A",
	string(config.EUCentral1):   "ap-eu-frankfurt-B",
}

func getAccessPointNamePrefix() string {
	return AccessPointNamePrefixMap[os.Getenv("ALICLOUD_REGION")]
}
func getAccessPointId() string {
	return AccessPointIdMap[os.Getenv("ALICLOUD_REGION")]
}
