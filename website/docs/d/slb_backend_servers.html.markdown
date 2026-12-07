---
subcategory: "Classic Load Balancer (SLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_slb_backend_servers"
sidebar_current: "docs-alicloud-datasource-slb-backend_servers"
description: |-
    Provides a list of server load balancer backend servers to the user.
---

# alicloud_slb_backend_servers

This data source provides the server load balancer backend servers related to a server load balancer..

-> **NOTE:** Available since v1.53.0.

## Example Usage

```terraform
data "alicloud_slb_backend_servers" "sample_ds" {
  load_balancer_id = "${alicloud_slb_load_balancer.sample_slb.id}"
}

output "first_slb_backend_server_id" {
  value = "${data.alicloud_slb_backend_servers.sample_ds.backend_servers.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `load_balancer_id` - (Required, String) ID of the SLB with attachments.
* `ids` - (Optional, Computed, List) List of attached ECS instance IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `backend_servers` -

---

### `backend_servers`

The backend_servers supports the following attributes:

* `id` - (String) backend server ID.
* `weight` - (Int) Weight associated to the ECS instance.
* `server_type` - (String) Type of the backend server.
