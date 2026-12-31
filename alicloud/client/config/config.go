package config

import (
	"context"
	stderrors "errors"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	sts20150401 "github.com/alibabacloud-go/sts-20150401/v2/client"
	roa "github.com/alibabacloud-go/tea-roa/client"
	rpc "github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/auth"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/auth/credentials"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	credential "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/features"
)

var securityCredURL = "http://100.100.100.200/latest/meta-data/ram/security-credentials/"

// Config of aliyun
type Config struct {
	AccessKey            string
	SecretKey            string
	EcsRoleName          string
	Region               Region
	RegionId             string
	SecurityToken        string
	OtsInstanceName      string
	AccountId            string
	AccountType          string
	Protocol             string
	ClientReadTimeout    int
	ClientConnectTimeout int
	SourceIp             string
	SecureTransport      string
	MaxRetryTimeout      int
	Credential           credential.Credential

	RamRoleArn               string
	RamRoleSessionName       string
	RamRolePolicy            string
	RamRoleExternalId        string
	RamRoleSessionExpiration int
	AssumeRoleWithOidc       *AssumeRoleWithOidc
	// AssumeRoleChain carries the assume_role hops after the first one, in
	// declaration order. The first hop keeps using the RamRole* fields above
	// for backward compatibility; each chained hop is resolved against the
	// credentials produced by the previous hop.
	AssumeRoleChain       []AssumeRole
	Endpoints             *sync.Map
	SignVersion           *sync.Map
	RKvstoreEndpoint      string
	EcsEndpoint           string
	RdsEndpoint           string
	SlbEndpoint           string
	VpcEndpoint           string
	CenEndpoint           string
	EssEndpoint           string
	OssEndpoint           string
	OnsEndpoint           string
	AlikafkaEndpoint      string
	DnsEndpoint           string
	RamEndpoint           string
	CsEndpoint            string
	CrEndpoint            string
	CdnEndpoint           string
	KmsEndpoint           string
	OtsEndpoint           string
	OtsOpenapiEndpoint    string
	CmsEndpoint           string
	PvtzEndpoint          string
	StsEndpoint           string
	LogEndpoint           string
	DrdsEndpoint          string
	DdsEndpoint           string
	GpdbEnpoint           string
	KVStoreEndpoint       string
	PolarDBEndpoint       string
	FcEndpoint            string
	ApigatewayEndpoint    string
	DatahubEndpoint       string
	MnsEndpoint           string
	LocationEndpoint      string
	ElasticsearchEndpoint string
	NasEndpoint           string
	BssOpenApiEndpoint    string
	DdoscooEndpoint       string
	DdosbgpEndpoint       string
	SagEndpoint           string
	EmrEndpoint           string
	CasEndpoint           string
	MarketEndpoint        string
	HBaseEndpoint         string
	AdbEndpoint           string
	MaxComputeEndpoint    string

	edasEndpoint                string
	SkipRegionValidation        bool
	ConfigurationSource         string
	TerraformTraceId            string
	TerraformVersion            string
	CbnEndpoint                 string
	DmsEnterpriseEndpoint       string
	WafOpenapiEndpoint          string
	ResourcemanagerEndpoint     string
	BssopenapiEndpoint          string
	AlidnsEndpoint              string
	CassandraEndpoint           string
	EciEndpoint                 string
	OosEndpoint                 string
	DcdnEndpoint                string
	ActiontrailEndpoint         string
	ConfigEndpoint              string
	FnfEndpoint                 string
	RosEndpoint                 string
	PrivatelinkEndpoint         string
	MaxcomputeEndpoint          string
	ResourcesharingEndpoint     string
	GaEndpoint                  string
	HitsdbEndpoint              string
	BrainIndustrialEndpoint     string
	EipanycastEndpoint          string
	ImsEndpoint                 string
	QuotasEndpoint              string
	SgwEndpoint                 string
	ScdnEndpoint                string
	DmEndpoint                  string
	EventbridgeEndpoint         string
	OnsproxyEndpoint            string
	CdsEndpoint                 string
	HbrEndpoint                 string
	ArmsEndpoint                string
	CloudfwEndpoint             string
	ServerlessEndpoint          string
	AlbEndpoint                 string
	RedisaEndpoint              string
	GwsecdEndpoint              string
	CloudphoneEndpoint          string
	DataworkspublicEndpoint     string
	HcsSgwEndpoint              string
	CddcEndpoint                string
	MscopensubscriptionEndpoint string
	SddpEndpoint                string
	BastionhostEndpoint         string
	SasEndpoint                 string
	AlidfsEndpoint              string
	EhpcEndpoint                string
	EnsEndpoint                 string
	IotEndpoint                 string
	ImmEndpoint                 string
	ClickhouseEndpoint          string
	SelectDBEndpoint            string
	DtsEndpoint                 string
	DgEndpoint                  string
	CloudssoEndpoint            string
	WafEndpoint                 string
	SwasEndpoint                string
	VsEndpoint                  string
	QuickbiEndpoint             string
	VodEndpoint                 string
	OpensearchEndpoint          string
	GdsEndpoint                 string
	DbfsEndpoint                string
	DevopsrdcEndpoint           string
	EaisEndpoint                string
	CloudauthEndpoint           string
	ImpEndpoint                 string
	MhubEndpoint                string
	ServicemeshEndpoint         string
	AcrEndpoint                 string
	EdsuserEndpoint             string
	GpdbEndpoint                string
	GaplusEndpoint              string
	DdosbasicEndpoint           string
	SmartagEndpoint             string
	TagEndpoint                 string
	EdasEndpoint                string
	EdasschedulerxEndpoint      string
	EhsEndpoint                 string
	DysmsEndpoint               string
	CbsEndpoint                 string
	NlbEndpoint                 string
	VpcpeerEndpoint             string
	EbsEndpoint                 string
	DmsenterpriseEndpoint       string
	BpStudioEndpoint            string
	DasEndpoint                 string
	CloudfirewallEndpoint       string
	SrvcatalogEndpoint          string
	VpcPeerEndpoint             string
	EfloEndpoint                string
	OceanbaseEndpoint           string
	BeebotEndpoint              string
	ComputeNestEndpoint         string

	// Features carries the provider's behaviour toggles. See the features package.
	Features features.Features
}

type AssumeRoleWithOidc struct {
	RoleARN         string
	DurationSeconds int
	Policy          string
	RoleSessionName string
	OIDCProviderArn string
	OIDCTokenFile   string
	OIDCToken       string
}

// AssumeRole is one ordered role-assumption hop declared by an assume_role
// provider block. Hops after the first are resolved sequentially: each hop
// assumes its role with the session credentials of the previous hop, so the
// provider ends up with the credentials of the last hop.
type AssumeRole struct {
	RoleArn           string
	SessionName       string
	Policy            string
	ExternalId        string
	SessionExpiration int
}

func (c *Config) Prepare(validRegions []Region) (teaSdkConfig rpc.Config, teaRoaSdkConfig roa.Config, teaRpcOpenapiConfig openapi.Config, teaRoaOpenapiConfig openapi.Config, err error) {
	if !c.SkipRegionValidation {
		err = c.loadAndValidate(validRegions)
		if err != nil {
			return
		}
	}
	loadLocalEndpoint = hasLocalEndpoint()
	if hasLocalEndpoint() {
		if err = c.loadEndpointFromLocal(); err != nil {
			return
		}
	}
	teaSdkConfig, err = c.getTeaDslSdkConfig(true)
	if err != nil {
		return
	}
	teaRoaSdkConfig, err = c.getTeaRoaDslSdkConfig(true)
	if err != nil {
		return
	}
	teaRpcOpenapiConfig, err = c.getTeaRpcOpenapiConfig(true)
	if err != nil {
		return
	}
	teaRoaOpenapiConfig, err = c.getTeaRoaOpenapiConfig(true)
	if err != nil {
		return
	}
	return
}

func (c *Config) PrepareTeaROAConfig() (roa.Config, error) {
	return c.getTeaRoaDslSdkConfig(true)
}

func (c *Config) loadAndValidate(validRegions []Region) error {
	err := c.validateRegion(validRegions)
	if err != nil {
		return err
	}

	return nil
}

func (c *Config) validateRegion(validRegions []Region) error {

	for _, valid := range validRegions {
		if c.Region == valid {
			return nil
		}
	}

	return fmt.Errorf("Invalid Alibaba Cloud region: %s. "+
		"You can skip checking this region by setting provider parameter 'skip_region_validation'.", c.RegionId)
}

// synchronizedCredential serializes access to credentials-go providers that keep mutable session state without internal locking.
type synchronizedCredential struct {
	credential credential.Credential
	mu         sync.Mutex
}

func (c *synchronizedCredential) GetAccessKeyId() (*string, error) {
	model, err := c.GetCredential()
	if err != nil {
		return nil, err
	}
	if model == nil {
		return nil, stderrors.New("credential provider returned a nil credential model")
	}
	return model.AccessKeyId, nil
}

func (c *synchronizedCredential) GetAccessKeySecret() (*string, error) {
	model, err := c.GetCredential()
	if err != nil {
		return nil, err
	}
	if model == nil {
		return nil, stderrors.New("credential provider returned a nil credential model")
	}
	return model.AccessKeySecret, nil
}

func (c *synchronizedCredential) GetSecurityToken() (*string, error) {
	model, err := c.GetCredential()
	if err != nil {
		return nil, err
	}
	if model == nil {
		return nil, stderrors.New("credential provider returned a nil credential model")
	}
	return model.SecurityToken, nil
}

func (c *synchronizedCredential) GetBearerToken() *string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.credential.GetBearerToken()
}

func (c *synchronizedCredential) GetType() *string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.credential.GetType()
}

func (c *synchronizedCredential) GetCredential() (*credential.CredentialModel, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.credential.GetCredential()
}

// SynchronizeCredential makes every subsequent Config and direct Credential access share one synchronization boundary.
func (c *Config) SynchronizeCredential() {
	if c.Credential == nil {
		return
	}
	if _, ok := c.Credential.(*synchronizedCredential); ok {
		return
	}
	c.Credential = &synchronizedCredential{credential: c.Credential}
}

func (c *Config) lockedCredential() (credential.Credential, func()) {
	if synchronized, ok := c.Credential.(*synchronizedCredential); ok {
		synchronized.mu.Lock()
		return synchronized.credential, synchronized.mu.Unlock
	}
	return c.Credential, func() {}
}

// CredentialWithFallback returns the current credential model. Chain refresh
// errors are returned to the caller so it can fail instead of reusing a stale
// session; other credential errors keep the historical behavior (log and
// return nil so the caller falls back to the static config fields).
func (c *Config) CredentialWithFallback() (*credential.CredentialModel, error) {
	credential, unlock := c.lockedCredential()
	defer unlock()
	credentialModel, err := credential.GetCredential()
	if err != nil {
		if len(c.AssumeRoleChain) > 0 {
			return nil, err
		}
		log.Printf("[WARN] get credential failed. Error: %#v", err)
		return nil, nil
	}
	return credentialModel, nil
}

// failedCredentialsProvider carries a chain refresh error into the SDK
// credential plumbing: auth.ToCredentialsProvider accepts it, and every
// request fails with the original error (which names the failing hop's
// role_arn) instead of reusing an expired session.
type failedCredentialsProvider struct {
	err error
}

func (p failedCredentialsProvider) GetCredentials() (*credentials.Credentials, error) {
	return nil, p.err
}

func (p failedCredentialsProvider) GetProviderName() string {
	return "assume_role_chain_failed"
}

func (c *Config) AuthCredential(stsSupported bool) auth.Credential {
	credential, unlock := c.lockedCredential()
	defer unlock()
	credentialModel, err := credential.GetCredential()
	if err != nil {
		if len(c.AssumeRoleChain) > 0 {
			return failedCredentialsProvider{err: err}
		}
	} else if credentialModel != nil {
		c.AccessKey, c.SecretKey, c.SecurityToken = *credentialModel.AccessKeyId, *credentialModel.AccessKeySecret, *credentialModel.SecurityToken
	}
	if c.AccessKey != "" && c.SecretKey != "" {
		if stsSupported && c.SecurityToken != "" {
			return credentials.NewStsTokenCredential(c.AccessKey, c.SecretKey, c.SecurityToken)
		}
		if c.RamRoleArn != "" {
			log.Printf("[INFO] Assume RAM Role specified in provider block assume_role { ... }")
			if c.RamRoleExternalId != "" {
				return credentials.NewRamRoleArnWithPolicyAndExternalIdCredential(
					c.AccessKey, c.SecretKey, c.RamRoleArn,
					c.RamRoleSessionName, c.RamRolePolicy, c.RamRoleExternalId, c.RamRoleSessionExpiration)
			}
			return credentials.NewRamRoleArnWithPolicyCredential(
				c.AccessKey, c.SecretKey, c.RamRoleArn,
				c.RamRoleSessionName, c.RamRolePolicy, c.RamRoleSessionExpiration)
		}
		return credentials.NewAccessKeyCredential(c.AccessKey, c.SecretKey)
	}
	if c.EcsRoleName != "" {
		return credentials.NewEcsRamRoleCredential(c.EcsRoleName)
	}

	return credentials.NewAccessKeyCredential(c.AccessKey, c.SecretKey)
}

func (c *Config) setAuthByAssumeRole() (err error) {
	if c.AccessKey == "" || c.RamRoleArn == "" {
		if len(c.AssumeRoleChain) > 0 {
			return fmt.Errorf("chained assume_role blocks require the first assume_role block to resolve a non-empty role_arn and a long-lived access_key, but got an empty access_key or role_arn: the %d chained hop(s) would be silently ignored and Terraform would run with the base credentials", len(c.AssumeRoleChain))
		}
		return
	}
	for i, hop := range c.AssumeRoleChain {
		if hop.RoleArn == "" {
			return fmt.Errorf("chained assume_role block %d has an empty role_arn", i+2)
		}
		if hop.SessionExpiration < 0 {
			return fmt.Errorf("chained assume_role block %d has a negative session_expiration %d", i+2, hop.SessionExpiration)
		}
	}

	config := new(credential.Config).
		SetType("ram_role_arn").
		SetAccessKeyId(c.AccessKey).
		SetAccessKeySecret(c.SecretKey).
		SetRoleArn(c.RamRoleArn).
		SetRoleSessionName(c.RamRoleSessionName).
		SetPolicy(c.RamRolePolicy).
		SetExternalId(c.RamRoleExternalId).
		SetRoleSessionExpiration(c.RamRoleSessionExpiration)
	if c.SecurityToken != "" {
		config.SetSecurityToken(c.SecurityToken)
	}
	if c.StsEndpoint != "" {
		config.SetSTSEndpoint(c.StsEndpoint)
	}
	if c.ClientConnectTimeout != 0 {
		config.SetConnectTimeout(c.ClientConnectTimeout)
	}
	if c.ClientReadTimeout != 0 {
		config.SetTimeout(c.ClientReadTimeout)
	}
	// With chained hops, the chain credential resolves the primary hop and
	// every chained hop, both now and on later refreshes: the last hop's
	// ram_role_arn provider would otherwise retry with a one-shot snapshot of
	// the previous hop's session once that session expires, which cannot
	// recover. Refreshes therefore re-run the whole chain from the primary
	// hop's long-lived base credentials held in baseConfig.
	if len(c.AssumeRoleChain) > 0 {
		// Resolve the effective timeouts once and share them between the
		// primary hop and every chained hop, so the whole chain has a single
		// fail-fast default and there are no parallel per-hop fallbacks.
		connectTimeoutMs := c.ClientConnectTimeout
		if connectTimeoutMs == 0 {
			connectTimeoutMs = assumeRoleChainDefaultConnectTimeoutMs
		}
		readTimeoutMs := c.ClientReadTimeout
		if readTimeoutMs == 0 {
			readTimeoutMs = assumeRoleChainDefaultReadTimeoutMs
		}
		config.SetConnectTimeout(connectTimeoutMs)
		config.SetTimeout(readTimeoutMs)
		// A chain can only be re-resolved from long-lived base credentials.
		// If the base credentials are a short-lived session (from
		// ecs_role_name, assume_role_with_oidc, a shared-credentials-file
		// session or an explicit security_token), the first hop of a later
		// refresh would fail once that session expires and the chain cannot
		// recover, so reject the configuration up front instead.
		if c.SecurityToken != "" {
			return fmt.Errorf("chained assume_role blocks require long-lived base credentials: got a security token (from ecs_role_name, assume_role_with_oidc, a shared credentials file/session or a configured security_token), which cannot re-resolve the chain after it expires. Provide a static access_key/secret_key for chained assume_role blocks")
		}
		chain := &assumeRoleChainCredential{
			baseConfig:            config,
			primaryRoleArn:        c.RamRoleArn,
			baseSessionExpiration: c.RamRoleSessionExpiration,
			hops:                  c.AssumeRoleChain,
			stsEndpoint:           c.StsEndpoint,
			connectTimeout:        connectTimeoutMs,
			readTimeout:           readTimeoutMs,
		}
		finalCredential, err := chain.GetCredential()
		if err != nil {
			return err
		}
		c.Credential = chain
		c.AccessKey, c.SecretKey, c.SecurityToken = *finalCredential.AccessKeyId, *finalCredential.AccessKeySecret, *finalCredential.SecurityToken
		return nil
	}

	provider, err := credential.NewCredential(config)
	if err != nil {
		return
	}
	c.Credential = provider
	primaryCredential, err := provider.GetCredential()
	if err != nil || primaryCredential == nil {
		return errs.WrapErrorf(err, "refresh Ram Role Arn credential failed")
	}
	c.AccessKey, c.SecretKey, c.SecurityToken = *primaryCredential.AccessKeyId, *primaryCredential.AccessKeySecret, *primaryCredential.SecurityToken
	return nil
}

// assumeRoleChainRefreshMargin is the lead time before the shortest session
// in the chain expires at which the chain is re-resolved.
const assumeRoleChainRefreshMargin = 2 * time.Minute

// Chain hop HTTP timeouts used when the provider is not configured with
// ClientConnectTimeout/ClientReadTimeout: a hop resolving against a remote
// STS endpoint should fail fast instead of hanging for the SDK default.
// Values are milliseconds, matching credentials-go's
// Config.SetConnectTimeout/SetTimeout, which take ms just like
// ClientConnectTimeout/ClientReadTimeout everywhere else in this package.
const (
	assumeRoleChainDefaultConnectTimeoutMs = 10000
	assumeRoleChainDefaultReadTimeoutMs    = 10000
)

// assumeRoleChainCredential is the credential exposed for a chained
// assume_role declaration. Each hop is resolved with the session credentials
// produced by the previous hop, and because those sessions are one-shot, the
// whole chain is re-resolved from the primary hop's long-lived base
// credentials whenever the final session is close to expiry, instead of
// letting the last hop's ram_role_arn provider retry with a stale snapshot.
type assumeRoleChainCredential struct {
	mu sync.Mutex
	// baseConfig is the primary hop (the first assume_role block), built from
	// the provider's long-lived credentials.
	baseConfig *credential.Config
	// primaryRoleArn is the primary hop's role_arn, kept for error messages
	// so a first-hop failure can be traced to the failing role.
	primaryRoleArn string
	// baseSessionExpiration is the primary hop's session expiration in
	// seconds; <=0 means the credentials-go default of 3600.
	baseSessionExpiration int
	// hops are the chained hops declared after the primary one, in order.
	hops []AssumeRole

	stsEndpoint string
	// connectTimeout/readTimeout are the effective per-hop HTTP timeouts in
	// milliseconds, resolved once at construction time: the configured
	// ClientConnectTimeout/ClientReadTimeout, or the chain defaults when left
	// unset. Every hop, including the primary one in baseConfig, uses these.
	connectTimeout int
	readTimeout    int

	final     *credential.CredentialModel
	expiresAt time.Time
}

// sensitiveAssumeRoleQueryKeys are STS request query parameters whose values
// are credential material. A network failure inside credentials-go surfaces as
// a *url.Error whose URL still carries the signed AssumeRole query; the Go
// standard library strips only the URL password, so without redaction the
// AccessKeyId, Signature and any session token would leak into the final error.
var sensitiveAssumeRoleQueryKeys = []string{"accesskeyid", "accesskeysecret", "secretkey", "securitytoken", "signature"}

func redactSensitiveAssumeRoleURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		if idx := strings.Index(rawURL, "?"); idx >= 0 {
			return rawURL[:idx] + "?<redacted>"
		}
		return rawURL
	}
	query := parsed.Query()
	redacted := false
	for key := range query {
		for _, sensitive := range sensitiveAssumeRoleQueryKeys {
			if strings.EqualFold(key, sensitive) {
				query.Set(key, "<redacted>")
				redacted = true
				break
			}
		}
	}
	if redacted {
		parsed.RawQuery = query.Encode()
	}
	return parsed.String()
}

// sanitizeAssumeRoleChainError strips credential material from a hop error
// while keeping the error category and non-sensitive cause. Network errors get
// their signed URL query redacted structurally; the returned error is a plain
// new error so no unwrapping or verbose formatting can recover the original
// values. secrets are the concrete credential values known at the call site
// (base and previous-hop session material), replaced wherever they appear.
func sanitizeAssumeRoleChainError(err error, secrets ...string) error {
	if err == nil {
		return nil
	}
	var urlErr *url.Error
	if stderrors.As(err, &urlErr) {
		err = &url.Error{Op: urlErr.Op, URL: redactSensitiveAssumeRoleURL(urlErr.URL), Err: urlErr.Err}
	}
	message := err.Error()
	for _, secret := range secrets {
		if len(secret) >= 4 {
			message = strings.ReplaceAll(message, secret, "<redacted>")
		}
	}
	return stderrors.New(message)
}

// baseCredentialSecrets returns the primary hop's credential values so error
// sanitization can redact them even outside the signed-URL path.
func (c *assumeRoleChainCredential) baseCredentialSecrets() []string {
	secrets := []string{}
	for _, value := range []*string{c.baseConfig.AccessKeyId, c.baseConfig.AccessKeySecret, c.baseConfig.SecurityToken} {
		if value != nil && *value != "" {
			secrets = append(secrets, *value)
		}
	}
	return secrets
}

// GetCredential resolves the assume_role chain: the primary hop first, then
// every chained hop in declaration order with the previous hop's session
// credentials. The result is cached until shortly before the shortest
// session in the chain expires.
func (c *assumeRoleChainCredential) GetCredential() (*credential.CredentialModel, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.final != nil && time.Now().Before(c.expiresAt.Add(-assumeRoleChainRefreshMargin)) {
		return c.final, nil
	}

	primaryProvider, err := credential.NewCredential(c.baseConfig)
	if err != nil {
		return nil, errs.WrapErrorf(sanitizeAssumeRoleChainError(err, c.baseCredentialSecrets()...), "building assume_role chain credential for the primary role %q failed", c.primaryRoleArn)
	}
	current, err := primaryProvider.GetCredential()
	if err != nil || current == nil {
		return nil, errs.WrapErrorf(sanitizeAssumeRoleChainError(err, c.baseCredentialSecrets()...), "refresh assume_role chain credential for the primary role %q failed", c.primaryRoleArn)
	}
	accessKey, secretKey, securityToken := *current.AccessKeyId, *current.AccessKeySecret, *current.SecurityToken
	expiresIn := c.baseSessionExpiration
	if expiresIn <= 0 {
		expiresIn = 3600
	}

	for i, hop := range c.hops {
		hopConfig := new(credential.Config).
			SetType("ram_role_arn").
			SetAccessKeyId(accessKey).
			SetAccessKeySecret(secretKey).
			SetRoleArn(hop.RoleArn).
			SetRoleSessionName(hop.SessionName).
			SetPolicy(hop.Policy).
			SetExternalId(hop.ExternalId).
			SetRoleSessionExpiration(hop.SessionExpiration)
		if securityToken != "" {
			hopConfig.SetSecurityToken(securityToken)
		}
		if c.stsEndpoint != "" {
			hopConfig.SetSTSEndpoint(c.stsEndpoint)
		}
		// c.connectTimeout/c.readTimeout already carry the resolved effective
		// values (configured or chain default), shared with the primary hop.
		hopConfig.SetConnectTimeout(c.connectTimeout)
		hopConfig.SetTimeout(c.readTimeout)
		hopProvider, err := credential.NewCredential(hopConfig)
		if err != nil {
			return nil, errs.WrapErrorf(sanitizeAssumeRoleChainError(err, append(c.baseCredentialSecrets(), accessKey, secretKey, securityToken)...), "building assume_role chain credential for role %q failed", hop.RoleArn)
		}
		hopCredential, err := hopProvider.GetCredential()
		if err != nil || hopCredential == nil {
			return nil, errs.WrapErrorf(sanitizeAssumeRoleChainError(err, append(c.baseCredentialSecrets(), accessKey, secretKey, securityToken)...), "refresh assume_role chain credential for role %q failed", hop.RoleArn)
		}
		accessKey, secretKey, securityToken = *hopCredential.AccessKeyId, *hopCredential.AccessKeySecret, *hopCredential.SecurityToken
		if hop.SessionExpiration > 0 && hop.SessionExpiration < expiresIn {
			expiresIn = hop.SessionExpiration
		}
		log.Printf("[INFO] assume_role chain hop %d/%d resolved: (role_arn: %q, session_name: %q, session_expiration: %d)", i+1, len(c.hops), hop.RoleArn, hop.SessionName, hop.SessionExpiration)
	}

	credentialType := "ram_role_arn"
	c.final = &credential.CredentialModel{
		AccessKeyId:     &accessKey,
		AccessKeySecret: &secretKey,
		SecurityToken:   &securityToken,
		Type:            &credentialType,
	}
	// The sessions' real Expiration is not exposed by the credentials-go
	// CredentialModel, so the shortest requested DurationSeconds is used as
	// the cached validity. Clamp it to at least the refresh margin so a very
	// short expiration does not make the cache degenerate to always-stale.
	// In practice credentials-go rejects a DurationSeconds below 900 when the
	// hop credential is built, so requested validity is at least 900s; the
	// clamp is a defensive lower bound that keeps the cache usable if that
	// build-time rejection ever stops covering every short value.
	if expiresIn < int(2*assumeRoleChainRefreshMargin.Seconds()) {
		expiresIn = int(2 * assumeRoleChainRefreshMargin.Seconds())
	}
	c.expiresAt = time.Now().Add(time.Duration(expiresIn) * time.Second)
	return c.final, nil
}

// GetAccessKeyId implements the deprecated credentials-go accessor.
func (c *assumeRoleChainCredential) GetAccessKeyId() (*string, error) {
	cred, err := c.GetCredential()
	if err != nil {
		return nil, err
	}
	return cred.AccessKeyId, nil
}

// GetAccessKeySecret implements the deprecated credentials-go accessor.
func (c *assumeRoleChainCredential) GetAccessKeySecret() (*string, error) {
	cred, err := c.GetCredential()
	if err != nil {
		return nil, err
	}
	return cred.AccessKeySecret, nil
}

// GetSecurityToken implements the deprecated credentials-go accessor.
func (c *assumeRoleChainCredential) GetSecurityToken() (*string, error) {
	cred, err := c.GetCredential()
	if err != nil {
		return nil, err
	}
	return cred.SecurityToken, nil
}

// GetBearerToken is unused for assume_role chains.
func (c *assumeRoleChainCredential) GetBearerToken() *string {
	return nil
}

// GetType reports the credentials-go type of the resolved chain.
func (c *assumeRoleChainCredential) GetType() *string {
	credentialType := "ram_role_arn"
	return &credentialType
}

// setAuthCredentialByEcsRoleName aims to access meta to get sts credential
// Actually, the job should be done by sdk, but currently not all resources and products support alibaba-cloud-sdk-go,
// and their go sdk does support ecs role name.
// This method is a temporary solution and it should be removed after all go sdk support ecs role name
// The related PR: https://github.com/aliyun/terraform-provider-alicloud/pull/731
func (c *Config) setAuthCredentialByEcsRoleName() (err error) {
	if c.AccessKey != "" || c.EcsRoleName == "" {
		return
	}
	config := new(credential.Config).SetType("ecs_ram_role").SetRoleName(c.EcsRoleName)
	provider, err := credential.NewCredential(config)
	if err != nil {
		return
	}
	c.Credential = provider
	credential, err := provider.GetCredential()
	if err != nil || credential == nil {
		return errs.WrapErrorf(err, "refresh Ecs Ram Role credential failed")
	}

	c.AccessKey, c.SecretKey, c.SecurityToken = *credential.AccessKeyId, *credential.AccessKeySecret, *credential.SecurityToken
	return
}

// setAuthCredentialByOidc aims to access meta to get sts credential
// Actually, the job should be done by sdk, but currently not sdk support it, like alibaba-cloud-sdk-go.
// TODO：the provider can consider implementing all of credential type as an alternative to the SDK.
func (c *Config) setAuthCredentialByOidc(ctx context.Context) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.AccessKey != "" || c.AssumeRoleWithOidc == nil {
		return
	}
	credConfig := new(credential.Config)
	if c.AssumeRoleWithOidc.OIDCToken == "" && c.AssumeRoleWithOidc.OIDCTokenFile != "" {
		credConfig.SetType("oidc_role_arn").
			SetOIDCProviderArn(c.AssumeRoleWithOidc.OIDCProviderArn).
			SetOIDCTokenFilePath(c.AssumeRoleWithOidc.OIDCTokenFile).
			SetRoleSessionName(c.AssumeRoleWithOidc.RoleSessionName).
			SetPolicy(c.AssumeRoleWithOidc.Policy).
			SetRoleArn(c.AssumeRoleWithOidc.RoleARN).
			SetRoleSessionExpiration(c.AssumeRoleWithOidc.DurationSeconds)
		if c.StsEndpoint != "" {
			credConfig.SetSTSEndpoint(c.StsEndpoint)
		}
		if c.ClientConnectTimeout != 0 {
			credConfig.SetConnectTimeout(c.ClientConnectTimeout)
		}
		if c.ClientReadTimeout != 0 {
			credConfig.SetTimeout(c.ClientReadTimeout)
		}
	} else {
		conf := &openapi.Config{
			RegionId:  tea.String(c.RegionId),
			Endpoint:  tea.String(c.StsEndpoint),
			UserAgent: tea.String(c.getUserAgent()),
			// currently, sts endpoint only supports https
			Protocol:       tea.String("HTTPS"),
			ReadTimeout:    tea.Int(c.ClientReadTimeout),
			ConnectTimeout: tea.Int(c.ClientConnectTimeout),
			MaxIdleConns:   tea.Int(500),
		}
		query := map[string]*string{
			"AcceptLanguage": tea.String("en-US"),
		}
		if c.SourceIp != "" {
			query["SourceIp"] = tea.String(c.SourceIp)
		}
		if c.SecureTransport != "" {
			query["SecureTransport"] = tea.String(c.SecureTransport)
		}

		param := &openapi.GlobalParameters{Queries: query}
		conf.GlobalParameters = param
		stsClient, err := sts20150401.NewClient(conf)
		if err != nil {
			return errs.WrapErrorf(err, "refreshing credential failed when building sts client")
		}

		request := &sts20150401.AssumeRoleWithOIDCRequest{
			OIDCProviderArn: tea.String(c.AssumeRoleWithOidc.OIDCProviderArn),
			RoleArn:         tea.String(c.AssumeRoleWithOidc.RoleARN),
			OIDCToken:       tea.String(c.AssumeRoleWithOidc.OIDCToken),
			RoleSessionName: tea.String(c.AssumeRoleWithOidc.RoleSessionName),
		}
		if c.AssumeRoleWithOidc.Policy != "" {
			request.Policy = tea.String(c.AssumeRoleWithOidc.Policy)
		}
		if c.AssumeRoleWithOidc.DurationSeconds != 0 {
			request.DurationSeconds = tea.Int64(int64(c.AssumeRoleWithOidc.DurationSeconds))
		}
		runtime := &util.RuntimeOptions{}
		var response *sts20150401.AssumeRoleWithOIDCResponse
		maxRetries := 5
		for i := 0; i <= maxRetries; i++ {
			if err := ctx.Err(); err != nil {
				return err
			}
			response, err = stsClient.AssumeRoleWithOIDCWithOptions(request, runtime)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				if needRetry(err) && i < maxRetries {
					timer := time.NewTimer(time.Duration(i))
					select {
					case <-ctx.Done():
						timer.Stop()
						return ctx.Err()
					case <-timer.C:
					}
					continue
				}
				return errs.WrapErrorf(err, "refreshing credential failed by AssumeRoleWithOIDC")
			}
			break
		}
		credConfig.SetType("sts").
			SetAccessKeyId(*response.Body.Credentials.AccessKeyId).
			SetAccessKeySecret(*response.Body.Credentials.AccessKeySecret).
			SetSecurityToken(*response.Body.Credentials.SecurityToken)
	}
	provider, err := credential.NewCredential(credConfig)
	if err != nil {
		return
	}
	c.Credential = provider
	credential, err := provider.GetCredential()
	if err != nil || credential == nil {
		return errs.WrapErrorf(err, "refresh OIDC credential failed")
	}

	c.AccessKey, c.SecretKey, c.SecurityToken = *credential.AccessKeyId, *credential.AccessKeySecret, *credential.SecurityToken
	return
}
func needRetry(err error) bool {
	postRegex := regexp.MustCompile("^Post [\"]*https://.*")
	if postRegex.MatchString(err.Error()) {
		return true
	}

	if e, ok := err.(*errors.ClientError); ok && e.ErrorCode() == errors.TimeoutErrorCode {
		return true
	}

	throttlingRegex := regexp.MustCompile("Throttling")
	codeRegex := regexp.MustCompile("^code: 5[\\d]{2}")

	if e, ok := err.(*tea.SDKError); ok {
		if strings.Contains(*e.Message, "Client.Timeout") {
			return true
		}
		if *e.Code == "ServiceUnavailable" || *e.Code == "Rejected.Throttling" || throttlingRegex.MatchString(*e.Code) || codeRegex.MatchString(*e.Message) {
			return true
		}
	}
	return false
}

func NeedRetry(err error) bool {
	return needRetry(err)
}

func (c *Config) RefreshAuthCredential() error {
	return c.RefreshAuthCredentialContext(context.Background())
}

func (c *Config) RefreshAuthCredentialContext(ctx context.Context) error {
	for _, refresh := range []func() error{
		c.setAuthCredentialByEcsRoleName,
		func() error { return c.setAuthCredentialByOidc(ctx) },
		c.setAuthByAssumeRole,
	} {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := refresh()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (c *Config) getTeaDslSdkConfig(stsSupported bool) (config rpc.Config, err error) {
	config.SetRegionId(c.RegionId)
	config.SetUserAgent(c.getUserAgent())
	credential, err := credential.NewCredential(c.getCredentialConfig(stsSupported))
	config.SetCredential(credential).
		SetRegionId(c.RegionId).
		SetProtocol(c.Protocol).
		SetReadTimeout(c.ClientReadTimeout).
		SetConnectTimeout(c.ClientConnectTimeout).
		SetMaxIdleConns(500)
	if c.SourceIp != "" {
		config.SetSourceIp(c.SourceIp)
	}
	if c.SecureTransport != "" {
		config.SetSecureTransport(c.SecureTransport)
	}

	return
}
func (c *Config) getTeaRoaDslSdkConfig(stsSupported bool) (config roa.Config, err error) {
	config.SetRegionId(c.RegionId)
	config.SetUserAgent(c.getUserAgent())
	credential, err := credential.NewCredential(c.getCredentialConfig(stsSupported))
	config.SetCredential(credential).
		SetRegionId(c.RegionId).
		SetProtocol(c.Protocol).
		SetReadTimeout(c.ClientReadTimeout).
		SetConnectTimeout(c.ClientConnectTimeout).
		SetMaxIdleConns(500)
	if c.SourceIp != "" {
		config.SetSourceIp(c.SourceIp)
	}
	if c.SecureTransport != "" {
		config.SetSecureTransport(c.SecureTransport)
	}
	return
}
func (c *Config) getTeaRpcOpenapiConfig(stsSupported bool) (config openapi.Config, err error) {
	config.SetRegionId(c.RegionId)
	config.SetUserAgent(c.getUserAgent())
	credential, err := credential.NewCredential(c.getCredentialConfig(stsSupported))
	config.SetCredential(credential).
		SetRegionId(c.RegionId).
		SetProtocol(c.Protocol).
		SetReadTimeout(c.ClientReadTimeout).
		SetConnectTimeout(c.ClientConnectTimeout).
		SetMaxIdleConns(500)

	query := map[string]*string{
		"AcceptLanguage": tea.String("en-US"),
	}
	if c.SourceIp != "" {
		query["SourceIp"] = tea.String(c.SourceIp)
	}
	if c.SecureTransport != "" {
		query["SecureTransport"] = tea.String(c.SecureTransport)
	}

	param := &openapi.GlobalParameters{Queries: query}
	config.GlobalParameters = param
	return
}
func (c *Config) getTeaRoaOpenapiConfig(stsSupported bool) (config openapi.Config, err error) {
	config.SetRegionId(c.RegionId)
	config.SetUserAgent(c.getUserAgent())
	credential, err := credential.NewCredential(c.getCredentialConfig(stsSupported))
	config.SetCredential(credential).
		SetRegionId(c.RegionId).
		SetProtocol(c.Protocol).
		SetReadTimeout(c.ClientReadTimeout).
		SetConnectTimeout(c.ClientConnectTimeout).
		SetMaxIdleConns(500)

	header := make(map[string]*string)
	if c.SourceIp != "" {
		header["x-acs-source-ip"] = tea.String(c.SourceIp)
	}
	if c.SecureTransport != "" {
		header["x-acs-secure-transport"] = tea.String(c.SecureTransport)
	}

	param := &openapi.GlobalParameters{Headers: header}
	config.GlobalParameters = param
	return
}
func (c *Config) getCredentialConfig(stsSupported bool) *credential.Config {
	credentialType := ""
	credentialConfig := &credential.Config{}
	if c.AccessKey != "" && c.SecretKey != "" {
		credentialType = "access_key"
		credentialConfig.AccessKeyId = &c.AccessKey     // AccessKeyId
		credentialConfig.AccessKeySecret = &c.SecretKey // AccessKeySecret

		if stsSupported && c.SecurityToken != "" {
			credentialType = "sts"
			credentialConfig.SecurityToken = &c.SecurityToken // STS Token
		} else if c.RamRoleArn != "" {
			log.Printf("[INFO] Assume RAM Role specified in provider block assume_role { ... }")
			credentialType = "ram_role_arn"
			credentialConfig.RoleArn = &c.RamRoleArn
			credentialConfig.RoleSessionName = &c.RamRoleSessionName
			credentialConfig.RoleSessionExpiration = &c.RamRoleSessionExpiration
			credentialConfig.Policy = &c.RamRolePolicy
			if c.RamRoleExternalId != "" {
				credentialConfig.ExternalId = &c.RamRoleExternalId
			}
		}
	} else if c.EcsRoleName != "" {
		credentialType = "ecs_ram_role"
		credentialConfig.RoleName = &c.EcsRoleName
	}

	credentialConfig.Type = &credentialType
	return credentialConfig
}

func (c *Config) getUserAgent() string {
	return fmt.Sprintf("%s/%s %s/%s %s/%s %s/%s", Terraform, c.TerraformVersion, Provider, providerVersion, Module, c.ConfigurationSource, TerraformTraceId, c.TerraformTraceId)
}

func (c *Config) UserAgent() string {
	return c.getUserAgent()
}

func (c *Config) NeedRefreshCredential() bool {
	credential, unlock := c.lockedCredential()
	defer unlock()
	credentialModel, err := credential.GetCredential()
	if err != nil || credentialModel == nil {
		if len(c.AssumeRoleChain) > 0 && err != nil {
			// Force a rebuild so AuthCredential surfaces the chain refresh
			// error instead of reusing a client with an expired session.
			return true
		}
		return false
	}

	return !(*credentialModel.Type == "sts" || *credentialModel.Type == "access_key")
}

// GetRefreshCredentialWithError returns the current credentials and surfaces
// assume_role chain refresh errors. Non-chain credential errors keep the
// historical behavior (log and fall back to the last values).
func (c *Config) GetRefreshCredentialWithError() (string, string, string, error) {
	credential, unlock := c.lockedCredential()
	defer unlock()
	credentialModel, err := credential.GetCredential()
	if err != nil {
		if len(c.AssumeRoleChain) > 0 {
			return "", "", "", err
		}
		log.Printf("[WARN] get credential failed. Error: %#v", err)
		return c.AccessKey, c.SecretKey, c.SecurityToken, nil
	}
	if credentialModel == nil {
		if len(c.AssumeRoleChain) > 0 {
			return "", "", "", fmt.Errorf("assume_role chain credential returned no credentials")
		}
		log.Printf("[WARN] get credential returned no credentials")
		return c.AccessKey, c.SecretKey, c.SecurityToken, nil
	}

	return *credentialModel.AccessKeyId, *credentialModel.AccessKeySecret, *credentialModel.SecurityToken, nil
}

func (c *Config) GetRefreshCredential() (string, string, string) {
	accessKey, secretKey, securityToken, err := c.GetRefreshCredentialWithError()
	if err != nil {
		log.Printf("[WARN] get credential failed. Error: %#v", err)
		// For a chain, never reuse the stale session: callers that can surface
		// errors use GetRefreshCredentialWithError.
		return "", "", ""
	}
	return accessKey, secretKey, securityToken
}
