#!/usr/bin/env bash
set -euo pipefail

# Verify engine/verified/lean/impl directly via go2lean:
#  1. Audit zero //lean:trusted, zero sorry, zero custom axioms in impl_proofs.lean.
#  2. Run `go2lean check ./engine/verified/lean/impl` (regenerates model,
#     builds all 25 Lean 4 proofs, and runs Lean's strict axiom/sorry checker).
#  3. Run `go2lean needs ./engine/verified/lean/impl` to verify 0 unmodeled/unsupported constructs.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

export PATH="$(go env GOPATH)/bin:$HOME/.elan/bin:$PATH"

if ! command -v go2lean >/dev/null 2>&1; then
  echo "ERROR: go2lean not found in PATH." >&2
  echo "Install with: git clone --depth=1 https://github.com/kitproj/go2lean.git /tmp/go2lean && (cd /tmp/go2lean && go install ./cmd/go2lean)" >&2
  exit 1
fi

echo "==> Auditing engine/verified/lean/impl for zero //lean:trusted / sorry / custom axioms"
if grep -rnE '//lean:trusted' engine/verified/lean/impl/*.go; then
  echo "ERROR: //lean:trusted is forbidden in engine/verified/lean/impl" >&2
  exit 1
fi
if sed 's/--.*//' engine/verified/lean/impl/impl_proofs.lean | grep -nE '\b(sorry|admit|axiom)\b'; then
  echo "ERROR: sorry/admit/axiom is forbidden in impl_proofs.lean" >&2
  exit 1
fi

echo "==> Running go2lean check ./engine/verified/lean/impl"
go2lean check ./engine/verified/lean/impl

echo "==> Running go2lean needs ./engine/verified/lean/impl"
go2lean needs ./engine/verified/lean/impl

echo "PASS: engine/verified/lean/impl verified (25 contracts, 0 sorry, 0 trusted, 0 custom axioms)."
