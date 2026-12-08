---
subcategory: "Elastic Desktop Service (ECD)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecd_custom_properties"
sidebar_current: "docs-alicloud-datasource-ecd-custom-properties"
description: |-
  Provides a list of Ecd Custom Properties to the user.
---

# alicloud_ecd_custom_properties

This data source provides the Ecd Custom Properties of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.176.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecd_custom_properties" "ids" {
  ids = ["example_id"]
}
output "ecd_custom_property_id_1" {
  value = data.alicloud_ecd_custom_properties.ids.properties.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Custom Property IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `properties` - A list of Ecd Custom Properties.

---

### `properties`

The properties supports the following attributes:

* `custom_property_id` - (String) The first ID of the resource.
* `id` - (String) The ID of the Custom Property.
* `property_key` - (String) The Custom attribute key.
* `property_values` - Custom attribute sets the value of.

---

### `properties-property_values`

The property_values supports the following attributes:

* `property_value` - (String) The value of an attribute.
* `property_value_id` - (String) The value of an attribute id.
