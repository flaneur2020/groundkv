#!/usr/bin/env bash
set -euo pipefail

# Verify engine/verified/gobra/impl directly via ETH Zurich's Gobra:
#  1. Audit zero `assume` / `trusted` / `admit` bypasses in Gobra comment annotations.
#  2. Run Gobra (Viper/Silicon + Z3) on all 5 annotated kernel files:
#     types.go, protocol.go, freelist.go, codec.go, btree.go.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

GOBRA_HOME="${GOBRA_HOME:-$HOME/.local/gobra}"
GOBRA_JAR="${GOBRA_JAR:-$GOBRA_HOME/server/server.jar}"
Z3_EXE="${Z3_EXE:-$GOBRA_HOME/z3/bin/z3}"

if [ ! -f "$GOBRA_JAR" ]; then
  echo "ERROR: Gobra jar not found at $GOBRA_JAR" >&2
  echo "Install GobraToolsLinux.zip (v3.1.2) from https://github.com/viperproject/gobra-ide/releases into $GOBRA_HOME" >&2
  exit 1
fi
if [ ! -x "$Z3_EXE" ]; then
  echo "ERROR: Z3 binary not found or not executable at $Z3_EXE" >&2
  exit 1
fi

KERNEL_FILES=(
  engine/verified/gobra/impl/types.go
  engine/verified/gobra/impl/protocol.go
  engine/verified/gobra/impl/freelist.go
  engine/verified/gobra/impl/codec.go
  engine/verified/gobra/impl/btree.go
)

echo "==> Auditing engine/verified/gobra/impl for zero assume / trusted / admit bypasses"
if grep -rnE '(//\s*@|/\*@).*(\bassume\b|\btrusted\b|\badmit\b)' "${KERNEL_FILES[@]}"; then
  echo "ERROR: assume/trusted/admit is forbidden in Gobra-verified kernel" >&2
  exit 1
fi

echo "==> Running Gobra (Viper/Z3) on ${#KERNEL_FILES[@]} kernel files"
Z3_EXE="$Z3_EXE" java -Xss128m -cp "$GOBRA_JAR" viper.gobra.GobraRunner -i "${KERNEL_FILES[@]}"
rm -f logger.log

echo "PASS: engine/verified/gobra/impl verified by Gobra (0 errors, 0 assume/trusted)."
