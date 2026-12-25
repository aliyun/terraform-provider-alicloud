---
subcategory: "Bailian (Model Studio)"
layout: "alicloud"
page_title: "Alicloud: alicloud_bailian_workspace_member"
description: |-
  Provides a Bailian (Model Studio) organization member resource.
---

# alicloud_bailian_workspace_member

Provides a Bailian (Model Studio) organization member resource. The member APIs live under the `/tokenplan/organization/*` path and manage an organization-level member; `account_name` is the member account display name and `org_role_code` is its organization role.

For information about Model Studio organization members and how to use them, see [Manage members](https://www.alibabacloud.com/help/en/model-studio/developer-reference/).

-> **NOTE:** Available since v2.7.0. The Model Studio control-plane APIs are available in `cn-beijing` and `ap-southeast-1`.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-beijing"
}

variable "name" {
  default = "terraform-example"
}

resource "alicloud_bailian_workspace_member" "default" {
  account_name  = var.name
  org_role_code = "ORG_MEMBER"
  spec_type     = "standard"
}
```

## Argument Reference

The following arguments are supported:

* `account_name` - (Required, ForceNew, String) The member account display name. Changing this creates a new member. The server-side display name is mutable (an account rename), so refresh keeps the configured value instead of adopting the echo: an out-of-band rename does not replace the member, and it is still found by its immutable account id.
* `org_role_code` - (Optional, String) The organization role code. Valid values: `ORG_ADMIN`, `ORG_MEMBER`. Default `ORG_MEMBER`.
* `spec_type` - (Optional, ForceNew, String) The spec type. Valid values: `standard`, `pro`, `max`. Changing this creates a new member.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of the member. It is the member account id.
* `status` - The member status. `ACTIVE` or `FROZEN`.
* `email` - The member email.
* `org_id` - The organization id.
* `gmt_create` - The creation time of the member (ISO 8601 string).
* `seat_id` - The seat id assigned to the member.
* `account_biz_id` - The member business id.
* `api_key_id` - The API key id bound to the member seat.
* `masked_api_key` - The masked API key bound to the member seat.

## Import

Bailian workspace member can be imported using the id, e.g.

```shell
terraform import alicloud_bailian_workspace_member.example <account_id>
```
