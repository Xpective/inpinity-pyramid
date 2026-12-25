#!/usr/bin/env bash
# SC.1b reference baseline only. Never writes INPINITY state or go.mod.
set -euo pipefail
export GOWORK=off GOENV=off GOTOOLCHAIN=local
# Keep downloaded module directories removable inside the disposable cache.
export GOFLAGS='-mod=readonly -modcacherw'
export GIT_TERMINAL_PROMPT=0
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
[[ $(go env GOVERSION) == go1.26.12 ]] || { echo 'Go 1.26.12 required' >&2; exit 1; }
fixture="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)/fixtures/evm_signed_lab_test.go.txt"
[[ -f "$fixture" ]]
revision=1c66b7619e68d300c69127c7db9697f4ace9eee9
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
export HOME="$scratch/home" GOPATH="$scratch/gopath" GOCACHE="$scratch/gocache" TMPDIR="$scratch/tmp"
mkdir -p "$HOME" "$GOPATH" "$GOCACHE" "$TMPDIR"
unset GOMODCACHE GOPRIVATE GONOPROXY GONOSUMDB GOINSECURE
export GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org
repo="$scratch/reference"
git init -q "$repo"
git -C "$repo" -c protocol.file.allow=never fetch --depth 1 https://github.com/cosmos/evm.git "$revision"
git -C "$repo" checkout --detach FETCH_HEAD
[[ $(git -C "$repo" rev-parse HEAD) == "$revision" ]]
[[ $(git -C "$repo" rev-parse HEAD:go.mod) == 97ae0ec1561867c32f6ca1fc5eea1a456a7c5272 ]]
[[ $(git -C "$repo" rev-parse HEAD:evmd/go.mod) == 9dbd6cea15fcaebff5e7ec59c2482bdfaef6fc04 ]]
if [[ -n "${INPINITY_EVM_DEPENDENCY_REPORT:-}" ]]; then
  scripts_dir="$(dirname -- "$fixture")/.."
  python3 "$scripts_dir/evm_dependency_review.py" "$scripts_dir/../go.mod" "$repo/evmd/go.mod" > "$INPINITY_EVM_DEPENDENCY_REPORT"
fi

# A missing or skipped named test must not be interpreted as a pass.
run_named() {
  local package=$1 filter=$2 timeout=$3 report=$4
  shift 4
  go test -tags=test -count=1 -timeout "$timeout" -v -run "$filter" "$package" | tee "$report"
  local name
  for name in "$@"; do
    grep -Fq -- "--- PASS: $name (" "$report"
  done
}
(
  cd "$repo"
  go mod verify
  go test -tags=test -count=1 -timeout 10m ./x/vm/statedb ./x/vm/runner ./x/vm/wrappers
)
# Only a temporary upstream checkout receives this test. Never install it
# into the INPINITY daemon or change either project's pinned dependency files.
target="$repo/evmd/tests/integration/inpinity_signed_lab_test.go"
[[ ! -e "$target" ]]
cp -- "$fixture" "$target"
# Copy the actual INPINITY oracle, changing ONLY its package declaration.
# No source modifications in the working tree or dependency changes.
oracle_dir="$(dirname -- "$fixture")/../../offchain/monetary"
for name in evm_supply_review.go evm_balance_plan.go evm_execution_boundary.go; do
  src="$oracle_dir/$name"
  dst="$repo/evmd/tests/integration/inpinity_$name"
  [[ -f "$src" && ! -e "$dst" ]]
  [[ $(head -n 1 "$src") == 'package monetary' ]]
  sed '1s/^package monetary$/package integration/' "$src" > "$dst"
done

(
  cd "$repo/evmd"
  go mod verify
  go build -trimpath -o "$scratch/evmd" ./cmd/evmd
  go version -m "$scratch/evmd"
  "$scratch/evmd" version --long
  run_named ./tests/integration '^Test(KeeperTestSuite|NestedEVMExtensionCallSuite|MsgEthereumTxDispatchedByAnotherMsg)$' 20m "$scratch/suites.log" TestKeeperTestSuite TestNestedEVMExtensionCallSuite TestMsgEthereumTxDispatchedByAnotherMsg
  run_named ./tests/integration/balance_handler '^TestBalanceHandlerTestSuite$' 10m "$scratch/balance.log" TestBalanceHandlerTestSuite
  run_named ./tests/integration '^TestInpinity(SignedBytecodeReference|OrderedRuntimeBoundary)$' 10m "$scratch/signed.log" TestInpinitySignedBytecodeReference TestInpinityOrderedRuntimeBoundary
)
git -C "$repo" diff --exit-code -- go.mod go.sum evmd/go.mod evmd/go.sum
printf '%s\n' 'SC.1b upstream reference only; INPINITY runtime and production readiness not verified.'
