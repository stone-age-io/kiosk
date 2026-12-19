package exports

import (
	"sort"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func seedItemLowStock(t *testing.T, app core.App, code, typ string, onHand, threshold int) {
	t.Helper()
	col, _ := app.FindCollectionByNameOrId("items")
	it := core.NewRecord(col)
	it.Set("code", code)
	it.Set("name", code)
	it.Set("type", typ)
	it.Set("tracking_mode", "quantity")
	it.Set("active", true)
	it.Set("quantity_on_hand", onHand)
	it.Set("reorder_threshold", threshold)
	if err := app.Save(it); err != nil {
		t.Fatalf("save item %s: %v", code, err)
	}
}

// TestComputeLowStockRows pins the shared predicate the CSV report and the
// metrics snapshot both depend on: threshold > 0 required, tools subtract
// nothing here (no open checkouts seeded), consumables use raw on-hand, and the
// kioskCode is stamped onto every row.
func TestComputeLowStockRows(t *testing.T) {
	app := setupApp(t)

	seedItemLowStock(t, app, "LOW", "tool", 2, 5)          // 2 ≤ 5 → low
	seedItemLowStock(t, app, "OK", "tool", 10, 3)          // 10 > 3 → not low
	seedItemLowStock(t, app, "NOTHRESH", "tool", 1, 0)     // threshold 0 → skipped
	seedItemLowStock(t, app, "GLOVES", "consumable", 1, 5) // 1 ≤ 5 → low

	rows, err := ComputeLowStockRows(app, "KIOSK-A")
	if err != nil {
		t.Fatalf("ComputeLowStockRows: %v", err)
	}

	got := make([]string, 0, len(rows))
	for _, r := range rows {
		got = append(got, r.ItemCode)
		if r.KioskCode != "KIOSK-A" {
			t.Errorf("row %s kiosk_code = %q, want KIOSK-A", r.ItemCode, r.KioskCode)
		}
	}
	sort.Strings(got)

	want := []string{"GLOVES", "LOW"}
	if len(got) != len(want) {
		t.Fatalf("low-stock items = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("low-stock items = %v, want %v", got, want)
		}
	}
}

// TestComputeLowStockRows_SubtractsMaintenance pins that a serialized tool's
// maintenance units come off available (they are owned, so they count toward
// quantity_on_hand, but cannot be checked out) — the same formula as the Items
// view's availableFor. 4 owned, 2 in maintenance, threshold 2 → available 2 →
// low; without the subtraction it would read 4 and drop off the report.
func TestComputeLowStockRows_SubtractsMaintenance(t *testing.T) {
	app := setupApp(t)

	col, _ := app.FindCollectionByNameOrId("items")
	it := core.NewRecord(col)
	it.Set("code", "DRILL")
	it.Set("name", "Drill")
	it.Set("type", "tool")
	it.Set("tracking_mode", "serialized")
	it.Set("active", true)
	it.Set("quantity_on_hand", 4)
	it.Set("reorder_threshold", 2)
	if err := app.Save(it); err != nil {
		t.Fatalf("save item: %v", err)
	}
	instCol, _ := app.FindCollectionByNameOrId("item_instances")
	for i, status := range []string{"in_service", "in_service", "maintenance", "maintenance"} {
		inst := core.NewRecord(instCol)
		inst.Set("item", it.Id)
		inst.Set("code", "DRILL-"+string(rune('A'+i)))
		inst.Set("status", status)
		if err := app.Save(inst); err != nil {
			t.Fatalf("save instance: %v", err)
		}
	}
	// The instance hooks that keep quantity_on_hand derived are not bound in
	// this test app, so pin it back to the non-retired count explicitly.
	it.Set("quantity_on_hand", 4)
	if err := app.Save(it); err != nil {
		t.Fatalf("re-save item: %v", err)
	}

	rows, err := ComputeLowStockRows(app, "KIOSK-A")
	if err != nil {
		t.Fatalf("ComputeLowStockRows: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %+v, want one DRILL row", rows)
	}
	r := rows[0]
	if r.Maintenance != 2 || r.Available != 2 || r.QuantityOnHand != 4 {
		t.Fatalf("DRILL row = %+v, want on_hand 4, maintenance 2, available 2", r)
	}
}
