---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_cloud_resource"
description: |-
  Provides a Cloud Monitor (CMS) 2.0 Cloud Resource Center resource.
---

# alicloud_cms_cloud_resource

Provides a Cloud Monitor (CMS) 2.0 Cloud Resource Center resource. The cloud resource center is an account-wide object that lets CMS manage the cloud resources of the account. It is activated in a single region, and that activation region controls the lifecycle.

For information about Cloud Monitor (CMS) 2.0 Cloud Resource Center and how to use it, see [What is Cloud Resource](https://next.api.alibabacloud.com/document/CMS/2024-03-30/GetCloudResource).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The cloud resource center is account-wide: `GetCloudResource` reports the same center, and the same activation region, from every region. `CreateCloudResource` and `DeleteCloudResource` only take effect through the activation region, so the provider, or the provider alias applied to this resource, must be configured with that region. Outside the account's default region the provider must also use the regional Cms endpoint, configured through the provider `endpoints` block (`cms = "cms.<region>.aliyuncs.com"`) or the `CMS_ENDPOINT` environment variable; otherwise the provider's writes are served by the default region and the resource rejects the activation-region mismatch. A mismatch is reported instead of silently acting on another region. Creating the resource enables the center (or adopts it idempotently when it is already enabled in the provider region), and deleting the resource disables it rather than only removing the Terraform state entry. Manage the center with a single resource per account, configured for its activation region, and do not manage it concurrently with other tooling. If a create request has taken effect but its read-back cannot confirm the center (for example a transient read failure), the resource is still recorded in the Terraform state with its planned `region` so the enabled center stays tracked instead of becoming an orphan. The create still reports an error: when the read-back reports a different activation region it names that region, and because the recorded entry then cannot manage the center through this provider, remove it with `terraform state rm` and import the center through a provider configured for the activation region. Otherwise run `terraform refresh` or `terraform plan` again to reconcile the entry.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_cms_cloud_resource" "default" {
  region = "cn-hangzhou"
}
```

To manage a center that is activated in another region, apply the same resource through a `provider "alicloud"` alias whose `region` is that activation region, set the alias `endpoints` block to `cms = "cms.<activation-region>.aliyuncs.com"`, and set `region` on the resource to the same value.

## Argument Reference

The following arguments are supported:

* `region` - (Required, ForceNew, String) The activation region of the cloud resource center.
  - It must be the same as the `region` of the provider configuration, because `CreateCloudResource` and `DeleteCloudResource` only take effect through the activation region.
  - It is used as the resource ID, so changing it forces a new resource; the center cannot move between regions.

* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the cloud resource center. It equals `region`, the activation region of the center.
* `region_id` - (String) The activation region returned by `GetCloudResource` as `regionId` after a successful read. While a create outcome is unconfirmed and no activation region has been read, this temporarily contains the planned `region`; when a different activation region is returned, that actual region is stored instead.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `30m` or `1h`:

* `create` - (Defaults to 5 mins) Used when creating the Cloud Resource Center.
* `delete` - (Defaults to 5 mins) Used when deleting the Cloud Resource Center and reading the result back.

## Import

Cloud Resource Center can be imported using its activation region, e.g.

```shell
$ terraform import alicloud_cms_cloud_resource.example cn-hangzhou
```

The import ID is the activation region of the center, so the provider, or the provider alias applied to this resource, must be configured with that same region and, outside the account's default region, with the regional Cms endpoint (`endpoints { cms = "cms.<region>.aliyuncs.com" }`). Importing the center through a provider configured for another region reports the actual activation region and is rejected.
