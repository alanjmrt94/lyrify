#!/usr/bin/env python3
"""Genera PNG/ICO finales desde assets/source/glyph-icon-set.jpg (set 2×2)."""
from __future__ import annotations

from pathlib import Path

try:
    from PIL import Image, ImageFilter
except ImportError:
    raise SystemExit("Instalá Pillow: pip install pillow")

ROOT = Path(__file__).resolve().parents[1]
ASSETS = ROOT / "assets"
SOURCE = ASSETS / "source"
QUAD_DIR = SOURCE / "quadrants"
APPICON = ROOT / "internal" / "appicon"

APP_SIZES = (16, 32, 48, 64, 128, 256, 512)
TRAY_SIZES = (16, 22, 24, 32, 48)
ICO_SIZES = ((16, 16), (32, 32), (48, 48), (256, 256))
GITHUB_SIZE = 1024
MASTER_SIZE = 512

# El set no está partido exacto a 512: la fila superior es ~532 px de alto.
SPLIT_X = 512
SPLIT_Y = 533


def _luma(r: int, g: int, b: int) -> float:
    return 0.299 * r + 0.587 * g + 0.114 * b


def _is_green(r: int, g: int, b: int) -> bool:
    return g > 70 and g >= r + 15 and g >= b + 10


def tray_white_on_transparent(rgb: Image.Image) -> Image.Image:
    """Glifo blanco sobre negro → blanco con alfa (fondo limpio)."""
    rgb = rgb.convert("RGB")
    out = Image.new("RGBA", rgb.size)
    px_in, px_out = rgb.load(), out.load()
    w, h = rgb.size
    for y in range(h):
        for x in range(w):
            lum = _luma(*px_in[x, y])
            if lum < 28:
                a = 0
            elif lum > 230:
                a = 255
            else:
                a = int(round((lum - 28) * (255 / (230 - 28))))
            px_out[x, y] = (255, 255, 255, max(0, min(255, a)))
    return out


def tray_black_on_transparent(rgb: Image.Image) -> Image.Image:
    """Glifo negro sobre blanco → negro con alfa (fondo limpio)."""
    rgb = rgb.convert("RGB")
    out = Image.new("RGBA", rgb.size)
    px_in, px_out = rgb.load(), out.load()
    w, h = rgb.size
    for y in range(h):
        for x in range(w):
            lum = _luma(*px_in[x, y])
            if lum > 228:
                a = 0
            elif lum < 30:
                a = 255
            else:
                a = int(round((228 - lum) * (255 / (228 - 30))))
            px_out[x, y] = (0, 0, 0, max(0, min(255, a)))
    return out


def app_icon_transparent(rgb: Image.Image) -> Image.Image:
    """Círculo verde + glifo; fondo (blanco o negro) → transparente."""
    rgb = rgb.convert("RGB")
    w, h = rgb.size
    px_in = rgb.load()

    # Centro / radio del círculo verde.
    gx = gy = n = 0
    for y in range(h):
        for x in range(w):
            if _is_green(*px_in[x, y]):
                gx += x
                gy += y
                n += 1
    if n < 100:
        raise SystemExit("No se detectó el círculo verde del icono de app")
    cx, cy = gx / n, gy / n
    max_r2 = 0.0
    for y in range(h):
        for x in range(w):
            if _is_green(*px_in[x, y]):
                max_r2 = max(max_r2, (x - cx) ** 2 + (y - cy) ** 2)
    radius = max_r2**0.5 + 1.5
    feather = max(1.5, radius * 0.02)

    out = Image.new("RGBA", (w, h))
    px_out = out.load()
    for y in range(h):
        for x in range(w):
            r, g, b = px_in[x, y]
            dist = ((x - cx) ** 2 + (y - cy) ** 2) ** 0.5
            if dist > radius + feather:
                px_out[x, y] = (0, 0, 0, 0)
                continue

            # Descartar restos del fondo negro/blanco del cuadrante.
            lum = _luma(r, g, b)
            green = _is_green(r, g, b)
            glyph = lum > 190 and abs(r - g) < 45 and abs(g - b) < 45
            if not green and not glyph and lum < 55:
                px_out[x, y] = (0, 0, 0, 0)
                continue

            if dist > radius:
                # Borde suave: solo verde (anti-alias del círculo).
                if not green:
                    px_out[x, y] = (0, 0, 0, 0)
                    continue
                edge_a = int(round(255 * (1 - (dist - radius) / feather)))
                px_out[x, y] = (r, g, b, max(0, min(255, edge_a)))
                continue

            px_out[x, y] = (r, g, b, 255)
    return out


def resize_rgba(im: Image.Image, size: int) -> Image.Image:
    return im.resize((size, size), Image.Resampling.LANCZOS)


def resize_rgba_premultiplied(im: Image.Image, size: int) -> Image.Image:
    """LANCZOS con alfa premultiplicado: evita el halo oscuro en bordes transparentes."""
    im = im.convert("RGBA")
    return im.convert("RGBa").resize((size, size), Image.Resampling.LANCZOS).convert("RGBA")


def split_quadrants(set_path: Path) -> dict[str, Image.Image]:
    im = Image.open(set_path).convert("RGB")
    if im.size != (1024, 1024):
        im = im.resize((1024, 1024), Image.Resampling.LANCZOS)

    boxes = {
        "tray_white_on_black": (0, 0, SPLIT_X, SPLIT_Y),
        "tray_black_on_white": (SPLIT_X, 0, 1024, SPLIT_Y),
        "app_on_white": (0, SPLIT_Y, SPLIT_X, 1024),
        "app_on_black": (SPLIT_X, SPLIT_Y, 1024, 1024),
    }
    out: dict[str, Image.Image] = {}
    for name, box in boxes.items():
        q = im.crop(box).resize((MASTER_SIZE, MASTER_SIZE), Image.Resampling.LANCZOS)
        out[name] = q
        q.save(QUAD_DIR / f"{name}.png")
    return out


def save_app_sizes(master: Image.Image) -> None:
    for size in APP_SIZES:
        resize_rgba(master, size).save(ASSETS / f"icon-{size}.png", optimize=True)
    resize_rgba(master, 512).save(ASSETS / "icon.png", optimize=True)
    # Pillow reescala el master a cada tamaño pedido en sizes=.
    master.save(ASSETS / "icon.ico", format="ICO", sizes=list(ICO_SIZES))


def crop_to_mark(im: Image.Image, pad_ratio: float = 0.03) -> Image.Image:
    """Recorta el círculo y deja un margen chico para que el icono llene el panel."""
    im = im.convert("RGBA")
    bbox = im.getbbox()
    if bbox is None:
        return im
    cropped = im.crop(bbox)
    w, h = cropped.size
    pad = max(1, int(round(max(w, h) * pad_ratio)))
    out = Image.new("RGBA", (w + 2 * pad, h + 2 * pad), (0, 0, 0, 0))
    out.paste(cropped, (pad, pad), cropped)
    side = max(out.size)
    square = Image.new("RGBA", (side, side), (0, 0, 0, 0))
    square.paste(out, ((side - out.size[0]) // 2, (side - out.size[1]) // 2), out)
    return square


def _is_glyph_pixel(r: int, g: int, b: int) -> bool:
    """Glifo blanco o anti-alias claro. El brillo del círculo verde no cuenta."""
    lum = _luma(r, g, b)
    mn = min(r, g, b)
    sat = max(r, g, b) - mn
    if lum < 95:
        return False
    if sat <= 55 and mn >= 90:
        return True
    # Mezcla blanco+verde del borde del glifo: canal mínimo alto.
    if lum >= 130 and mn >= 85 and sat <= 90:
        return True
    return False


def recolor_glyph_black(im: Image.Image) -> Image.Image:
    """Pasa el glifo blanco a negro para que se lea sobre el verde en tamaño de bandeja."""
    im = im.convert("RGBA").copy()
    px = im.load()
    w, h = im.size
    for y in range(h):
        for x in range(w):
            r, g, b, a = px[x, y]
            if a < 8:
                continue
            if _is_glyph_pixel(r, g, b):
                px[x, y] = (0, 0, 0, a)
    return im


def make_tray_mark(app: Image.Image, size: int = 64) -> Image.Image:
    """Círculo verde recortado + glifo negro, pensado para AppIndicator."""
    tight = crop_to_mark(app)
    return recolor_glyph_black(resize_rgba_premultiplied(tight, size))


def save_tray_sizes(white: Image.Image, black: Image.Image) -> None:
    white = white.filter(ImageFilter.SMOOTH)
    black = black.filter(ImageFilter.SMOOTH)
    for size in TRAY_SIZES:
        resize_rgba(white, size).save(ASSETS / f"tray-{size}.png", optimize=True)
        resize_rgba(black, size).save(ASSETS / f"tray-dark-{size}.png", optimize=True)
    resize_rgba(black, 32).save(ASSETS / "tray-dark.png", optimize=True)


def sync_embed() -> None:
    APPICON.mkdir(parents=True, exist_ok=True)
    for name in ("tray.png", "icon.png", "icon.ico"):
        (APPICON / name).write_bytes((ASSETS / name).read_bytes())


def _alpha_stats(im: Image.Image) -> tuple[int, int, int]:
    hist = im.split()[3].histogram()
    return hist[0], sum(hist[1:255]), hist[255]


def main() -> None:
    set_path = SOURCE / "glyph-icon-set.jpg"
    if not set_path.is_file():
        raise SystemExit(
            f"Falta {set_path}. Copiá el set 2×2 a assets/source/glyph-icon-set.jpg"
        )

    QUAD_DIR.mkdir(parents=True, exist_ok=True)
    ASSETS.mkdir(parents=True, exist_ok=True)

    quads = split_quadrants(set_path)

    tray_white = tray_white_on_transparent(quads["tray_white_on_black"])
    tray_black = tray_black_on_transparent(quads["tray_black_on_white"])
    app = app_icon_transparent(quads["app_on_black"])

    tray_white.save(ASSETS / "tray-master.png", optimize=True)
    tray_black.save(ASSETS / "tray-dark-master.png", optimize=True)
    app.save(ASSETS / "icon-master.png", optimize=True)

    save_app_sizes(app)
    save_tray_sizes(tray_white, tray_black)
    make_tray_mark(app, 64).save(ASSETS / "tray.png", optimize=True)
    resize_rgba_premultiplied(crop_to_mark(app), 64).save(ASSETS / "panel-icon.png", optimize=True)

    resize_rgba(app, GITHUB_SIZE).save(ASSETS / "github.png", optimize=True)
    dark_bg = Image.new("RGBA", (GITHUB_SIZE, GITHUB_SIZE), (11, 18, 32, 255))
    g = resize_rgba(app, GITHUB_SIZE)
    dark_bg.paste(g, (0, 0), g)
    dark_bg.save(ASSETS / "github-dark.png", optimize=True)

    sync_embed()

    zt, pt, ot = _alpha_stats(Image.open(ASSETS / "icon.png"))
    print("icons OK →", ASSETS)
    print(f"  icon.png alpha: transparent={zt} partial={pt} opaque={ot}")
    print("  app:", ", ".join(str(s) for s in APP_SIZES), "+ icon.ico + github.png")
    print("  tray:", ", ".join(str(s) for s in TRAY_SIZES), "(glifo) + tray.png círculo verde / glifo negro")
    print("  embed →", APPICON)


if __name__ == "__main__":
    main()
