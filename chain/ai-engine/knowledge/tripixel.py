"""Read-only TRP1 verifier. No image, label or descriptor enters the ledger."""
import hashlib
import struct
from pathlib import Path

BLOCK = 16384
PIXEL = struct.Struct("<hhhB")


def digest(data):
    return hashlib.sha256(data).digest()


def inspect(path: Path, expected_root=None):
    if not path.is_file():
        raise ValueError("Keine reguläre Bilddatei")
    with path.open("rb") as stream:
        header = stream.read(12)
        if len(header) != 12 or header[:4] != b"TRP1":
            raise ValueError("TRP1-Kopf fehlt")
        w, h = struct.unpack("<II", header[4:])
        count = w * h
        if not (1 <= w <= 8192 and 1 <= h <= 8192 and count <= 8_000_000):
            raise ValueError("Ungültige Bildgröße")
        bound = stream.read(32)
        if expected_root is not None and bound.hex() != expected_root:
            raise ValueError("Abweichung vom erwarteten Bild-Root")
        nodes = []
        result = hashlib.sha256()
        for start in range(0, count, BLOCK):
            n = min(count - start, BLOCK)
            data = stream.read(n * PIXEL.size)
            if len(data) != n * PIXEL.size:
                raise ValueError("TRP1-Daten unvollständig")
            nodes.append(digest(b"\x00" + header + struct.pack("<I", len(nodes)) + data))
            rgba = bytearray()
            for red, green, blue, alpha in PIXEL.iter_unpack(data):
                if not (red & green & blue & 1 and min(red, green, blue) >= -255
                        and max(red, green, blue) <= 255):
                    raise ValueError("Ungültige RGB-Höhe")
                rgba.extend(((red + 255) // 2, (green + 255) // 2, (blue + 255) // 2, alpha))
            result.update(rgba)
        if stream.read(1):
            raise ValueError("Zusätzliche TRP1-Daten")
    blocks = len(nodes)
    while len(nodes) > 1:
        if len(nodes) % 2:
            nodes.append(nodes[-1])
        nodes = [digest(b"\x01" + nodes[i] + nodes[i+1]) for i in range(0, len(nodes), 2)]
    if nodes[0] != bound:
        raise ValueError("Bild-Root stimmt nicht mit den Dreiecken überein")
    return dict(kind="inpinity-tripixel-v1", width=w, height=h, pixels=count,
                triangles=3 * count, blocks=blocks, root=bound.hex(),
                expected_root_checked=expected_root is not None,
                rgba_sha256=result.hexdigest(), learning_mutated=False, consensus_mutated=False)
