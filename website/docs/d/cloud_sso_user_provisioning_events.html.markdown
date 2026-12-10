---
subcategory: "Cloud SSO"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_sso_user_provisioning_events"
sidebar_current: "docs-alicloud-datasource-cloud-sso-user-provisioning-events"
description: |-
  Provides a list of Cloud Sso User Provisioning Event owned by an Alibaba Cloud account.
---

# alicloud_cloud_sso_user_provisioning_events

This data source provides Cloud Sso User Provisioning Event available to the user.[What is User Provisioning Event](https://next.api.alibabacloud.com/document/cloudsso/2021-05-15/GetUserProvisioningEvent)

-> **NOTE:** Available since v1.261.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-shanghai"
}

resource "alicloud_cloud_sso_directory" "defaultQSrGmc" {
  directory_global_access_status = "Disabled"
  password_policy {
    min_password_length          = "8"
    min_password_different_chars = "8"
    max_password_age             = "90"
    password_reuse_prevention    = "1"
    max_login_attempts           = "5"
  }
  mfa_authentication_setting_info {
    mfa_authentication_advance_settings = "OnlyRiskyLogin"
    operation_for_risk_login            = "EnforceVerify"
  }
  directory_name = "tfexample"
}


data "alicloud_cloud_sso_user_provisioning_events" "default" {
  directory_id = alicloud_cloud_sso_directory.defaultQSrGmc.id
}

output "alicloud_cloud_sso_user_provisioning_event_example_id" {
  value = data.alicloud_cloud_sso_user_provisioning_events.default.events.0.id
}
```

## Argument Reference

The following arguments are supported:

* `directory_id` - (Required, String) Directory ID
* `user_provisioning_id` - (Optional, String) The ID of the User Provisioning.
* `ids` - (Optional, Computed, List) A list of User Provisioning Event IDs. The value is formulated as `<directory_id>:<event_id>`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of User Provisioning Event IDs.
* `events` - A list of User Provisioning Event Entries.

---

### `events`

The events supports the following attributes:

* `content` - (String) Event content
* `create_time` - (String) The creation time of the resource
* `deletion_strategy` - (String) Processing policy when you delete a RAM user
* `directory_id` - (String) Directory ID
* `duplication_strategy` - (String) Conflict strategy
* `error_count` - (Float) Number of manual retry failures
* `error_info` - (String) Error message for last failure
* `event_id` - (String) Dead letter event ID
* `last_sync_time` - (String) Last synchronization time
* `principal_id` - (String) User Provisioning body ID
* `principal_name` - (String) User Provisioning body name
* `principal_type` - (String) User Provisioning body type
* `source_type` - (String) The type of the source action that triggered the event.
* `target_id` - (String) User Provisioning target ID
* `target_name` - (String) User Provisioning target name
* `target_path` - (String) RD path of User Provisioning target
* `target_type` - (String) User Provisioning target type
* `update_time` - (String) Event update time
* `user_provisioning_id` - (String) The ID of the User Provisioning.
* `id` - (String) The ID of the resource supplied above.
