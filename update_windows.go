package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/SevereClaw/ShinriTrackerP3R/patch"
)

// Tests replace these when they build the program.
var (
	releaseURL  = "https://api.github.com/repos/SevereClaw/ShinriTrackerP3R/releases/latest"
	firstUpdate = "1m"
)

func updateDelay() time.Duration {
	delay, _ := time.ParseDuration(firstUpdate)
	return delay
}

func download(client *http.Client, url string, limit int64) ([]byte, error) {
	response, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, errors.New(response.Status)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = errors.New("the file is too large")
	}
	return data, err
}

// updateSelf replaces the installed program with the newest release. The new one then applies its own theme.
func updateSelf() (bool, error) {
	client := &http.Client{Timeout: 5 * time.Minute}
	data, err := download(client, releaseURL, 1<<20)
	if err != nil {
		return false, err
	}
	var release struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(data, &release); err != nil {
		return false, err
	}
	if !patch.Newer(release.Tag, version) {
		return false, nil
	}
	for _, file := range release.Assets {
		if file.Name != selfName+".exe" {
			continue
		}
		program, err := download(client, file.URL, 100<<20)
		if err != nil {
			return false, err
		}
		sum := sha256.Sum256(program)
		if file.Digest != "sha256:"+hex.EncodeToString(sum[:]) {
			return false, errors.New("the download is damaged")
		}
		candidate := filepath.Join(home(), "update.exe")
		defer os.Remove(candidate)
		if err := os.WriteFile(candidate, program, 0o755); err != nil {
			return false, err
		}
		if err := exec.Command(candidate, "--check").Run(); err != nil {
			return false, fmt.Errorf("the new version does not run: %w", err)
		}
		if err := swap(installed(), program); err != nil {
			return false, err
		}
		setValues(uninstallKey+selfName, map[string]string{"DisplayVersion": release.Tag[1:]})
		log.Print("updated to ", release.Tag)
		return true, nil
	}
	return false, errors.New("the release has no program")
}
