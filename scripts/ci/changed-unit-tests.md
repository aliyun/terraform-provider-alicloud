# Changed unit tests in quick CI

`CI_CHECK_BASE=<commit> make ci-check-quick` runs quality checks and unit tests in one invocation. The unit stage resolves that exact comparison base and includes additions, modifications, deletions and both paths of renames.

- Changed `_test.go` files select their `TestUnit*` functions.
- Changed `resource_*.go` and `data_source_*.go` implementations select companion `_test.go` files.
- Historical supplemental and `_unit_test.go` companions are included. In service packages, a file without a registered Factory is a helper even when its name starts with `resource_` or `data_source_`; helper edits broaden to package unit tests. Missing companions also broaden instead of silently selecting nothing.
- Local untracked files are included. The [new-file layout guard](provider-layout.md) recommends merged implementation/test files while retaining the internal/external test-package exception.
- If `alicloud/provider/sdkv2/provider.go` (or the historical `alicloud/provider.go`) changes only by adding/removing literal resource/data-source registrations, an AST comparison against `CI_CHECK_BASE` selects the actual factory implementations' companion tests (including registration aliases). No matching `TestUnit*` is reported explicitly. Existing-key factory replacements, changes outside those maps, qualified/dynamic factories, missing implementations/tests, or an unreadable base retain package-wide coverage.
- Other Go source changes, including shared helpers and service clients, select all `TestUnit*` in the package.
- Deleted test files broaden to the remaining package unit tests.
- `go.sum` changes select repository unit tests. `go.mod` changes do too, except when Go's parsed declarations at the exact base and working tree differ only in comments/formatting or `require` indirect markers (including `go mod tidy` moves between direct and indirect `require` blocks). This exception keeps the normal Go-file selection above; it does not skip tests selected by source changes. Requirement additions/removals/version changes, Go/toolchain/godebug/module/replace/exclude changes, unreadable bases and parsing failures retain repository-wide coverage. The comparison is offline and does not resolve/download dependencies. It deliberately does not attempt general dependency impact analysis.

The selector parses Go declarations and applies the current platform's build constraints. It executes complete packages with exact test-name filters, `-count=1 -p=1` and a ten-minute timeout per package. Acceptance tests are excluded and `TF_ACC` is removed. The unit stage emits one `CI_UNIT_TESTS_V1` JSON summary with the base, changed files, broadened packages, expected cases and PASS/FAIL/SKIP/MISSING counts. PASS and SKIP outcomes both satisfy quick; even an all-SKIP unit stage passes when execution succeeds. Preserve SKIP outcomes and counts in evidence instead of rewriting them as PASS. Failure, missing results or execution errors still fail quick. This policy applies to CI/unit checks, not acceptance tests. No applicable unit tests are recorded with an explicit reason; this does not establish acceptance coverage.

## Terraform CLI regression tests

Mark a `TestUnit*` function that uses the Terraform CLI with `// ci:terraform-cli` directly above its declaration. Basic's Compile job runs the selector with `--go-only`, reports these cases as left to Quick, and gives the Terraform testing SDK an unusable exact CLI path to prevent downloads. Quick runs the default selector with the runner's Terraform CLI, including marked cases.

Quick continues to skip standalone provider builds, example tests and resource integration tests. Running unit tests still compiles their complete packages. The selection is a file/package policy, not a call-graph impact analysis.
