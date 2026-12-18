---
subcategory: "Apsara Devops (RDC)"
layout: "alicloud"
page_title: "Alicloud: alicloud_rdc_organizations"
sidebar_current: "docs-alicloud-datasource-rdc-organizations"
description: |-
  Provides a list of Rdc Organizations to the user.
---

# alicloud_rdc_organizations

This data source provides the Rdc Organizations of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.137.0.

-> **DEPRECATED:** This data source has been deprecated from version `1.238.0`.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "rdc-organizations-example"
}

resource "alicloud_rdc_organization" "default" {
  organization_name = var.name
  source            = var.name
}
data "alicloud_rdc_organizations" "ids" {
  ids = [alicloud_rdc_organization.default.id]
}
output "rdc_organization_id_1" {
  value = data.alicloud_rdc_organizations.ids.id
}

data "alicloud_rdc_organizations" "nameRegex" {
  name_regex = "^my-Organization"
}
output "rdc_organization_id_2" {
  value = data.alicloud_rdc_organizations.nameRegex.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Organization IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Organization name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `real_pk` - (Optional, String) User pk, not required, only required when the ak used by the calling interface is inconsistent with the user pk

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Organization names.
* `organizations` - A list of Rdc Organizations.

---

### `organizations`

The organizations supports the following attributes:

* `id` - (String) The ID of the Organization.
* `organization_id` - (String) The first ID of the resource.
* `organization_name` - (String) Company name.
