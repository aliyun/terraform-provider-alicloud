---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_unknown_threat_detect_strategy"
description: |-
  Provides a Alicloud Threat Detection Unknown Threat Detect Strategy resource.
---

# alicloud_threat_detection_unknown_threat_detect_strategy

Provides a Threat Detection Unknown Threat Detect Strategy resource that configures the Agentic-EDR unknown threat detection learning model.

For information about Threat Detection Unknown Threat Detect Strategy and how to use it, see [CreateUnknownThreatDetectStrategy](https://next.api.alibabacloud.com/document/Sas/2018-12-03/CreateUnknownThreatDetectStrategy).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The strategy requires Agentic-EDR to be purchased and activated; otherwise CreateUnknownThreatDetectStrategy returns `EdrSaleAdmissionDenied`. The same feature is configured in the Security Center console under Protection Settings > Host Protection > Intelligent Behavior Analysis.

## Example Usage

Basic Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

resource "alicloud_threat_detection_unknown_threat_detect_strategy" "default" {
  name = "tf-example-strategy"

  # Replace with the asset selection identifier of an existing server scope.
  asset_selection_type     = "UNKNOWN_THREAT_DETECT_CONFIG_example"
  study_mode               = "hash"
  duration_days_after_init = 7
  duration_days_after_stop = 7
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, String) The name of the strategy. The name must be non-empty.
* `asset_selection_type` - (Required, ForceNew, String) The asset selection identifier of the server scope that the strategy applies to. The value must be non-empty. It uses the `UNKNOWN_THREAT_DETECT_CONFIG_*` form and is returned by `ListUnknownThreatDetectStrategy` as `AssetSelectionType`. In the Security Center console the server scope is chosen when the Agentic-EDR strategy is created under Protection Settings > Host Protection > Intelligent Behavior Analysis. Changing this creates a new strategy.
* `study_mode` - (Required, String) The whitelist match mode. Valid values: `path` (match by process file path) and `hash` (match by the process file MD5 hash).
* `duration_days_after_init` - (Required, Int) The number of days the model learns after it is initially established, after which the learning period ends. The Agentic-EDR guidance recommends at least 7 days, and 14 days or more for workloads with a weekly cycle.
* `duration_days_after_stop` - (Required, Int) The number of days without a new process after which the model ends the learning phase automatically.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the strategy.
* `machine_count` - (Int) The number of servers covered by the strategy.

## Timeouts

The `timeouts` block allows you to specify [operation timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) as Go duration strings such as `30s`, `5m`, or `2h45m`:

* `create` - (Optional, String) The Create operation timeout. Defaults to `5m`.
* `read` - (Optional, String) The Read operation timeout during refresh or planning. Defaults to `3m`.
* `update` - (Optional, String) The Update operation timeout. Defaults to `5m`.
* `delete` - (Optional, String) The Delete operation timeout. Defaults to `5m`.

## Import

Threat Detection Unknown Threat Detect Strategy can be imported using the id, e.g.

```shell
terraform import alicloud_threat_detection_unknown_threat_detect_strategy.example 12345678
```
