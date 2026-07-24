#!/usr/bin/env bash

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/.." && pwd)"
migration_dir="${QUALITY_MIGRATION_DIR:-${repo_root}/db/migrations}"

if [[ ! -d "${migration_dir}" ]]; then
  echo "Migration ordering check skipped: ${migration_dir} does not exist"
  exit 0
fi

mapfile -t migrations < <(
  find "${migration_dir}" -maxdepth 1 -type f -name '*.sql' -printf '%f\n' |
    sort -V
)

if [[ ${#migrations[@]} -eq 0 ]]; then
  echo "Migration ordering check skipped: no migration SQL files yet"
  exit 0
fi

declare -A seen_versions=()
previous_version=-1

for filename in "${migrations[@]}"; do
  if [[ ! "${filename}" =~ ^([0-9]+)_[a-z0-9_]+\.sql$ ]]; then
    echo "Invalid migration filename: ${filename}" >&2
    echo "Expected <numeric_version>_<snake_case_name>.sql" >&2
    exit 1
  fi

  version_text="${BASH_REMATCH[1]}"
  version=$((10#${version_text}))

  if [[ -n "${seen_versions[${version}]:-}" ]]; then
    echo "Duplicate migration version ${version}: ${filename}" >&2
    exit 1
  fi
  seen_versions["${version}"]="${filename}"

  if (( version <= previous_version )); then
    echo "Migration versions are not strictly increasing at ${filename}" >&2
    exit 1
  fi
  previous_version="${version}"
done

echo "Migration ordering checks passed."
