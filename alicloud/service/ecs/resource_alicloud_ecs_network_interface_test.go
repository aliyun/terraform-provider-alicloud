package ecs_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	"github.com/hashicorp/go-cty/cty"
	ctyjson "github.com/hashicorp/go-cty/cty/json"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func networkInterfaceTestRawValue(t *testing.T, networkInterfaceResource *schema.Resource, config map[string]interface{}, unknownAttributes ...string) cty.Value {
	t.Helper()
	attributeTypes := networkInterfaceResource.CoreConfigSchema().ImpliedType().AttributeTypes()
	attributes := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		attributes[name] = cty.NullVal(attributeType)
	}
	for name, value := range config {
		attributeType, ok := attributeTypes[name]
		if !ok {
			t.Fatalf("test config attribute %q is not in the network interface schema", name)
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("marshal test config attribute %q: %v", name, err)
		}
		attributes[name], err = ctyjson.Unmarshal(encoded, attributeType)
		if err != nil {
			t.Fatalf("decode test config attribute %q: %v", name, err)
		}
	}
	for _, name := range unknownAttributes {
		attributeType, ok := attributeTypes[name]
		if !ok {
			t.Fatalf("unknown test attribute %q is not in the network interface schema", name)
		}
		attributes[name] = cty.UnknownVal(attributeType)
	}
	return cty.ObjectVal(attributes)
}

func networkInterfaceTestProtocolAttributeType(t *testing.T, attributeType cty.Type) tftypes.Type {
	t.Helper()
	switch {
	case attributeType.Equals(cty.String):
		return tftypes.String
	case attributeType.Equals(cty.Number):
		return tftypes.Number
	case attributeType.Equals(cty.Bool):
		return tftypes.Bool
	case attributeType.IsSetType():
		return tftypes.Set{ElementType: networkInterfaceTestProtocolAttributeType(t, attributeType.ElementType())}
	case attributeType.IsListType():
		return tftypes.List{ElementType: networkInterfaceTestProtocolAttributeType(t, attributeType.ElementType())}
	case attributeType.IsMapType():
		return tftypes.Map{ElementType: networkInterfaceTestProtocolAttributeType(t, attributeType.ElementType())}
	case attributeType.IsObjectType():
		attributeTypes := make(map[string]tftypes.Type)
		for name, nestedType := range attributeType.AttributeTypes() {
			attributeTypes[name] = networkInterfaceTestProtocolAttributeType(t, nestedType)
		}
		return tftypes.Object{AttributeTypes: attributeTypes}
	default:
		t.Fatalf("unsupported network interface test attribute type %s", attributeType.FriendlyName())
		return nil
	}
}

func networkInterfaceTestProtocolObject(t *testing.T, objectType tftypes.Object, values map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	attributes := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		attributes[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range values {
		if _, ok := objectType.AttributeTypes[name]; !ok {
			t.Fatalf("protocol test attribute %q is not in the network interface schema", name)
		}
		attributes[name] = value
	}
	return tftypes.NewValue(objectType, attributes)
}

func networkInterfaceTestProtocolDynamic(t *testing.T, valueType tftypes.Type, value tftypes.Value) *tfprotov5.DynamicValue {
	t.Helper()
	dynamicValue, err := tfprotov5.NewDynamicValue(valueType, value)
	if err != nil {
		t.Fatalf("encode protocol test value: %v", err)
	}
	return &dynamicValue
}

func networkInterfaceTestProtocolAttributes(t *testing.T, objectType tftypes.Object, value *tfprotov5.DynamicValue) map[string]tftypes.Value {
	t.Helper()
	if value == nil {
		t.Fatal("protocol response has no state")
	}
	decoded, err := value.Unmarshal(objectType)
	if err != nil {
		t.Fatalf("decode protocol response state: %v", err)
	}
	attributes := make(map[string]tftypes.Value)
	if err := decoded.As(&attributes); err != nil {
		t.Fatalf("read protocol response attributes: %v", err)
	}
	return attributes
}

func TestUnitAliCloudECSNetworkInterfaceGeneratedImportConfig(t *testing.T) {
	testCases := []struct {
		name               string
		config             map[string]interface{}
		unknownAttributes  []string
		wantValidationErr  string
		wantCustomizeError string
	}{
		{
			name: "empty read back values",
			config: map[string]interface{}{
				"private_ip_addresses":               []interface{}{},
				"secondary_private_ip_address_count": 0,
				"ipv6_addresses":                     []interface{}{},
				"ipv6_address_count":                 0,
				"ipv4_prefixes":                      []interface{}{},
				"ipv4_prefix_count":                  0,
			},
		},
		{
			name: "read back addresses prefixes and counts",
			config: map[string]interface{}{
				"private_ip_addresses":               []interface{}{"192.0.2.10"},
				"secondary_private_ip_address_count": 1,
				"ipv6_addresses":                     []interface{}{"2001:db8::10"},
				"ipv6_address_count":                 1,
				"ipv4_prefixes":                      []interface{}{"192.0.2.0/28"},
				"ipv4_prefix_count":                  1,
			},
		},
		{
			name:   "unconfigured computed values remain accepted",
			config: map[string]interface{}{},
		},
		{
			name:              "unknown address pair remains accepted",
			unknownAttributes: []string{"private_ip_addresses", "secondary_private_ip_address_count"},
		},
		{
			name: "address lists without counts remain accepted",
			config: map[string]interface{}{
				"private_ip_addresses": []interface{}{"192.0.2.10"},
				"ipv6_addresses":       []interface{}{"2001:db8::10"},
				"ipv4_prefixes":        []interface{}{"192.0.2.0/28"},
			},
		},
		{
			name: "counts without address lists remain accepted",
			config: map[string]interface{}{
				"secondary_private_ip_address_count": 1,
				"ipv6_address_count":                 1,
				"ipv4_prefix_count":                  1,
			},
		},
		{
			name: "private ip zero count mismatches explicit list",
			config: map[string]interface{}{
				"private_ip_addresses":               []interface{}{"192.0.2.10"},
				"secondary_private_ip_address_count": 0,
			},
			wantCustomizeError: "secondary_private_ip_address_count must equal",
		},
		{
			name: "private ip count exceeds explicit list",
			config: map[string]interface{}{
				"private_ip_addresses":               []interface{}{"192.0.2.10"},
				"secondary_private_ip_address_count": 2,
			},
			wantCustomizeError: "secondary_private_ip_address_count must equal",
		},
		{
			name: "ipv6 count mismatch is rejected",
			config: map[string]interface{}{
				"ipv6_addresses":     []interface{}{"2001:db8::10"},
				"ipv6_address_count": 2,
			},
			wantCustomizeError: "ipv6_address_count must equal",
		},
		{
			name: "ipv4 prefix count mismatch is rejected",
			config: map[string]interface{}{
				"ipv4_prefixes":     []interface{}{"192.0.2.0/28"},
				"ipv4_prefix_count": 2,
			},
			wantCustomizeError: "ipv4_prefix_count must equal",
		},
		{
			name: "deprecated alias conflict remains rejected",
			config: map[string]interface{}{
				"private_ip_addresses": []interface{}{"192.0.2.10"},
				"private_ips":          []interface{}{"192.0.2.10"},
			},
			wantValidationErr: "private_ip_addresses",
		},
		{
			name: "ipv6 count upper bound remains enforced",
			config: map[string]interface{}{
				"ipv6_address_count": 11,
			},
			wantValidationErr: "ipv6_address_count",
		},
		{
			name: "prefix count upper bound remains enforced",
			config: map[string]interface{}{
				"ipv4_prefix_count": 11,
			},
			wantValidationErr: "ipv4_prefix_count",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			config := map[string]interface{}{"vswitch_id": "vsw-unit-test"}
			for key, value := range testCase.config {
				config[key] = value
			}

			networkInterfaceResource := acctest.Provider.ResourcesMap["alicloud_ecs_network_interface"]
			if networkInterfaceResource == nil {
				t.Fatal("alicloud_ecs_network_interface is not registered")
			}
			resourceConfig := sdktf.NewResourceConfigRaw(config)
			diags := networkInterfaceResource.Validate(resourceConfig)
			if testCase.wantValidationErr != "" {
				if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), testCase.wantValidationErr) {
					t.Fatalf("validation error = %v, want error containing %q", diags, testCase.wantValidationErr)
				}
				return
			}
			if diags.HasError() {
				t.Fatalf("unexpected validation error: %v", diags)
			}

			rawConfig := networkInterfaceTestRawValue(t, networkInterfaceResource, config, testCase.unknownAttributes...)
			diffConfig := sdktf.NewResourceConfigShimmed(rawConfig, networkInterfaceResource.CoreConfigSchema())
			_, err := networkInterfaceResource.Diff(context.Background(), &sdktf.InstanceState{RawConfig: rawConfig}, diffConfig, nil)
			if testCase.wantCustomizeError != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantCustomizeError) {
					t.Fatalf("customize diff error = %v, want error containing %q", err, testCase.wantCustomizeError)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected customize diff error: %v", err)
			}
		})
	}
}

func networkInterfaceTestClient(t *testing.T, serverURL string) *connectivity.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	endpoints := new(sync.Map)
	config := connectivity.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		ClientConnectTimeout: 1000,
		ClientReadTimeout:    1000,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	}
	client, err := config.Client()
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	endpoints.Store("ecs", strings.TrimPrefix(serverURL, "http://"))
	return client
}

func TestUnitAliCloudECSNetworkInterfaceGeneratedImportCreateRequest(t *testing.T) {
	var mu sync.Mutex
	var captured map[string][]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form failed: %v", err)
		}
		if r.FormValue("Action") == "CreateNetworkInterface" {
			mu.Lock()
			captured = r.Form
			mu.Unlock()
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"Code":"UnitTestStop","Message":"stop after request","RequestId":"mockrid"}`)
	}))
	defer server.Close()

	client := networkInterfaceTestClient(t, server.URL)

	networkInterfaceResource := acctest.Provider.ResourcesMap["alicloud_ecs_network_interface"]
	d := schema.TestResourceDataRaw(t, networkInterfaceResource.Schema, map[string]interface{}{
		"vswitch_id":                         "vsw-unit-test",
		"private_ip_addresses":               []interface{}{"192.0.2.10"},
		"secondary_private_ip_address_count": 1,
		"ipv6_addresses":                     []interface{}{"2001:db8::10"},
		"ipv6_address_count":                 1,
		"ipv4_prefixes":                      []interface{}{"192.0.2.0/28"},
		"ipv4_prefix_count":                  1,
	})
	d.MarkNewResource()
	if err := networkInterfaceResource.Create(d, client); err == nil {
		t.Fatal("expected mock request stop")
	}
	mu.Lock()
	capturedRequest := captured
	mu.Unlock()
	if capturedRequest == nil {
		t.Fatal("CreateNetworkInterface request was not captured")
	}
	for field, want := range map[string][]string{
		"PrivateIpAddress": {"192.0.2.10"},
		"Ipv6Address":      {"2001:db8::10"},
		"Ipv4Prefix":       {"192.0.2.0/28"},
	} {
		var values []string
		for key, candidates := range capturedRequest {
			if key == field || strings.HasPrefix(key, field+".") {
				values = append(values, candidates...)
			}
		}
		if !reflect.DeepEqual(values, want) {
			t.Errorf("CreateNetworkInterface %s values = %v, want only %v", field, values, want)
		}
	}
	for _, key := range []string{"SecondaryPrivateIpAddressCount", "Ipv6AddressCount", "Ipv4PrefixCount"} {
		if value, ok := capturedRequest[key]; ok {
			t.Errorf("CreateNetworkInterface duplicated a matching list with %s = %v", key, value)
		}
	}
}

func TestUnitAliCloudECSNetworkInterfaceMatchingPairUpdateRequests(t *testing.T) {
	type capturedRequest struct {
		action string
		body   map[string][]string
	}
	var mu sync.Mutex
	var requests []capturedRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form failed: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		action := r.FormValue("Action")
		switch action {
		case "AssignPrivateIpAddresses", "UnassignPrivateIpAddresses", "AssignIpv6Addresses", "UnassignIpv6Addresses":
			mu.Lock()
			requests = append(requests, capturedRequest{action: action, body: r.Form})
			mu.Unlock()
			fmt.Fprint(w, `{"RequestId":"mockrid"}`)
		case "DescribeNetworkInterfaces":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "mockrid",
				"NetworkInterfaceSets": map[string]interface{}{
					"NetworkInterfaceSet": []interface{}{map[string]interface{}{
						"NetworkInterfaceId":          "eni-unit-test",
						"Status":                      "Available",
						"QueueNumber":                 0,
						"PrivateIpSets":               map[string]interface{}{"PrivateIpSet": []interface{}{map[string]interface{}{"Primary": false, "PrivateIpAddress": "192.0.2.10"}}},
						"Ipv6Sets":                    map[string]interface{}{"Ipv6Set": []interface{}{map[string]interface{}{"Ipv6Address": "2001:db8::10"}}},
						"Ipv4PrefixSets":              map[string]interface{}{"Ipv4PrefixSet": []interface{}{map[string]interface{}{"Ipv4Prefix": "192.0.2.0/28"}}},
						"SecurityGroupIds":            map[string]interface{}{"SecurityGroupId": []interface{}{}},
						"SourceDestCheck":             true,
						"DeleteOnRelease":             true,
						"NetworkInterfaceTrafficMode": "Standard",
						"VSwitchId":                   "vsw-unit-test",
						"NetworkInterfaceName":        "eni-unit-test",
						"PrivateIpAddress":            "192.0.2.1",
					}},
				},
			})
		case "ListTagResources":
			fmt.Fprint(w, `{"RequestId":"mockrid","TagResources":{"TagResource":[]}}`)
		default:
			fmt.Fprint(w, `{"RequestId":"mockrid"}`)
		}
	}))
	defer server.Close()
	client := networkInterfaceTestClient(t, server.URL)

	networkInterfaceResource := acctest.Provider.ResourcesMap["alicloud_ecs_network_interface"]
	state := &sdktf.InstanceState{
		ID: "eni-unit-test",
		Attributes: map[string]string{
			"vswitch_id":                         "vsw-unit-test",
			"private_ip_addresses.#":             "0",
			"secondary_private_ip_address_count": "0",
			"ipv6_addresses.#":                   "0",
			"ipv6_address_count":                 "0",
			"ipv4_prefixes.#":                    "0",
			"ipv4_prefix_count":                  "0",
		},
	}
	config := map[string]interface{}{
		"vswitch_id":                         "vsw-unit-test",
		"private_ip_addresses":               []interface{}{"192.0.2.10"},
		"secondary_private_ip_address_count": 1,
		"ipv6_addresses":                     []interface{}{"2001:db8::10"},
		"ipv6_address_count":                 1,
		"ipv4_prefixes":                      []interface{}{"192.0.2.0/28"},
		"ipv4_prefix_count":                  1,
	}
	rawConfig := networkInterfaceTestRawValue(t, networkInterfaceResource, config)
	state.RawConfig = rawConfig
	diffConfig := sdktf.NewResourceConfigShimmed(rawConfig, networkInterfaceResource.CoreConfigSchema())
	diff, err := networkInterfaceResource.Diff(context.Background(), state, diffConfig, client)
	if err != nil {
		t.Fatalf("build matching pair diff: %v", err)
	}
	data, err := schema.InternalMap(networkInterfaceResource.Schema).Data(state, diff)
	if err != nil {
		t.Fatalf("build update data: %v", err)
	}
	if err := networkInterfaceResource.Update(data, client); err != nil {
		t.Fatalf("update matching pairs: %v", err)
	}

	mu.Lock()
	capturedRequests := append([]capturedRequest(nil), requests...)
	mu.Unlock()
	if len(capturedRequests) != 3 {
		t.Fatalf("address mutation request count = %d, want 3: %#v", len(capturedRequests), capturedRequests)
	}
	seen := make(map[string]bool)
	for _, request := range capturedRequests {
		for field, want := range map[string][]string{
			"PrivateIpAddress": {"192.0.2.10"},
			"Ipv6Address":      {"2001:db8::10"},
			"Ipv4Prefix":       {"192.0.2.0/28"},
		} {
			var values []string
			for key, candidates := range request.body {
				if key == field || strings.HasPrefix(key, field+".") {
					values = append(values, candidates...)
				}
			}
			if len(values) > 0 {
				seen[field] = true
				if !reflect.DeepEqual(values, want) {
					t.Errorf("%s %s values = %v, want only %v", request.action, field, values, want)
				}
			}
		}
		for _, key := range []string{"SecondaryPrivateIpAddressCount", "Ipv6AddressCount", "Ipv4PrefixCount"} {
			if value, ok := request.body[key]; ok {
				t.Errorf("%s duplicated a matching list with %s = %v", request.action, key, value)
			}
		}
	}
	for _, key := range []string{"PrivateIpAddress", "Ipv6Address", "Ipv4Prefix"} {
		if !seen[key] {
			t.Errorf("no address mutation carried %s", key)
		}
	}
}

func TestUnitAliCloudECSNetworkInterfaceIpv6CountReadConsistency(t *testing.T) {
	testCases := []struct {
		name               string
		oldAddresses       []string
		targetCount        int
		converged          []string
		finalRead          []string
		omitFirstIpv6Set   bool
		staleFinalRead     bool
		wantUnassignCalls  int
		wantDescribeCalls  int
		wantStateAddresses []interface{}
	}{
		{
			name:               "stale final read followed by independent refresh",
			oldAddresses:       []string{"2001:db8::1", "2001:db8::2"},
			targetCount:        1,
			converged:          []string{"2001:db8::2"},
			finalRead:          []string{"2001:db8::1", "2001:db8::2"},
			staleFinalRead:     true,
			wantUnassignCalls:  1,
			wantDescribeCalls:  5,
			wantStateAddresses: []interface{}{"2001:db8::2"},
		},
		{
			name:               "zero count without ipv6 set",
			oldAddresses:       []string{"2001:db8::1"},
			targetCount:        0,
			converged:          []string{},
			finalRead:          []string{},
			omitFirstIpv6Set:   true,
			wantUnassignCalls:  1,
			wantDescribeCalls:  3,
			wantStateAddresses: []interface{}{},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var mu sync.Mutex
			describeCalls := 0
			unassignCalls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form failed: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.FormValue("Action") {
				case "UnassignIpv6Addresses":
					mu.Lock()
					unassignCalls++
					mu.Unlock()
					if value := r.FormValue("Ipv6Address.1"); value != testCase.oldAddresses[0] {
						t.Errorf("UnassignIpv6Addresses Ipv6Address.1 = %q, want %q", value, testCase.oldAddresses[0])
					}
					fmt.Fprint(w, `{"RequestId":"mockrid"}`)
				case "DescribeNetworkInterfaces":
					mu.Lock()
					describeCalls++
					currentDescribeCall := describeCalls
					mu.Unlock()
					ipv6Addresses := testCase.converged
					if testCase.staleFinalRead && (currentDescribeCall == 2 || currentDescribeCall == 3) {
						ipv6Addresses = testCase.finalRead
					}
					ipv6Sets := make([]interface{}, 0, len(ipv6Addresses))
					for _, address := range ipv6Addresses {
						ipv6Sets = append(ipv6Sets, map[string]interface{}{"Ipv6Address": address})
					}
					ipv6SetsObject := map[string]interface{}{"Ipv6Set": ipv6Sets}
					if currentDescribeCall == 1 && testCase.omitFirstIpv6Set {
						ipv6SetsObject = map[string]interface{}{}
					}
					json.NewEncoder(w).Encode(map[string]interface{}{
						"RequestId": "mockrid",
						"NetworkInterfaceSets": map[string]interface{}{
							"NetworkInterfaceSet": []interface{}{map[string]interface{}{
								"NetworkInterfaceId":          "eni-unit-test",
								"Status":                      "Available",
								"QueueNumber":                 0,
								"PrivateIpAddress":            "192.0.2.1",
								"PrivateIpSets":               map[string]interface{}{"PrivateIpSet": []interface{}{map[string]interface{}{"Primary": true, "PrivateIpAddress": "192.0.2.1"}}},
								"Ipv6Sets":                    ipv6SetsObject,
								"Ipv4PrefixSets":              map[string]interface{}{"Ipv4PrefixSet": []interface{}{}},
								"SecurityGroupIds":            map[string]interface{}{"SecurityGroupId": []interface{}{}},
								"SourceDestCheck":             true,
								"DeleteOnRelease":             true,
								"NetworkInterfaceTrafficMode": "Standard",
								"VSwitchId":                   "vsw-unit-test",
								"NetworkInterfaceName":        "eni-unit-test",
							}},
						},
					})
				case "ListTagResources":
					fmt.Fprint(w, `{"RequestId":"mockrid","TagResources":{"TagResource":[]}}`)
				default:
					t.Errorf("unexpected action %q", r.FormValue("Action"))
					w.WriteHeader(http.StatusBadRequest)
					fmt.Fprint(w, `{"Code":"UnexpectedAction","Message":"unexpected action","RequestId":"mockrid"}`)
				}
			}))
			defer server.Close()
			client := networkInterfaceTestClient(t, server.URL)

			networkInterfaceResource := acctest.Provider.ResourcesMap["alicloud_ecs_network_interface"]
			attributes := map[string]string{
				"vswitch_id":         "vsw-unit-test",
				"ipv6_addresses.#":   fmt.Sprint(len(testCase.oldAddresses)),
				"ipv6_address_count": fmt.Sprint(len(testCase.oldAddresses)),
			}
			for _, address := range testCase.oldAddresses {
				attributes[fmt.Sprintf("ipv6_addresses.%d", schema.HashString(address))] = address
			}
			state := &sdktf.InstanceState{ID: "eni-unit-test", Attributes: attributes}
			config := map[string]interface{}{
				"vswitch_id":         "vsw-unit-test",
				"ipv6_address_count": testCase.targetCount,
			}
			rawConfig := networkInterfaceTestRawValue(t, networkInterfaceResource, config)
			state.RawConfig = rawConfig
			diffConfig := sdktf.NewResourceConfigShimmed(rawConfig, networkInterfaceResource.CoreConfigSchema())
			diff, err := networkInterfaceResource.Diff(context.Background(), state, diffConfig, client)
			if err != nil {
				t.Fatalf("build IPv6 count diff: %v", err)
			}
			ipv6SetDiff := diff.Attributes["ipv6_addresses.#"]
			if ipv6SetDiff == nil || !ipv6SetDiff.NewComputed || ipv6SetDiff.New != "" {
				t.Fatalf("count-only IPv6 set diff = %#v, want computed without a concrete value", ipv6SetDiff)
			}
			for key := range diff.Attributes {
				if key != "ipv6_addresses.#" && strings.HasPrefix(key, "ipv6_addresses.") {
					t.Fatalf("count-only fixture manufactured concrete IPv6 element diff %q", key)
				}
			}
			coreSchema := networkInterfaceResource.CoreConfigSchema()
			priorValue, err := schema.StateValueFromInstanceState(state, coreSchema.ImpliedType())
			if err != nil {
				t.Fatalf("build IPv6 count prior protocol value: %v", err)
			}
			plannedValue, err := schema.ApplyDiff(priorValue, diff, coreSchema)
			if err != nil {
				t.Fatalf("build IPv6 count planned protocol value: %v", err)
			}
			if plannedValue.GetAttr("ipv6_addresses").IsKnown() {
				t.Fatal("count-only planned IPv6 addresses must be unknown")
			}
			applyDiff, err := schema.DiffFromValues(context.Background(), priorValue, plannedValue, rawConfig, networkInterfaceResource)
			if err != nil {
				t.Fatalf("rebuild IPv6 count apply diff: %v", err)
			}
			for key := range applyDiff.Attributes {
				if strings.HasPrefix(key, "ipv6_addresses.") {
					t.Fatalf("count-only apply fixture manufactured IPv6 address diff %q", key)
				}
			}
			data, err := schema.InternalMap(networkInterfaceResource.Schema).Data(state, applyDiff)
			if err != nil {
				t.Fatalf("build IPv6 count update data: %v", err)
			}
			if data.HasChange("ipv6_addresses") {
				t.Fatal("count-only apply fixture must not manufacture an IPv6 address list diff")
			}
			if err := networkInterfaceResource.Update(data, client); err != nil {
				t.Fatalf("update IPv6 count: %v", err)
			}
			updateState := data.State()
			if updateState == nil {
				t.Fatal("update returned empty state")
			}
			if value := updateState.Attributes["ipv6_addresses.#"]; value != fmt.Sprint(testCase.targetCount) {
				t.Errorf("ipv6_addresses.# after update = %q, want %d", value, testCase.targetCount)
			}

			refreshData := networkInterfaceResource.Data(updateState)
			if err := networkInterfaceResource.Read(refreshData, client); err != nil {
				t.Fatalf("read IPv6 count during independent refresh: %v", err)
			}
			refreshState := refreshData.State()
			if refreshState == nil {
				t.Fatal("independent refresh returned empty state")
			}
			if value := refreshState.Attributes["ipv6_addresses.#"]; value != fmt.Sprint(testCase.targetCount) {
				t.Errorf("ipv6_addresses.# after independent refresh = %q, want %d", value, testCase.targetCount)
			}
			actualAddresses := refreshData.Get("ipv6_addresses").(*schema.Set)
			expectedAddresses := schema.NewSet(schema.HashString, testCase.wantStateAddresses)
			if !reflect.DeepEqual(actualAddresses.List(), expectedAddresses.List()) {
				t.Errorf("ipv6_addresses after independent refresh = %#v, want %#v", actualAddresses.List(), expectedAddresses.List())
			}
			actualFlatAddresses := make(map[string]string)
			for key, value := range refreshState.Attributes {
				if key == "ipv6_addresses.#" || !strings.HasPrefix(key, "ipv6_addresses.") {
					continue
				}
				actualFlatAddresses[key] = value
			}
			if len(actualFlatAddresses) != len(testCase.wantStateAddresses) {
				t.Errorf("flat IPv6 address attributes after independent refresh = %#v, want %d entries", actualFlatAddresses, len(testCase.wantStateAddresses))
			}
			ipv6AddressHash := networkInterfaceResource.Schema["ipv6_addresses"].ZeroValue().(*schema.Set).F
			for _, address := range testCase.wantStateAddresses {
				key := fmt.Sprintf("ipv6_addresses.%d", ipv6AddressHash(address))
				if value := refreshState.Attributes[key]; value != address {
					t.Errorf("refresh state %s = %q, want %q", key, value, address)
				}
			}

			mu.Lock()
			actualUnassignCalls := unassignCalls
			actualDescribeCalls := describeCalls
			mu.Unlock()
			if actualUnassignCalls != testCase.wantUnassignCalls {
				t.Fatalf("UnassignIpv6Addresses calls = %d, want %d", actualUnassignCalls, testCase.wantUnassignCalls)
			}
			if actualDescribeCalls != testCase.wantDescribeCalls {
				t.Fatalf("DescribeNetworkInterfaces calls = %d, want %d", actualDescribeCalls, testCase.wantDescribeCalls)
			}
		})
	}
}

func TestUnitAliCloudECSNetworkInterfaceIpv6CountProtocolApplyState(t *testing.T) {
	oldAddresses := []string{"2001:db8::1", "2001:db8::2"}
	convergedAddresses := []string{"2001:db8::2"}
	var mu sync.Mutex
	describeCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form failed: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.FormValue("Action") {
		case "UnassignIpv6Addresses":
			fmt.Fprint(w, `{"RequestId":"mockrid"}`)
		case "DescribeNetworkInterfaces":
			mu.Lock()
			describeCalls++
			currentDescribeCall := describeCalls
			mu.Unlock()
			ipv6Addresses := convergedAddresses
			if currentDescribeCall == 2 || currentDescribeCall == 3 {
				ipv6Addresses = oldAddresses
			}
			ipv6Sets := make([]interface{}, 0, len(ipv6Addresses))
			for _, address := range ipv6Addresses {
				ipv6Sets = append(ipv6Sets, map[string]interface{}{"Ipv6Address": address})
			}
			json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "mockrid",
				"NetworkInterfaceSets": map[string]interface{}{
					"NetworkInterfaceSet": []interface{}{map[string]interface{}{
						"NetworkInterfaceId":          "eni-unit-test",
						"Status":                      "Available",
						"QueueNumber":                 0,
						"PrivateIpAddress":            "192.0.2.1",
						"PrivateIpSets":               map[string]interface{}{"PrivateIpSet": []interface{}{map[string]interface{}{"Primary": true, "PrivateIpAddress": "192.0.2.1"}}},
						"Ipv6Sets":                    map[string]interface{}{"Ipv6Set": ipv6Sets},
						"Ipv4PrefixSets":              map[string]interface{}{"Ipv4PrefixSet": []interface{}{}},
						"SecurityGroupIds":            map[string]interface{}{"SecurityGroupId": []interface{}{}},
						"SourceDestCheck":             true,
						"DeleteOnRelease":             true,
						"NetworkInterfaceTrafficMode": "Standard",
						"VSwitchId":                   "vsw-unit-test",
						"NetworkInterfaceName":        "eni-unit-test",
					}},
				},
			})
		case "ListTagResources":
			fmt.Fprint(w, `{"RequestId":"mockrid","TagResources":{"TagResource":[]}}`)
		default:
			t.Errorf("unexpected action %q", r.FormValue("Action"))
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"Code":"UnexpectedAction","Message":"unexpected action","RequestId":"mockrid"}`)
		}
	}))
	defer server.Close()
	client := networkInterfaceTestClient(t, server.URL)

	networkInterfaceResource := acctest.Provider.ResourcesMap["alicloud_ecs_network_interface"]
	attributeTypes := make(map[string]tftypes.Type)
	coreSchema := networkInterfaceResource.CoreConfigSchema()
	for name, attribute := range coreSchema.Attributes {
		attributeTypes[name] = networkInterfaceTestProtocolAttributeType(t, attribute.Type)
	}
	for name, block := range coreSchema.BlockTypes {
		attributeTypes[name] = networkInterfaceTestProtocolAttributeType(t, block.ImpliedType())
	}
	objectType := tftypes.Object{AttributeTypes: attributeTypes}
	addressSet := func(addresses []string) tftypes.Value {
		values := make([]tftypes.Value, 0, len(addresses))
		for _, address := range addresses {
			values = append(values, tftypes.NewValue(tftypes.String, address))
		}
		return tftypes.NewValue(objectType.AttributeTypes["ipv6_addresses"], values)
	}
	provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{
		"alicloud_ecs_network_interface": networkInterfaceResource,
	}}
	provider.SetMeta(client)
	providerServer := provider.GRPCProvider()
	ctx := context.Background()

	priorState := networkInterfaceTestProtocolDynamic(t, objectType, networkInterfaceTestProtocolObject(t, objectType, map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, "eni-unit-test"),
		"vswitch_id":         tftypes.NewValue(tftypes.String, "vsw-unit-test"),
		"ipv6_addresses":     addressSet(oldAddresses),
		"ipv6_address_count": tftypes.NewValue(tftypes.Number, big.NewFloat(2)),
	}))
	config := networkInterfaceTestProtocolDynamic(t, objectType, networkInterfaceTestProtocolObject(t, objectType, map[string]tftypes.Value{
		"vswitch_id":         tftypes.NewValue(tftypes.String, "vsw-unit-test"),
		"ipv6_address_count": tftypes.NewValue(tftypes.Number, big.NewFloat(1)),
	}))
	proposedNewState := networkInterfaceTestProtocolDynamic(t, objectType, networkInterfaceTestProtocolObject(t, objectType, map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, "eni-unit-test"),
		"vswitch_id":         tftypes.NewValue(tftypes.String, "vsw-unit-test"),
		"ipv6_addresses":     addressSet(oldAddresses),
		"ipv6_address_count": tftypes.NewValue(tftypes.Number, big.NewFloat(1)),
	}))
	plan, err := providerServer.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_ecs_network_interface",
		PriorState:       priorState,
		ProposedNewState: proposedNewState,
		Config:           config,
	})
	if err != nil {
		t.Fatalf("plan IPv6 count update: %v", err)
	}
	for _, diagnostic := range plan.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("plan IPv6 count update diagnostic: %+v", *diagnostic)
		}
	}
	updated, err := providerServer.ApplyResourceChange(ctx, &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "alicloud_ecs_network_interface",
		PriorState:     priorState,
		PlannedState:   plan.PlannedState,
		Config:         config,
		PlannedPrivate: plan.PlannedPrivate,
	})
	if err != nil {
		t.Fatalf("apply IPv6 count update: %v", err)
	}
	for _, diagnostic := range updated.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("apply IPv6 count update diagnostic: %+v", *diagnostic)
		}
	}

	attributes := networkInterfaceTestProtocolAttributes(t, objectType, updated.NewState)
	var addresses []tftypes.Value
	if err := attributes["ipv6_addresses"].As(&addresses); err != nil {
		t.Fatalf("read applied IPv6 addresses: %v", err)
	}
	if len(addresses) != 1 {
		t.Fatalf("applied IPv6 address count = %d, want 1; state count attribute is 1", len(addresses))
	}
	var address string
	if err := addresses[0].As(&address); err != nil {
		t.Fatalf("read applied IPv6 address: %v", err)
	}
	if address != convergedAddresses[0] {
		t.Errorf("applied IPv6 address = %q, want %q", address, convergedAddresses[0])
	}
	var count big.Float
	if err := attributes["ipv6_address_count"].As(&count); err != nil {
		t.Fatalf("read applied IPv6 address count: %v", err)
	}
	countValue, _ := count.Int64()
	if countValue != 1 {
		t.Errorf("applied ipv6_address_count = %d, want 1", countValue)
	}
	mu.Lock()
	actualDescribeCalls := describeCalls
	mu.Unlock()
	if actualDescribeCalls != 4 {
		t.Errorf("DescribeNetworkInterfaces calls = %d, want 4", actualDescribeCalls)
	}
}

func TestUnitAliCloudECSNetworkInterfaceAssignIpv6Retries(t *testing.T) {
	testCases := []struct {
		name              string
		config            map[string]interface{}
		explicitList      bool
		failureCode       string
		wantAssignCalls   int
		wantDescribeCalls int
		wantError         bool
	}{
		{
			name:              "count retries task conflict",
			config:            map[string]interface{}{"ipv6_address_count": 1},
			failureCode:       "TaskConflict",
			wantAssignCalls:   2,
			wantDescribeCalls: 2,
		},
		{
			name: "explicit list retries eni operation conflict",
			config: map[string]interface{}{
				"ipv6_addresses":     []interface{}{"2001:db8::10"},
				"ipv6_address_count": 1,
			},
			explicitList:      true,
			failureCode:       "InvalidOperation.EniOperationConflict",
			wantAssignCalls:   2,
			wantDescribeCalls: 2,
		},
		{
			name:              "count rejects invalid parameter",
			config:            map[string]interface{}{"ipv6_address_count": 1},
			failureCode:       "InvalidParameter",
			wantAssignCalls:   1,
			wantDescribeCalls: 0,
			wantError:         true,
		},
		{
			name: "explicit list rejects invalid parameter",
			config: map[string]interface{}{
				"ipv6_addresses":     []interface{}{"2001:db8::10"},
				"ipv6_address_count": 1,
			},
			explicitList:      true,
			failureCode:       "InvalidParameter",
			wantAssignCalls:   1,
			wantDescribeCalls: 0,
			wantError:         true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var mu sync.Mutex
			assignCalls := 0
			describeCalls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form failed: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.FormValue("Action") {
				case "AssignIpv6Addresses":
					mu.Lock()
					assignCalls++
					currentAssignCall := assignCalls
					mu.Unlock()
					if testCase.explicitList {
						if value := r.FormValue("Ipv6Address.1"); value != "2001:db8::10" {
							t.Errorf("AssignIpv6Addresses Ipv6Address.1 = %q, want 2001:db8::10", value)
						}
						if value := r.FormValue("Ipv6AddressCount"); value != "" {
							t.Errorf("AssignIpv6Addresses unexpectedly sent Ipv6AddressCount = %q", value)
						}
					} else if value := r.FormValue("Ipv6AddressCount"); value != "1" {
						t.Errorf("AssignIpv6Addresses Ipv6AddressCount = %q, want 1", value)
					}
					if currentAssignCall == 1 {
						w.WriteHeader(http.StatusBadRequest)
						json.NewEncoder(w).Encode(map[string]interface{}{
							"Code":      testCase.failureCode,
							"Message":   "unit test response",
							"RequestId": "mockrid",
						})
						return
					}
					fmt.Fprint(w, `{"RequestId":"mockrid"}`)
				case "DescribeNetworkInterfaces":
					mu.Lock()
					describeCalls++
					mu.Unlock()
					json.NewEncoder(w).Encode(map[string]interface{}{
						"RequestId": "mockrid",
						"NetworkInterfaceSets": map[string]interface{}{
							"NetworkInterfaceSet": []interface{}{map[string]interface{}{
								"NetworkInterfaceId":          "eni-unit-test",
								"Status":                      "Available",
								"QueueNumber":                 0,
								"PrivateIpAddress":            "192.0.2.1",
								"PrivateIpSets":               map[string]interface{}{"PrivateIpSet": []interface{}{map[string]interface{}{"Primary": true, "PrivateIpAddress": "192.0.2.1"}}},
								"Ipv6Sets":                    map[string]interface{}{"Ipv6Set": []interface{}{map[string]interface{}{"Ipv6Address": "2001:db8::10"}}},
								"Ipv4PrefixSets":              map[string]interface{}{"Ipv4PrefixSet": []interface{}{}},
								"SecurityGroupIds":            map[string]interface{}{"SecurityGroupId": []interface{}{}},
								"SourceDestCheck":             true,
								"DeleteOnRelease":             true,
								"NetworkInterfaceTrafficMode": "Standard",
								"VSwitchId":                   "vsw-unit-test",
								"NetworkInterfaceName":        "eni-unit-test",
							}},
						},
					})
				case "ListTagResources":
					fmt.Fprint(w, `{"RequestId":"mockrid","TagResources":{"TagResource":[]}}`)
				default:
					t.Errorf("unexpected action %q", r.FormValue("Action"))
					w.WriteHeader(http.StatusBadRequest)
					fmt.Fprint(w, `{"Code":"UnexpectedAction","Message":"unexpected action","RequestId":"mockrid"}`)
				}
			}))
			defer server.Close()
			client := networkInterfaceTestClient(t, server.URL)

			networkInterfaceResource := acctest.Provider.ResourcesMap["alicloud_ecs_network_interface"]
			state := &sdktf.InstanceState{ID: "eni-unit-test", Attributes: map[string]string{
				"vswitch_id":         "vsw-unit-test",
				"ipv6_addresses.#":   "0",
				"ipv6_address_count": "0",
			}}
			config := map[string]interface{}{"vswitch_id": "vsw-unit-test"}
			for key, value := range testCase.config {
				config[key] = value
			}
			rawConfig := networkInterfaceTestRawValue(t, networkInterfaceResource, config)
			state.RawConfig = rawConfig
			diffConfig := sdktf.NewResourceConfigShimmed(rawConfig, networkInterfaceResource.CoreConfigSchema())
			diff, err := networkInterfaceResource.Diff(context.Background(), state, diffConfig, client)
			if err != nil {
				t.Fatalf("build AssignIpv6Addresses diff: %v", err)
			}
			data, err := schema.InternalMap(networkInterfaceResource.Schema).Data(state, diff)
			if err != nil {
				t.Fatalf("build AssignIpv6Addresses update data: %v", err)
			}
			updateErr := networkInterfaceResource.Update(data, client)
			if testCase.wantError {
				if updateErr == nil || !strings.Contains(updateErr.Error(), testCase.failureCode) {
					t.Fatalf("update error = %v, want %s", updateErr, testCase.failureCode)
				}
			} else if updateErr != nil {
				t.Fatalf("update after transient response: %v", updateErr)
			}
			mu.Lock()
			actualAssignCalls := assignCalls
			actualDescribeCalls := describeCalls
			mu.Unlock()
			if actualAssignCalls != testCase.wantAssignCalls {
				t.Errorf("AssignIpv6Addresses calls = %d, want %d", actualAssignCalls, testCase.wantAssignCalls)
			}
			if actualDescribeCalls != testCase.wantDescribeCalls {
				t.Errorf("DescribeNetworkInterfaces calls = %d, want %d", actualDescribeCalls, testCase.wantDescribeCalls)
			}
		})
	}
}

func TestAccAliCloudECSNetworkInterface_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 255)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"network_interface_name": name,
					"vswitch_id":             "${alicloud_vswitch.default.id}",
					"security_group_ids":     []string{"${alicloud_security_group.default.0.id}"},
					"resource_group_id":      "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interface_name": CHECKSET,
						"vswitch_id":             CHECKSET,
						"security_group_ids.#":   "1",
						"resource_group_id":      CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_ip_addresses": []string{fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand), fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand+1), fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand+2)},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_ip_addresses.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"queue_number": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"queue_number": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "Test For Terraform",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "Test For Terraform",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"network_interface_name": name + "Update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interface_name": name + "Update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_ip_addresses": []string{fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand+1), fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand+2)},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_ip_addresses.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_ip_addresses":   []string{fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand), fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand+1), fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand+2)},
					"network_interface_name": name,
					"description":            "Test For Terraform Update",
					"queue_number":           "2",
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_ip_addresses.#": "3",
						"network_interface_name": name,
						"description":            "Test For Terraform Update",
						"queue_number":           "2",
						"tags.%":                 "2",
						"tags.Created":           "TF-update",
						"tags.For":               "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": []string{"${alicloud_security_group.default.0.id}", "${alicloud_security_group.default.1.id}", "${alicloud_security_group.default.2.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_ids.#": "3",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudECSNetworkInterface_primary_ip_address(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceIpv6Dependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"network_interface_name": name,
					"vswitch_id":             "${alicloud_vswitch.default.id}",
					"security_group_ids":     []string{"${alicloud_security_group.default.id}"},
					"resource_group_id":      "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"primary_ip_address":     "${cidrhost(alicloud_vswitch.default.cidr_block, 26)}",
					"ipv6_addresses":         []string{"${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 64)}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interface_name": CHECKSET,
						"vswitch_id":             CHECKSET,
						"security_group_ids.#":   "1",
						"resource_group_id":      CHECKSET,
						"primary_ip_address":     CHECKSET,
						"ipv6_addresses.#":       "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_addresses": []string{
						"${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 64)}",
						"${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 32)}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_addresses.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_addresses": []string{
						"${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 32)}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_addresses.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSNetworkInterface_secondary_private_ip_address_count(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceIpv6Dependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"network_interface_name": name,
					"vswitch_id":             "${alicloud_vswitch.default.id}",
					"security_group_ids":     []string{"${alicloud_security_group.default.id}"},
					"resource_group_id":      "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"ipv6_address_count":     "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interface_name": CHECKSET,
						"vswitch_id":             CHECKSET,
						"security_group_ids.#":   "1",
						"resource_group_id":      CHECKSET,
						"ipv6_address_count":     "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"secondary_private_ip_address_count": "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"secondary_private_ip_address_count": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"secondary_private_ip_address_count": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"secondary_private_ip_address_count": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_address_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_address_count": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_address_count": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_address_count": "1",
						"ipv6_addresses.#":   "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSNetworkInterface_ipv4_prefix_address(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	acctest.CheckoutSupportedRegions(t, true, connectivity.EcsActivationsSupportRegions)
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceIpv4PrefixDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"network_interface_name": name,
					"vswitch_id":             "${alicloud_vswitch.default.id}",
					"security_group_ids":     []string{"${alicloud_security_group.default.id}"},
					"resource_group_id":      "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"primary_ip_address":     "${cidrhost(alicloud_vswitch.default.cidr_block, 26)}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interface_name": CHECKSET,
						"vswitch_id":             CHECKSET,
						"security_group_ids.#":   "1",
						"resource_group_id":      CHECKSET,
						"primary_ip_address":     CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv4_prefixes": []string{
						"172.16.10.16/28",
						"172.16.10.32/28",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv4_prefixes.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv4_prefixes": []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv4_prefixes.#": "0",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSNetworkInterface_ipv4_prefix_count(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	acctest.CheckoutSupportedRegions(t, true, connectivity.EcsActivationsSupportRegions)
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceIpv4PrefixDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"network_interface_name":         name,
					"vswitch_id":                     "${alicloud_vswitch.default.id}",
					"security_group_ids":             []string{"${alicloud_security_group.default.id}"},
					"resource_group_id":              "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"network_interface_traffic_mode": "HighPerformance",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interface_name":         CHECKSET,
						"vswitch_id":                     CHECKSET,
						"security_group_ids.#":           "1",
						"resource_group_id":              CHECKSET,
						"network_interface_traffic_mode": "HighPerformance",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv4_prefix_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv4_prefix_count": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv4_prefix_count": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv4_prefix_count": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"source_dest_check": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_dest_check": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"source_dest_check": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_dest_check": "false",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

var AlicloudEcsNetworkInterfaceMap = map[string]string{
	"mac":                    CHECKSET,
	"network_interface_name": CHECKSET,
	"primary_ip_address":     CHECKSET,
	"queue_number":           CHECKSET,
	"resource_group_id":      CHECKSET,
	"status":                 CHECKSET,
	"vswitch_id":             CHECKSET,
}

func TestAccAliCloudECSNetworkInterface_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(2, 253)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                               name,
					"vswitch_id":                         "${alicloud_vswitch.default.id}",
					"security_groups":                    []string{"${alicloud_security_group.default.0.id}", "${alicloud_security_group.default.1.id}", "${alicloud_security_group.default.2.id}"},
					"resource_group_id":                  "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"description":                        name,
					"private_ip":                         fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand),
					"queue_number":                       "1",
					"secondary_private_ip_address_count": "1",
					"source_dest_check":                  "true",
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                               CHECKSET,
						"vswitch_id":                         CHECKSET,
						"security_groups.#":                  "3",
						"resource_group_id":                  CHECKSET,
						"description":                        name,
						"private_ip":                         CHECKSET,
						"queue_number":                       "1",
						"secondary_private_ip_address_count": "1",
						"source_dest_check":                  "true",
						"tags.%":                             "2",
						"tags.Created":                       "TF-update",
						"tags.For":                           "Test-update",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSNetworkInterface_basic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(2, 253)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":              name,
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"security_groups":   []string{"${alicloud_security_group.default.0.id}"},
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"description":       name,
					"private_ip":        fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand),
					"queue_number":      "1",
					"private_ips_count": "1",
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":              CHECKSET,
						"vswitch_id":        CHECKSET,
						"security_groups.#": "1",
						"resource_group_id": CHECKSET,
						"description":       name,
						"private_ip":        CHECKSET,
						"queue_number":      "1",
						"private_ips_count": "1",
						"tags.%":            "2",
						"tags.Created":      "TF-update",
						"tags.For":          "Test-update",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSNetworkInterface_basic3(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(2, 253)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                 name,
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"security_groups":      []string{"${alicloud_security_group.default.0.id}"},
					"resource_group_id":    "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"description":          name,
					"instance_type":        "Trunk",
					"private_ip_addresses": []string{fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand), fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand+1)},
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                   CHECKSET,
						"vswitch_id":             CHECKSET,
						"security_groups.#":      "1",
						"resource_group_id":      CHECKSET,
						"description":            name,
						"instance_type":          "Trunk",
						"private_ip_addresses.#": "2",
						"tags.%":                 "2",
						"tags.Created":           "TF-update",
						"tags.For":               "Test-update",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSNetworkInterface_basic4(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(2, 253)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                 name,
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"security_groups":      []string{"${alicloud_security_group.default.0.id}"},
					"resource_group_id":    "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"description":          name,
					"delete_on_release":    "false",
					"private_ip_addresses": []string{fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand), fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand+1)},
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":              CHECKSET,
						"vswitch_id":        CHECKSET,
						"security_groups.#": "1",
						"resource_group_id": CHECKSET,
						"description":       name,
						"delete_on_release": "false",
						"private_ips.#":     "2",
						"tags.%":            "2",
						"tags.Created":      "TF-update",
						"tags.For":          "Test-update",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSNetworkInterface_deleteOnRelease(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(2, 253)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"network_interface_name": name,
					"vswitch_id":             "${alicloud_vswitch.default.id}",
					"security_group_ids":     []string{"${alicloud_security_group.default.0.id}"},
					"delete_on_release":      "true",
					"resource_group_id":      "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_interface_name": CHECKSET,
						"vswitch_id":             CHECKSET,
						"security_group_ids.#":   "1",
						"delete_on_release":      "true",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delete_on_release": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delete_on_release": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delete_on_release": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delete_on_release": "true",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudECSNetworkInterface_name_deprecated(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(2, 253)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":               name,
					"vswitch_id":         "${alicloud_vswitch.default.id}",
					"security_group_ids": []string{"${alicloud_security_group.default.0.id}"},
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                 CHECKSET,
						"vswitch_id":           CHECKSET,
						"security_group_ids.#": "1",
						"resource_group_id":    CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name": name + "Update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name + "Update",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSNetworkInterface_private_ips_deprecated(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(2, 253)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":               name,
					"vswitch_id":         "${alicloud_vswitch.default.id}",
					"security_group_ids": []string{"${alicloud_security_group.default.0.id}"},
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                 CHECKSET,
						"vswitch_id":           CHECKSET,
						"security_group_ids.#": "1",
						"resource_group_id":    CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_ips": []string{fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand), fmt.Sprintf("${cidrhost(alicloud_vswitch.default.cidr_block, %d)}", rand+1)},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_ips.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSNetworkInterface_private_ips_count_deprecated(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(2, 253)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":               name,
					"vswitch_id":         "${alicloud_vswitch.default.id}",
					"security_group_ids": []string{"${alicloud_security_group.default.0.id}", "${alicloud_security_group.default.1.id}", "${alicloud_security_group.default.2.id}"},
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                 CHECKSET,
						"vswitch_id":           CHECKSET,
						"security_group_ids.#": "3",
						"resource_group_id":    CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_ips_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_ips_count": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSNetworkInterface_security_groups_deprecated(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_network_interface.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsNetworkInterfaceMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEcsNetworkInterface")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(2, 253)
	name := fmt.Sprintf("tf-testacc%secsnetworkinterface%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsNetworkInterfaceBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":              name,
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"security_groups":   []string{"${alicloud_security_group.default.0.id}"},
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":              CHECKSET,
						"vswitch_id":        CHECKSET,
						"security_groups.#": "1",
						"resource_group_id": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.default.0.id}", "${alicloud_security_group.default.1.id}", "${alicloud_security_group.default.2.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "3",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func AliCloudEcsNetworkInterfaceBasicDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
  		status = "OK"
	}

	data "alicloud_zones" "default" {
  		available_resource_creation = "VSwitch"
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "172.16.0.0/16"
	}
	resource "alicloud_vswitch" "default" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "172.16.0.0/24"
  		zone_id      = data.alicloud_zones.default.zones.0.id
  		vswitch_name = var.name
	}

	resource "alicloud_security_group" "default" {
  		count  = 3
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}
`, name)
}

func AliCloudEcsNetworkInterfaceIpv6Dependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
    available_resource_creation= "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name       = "${var.name}"
  cidr_block = "172.16.0.0/16"
  enable_ipv6 = "true"
}
resource "alicloud_vswitch" "default" {
  vpc_id            = "${alicloud_vpc.default.id}"
  cidr_block        = "172.16.0.0/24"
  zone_id                = "${data.alicloud_zones.default.zones.0.id}"
  vswitch_name           = "${var.name}"
  ipv6_cidr_block_mask   =  64
}

resource "alicloud_security_group" "default" {
    name = "${var.name}"
    vpc_id = alicloud_vpc.default.id
}
data "alicloud_resource_manager_resource_groups" "default"{
	status = "OK"
}
`, name)
}

func AliCloudEcsNetworkInterfaceIpv4PrefixDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
    available_resource_creation= "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name       = "${var.name}"
  cidr_block = "172.16.0.0/12"
}
resource "alicloud_vswitch" "default" {
  vpc_id            = "${alicloud_vpc.default.id}"
  cidr_block        = "172.16.0.0/16"
  zone_id                = "${data.alicloud_zones.default.zones.0.id}"
  vswitch_name           = "${var.name}"
}

resource "alicloud_security_group" "default" {
    name = "${var.name}"
    vpc_id = "${alicloud_vpc.default.id}"
}

resource "alicloud_vpc_vswitch_cidr_reservation" "default" {
	vswitch_id = "${alicloud_vswitch.default.id}"
	cidr_reservation_cidr = "172.16.10.0/24"
}

resource "alicloud_ecs_network_interface" "example" {
    name = "${var.name}"
	vswitch_id = "${alicloud_vswitch.default.id}"
    security_groups = [ "${alicloud_security_group.default.id}" ]
	depends_on = ["alicloud_vpc_vswitch_cidr_reservation.default"]
}

data "alicloud_resource_manager_resource_groups" "default"{
	status = "OK"
}
`, name)
}
