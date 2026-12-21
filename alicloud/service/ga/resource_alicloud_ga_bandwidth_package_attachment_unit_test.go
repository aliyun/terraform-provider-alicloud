package ga

import (
	"reflect"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

// White-box (internal package ga) TestUnit cases for the attachment resource ID
// construction. The public acceptance tests live in the external ga_test
// package and cannot call the unexported CRUD funcs.

func newUnitBandwidthPackageAttachmentData(t *testing.T, attributes map[string]interface{}) *schema.ResourceData {
	t.Helper()
	p := unitTestProviderResources()
	d, err := schema.InternalMap(p["alicloud_ga_bandwidth_package_attachment"].Schema).Data(nil, nil)
	assert.NoError(t, err)
	d.MarkNewResource()
	for key, value := range attributes {
		assert.NoError(t, d.Set(key, value))
	}
	return d
}

func patchGaBandwidthPackageAttachmentRpcPost(addResponse map[string]interface{}, describeResponse map[string]interface{}, calls map[string]int) *gomonkey.Patches {
	return gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		calls[apiName]++
		if apiName == "BandwidthPackageAddAccelerator" {
			return addResponse, nil
		}
		return describeResponse, nil
	})
}

func TestUnitAliCloudGaBandwidthPackageAttachmentCreate(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	attributes := map[string]interface{}{
		"accelerator_id":       "MockAcceleratorId",
		"bandwidth_package_id": "MockBandwidthPackageId",
	}
	describeResponse := map[string]interface{}{
		"RequestId":          "MockRequestId",
		"BandwidthPackageId": "MockBandwidthPackageId",
		"Accelerators":       []interface{}{"MockAcceleratorId"},
		"State":              "binded",
	}
	cases := []struct {
		name     string
		response map[string]interface{}
	}{
		{
			name: "response echoes BandwidthPackageId",
			response: map[string]interface{}{
				"RequestId":          "MockRequestId",
				"BandwidthPackageId": "MockBandwidthPackageId",
			},
		},
		{
			name:     "response missing BandwidthPackageId",
			response: map[string]interface{}{"RequestId": "MockRequestId"},
		},
		{
			name:     "response nil BandwidthPackageId",
			response: map[string]interface{}{"RequestId": "MockRequestId", "BandwidthPackageId": nil},
		},
		{
			name:     "response empty BandwidthPackageId",
			response: map[string]interface{}{"RequestId": "MockRequestId", "BandwidthPackageId": ""},
		},
		{
			name:     "response blank BandwidthPackageId",
			response: map[string]interface{}{"RequestId": "MockRequestId", "BandwidthPackageId": "   "},
		},
		{
			name:     "response non-string BandwidthPackageId",
			response: map[string]interface{}{"RequestId": "MockRequestId", "BandwidthPackageId": 12345},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := map[string]int{}
			patches := patchGaBandwidthPackageAttachmentRpcPost(tc.response, describeResponse, calls)
			defer patches.Reset()

			d := newUnitBandwidthPackageAttachmentData(t, attributes)
			err := resourceAliCloudGaBandwidthPackageAttachmentCreate(d, rawClient)
			assert.NoError(t, err)
			assert.Equal(t, "MockAcceleratorId:MockBandwidthPackageId", d.Id())
			assert.NotContains(t, d.Id(), "<nil>")
			assert.Equal(t, "MockAcceleratorId", d.Get("accelerator_id"))
			assert.Equal(t, "MockBandwidthPackageId", d.Get("bandwidth_package_id"))
			assert.Equal(t, "binded", d.Get("status"))
			assert.Len(t, d.Get("accelerators"), 1)
			assert.Equal(t, 1, calls["BandwidthPackageAddAccelerator"])
			assert.GreaterOrEqual(t, calls["DescribeBandwidthPackage"], 1)
		})
	}
}

func TestUnitAliCloudGaBandwidthPackageAttachmentCreateRejectsInvalidConfigId(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	describeResponse := map[string]interface{}{
		"RequestId":          "MockRequestId",
		"BandwidthPackageId": "MockBandwidthPackageId",
		"Accelerators":       []interface{}{"MockAcceleratorId"},
		"State":              "binded",
	}
	cases := []struct {
		name            string
		acceleratorId   string
		bandwidthPackId string
		wantErr         string
	}{
		{
			name:            "empty accelerator id",
			acceleratorId:   "",
			bandwidthPackId: "MockBandwidthPackageId",
			wantErr:         "accelerator_id must not be empty",
		},
		{
			name:            "empty bandwidth package id",
			acceleratorId:   "MockAcceleratorId",
			bandwidthPackId: "",
			wantErr:         "bandwidth_package_id must not be empty",
		},
		{
			name:            "accelerator id with colon",
			acceleratorId:   "Mock:AcceleratorId",
			bandwidthPackId: "MockBandwidthPackageId",
			wantErr:         "invalid resource id",
		},
		{
			name:            "bandwidth package id with colon",
			acceleratorId:   "MockAcceleratorId",
			bandwidthPackId: "Mock:BandwidthPackageId",
			wantErr:         "invalid resource id",
		},
		{
			name:            "blank accelerator id",
			acceleratorId:   "   ",
			bandwidthPackId: "MockBandwidthPackageId",
			wantErr:         "accelerator_id must not be empty",
		},
		{
			name:            "nil literal accelerator id",
			acceleratorId:   "<nil>",
			bandwidthPackId: "MockBandwidthPackageId",
			wantErr:         "accelerator_id must not be empty",
		},
		{
			name:            "blank bandwidth package id",
			acceleratorId:   "MockAcceleratorId",
			bandwidthPackId: "   ",
			wantErr:         "bandwidth_package_id must not be empty",
		},
		{
			name:            "accelerator id with surrounding whitespace",
			acceleratorId:   " MockAcceleratorId ",
			bandwidthPackId: "MockBandwidthPackageId",
			wantErr:         "leading or trailing whitespace",
		},
		{
			name:            "bandwidth package id with surrounding whitespace",
			acceleratorId:   "MockAcceleratorId",
			bandwidthPackId: " MockBandwidthPackageId ",
			wantErr:         "leading or trailing whitespace",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := map[string]int{}
			patches := patchGaBandwidthPackageAttachmentRpcPost(map[string]interface{}{
				"RequestId":          "MockRequestId",
				"BandwidthPackageId": "MockBandwidthPackageId",
			}, describeResponse, calls)
			defer patches.Reset()

			d := newUnitBandwidthPackageAttachmentData(t, map[string]interface{}{
				"accelerator_id":       tc.acceleratorId,
				"bandwidth_package_id": tc.bandwidthPackId,
			})
			err := resourceAliCloudGaBandwidthPackageAttachmentCreate(d, rawClient)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
			assert.Empty(t, d.Id())
			assert.Equal(t, 0, calls["BandwidthPackageAddAccelerator"])
			assert.Equal(t, 0, calls["DescribeBandwidthPackage"])
		})
	}
}

func TestUnitAliCloudGaBandwidthPackageAttachmentReadImport(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	describeResponse := map[string]interface{}{
		"RequestId":          "MockRequestId",
		"BandwidthPackageId": "MockBandwidthPackageId",
		"Accelerators":       []interface{}{"MockAcceleratorId"},
		"State":              "binded",
	}
	calls := map[string]int{}
	patches := patchGaBandwidthPackageAttachmentRpcPost(nil, describeResponse, calls)
	defer patches.Reset()

	r := ResourceAliCloudGaBandwidthPackageAttachment()
	dImport, err := schema.InternalMap(r.Schema).Data(nil, nil)
	assert.NoError(t, err)
	dImport.SetId("MockAcceleratorId:MockBandwidthPackageId")
	imported, err := r.Importer.State(dImport, rawClient)
	assert.NoError(t, err)
	assert.Len(t, imported, 1)

	err = resourceAliCloudGaBandwidthPackageAttachmentRead(imported[0], rawClient)
	assert.NoError(t, err)
	assert.Equal(t, "MockAcceleratorId:MockBandwidthPackageId", imported[0].Id())
	assert.Equal(t, "MockAcceleratorId", imported[0].Get("accelerator_id"))
	assert.Equal(t, "MockBandwidthPackageId", imported[0].Get("bandwidth_package_id"))
	assert.Equal(t, "binded", imported[0].Get("status"))
}

func TestUnitAliCloudGaBandwidthPackageAttachmentUpdate(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	attributes := map[string]interface{}{
		"accelerator_id":       "MockAcceleratorId",
		"bandwidth_package_id": "MockBandwidthPackageId",
	}
	attributesDiff := map[string]interface{}{
		"bandwidth_package_id": "MockNewBandwidthPackageId",
	}
	dBase := newUnitBandwidthPackageAttachmentData(t, attributes)
	dBase.SetId("MockAcceleratorId:MockBandwidthPackageId")
	diff, err := newInstanceDiff("alicloud_ga_bandwidth_package_attachment", attributes, attributesDiff, dBase.State())
	assert.NoError(t, err)
	p := unitTestProviderResources()
	dUpdate, err := schema.InternalMap(p["alicloud_ga_bandwidth_package_attachment"].Schema).Data(dBase.State(), diff)
	assert.NoError(t, err)

	describeResponse := map[string]interface{}{
		"RequestId":          "MockRequestId",
		"BandwidthPackageId": "MockNewBandwidthPackageId",
		"Accelerators":       []interface{}{"MockAcceleratorId"},
		"State":              "binded",
	}
	calls := map[string]int{}
	patches := patchGaBandwidthPackageAttachmentRpcPost(map[string]interface{}{"RequestId": "MockRequestId"}, describeResponse, calls)
	defer patches.Reset()

	err = resourceAliCloudGaBandwidthPackageAttachmentUpdate(dUpdate, rawClient)
	assert.NoError(t, err)
	assert.Equal(t, 1, calls["ReplaceBandwidthPackage"])
	assert.Equal(t, "MockAcceleratorId:MockNewBandwidthPackageId", dUpdate.Id())
	assert.Equal(t, "MockAcceleratorId", dUpdate.Get("accelerator_id"))
	assert.Equal(t, "MockNewBandwidthPackageId", dUpdate.Get("bandwidth_package_id"))
}

func TestUnitAliCloudGaBandwidthPackageAttachmentUpdateRejectsInvalidConfigId(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	cases := []struct {
		name            string
		bandwidthPackId string
		wantErr         string
	}{
		{
			name:            "empty bandwidth package id",
			bandwidthPackId: "",
			wantErr:         "bandwidth_package_id must not be empty",
		},
		{
			name:            "blank bandwidth package id",
			bandwidthPackId: "   ",
			wantErr:         "bandwidth_package_id must not be empty",
		},
		{
			name:            "nil literal bandwidth package id",
			bandwidthPackId: "<nil>",
			wantErr:         "bandwidth_package_id must not be empty",
		},
		{
			name:            "bandwidth package id with surrounding whitespace",
			bandwidthPackId: " MockNewBandwidthPackageId ",
			wantErr:         "leading or trailing whitespace",
		},
		{
			name:            "bandwidth package id with colon",
			bandwidthPackId: "Mock:NewBandwidthPackageId",
			wantErr:         "invalid resource id",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attributes := map[string]interface{}{
				"accelerator_id":       "MockAcceleratorId",
				"bandwidth_package_id": "MockBandwidthPackageId",
			}
			attributesDiff := map[string]interface{}{
				"bandwidth_package_id": tc.bandwidthPackId,
			}
			dBase := newUnitBandwidthPackageAttachmentData(t, attributes)
			dBase.SetId("MockAcceleratorId:MockBandwidthPackageId")
			diff, err := newInstanceDiff("alicloud_ga_bandwidth_package_attachment", attributes, attributesDiff, dBase.State())
			assert.NoError(t, err)
			p := unitTestProviderResources()
			dUpdate, err := schema.InternalMap(p["alicloud_ga_bandwidth_package_attachment"].Schema).Data(dBase.State(), diff)
			assert.NoError(t, err)

			calls := map[string]int{}
			patches := patchGaBandwidthPackageAttachmentRpcPost(map[string]interface{}{"RequestId": "MockRequestId"}, nil, calls)
			defer patches.Reset()

			err = resourceAliCloudGaBandwidthPackageAttachmentUpdate(dUpdate, rawClient)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
			assert.Equal(t, "MockAcceleratorId:MockBandwidthPackageId", dUpdate.Id())
			assert.Equal(t, 0, calls["ReplaceBandwidthPackage"])
			assert.Equal(t, 0, calls["DescribeBandwidthPackage"])
		})
	}
}
