package epg_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/epg"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const egressProxyGatewayResourceId = "alicloud_epg_egress_proxy_gateway.default"

const egressProxyGatewaysDataSourceId = "data.alicloud_epg_egress_proxy_gateways.default"

var epgGatewayZoneIDs []string

func requireEpgGatewayZones(t *testing.T) []string {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	if len(epgGatewayZoneIDs) == 2 {
		return epgGatewayZoneIDs
	}
	apiClient, err := epgTestClient("cn-hangzhou")
	if err != nil {
		t.Fatalf("building the EPG zone client: %s", err)
	}
	response, err := apiClient.RpcPost("EPG", "2026-07-15", "DescribeZones", nil, map[string]interface{}{}, false)
	if err != nil {
		t.Fatalf("describing EPG zones: %s", err)
	}
	rawZones, ok := response["Zones"].([]interface{})
	if !ok {
		t.Fatalf("EPG DescribeZones returned %T for Zones", response["Zones"])
	}
	zones := make([]string, 0, len(rawZones))
	for _, raw := range rawZones {
		zone, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if id, ok := zone["ZoneId"].(string); ok && id != "" {
			zones = append(zones, id)
		}
	}
	sort.Strings(zones)
	if len(zones) < 2 {
		t.Fatalf("EPG exposes zones %v, want at least two", zones)
	}
	epgGatewayZoneIDs = zones[:2]
	return epgGatewayZoneIDs
}

const (
	egressProxyGatewayPrivateCaEnv   = "TF_VAR_epg_private_ca_certificate_id"
	egressProxyGatewayDefaultPoolEnv = "TF_VAR_epg_default_pool_id"
)

var epgPrivateCaCertificateID string

// EPG only accepts an issued, unexpired private CA certificate with a supported
// key algorithm from the account's CAS PCA inventory; CAS refuses to issue one
// without a purchased PCA instance, so the test selects an existing certificate.
func requireEpgPrivateCaCertificate(t *testing.T) string {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	if epgPrivateCaCertificateID != "" {
		return epgPrivateCaCertificateID
	}
	apiClient, err := epgTestClient("cn-hangzhou")
	if err != nil {
		t.Fatalf("building the CAS certificate client: %s", err)
	}
	fallback := ""
	for page := 1; page <= 20; page++ {
		response, err := apiClient.RpcPost("cas", "2020-06-30", "DescribePcaAndExternalCACertificateList", nil, map[string]interface{}{
			"CurrentPage": page,
			"ShowSize":    50,
		}, false)
		if err != nil {
			t.Fatalf("listing private CA certificates for the TLS interception fixture: %s", err)
		}
		rawCertificates, ok := response["CertificateList"].([]interface{})
		if !ok {
			t.Fatalf("DescribePcaAndExternalCACertificateList returned %T for CertificateList", response["CertificateList"])
		}
		if len(rawCertificates) == 0 {
			break
		}
		for _, raw := range rawCertificates {
			certificate, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			identifier, _ := certificate["Identifier"].(string)
			status, _ := certificate["Status"].(string)
			if identifier == "" || status != "ISSUE" || !epgSupportedPrivateCaCertificate(certificate) {
				continue
			}
			if certificateType, _ := certificate["CertificateType"].(string); certificateType == "ROOT" {
				epgPrivateCaCertificateID = identifier
				return identifier
			}
			if fallback == "" {
				fallback = identifier
			}
		}
		totalCount, _ := response["TotalCount"].(float64)
		if float64(page*50) >= totalCount {
			break
		}
	}
	if fallback != "" {
		epgPrivateCaCertificateID = fallback
		return fallback
	}
	t.Fatalf("no issued private CA certificate with an EPG-supported key algorithm is available in the test account; EPG rejects RSA_1024 certificates and CAS warehouse certificates")
	return ""
}

func epgSupportedPrivateCaCertificate(certificate map[string]interface{}) bool {
	now := time.Now().UnixMilli()
	beforeDate, ok := epgCertificateEpochMillis(certificate["BeforeDate"])
	if !ok || beforeDate > now {
		return false
	}
	afterDate, ok := epgCertificateEpochMillis(certificate["AfterDate"])
	if !ok || afterDate <= now {
		return false
	}
	algorithm, _ := certificate["Algorithm"].(string)
	keySize, _ := epgCertificateEpochMillis(certificate["KeySize"])
	switch strings.ToUpper(algorithm) {
	case "RSA":
		return keySize >= 2048
	case "ECC", "ECDSA", "SM2":
		return true
	default:
		return false
	}
}

func epgCertificateEpochMillis(value interface{}) (int64, bool) {
	text := strings.TrimSpace(fmt.Sprint(value))
	number, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, false
	}
	return int64(number), true
}

func createEgressProxyIpPoolForTest(t *testing.T, apiClient *tfclient.AliyunClient, gatewayID, name string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	gateway, err := epgTestRpc(ctx, apiClient, "GetEgressProxyGatewayAttribute", map[string]interface{}{"EgressProxyGatewayId": gatewayID})
	if err != nil {
		t.Fatalf("reading gateway %s before creating the default ip pool: %s", gatewayID, err)
	}
	rawZones, ok := gateway["ZoneMappings"].([]interface{})
	if !ok {
		t.Fatalf("GetEgressProxyGatewayAttribute returned %T for ZoneMappings", gateway["ZoneMappings"])
	}
	zoneMappings := make([]map[string]interface{}, 0, len(rawZones))
	for _, raw := range rawZones {
		mapping, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		zoneID, _ := mapping["ZoneId"].(string)
		vswitchID, _ := mapping["VSwitchId"].(string)
		if zoneID == "" || vswitchID == "" {
			continue
		}
		zoneMappings = append(zoneMappings, map[string]interface{}{
			"ZoneId":    zoneID,
			"VSwitchId": vswitchID,
			"IpCount":   1,
		})
	}
	if len(zoneMappings) == 0 {
		t.Fatalf("gateway %s exposed no usable zone mappings for the default ip pool", gatewayID)
	}
	response, err := epgTestRpc(ctx, apiClient, "CreateEgressProxyIpPool", map[string]interface{}{
		"EgressProxyGatewayId":  gatewayID,
		"EgressProxyIpPoolName": name,
		"AddressType":           "Intranet",
		"ZoneMappings":          zoneMappings,
	})
	if err != nil {
		t.Fatalf("creating egress proxy ip pool %q for gateway %s: %s", name, gatewayID, err)
	}
	poolID, _ := response["EgressProxyIpPoolId"].(string)
	if poolID == "" {
		t.Fatalf("CreateEgressProxyIpPool returned no EgressProxyIpPoolId: %v", response)
	}
	t.Cleanup(func() {
		if err := deleteEgressProxyIpPoolAndWait(apiClient, poolID, 3*time.Minute); err != nil {
			t.Errorf("cleaning up the egress proxy ip pool %s: %s", poolID, err)
		}
	})
	deadline := time.Now().Add(3 * time.Minute)
	for {
		object, err := epgTestRpc(ctx, apiClient, "GetEgressProxyIpPoolAttribute", map[string]interface{}{"EgressProxyIpPoolId": poolID})
		if err == nil {
			if status, _ := object["Status"].(string); status == "Available" {
				return poolID
			}
		} else if !strings.Contains(err.Error(), "ResourceNotFound") {
			t.Fatalf("reading egress proxy ip pool %s: %s", poolID, err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("egress proxy ip pool %s did not become Available within the wait budget", poolID)
		}
		time.Sleep(3 * time.Second)
	}
}

func deleteEgressProxyIpPoolAndWait(apiClient *tfclient.AliyunClient, poolID string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		if _, err := epgTestRpc(ctx, apiClient, "DeleteEgressProxyIpPool", map[string]interface{}{"EgressProxyIpPoolId": poolID}); err != nil && !strings.Contains(err.Error(), "ResourceNotFound") {
			lastErr = err
		}
		if _, err := epgTestRpc(ctx, apiClient, "GetEgressProxyIpPoolAttribute", map[string]interface{}{"EgressProxyIpPoolId": poolID}); err != nil && strings.Contains(err.Error(), "ResourceNotFound") {
			return nil
		}
		time.Sleep(3 * time.Second)
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("egress proxy ip pool %s is still readable", poolID)
	}
	return fmt.Errorf("egress proxy ip pool %s was not deleted within %s: %v", poolID, timeout, lastErr)
}

func testAccEpgEgressProxyGatewayRemoteTLSCheck(expectedMode, expectedCertificate string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[egressProxyGatewayResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", egressProxyGatewayResourceId)
		}
		apiClient := acctest.Provider.Meta().(*tfclient.AliyunClient)
		object, err := apiClient.RpcPost("EPG", "2026-07-15", "GetEgressProxyGatewayAttribute", nil, map[string]interface{}{"EgressProxyGatewayId": rs.Primary.ID}, false)
		if err != nil {
			return fmt.Errorf("reading remote TLS interception of gateway %s: %s", rs.Primary.ID, err)
		}
		raw, ok := object["TlsInterceptProperties"].(map[string]interface{})
		if !ok {
			if expectedMode == "disable" && expectedCertificate == "" && object["TlsInterceptProperties"] == nil {
				return nil
			}
			return fmt.Errorf("remote TlsInterceptProperties of gateway %s is %T, not an object", rs.Primary.ID, object["TlsInterceptProperties"])
		}
		mode, _ := raw["TlsInterceptMode"].(string)
		if mode != expectedMode {
			return fmt.Errorf("remote TlsInterceptMode of gateway %s is %q, want %q", rs.Primary.ID, mode, expectedMode)
		}
		certificate, _ := raw["PrivateCaCertificateId"].(string)
		if certificate != expectedCertificate {
			return fmt.Errorf("remote PrivateCaCertificateId of gateway %s is %q, want %q", rs.Primary.ID, certificate, expectedCertificate)
		}
		return nil
	}
}

func testAccEpgEgressProxyGatewayDefaultPoolCheck(expected *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if expected == nil || *expected == "" {
			return fmt.Errorf("the expected default egress proxy ip pool id was not captured")
		}
		rs, ok := s.RootModule().Resources[egressProxyGatewayResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", egressProxyGatewayResourceId)
		}
		if got := rs.Primary.Attributes["default_egress_proxy_ip_pool_id"]; got != *expected {
			return fmt.Errorf("state default_egress_proxy_ip_pool_id of gateway %s is %q, want %q", rs.Primary.ID, got, *expected)
		}
		datasource, ok := s.RootModule().Resources[egressProxyGatewaysDataSourceId]
		if !ok {
			return fmt.Errorf("data source %s not found in state", egressProxyGatewaysDataSourceId)
		}
		if got := datasource.Primary.Attributes["gateways.0.default_egress_proxy_ip_pool_id"]; got != *expected {
			return fmt.Errorf("data source default_egress_proxy_ip_pool_id of gateway %s is %q, want %q", rs.Primary.ID, got, *expected)
		}
		apiClient := acctest.Provider.Meta().(*tfclient.AliyunClient)
		object, err := apiClient.RpcPost("EPG", "2026-07-15", "GetEgressProxyGatewayAttribute", nil, map[string]interface{}{"EgressProxyGatewayId": rs.Primary.ID}, false)
		if err != nil {
			return fmt.Errorf("reading remote default ip pool of gateway %s: %s", rs.Primary.ID, err)
		}
		if got, _ := object["DefaultEgressProxyIpPoolId"].(string); got != *expected {
			return fmt.Errorf("remote DefaultEgressProxyIpPoolId of gateway %s is %q, want %q", rs.Primary.ID, got, *expected)
		}
		return nil
	}
}

type egressProxyTestListener struct {
	port     int
	protocol string
}

func egressProxyGatewayListenerCheck(port int64, protocol string) knownvalue.Check {
	return knownvalue.ObjectExact(map[string]knownvalue.Check{
		"port":     knownvalue.Int64Exact(port),
		"protocol": knownvalue.StringExact(protocol),
	})
}

func egressProxyGatewayZoneMappingCheck() knownvalue.Check {
	return knownvalue.ObjectPartial(map[string]knownvalue.Check{
		"zone_id":    knownvalue.StringRegexp(regexp.MustCompile(`^cn-hangzhou-`)),
		"vswitch_id": knownvalue.StringRegexp(regexp.MustCompile(`^vsw-`)),
	})
}

func TestAccAliCloudEpgEgressProxyGateway_basic0(t *testing.T) {
	requireEpgGatewayZones(t)
	name := fmt.Sprintf("tf-testacc-epg-gw-%d", tfacctest.RandIntRange(10000, 99999))
	updatedName := name + "-updated"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEpgEgressProxyGatewayDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyGatewayConfig(name, name, []egressProxyTestListener{{8080, "HTTP"}}, ""),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("egress_proxy_gateway_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Active")),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("zone_mappings"), knownvalue.SetExact([]knownvalue.Check{egressProxyGatewayZoneMappingCheck(), egressProxyGatewayZoneMappingCheck()})),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("listener_properties"), knownvalue.SetExact([]knownvalue.Check{egressProxyGatewayListenerCheck(8080, "HTTP")})),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Update the name and description and add a second listener.
				Config: testAccEpgEgressProxyGatewayConfig(name, updatedName, []egressProxyTestListener{{8080, "HTTP"}, {8443, "HTTPS"}}, `
  description = "tf-testacc-epg-gw-updated"`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("egress_proxy_gateway_name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-gw-updated")),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Active")),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("listener_properties"), knownvalue.SetExact([]knownvalue.Check{
						egressProxyGatewayListenerCheck(8080, "HTTP"),
						egressProxyGatewayListenerCheck(8443, "HTTPS"),
					})),
					statecheck.ExpectKnownValue(egressProxyGatewaysDataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("create_time"), knownvalue.NotNull()),
					statecheck.CompareValuePairs(
						egressProxyGatewayResourceId, tfjsonpath.New("create_time"),
						egressProxyGatewaysDataSourceId, tfjsonpath.New("gateways").AtSliceIndex(0).AtMapKey("create_time"),
						compare.ValuesSame(),
					),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Replace the protocol on an existing port in place:
				// 8080/HTTP is removed before 8080/HTTPS is added.
				Config: testAccEpgEgressProxyGatewayConfig(name, updatedName, []egressProxyTestListener{{8443, "HTTPS"}, {8080, "HTTPS"}}, `
  description = "tf-testacc-epg-gw-updated"`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Active")),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("listener_properties"), knownvalue.SetExact([]knownvalue.Check{
						egressProxyGatewayListenerCheck(8080, "HTTPS"),
						egressProxyGatewayListenerCheck(8443, "HTTPS"),
					})),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Reorder the listener blocks only: the unordered
				// listener set keeps the plan empty and the state unchanged.
				Config: testAccEpgEgressProxyGatewayConfig(name, updatedName, []egressProxyTestListener{{8080, "HTTPS"}, {8443, "HTTPS"}}, `
  description = "tf-testacc-epg-gw-updated"`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("listener_properties"), knownvalue.SetExact([]knownvalue.Check{
						egressProxyGatewayListenerCheck(8080, "HTTPS"),
						egressProxyGatewayListenerCheck(8443, "HTTPS"),
					})),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Remove the 8443 listener.
				Config: testAccEpgEgressProxyGatewayConfig(name, updatedName, []egressProxyTestListener{{8080, "HTTPS"}}, `
  description = "tf-testacc-epg-gw-updated"`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Active")),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("listener_properties"), knownvalue.SetExact([]knownvalue.Check{egressProxyGatewayListenerCheck(8080, "HTTPS")})),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Removing description from the configuration keeps the stored value.
				Config: testAccEpgEgressProxyGatewayConfig(name, updatedName, []egressProxyTestListener{{8080, "HTTPS"}}, ""),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-gw-updated")),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Add tags through the tag APIs.
				Config: testAccEpgEgressProxyGatewayConfig(name, updatedName, []egressProxyTestListener{{8080, "HTTPS"}}, `
  tags = {
    Created = "TF"
    Extra   = "Two"
  }`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Created": knownvalue.StringExact("TF"),
						"Extra":   knownvalue.StringExact("Two"),
					})),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Removing the tags map removes every tag.
				Config: testAccEpgEgressProxyGatewayConfig(name, updatedName, []egressProxyTestListener{{8080, "HTTPS"}}, ""),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("tags"), knownvalue.Null()),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Removing every listener is allowed after creation.
				Config: testAccEpgEgressProxyGatewayConfig(name, updatedName, nil, ""),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Active")),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("listener_properties"), knownvalue.SetSizeExact(0)),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

func TestAccAliCloudEpgEgressProxyGateway_complete0(t *testing.T) {
	requireEpgGatewayZones(t)
	name := fmt.Sprintf("tf-testacc-epg-gwc-%d", tfacctest.RandIntRange(10000, 99999))
	apiClient, err := epgTestClient("cn-hangzhou")
	if err != nil {
		t.Fatalf("building the EPG fixture client: %s", err)
	}
	privateCaCertificateID := requireEpgPrivateCaCertificate(t)

	var (
		gatewayID    string
		firstPoolID  string
		secondPoolID string
	)

	previousPrivateCa, privateCaWasSet := os.LookupEnv(egressProxyGatewayPrivateCaEnv)
	previousDefaultPool, defaultPoolWasSet := os.LookupEnv(egressProxyGatewayDefaultPoolEnv)
	t.Cleanup(func() {
		restoreEnv := func(key, value string, wasSet bool) {
			var envErr error
			if wasSet {
				envErr = os.Setenv(key, value)
			} else {
				envErr = os.Unsetenv(key)
			}
			if envErr != nil {
				t.Errorf("restoring %s: %v", key, envErr)
			}
		}
		restoreEnv(egressProxyGatewayPrivateCaEnv, previousPrivateCa, privateCaWasSet)
		restoreEnv(egressProxyGatewayDefaultPoolEnv, previousDefaultPool, defaultPoolWasSet)
	})
	if err := os.Setenv(egressProxyGatewayPrivateCaEnv, privateCaCertificateID); err != nil {
		t.Fatalf("setting %s: %v", egressProxyGatewayPrivateCaEnv, err)
	}

	completeConfig := func(resourceGroup, tlsMode, privateCaExpr, poolExpr, description, extra string) string {
		return testAccEpgEgressProxyGatewayCompleteConfig(name, description, resourceGroup, tlsMode, privateCaExpr, poolExpr, extra)
	}
	testTags := `
  tags = {
    Created     = "TF"
    Environment = "Test"
  }`
	updatedTags := `
  tags = {
    Created     = "TF"
    Environment = "Updated"
  }`

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEpgEgressProxyGatewayDestroy,
		Steps: []resource.TestStep{
			{
				Config: completeConfig("alicloud_resource_manager_resource_group.default.id", "enable", "var.epg_private_ca_certificate_id", "", "tf-testacc-epg-gw-complete", testTags),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[egressProxyGatewayResourceId]
						if !ok || rs.Primary.ID == "" {
							return fmt.Errorf("resource %s was not created", egressProxyGatewayResourceId)
						}
						gatewayID = rs.Primary.ID
						return nil
					},
					testAccEpgEgressProxyGatewayRemoteTLSCheck("enable", privateCaCertificateID),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Active")),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-gw-complete")),
					statecheck.CompareValuePairs(
						egressProxyGatewayResourceId, tfjsonpath.New("resource_group_id"),
						"alicloud_resource_manager_resource_group.default", tfjsonpath.New("id"),
						compare.ValuesSame(),
					),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("tls_intercept_properties"), knownvalue.ObjectExact(map[string]knownvalue.Check{
						"tls_intercept_mode":        knownvalue.StringExact("enable"),
						"private_ca_certificate_id": knownvalue.StringExact(privateCaCertificateID),
					})),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("listener_properties"), knownvalue.SetExact([]knownvalue.Check{
						egressProxyGatewayListenerCheck(8080, "HTTP"),
						egressProxyGatewayListenerCheck(8443, "HTTPS"),
					})),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("zone_mappings"), knownvalue.SetExact([]knownvalue.Check{egressProxyGatewayZoneMappingCheck(), egressProxyGatewayZoneMappingCheck()})),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Created":     knownvalue.StringExact("TF"),
						"Environment": knownvalue.StringExact("Test"),
					})),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("create_time"), knownvalue.NotNull()),
					statecheck.CompareValuePairs(
						egressProxyGatewayResourceId, tfjsonpath.New("create_time"),
						egressProxyGatewaysDataSourceId, tfjsonpath.New("gateways").AtSliceIndex(0).AtMapKey("create_time"),
						compare.ValuesSame(),
					),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				PreConfig: func() {
					if gatewayID == "" {
						t.Fatalf("the gateway id was not captured from the creation step")
					}
					firstPoolID = createEgressProxyIpPoolForTest(t, apiClient, gatewayID, name+"-pool-a")
					if err := os.Setenv(egressProxyGatewayDefaultPoolEnv, firstPoolID); err != nil {
						t.Fatalf("setting %s: %v", egressProxyGatewayDefaultPoolEnv, err)
					}
				},
				Config: completeConfig("alicloud_resource_manager_resource_group.default.id", "enable", "var.epg_private_ca_certificate_id", "var.epg_default_pool_id", "tf-testacc-epg-gw-complete", testTags),
				Check:  testAccEpgEgressProxyGatewayDefaultPoolCheck(&firstPoolID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Active")),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("default_egress_proxy_ip_pool_id"), knownvalue.StringRegexp(regexp.MustCompile(`^eppool-`))),
					statecheck.ExpectKnownValue(egressProxyGatewaysDataSourceId, tfjsonpath.New("gateways").AtSliceIndex(0).AtMapKey("default_egress_proxy_ip_pool_id"), knownvalue.StringRegexp(regexp.MustCompile(`^eppool-`))),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("tls_intercept_properties"), knownvalue.ObjectExact(map[string]knownvalue.Check{
						"tls_intercept_mode":        knownvalue.StringExact("enable"),
						"private_ca_certificate_id": knownvalue.StringExact(privateCaCertificateID),
					})),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: completeConfig("alicloud_resource_manager_resource_group.default.id", "enable", "var.epg_private_ca_certificate_id", "", "tf-testacc-epg-gw-complete", testTags),
				Check:  testAccEpgEgressProxyGatewayDefaultPoolCheck(&firstPoolID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("default_egress_proxy_ip_pool_id"), knownvalue.StringRegexp(regexp.MustCompile(`^eppool-`))),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: completeConfig("alicloud_resource_manager_resource_group.default.id", "enable", "var.epg_private_ca_certificate_id", "", "tf-testacc-epg-gw-complete-updated", updatedTags),
				Check:  testAccEpgEgressProxyGatewayDefaultPoolCheck(&firstPoolID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-gw-complete-updated")),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Created":     knownvalue.StringExact("TF"),
						"Environment": knownvalue.StringExact("Updated"),
					})),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("tls_intercept_properties"), knownvalue.ObjectExact(map[string]knownvalue.Check{
						"tls_intercept_mode":        knownvalue.StringExact("enable"),
						"private_ca_certificate_id": knownvalue.StringExact(privateCaCertificateID),
					})),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				PreConfig: func() {
					secondPoolID = createEgressProxyIpPoolForTest(t, apiClient, gatewayID, name+"-pool-b")
					if err := os.Setenv(egressProxyGatewayDefaultPoolEnv, secondPoolID); err != nil {
						t.Fatalf("setting %s: %v", egressProxyGatewayDefaultPoolEnv, err)
					}
				},
				Config: completeConfig("alicloud_resource_manager_resource_group.default.id", "enable", "var.epg_private_ca_certificate_id", "var.epg_default_pool_id", "tf-testacc-epg-gw-complete-updated", updatedTags),
				Check:  testAccEpgEgressProxyGatewayDefaultPoolCheck(&secondPoolID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Active")),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("default_egress_proxy_ip_pool_id"), knownvalue.StringRegexp(regexp.MustCompile(`^eppool-`))),
					statecheck.ExpectKnownValue(egressProxyGatewaysDataSourceId, tfjsonpath.New("gateways").AtSliceIndex(0).AtMapKey("default_egress_proxy_ip_pool_id"), knownvalue.StringRegexp(regexp.MustCompile(`^eppool-`))),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: completeConfig("alicloud_resource_manager_resource_group.default.id", "disable", `""`, "var.epg_default_pool_id", "tf-testacc-epg-gw-complete-updated", updatedTags),
				Check: resource.ComposeTestCheckFunc(
					testAccEpgEgressProxyGatewayRemoteTLSCheck("disable", ""),
					testAccEpgEgressProxyGatewayDefaultPoolCheck(&secondPoolID),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Active")),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("tls_intercept_properties"), knownvalue.ObjectExact(map[string]knownvalue.Check{
						"tls_intercept_mode":        knownvalue.StringExact("disable"),
						"private_ca_certificate_id": knownvalue.StringExact(""),
					})),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: completeConfig("alicloud_resource_manager_resource_group.updated.id", "disable", `""`, "var.epg_default_pool_id", "tf-testacc-epg-gw-complete-updated", updatedTags),
				Check:  testAccEpgEgressProxyGatewayDefaultPoolCheck(&secondPoolID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Active")),
					statecheck.CompareValuePairs(
						egressProxyGatewayResourceId, tfjsonpath.New("resource_group_id"),
						"alicloud_resource_manager_resource_group.updated", tfjsonpath.New("id"),
						compare.ValuesSame(),
					),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-gw-complete-updated")),
					statecheck.ExpectKnownValue(egressProxyGatewayResourceId, tfjsonpath.New("tls_intercept_properties"), knownvalue.ObjectExact(map[string]knownvalue.Check{
						"tls_intercept_mode":        knownvalue.StringExact("disable"),
						"private_ca_certificate_id": knownvalue.StringExact(""),
					})),
				},
			},
			{
				ResourceName:            egressProxyGatewayResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

func TestAccAliCloudEpgEgressProxyGateway_validation0(t *testing.T) {
	requireEpgGatewayZones(t)
	name := fmt.Sprintf("tf-testacc-epg-gwv-%d", tfacctest.RandIntRange(10000, 99999))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyGatewayConfig(name, name, []egressProxyTestListener{{8080, "HTTP"}}, `
  tls_intercept_properties = {
    tls_intercept_mode        = "enable"
    private_ca_certificate_id = ""
  }`),
				ExpectError: regexp.MustCompile(`private_ca_certificate_id is required`),
			},
			{
				Config: testAccEpgEgressProxyGatewayConfig(name, name, []egressProxyTestListener{{8080, "HTTP"}}, `
  tls_intercept_properties = {
    tls_intercept_mode        = "enable"
    private_ca_certificate_id = null
  }`),
				ExpectError: regexp.MustCompile(`private_ca_certificate_id is required`),
			},
			{
				Config: testAccEpgEgressProxyGatewayConfig(name, name, []egressProxyTestListener{{8080, "HTTP"}}, `
  tls_intercept_properties = {
    tls_intercept_mode        = null
    private_ca_certificate_id = ""
  }`),
				ExpectError: regexp.MustCompile(`tls_intercept_mode is required`),
			},
			{
				Config: testAccEpgEgressProxyGatewayConfig(name, name, []egressProxyTestListener{{8080, "HTTP"}}, `
  tls_intercept_properties = {
    tls_intercept_mode        = "disable"
    private_ca_certificate_id = "cert-123"
  }`),
				ExpectError: regexp.MustCompile(`private_ca_certificate_id must be null or set to an empty string`),
			},
			{
				Config: testAccEpgEgressProxyGatewayConfig(name, name, []egressProxyTestListener{{8080, "HTTP"}}, `
  default_egress_proxy_ip_pool_id = ""`),
				ExpectError: regexp.MustCompile(`string length must be at least 1`),
			},
			{
				Config:      testAccEpgEgressProxyGatewayConfig(name, name, nil, ""),
				ExpectError: regexp.MustCompile(`listener_properties must contain at least one listener`),
			},
			{
				Config:      testAccEpgEgressProxyGatewayConfig(name, "a", []egressProxyTestListener{{8080, "HTTP"}}, ""),
				ExpectError: regexp.MustCompile(`egress_proxy_gateway_name must contain 2 to 128`),
			},
			{
				Config:      testAccEpgEgressProxyGatewayConfig(name, strings.Repeat("a", 129), []egressProxyTestListener{{8080, "HTTP"}}, ""),
				ExpectError: regexp.MustCompile(`egress_proxy_gateway_name must contain 2 to 128`),
			},
			{
				Config:      testAccEpgEgressProxyGatewayConfig(name, "1invalid", []egressProxyTestListener{{8080, "HTTP"}}, ""),
				ExpectError: regexp.MustCompile(`egress_proxy_gateway_name must start with an ASCII letter or Chinese\s+character`),
			},
			{
				Config:      testAccEpgEgressProxyGatewayConfig(name, name, []egressProxyTestListener{{0, "HTTP"}}, ""),
				ExpectError: regexp.MustCompile(`listener_properties port must be between 1 and 65535, got`),
			},
			{
				Config:      testAccEpgEgressProxyGatewayConfig(name, name, []egressProxyTestListener{{70000, "HTTP"}}, ""),
				ExpectError: regexp.MustCompile(`listener_properties port must be between 1 and 65535, got`),
			},
			{
				Config:      testAccEpgEgressProxyGatewayConfig(name, name, []egressProxyTestListener{{8080, "TCP"}}, ""),
				ExpectError: regexp.MustCompile(`listener_properties protocol must be HTTP or HTTPS, got`),
			},
			{
				Config:      testAccEpgEgressProxyGatewayConfig(name, name, []egressProxyTestListener{{8080, "http"}}, ""),
				ExpectError: regexp.MustCompile(`listener_properties protocol must be HTTP or HTTPS, got`),
			},
			{
				Config:      testAccEpgEgressProxyGatewayConfig(name, name, []egressProxyTestListener{{8080, "HTTP"}, {8080, "HTTPS"}}, ""),
				ExpectError: regexp.MustCompile(`listener_properties must use each port at most once`),
			},
			{
				Config: testAccEpgEgressProxyGatewayMappedConfig(name, name, `    {
      zone_id    = "cn-hangzhou-unit-a"
      vswitch_id = "vsw-unit-a"
    },
    {
      zone_id    = "cn-hangzhou-unit-a"
      vswitch_id = "vsw-unit-b"
    }`, []egressProxyTestListener{{8080, "HTTP"}}, ""),
				ExpectError: regexp.MustCompile(`zone_mappings must use distinct zone_id values`),
			},
			{
				Config: testAccEpgEgressProxyGatewayMappedConfig(name, name, `    {
      zone_id    = "cn-hangzhou-unit-a"
      vswitch_id = "vsw-unit-a"
    },
    {
      zone_id    = "cn-hangzhou-unit-b"
      vswitch_id = "vsw-unit-a"
    }`, []egressProxyTestListener{{8080, "HTTP"}}, ""),
				ExpectError: regexp.MustCompile(`zone_mappings must use distinct vswitch_id values`),
			},
			{
				Config:      testAccEpgEgressProxyGatewayMappedConfig(name, name, testAccEpgInvalidZoneMappingEntries(21), []egressProxyTestListener{{8080, "HTTP"}}, ""),
				ExpectError: regexp.MustCompile(`zone_mappings supports at most 20 entries`),
			},
			{
				Config:      testAccEpgEgressProxyGatewayMappedConfig(name, name, "", []egressProxyTestListener{{8080, "HTTP"}}, ""),
				ExpectError: regexp.MustCompile(`zone_mappings must contain at least one entry`),
			},
			{
				Config: testAccEpgEgressProxyGatewayRawConfig(name, name, `    {
      zone_id    = alicloud_vswitch.default.zone_id
      vswitch_id = alicloud_vswitch.default.id
    },
    {
      zone_id    = alicloud_vswitch.second.zone_id
      vswitch_id = alicloud_vswitch.second.id
    }`, `
    {
      port     = null
      protocol = "HTTP"
    }`, ""),
				ExpectError: regexp.MustCompile(`listener_properties port is required`),
			},
			{
				Config: testAccEpgEgressProxyGatewayRawConfig(name, name, `    {
      zone_id    = alicloud_vswitch.default.zone_id
      vswitch_id = alicloud_vswitch.default.id
    },
    {
      zone_id    = alicloud_vswitch.second.zone_id
      vswitch_id = alicloud_vswitch.second.id
    }`, `
    {
      port     = 8080
      protocol = null
    }`, ""),
				ExpectError: regexp.MustCompile(`listener_properties protocol is required`),
			},
			{
				Config: testAccEpgEgressProxyGatewayMappedConfig(name, name, `    {
      zone_id    = null
      vswitch_id = "vsw-unit-a"
    }`, []egressProxyTestListener{{8080, "HTTP"}}, ""),
				ExpectError: regexp.MustCompile(`zone_mappings entries require a non-null`),
			},
			{
				Config: testAccEpgEgressProxyGatewayMappedConfig(name, name, `    {
      zone_id    = "cn-hangzhou-unit-a"
      vswitch_id = null
    }`, []egressProxyTestListener{{8080, "HTTP"}}, ""),
				ExpectError: regexp.MustCompile(`zone_mappings entries require a non-null`),
			},
		},
	})
}

func testAccEpgInvalidZoneMappingEntries(count int) string {
	entries := make([]string, 0, count)
	for index := 1; index <= count; index++ {
		entries = append(entries, fmt.Sprintf(`    {
      zone_id    = "cn-hangzhou-unit-%d"
      vswitch_id = "vsw-unit-%d"
    }`, index, index))
	}
	return strings.Join(entries, ",\n")
}

func testAccEpgEgressProxyGatewayBase(name string) string {
	if len(epgGatewayZoneIDs) != 2 {
		panic("EPG gateway zones are not initialized; call requireEpgGatewayZones first")
	}
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.0.0/24"
  zone_id      = "%s"
  vswitch_name = var.name
}

resource "alicloud_vswitch" "second" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.1.0/24"
  zone_id      = "%s"
  vswitch_name = "${var.name}-2"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
}
`, name, epgGatewayZoneIDs[0], epgGatewayZoneIDs[1])
}

func testAccEpgEgressProxyGatewayConfig(name, gatewayName string, listeners []egressProxyTestListener, extra string) string {
	return testAccEpgEgressProxyGatewayMappedConfig(name, gatewayName, `    {
      zone_id    = alicloud_vswitch.default.zone_id
      vswitch_id = alicloud_vswitch.default.id
    },
    {
      zone_id    = alicloud_vswitch.second.zone_id
      vswitch_id = alicloud_vswitch.second.id
    }`, listeners, extra)
}

func testAccEpgEgressProxyGatewayMappedConfig(name, gatewayName, zoneMappings string, listeners []egressProxyTestListener, extra string) string {
	blocks := make([]string, 0, len(listeners))
	for _, listener := range listeners {
		blocks = append(blocks, fmt.Sprintf(`
    {
      port     = %d
      protocol = "%s"
    }`, listener.port, listener.protocol))
	}
	return testAccEpgEgressProxyGatewayRawConfig(name, gatewayName, zoneMappings, strings.Join(blocks, ","), extra)
}

func testAccEpgEgressProxyGatewayRawConfig(name, gatewayName, zoneMappings, listenerEntries, extra string) string {
	return testAccEpgEgressProxyGatewayBase(name) + fmt.Sprintf(`
resource "alicloud_epg_egress_proxy_gateway" "default" {
  egress_proxy_gateway_name     = "%s"
  vpc_id                        = alicloud_vpc.default.id
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.default.id
  zone_mappings = [
%s
  ]
  listener_properties = [%s
  ]
%s
}

data "alicloud_epg_egress_proxy_gateways" "default" {
  ids = [alicloud_epg_egress_proxy_gateway.default.id]
}
`, gatewayName, zoneMappings, listenerEntries, extra)
}

func testAccEpgEgressProxyGatewayCompleteConfig(name, description, resourceGroup, tlsMode, privateCaCertificateExpr, defaultPoolExpr, extra string) string {
	variables := ""
	if strings.Contains(privateCaCertificateExpr, "var.") {
		variables += `
variable "epg_private_ca_certificate_id" {
  type = string
}
`
	}
	if strings.Contains(defaultPoolExpr, "var.") {
		variables += `
variable "epg_default_pool_id" {
  type = string
}
`
	}
	defaultPoolLine := ""
	if defaultPoolExpr != "" {
		defaultPoolLine = fmt.Sprintf("  default_egress_proxy_ip_pool_id = %s\n", defaultPoolExpr)
	}
	return variables + testAccEpgEgressProxyGatewayBase(name) + fmt.Sprintf(`
resource "alicloud_resource_manager_resource_group" "default" {
  resource_group_name = "%s"
  display_name        = "%s"
}

resource "alicloud_resource_manager_resource_group" "updated" {
  resource_group_name = "%s-updated"
  display_name        = "%s-updated"
}

resource "alicloud_epg_egress_proxy_gateway" "default" {
  egress_proxy_gateway_name     = "%s"
  description                   = "%s"
  vpc_id                        = alicloud_vpc.default.id
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.default.id
  resource_group_id             = %s
%s  zone_mappings = [
    {
      zone_id    = alicloud_vswitch.default.zone_id
      vswitch_id = alicloud_vswitch.default.id
    },
    {
      zone_id    = alicloud_vswitch.second.zone_id
      vswitch_id = alicloud_vswitch.second.id
    }
  ]
  listener_properties = [
    {
      port     = 8080
      protocol = "HTTP"
    },
    {
      port     = 8443
      protocol = "HTTPS"
    }
  ]
  tls_intercept_properties = {
    tls_intercept_mode        = "%s"
    private_ca_certificate_id = %s
  }
%s
}

data "alicloud_epg_egress_proxy_gateways" "default" {
  ids = [alicloud_epg_egress_proxy_gateway.default.id]
}
`, name, name, name, name, name, description, resourceGroup, defaultPoolLine, tlsMode, privateCaCertificateExpr, extra)
}

func testAccCheckEpgEgressProxyGatewayDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_epg_egress_proxy_gateway" {
			continue
		}
		request := map[string]interface{}{"EgressProxyGatewayId": rs.Primary.ID}
		_, err := client.RpcPost("EPG", "2026-07-15", "GetEgressProxyGatewayAttribute", nil, request, false)
		if err == nil {
			return fmt.Errorf("the egress proxy gateway %s still exists", rs.Primary.ID)
		}
		if !strings.Contains(err.Error(), "ResourceNotFound") {
			return fmt.Errorf("checking the delete of the egress proxy gateway %s: %v", rs.Primary.ID, err)
		}
	}
	return nil
}

func epgUnitGatewaySchema(t *testing.T) (fwresource.Resource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := epg.NewEgressProxyGatewayResource()
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return r, schemaResp.Schema, objType
}

func epgUnitGatewayZoneType(t *testing.T, objType tftypes.Object) (tftypes.Set, tftypes.Object) {
	t.Helper()
	zonesType, ok := objType.AttributeTypes["zone_mappings"].(tftypes.Set)
	if !ok {
		t.Fatalf("zone_mappings type is %T, want tftypes.Set", objType.AttributeTypes["zone_mappings"])
	}
	zoneType, ok := zonesType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("zone_mappings element type is %T, want tftypes.Object", zonesType.ElementType)
	}
	return zonesType, zoneType
}

func epgUnitGatewayListenerType(t *testing.T, objType tftypes.Object) (tftypes.Set, tftypes.Object) {
	t.Helper()
	listenersType, ok := objType.AttributeTypes["listener_properties"].(tftypes.Set)
	if !ok {
		t.Fatalf("listener_properties type is %T, want tftypes.Set", objType.AttributeTypes["listener_properties"])
	}
	listenerType, ok := listenersType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("listener_properties element type is %T, want tftypes.Object", listenersType.ElementType)
	}
	return listenersType, listenerType
}

func epgUnitGatewayZoneValue(zoneType tftypes.Object, zoneId, vswitchId tftypes.Value) tftypes.Value {
	return tftypes.NewValue(zoneType, map[string]tftypes.Value{
		"zone_id":    zoneId,
		"vswitch_id": vswitchId,
	})
}

func epgUnitGatewayListenerValue(listenerType tftypes.Object, port, protocol tftypes.Value) tftypes.Value {
	return tftypes.NewValue(listenerType, map[string]tftypes.Value{
		"port":     port,
		"protocol": protocol,
	})
}

func epgUnitGatewayConfigValue(t *testing.T, objType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	zonesType, zoneType := epgUnitGatewayZoneType(t, objType)
	listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attributeType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	values["egress_proxy_gateway_name"] = tftypes.NewValue(tftypes.String, "tf-testacc-epg-gw-unit")
	values["vpc_id"] = tftypes.NewValue(tftypes.String, "vpc-unit")
	values["egress_proxy_configuration_id"] = tftypes.NewValue(tftypes.String, "epc-unit")
	values["zone_mappings"] = tftypes.NewValue(zonesType, []tftypes.Value{
		epgUnitGatewayZoneValue(zoneType, tftypes.NewValue(tftypes.String, "cn-hangzhou-a"), tftypes.NewValue(tftypes.String, "vsw-a")),
	})
	values["listener_properties"] = tftypes.NewValue(listenersType, []tftypes.Value{
		epgUnitGatewayListenerValue(listenerType, tftypes.NewValue(tftypes.Number, int64(8080)), tftypes.NewValue(tftypes.String, "HTTP")),
	})
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

func TestUnitEpgEgressProxyGatewayValidateConfig(t *testing.T) {
	r, resourceSchema, objType := epgUnitGatewaySchema(t)
	configValidator, ok := r.(fwresource.ResourceWithValidateConfig)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithValidateConfig", r)
	}
	zonesType, zoneType := epgUnitGatewayZoneType(t, objType)
	listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
	stringValue := func(value string) tftypes.Value { return tftypes.NewValue(tftypes.String, value) }
	numberValue := func(value int64) tftypes.Value { return tftypes.NewValue(tftypes.Number, value) }
	listenerSet := func(values ...tftypes.Value) tftypes.Value { return tftypes.NewValue(listenersType, values) }
	listener := func(port, protocol tftypes.Value) tftypes.Value {
		return epgUnitGatewayListenerValue(listenerType, port, protocol)
	}
	knownListener := func(port int64, protocol string) tftypes.Value {
		return listener(numberValue(port), stringValue(protocol))
	}
	zoneSet := func(values ...tftypes.Value) tftypes.Value { return tftypes.NewValue(zonesType, values) }
	zone := func(zoneId, vswitchId string) tftypes.Value {
		return epgUnitGatewayZoneValue(zoneType, stringValue(zoneId), stringValue(vswitchId))
	}

	boundaryListeners := make([]tftypes.Value, 0, 21)
	for port := int64(9000); port < 9021; port++ {
		boundaryListeners = append(boundaryListeners, knownListener(port, "HTTP"))
	}
	manyZones := make([]tftypes.Value, 0, 21)
	for index := 1; index <= 21; index++ {
		manyZones = append(manyZones, zone(fmt.Sprintf("cn-hangzhou-%d", index), fmt.Sprintf("vsw-%d", index)))
	}

	tests := []struct {
		name      string
		overrides map[string]tftypes.Value
		want      string
	}{
		{
			name: "valid boundary values",
			overrides: map[string]tftypes.Value{
				"egress_proxy_gateway_name": stringValue("ab"),
				"listener_properties":       listenerSet(knownListener(1, "HTTP"), knownListener(65535, "HTTPS")),
				"zone_mappings":             zoneSet(zone("cn-hangzhou-a", "vsw-a"), zone("cn-hangzhou-b", "vsw-b")),
			},
		},
		{
			name: "twenty one listeners are accepted at create",
			overrides: map[string]tftypes.Value{
				"listener_properties": listenerSet(boundaryListeners...),
			},
		},
		{
			name: "twenty zone mappings are accepted",
			overrides: map[string]tftypes.Value{
				"zone_mappings": zoneSet(manyZones[:20]...),
			},
		},
		{
			name: "unknown name is deferred",
			overrides: map[string]tftypes.Value{
				"egress_proxy_gateway_name": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			},
		},
		{
			name: "unknown listener set is deferred",
			overrides: map[string]tftypes.Value{
				"listener_properties": tftypes.NewValue(listenersType, tftypes.UnknownValue),
			},
		},
		{
			name: "unknown listener element is deferred",
			overrides: map[string]tftypes.Value{
				"listener_properties": listenerSet(tftypes.NewValue(listenerType, tftypes.UnknownValue)),
			},
		},
		{
			name: "unknown listener port is deferred",
			overrides: map[string]tftypes.Value{
				"listener_properties": listenerSet(listener(tftypes.NewValue(tftypes.Number, tftypes.UnknownValue), stringValue("HTTP"))),
			},
		},
		{
			name: "unknown zone element is deferred",
			overrides: map[string]tftypes.Value{
				"zone_mappings": zoneSet(tftypes.NewValue(zoneType, tftypes.UnknownValue)),
			},
		},
		{
			name: "unknown zone mappings set is deferred",
			overrides: map[string]tftypes.Value{
				"zone_mappings": tftypes.NewValue(zonesType, tftypes.UnknownValue),
			},
		},
		{
			name: "null listener port is rejected",
			overrides: map[string]tftypes.Value{
				"listener_properties": listenerSet(listener(tftypes.NewValue(tftypes.Number, nil), stringValue("HTTP"))),
			},
			want: "listener_properties port is required",
		},
		{
			name: "null listener protocol is rejected",
			overrides: map[string]tftypes.Value{
				"listener_properties": listenerSet(listener(numberValue(8080), tftypes.NewValue(tftypes.String, nil))),
			},
			want: "listener_properties protocol is required",
		},
		{
			name: "null zone_id is rejected",
			overrides: map[string]tftypes.Value{
				"zone_mappings": zoneSet(epgUnitGatewayZoneValue(zoneType, tftypes.NewValue(tftypes.String, nil), stringValue("vsw-a"))),
			},
			want: "zone_mappings entries require a non-null",
		},
		{
			name: "null vswitch_id is rejected",
			overrides: map[string]tftypes.Value{
				"zone_mappings": zoneSet(epgUnitGatewayZoneValue(zoneType, stringValue("cn-hangzhou-a"), tftypes.NewValue(tftypes.String, nil))),
			},
			want: "zone_mappings entries require a non-null",
		},
		{
			name: "name too short is rejected",
			overrides: map[string]tftypes.Value{
				"egress_proxy_gateway_name": stringValue("a"),
			},
			want: "egress_proxy_gateway_name must contain 2 to 128",
		},
		{
			name: "name too long is rejected",
			overrides: map[string]tftypes.Value{
				"egress_proxy_gateway_name": stringValue(strings.Repeat("a", 129)),
			},
			want: "egress_proxy_gateway_name must contain 2 to 128",
		},
		{
			name: "name invalid start character is rejected",
			overrides: map[string]tftypes.Value{
				"egress_proxy_gateway_name": stringValue("1invalid"),
			},
			want: "egress_proxy_gateway_name must start with an ASCII letter or Chinese character",
		},
		{
			name: "port below minimum is rejected",
			overrides: map[string]tftypes.Value{
				"listener_properties": listenerSet(knownListener(0, "HTTP")),
			},
			want: "listener_properties port must be between 1 and 65535, got",
		},
		{
			name: "port above maximum is rejected",
			overrides: map[string]tftypes.Value{
				"listener_properties": listenerSet(knownListener(70000, "HTTP")),
			},
			want: "listener_properties port must be between 1 and 65535, got",
		},
		{
			name: "unsupported protocol is rejected",
			overrides: map[string]tftypes.Value{
				"listener_properties": listenerSet(knownListener(8080, "TCP")),
			},
			want: "listener_properties protocol must be HTTP or HTTPS, got",
		},
		{
			name: "lowercase protocol is rejected",
			overrides: map[string]tftypes.Value{
				"listener_properties": listenerSet(knownListener(8080, "http")),
			},
			want: "listener_properties protocol must be HTTP or HTTPS, got",
		},
		{
			name: "duplicate listener port is rejected",
			overrides: map[string]tftypes.Value{
				"listener_properties": listenerSet(knownListener(8080, "HTTP"), knownListener(8080, "HTTPS")),
			},
			want: "listener_properties must use each port at most once",
		},
		{
			name: "duplicate zone_id is rejected",
			overrides: map[string]tftypes.Value{
				"zone_mappings": zoneSet(zone("cn-hangzhou-a", "vsw-a"), zone("cn-hangzhou-a", "vsw-b")),
			},
			want: "zone_mappings must use distinct zone_id values",
		},
		{
			name: "duplicate vswitch_id is rejected",
			overrides: map[string]tftypes.Value{
				"zone_mappings": zoneSet(zone("cn-hangzhou-a", "vsw-a"), zone("cn-hangzhou-b", "vsw-a")),
			},
			want: "zone_mappings must use distinct vswitch_id values",
		},
		{
			name: "empty zone_id is rejected",
			overrides: map[string]tftypes.Value{
				"zone_mappings": zoneSet(zone("", "vsw-a")),
			},
			want: "zone_mappings entries require a non-empty zone_id and vswitch_id",
		},
		{
			name: "too many zone mappings are rejected",
			overrides: map[string]tftypes.Value{
				"zone_mappings": zoneSet(manyZones...),
			},
			want: "zone_mappings supports at most 20 entries",
		},
		{
			name: "empty zone mappings are rejected",
			overrides: map[string]tftypes.Value{
				"zone_mappings": zoneSet(),
			},
			want: "zone_mappings must contain at least one entry",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			configValue := epgUnitGatewayConfigValue(t, objType, tt.overrides)
			resp := &fwresource.ValidateConfigResponse{}
			configValidator.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue}}, resp)
			if tt.want == "" {
				if resp.Diagnostics.HasError() {
					t.Fatalf("ValidateConfig returned unexpected diagnostics: %v", resp.Diagnostics)
				}
				return
			}
			if !resp.Diagnostics.HasError() {
				t.Fatalf("ValidateConfig must reject the configuration %q", tt.name)
			}
			if diagnostics := fmt.Sprintf("%v", resp.Diagnostics); !strings.Contains(diagnostics, tt.want) {
				t.Fatalf("diagnostics %q do not contain %q", diagnostics, tt.want)
			}
		})
	}
}

func epgUnitGatewayResourceWithClient(t *testing.T, apiClient *tfclient.AliyunClient) (fwresource.Resource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := epg.NewEgressProxyGatewayResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return r, schemaResp.Schema, objType
}

func epgUnitGatewayListenerValues(listenerType tftypes.Object, ports []int64) []tftypes.Value {
	values := make([]tftypes.Value, 0, len(ports))
	for _, port := range ports {
		values = append(values, epgUnitGatewayListenerValue(listenerType, tftypes.NewValue(tftypes.Number, port), tftypes.NewValue(tftypes.String, "HTTP")))
	}
	return values
}

func epgUnitFormListPorts(form map[string][]string, prefix string) []int64 {
	ports := make([]int64, 0)
	for key, values := range form {
		if !strings.HasPrefix(key, prefix+".") || !strings.HasSuffix(key, ".Port") || len(values) == 0 {
			continue
		}
		port, err := strconv.ParseInt(values[0], 10, 64)
		if err != nil {
			continue
		}
		ports = append(ports, port)
	}
	sort.Slice(ports, func(i, j int) bool { return ports[i] < ports[j] })
	return ports
}

func epgUnitGatewayJSON(listeners string) string {
	return `{"RequestId":"mock-request-id","EgressProxyGatewayId":"gw-unit","EgressProxyGatewayName":"tf-testacc-epg-gw-unit","VpcId":"vpc-unit","EgressProxyConfigurationId":"epc-unit","Status":"Active","DnsName":"gw-unit.example.aliyuncs.com","CreateTime":1767000000000,"ZoneMappings":[{"ZoneId":"cn-hangzhou-a","VSwitchId":"vsw-a"}],"ListenerProperties":` + listeners + `,"TlsInterceptProperties":{"TlsInterceptMode":"disable"},"Tags":[]}`
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateChunksListeners(t *testing.T) {
	var createPorts []int64
	var addChunks [][]int64
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "CreateEgressProxyGateway":
			createPorts = epgUnitFormListPorts(r.Form, "ListenerProperties")
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyGatewayId":"gw-unit"}`))
		case "UpdateEgressProxyGatewayAttribute":
			addChunks = append(addChunks, epgUnitFormListPorts(r.Form, "AddListenerProperties"))
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(epgUnitGatewayJSON(`[{"Port":9000,"Protocol":"HTTP"}]`)))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
	ports := make([]int64, 0, 21)
	for port := int64(9000); port < 9021; port++ {
		ports = append(ports, port)
	}
	planValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
		"listener_properties": tftypes.NewValue(listenersType, epgUnitGatewayListenerValues(listenerType, ports)),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	if len(createPorts) != 20 || !reflect.DeepEqual(createPorts[0], int64(9000)) || !reflect.DeepEqual(createPorts[19], int64(9019)) {
		t.Fatalf("CreateEgressProxyGateway listeners = %v, want the first 20 sorted ports 9000..9019", createPorts)
	}
	if len(addChunks) != 1 || !reflect.DeepEqual(addChunks[0], []int64{9020}) {
		t.Fatalf("AddListenerProperties chunks = %v, want one chunk [9020]", addChunks)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayUpdateChunksListeners(t *testing.T) {
	addChunks := make([][]int64, 0)
	removeChunks := make([][]int64, 0)
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"},{"Port":8443,"Protocol":"HTTP"}]`)))
		case "UpdateEgressProxyGatewayAttribute":
			if ports := epgUnitFormListPorts(r.Form, "AddListenerProperties"); len(ports) > 0 {
				addChunks = append(addChunks, ports)
			}
			if ports := epgUnitFormListPorts(r.Form, "RemoveListenerProperties"); len(ports) > 0 {
				removeChunks = append(removeChunks, ports)
			}
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
	ports := make([]int64, 0, 21)
	for port := int64(9000); port < 9021; port++ {
		ports = append(ports, port)
	}
	stateValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
		"id":                      tftypes.NewValue(tftypes.String, "gw-unit"),
		"egress_proxy_gateway_id": tftypes.NewValue(tftypes.String, "gw-unit"),
		"status":                  tftypes.NewValue(tftypes.String, "Active"),
		"listener_properties":     tftypes.NewValue(listenersType, epgUnitGatewayListenerValues(listenerType, []int64{8080, 8443})),
	})
	planValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
		"id":                      tftypes.NewValue(tftypes.String, "gw-unit"),
		"egress_proxy_gateway_id": tftypes.NewValue(tftypes.String, "gw-unit"),
		"status":                  tftypes.NewValue(tftypes.String, "Active"),
		"listener_properties":     tftypes.NewValue(listenersType, epgUnitGatewayListenerValues(listenerType, ports)),
	})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}
	if len(addChunks) != 2 || len(addChunks[0]) != 20 || len(addChunks[1]) != 1 || !reflect.DeepEqual(addChunks[1], []int64{9020}) {
		t.Fatalf("AddListenerProperties chunks = %v, want 20 then 1", addChunks)
	}
	if len(removeChunks) != 1 || !reflect.DeepEqual(removeChunks[0], []int64{8080, 8443}) {
		t.Fatalf("RemoveListenerProperties chunks = %v, want one chunk [8080 8443]", removeChunks)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayReplacementAddFailureReportsRemovedListeners(t *testing.T) {
	removeCalls := 0
	addCalls := 0
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(epgUnitGatewayJSON(`[{"Port":443,"Protocol":"HTTP"}]`)))
		case "UpdateEgressProxyGatewayAttribute":
			if ports := epgUnitFormListPorts(r.Form, "RemoveListenerProperties"); len(ports) > 0 {
				removeCalls++
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
				return
			}
			if ports := epgUnitFormListPorts(r.Form, "AddListenerProperties"); len(ports) > 0 {
				addCalls++
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"mock add rejection"}`))
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
	stateValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
		"id":                      tftypes.NewValue(tftypes.String, "gw-unit"),
		"egress_proxy_gateway_id": tftypes.NewValue(tftypes.String, "gw-unit"),
		"status":                  tftypes.NewValue(tftypes.String, "Active"),
		"listener_properties": tftypes.NewValue(listenersType, []tftypes.Value{
			epgUnitGatewayListenerValue(listenerType, tftypes.NewValue(tftypes.Number, int64(443)), tftypes.NewValue(tftypes.String, "HTTP")),
		}),
	})
	planValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
		"id":                      tftypes.NewValue(tftypes.String, "gw-unit"),
		"egress_proxy_gateway_id": tftypes.NewValue(tftypes.String, "gw-unit"),
		"status":                  tftypes.NewValue(tftypes.String, "Active"),
		"listener_properties": tftypes.NewValue(listenersType, []tftypes.Value{
			epgUnitGatewayListenerValue(listenerType, tftypes.NewValue(tftypes.Number, int64(443)), tftypes.NewValue(tftypes.String, "HTTPS")),
		}),
	})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("Update must fail when adding the replacement listener is rejected")
	}
	diagnostics := fmt.Sprintf("%v", resp.Diagnostics)
	if !strings.Contains(diagnostics, "InvalidParameter") {
		t.Fatalf("diagnostics %q do not contain the API rejection", diagnostics)
	}
	if !strings.Contains(diagnostics, "already removed from gateway") || !strings.Contains(diagnostics, "443/HTTP") {
		t.Fatalf("diagnostics %q must report that the previous listener 443/HTTP was already removed", diagnostics)
	}
	if removeCalls != 1 || addCalls != 1 {
		t.Fatalf("Update calls remove=%d add=%d, want 1 remove and 1 failed add", removeCalls, addCalls)
	}
}

func epgUnitGatewayTLSValue(t *testing.T, objType tftypes.Object, mode, cert string) tftypes.Value {
	t.Helper()
	tlsType, ok := objType.AttributeTypes["tls_intercept_properties"].(tftypes.Object)
	if !ok {
		t.Fatalf("tls_intercept_properties type is %T, want tftypes.Object", objType.AttributeTypes["tls_intercept_properties"])
	}
	return tftypes.NewValue(tlsType, map[string]tftypes.Value{
		"tls_intercept_mode":        tftypes.NewValue(tftypes.String, mode),
		"private_ca_certificate_id": tftypes.NewValue(tftypes.String, cert),
	})
}

func epgUnitGatewayJSONWithStatus(status, description string, listeners string) string {
	return `{"RequestId":"mock-request-id","EgressProxyGatewayId":"gw-unit","EgressProxyGatewayName":"tf-testacc-epg-gw-unit","Description":"` + description + `","VpcId":"vpc-unit","EgressProxyConfigurationId":"epc-unit","Status":"` + status + `","DnsName":"gw-unit.example.aliyuncs.com","CreateTime":1767000000000,"ZoneMappings":[{"ZoneId":"cn-hangzhou-a","VSwitchId":"vsw-a"}],"ListenerProperties":` + listeners + `,"TlsInterceptProperties":{"TlsInterceptMode":"disable"},"Tags":[]}`
}

func epgUnitGatewayUpdateStateAndPlan(t *testing.T, objType tftypes.Object, name string, description string, planName, planDescription string) (tftypes.Value, tftypes.Value) {
	t.Helper()
	listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
	listenerValue := tftypes.NewValue(listenersType, epgUnitGatewayListenerValues(listenerType, []int64{8080}))
	stateOverrides := map[string]tftypes.Value{
		"id":                        tftypes.NewValue(tftypes.String, "gw-unit"),
		"egress_proxy_gateway_id":   tftypes.NewValue(tftypes.String, "gw-unit"),
		"status":                    tftypes.NewValue(tftypes.String, "Active"),
		"egress_proxy_gateway_name": tftypes.NewValue(tftypes.String, name),
		"description":               tftypes.NewValue(tftypes.String, description),
		"tls_intercept_properties":  epgUnitGatewayTLSValue(t, objType, "disable", ""),
		"listener_properties":       listenerValue,
	}
	planOverrides := make(map[string]tftypes.Value, len(stateOverrides))
	for key, value := range stateOverrides {
		planOverrides[key] = value
	}
	planOverrides["egress_proxy_gateway_name"] = tftypes.NewValue(tftypes.String, planName)
	planOverrides["description"] = tftypes.NewValue(tftypes.String, planDescription)
	return epgUnitGatewayConfigValue(t, objType, stateOverrides), epgUnitGatewayConfigValue(t, objType, planOverrides)
}

func TestUnitAliCloudEpgEgressProxyGatewayUpdateOnlySendsChangedOptionalFields(t *testing.T) {
	cases := []struct {
		name         string
		planName     string
		planDesc     string
		wantDesc     string
		wantDescSent bool
	}{
		{name: "only name changed", planName: "tf-testacc-epg-gw-updated", planDesc: "desc-kept-unchanged"},
		{name: "description changed", planName: "tf-testacc-epg-gw-unit", planDesc: "desc-updated-value", wantDesc: "desc-updated-value", wantDescSent: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var updateCalls int
			var nameSent string
			var descriptionSent bool
			var descriptionValue string
			var tlsSent bool
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				switch r.Form.Get("Action") {
				case "GetEgressProxyGatewayAttribute":
					_, _ = w.Write([]byte(epgUnitGatewayJSONWithStatus("Active", "desc-kept-unchanged", `[{"Port":8080,"Protocol":"HTTP"}]`)))
				case "UpdateEgressProxyGatewayAttribute":
					updateCalls++
					nameSent = r.Form.Get("EgressProxyGatewayName")
					if values, ok := r.Form["Description"]; ok && len(values) > 0 {
						descriptionSent = true
						descriptionValue = values[0]
					}
					for key := range r.Form {
						if strings.HasPrefix(key, "TlsInterceptProperties") {
							tlsSent = true
						}
					}
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			stateValue, planValue := epgUnitGatewayUpdateStateAndPlan(t, objType, "tf-testacc-epg-gw-unit", "desc-kept-unchanged", tt.planName, tt.planDesc)
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Update(context.Background(), fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
				State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
			}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
			}
			if updateCalls != 1 || nameSent != tt.planName {
				t.Fatalf("UpdateEgressProxyGatewayAttribute calls=%d name=%q, want one call with %q", updateCalls, nameSent, tt.planName)
			}
			if descriptionSent != tt.wantDescSent || descriptionValue != tt.wantDesc {
				t.Fatalf("Description sent=%v value=%q, want sent=%v value=%q", descriptionSent, descriptionValue, tt.wantDescSent, tt.wantDesc)
			}
			if tlsSent {
				t.Fatalf("unchanged tls_intercept_properties must not be resent on update")
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayUpdateInactiveFailsFast(t *testing.T) {
	var updateCalls int
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(epgUnitGatewayJSONWithStatus("Inactive", "desc-kept-unchanged", `[{"Port":8080,"Protocol":"HTTP"}]`)))
		case "UpdateEgressProxyGatewayAttribute":
			updateCalls++
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"IncorrectStatus.EgressProxyGateway","Message":"gateway is not Active"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	stateValue, planValue := epgUnitGatewayUpdateStateAndPlan(t, objType, "tf-testacc-epg-gw-unit", "desc-kept-unchanged", "tf-testacc-epg-gw-updated", "desc-kept-unchanged")
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Update on an Inactive gateway must fail")
	}
	if updateCalls != 0 {
		t.Fatalf("UpdateEgressProxyGatewayAttribute calls = %d, want 0 on an Inactive gateway", updateCalls)
	}
	diagnostics := fmt.Sprintf("%v", resp.Diagnostics)
	if !strings.Contains(diagnostics, "Inactive") || !strings.Contains(diagnostics, "cannot be updated in place") {
		t.Fatalf("Inactive update diagnostic must be actionable: %v", resp.Diagnostics)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayUpdateConflictOnInactiveStopsRetrying(t *testing.T) {
	var getCalls, updateCalls int
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "GetEgressProxyGatewayAttribute":
			getCalls++
			status := "Active"
			if getCalls > 1 {
				status = "Inactive"
			}
			_, _ = w.Write([]byte(epgUnitGatewayJSONWithStatus(status, "desc-kept-unchanged", `[{"Port":8080,"Protocol":"HTTP"}]`)))
		case "UpdateEgressProxyGatewayAttribute":
			updateCalls++
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"IncorrectStatus.EgressProxyGateway","Message":"gateway is not Active"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	stateValue, planValue := epgUnitGatewayUpdateStateAndPlan(t, objType, "tf-testacc-epg-gw-unit", "desc-kept-unchanged", "tf-testacc-epg-gw-updated", "desc-kept-unchanged")
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Update that turns Inactive must fail")
	}
	if updateCalls != 1 {
		t.Fatalf("UpdateEgressProxyGatewayAttribute calls = %d, want bounded single attempt before failing on Inactive", updateCalls)
	}
	if diagnostics := fmt.Sprintf("%v", resp.Diagnostics); !strings.Contains(diagnostics, "Inactive") {
		t.Fatalf("conflict diagnostic must explain the Inactive terminal state: %v", resp.Diagnostics)
	}
}

func epgUnitGatewayCreateBusinessForm(form map[string][]string) map[string]string {
	params := make(map[string]string, len(form))
	for key, values := range form {
		switch key {
		case "Action", "Format", "Version", "AccessKeyId", "SignatureMethod", "SignatureVersion", "Timestamp", "SignatureNonce", "Signature", "ClientToken":
			continue
		}
		params[key] = strings.Join(values, ",")
	}
	return params
}

func epgUnitGatewayAssertReplayRequests(t *testing.T, label string, tokens []string, forms []map[string]string, wantCalls int) {
	t.Helper()
	if len(tokens) != wantCalls {
		t.Fatalf("%s: CreateEgressProxyGateway calls = %d, want %d", label, len(tokens), wantCalls)
	}
	for index, token := range tokens {
		if token == "" {
			t.Fatalf("%s: CreateEgressProxyGateway call %d carried an empty ClientToken", label, index+1)
		}
		if index > 0 && token != tokens[0] {
			t.Fatalf("%s: CreateEgressProxyGateway call %d ClientToken differs from the first attempt", label, index+1)
		}
	}
	for index := 1; index < len(forms); index++ {
		if !reflect.DeepEqual(forms[index], forms[0]) {
			t.Fatalf("%s: CreateEgressProxyGateway call %d business parameters differ from the first attempt: %v vs %v", label, index+1, forms[index], forms[0])
		}
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateUncertainOutcomeIsAmbiguous(t *testing.T) {
	cases := []struct {
		name       string
		statusCode int
		body       string
	}{
		{name: "server error", statusCode: http.StatusInternalServerError, body: `{"RequestId":"mock-request-id","Code":"InternalError","Message":"temporary server error"}`},
		{name: "missing id", statusCode: http.StatusOK, body: `{"RequestId":"mock-request-id"}`},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var createCalls, listCalls int
			var clientTokens []string
			var businessForms []map[string]string
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				switch r.Form.Get("Action") {
				case "CreateEgressProxyGateway":
					createCalls++
					clientTokens = append(clientTokens, r.Form.Get("ClientToken"))
					businessForms = append(businessForms, epgUnitGatewayCreateBusinessForm(r.Form))
					if tt.statusCode != http.StatusOK {
						w.WriteHeader(tt.statusCode)
					}
					_, _ = w.Write([]byte(tt.body))
				case "ListEgressProxyGateways":
					listCalls++
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyGateways":[],"TotalCount":0}`))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			planValue := epgUnitGatewayConfigValue(t, objType, nil)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("Create must fail with an ambiguous diagnostic")
			}
			epgUnitGatewayAssertReplayRequests(t, tt.name, clientTokens, businessForms, 3)
			if listCalls != 1 {
				t.Fatalf("ListEgressProxyGateways calls = %d, want 1 discovery call", listCalls)
			}
			detail := resp.Diagnostics.Errors()[0].Detail()
			for _, want := range []string{
				"CreateEgressProxyGateway ended ambiguously",
				"may have been created",
				"no Terraform state was recorded",
				"Read-only verification",
				"no gateway matches the requested name, VPC and configuration",
				"never adopts, updates, or recreates a gateway",
				"terraform import alicloud_epg_egress_proxy_gateway.<name> <gateway_id>",
			} {
				if !strings.Contains(detail, want) {
					t.Fatalf("ambiguous create diagnostic %q does not contain %q", detail, want)
				}
			}
			if strings.Contains(detail, "was not sent") {
				t.Fatalf("ambiguous create diagnostic must not claim the request was not sent: %q", detail)
			}
			var id types.String
			if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); !diags.HasError() && id.ValueString() != "" {
				t.Fatalf("state id = %q, want empty when no gateway exists", id.ValueString())
			}
		})
	}
}

func epgUnitGatewayListJSON(totalCount int, entries ...string) string {
	return fmt.Sprintf(`{"RequestId":"mock-request-id","EgressProxyGateways":[%s],"TotalCount":%d}`, strings.Join(entries, ","), totalCount)
}

func epgUnitGatewayListItemJSON(id string, createdAt int64) string {
	return fmt.Sprintf(`{"EgressProxyGatewayId":%q,"EgressProxyGatewayName":"tf-testacc-epg-gw-unit","VpcId":"vpc-unit","EgressProxyConfigurationId":"epc-unit","Description":"","ResourceGroupId":"","CreateTime":%d}`, id, createdAt)
}

func epgUnitGatewayListItemWithoutCreateTimeJSON(id string) string {
	return fmt.Sprintf(`{"EgressProxyGatewayId":%q,"EgressProxyGatewayName":"tf-testacc-epg-gw-unit","VpcId":"vpc-unit","EgressProxyConfigurationId":"epc-unit","Description":"","ResourceGroupId":""}`, id)
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateUncertainOutcomeDoesNotAdoptAnotherRequestGateway(t *testing.T) {
	recent := time.Now().UnixMilli()
	cases := []struct {
		name            string
		timeout         bool
		wantCreateCalls int
		listResponse    func() string
		wantDetail      []string
	}{
		{
			name:            "server error with gateway created 30s earlier by another request",
			wantCreateCalls: 3,
			listResponse: func() string {
				return epgUnitGatewayListJSON(1, epgUnitGatewayListItemJSON("gw-earlier", time.Now().Add(-30*time.Second).UnixMilli()))
			},
			wantDetail: []string{"Read-only verification", "gw-earlier", "matching the create request", "never adopts, updates, or recreates a gateway"},
		},
		{
			name:    "timeout with a gateway created concurrently by another request",
			timeout: true,
			listResponse: func() string {
				return epgUnitGatewayListJSON(1, epgUnitGatewayListItemJSON("gw-concurrent", recent))
			},
			wantDetail: []string{"Read-only verification", "gw-concurrent", "matching the create request", "never adopts, updates, or recreates a gateway"},
		},
		{
			name:            "matching candidate plus candidate without CreateTime",
			wantCreateCalls: 3,
			listResponse: func() string {
				return epgUnitGatewayListJSON(2,
					epgUnitGatewayListItemJSON("gw-known", recent),
					epgUnitGatewayListItemWithoutCreateTimeJSON("gw-notime"))
			},
			wantDetail: []string{"gw-known", "matching the create request", "gw-notime", "CreateTime unavailable", "never adopts, updates, or recreates a gateway"},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var createCalls, listCalls, writeCalls int32
			var clientTokens []string
			var businessForms []map[string]string
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				switch r.Form.Get("Action") {
				case "CreateEgressProxyGateway":
					atomic.AddInt32(&createCalls, 1)
					clientTokens = append(clientTokens, r.Form.Get("ClientToken"))
					businessForms = append(businessForms, epgUnitGatewayCreateBusinessForm(r.Form))
					if tt.timeout {
						select {
						case <-r.Context().Done():
						case <-time.After(5 * time.Second):
						}
						return
					}
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InternalError","Message":"temporary server error"}`))
				case "ListEgressProxyGateways":
					atomic.AddInt32(&listCalls, 1)
					if got := r.Form.Get("EgressProxyGatewayNames.1"); got != "tf-testacc-epg-gw-unit" {
						t.Errorf("EgressProxyGatewayNames.1 = %q, want the requested gateway name", got)
					}
					if got := r.Form.Get("VpcIds.1"); got != "vpc-unit" {
						t.Errorf("VpcIds.1 = %q, want the requested VPC", got)
					}
					if got := r.Form.Get("EgressProxyConfigurationIds.1"); got != "epc-unit" {
						t.Errorf("EgressProxyConfigurationIds.1 = %q, want the requested configuration", got)
					}
					_, _ = w.Write([]byte(tt.listResponse()))
				case "GetEgressProxyGatewayAttribute":
					id := r.Form.Get("EgressProxyGatewayId")
					payload := strings.ReplaceAll(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`), `"gw-unit"`, `"`+id+`"`)
					_, _ = w.Write([]byte(payload))
				case "UpdateEgressProxyGatewayAttribute", "TagResources", "UntagResources", "MoveResourceGroup", "DeleteEgressProxyGateway":
					atomic.AddInt32(&writeCalls, 1)
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"unexpected write"}`))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			planOverrides := map[string]tftypes.Value(nil)
			if tt.timeout {
				timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
				if !ok {
					t.Fatalf("timeouts type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
				}
				timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
				for name, attributeType := range timeoutsType.AttributeTypes {
					if name == "create" {
						timeoutValues[name] = tftypes.NewValue(attributeType, "800ms")
						continue
					}
					timeoutValues[name] = tftypes.NewValue(attributeType, nil)
				}
				planOverrides = map[string]tftypes.Value{"timeouts": tftypes.NewValue(timeoutsType, timeoutValues)}
			}
			planValue := epgUnitGatewayConfigValue(t, objType, planOverrides)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("Create must fail with an ambiguous diagnostic instead of adopting another gateway")
			}
			if tt.wantCreateCalls > 0 {
				epgUnitGatewayAssertReplayRequests(t, tt.name, clientTokens, businessForms, tt.wantCreateCalls)
			} else if got := int(atomic.LoadInt32(&createCalls)); got < 1 || got > 3 {
				t.Fatalf("CreateEgressProxyGateway calls = %d, want a bounded replay within the create timeout", got)
			}
			if got := atomic.LoadInt32(&listCalls); got != 1 {
				t.Fatalf("ListEgressProxyGateways calls = %d, want 1 read-only verification", got)
			}
			if got := atomic.LoadInt32(&writeCalls); got != 0 {
				t.Fatalf("Create wrote to a gateway it could not prove it created: %d write calls", got)
			}
			detail := resp.Diagnostics.Errors()[0].Detail()
			for _, want := range append([]string{
				"CreateEgressProxyGateway ended ambiguously",
				"no Terraform state was recorded",
				"terraform import alicloud_epg_egress_proxy_gateway.<name> <gateway_id>",
			}, tt.wantDetail...) {
				if !strings.Contains(detail, want) {
					t.Fatalf("ambiguous create diagnostic %q does not contain %q", detail, want)
				}
			}
			ctx := context.Background()
			var id, gatewayID types.String
			if diags := resp.State.GetAttribute(ctx, path.Root("id"), &id); !diags.HasError() && id.ValueString() != "" {
				t.Fatalf("state id = %q, want empty when ownership is not proven", id.ValueString())
			}
			if diags := resp.State.GetAttribute(ctx, path.Root("egress_proxy_gateway_id"), &gatewayID); !diags.HasError() && gatewayID.ValueString() != "" {
				t.Fatalf("state egress_proxy_gateway_id = %q, want empty when ownership is not proven", gatewayID.ValueString())
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateUncertainOutcomeRejectsMultipleMatches(t *testing.T) {
	recent := time.Now().UnixMilli()
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "CreateEgressProxyGateway":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InternalError","Message":"temporary server error"}`))
		case "ListEgressProxyGateways":
			_, _ = w.Write([]byte(epgUnitGatewayListJSON(2, epgUnitGatewayListItemJSON("gw-a", recent), epgUnitGatewayListItemJSON("gw-b", recent))))
		case "GetEgressProxyGatewayAttribute":
			id := r.Form.Get("EgressProxyGatewayId")
			payload := strings.ReplaceAll(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`), `"gw-unit"`, `"`+id+`"`)
			_, _ = w.Write([]byte(payload))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	planValue := epgUnitGatewayConfigValue(t, objType, nil)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must not adopt when several gateways share the create scope")
	}
	detail := resp.Diagnostics.Errors()[0].Detail()
	for _, want := range []string{
		"Read-only verification",
		"observed candidate gateways",
		"gw-a",
		"gw-b",
		"never adopts, updates, or recreates a gateway",
	} {
		if !strings.Contains(detail, want) {
			t.Fatalf("ambiguous create diagnostic %q does not contain %q", detail, want)
		}
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); !diags.HasError() && id.ValueString() != "" {
		t.Fatalf("state id = %q, want empty when several gateways match", id.ValueString())
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateUncertainOutcomeDiscoveryRejectsUnsafeMatches(t *testing.T) {
	recent := time.Now().UnixMilli()
	cases := []struct {
		name       string
		respond    func(t *testing.T, w http.ResponseWriter, r *http.Request)
		getFails   bool
		wantDetail []string
	}{
		{
			name: "list failure",
			respond: func(t *testing.T, w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"list failed"}`))
			},
			wantDetail: []string{"listing gateways failed"},
		},
		{
			name: "incomplete list",
			respond: func(t *testing.T, w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(epgUnitGatewayListJSON(2, epgUnitGatewayListItemJSON("gw-partial", recent))))
			},
			wantDetail: []string{"the gateway list may be incomplete"},
		},
		{
			name: "candidate attributes differ",
			respond: func(t *testing.T, w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(epgUnitGatewayListJSON(1, epgUnitGatewayListItemJSON("gw-other", recent))))
			},
			wantDetail: []string{"gw-other", "attributes differ from the create request"},
		},
		{
			name: "candidate read fails",
			respond: func(t *testing.T, w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(epgUnitGatewayListJSON(1, epgUnitGatewayListItemJSON("gw-unreadable", recent))))
			},
			getFails:   true,
			wantDetail: []string{"gw-unreadable", "read failed"},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				switch r.Form.Get("Action") {
				case "CreateEgressProxyGateway":
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InternalError","Message":"temporary server error"}`))
				case "ListEgressProxyGateways":
					tt.respond(t, w, r)
				case "GetEgressProxyGatewayAttribute":
					if tt.getFails {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"read failed"}`))
						return
					}
					id := r.Form.Get("EgressProxyGatewayId")
					payload := strings.ReplaceAll(epgUnitGatewayJSON(`[{"Port":9090,"Protocol":"HTTPS"}]`), `"gw-unit"`, `"`+id+`"`)
					_, _ = w.Write([]byte(payload))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			planValue := epgUnitGatewayConfigValue(t, objType, nil)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("Create must not adopt when read-only verification cannot confirm the gateway")
			}
			detail := resp.Diagnostics.Errors()[0].Detail()
			for _, want := range tt.wantDetail {
				if !strings.Contains(detail, want) {
					t.Fatalf("ambiguous create diagnostic %q does not contain %q", detail, want)
				}
			}
			var id types.String
			if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); !diags.HasError() && id.ValueString() != "" {
				t.Fatalf("state id = %q, want empty when read-only verification is inconclusive", id.ValueString())
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateTimeoutStillDiscovers(t *testing.T) {
	var listCalls, writeCalls int32
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "CreateEgressProxyGateway":
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
		case "ListEgressProxyGateways":
			atomic.AddInt32(&listCalls, 1)
			_, _ = w.Write([]byte(epgUnitGatewayListJSON(1, epgUnitGatewayListItemJSON("gw-unit", time.Now().UnixMilli()))))
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`)))
		case "UpdateEgressProxyGatewayAttribute", "TagResources", "MoveResourceGroup", "DeleteEgressProxyGateway":
			atomic.AddInt32(&writeCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"unexpected write"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
	}
	timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name, attributeType := range timeoutsType.AttributeTypes {
		if name == "create" {
			timeoutValues[name] = tftypes.NewValue(attributeType, "800ms")
			continue
		}
		timeoutValues[name] = tftypes.NewValue(attributeType, nil)
	}
	planValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
		"timeouts": tftypes.NewValue(timeoutsType, timeoutValues),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if atomic.LoadInt32(&listCalls) != 1 {
		t.Fatalf("ListEgressProxyGateways calls = %d, want 1 read-only verification after the create timeout", listCalls)
	}
	if atomic.LoadInt32(&writeCalls) != 0 {
		t.Fatalf("Create wrote to a gateway whose creation by this request is unproven: %d write calls", writeCalls)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail with an ambiguous diagnostic after the timeout")
	}
	combined := make([]string, 0, len(resp.Diagnostics.Errors())*2)
	for _, diag := range resp.Diagnostics.Errors() {
		combined = append(combined, diag.Summary(), diag.Detail())
	}
	text := strings.Join(combined, "\n")
	for _, want := range []string{"gw-unit", "Read-only verification", "never adopts, updates, or recreates a gateway"} {
		if !strings.Contains(text, want) {
			t.Fatalf("diagnostics %q must contain %q", text, want)
		}
	}
	var id, gatewayID types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); !diags.HasError() && id.ValueString() != "" {
		t.Fatalf("state id = %q, want empty when the timeout leaves ownership unproven", id.ValueString())
	}
	if diags := resp.State.GetAttribute(context.Background(), path.Root("egress_proxy_gateway_id"), &gatewayID); !diags.HasError() && gatewayID.ValueString() != "" {
		t.Fatalf("state egress_proxy_gateway_id = %q, want empty when the timeout leaves ownership unproven", gatewayID.ValueString())
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateRejectedIsDefinitive(t *testing.T) {
	var createCalls int
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		createCalls++
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"bad gateway request"}`))
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	planValue := epgUnitGatewayConfigValue(t, objType, nil)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail on a rejected request")
	}
	if createCalls != 1 {
		t.Fatalf("CreateEgressProxyGateway calls = %d, want 1 for a definitive 4xx rejection", createCalls)
	}
	detail := resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "InvalidParameter") || strings.Contains(detail, "may have been created") {
		t.Fatalf("definitive rejection diagnostic = %q, want InvalidParameter without ambiguity", detail)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayModifyPlanRejectsEmptyListenersOnReplace(t *testing.T) {
	r, resourceSchema, objType := epgUnitGatewaySchema(t)
	modifier, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
	emptyListeners := tftypes.NewValue(listenersType, []tftypes.Value{})
	stateOverrides := map[string]tftypes.Value{
		"id":                            tftypes.NewValue(tftypes.String, "gw-unit"),
		"egress_proxy_gateway_id":       tftypes.NewValue(tftypes.String, "gw-unit"),
		"status":                        tftypes.NewValue(tftypes.String, "Active"),
		"vpc_id":                        tftypes.NewValue(tftypes.String, "vpc-unit"),
		"egress_proxy_configuration_id": tftypes.NewValue(tftypes.String, "epc-unit"),
		"resource_group_id":             tftypes.NewValue(tftypes.String, "rg-unit"),
		"listener_properties":           tftypes.NewValue(listenersType, epgUnitGatewayListenerValues(listenerType, []int64{8080})),
	}
	stateValue := epgUnitGatewayConfigValue(t, objType, stateOverrides)

	inPlaceOverrides := make(map[string]tftypes.Value, len(stateOverrides))
	for key, value := range stateOverrides {
		inPlaceOverrides[key] = value
	}
	inPlaceOverrides["listener_properties"] = emptyListeners
	inPlacePlan := epgUnitGatewayConfigValue(t, objType, inPlaceOverrides)
	inPlaceResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: inPlacePlan}}
	modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: inPlacePlan},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, inPlaceResp)
	if inPlaceResp.Diagnostics.HasError() {
		t.Fatalf("in-place listener removal must be allowed: %v", inPlaceResp.Diagnostics)
	}

	replaceOverrides := make(map[string]tftypes.Value, len(inPlaceOverrides))
	for key, value := range inPlaceOverrides {
		replaceOverrides[key] = value
	}
	replaceOverrides["vpc_id"] = tftypes.NewValue(tftypes.String, "vpc-other")
	replacePlan := epgUnitGatewayConfigValue(t, objType, replaceOverrides)
	replaceResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: replacePlan}}
	modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: replacePlan},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, replaceResp)
	if !replaceResp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", replaceResp.Diagnostics), "listener_properties must contain at least one listener") {
		t.Fatalf("replacement with empty listener_properties must be rejected at plan: %v", replaceResp.Diagnostics)
	}

	createResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: inPlacePlan}}
	modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: inPlacePlan},
		State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)},
	}, createResp)
	if !createResp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", createResp.Diagnostics), "listener_properties must contain at least one listener") {
		t.Fatalf("create with empty listener_properties must be rejected at plan: %v", createResp.Diagnostics)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateSendsTLSAndAppliesDefaultPool(t *testing.T) {
	var createForm map[string][]string
	var updateForms []map[string][]string
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		form := make(map[string][]string)
		for key, values := range r.Form {
			form[key] = append([]string(nil), values...)
		}
		switch r.Form.Get("Action") {
		case "CreateEgressProxyGateway":
			createForm = form
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyGatewayId":"gw-unit"}`))
		case "UpdateEgressProxyGatewayAttribute":
			updateForms = append(updateForms, form)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(epgUnitGatewayJSONWithStatus("Active", "", `[{"Port":8080,"Protocol":"HTTP"}]`)))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	planValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
		"tls_intercept_properties":        epgUnitGatewayTLSValue(t, objType, "enable", "cert-unit"),
		"default_egress_proxy_ip_pool_id": tftypes.NewValue(tftypes.String, "eppool-unit"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	if len(createForm["TlsInterceptProperties.TlsInterceptMode"]) != 1 || createForm["TlsInterceptProperties.TlsInterceptMode"][0] != "enable" {
		t.Fatalf("Create TLS mode = %v, want enable", createForm["TlsInterceptProperties.TlsInterceptMode"])
	}
	if len(createForm["TlsInterceptProperties.PrivateCaCertificateId"]) != 1 || createForm["TlsInterceptProperties.PrivateCaCertificateId"][0] != "cert-unit" {
		t.Fatalf("Create TLS certificate = %v, want cert-unit", createForm["TlsInterceptProperties.PrivateCaCertificateId"])
	}
	foundPool := false
	for _, form := range updateForms {
		if len(form["DefaultEgressProxyIpPoolId"]) == 1 && form["DefaultEgressProxyIpPoolId"][0] == "eppool-unit" {
			foundPool = true
		}
	}
	if !foundPool {
		t.Fatalf("post-create update requests %v did not apply default_egress_proxy_ip_pool_id", updateForms)
	}
}

func epgUnitGatewayTLSObjectValue(t *testing.T, objType tftypes.Object, mode, cert tftypes.Value) tftypes.Value {
	t.Helper()
	tlsType, ok := objType.AttributeTypes["tls_intercept_properties"].(tftypes.Object)
	if !ok {
		t.Fatalf("tls_intercept_properties type is %T, want tftypes.Object", objType.AttributeTypes["tls_intercept_properties"])
	}
	return tftypes.NewValue(tlsType, map[string]tftypes.Value{
		"tls_intercept_mode":        mode,
		"private_ca_certificate_id": cert,
	})
}

func TestUnitEpgEgressProxyGatewayTLSValidator(t *testing.T) {
	_, resourceSchema, _ := epgUnitGatewaySchema(t)
	tlsAttr, ok := resourceSchema.Attributes["tls_intercept_properties"].(fwschema.ObjectAttribute)
	if !ok {
		t.Fatalf("tls_intercept_properties is %T, want resource/schema.ObjectAttribute", resourceSchema.Attributes["tls_intercept_properties"])
	}
	tlsAttrTypes := tlsAttr.AttributeTypes
	cases := []struct {
		name      string
		mode      attr.Value
		cert      attr.Value
		wantError bool
	}{
		{name: "enable with certificate", mode: types.StringValue("enable"), cert: types.StringValue("cert-unit")},
		{name: "enable with empty certificate", mode: types.StringValue("enable"), cert: types.StringValue(""), wantError: true},
		{name: "enable with omitted certificate", mode: types.StringValue("enable"), cert: types.StringNull(), wantError: true},
		{name: "disable with empty certificate", mode: types.StringValue("disable"), cert: types.StringValue("")},
		{name: "disable with omitted certificate", mode: types.StringValue("disable"), cert: types.StringNull()},
		{name: "disable with certificate", mode: types.StringValue("disable"), cert: types.StringValue("cert-unit"), wantError: true},
		{name: "unknown certificate is deferred", mode: types.StringValue("disable"), cert: types.StringUnknown()},
		{name: "missing mode", mode: types.StringNull(), cert: types.StringValue(""), wantError: true},
		{name: "unsupported mode", mode: types.StringValue("enabled"), cert: types.StringValue(""), wantError: true},
		{name: "unknown mode is deferred", mode: types.StringUnknown(), cert: types.StringNull()},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			object, diags := types.ObjectValue(tlsAttrTypes, map[string]attr.Value{
				"tls_intercept_mode":        tt.mode,
				"private_ca_certificate_id": tt.cert,
			})
			if diags.HasError() {
				t.Fatalf("building tls object: %v", diags)
			}
			resp := &validator.ObjectResponse{}
			for _, objectValidator := range tlsAttr.Validators {
				objectValidator.ValidateObject(context.Background(), validator.ObjectRequest{Path: path.Root("tls_intercept_properties"), ConfigValue: object}, resp)
			}
			if resp.Diagnostics.HasError() != tt.wantError {
				t.Fatalf("TLS validator error=%v, want %v (%v)", resp.Diagnostics.HasError(), tt.wantError, resp.Diagnostics)
			}
		})
	}
}

func TestUnitEpgEgressProxyGatewayTLSDisableReadbackPreservesConfiguredPresence(t *testing.T) {
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		if r.Form.Get("Action") != "GetEgressProxyGatewayAttribute" {
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
		}
		_, _ = w.Write([]byte(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`)))
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	cases := []struct {
		name     string
		priorTLS tftypes.Value
		wantCert types.String
	}{
		{
			name:     "omitted certificate stays null",
			priorTLS: epgUnitGatewayTLSObjectValue(t, objType, tftypes.NewValue(tftypes.String, "disable"), tftypes.NewValue(tftypes.String, nil)),
			wantCert: types.StringNull(),
		},
		{
			name:     "explicit empty certificate stays empty",
			priorTLS: epgUnitGatewayTLSValue(t, objType, "disable", ""),
			wantCert: types.StringValue(""),
		},
		{
			name:     "omitted tls object reads back empty certificate",
			priorTLS: tftypes.NewValue(objType.AttributeTypes["tls_intercept_properties"], nil),
			wantCert: types.StringValue(""),
		},
		{
			name:     "stale certificate is cleared on disable",
			priorTLS: epgUnitGatewayTLSValue(t, objType, "enable", "cert-unit"),
			wantCert: types.StringValue(""),
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			stateValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"id":                       tftypes.NewValue(tftypes.String, "gw-unit"),
				"egress_proxy_gateway_id":  tftypes.NewValue(tftypes.String, "gw-unit"),
				"tls_intercept_properties": tt.priorTLS,
			})
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
			}
			var tls types.Object
			if diags := resp.State.GetAttribute(context.Background(), path.Root("tls_intercept_properties"), &tls); diags.HasError() {
				t.Fatalf("read state tls_intercept_properties: %v", diags)
			}
			mode := tls.Attributes()["tls_intercept_mode"].(types.String)
			if mode.ValueString() != "disable" {
				t.Fatalf("tls_intercept_mode = %q, want disable", mode.ValueString())
			}
			cert := tls.Attributes()["private_ca_certificate_id"].(types.String)
			if cert.IsNull() != tt.wantCert.IsNull() || (!cert.IsNull() && cert.ValueString() != tt.wantCert.ValueString()) {
				t.Fatalf("private_ca_certificate_id = %v, want %v", cert, tt.wantCert)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateFailureAfterIdPreservesStateAndReportsId(t *testing.T) {
	cases := []struct {
		name        string
		failAction  string
		plan        func(t *testing.T, objType tftypes.Object) tftypes.Value
		wantSummary string
	}{
		{
			name:       "listener batch failure",
			failAction: "UpdateEgressProxyGatewayAttribute",
			plan: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				t.Helper()
				listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
				ports := make([]int64, 0, 21)
				for port := int64(9000); port < 9021; port++ {
					ports = append(ports, port)
				}
				return epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
					"listener_properties": tftypes.NewValue(listenersType, epgUnitGatewayListenerValues(listenerType, ports)),
				})
			},
			wantSummary: "adding listener_properties beyond the first 20",
		},
		{
			name:       "default ip pool failure",
			failAction: "UpdateEgressProxyGatewayAttribute",
			plan: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				t.Helper()
				return epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
					"default_egress_proxy_ip_pool_id": tftypes.NewValue(tftypes.String, "eppool-unit"),
				})
			},
			wantSummary: "applying default_egress_proxy_ip_pool_id",
		},
		{
			name:       "tags failure",
			failAction: "TagResources",
			plan: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				t.Helper()
				tagsType, ok := objType.AttributeTypes["tags"].(tftypes.Map)
				if !ok {
					t.Fatalf("tags type is %T, want tftypes.Map", objType.AttributeTypes["tags"])
				}
				values := make(map[string]tftypes.Value, 21)
				for index := 0; index < 21; index++ {
					values[fmt.Sprintf("k-%02d", index)] = tftypes.NewValue(tftypes.String, "v")
				}
				return epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
					"tags": tftypes.NewValue(tagsType, values),
				})
			},
			wantSummary: "writing tags",
		},
		{
			name:       "wait for active failure",
			failAction: "GetEgressProxyGatewayAttribute",
			plan: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				t.Helper()
				return epgUnitGatewayConfigValue(t, objType, nil)
			},
			wantSummary: "waiting for status Active",
		},
		{
			name:       "post create describe failure",
			failAction: "GetEgressProxyGatewayAttributeAfterActive",
			plan: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				t.Helper()
				return epgUnitGatewayConfigValue(t, objType, nil)
			},
			wantSummary: "after create",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var getCalls int32
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				action := r.Form.Get("Action")
				switch {
				case action == "CreateEgressProxyGateway":
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyGatewayId":"gw-unit"}`))
				case action == "GetEgressProxyGatewayAttribute":
					if tt.failAction == "GetEgressProxyGatewayAttribute" || (tt.failAction == "GetEgressProxyGatewayAttributeAfterActive" && atomic.AddInt32(&getCalls, 1) > 1) {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"IllegalParam.EgressProxyGatewayId","Message":"bad gateway id"}`))
						return
					}
					_, _ = w.Write([]byte(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`)))
				case action == tt.failAction:
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"bad request"}`))
				default:
					t.Errorf("unexpected action %q", action)
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			planValue := tt.plan(t, objType)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("Create must fail for %s", tt.name)
			}
			parts := make([]string, 0, len(resp.Diagnostics.Errors())*2)
			for _, diag := range resp.Diagnostics.Errors() {
				parts = append(parts, diag.Summary(), diag.Detail())
			}
			text := strings.Join(parts, "\n")
			for _, want := range []string{tt.wantSummary, "gw-unit", "terraform import alicloud_epg_egress_proxy_gateway.<name> gw-unit"} {
				if !strings.Contains(text, want) {
					t.Fatalf("diagnostics %q do not contain %q", text, want)
				}
			}
			ctx := context.Background()
			var id, gatewayID types.String
			if diags := resp.State.GetAttribute(ctx, path.Root("id"), &id); diags.HasError() {
				t.Fatalf("state id: %v", diags)
			}
			if diags := resp.State.GetAttribute(ctx, path.Root("egress_proxy_gateway_id"), &gatewayID); diags.HasError() {
				t.Fatalf("state egress_proxy_gateway_id: %v", diags)
			}
			if id.ValueString() != "gw-unit" || gatewayID.ValueString() != "gw-unit" {
				t.Fatalf("state id=%q egress_proxy_gateway_id=%q, want gw-unit", id.ValueString(), gatewayID.ValueString())
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayUpdateConflictRecoversWithinTimeout(t *testing.T) {
	var updateCalls int32
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(epgUnitGatewayJSONWithStatus("Active", "desc-kept-unchanged", `[{"Port":8080,"Protocol":"HTTP"}]`)))
		case "UpdateEgressProxyGatewayAttribute":
			if atomic.AddInt32(&updateCalls, 1) == 1 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"IncorrectStatus.EgressProxyGateway","Message":"gateway is busy"}`))
				return
			}
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	stateValue, planValue := epgUnitGatewayUpdateStateAndPlan(t, objType, "tf-testacc-epg-gw-unit", "desc-kept-unchanged", "tf-testacc-epg-gw-updated", "desc-kept-unchanged")
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&updateCalls); got != 2 {
		t.Fatalf("UpdateEgressProxyGatewayAttribute calls = %d, want 2 after one conflict retry", got)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayResourceGroupMovesInPlace(t *testing.T) {
	r, resourceSchema, objType := epgUnitGatewaySchema(t)
	rgAttr, ok := resourceSchema.Attributes["resource_group_id"].(fwschema.StringAttribute)
	if !ok {
		t.Fatalf("resource_group_id is %T, want resource/schema.StringAttribute", resourceSchema.Attributes["resource_group_id"])
	}
	planCheckState := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, "gw-unit"),
		"resource_group_id": tftypes.NewValue(tftypes.String, "rg-old"),
	})
	for _, modifier := range rgAttr.PlanModifiers {
		modifierResp := &planmodifier.StringResponse{}
		modifier.PlanModifyString(context.Background(), planmodifier.StringRequest{
			Path:        path.Root("resource_group_id"),
			ConfigValue: types.StringValue("rg-new"),
			PlanValue:   types.StringValue("rg-new"),
			StateValue:  types.StringValue("rg-old"),
			State:       tfsdk.State{Schema: resourceSchema, Raw: planCheckState},
		}, modifierResp)
		if modifierResp.RequiresReplace {
			t.Fatal("resource_group_id must not require replacement when changed")
		}
	}

	modifyPlan, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
	stateOverrides := map[string]tftypes.Value{
		"id":                            tftypes.NewValue(tftypes.String, "gw-unit"),
		"egress_proxy_gateway_id":       tftypes.NewValue(tftypes.String, "gw-unit"),
		"status":                        tftypes.NewValue(tftypes.String, "Active"),
		"vpc_id":                        tftypes.NewValue(tftypes.String, "vpc-unit"),
		"egress_proxy_configuration_id": tftypes.NewValue(tftypes.String, "epc-unit"),
		"resource_group_id":             tftypes.NewValue(tftypes.String, "rg-old"),
		"listener_properties":           tftypes.NewValue(listenersType, epgUnitGatewayListenerValues(listenerType, []int64{8080})),
	}
	planOverrides := make(map[string]tftypes.Value, len(stateOverrides))
	for key, value := range stateOverrides {
		planOverrides[key] = value
	}
	planOverrides["resource_group_id"] = tftypes.NewValue(tftypes.String, "rg-new")
	planOverrides["listener_properties"] = tftypes.NewValue(listenersType, []tftypes.Value{})
	stateValue := epgUnitGatewayConfigValue(t, objType, stateOverrides)
	planValue := epgUnitGatewayConfigValue(t, objType, planOverrides)
	planResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	modifyPlan.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, planResp)
	if planResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan must treat a resource_group_id change as an in-place update: %v", planResp.Diagnostics)
	}

	var moveForms []map[string][]string
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyGatewayId":"gw-unit","EgressProxyGatewayName":"tf-testacc-epg-gw-unit","VpcId":"vpc-unit","EgressProxyConfigurationId":"epc-unit","ResourceGroupId":"rg-new","Status":"Active","DnsName":"gw-unit.example.aliyuncs.com","CreateTime":1767000000000,"ZoneMappings":[{"ZoneId":"cn-hangzhou-a","VSwitchId":"vsw-a"}],"ListenerProperties":[{"Port":8080,"Protocol":"HTTP"}],"TlsInterceptProperties":{"TlsInterceptMode":"disable"},"Tags":[]}`))
		case "MoveResourceGroup":
			form := make(map[string][]string)
			for key, values := range r.Form {
				form[key] = append([]string(nil), values...)
			}
			moveForms = append(moveForms, form)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	updateResource, updateSchema, updateType := epgUnitGatewayResourceWithClient(t, apiClient)
	updateStateValue := epgUnitGatewayConfigValue(t, updateType, stateOverrides)
	updatePlanOverrides := make(map[string]tftypes.Value, len(stateOverrides))
	for key, value := range stateOverrides {
		updatePlanOverrides[key] = value
	}
	updatePlanOverrides["resource_group_id"] = tftypes.NewValue(tftypes.String, "rg-new")
	updatePlanValue := epgUnitGatewayConfigValue(t, updateType, updatePlanOverrides)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: updateSchema, Raw: updateStateValue}}
	updateResource.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: updateSchema, Raw: updatePlanValue},
		State: tfsdk.State{Schema: updateSchema, Raw: updateStateValue},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}
	if len(moveForms) != 1 {
		t.Fatalf("MoveResourceGroup calls = %d, want 1", len(moveForms))
	}
	if got := moveForms[0]["ResourceType"]; len(got) != 1 || got[0] != "EgressProxyGateway" {
		t.Fatalf("MoveResourceGroup ResourceType = %v, want EgressProxyGateway", got)
	}
	if got := moveForms[0]["ResourceId"]; len(got) != 1 || got[0] != "gw-unit" {
		t.Fatalf("MoveResourceGroup ResourceId = %v, want gw-unit", got)
	}
	if got := moveForms[0]["NewResourceGroupId"]; len(got) != 1 || got[0] != "rg-new" {
		t.Fatalf("MoveResourceGroup NewResourceGroupId = %v, want rg-new", got)
	}
	var resourceGroupId types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("resource_group_id"), &resourceGroupId); diags.HasError() {
		t.Fatalf("reading resource_group_id after move: %v", diags)
	}
	if resourceGroupId.ValueString() != "rg-new" {
		t.Fatalf("state resource_group_id = %q, want rg-new", resourceGroupId.ValueString())
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayUpdateConflictThenDeterministicErrorSurfacesFinalError(t *testing.T) {
	var updateCalls int32
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(epgUnitGatewayJSONWithStatus("Active", "desc-kept-unchanged", `[{"Port":8080,"Protocol":"HTTP"}]`)))
		case "UpdateEgressProxyGatewayAttribute":
			if atomic.AddInt32(&updateCalls, 1) == 1 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"IncorrectStatus.EgressProxyGateway","Message":"gateway is busy"}`))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"invalid gateway update"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	stateValue, planValue := epgUnitGatewayUpdateStateAndPlan(t, objType, "tf-testacc-epg-gw-unit", "desc-kept-unchanged", "tf-testacc-epg-gw-updated", "desc-kept-unchanged")
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Update must fail when the retried request returns a deterministic error")
	}
	diagnostics := fmt.Sprintf("%v", resp.Diagnostics)
	if !strings.Contains(diagnostics, "InvalidParameter") {
		t.Fatalf("diagnostics must surface the final deterministic error: %v", resp.Diagnostics)
	}
	if strings.Contains(diagnostics, "kept returning IncorrectStatus") {
		t.Fatalf("diagnostics must not replace a deterministic error with the conflict message: %v", resp.Diagnostics)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateRetriesDependencyStatus(t *testing.T) {
	var createCalls int32
	var clientTokens []string
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "CreateEgressProxyGateway":
			clientTokens = append(clientTokens, r.Form.Get("ClientToken"))
			if atomic.AddInt32(&createCalls, 1) == 1 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"IncorrectStatus.EgressProxyConfiguration","Message":"configuration is busy"}`))
				return
			}
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyGatewayId":"gw-unit"}`))
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`)))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	planValue := epgUnitGatewayConfigValue(t, objType, nil)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create must retry the transient dependency status: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&createCalls); got != 2 {
		t.Fatalf("CreateEgressProxyGateway calls = %d, want 2 after one transient dependency status", got)
	}
	if len(clientTokens) != 2 || clientTokens[0] == "" || clientTokens[0] != clientTokens[1] {
		t.Fatalf("CreateEgressProxyGateway retries must reuse the same ClientToken, got %v", clientTokens)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateReplaysSameRequestAfterUnknownOutcome(t *testing.T) {
	cases := []struct {
		name         string
		timeout      string
		firstAttempt func(w http.ResponseWriter, r *http.Request)
	}{
		{
			name:    "lost response",
			timeout: "15s",
			firstAttempt: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				select {
				case <-r.Context().Done():
				case <-time.After(10 * time.Second):
				}
			},
		},
		{
			name: "server error",
			firstAttempt: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InternalError","Message":"temporary server error"}`))
			},
		},
		{
			name: "missing id",
			firstAttempt: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
			},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var createCalls int32
			var clientTokens []string
			var businessForms []map[string]string
			var createdIDs []string
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				switch r.Form.Get("Action") {
				case "CreateEgressProxyGateway":
					call := atomic.AddInt32(&createCalls, 1)
					clientTokens = append(clientTokens, r.Form.Get("ClientToken"))
					businessForms = append(businessForms, epgUnitGatewayCreateBusinessForm(r.Form))
					if call == 1 {
						tt.firstAttempt(w, r)
						return
					}
					createdIDs = append(createdIDs, "gw-replayed")
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyGatewayId":"gw-replayed"}`))
				case "GetEgressProxyGatewayAttribute":
					payload := strings.ReplaceAll(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`), `"gw-unit"`, `"gw-replayed"`)
					_, _ = w.Write([]byte(payload))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			var overrides map[string]tftypes.Value
			if tt.timeout != "" {
				timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
				if !ok {
					t.Fatalf("timeouts type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
				}
				timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
				for name, attributeType := range timeoutsType.AttributeTypes {
					if name == "create" {
						timeoutValues[name] = tftypes.NewValue(attributeType, tt.timeout)
						continue
					}
					timeoutValues[name] = tftypes.NewValue(attributeType, nil)
				}
				overrides = map[string]tftypes.Value{"timeouts": tftypes.NewValue(timeoutsType, timeoutValues)}
			}
			planValue := epgUnitGatewayConfigValue(t, objType, overrides)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
			}
			epgUnitGatewayAssertReplayRequests(t, tt.name, clientTokens, businessForms, 2)
			if len(createdIDs) != 1 || createdIDs[0] != "gw-replayed" {
				t.Fatalf("successful replays returned gateway ids %v, want exactly one gw-replayed gateway", createdIDs)
			}
			var id, gatewayID types.String
			if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() || id.ValueString() != "gw-replayed" {
				t.Fatalf("state id = %q (diags %v), want gw-replayed", id.ValueString(), diags)
			}
			if diags := resp.State.GetAttribute(context.Background(), path.Root("egress_proxy_gateway_id"), &gatewayID); diags.HasError() || gatewayID.ValueString() != "gw-replayed" {
				t.Fatalf("state egress_proxy_gateway_id = %q (diags %v), want gw-replayed", gatewayID.ValueString(), diags)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateKeepsThrottlingRetry(t *testing.T) {
	var createCalls int32
	var clientTokens []string
	var businessForms []map[string]string
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "CreateEgressProxyGateway":
			call := atomic.AddInt32(&createCalls, 1)
			clientTokens = append(clientTokens, r.Form.Get("ClientToken"))
			businessForms = append(businessForms, epgUnitGatewayCreateBusinessForm(r.Form))
			if call == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"Throttling","Message":"request was throttled"}`))
				return
			}
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyGatewayId":"gw-unit"}`))
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`)))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	planValue := epgUnitGatewayConfigValue(t, objType, nil)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create must retry the throttled request: %v", resp.Diagnostics)
	}
	epgUnitGatewayAssertReplayRequests(t, "throttling", clientTokens, businessForms, 2)
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateReplayStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var createCalls, listCalls int32
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "CreateEgressProxyGateway":
			atomic.AddInt32(&createCalls, 1)
			cancel()
			select {
			case <-r.Context().Done():
			case <-time.After(2 * time.Second):
			}
		case "ListEgressProxyGateways":
			atomic.AddInt32(&listCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyGateways":[],"TotalCount":0}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	planValue := epgUnitGatewayConfigValue(t, objType, nil)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail after the context was cancelled")
	}
	if got := atomic.LoadInt32(&createCalls); got != 1 {
		t.Fatalf("CreateEgressProxyGateway calls = %d, want 1: cancellation must stop replay", got)
	}
	if got := atomic.LoadInt32(&listCalls); got != 1 {
		t.Fatalf("ListEgressProxyGateways calls = %d, want 1 read-only verification", got)
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); !diags.HasError() && id.ValueString() != "" {
		t.Fatalf("state id = %q, want empty when the cancelled create has no proven gateway", id.ValueString())
	}
	parts := make([]string, 0, len(resp.Diagnostics.Errors())*2)
	for _, diag := range resp.Diagnostics.Errors() {
		parts = append(parts, diag.Summary(), diag.Detail())
	}
	text := strings.Join(parts, "\n")
	if !strings.Contains(text, "CreateEgressProxyGateway ended ambiguously") || !strings.Contains(text, "never adopts, updates, or recreates a gateway") {
		t.Fatalf("cancelled create diagnostics %q must stay ambiguous without adoption", text)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreatePreCanceledIsNotSent(t *testing.T) {
	var calls int32
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	planValue := epgUnitGatewayConfigValue(t, objType, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail when the context is already cancelled")
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Fatalf("requests = %d, want 0 for a pre-cancelled create", got)
	}
	parts := make([]string, 0, len(resp.Diagnostics.Errors())*2)
	for _, diag := range resp.Diagnostics.Errors() {
		parts = append(parts, diag.Summary(), diag.Detail())
	}
	text := strings.Join(parts, "\n")
	if !strings.Contains(text, "was not sent") || strings.Contains(text, "ended ambiguously") {
		t.Fatalf("pre-cancelled create diagnostics %q must report the request was not sent without ambiguity", text)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateGeneratesFreshClientTokenPerCreate(t *testing.T) {
	var clientTokens []string
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "CreateEgressProxyGateway":
			clientTokens = append(clientTokens, r.Form.Get("ClientToken"))
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyGatewayId":"gw-unit"}`))
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`)))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	planValue := epgUnitGatewayConfigValue(t, objType, nil)
	for attempt := 0; attempt < 2; attempt++ {
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
		r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Create %d returned diagnostics: %v", attempt+1, resp.Diagnostics)
		}
	}
	if len(clientTokens) != 2 || clientTokens[0] == "" || clientTokens[1] == "" || clientTokens[0] == clientTokens[1] {
		t.Fatalf("independent creates must use distinct non-empty ClientTokens, got %v", clientTokens)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateTreatsLaterDefinitiveErrorAfterUnknownAsAmbiguous(t *testing.T) {
	cases := []struct {
		name         string
		timeout      string
		firstAttempt func(w http.ResponseWriter, r *http.Request)
		secondStatus int
		secondBody   string
	}{
		{
			name: "server error then quota rejection",
			firstAttempt: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InternalError","Message":"temporary server error"}`))
			},
			secondStatus: http.StatusBadRequest,
			secondBody:   `{"RequestId":"mock-request-id","Code":"QuotaExceeded.GatewayNum","Message":"quota exceeded"}`,
		},
		{
			name: "missing id then invalid rejection",
			firstAttempt: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
			},
			secondStatus: http.StatusBadRequest,
			secondBody:   `{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"bad request"}`,
		},
		{
			name:    "timeout then invalid rejection",
			timeout: "2s",
			firstAttempt: func(w http.ResponseWriter, r *http.Request) {
				select {
				case <-r.Context().Done():
				case <-time.After(5 * time.Second):
				}
			},
			secondStatus: http.StatusBadRequest,
			secondBody:   `{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"bad request"}`,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var createCalls, listCalls, writeCalls int32
			var clientTokens []string
			var businessForms []map[string]string
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				switch r.Form.Get("Action") {
				case "CreateEgressProxyGateway":
					call := atomic.AddInt32(&createCalls, 1)
					clientTokens = append(clientTokens, r.Form.Get("ClientToken"))
					businessForms = append(businessForms, epgUnitGatewayCreateBusinessForm(r.Form))
					if call == 1 {
						tt.firstAttempt(w, r)
						return
					}
					w.WriteHeader(tt.secondStatus)
					_, _ = w.Write([]byte(tt.secondBody))
				case "ListEgressProxyGateways":
					atomic.AddInt32(&listCalls, 1)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyGateways":[],"TotalCount":0}`))
				case "GetEgressProxyGatewayAttribute", "UpdateEgressProxyGatewayAttribute", "TagResources", "UntagResources", "MoveResourceGroup", "DeleteEgressProxyGateway":
					atomic.AddInt32(&writeCalls, 1)
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"unexpected call"}`))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			var overrides map[string]tftypes.Value
			if tt.timeout != "" {
				timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
				if !ok {
					t.Fatalf("timeouts type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
				}
				timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
				for name, attributeType := range timeoutsType.AttributeTypes {
					if name == "create" {
						timeoutValues[name] = tftypes.NewValue(attributeType, tt.timeout)
						continue
					}
					timeoutValues[name] = tftypes.NewValue(attributeType, nil)
				}
				overrides = map[string]tftypes.Value{"timeouts": tftypes.NewValue(timeoutsType, timeoutValues)}
			}
			planValue := epgUnitGatewayConfigValue(t, objType, overrides)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("Create must fail with an ambiguous diagnostic after a prior unknown outcome")
			}
			if len(clientTokens) < 2 || len(clientTokens) > 3 {
				t.Fatalf("%s: CreateEgressProxyGateway calls = %d, want a bounded replay", tt.name, len(clientTokens))
			}
			epgUnitGatewayAssertReplayRequests(t, tt.name, clientTokens, businessForms, len(clientTokens))
			if got := atomic.LoadInt32(&listCalls); got != 1 {
				t.Fatalf("ListEgressProxyGateways calls = %d, want 1 read-only verification", got)
			}
			if got := atomic.LoadInt32(&writeCalls); got != 0 {
				t.Fatalf("write calls = %d, want 0 after an unresolved create outcome", got)
			}
			detail := resp.Diagnostics.Errors()[0].Detail()
			for _, want := range []string{
				"CreateEgressProxyGateway ended ambiguously",
				"may have been created",
				"Read-only verification",
				"terraform import alicloud_epg_egress_proxy_gateway.<name> <gateway_id>",
			} {
				if !strings.Contains(detail, want) {
					t.Fatalf("ambiguous create diagnostic %q does not contain %q", detail, want)
				}
			}
			for _, unwanted := range []string{
				"was not sent, so no gateway was created",
				"was explicitly rejected",
			} {
				if strings.Contains(detail, unwanted) {
					t.Fatalf("ambiguous create diagnostic %q must not claim %q", detail, unwanted)
				}
			}
			ctx := context.Background()
			var id, gatewayID types.String
			if diags := resp.State.GetAttribute(ctx, path.Root("id"), &id); !diags.HasError() && id.ValueString() != "" {
				t.Fatalf("state id = %q, want empty when the create outcome is unknown", id.ValueString())
			}
			if diags := resp.State.GetAttribute(ctx, path.Root("egress_proxy_gateway_id"), &gatewayID); !diags.HasError() && gatewayID.ValueString() != "" {
				t.Fatalf("state egress_proxy_gateway_id = %q, want empty when the create outcome is unknown", gatewayID.ValueString())
			}
		})
	}
}

func TestUnitEpgEgressProxyGatewayReadRejectsInvalidResponse(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		want    string
	}{
		{
			name:    "empty object",
			payload: `{"RequestId":"mock-request-id"}`,
			want:    "has EgressProxyGatewayId of type <nil>, not a string",
		},
		{
			name:    "identity mismatch",
			payload: strings.Replace(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`), `"EgressProxyGatewayId":"gw-unit"`, `"EgressProxyGatewayId":"gw-other"`, 1),
			want:    `returned gateway "gw-other" for requested gateway "gw-unit"`,
		},
		{
			name:    "missing required vpc",
			payload: strings.Replace(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`), `"VpcId":"vpc-unit",`, ``, 1),
			want:    "has VpcId of type <nil>, not a string",
		},
		{
			name:    "empty zone mappings",
			payload: strings.Replace(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`), `"ZoneMappings":[{"ZoneId":"cn-hangzhou-a","VSwitchId":"vsw-a"}]`, `"ZoneMappings":[]`, 1),
			want:    "has no ZoneMappings entries",
		},
		{
			name:    "wrong zone mapping type",
			payload: strings.Replace(epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"}]`), `"ZoneMappings":[{"ZoneId":"cn-hangzhou-a","VSwitchId":"vsw-a"}]`, `"ZoneMappings":"bad"`, 1),
			want:    "ZoneMappings of type string, not a list",
		},
		{
			name:    "string listener port",
			payload: epgUnitGatewayJSON(`[{"Port":"8080","Protocol":"HTTP"}]`),
			want:    `ListenerProperties[0] has Port of type string, not an integer port`,
		},
		{
			name:    "listener port out of range",
			payload: epgUnitGatewayJSON(`[{"Port":70000,"Protocol":"HTTP"}]`),
			want:    `ListenerProperties[0] has Port 70000 outside the valid range 1-65535`,
		},
		{
			name:    "non-object listener entry",
			payload: epgUnitGatewayJSON(`[{"Port":8080,"Protocol":"HTTP"},"bad"]`),
			want:    `ListenerProperties[1] is string, not an object`,
		},
		{
			name:    "missing listener protocol",
			payload: epgUnitGatewayJSON(`[{"Port":8080}]`),
			want:    `ListenerProperties[0] has Protocol of type <nil>, not a string`,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				if r.Form.Get("Action") != "GetEgressProxyGatewayAttribute" {
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
				}
				_, _ = w.Write([]byte(tt.payload))
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
			zonesType, zoneType := epgUnitGatewayZoneType(t, objType)
			stateValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"id":                            tftypes.NewValue(tftypes.String, "gw-unit"),
				"egress_proxy_gateway_id":       tftypes.NewValue(tftypes.String, "gw-unit"),
				"egress_proxy_gateway_name":     tftypes.NewValue(tftypes.String, "tf-testacc-epg-gw-unit"),
				"vpc_id":                        tftypes.NewValue(tftypes.String, "vpc-unit"),
				"egress_proxy_configuration_id": tftypes.NewValue(tftypes.String, "epc-unit"),
				"listener_properties":           tftypes.NewValue(listenersType, epgUnitGatewayListenerValues(listenerType, []int64{8080})),
				"zone_mappings": tftypes.NewValue(zonesType, []tftypes.Value{
					epgUnitGatewayZoneValue(zoneType, tftypes.NewValue(tftypes.String, "cn-hangzhou-a"), tftypes.NewValue(tftypes.String, "vsw-a")),
				}),
			})
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("Read must reject an invalid GetEgressProxyGatewayAttribute response")
			}
			if diagnostics := fmt.Sprintf("%v", resp.Diagnostics); !strings.Contains(diagnostics, tt.want) {
				t.Fatalf("diagnostics %q do not contain %q", diagnostics, tt.want)
			}
			var vpcID types.String
			if diags := resp.State.GetAttribute(context.Background(), path.Root("vpc_id"), &vpcID); diags.HasError() {
				t.Fatalf("reading preserved vpc_id: %v", diags)
			}
			if vpcID.ValueString() != "vpc-unit" {
				t.Fatalf("state vpc_id = %q after invalid response, want the prior value preserved", vpcID.ValueString())
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayModifyPlanRejectsUnknownValidationInputsOnReplace(t *testing.T) {
	r, resourceSchema, objType := epgUnitGatewaySchema(t)
	modifier, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	zonesType, zoneType := epgUnitGatewayZoneType(t, objType)
	listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
	tlsType, ok := objType.AttributeTypes["tls_intercept_properties"].(tftypes.Object)
	if !ok {
		t.Fatalf("tls_intercept_properties type is %T, want tftypes.Object", objType.AttributeTypes["tls_intercept_properties"])
	}
	knownZones := tftypes.NewValue(zonesType, []tftypes.Value{
		epgUnitGatewayZoneValue(zoneType, tftypes.NewValue(tftypes.String, "cn-hangzhou-a"), tftypes.NewValue(tftypes.String, "vsw-a")),
	})
	knownListeners := tftypes.NewValue(listenersType, epgUnitGatewayListenerValues(listenerType, []int64{8080}))
	unknownString := tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	knownTLS := tftypes.NewValue(tlsType, map[string]tftypes.Value{
		"tls_intercept_mode":        tftypes.NewValue(tftypes.String, "disable"),
		"private_ca_certificate_id": tftypes.NewValue(tftypes.String, nil),
	})
	unknownTLSObject := tftypes.NewValue(tlsType, tftypes.UnknownValue)
	unknownTLSMode := tftypes.NewValue(tlsType, map[string]tftypes.Value{
		"tls_intercept_mode":        unknownString,
		"private_ca_certificate_id": tftypes.NewValue(tftypes.String, nil),
	})
	unknownTLSCertificate := tftypes.NewValue(tlsType, map[string]tftypes.Value{
		"tls_intercept_mode":        tftypes.NewValue(tftypes.String, "enable"),
		"private_ca_certificate_id": unknownString,
	})
	stateValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
		"id":                            tftypes.NewValue(tftypes.String, "gw-unit"),
		"egress_proxy_gateway_id":       tftypes.NewValue(tftypes.String, "gw-unit"),
		"status":                        tftypes.NewValue(tftypes.String, "Active"),
		"vpc_id":                        tftypes.NewValue(tftypes.String, "vpc-unit"),
		"egress_proxy_configuration_id": tftypes.NewValue(tftypes.String, "epc-unit"),
		"zone_mappings":                 knownZones,
		"listener_properties":           knownListeners,
	})
	cases := []struct {
		name       string
		plan       tftypes.Value
		wantError  bool
		wantDetail string
	}{
		{
			name: "replace with unknown name",
			plan: epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"vpc_id":                    tftypes.NewValue(tftypes.String, "vpc-other"),
				"egress_proxy_gateway_name": unknownString,
				"zone_mappings":             knownZones,
				"listener_properties":       knownListeners,
			}),
			wantError:  true,
			wantDetail: "egress_proxy_gateway_name must be known when replacing the gateway",
		},
		{
			name: "replace with unknown zone_mappings",
			plan: epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"vpc_id":              tftypes.NewValue(tftypes.String, "vpc-other"),
				"zone_mappings":       tftypes.NewValue(zonesType, tftypes.UnknownValue),
				"listener_properties": knownListeners,
			}),
			wantError:  true,
			wantDetail: "zone_mappings must be known when replacing the gateway",
		},
		{
			name: "replace with unknown zone element",
			plan: epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"vpc_id": tftypes.NewValue(tftypes.String, "vpc-other"),
				"zone_mappings": tftypes.NewValue(zonesType, []tftypes.Value{
					epgUnitGatewayZoneValue(zoneType, unknownString, tftypes.NewValue(tftypes.String, "vsw-a")),
				}),
				"listener_properties": knownListeners,
			}),
			wantError:  true,
			wantDetail: "zone_mappings must be known when replacing the gateway",
		},
		{
			name: "replace with unknown listener port",
			plan: epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"vpc_id":        tftypes.NewValue(tftypes.String, "vpc-other"),
				"zone_mappings": knownZones,
				"listener_properties": tftypes.NewValue(listenersType, []tftypes.Value{
					epgUnitGatewayListenerValue(listenerType, tftypes.NewValue(tftypes.Number, tftypes.UnknownValue), tftypes.NewValue(tftypes.String, "HTTP")),
				}),
			}),
			wantError:  true,
			wantDetail: "listener_properties must be known when replacing the gateway",
		},
		{
			name: "replace with unknown tls_intercept_properties object",
			plan: epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"vpc_id":                   tftypes.NewValue(tftypes.String, "vpc-other"),
				"zone_mappings":            knownZones,
				"listener_properties":      knownListeners,
				"tls_intercept_properties": unknownTLSObject,
			}),
			wantError:  true,
			wantDetail: "tls_intercept_properties must be known when replacing the gateway",
		},
		{
			name: "replace with unknown tls_intercept_mode",
			plan: epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"vpc_id":                   tftypes.NewValue(tftypes.String, "vpc-other"),
				"zone_mappings":            knownZones,
				"listener_properties":      knownListeners,
				"tls_intercept_properties": unknownTLSMode,
			}),
			wantError:  true,
			wantDetail: "tls_intercept_properties must be known when replacing the gateway",
		},
		{
			name: "replace with unknown private_ca_certificate_id",
			plan: epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"vpc_id":                   tftypes.NewValue(tftypes.String, "vpc-other"),
				"zone_mappings":            knownZones,
				"listener_properties":      knownListeners,
				"tls_intercept_properties": unknownTLSCertificate,
			}),
			wantError:  true,
			wantDetail: "tls_intercept_properties must be known when replacing the gateway",
		},
		{
			name: "replace with known tls_intercept_properties",
			plan: epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"vpc_id":                   tftypes.NewValue(tftypes.String, "vpc-other"),
				"zone_mappings":            knownZones,
				"listener_properties":      knownListeners,
				"tls_intercept_properties": knownTLS,
			}),
			wantError: false,
		},
		{
			name: "in-place update with unknown tls_intercept_properties",
			plan: epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"zone_mappings":            knownZones,
				"listener_properties":      knownListeners,
				"tls_intercept_properties": unknownTLSObject,
			}),
			wantError: false,
		},
		{
			name: "in-place update with unknown name",
			plan: epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"egress_proxy_gateway_name": unknownString,
				"zone_mappings":             knownZones,
				"listener_properties":       knownListeners,
			}),
			wantError: false,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: tt.plan}}
			modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: tt.plan},
				State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
			}, resp)
			if tt.wantError {
				if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), tt.wantDetail) {
					t.Fatalf("ModifyPlan diagnostics = %v, want error containing %q", resp.Diagnostics, tt.wantDetail)
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("ModifyPlan must allow %s: %v", tt.name, resp.Diagnostics)
			}
		})
	}

	createPlan := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
		"egress_proxy_gateway_name": unknownString,
		"zone_mappings":             knownZones,
		"listener_properties":       knownListeners,
	})
	createResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: createPlan}}
	modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: createPlan},
		State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)},
	}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create with unknown name must stay allowed at plan: %v", createResp.Diagnostics)
	}

	createUnknownTLSPlan := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
		"egress_proxy_gateway_name": unknownString,
		"zone_mappings":             knownZones,
		"listener_properties":       knownListeners,
		"tls_intercept_properties":  unknownTLSObject,
	})
	createUnknownTLSResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: createUnknownTLSPlan}}
	modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: createUnknownTLSPlan},
		State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)},
	}, createUnknownTLSResp)
	if createUnknownTLSResp.Diagnostics.HasError() {
		t.Fatalf("create with unknown tls_intercept_properties must stay allowed at plan: %v", createUnknownTLSResp.Diagnostics)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayModifyPlanRejectsUnknownListenersOnReplace(t *testing.T) {
	r, resourceSchema, objType := epgUnitGatewaySchema(t)
	modifier, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
	unknownListeners := tftypes.NewValue(listenersType, tftypes.UnknownValue)
	knownListeners := tftypes.NewValue(listenersType, epgUnitGatewayListenerValues(listenerType, []int64{8080}))
	stateOverrides := map[string]tftypes.Value{
		"id":                            tftypes.NewValue(tftypes.String, "gw-unit"),
		"egress_proxy_gateway_id":       tftypes.NewValue(tftypes.String, "gw-unit"),
		"status":                        tftypes.NewValue(tftypes.String, "Active"),
		"vpc_id":                        tftypes.NewValue(tftypes.String, "vpc-unit"),
		"egress_proxy_configuration_id": tftypes.NewValue(tftypes.String, "epc-unit"),
		"listener_properties":           knownListeners,
	}
	stateValue := epgUnitGatewayConfigValue(t, objType, stateOverrides)

	replaceOverrides := map[string]tftypes.Value{
		"id":                            tftypes.NewValue(tftypes.String, "gw-unit"),
		"egress_proxy_gateway_id":       tftypes.NewValue(tftypes.String, "gw-unit"),
		"status":                        tftypes.NewValue(tftypes.String, "Active"),
		"vpc_id":                        tftypes.NewValue(tftypes.String, "vpc-other"),
		"egress_proxy_configuration_id": tftypes.NewValue(tftypes.String, "epc-unit"),
		"listener_properties":           unknownListeners,
	}
	replacePlan := epgUnitGatewayConfigValue(t, objType, replaceOverrides)
	replaceResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: replacePlan}}
	modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: replacePlan},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, replaceResp)
	if !replaceResp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", replaceResp.Diagnostics), "listener_properties must be known when replacing the gateway") {
		t.Fatalf("replacement with unknown listener_properties must be rejected at plan: %v", replaceResp.Diagnostics)
	}

	inPlaceOverrides := map[string]tftypes.Value{
		"id":                            tftypes.NewValue(tftypes.String, "gw-unit"),
		"egress_proxy_gateway_id":       tftypes.NewValue(tftypes.String, "gw-unit"),
		"status":                        tftypes.NewValue(tftypes.String, "Active"),
		"vpc_id":                        tftypes.NewValue(tftypes.String, "vpc-unit"),
		"egress_proxy_configuration_id": tftypes.NewValue(tftypes.String, "epc-unit"),
		"listener_properties":           unknownListeners,
	}
	inPlacePlan := epgUnitGatewayConfigValue(t, objType, inPlaceOverrides)
	inPlaceResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: inPlacePlan}}
	modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: inPlacePlan},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, inPlaceResp)
	if inPlaceResp.Diagnostics.HasError() {
		t.Fatalf("in-place update with unknown listener_properties must stay allowed: %v", inPlaceResp.Diagnostics)
	}

	createResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: inPlacePlan}}
	modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: inPlacePlan},
		State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)},
	}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create with unknown listener_properties must stay allowed at plan: %v", createResp.Diagnostics)
	}
}

func epgUnitGatewayJSONWithTLSMember(listeners, tlsMember string) string {
	body := `{"RequestId":"mock-request-id","EgressProxyGatewayId":"gw-unit","EgressProxyGatewayName":"tf-testacc-epg-gw-unit","VpcId":"vpc-unit","EgressProxyConfigurationId":"epc-unit","Status":"Active","DnsName":"gw-unit.example.aliyuncs.com","CreateTime":1767000000000,"ZoneMappings":[{"ZoneId":"cn-hangzhou-a","VSwitchId":"vsw-a"}],"ListenerProperties":` + listeners
	if tlsMember != "" {
		body += `,"TlsInterceptProperties":` + tlsMember
	}
	return body + `,"Tags":[]}`
}

func TestUnitEpgEgressProxyGatewayTLSDisableOmittedReadbackMatchesConfiguration(t *testing.T) {
	listeners := `[{"Port":8080,"Protocol":"HTTP"}]`
	cases := []struct {
		name        string
		tlsMember   string
		priorTLS    func(t *testing.T, objType tftypes.Object) tftypes.Value
		wantPresent bool
		wantCert    types.String
	}{
		{
			name:      "omitted member rebuilds configured disable object with null certificate",
			tlsMember: "",
			priorTLS: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				return epgUnitGatewayTLSObjectValue(t, objType, tftypes.NewValue(tftypes.String, "disable"), tftypes.NewValue(tftypes.String, nil))
			},
			wantPresent: true,
			wantCert:    types.StringNull(),
		},
		{
			name:      "omitted member rebuilds configured disable object with empty certificate",
			tlsMember: "",
			priorTLS: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				return epgUnitGatewayTLSValue(t, objType, "disable", "")
			},
			wantPresent: true,
			wantCert:    types.StringValue(""),
		},
		{
			name:      "null member rebuilds configured disable object",
			tlsMember: "null",
			priorTLS: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				return epgUnitGatewayTLSObjectValue(t, objType, tftypes.NewValue(tftypes.String, "disable"), tftypes.NewValue(tftypes.String, nil))
			},
			wantPresent: true,
			wantCert:    types.StringNull(),
		},
		{
			name:      "member without mode rebuilds configured disable object",
			tlsMember: `{"TlsInterceptMode":""}`,
			priorTLS: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				return epgUnitGatewayTLSValue(t, objType, "disable", "")
			},
			wantPresent: true,
			wantCert:    types.StringValue(""),
		},
		{
			name:      "omitted member stays null when tls was never configured",
			tlsMember: "",
			priorTLS: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				return tftypes.NewValue(objType.AttributeTypes["tls_intercept_properties"], nil)
			},
			wantPresent: false,
		},
		{
			name:      "omitted member stays null for a configured enable object",
			tlsMember: "",
			priorTLS: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				return epgUnitGatewayTLSValue(t, objType, "enable", "cert-unit")
			},
			wantPresent: false,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				if r.Form.Get("Action") != "GetEgressProxyGatewayAttribute" {
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
				}
				_, _ = w.Write([]byte(epgUnitGatewayJSONWithTLSMember(listeners, tt.tlsMember)))
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			stateValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"id":                       tftypes.NewValue(tftypes.String, "gw-unit"),
				"egress_proxy_gateway_id":  tftypes.NewValue(tftypes.String, "gw-unit"),
				"tls_intercept_properties": tt.priorTLS(t, objType),
			})
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
			}
			var tls types.Object
			if diags := resp.State.GetAttribute(context.Background(), path.Root("tls_intercept_properties"), &tls); diags.HasError() {
				t.Fatalf("read state tls_intercept_properties: %v", diags)
			}
			if !tt.wantPresent {
				if !tls.IsNull() {
					t.Fatalf("tls_intercept_properties = %v, want null", tls)
				}
				return
			}
			if tls.IsNull() {
				t.Fatal("tls_intercept_properties = null, want the rebuilt disable object")
			}
			mode := tls.Attributes()["tls_intercept_mode"].(types.String)
			if mode.ValueString() != "disable" {
				t.Fatalf("tls_intercept_mode = %q, want disable", mode.ValueString())
			}
			cert := tls.Attributes()["private_ca_certificate_id"].(types.String)
			if cert.IsNull() != tt.wantCert.IsNull() || (!cert.IsNull() && cert.ValueString() != tt.wantCert.ValueString()) {
				t.Fatalf("private_ca_certificate_id = %v, want %v", cert, tt.wantCert)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayCreateTLSDisableOmittedReadbackConverges(t *testing.T) {
	cases := []struct {
		name     string
		planTLS  func(t *testing.T, objType tftypes.Object) tftypes.Value
		wantCert types.String
	}{
		{
			name: "null certificate",
			planTLS: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				return epgUnitGatewayTLSObjectValue(t, objType, tftypes.NewValue(tftypes.String, "disable"), tftypes.NewValue(tftypes.String, nil))
			},
			wantCert: types.StringNull(),
		},
		{
			name: "empty certificate",
			planTLS: func(t *testing.T, objType tftypes.Object) tftypes.Value {
				return epgUnitGatewayTLSValue(t, objType, "disable", "")
			},
			wantCert: types.StringValue(""),
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				switch r.Form.Get("Action") {
				case "CreateEgressProxyGateway":
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyGatewayId":"gw-unit"}`))
				case "GetEgressProxyGatewayAttribute":
					_, _ = w.Write([]byte(epgUnitGatewayJSONWithTLSMember(`[{"Port":8080,"Protocol":"HTTP"}]`, "")))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			planValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"tls_intercept_properties": tt.planTLS(t, objType),
			})
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
			}
			var tls types.Object
			if diags := resp.State.GetAttribute(context.Background(), path.Root("tls_intercept_properties"), &tls); diags.HasError() {
				t.Fatalf("read state tls_intercept_properties: %v", diags)
			}
			if tls.IsNull() {
				t.Fatal("state tls_intercept_properties = null after create, want the configured disable object")
			}
			if mode := tls.Attributes()["tls_intercept_mode"].(types.String); mode.ValueString() != "disable" {
				t.Fatalf("tls_intercept_mode = %q, want disable", mode.ValueString())
			}
			cert := tls.Attributes()["private_ca_certificate_id"].(types.String)
			if cert.IsNull() != tt.wantCert.IsNull() || (!cert.IsNull() && cert.ValueString() != tt.wantCert.ValueString()) {
				t.Fatalf("private_ca_certificate_id = %v, want %v", cert, tt.wantCert)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayUpdateRetriesDependencyStatus(t *testing.T) {
	for _, code := range []string{"IncorrectStatus.EgressProxyIpPool", "IncorrectStatus.EgressProxyConfiguration"} {
		t.Run(code, func(t *testing.T) {
			var updateCalls int32
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				switch r.Form.Get("Action") {
				case "GetEgressProxyGatewayAttribute":
					_, _ = w.Write([]byte(epgUnitGatewayJSONWithStatus("Active", "desc-kept-unchanged", `[{"Port":8080,"Protocol":"HTTP"}]`)))
				case "UpdateEgressProxyGatewayAttribute":
					if atomic.AddInt32(&updateCalls, 1) == 1 {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"` + code + `","Message":"dependency is busy"}`))
						return
					}
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			stateValue, planValue := epgUnitGatewayUpdateStateAndPlan(t, objType, "tf-testacc-epg-gw-unit", "desc-kept-unchanged", "tf-testacc-epg-gw-updated", "desc-kept-unchanged")
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Update(context.Background(), fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
				State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
			}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
			}
			if got := atomic.LoadInt32(&updateCalls); got != 2 {
				t.Fatalf("UpdateEgressProxyGatewayAttribute calls = %d, want 2 after one %s", got, code)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayUpdateDependencyStatusExhaustsBudget(t *testing.T) {
	var updateCalls int32
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = r.ParseForm()
		switch r.Form.Get("Action") {
		case "GetEgressProxyGatewayAttribute":
			_, _ = w.Write([]byte(epgUnitGatewayJSONWithStatus("Active", "desc-kept-unchanged", `[{"Port":8080,"Protocol":"HTTP"}]`)))
		case "UpdateEgressProxyGatewayAttribute":
			atomic.AddInt32(&updateCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"IncorrectStatus.EgressProxyIpPool","Message":"ip pool is busy"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
	}
	timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name, attributeType := range timeoutsType.AttributeTypes {
		if name == "update" {
			timeoutValues[name] = tftypes.NewValue(attributeType, "800ms")
			continue
		}
		timeoutValues[name] = tftypes.NewValue(attributeType, nil)
	}
	listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
	baseOverrides := map[string]tftypes.Value{
		"id":                        tftypes.NewValue(tftypes.String, "gw-unit"),
		"egress_proxy_gateway_id":   tftypes.NewValue(tftypes.String, "gw-unit"),
		"status":                    tftypes.NewValue(tftypes.String, "Active"),
		"egress_proxy_gateway_name": tftypes.NewValue(tftypes.String, "tf-testacc-epg-gw-unit"),
		"description":               tftypes.NewValue(tftypes.String, "desc-kept-unchanged"),
		"tls_intercept_properties":  epgUnitGatewayTLSValue(t, objType, "disable", ""),
		"listener_properties":       tftypes.NewValue(listenersType, epgUnitGatewayListenerValues(listenerType, []int64{8080})),
		"timeouts":                  tftypes.NewValue(timeoutsType, timeoutValues),
	}
	planOverrides := make(map[string]tftypes.Value, len(baseOverrides))
	for key, value := range baseOverrides {
		planOverrides[key] = value
	}
	planOverrides["egress_proxy_gateway_name"] = tftypes.NewValue(tftypes.String, "tf-testacc-epg-gw-updated")
	stateValue := epgUnitGatewayConfigValue(t, objType, baseOverrides)
	planValue := epgUnitGatewayConfigValue(t, objType, planOverrides)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Update must fail when the dependency status lasts past the update timeout")
	}
	diagnostics := fmt.Sprintf("%v", resp.Diagnostics)
	if !strings.Contains(diagnostics, "kept returning IncorrectStatus.EgressProxyIpPool") {
		t.Fatalf("diagnostics must report the persistent dependency status: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&updateCalls); got < 1 {
		t.Fatalf("UpdateEgressProxyGatewayAttribute calls = %d, want at least one attempt", got)
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayDeleteRetriesDependencyStatus(t *testing.T) {
	for _, code := range []string{"IncorrectStatus.EgressProxyIpPool", "IncorrectStatus.EgressProxyConfiguration"} {
		t.Run(code, func(t *testing.T) {
			var deleteCalls int32
			var deleted atomic.Bool
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				switch r.Form.Get("Action") {
				case "DeleteEgressProxyGateway":
					if atomic.AddInt32(&deleteCalls, 1) == 1 {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"` + code + `","Message":"dependency is busy"}`))
						return
					}
					deleted.Store(true)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
				case "GetEgressProxyGatewayAttribute":
					if deleted.Load() {
						w.WriteHeader(http.StatusNotFound)
						_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"ResourceNotFound.EgressProxyGateway","Message":"gateway not found"}`))
						return
					}
					_, _ = w.Write([]byte(epgUnitGatewayJSONWithStatus("Active", "", `[{"Port":8080,"Protocol":"HTTP"}]`)))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			stateValue := epgUnitGatewayConfigValue(t, objType, map[string]tftypes.Value{
				"id":                       tftypes.NewValue(tftypes.String, "gw-unit"),
				"egress_proxy_gateway_id":  tftypes.NewValue(tftypes.String, "gw-unit"),
				"status":                   tftypes.NewValue(tftypes.String, "Active"),
				"tls_intercept_properties": epgUnitGatewayTLSValue(t, objType, "disable", ""),
			})
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Delete returned diagnostics: %v", resp.Diagnostics)
			}
			if got := atomic.LoadInt32(&deleteCalls); got != 2 {
				t.Fatalf("DeleteEgressProxyGateway calls = %d, want 2 after one %s", got, code)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyGatewayResourceGroupMoveRetriesDependencyStatus(t *testing.T) {
	for _, code := range []string{"IncorrectStatus.EgressProxyIpPool", "IncorrectStatus.EgressProxyConfiguration"} {
		t.Run(code, func(t *testing.T) {
			var moveCalls int32
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = r.ParseForm()
				switch r.Form.Get("Action") {
				case "GetEgressProxyGatewayAttribute":
					_, _ = w.Write([]byte(epgUnitGatewayJSONWithStatus("Active", "desc-kept-unchanged", `[{"Port":8080,"Protocol":"HTTP"}]`)))
				case "MoveResourceGroup":
					if atomic.AddInt32(&moveCalls, 1) == 1 {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"` + code + `","Message":"dependency is busy"}`))
						return
					}
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitGatewayResourceWithClient(t, apiClient)
			listenersType, listenerType := epgUnitGatewayListenerType(t, objType)
			baseOverrides := map[string]tftypes.Value{
				"id":                            tftypes.NewValue(tftypes.String, "gw-unit"),
				"egress_proxy_gateway_id":       tftypes.NewValue(tftypes.String, "gw-unit"),
				"status":                        tftypes.NewValue(tftypes.String, "Active"),
				"egress_proxy_gateway_name":     tftypes.NewValue(tftypes.String, "tf-testacc-epg-gw-unit"),
				"description":                   tftypes.NewValue(tftypes.String, "desc-kept-unchanged"),
				"vpc_id":                        tftypes.NewValue(tftypes.String, "vpc-unit"),
				"egress_proxy_configuration_id": tftypes.NewValue(tftypes.String, "epc-unit"),
				"resource_group_id":             tftypes.NewValue(tftypes.String, "rg-old"),
				"tls_intercept_properties":      epgUnitGatewayTLSValue(t, objType, "disable", ""),
				"listener_properties":           tftypes.NewValue(listenersType, epgUnitGatewayListenerValues(listenerType, []int64{8080})),
			}
			planOverrides := make(map[string]tftypes.Value, len(baseOverrides))
			for key, value := range baseOverrides {
				planOverrides[key] = value
			}
			planOverrides["resource_group_id"] = tftypes.NewValue(tftypes.String, "rg-new")
			stateValue := epgUnitGatewayConfigValue(t, objType, baseOverrides)
			planValue := epgUnitGatewayConfigValue(t, objType, planOverrides)
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Update(context.Background(), fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
				State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
			}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
			}
			if got := atomic.LoadInt32(&moveCalls); got != 2 {
				t.Fatalf("MoveResourceGroup calls = %d, want 2 after one %s", got, code)
			}
		})
	}
}
