import os
import struct
import subprocess
import tempfile

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
SRC_ICON = os.path.join(ROOT, "packaging", "source_icon.png")
OUT_ICO = os.path.join(ROOT, "cmd", "ryo-ssh-desktop", "appicon.ico")
OUT_PNG = os.path.join(ROOT, "cmd", "ryo-ssh-desktop", "appicon.png")

sizes = [16, 32, 48, 64, 256]

with tempfile.TemporaryDirectory() as tmp:
    png_blobs = []
    for sz in sizes:
        p = os.path.join(tmp, f"icon_{sz}.png")
        subprocess.run(
            ["ffmpeg", "-y", "-loglevel", "error", "-i", SRC_ICON, "-vf", f"scale={sz}:{sz}:flags=lanczos", "-pix_fmt", "rgba", p],
            check=True,
        )
        with open(p, "rb") as f:
            png_blobs.append((sz, f.read()))
        if sz == 256:
            with open(OUT_PNG, "wb") as out_f:
                out_f.write(png_blobs[-1][1])

    # Build ICO header + directory + PNG image payloads
    header = struct.pack("<HHH", 0, 1, len(png_blobs))
    offset = 6 + 16 * len(png_blobs)
    entries = bytearray()
    data = bytearray()
    for sz, blob in png_blobs:
        w = 0 if sz >= 256 else sz
        h = 0 if sz >= 256 else sz
        entries.extend(struct.pack("<BBBBHHII", w, h, 0, 0, 1, 32, len(blob), offset))
        data.extend(blob)
        offset += len(blob)

    os.makedirs(os.path.dirname(OUT_ICO), exist_ok=True)
    with open(OUT_ICO, "wb") as f:
        f.write(header + entries + data)

print(f"Generated {OUT_ICO} and {OUT_PNG}")
