---
subcategory: "Cassandra"
layout: "alicloud"
page_title: "Alicloud: alicloud_cassandra_clusters"
sidebar_current: "docs-alicloud-datasource-cassandra-clusters"
description: |-
    Provides a collection of Cassandra clusters according to the specified filters.
---

# alicloud_cassandra_clusters

The `alicloud_cassandra_clusters` data source provides a collection of Cassandra clusters available in Alicloud account.
Filters support regular expression for the cluster name, ids or tags.

-> **NOTE:** Available since v1.88.0.

-> **DEPRECATED:**  This data source has been [deprecated](https://www.alibabacloud.com/help/en/apsaradb-for-cassandra/latest/cassandra-delisting-notice) from version `1.220.0`.

## Example Usage

```terraform
data "alicloud_cassandra_clusters" "cassandra" {
  name_regex = "tf_testAccCassandra"
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional) A regex string to apply to the cluster name.
* `ids` - (Optional, Computed) The list of Cassandra cluster ids.
* `tags` - (Optional, Available in 1.73.0) A mapping of tags to assign to the resource.
* `output_file` - (Optional) The name of file that can save the collection of clusters after running `terraform plan`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - The list of Cassandra cluster ids.
* `names` - The name list of Cassandra clusters.
* `clusters` - A list of Cassandra clusters.

---

### `clusters`

The clusters supports the following attributes:

* `id` - The ID of the Cassandra cluster.
* `cluster_id` - The ID of the Cassandra cluster.
* `cluster_name` - The name of the Cassandra cluster.
* `major_version` - The major version of the cluster.
* `minor_version` - The minor version of the cluster.
* `lock_mode` - The lock mode of the cluster.
* `data_center_count` - The count of data centers
* `pay_type` - Billing method. Value options are `Subscription` for Pay-As-You-Go and `PayAsYouGo` for yearly or monthly subscription.
* `status` - Status of the cluster.
* `created_time` - The created time of the cluster.
* `expire_time` - The expire time of the cluster.
* `tags` - (Optional) A mapping of tags to assign to the resource.
