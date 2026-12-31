---
layout: "alicloud"
page_title: "Provider: alicloud"
description: |-
  The Alicloud provider is used to interact with many resources supported by Alibaba Cloud. The provider needs to be configured with the proper credentials before it can be used.
---

# Alibaba Cloud Provider

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?spm=docs.r.index&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

The Alibaba Cloud provider is used to interact with the
many resources supported by [Alibaba Cloud](https://www.alibabacloud.com). The provider needs to be configured
with the proper credentials before it can be used.

Use the navigation on the left to read about the available resources.

## Example Usage

```terraform
# Configure the AliCloud Provider

provider "alicloud" {
  access_key = var.access_key
  secret_key = var.secret_key
  region     = var.region
}

variable "name" {
  default = "terraform-example"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_essd"
  available_resource_creation = "VSwitch"
}

# Create a new ECS instance for VPC
resource "alicloud_vpc" "vpc" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "vswitch" {
  vpc_id       = alicloud_vpc.vpc.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = var.name
}

# Create a new Security in a VPC
resource "alicloud_security_group" "group" {
  name        = var.name
  description = "foo"
  vpc_id      = alicloud_vpc.vpc.id
}
# Create a kms to encrypt the disk
resource "alicloud_kms_key" "key" {
  description            = "Hello KMS"
  pending_window_in_days = 7
  status                 = "Enabled"
}

resource "alicloud_instance" "instance" {
  # cn-beijing
  availability_zone = data.alicloud_zones.default.zones[0].id
  security_groups   = alicloud_security_group.group[*].id

  # series III
  instance_type              = "ecs.n4.large"
  system_disk_category       = "cloud_essd"
  system_disk_name           = var.name
  system_disk_description    = "system_disk_description"
  image_id                   = "ubuntu_22_04_x64_20G_alibase_20260828.vhd"
  instance_name              = var.name
  vswitch_id                 = alicloud_vswitch.vswitch.id
  internet_max_bandwidth_out = 10
  data_disks {
    name        = "data-disk"
    size        = 20
    category    = "cloud_essd"
    description = "disk-description"
    encrypted   = true
    kms_key_id  = alicloud_kms_key.key.id
  }
}
```

## Authentication

The Alicloud provider accepts several ways to enter credentials for authentication.
The following methods are supported, in this order, and explained below:

* Static credentials
* Environment variables
* Shared credentials/configuration file
* ECS Instance Role
* Assuming A RAM Role
* Assuming A RAM Role With OIDC
* Sidecar Credentials

### Static credentials

Static credentials can be provided by adding `access_key`, `secret_key` and `region` in-line in the
alicloud provider block:

Usage:

```terraform
provider "alicloud" {
  access_key = var.access_key
  secret_key = var.secret_key
  region     = var.region
}
```

### Environment variables

You can provide your credentials via `ALIBABA_CLOUD_ACCESS_KEY_ID`, `ALIBABA_CLOUD_ACCESS_KEY_SECRET` and optionally
`ALIBABA_CLOUD_SECURITY_TOKEN` environment variables. The Region can be set using the `ALIBABA_CLOUD_REGION` environment variables.

Usage:

```terraform
provider "alicloud" {}
```

```shell
$ export ALIBABA_CLOUD_ACCESS_KEY_ID="<Your-Access-Key-ID>"
$ export ALIBABA_CLOUD_ACCESS_KEY_SECRET="<Your-Access-Key-Secret>"
$ export ALIBABA_CLOUD_REGION="cn-beijing"
$ terraform plan
```

### Shared Credentials File

You can use an [Alibaba Cloud credentials or configuration file](https://www.alibabacloud.com/help/doc-detail/110341.htm) to specify your credentials.
The default location is `$HOME/.aliyun/config.json` on Linux and macOS, or `"%USERPROFILE%\.aliyun/config.json"` on Windows.
You can optionally specify a different location in the Terraform configuration by providing the `shared_credentials_file` argument
or using the `ALIBABA_CLOUD_CREDENTIALS_FILE` environment variable.
This method also supports a `profile` configuration and matching `ALIBABA_CLOUD_PROFILE` environment variable:

Usage:

```terraform
provider "alicloud" {
  region                  = "cn-hangzhou"
  shared_credentials_file = "/Users/tf_user/.aliyun/creds"
  profile                 = "customprofile"
}
```

### ECS Instance Role

If you're running Terraform from an ECS instance with RAM Instance using RAM Role,
Terraform will just access
the metadata URL: `http://100.100.100.200/latest/meta-data/ram/security-credentials/<ecs_role_name>`
to obtain the STS credential.
Refer to details [Access other Cloud Product APIs by the Instance RAM Role](https://www.alibabacloud.com/help/doc-detail/54579.htm).

This is a preferred approach over any other when running in ECS as you can avoid
hard coding credentials. Instead, these are leased on-the-fly by Terraform
which reduces the chance of leakage.

The ECS Instance Role can be set using the `ALIBABA_CLOUD_ECS_METADATA` environment variables.

Usage:

```terraform
provider "alicloud" {
  ecs_role_name = "terraform-provider-alicloud"
  region        = var.region
}
```

### Assuming A RAM Role

If provided with a role ARN, Terraform will attempt to assume this role using the supplied credentials.
The role arn can be set using the `ALIBABA_CLOUD_ROLE_ARN` environment variables,
and the role session name using the `ALIBABA_CLOUD_ROLE_SESSION_NAME` environment variables.

Usage:

```terraform
provider "alicloud" {
  access_key = "<One-AccessKeyId-With-AssumeRole-Policy>"
  secret_key = "<One-AccessKeySecret-With-AssumeRole-Policy>"
  assume_role {
    role_arn           = "acs:ram::ACCOUNT_ID:role/ROLE_NAME"
    policy             = "Policy Content"
    session_name       = "A Role Session Name"
    session_expiration = 999
  }
}
```

#### Chained Role Assumption

Multiple `assume_role` blocks may be declared, and their order matters: the
first block is the primary role assumption as above, and every following block
is an additional hop. Each hop assumes its role using the session credentials
produced by the previous hop, so the provider finally operates with the
credentials of the last role. A single block keeps exactly the previous
behavior.

```terraform
provider "alicloud" {
  access_key = "<One-AccessKeyId-With-AssumeRole-Policy>"
  secret_key = "<One-AccessKeySecret-With-AssumeRole-Policy>"
  assume_role {
    role_arn           = "acs:ram::ACCOUNT_ID:role/FIRST_ROLE_NAME"
    session_name       = "first-hop"
    session_expiration = 3600
  }
  assume_role {
    role_arn           = "acs:ram::ANOTHER_ACCOUNT_ID:role/SECOND_ROLE_NAME"
    session_name       = "second-hop"
    session_expiration = 3600
  }
}
```

The second role must allow the first role to assume it. The environment
fallbacks (`ALICLOUD_ASSUME_ROLE_ARN` / `ALIBABA_CLOUD_ROLE_ARN` and
`ALICLOUD_ASSUME_ROLE_SESSION_NAME` / `ALIBABA_CLOUD_ROLE_SESSION_NAME`)
apply to the first block only, and only when the corresponding attribute is
omitted; they never fill a chained block. An explicitly empty `role_arn` in
the first block still means "do not perform role switching" and is not
replaced by the environment value, while a first block that omits
`role_arn` without any fallback is rejected. Every chained block must
declare its own `role_arn`; a chained block that omits it is rejected with
an error instead of silently re-assuming the primary role. A chained block
that omits `session_name` uses `terraform`, and its session expiration
defaults to `3600` seconds. The
`ALICLOUD_ASSUME_ROLE_SESSION_EXPIRATION` environment variable and the
profile's `expired_seconds` are not applied to chained hops either.

When you declare two or more blocks, Terraform must know all configured
values (`role_arn`, `session_name`, `policy`, `external_id`, and
`session_expiration`) for every hop, including the first, when it configures
the provider. The provider resolves at most ten `assume_role` blocks.

Chained `assume_role` blocks require long-lived (static access_key /
secret_key) base credentials. Declaring chained blocks together with
`ecs_role_name`, `assume_role_with_oidc`, a profile session or an explicit
`security_token` is rejected: the base session would expire before the chain
can be re-resolved. When a long-running apply outlives the final session,
the provider re-resolves the whole chain from the static credentials of the
primary hop, so earlier hops do not need to outlive the final one. The
session expiration of every hop is requested when the underlying credentials
library issues the AssumeRole call; the library rejects values below 900
seconds when the hop credential is built, and STS rejects values above the
role's maximum session duration.

Every hop of a chain shares the same HTTP timeouts for its STS calls. They
follow the provider-level `client_connect_timeout` / `client_read_timeout`
values, which default to `60` seconds; when either is explicitly configured as
0, the chain uses a 10-second default for that timeout instead, so a stalled
STS endpoint fails the chain fast. A single (unchained) `assume_role` block
keeps the previous no-default behavior.

### Assuming A RAM Role With OIDC

If provided with a role ARN and a token from a service account OpenID Connect (OIDC),
the Alibaba Cloud Provider will attempt to assume this role using the supplied credentials.

-> **NOTE:** Assuming-Role-With-OIDC is a no-AK auth type, and there is no need setting access_key and secret_key while using it.

Usage:

```terraform
provider "alicloud" {
  assume_role_with_oidc {
    oidc_provider_arn = "acs:ram::ACCOUNT_ID:oidc-provider/ROLE_NAME"
    role_arn          = "acs:ram::ACCOUNT_ID:role/ROLE_NAME"
    oidc_token_file   = "/Users/tf_user/secrets/rrsa-tokens/token"
    role_session_name = "A Role Session Name"
  }
}
```

### Sidecar Credentials

You can deploy a sidecar to storage alibaba cloud credentials.
Then, you can optionally specify a credentials URI in the Terraform configuration by providing the `credentials_uri` argument
or using the `ALIBABA_CLOUD_CREDENTIALS_URI` environment variable to get the credentials automatically.
The Sidecar Credentials is available since v1.141.0.

Usage:

```terraform
provider "alicloud" {
  region          = "cn-hangzhou"
  credentials_uri = "<Your-Credential-URI>"
}
```

### Using an External Credentials Process

To use an external process to source credentials, the process must be configured in a named profile, including the default profile.
The profile is configured in a shared configuration file. For information on how to configure external access credentials, please refer to the [Alibaba Cloud CLI documentation](https://www.alibabacloud.com/help/en/cli/configure-credentials).

Usage:

```terraform
provider "alicloud" {
  region                  = "cn-hangzhou"
  shared_credentials_file = "~/.aliyun/config.json"
  profile                 = "ExternalProfile" # Replace this with your own External type profile name.
}
```

### Terraform State Backend Credentials

The `terraform { backend "oss" {} }` block that stores Terraform state in an OSS bucket is implemented by Terraform
core, not by this provider. It resolves its own credentials when `terraform init` runs and does not inherit
`access_key`, `secret_key`, `profile` or any other authentication setting from the `provider "alicloud"` block.

When the provider is configured with a shared credentials file, the backend block can declare the same `profile` and
read the same file. The profile is looked up in the default credentials file location; when the provider uses a
non-default `shared_credentials_file`, the backend block must declare the same path:

```terraform
terraform {
  backend "oss" {
    profile                 = "customprofile"
    shared_credentials_file = "/Users/tf_user/.aliyun/creds"
    region                  = "cn-hangzhou"
    bucket                  = "terraform-oss-backend-1024"
    key                     = "prod/terraform.tfstate"
    tablestore_endpoint     = "https://tf-oss-backend.cn-hangzhou.Tablestore.aliyuncs.com"
    tablestore_table        = "terraform-oss-backend-1024"
    encrypt                 = true
  }
}
```

When the provider is configured with static credentials, the backend block must declare its own `access_key` and
`secret_key` (plus `security_token` for STS credentials), or the credentials must be supplied another way supported by
the backend. Backend blocks cannot reference input variables, so pass the values directly or use
`terraform init -backend-config="access_key=..."`:

```terraform
terraform {
  backend "oss" {
    region              = "cn-hangzhou"
    bucket              = "terraform-oss-backend-1024"
    key                 = "prod/terraform.tfstate"
    tablestore_endpoint = "https://tf-oss-backend.cn-hangzhou.Tablestore.aliyuncs.com"
    tablestore_table    = "terraform-oss-backend-1024"
    encrypt             = true
    access_key          = "<Your-Access-Key-ID>"
    secret_key          = "<Your-Access-Key-Secret>"
  }
}
```

If the backend block has no credentials of its own, `terraform init` fails before the provider is ever loaded: a
local IDE typically reports `400 Authorization header is invalid`, while Cloud Shell reports
`403 OSS Access Key Id does not exist`. See the
[Terraform OSS backend documentation](https://developer.hashicorp.com/terraform/language/backend/oss)
for the full list of supported arguments and environment variables.

### Custom User-Agent Information

By default, the underlying AlibabaCloud client used by the Terraform AliCloud Provider creates requests with User-Agent headers including information about Terraform and AlibabaCloud Go SDK versions.
To provide additional information in the User-Agent headers, the provider variable `configuration_source` or `TF_APPEND_USER_AGENT` environment variable can be set and its value will be directly added to HTTP requests.

Usage:

```terraform
provider "alicloud" {
  region               = "cn-hangzhou"
  configuration_source = "ArgoAgent/argo-12345678 NodeID/1234"
}
```

or

```shell
$ export TF_APPEND_USER_AGENT="ArgoAgent/argo-12345678 NodeID/1234 (Optional Extra Information)"
```

### Custom Product Sign Version

Use the [`sign_version`](#sign_version) block to configure request signing for a provider instance. Set `default = "v4"` for an EO provider instance with the station's product endpoints and physical signing region. A separate public cloud provider instance can keep its existing signing behavior by omitting this setting. Product-specific values take precedence.

Usage:

```terraform
provider "alicloud" {
  region = "cn-hangzhou"

  sign_version {
    oss = "v4"
    sls = "v4"
  }
}
```

### Network Proxy

The provider does not offer a proxy argument in the `provider` block. Instead, it honors the standard proxy environment variables for all Alibaba Cloud API calls:

* `HTTPS_PROXY` (or `https_proxy`) - the proxy used for API calls when the provider `protocol` is `HTTPS` (the default).
* `HTTP_PROXY` (or `http_proxy`) - the proxy used for API calls when `protocol = "HTTP"` is set in the provider block.
* `NO_PROXY` (or `no_proxy`) - a comma-separated list of hosts or domain suffixes (for example `.aliyuncs.com`) that bypass the proxy.

Usage:

```shell
$ export HTTPS_PROXY="http://proxy.example.com:3128"
$ export NO_PROXY="localhost,.internal.example.com"
```

Note: these variables control the provider's API calls only. The Terraform state backend (for example `backend "oss"`) is handled by Terraform core, not by the provider.

## Argument Reference

In addition to [generic `provider` arguments](https://developer.hashicorp.com/terraform/language/block/provider)
(e.g. `alias` and `version`), the following arguments are supported in the Alibaba Cloud
 `provider` block:

* `access_key` - Alibaba Cloud access key. Required when using static credentials.
  Can also be set with the `ALIBABA_CLOUD_ACCESS_KEY_ID` environment variable since v1.228.0,
  or via a shared credentials file if profile is specified. See also `secret_key`.
  Environment variable `ALICLOUD_ACCESS_KEY` and `ALIBABACLOUD_ACCESS_KEY_ID` have been deprecated since v1.228.0.

* `secret_key` - Alibaba Cloud secret key. Required when using static credentials.
  Can also be set with the `ALIBABA_CLOUD_ACCESS_KEY_SECRET` environment variable since v1.228.0,
  or via a shared credentials file if profile is specified. See also `access_key`.
  Environment variable `ALICLOUD_SECRET_KEY` and `ALIBABACLOUD_ACCESS_KEY_SECRET` have been deprecated since v1.228.0.

* `security_token` - Alibaba Cloud [Security Token Service](https://www.alibabacloud.com/help/en/ram/product-overview/what-is-sts).
  Can also be set with the `ALIBABA_CLOUD_SECURITY_TOKEN` environment variable since v1.228.0,
  or via a shared credentials file if profile is specified. See also `access_key`.
  Environment variable `ALICLOUD_SECURITY_TOKEN` and `ALIBABACLOUD_SECURITY_TOKEN` have been deprecated since v1.228.0.

* `ecs_role_name` - The RAM Role Name attached on a ECS instance for API operations.
  Can also be set with the `ALIBABA_CLOUD_ECS_METADATA` environment variable since v1.228.0.
  Environment variable `ALICLOUD_ECS_ROLE_NAME` has been deprecated since v1.228.0.

* `region` - Alibaba Cloud region. No default value.
  Can also be set with the `ALIBABA_CLOUD_REGION` environment variable since v1.228.0.
  Environment variable `ALICLOUD_REGION` has been deprecated since v1.228.0.

* `account_id` - (Optional) Alibaba Cloud Account ID. It is used by the Function Compute service and to connect router interfaces.
  If not provided, the provider will attempt to retrieve it automatically with [STS GetCallerIdentity](https://www.alibabacloud.com/help/doc-detail/43767.htm).
  Can also be set with the `ALIBABA_CLOUD_ACCOUNT_ID` environment variable since v1.228.0.
  Environment variable `ALICLOUD_ACCOUNT_ID` has been deprecated since v1.228.0.

* `account_type` - (Optional, Available since v1.240.0) Alibaba Cloud [Account Type](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/guides/getting-account).
  It used to indicate caller identity's account type. Can also be set with the `ALIBABA_CLOUD_ACCOUNT_TYPE` environment variable. Defaults to `Domestic`. Valid values:
  - `Domestic`: China-Site Account.
  - `International`: International-Site Account.

* `shared_credentials_file` - (Optional, Available since v1.49.0) This is the path to the shared credentials file.
  Can also be set with the `ALIBABA_CLOUD_CREDENTIALS_FILE` environment variable since v1.228.0.
  Environment variable `ALICLOUD_SHARED_CREDENTIALS_FILE` has been deprecated since v1.228.0.
  If this is not set and `profile` is specified, "~/.aliyun/config.json" will be used.

* `profile` - (Optional, Available since v1.49.0) This is the Alibaba Cloud profile name as set in the shared credentials file.
  Can also be set with the `ALIBABA_CLOUD_PROFILE` environment variable since v1.228.0.
  Environment variable `ALICLOUD_PROFILE` has been deprecated since v1.228.0.

* `assume_role` - (Optional) One or more [`assume_role`](#assume_role) blocks, assumed in declaration order. A single block keeps the historical behavior.

* `assume_role_with_oidc` - (Optional, Available since v1.220.0) Configuration block for assuming an RAM role using an OIDC. See the [`assume_role_with_oidc`](#assume_role_with_oidc) section below. Only one `assume_role_with_oidc` block may be in the configuration.

* `credentials_uri` - (Optional, Available since v1.141.0) The URI of sidecar credentials service.
  Can also be set with the `ALIBABA_CLOUD_CREDENTIALS_URI` environment variable since v1.228.0.
  Environment variable `ALICLOUD_CREDENTIALS_URI` has been deprecated since v1.228.0.
  The provider requests this URI again before the returned STS token expires, so a rotating sidecar
  keeps a long-running apply authenticated. The refresh relies on the response carrying an RFC3339
  `Expiration` field; without it the credentials are read once at provider configuration.

* `endpoints` - (Optional) An [`endpoints`](#endpoints) block to support custom endpoints.

* `sign_version` - (Optional, Available since v1.215.0) A [`sign_version`](#sign_version) block to specify default and product-specific request signing. Only one block may be configured per provider instance.

* `skip_region_validation` - (Optional, Available since v1.52.0) Skip static validation of region ID. Used by users of alternative AlibabaCloud-like APIs or users w/ access to regions that are not public (yet).
  Can also be set with the `ALICLOUD_SKIP_REGION_VALIDATION` environment variable since v1.287.0.

* `features` - (Optional, Available since v1.289.0) A [`features`](#features) block that changes how certain resources behave. Only one `features` block may be in the configuration.

* `configuration_source` - (Optional, Available since v1.56.0) Use a string to mark a configuration file source, like `terraform-alicloud-modules/terraform-alicloud-ecs-instance` or `terraform-provider-alicloud/examples/vpc`.
The length should not more than 1024(Before 1.283.0, it should not more than 128. Before 1.207.2, it should not more than 64). Since the version 1.145.0, it supports to be set by environment variable `TF_APPEND_USER_AGENT`. See `Custom User-Agent Information`.

* `protocol` - (Optional, Available since v1.72.0) The Protocol of used by API request. Valid values: `HTTP` and `HTTPS`. Default to `HTTPS`.

* `client_read_timeout` - (Optional, Available since v1.125.0) The maximum timeout in millisecond second of the client read request. Default to `60000`. The value must be non-negative.

* `client_connect_timeout` - (Optional, Available since v1.125.0) The maximum timeout in millisecond second of the client connection server. Default to `60000`. The value must be non-negative.

* `max_retry_timeout` - (Optional, Available since v1.183.0) The maximum retry timeout in second of the request. Default to `0`.

* `source_ip` - (Optional, Available since v1.104.0) The source IP for the assume role invoking. Can also be set with the `ALIBABA_CLOUD_SOURCE_IP` or `ALICLOUD_SOURCE_IP` environment variable.

* `secure_transport` - (Optional, Available since v1.136.0) The security transport for the assume role invoking. Can also be set with the `ALIBABA_CLOUD_SECURE_TRANSPORT` or `ALICLOUD_SECURE_TRANSPORT` environment variable.

---

### `assume_role`

The provider accepts multiple `assume_role` blocks, and the declaration order
matters: the first block is the primary role assumption, and every following
block is a chained hop assumed with the session credentials produced by the
previous hop. See [Chained Role Assumption](#chained-role-assumption) above.
A configuration with a single block keeps the historical behavior: the
environment fallbacks apply when `role_arn` / `session_name` are omitted, the
session name defaults to `terraform`, and an explicitly empty `role_arn`
disables role switching. Omitting `role_arn` without any fallback is
rejected.

With a single block, `role_arn` can reference a role created in the same
apply, for example `role_arn = alicloud_ram_role.example.arn`. Until the
ARN is known, plan-time reads use the existing credentials. If the ARN is
known, the provider assumes that role with the arguments available during
planning. Make session policies available at plan time if they must restrict
those reads. Terraform supplies the resolved values at apply. Use
`depends_on` to defer a data source that needs the new role or its policy
attachment.

* `role_arn` - (Optional) The ARN of the role to assume. If ARN is set to an empty string, it does not perform role switching.
  Can be set with the `ALIBABA_CLOUD_ROLE_ARN` environment variable since v1.228.0 when the attribute is omitted;
  `ALICLOUD_ASSUME_ROLE_ARN` is its deprecated synonym since v1.228.0.
  Terraform executes configuration on account with provided credentials.
  These fallbacks apply to the first block only: every chained block must declare a non-empty
  `role_arn` of its own, known at configure time, and a first block that omits `role_arn` without
  any fallback is rejected.

* `policy` - (Optional) A more restrictive policy to apply to the temporary credentials. This gives you a way to further restrict the permissions for the resulting temporary
  security credentials. You cannot use the passed policy to grant permissions that are in excess of those allowed by the access policy of the role that is being assumed.

* `session_name` - (Optional) The session name to use when assuming the role. If omitted, `terraform` is passed to the AssumeRole call as session name.
  Can also be set with the `ALIBABA_CLOUD_ROLE_SESSION_NAME` environment variable since v1.228.0.
  Environment variable `ALICLOUD_ASSUME_ROLE_SESSION_NAME` has been deprecated since v1.228.0.
  Both environment variables apply to the first block only and only when `session_name` is omitted; a chained block that omits `session_name` uses `terraform`.

* `session_expiration` - (Optional) The time after which the established session for assuming role expires. Valid value range: [900-43200] seconds. Default to `3600` (in this case Alicloud use own default value). It supports environment variable `ALICLOUD_ASSUME_ROLE_SESSION_EXPIRATION`, which applies to the first block only.

* `external_id` - (Optional, Available since v1.207.1) The external ID of the RAM role.
  This parameter is provided by an external party and is used to prevent the confused deputy problem.
  The value must be 2 to 1,224 characters in length and can contain letters, digits, and the following special characters:`= , . @ : / - _`.

---

### `assume_role_with_oidc`

The `assume_role_with_oidc` configuration block supports the following arguments:

* `oidc_provider_arn` - (Required) ARN of the OIDC IdP. Can also be set with the `ALIBABA_CLOUD_OIDC_PROVIDER_ARN` environment variable.
* `role_arn` - (Required) ARN of the RAM Role to assume. Can also be set with the `ALIBABA_CLOUD_ROLE_ARN` environment variable.
* `oidc_token` - (Optional) Value of a RRSA security token from an OIDC Idp. One of `oidc_token` or `oidc_token_file` is required.
  Can also be set with the `ALIBABA_CLOUD_OIDC_TOKEN` environment variable.
  The token is exchanged for an STS token only once during provider configuration and is not refreshed afterwards;
  an apply that runs longer than the resulting STS session fails with `InvalidSecurityToken.Expired`. Prefer `oidc_token_file` for long applies.
* `oidc_token_file` - (Optional) File containing a RRSA security token from an OIDC. One of `oidc_token_file` or `oidc_token` is required.
  Can also be set with the `ALIBABA_CLOUD_OIDC_TOKEN_FILE` environment variable.
  The file is re-read and the role is re-assumed whenever the STS session is about to expire, so applies longer than one session are supported
  as long as the file keeps containing a valid OIDC token.
* `role_session_name` - (Optional) The session name to use when assuming the role. If omitted, `terraform` is passed to the AssumeRoleWithOIDC call as session name.
  Can also be set with the `ALIBABA_CLOUD_ROLE_SESSION_NAME` environment variable.
* `session_expiration` - (Optional) The validity period of the STS token. Unit: seconds. Defaults to `3600`. Valid value range: 900 to 3600.
* `policy` - (Optional) The policy that specifies the permissions of the returned STS token. You can use this parameter to grant the STS token fewer permissions than the permissions granted to the RAM role.

### `sign_version`

The `sign_version` configuration block applies to one provider instance. See [Custom Product Sign Version](#custom-product-sign-version) for an example.

* `default` - (Optional) Set to `v4` to sign supported API requests with V4 using the configured physical region. Set the product endpoints for your EO station. For regions outside the built-in region list, use `skip_region_validation = true`. Omitting this setting preserves existing signing behavior. Explicit `oss`, `sls` and `mns` settings override the default for their respective products. The `alicloud_fc_*` resources and data sources built on the FC 1.0 client are signed with V4 as well. Calls that still use a legacy SDK send its original signature to the endpoint. An endpoint that requires V4 can reject those calls.

* `oss` - (Optional) The signature version used by the OSS SDK client. Valid values: `v1`, `v4`. Starting from v1.278.0, the default value is changed from `v1` to `v4`; in earlier versions the default was `v1`. Set this field to `v1` explicitly if you need to keep using the legacy signature.

  -> **NOTE:** `v2` is no longer accepted starting from v1.278.0; the value will be treated as the default and the client will fall back to `v4`.

* `sls` - (Optional) The signature version used by the SLS (Log Service) SDK client. Valid values: `v1`, `v4`. Defaults to `v1`. Full v4 signature support across all `alicloud_sls_*` / `alicloud_log_*` resources is available since v1.276.0.

* `mns` - (Optional) The signature version used by the MNS message queue data plane requests. Valid values: `v1`, `v4`. Defaults to `v1`; setting `default = "v4"` (without an explicit `mns = "v1"`) signs the queue, topic, subscription and account-level (OpenService) operations of the deprecated `alicloud_mns_*` resources and data sources with V4. The `mns` (or `mns_endpoint`) endpoint and the provider `region` are used as the data plane endpoint and the physical signing region.

* `ecs` - (Optional) Overrides `default` for the ECS calls this provider makes (including the `alicloud_regions` data source). Valid values: `v1`, `v4`. Takes effect only when `default = "v4"`; with any other default the legacy `v1` signature is used.

* `cms` - (Optional) Overrides `default` for the CMS (Cloud Monitor) calls this provider makes (alarm contacts, contact groups and site monitors). Valid values: `v1`, `v4`. Takes effect only when `default = "v4"`; with any other default the legacy `v1` signature is used.

* `nas` - (Optional) Overrides `default` for the NAS calls this provider makes (including the open-service call of the `alicloud_nas_service` data source). Valid values: `v1`, `v4`. Takes effect only when `default = "v4"`; with any other default the legacy `v1` signature is used.

  -> **NOTE:** Unlike `oss` and `sls`, the `ecs`, `cms` and `nas` keys reject any other value at plan time — a misspelled version would otherwise silently fall back to the default signing path instead of the intended override.

* `ots` - (Optional) The signature version used by the OTS (Tablestore) request paths: the control plane, the REST data plane, the table client, and the tunnel client. Set `default = "v4"` to enable V4; set `ots = "v1"` to keep OTS on its legacy signature under that default. An explicit `ots = "v4"` requires `default = "v4"`. Valid values: `v1`, `v4`. Defaults to `v1`. Under `v4` the instance endpoint set in the `endpoints` block (`ots` key) or the deprecated `ots_endpoint` argument is also used for the REST data plane.

* `vpc` - (Optional) Overrides `default` for VPC requests, including cross-product VPC lookups. Set `v1` to keep legacy signing when `default = "v4"`, or `v4` to use V4. Other values fail validation.

### `features`

The `features` configuration block groups the arguments that change how a resource behaves, as opposed to which account, region or endpoint the provider talks to. Every argument in it is optional, so leaving the block out keeps the provider's default behavior. The arguments of this block have no environment variable equivalent, and can only be set in the `provider` block.

```terraform
provider "alicloud" {
  features {
    ecs_instance {
      replace_on_image_update = true
    }
  }
}
```

The following arguments are supported:

* `ecs_instance` - (Optional) An [`ecs_instance`](#features-ecs_instance) block that changes how the [`alicloud_instance`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/instance) resource behaves. Only one `ecs_instance` block may be in the configuration.

### `features-ecs_instance`

The `ecs_instance` configuration block applies to the [alicloud_instance](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/instance) resource only. The following arguments are supported:

* `replace_on_image_update` - (Optional) Whether a change to `image_id` is planned as a replacement of the instance instead of an in-place update. Defaults to `false`. Valid values:
  - `false`: The instance is stopped if it is running, its system disk is replaced with a new one created from the new image, and the instance is started again. It keeps its ID, its private IP address and its data disks, and `terraform plan` reports an in-place update.
  - `true`: The existing instance is destroyed and a new one is created from the new image, and `terraform plan` reports `forces replacement`.

  -> **NOTE:** The system disk is created anew from the image either way, so its data never survives an `image_id` change. Setting this argument to `true` gives up the instance ID, the private IP address and the data disks as well, and requires the instance to be destroyable: a `prevent_destroy` lifecycle rule turns the planned replacement into an error, the provider refuses to destroy an instance whose `instance_charge_type` is `PrePaid` unless `force_delete` is `true`, and ECS rejects the deletion itself while `deletion_protection` is `true`.

  -> **NOTE:** A new `image_id` that is not known until apply time, because it is read from a resource or a data source that has yet to be created, is applied in place: `terraform plan` cannot report a replacement for a value it does not have. Run `terraform apply` again after the new image exists to get the replacement.

### `endpoints`

-> **NOTE:** Due to certain API restrictions, the endpoints pointing to the area should be consistent with the `region_id`.

* `ecs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ECS endpoints.

* `rds` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom RDS endpoints.

* `slb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom SLB endpoints.

* `vpc` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom VPC and VPN endpoints.

* `ess` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Autoscaling endpoints.

* `oss` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom OSS endpoints.

* `ons` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Ons endpoints.

* `alikafka` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom AliKafka endpoints.

* `dns` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom DNS endpoints.

* `ram` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom RAM endpoints.

* `cs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Container Service endpoints.

* `cr` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Container Registry endpoints.

* `cdn` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom CDN endpoints.

* `kms` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom KMS endpoints.

* `ots` - (Optional) Use this to override the endpoint of the Table Store data requests. The endpoint is used exactly as given, so a custom DNS, CNAME, or reverse proxy endpoint such as `ots-proxy.example.com:8443/api` keeps its scheme, port, and path and is not modified; an endpoint that already addresses one instance must simply point at that instance. Two forms identify a shared regional host and are expanded for each instance instead: an endpoint containing the `{instance}` placeholder, so `https://{instance}.ots.example.com:8443/api` is used as `https://myinstance.ots.example.com:8443/api` for the instance `myinstance`, and the official regional shared host `{region}.ots.aliyuncs.com`, so `cn-hangzhou.ots.aliyuncs.com` is used as `myinstance.cn-hangzhou.ots.aliyuncs.com`. When this is not set, the endpoint is resolved from the `OTS_ENDPOINT` environment variable or the local endpoint file, and falls back to `{instance}.{region}.ots.aliyuncs.com` when neither provides one. Use `ots_openapi` to override the OTS openapi endpoint. Without it, the VPC attachment calls of `alicloud_ots_instance_attachment` fall back to this endpoint, and the instance lifecycle calls also fall back to it whenever it names a custom site and they sign with V4 (`sign_version` default `v4` with `ots` not overridden to `v1`; the legacy V1 chain has no such fallback), so a private deployment whose openapi is reachable only through the site keeps working with only `ots` set; the two shared regional host forms described above — the `{instance}` template and the official regional shared host — address the data plane only, so they do not move the openapi, which keeps resolving its default `tablestore.{region}.aliyuncs.com` host. Set `ots_openapi` to move all instance openapi calls to one host. When this endpoint is used as the OTS openapi fallback, only the host and an optional port are accepted, so path, query, fragment, and userinfo components are rejected with an error.

* `ots_openapi` - (Optional) Use this to override the endpoint of the OTS openapi requests, which are published under the `tablestore` product code. It's typically used to connect to custom Table Store openapi endpoints. Only the host and an optional port are used, so a URL scheme is ignored, path, query, fragment, and userinfo components are rejected with an error, and an IPv4 or IPv6 endpoint is used unchanged without any instance name prefix. The same host-only rule applies when the endpoint is resolved from the `OTS_ENDPOINT` or `TABLESTORE_ENDPOINT` environment variables, the local endpoint file, or the `ots` endpoint fallback, so those components are rejected there as well. The Table Store data requests use the `ots` endpoint instead.

* `cms` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Cloud Monitor endpoints.

* `pvtz` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Private Zone endpoints.

* `sts` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom STS endpoints.

* `log` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Log Service endpoints.

* `drds` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom DRDS endpoints.

* `dds` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom MongoDB endpoints.

* `gpdb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom GPDB endpoints.

* `kvstore` - (Optional, Deprecated) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom R-KVStore endpoints. Deprecated: use `r_kvstore` instead; this value still takes effect through the `r_kvstore` fallback when `r_kvstore` and `redisa` are not set.

* `polardb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom PolarDB endpoints.

* `fc` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Function Computing endpoints.

* `apigateway` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Api Gateway endpoints.

* `datahub` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Datahub endpoints.

* `mns` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom MNS endpoints.

* `location` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Location Service endpoints.

* `elasticsearch` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Elasticsearch endpoints.

* `nas` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom nas Service endpoints.

* `actiontrail` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom actiontrail Service endpoints.

* `bssopenapi` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom BSSOPENAPI endpoints.

* `ddoscoo` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Anti-DDoS Pro (DdosCoo) endpoints.

* `ddosbgp` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Anti-DDoS Pro (DdosBgp) endpoints.

* `emr` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom E-MapReduce (EMR) endpoints.

* `cas` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom CAS endpoints.

* `market` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Market endpoints.

* `adb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom AnalyticDB for MySQL (ADB) endpoints.

* `cbn` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom CEN endpoints.

* `maxcompute` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Max Compute endpoints.

* `dms_enterprise` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom DMS Enterprise endpoints.

* `cddc` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ApsaraDB for MyBase endpoints.

* `ehpc` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Elastic High Performance Computing endpoints.

* `hitsdb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Lindorm endpoints.

* `sddp` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Data Security Center endpoints.

* `sas` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Security Center endpoints.

* `dts` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Data Transmission endpoints.

* `ens` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ens endpoints.

* `alidfs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Apsara File Storage for HDFS endpoints.

* `arms` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Application Real-Time Monitoring Service endpoints.

* `bastionhost` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Bastion Host endpoints.

* `waf` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Web Application Firewall endpoints.

* `alb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Application Load Balancer endpoints.

* `hbr` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Hybrid Backup Recovery endpoints.

* `dataworkspublic` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Data Works endpoints.

* `cloudfw` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Cloud Firewall endpoints.

* `dm` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Direct Mail endpoints.

* `eais` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Elastic Accelerated Computing Instances endpoints.

* `dg` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Database Gateway endpoints.

* `imm` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Intelligent Media Management endpoints.

* `iot` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Internet of Things endpoints.

* `vod` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom VOD endpoints.

* `gds` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Graph Database endpoints.

* `swas` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Simple Application Server endpoints.

* `opensearch` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Open Search endpoints.

* `clickhouse` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Click House endpoints.

* `vs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Video Surveillance System endpoints.

* `quickbi` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Quick BI endpoints.

* `cloudsso` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Cloud SSO endpoints.

* `edas` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom EDAS endpoints.

* `dmsenterprise` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom DMS Enterprise endpoints.

* `servicemesh` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Service Mesh endpoints.

* `computenest` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom computenest endpoints.

* `beebot` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom beebot endpoints.

* `chatbot` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom chatbot endpoints.

* `eflo` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom eflo endpoints.

* `eflo_controller` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom efloctrl endpoints.

* `eflo_cnp` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `eflo_cnp` endpoints.

* `srvcatalog` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom srvcatalog endpoints.

* `servicecatalog` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom servicecatalog endpoints.

* `cloudfirewall` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudfirewall endpoints.

* `das` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom das endpoints.

* `bpstudio` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom bpstudio endpoints.

* `ebs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ebs endpoints.

* `nlb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom nlb endpoints.

* `cbs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cbs endpoints.

* `dbs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dbs endpoints.

* `vpcpeer` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom vpcpeer endpoints.

* `dysms` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dysms endpoints.

* `dysmsapi` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dysmsapi endpoints.

* `edasschedulerx` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom edasschedulerx endpoints.

* `schedulerx2` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom schedulerx2 endpoints.

* `ehs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ehs endpoints.

* `tag` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom tag endpoints.

* `ddosbasic` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ddosbasic endpoints.

* `antiddos_public` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `antiddos_public` endpoints.

* `smartag` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom smartag endpoints.

* `oceanbase` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom oceanbase endpoints.

* `oceanbasepro` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom oceanbasepro endpoints.

* `gaplus` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom gaplus endpoints.

* `edsuser` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom edsuser endpoints.

* `eds_user` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `eds_user` endpoints.

* `acr` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom acr endpoints.

* `imp` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom imp endpoints.

* `cloudauth` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudauth endpoints.

* `mhub` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom mhub endpoints.

* `quickbi_public` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `quickbi_public` endpoints.

* `gdb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom gdb endpoints.

* `dbfs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dbfs endpoints.

* `devopsrdc` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom devopsrdc endpoints.

* `swas_open` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `swas_open` endpoints.

* `selectdb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom selectdb endpoints.

* `dfs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dfs endpoints.

* `mscopensubscription` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom mscopensubscription endpoints.

* `dataworks_public` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `dataworks_public` endpoints.

* `hcs_sgw` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `hcs_sgw` endpoints.

* `cloudphone` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudphone endpoints.

* `redisa` - (Optional, Deprecated) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom R-KVStore endpoints. Deprecated: use `r_kvstore` instead; this value still takes effect through the `r_kvstore` fallback when `r_kvstore` is not set.

* `gwsecd` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom gwsecd endpoints.

* `ecd` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ecd endpoints.

* `scdn` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom scdn endpoints.

* `serverless` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom serverless endpoints.

* `sae` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom sae endpoints.

* `amqp` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom amqp endpoints.

* `onsproxy` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom onsproxy endpoints.

* `cds` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cds endpoints.

* `eventbridge` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `eventbridge_share` endpoints.

* `sgw` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom sgw endpoints.

* `quotas` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom quotas endpoints.

* `ims` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ims endpoints.

* `brain_industrial` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `brain_industrial` endpoints.

* `ressharing` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ressharing endpoints.

* `resourcesharing` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom resourcesharing endpoints.

* `ga` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ga endpoints.

* `privatelink` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom privatelink endpoints.

* `eipanycast` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom eipanycast endpoints.

* `fnf` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom fnf endpoints.

* `ros` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ros endpoints.

* `r_kvstore` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom R-KVStore endpoints. The deprecated `kvstore` and `redisa` keys are accepted aliases with lower precedence.

* `config` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom config endpoints.

* `dcdn` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dcdn endpoints.

* `mse` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom mse endpoints.

* `oos` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom oos endpoints.

* `eci` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom eci endpoints.

* `alidns` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom alidns endpoints.

* `resourcemanager` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom resourcemanager endpoints.

* `waf_openapi` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `waf_openapi` endpoints.

* `cassandra` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cassandra endpoints.

* `polardbx` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom polardbx endpoints.

* `fc_open` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `fc_open` endpoints.

* `cloudapi` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudapi endpoints.

* `apig` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom apig endpoints.

* `devops_rdc` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `devops_rdc` endpoints.

* `mns_open` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `mns_open` endpoints.

* `rocketmq` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom rocketmq endpoints.

* `paillmtrace` - (Optional) Use this to override the default PAI LLMTrace endpoint URL constructed from the `region`.

* `aiworkspace` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom aiworkspace endpoints.

* `vpcipam` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom vpcipam endpoints.

* `gwlb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom gwlb endpoints.

* `esa` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom esa endpoints.

## Testing

Credentials must be provided via the `ALIBABA_CLOUD_ACCESS_KEY_ID`, `ALIBABA_CLOUD_ACCESS_KEY_SECRET` and `ALIBABA_CLOUD_REGION` environment variables in order to run acceptance tests.
