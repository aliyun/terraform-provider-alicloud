---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_services"
description: |-
  Provides a list of APIG Service owned by an Alibaba Cloud account.
---

# alicloud_apig_services

This data source provides APIG Service available to the user. [What is Service](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreateService)

-> **NOTE:** Available since v1.286.0.

## Example Usage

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
  service_name = "1784264568"
  source_type  = "VIP"
  gateway_id   = alicloud_apig_gateway.defaultFsRKYn.id
  namespace    = "default"
}

data "alicloud_apig_services" "default" {
  ids         = ["${alicloud_apig_service.default.id}"]
  name_regex  = alicloud_apig_service.default.service_name
  gateway_id  = alicloud_apig_gateway.defaultFsRKYn.id
  source_type = "VIP"
}

output "alicloud_apig_service_example_id" {
  value = data.alicloud_apig_services.default.services.0.id
}
```

## Argument Reference

The following arguments are supported:

* `gateway_id` - (Optional, String) The ID of the Cloud Native API Gateway.
* `resource_group_id` - (Optional, String) The ID of the resource group
* `source_type` - (Optional, String) service source type, optional value is K8S/MSE_NACOS/FC3/SAE_K8S_SERVICE/VIP/DNS/AI
* `ids` - (Optional, Computed, List) A list of Service IDs.
* `name_regex` - (Optional, String) A regex string to filter results by APIG Service name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Service IDs.
* `names` - (List) A list of name of Services.
* `services` - A list of Service Entries.

---

### `services`

The services supports the following attributes:

* `addresses` - (List) A list of domain names or fixed addresses.
* `create_timestamp` - (Int) Creation timestamp.
* `dns_servers` - (List) DNS servers.
* `express_type` - (String) Express type.
* `gateway_id` - (String) The ID of the Cloud Native API Gateway.
* `health_check_config` - Health check configuration.
* `health_status` - (String) Health status.
* `healthy_panic_threshold` - (Float) Healthy panic threshold.
* `namespace` - (String) The namespace of the service.
* `outlier_detection_config` - Outlier detection configuration.
* `outlier_endpoints` - (List) Outlier endpoints.
* `ports` - Port information.
* `protocol` - (String) Service protocol.
* `qualifier` - (String) The function version or alias.
* `resource_group_id` - (String) The ID of the resource group.
* `runtime_detail_error_code` - (String) Runtime detail error code.
* `runtime_detail_status` - (String) Runtime detail status.
* `service_id` - (String) service id.
* `service_name` - (String) Service Name, need to fill in manually when sourceType is VIP/DNS/AI.
* `source_type` - (String) service source type, optional value is K8S/MSE_NACOS/FC3/SAE_K8S_SERVICE/VIP/DNS/AI.
* `unhealthy_endpoints` - (List) Unhealthy endpoints.
* `update_timestamp` - (Int) Update timestamp.
* `use_socks5_proxy` - (Bool, Available since v2.8.0) Whether the service accesses backend services through your VPC. If the API does not return this value, the service keeps the historical egress rule and `use_socks5_proxy` is `false`.
* `id` - (String) The ID of the resource supplied above.

---

### `services-health_check_config`

The health_check_config supports the following attributes:

* `enable` - (Bool) Whether to enable health check.
* `expected_statuses` - (List) Expected HTTP status codes.
* `healthy_threshold` - (Int) Healthy threshold.
* `http_host` - (String) Health check host (optional when protocol is HTTP).
* `http_path` - (String) Health check path (required when protocol is HTTP).
* `interval` - (Int) Health check interval.
* `protocol` - (String) Health check protocol TCP|HTTP|GRPC.
* `timeout` - (Int) Health check response timeout.
* `unhealthy_threshold` - (Int) Unhealthy threshold.

---

### `services-outlier_detection_config`

The outlier_detection_config supports the following attributes:

* `base_ejection_time` - (Int) Base ejection time.
* `enable` - (Bool) Whether to enable outlier detection.
* `failure_percentage_minimum_hosts` - (Int) Failure percentage minimum hosts.
* `failure_percentage_threshold` - (Int) Failure percentage threshold.
* `interval` - (Int) Detection interval.

---

### `services-ports`

The ports supports the following attributes:

* `name` - (String) Port name.
* `port` - (Int) Port number.
* `protocol` - (String) Protocol TCP|UDP.
