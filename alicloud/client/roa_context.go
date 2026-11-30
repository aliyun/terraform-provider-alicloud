package client

import (
	"context"
	"fmt"
	"strings"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	roautil "github.com/alibabacloud-go/tea-roa-utils/service"
	roa "github.com/alibabacloud-go/tea-roa/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
)

func (client *AliyunClient) RoaPostWithContext(ctx context.Context, apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
	return client.roaRequestWithContext(ctx, "POST", apiProductCode, apiVersion, pathName, query, headers, body)
}

func (client *AliyunClient) RoaGetWithContext(ctx context.Context, apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
	return client.roaRequestWithContext(ctx, "GET", apiProductCode, apiVersion, pathName, query, headers, body)
}

func (client *AliyunClient) RoaDeleteWithContext(ctx context.Context, apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
	return client.roaRequestWithContext(ctx, "DELETE", apiProductCode, apiVersion, pathName, query, headers, body)
}

func (client *AliyunClient) roaRequestWithContext(ctx context.Context, method string, apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	endpoint, err := client.loadApiEndpointWithContext(ctx, strings.ToLower(ConvertKebabToSnake(apiProductCode)))
	if err != nil {
		return nil, err
	}
	if client.useV4ForProduct(apiProductCode) {
		params := &openapi.Params{Style: tea.String("ROA"), Method: tea.String(method), Version: tea.String(apiVersion),
			Action: tea.String(""), Pathname: tea.String(pathName), ReqBodyType: tea.String("json")}
		return client.commonV4(ctx, apiProductCode, endpoint, params, &openapi.OpenApiRequest{Query: query, Headers: headers, Body: body}, false)
	}
	sdkConfig := client.teaRoaSdkConfig
	sdkConfig.SetEndpoint(endpoint)
	credential, err := client.config.Credential.GetCredential()
	if err != nil || credential == nil {
		return nil, fmt.Errorf("get credential failed. Error: %#v", err)
	}
	sdkConfig.SetAccessKeyId(*credential.AccessKeyId)
	sdkConfig.SetAccessKeySecret(*credential.AccessKeySecret)
	sdkConfig.SetSecurityToken(*credential.SecurityToken)
	conn, err := roa.NewClient(&sdkConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the %s api client: %#v", apiProductCode, err)
	}
	if err := client.applyTeaProxyConfig(conn, endpoint); err != nil {
		return nil, err
	}
	response, err := doRoaRequestWithContext(ctx, conn, apiVersion, method, pathName, query, headers, body)
	if respBody, isExist := response["body"]; isExist && respBody != nil {
		responseBody, ok := respBody.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("unexpected ROA response body of type %T instead of a JSON object", respBody)
		}
		response = responseBody
	}
	return response, formatError(response, err)
}

func doRoaRequestWithContext(ctx context.Context, client *roa.Client, version string, method string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	request := tea.NewRequest()
	request.Protocol = util.DefaultString(client.Protocol, nil)
	request.Method = tea.String(method)
	request.Pathname = tea.String(pathName)
	request.Headers = tea.Merge(map[string]*string{
		"date":                    util.GetDateUTCString(),
		"host":                    client.EndpointHost,
		"accept":                  tea.String("application/json"),
		"x-acs-signature-nonce":   util.GetNonce(),
		"x-acs-signature-method":  tea.String("HMAC-SHA1"),
		"x-acs-signature-version": tea.String("1.0"),
		"x-acs-version":           tea.String(version),
		"user-agent":              util.GetUserAgent(client.UserAgent),
	}, headers)
	if !tea.BoolValue(util.IsUnset(client.SourceIp)) {
		request.Headers["x-acs-source-ip"] = client.SourceIp
	}
	if !tea.BoolValue(util.IsUnset(client.SecureTransport)) {
		request.Headers["x-acs-secure-transport"] = client.SecureTransport
	}
	if !tea.BoolValue(util.IsUnset(body)) {
		request.Body = tea.ToReader(util.ToJSONString(body))
		request.Headers["content-type"] = tea.String("application/json; charset=utf-8")
	}
	if !tea.BoolValue(util.IsUnset(query)) {
		request.Query = query
	}
	accessKeyId, err := client.Credential.GetAccessKeyId()
	if err != nil {
		return nil, err
	}
	accessKeySecret, err := client.Credential.GetAccessKeySecret()
	if err != nil {
		return nil, err
	}
	securityToken, err := client.Credential.GetSecurityToken()
	if err != nil {
		return nil, err
	}
	if !tea.BoolValue(util.Empty(securityToken)) {
		request.Headers["x-acs-accesskey-id"] = accessKeyId
		request.Headers["x-acs-security-token"] = securityToken
	}
	stringToSign := roautil.GetStringToSign(request)
	request.Headers["authorization"] = tea.String("acs " + tea.StringValue(accessKeyId) + ":" + tea.StringValue(roautil.GetSignature(stringToSign, accessKeySecret)))

	readTimeout := tea.IntValue(client.ReadTimeout)
	runtime := map[string]interface{}{
		"timeouted":      "retry",
		"readTimeout":    readTimeout,
		"connectTimeout": tea.IntValue(client.ConnectTimeout),
		"httpProxy":      tea.StringValue(client.HttpProxy),
		"httpsProxy":     tea.StringValue(client.HttpsProxy),
		"noProxy":        tea.StringValue(client.NoProxy),
		"maxIdleConns":   tea.IntValue(client.MaxIdleConns),
		"retry": map[string]interface{}{
			"retryable":   false,
			"maxAttempts": 1,
		},
		"backoff": map[string]interface{}{
			"policy": "no",
			"period": 0,
		},
		"ignoreSSL":  false,
		"httpClient": contextHTTPClient{ctx: ctx, budget: time.Duration(readTimeout) * time.Millisecond},
	}
	response, err := tea.DoRequest(request, runtime)
	if err != nil {
		return nil, err
	}
	if response.Body != nil {
		defer response.Body.Close()
	}
	if tea.BoolValue(util.EqualNumber(response.StatusCode, tea.Int(204))) {
		result := make(map[string]interface{})
		err = tea.Convert(map[string]map[string]*string{"headers": response.Headers}, &result)
		return result, err
	}
	// The signed request is never followed across a redirect (see
	// contextHTTPClient), so a 3xx answer is a non success receipt: the addressed
	// endpoint did not perform the action. It is reported as an explicit
	// rejection even when its body decodes, because treating it as a success
	// would adopt a binding this request never applied.
	if status := tea.IntValue(response.StatusCode); status >= 300 && status < 400 {
		return nil, fmt.Errorf("a signed ROA request is not followed across a redirect: status %d", status)
	}
	payload, err := util.ReadAsJSON(response.Body)
	if err != nil {
		return nil, err
	}
	if tea.BoolValue(util.Is4xx(response.StatusCode)) || tea.BoolValue(util.Is5xx(response.StatusCode)) {
		errorPayload := make(map[string]interface{})
		if payload != nil {
			typedPayload, ok := payload.(map[string]interface{})
			if ok {
				errorPayload = typedPayload
			} else {
				errorPayload["Message"] = fmt.Sprintf("unexpected JSON payload of type %T instead of a JSON object", payload)
			}
		}
		errorPayload["_headers"] = response.Headers
		return nil, tea.NewSDKError(map[string]interface{}{
			"code":       tea.ToString(roa.DefaultAny(errorPayload["Code"], errorPayload["code"])),
			"statusCode": tea.IntValue(response.StatusCode),
			"message":    "code: " + tea.ToString(tea.IntValue(response.StatusCode)) + ", " + tea.ToString(roa.DefaultAny(errorPayload["Message"], errorPayload["message"])) + " request id: " + tea.ToString(roa.DefaultAny(errorPayload["RequestId"], errorPayload["requestId"])),
			"data":       errorPayload,
		})
	}
	result := make(map[string]interface{})
	err = tea.Convert(map[string]interface{}{"headers": response.Headers, "body": payload}, &result)
	result["_headers"] = response.Headers
	return result, err
}
