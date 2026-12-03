package update

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
	githubprovider "github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

func TestPreferUpdateArchive(t *testing.T) {
	assets := []githubprovider.ReleaseAsset{
		{Name: "AI-Domain-Miner-v1.0.1-windows-amd64-installer.exe"},
		{Name: "AI-Domain-Miner-v1.0.1-windows-amd64.zip"},
		{Name: "AI-Domain-Miner-v1.0.1-windows-arm64.zip"},
		{Name: "AI-Domain-Miner-v1.0.1-darwin-arm64.zip"},
		{Name: "AI-Domain-Miner-v1.0.1-linux-amd64.tar.gz"},
	}
	cases := []struct {
		platform string
		arch     string
		want     string
	}{
		{"windows", "amd64", "AI-Domain-Miner-v1.0.1-windows-amd64.zip"},
		{"windows", "arm64", "AI-Domain-Miner-v1.0.1-windows-arm64.zip"},
		{"darwin", "arm64", "AI-Domain-Miner-v1.0.1-darwin-arm64.zip"},
		{"linux", "amd64", "AI-Domain-Miner-v1.0.1-linux-amd64.tar.gz"},
	}
	for _, tc := range cases {
		idx := preferUpdateArchive(updater.CheckRequest{Platform: tc.platform, Arch: tc.arch}, assets)
		if idx < 0 || assets[idx].Name != tc.want {
			t.Fatalf("%s/%s: got index %d, want %s", tc.platform, tc.arch, idx, tc.want)
		}
	}
}

func TestFindAsset(t *testing.T) {
	assets := []githubAsset{{ID: 1, Name: "a.zip"}, {ID: 2, Name: "SHA256SUMS.txt"}}
	if got := findAsset(assets, "SHA256SUMS.txt"); got == nil || got.ID != 2 {
		t.Fatalf("findAsset failed: %+v", got)
	}
	if got := findAsset(assets, "missing"); got != nil {
		t.Fatalf("expected nil, got %+v", got)
	}
}
