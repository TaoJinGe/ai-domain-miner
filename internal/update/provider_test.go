package update

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestParseSumsAndPickAsset(t *testing.T) {
	digest := hex.EncodeToString(make([]byte, sha256.Size))
	sums := parseSums(strings.Join([]string{
		digest + "  AI-Domain-Miner-v1.0.50-windows-amd64-installer.exe",
		digest + "  AI-Domain-Miner-v1.0.50-windows-amd64.zip",
		digest + " *AI-Domain-Miner-v1.0.50-darwin-universal.dmg",
		digest + "  AI-Domain-Miner-v1.0.50-linux-amd64.tar.gz",
		"garbage line",
	}, "\n"))
	if len(sums) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(sums))
	}
	cases := []struct{ platform, arch, want string }{
		{"windows", "amd64", "AI-Domain-Miner-v1.0.50-windows-amd64-installer.exe"},
		{"darwin", "arm64", "AI-Domain-Miner-v1.0.50-darwin-universal.dmg"},
		{"linux", "amd64", "AI-Domain-Miner-v1.0.50-linux-amd64.tar.gz"},
	}
	for _, tc := range cases {
		if got := pickAsset(sums, tc.platform, tc.arch); got != tc.want {
			t.Fatalf("%s/%s: got %q, want %q", tc.platform, tc.arch, got, tc.want)
		}
	}
}

func TestVersionFromNameAndCompare(t *testing.T) {
	version, tag, ok := versionFromName("AI-Domain-Miner-v1.0.50-windows-amd64.zip")
	if !ok || version != "1.0.50" || tag != "v1.0.50" {
		t.Fatalf("unexpected parse: %q %q %v", version, tag, ok)
	}
	if compareVersions("1.0.50", "1.0.51") != -1 {
		t.Fatal("1.0.50 should be older than 1.0.51")
	}
	if compareVersions("1.0.50", "1.0.50") != 0 {
		t.Fatal("equal versions must compare equal")
	}
	if compareVersions("v1.0.9", "1.0.10") != -1 {
		t.Fatal("numeric comparison must treat 1.0.10 newer than 1.0.9")
	}
}
