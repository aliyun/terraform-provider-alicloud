package rules

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// providerIndex is a read-only view of the service registrations declared by
// the repository tree. It mirrors the textual scan in
// scripts/document/document_check.go so the content rule can reconcile pages
// without importing the provider packages.
type providerIndex struct {
	root       string
	once       sync.Once
	index      map[string][]registeredType
	categories map[string]string
	deprecated sync.Map // depKey -> bool
}

type depKey struct {
	typeName string
	kind     docKind
}

type registeredType struct {
	definitionDir string
	factory       string
	section       string
}

var providerIndexes sync.Map // root -> *providerIndex

func providerIndexFor(root string) *providerIndex {
	if root == "" {
		return nil
	}
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	if v, ok := providerIndexes.Load(root); ok {
		return v.(*providerIndex)
	}
	pi := &providerIndex{root: root}
	v, _ := providerIndexes.LoadOrStore(root, pi)
	pi = v.(*providerIndex)
	pi.once.Do(pi.build)
	return pi
}

var (
	registerEntryPattern = regexp.MustCompile(`TypeName:\s*"([^"]+)"\s*,\s*Factory:\s*([A-Za-z0-9_]+)`)
	// registerSectionPattern matches the section headers of a
	// conns.ServicePackage literal. Longer names come first so Resources does
	// not swallow SDKResources.
	registerSectionPattern  = regexp.MustCompile(`(?m)^[ \t]*(SDKResources|SDKDataSources|EphemeralResources|Resources|DataSources|Functions|ListResources|Actions)[ \t]*:`)
	registerCategoryPattern = regexp.MustCompile(`(?m)^[ \t]*Category:[ \t]*"([^"]*)"`)
)

func (pi *providerIndex) build() {
	pi.index = map[string][]registeredType{}
	pi.categories = map[string]string{}
	serviceRoot := filepath.Join(pi.root, "alicloud", "service")
	if info, err := os.Stat(serviceRoot); err != nil || !info.IsDir() {
		return
	}
	_ = filepath.WalkDir(serviceRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || entry.Name() != "register.go" {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		if match := registerCategoryPattern.FindStringSubmatch(string(content)); match != nil {
			pi.categories[filepath.Base(filepath.Dir(path))] = match[1]
		}
		headerIndexes := registerSectionPattern.FindAllStringSubmatchIndex(string(content), -1)
		sectionAt := func(offset int) string {
			current := ""
			for _, match := range headerIndexes {
				if match[0] > offset {
					break
				}
				current = string(content[match[2]:match[3]])
			}
			return current
		}
		for _, match := range registerEntryPattern.FindAllStringSubmatchIndex(string(content), -1) {
			typeName := string(content[match[2]:match[3]])
			pi.index[typeName] = append(pi.index[typeName], registeredType{
				definitionDir: filepath.Dir(path),
				factory:       string(content[match[4]:match[5]]),
				section:       sectionAt(match[0]),
			})
		}
		return nil
	})
}

// find locates the registration of typeName in the sections matching kind.
func (pi *providerIndex) find(typeName string, kind docKind) *registeredType {
	if pi == nil {
		return nil
	}
	sections := sectionsForKind(kind)
	for i := range pi.index[typeName] {
		reg := &pi.index[typeName][i]
		if sections == nil || sections[reg.section] {
			return reg
		}
	}
	return nil
}

// declaresTypeLevelDeprecation reports whether the definition of the
// registered type declares a type-level DeprecationMessage on its resource or
// data source schema.
func declaresTypeLevelDeprecation(pi *providerIndex, typeName string, kind docKind) bool {
	if pi == nil {
		return false
	}
	key := depKey{typeName: typeName, kind: kind}
	if v, ok := pi.deprecated.Load(key); ok {
		return v.(bool)
	}
	result := false
	if reg := pi.find(typeName, kind); reg != nil {
		files, err := os.ReadDir(reg.definitionDir)
		if err == nil {
			for _, file := range files {
				if file.IsDir() || !strings.HasSuffix(file.Name(), ".go") || strings.HasSuffix(file.Name(), "_test.go") {
					continue
				}
				content, rerr := os.ReadFile(filepath.Join(reg.definitionDir, file.Name()))
				if rerr != nil {
					continue
				}
				if strings.Contains(string(content), "func "+reg.factory+"(") {
					result = declaresTypeLevelDeprecationIn(string(content))
					break
				}
			}
		}
	}
	pi.deprecated.Store(key, result)
	return result
}

// typeLevelDeprecationLiterals lists the composite literal types whose
// DeprecationMessage field is a type-level deprecation.
var typeLevelDeprecationLiterals = map[string]bool{
	"schema.Schema":   true,
	"schema.Resource": true,
}

// declaresTypeLevelDeprecationIn reports whether content contains a
// DeprecationMessage field of a type-level composite literal. The scan skips
// strings, rune literals and comments so the token counts only when its
// enclosing literal is one of the whitelisted types.
func declaresTypeLevelDeprecationIn(content string) bool {
	path := make([]byte, 0, 32)
	var literalStack []string
	for i := 0; i < len(content); i++ {
		switch c := content[i]; c {
		case '"':
			i = skipString(content, i)
		case '`':
			i = skipRawString(content, i)
		case '\'':
			i = skipRune(content, i)
		case '/':
			if i+1 < len(content) && content[i+1] == '/' {
				i = skipLineComment(content, i)
			} else if i+1 < len(content) && content[i+1] == '*' {
				i = skipBlockComment(content, i)
			} else {
				path = path[:0]
			}
		case '{':
			literalStack = append(literalStack, string(path))
			path = path[:0]
		case '}':
			if len(literalStack) > 0 {
				literalStack = literalStack[:len(literalStack)-1]
			}
			path = path[:0]
		case ':':
			if len(literalStack) > 0 && string(path) == "DeprecationMessage" &&
				typeLevelDeprecationLiterals[literalStack[len(literalStack)-1]] {
				return true
			}
			path = path[:0]
		default:
			if isIdentByte(c) || c == '.' {
				path = append(path, c)
			} else if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
				path = path[:0]
			}
		}
	}
	return false
}

func isIdentByte(c byte) bool {
	return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}

func skipString(content string, start int) int {
	for i := start + 1; i < len(content); i++ {
		switch content[i] {
		case '\\':
			i++
		case '"':
			return i
		}
	}
	return len(content) - 1
}

func skipRawString(content string, start int) int {
	if end := strings.IndexByte(content[start+1:], '`'); end >= 0 {
		return start + 1 + end
	}
	return len(content) - 1
}

func skipRune(content string, start int) int {
	for i := start + 1; i < len(content); i++ {
		switch content[i] {
		case '\\':
			i++
		case '\'':
			return i
		}
	}
	return len(content) - 1
}

func skipLineComment(content string, start int) int {
	if end := strings.IndexByte(content[start:], '\n'); end >= 0 {
		return start + end
	}
	return len(content) - 1
}

func skipBlockComment(content string, start int) int {
	if end := strings.Index(content[start+2:], "*/"); end >= 0 {
		return start + 2 + end + 1
	}
	return len(content) - 1
}
