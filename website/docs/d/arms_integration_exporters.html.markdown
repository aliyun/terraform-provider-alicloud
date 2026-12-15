---
subcategory: "Application Real-Time Monitoring Service (ARMS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_arms_integration_exporters"
sidebar_current: "docs-alicloud-datasource-arms-integration-exporters"
description: |-
  Provides a list of Arms Integration Exporters to the user.
---

# alicloud_arms_integration_exporters

This data source provides the Arms Integration Exporters of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.203.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_arms_integration_exporters" "ids" {
  ids              = ["example_id"]
  cluster_id       = "your_cluster_id"
  integration_type = "kafka"
}

output "arms_integration_exporters_id_1" {
  value = data.alicloud_arms_integration_exporters.ids.integration_exporters.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Integration Exporter IDs.
* `cluster_id` - (Required, String) The ID of the Prometheus instance.
* `integration_type` - (Required, String) The type of prometheus integration. Supported values:
  - `kafka`: Kafka integration.
  - `mysql`: MySQL integration.
  - `redis`: Redis integration.
  - `snmp`: SNMP integration.
  - `emr`: EMR integration.
  - `nubela`: nubela integration.
  - `tidb`: TiDB integration.

  -> **NOTE:** The API description lists these integration types with "etc."; additional integration types may be supported.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `integration_exporters` - A list of Integration Exporters.

---

### `integration_exporters`

The integration_exporters supports the following attributes:

* `id` - (String) The ID of the Integration Exporter. It formats as `<cluster_id>:<integration_type>:<instance_id>`.
* `cluster_id` - (String) The ID of the Prometheus instance.
* `integration_type` - (String) The type of prometheus integration.
* `instance_id` - (Int) The ID of the Integration Exporter instance.
* `param` - (String) Exporter configuration parameter json string.
* `instance_name` - (String) The name of the instance.
* `exporter_type` - (String) Integration Exporter Type.
* `target` - (String) Monitor the target address.
* `version` - (String) The version information.
