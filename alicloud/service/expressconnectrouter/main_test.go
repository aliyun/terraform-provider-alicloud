package expressconnectrouter_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestMain dispatches the package sweepers registered with AddTestSweepers;
// without it `go test -sweep` never runs them.
func TestMain(m *testing.M) {
	resource.TestMain(m)
}
