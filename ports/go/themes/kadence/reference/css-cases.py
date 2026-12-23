# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Random theme mods for the styles goldens: each case changes some of the
# options the dynamic CSS reads, starting from their defaults in
# kd/defaults_gen.go, into values of the same shape. Prints one case a
# line, by tabs: fixture, case, URL and the mods as base64 JSON.
#   python3 -I reference/css-cases.py [count] [seed]
import base64
import json
import os
import random
import re
import sys

here = os.path.dirname(os.path.abspath(__file__))
source = open(os.path.join(here, '..', 'kd', 'defaults_gen.go')).read()
defaults = json.loads(json.loads(re.search(r'const defaultsJSON = (".*")\n', source).group(1)))

count = int(sys.argv[1]) if len(sys.argv) > 1 else 400
rng = random.Random(int(sys.argv[2]) if len(sys.argv) > 2 else 1602)

prefixes = ('header_', 'footer_', 'buttons_', 'brand_', 'logo_', 'primary_navigation', 'secondary_navigation',
            'dropdown_navigation', 'mobile_', 'transparent_', 'scroll_up', 'post_', 'page_', 'search_archive',
            'sidebar_', 'boxed_', 'content_', 'site_background', 'base_font', 'heading_font', 'h1_font', 'h2_font',
            'h3_font', 'h4_font', 'h5_font', 'h6_font', 'title_above', 'above_title', 'link_color', '404_',
            'image_border', 'use_logo_icon', 'font_rendering', 'load_base_italic', 'google_subsets', 'enable_preload',
            'lightbox', 'ie11_basic_support', 'enable_scroll_to_id')
keys = sorted(k for k in defaults if k.startswith(prefixes))

units = ['px', 'em', 'rem', '%', 'vw', 'vh']
colors = ['palette1', 'palette3', 'palette9', 'palette10', 'palette15', '#ff0000', '#00f', 'rgba(0,0,0,0.3)',
          'linear-gradient(90deg,#000 0%,#fff 100%)', 'radial-gradient(#111,#eee)', 'var(--x)', '']
numbers = [0, 1, 2, 3.5, 10, 15, 24, 100, 300, '', '0', '1.5', '12']
styles = ['solid', 'dashed', 'dotted', 'double', 'none', '']
families = [('Roboto', True), ('Open Sans', True), ('Lato', True), ('inherit', False), ('Georgia', False),
            ('Helvetica Neue', False), ('"Times New Roman", serif', False), ('', False)]
variants = ['regular', 'italic', '300', '300italic', '500', '700', '700italic', '900']
choices = {
    'header_sticky': ['no', 'main', 'top', 'bottom', 'top_main', 'top_main_bottom'],
    'mobile_header_sticky': ['no', 'main', 'top_main'],
    'header_popup_layout': ['fullwidth', 'sidepanel'],
    'primary_navigation_style': ['standard', 'underline', 'fullheight'],
    'secondary_navigation_style': ['standard', 'underline', 'fullheight'],
    'header_social_brand': ['', 'always', 'onhover', 'untilhover'],
    'header_mobile_social_brand': ['', 'always', 'onhover', 'untilhover'],
    'footer_social_brand': ['', 'always', 'onhover', 'untilhover'],
    'post_title_layout': ['normal', 'above'],
    'page_title_layout': ['normal', 'above'],
    'post_archive_title_layout': ['normal', 'above'],
    'search_archive_title_layout': ['normal', 'above'],
    'post_layout': ['normal', 'left', 'right', 'narrow', 'fullwidth'],
    'page_layout': ['normal', 'left', 'right'],
}
desk_items = ['logo', 'navigation', 'navigation-2', 'search', 'button', 'social', 'html']
mobile_items = ['mobile-logo', 'popup-toggle', 'mobile-social', 'mobile-button', 'mobile-html', 'search']
footer_items = ['footer-social', 'footer-html', 'footer-navigation', 'footer-widget1']
socials = ['facebook', 'twitter', 'wordpress', 'bluesky', 'email', 'custom1', 'github']


def color():
    return rng.choice(colors)


def font():
    family, google = rng.choice(families)
    f = {}
    for k in ('size', 'lineHeight', 'letterSpacing'):
        if rng.random() < 0.7:
            f[k] = {d: rng.choice(numbers) for d in ('desktop', 'tablet', 'mobile') if rng.random() < 0.7}
    for k, opts in (('sizeType', units), ('lineType', ['', '-', 'px', 'em']), ('spacingType', ['em', 'px', ''])):
        if rng.random() < 0.5:
            f[k] = rng.choice(opts)
    if family:
        f['family'] = family
        f['google'] = google
        f['variant'] = rng.choice(variants) if rng.random() < 0.8 else rng.sample(variants, 3)
        if rng.random() < 0.3:
            f['fallback'] = rng.choice(['display', 'handwriting', 'serif', ''])
        if google and rng.random() < 0.3:
            f['subset'] = rng.choice(['latin-ext', 'greek', 'cyrillic'])
    for k, opts in (('weight', ['400', '700', '']), ('style', ['italic', 'normal', '']),
                    ('transform', ['uppercase', 'none', '']), ('color', colors)):
        if rng.random() < 0.4:
            f[k] = rng.choice(opts)
    if rng.random() < 0.1:
        f.update(clamped=True, minFontSize=rng.choice([12, 14, 1]), maxFontSize=rng.choice([20, 32, 3]),
                 minScreenSize=320, maxScreenSize=rng.choice([1024, 1280]), fontSizeUnit=rng.choice(['px', 'rem', 'vw']))
    return f


def border():
    b = {}
    if rng.random() < 0.8:
        b['width'] = rng.choice([0, 1, 2, 3, ''])
    if rng.random() < 0.6:
        b['unit'] = rng.choice(['px', 'em', ''])
    if rng.random() < 0.8:
        b['style'] = rng.choice(styles)
    if rng.random() < 0.6:
        b['color'] = color()
    return b


def background():
    kind = rng.choice(['color', 'image', 'gradient'])
    if kind == 'color':
        return {'color': color()}
    if kind == 'gradient':
        return {'type': 'gradient', 'gradient': rng.choice(['linear-gradient(#000,#fff)', ''])}
    image = {'url': rng.choice(['http://example.test/a.jpg', 'var(--bg)', ''])}
    for k, opts in (('repeat', ['no-repeat', 'repeat', '']), ('size', ['cover', 'contain', 'auto', '']),
                    ('attachment', ['scroll', 'fixed', ''])):
        if rng.random() < 0.6:
            image[k] = rng.choice(opts)
    if rng.random() < 0.5:
        image['position'] = {'x': rng.choice([0, 0.25, '0.5', 1]), 'y': rng.choice([0, 0.75, '1'])}
    return {'type': 'image', 'color': color(), 'image': image}


def mutate(key, value):
    if key in choices:
        return rng.choice(choices[key])
    if key.endswith('_font') or key.endswith('_typography') or key in ('base_font', 'heading_font'):
        return font()
    if key.endswith('_items') and isinstance(value, dict) and 'items' in value:
        return {'items': [{'id': rng.choice(socials), 'enabled': rng.random() < 0.8} for _ in range(rng.randint(0, 5))]}
    if key == 'header_desktop_items' or key == 'header_mobile_items' or key == 'footer_items':
        pool = {'header_desktop_items': desk_items, 'header_mobile_items': mobile_items, 'footer_items': footer_items}[key]
        out = {}
        for row, cols in value.items():
            out[row] = {c: ([rng.choice(pool)] if rng.random() < 0.3 else []) for c in cols}
        return out
    if 'background' in key and isinstance(value, dict) and set(value) & {'desktop', 'tablet', 'mobile'}:
        return {d: background() for d in ('desktop', 'tablet', 'mobile') if rng.random() < 0.7}
    if 'border' in key and 'radius' not in key and 'colors' not in key:
        if isinstance(value, dict) and set(value) & {'desktop', 'tablet', 'mobile'} or rng.random() < 0.5:
            return {d: border() for d in ('desktop', 'tablet', 'mobile') if rng.random() < 0.7}
        return border()
    if 'shadow' in key:
        return {'color': color(), 'hOffset': rng.choice([0, 1, -2]), 'vOffset': rng.choice([0, 5]), 'blur': rng.choice([0, 10]),
                'spread': rng.choice([0, -3]), 'inset': rng.random() < 0.3, 'disabled': rng.random() < 0.2}
    return walk(value)


def walk(value):
    if isinstance(value, bool):
        return rng.random() < 0.5
    if isinstance(value, (int, float)) or value == '':
        return rng.choice(numbers)
    if isinstance(value, str):
        if value in units:
            return rng.choice(units)
        if value.startswith(('palette', '#', 'rgba')):
            return color()
        return value
    if isinstance(value, list):
        return [walk(v) for v in value] if value else value
    if isinstance(value, dict):
        out = {}
        for k, v in value.items():
            if k in ('color', 'hover', 'active', 'background', 'backgroundHover', 'border', 'borderHover', 'link',
                     'highlight', 'highlight-alt', 'highlight-alt2'):
                out[k] = color()
            elif k == 'unit' and isinstance(v, str):
                out[k] = rng.choice(units)
            else:
                out[k] = walk(v)
        return out
    return value


pages = {'default': ['/', '/?p=1', '/?page_id=2', '/?cat=1', '/?s=hello', '/?p=999'],
         'ttd': ['/?p=1011', '/?page_id=2', '/?tag=featured-image']}
for case in range(count):
    mods = {}
    for key in rng.sample(keys, rng.randint(8, 40)):
        mods[key] = mutate(key, defaults[key])
    if rng.random() < 0.3:
        mods['custom_logo'] = 5
    fixture = 'ttd' if case % 4 == 3 else 'default'
    url = rng.choice(pages[fixture])
    # A request header stays under the server's 8 KB.
    while True:
        blob = base64.b64encode(json.dumps(mods, separators=(',', ':')).encode()).decode()
        if len(blob) < 7000:
            break
        del mods[rng.choice(sorted(mods))]
    print('\t'.join([fixture, str(case), url, blob]))
