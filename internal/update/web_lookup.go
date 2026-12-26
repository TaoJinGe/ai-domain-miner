package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The public release page keeps a fixed-name checksum asset, so the newest
// release can be resolved without touching api.github.com, which is limited to
// 60 requests per hour per IP and is easily exhausted on shared networks.
const sumsAssetPath = "/releases/latest/download/" + ChecksumAssetName

var versionInName = regexp.MustCompile(`-v(\d+\.\d+\.\d+)-`)

// webRelease is everything needed to download and verify one update artifact.
type webRelease struct {
	Tag       string
	Version   string
	Filename  string
	Download  string
	Signature []byte
	Digest    []byte
	Size      int64
}

// lookupLatest resolves the newest published release through github.com web
// URLs only. It returns nil when the running version is already current.
func lookupLatest(ctx context.Context, client *http.Client, repo, platform, arch, current string) (*webRelease, error) {
	base := "https://github.com/" + repo
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+sumsAssetPath, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("update: fetch %s: %w", ChecksumAssetName, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update: %s returned HTTP %d", ChecksumAssetName, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("update: read checksums: %w", err)
	}
	sums := parseSums(string(body))
	if len(sums) == 0 {
		return nil, fmt.Errorf("update: %s has no usable entries", ChecksumAssetName)
	}
	name := ""
	var sig []byte
	var sigErr error
	for _, candidate := range pickAssets(sums, platform, arch) {
		version, tag, ok := versionFromName(candidate)
		if !ok || compareVersions(current, version) >= 0 {
			continue
		}
		body, err := fetchSignature(ctx, client, base+"/releases/download/"+tag+"/"+candidate+".sig")
		if err != nil {
			sigErr = err
			continue
		}
		name, sig = candidate, body
		break
	}
	if name == "" {
		if sigErr != nil {
			return nil, sigErr
		}
		return nil, nil
	}
	version, tag, _ := versionFromName(name)
	rel := &webRelease{
		Tag:       tag,
		Version:   version,
		Filename:  name,
		Download:  base + "/releases/download/" + tag + "/" + name,
		Digest:    sums[name],
		Signature: sig,
	}
	return rel, nil
}

// parseSums reads "digest  filename" lines from SHA256SUMS.txt.
func parseSums(text string) map[string][]byte {
	out := make(map[string][]byte, 16)
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimPrefix(fields[len(fields)-1], "*")
		name = strings.TrimPrefix(name, "./")
		digest, err := hex.DecodeString(fields[0])
		if err != nil || len(digest) != sha256.Size {
			continue
		}
		out[name] = digest
	}
	return out
}

// pickAssets lists, in preference order, the artifacts a platform can install.
func pickAssets(sums map[string][]byte, platform, arch string) []string {
	candidates := make([]string, 0, 4)
	add := func(suffix string) {
		matches := make([]string, 0, 4)
		for name := range sums {
			lname := strings.ToLower(name)
			if strings.HasSuffix(lname, suffix) && containsArchPlatform(lname, platform, arch) {
				matches = append(matches, name)
			}
		}
		sort.Strings(matches)
		candidates = append(candidates, matches...)
	}
	switch platform {
	case "windows":
		add("-installer.exe")
		add(".zip")
	case "darwin":
		add(".zip")
		add(".dmg")
	default:
		add(".tar.gz")
		add(".zip")
	}
	return candidates
}

// pickAsset returns the single preferred artifact, kept for tests and callers
// that only need the name.
func pickAsset(sums map[string][]byte, platform, arch string) string {
	list := pickAssets(sums, platform, arch)
	if len(list) == 0 {
		return ""
	}
	return list[0]
}

func containsArchPlatform(name, platform, arch string) bool {
	if platform != "" && !strings.Contains(name, platform) {
		return false
	}
	if arch == "" {
		return true
	}
	if strings.Contains(name, arch) {
		return true
	}
	// macOS ships a single universal build that serves both architectures.
	if platform == "darwin" && strings.Contains(name, "universal") {
		return true
	}
	switch arch {
	case "amd64":
		return strings.Contains(name, "x86_64") || strings.Contains(name, "x64")
	case "arm64":
		return strings.Contains(name, "aarch64")
	}
	return false
}

func versionFromName(name string) (version, tag string, ok bool) {
	match := versionInName.FindStringSubmatch(name)
	if len(match) != 2 {
		return "", "", false
	}
	version = match[1]
	return version, ReleaseTagPrefix + version, true
}

// compareVersions returns -1, 0 or 1 for dotted numeric versions.
func compareVersions(a, b string) int {
	pa := strings.Split(strings.TrimPrefix(strings.TrimSpace(a), ReleaseTagPrefix), ".")
	pb := strings.Split(strings.TrimPrefix(strings.TrimSpace(b), ReleaseTagPrefix), ".")
	for i := 0; i < 4; i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

func fetchSignature(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("update: fetch signature: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update: signature returned HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if err != nil {
		return nil, fmt.Errorf("update: read signature: %w", err)
	}
	if len(data) == ed25519.SignatureSize {
		return data, nil
	}
	if decoded, derr := decodeBase64Signature([]byte(strings.TrimSpace(string(data)))); derr == nil {
		return decoded, nil
	}
	return nil, fmt.Errorf("update: invalid signature length %d", len(data))
}

func decodeBase64Signature(data []byte) ([]byte, error) {
	out, err := base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		return nil, err
	}
	if len(out) != ed25519.SignatureSize {
		return nil, fmt.Errorf("invalid decoded signature")
	}
	return out, nil
}
