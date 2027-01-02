// Package logs hosts the provider's debug logging. AddDebug is the
// entry point every resource and data source calls after an API
// response, gated on the DEBUG environment variable. It moved out of
// package alicloud so service packages can reach it without importing
// the monolith. The trace walk starts at runtime.Caller(1) relative to
// AddDebug's own frame, so calling it through a var alias in package
// alicloud preserves the reported call sites exactly.
package logs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"reflect"
	"runtime"
	"strings"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/aliyun-datahub-sdk-go/datahub"
	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore"
	"github.com/aliyun/fc-go-sdk"
	"github.com/denverdino/aliyungo/cs"
)

const DefaultDebugMsg = "\n*************** %s Response *************** \n%s\n%s******************************\n\n"

// sensitiveValueMask replaces debug-log fields that must never be printed in
// clear text, such as private keys and account passwords.
const sensitiveValueMask = "***"

// isSensitiveKey separates secret key families from configuration and public
// metadata whose names merely contain password, privatekey, or secret. The
// switch whitelist keeps public flags such as EventBridge's IsValueSecret
// boolean out of the masked set, along with password-policy fields and the
// non-credential token keys: OpenAPI idempotency ClientToken, list
// pagination NextToken, and bare Token (SLS index tokenization, OSS CNAME
// DNS verification, idempotency; the one credential bearer of a bare Token
// key, the PolarDB lakebase tenant token, is masked by
// redactPolarDBSensitiveValue before it reaches AddDebug).
func isSensitiveKey(key string) bool {
	normalized := strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(key))
	switch normalized {
	case "allowusertochangepassword", "privatekeyfingerprint",
		"minpasswordlength", "minimumpasswordlength",
		"minpassworddifferentchars", "minimumpassworddifferentcharacter",
		"maxpasswordage", "passwordreuseprevention", "passwordnotcontainusername",
		"passwordpolicy", "isvaluesecret",
		// ClearAuthKey is the boolean flag that drops a BGP key, not the key.
		"clienttoken", "nexttoken", "token", "clearauthkey":
		return false
	}
	for _, suffix := range []string{
		"password", "passphrase", "serverkey", "privatekey",
		"privatekeydata", "privatekeybody", "accesskeysecret",
		"clientsecret", "apikeyvalue",
		// Credential key families that previously stayed in the clear:
		// SecretKey (ESA auth conf), Secret/OssAkSecret (RAM/SAE),
		// SecretData (KMS), SecurityToken/XOssSecurityToken (STS headers).
		"secretkey", "secret", "secretdata", "securitytoken",
		// Credential key families completed by the one-shot sweep:
		// ApiKey/apiKey/ModelApiKey (PolarDB AI cluster, agentloop, AI
		// application), AuthKey (BGP), SSLPri (CDN domain certificates),
		// Plaintext (KMS), AuthorizationToken (CR), CodeRepoAccessToken
		// (paiworkspace), AuthToken (arms), the AccessToken/RefreshToken/
		// STSToken families, and the plural Kiali token fields (servicemesh).
		"apikey", "authkey", "sslpri", "plaintext",
		// AppCode (API Gateway app, an alternative calling credential
		// returned by DescribeAppSecurity alongside AppKey/AppSecret).
		"appcode",
		// AccessKey (eflo user access param secret half). The identifier
		// half AccessKeyId stays in the clear, as do the plural
		// ...AccessKeys policy keys (RAM security preferences).
		"accesskey",
		// The PCA private key export pair of cas DescribeCertificatePrivateKey:
		// EncryptedCode is the caller's encryption password and EncryptedData
		// the encrypted private key, so neither may reach a debug log in the
		// clear. The neighboring MSE EncryptedDataKey does not end with
		// encrypteddata and stays public.
		"encryptedcode", "encrypteddata",
		// ParameterValue/parameter_value carry template and stack parameter
		// values (ROS change sets, stack instances, overrides). The sibling
		// ParameterKey identifier stays readable.
		"parametervalue", "userdata",
		"token", "accesstokens", "authtokens",
	} {
		if strings.HasSuffix(normalized, suffix) {
			return true
		}
	}
	return false
}

// maskSensitiveValue returns v with secrets removed: entries with a
// sensitive key are masked at every depth, and string values that embed a
// JSON document with sensitive keys are re-marshaled with those keys masked.
func maskSensitiveValue(v interface{}) interface{} {
	return maskSensitiveValueAt(v, 0)
}

func maskSensitiveValueAt(v interface{}, depth int) interface{} {
	if depth > maskMaxStructuredDepth {
		return sensitiveValueMask
	}
	switch t := v.(type) {
	case json.RawMessage:
		if t == nil {
			return nil
		}
		if !json.Valid(t) {
			return sensitiveValueMask
		}
		decoder := json.NewDecoder(bytes.NewReader(t))
		decoder.UseNumber()
		var parsed interface{}
		if err := decoder.Decode(&parsed); err != nil {
			return sensitiveValueMask
		}
		return maskSensitiveValue(parsed)
	case map[string]json.RawMessage:
		if t == nil {
			return nil
		}
		entries := make(map[string]interface{}, len(t))
		for k, val := range t {
			entries[k] = val
		}
		return maskSensitiveValue(entries)
	case map[string]interface{}:
		masked := make(map[string]interface{}, len(t))
		for k, val := range t {
			if isSensitiveKey(k) {
				masked[k] = sensitiveValueMask
				continue
			}
			masked[k] = maskSensitiveValueAt(val, depth+1)
		}
		return masked
	case []interface{}:
		masked := make([]interface{}, len(t))
		for i, val := range t {
			masked[i] = maskSensitiveValueAt(val, depth+1)
		}
		return masked
	case string:
		if masked, ok := maskSensitiveJSONAt(t, depth+1); ok {
			return masked
		}
		return t
	default:
		return maskSensitiveTypedContainerAt(v, depth)
	}
}

// maskSensitiveTypedContainerAt handles typed slices, arrays and string-keyed
// maps that the type switch above does not match, such as
// []map[string]interface{}. They used to fall through unchanged and print
// their sensitive entries in the clear.
func maskSensitiveTypedContainerAt(v interface{}, depth int) interface{} {
	rv := reflect.ValueOf(v)
	if !rv.IsValid() {
		return v
	}
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		// Keep []byte payloads in their original form for JSON encoding.
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return v
		}
		if rv.Kind() == reflect.Slice && rv.IsNil() {
			return v
		}
		masked := make([]interface{}, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			masked[i] = maskSensitiveValueAt(rv.Index(i).Interface(), depth+1)
		}
		return masked
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String || rv.IsNil() {
			return v
		}
		masked := make(map[string]interface{}, rv.Len())
		for _, key := range rv.MapKeys() {
			if isSensitiveKey(key.String()) {
				masked[key.String()] = sensitiveValueMask
				continue
			}
			masked[key.String()] = maskSensitiveValueAt(rv.MapIndex(key).Interface(), depth+1)
		}
		return masked
	default:
		return v
	}
}

// maskSensitiveJSON masks sensitive keys inside s when s is itself a JSON
// object or array; unrelated strings are returned unchanged.
func maskSensitiveJSON(s string) (string, bool) {
	return maskSensitiveJSONAt(s, 0)
}

func maskSensitiveJSONAt(s string, depth int) (string, bool) {
	trimmed := strings.TrimSpace(s)
	if !strings.HasPrefix(trimmed, "{") && !strings.HasPrefix(trimmed, "[") {
		return s, false
	}
	var parsed interface{}
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return s, false
	}
	orig, origErr := json.Marshal(parsed)
	masked, maskedErr := json.Marshal(maskSensitiveValueAt(parsed, depth))
	if origErr != nil || maskedErr != nil || string(orig) == string(masked) {
		return s, false
	}
	return string(masked), true
}

// maskMaxStructuredDepth bounds maskSensitiveStructuredValue's recursion so
// self-referential values terminate; values past the limit are masked rather
// than printed, erring on the side of redaction.
const maskMaxStructuredDepth = 16

// maskSensitiveStructuredValue extends masking to the two-element AddDebug
// form, where the old SDK passes the typed request/response struct next to
// the *requests.RpcRequest and prints it with %#v. It returns a printable
// copy with sensitive exported fields masked: struct field names and map
// keys go through isSensitiveKey, and string values go through
// maskSensitiveJSON, at every depth.
//
// Unexported fields cannot be read through reflection and are dropped from
// the copy, so wrapper types such as requests.Integer print empty. That is
// an accepted fidelity trade-off of the debug channel: the request header
// already carries Domain/Version/ActionName/Method/Product/Region, and the
// exported fields of the typed struct carry the operation's parameters.
func maskSensitiveStructuredValue(v interface{}, depth int) interface{} {
	if v == nil {
		return nil
	}
	if depth > maskMaxStructuredDepth {
		return sensitiveValueMask
	}
	if raw, ok := v.(json.RawMessage); ok {
		return maskSensitiveValue(raw)
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Ptr, reflect.Interface:
		if rv.IsNil() {
			return nil
		}
		return maskSensitiveStructuredValue(rv.Elem().Interface(), depth+1)
	case reflect.Struct:
		masked := make(map[string]interface{}, rv.NumField())
		rt := rv.Type()
		for i := 0; i < rt.NumField(); i++ {
			if rt.Field(i).PkgPath != "" {
				continue // unexported field, unreadable through reflection
			}
			if isSensitiveKey(rt.Field(i).Name) {
				masked[rt.Field(i).Name] = sensitiveValueMask
				continue
			}
			masked[rt.Field(i).Name] = maskSensitiveStructuredValue(rv.Field(i).Interface(), depth+1)
		}
		return masked
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return v
		}
		masked := make(map[string]interface{}, rv.Len())
		for _, key := range rv.MapKeys() {
			if isSensitiveKey(key.String()) {
				masked[key.String()] = sensitiveValueMask
				continue
			}
			masked[key.String()] = maskSensitiveStructuredValue(rv.MapIndex(key).Interface(), depth+1)
		}
		return masked
	case reflect.Slice, reflect.Array:
		if rv.Kind() == reflect.Slice && rv.IsNil() {
			return nil
		}
		masked := make([]interface{}, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			masked[i] = maskSensitiveStructuredValue(rv.Index(i).Interface(), depth+1)
		}
		return masked
	case reflect.String:
		if masked, ok := maskSensitiveJSON(rv.String()); ok {
			return masked
		}
		return v
	default:
		return v
	}
}

func DebugOn() bool {
	for _, part := range strings.Split(os.Getenv("DEBUG"), ",") {
		if strings.TrimSpace(part) == "terraform" {
			return true
		}
	}
	return false
}

func AddDebug(action, content interface{}, requestInfo ...interface{}) {
	if DebugOn() {
		trace := "[DEBUG TRACE]:\n"
		for skip := 1; skip < 5; skip++ {
			_, filepath, line, _ := runtime.Caller(skip)
			trace += fmt.Sprintf("%s:%d\n", filepath, line)
		}

		if len(requestInfo) > 0 {
			var request = struct {
				Domain     string
				Version    string
				UserAgent  string
				ActionName string
				Method     string
				Product    string
				Region     string
				AK         string
			}{}
			switch requestInfo[0].(type) {
			case *requests.RpcRequest:
				tmp := requestInfo[0].(*requests.RpcRequest)
				request.Domain = tmp.GetDomain()
				request.Version = tmp.GetVersion()
				request.ActionName = tmp.GetActionName()
				request.Method = tmp.GetMethod()
				request.Product = tmp.GetProduct()
				request.Region = tmp.GetRegionId()
			case *requests.RoaRequest:
				tmp := requestInfo[0].(*requests.RoaRequest)
				request.Domain = tmp.GetDomain()
				request.Version = tmp.GetVersion()
				request.ActionName = tmp.GetActionName()
				request.Method = tmp.GetMethod()
				request.Product = tmp.GetProduct()
				request.Region = tmp.GetRegionId()
			case *requests.CommonRequest:
				tmp := requestInfo[0].(*requests.CommonRequest)
				request.Domain = tmp.GetDomain()
				request.Version = tmp.GetVersion()
				request.ActionName = tmp.GetActionName()
				request.Method = tmp.GetMethod()
				request.Product = tmp.GetProduct()
				request.Region = tmp.GetRegionId()
			case *fc.Client:
				client := requestInfo[0].(*fc.Client)
				request.Version = client.Config.APIVersion
				request.Product = "FC"
				request.ActionName = fmt.Sprintf("%s", action)
			case *sls.Client:
				request.Product = "LOG"
				request.ActionName = fmt.Sprintf("%s", action)
			case *tablestore.TableStoreClient:
				request.Product = "OTS"
				request.ActionName = fmt.Sprintf("%s", action)
			case *oss.Client:
				request.Product = "OSS"
				request.ActionName = fmt.Sprintf("%s", action)
			case *datahub.DataHub:
				request.Product = "DataHub"
				request.ActionName = fmt.Sprintf("%s", action)
			case *cs.Client:
				request.Product = "CS"
				request.ActionName = fmt.Sprintf("%s", action)
			}

			requestContent := ""
			if len(requestInfo) > 1 {
				switch requestInfo[1].(type) {
				case *tea.SDKError:
					requestContent = fmt.Sprintf("%#v", requestInfo[1].(*tea.SDKError).Error())
				default:
					// The typed struct used to be printed verbatim with %#v,
					// which leaked every credential field it carried (the
					// old SDK's Password/PrivateKey/... fields).
					requestContent = fmt.Sprintf("%#v", maskSensitiveStructuredValue(requestInfo[1], 0))
				}
			}

			if len(requestInfo) == 1 {
				if v, ok := requestInfo[0].(map[string]interface{}); ok {
					if res, err := json.Marshal(maskSensitiveValue(v)); err == nil {
						requestContent = string(res)
					}
					if res, err := json.Marshal(maskSensitiveValue(content)); err == nil {
						content = string(res)
					}
				}
			}

			// The two-element form carries the typed response in content;
			// mask it with the same rules before the response section prints.
			if len(requestInfo) > 1 {
				content = maskSensitiveStructuredValue(content, 0)
			}

			content = fmt.Sprintf("%vDomain:%v, Version:%v, ActionName:%v, Method:%v, Product:%v, Region:%v\n\n"+
				"*************** %s Request ***************\n%#v\n",
				content, request.Domain, request.Version, request.ActionName,
				request.Method, request.Product, request.Region, request.ActionName, requestContent)
		}

		log.Printf(DefaultDebugMsg, action, content, trace)
	}
}
