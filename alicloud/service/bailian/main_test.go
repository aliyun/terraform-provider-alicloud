package bailian_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestMain dispatches the terraform-plugin-testing sweepers registered in this
// package before running the acceptance tests.
func TestMain(m *testing.M) { resource.TestMain(m) }
