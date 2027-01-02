---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_data_set_record"
description: |-
  Provides a Alicloud Threat Detection Data Set Record resource.
---

# alicloud_threat_detection_data_set_record

Provides a Threat Detection data set record resource.

A record stores one row in a threat analysis dataset.

For information about Threat Detection Data Set Record and how to use it, see [What is Data Set Record](https://www.alibabacloud.com/help/en/security-center/developer-reference/api-cloud-siem-2024-12-12-createdatasetrecord).

-> **NOTE:** `ListDataSetRecords` does not return `Lang`, so an imported record uses the default `lang` (`zh`).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The example discovers the preset dataset through `alicloud_threat_detection_data_sets`. This provider does not create datasets; create a custom dataset in the Threat Detection console and use its ID when needed.

-> **NOTE:** Read and delete use the same threat analysis data management center as the `cloud-siem` endpoint, selected only from the provider `region`: mainland China regions use `cn-hangzhou`; `cn-hongkong` and other international regions use `ap-southeast-1`. The account type does not override this mapping.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_threat_detection_data_sets" "default" {
  data_set_name = "global_ip_whitelist"
}

resource "alicloud_threat_detection_data_set_record" "default" {
  data_set_id = data.alicloud_threat_detection_data_sets.default.sets.0.id
  data_set_record_values = jsonencode({
    (data.alicloud_threat_detection_data_sets.default.sets.0.data_set_field_key_name) = "192.0.2.1"
  })
}
```

## Argument Reference

The following arguments are supported:

* `data_set_id` - (Required, String, ForceNew) The ID of the dataset that contains the record. Changing this value creates a new record.
* `data_set_record_values` - (Required, String, ForceNew) The record values, as a JSON object string matching the target dataset fields. The service validates the primary-key field during creation. Changing the values creates a new record: the old record is deleted and a new record is created, because the primary-key value identifies the record.
* `lang` - (Optional, Computed, String, Available since v2.9.0) The language of the API response messages. Valid values: `zh` and `en`. Defaults to `zh`. It is sent as `Lang` on the create, read and delete requests. Removing the argument keeps the previously configured value.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource, in the format `<data_set_id>:<data_set_record_id>`.
* `data_set_record_id` - (String) The ID of the record, which is the primary-key value of the record.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Data Set Record.
* `delete` - (Defaults to 5 mins) Used when delete the Data Set Record.

## Import

Threat Detection Data Set Record can be imported using the id, e.g.

```shell
$ terraform import alicloud_threat_detection_data_set_record.example <data_set_id>:<data_set_record_id>
```
