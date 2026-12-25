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
git -C "$root" archive "$revision" chain artifacts/genesis | tar -xf - -C "$scratch"
for artifact in manifest.json pi_dec.bin.gz phi_dec.bin.gz; do
  [[ -s "$scratch/artifacts/genesis/$artifact" ]]
done
cd "$scratch/chain"
export GOPATH="$scratch/gopath" GOMODCACHE="$scratch/gopath/pkg/mod" GOCACHE="$scratch/gocache"
export GOFLAGS=-modcacherw
go mod edit -go=1.26.12 -require=github.com/ethereum/go-ethereum@v1.17.8 \
  -replace=github.com/ethereum/go-ethereum=github.com/cosmos/go-ethereum@v1.17.2-cosmos-0
# Dependency resolution is explicitly permitted only in this scratch tree.
go list -mod=mod -tags=inpinity_evm_candidate -test -deps ./app > "$out/candidate-packages.txt"
go mod verify
go list -mod=readonly -m -json all > "$out/candidate-modules.json"
# Canonical observation ignores runner-specific paths and optionally compares
# an independently reviewed pin. Without a pin this is evidence only.
graph_args=()
if [[ -n "${INPINITY_EVM_EXPECT_GRAPH:-}" ]]; then
  graph_args+=(--expect "$INPINITY_EVM_EXPECT_GRAPH")
fi
python3 scripts/evm_candidate_graph.py "$out/candidate-modules.json" "${graph_args[@]}" > "$out/candidate-graph-review.json"
cp go.mod "$out/candidate.go.mod"
cp go.sum "$out/candidate.go.sum"
# From this point on the proposed dependency graph must not change.
sha256sum go.mod go.sum > "$out/candidate-module-pins.sha256"
go build -mod=readonly -trimpath -o "$scratch/chaind" ./cmd/chaind
go version -m "$scratch/chaind" > "$out/candidate-daemon-build.txt"
go test -mod=readonly -tags=inpinity_evm_candidate -count=1 -timeout 10m -v -run '^TestNativeEVM(BuildCandidate|StoredContractCandidate|StoredContractRecovery|ConsensusDeliveryCandidate)$' ./app | tee "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMBuildCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMStoredContractCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMStoredContractRecovery (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMConsensusDeliveryCandidate (' "$out/candidate-test.log"
sha256sum -c "$out/candidate-module-pins.sha256"
go list -mod=readonly -m -json all > "$out/candidate-modules-after.json"
python3 scripts/evm_candidate_graph.py "$out/candidate-modules-after.json" "${graph_args[@]}" > "$out/candidate-graph-after.json"
cmp "$out/candidate-graph-review.json" "$out/candidate-graph-after.json"
printf '%s\n' "$revision" > "$out/source-revision.txt"
printf '%s\n' 'NATIVE_SOURCE_CANDIDATE_TEST_ONLY; no registered native VM; no production authorization' > "$out/scope.txt"
