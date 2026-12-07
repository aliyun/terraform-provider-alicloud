package polardb

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestUnitSearchTruthy pins the accepted encodings of the Search flag fields:
// the model declares them as strings, while the gateway may answer booleans,
// so both a string "true" and a real bool must read as enabled and every other
// value must stay disabled.
func TestUnitSearchTruthy(t *testing.T) {
	assert.True(t, SearchTruthy(true))
	assert.True(t, SearchTruthy("true"))
	assert.True(t, SearchTruthy("True"))
	assert.True(t, SearchTruthy("TRUE"))
	assert.True(t, SearchTruthy("1"))
	assert.False(t, SearchTruthy(false))
	assert.False(t, SearchTruthy("false"))
	assert.False(t, SearchTruthy(""))
	assert.False(t, SearchTruthy(nil))
	assert.False(t, SearchTruthy(1))
}

// TestUnitSearchParseId pins the composite identity every lifecycle call
// depends on: one split into the cluster and database keys, and every
// malformed shape rejected instead of silently querying with an empty key.
func TestUnitSearchParseId(t *testing.T) {
	cluster, database, err := searchParseId("pc-123:testdb")
	assert.NoError(t, err)
	assert.Equal(t, "pc-123", cluster)
	assert.Equal(t, "testdb", database)

	for _, id := range []string{"", "pc-123", ":testdb", "pc-123:", ":", "pc-123:testdb:extra"} {
		_, _, err := searchParseId(id)
		assert.Error(t, err, "ID %q must be rejected", id)
	}
	assert.Equal(t, "pc-123:testdb", searchResourceId("pc-123", "testdb"))
}

// TestUnitSearchData pins the response envelope rule: a Search response
// without the top-level data object is an error, so a malformed answer can
// never read as a successful empty state.
func TestUnitSearchData(t *testing.T) {
	data, err := searchData("DescribeSearchVersion", map[string]interface{}{
		"data": map[string]interface{}{"engine": "AliSQL"},
	})
	assert.NoError(t, err)
	assert.Equal(t, map[string]interface{}{"engine": "AliSQL"}, data)

	_, err = searchData("DescribeSearchVersion", map[string]interface{}{})
	assert.Error(t, err)

	_, err = searchData("DescribeSearchVersion", map[string]interface{}{"data": "flat"})
	assert.Error(t, err)

	_, err = searchData("DescribeSearchVersion", nil)
	assert.Error(t, err)
}

// TestUnitSearchAutoETLEnabled pins the gone/exists verdict the Read state
// removal is built on: only an explicit enabled flag keeps the resource.
func TestUnitSearchAutoETLEnabled(t *testing.T) {
	assert.True(t, searchAutoETLEnabled(map[string]interface{}{"enabled": "true"}))
	assert.True(t, searchAutoETLEnabled(map[string]interface{}{"enabled": true}))
	assert.False(t, searchAutoETLEnabled(map[string]interface{}{"enabled": "false"}))
	assert.False(t, searchAutoETLEnabled(map[string]interface{}{}))
	assert.False(t, searchAutoETLEnabled(nil))
}
