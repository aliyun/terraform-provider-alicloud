---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_cross_cloud"
description: |-
    Provides a PolarDB cross cloud resource.
---

# alicloud_polardb_cross_cloud

This resource calls a PolarDB cross-cloud OpenAPI through the `ExecuteCrossCloudOpenAPI` proxy and stores the returned result as a snapshot in the Terraform state. It manages no backend object: the resource ID is the hash of `proxy_info`, changing `proxy_info` replaces the resource and re-executes the invocation, and removing the resource only removes it from the state.

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The proxied OpenAPI can be a write-class action. If the invocation succeeds on the remote side but the apply fails, the remote side effect is neither tracked nor rolled back by this resource; there is no operation to undo a proxied cross-cloud invocation. The invocation is retried automatically only on throttling rejections within the create timeout; network errors, timeouts and 5xx responses are not retried, so a write-class action whose response is lost after the request reached the remote side is not replayed, and this resource can neither detect nor undo that remote side effect. Prefer read-class actions for querying, and manage write-class side effects through their native resources.

## Example Usage

### Basic Usage

```terraform
resource "alicloud_polardb_cross_cloud" "default" {
  proxy_info = jsonencode({ "Action" : "DescribeDBClusters" })
}

output "proxy_result" {
  value     = jsondecode(alicloud_polardb_cross_cloud.default.proxy_data)
  sensitive = true
}
```

## Argument Reference

The following arguments are supported:

* `proxy_info` - (Required, ForceNew, Sensitive, String) The cross-cloud OpenAPI invocation information, in JSON format, for example `{"Action":"DescribeDBClusters"}`. It must be a JSON object; otherwise the plan fails with `Invalid proxy_info`. Changing this triggers a new invocation (resource replacement). It may carry credentials of the cross-cloud account, so the value is marked sensitive and is never written to debug logs.
* `timeouts` - (Optional, Object, Available since v2.8.0) see [timeouts](#timeouts) block.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource. It is the hash of `proxy_info`.
* `proxy_data` - (Sensitive, String) The result of the cross-cloud OpenAPI invocation, captured when the resource is created. It is a snapshot, is not refreshed and may carry cross-cloud account data.
* `request_id` - (String) The request ID of the cross-cloud OpenAPI invocation.

## Timeouts

The [timeouts](https://www.terraform.io/docs/configuration-0-11/resources.html#user-defined-timeouts) block allows you to specify [timeouts](https://www.terraform.io/docs/configuration-0-11/resources.html#user-defined-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when invoking the cross-cloud OpenAPI proxy.

## Import

PolarDB cross cloud resource cannot be imported: the ID is the hash of `proxy_info` and the invocation result snapshot cannot be recovered from it.
