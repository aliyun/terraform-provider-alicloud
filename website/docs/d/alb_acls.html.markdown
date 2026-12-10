---
subcategory: "Application Load Balancer (ALB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_alb_acls"
sidebar_current: "docs-alicloud-datasource-alb-acls"
description: |-
  Provides a list of Application Load Balancer (ALB) Acls to the user.
---

# alicloud_alb_acls

This data source provides the Application Load Balancer (ALB) Acls of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.133.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_alb_acls" "ids" {}
output "alb_acl_id_1" {
  value = data.alicloud_alb_acls.ids.acls.0.id
}

data "alicloud_alb_acls" "nameRegex" {
  name_regex = "^my-Acl"
}
output "alb_acl_id_2" {
  value = data.alicloud_alb_acls.nameRegex.acls.0.id
}

```

## Argument Reference

The following arguments are supported:

* `acl_ids` - (Optional, List) The acl ids.
* `acl_name` - (Optional, String) The ACL Name.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Acl IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Acl name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) Resource Group to Which the Number.
* `status` - (Optional, String) The state of the ACL. Valid values:`Provisioning`,`Available`and`Configuring`.  `Provisioning`: The ACL is being created. `Available`: The ACL is available. `Configuring`: The ACL is being configured.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Acl names.
* `acls` - A list of Alb Acls.

---

### `acls`

The acls supports the following attributes:

* `acl_entries` - ACL Entries.
* `id` - (String) The ID of the Acl.
* `acl_id` - (String) Access Control Policy ID.
* `acl_name` - (String) The ACL Name.
* `address_ip_version` - (String) Address Protocol Version.
* `resource_group_id` - (String) Resource Group to Which the Number.
* `status` - (String) The state of the ACL. Valid values:`Provisioning` , `Available` and `Configuring`. `Provisioning`: The ACL is being created. `Available`: The ACL is available. `Configuring`: The ACL is being configured.

---

### `acls-acl_entries`

The acl_entries supports the following attributes:

* `description` - (String) Access Control Entries Note Description Length Is Limited to 1 to 256 Characters, Letters, digital, the Dash (-), a Forward Slash (/), Half a Period (.) and Underscores (_), Support Chinese Characters.
* `entry` - (String) The resource ID in terraform of Acl.
* `status` - (String) The status of the ACL entry. Valid values: `Adding` , `Available` and `Removing`. `Adding`: The entry is being added. `Available`: The entry is added and available. `Removing`: The entry is being removed.
