---
subcategory: "Cloud Firewall"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_firewall_instances"
sidebar_current: "docs-alicloud-datasource-cloud-firewall-instances"
description: |-
  Provides a list of Cloud Firewall Instances to the user.
---

# alicloud_cloud_firewall_instances

This data source provides the Cloud Firewall Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.139.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_cloud_firewall_instances" "ids" {}
output "cloud_firewall_instance_id_1" {
  value = data.alicloud_cloud_firewall_instances.ids.instances.0.id
}

```

## Argument Reference

The following arguments are supported:

* `payment_type` - (Optional, String) The payment type of the cloud firewall instance. Valid values: `PayAsYouGo`,`Subscription`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `instances` - A list of Cloud Firewall Instances.

---

### `instances`

The instances supports the following attributes:

* `status` - (String) The Status of Instance.
* `renewal_status` - (String) Automatic renewal status. Valid values: `AutoRenewal`,`ManualRenewal`. Default Value: `ManualRenewal`.
* `id` - (String) The ID of the Instance.
* `instance_id` - (String) The first ID of the resource.
* `end_time` - (String) The end time of the resource..
* `create_time` - (String) The Creation time of the resource.
* `renewal_duration_unit` - (String) Automatic renewal period unit. Valid values: `Month`,`Year`.
* `payment_type` - (String) The payment type of the resource. Valid values: `Subscription`.
