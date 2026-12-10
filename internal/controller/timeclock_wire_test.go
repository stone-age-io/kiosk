package controller

import (
	"encoding/json"
	"strings"
	"testing"
)

// The controller publishes timeclock.punch with the backdated time as
// punched_at, the name the node's timeclockPunchRequest reads (ADR 0008
// rule 3, as amended 2026-12-10).
func TestTimeclockPunchCommandWireName(t *testing.T) {
	b, err := json.Marshal(timeclockPunchCommandPayload{UserCode: "EMP-2", OccurredAt: "2026-12-10T08:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"punched_at":"2026-12-10T08:00:00Z"`) || strings.Contains(string(b), "occurred_at") {
		t.Fatalf("payload: %s", b)
	}
}
