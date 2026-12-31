---
subcategory: "Function Compute Service (FC)"
layout: "alicloud"
page_title: "Alicloud: alicloud_fc_custom_domains"
description: |-
    Provides a list of FC custom domains to the user.
---

# alicloud_fc_custom_domains

This data source provides the Function Compute custom domains of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.98.0

## Example Usage

```terraform
data "alicloud_fc_custom_domains" "fc_domains" {
  name_regex = "sample-fc-custom-domain"
}

output "first_fc_custom_domain_name" {
  value = length(data.alicloud_fc_custom_domains.fc_domains.domains) > 0 ? data.alicloud_fc_custom_domains.fc_domains.domains.0.domain_name : null
}
```

When the filter matches no custom domain, `domains` is an empty list and `first_fc_custom_domain_name` is `null`.

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of functions ids.
* `name_regex` - (Optional, String) A regex string to filter results by Function Compute custom domain name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of custom domain ids.
* `names` - (List) A list of custom domain names.
* `domains` - A list of custom domains.

---

### `domains`

The domains supports the following attributes:

* `id` - (String) The custom domain id, same as domain name.
* `domain_name` - (String) The custom domain name.
* `protocol` - (String) The custom domain protocol.
* `account_id` - (String) The account id.
* `api_version` - (String) The API version of the Function Compute service.
* `created_time` - (String) The created time of the custom domain.
* `last_modified_time` - (String) The last modified time of the custom domain.
* `route_config` - The configuration of domain route, mapping the path and Function Compute function.
* `cert_config` - The configuration of HTTPS certificate.

---

### `domains-route_config`

The route_config supports the following attributes:

* `path` - (String) The path that requests are routed from.
* `service_name` - (String) The name of the Function Compute service that requests are routed to.
* `function_name` - (String) The name of the Function Compute function that requests are routed to.
* `qualifier` - (String) The version or alias of the Function Compute service that requests are routed to. For example, qualifier v1 indicates that the requests are routed to the version 1 Function Compute service.
* `methods` - (List) The requests of the specified HTTP methos are routed from. Valid method: GET, POST, DELETE, HEAD, PUT and PATCH. For example, "GET, HEAD" methods indicate that only requests from GET and HEAD methods are routed.

---

### `domains-cert_config`

The cert_config supports the following attributes:

* `cert_name` - (String) The name of the certificate.
* `certificate` - (String) Certificate data of the HTTPS certificates, follow the `pem`.
