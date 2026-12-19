package main

import "testing"

func TestToahHotfixUpdatePath(t *testing.T) {
	version, display := AppVersion, AppDisplayVersion
	t.Cleanup(func() { AppVersion, AppDisplayVersion = version, display })
	fix := updateManifest{
		Version: "1.6.13-fix.1", DisplayVersion: "1.6.12fix",
		URL:    officialUpdateBaseURL + "/" + AppName + ".zip",
		SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
	if err := validateUpdateManifest(fix); err != nil {
		t.Fatal(err)
	}
	for _, prior := range []string{"1.6.12-otfix.1", "1.6.12"} {
		AppVersion, AppDisplayVersion = prior, prior
		if status := toUpdateStatus(fix); !status.Available || status.LatestVersion != fix.DisplayVersion {
			t.Fatalf("%s did not receive the fix: %+v", prior, status)
		}
	}
	AppVersion, AppDisplayVersion = fix.Version, fix.DisplayVersion
	if status := toUpdateStatus(fix); status.Available || status.CurrentVersion != fix.DisplayVersion || toUpdateStatus(updateManifest{Version: "1.6.12"}).Available {
		t.Fatal("the installed hotfix should not prompt again or downgrade")
	}
	if !toUpdateStatus(updateManifest{Version: "1.6.13"}).Available {
		t.Fatal("next stable version did not supersede the hotfix")
	}
}
