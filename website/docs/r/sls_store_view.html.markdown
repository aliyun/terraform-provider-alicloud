---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sls_store_view"
description: |-
  Provides an Alicloud SLS StoreView resource.
---

# alicloud_sls_store_view

Provides a Simple Log Service (SLS) data view (StoreView) resource. A data view presents the logstores or metricstores of one or more projects as a single queryable view; the view itself belongs to the project given by `project_name`, and every entry of `stores` references a store that must already exist.

For information about SLS StoreView and how to use it, see [StoreView](https://www.alibabacloud.com/help/en/sls/developer-reference/api-sls-2020-12-30-dir-storeview/).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The resource ID is `<project_name>:<store_view_name>`. `project_name`, `store_view_name` and `store_type` cannot be changed in place; changing any of them destroys the current data view and creates a new one.

-> **NOTE:** The API omits an empty `query`, so removing `query` from a store block or setting it to an empty string clears the query on the server. The provider keeps the configured form in state, so both changes converge without a permanent diff.

-> **NOTE:** At least one `stores` block must be configured. The provider rejects a configuration without any store before sending a request.

-> **NOTE:** If `CreateStoreView` returns `400 StoreViewAlreadyExist`, creation fails with the original error and the existing data view is not adopted into state. Import that view with `terraform import` using the ID `<project_name>:<store_view_name>` to manage it, or remove it before retrying. Recovery read-back is used only when a write may have reached the server but its result is uncertain because of a transport error, timeout or 5xx response.

-> **NOTE:** SLS projects live in a single region. The provider remembers the region and endpoint that last managed the data view (on create, import and every successful refresh); if the provider `region` or SLS endpoint changes so that it no longer matches, refresh, update and destroy fail with a configuration error and keep the state instead of treating the data view as deleted. A `404 StoreViewNotExist` response means the data view was deleted. A `404 ProjectNotExist` response means the parent project was deleted only when it comes from the recorded region and endpoint; otherwise it reports a configuration error because SLS also returns `404 ProjectNotExist` for a request sent to a region that does not host the project.

## Example Usage

```terraform
variable "project_name" {
  default = "terraform-example-project"
}

variable "store_view_name" {
  default = "example_view"
}

resource "alicloud_log_project" "default" {
  project_name = var.project_name
  description  = "terraform example project for sls store view"
}

resource "alicloud_log_store" "default" {
  project_name  = alicloud_log_project.default.project_name
  logstore_name = "example_store"
}

resource "alicloud_sls_store_view" "default" {
  project_name    = alicloud_log_project.default.project_name
  store_view_name = var.store_view_name
  store_type      = "logstore"

  stores {
    project    = alicloud_log_project.default.project_name
    store_name = alicloud_log_store.default.logstore_name
    query      = "*"
  }
}
```

## Argument Reference

The following arguments are supported:

* `project_name` - (Required, ForceNew, String) The name of the SLS project that owns the data view. The project must already exist. The name must be 3 to 63 characters long, contain only lowercase letters, digits and hyphens (`-`), and start and end with a lowercase letter or digit. Changing this creates a new data view.
* `store_type` - (Required, ForceNew, String) The type of the referenced stores. Valid values: `logstore`, `metricstore`. Every `stores` block must reference a store of this type. Changing this creates a new data view.
* `store_view_name` - (Required, ForceNew, String) The name of the data view. The name must be 3 to 62 characters long, start with a lowercase letter, and contain only lowercase letters, digits and underscores (`_`). Changing this creates a new data view.
* `stores` - (List) The logstores or metricstores aggregated by the data view. At least one `stores` block must be configured. See [`stores`](#stores) below.

---

### `stores`

The stores supports the following:

* `project` - (Required, String) The name of the project that owns the referenced store. The name must be 3 to 63 characters long, contain only lowercase letters, digits and hyphens (`-`), and start and end with a lowercase letter or digit. The project must be readable by the account that runs the request.
* `query` - (Optional, String) The query statement applied when the store is read through the data view, for example `*`. If omitted, the store is read without an extra query condition. Removing `query` or setting it to an empty string clears the stored query on update.
* `store_name` - (Required, String) The name of the referenced logstore or metricstore. The store type must match `store_type`.

## Attributes Reference

The following attributes are exported:

* `id` - (Computed, String) The resource ID in the format of `<project_name>:<store_view_name>`.

## Import

SLS data view can be imported using the id, e.g.

```shell
$ terraform import alicloud_sls_store_view.example <project_name>:<store_view_name>
```
