#!/usr/bin/env python3
"""Normalize Cosmos Go protobuf files into the module's canonical x/chain/types package.

Ignite/Buf plugin versions can disagree about output path handling. This helper
accepts only the known generated locations and refuses conflicting duplicates.
"""
from __future__ import annotations

import argparse
import shutil
from pathlib import Path

CANONICAL = Path("x/chain/types")
GENERATED_DIRS = (
    Path("github.com/xpective/inpinity-pyramid/chain/x/chain/types"),
    Path("chain/chain/v1"),
    Path("chain/chain/module/v1"),
)
GENERATED_SUFFIXES = (".pb.go", ".pb.gw.go")


def generated_files(directory: Path) -> list[Path]:
    if not directory.exists():
        return []
    return sorted(
        p for p in directory.iterdir()
        if p.is_file() and p.name.endswith(GENERATED_SUFFIXES)
    )


def normalize(root: Path) -> int:
    canonical = root / CANONICAL
    canonical.mkdir(parents=True, exist_ok=True)
    sources: dict[str, list[Path]] = {}
    for rel_dir in GENERATED_DIRS:
        for path in generated_files(root / rel_dir):
            sources.setdefault(path.name, []).append(path)

    for name, candidates in sorted(sources.items()):
        target = canonical / name
        contents = {p.read_bytes() for p in candidates}
        if target.exists():
            contents.add(target.read_bytes())
        if len(contents) != 1:
            locations = ", ".join(str(p.relative_to(root)) for p in candidates)
            raise SystemExit(
                f"ERROR: conflicting generated file {name}; inspect {locations} "
                f"and {target.relative_to(root) if target.exists() else 'missing canonical target'}. "
                "No generated directories were removed."
            )
        if not target.exists():
            target.write_bytes(next(iter(contents)))
            print(f"Placed {name} in {CANONICAL}")

    # Remove only the exact known generated output directories, and only after
    # every file has been safely compared/copied into the canonical package.
    for rel_dir in GENERATED_DIRS:
        directory = root / rel_dir
        if directory.exists():
            unexpected = [
                p for p in directory.rglob("*")
                if p.is_file() and not p.name.endswith(GENERATED_SUFFIXES)
            ]
            if unexpected:
                raise SystemExit(
                    f"ERROR: unexpected non-generated files under {rel_dir}: "
                    + ", ".join(str(p.relative_to(root)) for p in unexpected)
                )
            shutil.rmtree(directory)
            print(f"Removed duplicate output tree {rel_dir}")

    # Remove now-empty parents only; never remove a non-empty directory.
    for parent in (root / "github.com/xpective/inpinity-pyramid/chain/x/chain",
                   root / "github.com/xpective/inpinity-pyramid/chain",
                   root / "github.com/xpective/inpinity-pyramid",
                   root / "github.com/xpective",
                   root / "github.com",
                   root / "chain/chain/module",
                   root / "chain/chain",
                   root / "chain"):
        try:
            parent.rmdir()
        except (FileNotFoundError, OSError):
            pass

    required = ("genesis.pb.go", "module.pb.go", "params.pb.go",
                "query.pb.go", "tx.pb.go")
    missing = [name for name in required if not (canonical / name).is_file()]
    if missing:
        raise SystemExit("ERROR: canonical protobuf package is incomplete: " + ", ".join(missing))
    print(f"Protobuf Go sources normalized in {CANONICAL}")
    return len(sources)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, default=Path.cwd(),
                        help="Chain module root (defaults to current directory)")
    args = parser.parse_args()
    normalize(args.root.resolve())


if __name__ == "__main__":
    main()
