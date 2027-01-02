package ecs

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestUnitAlicloudECSPrefixList(t *testing.T) {
	p := unitTestProviderResources()
	d, _ := schema.InternalMap(p["alicloud_ecs_prefix_list"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_ecs_prefix_list"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"max_entries":      3,
		"description":      "description",
		"prefix_list_name": "prefix_list_name",
		"address_family":   "IPv4",
		"entry": []map[string]interface{}{
			{
				"description": "description",
				"cidr":        "192.168.0.0/24",
			},
		},
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		//DescribeEcsPrefixList
		"MaxEntries":     3,
		"Description":    "description",
		"PrefixListName": "prefix_list_name",
		"AddressFamily":  "IPv4",
		"PrefixListId":   "PrefixListId",
		"Entries": []map[string]interface{}{
			{
				"Entry": map[string]interface{}{
					"Cidr":        "192.168.0.0/24",
					"Description": "description",
				},
			},
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_ga_accelerator", "MockId"))
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"UpdateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"DeleteNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
	}
	// ClientError
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEcsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceEcsPrefixListCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEcsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := resourceEcsPrefixListUpdate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteClientAbnormal", func(t *testing.T) {

		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEcsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceEcsPrefixListDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	// Create
	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["Normal"]("")
		})
		err := resourceEcsPrefixListCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("CreateNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := resourceEcsPrefixListCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId(fmt.Sprint(ReadMockResponse["PrefixListId"]))

	// Update
	t.Run("UpdateModifyPrefixListAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"prefix_list_name", "description"} {
			switch p["alicloud_ecs_prefix_list"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}

		}
		resourceData1, _ := schema.InternalMap(p["alicloud_ecs_prefix_list"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["Normal"]("")
		})
		err := resourceEcsPrefixListUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	// Delete
	t.Run("DeleteMockAbnormalTimeOut", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceEcsPrefixListDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormalAbnormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				// retry until the timeout comes
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceEcsPrefixListDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	//Read
	t.Run("ReadDescribeDescribeEcsPrefixListNotFound", func(t *testing.T) {
		patchDoRequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["NotFoundError"]("ResourceNotFound")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceEcsPrefixListRead(d, rawClient)
		patchDoRequest.Reset()
		assert.Nil(t, err)
	})

}

func prefixListWriteJSON(t *testing.T, w http.ResponseWriter, response interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		t.Error(err)
	}
}

func TestUnitEcsPrefixListCreateSendsResourceGroupId(t *testing.T) {
	var resourceGroupId string
	var hasResourceGroupId bool
	var describeCalls int32
	client := ecsSnapshotTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "CreatePrefixList":
			resourceGroupId = r.Form.Get("ResourceGroupId")
			_, hasResourceGroupId = r.Form["ResourceGroupId"]
			prefixListWriteJSON(t, w, map[string]interface{}{
				"PrefixListId": "pl-explicit",
				"RequestId":    "req-create",
			})
		case "DescribePrefixListAttributes":
			atomic.AddInt32(&describeCalls, 1)
			prefixListWriteJSON(t, w, map[string]interface{}{
				"PrefixListId":   "pl-explicit",
				"AddressFamily":  "IPv4",
				"MaxEntries":     3,
				"PrefixListName": "tf-test-prefix-list",
				"Description":    "tf-test-prefix-list",
				"Entries": map[string]interface{}{
					"Entry": []interface{}{
						map[string]interface{}{"Cidr": "192.168.0.0/24", "Description": "tf-test-prefix-list"},
					},
				},
			})
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			prefixListWriteJSON(t, w, map[string]interface{}{"Code": "UnexpectedAction"})
		}
	})

	r := resourceEcsPrefixList()
	r.Timeouts = &schema.ResourceTimeout{
		Create: schema.DefaultTimeout(time.Minute),
		Read:   schema.DefaultTimeout(time.Minute),
	}
	d := r.Data(nil)
	d.MarkNewResource()
	if err := d.Set("address_family", "IPv4"); err != nil {
		t.Fatalf("set address_family: %v", err)
	}
	if err := d.Set("max_entries", 3); err != nil {
		t.Fatalf("set max_entries: %v", err)
	}
	if err := d.Set("prefix_list_name", "tf-test-prefix-list"); err != nil {
		t.Fatalf("set prefix_list_name: %v", err)
	}
	if err := d.Set("description", "tf-test-prefix-list"); err != nil {
		t.Fatalf("set description: %v", err)
	}
	if err := d.Set("resource_group_id", "rg-explicit"); err != nil {
		t.Fatalf("set resource_group_id: %v", err)
	}
	if err := d.Set("entry", []interface{}{
		map[string]interface{}{"cidr": "192.168.0.0/24", "description": "tf-test-prefix-list"},
	}); err != nil {
		t.Fatalf("set entry: %v", err)
	}
	if err := r.Create(d, client); err != nil {
		t.Fatalf("create: %v", err)
	}
	if !hasResourceGroupId || resourceGroupId != "rg-explicit" {
		t.Fatalf("CreatePrefixList must send ResourceGroupId=rg-explicit, present=%v value=%q", hasResourceGroupId, resourceGroupId)
	}
	if d.Id() != "pl-explicit" {
		t.Fatalf("unexpected resource ID %q", d.Id())
	}
	if atomic.LoadInt32(&describeCalls) == 0 {
		t.Fatalf("Create must end with Read calling DescribePrefixListAttributes")
	}
	if got := d.Get("resource_group_id"); got != "rg-explicit" {
		t.Fatalf("state resource_group_id = %v", got)
	}
}

func TestUnitEcsPrefixListCreateOmitsUnsetResourceGroupId(t *testing.T) {
	var hasResourceGroupId bool
	var listCalls int32
	client := ecsSnapshotTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "CreatePrefixList":
			_, hasResourceGroupId = r.Form["ResourceGroupId"]
			prefixListWriteJSON(t, w, map[string]interface{}{
				"PrefixListId": "pl-default",
				"RequestId":    "req-create",
			})
		case "DescribePrefixListAttributes":
			prefixListWriteJSON(t, w, map[string]interface{}{
				"PrefixListId":   "pl-default",
				"AddressFamily":  "IPv4",
				"MaxEntries":     3,
				"PrefixListName": "tf-test-default",
			})
		case "DescribePrefixLists":
			atomic.AddInt32(&listCalls, 1)
			prefixListWriteJSON(t, w, map[string]interface{}{
				"PrefixLists": map[string]interface{}{
					"PrefixList": []interface{}{
						map[string]interface{}{"PrefixListId": "pl-other", "ResourceGroupId": "rg-other"},
					},
				},
				"RequestId": "req-list",
			})
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			prefixListWriteJSON(t, w, map[string]interface{}{"Code": "UnexpectedAction"})
		}
	})

	r := resourceEcsPrefixList()
	r.Timeouts = &schema.ResourceTimeout{
		Create: schema.DefaultTimeout(time.Minute),
		Read:   schema.DefaultTimeout(time.Minute),
	}
	d := r.Data(nil)
	d.MarkNewResource()
	if err := d.Set("address_family", "IPv4"); err != nil {
		t.Fatalf("set address_family: %v", err)
	}
	if err := d.Set("max_entries", 3); err != nil {
		t.Fatalf("set max_entries: %v", err)
	}
	if err := d.Set("prefix_list_name", "tf-test-default"); err != nil {
		t.Fatalf("set prefix_list_name: %v", err)
	}
	if err := d.Set("entry", []interface{}{
		map[string]interface{}{"cidr": "192.168.0.0/24", "description": "tf-test-default"},
	}); err != nil {
		t.Fatalf("set entry: %v", err)
	}
	if err := r.Create(d, client); err != nil {
		t.Fatalf("create: %v", err)
	}
	if hasResourceGroupId {
		t.Fatalf("CreatePrefixList must omit ResourceGroupId when it is not configured")
	}
	if atomic.LoadInt32(&listCalls) == 0 {
		t.Fatalf("Read must query DescribePrefixLists when resource_group_id is unknown")
	}
	if got := d.Get("resource_group_id"); got != "" {
		t.Fatalf("state resource_group_id = %v, want empty", got)
	}
}

func TestUnitEcsPrefixListResourceGroupIdIdentity(t *testing.T) {
	client := ecsSnapshotTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if action := r.Form.Get("Action"); action != "DescribePrefixLists" {
			t.Errorf("unexpected action %s", action)
		}
		prefixListWriteJSON(t, w, map[string]interface{}{
			"PrefixLists": map[string]interface{}{
				"PrefixList": []interface{}{
					map[string]interface{}{"PrefixListId": "pl-a", "ResourceGroupId": "rg-a"},
					map[string]interface{}{"PrefixListId": "pl-b", "ResourceGroupId": "rg-b"},
				},
			},
			"RequestId": "req-list",
		})
	})
	service := NewService(client)
	if got, err := service.DescribeEcsPrefixListResourceGroupId("pl-b", time.Minute); err != nil || got != "rg-b" {
		t.Fatalf("querying B must return B's resource group, got %q err %v", got, err)
	}
	if _, err := service.DescribeEcsPrefixListResourceGroupId("pl-c", time.Minute); !errs.NotFoundError(err) {
		t.Fatalf("querying a missing target must return NotFound instead of falling back to A, got %v", err)
	}
}

func TestUnitEcsPrefixListResourceGroupIdAfterTargetRemoved(t *testing.T) {
	var targetPresent int32 = 1
	client := ecsSnapshotTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		items := []interface{}{
			map[string]interface{}{"PrefixListId": "pl-a", "ResourceGroupId": "rg-a"},
		}
		if atomic.LoadInt32(&targetPresent) == 1 {
			items = append(items, map[string]interface{}{"PrefixListId": "pl-b", "ResourceGroupId": "rg-b"})
		}
		prefixListWriteJSON(t, w, map[string]interface{}{
			"PrefixLists": map[string]interface{}{"PrefixList": items},
			"RequestId":   "req-list",
		})
	})
	service := NewService(client)
	if got, err := service.DescribeEcsPrefixListResourceGroupId("pl-b", time.Minute); err != nil || got != "rg-b" {
		t.Fatalf("querying B before removal must return rg-b, got %q err %v", got, err)
	}
	atomic.StoreInt32(&targetPresent, 0)
	if _, err := service.DescribeEcsPrefixListResourceGroupId("pl-b", time.Minute); !errs.NotFoundError(err) {
		t.Fatalf("after B is removed while A remains, querying B must return NotFound, got %v", err)
	}
	if got, err := service.DescribeEcsPrefixListResourceGroupId("pl-a", time.Minute); err != nil || got != "rg-a" {
		t.Fatalf("A must remain resolvable after B is removed, got %q err %v", got, err)
	}
}

func TestUnitEcsPrefixListResourceGroupIdPaginates(t *testing.T) {
	var calls int32
	client := ecsSnapshotTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch atomic.AddInt32(&calls, 1) {
		case 1:
			if got := r.Form.Get("NextToken"); got != "" {
				t.Errorf("first page must omit NextToken, got %q", got)
			}
			prefixListWriteJSON(t, w, map[string]interface{}{
				"PrefixLists": map[string]interface{}{
					"PrefixList": []interface{}{
						map[string]interface{}{"PrefixListId": "pl-a", "ResourceGroupId": "rg-a"},
					},
				},
				"NextToken": "token-2",
				"RequestId": "req-1",
			})
		case 2:
			if got := r.Form.Get("NextToken"); got != "token-2" {
				t.Errorf("second page must reuse NextToken=token-2, got %q", got)
			}
			prefixListWriteJSON(t, w, map[string]interface{}{
				"PrefixLists": map[string]interface{}{
					"PrefixList": []interface{}{
						map[string]interface{}{"PrefixListId": "pl-b", "ResourceGroupId": "rg-b"},
					},
				},
				"RequestId": "req-2",
			})
		default:
			t.Errorf("unexpected extra DescribePrefixLists call")
		}
	})
	if got, err := NewService(client).DescribeEcsPrefixListResourceGroupId("pl-b", time.Minute); err != nil || got != "rg-b" {
		t.Fatalf("target on the second page must return rg-b, got %q err %v", got, err)
	}
}

func TestUnitEcsPrefixListResourceGroupIdDefaultGroup(t *testing.T) {
	client := ecsSnapshotTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		prefixListWriteJSON(t, w, map[string]interface{}{
			"PrefixLists": map[string]interface{}{
				"PrefixList": []interface{}{
					map[string]interface{}{"PrefixListId": "pl-default"},
				},
			},
			"RequestId": "req-list",
		})
	})
	got, err := NewService(client).DescribeEcsPrefixListResourceGroupId("pl-default", time.Minute)
	if err != nil {
		t.Fatalf("default resource group read must not fail: %v", err)
	}
	if got != "" {
		t.Fatalf("default resource group must read back empty ResourceGroupId, got %q", got)
	}
}

func TestUnitEcsPrefixListReadSetsResourceGroupIdFromList(t *testing.T) {
	client := ecsSnapshotTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribePrefixListAttributes":
			prefixListWriteJSON(t, w, map[string]interface{}{
				"PrefixListId":   "pl-read",
				"AddressFamily":  "IPv4",
				"MaxEntries":     3,
				"PrefixListName": "tf-test-read",
			})
		case "DescribePrefixLists":
			prefixListWriteJSON(t, w, map[string]interface{}{
				"PrefixLists": map[string]interface{}{
					"PrefixList": []interface{}{
						map[string]interface{}{"PrefixListId": "pl-other", "ResourceGroupId": "rg-other"},
						map[string]interface{}{"PrefixListId": "pl-read", "ResourceGroupId": "rg-read"},
					},
				},
				"RequestId": "req-list",
			})
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			prefixListWriteJSON(t, w, map[string]interface{}{"Code": "UnexpectedAction"})
		}
	})

	r := resourceEcsPrefixList()
	r.Timeouts = &schema.ResourceTimeout{Read: schema.DefaultTimeout(time.Minute)}
	d := r.Data(nil)
	d.SetId("pl-read")
	if err := r.Read(d, client); err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := d.Get("resource_group_id"); got != "rg-read" {
		t.Fatalf("Read must backfill resource_group_id from DescribePrefixLists, got %v", got)
	}
}

func TestUnitEcsPrefixListReadPropagatesListAPIErrors(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		code    string
		message string
	}{
		{name: "region_not_found_404", status: http.StatusNotFound, code: "InvalidRegionId.NotFound", message: "The specified region is not found."},
		{name: "message_contains_notfound", status: http.StatusBadRequest, code: "InvalidParameter", message: "something NotFound in request"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := ecsSnapshotTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "DescribePrefixListAttributes":
					prefixListWriteJSON(t, w, map[string]interface{}{
						"PrefixListId":   "pl-read",
						"AddressFamily":  "IPv4",
						"MaxEntries":     3,
						"PrefixListName": "tf-test-read",
					})
				case "DescribePrefixLists":
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(tc.status)
					if err := json.NewEncoder(w).Encode(map[string]interface{}{
						"Code":      tc.code,
						"Message":   tc.message,
						"RequestId": "req-err",
					}); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected action %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})

			r := resourceEcsPrefixList()
			r.Timeouts = &schema.ResourceTimeout{Read: schema.DefaultTimeout(time.Minute)}
			d := r.Data(nil)
			d.SetId("pl-read")
			if err := r.Read(d, client); err == nil {
				t.Fatalf("Read must propagate the DescribePrefixLists API error (%s), got nil", tc.code)
			}
			if d.Id() != "pl-read" {
				t.Fatalf("Read must keep the resource ID on list API error, got %q", d.Id())
			}
			if got := d.Get("resource_group_id"); got != "" {
				t.Fatalf("Read must not set resource_group_id on list API error, got %v", got)
			}
		})
	}
}

func TestUnitEcsPrefixListReadDeductsListLookupBudget(t *testing.T) {
	var listCalls int32
	client := ecsSnapshotTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribePrefixListAttributes":
			time.Sleep(50 * time.Millisecond)
			prefixListWriteJSON(t, w, map[string]interface{}{
				"PrefixListId":   "pl-slow",
				"AddressFamily":  "IPv4",
				"MaxEntries":     3,
				"PrefixListName": "tf-test-slow",
			})
		case "DescribePrefixLists":
			atomic.AddInt32(&listCalls, 1)
			prefixListWriteJSON(t, w, map[string]interface{}{"RequestId": "req-list"})
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	r := resourceEcsPrefixList()
	r.Timeouts = &schema.ResourceTimeout{Read: schema.DefaultTimeout(20 * time.Millisecond)}
	d := r.Data(nil)
	d.SetId("pl-slow")
	if err := r.Read(d, client); err == nil {
		t.Fatalf("Read must fail once the read timeout budget is exhausted")
	}
	if got := atomic.LoadInt32(&listCalls); got != 0 {
		t.Fatalf("Read must skip DescribePrefixLists after the read timeout is exhausted, calls=%d", got)
	}
}
