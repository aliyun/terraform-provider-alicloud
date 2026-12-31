// Package appstreaming implements the Terraform data sources of App Streaming
// (WUYING Cloud App), whose API product code is appstream-center.
package appstreaming

import (
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
)

// Service wraps the App Streaming API calls used by the data sources of this
// package.
type Service struct {
	client *tfclient.AliyunClient
}

// NewService is the exported constructor: the client field stays unexported,
// so callers outside the package build values with it.
func NewService(client *tfclient.AliyunClient) *Service {
	return &Service{client: client}
}
