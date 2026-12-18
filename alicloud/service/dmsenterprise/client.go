package dmsenterprise

import (
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
)

func NewDMSEnterpriseServiceV2(client *tfclient.AliyunClient) *DMSEnterpriseServiceV2 {
	return &DMSEnterpriseServiceV2{client: client}
}
func NewDmsEnterpriseService(client *tfclient.AliyunClient) *DmsEnterpriseService {
	return &DmsEnterpriseService{client: client}
}
