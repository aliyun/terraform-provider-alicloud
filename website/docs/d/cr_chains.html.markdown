---
subcategory: "Container Registry (CR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cr_chains"
sidebar_current: "docs-alicloud-datasource-cr-chains"
description: |-
  Provides a list of Cr Chains to the user.
---

# alicloud_cr_chains

This data source provides the Cr Chains of the current Alibaba Cloud user.

For information about CR Chains and how to use it, see [What is Chain](https://www.alibabacloud.com/help/en/doc-detail/357821.html).

-> **NOTE:** Available since v1.161.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_cr_chains" "ids" {
  instance_id = "example_value"
  ids         = ["example_value-1", "example_value-2"]
}

output "cr_chain_id_1" {
  value = data.alicloud_cr_chains.ids.chains.0.id
}

data "alicloud_cr_chains" "nameRegex" {
  instance_id = "example_value"
  name_regex  = "^my-Chain"
}

output "cr_chain_id_2" {
  value = data.alicloud_cr_chains.nameRegex.chains.0.id
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) The ID of CR Enterprise Edition instance.
* `name_regex` - (Optional, String) A regex string to filter results by Chain name.
* `repo_name` - (Optional, String) The name of CR Enterprise Edition repository.
* `repo_namespace_name` - (Optional, String) The name of CR Enterprise Edition namespace.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (Optional, List) A list of Chain IDs.
* `names` - (List) A list of Chain names.
* `chains` - A list of Cr Chains.

---

### `chains`

The chains supports the following attributes:

* `id` - (String) The resource ID of the delivery chain. The value formats as `<instance_id>:<chain_id>`.
* `chain_id` - (String) The ID of delivery chain.
* `instance_id` - (String) The ID of CR Enterprise Edition instance.
* `chain_name` - (String) The name of delivery chain.
* `description` - (String) The description of delivery chain.
* `chain_config` - The configuration of delivery chain.
* `create_time` - (String) The creation time of delivery chain.
* `modified_time` - (String) The modification time of delivery chain description.
* `scope_id` - (String) Delivery chain scope ID.
* `scope_type` - (String) Delivery chain scope type.

---

### `chains-chain_config`

The chain_config supports the following attributes:

* `routers` - Execution sequence relationship between delivery chain nodes.
* `nodes` - Each node in the delivery chain.

---

### `chains-chain_config-routers`

The routers supports the following attributes:

* `from` - Source node.
* `to` - Destination node.

---

### `chains-chain_config-routers-from`

The from supports the following attributes:

* `node_name` - (String) The name of node. Valid values: `DOCKER_IMAGE_BUILD`, `DOCKER_IMAGE_PUSH`, `VULNERABILITY_SCANNING`, `ACTIVATE_REPLICATION`, `TRIGGER`, `SNAPSHOT`, `TRIGGER_SNAPSHOT`.

---

### `chains-chain_config-routers-to`

The to supports the following attributes:

* `node_name` - (String) The name of node. Valid values: `DOCKER_IMAGE_BUILD`, `DOCKER_IMAGE_PUSH`, `VULNERABILITY_SCANNING`, `ACTIVATE_REPLICATION`, `TRIGGER`, `SNAPSHOT`, `TRIGGER_SNAPSHOT`.

---

### `chains-chain_config-nodes`

The nodes supports the following attributes:

* `node_name` - (String) The name of delivery chain node.
* `enable` - (Bool) Whether to enable the delivery chain node. Valid values: `true`, `false`.
* `node_config` - The configuration of delivery chain node.

---

### `chains-chain_config-nodes-node_config`

The node_config supports the following attributes:

* `deny_policy` - Blocking rules for scanning nodes in delivery chain nodes.

  -> **NOTE:** When `node_name` is `VULNERABILITY_SCANNING`, the parameters in `deny_policy` need to be filled in.

---

### `chains-chain_config-nodes-node_config-deny_policy`

The deny_policy supports the following attributes:

* `issue_count` - (String) The count of scanning vulnerabilities that triggers blocking.
* `issue_level` - (String) The level of scanning vulnerability that triggers blocking. Valid values: `LOW`, `MEDIUM`, `HIGH`, `UNKNOWN`.
* `logic` - (String) The logic of trigger blocking. Valid values: `AND`, `OR`.
* `action` - (Optional, String) The action of trigger blocking. Valid values: `BLOCK`, `BLOCK_RETAG`, `BLOCK_DELETE_TAG`. While `Block` means block the delivery chain from continuing to execute, `BLOCK_RETAG` means block overwriting push image tag, `BLOCK_DELETE_TAG` means block deletion of mirror tags.
