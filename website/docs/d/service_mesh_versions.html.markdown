---
subcategory: "Service Mesh"
layout: "alicloud"
page_title: "Alicloud: alicloud_service_mesh_versions"
sidebar_current: "docs-alicloud-datasource-service-mesh-versions"
description: |-
  Provides a list of Service Mesh Versions to the user.
---

# alicloud_service_mesh_versions

This data source provides ASM available versions in the specified region.

-> **NOTE:** Available since v1.161.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_service_mesh_versions" "default" {
  edition = "Default"
}
output "service_mesh_version" {
  value = data.alicloud_service_mesh_versions.versions.0.version
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) The ASM versions available for the ASM instance of the current edition. Its element formats as `<edition>:<version>`.
* `edition` - (Optional, String) The edition of the ASM instance. Valid values:
  - `Default`: `Standard` Edition
  - `Pro`: Professional Edition

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of ASM versions. Its element formats as `<edition>:<version>`.
* `versions` - A list of Service Mesh Service Meshes.

---

### `versions`

The versions supports the following attributes:

* `id` - (String) The ASM version id. It formats as `<edition>:<version>`.
* `version` - (String) The AMS version.
* `edition` - (String) The edition of the ASM instance.
