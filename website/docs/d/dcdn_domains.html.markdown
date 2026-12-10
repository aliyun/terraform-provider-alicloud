---
subcategory: "DCDN"
layout: "alicloud"
page_title: "Alicloud: alicloud_dcdn_domains"
sidebar_current: "docs-alicloud-dcdn-domains"
description: |-
  Provides a collection of DCDN Domains to the specified filters.
---

# alicloud_dcdn_domains

Provides a collection of DCDN Domains to the specified filters.

-> **NOTE:** Available since v1.94.0.

## Example Usage

```terraform
data "alicloud_dcdn_domains" "example" {
  ids = ["example.com"]
}

output "domain_id" {
  value = data.alicloud_dcdn_domains.example.domains.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list ids of DCDN Domain.
* `name_regex` - (Optional, String) A regex string to filter results by the DCDN Domain.
* `change_end_time` - (Optional, String) The end time of the update. Specify the time in the ISO 8601 standard in the `yyyy-MM-ddTHH:mm:ssZ` format. The time must be in UTC.
* `change_start_time` - (Optional, String) The start time of the update. Specify the time in the ISO 8601 standard in the `yyyy-MM-ddTHH:mm:ssZ` format. The time must be in UTC.
* `check_domain_show` - (Optional, Bool) Specifies whether to display the domains in the checking, `check_failed`, or `configure_failed` status. Valid values: `true` or `false`.
* `domain_search_type` - (Optional, String) The search method. Default value: `fuzzy_match`. Valid values: `fuzzy_match`, `pre_match`, `suf_match`, `full_match`.
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `security_token` - (Optional, String) The security token.
* `status` - (Optional, String) The status of DCDN Domain. Valid values: `check_failed`, `checking`, `configure_failed`, `configuring`, `offline`, `online`.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to true can output more details.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list ids of DCDN Domain.
* `names` - (List) A list of DCDN Domain names.
* `domains` - A list of domains.

---

### `domains`

The domains supports the following attributes:

* `id` - (String) The ID of the DCDN Domain.
* `cert_name` - (String) Indicates the name of the certificate.
* `resource_group_id` - (String) The ID of the resource group.
* `domain_name` - (String) The name of the DCDN Domain.
* `ssl_protocol` - (String) Indicates whether the SSL certificate is enabled.
* `ssl_pub` -  (String) Indicates the public key of the certificate.
* `scope` - (String) The acceleration region.
* `status` - (String) The status of DCDN Domain. Valid values: `online`, `offline`, `check_failed`, `checking`, `configure_failed`, `configuring`.
* `cname` - (String) The canonical name (CNAME) of the accelerated domain.
* `description` - (String) The reason that causes the review failure.
* `gmt_modified` - (String) The time when the accelerated domain was last modified.
* `sources` - The origin information.

---

### `domains-sources`

The sources supports the following attributes:

* `content` - (String) The origin address.
* `type` - (String) The type of the origin. Valid values:
* `port` - (Int) The port number.
* `priority` - (String) The priority of the origin if multiple origins are specified.
* `weight` - (String) The weight of the origin if multiple origins are specified.
* `enabled` - (String) The status of the origin.
