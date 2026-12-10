package synapse

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReadChromaProfileAcrossRotation(t *testing.T) {
	dir := t.TempDir()
	systray := filepath.Join(dir, "systray_systrayv2.log")
	oldLog := filepath.Join(dir, "lighting-engine1.log")
	newLog := filepath.Join(dir, "lighting-engine2.log")
	writeLog := func(path, contents string, modified time.Time) {
		t.Helper()
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, modified, modified); err != nil {
			t.Fatal(err)
		}
	}
	const profiles = `[{"profiles":[{"id":"abc123","name":"Default"},{"id":"def456","name":"Gaming"}],"currentProfile":"abc123"}]`
	const catalog = "info: " + chromaCatalogMarker + " " + profiles + " " + profiles
	const oldState = "info: LightingManager.onStorageChange_ChromaStudioUsers ==><== final this.isAdvancedEngine:true, this.advancedProfileId:abc123"
	const newState = "info: LightingManager.enableAdvancedEngine() LIGHTING_VARS.advancedEngine:99, isAdvancedEngine:true, this.advancedProfileId:def456 ==><=="

	if got := ReadChromaProfile(systray); got != "" {
		t.Fatalf("missing logs yielded profile %q", got)
	}
	now := time.Now()
	writeLog(oldLog, catalog+"\r\n"+oldState+"\r\n", now.Add(-time.Minute))
	writeLog(newLog, "new rotated log\n", now)
	if got := ReadChromaProfile(systray); got != "Default" {
		t.Fatalf("profile after rotation = %q, want Default", got)
	}
	writeLog(newLog, newState+"\n"+chromaCatalogMarker+" [{", now)
	if got := ReadChromaProfile(systray); got != "Gaming" {
		t.Fatalf("profile after switch = %q, want Gaming", got)
	}
	writeLog(newLog, newState+"\ninfo: "+chromaDisabledMarker+"\n", now)
	if got := ReadChromaProfile(systray); got != "" {
		t.Fatalf("disabled Chroma yielded profile %q", got)
	}
}
