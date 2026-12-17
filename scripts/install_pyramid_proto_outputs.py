#!/usr/bin/env python3
"""Install only the expected generated Pyramid query protobuf outputs.

By default, conflicting files are preserved and the install aborts. The
--replace flag explicitly permits replacing the two generated query files.
"""
from __future__ import annotations

import argparse
import shutil
from pathlib import Path

EXPECTED = (
    Path("inpinity/pyramid/v1/query.pb.go"),
    Path("inpinity/pyramid/v1/query.pb.gw.go"),
)


def install(stage: Path, target: Path, replace: bool = False) -> None:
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

    if conflicts and not replace:
        raise SystemExit(
            "ERROR: Existing files differ; nothing was installed. "
            "Pass --replace only when intentionally regenerating these "
            "generated query files:\n" + "\n".join(conflicts)
        )

    target.mkdir(parents=True, exist_ok=True)

    for relative, source in sources.items():
        destination = target / relative.name
        if destination.exists() and destination.read_bytes() == source.read_bytes():
            print(f"UNCHANGED: {destination}")
        else:
            existed = destination.exists()
            shutil.copy2(source, destination)
            print(f"{'UPDATED' if existed else 'INSTALLED'}: {destination}")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--stage", required=True, type=Path)
    parser.add_argument("--target", required=True, type=Path)
    parser.add_argument(
        "--replace",
        action="store_true",
        help="replace only the two expected generated Pyramid query files",
    )
    args = parser.parse_args()
    install(args.stage, args.target, replace=args.replace)


if __name__ == "__main__":
    main()
