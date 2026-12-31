---
subcategory: "Web Application Firewall(WAF)"
layout: "alicloud"
page_title: "Alicloud: alicloud_wafv3_cloud_resource"
description: |-
  Provides a Alicloud WAF V3 Cloud Resource resource.
---

# alicloud_wafv3_cloud_resource

Provides a WAF V3 cloud resource. The resource adds an existing cloud product to WAF 3.0 with [CreateCloudResource](https://www.alibabacloud.com/help/en/waf/web-application-firewall-3-0/developer-reference/api-waf-openapi-2021-10-01-createcloudresource).

For a domain that is already protected by Anti-DDoS, set `listen.resource_product` to `ddos` and `listen.domain` to that domain. WAF inspects the traffic inside Anti-DDoS and does not change DNS or add a CNAME. The domain and the WAF instance must belong to the same Alibaba Cloud account, and the domain must already be associated with an Anti-DDoS instance. See [Add a DDoS domain to WAF](https://www.alibabacloud.com/help/en/waf/web-application-firewall-3-0/user-guide/add-a-ddos-domain-to-waf).

-> **NOTE:** Available since v1.295.0.

## Example Usage

### Add a DDoS-protected domain

```terraform
data "alicloud_wafv3_instances" "default" {}

resource "alicloud_wafv3_cloud_resource" "ddos" {
  instance_id = data.alicloud_wafv3_instances.default.ids.0

  listen {
    resource_product = "ddos"
    domain           = "www.example.com"
  }
}
```

### Add a Layer-7 CLB listener

```terraform
resource "alicloud_wafv3_cloud_resource" "clb" {
  instance_id = data.alicloud_wafv3_instances.default.ids.0

  listen {
    resource_product     = "clb7"
    resource_instance_id = "lb-bp1example"
    resource_region_id   = "cn-hangzhou"
    port                 = 443
    protocol             = "https"
    tls_version          = "tlsv1.2"
    enable_tlsv3         = true
    http2_enabled        = true

    certificates {
      certificate_id = "123-cn-hangzhou"
      applied_type   = "default"
    }
  }

  redirect {
    xff_header_mode = 1
    read_timeout    = 120
    write_timeout   = 120
    keepalive       = true
  }
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, ForceNew) The ID of the WAF instance.
* `listen` - (Required, List) The listener settings. Only one block is supported. See [`listen`](#listen) below.
* `owner_user_id` - (Optional, ForceNew) The ID of the account that owns the cloud resource. Use this argument when the resource belongs to a member account.
* `redirect` - (Optional, List) The forwarding settings. Only one block is supported. See [`redirect`](#redirect) below.
* `resource_manager_resource_group_id` - (Optional, ForceNew, Computed) The ID of the resource group.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource. You can specify up to 20 tags.

### `listen`

The listen supports the following:

* `resource_product` - (Required, ForceNew) The cloud product. Valid values: `ecs`, `clb4`, `clb7`, `nlb`, and `ddos`.
* `domain` - (Optional, ForceNew) The domain name to protect. This argument is required when `resource_product` is `ddos`. Leave it empty for ECS, CLB, and NLB.
* `resource_instance_id` - (Optional, ForceNew, Computed) The ID of the ECS, CLB, or NLB instance. This argument is required when `resource_product` is `ecs`, `clb4`, `clb7`, or `nlb`.
* `port` - (Optional, ForceNew, Computed, Int) The listener port. Valid values: `1` to `65535`.
* `protocol` - (Optional, Computed) The listener protocol. Valid values: `http` and `https`. `ModifyCloudResource` requires this argument when `listen` or `redirect` is changed after the resource is created.
* `resource_region_id` - (Optional, ForceNew, Computed) The region ID of the cloud product. Set this argument when the instance has not been synchronized to WAF.
* `tls_version` - (Optional) The TLS version. Valid values: `tlsv1`, `tlsv1.1`, `tlsv1.2`, and `tlsv1.3`.
* `enable_tlsv3` - (Optional) Whether TLS 1.3 is enabled. Set this argument to `true` when `tls_version` is `tlsv1.3`.
* `cipher_suite` - (Optional, Int) The cipher suite type. Valid values: `1` for all cipher suites, `2` for strong cipher suites, and `99` for custom cipher suites.
* `custom_ciphers` - (Optional, Set) The custom cipher suites. This argument is used only when `cipher_suite` is `99`.
* `http2_enabled` - (Optional) Whether HTTP/2 is enabled.
* `certificates` - (Optional, Set) The HTTPS certificates. See [`certificates`](#listen-certificates) below.

### `listen-certificates`

The certificates support the following:

* `certificate_id` - (Required) The certificate ID in SSL Certificate Service.
* `applied_type` - (Optional) The certificate role. Valid values: `default` and `extension`.

### `redirect`

The redirect supports the following:

* `request_headers` - (Optional, Set) Request headers added to traffic that passes through WAF. You can specify up to five headers. See [`request_headers`](#redirect-request_headers) below.
* `xff_header_mode` - (Optional, Int) How WAF obtains the client IP address. Valid values:
  - `0`: traffic reaches WAF without another Layer-7 proxy.
  - `1`: WAF reads the first value of `X-Forwarded-For`.
  - `2`: WAF reads a custom header from `xff_headers`.
  - `3`: WAF reads the client IP from the Proxy Protocol header.
* `xff_headers` - (Optional, Set) Custom headers used when `xff_header_mode` is `2`.
* `read_timeout` - (Optional, Int) The read timeout, in seconds. Valid values: `1` to `3600`.
* `write_timeout` - (Optional, Int) The write timeout, in seconds. Valid values: `1` to `3600`.
* `keepalive` - (Optional) Whether persistent connections are enabled.
* `keepalive_requests` - (Optional, Int) The number of requests that can reuse one persistent connection. Valid values: `60` to `1000`.
* `keepalive_timeout` - (Optional, Int) The idle timeout of a persistent connection, in seconds. Valid values: `10` to `3600`.
* `xff_proto` - (Optional) Whether WAF passes its protocol through `X-Forwarded-Proto`.
* `max_body_size` - (Optional, Int) The maximum request body size, in GB. Valid values: `2` to `10`. This argument is available for the Ultimate edition.

### `redirect-request_headers`

The request_headers support the following:

* `key` - (Required) The request header name.
* `value` - (Required) The request header value.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID. The value is `<instance_id>:<cloud_resource_id>`.
* `cloud_resource_id` - The ID generated by WAF for the added cloud resource.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when adding the cloud resource to WAF.
* `update` - (Defaults to 5 mins) Used when updating the cloud resource.
* `delete` - (Defaults to 5 mins) Used when removing the cloud resource from WAF.

## Import

WAF V3 cloud resources can be imported using the ID, e.g.

```shell
$ terraform import alicloud_wafv3_cloud_resource.example <instance_id>:<cloud_resource_id>
```
