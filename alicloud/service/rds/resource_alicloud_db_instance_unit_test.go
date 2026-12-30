package rds

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	cty "github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitAliCloudDBInstanceFlattenIpArrays(t *testing.T) {
	input := []interface{}{
		map[string]interface{}{
			"DBInstanceIPArrayName":      "default",
			"DBInstanceIPArrayAttribute": "",
			"SecurityIPList":             "10.0.0.1",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "office",
			"DBInstanceIPArrayAttribute": "",
			"SecurityIPList":             "10.10.10.0/24,10.10.11.0/24",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "partner",
			"DBInstanceIPArrayAttribute": "",
			"SecurityIPList":             "",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "DMS",
			"DBInstanceIPArrayAttribute": "hidden",
			"SecurityIPList":             "100.64.0.0/10",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "template_group",
			"DBInstanceIPArrayAttribute": "template",
			"SecurityIPList":             "10.20.0.0/24",
		},
	}

	got := flattenDBInstanceIpArrays(input, "default")
	assert.Equal(t, 2, len(got))
	assert.Equal(t, "office", got[0]["name"])
	assert.Equal(t, []string{"10.10.10.0/24", "10.10.11.0/24"}, got[0]["security_ips"])
	assert.Equal(t, "partner", got[1]["name"])
	assert.Equal(t, []string{}, got[1]["security_ips"])
	assert.Equal(t, 2, len(got[0]))

	assert.Equal(t, 0, len(flattenDBInstanceIpArrays(nil, "default")))
}

func TestUnitAliCloudDBInstanceFilterIpArraysByManaged(t *testing.T) {
	input := []map[string]interface{}{
		{"name": "office", "security_ips": []string{"10.0.0.0/24"}},
		{"name": "external", "security_ips": []string{"10.1.0.0/24"}},
	}

	// No group is recorded as managed, so nothing is adopted from the API.
	tracked, record := filterDBInstanceIpArraysByManaged(input, nil)
	assert.Equal(t, 0, len(tracked))
	assert.Empty(t, record)

	// "gone" is owned but absent from the API: the record drops it and keeps
	// the refreshed address of the group that still exists.
	tracked, record = filterDBInstanceIpArraysByManaged(input, map[string]string{"office": "stale", "gone": ""})
	assert.Equal(t, 1, len(tracked))
	assert.Equal(t, "office", tracked[0]["name"])
	assert.Equal(t, map[string]string{"office": "10.0.0.0/24"}, record)
}

func testDBInstanceIpArraySet(groups ...map[string]interface{}) *schema.Set {
	return schema.NewSet(func(v interface{}) int {
		group, _ := v.(map[string]interface{})
		name, _ := group["name"].(string)
		return schema.HashString(name)
	}, toInterfaceSlice(groups))
}

func toInterfaceSlice(groups []map[string]interface{}) []interface{} {
	result := make([]interface{}, 0, len(groups))
	for _, group := range groups {
		result = append(result, group)
	}
	return result
}

func TestUnitAliCloudDBInstanceOwnershipRefusesUnmanagedExistingGroup(t *testing.T) {
	groups := testDBInstanceIpArraySet(
		map[string]interface{}{"name": "office"},
		map[string]interface{}{"name": "external"},
	)
	api := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "DBInstanceIPArrayAttribute": "", "SecurityIPList": "10.0.0.1"},
		map[string]interface{}{"DBInstanceIPArrayName": "external", "DBInstanceIPArrayAttribute": "", "SecurityIPList": "10.0.0.6"},
	}

	// office is owned and may be updated; external exists but was never
	// confirmed as managed, so the configuration must not take it over.
	err := checkDBInstanceIpArraysOwnership(groups, map[string]string{"office": "10.0.0.1"}, api, "default")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), `"external"`)
	assert.Contains(t, err.Error(), "not managed by this resource")

	// A group that does not exist yet may be created.
	err = checkDBInstanceIpArraysOwnership(
		testDBInstanceIpArraySet(map[string]interface{}{"name": "newgrp"}),
		nil,
		api,
		"default",
	)
	assert.NoError(t, err)
}

func TestUnitAliCloudDBInstanceOwnershipRefusesNonemptyAttributeGroups(t *testing.T) {
	api := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "tmpl", "DBInstanceIPArrayAttribute": "template", "SecurityIPList": "10.20.0.0/24"},
		map[string]interface{}{"DBInstanceIPArrayName": "DMS", "DBInstanceIPArrayAttribute": "hidden", "SecurityIPList": "100.64.0.0/10"},
	}

	err := checkDBInstanceIpArraysOwnership(
		testDBInstanceIpArraySet(map[string]interface{}{"name": "tmpl"}),
		map[string]string{"tmpl": "10.20.0.0/24"},
		api,
		"default",
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nonempty attribute")

	err = checkDBInstanceIpArraysOwnership(
		testDBInstanceIpArraySet(map[string]interface{}{"name": "DMS"}),
		map[string]string{"DMS": "100.64.0.0/10"},
		api,
		"default",
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nonempty attribute")
}

func TestUnitAliCloudDBInstanceManagedRecord(t *testing.T) {
	assert.Equal(t, map[string]string{"office": "10.0.0.0/24"}, dbInstanceIpArraysManaged(map[string]interface{}{
		dbInstanceIpArraysManagedStateKey("office"): "10.0.0.0/24",
		"":                                       "ignored",
		dbInstanceIpArraysManagedStateKey("bad"): 42,
	}))
	assert.Empty(t, dbInstanceIpArraysManaged(nil))
	assert.Empty(t, dbInstanceIpArraysManaged("not-a-map"))
}

func TestUnitAliCloudDBInstanceManagedRecordReadsRawKeysAndResolvesCollisions(t *testing.T) {
	assert.Equal(t, map[string]string{
		"office":  "10.0.0.2/32",
		"partner": "10.0.0.3/32",
	}, dbInstanceIpArraysManaged(map[string]string{
		"office":  "10.0.0.1/32",
		"partner": "10.0.0.3/32",
		dbInstanceIpArraysManagedStateKey("office"): "10.0.0.2/32",
		"v1:not-base64!": "ignored",
		"":               "ignored",
	}))
}

// A failed apply copies the planned block set into state, so removal must be
// computed from the ownership record alone. This is the state that the protocol
// regression below produces.
func TestUnitAliCloudDBInstanceRemovalUsesOwnershipRecord(t *testing.T) {
	newGroups := map[string]map[string]interface{}{
		"office": {"name": "office"},
	}
	assert.Empty(t, removedDBInstanceIpArrayNames(map[string]string{"office": "10.10.10.0/24"}, newGroups))

	removed := removedDBInstanceIpArrayNames(map[string]string{"office": "", "partner": ""}, newGroups)
	assert.Equal(t, []string{"partner"}, removed)
}

func TestUnitAliCloudDBInstanceProtectedIpArrayNames(t *testing.T) {
	assert.True(t, isProtectedDBInstanceIpArrayName("default", "default"))
	assert.True(t, isProtectedDBInstanceIpArrayName("Default", "mygroup"))
	assert.True(t, isProtectedDBInstanceIpArrayName("mygroup", "mygroup"))
	assert.False(t, isProtectedDBInstanceIpArrayName("office", "mygroup"))
}

// Group names that differ only in case name the same group everywhere: the
// ownership record, the API result lookup and the shared read path must all
// match them, so a case difference cannot leak, drop or double-count a group.
func TestUnitAliCloudDBInstanceIpArrayNamesMatchCaseVariants(t *testing.T) {
	assert.True(t, isProtectedDBInstanceIpArrayName("CUSTOM", "custom"))
	assert.False(t, isProtectedDBInstanceIpArrayName("office", "custom"))

	ips, ok := managedDBInstanceIpArray(map[string]string{"Office": "10.0.0.0/24"}, "OFFICE")
	assert.True(t, ok)
	assert.Equal(t, "10.0.0.0/24", ips)
	_, ok = managedDBInstanceIpArray(map[string]string{"Office": "10.0.0.0/24"}, "partner")
	assert.False(t, ok)

	group, ok := findDBInstanceIpArray([]interface{}{ipArrayCloudGroup("Default", "10.0.0.1")}, "default")
	assert.True(t, ok)
	assert.Equal(t, "10.0.0.1", group["SecurityIPList"])
	_, ok = findDBInstanceIpArray([]interface{}{ipArrayCloudGroup("Default", "10.0.0.1")}, "defaults")
	assert.False(t, ok)

	// The shared read path resolves the named group regardless of the case the
	// API returns, so a case difference must not read back as an empty list and
	// drop the group's addresses from state.
	object := []interface{}{ipArrayCloudGroup("Default", "10.0.0.1"), ipArrayCloudGroup("office", "10.0.0.2")}
	assert.ElementsMatch(t, []string{"10.0.0.1"}, FlattenSecurityIps(object, "default"))
	assert.ElementsMatch(t, []string{"10.0.0.2"}, FlattenSecurityIps(object, "OFFICE"))
}

// validateDBSecurityIpsEntry rejects whitelist entries the ModifySecurityIps
// comma-separated list contract cannot represent: an empty entry would merge
// with its neighbours and spaces around the separators are rejected.
func TestUnitAliCloudDBInstanceSecurityIpsEntryValidation(t *testing.T) {
	legacy := resourceAliCloudDBInstance().Schema["security_ips"].Elem.(*schema.Schema)
	assert.Nil(t, legacy.ValidateFunc, "legacy security_ips must retain its base validation behavior")
	for _, entry := range []string{"10.0.0.1", "10.0.0.0/24", "127.0.0.1"} {
		_, errs := validateDBSecurityIpsEntry(entry, "security_ips")
		assert.Empty(t, errs, "a well-formed entry must pass: %q", entry)
	}

	_, errs := validateDBSecurityIpsEntry("", "security_ips")
	if assert.Len(t, errs, 1) {
		assert.Contains(t, errs[0].Error(), "must not be an empty string")
	}

	for _, entry := range []string{" 10.0.0.1", "10.0.0.1 ", "10.0.0.1\t"} {
		_, errs := validateDBSecurityIpsEntry(entry, "security_ips")
		if assert.Len(t, errs, 1, "entry %q must be rejected", entry) {
			assert.Contains(t, errs[0].Error(), "must not contain leading or trailing whitespace")
		}
	}

	_, errs = validateDBSecurityIpsEntry(42, "security_ips")
	if assert.Len(t, errs, 1) {
		assert.Contains(t, errs[0].Error(), "expected type of security_ips to be string")
	}
}

func TestUnitAliCloudDBInstanceDirectGroupSecurityIpsRejectPackedLists(t *testing.T) {
	directGroup := resourceAliCloudDBInstance().Schema["db_instance_ip_arrays"].Elem.(*schema.Resource)
	validate := directGroup.Schema["security_ips"].Elem.(*schema.Schema).ValidateFunc

	_, errs := validate("10.0.0.1,10.0.0.2", "db_instance_ip_arrays.0.security_ips")
	if assert.Len(t, errs, 1) {
		assert.Contains(t, errs[0].Error(), "one IP address or CIDR block per element")
	}
	for _, entry := range []string{"10.0.0.1", "10.0.0.2"} {
		_, errs = validate(entry, "db_instance_ip_arrays.0.security_ips")
		assert.Empty(t, errs)
	}

	_, errs = validateDBSecurityIpsEntry("10.0.0.1,10.0.0.2", "security_ips")
	assert.Empty(t, errs, "legacy security_ips compatibility must remain unchanged")
}

func TestUnitAliCloudDBInstanceFindIpArray(t *testing.T) {
	input := []interface{}{
		map[string]interface{}{
			"DBInstanceIPArrayName":      "office",
			"DBInstanceIPArrayAttribute": "",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "DMS",
			"DBInstanceIPArrayAttribute": "hidden",
		},
	}

	group, ok := findDBInstanceIpArray(input, "DMS")
	assert.True(t, ok)
	assert.Equal(t, "hidden", group["DBInstanceIPArrayAttribute"])

	_, ok = findDBInstanceIpArray(input, "partner")
	assert.False(t, ok)
}

func TestUnitAliCloudDBInstanceIpArrayGroupLimit(t *testing.T) {
	resource := resourceAliCloudDBInstance()
	block, ok := resource.Schema["db_instance_ip_arrays"]
	assert.True(t, ok)
	assert.Equal(t, DBInstanceIPArrayGroupLimit-1, block.MaxItems)
	assert.Equal(t, 199, block.MaxItems)
}

func TestUnitAliCloudDBInstanceDeleteRetriesEngineMigration(t *testing.T) {
	var deleteCalls int32
	var deleted int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			if atomic.LoadInt32(&deleted) == 1 {
				writeRdsHTTP400Error(t, w, "InvalidDBInstanceName.NotFound", "the instance no longer exists")
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
				map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running", "PayType": "Postpaid"},
			}}}); err != nil {
				t.Error(err)
			}
		case "DeleteDBInstance":
			if atomic.AddInt32(&deleteCalls, 1) == 1 {
				writeRdsError(t, w, 400, "EngineMigration.ActionDisabled")
				return
			}
			atomic.StoreInt32(&deleted, 1)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{"force_delete": false})
	d.SetId("rm-test")
	err := resourceAliCloudDBInstanceDelete(d, client)
	assert.NoError(t, err)
	assert.Equal(t, int32(2), atomic.LoadInt32(&deleteCalls), "the transient migration conflict must be retried before the instance disappears")
}

func TestUnitAliCloudDBInstanceDeleteInvalidStatusAndTerminalErrors(t *testing.T) {
	for _, tc := range []struct {
		name      string
		code      string
		wantCalls int32
		wantErr   bool
	}{
		{name: "retry invalid status format", code: "InvalideStatus.Format", wantCalls: 2},
		{name: "not found is not retried", code: "InvalidDBInstanceName.NotFound", wantCalls: 1},
		{name: "deletion protection is not retried", code: "OperationDenied.DeletionProtection", wantCalls: 1, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var deleteCalls int32
			var deleted int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					if atomic.LoadInt32(&deleted) == 1 {
						writeRdsHTTP400Error(t, w, "InvalidDBInstanceName.NotFound", "the instance no longer exists")
						return
					}
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
						map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running", "PayType": "Postpaid"},
					}}}); err != nil {
						t.Error(err)
					}
				case "DeleteDBInstance":
					if atomic.AddInt32(&deleteCalls, 1) == 1 {
						if tc.code == "InvalidDBInstanceName.NotFound" {
							atomic.StoreInt32(&deleted, 1)
							writeRdsError(t, w, http.StatusNotFound, tc.code)
						} else {
							writeRdsError(t, w, 400, tc.code)
						}
						return
					}
					atomic.StoreInt32(&deleted, 1)
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{"force_delete": false})
			d.SetId("rm-test")
			err := resourceAliCloudDBInstanceDelete(d, client)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tc.wantCalls, atomic.LoadInt32(&deleteCalls))
		})
	}
}

type fakeSecurityIpsReader struct {
	called bool
	got    time.Duration
}

func (f *fakeSecurityIpsReader) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	f.called = true
	f.got = timeout
	return []interface{}{map[string]interface{}{"DBInstanceIPArrayName": "default", "SecurityIPList": "10.0.0.1"}}, nil
}

func (f *fakeSecurityIpsReader) DescribeInstanceLinkedWhitelistTemplateWithTimeout(instanceId string, timeout time.Duration) (map[string]interface{}, error) {
	return map[string]interface{}{"Templates": []interface{}{}}, nil
}

func TestUnitAliCloudDBInstanceEntryReadUsesRemainingBudget(t *testing.T) {
	reader := &fakeSecurityIpsReader{}
	_, err := loadDBInstanceIpArraysWithinBudget(reader, "rm-test", 2*time.Second)
	assert.NoError(t, err)
	assert.True(t, reader.called)
	assert.Equal(t, 2*time.Second, reader.got)
}

func TestUnitAliCloudDBInstanceEntryReadBudgetExhausted(t *testing.T) {
	reader := &fakeSecurityIpsReader{}
	_, err := loadDBInstanceIpArraysWithinBudget(reader, "rm-test", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.False(t, reader.called, "an exhausted budget must abort before any read or write")
}

func TestUnitAliCloudDBInstanceNonemptyAttributesAreProtected(t *testing.T) {
	ipArrays := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "DBInstanceIPArrayAttribute": "", "SecurityIPList": "10.0.0.1"},
		map[string]interface{}{"DBInstanceIPArrayName": "hidden", "DBInstanceIPArrayAttribute": "hidden", "SecurityIPList": "100.64.0.0/10"},
		map[string]interface{}{"DBInstanceIPArrayName": "partner", "DBInstanceIPArrayAttribute": "future-owner", "SecurityIPList": "10.0.0.9"},
	}

	flattened := flattenDBInstanceIpArrays(ipArrays, "default")
	assert.Len(t, flattened, 1)
	assert.Equal(t, "office", flattened[0]["name"])

	err := validateManagedDBInstanceIpArrayAttributes(ipArrays, map[string]string{"partner": "10.0.0.8"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "future-owner")
	assert.Contains(t, err.Error(), "refusing")

	err = checkDBInstanceIpArraysOwnership(testDBInstanceIpArraySet(map[string]interface{}{"name": "hidden"}), nil, ipArrays, "default")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nonempty attribute")
}

func TestUnitAliCloudDBInstanceOwnershipKeysRoundTripSpecialCharacters(t *testing.T) {
	managed := map[string]string{
		"office.prod": "10.0.0.1",
		"office":      "10.0.0.2",
		"%":           "10.0.0.3",
		"#":           "10.0.0.4",
		"100%ready":   "10.0.0.5",
		"%25":         "10.0.0.6",
		"%23":         "10.0.0.7",
		"办公室":         "10.0.0.8",
	}
	encoded := encodeDBInstanceIpArraysManaged(managed)
	assert.Len(t, encoded, len(managed))
	for name := range managed {
		assert.NotContains(t, encoded, name)
		assert.Equal(t, managed[name], encoded[dbInstanceIpArraysManagedStateKey(name)])
	}
	encoded["office"] = "stale raw duplicate"
	encoded["v1:not-base64!"] = "must not be interpreted as an ownership key"
	assert.Equal(t, managed, dbInstanceIpArraysManaged(encoded))
}

type fakeSecurityIpsListReader struct {
	responses [][]interface{}
	errs      []error
	calls     int
}

func (f *fakeSecurityIpsListReader) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	index := f.calls
	f.calls++
	if index < len(f.errs) && f.errs[index] != nil {
		return nil, f.errs[index]
	}
	if index < len(f.responses) {
		return f.responses[index], nil
	}
	if len(f.responses) == 0 {
		return nil, nil
	}
	return f.responses[len(f.responses)-1], nil
}

func fastConfirmPolling(t *testing.T) {
	t.Helper()
	old := dbSecurityIpsConfirmPollInterval
	dbSecurityIpsConfirmPollInterval = time.Millisecond
	t.Cleanup(func() { dbSecurityIpsConfirmPollInterval = old })
}

func TestUnitAliCloudDBInstanceConfirmWriteRequiresReadBack(t *testing.T) {
	fastConfirmPolling(t)
	missing := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "SecurityIPList": "10.10.10.0/24"},
	}
	written := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "SecurityIPList": "10.10.12.0/24,10.10.10.0/24"},
	}
	reader := &fakeSecurityIpsListReader{responses: [][]interface{}{missing, written}}
	ips, err := confirmDBInstanceIpArrayWritten(reader, "rm-test", "office", "10.10.10.0/24,10.10.12.0/24", time.Now().Add(time.Minute))
	assert.NoError(t, err)
	assert.Equal(t, "10.10.10.0/24,10.10.12.0/24", ips)
	assert.Equal(t, 2, reader.calls, "a stale read must not advance ownership")
}

func TestUnitAliCloudDBInstanceConfirmWriteTimesOutWithoutReadBack(t *testing.T) {
	fastConfirmPolling(t)
	other := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "SecurityIPList": "10.10.99.0/24"},
	}
	reader := &fakeSecurityIpsListReader{responses: [][]interface{}{other}}
	_, err := confirmDBInstanceIpArrayWritten(reader, "rm-test", "office", "10.10.10.0/24", time.Now().Add(20*time.Millisecond))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "could not be read back")
}

func TestUnitAliCloudDBInstanceConfirmWritePropagatesReadError(t *testing.T) {
	fastConfirmPolling(t)
	readErr := fmt.Errorf("network unreachable")
	reader := &fakeSecurityIpsListReader{errs: []error{readErr}}
	_, err := confirmDBInstanceIpArrayWritten(reader, "rm-test", "office", "10.10.10.0/24", time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "network unreachable")
}

func cloneCtyObject(base map[string]cty.Value) map[string]cty.Value {
	result := make(map[string]cty.Value, len(base))
	for key, value := range base {
		result[key] = value
	}
	return result
}

func dbInstanceIpArraySetValue(setType cty.Type, groups map[string][]string) cty.Value {
	elementType := setType.ElementType()
	attributeTypes := elementType.AttributeTypes()
	values := make([]cty.Value, 0, len(groups))
	for name, ips := range groups {
		ipValues := make([]cty.Value, 0, len(ips))
		for _, ip := range ips {
			ipValues = append(ipValues, cty.StringVal(ip))
		}
		attributes := make(map[string]cty.Value, len(attributeTypes))
		for attribute, attributeType := range attributeTypes {
			attributes[attribute] = cty.NullVal(attributeType)
		}
		attributes["name"] = cty.StringVal(name)
		attributes["security_ips"] = cty.SetVal(ipValues)
		values = append(values, cty.ObjectVal(attributes))
	}
	if len(values) == 0 {
		return cty.SetValEmpty(elementType)
	}
	return cty.SetVal(values)
}

func mustMsgpackValue(t *testing.T, value cty.Value, valueType cty.Type) []byte {
	t.Helper()
	raw, err := msgpack.Marshal(value, valueType)
	if err != nil {
		t.Fatalf("marshal cty value: %s", err)
	}
	return raw
}

func diagnosticsHaveError(diagnostics []*tfprotov5.Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			return true
		}
	}
	return false
}

// TestUnitAliCloudDBInstanceApplyRefusalKeepsOwnershipRecord runs the real
// provider resource through the SDK gRPC ApplyResourceChange path. It proves
// two things at the protocol boundary:
//   - a failed apply still returns the wholly-known planned block set in state
//     (SDK normalizeNullValues picks the planned value for TypeSet);
//   - the computed ownership map keeps only the previously confirmed groups,
//     so recovery never deletes the phantom unmanaged group.
func TestUnitAliCloudDBInstanceApplyRefusalKeepsOwnershipRecord(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		if action != "DescribeDBInstanceIPArrayList" {
			t.Errorf("unexpected RDS action: %s", action)
			writeRdsHTTP400Error(t, w, "UnexpectedAction", "the ownership refusal must happen before any write")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
				ipArrayCloudGroup("office", "10.10.10.0/24"),
				ipArrayCloudGroup("external", "10.0.0.6"),
			}},
		}); err != nil {
			t.Error(err)
		}
	})

	res := resourceAliCloudDBInstance()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	base := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		base[name] = cty.NullVal(attributeType)
	}
	base["id"] = cty.StringVal("rm-test")
	base["engine"] = cty.StringVal("MySQL")
	base["engine_version"] = cty.StringVal("8.0")
	base["instance_type"] = cty.StringVal("rds.mysql.s2.large")
	base["instance_storage"] = cty.NumberIntVal(20)

	prior := cloneCtyObject(base)
	prior["db_instance_ip_arrays"] = dbInstanceIpArraySetValue(attributeTypes["db_instance_ip_arrays"], map[string][]string{
		"office": {"10.10.10.0/24"},
	})
	prior["db_instance_ip_arrays_managed"] = cty.MapVal(map[string]cty.Value{
		dbInstanceIpArraysManagedStateKey("office"): cty.StringVal("10.10.10.0/24"),
	})

	planned := cloneCtyObject(base)
	planned["db_instance_ip_arrays"] = dbInstanceIpArraySetValue(attributeTypes["db_instance_ip_arrays"], map[string][]string{
		"office":   {"10.10.10.0/24"},
		"external": {"10.0.0.6"},
	})
	planned["db_instance_ip_arrays_managed"] = cty.UnknownVal(attributeTypes["db_instance_ip_arrays_managed"])

	config := cloneCtyObject(base)
	config["db_instance_ip_arrays"] = planned["db_instance_ip_arrays"]

	priorValue := cty.ObjectVal(prior)
	plannedValue := cty.ObjectVal(planned)
	configValue := cty.ObjectVal(config)

	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_db_instance",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, priorValue, valueType)},
		PlannedState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, plannedValue, valueType)},
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configValue, valueType)},
	})
	require.NoError(t, err)
	require.True(t, diagnosticsHaveError(response.Diagnostics), "the refusal must surface an error diagnostic")
	require.NotNil(t, response.NewState)
	assert.Equal(t, []string{"DescribeDBInstanceIPArrayList"}, actions, "the real Update must refuse the unmanaged group before any write")

	newValue, err := msgpack.Unmarshal(response.NewState.MsgPack, valueType)
	require.NoError(t, err)

	arrays := newValue.GetAttr("db_instance_ip_arrays")
	assert.Equal(t, 2, arrays.LengthInt(), "the planned block set is expected to reach state")
	plannedNames := make(map[string]bool, arrays.LengthInt())
	for _, item := range arrays.AsValueSlice() {
		plannedNames[item.GetAttr("name").AsString()] = true
	}
	assert.True(t, plannedNames["external"])

	managed := newValue.GetAttr("db_instance_ip_arrays_managed")
	require.False(t, managed.IsNull())
	require.Equal(t, 1, managed.LengthInt(), "only confirmed groups may be recorded as managed")
	assert.Equal(t, "10.10.10.0/24", managed.Index(cty.StringVal(dbInstanceIpArraysManagedStateKey("office"))).AsString())

	// Recovery after restoring the previous configuration: the ownership record
	// produces no removal for the phantom external group.
	restored := map[string]map[string]interface{}{"office": {"name": "office"}}
	assert.Empty(t, removedDBInstanceIpArrayNames(map[string]string{"office": "10.10.10.0/24"}, restored))
}

func TestUnitAliCloudDBInstanceIncompleteDescribeDoesNotRevokeOwnership(t *testing.T) {
	defaultGroup := []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}
	complete := []interface{}{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("office", "10.10.10.0/24")}
	managed := map[string]string{"office": "10.10.10.0/24"}
	assert.True(t, dbInstanceIpArraysResponseIncomplete(defaultGroup, managed))
	assert.False(t, dbInstanceIpArraysResponseIncomplete(complete, managed))
	assert.True(t, dbInstanceIpArraysResponseIncomplete(nil, managed))
	assert.True(t, dbInstanceIpArraysResponseIncomplete(nil, nil), "an empty response is never trusted")
}

func TestUnitAliCloudDBInstanceReadRequiresConsistentExternalDeletion(t *testing.T) {
	defaultGroup := []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}
	complete := []interface{}{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("office", "10.10.10.0/24")}
	managed := map[string]string{"office": "10.10.10.0/24"}

	t.Run("consistent absence is external deletion", func(t *testing.T) {
		reader := &fakeIpArrayWriteService{describes: [][]interface{}{defaultGroup, defaultGroup}}
		actual, err := readDBInstanceIpArraysForState(reader, "rm-test", managed, time.Minute)
		assert.NoError(t, err)
		assert.Equal(t, defaultGroup, actual)
		assert.Len(t, reader.describeBudgets, 2)
	})

	t.Run("complete second read is authoritative", func(t *testing.T) {
		reader := &fakeIpArrayWriteService{describes: [][]interface{}{defaultGroup, complete}}
		actual, err := readDBInstanceIpArraysForState(reader, "rm-test", managed, time.Minute)
		assert.NoError(t, err)
		assert.Equal(t, complete, actual)
		assert.Len(t, reader.describeBudgets, 2)
	})

	t.Run("changing responses preserve state", func(t *testing.T) {
		changedDefault := []interface{}{ipArrayCloudGroup("default", "10.0.0.2")}
		reader := &fakeIpArrayWriteService{describes: [][]interface{}{defaultGroup, changedDefault}}
		actual, err := readDBInstanceIpArraysForState(reader, "rm-test", managed, time.Minute)
		assert.Error(t, err)
		assert.Nil(t, actual)
		assert.Contains(t, err.Error(), "preserving the previous state")
		assert.Len(t, reader.describeBudgets, 2)
	})
}

func TestUnitAliCloudDBInstanceOwnershipRefusesLegacyGroupNameAtApply(t *testing.T) {
	// The legacy group name can be unknown at plan time, so the apply-time
	// check must refuse it using the value that is known at apply.
	api := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "legacygrp", "SecurityIPList": "10.0.0.9"},
	}
	err := checkDBInstanceIpArraysOwnership(
		testDBInstanceIpArraySet(map[string]interface{}{"name": "legacygrp"}),
		map[string]string{"legacygrp": "10.0.0.9"},
		api,
		"legacygrp",
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "reserved")
}

type fakeIpArrayWriteCompensator struct {
	modifyCalls              [][2]string
	deleteCalls              [][2]string
	modifyErr                error
	deleteErr                error
	deleteUnconfirmed        bool
	deleteAbsentDespiteError bool
	describes                [][]interface{}
	describeErrs             []error
	describeCalls            int
}

func (f *fakeIpArrayWriteCompensator) ModifyDBSecurityIpsGroup(instanceId, groupName, ips string, timeout time.Duration) error {
	f.modifyCalls = append(f.modifyCalls, [2]string{groupName, ips})
	return f.modifyErr
}

func (f *fakeIpArrayWriteCompensator) DeleteDBSecurityIpsGroup(instanceId, groupName, currentIps string, timeout time.Duration) (bool, error) {
	f.deleteCalls = append(f.deleteCalls, [2]string{groupName, currentIps})
	if f.deleteErr != nil {
		return f.deleteAbsentDespiteError, f.deleteErr
	}
	return !f.deleteUnconfirmed, nil
}

func (f *fakeIpArrayWriteCompensator) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	index := f.describeCalls
	f.describeCalls++
	if index < len(f.describeErrs) && f.describeErrs[index] != nil {
		return nil, f.describeErrs[index]
	}
	if index < len(f.describes) {
		return f.describes[index], nil
	}
	if len(f.describes) > 0 {
		return f.describes[len(f.describes)-1], nil
	}
	if len(f.modifyCalls) > 0 {
		last := f.modifyCalls[len(f.modifyCalls)-1]
		return []interface{}{ipArrayCloudGroup(last[0], last[1])}, nil
	}
	return []interface{}{
		ipArrayCloudGroup("default", "10.0.0.1"),
		ipArrayCloudGroup("office", "10.0.0.2"),
		ipArrayCloudGroup("newgrp", "10.0.0.2"),
	}, nil
}

func testIpArrayCompensationResource(t *testing.T) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{
		"engine":           "MySQL",
		"engine_version":   "8.0",
		"instance_type":    "rds.mysql.s2.large",
		"instance_storage": 20,
	})
	d.SetId("rm-test")
	return d
}

func TestUnitAliCloudDBInstanceCompensateRestoresPreviousContent(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{}
	cause := fmt.Errorf("whitelist group %q was written but could not be read back", "office")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "10.0.0.1", true, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "could not be read back")
	assert.Equal(t, [][2]string{{"office", "10.0.0.1"}}, compensator.modifyCalls)
	assert.Empty(t, compensator.deleteCalls)
}

func TestUnitAliCloudDBInstanceCompensateKeepsExistingGroupWithoutRecordedIps(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{}
	cause := fmt.Errorf("read back failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "", true, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Equal(t, cause, err, "the original error must be returned")
	assert.Empty(t, compensator.modifyCalls, "an existing group without recorded addresses must not be rewritten")
	assert.Empty(t, compensator.deleteCalls, "a pre-existing group must never be deleted by compensation")
}

func TestUnitAliCloudDBInstanceCompensateRemovesNewGroup(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{}
	cause := fmt.Errorf("whitelist group %q was written but could not be read back", "newgrp")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "newgrp", "", false, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Error(t, err)
	assert.Empty(t, compensator.modifyCalls)
	assert.Equal(t, [][2]string{{"newgrp", "10.0.0.2"}}, compensator.deleteCalls)
}

func TestUnitAliCloudDBInstanceCompensateDoesNotWriteProtectedGroups(t *testing.T) {
	for _, tc := range []struct {
		name          string
		group         string
		existedBefore bool
	}{
		{name: "restore existing", group: "office", existedBefore: true},
		{name: "remove new", group: "newgrp", existedBefore: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testIpArrayCompensationResource(t)
			protected := ipArrayCloudGroup(tc.group, "10.0.0.2")
			protected["DBInstanceIPArrayAttribute"] = "hidden"
			compensator := &fakeIpArrayWriteCompensator{describes: [][]interface{}{{protected}}}
			cause := fmt.Errorf("original write failed")

			err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, tc.group, "10.0.0.1", tc.existedBefore, "10.0.0.2", time.Now().Add(time.Minute), cause)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "original write failed")
			assert.Contains(t, err.Error(), "nonempty attribute")
			assert.Empty(t, compensator.modifyCalls)
			assert.Empty(t, compensator.deleteCalls)
		})
	}
}

func TestUnitAliCloudDBInstanceCompensateRefusesMissingExistingGroup(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{
		describes: [][]interface{}{{ipArrayCloudGroup("default", "10.0.0.1")}},
	}
	cause := fmt.Errorf("original write failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "10.0.0.1", true, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "original write failed")
	assert.Contains(t, err.Error(), "does not contain group")
	assert.Empty(t, compensator.modifyCalls)
	assert.Empty(t, compensator.deleteCalls)
}

func TestUnitAliCloudDBInstanceRollbackRefusesMissingGroupInNonemptyResponse(t *testing.T) {
	for _, tc := range []struct {
		name          string
		managedBefore map[string]string
		beforeIps     map[string]string
		confirmed     map[string]string
		deleted       map[string]string
		wantCheck     string
	}{
		{
			name:          "remove newly created group",
			managedBefore: map[string]string{},
			beforeIps:     map[string]string{},
			confirmed:     map[string]string{"newgrp": "10.0.0.2"},
			deleted:       map[string]string{},
			wantCheck:     "pre-removal check",
		},
		{
			name:          "restore changed existing group",
			managedBefore: map[string]string{"office": "10.0.0.1"},
			beforeIps:     map[string]string{"office": "10.0.0.1"},
			confirmed:     map[string]string{"office": "10.0.0.2"},
			deleted:       map[string]string{},
			wantCheck:     "pre-restoration check",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testIpArrayCompensationResource(t)
			svc := &fakeIpArrayWriteService{
				describes: [][]interface{}{{ipArrayCloudGroup("default", "10.0.0.1")}},
			}
			cause := fmt.Errorf("original apply failure")
			err := rollbackNewDBInstanceIpArrays(d, svc, tc.managedBefore, tc.beforeIps, tc.confirmed, tc.deleted, time.Now().Add(time.Minute), cause)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "original apply failure")
			assert.Contains(t, err.Error(), tc.wantCheck)
			assert.Contains(t, err.Error(), "does not contain group")
			assert.Empty(t, svc.modifyCalls)
			assert.Empty(t, svc.deleteCalls)
		})
	}
}

func TestUnitAliCloudDBInstanceRollbackRecreatesConfirmedDeletedGroup(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayCompensationResource(t)
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("office", "10.0.0.1")},
		},
	}
	cause := fmt.Errorf("original apply failure")
	err := rollbackNewDBInstanceIpArrays(
		d,
		svc,
		map[string]string{"office": "10.0.0.1"},
		map[string]string{"office": "10.0.0.1"},
		map[string]string{},
		map[string]string{"office": "10.0.0.1"},
		time.Now().Add(time.Minute),
		cause,
	)
	assert.Equal(t, cause, err)
	assert.Equal(t, []ipArrayWriteCall{{name: "office", ips: "10.0.0.1"}}, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

func TestUnitAliCloudDBInstanceCompensateKeepsOriginalErrorWhenRollbackFails(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{
		modifyErr:    fmt.Errorf("rollback denied"),
		describeErrs: []error{nil, fmt.Errorf("read-back denied")},
	}
	cause := fmt.Errorf("whitelist group %q was written but could not be read back", "office")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "10.0.0.1", true, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "could not be read back")
	assert.Contains(t, err.Error(), "rollback denied")
	assert.Contains(t, err.Error(), "read-back denied")
}

func TestUnitAliCloudDBInstanceCompensateRestorationConfirmedDespiteWriteError(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{modifyErr: fmt.Errorf("response lost after restore")}
	cause := fmt.Errorf("original write failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "10.0.0.1", true, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Equal(t, cause, err, "confirmed restoration returns only the original cause")
}

func TestUnitAliCloudDBInstanceCompensateRestorationContentNotConfirmed(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{
		describes: [][]interface{}{{ipArrayCloudGroup("office", "10.0.0.2")}},
	}
	cause := fmt.Errorf("original write failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "10.0.0.1", true, "10.0.0.2", time.Now().Add(20*time.Millisecond), cause)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "original write failed")
	assert.Contains(t, err.Error(), "read-back error")
	assert.Contains(t, err.Error(), "outside Terraform")
}

func TestUnitAliCloudDBInstanceCompensateNewGroupAbsenceNotConfirmed(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{
		deleteErr:         fmt.Errorf("delete response lost"),
		deleteUnconfirmed: true,
	}
	cause := fmt.Errorf("original write failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "newgrp", "", false, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "original write failed")
	assert.Contains(t, err.Error(), "delete response lost")
	assert.Contains(t, err.Error(), "did not confirm absence")
}

func TestUnitAliCloudDBInstanceCompensateNewGroupAbsenceConfirmedDespiteWriteError(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{
		deleteErr:                fmt.Errorf("delete response lost"),
		deleteAbsentDespiteError: true,
	}
	cause := fmt.Errorf("original write failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "newgrp", "", false, "10.0.0.2", time.Now().Add(time.Minute), cause)
	assert.Equal(t, cause, err, "confirmed absence returns only the original cause")
}

func TestUnitAliCloudDBInstanceCompensateBudgetExhausted(t *testing.T) {
	d := testIpArrayCompensationResource(t)
	compensator := &fakeIpArrayWriteCompensator{}
	cause := fmt.Errorf("read back failed")
	err := compensateDBInstanceIpArrayWrite(d.Id(), compensator, "office", "10.0.0.1", true, "10.0.0.2", time.Now().Add(-time.Second), cause)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read back failed")
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.Empty(t, compensator.modifyCalls)
	assert.Empty(t, compensator.deleteCalls)
}

type ipArrayWriteCall struct {
	name string
	ips  string
}

// fakeIpArrayWriteService records every cloud call the whitelist update makes
// and returns scripted responses, so the write/wait-failure/reconciliation
// flow can be exercised without cloud access.
type fakeIpArrayWriteService struct {
	describes          [][]interface{}
	describeErrs       []error
	describeBudgets    []time.Duration
	templateDelay      time.Duration
	linkedTemplates    []interface{}
	linkedErr          error
	linkedCalls        int
	operationDeadlines []time.Time
	modifyCalls        []ipArrayWriteCall
	modifyBudgets      []time.Duration
	modifyErrs         []error
	deleteCalls        []ipArrayWriteCall
	deleteBudgets      []time.Duration
	deleteErrs         []error
	deleteAbsence      []bool
}

func (f *fakeIpArrayWriteService) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	f.describeBudgets = append(f.describeBudgets, timeout)
	f.operationDeadlines = append(f.operationDeadlines, time.Now().Add(timeout))
	index := len(f.describeBudgets) - 1
	if index < len(f.describeErrs) && f.describeErrs[index] != nil {
		return nil, f.describeErrs[index]
	}
	if index < len(f.describes) {
		return f.describes[index], nil
	}
	if len(f.describes) == 0 {
		return nil, nil
	}
	return f.describes[len(f.describes)-1], nil
}

func (f *fakeIpArrayWriteService) DescribeDBSecurityIpsWithContext(ctx context.Context, instanceId string, timeout time.Duration) ([]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return f.DescribeDBSecurityIpsWithTimeout(instanceId, timeout)
}

func (f *fakeIpArrayWriteService) DescribeInstanceLinkedWhitelistTemplateWithTimeout(instanceId string, timeout time.Duration) (map[string]interface{}, error) {
	f.linkedCalls++
	f.operationDeadlines = append(f.operationDeadlines, time.Now().Add(timeout))
	time.Sleep(f.templateDelay)
	if f.linkedErr != nil {
		return nil, f.linkedErr
	}
	templates := f.linkedTemplates
	if templates == nil {
		templates = []interface{}{}
	}
	return map[string]interface{}{"Templates": templates}, nil
}

func (f *fakeIpArrayWriteService) ModifyDBSecurityIpsGroup(instanceId, groupName, ips string, timeout time.Duration) error {
	f.modifyCalls = append(f.modifyCalls, ipArrayWriteCall{name: groupName, ips: ips})
	f.modifyBudgets = append(f.modifyBudgets, timeout)
	f.operationDeadlines = append(f.operationDeadlines, time.Now().Add(timeout))
	index := len(f.modifyCalls) - 1
	if index < len(f.modifyErrs) {
		return f.modifyErrs[index]
	}
	return nil
}

func (f *fakeIpArrayWriteService) DeleteDBSecurityIpsGroup(instanceId, groupName, currentIps string, timeout time.Duration) (bool, error) {
	f.deleteCalls = append(f.deleteCalls, ipArrayWriteCall{name: groupName, ips: currentIps})
	f.deleteBudgets = append(f.deleteBudgets, timeout)
	index := len(f.deleteCalls) - 1
	var err error
	if index < len(f.deleteErrs) {
		err = f.deleteErrs[index]
	}
	absent := err == nil
	if index < len(f.deleteAbsence) {
		absent = f.deleteAbsence[index]
	}
	return absent, err
}

func ipArrayConfigGroup(name string, ips ...string) map[string]interface{} {
	values := make([]interface{}, 0, len(ips))
	for _, ip := range ips {
		values = append(values, ip)
	}
	return map[string]interface{}{"name": name, "security_ips": values}
}

func testIpArrayUpdateResource(t *testing.T, groups []interface{}, managed map[string]string) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{
		"engine":                "MySQL",
		"engine_version":        "8.0",
		"instance_type":         "rds.mysql.s2.large",
		"instance_storage":      20,
		"db_instance_ip_arrays": groups,
	})
	d.SetId("rm-test")
	if managed != nil {
		if err := setDBInstanceIpArraysManaged(d, managed); err != nil {
			t.Fatalf("seed ownership record: %s", err)
		}
	}
	return d
}

// A failed apply records the prior state, so a new group is removed and a
// previously managed group whose changed addresses were confirmed is restored.
// The original error is still returned.
func TestUnitAliCloudDBInstanceFailedApplyRollsBackNewGroup(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.11.0/24"),
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24"), ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24"), ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		modifyErrs: []error{nil, fmt.Errorf("timeout while waiting for state to become 'Running'"), nil},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Running")

	managed := dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed"))
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, managed, "a failed apply must keep the prior ownership record")
	assert.Equal(t, []ipArrayWriteCall{{name: "office2", ips: "10.10.20.0/24"}}, svc.deleteCalls, "rollback must pass the confirmed addresses so the Delete fallback can run")
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office", ips: "10.10.11.0/24"},
		{name: "office2", ips: "10.10.20.0/24"},
		{name: "office", ips: "10.10.10.0/24"},
	}, svc.modifyCalls, "the confirmed change to the existing managed group must also be restored")
}

func TestUnitAliCloudDBInstanceFailedApplyRestoresRemovedGroupFromCloudBefore(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	assert.NoError(t, d.Set("db_instance_ip_arrays_managed", map[string]string{"office": "10.10.10.0/24"}), "seed the raw ownership representation written by the previous provider")

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'"), nil},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Running")
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office", ips: "10.10.11.0/24"},
		{name: "office2", ips: "10.10.20.0/24"},
	}, svc.deleteCalls)
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office2", ips: "10.10.20.0/24"},
		{name: "office", ips: "10.10.11.0/24"},
	}, svc.modifyCalls, "a deleted managed group must be recreated with its actual pre-apply cloud addresses instead of stale ownership")
}

func TestUnitAliCloudDBInstanceDeleteErrorConfirmedAbsentRestoresOldGroup(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		deleteErrs:    []error{fmt.Errorf("delete response lost")},
		deleteAbsence: []bool{true},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "delete response lost")
	assert.Equal(t, []ipArrayWriteCall{{name: "office", ips: "10.10.10.0/24"}}, svc.modifyCalls, "a confirmed deleted managed group must be recreated and read back")
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
}

func TestUnitAliCloudDBInstanceDeleteErrorUnconfirmedRestoresCloudBefore(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.10.12.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
		},
		deleteErrs:    []error{fmt.Errorf("read-back failed")},
		deleteAbsence: []bool{false},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read-back failed")
	assert.Equal(t, []ipArrayWriteCall{{name: "office", ips: "10.10.11.0/24"}}, svc.modifyCalls, "an authoritative read after the delete error must restore the actual pre-apply cloud addresses, not stale ownership or changed content")
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
}

func TestUnitAliCloudDBInstanceDeleteErrorMissingGroupIsNotRecreated(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
		},
		deleteErrs:    []error{fmt.Errorf("delete response lost")},
		deleteAbsence: []bool{false},
	}
	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "does not contain previously managed group")
	assert.Contains(t, err.Error(), "removal outcome is unknown")
	assert.Empty(t, svc.modifyCalls, "an incomplete response must not trigger recreation")
}

func TestUnitAliCloudDBInstanceDeleteErrorProtectedGroupIsNotRestored(t *testing.T) {
	d := testIpArrayUpdateResource(t, nil, map[string]string{"office": "10.10.10.0/24"})
	protected := ipArrayCloudGroup("office", "10.10.12.0/24")
	protected["DBInstanceIPArrayAttribute"] = "hidden"
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{protected},
		},
		deleteErrs:    []error{fmt.Errorf("delete response lost")},
		deleteAbsence: []bool{false},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nonempty attribute")
	assert.Empty(t, svc.modifyCalls, "a group that acquired a protected attribute must not be restored even when ownership is stale")
	assert.Empty(t, svc.deleteCalls[1:], "a protected group must not be deleted again during rollback")
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
}

func TestUnitAliCloudDBInstanceGeneralRollbackDoesNotWriteProtectedGroups(t *testing.T) {
	for _, tc := range []struct {
		name          string
		managedBefore map[string]string
		confirmed     map[string]string
		group         string
	}{
		{
			name:          "existing group restoration",
			managedBefore: map[string]string{"office": "10.10.10.0/24"},
			confirmed:     map[string]string{"office": "10.10.20.0/24"},
			group:         "office",
		},
		{
			name:      "created group cleanup",
			confirmed: map[string]string{"partner": "10.10.20.0/24"},
			group:     "partner",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testIpArrayUpdateResource(t, nil, nil)
			protected := ipArrayCloudGroup(tc.group, "10.10.20.0/24")
			protected["DBInstanceIPArrayAttribute"] = "template"
			svc := &fakeIpArrayWriteService{describes: [][]interface{}{{protected}}}
			cause := fmt.Errorf("original apply failure")

			err := rollbackNewDBInstanceIpArrays(d, svc, tc.managedBefore, map[string]string{}, tc.confirmed, map[string]string{}, time.Now().Add(time.Minute), cause)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "original apply failure")
			assert.Contains(t, err.Error(), "nonempty attribute")
			assert.Empty(t, svc.modifyCalls)
			assert.Empty(t, svc.deleteCalls)
		})
	}
}

// When the read-back cannot tell whether the write was applied, nothing may be
// claimed or deleted on the strength of the planned value; the error must say
// that the group needs an outside check.
func TestUnitAliCloudDBInstanceUnresolvedWriteIsNotClaimed(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, nil)

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
		},
		describeErrs: []error{nil, nil, fmt.Errorf("network unreachable")},
		modifyErrs:   []error{fmt.Errorf("connection reset by peer")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "connection reset by peer")
	assert.Contains(t, err.Error(), "must be checked outside Terraform")

	managed := dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed"))
	assert.Empty(t, managed, "an unresolved write must not be claimed")
	assert.Empty(t, svc.deleteCalls, "an unresolved write must not be removed")
}

// A rejected write (permission error) leaves the group absent; the original
// error is returned unchanged and nothing is claimed.
func TestUnitAliCloudDBInstanceRejectedWriteKeepsOriginalError(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, nil)

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
		},
		modifyErrs: []error{fmt.Errorf("Forbidden.RAM: you are not authorized to perform this operation")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Forbidden.RAM")
	assert.NotContains(t, err.Error(), "unknown")
	assert.NotContains(t, err.Error(), "outside Terraform")
	assert.Empty(t, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Empty(t, svc.deleteCalls)
}

// If a write for a new group leaves unexpected content, the group this update
// created is removed instead of becoming an unowned orphan.
func TestUnitAliCloudDBInstanceUnexpectedNewGroupIsRemoved(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("newgrp", "10.10.20.0/24"),
	}, nil)

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("newgrp", "10.99.99.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Empty(t, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Equal(t, []ipArrayWriteCall{{name: "newgrp", ips: "10.99.99.0/24"}}, svc.deleteCalls)
}

// If a managed group is left with unexpected content, its previous content is
// restored and the ownership record is kept unchanged.
func TestUnitAliCloudDBInstanceUnexpectedExistingGroupRestoresCloudBefore(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.99.99.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office", ips: "10.10.20.0/24"},
		{name: "office", ips: "10.10.11.0/24"},
	}, svc.modifyCalls, "rollback must restore the actual pre-apply cloud content instead of the stale ownership value")
}

func TestUnitAliCloudDBInstanceDeleteErrorUnconfirmedMissingDuringRestoreIsNotRecreated(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.12.0/24")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
		},
		deleteErrs:    []error{fmt.Errorf("delete response lost")},
		deleteAbsence: []bool{false},
	}
	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "pre-restoration check")
	assert.Contains(t, err.Error(), "does not contain group")
	assert.Empty(t, svc.modifyCalls, "an unconfirmed deletion must not authorize recreation after a later incomplete response")
	assert.Len(t, svc.deleteCalls, 1)
}

func TestUnitAliCloudDBInstancePrecheckSecondReadRejectsUnmanagedGroup(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("office", "10.0.0.2")},
		},
	}
	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not managed by this resource")
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

func TestUnitAliCloudDBInstanceWriteErrorSecondReadConfirmsDesiredGroup(t *testing.T) {
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("newgrp", "10.10.20.0/24")},
		},
	}
	cause := fmt.Errorf("write response lost")
	confirmed, written, err := resolveDBInstanceIpArrayWrite(svc, "rm-test", "newgrp", "10.10.20.0/24", "", false, time.Now().Add(time.Minute), cause)
	assert.Equal(t, cause, err)
	assert.True(t, written)
	assert.Equal(t, "10.10.20.0/24", confirmed)
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

// The apply-time ownership precheck reads with the caller's remaining budget,
// never with a fresh five-minute window.
func TestUnitAliCloudDBInstancePrecheckUsesRemainingBudget(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	reader := &fakeSecurityIpsReader{}
	deadline := time.Now().Add(90 * time.Second)

	err := precheckDBInstanceIpArraysOwnershipWithReader(reader, d, deadline)
	assert.NoError(t, err)
	assert.True(t, reader.called)
	assert.LessOrEqual(t, reader.got, 90*time.Second)
	assert.Greater(t, reader.got, 80*time.Second)
}

func TestUnitAliCloudDBInstancePrecheckBudgetExhaustedIssuesNoRead(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	reader := &fakeSecurityIpsReader{}

	err := precheckDBInstanceIpArraysOwnershipWithReader(reader, d, time.Now().Add(-time.Second))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.False(t, reader.called, "an exhausted budget must abort before any read")
}

// The precheck and the whitelist writes must share one deadline: the write can
// only receive what is left of the caller's budget, never a rebuilt full update
// timeout.
func TestUnitAliCloudDBInstanceWritesShareTheCallerDeadline(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		templateDelay: 20 * time.Millisecond,
	}

	initial := 2 * time.Second
	deadline := time.Now().Add(initial)
	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, deadline)
	assert.NoError(t, err)
	err = modifyDBInstanceIpArraysWithService(d, svc, deadline)
	assert.NoError(t, err)

	assert.GreaterOrEqual(t, len(svc.describeBudgets), 2)
	assert.GreaterOrEqual(t, len(svc.modifyBudgets), 1)
	assert.GreaterOrEqual(t, len(svc.operationDeadlines), 4)
	for _, observed := range svc.operationDeadlines {
		assert.WithinDuration(t, deadline, observed, time.Millisecond, "every phase must retain the caller's absolute deadline")
	}
}

func TestUnitAliCloudDBInstanceLinkedTemplatePrecheckRejectsBeforeWrites(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{
		describes:       [][]interface{}{{ipArrayCloudGroup("default", "10.0.0.1")}},
		linkedTemplates: []interface{}{map[string]interface{}{"TemplateId": 1}},
	}

	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "external whitelist template")
	assert.Equal(t, 1, svc.linkedCalls)
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

func TestUnitAliCloudDBInstanceFinalRemovalRunsLinkedTemplatePrecheck(t *testing.T) {
	d := testIpArrayUpdateResource(t, nil, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes:       [][]interface{}{{ipArrayCloudGroup("office", "10.10.10.0/24")}},
		linkedTemplates: []interface{}{map[string]interface{}{"TemplateId": 1}},
	}

	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "external whitelist template")
	assert.Equal(t, 1, svc.linkedCalls)
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

// A cancelled plan issues no ownership read.
func TestUnitAliCloudDBInstancePlanOwnershipReadHonorsCancellation(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		writeRdsError(t, w, 500, "ServiceUnavailable")
	})
	reader := &RdsService{client}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := describeDBSecurityIpsWithinContext(ctx, reader, "rm-test", time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cancelled")
	assert.Equal(t, int32(0), atomic.LoadInt32(&calls), "a cancelled plan must not read the cloud")
}

// An empty group list is an incomplete response, not proof that a rejected
// write changed nothing, so the outcome stays unknown for a new group too.
func TestUnitAliCloudDBInstanceEmptyGroupListLeavesOutcomeUnknown(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("newgrp", "10.10.20.0/24"),
	}, nil)

	svc := &fakeIpArrayWriteService{
		describes:  [][]interface{}{{ipArrayCloudGroup("default", "10.0.0.1")}, {ipArrayCloudGroup("default", "10.0.0.1")}, {}},
		modifyErrs: []error{fmt.Errorf("Forbidden.RAM: you are not authorized to perform this operation")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Forbidden.RAM")
	assert.Contains(t, err.Error(), "must be checked outside Terraform")
	assert.Empty(t, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Empty(t, svc.deleteCalls, "an unknown outcome must not delete anything")
}

// A failed write that left the previous content untouched claims nothing and
// rewrites nothing.
func TestUnitAliCloudDBInstanceFailedWriteWithUnchangedContentDoesNotCompensate(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Equal(t, []ipArrayWriteCall{{name: "office", ips: "10.10.20.0/24"}}, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
}

type blockingSecurityIpsReader struct {
	started   chan struct{}
	release   chan struct{}
	cancelled chan struct{}
}

func (b *blockingSecurityIpsReader) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	close(b.started)
	<-b.release
	return []interface{}{}, nil
}

// DescribeDBSecurityIpsWithContext stops as soon as the plan is cancelled, so
// the read no longer keeps running after the caller returned.
func (b *blockingSecurityIpsReader) DescribeDBSecurityIpsWithContext(ctx context.Context, instanceId string, timeout time.Duration) ([]interface{}, error) {
	close(b.started)
	select {
	case <-ctx.Done():
		if b.cancelled != nil {
			close(b.cancelled)
		}
		return nil, ctx.Err()
	case <-b.release:
		return []interface{}{}, nil
	}
}

// A plan cancelled while the ownership read is in flight returns the
// cancellation instead of waiting for the read, and the read itself observes the
// cancellation instead of retrying in the background.
func TestUnitAliCloudDBInstancePlanOwnershipReadStopsWhenCancelledInFlight(t *testing.T) {
	reader := &blockingSecurityIpsReader{started: make(chan struct{}), release: make(chan struct{}), cancelled: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		_, err := describeDBSecurityIpsWithinContext(ctx, reader, "rm-test", time.Minute)
		done <- err
	}()
	<-reader.started
	cancel()

	err := <-done
	defer close(reader.release)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cancelled while reading")

	select {
	case <-reader.cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the underlying read must observe the plan cancellation instead of continuing")
	}
}

// An empty entry read cannot be trusted: declaring a group must abort before
// any write or delete instead of assuming the instance has no groups.
func TestUnitAliCloudDBInstanceEmptyEntryReadBlocksWrites(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{describes: [][]interface{}{{}}}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "incomplete")
	assert.Empty(t, svc.modifyCalls, "an empty response must not drive a write")
	assert.Empty(t, svc.deleteCalls, "an empty response must not drive a delete")
}

// The apply precheck also refuses to judge ownership from an empty read, so a
// truncated response cannot allow an unmanaged group to be taken over.
func TestUnitAliCloudDBInstancePrecheckEmptyReadRefusesUpdate(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{describes: [][]interface{}{{}}}

	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "incomplete")
	assert.Empty(t, svc.modifyCalls)
}

func TestUnitAliCloudDBInstanceNewResourceOwnershipPrecheckPrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		if action != "DescribeDBInstanceIPArrayList" {
			t.Errorf("the new-resource refusal must precede every other update: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
				map[string]interface{}{"DBInstanceIPArrayName": "DMS", "DBInstanceIPArrayAttribute": "hidden", "SecurityIPList": "100.64.0.0/10"},
			}},
		}); err != nil {
			t.Error(err)
		}
	})
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("DMS", "100.64.0.0/10"),
	}, nil)
	d.MarkNewResource()
	if err := d.Set("deletion_protection", true); err != nil {
		t.Fatal(err)
	}

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nonempty attribute")
	assert.Equal(t, []string{"DescribeDBInstanceIPArrayList"}, actions, "a new instance must run the ownership check before any other field write")
}
func TestUnitAliCloudDBInstanceTemplateCoexistencePrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		w.WriteHeader(http.StatusBadRequest)
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{
		"engine":                "MySQL",
		"engine_version":        "8.0",
		"instance_type":         "rds.mysql.s2.large",
		"instance_storage":      20,
		"instance_charge_type":  "Postpaid",
		"deletion_protection":   true,
		"template_id_list":      []interface{}{1},
		"db_instance_ip_arrays": []interface{}{ipArrayConfigGroup("office", "10.20.0.0/24")},
	})
	d.SetId("rm-test")

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "mutually exclusive")
	assert.Empty(t, actions, "the invalid combination must be rejected before reads, writes and template attachment")
}
func TestUnitAliCloudDBInstanceUnsupportedEngineApplyIssuesNoWhitelistWrites(t *testing.T) {
	for _, engine := range []string{"MariaDB", "PPAS"} {
		for _, removal := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/removal_%t", engine, removal), func(t *testing.T) {
				var actions []string
				client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					actions = append(actions, r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				})
				groups := []interface{}{ipArrayConfigGroup("office", "10.10.10.0/24")}
				var managed map[string]string
				if removal {
					groups = nil
					managed = map[string]string{"office": "10.10.10.0/24"}
				}
				d := testIpArrayUpdateResource(t, groups, managed)
				if err := d.Set("engine", engine); err != nil {
					t.Fatal(err)
				}

				err := resourceAliCloudDBInstanceUpdate(d, client)
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "supports only MySQL, PostgreSQL and SQL Server")
				assert.Empty(t, actions, "an unsupported engine must be rejected before every API call, including final removal")
			})
		}
	}
}

func fastRdsReadRetryPolicy(t *testing.T) {
	t.Helper()
	initial, step, maximum := rdsReadInitialBackoff, rdsReadBackoffStep, rdsReadMaxBackoff
	rdsReadInitialBackoff = time.Millisecond
	rdsReadBackoffStep = 2 * time.Millisecond
	rdsReadMaxBackoff = 5 * time.Millisecond
	t.Cleanup(func() {
		rdsReadInitialBackoff, rdsReadBackoffStep, rdsReadMaxBackoff = initial, step, maximum
	})
}

func fastTDEPolling(t *testing.T) {
	t.Helper()
	old := dbInstanceTDEPollInterval
	dbInstanceTDEPollInterval = time.Millisecond
	t.Cleanup(func() { dbInstanceTDEPollInterval = old })
}

type fakeTDEInfoReader struct {
	responses []map[string]interface{}
	err       error
	budgets   []time.Duration
}

func (f *fakeTDEInfoReader) DescribeRdsTDEInfoWithContext(ctx context.Context, id string, timeout time.Duration) (map[string]interface{}, error) {
	f.budgets = append(f.budgets, timeout)
	if f.err != nil {
		return nil, f.err
	}
	if len(f.responses) == 0 {
		return nil, nil
	}
	response := f.responses[0]
	f.responses = f.responses[1:]
	return response, nil
}

func TestUnitAliCloudDBInstanceTDEDatabaseStatusRegression(t *testing.T) {
	for _, tc := range []struct {
		name       string
		response   map[string]interface{}
		wantStatus string
		wantError  string
	}{
		{
			name: "explicit enabled",
			response: map[string]interface{}{"Databases": map[string]interface{}{"Database": []interface{}{
				map[string]interface{}{"DBName": "db1", "TDEStatus": "Enabled"},
			}}},
			wantStatus: "Enabled",
		},
		{
			name: "explicit disabled",
			response: map[string]interface{}{"Databases": map[string]interface{}{"Database": []interface{}{
				map[string]interface{}{"DBName": "db1", "TDEStatus": "Disabled"},
			}}},
			wantStatus: "Disabled",
		},
		{
			name: "absent target remains pending",
			response: map[string]interface{}{"Databases": map[string]interface{}{"Database": []interface{}{
				map[string]interface{}{"DBName": "other", "TDEStatus": "Disabled"},
			}}},
			wantStatus: "",
		},
		{name: "nil response", response: nil, wantError: "empty DescribeDBInstanceTDE response"},
		{name: "missing databases", response: map[string]interface{}{}, wantError: "missing Databases"},
		{
			name:      "missing database list",
			response:  map[string]interface{}{"Databases": map[string]interface{}{}},
			wantError: "missing Databases.Database",
		},
		{
			name: "non-object database entry",
			response: map[string]interface{}{"Databases": map[string]interface{}{"Database": []interface{}{
				"not-an-object",
			}}},
			wantError: "non-object database entry",
		},
		{
			name: "missing database name",
			response: map[string]interface{}{"Databases": map[string]interface{}{"Database": []interface{}{
				map[string]interface{}{"TDEStatus": "Enabled"},
			}}},
			wantError: "DBName",
		},
		{
			name: "null database name",
			response: map[string]interface{}{"Databases": map[string]interface{}{"Database": []interface{}{
				map[string]interface{}{"DBName": nil, "TDEStatus": "Enabled"},
			}}},
			wantError: "DBName",
		},
		{
			name: "empty database name",
			response: map[string]interface{}{"Databases": map[string]interface{}{"Database": []interface{}{
				map[string]interface{}{"DBName": "", "TDEStatus": "Enabled"},
			}}},
			wantError: "DBName",
		},
		{
			name: "non-string database name",
			response: map[string]interface{}{"Databases": map[string]interface{}{"Database": []interface{}{
				map[string]interface{}{"DBName": 123, "TDEStatus": "Enabled"},
			}}},
			wantError: "DBName",
		},
		{
			name: "missing target status",
			response: map[string]interface{}{"Databases": map[string]interface{}{"Database": []interface{}{
				map[string]interface{}{"DBName": "db1"},
			}}},
			wantError: "missing TDEStatus",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, err := tdeDatabaseStatus(tc.response, "db1")
			if tc.wantError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantError)
				assert.NotEqual(t, "Disabled", status)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.wantStatus, status)
		})
	}
}

func TestUnitAliCloudDBInstanceTDEWaitPropagatesDescribeError(t *testing.T) {
	fastTDEPolling(t)
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
	d.SetId("rm-test")
	reader := &fakeTDEInfoReader{err: fmt.Errorf("DBInstanceTDEErrors")}
	err := waitForTDEDatabaseStatus(context.Background(), d, reader, "db1", "Disabled", time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "DBInstanceTDEErrors")
}

func TestUnitAliCloudDBInstanceTDEWaitsShareDeadline(t *testing.T) {
	fastTDEPolling(t)
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
	d.SetId("rm-test")
	reader := &fakeTDEInfoReader{responses: []map[string]interface{}{
		{"Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1", "TDEStatus": "Enabled"}}}},
		{"Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1", "TDEStatus": "Disabled"}}}},
	}}
	deadline := time.Now().Add(time.Minute)
	assert.NoError(t, waitForTDEDatabaseStatus(context.Background(), d, reader, "db1", "Enabled", deadline))
	assert.NoError(t, waitForTDEDatabaseStatus(context.Background(), d, reader, "db1", "Disabled", deadline))
	assert.Len(t, reader.budgets, 2)
	for _, budget := range reader.budgets {
		assert.Greater(t, budget, time.Duration(0))
	}
	assert.Less(t, reader.budgets[1], reader.budgets[0], "the second wait must receive a smaller remaining budget after the intervening poll")
}

func TestUnitAliCloudDBInstanceTDEDatabaseUpdatesUseSharedDeadline(t *testing.T) {
	deadline := time.Now().Add(90 * time.Second)
	var databases []string
	var deadlines []time.Time
	err := updateTDEDatabases([]string{"db1", "db2"}, deadline, func(dbName string, gotDeadline time.Time) error {
		databases = append(databases, dbName)
		deadlines = append(deadlines, gotDeadline)
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"db1", "db2"}, databases)
	require.Len(t, deadlines, 2)
	assert.Equal(t, deadline, deadlines[0])
	assert.Equal(t, deadline, deadlines[1], "every database must receive the same operation deadline")
}

func TestUnitAliCloudDBInstanceTDEUsesUpdateEntryDeadlineAfterEarlierWork(t *testing.T) {
	var actions []string
	var tdeReads int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "ModifyDBInstanceDeletionProtection":
			time.Sleep(1100 * time.Millisecond)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceAttribute":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
				map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running"},
			}}}); err != nil {
				t.Error(err)
			}
		case "ModifyDBInstanceTDE":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceTDE":
			atomic.AddInt32(&tdeReads, 1)
			writeRdsError(t, w, 403, "OperationDenied.DBInstanceStatus")
		default:
			t.Errorf("unexpected RDS action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	res := resourceAliCloudDBInstance()
	res.Timeouts.Update = schema.DefaultTimeout(10 * time.Second)
	prior := &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
		"engine": "SQLServer", "instance_charge_type": "Postpaid", "deletion_protection": "false", "tde_db_name": "",
	}}
	diff := &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
		"deletion_protection": {Old: "false", New: "true"},
		"tde_db_name":         {Old: "", New: "db1"},
	}, RawConfig: cty.ObjectVal(map[string]cty.Value{
		"engine": cty.StringVal("SQLServer"), "instance_charge_type": cty.StringVal("Postpaid"),
		"deletion_protection": cty.True, "tde_db_name": cty.StringVal("db1"),
	}), Meta: map[string]interface{}{schema.TimeoutKey: map[string]interface{}{schema.TimeoutUpdate: int64(10 * time.Second)}}}
	start := time.Now()
	state, diags := res.Apply(context.Background(), prior, diff, client)
	elapsed := time.Since(start)
	require.True(t, diags.HasError(), "state=%v diagnostics=%v", state, diags)
	require.GreaterOrEqual(t, len(actions), 3)
	assert.Equal(t, []string{"ModifyDBInstanceDeletionProtection", "DescribeDBInstanceAttribute", "ModifyDBInstanceTDE"}, actions[:3])
	assert.Positive(t, atomic.LoadInt32(&tdeReads))
	assert.Greater(t, elapsed, 9400*time.Millisecond)
	assert.Less(t, elapsed, 10800*time.Millisecond, "the earlier operation and TDE retries must share the original ten-second Update deadline instead of starting another full budget")
}

func TestUnitAliCloudDBInstanceModifyTDERetryPolicy(t *testing.T) {
	for _, tc := range []struct {
		name       string
		errorCode  string
		status     int
		persistent bool
		rotate     bool
		wantCalls  int32
		wantError  bool
	}{
		{name: "uncertain 500 is not replayed", errorCode: "RequestMetaDataFailed", rotate: true, wantCalls: 1, wantError: true},
		{name: "persistent 500 is not replayed", errorCode: "RequestMetaDataFailed", persistent: true, wantCalls: 1, wantError: true},
		{name: "uncertain execution timeout is not replayed", errorCode: "SqlExecuteFailedOrTimeout", status: 400, wantCalls: 1, wantError: true},
		{name: "documented instance state conflict succeeds once", errorCode: "IncorrectDBInstanceState", status: 403, wantCalls: 2},
		{name: "terminal error is immediate", errorCode: "InvalidTDEstatus.Format", status: 400, wantCalls: 1, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "ModifyDBInstanceTDE", r.Form.Get("Action"))
				if tc.rotate {
					assert.Equal(t, "true", r.Form.Get("IsRotate"))
				}
				call := atomic.AddInt32(&calls, 1)
				if tc.persistent || call == 1 {
					status := tc.status
					if status == 0 {
						status = 500
					}
					writeRdsError(t, w, status, tc.errorCode)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
					t.Error(err)
				}
			})
			request := map[string]interface{}{"TDEStatus": "Enabled"}
			if tc.rotate {
				request["IsRotate"] = true
			}
			_, err := modifyDBInstanceTDEWithRetry(context.Background(), client, "rm-test", time.Now().Add(time.Minute), request)
			if tc.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tc.wantCalls, atomic.LoadInt32(&calls))
		})
	}
}

func TestUnitAliCloudDBInstanceModifyTDEStateConflictRetryBudget(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		writeRdsError(t, w, http.StatusForbidden, "IncorrectDBInstanceState")
	})
	start := time.Now()
	_, err := modifyDBInstanceTDEWithRetry(context.Background(), client, "rm-test", time.Now().Add(1200*time.Millisecond), map[string]interface{}{"TDEStatus": "Enabled"})
	assert.Error(t, err)
	assert.Positive(t, atomic.LoadInt32(&calls))
	assert.Less(t, time.Since(start), 3*time.Second, "a persistent state conflict must stop at the shared Update deadline")
}

func TestUnitAliCloudDBInstanceTDEWaitBudgetExhaustionSkipsFinalRead(t *testing.T) {
	for _, tc := range []struct {
		name      string
		remaining time.Duration
		response  map[string]interface{}
	}{
		{name: "expired", remaining: -time.Second},
		{name: "sub second budget does not extend the deadline", remaining: 500 * time.Millisecond},
		{name: "converged remote state cannot bypass an expired deadline", remaining: -time.Second, response: map[string]interface{}{
			"Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1", "TDEStatus": "Disabled"}}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
			d.SetId("rm-test")
			reader := &fakeTDEInfoReader{}
			if tc.response != nil {
				reader.responses = []map[string]interface{}{tc.response}
			}
			err := waitForTDEDatabaseStatus(context.Background(), d, reader, "db1", "Disabled", time.Now().Add(tc.remaining))
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "budget is exhausted")
			assert.Empty(t, reader.budgets, "no read may be issued after the shared Update deadline")
		})
	}
}

func TestUnitAliCloudDBInstanceTDEModifyNeeded(t *testing.T) {
	for _, tc := range []struct {
		engine        string
		tdeStatus     string
		statusChanged bool
		keyChanged    bool
		newKey        string
		want          bool
	}{
		{engine: "MySQL", tdeStatus: "Enabled", statusChanged: true, want: true},
		{engine: "SQLServer", tdeStatus: "Enabled", statusChanged: true, want: false},
		{engine: "MySQL", tdeStatus: "Enabled", keyChanged: true, want: false},
		{engine: "PostgreSQL", tdeStatus: "Enabled", keyChanged: true, newKey: "key-b", want: true},
		{engine: "PostgreSQL", tdeStatus: "Enabled", keyChanged: true, want: false},
		// Only PostgreSQL adds a key-only rotation request. Other engines retain
		// their legacy key-change behavior, and a rotation without TDE enabled
		// does not re-issue ModifyDBInstanceTDE.
		{engine: "SQLServer", tdeStatus: "Enabled", keyChanged: true, want: false},
		{engine: "MySQL", tdeStatus: "Disabled", keyChanged: true, want: false},
		{engine: "MySQL", tdeStatus: "", keyChanged: true, want: false},
		{engine: "MySQL", tdeStatus: "Enabled", want: false},
	} {
		assert.Equal(t, tc.want, dbInstanceTDEModifyNeeded(tc.engine, tc.tdeStatus, tc.statusChanged, tc.keyChanged, tc.newKey),
			"engine %q tde_status %q statusChanged %v keyChanged %v", tc.engine, tc.tdeStatus, tc.statusChanged, tc.keyChanged)
	}
}

func TestUnitAliCloudDBInstancePostgreSQLKeyRemovalDoesNotWrite(t *testing.T) {
	var modifyCalls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		switch action {
		case "ModifyDBInstanceTDE":
			atomic.AddInt32(&modifyCalls, 1)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceAttribute":
			writeRdsHTTP400Error(t, w, "InvalidDBInstanceId.NotFound", "instance absent after the no-op update")
		default:
			t.Errorf("unexpected action: %s", action)
			writeRdsHTTP400Error(t, w, "UnexpectedAction", "unexpected action")
		}
	})
	res := resourceAliCloudDBInstance()
	prior := &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
		"engine": "PostgreSQL", "tde_status": "Enabled", "tde_encryption_key": "key-a",
	}}
	diff := &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
		"tde_encryption_key": {Old: "key-a", New: ""},
	}, RawConfig: cty.ObjectVal(map[string]cty.Value{
		"engine": cty.StringVal("PostgreSQL"), "tde_status": cty.StringVal("Enabled"),
	})}
	state, diags := res.Apply(context.Background(), prior, diff, client)
	require.False(t, diags.HasError(), "state=%v diagnostics=%v", state, diags)
	assert.Zero(t, modifyCalls, "removing an Optional+Computed key must not issue a same-status TDE write")
}

func TestUnitAliCloudDBInstanceTDECompatibilityPreserved(t *testing.T) {
	for _, tc := range []struct {
		name   string
		prior  map[string]string
		config map[string]interface{}
	}{
		{
			name:   "SQL Server custom key remains plan compatible",
			prior:  map[string]string{"engine": "SQLServer", "tde_status": "Enabled", "tde_encryption_key": "key-legacy"},
			config: map[string]interface{}{"engine": "SQLServer", "tde_status": "Enabled", "tde_encryption_key": "key-custom"},
		},
		{
			name:   "PostgreSQL enabled key removal remains plan compatible",
			prior:  map[string]string{"engine": "PostgreSQL", "tde_status": "Enabled", "tde_encryption_key": "key-a"},
			config: map[string]interface{}{"engine": "PostgreSQL", "tde_status": "Enabled"},
		},
		{
			name:   "separator-only SQL Server names remain plan compatible",
			prior:  map[string]string{"engine": "SQLServer", "tde_status": "Disabled", "tde_db_name": "db1"},
			config: map[string]interface{}{"engine": "SQLServer", "tde_db_name": ", ,"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				t.Errorf("plan compatibility check must not issue API calls, got %s", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
			})
			res := resourceAliCloudDBInstance()
			prior := &terraform.InstanceState{ID: "rm-test", Attributes: tc.prior}
			planned, err := res.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(tc.config), client)
			require.NoError(t, err)
			require.NotNil(t, planned)
			assert.Zero(t, calls)
		})
	}
}

func TestUnitAliCloudDBInstanceTDEEncryptionKeyResponseCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name      string
		response  map[string]interface{}
		wantKey   string
		wantKnown bool
	}{
		{name: "scalar response has no TDE usage identity", response: map[string]interface{}{"EncryptionKey": "key-scalar"}},
		{name: "empty scalar response has no TDE usage identity", response: map[string]interface{}{"EncryptionKey": ""}},
		{name: "null list does not use scalar disk key", response: map[string]interface{}{"EncryptionKey": "key-disk", "EncryptionKeyList": nil}},
		{name: "invalid list container does not use scalar disk key", response: map[string]interface{}{"EncryptionKey": "key-disk", "EncryptionKeyList": "invalid"}},
		{name: "list response", response: map[string]interface{}{"EncryptionKeyList": []interface{}{map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-list"}}}, wantKey: "key-list", wantKnown: true},
		{name: "valid entry after malformed entry", response: map[string]interface{}{"EncryptionKeyList": []interface{}{nil, map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-list"}}}, wantKey: "key-list", wantKnown: true},
		{name: "usage specific list entry wins over scalar", response: map[string]interface{}{"EncryptionKey": "key-disk", "EncryptionKeyList": []interface{}{map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-tde"}}}, wantKey: "key-tde", wantKnown: true},
		{name: "list without requested usage does not use scalar", response: map[string]interface{}{"EncryptionKey": "key-disk", "EncryptionKeyList": []interface{}{map[string]interface{}{"UsedBy": "DiskEncryption", "EncryptionKey": "key-disk"}}}, wantKnown: true},
		{name: "list without TDE entry is a known empty key", response: map[string]interface{}{"EncryptionKeyList": []interface{}{map[string]interface{}{"UsedBy": "Other", "EncryptionKey": "key-other"}}}, wantKnown: true},
		{name: "missing both shapes", response: map[string]interface{}{"Description": "keyNotAvail"}},
		{name: "nil list entry is incomplete", response: map[string]interface{}{"EncryptionKeyList": []interface{}{nil}}},
		{name: "matching entry missing key is incomplete", response: map[string]interface{}{"EncryptionKeyList": []interface{}{map[string]interface{}{"UsedBy": "TDE"}}}},
		{name: "entry missing usage is incomplete", response: map[string]interface{}{"EncryptionKeyList": []interface{}{map[string]interface{}{"EncryptionKey": "key-a"}}}},
		{name: "nil response"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			keys, known := dbInstanceEncryptionKeys(tc.response, "TDE")
			if tc.wantKey == "" {
				assert.Empty(t, keys)
			} else {
				assert.Equal(t, []string{tc.wantKey}, keys)
			}
			assert.Equal(t, tc.wantKnown, known)
		})
	}
	t.Run("multiple matching entries retain all candidates", func(t *testing.T) {
		response := map[string]interface{}{"EncryptionKeyList": []interface{}{
			map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-a"},
			map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-b"},
		}}
		keys, known := dbInstanceEncryptionKeys(response, "TDE")
		assert.True(t, known)
		assert.Equal(t, []string{"key-a", "key-b"}, keys)
		_, _, err := dbInstanceUniqueEncryptionKey(response, "TDE")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "multiple distinct keys")
	})
}

func TestUnitAliCloudDBInstanceEncryptionKeyResponseSelectsDiskUsage(t *testing.T) {
	response := map[string]interface{}{"EncryptionKey": "key-tde", "EncryptionKeyList": []interface{}{
		map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-tde"},
		map[string]interface{}{"UsedBy": "DiskEncryption", "EncryptionKey": "key-disk"},
	}}
	keys, known := dbInstanceEncryptionKeys(response, "DiskEncryption")
	assert.True(t, known)
	assert.Equal(t, []string{"key-disk"}, keys)
}

func TestUnitAliCloudDBInstanceTDEStatusConverges(t *testing.T) {
	fastTDEPolling(t)
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
	d.SetId("rm-test")
	reader := &fakeTDEInfoReader{responses: []map[string]interface{}{{"TDEStatus": "Enabled"}}}
	err := waitForDBInstanceTDEStatus(context.Background(), d, reader, "Enabled", time.Now().Add(time.Minute))
	assert.NoError(t, err)
	assert.Len(t, reader.budgets, 1)
}

func TestUnitAliCloudDBInstanceTDEWaitValidatesStatusResponse(t *testing.T) {
	fastTDEPolling(t)
	for _, expectedStatus := range []string{"Enabled", "Disabled"} {
		for _, tc := range []struct {
			name  string
			value interface{}
		}{
			{name: "null", value: nil},
			{name: "empty", value: ""},
			{name: "wrong type", value: 123},
		} {
			t.Run(expectedStatus+"/"+tc.name, func(t *testing.T) {
				for _, persistent := range []bool{true, false} {
					t.Run(fmt.Sprintf("persistent_%t", persistent), func(t *testing.T) {
						responses := []map[string]interface{}{{"TDEStatus": tc.value}}
						if persistent {
							responses = append(responses, map[string]interface{}{"TDEStatus": tc.value})
						} else {
							responses = append(responses, map[string]interface{}{"TDEStatus": expectedStatus})
						}
						d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
						d.SetId("rm-test")
						reader := &fakeTDEInfoReader{responses: responses}
						err := waitForDBInstanceTDEStatus(context.Background(), d, reader, expectedStatus, time.Now().Add(time.Minute))
						if persistent {
							assert.Error(t, err)
							assert.Contains(t, err.Error(), "TDEStatus")
						} else {
							assert.NoError(t, err)
						}
						assert.Len(t, reader.budgets, 2)
					})
				}
			})
		}
	}

	t.Run("nonconsecutive anomalies recover through a valid non-target status", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
		d.SetId("rm-test")
		reader := &fakeTDEInfoReader{responses: []map[string]interface{}{
			{"TDEStatus": nil},
			{"TDEStatus": "Disabled"},
			{"TDEStatus": nil},
			{"TDEStatus": "Enabled"},
		}}
		err := waitForDBInstanceTDEStatus(context.Background(), d, reader, "Enabled", time.Now().Add(time.Minute))
		assert.NoError(t, err)
		assert.Len(t, reader.budgets, 4)
	})

	t.Run("disabled target also recovers through valid non-target response", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
		d.SetId("rm-test")
		reader := &fakeTDEInfoReader{responses: []map[string]interface{}{
			{"TDEStatus": nil},
			{"TDEStatus": "Enabled", "Databases": map[string]interface{}{"Database": []interface{}{}}},
			{"TDEStatus": nil},
			{"TDEStatus": "Disabled"},
		}}
		err := waitForDBInstanceTDEStatus(context.Background(), d, reader, "Disabled", time.Now().Add(time.Minute))
		assert.NoError(t, err)
		assert.Len(t, reader.budgets, 4)
	})

	t.Run("missing status is also rejected", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
		d.SetId("rm-test")
		reader := &fakeTDEInfoReader{responses: []map[string]interface{}{{}, {}}}
		err := waitForDBInstanceTDEStatus(context.Background(), d, reader, "Enabled", time.Now().Add(time.Minute))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "TDEStatus")
		assert.Len(t, reader.budgets, 2)
	})
}

func TestUnitAliCloudDBInstanceTDEDisableRejectsRemainingEnabledDatabases(t *testing.T) {
	fastTDEPolling(t)
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
	d.SetId("rm-test")
	reader := &fakeTDEInfoReader{responses: []map[string]interface{}{{
		"TDEStatus": "Enabled",
		"Databases": map[string]interface{}{"Database": []interface{}{
			map[string]interface{}{"DBName": "managed", "TDEStatus": "Disabled"},
			map[string]interface{}{"DBName": "unmanaged", "TDEStatus": "Enabled"},
		}},
	}}}
	err := waitForDBInstanceTDEStatus(context.Background(), d, reader, "Disabled", time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unmanaged")
	assert.Len(t, reader.budgets, 1)
}

func TestUnitAliCloudDBInstanceTDEDisableChecksEnabledDatabasesBeforeTargetMatch(t *testing.T) {
	fastTDEPolling(t)
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
	d.SetId("rm-test")
	reader := &fakeTDEInfoReader{responses: []map[string]interface{}{{
		"TDEStatus": "Disabled",
		"Databases": map[string]interface{}{"Database": []interface{}{
			map[string]interface{}{"DBName": "external", "TDEStatus": "Enabled"},
		}},
	}}}
	err := waitForDBInstanceTDEStatus(context.Background(), d, reader, "Disabled", time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "external")
	assert.Len(t, reader.budgets, 1)
}

func TestUnitAliCloudDBInstanceTDEDisableDatabaseAnomaliesWaitForRecovery(t *testing.T) {
	fastTDEPolling(t)
	for _, tc := range []struct {
		name string
		row  map[string]interface{}
	}{
		{name: "invalid database name", row: map[string]interface{}{"DBName": nil, "TDEStatus": "Disabled"}},
		{name: "invalid database status", row: map[string]interface{}{"DBName": "external", "TDEStatus": "Unknown"}},
	} {
		t.Run(tc.name+"/recovers", func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
			d.SetId("rm-test")
			reader := &fakeTDEInfoReader{responses: []map[string]interface{}{
				{"TDEStatus": "Disabled", "Databases": map[string]interface{}{"Database": []interface{}{tc.row}}},
				{"TDEStatus": "Disabled"},
			}}
			err := waitForDBInstanceTDEStatus(context.Background(), d, reader, "Disabled", time.Now().Add(time.Minute))
			assert.NoError(t, err)
			assert.Len(t, reader.budgets, 2)
		})
		t.Run(tc.name+"/persistent", func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
			d.SetId("rm-test")
			reader := &fakeTDEInfoReader{responses: []map[string]interface{}{
				{"TDEStatus": "Disabled", "Databases": map[string]interface{}{"Database": []interface{}{tc.row}}},
				{"TDEStatus": "Disabled", "Databases": map[string]interface{}{"Database": []interface{}{tc.row}}},
			}}
			err := waitForDBInstanceTDEStatus(context.Background(), d, reader, "Disabled", time.Now().Add(time.Minute))
			assert.Error(t, err)
			assert.Len(t, reader.budgets, 2)
		})
	}
}

func TestUnitAliCloudDBInstanceTDEDisableRejectsMalformedContainers(t *testing.T) {
	fastTDEPolling(t)
	for _, tc := range []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "databases is not an object", response: map[string]interface{}{"TDEStatus": "Disabled", "Databases": "not-an-object"}},
		{name: "database is not an array", response: map[string]interface{}{"TDEStatus": "Disabled", "Databases": map[string]interface{}{"Database": "not-an-array"}}},
	} {
		t.Run(tc.name+"/waiter", func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
			d.SetId("rm-test")
			reader := &fakeTDEInfoReader{responses: []map[string]interface{}{tc.response, {"TDEStatus": "Disabled"}}}
			err := waitForDBInstanceTDEStatus(context.Background(), d, reader, "Disabled", time.Now().Add(time.Minute))
			assert.NoError(t, err)
			assert.Len(t, reader.budgets, 2)

			reader = &fakeTDEInfoReader{responses: []map[string]interface{}{tc.response, tc.response}}
			err = waitForDBInstanceTDEStatus(context.Background(), d, reader, "Disabled", time.Now().Add(time.Minute))
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "container")
			assert.Len(t, reader.budgets, 2)
		})
		t.Run(tc.name+"/confirm", func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
			d.SetId("rm-test")
			reader := &fakeTDEInfoReader{responses: []map[string]interface{}{tc.response}}
			err := confirmDBInstanceTDEStatus(context.Background(), d, reader, "Disabled", time.Now().Add(time.Minute))
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "container")
			assert.Len(t, reader.budgets, 1)
		})
	}
}

func TestUnitAliCloudDBInstanceTDEDisableWaitHandlesShapeAnomalies(t *testing.T) {
	fastTDEPolling(t)
	for _, tc := range []struct {
		name      string
		responses []map[string]interface{}
		wantError string
	}{
		{
			name: "persistent missing databases",
			responses: []map[string]interface{}{
				{"TDEStatus": "Enabled"},
				{"TDEStatus": "Enabled"},
			},
			wantError: "missing Databases",
		},
		{
			name: "persistent missing database list",
			responses: []map[string]interface{}{
				{"TDEStatus": "Enabled", "Databases": map[string]interface{}{}},
				{"TDEStatus": "Enabled", "Databases": map[string]interface{}{}},
			},
			wantError: "missing Databases.Database",
		},
		{
			name: "persistent non object entry",
			responses: []map[string]interface{}{
				{"TDEStatus": "Enabled", "Databases": map[string]interface{}{"Database": []interface{}{"bad"}}},
				{"TDEStatus": "Enabled", "Databases": map[string]interface{}{"Database": []interface{}{"bad"}}},
			},
			wantError: "non-object database entry",
		},
		{
			name: "persistent enabled row missing name",
			responses: []map[string]interface{}{
				{"TDEStatus": "Enabled", "Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"TDEStatus": "Enabled"}}}},
				{"TDEStatus": "Enabled", "Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"TDEStatus": "Enabled"}}}},
			},
			wantError: "DBName",
		},
		{
			name: "persistent enabled row empty name",
			responses: []map[string]interface{}{
				{"TDEStatus": "Enabled", "Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "", "TDEStatus": "Enabled"}}}},
				{"TDEStatus": "Enabled", "Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "", "TDEStatus": "Enabled"}}}},
			},
			wantError: "DBName",
		},
		{
			name: "persistent enabled row invalid name type",
			responses: []map[string]interface{}{
				{"TDEStatus": "Enabled", "Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": 123, "TDEStatus": "Enabled"}}}},
				{"TDEStatus": "Enabled", "Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": 123, "TDEStatus": "Enabled"}}}},
			},
			wantError: "DBName",
		},
		{
			name: "persistent row missing status",
			responses: []map[string]interface{}{
				{"TDEStatus": "Enabled", "Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1"}}}},
				{"TDEStatus": "Enabled", "Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1"}}}},
			},
			wantError: "TDEStatus",
		},
		{
			name: "single anomaly recovers",
			responses: []map[string]interface{}{
				{"TDEStatus": "Enabled"},
				{"TDEStatus": "Disabled"},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
			d.SetId("rm-test")
			reader := &fakeTDEInfoReader{responses: tc.responses}
			err := waitForDBInstanceTDEStatus(context.Background(), d, reader, "Disabled", time.Now().Add(time.Minute))
			if tc.wantError == "" {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantError)
			}
			assert.Len(t, reader.budgets, 2)
		})
	}
}

func TestUnitAliCloudDBInstanceTDEWaitAllowsOtherInstanceTransitions(t *testing.T) {
	fastTDEPolling(t)
	for _, transition := range []string{"Rebooting", "DBInstanceConfigChanging", "TRANSING", "build_replication"} {
		t.Run(transition, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "DescribeDBInstanceAttribute", r.Form.Get("Action"))
				w.Header().Set("Content-Type", "application/json")
				status := transition
				if atomic.AddInt32(&calls, 1) > 1 {
					status = "Running"
				}
				if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
					map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": status},
				}}}); err != nil {
					t.Error(err)
				}
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
			d.SetId("rm-test")
			service := &RdsService{client}
			err := waitForDBInstanceRunningAfterTDE(context.Background(), d, service, time.Now().Add(5*time.Second))
			require.NoError(t, err)
			assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
		})
	}
}

func TestUnitAliCloudDBInstanceEncryptionKeyWaitConvergesAcrossResponseShapes(t *testing.T) {
	fastTDEPolling(t)
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DescribeDBInstanceEncryptionKey", r.Form.Get("Action"))
		w.Header().Set("Content-Type", "application/json")
		var response map[string]interface{}
		if atomic.AddInt32(&calls, 1) == 1 {
			response = map[string]interface{}{"EncryptionKey": "key-b", "EncryptionKeyList": []interface{}{map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-a"}}}
		} else {
			response = map[string]interface{}{"EncryptionKey": "key-b", "EncryptionKeyList": []interface{}{
				nil,
				map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-a"},
				map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-b"},
			}}
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Error(err)
		}
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
	d.SetId("rm-test")
	service := &RdsService{client}
	err := waitForDBInstanceEncryptionKey(context.Background(), d, service, "key-b", time.Now().Add(10*time.Second))
	assert.NoError(t, err)
	assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
}

func TestUnitAliCloudDBInstanceEncryptionKeyWaitRetriesIncompleteResponse(t *testing.T) {
	fastTDEPolling(t)
	for _, tc := range []struct {
		name          string
		firstResponse map[string]interface{}
	}{
		{name: "missing key fields", firstResponse: map[string]interface{}{"Description": "keyNotAvail"}},
		{name: "empty matching TDE key", firstResponse: map[string]interface{}{"EncryptionKeyList": []interface{}{map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": ""}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "DescribeDBInstanceEncryptionKey", r.Form.Get("Action"))
				w.Header().Set("Content-Type", "application/json")
				response := tc.firstResponse
				if atomic.AddInt32(&calls, 1) > 1 {
					response = map[string]interface{}{"EncryptionKeyList": []interface{}{map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-b"}}}
				}
				if err := json.NewEncoder(w).Encode(response); err != nil {
					t.Error(err)
				}
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
			d.SetId("rm-test")
			service := &RdsService{client}
			err := waitForDBInstanceEncryptionKey(context.Background(), d, service, "key-b", time.Now().Add(10*time.Second))
			assert.NoError(t, err)
			assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
		})
	}
}

func TestUnitAliCloudDBInstanceEncryptionKeyWaitRejectsPersistentIncompleteResponse(t *testing.T) {
	fastTDEPolling(t)
	for _, tc := range []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "missing key fields", response: map[string]interface{}{"Description": "keyNotAvail"}},
		{name: "missing list with disk scalar", response: map[string]interface{}{"EncryptionKey": "key-disk"}},
		{name: "null list with disk scalar", response: map[string]interface{}{"EncryptionKey": "key-disk", "EncryptionKeyList": nil}},
		{name: "invalid list container", response: map[string]interface{}{"EncryptionKey": "key-disk", "EncryptionKeyList": "invalid"}},
		{name: "invalid list element", response: map[string]interface{}{"EncryptionKeyList": []interface{}{map[string]interface{}{"UsedBy": "TDE"}}}},
		{name: "empty matching TDE key", response: map[string]interface{}{"EncryptionKeyList": []interface{}{map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": ""}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "DescribeDBInstanceEncryptionKey", r.Form.Get("Action"))
				atomic.AddInt32(&calls, 1)
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(tc.response); err != nil {
					t.Error(err)
				}
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
			d.SetId("rm-test")
			service := &RdsService{client}
			err := waitForDBInstanceEncryptionKey(context.Background(), d, service, "key-b", time.Now().Add(10*time.Second))
			require.Error(t, err)
			assert.Contains(t, err.Error(), "TDE encryption key response remained incomplete")
			assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
		})
	}
}

func TestUnitAliCloudDBInstanceTDEEncryptionKeySupportsRemoteBackfill(t *testing.T) {
	attr := resourceAliCloudDBInstance().Schema["tde_encryption_key"]
	assert.True(t, attr.Optional)
	assert.True(t, attr.Computed)
}

func TestUnitAliCloudDBInstancePostgreSQLTDEKeyReadBackfillAndDiff(t *testing.T) {
	var tdeKey interface{} = "key-b"
	includeTDEKey := true
	engine := "PostgreSQL"
	kindCode := ""
	tdeStatus := "Enabled"
	var tdeReads int32
	var encryptionKeyList []interface{}
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		var payload map[string]interface{}
		var ok bool
		switch action {
		case "DescribeDBInstanceEncryptionKey":
			payload = map[string]interface{}{"EncryptionKey": "key-disk", "EncryptionKeyList": encryptionKeyList}
		case "DescribeDBInstanceTDE":
			atomic.AddInt32(&tdeReads, 1)
			payload = map[string]interface{}{}
			if tdeStatus != "EMPTY" {
				payload["TDEStatus"] = tdeStatus
				payload["Databases"] = map[string]interface{}{"Database": []interface{}{}}
				if includeTDEKey {
					payload["EncryptionKey"] = tdeKey
				}
			}
		default:
			payload, ok = dbInstanceReadStubPayload(action)
		}
		if action == "DescribeDBInstanceAttribute" {
			attribute := payload["Items"].(map[string]interface{})["DBInstanceAttribute"].([]interface{})[0].(map[string]interface{})
			attribute["Engine"] = engine
			if engine == "MySQL" {
				attribute["EngineVersion"] = "8.0"
			} else {
				attribute["EngineVersion"] = "17.0"
			}
			if kindCode != "" {
				attribute["kindCode"] = kindCode
			}
		}
		if action != "DescribeDBInstanceEncryptionKey" && action != "DescribeDBInstanceTDE" && !ok {
			t.Errorf("unexpected RDS action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			t.Error(err)
		}
	})
	res := resourceAliCloudDBInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"engine": "PostgreSQL", "tde_status": "Enabled", "tde_encryption_key": "key-a",
	})
	d.SetId("rm-test")
	require.NoError(t, resourceAliCloudDBInstanceRead(d, client))
	assert.Equal(t, "key-b", d.Get("tde_encryption_key"), "an out-of-band A-to-B rotation must be visible after refresh")
	assert.Equal(t, "key-disk", d.Get("encryption_key"), "the unscoped disk key must not replace the TDE key")

	planned, err := res.Diff(context.Background(), d.State(), terraform.NewResourceConfigRaw(map[string]interface{}{
		"engine": "PostgreSQL", "tde_status": "Enabled",
	}), client)
	require.NoError(t, err)
	if planned != nil {
		require.Contains(t, planned.Attributes, "tde_encryption_key")
		keyDiff := planned.Attributes["tde_encryption_key"]
		assert.True(t, keyDiff.NewComputed)
		assert.False(t, keyDiff.RequiresNew)
		assert.Empty(t, keyDiff.New)
	}

	planned, err = res.Diff(context.Background(), d.State(), terraform.NewResourceConfigRaw(map[string]interface{}{
		"engine": "PostgreSQL", "tde_status": "Enabled", "tde_encryption_key": "key-c",
	}), client)
	require.NoError(t, err)
	require.NotNil(t, planned)
	require.Contains(t, planned.Attributes, "tde_encryption_key")
	assert.Equal(t, "key-c", planned.Attributes["tde_encryption_key"].New)

	for _, tc := range []struct {
		name      string
		status    string
		include   bool
		key       interface{}
		wantError string
	}{
		{name: "missing TDE key", status: "Enabled", include: false, wantError: "missing a valid EncryptionKey"},
		{name: "null TDE key", status: "Enabled", include: true, key: nil, wantError: "missing a valid EncryptionKey"},
		{name: "empty TDE key", status: "Enabled", include: true, key: "", wantError: "missing a valid EncryptionKey"},
		{name: "missing TDE status", status: "", include: true, key: "key-b", wantError: "TDEStatus"},
		{name: "empty TDE response", status: "EMPTY", wantError: "TDEStatus"},
		{name: "invalid TDE status", status: "Pending", include: true, key: "key-b", wantError: "invalid TDEStatus"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tdeStatus = tc.status
			includeTDEKey = tc.include
			tdeKey = tc.key
			malformedState := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"engine": "PostgreSQL", "tde_status": "Disabled", "tde_encryption_key": "key-a",
			})
			malformedState.SetId("rm-test")
			err := resourceAliCloudDBInstanceRead(malformedState, client)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantError)
			assert.Equal(t, "key-a", malformedState.Get("tde_encryption_key"), "malformed responses must not silently clear or replace the prior TDE state")
			assert.Equal(t, "Disabled", malformedState.Get("tde_status"), "validation must finish before either TDE state field is written")
		})
	}

	for _, engine = range []string{"PostgreSQL", "MySQL"} {
		for _, tc := range []struct {
			name    string
			include bool
			key     interface{}
		}{
			{name: "missing"},
			{name: "null", include: true},
			{name: "empty", include: true, key: ""},
			{name: "whitespace", include: true, key: " "},
		} {
			t.Run(engine+"_fallback_"+tc.name, func(t *testing.T) {
				tdeStatus = "Enabled"
				includeTDEKey = tc.include
				tdeKey = tc.key
				encryptionKeyList = []interface{}{
					map[string]interface{}{"UsedBy": "DiskEncryption", "EncryptionKey": "key-disk"},
					map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-b"},
				}
				fallbackState := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
					"engine": engine, "tde_status": "Enabled", "tde_encryption_key": "key-a",
				})
				fallbackState.SetId("rm-test")
				require.NoError(t, resourceAliCloudDBInstanceRead(fallbackState, client))
				assert.Equal(t, "key-b", fallbackState.Get("tde_encryption_key"))
				assert.Equal(t, "Enabled", fallbackState.Get("tde_status"))
			})
		}
	}

	t.Run("fallback_rejects_multiple_distinct_tde_keys", func(t *testing.T) {
		engine = "PostgreSQL"
		tdeStatus = "Enabled"
		includeTDEKey = false
		encryptionKeyList = []interface{}{
			map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-a"},
			map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-b"},
		}
		ambiguousState := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
			"engine": "PostgreSQL", "tde_status": "Enabled", "tde_encryption_key": "key-old",
		})
		ambiguousState.SetId("rm-test")
		err := resourceAliCloudDBInstanceRead(ambiguousState, client)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "multiple distinct keys")
		assert.Equal(t, "key-old", ambiguousState.Get("tde_encryption_key"))
	})

	encryptionKeyList = nil
	tdeStatus = "Enabled"
	includeTDEKey = true
	tdeKey = "key-b"
	engine = "MySQL"
	mysqlState := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"engine": "MySQL", "tde_status": "Enabled", "tde_encryption_key": "key-a",
	})
	mysqlState.SetId("rm-test")
	require.NoError(t, resourceAliCloudDBInstanceRead(mysqlState, client))
	assert.Equal(t, "key-b", mysqlState.Get("tde_encryption_key"), "MySQL refresh and Import must recover the actual TDE key")

	engine = "PostgreSQL"
	kindCode = "3"
	unsupportedState := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"engine": "PostgreSQL", "tde_status": "Enabled", "tde_encryption_key": "key-a",
	})
	unsupportedState.SetId("rm-test")
	before := atomic.LoadInt32(&tdeReads)
	require.NoError(t, resourceAliCloudDBInstanceRead(unsupportedState, client))
	assert.Equal(t, before, atomic.LoadInt32(&tdeReads), "kindCode=3 must preserve the unsupported-TDE skip")
	assert.Equal(t, "key-a", unsupportedState.Get("tde_encryption_key"))
}

func TestUnitAliCloudDBInstanceSQLServerTDEReadDatabaseNames(t *testing.T) {
	for _, tc := range []struct {
		name             string
		status           string
		includeDatabases bool
		databases        interface{}
		wantError        string
	}{
		{name: "disabled missing databases", status: "Disabled"},
		{name: "disabled null databases", status: "Disabled", includeDatabases: true},
		{name: "disabled missing database list", status: "Disabled", includeDatabases: true, databases: map[string]interface{}{}},
		{name: "disabled null database list", status: "Disabled", includeDatabases: true, databases: map[string]interface{}{"Database": nil}},
		{name: "disabled empty database list", status: "Disabled", includeDatabases: true, databases: map[string]interface{}{"Database": []interface{}{}}},
		{name: "disabled rows", status: "Disabled", includeDatabases: true, databases: map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1", "TDEStatus": "Disabled"}}}},
		{name: "enabled missing databases", status: "Enabled", wantError: "missing Databases"},
		{name: "disabled invalid databases", status: "Disabled", includeDatabases: true, databases: "invalid", wantError: "invalid Databases"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				action := r.Form.Get("Action")
				payload, ok := dbInstanceReadStubPayload(action)
				if action == "DescribeDBInstanceTDE" {
					payload = map[string]interface{}{"TDEStatus": tc.status}
					if tc.includeDatabases {
						payload["Databases"] = tc.databases
					}
					ok = true
				}
				if action == "DescribeDBInstanceAttribute" {
					attribute := payload["Items"].(map[string]interface{})["DBInstanceAttribute"].([]interface{})[0].(map[string]interface{})
					attribute["Engine"] = "SQLServer"
					attribute["EngineVersion"] = "2022"
				}
				if !ok {
					t.Errorf("unexpected RDS action: %s", action)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(payload); err != nil {
					t.Error(err)
				}
			})
			res := resourceAliCloudDBInstance()
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"engine": "SQLServer", "tde_status": "Disabled", "tde_db_name": "db1",
			})
			d.SetId("rm-test")
			err := resourceAliCloudDBInstanceRead(d, client)
			if tc.wantError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantError)
				assert.Equal(t, "db1", d.Get("tde_db_name"))
				return
			}
			require.NoError(t, err)
			assert.Empty(t, d.Get("tde_db_name"))
		})
	}
}

func TestUnitAliCloudDBInstanceTDEDescribeRejectsExhaustedBudget(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusBadRequest)
	})
	service := &RdsService{client}
	_, err := service.DescribeRdsTDEInfoWithContext(context.Background(), "rm-test", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.Equal(t, int32(0), atomic.LoadInt32(&calls))
}

func TestUnitAliCloudDBInstanceTDEDescribeRetriesTransientCodes(t *testing.T) {
	fastRdsReadRetryPolicy(t)
	for _, transientCode := range []string{"OperationDenied.DBInstanceStatus", "ConcurrentLimit"} {
		t.Run(transientCode, func(t *testing.T) {
			var describeCalls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
						map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running"},
					}}}); err != nil {
						t.Error(err)
					}
				case "DescribeDBInstanceTDE":
					if atomic.AddInt32(&describeCalls, 1) == 1 {
						writeRdsError(t, w, 403, transientCode)
						return
					}
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"TDEStatus": "Enabled", "Databases": map[string]interface{}{"Database": []interface{}{}}}); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			service := &RdsService{client}
			response, err := service.DescribeRdsTDEInfoWithContext(context.Background(), "rm-test", 10*time.Second)
			assert.NoError(t, err)
			assert.Equal(t, "Enabled", response["TDEStatus"])
			assert.Equal(t, int32(2), atomic.LoadInt32(&describeCalls), "the documented transient read error must be retried before reading the final TDE state")
		})
	}
}

func TestUnitAliCloudDBInstanceTDEDescribeTimeoutCodeBudget(t *testing.T) {
	fastRdsReadRetryPolicy(t)
	for _, transientCode := range []string{"Connect.Timeout", "NetworkOrSqlTimeoutError", "SqlExcutionFailed", "SqlExecuteFailedOrTimeout"} {
		t.Run(transientCode+" retries then succeeds", func(t *testing.T) {
			var describeCalls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
						map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running"},
					}}}); err != nil {
						t.Error(err)
					}
				case "DescribeDBInstanceTDE":
					if atomic.AddInt32(&describeCalls, 1) == 1 {
						writeRdsError(t, w, 400, transientCode)
						return
					}
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"TDEStatus": "Enabled"}); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			service := &RdsService{client}
			response, err := service.DescribeRdsTDEInfoWithContext(context.Background(), "rm-test", 10*time.Second)
			assert.NoError(t, err)
			assert.Equal(t, "Enabled", response["TDEStatus"])
			assert.Equal(t, int32(2), atomic.LoadInt32(&describeCalls))
		})
	}

	t.Run("persistent timeout stops at the bounded transient budget", func(t *testing.T) {
		var describeCalls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "DescribeDBInstanceAttribute":
				if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
					map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running"},
				}}}); err != nil {
					t.Error(err)
				}
			case "DescribeDBInstanceTDE":
				atomic.AddInt32(&describeCalls, 1)
				writeRdsError(t, w, 400, "Connect.Timeout")
			default:
				t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
			}
		})
		service := &RdsService{client}
		_, err := service.DescribeRdsTDEInfoWithContext(context.Background(), "rm-test", time.Minute)
		assert.Error(t, err)
		assert.Equal(t, int32(4), atomic.LoadInt32(&describeCalls))
	})
}

func TestUnitAliCloudDBInstanceTDEWaitRetriesAttributeTimeoutThenConverges(t *testing.T) {
	fastTDEPolling(t)
	fastRdsReadRetryPolicy(t)
	var actions []string
	var attributeCalls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "DescribeDBInstanceAttribute":
			if atomic.AddInt32(&attributeCalls, 1) == 1 {
				writeRdsError(t, w, 400, "ConnectTimeoutRetryLater")
				return
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
				map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running"},
			}}}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceTDE":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Databases": map[string]interface{}{"Database": []interface{}{
				map[string]interface{}{"DBName": "db1", "TDEStatus": "Disabled"},
			}}}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
	d.SetId("rm-test")
	service := &RdsService{client}
	err := waitForTDEDatabaseStatus(context.Background(), d, service, "db1", "Disabled", time.Now().Add(10*time.Second))
	assert.NoError(t, err)
	assert.Equal(t, []string{"DescribeDBInstanceAttribute", "DescribeDBInstanceAttribute", "DescribeDBInstanceTDE"}, actions)
	assert.Equal(t, int32(2), atomic.LoadInt32(&attributeCalls))
}

func TestUnitAliCloudDBInstanceTDEWaitAttributeFailureStopsBeforeTDERead(t *testing.T) {
	fastRdsReadRetryPolicy(t)
	var attributeCalls int32
	var tdeCalls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceAttribute":
			atomic.AddInt32(&attributeCalls, 1)
			writeRdsError(t, w, 400, "TimeoutRetryLater")
		case "DescribeDBInstanceTDE":
			atomic.AddInt32(&tdeCalls, 1)
			writeRdsError(t, w, 400, "UnexpectedTDERead")
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	service := &RdsService{client}
	_, err := service.DescribeRdsTDEInfoWithContext(context.Background(), "rm-test", time.Minute)
	assert.Error(t, err)
	assert.Equal(t, int32(4), atomic.LoadInt32(&attributeCalls))
	assert.Zero(t, atomic.LoadInt32(&tdeCalls))
}

func TestUnitAliCloudDBInstanceAttributeTimeoutRetry(t *testing.T) {
	fastRdsReadRetryPolicy(t)
	for _, code := range []string{"ConnectTimeoutRetryLater", "TimeoutRetryLater", "SqlExecuteFailedOrTimeout"} {
		t.Run(code+" direct read retries then succeeds", func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if atomic.AddInt32(&calls, 1) == 1 {
					writeRdsError(t, w, 400, code)
					return
				}
				if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
					map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running"},
				}}}); err != nil {
					t.Error(err)
				}
			})
			service := &RdsService{client}
			response, err := service.DescribeDBInstanceWithContext(context.Background(), "rm-test", 10*time.Second)
			assert.NoError(t, err)
			assert.Equal(t, "Running", response["DBInstanceStatus"])
			assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
		})

		t.Run(code+" persistent timeout is bounded", func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				writeRdsError(t, w, 400, code)
			})
			service := &RdsService{client}
			_, err := service.DescribeDBInstanceWithContext(context.Background(), "rm-test", time.Minute)
			assert.Error(t, err)
			assert.Equal(t, int32(4), atomic.LoadInt32(&calls))
		})
	}

	t.Run("TDE running wait recovers", func(t *testing.T) {
		var calls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if atomic.AddInt32(&calls, 1) == 1 {
				writeRdsError(t, w, 400, "SqlExecuteFailedOrTimeout")
				return
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
				map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running"},
			}}}); err != nil {
				t.Error(err)
			}
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
		d.SetId("rm-test")
		service := &RdsService{client}
		err := waitForDBInstanceRunningAfterTDE(context.Background(), d, service, time.Now().Add(10*time.Second))
		assert.NoError(t, err)
		assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
	})

	t.Run("caller deadline bounds the full retry chain", func(t *testing.T) {
		var calls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			writeRdsError(t, w, 400, "SqlExecuteFailedOrTimeout")
		})
		service := &RdsService{client}
		start := time.Now()
		_, err := service.DescribeDBInstanceWithContext(context.Background(), "rm-test", 1200*time.Millisecond)
		assert.Error(t, err)
		assert.Less(t, time.Since(start), 3*time.Second)
		assert.Positive(t, atomic.LoadInt32(&calls))
	})

	t.Run("cancellation prevents calls", func(t *testing.T) {
		var calls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			writeRdsError(t, w, 400, "SqlExecuteFailedOrTimeout")
		})
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		service := &RdsService{client}
		_, err := service.DescribeDBInstanceWithContext(ctx, "rm-test", time.Minute)
		assert.Error(t, err)
		assert.Zero(t, atomic.LoadInt32(&calls))
	})
}

func TestUnitAliCloudDBInstanceEncryptionKeyReadRetryBudgets(t *testing.T) {
	fastRdsReadRetryPolicy(t)
	for _, tc := range []struct {
		name      string
		errorCode string
		wantCalls int32
	}{
		{name: "generic 500 is bounded", errorCode: "InternalError", wantCalls: 3},
		{name: "infrastructure failure is bounded", errorCode: "ServiceUnavailable", wantCalls: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				writeRdsError(t, w, 500, tc.errorCode)
			})
			service := &RdsService{client}
			_, err := service.DescribeDBInstanceEncryptionKeyWithContext(context.Background(), "rm-test", time.Minute)
			assert.Error(t, err)
			assert.Equal(t, tc.wantCalls, atomic.LoadInt32(&calls), "retry count must stop at the DefaultReadPolicy limit")
		})
	}
}

func TestUnitAliCloudDBInstanceEncryptionKeyKnownUsesSingleRetryOwner(t *testing.T) {
	fastTDEPolling(t)
	fastRdsReadRetryPolicy(t)
	for _, tc := range []struct {
		name      string
		errorCode string
		wantCalls int32
	}{
		{name: "generic 500 full chain", errorCode: "InternalError", wantCalls: 3},
		{name: "infrastructure failure full chain", errorCode: "ServiceUnavailable", wantCalls: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				writeRdsError(t, w, 500, tc.errorCode)
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
			d.SetId("rm-test")
			service := &RdsService{client}
			_, err := waitForDBInstanceEncryptionKeyKnown(context.Background(), d, service, true, time.Now().Add(time.Minute))
			assert.Error(t, err)
			assert.Equal(t, tc.wantCalls, atomic.LoadInt32(&calls), "the complete key-known chain must use only the service retry budget")
		})
	}

	t.Run("cancellation prevents nested calls", func(t *testing.T) {
		var calls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			writeRdsError(t, w, 500, "InternalError")
		})
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
		d.SetId("rm-test")
		service := &RdsService{client}
		_, err := waitForDBInstanceEncryptionKeyKnown(ctx, d, service, true, time.Now().Add(time.Minute))
		assert.Error(t, err)
		assert.Zero(t, atomic.LoadInt32(&calls))
	})

	t.Run("incomplete responses share the entry deadline", func(t *testing.T) {
		var calls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Description": "keyNotAvail"}); err != nil {
				t.Error(err)
			}
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
		d.SetId("rm-test")
		service := &RdsService{client}
		start := time.Now()
		_, err := waitForDBInstanceEncryptionKeyKnown(context.Background(), d, service, true, time.Now().Add(4*time.Second))
		assert.Error(t, err)
		assert.Less(t, time.Since(start), 7*time.Second)
		assert.Positive(t, atomic.LoadInt32(&calls))
	})
}

func TestUnitAliCloudDBInstanceEncryptionKeyTimeoutCodeBudget(t *testing.T) {
	fastRdsReadRetryPolicy(t)
	t.Run("documented timeout retries then succeeds", func(t *testing.T) {
		var calls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "DescribeDBInstanceEncryptionKey", r.Form.Get("Action"))
			if atomic.AddInt32(&calls, 1) == 1 {
				writeRdsError(t, w, http.StatusBadRequest, "SqlExecuteFailedOrTimeout")
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"EncryptionKeyList": []interface{}{}}); err != nil {
				t.Error(err)
			}
		})
		service := &RdsService{client}
		response, err := service.DescribeDBInstanceEncryptionKeyWithContext(context.Background(), "rm-test", 10*time.Second)
		assert.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
	})

	t.Run("persistent documented timeout is bounded", func(t *testing.T) {
		var calls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "DescribeDBInstanceEncryptionKey", r.Form.Get("Action"))
			atomic.AddInt32(&calls, 1)
			writeRdsError(t, w, http.StatusBadRequest, "SqlExecuteFailedOrTimeout")
		})
		service := &RdsService{client}
		_, err := service.DescribeDBInstanceEncryptionKeyWithContext(context.Background(), "rm-test", time.Minute)
		assert.Error(t, err)
		assert.Equal(t, int32(4), atomic.LoadInt32(&calls))
	})
}

func TestUnitAliCloudDBInstanceEncryptionKeyReadRetriesTransientCodes(t *testing.T) {
	fastRdsReadRetryPolicy(t)
	for _, transientCode := range []string{"OperationDenied.DBInstanceStatus", "ConcurrentLimit"} {
		t.Run(transientCode, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "DescribeDBInstanceEncryptionKey", r.Form.Get("Action"))
				if atomic.AddInt32(&calls, 1) == 1 {
					writeRdsError(t, w, http.StatusForbidden, transientCode)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]interface{}{"EncryptionKeyList": []interface{}{}}); err != nil {
					t.Error(err)
				}
			})
			service := &RdsService{client}
			_, err := service.DescribeDBInstanceEncryptionKeyWithContext(context.Background(), "rm-test", 10*time.Second)
			assert.NoError(t, err)
			assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
		})
	}
}

func TestUnitAliCloudDBInstanceTDEDescribeRetryBudgets(t *testing.T) {
	fastRdsReadRetryPolicy(t)
	for _, tc := range []struct {
		name      string
		errorCode string
		wantCalls int32
	}{
		{name: "generic 500 is bounded", errorCode: "InternalError", wantCalls: 3},
		{name: "infrastructure failure is bounded", errorCode: "ServiceUnavailable", wantCalls: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var describeCalls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceAttribute":
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
						map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running"},
					}}}); err != nil {
						t.Error(err)
					}
				case "DescribeDBInstanceTDE":
					atomic.AddInt32(&describeCalls, 1)
					writeRdsError(t, w, 500, tc.errorCode)
				default:
					t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			service := &RdsService{client}
			_, err := service.DescribeRdsTDEInfoWithContext(context.Background(), "rm-test", time.Minute)
			assert.Error(t, err)
			assert.Equal(t, tc.wantCalls, atomic.LoadInt32(&describeCalls), "TDE read retry count must stop at the DefaultReadPolicy limit")
		})
	}
}

func TestUnitAliCloudDBInstanceTDEReadCancellationStopsRetries(t *testing.T) {
	t.Run("TDE info", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		var describeCalls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "DescribeDBInstanceAttribute":
				if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running"}}}}); err != nil {
					t.Error(err)
				}
			case "DescribeDBInstanceTDE":
				if atomic.AddInt32(&describeCalls, 1) > 1 {
					t.Error("cancellation after the first transient response must stop later reads")
					return
				}
				writeRdsError(t, w, http.StatusForbidden, "OperationDenied.DBInstanceStatus")
				cancel()
			}
		})
		service := &RdsService{client}
		start := time.Now()
		_, err := service.DescribeRdsTDEInfoWithContext(ctx, "rm-test", time.Minute)
		assert.Error(t, err)
		assert.Equal(t, int32(1), atomic.LoadInt32(&describeCalls))
		assert.Less(t, time.Since(start), 2*time.Second)
	})

	t.Run("encryption key", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		var calls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if atomic.AddInt32(&calls, 1) > 1 {
				t.Error("cancellation after the first transient response must stop later key reads")
				return
			}
			writeRdsError(t, w, http.StatusInternalServerError, "InternalError")
			cancel()
		})
		service := &RdsService{client}
		start := time.Now()
		_, err := service.DescribeDBInstanceEncryptionKeyWithContext(ctx, "rm-test", time.Minute)
		assert.Error(t, err)
		assert.Equal(t, int32(1), atomic.LoadInt32(&calls))
		assert.Less(t, time.Since(start), 2*time.Second)
	})
}

func TestUnitAliCloudDBInstanceTDEDatabaseStatusMatchesExactDatabaseIdentity(t *testing.T) {
	tests := []struct {
		name          string
		target        string
		rows          []interface{}
		expected      string
		expectedError string
	}{
		{
			name:   "enable does not accept leading uppercase variant",
			target: "proddb",
			rows: []interface{}{
				map[string]interface{}{"DBName": "ProdDB", "TDEStatus": "Enabled"},
				map[string]interface{}{"DBName": "proddb", "TDEStatus": "Disabled"},
			},
			expected: "Disabled",
		},
		{
			name:   "disable does not accept leading lowercase variant",
			target: "ProdDB",
			rows: []interface{}{
				map[string]interface{}{"DBName": "proddb", "TDEStatus": "Disabled"},
				map[string]interface{}{"DBName": "ProdDB", "TDEStatus": "Enabled"},
			},
			expected: "Enabled",
		},
		{
			name:   "case only lookup requires identity disambiguation",
			target: "PRODDB",
			rows: []interface{}{
				map[string]interface{}{"DBName": "ProdDB", "TDEStatus": "Enabled"},
			},
			expectedError: "case-variant names without an exact match",
		},
		{
			name:   "multiple variants without exact match require identity disambiguation",
			target: "proddb",
			rows: []interface{}{
				map[string]interface{}{"DBName": "ProdDB", "TDEStatus": "Enabled"},
				map[string]interface{}{"DBName": "PRODDB", "TDEStatus": "Disabled"},
			},
			expectedError: "case-variant names without an exact match",
		},
		{
			name:   "different database remains missing",
			target: "proddb2",
			rows: []interface{}{
				map[string]interface{}{"DBName": "ProdDB", "TDEStatus": "Enabled"},
			},
			expected: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			response := map[string]interface{}{"Databases": map[string]interface{}{"Database": tc.rows}}
			status, err := tdeDatabaseStatus(response, tc.target)
			if tc.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.expectedError)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, status)
		})
	}
}

func TestUnitAliCloudDBInstanceTDEWaitRejectsCaseVariantWithoutExactMatch(t *testing.T) {
	fastTDEPolling(t)
	for _, expectedStatus := range []string{"Enabled", "Disabled"} {
		t.Run(expectedStatus, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
			d.SetId("rm-test")
			response := map[string]interface{}{"Databases": map[string]interface{}{"Database": []interface{}{
				map[string]interface{}{"DBName": "ProdDB", "TDEStatus": "Enabled"},
			}}}
			reader := &fakeTDEInfoReader{responses: []map[string]interface{}{response, response}}
			err := waitForTDEDatabaseStatus(context.Background(), d, reader, "proddb", expectedStatus, time.Now().Add(time.Minute))
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "case-variant names without an exact match")
			assert.Len(t, reader.budgets, 2)
		})
	}
}

func TestUnitAliCloudDBInstanceTDEWaitRetriesShapeAnomalyWithinBudget(t *testing.T) {
	fastTDEPolling(t)
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
	d.SetId("rm-test")
	// The first describe returns a body that carries no per-database TDE
	// status at all; the wait must treat it as a transitional observation and
	// retry instead of aborting, then converge on the second read.
	reader := &fakeTDEInfoReader{responses: []map[string]interface{}{
		{"TDEStatus": "Enabled"},
		{"Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1", "TDEStatus": "Disabled"}}}},
	}}
	err := waitForTDEDatabaseStatus(context.Background(), d, reader, "db1", "Disabled", time.Now().Add(time.Minute))
	assert.NoError(t, err)
	assert.Len(t, reader.budgets, 2)
}

func TestUnitAliCloudDBInstanceTDEWaitRejectsPersistentShapeAnomaly(t *testing.T) {
	fastTDEPolling(t)
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
	d.SetId("rm-test")
	reader := &fakeTDEInfoReader{responses: []map[string]interface{}{
		{"TDEStatus": "Enabled"},
		{"TDEStatus": "Enabled"},
		{"Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1", "TDEStatus": "Disabled"}}}},
	}}
	err := waitForTDEDatabaseStatus(context.Background(), d, reader, "db1", "Disabled", time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "missing Databases")
	assert.Len(t, reader.budgets, 2)
}

func TestUnitAliCloudDBInstanceTDEWaitRetriesTransitionalStatusWithinBudget(t *testing.T) {
	fastTDEPolling(t)
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
	d.SetId("rm-test")
	// The database row first reports the opposite status while the modify is
	// still settling; the wait polls within the budget until it converges.
	reader := &fakeTDEInfoReader{responses: []map[string]interface{}{
		{"Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1", "TDEStatus": "Enabled"}}}},
		{"Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1", "TDEStatus": "Disabled"}}}},
	}}
	err := waitForTDEDatabaseStatus(context.Background(), d, reader, "db1", "Disabled", time.Now().Add(time.Minute))
	assert.NoError(t, err)
	assert.Len(t, reader.budgets, 2)
}

func TestUnitAliCloudDBInstanceTDEWaitReportsBudgetExhaustionWithoutFinalRead(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
	d.SetId("rm-test")
	reader := &fakeTDEInfoReader{}
	err := waitForTDEDatabaseStatus(context.Background(), d, reader, "db1", "Disabled", time.Now().Add(-time.Second))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.Empty(t, reader.budgets)
}

func TestUnitAliCloudDBInstanceTDEDatabaseMissingRowConvergence(t *testing.T) {
	fastTDEPolling(t)
	t.Run("disable converges when the row is absent", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
		d.SetId("rm-test")
		reader := &fakeTDEInfoReader{responses: []map[string]interface{}{
			{"Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "other", "TDEStatus": "Enabled"}}}},
		}}
		err := waitForTDEDatabaseStatus(context.Background(), d, reader, "db1", "Disabled", time.Now().Add(time.Minute))
		assert.NoError(t, err)
		assert.Len(t, reader.budgets, 1)
	})

	t.Run("enable keeps waiting when the row is absent", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
		d.SetId("rm-test")
		reader := &fakeTDEInfoReader{responses: []map[string]interface{}{
			{"Databases": map[string]interface{}{"Database": []interface{}{}}},
			{"Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1", "TDEStatus": "Enabled"}}}},
		}}
		err := waitForTDEDatabaseStatus(context.Background(), d, reader, "db1", "Enabled", time.Now().Add(time.Minute))
		assert.NoError(t, err)
		assert.Len(t, reader.budgets, 2)
	})
}

func TestUnitAliCloudDBInstanceTDEDatabaseWaitRejectsInvalidNames(t *testing.T) {
	fastTDEPolling(t)
	for _, expectedStatus := range []string{"Enabled", "Disabled"} {
		for _, tc := range []struct {
			name  string
			value interface{}
		}{
			{name: "missing", value: nil},
			{name: "null", value: nil},
			{name: "empty", value: ""},
			{name: "wrong type", value: 123},
		} {
			t.Run(expectedStatus+"/"+tc.name, func(t *testing.T) {
				d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, nil)
				d.SetId("rm-test")
				row := map[string]interface{}{"TDEStatus": "Enabled"}
				if tc.value != nil {
					row["DBName"] = tc.value
				}
				reader := &fakeTDEInfoReader{responses: []map[string]interface{}{
					{"Databases": map[string]interface{}{"Database": []interface{}{row}}},
					{"Databases": map[string]interface{}{"Database": []interface{}{row}}},
				}}
				err := waitForTDEDatabaseStatus(context.Background(), d, reader, "db1", expectedStatus, time.Now().Add(time.Minute))
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "DBName")
				assert.Len(t, reader.budgets, 2)
			})
		}
	}
}

func TestUnitAliCloudDBInstanceEncryptionKeyPersistentUnknownFailsWithoutWrite(t *testing.T) {
	fastRdsReadRetryPolicy(t)
	var keyReads int32
	var modifyCalls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceEncryptionKey":
			atomic.AddInt32(&keyReads, 1)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Description": "keyNotAvail"}); err != nil {
				t.Error(err)
			}
		case "ModifyDBInstanceTDE":
			atomic.AddInt32(&modifyCalls, 1)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	res := resourceAliCloudDBInstance()
	prior := &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
		"engine": "PostgreSQL", "tde_status": "Enabled", "role_arn": "acs:ram::1234567890123456:role/tde-test",
	}}
	diff := &terraform.InstanceDiff{
		Attributes: map[string]*terraform.ResourceAttrDiff{
			"tde_encryption_key": {Old: "", New: "key-b"},
		},
		RawConfig: cty.ObjectVal(map[string]cty.Value{
			"engine":             cty.StringVal("PostgreSQL"),
			"tde_status":         cty.StringVal("Enabled"),
			"tde_encryption_key": cty.StringVal("key-b"),
		}),
	}
	state, diags := res.Apply(context.Background(), prior, diff, client)
	require.True(t, diags.HasError(), "state=%v diagnostics=%v", state, diags)
	assert.Contains(t, fmt.Sprint(diags), "remained incomplete")
	assert.Equal(t, int32(2), atomic.LoadInt32(&keyReads))
	assert.Zero(t, atomic.LoadInt32(&modifyCalls))
}

func TestUnitAliCloudDBInstanceTDEUpdateRequestCompatibility(t *testing.T) {
	fastTDEPolling(t)
	for _, tc := range []struct {
		name                 string
		prior                map[string]string
		attribute            string
		oldValue             string
		newValue             string
		remoteTDEKey         string
		incompleteKeyReads   int
		missingTDEEntryReads int
		statusChanged        bool
		assertNoKeyRead      bool
		raw                  cty.Value
		expected             map[string]string
		absentKeys           []string
	}{
		{
			name: "postgresql rotation sends explicit rotate intent",
			prior: map[string]string{
				"engine":             "PostgreSQL",
				"tde_status":         "Enabled",
				"tde_encryption_key": "key-a",
				"role_arn":           "acs:ram::1234567890123456:role/tde-test",
			},
			attribute:          "tde_encryption_key",
			oldValue:           "key-a",
			newValue:           "key-b",
			remoteTDEKey:       "key-a",
			incompleteKeyReads: 1,
			raw: cty.ObjectVal(map[string]cty.Value{
				"engine":             cty.StringVal("PostgreSQL"),
				"tde_status":         cty.StringVal("Enabled"),
				"tde_encryption_key": cty.StringVal("key-b"),
			}),
			expected: map[string]string{
				"Action":        "ModifyDBInstanceTDE",
				"TDEStatus":     "Enabled",
				"EncryptionKey": "key-b",
				"IsRotate":      "true",
				"RoleARN":       "acs:ram::1234567890123456:role/tde-test",
			},
		},
		{
			name: "postgresql import rotation uses the remote TDE key",
			prior: map[string]string{
				"engine":     "PostgreSQL",
				"tde_status": "Enabled",
				"role_arn":   "acs:ram::1234567890123456:role/tde-test",
			},
			attribute:            "tde_encryption_key",
			oldValue:             "",
			newValue:             "key-b",
			remoteTDEKey:         "key-a",
			missingTDEEntryReads: 1,
			raw: cty.ObjectVal(map[string]cty.Value{
				"engine":             cty.StringVal("PostgreSQL"),
				"tde_status":         cty.StringVal("Enabled"),
				"tde_encryption_key": cty.StringVal("key-b"),
			}),
			expected: map[string]string{
				"Action":        "ModifyDBInstanceTDE",
				"TDEStatus":     "Enabled",
				"EncryptionKey": "key-b",
				"IsRotate":      "true",
				"RoleARN":       "acs:ram::1234567890123456:role/tde-test",
			},
		},
		{
			name: "postgresql key assignment proceeds without rotate when no remote key exists",
			prior: map[string]string{
				"engine":     "PostgreSQL",
				"tde_status": "Enabled",
				"role_arn":   "acs:ram::1234567890123456:role/tde-test",
			},
			attribute:    "tde_encryption_key",
			oldValue:     "",
			newValue:     "key-b",
			remoteTDEKey: "",
			raw: cty.ObjectVal(map[string]cty.Value{
				"engine":             cty.StringVal("PostgreSQL"),
				"tde_status":         cty.StringVal("Enabled"),
				"tde_encryption_key": cty.StringVal("key-b"),
			}),
			expected: map[string]string{
				"Action":        "ModifyDBInstanceTDE",
				"TDEStatus":     "Enabled",
				"EncryptionKey": "key-b",
				"RoleARN":       "acs:ram::1234567890123456:role/tde-test",
			},
			absentKeys: []string{"IsRotate"},
		},
		{
			name: "postgresql rotation derives the default role within the update",
			prior: map[string]string{
				"engine":             "PostgreSQL",
				"tde_status":         "Enabled",
				"tde_encryption_key": "key-a",
			},
			attribute:    "tde_encryption_key",
			oldValue:     "key-a",
			newValue:     "key-b",
			remoteTDEKey: "key-a",
			raw: cty.ObjectVal(map[string]cty.Value{
				"engine":             cty.StringVal("PostgreSQL"),
				"tde_status":         cty.StringVal("Enabled"),
				"tde_encryption_key": cty.StringVal("key-b"),
			}),
			expected: map[string]string{
				"Action":        "ModifyDBInstanceTDE",
				"TDEStatus":     "Enabled",
				"EncryptionKey": "key-b",
				"IsRotate":      "true",
				"RoleARN":       "acs:ram::1234567890123456:role/aliyunrdsinstanceencryptiondefaultrole",
			},
		},
		{
			name: "postgresql initial enable does not wait for an old TDE key",
			prior: map[string]string{
				"engine":     "PostgreSQL",
				"tde_status": "Disabled",
				"role_arn":   "acs:ram::1234567890123456:role/tde-test",
			},
			attribute:       "tde_encryption_key",
			oldValue:        "",
			newValue:        "key-b",
			statusChanged:   true,
			assertNoKeyRead: true,
			raw: cty.ObjectVal(map[string]cty.Value{
				"engine":             cty.StringVal("PostgreSQL"),
				"tde_status":         cty.StringVal("Enabled"),
				"tde_encryption_key": cty.StringVal("key-b"),
			}),
			expected: map[string]string{
				"Action":        "ModifyDBInstanceTDE",
				"TDEStatus":     "Enabled",
				"EncryptionKey": "key-b",
				"RoleARN":       "acs:ram::1234567890123456:role/tde-test",
			},
			absentKeys: []string{"IsRotate"},
		},
		{
			name: "postgresql reenable with legacy local key does not rotate",
			prior: map[string]string{
				"engine":             "PostgreSQL",
				"tde_status":         "Disabled",
				"tde_encryption_key": "key-a",
				"role_arn":           "acs:ram::1234567890123456:role/tde-test",
			},
			attribute:       "tde_encryption_key",
			oldValue:        "key-a",
			newValue:        "key-b",
			statusChanged:   true,
			assertNoKeyRead: true,
			raw: cty.ObjectVal(map[string]cty.Value{
				"engine":             cty.StringVal("PostgreSQL"),
				"tde_status":         cty.StringVal("Enabled"),
				"tde_encryption_key": cty.StringVal("key-b"),
			}),
			expected: map[string]string{
				"Action":        "ModifyDBInstanceTDE",
				"TDEStatus":     "Enabled",
				"EncryptionKey": "key-b",
				"RoleARN":       "acs:ram::1234567890123456:role/tde-test",
			},
			absentKeys: []string{"IsRotate"},
		},
		{
			name: "mysql initial enable sends custom key and role",
			prior: map[string]string{
				"engine":     "MySQL",
				"tde_status": "Disabled",
				"role_arn":   "acs:ram::1234567890123456:role/tde-test",
			},
			attribute:       "tde_encryption_key",
			oldValue:        "",
			newValue:        "key-b",
			statusChanged:   true,
			assertNoKeyRead: true,
			raw: cty.ObjectVal(map[string]cty.Value{
				"engine":             cty.StringVal("MySQL"),
				"tde_status":         cty.StringVal("Enabled"),
				"tde_encryption_key": cty.StringVal("key-b"),
			}),
			expected: map[string]string{
				"Action":        "ModifyDBInstanceTDE",
				"TDEStatus":     "Enabled",
				"EncryptionKey": "key-b",
				"RoleARN":       "acs:ram::1234567890123456:role/tde-test",
			},
			absentKeys: []string{"IsRotate"},
		},
		{
			name: "sql server managed certificate omits all certificate fields",
			prior: map[string]string{
				"engine":      "SQLServer",
				"tde_db_name": "",
			},
			attribute: "tde_db_name",
			oldValue:  "",
			newValue:  "db1",
			raw: cty.ObjectVal(map[string]cty.Value{
				"engine":      cty.StringVal("SQLServer"),
				"tde_db_name": cty.StringVal("db1"),
			}),
			expected: map[string]string{
				"Action":    "ModifyDBInstanceTDE",
				"TDEStatus": "Enabled",
				"DBName":    "db1",
			},
			absentKeys: []string{"Certificate", "PrivateKey", "PassWord", "EncryptionKey", "IsRotate"},
		},
		{
			name: "sql server complete customer certificate reaches the API",
			prior: map[string]string{
				"engine":          "SQLServer",
				"tde_db_name":     "",
				"tde_certificate": "certificate-for-test",
				"tde_private_key": "private-key-for-test",
				"tde_password":    "password-for-test",
			},
			attribute: "tde_db_name",
			oldValue:  "",
			newValue:  "db1",
			raw: cty.ObjectVal(map[string]cty.Value{
				"engine":          cty.StringVal("SQLServer"),
				"tde_db_name":     cty.StringVal("db1"),
				"tde_certificate": cty.StringVal("certificate-for-test"),
				"tde_private_key": cty.StringVal("private-key-for-test"),
				"tde_password":    cty.StringVal("password-for-test"),
			}),
			expected: map[string]string{
				"Action":      "ModifyDBInstanceTDE",
				"TDEStatus":   "Enabled",
				"DBName":      "db1",
				"Certificate": "certificate-for-test",
				"PrivateKey":  "private-key-for-test",
				"PassWord":    "password-for-test",
			},
			absentKeys: []string{"EncryptionKey", "IsRotate"},
		},
		{
			name: "sql server partial customer certificate expansion reaches the API",
			prior: map[string]string{
				"engine":          "SQLServer",
				"tde_db_name":     "db1",
				"tde_certificate": "certificate-only-for-test",
			},
			attribute: "tde_db_name",
			oldValue:  "db1",
			newValue:  "db1,db2",
			raw: cty.ObjectVal(map[string]cty.Value{
				"engine":          cty.StringVal("SQLServer"),
				"tde_db_name":     cty.StringVal("db1,db2"),
				"tde_certificate": cty.StringVal("certificate-only-for-test"),
			}),
			expected: map[string]string{
				"Action":      "ModifyDBInstanceTDE",
				"TDEStatus":   "Enabled",
				"DBName":      "db2",
				"Certificate": "certificate-only-for-test",
			},
			absentKeys: []string{"PrivateKey", "PassWord", "EncryptionKey", "IsRotate"},
		},
		{
			name: "sql server legacy partial certificate does not block disable-only update",
			prior: map[string]string{
				"engine":          "SQLServer",
				"tde_db_name":     "db1,db2",
				"tde_certificate": "legacy-certificate",
				"tde_password":    "legacy-password",
			},
			attribute: "tde_db_name",
			oldValue:  "db1,db2",
			newValue:  "db2",
			raw: cty.ObjectVal(map[string]cty.Value{
				"engine":          cty.StringVal("SQLServer"),
				"tde_db_name":     cty.StringVal("db2"),
				"tde_certificate": cty.StringVal("legacy-certificate"),
				"tde_password":    cty.StringVal("legacy-password"),
			}),
			expected: map[string]string{
				"Action":    "ModifyDBInstanceTDE",
				"TDEStatus": "Disabled",
				"DBName":    "db1",
			},
			absentKeys: []string{"Certificate", "PrivateKey", "PassWord", "EncryptionKey", "IsRotate"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got map[string][]string
			keyReads := 0
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				action := r.Form.Get("Action")
				if action == "DescribeDBInstanceEncryptionKey" {
					keyReads++
					if tc.assertNoKeyRead {
						writeRdsError(t, w, http.StatusForbidden, "NoActiveBYOK")
						return
					}
					w.Header().Set("Content-Type", "application/json")
					if keyReads <= tc.incompleteKeyReads {
						if err := json.NewEncoder(w).Encode(map[string]interface{}{"Description": "keyNotAvail"}); err != nil {
							t.Error(err)
						}
						return
					}
					if keyReads <= tc.incompleteKeyReads+tc.missingTDEEntryReads {
						if err := json.NewEncoder(w).Encode(map[string]interface{}{"EncryptionKeyList": []interface{}{map[string]interface{}{"UsedBy": "DiskEncryption", "EncryptionKey": "key-disk"}}}); err != nil {
							t.Error(err)
						}
						return
					}
					items := []interface{}{}
					if tc.remoteTDEKey != "" {
						items = append(items, map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": tc.remoteTDEKey})
					}
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"EncryptionKey": "key-disk-unrelated", "EncryptionKeyList": items}); err != nil {
						t.Error(err)
					}
					return
				}
				if action == "DescribeKey" {
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"KeyMetadata": map[string]interface{}{"Creator": "1234567890123456"}}); err != nil {
						t.Error(err)
					}
					return
				}
				if action != "ModifyDBInstanceTDE" {
					t.Errorf("unexpected action before the TDE request: %s", action)
				}
				got = r.Form
				writeRdsHTTP400Error(t, w, "MockStopAfterTDE", "stop after capturing the serialized TDE request")
			})
			res := resourceAliCloudDBInstance()
			prior := &terraform.InstanceState{ID: "rm-test", Attributes: tc.prior}
			diff := &terraform.InstanceDiff{
				Attributes: map[string]*terraform.ResourceAttrDiff{
					tc.attribute: {Old: tc.oldValue, New: tc.newValue},
				},
				RawConfig: tc.raw,
			}
			if tc.statusChanged {
				diff.Attributes["tde_status"] = &terraform.ResourceAttrDiff{Old: "Disabled", New: "Enabled"}
			}
			state, diags := res.Apply(context.Background(), prior, diff, client)
			require.True(t, diags.HasError(), "state=%v diagnostics=%v", state, diags)
			assert.Contains(t, fmt.Sprint(diags), "MockStopAfterTDE")
			require.NotNil(t, got, "the real Update path must reach ModifyDBInstanceTDE")
			if tc.assertNoKeyRead {
				assert.Zero(t, keyReads, "initial enable must not perform an old-key pre-read")
			}
			for key, expected := range tc.expected {
				value := ""
				if values := got[key]; len(values) > 0 {
					value = values[0]
				}
				assert.Equal(t, expected, value, key)
			}
			for _, key := range tc.absentKeys {
				assert.NotContains(t, got, key)
			}
		})
	}
}

func TestUnitAliCloudDBInstanceSQLServerDisableWithEmptyDatabasesConfirmsRemoteStatus(t *testing.T) {
	fastTDEPolling(t)
	for _, tc := range []struct {
		name         string
		remoteStatus string
		remoteRows   []interface{}
		wantError    string
	}{
		{name: "remote disabled allows no-op", remoteStatus: "Disabled"},
		{name: "remote enabled fails without write", remoteStatus: "Enabled", remoteRows: []interface{}{}, wantError: "no managed database write was available"},
		{name: "remote disabled with external enabled fails without write", remoteStatus: "Disabled", remoteRows: []interface{}{map[string]interface{}{"DBName": "external", "TDEStatus": "Enabled"}}, wantError: "external"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var modifyCalls int32
			var tdeReads int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				action := r.Form.Get("Action")
				if action == "ModifyDBInstanceTDE" {
					atomic.AddInt32(&modifyCalls, 1)
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
						t.Error(err)
					}
					return
				}
				if action == "DescribeDBInstanceTDE" {
					atomic.AddInt32(&tdeReads, 1)
					payload := map[string]interface{}{"TDEStatus": tc.remoteStatus}
					if tc.remoteRows != nil {
						payload["Databases"] = map[string]interface{}{"Database": tc.remoteRows}
					}
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(payload); err != nil {
						t.Error(err)
					}
					return
				}
				var payload map[string]interface{}
				var ok bool
				if action == "DescribeDBInstanceIPArrayList" {
					payload, ok = map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
						map[string]interface{}{"DBInstanceIPArrayName": "default", "SecurityIPList": "10.0.0.1"},
					}}}, true
				} else {
					payload, ok = dbInstanceReadStubPayload(action)
				}
				if !ok {
					t.Errorf("unexpected RDS action: %s", action)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if action == "DescribeDBInstanceAttribute" {
					attribute := payload["Items"].(map[string]interface{})["DBInstanceAttribute"].([]interface{})[0].(map[string]interface{})
					attribute["Engine"] = "SQLServer"
					attribute["EngineVersion"] = "2019"
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(payload); err != nil {
					t.Error(err)
				}
			})
			res := resourceAliCloudDBInstance()
			prior := &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
				"engine": "SQLServer", "instance_charge_type": "Postpaid", "tde_status": "Enabled", "tde_db_name": "",
			}}
			diff := &terraform.InstanceDiff{
				Attributes: map[string]*terraform.ResourceAttrDiff{
					"tde_status": {Old: "Enabled", New: "Disabled"},
				},
				RawConfig: cty.ObjectVal(map[string]cty.Value{
					"engine":      cty.StringVal("SQLServer"),
					"tde_status":  cty.StringVal("Disabled"),
					"tde_db_name": cty.StringVal(""),
				}),
			}
			state, diags := res.Apply(context.Background(), prior, diff, client)
			if tc.wantError != "" {
				require.True(t, diags.HasError(), "state=%v diagnostics=%v", state, diags)
				assert.Contains(t, fmt.Sprint(diags), tc.wantError)
			} else {
				require.False(t, diags.HasError(), "state=%v diagnostics=%v", state, diags)
			}
			assert.Zero(t, atomic.LoadInt32(&modifyCalls))
			expectedReads := int32(1)
			if tc.wantError == "" {
				expectedReads = 2
			}
			assert.Equal(t, expectedReads, atomic.LoadInt32(&tdeReads))
		})
	}
}

func TestUnitAliCloudDBInstanceSQLServerRejectsInvalidStatusDatabaseCombinations(t *testing.T) {
	for _, tc := range []struct {
		name           string
		priorStatus    string
		priorDBName    string
		targetStatus   string
		targetDBName   string
		changeDatabase bool
		expectedError  string
	}{
		{name: "empty enable", priorStatus: "Disabled", targetStatus: "Enabled", expectedError: "tde_db_name must contain at least one database name"},
		{name: "disable with retained database name", priorStatus: "Enabled", priorDBName: "db1", targetStatus: "Disabled", targetDBName: "db1", expectedError: "tde_db_name must be removed when disabling SQL Server TDE"},
		{name: "clear with explicit enabled status", priorStatus: "Enabled", priorDBName: "db1", targetStatus: "Enabled", changeDatabase: true, expectedError: "tde_db_name must contain at least one database name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				t.Errorf("invalid SQL Server status/database combination must be rejected before API calls, got %s", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
			})
			res := resourceAliCloudDBInstance()
			prior := &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
				"engine": "SQLServer", "instance_charge_type": "Postpaid", "tde_status": tc.priorStatus, "tde_db_name": tc.priorDBName,
			}}
			attributes := map[string]*terraform.ResourceAttrDiff{
				"tde_status": {Old: tc.priorStatus, New: tc.targetStatus},
			}
			if tc.changeDatabase {
				attributes["tde_db_name"] = &terraform.ResourceAttrDiff{Old: tc.priorDBName, New: tc.targetDBName}
			}
			rawConfig := map[string]cty.Value{
				"engine": cty.StringVal("SQLServer"), "instance_charge_type": cty.StringVal("Postpaid"),
				"tde_db_name": cty.StringVal(tc.targetDBName),
			}
			rawConfig["tde_status"] = cty.StringVal(tc.targetStatus)
			diff := &terraform.InstanceDiff{
				Attributes: attributes,
				RawConfig:  cty.ObjectVal(rawConfig),
			}
			state, diags := res.Apply(context.Background(), prior, diff, client)
			require.True(t, diags.HasError(), "state=%v diagnostics=%v", state, diags)
			assert.Contains(t, fmt.Sprint(diags), tc.expectedError)
			assert.Equal(t, int32(0), atomic.LoadInt32(&calls))
		})
	}
	assert.NoError(t, validateSQLServerTDEStatus("SQLServer", "Disabled", "", true, true))
	assert.NoError(t, validateSQLServerTDEStatus("SQLServer", "Enabled", "", true, false))
	assert.NoError(t, validateSQLServerTDEStatus("SQLServer", "Disabled", ", ,", false, true), "separator-only names retain the base plan behavior")
}

func TestUnitAliCloudDBInstanceCreateTimeout(t *testing.T) {
	timeouts := resourceAliCloudDBInstance().Timeouts
	require.NotNil(t, timeouts)
	assert.Equal(t, 90*time.Minute, *timeouts.Create)
}

func TestUnitAliCloudDBInstanceSQLServerSeparatorOnlyDiffSuppression(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{"engine": "SQLServer"})
	suppress := resourceAliCloudDBInstance().Schema["tde_db_name"].DiffSuppressFunc
	assert.True(t, suppress("tde_db_name", "", ", ,", d))
	assert.False(t, suppress("tde_db_name", ", ,", "", d), "empty or unknown new values must not be suppressed")
	assert.False(t, suppress("tde_db_name", "db1", "", d))
	assert.False(t, suppress("tde_db_name", "", "db1", d))
	d = schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{"engine": "MySQL"})
	assert.False(t, suppress("tde_db_name", "", ", ,", d))
}

// SDK legacy ResourceConfig recognizes this literal as an unknown value, not an ordinary string.
const dbInstanceUnitUnknownVariableValue = "74D93920-ED26-11E3-AC10-0800200C9A66"

func TestUnitAliCloudDBInstanceSQLServerUnknownEncryptionKeyDefersValidation(t *testing.T) {
	fastTDEPolling(t)
	for _, tc := range []struct {
		name        string
		resolvedKey string
	}{
		{name: "unknown resolves to managed empty key", resolvedKey: ""},
		{name: "unknown resolves to legacy nonempty key", resolvedKey: "key-custom"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var planCalls int32
			var requests []url.Values
			tdeRead := false
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&planCalls, 1)
				action := r.Form.Get("Action")
				w.Header().Set("Content-Type", "application/json")
				switch action {
				case "ModifyDBInstanceTDE":
					requests = append(requests, r.Form)
					if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
						t.Error(err)
					}
				case "DescribeDBInstanceAttribute":
					if tdeRead {
						writeRdsHTTP400Error(t, w, "MockStopAfterTDE", "stop after the resolved key update")
						return
					}
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
						map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running"},
					}}}); err != nil {
						t.Error(err)
					}
				case "DescribeDBInstanceTDE":
					tdeRead = true
					if err := json.NewEncoder(w).Encode(map[string]interface{}{
						"TDEStatus": "Enabled",
						"Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1", "TDEStatus": "Enabled"}}},
					}); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected action: %s", action)
					writeRdsHTTP400Error(t, w, "UnexpectedAction", "unexpected action")
				}
			})
			res := resourceAliCloudDBInstance()
			prior := &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
				"engine": "SQLServer", "instance_charge_type": "Postpaid", "tde_status": "Disabled", "tde_db_name": "db1",
			}}
			prior.RawConfig = cty.ObjectVal(map[string]cty.Value{
				"engine": cty.StringVal("SQLServer"), "instance_charge_type": cty.StringVal("Postpaid"),
				"tde_status": cty.StringVal("Enabled"), "tde_db_name": cty.StringVal("db1"),
				"tde_encryption_key": cty.UnknownVal(cty.String),
			})
			unknownConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
				"engine": "SQLServer", "instance_charge_type": "Postpaid",
				"tde_status": "Enabled", "tde_db_name": "db1", "tde_encryption_key": dbInstanceUnitUnknownVariableValue,
			})
			planned, err := res.Diff(context.Background(), prior, unknownConfig, client)
			require.NoError(t, err)
			require.NotNil(t, planned)
			assert.Equal(t, int32(0), atomic.LoadInt32(&planCalls))
			assert.Empty(t, requests)

			resolvedDiff := &terraform.InstanceDiff{
				Attributes: map[string]*terraform.ResourceAttrDiff{
					"tde_status":         {Old: "Disabled", New: "Enabled"},
					"tde_encryption_key": {Old: "", New: tc.resolvedKey},
				},
				RawConfig: cty.ObjectVal(map[string]cty.Value{
					"engine": cty.StringVal("SQLServer"), "instance_charge_type": cty.StringVal("Postpaid"),
					"tde_status": cty.StringVal("Enabled"), "tde_db_name": cty.StringVal("db1"),
					"tde_encryption_key": cty.StringVal(tc.resolvedKey),
				}),
			}
			state, diags := res.Apply(context.Background(), prior, resolvedDiff, client)
			require.True(t, diags.HasError(), "state=%v diagnostics=%v", state, diags)
			assert.Contains(t, fmt.Sprint(diags), "MockStopAfterTDE")
			require.Len(t, requests, 1)
			assert.Equal(t, "db1", requests[0].Get("DBName"))
			assert.NotContains(t, requests[0], "EncryptionKey")
		})
	}
}

func TestUnitAliCloudDBInstanceSQLServerUnknownDatabaseNameDefersValidation(t *testing.T) {
	var planCalls int32
	var requests []url.Values
	tdeRead := false
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&planCalls, 1)
		action := r.Form.Get("Action")
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "ModifyDBInstanceTDE":
			requests = append(requests, r.Form)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceAttribute":
			if tdeRead {
				writeRdsHTTP400Error(t, w, "MockStopAfterTDE", "stop after the resolved database-scoped update")
				return
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
				map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running"},
			}}}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceTDE":
			tdeRead = true
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"TDEStatus": "Enabled",
				"Databases": map[string]interface{}{"Database": []interface{}{map[string]interface{}{"DBName": "db1", "TDEStatus": "Enabled"}}},
			}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected action: %s", action)
			writeRdsHTTP400Error(t, w, "UnexpectedAction", "unexpected action")
		}
	})
	res := resourceAliCloudDBInstance()
	prior := &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
		"engine": "SQLServer", "instance_charge_type": "Postpaid", "tde_status": "Disabled", "tde_db_name": "",
	}}
	prior.RawConfig = cty.ObjectVal(map[string]cty.Value{
		"engine": cty.StringVal("SQLServer"), "instance_charge_type": cty.StringVal("Postpaid"),
		"tde_status": cty.StringVal("Enabled"), "tde_db_name": cty.UnknownVal(cty.String),
	})
	unknownConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
		"engine": "SQLServer", "instance_charge_type": "Postpaid",
		"tde_status": "Enabled", "tde_db_name": dbInstanceUnitUnknownVariableValue,
	})
	planned, err := res.Diff(context.Background(), prior, unknownConfig, client)
	require.NoError(t, err)
	require.NotNil(t, planned)
	nameDiff, ok := planned.Attributes["tde_db_name"]
	require.True(t, ok, "unknown database names must retain their planned attribute")
	assert.True(t, nameDiff.NewComputed, "unknown database names must retain NewComputed instead of being suppressed as empty")
	assert.Equal(t, int32(0), atomic.LoadInt32(&planCalls))
	assert.Empty(t, requests)

	resolvedDiff := &terraform.InstanceDiff{
		Attributes: map[string]*terraform.ResourceAttrDiff{
			"tde_status":  {Old: "Disabled", New: "Enabled"},
			"tde_db_name": {Old: "", New: "db1"},
		},
		RawConfig: cty.ObjectVal(map[string]cty.Value{
			"engine": cty.StringVal("SQLServer"), "instance_charge_type": cty.StringVal("Postpaid"),
			"tde_status": cty.StringVal("Enabled"), "tde_db_name": cty.StringVal("db1"),
		}),
	}
	state, diags := res.Apply(context.Background(), prior, resolvedDiff, client)
	require.True(t, diags.HasError(), "state=%v diagnostics=%v", state, diags)
	assert.Contains(t, fmt.Sprint(diags), "MockStopAfterTDE")
	require.Len(t, requests, 1)
	assert.Equal(t, "db1", requests[0].Get("DBName"))
	assert.Equal(t, "Enabled", requests[0].Get("TDEStatus"))
}

func TestUnitAliCloudDBInstanceSQLServerExplicitTDEStatusUsesDatabaseRequests(t *testing.T) {
	fastTDEPolling(t)
	for _, tc := range []struct {
		name           string
		priorStatus    string
		priorDBName    string
		targetStatus   string
		targetDBName   string
		changeDatabase bool
	}{
		{name: "enable and assign database", priorStatus: "Disabled", targetStatus: "Enabled", targetDBName: "db1", changeDatabase: true},
		{name: "enable existing database", priorStatus: "Disabled", priorDBName: "db1", targetStatus: "Enabled", targetDBName: "db1"},
		{name: "disable and remove database", priorStatus: "Enabled", priorDBName: "db1", targetStatus: "Disabled", changeDatabase: true},
		{name: "disable with no protected databases rejects remote enabled", priorStatus: "Enabled", targetStatus: "Disabled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests []url.Values
			tdeReads := 0
			tdeRead := false
			instanceDisabled := false
			responseDBName := tc.targetDBName
			if responseDBName == "" {
				responseDBName = tc.priorDBName
			}
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				action := r.Form.Get("Action")
				w.Header().Set("Content-Type", "application/json")
				switch action {
				case "ModifyDBInstanceTDE":
					requests = append(requests, r.Form)
					if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
						t.Error(err)
					}
				case "DescribeDBInstanceAttribute":
					if tdeRead && (tc.targetStatus != "Disabled" || instanceDisabled) {
						writeRdsHTTP400Error(t, w, "MockStopAfterTDE", "stop after the database-scoped TDE update")
						return
					}
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
						map[string]interface{}{"DBInstanceId": "rm-test", "DBInstanceStatus": "Running"},
					}}}); err != nil {
						t.Error(err)
					}
				case "DescribeDBInstanceTDE":
					tdeRead = true
					tdeReads++
					responseStatus := tc.targetStatus
					if tc.targetStatus == "Disabled" {
						if tdeReads == 1 {
							responseStatus = "Enabled"
						} else {
							instanceDisabled = true
						}
					}
					databases := []interface{}{}
					if responseDBName != "" {
						databases = append(databases, map[string]interface{}{"DBName": responseDBName, "TDEStatus": tc.targetStatus})
					}
					if err := json.NewEncoder(w).Encode(map[string]interface{}{
						"TDEStatus": responseStatus,
						"Databases": map[string]interface{}{"Database": databases},
					}); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected action: %s", action)
					writeRdsHTTP400Error(t, w, "UnexpectedAction", "unexpected action")
				}
			})
			res := resourceAliCloudDBInstance()
			prior := &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
				"engine": "SQLServer", "instance_charge_type": "Postpaid", "tde_status": tc.priorStatus, "tde_db_name": tc.priorDBName,
			}}
			attributes := map[string]*terraform.ResourceAttrDiff{
				"tde_status": {Old: tc.priorStatus, New: tc.targetStatus},
			}
			if tc.changeDatabase {
				attributes["tde_db_name"] = &terraform.ResourceAttrDiff{Old: tc.priorDBName, New: tc.targetDBName}
			}
			diff := &terraform.InstanceDiff{
				Attributes: attributes,
				RawConfig: cty.ObjectVal(map[string]cty.Value{
					"engine": cty.StringVal("SQLServer"), "instance_charge_type": cty.StringVal("Postpaid"),
					"tde_status": cty.StringVal(tc.targetStatus), "tde_db_name": cty.StringVal(tc.targetDBName),
				}),
			}
			state, diags := res.Apply(context.Background(), prior, diff, client)
			require.True(t, diags.HasError(), "state=%v diagnostics=%v", state, diags)
			expectedRequests := 1
			if tc.targetStatus == "Disabled" && tc.priorDBName == "" {
				expectedRequests = 0
				assert.Contains(t, fmt.Sprint(diags), "no managed database write was available")
				assert.Equal(t, 1, tdeReads)
			} else {
				assert.Contains(t, fmt.Sprint(diags), "MockStopAfterTDE")
			}
			require.Len(t, requests, expectedRequests, "SQL Server must only issue the expected database-scoped requests")
			if expectedRequests == 1 {
				assert.Equal(t, "db1", requests[0].Get("DBName"))
				assert.Equal(t, tc.targetStatus, requests[0].Get("TDEStatus"))
			}
			if tc.targetStatus == "Disabled" && expectedRequests == 1 {
				assert.GreaterOrEqual(t, tdeReads, 2, "full disable must confirm both the database row and instance status")
			}
		})
	}
}

func TestUnitAliCloudDBInstanceTDEKMSRoleLookupSharesUpdateBudget(t *testing.T) {
	var kmsCalls int32
	var modifyCalls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceEncryptionKey":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"EncryptionKeyList": []interface{}{map[string]interface{}{"UsedBy": "TDE", "EncryptionKey": "key-a"}}}); err != nil {
				t.Error(err)
			}
		case "DescribeKey":
			atomic.AddInt32(&kmsCalls, 1)
			writeRdsError(t, w, http.StatusInternalServerError, "InternalError")
		case "ModifyDBInstanceTDE":
			atomic.AddInt32(&modifyCalls, 1)
			t.Error("ModifyDBInstanceTDE must not run after the KMS role lookup consumes the Update budget")
			w.WriteHeader(http.StatusBadRequest)
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	res := resourceAliCloudDBInstance()
	prior := &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
		"engine": "PostgreSQL", "instance_charge_type": "Postpaid", "tde_status": "Enabled", "tde_encryption_key": "key-a",
	}}
	diff := &terraform.InstanceDiff{
		Attributes: map[string]*terraform.ResourceAttrDiff{"tde_encryption_key": {Old: "key-a", New: "key-b"}},
		RawConfig: cty.ObjectVal(map[string]cty.Value{
			"engine": cty.StringVal("PostgreSQL"), "instance_charge_type": cty.StringVal("Postpaid"),
			"tde_status": cty.StringVal("Enabled"), "tde_encryption_key": cty.StringVal("key-b"),
		}),
		Meta: map[string]interface{}{schema.TimeoutKey: map[string]interface{}{schema.TimeoutUpdate: int64(4 * time.Second)}},
	}
	start := time.Now()
	state, diags := res.Apply(context.Background(), prior, diff, client)
	require.True(t, diags.HasError(), "state=%v diagnostics=%v", state, diags)
	assert.Positive(t, atomic.LoadInt32(&kmsCalls))
	assert.Equal(t, int32(0), atomic.LoadInt32(&modifyCalls))
	assert.Less(t, time.Since(start), 7*time.Second, "the KMS lookup must stop at the original Update deadline instead of opening a five-minute retry window")
}

func TestUnitAliCloudDBInstanceSQLServerPassesEngineGate(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	groups := d.Get("db_instance_ip_arrays").(*schema.Set)

	// SQL Server is the engine the multi-group requirement targets, so the
	// gate must accept it alongside the previously verified engines.
	for _, engine := range []string{"MySQL", "PostgreSQL", "SQLServer"} {
		assert.Nil(t, validateDBInstanceIpArraysEngine(engine, groups, nil), "engine %s must pass the db_instance_ip_arrays engine gate", engine)
	}
	for _, engine := range []string{"MariaDB", "PPAS", ""} {
		err := validateDBInstanceIpArraysEngine(engine, groups, nil)
		assert.Error(t, err, "engine %q must stay rejected", engine)
		assert.Contains(t, err.Error(), "supports only MySQL, PostgreSQL and SQL Server")
	}
	// An empty configuration never needs the engine gate, whatever the engine.
	assert.Nil(t, validateDBInstanceIpArraysEngine("MariaDB", schema.NewSet(schema.HashString, nil), nil))
}
func TestUnitAliCloudDBInstanceMalformedWhitelistElementPrecedesWrites(t *testing.T) {
	var describes int32
	var writes int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") == "DescribeDBInstanceIPArrayList" {
			atomic.AddInt32(&describes, 1)
			if _, err := w.Write([]byte(`{"Items":{"DBInstanceIPArray":[null]}}`)); err != nil {
				t.Error(err)
			}
			return
		}
		atomic.AddInt32(&writes, 1)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
			t.Error(err)
		}
	})
	d := testIpArrayUpdateResource(t, []interface{}{ipArrayConfigGroup("office", "10.10.10.0/24")}, nil)

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid DBInstanceIPArray element")
	assert.Equal(t, int32(1), atomic.LoadInt32(&describes))
	assert.Equal(t, int32(0), atomic.LoadInt32(&writes), "a malformed whitelist element must not be treated as consistent absence")
}

func TestUnitAliCloudDBInstanceExternalTemplateApplyPrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "DescribeDBInstanceIPArrayList":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}},
			}); err != nil {
				t.Error(err)
			}
		case "DescribeInstanceLinkedWhitelistTemplate":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Data": map[string]interface{}{"Templates": []interface{}{map[string]interface{}{"TemplateId": 1}}},
			}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("external template rejection must precede writes: %s", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	d := testIpArrayUpdateResource(t, []interface{}{ipArrayConfigGroup("office", "10.10.10.0/24")}, nil)

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "external whitelist template")
	assert.Equal(t, []string{"DescribeDBInstanceIPArrayList", "DescribeDBInstanceIPArrayList", "DescribeInstanceLinkedWhitelistTemplate"}, actions)
}
func dbInstanceReadStubPayload(action string) (map[string]interface{}, bool) {
	switch action {
	case "DescribeInstanceLinkedWhitelistTemplate":
		return map[string]interface{}{"Data": map[string]interface{}{"Templates": []interface{}{}}}, true
	case "DescribeDBInstanceIPArrayList":
		return map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
			map[string]interface{}{"DBInstanceIPArrayName": "default", "SecurityIPList": "10.0.0.1"},
		}}}, true
	case "DescribeDBInstanceTDE":
		return map[string]interface{}{"TDEStatus": "Disabled"}, true
	case "DescribeDBInstanceAttribute":
		return map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
			map[string]interface{}{
				"DBInstanceId":            "rm-test",
				"DBInstanceStatus":        "Running",
				"Engine":                  "MySQL",
				"EngineVersion":           "8.0",
				"DBInstanceClass":         "rds.mysql.s2.large",
				"DBInstanceStorage":       20,
				"DBInstanceStorageType":   "cloud_essd",
				"DBInstanceType":          "Primary",
				"SecurityIPMode":          "normal",
				"Port":                    "3306",
				"ZoneId":                  "cn-hangzhou-h",
				"CreationTime":            "2026-11-10T00:00:00Z",
				"PayType":                 "Postpaid",
				"VpcId":                   "vpc-test",
				"VSwitchId":               "vsw-test",
				"Category":                "HighAvailability",
				"DBInstanceDescription":   "tf-testAcc-dbinstance-upgrade",
				"MaintainTime":            "18:00Z-19:00Z",
				"AutoUpgradeMinorVersion": "Auto",
				"CurrentKernelVersion":    "rds_20201031",
				"DeletionProtection":      false,
				"ResourceGroupId":         "rg-test",
				"SlaveZones":              map[string]interface{}{"SlaveZone": []interface{}{map[string]interface{}{"ZoneId": "cn-hangzhou-h"}}},
				"Extra":                   map[string]interface{}{"RecoveryModel": "Advanced"},
				"ServerlessConfig":        map[string]interface{}{},
			},
		}}}, true
	case "DescribeTags":
		return map[string]interface{}{"Items": map[string]interface{}{"TagInfos": []interface{}{}}}, true
	case "DescribeDBInstanceMonitor":
		return map[string]interface{}{"Period": "60"}, true
	case "DescribeSQLCollectorPolicy":
		return map[string]interface{}{"SQLCollectorStatus": "Disabled"}, true
	case "DescribeSQLCollectorRetention":
		return map[string]interface{}{"ConfigValue": "0"}, true
	case "DescribeDBInstanceNetInfo":
		return map[string]interface{}{"DBInstanceNetInfos": map[string]interface{}{"DBInstanceNetInfo": []interface{}{
			map[string]interface{}{"IPType": "Private", "IPAddress": "10.0.0.1"},
		}}}, true
	case "DescribePGHbaConfig":
		return map[string]interface{}{"RunningHbaItems": map[string]interface{}{"HbaItem": []interface{}{}}}, true
	case "DescribeDBInstanceHAConfig":
		return map[string]interface{}{"HostInstanceInfos": map[string]interface{}{"NodeInfo": []interface{}{
			map[string]interface{}{"NodeType": "Master", "NodeId": "rm-test"},
		}}}, true
	case "DescribeParameters":
		return map[string]interface{}{
			"RunningParameters": map[string]interface{}{"DBInstanceParameter": []interface{}{}},
			"ConfigParameters":  map[string]interface{}{"DBInstanceParameter": []interface{}{}},
		}, true
	case "DescribeHASwitchConfig":
		return map[string]interface{}{"HAConfig": "Disable", "ManualHATime": ""}, true
	case "DescribeHADiagnoseConfig":
		return map[string]interface{}{"TcpConnectionType": "proxy"}, true
	case "DescribeSecurityGroupConfiguration":
		return map[string]interface{}{"Items": map[string]interface{}{"EcsSecurityGroupRelation": []interface{}{}}}, true
	case "DescribeDBInstanceSSL":
		return map[string]interface{}{}, true
	}
	return nil, false
}

func TestUnitAliCloudDBInstanceReadRejectsIncompleteWhitelist(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{{"missing_array", true}, {"empty_array", false}} {
		t.Run(tc.name, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "DescribeDBInstanceIPArrayList" {
					items := map[string]interface{}{}
					if !tc.missing {
						items["DBInstanceIPArray"] = []interface{}{}
					}
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": items}); err != nil {
						t.Error(err)
					}
					return
				}
				payload, ok := dbInstanceReadStubPayload(r.Form.Get("Action"))
				if !ok {
					t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(payload); err != nil {
					t.Error(err)
				}
			})
			res := resourceAliCloudDBInstance()
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"engine":                        "MySQL",
				"engine_version":                "8.0",
				"instance_type":                 "rds.mysql.s2.large",
				"instance_storage":              20,
				"security_ips":                  []interface{}{"10.0.0.1"},
				"db_instance_ip_arrays_managed": map[string]interface{}{dbInstanceIpArraysManagedStateKey("office"): "10.10.10.0/24"},
			})
			d.SetId("rm-test")
			err := resourceAliCloudDBInstanceRead(d, client)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "contains no whitelist groups")
			assert.Equal(t, []interface{}{"10.0.0.1"}, d.Get("security_ips").(*schema.Set).List(), "an incomplete response must not erase the legacy whitelist")
			assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")), "an incomplete response must not erase ownership")
		})
	}
}

type fakeDBInstanceAttributeReader struct {
	responses []map[string]interface{}
	calls     int
}

func (f *fakeDBInstanceAttributeReader) DescribeDBInstanceWithContext(ctx context.Context, id string, timeout time.Duration) (map[string]interface{}, error) {
	index := f.calls
	f.calls++
	if index < len(f.responses) {
		return f.responses[index], nil
	}
	return f.responses[len(f.responses)-1], nil
}

func TestUnitAliCloudDBInstanceWaitersDoNotReadAfterDeadline(t *testing.T) {
	reader := &fakeDBInstanceAttributeReader{responses: []map[string]interface{}{{"DBInstanceStatus": "Running"}}}
	deadline := time.Now().Add(-time.Second)
	require.Error(t, waitDBInstanceKernelVersionReached(context.Background(), reader, "rm-test", "MySQL", "rds_20260228", deadline))
	assert.Equal(t, 0, reader.calls)
}

func TestUnitAliCloudDBInstanceWritePolicies(t *testing.T) {
	accelerateDBInstanceRetryPolicies(t)
	t.Run("kernel upgrade retries state conflict", func(t *testing.T) {
		attempts := 0
		_, err := helper.RetryWithPolicy(context.Background(), 30*time.Second, upgradeDBInstanceKernelVersionWritePolicy, func() (map[string]interface{}, error) {
			attempts++
			if attempts == 1 {
				return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("IncorrectDBInstanceState"), Message: tea.String("transitioning")}
			}
			return map[string]interface{}{"ok": true}, nil
		})
		require.NoError(t, err)
		assert.Equal(t, 2, attempts)
	})
	t.Run("kernel upgrade does not resend terminal error", func(t *testing.T) {
		attempts := 0
		_, err := helper.RetryWithPolicy(context.Background(), 30*time.Second, upgradeDBInstanceKernelVersionWritePolicy, func() (map[string]interface{}, error) {
			attempts++
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidParameter"), Message: tea.String("invalid")}
		})
		require.Error(t, err)
		assert.Equal(t, 1, attempts)
	})
	t.Run("kernel upgrade does not resend ambiguous internal error", func(t *testing.T) {
		attempts := 0
		_, err := helper.RetryWithPolicy(context.Background(), 30*time.Second, upgradeDBInstanceKernelVersionWritePolicy, func() (map[string]interface{}, error) {
			attempts++
			return nil, &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")}
		})
		require.Error(t, err)
		assert.Equal(t, 1, attempts)
	})
	t.Run("kernel upgrade does not resend an existing task", func(t *testing.T) {
		attempts := 0
		_, err := helper.RetryWithPolicy(context.Background(), 30*time.Second, upgradeDBInstanceKernelVersionWritePolicy, func() (map[string]interface{}, error) {
			attempts++
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("TaskExists"), Message: tea.String("an upgrade task already exists")}
		})
		require.Error(t, err)
		assert.Equal(t, 1, attempts)
		assert.True(t, errs.IsExpectedErrors(err, []string{"TaskExists"}))
	})
}

func TestUnitAliCloudDBInstanceSpecUpdateWaitsForTargetReadback(t *testing.T) {
	oldStateInterval := dbInstanceStatePollInterval
	oldSpecInterval := dbInstanceSpecPollInterval
	dbInstanceStatePollInterval = time.Millisecond
	dbInstanceSpecPollInterval = time.Millisecond
	t.Cleanup(func() {
		dbInstanceStatePollInterval = oldStateInterval
		dbInstanceSpecPollInterval = oldSpecInterval
	})

	for _, tc := range []struct {
		name               string
		effectiveTime      string
		stateInstanceType  string
		configInstanceType string
		stateStorage       int
		configStorage      int
		wantPostReadCalls  int32
		wantStateStorage   string
		wantStateInstType  string
	}{
		{name: "immediate storage waits for target", effectiveTime: "Immediate", stateInstanceType: "mssql.mem2.large.s2", configInstanceType: "mssql.mem2.large.s2", stateStorage: 20, configStorage: 50, wantPostReadCalls: 5, wantStateStorage: "50", wantStateInstType: "mssql.mem2.large.s2"},
		{name: "deferred storage does not wait for target", effectiveTime: "MaintainTime", stateInstanceType: "mssql.mem2.large.s2", configInstanceType: "mssql.mem2.large.s2", stateStorage: 20, configStorage: 50, wantPostReadCalls: 3, wantStateStorage: "20", wantStateInstType: "mssql.mem2.large.s2"},
		{name: "immediate class waits for target", effectiveTime: "Immediate", stateInstanceType: "mssql.mem2.large.s2", configInstanceType: "mssql.x4.medium.s2", stateStorage: 20, configStorage: 20, wantPostReadCalls: 5, wantStateStorage: "20", wantStateInstType: "mssql.x4.medium.s2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := resourceAliCloudDBInstance()
			res.Timeouts.Update = schema.DefaultTimeout(10 * time.Second)
			config := map[string]interface{}{
				"engine":                     "SQLServer",
				"engine_version":             "2012_std_ha",
				"instance_charge_type":       "Postpaid",
				"instance_type":              tc.configInstanceType,
				"instance_storage":           tc.configStorage,
				"db_instance_storage_type":   "cloud_essd",
				"auto_upgrade_minor_version": "Auto",
				"effective_time":             tc.effectiveTime,
			}
			planConfig := make(map[string]interface{}, len(config)+1)
			for key, value := range config {
				planConfig[key] = value
			}
			planConfig["babelfish_config"] = []interface{}{}
			state := &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
				"engine":                          "SQLServer",
				"engine_version":                  "2012_std_ha",
				"instance_charge_type":            "Postpaid",
				"instance_type":                   tc.stateInstanceType,
				"instance_storage":                fmt.Sprint(tc.stateStorage),
				"db_instance_storage_type":        "cloud_essd",
				"auto_upgrade_minor_version":      "Auto",
				"effective_time":                  "Immediate",
				"target_minor_version_configured": "false",
			}, RawConfig: dbInstanceTargetPlanRawConfig(res, config)}
			diff, err := res.Diff(context.Background(), state, terraform.NewResourceConfigRaw(planConfig), nil)
			require.NoError(t, err)
			require.NotNil(t, diff)
			require.False(t, diff.RequiresNew())
			if tc.stateStorage != tc.configStorage {
				require.Equal(t, fmt.Sprint(tc.stateStorage), diff.Attributes["instance_storage"].Old)
				require.Equal(t, fmt.Sprint(tc.configStorage), diff.Attributes["instance_storage"].New)
			}
			if tc.stateInstanceType != tc.configInstanceType {
				require.Equal(t, tc.stateInstanceType, diff.Attributes["instance_type"].Old)
				require.Equal(t, tc.configInstanceType, diff.Attributes["instance_type"].New)
			}

			var writeCalls int32
			var postWriteAttributeCalls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				action := r.Form.Get("Action")
				w.Header().Set("Content-Type", "application/json")
				switch action {
				case "ModifyDBInstanceSpec":
					atomic.AddInt32(&writeCalls, 1)
					assert.Equal(t, fmt.Sprint(tc.configStorage), r.Form.Get("DBInstanceStorage"))
					assert.Equal(t, tc.configInstanceType, r.Form.Get("DBInstanceClass"))
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"DBInstanceId": "rm-test", "OrderId": 1})
				case "DescribeDBInstanceIPArrayList":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}}})
				default:
					payload, ok := dbInstanceReadStubPayload(action)
					if !ok {
						t.Errorf("unexpected RDS action: %s", action)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					if action == "DescribeDBInstanceAttribute" {
						attributes := payload["Items"].(map[string]interface{})["DBInstanceAttribute"].([]interface{})[0].(map[string]interface{})
						attributes["Engine"] = "SQLServer"
						attributes["EngineVersion"] = "2012_std_ha"
						attributes["DBInstanceClass"] = tc.stateInstanceType
						attributes["DBInstanceStorage"] = tc.stateStorage
						attributes["AutoUpgradeMinorVersion"] = "Auto"
						if atomic.LoadInt32(&writeCalls) > 0 {
							call := atomic.AddInt32(&postWriteAttributeCalls, 1)
							if tc.effectiveTime == "Immediate" && call >= 3 {
								attributes["DBInstanceClass"] = tc.configInstanceType
								attributes["DBInstanceStorage"] = tc.configStorage
							}
						}
					}
					_ = json.NewEncoder(w).Encode(payload)
				}
			})

			newState, diags := res.Apply(context.Background(), state, diff, client)
			require.False(t, diags.HasError(), fmt.Sprint(diags))
			assert.Equal(t, int32(1), atomic.LoadInt32(&writeCalls))
			assert.Equal(t, tc.wantPostReadCalls, atomic.LoadInt32(&postWriteAttributeCalls))
			assert.Equal(t, tc.wantStateStorage, newState.Attributes["instance_storage"])
			assert.Equal(t, tc.wantStateInstType, newState.Attributes["instance_type"])
		})
	}
}

func TestUnitAliCloudDBInstanceUpdateCancelsInFlightOperations(t *testing.T) {
	for _, tc := range []struct {
		name        string
		action      string
		writeAction string
		attribute   string
		oldValue    string
		newValue    string
		attributes  map[string]string
		config      map[string]interface{}
		blockRead   bool
	}{
		{
			name:      "kernel upgrade write",
			action:    "UpgradeDBInstanceKernelVersion",
			attribute: "target_minor_version",
			oldValue:  "rds_20200101",
			newValue:  "rds_20260228",
			attributes: map[string]string{
				"engine":                          "MySQL",
				"engine_version":                  "8.0",
				"current_minor_version":           "rds_20200101",
				"target_minor_version":            "rds_20200101",
				"target_minor_version_configured": "true",
				"instance_charge_type":            "Postpaid",
				"instance_type":                   "rds.mysql.s2.large",
				"instance_storage":                "20",
			},
			config: map[string]interface{}{
				"engine":               "MySQL",
				"engine_version":       "8.0",
				"target_minor_version": "rds_20260228",
				"instance_charge_type": "Postpaid",
				"instance_type":        "rds.mysql.s2.large",
				"instance_storage":     20,
				"babelfish_config":     []interface{}{},
			},
		},
		{
			name:        "kernel upgrade running refresh",
			action:      "DescribeDBInstanceAttribute",
			writeAction: "UpgradeDBInstanceKernelVersion",
			attribute:   "target_minor_version",
			oldValue:    "rds_20200101",
			newValue:    "rds_20260228",
			attributes: map[string]string{
				"engine":                          "MySQL",
				"engine_version":                  "8.0",
				"current_minor_version":           "rds_20200101",
				"target_minor_version":            "rds_20200101",
				"target_minor_version_configured": "true",
				"instance_charge_type":            "Postpaid",
				"instance_type":                   "rds.mysql.s2.large",
				"instance_storage":                "20",
			},
			config: map[string]interface{}{
				"engine":               "MySQL",
				"engine_version":       "8.0",
				"target_minor_version": "rds_20260228",
				"instance_charge_type": "Postpaid",
				"instance_type":        "rds.mysql.s2.large",
				"instance_storage":     20,
				"babelfish_config":     []interface{}{},
			},
			blockRead: true,
		},
		{
			name:        "auto upgrade running refresh",
			action:      "DescribeDBInstanceAttribute",
			writeAction: "ModifyDBInstanceAutoUpgradeMinorVersion",
			attribute:   "auto_upgrade_minor_version",
			oldValue:    "Auto",
			newValue:    "Manual",
			attributes: map[string]string{
				"engine":                     "SQLServer",
				"engine_version":             "2019",
				"auto_upgrade_minor_version": "Auto",
				"instance_charge_type":       "Postpaid",
				"instance_type":              "rds.mssql.s2.large",
				"instance_storage":           "20",
			},
			config: map[string]interface{}{
				"engine":                     "SQLServer",
				"engine_version":             "2019",
				"auto_upgrade_minor_version": "Manual",
				"instance_charge_type":       "Postpaid",
				"instance_type":              "rds.mssql.s2.large",
				"instance_storage":           20,
				"babelfish_config":           []interface{}{},
			},
			blockRead: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			var startedFlag int32
			var cancelledFlag int32
			started := make(chan struct{})
			cancelled := make(chan struct{})
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if tc.blockRead && r.Form.Get("Action") == tc.writeAction {
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"TaskId": 1, "RequestId": "req-kernel-test"}); err != nil {
						t.Error(err)
					}
					return
				}
				if r.Form.Get("Action") != tc.action {
					t.Errorf("unexpected action: %s", r.Form.Get("Action"))
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusBadRequest)
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InvalidParameter", "Message": "unexpected action"}); err != nil {
						t.Error(err)
					}
					return
				}
				atomic.AddInt32(&calls, 1)
				if atomic.CompareAndSwapInt32(&startedFlag, 0, 1) {
					close(started)
				}
				select {
				case <-r.Context().Done():
					if atomic.CompareAndSwapInt32(&cancelledFlag, 0, 1) {
						close(cancelled)
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusBadRequest)
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InvalidParameter", "Message": "request canceled by update deadline"}); err != nil {
						t.Error(err)
					}
				case <-time.After(8 * time.Second):
					t.Error("the write request did not observe the update deadline")
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
						t.Error(err)
					}
				}
			})
			res := resourceAliCloudDBInstance()
			updateTimeout := 100 * time.Millisecond
			startTimeout := 3 * time.Second
			if tc.blockRead {
				updateTimeout = 6 * time.Second
				startTimeout = 8 * time.Second
			}
			res.Timeouts.Update = schema.DefaultTimeout(updateTimeout)
			state := &terraform.InstanceState{ID: "rm-test", Attributes: tc.attributes}
			rawConfig := make(map[string]interface{}, len(tc.config))
			for key, value := range tc.config {
				if key != "babelfish_config" {
					rawConfig[key] = value
				}
			}
			state.RawConfig = dbInstanceTargetPlanRawConfig(res, rawConfig)
			diff, err := res.Diff(context.Background(), state, terraform.NewResourceConfigRaw(tc.config), nil)
			require.NoError(t, err)
			require.NotNil(t, diff)
			require.False(t, diff.RequiresNew())
			change, ok := diff.Attributes[tc.attribute]
			require.True(t, ok)
			assert.Equal(t, tc.oldValue, change.Old)
			assert.Equal(t, tc.newValue, change.New)
			assert.False(t, change.NewComputed)
			_, chargeTypeChanged := diff.Attributes["instance_charge_type"]
			assert.False(t, chargeTypeChanged)
			if tc.attribute == "target_minor_version" {
				assert.True(t, diff.Attributes["current_minor_version"].NewComputed)
			}

			result := make(chan diag.Diagnostics, 1)
			go func() {
				_, diags := res.Apply(context.Background(), state, diff, client)
				result <- diags
			}()
			select {
			case <-started:
			case <-time.After(startTimeout):
				t.Fatal("the write request did not start")
			}
			select {
			case <-cancelled:
			case <-time.After(3 * time.Second):
				t.Fatal("the server did not observe cancellation of the in-flight write")
			}
			select {
			case diags := <-result:
				assert.True(t, diags.HasError())
			case <-time.After(3 * time.Second):
				t.Fatal("Update did not return after cancelling the write")
			}
			assert.Equal(t, int32(1), atomic.LoadInt32(&calls), "a cancelled write must not be retried")
		})
	}
}

func TestUnitAliCloudDBInstanceResolvedTargetMinorVersion(t *testing.T) {
	objectType := cty.Object(map[string]cty.Type{
		"target_minor_version": cty.String,
	})
	pinned := cty.ObjectVal(map[string]cty.Value{"target_minor_version": cty.StringVal("rds_20260228")})
	unpinned := cty.ObjectVal(map[string]cty.Value{"target_minor_version": cty.NullVal(cty.String)})
	emptyPinned := cty.ObjectVal(map[string]cty.Value{"target_minor_version": cty.StringVal("")})
	nullConfig := cty.NullVal(objectType)
	importedFalseMarker := cty.ObjectVal(map[string]cty.Value{
		"target_minor_version":            cty.StringVal("rds_20260228"),
		"target_minor_version_configured": cty.BoolVal(false),
	})
	unpinnedTrueMarker := cty.ObjectVal(map[string]cty.Value{
		"target_minor_version":            cty.NullVal(cty.String),
		"target_minor_version_configured": cty.BoolVal(true),
	})

	assert.True(t, targetMinorVersionConfiguredForRead(pinned, false))
	assert.False(t, targetMinorVersionConfiguredForRead(unpinned, true))
	assert.False(t, targetMinorVersionConfiguredForRead(emptyPinned, true))
	assert.True(t, targetMinorVersionConfiguredForRead(nullConfig, true))
	assert.False(t, targetMinorVersionConfiguredForRead(nullConfig, nil), "an import has no pin marker and must track the running kernel")
	assert.True(t, targetMinorVersionConfiguredForRead(importedFalseMarker, false), "a false marker cannot override an explicit target")
	assert.False(t, targetMinorVersionConfiguredForRead(unpinnedTrueMarker, false), "a true marker cannot forge a pin without a target")

	cases := []struct {
		name       string
		configured bool
		current    interface{}
		wantValue  interface{}
		wantUpdate bool
	}{
		{name: "configured target is preserved", configured: true, current: "rds_20261130", wantUpdate: false},
		{name: "unpinned config tracks remote drift", configured: false, current: "rds_20261130", wantValue: "rds_20261130", wantUpdate: true},
		{name: "import without marker tracks remote kernel", configured: false, current: "rds_20260228", wantValue: "rds_20260228", wantUpdate: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			value, update := resolvedTargetMinorVersion(tc.configured, tc.current)
			assert.Equal(t, tc.wantUpdate, update)
			if tc.wantUpdate {
				assert.Equal(t, tc.wantValue, value)
			}
		})
	}
}

func TestUnitAliCloudDBInstanceMinorVersionUpgradeRequired(t *testing.T) {
	cases := []struct {
		name         string
		engine       string
		current      string
		target       string
		want         bool
		incompatible bool
	}{
		{name: "mysql current below target", engine: "MySQL", current: "rds_20201031", target: "rds_20260228", want: true},
		{name: "mysql current equals target", engine: "MySQL", current: "rds_20260228", target: "rds_20260228"},
		{name: "mysql current above target", engine: "MySQL", current: "rds_20261130", target: "rds_20260228"},
		{name: "mysql different edition same date is incompatible", engine: "MySQL", current: "rds_20260228", target: "xcluster80_20260228", incompatible: true},
		{name: "postgresql compares trailing date", engine: "PostgreSQL", current: "rds_postgres_1200_20200830", target: "rds_postgres_1200_20211030", want: true},
		{name: "postgresql different major same date is incompatible", engine: "PostgreSQL", current: "rds_postgres_1300_20211030", target: "rds_postgres_1200_20211030", incompatible: true},
		{name: "postgresql babelfish shape same date is incompatible", engine: "PostgreSQL", current: "rds_postgres_1500_20210101_babelfish", target: "rds_postgres_1500_20210101", incompatible: true},
		{name: "babelfish current below target", engine: "PostgreSQL", current: "rds_postgres_1500_20200101_babelfish", target: "rds_postgres_1500_20210101_babelfish", want: true},
		{name: "babelfish current equals target", engine: "PostgreSQL", current: "rds_postgres_1500_20210101_babelfish", target: "rds_postgres_1500_20210101_babelfish"},
		{name: "babelfish current above target", engine: "PostgreSQL", current: "rds_postgres_1500_20220101_babelfish", target: "rds_postgres_1500_20210101_babelfish"},
		{name: "sqlserver current below target", engine: "SQLServer", current: "15.0.4073.22", target: "15.0.4073.23", want: true},
		{name: "sqlserver current above target", engine: "SQLServer", current: "15.0.4074.1", target: "15.0.4073.23"},
		{name: "sqlserver numeric segments ignore padding", engine: "SQLServer", current: "15.0.4073.023", target: "15.0.4073.23"},
		{name: "sqlserver missing segments are zero", engine: "SQLServer", current: "15.0.0", target: "15"},
		{name: "sqlserver numeric comparison is not lexical", engine: "SQLServer", current: "15.0.9", target: "15.0.10", want: true},
		{name: "invalid mysql current is conservative", engine: "MySQL", current: "unknown", target: "rds_20260228"},
		{name: "invalid postgresql target is conservative", engine: "PostgreSQL", current: "rds_postgres_1200_20200830", target: "latest"},
		{name: "invalid sqlserver segment is conservative", engine: "SQLServer", current: "15.0.latest", target: "15.0.4073.23"},
		{name: "unknown engine is conservative", engine: "MariaDB", current: "1", target: "2"},
		{name: "identical unknown engine values need no write", engine: "MariaDB", current: "same", target: "same"},
		{name: "empty current is conservative", engine: "MySQL", target: "rds_20260228"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, dbInstanceMinorVersionUpgradeRequired(tc.engine, tc.current, tc.target))
			if tc.incompatible {
				comparison, comparable := compareDBInstanceMinorVersions(tc.engine, tc.current, tc.target)
				assert.Zero(t, comparison)
				assert.False(t, comparable)
			}
		})
	}
}

func dbInstanceTargetPlanRawConfig(res *schema.Resource, config map[string]interface{}) cty.Value {
	configType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := configType.AttributeTypes()
	values := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		values[name] = cty.NullVal(attributeType)
	}
	for name, raw := range config {
		attributeType, ok := attributeTypes[name]
		if !ok {
			continue
		}
		switch value := raw.(type) {
		case string:
			if value == "74D93920-ED26-11E3-AC10-0800200C9A66" {
				values[name] = cty.UnknownVal(attributeType)
			} else {
				values[name] = cty.StringVal(value)
			}
		case int:
			values[name] = cty.NumberIntVal(int64(value))
		case bool:
			values[name] = cty.BoolVal(value)
		default:
			panic(fmt.Sprintf("unsupported raw config value for %s: %T", name, raw))
		}
	}
	return cty.ObjectVal(values)
}

func TestUnitAliCloudDBInstanceTargetMinorVersionMarkerIsComputedOnly(t *testing.T) {
	marker := resourceAliCloudDBInstance().Schema["target_minor_version_configured"]
	assert.True(t, marker.Computed)
	assert.False(t, marker.Optional)
	assert.False(t, marker.Required)
}

func TestUnitAliCloudDBInstanceTargetMinorVersionPlanTransitions(t *testing.T) {
	res := resourceAliCloudDBInstance()
	state := &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
		"engine":                          "MySQL",
		"engine_version":                  "8.0",
		"instance_type":                   "rds.mysql.s2.large",
		"instance_storage":                "20",
		"target_minor_version":            "rds_20260228",
		"target_minor_version_configured": "true",
	}}
	baseConfig := map[string]interface{}{
		"engine":           "MySQL",
		"engine_version":   "8.0",
		"instance_type":    "rds.mysql.s2.large",
		"instance_storage": 20,
	}
	stateWithRawConfig := func(config map[string]interface{}) *terraform.InstanceState {
		attributes := make(map[string]string, len(state.Attributes))
		for key, value := range state.Attributes {
			attributes[key] = value
		}
		clone := &terraform.InstanceState{ID: state.ID, Attributes: attributes}
		clone.RawConfig = dbInstanceTargetPlanRawConfig(res, config)
		return clone
	}
	t.Run("removal clears pin and computes observed kernel", func(t *testing.T) {
		diff, err := res.SimpleDiff(context.Background(), stateWithRawConfig(baseConfig), terraform.NewResourceConfigRaw(baseConfig), nil)
		require.NoError(t, err)
		require.NotNil(t, diff)
		assert.True(t, diff.RawConfig.GetAttr("target_minor_version").IsNull())
		assert.Equal(t, "false", diff.Attributes["target_minor_version_configured"].New)
		assert.True(t, diff.Attributes["target_minor_version"].NewComputed)
	})
	t.Run("unchanged unpinned state does not force a new computed diff", func(t *testing.T) {
		unpinnedState := stateWithRawConfig(baseConfig)
		unpinnedState.Attributes["target_minor_version_configured"] = "false"
		unpinnedState.Attributes["current_minor_version"] = "rds_20201031"
		diff, err := res.SimpleDiff(context.Background(), unpinnedState, terraform.NewResourceConfigRaw(baseConfig), nil)
		require.NoError(t, err)
		require.NotNil(t, diff)
		assert.NotContains(t, diff.Attributes, "target_minor_version")
		assert.NotContains(t, diff.Attributes, "target_minor_version_configured")
		assert.NotContains(t, diff.Attributes, "current_minor_version")
	})
	t.Run("explicit target overrides false state marker", func(t *testing.T) {
		config := make(map[string]interface{}, len(baseConfig))
		for key, value := range baseConfig {
			config[key] = value
		}
		config["target_minor_version"] = "rds_20260228"
		importState := stateWithRawConfig(config)
		importState.Attributes["target_minor_version_configured"] = "false"
		diff, err := res.SimpleDiff(context.Background(), importState, terraform.NewResourceConfigRaw(config), nil)
		require.NoError(t, err)
		require.NotNil(t, diff)
		assert.Equal(t, "rds_20260228", diff.RawConfig.GetAttr("target_minor_version").AsString())
		assert.NotContains(t, diff.Attributes, "target_minor_version")
		assert.Equal(t, "true", diff.Attributes["target_minor_version_configured"].New)
	})
	t.Run("configured target remains pinned", func(t *testing.T) {
		config := make(map[string]interface{}, len(baseConfig))
		for key, value := range baseConfig {
			config[key] = value
		}
		config["target_minor_version"] = "rds_20260228"
		diff, err := res.SimpleDiff(context.Background(), stateWithRawConfig(config), terraform.NewResourceConfigRaw(config), nil)
		require.NoError(t, err)
		require.NotNil(t, diff)
		assert.Equal(t, "rds_20260228", diff.RawConfig.GetAttr("target_minor_version").AsString())
		assert.NotContains(t, diff.Attributes, "target_minor_version")
		assert.NotContains(t, diff.Attributes, "target_minor_version_configured")
	})
	for _, tc := range []struct {
		name          string
		current       string
		target        string
		wantRecompute bool
	}{
		{name: "lower current schedules upgrade", current: "rds_20201031", target: "rds_20260228", wantRecompute: true},
		{name: "equal current keeps plan clean", current: "rds_20260228", target: "rds_20260228"},
		{name: "higher current does not schedule downgrade", current: "rds_20261130", target: "rds_20260228"},
		{name: "unparseable current does not schedule write", current: "unknown", target: "rds_20260228"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := make(map[string]interface{}, len(baseConfig))
			for key, value := range baseConfig {
				config[key] = value
			}
			config["target_minor_version"] = tc.target
			plannedState := stateWithRawConfig(config)
			plannedState.Attributes["current_minor_version"] = tc.current
			diff, err := res.SimpleDiff(context.Background(), plannedState, terraform.NewResourceConfigRaw(config), nil)
			require.NoError(t, err)
			require.NotNil(t, diff)
			assert.NotContains(t, diff.Attributes, "target_minor_version")
			if tc.wantRecompute {
				require.Contains(t, diff.Attributes, "current_minor_version")
				assert.True(t, diff.Attributes["current_minor_version"].NewComputed)
			} else {
				assert.NotContains(t, diff.Attributes, "current_minor_version")
			}
		})
	}
	t.Run("sqlserver lower current schedules numeric upgrade", func(t *testing.T) {
		config := make(map[string]interface{}, len(baseConfig))
		for key, value := range baseConfig {
			config[key] = value
		}
		config["engine"] = "SQLServer"
		config["engine_version"] = "2019_std_ha"
		config["target_minor_version"] = "15.0.4073.23"
		plannedState := stateWithRawConfig(config)
		plannedState.Attributes["engine"] = "SQLServer"
		plannedState.Attributes["engine_version"] = "2019_std_ha"
		plannedState.Attributes["target_minor_version"] = "15.0.4073.23"
		plannedState.Attributes["current_minor_version"] = "15.0.4073.22"
		diff, err := res.SimpleDiff(context.Background(), plannedState, terraform.NewResourceConfigRaw(config), nil)
		require.NoError(t, err)
		require.NotNil(t, diff)
		assert.NotContains(t, diff.Attributes, "target_minor_version")
		require.Contains(t, diff.Attributes, "current_minor_version")
		assert.True(t, diff.Attributes["current_minor_version"].NewComputed)
	})
	t.Run("unknown target preserves computed marker", func(t *testing.T) {
		config := make(map[string]interface{}, len(baseConfig))
		for key, value := range baseConfig {
			config[key] = value
		}
		config["target_minor_version"] = "74D93920-ED26-11E3-AC10-0800200C9A66"
		diff, err := res.SimpleDiff(context.Background(), stateWithRawConfig(config), terraform.NewResourceConfigRaw(config), nil)
		require.NoError(t, err)
		require.NotNil(t, diff)
		assert.False(t, diff.RawConfig.GetAttr("target_minor_version").IsKnown())
		assert.True(t, diff.Attributes["target_minor_version_configured"].NewComputed)
		assert.True(t, diff.Attributes["target_minor_version"].NewComputed)
	})
}

func dbInstanceMinorVersionLifecycleClient(t *testing.T, current *string, upgradeCalls, attributeCalls *int32, errorCode string, applyTarget bool) interface{} {
	t.Helper()
	return rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "UpgradeDBInstanceKernelVersion":
			atomic.AddInt32(upgradeCalls, 1)
			if applyTarget {
				*current = r.Form.Get("TargetMinorVersion")
			}
			if errorCode != "" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": errorCode, "Message": "kernel upgrade rejected"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"TaskId": 1})
		case "DescribeDBInstanceIPArrayList":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}}})
		default:
			payload, ok := dbInstanceReadStubPayload(action)
			if !ok {
				t.Errorf("unexpected RDS action: %s", action)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if action == "DescribeDBInstanceAttribute" {
				atomic.AddInt32(attributeCalls, 1)
				attributes := payload["Items"].(map[string]interface{})["DBInstanceAttribute"].([]interface{})[0].(map[string]interface{})
				attributes["CurrentKernelVersion"] = *current
			}
			_ = json.NewEncoder(w).Encode(payload)
		}
	})
}

func dbInstanceMinorVersionLifecycleState(res *schema.Resource, config map[string]interface{}, stateTarget, current string) *terraform.InstanceState {
	return &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
		"engine":                          fmt.Sprint(config["engine"]),
		"engine_version":                  fmt.Sprint(config["engine_version"]),
		"instance_type":                   fmt.Sprint(config["instance_type"]),
		"instance_storage":                "20",
		"instance_charge_type":            "Postpaid",
		"target_minor_version":            stateTarget,
		"target_minor_version_configured": "true",
		"current_minor_version":           current,
	}, RawConfig: dbInstanceTargetPlanRawConfig(res, config)}
}

func dbInstanceMinorVersionResolvedApplyDiff(res *schema.Resource, state *terraform.InstanceState, planDiff *terraform.InstanceDiff, applyConfig map[string]interface{}) *terraform.InstanceDiff {
	applyDiff := &terraform.InstanceDiff{
		Attributes: make(map[string]*terraform.ResourceAttrDiff, len(planDiff.Attributes)),
		Meta:       planDiff.Meta,
		RawConfig:  dbInstanceTargetPlanRawConfig(res, applyConfig),
	}
	for key, value := range planDiff.Attributes {
		applyDiff.Attributes[key] = value
	}
	applyDiff.Attributes["target_minor_version"] = &terraform.ResourceAttrDiff{Old: state.Attributes["target_minor_version"], New: fmt.Sprint(applyConfig["target_minor_version"])}
	applyDiff.Attributes["target_minor_version_configured"] = &terraform.ResourceAttrDiff{Old: "true", New: "true"}
	delete(applyDiff.Attributes, "current_minor_version")
	return applyDiff
}

func dbInstanceMinorVersionApply(t *testing.T, res *schema.Resource, state *terraform.InstanceState, diff *terraform.InstanceDiff, meta interface{}) (*terraform.InstanceState, error) {
	t.Helper()
	d, err := schema.InternalMap(res.Schema).Data(state, diff)
	require.NoError(t, err)
	updateErr := resourceAliCloudDBInstanceUpdate(d, meta)
	return d.State(), updateErr
}

func TestUnitAliCloudDBInstanceMinorVersionWritesRetryInvalidStatus(t *testing.T) {
	accelerateDBInstanceRetryPolicies(t)
	for _, tc := range []struct {
		name        string
		writeAction string
		errorCode   string
		auto        bool
		wantErr     bool
		wantCalls   int32
	}{
		{name: "auto retries state conflict", writeAction: "ModifyDBInstanceAutoUpgradeMinorVersion", errorCode: "InvalideStatus.Format", auto: true, wantCalls: 2},
		{name: "auto retries sql timeout with same client token", writeAction: "ModifyDBInstanceAutoUpgradeMinorVersion", errorCode: "SqlExecuteFailedOrTimeout", auto: true, wantCalls: 2},
		{name: "auto returns terminal rejection", writeAction: "ModifyDBInstanceAutoUpgradeMinorVersion", errorCode: "InvalidParameter", auto: true, wantErr: true, wantCalls: 1},
		{name: "kernel retries state conflict", writeAction: "UpgradeDBInstanceKernelVersion", errorCode: "InvalideStatus.Format", wantCalls: 2},
		{name: "kernel returns terminal rejection", writeAction: "UpgradeDBInstanceKernelVersion", errorCode: "InvalidParameter", wantErr: true, wantCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := resourceAliCloudDBInstance()
			res.Timeouts.Update = schema.DefaultTimeout(30 * time.Second)
			var config map[string]interface{}
			var state *terraform.InstanceState
			if tc.auto {
				config = map[string]interface{}{
					"engine":                     "SQLServer",
					"engine_version":             "2019",
					"auto_upgrade_minor_version": "Manual",
					"instance_charge_type":       "Postpaid",
					"instance_type":              "rds.mssql.s2.large",
					"instance_storage":           20,
				}
				state = &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{
					"engine":                     "SQLServer",
					"engine_version":             "2019",
					"auto_upgrade_minor_version": "Auto",
					"instance_charge_type":       "Postpaid",
					"instance_type":              "rds.mssql.s2.large",
					"instance_storage":           "20",
				}}
				state.RawConfig = dbInstanceTargetPlanRawConfig(res, config)
			} else {
				config = map[string]interface{}{
					"engine":               "MySQL",
					"engine_version":       "8.0",
					"instance_type":        "rds.mysql.s2.large",
					"instance_storage":     20,
					"target_minor_version": "rds_20260228",
				}
				state = dbInstanceMinorVersionLifecycleState(res, config, "rds_20260228", "rds_20201031")
			}
			planConfig := make(map[string]interface{}, len(config)+1)
			for key, value := range config {
				planConfig[key] = value
			}
			planConfig["babelfish_config"] = []interface{}{}
			diff, err := res.Diff(context.Background(), state, terraform.NewResourceConfigRaw(planConfig), nil)
			require.NoError(t, err)
			require.NotNil(t, diff)

			var writeCalls, attributeCalls int32
			var clientTokens []string
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				action := r.Form.Get("Action")
				w.Header().Set("Content-Type", "application/json")
				if action == tc.writeAction {
					if tc.auto {
						clientTokens = append(clientTokens, r.Form.Get("ClientToken"))
					}
					if atomic.AddInt32(&writeCalls, 1) == 1 {
						writeRdsHTTP400Error(t, w, tc.errorCode, "minor version write rejected")
						return
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"TaskId": 1})
					return
				}
				if action == "DescribeDBInstanceIPArrayList" {
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}}})
					return
				}
				payload, ok := dbInstanceReadStubPayload(action)
				if !ok {
					t.Errorf("unexpected RDS action: %s", action)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if action == "DescribeDBInstanceAttribute" {
					atomic.AddInt32(&attributeCalls, 1)
					attributes := payload["Items"].(map[string]interface{})["DBInstanceAttribute"].([]interface{})[0].(map[string]interface{})
					if tc.auto {
						attributes["Engine"] = "SQLServer"
						attributes["EngineVersion"] = "2019"
						attributes["DBInstanceClass"] = "rds.mssql.s2.large"
						attributes["AutoUpgradeMinorVersion"] = "Manual"
					} else {
						attributes["CurrentKernelVersion"] = "rds_20260228"
					}
				}
				_ = json.NewEncoder(w).Encode(payload)
			})

			newState, applyErr := dbInstanceMinorVersionApply(t, res, state, diff, client)
			assert.Equal(t, tc.wantCalls, atomic.LoadInt32(&writeCalls))
			if tc.wantErr {
				require.Error(t, applyErr)
				assert.Contains(t, applyErr.Error(), tc.writeAction)
				assert.Contains(t, applyErr.Error(), tc.errorCode)
				assert.Zero(t, atomic.LoadInt32(&attributeCalls))
				return
			}
			require.NoError(t, applyErr)
			assert.Positive(t, atomic.LoadInt32(&attributeCalls))
			if tc.auto {
				assert.Equal(t, "Manual", newState.Attributes["auto_upgrade_minor_version"])
				require.Len(t, clientTokens, 2)
				assert.NotEmpty(t, clientTokens[0])
				assert.Equal(t, clientTokens[0], clientTokens[1])
			} else {
				assert.Equal(t, "rds_20260228", newState.Attributes["current_minor_version"])
			}
		})
	}
}

func TestUnitAliCloudDBInstanceMinorVersionPlanApplyLifecycle(t *testing.T) {
	for _, tc := range []struct {
		name           string
		engine         string
		current        string
		previousTarget string
		target         string
		unknown        bool
		wantWrites     int32
		wantCurrent    string
	}{
		{name: "known lower target writes once", current: "rds_20201031", target: "rds_20260228", wantWrites: 1, wantCurrent: "rds_20260228"},
		{name: "known equal target writes nothing", current: "rds_20260228", target: "rds_20260228", wantCurrent: "rds_20260228"},
		{name: "known higher current does not downgrade", current: "rds_20261130", target: "rds_20260228", wantCurrent: "rds_20261130"},
		{name: "unknown lower target writes after resolution", current: "rds_20201031", target: "rds_20260228", unknown: true, wantWrites: 1, wantCurrent: "rds_20260228"},
		{name: "unknown equal target writes nothing after resolution", current: "rds_20260228", target: "rds_20260228", unknown: true, wantCurrent: "rds_20260228"},
		{name: "unknown higher current does not downgrade after resolution", current: "rds_20261130", target: "rds_20260228", unknown: true, wantCurrent: "rds_20261130"},
		{name: "mysql edition change same date writes once", current: "rds_20260228", previousTarget: "rds_20260228", target: "xcluster80_20260228", wantWrites: 1, wantCurrent: "xcluster80_20260228"},
		{name: "postgresql major change same date writes once", engine: "PostgreSQL", current: "rds_postgres_1200_20211030", previousTarget: "rds_postgres_1200_20211030", target: "rds_postgres_1300_20211030", wantWrites: 1, wantCurrent: "rds_postgres_1300_20211030"},
		{name: "postgresql babelfish suffix added same date writes once", engine: "PostgreSQL", current: "rds_postgres_1500_20210101", previousTarget: "rds_postgres_1500_20210101", target: "rds_postgres_1500_20210101_babelfish", wantWrites: 1, wantCurrent: "rds_postgres_1500_20210101_babelfish"},
		{name: "postgresql babelfish suffix removed same date writes once", engine: "PostgreSQL", current: "rds_postgres_1500_20210101_babelfish", previousTarget: "rds_postgres_1500_20210101_babelfish", target: "rds_postgres_1500_20210101", wantWrites: 1, wantCurrent: "rds_postgres_1500_20210101"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := resourceAliCloudDBInstance()
			engine := tc.engine
			engineVersion := "8.0"
			instanceType := "rds.mysql.s2.large"
			if engine == "" {
				engine = "MySQL"
			}
			if engine == "PostgreSQL" {
				engineVersion = "14.0"
				instanceType = "rds.pg.s2.large"
			}
			config := map[string]interface{}{
				"engine":               engine,
				"engine_version":       engineVersion,
				"instance_type":        instanceType,
				"instance_storage":     20,
				"target_minor_version": tc.target,
			}
			planConfig := make(map[string]interface{}, len(config))
			for key, value := range config {
				planConfig[key] = value
			}
			if tc.unknown {
				planConfig["target_minor_version"] = "74D93920-ED26-11E3-AC10-0800200C9A66"
			}
			stateTarget := tc.target
			if tc.previousTarget != "" {
				stateTarget = tc.previousTarget
			}
			if tc.unknown {
				stateTarget = "rds_20201031"
			}
			state := dbInstanceMinorVersionLifecycleState(res, planConfig, stateTarget, tc.current)
			planDiff, err := res.SimpleDiff(context.Background(), state, terraform.NewResourceConfigRaw(planConfig), nil)
			require.NoError(t, err)
			require.NotNil(t, planDiff)
			if tc.wantWrites == 1 && !tc.unknown {
				if tc.previousTarget == "" {
					require.Contains(t, planDiff.Attributes, "current_minor_version")
					assert.True(t, planDiff.Attributes["current_minor_version"].NewComputed)
					assert.NotContains(t, planDiff.Attributes, "target_minor_version")
				} else {
					assert.Contains(t, planDiff.Attributes, "target_minor_version")
					assert.NotContains(t, planDiff.Attributes, "current_minor_version")
				}
			}
			if tc.unknown {
				assert.True(t, planDiff.Attributes["target_minor_version"].NewComputed)
				planDiff = dbInstanceMinorVersionResolvedApplyDiff(res, state, planDiff, config)
				require.Contains(t, planDiff.Attributes, "target_minor_version")
				assert.Equal(t, stateTarget, planDiff.Attributes["target_minor_version"].Old)
				assert.Equal(t, tc.target, planDiff.Attributes["target_minor_version"].New)
				assert.NotContains(t, planDiff.Attributes, "current_minor_version")
			}
			current := tc.current
			var upgradeCalls, attributeCalls int32
			client := dbInstanceMinorVersionLifecycleClient(t, &current, &upgradeCalls, &attributeCalls, "", true)
			newState, applyErr := dbInstanceMinorVersionApply(t, res, state, planDiff, client)
			require.NoError(t, applyErr)
			assert.Equal(t, tc.wantWrites, atomic.LoadInt32(&upgradeCalls))
			require.NotNil(t, newState)
			assert.Equal(t, tc.target, newState.Attributes["target_minor_version"])
			assert.Equal(t, tc.wantCurrent, newState.Attributes["current_minor_version"])
		})
	}
}

func TestUnitAliCloudDBInstanceMinorVersionRefreshOnlyKeepsPinAndObservesDrift(t *testing.T) {
	res := resourceAliCloudDBInstance()
	config := map[string]interface{}{
		"engine":               "MySQL",
		"engine_version":       "8.0",
		"instance_type":        "rds.mysql.s2.large",
		"instance_storage":     20,
		"target_minor_version": "rds_20260228",
	}
	state := dbInstanceMinorVersionLifecycleState(res, config, "rds_20260228", "rds_20201031")
	state.RawConfig = cty.NullVal(res.CoreConfigSchema().ImpliedType())
	current := "rds_20261130"
	var upgradeCalls, attributeCalls int32
	client := dbInstanceMinorVersionLifecycleClient(t, &current, &upgradeCalls, &attributeCalls, "", false)
	d := res.Data(state)
	require.NoError(t, resourceAliCloudDBInstanceRead(d, client))
	assert.Equal(t, "rds_20260228", d.Get("target_minor_version"))
	assert.Equal(t, "rds_20261130", d.Get("current_minor_version"))
	assert.True(t, d.Get("target_minor_version_configured").(bool))
	assert.Equal(t, int32(0), atomic.LoadInt32(&upgradeCalls))
}

func TestUnitAliCloudDBInstanceMinorVersionDeferredUpgradeKeepsObservablePendingDiff(t *testing.T) {
	for _, upgradeTime := range []string{"MaintainTime", "SpecifyTime"} {
		t.Run(upgradeTime, func(t *testing.T) {
			res := resourceAliCloudDBInstance()
			config := map[string]interface{}{
				"engine":               "MySQL",
				"engine_version":       "8.0",
				"instance_type":        "rds.mysql.s2.large",
				"instance_storage":     20,
				"target_minor_version": "rds_20260228",
				"upgrade_time":         upgradeTime,
			}
			if upgradeTime == "SpecifyTime" {
				config["switch_time"] = "2030-01-02T03:04:05Z"
			}
			state := dbInstanceMinorVersionLifecycleState(res, config, "rds_20260228", "rds_20201031")
			diff, err := res.SimpleDiff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
			require.NoError(t, err)
			require.Contains(t, diff.Attributes, "current_minor_version")
			assert.True(t, diff.Attributes["current_minor_version"].NewComputed)
			assert.NotContains(t, diff.Attributes, "target_minor_version")
			require.Contains(t, diff.Attributes, "upgrade_time")
			assert.Equal(t, upgradeTime, diff.Attributes["upgrade_time"].New)
			if upgradeTime == "SpecifyTime" {
				require.Contains(t, diff.Attributes, "switch_time")
				assert.Equal(t, config["switch_time"], diff.Attributes["switch_time"].New)
			}
			current := "rds_20201031"
			var upgradeCalls, attributeCalls int32
			client := dbInstanceMinorVersionLifecycleClient(t, &current, &upgradeCalls, &attributeCalls, "", false)
			newState, applyErr := dbInstanceMinorVersionApply(t, res, state, diff, client)
			require.NoError(t, applyErr)
			assert.Equal(t, int32(1), atomic.LoadInt32(&upgradeCalls))
			assert.Equal(t, int32(3), atomic.LoadInt32(&attributeCalls), "the Running wait, final attribute read and final TDE pre-read are expected; deferred upgrades must not wait for the target")
			assert.Equal(t, "rds_20201031", newState.Attributes["current_minor_version"])
			nextState := newState
			nextState.RawConfig = dbInstanceTargetPlanRawConfig(res, config)
			nextDiff, err := res.SimpleDiff(context.Background(), nextState, terraform.NewResourceConfigRaw(config), nil)
			require.NoError(t, err)
			require.Contains(t, nextDiff.Attributes, "current_minor_version")
			assert.True(t, nextDiff.Attributes["current_minor_version"].NewComputed)
		})
	}
}

func TestUnitAliCloudDBInstanceMinorVersionUncomparableTargetReturnsServiceError(t *testing.T) {
	for _, tc := range []struct {
		name         string
		engine       string
		stateTarget  string
		stateCurrent string
		target       string
	}{
		{name: "malformed target", engine: "MySQL", stateTarget: "rds_20201031", stateCurrent: "rds_20201031", target: "latest"},
		{name: "unsupported engine", engine: "MariaDB", stateTarget: "1", stateCurrent: "1", target: "2"},
		{name: "unavailable current version", engine: "MySQL", stateTarget: "rds_20201031", stateCurrent: "unknown", target: "rds_20260228"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := resourceAliCloudDBInstance()
			config := map[string]interface{}{
				"engine":               tc.engine,
				"engine_version":       "8.0",
				"instance_type":        "rds.mysql.s2.large",
				"instance_storage":     20,
				"target_minor_version": tc.target,
			}
			state := dbInstanceMinorVersionLifecycleState(res, config, tc.stateTarget, tc.stateCurrent)
			diff, err := res.SimpleDiff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
			require.NoError(t, err)
			require.NotNil(t, diff)
			current := tc.stateCurrent
			var upgradeCalls, attributeCalls int32
			client := dbInstanceMinorVersionLifecycleClient(t, &current, &upgradeCalls, &attributeCalls, "IncorrectMinorVersion", false)
			newState, applyErr := dbInstanceMinorVersionApply(t, res, state, diff, client)
			require.Error(t, applyErr)
			assert.Contains(t, applyErr.Error(), "UpgradeDBInstanceKernelVersion")
			assert.Contains(t, applyErr.Error(), "IncorrectMinorVersion")
			assert.Equal(t, int32(1), atomic.LoadInt32(&upgradeCalls))
			assert.Equal(t, tc.stateCurrent, newState.Attributes["current_minor_version"])
		})
	}
}

func TestUnitAliCloudDBInstanceMinorVersionDeferredTaskExistsReturnsError(t *testing.T) {
	for _, upgradeTime := range []string{"MaintainTime", "SpecifyTime"} {
		t.Run(upgradeTime, func(t *testing.T) {
			res := resourceAliCloudDBInstance()
			config := map[string]interface{}{
				"engine":               "MySQL",
				"engine_version":       "8.0",
				"instance_type":        "rds.mysql.s2.large",
				"instance_storage":     20,
				"target_minor_version": "rds_20260228",
				"upgrade_time":         upgradeTime,
			}
			if upgradeTime == "SpecifyTime" {
				config["switch_time"] = "2030-01-02T03:04:05Z"
			}
			state := dbInstanceMinorVersionLifecycleState(res, config, "rds_20201031", "rds_20201031")
			diff, err := res.SimpleDiff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
			require.NoError(t, err)
			require.NotNil(t, diff)
			current := "rds_20201031"
			var upgradeCalls, attributeCalls int32
			client := dbInstanceMinorVersionLifecycleClient(t, &current, &upgradeCalls, &attributeCalls, "TaskExists", false)
			newState, applyErr := dbInstanceMinorVersionApply(t, res, state, diff, client)
			require.Error(t, applyErr)
			assert.Contains(t, applyErr.Error(), "UpgradeDBInstanceKernelVersion")
			assert.Contains(t, applyErr.Error(), "TaskExists")
			assert.Equal(t, int32(1), atomic.LoadInt32(&upgradeCalls))
			assert.Zero(t, atomic.LoadInt32(&attributeCalls))
			assert.Equal(t, "rds_20201031", newState.Attributes["current_minor_version"])
		})
	}
}

func TestUnitAliCloudDBInstanceMinorVersionTaskExistsAndServiceRejection(t *testing.T) {
	for _, tc := range []struct {
		name          string
		errorCode     string
		wantError     bool
		wantAttrCalls int32
	}{
		{name: "TaskExists completes without replay", errorCode: "TaskExists", wantAttrCalls: 4},
		{name: "already latest is returned", errorCode: "InvalidMinorVersionAlreadyLatest", wantError: true},
		{name: "unsupported minor version is returned", errorCode: "IncorrectMinorVersion", wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := resourceAliCloudDBInstance()
			config := map[string]interface{}{
				"engine":               "MySQL",
				"engine_version":       "8.0",
				"instance_type":        "rds.mysql.s2.large",
				"instance_storage":     20,
				"target_minor_version": "rds_20260228",
			}
			state := dbInstanceMinorVersionLifecycleState(res, config, "rds_20260228", "rds_20201031")
			diff, err := res.SimpleDiff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
			require.NoError(t, err)
			require.Contains(t, diff.Attributes, "current_minor_version")
			assert.True(t, diff.Attributes["current_minor_version"].NewComputed)
			assert.NotContains(t, diff.Attributes, "target_minor_version")
			current := "rds_20201031"
			var upgradeCalls, attributeCalls int32
			client := dbInstanceMinorVersionLifecycleClient(t, &current, &upgradeCalls, &attributeCalls, tc.errorCode, tc.errorCode == "TaskExists")
			newState, applyErr := dbInstanceMinorVersionApply(t, res, state, diff, client)
			assert.Equal(t, int32(1), atomic.LoadInt32(&upgradeCalls))
			assert.Equal(t, tc.wantAttrCalls, atomic.LoadInt32(&attributeCalls))
			if tc.wantError {
				require.Error(t, applyErr)
				assert.Contains(t, applyErr.Error(), "UpgradeDBInstanceKernelVersion")
				assert.Contains(t, applyErr.Error(), tc.errorCode)
				return
			}
			require.NoError(t, applyErr)
			assert.Equal(t, "rds_20260228", newState.Attributes["current_minor_version"])
			assert.Equal(t, "rds_20260228", newState.Attributes["target_minor_version"])
		})
	}
}

func TestUnitAliCloudDBInstanceMinorVersionTaskExistsRequiresProgress(t *testing.T) {
	res := resourceAliCloudDBInstance()
	res.Timeouts.Update = schema.DefaultTimeout(6 * time.Second)
	config := map[string]interface{}{
		"engine":               "MySQL",
		"engine_version":       "8.0",
		"instance_type":        "rds.mysql.s2.large",
		"instance_storage":     20,
		"target_minor_version": "rds_20260228",
	}
	state := dbInstanceMinorVersionLifecycleState(res, config, "rds_20260228", "rds_20201031")
	planConfig := make(map[string]interface{}, len(config)+1)
	for key, value := range config {
		planConfig[key] = value
	}
	planConfig["babelfish_config"] = []interface{}{}
	diff, err := res.Diff(context.Background(), state, terraform.NewResourceConfigRaw(planConfig), nil)
	require.NoError(t, err)
	require.False(t, diff.RequiresNew())
	timeouts, ok := diff.Meta[schema.TimeoutKey].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, (6 * time.Second).Nanoseconds(), timeouts[schema.TimeoutUpdate])
	current := "rds_20201031"
	var upgradeCalls, attributeCalls int32
	client := dbInstanceMinorVersionLifecycleClient(t, &current, &upgradeCalls, &attributeCalls, "TaskExists", false)
	_, diags := res.Apply(context.Background(), state, diff, client)
	require.True(t, diags.HasError())
	assert.Contains(t, fmt.Sprint(diags), "waiting for DB instance rm-test kernel version to reach rds_20260228")
	assert.Equal(t, int32(1), atomic.LoadInt32(&upgradeCalls))
	assert.Positive(t, atomic.LoadInt32(&attributeCalls))
}

func TestUnitAliCloudDBInstanceUpgradeKernelVersionRequested(t *testing.T) {
	m := schema.InternalMap(map[string]*schema.Schema{
		"upgrade_db_instance_kernel_version": {Type: schema.TypeBool, Optional: true},
	})
	build := func(t *testing.T, old, new string) *schema.ResourceData {
		t.Helper()
		state := &terraform.InstanceState{ID: "rm-test", Attributes: map[string]string{"upgrade_db_instance_kernel_version": old}}
		cfg := terraform.NewResourceConfigRaw(map[string]interface{}{"upgrade_db_instance_kernel_version": new == "true"})
		diff, err := m.Diff(context.Background(), state, cfg, nil, nil, false)
		require.NoError(t, err)
		d, err := m.Data(state, diff)
		require.NoError(t, err)
		return d
	}
	assert.False(t, upgradeKernelVersionRequested(build(t, "true", "false")), "switching the upgrade flag off must not issue an upgrade request")
	assert.True(t, upgradeKernelVersionRequested(build(t, "false", "true")), "switching the upgrade flag on requests the upgrade")
	assert.False(t, upgradeKernelVersionRequested(build(t, "false", "false")), "an unchanged flag requests nothing")
}

func TestUnitAliCloudDBInstanceIsImmediateKernelVersionUpgrade(t *testing.T) {
	assert.True(t, isImmediateKernelVersionUpgrade(""))
	assert.True(t, isImmediateKernelVersionUpgrade("Immediate"))
	assert.False(t, isImmediateKernelVersionUpgrade("MaintainTime"))
	assert.False(t, isImmediateKernelVersionUpgrade("SpecifyTime"))
}

func TestUnitAliCloudDBInstanceWaitKernelVersionReached(t *testing.T) {
	oldInterval := kernelVersionPollInterval
	kernelVersionPollInterval = time.Millisecond
	t.Cleanup(func() { kernelVersionPollInterval = oldInterval })
	t.Run("exact target", func(t *testing.T) {
		reader := &fakeDBInstanceAttributeReader{responses: []map[string]interface{}{
			{"CurrentKernelVersion": "rds_20201031"},
			{"CurrentKernelVersion": "rds_20260228"},
		}}
		err := waitDBInstanceKernelVersionReached(context.Background(), reader, "rm-test", "MySQL", "rds_20260228", time.Now().Add(10*time.Second))
		require.NoError(t, err)
		assert.Equal(t, 2, reader.calls)
	})
	t.Run("higher than minimum target", func(t *testing.T) {
		reader := &fakeDBInstanceAttributeReader{responses: []map[string]interface{}{
			{"CurrentKernelVersion": "rds_20201031"},
			{"CurrentKernelVersion": "rds_20261231"},
		}}
		err := waitDBInstanceKernelVersionReached(context.Background(), reader, "rm-test", "MySQL", "rds_20260228", time.Now().Add(10*time.Second))
		require.NoError(t, err)
		assert.Equal(t, 2, reader.calls)
	})
	t.Run("equivalent numeric encoding", func(t *testing.T) {
		reader := &fakeDBInstanceAttributeReader{responses: []map[string]interface{}{
			{"CurrentKernelVersion": "15.0.4073.023"},
		}}
		err := waitDBInstanceKernelVersionReached(context.Background(), reader, "rm-test", "SQLServer", "15.0.4073.23", time.Now().Add(10*time.Second))
		require.NoError(t, err)
		assert.Equal(t, 1, reader.calls)
	})
	t.Run("comparable lower makes no progress", func(t *testing.T) {
		reader := &fakeDBInstanceAttributeReader{responses: []map[string]interface{}{
			{"CurrentKernelVersion": "rds_20201031"},
		}}
		err := waitDBInstanceKernelVersionReached(context.Background(), reader, "rm-test", "MySQL", "rds_20260228", time.Now().Add(30*time.Millisecond))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "rds_20260228")
	})
	t.Run("incomparable version remains pending", func(t *testing.T) {
		reader := &fakeDBInstanceAttributeReader{responses: []map[string]interface{}{
			{"CurrentKernelVersion": "not-a-version"},
		}}
		err := waitDBInstanceKernelVersionReached(context.Background(), reader, "rm-test", "MySQL", "rds_20260228", time.Now().Add(30*time.Millisecond))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "rds_20260228")
	})
}
