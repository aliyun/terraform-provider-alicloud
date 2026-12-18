package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestAllowedSubcategoriesMirrorIsCurrent fails when the committed mirror lags
// the package declarations, which is the only way a stale list could land.
func TestAllowedSubcategoriesMirrorIsCurrent(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	mirror := filepath.Join(root, outputPath)
	current, err := os.ReadFile(mirror)
	if err != nil {
		t.Fatalf("read %s: %v", mirror, err)
	}
	generated, _, _ := render()
	if string(current) != string(generated) {
		t.Errorf("%s is stale: run `go generate ./alicloud/provider/registry/cmd/subcategories` and commit the result", outputPath)
	}
}
