---
subcategory: "PAI LLMTrace"
layout: "alicloud"
page_title: "Alicloud: alicloud_pai_llm_trace_evaluation_templates"
description: |-
  Provides a list of PAI-LLMTrace Evaluation Templates.
---

# alicloud_pai_llm_trace_evaluation_templates

This data source provides the read-only PAI-LLMTrace evaluation templates of the current region. The templates describe the prompt templates that the evaluation service uses to construct model input for each evaluation application type.

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** `GetEvaluationTemplates` is public information and requires no RAM permission. The data source has no arguments and reads every template returned for the region configured in the provider.

-> **NOTE:** Each element of `templates` is a JSON-encoded representation of one API array element. Parse the string with `jsondecode` when you need to read its value; the decoded value can be an object or another JSON type returned by the API.

## Example Usage

Basic Usage

```terraform
data "alicloud_pai_llm_trace_evaluation_templates" "default" {}

output "evaluation_template_count" {
  value = length(data.alicloud_pai_llm_trace_evaluation_templates.default.templates)
}

output "first_evaluation_template" {
  value = length(data.alicloud_pai_llm_trace_evaluation_templates.default.templates) > 0 ? jsondecode(data.alicloud_pai_llm_trace_evaluation_templates.default.templates[0]) : null
}
```

An empty API collection produces `templates = []`, `evaluation_template_count = 0`, and `first_evaluation_template = null`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source. The evaluation templates are a singleton collection per region, so the value is the region ID.
* `region_id` - (String) The ID of the region where the evaluation templates are read.
* `templates` - (List) The evaluation templates, in the order returned by `GetEvaluationTemplates`. Each element is a JSON-encoded representation of one API array element. A template object contains the `eval_app_type` field and a `templates` array of metric templates, for example `{"eval_app_type":"qa","templates":[{"metric":"faithfulness","template":"..."}]}`.
