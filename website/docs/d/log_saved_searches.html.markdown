---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_log_saved_searches"
description: |-
  This data source provides a list of SLS Saved Searches (Quick Searches) in one project.
---

# alicloud_log_saved_searches

This data source provides the saved searches (quick searches) of one SLS project.

-> **NOTE:** Available since v2.8.0.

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

data "alicloud_log_saved_searches" "default" {
  project = alicloud_log_project.default.project_name
  ids     = ["tf-example-saved-search"]
}
```

Filter by name regex:

```terraform
resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_log_project" "default" {
  project_name = "terraform-example-${random_integer.default.result}"
  description  = "terraform-example"
}

data "alicloud_log_saved_searches" "default" {
  project    = alicloud_log_project.default.project_name
  name_regex = "^tf-example-.*$"
}
```

## Argument Reference

The following arguments are supported:

* `project` - (Required, String) The name of the project to list saved searches for.
* `ids` - (Optional, Computed, List) A list of saved search names or `<project>:<name>` resource ids, used to filter the results by name. The matched names are returned here.
* `name_regex` - (Optional, String) A regex string, used to filter the results by saved search name.
* `output_file` - (Optional, String) File name where to save the results (in JSON format); can be used to check the full results offline.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The Terraform data source id, computed from the sorted matched saved search names.
* `ids` - (List) The names of the matched saved searches.
* `names` - (List) The names of the matched saved searches.
* `saved_searches` - (List) The matched saved searches, sorted by name. See [`saved_searches`](#saved_searches) below.

---

### `saved_searches`

* `id` - (String) The id of the saved search, in the format `<project>:<name>`.
* `project` - (String) The name of the project that the saved search belongs to.
* `name` - (String) The name of the saved search.
* `logstore` - (String) The logstore that the saved search applies to.
* `search_query` - (String) The query statement.
* `display_name` - (String) The display name of the saved search.
* `topic` - (String) The topic of the logstore for the saved search; an empty string means no topic filter.
