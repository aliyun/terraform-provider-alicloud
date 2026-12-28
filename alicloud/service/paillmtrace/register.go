package paillmtrace

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
)

// ServicePackage returns the registration declaration of the PAI-LLMTrace service.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "PaiLLMTrace",
		Category: "PAI LLMTrace",
		DataSources: []conns.DataSource{
			{
				TypeName: "alicloud_pai_llm_trace_evaluation_templates",
				Factory:  NewEvaluationTemplatesDataSource,
			},
		},
	}
}
