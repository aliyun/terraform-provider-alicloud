---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_alidns_gtm_instances"
sidebar_current: "docs-alicloud-datasource-alidns-gtm-instances"
description: |-
  Provides a list of Alidns Gtm Instances to the user.
---

# alicloud_alidns_gtm_instances

This data source provides the Alidns Gtm Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.151.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_alidns_gtm_instances" "ids" {}
output "alidns_gtm_instance_id_1" {
  value = data.alicloud_alidns_gtm_instances.ids.instances.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Gtm Instance IDs.
* `lang` - (Optional, String) The lang.
* `resource_group_id` - (Optional, String) The ID of the resource group.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `output_file` - (String) File name where to save data source results (after running `terraform plan`).
* `instances` - A list of Alidns Gtm Instances.

---

### `instances`

The instances supports the following attributes:

* `alert_group` - (List) The alert group.
* `alert_config` - The alert notification methods.
* `cname_type` - (String) The access type of the CNAME domain name.
* `create_time` - (String) The CreateTime of the Gtm Instance.
* `expire_time` - (String) The ExpireTime of the Gtm Instance.
* `id` - (String) The ID of the Gtm Instance.
* `instance_id` - (String) The ID of the Gtm Instance.
* `instance_name` - (String) The name of the Gtm Instance.
* `strategy_mode` - (String) The type of the access policy.
* `payment_type` - (String) The paymentype of the resource.
* `public_cname_mode` - (String) The Public Network domain name access method.
* `public_rr` - (String) The CNAME access domain name.
* `public_user_domain_name` - (String) The website domain name that the user uses on the Internet.
* `public_zone_name` - (String) The domain name that is used to access GTM over the Internet.
* `resource_group_id` - (String) The ID of the resource group.
* `ttl` - (Int) The global time to live.
* `package_edition` - (String) The version of the instance.

---

### `instances-alert_config`

The alert_config supports the following attributes:

* `dingtalk_notice` - (Bool) Whether to configure DingTalk notifications.
* `email_notice` -  (Bool) Whether to configure mail notification.
* `notice_type` - (String) The Alarm Event Type.
* `sms_notice` - (Bool) Whether to configure SMS notification.
