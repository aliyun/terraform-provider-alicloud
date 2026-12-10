---
subcategory: "Direct Mail"
layout: "alicloud"
page_title: "Alicloud: alicloud_direct_mail_receiverses"
sidebar_current: "docs-alicloud-datasource-direct-mail-receiverses"
description: |-
  Provides a list of Direct Mail Receiverses to the user.
---

# alicloud_direct_mail_receiverses

This data source provides the Direct Mail Receiverses of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.125.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_direct_mail_receiverses" "example" {
  ids        = ["ca73b1e4fb0df7c935a5097a****"]
  name_regex = "the_resource_name"
}

output "first_direct_mail_receivers_id" {
  value = data.alicloud_direct_mail_receiverses.example.receiverses.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Receivers IDs.
* `key_word` - (Optional, String) The key word.
* `name_regex` - (Optional, String) A regex string to filter results by Receivers name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, Int) The status of the resource. Valid Values: `0` means uploading, `1` means upload completed.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Receivers names.
* `receiverses` - A list of Direct Mail Receiverses.

---

### `receiverses`

The receiverses supports the following attributes:

* `create_time` - (String) The creation time of the resource.
* `description` - (String) The description.
* `id` - (String) The ID of the Receivers.
* `receivers_alias` -(String) The Receivers Alias.
* `receivers_id` - (String) The first ID of the resource.
* `receivers_name` - (String) The name of the resource.
* `status` - (Int) The status of the resource.
