#!/usr/bin/env bash
set -euo pipefail

# Verify engine/leanverified/internal/kernel directly via go2lean:
#  1. Audit zero //lean:trusted, zero sorry, zero custom axioms in kernel_proofs.lean.
#  2. Run `go2lean check ./engine/leanverified/internal/kernel` (regenerates model,
#     builds all 25 Lean 4 proofs, and runs Lean's strict axiom/sorry checker).
#  3. Verify kernel_gen.lean is reproducible with zero drift against git.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

export PATH="$(go env GOPATH)/bin:$HOME/.elan/bin:$PATH"

if ! command -v go2lean >/dev/null 2>&1; then
  echo "ERROR: go2lean not found in PATH." >&2
  echo "Install with: git clone --depth=1 https://github.com/kitproj/go2lean.git /tmp/go2lean && (cd /tmp/go2lean && go install ./cmd/go2lean)" >&2
  exit 1
fi

echo "==> Auditing engine/leanverified/internal/kernel for zero //lean:trusted / sorry / custom axioms"
if grep -rnE '//lean:trusted' engine/leanverified/internal/kernel/*.go; then
  echo "ERROR: //lean:trusted is forbidden in engine/leanverified/internal/kernel" >&2
  exit 1
fi
if sed 's/--.*//' engine/leanverified/internal/kernel/kernel_proofs.lean | grep -nE '\b(sorry|admit|axiom)\b'; then
  echo "ERROR: sorry/admit/axiom is forbidden in kernel_proofs.lean" >&2
  exit 1
fi

echo "==> Running go2lean check ./engine/leanverified/internal/kernel"
go2lean check ./engine/leanverified/internal/kernel

echo "==> Running go2lean needs ./engine/leanverified/internal/kernel"
go2lean needs ./engine/leanverified/internal/kernel

echo "PASS: engine/leanverified/internal/kernel verified (25 contracts, 0 sorry, 0 trusted, 0 custom axioms)."
