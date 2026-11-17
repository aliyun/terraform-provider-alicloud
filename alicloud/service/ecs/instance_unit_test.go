package ecs

// White-box unit tests for alicloud_instance, split out of the external
// ecs_test file. These tests call the resourceAliCloudInstance factory and
// unexported CRUD funcs (resourceAliCloudInstance Create/Read), so they must
// live in the internal package ecs test binary (mirroring disk_unit_test.go).
// Provider().ResourcesMap is replaced with unitTestProviderResources to avoid
// importing acctest (import cycle: alicloud -> service/ecs).

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/features"
	"github.com/hashicorp/go-cty/cty"
	ctyjson "github.com/hashicorp/go-cty/cty/json"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// TestUnitAliCloudInstanceImageUpdateForcesNew exercises the diff decision without the API.
func TestUnitAliCloudInstanceImageUpdateForcesNew(t *testing.T) {
	testCases := []struct {
		name            string
		replaceEnabled  bool
		stateImageId    string
		configImageId   string
		wantRequiresNew bool
	}{
		{
			name:            "enabled forces a replacement",
			replaceEnabled:  true,
			stateImageId:    "image-before",
			configImageId:   "image-after",
			wantRequiresNew: true,
		},
		{
			name:            "disabled keeps the update in place",
			replaceEnabled:  false,
			stateImageId:    "image-before",
			configImageId:   "image-after",
			wantRequiresNew: false,
		},
		{
			// An instance created from a launch template has no image_id of its own, so there is no
			// user chosen image being replaced.
			name:            "an image_id that was empty in state is left alone",
			replaceEnabled:  true,
			stateImageId:    "",
			configImageId:   "image-after",
			wantRequiresNew: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// A fresh resource per case: ForceNew is recorded on the schema, so cases would
			// otherwise leak into each other through a shared schema map.
			instanceResource := resourceAliCloudInstance()
			state := &sdktf.InstanceState{
				ID:         "i-unit-test",
				Attributes: map[string]string{"image_id": testCase.stateImageId},
			}
			config := sdktf.NewResourceConfigRaw(map[string]interface{}{
				"image_id": testCase.configImageId,
			})
			client := &connectivity.AliyunClient{
				Features: features.Features{
					EcsInstance: features.EcsInstance{ReplaceOnImageUpdate: testCase.replaceEnabled},
				},
			}

			diff, err := instanceResource.Diff(context.Background(), state, config, client)
			if err != nil {
				t.Fatalf("diff: %s", err)
			}
			attribute, ok := diff.Attributes["image_id"]
			if !ok {
				t.Fatalf("expected image_id to be part of the diff, got %#v", diff.Attributes)
			}
			if attribute.RequiresNew != testCase.wantRequiresNew {
				t.Fatalf("image_id RequiresNew = %t, want %t", attribute.RequiresNew, testCase.wantRequiresNew)
			}
		})
	}
}

const unitTestMockInstanceID = "i-mock-managed-host-1"
const unitTestMockManagedHostID = "mh-mock-1234567890"

// The MANAGED_HOST_ID query attribute is a plain passthrough value: the provider
// requests it only when the user configures it in additional_attributes. The
// trigger value is MANAGED_HOST_ID per the ManagedHost OpenAPI change doc; the
// PascalCase ManagedHostId is only the response field inside AdditionalInfo.
const unitTestManagedHostIdAdditionalAttribute = "MANAGED_HOST_ID"

func TestUnitAliCloudInstanceManagedHostId(t *testing.T) {
	var mu sync.Mutex
	// instanceOnManagedHost simulates the cloud-side state: DescribeInstances returns
	// AdditionalInfo.ManagedHostId only for instances created on a managed host and only
	// when the query requests the ManagedHostId attribute.
	var instanceOnManagedHost bool
	type capturedRequest struct {
		action          string
		managedHostID   string
		additionalAttrs []string
	}
	var requests []capturedRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form failed: %v", err)
		}
		action := r.FormValue("Action")
		managedHostID := r.FormValue("ManagedHostId")
		var additionalAttrs []string
		if vs := r.Form["AdditionalAttributes"]; len(vs) > 0 {
			additionalAttrs = append(additionalAttrs, vs...)
		}
		for i := 1; ; i++ {
			v := r.FormValue(fmt.Sprintf("AdditionalAttributes.%d", i))
			if v == "" {
				break
			}
			additionalAttrs = append(additionalAttrs, v)
		}
		mu.Lock()
		requests = append(requests, capturedRequest{action: action, managedHostID: managedHostID, additionalAttrs: additionalAttrs})
		if action == "RunInstances" && managedHostID != "" {
			instanceOnManagedHost = true
		}
		onManagedHost := instanceOnManagedHost
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "RunInstances":
			fmt.Fprintf(w, `{"RequestId":"mockrid","InstanceIdSets":{"InstanceIdSet":["%s"]}}`, unitTestMockInstanceID)
		case "DescribeInstances":
			var additionalInfo string
			hasTrigger := false
			for _, attr := range additionalAttrs {
				if attr == unitTestManagedHostIdAdditionalAttribute {
					hasTrigger = true
					break
				}
			}
			if onManagedHost && hasTrigger {
				additionalInfo = fmt.Sprintf(`,"AdditionalInfo":{"ManagedHostId":"%s"}`, unitTestMockManagedHostID)
			}
			fmt.Fprintf(w, `{"RequestId":"mockrid","TotalCount":1,"PageNumber":1,"PageSize":10,"Instances":{"Instance":[{"InstanceId":"%s","Status":"Running","InstanceName":"%s","ImageId":"aliyun-2193317896-mock","InstanceType":"ecs.n4.small","ZoneId":"cn-hangzhou-i","RegionId":"cn-hangzhou","InstanceChargeType":"PostPaid","SpotInterruptionBehavior":""%s}]}}`, unitTestMockInstanceID, unitTestMockInstanceID, additionalInfo)
		case "DescribeDisks":
			fmt.Fprintf(w, `{"RequestId":"mockrid","TotalCount":1,"Disks":{"Disk":[{"DiskId":"d-mock-system-disk","InstanceId":"%s","Category":"cloud_efficiency","DiskName":"mock-system-disk","Size":40,"Type":"system","Status":"In_use"}]}}`, unitTestMockInstanceID)
		case "DescribeInstanceMaintenanceAttributes":
			fmt.Fprintf(w, `{"RequestId":"mockrid","MaintenanceAttributes":{"MaintenanceAttribute":[{"InstanceId":"%s","NotifyOnMaintenance":false}]}}`, unitTestMockInstanceID)
		case "DescribeInstanceAttribute":
			fmt.Fprintf(w, `{"RequestId":"mockrid","InstanceId":"%s"}`, unitTestMockInstanceID)
		case "DescribeInstanceAttachmentAttributes":
			fmt.Fprintf(w, `{"RequestId":"mockrid","Instances":{"Instance":[{"InstanceId":"%s","PrivatePoolOptionsMatchCriteria":"","PrivatePoolOptionsId":""}]}}`, unitTestMockInstanceID)
		default:
			fmt.Fprint(w, `{"RequestId":"mockrid"}`)
		}
	}))
	defer server.Close()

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
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	}
	rawClient, err := config.Client()
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	// Both the tea RPC layer and the legacy SDK prepend the protocol scheme themselves,
	// so the endpoint is stored without a scheme.
	endpoints.Store("ecs", strings.TrimPrefix(server.URL, "http://"))

	resources := unitTestProviderResources()

	createInstance := func(t *testing.T, managedHostID string, additionalAttributes []interface{}) *schema.ResourceData {
		t.Helper()
		raw := map[string]interface{}{"instance_name": "tf-mock-managed-host-instance"}
		if managedHostID != "" {
			raw["managed_host_id"] = managedHostID
		}
		if len(additionalAttributes) > 0 {
			raw["additional_attributes"] = additionalAttributes
		}
		d := schema.TestResourceDataRaw(t, resources["alicloud_instance"].Schema, raw)
		d.MarkNewResource()
		if err := resourceAliCloudInstanceCreate(d, rawClient); err != nil {
			t.Fatalf("create instance failed: %v", err)
		}
		return d
	}

	t.Run("SchemaManagedHostId", func(t *testing.T) {
		s, ok := resources["alicloud_instance"].Schema["managed_host_id"]
		if !ok {
			t.Fatal("alicloud_instance schema does not contain managed_host_id")
		}
		if s.Type != schema.TypeString {
			t.Errorf("managed_host_id type = %v, want TypeString", s.Type)
		}
		if !s.Optional {
			t.Error("managed_host_id should be Optional")
		}
		if !s.ForceNew {
			t.Error("managed_host_id should be ForceNew (ECS does not support changing the managed host after creation)")
		}
		if s.Computed {
			t.Error("managed_host_id should not be Computed")
		}
		if len(s.ConflictsWith) != 1 || s.ConflictsWith[0] != "dedicated_host_id" {
			t.Errorf("managed_host_id ConflictsWith = %v, want [dedicated_host_id]", s.ConflictsWith)
		}
	})

	t.Run("CreateWithManagedHostId", func(t *testing.T) {
		mu.Lock()
		requests = nil
		instanceOnManagedHost = false
		mu.Unlock()

		// additional_attributes carries the ManagedHostId query attribute, so
		// Read refreshes managed_host_id from AdditionalInfo.
		d := createInstance(t, unitTestMockManagedHostID, []interface{}{unitTestManagedHostIdAdditionalAttribute})
		if d.Id() != unitTestMockInstanceID {
			t.Fatalf("instance id = %s, want %s", d.Id(), unitTestMockInstanceID)
		}

		mu.Lock()
		runInstancesCount := 0
		describeWithTrigger := 0
		describeWithoutDefaults := 0
		for _, req := range requests {
			switch req.action {
			case "RunInstances":
				runInstancesCount++
				if req.managedHostID != unitTestMockManagedHostID {
					t.Errorf("RunInstances ManagedHostId = %q, want %q", req.managedHostID, unitTestMockManagedHostID)
				}
			case "DescribeInstances":
				hasTrigger := false
				hasDefault := false
				for _, attr := range req.additionalAttrs {
					if attr == unitTestManagedHostIdAdditionalAttribute {
						hasTrigger = true
					}
					if attr == "META_OPTIONS" {
						hasDefault = true
					}
				}
				if hasTrigger {
					describeWithTrigger++
				}
				// Configured values merge into the defaults instead of
				// replacing them, so every query still carries them.
				if !hasDefault {
					describeWithoutDefaults++
				}
			}
		}
		mu.Unlock()
		if runInstancesCount < 1 {
			t.Error("RunInstances was not called")
		}
		if describeWithTrigger < 1 {
			t.Error("no DescribeInstances query requested the ManagedHostId attribute")
		}
		if describeWithoutDefaults > 0 {
			t.Errorf("%d DescribeInstances queries dropped the provider default attributes", describeWithoutDefaults)
		}
		if v := d.Get("managed_host_id").(string); v != unitTestMockManagedHostID {
			t.Errorf("state managed_host_id = %q, want %q", v, unitTestMockManagedHostID)
		}

		// Read must refresh the attribute from the API response instead of
		// merely retaining the configured value.
		if err := d.Set("managed_host_id", "mh-stale"); err != nil {
			t.Fatalf("set managed_host_id failed: %v", err)
		}
		if err := resourceAliCloudInstanceRead(d, rawClient); err != nil {
			t.Fatalf("read instance failed: %v", err)
		}
		if v := d.Get("managed_host_id").(string); v != unitTestMockManagedHostID {
			t.Errorf("read managed_host_id = %q, want %q refreshed from AdditionalInfo", v, unitTestMockManagedHostID)
		}
	})

	t.Run("CreateWithManagedHostIdWithoutAdditionalAttributes", func(t *testing.T) {
		mu.Lock()
		requests = nil
		instanceOnManagedHost = false
		mu.Unlock()

		// The ManagedHostId query attribute is a pure passthrough: without it
		// in additional_attributes the provider must not request it.
		d := createInstance(t, unitTestMockManagedHostID, nil)
		if d.Id() != unitTestMockInstanceID {
			t.Fatalf("instance id = %s, want %s", d.Id(), unitTestMockInstanceID)
		}

		mu.Lock()
		describeWithTrigger := 0
		for _, req := range requests {
			if req.action != "DescribeInstances" {
				continue
			}
			for _, attr := range req.additionalAttrs {
				if attr == unitTestManagedHostIdAdditionalAttribute {
					describeWithTrigger++
					break
				}
			}
		}
		mu.Unlock()
		if describeWithTrigger > 0 {
			t.Errorf("%d DescribeInstances queries requested the ManagedHostId attribute although it was not configured", describeWithTrigger)
		}
		if v := d.Get("managed_host_id").(string); v != unitTestMockManagedHostID {
			t.Errorf("state managed_host_id = %q, want %q retained from config", v, unitTestMockManagedHostID)
		}

		// Read leaves the state value untouched: the response has no
		// AdditionalInfo because the attribute was not requested.
		if err := d.Set("managed_host_id", "mh-stale"); err != nil {
			t.Fatalf("set managed_host_id failed: %v", err)
		}
		if err := resourceAliCloudInstanceRead(d, rawClient); err != nil {
			t.Fatalf("read instance failed: %v", err)
		}
		if v := d.Get("managed_host_id").(string); v != "mh-stale" {
			t.Errorf("read managed_host_id = %q, want %q left untouched", v, "mh-stale")
		}
	})

	t.Run("CreateWithoutManagedHostId", func(t *testing.T) {
		mu.Lock()
		requests = nil
		instanceOnManagedHost = false
		mu.Unlock()

		d := createInstance(t, "", nil)
		if d.Id() != unitTestMockInstanceID {
			t.Fatalf("instance id = %s, want %s", d.Id(), unitTestMockInstanceID)
		}

		mu.Lock()
		runInstancesCount := 0
		describeWithTrigger := 0
		for _, req := range requests {
			switch req.action {
			case "RunInstances":
				runInstancesCount++
				if req.managedHostID != "" {
					t.Errorf("RunInstances should not send ManagedHostId, got %q", req.managedHostID)
				}
			case "DescribeInstances":
				for _, attr := range req.additionalAttrs {
					if attr == unitTestManagedHostIdAdditionalAttribute {
						describeWithTrigger++
						break
					}
				}
			}
		}
		mu.Unlock()
		if runInstancesCount < 1 {
			t.Error("RunInstances was not called")
		}
		if describeWithTrigger > 0 {
			t.Errorf("%d DescribeInstances queries requested the ManagedHostId attribute although it was not configured", describeWithTrigger)
		}
		if v := d.Get("managed_host_id").(string); v != "" {
			t.Errorf("state managed_host_id = %q, want empty", v)
		}
	})
}

func instanceTestRawValue(t *testing.T, instanceResource *schema.Resource, config map[string]interface{}, unknownAttributes ...string) cty.Value {
	t.Helper()
	attributeTypes := instanceResource.CoreConfigSchema().ImpliedType().AttributeTypes()
	attributes := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		attributes[name] = cty.NullVal(attributeType)
	}
	for name, value := range config {
		attributeType, ok := attributeTypes[name]
		if !ok {
			t.Fatalf("test config attribute %q is not in the instance schema", name)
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
			t.Fatalf("unknown test attribute %q is not in the instance schema", name)
		}
		attributes[name] = cty.UnknownVal(attributeType)
	}
	return cty.ObjectVal(attributes)
}

func TestUnitAliCloudInstanceGeneratedImportConfig(t *testing.T) {
	testCases := []struct {
		name               string
		config             map[string]interface{}
		unknownAttributes  []string
		wantValidationErr  string
		wantCustomizeError string
	}{
		{
			name: "postpaid zero values and empty addresses",
			config: map[string]interface{}{
				"instance_charge_type":               "PostPaid",
				"auto_renew_period":                  0,
				"http_put_response_hop_limit":        0,
				"secondary_private_ips":              []interface{}{},
				"secondary_private_ip_address_count": 0,
				"ipv6_addresses":                     []interface{}{},
				"ipv6_address_count":                 0,
			},
		},
		{
			name: "read back addresses and counts",
			config: map[string]interface{}{
				"instance_charge_type":               "PrePaid",
				"renewal_status":                     "AutoRenewal",
				"auto_renew_period":                  1,
				"http_put_response_hop_limit":        1,
				"secondary_private_ips":              []interface{}{"192.0.2.10"},
				"secondary_private_ip_address_count": 1,
				"ipv6_addresses":                     []interface{}{"2001:db8::10"},
				"ipv6_address_count":                 1,
			},
		},
		{
			name:   "unconfigured computed values remain accepted",
			config: map[string]interface{}{},
		},
		{
			name: "unknown address pair and renewal status remain accepted",
			config: map[string]interface{}{
				"instance_charge_type": "PrePaid",
				"auto_renew_period":    0,
			},
			unknownAttributes: []string{"renewal_status", "ipv6_addresses", "ipv6_address_count"},
		},
		{
			name: "address lists without counts remain accepted",
			config: map[string]interface{}{
				"secondary_private_ips": []interface{}{"192.0.2.10"},
				"ipv6_addresses":        []interface{}{"2001:db8::10"},
			},
		},
		{
			name: "counts without address lists remain accepted",
			config: map[string]interface{}{
				"secondary_private_ip_address_count": 1,
				"ipv6_address_count":                 1,
			},
		},
		{
			name: "postpaid auto renewal zero remains accepted",
			config: map[string]interface{}{
				"instance_charge_type": "PostPaid",
				"renewal_status":       "AutoRenewal",
				"auto_renew_period":    0,
			},
		},
		{
			name: "prepaid normal renewal zero remains accepted",
			config: map[string]interface{}{
				"instance_charge_type": "PrePaid",
				"renewal_status":       "Normal",
				"auto_renew_period":    0,
			},
		},
		{
			name: "prepaid auto renewal zero is rejected before update",
			config: map[string]interface{}{
				"instance_charge_type": "PrePaid",
				"renewal_status":       "AutoRenewal",
				"auto_renew_period":    0,
			},
			wantCustomizeError: "auto_renew_period must be greater than 0",
		},
		{
			name: "private ip count smaller than explicit list is rejected",
			config: map[string]interface{}{
				"secondary_private_ips":              []interface{}{"192.0.2.10"},
				"secondary_private_ip_address_count": 0,
			},
			wantCustomizeError: "secondary_private_ip_address_count must equal",
		},
		{
			name: "private ip count larger than explicit list is rejected",
			config: map[string]interface{}{
				"secondary_private_ips":              []interface{}{"192.0.2.10"},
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
			name: "invalid renewal period remains rejected",
			config: map[string]interface{}{
				"auto_renew_period": 4,
			},
			wantValidationErr: "auto_renew_period",
		},
		{
			name: "hop limit negative is rejected",
			config: map[string]interface{}{
				"http_put_response_hop_limit": -1,
			},
			wantValidationErr: "http_put_response_hop_limit",
		},
		{
			name: "hop limit one remains accepted",
			config: map[string]interface{}{
				"http_put_response_hop_limit": 1,
			},
		},
		{
			name: "hop limit maximum remains accepted",
			config: map[string]interface{}{
				"http_put_response_hop_limit": 64,
			},
		},
		{
			name: "hop limit above maximum is rejected",
			config: map[string]interface{}{
				"http_put_response_hop_limit": 65,
			},
			wantValidationErr: "http_put_response_hop_limit",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			config := map[string]interface{}{
				"image_id":      "image-unit-test",
				"instance_type": "ecs.n4.small",
			}
			for key, value := range testCase.config {
				config[key] = value
			}

			instanceResource := resourceAliCloudInstance()
			resourceConfig := sdktf.NewResourceConfigRaw(config)
			diags := instanceResource.Validate(resourceConfig)
			if testCase.wantValidationErr != "" {
				if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), testCase.wantValidationErr) {
					t.Fatalf("validation error = %v, want error containing %q", diags, testCase.wantValidationErr)
				}
				return
			}
			if diags.HasError() {
				t.Fatalf("unexpected validation error: %v", diags)
			}

			rawConfig := instanceTestRawValue(t, instanceResource, config, testCase.unknownAttributes...)
			diffConfig := sdktf.NewResourceConfigShimmed(rawConfig, instanceResource.CoreConfigSchema())
			_, err := instanceResource.Diff(context.Background(), &sdktf.InstanceState{RawConfig: rawConfig}, diffConfig, nil)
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

func TestUnitAliCloudInstancePrePaidStateRejectsZeroAutoRenewal(t *testing.T) {
	instanceResource := resourceAliCloudInstance()
	config := map[string]interface{}{
		"image_id":          "image-unit-test",
		"instance_type":     "ecs.n4.small",
		"auto_renew_period": 0,
	}
	rawConfig := instanceTestRawValue(t, instanceResource, config)
	state := &sdktf.InstanceState{
		ID: "i-unit-test",
		Attributes: map[string]string{
			"instance_charge_type": "PrePaid",
			"renewal_status":       "AutoRenewal",
		},
		RawConfig: rawConfig,
		RawState: instanceTestRawValue(t, instanceResource, map[string]interface{}{
			"instance_charge_type": "PrePaid",
			"renewal_status":       "AutoRenewal",
		}),
	}
	diffConfig := sdktf.NewResourceConfigShimmed(rawConfig, instanceResource.CoreConfigSchema())
	_, err := instanceResource.Diff(context.Background(), state, diffConfig, nil)
	if err == nil || !strings.Contains(err.Error(), "auto_renew_period must be greater than 0") {
		t.Fatalf("customize diff error = %v, want active PrePaid AutoRenewal rejection", err)
	}
}

func TestUnitAliCloudInstanceMissingRawStateIgnoresLegacyAutoRenewal(t *testing.T) {
	instanceResource := resourceAliCloudInstance()
	rawConfig := instanceTestRawValue(t, instanceResource, map[string]interface{}{
		"image_id":          "image-unit-test",
		"instance_type":     "ecs.n4.small",
		"auto_renew_period": 0,
	})
	state := &sdktf.InstanceState{
		ID: "i-unit-test",
		Attributes: map[string]string{
			"instance_charge_type": "PrePaid",
			"renewal_status":       "AutoRenewal",
		},
		RawConfig: rawConfig,
	}
	legacyConfig := sdktf.NewResourceConfigRaw(map[string]interface{}{
		"image_id":             "image-unit-test",
		"instance_type":        "ecs.n4.small",
		"instance_charge_type": "PrePaid",
		"renewal_status":       "AutoRenewal",
		"auto_renew_period":    0,
	})
	_, err := instanceResource.Diff(context.Background(), state, legacyConfig, nil)
	if err != nil {
		t.Fatalf("legacy merged values must not replace absent raw state: %v", err)
	}
}

func instanceTestClient(t *testing.T, serverURL string) *connectivity.AliyunClient {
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

func TestUnitAliCloudInstanceGeneratedImportCreateRequest(t *testing.T) {
	var mu sync.Mutex
	var captured map[string][]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form failed: %v", err)
		}
		if r.FormValue("Action") == "RunInstances" {
			mu.Lock()
			captured = r.Form
			mu.Unlock()
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"Code":"UnitTestStop","Message":"stop after request","RequestId":"mockrid"}`)
	}))
	defer server.Close()

	client := instanceTestClient(t, server.URL)

	d := schema.TestResourceDataRaw(t, resourceAliCloudInstance().Schema, map[string]interface{}{
		"image_id":           "image-unit-test",
		"instance_type":      "ecs.n4.small",
		"vswitch_id":         "vsw-unit-test",
		"ipv6_addresses":     []interface{}{"2001:db8::10"},
		"ipv6_address_count": 1,
	})
	d.MarkNewResource()
	if err := resourceAliCloudInstanceCreate(d, client); err == nil {
		t.Fatal("expected mock request stop")
	}
	mu.Lock()
	capturedRequest := captured
	mu.Unlock()
	if capturedRequest == nil {
		t.Fatal("RunInstances request was not captured")
	}
	var addresses []string
	for key, values := range capturedRequest {
		if key == "Ipv6Address" || strings.HasPrefix(key, "Ipv6Address.") {
			addresses = append(addresses, values...)
		}
	}
	if !reflect.DeepEqual(addresses, []string{"2001:db8::10"}) {
		t.Errorf("RunInstances IPv6 addresses = %v, want only 2001:db8::10", addresses)
	}
	if value, ok := capturedRequest["Ipv6AddressCount"]; ok {
		t.Errorf("RunInstances duplicated a matching list with Ipv6AddressCount = %v", value)
	}
}

func TestUnitAliCloudInstanceMatchingPairUpdateRequests(t *testing.T) {
	var mu sync.Mutex
	var captured map[string][]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form failed: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.FormValue("Action") {
		case "DescribeInstances":
			fmt.Fprint(w, `{"RequestId":"mockrid","TotalCount":1,"Instances":{"Instance":[{"InstanceId":"i-unit-test","Status":"Running","NetworkInterfaces":{"NetworkInterface":[{"Type":"Primary","NetworkInterfaceId":"eni-unit-test"}]}}]}}`)
		case "AssignPrivateIpAddresses":
			mu.Lock()
			captured = r.Form
			mu.Unlock()
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"Code":"UnitTestStop","Message":"stop after request","RequestId":"mockrid"}`)
		default:
			fmt.Fprint(w, `{"RequestId":"mockrid"}`)
		}
	}))
	defer server.Close()
	client := instanceTestClient(t, server.URL)

	instanceResource := resourceAliCloudInstance()
	state := &sdktf.InstanceState{
		ID: "i-unit-test",
		Attributes: map[string]string{
			"image_id":                           "image-unit-test",
			"instance_type":                      "ecs.n4.small",
			"instance_charge_type":               "PostPaid",
			"renewal_status":                     "Normal",
			"auto_renew_period":                  "1",
			"secondary_private_ips.#":            "0",
			"secondary_private_ip_address_count": "0",
		},
	}
	config := map[string]interface{}{
		"image_id":                           "image-unit-test",
		"instance_type":                      "ecs.n4.small",
		"instance_charge_type":               "PostPaid",
		"renewal_status":                     "Normal",
		"auto_renew_period":                  1,
		"secondary_private_ips":              []interface{}{"192.0.2.10"},
		"secondary_private_ip_address_count": 1,
	}
	rawConfig := instanceTestRawValue(t, instanceResource, config)
	state.RawConfig = rawConfig
	diffConfig := sdktf.NewResourceConfigShimmed(rawConfig, instanceResource.CoreConfigSchema())
	diff, err := instanceResource.Diff(context.Background(), state, diffConfig, client)
	if err != nil {
		t.Fatalf("build matching pair diff: %v", err)
	}
	data, err := schema.InternalMap(instanceResource.Schema).Data(state, diff)
	if err != nil {
		t.Fatalf("build update data: %v", err)
	}
	if err := instanceResource.Update(data, client); err == nil || !strings.Contains(err.Error(), "UnitTestStop") {
		t.Fatalf("update error = %v, want controlled stop after AssignPrivateIpAddresses", err)
	}

	mu.Lock()
	capturedRequest := captured
	mu.Unlock()
	if capturedRequest == nil {
		t.Fatal("AssignPrivateIpAddresses request was not captured")
	}
	var addresses []string
	for key, values := range capturedRequest {
		if key == "PrivateIpAddress" || strings.HasPrefix(key, "PrivateIpAddress.") {
			addresses = append(addresses, values...)
		}
	}
	if !reflect.DeepEqual(addresses, []string{"192.0.2.10"}) {
		t.Errorf("AssignPrivateIpAddresses addresses = %v, want only 192.0.2.10", addresses)
	}
	if value, ok := capturedRequest["SecondaryPrivateIpAddressCount"]; ok {
		t.Errorf("private IP update duplicated a matching list with SecondaryPrivateIpAddressCount = %v", value)
	}
}
