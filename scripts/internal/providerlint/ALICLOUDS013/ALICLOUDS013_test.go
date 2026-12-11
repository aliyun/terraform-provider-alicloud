package ALICLOUDS013_test

import (
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/providerlint/ALICLOUDS013"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestUnitS013(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), ALICLOUDS013.Analyzer, "a", "b")
}
