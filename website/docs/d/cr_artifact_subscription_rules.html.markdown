---
subcategory: "Container Registry (CR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cr_artifact_subscription_rules"
sidebar_current: "docs-alicloud-datasource-cr-artifact-subscription-rules"
description: |-
  Provides a list of Cr Artifact Subscription Rule owned by an Alibaba Cloud account.
---

# alicloud_cr_artifact_subscription_rules

This data source provides Cr Artifact Subscription Rule available to the user.[What is Artifact Subscription Rule](https://next.api.alibabacloud.com/document/cr/2018-12-01/CreateArtifactSubscriptionRule)

-> **NOTE:** Available since v1.287.0.

## Example Usage

```terraform
data "alicloud_cr_artifact_subscription_rules" "example" {
  instance_id    = "cri-xxx"
  enable_details = true
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) Instance ID
* `namespace_name` - (Optional, String) Namespace name
* `repo_name` - (Optional, String) Repository name
* `ids` - (Optional, Computed, List) A list of Artifact Subscription Rule IDs. The value is formulated as `<instance_id>:<artifact_subscription_rule_id>`.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Artifact Subscription Rule IDs.
* `rules` - A list of Artifact Subscription Rule Entries.

---

### `rules`

The rules supports the following attributes:

* `accelerate` - (Bool) Whether to enable acceleration.
* `artifact_subscription_rule_id` - (String) The first ID of the resource.
* `create_time` - (String) Creation time.
* `instance_id` - (String) Instance ID.
* `modified_time` - (String) Modification time.
* `namespace_name` - (String) Namespace name.
* `override` - (Bool) Whether to override existing tags.
* `platform` - (List) Subscription platform list.
* `region_id` - (String) The region ID of the resource.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `repo_name` - (String) Repository name.
* `source_domain` - (String) Source domain.
* `source_namespace_name` - (String) Source namespace name.
* `source_provider` - (String) Source image registry provider, e.
* `source_repo_name` - (String) Source repository name.
* `tag_count` - (Int) Number of tags to subscribe.
* `tag_regexp` - (String) Regular expression for subscribing tags.
* `id` - (String) The ID of the resource supplied above.
