#!/usr/bin/env bash

# Fixture tests for scripts/ci/worktree-snapshot.sh.

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

die() {
	echo "FAIL: $*" >&2
	exit 1
}

setup_repo() {
	local repository="$1"
	mkdir -p "$repository/scripts/ci"
	cp "$script_dir/worktree-snapshot.sh" "$repository/scripts/ci/worktree-snapshot.sh"
	git init -q -b master "$repository"
	git -C "$repository" config core.hooksPath /dev/null
	git -C "$repository" config user.name "Worktree Snapshot Test"
	git -C "$repository" config user.email "worktree-snapshot-test@example.invalid"
	printf 'tracked base\n' >"$repository/tracked.txt"
	git -C "$repository" add .
	git -C "$repository" commit -q -m base
}

snapshot() {
	local repository="$1"
	(cd "$repository" && bash scripts/ci/worktree-snapshot.sh)
}

diff_names() {
	local repository="$1"
	local base="$2"
	local head="$3"
	git -C "$repository" diff --name-only "$base" "$head" --
}

test_clean_tree_snapshot_matches_head() {
	local repository="$1/clean"
	setup_repo "$repository"
	local base snapshot_commit
	base="$(git -C "$repository" rev-parse HEAD)"
	snapshot_commit="$(snapshot "$repository")"
	[[ -n "$snapshot_commit" ]] || die "clean tree should still produce a snapshot commit"
	[[ -z "$(diff_names "$repository" "$base" "$snapshot_commit")" ]] ||
		die "clean tree snapshot should not differ from HEAD"
}

test_dirty_and_untracked_changes_are_captured() {
	local repository="$1/dirty"
	setup_repo "$repository"
	local base snapshot_commit names
	base="$(git -C "$repository" rev-parse HEAD)"
	printf 'tracked changed\n' >"$repository/tracked.txt"
	printf 'untracked new\n' >"$repository/untracked.txt"

	snapshot_commit="$(snapshot "$repository")"
	names="$(diff_names "$repository" "$base" "$snapshot_commit")"
	[[ "$names" == *tracked.txt* ]] || die "tracked change missing from snapshot: $names"
	[[ "$names" == *untracked.txt* ]] || die "untracked file missing from snapshot: $names"

	# The real index and worktree are untouched by the temporary index.
	[[ -z "$(git -C "$repository" diff --cached --name-only)" ]] ||
		die "snapshot must not stage changes in the real index"
	[[ -f "$repository/untracked.txt" ]] || die "snapshot must not remove the untracked file"
}

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT

test_clean_tree_snapshot_matches_head "$tmp_dir"
test_dirty_and_untracked_changes_are_captured "$tmp_dir"

echo "worktree-snapshot tests: all passed"