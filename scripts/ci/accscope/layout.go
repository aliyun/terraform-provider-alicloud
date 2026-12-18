package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const layoutGuide = "scripts/ci/provider-layout.md"

// Stable codes and explicit destinations make failures useful to both humans
// and agents. Line 1 identifies a file-level organization rule, not a code defect.
type layoutIssue struct {
	Code   string `json:"code"`
	File   string `json:"file"`
	Line   int    `json:"line"`
	Reason string `json:"reason"`
	Fix    string `json:"fix"`
	Guide  string `json:"guide"`
}

func (i layoutIssue) String() string {
	return fmt.Sprintf("[%s] %s:%d: %s Fix: %s Guide: %s", i.Code, i.File, i.Line, i.Reason, i.Fix, i.Guide)
}

// Read registration identity, never invent it by prepending a directory name.
// Multiple aliases may legitimately resolve to the same implementation.
func factoryFiles(s *snapshot) map[string]bool {
	result := map[string]bool{}
	index := map[string][]string{}
	for _, d := range s.decls {
		if !d.test && d.receiver == "" && len(d.results) == 1 && d.results[0].name != "" {
			key := path.Dir(d.file) + ":" + d.name
			index[key] = append(index[key], d.file)
		}
	}
	for file, mappings := range s.registrations {
		for _, factory := range mappings {
			candidates := index[path.Dir(file)+":"+factory]
			if len(candidates) == 1 {
				result[candidates[0]] = true
			}
		}
	}
	return result
}

func entryStem(file string) bool {
	for _, prefix := range []string{"resource_", "data_source_", "ephemeral_", "action_", "list_"} {
		if strings.HasPrefix(path.Base(file), prefix) {
			return true
		}
	}
	return false
}

func helperOwners(s *snapshot, file string, entries map[string]bool, graph map[string][]edge) []string {
	owners, seen := map[string]bool{}, map[string]bool{}
	var queue []string
	for id, d := range s.decls {
		if d.file == file {
			queue = append(queue, id)
		}
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if seen[id] {
			continue
		}
		seen[id] = true
		if d := s.decls[id]; d != nil && entries[d.file] {
			owners[d.file] = true
			continue
		}
		for _, e := range graph[id] {
			if e.ambiguity == "" {
				queue = append(queue, e.caller)
			}
		}
	}
	return sortedKeys(owners)
}

func serviceImplFiles(s *snapshot) map[string]bool {
	result := map[string]bool{}
	for file := range s.files {
		if !strings.HasPrefix(file, "alicloud/service/") || len(strings.Split(file, "/")) != 4 ||
			!strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			continue
		}
		name := path.Base(file)
		if name == "service.go" || strings.HasPrefix(name, "service_") || strings.HasSuffix(name, "_service.go") {
			result[file] = true
		}
	}
	return result
}

func serviceHelperImplFiles(before, after *snapshot, entries, services map[string]bool) map[string]bool {
	result := map[string]bool{}
	for file := range after.files {
		if !strings.HasPrefix(file, "alicloud/service/") || len(strings.Split(file, "/")) != 4 ||
			!strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			continue
		}
		if entries[file] || services[file] || path.Base(file) == "register.go" {
			continue
		}
		// A newly added split helper under an entry prefix triggers LAYOUT001
		// and must not claim ownership of tests away from the registered entry.
		if !before.files[file] {
			stem := strings.TrimSuffix(file, ".go")
			splitsEntry := false
			for entry := range entries {
				if strings.HasPrefix(stem, strings.TrimSuffix(entry, ".go")+"_") {
					splitsEntry = true
					break
				}
			}
			if splitsEntry {
				continue
			}
		}
		result[file] = true
	}
	return result
}

func rootImplFiles(s *snapshot) map[string]bool {
	result := map[string]bool{}
	for file := range s.files {
		if path.Dir(file) != "alicloud" || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			continue
		}
		result[file] = true
	}
	return result
}

func rootCompanionTests(s *snapshot) map[string]bool {
	result := map[string]bool{}
	for file := range s.files {
		if path.Dir(file) != "alicloud" || !strings.HasSuffix(file, "_test.go") || strings.HasSuffix(file, "_unit_test.go") {
			continue
		}
		if path.Base(file) == "service_test.go" {
			continue
		}
		result[file] = true
	}
	return result
}

// namedServiceImpl reports whether impl is a named service_<purpose>.go file.
// Generic service.go and registered entries are outside the named-service rule
// even though serviceImplFiles also lists them. A purpose may itself end in
// "_service", so the suffix must not be used to exclude such files.
func namedServiceImpl(impl string, entries map[string]bool) bool {
	base := path.Base(impl)
	return strings.HasPrefix(base, "service_") && !entries[impl]
}

// oppositeTestPackageOwners indexes directories that keep tests in the
// opposite "<ownerPkg>_test" package. Internal tests for a named service owner
// then belong in the canonical <owner>_unit_test.go file even when the
// <owner>_test.go companion is absent or keeps the owner's package.
func oppositeTestPackageOwners(s *snapshot) map[string]bool {
	owners := map[string]bool{}
	for file, pkg := range s.packages {
		if !strings.HasSuffix(file, "_test.go") {
			continue
		}
		if ownerPkg := strings.TrimSuffix(pkg, "_test"); ownerPkg != "" && ownerPkg != pkg {
			owners[path.Dir(file)+"#"+ownerPkg] = true
		}
	}
	return owners
}

func layoutIssues(before, after *snapshot, changed []string) []layoutIssue {
	issues := []layoutIssue{}
	entries := factoryFiles(after)
	services := serviceImplFiles(after)
	helpers := serviceHelperImplFiles(before, after, entries, services)
	rootImpls := rootImplFiles(after)
	rootTests := rootCompanionTests(after)
	oppositeTestOwners := oppositeTestPackageOwners(after)
	var graph map[string][]edge
	add := func(code, file, reason, fix string) {
		issues = append(issues, layoutIssue{code, file, 1, reason, fix, layoutGuide})
	}
	for _, file := range changed {
		// Grandfather existing layout. Deleting it is allowed; new destinations
		// of renames are checked. Do not demand unrelated repository migration.
		if before.files[file] || !after.files[file] || !strings.HasSuffix(file, ".go") {
			continue
		}
		isRoot := path.Dir(file) == "alicloud"
		isService := strings.HasPrefix(file, "alicloud/service/") && len(strings.Split(file, "/")) == 4
		if !isRoot && !isService {
			continue
		}
		name := path.Base(file)
		if isRoot && !strings.HasSuffix(name, "_test.go") {
			continue
		}
		if strings.HasSuffix(name, "_test.go") {
			directImpl := strings.TrimSuffix(file, "_test.go") + ".go"
			if isRoot {
				if rootImpls[directImpl] {
					continue // direct companion test of a root implementation file
				}
			} else if entries[directImpl] || services[directImpl] || helpers[directImpl] {
				// When the package keeps external "<package>_test" companion
				// tests, same-package tests for a named service owner belong in
				// the canonical <owner>_unit_test.go, not in a default companion.
				if services[directImpl] && namedServiceImpl(directImpl, entries) {
					ownerPkg := after.packages[directImpl]
					if ownerPkg != "" && after.packages[file] == ownerPkg && oppositeTestOwners[path.Dir(file)+"#"+ownerPkg] {
						canonical := strings.TrimSuffix(directImpl, ".go") + "_unit_test.go"
						add("LAYOUT002", file, "New same-package service test duplicates the opposite-package companion-test layout.",
							"Merge internal-package tests for "+directImpl+" into "+canonical+" (create it if needed); keep TestAcc/TestUnit names so CI runs them separately. Keep external "+
								ownerPkg+"_test acceptance tests in their companion files; never export production symbols just to merge test packages.")
						continue
					}
				}
				continue // a real entity, service, or helper file may itself end in _unit
			}
		}
		testOwner := ""
		if strings.HasSuffix(name, "_test.go") {
			matchLongest := func(candidates map[string]bool, skipBase string) {
				for cand := range candidates {
					if skipBase != "" && path.Base(cand) == skipBase {
						continue
					}
					if strings.HasPrefix(file, strings.TrimSuffix(cand, ".go")+"_") && len(cand) > len(testOwner) {
						testOwner = cand
					}
				}
			}
			if isRoot {
				matchLongest(rootImpls, "service.go")
				if testOwner == "" {
					for comp := range rootTests {
						if comp == file {
							continue
						}
						stem := strings.TrimSuffix(comp, "_test.go")
						if strings.HasPrefix(file, stem+"_") && len(stem+".go") > len(testOwner) {
							testOwner = stem + ".go"
						}
					}
				}
			} else {
				matchLongest(entries, "")
				// Avoid matching arbitrary service_*_test.go against generic service.go;
				// service_unit_test.go is still caught by the _unit_test.go suffix below.
				matchLongest(services, "service.go")
				matchLongest(helpers, "")
			}
		}
		if strings.HasSuffix(name, "_unit_test.go") || testOwner != "" {
			target := strings.TrimSuffix(file, "_unit_test.go") + "_test.go"
			impl := strings.TrimSuffix(file, "_unit_test.go") + ".go"
			if testOwner != "" {
				impl = testOwner
				target = strings.TrimSuffix(testOwner, ".go") + "_test.go"
			}
			if !isRoot && !entries[impl] && !services[impl] && !helpers[impl] {
				owner := ""
				for entry := range entries {
					base := strings.TrimSuffix(entry, ".go")
					if strings.HasPrefix(impl, base+"_") && len(entry) > len(owner) {
						owner = entry
					}
				}
				if owner != "" {
					target = strings.TrimSuffix(owner, ".go") + "_test.go"
					impl = owner
				}
			}
			// Keep at most one canonical complementary-package unit file
			// (<owner>_unit_test.go) when the companion uses the opposite
			// internal/external test package. Do not tell users to export
			// internals to merge two packages, and do not allow topic-split
			// files (e.g. *_body_test.go + *_state_test.go) for the same owner.
			pkg := after.packages[file]
			ownerPkg, companionPkg := after.packages[impl], after.packages[target]
			namedServiceOwner := services[impl] && namedServiceImpl(impl, entries)
			oppositeCompanion := companionPkg == ownerPkg+"_test" || (namedServiceOwner && oppositeTestOwners[path.Dir(file)+"#"+ownerPkg])
			complementary := ownerPkg != "" && ((pkg == ownerPkg && oppositeCompanion) || (pkg == ownerPkg+"_test" && companionPkg == ownerPkg))
			unitTarget := strings.TrimSuffix(impl, ".go") + "_unit_test.go"
			if complementary {
				if file == unitTarget {
					continue
				}
				add("LAYOUT002", file, "New complementary-package test file splits tests by topic instead of using the single canonical unit-test file.",
					"Merge complementary-package tests for "+impl+" into the single file "+unitTarget+" (create it if needed) instead of adding multiple topic-split test files; never export production symbols just to merge test packages.")
				continue
			}
			add("LAYOUT002", file, "New split test file duplicates the default companion-test layout.",
				"Move test functions and their mocks into "+target+" (create it if needed); keep TestAcc/TestUnit names so CI runs them separately. Keep at most one complementary internal/external (<package>/<package>_test) file named "+unitTarget+"; never export production symbols just to merge tests.")
			continue
		}
		if strings.HasSuffix(name, "_test.go") {
			continue // mixed tests and existing supplemental files are legal
		}
		if entries[file] {
			for _, prefix := range []string{"resource_", "data_source_", "ephemeral_", "action_", "list_"} {
				if strings.HasPrefix(name, prefix+"alicloud_") {
					target := path.Join(path.Dir(file), prefix+strings.TrimPrefix(name, prefix+"alicloud_"))
					add("LAYOUT003", file, "New service implementation repeats the provider prefix alicloud_ in its filename.",
						"Use a package-local filename such as "+target+" and rename its companion tests consistently; check for destination collisions. Preserve every registered TypeName, Factory and compatibility alias. Service namespace differences must not be guessed from the package directory.")
				}
			}
			continue // a real resource named *_helpers is not an auxiliary file
		}
		stem := strings.TrimSuffix(file, ".go")
		owner := ""
		for entry := range entries {
			base := strings.TrimSuffix(entry, ".go")
			if strings.HasPrefix(stem, base+"_") && len(base) > len(strings.TrimSuffix(owner, ".go")) {
				owner = entry
			}
		}
		auxiliary := false
		for _, suffix := range []string{"_helper", "_helpers", "_decode", "_pagination", "_validation", "_request", "_response"} {
			auxiliary = auxiliary || strings.HasSuffix(stem, suffix)
		}
		if name == "service.go" || strings.HasPrefix(name, "service_") || strings.HasSuffix(name, "_service.go") {
			continue
		}
		// Catch private splits named decode.go/query.go as well, rather than
		// making a helper suffix the only way to recognize the same code.
		if name == "register.go" {
			continue
		}
		if graph == nil {
			graph = reverseGraph(after)
		}
		consumers := helperOwners(after, file, entries, graph)
		if len(consumers) == 1 {
			owner = consumers[0]
		}
		if len(consumers) > 1 {
			owner = ""
			auxiliary = true
		}
		auxiliary = auxiliary || name == "helpers.go" || name == "helper.go"
		if owner != "" || auxiliary {
			destination := owner
			if len(consumers) > 1 {
				add("LAYOUT001", file, "New helper file is shared by multiple registered implementations: "+strings.Join(consumers, ", "),
					"Move shared declarations into service.go or service_<purpose>.go and their shared tests into service_test.go. Keep every consuming resource/data-source test; do not merge shared logic into only one resource.")
				continue
			}
			if destination == "" {
				destination = "the resource_*.go or data_source_*.go that actually calls these helpers (resolve its Factory in register.go)"
			}
			add("LAYOUT001", file, "New split implementation is not a registered entrypoint; resource-specific helpers belong with their owner.",
				"Move the declarations into "+destination+" and move their tests into its companion *_test.go; remove this split file. If multiple entities actually share the logic, use service.go or service_<purpose>.go and retain all consumer tests. Preserve build constraints; incompatible build contexts require maintainer review instead of dropping tags. Renaming a private helper to service.go without checking consumers is not a coverage fix.")
		} else if entryStem(file) {
			add("LAYOUT004", file, "New entry-shaped file cannot be joined to a unique Factory in register.go.",
				"For a new entity, add its literal TypeName/Factory registration in register.go and define the Factory in this file. For private helpers, merge into the owning implementation; for shared service logic, use service.go or service_<purpose>.go. If registration is dynamic, simplify it or request maintainer scope review; do not add a fake registration to silence this error.")
		}
	}
	sort.Slice(issues, func(i, j int) bool { return issues[i].File+issues[i].Code < issues[j].File+issues[j].Code })
	return issues
}

// Local preflight includes tracked edits, deletions and untracked Go files.
// Never compile/load Provider dependencies and never follow a source symlink.
func readWorkingSnapshot() (*snapshot, error) {
	s := &snapshot{decls: map[string]*declaration{}, files: map[string]bool{}, assets: map[string]string{}}
	listed, err := command("ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "alicloud/")
	if err != nil {
		return nil, err
	}
	for _, file := range strings.Split(string(listed), "\x00") {
		if file == "" || s.files[file] {
			continue
		}
		info, err := os.Lstat(filepath.FromSlash(file))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%s: expected a regular source file", file)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		s.files[file] = true
		if strings.HasSuffix(file, ".go") {
			if err = parseSource(s, file, data); err != nil {
				return nil, err
			}
		} else {
			s.assets[file] = fmt.Sprintf("%x", sha256.Sum256(data))
		}
	}
	return s, nil
}
