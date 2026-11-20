package logs

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"strings"
	"testing"
)

// Tests copied from alicloud/common_test.go; test names are unchanged.
func TestUnitCommonDebugOn(t *testing.T) {
	// Save original value
	originalDebug := os.Getenv("DEBUG")
	defer os.Setenv("DEBUG", originalDebug)

	// Test when DEBUG is not set
	os.Setenv("DEBUG", "")
	if DebugOn() {
		t.Error("debugOn should return false when DEBUG is not set")
	}

	// Test when DEBUG contains terraform
	os.Setenv("DEBUG", "terraform")
	if !DebugOn() {
		t.Error("debugOn should return true when DEBUG contains terraform")
	}

	// Test when DEBUG contains terraform with other values
	os.Setenv("DEBUG", "something,terraform,other")
	if !DebugOn() {
		t.Error("debugOn should return true when DEBUG contains terraform")
	}

	// Test when DEBUG does not contain terraform
	os.Setenv("DEBUG", "other")
	if DebugOn() {
		t.Error("debugOn should return false when DEBUG does not contain terraform")
	}
}

func TestUnitCommonAddDebug(t *testing.T) {
	// Save original DEBUG env
	originalDebug := os.Getenv("DEBUG")
	defer os.Setenv("DEBUG", originalDebug)

	tests := []struct {
		name        string
		debugEnv    string
		action      interface{}
		content     interface{}
		requestInfo []interface{}
	}{
		{
			name:     "debug off",
			debugEnv: "",
			action:   "TestAction",
			content:  "test content",
		},
		{
			name:     "debug on - simple",
			debugEnv: "terraform",
			action:   "CreateInstance",
			content:  "creating instance",
		},
		{
			name:     "debug on - with map request",
			debugEnv: "terraform",
			action:   "UpdateResource",
			content:  "updating",
			requestInfo: []interface{}{
				map[string]interface{}{"key": "value"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("DEBUG", tt.debugEnv)

			// Should not panic
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("addDebug panicked: %v", r)
				}
			}()

			AddDebug(tt.action, tt.content, tt.requestInfo...)
		})
	}
}

func TestUnitLogsMaskSensitiveValue(t *testing.T) {
	tests := []struct {
		name  string
		input interface{}
		want  interface{}
	}{
		{
			name: "ssl request fields",
			input: map[string]interface{}{
				"DBInstanceId": "rm-123",
				"SSLEnabled":   1,
				"ServerKey":    "-----BEGIN RSA PRIVATE KEY-----",
				"PassWord":     "secret-p@ss",
			},
			want: map[string]interface{}{
				"DBInstanceId": "rm-123",
				"SSLEnabled":   1,
				"ServerKey":    sensitiveValueMask,
				"PassWord":     sensitiveValueMask,
			},
		},
		{
			name: "case and separator insensitive keys",
			input: map[string]interface{}{
				"server_key":                     "key",
				"PrivateKey":                     "key",
				"MASTERUSERPASSWORD":             "key",
				"babelfish_master_user_password": "key",
			},
			want: map[string]interface{}{
				"server_key":                     sensitiveValueMask,
				"PrivateKey":                     sensitiveValueMask,
				"MASTERUSERPASSWORD":             sensitiveValueMask,
				"babelfish_master_user_password": sensitiveValueMask,
			},
		},
		{
			name: "nested map and slice",
			input: map[string]interface{}{
				"Config": map[string]interface{}{
					"MasterUserPassword": "secret",
					"Engine":             "PostgreSQL",
				},
				"Items": []interface{}{
					map[string]interface{}{"PassWord": "secret"},
					"plain",
				},
			},
			want: map[string]interface{}{
				"Config": map[string]interface{}{
					"MasterUserPassword": sensitiveValueMask,
					"Engine":             "PostgreSQL",
				},
				"Items": []interface{}{
					map[string]interface{}{"PassWord": sensitiveValueMask},
					"plain",
				},
			},
		},
		{
			name: "babelfish config json string",
			input: map[string]interface{}{
				"BabelfishConfig": `{"babelfishEnabled":"true","migrationMode":"full-db","masterUsername":"bob","masterUserPassword":"secret"}`,
			},
			want: map[string]interface{}{
				"BabelfishConfig": `{"babelfishEnabled":"true","masterUserPassword":"***","masterUsername":"bob","migrationMode":"full-db"}`,
			},
		},
		{
			name: "unrelated json and plain strings unchanged",
			input: map[string]interface{}{
				"ConnectionString": "rm-123.pg.rds.aliyuncs.com",
				"BabelfishConfig":  `{"babelfishEnabled":"true"}`,
			},
			want: map[string]interface{}{
				"ConnectionString": "rm-123.pg.rds.aliyuncs.com",
				"BabelfishConfig":  `{"babelfishEnabled":"true"}`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(maskSensitiveValue(tt.input))
			if err != nil {
				t.Fatalf("marshal masked value: %v", err)
			}
			want, err := json.Marshal(tt.want)
			if err != nil {
				t.Fatalf("marshal want: %v", err)
			}
			if string(got) != string(want) {
				t.Errorf("maskSensitiveValue() = %s, want %s", got, want)
			}
		})
	}
}

func TestUnitLogsAddDebugMasksSecrets(t *testing.T) {
	originalDebug := os.Getenv("DEBUG")
	defer os.Setenv("DEBUG", originalDebug)
	os.Setenv("DEBUG", "terraform")

	var buf bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(originalOutput)

	request := map[string]interface{}{
		"DBInstanceId":    "rm-123",
		"ServerKey":       "PRIVATE-KEY-MATERIAL",
		"PrivateKey":      "TDE-PRIVATE-KEY-MATERIAL",
		"PassWord":        "PLAIN-TEXT-PASSWORD",
		"BabelfishConfig": `{"masterUsername":"bob","masterUserPassword":"BABELFISH-PASSWORD"}`,
	}
	response := map[string]interface{}{
		"RequestId":          "1",
		"MasterUserPassword": "RESPONSE-PASSWORD",
	}

	AddDebug("ModifyDBInstanceSSL", response, request)

	out := buf.String()
	for _, secret := range []string{"PRIVATE-KEY-MATERIAL", "TDE-PRIVATE-KEY-MATERIAL", "PLAIN-TEXT-PASSWORD", "BABELFISH-PASSWORD", "RESPONSE-PASSWORD"} {
		if strings.Contains(out, secret) {
			t.Errorf("AddDebug leaked secret %q into debug log:\n%s", secret, out)
		}
	}
	for _, expected := range []string{"DBInstanceId", "RequestId", sensitiveValueMask} {
		if !strings.Contains(out, expected) {
			t.Errorf("AddDebug lost non-sensitive field %q in debug log:\n%s", expected, out)
		}
	}
}

func TestUnitLogsAddDebugPreservesPasswordPolicy(t *testing.T) {
	originalDebug := os.Getenv("DEBUG")
	defer os.Setenv("DEBUG", originalDebug)
	os.Setenv("DEBUG", "terraform")

	var buf bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(originalOutput)

	policy := map[string]interface{}{
		"MinPasswordLength":          8,
		"MaxPasswordAge":             90,
		"PasswordReusePrevention":    3,
		"PasswordNotContainUsername": true,
	}
	request := map[string]interface{}{
		"MinPasswordLength":          8,
		"MaxPasswordAge":             90,
		"PasswordReusePrevention":    3,
		"PasswordNotContainUsername": true,
		"PassWord":                   "REQUEST-PASSWORD-SECRET",
	}
	response := map[string]interface{}{
		"PasswordPolicy": policy,
		"PrivateKey":     "RESPONSE-PRIVATE-KEY-SECRET",
		"PrivateKeyData": "KMS-PRIVATE-KEY-SECRET",
		"PrivateKeyBody": "ECS-PRIVATE-KEY-SECRET",
	}

	AddDebug("SetPasswordPolicy", response, request)

	out := buf.String()
	for _, expected := range []string{
		`"MinPasswordLength":8`,
		`"MaxPasswordAge":90`,
		`"PasswordReusePrevention":3`,
		`"PasswordNotContainUsername":true`,
		`"PasswordPolicy":{`,
	} {
		if !strings.Contains(out, expected) {
			t.Errorf("AddDebug redacted non-secret password policy field %q:\n%s", expected, out)
		}
	}
	for _, secret := range []string{"REQUEST-PASSWORD-SECRET", "RESPONSE-PRIVATE-KEY-SECRET", "KMS-PRIVATE-KEY-SECRET", "ECS-PRIVATE-KEY-SECRET"} {
		if strings.Contains(out, secret) {
			t.Errorf("AddDebug leaked secret %q into debug log:\n%s", secret, out)
		}
	}
}
