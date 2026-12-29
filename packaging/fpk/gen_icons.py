import os
import struct
import zlib

def make_png(size: int, out_path: str):
    pixels = bytearray(size * size * 4)
    r_corner = size * 0.22

    def in_rounded_rect(x, y):
        if x < r_corner and y < r_corner:
            return (x - r_corner) ** 2 + (y - r_corner) ** 2 <= r_corner ** 2
        if x >= size - r_corner and y < r_corner:
            return (x - (size - 1 - r_corner)) ** 2 + (y - r_corner) ** 2 <= r_corner ** 2
        if x < r_corner and y >= size - r_corner:
            return (x - r_corner) ** 2 + (y - (size - 1 - r_corner)) ** 2 <= r_corner ** 2
        if x >= size - r_corner and y >= size - r_corner:
            return (x - (size - 1 - r_corner)) ** 2 + (y - (size - 1 - r_corner)) ** 2 <= r_corner ** 2
        return True

    # Draw ">_" terminal glyph inside normalized [0, 1] space
    def is_glyph(nx, ny):
        # ">" chevron on left
        if 0.23 <= nx <= 0.47 and 0.30 <= ny <= 0.66:
            mid = 0.48
            target_x = 0.25 + (0.20 * (1.0 - abs(ny - mid) / 0.18))
            if abs(nx - target_x) < 0.048:
                return True
        # "_" underscore on right
        if 0.52 <= nx <= 0.77 and 0.60 <= ny <= 0.69:
            return True
        return False

    for y in range(size):
        ny = y / float(size)
        for x in range(size):
            nx = x / float(size)
            idx = (y * size + x) * 4
            if not in_rounded_rect(x, y):
                pixels[idx:idx+4] = b"\x00\x00\x00\x00"
                continue
            # Deep slate-blue to cyan accent gradient background
            t = (nx + ny) * 0.5
            r = int(15 + t * 20)
            g = int(28 + t * 52)
            b = int(58 + t * 92)
            if is_glyph(nx, ny):
                r, g, b = 240, 248, 255
            elif 0.06 <= nx <= 0.94 and 0.06 <= ny <= 0.94 and (nx < 0.08 or nx > 0.92 or ny < 0.08 or ny > 0.92):
                r, g, b = 56, 189, 248
            pixels[idx] = r
            pixels[idx+1] = g
            pixels[idx+2] = b
            pixels[idx+3] = 255

    raw = bytearray()
    stride = size * 4
    for y in range(size):
        raw.append(0)
        raw.extend(pixels[y * stride:(y + 1) * stride])

    def chunk(tag: bytes, data: bytes) -> bytes:
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data) & 0xFFFFFFFF)

    ihdr = struct.pack(">IIBBBBB", size, size, 8, 6, 0, 0, 0)
    png = b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", ihdr) + chunk(b"IDAT", zlib.compress(bytes(raw), 9)) + chunk(b"IEND", b"")
    os.makedirs(os.path.dirname(out_path), exist_ok=True)
    with open(out_path, "wb") as f:
        f.write(png)

if __name__ == "__main__":
    base = os.path.dirname(os.path.abspath(__file__))
    pkg = os.path.join(base, "ryo-ssh")
    make_png(64, os.path.join(pkg, "ICON.PNG"))
    make_png(256, os.path.join(pkg, "ICON_256.PNG"))
    make_png(64, os.path.join(pkg, "app", "ui", "images", "icon_64.png"))
    make_png(128, os.path.join(pkg, "app", "ui", "images", "icon_128.png"))
    make_png(256, os.path.join(pkg, "app", "ui", "images", "icon_256.png"))
    print("Generated icons successfully.")
