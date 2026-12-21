package threatdetection_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const dataStorageTestResourceId = "alicloud_threat_detection_data_storage.default"

var dataStorageTestRegion string

// The log storage configuration is a singleton of the account. The basic test
// reads the current storage region through the data source and manages that
// same value, so it does not move the storage region of the shared account.
func TestAccAliCloudThreatDetectionDataStorage_basic0(t *testing.T) {
	dataStorageTestRegion = ""
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	testAccDataStorageLockSingleton(t)
	dataSourceId := "data.alicloud_threat_detection_data_storages.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAliCloudThreatDetectionDataStorageDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionDataStorageConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataStorageTestResourceId, "id", dataSourceId, "id"),
					resource.TestCheckResourceAttrPair(dataStorageTestResourceId, "data_storage_region_id", dataSourceId, "data_storages.0.data_storage_region_id"),
					resource.TestCheckResourceAttrPair(dataStorageTestResourceId, "log_project", dataSourceId, "data_storages.0.log_project"),
					resource.TestCheckResourceAttrPair(dataStorageTestResourceId, "multi_account_delivery_enabled", dataSourceId, "data_storages.0.multi_account_delivery_enabled"),
					resource.TestCheckResourceAttrPair(dataStorageTestResourceId, "configuration_version", dataSourceId, "data_storages.0.configuration_version"),
					resource.TestCheckResourceAttrPair(dataStorageTestResourceId, "target_project", dataSourceId, "data_storages.0.target_project"),
					resource.TestCheckResourceAttrSet(dataStorageTestResourceId, "data_storage_region_id"),
					resource.TestCheckResourceAttrSet(dataStorageTestResourceId, "log_project"),
					testAccCaptureDataStorageRegion,
				),
			},
			{
				ResourceName:      dataStorageTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// The update path moves the singleton storage region. The test reads the
// current region, moves to another region and asserts convergence, then moves
// back and asserts convergence; t.Cleanup restores the original region if a
// step fails before the restore step runs.
func TestAccAliCloudThreatDetectionDataStorage_updateRegion(t *testing.T) {
	dataStorageTestRegion = ""
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	testAccDataStorageLockSingleton(t)

	current, err := testAccDataStorageReadRegion()
	if err != nil {
		t.Fatalf("reading the current log storage configuration: %s", err)
	}
	if current == "" {
		t.Skip("The account has no log storage configuration to update")
	}
	settings, err := testAccDataStorageReadSettings()
	if err != nil {
		t.Fatalf("reading the storage region permission: %s", err)
	}
	if settings.DataStorageRegionPermission != "allow" {
		t.Skipf("The account may not change the log storage region (DataStorageRegionPermission=%q)", settings.DataStorageRegionPermission)
	}
	alternative := "cn-hangzhou"
	if current == alternative {
		alternative = "cn-shanghai"
	}

	// Restore the original region even if a step fails before the restore step
	// runs; the singleton is shared by the whole account.
	mainCompleted := false
	t.Cleanup(func() {
		if mainCompleted {
			return
		}
		if err := testAccDataStorageRestoreRegion(current, alternative); err != nil {
			t.Errorf("restoring the log storage region %q: %s", current, err)
		}
	})

	steps := []resource.TestStep{
		{
			Config: testAccAliCloudThreatDetectionDataStorageRegionConfig(current),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(dataStorageTestResourceId, "data_storage_region_id", current),
				testAccCaptureDataStorageRegion,
			),
		},
		{
			ResourceName:      dataStorageTestResourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
		{
			Config: testAccAliCloudThreatDetectionDataStorageRegionConfig(alternative),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(dataStorageTestResourceId, "data_storage_region_id", alternative),
			),
		},
		{
			ResourceName:      dataStorageTestResourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
		{
			Config: testAccAliCloudThreatDetectionDataStorageRegionConfig(current),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(dataStorageTestResourceId, "data_storage_region_id", current),
				testAccCaptureDataStorageRegion,
			),
		},
		{
			ResourceName:      dataStorageTestResourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAliCloudThreatDetectionDataStorageDestroy,
		Steps:                    steps,
	})
	mainCompleted = !t.Failed()
}

// The multi-account delivery switch is a managed attribute: the test configures
// the value the account already has, then flips it and restores it, so the write
// path with the configuration version and target project is exercised without
// leaving the account in a different state.
func TestAccAliCloudThreatDetectionDataStorage_multiAccountDelivery(t *testing.T) {
	dataStorageTestRegion = ""
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	testAccDataStorageLockSingleton(t)
	current, err := testAccDataStorageReadRegion()
	if err != nil {
		t.Fatalf("reading the current log storage configuration: %s", err)
	}
	if current == "" {
		t.Skip("The account has no log storage configuration to update")
	}
	settings, err := testAccDataStorageReadSettings()
	if err != nil {
		t.Fatalf("reading the multi-account delivery settings: %s", err)
	}
	if !settings.Available || !settings.HasEnabled {
		t.Skip("The account does not expose the multi-account delivery settings")
	}
	if !settings.CanConfigure || !settings.PrerequisiteEnabled {
		t.Skip("The account cannot configure the multi-account delivery settings")
	}
	if !settings.HasConfigurationVersion || settings.TargetProject == "" {
		t.Skip("The account does not return the configuration version and target project required to update the switch")
	}
	baseline := settings.Enabled
	target := !baseline
	mainCompleted := false
	t.Cleanup(func() {
		if mainCompleted {
			return
		}
		if err := testAccDataStorageRestoreMultiAccount(baseline); err != nil {
			t.Errorf("restoring multi_account_delivery_enabled %t: %s", baseline, err)
		}
	})

	// ConfigurationVersion can advance asynchronously after a delivery write;
	// Import must still compare the stable identity, region and delivery fields.
	importStep := func() resource.TestStep {
		return resource.TestStep{
			ResourceName:            dataStorageTestResourceId,
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"configuration_version"},
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAliCloudThreatDetectionDataStorageDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionDataStorageMultiAccountConfig(current, baseline),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataStorageTestResourceId, "multi_account_delivery_enabled", strconv.FormatBool(baseline)),
					resource.TestCheckResourceAttrSet(dataStorageTestResourceId, "configuration_version"),
					resource.TestCheckResourceAttrSet(dataStorageTestResourceId, "target_project"),
					testAccCaptureDataStorageRegion,
					testAccCheckDataStorageMultiAccount(baseline),
				),
			},
			importStep(),
			{
				Config: testAccAliCloudThreatDetectionDataStorageMultiAccountConfig(current, target),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataStorageTestResourceId, "multi_account_delivery_enabled", strconv.FormatBool(target)),
					resource.TestCheckResourceAttrSet(dataStorageTestResourceId, "configuration_version"),
					resource.TestCheckResourceAttrSet(dataStorageTestResourceId, "target_project"),
					testAccCheckDataStorageMultiAccount(target),
				),
			},
			importStep(),
			{
				Config: testAccAliCloudThreatDetectionDataStorageMultiAccountConfig(current, baseline),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataStorageTestResourceId, "multi_account_delivery_enabled", strconv.FormatBool(baseline)),
					resource.TestCheckResourceAttrSet(dataStorageTestResourceId, "configuration_version"),
					resource.TestCheckResourceAttrSet(dataStorageTestResourceId, "target_project"),
					testAccCaptureDataStorageRegion,
					testAccCheckDataStorageMultiAccount(baseline),
				),
			},
			importStep(),
			{
				Config: testAccAliCloudThreatDetectionDataStorageRegionConfig(current),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataStorageTestResourceId, "multi_account_delivery_enabled", strconv.FormatBool(baseline)),
					resource.TestCheckResourceAttrSet(dataStorageTestResourceId, "configuration_version"),
					resource.TestCheckResourceAttrSet(dataStorageTestResourceId, "target_project"),
					testAccCaptureDataStorageRegion,
					testAccCheckDataStorageMultiAccount(baseline),
				),
			},
			importStep(),
		},
	})
	mainCompleted = !t.Failed()
}

// The service requires the storage region change and the multi-account delivery
// change to be submitted separately, so a plan that changes both must fail
// before any write.
func TestAccAliCloudThreatDetectionDataStorage_mutualExclusion(t *testing.T) {
	dataStorageTestRegion = ""
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	testAccDataStorageLockSingleton(t)
	current, err := testAccDataStorageReadRegion()
	if err != nil {
		t.Fatalf("reading the current log storage configuration: %s", err)
	}
	if current == "" {
		t.Skip("The account has no log storage configuration to update")
	}
	settings, err := testAccDataStorageReadSettings()
	if err != nil {
		t.Fatalf("reading the multi-account delivery settings: %s", err)
	}
	if !settings.Available || !settings.HasEnabled {
		t.Skip("The account does not expose the multi-account delivery settings")
	}
	alternative := "cn-hangzhou"
	if current == alternative {
		alternative = "cn-shanghai"
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAliCloudThreatDetectionDataStorageDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionDataStorageMultiAccountConfig(current, settings.Enabled),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataStorageTestResourceId, "multi_account_delivery_enabled", strconv.FormatBool(settings.Enabled)),
					testAccCaptureDataStorageRegion,
				),
			},
			{
				ResourceName:      dataStorageTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:      testAccAliCloudThreatDetectionDataStorageMultiAccountConfig(alternative, !settings.Enabled),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`cannot change data_storage_region_id together with\s+multi_account_delivery_enabled`),
			},
		},
	})
}

// The legacy global delivery switch is not supported by the V2 API, so it is
// read-only: configuring it is rejected before any write.
func TestAccAliCloudThreatDetectionDataStorage_deliveryStatusReadOnly(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccAliCloudThreatDetectionDataStorageDeliveryStatusConfig,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("delivery_status"),
			},
		},
	})
}

func testAccDataStorageLockSingleton(t *testing.T) {
	t.Helper()
	file, err := os.OpenFile("/tmp/alicloud-threat-detection-data-storage.lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatalf("opening the DataStorage singleton lock: %s", err)
	}
	startedWaiting := time.Now()
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX); err != nil {
		file.Close()
		t.Fatalf("locking the DataStorage singleton: %s", err)
	}
	t.Logf("DataStorage singleton lock acquired at %s after %s", time.Now().UTC().Format(time.RFC3339Nano), time.Since(startedWaiting))
	t.Cleanup(func() {
		if err := syscall.Flock(int(file.Fd()), syscall.LOCK_UN); err != nil {
			t.Errorf("unlocking the DataStorage singleton: %s", err)
		}
		if err := file.Close(); err != nil {
			t.Errorf("closing the DataStorage singleton lock: %s", err)
		}
		t.Logf("DataStorage singleton lock released at %s", time.Now().UTC().Format(time.RFC3339Nano))
	})
}

func testAccCaptureDataStorageRegion(s *terraform.State) error {
	rs, ok := s.RootModule().Resources[dataStorageTestResourceId]
	if !ok {
		return fmt.Errorf("ThreatDetection Data Storage %s is missing from the state", dataStorageTestResourceId)
	}
	region := rs.Primary.Attributes["data_storage_region_id"]
	if strings.TrimSpace(region) == "" {
		return fmt.Errorf("ThreatDetection Data Storage %s has an empty data_storage_region_id in the state", dataStorageTestResourceId)
	}
	dataStorageTestRegion = region
	return nil
}

func testAccCheckDataStorageMultiAccount(want bool) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		settings, err := testAccDataStorageReadSettings()
		if err != nil {
			return fmt.Errorf("reading the multi-account delivery settings after apply: %s", err)
		}
		if !settings.Available || !settings.HasEnabled {
			return fmt.Errorf("the multi-account delivery settings are not readable after apply")
		}
		if settings.Enabled != want {
			return fmt.Errorf("multi-account delivery is %t after apply, want %t", settings.Enabled, want)
		}
		return nil
	}
}

func testAccCheckAliCloudThreatDetectionDataStorageDestroy(s *terraform.State) error {
	// Destroy only removes the resource from the Terraform state because the
	// service has no delete operation, so the cloud configuration must keep the
	// managed region. The post-destroy state is not inspected here: the test
	// framework passes the last applied state, not an empty one.
	region, err := testAccDataStorageReadRegion()
	if err != nil {
		return fmt.Errorf("reading the log storage configuration after destroy: %s", err)
	}
	if strings.TrimSpace(region) == "" {
		return fmt.Errorf("the log storage configuration disappeared after destroy; destroy must only remove the Terraform state")
	}
	if dataStorageTestRegion != "" && region != dataStorageTestRegion {
		return fmt.Errorf("the log storage region after destroy is %q, but the managed region was %q; destroy must leave the configuration untouched", region, dataStorageTestRegion)
	}
	return nil
}

func testAccDataStorageClient() (*client.AliyunClient, error) {
	if os.Getenv("ALICLOUD_ACCESS_KEY") == "" || os.Getenv("ALICLOUD_SECRET_KEY") == "" {
		return nil, fmt.Errorf("ALICLOUD_ACCESS_KEY and ALICLOUD_SECRET_KEY must be set for acceptance tests")
	}
	raw, err := threatdetectionTestClientForRegion("cn-hangzhou")
	if err != nil {
		return nil, fmt.Errorf("building the test client: %s", err)
	}
	client, ok := raw.(*client.AliyunClient)
	if !ok {
		return nil, fmt.Errorf("unexpected test client type %T", raw)
	}
	return client, nil
}

func testAccDataStorageEndpoint(client *client.AliyunClient) string {
	if client.IsInternationalAccount() {
		return "cloud-siem.ap-southeast-1.aliyuncs.com"
	}
	return "cloud-siem.cn-shanghai.aliyuncs.com"
}

// testAccDataStorageGetRaw reads the singleton with the shared read retry policy.
func testAccDataStorageGetRaw(client *client.AliyunClient) (map[string]interface{}, error) {
	return helper.RetryWithPolicy(context.Background(), 3*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithEndpoint("cloud-siem", "2024-12-12", "GetDataStorage", nil, map[string]interface{}{
			"RegionId": "cn-hangzhou",
			"Lang":     "zh",
		}, false, testAccDataStorageEndpoint(client))
	})
}

// testAccDataStorageUpdateRaw sends a restore write with the shared write retry
// policy instead of a bare request, so a transient error does not leave the
// account singleton in an unrestored value.
func testAccDataStorageUpdateRaw(client *client.AliyunClient, params map[string]interface{}) error {
	_, err := helper.RetryWithPolicy(context.Background(), 3*time.Minute, helper.DefaultWritePolicy().WithExtraRetryable(func(err error) bool {
		return err != nil && strings.Contains(err.Error(), "Another request is processing. Please try again later.")
	}), func() (map[string]interface{}, error) {
		return client.RpcPostWithEndpoint("cloud-siem", "2024-12-12", "UpdateDataStorage", nil, params, false, testAccDataStorageEndpoint(client))
	})
	return err
}

func testAccDataStorageReadRegion() (string, error) {
	client, err := testAccDataStorageClient()
	if err != nil {
		return "", err
	}
	response, err := testAccDataStorageGetRaw(client)
	if err != nil {
		return "", err
	}
	data, _ := response["Data"].(map[string]interface{})
	current, _ := data["DataStorageRegionId"].(string)
	return strings.TrimSpace(current), nil
}

func testAccDataStorageRestoreRegion(baseline, alternative string) error {
	return testAccDataStorageRestoreRegionWith(baseline, alternative, testAccDataStorageReadRegion, func() error {
		client, err := testAccDataStorageClient()
		if err != nil {
			return err
		}
		return testAccDataStorageUpdateRaw(client, map[string]interface{}{
			"RegionId":            "cn-hangzhou",
			"Lang":                "zh",
			"DataStorageRegionId": baseline,
		})
	}, 10*time.Minute, 10*time.Second)
}

func testAccDataStorageRestoreRegionWith(baseline, alternative string, read func() (string, error), restore func() error, timeout, interval time.Duration) error {
	current, err := read()
	if err != nil {
		return err
	}
	if current != baseline && current != alternative {
		return fmt.Errorf("the current storage region is %q, which is neither the baseline %q nor the test target %q; refusing to overwrite it", current, baseline, alternative)
	}
	// Always restore the baseline: a failed apply may have an accepted target write
	// still in flight even while the first cleanup read returns the baseline.
	if err := restore(); err != nil {
		return err
	}
	deadline := time.Now().Add(timeout)
	last := current
	for {
		current, err = read()
		if err != nil {
			return err
		}
		last = current
		if current == baseline {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the storage region did not become %q within %s (last observed %q)", baseline, timeout, last)
		}
		time.Sleep(interval)
	}
}

type dataStorageTestSettings struct {
	Available                   bool
	HasEnabled                  bool
	Enabled                     bool
	PrerequisiteEnabled         bool
	CanConfigure                bool
	ConfigurationVersion        int64
	HasConfigurationVersion     bool
	TargetProject               string
	TargetRegion                string
	DataStorageRegionId         string
	DataStorageRegionPermission string
}

func testAccDataStorageReadSettings() (dataStorageTestSettings, error) {
	client, err := testAccDataStorageClient()
	if err != nil {
		return dataStorageTestSettings{}, err
	}
	response, err := testAccDataStorageGetRaw(client)
	if err != nil {
		return dataStorageTestSettings{}, err
	}
	data, _ := response["Data"].(map[string]interface{})
	settings := dataStorageTestSettings{}
	settings.DataStorageRegionId, _ = data["DataStorageRegionId"].(string)
	settings.DataStorageRegionPermission, _ = data["DataStorageRegionPermission"].(string)
	block, ok := data["DeliverySettings"].(map[string]interface{})
	if !ok {
		return settings, nil
	}
	settings.Available = true
	settings.Enabled, settings.HasEnabled = block["Enabled"].(bool)
	settings.PrerequisiteEnabled, _ = block["PrerequisiteEnabled"].(bool)
	settings.CanConfigure, _ = block["CanConfigure"].(bool)
	switch value := block["ConfigurationVersion"].(type) {
	case float64:
		settings.ConfigurationVersion = int64(value)
		settings.HasConfigurationVersion = true
	case int64:
		settings.ConfigurationVersion = value
		settings.HasConfigurationVersion = true
	case int:
		settings.ConfigurationVersion = int64(value)
		settings.HasConfigurationVersion = true
	case json.Number:
		if parsed, err := value.Int64(); err == nil {
			settings.ConfigurationVersion = parsed
			settings.HasConfigurationVersion = true
		}
	case string:
		if parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64); err == nil {
			settings.ConfigurationVersion = parsed
			settings.HasConfigurationVersion = true
		}
	}
	settings.TargetProject, _ = block["TargetProject"].(string)
	settings.TargetRegion, _ = block["TargetRegion"].(string)
	return settings, nil
}

func testAccDataStorageRestoreMultiAccount(want bool) error {
	client, err := testAccDataStorageClient()
	if err != nil {
		return err
	}
	return testAccDataStorageRestoreMultiAccountWith(want, testAccDataStorageReadSettings, func(current dataStorageTestSettings) error {
		return testAccDataStorageUpdateRaw(client, map[string]interface{}{
			"RegionId":                    "cn-hangzhou",
			"Lang":                        "zh",
			"MultiAccountDeliveryEnabled": want,
			"ConfigurationVersion":        current.ConfigurationVersion,
			"TargetProject":               current.TargetProject,
		})
	}, 10*time.Minute, 10*time.Second)
}

func testAccDataStorageRestoreMultiAccountWith(want bool, read func() (dataStorageTestSettings, error), update func(dataStorageTestSettings) error, timeout, interval time.Duration) error {
	settings, err := read()
	if err != nil {
		return err
	}
	if !settings.Available || !settings.HasEnabled {
		return fmt.Errorf("the multi-account delivery settings are no longer readable")
	}
	// Always restore the baseline: a failed apply may have an accepted target write
	// still in flight even while the first cleanup read returns the baseline.
	if err = update(settings); err != nil {
		invalidVersion := strings.Contains(err.Error(), "InvalidParameter") &&
			(strings.Contains(err.Error(), "ConfigurationVersion") || strings.Contains(err.Error(), "version_current"))
		if !strings.Contains(err.Error(), "OperationDenied.CentralizedDeliveryConfigChanged") &&
			!strings.Contains(err.Error(), "Configuration or target project changed. Reload before saving.") &&
			!invalidVersion {
			return err
		}
		settings, err = read()
		if err != nil {
			return err
		}
		if err = update(settings); err != nil {
			return err
		}
	}
	deadline := time.Now().Add(timeout)
	last := settings.Enabled
	for {
		current, readErr := read()
		if readErr != nil {
			return readErr
		}
		if current.HasEnabled {
			last = current.Enabled
			if last == want {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("multi_account_delivery_enabled did not become %t within %s (last observed %t)", want, timeout, last)
		}
		time.Sleep(interval)
	}
}

func TestUnitThreatDetectionDataStorageRestoreRegionAfterLateTarget(t *testing.T) {
	values := []string{"cn-hangzhou", "cn-shanghai", "cn-hangzhou"}
	reads := 0
	restores := 0
	err := testAccDataStorageRestoreRegionWith("cn-hangzhou", "cn-shanghai", func() (string, error) {
		value := values[reads]
		if reads < len(values)-1 {
			reads++
		}
		return value, nil
	}, func() error {
		restores++
		return nil
	}, 100*time.Millisecond, time.Millisecond)
	if err != nil {
		t.Fatalf("restoring after a late target write: %v", err)
	}
	if restores != 1 || reads != 2 {
		t.Fatalf("restores=%d reads=%d, want one restore and a final baseline read after the late target", restores, reads)
	}
}

func TestUnitThreatDetectionDataStorageRestoreMultiAccountAfterLateTarget(t *testing.T) {
	values := []bool{false, true, false}
	reads := 0
	updates := 0
	err := testAccDataStorageRestoreMultiAccountWith(false, func() (dataStorageTestSettings, error) {
		value := values[reads]
		if reads < len(values)-1 {
			reads++
		}
		return dataStorageTestSettings{Available: true, HasEnabled: true, Enabled: value}, nil
	}, func(dataStorageTestSettings) error {
		updates++
		return nil
	}, 100*time.Millisecond, time.Millisecond)
	if err != nil {
		t.Fatalf("restoring after a late target write: %v", err)
	}
	if updates != 1 || reads != 2 {
		t.Fatalf("updates=%d reads=%d, want one restore and a final baseline read after the late target", updates, reads)
	}
}

func TestUnitThreatDetectionDataStorageRestoreMultiAccountRefreshesInvalidParameter(t *testing.T) {
	reads := 0
	versions := make([]int64, 0, 2)
	err := testAccDataStorageRestoreMultiAccountWith(true, func() (dataStorageTestSettings, error) {
		reads++
		version := int64(42)
		enabled := reads >= 3
		if reads == 1 {
			version = 41
		}
		return dataStorageTestSettings{
			Available: true, HasEnabled: true, Enabled: enabled,
			HasConfigurationVersion: true, ConfigurationVersion: version,
			TargetProject: "project-after-refresh",
		}, nil
	}, func(settings dataStorageTestSettings) error {
		versions = append(versions, settings.ConfigurationVersion)
		if len(versions) == 1 {
			return fmt.Errorf("InvalidParameter: ConfigurationVersion does not match version_current")
		}
		return nil
	}, 100*time.Millisecond, time.Millisecond)
	if err != nil {
		t.Fatalf("restoring after InvalidParameter version conflict: %v", err)
	}
	if reads != 3 || len(versions) != 2 || versions[0] != 41 || versions[1] != 42 {
		t.Fatalf("restore reads=%d versions=%v, want three reads and refreshed versions [41 42]", reads, versions)
	}
}

func testAccAliCloudThreatDetectionDataStorageMultiAccountConfig(region string, enabled bool) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_threat_detection_data_storage" "default" {
  data_storage_region_id          = %q
  multi_account_delivery_enabled  = %t
}
`, region, enabled)
}

const testAccAliCloudThreatDetectionDataStorageDeliveryStatusConfig = `
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_threat_detection_data_storage" "default" {
  data_storage_region_id = "cn-hangzhou"
  delivery_status        = "disable"
}
`

func testAccAliCloudThreatDetectionDataStorageRegionConfig(region string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_threat_detection_data_storage" "default" {
  data_storage_region_id = %q
}
`, region)
}

const testAccAliCloudThreatDetectionDataStorageConfig = `
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_threat_detection_data_storages" "default" {}

resource "alicloud_threat_detection_data_storage" "default" {
  data_storage_region_id = data.alicloud_threat_detection_data_storages.default.data_storages[0].data_storage_region_id
}
`
