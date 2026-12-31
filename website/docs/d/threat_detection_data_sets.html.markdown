---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_data_sets"
description: |-
  Provides a list of Threat Detection Data Set owned by an Alibaba Cloud account.
---

# alicloud_threat_detection_data_sets

This data source provides Threat Detection Data Set available to the user.[What is Data Set](https://www.alibabacloud.com/help/en/security-center/developer-reference/api-cloud-siem-2024-12-12-listdatasets)

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The query uses the same threat analysis data management center as the `cloud-siem` endpoint, selected only from the provider `region`: mainland China regions use `cn-hangzhou`; `cn-hongkong` and other international regions use `ap-southeast-1`. The account type does not override this mapping.

## Example Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_threat_detection_data_sets" "default" {
  data_set_name = "global_ip_whitelist"
}

output "alicloud_threat_detection_data_set_example_id" {
  value = data.alicloud_threat_detection_data_sets.default.sets.0.id
}
```

## Argument Reference

The following arguments are supported:

* `data_set_id` - (Optional, String) The exact dataset ID. The returned entries are also matched locally.
* `data_set_name` - (Optional, String) The exact dataset name. The returned entries are also matched locally.
* `data_set_type` - (Optional, String) The dataset type passed to the list API. Valid values: `custom` and `preset`.
* `data_set_status` - (Optional, Int) The dataset status passed to the list API. Valid values: `0` (deleted) and `1` (enabled).
* `ids` - (Optional, Computed, List) A list of dataset IDs used to filter the results on the provider side. When omitted or empty, no ID filter is applied.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of dataset IDs that match the configured filters.
* `total_count` - (Int) The number of unique datasets returned by the list API after `DataSetId` deduplication and before the provider-side exact-match and `ids` filters are applied.
* `sets` - (Computed, List) A list of dataset entries. See [`sets`](#sets) below.

---

### `sets`

The sets supports the following attributes:

* `id` - (String) The ID of the dataset.
* `data_set_id` - (String) The ID of the dataset.
* `data_set_name` - (String) The name of the dataset.
* `data_set_type` - (String) The type of the dataset. Valid values: `custom` and `preset`.
* `data_set_field_key_name` - (String) The primary-key field name of the dataset.
* `data_set_field_names` - (String) The dataset field names, as a JSON string.
* `data_set_description` - (String) The description of the dataset.
* `create_time` - (Int) The creation time of the dataset, in milliseconds.
* `update_time` - (Int) The update time of the dataset, in milliseconds.
