//nolint:all
package main

import (
	"fmt"
	"strings"
	"testing"
)

// TestNewRequiredFieldDetection tests if we can detect new required fields
func TestNewRequiredFieldDetection(t *testing.T) {
	oldAttrs := map[string]map[string]interface{}{
		"field1": {
			"Name":     "field1",
			"Type":     "TypeString",
			"Optional": true,
		},
	}

	newAttrs := map[string]map[string]interface{}{
		"field1": {
			"Name":     "field1",
			"Type":     "TypeString",
			"Optional": true,
		},
		"new_required_field": {
			"Name":     "new_required_field",
			"Type":     "TypeBool",
			"Required": true,
		},
	}

	hasBreaking := IsBreakingChange(oldAttrs, newAttrs)
	if !hasBreaking {
		t.Error("Expected breaking change for new required field, but got none")
	} else {
		fmt.Println("✓ Test passed: New required field detected")
	}
}

// TestAttributeDeletion tests if we can detect attribute deletion
func TestAttributeDeletion(t *testing.T) {
	oldAttrs := map[string]map[string]interface{}{
		"field1": {
			"Name":     "field1",
			"Type":     "TypeString",
			"Optional": true,
		},
		"field2": {
			"Name":     "field2",
			"Type":     "TypeString",
			"Optional": true,
		},
	}

	newAttrs := map[string]map[string]interface{}{
		"field1": {
			"Name":     "field1",
			"Type":     "TypeString",
			"Optional": true,
		},
	}

	hasBreaking := IsBreakingChange(oldAttrs, newAttrs)
	if !hasBreaking {
		t.Error("Expected breaking change for attribute deletion, but got none")
	} else {
		fmt.Println("✓ Test passed: Attribute deletion detected")
	}
}

// TestOptionalToRequired tests if we can detect optional->required change
func TestOptionalToRequired(t *testing.T) {
	oldAttrs := map[string]map[string]interface{}{
		"field1": {
			"Name":     "field1",
			"Type":     "TypeString",
			"Optional": true,
		},
	}

	newAttrs := map[string]map[string]interface{}{
		"field1": {
			"Name":     "field1",
			"Type":     "TypeString",
			"Required": true,
		},
	}

	hasBreaking := IsBreakingChange(oldAttrs, newAttrs)
	if !hasBreaking {
		t.Error("Expected breaking change for optional->required, but got none")
	} else {
		fmt.Println("✓ Test passed: Optional->Required detected")
	}
}

// TestTypeChange tests if we can detect type changes
func TestTypeChange(t *testing.T) {
	oldAttrs := map[string]map[string]interface{}{
		"count_field": {
			"Name":     "count_field",
			"Type":     "TypeInt",
			"Optional": true,
		},
	}

	newAttrs := map[string]map[string]interface{}{
		"count_field": {
			"Name":     "count_field",
			"Type":     "TypeString",
			"Optional": true,
		},
	}

	hasBreaking := IsBreakingChange(oldAttrs, newAttrs)
	if !hasBreaking {
		t.Error("Expected breaking change for type change, but got none")
	} else {
		fmt.Println("✓ Test passed: Type change detected")
	}
}

// TestForceNewAdded tests if we can detect ForceNew being added
func TestForceNewAdded(t *testing.T) {
	oldAttrs := map[string]map[string]interface{}{
		"field1": {
			"Name":     "field1",
			"Type":     "TypeString",
			"Optional": true,
		},
	}

	newAttrs := map[string]map[string]interface{}{
		"field1": {
			"Name":     "field1",
			"Type":     "TypeString",
			"Optional": true,
			"ForceNew": true,
		},
	}

	hasBreaking := IsBreakingChange(oldAttrs, newAttrs)
	if !hasBreaking {
		t.Error("Expected breaking change for ForceNew added, but got none")
	} else {
		fmt.Println("✓ Test passed: ForceNew addition detected")
	}
}

// TestSafeChange tests if safe changes are allowed
func TestSafeChange(t *testing.T) {
	oldAttrs := map[string]map[string]interface{}{
		"field1": {
			"Name":     "field1",
			"Type":     "TypeString",
			"Required": true,
		},
	}

	newAttrs := map[string]map[string]interface{}{
		"field1": {
			"Name":     "field1",
			"Type":     "TypeString",
			"Required": true,
		},
		"new_optional_field": {
			"Name":     "new_optional_field",
			"Type":     "TypeString",
			"Optional": true,
		},
	}

	hasBreaking := IsBreakingChange(oldAttrs, newAttrs)
	if hasBreaking {
		t.Error("Expected no breaking change for new optional field, but got one")
	} else {
		fmt.Println("✓ Test passed: New optional field allowed")
	}
}

// TestRetryCodeRemoval tests if retry error code removal is detected
func TestRetryCodeRemoval(t *testing.T) {
	oldCodes := map[string]map[string]struct{}{
		"CreateInstance": {
			"Throttling":         {},
			"ServiceUnavailable": {},
			"OperationConflict":  {},
		},
	}

	newCodes := map[string]map[string]struct{}{
		"CreateInstance": {
			"Throttling":         {},
			"ServiceUnavailable": {},
		},
	}

	hasBreaking := IsRetryCodeBreaking(oldCodes, newCodes)
	if !hasBreaking {
		t.Error("Expected breaking change for retry code removal, but got none")
	} else {
		fmt.Println("✓ Test passed: Retry code removal detected")
	}
}

// TestRetryCodeAddition tests if adding retry error codes is allowed (safe change)
func TestRetryCodeAddition(t *testing.T) {
	oldCodes := map[string]map[string]struct{}{
		"CreateInstance": {
			"Throttling": {},
		},
	}

	newCodes := map[string]map[string]struct{}{
		"CreateInstance": {
			"Throttling":         {},
			"ServiceUnavailable": {},
			"OperationConflict":  {},
		},
	}

	hasBreaking := IsRetryCodeBreaking(oldCodes, newCodes)
	if hasBreaking {
		t.Error("Expected no breaking change for retry code addition, but got one")
	} else {
		fmt.Println("✓ Test passed: Retry code addition allowed")
	}
}

// TestRetryCodeCompleteRemoval tests if complete removal of IsExpectedErrors is detected
func TestRetryCodeCompleteRemoval(t *testing.T) {
	oldCodes := map[string]map[string]struct{}{
		"CreateInstance": {
			"Throttling":         {},
			"ServiceUnavailable": {},
		},
	}

	newCodes := map[string]map[string]struct{}{
		// CreateInstance completely removed
	}

	hasBreaking := IsRetryCodeBreaking(oldCodes, newCodes)
	if !hasBreaking {
		t.Error("Expected breaking change for complete retry code removal, but got none")
	} else {
		fmt.Println("✓ Test passed: Complete retry code removal detected")
	}
}

// TestRetryCodeParsingFromContent tests parsing retry codes from actual Go code
func TestRetryCodeParsingFromContent(t *testing.T) {
	content := `
package alicloud

func resourceCreate(d *schema.ResourceData) error {
	action := "CreateInstance"
	if err := client.DoAction(action); err != nil {
		if IsExpectedErrors(err, []string{"Throttling", "ServiceUnavailable"}) {
			return resource.RetryableError(err)
		}
		return err
	}
	
	action = "DescribeInstance"
	if err := client.DoAction(action); err != nil {
		if IsExpectedErrors(err, []string{"NotFound", "InvalidId"}) {
			return resource.RetryableError(err)
		}
		return err
	}
	return nil
}
`

	codes := ParseRetryErrorCodesFromContent(content)

	// Should have 2 APIs
	if len(codes) != 2 {
		t.Errorf("Expected 2 APIs, got %d", len(codes))
		return
	}

	// Check CreateInstance codes
	if createCodes, ok := codes["CreateInstance"]; ok {
		if len(createCodes) != 2 {
			t.Errorf("Expected 2 codes for CreateInstance, got %d", len(createCodes))
		}
		if _, ok := createCodes["Throttling"]; !ok {
			t.Error("Expected Throttling code for CreateInstance")
		}
		if _, ok := createCodes["ServiceUnavailable"]; !ok {
			t.Error("Expected ServiceUnavailable code for CreateInstance")
		}
	} else {
		t.Error("CreateInstance not found in parsed codes")
	}

	// Check DescribeInstance codes
	if describeCodes, ok := codes["DescribeInstance"]; ok {
		if len(describeCodes) != 2 {
			t.Errorf("Expected 2 codes for DescribeInstance, got %d", len(describeCodes))
		}
		if _, ok := describeCodes["NotFound"]; !ok {
			t.Error("Expected NotFound code for DescribeInstance")
		}
		if _, ok := describeCodes["InvalidId"]; !ok {
			t.Error("Expected InvalidId code for DescribeInstance")
		}
	} else {
		t.Error("DescribeInstance not found in parsed codes")
	}

	fmt.Println("✓ Test passed: Retry code parsing from content")
}

// generateExtremeDistanceContent creates test content with 1000 lines between action definition and IsExpectedErrors call
func generateExtremeDistanceContent() string {
	var content strings.Builder

	// Action definition at the beginning
	content.WriteString(`action := "CreateTrail"
var request map[string]interface{}
var response map[string]interface{}
query := make(map[string]interface{})
var err error
request = make(map[string]interface{})

`)

	// Generate 1000 lines of request assignments
	for i := 1; i <= 1000; i++ {
		content.WriteString(fmt.Sprintf(`if v, ok := d.GetOk("test%d"); ok {
	request["Test%d"] = v
}
`, i, i))
	}

	// Add the IsExpectedErrors call at the end
	content.WriteString(`
wait := incrementalWait(3*time.Second, 5*time.Second)
err = resource.Retry(d.Timeout(schema.TimeoutCreate), func() *resource.RetryError {
	response, err = client.RpcPost("Actiontrail", "2020-07-06", action, query, request, true)
	if err != nil {
		if IsExpectedErrors(err, []string{"InsufficientBucketPolicyException"}) || NeedRetry(err) {
			wait()
			return resource.RetryableError(err)
		}
		return resource.NonRetryableError(err)
	}
	return nil
})`)

	return content.String()
}

// extractContentFromDiff extracts old and new content from unified diff lines
func extractContentFromDiff(diffContent string) (oldContent, newContent string) {
	lines := strings.Split(diffContent, "\n")
	var oldLines, newLines []string

	for _, line := range lines {
		if strings.HasPrefix(line, "@@") || strings.HasPrefix(line, "diff ") ||
			strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "---") ||
			strings.HasPrefix(line, "+++") {
			continue
		}
		if strings.HasPrefix(line, "-") {
			oldLines = append(oldLines, strings.TrimPrefix(line, "-"))
		} else if strings.HasPrefix(line, "+") {
			newLines = append(newLines, strings.TrimPrefix(line, "+"))
		} else if strings.HasPrefix(line, " ") {
			oldLines = append(oldLines, strings.TrimPrefix(line, " "))
			newLines = append(newLines, strings.TrimPrefix(line, " "))
		}
	}

	return strings.Join(oldLines, "\n"), strings.Join(newLines, "\n")
}

func TestParseRetryErrorCodesFromHunk(t *testing.T) {
	tests := []struct {
		name           string
		diffContent    string
		expectedOld    map[string][]string // context -> error codes
		expectedNew    map[string][]string // context -> error codes
		expectBreaking bool
	}{
		{
			name: "remove_single_error_code",
			diffContent: `diff --git a/alicloud/resource_test.go b/alicloud/resource_test.go
index 1234567..abcdefg 100644
--- a/alicloud/resource_test.go
+++ b/alicloud/resource_test.go
@@ -10,7 +10,7 @@ func resourceTest() {
 	action := "CreateInstance"
 	conn := client.EcsConn
 	wait := incrementalWait(3*time.Second, 3*time.Second)
-	err = resource.Retry(5*time.Minute, func() *resource.RetryError {
-		raw, err := conn.DoAction(request, action)
-		if err != nil {
-			if IsExpectedErrors(err, []string{"Throttling", "SystemBusy", "ServiceUnavailable"}) {
-				return resource.RetryableError(err)
-			}
-			return resource.NonRetryableError(err)
-		}
+	err = resource.Retry(5*time.Minute, func() *resource.RetryError {
+		raw, err := conn.DoAction(request, action)
+		if err != nil {
+			if IsExpectedErrors(err, []string{"Throttling", "SystemBusy"}) {
+				return resource.RetryableError(err)
+			}
+			return resource.NonRetryableError(err)
+		}`,
			expectedOld: map[string][]string{
				"CreateInstance": {"Throttling", "SystemBusy", "ServiceUnavailable"},
			},
			expectedNew: map[string][]string{
				"CreateInstance": {"Throttling", "SystemBusy"},
			},
			expectBreaking: true,
		},
		{
			name: "completely_remove_expected_errors_call",
			diffContent: `diff --git a/alicloud/resource_test.go b/alicloud/resource_test.go
index 1234567..abcdefg 100644
--- a/alicloud/resource_test.go
+++ b/alicloud/resource_test.go
@@ -10,10 +10,6 @@ func resourceTest() {
 	action := "DeleteInstance"
 	conn := client.EcsConn
 	wait := incrementalWait(3*time.Second, 3*time.Second)
-	err = resource.Retry(5*time.Minute, func() *resource.RetryError {
-		raw, err := conn.DoAction(request, action)
-		if err != nil {
-			if IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {
-				return resource.RetryableError(err)
-			}
-			return resource.NonRetryableError(err)
-		}
+	err = resource.Retry(5*time.Minute, func() *resource.RetryError {
+		raw, err := conn.DoAction(request, action)
+		if err != nil {
+			return resource.NonRetryableError(err)
+		}`,
			expectedOld: map[string][]string{
				"DeleteInstance": {"InvalidInstanceId.NotFound"},
			},
			expectedNew:    map[string][]string{},
			expectBreaking: true,
		},
		{
			name: "add_new_error_codes_non_breaking",
			diffContent: `diff --git a/alicloud/resource_test.go b/alicloud/resource_test.go
index 1234567..abcdefg 100644
--- a/alicloud/resource_test.go
+++ b/alicloud/resource_test.go
@@ -10,7 +10,7 @@ func resourceTest() {
 	action := "UpdateInstance"
 	conn := client.EcsConn
 	wait := incrementalWait(3*time.Second, 3*time.Second)
-	err = resource.Retry(5*time.Minute, func() *resource.RetryError {
-		raw, err := conn.DoAction(request, action)
-		if err != nil {
-			if IsExpectedErrors(err, []string{"Throttling"}) {
-				return resource.RetryableError(err)
-			}
-			return resource.NonRetryableError(err)
-		}
+	err = resource.Retry(5*time.Minute, func() *resource.RetryError {
+		raw, err := conn.DoAction(request, action)
+		if err != nil {
+			if IsExpectedErrors(err, []string{"Throttling", "SystemBusy", "ServiceUnavailable"}) {
+				return resource.RetryableError(err)
+			}
+			return resource.NonRetryableError(err)
+		}`,
			expectedOld: map[string][]string{
				"UpdateInstance": {"Throttling"},
			},
			expectedNew: map[string][]string{
				"UpdateInstance": {"Throttling", "SystemBusy", "ServiceUnavailable"},
			},
			expectBreaking: false,
		},
		{
			name: "no_changes_stable_case",
			diffContent: `diff --git a/alicloud/resource_test.go b/alicloud/resource_test.go
index 1234567..abcdefg 100644
--- a/alicloud/resource_test.go
+++ b/alicloud/resource_test.go
@@ -10,7 +10,7 @@ func resourceTest() {
 	action := "DescribeInstance"
 	conn := client.EcsConn
 	wait := incrementalWait(3*time.Second, 3*time.Second)
 	err = resource.Retry(5*time.Minute, func() *resource.RetryError {
 		raw, err := conn.DoAction(request, action)
 		if err != nil {
 			if IsExpectedErrors(err, []string{"Throttling", "SystemBusy"}) {
 				return resource.RetryableError(err)
 			}
 			return resource.NonRetryableError(err)
 		}`,
			expectedOld: map[string][]string{
				"DescribeInstance": {"Throttling", "SystemBusy"},
			},
			expectedNew: map[string][]string{
				"DescribeInstance": {"Throttling", "SystemBusy"},
			},
			expectBreaking: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Extract old and new content from diff
			oldContent, newContent := extractContentFromDiff(tt.diffContent)

			// Parse retry codes from content
			oldRetryCodes := ParseRetryErrorCodesFromContent(oldContent)
			newRetryCodes := ParseRetryErrorCodesFromContent(newContent)

			// Verify old codes
			if !verifyExpectedCodes(t, "old", oldRetryCodes, tt.expectedOld) {
				return
			}

			// Verify new codes
			if !verifyExpectedCodes(t, "new", newRetryCodes, tt.expectedNew) {
				return
			}

			// Test breaking change detection
			isBreaking := IsRetryCodeBreaking(oldRetryCodes, newRetryCodes)
			if isBreaking != tt.expectBreaking {
				t.Errorf("Expected breaking change: %t, got: %t", tt.expectBreaking, isBreaking)
			}
		})
	}
}

func verifyExpectedCodes(t *testing.T, prefix string, actual map[string]map[string]struct{}, expected map[string][]string) bool {
	if len(actual) != len(expected) {
		t.Errorf("%s codes: expected %d contexts, got %d", prefix, len(expected), len(actual))
		return false
	}

	for expectedContext, expectedCodes := range expected {
		actualCodes, exists := actual[expectedContext]
		if !exists {
			t.Errorf("%s codes: missing context '%s'", prefix, expectedContext)
			return false
		}

		if len(actualCodes) != len(expectedCodes) {
			t.Errorf("%s codes for context '%s': expected %d codes, got %d", prefix, expectedContext, len(expectedCodes), len(actualCodes))
			return false
		}

		for _, expectedCode := range expectedCodes {
			if _, exists := actualCodes[expectedCode]; !exists {
				t.Errorf("%s codes for context '%s': missing code '%s'", prefix, expectedContext, expectedCode)
				return false
			}
		}
	}

	return true
}

func TestIsRetryCodeBreaking(t *testing.T) {
	tests := []struct {
		name           string
		oldRetryCodes  map[string]map[string]struct{}
		newRetryCodes  map[string]map[string]struct{}
		expectBreaking bool
		description    string
	}{
		{
			name: "remove_error_codes",
			oldRetryCodes: map[string]map[string]struct{}{
				"CreateInstance": {
					"Throttling":         {},
					"SystemBusy":         {},
					"ServiceUnavailable": {},
				},
			},
			newRetryCodes: map[string]map[string]struct{}{
				"CreateInstance": {
					"Throttling": {},
					"SystemBusy": {},
				},
			},
			expectBreaking: true,
			description:    "Removing ServiceUnavailable error code should be detected as breaking change",
		},
		{
			name: "completely_remove_context",
			oldRetryCodes: map[string]map[string]struct{}{
				"DeleteInstance": {
					"InvalidInstanceId.NotFound": {},
				},
			},
			newRetryCodes:  map[string]map[string]struct{}{},
			expectBreaking: true,
			description:    "Completely removing IsExpectedErrors call should be detected as breaking change",
		},
		{
			name: "add_error_codes",
			oldRetryCodes: map[string]map[string]struct{}{
				"UpdateInstance": {
					"Throttling": {},
				},
			},
			newRetryCodes: map[string]map[string]struct{}{
				"UpdateInstance": {
					"Throttling":         {},
					"SystemBusy":         {},
					"ServiceUnavailable": {},
				},
			},
			expectBreaking: false,
			description:    "Adding error codes should not be detected as breaking change",
		},
		{
			name: "no_changes",
			oldRetryCodes: map[string]map[string]struct{}{
				"DescribeInstance": {
					"Throttling": {},
					"SystemBusy": {},
				},
			},
			newRetryCodes: map[string]map[string]struct{}{
				"DescribeInstance": {
					"Throttling": {},
					"SystemBusy": {},
				},
			},
			expectBreaking: false,
			description:    "No changes should not be detected as breaking change",
		},
		{
			name:           "empty_maps",
			oldRetryCodes:  map[string]map[string]struct{}{},
			newRetryCodes:  map[string]map[string]struct{}{},
			expectBreaking: false,
			description:    "Empty maps should not be detected as breaking change",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isBreaking := IsRetryCodeBreaking(tt.oldRetryCodes, tt.newRetryCodes)
			if isBreaking != tt.expectBreaking {
				t.Errorf("%s: expected breaking change: %t, got: %t", tt.description, tt.expectBreaking, isBreaking)
			}
		})
	}
}

func TestRegexPatterns(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected map[string][]string // context -> codes
	}{
		{
			name: "standard_expected_errors_call",
			content: `action := "TestAction"
if IsExpectedErrors(err, []string{"Throttling", "SystemBusy"}) {`,
			expected: map[string][]string{
				"TestAction": {"Throttling", "SystemBusy"},
			},
		},
		{
			name: "expected_errors_call_with_spaces",
			content: `action := "TestAction2"
if IsExpectedErrors(err,  []string{ "Throttling" , "SystemBusy" }) {`,
			expected: map[string][]string{
				"TestAction2": {"Throttling", "SystemBusy"},
			},
		},
		{
			name: "single_error_code",
			content: `action := "DeleteAction"
if IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {`,
			expected: map[string][]string{
				"DeleteAction": {"InvalidInstanceId.NotFound"},
			},
		},
		{
			name: "with_action_context",
			content: `action := "CreateInstance"
if IsExpectedErrors(err, []string{"Throttling"}) {`,
			expected: map[string][]string{
				"CreateInstance": {"Throttling"},
			},
		},
		{
			name:    "extreme_distance_action_context_1000_lines",
			content: generateExtremeDistanceContent(),
			expected: map[string][]string{
				"CreateTrail": {"InsufficientBucketPolicyException"},
			},
		},
		{
			name: "function_context_with_action_definition",
			content: `func resourceAliCloudEcsInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	action := "RunInstances"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	
	wait := incrementalWait(1*time.Second, 1*time.Second)
	err = resource.Retry(d.Timeout(schema.TimeoutCreate), func() *resource.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
		if err != nil {
			if NeedRetry(err) || IsExpectedErrors(err, []string{"IncorrectVSwitchStatus"}) {
				wait()
				return resource.RetryableError(err)
			}
			return resource.NonRetryableError(err)
		}
		return nil
	})`,
			expected: map[string][]string{
				"RunInstances": {"IncorrectVSwitchStatus"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Parse retry codes from content using the actual implementation
			parsedCodes := ParseRetryErrorCodesFromContent(tt.content)

			// Verify parsed codes match expected
			if !verifyExpectedCodes(t, "parsed", parsedCodes, tt.expected) {
				t.Errorf("Failed to parse expected codes from content")
			}
		})
	}
}

func TestExactRdsErrorClassifierCompatibility(t *testing.T) {
	old := `action := "DeleteDatabase"
if IsExpectedErrors(err, []string{"InvalidDBName.NotFound"}) { return nil }`
	updated := `action := "DeleteDatabase"
if rdsErrorHasCode(deleteErr, "InvalidDBInstanceId.NotFound", "InvalidDBName.NotFound") { return nil }
if IsExpectedErrors(deleteErr, []string{"OperationDenied.DBInstanceStatus"}) { return retry(deleteErr) }`
	before := ParseRetryErrorCodesFromContent(old)
	after := ParseRetryErrorCodesFromContent(updated)
	if !verifyExpectedCodes(t, "updated", after, map[string][]string{"DeleteDatabase": {"InvalidDBInstanceId.NotFound", "InvalidDBName.NotFound", "OperationDenied.DBInstanceStatus"}}) {
		return
	}
	if IsRetryCodeBreaking(before, after) {
		t.Fatal("changing the classifier must not appear to remove a retained code")
	}
	removed := ParseRetryErrorCodesFromContent(strings.ReplaceAll(updated, `, "InvalidDBName.NotFound"`, ""))
	if !IsRetryCodeBreaking(before, removed) {
		t.Fatal("real removal must remain detectable")
	}
}

// Aone 89821681 P-03: migrating an IsExpectedErrors retry site onto the
// shared retry policy (helper.RetryWithPolicy + WithExtraCodes, predicate
// dropped as redundant) must not be reported as deleting the retry codes.
func TestWithExtraCodesMigrationNotBreaking(t *testing.T) {
	old := `action := "BindNlb"
response, err := roaPost(request)
if err != nil {
	if IsExpectedErrors(err, []string{"Application.ChangerOrderRunning", "Application.InvalidStatus"}) {
		return retry(err)
	}
	return err
}`
	migrated := `action := "BindNlb"
response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraCodes("Application.ChangerOrderRunning", "Application.InvalidStatus"), func() (map[string]interface{}, error) {
	return roaPost(request)
})`
	before := ParseRetryErrorCodesFromContent(old)
	after := ParseRetryErrorCodesFromContent(migrated)
	if !verifyExpectedCodes(t, "migrated", after, map[string][]string{"BindNlb": {"Application.ChangerOrderRunning", "Application.InvalidStatus"}}) {
		return
	}
	if IsRetryCodeBreaking(before, after) {
		t.Fatal("migrating retry codes onto WithExtraCodes must not appear to remove a retained code")
	}
	removed := ParseRetryErrorCodesFromContent(strings.Replace(migrated, `, "Application.InvalidStatus"`, "", 1))
	if !IsRetryCodeBreaking(before, removed) {
		t.Fatal("a real code removal must remain detectable after the migration")
	}
}

// Aone 89821681 P-03: the policy may be assigned to a variable ahead of the
// retry call; the codes on that line must still be attributed to the action
// in scope.
func TestWithExtraCodesOnPolicyVariableAttributed(t *testing.T) {
	content := `action := "DeployRoute"
policy := helper.DefaultWritePolicy().WithExtraCodes("DeployRouteForbidden")
response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
	return roaPost(request)
})`
	parsed := ParseRetryErrorCodesFromContent(content)
	if !verifyExpectedCodes(t, "policy variable", parsed, map[string][]string{"DeployRoute": {"DeployRouteForbidden"}}) {
		t.Errorf("WithExtraCodes on a policy variable must be attributed to the action in scope")
	}
}

// Aone 89821681 P-03 (AI review): a WithExtraCodes argument list that wraps
// across lines, or two chained calls on one line, must keep every code
// attributed so the migration is not reported as deleting retry codes.
func TestWithExtraCodesMultiLineAndChainedCollected(t *testing.T) {
	multiLine := `action := "BindNlb"
response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraCodes(
	"Application.ChangerOrderRunning",
	"Application.InvalidStatus",
), func() (map[string]interface{}, error) {
	return roaPost(request)
})`
	parsed := ParseRetryErrorCodesFromContent(multiLine)
	if !verifyExpectedCodes(t, "multi-line", parsed, map[string][]string{"BindNlb": {"Application.ChangerOrderRunning", "Application.InvalidStatus"}}) {
		t.Errorf("multi-line WithExtraCodes codes must be attributed to the action in scope")
	}

	chained := `action := "BindNlb"
response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraCodes("Application.ChangerOrderRunning").WithExtraCodes("Application.InvalidStatus"), func() (map[string]interface{}, error) {
	return roaPost(request)
})`
	parsed = ParseRetryErrorCodesFromContent(chained)
	if !verifyExpectedCodes(t, "chained", parsed, map[string][]string{"BindNlb": {"Application.ChangerOrderRunning", "Application.InvalidStatus"}}) {
		t.Errorf("chained WithExtraCodes calls on one line must both be collected")
	}
}

// Aone 89821681 P-03 (QA F-01): a multi-line argument list that closes
// mid-line and then chains further WithExtraCodes calls on the same line
// must collect the codes of both — the combined shape must not lose the
// chained call after the closing parenthesis.
func TestWithExtraCodesClosingLineChainedCollected(t *testing.T) {
	combined := `action := "BindNlb"
response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraCodes(
	"Application.ChangerOrderRunning",
).WithExtraCodes("Application.InvalidStatus"), func() (map[string]interface{}, error) {
	return roaPost(request)
})`
	parsed := ParseRetryErrorCodesFromContent(combined)
	if !verifyExpectedCodes(t, "combined", parsed, map[string][]string{"BindNlb": {"Application.ChangerOrderRunning", "Application.InvalidStatus"}}) {
		t.Errorf("a WithExtraCodes list closing mid-line must not drop the chained calls after the ')'")
	}

	combinedOpen := `action := "BindNlb"
response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraCodes(
	"Application.ChangerOrderRunning",
).WithExtraCodes("Application.InvalidStatus").WithExtraCodes(
	"Application.OrderRunning",
), func() (map[string]interface{}, error) {
	return roaPost(request)
})`
	parsed = ParseRetryErrorCodesFromContent(combinedOpen)
	if !verifyExpectedCodes(t, "combined open", parsed, map[string][]string{"BindNlb": {"Application.ChangerOrderRunning", "Application.InvalidStatus", "Application.OrderRunning"}}) {
		t.Errorf("a closing line chaining both closed and re-opened WithExtraCodes calls must collect all their codes")
	}
}

// Aone 89821681 P-03 (AI review): once the WithExtraCodes argument list is
// open, the action in scope can change before it closes; the codes must stay
// attributed to the action active when the call opened.
func TestWithExtraCodesOpenListKeepsOpeningAction(t *testing.T) {
	content := `action := "DeployRoute"
policy := helper.DefaultWritePolicy().WithExtraCodes(
	"DeployRouteForbidden",
	"DeployRouteConflict",
)
action := "BindNlb"
response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
	return roaPost(request)
})`
	parsed := ParseRetryErrorCodesFromContent(content)
	if !verifyExpectedCodes(t, "open list", parsed, map[string][]string{"DeployRoute": {"DeployRouteForbidden", "DeployRouteConflict"}}) {
		t.Errorf("codes collected while the list is open must keep the opening action attribution")
	}
}

func TestBuiltinRetryPolicyCoversMigratedCodes(t *testing.T) {
	oldTair := `action := "CreateTairInstance"
err = retry.Retry(timeout, func() *retry.RetryError {
	if errs.IsExpectedErrors(err, []string{"SocketTimeout.Exception", "InternalError"}) || helper.NeedRetry(err) {
		return retry.RetryableError(err)
	}
	return nil
})`
	newTair := `action := "CreateTairInstance"
policy := helper.DefaultWritePolicy()
response, err = helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
	return client.RpcPost("R-kvstore", "2015-01-01", action, query, request, false)
})`
	oldCodes := ParseRetryErrorCodesFromContent(oldTair)
	newCodes := ParseRetryErrorCodesFromContent(newTair)
	mergeBuiltinRetryPolicyCodes(newCodes, newTair)
	if IsRetryCodeBreaking(oldCodes, newCodes) {
		t.Fatalf("DefaultWritePolicy should cover migrated SocketTimeout.Exception and InternalError")
	}

	// Explicit MaxServer5xxRetries = 0 cancels InternalError credit while preserving SocketTimeout.Exception.
	oldKv := `action := "CreateInstance"
if errs.IsExpectedErrors(err, []string{"CanNotAcquireLock", "SocketTimeout.Exception"}) {
	return retry.RetryableError(err)
}`
	newKv := `action := "CreateInstance"
policy := helper.DefaultWritePolicy().WithExtraCodes("CanNotAcquireLock")
policy.MaxServer5xxRetries = 0
response, err = helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
	return client.RpcPost("R-kvstore", "2015-01-01", action, nil, request, false)
})`
	oldKvCodes := ParseRetryErrorCodesFromContent(oldKv)
	newKvCodes := ParseRetryErrorCodesFromContent(newKv)
	mergeBuiltinRetryPolicyCodes(newKvCodes, newKv)
	if IsRetryCodeBreaking(oldKvCodes, newKvCodes) {
		t.Fatalf("DefaultWritePolicy with MaxServer5xxRetries=0 should still cover SocketTimeout.Exception and CanNotAcquireLock")
	}
	if _, hasInternal := newKvCodes["CreateInstance"]["InternalError"]; hasInternal {
		t.Fatalf("MaxServer5xxRetries=0 must not credit InternalError")
	}
}

// frameworkEphemeralSrc is a plugin-framework ephemeral shaped like
// alicloud/service/kms/ephemeral_plaintext.go: map[string]schema.Attribute
// with StringAttribute/MapAttribute entries and a RequiresReplace modifier.
const frameworkEphemeralSrc = `package kms

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func (e *plaintextEphemeralResource) Schema(ctx context.Context, req ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"ciphertext_blob": schema.StringAttribute{
				Required: true,
			},
			"encryption_context": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
			},
			"plaintext": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
			},
			"key_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"immutable_field": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}
`

func TestParseFrameworkSchemaFromAST(t *testing.T) {
	attrs := ParseFrameworkSchemaFromAST(frameworkEphemeralSrc)

	want := map[string]struct {
		typ      string
		required bool
		optional bool
		forceNew bool
	}{
		"ciphertext_blob":    {"TypeString", true, false, false},
		"encryption_context": {"TypeMap", false, true, false},
		"plaintext":          {"TypeString", false, false, false},
		"key_id":             {"TypeString", false, false, false},
		"immutable_field":    {"TypeString", false, true, true},
	}
	if len(attrs) != len(want) {
		t.Fatalf("ParseFrameworkSchemaFromAST returned %d attributes (%v), want %d", len(attrs), attrs, len(want))
	}
	for name, w := range want {
		attr, ok := attrs[name]
		if !ok {
			t.Errorf("attribute %s missing from parsed framework schema", name)
			continue
		}
		if attr["Type"] != w.typ {
			t.Errorf("attribute %s Type = %v, want %s", name, attr["Type"], w.typ)
		}
		if required, _ := attr["Required"].(bool); required != w.required {
			t.Errorf("attribute %s Required = %v, want %v", name, attr["Required"], w.required)
		}
		if optional, _ := attr["Optional"].(bool); optional != w.optional {
			t.Errorf("attribute %s Optional = %v, want %v", name, attr["Optional"], w.optional)
		}
		_, hasForceNew := attr["ForceNew"]
		if hasForceNew != w.forceNew {
			t.Errorf("attribute %s ForceNew = %v, want %v", name, hasForceNew, w.forceNew)
		}
	}
}

func TestSDKSchemaCompatibilityUsesNestedFieldPaths(t *testing.T) {
	const source = `package example

var fields = map[string]*schema.Schema{
	"datasource_config": {
		Type: schema.TypeList, Optional: true,
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"product_category": {Type: schema.TypeString, Optional: true, %s},
		}},
	},
	%s
}
`
	const observeResource = `
	"observe_resource_config": {
		Type: schema.TypeList, Optional: true,
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"product_category": {Type: schema.TypeString, Optional: true, %s},
		}},
	},
`
	oldAttrs := ParseSchemaFromAST(fmt.Sprintf(source, "", ""))
	tests := []struct {
		name          string
		datasource    string
		observe       string
		wantsBreaking bool
	}{
		{name: "same name on a new path", observe: "ForceNew: true"},
		{name: "ForceNew added on an existing path", datasource: "ForceNew: true", wantsBreaking: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newAttrs := ParseSchemaFromAST(fmt.Sprintf(source, tt.datasource, fmt.Sprintf(observeResource, tt.observe)))
			if got := IsBreakingChange(oldAttrs, newAttrs); got != tt.wantsBreaking {
				t.Errorf("IsBreakingChange = %v, want %v", got, tt.wantsBreaking)
			}
		})
	}
}

func TestRequiredFieldsInNewOptionalBlocks(t *testing.T) {
	const sdk = `package sls
func resourceLogStore() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"ingest_processor": {
			Type: schema.TypeList, Optional: true,
			Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"processor_id": {Type: schema.TypeString, Required: true},
			}},
		},
	}}
}`
	const framework = `package sls
var resourceSchema = fw.Schema{
	Blocks: map[string]fw.Block{
		"ingest_processor": fw.ListNestedBlock{
			NestedObject: fw.NestedBlockObject{
				Attributes: map[string]fw.Attribute{
					"processor_id": fw.StringAttribute{Required: true},
				},
			},
		},
	},
	Attributes: map[string]fw.Attribute{
		"sharding_policy": fw.SingleNestedAttribute{
			Optional: true,
			Attributes: map[string]fw.Attribute{
				"enabled": fw.BoolAttribute{Required: true},
			},
		},
	},
}`
	for _, tt := range []struct {
		name, source string
		required     []string
	}{
		{"SDKv2", sdk, []string{"ingest_processor.processor_id"}},
		{"Framework", framework, []string{"ingest_processor.processor_id", "sharding_policy.enabled"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			attrs := parseSchemas(tt.source)
			for _, path := range tt.required {
				if attrs[path]["Required"] != true {
					t.Fatalf("missing required field %s in %v", path, attrs)
				}
			}
			if IsBreakingChange(nil, attrs) {
				t.Error("adding an optional block with required children should be safe")
			}
		})
	}
}

func TestNewRequiredFieldAncestors(t *testing.T) {
	type attrs = map[string]map[string]interface{}
	optional := map[string]interface{}{"Optional": true}
	required := map[string]interface{}{"Required": true}
	for _, tt := range []struct {
		name         string
		old, new     attrs
		wantBreaking bool
	}{
		{"existing optional block", attrs{"block": optional},
			attrs{"block": optional, "block.child": required}, true},
		{"new required block", nil,
			attrs{"block": required, "block.child": required}, true},
		{"new optional sub-block", attrs{"existing": optional},
			attrs{"existing": optional, "existing.new_opt": optional, "existing.new_opt.new_req": required}, false},
		{"unresolved helper", nil,
			attrs{"block": {"Name": "block"}, "block.child": required}, true},
		{"missing block", nil,
			attrs{"block.child": required}, true},
		{"computed only", nil,
			attrs{"block": {"Type": "TypeList", "Computed": true}, "block.child": required}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsBreakingChange(tt.old, tt.new); got != tt.wantBreaking {
				t.Errorf("IsBreakingChange = %v, want %v", got, tt.wantBreaking)
			}
		})
	}
}

const storeResource = `package sls
func resourceStore() *schema.Resource {
	return &schema.Resource{
		Create: createStore, Update: updateStore,
		Schema: map[string]*schema.Schema{
			"name": {Type: schema.TypeString, Required: true},
			%s
		},
	}
}
`

const storeBlocks = `
	"sharding_policy": storeShardingPolicySchema(),
	"ingest_processor": storeProcessorSchema(),
`

const storeHelpers = `
func storeShardingPolicySchema() *schema.Schema {
	keys := func() *schema.Schema {
		return &schema.Schema{Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}}
	}
	return &schema.Schema{
		Type: schema.TypeList, Optional: true,
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"enabled": {Type: schema.TypeBool, Required: true},
			"shard_group_keys": keys(),
			"shard_hash_keys": keys(),
		}},
	}
}
func storeProcessorSchema() *schema.Schema {
	return &schema.Schema{
		Type: schema.TypeList, Optional: true,
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"processor_id": {Type: schema.TypeString, Required: true},
		}},
	}
}
`

func checkStoreSchema(t *testing.T, attrs map[string]map[string]interface{}) {
	t.Helper()
	for _, want := range []struct {
		path, typ          string
		optional, required bool
	}{
		{"sharding_policy", "TypeList", true, false},
		{"sharding_policy.enabled", "TypeBool", false, true},
		{"sharding_policy.shard_group_keys", "TypeList", true, false},
		{"sharding_policy.shard_hash_keys", "TypeList", true, false},
		{"ingest_processor", "TypeList", true, false},
		{"ingest_processor.processor_id", "TypeString", false, true},
	} {
		field := attrs[want.path]
		if field["Type"] != want.typ || isBoolTrue(field["Optional"]) != want.optional || isBoolTrue(field["Required"]) != want.required {
			t.Errorf("%s = %v, want %s, optional=%t, required=%t", want.path, field, want.typ, want.optional, want.required)
		}
	}
	if len(attrs) != 7 || attrs["enabled"] != nil || attrs["processor_id"] != nil {
		t.Errorf("unexpected top-level or missing fields: %v", attrs)
	}
}

func TestSDKSchemaStoreHelpers(t *testing.T) {
	before := fmt.Sprintf(storeResource, "")
	consumer := fmt.Sprintf(storeResource, storeBlocks)
	after := consumer + storeHelpers
	checkStoreSchema(t, ParseSchemaFromAST(after))
	if !compareBreakingChange("alicloud_log_store", before, after) {
		t.Error("adding optional blocks via helpers should be safe")
	}

	// The metric store references both helpers in the log store file. The
	// first lookup indexes both, without importing the sibling's own schema.
	sibling := func(helpers string) sdkPackageResolver {
		return func(ident string) []string {
			if ident != "storeShardingPolicySchema" {
				t.Errorf("unexpected sibling lookup for %q", ident)
				return nil
			}
			return []string{`package sls
var logStore = &schema.Resource{Read: readLogStore, Schema: map[string]*schema.Schema{
	"log_only": {Type: schema.TypeString, Required: true},
}}
` + helpers}
		}
	}
	const metricStore = "alicloud_sls_metric_store"
	checkStoreSchema(t, parseSDKSchemaWithResolver(consumer, sibling(storeHelpers)))
	if !compareBreakingChangeWithResolvers(metricStore, before, consumer, nil, sibling(storeHelpers)) {
		t.Error("adding optional blocks via sibling helpers should be safe")
	}

	for _, tt := range []struct {
		name, from, to string
	}{
		{"remove field", `"shard_hash_keys": keys(),`, ""},
		{"change type", "schema.TypeBool", "schema.TypeString"},
		{"add ForceNew", "schema.TypeBool,", "schema.TypeBool, ForceNew: true,"},
		{"add required field", `"processor_id":`, `"version": {Type: schema.TypeInt, Required: true}, "processor_id":`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			changed := strings.Replace(storeHelpers, tt.from, tt.to, 1)
			if compareBreakingChange("alicloud_log_store", after, consumer+changed) {
				t.Error("missed breaking change in same-file helper")
			}
			if compareBreakingChangeWithResolvers(metricStore, consumer, consumer, sibling(storeHelpers), sibling(changed)) {
				t.Error("missed breaking change in sibling helper with unchanged consumer")
			}
		})
	}
}

func TestSDKSchemaMapHelper(t *testing.T) {
	const source = `package ots
var index = &schema.Resource{ReadContext: readIndex, Schema: searchIndexResourceSchema()}
var indexName = &schema.Schema{Type: schema.TypeString, Required: true}
func searchIndexResourceSchema() map[string]*schema.Schema {
	unused := func() map[string]*schema.Schema {
		return map[string]*schema.Schema{"unrelated": {Type: schema.TypeBool}}
	}
	var fields map[string]*schema.Schema
	fields = map[string]*schema.Schema{
		"index_name": (indexName),
		"schema": {Type: schema.TypeSet, Required: true, Elem: indexSchemaResource()},
	}
	return (fields)
}
func indexSchemaResource() *schema.Resource {
	var nested = map[string]*schema.Schema{"field_name": fieldName}
	return &schema.Resource{Schema: nested}
}`
	attrs := parseSDKSchemaWithResolver(source, func(ident string) []string {
		if ident != "fieldName" {
			t.Fatalf("unexpected sibling lookup for %q", ident)
		}
		return []string{`package ots
var fieldName = &schema.Schema{Type: schema.TypeString, Optional: true}`}
	})
	if len(attrs) != 3 || attrs["index_name"]["Required"] != true || attrs["schema"]["Type"] != "TypeSet" ||
		attrs["schema.field_name"]["Optional"] != true {
		t.Errorf("unexpected helper map paths or properties: %v", attrs)
	}
}

func TestSDKSchemaHooklessRoots(t *testing.T) {
	const helper = `
func blockSchema() *schema.Schema {
	fields := map[string]*schema.Schema{"child": {Type: schema.TypeString, Required: true}}
	return &schema.Schema{Type: schema.TypeList, Optional: true, Elem: &schema.Resource{Schema: fields}}
}`
	for _, root := range []string{
		`var fields = map[string]*schema.Schema{"block": blockSchema()}`,
		`func resourceExample() *schema.Resource {
			fields := map[string]*schema.Schema{"block": blockSchema()}
			return &schema.Resource{Schema: fields}
		}`,
	} {
		attrs := ParseSchemaFromAST("package example\n" + root + helper)
		if len(attrs) != 2 || attrs["block"]["Optional"] != true || attrs["block.child"]["Required"] != true {
			t.Errorf("unexpected fields for %s: %v", root, attrs)
		}
	}
}

func TestSDKSchemaBoundedHelperResolution(t *testing.T) {
	const source = `package example
func recursive() *schema.Schema { return recursive() }
func dynamic() map[string]*schema.Schema { return make(map[string]*schema.Schema) }
var fields = map[string]*schema.Schema{
	"unknown": recursive(),
	"block": {Type: schema.TypeList, Optional: true, Elem: &schema.Resource{Schema: dynamic()}},
}`
	attrs := parseSDKSchemaWithResolver(source, func(ident string) []string {
		t.Fatalf("unexpected sibling lookup for %q", ident)
		return nil
	})
	if len(attrs) != 2 || attrs["unknown"]["Name"] != "unknown" || attrs["unknown"]["Type"] != nil || attrs["block"]["Optional"] != true {
		t.Errorf("expected unresolved helper and a known optional block, got %v", attrs)
	}
}

func TestFrameworkSchemaUsesNestedAttributeAndBlockPaths(t *testing.T) {
	const source = `package example

var resourceSchema = fw.Schema{
	Attributes: map[string]fw.Attribute{
		"datasource_config": fw.SingleNestedAttribute{
			Attributes: map[string]fw.Attribute{
				"product_category": fw.StringAttribute{Optional: true},
			},
		},
	},
	Blocks: map[string]fw.Block{
		"observe_resource_config": fw.ListNestedBlock{
			NestedObject: fw.NestedBlockObject{
				Attributes: map[string]fw.Attribute{
					"product_category": fw.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
				},
			},
		},
	},
}
`
	attrs := ParseFrameworkSchemaFromAST(source)
	if attr, ok := attrs["datasource_config.product_category"]; !ok || attr["Type"] != "TypeString" || attr["ForceNew"] != nil {
		t.Errorf("datasource_config.product_category = %v, want TypeString without ForceNew", attr)
	}
	if attr, ok := attrs["observe_resource_config.product_category"]; !ok || attr["Type"] != "TypeString" || attr["ForceNew"] != true {
		t.Errorf("observe_resource_config.product_category = %v, want TypeString with ForceNew", attr)
	}
	if _, ok := attrs["product_category"]; ok {
		t.Error("nested product_category stored without its path")
	}
}

func TestFrameworkSchemaReadsObjectElementTypes(t *testing.T) {
	// A computed list of objects is declared as a ListAttribute whose
	// ElementType is an ObjectType. The object's field list is usually a named
	// package-level variable, so the parser has to follow the reference before
	// it can see any field at all.
	const source = `package example

var datapointAttrTypes = map[string]attr.Type{
	"uuid":    types.StringType,
	"average": types.Float64Type,
}

var datapointObjectType = types.ObjectType{AttrTypes: datapointAttrTypes}

var dataSourceSchema = fw.Schema{
	Attributes: map[string]fw.Attribute{
		"datapoints": fw.ListAttribute{
			Computed:    true,
			ElementType: datapointObjectType,
		},
		"groups": fw.ListAttribute{
			Computed:    true,
			ElementType: types.ObjectType{AttrTypes: map[string]attr.Type{
				"group_id": types.StringType,
				"nested":   types.ObjectType{AttrTypes: map[string]attr.Type{"inner": types.Int64Type}},
			}},
		},
	},
}
`
	attrs := ParseFrameworkSchemaFromAST(source)

	for path, wantType := range map[string]string{
		"datapoints.uuid":     "TypeString",
		"datapoints.average":  "TypeFloat",
		"groups.group_id":     "TypeString",
		"groups.nested.inner": "TypeInt",
	} {
		attr, ok := attrs[path]
		if !ok {
			t.Errorf("%s is missing from the parsed schema", path)
			continue
		}
		if attr["Type"] != wantType {
			t.Errorf("%s type = %v, want %s", path, attr["Type"], wantType)
		}
		// A field known only from an attr.Type list carries no schema
		// modifier of its own.
		if attr["Optional"] != nil || attr["Required"] != nil || attr["ForceNew"] != nil {
			t.Errorf("%s = %v, want no modifier", path, attr)
		}
	}
	if attr := attrs["datapoints"]; attr["Type"] != "TypeList" {
		t.Errorf("datapoints = %v, want TypeList", attr)
	}
	if _, ok := attrs["uuid"]; ok {
		t.Error("nested uuid stored without its path")
	}
}

func TestFrameworkObjectFieldRemovalIsBreaking(t *testing.T) {
	// A field declared in the object's AttrTypes list disappears while a
	// sibling stays: the object still resolves, so the removal is real.
	oldSrc := `package example

var attrTypes = map[string]attr.Type{
	"uuid":  types.StringType,
	"value": types.Float64Type,
}

var dataSourceSchema = fw.Schema{
	Attributes: map[string]fw.Attribute{
		"datapoints": fw.ListAttribute{Computed: true, ElementType: types.ObjectType{AttrTypes: attrTypes}},
	},
}
`
	newSrc := `package example

var attrTypes = map[string]attr.Type{
	"uuid": types.StringType,
}

var dataSourceSchema = fw.Schema{
	Attributes: map[string]fw.Attribute{
		"datapoints": fw.ListAttribute{Computed: true, ElementType: types.ObjectType{AttrTypes: attrTypes}},
	},
}
`
	if !IsBreakingChange(ParseFrameworkSchemaFromAST(oldSrc), ParseFrameworkSchemaFromAST(newSrc)) {
		t.Error("Expected the removal of datapoints.value to be detected as breaking")
	}
}

func TestFrameworkObjectFieldUnresolvedParentIsNotBreaking(t *testing.T) {
	// The field list moved to a sibling file, which this single-file
	// comparison never reads. Every field under the parent then looks removed,
	// but nothing was taken out of the schema, so the check must not fail.
	oldSrc := `package example

var attrTypes = map[string]attr.Type{
	"uuid":  types.StringType,
	"value": types.Float64Type,
}

var dataSourceSchema = fw.Schema{
	Attributes: map[string]fw.Attribute{
		"datapoints": fw.ListAttribute{Computed: true, ElementType: types.ObjectType{AttrTypes: attrTypes}},
	},
}
`
	newSrc := `package example

var dataSourceSchema = fw.Schema{
	Attributes: map[string]fw.Attribute{
		"datapoints": fw.ListAttribute{Computed: true, ElementType: types.ObjectType{AttrTypes: sharedAttrTypes}},
	},
}
`
	if IsBreakingChange(ParseFrameworkSchemaFromAST(oldSrc), ParseFrameworkSchemaFromAST(newSrc)) {
		t.Error("Expected an unresolvable object type not to be reported as a field removal")
	}
}

func TestParseSchemasMergesSDKv2AndFramework(t *testing.T) {
	src := `package mixed

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

var sdkFields = map[string]*schema.Schema{
	"sdk_field": {
		Type:     schema.TypeString,
		Optional: true,
	},
}

func (r *resource) Schema() {
	resp.Schema = fwschema.Schema{
		Attributes: map[string]fwschema.Attribute{
			"framework_field": fwschema.StringAttribute{
				Required: true,
			},
		},
	}
}
`
	attrs := parseSchemas(src)
	if _, ok := attrs["sdk_field"]; !ok {
		t.Error("parseSchemas lost the SDKv2 map[string]*schema.Schema attribute")
	}
	fw, ok := attrs["framework_field"]
	if !ok {
		t.Fatal("parseSchemas lost the framework map[string]fwschema.Attribute attribute")
	}
	if fw["Type"] != "TypeString" || fw["Required"] != true {
		t.Errorf("framework_field = %v, want TypeString Required", fw)
	}
}

func TestFrameworkSchemaBreakingChanges(t *testing.T) {
	oldSrc := `package kms

func (e *ephemeral) Schema() {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"keep_me": schema.StringAttribute{
				Optional: true,
			},
			"remove_me": schema.StringAttribute{
				Optional: true,
			},
			"loosen_later": schema.StringAttribute{
				Optional: true,
			},
		},
	}
}
`
	newSrc := `package kms

func (e *ephemeral) Schema() {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"keep_me": schema.StringAttribute{
				Optional: true,
			},
			"loosen_later": schema.StringAttribute{
				Required: true,
			},
			"new_optional": schema.StringAttribute{
				Optional: true,
			},
		},
	}
}
`
	if !IsBreakingChange(ParseFrameworkSchemaFromAST(oldSrc), ParseFrameworkSchemaFromAST(newSrc)) {
		t.Error("Expected framework removal + optional-to-required to be detected as breaking")
	}

	// A purely additive optional attribute is safe.
	safeNew := strings.ReplaceAll(oldSrc, `"remove_me": schema.StringAttribute{
				Optional: true,
			},`, `"remove_me": schema.StringAttribute{
				Optional: true,
			},
			"added_optional": schema.StringAttribute{
				Optional: true,
			},`)
	if IsBreakingChange(ParseFrameworkSchemaFromAST(oldSrc), ParseFrameworkSchemaFromAST(safeNew)) {
		t.Error("Expected adding an optional framework attribute to be safe")
	}
}

// TestMigratedEntityNoPhantomTypeBreak proves a migrated entity compares
// cleanly against its pre-split flat-layout content: schema.TypeString and
// schema.StringAttribute normalize to the same TypeString.
func TestMigratedEntityNoPhantomTypeBreak(t *testing.T) {
	flatSrc := `package alicloud

func resourceUser() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"user_principal_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"email": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}
`
	frameworkSrc := `package ims

func (r *userResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"user_principal_name": schema.StringAttribute{
				Required: true,
			},
			"email": schema.StringAttribute{
				Optional: true,
			},
		},
	}
}
`
	if IsBreakingChange(parseSchemas(flatSrc), parseSchemas(frameworkSrc)) {
		t.Error("A migrated SDKv2->framework entity must not report phantom breaking changes")
	}
}

func TestForceNewBooleanValues(t *testing.T) {
	t.Run("adding explicit ForceNew false is not breaking", func(t *testing.T) {
		oldAttrs := map[string]map[string]interface{}{
			"field1": {"Name": "field1", "Type": "TypeString", "Optional": true},
		}
		newAttrs := map[string]map[string]interface{}{
			"field1": {"Name": "field1", "Type": "TypeString", "Optional": true, "ForceNew": false},
		}
		if IsBreakingChange(oldAttrs, newAttrs) {
			t.Fatal("adding ForceNew: false must not be treated as a breaking change")
		}
	})

	t.Run("changing ForceNew false to true is breaking", func(t *testing.T) {
		oldAttrs := map[string]map[string]interface{}{
			"field1": {"Name": "field1", "Type": "TypeString", "Optional": true, "ForceNew": false},
		}
		newAttrs := map[string]map[string]interface{}{
			"field1": {"Name": "field1", "Type": "TypeString", "Optional": true, "ForceNew": true},
		}
		if !IsBreakingChange(oldAttrs, newAttrs) {
			t.Fatal("changing ForceNew: false to true must be detected as breaking")
		}
	})
}

func TestForceNewSchemaOnlyPureFalsePositives(t *testing.T) {
	t.Run("computed-only attribute adding ForceNew is allowed", func(t *testing.T) {
		oldAttrs := map[string]map[string]interface{}{
			"status": {"Name": "status", "Type": "TypeString", "Computed": true},
		}
		newAttrs := map[string]map[string]interface{}{
			"status": {"Name": "status", "Type": "TypeString", "Computed": true, "ForceNew": true},
		}
		if IsBreakingChange(oldAttrs, newAttrs) {
			t.Fatal("adding ForceNew to a Computed-only attribute must be allowed")
		}
	})

	t.Run("optional+computed attribute without context stays breaking", func(t *testing.T) {
		oldAttrs := map[string]map[string]interface{}{
			"notify_strategy": {"Name": "notify_strategy", "Type": "TypeString", "Optional": true, "Computed": true},
		}
		newAttrs := map[string]map[string]interface{}{
			"notify_strategy": {"Name": "notify_strategy", "Type": "TypeString", "Optional": true, "Computed": true, "ForceNew": true},
		}
		if !IsBreakingChange(oldAttrs, newAttrs) {
			t.Fatal("Optional+Computed attribute must still fail closed without Update proof")
		}
	})

	t.Run("child under an already-ForceNew parent block is allowed", func(t *testing.T) {
		oldAttrs := map[string]map[string]interface{}{
			"dm_attributes":              {"Name": "dm_attributes", "Type": "TypeList", "Optional": true, "ForceNew": true},
			"dm_attributes.account_name": {"Name": "account_name", "Type": "TypeString", "Optional": true},
		}
		newAttrs := map[string]map[string]interface{}{
			"dm_attributes":              {"Name": "dm_attributes", "Type": "TypeList", "Optional": true, "ForceNew": true},
			"dm_attributes.account_name": {"Name": "account_name", "Type": "TypeString", "Optional": true, "ForceNew": true},
		}
		if IsBreakingChange(oldAttrs, newAttrs) {
			t.Fatal("marking a child ForceNew under an already-ForceNew parent must be allowed")
		}
	})
}

func TestForceNewAllowedWhenUnhandledInOldUpdate(t *testing.T) {
	const baseResource = `package mnsopen

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func resourceSubscription() *schema.Resource {
	return &schema.Resource{
		Create: resourceSubscriptionCreate,
		Read:   resourceSubscriptionRead,
		Update: resourceSubscriptionUpdate,
		Delete: resourceSubscriptionDelete,
		Schema: map[string]*schema.Schema{
			"push_type": {
				Type:     schema.TypeString,
				Required: true,
				%s
			},
			"notify_strategy": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				%s
			},
			"dlq_policy": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				%s
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							%s
						},
					},
				},
			},
			"tags": {
				Type:     schema.TypeMap,
				Optional: true,
				%s
			},
		},
	}
}

func resourceSubscriptionCreate(d *schema.ResourceData, meta interface{}) error {
	_ = d.Get("push_type")
	return resourceSubscriptionRead(d, meta)
}

func resourceSubscriptionRead(d *schema.ResourceData, meta interface{}) error {
	// Even if Read reads push_type, the trailing Read call in Update must not
	// mark push_type as updated.
	_ = d.Get("push_type")
	return nil
}

func resourceSubscriptionUpdate(d *schema.ResourceData, meta interface{}) error {
	_ = d.Id()
	_ = d.Timeout(schema.TimeoutUpdate)
	if d.HasChange("notify_strategy") {
		_ = d.Get("notify_strategy")
	}
	if d.HasChange("dlq_policy") {
		if d.HasChange("dlq_policy.0.enabled") {
			_ = d.Get("dlq_policy")
		}
	}
	if !d.IsNewResource() {
		_ = svc.SetResourceTags(d, "subscription")
	}
	return resourceSubscriptionRead(d, meta)
}

func resourceSubscriptionDelete(d *schema.ResourceData, meta interface{}) error {
	return nil
}
`
	oldSrc := fmt.Sprintf(baseResource, "", "", "", "", "")

	tests := []struct {
		name     string
		push     string
		notify   string
		dlq      string
		dlqEn    string
		tags     string
		wantPass bool
	}{
		{name: "unhandled push_type (even without Read back) allowed", push: "ForceNew: true,", wantPass: true},
		{name: "handled notify_strategy stays breaking", notify: "ForceNew: true,", wantPass: false},
		{name: "handled dlq_policy block stays breaking", dlq: "ForceNew: true,", wantPass: false},
		{name: "handled nested dlq_policy.enabled stays breaking", dlqEn: "ForceNew: true,", wantPass: false},
		{name: "tags handled by SetResourceTags stays breaking", tags: "ForceNew: true,", wantPass: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newSrc := fmt.Sprintf(baseResource, tt.push, tt.notify, tt.dlq, tt.dlqEn, tt.tags)
			got := compareBreakingChange("alicloud_message_service_subscription", oldSrc, newSrc)
			if got != tt.wantPass {
				t.Errorf("compareBreakingChange = %v, want %v", got, tt.wantPass)
			}
		})
	}
}

func TestForceNewNoUpdateOrNoopUpdateAllowed(t *testing.T) {
	for _, updateHook := range []string{"", "Update: schema.Noop,", "UpdateContext: schema.NoopContext,"} {
		const tmpl = `package example

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func resourceImmutable() *schema.Resource {
	return &schema.Resource{
		Create: resourceImmutableCreate,
		Read:   resourceImmutableRead,
		%s
		Delete: resourceImmutableDelete,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
				%s
			},
		},
	}
}
`
		oldSrc := fmt.Sprintf(tmpl, updateHook, "")
		newSrc := fmt.Sprintf(tmpl, updateHook, "ForceNew: true,")
		if !compareBreakingChange("alicloud_immutable", oldSrc, newSrc) {
			t.Errorf("updateHook=%q: expected adding ForceNew to pass when resource has no Update handler", updateHook)
		}
	}
}

func TestForceNewLocalHelperTracingAndFailClosedGuards(t *testing.T) {
	t.Run("same-file helper tracks handled fields and allows unhandled sibling", func(t *testing.T) {
		const tmpl = `package example

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func resourceWithHelper() *schema.Resource {
	return &schema.Resource{
		Create: resourceWithHelperCreate,
		Read:   resourceWithHelperRead,
		Update: resourceWithHelperUpdate,
		Delete: resourceWithHelperDelete,
		Schema: map[string]*schema.Schema{
			"handled_in_helper": {Type: schema.TypeString, Optional: true, %s},
			"never_updated":     {Type: schema.TypeString, Optional: true, %s},
		},
	}
}

func resourceWithHelperUpdate(d *schema.ResourceData, meta interface{}) error {
	if err := applyHelperUpdate(d, meta); err != nil {
		return err
	}
	return resourceWithHelperRead(d, meta)
}

func applyHelperUpdate(rd *schema.ResourceData, _ interface{}) error {
	if rd.HasChange("handled_in_helper") {
		_ = rd.Get("handled_in_helper")
	}
	return nil
}

func resourceWithHelperRead(d *schema.ResourceData, meta interface{}) error { return nil }
`
		oldSrc := fmt.Sprintf(tmpl, "", "")
		if !compareBreakingChange("alicloud_helper_example", oldSrc, fmt.Sprintf(tmpl, "", "ForceNew: true")) {
			t.Fatal("expected never_updated to be allowed when same-file helper only touches handled_in_helper")
		}
		if compareBreakingChange("alicloud_helper_example", oldSrc, fmt.Sprintf(tmpl, "ForceNew: true", "")) {
			t.Fatal("expected handled_in_helper to stay breaking when traced through same-file helper")
		}
	})

	failClosedCases := []struct {
		name       string
		updateBody string
	}{
		{name: "external package helper receives d", updateBody: `_ = externalSvc.UpdateAll(d)`},
		{name: "sibling file function receives d", updateBody: `_ = siblingFileHelper(d, meta)`},
		{name: "dynamic HasChange key", updateBody: `k := "field1"; _ = d.HasChange(k)`},
		{name: "GetRawConfig inspects arbitrary fields", updateBody: `_ = d.GetRawConfig()`},
		{name: "HasChangeExcept inspects all other fields", updateBody: `_ = d.HasChangeExcept("other")`},
		{name: "aliasing d fails closed", updateBody: `rd := d; _ = rd.Id()`},
	}

	const failClosedTmpl = `package example

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func resourceOpaque() *schema.Resource {
	return &schema.Resource{
		Create: resourceOpaqueCreate,
		Read:   resourceOpaqueRead,
		Update: resourceOpaqueUpdate,
		Delete: resourceOpaqueDelete,
		Schema: map[string]*schema.Schema{
			"field1": {Type: schema.TypeString, Optional: true, %s},
		},
	}
}

func resourceOpaqueUpdate(d *schema.ResourceData, meta interface{}) error {
	%s
	return nil
}
`
	for _, tc := range failClosedCases {
		t.Run(tc.name, func(t *testing.T) {
			oldSrc := fmt.Sprintf(failClosedTmpl, "", tc.updateBody)
			newSrc := fmt.Sprintf(failClosedTmpl, "ForceNew: true", tc.updateBody)
			if compareBreakingChange("alicloud_opaque", oldSrc, newSrc) {
				t.Errorf("%s: expected checker to fail closed on opaque Update", tc.name)
			}
		})
	}

	t.Run("framework resource adding RequiresReplace fails closed", func(t *testing.T) {
		oldSrc := `package example

func (r *fwResource) Schema() {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"field1": schema.StringAttribute{Optional: true},
		},
	}
}
`
		newSrc := `package example

func (r *fwResource) Schema() {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"field1": schema.StringAttribute{
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}
`
		if compareBreakingChange("alicloud_fw_example", oldSrc, newSrc) {
			t.Fatal("expected framework resource ForceNew addition to fail closed")
		}
	})
}

func TestForceNewCorrectionRegistryIsRegistrationGated(t *testing.T) {
	const tmpl = `package example

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func resourceLegacy() *schema.Resource {
	return &schema.Resource{
		Create: resourceLegacyCreate,
		Read:   resourceLegacyRead,
		Update: resourceLegacyUpdate,
		Delete: resourceLegacyDelete,
		Schema: map[string]*schema.Schema{
			"registered_attr":   {Type: schema.TypeString, Optional: true, %s},
			"unregistered_attr": {Type: schema.TypeString, Optional: true, %s},
		},
	}
}

func resourceLegacyUpdate(d *schema.ResourceData, meta interface{}) error {
	// Opaque external helper so static analysis fails closed; only the registry
	// can exempt registered_attr.
	return externalService.Update(d)
}
`
	orig := forceNewCorrectionRegistry
	t.Cleanup(func() { forceNewCorrectionRegistry = orig })
	forceNewCorrectionRegistry = map[string]map[string]string{
		"alicloud_legacy_example": {
			"registered_attr": "API always rejects updates; verified in ACC",
		},
	}

	oldSrc := fmt.Sprintf(tmpl, "", "")
	if !compareBreakingChange("alicloud_legacy_example", oldSrc, fmt.Sprintf(tmpl, "ForceNew: true", "")) {
		t.Fatal("registered attribute must be exempted by forceNewCorrectionRegistry")
	}
	if compareBreakingChange("alicloud_legacy_example", oldSrc, fmt.Sprintf(tmpl, "", "ForceNew: true")) {
		t.Fatal("unregistered sibling attribute must remain breaking")
	}
}

func TestForceNewCorrectionRegistryOosStateConfigurationScheduleType(t *testing.T) {
	// Guards the committed registry entry for
	// alicloud_oos_state_configuration.schedule_type: the OOS API accepts a
	// single ScheduleType value ("rate"), so the attribute can never change
	// for a legal configuration and ForceNew is behaviorally a no-op.
	const tmpl = `package example

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func resourceOosStateConfiguration() *schema.Resource {
	return &schema.Resource{
		Create: resourceOosStateConfigurationCreate,
		Read:   resourceOosStateConfigurationRead,
		Update: resourceOosStateConfigurationUpdate,
		Delete: resourceOosStateConfigurationDelete,
		Schema: map[string]*schema.Schema{
			"schedule_type":    {Type: schema.TypeString, Required: true, %s},
			"unrelated_change": {Type: schema.TypeString, Optional: true, %s},
		},
	}
}

func resourceOosStateConfigurationUpdate(d *schema.ResourceData, meta interface{}) error {
	// Opaque external helper so static analysis fails closed; only the
	// committed registry entry can exempt schedule_type.
	return externalService.Update(d)
}

func resourceOosStateConfigurationCreate(d *schema.ResourceData, meta interface{}) error { return nil }
func resourceOosStateConfigurationRead(d *schema.ResourceData, meta interface{}) error   { return nil }
func resourceOosStateConfigurationDelete(d *schema.ResourceData, meta interface{}) error { return nil }
`
	oldSrc := fmt.Sprintf(tmpl, "", "")
	if !compareBreakingChange("alicloud_oos_state_configuration", oldSrc, fmt.Sprintf(tmpl, "ForceNew: true", "")) {
		t.Fatal("schedule_type must be exempted by the committed forceNewCorrectionRegistry entry for alicloud_oos_state_configuration")
	}
	if compareBreakingChange("alicloud_oos_state_configuration", oldSrc, fmt.Sprintf(tmpl, "", "ForceNew: true")) {
		t.Fatal("unregistered sibling attribute must remain breaking for alicloud_oos_state_configuration")
	}
}
