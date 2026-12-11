package providerlint_test

import (
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/providerlint"
	"golang.org/x/tools/go/analysis"
)

func TestValidateAnalyzers(t *testing.T) {
	if err := analysis.Validate(providerlint.AllChecks); err != nil {
		t.Fatal(err)
	}
}
