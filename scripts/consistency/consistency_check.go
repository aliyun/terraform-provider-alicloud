// Command consistency_check compares provider schemas against their
// documentation for the entities touched by a diff. It is a thin shell over
// the doccheck consistency package, keeping the legacy -fileNames CLI.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/consistency"
	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/providerowner"
)

func main() {
	resourceNames := flag.String("resourceNames", "", "the names of the terraform resources to diff")
	fileNames := flag.String("fileNames", "", "the files to check diff")
	flag.Parse()
	_ = resourceNames
	if *fileNames == "" {
		fmt.Println("the diff file is empty, shipped!")
		return
	}
	rep, err := consistency.Run(providerowner.Owner(), consistency.Options{
		Mode:     doccheck.ModeDiff,
		DiffFile: *fileNames,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "consistency_check: %v\n", err)
		os.Exit(1)
	}
	consistency.WriteText(os.Stdout, rep)
	os.Exit(consistency.ExitCode(rep))
}
