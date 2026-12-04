---
subcategory: "RAM"
layout: "alicloud"
page_title: "Alicloud: alicloud_ram_account_access_key_policy"
description: |-
  Provides a Alicloud RAM Account Access Key Policy resource.
---

# alicloud_ram_account_access_key_policy

Provides a RAM Account Access Key Policy resource. It manages the account-level network access restriction policy for permanent AccessKeys of the Alibaba Cloud account, both the primary account and its RAM users.

For information about RAM Account Access Key Policy and how to use it, see [SetAccessKeyPolicyForAccount](https://www.alibabacloud.com/help/en/ram/developer-reference/api-ims-2019-08-15-setaccesskeypolicyforaccount).

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** This policy applies to permanent AccessKeys of the account, not to a single key or STS tokens. RocketMQ, RabbitMQ, MQTT, Simple Message Queue (formerly MNS), EventBridge, CloudMonitor HTTP reporting, and Hologres are excluded from this policy. An Active policy restricts callers within that scope: a document that omits `ClassicWhiteList` rules denies all classic (public) network calls, and a document that omits `VPCWhiteList` rules denies all VPC network calls. Always keep the networks you connect from in the allow list, or use `Status = "Inactive"` to store a policy without enforcing it. An AccessKey-level policy, managed by `alicloud_ram_access_key_policy`, takes precedence over this account-level policy.

-> **NOTE:** There is no dedicated delete API for the network access restriction policy. Destroying this resource clears all whitelist rules by setting a disabled policy with no statements (`{"Version":1,"Status":"Inactive","Statements":[]}`) via the `SetAccessKeyPolicyForAccount` API. A disabled policy that carries no statements is treated as "no policy" (equivalent to never having configured one), so a policy document of this form is not considered a managed resource. For the same reason, configuring `access_key_policy` as `{}` or as that disabled empty baseline is rejected during planning: to clear the account-level policy, destroy the resource instead of configuring the empty baseline.

## Example Usage

```terraform
resource "alicloud_ram_account_access_key_policy" "default" {
  access_key_policy = jsonencode({
    Version = 1
    Status  = "Active"
    Statements = [
      {
        Type   = "ClassicWhiteList"
        IPList = ["0.0.0.0/0", "::/0"]
      },
      {
        Type   = "VPCWhiteList"
        Value  = "AllowAllVPC"
        IPList = ["0.0.0.0/0", "::/0"]
      },
    ]
  })
}
```

## Argument Reference

The following arguments are supported:

* `access_key_policy` - (Required, String) The account-level network access restriction policy, in JSON format. For the structure of the policy document, see [SetAccessKeyPolicy](https://www.alibabacloud.com/help/en/ram/developer-reference/api-ims-2019-08-15-setaccesskeypolicy). The document can contain at most 160,000 characters and supports the following fields:
  * `Version` - (Optional) The policy version. The only valid value is `1`.
  * `Status` - (Required) Whether the policy is enforced. Valid values: `Active`, `Inactive`.
  * `Statements` - (Required) A non-null array of policy statements. The document can contain at most 8 statements, including at most 1 `ClassicWhiteList` statement. Each statement supports the following fields:
    * `Type` - (Required) The network type. Valid values: `ClassicWhiteList`, `VPCWhiteList`.
    * `Value` - (Required for `VPCWhiteList`) The VPC ID or `AllowAllVPC`. This field must not be set for `ClassicWhiteList`.
    * `IPList` - (Required) An array of allowed IP addresses and CIDR blocks. Each statement can contain at most 50 entries. If a `ClassicWhiteList` `IPList` contains `0.0.0.0/0`, it must also contain `::/0`, and vice versa. A `VPCWhiteList` statement whose `Value` is `AllowAllVPC` must use exactly `["0.0.0.0/0", "::/0"]`. When `Value` is a specific VPC ID, `IPList` must not contain `0.0.0.0/0` or `::/0`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource, which is the Alibaba Cloud account ID. The account-level policy is a per-account singleton.

## Import

RAM Account Access Key Policy can be imported using the account ID, e.g.

```shell
$ terraform import alicloud_ram_account_access_key_policy.example <account_id>
```
