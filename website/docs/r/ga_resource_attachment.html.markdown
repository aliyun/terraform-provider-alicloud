---
subcategory: "Global Accelerator (GA)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ga_resource_attachment"
description: |-
  Provides a Alicloud Global Accelerator (GA) Resource Attachment resource.
---

# alicloud_ga_resource_attachment

Provides a Global Accelerator (GA) Resource Attachment resource. It associates a cloud resource with a GA instance.

For information about Global Accelerator (GA) Resource Attachment and how to use it, see [What is Resource Attachment](https://www.alibabacloud.com/help/en/global-accelerator/latest/api-ga-2019-11-20-associateresources).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The association API accepts only `cn-hangzhou` as the GA instance region, so configure the provider with `region = "cn-hangzhou"`.

-> **NOTE:** The GA WAF integration uses a WAF 3.0 instance. The example below reads an existing instance through the `alicloud_wafv3_instances` data source; create one with `alicloud_wafv3_instance` first if the account does not have a WAF instance.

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

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_wafv3_instances" "example" {}

resource "alicloud_ga_accelerator" "example" {
  accelerator_name       = "terraform-example"
  description            = "terraform-example"
  bandwidth_billing_type = "CDT"
  payment_type           = "PayAsYouGo"
}

resource "alicloud_ga_resource_attachment" "example" {
  accelerator_id                = alicloud_ga_accelerator.example.id
  associated_resource_type      = "WAF"
  associated_resource_region_id = "cn-hangzhou"
  associated_resource_id        = data.alicloud_wafv3_instances.example.ids.0
}
```

## Argument Reference

The following arguments are supported:

* `accelerator_id` - (Required, ForceNew, String) The ID of the GA instance. Changing this forces a new resource.
* `associated_resource_type` - (Required, ForceNew, String) The type of the associated resource. Valid values: `WAF`. Changing this forces a new resource.
* `associated_resource_region_id` - (Required, ForceNew, String) The region ID of the associated resource. Changing this forces a new resource.
* `associated_resource_id` - (Required, ForceNew, String) The ID of the associated resource. For `WAF`, it is the ID of the Web Application Firewall instance. Changing this forces a new resource.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource attachment, in the format `<accelerator_id>:<associated_resource_type>:<associated_resource_region_id>:<associated_resource_id>`. A backslash or colon within a segment is escaped with a leading backslash; existing IDs without those characters are unchanged.
* `associated_mode` - (String) The association mode. Valid values: `Associated` and `Managed`. The association API currently uses `Associated` (loosely coupled) for WAF.
* `state` - (String) The association state. Valid values: `active`, `binding`, `unBinding` and `wafRelease`. `wafRelease` means the associated WAF instance has been released.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to `5 mins`) Used when creating the resource attachment.
* `read` - (Defaults to `5 mins`) Used when reading the resource attachment.
* `delete` - (Defaults to `5 mins`) Used when deleting the resource attachment.

## Import

Global Accelerator Resource Attachment can be imported using the id, e.g.

```shell
$ terraform import alicloud_ga_resource_attachment.example <accelerator_id>:<associated_resource_type>:<associated_resource_region_id>:<associated_resource_id>
```

The ID must contain exactly four non-empty segments. A backslash may escape only a literal `:` or `\` within a segment. Trailing delimiters, dangling escape characters, and other malformed IDs are rejected before any GA API request.

If a Create request is cancelled, or has an unknown outcome whose effect is not observed before the operation deadline, Terraform retains the ID and an unconfirmed-ownership marker. Read and Update retain that recovery state instead of treating a missing record as confirmed absence, and Delete is refused without sending another write. Inspect the association, forget the old state with `terraform state rm` or a `removed` block without destroying the remote association, import the canonical ID again, and refresh before retrying Delete. If the association effect is observed and Create completes successfully, Terraform manages it as a confirmed resource that can be refreshed and deleted normally.

An association in `wafRelease` is terminal because the WAF instance has already been released. Delete treats this state as complete without issuing another unbind request or waiting for the record to disappear. If the association disappears between the Delete pre-read and unbind request, a `NotExist.AssociateResource` response is treated as already absent. `NotExist.Accelerator` is also treated as absent because the accelerator and its associations are gone. Other responses, including `InvalidParameter`, remain errors.
