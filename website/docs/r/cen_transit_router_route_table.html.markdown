---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_router_route_table"
description: |-
  Provides a Alicloud CEN transit router route table resource.
---

# alicloud_cen_transit_router_route_table

Provides a CEN transit router route table resource.[What is Cen Transit Router Route Table](https://www.alibabacloud.com/help/en/cen/developer-reference/api-cbn-2017-09-12-createtransitrouterroutetable)

-> **NOTE:** Available since v1.126.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cen_transit_router_route_table&exampleId=211d07b1-a361-eb99-e650-8592dad85dc1c35ad0e5&activeTab=example&spm=docs.r.cen_transit_router_route_table.0.211d07b1a3&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_cen_instance" "example" {
  cen_instance_name = "tf_example"
  description       = "an example for cen"
}

resource "alicloud_cen_transit_router" "example" {
  transit_router_name = "tf_example"
  cen_id              = alicloud_cen_instance.example.id
}

resource "alicloud_cen_transit_router_route_table" "example" {
  transit_router_id = alicloud_cen_transit_router.example.transit_router_id
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cen_transit_router_route_table&spm=docs.r.cen_transit_router_route_table.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `transit_router_id` - (Required, ForceNew, String) The ID of the transit router.
* `transit_router_route_table_name` - (Optional, String) The name of the transit router route table.
* `transit_router_route_table_description` - (Optional, Computed, String) The description of the transit router route table.
* `route_table_options` - (Optional, Computed, List, Available since v2.9.0) The options of the transit router route table. See [`route_table_options`](#route_table_options) below.
* `tags` - (Optional, Map, Available since v1.201.0) A mapping of tags to assign to the resource.
* `dry_run` - (Optional, Bool) The dry run.

---

### `route_table_options`

The `route_table_options` object supports the following:

* `multi_region_ecmp` - (Optional, Computed, String, Available since v2.9.0) Specifies whether to enable multi-region equal-cost multi-path (ECMP) routing for the route table. Valid values: `enable` and `disable`. With `disable`, routes learned from different regions that share the same prefix and other attributes prefer the transit router in the region whose ID sorts first as the next hop; with `enable`, such routes form ECMP routes. Changing the value can change traffic latency and the bandwidth consumed between regions. Multi-region ECMP is available only in regions that support it; otherwise the request fails with `OperationUnsupported.MultiRegionEcmp`. If `route_table_options` is omitted when the resource is created, the API defaults to `disable`. Because the value is also read back from the API, removing the `route_table_options` block from an existing configuration keeps the current value; set `multi_region_ecmp = "disable"` explicitly to turn it off.

## Attributes Reference

The following attributes are exported:

* `id` - ID of the resource, It is formatted to `<transit_router_id>:<transit_router_route_table_id>`.
* `status` - (String) The associating status of the Transit Router.
* `transit_router_route_table_id` - (String) The id of the transit router route table.
* `transit_router_route_table_type` - (String) The type of the transit router route table. Valid values: `Custom`, `System`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 3 mins) Used when creating the cen transit router route table (until it reaches the initial `Active` status).
* `update` - (Defaults to 3 mins) Used when update the cen transit router route table.
* `delete` - (Defaults to 3 mins) Used when delete the cen transit router route table.

## Import

CEN transit router route table  can be imported using the id, e.g.

```shell
$ terraform import alicloud_cen_transit_router_route_table.default tr-*********:vtb-********
```
