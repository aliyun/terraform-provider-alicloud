package threatdetection_test

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// incidentInvestigationTestRegion is the China mainland management center that
// cloud-siem 2024-12-12 accepts as RegionId.
const (
	incidentInvestigationTestRegion       = "cn-hangzhou"
	incidentInvestigationNotFoundUuid     = "00000000-0000-0000-0000-000000000000"
	incidentInvestigationIgnoredDisplayId = "configured-display-id-ignored"
)

// incidentInvestigationFixture retains the report identity and the raw object
// returned by the public API so the acceptance assertions compare against the
// expected report instead of only checking non-empty values.
type incidentInvestigationFixture struct {
	IncidentUuid            string
	IncidentInvestigationId string
	DisplayId               string
	Object                  map[string]interface{}
	AccountId               string
}

// incidentInvestigationTestClient builds a client from the acceptance-test
// environment so a candidate incident can be discovered before the config runs.
// The investigation API is read-only, so this only lists incidents and their
// reports.
func incidentInvestigationTestClient(t *testing.T) *tfclient.AliyunClient {
	t.Helper()
	accessKey := os.Getenv("ALICLOUD_ACCESS_KEY")
	secretKey := os.Getenv("ALICLOUD_SECRET_KEY")
	if accessKey == "" || secretKey == "" {
		t.Fatal("ALICLOUD_ACCESS_KEY and ALICLOUD_SECRET_KEY must be set for acceptance tests")
	}
	securityToken := os.Getenv("ALICLOUD_SECURITY_TOKEN")

	credentialConfig := new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId(accessKey).
		SetAccessKeySecret(secretKey)
	if securityToken != "" {
		credentialConfig.SetType("sts").SetSecurityToken(securityToken)
	}
	credential, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		t.Fatalf("building credential: %s", err)
	}

	conf := config.Config{
		Region:      config.Region(incidentInvestigationTestRegion),
		RegionId:    incidentInvestigationTestRegion,
		AccessKey:   accessKey,
		SecretKey:   secretKey,
		Protocol:    "HTTPS",
		Endpoints:   new(sync.Map),
		SignVersion: new(sync.Map),
		Credential:  credential,
	}
	if securityToken != "" {
		conf.SecurityToken = securityToken
	}
	client, err := tfclient.NewClient(&conf)
	if err != nil {
		t.Fatalf("building client: %s", err)
	}
	return client
}

// discoverIncidentInvestigationFixture returns an incident that already has an
// AI investigation report with both a report ID and a display ID in the
// acceptance-test account, together with the raw report object and the current
// account ID. The report is account data, not a resource this data source
// creates, so the fixture is discovered through the public read APIs instead of
// being hard coded.
func discoverIncidentInvestigationFixture(t *testing.T, client *tfclient.AliyunClient) incidentInvestigationFixture {
	t.Helper()
	listResponse, err := client.RpcPost("cloud-siem", "2024-12-12", "ListIncidents", nil, map[string]interface{}{
		"RegionId":   incidentInvestigationTestRegion,
		"Lang":       "zh",
		"PageNumber": 1,
		"PageSize":   20,
	}, false)
	if err != nil {
		t.Fatalf("listing incidents: %s", err)
	}

	incidents, _ := listResponse["Incidents"].([]interface{})
	for _, raw := range incidents {
		incident, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		uuid, _ := incident["IncidentUuid"].(string)
		if uuid == "" {
			continue
		}
		investigation, err := client.RpcPost("cloud-siem", "2024-12-12", "GetIncidentInvestigation", nil, map[string]interface{}{
			"RegionId":     incidentInvestigationTestRegion,
			"Lang":         "zh",
			"IncidentUuid": uuid,
		}, false)
		if err != nil {
			continue
		}
		object, ok := investigation["IncidentInvestigation"].(map[string]interface{})
		if !ok {
			continue
		}
		reportId, _ := object["IncidentInvestigationId"].(string)
		displayId, _ := object["IncidentInvestigationDisplayId"].(string)
		if reportId == "" || displayId == "" {
			continue
		}
		accountId, err := client.AccountId()
		if err != nil {
			t.Fatalf("resolving the current account ID: %s", err)
		}
		return incidentInvestigationFixture{
			IncidentUuid:            uuid,
			IncidentInvestigationId: reportId,
			DisplayId:               displayId,
			Object:                  object,
			AccountId:               accountId,
		}
	}

	t.Fatalf("no incident with an available AI investigation (report ID and display ID) was found in %s; the acceptance-test account needs a test-data prerequisite", incidentInvestigationTestRegion)
	return incidentInvestigationFixture{}
}

func incidentInvestigationFixtureString(object map[string]interface{}, key string) (string, bool) {
	value, ok := object[key]
	if !ok || value == nil {
		return "", false
	}
	if s, ok := value.(string); ok {
		return s, true
	}
	if raw, err := json.Marshal(value); err == nil {
		return string(raw), true
	}
	return fmt.Sprint(value), true
}

func incidentInvestigationFixtureInt64(object map[string]interface{}, key string) (int64, bool) {
	value, ok := object[key]
	if !ok || value == nil {
		return 0, false
	}
	switch v := value.(type) {
	case float64:
		return int64(v), true
	case float32:
		return int64(v), true
	case int:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		parsed, err := strconv.ParseInt(fmt.Sprint(v), 10, 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	}
}

// incidentInvestigationCheckEmptyAttr accepts either an absent attribute or an
// empty value, because both represent an output the API contract allows to be
// empty.
func incidentInvestigationCheckEmptyAttr(name, key string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		is, err := primaryInstanceState(s, name)
		if err != nil {
			return err
		}
		if value, ok := is.Attributes[key]; ok && value != "" {
			return fmt.Errorf("%s: attribute %q = %q, expected empty", name, key, value)
		}
		return nil
	}
}

func primaryInstanceState(s *terraform.State, name string) (*terraform.InstanceState, error) {
	rs, ok := s.RootModule().Resources[name]
	if !ok {
		return nil, fmt.Errorf("%s: resource not found in state", name)
	}
	if rs.Primary == nil {
		return nil, fmt.Errorf("%s: resource has no primary instance", name)
	}
	return rs.Primary, nil
}

var incidentInvestigationStringFields = []struct {
	attr string
	api  string
}{
	{"incident_investigation_alert_name", "IncidentInvestigationAlertName"},
	{"incident_investigation_status", "IncidentInvestigationStatus"},
	{"incident_investigation_summary", "IncidentInvestigationSummary"},
	{"incident_investigation_conclusion", "IncidentInvestigationConclusion"},
	{"incident_investigation_report", "IncidentInvestigationReport"},
	{"incident_investigation_output", "IncidentInvestigationOutput"},
}

var incidentInvestigationIntFields = []struct {
	attr string
	api  string
}{
	{"incident_investigation_start_time", "IncidentInvestigationStartTime"},
	{"incident_investigation_end_time", "IncidentInvestigationEndTime"},
}

// incidentInvestigationIdentityChecks asserts the returned report identity:
// id equals the independently discovered report ID, the report ID selector
// holds the same value, and id equals incident_investigation_id in state.
func incidentInvestigationIdentityChecks(prefix string, fixture incidentInvestigationFixture) []resource.TestCheckFunc {
	return []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(prefix, "id", fixture.IncidentInvestigationId),
		resource.TestCheckResourceAttr(prefix, "incident_investigation_id", fixture.IncidentInvestigationId),
		resource.TestCheckResourceAttr(prefix, "incident_investigation_display_id", fixture.DisplayId),
		resource.TestCheckResourceAttrPair(prefix, "id", prefix, "incident_investigation_id"),
	}
}

// incidentInvestigationReportChecks asserts every returned output against the
// independently discovered report object. Nullable outputs are only checked as
// non-empty when the fixture report actually carries a value.
func incidentInvestigationReportChecks(prefix string, object map[string]interface{}) []resource.TestCheckFunc {
	checks := make([]resource.TestCheckFunc, 0, len(incidentInvestigationStringFields)+len(incidentInvestigationIntFields))
	for _, field := range incidentInvestigationStringFields {
		if value, ok := incidentInvestigationFixtureString(object, field.api); ok && value != "" {
			checks = append(checks, resource.TestCheckResourceAttr(prefix, field.attr, value))
		} else {
			checks = append(checks, incidentInvestigationCheckEmptyAttr(prefix, field.attr))
		}
	}
	for _, field := range incidentInvestigationIntFields {
		if value, ok := incidentInvestigationFixtureInt64(object, field.api); ok {
			checks = append(checks, resource.TestCheckResourceAttr(prefix, field.attr, strconv.FormatInt(value, 10)))
		} else {
			checks = append(checks, incidentInvestigationCheckEmptyAttr(prefix, field.attr))
		}
	}
	return checks
}

func TestAccAliCloudThreatDetectionIncidentInvestigationDataSource_basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	client := incidentInvestigationTestClient(t)
	fixture := discoverIncidentInvestigationFixture(t, client)

	defaultName := "data.alicloud_threat_detection_incident_investigation.default"
	defaultChecks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(defaultName, "incident_uuid", fixture.IncidentUuid),
		resource.TestCheckResourceAttr(defaultName, "lang", "zh"),
		resource.TestCheckResourceAttr(defaultName, "region_id", incidentInvestigationTestRegion),
	}
	defaultChecks = append(defaultChecks, incidentInvestigationIdentityChecks(defaultName, fixture)...)
	defaultChecks = append(defaultChecks, incidentInvestigationReportChecks(defaultName, fixture.Object)...)

	byIdName := "data.alicloud_threat_detection_incident_investigation.by_id"
	byDisplayIdName := "data.alicloud_threat_detection_incident_investigation.by_display_id"
	byIdAndDisplayName := "data.alicloud_threat_detection_incident_investigation.by_id_and_display"
	explicitRegionName := "data.alicloud_threat_detection_incident_investigation.explicit_region"

	selectorChecks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(byIdName, "lang", "en"),
		resource.TestCheckResourceAttr(byDisplayIdName, "lang", "zh"),
		resource.TestCheckResourceAttr(explicitRegionName, "region_id", incidentInvestigationTestRegion),
		resource.TestCheckResourceAttr(explicitRegionName, "lang", "zh"),
		// The report ID takes precedence; the configured display ID is ignored by
		// the API but must be preserved in state instead of being overwritten.
		resource.TestCheckResourceAttr(byIdAndDisplayName, "id", fixture.IncidentInvestigationId),
		resource.TestCheckResourceAttr(byIdAndDisplayName, "incident_investigation_id", fixture.IncidentInvestigationId),
		resource.TestCheckResourceAttr(byIdAndDisplayName, "incident_investigation_display_id", incidentInvestigationIgnoredDisplayId),
		resource.TestCheckResourceAttrPair(byIdAndDisplayName, "id", byIdAndDisplayName, "incident_investigation_id"),
	}
	selectorChecks = append(selectorChecks, incidentInvestigationIdentityChecks(byIdName, fixture)...)
	selectorChecks = append(selectorChecks, incidentInvestigationIdentityChecks(byDisplayIdName, fixture)...)
	selectorChecks = append(selectorChecks, resource.TestCheckResourceAttr(explicitRegionName, "id", fixture.IncidentInvestigationId))
	selectorChecks = append(selectorChecks, resource.TestCheckResourceAttr(explicitRegionName, "incident_investigation_id", fixture.IncidentInvestigationId))
	selectorChecks = append(selectorChecks, resource.TestCheckResourceAttr(explicitRegionName, "incident_investigation_display_id", fixture.DisplayId))
	selectorChecks = append(selectorChecks, resource.TestCheckResourceAttrPair(explicitRegionName, "id", explicitRegionName, "incident_investigation_id"))
	if status, ok := incidentInvestigationFixtureString(fixture.Object, "IncidentInvestigationStatus"); ok && status != "" {
		selectorChecks = append(selectorChecks, resource.TestCheckResourceAttr(byIdName, "incident_investigation_status", status))
		selectorChecks = append(selectorChecks, resource.TestCheckResourceAttr(byDisplayIdName, "incident_investigation_status", status))
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccIncidentInvestigationConfig(fixture.IncidentUuid),
				Check:  resource.ComposeTestCheckFunc(defaultChecks...),
			},
			{
				// Query by report ID and display ID (with lang = "en"), by both
				// selectors together, and with an explicit region_id.
				Config: testAccIncidentInvestigationConfigWithSelectors(fixture),
				Check:  resource.ComposeTestCheckFunc(selectorChecks...),
			},
			{
				// A valid but non-existent incident returns an empty investigation without failing.
				Config: testAccIncidentInvestigationConfigNotFound(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_incident_investigation.not_found", "id",
						incidentInvestigationNotFoundUuid),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_incident_investigation.not_found", "incident_uuid",
						incidentInvestigationNotFoundUuid),
					resource.TestCheckNoResourceAttr("data.alicloud_threat_detection_incident_investigation.not_found", "incident_investigation_status"),
					resource.TestCheckNoResourceAttr("data.alicloud_threat_detection_incident_investigation.not_found", "incident_investigation_id"),
				),
			},
			{
				// The shared acceptance-test account has no member account with an
				// active ThreatDetection order to switch to. Passing a real account
				// ID as role_for still proves the parameter reaches the public API
				// and that the API permission error is surfaced instead of swallowed.
				Config:      testAccIncidentInvestigationConfigRoleFor(fixture.IncidentUuid, fixture.AccountId),
				ExpectError: regexp.MustCompile(`The operation is forbidden as no permission`),
			},
			{
				// An explicit empty selector is rejected at plan time instead of
				// being silently treated as omitted and overwritten by the response.
				Config:      testAccIncidentInvestigationConfigEmptySelector(fixture.IncidentUuid, "incident_investigation_id"),
				ExpectError: regexp.MustCompile(`string length must be at least 1`),
			},
			{
				Config:      testAccIncidentInvestigationConfigEmptySelector(fixture.IncidentUuid, "incident_investigation_display_id"),
				ExpectError: regexp.MustCompile(`string length must be at least 1`),
			},
			{
				// Restore a valid configuration so the post-test destroy validates a
				// valid plan instead of the rejected empty-selector configuration.
				Config: testAccIncidentInvestigationConfig(fixture.IncidentUuid),
				Check:  resource.ComposeTestCheckFunc(defaultChecks...),
			},
		},
	})
}

func testAccIncidentInvestigationConfig(incidentUuid string) string {
	return fmt.Sprintf(`
data "alicloud_threat_detection_incident_investigation" "default" {
  incident_uuid = %q
}
`, incidentUuid)
}

func testAccIncidentInvestigationConfigWithSelectors(fixture incidentInvestigationFixture) string {
	return fmt.Sprintf(`
data "alicloud_threat_detection_incident_investigation" "default" {
  incident_uuid = %q
}

data "alicloud_threat_detection_incident_investigation" "by_id" {
  incident_uuid             = %q
  incident_investigation_id = data.alicloud_threat_detection_incident_investigation.default.incident_investigation_id
  lang                      = "en"
}

data "alicloud_threat_detection_incident_investigation" "by_display_id" {
  incident_uuid                     = %q
  incident_investigation_display_id = data.alicloud_threat_detection_incident_investigation.default.incident_investigation_display_id
}

data "alicloud_threat_detection_incident_investigation" "by_id_and_display" {
  incident_uuid                     = %q
  incident_investigation_id         = data.alicloud_threat_detection_incident_investigation.default.incident_investigation_id
  incident_investigation_display_id = %q
}

data "alicloud_threat_detection_incident_investigation" "explicit_region" {
  incident_uuid = %q
  region_id     = %q
}
`, fixture.IncidentUuid, fixture.IncidentUuid, fixture.IncidentUuid, fixture.IncidentUuid, incidentInvestigationIgnoredDisplayId,
		fixture.IncidentUuid, incidentInvestigationTestRegion)
}

func testAccIncidentInvestigationConfigNotFound() string {
	return fmt.Sprintf(`
data "alicloud_threat_detection_incident_investigation" "not_found" {
  incident_uuid = %q
}
`, incidentInvestigationNotFoundUuid)
}

func testAccIncidentInvestigationConfigRoleFor(incidentUuid, accountId string) string {
	return fmt.Sprintf(`
data "alicloud_threat_detection_incident_investigation" "role_view" {
  incident_uuid = %q
  role_for      = %s
  region_id     = %q
}
`, incidentUuid, accountId, incidentInvestigationTestRegion)
}

func testAccIncidentInvestigationConfigEmptySelector(incidentUuid, selector string) string {
	return fmt.Sprintf(`
data "alicloud_threat_detection_incident_investigation" "invalid" {
  incident_uuid = %q
  %s = ""
}
`, incidentUuid, selector)
}
