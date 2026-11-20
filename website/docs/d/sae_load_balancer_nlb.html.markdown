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

-> **NOTE:** Available since v2.4.0.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

data "alicloud_sae_load_balancer_nlb" "default" {
  app_id = "your_application_id"
}

output "first_nlb_id" {
  value = data.alicloud_sae_load_balancer_nlb.default.instances.0.nlb_id
}
```

## Argument Reference

The following arguments are supported:

* `app_id` - (Required, String) The ID of the SAE application. The query fails when the application does not exist.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The data source ID. The value is the same as `app_id`.
* `instances` - (List) The NLB instances bound to the application. The list is empty when the application exists but no NLB instance is bound to it. See [`instances`](#instances) below.

### `instances`

The instances support the following:

* `nlb_id` - (String) The ID of the NLB instance.
* `dns_name` - (String) The DNS name of the NLB instance.
* `created_by_sae` - (Boolean) Whether the NLB instance is created by SAE.
* `listeners` - (List) The listeners of the NLB instance. See [`listeners`](#listeners) below.

### `listeners`

The listeners support the following:

* `protocol` - (String) The protocol of the listener. Valid values: `TCP`, `UDP`, `TCPSSL`.
* `port` - (Number) The frontend port of the listener.
* `target_port` - (Number) The backend port of the listener.
* `status` - (String) The status of the listener. Valid values: `Creating`, `Configuring`, `Bounded`, `Unbinding`, `Failed`.
* `cert_ids` - (String) The IDs of the server certificates, separated by commas (`,`).
