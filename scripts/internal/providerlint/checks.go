package providerlint

import (
	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/providerlint/ALICLOUDR001"
	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/providerlint/ALICLOUDS013"
	"golang.org/x/tools/go/analysis"
)

var AllChecks = []*analysis.Analyzer{
	ALICLOUDR001.Analyzer,
	ALICLOUDS013.Analyzer,
}
