package sdkv2

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/credentials-go/credentials/providers"
	alicloudclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/features"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/mitchellh/go-homedir"
)

// Provider returns a schema.Provider for alicloud
func Provider() *schema.Provider {
	provider := &schema.Provider{
		Schema: map[string]*schema.Schema{
			"access_key": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.MultiEnvDefaultFunc([]string{"ALICLOUD_ACCESS_KEY", "ALIBABA_CLOUD_ACCESS_KEY_ID", "ALIBABACLOUD_ACCESS_KEY_ID"}, nil),
				Description: descriptions["access_key"],
			},
			"secret_key": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.MultiEnvDefaultFunc([]string{"ALICLOUD_SECRET_KEY", "ALIBABA_CLOUD_ACCESS_KEY_SECRET", "ALIBABACLOUD_ACCESS_KEY_SECRET"}, nil),
				Description: descriptions["secret_key"],
			},
			"security_token": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.MultiEnvDefaultFunc([]string{"ALICLOUD_SECURITY_TOKEN", "ALIBABA_CLOUD_SECURITY_TOKEN", "ALIBABACLOUD_SECURITY_TOKEN"}, nil),
				Description: descriptions["security_token"],
			},
			"ecs_role_name": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.MultiEnvDefaultFunc([]string{"ALICLOUD_ECS_ROLE_NAME", "ALIBABA_CLOUD_ECS_METADATA"}, nil),
				Description: descriptions["ecs_role_name"],
			},
			"region": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.MultiEnvDefaultFunc([]string{"ALICLOUD_REGION", "ALIBABA_CLOUD_REGION"}, nil),
				Description: descriptions["region"],
			},
			"ots_instance_name": {
				Type:       schema.TypeString,
				Optional:   true,
				Deprecated: "Field 'ots_instance_name' has been deprecated from provider version 1.10.0. New field 'instance_name' of resource 'alicloud_ots_table' instead.",
			},
			"log_endpoint": {
				Type:       schema.TypeString,
				Optional:   true,
				Deprecated: "Field 'log_endpoint' has been deprecated from provider version 1.28.0. New field 'log' which in nested endpoints instead.",
			},
			"mns_endpoint": {
				Type:       schema.TypeString,
				Optional:   true,
				Deprecated: "Field 'mns_endpoint' has been deprecated from provider version 1.28.0. New field 'mns' which in nested endpoints instead.",
			},
			"account_id": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.MultiEnvDefaultFunc([]string{"ALICLOUD_ACCOUNT_ID", "ALIBABA_CLOUD_ACCOUNT_ID"}, nil),
				Description: descriptions["account_id"],
			},
			"account_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Domestic", "International"}, true),
				DefaultFunc:  schema.MultiEnvDefaultFunc([]string{"ALIBABA_CLOUD_ACCOUNT_TYPE"}, nil),
			},
			"assume_role":           assumeRoleSchema(),
			"sign_version":          signVersionSchema(),
			"assume_role_with_oidc": assumeRoleWithOidcSchema(),
			"fc": {
				Type:       schema.TypeString,
				Optional:   true,
				Deprecated: "Field 'fc' has been deprecated from provider version 1.28.0. New field 'fc' which in nested endpoints instead.",
			},
			"endpoints": endpointsSchema(),
			"shared_credentials_file": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: descriptions["shared_credentials_file"],
				DefaultFunc: schema.MultiEnvDefaultFunc([]string{"ALICLOUD_SHARED_CREDENTIALS_FILE", "ALIBABA_CLOUD_CREDENTIALS_FILE"}, nil),
			},
			"profile": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: descriptions["profile"],
				DefaultFunc: schema.MultiEnvDefaultFunc([]string{"ALICLOUD_PROFILE", "ALIBABA_CLOUD_PROFILE"}, nil),
			},
			"skip_region_validation": {
				Type:        schema.TypeBool,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("ALICLOUD_SKIP_REGION_VALIDATION", false),
				Description: descriptions["skip_region_validation"],
			},
			"features": featuresSchema(),
			"configuration_source": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  descriptions["configuration_source"],
				ValidateFunc: validation.StringLenBetween(0, 1024),
				DefaultFunc:  schema.EnvDefaultFunc("TF_APPEND_USER_AGENT", ""),
			},
			"protocol": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "HTTPS",
				Description:  descriptions["protocol"],
				ValidateFunc: validation.StringInSlice([]string{"HTTP", "HTTPS"}, false),
			},
			"client_read_timeout": {
				Type:         schema.TypeInt,
				Optional:     true,
				DefaultFunc:  schema.EnvDefaultFunc("CLIENT_READ_TIMEOUT", 60000),
				ValidateFunc: validation.IntAtLeast(0),
				Description:  descriptions["client_read_timeout"],
			},
			"client_connect_timeout": {
				Type:         schema.TypeInt,
				Optional:     true,
				DefaultFunc:  schema.EnvDefaultFunc("CLIENT_CONNECT_TIMEOUT", 60000),
				ValidateFunc: validation.IntAtLeast(0),
				Description:  descriptions["client_connect_timeout"],
			},
			"source_ip": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.MultiEnvDefaultFunc([]string{"ALICLOUD_SOURCE_IP", "ALIBABA_CLOUD_SOURCE_IP"}, nil),
				Description: descriptions["source_ip"],
			},
			"security_transport": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.MultiEnvDefaultFunc([]string{"ALICLOUD_SECURITY_TRANSPORT", "ALIBABA_CLOUD_SECURITY_TRANSPORT"}, nil),
				//Deprecated:  "It has been deprecated from version 1.136.0 and using new field secure_transport instead.",
			},
			"secure_transport": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.MultiEnvDefaultFunc([]string{"ALICLOUD_SECURE_TRANSPORT", "ALIBABA_CLOUD_SECURE_TRANSPORT"}, nil),
				Description: descriptions["secure_transport"],
			},
			"credentials_uri": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.MultiEnvDefaultFunc([]string{"ALICLOUD_CREDENTIALS_URI", "ALIBABA_CLOUD_CREDENTIALS_URI"}, nil),
				Description: descriptions["credentials_uri"],
			},
			"max_retry_timeout": {
				Type:        schema.TypeInt,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("MAX_RETRY_TIMEOUT", 0),
				Description: descriptions["max_retry_timeout"],
			},
		},
		// Product declarations are assembled from provider/registry below.
		DataSourcesMap: map[string]*schema.Resource{},
		ResourcesMap:   map[string]*schema.Resource{},
	}
	provider.ConfigureContextFunc = func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
		return providerConfigure(ctx, d, provider)
	}

	if diags := assembleProvider(provider); diags.HasError() {
		// Registration duplicates are a startup hard error: no configuration
		// can make them work, and the provider is still being built, so there
		// is nowhere to return diagnostics to.
		panic("provider registration error: " + formatRegistrationDiags(diags))
	}

	return provider
}

// hcl2shimUnknownValue mirrors terraform-plugin-sdk's internal
// hcl2shim.UnknownVariableValue. Under SDK v2 the shim hands this sentinel string
// to d.Get/d.GetOk for any provider-config attribute whose value is unknown until
// apply (for example a role_arn that interpolates an attribute of a resource
// created in the same apply). The package is internal and cannot be imported, so
// the constant is mirrored here. Under SDK v1 such attributes read back as empty
// and eager credential resolution was deferred to apply; forwarding the sentinel
// into the AssumeRole call instead fails with "Invalid role arn format:74D93920-...".
// Treating it as unset restores the SDK v1 deferred behavior.
const hcl2shimUnknownValue = "74D93920-ED26-11E3-AC10-0800200C9A66"

// cfgString reads a string provider-config attribute, treating the SDK v2
// plan-unknown sentinel (hcl2shimUnknownValue) as "not set". Route any config
// value that drives an eager configure-time side effect (HTTP/file/credential
// call) through this so an unknown-until-apply value is deferred to apply rather
// than fed as a garbage literal. Returns ("", false) when unset or unknown.
func cfgString(d *schema.ResourceData, key string) (string, bool) {
	v, ok := d.GetOk(key)
	if !ok {
		return "", false
	}
	s, _ := v.(string)
	if s == "" || s == hcl2shimUnknownValue {
		return "", false
	}
	return s, true
}

// mapString is the map-read counterpart of cfgString for values read out of a
// schema block/set element (e.g. an assume_role or assume_role_with_oidc map),
// applying the identical unknown-sentinel handling. Returns ("", false) when the
// key is absent, empty, or the plan-unknown sentinel. Route every credential
// string read from such a map through this so no field is left unguarded.
func mapString(m map[string]interface{}, key string) (string, bool) {
	s, ok := m[key].(string)
	if !ok || s == "" || s == hcl2shimUnknownValue {
		return "", false
	}
	return s, true
}

func providerConfigure(ctx context.Context, d *schema.ResourceData, p *schema.Provider) (interface{}, diag.Diagnostics) {
	if err := ctx.Err(); err != nil {
		return nil, diag.FromErr(err)
	}
	traceID := strings.Trim(uuid.New().String(), "-")
	ctx = alicloudclient.ProviderContext(ctx, traceID, "")
	ctx = alicloudclient.RequestContext(ctx, "", "Configure")
	tflog.Info(ctx, "Configuring Alibaba Cloud Provider", map[string]interface{}{"terraform_version": p.TerraformVersion})
	// profileConfig is resolved per Configure call from this instance's own
	// profile / shared_credentials_file, so multiple provider aliases in one
	// Terraform process never share (or contaminate) each other's profile.
	profileConfig, err := loadProfileConfig(d)
	if ctx.Err() != nil {
		return nil, diag.FromErr(ctx.Err())
	}
	if err != nil {
		return nil, diag.FromErr(err)
	}
	var getProviderConfig = func(schemaKey string, profileKey string) (string, error) {
		if schemaKey != "" {
			if v, ok := cfgString(d, schemaKey); ok {
				return v, nil
			}
		}
		v, err := getConfigFromProfile(profileConfig, profileKey)
		if err != nil {
			return "", err
		}
		if v != nil {
			s, ok := v.(string)
			if !ok {
				return "", errs.WrapError(fmt.Errorf("provider attribute %q in profile %q must be a string, got %T", profileKey, d.Get("profile").(string), v))
			}
			return s, nil
		}
		return "", nil
	}

	accessKey, err := getProviderConfig("access_key", "access_key_id")
	if err != nil {
		return nil, diag.FromErr(err)
	}
	secretKey, err := getProviderConfig("secret_key", "access_key_secret")
	if err != nil {
		return nil, diag.FromErr(err)
	}
	region, err := getProviderConfig("region", "region_id")
	if err != nil {
		return nil, diag.FromErr(err)
	}
	var signVersion sync.Map
	for _, version := range d.Get("sign_version").(*schema.Set).List() {
		for key, val := range version.(map[string]interface{}) {
			signVersion.Store(key, val)
		}
	}
	defaultVersion, _ := signVersion.Load("default")
	if otsVersion, _ := signVersion.Load("ots"); otsVersion == "v4" && defaultVersion != "v4" {
		return nil, diag.Errorf("sign_version.ots = v4 requires sign_version.default = v4")
	}
	if defaultVersion == "v4" && strings.TrimSpace(region) == "" {
		return nil, diag.Errorf("sign_version.default = v4 requires a physical signing region; set region in the provider, environment, or CLI profile")
	}
	if region == "" {
		region = "cn-beijing"
	}
	ctx = alicloudclient.ProviderContext(ctx, traceID, strings.TrimSpace(region))
	securityToken, err := getProviderConfig("security_token", "sts_token")
	if err != nil {
		return nil, diag.FromErr(err)
	}

	ecsRoleName, err := getProviderConfig("ecs_role_name", "ram_role_name")
	if err != nil {
		return nil, diag.FromErr(err)
	}
	var profileName string
	var credential credentials.Credential
	if v, ok := cfgString(d, "profile"); ok {
		profileName = v
	}

	// TODO: supports all of profile modes after credentials supporting setting timeout
	profileMode := fmt.Sprint(profileConfig["mode"])
	// Support advanced profile modes: CloudSSO, ChainableRamRoleArn, External, OAuth
	if (accessKey == "" || secretKey == "") && profileName != "" &&
		(profileMode == "ChainableRamRoleArn" || profileMode == "CloudSSO" ||
			profileMode == "External" || profileMode == "OAuth") {
		var profileFile string
		if v, ok := cfgString(d, "shared_credentials_file"); ok {
			profileFile = absPath(v)
		}
		if err := ctx.Err(); err != nil {
			return nil, diag.FromErr(err)
		}
		tflog.Debug(ctx, "Retrieving CLI profile credentials")
		provider, err := providers.NewCLIProfileCredentialsProviderBuilder().WithProfileName(profileName).WithProfileFile(profileFile).Build()
		if ctx.Err() != nil {
			return nil, diag.FromErr(ctx.Err())
		}
		if err != nil {
			return nil, diag.FromErr(fmt.Errorf("failed to create profile credentials provider: %v", err))
		}
		credential = credentials.FromCredentialsProvider("cli_profile", provider)
		creds, err := credential.GetCredential()
		if ctx.Err() != nil {
			return nil, diag.FromErr(ctx.Err())
		}
		if err != nil {
			return nil, diag.FromErr(fmt.Errorf("failed to get credential from profile: %v", err))
		}
		accessKey, secretKey, securityToken = *creds.AccessKeyId, *creds.AccessKeySecret, *creds.SecurityToken
	}

	var credentialsURI, credentialsURIExpiration string
	if accessKey == "" || secretKey == "" {
		if v, ok := cfgString(d, "credentials_uri"); ok {
			credentialsURIResp, err := getClientByCredentialsURI(ctx, v)
			if err != nil {
				return nil, diag.FromErr(err)
			}
			accessKey = credentialsURIResp.AccessKeyId
			secretKey = credentialsURIResp.AccessKeySecret
			securityToken = credentialsURIResp.SecurityToken
			credentialsURI = v
			credentialsURIExpiration = credentialsURIResp.Expiration
		}
	}

	config := &tfconfig.Config{
		SignVersion:          &signVersion,
		AccessKey:            strings.TrimSpace(accessKey),
		SecretKey:            strings.TrimSpace(secretKey),
		SecurityToken:        strings.TrimSpace(securityToken),
		EcsRoleName:          strings.TrimSpace(ecsRoleName),
		Region:               tfconfig.Region(strings.TrimSpace(region)),
		RegionId:             strings.TrimSpace(region),
		SkipRegionValidation: d.Get("skip_region_validation").(bool),
		ConfigurationSource:  d.Get("configuration_source").(string),
		Protocol:             d.Get("protocol").(string),
		ClientReadTimeout:    d.Get("client_read_timeout").(int),
		ClientConnectTimeout: d.Get("client_connect_timeout").(int),
		SourceIp:             strings.TrimSpace(d.Get("source_ip").(string)),
		SecureTransport:      strings.TrimSpace(d.Get("secure_transport").(string)),
		MaxRetryTimeout:      d.Get("max_retry_timeout").(int),
		TerraformTraceId:     traceID,
		TerraformVersion:     p.TerraformVersion,
	}
	config.Features = expandFeatures(d.Get("features").([]interface{}))
	if credential == nil && credentialsURI != "" {
		credential = newCredentialsURICredential(credentialsURI, credentialsURIExpiration, config.ClientReadTimeout, config.ClientConnectTimeout)
	}
	if credential != nil {
		config.Credential = credential
	}
	tflog.Debug(ctx, "Shared provider configuration prepared")
	if accessKey != "" && secretKey != "" && credential == nil {
		credentialConfig := new(credentials.Config).SetType("access_key").
			SetAccessKeyId(accessKey).
			SetAccessKeySecret(secretKey).
			SetTimeout(config.ClientReadTimeout).
			SetConnectTimeout(config.ClientConnectTimeout)
		if v := strings.TrimSpace(securityToken); v != "" {
			credentialConfig.SetType("sts").SetSecurityToken(v)
		}
		if config.ClientConnectTimeout != 0 {
			credentialConfig.SetConnectTimeout(config.ClientConnectTimeout)
		}
		if config.ClientReadTimeout != 0 {
			credentialConfig.SetTimeout(config.ClientReadTimeout)
		}
		credential, err := credentials.NewCredential(credentialConfig)
		if err != nil {
			return nil, diag.FromErr(err)
		}
		config.Credential = credential
	}
	if account, ok := d.GetOk("account_id"); ok && account.(string) != "" {
		config.AccountId = strings.TrimSpace(account.(string))
	}
	if v, ok := d.GetOk("account_type"); ok && v.(string) != "" {
		config.AccountType = v.(string)
	}
	if v, ok := d.GetOk("security_transport"); config.SecureTransport == "" && ok && v.(string) != "" {
		config.SecureTransport = v.(string)
	}

	config.RamRoleArn, err = getProviderConfig("", "ram_role_arn")
	if err != nil {
		return nil, diag.FromErr(err)
	}
	config.RamRoleSessionName, err = getProviderConfig("", "ram_session_name")
	if err != nil {
		return nil, diag.FromErr(err)
	}
	expiredSeconds, err := getConfigFromProfile(profileConfig, "expired_seconds")
	if err != nil {
		return nil, diag.FromErr(err)
	}
	if expiredSeconds != nil {
		expired, ok := expiredSeconds.(float64)
		if !ok {
			return nil, diag.FromErr(errs.WrapError(fmt.Errorf("provider attribute \"expired_seconds\" in profile %q must be a number, got %T", d.Get("profile").(string), expiredSeconds)))
		}
		config.RamRoleSessionExpiration = int(expired)
	}

	// assume_role blocks are declared in order: the first block is the primary
	// role assumption (kept on the RamRole* fields for backward compatibility,
	// including the env-var fallbacks and defaults); every following block is a
	// chained hop resolved with the previous hop's session credentials.
	assumeRoleList := d.Get("assume_role").([]interface{})
	if len(assumeRoleList) > 0 {
		if err := validateChainedAssumeRoleUnknowns(d, assumeRoleList); err != nil {
			return nil, diag.FromErr(err)
		}

		// An assume_role block whose attributes are all omitted materializes
		// as a nil list element; treat it as an empty block so the raw-config
		// based resolver below can report the missing role_arn (or apply the
		// environment fallback) instead of panicking.
		primary, _ := assumeRoleList[0].(map[string]interface{})
		if primary == nil {
			primary = map[string]interface{}{}
		}
		if err := applyPrimaryAssumeRoleConfig(d, primary, config); err != nil {
			return nil, diag.FromErr(err)
		}

		log.Printf("[INFO] assume_role configuration set: (RamRoleArn: %q, RamRoleSessionName: %q, RamRolePolicy: %q, RamRoleSessionExpiration: %d, RamRoleExternalId: %s)",
			config.RamRoleArn, config.RamRoleSessionName, config.RamRolePolicy, config.RamRoleSessionExpiration, config.RamRoleExternalId)

		for _, rawHop := range assumeRoleList[1:] {
			tfMap, ok := rawHop.(map[string]interface{})
			if !ok && rawHop == nil {
				// An entirely empty chained block is rejected by
				// getAssumeRoleConfig for its missing role_arn.
				tfMap, ok = map[string]interface{}{}, true
			}
			if !ok || tfMap == nil {
				return nil, diag.FromErr(fmt.Errorf("invalid \"assume_role\" chained block: expected a map, got %#v", rawHop))
			}
			hop, err := getAssumeRoleConfig(tfMap)
			if err != nil {
				return nil, diag.FromErr(err)
			}
			config.AssumeRoleChain = append(config.AssumeRoleChain, *hop)
		}
		if len(config.AssumeRoleChain) > 0 {
			if config.RamRoleArn == "" {
				return nil, diag.Errorf("chained assume_role blocks require the first assume_role block to resolve a non-empty \"role_arn\", but got none: the %d chained hop(s) would be silently ignored and Terraform would run with the base credentials", len(config.AssumeRoleChain))
			}
			log.Printf("[INFO] assume_role chain configuration set: %d chained hop(s) after the primary role", len(config.AssumeRoleChain))
		}
	}

	if v, ok := d.GetOk("assume_role_with_oidc"); ok && len(v.([]interface{})) == 1 {
		assumeRoleWithOidc, err := getAssumeRoleWithOIDCConfig(v.([]interface{})[0].(map[string]interface{}))
		if err != nil {
			return nil, diag.FromErr(err)
		}
		config.AssumeRoleWithOidc = assumeRoleWithOidc
		log.Printf("[INFO] assume_role_with_oidc configuration set: (RoleArn: %q, SessionName: %q, SessionExpiration: %d, OIDCProviderArn: %s)",
			config.AssumeRoleWithOidc.RoleARN, config.AssumeRoleWithOidc.RoleSessionName, config.AssumeRoleWithOidc.DurationSeconds, config.AssumeRoleWithOidc.OIDCProviderArn)
	}

	endpointsSet := d.Get("endpoints").(*schema.Set)
	var endpointInit sync.Map
	config.Endpoints = &endpointInit

	for _, endpointsSetI := range endpointsSet.List() {
		endpoints := endpointsSetI.(map[string]interface{})
		for key, val := range endpoints {
			// Compatible with the deprecated endpoint setting: when a key is
			// blank, fill it from its deprecated aliases in declared order,
			// keeping r_kvstore > redisa > kvstore. TrimSpace keeps a
			// whitespace-only value from being mistaken for a configuration.
			if val == nil || strings.TrimSpace(val.(string)) == "" {
				for _, alias := range deprecatedEndpointMap[key] {
					if aliasVal, ok := endpoints[alias]; ok && aliasVal != nil {
						if trimmed := strings.TrimSpace(aliasVal.(string)); trimmed != "" {
							val = trimmed
							break
						}
					}
				}
			}
			endpointInit.Store(key, val.(string))
		}
		// FC endpoint compatibility backfill: the FC API channel moved to
		// product code "fc_open" (regression 77043fc367) while the endpoints
		// block long documented the "fc" key, so a user configuring only
		// endpoints.fc must keep serving fc_open API calls. Fill fc_open from
		// fc once here, at configuration time, only when the user left
		// fc_open blank: an explicit fc_open always wins, and unlike a
		// productCodeToConfigEndpoints mapping this cannot be overridden by
		// runtime endpoint-probe cache writes under "fc". The Framework
		// provider has no separate parsing path — it configures the shared
		// sdkv2 provider, so this single backfill covers both entries.
		// A scheme-prefixed fc value ("https://host:port", as the legacy
		// WithFcClient channel accepts) is reduced to its host:port: the ROA
		// SDK takes the stored endpoint as a bare host and prepends the
		// provider protocol itself, so keeping the prefix would double it up.
		if fcOpen, ok := endpoints["fc_open"]; !ok || fcOpen == nil || strings.TrimSpace(fcOpen.(string)) == "" {
			if fc, ok := endpoints["fc"]; ok && fc != nil {
				if trimmed := strings.TrimSpace(fc.(string)); trimmed != "" {
					trimmed = strings.TrimPrefix(strings.TrimPrefix(trimmed, "https://"), "http://")
					endpointInit.Store("fc_open", trimmed)
				}
			}
		}
		config.EcsEndpoint = strings.TrimSpace(endpoints["ecs"].(string))
		config.RdsEndpoint = strings.TrimSpace(endpoints["rds"].(string))
		config.SlbEndpoint = strings.TrimSpace(endpoints["slb"].(string))
		config.VpcEndpoint = strings.TrimSpace(endpoints["vpc"].(string))
		config.EssEndpoint = strings.TrimSpace(endpoints["ess"].(string))
		config.OssEndpoint = strings.TrimSpace(endpoints["oss"].(string))
		config.OnsEndpoint = strings.TrimSpace(endpoints["ons"].(string))
		config.AlikafkaEndpoint = strings.TrimSpace(endpoints["alikafka"].(string))
		config.DnsEndpoint = strings.TrimSpace(endpoints["dns"].(string))
		config.RamEndpoint = strings.TrimSpace(endpoints["ram"].(string))
		config.CsEndpoint = strings.TrimSpace(endpoints["cs"].(string))
		config.CrEndpoint = strings.TrimSpace(endpoints["cr"].(string))
		config.CdnEndpoint = strings.TrimSpace(endpoints["cdn"].(string))
		config.KmsEndpoint = strings.TrimSpace(endpoints["kms"].(string))
		config.OtsEndpoint = strings.TrimSpace(endpoints["ots"].(string))
		config.OtsOpenapiEndpoint = strings.TrimSpace(endpoints["ots_openapi"].(string))
		if err := alicloudclient.ValidateOtsOpenapiEndpoint(config.OtsOpenapiEndpoint); err != nil {
			return nil, diag.FromErr(err)
		}
		config.CmsEndpoint = strings.TrimSpace(endpoints["cms"].(string))
		config.PvtzEndpoint = strings.TrimSpace(endpoints["pvtz"].(string))
		config.StsEndpoint = strings.TrimSpace(endpoints["sts"].(string))
		config.LogEndpoint = strings.TrimSpace(endpoints["log"].(string))
		config.DrdsEndpoint = strings.TrimSpace(endpoints["drds"].(string))
		config.DdsEndpoint = strings.TrimSpace(endpoints["dds"].(string))
		config.GpdbEnpoint = strings.TrimSpace(endpoints["gpdb"].(string))
		config.KVStoreEndpoint = strings.TrimSpace(endpoints["kvstore"].(string))
		config.PolarDBEndpoint = strings.TrimSpace(endpoints["polardb"].(string))
		config.FcEndpoint = strings.TrimSpace(endpoints["fc"].(string))
		config.ApigatewayEndpoint = strings.TrimSpace(endpoints["apigateway"].(string))
		config.DatahubEndpoint = strings.TrimSpace(endpoints["datahub"].(string))
		config.MnsEndpoint = strings.TrimSpace(endpoints["mns"].(string))
		config.LocationEndpoint = strings.TrimSpace(endpoints["location"].(string))
		config.ElasticsearchEndpoint = strings.TrimSpace(endpoints["elasticsearch"].(string))
		config.NasEndpoint = strings.TrimSpace(endpoints["nas"].(string))
		config.ActiontrailEndpoint = strings.TrimSpace(endpoints["actiontrail"].(string))
		config.BssOpenApiEndpoint = strings.TrimSpace(endpoints["bssopenapi"].(string))
		config.DdoscooEndpoint = strings.TrimSpace(endpoints["ddoscoo"].(string))
		config.DdosbgpEndpoint = strings.TrimSpace(endpoints["ddosbgp"].(string))
		config.EmrEndpoint = strings.TrimSpace(endpoints["emr"].(string))
		config.CasEndpoint = strings.TrimSpace(endpoints["cas"].(string))
		config.MarketEndpoint = strings.TrimSpace(endpoints["market"].(string))
		config.AdbEndpoint = strings.TrimSpace(endpoints["adb"].(string))
		config.CbnEndpoint = strings.TrimSpace(endpoints["cbn"].(string))
		config.MaxComputeEndpoint = strings.TrimSpace(endpoints["maxcompute"].(string))
		config.DmsEnterpriseEndpoint = strings.TrimSpace(endpoints["dms_enterprise"].(string))
		config.WafOpenapiEndpoint = strings.TrimSpace(endpoints["waf_openapi"].(string))
		config.ResourcemanagerEndpoint = strings.TrimSpace(endpoints["resourcemanager"].(string))
		config.EciEndpoint = strings.TrimSpace(endpoints["eci"].(string))
		config.OosEndpoint = strings.TrimSpace(endpoints["oos"].(string))
		config.DcdnEndpoint = strings.TrimSpace(endpoints["dcdn"].(string))
		config.Endpoints.Store("mse", strings.TrimSpace(endpoints["mse"].(string)))
		config.ConfigEndpoint = strings.TrimSpace(endpoints["config"].(string))
		config.RKvstoreEndpoint = strings.TrimSpace(endpoints["r_kvstore"].(string))
		config.FnfEndpoint = strings.TrimSpace(endpoints["fnf"].(string))
		config.RosEndpoint = strings.TrimSpace(endpoints["ros"].(string))
		config.PrivatelinkEndpoint = strings.TrimSpace(endpoints["privatelink"].(string))
		config.ResourcesharingEndpoint = strings.TrimSpace(endpoints["ressharing"].(string))
		config.GaEndpoint = strings.TrimSpace(endpoints["ga"].(string))
		config.HitsdbEndpoint = strings.TrimSpace(endpoints["hitsdb"].(string))
		config.BrainIndustrialEndpoint = strings.TrimSpace(endpoints["brain_industrial"].(string))
		config.EipanycastEndpoint = strings.TrimSpace(endpoints["eipanycast"].(string))
		config.ImsEndpoint = strings.TrimSpace(endpoints["ims"].(string))
		config.QuotasEndpoint = strings.TrimSpace(endpoints["quotas"].(string))
		config.SgwEndpoint = strings.TrimSpace(endpoints["sgw"].(string))
		config.DmEndpoint = strings.TrimSpace(endpoints["dm"].(string))
		config.EventbridgeEndpoint = strings.TrimSpace(endpoints["eventbridge"].(string))
		config.OnsproxyEndpoint = strings.TrimSpace(endpoints["onsproxy"].(string))
		config.CdsEndpoint = strings.TrimSpace(endpoints["cds"].(string))
		config.HbrEndpoint = strings.TrimSpace(endpoints["hbr"].(string))
		config.ArmsEndpoint = strings.TrimSpace(endpoints["arms"].(string))
		config.ServerlessEndpoint = strings.TrimSpace(endpoints["serverless"].(string))
		config.AlbEndpoint = strings.TrimSpace(endpoints["alb"].(string))
		config.RedisaEndpoint = strings.TrimSpace(endpoints["redisa"].(string))
		config.GwsecdEndpoint = strings.TrimSpace(endpoints["gwsecd"].(string))
		config.CloudphoneEndpoint = strings.TrimSpace(endpoints["cloudphone"].(string))
		config.ScdnEndpoint = strings.TrimSpace(endpoints["scdn"].(string))
		config.DataworkspublicEndpoint = strings.TrimSpace(endpoints["dataworkspublic"].(string))
		config.HcsSgwEndpoint = strings.TrimSpace(endpoints["hcs_sgw"].(string))
		config.CddcEndpoint = strings.TrimSpace(endpoints["cddc"].(string))
		config.MscopensubscriptionEndpoint = strings.TrimSpace(endpoints["mscopensubscription"].(string))
		config.SddpEndpoint = strings.TrimSpace(endpoints["sddp"].(string))
		config.BastionhostEndpoint = strings.TrimSpace(endpoints["bastionhost"].(string))
		config.SasEndpoint = strings.TrimSpace(endpoints["sas"].(string))
		config.AlidfsEndpoint = strings.TrimSpace(endpoints["alidfs"].(string))
		config.EhpcEndpoint = strings.TrimSpace(endpoints["ehpc"].(string))
		config.EnsEndpoint = strings.TrimSpace(endpoints["ens"].(string))
		config.IotEndpoint = strings.TrimSpace(endpoints["iot"].(string))
		config.ImmEndpoint = strings.TrimSpace(endpoints["imm"].(string))
		config.ClickhouseEndpoint = strings.TrimSpace(endpoints["clickhouse"].(string))
		config.SelectDBEndpoint = strings.TrimSpace(endpoints["selectdb"].(string))
		config.DtsEndpoint = strings.TrimSpace(endpoints["dts"].(string))
		config.DgEndpoint = strings.TrimSpace(endpoints["dg"].(string))
		config.CloudssoEndpoint = strings.TrimSpace(endpoints["cloudsso"].(string))
		config.WafEndpoint = strings.TrimSpace(endpoints["waf"].(string))
		config.SwasEndpoint = strings.TrimSpace(endpoints["swas"].(string))
		config.VsEndpoint = strings.TrimSpace(endpoints["vs"].(string))
		config.QuickbiEndpoint = strings.TrimSpace(endpoints["quickbi"].(string))
		config.VodEndpoint = strings.TrimSpace(endpoints["vod"].(string))
		config.OpensearchEndpoint = strings.TrimSpace(endpoints["opensearch"].(string))
		config.GdsEndpoint = strings.TrimSpace(endpoints["gds"].(string))
		config.DbfsEndpoint = strings.TrimSpace(endpoints["dbfs"].(string))
		config.DevopsrdcEndpoint = strings.TrimSpace(endpoints["devopsrdc"].(string))
		config.EaisEndpoint = strings.TrimSpace(endpoints["eais"].(string))
		config.CloudauthEndpoint = strings.TrimSpace(endpoints["cloudauth"].(string))
		config.ImpEndpoint = strings.TrimSpace(endpoints["imp"].(string))
		config.MhubEndpoint = strings.TrimSpace(endpoints["mhub"].(string))
		config.ServicemeshEndpoint = strings.TrimSpace(endpoints["servicemesh"].(string))
		config.AcrEndpoint = strings.TrimSpace(endpoints["acr"].(string))
		config.EdsuserEndpoint = strings.TrimSpace(endpoints["edsuser"].(string))
		config.GaplusEndpoint = strings.TrimSpace(endpoints["gaplus"].(string))
		config.DdosbasicEndpoint = strings.TrimSpace(endpoints["ddosbasic"].(string))
		config.SmartagEndpoint = strings.TrimSpace(endpoints["smartag"].(string))
		config.TagEndpoint = strings.TrimSpace(endpoints["tag"].(string))
		config.EdasEndpoint = strings.TrimSpace(endpoints["edas"].(string))
		config.EdasschedulerxEndpoint = strings.TrimSpace(endpoints["edasschedulerx"].(string))
		config.EhsEndpoint = strings.TrimSpace(endpoints["ehs"].(string))
		config.CloudfwEndpoint = strings.TrimSpace(endpoints["cloudfw"].(string))
		config.DysmsEndpoint = strings.TrimSpace(endpoints["dysms"].(string))
		config.CbsEndpoint = strings.TrimSpace(endpoints["cbs"].(string))
		config.NlbEndpoint = strings.TrimSpace(endpoints["nlb"].(string))
		config.VpcpeerEndpoint = strings.TrimSpace(endpoints["vpcpeer"].(string))
		config.EbsEndpoint = strings.TrimSpace(endpoints["ebs"].(string))
		config.DmsenterpriseEndpoint = strings.TrimSpace(endpoints["dmsenterprise"].(string))
		config.BpStudioEndpoint = strings.TrimSpace(endpoints["bpstudio"].(string))
		config.DasEndpoint = strings.TrimSpace(endpoints["das"].(string))
		config.CloudfirewallEndpoint = strings.TrimSpace(endpoints["cloudfirewall"].(string))
		config.SrvcatalogEndpoint = strings.TrimSpace(endpoints["srvcatalog"].(string))
		config.VpcPeerEndpoint = strings.TrimSpace(endpoints["vpcpeer"].(string))
		config.EfloEndpoint = strings.TrimSpace(endpoints["eflo"].(string))
		config.OceanbaseEndpoint = strings.TrimSpace(endpoints["oceanbase"].(string))
		config.BeebotEndpoint = strings.TrimSpace(endpoints["beebot"].(string))
		config.ComputeNestEndpoint = strings.TrimSpace(endpoints["computenest"].(string))
		if endpoint, ok := endpoints["alidns"]; ok {
			config.AlidnsEndpoint = strings.TrimSpace(endpoint.(string))
		} else {
			config.AlidnsEndpoint = strings.TrimSpace(endpoints["dns"].(string))
		}
		config.CassandraEndpoint = strings.TrimSpace(endpoints["cassandra"].(string))
	}

	if otsInstanceName, ok := d.GetOk("ots_instance_name"); ok && otsInstanceName.(string) != "" {
		config.OtsInstanceName = strings.TrimSpace(otsInstanceName.(string))
	}

	if logEndpoint, ok := d.GetOk("log_endpoint"); ok && logEndpoint.(string) != "" {
		config.LogEndpoint = strings.TrimSpace(logEndpoint.(string))
	}
	if mnsEndpoint, ok := d.GetOk("mns_endpoint"); ok && mnsEndpoint.(string) != "" {
		config.MnsEndpoint = strings.TrimSpace(mnsEndpoint.(string))
	}

	if fcEndpoint, ok := d.GetOk("fc"); ok && fcEndpoint.(string) != "" {
		config.FcEndpoint = strings.TrimSpace(fcEndpoint.(string))
	}
	if config.StsEndpoint == "" {
		config.StsEndpoint = tfconfig.LoadRegionalEndpoint(config.RegionId, "sts")
	}

	configurationSources := []string{
		fmt.Sprintf("Default/%s", config.TerraformTraceId),
	}

	// configuration source final value should also contain TF_APPEND_USER_AGENT value
	// there is need to deduplication
	config.ConfigurationSource += " " + strings.TrimSpace(os.Getenv("TF_APPEND_USER_AGENT"))
	if config.ConfigurationSource != "" {
		for _, s := range strings.Split(config.ConfigurationSource, " ") {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			exist := false
			for _, con := range configurationSources {
				if s == con {
					exist = true
					break
				}
			}
			if !exist {
				configurationSources = append(configurationSources, s)
			}
		}
	}
	config.ConfigurationSource = strings.Join(configurationSources, " ") + getModuleAddr()

	if err := config.RefreshAuthCredentialContext(ctx); err != nil {
		return nil, diag.FromErr(err)
	}

	if config.AccessKey == "" || config.SecretKey == "" {
		return nil, diag.FromErr(fmt.Errorf("configuring Terraform Alibaba Cloud Provider: no valid credential sources for Terraform Alibaba Cloud Provider found.\n\n%s",
			"Please see https://registry.terraform.io/providers/aliyun/alicloud/latest/docs#authentication\n"+
				"for more information about providing credentials."))
	}

	client, err := alicloudclient.NewClientWithValidRegionsContext(ctx, config, tfconfig.ValidRegions)
	if err != nil {
		return nil, diag.FromErr(err)
	}
	if err := ctx.Err(); err != nil {
		return nil, diag.FromErr(err)
	}
	tflog.Info(ctx, "Alibaba Cloud Provider configured")
	return client, nil
}

var descriptions map[string]string

func init() {
	descriptions = map[string]string{
		"access_key": "The access key for API operations. You can retrieve this from the 'Security Management' section of the Alibaba Cloud console.",

		"secret_key": "The secret key for API operations. You can retrieve this from the 'Security Management' section of the Alibaba Cloud console.",

		"ecs_role_name": "The RAM Role Name attached on a ECS instance for API operations. You can retrieve this from the 'Access Control' section of the Alibaba Cloud console.",

		"region": "The region where Alibaba Cloud operations will take place. Examples are cn-beijing, cn-hangzhou, eu-central-1, etc.",

		"security_token": "security token. A security token is only required if you are using Security Token Service.",

		"account_id": "The account ID for some service API operations. You can retrieve this from the 'Security Settings' section of the Alibaba Cloud console.",

		"profile": "The profile for API operations. If not set, the default profile created with `aliyun configure` will be used.",

		"shared_credentials_file": "The path to the shared credentials file. If not set this defaults to ~/.aliyun/config.json",

		"assume_role_role_arn": "The ARN of a RAM role to assume prior to making API calls.",

		"assume_role_session_name": "The session name to use when assuming the role. If omitted, `terraform` is passed to the AssumeRole call as session name.",

		"assume_role_policy": "The permissions applied when assuming a role. You cannot use, this policy to grant further permissions that are in excess to those of the, role that is being assumed.",

		"assume_role_session_expiration": "The time after which the established session for assuming role expires. Valid value range: [900-3600] seconds. Default to 0 (in this case Alicloud use own default value).",

		"skip_region_validation": "Skip static validation of region ID. Used by users of alternative AlibabaCloud-like APIs or users w/ access to regions that are not public (yet). It can also be sourced from the `ALICLOUD_SKIP_REGION_VALIDATION` environment variable.",

		"features": "Customize the behaviour of certain resources. Every toggle it holds is optional, and leaving the block out keeps the provider's default behaviour.",

		"configuration_source": "Use this to mark a terraform configuration file source.",

		"client_read_timeout":    "The maximum timeout of the client read request.",
		"client_connect_timeout": "The maximum timeout of the client connection server.",
		"source_ip":              "The source ip for the assume role invoking.",
		"secure_transport":       "The security transport for the assume role invoking.",
		"credentials_uri":        "The URI of sidecar credentials service.",
		"max_retry_timeout":      "The maximum retry timeout of the request.",

		"ecs_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ECS endpoints.",

		"rds_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom RDS endpoints.",

		"slb_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom SLB endpoints.",

		"vpc_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom VPC and VPN endpoints.",

		"ess_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Autoscaling endpoints.",

		"oss_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom OSS endpoints.",

		"ons_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ONS endpoints.",

		"alikafka_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ALIKAFKA endpoints.",

		"dns_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom DNS endpoints.",

		"ram_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom RAM endpoints.",

		"cs_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Container Service endpoints.",

		"cr_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Container Registry endpoints.",

		"cdn_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom CDN endpoints.",

		"kms_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom KMS endpoints.",

		"ots_endpoint": "Use this to override the endpoint of the Table Store data requests. The endpoint is used exactly as given, so a custom DNS, CNAME, or reverse proxy endpoint such as `ots-proxy.example.com:8443/api` keeps its scheme, port, and path and is not modified; an endpoint that already addresses one instance must simply point at that instance. Two forms identify a shared regional host and are expanded for each instance instead: an endpoint containing the `{instance}` placeholder, so `https://{instance}.ots.example.com:8443/api` is used as `https://myinstance.ots.example.com:8443/api` for the instance `myinstance`, and the official regional shared host `{region}.ots.aliyuncs.com`, so `cn-hangzhou.ots.aliyuncs.com` is used as `myinstance.cn-hangzhou.ots.aliyuncs.com`. When this is not set, the endpoint is resolved from the `OTS_ENDPOINT` environment variable or the local endpoint file, and falls back to `{instance}.{region}.ots.aliyuncs.com` when neither provides one. Use `ots_openapi` to override the OTS openapi endpoint. Without it, the VPC attachment calls of `alicloud_ots_instance_attachment` fall back to this endpoint, and the instance lifecycle calls also fall back to it whenever it names a custom site and they sign with V4 (`sign_version` default `v4` with `ots` not overridden to `v1`; the legacy V1 chain has no such fallback), so a private deployment whose openapi is reachable only through the site keeps working with only `ots` set; the two shared regional host forms described above — the `{instance}` template and the official regional shared host — address the data plane only, so they do not move the openapi, which keeps resolving its default `tablestore.{region}.aliyuncs.com` host. Set `ots_openapi` to move all instance openapi calls to one host. When this endpoint is used as the OTS openapi fallback, only the host and an optional port are accepted, so path, query, fragment, and userinfo components are rejected with an error.",

		"ots_openapi_endpoint": "Use this to override the endpoint of the OTS openapi requests, which are published under the `tablestore` product code. It's typically used to connect to custom Table Store openapi endpoints. Only the host and an optional port are used, so a URL scheme is ignored, path, query, fragment, and userinfo components are rejected with an error, and an IPv4 or IPv6 endpoint is used unchanged without any instance name prefix. The same host-only rule applies when the endpoint is resolved from the `OTS_ENDPOINT` or `TABLESTORE_ENDPOINT` environment variables, the local endpoint file, or the `ots` endpoint fallback, so those components are rejected there as well. The Table Store data requests use the `ots` endpoint instead.",

		"cms_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Cloud Monitor endpoints.",

		"pvtz_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Private Zone endpoints.",

		"sts_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom STS endpoints.",

		"log_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Log Service endpoints.",

		"drds_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom DRDS endpoints.",

		"dds_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom MongoDB endpoints.",

		"polardb_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom PolarDB endpoints.",

		"gpdb_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom GPDB endpoints.",

		"kvstore_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom R-KVStore endpoints. Deprecated: use `r_kvstore` instead; this value still takes effect through the `r_kvstore` fallback when `r_kvstore` and `redisa` are not set.",

		"fc_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Function Computing endpoints.",

		"apigateway_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Api Gateway endpoints.",

		"datahub_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Datahub endpoints.",

		"mns_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom MNS endpoints.",

		"location_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Location Service endpoints.",

		"elasticsearch_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Elasticsearch endpoints.",

		"nas_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom NAS endpoints.",

		"actiontrail_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Actiontrail endpoints.",

		"cas_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom CAS endpoints.",

		"bssopenapi_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom BSSOPENAPI endpoints.",

		"ddoscoo_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom DDOSCOO endpoints.",

		"ddosbgp_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom DDOSBGP endpoints.",

		"emr_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom EMR endpoints.",

		"market_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Market Place endpoints.",

		"hbase_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom HBase endpoints.",

		"adb_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom AnalyticDB endpoints.",

		"cbn_endpoint":        "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cbn endpoints.",
		"maxcompute_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom MaxCompute endpoints.",

		"dms_enterprise_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dms_enterprise endpoints.",

		"waf_openapi_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom waf_openapi endpoints.",

		"resourcemanager_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom resourcemanager endpoints.",

		"alidns_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom alidns endpoints.",

		"cassandra_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cassandra endpoints.",

		"eci_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom eci endpoints.",

		"oos_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom oos endpoints.",

		"dcdn_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dcdn endpoints.",

		"mse_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom mse endpoints.",

		"config_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom config endpoints.",

		"r_kvstore_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom R-KVStore endpoints. The deprecated `kvstore` and `redisa` keys are accepted aliases with lower precedence.",

		"fnf_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom fnf endpoints.",

		"ros_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ros endpoints.",

		"privatelink_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom privatelink endpoints.",

		"resourcesharing_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom resourcesharing endpoints.",

		"ga_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ga endpoints.",

		"hitsdb_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom hitsdb endpoints.",

		"brain_industrial_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom brain_industrial endpoints.",

		"eipanycast_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom eipanycast endpoints.",

		"ims_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ims endpoints.",

		"quotas_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom quotas endpoints.",

		"sgw_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom sgw endpoints.",

		"dm_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dm endpoints.",

		"eventbridge_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom eventbridge_share endpoints.",

		"onsproxy_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom onsproxy endpoints.",

		"cds_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cds endpoints.",

		"hbr_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom hbr endpoints.",

		"arms_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom arms endpoints.",

		"serverless_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom serverless endpoints.",

		"alb_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom alb endpoints.",

		"redisa_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom R-KVStore endpoints. Deprecated: use `r_kvstore` instead; this value still takes effect through the `r_kvstore` fallback when `r_kvstore` is not set.",

		"gwsecd_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom gwsecd endpoints.",

		"cloudphone_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudphone endpoints.",

		"scdn_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom scdn endpoints.",

		"dataworkspublic_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dataworkspublic endpoints.",

		"hcs_sgw_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom hcs_sgw endpoints.",

		"cddc_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cddc endpoints.",

		"mscopensubscription_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom mscopensubscription endpoints.",

		"sddp_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom sddp endpoints.",

		"bastionhost_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom bastionhost endpoints.",

		"sas_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom sas endpoints.",

		"alidfs_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom alidfs endpoints.",

		"ehpc_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ehpc endpoints.",

		"ens_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ens endpoints.",

		"iot_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom iot endpoints.",

		"imm_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom imm endpoints.",

		"clickhouse_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom clickhouse endpoints.",

		"selectdb_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom selectdb endpoints.",

		"dts_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dts endpoints.",

		"dg_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dg endpoints.",

		"cloudsso_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudsso endpoints.",

		"waf_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom waf endpoints.",

		"swas_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom swas endpoints.",

		"vs_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom vs endpoints.",

		"quickbi_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom quickbi endpoints.",

		"vod_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom vod endpoints.",

		"opensearch_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom opensearch endpoints.",

		"gds_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom gds endpoints.",

		"dbfs_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dbfs endpoints.",

		"devopsrdc_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom devopsrdc endpoints.",

		"eais_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom eais endpoints.",

		"cloudauth_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudauth endpoints.",

		"imp_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom imp endpoints.",

		"mhub_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom mhub endpoints.",

		"servicemesh_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom servicemesh endpoints.",

		"acr_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom acr endpoints.",

		"edsuser_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom edsuser endpoints.",

		"gaplus_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom gaplus endpoints.",

		"ddosbasic_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ddosbasic endpoints.",

		"smartag_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom smartag endpoints.",

		"tag_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom tag endpoints.",

		"edas_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom edas endpoints.",

		"edasschedulerx_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom edasschedulerx endpoints.",

		"ehs_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ehs endpoints.",

		"cloudfw_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudfw endpoints.",

		"dysmsapi_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dysmsapi endpoints.",

		"cbs_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cbs endpoints.",

		"nlb_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom nlb endpoints.",

		"vpcpeer_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom vpcpeer endpoints.",

		"ebs_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ebs endpoints.",

		"dmsenterprise_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dmsenterprise endpoints.",

		"bpstudio_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom bpstudio endpoints.",

		"das_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom das endpoints.",

		"cloudfirewall_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudfirewall endpoints.",

		"srvcatalog_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom srvcatalog endpoints.",

		"eflo_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom eflo endpoints.",

		"eflo_controller_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom efloctrl endpoints.",

		"eflo_cnp": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom eflocnp endpoints.",

		"oceanbase_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom oceanbase endpoints.",

		"beebot_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom beebot endpoints.",

		"computenest_endpoint": "Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom computenest endpoints.",
	}
}

// lintignore: S018
func assumeRoleSchema() *schema.Schema {
	return &schema.Schema{
		// TypeList keeps the blocks in declaration order: the first block is
		// the primary role assumption and each following block is a chained
		// hop resolved with the previous hop's session credentials.
		Type:     schema.TypeList,
		Optional: true,
		MaxItems: 10,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				// No environment DefaultFunc here: the ALICLOUD_ASSUME_ROLE_ARN /
				// ALIBABA_CLOUD_ROLE_ARN fallbacks apply to the first block only
				// and are resolved explicitly in applyPrimaryAssumeRoleConfig.
				// A schema default would also inject the value into every chained
				// block, silently re-assuming the primary role instead of letting
				// the chained-block guard reject the missing role_arn.
				"role_arn": {
					Type:        schema.TypeString,
					Optional:    true,
					Description: descriptions["assume_role_role_arn"],
				},
				"session_name": {
					Type:        schema.TypeString,
					Optional:    true,
					Description: descriptions["assume_role_session_name"],
				},
				"policy": {
					Type:        schema.TypeString,
					Optional:    true,
					Description: descriptions["assume_role_policy"],
				},
				"session_expiration": {
					Type:         schema.TypeInt,
					Optional:     true,
					Description:  descriptions["assume_role_session_expiration"],
					ValidateFunc: validators.IntBetween(900, 43200),
				},
				"external_id": {
					Type:        schema.TypeString,
					Optional:    true,
					Description: descriptions["external_id"],
				},
			},
		},
	}
}

func assumeRoleWithOidcSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"oidc_provider_arn": {
					Type:        schema.TypeString,
					Required:    true,
					Description: "ARN of the OIDC IdP.",
					DefaultFunc: schema.EnvDefaultFunc("ALIBABA_CLOUD_OIDC_PROVIDER_ARN", ""),
				},
				"oidc_token_file": {
					Type:        schema.TypeString,
					Optional:    true,
					Description: "The file path of OIDC token that is issued by the external IdP.",
					DefaultFunc: schema.EnvDefaultFunc("ALIBABA_CLOUD_OIDC_TOKEN_FILE", ""),
					//ExactlyOneOf: []string{"assume_role_with_oidc.0.oidc_token", "assume_role_with_oidc.0.oidc_token_file"},
				},
				"oidc_token": {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringLenBetween(4, 20000),
					DefaultFunc:  schema.EnvDefaultFunc("ALIBABA_CLOUD_OIDC_TOKEN", nil),
					//ExactlyOneOf: []string{"assume_role_with_oidc.0.oidc_token", "assume_role_with_oidc.0.oidc_token_file"},
				},
				"role_arn": {
					Type:        schema.TypeString,
					Required:    true,
					Description: "ARN of a RAM role to assume prior to making API calls.",
					DefaultFunc: schema.EnvDefaultFunc("ALIBABA_CLOUD_ROLE_ARN", ""),
				},
				"role_session_name": {
					Type:        schema.TypeString,
					Optional:    true,
					Description: "The custom name of the role session. Set this parameter based on your business requirements. In most cases, this parameter is set to the identity of the user who calls the operation, for example, the username.",
					DefaultFunc: schema.EnvDefaultFunc("ALIBABA_CLOUD_ROLE_SESSION_NAME", ""),
				},
				"policy": {
					Type:        schema.TypeString,
					Optional:    true,
					Description: "The policy that specifies the permissions of the returned STS token. You can use this parameter to grant the STS token fewer permissions than the permissions granted to the RAM role.",
				},
				"session_expiration": {
					Type:        schema.TypeInt,
					Optional:    true,
					Description: "The validity period of the STS token. Unit: seconds. Valid value range: 900 to 3600. Default value: 3600.",
				},
			},
		},
	}
}

// lintignore: S018
func signVersionSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeSet,
		Optional: true,
		MaxItems: 1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"default": {
					Type:         schema.TypeString,
					Optional:     true,
					Description:  "Default request signature version. V4 requires the physical signing region from provider configuration, the environment, or a CLI profile.",
					ValidateFunc: validation.StringInSlice([]string{"v4"}, false),
				},
				// oss and sls stay unvalidated on purpose: their documented
				// contract predates this block and accepts the v2 spelling
				// leniently (treated as the default and answered with v4
				// signing). The newer per-product keys are validated so a
				// typo cannot silently select the default instead of the
				// intended override.
				"oss": {
					Type:     schema.TypeString,
					Optional: true,
				},
				"sls": {
					Type:     schema.TypeString,
					Optional: true,
				},
				"mns": {
					Type:         schema.TypeString,
					Optional:     true,
					Description:  "MNS data plane request signature version. The legacy HMAC-SHA1 signature is kept unless this is set to v4 (or sign_version.default = v4 is set); set v1 to opt the MNS data plane out of a default v4 selection.",
					ValidateFunc: validation.StringInSlice([]string{"v1", "v4"}, false),
				},
				"ecs": {
					Type:         schema.TypeString,
					Optional:     true,
					Description:  "Overrides the default request signature version for ECS calls.",
					ValidateFunc: validation.StringInSlice([]string{"v1", "v4"}, false),
				},
				"cms": {
					Type:         schema.TypeString,
					Optional:     true,
					Description:  "Overrides the default request signature version for CMS calls.",
					ValidateFunc: validation.StringInSlice([]string{"v1", "v4"}, false),
				},
				"nas": {
					Type:         schema.TypeString,
					Optional:     true,
					Description:  "Overrides the default request signature version for NAS calls.",
					ValidateFunc: validation.StringInSlice([]string{"v1", "v4"}, false),
				},
				"ots": {
					Type:     schema.TypeString,
					Optional: true,
				},
				"vpc": {
					Type:         schema.TypeString,
					Optional:     true,
					Description:  "Overrides the default request signature version for the VPC calls made by the provider's own products (including the cross-product vswitch, route table, NAT gateway, VPN gateway and router interface lookups).",
					ValidateFunc: validation.StringInSlice([]string{"v1", "v4"}, false),
				},
			},
		},
	}
}

// featuresSchema returns the provider's features block. Grouping the behaviour toggles keeps the
// next one from becoming another top level provider argument, at the cost of an environment
// variable: a DefaultFunc on a nested field only runs when its block is present.
func featuresSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"ecs_instance": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"replace_on_image_update": {
								Type:        schema.TypeBool,
								Optional:    true,
								Default:     false,
								Description: "Whether a change to `image_id` on an `alicloud_instance` is planned as a replacement of the instance instead of an in-place replacement of its system disk.",
							},
						},
					},
					Description: "The behaviour toggles of the `alicloud_instance` resource.",
				},
			},
		},
		Description: descriptions["features"],
	}
}

// expandFeatures reads the features block into the struct the client carries, starting from the
// defaults because every level of the block is optional.
func expandFeatures(featuresList []interface{}) features.Features {
	expanded := features.Default()
	if len(featuresList) == 0 || featuresList[0] == nil {
		return expanded
	}
	featuresMap := featuresList[0].(map[string]interface{})
	if ecsInstanceList, ok := featuresMap["ecs_instance"].([]interface{}); ok && len(ecsInstanceList) > 0 && ecsInstanceList[0] != nil {
		ecsInstance := ecsInstanceList[0].(map[string]interface{})
		if v, ok := ecsInstance["replace_on_image_update"].(bool); ok {
			expanded.EcsInstance.ReplaceOnImageUpdate = v
		}
	}
	return expanded
}

func endpointsSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeSet,
		Optional: true,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"computenest": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["computenest_endpoint"],
				},

				"beebot": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["beebot_endpoint"],
				},
				"chatbot": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["beebot_endpoint"],
				},

				"eflo": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["eflo_endpoint"],
				},

				"eflo_controller": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["eflo_controller_endpoint"],
				},

				"eflo_cnp": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["eflo_cnp_endpoint"],
				},

				"srvcatalog": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["srvcatalog_endpoint"],
				},
				"servicecatalog": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["srvcatalog_endpoint"],
				},
				"cloudfirewall": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cloudfirewall_endpoint"],
				},

				"das": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["das_endpoint"],
				},

				"bpstudio": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["bpstudio_endpoint"],
				},

				"dmsenterprise": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dmsenterprise_endpoint"],
				},

				"ebs": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ebs_endpoint"],
				},

				"nlb": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["nlb_endpoint"],
				},

				"cbs": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cbs_endpoint"],
				},
				"dbs": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cbs_endpoint"],
				},

				"vpcpeer": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["vpcpeer_endpoint"],
				},

				"dysms": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dysms_endpoint"],
				},
				"dysmsapi": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dysmsapi_endpoint"],
				},

				"edas": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["edas_endpoint"],
				},

				"edasschedulerx": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["edasschedulerx_endpoint"],
				},
				"schedulerx2": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["edasschedulerx_endpoint"],
				},
				"ehs": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ehs_endpoint"],
				},

				"tag": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["tag_endpoint"],
				},

				"ddosbasic": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ddosbasic_endpoint"],
				},

				"antiddos_public": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ddosbasic_endpoint"],
				},
				"smartag": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["smartag_endpoint"],
				},

				"oceanbase": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["oceanbase_endpoint"],
				},
				"oceanbasepro": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["oceanbase_endpoint"],
				},

				"gaplus": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["gaplus_endpoint"],
				},

				"cloudfw": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cloudfw_endpoint"],
				},

				"edsuser": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["edsuser_endpoint"],
				},
				"eds_user": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["edsuser_endpoint"],
				},

				"acr": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["acr_endpoint"],
				},

				"imp": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["imp_endpoint"],
				},
				"eais": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["eais_endpoint"],
				},
				"cloudauth": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cloudauth_endpoint"],
				},

				"mhub": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["mhub_endpoint"],
				},
				"servicemesh": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["servicemesh_endpoint"],
				},
				"quickbi": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["quickbi_endpoint"],
				},
				"quickbi_public": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["quickbi_endpoint"],
				},
				"vod": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["vod_endpoint"],
				},
				"opensearch": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["opensearch_endpoint"],
				},
				"gds": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["gds_endpoint"],
				},
				"gdb": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["gds_endpoint"],
				},
				"dbfs": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dbfs_endpoint"],
				},
				"devopsrdc": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["devopsrdc_endpoint"],
				},
				"dg": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dg_endpoint"],
				},
				"waf": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["waf_endpoint"],
				},
				"vs": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["vs_endpoint"],
				},
				"dts": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dts_endpoint"],
				},
				"cloudsso": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cloudsso_endpoint"],
				},

				"iot": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["iot_endpoint"],
				},
				"swas": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["swas_endpoint"],
				},
				"swas_open": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["swas_endpoint"],
				},

				"imm": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["imm_endpoint"],
				},
				"clickhouse": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["clickhouse_endpoint"],
				},
				"selectdb": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["selectdb_endpoint"],
				},

				"alidfs": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["alidfs_endpoint"],
				},
				"dfs": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["alidfs_endpoint"],
				},

				"ens": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ens_endpoint"],
				},

				"bastionhost": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["bastionhost_endpoint"],
				},
				"cddc": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cddc_endpoint"],
				},
				"sddp": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["sddp_endpoint"],
				},

				"mscopensubscription": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["mscopensubscription_endpoint"],
				},

				"sas": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["sas_endpoint"],
				},

				"ehpc": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ehpc_endpoint"],
				},

				"dataworkspublic": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dataworkspublic_endpoint"],
				},
				"dataworks_public": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dataworkspublic_endpoint"],
				},
				"hcs_sgw": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["hcs_sgw_endpoint"],
				},

				"cloudphone": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cloudphone_endpoint"],
				},

				"alb": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["alb_endpoint"],
				},
				"redisa": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Deprecated:  "Field 'redisa' has been deprecated. Use 'r_kvstore' in the endpoints block instead.",
					Description: descriptions["redisa_endpoint"],
				},
				"gwsecd": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["gwsecd_endpoint"],
				},
				"ecd": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["gwsecd_endpoint"],
				},
				"scdn": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["scdn_endpoint"],
				},

				"arms": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["arms_endpoint"],
				},
				"serverless": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["serverless_endpoint"],
				},
				"sae": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["serverless_endpoint"],
				},
				"hbr": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["hbr_endpoint"],
				},

				"amqp": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["onsproxy_endpoint"],
				},

				"onsproxy": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["onsproxy_endpoint"],
				},
				"cds": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cds_endpoint"],
				},

				"dm": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dm_endpoint"],
				},

				"eventbridge": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["eventbridge_endpoint"],
				},

				"sgw": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["sgw_endpoint"],
				},

				"quotas": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["quotas_endpoint"],
				},

				"ims": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ims_endpoint"],
				},

				"brain_industrial": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["brain_industrial_endpoint"],
				},

				"ressharing": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["resourcesharing_endpoint"],
				},
				"resourcesharing": {
					Type:     schema.TypeString,
					Optional: true,
					Default:  "",
				},
				"ga": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ga_endpoint"],
				},

				"hitsdb": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["hitsdb_endpoint"],
				},

				"privatelink": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["privatelink_endpoint"],
				},

				"eipanycast": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["eipanycast_endpoint"],
				},

				"fnf": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["fnf_endpoint"],
				},

				"ros": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ros_endpoint"],
				},

				"r_kvstore": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["r_kvstore_endpoint"],
				},

				"config": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["config_endpoint"],
				},

				"dcdn": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dcdn_endpoint"],
				},

				"mse": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["mse_endpoint"],
				},

				"oos": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["oos_endpoint"],
				},

				"eci": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["eci_endpoint"],
				},

				"alidns": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["alidns_endpoint"],
				},

				"resourcemanager": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["resourcemanager_endpoint"],
				},

				"waf_openapi": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["waf_openapi_endpoint"],
				},

				"dms_enterprise": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dms_enterprise_endpoint"],
				},

				"cassandra": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cassandra_endpoint"],
				},

				"cbn": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cbn_endpoint"],
				},

				"ecs": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ecs_endpoint"],
				},
				"rds": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["rds_endpoint"],
				},
				"slb": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["slb_endpoint"],
				},
				"vpc": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["vpc_endpoint"],
				},
				"ess": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ess_endpoint"],
				},
				"oss": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["oss_endpoint"],
				},
				"ons": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ons_endpoint"],
				},
				"alikafka": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["alikafka_endpoint"],
				},
				"dns": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dns_endpoint"],
				},
				"ram": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ram_endpoint"],
				},
				"cs": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cs_endpoint"],
				},
				"cr": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cr_endpoint"],
				},
				"cdn": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cdn_endpoint"],
				},

				"kms": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["kms_endpoint"],
				},

				"ots": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ots_endpoint"],
				},

				"ots_openapi": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ots_openapi_endpoint"],
				},

				"cms": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cms_endpoint"],
				},

				"pvtz": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["pvtz_endpoint"],
				},

				"sts": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["sts_endpoint"],
				},
				// log service is sls service
				"log": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["log_endpoint"],
				},
				"drds": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["drds_endpoint"],
				},
				"polardbx": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["drds_endpoint"],
				},
				"dds": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["dds_endpoint"],
				},
				"polardb": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["polardb_endpoint"],
				},
				"gpdb": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["gpdb_endpoint"],
				},
				"kvstore": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Deprecated:  "Field 'kvstore' has been deprecated. Use 'r_kvstore' in the endpoints block instead.",
					Description: descriptions["kvstore_endpoint"],
				},
				"fc": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["fc_endpoint"],
				},
				"fc_open": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["fc_endpoint"],
				},
				"apigateway": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["apigateway_endpoint"],
				},
				"cloudapi": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["apigateway_endpoint"],
				},
				"apig": {
					Type:     schema.TypeString,
					Optional: true,
					Default:  "",
				},
				"datahub": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["datahub_endpoint"],
				},
				"devops_rdc": {
					Type:     schema.TypeString,
					Optional: true,
					Default:  "",
				},
				"mns": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["mns_endpoint"],
				},
				"mns_open": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["mns_endpoint"],
				},
				"rocketmq": {
					Type:     schema.TypeString,
					Optional: true,
					Default:  "",
				},
				"location": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["location_endpoint"],
				},
				"elasticsearch": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["elasticsearch_endpoint"],
				},
				"nas": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["nas_endpoint"],
				},
				"actiontrail": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["actiontrail_endpoint"],
				},
				"cas": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["cas_endpoint"],
				},
				"bssopenapi": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["bssopenapi_endpoint"],
				},
				"ddoscoo": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ddoscoo_endpoint"],
				},
				"ddosbgp": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["ddosbgp_endpoint"],
				},
				"emr": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["emr_endpoint"],
				},
				"market": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["market_endpoint"],
				},
				"adb": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["adb_endpoint"],
				},
				"maxcompute": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Description: descriptions["maxcompute_endpoint"],
				},
				"aiworkspace": {
					Type:     schema.TypeString,
					Optional: true,
					Default:  "",
				},
				"vpcipam": {
					Type:     schema.TypeString,
					Optional: true,
					Default:  "",
				},
				"gwlb": {
					Type:     schema.TypeString,
					Optional: true,
					Default:  "",
				},
				"esa": {
					Type:     schema.TypeString,
					Optional: true,
					Default:  "",
				},
				"paillmtrace": {
					Type:     schema.TypeString,
					Optional: true,
					Default:  "",
				},
			},
		},
		Set: endpointsToHash,
	}
}

func endpointsToHash(v interface{}) int {
	var buf bytes.Buffer
	m := v.(map[string]interface{})
	buf.WriteString(fmt.Sprintf("%s-", m["ecs"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["rds"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["slb"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["vpc"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ess"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["oss"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ons"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["alikafka"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["dns"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ram"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cs"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cdn"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["kms"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ots"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ots_openapi"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cms"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["pvtz"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["sts"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["log"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["drds"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["dds"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["gpdb"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["kvstore"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["polardb"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["fc"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["apigateway"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["datahub"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["mns"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["location"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["elasticsearch"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["nas"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["actiontrail"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cas"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["bssopenapi"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ddoscoo"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ddosbgp"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["emr"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["market"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["adb"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cbn"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["maxcompute"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["dms_enterprise"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["waf_openapi"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["resourcemanager"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["alidns"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cassandra"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["eci"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["oos"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["dcdn"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["mse"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["config"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["r_kvstore"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["fnf"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ros"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["privatelink"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ressharing"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ga"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["hitsdb"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["brain_industrial"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["eipanycast"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ims"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["quotas"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["sgw"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["dm"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["eventbridge"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["onsproxy"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cds"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["hbr"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["arms"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["serverless"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["alb"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["redisa"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["gwsecd"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cloudphone"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["scdn"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["dataworkspublic"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["hcs_sgw"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cddc"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["mscopensubscription"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["sddp"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["bastionhost"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["sas"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["alidfs"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ehpc"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ens"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["iot"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["imm"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["clickhouse"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["selectdb"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["dts"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["dg"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cloudsso"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["waf"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["swas"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["vs"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["quickbi"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["vod"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["opensearch"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["gds"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["dbfs"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["devopsrdc"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["eais"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cloudauth"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["imp"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["mhub"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["servicemesh"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["acr"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["edsuser"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["gaplus"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ddosbasic"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["smartag"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["tag"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["edas"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["edasschedulerx"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ehs"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cloudfw"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["dysms"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cbs"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["nlb"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["vpcpeer"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["ebs"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["dmsenterprise"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["bpstudio"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["das"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["cloudfirewall"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["srvcatalog"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["vpcpeer"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["eflo"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["oceanbase"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["beebot"].(string)))
	buf.WriteString(fmt.Sprintf("%s-", m["computenest"].(string)))
	return helper.Hashcode(buf.String())
}

// deprecatedEndpointMap is used to map old service name to new service name,
// and its value equals to the gateway code of the API after converting it to lowercase and using underscores
// key: new endpoint key
// value: deprecated endpoint keys in fallback priority order — when the key
// itself is blank, the first non-blank alias fills it, so the new key always
// wins over its aliases ("r_kvstore" > "redisa" > "kvstore")
var deprecatedEndpointMap = map[string][]string{
	"resourcesharing":  {"ressharing"},
	"ga":               {"gaplus"},
	"dms_enterprise":   {"dmsenterprise"},
	"sgw":              {"hcs_sgw"},
	"amqp":             {"onsproxy"},
	"cassandra":        {"cds"},
	"cloudfw":          {"cloudfirewall"},
	"sae":              {"serverless"},
	"r_kvstore":        {"redisa", "kvstore"},
	"ecd":              {"gwsecd"},
	"dataworks_public": {"dataworkspublic"},
	"dfs":              {"alidfs"},
	"swas_open":        {"swas"},
	"quickbi_public":   {"quickbi"},
	"gdb":              {"gds"},
	"cr":               {"acr"},
	"eds_user":         {"edsuser"},
	"antiddos_public":  {"ddosbasic"},
	"schedulerx2":      {"edasschedulerx"},
	"ehpc":             {"ehs"},
	"dysmsapi":         {"dysms"},
	"dbs":              {"cbs"},
	"mns_open":         {"mns"},
	"servicecatalog":   {"srvcatalog"},
	"oceanbasepro":     {"oceanbase"},
	"chatbot":          {"beebot"},
	"cloudapi":         {"apigateway"},
}

// defaultConfigPath returns the default location of the aliyun CLI shared
// config file under the user's home directory. It is used by
// getConfigFromProfile when the caller has not configured
// shared_credentials_file.
//
// The home directory is resolved through homedir.Dir(), which falls back to
// the OS user database when HOME / USERPROFILE are unset. This avoids the
// previous behaviour of building the path with
// fmt.Sprintf("%s/.aliyun/config.json", os.Getenv("USERPROFILE")) which, when
// USERPROFILE is empty (Windows service accounts, minimal containers), yields
// "/.aliyun/config.json" that os.Stat resolves to the current drive root and
// silently leaves the profile unloaded, surfacing as an opaque authentication
// failure. Using filepath.Join also ensures OS-correct path separators.
func defaultConfigPath() (string, error) {
	home, err := homedir.Dir()
	if err != nil {
		return "", errs.WrapError(err)
	}
	return filepath.Join(home, ".aliyun", "config.json"), nil
}

// loadProfileConfig resolves the aliyun CLI profile selected by this provider
// instance's own "profile" / "shared_credentials_file" attributes. It reads
// the profile file on every call and returns a fresh map, so the result is
// scoped to the calling provider instance and can never leak into (or be
// replaced by) another provider alias's configuration. Returns (nil, nil)
// when no profile is configured or the file does not exist; a malformed or
// unreadable file surfaces as an error carrying the file path, profile name
// and reason instead of a silent empty config.
func loadProfileConfig(d *schema.ResourceData) (map[string]interface{}, error) {
	if v, ok := d.GetOk("profile"); !ok || v.(string) == "" {
		return nil, nil
	}
	current := d.Get("profile").(string)
	// Set Credentials filename, expanding home directory
	profilePath, err := homedir.Expand(d.Get("shared_credentials_file").(string))
	if err != nil {
		return nil, errs.WrapError(fmt.Errorf("failed to expand shared_credentials_file for profile %q: %v", current, err))
	}
	if profilePath == "" {
		configPath, err := defaultConfigPath()
		if err != nil {
			return nil, errs.WrapError(fmt.Errorf("failed to resolve default credentials file for profile %q: %v", current, err))
		}
		profilePath = configPath
	}
	profileConfig := make(map[string]interface{})
	_, err = os.Stat(profilePath)
	if !os.IsNotExist(err) {
		data, err := ioutil.ReadFile(profilePath)
		if err != nil {
			return nil, errs.WrapError(fmt.Errorf("failed to read credentials file %s for profile %q: %v", profilePath, current, err))
		}
		config := map[string]interface{}{}
		if err := json.Unmarshal(data, &config); err != nil {
			return nil, errs.WrapError(fmt.Errorf("failed to parse credentials file %s for profile %q: invalid JSON: %v", profilePath, current, err))
		}
		profiles, ok := config["profiles"].([]interface{})
		if !ok {
			return nil, errs.WrapError(fmt.Errorf("invalid credentials file %s for profile %q: field \"profiles\" must be an array of profile objects", profilePath, current))
		}
		for _, entry := range profiles {
			profileMap, ok := entry.(map[string]interface{})
			if !ok {
				return nil, errs.WrapError(fmt.Errorf("invalid credentials file %s for profile %q: profile entries must be JSON objects", profilePath, current))
			}
			if current == profileMap["name"] {
				profileConfig = profileMap
			}
		}
		if modeValue, ok := profileConfig["mode"]; ok {
			if _, ok := modeValue.(string); !ok {
				return nil, errs.WrapError(fmt.Errorf("invalid credentials file %s for profile %q: field \"mode\" must be a string, got %T", profilePath, current, modeValue))
			}
		}
	}
	return profileConfig, nil
}

// getConfigFromProfile extracts ProfileKey from an already-loaded profile
// config map (see loadProfileConfig), applying the per-mode gating rules.
// A nil map or an absent "mode" yields (nil, nil); loadProfileConfig already
// guards the mode type at load time, so the defensive check here only fires
// for a hand-assembled config map.
func getConfigFromProfile(profileConfig map[string]interface{}, ProfileKey string) (interface{}, error) {
	modeValue, ok := profileConfig["mode"]
	if !ok {
		return nil, nil
	}
	mode, ok := modeValue.(string)
	if !ok {
		return nil, errs.WrapError(fmt.Errorf("invalid profile entry: field \"mode\" must be a string, got %T", modeValue))
	}
	if ProfileKey == "region_id" {
		return profileConfig["region_id"], nil
	}
	// For advanced profile modes, credentials are obtained dynamically via CLIProfileCredentialsProvider
	if mode == "ChainableRamRoleArn" || mode == "CloudSSO" ||
		mode == "External" || mode == "OAuth" {
		return nil, nil
	}
	switch ProfileKey {
	case "access_key_id", "access_key_secret":
		if mode == "EcsRamRole" {
			return "", nil
		}
	case "ram_role_name":
		if mode != "EcsRamRole" {
			return "", nil
		}
	case "sts_token":
		if mode != "StsToken" {
			return "", nil
		}
	case "ram_role_arn", "ram_session_name":
		if mode != "RamRoleArn" {
			return "", nil
		}
	case "expired_seconds":
		if mode != "RamRoleArn" {
			return float64(0), nil
		}
	}

	return profileConfig[ProfileKey], nil
}

// assumeRoleFieldState describes how a field inside an assume_role block was
// declared in the configuration. "Absent" and "explicitly empty" are distinct:
// the historical first-block behavior only falls back to the environment when
// the attribute was omitted, while an explicit empty role_arn means "do not
// perform role switching" and must not be replaced by the environment value.
type assumeRoleFieldState int

const (
	// assumeRoleFieldRawUnavailable means the raw configuration is not
	// available (for example when the SDK calls Provider.Configure without a
	// protocol config); callers fall back to the legacy map-only behavior.
	assumeRoleFieldRawUnavailable assumeRoleFieldState = iota
	assumeRoleFieldAbsent
	assumeRoleFieldExplicitEmpty
	assumeRoleFieldSet
	assumeRoleFieldUnknown
)

// assumeRoleFieldStateOf reads the raw provider configuration to report how a
// string field inside the blockIndex-th assume_role block was declared.
func assumeRoleFieldStateOf(d *schema.ResourceData, blockIndex int, field string) assumeRoleFieldState {
	raw := d.GetRawConfig()
	if raw.IsNull() || !raw.IsKnown() {
		return assumeRoleFieldRawUnavailable
	}
	rawType := raw.Type()
	if !rawType.IsObjectType() || !rawType.HasAttribute("assume_role") {
		return assumeRoleFieldRawUnavailable
	}
	list := raw.GetAttr("assume_role")
	if list.IsNull() || !list.IsKnown() {
		return assumeRoleFieldRawUnavailable
	}
	elements := list.AsValueSlice()
	if blockIndex < 0 || blockIndex >= len(elements) {
		return assumeRoleFieldRawUnavailable
	}
	element := elements[blockIndex]
	if element.IsNull() || !element.IsKnown() {
		return assumeRoleFieldRawUnavailable
	}
	elementType := element.Type()
	if !elementType.IsObjectType() {
		return assumeRoleFieldRawUnavailable
	}
	if !elementType.HasAttribute(field) {
		return assumeRoleFieldAbsent
	}
	value := element.GetAttr(field)
	if !value.IsKnown() {
		return assumeRoleFieldUnknown
	}
	if value.IsNull() {
		return assumeRoleFieldAbsent
	}
	if value.Type().FriendlyName() != "string" {
		return assumeRoleFieldRawUnavailable
	}
	if value.AsString() == "" {
		return assumeRoleFieldExplicitEmpty
	}
	return assumeRoleFieldSet
}

// A chain needs every hop, including the first, to be known before resolving
// credentials. A single block can reference a role created in the same apply.
func validateChainedAssumeRoleUnknowns(d *schema.ResourceData, assumeRoleList []interface{}) error {
	if len(assumeRoleList) < 2 {
		return nil
	}
	chainedFields := []string{"role_arn", "policy", "external_id", "session_name", "session_expiration"}
	for i := range assumeRoleList {
		for _, field := range chainedFields {
			if assumeRoleFieldStateOf(d, i, field) == assumeRoleFieldUnknown {
				if i == 0 {
					return fmt.Errorf("\"%s\" in the first assume_role block is unknown until apply: declare a literal value so the role can be resolved at configure time", field)
				}
				return fmt.Errorf("\"%s\" in chained assume_role block %d is unknown until apply: declare a literal value in every chained block so the chain can be resolved at configure time", field, i+1)
			}
		}
	}
	return nil
}

// applyPrimaryAssumeRoleConfig applies the first assume_role block to the
// provider config. The first block keeps the historical behavior: an omitted
// role_arn/session_name falls back to the environment (and to the profile for
// session_name), an explicitly empty role_arn means no role switching, and a
// missing role_arn without any fallback is an error instead of a silent
// no-op. Chained blocks are resolved separately by getAssumeRoleConfig and
// deliberately receive no environment fallbacks.
func applyPrimaryAssumeRoleConfig(d *schema.ResourceData, assumeRole map[string]interface{}, config *tfconfig.Config) error {
	roleArn, _ := mapString(assumeRole, "role_arn")
	roleState := assumeRoleFieldStateOf(d, 0, "role_arn")
	switch roleState {
	case assumeRoleFieldUnknown, assumeRoleFieldExplicitEmpty:
		// Keep the profile credentials during plan. A computed ARN is
		// supplied at apply and must not pick up a different role from env.
	case assumeRoleFieldSet:
		config.RamRoleArn = roleArn
	default: // absent or raw config unavailable
		if roleArn != "" {
			config.RamRoleArn = roleArn
			break
		}
		if envRoleArn := firstNonEmptyEnv("ALICLOUD_ASSUME_ROLE_ARN", "ALIBABA_CLOUD_ROLE_ARN"); envRoleArn != "" {
			config.RamRoleArn = envRoleArn
		} else if roleState == assumeRoleFieldAbsent {
			return fmt.Errorf("the first assume_role block must declare a non-empty \"role_arn\" or set ALICLOUD_ASSUME_ROLE_ARN/ALIBABA_CLOUD_ROLE_ARN")
		}
	}

	sessionName, _ := mapString(assumeRole, "session_name")
	switch assumeRoleFieldStateOf(d, 0, "session_name") {
	case assumeRoleFieldSet:
		config.RamRoleSessionName = sessionName
	case assumeRoleFieldAbsent:
		if envSessionName := firstNonEmptyEnv("ALICLOUD_ASSUME_ROLE_SESSION_NAME", "ALIBABA_CLOUD_ROLE_SESSION_NAME"); envSessionName != "" {
			config.RamRoleSessionName = envSessionName
		}
	case assumeRoleFieldUnknown, assumeRoleFieldExplicitEmpty:
		// Only an omitted name can take its value from the environment.
	default: // raw config unavailable
		if sessionName != "" {
			config.RamRoleSessionName = sessionName
		} else if envSessionName := firstNonEmptyEnv("ALICLOUD_ASSUME_ROLE_SESSION_NAME", "ALIBABA_CLOUD_ROLE_SESSION_NAME"); envSessionName != "" {
			config.RamRoleSessionName = envSessionName
		}
	}
	if config.RamRoleSessionName == "" {
		config.RamRoleSessionName = "terraform"
	}

	if v, ok := mapString(assumeRole, "policy"); ok {
		config.RamRolePolicy = v
	}

	expiration, _ := assumeRole["session_expiration"].(int)
	if expiration == 0 {
		if v := os.Getenv("ALICLOUD_ASSUME_ROLE_SESSION_EXPIRATION"); v != "" {
			if expiredSeconds, err := strconv.Atoi(v); err == nil {
				config.RamRoleSessionExpiration = expiredSeconds
			}
		}
		if config.RamRoleSessionExpiration == 0 {
			config.RamRoleSessionExpiration = 3600
		}
	} else {
		config.RamRoleSessionExpiration = expiration
	}

	if v, ok := mapString(assumeRole, "external_id"); ok {
		config.RamRoleExternalId = v
	}

	return nil
}

// firstNonEmptyEnv returns the first non-empty value among names, mirroring
// schema.MultiEnvDefaultFunc without leaking it into chained blocks through a
// schema default.
func firstNonEmptyEnv(names ...string) string {
	for _, name := range names {
		if v := os.Getenv(name); v != "" {
			return v
		}
	}
	return ""
}

// getAssumeRoleConfig converts one chained assume_role block into an
// AssumeRole hop. A chained hop gets no environment or profile fallbacks: the
// session name defaults to "terraform" and the session expiration to 3600s,
// role_arn must be declared explicitly in every chained block (a hop must
// never silently fall back to the ALICLOUD_ASSUME_ROLE_ARN /
// ALIBABA_CLOUD_ROLE_ARN value and self-assume the primary role), and the
// ALICLOUD_ASSUME_ROLE_SESSION_EXPIRATION variable and profile
// expired_seconds are not applied. Values that are unknown until apply (the
// SDK v2 plan-unknown sentinel) are rejected instead of being silently
// dropped: a chained hop that silently lost its policy would run with the
// role's full permissions.
func getAssumeRoleConfig(tfMap map[string]interface{}) (*tfconfig.AssumeRole, error) {
	if tfMap == nil {
		return nil, fmt.Errorf("invalid \"assume_role\" chained block: got an empty block")
	}

	assumeRole := tfconfig.AssumeRole{}

	// Reject plan-unknown values with a specific message: dropping them
	// silently would downgrade the hop (missing role_arn fails below, but a
	// missing policy or external_id would pass unnoticed).
	for _, key := range []string{"role_arn", "policy", "external_id"} {
		if s, ok := tfMap[key].(string); ok && s == hcl2shimUnknownValue {
			return nil, fmt.Errorf("\"%s\" in a chained assume_role block is unknown until apply: declare a literal value in every chained block so the chain can be resolved at configure time", key)
		}
	}

	v, ok := mapString(tfMap, "role_arn")
	if !ok || v == "" {
		return nil, fmt.Errorf("\"role_arn\" must be a non-empty string in every assume_role block (chained hops cannot fall back to the ALICLOUD_ASSUME_ROLE_ARN/ALIBABA_CLOUD_ROLE_ARN default)")
	}
	assumeRole.RoleArn = v

	if v, ok := mapString(tfMap, "session_name"); ok {
		assumeRole.SessionName = v
	}
	if assumeRole.SessionName == "" {
		assumeRole.SessionName = "terraform"
	}

	if v, ok := mapString(tfMap, "policy"); ok {
		assumeRole.Policy = v
	}

	if v, ok := tfMap["session_expiration"].(int); ok && v != 0 {
		assumeRole.SessionExpiration = v
	}
	if assumeRole.SessionExpiration == 0 {
		assumeRole.SessionExpiration = 3600
	}

	if v, ok := mapString(tfMap, "external_id"); ok {
		assumeRole.ExternalId = v
	}

	return &assumeRole, nil
}

func getAssumeRoleWithOIDCConfig(tfMap map[string]interface{}) (*tfconfig.AssumeRoleWithOidc, error) {
	if tfMap == nil {
		return nil, nil
	}

	assumeRole := tfconfig.AssumeRoleWithOidc{}

	if v, ok := tfMap["session_expiration"].(int); ok && v != 0 {
		assumeRole.DurationSeconds = v
	}

	if v, ok := mapString(tfMap, "policy"); ok {
		assumeRole.Policy = v
	}

	if v, ok := mapString(tfMap, "role_arn"); ok {
		assumeRole.RoleARN = v
	}

	if v, ok := mapString(tfMap, "role_session_name"); ok {
		assumeRole.RoleSessionName = v
	}
	if assumeRole.RoleSessionName == "" {
		assumeRole.RoleSessionName = "terraform"
	}

	if v, ok := mapString(tfMap, "oidc_provider_arn"); ok {
		assumeRole.OIDCProviderArn = v
	}

	missingOidcToken := true
	if v, ok := mapString(tfMap, "oidc_token"); ok {
		assumeRole.OIDCToken = v
		missingOidcToken = false
	}

	if v, ok := mapString(tfMap, "oidc_token_file"); ok {
		assumeRole.OIDCTokenFile = v
		if assumeRole.OIDCToken == "" {
			// Validate the file up front, but keep OIDCToken empty so the
			// refreshable oidc_role_arn credential in setAuthCredentialByOidc
			// re-reads the file before the assumed session expires.
			token, err := os.ReadFile(v)
			if err != nil {
				return nil, fmt.Errorf("reading oidc_token_file failed. Error: %s", err)
			}
			if len(token) == 0 {
				return nil, fmt.Errorf("\"assume_role_with_oidc.0.oidc_token\" or \"assume_role_with_oidc.0.oidc_token_file\" content can not be empty")
			}
		}
		missingOidcToken = false
	}
	if missingOidcToken {
		return nil, fmt.Errorf("\"assume_role_with_oidc.0.oidc_token\": one of `assume_role_with_oidc.0.oidc_token,assume_role_with_oidc.0.oidc_token_file` must be specified")
	}

	return &assumeRole, nil
}

type CredentialsURIResponse struct {
	Code            string
	AccessKeyId     string
	AccessKeySecret string
	SecurityToken   string
	Expiration      string
}

func getClientByCredentialsURI(ctx context.Context, credentialsURI string) (*CredentialsURIResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tflog.Debug(ctx, "Retrieving credentials from credentials_uri")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, credentialsURI, nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("get Credentials from %s failed, status code %d", credentialsURI, res.StatusCode)
	}

	body, err := ioutil.ReadAll(res.Body)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}

	var response CredentialsURIResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, fmt.Errorf("unmarshal credentials failed: %w", err)
	}

	if response.Code != "Success" {
		return nil, fmt.Errorf("fetching sts token from %s got an error and its Code is not Success", credentialsURI)
	}

	return &response, nil
}

// newCredentialsURICredential returns a credential that re-reads the sidecar credentials URI
// before the cached STS token expires, so that the token used by the provider can outlive a
// single acquire. The credentials-go URI provider requires a RFC3339 "Expiration" field, so a
// sidecar that does not return one keeps the legacy one-shot snapshot (nil is returned and the
// caller falls back to a static credential).
func newCredentialsURICredential(credentialsURI, expiration string, readTimeoutMs, connectTimeoutMs int) credentials.Credential {
	if _, err := time.Parse("2006-01-02T15:04:05Z", expiration); err != nil {
		log.Printf("[WARN] credentials_uri %s does not return a parsable Expiration (%q), falling back to a static credential", credentialsURI, expiration)
		return nil
	}

	credentialConfig := new(credentials.Config).
		SetType("credentials_uri").
		SetURLCredential(credentialsURI)
	// credentials-go forwards both values to providers.HttpOptions, which is millisecond based
	// like the provider schema, so they are passed through without conversion.
	if readTimeoutMs > 0 {
		credentialConfig.SetTimeout(readTimeoutMs)
	}
	if connectTimeoutMs > 0 {
		credentialConfig.SetConnectTimeout(connectTimeoutMs)
	}
	provider, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		log.Printf("[WARN] failed to build a refreshable credential from credentials_uri %s: %v, falling back to a static credential", credentialsURI, err)
		return nil
	}

	return provider
}

// moduleRecord mirrors the fields of a .terraform/modules/modules.json entry
// that getModuleAddr consumes. modulesMeta only fixes the outer shape; each
// record is decoded separately so a single malformed entry (null element,
// non-object element, non-string Source/Version) can be skipped without
// dropping the whole auxiliary user-agent contribution.
//
// The upstream entry layout comes from the modsdir manifest written by
// Terraform/OpenTofu themselves:
//   - https://github.com/hashicorp/terraform/blob/v0.12.31/internal/modsdir/manifest.go#L18-L54
//   - https://github.com/hashicorp/terraform/blob/v1.5.7/internal/modsdir/manifest.go#L22-L65
//   - https://github.com/opentofu/opentofu/blob/v1.8.0/internal/modsdir/manifest.go#L23-L66
//
// This is a read-only minimal projection of that layout, consumed solely for
// the auxiliary user-agent module info: it decodes just Source and Version,
// and encoding/json ignores unknown fields on decode, so Key, Dir, and any
// future extension fields have no effect here. modules.json is not a public,
// stable protocol — its writers live in an internal package of
// Terraform/OpenTofu and the format may evolve — so a shape this projection
// cannot understand degrades to skipping the contribution, never to failing
// provider configure.
type moduleRecord struct {
	Source  string `json:"Source"`
	Version string `json:"Version"`
}

// modulesMeta fixes only the outer shape of modules.json: upstream manifests
// serialize their records under the single "Modules" JSON key (see the
// moduleRecord sources above). Modules is a []json.RawMessage so each record
// decodes independently and one malformed entry cannot drop the rest. As with
// moduleRecord, this is a read-only projection for the auxiliary user-agent
// module info only: unknown root-level fields are ignored by encoding/json,
// and modules.json is not a public, stable protocol.
type modulesMeta struct {
	Modules []json.RawMessage `json:"Modules"`
}

func getModuleAddr() string {
	str, err := os.ReadFile(".terraform/modules/modules.json")
	if err != nil {
		return ""
	}
	var meta modulesMeta
	if err := json.Unmarshal(str, &meta); err != nil {
		// Corrupted or incompatible module metadata must not break provider
		// configure; skip the auxiliary user-agent contribution instead.
		log.Printf("[DEBUG] failed to parse .terraform/modules/modules.json, skip module addresses: %v", err)
		return ""
	}
	var result string
	for _, raw := range meta.Modules {
		var module moduleRecord
		if err := json.Unmarshal(raw, &module); err != nil {
			// Skip malformed records and keep the well-formed ones instead of
			// failing the whole contribution on a single bad entry.
			continue
		}
		moduleSource := module.Source
		moduleVersion := module.Version
		if moduleVersion == "" {
			// Missing version makes the "name/version" UA entry unparseable
			// downstream; skip the record instead.
			continue
		}
		if strings.HasPrefix(moduleSource, "registry.terraform.io/") {
			parts := strings.Split(moduleSource, "/")
			if len(parts) == 4 {
				result += " " + "terraform-" + parts[3] + "-" + parts[2] + "/" + moduleVersion
			}
		}
	}
	return result
}

func absPath(filePath string) string {
	if v, err := homedir.Expand(filePath); err != nil {
		log.Printf("[WARN] failed to expand profile file path: %v", err)
	} else {
		filePath = v
	}

	if v, err := filepath.Abs(filePath); err != nil {
		log.Printf("[WARN] failed to get absolute path of profile file: %v", err)
	} else {
		filePath = v
	}

	return filePath
}
