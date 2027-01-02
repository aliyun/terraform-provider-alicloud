---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_incident_investigation"
description: |-
  Provides the AI investigation report of a Threat Detection incident.
---

# alicloud_threat_detection_incident_investigation

This data source provides the AI investigation report of an event collected by Threat Detection. It reads the latest successful investigation of the incident, or a specific report when `incident_investigation_id` or `incident_investigation_display_id` is specified.[What is Threat Detection](https://www.alibabacloud.com/help/en/security-center/latest/what-is-security-center)

-> **NOTE:** The data source calls the public `GetIncidentInvestigation` API of `cloud-siem` `2024-12-12`, which is served in the China site from `cn-shanghai` and in the international site from `ap-southeast-1`. Configure the provider with a region where this product is available.

-> **NOTE:** Available since v2.9.0.

## Example Usage

```terraform
data "alicloud_threat_detection_incident_investigation" "default" {
  incident_uuid = "85ea4241-798f-4684-a876-65d4f0c3a123"
  lang          = "zh"
}

output "alicloud_threat_detection_incident_investigation_id" {
  value = data.alicloud_threat_detection_incident_investigation.default.id
}

output "alicloud_threat_detection_incident_investigation_conclusion" {
  value = data.alicloud_threat_detection_incident_investigation.default.incident_investigation_conclusion
}
```

## Argument Reference

The following arguments are supported:

* `incident_uuid` - (Required, String) The globally unique ID of the incident. You can obtain it from the `IncidentUuid` field returned by the `ListIncidents` API or from the Threat Detection console.
* `incident_investigation_id` - (Optional, Computed, String) The ID of the AI investigation report. It must not be empty. When set, the report with this ID is queried and this value is kept; it takes precedence over `incident_investigation_display_id`. When omitted, the latest successful investigation of the incident is returned and this attribute is set to its ID.
* `incident_investigation_display_id` - (Optional, Computed, String) The display ID of the AI investigation report. It must not be empty. It is used only when `incident_investigation_id` is not set.
* `lang` - (Optional, Computed, String) The language of the response. Valid values: `zh` and `en`. Defaults to `zh`.
* `role_for` - (Optional, Int) The ID of the member whose view the administrator switches to.
* `region_id` - (Optional, Computed, String) The region ID of the Threat Detection data management center. Valid values: `cn-hangzhou` for assets in the Chinese mainland and `ap-southeast-1` for assets outside the Chinese mainland. When omitted, the data management center that matches the provider region is used: `cn-hangzhou` when the provider region is empty or starts with `cn-`, and `ap-southeast-1` otherwise.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the returned incident investigation report. It equals the returned report ID when a report is found, and the queried `incident_uuid` when no report is found.
* `incident_investigation_alert_name` - (String) The name of the alert that triggered the AI investigation.
* `incident_investigation_status` - (String) The judgment category of the AI investigation report. Valid values: `real_attack`, `blocked`, `false_positive` and `insufficient_information_to_evaluate`.
* `incident_investigation_summary` - (String) The summary of the AI investigation report.
* `incident_investigation_conclusion` - (String) The conclusion of the AI investigation.
* `incident_investigation_start_time` - (Int) The start time of the AI investigation, as a Unix timestamp in seconds.
* `incident_investigation_end_time` - (Int) The end time of the AI investigation, as a Unix timestamp in seconds.
* `incident_investigation_report` - (String) The content of the AI investigation report, in JSON format. The fields inside the JSON document depend on the report version.
* `incident_investigation_output` - (String) The output of the AI investigation, in JSON format. The fields inside the JSON document depend on the report version.
