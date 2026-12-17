#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Mirrors the real UI: dark premium dashboard, soft magenta neon,
constellation of heritage pieces linked by lines, floating glass cards.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#ec4899"
ACCENT2 = "#d946ef"
SOFT = "#f9a8d4"

# demo constellation: (label, x, y, degree) in hero-panel coordinates
NODES = [
    ("Brass astrolabe", 330, 250, 5),
    ("Silk sea chart", 500, 330, 4),
    ("Clay star tablet", 190, 420, 3),
    ("Brass telescope", 520, 195, 3),
    ("Silk banner", 430, 520, 5),
    ("Stone calendar", 210, 590, 3),
    ("Wooden mask", 545, 575, 3),
    ("Granite millstone", 105, 235, 0),
]
EDGES = [(0, 1), (0, 2), (0, 3), (0, 4), (0, 5), (1, 4), (1, 2), (2, 5),
         (4, 5), (4, 6), (5, 6), (3, 5), (1, 3), (2, 4), (3, 4)]


def font(size, bold=False):
    p = ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
         else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (20, 8, 24))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        r = int(20 + 16 * y / H); g = int(8 + 6 * y / H); b = int(24 + 22 * y / H)
        d.line([(0, y), (W, y)], fill=(r, g, b))
    d.ellipse([-200, -240, 440, 300], fill=hx(ACCENT) + (52,))
    d.ellipse([980, 560, 1420, 980], fill=hx(ACCENT2) + (30,))
    # faint background constellation
    bg = [(30, 720), (180, 730), (360, 715), (560, 730), (760, 718), (980, 730), (1160, 715)]
    d.line(bg, fill=hx(ACCENT) + (70,), width=2)
    for i in range(46):
        x = (i * 197 + 53) % 1160 + 20
        y = (i * 131 + 89) % 690 + 30
        d.ellipse([x - 2, y - 2, x + 2, y + 2], fill=hx(SOFT) + (110,))
    # top bar pills
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18), outline=hx(ACCENT) + (120,))
    d.text((72, 50), "✦ ARA 1308 · Cultural Heritage Explorer", font=font(24, True), fill=(255, 238, 249))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(43, 7, 30) if i == 0 else (251, 207, 232))
    d.text((52, 116), "Constellation of pieces", font=font(30, True), fill=(255, 244, 250))
    # hero constellation panel (floating glass card)
    d.rounded_rectangle([48, 172, 700, 700], 32, fill=(255, 255, 255, 15), outline=hx(ACCENT) + (110,), width=2)
    pulse = 0.5 + 0.5 * math.sin(t * math.pi * 2)
    for a, b in EDGES:
        _, x1, y1, _ = NODES[a]
        _, x2, y2, _ = NODES[b]
        strong = (a, b) in [(0, 1), (0, 3), (1, 4)]
        d.line([(x1, y1), (x2, y2)], fill=hx(ACCENT) + (235 if strong else 120,),
               width=5 if strong else 2)
    for i, (label, x, y, deg) in enumerate(NODES):
        r = 10 + deg * 3 + (3 * pulse if i == 0 else 0)
        if i == 0:  # halo on the hub star
            hr = r + 12 + 8 * pulse
            d.ellipse([x - hr, y - hr, x + hr, y + hr], outline=hx(SOFT) + (150,), width=3)
        fill = (107, 114, 128) if deg == 0 else hx(ACCENT if deg >= 4 else "#f472b6")
        d.ellipse([x - r, y - r, x + r, y + r], fill=fill, outline=(255, 228, 247), width=3)
        d.text((x + r + 8, y - 11), label, font=font(17, deg >= 4), fill=(251, 207, 232))
    d.text((76, 656), "hub: Brass astrolabe · degree 5", font=font(19, True), fill=hx(SOFT))
    # side KPI cards
    cards = [("PIECES", "8"), ("CONNECTIONS", "15"), ("CURIOUS PAIRS", "3"), ("ISOLATED", "1")]
    for i, (lab, val) in enumerate(cards):
        y = 172 + i * 134
        d.rounded_rectangle([732, y, 1152, y + 116], 28, fill=(255, 255, 255, 17), outline=hx(ACCENT) + (90,))
        d.text((762, y + 18), lab, font=font(18, True), fill=hx(SOFT))
        d.text((762, y + 46), val, font=font(42, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
