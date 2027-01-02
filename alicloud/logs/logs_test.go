package logs

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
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

func TestUnitLogsAddDebugMasksRawJSON(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var debug bytes.Buffer
	original := log.Writer()
	log.SetOutput(&debug)
	t.Cleanup(func() { log.SetOutput(original) })

	const raw = `[{"password":"fake-raw-password","label":"visible-label","number":9007199254740993}]`
	detail := map[string]json.RawMessage{
		"plugins":      json.RawMessage(raw),
		"malformed":    json.RawMessage(`{"password":"fake-invalid-password"`),
		"clientSecret": json.RawMessage(`"fake-sensitive-key"`),
	}
	check := func() {
		t.Helper()
		if got := debug.String(); strings.Contains(got, "fake-") || !strings.Contains(got, "visible-label") || !strings.Contains(got, "9007199254740993") || !strings.Contains(got, sensitiveValueMask) {
			t.Fatal("debug output did not redact raw JSON while preserving safe fields")
		}
		debug.Reset()
	}
	AddDebug("raw JSON", map[string]interface{}{"details": detail}, map[string]interface{}{"details": detail})
	check()
	rpcRequest := &requests.RpcRequest{}
	rpcRequest.InitWithApiInfo("sls", "2020-12-30", "UpdateConfig", "sls", "openAPI")
	AddDebug("raw JSON typed form", detail, rpcRequest, detail)
	check()
	if string(detail["plugins"]) != raw {
		t.Fatal("masking changed the original request")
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
			name: "user data values",
			input: map[string]interface{}{
				"UserData":         "plain-text-user-data",
				"user_data":        "base64-user-data",
				"UserDataInBase64": true,
				"RequestId":        "request-id",
			},
			want: map[string]interface{}{
				"UserData":         sensitiveValueMask,
				"user_data":        sensitiveValueMask,
				"UserDataInBase64": true,
				"RequestId":        "request-id",
			},
		},
		{
			name: "case and separator insensitive keys",
			input: map[string]interface{}{
				"server_key":                     "key",
				"PrivateKey":                     "key",
				"PassPhrase":                     "key",
				"AllowUserToChangePassword":      true,
				"PrivateKeyFingerPrint":          "public-fingerprint",
				"MASTERUSERPASSWORD":             "key",
				"babelfish_master_user_password": "key",
			},
			want: map[string]interface{}{
				"server_key":                     sensitiveValueMask,
				"PrivateKey":                     sensitiveValueMask,
				"PassPhrase":                     sensitiveValueMask,
				"AllowUserToChangePassword":      true,
				"PrivateKeyFingerPrint":          "public-fingerprint",
				"MASTERUSERPASSWORD":             sensitiveValueMask,
				"babelfish_master_user_password": sensitiveValueMask,
			},
		},
		{
			name: "credential secret key family",
			input: map[string]interface{}{
				"SecretKey":      "esa-secret-key",
				"secret_key":     "lower-variant-key",
				"OssAkSecret":    "sae-oss-ak-secret",
				"SecurityToken":  "sts-security-token",
				"security_token": "sts-token-variant",
				"Secret":         "ram-access-key-secret",
				"SecretData":     "kms-secret-data",
				"SecretName":     "public-secret-name",
				"IsValueSecret":  true,
				"NextToken":      "pagination-token",
			},
			want: map[string]interface{}{
				"SecretKey":      sensitiveValueMask,
				"secret_key":     sensitiveValueMask,
				"OssAkSecret":    sensitiveValueMask,
				"SecurityToken":  sensitiveValueMask,
				"security_token": sensitiveValueMask,
				"Secret":         sensitiveValueMask,
				"SecretData":     sensitiveValueMask,
				"SecretName":     "public-secret-name",
				"IsValueSecret":  true,
				"NextToken":      "pagination-token",
			},
		},
		{
			name: "api key, auth key, ssl pri, plaintext, and token families",
			input: map[string]interface{}{
				"ApiKey":                       "polardb-ai-cluster-api-key",
				"apiKey":                       "agentloop-api-key",
				"ModelApiKey":                  "model-api-key",
				"api_key":                      "snake-api-key",
				"AuthKey":                      "bgp-md5-auth-key",
				"SSLPri":                       "cdn-ssl-private-key",
				"Plaintext":                    "kms-plaintext",
				"AuthorizationToken":           "cr-authorization-token",
				"CodeRepoAccessToken":          "code-repo-access-token",
				"AuthToken":                    "arms-auth-token",
				"AccessToken":                  "access-token",
				"access_token":                 "snake-access-token",
				"RefreshToken":                 "refresh-token",
				"StsToken":                     "sts-token",
				"sts_token":                    "snake-sts-token",
				"KialiArmsAuthTokens":          "kiali-arms-auth-tokens",
				"DistributedKialiAccessTokens": "kiali-access-tokens",
				"ClientToken":                  "idempotency-client-token",
				"NextToken":                    "pagination-next-token",
				"Token":                        "sls-index-tokenization",
				"token":                        "sls-tokenization-separators",
				"ClearAuthKey":                 true,
			},
			want: map[string]interface{}{
				"ApiKey":                       sensitiveValueMask,
				"apiKey":                       sensitiveValueMask,
				"ModelApiKey":                  sensitiveValueMask,
				"api_key":                      sensitiveValueMask,
				"AuthKey":                      sensitiveValueMask,
				"SSLPri":                       sensitiveValueMask,
				"Plaintext":                    sensitiveValueMask,
				"AuthorizationToken":           sensitiveValueMask,
				"CodeRepoAccessToken":          sensitiveValueMask,
				"AuthToken":                    sensitiveValueMask,
				"AccessToken":                  sensitiveValueMask,
				"access_token":                 sensitiveValueMask,
				"RefreshToken":                 sensitiveValueMask,
				"StsToken":                     sensitiveValueMask,
				"sts_token":                    sensitiveValueMask,
				"KialiArmsAuthTokens":          sensitiveValueMask,
				"DistributedKialiAccessTokens": sensitiveValueMask,
				"ClientToken":                  "idempotency-client-token",
				"NextToken":                    "pagination-next-token",
				"Token":                        "sls-index-tokenization",
				"token":                        "sls-tokenization-separators",
				"ClearAuthKey":                 true,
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
		{
			name: "parameter value key family and typed map slices",
			input: map[string]interface{}{
				"ParameterKey":    "DBPassword",
				"ParameterValue":  "S3cr3t!",
				"parameter_value": "S3cr3t!",
				"parameter_key":   "DBPassword",
				"Parameters": []map[string]interface{}{
					{"ParameterKey": "DBPassword", "ParameterValue": "S3cr3t!"},
					{"ParameterKey": "RegionId", "ParameterValue": "cn-hangzhou"},
				},
				"TypedNil": []map[string]interface{}(nil),
				"Nested": []map[string]interface{}{
					{
						"ParameterKey":   "DBPassword",
						"ParameterValue": "S3cr3t!",
						"Extra": map[string]string{
							"ParameterKey":   "DBPassword",
							"ParameterValue": "S3cr3t!",
						},
					},
				},
			},
			want: map[string]interface{}{
				"ParameterKey":    "DBPassword",
				"ParameterValue":  sensitiveValueMask,
				"parameter_value": sensitiveValueMask,
				"parameter_key":   "DBPassword",
				"Parameters": []map[string]interface{}{
					{"ParameterKey": "DBPassword", "ParameterValue": sensitiveValueMask},
					{"ParameterKey": "RegionId", "ParameterValue": sensitiveValueMask},
				},
				"TypedNil": []map[string]interface{}(nil),
				"Nested": []map[string]interface{}{
					{
						"ParameterKey":   "DBPassword",
						"ParameterValue": sensitiveValueMask,
						"Extra": map[string]string{
							"ParameterKey":   "DBPassword",
							"ParameterValue": sensitiveValueMask,
						},
					},
				},
			},
		},
		{
			name: "parameter value json string",
			input: map[string]interface{}{
				"TemplateParameters": `{"Parameters":[{"ParameterKey":"DBPassword","ParameterValue":"S3cr3t!"}]}`,
			},
			want: map[string]interface{}{
				"TemplateParameters": `{"Parameters":[{"ParameterKey":"DBPassword","ParameterValue":"***"}]}`,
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
		"UserData":           "RESPONSE-USER-DATA",
	}

	AddDebug("ModifyDBInstanceSSL", response, request)

	out := buf.String()
	for _, secret := range []string{"PRIVATE-KEY-MATERIAL", "TDE-PRIVATE-KEY-MATERIAL", "PLAIN-TEXT-PASSWORD", "BABELFISH-PASSWORD", "RESPONSE-PASSWORD", "RESPONSE-USER-DATA"} {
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

func TestUnitLogsAddDebugMasksROSParameters(t *testing.T) {
	originalDebug := os.Getenv("DEBUG")
	defer os.Setenv("DEBUG", originalDebug)
	os.Setenv("DEBUG", "terraform")

	tests := []struct {
		name     string
		action   string
		request  map[string]interface{}
		response map[string]interface{}
	}{
		{
			name:   "create change set request",
			action: "CreateChangeSet",
			request: map[string]interface{}{
				"ChangeSetName": "cs-public",
				"Parameters": []interface{}{
					map[string]interface{}{
						"ParameterKey":   "DBPassword",
						"ParameterValue": "S3cr3t!",
					},
				},
			},
			response: map[string]interface{}{
				"ChangeSetId": "cs-public",
				"RequestId":   "test-request-id",
			},
		},
		{
			name:   "get change set response",
			action: "GetChangeSet",
			request: map[string]interface{}{
				"ChangeSetId": "cs-public",
			},
			response: map[string]interface{}{
				"ChangeSetId": "cs-public",
				"RequestId":   "test-request-id",
				"Parameters": []map[string]interface{}{
					map[string]interface{}{
						"ParameterKey":   "DBPassword",
						"ParameterValue": "S3cr3t!",
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			originalOutput := log.Writer()
			log.SetOutput(&buf)
			defer log.SetOutput(originalOutput)

			requestBefore, err := json.Marshal(tt.request)
			if err != nil {
				t.Fatalf("marshal request before AddDebug: %v", err)
			}
			responseBefore, err := json.Marshal(tt.response)
			if err != nil {
				t.Fatalf("marshal response before AddDebug: %v", err)
			}

			AddDebug(tt.action, tt.response, tt.request)

			out := buf.String()
			if strings.Contains(out, "S3cr3t!") {
				t.Errorf("AddDebug leaked parameter value into debug log:\n%s", out)
			}
			for _, expected := range []string{"DBPassword", "test-request-id", sensitiveValueMask} {
				if !strings.Contains(out, expected) {
					t.Errorf("AddDebug lost %q in debug log:\n%s", expected, out)
				}
			}

			requestAfter, err := json.Marshal(tt.request)
			if err != nil {
				t.Fatalf("marshal request after AddDebug: %v", err)
			}
			responseAfter, err := json.Marshal(tt.response)
			if err != nil {
				t.Fatalf("marshal response after AddDebug: %v", err)
			}
			if string(requestBefore) != string(requestAfter) {
				t.Errorf("AddDebug mutated request input: before=%s after=%s", requestBefore, requestAfter)
			}
			if string(responseBefore) != string(responseAfter) {
				t.Errorf("AddDebug mutated response input: before=%s after=%s", responseBefore, responseAfter)
			}
		})
	}
}

func TestUnitLogsAddDebugMasksCredentialSecrets(t *testing.T) {
	originalDebug := os.Getenv("DEBUG")
	defer os.Setenv("DEBUG", originalDebug)
	os.Setenv("DEBUG", "terraform")

	var buf bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(originalOutput)

	request := map[string]interface{}{
		"AccessKeyId":     "PUBLIC-REQUEST-AK-ID",
		"AccessKeySecret": "REQUEST-AK-SECRET",
		"ClientId":        "PUBLIC-REQUEST-CLIENT-ID",
		"ClientSecret":    "REQUEST-CLIENT-SECRET",
		"ApiKeyName":      "PUBLIC-REQUEST-API-KEY-NAME",
		"ApiKeyValue":     "REQUEST-API-KEY-SECRET",
		"Nested": []interface{}{
			map[string]interface{}{
				"AccessKeySecret": "NESTED-AK-SECRET",
				"ClientSecret":    "NESTED-CLIENT-SECRET",
				"ApiKeyValue":     "NESTED-API-KEY-SECRET",
				"ClientId":        "PUBLIC-NESTED-CLIENT-ID",
			},
		},
	}
	response := map[string]interface{}{
		"RequestId":       "PUBLIC-REQUEST-ID",
		"AccessKeyId":     "PUBLIC-RESPONSE-AK-ID",
		"AccessKeySecret": "RESPONSE-AK-SECRET",
		"ClientId":        "PUBLIC-RESPONSE-CLIENT-ID",
		"ClientSecret":    "RESPONSE-CLIENT-SECRET",
		"ApiKeyName":      "PUBLIC-RESPONSE-API-KEY-NAME",
		"ApiKeyValue":     "RESPONSE-API-KEY-SECRET",
		"Credentials":     `{"accessKeyId":"PUBLIC-JSON-AK-ID","accessKeySecret":"JSON-AK-SECRET","clientId":"PUBLIC-JSON-CLIENT-ID","clientSecret":"JSON-CLIENT-SECRET","apiKeyValue":"JSON-API-KEY-SECRET","region":"cn-hangzhou"}`,
	}
	requestBefore, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request before AddDebug: %v", err)
	}
	responseBefore, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response before AddDebug: %v", err)
	}

	AddDebug("CreateCredential", response, request)

	out := buf.String()
	for _, secret := range []string{
		"REQUEST-AK-SECRET",
		"REQUEST-CLIENT-SECRET",
		"REQUEST-API-KEY-SECRET",
		"NESTED-AK-SECRET",
		"NESTED-CLIENT-SECRET",
		"NESTED-API-KEY-SECRET",
		"RESPONSE-AK-SECRET",
		"RESPONSE-CLIENT-SECRET",
		"RESPONSE-API-KEY-SECRET",
		"JSON-AK-SECRET",
		"JSON-CLIENT-SECRET",
		"JSON-API-KEY-SECRET",
	} {
		if strings.Contains(out, secret) {
			t.Errorf("AddDebug leaked credential secret %q into debug log:\n%s", secret, out)
		}
	}
	for _, expected := range []string{
		"PUBLIC-REQUEST-AK-ID",
		"PUBLIC-REQUEST-CLIENT-ID",
		"PUBLIC-REQUEST-API-KEY-NAME",
		"PUBLIC-NESTED-CLIENT-ID",
		"PUBLIC-REQUEST-ID",
		"PUBLIC-RESPONSE-AK-ID",
		"PUBLIC-RESPONSE-CLIENT-ID",
		"PUBLIC-RESPONSE-API-KEY-NAME",
		"PUBLIC-JSON-AK-ID",
		"PUBLIC-JSON-CLIENT-ID",
		"cn-hangzhou",
		sensitiveValueMask,
	} {
		if !strings.Contains(out, expected) {
			t.Errorf("AddDebug lost public or non-secret value %q in debug log:\n%s", expected, out)
		}
	}

	requestAfter, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request after AddDebug: %v", err)
	}
	responseAfter, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response after AddDebug: %v", err)
	}
	if string(requestBefore) != string(requestAfter) {
		t.Errorf("AddDebug mutated request input: before=%s after=%s", requestBefore, requestAfter)
	}
	if string(responseBefore) != string(responseAfter) {
		t.Errorf("AddDebug mutated response input: before=%s after=%s", responseBefore, responseAfter)
	}
}

func TestUnitLogsAddDebugMasksSecretKeyFamily(t *testing.T) {
	originalDebug := os.Getenv("DEBUG")
	defer os.Setenv("DEBUG", originalDebug)
	os.Setenv("DEBUG", "terraform")

	var buf bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(originalOutput)

	// SecretKey must be masked at every depth ESA carries it: nested origin
	// maps, and embedded S3Delivery JSON strings.
	request := map[string]interface{}{
		"Origins": []interface{}{
			map[string]interface{}{
				"AuthType":    "stsv1",
				"AccessKeyId": "PUBLIC-ORIGIN-AK-ID",
				"SecretKey":   "ORIGIN-POOL-SECRET-KEY",
			},
		},
		"S3Delivery":    `{"bucket":"public-bucket","secretKey":"S3-DELIVERY-SECRET-KEY"}`,
		"OssAkSecret":   "SAE-OSS-AK-SECRET",
		"SecurityToken": "STS-SECURITY-TOKEN",
		"Secret":        "RAM-ACCESS-KEY-SECRET",
		"IsValueSecret": true,
		"NextToken":     "PUBLIC-NEXT-TOKEN",
	}
	response := map[string]interface{}{
		"RequestId":  "PUBLIC-REQUEST-ID",
		"SecretData": "RESPONSE-KMS-SECRET-DATA",
	}
	requestBefore, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request before AddDebug: %v", err)
	}
	responseBefore, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response before AddDebug: %v", err)
	}

	AddDebug("CreateOriginPool", response, request)

	out := buf.String()
	for _, secret := range []string{
		"ORIGIN-POOL-SECRET-KEY",
		"S3-DELIVERY-SECRET-KEY",
		"SAE-OSS-AK-SECRET",
		"STS-SECURITY-TOKEN",
		"RAM-ACCESS-KEY-SECRET",
		"RESPONSE-KMS-SECRET-DATA",
	} {
		if strings.Contains(out, secret) {
			t.Errorf("AddDebug leaked credential secret %q into debug log:\n%s", secret, out)
		}
	}
	for _, expected := range []string{
		"PUBLIC-ORIGIN-AK-ID",
		"public-bucket",
		"PUBLIC-REQUEST-ID",
		"PUBLIC-NEXT-TOKEN",
		`\"IsValueSecret\":true`,
		sensitiveValueMask,
	} {
		if !strings.Contains(out, expected) {
			t.Errorf("AddDebug lost non-secret value %q in debug log:\n%s", expected, out)
		}
	}

	requestAfter, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request after AddDebug: %v", err)
	}
	responseAfter, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response after AddDebug: %v", err)
	}
	if string(requestBefore) != string(requestAfter) {
		t.Errorf("AddDebug mutated request input: before=%s after=%s", requestBefore, requestAfter)
	}
	if string(responseBefore) != string(responseAfter) {
		t.Errorf("AddDebug mutated response input: before=%s after=%s", responseBefore, responseAfter)
	}
}

func TestUnitLogsAddDebugMasksPcaPrivateKeyExportPair(t *testing.T) {
	originalDebug := os.Getenv("DEBUG")
	defer os.Setenv("DEBUG", originalDebug)
	os.Setenv("DEBUG", "terraform")

	var buf bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(originalOutput)

	// cas DescribeCertificatePrivateKey exchanges the caller's encryption
	// password for the encrypted private key; both halves of the pair must be
	// masked, while the neighboring MSE EncryptedDataKey stays public.
	request := map[string]interface{}{
		"Identifier":    "PUBLIC-CERT-IDENTIFIER",
		"EncryptedCode": "PRIVATE-KEY-PASSWORD",
	}
	response := map[string]interface{}{
		"RequestId":        "PUBLIC-REQUEST-ID",
		"EncryptedData":    "-----BEGIN ENCRYPTED PRIVATE KEY-----",
		"EncryptedDataKey": "PUBLIC-MSE-DATA-KEY",
	}

	AddDebug("DescribeCertificatePrivateKey", response, request)

	out := buf.String()
	for _, secret := range []string{
		"PRIVATE-KEY-PASSWORD",
		"-----BEGIN ENCRYPTED PRIVATE KEY-----",
	} {
		if strings.Contains(out, secret) {
			t.Errorf("AddDebug leaked PCA private key export secret %q into debug log:\n%s", secret, out)
		}
	}
	for _, expected := range []string{
		"PUBLIC-CERT-IDENTIFIER",
		"PUBLIC-REQUEST-ID",
		"PUBLIC-MSE-DATA-KEY",
		sensitiveValueMask,
	} {
		if !strings.Contains(out, expected) {
			t.Errorf("AddDebug lost non-secret value %q in debug log:\n%s", expected, out)
		}
	}
}

func TestUnitLogsAddDebugMasksApiKeyAndTokenFamilies(t *testing.T) {
	originalDebug := os.Getenv("DEBUG")
	defer os.Setenv("DEBUG", originalDebug)
	os.Setenv("DEBUG", "terraform")

	var buf bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(originalOutput)

	// DescribeAIDBClusterApiKeys returns ApiKeys items whose ApiKey is a
	// plaintext credential; agentloop reads the same family as camelCase
	// apiKey, paiworkspace carries CodeRepoAccessToken in requests, and
	// servicemesh carries the plural Kiali token fields. ClientToken,
	// NextToken, bare Token, and the ClearAuthKey flag stay in the clear.
	request := map[string]interface{}{
		"DBClusterId":         "pc-public-cluster-id",
		"ApiKeySecret":        "REQUEST-API-KEY-SECRET",
		"AuthKey":             "REQUEST-BGP-AUTH-KEY",
		"SSLPri":              "REQUEST-CDN-SSL-PRIVATE-KEY",
		"Plaintext":           "REQUEST-KMS-PLAINTEXT",
		"CodeRepoAccessToken": "REQUEST-CODE-REPO-ACCESS-TOKEN",
		"ClearAuthKey":        false,
		"ClientToken":         "PUBLIC-IDEMPOTENCY-CLIENT-TOKEN",
		"NextToken":           "PUBLIC-PAGINATION-NEXT-TOKEN",
		"Token":               "PUBLIC-IDEMPOTENCY-TOKEN",
	}
	response := map[string]interface{}{
		"RequestId": "PUBLIC-REQUEST-ID",
		"ApiKeys": []interface{}{
			map[string]interface{}{
				"ApiKeyName": "PUBLIC-API-KEY-NAME",
				"ApiKey":     "POLARDB-AI-CLUSTER-API-KEY",
				"Status":     "Enabled",
			},
		},
		"apiKey":                       "AGENTLOOP-API-KEY",
		"ModelApiKey":                  "MODEL-API-KEY",
		"AuthorizationToken":           "CR-AUTHORIZATION-TOKEN",
		"AuthToken":                    "ARMS-AUTH-TOKEN",
		"KialiArmsAuthTokens":          "KIALI-ARMS-AUTH-TOKENS",
		"DistributedKialiAccessTokens": "KIALI-ACCESS-TOKENS",
		"AppKey":                       "PUBLIC-APP-KEY-IDENTIFIER",
	}
	requestBefore, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request before AddDebug: %v", err)
	}
	responseBefore, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response before AddDebug: %v", err)
	}

	AddDebug("DescribeAIDBClusterApiKeys", response, request)

	out := buf.String()
	for _, secret := range []string{
		"REQUEST-API-KEY-SECRET",
		"REQUEST-BGP-AUTH-KEY",
		"REQUEST-CDN-SSL-PRIVATE-KEY",
		"REQUEST-KMS-PLAINTEXT",
		"REQUEST-CODE-REPO-ACCESS-TOKEN",
		"POLARDB-AI-CLUSTER-API-KEY",
		"AGENTLOOP-API-KEY",
		"MODEL-API-KEY",
		"CR-AUTHORIZATION-TOKEN",
		"ARMS-AUTH-TOKEN",
		"KIALI-ARMS-AUTH-TOKENS",
		"KIALI-ACCESS-TOKENS",
	} {
		if strings.Contains(out, secret) {
			t.Errorf("AddDebug leaked credential secret %q into debug log:\n%s", secret, out)
		}
	}
	for _, expected := range []string{
		"pc-public-cluster-id",
		"PUBLIC-IDEMPOTENCY-CLIENT-TOKEN",
		"PUBLIC-PAGINATION-NEXT-TOKEN",
		"PUBLIC-IDEMPOTENCY-TOKEN",
		"PUBLIC-REQUEST-ID",
		"PUBLIC-API-KEY-NAME",
		"Enabled",
		"PUBLIC-APP-KEY-IDENTIFIER",
		`\"ClearAuthKey\":false`,
		sensitiveValueMask,
	} {
		if !strings.Contains(out, expected) {
			t.Errorf("AddDebug lost non-secret value %q in debug log:\n%s", expected, out)
		}
	}

	requestAfter, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request after AddDebug: %v", err)
	}
	responseAfter, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response after AddDebug: %v", err)
	}
	if string(requestBefore) != string(requestAfter) {
		t.Errorf("AddDebug mutated request input: before=%s after=%s", requestBefore, requestAfter)
	}
	if string(responseBefore) != string(responseAfter) {
		t.Errorf("AddDebug mutated response input: before=%s after=%s", responseBefore, responseAfter)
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

func TestUnitLogsAddDebugClassifiesSecretsAndPublicMetadata(t *testing.T) {
	originalDebug := os.Getenv("DEBUG")
	defer os.Setenv("DEBUG", originalDebug)
	os.Setenv("DEBUG", "terraform")

	var buf bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(originalOutput)

	request := map[string]interface{}{
		"ServerKey":                 "SERVER-KEY-SECRET",
		"PrivateKey":                "PRIVATE-KEY-SECRET",
		"PrivateKeyData":            "PRIVATE-DATA-SECRET",
		"PrivateKeyBody":            "PRIVATE-BODY-SECRET",
		"PassPhrase":                "BASTION-PASS-SECRET",
		"PassWord":                  "PASSWORD-SECRET",
		"AllowUserToChangePassword": true,
		"PrivateKeyFingerPrint":     "PUBLIC-FINGERPRINT",
		"Nested": []interface{}{
			map[string]interface{}{
				"PassPhrase":        "NESTED-PASS-SECRET",
				"MinPasswordLength": 8,
			},
		},
		"BabelfishConfig": `{"masterUserPassword":"JSON-PASS-SECRET","AllowUserToChangePassword":true,"PrivateKeyFingerPrint":"PUBLIC-NESTED-FINGERPRINT"}`,
	}
	response := map[string]interface{}{
		"RequestId":                 "1",
		"PassPhrase":                "RESPONSE-PASS-SECRET",
		"AllowUserToChangePassword": false,
		"PrivateKeyFingerPrint":     "PUBLIC-RESPONSE-FINGERPRINT",
		"PasswordPolicy": map[string]interface{}{
			"MaxPasswordAge": 90,
		},
	}
	requestBefore, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request before AddDebug: %v", err)
	}
	responseBefore, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response before AddDebug: %v", err)
	}

	AddDebug("CreateHostShareKey", response, request)

	out := buf.String()
	for _, secret := range []string{
		"SERVER-KEY-SECRET",
		"PRIVATE-KEY-SECRET",
		"PRIVATE-DATA-SECRET",
		"PRIVATE-BODY-SECRET",
		"BASTION-PASS-SECRET",
		"PASSWORD-SECRET",
		"NESTED-PASS-SECRET",
		"JSON-PASS-SECRET",
		"RESPONSE-PASS-SECRET",
	} {
		if strings.Contains(out, secret) {
			t.Errorf("AddDebug leaked secret %q into debug log:\n%s", secret, out)
		}
	}
	for _, expected := range []string{
		`\"AllowUserToChangePassword\":true`,
		`"AllowUserToChangePassword":false`,
		"PUBLIC-FINGERPRINT",
		"PUBLIC-NESTED-FINGERPRINT",
		"PUBLIC-RESPONSE-FINGERPRINT",
		`\"MinPasswordLength\":8`,
		`"MaxPasswordAge":90`,
		`"PasswordPolicy":{`,
		sensitiveValueMask,
	} {
		if !strings.Contains(out, expected) {
			t.Errorf("AddDebug lost non-secret value %q in debug log:\n%s", expected, out)
		}
	}

	requestAfter, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request after AddDebug: %v", err)
	}
	responseAfter, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response after AddDebug: %v", err)
	}
	if string(requestBefore) != string(requestAfter) {
		t.Errorf("AddDebug mutated request input: before=%s after=%s", requestBefore, requestAfter)
	}
	if string(responseBefore) != string(responseAfter) {
		t.Errorf("AddDebug mutated response input: before=%s after=%s", responseBefore, responseAfter)
	}
}

func TestUnitLogsMaskSensitiveValueAccessKeyFamily(t *testing.T) {
	tests := []struct {
		name  string
		input interface{}
		want  interface{}
	}{
		{
			name: "eflo user access param json string",
			input: map[string]interface{}{
				"RegionId":        "cn-wulanchabu",
				"UserAccessParam": `{"AccessId":"public-access-id","AccessKey":"eflo-user-access-key","Endpoint":"eflo.cn-wulanchabu.erp.aliyun.com"}`,
			},
			want: map[string]interface{}{
				"RegionId":        "cn-wulanchabu",
				"UserAccessParam": `{"AccessId":"public-access-id","AccessKey":"***","Endpoint":"eflo.cn-wulanchabu.erp.aliyun.com"}`,
			},
		},
		{
			name: "access key secret half masked, identifier half and plural policy keys clear",
			input: map[string]interface{}{
				"AccessKey":                   "eflo-user-access-key",
				"AccessKeyId":                 "public-access-key-id",
				"MaxIdleDaysForAccessKeys":    90,
				"AllowUserToManageAccessKeys": true,
			},
			want: map[string]interface{}{
				"AccessKey":                   sensitiveValueMask,
				"AccessKeyId":                 "public-access-key-id",
				"MaxIdleDaysForAccessKeys":    90,
				"AllowUserToManageAccessKeys": true,
			},
		},
		{
			// amqpopen and esa carry identifier-half key names that the
			// suffix deliberately over-masks: masking a debug-log field that
			// turns out to be an identifier costs log fidelity, printing a
			// credential costs the secret.
			name: "identifier-half lookalikes are over-masked",
			input: map[string]interface{}{
				"accessKey":        "amqp-open-identifier-half",
				"accountAccessKey": "amqp-open-account-identifier",
				"AccessKeys":       "esa-auth-conf-identifier",
			},
			want: map[string]interface{}{
				"accessKey":        sensitiveValueMask,
				"accountAccessKey": sensitiveValueMask,
				"AccessKeys":       "esa-auth-conf-identifier",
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

// sagClientUserLikeRequest mirrors the old SDK's generated request shape
// (embedded *requests.RpcRequest plus exported credential fields) used by
// the two-element AddDebug form that smartag and slb call.
type sagClientUserLikeRequest struct {
	*requests.RpcRequest
	SmartAGId string
	UserMail  string
	UserName  string
	Password  string
	Bandwidth int
	Nested    map[string]interface{}
}

type sagClientUserLikeResponse struct {
	RequestId string
	UserName  string
	Password  string
}

func TestUnitLogsAddDebugMasksTypedStructForm(t *testing.T) {
	originalDebug := os.Getenv("DEBUG")
	defer os.Setenv("DEBUG", originalDebug)
	os.Setenv("DEBUG", "terraform")

	var buf bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(originalOutput)

	// The KMS-decrypted plaintext password lands on the typed struct's
	// Password field; the nested map mirrors slb's server-certificate
	// payload carrying PrivateKey. A zero-value RpcRequest dereferences
	// its nil embedded baseRequest in AddDebug's getters, so mirror how
	// the generated smartag constructors initialize it.
	rpcRequest := &requests.RpcRequest{}
	rpcRequest.InitWithApiInfo("smartag", "2018-03-13", "CreateSmartAccessGatewayClientUser", "smartag", "openAPI")
	request := &sagClientUserLikeRequest{
		RpcRequest: rpcRequest,
		SmartAGId:  "sag-xyz-public-id",
		UserMail:   "user@example.com",
		UserName:   "public-user-name",
		Password:   "TYPED-STRUCT-PASSWORD",
		Bandwidth:  2,
		Nested: map[string]interface{}{
			"PrivateKey": "TYPED-STRUCT-PRIVATE-KEY",
			"VpcId":      "vpc-public-id",
		},
	}
	response := &sagClientUserLikeResponse{
		RequestId: "PUBLIC-REQUEST-ID",
		UserName:  "public-user-name",
		Password:  "TYPED-STRUCT-RESPONSE-PASSWORD",
	}

	AddDebug("CreateSmartAccessGatewayClientUser", response, request.RpcRequest, request)

	out := buf.String()
	for _, secret := range []string{
		"TYPED-STRUCT-PASSWORD",
		"TYPED-STRUCT-PRIVATE-KEY",
		"TYPED-STRUCT-RESPONSE-PASSWORD",
	} {
		if strings.Contains(out, secret) {
			t.Errorf("AddDebug leaked secret %q from the typed struct form:\n%s", secret, out)
		}
	}
	for _, expected := range []string{
		"sag-xyz-public-id",
		"user@example.com",
		"public-user-name",
		"PUBLIC-REQUEST-ID",
		"vpc-public-id",
		sensitiveValueMask,
	} {
		if !strings.Contains(out, expected) {
			t.Errorf("AddDebug lost non-secret value %q from the typed struct form:\n%s", expected, out)
		}
	}

	if request.Password != "TYPED-STRUCT-PASSWORD" {
		t.Errorf("AddDebug mutated the typed request struct: Password=%q", request.Password)
	}
	if request.Nested["PrivateKey"] != "TYPED-STRUCT-PRIVATE-KEY" {
		t.Errorf("AddDebug mutated the typed request struct: Nested[PrivateKey]=%q", request.Nested["PrivateKey"])
	}
	if response.Password != "TYPED-STRUCT-RESPONSE-PASSWORD" {
		t.Errorf("AddDebug mutated the typed response struct: Password=%q", response.Password)
	}
}
