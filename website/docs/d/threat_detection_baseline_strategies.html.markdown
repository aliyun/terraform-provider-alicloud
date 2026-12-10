---
subcategory: "Threat Detection"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_baseline_strategies"
sidebar_current: "docs-alicloud-datasource-threat-detection-baseline-strategies"
description: |-
  Provides a list of Threat Detection Baseline Strategy owned by an Alibaba Cloud account.
---

# alicloud_threat_detection_baseline_strategies

This data source provides Threat Detection Baseline Strategy available to the user.[What is Baseline Strategy](https://www.alibabacloud.com/help/en/security-center/developer-reference/api-sas-2018-12-03-describestrategy)

-> **NOTE:** Available since v1.195.0.

## Example Usage

```terraform
resource "alicloud_threat_detection_baseline_strategy" "default" {
  custom_type            = "custom"
  end_time               = "08:00:00"
  baseline_strategy_name = "apispec"
  cycle_days             = 3
  target_type            = "groupId"
  start_time             = "05:00:00"
  risk_sub_type_name     = "hc_exploit_redis"
}

data "alicloud_threat_detection_baseline_strategies" "default" {
  ids         = ["${alicloud_threat_detection_baseline_strategy.default.id}"]
  name_regex  = alicloud_threat_detection_baseline_strategy.default.name
  custom_type = "custom"
}

output "alicloud_threat_detection_baseline_strategy_example_id" {
  value = data.alicloud_threat_detection_baseline_strategies.default.strategies.0.id
}
```

## Argument Reference

The following arguments are supported:

* `custom_type` - (Optional, String) The type of policy. Value:-**common**: standard policy-**custom**: custom policy
* `ids` - (Optional, Computed, List) A list of Baseline Strategy IDs.
* `strategy_ids` - (Optional, String) The IDs of the Baseline Strategy.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Baseline Strategy IDs.
* `names` - (List) A list of name of Baseline Strategies.
* `strategies` - A list of Baseline Strategy Entries.

---

### `strategies`

The strategies supports the following attributes:

* `id` - (String) The ID of the baseline check policy.
* `baseline_strategy_id` - (String) The ID of the baseline check policy.
* `baseline_strategy_name` - (String) Policy name.
* `custom_type` - (String) The type of policy. Value:
  * **common**: standard policy
  * **custom**: custom policy
* `cycle_days` - (Int) The detection period of the policy.
* `cycle_start_time` - (Int) The detection period of the policy. Value:
  * **0**: 0:00~06:00
  * **6**: 6:00~12:00
  * *12**: 12:00~18:00
  * **18**: 18:00~24:00
* `end_time` - (String) The baseline check policy execution end time.
* `start_time` - (String) The baseline check policy start time.
* `risk_sub_type_name` - (String) The risk sub type name of the baseline check policy.
* `target_type` - (String) The target type of the baseline check policy.
