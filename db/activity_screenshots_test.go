package db

import (
	"encoding/json"
	"testing"
)

// TestActivityScreenshots: only tool_result rows whose metadata lists screenshots
// come back, newest first, with the metadata intact.
func TestActivityScreenshots(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		t.Skipf("postgres unavailable (%v) — skipping", err)
	}
	defer d.Close()

	expID, err := d.CreateExploration("test", "screenshots")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Exec(`DELETE FROM explorations WHERE id=$1`, expID)
	es := d.Exploration(expID)

	shot := func(p string) json.RawMessage { return json.RawMessage(`{"screenshots":["` + p + `"]}`) }
	rows := []Activity{
		{Worker: "work#1", Kind: "tool_result", Tool: "mcp__browser__browser_take_screenshot", Summary: "a", Metadata: shot("/w/browser/a.png")},
		{Worker: "work#1", Kind: "tool_result", Tool: "Bash", Summary: "no image"},
		{Worker: "work#1", Kind: "text", Summary: "text with metadata", Metadata: shot("/w/browser/ignored.png")},
		{Worker: "work#2", Kind: "tool_result", Tool: "mcp__browser__browser_take_screenshot", Summary: "b", Metadata: shot("/w/browser/b.png")},
	}
	for _, a := range rows {
		if _, err := es.AppendActivity(a); err != nil {
			t.Fatal(err)
		}
	}

	got, err := es.ActivityScreenshots(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d rows, want 2: %+v", len(got), got)
	}
	if got[0].Summary != "b" || got[1].Summary != "a" {
		t.Fatalf("want newest first (b, a), got %q, %q", got[0].Summary, got[1].Summary)
	}
	var m struct{ Screenshots []string }
	if err := json.Unmarshal(got[0].Metadata, &m); err != nil || len(m.Screenshots) != 1 || m.Screenshots[0] != "/w/browser/b.png" {
		t.Fatalf("metadata not returned intact: %s (%v)", got[0].Metadata, err)
	}
}
