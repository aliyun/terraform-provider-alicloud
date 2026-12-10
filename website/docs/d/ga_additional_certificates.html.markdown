---
subcategory: "Global Accelerator (GA)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ga_additional_certificates"
sidebar_current: "docs-alicloud-datasource-ga-additional-certificates"
description: |-
  Provides a list of Ga Additional Certificates to the user.
---

# alicloud_ga_additional_certificates

This data source provides the Ga Additional Certificates of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.150.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ga_additional_certificates" "ids" {
  accelerator_id = "example_value"
  listener_id    = "example_value"
  ids            = ["example_value-1", "example_value-2"]
}
output "ga_additional_certificate_id_1" {
  value = data.alicloud_ga_additional_certificates.ids.certificates.0.id
}
```

## Argument Reference

The following arguments are supported:

* `accelerator_id` - (Required, String) The ID of the GA instance.
* `ids` - (Optional, Computed, List)  A list of Additional Certificate IDs.
* `listener_id` - (Required, String) The ID of the listener. Only HTTPS listeners support this parameter.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `certificates` - A list of Ga Additional Certificates.

---

### `certificates`

The certificates supports the following attributes:

* `accelerator_id` - (String) The ID of the GA instance.
* `certificate_id` - (String) The Certificate ID.
* `domain` - (String) The domain name specified by the certificate.
* `id` - (String) The ID of the Additional Certificate. The value formats as `<accelerator_id>:<listener_id>:<domain>`.
* `listener_id` - (String) The ID of the listener. Only HTTPS listeners support this parameter.
