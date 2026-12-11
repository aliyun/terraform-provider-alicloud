#!/usr/bin/env bash

# Run the retry-policy guard for the local pre-PR quick entry.
#
# The head under judgement is HEAD for a clean worktree, otherwise a snapshot
# commit that captures tracked and untracked working-tree changes. The
# snapshot is written through a temporary Git index, so it never touches the
# real index, the working tree or the stash list, and it also works where
# `git stash create` cannot merge a prepared worktree.
#
# A dirty worktree that cannot be snapshotted is an error: falling back to
# HEAD would let uncommitted violations pass the gate, which is the failure
# mode this entry exists to prevent.
#
# Usage: retry-quick-gate.sh <comparison-base>

set -euo pipefail

base="${1:-}"
script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ -z "$base" ]]; then
	echo "retry-quick-gate: no comparison base available, skipping"
	exit 0
fi
if ! base="$(git rev-parse --verify "${base}^{commit}" 2>/dev/null)"; then
	echo "retry-quick-gate: comparison base is not a commit: $1" >&2
	exit 1
fi

snapshot_worktree() {
	bash "$script_dir/worktree-snapshot.sh"
}

head="$(git rev-parse --verify 'HEAD^{commit}')"
if [[ -n "$(git status --porcelain)" ]]; then
	if ! snapshot="$(snapshot_worktree)" || [[ -z "$snapshot" ]]; then
		echo "retry-quick-gate: unable to snapshot the dirty worktree for the retry guard" >&2
		echo "  tracked changes exist and could not be written to a temporary index commit." >&2
		echo "retry-quick-gate: commit or stash the changes, then rerun ci-check-quick." >&2
		exit 1
	fi
	head="$snapshot"
fi

if [[ "$base" = "$head" ]]; then
	echo "retry-quick-gate: no diff against the comparison base"
	exit 0
fi

DIFF_BASE="$base" DIFF_HEAD="$head" bash "$script_dir/retry-policy-guard.sh"