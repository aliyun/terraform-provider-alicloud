---
subcategory: "RAM"
layout: "alicloud"
page_title: "Alicloud: alicloud_ram_saml_providers"
sidebar_current: "docs-alicloud-datasource-ram-saml-providers"
description: |-
  Provides a list of Ram Saml Providers to the user.
---

# alicloud_ram_saml_providers

This data source provides the Ram Saml Providers of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.114.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_ram_saml_providers" "example" {
  ids        = ["samlProviderName"]
  name_regex = "tf-testAcc"
}

output "first_ram_saml_provider_id" {
  value = data.alicloud_ram_saml_providers.example.providers.0.id
}
```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of SAML Provider IDs.
* `name_regex` - (Optional, String) A regex string to filter results by SAML Provider name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of SAML Provider names.
* `providers` - A list of Ram Saml Providers.

---

### `providers`

The providers supports the following attributes:

* `arn` - (String) The Alibaba Cloud Resource Name (ARN) of the IdP.
* `description` - (String) The description of SAML Provider.
* `encodedsaml_metadata_document` - (String) The encodedsaml metadata document.
* `id` - (String) The ID of the SAML Provider.
* `saml_provider_name` - (String) The saml provider name.
* `update_date` - (String) The update time.
