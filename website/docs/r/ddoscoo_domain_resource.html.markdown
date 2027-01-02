---
subcategory: "Anti-DDoS Pro (DdosCoo)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ddoscoo_domain_resource"
description: |-
  Provides a Alicloud Ddos Coo Domain Resource resource.
---

# alicloud_ddoscoo_domain_resource

Provides a Ddos Coo Domain Resource resource.

For information about Ddos Coo Domain Resource and how to use it, see [What is Domain Resource](https://www.alibabacloud.com/help/en/anti-ddos/anti-ddos-pro-and-premium/developer-reference/api-ddoscoo-2020-01-01-createdomainresource).

-> **NOTE:** Available since v1.123.0.

-> **NOTE:** Upgrading the provider adds calls to additional `yundun-ddoscoo:Describe*`, `yundun-ddoscoo:Config*`, `yundun-ddoscoo:Modify*`, `yundun-ddoscoo:Enable*` and `yundun-ddoscoo:Disable*` actions, including `yundun-ddoscoo:ModifyWebIpSetSwitch`, `yundun-ddoscoo:EnableWebCC`, `yundun-ddoscoo:DisableWebCC`, `yundun-ddoscoo:EnableWebAccessLogConfig` and `yundun-ddoscoo:DisableWebAccessLogConfig`. Make sure that the RAM role used by Terraform has these permissions.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ddoscoo_domain_resource&exampleId=747dbf60-9e94-3f21-e0a9-2fae035dcaece1b3ac9e&activeTab=example&spm=docs.r.ddoscoo_domain_resource.0.747dbf609e&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "tf-example"
}
variable "domain" {
  default = "tf-example.alibaba.com"
}

resource "alicloud_ddoscoo_instance" "default" {
  name              = var.name
  bandwidth         = "30"
  base_bandwidth    = "30"
  service_bandwidth = "100"
  port_count        = "50"
  domain_count      = "50"
  period            = "1"
  product_type      = "ddoscoo"
}

resource "alicloud_ddoscoo_domain_resource" "default" {
  domain       = var.domain
  rs_type      = 0
  instance_ids = [alicloud_ddoscoo_instance.default.id]
  real_servers = ["177.167.32.11"]
  https_ext    = <<-EOF
    {
    "Http2": 1,
    "Http2https": 0,
    "Https2http": 0
  }
  EOF
  proxy_types {
    proxy_ports = [443]
    proxy_type  = "https"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ddoscoo_domain_resource&spm=docs.r.ddoscoo_domain_resource.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `ai_mode` - (Optional, Computed, String, Available since v1.270.0) the mode of the Intelligent Protection policy. Valid values: `watch`, `defense`.
  - `watch`: the Warning mode
  - `defense`: the Defense mode
* `ai_template` - (Optional, Computed, String, Available since v1.270.0) the level of the Intelligent Protection policy. Valid values: `level30`, `level60`, `level90`.
  - `level30`: the Low level
  - `level60`: the Normal level
  - `level90`: the Strict level
* `black_list` - (Optional, Set, Available since v1.270.0) ip blacklist
* `bw_list_enable` - (Optional, Computed, Int, Available since v1.270.0) The status of the blacklist and whitelist feature. Valid values:
  - `0`: Disabled
  - `1`: Enabled
* `cc_global_switch` - (Optional, Computed, String, Available since v1.270.0) CC safety protection switch. Valid values: `close`, `open`.
* `cert` - (Optional, Sensitive, String, Available since v1.231.0) The private key of the certificate that you want to associate. This parameter must be used together with the CertName and Cert parameters.

  -> **NOTE:**   If you specify a value for the CertName, Cert, and Key parameters, you do not need to specify a value for the CertId parameter.

* `cert_identifier` - (Optional, Sensitive, String, Available since v1.231.0) The name of the certificate.

  -> **NOTE:**   You can specify the name of the certificate that you want to associate. From version 1.249.0, `cert_identifier` is in the "CertificateID-RegionId" format. For example, if the ID of the certificateId is `123`, and the region ID is `cn-hangzhou`, the value of the `cert_identifier` is `123-cn-hangzhou`.

* `cert_name` - (Optional, Computed, String, Available since v1.231.0) The public key of the certificate that you want to associate. This parameter must be used together with the CertName and Key parameters.

  -> **NOTE:**   If you specify a value for the CertName, Cert, and Key parameters, you do not need to specify a value for the CertId parameter.

* `cert_region` - (Optional, Sensitive, String, Available since v1.231.0) The region of the certificate. `cn-hangzhou` and `ap-southeast-1` are supported. The default value is `cn-hangzhou`.
* `custom_ciphers` - (Optional, Set, Available since v1.281.0) A custom list of cipher suites for TLS 1.2 and earlier versions.
* `custom_headers` - (Optional, Computed, String, Available since v1.261.0) The key-value pair of the custom header. The key specifies the header name, and the value specifies the header value. You can specify up to five key-value pairs. The key-value pairs can be up to 200 characters in length.
  Take note of the following items:
  - Do not use the following default HTTP headers:
  - `X-Forwarded-ClientSrcPort`: This header is used to obtain the source ports of clients that access Anti-DDoS Proxy (a Layer 7 proxy).
  - `X-Forwarded-ProxyPort`: This header is used to obtain the ports of listeners that access Anti-DDoS Proxy (a Layer 7 proxy).
  - `X-Forwarded-For`: This header is used to obtain the IP addresses of clients that access Anti-DDoS Proxy (a Layer 7 proxy).
  - Do not use standard HTTP headers or specific widely used custom HTTP headers. The standard HTTP headers include Host, User-Agent, Connection, and Upgrade, and the widely used custom HTTP headers include X-Real-IP, X-True-IP, X-Client-IP, Web-Server-Type, WL-Proxy-Client-IP, eEagleEye-RpcID, EagleEye-TraceID, X-Forwarded-Cluster, and X-Forwarded-Proto. If the preceding headers are used, the original content of the headers is overwritten.
* `domain` - (Required, ForceNew, String) The domain name for which you want to configure the Static Page Caching policy.

  -> **NOTE:**  You can call the [DescribeDomains](https://www.alibabacloud.com/help/en/doc-detail/91724.html) operation to query all the domain names that are added to Anti-DDoS Pro or Anti-DDoS Premium.

* `https_ext` - (Optional, Computed, String) The advanced HTTPS settings. This parameter takes effect only when the value of the `ProxyType` parameter includes `https`. The value is a string that consists of a JSON struct. The JSON struct contains the following fields:

  - `Http2https`: specifies whether to turn on Enforce HTTPS Routing. This field is optional and must be an integer. Valid values: `0` and `1`. The value 0 indicates that Enforce HTTPS Routing is turned off. The value 1 indicates that Enforce HTTPS Routing is turned on. The default value is 0.

    If your website supports both HTTP and HTTPS, this feature meets your business requirements. If you enable this feature, all HTTP requests to access the website are redirected to HTTPS requests on the standard port 443.

  - `Https2http`: specifies whether to turn on Enable HTTP. This field is optional and must be an integer. Valid values: `0` and `1`. The value 0 indicates that Enable HTTP is turned off. The value 1 indicates that Enable HTTP is turned on. The default value is 0.

    If your website does not support HTTPS, this feature meets your business requirements If this feature is enabled, all HTTPS requests are redirected to HTTP requests and forwarded to origin servers. This feature can redirect WebSockets requests to WebSocket requests. Requests are redirected over the standard port 80.

  - `Http2`: specifies whether to turn on Enable HTTP/2. This field is optional. Data type: integer. Valid values: `0` and `1`. The value 0 indicates that Enable HTTP/2 is turned off. The value 1 indicates that Enable HTTP/2 is turned on. The default value is 0.

    After you turn on the switch, HTTP/2 is used. When `http2_enable` is configured, `http2_enable` takes precedence over this field.
* `instance_ids` - (Required, Set) InstanceIds
* `key` - (Optional, Sensitive, String) The globally unique ID of the certificate. The value is in the "Certificate ID-cn-hangzhou" format. For example, if the ID of the certificate is 123, the value of the CertIdentifier parameter is 123-cn-hangzhou.

  -> **NOTE:**   You can specify only one of this parameter and the CertId parameter.

* `ocsp_enabled` - (Optional, Bool, Available since v1.208.0) Specifies whether to enable the OCSP feature. Valid values:
  - `true`: Opened
  - `false`: Not enabled
* `proxy_types` - (Required, Set) Protocol type and port number information. See [`proxy_types`](#proxy_types) below.
* `real_servers` - (Required, Set, Available since v1.231.0) Server address information of the source station.
* `rs_type` - (Required, Int) The address type of the origin server. Valid values:

  - `0`: IP address

  - `1`: domain name

    If you deploy proxies, such as a Web Application Firewall (WAF) instance, between the origin server and the Anti-DDoS Pro or Anti-DDoS Premium instance, set the value to 1. If you use the domain name, you must enter the address of the proxy, such as the CNAME of WAF.
* `ssl13_enabled` - (Optional, Bool, Available since v1.281.0) Specifies whether to enable TLS 1.3. Valid values:
  - `true`: indicates that it is enabled.
  - `false`: indicates that it is not enabled.
* `ssl_ciphers` - (Optional, Computed, String, Available since v1.281.0) The type of cipher suite. Valid values:
  - `all`: All supported cipher suites, including both strong and weak cipher suites.
  - `improved`: (Available since v1.282.0) The enhanced cipher suites.
  - `strong`: The strong cipher suites.
  - `default`: The default cipher suites, which include only strong cipher suites.
* `ssl_protocols` - (Optional, Computed, String, Available since v1.281.0) The TLS protocol version. Valid values:
  - `tls1.0`: Sets the minimum supported version to TLS 1.0.
  - `tls1.1`: Sets the minimum supported version to TLS 1.1.
  - `tls1.2`: Sets the minimum supported version to TLS 1.2.
* `tls13_custom_ciphers` - (Optional, Set, Available since v1.281.0) A custom list of cipher suites for TLS 1.3.
* `white_list` - (Optional, Set, Available since v1.270.0) IP whitelist list.
* `access_mode` - (Optional, Computed, Int, Available since v2.9.0) The access mode of the website business. Valid values: `0` (A record), `1` (Anti-DDoS Pro mode) and `2` (origin mode).
* `ai_rule_enable` - (Optional, Computed, Int, Available since v2.9.0) Specifies whether to enable the AI intelligent protection switch. Valid values: `0` (disabled) and `1` (enabled).
* `area_block` - (Optional, Computed, Set, Available since v2.9.0) The regions that are blocked for the domain. Valid values are region codes such as `CN-310000` and `OVERSEAS-US`. An empty set disables region blocking for the domain.
* `area_block_enable` - (Optional, Computed, Int, Available since v2.9.0) Specifies whether to enable region blocking for the domain. Valid values: `0` (disabled) and `1` (enabled).
* `cc_enable` - (Optional, Computed, Int, Available since v2.9.0) Specifies whether to enable frequency control (CC protection) for the domain. Valid values: `0` (disabled) and `1` (enabled). This is different from `cc_global_switch`.
* `cname_reuse` - (Optional, Computed, List, Available since v2.9.0) The CNAME reuse configuration for the domain. This feature is available only for non-China-mainland sites. To disable CNAME reuse, set `enable` to `0`; removing the block leaves the remote setting unchanged. See [`cname_reuse`](#cname_reuse) below.
* `downstream_keepalive` - (Optional, Computed, Int, Available since v2.9.0) The idle timeout of the keep-alive connection between clients and Anti-DDoS Pro, in seconds.
* `http2_enable` - (Optional, Computed, Int, Available since v2.9.0) Specifies whether to enable HTTP/2 for the domain. Valid values: `0` (disabled) and `1` (enabled). This feature is available only in China mainland. When both `http2_enable` and the `Http2` field of `https_ext` are configured, `http2_enable` takes precedence and the `Http2` value in `https_ext` is ignored.
* `l7_rs_policy` - (Optional, Computed, List, Available since v2.9.0) The origin load balancing policy for the domain. See [`l7_rs_policy`](#l7_rs_policy) below.
* `precise_access_enable` - (Optional, Computed, Int, Available since v2.9.0) Specifies whether to enable precise access control for the domain. Valid values: `0` (disabled) and `1` (enabled).
* `upstream_keepalive` - (Optional, Computed, List, Available since v2.9.0) The upstream keep-alive settings. See [`upstream_keepalive`](#upstream_keepalive) below.
* `upstream_retry` - (Optional, Computed, Int, Available since v2.9.0) Specifies whether to enable origin retry. Valid values: `0` (disabled) and `1` (enabled).
* `web_access_log_enable` - (Optional, Computed, Int, Available since v2.9.0) Specifies whether to enable full log analysis for the domain. Valid values: `0` (disabled) and `1` (enabled).

---

### `proxy_types`

The proxy_types supports the following:

* `proxy_ports` - (Required, Set) The port numbers.
* `proxy_type` - (Optional, String) The type of the protocol. Valid values:

  - `http`
  - `https`
  - `websocket`
  - `websockets`

---

### `cname_reuse`

The `cname_reuse` object supports the following:

* `cname` - (Optional, Computed, String, Available since v2.9.0) The CNAME value that you want to reuse.
* `enable` - (Optional, Computed, Int, Available since v2.9.0) Specifies whether to enable CNAME reuse. Valid values: `0` (disabled) and `1` (enabled).

---

### `l7_rs_policy`

The `l7_rs_policy` object supports the following:

* `attributes` - (Optional, Computed, Set, Available since v2.9.0) The origin server parameter settings. See [`attributes`](#l7_rs_policy-attributes) below.
* `proxy_mode` - (Required, String, Available since v2.9.0) The origin load balancing algorithm. Valid values: `ip_hash` (IP hash), `rr` (round robin) and `least_time` (least time). The API may return `weight_ip_hash` for `ip_hash`.

---

### `l7_rs_policy-attributes`

The `l7_rs_policy-attributes` object supports the following:

* `connect_timeout` - (Optional, Int, Available since v2.9.0) The connection timeout in seconds. Valid values: `1` to `10`. Default value: `5`.
* `fail_timeout` - (Optional, Int, Available since v2.9.0) The failover time in seconds. Valid values: `1` to `3600`. Default value: `10`.
* `max_fails` - (Optional, Int, Available since v2.9.0) The maximum number of failures. Valid values: `1` to `10`. Default value: `3`.
* `mode` - (Optional, String, Available since v2.9.0) The active or backup flag of the origin server. Valid values: `active` (primary) and `backup` (secondary). Default value: `active`.
* `read_timeout` - (Optional, Int, Available since v2.9.0) The read timeout in seconds. Valid values: `10` to `300`. Default value: `120`.
* `real_server` - (Required, String, Available since v2.9.0) The origin server address.
* `send_timeout` - (Optional, Int, Available since v2.9.0) The write timeout in seconds. Valid values: `10` to `300`. Default value: `120`.
* `weight` - (Optional, Int, Available since v2.9.0) The weight of the origin server. Valid values: `1` to `100`. Default value: `100`. This parameter takes effect only when `proxy_mode` is set to `rr` or `ip_hash`.

---

### `upstream_keepalive`

The `upstream_keepalive` object supports the following:

* `enabled` - (Required, Bool, Available since v2.9.0) Specifies whether to enable upstream keep-alive.
* `keepalive_requests` - (Required, Int, Available since v2.9.0) The number of requests that can be reused on a keep-alive connection.
* `keepalive_timeout` - (Required, Int, Available since v2.9.0) The idle timeout of keep-alive connections in seconds.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `cname` - (String) The CNAME address to query.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Domain Resource.
* `delete` - (Defaults to 5 mins) Used when delete the Domain Resource.
* `update` - (Defaults to 5 mins) Used when update the Domain Resource.

## Import

Ddos Coo Domain Resource can be imported using the id, e.g.

```shell
$ terraform import alicloud_ddoscoo_domain_resource.example <id>
```
