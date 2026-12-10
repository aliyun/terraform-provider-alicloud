---
subcategory: "SCDN"
layout: "alicloud"
page_title: "Alicloud: alicloud_scdn_domains"
sidebar_current: "docs-alicloud-datasource-scdn-domains"
description: |-
  Provides a list of Scdn Domains to the user.
---

# alicloud_scdn_domains

This data source provides the Scdn Domains of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.131.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_scdn_domains" "nameRegex" {
  name_regex = "^my-Domain"
}
output "scdn_domain_id" {
  value = data.alicloud_scdn_domains.nameRegex.domains.0.id
}

```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Domain IDs. Its element value is same as Domain Name.
* `name_regex` - (Optional, String) A regex string to filter results by Domain name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The Resource Group ID.
* `status` - (Optional, String) The status of the resource. Valid values: `check_failed`, `checking`, `configure_failed`, `configuring`, `offline`, `online`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Domain names.
* `domains` - A list of Scdn Domains.

---

### `domains`

The domains supports the following attributes:

* `cert_infos` - Certificate Information.
* `cname` - (String) In Order to Link the CDN Domain Name to Generate a CNAME Domain Name, in the Domain Name Resolution Service Provider at the Acceleration Domain Name CNAME Resolution to the Domain.
* `create_time` - (String) Creation Time.
* `description` - (String) Review the Reason for the Failure Is Displayed.
* `domain_name` - (String) Your Domain Name.
* `gmt_modified` - (String) Last Modified Date.
* `id` - (String) The ID of the Domain. Its value is same as Queue Name.
* `resource_group_id` - (String) The Resource Group ID.
* `sources` - the Origin Server Information.
* `status` - (String) The status of the resource.

---

### `domains-cert_infos`

The cert_infos supports the following attributes:

* `cert_name` - (String) If You Enable HTTPS Here Certificate Name.
* `ssl_pub` - (String) If You Enable HTTPS Here Key.
* `cert_type` - (String) Certificate Type. Value Range: Upload: Certificate. CAS: Certificate Authority Certificate. Free: Free Certificate.
* `ssl_protocol` - (String) Whether to Enable SSL Certificate. Valid Values: `on`, `off`.

---

### `domains-sources`

The sources supports the following attributes:

* `type` - (String) the Origin Server Type. Valid Values: `Ipaddr`: IP Source Station Domain: the Domain Name, See Extra Domain Quota OSS: OSS Bucket as a Source Station.
* `content` - (String) The Back-to-Source Address.
* `enabled` - (String) State.
* `port` - (Int) Port.
* `priority` - (String) Priority.
