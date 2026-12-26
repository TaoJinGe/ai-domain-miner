package checker

import (
	"testing"

	domainapi "github.com/alibabacloud-go/domain-20180129/v5/client"
	"github.com/alibabacloud-go/tea/tea"
)

func response(avail, reason, premium string) *domainapi.CheckDomainResponse {
	return &domainapi.CheckDomainResponse{Body: &domainapi.CheckDomainResponseBody{
		Avail: tea.String(avail), Reason: tea.String(reason), Premium: tea.String(premium),
	}}
}

func TestMapAliyunResponse(t *testing.T) {
	if got := mapAliyunResponse(response("1", "", "false")); got.Status != StatusAvailable || !got.Registrable {
		t.Fatalf("available: %+v", got)
	}
	if got := mapAliyunResponse(response("1", "", "true")); got.Status != StatusPremium || !got.Registrable {
		t.Fatalf("premium: %+v", got)
	}
	if got := mapAliyunResponse(response("0", "In use", "false")); got.Status != StatusRegistered || got.Registrable {
		t.Fatalf("registered: %+v", got)
	}
	if got := mapAliyunResponse(response("0", "Reserved", "false")); got.Status != StatusReserved || got.Registrable {
		t.Fatalf("reserved: %+v", got)
	}
	unavailable := mapAliyunResponse(response("0", "", "false"))
	if unavailable.Status != StatusRegistered || unavailable.Registrable {
		t.Fatalf("Avail=0 must be unavailable: %+v", unavailable)
	}
	if got := mapAliyunResponse(response("3", "", "false")); got.Status != StatusReserved {
		t.Fatalf("pre-registration: %+v", got)
	}
	if got := mapAliyunResponse(response("4", "", "false")); got.Status != StatusReserved {
		t.Fatalf("deletable reservation: %+v", got)
	}
	if got := mapAliyunResponse(response("-1", "error", "false")); got.Status != StatusFailed || got.Error == "" {
		t.Fatalf("abnormal status: %+v", got)
	}
	if got := mapAliyunResponse(response("-2", "", "false")); got.Status != StatusReserved {
		t.Fatalf("suspended: %+v", got)
	}
	if got := mapAliyunResponse(response("-3", "", "false")); got.Status != StatusReserved {
		t.Fatalf("blacklist: %+v", got)
	}
	if got := mapAliyunResponse(nil); got.Status != StatusUnknown {
		t.Fatalf("nil response: %+v", got)
	}
}

func TestClassifyAliyunError(t *testing.T) {
	auth := classifyAliyunError(&tea.SDKError{
		Code: tea.String("InvalidAccessKeyId.NotFound"), Message: tea.String("bad key"), StatusCode: tea.Int(400),
	})
	if !auth.Fatal || auth.Status != StatusFailed {
		t.Fatalf("expected fatal auth error: %+v", auth)
	}
	network := classifyAliyunError(&tea.SDKError{
		Code: tea.String("Timeout"), Message: tea.String("request timed out"), StatusCode: tea.Int(408),
	})
	if network.Fatal {
		t.Fatalf("timeout should not be fatal: %+v", network)
	}
	plain := classifyAliyunError(tea.NewSDKError(map[string]any{"code": "InvalidDomainName", "message": "bad domain"}))
	if plain.Status != StatusFailed {
		t.Fatalf("expected failed: %+v", plain)
	}
}
