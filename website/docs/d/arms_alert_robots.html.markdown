---
subcategory: "Application Real-Time Monitoring Service (ARMS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_arms_alert_robots"
sidebar_current: "docs-alicloud-datasource-arms-alert-robots"
description: |-
  Provides a list of Arms Alert Robots to the user.
---

# alicloud_arms_alert_robots

This data source provides the Arms Alert Robots of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.237.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_arms_alert_robot" "default" {
  alert_robot_name = "my-AlertRobot"
  robot_type       = "wechat"
  robot_addr       = "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=1c704e23"
}
data "alicloud_arms_alert_robots" "nameRegex" {
  alert_robot_name = alicloud_arms_alert_robot.default.alert_robot_name
}
output "arms_alert_robot_id" {
  value = data.alicloud_arms_alert_robots.nameRegex.robots.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Alert Robot IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Alert Robot name.
* `alert_robot_name` - (Optional, String) The robot name.
* `robot_type` - (Optional, String) The robot type. Supported values:
  - `dingding`: DingTalk robot.
  - `wechat`: WeCom robot.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Alert Robot IDs.
* `names` - (List) A list of Alert Robot names.
* `robots` - A list of Arms Alert Robots.

---

### `robots`

The robots supports the following attributes:

* `robot_id` - (String) The id of the robot.
* `robot_name` - (String) The name of the robot.
* `robot_type` - (String) The type of the robot.
* `robot_addr` - (String) The webhook url of the robot.
* `daily_noc` - (String) Specifies whether the alert robot receives daily notifications.
* `daily_noc_time` - (String) The time of the daily notification.
* `create_time` - (String) The creation time of the resource.
* `id` - (String) The ID of the Alert Robot.
