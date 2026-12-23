#!/usr/bin/env bash
# Compile the candidate services with generated bindings outside the checkout.
set -euo pipefail
cd "$(dirname "$0")/../chain"
if [[ $# -gt 1 || ( $# -eq 1 && "$1" != "--app" && "$1" != "--network" ) ]]; then
  echo "usage: bash scripts/test_ai_knowledge_tx.sh [--app|--network]" >&2
  exit 2
fi
export GOMAXPROCS="${GOMAXPROCS:-2}"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT

go run github.com/bufbuild/buf/cmd/buf@v1.50.0 generate proto \
  --template proto/buf.gen.gogo.yaml \
  --path proto/inpinity/ai/v1/knowledge_tx.proto \
  --path proto/inpinity/ai/v1/knowledge_query.proto \
  --path proto/inpinity/ai/v1/knowledge_genesis.proto \
  --output "$stage"

python3 - "$stage" "${1:-}" <<'PY'
import json
import sys
from pathlib import Path

stage = Path(sys.argv[1]).resolve()
files = {}
for name in ("knowledge_tx.pb.go", "knowledge_query.pb.go", "knowledge_genesis.pb.go"):
    source = stage / "inpinity/ai/v1" / name
    target = Path("x/ai/types").resolve() / name
    if not source.is_file():
        raise SystemExit(f"missing generated service {name}")
    if target.is_symlink() or (target.exists() and target.read_bytes() != source.read_bytes()):
        raise SystemExit(f"conflicting local service {name}")
    files[str(target)] = str(source)
if sys.argv[2] in ("--app","--network"):
    config = Path("app/app_config.go").resolve()
    text = config.read_text()
    # Mirror the existing Pyramid wiring only in the temporary Go overlay.
    anchors = [
        ('_ "github.com/xpective/inpinity-pyramid/chain/x/pyramid/module"',
         '_ "github.com/xpective/inpinity-pyramid/chain/x/ai"'),
        ('pyramidmoduletypes "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"',
         'aimoduletypes "github.com/xpective/inpinity-pyramid/chain/x/ai/types"'),
        ("pyramidmoduletypes.ModuleName,\n\t\t\t\t\t\tchainmoduletypes.ModuleName}",
         "aimoduletypes.ModuleName,"),
        ("{\n\t\t\t\tName:   pyramidmoduletypes.ModuleName,",
         "{Name: aimoduletypes.ModuleName, Config: appconfig.WrapAny(&aimoduletypes.Module{})},"),
    ]
    if "aimoduletypes" in text:
        raise SystemExit("AI already configured, review the integration harness")
    for anchor, addition in anchors:
        if text.count(anchor) != 1:
            raise SystemExit(f"unexpected app config near {anchor!r}")
        text = text.replace(anchor, addition + "\n" + anchor)
    candidate = stage / "app_config.go"
    candidate.write_text(text)
    files[str(config)] = str(candidate)
    # A separate overlay and subprocess use the public TEST-ONLY secp256k1
    # scalar 1 account. Never change the default governance authority.
    alphabet = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"
    hrp = "inpi"
    address = bytes.fromhex("751e76e8199196d454941c45d1b3a323f1433bd6")
    data = []
    acc = bits = 0
    for byte in address:
        acc = (acc << 8) | byte
        bits += 8
        while bits >= 5:
            bits -= 5
            data.append((acc >> bits) & 31)
    if bits:
        data.append((acc << (5-bits)) & 31)
    values = [ord(c)>>5 for c in hrp]+[0]+[ord(c)&31 for c in hrp]+data+[0]*6
    chk = 1
    for v in values:
        top = chk >> 25
        chk = ((chk & 0x1ffffff) << 5) ^ v
        for i,g in enumerate((0x3b6a57b2,0x26508e6d,0x1ea119fa,0x3d4233dd,0x2a1462b3)):
            if (top >> i)&1:
                chk ^= g
    chk ^= 1
    actor = hrp+"1"+"".join(alphabet[v] for v in data+[(chk >> (5*(5-i)))&31 for i in range(6)])
    anchor = "appconfig.WrapAny(&aimoduletypes.Module{})"
    if text.count(anchor)!=1:
        raise SystemExit("unexpected isolated authority anchor")
    signed = stage/"app_config_signed.go"
    signed.write_text(text.replace(anchor,'appconfig.WrapAny(&aimoduletypes.Module{Authority: "'+actor+'"})'))
    signed_files = dict(files)
    signed_files[str(config)] = str(signed)
    (stage/"signed_overlay.json").write_text(json.dumps({"Replace":signed_files}))
(stage / "overlay.json").write_text(json.dumps({"Replace": files}))
PY

if [[ "${1:-}" == "--network" ]]; then
  python3 -B scripts/knowledge_network_drill.py "$stage/signed_overlay.json"
  exit 0
fi

go test -mod=readonly -overlay="$stage/overlay.json" -tags=ai_knowledge_tx \
  -count=1 -v -run '^Test(Knowledge|Checkpoint|PrivateGenome|Policy|PersistedAdmissionPolicy|AdmissionPolicy)' ./x/ai/keeper

if [[ "${1:-}" == "--app" ]]; then
  go test -mod=readonly -overlay="$stage/overlay.json" -tags=ai_knowledge_tx,ai_knowledge_app \
    -count=1 -v -run '^Test(KnowledgeAppLifecycle|KnowledgeGovernance|KnowledgeCheckpointRouter|AppModuleGenesisCompatibilityContract)$' ./app
  mkdir "$stage/study"
  python3 -B ai-engine/knowledge_study_vectors.py --output "$stage/study" \
    --network inpinity-pyramid-production-genesis-test \
    --genesis ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356 --anchor-only
  INPINITY_AI_SIGNED_FIXTURE="$stage/study" go test -mod=readonly \
    -overlay="$stage/signed_overlay.json" -tags=ai_knowledge_tx,ai_knowledge_app \
    -count=1 -v -run '^TestKnowledgeCheckpointSignedABCI$' ./app
fi
