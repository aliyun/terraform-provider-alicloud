package cs

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitNodePoolComponentsDataSourceSchema(t *testing.T) {
	resource := DataSourceCSKubernetesNodePoolComponents()
	for _, field := range []string{"cluster_id", "nodepool_id", "nodepool_type", "instance_types", "image_id", "image_type", "components"} {
		assert.Contains(t, resource.Schema, field)
	}
	assert.True(t, resource.Schema["cluster_id"].Required)
	assert.True(t, resource.Schema["nodepool_type"].Optional)
	assert.True(t, resource.Schema["instance_types"].Optional)
	assert.Equal(t, schema.TypeList, resource.Schema["components"].Type)
	assert.True(t, resource.Schema["components"].Computed)

	elem := resource.Schema["components"].Elem.(*schema.Resource).Schema
	for _, field := range []string{"name", "version", "config_schema"} {
		require.Contains(t, elem, field)
		assert.Equal(t, schema.TypeString, elem[field].Type)
		assert.True(t, elem[field].Computed)
	}
}

func TestUnitBuildListNodePoolComponentsQuery(t *testing.T) {
	resource := DataSourceCSKubernetesNodePoolComponents()
	tests := []struct {
		name      string
		raw       map[string]interface{}
		wantQuery map[string]string
		wantErr   bool
	}{
		{
			name: "nodepool mode sends only nodepool id and paging",
			raw: map[string]interface{}{
				"cluster_id":     "c-1",
				"nodepool_id":    "np-1",
				"nodepool_type":  "invalid-ignored",
				"instance_types": []interface{}{"ignored"},
				"image_id":       "img-1",
				"image_type":     "ignored",
			},
			wantQuery: map[string]string{
				"nodepool_id": "np-1",
				"max_results": "200",
			},
		},
		{
			name: "pre-create mode with image id encodes instance types as json",
			raw: map[string]interface{}{
				"cluster_id":     "c-1",
				"nodepool_type":  "ess",
				"instance_types": []interface{}{"ecs.c6.xlarge", "ecs.g6.large"},
				"image_id":       "img-1",
			},
			wantQuery: map[string]string{
				"nodepool_type":  "ess",
				"instance_types": `["ecs.c6.xlarge","ecs.g6.large"]`,
				"image_id":       "img-1",
				"max_results":    "200",
			},
		},
		{
			name: "pre-create mode with image type and hybrid pool type",
			raw: map[string]interface{}{
				"cluster_id":     "c-1",
				"nodepool_type":  "hybrid",
				"instance_types": []interface{}{"ecs.c6.xlarge"},
				"image_type":     "AliyunLinux3",
			},
			wantQuery: map[string]string{
				"nodepool_type":  "hybrid",
				"instance_types": `["ecs.c6.xlarge"]`,
				"image_type":     "AliyunLinux3",
				"max_results":    "200",
			},
		},
		{
			name: "all allowed nodepool types are accepted",
			raw: map[string]interface{}{
				"cluster_id":     "c-1",
				"nodepool_type":  "lingjun",
				"instance_types": []interface{}{"ecs.c6.xlarge"},
				"image_id":       "img-1",
			},
			wantQuery: map[string]string{
				"nodepool_type":  "lingjun",
				"instance_types": `["ecs.c6.xlarge"]`,
				"image_id":       "img-1",
				"max_results":    "200",
			},
		},
		{
			name: "edge nodepool type is accepted",
			raw: map[string]interface{}{
				"cluster_id":     "c-1",
				"nodepool_type":  "edge",
				"instance_types": []interface{}{"ecs.c6.xlarge"},
				"image_id":       "img-1",
			},
			wantQuery: map[string]string{
				"nodepool_type":  "edge",
				"instance_types": `["ecs.c6.xlarge"]`,
				"image_id":       "img-1",
				"max_results":    "200",
			},
		},
		{
			name: "missing cluster id is rejected",
			raw: map[string]interface{}{
				"nodepool_id": "np-1",
			},
			wantErr: true,
		},
		{
			name: "missing nodepool type is rejected in pre-create mode",
			raw: map[string]interface{}{
				"cluster_id":     "c-1",
				"instance_types": []interface{}{"ecs.c6.xlarge"},
				"image_id":       "img-1",
			},
			wantErr: true,
		},
		{
			name: "invalid nodepool type is rejected",
			raw: map[string]interface{}{
				"cluster_id":     "c-1",
				"nodepool_type":  "invalid",
				"instance_types": []interface{}{"ecs.c6.xlarge"},
				"image_id":       "img-1",
			},
			wantErr: true,
		},
		{
			name: "empty instance types are rejected in pre-create mode",
			raw: map[string]interface{}{
				"cluster_id":    "c-1",
				"nodepool_type": "ess",
				"image_id":      "img-1",
			},
			wantErr: true,
		},
		{
			name: "missing image is rejected in pre-create mode",
			raw: map[string]interface{}{
				"cluster_id":     "c-1",
				"nodepool_type":  "ess",
				"instance_types": []interface{}{"ecs.c6.xlarge"},
			},
			wantErr: true,
		},
		{
			name: "both image fields are rejected",
			raw: map[string]interface{}{
				"cluster_id":     "c-1",
				"nodepool_type":  "ess",
				"instance_types": []interface{}{"ecs.c6.xlarge"},
				"image_id":       "img-1",
				"image_type":     "AliyunLinux3",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resource.Schema, tt.raw)
			query, err := buildListNodePoolComponentsQuery(d)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			got := make(map[string]string, len(query))
			for key, value := range query {
				require.NotNil(t, value)
				got[key] = *value
			}
			assert.Equal(t, tt.wantQuery, got)
		})
	}
}

func TestUnitListAllNodePoolComponents(t *testing.T) {
	t.Run("follows all pages and sorts by name then version", func(t *testing.T) {
		query := map[string]*string{"nodepool_id": stringPointerForTest("np-1"), "max_results": stringPointerForTest("200")}
		calls := []map[string]string{}
		getter := func(pageQuery map[string]*string) (map[string]interface{}, error) {
			snapshot := make(map[string]string, len(pageQuery))
			for key, value := range pageQuery {
				snapshot[key] = *value
			}
			calls = append(calls, snapshot)
			if len(calls) == 1 {
				return map[string]interface{}{
					"components": []interface{}{
						map[string]interface{}{"name": "component-b", "version": "2.0.0", "config_schema": "{}"},
						map[string]interface{}{"name": "component-a", "version": "2.0.0", "config_schema": "{}"},
					},
					"next_token": "page-2",
				}, nil
			}
			return map[string]interface{}{
				"components": []interface{}{
					map[string]interface{}{"name": "component-a", "version": "1.0.0", "config_schema": "{}"},
				},
				"next_token": "",
			}, nil
		}

		got, err := listAllNodePoolComponents(query, getter)
		require.NoError(t, err)
		assert.Equal(t, []map[string]interface{}{
			{"name": "component-a", "version": "1.0.0", "config_schema": "{}"},
			{"name": "component-a", "version": "2.0.0", "config_schema": "{}"},
			{"name": "component-b", "version": "2.0.0", "config_schema": "{}"},
		}, got)
		require.Len(t, calls, 2)
		assert.Equal(t, "200", calls[0]["max_results"])
		assert.NotContains(t, calls[0], "next_token")
		assert.Equal(t, "page-2", calls[1]["next_token"])
		assert.NotContains(t, query, "next_token")
	})

	t.Run("empty list is successful", func(t *testing.T) {
		query := map[string]*string{"nodepool_id": stringPointerForTest("np-1")}
		got, err := listAllNodePoolComponents(query, func(map[string]*string) (map[string]interface{}, error) {
			return map[string]interface{}{}, nil
		})
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("later page failure fails the whole read", func(t *testing.T) {
		query := map[string]*string{"nodepool_id": stringPointerForTest("np-1")}
		getter := func(pageQuery map[string]*string) (map[string]interface{}, error) {
			if pageQuery["next_token"] == nil {
				return map[string]interface{}{
					"components": []interface{}{
						map[string]interface{}{"name": "component-a", "version": "1.0.0", "config_schema": "{}"},
					},
					"next_token": "page-2",
				}, nil
			}
			return nil, errors.New("page failed")
		}
		got, err := listAllNodePoolComponents(query, getter)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "page failed")
		assert.Nil(t, got)
	})

	t.Run("repeated next token is rejected", func(t *testing.T) {
		query := map[string]*string{"nodepool_id": stringPointerForTest("np-1")}
		got, err := listAllNodePoolComponents(query, func(map[string]*string) (map[string]interface{}, error) {
			return map[string]interface{}{
				"components": []interface{}{},
				"next_token": "same-token",
			}, nil
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "next_token")
		assert.Nil(t, got)
	})

	t.Run("invalid components payload is rejected", func(t *testing.T) {
		query := map[string]*string{"nodepool_id": stringPointerForTest("np-1")}
		got, err := listAllNodePoolComponents(query, func(map[string]*string) (map[string]interface{}, error) {
			return map[string]interface{}{"components": "invalid"}, nil
		})
		assert.Error(t, err)
		assert.Nil(t, got)
	})
}

func TestUnitNodePoolComponentsDataSourceID(t *testing.T) {
	query := map[string]*string{
		"nodepool_id": stringPointerForTest("np-1"),
		"max_results": stringPointerForTest("200"),
	}
	components := []map[string]interface{}{
		{"name": "component-a", "version": "1.0.0", "config_schema": "{}"},
	}
	first := nodePoolComponentsDataSourceID(query, components)
	second := nodePoolComponentsDataSourceID(query, components)
	assert.NotEmpty(t, first)
	assert.Equal(t, first, second)

	changed := []map[string]interface{}{
		{"name": "component-a", "version": "2.0.0", "config_schema": "{}"},
	}
	assert.NotEqual(t, first, nodePoolComponentsDataSourceID(query, changed))
}

func stringPointerForTest(value string) *string {
	return &value
}

func TestUnitNodePoolComponentsDataSourceReadHTTP(t *testing.T) {
	tests := []struct {
		name       string
		raw        map[string]interface{}
		wantQuery  url.Values
		components []interface{}
		wantNames  []string
		wantCount  int
	}{
		{
			name: "nodepool mode calls list api and sets components",
			raw: map[string]interface{}{
				"cluster_id":  "c-1",
				"nodepool_id": "np-1",
			},
			wantQuery: url.Values{
				"nodepool_id": {"np-1"},
				"max_results": {"200"},
			},
			components: []interface{}{
				map[string]interface{}{"name": "component-a", "version": "1.0.0", "config_schema": `{"type":"object"}`},
			},
			wantNames: []string{"component-a"},
			wantCount: 1,
		},
		{
			name: "pre-create mode sends context as query and pages through results",
			raw: map[string]interface{}{
				"cluster_id":     "c-1",
				"nodepool_type":  "ess",
				"instance_types": []interface{}{"ecs.c6.xlarge"},
				"image_type":     "AliyunLinux3",
			},
			wantQuery: url.Values{
				"nodepool_type":  {"ess"},
				"instance_types": {`["ecs.c6.xlarge"]`},
				"image_type":     {"AliyunLinux3"},
				"max_results":    {"200"},
				"next_token":     {"page-2"},
			},
			components: []interface{}{
				map[string]interface{}{"name": "component-a", "version": "1.0.0", "config_schema": "{}"},
			},
			wantNames: []string{"component-a", "component-b"},
			wantCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotQueries []url.Values
			client := newCSRoaTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/clusters/c-1/nodepool_components", r.URL.Path)
				gotQueries = append(gotQueries, r.URL.Query())
				w.Header().Set("Content-Type", "application/json")
				if tt.wantCount > 1 && r.URL.Query().Get("next_token") != "" {
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"components": []interface{}{
							map[string]interface{}{"name": "component-b", "version": "2.0.0", "config_schema": "{}"},
						},
						"next_token":  "",
						"max_results": 200,
					})
					return
				}
				nextToken := ""
				if tt.wantCount > 1 {
					nextToken = "page-2"
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"components":  tt.components,
					"next_token":  nextToken,
					"max_results": 200,
				})
			})
			resource := DataSourceCSKubernetesNodePoolComponents()
			d := schema.TestResourceDataRaw(t, resource.Schema, tt.raw)
			require.NoError(t, resource.Read(d, client))
			assert.NotEmpty(t, d.Id())
			assert.Equal(t, tt.wantCount, d.Get("components.#"))
			expectedCalls := 1
			if tt.wantQuery.Get("next_token") != "" {
				expectedCalls = 2
			}
			require.Len(t, gotQueries, expectedCalls)
			assert.Equal(t, tt.wantQuery, gotQueries[expectedCalls-1])
			if expectedCalls == 2 {
				assert.Empty(t, gotQueries[0].Get("next_token"))
				assert.Equal(t, "page-2", gotQueries[1].Get("next_token"))
			}
			components := d.Get("components").([]interface{})
			gotNames := make([]string, 0, len(components))
			for _, raw := range components {
				gotNames = append(gotNames, raw.(map[string]interface{})["name"].(string))
			}
			assert.Equal(t, tt.wantNames, gotNames)
		})
	}
}
