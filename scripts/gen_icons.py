#!/usr/bin/env python3
"""Regenera PNG/ICO desde assets/icon.svg (o geometría por defecto)."""
from pathlib import Path

try:
    from PIL import Image, ImageDraw
except ImportError:
    raise SystemExit("Instalá Pillow: pip install pillow")

ROOT = Path(__file__).resolve().parents[1]
ASSETS = ROOT / "assets"


def make(size: int) -> Image.Image:
    im = Image.new("RGBA", (size, size), (11, 18, 32, 255))
    d = ImageDraw.Draw(im)
    m = max(1, size // 10)
    d.ellipse([m, m, size - m - 1, size - m - 1], fill=(29, 185, 84, 255))
    return im


def main() -> None:
    ASSETS.mkdir(parents=True, exist_ok=True)
    make(256).save(ASSETS / "icon.png")
    make(48).save(ASSETS / "icon-48.png")
    make(32).save(ASSETS / "tray.png")
    sizes = [16, 32, 48, 256]
    imgs = [make(s) for s in sizes]
    imgs[0].save(ASSETS / "icon.ico", sizes=[(i.width, i.height) for i in imgs])
    print("icons OK →", ASSETS)


if __name__ == "__main__":
    main()
