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

* `name_regex` - (Optional, String) A regex string to apply to the cluster name.
* `ids` - (Optional, Computed, List) The list of Cassandra cluster ids.
* `tags` - (Optional, Map, Available in 1.73.0) A mapping of tags to assign to the resource.
* `output_file` - (Optional, String) The name of file that can save the collection of clusters after running `terraform plan`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) The list of Cassandra cluster ids.
* `names` - (List) The name list of Cassandra clusters.
* `clusters` - A list of Cassandra clusters.

---

### `clusters`

The clusters supports the following attributes:

* `id` - (String) The ID of the Cassandra cluster.
* `cluster_id` - (String) The ID of the Cassandra cluster.
* `cluster_name` - (String) The name of the Cassandra cluster.
* `major_version` - (String) The major version of the cluster.
* `minor_version` - (String) The minor version of the cluster.
* `lock_mode` - (String) The lock mode of the cluster.
* `data_center_count` - (Int) The count of data centers
* `pay_type` - (String) Billing method. Value options are `Subscription` for Pay-As-You-Go and `PayAsYouGo` for yearly or monthly subscription.
* `status` - (String) Status of the cluster.
* `created_time` - (String) The created time of the cluster.
* `expire_time` - (String) The expire time of the cluster.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
