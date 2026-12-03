package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// setversion updates the embedded application version and platform packaging
// metadata for a release build. It intentionally changes only version fields.
func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./tools/setversion <version>")
		os.Exit(1)
	}
	version := strings.TrimPrefix(strings.TrimSpace(os.Args[1]), "v")
	if !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+([-.][0-9A-Za-z.-]+)?$`).MatchString(version) {
		fmt.Fprintln(os.Stderr, "invalid semantic version:", version)
		os.Exit(1)
	}
	must(os.WriteFile("VERSION", []byte(version+"\n"), 0o644))

	config, err := os.ReadFile("build/config.yml")
	must(err)
	configText := regexp.MustCompile(`(?m)^  version: "[^"]*"`).ReplaceAllString(string(config), `  version: "`+version+`"`)
	must(os.WriteFile("build/config.yml", []byte(configText), 0o644))

	updateInfo(version)
	updatePlist("build/darwin/Info.plist", version)
	updatePlist("build/darwin/Info.dev.plist", version)
	fmt.Println("version set to", version)
}

func updateInfo(version string) {
	path := "build/windows/info.json"
	data, err := os.ReadFile(path)
	must(err)
	var document map[string]any
	must(json.Unmarshal(data, &document))
	fixed, _ := document["fixed"].(map[string]any)
	fixed["file_version"] = version
	info, _ := document["info"].(map[string]any)
	for _, raw := range info {
		entry, _ := raw.(map[string]any)
		entry["ProductVersion"] = version
	}
	out, err := json.MarshalIndent(document, "", "\t")
	must(err)
	out = append(out, '\n')
	must(os.WriteFile(path, out, 0o644))
}

func updatePlist(path, version string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	text := string(data)
	text = regexp.MustCompile(`(<key>CFBundleShortVersionString</key>\s*<string>)[^<]*(</string>)`).ReplaceAllString(text, `${1}`+version+`${2}`)
	text = regexp.MustCompile(`(<key>CFBundleVersion</key>\s*<string>)[^<]*(</string>)`).ReplaceAllString(text, `${1}`+version+`${2}`)
	must(os.WriteFile(path, []byte(text), 0o644))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "setversion:", err)
		os.Exit(1)
	}
}
