package autoscaling

import (
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
)

// Service carries the provider client for the AutoScaling (Ess) alarm task API
// surface. It is constructed from the provider meta injected by fwadapt.
type Service struct {
	client *tfclient.AliyunClient
}

func NewService(client *tfclient.AliyunClient) *Service {
	return &Service{client: client}
}
