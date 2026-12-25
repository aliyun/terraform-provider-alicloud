package validators

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

// ─── helpers ────────────────────────────────────────────────────────────────

func assertNoErrors(t *testing.T, ws []string, errs []error, label string) {
	t.Helper()
	if len(errs) != 0 {
		t.Errorf("%s: expected no errors but got: %v", label, errs)
	}
}

func assertHasErrors(t *testing.T, ws []string, errs []error, label string) {
	t.Helper()
	if len(errs) == 0 {
		t.Errorf("%s: expected errors but got none", label)
	}
}

// Tests for the generic validators moved from the root package; names are
// unchanged from alicloud/validators_test.go.

func TestValidateCIDRNetworkAddress(t *testing.T) {
	validCIDRNetworkAddress := []string{"192.168.10.0/24", "0.0.0.0/0", "10.121.10.0/24"}
	for _, v := range validCIDRNetworkAddress {
		_, errors := ValidateCIDRNetworkAddress(v, "cidr_network_address")
		if len(errors) != 0 {
			t.Fatalf("%q should be a valid cidr network address: %q", v, errors)
		}
	}

	invalidCIDRNetworkAddress := []string{"1.2.3.4", "0x38732/21"}
	for _, v := range invalidCIDRNetworkAddress {
		_, errors := ValidateCIDRNetworkAddress(v, "cidr_network_address")
		if len(errors) == 0 {
			t.Fatalf("%q should be an invalid cidr network address", v)
		}
	}
}

func TestValidateSwitchCIDRNetworkAddress(t *testing.T) {
	validSwitchCIDRNetworkAddress := []string{"192.168.10.0/24", "0.0.0.0/16", "127.0.0.0/29", "10.121.10.0/24"}
	for _, v := range validSwitchCIDRNetworkAddress {
		_, errors := ValidateSwitchCIDRNetworkAddress(v, "switch_cidr_network_address")
		if len(errors) != 0 {
			t.Fatalf("%q should be a valid switch cidr network address: %q", v, errors)
		}
	}

	invalidSwitchCIDRNetworkAddress := []string{"1.2.3.4", "0x38732/21", "10.121.10.0/15", "10.121.10.0/30", "256.121.10.0/22"}
	for _, v := range invalidSwitchCIDRNetworkAddress {
		_, errors := ValidateSwitchCIDRNetworkAddress(v, "switch_cidr_network_address")
		if len(errors) == 0 {
			t.Fatalf("%q should be an invalid switch cidr network address", v)
		}
	}
}

func TestValidateAllowedStringSplitValue(t *testing.T) {
	exceptValues := []string{"aliyun", "alicloud", "alibaba"}
	validValues := "aliyun,alicloud"
	_, errors := ValidateAllowedSplitStringValue(exceptValues, ",")(validValues, "allowvalue")
	if len(errors) != 0 {
		t.Fatalf("%q should be a valid value in %#v: %q", validValues, exceptValues, errors)
	}

	invalidValues := "ali,alidata"
	_, invalidErr := ValidateAllowedSplitStringValue(exceptValues, ",")(invalidValues, "allowvalue")
	if len(invalidErr) == 0 {
		t.Fatalf("%q should be an invalid value", invalidValues)
	}
}

func TestValidateStringConvertInt64(t *testing.T) {
	_, errors := ValidateStringConvertInt64()(math.MaxInt64, "name")
	if len(errors) == 0 {
		t.Fatalf("%d cannot convert to int64", 110)
	}

	_, errors = ValidateStringConvertInt64()("abcd", "name")
	if len(errors) == 0 {
		t.Fatalf("%q cannot convert to int64", "abcd")
	}

	_, errors = ValidateStringConvertInt64()("6666666", "name")
	if len(errors) != 0 {
		t.Fatalf("%q can convert to int64", "666666")
	}

	_, errors = ValidateStringConvertInt64()(strconv.FormatInt(math.MaxInt64, 10), "name")
	if len(errors) != 0 {
		t.Fatalf("%d can convert to int64", math.MaxInt64)
	}

}

func TestValidateIntBetween(t *testing.T) {
	resourceSchemaValidationSkipped = false
	defer func() { resourceSchemaValidationSkipped = false }()

	min := 0
	max := 10
	check := 1
	attribute := "port"
	s, es := IntBetween(min, max)(check, attribute)
	assert.Nil(t, es)
	assert.Nil(t, s)

	check = 20
	s, es = IntBetween(min, max)(check, attribute)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"expected %s to be in the range (%d - %d), got %d %s", attribute, min, max, check, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = IntBetween(min, max)(check, attribute)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected %s to be in the range (%d - %d), got %d", attribute, min, max, check)))
}

func TestValidateNullableIntBetween(t *testing.T) {
	resourceSchemaValidationSkipped = false
	defer func() { resourceSchemaValidationSkipped = false }()

	attribute := "size"
	largeRange := ValidateNullableIntBetween(0, 9007199254740991)
	smallRange := ValidateNullableIntBetween(0, 50)

	// valid values pass regardless of range
	for _, v := range []string{"", "0", "10", "9007199254740991"} {
		s, es := largeRange(v, attribute)
		assert.Nil(t, es, "value %q should be valid", v)
		assert.Nil(t, s, "value %q should not produce warnings", v)
	}

	// format errors are hard errors regardless of skip flag
	hardErrorValues := []string{"abc", "+10", "010", " 10", "1.5", "-0"}
	for _, skip := range []bool{false, true} {
		resourceSchemaValidationSkipped = skip
		for _, v := range hardErrorValues {
			s, es := largeRange(v, attribute)
			assert.NotNil(t, es, "value %q should be a hard error (skip=%v)", v, skip)
			assert.Nil(t, s, "value %q should not produce warnings (skip=%v)", v, skip)
		}
	}

	// range violation with skip disabled: hard error carrying the skip hint
	resourceSchemaValidationSkipped = false
	for _, v := range []string{"-1", "51"} {
		s, es := smallRange(v, attribute)
		assert.NotNil(t, es, "value %q should be a range error", v)
		assert.Nil(t, s)
		assert.True(t, strings.Contains(es[0].Error(), skipResourceSchemaValidationWarning))
		assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
			"expected %s to be in the range (%d - %d), got %s", attribute, 0, 50, v)))
	}

	// range violation with skip enabled: downgraded to a warning
	resourceSchemaValidationSkipped = true
	for _, v := range []string{"-1", "51"} {
		s, es := smallRange(v, attribute)
		assert.Nil(t, es, "value %q should be downgraded to a warning", v)
		assert.NotNil(t, s)
		assert.True(t, strings.Contains(s[0], fmt.Sprintf(
			"expected %s to be in the range (%d - %d), got %s", attribute, 0, 50, v)))
	}

	// canonical form check is never downgraded even with skip enabled
	s, es := smallRange("+10", attribute)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), "canonical decimal integer string"))

	// non-string input is a hard error
	resourceSchemaValidationSkipped = false
	s, es = smallRange(10, attribute)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf("expected type of %s to be string", attribute)))
}

func TestValidateNullableBool(t *testing.T) {
	resourceSchemaValidationSkipped = false
	defer func() { resourceSchemaValidationSkipped = false }()

	attribute := "enabled"

	// valid values
	for _, v := range []string{"", "true", "false"} {
		s, es := ValidateNullableBool(v, attribute)
		assert.Nil(t, es, "value %q should be valid", v)
		assert.Nil(t, s, "value %q should not produce warnings", v)
	}

	// invalid values with skip disabled: error carrying the skip hint
	for _, v := range []string{"True", "FALSE", "1", "0", "yes"} {
		s, es := ValidateNullableBool(v, attribute)
		assert.NotNil(t, es, "value %q should be an error", v)
		assert.Nil(t, s)
		assert.True(t, strings.Contains(es[0].Error(), skipResourceSchemaValidationWarning))
		assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
			"expected %s to be an empty string or lowercase \"true\"/\"false\", got %s", attribute, v)))
	}

	// invalid value with skip enabled: downgraded to a warning
	resourceSchemaValidationSkipped = true
	s, es := ValidateNullableBool("True", attribute)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected %s to be an empty string or lowercase \"true\"/\"false\", got %s", attribute, "True")))

	// non-string input is a hard error even with skip enabled
	s, es = ValidateNullableBool(1, attribute)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf("expected type of %s to be string", attribute)))
}

func TestValidateIntAtLeast(t *testing.T) {
	resourceSchemaValidationSkipped = false

	limit := 10
	v := 10
	k := "port"
	s, es := IntAtLeast(limit)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = 2
	s, es = IntAtLeast(limit)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"expected %s to be at least (%d), got %d %s", k, limit, v, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = IntAtLeast(limit)(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected %s to be at least (%d), got %d", k, limit, v)))
}

func TestValidateIntAtMost(t *testing.T) {
	resourceSchemaValidationSkipped = false

	limit := 10
	v := 10
	k := "port"
	s, es := IntAtMost(limit)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = 20
	s, es = IntAtMost(limit)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"expected %s to be at most (%d), got %d %s", k, limit, v, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = IntAtMost(limit)(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected %s to be at most (%d), got %d", k, limit, v)))
}

func TestValidateIntInSlice(t *testing.T) {
	resourceSchemaValidationSkipped = false

	limit := []int{1, 3, 6, 9, 12}
	v := 6
	k := "period"
	s, es := IntInSlice(limit)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = 10
	s, es = IntInSlice(limit)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"expected %s to be one of %v, got %d %s", k, limit, v, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = IntInSlice(limit)(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected %s to be one of %v, got %d", k, limit, v)))
}

func TestValidateStringInSlice(t *testing.T) {
	resourceSchemaValidationSkipped = false

	limit := []string{"IPV4", "IPV6"}
	v := "IPV4"
	k := "ip_type"
	s, es := StringInSlice(limit, false)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = "IPV4"
	s, es = StringInSlice(limit, true)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = "IPV5"
	s, es = StringInSlice(limit, false)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"expected %s to be one of %v, got %s %s", k, limit, v, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = StringInSlice(limit, false)(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected %s to be one of %v, got %s", k, limit, v)))
}

func TestValidateStringLenBetween(t *testing.T) {
	resourceSchemaValidationSkipped = false

	min := 2
	max := 10
	v := "tf-testAcc"
	k := "name"
	s, es := StringLenBetween(min, max)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = "tf-testAcc-update"
	s, es = StringLenBetween(min, max)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"expected length of %s to be in the range (%d - %d), got %s %s", k, min, max, v, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = StringLenBetween(min, max)(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected length of %s to be in the range (%d - %d), got %s", k, min, max, v)))
}

func TestValidateStringMatch(t *testing.T) {
	resourceSchemaValidationSkipped = false

	limit := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_.-]{1,127}$`)
	message := "The name must be 2 to 128 characters in length, and must start with a letter. It can contain digits, periods (.), underscores (_), and hyphens (-)."
	v := "tf-testAcc"
	k := "name"
	s, es := StringMatch(limit, message)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = "tf-#testAcc-update"
	s, es = StringMatch(limit, message)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"invalid value for %s (%s) %s", k, message, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = StringMatch(limit, message)(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"invalid value for %s (%s)", k, message)))

	resourceSchemaValidationSkipped = false
	v = "tf-#testAcc-update"
	s, es = StringMatch(limit, "")(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"expected value of %s to match regular expression %q %s", k, limit, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = StringMatch(limit, "")(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected value of %s to match regular expression %q", k, limit)))
}

func TestValidateStringDoesNotMatch(t *testing.T) {
	resourceSchemaValidationSkipped = false

	limit := regexp.MustCompile(`(^http://.*)|(^https://.*)`)
	message := "It must cannot start with `https://`, `https://`"
	v := "tf-testAcc"
	k := "name"
	s, es := StringDoesNotMatch(limit, message)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = "http://tf-testAcc-update.com"
	s, es = StringDoesNotMatch(limit, message)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"invalid value for %s (%s) %s", k, message, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = StringDoesNotMatch(limit, message)(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"invalid value for %s (%s)", k, message)))

	resourceSchemaValidationSkipped = false
	v = "http://tf-testAcc-update.com"
	s, es = StringDoesNotMatch(limit, "")(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"expected value of %s to not match regular expression %q %s", k, limit, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = StringDoesNotMatch(limit, "")(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected value of %s to not match regular expression %q", k, limit)))
}

func TestValidateFloatBetween(t *testing.T) {
	resourceSchemaValidationSkipped = false

	min := 2.1
	max := 10.9
	v := 5.3
	k := "weight"
	s, es := FloatBetween(min, max)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = 1.1
	s, es = FloatBetween(min, max)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"expected %s to be in the range (%f - %f), got %f %s", k, min, max, v, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = FloatBetween(min, max)(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected %s to be in the range (%f - %f), got %f", k, min, max, v)))
}

func TestValidateFloatAtLeast(t *testing.T) {
	resourceSchemaValidationSkipped = false

	limit := 2.1
	v := 5.3
	k := "weight"
	s, es := FloatAtLeast(limit)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = 1
	s, es = FloatAtLeast(limit)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"expected %s to be at least (%f), got %f %s", k, limit, v, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = FloatAtLeast(limit)(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected %s to be at least (%f), got %f", k, limit, v)))
}

func TestValidateFloatAtMost(t *testing.T) {
	resourceSchemaValidationSkipped = false

	limit := 10.9
	v := 5.3
	k := "weight"
	s, es := FloatAtMost(limit)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = 20
	s, es = FloatAtMost(limit)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"expected %s to be at most (%f), got %f %s", k, limit, v, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = FloatAtMost(limit)(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected %s to be at most (%f), got %f", k, limit, v)))
}

func TestValidateStringDoesNotContainAny(t *testing.T) {
	resourceSchemaValidationSkipped = false

	limit := ",."
	v := "tf-testAcc"
	k := "name"
	s, es := StringDoesNotContainAny(limit)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = "tf-test,Acce"
	s, es = StringDoesNotContainAny(limit)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"expected value of %s to not contain any of %q %s", k, limit, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = StringDoesNotContainAny(limit)(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"expected value of %s to not contain any of %q", k, limit)))
}

func TestValidateRFC3339TimeString(t *testing.T) {
	resourceSchemaValidationSkipped = false

	v := "2023-07-26T23:50:22Z"
	k := "auto_release_time"
	s, es := ValidateRFC3339TimeString(false)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = "2023-07-26T23:50:22Z07:09"
	s, es = ValidateRFC3339TimeString(false)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"%q: invalid RFC3339 timestamp %s", k, skipResourceSchemaValidationWarning)))

	v = ""
	s, es = ValidateRFC3339TimeString(false)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"%q: invalid RFC3339 timestamp %s", k, skipResourceSchemaValidationWarning)))

	s, es = ValidateRFC3339TimeString(true)(v, k)
	assert.Nil(t, es)
	assert.Nil(t, s)

	v = "2023-07-26T23:50Z"
	s, es = ValidateRFC3339TimeString(false)(v, k)
	assert.NotNil(t, es)
	assert.Nil(t, s)
	assert.True(t, strings.Contains(es[0].Error(), fmt.Sprintf(
		"%q: invalid RFC3339 timestamp %s", k, skipResourceSchemaValidationWarning)))

	resourceSchemaValidationSkipped = true
	s, es = ValidateRFC3339TimeString(false)(v, k)
	assert.Nil(t, es)
	assert.NotNil(t, s)
	assert.True(t, strings.Contains(s[0], fmt.Sprintf(
		"%q: invalid RFC3339 timestamp", k)))
}

// ─── TestUnitCommon* ─────────────────────────────────────────────────────────

func TestUnitCommonNormalizeYamlString(t *testing.T) {
	testCases := []struct {
		name        string
		input       interface{}
		expectError bool
		expectEmpty bool
		description string
	}{
		{
			name:        "Nil_Input",
			input:       nil,
			expectError: false,
			expectEmpty: true,
			description: "nil input should return empty string without error",
		},
		{
			name:        "Empty_String",
			input:       "",
			expectError: false,
			expectEmpty: true,
			description: "empty string should return empty string without error",
		},
		{
			name:        "Valid_Simple_YAML",
			input:       "key: value",
			expectError: false,
			description: "valid simple YAML should normalize without error",
		},
		{
			name:        "Valid_Multi_Key_YAML",
			input:       "name: alice\nage: 30",
			expectError: false,
			description: "valid multi-key YAML should normalize without error",
		},
		{
			name:        "Invalid_YAML",
			input:       "key: :\n  bad: [unclosed",
			expectError: true,
			description: "invalid YAML should return error",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NormalizeYamlString(tc.input)
			if tc.expectError {
				assert.Error(t, err, tc.description)
			} else {
				assert.NoError(t, err, tc.description)
				if tc.expectEmpty {
					assert.Equal(t, "", result)
				}
			}
		})
	}
}

func TestUnitCommonNormalizeJsonString(t *testing.T) {
	testCases := []struct {
		name        string
		input       interface{}
		expectError bool
		expectEmpty bool
		description string
	}{
		{
			name:        "Nil_Input",
			input:       nil,
			expectError: false,
			expectEmpty: true,
			description: "nil input should return empty string without error",
		},
		{
			name:        "Empty_String",
			input:       "",
			expectError: false,
			expectEmpty: true,
			description: "empty string should return empty string without error",
		},
		{
			name:        "Valid_Object",
			input:       `{"key":"value","num":42}`,
			expectError: false,
			description: "valid JSON object should normalize without error",
		},
		{
			name:        "Valid_Array",
			input:       `["a","b","c"]`,
			expectError: false,
			description: "valid JSON array should normalize without error",
		},
		{
			name:        "Valid_Unordered_Keys",
			input:       `{"b":2,"a":1}`,
			expectError: false,
			description: "JSON with unordered keys should normalize without error",
		},
		{
			name:        "Invalid_JSON",
			input:       `{"key": value_without_quotes}`,
			expectError: true,
			description: "invalid JSON should return error",
		},
		{
			name:        "Invalid_Truncated",
			input:       `{"key":`,
			expectError: true,
			description: "truncated JSON should return error",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NormalizeJsonString(tc.input)
			if tc.expectError {
				assert.Error(t, err, tc.description)
				assert.NotEmpty(t, result, "on error the original string should be returned")
			} else {
				assert.NoError(t, err, tc.description)
				if tc.expectEmpty {
					assert.Equal(t, "", result)
				} else {
					assert.NotEmpty(t, result)
				}
			}
		})
	}
}

func TestUnitCommonValidateYamlString(t *testing.T) {
	testCases := []struct {
		name        string
		value       string
		expectError bool
		description string
	}{
		{
			name:        "Valid_YAML",
			value:       "key: value",
			expectError: false,
			description: "valid YAML should produce no error",
		},
		{
			name:        "Valid_Empty_String",
			value:       "",
			expectError: false,
			description: "empty string is allowed (normalizes to empty)",
		},
		{
			name:        "Valid_Complex_YAML",
			value:       "server:\n  host: localhost\n  port: 8080",
			expectError: false,
			description: "complex YAML should be valid",
		},
		{
			name:        "Invalid_YAML",
			value:       "key: :\n  bad: [unclosed",
			expectError: true,
			description: "invalid YAML should produce an error",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ws, errors := ValidateYamlString(tc.value, "yaml_field")
			assert.Empty(t, ws)
			if tc.expectError {
				assertHasErrors(t, ws, errors, tc.description)
				assert.Contains(t, errors[0].Error(), "invalid YAML")
			} else {
				assertNoErrors(t, ws, errors, tc.description)
			}
		})
	}
}

func TestUnitCommonValidateNormalName(t *testing.T) {
	testCases := []struct {
		name        string
		value       string
		expectError bool
		description string
	}{
		{
			name:        "Valid_Min_Length",
			value:       "ab",
			expectError: false,
			description: "name of exactly 2 chars is valid",
		},
		{
			name:        "Valid_Max_Length",
			value:       strings.Repeat("a", 128),
			expectError: false,
			description: "name of exactly 128 chars is valid",
		},
		{
			name:        "Valid_Normal",
			value:       "my-resource-name",
			expectError: false,
			description: "normal name should be valid",
		},
		{
			name:        "Invalid_Too_Short",
			value:       "a",
			expectError: true,
			description: "name of 1 char is below minimum (2)",
		},
		{
			name:        "Invalid_Too_Long",
			value:       strings.Repeat("a", 129),
			expectError: true,
			description: "name of 129 chars exceeds maximum (128)",
		},
		{
			name:        "Invalid_HTTP_Prefix",
			value:       "http://example.com",
			expectError: true,
			description: "name starting with http:// is invalid",
		},
		{
			name:        "Invalid_HTTPS_Prefix",
			value:       "https://example.com",
			expectError: true,
			description: "name starting with https:// is invalid",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ws, errors := ValidateNormalName(tc.value, "name")
			assert.Empty(t, ws)
			if tc.expectError {
				assertHasErrors(t, ws, errors, tc.description)
			} else {
				assertNoErrors(t, ws, errors, tc.description)
			}
		})
	}
}

func TestUnitCommonStringLenAtLeast(t *testing.T) {
	// Reset to default (no-skip) before each subtest.
	t.Run("Error_Mode", func(t *testing.T) {
		resourceSchemaValidationSkipped = false
		validate := StringLenAtLeast(5)

		testCases := []struct {
			name        string
			value       interface{}
			expectError bool
			expectWarn  bool
			description string
		}{
			{
				name:        "Valid_Exact_Min",
				value:       "hello",
				expectError: false,
				description: "string of exactly min length should be valid",
			},
			{
				name:        "Valid_Above_Min",
				value:       "hello world",
				expectError: false,
				description: "string longer than min should be valid",
			},
			{
				name:        "Invalid_Too_Short",
				value:       "hi",
				expectError: true,
				description: "string shorter than min should produce an error",
			},
			{
				name:        "Invalid_Empty",
				value:       "",
				expectError: true,
				description: "empty string is shorter than min",
			},
			{
				name:        "Invalid_Only_Whitespace",
				value:       "   ",
				expectError: true,
				description: "whitespace-only string trims to empty → shorter than min",
			},
			{
				name:        "Invalid_Wrong_Type",
				value:       12345,
				expectError: true,
				description: "non-string type should produce an error",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				ws, es := validate(tc.value, "field")
				if tc.expectError {
					assert.NotEmpty(t, es, tc.description)
				} else {
					assert.Empty(t, es, tc.description)
					assert.Empty(t, ws)
				}
			})
		}
	})

	t.Run("Warn_Mode", func(t *testing.T) {
		resourceSchemaValidationSkipped = true
		defer func() { resourceSchemaValidationSkipped = false }()
		validate := StringLenAtLeast(5)

		ws, es := validate("hi", "field")
		assert.Empty(t, es, "In skip mode, errors should be downgraded to warnings")
		assert.NotEmpty(t, ws, "In skip mode, violation should produce a warning")
		assert.Contains(t, ws[0], "expected length of")
	})
}

func TestUnitCommonStringLenBetweenRune(t *testing.T) {
	t.Run("Error_Mode", func(t *testing.T) {
		resourceSchemaValidationSkipped = false
		validate := StringLenBetweenRune(0, 4)

		testCases := []struct {
			name        string
			value       interface{}
			expectError bool
			description string
		}{
			{
				name:        "Valid_Empty",
				value:       "",
				expectError: false,
				description: "empty string is within the 0-4 rune range",
			},
			{
				name:        "Valid_ASCII_Max",
				value:       "abcd",
				expectError: false,
				description: "4 ASCII runes equal the max",
			},
			{
				name:        "Valid_CJK_Max",
				value:       "中文名称",
				expectError: false,
				description: "4 CJK runes equal the max although they occupy 12 bytes",
			},
			{
				name:        "Invalid_ASCII_Too_Long",
				value:       "abcde",
				expectError: true,
				description: "5 ASCII runes exceed the max",
			},
			{
				name:        "Invalid_CJK_Too_Long",
				value:       "中文名称超",
				expectError: true,
				description: "5 CJK runes exceed the max",
			},
			{
				name:        "Invalid_Wrong_Type",
				value:       12345,
				expectError: true,
				description: "non-string type should produce an error",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				ws, es := validate(tc.value, "field")
				if tc.expectError {
					assert.NotEmpty(t, es, tc.description)
				} else {
					assert.Empty(t, es, tc.description)
					assert.Empty(t, ws)
				}
			})
		}
	})

	t.Run("Warn_Mode", func(t *testing.T) {
		resourceSchemaValidationSkipped = true
		defer func() { resourceSchemaValidationSkipped = false }()
		validate := StringLenBetweenRune(0, 4)

		ws, es := validate("中文名称超", "field")
		assert.Empty(t, es, "In skip mode, errors should be downgraded to warnings")
		assert.NotEmpty(t, ws, "In skip mode, violation should produce a warning")
		assert.Contains(t, ws[0], "expected length of")
	})
}

func TestUnitCommonValidateDBConnectionPort(t *testing.T) {
	testCases := []struct {
		name        string
		value       string
		expectError bool
		description string
	}{
		{
			name:        "Empty_String",
			value:       "",
			expectError: false,
			description: "empty string is allowed (no validation)",
		},
		{
			name:        "Valid_Boundary_Low",
			value:       "1000",
			expectError: false,
			description: "port 1000 is the minimum valid value",
		},
		{
			name:        "Valid_Boundary_High",
			value:       "5999",
			expectError: false,
			description: "port 5999 is the maximum valid value",
		},
		{
			name:        "Valid_Middle",
			value:       "3306",
			expectError: false,
			description: "port 3306 (MySQL default) should be valid",
		},
		{
			name:        "Invalid_Below_Min",
			value:       "999",
			expectError: true,
			description: "port 999 is below minimum (1000)",
		},
		{
			name:        "Invalid_Above_Max",
			value:       "6000",
			expectError: true,
			description: "port 6000 is above maximum (5999)",
		},
		{
			name:        "Invalid_Zero",
			value:       "0",
			expectError: true,
			description: "port 0 is below minimum",
		},
		{
			name:        "Invalid_Non_Numeric",
			value:       "abc",
			expectError: true,
			description: "non-numeric string should produce parse error",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ws, errors := ValidateDBConnectionPort(tc.value, "port")
			assert.Empty(t, ws)
			if tc.expectError {
				assertHasErrors(t, ws, errors, tc.description)
			} else {
				assertNoErrors(t, ws, errors, tc.description)
			}
		})
	}
}

func TestUnitCommonIntBetween(t *testing.T) {
	validate := IntBetween(10, 100)

	testCases := []struct {
		name        string
		value       interface{}
		expectError bool
		description string
	}{
		{
			name:        "Valid_Min",
			value:       10,
			expectError: false,
			description: "minimum value should be valid",
		},
		{
			name:        "Valid_Max",
			value:       100,
			expectError: false,
			description: "maximum value should be valid",
		},
		{
			name:        "Valid_Middle",
			value:       55,
			expectError: false,
			description: "value in middle of range should be valid",
		},
		{
			name:        "Invalid_Below_Min",
			value:       9,
			expectError: true,
			description: "value below minimum should be invalid",
		},
		{
			name:        "Invalid_Above_Max",
			value:       101,
			expectError: true,
			description: "value above maximum should be invalid",
		},
		{
			name:        "Invalid_Wrong_Type",
			value:       "50",
			expectError: true,
			description: "string instead of int should be invalid",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ws, errors := validate(tc.value, "count")
			assert.Empty(t, ws)
			if tc.expectError {
				assert.NotEmpty(t, errors, tc.description)
			} else {
				assert.Empty(t, errors, tc.description)
			}
		})
	}
}

func TestUnitCommonUpperLowerCaseDiffSuppressFunc(t *testing.T) {
	testCases := []struct {
		name        string
		oldValue    string
		newValue    string
		expected    bool
		description string
	}{
		{
			name:        "Same_Case_Insensitive",
			oldValue:    "MySQL",
			newValue:    "mysql",
			expected:    true,
			description: "Same string different case should suppress diff",
		},
		{
			name:        "Different_String",
			oldValue:    "MySQL",
			newValue:    "PostgreSQL",
			expected:    false,
			description: "Different strings should not suppress diff",
		},
		{
			name:        "Same_String_Same_Case",
			oldValue:    "MySQL",
			newValue:    "MySQL",
			expected:    true,
			description: "Same string same case should suppress diff",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, map[string]*schema.Schema{}, map[string]interface{}{})

			result := UpperLowerCaseDiffSuppressFunc("key", tc.oldValue, tc.newValue, d)
			assert.Equal(t, tc.expected, result, tc.description)
		})
	}
}

func TestUnitCommonIPv6CidrDiffSuppressFunc(t *testing.T) {
	testCases := []struct {
		name        string
		oldValue    string
		newValue    string
		expected    bool
		description string
	}{
		{
			name:        "Same_Expanded_Form",
			oldValue:    "2001:0db8:0000:0000:0000:0000:0000:0000/32",
			newValue:    "2001:0db8:0000:0000:0000:0000:0000:0000/32",
			expected:    true,
			description: "Identical IPv6 CIDRs should suppress diff",
		},
		{
			name:        "Expanded_And_Compressed",
			oldValue:    "2001:0db8:0000:0000:0000:0000:0000:0000/32",
			newValue:    "2001:db8::/32",
			expected:    true,
			description: "Expanded and compressed IPv6 CIDRs are equivalent",
		},
		{
			name:        "Compressed_And_Expanded",
			oldValue:    "2001:db8::/32",
			newValue:    "2001:0db8:0000:0000:0000:0000:0000:0000/32",
			expected:    true,
			description: "Compressed and expanded IPv6 CIDRs are equivalent",
		},
		{
			name:        "Different_Letter_Case",
			oldValue:    "2001:DB8::/32",
			newValue:    "2001:db8::/32",
			expected:    true,
			description: "IPv6 CIDRs differing only in letter case are equivalent",
		},
		{
			name:        "Different_Prefix_Length",
			oldValue:    "2001:db8::/32",
			newValue:    "2001:db8::/48",
			expected:    false,
			description: "IPv6 CIDRs with different prefix lengths should not suppress diff",
		},
		{
			name:        "Different_Network",
			oldValue:    "2001:db8::/32",
			newValue:    "2001:db9::/32",
			expected:    false,
			description: "Different IPv6 networks should not suppress diff",
		},
		{
			name:        "Host_Bits_Ignored",
			oldValue:    "2001:db8::1/32",
			newValue:    "2001:db8::/32",
			expected:    true,
			description: "IPv6 CIDRs are compared by network address and mask",
		},
		{
			name:        "IPv4_Same_Form",
			oldValue:    "10.0.0.0/8",
			newValue:    "10.0.0.0/8",
			expected:    true,
			description: "Identical IPv4 CIDRs should suppress diff",
		},
		{
			name:        "IPv4_Equivalent_Different_Form",
			oldValue:    "10.0.0.0/8",
			newValue:    "10.0.0.1/8",
			expected:    false,
			description: "IPv4 CIDRs keep the default diff behavior",
		},
		{
			name:        "IPv4_And_IPv6",
			oldValue:    "10.0.0.0/8",
			newValue:    "2001:db8::/32",
			expected:    false,
			description: "IPv4 and IPv6 CIDRs are never equivalent",
		},
		{
			name:        "Invalid_Old_Cidr",
			oldValue:    "not-a-cidr",
			newValue:    "2001:db8::/32",
			expected:    false,
			description: "Invalid CIDR should not suppress diff",
		},
		{
			name:        "Invalid_New_Cidr",
			oldValue:    "2001:db8::/32",
			newValue:    "not-a-cidr",
			expected:    false,
			description: "Invalid CIDR should not suppress diff",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, map[string]*schema.Schema{}, map[string]interface{}{})

			result := IPv6CidrDiffSuppressFunc("key", tc.oldValue, tc.newValue, d)
			assert.Equal(t, tc.expected, result, tc.description)
		})
	}
}
