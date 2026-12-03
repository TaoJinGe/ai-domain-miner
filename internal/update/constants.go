package update

import (
	"crypto/ed25519"
	"encoding/base64"
)

const (
	// ReleaseRepository is the public release-only repository. It must never
	// contain source code, tokens or private keys.
	ReleaseRepository = "TaoJinGe/ai-domain-miner-releases"
	ReleasePageURL    = "https://github.com/TaoJinGe/ai-domain-miner-releases/releases/latest"
	ReleaseTagPrefix  = "v"
	ChecksumAssetName = "SHA256SUMS.txt"
)

// UpdateSigningPublicKeyBase64 is the Ed25519 public key pinned at build time.
// The corresponding private key exists only in the private source repository's
// GitHub Actions secret.
const UpdateSigningPublicKeyBase64 = "fBwixFe6j1W14w8mXKDDRZay8l8nfcs4Q6lQFZP3ULI="

func PublicKey() (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(UpdateSigningPublicKeyBase64)
	if err != nil {
		return nil, err
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, errInvalidPublicKey
	}
	return ed25519.PublicKey(raw), nil
}
