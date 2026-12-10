---
subcategory: "Tair (Redis OSS-Compatible) And Memcache (KVStore)"
layout: "alicloud"
page_title: "Alicloud: alicloud_kvstore_connections"
sidebar_current: "docs-alicloud-datasource-kvstore-connections"
description: |-
    Query the public IP of the specified Tair (Redis OSS-Compatible) And Memcache (KVStore) Instance.
---

# alicloud_kvstore_connections

This data source can query the public IP of the specified Tair (Redis OSS-Compatible) And Memcache (KVStore).

-> **NOTE:** Available since v1.101.0.

## Example Usage

```terraform
# Declare the data source

data "alicloud_kvstore_connections" "example" {
  ids = ["r-wer123456"]
}

output "connection_string" {
  value = data.alicloud_kvstore_connections.example.connections.0.connection_string
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Required, List) A list of Tair (Redis OSS-Compatible) And Memcache (KVStore) Instance ids, only support one item.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` -  (List) A list of Tair (Redis OSS-Compatible) And Memcache (KVStore) Instance ids.
* `connections` - Public network details of the specified resource.

---

### `connections`

The connections supports the following attributes:

* `id` - (String) The ID of the instance.
* `instance_id` - (String) The ID of the instance.
* `connection_string` - (String) The connection string of the instance.
* `db_instance_net_type` - (String) The network type of the instance.
* `expired_time` - (String) The expiration time of the classic network address.
* `ip_address` - (String) The IP address of the instance.
* `port` - (String) The port number of the instance.
* `upgradeable` - (String) The remaining validity period of the endpoint of the classic network.
* `vpc_id` - (String) The ID of the VPC where the instance is deployed.
* `vpc_instance_id` - (String) The ID of the instance. It is returned only when the value of the DBInstanceNetType parameter is 2 (indicating VPC).
* `vswitch_id` - (String) The ID of the vSwitch.
