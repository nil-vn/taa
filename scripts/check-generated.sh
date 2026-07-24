#!/usr/bin/env bash

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="${QUALITY_REPO_ROOT:-$(cd "${script_dir}/.." && pwd)}"
cd "${repo_root}"

has_go_generators=false
if rg -l --glob '*.go' '^//go:generate[[:space:]]' cmd internal >/dev/null 2>&1; then
  has_go_generators=true
fi

has_sqlc_inputs=false
if find db/migrations -maxdepth 1 -type f -name '*.sql' -print -quit | grep -q . \
  && find db/queries -maxdepth 1 -type f -name '*.sql' -print -quit | grep -q .; then
  has_sqlc_inputs=true
fi

if [[ "${has_go_generators}" == false && "${has_sqlc_inputs}" == false ]]; then
  echo "Generated-code freshness check skipped: no generator inputs yet"
  exit 0
fi

if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "Generated-code freshness check requires a Git worktree" >&2
  exit 1
fi

worktree_fingerprint() {
  git diff --binary --no-ext-diff
  git diff --binary --no-ext-diff --cached
  while IFS= read -r filename; do
    sha256sum "${filename}"
  done < <(git ls-files --others --exclude-standard)
}

before_fingerprint="$(worktree_fingerprint)"
make --no-print-directory generate
after_fingerprint="$(worktree_fingerprint)"

if [[ "${before_fingerprint}" != "${after_fingerprint}" ]]; then
  echo "Generated code is stale; run 'make generate' and commit the result" >&2
  git status --short >&2
  exit 1
fi

echo "Generated-code freshness checks passed."
