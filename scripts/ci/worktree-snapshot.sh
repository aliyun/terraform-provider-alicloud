#!/usr/bin/env bash

# Print a commit that captures the tracked and untracked working-tree changes.
# The snapshot is written through a temporary Git index, so it never touches
# the real index, the working tree or the stash list, and it works where
# `git stash create` cannot merge a prepared CI worktree.

set -euo pipefail

index="$(mktemp)"
rm -f "$index"
trap 'rm -f "$index"' EXIT

GIT_INDEX_FILE="$index" git read-tree HEAD
GIT_INDEX_FILE="$index" git add -A
tree="$(GIT_INDEX_FILE="$index" git write-tree)"
if [[ -z "$tree" ]]; then
	echo "worktree-snapshot: git write-tree returned no tree" >&2
	exit 1
fi

git -c user.name=worktree-snapshot -c user.email=worktree-snapshot@example.invalid \
	commit-tree "$tree" -p HEAD -m "worktree snapshot"