package protocol

import (
	"strings"
	"testing"
)

func TestEmbeddedProfilesMatchConstants(t *testing.T) {
	dp := DefaultDesktopProfile()
	if dp.Origin != DesktopOrigin || dp.Domain != DesktopDomain || dp.Version != DesktopVersion || dp.UserAgent != DesktopUA {
		t.Fatalf("desktop profile mismatch: %+v", dp)
	}
	if dp.RequiresDeviceToken {
		t.Fatal("desktop profile must not require device token")
	}
	cp := DefaultCLIProfile()
	if cp.Origin != CNDefaultBase || cp.Domain != CNDefaultDomain || cp.Version != CLIVersion || cp.ClientProduct != ClientProduct {
		t.Fatalf("cli profile mismatch: %+v", cp)
	}
	if !cp.RequiresDeviceToken {
		t.Fatal("cli profile must require device token")
	}
}

func TestResolveChannelPrecedenceAndMutualExclusion(t *testing.T) {
	p1 := ResolveChannel("CLI", "workbuddy-desktop-v1", "cli-pool")
	if p1.ProtocolRev != "workbuddy-desktop-v1" || p1.RequiresDeviceToken {
		t.Fatalf("explicit desktop protocolRev should win, got %+v", p1)
	}
	p2 := ResolveChannel("WorkBuddy", "", "cli-legacy")
	if p2.ProtocolRev != "workbuddy-desktop-v1" || p2.RequiresDeviceToken {
		t.Fatalf("WorkBuddy authChannel should resolve to desktop, got %+v", p2)
	}
	p3 := ResolveChannel("", "cli-clean-v4", "")
	if p3.ProtocolRev != "cli-clean-v4" || !p3.RequiresDeviceToken {
		t.Fatalf("cli protocolRev should resolve to cli, got %+v", p3)
	}
	p4 := ResolveChannel("", "", "my-cli")
	if p4.ProtocolRev != "cli-clean-v4" || !p4.RequiresDeviceToken {
		t.Fatalf("cli turingChannel should resolve to cli, got %+v", p4)
	}
}

func TestDesktopAdapterPreviewAndOverride(t *testing.T) {
	ad := AdapterFor("WorkBuddy", "workbuddy-desktop-v1", "")
	if got := ad.ChatURL(""); got != DesktopOrigin+ChatPath {
		t.Fatalf("unexpected default desktop chat url: %s", got)
	}
	if got := ad.ChatURL("https://mock.example.com/"); got != "https://mock.example.com"+ChatPath {
		t.Fatalf("unexpected overridden desktop chat url: %s", got)
	}
	prev := ad.PreviewHeaders(PreviewHeaderParams{
		UID:         "u-desktop",
		AccessToken: "eyJhbGciOiJIUzI1NiJ9.abcdef123456.sig",
		DeviceID:    "dev-12345678",
		MachineID:   "mach-abc",
	})
	if prev["User-Agent"] != DesktopUA {
		t.Fatalf("expected desktop UA in preview, got %q", prev["User-Agent"])
	}
	if prev["X-Ide-Type"] != "WorkBuddy" {
		t.Fatalf("expected X-Ide-Type=WorkBuddy in preview, got %q", prev["X-Ide-Type"])
	}
	if !strings.Contains(prev["Authorization"], "…") {
		t.Fatalf("expected redacted Authorization header, got %q", prev["Authorization"])
	}
	if _, hasDT := prev["X-Device-Token"]; hasDT {
		t.Fatal("desktop preview must not include X-Device-Token")
	}
}
