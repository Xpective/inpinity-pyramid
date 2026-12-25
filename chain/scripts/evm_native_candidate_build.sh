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
go list -mod=mod -tags=inpinity_evm_candidate,native_network_review -test -deps ./app > "$out/candidate-packages.txt"
go list -mod=mod -tags=p0_integration,migration_binary,migration_successor,inpinity_evm_candidate -test -deps ./app > "$out/candidate-migration-packages.txt"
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
go test -mod=readonly -count=1 -v -run '^Test(EVMUpgradePlanReview|EVMCombinedGasAdmission|EVMReviewRuntimeBudget)$' ./offchain/monetary | tee "$out/upgrade-plan-review.log"
grep -Fq -- '--- PASS: TestEVMUpgradePlanReview (' "$out/upgrade-plan-review.log"
grep -Fq -- '--- PASS: TestEVMCombinedGasAdmission (' "$out/upgrade-plan-review.log"
grep -Fq -- '--- PASS: TestEVMReviewRuntimeBudget (' "$out/upgrade-plan-review.log"
go test -mod=readonly -count=1 -v -run '^TestNativeInvariantJournalRecovery
# The distinct successor role installs the existing scheduled Monetary
# schema migration only for the disposable native network.
go test -mod=readonly -tags=inpinity_evm_candidate,native_network_review,evm_network_successor -c -o "$scratch/evm-network-successor.test" ./app
export INPINITY_EVM_SUCCESSOR_BINARY="$scratch/evm-network-successor.test"
export INPINITY_EVM_SUCCESSOR_SHA256="$(sha256sum "$INPINITY_EVM_SUCCESSOR_BINARY" | cut -d' ' -f1)"
export INPINITY_EVM_SUCCESSOR_GRAPH_SHA256="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["sha256"])' "$out/candidate-graph-review.json")"
INPINITY_EVM_NETWORK_ARTIFACT_DIR="$out/network" go test -mod=readonly -tags=inpinity_evm_candidate,native_network_review -count=1 -timeout 10m -v -run '^TestNativeEVM(BuildCandidate|StoredContractCandidate|StoredContractRecovery|ConsensusDeliveryCandidate|MonetarySnapshotCandidate|FundedMigrationSnapshotCandidate|NestedJournalCandidate|PersistentJournalCandidate|ReadPrecompileCandidate|MonetaryDeliveryCandidate|FourProcessNetwork|FourProcessMonetaryNetwork)$' ./app | tee "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMBuildCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMStoredContractCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMStoredContractRecovery (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMConsensusDeliveryCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMNestedJournalCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMPersistentJournalCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMReadPrecompileCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMMonetaryDeliveryCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMMonetarySnapshotCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMFundedMigrationSnapshotCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMFourProcessNetwork (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMFourProcessMonetaryNetwork (' "$out/candidate-test.log"
grep -Fq -- 'Native scheduled Monetary state V1 -> V2 at height 90, four matching authenticated roots, funded principal unchanged' "$out/candidate-test.log"
test -s "$out/network/native-monetary/migration-boundary.json"
# The ordinary read-only verifier, without candidate build tags, must
# independently recheck the archived signed proof. No private keys copied.
go build -mod=readonly -trimpath -o "$scratch/checkpointverify" ./cmd/checkpointverify
for proof_dir in "$out/network" "$out/network/after-restarts" "$out/network/native-monetary" "$out/network/native-monetary/after-restarts"; do
  mode=--evm-candidate-receipt
  [[ "$proof_dir" != "$out/network/native-monetary"* ]] || mode=--evm-native-monetary-receipt
  "$scratch/checkpointverify" "$mode" "$proof_dir/genesis.json" "$(cat "$proof_dir/genesis.sha256")" "$(cat "$proof_dir/transaction.hash")" < "$proof_dir/receipt-proof.json" > "$proof_dir/receipt-cli-verified.json"
  python3 - "$proof_dir" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
a=json.loads((p/"receipt-verified.json").read_text())
b=json.loads((p/"receipt-cli-verified.json").read_text())
assert a==b
assert all(b[k] is True for k in ("ReceiptMembershipVerified","EnvelopeInclusionVerified","FixedGenesisQuorumVerified"))
assert b["IndependentOperatorsAuthenticated"] is False and b["ProductionAuthorized"] is False
PY
done
for profile in "$out/network" "$out/network/native-monetary"; do
python3 - "$profile" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
old=json.loads((p/"receipt-cli-verified.json").read_text())
new=json.loads((p/"after-restarts"/"receipt-cli-verified.json").read_text())
assert old["GenesisSHA256"]==new["GenesisSHA256"]
assert old["Receipt"]["Contract"]==new["Receipt"]["Contract"]
assert old["Receipt"]["CodeHash"]==new["Receipt"]["CodeHash"]
assert old["Receipt"]["SlotAfter"]==new["Receipt"]["SlotAfter"]
assert old["Receipt"]["Nonce"]+2==new["Receipt"]["Nonce"]
assert old["Receipt"]["Height"]<new["Receipt"]["Height"]
assert old["Receipt"]["TxHash"]!=new["Receipt"]["TxHash"]
assert old["AppHash"]!=new["AppHash"]
PY
done
# Independently verify the two adjacent state roots and selected funded
# Citizen claim with the ordinary binary; derive owner from the already
# verified signed receipt, not from the untrusted migration archive.
native="$out/network/native-monetary"
owner="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["Receipt"]["Relayer"])' "$native/receipt-cli-verified.json")"
"$scratch/checkpointverify" --evm-migration-boundary "$native/genesis.json" "$(cat "$native/genesis.sha256")" "$owner" 90 < "$native/migration-boundary.json" > "$native/migration-cli-verified.json"
python3 - "$native/migration-cli-verified.json" <<'PY'
import json,sys
v=json.load(open(sys.argv[1]))
assert v["UpgradeHeight"]==90 and v["BeforeVersion"]==1 and v["AfterVersion"]==2
assert v["PrincipalUnits"]=="1000000000000000000000"
assert all(v[k] is True for k in ("FixedGenesisQuorumVerified","MonetaryMembershipsVerified","CitizenPrincipalPreserved"))
assert not v["ProductionAuthorized"] and not v["IndependentOperatorsAuthenticated"]
PY
# Run the existing scheduled SDK migration with two actual EVM-linked
# test binaries. The SDK-only path remains available without the VM.
python3 scripts/p0_sdk_overlay.py --migration-binaries --evm-executable | tee "$out/evm-binary-migration.log"
grep -Fq '"actual_evm_execution": true' "$out/evm-binary-migration.log"
sha256sum -c "$out/candidate-module-pins.sha256"
go list -mod=readonly -m -json all > "$out/candidate-modules-after.json"
python3 scripts/evm_candidate_graph.py "$out/candidate-modules-after.json" "${graph_args[@]}" > "$out/candidate-graph-after.json"
cmp "$out/candidate-graph-review.json" "$out/candidate-graph-after.json"
printf '%s\n' "$revision" > "$out/source-revision.txt"
printf '%s\n' 'NATIVE_SOURCE_CANDIDATE_TEST_ONLY; no registered native VM; no production authorization' > "$out/scope.txt"
 ./offchain/monetary | tee "$out/invariant-journal-review.log"
grep -Fq -- '--- PASS: TestNativeInvariantJournalRecovery (' "$out/invariant-journal-review.log"
go test -mod=readonly -run '^
# The distinct successor role installs the existing scheduled Monetary
# schema migration only for the disposable native network.
go test -mod=readonly -tags=inpinity_evm_candidate,native_network_review,evm_network_successor -c -o "$scratch/evm-network-successor.test" ./app
export INPINITY_EVM_SUCCESSOR_BINARY="$scratch/evm-network-successor.test"
export INPINITY_EVM_SUCCESSOR_SHA256="$(sha256sum "$INPINITY_EVM_SUCCESSOR_BINARY" | cut -d' ' -f1)"
export INPINITY_EVM_SUCCESSOR_GRAPH_SHA256="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["sha256"])' "$out/candidate-graph-review.json")"
INPINITY_EVM_NETWORK_ARTIFACT_DIR="$out/network" go test -mod=readonly -tags=inpinity_evm_candidate,native_network_review -count=1 -timeout 10m -v -run '^TestNativeEVM(BuildCandidate|StoredContractCandidate|StoredContractRecovery|ConsensusDeliveryCandidate|MonetarySnapshotCandidate|FundedMigrationSnapshotCandidate|NestedJournalCandidate|PersistentJournalCandidate|ReadPrecompileCandidate|MonetaryDeliveryCandidate|FourProcessNetwork|FourProcessMonetaryNetwork)$' ./app | tee "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMBuildCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMStoredContractCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMStoredContractRecovery (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMConsensusDeliveryCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMNestedJournalCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMPersistentJournalCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMReadPrecompileCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMMonetaryDeliveryCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMMonetarySnapshotCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMFundedMigrationSnapshotCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMFourProcessNetwork (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMFourProcessMonetaryNetwork (' "$out/candidate-test.log"
grep -Fq -- 'Native scheduled Monetary state V1 -> V2 at height 90, four matching authenticated roots, funded principal unchanged' "$out/candidate-test.log"
test -s "$out/network/native-monetary/migration-boundary.json"
# The ordinary read-only verifier, without candidate build tags, must
# independently recheck the archived signed proof. No private keys copied.
go build -mod=readonly -trimpath -o "$scratch/checkpointverify" ./cmd/checkpointverify
for proof_dir in "$out/network" "$out/network/after-restarts" "$out/network/native-monetary" "$out/network/native-monetary/after-restarts"; do
  mode=--evm-candidate-receipt
  [[ "$proof_dir" != "$out/network/native-monetary"* ]] || mode=--evm-native-monetary-receipt
  "$scratch/checkpointverify" "$mode" "$proof_dir/genesis.json" "$(cat "$proof_dir/genesis.sha256")" "$(cat "$proof_dir/transaction.hash")" < "$proof_dir/receipt-proof.json" > "$proof_dir/receipt-cli-verified.json"
  python3 - "$proof_dir" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
a=json.loads((p/"receipt-verified.json").read_text())
b=json.loads((p/"receipt-cli-verified.json").read_text())
assert a==b
assert all(b[k] is True for k in ("ReceiptMembershipVerified","EnvelopeInclusionVerified","FixedGenesisQuorumVerified"))
assert b["IndependentOperatorsAuthenticated"] is False and b["ProductionAuthorized"] is False
PY
done
for profile in "$out/network" "$out/network/native-monetary"; do
python3 - "$profile" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
old=json.loads((p/"receipt-cli-verified.json").read_text())
new=json.loads((p/"after-restarts"/"receipt-cli-verified.json").read_text())
assert old["GenesisSHA256"]==new["GenesisSHA256"]
assert old["Receipt"]["Contract"]==new["Receipt"]["Contract"]
assert old["Receipt"]["CodeHash"]==new["Receipt"]["CodeHash"]
assert old["Receipt"]["SlotAfter"]==new["Receipt"]["SlotAfter"]
assert old["Receipt"]["Nonce"]+2==new["Receipt"]["Nonce"]
assert old["Receipt"]["Height"]<new["Receipt"]["Height"]
assert old["Receipt"]["TxHash"]!=new["Receipt"]["TxHash"]
assert old["AppHash"]!=new["AppHash"]
PY
done
# Independently verify the two adjacent state roots and selected funded
# Citizen claim with the ordinary binary; derive owner from the already
# verified signed receipt, not from the untrusted migration archive.
native="$out/network/native-monetary"
owner="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["Receipt"]["Relayer"])' "$native/receipt-cli-verified.json")"
"$scratch/checkpointverify" --evm-migration-boundary "$native/genesis.json" "$(cat "$native/genesis.sha256")" "$owner" 90 < "$native/migration-boundary.json" > "$native/migration-cli-verified.json"
python3 - "$native/migration-cli-verified.json" <<'PY'
import json,sys
v=json.load(open(sys.argv[1]))
assert v["UpgradeHeight"]==90 and v["BeforeVersion"]==1 and v["AfterVersion"]==2
assert v["PrincipalUnits"]=="1000000000000000000000"
assert all(v[k] is True for k in ("FixedGenesisQuorumVerified","MonetaryMembershipsVerified","CitizenPrincipalPreserved"))
assert not v["ProductionAuthorized"] and not v["IndependentOperatorsAuthenticated"]
PY
# Run the existing scheduled SDK migration with two actual EVM-linked
# test binaries. The SDK-only path remains available without the VM.
python3 scripts/p0_sdk_overlay.py --migration-binaries --evm-executable | tee "$out/evm-binary-migration.log"
grep -Fq '"actual_evm_execution": true' "$out/evm-binary-migration.log"
sha256sum -c "$out/candidate-module-pins.sha256"
go list -mod=readonly -m -json all > "$out/candidate-modules-after.json"
python3 scripts/evm_candidate_graph.py "$out/candidate-modules-after.json" "${graph_args[@]}" > "$out/candidate-graph-after.json"
cmp "$out/candidate-graph-review.json" "$out/candidate-graph-after.json"
printf '%s\n' "$revision" > "$out/source-revision.txt"
printf '%s\n' 'NATIVE_SOURCE_CANDIDATE_TEST_ONLY; no registered native VM; no production authorization' > "$out/scope.txt"
 -bench '^BenchmarkNativeInvariantReview
# The distinct successor role installs the existing scheduled Monetary
# schema migration only for the disposable native network.
go test -mod=readonly -tags=inpinity_evm_candidate,native_network_review,evm_network_successor -c -o "$scratch/evm-network-successor.test" ./app
export INPINITY_EVM_SUCCESSOR_BINARY="$scratch/evm-network-successor.test"
export INPINITY_EVM_SUCCESSOR_SHA256="$(sha256sum "$INPINITY_EVM_SUCCESSOR_BINARY" | cut -d' ' -f1)"
export INPINITY_EVM_SUCCESSOR_GRAPH_SHA256="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["sha256"])' "$out/candidate-graph-review.json")"
INPINITY_EVM_NETWORK_ARTIFACT_DIR="$out/network" go test -mod=readonly -tags=inpinity_evm_candidate,native_network_review -count=1 -timeout 10m -v -run '^TestNativeEVM(BuildCandidate|StoredContractCandidate|StoredContractRecovery|ConsensusDeliveryCandidate|MonetarySnapshotCandidate|FundedMigrationSnapshotCandidate|NestedJournalCandidate|PersistentJournalCandidate|ReadPrecompileCandidate|MonetaryDeliveryCandidate|FourProcessNetwork|FourProcessMonetaryNetwork)$' ./app | tee "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMBuildCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMStoredContractCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMStoredContractRecovery (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMConsensusDeliveryCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMNestedJournalCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMPersistentJournalCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMReadPrecompileCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMMonetaryDeliveryCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMMonetarySnapshotCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMFundedMigrationSnapshotCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMFourProcessNetwork (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMFourProcessMonetaryNetwork (' "$out/candidate-test.log"
grep -Fq -- 'Native scheduled Monetary state V1 -> V2 at height 90, four matching authenticated roots, funded principal unchanged' "$out/candidate-test.log"
test -s "$out/network/native-monetary/migration-boundary.json"
# The ordinary read-only verifier, without candidate build tags, must
# independently recheck the archived signed proof. No private keys copied.
go build -mod=readonly -trimpath -o "$scratch/checkpointverify" ./cmd/checkpointverify
for proof_dir in "$out/network" "$out/network/after-restarts" "$out/network/native-monetary" "$out/network/native-monetary/after-restarts"; do
  mode=--evm-candidate-receipt
  [[ "$proof_dir" != "$out/network/native-monetary"* ]] || mode=--evm-native-monetary-receipt
  "$scratch/checkpointverify" "$mode" "$proof_dir/genesis.json" "$(cat "$proof_dir/genesis.sha256")" "$(cat "$proof_dir/transaction.hash")" < "$proof_dir/receipt-proof.json" > "$proof_dir/receipt-cli-verified.json"
  python3 - "$proof_dir" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
a=json.loads((p/"receipt-verified.json").read_text())
b=json.loads((p/"receipt-cli-verified.json").read_text())
assert a==b
assert all(b[k] is True for k in ("ReceiptMembershipVerified","EnvelopeInclusionVerified","FixedGenesisQuorumVerified"))
assert b["IndependentOperatorsAuthenticated"] is False and b["ProductionAuthorized"] is False
PY
done
for profile in "$out/network" "$out/network/native-monetary"; do
python3 - "$profile" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
old=json.loads((p/"receipt-cli-verified.json").read_text())
new=json.loads((p/"after-restarts"/"receipt-cli-verified.json").read_text())
assert old["GenesisSHA256"]==new["GenesisSHA256"]
assert old["Receipt"]["Contract"]==new["Receipt"]["Contract"]
assert old["Receipt"]["CodeHash"]==new["Receipt"]["CodeHash"]
assert old["Receipt"]["SlotAfter"]==new["Receipt"]["SlotAfter"]
assert old["Receipt"]["Nonce"]+2==new["Receipt"]["Nonce"]
assert old["Receipt"]["Height"]<new["Receipt"]["Height"]
assert old["Receipt"]["TxHash"]!=new["Receipt"]["TxHash"]
assert old["AppHash"]!=new["AppHash"]
PY
done
# Independently verify the two adjacent state roots and selected funded
# Citizen claim with the ordinary binary; derive owner from the already
# verified signed receipt, not from the untrusted migration archive.
native="$out/network/native-monetary"
owner="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["Receipt"]["Relayer"])' "$native/receipt-cli-verified.json")"
"$scratch/checkpointverify" --evm-migration-boundary "$native/genesis.json" "$(cat "$native/genesis.sha256")" "$owner" 90 < "$native/migration-boundary.json" > "$native/migration-cli-verified.json"
python3 - "$native/migration-cli-verified.json" <<'PY'
import json,sys
v=json.load(open(sys.argv[1]))
assert v["UpgradeHeight"]==90 and v["BeforeVersion"]==1 and v["AfterVersion"]==2
assert v["PrincipalUnits"]=="1000000000000000000000"
assert all(v[k] is True for k in ("FixedGenesisQuorumVerified","MonetaryMembershipsVerified","CitizenPrincipalPreserved"))
assert not v["ProductionAuthorized"] and not v["IndependentOperatorsAuthenticated"]
PY
# Run the existing scheduled SDK migration with two actual EVM-linked
# test binaries. The SDK-only path remains available without the VM.
python3 scripts/p0_sdk_overlay.py --migration-binaries --evm-executable | tee "$out/evm-binary-migration.log"
grep -Fq '"actual_evm_execution": true' "$out/evm-binary-migration.log"
sha256sum -c "$out/candidate-module-pins.sha256"
go list -mod=readonly -m -json all > "$out/candidate-modules-after.json"
python3 scripts/evm_candidate_graph.py "$out/candidate-modules-after.json" "${graph_args[@]}" > "$out/candidate-graph-after.json"
cmp "$out/candidate-graph-review.json" "$out/candidate-graph-after.json"
printf '%s\n' "$revision" > "$out/source-revision.txt"
printf '%s\n' 'NATIVE_SOURCE_CANDIDATE_TEST_ONLY; no registered native VM; no production authorization' > "$out/scope.txt"
 -benchmem -benchtime=100ms -count=1 ./offchain/monetary | tee "$out/invariant-benchmark.log"

# The distinct successor role installs the existing scheduled Monetary
# schema migration only for the disposable native network.
go test -mod=readonly -tags=inpinity_evm_candidate,native_network_review,evm_network_successor -c -o "$scratch/evm-network-successor.test" ./app
export INPINITY_EVM_SUCCESSOR_BINARY="$scratch/evm-network-successor.test"
export INPINITY_EVM_SUCCESSOR_SHA256="$(sha256sum "$INPINITY_EVM_SUCCESSOR_BINARY" | cut -d' ' -f1)"
export INPINITY_EVM_SUCCESSOR_GRAPH_SHA256="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["sha256"])' "$out/candidate-graph-review.json")"
INPINITY_EVM_NETWORK_ARTIFACT_DIR="$out/network" go test -mod=readonly -tags=inpinity_evm_candidate,native_network_review -count=1 -timeout 10m -v -run '^TestNativeEVM(BuildCandidate|StoredContractCandidate|StoredContractRecovery|ConsensusDeliveryCandidate|MonetarySnapshotCandidate|FundedMigrationSnapshotCandidate|NestedJournalCandidate|PersistentJournalCandidate|ReadPrecompileCandidate|MonetaryDeliveryCandidate|FourProcessNetwork|FourProcessMonetaryNetwork)$' ./app | tee "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMBuildCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMStoredContractCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMStoredContractRecovery (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMConsensusDeliveryCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMNestedJournalCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMPersistentJournalCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMReadPrecompileCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMMonetaryDeliveryCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMMonetarySnapshotCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMFundedMigrationSnapshotCandidate (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMFourProcessNetwork (' "$out/candidate-test.log"
grep -Fq -- '--- PASS: TestNativeEVMFourProcessMonetaryNetwork (' "$out/candidate-test.log"
grep -Fq -- 'Native scheduled Monetary state V1 -> V2 at height 90, four matching authenticated roots, funded principal unchanged' "$out/candidate-test.log"
test -s "$out/network/native-monetary/migration-boundary.json"
# The ordinary read-only verifier, without candidate build tags, must
# independently recheck the archived signed proof. No private keys copied.
go build -mod=readonly -trimpath -o "$scratch/checkpointverify" ./cmd/checkpointverify
for proof_dir in "$out/network" "$out/network/after-restarts" "$out/network/native-monetary" "$out/network/native-monetary/after-restarts"; do
  mode=--evm-candidate-receipt
  [[ "$proof_dir" != "$out/network/native-monetary"* ]] || mode=--evm-native-monetary-receipt
  "$scratch/checkpointverify" "$mode" "$proof_dir/genesis.json" "$(cat "$proof_dir/genesis.sha256")" "$(cat "$proof_dir/transaction.hash")" < "$proof_dir/receipt-proof.json" > "$proof_dir/receipt-cli-verified.json"
  python3 - "$proof_dir" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
a=json.loads((p/"receipt-verified.json").read_text())
b=json.loads((p/"receipt-cli-verified.json").read_text())
assert a==b
assert all(b[k] is True for k in ("ReceiptMembershipVerified","EnvelopeInclusionVerified","FixedGenesisQuorumVerified"))
assert b["IndependentOperatorsAuthenticated"] is False and b["ProductionAuthorized"] is False
PY
done
for profile in "$out/network" "$out/network/native-monetary"; do
python3 - "$profile" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
old=json.loads((p/"receipt-cli-verified.json").read_text())
new=json.loads((p/"after-restarts"/"receipt-cli-verified.json").read_text())
assert old["GenesisSHA256"]==new["GenesisSHA256"]
assert old["Receipt"]["Contract"]==new["Receipt"]["Contract"]
assert old["Receipt"]["CodeHash"]==new["Receipt"]["CodeHash"]
assert old["Receipt"]["SlotAfter"]==new["Receipt"]["SlotAfter"]
assert old["Receipt"]["Nonce"]+2==new["Receipt"]["Nonce"]
assert old["Receipt"]["Height"]<new["Receipt"]["Height"]
assert old["Receipt"]["TxHash"]!=new["Receipt"]["TxHash"]
assert old["AppHash"]!=new["AppHash"]
PY
done
# Independently verify the two adjacent state roots and selected funded
# Citizen claim with the ordinary binary; derive owner from the already
# verified signed receipt, not from the untrusted migration archive.
native="$out/network/native-monetary"
owner="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["Receipt"]["Relayer"])' "$native/receipt-cli-verified.json")"
"$scratch/checkpointverify" --evm-migration-boundary "$native/genesis.json" "$(cat "$native/genesis.sha256")" "$owner" 90 < "$native/migration-boundary.json" > "$native/migration-cli-verified.json"
python3 - "$native/migration-cli-verified.json" <<'PY'
import json,sys
v=json.load(open(sys.argv[1]))
assert v["UpgradeHeight"]==90 and v["BeforeVersion"]==1 and v["AfterVersion"]==2
assert v["PrincipalUnits"]=="1000000000000000000000"
assert all(v[k] is True for k in ("FixedGenesisQuorumVerified","MonetaryMembershipsVerified","CitizenPrincipalPreserved"))
assert not v["ProductionAuthorized"] and not v["IndependentOperatorsAuthenticated"]
PY
# Run the existing scheduled SDK migration with two actual EVM-linked
# test binaries. The SDK-only path remains available without the VM.
python3 scripts/p0_sdk_overlay.py --migration-binaries --evm-executable | tee "$out/evm-binary-migration.log"
grep -Fq '"actual_evm_execution": true' "$out/evm-binary-migration.log"
sha256sum -c "$out/candidate-module-pins.sha256"
go list -mod=readonly -m -json all > "$out/candidate-modules-after.json"
python3 scripts/evm_candidate_graph.py "$out/candidate-modules-after.json" "${graph_args[@]}" > "$out/candidate-graph-after.json"
cmp "$out/candidate-graph-review.json" "$out/candidate-graph-after.json"
printf '%s\n' "$revision" > "$out/source-revision.txt"
printf '%s\n' 'NATIVE_SOURCE_CANDIDATE_TEST_ONLY; no registered native VM; no production authorization' > "$out/scope.txt"
