---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_event_notify_policy"
description: |-
  Provides a Alicloud Cms Event Notify Policy resource.
---

# alicloud_cms_event_notify_policy

Provides a Cms Event Notify Policy resource.

For information about Cms Event Notify Policy and how to use it, see [What is Event Notify Policy](https://next.api.alibabacloud.com/document/Cms/2024-03-30/CreateNotifyPolicy).

-> **NOTE:** Available since v1.289.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cms_event_notify_policy&exampleId=f0ca1929-dae4-c361-084d-c69704c6c0d9990d13a3&activeTab=example&spm=docs.r.cms_event_notify_policy.0.f0ca1929da&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example-cms-notify-policy"
}

terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.default.project_name
}

resource "alicloud_cms_alert_webhook" "default" {
  name      = "${var.name}-receiver"
  url       = "https://example.invalid/cms-events"
  workspace = alicloud_cms_workspace.default.workspace_name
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
    description                  = "Notify strategy for list example"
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
        channel_type = "WEBHOOK"
        receivers    = [alicloud_cms_alert_webhook.default.id]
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
  workspace = alicloud_cms_workspace.default.id
  name      = var.name
}

output "response_plan_id" {
  value = alicloud_cms_event_notify_policy.default.response_plan_id
}
```

A notification policy needs at least one route channel with a non-empty
`receivers` list, so the example creates a Cms 2.0 webhook with
`alicloud_cms_alert_webhook` and references its ID directly. The CMS 1.0
`alicloud_cms_alarm_contact` and `alicloud_cms_alarm_contact_group` resources
manage CMS 1.0 contact objects and do not provide the CMS 2.0 receiver IDs used
here. See [`notify_strategy-routes-channels`](#notify_strategy-routes-channels)
for the other receiver types and for optional workspace filtering.

### Subscription Referencing the Response Plan

The response plan is a sub-entity of the notification policy. The policy exports the plan id as the computed `response_plan_id` attribute, and the subscription references that attribute directly through `pushing_setting.response_plan_id`, so Terraform creates the policy before the subscription and destroys the subscription before the policy. Both resources must belong to the same workspace; the example creates them from the same `alicloud_cms_workspace.default`.

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "terraform-example-cms-policy-response-plan"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.default.project_name
}

resource "alicloud_cms_alert_webhook" "default" {
  name      = "${var.name}-receiver"
  url       = "https://example.invalid/cms-events"
  workspace = alicloud_cms_workspace.default.workspace_name
}

resource "alicloud_cms_event_notify_policy" "default" {
  workspace   = alicloud_cms_workspace.default.workspace_name
  name        = var.name
  description = "Response plan managed by Terraform"

  response_plan {
    repeat_notify_setting {
      end_incident_state = "resolved"
      repeat_interval    = "30"
    }
    auto_recover_seconds = "600"
  }

  notify_strategy {
    description                  = "Notify strategy for the response plan"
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
        channel_type = "WEBHOOK"
        receivers    = [alicloud_cms_alert_webhook.default.id]
      }
    }
  }
}

resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
  description       = "Event subscription that references the response plan"

  pushing_setting {
    response_plan_id = alicloud_cms_event_notify_policy.default.response_plan_id
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cms_event_notify_policy&spm=docs.r.cms_event_notify_policy.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `description` - (Optional, String) The description of the policy.
* `enabled` - (Optional, Computed, Bool) Indicates whether the policy is enabled. The value is applied through the dedicated enable and disable operations rather than the creation payload.
* `name` - (Optional, String) The name of the notification policy. The name must be unique within the workspace. Creating a policy whose name duplicates an existing one returns a `ConflictName` error.
* `notify_strategy` - (Optional, Set) The notification strategy sub-entity, which includes grouping and merging settings, notification routing, channels, and custom templates. See [`notify_strategy`](#notify_strategy) below.
* `response_plan` - (Optional, Set) Response plan sub-entities: escalation, repeated notification, automatic recovery, and action integration. See [`response_plan`](#response_plan) below.
* `subscription` - (Optional, Set) Subscription sub-entities: event filtering, cross-workspace routing, and the switch for legacy product event subscription. See [`subscription`](#subscription) below.
* `workspace` - (Required, ForceNew, String) The workspace ID, which is used to isolate notification policy resources for different business workspaces. Example: `default-cms-xxxx-cn-hangzhou`.

---

### `notify_strategy`

The notify_strategy supports the following:

* `custom_template_entries` - (Optional, List) The list of custom notification templates. See [`custom_template_entries`](#notify_strategy-custom_template_entries) below.
* `description` - (Optional, String) The description of the notification strategy.
* `grouping_setting` - (Optional, Set) The grouping and merging settings. See [`grouping_setting`](#notify_strategy-grouping_setting) below.
* `ignore_restored_notification` - (Optional, Bool) Indicates whether to ignore notifications for recovered events. `true` means no recovery notification is sent.
* `routes` - (Optional, List) The notification channel routing settings. See [`routes`](#notify_strategy-routes) below.

---

### `notify_strategy-custom_template_entries`

The notify_strategy-custom_template_entries supports the following:

* `template_uuid` - (Optional, String) The UUID of the template.

---

### `notify_strategy-grouping_setting`

The notify_strategy-grouping_setting supports the following:

* `grouping_keys` - (Optional, List) The event fields used to group and merge notifications. Events sharing the same values are merged into a single notification. An empty list means no grouping.
* `period_min` - (Optional, Int) The check period in minutes. This parameter does not take effect on this API and does not need to be set.
* `silence_sec` - (Optional, Int) The silence duration in seconds. This parameter does not take effect on this API and does not need to be set.
* `times` - (Optional, Int) The number of triggers. This parameter does not take effect on this API and does not need to be set.

---

### `notify_strategy-routes`

The notify_strategy-routes supports the following:

* `channels` - (Optional, List) The notification channels. See [`channels`](#notify_strategy-routes-channels) below.
* `digital_employee_name` - (Optional, String) The name of the digital employee. This parameter is required when enableRca is set to true.
* `effect_time_range` - (Optional, Set) The effective time range. See [`effect_time_range`](#notify_strategy-routes-effect_time_range) below.
* `enable_rca` - (Optional, Bool) Specifies whether to enable Root Cause Analysis (RCA).
* `filter_setting` - (Optional, Set) Route-level event filtering. See [`filter_setting`](#notify_strategy-routes-filter_setting) below.

---

### `notify_strategy-routes-channels`

The notify_strategy-routes-channels supports the following:

* `channel_type` - (Optional, String) The channel type. Valid values: `WEBHOOK`, `DING`, `WEIXIN`, `FEISHU`, `SLACK`, `TEAMS`, `CONTACT`, `GROUP`, `DUTY`, `DING_COOL_APP`.
* `enabled_sub_channels` - (Optional, Set) The enabled notification methods. It is required only when `channel_type` is `CONTACT`, `GROUP` or `DUTY`. Valid values: `EMAIL`, `SMS`, `VOICE`, `DING`, `WEIXIN`, `FEISHU`, `WEBHOOK`.
* `receivers` - (Optional, List) The list of recipient identifiers for the channel. At least one item is required. `ListAlertWebhooks` and `ListAlertRobots` accept a `workspace` filter when you need to list receivers visible in a particular workspace. The CMS 1.0 `alicloud_cms_alarm_contact` and `alicloud_cms_alarm_contact_group` resources manage CMS 1.0 contact objects and do not provide the CMS 2.0 identifiers used here. Obtain the value from the Cms 2.0 OpenAPI or console: `WEBHOOK` uses the `id` of an `alicloud_cms_alert_webhook` resource, or the `webhookId` of an existing webhook listed by `ListAlertWebhooks`; `DING`, `WEIXIN`, `FEISHU`, `SLACK` and `DING_COOL_APP` use the `robotId` of a robot listed by `ListAlertRobots` (the `types` filter of that action accepts exactly these channel types); `TEAMS` uses the `alertRobotId` returned by `CreateAlertRobot` with `type=TEAMS`; the `types` filter of `ListAlertRobots` does not accept `TEAMS`, so do not use that filter to look up the ID; `CONTACT` uses the contact ID listed by `ListContacts`, `GROUP` uses the contact group ID listed by `ListContactGroups`, and `DUTY` uses the `oncallScheduleId` of an on-call schedule listed by `ListOncallSchedules`, which accepts an optional `workspace` filter.

---

### `notify_strategy-routes-effect_time_range`

The notify_strategy-routes-effect_time_range supports the following:

* `day_in_week` - (Optional, List) The effective days of the week. Valid values: `0` to `6` (0 indicates Sunday and 6 indicates Saturday).
* `end_time_in_minute` - (Optional, Int) The end time in minutes. Valid values: `0` to `1439`.
* `start_time_in_minute` - (Optional, Int) The start time in minutes. Valid values: `0` to `1438`.
* `time_zone` - (Optional, String) The time zone, such as Asia/Shanghai.

---

### `notify_strategy-routes-filter_setting`

The notify_strategy-routes-filter_setting supports the following:

* `conditions` - (Optional, List) Filter conditions. See [`conditions`](#notify_strategy-routes-filter_setting-conditions) below.
* `expression` - (Optional, String) The relational expression.
* `relation` - (Optional, String) The logical relationship between conditions.

---

### `notify_strategy-routes-filter_setting-conditions`

The notify_strategy-routes-filter_setting-conditions supports the following:

* `field` - (Optional, String) The filter field.
* `op` - (Optional, String) The filter operator.
* `value` - (Optional, String) The filter value.

---

### `response_plan`

The response_plan supports the following:

* `auto_recover_seconds` - (Optional, Int) The auto-recovery duration in seconds. An event is recovered automatically when it is not triggered again within this duration.
* `escalation_id` - (Optional, List, Computed) The list of escalation plan IDs.
* `pushing_setting` - (Optional, Set) Action integration push settings. See [`pushing_setting`](#response_plan-pushing_setting) below.
* `repeat_notify_setting` - (Optional, Set) Repeated notification configuration. See [`repeat_notify_setting`](#response_plan-repeat_notify_setting) below.

---

### `response_plan-pushing_setting`

The response_plan-pushing_setting supports the following:

* `alert_action_ids` - (Optional, List) The list of alert action integration IDs triggered by alerts.
* `restore_action_ids` - (Optional, List) The list of action integration IDs triggered upon recovery.

---

### `response_plan-repeat_notify_setting`

The response_plan-repeat_notify_setting supports the following:

* `end_incident_state` - (Optional, String) The incident state at which repeated notifications stop. For example: `RECOVERED`.
* `repeat_interval` - (Optional, Int) The interval between repeated notifications, in seconds.

---

### `subscription`

The subscription supports the following:

* `filter_setting` - (Optional, Set, Computed) Event content filtering. The server fills in defaults when it is not specified. See [`filter_setting`](#subscription-filter_setting) below.
* `subscribe_legacy_event` - (Optional, Bool) Specifies whether to subscribe to legacy product events (events with an empty workspace, such as CMS 1.0, ARMS, or SLS events).
* `workspace_filter_setting` - (Optional, Set) Cross-workspace event routing (global subscription). See [`workspace_filter_setting`](#subscription-workspace_filter_setting) below.

---

### `subscription-filter_setting`

The subscription-filter_setting supports the following:

* `conditions` - (Optional, List) Filter conditions. See [`conditions`](#subscription-filter_setting-conditions) below.
* `expression` - (Optional, Computed, String) Relational expression.
* `relation` - (Optional, Computed, String) Condition relationship.

---

### `subscription-workspace_filter_setting`

The subscription-workspace_filter_setting supports the following:

* `tag_selector` - (Optional, Set) The tag selector. See [`tag_selector`](#subscription-workspace_filter_setting-tag_selector) below.
* `workspace_uuids` - (Optional, List) The list of workspace UUIDs.

---

### `subscription-workspace_filter_setting-tag_selector`

The subscription-workspace_filter_setting-tag_selector supports the following:

* `conditions` - (Optional, List) The filter conditions. See [`conditions`](#subscription-workspace_filter_setting-tag_selector-conditions) below.
* `expression` - (Optional, String) The relational expression.
* `relation` - (Optional, String) The condition relation.

---

### `subscription-workspace_filter_setting-tag_selector-conditions`

The subscription-workspace_filter_setting-tag_selector-conditions supports the following:

* `field` - (Optional, String) The filter field.
* `op` - (Optional, String) The filter operator.
* `value` - (Optional, String) The filter value.

---

### `subscription-filter_setting-conditions`

The subscription-filter_setting-conditions supports the following:

* `field` - (Optional, String) Filter field.
* `op` - (Optional, String) Filter operator.
* `value` - (Optional, String) The filter value.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above. The value is formulated as `<uuid>:<workspace>`. The uuid is server-generated and never contains a colon, so a workspace name that itself contains colons (for example `team:prod`) stays whole after the first colon.
* `uuid` - (String) The unique identifier of the notification policy, which is generated by the server on creation.
* `response_plan_id` - (Computed, String, Available since v2.7.0) The ID of the response plan defined by the notification policy. The response plan is created and deleted together with the notification policy and shares the notification policy UUID, so the value equals `uuid` when `response_plan` is present. The value is empty when the policy has no response plan. Use a non-empty value wherever a Cms 2.0 API requires the response plan ID, for example the `pushingSetting.responsePlanId` field of an event subscription.
* `create_time` - (String) The creation time.
* `update_time` - (String) The update time.
* `user_id` - (String) The user ID.
* `version` - (Int) The optimistic lock version of the policy. It is maintained by the server and increases on every successful update.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Event Notify Policy.
* `delete` - (Defaults to 5 mins) Used when delete the Event Notify Policy.
* `update` - (Defaults to 5 mins) Used when update the Event Notify Policy.

## Import

Cms Event Notify Policy can be imported using the id, which consists of uuid and workspace, e.g.

```shell
$ terraform import alicloud_cms_event_notify_policy.example <uuid>:<workspace>
```
