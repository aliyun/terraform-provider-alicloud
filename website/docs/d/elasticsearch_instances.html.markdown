---
subcategory: "Elasticsearch"
layout: "alicloud"
page_title: "Alicloud: alicloud_elasticsearch_instances"
sidebar_current: "docs-alicloud-datasource-elasticsearch-instances"
description: |-
  Provides a collection of Elasticsearch instances according to the specified filters.
---

# alicloud_elasticsearch_instances

The `alicloud_elasticsearch_instances` data source provides a collection of Elasticsearch instances available in Alicloud account.
Filters support description regex, searches by tags, and other filters which are listed below.

-> **NOTE:** Available since v1.30.0.

## Example Usage

```terraform
data "alicloud_elasticsearch_instances" "instances" {
  description_regex = "myes"
  version           = "5.5.3_with_X-Pack"
}
```

## Argument Reference

The following arguments are supported:

* `description_regex` - (Optional, String) A regex string to apply to the instance description.
* `ids` - (Optional, Computed, List, Available 1.52.1+) A list of Elasticsearch instance IDs.
* `version` - (Optional, String) Elasticsearch version. Options are `5.5.3_with_X-Pack`, `6.3.2_with_X-Pack` and `6.7.0_with_X-Pack`. If no value is specified, all versions are returned.
* `tags` - (Optional, Map, Available 1.74.0+) A map of tags assigned to instances.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Elasticsearch instance IDs.
* `descriptions` - (List) A list of Elasticsearch instance descriptions.
* `instances` - A list of Elasticsearch instances.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) The ID of the Elasticsearch instance.
* `description` - (String) The description of the Elasticsearch instance.
* `instance_charge_type` - (String) Billing method. Value options: `PostPaid` for  Pay-As-You-Go and `PrePaid` for subscription.
* `data_node_amount` - (Int) The Elasticsearch cluster's data node quantity, between 2 and 50.
* `data_node_spec` - (String) The data node specifications of the elasticsearch instance.
* `data_node_disk_size` - (Int) The single data node storage space. Unit: GB.
* `data_node_disk_type` - (String) The data node disk type. Included values: `cloud_ssd` and `cloud_efficiency`.
* `vswitch_id` - (String) VSwitch ID the instance belongs to.
* `version` - (String) Elasticsearch version includes `5.5.3_with_X-Pack`, `6.3.2_with_X-Pack` and `6.7.0_with_X-Pack`.
* `created_at` - (String) The creation time of the instance. It's a GTM format, such as: "2019-01-08T15:50:50.623Z".
* `updated_at` - (String) The last modified time of the instance. It's a GMT format, such as: "2019-01-08T15:50:50.623Z".
* `status` - (String) Status of the instance. It includes `active`, `activating`, `inactive`
* `tags` - (Map) A map of tags assigned to the instance.
