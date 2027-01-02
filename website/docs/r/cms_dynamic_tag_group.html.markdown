---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_dynamic_tag_group"
description: |-
  Provides a Alicloud Cloud Monitor Service Dynamic Tag Group resource.
---

# alicloud_cms_dynamic_tag_group

Provides a Cloud Monitor Service Dynamic Tag Group resource.

For information about Cloud Monitor Service Dynamic Tag Group and how to use it, see [What is Dynamic Tag Group](https://www.alibabacloud.com/help/en/cloudmonitor/latest/createdynamictaggroup).

-> **NOTE:** Available since v1.142.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cms_dynamic_tag_group&exampleId=a79c7aa3-0bc8-4e94-fab4-8976e8c52dead2436476&activeTab=example&spm=docs.r.cms_dynamic_tag_group.0.a79c7aa30b&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_cms_alarm_contact_group" "default" {
  alarm_contact_group_name = var.name
}

resource "alicloud_cms_dynamic_tag_group" "default" {
  tag_key            = var.name
  contact_group_list = [alicloud_cms_alarm_contact_group.default.id]
  match_express {
    tag_value                = var.name
    tag_value_match_function = "all"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cms_dynamic_tag_group&spm=docs.r.cms_dynamic_tag_group.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `tag_key` - (Required, ForceNew, String) The tag keys of the cloud resources.
* `match_express_filter_relation` - (Optional, ForceNew, Computed, String) The relationship between the conditional expressions for the tag values of the cloud resources. Valid values: `and`, `or`.
* `contact_group_list` - (Required, ForceNew, List) The alert contact groups. The alert notifications of the application group are sent to the alert contacts that belong to the specified alert contact groups.
* `template_id_list` - (Optional, ForceNew, List) The IDs of the alert templates.
* `enable_install_agent` - (Optional, ForceNew, Bool, Available since v2.9.0) Specifies whether the CloudMonitor agent is automatically installed for the application group. Valid values: `true`, `false`. Defaults to `false`. This parameter is only sent when the application group is created and is not returned by the API, so it cannot be recovered by `terraform import`. After importing, either omit it from the configuration or add it to `lifecycle { ignore_changes = [enable_install_agent] }`; otherwise configuring the argument triggers a replacement when its value differs from the stored state, and an imported state has no value for this create-only argument.
* `enable_subscribe_event` - (Optional, ForceNew, Bool, Available since v2.9.0) Specifies whether the application group automatically subscribes to event notifications. Valid values: `true`, `false`. Defaults to `false`. This parameter is only sent when the application group is created and is not returned by the API, so it cannot be recovered by `terraform import`. After importing, either omit it from the configuration or add it to `lifecycle { ignore_changes = [enable_subscribe_event] }`; otherwise configuring the argument triggers a replacement when its value differs from the stored state, and an imported state has no value for this create-only argument.
* `tag_region_id` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The ID of the region to which the tags belong. When it is not configured during creation, the provider region is used. The value is read back from the API, so removing `tag_region_id` from the configuration keeps the current value instead of falling back to the provider region; set the desired region explicitly to change it, which forces a new resource. During `terraform import`, `tag_region_id` is not known yet and `DescribeDynamicTagRuleList` is queried with the provider region, so a tag group whose tags belong to another region can only be imported with a provider configured for that region. For a state created by an earlier provider version that has no `tag_region_id` recorded, if the tag group is not found in the provider region, refresh reports an error instead of removing it from the state: if the tag group exists in another region, configure the provider for that region (removing it from the state and re-importing also requires a provider configured for that region); if the tag group was deleted, remove it from the state.
* `match_express` - (Required, ForceNew, Set) The conditional expressions used to create an application group based on the tag. See [`match_express`](#match_express) below.

---

### `match_express`

The match_express supports the following:

* `tag_name` - (Computed, String, Available since v2.9.0) The key of the tag that is used to create the application group. If a specified key is attached to multiple resources, the resources that have the same key-value pair are added to the same group. The value is read-only and is read back from the API; it is the effective tag key of each condition and usually equals `tag_key`. Each condition uses the top-level `tag_key` as its tag name; a per-condition tag name cannot be configured separately.
* `tag_value` - (Required, ForceNew, String) The tag values of the cloud resources.
* `tag_value_match_function` - (Required, ForceNew, String) The method that is used to match the tag values of the cloud resources. Valid values: `all`, `startWith`, `endWith`, `contains`, `notContains`, `equals`.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Dynamic Tag Group.
* `status` - (String) The status of the Dynamic Tag Group.

## Import

Cloud Monitor Service Dynamic Tag Group can be imported using the id, e.g.

```shell
$ terraform import alicloud_cms_dynamic_tag_group.example <id>
```
