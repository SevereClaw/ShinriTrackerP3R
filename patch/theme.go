// Package patch puts the theme into the program of Shinri Tracker.
package patch

import (
	_ "embed"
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

var (
	mainStyles = regexp.MustCompile(`/index-[^/]*\.css$`)
	mainScript = regexp.MustCompile(`/index-[^/]*\.js$`)
	// These scripts draw the match card and the marks with colors of their own.
	coloredScripts = regexp.MustCompile(`/(MatchView|MarkIcon)-[^/]*\.js$`)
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
	hasStyles, hasScript := false, false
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
				files[path] = original + strings.ReplaceAll(motion, "ROUTER", name[1]) + button
				hasScript = true
			}
			continue
		}
		text := recolor(original)
		if mainStyles.MatchString(path) {
			text += styles
			hasStyles = true
		}
		if text != original {
			files[path] = text
		}
	}
	if !hasStyles || !hasScript {
		return nil, errUnsupported
	}
	if _, ok := a.assets["/logo.png"]; ok {
		files["/logo.png"] = string(icon(128))
	}
	return files, nil
}
