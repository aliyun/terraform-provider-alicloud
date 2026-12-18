package bssopenapi

import (
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
)

func NewBssOpenApiService(client *tfclient.AliyunClient) *BssOpenApiService {
	return &BssOpenApiService{client: client}
}
