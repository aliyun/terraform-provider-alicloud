package consistency

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DocsTimeout is one operation bullet of a page's `## Timeouts` section.
// Default is the documented default duration (HasDefault false when the
// bullet states none).
type DocsTimeout struct {
	Line       int
	Default    time.Duration
	HasDefault bool
}

var (
	timeoutsHeadingRe = regexp.MustCompile(`^##\s+Timeouts\s*$`)
	level2HeadingRe   = regexp.MustCompile(`^##\s+`)
	timeoutBulletRe   = regexp.MustCompile("^\\s*[*+-] `(create|read|update|delete)`\\s+-\\s+(.*)$")
	// timeoutDefaultRe matches both the plain "(Defaults to 5 mins)" and the
	// backticked "(Defaults to `5m`.)" spellings once backticks are removed.
	timeoutDefaultRe = regexp.MustCompile("(?i)defaults?(?:\\s+to)?\\s*:?\\s*(\\d+)\\s*(minutes?|mins?|mines|seconds?|secs?|m|s)\\b")
)

// parseTimeoutsDocs reads the `## Timeouts` section of one docs page and
// returns the operation bullets keyed by operation name. A page without the
// section returns an empty map and no error.
func parseTimeoutsDocs(resourceName, docsPath string) (map[string]DocsTimeout, error) {
	parts := strings.Split(resourceName, "alicloud_")
	if len(parts) < 2 {
		return nil, fmt.Errorf("parsing resource name %s failed", resourceName)
	}
	filePath := filepath.Join(docsPath, parts[1]+".html.markdown")
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	out := map[string]DocsTimeout{}
	inSection := false
	line := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line++
		text := scanner.Text()
		if inSection && level2HeadingRe.MatchString(text) {
			break
		}
		if timeoutsHeadingRe.MatchString(strings.TrimSpace(text)) {
			inSection = true
			continue
		}
		if !inSection {
			continue
		}
		m := timeoutBulletRe.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		if _, seen := out[m[1]]; seen {
			continue
		}
		entry := DocsTimeout{Line: line}
		if d, ok := parseTimeoutDefault(m[2]); ok {
			entry.Default = d
			entry.HasDefault = true
		}
		out[m[1]] = entry
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// parseTimeoutDefault extracts the "(Defaults to N mins)" duration of one
// Timeouts bullet. Backticks are dropped first so both the `5 mins` and `5m`
// spellings match the same pattern.
func parseTimeoutDefault(rest string) (time.Duration, bool) {
	clean := strings.ReplaceAll(rest, "`", "")
	m := timeoutDefaultRe.FindStringSubmatch(clean)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, false
	}
	switch strings.ToLower(m[2]) {
	case "m", "min", "mins", "minute", "minutes", "mines":
		return time.Duration(n) * time.Minute, true
	case "s", "sec", "secs", "second", "seconds":
		return time.Duration(n) * time.Second, true
	}
	return 0, false
}
