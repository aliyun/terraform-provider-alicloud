package threatdetection

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	assert "github.com/stretchr/testify/assert"
)

func TestUnitThreatDetectionDataStoragesNotFoundReturnsEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeDataStorageNotFound(t, w)
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	d := &dataStoragesDataSource{}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the not-found data source fixture: %v", configureResp.Diagnostics)
	}
	var schemaResp datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	d.Read(context.Background(), datasource.ReadRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading a not-found data source: %v", resp.Diagnostics)
	}
	var model dataStoragesModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("reading the empty not-found state: %v", diags)
	}
	assert.Equal(t, "cn-hangzhou", model.Id.ValueString())
	assert.False(t, model.DataStorages.IsNull())
	assert.Empty(t, model.DataStorages.Elements())
}

func TestUnitThreatDetectionDataStoragesEmptySingleton(t *testing.T) {
	model := dataStoragesState(map[string]interface{}{
		"Data": map[string]interface{}{
			"DataStorageRegionId": "",
		},
	}, "cn-hangzhou")

	assert.Equal(t, "cn-hangzhou", model.Id.ValueString())
	assert.False(t, model.DataStorages.IsNull())
	assert.False(t, model.DataStorages.IsUnknown())
	assert.Empty(t, model.DataStorages.Elements())
}
