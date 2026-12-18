---
subcategory: "Data Lake Formation (DLF)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dlf_next_catalogs"
sidebar_current: "docs-alicloud-datasource-dlf-next-catalogs"
description: |-
  Provides a list of DLF Next Catalogs to the user.
---

# alicloud_dlf_next_catalogs

This data source provides the DLF Next Catalogs of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.5.0.

## Example Usage

Basic Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

resource "alicloud_dlf_next_catalog" "default" {
  name = "terraform-example"
  type = "PAIMON"
}

data "alicloud_dlf_next_catalogs" "default" {
  catalog_name_pattern = alicloud_dlf_next_catalog.default.name
}

output "first_catalog_name" {
  value = data.alicloud_dlf_next_catalogs.default.catalogs.0.name
}
```

## Argument Reference

The following arguments are supported:

* `catalog_name_pattern` - (Optional, String) The catalog name pattern passed to the ListCatalogs `catalogNamePattern` query parameter. The DLF API definition does not document the pattern matching syntax, so treat it as a service-side name pattern and combine it with `name_regex` or `ids` when deterministic filtering is required.
* `name_regex` - (Optional, String) A regex string to filter the returned catalog names.
* `ids` - (Optional, Computed, List) A list of catalog names to filter. The matched catalog names are also returned in `ids`.
* `output_file` - (Optional, String) File name where to save the data source results.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The data source id derived from the matched catalog names.
* `ids` - (List) A list of matched catalog names.
* `names` - (List) A list of matched catalog names.
* `catalogs` - (List) A list of DLF Next Catalogs. See [`catalogs`](#catalogs) below.

---

### `catalogs`

The catalogs supports the following attributes:

* `name` - (String) The name of the catalog.
* `type` - (String) The type of the catalog.
* `options` - (Map) The configuration options of the catalog.
* `is_shared` - (Bool) Whether the catalog is shared.
* `share_id` - (String) The share ID of the catalog.
* `catalog_id` - (String) The ID of the catalog (`clg-...`). The DLF permission APIs address a catalog by this ID, not by its name.
* `id` - (String) The catalog name, which is also the Terraform resource id of `alicloud_dlf_next_catalog`.
* `status` - (String) The status of the catalog. Valid values: `NEW`, `INITIALIZING`, `INITIALIZE_FAILED`, `RUNNING`, `TERMINATED`, `DELETING`, `DELETE_FAILED`, `DELETED`, `STORAGE_RESTRICTED`.
* `owner` - (String) The owner of the catalog.
* `created_at` - (String) The creation time of the catalog, in milliseconds since the epoch, as a string.
* `created_by` - (String) The creator of the catalog.
* `updated_at` - (String) The update time of the catalog, in milliseconds since the epoch, as a string.
* `updated_by` - (String) The updater of the catalog.

## RAM Permissions

The data source calls the DLF Next API, which is authorized at the API (RAM) layer. The provider does not automatically grant any RAM permissions to the execution identity (the AccessKey, STS token or RAM role used to run Terraform); the credentials used for `terraform plan`/`apply` must already hold the actions below.

* `dlf:ListCatalogs` - list catalogs (required to read the data source). The exact action set follows the current DLF RAM / CLI official documentation; `dlf:ListCatalogs` is the minimum required action.
