#!/usr/bin/env python3
"""Install only expected new x/ai protobuf Go files; never replace conflicts."""
from __future__ import annotations
import argparse
import shutil
from pathlib import Path

EXPECTED = (
    Path("inpinity/ai/module/v1/module.pb.go"),
    Path("inpinity/ai/v1/genesis.pb.go"),
    Path("inpinity/ai/v1/model.pb.go"),
    Path("inpinity/ai/v1/query.pb.go"),
    Path("inpinity/ai/v1/query.pb.gw.go"),
    Path("inpinity/ai/v1/tx.pb.go"),
)

def install(stage: Path, target: Path) -> None:
    stage, target = stage.resolve(), target.resolve()
    sources = {rel: stage / rel for rel in EXPECTED}
    missing = [str(rel) for rel, src in sources.items() if not src.is_file()]
    if missing:
        raise SystemExit("ERROR: missing generated files; nothing installed: " + ", ".join(missing))
    conflicts = []
    for rel, src in sources.items():
        dst = target / rel.name
        if dst.exists() and dst.read_bytes() != src.read_bytes():
            conflicts.append(str(dst))
    if conflicts:
        raise SystemExit("ERROR: conflicting existing files; nothing installed:\n" + "\n".join(conflicts))
    target.mkdir(parents=True, exist_ok=True)
    for rel, src in sources.items():
        dst = target / rel.name
        if dst.exists():
            print(f"UNCHANGED: {dst}")
        else:
            shutil.copy2(src, dst)
            print(f"INSTALLED: {dst}")

def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--stage", required=True, type=Path)
    parser.add_argument("--target", required=True, type=Path)
    args = parser.parse_args()
    install(args.stage, args.target)

if __name__ == "__main__":
    main()
