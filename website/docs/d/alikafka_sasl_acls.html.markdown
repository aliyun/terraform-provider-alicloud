---
subcategory: "AliKafka"
layout: "alicloud"
page_title: "Alicloud: alicloud_alikafka_sasl_acls"
sidebar_current: "docs-alicloud-datasource-alikafka-sasl-acls"
description: |-
    Provides a list of alikafka sasl acls available to the user.
---

# alicloud_alikafka_sasl_acls

This data source provides a list of ALIKAFKA Sasl acls in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.66.0.

## Example Usage

```terraform
data "alicloud_alikafka_sasl_acls" "sasl_acls_ds" {
  instance_id       = "xxx"
  username          = "username"
  acl_resource_type = "Topic"
  acl_resource_name = "yourTopic"
  output_file       = "saslAcls.txt"
}

output "first_sasl_acl_username" {
  value = data.alicloud_alikafka_sasl_acls.sasl_acls_ds.acls.0.username
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) ID of the ALIKAFKA Instance that owns the sasl acls.
* `username` - (Required, String) Get results for the specified username.
* `acl_resource_type` - (Required, String) Get results for the specified resource type. Valid values: `Group`, `Topic`.
* `acl_resource_name` - (Required, String) Get results for the specified resource name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `acls` - A list of sasl acls.

---

### `acls`

The acls supports the following attributes:

* `id` - (String, Available since v1.285.0) The resource ID in terraform of Sasl Acl. It formats as `<instance_id>:<username>:<acl_resource_type>:<acl_resource_name>:<acl_resource_pattern_type>:<acl_operation_type>`.
* `username` - (String) The username of the sasl acl.
* `acl_resource_type` - (String) The resource type of the sasl acl.
* `acl_resource_name` - (String) The resource name of the sasl acl.
* `acl_resource_pattern_type` - (String) The resource pattern type of the sasl acl.
* `host` - (String) The host of the sasl acl.
* `acl_operation_type` - (String) The operation type of the sasl acl.
