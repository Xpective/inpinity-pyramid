#!/usr/bin/env bash
# Disposable native source build candidate; never modifies tracked module
# files, registers an EVM message or starts the daemon.
set -euo pipefail
export GOWORK=off GOENV=off GOTOOLCHAIN=local GIT_TERMINAL_PROMPT=0
export GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org
unset GOPRIVATE GONOPROXY GONOSUMDB GOINSECURE GOFLAGS
[[ $(go env GOVERSION) == go1.26.12 ]]
root="$(git -C "$(dirname -- "${BASH_SOURCE[0]}")" rev-parse --show-toplevel)"
revision="$(git -C "$root" rev-parse HEAD)"
[[ "$revision" == "${GITHUB_SHA:-$revision}" ]]
[[ -z $(git -C "$root" status --porcelain --untracked-files=no) ]]
out="$(realpath -m -- "$1")"
[[ "$out" != "$root" && "$out" != "$root/"* ]]
mkdir -p "$out"
scratch="$(mktemp -d)"
trap 'rm -rf -- "$scratch"' EXIT
git -C "$root" archive "$revision" chain | tar -xf - -C "$scratch"
cd "$scratch/chain"
export GOPATH="$scratch/gopath" GOMODCACHE="$scratch/gopath/pkg/mod" GOCACHE="$scratch/gocache"
export GOFLAGS=-modcacherw
go mod edit -go=1.26.12 -require=github.com/ethereum/go-ethereum@v1.17.8 \
  -replace=github.com/ethereum/go-ethereum=github.com/cosmos/go-ethereum@v1.17.2-cosmos-0
# Dependency resolution is explicitly permitted only in this scratch tree.
go list -mod=mod -tags=inpinity_evm_candidate -test -deps ./app > "$out/candidate-packages.txt"
go mod verify
go list -mod=readonly -m -json all > "$out/candidate-modules.json"
python3 - "$out/candidate-modules.json" <<'PY'
import json
import sys
from pathlib import Path
raw = Path(sys.argv[1]).read_text()
decoder = json.JSONDecoder()
modules = {}
while raw.strip():
    obj, end = decoder.raw_decode(raw.lstrip())
    raw = raw.lstrip()[end:]
    modules[obj["Path"]] = obj
expected = {
    "github.com/cosmos/cosmos-sdk": "v0.55.2",
    "github.com/cosmos/cosmos-sdk/store/v2": "v2.0.0",
    "github.com/cometbft/cometbft": "v0.40.1",
    "github.com/holiman/uint256": "v1.3.2",
}
for path, version in expected.items():
    obj = modules[path]
    if obj["Version"] != version or obj.get("Replace"):
        raise SystemExit("core candidate dependency drift: " + path)
eth = modules["github.com/ethereum/go-ethereum"]
if eth["Version"] != "v1.17.8" or eth.get("Replace", {}).get("Path") != "github.com/cosmos/go-ethereum" or eth["Replace"]["Version"] != "v1.17.2-cosmos-0":
    raise SystemExit("Ethereum candidate pin drift")
PY
cp go.mod "$out/candidate.go.mod"
cp go.sum "$out/candidate.go.sum"
# From this point on the proposed dependency graph must not change.
sha256sum go.mod go.sum > "$out/candidate-module-pins.sha256"
go build -mod=readonly -trimpath -o "$scratch/chaind" ./cmd/chaind
go version -m "$scratch/chaind" > "$out/candidate-daemon-build.txt"
go test -mod=readonly -tags=inpinity_evm_candidate -count=1 -timeout 10m -v -run '^TestNativeEVMBuildCandidate$' ./app | tee "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMBuildCandidate (' "$out/candidate-test.log"
sha256sum -c "$out/candidate-module-pins.sha256"
printf '%s\n' "$revision" > "$out/source-revision.txt"
printf '%s\n' 'NATIVE_SOURCE_CANDIDATE_TEST_ONLY; no registered native VM; no production authorization' > "$out/scope.txt"
