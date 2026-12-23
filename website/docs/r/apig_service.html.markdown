---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_service"
description: |-
  Provides an Alicloud APIG Service resource.
---

# alicloud_apig_service

Provides an APIG Service resource.

For information about APIG Service and how to use it, see [What is Service](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreateService).

-> **NOTE:** Available since v1.286.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_apig_service&exampleId=3b4c73da-0257-e956-cd7e-4a02a326291892fe1863&activeTab=example&spm=docs.r.apig_service.0.3b4c73da02&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "address" {
  default = "127.0.0.1:8080"
}

variable "address_1" {
  default = "127.0.0.1:7891"
}

variable "address_2" {
  default = "127.0.0.1:7890"
}

resource "alicloud_vpc" "defaultvpc" {
  cidr_block = "172.32.0.0/12"
  vpc_name   = "zhenyuan-example"
}

resource "alicloud_vswitch" "defaultvswitch" {
  vpc_id       = alicloud_vpc.defaultvpc.id
  zone_id      = "cn-hangzhou-g"
  cidr_block   = "172.32.100.0/24"
  vswitch_name = "zhenyuan-example"
}

resource "alicloud_apig_gateway" "defaultFsRKYn" {
  network_access_config {
    type = "Intranet"
  }
  vswitch {
    vswitch_id = alicloud_vswitch.defaultvswitch.id
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.defaultvpc.id
  }
  payment_type = "PayAsYouGo"
  gateway_name = "zhenyuanexample"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = false
    }
  }
}


resource "alicloud_apig_service" "default" {
  addresses    = ["${var.address}"]
  service_name = "1784264562"
  source_type  = "VIP"
  gateway_id   = alicloud_apig_gateway.defaultFsRKYn.id
  namespace    = "default"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_apig_service&spm=docs.r.apig_service.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `addresses` - (Optional, Computed, List) A list of domain names or fixed addresses.
* `dns_servers` - (Optional, List) The list of DNS server addresses. Used when `source_type` is `DNS`.
* `express_type` - (Optional, ForceNew, String) The service express type, which identifies a special type or mode of the service. Example value: `Standard`.
* `gateway_id` - (Optional, ForceNew, String) The ID of the Cloud Native API Gateway.
* `health_check_config` - (Optional, Computed, Set) Health check configuration See [`health_check_config`](#health_check_config) below.
* `healthy_panic_threshold` - (Optional, Computed, Float) Healthy panic threshold
* `namespace` - (Optional, ForceNew, String) The namespace of the service.
* `outlier_detection_config` - (Optional, Computed, Set) Outlier detection configuration See [`outlier_detection_config`](#outlier_detection_config) below.
* `protocol` - (Optional, Computed, String) Service protocol.

  -> **NOTE:** The parameter `protocol` is immutable after resource creation. Changing it after creation has no effect.

* `qualifier` - (Optional, ForceNew, String) The function version or alias. Used when `source_type` is `FC3`.
* `resource_group_id` - (Optional, Computed, String) The ID of the resource group.
* `service_name` - (Optional, ForceNew, String) The service name.
* `source_type` - (Optional, ForceNew, String) The service source type. Valid values: `DNS`, `VIP`, `FC3`.
  - `VIP`: a fixed-address service (set `addresses`).
  - `DNS`: a DNS domain service (set `addresses`, optionally `dns_servers`).
  - `FC3`: a Function Compute service (set `qualifier`).
* `use_socks5_proxy` - (Optional, Computed, Bool, Available since v2.8.0) Specifies whether to access the backend service through your VPC. When set to `true`, the service accesses backend services through your VPC; when set to `false`, it uses the shared gateway egress. If omitted when the service is created, the default value depends on the service source type; if the API does not return this value, the provider records `false` and the service keeps the historical egress rule. For an existing service, omitting or removing this argument keeps the current setting; set it explicitly to `true` or `false` to change it.

---

### `health_check_config`

The health_check_config supports the following:

* `enable` - (Optional, Bool) Whether to enable health check
* `expected_statuses` - (Optional, List) Expected HTTP status codes
* `healthy_threshold` - (Optional, Int) Healthy threshold
* `http_host` - (Optional, String) Health check host (optional when protocol is HTTP)
* `http_path` - (Optional, String) Health check path (required when protocol is HTTP)
* `interval` - (Optional, Int) Health check interval
* `protocol` - (Optional, String) Health check protocol TCP|HTTP|GRPC
* `timeout` - (Optional, Int) Health check response timeout
* `unhealthy_threshold` - (Optional, Int) Unhealthy threshold

---

### `outlier_detection_config`

The outlier_detection_config supports the following:

* `base_ejection_time` - (Optional, Int) Base ejection time
* `enable` - (Optional, Bool) Whether to enable outlier detection
* `failure_percentage_minimum_hosts` - (Optional, Int) Failure percentage minimum hosts
* `failure_percentage_threshold` - (Optional, Int) Failure percentage threshold
* `interval` - (Optional, Int) Detection interval

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_timestamp` - (Int) Creation timestamp.
* `health_status` - (String) Health status.
* `outlier_endpoints` - (List) Outlier endpoints.
* `ports` - Port information derived by the gateway.
* `runtime_detail_error_code` - (String) Runtime detail error code.
* `runtime_detail_status` - (String) Runtime detail status.
* `unhealthy_endpoints` - (List) Unhealthy endpoints.
* `update_timestamp` - (Int) Update timestamp.

---

### `ports`

The ports supports the following attributes:

* `name` - (String) Port name.
* `port` - (Int) Port number.
* `protocol` - (String) Protocol (`TCP` or `UDP`).

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Service.
* `delete` - (Defaults to 5 mins) Used when delete the Service.
* `update` - (Defaults to 6 mins) Used when update the Service.

## Import

APIG Service can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_service.example <service_id>
```
