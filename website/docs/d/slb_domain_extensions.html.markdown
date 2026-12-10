---
subcategory: "Classic Load Balancer (SLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_slb_domain_extensions"
sidebar_current: "docs-alicloud-resource-slb-domain-extensions"
description: |-
  Provides a Load Banlancer domain extension Resource and add it to one Listener.
---

# alicloud_slb_domain_extensions

This data source provides the domain extensions associated with a server load balancer listener.

-> **NOTE:** Available since v1.60.0

## Example Usage

```terraform
data "alicloud_slb_domain_extensions" "foo" {
  ids              = ["fake-de-id"]
  load_balancer_id = "fake-lb-id"
  frontend_port    = "fake-port"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) IDs of the SLB domain extensions.
* `load_balancer_id` - (Required, String) The ID of the SLB instance.
* `frontend_port` - (Required, Int) The frontend port used by the HTTPS listener of the SLB instance. Valid values: `1` to `65535`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `extensions` - A list of SLB domain extension.

---

### `extensions`

The extensions supports the following attributes:

* `id` - (String) The ID of the domain extension.
* `domain` - (String) The domain name.
* `server_certificate_id` - (String) The ID of the certificate used by the domain name.
