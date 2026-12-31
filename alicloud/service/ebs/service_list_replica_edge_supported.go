package ebs

import (
	"context"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	listReplicaEdgeSupportedProduct = "ebs"
	listReplicaEdgeSupportedVersion = "2021-07-30"
	listReplicaEdgeSupportedAction  = "ListReplicaEdgeSupported"
)

func (s *EbsService) ListReplicaEdgeSupported(ctx context.Context, request map[string]interface{}, deadline time.Time) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, s.client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RpcGetWithContext(ctx, listReplicaEdgeSupportedProduct, listReplicaEdgeSupportedVersion, listReplicaEdgeSupportedAction, request, nil)
	})
	logs.AddDebug(listReplicaEdgeSupportedAction, response, request)
	return response, err
}
