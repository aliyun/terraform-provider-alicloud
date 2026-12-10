package client

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	"github.com/alibabacloud-go/tea/tea"
	otsCommon "github.com/aliyun/aliyun-tablestore-go-sdk/common"
	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore"
	otsTunnel "github.com/aliyun/aliyun-tablestore-go-sdk/tunnel"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

// OTS reaches the service through four request paths: the control-plane POP
// API (product "ots", version "2016-06-20"), the REST data plane (product
// "tablestore", version "2020-12-09"), and the table and tunnel SDK clients.
// Only the table and tunnel SDKs can sign AKv4 themselves, so the other two
// paths are routed through the provider's common V4 layer. All four are
// selected by sign_version.default = v4 without an "ots" product override
// away from v4; every other configuration keeps the master signing behavior.

const (
	otsPopApiVersion  = "2016-06-20"
	otsV4Product      = "ots"
	otsV4RegionError  = "sign_version.default = v4 requires a signing region"
	otsTunnelV4Notice = "OTS tunnel workers are not supported with sign_version.default = v4"
)

// UseOtsV4 reports whether the OTS request paths sign with V4. The service
// package branches on this because the control-plane and REST call sites own
// legacy SDK request structs that cannot be signed by V4.
func (client *AliyunClient) UseOtsV4() bool {
	return client.useV4ForProduct(otsV4Product)
}

// otsV4SigningRegion returns the region used in OTS V4 credential scopes and
// the x-ots-signregion header. EO instances configure the physical region;
// the common V4 layer keeps the same requirement for the gateway paths.
func (client *AliyunClient) otsV4SigningRegion() (string, error) {
	if client.config.RegionId == "" {
		return "", fmt.Errorf("%s", otsV4RegionError)
	}
	return client.config.RegionId, nil
}

// otsV4CredentialsProvider adapts the provider credential chain to the
// tablestore SDK's CredentialsV4 mechanism. Both SDKs ask for credentials on
// every request, so GetRefreshCredential keeps temporary credentials as fresh
// as the v1 clients, and common.CreateByCredentials derives the daily OTS V4
// signing key for the configured region.
type otsV4CredentialsProvider struct {
	client *AliyunClient
	region string
}

func (provider *otsV4CredentialsProvider) GetCredentials() otsCommon.Credentials {
	accessKey, secretKey, token := provider.client.config.GetRefreshCredential()
	// V4Credentials.GetSnapshot drops V4SigningStsToken (an SDK v1.9.3 gap)
	// while both SDK request layers read the token from the snapshot, so the
	// token is restored on the snapshot the SDK signs with.
	snapshot := otsCommon.CreateByCredentials(&otsCommon.DefaultCredentials{
		AccessKeyID:     accessKey,
		AccessKeySecret: secretKey,
		SecurityToken:   token,
	}, provider.region).GetSnapshot()
	snapshot.V4SigningStsToken = token
	return snapshot
}

func (client *AliyunClient) newOtsV4CredentialsProvider() (otsCommon.CredentialsProvider, error) {
	region, err := client.otsV4SigningRegion()
	if err != nil {
		return nil, err
	}
	return &otsV4CredentialsProvider{client: client, region: region}, nil
}

// otsTunnelV4Client adapts a *otsTunnel.TunnelApi carrying both the V4
// credentials provider and the external headers to the TunnelClient interface
// the OTS service expects. The SDK has no constructor combining a credentials
// provider with external headers, and DefaultTunnelClient wraps an
// unexported api, so the adapter delegates the metadata API and reports
// tunnel workers explicitly: no provider code builds workers, and a silent
// fallback to v1 signing would hide the missing V4 support.
type otsTunnelV4Client struct {
	*otsTunnel.TunnelApi
}

func (c *otsTunnelV4Client) NewTunnelWorker(tunnelId string, workerConfig *otsTunnel.TunnelWorkerConfig) (otsTunnel.TunnelWorker, error) {
	return nil, fmt.Errorf("%s", otsTunnelV4Notice)
}

// OtsPopV4 invokes an OTS control-plane POP API (product "ots", version
// "2016-06-20") through the provider's RPC path, which selects the common V4
// signing layer for this product. The legacy POP SDK client can only sign
// HMAC-SHA1, so the V4 branch bypasses it entirely. The endpoint chain
// mirrors WithOtsClient: the dedicated ots_openapi override first, then the
// env/rules/location resolution the RPC path would apply, with the same
// host-only validation and scheme trim the V1 constructor applies, so the
// legacy attachment fallback to the generic "ots" entry is preserved while a
// dedicated ots_openapi value keeps both signing paths on one host.
// SourceIp and SecureTransport are carried as query parameters the same way
// the legacy client injected them. The response is the raw map; callers
// convert it into the legacy POP response struct.
func (client *AliyunClient) OtsPopV4(method string, action string, query map[string]interface{}) (map[string]interface{}, error) {
	if query == nil {
		query = make(map[string]interface{})
	}
	if _, ok := query["RegionId"]; !ok {
		query["RegionId"] = client.RegionId
	}
	if _, ok := query["SourceIp"]; !ok && client.config.SourceIp != "" {
		query["SourceIp"] = client.config.SourceIp
	}
	if _, ok := query["SecureTransport"]; !ok && client.config.SecureTransport != "" {
		query["SecureTransport"] = client.config.SecureTransport
	}
	// The resolved endpoint may come from the env/local endpoint file fallback
	// and becomes the request host, so it still has to pass the ots_openapi
	// host-only validation before it is trimmed.
	endpoint := client.config.OtsOpenapiEndpoint
	if endpoint == "" {
		var err error
		endpoint, err = client.loadApiEndpoint(otsV4Product)
		if err != nil {
			return nil, err
		}
	}
	if err := ValidateOtsOpenapiEndpoint(endpoint); err != nil {
		return nil, err
	}
	return otsV4Response(client.rpcRequest(method, otsV4Product, otsPopApiVersion, action, query, nil, false, trimEndpointScheme(endpoint)))
}

// OtsRestV4 sends an OTS REST data-plane request through the common V4 layer
// with the same ROA style the roaRequest V4 branch uses. The endpoint chain
// mirrors NewOtsRoaClient: the dedicated ots_openapi override wins for the
// openapi product codes (tablestore and ots), then config.Endpoints under the
// product code, then the legacy custom-site fallback of the endpoints.ots
// value, then the env/rule/location loader, with the same host-only
// validation and scheme trim the V1 constructor applies. The data-plane-only
// forms of endpoints.ots — the {instance} template and the official regional
// shared host — are skipped by the fallback so those configurations keep
// resolving the documented default tablestore.{region}.aliyuncs.com host for
// the openapi calls instead of a data-only host. The call is a single
// attempt: the OTS callers own their temporarily-unavailable retry loop,
// matching the v1 path's plain runtime.
func (client *AliyunClient) OtsRestV4(product string, version string, actionPath string, method string, urlQuery map[string]*string, headers map[string]*string, requestBody map[string]interface{}) (map[string]interface{}, error) {
	// The OTS openapi is published under the "tablestore" product code while
	// the provider exposes the openapi endpoint override as "ots_openapi".
	otsOpenapi := product == "tablestore" || product == "ots"
	endpoint := ""
	if otsOpenapi {
		endpoint = client.config.OtsOpenapiEndpoint
	}
	if endpoint == "" {
		// first, load endpoint by user setting
		if v, ok := client.config.Endpoints.Load(product); ok && v.(string) != "" {
			endpoint = v.(string)
		}
		// second, the legacy custom-site fallback of the endpoints.ots value:
		// an EO deployment that routes the data plane through a private site
		// usually serves the control-plane openapi on the same site, so a
		// custom-site endpoint without an ots_openapi override keeps routing
		// the openapi calls there (Aone 80198121). Data-plane-only forms are
		// skipped so the control plane keeps its own host.
		if endpoint == "" && isOtsCustomSiteEndpoint(client.config.OtsEndpoint) {
			endpoint = client.config.OtsEndpoint
		}
		// third, load endpoint by serverside rule
		if endpoint == "" {
			if err := client.loadEndpoint(context.Background(), product); err != nil {
				return nil, err
			}
			if v, ok := client.config.Endpoints.Load(product); ok && v.(string) != "" {
				endpoint = v.(string)
			}
		}
	}
	// The OTS openapi endpoint is written verbatim into the request host of
	// the V4 wire (see trimEndpointScheme below), so a resolved value that
	// still carries a path — including one coming from the env/local endpoint
	// file fallback — must be rejected instead of silently producing a
	// malformed host.
	if otsOpenapi {
		if err := ValidateOtsOpenapiEndpoint(endpoint); err != nil {
			return nil, err
		}
	}
	// The common V4 layer composes the URL from the configured protocol, so a
	// scheme carried by the endpoint must be reduced to its host, the same
	// trim the V1 constructor applies.
	endpoint = trimEndpointScheme(endpoint)
	if endpoint == "" {
		return nil, fmt.Errorf("[ERROR] missing the product %s endpoint", product)
	}
	params := &openapi.Params{Style: tea.String("ROA"), Method: tea.String(method), Version: tea.String(version),
		Pathname: tea.String(actionPath), ReqBodyType: tea.String("json")}
	request := &openapi.OpenApiRequest{Query: urlQuery, Headers: headers, Body: requestBody}
	return otsV4Response(client.commonV4(context.Background(), product, endpoint, params, request, false))
}

// isOtsCustomSiteEndpoint reports whether the endpoints.ots value names a
// custom site that can serve the OTS control-plane openapi as the legacy
// fallback host. The two data-plane-only forms identified by
// otsEndpointWithInstance — a template containing the {instance} placeholder
// and the official regional shared host "<region>.ots.aliyuncs.com" — are
// excluded: they only address the data plane, so the control plane keeps
// resolving its own endpoint instead of routing to a data-only host. Every
// other value — a private-site host, CNAME, reverse proxy, or per-instance
// public host — is a custom site; a value that carries a path is still a
// candidate here and is rejected by the host-only openapi validation that
// follows the fallback.
func isOtsCustomSiteEndpoint(endpoint string) bool {
	if endpoint == "" {
		return false
	}
	if strings.Contains(endpoint, otsInstancePlaceholder) {
		return false
	}
	_, host := splitEndpointScheme(strings.TrimSpace(endpoint))
	if i := strings.IndexByte(host, '/'); i >= 0 {
		host = host[:i]
	}
	if host != "" {
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
	}
	return !isOtsRegionalSharedHost(host)
}

// The legacy OTS client reports missing instances as ServerError. Preserve
// that lifecycle signal when the V4 gateway returns the same service error.
func otsV4Response(result map[string]interface{}, err error) (map[string]interface{}, error) {
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) {
		code := tea.StringValue(sdkErr.Code)
		switch code {
		case errs.InstanceNotFound, errs.RamInstanceNotFound, errs.NotFound:
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		status := tea.IntValue(sdkErr.StatusCode)
		if (status == http.StatusBadRequest || status == http.StatusOK) && strings.Contains(strings.ToLower(tea.StringValue(sdkErr.Message)), errs.MessageInstanceNotFound) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
	}
	return result, err
}

// applyTableStoreV4 injects the V4 credentials provider into a table client
// built with NewClientWithExternalHeader, preserving the external headers and
// the table store config the v1 constructor already applied. The credentials
// handed to the constructor only back the default provider that is replaced
// here, so the values themselves become unused.
func applyTableStoreV4(tableStoreClient *tablestore.TableStoreClient, provider otsCommon.CredentialsProvider) {
	tablestore.SetCredentialsProvider(provider)(tableStoreClient)
}
