---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_event_notify_policies"
sidebar_current: "docs-alicloud-datasource-cms-event-notify-policies"
description: |-
  Provides a list of Cms Event Notify Policy owned by an Alibaba Cloud account.
---

# alicloud_cms_event_notify_policies

This data source provides Cms Event Notify Policy available to the user.[What is Event Notify Policy](https://next.api.alibabacloud.com/document/Cms/2024-03-30/CreateNotifyPolicy)

-> **NOTE:** Available since v1.289.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}


resource "alicloud_cms_event_notify_policy" "default" {
  description = "Event notification policy managed by Terraform"
  response_plan {
    repeat_notify_setting {
      end_incident_state = "resolved"
      repeat_interval    = "30"
    }
    auto_recover_seconds = "600"
  }
  notify_strategy {
    description                  = "Notify strategy for list test"
    ignore_restored_notification = false
    grouping_setting {
      grouping_keys = ["severity"]
      period_min    = "5"
      times         = "1"
      silence_sec   = "300"
    }
    routes {
      effect_time_range {
        time_zone            = "Asia/Shanghai"
        start_time_in_minute = "0"
        end_time_in_minute   = "1439"
        day_in_week          = ["1", "2", "3", "4", "5"]
      }
      channels {
        receivers            = ["tf-test-group"]
        channel_type         = "DING"
        enabled_sub_channels = []
      }
    }
  }
  subscription {
    subscribe_legacy_event = true
    filter_setting {
      relation = "AND"
      conditions {
        field = "severity"
        op    = "EQ"
        value = "CRITICAL"
      }
    }
  }
  workspace = "default-workspace-cn-hangzhou"
  name      = "tf-list-enp-0716a"
}

data "alicloud_cms_event_notify_policies" "default" {
  ids       = ["${alicloud_cms_event_notify_policy.default.id}"]
  name      = "tf-list-enp-0716a"
  workspace = "default-workspace-cn-hangzhou"
}

output "alicloud_cms_event_notify_policy_example_id" {
  value = data.alicloud_cms_event_notify_policies.default.policies.0.id
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Optional, String) Filters results by fuzzy matching on the policy name.
* `order_by` - (Optional, String) The sorting field. Supported values include createTime, updateTime, and name.
* `order_desc` - (Optional, String) Specifies whether to sort in descending order. A value of true indicates descending order, and a value of false indicates ascending order.
* `workspace` - (Required, String) The workspace ID, which is used to isolate notification policy resources for different business workspaces. Example: `default-cms-xxxx-cn-hangzhou`.
* `ids` - (Optional, Computed, List) A list of Event Notify Policy IDs. The value is formulated as `<uuid>:<workspace>`.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Event Notify Policy IDs.
* `policies` - A list of Event Notify Policy Entries.

---

### `policies`

The policies supports the following attributes:

* `create_time` - (String) The creation time.
* `description` - (String) The description of the policy.
* `enabled` - (Bool) Indicates whether the policy is enabled.
* `name` - (String) The name of the notification policy.
* `notify_strategy` - The notification strategy sub-entity, which includes grouping and merging settings, notification routing, channels, and custom templates.
* `response_plan` - Response plan sub-entities: escalation, repeated notification, automatic recovery, and action integration.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `subscription` - Subscription sub-entities: event filtering, cross-workspace routing, and the switch for legacy product event subscription.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `update_time` - (String) The update time.
* `user_id` - (String) The user ID.
* `uuid` - (String) The unique identifier of the notification policy, which is returned by the creation API.
* `version` - (Int) Private parameter for update operation.
* `workspace` - (String) The workspace ID, which is used to isolate notification policy resources for different business workspaces.
* `id` - (String) The ID of the resource supplied above.

---

### `policies-notify_strategy`

The notify_strategy supports the following attributes:

* `custom_template_entries` - The list of custom notification templates.
* `description` - (String) The description.
* `grouping_setting` - The grouping and merging settings.
* `ignore_restored_notification` - (Bool) Indicates whether to ignore notifications for recovered events. `true` means no recovery notification is sent.
* `routes` - The notification channel routing settings.

---

### `policies-notify_strategy-custom_template_entries`

The custom_template_entries supports the following attributes:

* `template_uuid` - (String) The UUID of the template.

---

### `policies-notify_strategy-grouping_setting`

The grouping_setting supports the following attributes:

* `grouping_keys` - (List) The event fields used to group and merge notifications. Events sharing the same values are merged into a single notification.
* `period_min` - (Int) The check period in minutes. This parameter does not take effect on this API.
* `silence_sec` - (Int) The silence duration in seconds. This parameter does not take effect on this API.
* `times` - (Int) The number of triggers. This parameter does not take effect on this API.

---

### `policies-notify_strategy-routes`

The routes supports the following attributes:

* `channels` - The notification channels.
* `digital_employee_name` - (String) The name of the digital employee.
* `effect_time_range` - The effective time range.
* `enable_rca` - (Bool) Specifies whether to enable Root Cause Analysis (RCA).
* `filter_setting` - Route-level event filtering.

---

### `policies-notify_strategy-routes-channels`

The channels supports the following attributes:

* `channel_type` - (String) The channel type. Valid values: `DING`, `WEIXIN`, `FEISHU`, `SLACK`, `TEAMS`, `CONTACT`, `GROUP`, `DUTY`, `DING_COOL_APP`.
* `enabled_sub_channels` - (List) The enabled notification methods. Applies only when `channel_type` is `CONTACT`, `GROUP` or `DUTY`. Valid values: `EMAIL`, `SMS`, `VOICE`, `DING`, `WEIXIN`, `FEISHU`, `WEBHOOK`.
* `receivers` - (List) The list of recipients for the channel.

---

### `policies-notify_strategy-routes-effect_time_range`

The effect_time_range supports the following attributes:

* `day_in_week` - (List) The effective days of the week.
* `end_time_in_minute` - (Int) The end time in minutes.
* `start_time_in_minute` - (Int) The start time in minutes.
* `time_zone` - (String) The time zone, such as Asia/Shanghai.

---

### `policies-notify_strategy-routes-filter_setting`

The filter_setting supports the following attributes:

* `conditions` - Filter conditions.
* `expression` - (String) The relational expression.
* `relation` - (String) The logical relationship between conditions.

---

### `policies-notify_strategy-routes-filter_setting-conditions`

The conditions supports the following attributes:

* `field` - (String) The filter field.
* `op` - (String) The filter operator.
* `value` - (String) The filter value.

---

### `policies-response_plan`

The response_plan supports the following attributes:

* `auto_recover_seconds` - (Int) The auto-recovery duration in seconds. An event is recovered automatically when it is not triggered again within this duration.
* `escalation_id` - (List) The list of escalation plan IDs.
* `pushing_setting` - Action integration push settings.
* `repeat_notify_setting` - Repeated notification configuration.

---

### `policies-response_plan-pushing_setting`

The pushing_setting supports the following attributes:

* `alert_action_ids` - (List) The list of alert action integration IDs triggered by alerts.
* `restore_action_ids` - (List) The list of action integration IDs triggered upon recovery.

---

### `policies-response_plan-repeat_notify_setting`

The repeat_notify_setting supports the following attributes:

* `end_incident_state` - (String) The incident state at which repeated notifications stop. For example: `RECOVERED`.
* `repeat_interval` - (Int) The interval between repeated notifications, in seconds.

---

### `policies-subscription`

The subscription supports the following attributes:

* `filter_setting` - Event content filtering.
* `subscribe_legacy_event` - (Bool) Specifies whether to subscribe to legacy product events (events with an empty workspace, such as CMS 1.
* `workspace_filter_setting` - Cross-workspace event routing (global subscription).

---

### `policies-subscription-filter_setting`

The filter_setting supports the following attributes:

* `conditions` - Filter conditions.
* `expression` - (String) Relational expression.
* `relation` - (String) Condition relationship.

---

### `policies-subscription-filter_setting-conditions`

The conditions supports the following attributes:

* `field` - (String) Filter field.
* `op` - (String) Filter operator.
* `value` - (String) The filter value.

---

### `policies-subscription-workspace_filter_setting`

The workspace_filter_setting supports the following attributes:

* `tag_selector` - The tag selector.
* `workspace_uuids` - (List) The list of workspace UUIDs.

---

### `policies-subscription-workspace_filter_setting-tag_selector`

The tag_selector supports the following attributes:

* `conditions` - The filter conditions.
* `expression` - (String) The relational expression.
* `relation` - (String) The condition relation.

---

### `policies-subscription-workspace_filter_setting-tag_selector-conditions`

The conditions supports the following attributes:

* `field` - (String) The filter field.
* `op` - (String) The filter operator.
* `value` - (String) The filter value.
