// Package patch puts the theme into the program of Shinri Tracker.
package patch

import (
	"embed"
	"errors"
	"regexp"
	"strings"
)

//go:embed theme/p3r.css
var styles string

//go:embed theme/motion.js
var motion string

//go:embed theme/update.js
var update string

//go:embed theme/menu.css
var menu string

//go:embed theme/pages.css
var pages string

//go:embed theme/themes.css
var shapes string

//go:embed theme/themes.js
var switcher string

// The sides of the tarot cards of each Persona.
//
//go:embed theme/card/*.svg
var cards embed.FS

// Exo 2 takes the place of the two files of the heaviest Montserrat, which only titles use.
//
//go:embed theme/font/latin.woff2
var latinFont string

//go:embed theme/font/cyrillic.woff2
var cyrillicFont string

var (
	fontFile   = regexp.MustCompile(`/montserrat-(latin|cyrillic)-[^/]*\.woff2$`)
	mainStyles = regexp.MustCompile(`/index-[^/]*\.css$`)
	mainScript = regexp.MustCompile(`/index-[^/]*\.js$`)
	// These scripts draw the match card and the marks with colors of their own.
	coloredScripts = regexp.MustCompile(`/(MatchView|MarkIcon)-[^/]*\.js$`)
	card           = regexp.MustCompile(`P3R_CARD_[a-z0-9-]+`)
	router         = regexp.MustCompile(`([\w$]+)\.afterEach\(`)
)

var errUnsupported = errors.New("this version of Shinri Tracker is not supported")

// Apply returns the program with the theme. The version is written into it.
// link is the port and the key of the helper, such as 50000/key, for the update button.
func (a *App) Apply(version, link string) (data []byte, err error) {
	defer func() {
		if recover() != nil {
			data, err = nil, errUnsupported
		}
	}()
	files, err := a.themedFiles(version, link)
	if err != nil {
		return nil, err
	}
	return a.replace(files, version)
}

func (a *App) themedFiles(version, link string) (map[string]string, error) {
	if err := a.findAssets(); err != nil {
		return nil, err
	}
	files := map[string]string{}
	button := strings.NewReplacer("P3R_LINK", link, "P3R_VERSION", version).Replace(update)
	hasScript := false
	latinPath, cyrillicPath := "none", "none"
	for path := range a.assets {
		if kind := fontFile.FindStringSubmatch(path); kind != nil && kind[1] == "latin" {
			files[path], latinPath = latinFont, path
		} else if kind != nil {
			files[path], cyrillicPath = cyrillicFont, path
		}
	}
	colors := palette{}
	look := colors.own(styles + strings.NewReplacer("P3R_LATIN", latinPath, "P3R_CYRILLIC", cyrillicPath).Replace(menu) + pages + shapes)
	scripts := card.ReplaceAllStringFunc(switcher, func(name string) string {
		picture, err := cards.ReadFile("theme/card/" + strings.TrimPrefix(name, "P3R_CARD_") + ".svg")
		if err != nil {
			panic(err)
		}
		return string(picture)
	}) + colors.own(motion)
	mainPath := ""
	for path := range a.assets {
		script := mainScript.MatchString(path)
		// The QTE trainer copies the look of the game itself.
		if strings.Contains(path, "/QteTrainer") || !script && !strings.HasSuffix(path, ".css") && !coloredScripts.MatchString(path) {
			continue
		}
		original, err := a.text(path)
		if err != nil {
			return nil, err
		}
		if script {
			if name := router.FindStringSubmatch(original); name != nil {
				files[path] = original + strings.ReplaceAll(scripts, "ROUTER", name[1]) + button
				hasScript = true
			}
			continue
		}
		// Scripts also paint on a canvas, which knows no variables.
		var text string
		if coloredScripts.MatchString(path) {
			text = recolor(original, nil)
		} else {
			text = recolor(original, colors)
		}
		if mainStyles.MatchString(path) {
			text += look
			mainPath = path
		}
		if text != original {
			files[path] = text
		}
	}
	if mainPath == "" || !hasScript {
		return nil, errUnsupported
	}
	files[mainPath] += colors.css()
	if _, ok := a.assets["/logo.png"]; ok {
		files["/logo.png"] = string(icon(128))
	}
	return files, nil
}
