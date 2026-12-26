package update

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// SignedGitHubProvider resolves releases through GitHub's public web endpoints
// instead of api.github.com. The REST API allows only 60 unauthenticated
// requests per hour per IP, which shared or carrier-grade NAT networks exhaust
// immediately; the release page endpoints have no such quota. Every artifact is
// still authenticated with the Ed25519 key pinned at build time.
type SignedGitHubProvider struct {
	repo    string
	current string
	pubKey  ed25519.PublicKey
	client  *http.Client
}

func NewSignedGitHubProvider(repo, currentVersion string, publicKey ed25519.PublicKey) (*SignedGitHubProvider, error) {
	// No total timeout: update archives can be large and slow links must not be
	// cut off mid-download. Per-operation deadlines come from the caller's
	// context; transport timeouts still fail dead connections quickly.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSHandshakeTimeout = 20 * time.Second
	transport.ResponseHeaderTimeout = 45 * time.Second
	transport.IdleConnTimeout = 90 * time.Second
	client := &http.Client{Transport: transport}
	return &SignedGitHubProvider{repo: repo, current: currentVersion, pubKey: publicKey, client: client}, nil
}

func (p *SignedGitHubProvider) Name() string { return "github-signed" }

func (p *SignedGitHubProvider) Check(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	found, err := lookupLatest(ctx, p.client, p.repo, req.Platform, req.Arch, p.current)
	if err != nil || found == nil {
		return nil, err
	}
	if !ed25519.Verify(p.pubKey, found.Digest, found.Signature) {
		return nil, fmt.Errorf("update: Ed25519 signature verification failed for %s", found.Filename)
	}
	rel := &updater.Release{
		Version: found.Version,
		Artifact: updater.Artifact{
			Filename: found.Filename,
			Filetype: strings.TrimPrefix(filepath.Ext(found.Filename), "."),
			Platform: req.Platform,
			Arch:     req.Arch,
		},
		Verification: &updater.Verification{
			DigestAlgo:    "sha256",
			Digest:        found.Digest,
			SignatureAlgo: "ed25519",
			Signature:     found.Signature,
		},
		Metadata: map[string]any{
			"download.url": found.Download,
			"release.tag":  found.Tag,
		},
	}
	return rel, nil
}

func (p *SignedGitHubProvider) Download(ctx context.Context, rel *updater.Release, dst io.Writer, onProgress func(written, total int64)) error {
	url, _ := rel.Metadata["download.url"].(string)
	if url == "" {
		return fmt.Errorf("update: release has no download URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("update: download %s: %w", rel.Artifact.Filename, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("update: download returned HTTP %d", resp.StatusCode)
	}
	total := resp.ContentLength
	var written int64
	buf := make([]byte, 32*1024)
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := dst.Write(buf[:n]); werr != nil {
				return werr
			}
			written += int64(n)
			if onProgress != nil {
				onProgress(written, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return fmt.Errorf("update: read download: %w", rerr)
		}
	}
	if total > 0 && written < total {
		return fmt.Errorf("update: download ended early (%d of %d bytes)", written, total)
	}
	return nil
}
