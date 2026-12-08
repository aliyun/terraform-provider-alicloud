---
subcategory: "Service Mesh"
layout: "alicloud"
page_title: "Alicloud: alicloud_service_mesh_service_meshes"
sidebar_current: "docs-alicloud-datasource-service-mesh-service-meshes"
description: |-
  Provides a list of Service Mesh Service Meshes to the user.
---

# alicloud_service_mesh_service_meshes

This data source provides the Service Mesh Service Meshes of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.138.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "tf_example"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

data "alicloud_service_mesh_versions" "default" {
  edition = "Default"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.0.0.0/8"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  cidr_block   = "10.1.0.0/16"
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_service_mesh_service_mesh" "default" {
  service_mesh_name = var.name
  edition           = "Pro"
  version           = reverse(data.alicloud_service_mesh_versions.default.versions).0.version
  cluster_spec      = "enterprise"
  network {
    vpc_id        = alicloud_vpc.default.id
    vswitche_list = [alicloud_vswitch.default.id]
  }
  load_balancer {
    pilot_public_eip      = false
    api_server_public_eip = false
  }
}

data "alicloud_service_mesh_service_meshes" "status" {
  ids    = [alicloud_service_mesh_service_mesh.default.id]
  status = "running"
}

output "service_mesh_service_mesh_id_3" {
  value = data.alicloud_service_mesh_service_meshes.status.meshes.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Service Mesh IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Service Mesh name.
* `status` - (Optional, String) The status of the Service Mesh. Valid values: `running`, `initial`.
* `enable_details` - (Optional, Bool) Whether to query the detailed list of resource attributes. Default value: `false`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Service Mesh names.
* `meshes` - A list of Service Mesh Service Meshes.

---

### `meshes`

The meshes supports the following attributes:

* `id` - (String) The ID of the Service Mesh instance.
* `service_mesh_id` - (String) The ID of the Service Mesh instance.
* `service_mesh_name` - (String) The name of the Service Mesh instance.
* `clusters` - (List) The Cluster List.
* `error_message` - (String) The returned error message.
* `version` - (String) The version of the Service Mesh instance.
* `status` - (String) The status of the Service Mesh instance.
* `create_time` - (String) The created time of the Service Mesh instance.
* `istio_operator_version` - (String, Available since v1.170.0) The Istio Operator Version.

  -> **NOTE:** `istio_operator_version` takes effect only if `enable_details` is set to `true`.
* `sidecar_version` - (String, Available since v1.170.0) The SideCar Version.

  -> **NOTE:** `sidecar_version` takes effect only if `enable_details` is set to `true`.
* `kube_config` - (String) The content of Kube config.

  -> **NOTE:** `kube_config` takes effect only if `enable_details` is set to `true`.
* `edition` - (String) Grid instance version type.

  -> **NOTE:** `edition` takes effect only if `enable_details` is set to `true`.
* `endpoints` - The endpoint details.

  -> **NOTE:** `endpoints` takes effect only if `enable_details` is set to `true`.

* `load_balancer` - The configuration of the Load Balancer.

  -> **NOTE:** `load_balancer` takes effect only if `enable_details` is set to `true`.

* `network` - The configuration of the Service grid network.

  -> **NOTE:** `network` takes effect only if `enable_details` is set to `true`.

* `mesh_config` - The configuration of the Service grid.

  -> **NOTE:** `mesh_config` takes effect only if `enable_details` is set to `true`.

---

### `meshes-endpoints`

The endpoints supports the following attributes:

* `intranet_api_server_endpoint` - (String) The internal address of the API Server.
* `intranet_pilot_endpoint` - (String) The internal address of the Istio Pilot.
* `public_api_server_endpoint` - (String) The public address of the API Server.
* `public_pilot_endpoint` - (String) The public address of the Istio Pilot.

---

### `meshes-load_balancer`

The load_balancer supports the following attributes:

* `api_server_loadbalancer_id` - (String) The IP address of a public network exposed API Server corresponding to the Load Balance.
* `api_server_public_eip` - (Bool) Whether to use the IP address of a public network exposed the API Server.
* `pilot_public_eip` - (Bool) Whether to use the IP address of a public network exposure the Istio Pilot.
* `pilot_public_loadbalancer_id` - (String) The IP address of a public network exposure Istio Pilot corresponds to the Load Balance.

---

### `meshes-network`

The network supports the following attributes:

* `vpc_id` - (String) The ID of the VPC.
* `vswitche_list` - (List) The list of Virtual Switch.
* `security_group_id` - (String) The ID of the Security group

---

### `meshes-mesh_config`

The mesh_config supports the following attributes:

* `telemetry` - (Bool) Whether to enable acquisition Prometheus metrics.
* `customized_zipkin` - (Bool) Whether or not to enable the use of a custom zipkin.
* `enable_locality_lb` - (Bool) Whether to enable service can access the service through the nearest node access.
* `tracing` - (Bool) Whether to enable link trace.
* `outbound_traffic_policy` - (String) The policy of the Out to the traffic.
* `include_ip_ranges` - (String) The IP ADDRESS range.
* `access_log` - The configuration of the access logging.
* `control_plane_log` - (Available since v1.174.0) The configuration of the control plane logging.
* `audit` - The configuration of the Service grid audit.
* `kiali` - The configuration of the Kiali.
* `pilot` - The configuration of the Link trace sampling.
* `prometheus` - the configuration of the Prometheus.
* `opa` - The open-door policy of agent (OPA) plug-in information.
* `proxy` - The configuration of the Proxy.
* `sidecar_injector` - The configuration of the Sidecar injector.

---

### `meshes-mesh_config-access_log`

The access_log supports the following attributes:

* `enabled` - (Bool) Whether to enable of the access logging.
* `project` - (String) The SLS Project of the access logging.

---

### `meshes-mesh_config-control_plane_log`

The control_plane_log supports the following attributes:

* `enabled` - (Bool) Whether to enable of the control plane logging.
* `project` - (String) The SLS Project of the control plane logging.

---

### `meshes-mesh_config-audit`

The audit supports the following attributes:

* `enabled` - (Bool) Whether to enable Service grid audit.
* `project` - (String) The Service grid audit that to the project.

---

### `meshes-mesh_config-kiali`

The kiali supports the following attributes:

* `enabled` - (Bool) Whether to enable kiali.
* `url` - (String) The service address of the Kiali.

---

### `meshes-mesh_config-pilot`

The pilot supports the following attributes:

* `http10_enabled` - (Bool) Whether to support the HTTP1.0.
* `trace_sampling` - (Float) The  percentage of the Link trace sampling.

---

### `meshes-mesh_config-prometheus`

The prometheus supports the following attributes:

* `external_url` - (String) The  service addresses of the Prometheus.
* `use_external` - (Bool) Whether to enable external Prometheus.

---

### `meshes-mesh_config-opa`

The opa supports the following attributes:

* `enabled` - (Bool) Whether integration-open policy agent (OPA) plug-in.
* `limit_cpu` - (String) The CPU resource  of the limitsOPA proxy container.
* `limit_memory` - (String) The memory resource limit of the OPA proxy container.
* `log_level` - (String) The log level of the OPA proxy container .
* `request_cpu` - (String) The CPU resource request of the OPA proxy container.
* `request_memory` - (String) The memory resource request of the OPA proxy container.

---

### `meshes-mesh_config-proxy`

The proxy supports the following attributes:

* `limit_memory` - (String) The Memory limit of the resource.
* `request_cpu` - (String) The  CPU requests of the resources.
* `request_memory` - (String) The  memory request of the resource.
* `cluster_domain` - (String) The domain name of the Cluster.
* `limit_cpu` - (String) The CPU limited of the resource for the proxy container.

---

### `meshes-mesh_config-sidecar_injector`

The sidecar_injector supports the following attributes:

* `limit_memory` - (String) The memory limit  of the Sidecar injector Pods.
* `request_cpu` - (String) The requested cpu the Sidecar injector Pods.
* `request_memory` - (String) The requested memory the Sidecar injector Pods.
* `sidecar_injector_webhook_as_yaml` - (String) Other automatic injection Sidecar configuration (in YAML format).
* `auto_injection_policy_enabled` - (Bool) Whether to enable by Pod Annotations automatic injection Sidecar.
* `enable_namespaces_by_default` - (Bool) Whether it is the all namespaces you turn on the auto injection capabilities.
* `limit_cpu` - (String) Sidecar injector Pods on the throttle.
* `init_cni_configuration` - The configuration of the CNI

---

### `meshes-mesh_config-sidecar_injector-init_cni_configuration`

The init_cni_configuration supports the following attributes:

* `enabled` - (Bool) Whether to enable CNI.
* `exclude_namespaces` - (String) The excluded namespace of the CNI.
