package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	ossclient "github.com/alibabacloud-go/alibabacloud-gateway-oss/client"
	pop "github.com/alibabacloud-go/alibabacloud-gateway-pop/client"
	gatewayclient "github.com/alibabacloud-go/alibabacloud-gateway-sls/client"
	spi "github.com/alibabacloud-go/alibabacloud-gateway-spi/client"
	roaCS "github.com/alibabacloud-go/cs-20151215/v8/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	roautil "github.com/alibabacloud-go/tea-roa-utils/service"
	roa "github.com/alibabacloud-go/tea-roa/client"
	rpcutil "github.com/alibabacloud-go/tea-rpc-utils/service"
	rpc "github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	utilV2 "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/endpoints"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/adb"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/alidns"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/alikafka"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/bssopenapi"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/cassandra"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/cbn"
	cdn_new "github.com/aliyun/alibaba-cloud-sdk-go/services/cdn"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/cloudapi"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/cms"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/cr"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/cr_ee"
	officalCS "github.com/aliyun/alibaba-cloud-sdk-go/services/cs"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/dcdn"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ddosbgp"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ddoscoo"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/dds"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/drds"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/eci"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/edas"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/elasticsearch"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/emr"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ess"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/gpdb"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/hbase"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/market"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/maxcompute"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ots"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/polardb"
	r_kvstore "github.com/aliyun/alibaba-cloud-sdk-go/services/r-kvstore"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ram"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/slb"
	slsPop "github.com/aliyun/alibaba-cloud-sdk-go/services/sls"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/smartag"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/sts"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/yundun_dbaudit"
	ossv2 "github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	ossv2cred "github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
	"github.com/aliyun/aliyun-datahub-sdk-go/datahub"
	sls "github.com/aliyun/aliyun-log-go-sdk"
	slsutil "github.com/aliyun/aliyun-log-go-sdk/util"
	ali_mns "github.com/aliyun/aliyun-mns-go-sdk"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore"
	otsTunnel "github.com/aliyun/aliyun-tablestore-go-sdk/tunnel"
	"github.com/aliyun/fc-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/features"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aws/aws-sdk-go-v2/aws"
	awscredentials "github.com/aws/aws-sdk-go-v2/credentials"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/denverdino/aliyungo/cdn"
	"github.com/denverdino/aliyungo/cs"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"gopkg.in/resty.v1"
)

type AliyunClient struct {
	Region               config.Region
	RegionId             string
	SourceIp             string
	SecureTransport      string
	skipRegionValidation bool
	//In order to build ots table client, add accesskey and secretkey in aliyunclient temporarily.
	AccessKey                    string
	SecretKey                    string
	SecurityToken                string
	OtsInstanceName              string
	accountIdMutex               sync.RWMutex
	config                       *config.Config
	teaSdkConfig                 rpc.Config
	teaRoaSdkConfig              roa.Config
	teaRpcOpenapiConfig          openapi.Config
	teaRoaOpenapiConfig          openapi.Config
	accountId                    string
	ecsconn                      *ecs.Client
	essconn                      *ess.Client
	essconnNoRetry               *ess.Client
	vpcconn                      *vpc.Client
	slbconn                      *slb.Client
	alikafkaconn                 *alikafka.Client
	ossconn                      *oss.Client
	ossconnV2                    *ossv2.Client
	dnsconn                      *alidns.Client
	ramconn                      *ram.Client
	csconn                       *cs.Client
	officalCSConn                *officalCS.Client
	roaCSConn                    *roaCS.Client
	cdnconn_new                  *cdn_new.Client
	crconn                       *cr.Client
	creeconn                     *cr_ee.Client
	cdnconn                      *cdn.CdnClient
	otsconn                      *ots.Client
	cmsconn                      *cms.Client
	logconn                      *sls.Client
	logClientSemOnce             sync.Once
	logClientSem                 chan struct{}
	fcHTTP                       *resty.Client
	fcconn                       *fc.Client
	cenconn                      *cbn.Client
	logpopconn                   *slsPop.Client
	ddsconn                      *dds.Client
	gpdbconn                     *gpdb.Client
	stsconn                      *sts.Client
	rkvconn                      *r_kvstore.Client
	polarDBconn                  *polardb.Client
	dhconn                       datahub.DataHubApi
	mnsconn                      *ali_mns.MNSClient
	cloudapiconn                 *cloudapi.Client
	teaConn                      *rpc.Client
	tablestoreconnByInstanceName map[string]*tablestore.TableStoreClient
	otsTunnelConnByInstanceName  map[string]otsTunnel.TunnelClient
	csprojectconnByKey           map[string]*cs.ProjectClient
	drdsconn                     *drds.Client
	elasticsearchconn            *elasticsearch.Client
	ddoscooconn                  *ddoscoo.Client
	ddosbgpconn                  *ddosbgp.Client
	bssopenapiconn               *bssopenapi.Client
	emrconn                      *emr.Client
	sagconn                      *smartag.Client
	dbauditconn                  *yundun_dbaudit.Client
	marketconn                   *market.Client
	hbaseconn                    *hbase.Client
	adbconn                      *adb.Client
	cbnConn                      *cbn.Client
	maxcomputeconn               *maxcompute.Client
	dnsConn                      *alidns.Client
	edasconn                     *edas.Client
	bssopenapiConn               *bssopenapi.Client
	alidnsConn                   *alidns.Client
	ddoscooConn                  *ddoscoo.Client
	cassandraConn                *cassandra.Client
	eciConn                      *eci.Client
	ecsConn                      *ecs.Client
	dcdnConn                     *dcdn.Client
	cmsConn                      *cms.Client
	r_kvstoreConn                *r_kvstore.Client
	maxcomputeConn               *maxcompute.Client

	Features features.Features
}

func NewClient(c *config.Config) (*AliyunClient, error) {
	return NewClientWithValidRegions(c, config.ValidRegions)
}

// Client for AliyunClient
func NewClientWithValidRegions(c *config.Config, validRegions []config.Region) (*AliyunClient, error) {
	return NewClientWithValidRegionsContext(context.Background(), c, validRegions)
}

func NewClientWithValidRegionsContext(ctx context.Context, c *config.Config, validRegions []config.Region) (*AliyunClient, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ctx = ProviderContext(ctx, c.TerraformTraceId, c.RegionId)
	// Get the auth and region. This can fail if keys/regions were not
	// specified and we're attempting to use the environment.
	teaSdkConfig, teaRoaSdkConfig, teaRpcOpenapiConfig, teaRoaOpenapiConfig, err := c.Prepare(validRegions)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	c.SynchronizeCredential()
	client := &AliyunClient{
		config:                       c,
		teaSdkConfig:                 teaSdkConfig,
		teaRoaSdkConfig:              teaRoaSdkConfig,
		teaRpcOpenapiConfig:          teaRpcOpenapiConfig,
		teaRoaOpenapiConfig:          teaRoaOpenapiConfig,
		SourceIp:                     c.SourceIp,
		Region:                       c.Region,
		RegionId:                     c.RegionId,
		AccessKey:                    c.AccessKey,
		SecretKey:                    c.SecretKey,
		SecurityToken:                c.SecurityToken,
		OtsInstanceName:              c.OtsInstanceName,
		accountId:                    c.AccountId,
		tablestoreconnByInstanceName: make(map[string]*tablestore.TableStoreClient),
		otsTunnelConnByInstanceName:  make(map[string]otsTunnel.TunnelClient),
		csprojectconnByKey:           make(map[string]*cs.ProjectClient),
		skipRegionValidation:         c.SkipRegionValidation,
		Features:                     c.Features,
	}
	if c.AccountType == "" {
		accountType, err := client.getAccountType(ctx)
		if err != nil {
			return nil, err
		}
		c.AccountType = accountType
		client.config = c
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tflog.Info(ctx, "Provider client initialized", map[string]interface{}{"account_type": client.config.AccountType})
	return client, nil
}

const businessInfoKey = "Terraform"

type contextAwareMutex struct {
	token chan struct{}
}

func newContextAwareMutex() *contextAwareMutex {
	m := &contextAwareMutex{token: make(chan struct{}, 1)}
	m.token <- struct{}{}
	return m
}

func (m *contextAwareMutex) Lock() {
	<-m.token
}

func (m *contextAwareMutex) Unlock() {
	m.token <- struct{}{}
}

func (m *contextAwareMutex) LockContext(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-m.token:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

var goSdkMutex = newContextAwareMutex() // The Go SDK is not thread-safe
var loadSdkfromRemoteMutex = sync.Mutex{}
var loadSdkEndpointMutex = sync.Mutex{}

func (client *AliyunClient) WithEcsClient(do func(*ecs.Client) (interface{}, error)) (interface{}, error) {
	if client.ecsconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.ecsconn)
	}
	product := "ecs"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	ecsconn, err := ecs.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the ECS client: %#v", err)
	}
	ecs.SetClientProperty(ecsconn, "EndpointMap", map[string]string{
		client.RegionId: endpoint,
	})
	ecs.SetEndpointDataToClient(ecsconn)

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				ecsconn.SetHttpsProxy(proxy.String())
			} else {
				ecsconn.SetHttpProxy(proxy.String())
			}
		}
	}

	ecsconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	ecsconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	ecsconn.SourceIp = client.config.SourceIp
	ecsconn.SecureTransport = client.config.SecureTransport
	client.ecsconn = ecsconn
	return do(client.ecsconn)
}

func (client *AliyunClient) WithOfficalCSClient(do func(*officalCS.Client) (interface{}, error)) (interface{}, error) {
	if client.officalCSConn != nil && !client.config.NeedRefreshCredential() {
		return do(client.officalCSConn)
	}
	product := "cs"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	csconn, err := officalCS.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the CS client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				csconn.SetHttpsProxy(proxy.String())
			} else {
				csconn.SetHttpProxy(proxy.String())
			}
		}
	}

	csconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	csconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	csconn.SourceIp = client.config.SourceIp
	csconn.SecureTransport = client.config.SecureTransport
	client.officalCSConn = csconn
	return do(client.officalCSConn)
}

func (client *AliyunClient) WithPolarDBClient(do func(*polardb.Client) (interface{}, error)) (interface{}, error) {
	if client.polarDBconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.polarDBconn)
	}
	product := "polardb"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	polarDBconn, err := polardb.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the PolarDB client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				polarDBconn.SetHttpsProxy(proxy.String())
			} else {
				polarDBconn.SetHttpProxy(proxy.String())
			}
		}
	}

	polarDBconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	polarDBconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	polarDBconn.SourceIp = client.config.SourceIp
	polarDBconn.SecureTransport = client.config.SecureTransport
	client.polarDBconn = polarDBconn
	return do(client.polarDBconn)
}

// NewPolarDBDynamoClient creates an AWS DynamoDB client (aws-sdk-go-v2) configured
// for PolarDB's DynamoDB-compatible endpoint. The endpoint is derived from the PolarDB
// cluster's DynamoDB endpoint address. If accessKey/secretKey are empty, the provider's
// credentials are used instead.
func (client *AliyunClient) NewPolarDBDynamoClient(endpoint, accessKey, secretKey string) (*awsdynamodb.Client, error) {
	if endpoint == "" {
		return nil, fmt.Errorf("endpoint is required for PolarDB DynamoDB operations")
	}

	// Ensure endpoint uses HTTP protocol (PolarDB DynamoDB compatible endpoint does not support HTTPS)
	if strings.HasPrefix(endpoint, "https://") {
		log.Printf("[WARN] NewPolarDBDynamoClient: the PolarDB DynamoDB-compatible endpoint does not support HTTPS; downgrading %s to http://. Requests and payloads are sent in plaintext.", endpoint)
		endpoint = "http://" + strings.TrimPrefix(endpoint, "https://")
	} else if !strings.HasPrefix(endpoint, "http://") {
		endpoint = "http://" + endpoint
	}

	// Use resource-level AK/SK if provided, otherwise fall back to the provider
	// credentials, refreshed and including the STS security token when present.
	ak := accessKey
	sk := secretKey
	stsToken := ""
	if ak == "" || sk == "" {
		ak, sk, stsToken = client.config.AccessKey, client.config.SecretKey, client.config.SecurityToken
		credentialModel, err := client.config.CredentialWithFallback()
		if err != nil {
			return nil, err
		}
		if credentialModel != nil {
			ak, sk, stsToken = *credentialModel.AccessKeyId, *credentialModel.AccessKeySecret, *credentialModel.SecurityToken
		}
	}
	cfg := aws.Config{
		Region:      "public",
		Credentials: awscredentials.NewStaticCredentialsProvider(ak, sk, stsToken),
		// Keep SDK-level retries and per-request timeouts small so that a single API
		// call fails fast (e.g. when the public endpoint is unreachable), letting the
		// outer retry.Retry loop drive retries and surface the real error instead
		// of one call blocking for the whole retry window.
		RetryMaxAttempts: 3,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
			Transport: &http.Transport{
				DialContext: (&net.Dialer{
					Timeout: 10 * time.Second,
				}).DialContext,
			},
		},
	}

	return awsdynamodb.NewFromConfig(cfg, func(o *awsdynamodb.Options) {
		o.BaseEndpoint = aws.String(endpoint)
	}), nil
}

func (client *AliyunClient) WithSlbClient(do func(*slb.Client) (interface{}, error)) (interface{}, error) {
	if client.slbconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.slbconn)
	}
	product := "slb"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	slbconn, err := slb.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the SLB client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				slbconn.SetHttpsProxy(proxy.String())
			} else {
				slbconn.SetHttpProxy(proxy.String())
			}
		}
	}

	slbconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	slbconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	slbconn.SourceIp = client.config.SourceIp
	slbconn.SecureTransport = client.config.SecureTransport
	client.slbconn = slbconn
	return do(client.slbconn)
}

func (client *AliyunClient) WithVpcClient(do func(*vpc.Client) (interface{}, error)) (interface{}, error) {
	if client.vpcconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.vpcconn)
	}
	product := "vpc"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	vpcconn, err := vpc.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the VPC client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				vpcconn.SetHttpsProxy(proxy.String())
			} else {
				vpcconn.SetHttpProxy(proxy.String())
			}
		}
	}

	vpcconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	vpcconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	vpcconn.SourceIp = client.config.SourceIp
	vpcconn.SecureTransport = client.config.SecureTransport
	client.vpcconn = vpcconn
	return do(client.vpcconn)
}

func (client *AliyunClient) WithEssClient(do func(*ess.Client) (interface{}, error)) (interface{}, error) {
	return client.withEssClient(true, do)
}

// WithEssClientNoRetry is WithEssClient with SDK-level auto retry disabled, so
// callers that own retries through helper.Retry/RetryWithPolicy keep a single
// retry layer. Other ESS callers keep the provider SDK auto retry behavior.
func (client *AliyunClient) WithEssClientNoRetry(do func(*ess.Client) (interface{}, error)) (interface{}, error) {
	return client.withEssClient(false, do)
}

func (client *AliyunClient) withEssClient(autoRetry bool, do func(*ess.Client) (interface{}, error)) (interface{}, error) {
	if autoRetry {
		if client.essconn != nil && !client.config.NeedRefreshCredential() {
			return do(client.essconn)
		}
	} else if client.essconnNoRetry != nil && !client.config.NeedRefreshCredential() {
		return do(client.essconnNoRetry)
	}
	product := "ess"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	sdkConfig := client.getSdkConfig()
	if !autoRetry {
		sdkConfig = sdkConfig.WithAutoRetry(false)
	}
	essconn, err := ess.NewClientWithOptions(client.config.RegionId, sdkConfig, client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the ESS client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				essconn.SetHttpsProxy(proxy.String())
			} else {
				essconn.SetHttpProxy(proxy.String())
			}
		}
	}

	essconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	essconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	essconn.SourceIp = client.config.SourceIp
	essconn.SecureTransport = client.config.SecureTransport
	if autoRetry {
		client.essconn = essconn
	} else {
		client.essconnNoRetry = essconn
	}
	return do(essconn)
}

func (client *AliyunClient) WithOssClient(do func(*oss.Client) (interface{}, error)) (interface{}, error) {
	goSdkMutex.Lock()
	defer goSdkMutex.Unlock()

	// The v1 credentials accessors cannot return an error, so surface a chain
	// refresh failure here, where the caller can still receive it, instead of
	// letting the request fail later with an empty-credential auth error.
	if len(client.config.AssumeRoleChain) > 0 {
		if _, _, _, err := client.config.GetRefreshCredentialWithError(); err != nil {
			return nil, err
		}
	}

	if client.ossconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.ossconn)
	}
	product := "oss"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	schma := strings.ToLower(client.config.Protocol)
	if !strings.HasPrefix(endpoint, "http") {
		endpoint = fmt.Sprintf("%s://%s", schma, endpoint)
	}

	clientOptions := []oss.ClientOption{oss.UserAgent(client.config.UserAgent())}
	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}
		if !skip {
			clientOptions = append(clientOptions, oss.Proxy(proxy.String()))
		}
	}

	clientOptions = append(clientOptions, oss.SetCredentialsProvider(&ossCredentialsProvider{client: client}))

	// region
	clientOptions = append(clientOptions, oss.Region(client.config.RegionId))

	// SignVersion
	authVersion := oss.AuthV4
	switch effectiveSignVersion(client.config.SignVersion, "oss") {
	case "v1":
		authVersion = oss.AuthV1
	case "v4":
		authVersion = oss.AuthV4
	}
	clientOptions = append(clientOptions, oss.AuthVersion(authVersion))

	ossconn, err := oss.New(endpoint, "", "", clientOptions...)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the OSS client: %#v", err)
	}

	client.ossconn = ossconn
	return do(client.ossconn)
}

func (client *AliyunClient) WithOssBucketByName(bucketName string, do func(*oss.Bucket) (interface{}, error)) (interface{}, error) {
	return client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
		bucket, err := client.ossconn.Bucket(bucketName)
		if err != nil {
			return nil, fmt.Errorf("unable to get the bucket %s: %#v", bucketName, err)
		}
		return do(bucket)
	})
}

func (client *AliyunClient) WithOssClientV2(do func(*ossv2.Client) (interface{}, error)) (interface{}, error) {
	goSdkMutex.Lock()
	defer goSdkMutex.Unlock()

	if client.ossconnV2 != nil && !client.config.NeedRefreshCredential() {
		return do(client.ossconnV2)
	}
	product := "oss"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	schma := strings.ToLower(client.config.Protocol)
	if !strings.HasPrefix(endpoint, "http") {
		endpoint = fmt.Sprintf("%s://%s", schma, endpoint)
	}

	cfg := ossv2.LoadDefaultConfig().
		WithRegion(client.config.RegionId).
		WithEndpoint(endpoint).
		WithCredentialsProvider(&ossV2CredentialsProvider{client: client}).
		WithUserAgent(client.config.UserAgent())
	cfg = withOssV2ClientTimeouts(cfg, client.config.ClientConnectTimeout, client.config.ClientReadTimeout)

	if proxy, perr := client.getHttpProxy(); perr == nil && proxy != nil {
		if skip, _ := client.skipProxy(endpoint); !skip {
			cfg = cfg.WithProxyHost(proxy.String())
		}
	}

	switch effectiveSignVersion(client.config.SignVersion, "oss") {
	case "v4":
		cfg = cfg.WithSignatureVersion(ossv2.SignatureVersionV4)
	case "v1":
		cfg = cfg.WithSignatureVersion(ossv2.SignatureVersionV1)
	}

	client.ossconnV2 = ossv2.NewClient(cfg)
	return do(client.ossconnV2)
}

// withOssV2ClientTimeouts leaves the SDK defaults (5s connect / 10s
// read-write) in place for zero values, matching how the other clients treat
// an unset provider timeout.
func withOssV2ClientTimeouts(cfg *ossv2.Config, connectTimeout, readTimeout int) *ossv2.Config {
	if connectTimeout > 0 {
		cfg = cfg.WithConnectTimeout(time.Duration(connectTimeout) * time.Millisecond)
	}
	if readTimeout > 0 {
		cfg = cfg.WithReadWriteTimeout(time.Duration(readTimeout) * time.Millisecond)
	}
	return cfg
}

func (client *AliyunClient) WithDnsClient(do func(*alidns.Client) (interface{}, error)) (interface{}, error) {
	if client.dnsconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.dnsconn)
	}
	product := "alidns"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, string(config.DNSCode), endpoint)
	}

	dnsconn, err := alidns.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the DNS client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				dnsconn.SetHttpsProxy(proxy.String())
			} else {
				dnsconn.SetHttpProxy(proxy.String())
			}
		}
	}

	dnsconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	dnsconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	dnsconn.SourceIp = client.config.SourceIp
	dnsconn.SecureTransport = client.config.SecureTransport
	client.dnsconn = dnsconn
	return do(client.dnsconn)
}

func (client *AliyunClient) WithRamClient(do func(*ram.Client) (interface{}, error)) (interface{}, error) {
	if client.ramconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.ramconn)
	}
	product := "ram"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	ramconn, err := ram.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the RAM client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				ramconn.SetHttpsProxy(proxy.String())
			} else {
				ramconn.SetHttpProxy(proxy.String())
			}
		}
	}

	ramconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	ramconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	ramconn.SourceIp = client.config.SourceIp
	ramconn.SecureTransport = client.config.SecureTransport
	client.ramconn = ramconn

	return do(client.ramconn)
}

func (client *AliyunClient) WithCsClient(do func(*cs.Client) (interface{}, error)) (interface{}, error) {
	if client.csconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.csconn)
	}
	product := "cs"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	endpoint = fmt.Sprintf("https://%s", endpoint)
	accessKey, secretKey, stsToken := client.config.AccessKey, client.config.SecretKey, client.config.SecurityToken
	credentialModel, err := client.config.CredentialWithFallback()
	if err != nil {
		return nil, err
	}
	if credentialModel != nil {
		accessKey, secretKey, stsToken = *credentialModel.AccessKeyId, *credentialModel.AccessKeySecret, *credentialModel.SecurityToken
	}

	csconn := cs.NewClientForAussumeRole(accessKey, secretKey, stsToken)
	csconn.SetUserAgent(client.config.UserAgent())
	csconn.SetEndpoint(endpoint)
	csconn.SetSourceIp(client.config.SourceIp)
	csconn.SetSecureTransport(client.config.SecureTransport)
	client.csconn = csconn
	return do(client.csconn)
}

func (client *AliyunClient) NewRoaCsClient() (*roaCS.Client, error) {
	product := "cs"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	accessKey, secretKey, stsToken := client.config.AccessKey, client.config.SecretKey, client.config.SecurityToken
	credentialModel, err := client.config.CredentialWithFallback()
	if err != nil {
		return nil, err
	}
	if credentialModel != nil {
		accessKey, secretKey, stsToken = *credentialModel.AccessKeyId, *credentialModel.AccessKeySecret, *credentialModel.SecurityToken
	}
	header := map[string]*string{
		"x-acs-source-ip":        tea.String(client.config.SourceIp),
		"x-acs-secure-transport": tea.String(client.config.SecureTransport),
	}
	param := &openapi.GlobalParameters{Headers: header}
	// Initialize the CS client if necessary
	roaCSConn, err := roaCS.NewClient(&openapi.Config{
		AccessKeyId:      tea.String(accessKey),
		AccessKeySecret:  tea.String(secretKey),
		SecurityToken:    tea.String(stsToken),
		RegionId:         tea.String(client.config.RegionId),
		UserAgent:        tea.String(client.config.UserAgent()),
		Endpoint:         tea.String(endpoint),
		ReadTimeout:      tea.Int(client.config.ClientReadTimeout),
		ConnectTimeout:   tea.Int(client.config.ClientConnectTimeout),
		GlobalParameters: param,
	})
	if err != nil {
		return nil, err
	}

	return roaCSConn, nil
}

func (client *AliyunClient) WithCrClient(do func(*cr.Client) (interface{}, error)) (interface{}, error) {
	if client.crconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.crconn)
	}
	product := "cr"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, string(config.CRCode), endpoint)
	}
	crconn, err := cr.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the CR client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				crconn.SetHttpsProxy(proxy.String())
			} else {
				crconn.SetHttpProxy(proxy.String())
			}
		}
	}

	crconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	crconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	crconn.SourceIp = client.config.SourceIp
	crconn.SecureTransport = client.config.SecureTransport
	client.crconn = crconn

	return do(client.crconn)
}

func (client *AliyunClient) WithCrEEClient(do func(*cr_ee.Client) (interface{}, error)) (interface{}, error) {
	if client.creeconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.creeconn)
	}
	product := "cr"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, string(config.CRCode), endpoint)
	}
	creeconn, err := cr_ee.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the CR EE client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				creeconn.SetHttpsProxy(proxy.String())
			} else {
				creeconn.SetHttpProxy(proxy.String())
			}
		}
	}

	creeconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	creeconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	creeconn.SourceIp = client.config.SourceIp
	creeconn.SecureTransport = client.config.SecureTransport
	client.creeconn = creeconn

	return do(client.creeconn)
}

func (client *AliyunClient) WithCdnClient(do func(*cdn.CdnClient) (interface{}, error)) (interface{}, error) {
	goSdkMutex.Lock()
	defer goSdkMutex.Unlock()

	if client.cdnconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.cdnconn)
	}
	// Refresh before rebuilding so a chain failure returns the error (with the
	// failing hop's role_arn) instead of serving the cached stale session.
	accessKey, secretKey, securityToken, err := client.config.GetRefreshCredentialWithError()
	if err != nil {
		return nil, err
	}
	cdnconn := cdn.NewClient(accessKey, secretKey)
	cdnconn.SetBusinessInfo(businessInfoKey)
	cdnconn.SetUserAgent(client.getUserAgent())
	cdnconn.SetSecurityToken(securityToken)
	endpoint := client.config.CdnEndpoint
	if endpoint == "" {
		endpoint = config.LoadEndpoint(client.config.RegionId, config.CDNCode)
	}
	if endpoint != "" && !strings.HasPrefix(endpoint, "http") {
		cdnconn.SetEndpoint(fmt.Sprintf("https://%s", strings.TrimPrefix(endpoint, "://")))
	}
	client.cdnconn = cdnconn
	return do(client.cdnconn)
}

func (client *AliyunClient) WithCdnClient_new(do func(*cdn_new.Client) (interface{}, error)) (interface{}, error) {
	if client.cdnconn_new != nil && !client.config.NeedRefreshCredential() {
		return do(client.cdnconn_new)
	}
	product := "cdn"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, string(config.CDNCode), endpoint)
	}
	cdnconn, err := cdn_new.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the CDN client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				cdnconn.SetHttpsProxy(proxy.String())
			} else {
				cdnconn.SetHttpProxy(proxy.String())
			}
		}
	}

	cdnconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	cdnconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	cdnconn.SourceIp = client.config.SourceIp
	cdnconn.SecureTransport = client.config.SecureTransport
	client.cdnconn_new = cdnconn

	return do(client.cdnconn_new)
}

// WithOtsClient init ots openapi publish sdk client(if necessary), and exec do func by client
func (client *AliyunClient) WithOtsClient(do func(*ots.Client) (interface{}, error)) (interface{}, error) {
	// The legacy POP SDK client signs HMAC-SHA1 only; the V4 control-plane
	// path goes through OtsPopV4 instead of this constructor.
	if client.otsconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.otsconn)
	}
	product := "ots"
	endpoint := client.config.OtsOpenapiEndpoint
	if endpoint == "" {
		var err error
		endpoint, err = client.loadApiEndpoint(product)
		if err != nil {
			return nil, err
		}
	}
	// The resolved endpoint may come from the env/local endpoint file fallback
	// and becomes the request host below, so it still has to pass the
	// ots_openapi host-only validation before it is trimmed.
	if err := ValidateOtsOpenapiEndpoint(endpoint); err != nil {
		return nil, err
	}
	otsEndpoint := trimEndpointScheme(endpoint)
	otsconn, err := ots.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the OTS client: %#v", err)
	}
	// Keep the openapi endpoint on this client. The sdk endpoint mapping is
	// process wide and keyed by region and product, so two provider
	// configurations in the same region would overwrite each other and send
	// every OTS openapi request to the host registered last.
	if otsEndpoint != "" {
		otsconn.Domain = otsEndpoint
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				otsconn.SetHttpsProxy(proxy.String())
			} else {
				otsconn.SetHttpProxy(proxy.String())
			}
		}
	}

	otsconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	otsconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	otsconn.SourceIp = client.config.SourceIp
	otsconn.SecureTransport = client.config.SecureTransport
	client.otsconn = otsconn

	return do(client.otsconn)
}

// NewOtsRoaClient rpc client for common sdk
func (client *AliyunClient) NewOtsRoaClient(productCode string) (*roa.Client, error) {
	// The legacy ROA client signs HMAC-SHA1 only; the V4 REST data-plane
	// path goes through OtsRestV4 instead of this constructor.
	// The OTS openapi is published under the "tablestore" product code while the
	// provider exposes the openapi endpoint override as "ots_openapi".
	otsOpenapi := productCode == "tablestore" || productCode == "ots"
	endpoint := ""
	if otsOpenapi {
		endpoint = client.config.OtsOpenapiEndpoint
	}
	if endpoint == "" {
		// first, load endpoint by user setting
		if v, ok := client.config.Endpoints.Load(productCode); !ok || v.(string) == "" {
			// second,  load endpoint by serverside rule
			if err := client.loadEndpoint(context.Background(), productCode); err != nil {
				return nil, err
			}
		}
		if v, ok := client.config.Endpoints.Load(productCode); ok && v.(string) != "" {
			endpoint = v.(string)
		}
	}
	// The OTS openapi endpoint is written verbatim into the request host header
	// (see trimEndpointScheme below), so a resolved value that still carries a
	// path — including one coming from the env/local endpoint file fallback —
	// must be rejected instead of silently producing a malformed host.
	if otsOpenapi {
		if err := ValidateOtsOpenapiEndpoint(endpoint); err != nil {
			return nil, err
		}
	}
	// tea-roa writes the endpoint into the request host header, so a URL scheme
	// must be stripped before it is used as the host.
	endpoint = trimEndpointScheme(endpoint)
	if endpoint == "" {
		return nil, fmt.Errorf("[ERROR] missing the product %s endpoint", productCode)
	}
	sdkConfig := client.teaRoaSdkConfig
	sdkConfig.SetEndpoint(endpoint)
	accessKey, secretKey, securityToken, err := client.config.GetRefreshCredentialWithError()
	if err != nil {
		return nil, err
	}
	sdkConfig.SetAccessKeyId(accessKey)
	sdkConfig.SetAccessKeySecret(secretKey)
	sdkConfig.SetSecurityToken(securityToken)

	conn, err := roa.NewClient(&sdkConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the %s client: %#v", productCode, err)
	}
	if err := client.applyTeaProxyConfig(conn, endpoint); err != nil {
		return nil, err
	}

	return conn, nil
}

func (client *AliyunClient) WithCmsClient(do func(*cms.Client) (interface{}, error)) (interface{}, error) {
	if client.cmsconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.cmsconn)
	}
	product := "cms"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	cmsconn, err := cms.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the CMS client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				cmsconn.SetHttpsProxy(proxy.String())
			} else {
				cmsconn.SetHttpProxy(proxy.String())
			}
		}
	}

	cmsconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	cmsconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	cmsconn.SourceIp = client.config.SourceIp
	cmsconn.SecureTransport = client.config.SecureTransport
	client.cmsconn = cmsconn

	return do(client.cmsconn)
}

func (client *AliyunClient) WithLogPopClient(do func(*slsPop.Client) (interface{}, error)) (interface{}, error) {
	if client.logpopconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.logpopconn)
	}
	product := "sls"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}

	logpopconn, err := slsPop.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the sls client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				logpopconn.SetHttpsProxy(proxy.String())
			} else {
				logpopconn.SetHttpProxy(proxy.String())
			}
		}
	}

	logpopconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	logpopconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	logpopconn.SourceIp = client.config.SourceIp
	logpopconn.SecureTransport = client.config.SecureTransport
	endpoint = strings.TrimPrefix(strings.TrimPrefix(endpoint, "https://"), "http://")
	logpopconn.Domain = endpoint + "/open-api"
	client.logpopconn = logpopconn

	return do(client.logpopconn)
}

func (client *AliyunClient) WithLogClient(do func(*sls.Client) (interface{}, error)) (interface{}, error) {
	return client.WithLogClientContext(context.Background(), do)
}

type logClientCredentialResult struct {
	needRefresh   bool
	accessKey     string
	secretKey     string
	securityToken string
	err           error
}

func (client *AliyunClient) acquireLogClient(ctx context.Context) error {
	client.logClientSemOnce.Do(func() { client.logClientSem = make(chan struct{}, 1) })
	select {
	case client.logClientSem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (client *AliyunClient) releaseLogClient() {
	<-client.logClientSem
}

func (client *AliyunClient) logClientCredentialAsync(current *sls.Client) (<-chan logClientCredentialResult, <-chan struct{}) {
	results := make(chan logClientCredentialResult, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		result := logClientCredentialResult{needRefresh: current == nil}
		if current != nil {
			result.needRefresh = client.config.NeedRefreshCredential()
		}
		if result.needRefresh {
			result.accessKey, result.secretKey, result.securityToken, result.err = client.config.GetRefreshCredentialWithError()
		}
		results <- result
	}()
	return results, done
}

func (client *AliyunClient) WithLogClientContext(ctx context.Context, do func(*sls.Client) (interface{}, error)) (interface{}, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := client.acquireLogClient(ctx); err != nil {
		return nil, err
	}
	releaseOnReturn := true
	defer func() {
		if releaseOnReturn {
			client.releaseLogClient()
		}
	}()

	if err := goSdkMutex.LockContext(ctx); err != nil {
		return nil, err
	}
	current := client.logconn
	goSdkMutex.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	credentialResults, credentialDone := client.logClientCredentialAsync(current)
	var credentialResult logClientCredentialResult
	select {
	case credentialResult = <-credentialResults:
	case <-ctx.Done():
		releaseOnReturn = false
		go func() {
			<-credentialDone
			client.releaseLogClient()
		}()
		return nil, ctx.Err()
	}
	if credentialResult.err != nil {
		return nil, credentialResult.err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !credentialResult.needRefresh {
		if err := goSdkMutex.LockContext(ctx); err != nil {
			return nil, err
		}
		defer goSdkMutex.Unlock()
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return do(current)
	}

	endpoint, err := client.loadApiEndpointWithContext(ctx, "sls")
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(endpoint, "http") {
		endpoint = fmt.Sprintf("https://%s", strings.TrimPrefix(endpoint, "://"))
	}
	log.Printf("[DEBUG] SLS client endpoint: %s, provider region: %s", endpoint, client.config.RegionId)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	newLogClient := &sls.Client{
		AccessKeyID:     credentialResult.accessKey,
		AccessKeySecret: credentialResult.secretKey,
		Endpoint:        endpoint,
		SecurityToken:   credentialResult.securityToken,
		UserAgent:       client.getUserAgent(),
	}
	// The v4 credential scope follows the service endpoint, which can differ
	// from the account-level provider region on non-standard SLS endpoints.
	if client.useV4ForProduct("sls") {
		newLogClient.Region = client.config.RegionId
	} else if region, err := slsutil.ParseRegion(endpoint); err == nil {
		newLogClient.Region = region
	}
	applyLogClientSignVersion(newLogClient, client.config.SignVersion, "sls")

	if err := goSdkMutex.LockContext(ctx); err != nil {
		return nil, err
	}
	defer goSdkMutex.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	client.logconn = newLogClient
	return do(newLogClient)
}

func (client *AliyunClient) WithDrdsClient(do func(*drds.Client) (interface{}, error)) (interface{}, error) {
	if client.drdsconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.drdsconn)
	}
	product := "drds"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	drdsconn, err := drds.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the DRDS client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				drdsconn.SetHttpsProxy(proxy.String())
			} else {
				drdsconn.SetHttpProxy(proxy.String())
			}
		}
	}

	drdsconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	drdsconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	drdsconn.SourceIp = client.config.SourceIp
	drdsconn.SecureTransport = client.config.SecureTransport
	client.drdsconn = drdsconn
	return do(client.drdsconn)
}

func (client *AliyunClient) WithDdsClient(do func(*dds.Client) (interface{}, error)) (interface{}, error) {
	if client.ddsconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.ddsconn)
	}
	product := "dds"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}

	ddsconn, err := dds.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the mongoDB client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				ddsconn.SetHttpsProxy(proxy.String())
			} else {
				ddsconn.SetHttpProxy(proxy.String())
			}
		}
	}

	ddsconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	ddsconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	ddsconn.SourceIp = client.config.SourceIp
	ddsconn.SecureTransport = client.config.SecureTransport
	client.ddsconn = ddsconn

	return do(client.ddsconn)
}

func (client *AliyunClient) WithGpdbClient(do func(*gpdb.Client) (interface{}, error)) (interface{}, error) {
	if client.gpdbconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.gpdbconn)
	}
	product := "gpdb"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}

	gpdbconn, err := gpdb.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the GPDB client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				gpdbconn.SetHttpsProxy(proxy.String())
			} else {
				gpdbconn.SetHttpProxy(proxy.String())
			}
		}
	}

	gpdbconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	gpdbconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	gpdbconn.SourceIp = client.config.SourceIp
	gpdbconn.SecureTransport = client.config.SecureTransport
	client.gpdbconn = gpdbconn
	return do(client.gpdbconn)
}

func (client *AliyunClient) WithFcClient(do func(*fc.Client) (interface{}, error)) (interface{}, error) {
	goSdkMutex.Lock()
	defer goSdkMutex.Unlock()
	// fc-go-sdk calls resty.R() and configures resty.DefaultClient even during
	// construction. Bind this alias's HTTP client for the entire locked SDK
	// callback, including cache hits, and restore the previous binding on exit.
	if client.fcHTTP == nil {
		client.fcHTTP = resty.New()
	}
	previous := resty.DefaultClient
	resty.DefaultClient = client.fcHTTP
	defer func() { resty.DefaultClient = previous }()
	if client.fcconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.fcconn)
	}
	product := "fc"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(endpoint, "http") {
		endpoint = strings.TrimPrefix(strings.TrimPrefix(endpoint, "http://"), "https://")
	}

	cfg := client.getSdkConfig()
	transport := cfg.HttpTransport
	// Receiving proxy config from environment
	transport.Proxy = http.ProxyFromEnvironment
	// V4 requests are signed on the wire by the fc transport wrapper, so the
	// legacy SDK client itself keeps no credentials: its HMAC output is
	// discarded and the credential comes from the shared provider signer.
	v4 := client.useV4ForProduct(product)
	scheme := "https"
	if v4 && strings.EqualFold(client.config.Protocol, "HTTP") {
		scheme = "http"
	}
	var accessKey, secretKey, secretToken string
	var credentialErr error
	clientOptions := []fc.ClientOption{fc.WithRetryCount(config.DefaultClientRetryCountSmall)}
	if v4 {
		if client.config.RegionId == "" {
			return nil, fmt.Errorf("sign_version.default = v4 requires a signing region")
		}
		clientOptions = append(clientOptions, fcV4ClientOption(client, string(config.ApiVersion20160815), endpoint, transport))
	} else {
		clientOptions = append(clientOptions, fc.WithSecurityToken(client.config.SecurityToken), fc.WithTransport(transport))
		accessKey, secretKey, secretToken, credentialErr = client.config.GetRefreshCredentialWithError()
		if credentialErr != nil {
			return nil, credentialErr
		}
	}
	// The FC SDK takes the whole-request timeout in seconds and treats 0 as
	// "no timeout": keep its default when the provider value is unset, and
	// round a positive sub-second value up instead of dropping it to 0.
	if client.config.ClientReadTimeout > 0 {
		clientOptions = append(clientOptions, fc.WithTimeout(uint((client.config.ClientReadTimeout+999)/1000)))
	}

	fcconn, err := fc.NewClient(fmt.Sprintf("%s://%s", scheme, endpoint), string(config.ApiVersion20160815), accessKey, secretKey, clientOptions...)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the FC client: %#v", err)
	}

	fcconn.Config.UserAgent = client.config.UserAgent()
	fcconn.Config.SecurityToken = secretToken
	client.fcconn = fcconn

	return do(client.fcconn)
}

func (client *AliyunClient) WithCloudApiClient(do func(*cloudapi.Client) (interface{}, error)) (interface{}, error) {
	if client.cloudapiconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.cloudapiconn)
	}
	product := "cloudapi"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.RegionId, product, endpoint)
	}
	cloudapiconn, err := cloudapi.NewClientWithOptions(client.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the CloudAPI client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				cloudapiconn.SetHttpsProxy(proxy.String())
			} else {
				cloudapiconn.SetHttpProxy(proxy.String())
			}
		}
	}

	cloudapiconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	cloudapiconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	cloudapiconn.SourceIp = client.config.SourceIp
	cloudapiconn.SecureTransport = client.config.SecureTransport
	client.cloudapiconn = cloudapiconn

	return do(client.cloudapiconn)
}

func (client *AliyunClient) NewTeaCommonClient(endpoint string) (*rpc.Client, error) {
	sdkConfig := client.teaSdkConfig
	sdkConfig.SetEndpoint(endpoint)
	credentialModel, err := client.config.CredentialWithFallback()
	if err != nil {
		return nil, err
	}
	if credentialModel != nil {
		sdkConfig.SetAccessKeyId(*credentialModel.AccessKeyId)
		sdkConfig.SetAccessKeySecret(*credentialModel.AccessKeySecret)
		// The token must come from the same model as AK/SK: after a refresh the
		// static config field still holds the previous session's token.
		if credentialModel.SecurityToken != nil {
			sdkConfig.SetSecurityToken(*credentialModel.SecurityToken)
		} else {
			sdkConfig.SetSecurityToken("")
		}
	}

	conn, err := rpc.NewClient(&sdkConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the tea client: %#v", err)
	}

	return conn, nil
}
func (client *AliyunClient) NewTeaRoaCommonClient(endpoint string) (*roa.Client, error) {
	sdkConfig := client.teaRoaSdkConfig
	sdkConfig.SetEndpoint(endpoint)
	credentialModel, err := client.config.CredentialWithFallback()
	if err != nil {
		return nil, err
	}
	if credentialModel != nil {
		sdkConfig.SetAccessKeyId(*credentialModel.AccessKeyId)
		sdkConfig.SetAccessKeySecret(*credentialModel.AccessKeySecret)
		// Same-model token, see NewTeaCommonClient.
		if credentialModel.SecurityToken != nil {
			sdkConfig.SetSecurityToken(*credentialModel.SecurityToken)
		} else {
			sdkConfig.SetSecurityToken("")
		}
	}

	conn, err := roa.NewClient(&sdkConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the tea roa client: %#v", err)
	}
	if err := client.applyTeaProxyConfig(conn, endpoint); err != nil {
		return nil, err
	}

	return conn, nil
}

func (client *AliyunClient) WithDataHubClient(do func(api datahub.DataHubApi) (interface{}, error)) (interface{}, error) {
	goSdkMutex.Lock()
	defer goSdkMutex.Unlock()

	// Initialize the DataHub client if necessary, rebuilding with the freshly
	// refreshed session instead of serving the cached client when credentials
	// need a refresh; a chain failure surfaces its error before do.
	if client.dhconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.dhconn)
	}
	accessKey, secretKey, securityToken, err := client.config.GetRefreshCredentialWithError()
	if err != nil {
		return nil, err
	}
	{
		endpoint := client.config.DatahubEndpoint
		if endpoint == "" {
			endpoint = config.LoadEndpoint(client.RegionId, config.DATAHUBCode)
		}
		if endpoint == "" {
			if client.RegionId == string(config.APSouthEast1) {
				endpoint = "dh-singapore.aliyuncs.com"
			} else {
				endpoint = fmt.Sprintf("dh-%s.aliyuncs.com", client.RegionId)
			}
		}
		if !strings.HasPrefix(endpoint, "http") {
			endpoint = fmt.Sprintf("https://%s", endpoint)
		}

		account := datahub.NewStsCredential(accessKey, secretKey, securityToken)
		cfg := &datahub.Config{
			UserAgent: client.getUserAgent(),
		}

		client.dhconn = datahub.NewClientWithConfig(endpoint, cfg, account)
	}

	return do(client.dhconn)
}

func (client *AliyunClient) WithElasticsearchClient(do func(*elasticsearch.Client) (interface{}, error)) (interface{}, error) {
	if client.elasticsearchconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.elasticsearchconn)
	}
	product := "elasticsearch"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	elasticsearchconn, err := elasticsearch.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the Elasticsearch client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				elasticsearchconn.SetHttpsProxy(proxy.String())
			} else {
				elasticsearchconn.SetHttpProxy(proxy.String())
			}
		}
	}

	elasticsearchconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	elasticsearchconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	elasticsearchconn.SourceIp = client.config.SourceIp
	elasticsearchconn.SecureTransport = client.config.SecureTransport
	client.elasticsearchconn = elasticsearchconn

	return do(client.elasticsearchconn)
}

func (client *AliyunClient) WithMnsClient(do func(*ali_mns.MNSClient) (interface{}, error)) (interface{}, error) {
	goSdkMutex.Lock()
	defer goSdkMutex.Unlock()

	// A cached client may only serve while the credential is still valid; the
	// rebuild path below refreshes first and returns a chain error instead of
	// reusing the stale session.
	if client.mnsconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.mnsconn)
	}

	// (Re)build the MNS client with the current session credentials.
	{
		endpoint := client.config.MnsEndpoint
		if endpoint == "" {
			endpoint = config.LoadEndpoint(client.config.RegionId, config.MNSCode)
			if endpoint == "" {
				endpoint = fmt.Sprintf("%s.aliyuncs.com", client.config.RegionId)
			}
		}

		accountId, err := client.AccountId()
		if err != nil {
			return nil, err
		}
		if strings.HasPrefix(endpoint, "http") {
			endpoint = strings.TrimPrefix(strings.TrimPrefix(endpoint, "http://"), "https://")
		}
		mnsUrl := fmt.Sprintf("https://%s.mns.%s", accountId, endpoint)
		accessKey, secretKey, token, credentialErr := client.config.GetRefreshCredentialWithError()
		if credentialErr != nil {
			return nil, credentialErr
		}
		// An explicit v4 selection (default = v4 without an mns = v1 override)
		// signs the REST data plane with ACS4. The legacy SDK client stays
		// embedded for its account/region parsing, but its 5-segment URL parser
		// rejects station endpoints, so in v4 mode it is built from the
		// synthetic public cloud shape while the wrapper sends to the resolved
		// endpoint and reads credentials per request.
		clientURL := mnsUrl
		v4DataPlane := effectiveSignVersion(client.config.SignVersion, "mns") == "v4"
		if v4DataPlane {
			if client.config.RegionId == "" {
				return nil, fmt.Errorf("sign_version.default = v4 requires a signing region")
			}
			clientURL = fmt.Sprintf("https://%s.mns.%s.aliyuncs.com", accountId, client.config.RegionId)
		}
		mnsClient := ali_mns.NewAliMNSClientWithToken(clientURL, accessKey, secretKey, token)
		proxy, err := client.getHttpProxy()
		if proxy != nil {
			skip, err := client.skipProxy(endpoint)
			if err != nil {
				return nil, err
			}
			if !skip {
				mnsClient.SetProxy(proxy.String())
			}
		}
		if !v4DataPlane {
			client.mnsconn = &mnsClient
		} else {
			v4conn, err := newMnsV4Client(mnsClient, mnsUrl, client)
			if err != nil {
				return nil, err
			}
			var conn ali_mns.MNSClient = v4conn
			client.mnsconn = &conn
		}
	}

	return do(client.mnsconn)
}
func (client *AliyunClient) WithMnsQueueManager(do func(ali_mns.AliQueueManager) (interface{}, error)) (interface{}, error) {
	return client.WithMnsClient(func(mnsClient *ali_mns.MNSClient) (interface{}, error) {
		queueManager := ali_mns.NewMNSQueueManager(*mnsClient)
		return do(queueManager)
	})
}

func (client *AliyunClient) WithMnsTopicManager(do func(ali_mns.AliTopicManager) (interface{}, error)) (interface{}, error) {
	return client.WithMnsClient(func(mnsClient *ali_mns.MNSClient) (interface{}, error) {
		topicManager := ali_mns.NewMNSTopicManager(*mnsClient)
		return do(topicManager)
	})
}

func (client *AliyunClient) WithMnsSubscriptionManagerByTopicName(topicName string, do func(ali_mns.AliMNSTopic) (interface{}, error)) (interface{}, error) {
	return client.WithMnsClient(func(mnsClient *ali_mns.MNSClient) (interface{}, error) {
		subscriptionManager := ali_mns.NewMNSTopic(topicName, *mnsClient)
		return do(subscriptionManager)
	})
}

func (client *AliyunClient) WithTableStoreClient(instanceName string, do func(*tablestore.TableStoreClient) (interface{}, error)) (interface{}, error) {
	goSdkMutex.Lock()
	defer goSdkMutex.Unlock()

	// Initialize the TABLESTORE client if necessary
	tableStoreClient, ok := client.tablestoreconnByInstanceName[instanceName]
	if ok && !client.config.NeedRefreshCredential() {
		return do(tableStoreClient)
	}
	tableStoreClient, err := client.newTableStoreClient(instanceName, getTableStoreConfig())
	if err != nil {
		return nil, err
	}
	client.tablestoreconnByInstanceName[instanceName] = tableStoreClient

	return do(tableStoreClient)
}

type tableStoreContextTransport struct {
	ctx  context.Context
	base http.RoundTripper
}

func (t tableStoreContextTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return t.base.RoundTrip(request.Clone(t.ctx))
}

func (client *AliyunClient) WithTableStoreClientContext(ctx context.Context, instanceName string, do func(*tablestore.TableStoreClient) (interface{}, error)) (interface{}, error) {
	if ctx == nil {
		// A nil context reaches request.Clone in the transport and panics there; fall back to a
		// background context instead of crashing the provider for the caller.
		ctx = context.Background()
	}
	config := getTableStoreConfig()
	config.RetryTimes = 0
	config.MaxRetryTime = 0
	// http.DefaultTransport keeps only 2 idle connections per host while the SDK default keeps
	// MaxIdleConnections, so replacing the SDK transport with DefaultTransport would silently
	// downgrade pooling when its in-SDK retries are disabled; build the transport the SDK itself
	// would build from the same config and only add context propagation on top.
	config.Transport = tableStoreContextTransport{ctx: ctx, base: newTableStoreContextTransport(config)}
	tableStoreClient, err := client.newTableStoreClient(instanceName, config)
	if err != nil {
		return nil, err
	}
	return do(tableStoreClient)
}

// newTableStoreContextTransport mirrors the transport the tablestore SDK derives from its config,
// so the context transport keeps SDK-equivalent connection pooling, timeouts and proxy behavior.
func newTableStoreContextTransport(cfg *tablestore.TableStoreConfig) http.RoundTripper {
	transport := &http.Transport{
		MaxIdleConnsPerHost: cfg.MaxIdleConnections,
		IdleConnTimeout:     cfg.IdleConnTimeout,
		Dial:                (&net.Dialer{Timeout: cfg.HTTPTimeout.ConnectionTimeout}).Dial,
	}
	if cfg.ProxyFromEnvironment {
		transport.Proxy = http.ProxyFromEnvironment
	}
	if cfg.ProxyHost != "" {
		if proxyURL, err := url.Parse(cfg.ProxyHost); err == nil {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}
	return transport
}

func (client *AliyunClient) newTableStoreClient(instanceName string, tableStoreConfig *tablestore.TableStoreConfig) (*tablestore.TableStoreClient, error) {
	endpoint := client.otsDataEndpoint(instanceName)
	if _, rest := splitEndpointScheme(endpoint); rest == endpoint {
		endpoint = fmt.Sprintf("https://%s", endpoint)
	}
	externalHeaders := make(map[string]string)
	if client.config.SecureTransport == "false" || client.config.SecureTransport == "true" {
		externalHeaders["x-ots-issecuretransport"] = client.config.SecureTransport
	}
	if client.config.SourceIp != "" {
		externalHeaders["x-ots-sourceip"] = client.config.SourceIp
	}
	accessKey, secretKey, token, credentialErr := client.config.GetRefreshCredentialWithError()
	if credentialErr != nil {
		return nil, credentialErr
	}
	tableStoreClient := tablestore.NewClientWithExternalHeader(endpoint, instanceName, accessKey, secretKey, token, tableStoreConfig, externalHeaders)
	if client.UseOtsV4() {
		provider, err := client.newOtsV4CredentialsProvider()
		if err != nil {
			return nil, err
		}
		// The V4 credentials provider resolves the credential chain on every
		// request, so the constructor credentials above only seed the default
		// provider that is replaced here.
		applyTableStoreV4(tableStoreClient, provider)
	}
	return tableStoreClient, nil
}

func getTableStoreConfig() *tablestore.TableStoreConfig {
	config := tablestore.NewDefaultTableStoreConfig()
	config.ProxyFromEnvironment = true
	return config
}

// otsDataEndpoint resolves the TableStore data-plane endpoint for one instance.
// An explicitly configured endpoint (the ots endpoint setting, the OTS_ENDPOINT
// environment variable, or the local endpoint file) is used exactly as given —
// including custom DNS, CNAME, and reverse-proxy endpoints — except for two
// forms that identify a shared regional host, which are expanded for the
// instance: a template containing the {instance} placeholder, and the official
// regional shared host (see otsEndpointWithInstance). When nothing is
// configured the endpoint falls back to the instance host
// "{instance}.{region}.ots.aliyuncs.com".
func (client *AliyunClient) otsDataEndpoint(instanceName string) string {
	endpoint := client.config.OtsEndpoint
	if endpoint == "" {
		endpoint = config.LoadEndpoint(client.RegionId, config.OTSCode)
	}
	if endpoint == "" {
		return fmt.Sprintf("%s.%s.ots.aliyuncs.com", instanceName, client.RegionId)
	}
	return otsEndpointWithInstance(endpoint, instanceName)
}

// otsInstancePlaceholder marks the instance-name slot of a template TableStore
// data-plane endpoint, e.g. "https://{instance}.ots-proxy.example.com:8443/api".
const otsInstancePlaceholder = "{instance}"

// otsEndpointWithInstance adapts a configured TableStore data-plane endpoint
// for one instance. Only two forms identify a shared host whose per-instance
// address is derived:
//
//   - a template containing the {instance} placeholder: the placeholder is
//     replaced with the instance name and every other component is preserved;
//   - the official regional shared host "<region>.ots.aliyuncs.com" (exactly
//     one DNS label before the ots.aliyuncs.com suffix): the instance name is
//     prepended, giving "<instance>.<region>.ots.aliyuncs.com".
//
// Every other endpoint — a DNS name, CNAME, reverse proxy, or IP literal that
// already addresses the instance, including ots.aliyuncs.com hosts with more
// than one leading label — is returned unchanged, matching the behavior
// WithTableStoreClient and WithTableStoreTunnelClient had before instance
// expansion was introduced. Scheme, port, and path are preserved in both
// expansion forms; the port is stripped only while inspecting the host.
func otsEndpointWithInstance(endpoint, instanceName string) string {
	if instanceName == "" || endpoint == "" {
		return endpoint
	}
	if strings.Contains(endpoint, otsInstancePlaceholder) {
		return strings.ReplaceAll(endpoint, otsInstancePlaceholder, instanceName)
	}
	scheme, rest := splitEndpointScheme(endpoint)
	host := rest
	path := ""
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		host = rest[:i]
		path = rest[i:]
	}
	if host == "" {
		return endpoint
	}
	hostName := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		hostName = h
	} else if strings.HasPrefix(hostName, "[") && strings.HasSuffix(hostName, "]") {
		hostName = strings.TrimSuffix(strings.TrimPrefix(hostName, "["), "]")
	}
	if !isOtsRegionalSharedHost(hostName) {
		return endpoint
	}
	return fmt.Sprintf("%s%s.%s%s", scheme, instanceName, host, path)
}

// isOtsRegionalSharedHost reports whether host is the official regional shared
// TableStore data-plane host "<region>.ots.aliyuncs.com". The per-instance host
// is "<instance>.<region>.ots.aliyuncs.com", so exactly one DNS label before
// the ots.aliyuncs.com suffix is the reliable signature of the shared form;
// hosts with more labels, other suffixes, and IP literals are not shared hosts.
func isOtsRegionalSharedHost(host string) bool {
	const suffix = ".ots.aliyuncs.com"
	lowered := strings.ToLower(host)
	if !strings.HasSuffix(lowered, suffix) {
		return false
	}
	label := strings.TrimSuffix(lowered, suffix)
	return label != "" && !strings.Contains(label, ".")
}

// splitEndpointScheme splits an optional http(s) scheme from an endpoint.
func splitEndpointScheme(endpoint string) (scheme, rest string) {
	lower := strings.ToLower(endpoint)
	for _, candidate := range []string{"https://", "http://"} {
		if strings.HasPrefix(lower, candidate) {
			return endpoint[:len(candidate)], endpoint[len(candidate):]
		}
	}
	return "", endpoint
}

// trimEndpointScheme removes an optional http(s) scheme and trailing slashes so
// the endpoint can be used as a request host.
func trimEndpointScheme(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	endpoint = strings.TrimRight(endpoint, "/")
	if _, rest := splitEndpointScheme(endpoint); rest != endpoint {
		return rest
	}
	return endpoint
}

// ValidateOtsOpenapiEndpoint rejects URL components that cannot be used in a request host.
func ValidateOtsOpenapiEndpoint(endpoint string) error {
	trimmed := strings.TrimSpace(endpoint)
	trimmed = strings.TrimRight(trimmed, "/")
	if _, rest := splitEndpointScheme(trimmed); rest != trimmed {
		trimmed = rest
	}
	if trimmed == "" {
		return nil
	}
	parsed, err := url.Parse("//" + trimmed)
	if err == nil && parsed.Hostname() != "" && parsed.User == nil && parsed.Path == "" && !parsed.ForceQuery && parsed.RawQuery == "" && parsed.Fragment == "" && !strings.ContainsAny(trimmed, "?#") {
		return nil
	}
	return fmt.Errorf("ots_openapi only accepts a host with an optional port; path, query, fragment, and userinfo are not supported: %q", endpoint)
}

func (client *AliyunClient) WithTableStoreTunnelClient(instanceName string, do func(otsTunnel.TunnelClient) (interface{}, error)) (interface{}, error) {
	goSdkMutex.Lock()
	defer goSdkMutex.Unlock()

	// Initialize the TABLESTORE tunnel client if necessary
	tunnelClient, ok := client.otsTunnelConnByInstanceName[instanceName]
	if ok && !client.config.NeedRefreshCredential() {
		return do(tunnelClient)
	}
	endpoint := client.otsDataEndpoint(instanceName)
	if _, rest := splitEndpointScheme(endpoint); rest == endpoint {
		endpoint = fmt.Sprintf("https://%s", endpoint)
	}

	externalHeaders := make(map[string]string)
	if client.config.SecureTransport == "false" || client.config.SecureTransport == "true" {
		externalHeaders["x-ots-issecuretransport"] = client.config.SecureTransport
	}
	if client.config.SourceIp != "" {
		externalHeaders["x-ots-sourceip"] = client.config.SourceIp
	}
	accessKey, secretKey, token, credentialErr := client.config.GetRefreshCredentialWithError()
	if credentialErr != nil {
		return nil, credentialErr
	}
	if client.UseOtsV4() {
		// The SDK has no constructor combining a credentials provider with
		// external headers, so the V4 path wires the provider into a
		// TunnelApi and adapts it to the TunnelClient interface.
		provider, err := client.newOtsV4CredentialsProvider()
		if err != nil {
			return nil, err
		}
		api := otsTunnel.NewTunnelApiWithExternalHeader(endpoint, instanceName, accessKey, secretKey, token, otsTunnel.DefaultTunnelConfig, externalHeaders)
		otsTunnel.SetCredentialsProvider(provider)(api)
		tunnelClient = &otsTunnelV4Client{api}
	} else {
		tunnelClient = otsTunnel.NewTunnelClientWithConfigAndExternalHeader(endpoint, instanceName, accessKey, secretKey, token, otsTunnel.DefaultTunnelConfig, externalHeaders)
	}
	client.otsTunnelConnByInstanceName[instanceName] = tunnelClient

	return do(tunnelClient)
}

func (client *AliyunClient) WithCsProjectClient(clusterId, endpoint string, clusterCerts cs.ClusterCerts, do func(*cs.ProjectClient) (interface{}, error)) (interface{}, error) {
	goSdkMutex.Lock()
	defer goSdkMutex.Unlock()

	// Initialize the PROJECT client if necessary
	key := fmt.Sprintf("%s|%s|%s|%s|%s", clusterId, endpoint, clusterCerts.CA, clusterCerts.Cert, clusterCerts.Key)
	csProjectClient, ok := client.csprojectconnByKey[key]
	if !ok {
		var err error
		csProjectClient, err = cs.NewProjectClient(clusterId, endpoint, clusterCerts)
		if err != nil {
			return nil, fmt.Errorf("Getting Application Client failed by cluster id %s: %#v.", clusterCerts, err)
		}
		csProjectClient.SetDebug(false)
		csProjectClient.SetUserAgent(client.config.UserAgent())
		client.csprojectconnByKey[key] = csProjectClient
	}

	return do(csProjectClient)
}

func (client *AliyunClient) NewCommonRequest(product, serviceCode, schema string, apiVersion config.ApiVersion) (*requests.CommonRequest, error) {
	endpoint := ""
	product = strings.ToLower(product)
	if _, exist := client.config.Endpoints.Load(product); !exist {
		if err := client.loadEndpoint(context.Background(), product); err != nil {
			return nil, err
		}
	}
	if v, exist := client.config.Endpoints.Load(product); exist && v.(string) != "" {
		endpoint = v.(string)
	}
	request := requests.NewCommonRequest()
	// Use product code to find product domain
	if endpoint != "" {
		request.Domain = endpoint
	} else {
		// When getting endpoint failed by location, using custom endpoint instead
		request.Domain = fmt.Sprintf("%s.%s.aliyuncs.com", strings.ToLower(serviceCode), client.RegionId)
	}
	request.Version = string(apiVersion)
	request.RegionId = client.RegionId
	request.Product = product
	request.Scheme = schema
	request.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	request.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	request.AppendUserAgent(config.Terraform, client.config.TerraformVersion)
	request.AppendUserAgent(config.Provider, config.ProviderVersion())
	request.AppendUserAgent(config.Module, client.config.ConfigurationSource)
	request.AppendUserAgent(config.TerraformTraceId, client.config.TerraformTraceId)
	return request, nil
}

func (client *AliyunClient) AccountId() (string, error) {
	if client.accountId != "" {
		return client.accountId, nil
	}

	client.accountIdMutex.Lock()
	defer client.accountIdMutex.Unlock()

	log.Printf("[DEBUG] account_id not provided, attempting to retrieve it automatically...")
	identity, err := client.GetCallerIdentity()
	if err != nil {
		return "", err
	}
	if identity.AccountId == "" {
		return "", fmt.Errorf("caller identity doesn't contain any AccountId")
	}
	client.accountId = identity.AccountId
	return client.accountId, nil
}

// AccountIdWithContext resolves the account ID under ctx, so a cold STS
// GetCallerIdentity lookup spends the caller's operation budget and is
// cancelled together with the operation. A cached account ID returns
// immediately without a request.
func (client *AliyunClient) AccountIdWithContext(ctx context.Context) (string, error) {
	if client.accountId != "" {
		return client.accountId, nil
	}

	client.accountIdMutex.Lock()
	defer client.accountIdMutex.Unlock()
	if client.accountId != "" {
		return client.accountId, nil
	}

	log.Printf("[DEBUG] account_id not provided, attempting to retrieve it automatically...")
	endpoint := client.config.StsEndpoint
	if endpoint == "" {
		endpoint = config.LoadEndpoint(client.config.RegionId, config.STSCode)
	}
	data, err := client.RpcPostWithContextAndEndpoint(ctx, "sts", "2015-04-01", "GetCallerIdentity", nil, nil, endpoint)
	if err != nil {
		return "", err
	}
	accountId, _ := data["AccountId"].(string)
	if accountId == "" {
		return "", fmt.Errorf("caller identity doesn't contain any AccountId")
	}
	client.accountId = accountId
	return client.accountId, nil
}

// getAccountType determines and returns the account type (Domestic or International) based on the client's configuration and API endpoint.
// This function first checks if the AccountType is already set in the client configuration. If so, it returns that value directly.
// Otherwise, it defaults the account type to "Domestic" and initializes a request to query available instances through the BssOpenApi API.
// It then determines whether the account is domestic or international based on the API specific errors.
// If there is a specific error, the account type should be updates, and meantime corrects the BssOpenApi endpoint.
func (client *AliyunClient) getAccountType(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if client.config.AccountType != "" {
		return client.config.AccountType, nil
	}
	// Default to Domestic
	accountType := "Domestic"
	productCode := strings.ToLower("BssOpenApi")
	request := map[string]interface{}{
		"PageSize":         "50",
		"PageNum":          1,
		"ProductCode":      "vipcloudfw",
		"ProductType":      "vipcloudfw",
		"SubscriptionType": "Subscription",
	}
	endpoint, err := client.loadApiEndpointWithContext(ctx, productCode)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		tflog.Warn(ctx, "Failed to resolve BssOpenApi endpoint", map[string]interface{}{"error": err.Error()})
	} else if endpoint == config.BssOpenAPIEndpointInternational {
		request["ProductCode"] = "cfw"
		request["ProductType"] = "cfw_pre_intl"
		accountType = "International"
	}
	err = retry.RetryContext(ctx, 30*time.Second, func() *retry.RetryError {
		var response map[string]interface{}
		var requestErr error
		// 保留原 tea-rpc 的自动重试次数和分类，每次请求都使用当前 ctx。
		autoRetry := map[string]interface{}{"retryable": true, "maxAttempts": 3}
		for attempts := 0; tea.BoolValue(tea.AllowRetry(autoRetry, tea.Int(attempts))); attempts++ {
			if err := ctx.Err(); err != nil {
				return retry.NonRetryableError(err)
			}
			response, requestErr = client.RpcPostWithContext(ctx, "BssOpenApi", "2017-12-14", "QueryAvailableInstances", nil, request)
			if ctx.Err() != nil {
				return retry.NonRetryableError(ctx.Err())
			}
			if response != nil || !tea.BoolValue(tea.Retryable(requestErr)) {
				break
			}
		}
		if requestErr == nil {
			return nil
		}
		tflog.Warn(ctx, "Failed to determine account type", map[string]interface{}{"error": requestErr.Error()})
		if config.NeedRetry(requestErr) {
			timer := time.NewTimer(time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return retry.NonRetryableError(ctx.Err())
			case <-timer.C:
			}
			return retry.RetryableError(requestErr)
		}
		return retry.NonRetryableError(requestErr)
	})
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	var timeoutErr *retry.TimeoutError
	if err == nil || config.NeedRetry(err) || errors.As(err, &timeoutErr) {
		return accountType, nil
	}
	if errs.IsExpectedErrors(err, []string{"NotApplicable", "not found article by given param"}) {
		if request["ProductType"] == "vipcloudfw" {
			accountType = "International"
			client.config.Endpoints.Store(productCode, config.BssOpenAPIEndpointInternational)
		} else {
			accountType = "Domestic"
			client.config.Endpoints.Store(productCode, config.BssOpenAPIEndpointDomestic)
		}
	} else {
		accountType = ""
	}
	return accountType, nil
}
func (client *AliyunClient) IsInternationalAccount() bool {
	return client.config.AccountType == "International"
}
func (client *AliyunClient) isInternationalRegion() bool {
	if client.config.RegionId == "cn-hongkong" {
		return true
	}
	return !strings.HasPrefix(client.config.RegionId, "cn-")
}

func (client *AliyunClient) getSdkConfig() *sdk.Config {
	timeout := time.Duration(client.config.ClientReadTimeout) * time.Millisecond
	return client.config.SDKConfig(timeout)
}

func (client *AliyunClient) getUserAgent() string {
	return fmt.Sprintf("%s/%s %s/%s %s/%s", config.Terraform, client.config.TerraformVersion, config.Provider, config.ProviderVersion(), config.Module, client.config.ConfigurationSource)
}

func (client *AliyunClient) getHttpProxy() (proxy *url.URL, err error) {
	if client.config.Protocol == "HTTPS" {
		if rawurl := os.Getenv("HTTPS_PROXY"); rawurl != "" {
			proxy, err = url.Parse(rawurl)
		} else if rawurl := os.Getenv("https_proxy"); rawurl != "" {
			proxy, err = url.Parse(rawurl)
		}
	} else {
		if rawurl := os.Getenv("HTTP_PROXY"); rawurl != "" {
			proxy, err = url.Parse(rawurl)
		} else if rawurl := os.Getenv("http_proxy"); rawurl != "" {
			proxy, err = url.Parse(rawurl)
		}
	}
	return proxy, err
}

func (client *AliyunClient) skipProxy(endpoint string) (bool, error) {
	var urls []string
	if rawurl := os.Getenv("NO_PROXY"); rawurl != "" {
		urls = strings.Split(rawurl, ",")
	} else if rawurl := os.Getenv("no_proxy"); rawurl != "" {
		urls = strings.Split(rawurl, ",")
	}
	for _, value := range urls {
		if strings.HasPrefix(value, "*") {
			value = fmt.Sprintf(".%s", value)
		}
		noProxyReg, err := regexp.Compile(value)
		if err != nil {
			return false, err
		}
		if noProxyReg.MatchString(endpoint) {
			return true, nil
		}
	}
	return false, nil
}

// teaNoProxyHost returns the host[:port] that tea compares against when
// deciding whether to bypass a proxy. tea-roa sets the request host header to
// client.EndpointHost (the endpoint passed to SetEndpoint) and never sets
// request.Port, so tea compares request.Domain verbatim against each NO_PROXY
// entry: an endpoint such as "host:443" yields request.Domain "host:443". The
// bypass value must therefore preserve any explicit port so it matches what tea
// compares; stripping the port (e.g. via Hostname()) makes "host:443" fail to
// match. The provider's regexp-based skipProxy decision is applied separately;
// this helper only normalizes the host handed to tea when a direct connection
// is desired.
func teaNoProxyHost(endpoint string) string {
	raw := endpoint
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		return u.Host
	}
	return endpoint
}

// resolveTeaProxy reuses the provider's existing proxy decision (getHttpProxy
// + skipProxy) to determine whether tea-roa requests to the given endpoint
// should go through the proxy or connect directly. It returns the proxy URL to
// apply when proxying, or the precise hostname to bypass when direct
// connecting. The decision mirrors the V1 SDK path (e.g. WithOtsClient) so
// tea-roa control-plane calls honor NO_PROXY suffix/wildcard entries that tea's
// own exact-match comparison would otherwise miss.
func (client *AliyunClient) resolveTeaProxy(endpoint string) (useProxy bool, proxyURL string, noProxyHost string, err error) {
	proxy, proxyErr := client.getHttpProxy()
	if proxyErr != nil {
		return false, "", "", proxyErr
	}
	// No proxy configured in the environment: tea reads the environment itself
	// and, finding none, connects directly. Nothing to override.
	if proxy == nil {
		return false, "", "", nil
	}
	skip, skipErr := client.skipProxy(endpoint)
	if skipErr != nil {
		return false, "", "", skipErr
	}
	if skip {
		// Direct connect: instruct tea to bypass the proxy for this exact host.
		return false, "", teaNoProxyHost(endpoint), nil
	}
	return true, proxy.String(), "", nil
}

// applyTeaProxyConfig must be called after roa.NewClient.
// tea-roa v1.3.4 Init does not copy NoProxy, so set it on the returned client.
func (client *AliyunClient) applyTeaProxyConfig(roaClient *roa.Client, endpoint string) error {
	useProxy, proxyURL, noProxyHost, err := client.resolveTeaProxy(endpoint)
	if err != nil {
		return err
	}
	switch {
	case useProxy:
		if client.config.Protocol == "HTTPS" {
			roaClient.HttpsProxy = tea.String(proxyURL)
		} else {
			roaClient.HttpProxy = tea.String(proxyURL)
		}
	case noProxyHost != "":
		roaClient.NoProxy = tea.String(noProxyHost)
	}
	return nil
}

func (client *AliyunClient) GetCallerIdentity() (*sts.GetCallerIdentityResponse, error) {
	if client.defaultV4() {
		data, err := client.RpcPostWithEndpoint("sts", "2015-04-01", "GetCallerIdentity", nil, nil, false, client.config.StsEndpoint)
		if err != nil {
			return nil, err
		}
		result := sts.CreateGetCallerIdentityResponse()
		if err := dara.Convert(data, result); err != nil {
			return nil, err
		}
		return result, nil
	}
	args := sts.CreateGetCallerIdentityRequest()

	endpoint := client.config.StsEndpoint
	if endpoint == "" {
		endpoint = config.LoadEndpoint(client.config.RegionId, config.STSCode)
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, string(config.STSCode), endpoint)
	}
	stsClient, err := sts.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the STS client: %#v", err)
	}

	stsClient.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	stsClient.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	stsClient.SourceIp = client.config.SourceIp
	stsClient.SecureTransport = client.config.SecureTransport

	identity, err := stsClient.GetCallerIdentity(args)
	if err != nil {
		return nil, err
	}
	if identity == nil {
		return nil, fmt.Errorf("caller identity not found")
	}
	return identity, err
}
func (client *AliyunClient) WithDdosbgpClient(do func(*ddosbgp.Client) (interface{}, error)) (interface{}, error) {
	if client.ddosbgpconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.ddosbgpconn)
	}
	product := "ddosbgp"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	ddosbgpconn, err := ddosbgp.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the DDOSBGP client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				ddosbgpconn.SetHttpsProxy(proxy.String())
			} else {
				ddosbgpconn.SetHttpProxy(proxy.String())
			}
		}
	}

	ddosbgpconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	ddosbgpconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	ddosbgpconn.SourceIp = client.config.SourceIp
	ddosbgpconn.SecureTransport = client.config.SecureTransport
	client.ddosbgpconn = ddosbgpconn

	return do(client.ddosbgpconn)
}
func (client *AliyunClient) WithAlikafkaClient(do func(*alikafka.Client) (interface{}, error)) (interface{}, error) {
	if client.alikafkaconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.alikafkaconn)
	}
	product := "alikafka"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	alikafkaconn, err := alikafka.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the ALIKAFKA client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				alikafkaconn.SetHttpsProxy(proxy.String())
			} else {
				alikafkaconn.SetHttpProxy(proxy.String())
			}
		}
	}

	alikafkaconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	alikafkaconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	alikafkaconn.SourceIp = client.config.SourceIp
	alikafkaconn.SecureTransport = client.config.SecureTransport
	client.alikafkaconn = alikafkaconn

	return do(client.alikafkaconn)
}

func (client *AliyunClient) WithEmrClient(do func(*emr.Client) (interface{}, error)) (interface{}, error) {
	if client.emrconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.emrconn)
	}
	product := "emr"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	emrConn, err := emr.NewClientWithOptions(client.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the E-MapReduce client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				emrConn.SetHttpsProxy(proxy.String())
			} else {
				emrConn.SetHttpProxy(proxy.String())
			}
		}
	}

	emrConn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	emrConn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	emrConn.SourceIp = client.config.SourceIp
	emrConn.SecureTransport = client.config.SecureTransport
	client.emrconn = emrConn

	return do(client.emrconn)
}

func (client *AliyunClient) WithSagClient(do func(*smartag.Client) (interface{}, error)) (interface{}, error) {
	if client.sagconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.sagconn)
	}
	product := "smartag"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	sagconn, err := smartag.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the SAG client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				sagconn.SetHttpsProxy(proxy.String())
			} else {
				sagconn.SetHttpProxy(proxy.String())
			}
		}
	}

	sagconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	sagconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	sagconn.SourceIp = client.config.SourceIp
	sagconn.SecureTransport = client.config.SecureTransport
	client.sagconn = sagconn

	return do(client.sagconn)
}

func (client *AliyunClient) WithDbauditClient(do func(*yundun_dbaudit.Client) (interface{}, error)) (interface{}, error) {
	if client.dbauditconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.dbauditconn)
	}
	product := "yundun_dbaudit"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	dbauditconn, err := yundun_dbaudit.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the DBAUDIT client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				dbauditconn.SetHttpsProxy(proxy.String())
			} else {
				dbauditconn.SetHttpProxy(proxy.String())
			}
		}
	}

	dbauditconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	dbauditconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	dbauditconn.SourceIp = client.config.SourceIp
	dbauditconn.SecureTransport = client.config.SecureTransport
	client.dbauditconn = dbauditconn

	return do(client.dbauditconn)
}
func (client *AliyunClient) WithMarketClient(do func(*market.Client) (interface{}, error)) (interface{}, error) {
	if client.marketconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.marketconn)
	}
	product := "market"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	marketconn, err := market.NewClientWithOptions(client.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the Market client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				marketconn.SetHttpsProxy(proxy.String())
			} else {
				marketconn.SetHttpProxy(proxy.String())
			}
		}
	}

	marketconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	marketconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	marketconn.SourceIp = client.config.SourceIp
	marketconn.SecureTransport = client.config.SecureTransport
	client.marketconn = marketconn

	return do(client.marketconn)
}

func (client *AliyunClient) WithHbaseClient(do func(*hbase.Client) (interface{}, error)) (interface{}, error) {
	if client.hbaseconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.hbaseconn)
	}
	product := "hbase"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	hbaseconn, err := hbase.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the hbase client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				hbaseconn.SetHttpsProxy(proxy.String())
			} else {
				hbaseconn.SetHttpProxy(proxy.String())
			}
		}
	}

	hbaseconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	hbaseconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	hbaseconn.SourceIp = client.config.SourceIp
	hbaseconn.SecureTransport = client.config.SecureTransport

	client.hbaseconn = hbaseconn

	return do(client.hbaseconn)
}

func (client *AliyunClient) WithAdbClient(do func(*adb.Client) (interface{}, error)) (interface{}, error) {
	if client.adbconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.adbconn)
	}
	product := "adb"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	adbconn, err := adb.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the adb client: %#v", err)

	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				adbconn.SetHttpsProxy(proxy.String())
			} else {
				adbconn.SetHttpProxy(proxy.String())
			}
		}
	}

	adbconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	adbconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	adbconn.SourceIp = client.config.SourceIp
	adbconn.SecureTransport = client.config.SecureTransport
	client.adbconn = adbconn

	return do(client.adbconn)
}
func (client *AliyunClient) WithCbnClient(do func(*cbn.Client) (interface{}, error)) (interface{}, error) {
	if client.cbnConn != nil && !client.config.NeedRefreshCredential() {
		return do(client.cbnConn)
	}
	product := "cbn"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	cbnConn, err := cbn.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the Cbnclient: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				cbnConn.SetHttpsProxy(proxy.String())
			} else {
				cbnConn.SetHttpProxy(proxy.String())
			}
		}
	}

	cbnConn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	cbnConn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	cbnConn.SourceIp = client.config.SourceIp
	cbnConn.SecureTransport = client.config.SecureTransport
	client.cbnConn = cbnConn

	return do(client.cbnConn)
}

func (client *AliyunClient) WithEdasClient(do func(*edas.Client) (interface{}, error)) (interface{}, error) {
	if client.edasconn != nil && !client.config.NeedRefreshCredential() {
		return do(client.edasconn)
	}
	product := "edas"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	edasconn, err := edas.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the EDAS client: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				edasconn.SetHttpsProxy(proxy.String())
			} else {
				edasconn.SetHttpProxy(proxy.String())
			}
		}
	}

	edasconn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	edasconn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	edasconn.SourceIp = client.config.SourceIp
	edasconn.SecureTransport = client.config.SecureTransport
	client.edasconn = edasconn

	return do(client.edasconn)
}

func (client *AliyunClient) WithAlidnsClient(do func(*alidns.Client) (interface{}, error)) (interface{}, error) {
	if client.alidnsConn != nil && !client.config.NeedRefreshCredential() {
		return do(client.alidnsConn)
	}
	product := "alidns"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}

	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}

	alidnsConn, err := alidns.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the Alidnsclient: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				alidnsConn.SetHttpsProxy(proxy.String())
			} else {
				alidnsConn.SetHttpProxy(proxy.String())
			}
		}
	}

	alidnsConn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	alidnsConn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	alidnsConn.SourceIp = client.config.SourceIp
	alidnsConn.SecureTransport = client.config.SecureTransport
	client.alidnsConn = alidnsConn
	return do(client.alidnsConn)
}

func (client *AliyunClient) WithCassandraClient(do func(*cassandra.Client) (interface{}, error)) (interface{}, error) {
	if client.cassandraConn != nil && !client.config.NeedRefreshCredential() {
		return do(client.cassandraConn)
	}
	product := "cassandra"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, product, endpoint)
	}
	cassandraConn, err := cassandra.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the Cassandraclient: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				cassandraConn.SetHttpsProxy(proxy.String())
			} else {
				cassandraConn.SetHttpProxy(proxy.String())
			}
		}
	}

	cassandraConn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	cassandraConn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	cassandraConn.SourceIp = client.config.SourceIp
	cassandraConn.SecureTransport = client.config.SecureTransport
	client.cassandraConn = cassandraConn
	return do(client.cassandraConn)
}

func (client *AliyunClient) WithEciClient(do func(*eci.Client) (interface{}, error)) (interface{}, error) {
	if client.eciConn != nil && !client.config.NeedRefreshCredential() {
		return do(client.eciConn)
	}
	product := "eci"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}

	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, string(config.EciCode), endpoint)
	}

	eciConn, err := eci.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the Eciclient: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				eciConn.SetHttpsProxy(proxy.String())
			} else {
				eciConn.SetHttpProxy(proxy.String())
			}
		}
	}

	eciConn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	eciConn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	eciConn.SourceIp = client.config.SourceIp
	eciConn.SecureTransport = client.config.SecureTransport
	client.eciConn = eciConn
	return do(client.eciConn)
}
func (client *AliyunClient) WithRKvstoreClient(do func(*r_kvstore.Client) (interface{}, error)) (interface{}, error) {
	if client.r_kvstoreConn != nil && !client.config.NeedRefreshCredential() {
		return do(client.r_kvstoreConn)
	}
	product := "r_kvstore"
	endpoint, err := client.loadApiEndpoint(product)
	if err != nil {
		return nil, err
	}
	if endpoint != "" {
		_ = endpoints.AddEndpointMapping(client.config.RegionId, "r-kvstore", endpoint)
	}
	r_kvstoreConn, err := r_kvstore.NewClientWithOptions(client.config.RegionId, client.getSdkConfig(), client.config.AuthCredential(true))
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the RKvstoreclient: %#v", err)
	}

	proxy, err := client.getHttpProxy()
	if proxy != nil {
		skip, err := client.skipProxy(endpoint)
		if err != nil {
			return nil, err
		}

		if !skip {
			if client.config.Protocol == "HTTPS" {
				r_kvstoreConn.SetHttpsProxy(proxy.String())
			} else {
				r_kvstoreConn.SetHttpProxy(proxy.String())
			}
		}
	}

	r_kvstoreConn.SetReadTimeout(time.Duration(client.config.ClientReadTimeout) * time.Millisecond)
	r_kvstoreConn.SetConnectTimeout(time.Duration(client.config.ClientConnectTimeout) * time.Millisecond)
	r_kvstoreConn.SourceIp = client.config.SourceIp
	r_kvstoreConn.SecureTransport = client.config.SecureTransport
	client.r_kvstoreConn = r_kvstoreConn

	return do(client.r_kvstoreConn)
}

func (client *AliyunClient) NewQuotasClientV2() (*openapi.Client, error) {
	productCode := "quotas"
	endpoint := ""
	if v, ok := client.config.Endpoints.Load(productCode); !ok || v.(string) == "" {
		if err := client.loadEndpoint(context.Background(), productCode); err != nil {
			endpoint = "quotas.aliyuncs.com"
			client.config.Endpoints.Store(productCode, endpoint)
			log.Printf("[ERROR] loading %s endpoint got an error: %#v. Using the central endpoint %s instead.", productCode, err, endpoint)
		}
	}
	if v, ok := client.config.Endpoints.Load(productCode); ok && v.(string) != "" {
		endpoint = v.(string)
	}
	if endpoint == "" {
		return nil, fmt.Errorf("[ERROR] missing the product %s endpoint.", productCode)
	}
	openapiConfig := client.teaRpcOpenapiConfig
	openapiConfig.Endpoint = tea.String(endpoint)
	openapiConfig.Protocol = client.teaRpcOpenapiConfig.Protocol
	result, err := openapi.NewClient(&openapiConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the %s client: %#v", productCode, err)
	}
	if client.defaultV4() {
		result.Credential = client.config.Credential
		if err := client.configureV4(result, productCode); err != nil {
			return nil, err
		}
	}
	return result, nil
}
func (client *AliyunClient) loadApiEndpoint(productCode string) (string, error) {
	return client.loadApiEndpointWithContext(context.Background(), productCode)
}

// loadApiEndpointWithContext bounds cold Location discovery by the caller's operation context.
func (client *AliyunClient) loadApiEndpointWithContext(ctx context.Context, productCode string) (string, error) {
	return client.loadApiEndpointForRegion(ctx, productCode, client.RegionId)
}

// loadApiEndpointForRegion resolves the product endpoint for the region a
// specific request targets, mirroring the legacy SDK clients that resolved
// cross-region requests by the request's own region. A request for the
// provider's own region keeps the shared per-product cache every other V4
// entry uses. A request for another region must not read or write that
// entry: it only holds the endpoint of whichever region resolved first — a
// same-region call usually warms it during apply — while the V4 signature
// embeds the request's region, so a warm shared cache would sign one region
// against another region's host. Such requests resolve through the
// region-scoped cache key instead, and their Location probe describes the
// request's region.
func (client *AliyunClient) loadApiEndpointForRegion(ctx context.Context, productCode, regionId string) (string, error) {
	discover := func(ctx context.Context, productCode, regionId string) (string, error) {
		return client.describeEndpointForService(ctx, productCode, regionId)
	}
	if regionId == "" || regionId == client.RegionId {
		return client.config.LoadAPIEndpointWithContext(ctx, productCode, client.RegionId, client.AccountId, discover)
	}
	return client.config.LoadAPIEndpointForRegion(ctx, productCode, regionId, client.AccountId, discover)
}

// RpcPost invoking RPC API request with POST method
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	apiName - API Name
//	query - API parameters in query
//	body - API parameters in body
//	autoRetry - whether to auto retry while the runtime has a 5xx error
func (client *AliyunClient) RpcPost(apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
	return client.rpcRequest("POST", apiProductCode, apiVersion, apiName, query, body, autoRetry, "")
}

// RpcPostWithEndpoint invoking RPC API request with POST method and specified endpoint
// parameters:
//
//		apiProductCode: API Product code, its value equals to the gateway code of the API
//		apiVersion - API version
//		apiName - API Name
//		query - API parameters in query
//		body - API parameters in body
//		autoRetry - whether to auto retry while the runtime has a 5xx error
//	 endpoint - The domain of invoking api
func (client *AliyunClient) RpcPostWithEndpoint(apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, autoRetry bool, endpoint string) (map[string]interface{}, error) {
	return client.rpcRequest("POST", apiProductCode, apiVersion, apiName, query, body, autoRetry, endpoint)
}

// RpcPostWithContext invokes an RPC POST request whose HTTP round trip carries
// the caller's lifecycle context, so a cancelled Terraform operation aborts the
// request instead of leaving it running in the background. The request is bound
// to the remaining deadline of ctx through a single client timeout. Retry is
// owned by the caller (the SLB attachment service uses helper.RetryRpcPost), so
// the transport issues exactly one attempt per call.
// parameters:
//
//	ctx - lifecycle context; cancellation aborts the HTTP request
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	apiName - API Name
//	query - API parameters in query
//	body - API parameters in body
func (client *AliyunClient) RpcPostWithContext(ctx context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
	return client.rpcRequestWithContext(ctx, "POST", apiProductCode, apiVersion, apiName, query, body)
}

// RpcPostWithContextStatus invokes an RPC POST request like RpcPostWithContext
// and also returns the HTTP status code of the response. A documented HTTP 201
// empty-body response is accepted as an empty success.
func (client *AliyunClient) RpcPostWithContextStatus(ctx context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, int, error) {
	return client.rpcRequestWithContextNumberStatus(ctx, "POST", apiProductCode, apiVersion, apiName, query, body, false, "", true)
}

// RpcPostWithContextAndEndpoint is RpcPostWithContext with an explicit endpoint
// override, for callers that switch to a product-specific endpoint for one
// request. An empty endpoint uses the product endpoint, exactly like
// RpcPostWithEndpoint; unlike that method the HTTP round trip carries the
// lifecycle context, so cancellation aborts the request instead of leaving it
// running in the background.
func (client *AliyunClient) RpcPostWithContextAndEndpoint(ctx context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, endpoint string) (map[string]interface{}, error) {
	return client.rpcRequestWithContextNumber(ctx, "POST", apiProductCode, apiVersion, apiName, query, body, false, endpoint)
}

// RpcPostWithContextUseNumber preserves JSON numbers as json.Number instead of
// converting them to float64. Callers must handle json.Number explicitly.
func (client *AliyunClient) RpcPostWithContextUseNumber(ctx context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
	return client.rpcRequestWithContextNumber(ctx, "POST", apiProductCode, apiVersion, apiName, query, body, true, "")
}

// contextHTTPClient is the tea HttpClient used by RpcPostWithContext. tea builds
// the request without a context, so the lifecycle context is attached here and
// the whole round trip is bounded by the remaining budget.
type contextHTTPClient struct {
	ctx    context.Context
	budget time.Duration
}

func (c contextHTTPClient) Call(request *http.Request, transport *http.Transport) (*http.Response, error) {
	if transport != nil {
		// The transport is built per request by tea; close its idle connections
		// once the round trip ends so a cancelled or failed call cannot leave
		// sockets behind.
		defer transport.CloseIdleConnections()
	}
	httpClient := &http.Client{
		Transport: transport,
		// A signed RPC request must not be followed to another endpoint. The
		// standard redirect handling copies the previous URL into the Referer
		// header, and that URL carries the access key, signature and security
		// token, so a cross host redirect would forward the credentials to a host
		// that never received the original request. The redirect response is
		// returned unchanged and classified by the caller instead.
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	if c.budget > 0 {
		httpClient.Timeout = c.budget
	}
	return httpClient.Do(request.WithContext(c.ctx))
}

// contextDaraHTTPClient binds a dara/openapi HTTP exchange to the caller's
// lifecycle context. The openapi client builds the request without a context;
// attaching the operation context here keeps cancellation and the deadline on
// the wire while the SDK's gateway SPI (SLS signing) stays unchanged.
type contextDaraHTTPClient struct {
	ctx           context.Context
	logSLSRequest bool
}

func (c contextDaraHTTPClient) Call(request *http.Request, transport *http.Transport) (*http.Response, error) {
	if c.logSLSRequest {
		requestURI := request.URL.EscapedPath()
		if processorName := request.URL.Query().Get("processorName"); processorName != "" {
			requestURI += "?processorName=" + url.QueryEscape(processorName)
		}
		log.Printf("[DEBUG] SLS HTTP request: %s %s", request.Method, requestURI)
	}
	if transport != nil {
		defer transport.CloseIdleConnections()
	}
	httpClient := &http.Client{
		Transport: transport,
		// Signed credentials must not follow a redirect to another endpoint.
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	response, err := httpClient.Do(request.WithContext(c.ctx))
	if err != nil {
		return nil, err
	}
	if response.StatusCode >= http.StatusMultipleChoices && response.StatusCode < http.StatusBadRequest {
		// A 3xx answer to a signed request is an explicit rejection, never a
		// successful response body.
		response.Body.Close()
		return nil, fmt.Errorf("signed request was rejected with redirect HTTP %d", response.StatusCode)
	}
	return response, nil
}

// ErrUnreadableResponse reports that the request reached the service but its
// response could not be decoded, so the caller cannot tell whether the request
// was applied. Callers that write resources reconcile this against the remote
// state instead of treating it as an explicit rejection.
var ErrUnreadableResponse = errors.New("rpc response body could not be decoded")

// UnreadableResponseError keeps the HTTP status of a response whose body could
// not be decoded. A write reconciles it as an unknown outcome; a read retries a
// transient 5xx inside its operation budget instead of failing on a single
// gateway hiccup. The status is never mapped to a business code, so an
// undecodable 404 cannot be mistaken for a missing entity.
type UnreadableResponseError struct {
	StatusCode int
	Cause      error
}

func (e *UnreadableResponseError) Error() string {
	if e.Cause == nil {
		return "rpc response body could not be decoded"
	}
	return e.Cause.Error()
}

func (e *UnreadableResponseError) Unwrap() error { return e.Cause }

func (e *UnreadableResponseError) HTTPStatusCode() int { return e.StatusCode }

// ErrRpcRejectedResponse reports that the service explicitly rejected the
// request. Both a 3xx status that a signed request never follows and a 4xx
// status whose body could not be decoded are explicit rejections: the addressed
// endpoint did not perform the action, so callers must not reconcile it as an
// unknown write.
var ErrRpcRejectedResponse = errors.New("rpc request was rejected")

// ErrRpcRequestNotSent proves that the lifecycle context ended before transport began.
var ErrRpcRequestNotSent = errors.New("rpc request was not sent")

// RpcWriteOutcomeUnknown distinguishes a completed RPC result from an outcome
// that remains unknown. Explicit rejections and deterministic business errors
// stay definite even when the operation deadline expires before classification.
func RpcWriteOutcomeUnknown(ctx context.Context, err error, deterministicCodes ...string) bool {
	if err == nil || rpcErrorIs(err, ErrRpcRequestNotSent) || rpcErrorIs(err, ErrRpcRejectedResponse) {
		return false
	}
	if errs.IsExpectedErrors(err, deterministicCodes) {
		return false
	}
	if rpcErrorIs(err, ErrUnreadableResponse) ||
		rpcErrorIs(err, context.DeadlineExceeded) ||
		rpcErrorIs(err, context.Canceled) || ctx.Err() != nil {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx:
		return true
	default:
		return false
	}
}

// rpcErrorIs also follows errs.ComplexError, which predates Go error unwrapping
// and otherwise hides the fixed client sentinel from errors.Is.
func rpcErrorIs(err, target error) bool {
	for err != nil {
		if errors.Is(err, target) {
			return true
		}
		complexErr, ok := err.(*errs.ComplexError)
		if !ok {
			return false
		}
		err = complexErr.Cause
	}
	return false
}

// redactedError keeps the original error chain (cancellation, timeouts and
// retry classification) while exposing a message with signed URLs stripped.
type redactedError struct {
	cause   error
	message string
}

func (e *redactedError) Error() string { return e.message }
func (e *redactedError) Unwrap() error { return e.cause }

var signedURLPattern = regexp.MustCompile(`https?://[^\s"']+`)

// credentialParameterPattern matches a signed parameter pair that is not part of
// a complete URL. A service or gateway may echo only the query string (without
// scheme and host) in an error message or a response field, and that echo still
// carries the access key, the signature and the security token.
var credentialParameterPattern = regexp.MustCompile(`(?i)\b(AccessKeyId|Signature|SignatureNonce|SecurityToken)=[^&\s"']*`)

// quotedCredentialPattern matches the same credential names when a service or a
// gateway echoes them as independent fields of a text payload (for example a
// JSON fragment inside an error message) instead of a signed query string.
var quotedCredentialPattern = regexp.MustCompile(`(?i)("?\b(AccessKeyId|AccessKeySecret|Signature|SignatureNonce|SecurityToken|Authorization)\b"?\s*[:=]\s*"?)[^"',}&;\s]*`)

// redactSignedURLs removes the query string, fragment and credentials of every
// URL in the message, and neutralises any remaining signed parameter pair. Signed
// request parameters carry the access key, signature and security token and must
// never reach Terraform diagnostics or a debug log.
func redactSignedURLs(message string) string {
	redacted := signedURLPattern.ReplaceAllStringFunc(message, redactURL)
	redacted = credentialParameterPattern.ReplaceAllString(redacted, "$1=<redacted>")
	// A structured echo such as `"Signature":"abc"` has no scheme and no
	// "key=value" text that the query pattern would match, so the quoted form is
	// neutralised separately. The leading group keeps the field name and the
	// separators intact so the diagnostic still reads as a structured field.
	return quotedCredentialPattern.ReplaceAllString(redacted, "$1<redacted>")
}

// redactURL strips the secret bearing parts of one URL. A malformed escape in
// the endpoint makes url.Parse fail, which is exactly the case that used to
// echo the whole signed request URL, so the fallback removes the query and the
// userinfo textually instead of returning the input unchanged.
func redactURL(raw string) string {
	if parsed, err := url.Parse(raw); err == nil {
		parsed.RawQuery = ""
		parsed.Fragment = ""
		parsed.User = nil
		return parsed.String()
	}
	// The query always starts at the first question mark; everything from there
	// on may carry the access key, signature and security token.
	if index := strings.IndexAny(raw, "?#"); index >= 0 {
		raw = raw[:index]
	}
	// Remove userinfo from the authority without reparsing the broken URL.
	if index := strings.Index(raw, "://"); index >= 0 {
		rest := raw[index+3:]
		if at := strings.IndexAny(rest, "/"); at >= 0 {
			authority := rest[:at]
			if userinfo := strings.LastIndex(authority, "@"); userinfo >= 0 {
				raw = raw[:index+3] + rest[userinfo+1:]
			}
		} else if userinfo := strings.LastIndex(rest, "@"); userinfo >= 0 {
			raw = raw[:index+3] + rest[userinfo+1:]
		}
	}
	return raw
}

// validateRpcEndpointURL rejects an endpoint that cannot form a request URL
// before tea builds and debug logs the signed request URL. Only the scheme,
// host and path are inspected here; the query is encoded by tea itself and the
// endpoint never carries the credentials, so the returned error is safe to
// surface.
func validateRpcEndpointURL(protocol, endpoint string) error {
	raw := fmt.Sprintf("%s://%s/", strings.ToLower(protocol), endpoint)
	if _, err := url.Parse(raw); err != nil {
		return fmt.Errorf("invalid %s endpoint %q: %v", strings.ToLower(protocol), endpoint, err)
	}
	return nil
}

// redactedLogPlaceholder replaces the value of a credential bearing parameter.
const redactedLogPlaceholder = "<redacted>"

// credentialLogFields lists the parameter and header names whose value is a
// credential on its own. A service or gateway may echo the signed request as
// independent JSON fields (or inside a nested object, list or header map)
// instead of a URL, and such a value carries no scheme and no "key=value" text to
// match. Names are compared after removing separators and lower-casing so that
// an HTTP header such as `X-Acs-Signature` is recognised like a JSON field named
// `Signature`.
var credentialLogFields = map[string]struct{}{
	"accesskeyid":         {},
	"accesskeysecret":     {},
	"signature":           {},
	"signaturenonce":      {},
	"securitytoken":       {},
	"authorization":       {},
	"xacssignature":       {},
	"xacssignaturenonce":  {},
	"xacssecuritytoken":   {},
	"xacsaccesskeyid":     {},
	"xacsaccesskeysecret": {},
}

func isCredentialLogField(key string) bool {
	normalized := strings.ToLower(strings.TrimSpace(key))
	normalized = strings.NewReplacer("-", "", "_", "", " ", "").Replace(normalized)
	_, ok := credentialLogFields[normalized]
	return ok
}

// RedactLogValue returns a deep copy of a request or response payload with every
// credential removed: a value under a credential parameter name is replaced
// outright, and every other string is passed through the same signed URL
// redaction as the error path. Service debug logging hands its payload to a
// human readable log, and a service or gateway that echoes the request must not
// be able to print the access key, signature or security token there.
func RedactLogValue(value interface{}) interface{} {
	return redactLogValue(value, false)
}

func redactLogValue(value interface{}, credential bool) interface{} {
	switch typed := value.(type) {
	case string:
		if credential {
			return redactedLogPlaceholder
		}
		return redactSignedURLs(typed)
	case map[string]interface{}:
		out := make(map[string]interface{}, len(typed))
		for key, item := range typed {
			// A credential name applies to the whole value below it, whatever its
			// shape, so a nested object cannot leak the credential either.
			out[key] = redactLogValue(item, credential || isCredentialLogField(key))
		}
		return out
	case map[string]*string:
		out := make(map[string]*string, len(typed))
		for key, item := range typed {
			if item == nil {
				out[key] = nil
				continue
			}
			if credential || isCredentialLogField(key) {
				placeholder := redactedLogPlaceholder
				out[key] = &placeholder
				continue
			}
			sanitized := redactSignedURLs(*item)
			out[key] = &sanitized
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(typed))
		for index, item := range typed {
			// A credential name applies to the whole value below it, whatever its
			// shape, so a list of signatures cannot leak through the list branch.
			out[index] = redactLogValue(item, credential)
		}
		return out
	default:
		return value
	}
}

// sanitizeRpcError strips signed URLs and structured credentials from transport
// errors while preserving the underlying error type, chain and business code.
func sanitizeRpcError(err error) error {
	if err == nil {
		return nil
	}
	if sdkErr, ok := err.(*tea.SDKError); ok {
		// The SDK error caches its first rendered text, so copying the struct would
		// keep an already rendered message with the original credentials. A fresh
		// error is built from the exported fields only, which leaves the cache empty
		// and makes Error() render the redacted fields.
		sanitized := &tea.SDKError{
			Code:        copyStringPointer(sdkErr.Code),
			StatusCode:  copyIntPointer(sdkErr.StatusCode),
			Stack:       copyStringPointer(sdkErr.Stack),
			Description: copyStringPointer(sdkErr.Description),
		}
		if sdkErr.Message != nil {
			message := redactSignedURLs(*sdkErr.Message)
			sanitized.Message = &message
		}
		if sdkErr.Data != nil {
			data := redactSerializedPayload(*sdkErr.Data)
			sanitized.Data = &data
		}
		if sdkErr.AccessDeniedDetail != nil {
			sanitized.AccessDeniedDetail = redactLogValue(sdkErr.AccessDeniedDetail, false).(map[string]interface{})
		}
		return sanitized
	}
	sanitized := redactSignedURLs(err.Error())
	if sanitized == err.Error() {
		return err
	}
	return &redactedError{cause: err, message: sanitized}
}

func copyStringPointer(value *string) *string {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func copyIntPointer(value *int) *int {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

// redactSerializedPayload redacts a payload that is already serialised (the SDK
// error Data field is a JSON document). When the text is not decodable it falls
// back to the textual URL and credential redaction, so an unexpected shape is
// never passed through unfiltered.
func redactSerializedPayload(data string) string {
	var decoded interface{}
	if err := json.Unmarshal([]byte(data), &decoded); err != nil {
		return redactSignedURLs(data)
	}
	encoded, err := json.Marshal(redactLogValue(decoded, false))
	if err != nil {
		return redactSignedURLs(data)
	}
	return string(encoded)
}

// rpcTransportTimeouts maps one operation budget to the tea transport
// timeouts. The dial keeps its own cap so a stalled connect cannot consume the
// whole allowance, while the response header wait may use the whole remaining
// budget: the real deadline is enforced by the request context and the client
// timeout, so a fast dial must never shrink the header window to a fraction of
// the remaining budget.
func rpcTransportTimeouts(budget time.Duration) (connect, read time.Duration) {
	if budget <= 0 {
		// Without a deadline the transport keeps its defaults; the header wait
		// must not collapse to a sub-millisecond window.
		return 0, 0
	}
	connect = budget
	if connect > 10*time.Second {
		connect = 10 * time.Second
	}
	if connect < time.Millisecond {
		connect = time.Millisecond
	}
	read = budget
	if read < time.Millisecond {
		read = time.Millisecond
	}
	return connect, read
}

// decodeRpcResponse reads and validates a JSON object response. It closes the
// response body and never panics on an empty or non-object payload: such a
// payload is reported as ErrUnreadableResponse so the caller can reconcile.
func decodeRpcResponse(response *tea.Response) (map[string]interface{}, error) {
	return decodeRpcResponseWithEmptyBody(response, false)
}

func decodeRpcResponseWithEmptyBody(response *tea.Response, allowEmpty bool) (map[string]interface{}, error) {
	return decodeRpcResponseWithNumberAndEmptyBody(response, false, allowEmpty)
}

func decodeRpcResponseWithNumberAndEmptyBody(response *tea.Response, useNumber bool, allowEmpty bool) (map[string]interface{}, error) {
	if response == nil || response.Body == nil {
		return nil, fmt.Errorf("%w: empty response", ErrUnreadableResponse)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 32<<20))
	if err != nil {
		return nil, undecodableRpcResponseError(response, err)
	}
	status := tea.IntValue(response.StatusCode)
	if len(bytes.TrimSpace(body)) == 0 {
		if allowEmpty && status >= 200 && status < 300 {
			return map[string]interface{}{"_headers": response.Headers}, nil
		}
		return nil, undecodableRpcResponseError(response, fmt.Errorf("empty body"))
	}
	var decoded interface{}
	if useNumber {
		decoder := json.NewDecoder(bytes.NewReader(body))
		decoder.UseNumber()
		if err := decoder.Decode(&decoded); err != nil {
			return nil, undecodableRpcResponseError(response, err)
		}
		if trailing := bytes.TrimSpace(body[decoder.InputOffset():]); len(trailing) > 0 {
			return nil, undecodableRpcResponseError(response, fmt.Errorf("unexpected trailing JSON payload"))
		}
	} else if err := json.Unmarshal(body, &decoded); err != nil {
		return nil, undecodableRpcResponseError(response, err)
	}
	if decoded == nil && allowEmpty && status >= 200 && status < 300 {
		return map[string]interface{}{"_headers": response.Headers}, nil
	}
	result, ok := decoded.(map[string]interface{})
	if !ok {
		return nil, undecodableRpcResponseError(response, fmt.Errorf("unexpected JSON payload of type %T instead of a JSON object", decoded))
	}
	result["_headers"] = response.Headers
	// The signed request is never followed across a redirect (see
	// contextHTTPClient), so a 3xx answer is a non success receipt: the addressed
	// endpoint did not perform the action. It is reported as an explicit
	// rejection even when its body decodes, because treating it as a success
	// would adopt a binding this request never applied.
	if status >= 300 && status < 400 {
		return nil, fmt.Errorf("%w: status %d: a signed rpc request is not followed across a redirect", ErrRpcRejectedResponse, status)
	}
	if tea.BoolValue(util.Is4xx(response.StatusCode)) || tea.BoolValue(util.Is5xx(response.StatusCode)) {
		// The service or an intermediary may echo the signed request inside the
		// response body, including as independent credential fields or headers.
		// The payload is redacted structurally before it becomes part of the SDK
		// error, so the diagnostic can never carry the access key, the signature
		// or the security token. The business code stays intact: callers classify
		// the failure by it.
		payload := redactLogValue(result, false)
		return nil, tea.NewSDKError(map[string]interface{}{
			"code":       rpcBusinessString(result["Code"], result["code"]),
			"statusCode": status,
			"message":    "code: " + tea.ToString(status) + ", " + rpcBusinessString(result["Message"], result["message"]) + " request id: " + rpcBusinessString(result["RequestId"], result["requestId"]),
			"data":       payload,
			"_headers":   response.Headers,
		})
	}
	payload := redactLogValue(result, false).(map[string]interface{})
	for _, key := range []string{"Code", "code"} {
		if value, ok := payload[key].(float64); ok {
			payload[key] = json.Number(fmt.Sprint(value))
		}
	}
	switch value := payload["StatusCode"].(type) {
	case float64:
		payload["StatusCode"] = tea.Int(int(value))
	case *int:
	default:
		payload["StatusCode"] = tea.Int(status)
	}
	return result, formatError(payload, nil)
}

// rpcBusinessString returns a decoded JSON string field, or an empty string when
// the response did not carry a usable one. The tea helpers stringify a missing
// value as "<nil>", which must not be mistaken for a business code, a message or
// a request id by the callers that classify the error.
func rpcBusinessString(values ...interface{}) string {
	for _, value := range values {
		if text, ok := value.(string); ok {
			return strings.TrimSpace(text)
		}
	}
	return ""
}

// undecodableRpcResponseError classifies a response whose body could not be
// read or decoded. A 3xx status is an explicit rejection because a signed
// request is never followed, and a 4xx status is an explicit rejection because
// the service refused the request; in both cases the outcome is known. HTTP 408
// is the exception: the request may already have executed before the response
// was lost, so it keeps its status as an unknown outcome (like 2xx/5xx) so the
// request is neither reported as a definite rejection nor stripped of the 408
// classification that opt-in retry policies and write recovery logic use.
//
// A bare status is never mapped to a business "NotFound" code, 404 included. An
// HTML gateway page or a proxy response can carry a 404 without addressing the
// requested entity at all, and callers that treat it as a missing resource would
// drop live state or report a successful destroy. Only a decodable SLB business
// error can prove that the entity is gone.
func undecodableRpcResponseError(response *tea.Response, cause error) error {
	status := 0
	if response != nil {
		status = tea.IntValue(response.StatusCode)
	}
	if status >= 300 && status < 400 {
		// The signed request is never followed, so an unreadable redirect is still
		// a non success receipt and not an unknown outcome.
		return fmt.Errorf("%w: status %d: a signed rpc request is not followed across a redirect: %v", ErrRpcRejectedResponse, status, sanitizeRpcError(cause))
	}
	if status == http.StatusRequestTimeout {
		return &UnreadableResponseError{
			StatusCode: status,
			Cause:      fmt.Errorf("%w: status %d: %v", ErrUnreadableResponse, status, sanitizeRpcError(cause)),
		}
	}
	if status >= 400 && status < 500 {
		return fmt.Errorf("%w: status %d: %v", ErrRpcRejectedResponse, status, sanitizeRpcError(cause))
	}
	return &UnreadableResponseError{
		StatusCode: status,
		Cause:      fmt.Errorf("%w: status %d: %v", ErrUnreadableResponse, status, sanitizeRpcError(cause)),
	}
}

// rpcRequestWithContext mirrors the tea-rpc request construction (query
// flattening, signing and error decoding) but executes the request through a
// context aware HTTP client.
func (client *AliyunClient) rpcRequestWithContext(ctx context.Context, method string, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
	return client.rpcRequestWithContextNumber(ctx, method, apiProductCode, apiVersion, apiName, query, body, false, "")
}

// rpcRequestWithContextNumber is rpcRequestWithContext with two extra knobs:
// useNumber preserves JSON numbers as json.Number instead of float64, and
// endpointOverride routes this one request to a product-specific endpoint,
// exactly like the endpoint argument of RpcPostWithEndpoint.
func (client *AliyunClient) rpcRequestWithContextNumber(ctx context.Context, method string, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, useNumber bool, endpointOverride string) (map[string]interface{}, error) {
	result, _, err := client.rpcRequestWithContextNumberStatus(ctx, method, apiProductCode, apiVersion, apiName, query, body, useNumber, endpointOverride, false)
	return result, err
}

func (client *AliyunClient) rpcRequestWithContextNumberStatus(ctx context.Context, method string, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, useNumber bool, endpointOverride string, allowEmptyCreated bool) (map[string]interface{}, int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrRpcRequestNotSent, err)
	}
	signProduct := apiProductCode
	apiProductCode = strings.ToLower(ConvertKebabToSnake(apiProductCode))
	endpointProduct := apiProductCode
	endpoint := endpointOverride
	var err error
	if endpoint == "" {
		endpoint, err = client.loadApiEndpointWithContext(ctx, endpointProduct)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil, 0, fmt.Errorf("%w: %w", ErrRpcRequestNotSent, err)
			}
			return nil, 0, err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrRpcRequestNotSent, err)
	}
	request := tea.NewRequest()
	request.Protocol = util.DefaultString(client.teaSdkConfig.Protocol, tea.String("HTTPS"))
	request.Method = tea.String(method)
	request.Pathname = tea.String("/")
	if err := validateRpcEndpointURL(tea.StringValue(request.Protocol), endpoint); err != nil {
		return nil, 0, err
	}
	if client.useV4ForProduct(apiProductCode) {
		err = client.signContextRPCV4(signProduct, endpoint, apiVersion, apiName, request, query, body)
	} else {
		err = client.signContextRPCV1(apiProductCode, endpoint, apiVersion, apiName, request, query, body)
	}
	if err != nil {
		return nil, 0, err
	}
	// Keep signed credentials out of SDK debug logs and preserve cancellation.
	response, err := executeSignedRpcRequestWithTimeouts(
		ctx,
		request,
		time.Duration(client.config.ClientConnectTimeout)*time.Millisecond,
		time.Duration(client.config.ClientReadTimeout)*time.Millisecond,
	)
	if err != nil {
		return nil, 0, sanitizeRpcError(err)
	}
	statusCode := tea.IntValue(response.StatusCode)
	result, err := decodeRpcResponseWithNumberAndEmptyBody(response, useNumber, endpointProduct == "foasconsole" || (allowEmptyCreated && statusCode == http.StatusCreated))
	if err != nil {
		return nil, statusCode, sanitizeRpcError(err)
	}
	return result, statusCode, sanitizeRpcError(formatContextRpcError(redactLogValue(result, false).(map[string]interface{})))
}

func (client *AliyunClient) signContextRPCV1(apiProductCode, endpoint, apiVersion, apiName string, request *tea.Request, query, body map[string]interface{}) error {
	sdkConfig := client.teaSdkConfig
	sdkConfig.SetEndpoint(endpoint)
	credential, err := client.config.Credential.GetCredential()
	if err != nil || credential == nil {
		return fmt.Errorf("get credential failed. Error: %#v", err)
	}
	sdkConfig.SetAccessKeyId(*credential.AccessKeyId)
	sdkConfig.SetAccessKeySecret(*credential.AccessKeySecret)
	sdkConfig.SetSecurityToken(*credential.SecurityToken)
	conn, err := rpc.NewClient(&sdkConfig)
	if err != nil {
		return fmt.Errorf("unable to initialize the %s api client: %#v", apiProductCode, err)
	}
	request.Query, err = rpcutil.FlattenParams(tea.ToMap(map[string]interface{}{
		"Action":         tea.StringValue(tea.String(apiName)),
		"Format":         "json",
		"Timestamp":      tea.StringValue(rpcutil.GetTimestamp()),
		"Version":        tea.StringValue(tea.String(apiVersion)),
		"SignatureNonce": tea.StringValue(util.GetNonce()),
	}, query))
	if err != nil {
		return err
	}
	if !tea.BoolValue(util.IsUnset(conn.SourceIp)) {
		request.Query["SourceIp"] = conn.SourceIp
	}
	if !tea.BoolValue(util.IsUnset(conn.SecureTransport)) {
		request.Query["SecureTransport"] = conn.SecureTransport
	}
	request.Headers = map[string]*string{
		"host":          conn.Endpoint,
		"x-acs-version": tea.String(apiVersion),
		"x-acs-action":  tea.String(apiName),
		"user-agent":    conn.GetUserAgent(),
	}
	if !tea.BoolValue(util.IsUnset(body)) {
		bodyParams, flattenErr := rpcutil.FlattenParams(body)
		if flattenErr != nil {
			return flattenErr
		}
		request.Body = tea.ToReader(util.ToFormString(util.AnyifyMapValue(bodyParams)))
		request.Headers["content-type"] = tea.String("application/x-www-form-urlencoded")
	}

	accessKeyId, err := conn.GetAccessKeyId()
	if err != nil {
		return err
	}
	accessKeySecret, err := conn.GetAccessKeySecret()
	if err != nil {
		return err
	}
	securityToken, err := conn.GetSecurityToken()
	if err != nil {
		return err
	}
	if !tea.BoolValue(util.Empty(securityToken)) {
		request.Query["SecurityToken"] = securityToken
	}
	request.Query["SignatureMethod"] = tea.String("HMAC-SHA1")
	request.Query["SignatureVersion"] = tea.String("1.0")
	request.Query["AccessKeyId"] = accessKeyId
	bodyParams, err := rpcutil.FlattenParams(body)
	if err != nil {
		return err
	}
	request.Query["Signature"] = rpcutil.GetSignatureV1(tea.Merge(request.Query, bodyParams), request.Method, accessKeySecret)

	return nil
}

// executeSignedRpcRequest sends an already signed RPC request through a context
// aware transport. The operation deadline bounds the whole round trip through
// the request context and the client timeout, while the dial and response
// header waits are derived from the same remaining budget.
func executeSignedRpcRequest(ctx context.Context, request *tea.Request) (*tea.Response, error) {
	return executeSignedRpcRequestWithTimeouts(ctx, request, 0, 0)
}

func executeSignedRpcRequestWithTimeouts(ctx context.Context, request *tea.Request, connectTimeout time.Duration, readTimeout time.Duration) (*tea.Response, error) {
	budget := time.Duration(0)
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining > 0 {
			budget = remaining
		} else {
			budget = time.Millisecond
		}
	}
	connectBudget, readBudget := rpcTransportTimeouts(budget)
	if connectTimeout > 0 && (connectBudget == 0 || connectTimeout < connectBudget) {
		connectBudget = connectTimeout
	}
	if readTimeout > 0 && (readBudget == 0 || readTimeout < readBudget) {
		readBudget = readTimeout
	}
	clientBudget := budget
	if readTimeout > 0 && (clientBudget == 0 || readTimeout < clientBudget) {
		clientBudget = readTimeout
	}

	httpRequest, err := http.NewRequestWithContext(ctx, tea.StringValue(request.Method), signedRpcRequestURL(request), request.Body)
	if err != nil {
		// The url.Error returned by http.NewRequest carries the signed query, so
		// it is sanitized before it can reach a diagnostic.
		return nil, sanitizeRpcError(err)
	}
	for key, value := range request.Headers {
		if value == nil || key == "content-length" {
			continue
		}
		if key == "host" {
			httpRequest.Host = *value
			continue
		}
		httpRequest.Header.Set(key, *value)
	}

	// The signed RPC query carries the access key, the signature and the security
	// token, and the standard library's HTTP/2 client decodes frames through its
	// own verbose logger, which a debug build prints for the request stream. An
	// empty, non-nil TLSNextProto map keeps this transport on HTTP/1.1, whose
	// request path is never logged; signing, headers, body, cancellation and the
	// deadline budgets below are unaffected.
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: connectBudget, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   connectBudget,
		ResponseHeaderTimeout: readBudget,
		TLSNextProto:          map[string]func(string, *tls.Conn) http.RoundTripper{},
	}
	response, err := (contextHTTPClient{ctx: ctx, budget: clientBudget}).Call(httpRequest, transport)
	if err != nil {
		return nil, err
	}
	headers := make(map[string]*string, len(response.Header))
	for key, values := range response.Header {
		if len(values) > 0 {
			headers[strings.ToLower(key)] = tea.String(values[0])
		}
	}
	return &tea.Response{
		Body:          response.Body,
		StatusCode:    tea.Int(response.StatusCode),
		StatusMessage: tea.String(response.Status),
		Headers:       headers,
	}, nil
}

// signedRpcRequestURL rebuilds the request URL tea would have used, including
// the signed query. It is only consumed by the transport and never logged.
func signedRpcRequestURL(request *tea.Request) string {
	protocol := strings.ToLower(tea.StringValue(request.Protocol))
	if protocol == "" {
		protocol = "http"
	}
	domain := tea.StringValue(request.Headers["host"])
	if request.Port != nil {
		domain = fmt.Sprintf("%s:%d", domain, tea.IntValue(request.Port))
	}
	raw := fmt.Sprintf("%s://%s%s", protocol, domain, tea.StringValue(request.Pathname))
	query := url.Values{}
	for key, value := range request.Query {
		query.Add(key, tea.StringValue(value))
	}
	if encoded := query.Encode(); encoded != "" {
		if strings.Contains(raw, "?") {
			raw = fmt.Sprintf("%s&%s", raw, encoded)
		} else {
			raw = fmt.Sprintf("%s?%s", raw, encoded)
		}
	}
	return raw
}

// RpcGet invoking RPC API request with GET method
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	apiName - API Name
//	query - API parameters in query
//	body - API parameters in body
func (client *AliyunClient) RpcGet(apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
	return client.rpcRequest("GET", apiProductCode, apiVersion, apiName, query, body, true, "")
}

// RpcGetWithContext invokes an RPC GET request with the caller's lifecycle context.
func (client *AliyunClient) RpcGetWithContext(ctx context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
	return client.rpcRequestWithContext(ctx, "GET", apiProductCode, apiVersion, apiName, query, body)
}

// RpcGetWithContextUseNumber invokes an RPC GET request with the caller's lifecycle context,
// preserving JSON numbers as json.Number instead of converting them to float64. Callers must
// handle json.Number explicitly. A nil context is rejected instead of being replaced with a
// background context, so this entry never sends a request without a caller lifecycle.
func (client *AliyunClient) RpcGetWithContextUseNumber(ctx context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: nil context", ErrRpcRequestNotSent)
	}
	return client.rpcRequestWithContextNumber(ctx, "GET", apiProductCode, apiVersion, apiName, query, body, true, "")
}

// RpcGetNoRetry invokes an RPC API request with GET method and SDK auto-retry disabled,
// leaving retry classification and budgeting to the caller (e.g. helper.RetryWithPolicy).
func (client *AliyunClient) RpcGetNoRetry(apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
	return client.rpcRequest("GET", apiProductCode, apiVersion, apiName, query, body, false, "")
}

func sdkAutoRetry(enabled bool) bool {
	return enabled && !helper.Server5xxRetriesSuppressed()
}

func (client *AliyunClient) rpcRequest(method string, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, autoRetry bool, endpoint string) (map[string]interface{}, error) {
	return client.rpcRequestWithTimeouts(method, apiProductCode, apiVersion, apiName, query, body, autoRetry, endpoint)
}

// rpcRequestWithTimeouts runs one RPC attempt through the legacy SDK entry point.
func (client *AliyunClient) rpcRequestWithTimeouts(method string, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, autoRetry bool, endpoint string) (map[string]interface{}, error) {
	var err error
	if endpoint == "" {
		endpoint, err = client.loadApiEndpoint(strings.ToLower(ConvertKebabToSnake(apiProductCode)))
		if err != nil {
			return nil, err
		}
	}
	if client.useV4ForProduct(apiProductCode) {
		return client.rpcV4(context.Background(), apiProductCode, endpoint, method, apiVersion, apiName, query, body, sdkAutoRetry(autoRetry))
	}
	sdkConfig := client.teaSdkConfig
	sdkConfig.SetEndpoint(endpoint)
	credential, err := client.config.Credential.GetCredential()
	if err != nil || credential == nil {
		return nil, fmt.Errorf("get credential failed. Error: %#v", err)
	}
	sdkConfig.SetAccessKeyId(*credential.AccessKeyId)
	sdkConfig.SetAccessKeySecret(*credential.AccessKeySecret)
	sdkConfig.SetSecurityToken(*credential.SecurityToken)
	conn, err := rpc.NewClient(&sdkConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the %s api client: %#v", apiProductCode, err)
	}
	// The same endpoint guard as the context aware path: a malformed endpoint must
	// fail before the SDK builds and debug logs the signed request URL.
	protocol := tea.StringValue(conn.Protocol)
	if protocol == "" {
		protocol = "http"
	}
	if err := validateRpcEndpointURL(protocol, endpoint); err != nil {
		return nil, err
	}
	runtime := &util.RuntimeOptions{}
	runtime.SetAutoretry(sdkAutoRetry(autoRetry))
	response, err := conn.DoRequest(tea.String(apiName), nil, tea.String(method), tea.String(apiVersion), tea.String("AK"), query, body, runtime)
	// This shared path returns the SDK error unchanged. Sanitizing its text would
	// have to replace the concrete *errors.ServerError / *errors.ClientError with a
	// wrapper, and the provider classifies those errors by type (errs.NotFoundError,
	// helper.NeedRetry), so a wrapper would silently disable not-found and retry
	// handling across every legacy RPC caller. The credential-free error boundary of
	// this change is the context aware transport used by the SLB attachment.
	return response, formatError(response, err)
}

// RoaPost invoking ROA API request with POST method
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	pathName - Request path name
//	query - API parameters in query
//	headers - API parameters in headers
//	body - API parameters in body
//	autoRetry - whether to auto retry while the runtime has a 5xx error
func (client *AliyunClient) RoaPost(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
	return client.roaRequest("POST", apiProductCode, apiVersion, "", pathName, query, headers, body, autoRetry)
}

// RoaPut invoking ROA API request with PUT method
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	pathName - Request path name
//	query - API parameters in query
//	headers - API parameters in headers
//	body - API parameters in body
//	autoRetry - whether to auto retry while the runtime has a 5xx error
func (client *AliyunClient) RoaPut(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
	return client.roaRequest("PUT", apiProductCode, apiVersion, "", pathName, query, headers, body, autoRetry)
}

// RoaGet invoking ROA API request with GET method
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	pathName - Request path name
//	query - API parameters in query
//	headers - API parameters in headers
//	body - API parameters in body
func (client *AliyunClient) RoaGet(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
	return client.roaRequest("GET", apiProductCode, apiVersion, "", pathName, query, headers, body, true)
}

// RoaGetNoRetry invokes a ROA API request with GET method and SDK auto-retry disabled,
// leaving retry classification and budgeting to the caller (e.g. helper.RetryWithPolicy).
func (client *AliyunClient) RoaGetNoRetry(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
	return client.roaRequest("GET", apiProductCode, apiVersion, "", pathName, query, headers, body, false)
}

// RoaDelete invoking ROA API request with DELETE method
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	pathName - Request path name
//	query - API parameters in query
//	headers - API parameters in headers
//	body - API parameters in body
//	autoRetry - whether to auto retry while the runtime has a 5xx error
func (client *AliyunClient) RoaDelete(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
	return client.roaRequest("DELETE", apiProductCode, apiVersion, "", pathName, query, headers, body, autoRetry)
}

// RoaPatch invoking ROA API request with PATCH method
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	pathName - Request path name
//	query - API parameters in query
//	headers - API parameters in headers
//	body - API parameters in body
//	autoRetry - whether to auto retry while the runtime has a 5xx error
func (client *AliyunClient) RoaPatch(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
	return client.roaRequest("PATCH", apiProductCode, apiVersion, "", pathName, query, headers, body, autoRetry)
}

// RoaPostWithApiName invoking ROA API request with POST method
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	apiName - Request path name
//	pathName - Request path name
//	query - API parameters in query
//	headers - API parameters in headers
//	body - API parameters in body
//	autoRetry - whether to auto retry while the runtime has a 5xx error
func (client *AliyunClient) RoaPostWithApiName(apiProductCode string, apiVersion string, apiName string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
	return client.roaRequest("POST", apiProductCode, apiVersion, apiName, pathName, query, headers, body, autoRetry)
}

// RoaPutWithApiName invoking ROA API request with PUT method
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	apiName - Request path name
//	pathName - Request path name
//	query - API parameters in query
//	headers - API parameters in headers
//	body - API parameters in body
//	autoRetry - whether to auto retry while the runtime has a 5xx error
func (client *AliyunClient) RoaPutWithApiName(apiProductCode string, apiVersion string, apiName string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
	return client.roaRequest("PUT", apiProductCode, apiVersion, apiName, pathName, query, headers, body, autoRetry)
}

// RoaGetWithApiName invoking ROA API request with GET method
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	apiName - Request path name
//	pathName - Request path name
//	query - API parameters in query
//	headers - API parameters in headers
//	body - API parameters in body
func (client *AliyunClient) RoaGetWithApiName(apiProductCode string, apiVersion string, apiName string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
	return client.roaRequest("GET", apiProductCode, apiVersion, apiName, pathName, query, headers, body, true)
}

// RoaGetWithApiNameNoRetry invokes a ROA API request with GET method, explicit action name,
// and SDK auto-retry disabled, leaving retry classification and budgeting to the caller.
func (client *AliyunClient) RoaGetWithApiNameNoRetry(apiProductCode string, apiVersion string, apiName string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
	return client.roaRequest("GET", apiProductCode, apiVersion, apiName, pathName, query, headers, body, false)
}

// RoaDeleteWithApiName invoking ROA API request with DELETE method
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	apiName - Request path name
//	pathName - Request path name
//	query - API parameters in query
//	headers - API parameters in headers
//	body - API parameters in body
//	autoRetry - whether to auto retry while the runtime has a 5xx error
func (client *AliyunClient) RoaDeleteWithApiName(apiProductCode string, apiVersion string, apiName string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
	return client.roaRequest("DELETE", apiProductCode, apiVersion, apiName, pathName, query, headers, body, autoRetry)
}

// RoaPatchWithApiName invoking ROA API request with PATCH method
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	apiName - Request path name
//	pathName - Request path name
//	query - API parameters in query
//	headers - API parameters in headers
//	body - API parameters in body
//	autoRetry - whether to auto retry while the runtime has a 5xx error
func (client *AliyunClient) RoaPatchWithApiName(apiProductCode string, apiVersion string, apiName string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
	return client.roaRequest("PATCH", apiProductCode, apiVersion, apiName, pathName, query, headers, body, autoRetry)
}

func (client *AliyunClient) roaRequest(method string, apiProductCode string, apiVersion string, apiName string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
	if client.useV4ForProduct(apiProductCode) {
		endpoint, err := client.loadApiEndpoint(strings.ToLower(ConvertKebabToSnake(apiProductCode)))
		if err != nil {
			return nil, err
		}
		params := &openapi.Params{Style: tea.String("ROA"), Method: tea.String(method), Version: tea.String(apiVersion),
			Action: tea.String(apiName), Pathname: tea.String(pathName), ReqBodyType: tea.String("json")}
		return client.commonV4(context.Background(), apiProductCode, endpoint, params, &openapi.OpenApiRequest{Query: query, Headers: headers, Body: body}, sdkAutoRetry(autoRetry))
	}
	runtime := &util.RuntimeOptions{}
	runtime.SetAutoretry(sdkAutoRetry(autoRetry))
	return client.roaRequestWithRuntime(method, apiProductCode, apiVersion, apiName, pathName, query, headers, body, runtime)
}

// RoaWithContext performs one ROA request whose HTTP exchange is bound to ctx:
// cancelling the operation or reaching its deadline aborts the request that is
// already on the wire, not only the next attempt. tea-roa v1.3.4 signs a
// request but executes it through a context-free transport, so this method
// builds the same signed request and executes it through the context-aware
// transport of the same SDK version. The signature follows sign_version: a
// product selected for v4 signs with the shared provider-level ACS4 gateway,
// exactly as the sibling roaRequest V4 path does, so one provider instance
// never mixes V1 and V4 signatures for the same product. Callers receive the
// parsed body map, and a 2xx body is classified with the same error-envelope
// helper as the sibling ROA path, so the caller's retry and unknown-outcome
// classification is unchanged.
// parameters:
//
//	ctx - operation context; cancellation and deadline abort the HTTP exchange
//	method - HTTP method
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiVersion - API version
//	pathName - Request path name
//	query - API parameters in query
//	headers - API parameters in headers
//	body - API parameters in body
func (client *AliyunClient) RoaWithContext(ctx context.Context, method string, apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
	apiProductCode = strings.ToLower(ConvertKebabToSnake(apiProductCode))
	endpoint, err := client.loadApiEndpointWithContext(ctx, apiProductCode)
	if err != nil {
		// Endpoint resolution happens before the target request is built, so a
		// failure here (including a context cancellation during discovery) is a
		// preflight failure that cannot have sent the request.
		return nil, newRoaPreflightError(err)
	}
	credential, err := client.config.Credential.GetCredential()
	if err != nil || credential == nil {
		return nil, newRoaPreflightError(fmt.Errorf("get credential failed. Error: %#v", err))
	}

	signed := tea.NewRequest()
	if protocol := strings.ToLower(client.config.Protocol); protocol != "" {
		signed.Protocol = tea.String(protocol)
	}
	signed.Method = tea.String(method)
	signed.Pathname = tea.String(pathName)
	if client.useV4ForProduct(apiProductCode) {
		if err := client.signRoaContextV4(apiProductCode, apiVersion, endpoint, signed, query, headers, body); err != nil {
			return nil, err
		}
	} else {
		signed.Headers = tea.Merge(map[string]*string{
			"date":                    util.GetDateUTCString(),
			"host":                    tea.String(endpoint),
			"accept":                  tea.String("application/json"),
			"x-acs-signature-nonce":   util.GetNonce(),
			"x-acs-signature-method":  tea.String("HMAC-SHA1"),
			"x-acs-signature-version": tea.String("1.0"),
			"x-acs-version":           tea.String(apiVersion),
			"user-agent":              util.GetUserAgent(tea.String(client.config.UserAgent())),
		}, headers)
		if client.config.SourceIp != "" {
			signed.Headers["x-acs-source-ip"] = tea.String(client.config.SourceIp)
		}
		if client.config.SecureTransport != "" {
			signed.Headers["x-acs-secure-transport"] = tea.String(client.config.SecureTransport)
		}
		if body != nil {
			signed.Body = tea.ToReader(util.ToJSONString(body))
			signed.Headers["content-type"] = tea.String("application/json; charset=utf-8")
		}
		if query != nil {
			signed.Query = query
		}
		if tea.StringValue(credential.SecurityToken) != "" {
			signed.Headers["x-acs-accesskey-id"] = credential.AccessKeyId
			signed.Headers["x-acs-security-token"] = credential.SecurityToken
		}
		stringToSign := roautil.GetStringToSign(signed)
		signed.Headers["authorization"] = tea.String("acs " + tea.StringValue(credential.AccessKeyId) + ":" + tea.StringValue(roautil.GetSignature(stringToSign, credential.AccessKeySecret)))
	}
	sensitiveHeaders := map[string]*string{}
	for _, key := range []string{"authorization", "x-acs-accesskey-id", "x-acs-security-token"} {
		if value, ok := signed.Headers[key]; ok {
			sensitiveHeaders[key] = value
			delete(signed.Headers, key)
		}
	}

	request := &dara.Request{
		Protocol: signed.Protocol,
		Method:   signed.Method,
		Pathname: signed.Pathname,
		Headers:  signed.Headers,
		Query:    signed.Query,
		Body:     signed.Body,
	}
	// The configured timeouts stay in force; the operation deadline and the
	// cancellation are carried by ctx, so a request is never cut short by a
	// budget the operation did not ask for.
	contextHTTPClient := &roaContextHTTPClient{
		headers: sensitiveHeaders,
		timeout: time.Duration(client.config.ClientReadTimeout+client.config.ClientConnectTimeout) * time.Millisecond,
	}
	runtimeOptions := map[string]interface{}{
		"readTimeout":    client.config.ClientReadTimeout,
		"connectTimeout": client.config.ClientConnectTimeout,
		"maxIdleConns":   500,
		"httpClient":     contextHTTPClient,
	}
	useProxy, proxyURL, noProxyHost, proxyErr := client.resolveTeaProxy(endpoint)
	if proxyErr != nil {
		return nil, newRoaPreflightError(proxyErr)
	}
	if useProxy {
		parsedProxy, parseErr := url.Parse(proxyURL)
		if parseErr != nil {
			return nil, newRoaPreflightError(parseErr)
		}
		if parsedProxy.User != nil {
			proxyWithCredentials := *parsedProxy
			contextHTTPClient.proxyURL = &proxyWithCredentials
			parsedProxy.User = nil
			proxyURL = parsedProxy.String()
		}
	}
	switch {
	case useProxy && strings.EqualFold(client.config.Protocol, "HTTPS"):
		runtimeOptions["httpsProxy"] = proxyURL
	case useProxy:
		runtimeOptions["httpProxy"] = proxyURL
	case noProxyHost != "":
		runtimeOptions["noProxy"] = noProxyHost
	}

	response, err := dara.DoRequestWithCtx(ctx, request, dara.NewRuntimeObject(runtimeOptions))
	if err != nil {
		var transportErr *RoaTransportError
		if errors.As(err, &transportErr) {
			return nil, err
		}
		return nil, &RoaRequestConfigError{Err: err}
	}
	if response.Body != nil {
		defer response.Body.Close()
	}

	if tea.IntValue(response.StatusCode) == http.StatusNoContent {
		return map[string]interface{}{"headers": response.Headers}, nil
	}
	result, err := util.ReadAsJSON(response.Body)
	if err != nil {
		// A body that cannot be decoded leaves the server-side result unknown;
		// the response status travels with the typed error so an explicit 4xx
		// rejection is still distinguishable from an ambiguous accepted write.
		return nil, &RoaResponseDecodeError{StatusCode: tea.IntValue(response.StatusCode), Err: err}
	}
	if tea.IntValue(response.StatusCode) < http.StatusOK || tea.IntValue(response.StatusCode) >= http.StatusMultipleChoices {
		// An empty or non-object error body is legal: classify it as a plain
		// service rejection instead of panicking on a type assertion.
		payload, _ := result.(map[string]interface{})
		if payload == nil {
			payload = map[string]interface{}{}
		}
		payload["_headers"] = response.Headers
		return nil, tea.NewSDKError(map[string]interface{}{
			"code":       roaFirstNonEmpty(payload["Code"], payload["code"]),
			"statusCode": tea.IntValue(response.StatusCode),
			"message": "code: " + tea.ToString(tea.IntValue(response.StatusCode)) + ", " +
				roaFirstNonEmpty(payload["Message"], payload["message"]) + " request id: " +
				roaFirstNonEmpty(payload["RequestId"], payload["requestId"]),
			"data": payload,
		})
	}
	// Keep the return contract of roaRequestWithRuntime: callers receive the
	// parsed body map, not the raw tea response wrapper.
	parsed, _ := result.(map[string]interface{})
	if parsed == nil {
		parsed = map[string]interface{}{}
	}
	if statusCode, ok := parsed["StatusCode"]; ok {
		// ReadAsJSON produces json.Number, while formatError accepts *int.
		switch value := statusCode.(type) {
		case json.Number:
			parsedStatusCode, parseErr := strconv.Atoi(value.String())
			if parseErr != nil {
				delete(parsed, "StatusCode")
			} else {
				parsed["StatusCode"] = tea.Int(parsedStatusCode)
			}
		case *int:
		default:
			delete(parsed, "StatusCode")
		}
	}
	// A 2xx body carrying a non-success envelope (Code/Success) is a service
	// error, exactly as the sibling ROA helper classifies it.
	if err := formatError(parsed, nil); err != nil {
		return nil, err
	}
	return parsed, nil
}

// signRoaContextV4 signs the context-aware ROA request with the shared
// provider-level ACS4-HMAC-SHA256 gateway when sign_version selects v4 for the
// product, the same signer the sibling roaRequest V4 path and the MNS/FC V4
// transports use. The business headers, query and JSON body of the call are
// handed to the gateway unchanged; it returns the signed header set (host,
// x-acs-date, x-acs-content-sha256, authorization, credential headers) that is
// written back onto signed so the executor below sends, classifies and logs
// the request exactly as the V1 branch does.
func (client *AliyunClient) signRoaContextV4(apiProductCode, apiVersion string, endpoint string, signed *tea.Request, query, headers map[string]*string, body interface{}) error {
	if client.config.RegionId == "" {
		return &RoaRequestConfigError{Err: fmt.Errorf("sign_version.default = v4 requires a signing region")}
	}
	signedHeaders := tea.Merge(map[string]*string{
		"accept":        tea.String("application/json"),
		"x-acs-version": tea.String(apiVersion),
	}, headers)
	if client.config.SourceIp != "" {
		signedHeaders["x-acs-source-ip"] = tea.String(client.config.SourceIp)
	}
	if client.config.SecureTransport != "" {
		signedHeaders["x-acs-secure-transport"] = tea.String(client.config.SecureTransport)
	}
	signedQuery := query
	if signedQuery == nil {
		signedQuery = map[string]*string{}
	}
	request := &spi.InterceptorContextRequest{
		ProductId:   tea.String(apiProductCode),
		Version:     tea.String(apiVersion),
		Credential:  client.config.Credential,
		AuthType:    tea.String("AK"),
		UserAgent:   tea.String(client.config.UserAgent()),
		Pathname:    signed.Pathname,
		Method:      signed.Method,
		Query:       signedQuery,
		Headers:     signedHeaders,
		ReqBodyType: tea.String("byte"),
	}
	if body != nil {
		// The exact JSON bytes on the wire are the payload the gateway digests
		// into x-acs-content-sha256, so one serialization feeds both.
		jsonBody := util.ToJSONString(body)
		request.Body = []byte(tea.StringValue(jsonBody))
		signed.Body = tea.ToReader(jsonBody)
		signedHeaders["content-type"] = tea.String("application/json; charset=utf-8")
	}
	gateway, err := pop.NewClient()
	if err != nil {
		return &RoaRequestConfigError{Err: err}
	}
	if err := gateway.ModifyRequest(&spi.InterceptorContext{Request: request, Configuration: &spi.InterceptorContextConfiguration{
		RegionId: tea.String(client.config.RegionId), Endpoint: tea.String(endpoint),
	}}, nil); err != nil {
		return &RoaRequestConfigError{Err: err}
	}
	signed.Headers = request.Headers
	signed.Query = request.Query
	return nil
}

// roaContextHTTPClient injects credentials after dara has logged the request headers.
type roaContextHTTPClient struct {
	headers  map[string]*string
	timeout  time.Duration
	proxyURL *url.URL
}

func (c *roaContextHTTPClient) Call(request *http.Request, transport *http.Transport) (*http.Response, error) {
	if c.proxyURL != nil {
		transport.Proxy = func(*http.Request) (*url.URL, error) {
			return c.proxyURL, nil
		}
	}
	for key, value := range c.headers {
		if value != nil {
			request.Header[key] = []string{*value}
		}
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   c.timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, &RoaTransportError{Err: err}
	}
	return response, nil
}

// RoaTransportError marks a failure after the HTTP request was sent.
type RoaTransportError struct{ Err error }

func (e *RoaTransportError) Error() string { return fmt.Sprintf("ROA transport failed: %v", e.Err) }
func (e *RoaTransportError) Unwrap() error { return e.Err }

// RoaPreflightError marks a failure while preparing a ROA request, before any
// HTTP exchange was attempted: endpoint resolution, credential lookup or proxy
// setup. Unlike RoaRequestConfigError, which callers also
// use to carry a context error from an in-flight exchange aborted after the
// request was sent, this type always proves the target request was not sent.
type RoaPreflightError struct{ Err error }

func (e *RoaPreflightError) Error() string {
	return fmt.Sprintf("ROA request preflight failed: %v", e.Err)
}
func (e *RoaPreflightError) Unwrap() error { return e.Err }

// newRoaPreflightError wraps a preflight failure in RoaPreflightError without
// double-wrapping an error that already carries the type.
func newRoaPreflightError(err error) error {
	if err == nil {
		return nil
	}
	var preflightErr *RoaPreflightError
	if errors.As(err, &preflightErr) {
		return err
	}
	return &RoaPreflightError{Err: err}
}

// RoaRequestConfigError marks a failure before any HTTP request was sent.
type RoaRequestConfigError struct{ Err error }

func (e *RoaRequestConfigError) Error() string {
	return fmt.Sprintf("ROA request configuration failed: %v", e.Err)
}
func (e *RoaRequestConfigError) Unwrap() error { return e.Err }

// RoaResponseDecodeError marks a response that arrived but could not be decoded.
// StatusCode is the HTTP status of that response when it is known.
type RoaResponseDecodeError struct {
	StatusCode int
	Err        error
}

func (e *RoaResponseDecodeError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("ROA response decode failed (status %d): %v", e.StatusCode, e.Err)
	}
	return fmt.Sprintf("ROA response decode failed: %v", e.Err)
}
func (e *RoaResponseDecodeError) Unwrap() error { return e.Err }

// HTTPStatusCode exposes the HTTP status of the undecodable response so retry
// classification uses the status, not the response body encoding.
func (e *RoaResponseDecodeError) HTTPStatusCode() int { return e.StatusCode }

// roaFirstNonEmpty returns the first value that renders as a non-empty string.
func roaFirstNonEmpty(values ...interface{}) string {
	for _, value := range values {
		if value == nil {
			continue
		}
		if rendered := tea.ToString(value); rendered != "" {
			return rendered
		}
	}
	return ""
}

func (client *AliyunClient) roaRequestWithRuntime(method string, apiProductCode string, apiVersion string, apiName string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, runtime *util.RuntimeOptions) (map[string]interface{}, error) {
	endpoint, err := client.loadApiEndpoint(strings.ToLower(ConvertKebabToSnake(apiProductCode)))
	if err != nil {
		return nil, err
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
	var response map[string]interface{}
	if apiName != "" {
		response, err = conn.DoRequestWithAction(tea.String(apiName), tea.String(apiVersion), nil, tea.String(method), tea.String("AK"), tea.String(pathName), query, headers, body, runtime)
	} else {
		response, err = conn.DoRequest(tea.String(apiVersion), nil, tea.String(method), tea.String("AK"), tea.String(pathName), query, headers, body, runtime)
	}
	if respBody, isExist := response["body"]; isExist && respBody != nil {
		response = respBody.(map[string]interface{})
	}
	return response, formatError(response, err)
}

func normalizeOssOpenAPIResponse(response map[string]interface{}) (map[string]interface{}, error) {
	if response == nil {
		return nil, nil
	}
	normalized := make(map[string]interface{})
	if err := dara.Convert(response, &normalized); err != nil {
		return nil, err
	}
	return normalized, nil
}

// Do invoking API request with SDK v2
// parameters:
//
//	apiProductCode: API Product code, its value equals to the gateway code of the API
//	apiParams - API params
//	query - API parameters in query
//	body - API parameters in body
//	headers - API parameters in headers
//	hostMap - API parameters in hostMap
//	autoRetry - whether to auto retry while the runtime has a 5xx error
func (client *AliyunClient) Do(apiProductCode string, apiParams *openapi.Params, query map[string]*string, body interface{}, headers map[string]*string, hostMap map[string]*string, autoRetry bool) (map[string]interface{}, error) {
	return client.do(nil, apiProductCode, apiParams, query, body, headers, hostMap, autoRetry)
}

// DoWithContext invokes an OpenAPI (SDK v2) request whose HTTP exchange is
// bound to ctx: cancelling the operation or reaching its deadline aborts the
// request already on the wire. Signing and the SLS gateway SPI are assembled
// exactly as in Do.
func (client *AliyunClient) DoWithContext(ctx context.Context, apiProductCode string, apiParams *openapi.Params, query map[string]*string, body interface{}, headers map[string]*string, hostMap map[string]*string) (map[string]interface{}, error) {
	return client.do(ctx, apiProductCode, apiParams, query, body, headers, hostMap, false)
}

func (client *AliyunClient) do(ctx context.Context, apiProductCode string, apiParams *openapi.Params, query map[string]*string, body interface{}, headers map[string]*string, hostMap map[string]*string, autoRetry bool) (map[string]interface{}, error) {
	var err error
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	signingProduct := apiProductCode
	apiProductCode = strings.ToLower(ConvertKebabToSnake(apiProductCode))
	var endpoint string
	if ctx != nil {
		endpoint, err = client.loadApiEndpointWithContext(ctx, apiProductCode)
	} else {
		endpoint, err = client.loadApiEndpoint(apiProductCode)
	}
	if err != nil {
		return nil, err
	}

	sdkConfig := client.teaRoaOpenapiConfig
	if apiParams.Style != nil && *apiParams.Style == "RPC" {
		sdkConfig = client.teaRpcOpenapiConfig
	}
	if apiProductCode == "sls" {
		sdkConfig = openapi.Config{
			ConnectTimeout: tea.Int(client.config.ClientConnectTimeout),
			ReadTimeout:    tea.Int(client.config.ClientReadTimeout),
		}
		if client.useV4ForProduct("sls") {
			sdkConfig.SetRegionId(client.config.RegionId)
		}
	}
	if apiParams.Protocol == nil || *apiParams.Protocol == "" {
		apiParams.Protocol = tea.String(client.config.Protocol)
	}
	sdkConfig.SetEndpoint(endpoint)
	credential, err := client.config.Credential.GetCredential()
	if err != nil || credential == nil {
		return nil, fmt.Errorf("get credential failed. Error: %#v", err)
	}
	sdkConfig.SetAccessKeyId(*credential.AccessKeyId)
	sdkConfig.SetAccessKeySecret(*credential.AccessKeySecret)
	sdkConfig.SetSecurityToken(*credential.SecurityToken)
	sdkConfig.SetUserAgent(client.config.UserAgent())
	openapiClient, err := openapi.NewClient(&sdkConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize the %s api client: %#v", apiProductCode, err)
	}
	if apiProductCode == "oss" {
		openapiClient.Spi, err = ossclient.NewClient()
		if err != nil {
			return nil, fmt.Errorf("unable to initialize the %s api client: %#v", apiProductCode, err)
		}
		// SignVersion
		applyOpenapiSignVersion(openapiClient, client.config.SignVersion, "oss")
	}
	if apiProductCode == "sls" {
		openapiClient.Spi, err = gatewayclient.NewClient()
		if err != nil {
			return nil, fmt.Errorf("unable to initialize the %s api client: %#v", apiProductCode, err)
		}
		openapiClient.Protocol = tea.String(client.config.Protocol)
		// SignVersion
		applyOpenapiSignVersion(openapiClient, client.config.SignVersion, "sls")
	}
	if apiProductCode != "oss" && apiProductCode != "sls" && client.defaultV4() {
		if err := client.configureV4(openapiClient, signingProduct); err != nil {
			return nil, err
		}
	}
	if ctx != nil {
		openapiClient.HttpClient = contextDaraHTTPClient{ctx: ctx, logSLSRequest: apiProductCode == "sls" && logs.DebugOn()}
	}
	var response map[string]interface{}
	runtime := &utilV2.RuntimeOptions{}
	runtime.SetAutoretry(sdkAutoRetry(autoRetry))
	if apiParams.Style != nil && *apiParams.Style == "RPC" {
		response, err = openapiClient.CallApi(apiParams, &openapi.OpenApiRequest{Query: query, Body: body, Headers: headers, HostMap: hostMap}, runtime)
	} else {
		response, err = openapiClient.Execute(apiParams, &openapi.OpenApiRequest{Query: query, Body: body, Headers: headers, HostMap: hostMap}, runtime)
	}
	if apiProductCode == "oss" && response != nil {
		// Normalizing only reshapes the response map, so it must not assign to err:
		// doing so overwrites an API error reported by the call above with its own nil
		// and silently turns a failed request into a successful one with empty data.
		normalized, normalizeErr := normalizeOssOpenAPIResponse(response)
		if normalizeErr != nil {
			return nil, normalizeErr
		}
		response = normalized
	}
	if respBody, isExist := response["body"]; isExist && respBody != nil {
		if v, ok := respBody.(map[string]interface{}); ok {
			response = v
		}
	}
	return response, formatError(response, err)
}

// A product setting overrides the provider-instance default.
func applyOpenapiSignVersion(openapiClient *openapi.Client, signVersion *sync.Map, apiProductCode string) {
	if openapiClient == nil || signVersion == nil {
		return
	}
	if s := effectiveSignVersion(signVersion, apiProductCode); s != "" {
		openapiClient.SignatureVersion = tea.String(s)
	}
}

// WithLogClient sets the signing region before applying the SLS auth version.
func applyLogClientSignVersion(c *sls.Client, signVersion *sync.Map, apiProductCode string) {
	if c == nil || signVersion == nil {
		return
	}
	if s := effectiveSignVersion(signVersion, apiProductCode); s != "" {
		c.AuthVersion = sls.AuthVersionType(s)
	}
}

// formatContextRpcError normalizes numeric business codes only for the context
// transport whose JSON decoder produces float64 values. Legacy RPC/ROA callers
// retain their existing numeric-code behavior.
func formatContextRpcError(response map[string]interface{}) error {
	normalized := response
	copied := false
	for _, key := range []string{"Code", "code"} {
		value, ok := response[key]
		if !ok {
			continue
		}
		code, ok := contextRpcNumericCode(value)
		if !ok {
			continue
		}
		if !copied {
			normalized = make(map[string]interface{}, len(response))
			for k, v := range response {
				normalized[k] = v
			}
			copied = true
		}
		normalized[key] = code
	}
	return formatError(normalized, nil)
}

func contextRpcNumericCode(value interface{}) (string, bool) {
	switch v := value.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) {
			return "", false
		}
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case float32:
		f := float64(v)
		if math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) {
			return "", false
		}
		return strconv.FormatFloat(f, 'f', -1, 32), true
	default:
		return "", false
	}
}

func formatError(response map[string]interface{}, err error) error {
	if err != nil {
		return err
	}
	code, ok1 := response["Code"]
	if !ok1 {
		code, ok1 = response["code"]
	}
	// There is a design in some product api that the response has code with a map type, like FC
	if ok1 && !(isString(code) || isInteger(code)) {
		return err
	}
	// There is a design in some product api that the request is success but its message is empty and the code is 0 or other string
	// like ENS, eflo, apig and so on.
	if ok1 && (strings.ToLower(fmt.Sprint(code)) == "success" ||
		strings.ToLower(fmt.Sprint(code)) == "ok" ||
		fmt.Sprint(code) == "200" ||
		fmt.Sprint(code) == "0") {
		return err
	}
	success, ok2 := response["Success"]
	if !ok2 {
		success, ok2 = response["success"]
	}
	if ok2 && fmt.Sprint(success) == "true" {
		return err
	}
	message, ok3 := response["Message"]
	if !ok3 {
		message, ok3 = response["message"]
	}
	if ok3 && (message == nil || fmt.Sprint(message) == "") {
		return err
	}
	if ok1 || ok2 {
		statusCode := 200
		if v, ok := response["StatusCode"]; ok {
			if parsed, parsedOK := formatErrorStatusCode(v); parsedOK {
				statusCode = parsed
			}
		}
		return tea.NewSDKError(map[string]interface{}{
			"statusCode": statusCode,
			"code":       tea.ToString(code),
			"message":    tea.ToString(message),
			"data":       response,
		})
	}
	return err
}

// formatErrorStatusCode accepts SDK pointers and values decoded from a raw JSON body.
func formatErrorStatusCode(value interface{}) (int, bool) {
	switch typed := value.(type) {
	case *int:
		if typed == nil {
			return 0, false
		}
		return *typed, true
	case int:
		return typed, true
	case int64:
		if int64(int(typed)) != typed {
			return 0, false
		}
		return int(typed), true
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) || typed != math.Trunc(typed) || float64(int(typed)) != typed {
			return 0, false
		}
		return int(typed), true
	case float32:
		converted := float64(typed)
		if math.IsNaN(converted) || math.IsInf(converted, 0) || converted != math.Trunc(converted) || float64(int(typed)) != converted {
			return 0, false
		}
		return int(typed), true
	case json.Number:
		parsed, err := typed.Int64()
		if err != nil || int64(int(parsed)) != parsed {
			return 0, false
		}
		return int(parsed), true
	case string:
		parsed, err := strconv.Atoi(typed)
		if err != nil {
			return 0, false
		}
		return parsed, true
	}
	return 0, false
}

type ossCredentials struct {
	client *AliyunClient
}

func (defCre *ossCredentials) GetAccessKeyID() string {
	value, _, _ := defCre.client.config.GetRefreshCredential()
	return value
}

func (defCre *ossCredentials) GetAccessKeySecret() string {
	_, value, _ := defCre.client.config.GetRefreshCredential()
	return value
}

func (defCre *ossCredentials) GetSecurityToken() string {
	_, _, value := defCre.client.config.GetRefreshCredential()
	return value
}

type ossCredentialsProvider struct {
	client *AliyunClient
}

func (defBuild *ossCredentialsProvider) GetCredentials() oss.Credentials {
	return &ossCredentials{client: defBuild.client}
}

type ossV2CredentialsProvider struct {
	client *AliyunClient
}

func (p *ossV2CredentialsProvider) GetCredentials(_ context.Context) (ossv2cred.Credentials, error) {
	ak, sk, token, err := p.client.config.GetRefreshCredentialWithError()
	if err != nil {
		return ossv2cred.Credentials{}, err
	}
	return ossv2cred.Credentials{
		AccessKeyID:     ak,
		AccessKeySecret: sk,
		SecurityToken:   token,
	}, nil
}

func (client *AliyunClient) GetRetryTimeout(defaultTimeout time.Duration) time.Duration {

	// Without config there is no global override.
	if client.config == nil {
		return defaultTimeout
	}

	maxRetryTimeout := client.config.MaxRetryTimeout
	if maxRetryTimeout != 0 {
		return time.Duration(maxRetryTimeout) * time.Second
	}

	return defaultTimeout
}
