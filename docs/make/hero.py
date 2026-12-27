#!/usr/bin/env python3
"""Draws docs/hero.svg: the app's own exploded laptop, assembling and turning to its results.
Needs fonttools, brotli and uharfbuzz, and /tmp/machine.svg from shots.js. usage: hero.py OUTDIR"""
import io, re, sys, pathlib
import uharfbuzz as hb
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen

root = pathlib.Path(__file__).resolve().parents[2]
files = root / 'app/ui/node_modules/@fontsource-variable/estedad/files'
cache = {}
def font(script, weight):
    if (script, weight) not in cache:
        f = instantiateVariableFont(TTFont(files / f'estedad-{script}-wght-normal.woff2'), {'wght': weight}); f.flavor = None
        b = io.BytesIO(); f.save(b); cache[script, weight] = (TTFont(io.BytesIO(b.getvalue())), hb.Font(hb.Face(b.getvalue())))
    return cache[script, weight]

def text(s, x, y, size, weight, fill, script='latin', end=False):
    """Text as an outline, so that it needs no font where it is shown."""
    f, h = font(script, weight); buf = hb.Buffer(); buf.add_str(s); buf.guess_segment_properties(); hb.shape(h, buf)
    k = size / f['head'].unitsPerEm; pen = SVGPathPen(f.getGlyphSet(), lambda v: f'{v:.1f}'.rstrip('0').rstrip('.'))
    if end: x -= sum(p.x_advance for p in buf.glyph_positions) * k
    for g, p in zip(buf.glyph_infos, buf.glyph_positions):
        f.getGlyphSet()[f.getGlyphName(g.codepoint)].draw(TransformPen(pen, (k, 0, 0, -k, x + p.x_offset * k, y - p.y_offset * k))); x += p.x_advance * k
    return f'<path fill="{fill}" d="{pen.getCommands()}"/>'

PALE = ['#F2F7FB', '#BCCFE0', '#D3E0EC']
DONE = {'ok': ['#3CC486', '#1C8353', '#27A069'], 'watch': ['#FF9A4D', '#C65D16', '#E5752A']}
m = open('/tmp/machine.svg').read()
m = re.sub(r'^<svg[^>]*>|</svg>$', '', m)
css = []
for lv, cs in DONE.items():
    for n, (a, b) in enumerate(zip(PALE, cs)):
        css.append(f'@keyframes {lv}{n}{{0%{{fill:{a}}}35%{{fill:#FFD63D}}60%{{fill:#FFD63D}}100%{{fill:{b}}}}}.{lv}{n}{{animation:{lv}{n} 1s both}}')
        m = re.sub(rf'fill="{b}"', f'fill="{b}" class="{lv}{n}"', m)
m = re.sub(r'class="top"([^>]*?)class="(\w+)"', r'\1class="\2"', m)
seen = [0]
def part(x): seen[0] += 1; return f'<g class="p{seen[0]}">'
m = re.sub(r'<g class="part [^"]*">', part, m)
css += [f'.p{i} *{{animation-delay:{1.2 + .28 * i:.2f}s}}' for i in range(1, seen[0] + 1)]
W, H = 1280, 560
LOGO = '<g transform="translate({x} {y}) scale({s})"><path d="M16 15.5l13 6-13 6-13-6z" fill="#4F86BC"/><path d="M16 9.8l13 6-13 6-13-6z" fill="#FFD63D" stroke="#17457A" stroke-width="1.2"/><path d="M16 4l13 6-13 6-13-6z" fill="#fff" stroke="#17457A" stroke-width="1.2"/></g>'

def hero(name, body, mx, label):
    open(f'{sys.argv[1]}/{name}', 'w').write(f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" role="img" aria-label="{label}"><style>
.layer{{animation:lift 1.1s cubic-bezier(.2,.8,.2,1) both}}.l0{{animation:none}}.l1{{--from:122px}}.l2{{--from:244px}}.l3{{--from:366px}}@keyframes lift{{from{{transform:translateY(var(--from))}}}}
.guides line{{stroke:#9DBAD6;stroke-dasharray:2 6;opacity:.6}}{"".join(css)}
@media (prefers-reduced-motion:reduce){{*{{animation:none!important}}}}</style>
<defs><pattern id="g" width="40" height="40" patternUnits="userSpaceOnUse"><path d="M40 0H0V40" fill="none" stroke="#1F5590" stroke-width="2"/></pattern><clipPath id="c"><rect width="{W}" height="{H}" rx="20"/></clipPath></defs>
<g clip-path="url(#c)"><rect width="{W}" height="{H}" fill="#17457A"/><rect width="{W}" height="{H}" fill="url(#g)"/>{body}<g transform="translate({mx} -6) scale(.93)">{m}</g></g></svg>''')

hero('hero.svg', LOGO.format(x=58, y=88, s=2.9) + text('Bootopsy', 160, 162, 84, 800, '#fff')
     + text('Know what is wrong', 66, 278, 46, 750, '#FFD63D') + text('before you hand it over.', 66, 334, 46, 750, '#FFD63D')
     + text('A bootable USB app that opens up any PC or laptop,', 66, 402, 23, 450, '#D6E5F3') + text('tests every part and saves a report you can sign.', 66, 436, 23, 450, '#D6E5F3'), 575,
     'Bootopsy. Know what is wrong before you hand it over. A bootable USB app that opens up any PC or laptop, tests every part and saves a report you can sign.')
hero('hero-fa.svg', LOGO.format(x=1122, y=88, s=2.9) + text('Bootopsy', 1112, 162, 84, 800, '#fff', end=True)
     + text('قبل از تحویل', 1214, 278, 46, 750, '#FFD63D', 'arabic', True) + text('بدانید چه چیزی خراب است', 1214, 342, 46, 750, '#FFD63D', 'arabic', True)
     + text('از روی فلش بالا می‌آید، همه قطعات کامپیوتر و لپ‌تاپ را', 1214, 408, 23, 450, '#D6E5F3', 'arabic', True) + text('تست می‌کند و گزارشی آماده امضا ذخیره می‌کند', 1214, 446, 23, 450, '#D6E5F3', 'arabic', True), -60,
     'Bootopsy, a bootable USB app that tests the hardware of a PC or laptop')
