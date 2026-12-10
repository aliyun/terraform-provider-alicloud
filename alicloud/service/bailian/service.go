package bailian

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
)

// ModelStudio is the OpenAPI product code for 百炼 (Bailian). The service
// package is named after the brand "bailian" per the frozen route plan, while
// the RPC/ROA product string and endpoint key stay on the API product code.
const (
	bailianProduct = "ModelStudio"
	bailianVersion = "2026-02-10"
)

// Service wraps the ModelStudio API calls used by the bailian data sources.
// The root alicloud package cannot be imported from a service package, so the
// encapsulated calls live here with the data sources. The package scope is
// the two data sources; no managed resources are declared, so only the
// plumbing those data sources need lives here.
type Service struct {
	client *connectivity.AliyunClient
}

// NewService is the exported constructor: the client field stays unexported,
// so callers outside the package build values with it.
func NewService(client *connectivity.AliyunClient) *Service {
	return &Service{client: client}
}
