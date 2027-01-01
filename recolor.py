import colorsys
import re

# Lightness of a neutral color -> the matching step between Dark Hour navy and white.
RAMP = [
    (0, "000000"), (0.03, "020824"), (0.045, "030d33"), (0.07, "071745"), (0.10, "0a2060"),
    (0.15, "0f3088"), (0.19, "12389c"), (0.33, "4269b8"), (0.51, "86ade6"), (0.73, "bcd8f7"),
    (0.86, "dcf1ff"), (0.93, "f2faff"), (1, "ffffff"),
]

# The gold accents and the dark text on them.
ACCENTS = {
    "ebcb7c": "45d9ff", "f6e2a6": "8df0ff", "c9a24e": "2f9dff", "e3c276": "45d9ff",
    "eccf8c": "ffffff", "d6b262": "a5f0ff", "f0c040": "45d9ff", "785a14": "0f49dc",
    "1c1406": "030d33", "241a08": "030d33", "1a1408": "030d33", "2a1d05": "030d33",
    "3a2a06": "0a2a8c",
}

# The middle step of the green-to-red rating scale stays gold.
RATING = re.compile(r"(--r-mid: ?#ebcb7c)")
HEX = re.compile(r"#([0-9a-fA-F]{3,8})\b")
RGB = re.compile(r"(rgba?\()(\d+), ?(\d+), ?(\d+)")


def parse(color):
    return tuple(int(color[i : i + 2], 16) for i in (0, 2, 4))


def convert(rgb):
    accent = ACCENTS.get("%02x%02x%02x" % rgb)
    if accent:
        return parse(accent)
    hue, lightness, _ = colorsys.rgb_to_hls(*(channel / 255 for channel in rgb))
    # Saturated colors have a meaning of their own: ratings, warnings, item rarity.
    warm = 8 <= hue * 360 <= 75
    if lightness in (0, 1) or max(rgb) - min(rgb) > (34 if warm else 18):
        return rgb
    for (start, low), (end, high) in zip(RAMP, RAMP[1:]):
        if start <= lightness <= end:
            amount = (lightness - start) / (end - start)
            return tuple(round(a + (b - a) * amount) for a, b in zip(parse(low), parse(high)))


def replace_hex(match):
    color = match[1].lower()
    if len(color) in (3, 4):
        color = "".join(digit * 2 for digit in color)
    if len(color) not in (6, 8):
        return match[0]
    rgb = parse(color)
    converted = convert(rgb)
    return match[0] if converted == rgb else "#%02x%02x%02x" % converted + color[6:]


def replace_rgb(match):
    return match[1] + ",".join(map(str, convert(tuple(map(int, match.groups()[1:])))))


def recolor(text):
    parts = RATING.split(text)
    parts[::2] = [RGB.sub(replace_rgb, HEX.sub(replace_hex, part)) for part in parts[::2]]
    return "".join(parts)
