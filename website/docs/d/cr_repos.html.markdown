---
subcategory: "Container Registry (CR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cr_repos"
sidebar_current: "docs-alicloud-datasource-cr-repos"
description: |-
  Provides a list of Container Registry repositories.
---

# alicloud_cr_repos

-> **DEPRECATED:** This data source has been deprecated and will be removed in a future release.

This data source provides a list Container Registry repositories on Alibaba Cloud.

-> **NOTE:** Available since v1.35.0.

## Example Usage

```terraform
# Declare the data source
data "alicloud_cr_repos" "my_repos" {
  name_regex  = "my-repos"
  output_file = "my-repo-json"
}

output "output" {
  value = "${data.alicloud_cr_repos.my_repos.repos}"
}
```

## Argument Reference

The following arguments are supported:

* `namespace` - (Optional, String) Name of container registry namespace where the repositories are located in.
* `name_regex` - (Optional, String) A regex string to filter results by repository name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `enable_details` - (Optional, Bool) Boolean, false by default, only repository attributes are exported. Set to true if domain list and tags belong to this repository are needed. See `tags` in attributes.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of matched Container Registry Repositories. Its element is set to `names`.
* `names` - (List) A list of repository names.
* `repos` - A list of matched Container Registry Namespaces.

---

### `repos`

The repos supports the following attributes:

* `namespace` - (String) Name of container registry namespace where repo is located.
* `name` - (String) Name of container registry namespace.
* `summary` - (String) The repository general information.
* `repo_type` - (String) `PUBLIC` or `PRIVATE`, repository's visibility.
* `domain_list` - A list of repository domain.
* `tags` - A list of image tags belong to this repository. Each contains several attributes.

---

### `repos-domain_list`

The domain_list supports the following attributes:

* `public` - (String) Domain of public endpoint.
* `internal` - (String) Domain of internal endpoint, only in some regions.
* `vpc` - (String) Domain of vpc endpoint.

---

### `repos-tags`

The tags supports the following attributes:

* `tag` - (String) Tag of this image.
* `image_id` - (String) Id of this image.
* `digest` - (String) Digest of this image.
* `status` - (String) Status of this image.
* `image_size` - (Int) Status of this image, in bytes.
* `image_update` - (Int) Last update time of this image, unix time in nanoseconds.
* `image_create` - (Int) Create time of this image, unix time in nanoseconds.
