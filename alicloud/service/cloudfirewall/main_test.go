package cloudfirewall_test

import (
	"context"
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudfirewall"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	retry "github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	resource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

func init() {
	resource.AddTestSweepers(
		"alicloud_cloud_firewall_explicit_proxy_config",
		&resource.Sweeper{
			Name: "alicloud_cloud_firewall_explicit_proxy_config",
			F:    testSweepCloudFirewallExplicitProxyConfig,
		})
}

func testSweepCloudFirewallExplicitProxyConfig(region string) error {
	if sweep.SweepPreCheckWithRegions(region, true, []config.Region{config.Hangzhou, config.Shanghai}) {
		log.Printf("[INFO] Skipping Cloud Firewall Explicit Proxy Config unsupported region: %s", region)
		return nil
	}

	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)
	prefixes := []string{
		"tf-testacc",
		"tf_testacc",
	}
	items, _, err := cloudfirewall.NewService(client).ListCloudFirewallExplicitProxyConfigs(context.Background())
	if err != nil {
		log.Printf("[ERROR] ListExplicitProxyConfigs get an error: %v", err)
		return nil
	}
	for _, item := range items {
		name, ok := item["ConfigName"].(string)
		if !ok {
			continue
		}
		sweepable := false
		for _, prefix := range prefixes {
			if strings.HasPrefix(name, prefix) {
				sweepable = true
				break
			}
		}
		if !sweepable {
			continue
		}
		configId, ok := item["ConfigId"].(string)
		if !ok || configId == "" {
			continue
		}
		log.Printf("[INFO] Deleting Cloud Firewall Explicit Proxy Config %s(%s)", name, configId)
		action := "DeleteExplicitProxyConfig"
		request := map[string]interface{}{
			"ConfigId": configId,
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(5*time.Minute, func() *retry.RetryError {
			_, err := client.RpcPostWithEndpoint("Cloudfw", "2017-12-07", action, nil, request, false, "")
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			log.Printf("[ERROR] DeleteExplicitProxyConfig %s(%s) get an error: %v", name, configId, err)
		}
	}
	return nil
}
