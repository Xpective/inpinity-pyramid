#!/usr/bin/env bash
# SC.1b reference baseline only. Never writes INPINITY state or go.mod.
set -euo pipefail
export GOWORK=off GOENV=off GOTOOLCHAIN=local
export GOFLAGS=-mod=readonly
export GIT_TERMINAL_PROMPT=0
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
[[ $(go env GOVERSION) == go1.26.12 ]] || { echo 'Go 1.26.12 required' >&2; exit 1; }
revision=1c66b7619e68d300c69127c7db9697f4ace9eee9
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
export HOME="$scratch/home" GOPATH="$scratch/gopath" GOCACHE="$scratch/gocache"
mkdir -p "$HOME" "$GOPATH" "$GOCACHE"
unset GOMODCACHE GOPRIVATE GONOPROXY GONOSUMDB GOINSECURE
export GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org
repo="$scratch/reference"
git init -q "$repo"
git -C "$repo" -c protocol.file.allow=never fetch --depth 1 https://github.com/cosmos/evm.git "$revision"
git -C "$repo" checkout --detach FETCH_HEAD
[[ $(git -C "$repo" rev-parse HEAD) == "$revision" ]]
[[ $(git -C "$repo" rev-parse HEAD:go.mod) == 97ae0ec1561867c32f6ca1fc5eea1a456a7c5272 ]]
[[ $(git -C "$repo" rev-parse HEAD:evmd/go.mod) == 9dbd6cea15fcaebff5e7ec59c2482bdfaef6fc04 ]]
(
  cd "$repo"
  go mod verify
  go test -count=1 -timeout 10m ./x/vm/statedb ./x/vm/runner ./x/vm/wrappers
)
(
  cd "$repo/evmd"
  go mod verify
  go build -trimpath -o "$scratch/evmd" ./cmd/evmd
  go version -m "$scratch/evmd"
  "$scratch/evmd" version --long
  go test -count=1 -timeout 20m -v -run '^Test(KeeperTestSuite|NestedEVMExtensionCallSuite|MsgEthereumTxDispatchedByAnotherMsg)
)
git -C "$repo" diff --exit-code -- go.mod go.sum evmd/go.mod evmd/go.sum
printf '%s\n' 'SC.1b upstream reference only; INPINITY runtime and production readiness not verified.'
 ./tests/integration
  go test -count=1 -timeout 10m -v -run '^TestBalanceHandlerTestSuite
)
git -C "$repo" diff --exit-code -- go.mod go.sum evmd/go.mod evmd/go.sum
printf '%s\n' 'SC.1b upstream reference only; INPINITY runtime and production readiness not verified.'
 ./tests/integration/balance_handler
)
git -C "$repo" diff --exit-code -- go.mod go.sum evmd/go.mod evmd/go.sum
printf '%s\n' 'SC.1b upstream reference only; INPINITY runtime and production readiness not verified.'
