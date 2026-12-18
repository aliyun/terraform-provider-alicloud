package mnsopen

import (
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
)

func NewMessageServiceServiceV2(client *tfclient.AliyunClient) *MessageServiceServiceV2 {
	return &MessageServiceServiceV2{client: client}
}
