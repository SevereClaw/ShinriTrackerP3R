package patch

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type rgb [3]int

type step struct {
	lightness float64
	color     rgb
}

// Lightness of a neutral color → the matching step between Dark Hour navy and white.
var ramp = []step{
	{0, parse("000000")}, {0.03, parse("020824")}, {0.045, parse("030d33")}, {0.07, parse("071745")},
	{0.10, parse("0a2060")}, {0.15, parse("0f3088")}, {0.19, parse("12389c")}, {0.33, parse("4269b8")},
	{0.51, parse("86ade6")}, {0.73, parse("bcd8f7")}, {0.86, parse("dcf1ff")}, {0.93, parse("f2faff")},
	{1, parse("ffffff")},
}

// The gold accents and the dark text on them.
var accents = map[rgb]rgb{
	parse("ebcb7c"): parse("45d9ff"), parse("f6e2a6"): parse("8df0ff"), parse("c9a24e"): parse("2f9dff"),
	parse("e3c276"): parse("45d9ff"), parse("eccf8c"): parse("ffffff"), parse("d6b262"): parse("a5f0ff"),
	parse("f0c040"): parse("45d9ff"), parse("785a14"): parse("0f49dc"), parse("1c1406"): parse("030d33"),
	parse("241a08"): parse("030d33"), parse("1a1408"): parse("030d33"), parse("2a1d05"): parse("030d33"),
	parse("3a2a06"): parse("0a2a8c"),
}

// The first alternative keeps the middle step of the green-to-red rating scale gold.
var colors = regexp.MustCompile(`--r-mid: ?#ebcb7c|#([0-9a-fA-F]{3,8})\b|(rgba?\()(\d+), ?(\d+), ?(\d+)`)

func parse(hex string) rgb {
	value, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		panic(err)
	}
	return rgb{int(value >> 16), int(value >> 8 & 255), int(value & 255)}
}

func convert(color rgb) rgb {
	if accent, ok := accents[color]; ok {
		return accent
	}
	high, low := max(color[0], color[1], color[2]), min(color[0], color[1], color[2])
	lightness := (float64(high)/255 + float64(low)/255) / 2
	limit := 18
	if hue := hue(color, high, low); hue >= 8 && hue <= 75 {
		limit = 34
	}
	// Saturated colors have a meaning of their own: ratings, warnings, item rarity.
	if lightness == 0 || lightness == 1 || high-low > limit {
		return color
	}
	next := 1
	for ramp[next].lightness < lightness {
		next++
	}
	from, to := ramp[next-1], ramp[next]
	amount := (lightness - from.lightness) / (to.lightness - from.lightness)
	return mix(from.color, to.color, amount)
}

func mix(from, to rgb, amount float64) rgb {
	for i := range from {
		from[i] = int(math.RoundToEven(float64(from[i]) + float64(to[i]-from[i])*amount))
	}
	return from
}

func hue(color rgb, high, low int) float64 {
	if high == low {
		return 0
	}
	r, g, b, chroma := float64(color[0]), float64(color[1]), float64(color[2]), float64(high-low)
	switch high {
	case color[0]:
		return math.Mod((g-b)/chroma*60+360, 360)
	case color[1]:
		return (b-r)/chroma*60 + 120
	default:
		return (r-g)/chroma*60 + 240
	}
}

// recolor writes the colors as variables of the palette. Without a palette they stay blue in every theme.
func recolor(text string, p palette) string {
	return colors.ReplaceAllStringFunc(text, func(match string) string {
		if strings.HasPrefix(match, "--") {
			return match
		}
		if strings.HasPrefix(match, "#") {
			hex := strings.ToLower(match[1:])
			if len(hex) < 5 {
				long := ""
				for _, digit := range hex {
					long += strings.Repeat(string(digit), 2)
				}
				hex = long
			}
			if len(hex) != 6 && len(hex) != 8 {
				return match
			}
			color := parse(hex[:6])
			converted := convert(color)
			if converted == color {
				return match
			}
			if p != nil {
				return p.write(converted, hex[6:])
			}
			return "#" + converted.hex() + hex[6:]
		}
		parts := colors.FindStringSubmatch(match)
		var color rgb
		for i := range color {
			color[i], _ = strconv.Atoi(parts[i+3])
		}
		if converted := convert(color); p != nil && converted != color {
			return parts[2] + p.name(converted)
		} else {
			color = converted
		}
		return fmt.Sprintf("%s%d,%d,%d", parts[2], color[0], color[1], color[2])
	})
}
