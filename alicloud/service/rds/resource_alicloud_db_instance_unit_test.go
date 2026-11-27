package rds

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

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
				"CurrentKernelVersion":    "20240101",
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
