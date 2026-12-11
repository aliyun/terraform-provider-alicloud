package bailian_test

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bailian"
	tfsweep "github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func init() {
	resource.AddTestSweepers(
		"alicloud_bailian_workspace",
		&resource.Sweeper{
			Name: "alicloud_bailian_workspace",
			F:    testSweepBailianWorkspace,
		})
}

func testSweepBailianWorkspace(region string) error {
	rawClient, err := tfsweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}
	items, err := bailian.NewService(client).ListWorkspaces(context.Background(), "")
	if err != nil {
		log.Printf("[ERROR] listing bailian workspaces for sweep failed: %#v", err)
		return nil
	}
	for _, item := range items {
		name := fmt.Sprint(item["workspaceName"])
		id := fmt.Sprint(item["workspaceId"])
		if id == "" {
			continue
		}
		match := false
		for _, p := range prefixes {
			if strings.HasPrefix(name, p) {
				match = true
				break
			}
		}
		if !match {
			continue
		}
		if err := bailian.NewService(client).SweepWorkspace(id); err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			log.Printf("[ERROR] sweeping bailian workspace %s failed: %#v", id, err)
		}
	}
	return nil
}
