#!/usr/bin/env bash
# bin/release --dry-run checks its preconditions and changes nothing.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
tmp="$(mktemp -d)"
cleanup_test_tmp() { rm -rf "${tmp}"; }
trap cleanup_test_tmp EXIT
pass() { echo "[PASS] $1"; }
fail() { echo "[FAIL] $1" >&2; exit 1; }

export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
mkdir -p "${tmp}/repo/bin" "${tmp}/tools"
cp -R "${REPO_ROOT}/bin/release" "${REPO_ROOT}/bin/changelog" "${REPO_ROOT}/bin/lib" "${tmp}/repo/bin/"
for c in lint test; do printf '#!/bin/sh\nexit 0\n' > "${tmp}/repo/bin/${c}"; done
printf '#!/bin/sh\nexit 0\n' > "${tmp}/tools/gh"
chmod +x "${tmp}"/repo/bin/lint "${tmp}"/repo/bin/test "${tmp}/tools/gh"
export PATH="${tmp}/tools:${PATH}"
cd "${tmp}/repo"
printf '# Changelog\n\n## [Unreleased]\n\n- Example.\n' > CHANGELOG.md
git init -q -b main
git config user.name test
git config user.email test@example.invalid
git add . && git commit -qm "feat: fixture"
git init -q --bare "${tmp}/origin.git"
git remote add origin "${tmp}/origin.git"
git push -q origin main

out="$(bin/release --dry-run)"
case "${out}" in *"Release v0.1.0"*"git push --atomic origin main"*) ;; *) fail "dry-run plan: ${out}" ;; esac
[[ -z "$(git status --porcelain)$(git tag)" ]] || fail "dry-run changed the repo"
pass "dry-run prints the plan and changes nothing"

printf '# Changelog\n\n## [Unreleased]\n' > CHANGELOG.md
git commit -qam "docs: empty notes" && git push -q origin main
if bin/release --dry-run >/dev/null 2>&1; then fail "released with empty notes"; fi
pass "refuses empty [Unreleased] notes"
