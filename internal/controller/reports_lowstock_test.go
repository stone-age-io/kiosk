package controller

import (
	"encoding/json"
	"testing"
)

// TestLowStockRowsForKiosk_SubtractsMaintenance pins that the fleet low-stock
// report takes a kiosk's maintenance units off available, the same formula as
// the kiosk's own report and the SPA's availableFor: 4 on hand, 2 in
// maintenance, 1 out, threshold 1 → available 1 → low.
func TestLowStockRowsForKiosk_SubtractsMaintenance(t *testing.T) {
	app := setupApp(t)
	raw, _ := json.Marshal(map[string]any{"items": []map[string]any{{
		"item_code": "DRILL", "item_name": "Drill", "tracking_mode": "serialized",
		"quantity_on_hand": 4, "reorder_threshold": 1, "active": true,
		"maintenance": 2, "out": 1,
	}}})

	rows, err := lowStockRowsForKiosk(app, "K1", raw, map[string]string{})
	if err != nil {
		t.Fatalf("lowStockRowsForKiosk: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %+v, want one DRILL row", rows)
	}
	if r := rows[0]; r.Available != 1 || r.Maintenance != 2 || r.Out != 1 {
		t.Fatalf("row = %+v, want available 1, maintenance 2, out 1", r)
	}
}
