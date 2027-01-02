"""Build the four self-contained Hikari README banners.

Run pnpm install in web/ first, then from the repository root:

    python -m pip install fonttools brotli uharfbuzz
    python scripts/banner/banner.py

HarfBuzz shapes the project's Onest fonts. Outlines keep the same lettering in
GitHub's image proxy and in viewers without Onest or support for web fonts.
"""

import glob
import io
import os
from html import escape

import uharfbuzz as hb
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
OUT = os.path.join(ROOT, ".github", "assets")
W, H = 1280, 360


def font_file(package, name):
    """A fontsource file: pnpm links web/node_modules/@fontsource-variable/<package> into
    its store, and the link does not survive a Docker bind mount on Windows."""
    for pattern in (
        os.path.join(ROOT, "web", "node_modules", "@fontsource-variable", package, "files", name),
        os.path.join(ROOT, "web", "node_modules", ".pnpm", f"@fontsource-variable+{package}@*", "node_modules", "@fontsource-variable", package, "files", name),
    ):
        found = sorted(glob.glob(pattern))
        if found:
            return found[-1]
    raise FileNotFoundError(f"{package}/{name}: run pnpm install in web/")


class Face:
    """A variable font pinned to one weight: HarfBuzz shapes, fontTools draws."""

    def __init__(self, files, weight):
        self.fonts = []
        for package, name in files:
            src = TTFont(font_file(package, name))
            src.flavor = None
            static = instantiateVariableFont(src, {"wght": weight}, inplace=False)
            buf = io.BytesIO()
            static.save(buf)
            face = hb.Face(buf.getvalue())
            font = hb.Font(face)
            self.fonts.append((static, font, static.getBestCmap(), static.getGlyphOrder(), face.upem))

    def segments(self, text):
        """Split Latin and Cyrillic runs, keeping spaces with the preceding run."""
        runs = []
        for ch in text:
            covering = next((f for f in self.fonts if ord(ch) in f[2]), None)
            if covering is None:
                raise ValueError(f"no font covers {ch!r}")
            if runs and (ch == " " or runs[-1][0] is covering):
                runs[-1][1].append(ch)
            else:
                runs.append((covering, [ch]))
        return [(f, "".join(chars)) for f, chars in runs]

    def run(self, text, size, tracking=0.0):
        """Shapes text: (paths as one SVG path string at origin, advance width)."""
        x, parts = 0.0, []
        for (static, font, _, order, upem), chunk in self.segments(text):
            buf = hb.Buffer()
            buf.add_str(chunk)
            buf.guess_segment_properties()
            hb.shape(font, buf, {"kern": True, "liga": True})
            glyphs = static.getGlyphSet()
            k = size / upem
            for info, pos in zip(buf.glyph_infos, buf.glyph_positions):
                pen = SVGPathPen(glyphs, ntos=num)
                glyphs[order[info.codepoint]].draw(TransformPen(pen, (k, 0, 0, -k, x + pos.x_offset * k, -pos.y_offset * k)))
                cmd = pen.getCommands()
                if cmd:
                    parts.append(cmd)
                x += pos.x_advance * k + tracking * size
        return " ".join(parts), x - tracking * size


def num(v):
    return f"{v:.2f}".rstrip("0").rstrip(".") if abs(v) >= 0.005 else "0"


THEMES = {
    "light": {
        "paper": "#f2efff", "ink": "#221c34", "text": "#433b56",
        "chip": "#e0d7ff", "on_chip": "#43248a",
        "sky": "#e2d8ff", "halo": "#d1c0ff", "orbit": "#8056dc",
        "sun": "#6842cc", "letter": "#ffffff", "underline": "#95efcf",
        "spark": "#6842cc", "node": "#5631b4",
    },
    "dark": {
        "paper": "#211c30", "ink": "#f8f5ff", "text": "#ded6ee",
        "chip": "#453368", "on_chip": "#e5dbff",
        "sky": "#322452", "halo": "#493572", "orbit": "#bea0ff",
        "sun": "#c4abff", "letter": "#321569", "underline": "#146851",
        "spark": "#cbb7ff", "node": "#d4c0ff",
    },
}

COPY = {
    "en": {
        "tagline": "VPN panel on the mihomo core",
        "fork": "Unofficial fork of mikan",
        "notice": "Hikari is an unofficial fork of mikan. The mikan project is not affiliated with Hikari and does not support it.",
    },
    "ru": {
        "tagline": "VPN-панель на ядре mihomo",
        "fork": "Неофициальный форк mikan",
        "notice": "Hikari — неофициальный форк mikan. Hikari не связан с проектом mikan и не поддерживается им.",
    },
}


SPARK = "M0-32Q3-3 32 0Q3 3 0 32Q-3 3-32 0Q-3-3 0-32Z"


def illustration(t):
    """The login screen's scalloped H, with the site's server and shield."""
    petals = "\n".join(
        f'      <circle cy="-100" r="43" transform="rotate({angle})"/>'
        for angle in range(0, 360, 30)
    )
    return f"""<g transform="translate(984 180)">
  <circle cx="44" r="321" fill="{t['sky']}"/>
  <circle r="201" fill="{t['halo']}"/>
  <g fill="none" stroke="{t['orbit']}" stroke-width="2.5">
    <ellipse rx="272" ry="94" transform="rotate(-24)"/>
    <ellipse rx="246" ry="90" transform="rotate(23)" stroke-dasharray="3 11" stroke-linecap="round"/>
  </g>
  <g transform="rotate(-11)">
    <g fill="{t['sun']}">
      <circle r="120"/>
{petals}
    </g>
    <path d="M-42-55V42M42-55V42M-42-7H42" fill="none" stroke="{t['letter']}" stroke-width="32" stroke-linecap="round"/>
    <rect x="-31" y="69" width="62" height="14" rx="7" fill="{t['underline']}"/>
  </g>
  <g transform="translate(-198 -81) rotate(-14)">
    <rect x="-52" y="-48" width="104" height="96" rx="34" fill="#95efcf"/>
    <g fill="none" stroke="#134f43" stroke-width="5">
      <rect x="-26" y="-23" width="52" height="18" rx="6"/>
      <rect x="-26" y="5" width="52" height="18" rx="6"/>
    </g>
    <path d="M-15-14h1M-15 14h1" stroke="#134f43" stroke-linecap="round" stroke-width="6"/>
  </g>
  <g transform="translate(194 81) rotate(13)">
    <rect x="-53" y="-53" width="106" height="106" rx="39" fill="#ffc59a"/>
    <path d="M0-30 25-20V-2Q25 18 0 31Q-25 18-25-2V-20ZM-11-1l8 8L12-9" fill="none" stroke="#63301f" stroke-linejoin="round" stroke-linecap="round" stroke-width="5.5"/>
  </g>
  <path transform="translate(184 -90)" d="{SPARK}" fill="{t['spark']}"/>
  <path transform="translate(-165 88) scale(.86)" d="{SPARK}" fill="{t['spark']}"/>
  <circle cx="-234" cy="127" r="11" fill="#ffac76"/>
  <circle cx="237" cy="-57" r="9" fill="{t['node']}"/>
  <circle cx="130" cy="-137" r="7" fill="#32bf9a"/>
</g>"""


def banner(lang, theme, display, ui, label):
    t, c = THEMES[theme], COPY[lang]
    title = escape(f"Hikari — {c['tagline']}")
    word, word_width = display.run("Hikari", 150, tracking=-0.038)
    tag, _ = ui.run(c["tagline"], 41, tracking=-0.018)
    fork, width = label.run(c["fork"], 27, tracking=-0.008)

    return f"""<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}" lang="{lang}" role="img" aria-labelledby="title" aria-describedby="desc">
<title id="title">{title}</title>
<desc id="desc">{escape(c['notice'])}</desc>
<defs>
  <clipPath id="bounds"><rect width="{W}" height="{H}" rx="44"/></clipPath>
</defs>
<g clip-path="url(#bounds)">
<rect width="{W}" height="{H}" fill="{t['paper']}"/>
{illustration(t)}
</g>
<g transform="translate(68 0)">
  <path transform="translate(-9 155)" fill="{t['ink']}" d="{word}"/>
  <g transform="translate({num(word_width + 40)} 81)">
    <path d="{SPARK}" fill="{t['spark']}"/>
    <circle cx="30" cy="32" r="7" fill="#36bf9b"/>
  </g>
  <path transform="translate(0 222)" fill="{t['text']}" d="{tag}"/>
  <g transform="translate(0 254)">
    <rect width="{num(width + 84)}" height="56" rx="28" fill="{t['chip']}"/>
    <g transform="translate(33 28)" fill="none" stroke="{t['on_chip']}" stroke-width="2.8">
      <circle cx="-10" cy="-10" r="4"/>
      <circle cx="10" cy="-10" r="4"/>
      <circle cy="11" r="4"/>
      <path d="M-10-6V-3Q-10 1-6 1H6Q10 1 10-3V-6M0 1V7"/>
    </g>
    <path transform="translate(59 37)" fill="{t['on_chip']}" d="{fork}"/>
  </g>
</g>
</svg>
"""


def main():
    onest = [("onest", f"onest-{script}-wght-normal.woff2") for script in ("latin", "cyrillic")]
    display, ui, label = (Face(onest, weight) for weight in (770, 540, 590))
    os.makedirs(OUT, exist_ok=True)
    for lang in COPY:
        for theme in THEMES:
            path = os.path.join(OUT, f"banner-{lang}-{theme}.svg")
            with open(path, "w", encoding="utf-8", newline="\n") as f:
                f.write(banner(lang, theme, display, ui, label))
            print(path, os.path.getsize(path), "bytes")


if __name__ == "__main__":
    main()
