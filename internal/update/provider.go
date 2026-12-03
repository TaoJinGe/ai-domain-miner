package update

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
	githubprovider "github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

// SignedGitHubProvider uses Wails' mature GitHub Releases provider for
// release lookup/download, then adds mandatory Ed25519 verification over the
// SHA-256 digest. The updater itself also verifies the digest while streaming.
type SignedGitHubProvider struct {
	inner  *githubprovider.Provider
	repo   string
	pubKey ed25519.PublicKey
	client *http.Client
}

func NewSignedGitHubProvider(repo string, publicKey ed25519.PublicKey) (*SignedGitHubProvider, error) {
	client := &http.Client{Timeout: 60 * time.Second}
	inner, err := githubprovider.New(githubprovider.Config{
		Repository:    repo,
		ChecksumAsset: ChecksumAssetName,
		AssetMatcher:  preferUpdateArchive,
		HTTPClient:    client,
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
	if rel.Verification == nil || len(rel.Verification.Digest) == 0 {
		return nil, fmt.Errorf("update: release %s is missing SHA256SUMS digest", rel.Version)
	}
	tag, _ := rel.Metadata["github.release.tag"].(string)
	if tag == "" {
		tag = ReleaseTagPrefix + rel.Version
	}
	sigURL := fmt.Sprintf("https://github.com/%s/releases/download/%s/%s.sig",
		p.repo, url.PathEscape(tag), url.PathEscape(rel.Artifact.Filename))
	sig, err := p.fetchSignature(ctx, sigURL)
	if err != nil {
		return nil, err
	}
	if !ed25519.Verify(p.pubKey, rel.Verification.Digest, sig) {
		return nil, fmt.Errorf("update: Ed25519 signature verification failed for %s", rel.Artifact.Filename)
	}
	rel.Verification.SignatureAlgo = "ed25519"
	rel.Verification.Signature = sig
	return rel, nil
}

func (p *SignedGitHubProvider) Download(ctx context.Context, rel *updater.Release, dst io.Writer, onProgress func(written, total int64)) error {
	return p.inner.Download(ctx, rel, dst, onProgress)
}

func (p *SignedGitHubProvider) fetchSignature(ctx context.Context, sigURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sigURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("update: download signature: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update: signature asset unavailable (%d)", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if err != nil {
		return nil, fmt.Errorf("update: read signature: %w", err)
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
