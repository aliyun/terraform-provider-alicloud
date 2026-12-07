---
subcategory: "EDAS"
layout: "alicloud"
page_title: "Alicloud: alicloud_edas_applications"
sidebar_current: "docs-alicloud-datasource-edas-applications"
description: |-
    Provides a list of EDAS applications available to the user.
---

# alicloud_edas_applications

This data source provides a list of EDAS application in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.82.0+.

## Example Usage

```terraform
data "alicloud_edas_applications" "applications" {
  ids         = ["xxx"]
  output_file = "application.txt"
}

output "first_application_name" {
  value = data.alicloud_edas_applications.applications.applications.0.app_name
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) An ids string to filter results by the application id.
* `name_regex` - (Optional, String) A regex string to filter results by the application name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:
* `ids` - (List) A list of application IDs.
* `names` - (List) A list of applications names.
* `applications` - A list of applications.

---

### `applications`

The applications supports the following attributes:

* `app_name` - (String) The name of your EDAS application. Only letters '-' '_' and numbers are allowed. The length cannot exceed 36 characters.
* `app_id` - (String) The ID of the application that you want to deploy.
* `application_type` - (String) The type of the package for the deployment of the application that you want to create. The valid values are: WAR and JAR. We strongly recommend you to set this parameter when creating the application.
* `build_package_id` - (Int) The package ID of Enterprise Distributed Application Service (EDAS) Container.
* `cluster_id` - (String) The ID of the cluster that you want to create the application.
* `cluster_type` -  (Int) The type of the cluster that you want to create. Valid values: `1`: Swarm cluster. 2: ECS cluster. 3: Kubernetes cluster.
* `region_id` - (String) The ID of the namespace the application belongs to.
