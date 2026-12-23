---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_data_set_records"
description: |-
  Provides a list of Threat Detection Data Set Record owned by an Alibaba Cloud account.
---

# alicloud_threat_detection_data_set_records

This data source provides Threat Detection Data Set Record available to the user.[What is Data Set Record](https://www.alibabacloud.com/help/en/security-center/developer-reference/api-cloud-siem-2024-12-12-listdatasetrecords)

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The example discovers the preset dataset through `alicloud_threat_detection_data_sets`. This provider does not create datasets; create a custom dataset in the Threat Detection console and use its ID when needed.

-> **NOTE:** The query uses the same threat analysis data management center as the `cloud-siem` endpoint, selected only from the provider `region`: mainland China regions use `cn-hangzhou`; `cn-hongkong` and other international regions use `ap-southeast-1`. The account type does not override this mapping.

-> **NOTE:** When `data_set_record_id` is set, the provider retries the exact query for up to five minutes while a newly created record becomes visible. If the record is still absent, the data source returns an empty result with a warning.

## Example Usage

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
    (data.alicloud_threat_detection_data_sets.default.sets.0.data_set_field_key_name) = "192.0.2.2"
  })
}

data "alicloud_threat_detection_data_set_records" "default" {
  data_set_id        = data.alicloud_threat_detection_data_sets.default.sets.0.id
  data_set_record_id = alicloud_threat_detection_data_set_record.default.data_set_record_id
}

output "alicloud_threat_detection_data_set_record_example_id" {
  value = data.alicloud_threat_detection_data_set_records.default.records.0.id
}
```

## Argument Reference

The following arguments are supported:

* `data_set_id` - (Required, String) The ID of the dataset whose records are queried.
* `data_set_record_id` - (Optional, String) The primary-key value of a record. When set, only the record with this exact ID in `data_set_id` is returned.
* `ids` - (Optional, Computed, List) A list of record IDs used to filter the results on the provider side. When omitted or empty, no ID filter is applied.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of record IDs that match the configured filters.
* `total_count` - (Int) The number of records returned by the list API before the provider-side `ids` filter is applied.
* `records` - (Computed, List) A list of record entries. See [`records`](#records) below.

---

### `records`

The records supports the following attributes:

* `id` - (String) The ID of the record, which is the primary-key value of the record.
* `data_set_id` - (String) The ID of the dataset that contains the record.
* `data_set_record_id` - (String) The ID of the record, which is the primary-key value of the record.
* `data_set_name` - (String) The name of the dataset that contains the record.
* `data_set_record_values` - (String) The record values, as a JSON object string.
* `create_time` - (Int) The creation time of the record, in milliseconds.
* `update_time` - (Int) The update time of the record, in milliseconds.
