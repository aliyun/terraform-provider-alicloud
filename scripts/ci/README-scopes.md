# CI change scopes

`check_scope.py` validates `DIFF_BASE` and `DIFF_HEAD` before selecting work. Both
must be full, locally available commit SHAs, HEAD must match, the checkout must
not be shallow, and base must be an ancestor of head. The workflow resolver
supplies the PR merge-base rather than only the last commit. Git failures fail
checks; they never become an empty successful selection.

Rename detection is disabled for selection so a move contributes both its old
path and its destination. File-based checks inspect existing destination files.
Package-based checks load complete Go packages, including required imports.
Deleted files and rename sources still select their old package when other Go
files survive there, so removal of a referenced declaration cannot silently skip
package validation.

- Errcheck keeps its analyzers and reviewdog integration, selects changed
  non-test Go packages, and compares findings against the validated base.
  Shared module/tool configuration changes and unusual shell flag paths fall
  back to the existing full scope. Test-only changes remain covered by vet,
  rather than changing errcheck's existing `--tests=false` policy.
- Formatter checks selected provider Go files without `go mod tidy`, retains
  the existing goimports version, and propagates formatter/tool failures.
- Vet uses the validated range, including test-only package changes. Shared
  inputs select the full provider and any changed packages outside it.
- Consistency, attribute testing coverage, and TypeList coverage keep their
  original Go checker logic and full diff. The lightweight wrapper only avoids
  provider compilation when changes are clearly unrelated. All provider Go
  files, shared helpers, checker sources, and CI changes remain relevant.
- Documentation spelling and Terraform block formatting are file-scoped on
  ordinary PRs. Master and shared documentation configuration/tool changes
  retain their original full checks. Content and Markdown lint remain diff-based
  to avoid newly enforcing historical findings in unchanged pages.
  Link checks cover changed `.md` and `.markdown` files in `website/docs/r/`
  and `website/docs/d/`, including when shared inputs trigger the full checks.
  Changed pages retry on their own, so a transport reset no longer discards the
  pages already checked: each page makes at most three attempts when all its
  reported failures have no HTTP response and include a transient timeout,
  connection reset or DNS retry error. The selected pages keep their group
  retry, which also covers those network errors during the pinned checker
  download when no link status was emitted. Every attempt remains in the log.
  HTTP failures, non-network tool failures and failures after the last attempt
  still fail the check.

Older PR heads missing these wrappers use workflow fallbacks that execute the
previous checker instead of skipping it. Direct invocations of the existing Go
checkers and `scripts/vetcheck.sh` remain available.

Run `python3 -m unittest discover -s scripts/ci -p test_check_scope.py` for real
Git-history regression coverage. `smoke_ci_checks.py` additionally requires
Go, goimports, golangci-lint, and the documentation tools, and demonstrates both
success and deliberately rejected changes. The fork validation workflow pins
those tools and runs this smoke test without upstream self-hosted runners.

These changes do not remove Go dependency loading, and changes in the large
root provider package can still be expensive. They do not replace cloud
acceptance tests or expand the runtime schema checkers' existing capabilities.

## Code Integration Checks on ACube preproduction

`.aoneci/acctest-terraform-integration.yml` retains both job names and runs
`scripts/ci/acube-integration.py`. It freezes the complete Code change range,
imports head/base via full SHA, groups unique AccTests by package (concurrency 2),
and runs each affected documentation example with `hclAction=example` including
Import/generated config, deprecated attributes and cleanup. The two jobs report independently,
so an AccTest failure cannot hide the Example result. The YAML declares the MR
`accepted` event and master pushes. Provider paths include all of `alicloud/**`,
including shared test-support packages and fixtures. GitHub workflows are unchanged.

Example Import selection reads the candidate Provider's registered SDKv2 and Framework resources,
not a manually maintained unsupported-resource list. A resource without a callable
Importer is explicitly logged as `[SKIP] import <address>` and recorded in
`import-capabilities.json`; its original state and apply/destroy checks are kept.
Supported resources in the same example still undergo generated-config, zero-mutation
plan and import-apply checks. Unknown registrations, unreadable documentation, or
a resource whose docs declare `## Import` but whose Importer is missing fail closed.
The selection summary is not an execution PASS; inspect the subsequent import
phases and cleanup evidence. For example, the FC function example skips Import
only for its OSS object while still importing the function and OSS bucket.
The existing MaxCompute project generated-config exception remains explicit and
reasoned in the report: its product_type and is_logical fields are not restored
by import. This exception is separate from whether an Importer exists.
The ACK managed cluster (`alicloud_cs_managed_kubernetes`) carries the same
kind of exception: its optional `name_prefix`, `new_nat_gateway` and
`slb_internet_enabled` attributes keep schema defaults that Read never
restores, so a generated import config always drifts back to those defaults and
the zero-mutation plan cannot hold. The resource ACC import tests list the same
fields in `ImportStateVerifyIgnore`; examples embedding a cluster still verify
the import of their remaining supported resources.
The ECS instance (`alicloud_instance`) and network interface
(`alicloud_ecs_network_interface`) carry a validation-side exception:
`terraform plan -generate-config-out` emits both sides of their ConflictsWith
pairs (ipv4/ipv6 prefixes and addresses, secondary private IP counts) plus
range-validated zero values (`auto_renew_period`, `http_put_response_hop_limit`),
so the generated import config fails schema validation before the zero-mutation
plan can run. Their apply and destroy phases remain required; examples embedding
them still verify the import of their remaining supported resources.
The RDS account (`alicloud_rds_account`) joins the same exception list from the
opposite direction: its account password is a sensitive ExactlyOneOf group
(`account_password`, `account_password_wo`, `kms_encrypted_password`,
`password`) that the API never returns, so a generated import config always
leaves every member unset and the plan fails the "must be specified" validation
before a zero-mutation comparison is even possible. The resource ACC import
tests list the same fields in `ImportStateVerifyIgnore`; examples embedding an
account still verify the import of their remaining supported resources.
The ROS change set (`alicloud_ros_change_set`) joins the generated-config
exception list because its stack `parameters` are read as a sensitive set:
`-generate-config-out` redacts the required `parameter_value` inside generated
`parameters` blocks, so `import-plan` fails required-argument validation before
a zero-mutation comparison can run. Its apply and destroy phases remain
required, and examples embedding a change set still verify the import of their
remaining supported resources.
Framework resources whose schema has no top-level `id` attribute do not carry
one in Terraform state. Instead of reading a missing `id`, the selector
reconstructs their documented composite import ID from the state instance
through an explicit per-type rule and logs `[import-id] <address>` when it
does so. `alicloud_rds_postgres_extensions` uses its documented
`<db_instance_id>:<db_name>:<extension>[,<extension>...]` format with the
sorted, deduplicated `extensions` set from state. A resource without `id`,
without a registered composite-ID rule, or with an attribute that cannot be
represented in its import ID (including characters that would break the
generated quoted HCL string or trigger interpolation) still fails closed instead
of emitting an invalid import block.
Run `go test ./scripts/import` to check this selection against actual registration
and verify that missing/documented import capabilities cannot silently pass.

Configure the protected repository secret `ACUBE_PROVIDER_RUN_TOKEN` for
`https://acube.aliyun-inc.com`; cloud account keys stay in FC. The authenticated
capabilities check must pass before submissions. Deploy the compatible server and
isolated preproduction FC before enabling the YAML. Keep the ACube receipt IDs
and private `.acube-ci/` evidence; the same run, environment, plan and item return the original
receipt after lost responses or process restarts. A new CI Run is an explicit new
attempt. Do not rerun until the original cloud execution/cleanup is reconciled.

When publishing a result returns HTTP 409, CI checks the current execution
environment and revalidates the MR head and base. With the same identity, CI
retries the original result for up to five minutes. If the environment changed,
CI checks the MR revision again and runs the affected job once with fresh cloud
tasks and separate submission receipts. The original diagnostics remain under
`diagnostics/previous-environment/`. A stale MR revision or another environment
change ends the attempt. Use the latest revision's check to see its result.

ACC requires `accTestReuseQuery=complete-v1`. Each response declares its outcome:
`complete-v1` means the lookup completed; `partial-time-budget-v1` or
`partial-scan-limit-v1` means the lookup stopped but its returned case/task pairs
have already passed source, runner, result and newer-failure validation. CI keeps
those pairs. When the lookup reaches its time budget, CI queries the unresolved
cases in smaller groups, allowing up to five minutes to start follow-up queries.
It records `reuseQueryStatus` and submits only cases without verified receipts
after those queries. A partial result is not proof that the remaining cases have
no history.
The scan cap remains 1024 filtered candidates; scan-limit responses also carry
`X-AccTest-Reuse-Scan-Limit: 1024`. The configurable query budget defaults to 60
seconds, with a work cutoff at two thirds of that budget. Both soft and hard
budget cutoffs preserve only fully verified pairs; in-flight candidates are excluded.
Legacy `skipped-scan-limit-v1` and empty `skipped-time-budget-v1` remain supported.
Unknown response markers, malformed receipts and storage/runner failures fail closed.
Before delivery CI revalidates only the originally reused cases using the same
lookup. It retains the original task references and never silently reruns revoked
or unconfirmed evidence.
A query-stage failure is reported as not submitted, with the planned case count
and concrete cause, rather than an unexplained row of unknown execution counts.
Server fingerprint caching uses bounded local memory, optional environment-scoped
Redis entries with a seven-day TTL, and verified immutable OSS indexes. Redis reads
wait at most 300 ms and writes are asynchronous; cache failures fall back to OSS.
PASS/FAIL verdicts, revocation and runner identity are still verified live.
Safe lookups and fenced submissions retry transient 429/502/503/504 failures,
refused or dropped connections, timeouts, invalid HTTP status lines, and truncated
response bodies until ACube has been unavailable for five minutes in a row
(`UNAVAILABLE_WINDOW_SECONDS`), with delays growing to 20 seconds. This covers
preproduction redeploys while retaining the original
submission key and task receipt. Each call gets a new window; other HTTP
statuses and unfenced submissions fail at once.

Every terminal task prints a redacted result to the job log and appends the same
evidence to the Aone Markdown summary. Failures include the remote error, HCL
phases, cleanup status, unsuccessful AccTests and a bounded diagnostic excerpt
from remote stdout. Log download failures preserve the original task failure.
Both jobs publish only `.acube-ci/diagnostics/` as downloadable artifacts, even
when the check fails; original requests and signed download URLs remain private.

ACC logs and the CI Summary show total cases, confirmed reused cases and cases
assigned to this execution, both overall and by package, with original task IDs.
`diagnostics/acc-summary.json` contains the same counts. Query/revalidation errors
show an unconfirmed reuse count, never zero misses; assigned cases are not a PASS
count. Resume runs report the original split without counting it again.

SKIP, missing/duplicate cases, mismatched sources and unconfirmed cleanup fail
closed and remain visible. Neither a PlanOnly case nor top-level ACube success
proves complete acceptance. Required external prerequisites must be resolved or
explicitly accepted; this adapter does not silently waive them.

### ACC selection aligned with the agent workflow

New service file organization is checked by the Basic `ProviderLayout` job,
local quick checks and the ACC planner. See [layout rules and error repair](provider-layout.md)
for stable diagnostic codes, exact merge destinations and the internal/external
test-package exception. Historical layouts remain readable; filename prefixes
do not make helpers into resources in registered service packages.

The scope follows the workflow's
[shared test standard](https://code.alibaba-inc.com/terraflow/terraform-agent-workflow/blob/9a15deb6f798a2f46cfb8c5ff557e0eff635328e/skills/provider-resource-standards/references/test-standards.md#L185).
`accscope/main.go` and `accscope/layout.go` parse committed base/head Go declarations using only the Go
standard library. It does not load dependencies or compile Provider packages.
The CI adapter runs it with `GO111MODULE=off` and `GOWORK=off`, independently of
the candidate Provider's Go module/toolchain requirements.

- Resource/data-source implementation changes select the type's acceptance
  functions in its companion and supplemental test files, excluding separately
  implemented types. Sources and selectors retain their actual Go package.
- A test-only change selects newly added or changed `TestAcc*` declarations.
  Test helpers/config constants are followed transitively to their consumers;
  an unrelated case in the same file is not selected. A change confined to
  `TestUnit*` does not request cloud ACC. Changing TestMain/test initialization
  selects the package's acceptance cases.
- Shared production packages such as connectivity and tags do not seed ACC
  or document examples. Product helpers select consumers through resolved
  references. A filename prefix alone does not make a split helper a data source.
- Static product registration changes select the mapped factories in both
  snapshots. Unresolved mappings or changes to registration logic require review.
- Service changes follow declarations and method references in both snapshots,
  including removed call edges. Reached resource implementations select that
  type's cases and examples. Statically declared receiver types distinguish
  same-name methods. The analyzer follows tuple result positions, Framework
  Protocol 5/6 provider callbacks, and the resource/data-source Configure contracts.
- Shared test helpers in `_test.go` and `alicloud/acctest/` are traced across
  packages and import aliases. Literal package-relative fixture paths, including
  static `filepath.Join` arguments, select their actual consumers.
- Literal SDK sweeper registrations in a resource's companion test file select
  that registered resource. Other test initialization can affect its entire test
  binary. Exported internal test helpers are available to the same directory's
  external tests. Protocol methods on private mocks used exclusively by
  standalone unit tests stay within unit coverage.
- When helper or receiver impact stays ambiguous, `scope.fullPackages` records
  package fallbacks. If one unresolved source would select whole test suites in
  multiple service packages, or add unproven resource suites in a package with
  several resource owners, planning stops before cloud dispatch and reports the
  source and unresolved callers. Proven cross-service consumers still run.
  A changed TestMain or a general test initializer affects its own test binary.
  Test-only declarations stay within their directory.
  Production changes include transitive importers from both snapshots. A
  test-only import adds its test binary, and production importers contribute
  their resource examples. In-module imports outside the indexed tree are
  treated as possible indirect dependencies.
- Each expanded package needs PASS evidence for every frozen case. ACube
  revalidates eligible existing PASS receipts for the candidate and runs the
  remaining cases in batches of at most 500 per remote task. Missing, duplicate,
  skipped or failed results fail the job. Exact selections keep their existing reuse and
  skip behavior. A package-wide PASS establishes the result of the existing
  cases; requirements and assertions still receive their usual review.
- Removed acceptance cases, missing direct coverage, layout, unresolved
  registration, fixture and build constraints retain their own checks. Empty
  fallback suites and unbounded linkname effects still require review.

`.acube-ci/plan.json` records the exact cases, affected resource files, selection
reasons and blockers. A blocked plan writes `diagnostics/scope.json` and fails
before dispatching any cloud task. Test-only changes do not
automatically submit the resource's documentation examples. Scope regression
tests are part of `CI Adapter Regression`; they use synthetic source and real
local Git snapshots without cloud calls or Provider builds.

### Documentation scenes and source evidence

The documentation job follows the workflow's
[document example contract](https://code.alibaba-inc.com/terraflow/terraform-agent-workflow/blob/f614b8b7cfd0892dfb4c26325bb65347f1019a8e/skills/invoke-terraform-acc-test-remote/references/document-examples.md).
Direct documentation changes select changed scenes, assertions and declared
inputs. Implementation/service impact selects all scenes of the affected type.

For MR and master push runs, `CheckScope` in `ci/templates/provider-integration.yaml`
uses the pinned checker to compare the HCL blocks and linked Terraform sources
of edited Markdown pages. If those inputs are unchanged and no other example
trigger applies, it skips `DocsExampleTest` without starting a remote test. The log
marks wording as `NOT_VERIFIED` for independent QA. New, removed, renamed or
unparseable pages still select the job. Provider Docs Checks run independently.
Test-only changes continue to select ACC without selecting documentation lifecycles.

A deleted page requires review unless a single newly added page of the same
kind is in the affected implementation scope and differs only by the declared
Terraform type name. Neither page may have a scenario manifest. All examples
on the new page still run and both paths remain visible for wording review.

A self-contained HCL fence is one runnable scene and uses the standard
lifecycle, import and cleanup checks. A standalone identity `import` fence is
validated as documentation-only and does not create a cloud task. When identity
imports share a fence with a resource example, CI keeps the original source
evidence and removes only the identity import blocks from the execution copy.
ID-based import blocks remain unsupported. For grouped fences, linked HCL or adapted
inputs, review a version-1 JSON contract at
`ci/assets/document-examples/r/<resource>.json` (`d/<data_source>.json` for data
sources). The matching page is `website/docs/r/<resource>.html.markdown`. For
example, a shared Provider fence and two independent resource fences use cases
with blocks [1, 2] and [1, 3]. A change to the shared fence selects both.
Each case requires a unique id, 1-based HCL blocks, originalSha256, ready=true
and nonempty assertions. Each native assertion is {"id": "...", "check": "..."},
where check is lifecycle, import or cleanup. Other API/business assertions
remain blocked for QA rather than being inferred from native task success.
A case may instead declare a nonempty `documentationOnly` reason when its inputs
cannot be created by the provider (a pre-existing table, a provisioned account,
...). Such a fence stays syntax-checked and appears in the review report, but it
never becomes a lifecycle task, and the case must not declare mainTf, sourceFiles,
fixtures or assertions.

Example contract for a page whose first fence contains the complete scene:

```json
{
  "version": 1,
  "cases": [{
    "id": "basic",
    "blocks": [1],
    "originalSha256": "<SHA-256 of the exact first HCL fence contents>",
    "ready": true,
    "assertions": [
      {"id": "apply-and-converge", "check": "lifecycle"},
      {"id": "import-no-changes", "check": "import"},
      {"id": "destroy-and-empty-state", "check": "cleanup"}
    ]
  }]
}
```

Optional sourceFiles and fixtures contain literal tracked repository-relative
.tf/.hcl paths. The original scene is the selected fences, followed by sourceFiles,
joined in declared order with one newline. Its originalSha256 is SHA-256 of the
exact UTF-8 bytes (including original line endings). Fixtures are appended to the
test copy. Optional mainTf replaces the test copy after explicit adaptation; it
never replaces the original evidence. Dependencies shared across cases are
declared in every consuming case. Every extracted HCL fence and linked HCL
source must be accounted for. The full change range follows declared inputs,
including input-only edits, deletions and both paths of renames. CI triggers
include scenario contracts and all .tf/.hcl paths.

A directly changed scene that cannot be planned blocks the documentation job
with the source location and reason. Historical scenes selected indirectly
without a contract are reported as NOT_VERIFIED when they cannot run
independently. Existing explicit contracts still require full coverage and fresh
hashes. Missing AccTest cases block the acceptance job independently.
A page without executable examples needs an explicit version=1 contract with
cases=[] and a nonempty notApplicableReason. A removed page requires scope review.
Known unlabelled/indented HCL is blocked for explicit transcription into a
reviewable fenced/source-file scene.

Documentation may omit the alicloud provider source. The adapter fills in
`aliyun/alicloud` in the execution copy and records the adaptation diff. An
explicit source must be `aliyun/alicloud` or `registry.terraform.io/aliyun/alicloud`.
Published version constraints can remain in the
source, while the reviewed test mainTf must omit them or pin the mirror version
0.0.1 / = 0.0.1. Both configurations are checked separately. Extra/implicit
Providers, modules, remote state, required variables and file-dependent or obvious
placeholder inputs block. This conservative declaration parser is not a complete
HCL parser; readiness still requires review, followed by remote init/validate.

The private plan retains originalMainTf, source spans/hashes, fixture hashes,
adaptationDiff and failed scene records. Public diagnostics expose only hashes,
locations and native assertion results, with proseAssertions=NOT_VERIFIED.
Successful native evidence must match sourceId, binary SHA-256 and mainTf hash;
include every build/init/validate/plan/apply/second-plan/Import/destroy/state-list/
plan-after-destroy phase in order; show no Import mutations and confirmed
cleanup. Lifecycle PASS does not prove arbitrary wording or remote deletion
semantics. Such observations still need the workflow's independent QA/API evidence.

### ACC evidence reuse and recovery

Both server capability names remain supported: accTestCaseReuse=exact-source-v1
and accTestContentReuse=whole-source-and-comments-v1. The adapter queries
POST /acctest/reusable-cases with the full frozen candidate. The service decides
source equivalence and runner validity; changing executable source does not
become reusable merely because a case name is unchanged. A case independently
passing in a failed original batch may still be reused when the service returns
it; the adapter does not demand whole-batch success.

All hits create no task. Partial hits submit only missing cases and retain the
full candidateRequest, reduced request and original case-to-task references.
A fresh reuse lookup at completion must still prove every reused case valid;
revocation/query failure fails closed without an automatic rerun. Original and
current task references are recorded separately. Reuse diagnostics cover only
the reused subset; the remainder has its own native result.

The ACC key depends on the run, package and frozen ACC request, independently of
documentation inventory/rules. Documentation blockers do not prevent the ACC
job from querying reuse. Same-run recovery preserves the original subset and
receipt, including UNKNOWN submission intent, instead of recomputing a different
remainder. Reusing an output directory with different source/input identity is
rejected; retain the old evidence and use a new directory after reconciliation.

Run `python3 -m unittest discover -s scripts/ci -p 'test_acube_*.py'` for the
selection, document contract, native evidence and reuse/recovery regressions.

### Explicit remaining differences

- General production helper ambiguity uses the expanded suite above. Shared
  dependency or unrecognized registration changes still require review. A
  changed `go.mod` is treated as semantically unchanged — and the ACC scope is
  then derived from the ordinary call graph — only when `module`, `go`,
  `toolchain`, every `require` path and version, and the `replace`, `exclude`
  and `retract` sets are provably identical between the two revisions; comment
  edits and `// indirect` marker or directive position moves are the only
  tolerated differences. Unknown directives, parse anomalies and any
  byte-level `go.sum` difference keep the manual blocker, so the gate fails
  closed. Quoted tokens compare byte-for-byte, so two local paths differing
  only inside quotes stay a real change, and constructs the lexer does not
  support (escapes, raw strings, stray punctuation, duplicate entries, a `//`
  glued inside a token) count as parse anomalies; comments are only recognized
  at a token boundary, so a glued comment suffix cannot hide a version change.
- This is a source reference analysis, not a typed runtime call graph. Reaching a
  resource implementation conservatively selects its type's tests; it cannot
  prove which lifecycle steps exercise a changed branch. Factory/interface
  dispatch, reflection, generated/build-specific code, package initialization and
  dynamically constructed fixture paths may require manual impact review.
  Nonstandard naming/layout or dynamic test discovery is not silently expanded
  to all Provider resources.
- Arbitrary prose assertions, negative examples, business outputs and remote
  deletion semantics require QA/API observations. CI validates the declared
  native checks and records the remaining semantic scope as NOT_VERIFIED;
  it cannot establish those facts from lifecycle phases alone.
- ACube preproduction, fixed case concurrency 2, server-authoritative source
  equivalence/reuse, log-warning policy and trigger events remain platform differences.
  A CI success is not the workflow's independent QA acceptance or merge approval.

#### RocketMQ subscription acceptance

The two `basic4128` subscription cases stay in the complete plan. The adapter
submits ordinary cases with concurrency 2, then submits these two as a separate
serial batch. It requires `rocketmq-refund-v1` release receipts for both cases in
addition to native case-level PASS; SKIP and a merely accepted refund cannot pass.
The preproduction runner must enable the verified test account and the matching
Provider test-only cleanup hook. Production subscription deletion and existing
GitHub workflows are unchanged. Recovery uses the private task-specific cleanup
intent after the original FC invocation has stopped, without replaying the test.
