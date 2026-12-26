package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// release-manifest writes SHA256SUMS.txt and raw Ed25519 signatures for every
// updater archive in a release directory. The private key is provided only via
// the UPDATE_SIGNING_KEY environment variable (base64-encoded PKCS#8 PEM).
func main() {
	dir := flag.String("dir", "release", "directory containing release assets")
	flag.Parse()

	key, err := loadPrivateKey(os.Getenv("UPDATE_SIGNING_KEY"))
	if err != nil {
		fatal(err)
	}
	entries, err := os.ReadDir(*dir)
	if err != nil {
		fatal(err)
	}
	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		lower := strings.ToLower(name)
		if lower == "sha256sums.txt" || strings.HasSuffix(lower, ".sig") || lower == "release_notes.md" {
			continue
		}
		files = append(files, name)
	}
	sort.Strings(files)

	var sums strings.Builder
	for _, name := range files {
		path := filepath.Join(*dir, name)
		digest, err := sha256File(path)
		if err != nil {
			fatal(err)
		}
		fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(digest), name)
		if isUpdaterArchive(name) {
			sig := ed25519.Sign(key, digest)
			if err := os.WriteFile(path+".sig", sig, 0o644); err != nil {
				fatal(err)
			}
		}
	}
	if err := os.WriteFile(filepath.Join(*dir, "SHA256SUMS.txt"), []byte(sums.String()), 0o644); err != nil {
		fatal(err)
	}
	fmt.Printf("manifest: %d files, %d signed update archives\n", len(files), countSigned(files))
}

func isUpdaterArchive(name string) bool {
	lower := strings.ToLower(name)
	if strings.Contains(lower, "sha256") {
		return false
	}
	// Installers are signed too: the in-app updater runs the setup program and
	// must be able to authenticate its bytes before executing it.
	return strings.HasSuffix(lower, ".zip") || strings.HasSuffix(lower, ".tar.gz") ||
		strings.HasSuffix(lower, ".exe") || strings.HasSuffix(lower, ".dmg")
}

func countSigned(files []string) int {
	count := 0
	for _, name := range files {
		if isUpdaterArchive(name) {
			count++
		}
	}
	return count
}

func sha256File(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	return sum[:], nil
}

func loadPrivateKey(encoded string) (ed25519.PrivateKey, error) {
	if strings.TrimSpace(encoded) == "" {
		return nil, fmt.Errorf("UPDATE_SIGNING_KEY is empty")
	}
	data := []byte(strings.TrimSpace(encoded))
	if decoded, err := base64.StdEncoding.DecodeString(string(data)); err == nil {
		data = decoded
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("UPDATE_SIGNING_KEY is not PEM or base64-encoded PEM")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("signing key is not Ed25519")
	}
	return key, nil
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "release-manifest:", err)
	os.Exit(1)
}
