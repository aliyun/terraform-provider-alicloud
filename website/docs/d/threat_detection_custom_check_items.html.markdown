---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_custom_check_items"
description: |-
  Provides a list of Threat Detection Custom Check Items to the user.
---

# alicloud_threat_detection_custom_check_items

This data source provides the Threat Detection custom check items of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.8.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example-datasource"
}

resource "alicloud_threat_detection_custom_check_item" "default" {
  section_ids       = [740]
  vendor            = "ALIYUN"
  instance_type     = "ECS"
  instance_sub_type = "DISK"
  check_show_name   = var.name
  risk_level        = "HIGH"
  status            = "RELEASE"
  remark            = "terraform-example"
  check_rule = jsonencode({
    AssociatedData = {
      ToDataList = [
        {
          DataName         = "ACS_ECS_Instance"
          PropertyPath     = "InstanceId"
          FromPropertyPath = "InstanceId"
        }
      ]
    }
    MatchProperty = {
      Operator = "AND"
      MatchProperties = [
        {
          DataName           = "ACS_ECS_Disk"
          PropertyPath       = "InstanceId"
          MatchOperator      = "EQ"
          MatchPropertyValue = "testId"
        },
        {
          DataName           = "ACS_ECS_Instance"
          PropertyPath       = "InstanceId"
          MatchOperator      = "EQ"
          MatchPropertyValue = "testInstanceId"
        }
      ]
    }
  })
  description {
    type  = "text"
    value = "Custom check item description"
  }
}

data "alicloud_threat_detection_custom_check_items" "default" {
  ids             = [alicloud_threat_detection_custom_check_item.default.id]
  check_show_name = alicloud_threat_detection_custom_check_item.default.check_show_name
  check_types     = ["CUSTOM"]
  statuses        = ["RELEASE"]
}

output "matched_custom_check_item_ids" {
  value = data.alicloud_threat_detection_custom_check_items.default.ids
}

output "total_count" {
  value = data.alicloud_threat_detection_custom_check_items.default.total_count
}

check "matched_custom_check_item" {
  assert {
    condition     = length(data.alicloud_threat_detection_custom_check_items.default.ids) == 1 && data.alicloud_threat_detection_custom_check_items.default.ids[0] == alicloud_threat_detection_custom_check_item.default.id
    error_message = "The data source must match exactly the fixture custom check item."
  }
  assert {
    condition     = data.alicloud_threat_detection_custom_check_items.default.total_count == 1 && length(data.alicloud_threat_detection_custom_check_items.default.items) == 1 && data.alicloud_threat_detection_custom_check_items.default.items[0].remark == alicloud_threat_detection_custom_check_item.default.remark
    error_message = "The data source must report the matched fixture custom check item and its attributes."
  }
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of custom check item IDs to filter. When omitted or empty, no ID filter is applied. Each requested ID is queried through the ListCheckItems `CheckId` filter and the returned object identity is also verified on the provider side. The attribute also reports the IDs that matched.
* `check_show_name` - (Optional, String) The display name of the custom check item to filter. The provider also applies an exact match locally.
* `check_types` - (Optional, List) The source types of the custom check items to filter. Valid values: `CUSTOM`, `SYSTEM`.
* `statuses` - (Optional, List) The statuses of the custom check items to filter. Valid values: `EDIT`, `RELEASE`.
* `lang` - (Optional, String) The language of the request and response. Valid values: `zh`, `en`. Defaults to `zh`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source, derived from the matched custom check item IDs.
* `ids` - (List) A list of matched custom check item IDs.
* `total_count` - (Int) The total number of custom check items returned by ListCheckItems for the request filters, before the provider-side local filters are applied.
* `items` - (List) A list of custom check items that match the configured filters. See [`items`](#items) below.

---

### `items`

The items supports the following attributes:

* `id` - (String) The ID of the custom check item.
* `check_show_name` - (String) The display name of the custom check item.
* `vendor` - (String) The cloud asset vendor.
* `instance_type` - (String) The asset type of the cloud product.
* `instance_sub_type` - (String) The asset subtype of the cloud product.
* `risk_level` - (String) The risk level of the custom check item. Valid values: `HIGH`, `MEDIUM`, `LOW`.
* `status` - (String) The status of the custom check item. Valid values: `EDIT`, `RELEASE`.
* `check_type` - (String) The source type of the custom check item. Valid values: `CUSTOM`, `SYSTEM`.
* `check_rule` - (String) The rule definition of the custom check item as a JSON string, for example `{"MatchProperty":{"Operator":"AND","MatchProperties":[]}}`.
* `remark` - (String) The remark of the custom check item.
* `description_type` - (String) The text type of the description, for example `text`.
* `description_value` - (String) The description content.
* `assist_info_type` - (String) The text type of the help information, for example `text`.
* `assist_info_value` - (String) The help information content.
* `solution_type` - (String) The text type of the solution, for example `text`.
* `solution_value` - (String) The solution content.
