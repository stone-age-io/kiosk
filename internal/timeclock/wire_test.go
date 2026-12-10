package timeclock

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// The punch time on the wire is punched_at, a domain name, never the generic
// occurred_at (ADR 0008 rule 3, as amended 2026-12-10). The database column
// keeps its name; these pin the JSON that leaves the process.
func TestPunchWireNames(t *testing.T) {
	at := time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)
	for name, v := range map[string]any{
		"KV punch state": PunchStatePayload{UserCode: "EMP-2", ClockedIn: true, OccurredAt: at, SourcePunchID: "p1"},
		"punch result":   PunchResult{PunchID: "p1", OccurredAt: at},
		"merged state":   State{ClockedIn: true, OccurredAt: at},
	} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), `"punched_at":"2026-12-10T08:00:00Z"`) || strings.Contains(string(b), "occurred_at") {
			t.Errorf("%s: %s", name, b)
		}
	}
}
