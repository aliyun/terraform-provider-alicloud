---
subcategory: "RAM"
layout: "alicloud"
page_title: "Alicloud: alicloud_ram_account_access_key_policy"
description: |-
  Provides the account-level network access restriction policy of the current Alibaba Cloud account.
---

# alicloud_ram_account_access_key_policy

Provides the account-level network access restriction policy for permanent AccessKeys of the Alibaba Cloud account, both the primary account and its RAM users. The policy does not apply to STS tokens. RocketMQ, RabbitMQ, MQTT, Simple Message Queue (formerly MNS), EventBridge, CloudMonitor HTTP reporting, and Hologres are excluded from this policy.

For information about RAM Account Access Key Policy and how to use it, see [SetAccessKeyPolicyForAccount](https://www.alibabacloud.com/help/en/ram/developer-reference/api-ims-2019-08-15-setaccesskeypolicyforaccount).

-> **NOTE:** Available since v2.5.0.

## Example Usage

```terraform
data "alicloud_ram_account_access_key_policy" "default" {}

output "access_key_policy" {
  value = data.alicloud_ram_account_access_key_policy.default.access_key_policy
}
```

## Argument Reference

This data source has no configurable arguments. It always reads the account-level policy of the account the provider is configured for.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The Alibaba Cloud account ID.
* `access_key_policy` - (String) The account-level network access restriction policy, in JSON format, as returned by `GetAccessKeyPolicyForAccount`. It is an empty string when no account-level policy is configured.
