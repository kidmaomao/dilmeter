package main

import "testing"

func TestOTMielHotfixUpdatePath(t *testing.T) {
	oldVersion, oldDisplay := AppVersion, AppDisplayVersion
	t.Cleanup(func() { AppVersion, AppDisplayVersion = oldVersion, oldDisplay })
	fix := updateManifest{
		Version: "1.6.12-otfix.1", DisplayVersion: "1.6.11fix",
		URL:    officialUpdateBaseURL + "/DilmeterOT.zip",
		SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
	if err := validateUpdateManifest(fix); err != nil {
		t.Fatal(err)
	}
	AppVersion, AppDisplayVersion = "1.6.11", "1.6.11"
	if offer := toUpdateStatus(fix); !offer.Available || offer.LatestVersion != fix.DisplayVersion {
		t.Fatalf("OT 1.6.11 missed the fix: %+v", offer)
	}
	AppVersion, AppDisplayVersion = fix.Version, fix.DisplayVersion
	if toUpdateStatus(fix).Available || toUpdateStatus(updateManifest{Version: "1.6.11"}).Available {
		t.Fatal("installed hotfix offered itself or an older release")
	}
	if !toUpdateStatus(updateManifest{Version: "1.6.12"}).Available || compareVersions(fix.Version, "1.6.12") >= 0 {
		t.Fatal("1.6.12 must supersede the OT fix")
	}
}

func TestOTHotfixUpdateCompatibility(t *testing.T) {
	oldVersion, oldDisplay := AppVersion, AppDisplayVersion
	t.Cleanup(func() { AppVersion, AppDisplayVersion = oldVersion, oldDisplay })
	manifest := updateManifest{Version: "1.5.3", DisplayVersion: "1.5.2 R2", Notes: "新增繁体中文及台服档适配"}
	// This numeric comparison is also the one shipped in the old 1.5.2 client.
	if compareVersions(manifest.Version, "1.5.2") <= 0 {
		t.Fatal("legacy OT 1.5.2 must receive the hotfix")
	}
	AppVersion, AppDisplayVersion = "1.5.2", "1.5.2"
	if status := toUpdateStatus(manifest); !status.Available || status.LatestVersion != "1.5.2 R2" {
		t.Fatalf("hotfix offer: %+v", status)
	}
	AppVersion, AppDisplayVersion = "1.5.3", "1.5.2 R2"
	if status := toUpdateStatus(manifest); status.Available || status.CurrentVersion != "1.5.2 R2" {
		t.Fatalf("installed hotfix must not repeatedly offer itself: %+v", status)
	}
	if toUpdateStatus(updateManifest{Version: "1.5.2"}).Available {
		t.Fatal("stale mirror must not downgrade the hotfix")
	}
	if status := toUpdateStatus(updateManifest{Version: "1.5.4"}); !status.Available || status.LatestVersion != "1.5.4" {
		t.Fatalf("next release must remain reachable: %+v", status)
	}
}
