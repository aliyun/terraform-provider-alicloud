// The providerlint command runs internal Terraform provider analyzers.
package main

import (
	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/providerlint"
	"golang.org/x/tools/go/analysis/multichecker"
)

func main() {
	multichecker.Main(providerlint.AllChecks...)
}
