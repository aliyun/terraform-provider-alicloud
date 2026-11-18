---
subcategory: "Serverless App Engine (SAE)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sae_load_balancer_nlb"
sidebar_current: "docs-alicloud-datasource-sae-load-balancer-nlb"
description: |-
  Provides a data source to query the NLB (Network Load Balancer) bindings of a Serverless App Engine (SAE) application.
---

# alicloud_sae_load_balancer_nlb

This data source provides the NLB (Network Load Balancer) bindings of a Serverless App Engine (SAE) application.

-> **NOTE:** Available since v2.3.0.

## Example Usage

```terraform
data "alicloud_sae_load_balancer_nlb" "default" {
  app_id = "your_application_id"
}

output "first_nlb_id" {
  value = data.alicloud_sae_load_balancer_nlb.default.instances.0.nlb_id
}
```

## Argument Reference

The following arguments are supported:

* `app_id` - (Required) The ID of the SAE application.

## Attributes Reference

The following attributes are exported:

* `id` - The data source ID. The value is the same as `app_id`.
* `instances` - The NLB instances bound to the application. See [`instances`](#instances) below.

### `instances`

The instances support the following:

* `nlb_id` - The ID of the NLB instance.
* `dns_name` - The DNS name of the NLB instance.
* `created_by_sae` - Whether the NLB instance is created by SAE.
* `listeners` - The listeners of the NLB instance. See [`listeners`](#listeners) below.

### `listeners`

The listeners support the following:

* `protocol` - The protocol of the listener. Valid values: `TCP`, `UDP`, `TCPSSL`.
* `port` - The frontend port of the listener.
* `target_port` - The backend port of the listener.
* `status` - The status of the listener. Valid values: `Creating`, `Configuring`, `Bounded`, `Unbinding`, `Failed`.
* `cert_ids` - The IDs of the server certificates.
