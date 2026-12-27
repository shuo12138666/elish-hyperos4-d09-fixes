#!/usr/bin/env python3
"""Generate a crisp multi-resolution vector-rendered HyperOS-blue tablet+bolt ICO using Python stdlib only."""
import math
import os
import struct
import zlib


def make_png(width: int, height: int, rgba: bytes) -> bytes:
    def chunk(tag: bytes, data: bytes) -> bytes:
        crc = zlib.crc32(tag + data) & 0xFFFFFFFF
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", crc)

    raw = bytearray()
    stride = width * 4
    for y in range(height):
        raw.append(0)
        raw.extend(rgba[y * stride : (y + 1) * stride])

    ihdr = struct.pack(">IIBBBBB", width, height, 8, 6, 0, 0, 0)
    return (
        b"\x89PNG\r\n\x1a\n"
        + chunk(b"IHDR", ihdr)
        + chunk(b"IDAT", zlib.compress(bytes(raw), 9))
        + chunk(b"IEND", b"")
    )


def sd_round_box(px: float, py: float, bx: float, by: float, r: float) -> float:
    qx = abs(px) - bx + r
    qy = abs(py) - by + r
    return math.hypot(max(qx, 0.0), max(qy, 0.0)) + min(max(qx, qy), 0.0) - r


def point_in_poly(px: float, py: float, poly: list[tuple[float, float]]) -> bool:
    inside = False
    j = len(poly) - 1
    for i in range(len(poly)):
        xi, yi = poly[i]
        xj, yj = poly[j]
        if ((yi > py) != (yj > py)) and (px < (xj - xi) * (py - yi) / (yj - yi + 1e-12) + xi):
            inside = not inside
        j = i
    return inside


def render_icon(size: int) -> bytes:
    buf = bytearray(size * size * 4)
    # Crisp lightning bolt polygon in normalized [-1, 1] space
    bolt = [
        (0.06, -0.52),
        (-0.34, 0.06),
        (-0.02, 0.06),
        (-0.10, 0.52),
        (0.34, -0.08),
        (0.02, -0.08),
    ]
    aa = 2.0 / size

    for y in range(size):
        ny = (y + 0.5) / size * 2.0 - 1.0
        for x in range(size):
            nx = (x + 0.5) / size * 2.0 - 1.0

            # Outer rounded-square HyperOS blue squircle
            d_bg = sd_round_box(nx, ny, 0.90, 0.90, 0.34)
            cov_bg = max(0.0, min(1.0, 0.5 - d_bg / aa))
            if cov_bg <= 0.0:
                continue

            # Subtle diagonal HyperOS blue gradient (#1677FF -> #0B4FD6)
            t = max(0.0, min(1.0, (nx + ny + 2.0) / 4.0))
            r = 22 * (1 - t) + 11 * t
            g = 126 * (1 - t) + 79 * t
            b = 255 * (1 - t) + 214 * t

            # Inner tablet bezel outline
            d_tab_outer = sd_round_box(nx, ny, 0.62, 0.48, 0.10)
            d_tab_inner = sd_round_box(nx, ny, 0.52, 0.38, 0.05)
            d_ring = max(d_tab_outer, -d_tab_inner)
            cov_ring = max(0.0, min(1.0, 0.5 - d_ring / aa))

            # Supersampled 2x2 bolt coverage for crisp edges
            bolt_hits = 0
            for sy in (-0.25, 0.25):
                for sx in (-0.25, 0.25):
                    if point_in_poly(nx + sx * aa, ny + sy * aa, bolt):
                        bolt_hits += 1
            cov_bolt = bolt_hits / 4.0

            white_alpha = max(cov_ring * 0.35, cov_bolt)
            r = r * (1 - white_alpha) + 255 * white_alpha
            g = g * (1 - white_alpha) + 255 * white_alpha
            b = b * (1 - white_alpha) + 255 * white_alpha

            idx = (y * size + x) * 4
            buf[idx] = int(round(r))
            buf[idx + 1] = int(round(g))
            buf[idx + 2] = int(round(b))
            buf[idx + 3] = int(round(cov_bg * 255))

    return make_png(size, size, bytes(buf))


def build_ico(out_path: str) -> None:
    sizes = [16, 32, 48, 256]
    pngs = [(s, render_icon(s)) for s in sizes]
    header = struct.pack("<HHH", 0, 1, len(pngs))
    offset = 6 + 16 * len(pngs)
    entries = bytearray()
    payload = bytearray()
    for s, data in pngs:
        dim = 0 if s == 256 else s
        entries.extend(struct.pack("<BBBBHHII", dim, dim, 0, 0, 1, 32, len(data), offset))
        payload.extend(data)
        offset += len(data)
    os.makedirs(os.path.dirname(out_path), exist_ok=True)
    with open(out_path, "wb") as f:
        f.write(header + bytes(entries) + bytes(payload))
    print(f"Generated ICO: {out_path} ({os.path.getsize(out_path)} B)")


if __name__ == "__main__":
    build_ico(r"E:\DevWork\elish_flasher_go\assets\app.ico")
