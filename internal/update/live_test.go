package update

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// TestLiveLookup is opt-in so normal runs stay offline.
func TestLiveLookup(t *testing.T) {
	if os.Getenv("AIDM_LIVE_UPDATE") != "1" {
		t.Skip("set AIDM_LIVE_UPDATE=1 to hit GitHub")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	found, err := lookupLatest(ctx, http.DefaultClient, ReleaseRepository, "windows", "amd64", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if found == nil {
		t.Fatal("expected a newer release than 1.0.0")
	}
	if len(found.Signature) != 64 || len(found.Digest) != 32 {
		t.Fatalf("bad signature/digest sizes: %d/%d", len(found.Signature), len(found.Digest))
	}
	pub, err := PublicKey()
	if err != nil {
		t.Fatal(err)
	}
	provider, err := NewSignedGitHubProvider(ReleaseRepository, "1.0.0", pub)
	if err != nil {
		t.Fatal(err)
	}
	rel, err := provider.Check(ctx, updater.CheckRequest{Platform: "windows", Arch: "amd64"})
	if err != nil {
		t.Fatal(err)
	}
	if rel == nil || rel.Version != found.Version || rel.Artifact.Filename != found.Filename {
		t.Fatalf("provider Check mismatch: %+v", rel)
	}
	if rel.Verification == nil || len(rel.Verification.Signature) != 64 {
		t.Fatalf("provider did not attach a verification block: %+v", rel.Verification)
	}
	if !strings.HasSuffix(rel.Artifact.Filename, "-installer.exe") {
		t.Fatalf("windows should prefer the setup program, got %s", rel.Artifact.Filename)
	}
	if _, ok := rel.Metadata["download.url"].(string); !ok {
		t.Fatal("release must carry a download URL")
	}
}
