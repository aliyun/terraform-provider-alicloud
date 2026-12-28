package rkvstore_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"testing"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudKvstoreInstanceClasses(t *testing.T) {
	rand := tfacctest.RandInt()
	resourceId := "data.alicloud_kvstore_instance_classes.default"

	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId, "KVStore", kvstoreConfigHeader)

	EngineVersionConfRedis := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"zone_id":        "${data.alicloud_zones.resources.zones.0.id}",
			"engine":         "Redis",
			"engine_version": "5.0",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"zone_id":        "${data.alicloud_zones.resources.zones.0.id}",
			"engine":         "Redis",
			"engine_version": "4.9",
		}),
	}

	// At present, there are some limitation for sorted
	//prePaidSortedByConfRedis := acctest.DataSourceTestAccConfig{
	//	ExistConfig: testAccConfig(map[string]interface{}{
	//		"zone_id":              "${data.alicloud_zones.resources.zones.0.id}",
	//		"engine":               "Redis",
	//		"engine_version":       "5.0",
	//		"instance_charge_type": "PrePaid",
	//		"sorted_by":            "Price",
	//	}),
	//	ExistChangMap: map[string]string{
	//		"classes.#":                acctest.CHECKSET,
	//		"classes.0.instance_class": acctest.CHECKSET,
	//		"classes.0.price":          acctest.CHECKSET,
	//	},
	//}
	//
	//postPaidSortedByConfRedis := acctest.DataSourceTestAccConfig{
	//	ExistConfig: testAccConfig(map[string]interface{}{
	//		"zone_id":              "${data.alicloud_zones.resources.zones.0.id}",
	//		"engine":               "Redis",
	//		"engine_version":       "5.0",
	//		"instance_charge_type": "PostPaid",
	//		"sorted_by":            "Price",
	//	}),
	//	ExistChangMap: map[string]string{
	//		"classes.#":                acctest.CHECKSET,
	//		"classes.0.instance_class": acctest.CHECKSET,
	//		"classes.0.price":          acctest.CHECKSET,
	//	},
	//}
	EngineVersionConfMemcache := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"zone_id": "${data.alicloud_zones.resources.zones.0.id}",
			"engine":  "Memcache",
		}),
	}

	ChargeTypeConfPostpaid := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"zone_id":              "${data.alicloud_zones.resources.zones.0.id}",
			"instance_charge_type": "PostPaid",
		}),
	}
	seriesTypeEnhancedPerformanceType := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"zone_id":     "${data.alicloud_zones.resources.zones.0.id}",
			"series_type": "enhanced_performance_type",
		}),
	}
	editionTypeCommunity := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"zone_id":      "${data.alicloud_zones.resources.zones.0.id}",
			"edition_type": "Community",
		}),
	}
	shardNumber8 := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"zone_id":      "${data.alicloud_zones.resources.zones.0.id}",
			"shard_number": "8",
		}),
	}
	ArchitectureStandard := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"zone_id":      "${data.alicloud_zones.resources.zones.0.id}",
			"architecture": "standard",
		}),
	}
	ArchitectureCluster := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"zone_id":      "${data.alicloud_zones.resources.zones.0.id}",
			"architecture": "cluster",
		}),
	}
	// Not all of zone support rwsplit
	//ArchitectureRwsplit := acctest.DataSourceTestAccConfig{
	//	ExistConfig: testAccConfig(map[string]interface{}{
	//		"zone_id":      "${data.alicloud_zones.resources.zones.0.id}",
	//		"architecture": "rwsplit",
	//	}),
	//}
	NodeType := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"zone_id":   "${data.alicloud_zones.resources.zones.0.id}",
			"node_type": "double",
		}),
	}

	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"zone_id":              "${data.alicloud_zones.resources.zones.0.id}",
			"instance_charge_type": "PostPaid",
			"engine":               "Redis",
			"engine_version":       "5.0",
			"architecture":         "standard",
			"series_type":          "enhanced_performance_type",
			"edition_type":         "Community",
			"node_type":            "double",
			"shard_number":         "1",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"zone_id":              "${data.alicloud_zones.resources.zones.0.id}",
			"instance_charge_type": "PostPaid",
			"engine":               "Redis",
			"engine_version":       "5.6",
			"architecture":         "standard",
			"series_type":          "enhanced_performance_type",
			"edition_type":         "Community",
			"node_type":            "double",
			"shard_number":         "1",
		}),
	}

	var existKVStoreInstanceMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"instance_classes.#": acctest.CHECKSET,
			"instance_classes.0": acctest.CHECKSET,
		}
	}

	var fakeKVStoreInstanceMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"instance_classes.#": "0",
			"classes.#":          "0",
		}
	}

	var KVStoreInstanceCheckInfo = acctest.DataSourceAttr{
		ResourceId:   resourceId,
		ExistMapFunc: existKVStoreInstanceMapFunc,
		FakeMapFunc:  fakeKVStoreInstanceMapFunc,
	}

	// At present, the datasource does not support memcache
	//KVStoreInstanceCheckInfo.DataSourceTestCheck(t, rand, EngineVersionConfRedis, EngineVersionConfMemcache,
	//	ChargeTypeConfPostpaid, PerformanceTypeStandardPerformanceType, PerformanceTypeEnhancePerformanceType,
	//	StorageTypeInmemory, PackageTypeStandard, PackageTypeCustomized, ArchitectureStandard, ArchitectureCluster,
	//	ArchitectureRwsplit, NodeTypeDouble, NodeTypeSingle, NodeTypeReadone, NodeTypeReadthree, NodeTypeReadfive,
	//	ArchitectureStandard, allConf)
	KVStoreInstanceCheckInfo.DataSourceTestCheck(t, rand, EngineVersionConfRedis,
		//prePaidSortedByConfRedis, postPaidSortedByConfRedis
		ChargeTypeConfPostpaid, seriesTypeEnhancedPerformanceType, editionTypeCommunity,
		shardNumber8, ArchitectureStandard, ArchitectureCluster,
		NodeType, allConf, EngineVersionConfMemcache)
}

func kvstoreConfigHeader(name string) string {
	return fmt.Sprintf(`
data "alicloud_zones" "resources" {
	available_resource_creation= "%s"
}
`, name)
}

func TestAccAliCloudKvstoreInstanceClassesCapacity(t *testing.T) {
	const (
		allId      = "data.alicloud_kvstore_instance_classes.all"
		filteredId = "data.alicloud_kvstore_instance_classes.filtered"
	)
	outputFile := filepath.Join(t.TempDir(), "classes.json")
	config := func(capacity int) string {
		return fmt.Sprintf(`
data "alicloud_kvstore_instance_classes" "all" {
  zone_id        = "ap-southeast-5a"
  engine         = "Redis"
  engine_version = "7.0"
  product_type   = "OnECS"
  output_file    = %q
}

data "alicloud_kvstore_instance_classes" "filtered" {
  zone_id        = "ap-southeast-5a"
  engine         = "Redis"
  engine_version = "7.0"
  product_type   = "OnECS"
  capacity       = %d
}
`, outputFile, capacity)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []clientconfig.Region{"ap-southeast-5"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      config(0),
				ExpectError: regexp.MustCompile(`expected capacity to be at least \(1\), got 0`),
			},
			{
				Config:      config(-1),
				ExpectError: regexp.MustCompile(`expected capacity to be at least \(1\), got -1`),
			},
			{
				Config: config(1024),
				Check: resource.ComposeTestCheckFunc(
					checkKvstoreCapacityMatchesAPI(allId, filteredId, 1024),
					checkKvstoreOutputFile(allId, outputFile, false),
				),
			},
			{
				Config: config(999999),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(filteredId, "instance_classes.#", "0"),
					resource.TestCheckResourceAttr(filteredId, "classes.#", "0"),
				),
			},
		},
	})
}

func TestAccAliCloudKvstoreInstanceClassesSortedByPrice(t *testing.T) {
	const (
		sortedId   = "data.alicloud_kvstore_instance_classes.sorted"
		filteredId = "data.alicloud_kvstore_instance_classes.filtered"
	)
	outputFile := filepath.Join(t.TempDir(), "classes.json")
	filteredOutputFile := filepath.Join(t.TempDir(), "filtered-classes.json")
	config := fmt.Sprintf(`
%s

data "alicloud_kvstore_instance_classes" "sorted" {
  zone_id              = data.alicloud_zones.resources.zones.0.id
  engine               = "Redis"
  engine_version       = "5.0"
  architecture         = "standard"
  edition_type         = "Community"
  series_type          = "enhanced_performance_type"
  node_type            = "double"
  shard_number         = 1
  sorted_by            = "Price"
  output_file          = %q
}

data "alicloud_kvstore_instance_classes" "filtered" {
  zone_id        = data.alicloud_zones.resources.zones.0.id
  engine         = "Redis"
  engine_version = "5.0"
  capacity       = 1024
  sorted_by      = "Price"
  output_file    = %q
}
`, kvstoreConfigHeader("KVStore"), outputFile, filteredOutputFile)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					checkKvstoreClassesAlignWithInstanceClasses(sortedId, true),
					checkKvstorePricesAscending(sortedId),
					checkKvstoreOutputFile(sortedId, outputFile, true),
					checkKvstoreClassesAlignWithInstanceClasses(filteredId, true),
					checkKvstorePricesAscending(filteredId),
					checkKvstoreOutputFile(filteredId, filteredOutputFile, true),
				),
			},
		},
	})
}

func kvstoreAttrCount(rs *terraform.ResourceState, key string) int {
	count, _ := strconv.Atoi(rs.Primary.Attributes[key+".#"])
	return count
}

func checkKvstoreClassesAlignWithInstanceClasses(id string, hasPrice bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[id]
		if !ok {
			return fmt.Errorf("data source %s not found in state", id)
		}
		instanceClassCount := kvstoreAttrCount(rs, "instance_classes")
		classCount := kvstoreAttrCount(rs, "classes")
		if instanceClassCount != classCount {
			return fmt.Errorf("%s: instance_classes has %d entries while classes has %d", id, instanceClassCount, classCount)
		}
		for i := 0; i < classCount; i++ {
			instanceClass := rs.Primary.Attributes[fmt.Sprintf("instance_classes.%d", i)]
			if got := rs.Primary.Attributes[fmt.Sprintf("classes.%d.instance_class", i)]; got != instanceClass {
				return fmt.Errorf("%s: instance_classes.%d=%q while classes.%d.instance_class=%q", id, i, instanceClass, i, got)
			}
			capacity := rs.Primary.Attributes[fmt.Sprintf("classes.%d.capacity", i)]
			if value, err := strconv.Atoi(capacity); err != nil || value < 0 {
				return fmt.Errorf("%s: classes.%d.capacity=%q is not a non-negative integer", id, i, capacity)
			}
			price := rs.Primary.Attributes[fmt.Sprintf("classes.%d.price", i)]
			if hasPrice {
				if value, err := strconv.ParseFloat(price, 64); err != nil || value < 0 {
					return fmt.Errorf("%s: classes.%d.price=%q is not a price", id, i, price)
				}
			} else if price != "" {
				return fmt.Errorf("%s: classes.%d.price=%q is set without sorted_by=Price", id, i, price)
			}
		}
		return nil
	}
}

type kvstoreClassCapacity struct {
	instanceClass string
	capacity      int
}

func checkKvstoreCapacityMatchesAPI(allId, filteredId string, capacity int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		expectedAll, err := kvstoreAvailableClassesFromAPI("ap-southeast-5a", "7.0", "OnECS")
		if err != nil {
			return err
		}
		expectedFiltered := make([]kvstoreClassCapacity, 0)
		for _, class := range expectedAll {
			if class.capacity == capacity {
				expectedFiltered = append(expectedFiltered, class)
			}
		}
		if err := checkKvstoreStateClasses(s, allId, expectedAll, false); err != nil {
			return err
		}
		if err := checkKvstoreStateClasses(s, filteredId, expectedFiltered, false); err != nil {
			return err
		}
		if len(expectedFiltered) == 0 {
			capacityCounts := make(map[int]int)
			for _, class := range expectedAll {
				capacityCounts[class.capacity]++
			}
			return fmt.Errorf("DescribeAvailableResource returned no capacity %d classes for ap-southeast-5a Redis 7.0 OnECS; %d API classes had capacities %v", capacity, len(expectedAll), capacityCounts)
		}
		return nil
	}
}

func kvstoreAvailableClassesFromAPI(zoneId, engineVersion, productType string) ([]kvstoreClassCapacity, error) {
	client, ok := acctest.Provider.Meta().((*client.AliyunClient))
	if !ok || client == nil {
		return nil, fmt.Errorf("acceptance provider client is not initialized")
	}
	if client.RegionId != "ap-southeast-5" {
		return nil, fmt.Errorf("acceptance provider region is %q, expected ap-southeast-5", client.RegionId)
	}
	response, err := client.RpcPost("R-kvstore", "2015-01-01", "DescribeAvailableResource", nil, map[string]interface{}{
		"RegionId":           client.RegionId,
		"ZoneId":             zoneId,
		"InstanceChargeType": "PrePaid",
		"Engine":             "Redis",
		"ProductType":        productType,
	}, true)
	if err != nil {
		return nil, fmt.Errorf("DescribeAvailableResource oracle failed: %w", err)
	}
	resp, err := jsonpath.Get("$.AvailableZones.AvailableZone", response)
	if err != nil {
		return nil, fmt.Errorf("DescribeAvailableResource oracle has no AvailableZone list: %w", err)
	}
	zones, ok := resp.([]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeAvailableResource oracle AvailableZone has type %T", resp)
	}
	classes := make([]kvstoreClassCapacity, 0)
	for _, rawZone := range zones {
		zone := rawZone.(map[string]interface{})
		engines, err := kvstoreNestedList(zone, "SupportedEngines", "SupportedEngine")
		if err != nil {
			return nil, err
		}
		for _, rawEngine := range engines {
			engine := rawEngine.(map[string]interface{})
			editions, err := kvstoreNestedList(engine, "SupportedEditionTypes", "SupportedEditionType")
			if err != nil {
				return nil, err
			}
			for _, rawEdition := range editions {
				edition := rawEdition.(map[string]interface{})
				seriesList, err := kvstoreNestedList(edition, "SupportedSeriesTypes", "SupportedSeriesType")
				if err != nil {
					return nil, err
				}
				for _, rawSeries := range seriesList {
					series := rawSeries.(map[string]interface{})
					versions, err := kvstoreNestedList(series, "SupportedEngineVersions", "SupportedEngineVersion")
					if err != nil {
						return nil, err
					}
					for _, rawVersion := range versions {
						version := rawVersion.(map[string]interface{})
						if fmt.Sprint(version["Version"]) != engineVersion {
							continue
						}
						architectures, err := kvstoreNestedList(version, "SupportedArchitectureTypes", "SupportedArchitectureType")
						if err != nil {
							return nil, err
						}
						for _, rawArchitecture := range architectures {
							architecture := rawArchitecture.(map[string]interface{})
							shards, err := kvstoreNestedList(architecture, "SupportedShardNumbers", "SupportedShardNumber")
							if err != nil {
								return nil, err
							}
							for _, rawShard := range shards {
								shard := rawShard.(map[string]interface{})
								nodeTypes, err := kvstoreNestedList(shard, "SupportedNodeTypes", "SupportedNodeType")
								if err != nil {
									return nil, err
								}
								for _, rawNodeType := range nodeTypes {
									nodeType := rawNodeType.(map[string]interface{})
									resources, err := kvstoreNestedList(nodeType, "AvailableResources", "AvailableResource")
									if err != nil {
										return nil, err
									}
									for _, rawResource := range resources {
										availableResource := rawResource.(map[string]interface{})
										instanceClass := fmt.Sprint(availableResource["InstanceClass"])
										if instanceClass == "" || instanceClass == "<nil>" {
											return nil, fmt.Errorf("DescribeAvailableResource oracle returned an empty InstanceClass")
										}
										capacity := 0
										if rawCapacity, exists := availableResource["Capacity"]; exists && rawCapacity != nil {
											capacity, err = strconv.Atoi(fmt.Sprint(rawCapacity))
											if err != nil {
												return nil, fmt.Errorf("DescribeAvailableResource oracle Capacity for %s is invalid: %w", instanceClass, err)
											}
										}
										classes = append(classes, kvstoreClassCapacity{instanceClass: instanceClass, capacity: capacity})
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return classes, nil
}

func kvstoreNestedList(container map[string]interface{}, containerKey, listKey string) ([]interface{}, error) {
	nested, ok := container[containerKey].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeAvailableResource oracle field %s has type %T", containerKey, container[containerKey])
	}
	list, ok := nested[listKey].([]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeAvailableResource oracle field %s.%s has type %T", containerKey, listKey, nested[listKey])
	}
	return list, nil
}

func checkKvstoreStateClasses(s *terraform.State, id string, expected []kvstoreClassCapacity, hasPrice bool) error {
	rs, ok := s.RootModule().Resources[id]
	if !ok {
		return fmt.Errorf("data source %s not found in state", id)
	}
	if got := kvstoreAttrCount(rs, "instance_classes"); got != len(expected) {
		return fmt.Errorf("%s: instance_classes has %d entries, expected %d from the API response", id, got, len(expected))
	}
	if got := kvstoreAttrCount(rs, "classes"); got != len(expected) {
		return fmt.Errorf("%s: classes has %d entries, expected %d from the API response", id, got, len(expected))
	}
	for i, want := range expected {
		if got := rs.Primary.Attributes[fmt.Sprintf("instance_classes.%d", i)]; got != want.instanceClass {
			return fmt.Errorf("%s: instance_classes.%d=%q, expected %q from the API response", id, i, got, want.instanceClass)
		}
		if got := rs.Primary.Attributes[fmt.Sprintf("classes.%d.instance_class", i)]; got != want.instanceClass {
			return fmt.Errorf("%s: classes.%d.instance_class=%q, expected %q from the API response", id, i, got, want.instanceClass)
		}
		if got := rs.Primary.Attributes[fmt.Sprintf("classes.%d.capacity", i)]; got != strconv.Itoa(want.capacity) {
			return fmt.Errorf("%s: classes.%d.capacity=%q, expected %d from the API response", id, i, got, want.capacity)
		}
		price := rs.Primary.Attributes[fmt.Sprintf("classes.%d.price", i)]
		if hasPrice && price == "" {
			return fmt.Errorf("%s: classes.%d.price is empty with sorted_by=Price", id, i)
		}
		if !hasPrice && price != "" {
			return fmt.Errorf("%s: classes.%d.price=%q is set without sorted_by=Price", id, i, price)
		}
	}
	return nil
}

func checkKvstoreOutputFile(id, outputFile string, hasPrice bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[id]
		if !ok {
			return fmt.Errorf("data source %s not found in state", id)
		}
		count := kvstoreAttrCount(rs, "classes")
		expected := make([]map[string]json.RawMessage, 0, count)
		for i := 0; i < count; i++ {
			capacity, err := strconv.Atoi(rs.Primary.Attributes[fmt.Sprintf("classes.%d.capacity", i)])
			if err != nil {
				return fmt.Errorf("%s: classes.%d.capacity is invalid: %w", id, i, err)
			}
			class := map[string]json.RawMessage{
				"instance_class": json.RawMessage(strconv.Quote(rs.Primary.Attributes[fmt.Sprintf("classes.%d.instance_class", i)])),
				"capacity":       json.RawMessage(strconv.Itoa(capacity)),
			}
			price := rs.Primary.Attributes[fmt.Sprintf("classes.%d.price", i)]
			if hasPrice {
				if price == "" {
					return fmt.Errorf("%s: classes.%d.price is empty with sorted_by=Price", id, i)
				}
				class["price"] = json.RawMessage(strconv.Quote(price))
			} else if price != "" {
				return fmt.Errorf("%s: classes.%d.price=%q is set without sorted_by=Price", id, i, price)
			}
			expected = append(expected, class)
		}
		content, err := os.ReadFile(outputFile)
		if err != nil {
			return fmt.Errorf("reading %s output_file: %w", id, err)
		}
		actual := make([]map[string]json.RawMessage, 0)
		if err := json.Unmarshal(content, &actual); err != nil {
			return fmt.Errorf("decoding %s output_file: %w", id, err)
		}
		if !reflect.DeepEqual(actual, expected) {
			return fmt.Errorf("%s: output_file does not exactly match classes; expected %#v, got %#v", id, expected, actual)
		}
		return nil
	}
}

func checkKvstorePricesAscending(id string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[id]
		if !ok {
			return fmt.Errorf("data source %s not found in state", id)
		}
		count := kvstoreAttrCount(rs, "classes")
		if count == 0 {
			return fmt.Errorf("%s: Price query returned no classes", id)
		}
		previous := -1.0
		for i := 0; i < count; i++ {
			price, err := strconv.ParseFloat(rs.Primary.Attributes[fmt.Sprintf("classes.%d.price", i)], 64)
			if err != nil {
				return fmt.Errorf("%s: classes.%d.price=%q is not a price", id, i, rs.Primary.Attributes[fmt.Sprintf("classes.%d.price", i)])
			}
			if price < previous {
				return fmt.Errorf("%s: classes are not ordered by ascending price at index %d", id, i)
			}
			previous = price
		}
		return nil
	}
}
