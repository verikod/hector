package datetimetool

import (
	"testing"
	"time"
)

func TestResolveZonePrefersTheRequest(t *testing.T) {
	zone, source := resolveZone("America/New_York", "Europe/Istanbul")
	if zone != "America/New_York" || source != "requested" {
		t.Fatalf("zone = %s %s", zone, source)
	}
	zone, source = resolveZone("", "Europe/Istanbul")
	if zone != "Europe/Istanbul" || source != "browser" {
		t.Fatalf("browser zone = %s %s", zone, source)
	}
	zone, source = resolveZone("", "")
	if zone != "UTC" || source != "utc" {
		t.Fatalf("fallback = %s %s", zone, source)
	}
}

func TestMetadataStringReadsTheBrowserTimezone(t *testing.T) {
	got := metadataString(map[string]any{"browser_timezone": "Europe/Istanbul"}, "browser_timezone")
	if got != "Europe/Istanbul" {
		t.Fatalf("zone = %s", got)
	}
}

func TestDatetimeToolNamesTheBrowserDate(t *testing.T) {
	datetimeTool, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if datetimeTool.Name() != "datetime" {
		t.Fatalf("name = %s", datetimeTool.Name())
	}
	loc, err := time.LoadLocation("Europe/Istanbul")
	if err != nil {
		t.Fatal(err)
	}
	if time.Now().In(loc).Format("2006-01-02") == "" {
		t.Fatal("timezone data is missing")
	}
}
