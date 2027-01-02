package patch

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// theme gives a color to every blue of Persona 3 Reload.
type theme struct {
	id string
	// The colors in place of those in ramp, from black to white.
	neutral []rgb
	accents map[rgb]rgb
}

var accentKeys = list("45d9ff 8df0ff 2f9dff a5f0ff 0f49dc 1a5cff 2f7dff 45b4ff 1fb4ff 0a3ac2 0a2a8c 7a5ce0 a99bff 2440d8 1a2fb8 c6ffff 7eeaff 9fe0ff a8fbff")

var themes = []theme{
	// Persona 3 Portable
	newTheme("p3p", "000000 18040f 210716 2e0a20 420f2f 66163f 7d1c57 b0588c e79ec6 f7cfe4 ffe9f4 fff6fb ffffff",
		"ff7ac0 ffb8dd f0489f ffc4e3 a81768 d42a86 e8509f ff85c5 ff5cb0 8f125a 5c0b3a b04fd8 d9a6ff c02c86 8a1a64 fff0f8 ffb0d8 ffc8e4 fff0f8"),
	// Persona 4
	newTheme("p4", "000000 0e0a00 161000 201700 2e2100 4a3400 634500 94762c d9bf7a f3e4b5 fff6d9 fffbee ffffff",
		"ffe03a fff08a f0a800 fff2a0 8a5600 a66800 d99000 ffc52e ffc400 7a4b00 4a2e00 ff8a1f ffb35c c98500 8a5200 fffbd0 ffee80 ffe9a0 fffbd0"),
	// Persona 5
	newTheme("p5", "000000 0d0203 140405 1d0608 2a080b 43090f 5c0b14 a05058 d99a9f f2d0d2 ffecec fff5f5 ffffff",
		"ff4752 ffa3a8 e0101f ffb3b3 a8000f d8061a e82433 ff4a55 f01525 8a000d 5a0008 1a1a1a ffffff b00012 700009 ffffff ff8088 ffb0b5 ffffff"),
}

var hexColor = regexp.MustCompile(`#([0-9a-f]{6})([0-9a-f]{2})?\b`)

func list(colors string) []rgb {
	var all []rgb
	for _, hex := range strings.Fields(colors) {
		all = append(all, parse(hex))
	}
	return all
}

func newTheme(id, neutral, accents string) theme {
	t := theme{id, list(neutral), map[rgb]rgb{}}
	for i, color := range list(accents) {
		t.accents[accentKeys[i]] = color
	}
	return t
}

func (c rgb) luminance() float64 {
	sum := 0.0
	for i, weight := range []float64{.2126, .7152, .0722} {
		sum += weight * math.Pow(float64(c[i])/255, 2.2)
	}
	return sum
}

func (t theme) color(blue rgb) rgb {
	if accent, ok := t.accents[blue]; ok {
		return accent
	}
	light := blue.luminance()
	next := 1
	for next < len(ramp)-1 && ramp[next].color.luminance() < light {
		next++
	}
	from, to := ramp[next-1].color.luminance(), ramp[next].color.luminance()
	return mix(t.neutral[next-1], t.neutral[next], min(1, (light-from)/(to-from)))
}

// palette collects the colors that depend on the theme, and writes them as variables.
type palette map[rgb]bool

func (c rgb) hex() string { return fmt.Sprintf("%02x%02x%02x", c[0], c[1], c[2]) }

func (p palette) name(c rgb) string {
	p[c] = true
	return "var(--p3-" + c.hex() + ")"
}

// write returns a color with an alpha of no or two hexadecimal digits.
func (p palette) write(c rgb, alpha string) string {
	if alpha == "" {
		return "rgb(" + p.name(c) + ")"
	}
	value, _ := strconv.ParseUint(alpha, 16, 8)
	return fmt.Sprintf("rgba(%s,%.3g)", p.name(c), float64(value)/255)
}

// own replaces the blue and violet colors in the files of this repository.
func (p palette) own(text string) string {
	return hexColor.ReplaceAllStringFunc(text, func(match string) string {
		color := parse(match[1:7])
		if color[2] < 20+color[0] || color[2] < color[1] {
			return match
		}
		return p.write(color, match[7:])
	})
}

// css returns the variables of all themes.
func (p palette) css() string {
	var colors []rgb
	for color := range p {
		colors = append(colors, color)
	}
	slices.SortFunc(colors, func(a, b rgb) int { return strings.Compare(a.hex(), b.hex()) })
	block := func(selector string, pick func(rgb) rgb) string {
		text := selector + "{"
		for _, color := range colors {
			c := pick(color)
			text += fmt.Sprintf("--p3-%s:%d,%d,%d;", color.hex(), c[0], c[1], c[2])
		}
		return text + "}\n"
	}
	text := block(":root,[data-p3-theme=p3]", func(c rgb) rgb { return c })
	for _, t := range themes {
		text += block("[data-p3-theme="+t.id+"]", t.color)
	}
	return text
}
