package rules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/docmodel"
)

// parseRuleDoc builds the parsed model of a page from its source lines.
func parseRuleDoc(t *testing.T, path string, lines []string) *docmodel.Doc {
	t.Helper()
	src := strings.Join(lines, "\n") + "\n"
	doc, err := docmodel.Parse(path, []byte(src))
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return doc
}

// hasMessageContaining reports whether any result mentions sub.
func hasMessageContaining(results []doccheck.Result, sub string) bool {
	for _, res := range results {
		if strings.Contains(res.Message, sub) {
			return true
		}
	}
	return false
}

// writeFixtureFiles writes files under a fresh temporary directory and
// returns its root.
func writeFixtureFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return root
}
