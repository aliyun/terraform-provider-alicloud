package apigateway

type ApiGatewayRequestConfig struct {
	Protocol            string `json:"requestProtocol"`
	Method              string `json:"requestHttpMethod"`
	Path                string `json:"requestPath"`
	Mode                string `json:"requestMode"`
	BodyFormat          string `json:"bodyFormat"`
	PostBodyDescription string `json:"postBodyDescription,omitempty"`
	BodyModel           string `json:"bodyModel,omitempty"`
}

type ApiGatewayFunctionComputeConfig struct {
	FunctionVersion     string `json:"fcVersion"`
	FunctionType        string `json:"fcType"`
	FunctionBaseUrl     string `json:"fcBaseUrl"`
	Path                string `json:"path"`
	Method              string `json:"method"`
	OnlyBusinessPath    bool   `json:"onlyBusinessPath"`
	Qualifier           string `json:"qualifier"`
	Region              string `json:"fcRegionId"`
	ServiceName         string `json:"serviceName"`
	FunctionName        string `json:"functionName"`
	Arn                 string `json:"roleArn"`
	ContentTypeCategory string `json:"contentTypeCatagory"`
	ContentTypeValue    string `json:"contentTypeValue"`
}

type ApiGatewayVpcConfig struct {
	Name      string `json:"name"`
	VpcScheme string `json:"vpcScheme"`
}

type ApiGatewayServiceConfig struct {
	Protocol            string                          `json:"serviceProtocol"`
	Address             string                          `json:"serviceAddress"`
	Method              string                          `json:"serviceHttpMethod"`
	Path                string                          `json:"servicePath"`
	Timeout             int                             `json:"serviceTimeout"`
	ContentTypeCategory string                          `json:"contentTypeCatagory"`
	ContentTypeValue    string                          `json:"contentTypeValue"`
	MockEnable          string                          `json:"mock"`
	MockResult          string                          `json:"mockResult"`
	VpcEnable           string                          `json:"serviceVpcEnable"`
	FcConfig            ApiGatewayFunctionComputeConfig `json:"functionComputeConfig"`
	VpcConfig           ApiGatewayVpcConfig             `json:"vpcConfig"`
	AoneName            string                          `json:"aoneAppName"`
}

type ApiGatewayRequestParam struct {
	Type             string `json:"parameterType"`
	Name             string `json:"name"`
	ApiParameterName string `json:"apiParameterName"`
	Description      string `json:"description"`
	In               string `json:"location"`
	Required         string `json:"required"`
	DefualtValue     string `json:"defaultValue"`
	DemoValue        string `json:"demoValue,omitempty"`
	EnumValue        string `json:"enumValue,omitempty"`
	// Pointer types keep an explicit 0 boundary on the wire: with plain
	// int64 and omitempty, a configured bound of 0 (a valid value) is
	// indistinguishable from an unset one and silently dropped, so it can
	// never be applied or updated.
	MinValue  *int64 `json:"minValue,omitempty"`
	MaxValue  *int64 `json:"maxValue,omitempty"`
	MaxLength *int64 `json:"maxLength,omitempty"`
}

type ApiGatewayServiceParam struct {
	Name        string `json:"serviceParameterName"`
	In          string `json:"location"`
	Type        string `json:"parameterType"`
	Catalog     string `json:"parameterCatalog"`
	DemoValue   string `json:"demoValue,omitempty"`
	Description string `json:"description,omitempty"`
}

type ApiGatewayOpenIdConnectConfig struct {
	OpenIdApiType    string `json:"openIdApiType,omitempty"`
	IdTokenParamName string `json:"idTokenParamName,omitempty"`
	PublicKeyId      string `json:"publicKeyId,omitempty"`
	PublicKey        string `json:"publicKey,omitempty"`
}

type ApiGatewayErrorCodeSample struct {
	Code        string `json:"Code"`
	Message     string `json:"Message"`
	Description string `json:"Description,omitempty"`
	Model       string `json:"Model,omitempty"`
}

type ApiGatewayParameterMap struct {
	RequestParamName string `json:"requestParameterName"`
	ServiceParamName string `json:"serviceParameterName"`
}

type ApiGatewayUserLogConfig struct {
	RequestBody     bool   `json:"requestBody"`
	ResponseBody    bool   `json:"responseBody"`
	QueryString     string `json:"queryString"`
	RequestHeaders  string `json:"requestHeaders"`
	ResponseHeaders string `json:"responseHeaders"`
	JwtClaims       string `json:"jwtClaims"`
}

const (
	CatalogRequest           = "REQUEST"
	CatalogConstant          = "CONSTANT"
	CatalogSystem            = "SYSTEM"
	ResultType               = "JSON"
	Visibility               = "PRIVATE"
	AllowSignatureMethod     = "HmacSHA256"
	WebSocketApiType         = "COMMON"
	DeployCommonDescription  = "Terraform Deploy"
	StageNamePre             = "PRE"
	StageNameRelease         = "RELEASE"
	StageNameTest            = "TEST"
	AuthorizationDone        = "DONE"
	ApigatewayDefaultAddress = "http://www.aliyun.com"
	ApigatewayDefaultTimeout = 30
)

var ApiGatewayStageNames = []string{StageNamePre, StageNameRelease, StageNameTest}
