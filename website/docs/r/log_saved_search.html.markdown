---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_log_saved_search"
description: |-
  Provides a SLS Saved Search (Quick Search) resource.
---

# alicloud_log_saved_search

Provides a Log Service (SLS) Saved Search (Quick Search) resource. A saved search stores a query statement together with its target logstore so it can be reused in the console or by alerts.

For information about SLS Saved Search and how to use it, see [What is SLS Saved Search](https://www.alibabacloud.com/help/en/sls/saved-search).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** A saved search name is unique within a project, and the API has no idempotency token: if a saved search with the same name already exists, creation fails instead of adopting the existing one. Use `terraform import` to take an existing saved search under management.

## Example Usage

Basic Usage

```terraform
resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_log_project" "default" {
  project_name = "terraform-example-${random_integer.default.result}"
  description  = "terraform-example"
}

resource "alicloud_log_store" "default" {
  project_name  = alicloud_log_project.default.project_name
  logstore_name = "tf-example-store"
}

resource "alicloud_log_saved_search" "default" {
  project      = alicloud_log_project.default.project_name
  name         = "tf-example-saved-search"
  logstore     = alicloud_log_store.default.logstore_name
  search_query = "* and STATUS: 200"
  display_name = "example saved search"
  topic        = "example-topic"
}
```

## Argument Reference

The following arguments are supported:

* `project` - (Required, ForceNew, String) The name of the project that the saved search belongs to.
* `name` - (Required, ForceNew, String) The name of the saved search. It must be 3 to 63 characters long and unique within the project.
* `logstore` - (Required, String) The logstore that the saved search applies to.
* `search_query` - (Required, String) The query statement. It can contain a search statement and an analytics statement separated by `|`, for example `* and STATUS: 200 | select count(*) as total`.
* `display_name` - (Required, String) The display name of the saved search.
* `topic` - (Optional, Computed, String) The topic of the logstore for the saved search, used to further narrow the search scope. The default is an empty string, which means no topic filter; removing the attribute from the configuration clears the topic.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The Terraform resource id, in the format `<project>:<name>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 2 mins) Used when creating the saved search (including the pre-create name conflict check).
* `read` - (Defaults to 1 min) Used when reading the saved search.
* `update` - (Defaults to 2 mins) Used when updating the saved search.
* `delete` - (Defaults to 2 mins) Used when deleting the saved search.

## Import

SLS Saved Search can be imported using the id, in the format `<project>:<name>`, e.g.

```shell
$ terraform import alicloud_log_saved_search.example tf-example-project:tf-example-saved-search
```
