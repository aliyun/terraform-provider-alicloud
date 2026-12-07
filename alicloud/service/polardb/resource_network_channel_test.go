package polardb_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudPolarDBNetworkChannel_basic(t *testing.T) {
	clusterID, targetID := networkChannelAccFixtures(t)
	id := "alicloud_polardb_network_channel.default"
	name := strings.ReplaceAll(tfacctest.RandomWithPrefix("tf_acc_channel"), "-", "_")
	config := acctest.ResourceTestAccConfig(id, name, func(string) string { return "" })
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             networkChannelAccCheckDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: config(map[string]interface{}{
					"db_cluster_id": clusterID, "channel_name": name,
					"target_db_cluster_id": targetID, "notes": "Terraform acceptance test",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(id, "channel_name", name),
					resource.TestCheckResourceAttr(id, "target_db_cluster_id", targetID),
				),
			},
			{
				ResourceName: id, ImportState: true, ImportStateVerify: true,
			},
			{
				Config: config(map[string]interface{}{
					"channel_name": name + "_new", "notes": "Terraform replacement test",
				}),
				Check: resource.TestCheckResourceAttr(id, "channel_name", name+"_new"),
			},
		},
	})
}

// Exercises create-only request scope without pretending the API can recover it on import.
func TestAccAliCloudPolarDBNetworkChannel_ipTarget(t *testing.T) {
	clusterID := os.Getenv("POLARDB_NETWORK_CHANNEL_TEST_CLUSTER_ID")
	values := map[string]interface{}{"db_cluster_id": clusterID}
	for field, env := range map[string]string{
		"target_ip":         "POLARDB_NETWORK_CHANNEL_TEST_TARGET_IP",
		"target_port":       "POLARDB_NETWORK_CHANNEL_TEST_TARGET_PORT",
		"vpc_id":            "POLARDB_NETWORK_CHANNEL_TEST_VPC_ID",
		"resource_group_id": "POLARDB_NETWORK_CHANNEL_TEST_RESOURCE_GROUP_ID",
		"security_group_id": "POLARDB_NETWORK_CHANNEL_TEST_SECURITY_GROUP_ID",
	} {
		if os.Getenv(env) == "" || clusterID == "" {
			t.Skip("set existing cluster, IP target, port, VPC, resource group and security group fixtures")
		}
		values[field] = os.Getenv(env)
	}
	id := "alicloud_polardb_network_channel.default"
	name := strings.ReplaceAll(tfacctest.RandomWithPrefix("tf_acc_channel_ip"), "-", "_")
	values["channel_name"] = name
	values["notes"] = "Terraform IP target acceptance test"
	config := acctest.ResourceTestAccConfig(id, name, func(string) string { return "" })
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             networkChannelAccCheckDestroy(t),
		Steps: []resource.TestStep{{
			Config: config(map[string]interface{}{
				"db_cluster_id":     clusterID,
				"channel_name":      name,
				"target_ip":         values["target_ip"],
				"target_port":       values["target_port"],
				"vpc_id":            values["vpc_id"],
				"resource_group_id": values["resource_group_id"],
				"security_group_id": values["security_group_id"],
				"notes":             "Terraform IP target acceptance test",
			}),
			Check: resource.TestCheckResourceAttr(id, "target_ip", values["target_ip"].(string)),
		}},
	})
}

func networkChannelAccFixtures(t *testing.T) (string, string) {
	t.Helper()
	source, target := os.Getenv("POLARDB_NETWORK_CHANNEL_TEST_CLUSTER_ID"), os.Getenv("POLARDB_NETWORK_CHANNEL_TEST_SECOND_CLUSTER_ID")
	if source == "" || target == "" {
		t.Skip("set two existing PolarDB network channel cluster fixtures")
	}
	if source == target {
		t.Fatal("source and destination must be distinct existing clusters")
	}
	return source, target
}

func networkChannelAccCheckDestroy(t *testing.T) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		for _, rs := range state.RootModule().Resources {
			if rs.Type != "alicloud_polardb_network_channel" {
				continue
			}
			client := acctest.Provider.Meta().(*connectivity.AliyunClient)
			request := map[string]interface{}{
				"RegionId":    client.RegionId,
				"DBClusterId": rs.Primary.Attributes["db_cluster_id"],
				"ChannelName": rs.Primary.Attributes["channel_name"],
			}
			for field, key := range map[string]string{"vpc_id": "VpcId", "resource_group_id": "ResourceGroupId"} {
				if value := rs.Primary.Attributes[field]; value != "" {
					request[key] = value
				}
			}
			response, err := client.RpcPostWithContext(ctx, "polardb", "2017-08-01", "DescribeNetworkChannel", nil, request)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"InvalidDBClusterId.NotFound"}) {
					continue
				}
				return fmt.Errorf("verify network channel deletion: %w", err)
			}
			raw := response["ChannelInfos"]
			if text, ok := raw.(string); ok {
				if err := json.Unmarshal([]byte(text), &raw); err != nil {
					return err
				}
			}
			if wrapper, ok := raw.(map[string]interface{}); ok {
				raw = wrapper["ChannelInfo"]
			}
			channels, ok := raw.([]interface{})
			if !ok {
				return fmt.Errorf("verify network channel deletion: unexpected ChannelInfos response")
			}
			for _, rawChannel := range channels {
				channel, ok := rawChannel.(map[string]interface{})
				if !ok {
					return fmt.Errorf("verify network channel deletion: malformed channel")
				}
				if channel["ChannelName"] == rs.Primary.Attributes["channel_name"] {
					return fmt.Errorf("network channel %s still exists", rs.Primary.ID)
				}
			}
		}
		return nil
	}
}
