#!/usr/bin/env python3
"""Remove the green screen from the Yam pose sheets and align them.

Every input is a JPEG of the same character on bright green. The background is
flood-filled from the edges, the fringe is turned into a soft alpha, and green
spill on the brown outline is pulled out. All five poses are then cropped with
one shared box so they switch without jitter.
"""

import sys
from collections import deque
from pathlib import Path

import numpy as np
from PIL import Image

TARGET_W = 560
PAD = 28


def background_mask(rgb: np.ndarray) -> np.ndarray:
    r = rgb[:, :, 0].astype(np.int16)
    g = rgb[:, :, 1].astype(np.int16)
    b = rgb[:, :, 2].astype(np.int16)
    cand = (g > 80) & (g > r + 28) & (g > b + 28)
    h, w = cand.shape
    bg = np.zeros((h, w), dtype=bool)
    q = deque()
    for x in range(w):
        for y in (0, h - 1):
            if cand[y, x] and not bg[y, x]:
                bg[y, x] = True
                q.append((x, y))
    for y in range(h):
        for x in (0, w - 1):
            if cand[y, x] and not bg[y, x]:
                bg[y, x] = True
                q.append((x, y))
    while q:
        x, y = q.popleft()
        for nx, ny in ((x - 1, y), (x + 1, y), (x, y - 1), (x, y + 1)):
            if nx < 0 or ny < 0 or nx >= w or ny >= h:
                continue
            if bg[ny, nx] or not cand[ny, nx]:
                continue
            bg[ny, nx] = True
            q.append((nx, ny))
    return bg


def key_frame(rgb: np.ndarray, bg: np.ndarray) -> np.ndarray:
    """Return RGBA. Exterior green is transparent; edge spill is removed."""
    h, w, _ = rgb.shape
    r = rgb[:, :, 0].astype(np.int16)
    g = rgb[:, :, 1].astype(np.int16)
    b = rgb[:, :, 2].astype(np.int16)
    # Dilate the background a couple of pixels so the JPEG fringe is included.
    near = bg.copy()
    for _ in range(2):
        grown = near.copy()
        grown[1:] |= near[:-1]
        grown[:-1] |= near[1:]
        grown[:, 1:] |= near[:, :-1]
        grown[:, :-1] |= near[:, 1:]
        near = grown
    spill = (g - np.maximum(r, b)).clip(0, 255)
    alpha = np.full((h, w), 255, dtype=np.int16)
    alpha[bg] = 0
    fringe = near & ~bg
    # The closer a fringe pixel is to pure green, the more transparent it is.
    alpha[fringe] = (255 - spill[fringe] * 4).clip(0, 255)
    # Pull green out of every pixel that touches the screen, including a
    # one-pixel ring of the outline, so the dark stroke stays brown.
    touch = near
    excess = spill
    g2 = g.copy()
    g2[touch] = np.minimum(g[touch], np.maximum(r[touch], b[touch]) + 4)
    # Fully transparent pixels must not keep a green RGB value.
    out = np.zeros((h, w, 4), dtype=np.uint8)
    out[:, :, 0] = r.clip(0, 255).astype(np.uint8)
    out[:, :, 1] = g2.clip(0, 255).astype(np.uint8)
    out[:, :, 2] = b.clip(0, 255).astype(np.uint8)
    out[:, :, 3] = alpha.clip(0, 255).astype(np.uint8)
    out[alpha <= 0, :3] = 0
    return out


def content_box(rgba: np.ndarray, thresh: int = 16) -> tuple[int, int, int, int] | None:
    a = rgba[:, :, 3]
    ys, xs = np.where(a > thresh)
    if len(xs) == 0:
        return None
    return int(xs.min()), int(ys.min()), int(xs.max()), int(ys.max())


def main() -> None:
    if len(sys.argv) < 3:
        print("usage: key_green.py out_dir idle.jpg left.jpg right.jpg mouse.jpg blink.jpg", file=sys.stderr)
        sys.exit(2)
    out_dir = Path(sys.argv[1])
    names = ["idle", "left", "right", "mouse", "blink"]
    paths = sys.argv[2:]
    if len(paths) != 5:
        sys.exit("need exactly 5 images")
    frames = []
    for name, path in zip(names, paths):
        rgb = np.asarray(Image.open(path).convert("RGB"))
        bg = background_mask(rgb)
        rgba = key_frame(rgb, bg)
        frames.append(rgba)
        print(f"{name}: keyed {rgba.shape[1]}x{rgba.shape[0]} bg={int(bg.mean()*100)}%")
    boxes = [content_box(f) for f in frames]
    x0 = min(b[0] for b in boxes) - PAD
    y0 = min(b[1] for b in boxes) - PAD
    x1 = max(b[2] for b in boxes) + PAD
    y1 = max(b[3] for b in boxes) + PAD
    h, w = frames[0].shape[:2]
    x0, y0 = max(0, x0), max(0, y0)
    x1, y1 = min(w - 1, x1), min(h - 1, y1)
    print(f"union box {x0},{y0} {x1},{y1}")
    cropped = [f[y0 : y1 + 1, x0 : x1 + 1] for f in frames]
    cw, ch = cropped[0].shape[1], cropped[0].shape[0]
    scale = TARGET_W / cw
    tw, th = TARGET_W, max(1, int(round(ch * scale)))
    out_dir.mkdir(parents=True, exist_ok=True)
    for name, fr in zip(names, cropped):
        im = Image.fromarray(fr, "RGBA").resize((tw, th), Image.Resampling.LANCZOS)
        # Resize can reintroduce a faint green average on the edge. Despill again.
        arr = np.asarray(im).astype(np.int16)
        a = arr[:, :, 3]
        edge = (a > 0) & (a < 250)
        r, g, b = arr[:, :, 0], arr[:, :, 1], arr[:, :, 2]
        spill = g > np.maximum(r, b) + 6
        fix = edge & spill
        g = g.copy()
        g[fix] = np.maximum(r[fix], b[fix])
        arr[:, :, 1] = g
        arr[a == 0, :3] = 0
        im = Image.fromarray(arr.astype(np.uint8), "RGBA")
        dest = out_dir / f"{name}.png"
        im.save(dest, "PNG")
        print(f"wrote {dest} {im.size}")


if __name__ == "__main__":
    main()
