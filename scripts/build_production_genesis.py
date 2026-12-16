#!/usr/bin/env python3
"""Build a separate app genesis JSON with the full x/pyramid genesis payload.

This tool never edits the input genesis file and refuses to overwrite its output.
The Merkle encoding is still a DRAFT protocol rule; the generated file is for
isolated local validation only, not a production-network launch.
"""
from __future__ import annotations

import argparse
import base64
import hashlib
import json
import os
import tempfile
from pathlib import Path
from typing import Any

from genesis_merkle import compute_genesis_root, load_genesis_artifacts

ROOT = Path(__file__).resolve().parent.parent

# Proto field names. The exact JSON spelling is taken from the generated
# DefaultGenesis object, so this works with either protobuf lowerCamelCase
# or original snake_case JSON naming without guessing the active codec mode.
FIELD_NAMES = (
    "schema_version",
    "pi_integer_part",
    "phi_integer_part",
    "genesis_complete_rows",
    "genesis_slot_count",
    "pi_digits_gzip",
    "phi_digits_gzip",
    "pi_digits_uncompressed_length",
    "phi_digits_uncompressed_length",
    "pi_digits_sha256",
    "phi_digits_sha256",
    "genesis_slot_root",
)


class BuildError(ValueError):
    """Raised when the source genesis or Pyramid artifacts are not usable."""


def _normalized(name: str) -> str:
    return name.replace("_", "").lower()


def _field_map(template: dict[str, Any]) -> dict[str, str]:
    result: dict[str, str] = {}
    for proto_name in FIELD_NAMES:
        matches = [
            key for key in template
            if isinstance(key, str) and _normalized(key) == _normalized(proto_name)
        ]
        if len(matches) != 1:
            raise BuildError(
                f"cannot uniquely identify protobuf field {proto_name!r} "
                f"in generated pyramid DefaultGenesis JSON"
            )
        result[proto_name] = matches[0]
    return result


def _preserve_integer_json_type(template_value: Any, value: int, field: str) -> int | str:
    # Protobuf JSON commonly represents uint64 as decimal strings. Follow the
    # actual DefaultGenesis representation produced by this app's codec.
    if isinstance(template_value, str):
        return str(value)
    if isinstance(template_value, int) and not isinstance(template_value, bool):
        return value
    raise BuildError(
        f"unexpected JSON type for {field}: {type(template_value).__name__}"
    )


def _write_new_file(path: Path, payload: bytes) -> None:
    if not path.parent.is_dir():
        raise BuildError(f"output directory does not exist: {path.parent}")

    fd, temporary_name = tempfile.mkstemp(
        prefix=f".{path.name}.", suffix=".tmp", dir=path.parent
    )
    temporary = Path(temporary_name)
    try:
        with os.fdopen(fd, "wb") as target:
            target.write(payload)
            target.flush()
            os.fsync(target.fileno())

        # A hard link is atomic and fails if the destination already exists.
        # The temporary file is in the same directory/filesystem.
        os.link(temporary, path)
        directory_fd = os.open(path.parent, os.O_RDONLY)
        try:
            os.fsync(directory_fd)
        finally:
            os.close(directory_fd)
    except FileExistsError as exc:
        raise BuildError(f"refusing to overwrite existing output: {path}") from exc
    finally:
        try:
            temporary.unlink()
        except FileNotFoundError:
            pass


def build(input_path: Path, output_path: Path, artifacts_dir: Path) -> dict[str, Any]:
    source = input_path.expanduser().resolve()
    output = output_path.expanduser().absolute()
    if source == output.resolve():
        raise BuildError("input and output paths must be different")
    if not source.is_file():
        raise BuildError(f"input genesis file does not exist: {source}")
    if output.exists():
        raise BuildError(f"output already exists; refusing to overwrite: {output}")

    try:
        document = json.loads(source.read_text(encoding="utf-8"))
    except (OSError, UnicodeError, json.JSONDecodeError) as exc:
        raise BuildError(f"cannot read input genesis JSON: {exc}") from exc

    if not isinstance(document, dict):
        raise BuildError("app genesis root must be a JSON object")
    app_state = document.get("app_state")
    if not isinstance(app_state, dict):
        raise BuildError("app genesis must contain an object-valued app_state")
    pyramid = app_state.get("pyramid")
    if not isinstance(pyramid, dict):
        raise BuildError(
            "app_state.pyramid is missing or is not an object; "
            "input must come from this chain's chaind init"
        )

    fields = _field_map(pyramid)
    artifacts = load_genesis_artifacts(artifacts_dir)
    manifest = artifacts.manifest
    root = compute_genesis_root(artifacts)

    pi_gzip = (artifacts_dir / "pi_dec.bin.gz").read_bytes()
    phi_gzip = (artifacts_dir / "phi_dec.bin.gz").read_bytes()
    pi_sha = hashlib.sha256(artifacts.pi_digits).digest()
    phi_sha = hashlib.sha256(artifacts.phi_digits).digest()

    values: dict[str, Any] = {
        "schema_version": 1,
        "pi_integer_part": manifest["pi_int"],
        "phi_integer_part": manifest["phi_int"],
        "genesis_complete_rows": manifest["genesis_complete_rows"],
        "genesis_slot_count": manifest["genesis_slot_count"],
        "pi_digits_gzip": base64.b64encode(pi_gzip).decode("ascii"),
        "phi_digits_gzip": base64.b64encode(phi_gzip).decode("ascii"),
        "pi_digits_uncompressed_length": len(artifacts.pi_digits),
        "phi_digits_uncompressed_length": len(artifacts.phi_digits),
        "pi_digits_sha256": base64.b64encode(pi_sha).decode("ascii"),
        "phi_digits_sha256": base64.b64encode(phi_sha).decode("ascii"),
        "genesis_slot_root": base64.b64encode(root).decode("ascii"),
    }

    integer_fields = {
        "genesis_complete_rows",
        "genesis_slot_count",
        "pi_digits_uncompressed_length",
        "phi_digits_uncompressed_length",
    }
    for field, value in values.items():
        key = fields[field]
        if field in integer_fields:
            value = _preserve_integer_json_type(pyramid[key], value, field)
        pyramid[key] = value

    serialized = (
        json.dumps(document, ensure_ascii=False, indent=2) + "\n"
    ).encode("utf-8")
    _write_new_file(output, serialized)

    return {
        "output": str(output),
        "module": "pyramid",
        "schema_version": 1,
        "genesis_complete_rows": manifest["genesis_complete_rows"],
        "genesis_slot_count": manifest["genesis_slot_count"],
        "pi_digits": len(artifacts.pi_digits),
        "phi_digits": len(artifacts.phi_digits),
        "pi_sha256": pi_sha.hex(),
        "phi_sha256": phi_sha.hex(),
        "genesis_slot_root": root.hex(),
        "protocol_status": "DRAFT — local validation only; not frozen",
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", required=True, type=Path, help="genesis.json from chaind init")
    parser.add_argument("--output", required=True, type=Path, help="new output path; must not exist")
    parser.add_argument(
        "--artifacts-dir", type=Path, default=ROOT / "artifacts" / "genesis",
        help="directory containing manifest.json and Pi/Phi gzip artifacts",
    )
    args = parser.parse_args()

    try:
        result = build(args.input, args.output, args.artifacts_dir)
    except (BuildError, OSError, ValueError) as exc:
        parser.exit(1, f"Genesis build failed: {exc}\n")

    print(json.dumps(result, indent=2, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
