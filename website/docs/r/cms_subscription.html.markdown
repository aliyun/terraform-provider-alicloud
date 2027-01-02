---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_subscription"
description: |-
  Provides a Alicloud Cms Subscription resource.
---

# alicloud_cms_subscription

Provides a Cms Subscription resource. An event subscription selects the events to notify on and configures the push settings, workspace filter and agent routing used to deliver them.

-> **NOTE:** The notification strategy binding is exported as the computed `notify_strategy_id` attribute, not configured as an argument. Bind a notification strategy to events through `alicloud_cms_event_notify_policy` instead. Refresh and import recover an existing binding, and updates preserve it.

For information about Cms Subscription and how to use it, see [What is Subscription](https://next.api.alibabacloud.com/document/Cms/2024-03-30/CreateSubscription).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The subscription belongs to a Cms 2.0 workspace, and every request is sent to the endpoint of the region configured on the provider. Keep `workspace` and the provider `region` in the same region.

-> **NOTE:** Every optional block must configure at least one member. A block that is declared but empty is rejected during `terraform plan`, because the service neither stores nor returns an empty block. Optional strings and lists must not be set to an empty value and list members must not be null: omit an argument to clear it and the read path reports a cleared, omitted or empty value as null. `relation` is the exception: it is computed by the service, so an omitted `relation` keeps the value the service stores instead of clearing it. A block whose only member is not known until apply (for example a value from another resource) is accepted, because it is resolved before the request is sent. `filter_setting` must not set both `expression` and `relation`; the conflict is reported during `terraform plan` when both values are known there, and again before any request is sent when a dynamic value resolves to the conflicting pair.

-> **NOTE:** Writes and reads are retried by the provider only within the operation deadline: every request runs inside the operation context, so canceling the operation or reaching its deadline aborts the HTTP exchange, and no new attempt is sent after the operation stops. `CreateSubscription` has no idempotency token, so it is sent exactly once and is never resent, including on a throttling rejection (HTTP 429 or an explicit throttling error code): a throttling answer does not prove the first attempt was never processed, so the create is not replayed and its server-side result is reported as unknown. For a create, a server error (5xx), a throttling rejection or a lost response may follow a request the service already accepted: that error states the server-side result is unknown, and the workspace should be checked for a subscription with the requested name before retrying. A create aborted by the operation context may also have been processed, and it reports the same unknown outcome. The configured client connect and read timeouts still bound every request. A subscription id confirmed before a later step fails is kept in state, so the object stays refreshable and destroyable. Updates and deletes are idempotent for the same payload and are retried on transient failures instead, so a transport failure on those operations is safe to retry.

-> **NOTE:** `DeleteSubscription` removes a single object and its successful response returns the deleted subscription ID, so the delete is confirmed by that response and no follow-up absence check is issued; a `ResourceNotFound` answer during delete is treated as already removed. This differs from `alicloud_cms_alert_webhook`, whose batch delete is followed by an absence confirmation loop before the delete finishes.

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

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "terraform-example-cms-subscription"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.default.project_name
}

resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
  description       = "Event subscription managed by Terraform"

  filter_setting {
    relation = "AND"

    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "HighCPUUsage"
    }
  }
}
```

### Subscription with a Notification Policy Response Plan

The response plan is a sub-entity of the workspace notification policy. The policy
exports the response plan id as the computed `response_plan_id` attribute, and the
subscription references that attribute directly, so Terraform creates the policy
before the subscription and destroys the subscription before the policy. Both
resources must belong to the same workspace; the example creates them from the
same `alicloud_cms_workspace.default`.

A notification policy needs at least one route channel with a non-empty
`receivers` list, so the example creates a Cms 2.0 webhook with
`alicloud_cms_alert_webhook` and references its ID directly. The CMS 1.0
`alicloud_cms_alarm_contact` and `alicloud_cms_alarm_contact_group` resources
manage CMS 1.0 contact objects and do not provide the CMS 2.0 receiver IDs used
here. See [`agent_config-routes-channels`](#agent_config-routes-channels) for the
other receiver types and for optional workspace filtering.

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
  default = "terraform-example-cms-subscription-response-plan"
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

### Subscription with an AI Agent

The agent is a preset option of Cms: Terraform neither creates nor queries it, and the
subscription only carries the identifier the console shows. The example uses
`agent-nis`; see [`agent_uuid`](#agent_config) for the other preset value and for the
account, region and workspace that the agent itself requires. The subscription reads
back with `subscription_type` set to `AI_AGENT`. Add `routes` blocks when the agent
should deliver through specific channels and time windows, see
[`agent_config-routes`](#agent_config-routes).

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
  default = "terraform-example-cms-subscription-agent"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.default.project_name
}

resource "alicloud_cms_subscription" "default" {
  subscription_name = var.name
  workspace         = alicloud_cms_workspace.default.workspace_name
  description       = "Event subscription routed to a preset AI agent"

  agent_config {
    agent_uuid = "agent-nis"
  }
}
```

## Argument Reference

The following arguments are supported:

* `subscription_name` - (Required, String) The name of the subscription.
* `description` - (Optional, String) The description of the subscription. Cms does not return a cleared description, so a cleared or omitted value reads back as null; remove the argument to clear it and do not set an empty string.
* `workspace` - (Required, String, ForceNew) The name of the workspace the subscription belongs to. Changing this replaces the subscription: the previous subscription is deleted and a new one with a new id is created.
* `enable` - (Optional, Bool) Whether the subscription is enabled. Defaults to `true`. The enabled state is controlled by the separate enable and disable operations and is never part of the subscription body. An imported subscription whose read response omits the switch adopts this default.
* `subscribe_legacy_event` - (Optional, Bool) Whether events from Cms 1.0, ARMS and SLS resources that have no workspace are also subscribed. Defaults to `false`. The Cms contract treats `false` and `null` as the same value.
* `filter_setting` - (List) The event filter. At most one block is supported. See [`filter_setting`](#filter_setting) below.
* `pushing_setting` - (List) The push settings used by the subscription. At most one block is supported. See [`pushing_setting`](#pushing_setting) below.
* `workspace_filter_setting` - (List) The workspace filter applied when the subscription spans multiple workspaces. At most one block is supported. See [`workspace_filter_setting`](#workspace_filter_setting) below.
* `agent_config` - (List) The AI agent routing configuration of an agent subscription. At most one block is supported. See [`agent_config`](#agent_config) below.

---

### `filter_setting`

* `conditions` - (List) The event conditions. At most 100 conditions are supported. The order is significant: `expression` refers to a condition by its one-based position in this list. See [`conditions`](#filter_setting-conditions) below.
* `expression` - (Optional, String) The boolean expression over the conditions, for example `1 and 2 or 3`. Must not be set together with `relation`: the service ignores `relation` when `expression` is set, and the combination is rejected during `terraform plan` when both values are known there.
* `relation` - (Optional, String) The logical relation applied to all conditions when `expression` is empty. Valid values: `AND`, `OR`. The service echoes the relation it stores, so a configuration that omits this argument keeps the value read back from the service. A request that omits it still carries `AND`, the service default, so the filter is stored.

---

### `filter_setting-conditions`

* `field` - (Required, String) The JSON path of the event field, dot-notation is supported, for example `labels.alertname`.
* `op` - (Required, String) The comparison operator. The published Cms enum for this member is `IN`, `CONTAIN` and `EQ`; the parameter description also mentions `NOT_IN`, which the published enum does not list.
* `value` - (Required, String) The value to match. Multiple values are separated by commas when `op` is `IN`.

---

### `pushing_setting`

* `alert_action_ids` - (Optional, List) The IDs of the action integrations triggered when an alert fires. Use the action integration IDs configured in the Cms 2.0 console for the same workspace; Cms does not expose a Terraform resource for them. The order of the IDs is not significant.
* `restore_action_ids` - (Optional, List) The IDs of the action integrations triggered when an alert recovers. Use the action integration IDs configured in the Cms 2.0 console for the same workspace; Cms does not expose a Terraform resource for them. The order of the IDs is not significant.
* `template_uuid` - (Optional, String) The UUID of the message template configured in the Cms 2.0 console for the same workspace. Cms does not expose a Terraform resource for message templates, so obtain the UUID from the console or the OpenAPI.
* `response_plan_id` - (Optional, String) The ID of the response plan to trigger for the subscription. The response plan belongs to the workspace notification policy, and the policy must belong to the same workspace as the subscription. Reference the exported `alicloud_cms_event_notify_policy.<name>.response_plan_id` attribute instead of copying an ID by hand, so the policy and its response plan are created and destroyed together with the subscription dependency.

---

### `workspace_filter_setting`

* `workspace_uuids` - (Optional, List) The other workspaces whose events this global subscription also receives. Although the API member is named `workspaceUuids`, the Subscription API accepts and returns workspace names in this list. Pass `alicloud_cms_workspace.<name>.workspace_name`, not a notification-policy UUID. The top-level `workspace` argument also uses the workspace name. Leave it unset to receive only the events of the subscription's own workspace. When set, configure at least one non-empty value; the order of the values is not significant.

---

### `agent_config`

* `agent_uuid` - (Optional, String) The identifier of the agent that handles the subscription events. Cms does not expose an OpenAPI action or a Terraform resource that creates or lists agents, so the value cannot be looked up. The Cms 2.0 console currently offers two preset agents: `agent-nis`, the Network Intelligence Service (NIS) agent, and `polardbx-agent`, the PolarDB-X intelligent diagnostics agent. More agents may be added, so these values are not an exhaustive list and the provider does not validate the value locally. Whether an agent is available to your account, region and workspace, and whether it requires an instance of the product it belongs to, depends on that agent. Configure `agent_uuid`, at least one `routes` block, or both; a subscription configured with `agent_uuid` reads back with `subscription_type` set to `AI_AGENT`.
* `routes` - (List) The routing configuration of the agent. At most 64 routes are supported. See [`routes`](#agent_config-routes) below. The order of the routes is not significant.

---

### `agent_config-routes`

* `channels` - (List) The notification channels. At most 32 channels are supported per route. See [`channels`](#agent_config-routes-channels) below. The order of the channels is not significant.
* `effect_time_range` - (List) The time window in which the route is effective. At most one block is supported. See [`effect_time_range`](#agent_config-routes-effect_time_range) below.

---

### `agent_config-routes-channels`

* `channel_type` - (Optional, String) The channel type. Valid values: `WEBHOOK`, `DING`, `WEIXIN`, `FEISHU`, `SLACK`, `TEAMS`, `DING_COOL_APP`, `CONTACT`, `GROUP` and `DUTY`.
* `receivers` - (Optional, List) The receiver identifiers of the channel. It may be omitted for agent routes that do not require explicit receiver identifiers; an agent `WEBHOOK` route is valid without this list. When set, provide at least one item and at most 100 receivers; the order is not significant. `ListAlertWebhooks` and `ListAlertRobots` accept a `workspace` filter when you need to list receivers visible in a particular workspace. The CMS 1.0 `alicloud_cms_alarm_contact` and `alicloud_cms_alarm_contact_group` resources manage CMS 1.0 contact objects and do not provide the CMS 2.0 identifiers used here. For channels that require explicit receiver identifiers, obtain the value from the Cms 2.0 OpenAPI or console:
  - `WEBHOOK`: the `id` of an `alicloud_cms_alert_webhook` resource. Create the webhook in the same configuration and reference its ID directly, or use the `webhookId` of an existing webhook listed by `ListAlertWebhooks`.
  - `DING`, `WEIXIN`, `FEISHU`, `SLACK`, `DING_COOL_APP`: the `robotId` of a robot listed by `ListAlertRobots`. The `types` filter of that action accepts exactly these channel types.
  - `TEAMS`: create a Teams robot with `CreateAlertRobot` using `type=TEAMS` and use the returned `alertRobotId` as the receiver. The `types` filter of `ListAlertRobots` does not accept `TEAMS`, so do not use that filter to look up the ID.
  - `CONTACT`: the contact ID listed by `ListContacts`. `GROUP`: the contact group ID listed by `ListContactGroups`. `DUTY`: the `oncallScheduleId` of an on-call schedule listed by `ListOncallSchedules`, which accepts an optional `workspace` filter.
* `enabled_sub_channels` - (Optional, List) The enabled sub channels of a `CONTACT`, `GROUP` or `DUTY` channel, for example `EMAIL`, `SMS`, `VOICE`, `DING`, `WEIXIN`, `FEISHU` or `WEBHOOK`. Required when `channel_type` is `CONTACT`, `GROUP` or `DUTY`; the configuration is rejected locally when it is omitted. The order of the sub channels is not significant.

---

### `agent_config-routes-effect_time_range`

* `time_zone` - (Optional, String) The IANA time zone of the time window, for example `Asia/Shanghai`.
* `day_in_week` - (Optional, List) The effective days of a week. Valid values: `0-6`, where `0` is Sunday. The order of the days is not significant.
* `start_time_in_minute` - (Optional, Int) The start time of the window in minutes from 00:00. Valid values: `0` to `1438`.
* `end_time_in_minute` - (Optional, Int) The end time of the window in minutes from 00:00. Valid values: `0` to `1439`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the subscription.
* `notify_strategy_id` - (String) The UUID of the notification strategy linked to the subscription, or empty when no strategy is linked. This attribute is computed and preserved during updates.
* `user_id` - (String) The ID of the Alibaba Cloud account that owns the subscription.
* `subscription_type` - (String) The type of the subscription. Valid values: `NORMAL`, `AI_AGENT`. The type is derived by the service from the agent binding and is not part of the request: a subscription configured with `agent_uuid` reads back as `AI_AGENT`.
* `region_id` - (String) The region of the subscription. It is the region configured on the provider, which is also the region every subscription request is sent to.
* `create_time` - (String) The time when the subscription was created.
* `update_time` - (String) The time when the subscription was last updated.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Each value uses the Go duration format, such as `30s`, `5m` or `1h`:

* `create` - (Defaults to 5 mins) Used when creating the subscription.
* `read` - (Defaults to 5 mins) Used when refreshing or importing the subscription.
* `update` - (Defaults to 5 mins) Used when updating the subscription.
* `delete` - (Defaults to 5 mins) Used when deleting the subscription.

## Import

Cms Subscription can be imported using the workspace and the id, separated by a colon. Each component uses URL path percent-encoding when needed: encode `:` as `%3A` and `%` as `%25`. Ordinary identifiers remain unchanged.

```shell
$ terraform import alicloud_cms_subscription.example <workspace>:<id>
```

For example, workspace `team:prod` and subscription id `sub-1` use `team%3Aprod:sub-1`.

The workspace is required in the import ID: GetSubscription rejects a request without the workspace query parameter, so a bare subscription id cannot resolve the subscription. The composite `<workspace>:<id>` value is also the resource `id` in the Terraform state, so `terraform plan`-generated import blocks round-trip.
