#!/usr/bin/env bash

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/.." && pwd)"
cd "${repo_root}"

failures=0

fail() {
  echo "ERROR: $*" >&2
  failures=$((failures + 1))
}

require_file() {
  if [[ ! -f "$1" ]]; then
    fail "required governance artifact is missing: $1"
  fi
}

check_required_artifacts() {
  local required=(
    "spec.md"
    "implement-plan.md"
    "AGENTS.md"
    "CONTRIBUTING.md"
    "api/openapi.yaml"
    "docs/architecture/api-conventions.md"
    "docs/architecture/authorization-matrix.md"
    "docs/architecture/compliance-checklist.md"
    "docs/architecture/domain-glossary.md"
    "docs/architecture/requirements-traceability.md"
    "docs/decisions/README.md"
    ".github/pull_request_template.md"
  )

  local file
  for file in "${required[@]}"; do
    require_file "${file}"
  done
}

check_test_locations() {
  local file

  while IFS= read -r file; do
    [[ -z "${file}" ]] && continue
    fail "Go test must live under tests/: ${file}"
  done < <(find . -type f -name '*_test.go' ! -path './tests/*' ! -path './.git/*' ! -path '*/node_modules/*' ! -path '*/dist/*' -print)

  while IFS= read -r file; do
    [[ -z "${file}" ]] && continue
    fail "frontend test must live under tests/: ${file}"
  done < <(find . -type f \( -name '*.test.ts' -o -name '*.test.tsx' -o -name '*.spec.ts' -o -name '*.spec.tsx' \) ! -path './tests/*' ! -path './.git/*' ! -path '*/node_modules/*' ! -path '*/dist/*' -print)

  while IFS= read -r file; do
    [[ -z "${file}" ]] && continue
    fail "test fixture/fake/mock must live under tests/fixtures or tests/helpers: ${file}"
  done < <(find cmd internal web/src -type f \( -iname '*fixture*' -o -iname '*fake*' -o -iname '*mock*' \) 2>/dev/null || true)
}

check_production_test_imports() {
  local roots=()
  local root
  for root in cmd internal web/src; do
    [[ -d "${root}" ]] && roots+=("${root}")
  done

  [[ ${#roots[@]} -eq 0 ]] && return

  local matches
  matches="$(rg -n --glob '*.go' --glob '*.ts' --glob '*.tsx' --glob '*.js' --glob '*.jsx' "(^|[\"'])[^\"']*(/tests/|tests/)" "${roots[@]}" 2>/dev/null || true)"
  if [[ -n "${matches}" ]]; then
    fail "production code imports or references tests/:"
    echo "${matches}" >&2
  fi
}

check_backend_boundaries() {
  if [[ -d internal ]]; then
    local forbidden_dirs
    forbidden_dirs="$(find internal -type d \( -name utils -o -name common -o -name helpers \) -print 2>/dev/null || true)"
    if [[ -n "${forbidden_dirs}" ]]; then
      fail "generic production package detected; move behavior to an owning domain/platform package:"
      echo "${forbidden_dirs}" >&2
    fi

    local transport_sql
    transport_sql="$(find internal -type f -path '*/transport/*' -name '*.go' -print0 2>/dev/null | xargs -0 -r rg -n -i '\b(select|insert[[:space:]]+into|update[[:space:]]+[a-z_]|delete[[:space:]]+from)\b' 2>/dev/null || true)"
    if [[ -n "${transport_sql}" ]]; then
      fail "SQL-like statement detected in transport layer:"
      echo "${transport_sql}" >&2
    fi
  fi
}

check_frontend_rules() {
  [[ -d web/src ]] || return 0

  local icon_imports
  icon_imports="$(rg -n --glob '*.ts' --glob '*.tsx' --glob '*.js' --glob '*.jsx' "(from|require\\()[[:space:]]*[\"'](react-icons|@heroicons|@mui/icons-material|material-icons|phosphor-react)" web/src 2>/dev/null || true)"
  if [[ -n "${icon_imports}" ]]; then
    fail "icon library outside Lucide detected:"
    echo "${icon_imports}" >&2
  fi
}

check_migrations() {
  [[ -d db/migrations ]] || return 0

  local duplicate_prefixes
  duplicate_prefixes="$(find db/migrations -maxdepth 1 -type f -name '*.sql' -printf '%f\n' | sed -E 's/^([0-9]+).*/\1/' | sort | uniq -d)"
  if [[ -n "${duplicate_prefixes}" ]]; then
    fail "duplicate migration version prefix detected: ${duplicate_prefixes}"
  fi
}

check_openapi() {
  if ! command -v python3 >/dev/null 2>&1; then
    fail "python3 is required to run the WP-00 OpenAPI structure check"
    return
  fi

  if ! python3 -c 'import yaml' >/dev/null 2>&1; then
    fail "PyYAML is required to run the WP-00 OpenAPI structure check; WP-01 must replace/augment this with a full OpenAPI linter"
    return
  fi

  if ! python3 - <<'PY'
import pathlib
import sys
import yaml

path = pathlib.Path("api/openapi.yaml")
try:
    document = yaml.safe_load(path.read_text(encoding="utf-8"))
except Exception as exc:
    print(f"OpenAPI YAML parse failed: {exc}", file=sys.stderr)
    raise SystemExit(1)

if document.get("openapi") != "3.1.0":
    print("OpenAPI version must be 3.1.0", file=sys.stderr)
    raise SystemExit(1)

required_tags = {
    "Health", "Identity", "Workspace", "Clients", "Jobs", "Candidates",
    "Applications", "Assessments", "Interviews", "AI", "Search", "Reports",
    "Files", "Notifications", "Audit",
}
actual_tags = {tag.get("name") for tag in document.get("tags", [])}
missing_tags = required_tags - actual_tags
if missing_tags:
    print(f"OpenAPI tags missing: {sorted(missing_tags)}", file=sys.stderr)
    raise SystemExit(1)

for required_path in ("/health/live", "/health/ready"):
    if required_path not in document.get("paths", {}):
        print(f"OpenAPI path missing: {required_path}", file=sys.stderr)
        raise SystemExit(1)

required_schemes = {"staffSession", "candidateMagicToken"}
schemes = set(document.get("components", {}).get("securitySchemes", {}))
if not required_schemes.issubset(schemes):
    print(f"OpenAPI security schemes missing: {sorted(required_schemes - schemes)}", file=sys.stderr)
    raise SystemExit(1)

refs = []
def collect(node):
    if isinstance(node, dict):
        if "$ref" in node:
            refs.append(node["$ref"])
        for value in node.values():
            collect(value)
    elif isinstance(node, list):
        for value in node:
            collect(value)

collect(document)
for ref in refs:
    if not ref.startswith("#/"):
        continue
    current = document
    for part in ref[2:].split("/"):
        part = part.replace("~1", "/").replace("~0", "~")
        if not isinstance(current, dict) or part not in current:
            print(f"Unresolved local OpenAPI ref: {ref}", file=sys.stderr)
            raise SystemExit(1)
        current = current[part]
PY
  then
    fail "OpenAPI structure validation failed"
  fi
}

check_required_artifacts
check_test_locations
check_production_test_imports
check_backend_boundaries
check_frontend_rules
check_migrations
check_openapi

if [[ ${failures} -ne 0 ]]; then
  echo "Architecture compliance failed with ${failures} issue(s)." >&2
  exit 1
fi

echo "Architecture compliance checks passed."
