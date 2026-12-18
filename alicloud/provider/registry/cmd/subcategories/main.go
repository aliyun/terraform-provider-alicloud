// Command subcategories writes website/allowed-subcategories.txt from the
// Category each service package declares. Rebuild it with go generate; the
// drift test in main_test.go fails when the committed file lags.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/registry"
)

const outputPath = "website/allowed-subcategories.txt"

const header = `# Generated from conns.ServicePackage.Category by alicloud/provider/registry/cmd/subcategories.
# Do not edit by hand: run go generate and commit the result.
# An empty Category renders the pages before any group heading.

`

//go:generate go run .

func main() {
	root, err := moduleRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	content, subcategories, packages := render()
	if err := os.WriteFile(filepath.Join(root, outputPath), content, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", outputPath, err)
		os.Exit(1)
	}
	fmt.Printf("%s: %d subcategories from %d service packages\n", outputPath, subcategories, packages)
}

// moduleRoot returns the directory holding go.mod, wherever it is called from.
func moduleRoot() (string, error) {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		return "", errors.New("cannot locate the generator's own source file")
	}
	for dir := filepath.Dir(source); ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		if filepath.Dir(dir) == dir {
			return "", fmt.Errorf("no go.mod above %s", source)
		}
	}
}

// render builds the file and reports how many groups it wrote out of how many
// packages it read.
func render() (content []byte, subcategories, packages int) {
	servicePackages := registry.ServicePackages()
	seen := map[string]struct{}{}
	for _, servicePackage := range servicePackages {
		if servicePackage.Category == "" {
			continue
		}
		seen[servicePackage.Category] = struct{}{}
	}
	values := make([]string, 0, len(seen))
	for value := range seen {
		values = append(values, value)
	}
	// Case-insensitive so product codes sort next to their neighbours.
	sort.Slice(values, func(i, j int) bool {
		return strings.ToLower(values[i]) < strings.ToLower(values[j])
	})

	var builder strings.Builder
	builder.WriteString(header)
	for _, value := range values {
		builder.WriteString(value)
		builder.WriteString("\n")
	}
	return []byte(builder.String()), len(values), len(servicePackages)
}
