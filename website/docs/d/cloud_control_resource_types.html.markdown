---
subcategory: "Cloud Control"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_control_resource_types"
sidebar_current: "docs-alicloud-datasource-cloud-control-resource-types"
description: |-
  Provides a list of Cloud Control Resource Type owned by an Alibaba Cloud account.
---

# alicloud_cloud_control_resource_types

This data source provides Cloud Control Resource Type available to the user.[What is Resource Type](https://next.api.aliyun.com/document/cloudcontrol/2022-08-30/GetResourceType)

-> **NOTE:** Available since v1.241.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_cloud_control_resource_types" "default" {
  product = "VPC"
  ids     = ["VSwitch"]
}
```

## Argument Reference

The following arguments are supported:

* `product` - (Required, String) Product Code.
* `ids` - (Optional, Computed, List) A list of Resource Type IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Resource Type IDs.
* `types` - A list of Resource Type Entries.

---

### `types`

The types supports the following attributes:

* `create_only_properties` - (List) Create an operation private parameter collection. The attributes are not returned in the resource query operation, but the parameters are required in the creation operation.
* `delete_only_properties` - (List) Delete operation private parameter collection. The attribute is not returned in the resource query operation, but the parameter is required in the delete operation.
* `filter_properties` - (List) A collection of attributes that can be used as the filter parameter during the list operation.
* `get_only_properties` - (List) Query operation private parameter collection. The attribute is not returned in the resource query operation, but the input parameter is required in the query operation.
* `get_response_properties` - (List) The collection of properties returned by the query.
* `handlers` - Supported resource operation information (including RAM permissions).
* `info` - Basic information about the resource type.
* `list_only_properties` - (List) Enumerate the operation private parameter collection. The attributes are not returned in the resource query operation, but the parameters that need to be passed in the enumeration operation.
* `list_response_properties` - (List) Enumerates the returned property collection.
* `primary_identifier` - (String) Resource ID
* `product` - (String) Product Code.
* `properties` - (String) Resource attribute definition, where key is the attribute name and value is the attribute details.
* `public_properties` - (List) A collection of public attributes, which are the basic attributes of the resource. Non-Operation private parameters.
* `read_only_properties` - (List) A set of read-only parameters. It is returned only in the list or get Operation. It is not used as an input parameter during creation and change.
* `required` - (List) Resource creation required parameter collection.
* `resource_type` - (String) The resource type.
* `sensitive_info_properties` - (List) A collection of sensitive attributes, such as passwords.
* `update_only_properties` - (List) Update operation private parameter collection. The attributes are not returned in the resource query operation, but the parameters are required in the update operation.
* `update_type_properties` - (List) A collection of properties that can be modified.
* `id` - (String) The ID of the resource supplied above.

---

### `types-handlers`

The handlers supports the following attributes:

* `create` - Create operation association information.
* `delete` - Delete operation association information.
* `get` - Query operation association information.
* `list` - List operation association information.
* `update` - Update operation association information.

---

### `types-handlers-create`

The create supports the following attributes:

* `permissions` - (List) The collection of required RAM permission information.

---

### `types-handlers-delete`

The delete supports the following attributes:

* `permissions` - (List) The collection of required RAM permission information.

---

### `types-handlers-get`

The get supports the following attributes:

* `permissions` - (List) The collection of required RAM permission information.

---

### `types-handlers-list`

The list supports the following attributes:

* `permissions` - (List) The collection of required RAM permission information.

---

### `types-handlers-update`

The update supports the following attributes:

* `permissions` - (List) The collection of required RAM permission information.

---

### `types-info`

The info supports the following attributes:

* `charge_type` - (String) Payment formpaid (paid)(free).
* `delivery_scope` - (String) Delivery Levelcenter (centralized deployment level)region (regional deployment level)zone (Availability zone deployment level).
* `description` - (String) Resource type description.
* `title` - (String) The resource type name.
