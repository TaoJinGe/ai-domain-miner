package update

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
	githubprovider "github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

const githubAPIBase = "https://api.github.com"

// SignedGitHubProvider uses Wails' GitHub Releases provider for release
// lookup/selection/streaming. All metadata and asset bytes are fetched through
// the GitHub REST API (api.github.com) instead of browser_download_url, because
// several networks reset direct github.com release downloads while the API and
// its signed asset redirect work. It then adds mandatory Ed25519 verification.
type SignedGitHubProvider struct {
	inner  *githubprovider.Provider
	repo   string
	pubKey ed25519.PublicKey
	client *http.Client
}

type githubAsset struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type githubRelease struct {
	Assets []githubAsset `json:"assets"`
}

func NewSignedGitHubProvider(repo string, publicKey ed25519.PublicKey) (*SignedGitHubProvider, error) {
	// No total timeout: update archives can be large and slow links must not be
	// cut off mid-download. Per-operation deadlines come from the caller's
	// context; transport timeouts still fail dead connections quickly.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSHandshakeTimeout = 20 * time.Second
	transport.ResponseHeaderTimeout = 45 * time.Second
	transport.IdleConnTimeout = 90 * time.Second
	client := &http.Client{Transport: transport}
	inner, err := githubprovider.New(githubprovider.Config{
		Repository:   repo,
		AssetMatcher: preferUpdateArchive,
		HTTPClient:   client,
	})
	if err != nil {
		return nil, err
	}
	return &SignedGitHubProvider{inner: inner, repo: repo, pubKey: publicKey, client: client}, nil
}

func (p *SignedGitHubProvider) Name() string { return "github-signed" }

func (p *SignedGitHubProvider) Check(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	rel, err := p.inner.Check(ctx, req)
	if err != nil || rel == nil {
		return rel, err
	}
	tag, _ := rel.Metadata["github.release.tag"].(string)
	if tag == "" {
		tag = ReleaseTagPrefix + rel.Version
	}
	assets, err := p.fetchReleaseAssets(ctx, tag)
	if err != nil {
		return nil, err
	}
	selected := findAsset(assets, rel.Artifact.Filename)
	if selected == nil {
		return nil, fmt.Errorf("update: selected asset %s is missing from GitHub API", rel.Artifact.Filename)
	}
	digest, err := p.fetchAssetDigest(ctx, assets, ChecksumAssetName, rel.Artifact.Filename)
	if err != nil {
		return nil, err
	}
	if len(digest) == 0 {
		return nil, fmt.Errorf("update: %s has no checksum for %s", ChecksumAssetName, rel.Artifact.Filename)
	}
	sig, err := p.fetchAsset(ctx, assets, rel.Artifact.Filename+".sig", 1024)
	if err != nil {
		return nil, err
	}
	if !ed25519.Verify(p.pubKey, digest, sig) {
		return nil, fmt.Errorf("update: Ed25519 signature verification failed for %s", rel.Artifact.Filename)
	}
	rel.Verification = &updater.Verification{
		DigestAlgo:    "sha256",
		Digest:        digest,
		SignatureAlgo: "ed25519",
		Signature:     sig,
	}
	if rel.Metadata == nil {
		rel.Metadata = map[string]any{}
	}
	// The Wails provider uses this metadata key in Download. Point it at the
	// API asset endpoint so the bytes never depend on github.com's browser URL.
	rel.Metadata["github.asset.url"] = fmt.Sprintf("%s/repos/%s/releases/assets/%d", githubAPIBase, p.repo, selected.ID)
	return rel, nil
}

func (p *SignedGitHubProvider) Download(ctx context.Context, rel *updater.Release, dst io.Writer, onProgress func(written, total int64)) error {
	return p.inner.Download(ctx, rel, dst, onProgress)
}

func (p *SignedGitHubProvider) fetchReleaseAssets(ctx context.Context, tag string) ([]githubAsset, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/releases/tags/%s", githubAPIBase, p.repo, url.PathEscape(tag))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("update: fetch release assets: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update: GitHub release API returned %d", resp.StatusCode)
	}
	var release githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&release); err != nil {
		return nil, fmt.Errorf("update: decode release assets: %w", err)
	}
	return release.Assets, nil
}

func (p *SignedGitHubProvider) fetchAssetDigest(ctx context.Context, assets []githubAsset, sidecar, target string) ([]byte, error) {
	body, err := p.fetchAsset(ctx, assets, sidecar, 1<<20)
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(body), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimPrefix(fields[len(fields)-1], "*")
		name = strings.TrimPrefix(name, "./")
		if name != target {
			continue
		}
		digest, err := hex.DecodeString(fields[0])
		if err != nil || len(digest) != 32 {
			return nil, fmt.Errorf("update: malformed checksum for %s", target)
		}
		return digest, nil
	}
	return nil, nil
}

func (p *SignedGitHubProvider) fetchAsset(ctx context.Context, assets []githubAsset, name string, limit int64) ([]byte, error) {
	asset := findAsset(assets, name)
	if asset == nil {
		return nil, fmt.Errorf("update: release asset %s is missing", name)
	}
	endpoint := fmt.Sprintf("%s/repos/%s/releases/assets/%d", githubAPIBase, p.repo, asset.ID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/octet-stream")
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("update: fetch asset %s: %w", name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update: asset %s returned HTTP %d", name, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return nil, fmt.Errorf("update: read asset %s: %w", name, err)
	}
	if name == ChecksumAssetName {
		return data, nil
	}
	if len(data) == ed25519.SignatureSize {
		return data, nil
	}
	trimmed := []byte(strings.TrimSpace(string(data)))
	if len(trimmed) == ed25519.SignatureSize {
		return trimmed, nil
	}
	if decoded, derr := decodeBase64Signature(trimmed); derr == nil {
		return decoded, nil
	}
	return nil, fmt.Errorf("update: invalid signature length %d for %s", len(data), name)
}

func findAsset(assets []githubAsset, name string) *githubAsset {
	for i := range assets {
		if assets[i].Name == name {
			return &assets[i]
		}
	}
	return nil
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

func preferUpdateArchive(req updater.CheckRequest, assets []githubprovider.ReleaseAsset) int {
	platform := strings.ToLower(req.Platform)
	arch := strings.ToLower(req.Arch)
	extensions := []string{".zip", ".tar.gz"}
	for _, ext := range extensions {
		for i, asset := range assets {
			name := strings.ToLower(asset.Name)
			if strings.HasSuffix(name, ".sig") || strings.HasSuffix(name, ".asc") {
				continue
			}
			if strings.Contains(name, "-installer.") || strings.Contains(name, "_installer.") {
				continue
			}
			if strings.HasSuffix(name, ".dmg") || strings.HasSuffix(name, ".exe") ||
				strings.HasSuffix(name, ".msi") || strings.HasSuffix(name, ".deb") ||
				strings.HasSuffix(name, ".appimage") {
				continue
			}
			if !strings.HasSuffix(name, ext) {
				continue
			}
			if platform != "" && !strings.Contains(name, platform) {
				continue
			}
			if arch != "" && !containsArch(name, arch) {
				continue
			}
			return i
		}
	}
	return -1
}

func containsArch(name, arch string) bool {
	if strings.Contains(name, arch) {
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
