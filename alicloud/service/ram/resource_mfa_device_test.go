package ram_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudRamMFADevice_basic(t *testing.T) {
	name := fmt.Sprintf("tfacc-mfa-%d", tfacctest.RandIntRange(10000, 99999))
	secondName := fmt.Sprintf("tfacc-mfa-2-%d", tfacctest.RandIntRange(10000, 99999))
	replacedName := fmt.Sprintf("tfacc-mfa-new-%d", tfacctest.RandIntRange(10000, 99999))

	resourceId := "alicloud_ram_mfa_device.default"
	secondResourceId := "alicloud_ram_mfa_device.second"
	var idBeforeReplace string
	var idAfterReplace string
	var createdSerials []string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRamMFADeviceDestroy(&createdSerials),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudRamMFADeviceConfig(name, secondName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "virtual_mfa_device_name", name),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					// A freshly created device is not bound to a RAM user and has no activation time.
					resource.TestCheckNoResourceAttr(resourceId, "activate_date"),
					resource.TestCheckResourceAttr(secondResourceId, "virtual_mfa_device_name", secondName),
					resource.TestCheckResourceAttrSet(secondResourceId, "id"),
					testAccCaptureRamMFADeviceIds(&createdSerials, resourceId, secondResourceId),
					testAccCaptureRamMFADeviceId(resourceId, &idBeforeReplace),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      secondResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudRamMFADeviceConfig(replacedName, secondName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "virtual_mfa_device_name", replacedName),
					testAccCheckRamMFADeviceReplaced(resourceId, &idBeforeReplace),
					testAccCaptureRamMFADeviceId(resourceId, &idAfterReplace),
					testAccCaptureRamMFADeviceIds(&createdSerials, resourceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Custom operation timeouts are planned, applied and stored in
				// the state without replacing or disturbing the device.
				Config: testAccAliCloudRamMFADeviceConfigWithTimeouts(replacedName, secondName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "virtual_mfa_device_name", replacedName),
					testAccCheckRamMFADeviceIdEquals(resourceId, &idAfterReplace),
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "4m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.read", "3m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.delete", "6m"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// The timeouts block is local operation configuration, not part
				// of the API device response, so the imported state cannot carry
				// it and this step ignores only that block.
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

func testAccAliCloudRamMFADeviceConfig(name, secondName string) string {
	return fmt.Sprintf(`
resource "alicloud_ram_mfa_device" "default" {
  virtual_mfa_device_name = "%[1]s"
}

resource "alicloud_ram_mfa_device" "second" {
  virtual_mfa_device_name = "%[2]s"
}
`, name, secondName)
}

func testAccAliCloudRamMFADeviceConfigWithTimeouts(name, secondName string) string {
	return fmt.Sprintf(`
resource "alicloud_ram_mfa_device" "default" {
  virtual_mfa_device_name = "%[1]s"

  timeouts {
    create = "4m"
    read   = "3m"
    delete = "6m"
  }
}

resource "alicloud_ram_mfa_device" "second" {
  virtual_mfa_device_name = "%[2]s"
}
`, name, secondName)
}

func testAccCaptureRamMFADeviceId(resourceId string, target *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("%s is missing from state", resourceId)
		}
		*target = rs.Primary.ID
		return nil
	}
}

func testAccCaptureRamMFADeviceIds(target *[]string, resourceIds ...string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		for _, resourceId := range resourceIds {
			rs, ok := state.RootModule().Resources[resourceId]
			if !ok {
				return fmt.Errorf("%s is missing from state", resourceId)
			}
			*target = append(*target, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckRamMFADeviceReplaced(resourceId string, previousId *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("%s is missing from state", resourceId)
		}
		if rs.Primary.ID == *previousId {
			return fmt.Errorf("expected %s to be replaced after its name changed, but the ID is still %s", resourceId, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckRamMFADeviceIdEquals(resourceId string, expectedId *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("%s is missing from state", resourceId)
		}
		if rs.Primary.ID != *expectedId {
			return fmt.Errorf("expected %s to keep its ID %s, got %s", resourceId, *expectedId, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckRamMFADeviceDestroy(serials *[]string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		meta := acctest.Provider.Meta()
		if meta == nil {
			return fmt.Errorf("provider meta is nil; cannot verify MFA device deletion")
		}
		client, ok := meta.(*client.AliyunClient)
		if !ok || client == nil {
			return fmt.Errorf("provider meta has type %T; cannot verify MFA device deletion", meta)
		}
		// Only the serials created by this test are judged: any other MFA device
		// in the account must neither be deleted nor affect the cleanup verdict.
		expected := make(map[string]struct{}, len(*serials))
		for _, serial := range *serials {
			expected[serial] = struct{}{}
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		return retry.RetryContext(ctx, time.Minute, func() *retry.RetryError {
			present, err := testAccRamMFADeviceSerials(ctx, client)
			if err != nil {
				return retry.NonRetryableError(fmt.Errorf("listing MFA devices after destroy: %w", err))
			}
			var remaining []string
			for serial := range present {
				if _, ok := expected[serial]; ok {
					remaining = append(remaining, serial)
				}
			}
			if len(remaining) == 0 {
				return nil
			}
			return retry.RetryableError(fmt.Errorf("MFA devices still exist after destroy: %v", remaining))
		})
	}
}

func testAccRamMFADeviceSerials(ctx context.Context, client *client.AliyunClient) (map[string]struct{}, error) {
	// The Ram/2015-05-01 ListVirtualMFADevices public definition declares no
	// request parameters and no pagination fields, so the first request carries
	// an empty body. When the service does report IsTruncated, only a boolean
	// value with a new non-empty Marker is accepted; any malformed container,
	// entry, SerialNumber, IsTruncated or Marker fails explicitly instead of
	// returning an incomplete list that would look like a completed cleanup.
	const maxPages = 1000
	found := map[string]struct{}{}
	marker := ""
	for page := 0; page < maxPages; page++ {
		body := map[string]interface{}{}
		if marker != "" {
			body["Marker"] = marker
		}
		response, err := client.RpcPostWithContext(ctx, "Ram", "2015-05-01", "ListVirtualMFADevices", nil, body)
		if err != nil {
			return nil, err
		}
		var rawItems []interface{}
		if rawContainer, present := response["VirtualMFADevices"]; present && rawContainer != nil {
			container, ok := rawContainer.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("listing virtual MFA devices after destroy returned a non-object VirtualMFADevices container (%T)", rawContainer)
			}
			if rawDevices, ok := container["VirtualMFADevice"]; ok && rawDevices != nil {
				items, ok := rawDevices.([]interface{})
				if !ok {
					return nil, fmt.Errorf("listing virtual MFA devices after destroy returned a non-list VirtualMFADevice value (%T)", rawDevices)
				}
				rawItems = items
			}
		}
		for index, item := range rawItems {
			device, ok := item.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("listing virtual MFA devices after destroy returned a non-object VirtualMFADevice entry at index %d (%T)", index, item)
			}
			serial, ok := device["SerialNumber"].(string)
			if !ok || serial == "" {
				return nil, fmt.Errorf("listing virtual MFA devices after destroy returned a VirtualMFADevice entry without a usable SerialNumber at index %d", index)
			}
			found[serial] = struct{}{}
		}
		rawTruncated, truncatedPresent := response["IsTruncated"]
		if !truncatedPresent || rawTruncated == nil {
			return found, nil
		}
		truncated, ok := rawTruncated.(bool)
		if !ok {
			return nil, fmt.Errorf("listing virtual MFA devices after destroy returned a non-boolean IsTruncated value (%T)", rawTruncated)
		}
		if !truncated {
			return found, nil
		}
		next, ok := response["Marker"].(string)
		if !ok || next == "" {
			return nil, fmt.Errorf("listing virtual MFA devices after destroy returned IsTruncated=true without a Marker")
		}
		if next == marker {
			return nil, fmt.Errorf("listing virtual MFA devices after destroy repeated the Marker %q", next)
		}
		marker = next
	}
	return nil, fmt.Errorf("listing virtual MFA devices after destroy exceeded %d pages", maxPages)
}
