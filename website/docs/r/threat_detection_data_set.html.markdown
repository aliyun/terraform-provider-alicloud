---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_data_set"
description: |-
  Provides a Alicloud Threat Detection Data Set resource.
---

# alicloud_threat_detection_data_set

Provides a Threat Detection data set resource.

A data set stores the fields used by threat analysis custom rules and playbooks. This resource creates an empty custom data set from `data_set_field_names`; no file upload is required.

For information about Threat Detection Data Set and how to use it, see [What is Data Set](https://www.alibabacloud.com/help/en/security-center/developer-reference/api-cloud-siem-2024-12-12-createdataset).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** This resource creates empty `custom` data sets. It does not upload data set files, so `data_set_file_name` is read-only, and it cannot import or manage a `preset` data set. The field order is significant: when `data_set_field_key_name` is omitted, the first field is the derived primary key, and changing the order replaces the data set.

-> **NOTE:** The name and field list are creation-only for Terraform: changing `data_set_name` or `data_set_field_names` replaces the data set. `DataSetStatus` is maintained by the service and is read-only in Terraform.

-> **NOTE:** All operations use the threat analysis data management center of the provider `region`: mainland China regions use `cn-hangzhou`; `cn-hongkong` and non-`cn-` regions use `ap-southeast-1`.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_threat_detection_data_set" "default" {
  data_set_name           = "tf_example_data_set"
  data_set_description    = "data set created by terraform"
  data_set_field_key_name = "ip"
  data_set_field_names    = ["ip", "type", "description"]
}
```

## Argument Reference

The following arguments are supported:

* `data_set_name` - (Required, String, ForceNew) The name of the data set. It cannot be changed after creation. The name can be up to 100 characters.
* `data_set_description` - (Optional, Computed, String) The description of the data set, 1 to 1000 characters. It can be updated in place. Removing the argument keeps the current description; the service also ignores an empty description.
* `data_set_field_key_name` - (Optional, Computed, String, ForceNew) The primary-key field of the data set. It must be one of `data_set_field_names`. When omitted on creation, the first configured field is used. Changing this value, the field list or its order replaces the data set; omitting it after creation or import preserves the current primary key. A plan that leaves the primary key outside the field list, or that would replace the data set with unknown field-list/key values, is rejected before the old data set is destroyed.
* `data_set_field_names` - (Required, List, ForceNew) The ordered fields of the data set, as a list of 1 to 10 unique, non-empty names. The data set is created empty from this list and the list must include the primary-key field. Changing the list or its order replaces the data set.
* `timeouts` - (Optional, Object) See [`timeouts`](#timeouts) below.

---

### `timeouts`

The `timeouts` block supports the following arguments:

* `create` - (Optional, String, Defaults to `5` mins) Used when creating the data set.
* `update` - (Optional, String, Defaults to `5` mins) Used when updating the data set.
* `delete` - (Optional, String, Defaults to `5` mins) Used when deleting the data set.

---

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data set. It equals the `DataSetId` returned by `CreateDataSet`.
* `data_set_file_name` - (String) The uploaded file name recorded by the service. It is empty for a data set created from `data_set_field_names`.
* `data_set_type` - (String) The type of the data set. It is `custom` for a data set created by this resource.
* `data_set_status` - (Int) The status of the data set maintained by the service. Valid values are `0` (deleted) and `1` (enabled). The value can be absent while the service has not reported a status. A data set referenced by a custom rule or playbook cannot be deleted until the reference is removed.
* `create_time` - (Int) The creation time of the data set, as a Unix timestamp in milliseconds.
* `update_time` - (Int) The last update time of the data set, as a Unix timestamp in milliseconds.

## Import

Threat Detection Data Set can be imported using the id, e.g.

```shell
$ terraform import alicloud_threat_detection_data_set.example <data_set_id>
```
