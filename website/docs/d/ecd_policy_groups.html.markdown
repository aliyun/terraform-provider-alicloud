---
subcategory: "Elastic Desktop Service (ECD)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecd_policy_groups"
sidebar_current: "docs-alicloud-datasource-ecd-policy-groups"
description: |-
  Provides a list of Ecd Policy Groups to the user.
---

# alicloud_ecd_policy_groups

This data source provides the Ecd Policy Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.130.0.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_ecd_policy_group" "default" {
  policy_group_name = "my-policy-group"
  clipboard         = "read"
  local_drive       = "read"
  usb_redirect      = "off"
  watermark         = "off"

  authorize_access_policy_rules {
    description = "my-description1"
    cidr_ip     = "1.2.3.45/24"
  }
  authorize_security_policy_rules {
    type        = "inflow"
    policy      = "accept"
    description = "my-description"
    port_range  = "80/80"
    ip_protocol = "TCP"
    priority    = "1"
    cidr_ip     = "1.2.3.4/24"
  }
}

data "alicloud_ecd_policy_groups" "nameRegex" {
  name_regex = "^my-policy"
}
output "ecd_policy_group_id" {
  value = data.alicloud_ecd_policy_groups.nameRegex.groups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Policy Group IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Policy Group name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of policy. Valid values: `AVAILABLE`, `CREATING`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Policy Group names.
* `groups` - A list of Ecd Policy Groups.

---

### `groups`

The groups supports the following attributes:

* `authorize_access_policy_rules` - The rule of authorize access rule.
* `authorize_security_policy_rules` - The policy rule.
* `clipboard` - (String) The clipboard policy.
* `domain_list` - (String) The list of domain.
* `eds_count` - (Int) The count of eds.
* `html_access` - (String) The access of html5.
* `html_file_transfer` - (String) The html5 file transfer.
* `id` - (String) The ID of the Policy Group.
* `local_drive` - (String) Local drive redirect policy.
* `policy_group_id` - (String) The policy group id.
* `policy_group_name` - (String) The name of policy group.
* `policy_group_type` - (String) The type of policy group.
* `status` - (String) The status of policy.
* `usb_redirect` - (String) The usb redirect policy.
* `visual_quality` - (String) The quality of the visual display.
* `watermark` - (String) The watermark policy.
* `watermark_transparency` - (String) The watermark transparency.
* `watermark_type` - (String) The type of watemark.
* `recording` - (String, Available in 1.171.0+) Whether to enable screen recording. Valid values: `off`, `alltime`, `period`.
* `recording_start_time` - (String, Available in 1.171.0+) The start time of recording.
* `recording_end_time` - (String, Available in 1.171.0+) The end time of recording.
* `recording_fps` - (Int, Available in 1.171.0+) The fps of recording. Valid values: `2`, `5`, `10`, `15`.
* `camera_redirect` - (String, Available in 1.171.0+) Whether to enable local camera redirection. Valid values: `on`, `off`.

---

### `groups-authorize_access_policy_rules`

The authorize_access_policy_rules supports the following attributes:

* `cidr_ip` - (String) The cidrip of authorize access rule..
* `description` - (String) The description of authorize access rule.

---

### `groups-authorize_security_policy_rules`

The authorize_security_policy_rules supports the following attributes:

* `cidr_ip` - (String) The cidrip of security rules.
* `description` - (String) The description of security rules.
* `ip_protocol` - (String) The ip protocol of security rules.
* `policy` - (String) The policy of security rules.
* `port_range` - (String) The port range of security rules.
* `priority` - (String) The priority of security rules.
* `type` - (String) The type of security rules.
