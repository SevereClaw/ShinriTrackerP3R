package patch

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andybalholm/brotli"
)

func TestRecolor(t *testing.T) {
	for from, to := range map[string]string{
		"#ebcb7c":                "#45d9ff",
		"#ebcb7c4d":              "#45d9ff4d",
		"rgba(235, 203, 124,.5)": "rgba(69,217,255,.5)",
		"#0b0908":                "#020a2b",
		"--r-mid: #ebcb7c":       "--r-mid: #ebcb7c",
		"#ff8a8e":                "#ff8a8e",
		"#fff":                   "#fff",
		"#000000a6":              "#000000a6",
	} {
		if got := recolor(from, nil); got != to {
			t.Errorf("recolor(%q) = %q, want %q", from, got, to)
		}
	}
}

func TestPalette(t *testing.T) {
	p := palette{}
	for from, to := range map[string]string{
		"#ebcb7c80":             "rgba(var(--p3-45d9ff),0.502)",
		"rgba(235,203,124,.5)":  "rgba(var(--p3-45d9ff),.5)",
		"#ff8a8e":               "#ff8a8e",
		"rgba(255,255,255,.08)": "rgba(255,255,255,.08)",
	} {
		if got := recolor(from, p); got != to {
			t.Errorf("recolor(%q) = %q, want %q", from, got, to)
		}
	}
	if got := p.own("#1a5cff #5fd38d #ffd36b url(#p3a)"); got != "rgb(var(--p3-1a5cff)) #5fd38d #ffd36b url(#p3a)" {
		t.Error(got)
	}
	for _, theme := range themes {
		if len(theme.neutral) != len(ramp) || len(theme.accents) != len(accentKeys) {
			t.Error("missing colors: " + theme.id)
		}
		// Text on dark panels, and dark text on accents.
		for _, pair := range [][2]string{{"bcd8f7", "020824"}, {"86ade6", "030d33"}, {"45d9ff", "030d33"}, {"ffffff", "1a5cff"}, {"051a66", "8df0ff"}} {
			a, b := theme.color(parse(pair[0])).luminance(), theme.color(parse(pair[1])).luminance()
			if contrast := (max(a, b) + .05) / (min(a, b) + .05); contrast < 4.2 {
				t.Errorf("%s: %s on %s has the contrast %.1f", theme.id, pair[0], pair[1], contrast)
			}
		}
	}
}

// fakeApp builds the smallest program with embedded web files.
func fakeApp(files map[string]string) []byte {
	const start, address, base = 0x400, 0x1000, 0x140000000
	rdata := make([]byte, 32*len(files))
	pointer := func(data []byte) uint64 {
		at := len(rdata)
		rdata = append(rdata, data...)
		return base + address + uint64(at)
	}
	entry := 0
	for path, text := range files {
		var packed bytes.Buffer
		writer := brotli.NewWriter(&packed)
		writer.Write([]byte(text))
		writer.Close()
		name, body := pointer([]byte(path)), pointer(packed.Bytes())
		for i, value := range []uint64{name, uint64(len(path)), body, uint64(packed.Len())} {
			little.PutUint64(rdata[entry+8*i:], value)
		}
		entry += 32
	}
	rdata = append(rdata, make([]byte, int(align(uint32(len(rdata)), 0x200))-len(rdata))...)

	data := make([]byte, start)
	copy(data, "MZ")
	little.PutUint32(data[60:], 0x80)
	copy(data[0x80:], "PE\x00\x00")
	little.PutUint16(data[0x86:], 1)
	little.PutUint16(data[0x94:], 240)
	opt := data[0x98:]
	little.PutUint16(opt, 0x20b)
	little.PutUint64(opt[24:], base)
	little.PutUint32(opt[32:], 0x1000)
	little.PutUint32(opt[36:], 0x200)
	little.PutUint32(opt[60:], start)
	header := opt[240:]
	copy(header, ".rdata")
	for i, value := range []uint32{uint32(len(rdata)), address, uint32(len(rdata)), start} {
		little.PutUint32(header[8+4*i:], value)
	}
	return append(data, rdata...)
}

func TestApply(t *testing.T) {
	original := fakeApp(map[string]string{
		"/assets/index-a.css":              "a{color:#ebcb7c}",
		"/assets/index-b.js":               "re.afterEach(()=>{});",
		"/assets/index-c.js":               "other()",
		"/assets/montserrat-latin-d.woff2": "font",
		"/logo.png":                        "picture",
	})
	app, err := Open(original)
	if err != nil {
		t.Fatal(err)
	}
	if app.Theme() != "" {
		t.Error("the original has a theme")
	}
	data, err := app.Apply("1.2.3", "50000/key")
	if err != nil {
		t.Fatal(err)
	}
	themed, err := Open(data)
	if err != nil {
		t.Fatal(err)
	}
	if themed.Theme() != "1.2.3" {
		t.Errorf("theme %q", themed.Theme())
	}
	s := themed.sections[1]
	// The new files lie in the new section, so read them at their place in the file.
	for path, want := range map[string]string{"/assets/index-a.css": "", "/assets/montserrat-latin-d.woff2": latinFont, "/assets/index-b.js": ""} {
		entry := app.findEntry(t, path)
		at := little.Uint64(data[entry+16:]) - app.base - uint64(s.address) + uint64(s.offset)
		themed.assets = map[string]asset{path: {body: at, size: little.Uint64(data[entry+24:])}}
		text, err := themed.text(path)
		if path == "/assets/index-b.js" && (!strings.Contains(text, "localhost:50000/key/") || !strings.Contains(text, `version="1.2.3"`)) {
			t.Error("the button has no link")
		}
		if path == "/assets/index-b.js" && (strings.Count(text, "<svg xmlns") != 6 || strings.Contains(text, "P3R_CARD")) {
			t.Error("the cards are missing")
		}
		if path == "/assets/index-a.css" {
			for _, part := range []string{"a{color:rgb(var(--p3-45d9ff))}", "url(/assets/montserrat-latin-d.woff2)", "[data-p3-theme=p5]{"} {
				if !strings.Contains(text, part) {
					t.Errorf("no %s in the styles", part)
				}
			}
		}
		if err != nil || want != "" && text != want || len(text) < 100 {
			t.Errorf("%s: %v, %d bytes", path, err, len(text))
		}
	}
}

func (a *App) findEntry(t *testing.T, path string) uint64 {
	file, ok := a.assets[path]
	if !ok {
		t.Fatal("missing " + path)
	}
	return file.entry
}

func TestUnsupported(t *testing.T) {
	app, _ := Open(fakeApp(map[string]string{"/index.html": "<p>"}))
	if _, err := app.Apply("1", ""); err != errUnsupported {
		t.Error(err)
	}
	for _, data := range [][]byte{nil, []byte("MZ"), fakeApp(nil)[:0x300]} {
		if _, err := Open(data); err == nil {
			t.Error("a damaged program was opened")
		}
	}
}

// TestTracker compares the files with a folder when both variables are set.
func TestTracker(t *testing.T) {
	program, folder := os.Getenv("TRACKER"), os.Getenv("EXPECTED")
	if program == "" || folder == "" {
		t.Skip()
	}
	data, err := os.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}
	app, err := Open(data)
	if err != nil {
		t.Fatal(err)
	}
	files, err := app.themedFiles("test", "50000/key")
	if err != nil {
		t.Fatal(err)
	}
	for path, text := range files {
		if path == "/logo.png" || fontFile.MatchString(path) || mainStyles.MatchString(path) {
			continue
		}
		want, _ := os.ReadFile(filepath.Join(folder, path))
		// Only the theme's own button is not in the folder.
		if before, _, _ := strings.Cut(text, "\n;(()=>{\n// The page may only"); before != strings.TrimSuffix(string(want), "\n") && text != string(want) {
			t.Error("different: " + path)
		}
	}
	t.Log(len(files), "files")
	if output := os.Getenv("OUTPUT"); output != "" {
		data, err := app.Apply("test", "50000/key")
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(output, data, 0o644)
	}
}

func TestNewer(t *testing.T) {
	for tag, want := range map[string]bool{"v1.2.4": true, "v1.10.0": true, "v1.2.3": false, "v1.2.2": false, "v0.9.9": false, "latest": false, "": false} {
		if Newer(tag, "1.2.3") != want {
			t.Error(tag)
		}
	}
}
