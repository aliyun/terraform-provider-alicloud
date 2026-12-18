---
layout: "alicloud"
page_title: "Alicloud: alicloud_caller_identity"
subcategory: "RAM"
sidebar_current: "docs-alicloud-datasource-caller-identity"
description: |-
    Provides the identity of the current Alibaba Cloud user.
---

# alicloud_caller_identity

This data source provides the identity of the current user.

-> **NOTE:** Available since v1.65.0.

## Example Usage

```terraform
data "alicloud_caller_identity" "current" {
}

output "current_user_arn" {
  value = "${data.alicloud_caller_identity.current.id}"
}
```

## Attributes Reference

The following attributes are exported:

* `id` - Principal ID.
* `arn` - (String) The Alibaba Cloud Resource Name (ARN) of the user making the call.
* `account_id` - (String) Account ID.
* `identity_type` - (String) The type of the princiapal. RAMUser for users.
