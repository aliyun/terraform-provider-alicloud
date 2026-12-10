---
subcategory: "Certificate Management Service (Original SSL Certificate)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ssl_certificates_service_companies"
sidebar_current: "docs-alicloud-datasource-ssl-certificates-service-companies"
description: |-
  Provides a list of SSL Certificate Service Companies owned by an Alibaba Cloud account.
---

# alicloud_ssl_certificates_service_companies

This data source provides SSL Certificate Service Companies available to the user.[What is Company](https://next.api.alibabacloud.com/document/cas/2020-04-07/CreateCompany)

-> **NOTE:** Available since v1.285.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_ssl_certificates_service_company" "default" {
  company_address = "西安市"
  company_name    = "example公司1"
  department      = "example部门1"
  city            = "西安"
  company_type    = "1"
  country_code    = "111122"
  post_code       = "11112233"
  company_code    = "12312311"
  company_phone   = "15101081174"
  province        = "陕西"
  lang            = "zh"
}

data "alicloud_ssl_certificates_service_companies" "default" {
  ids        = ["${alicloud_ssl_certificates_service_company.default.id}"]
  name_regex = "${alicloud_ssl_certificates_service_company.default.company_name}"
}

output "alicloud_ssl_certificates_service_company_example_id" {
  value = "${data.alicloud_ssl_certificates_service_companies.default.companies.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `company_id` - (Optional, Int) The ID of the company used to filter the results.
* `keyword` - (Optional, String) The keyword used to filter the companies.
* `ids` - (Optional, Computed, List) A list of Company IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Company name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Company IDs.
* `names` - (List) A list of name of Companies.
* `companies` - A list of Company Entries.

---

### `companies`

The companies supports the following attributes:

* `city` - (String) The city where the company is located.
* `company_address` - (String) The address of the company.
* `company_code` - (String) The code of the company.
* `company_email` - (String) The email address of the company.
* `company_id` - (Int) The ID of the company.
* `company_name` - (String) The name of the company.
* `company_phone` - (String) The contact phone number of the company.
* `company_type` - (Int) The type of the company.
* `country_code` - (String) The country code of the company.
* `department` - (String) The department of the company.
* `lang` - (String) The natural language of the content within the request and response.
* `post_code` - (String) The postal code of the company.
* `province` - (String) The province where the company is located.
* `id` - (Int) The ID of the Company.
