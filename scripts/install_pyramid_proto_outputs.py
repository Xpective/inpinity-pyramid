#!/usr/bin/env python3
"""Safely install Pyramid query protobuf outputs.

Only the two explicitly expected query files are accepted.
Existing files are never overwritten if their contents differ.
"""
from __future__ import annotations

import argparse
import shutil
from pathlib import Path

EXPECTED = (
    Path("inpinity/pyramid/v1/query.pb.go"),
    Path("inpinity/pyramid/v1/query.pb.gw.go"),
)


def install(stage: Path, target: Path) -> None:
    stage = stage.resolve()
    target = target.resolve()

    sources = {relative: stage / relative for relative in EXPECTED}

    missing = [
        str(relative)
        for relative, source in sources.items()
        if not source.is_file()
    ]
    if missing:
        raise SystemExit(
            "ERROR: Missing generated files in staging directory: "
            + ", ".join(missing)
        )

    conflicts = []
    for relative, source in sources.items():
        destination = target / relative.name
        if destination.exists() and destination.read_bytes() != source.read_bytes():
            conflicts.append(str(destination))

    if conflicts:
        raise SystemExit(
            "ERROR: Existing files differ; nothing was installed:\n"
            + "\n".join(conflicts)
        )

    target.mkdir(parents=True, exist_ok=True)

    for relative, source in sources.items():
        destination = target / relative.name
        if destination.exists():
            print(f"UNCHANGED: {destination}")
        else:
            shutil.copy2(source, destination)
            print(f"INSTALLED: {destination}")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--stage", required=True, type=Path)
    parser.add_argument("--target", required=True, type=Path)
    args = parser.parse_args()
    install(args.stage, args.target)


if __name__ == "__main__":
    main()
