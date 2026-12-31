package ebs

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func diskPoolsUnitRow(id string) map[string]interface{} {
	return map[string]interface{}{"DiskPoolId": id}
}

func TestUnitDiskPoolItemReadsEnableAutoExpandFromAutoResizePolicy(t *testing.T) {
	object := map[string]interface{}{
		"DiskPoolId":       "dp-unit-test",
		"ZoneId":           "cn-hangzhou-f",
		"CapacityGb":       10240,
		"AutoResizePolicy": `{"enableAutoExpand":true,"enableAutoShrink":false,"expandTargetThreshold":0.2,"expandTriggerFreeThreshold":0.1}`,
	}
	item, diags := diskPoolItemFromObject(context.Background(), object, "cn-hangzhou")
	assert.False(t, diags.HasError())
	assert.Equal(t, types.BoolValue(true), item.EnableAutoExpand)
	assert.Equal(t, types.Float64Value(0.2), item.ExpandTargetThreshold)
	assert.Equal(t, types.Float64Value(0.1), item.ExpandTriggerFreeThreshold)
	assert.Equal(t, types.StringValue("cn-hangzhou"), item.RegionId)

	withTopLevel := map[string]interface{}{
		"DiskPoolId":       "dp-unit-test",
		"EnableAutoExpand": false,
		"RegionId":         "cn-shanghai",
		"AutoResizePolicy": `{"enableAutoExpand":true}`,
	}
	item, diags = diskPoolItemFromObject(context.Background(), withTopLevel, "cn-hangzhou")
	assert.False(t, diags.HasError())
	assert.Equal(t, types.BoolValue(false), item.EnableAutoExpand)
	assert.Equal(t, types.StringValue("cn-shanghai"), item.RegionId)
}

func TestUnitDiskPoolsIdsChunks(t *testing.T) {
	assert.Equal(t, [][]interface{}{nil}, diskPoolIdChunks(nil))

	ids := func(n int) []interface{} {
		out := make([]interface{}, n)
		for i := range out {
			out[i] = i
		}
		return out
	}

	one := diskPoolIdChunks(ids(diskPoolIdsChunkSize))
	assert.Len(t, one, 1)
	assert.Len(t, one[0], diskPoolIdsChunkSize)

	two := diskPoolIdChunks(ids(diskPoolIdsChunkSize + 1))
	assert.Len(t, two, 2)
	assert.Len(t, two[0], diskPoolIdsChunkSize)
	assert.Equal(t, diskPoolIdsChunkSize, two[1][0])

	three := diskPoolIdChunks(ids(2*diskPoolIdsChunkSize + 5))
	assert.Len(t, three, 3)
	assert.Len(t, three[2], 5)
}

func TestUnitDiskPoolsPageClampGate(t *testing.T) {
	cases := []struct {
		name          string
		pages         []map[string]interface{}
		expectError   bool
		expectedItems int
	}{
		{
			name: "a repeated page after the rows cover TotalCount is the clamp",
			pages: []map[string]interface{}{
				{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1")}, "TotalCount": 1},
				{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1")}, "TotalCount": 1},
			},
			expectedItems: 1,
		},
		{
			name: "a repeated page while the rows are short of TotalCount is an error",
			pages: []map[string]interface{}{
				{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1")}, "TotalCount": 2},
				{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1")}, "TotalCount": 2},
			},
			expectError: true,
		},
		{
			name: "a repeated page without a reported TotalCount is an error",
			pages: []map[string]interface{}{
				{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1")}},
				{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1")}},
			},
			expectError: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "ListDiskPools",
				func(_ *EbsService, _ context.Context, request map[string]interface{}, _ time.Duration) (map[string]interface{}, error) {
					pageNumber := request["PageNumber"].(int)
					calls++
					return c.pages[pageNumber-1], nil
				})
			defer patches.Reset()

			d := &diskPoolsDataSource{}
			items, err := d.pageDiskPools(context.Background(), map[string]interface{}{"RegionId": "cn-hangzhou"}, make(map[string]struct{}))
			if c.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "same first DiskPool")
				assert.Nil(t, items)
			} else {
				assert.NoError(t, err)
				assert.Len(t, items, c.expectedItems)
			}
			assert.Equal(t, 2, calls)
		})
	}
}

func TestUnitDiskPoolsClampedPageRequiresAllRowsCollected(t *testing.T) {
	cases := []struct {
		name        string
		pages       []map[string]interface{}
		wantCalls   int
		expectError bool
		wantErrPart string
		expectedIds []string
	}{
		{
			name: "a clamped repeat whose rows were all collected succeeds",
			pages: []map[string]interface{}{
				{"DiskPools": []interface{}{diskPoolsUnitRow("A"), diskPoolsUnitRow("B")}, "TotalCount": 4},
				{"DiskPools": []interface{}{diskPoolsUnitRow("C"), diskPoolsUnitRow("D")}, "TotalCount": 4},
				{"DiskPools": []interface{}{diskPoolsUnitRow("C"), diskPoolsUnitRow("D")}, "TotalCount": 4},
			},
			wantCalls:   3,
			expectedIds: []string{"A", "B", "C", "D"},
		},
		{
			name: "a clamped repeat carrying a new id is an incomplete error",
			pages: []map[string]interface{}{
				{"DiskPools": []interface{}{diskPoolsUnitRow("A"), diskPoolsUnitRow("B")}, "TotalCount": 4},
				{"DiskPools": []interface{}{diskPoolsUnitRow("C"), diskPoolsUnitRow("D")}, "TotalCount": 4},
				{"DiskPools": []interface{}{diskPoolsUnitRow("C"), diskPoolsUnitRow("E")}, "TotalCount": 4},
			},
			wantCalls:   3,
			expectError: true,
			wantErrPart: `DiskPool "E"`,
		},
		{
			name: "a clamped repeat with a malformed element is an incomplete error",
			pages: []map[string]interface{}{
				{"DiskPools": []interface{}{diskPoolsUnitRow("A")}, "TotalCount": 1},
				{"DiskPools": []interface{}{diskPoolsUnitRow("A"), "not-an-object"}, "TotalCount": 1},
			},
			wantCalls:   2,
			expectError: true,
			wantErrPart: "unexpected ListDiskPools element type",
		},
		{
			name: "a clamped repeat with a row missing DiskPoolId is an incomplete error",
			pages: []map[string]interface{}{
				{"DiskPools": []interface{}{diskPoolsUnitRow("A")}, "TotalCount": 1},
				{"DiskPools": []interface{}{diskPoolsUnitRow("A"), map[string]interface{}{"ZoneId": "cn-hangzhou-f"}}, "TotalCount": 1},
			},
			wantCalls:   2,
			expectError: true,
			wantErrPart: "without a non-empty string DiskPoolId",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "ListDiskPools",
				func(_ *EbsService, _ context.Context, request map[string]interface{}, _ time.Duration) (map[string]interface{}, error) {
					pageNumber := request["PageNumber"].(int)
					calls++
					return c.pages[pageNumber-1], nil
				})
			defer patches.Reset()

			d := &diskPoolsDataSource{}
			items, err := d.pageDiskPools(context.Background(), map[string]interface{}{"RegionId": "cn-hangzhou"}, make(map[string]struct{}))
			if c.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), c.wantErrPart)
				assert.Nil(t, items)
			} else {
				assert.NoError(t, err)
				ids := make([]string, 0, len(items))
				for _, item := range items {
					ids = append(ids, item["DiskPoolId"].(string))
				}
				assert.Equal(t, c.expectedIds, ids)
			}
			assert.Equal(t, c.wantCalls, calls)
		})
	}
}

func TestUnitDiskPoolsPageReportsInChunkDuplicate(t *testing.T) {
	pages := []map[string]interface{}{
		{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1"), diskPoolsUnitRow("dp-2")}, "TotalCount": 3},
		{"DiskPools": []interface{}{diskPoolsUnitRow("dp-2"), diskPoolsUnitRow("dp-3")}, "TotalCount": 3},
	}
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "ListDiskPools",
		func(_ *EbsService, _ context.Context, request map[string]interface{}, _ time.Duration) (map[string]interface{}, error) {
			pageNumber := request["PageNumber"].(int)
			calls++
			return pages[pageNumber-1], nil
		})
	defer patches.Reset()

	d := &diskPoolsDataSource{}
	items, err := d.pageDiskPools(context.Background(), map[string]interface{}{"RegionId": "cn-hangzhou"}, make(map[string]struct{}))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), `DiskPool "dp-2" more than once`)
	assert.Nil(t, items)
	assert.Equal(t, 2, calls)
}

func TestUnitDiskPoolsListAllDedupesUserIds(t *testing.T) {
	var requestedIds []interface{}
	var pageNumbers []int
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "ListDiskPools",
		func(_ *EbsService, _ context.Context, request map[string]interface{}, _ time.Duration) (map[string]interface{}, error) {
			requestedIds = request["DiskPoolIds"].([]interface{})
			pageNumbers = append(pageNumbers, request["PageNumber"].(int))
			if request["PageNumber"].(int) == 1 {
				return map[string]interface{}{
					"DiskPools":  []interface{}{diskPoolsUnitRow("dp-1"), diskPoolsUnitRow("dp-2")},
					"TotalCount": 2,
				}, nil
			}
			return map[string]interface{}{"DiskPools": []interface{}{}, "TotalCount": 2}, nil
		})
	defer patches.Reset()

	d := &diskPoolsDataSource{}
	model := &diskPoolsDataSourceModel{
		Ids: types.ListValueMust(types.StringType, []attr.Value{
			types.StringValue("dp-1"),
			types.StringValue("dp-2"),
			types.StringValue("dp-1"),
		}),
	}
	items, err := d.listAllDiskPools(context.Background(), model, "cn-hangzhou")
	assert.NoError(t, err)
	assert.Equal(t, []interface{}{"dp-1", "dp-2"}, requestedIds)
	assert.Equal(t, []int{1, 2}, pageNumbers)
	assert.Len(t, items, 2)
	assert.Equal(t, "dp-1", items[0]["DiskPoolId"])
	assert.Equal(t, "dp-2", items[1]["DiskPoolId"])
}

func TestUnitDiskPoolsListAllMergesAcrossChunks(t *testing.T) {
	ids := make([]string, 0, diskPoolIdsChunkSize+1)
	values := make([]attr.Value, 0, diskPoolIdsChunkSize+1)
	for i := 0; i <= diskPoolIdsChunkSize; i++ {
		id := fmt.Sprintf("dp-%03d", i)
		ids = append(ids, id)
		values = append(values, types.StringValue(id))
	}
	overlappedId := ids[diskPoolIdsChunkSize]

	var requestedChunks [][]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "ListDiskPools",
		func(_ *EbsService, _ context.Context, request map[string]interface{}, _ time.Duration) (map[string]interface{}, error) {
			if request["PageNumber"].(int) != 1 {
				return map[string]interface{}{"DiskPools": []interface{}{}}, nil
			}
			chunk, _ := request["DiskPoolIds"].([]interface{})
			requestedChunks = append(requestedChunks, chunk)
			rows := make([]interface{}, 0, len(chunk)+1)
			for _, id := range chunk {
				rows = append(rows, diskPoolsUnitRow(id.(string)))
			}
			if len(chunk) == diskPoolIdsChunkSize {
				rows = append(rows, diskPoolsUnitRow(overlappedId))
			}
			return map[string]interface{}{
				"DiskPools":  rows,
				"TotalCount": int64(len(rows)),
			}, nil
		})
	defer patches.Reset()

	d := &diskPoolsDataSource{}
	model := &diskPoolsDataSourceModel{Ids: types.ListValueMust(types.StringType, values)}
	items, err := d.listAllDiskPools(context.Background(), model, "cn-hangzhou")
	assert.NoError(t, err)
	assert.Len(t, requestedChunks, 2)
	assert.Len(t, requestedChunks[0], diskPoolIdsChunkSize)
	assert.Equal(t, []interface{}{overlappedId}, requestedChunks[1])
	assert.Len(t, items, diskPoolIdsChunkSize+1)
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		id := item["DiskPoolId"].(string)
		_, dup := seen[id]
		assert.False(t, dup, "merged result repeats DiskPool %s", id)
		seen[id] = struct{}{}
	}
	assert.Len(t, seen, diskPoolIdsChunkSize+1)
}
