package ALICLOUDR001_test

import (
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/providerlint/ALICLOUDR001"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestUnitR001(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), ALICLOUDR001.Analyzer, "a")
}
