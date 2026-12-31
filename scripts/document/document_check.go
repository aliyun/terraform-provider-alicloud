// Command document_check reconciles documentation pages against the provider
// service registrations. It is a thin shell over the doc/content rule of the
// doccheck toolchain; each page argument is judged in full.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/rules"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: document_check <doc> [doc ...]")
		os.Exit(1)
	}
	reg := doccheck.NewRegistry()
	if err := reg.Register(rules.Content{}); err != nil {
		fmt.Fprintf(os.Stderr, "document_check: %v\n", err)
		os.Exit(2)
	}
	docs := make([]string, 0, len(os.Args)-1)
	for _, doc := range os.Args[1:] {
		docs = append(docs, strings.TrimSpace(doc))
	}
	rep, err := doccheck.Run(reg, doccheck.Options{
		Mode:    doccheck.ModeAll,
		Root:    doccheck.DefaultDocsRoot,
		RepoDir: ".",
		Files:   docs,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "document_check: %v\n", err)
		os.Exit(2)
	}
	doccheck.WriteText(os.Stdout, rep)
	os.Exit(doccheck.ExitCode(rep))
}
