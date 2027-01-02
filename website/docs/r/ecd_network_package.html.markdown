---
subcategory: "Elastic Desktop Service (ECD)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecd_network_package"
description: |-
  Provides a Alicloud ECD Network Package resource.
---

# alicloud_ecd_network_package

Provides a ECD Network Package resource.

For information about ECD Network Package and how to use it, see [What is Network Package](https://www.alibabacloud.com/help/en/wuying-workspace/developer-reference/api-ecd-2020-09-30-createnetworkpackage).

-> **NOTE:** Available since v1.142.0.

-> **NOTE:** This resource manages pay-as-you-go (`PostPaid`) network packages. Subscription (`PrePaid`) network packages are not supported by this resource: they cannot be deleted through the `DeleteNetworkPackages` API and stop billing only after they are unsubscribed in the console.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ecd_network_package&exampleId=7532ca24-20d0-9045-18e0-33f8b6a7ca732eda3a9a&activeTab=example&spm=docs.r.ecd_network_package.0.7532ca2420&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_ecd_simple_office_site" "default" {
  cidr_block          = "172.16.0.0/12"
  enable_admin_access = true
  desktop_access_type = "Internet"
  office_site_name    = "terraform-example-${random_integer.default.result}"
}

resource "alicloud_ecd_network_package" "default" {
  bandwidth      = 10
  office_site_id = alicloud_ecd_simple_office_site.default.id
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ecd_network_package&spm=docs.r.ecd_network_package.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `bandwidth` - (Required, Int) The bandwidth of package public network bandwidth peak. Valid values: `1~200`. Unit:Mbps.
* `office_site_id` - (Required, ForceNew, String) The ID of office site.
* `tags` - (Optional, ForceNew, Map, Available since v2.9.0) A mapping of tags to assign to the network package. Up to 20 tags are supported; a tag key cannot be empty, supports up to 128 characters and cannot start with `aliyun` or `acs:` or contain `http://` or `https://`; a tag value supports up to 128 characters and cannot start with `acs:` or contain `http://` or `https://`. Tags are returned by the describe API. Network packages have no separate tag update API, so changing or removing `tags` forces a new resource to be created.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Network Package.
* `status` - (String) The status of network package. Valid values: `Creating`, `InUse`, `Releasing`,`Released`.
* `internet_charge_type` - (Computed, String) The internet charge type  of  package.
* `pay_type` - (Computed, String, Available since v2.9.0) The payment type of the network package returned by the API, such as `PostPaid` or `PrePaid`.

## Import

ECD Network Package can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecd_network_package.example <id>
```
