---
subcategory: "CDN"
layout: "alicloud"
page_title: "Alicloud: alicloud_cdn_domain_new"
description: |-
  Provides a Alicloud CDN Domain resource.
---

# alicloud_cdn_domain_new

Provides a CDN Domain resource.

CDN domain name.

For information about CDN Domain and how to use it, see [What is Domain](https://www.alibabacloud.com/help/en/cdn/developer-reference/api-cdn-2018-05-10-addcdndomain).

-> **NOTE:** Available since v1.34.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cdn_domain_new&exampleId=79d927d9-05a3-f704-17a1-82b30ad6d691fcb6716b&activeTab=example&spm=docs.r.cdn_domain_new.0.79d927d905&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_cdn_domain_new" "default" {
  scope       = "overseas"
  domain_name = "mycdndomain-${random_integer.default.result}.alicloud-provider.cn"
  cdn_type    = "web"
  sources {
    type     = "ipaddr"
    content  = "1.1.1.1"
    priority = 20
    port     = 80
    weight   = 15
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cdn_domain_new&spm=docs.r.cdn_domain_new.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `cdn_type` - (Required, ForceNew, String) Cdn type of the accelerated domain. Supported values:
  - `web`: Web.
  - `download`: Download.
  - `video`: Video.
* `certificate_config` - (Optional, Computed, List) Certificate configuration See [`certificate_config`](#certificate_config) below.
* `check_url` - (Optional, String, Available since v1.206.0) Health test URL.
* `domain_name` - (Required, ForceNew, String) Name of the accelerated domain. This name without suffix can have a string of 1 to 63 characters, must contain only alphanumeric characters or "-", and must not begin or end with "-", and "-" must not in the 3th and 4th character positions at the same time. Suffix `.sh` and `.tel` are not supported.
* `env` - (Optional, String, Available since v1.236.0, Deprecated since v2.8.0) Whether to issue a certificate in grayscale. The `Env` parameter was removed from the CDN OpenAPI definition on 2025-06-24 and is accepted without validation by the API; the attribute is retained for backward compatibility. See [SetCdnDomainSSLCertificate](https://www.alibabacloud.com/help/en/cdn/developer-reference/api-cdn-2018-05-10-setcdomainsslcertificate).
* `resource_group_id` - (Optional, Computed, String, Available since v1.67.0) The ID of the resource group.
* `scope` - (Optional, Computed, String) Scope of the accelerated domain. Valid values are `domestic`, `overseas`, `global`. Default value is `domestic`. This parameter's setting is valid Only for the international users and domestic L3 and above users.
  - `domestic`: Mainland China only.
  - `overseas`: Global (excluding Mainland China).
  - `global`: global.
  The default value is `domestic`.

  -> **NOTE:** From version 1.236.0, `scope` can be modified.
* `sources` - (Required, Set) The source address list of the accelerated domain. Defaults to `null`. See [`sources`](#sources) below.
* `status` - (Optional, Computed, String) The status of the resource, valid values: `online`, `offline`.
* `tags` - (Optional, Map, Available since v1.55.2) The tag of the resource
* `verify_domain_owner` - (Optional, Bool) Whether to verify ownership of the root domain before creating the accelerated domain. Default value is `false`. Set it to `true` when the root domain has not been verified in CDN yet, otherwise creation fails with `DomainNotRegistration`. The verification record must be prepared before apply; see the NOTE below.
* `verify_type` - (Optional, String) The method used to verify ownership of the root domain, used only when `verify_domain_owner` is `true`. Defaults to `dnsCheck`. Valid values: `dnsCheck` and `fileCheck`. Setting `verify_type` without setting `verify_domain_owner` is rejected at plan time.

  -> **NOTE:** Before applying with `verify_domain_owner = true`, the verification content must be configured at the root domain, otherwise creation keeps retrying until the create timeout and then fails with an error naming the root domain:
  - For `dnsCheck`, add a TXT record at the root domain (`RootDomain`): the record host is the `verifyKey` returned by [DescribeDomainVerifyData](https://www.alibabacloud.com/help/en/cdn/developer-reference/api-cdn-2018-05-10-describedomainverifydata) (or shown on the console domain-verification page, e.g. `verification`) and the record value is the `verifyCode` (e.g. `verify_xxx`).
  - For `fileCheck`, host the verification file returned by [DescribeVerifyContent](https://www.alibabacloud.com/help/en/cdn/developer-reference/api-cdn-2018-05-10-describeverifycontent) at `http://<root_domain>/verification.html`.

  The verification content is account-specific: query it with the same account that owns the CDN domain, on the console domain-verification page or with the CLI (`aliyun cdn DescribeDomainVerifyData --DomainName <root_domain>` for the TXT record, `aliyun cdn DescribeVerifyContent --DomainName <root_domain>` for the verification file).

The `dnsCheck` TXT record can be managed with the `alicloud_alidns_record` resource; replace `domain_name`, `rr` and `value` with the `RootDomain`, `verifyKey` and `verifyCode` of your own domain:

```terraform
resource "alicloud_alidns_record" "verify" {
  domain_name = "example.com"
  rr          = "verification"
  type        = "TXT"
  value       = "verify_xxx"
}
```

  -> **NOTE:** `verify_domain_owner` and `verify_type` only take effect at creation. Changing them on an existing resource does not re-trigger the ownership verification.

---

### `certificate_config`

The certificate_config supports the following:

* `cert_id` - (Optional, Computed, String, Available since v1.206.0) The ID of the certificate. It takes effect only when CertType = cas.
* `cert_name` - (Optional, Computed, String) Certificate name, only flyer names are supported.
* `cert_region` - (Optional, Computed, String, Available since v1.206.0) The certificate region, which takes effect only when CertType = cas, supports cn-hangzhou (domestic) and ap-southeast-1 (International), and is cn-hangzhou by default.
* `cert_type` - (Optional, Computed, String) Certificate type. Valid values:
  - `upload`: upload certificate.
  - `cas`: Cloud Shield certificate.
  - `free`: free certificate.
  > If the certificate type is **cas**, **PrivateKey** does not need to pass parameters.
* `private_key` - (Optional, Sensitive, String) The content of the private key. If the certificate is not enabled, you do not need to enter the content of the private key. To configure the certificate, enter the content of the private key.
* `server_certificate` - (Optional, Computed, Sensitive, String) The content of the security certificate. If the certificate is not enabled, you do not need to enter the content of the security certificate. Please enter the content of the certificate to configure the certificate.
* `server_certificate_status` - (Optional, String) Whether the HTTPS certificate is enabled. Defaults to `on`. Valid values:
  - `on`: enabled.
  - `off` : not enabled.

---

### `sources`

The sources supports the following:

* `content` - (Optional, String) The address of source. Valid values can be ip or doaminName. Each item's `content` can not be repeated.
* `port` - (Optional, Int) The port of source. Valid values are `443` and `80`. Default value is `80`.
* `priority` - (Optional, Int) Priority of the source. Valid values are `0` and `100`. Default value is `20`.
* `type` - (Optional, String) The type of the source. Valid values are `common`, `domain`, `ipaddr`, `oss`.
* `weight` - (Optional, Int) Weight of the source. Valid values are from `0` to `100`. Default value is `10`, but if type is `ipaddr`, the value can only be `10`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above. It is the same as the `domain_name`.
* `cname` - (String) The CNAME domain name corresponding to the accelerated domain name.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 15 mins) Used when create the Domain.
* `delete` - (Defaults to 15 mins) Used when delete the Domain.
* `update` - (Defaults to 15 mins) Used when update the Domain.

## Import

CDN Domain can be imported using the id, e.g.

```shell
$ terraform import alicloud_cdn_domain_new.example <id>
```
