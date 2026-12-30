package migrations

import (
	"testing"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/stone-age-io/kiosk/internal/instances"
)

// newApp boots a fresh PB instance in a temp dir with quiet bootstrap.
// Each test gets its own DB — isolation matters more than speed for
// migration smoke tests.
func newApp(t *testing.T) *pocketbase.PocketBase {
	t.Helper()
	t.Setenv("KIOSK_QUIET_BOOTSTRAP", "1")
	app := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir:  t.TempDir(),
		HideStartBanner: true,
	})
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	t.Cleanup(func() { _ = app.ResetBootstrapState() })
	return app
}

// TestKioskMigrationsApplyCleanly is the primary smoke test: every
// init()-registered migration applies without error against an empty DB
// and the kiosk's expected collections + bootstrap admin land.
//
// Failure here means a migration regression got introduced and the rest
// of the test suite (which depends on these migrations as setup) would
// fail with a less clear signal. This test isolates the schema-only
// issue.
func TestKioskMigrationsApplyCleanly(t *testing.T) {
	app := newApp(t)

	runner := core.NewMigrationsRunner(app, core.AppMigrations)
	if _, err := runner.Up(); err != nil {
		t.Fatalf("kiosk migrations failed: %v", err)
	}

	// Verify the kiosk's expected collections exist.
	for _, name := range []string{
		"users", "admins", "items", "item_instances",
		"transactions", "transaction_lines", "open_checkouts",
		"stock_adjustments", "instance_audit",
	} {
		if _, err := app.FindCollectionByNameOrId(name); err != nil {
			t.Errorf("collection %q missing after migrate: %v", name, err)
		}
	}

	// admin_close must be in transaction_lines.action enum, and the
	// closure fields must exist. Pins the 1789000000 migration so a
	// future regression on the action enum (or accidental field rename)
	// surfaces here rather than as a runtime panic in commit.AdminClose.
	lines, err := app.FindCollectionByNameOrId("transaction_lines")
	if err != nil {
		t.Fatalf("find transaction_lines: %v", err)
	}
	if f := lines.Fields.GetByName("action"); f != nil {
		if sel, ok := f.(*core.SelectField); ok {
			found := false
			for _, v := range sel.Values {
				if v == "admin_close" {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("transaction_lines.action missing admin_close; have %v", sel.Values)
			}
		}
	}
	for _, name := range []string{"closed_by_admin", "closure_reason"} {
		if lines.Fields.GetByName(name) == nil {
			t.Errorf("transaction_lines.%s missing", name)
		}
	}
	txs, err := app.FindCollectionByNameOrId("transactions")
	if err != nil {
		t.Fatalf("find transactions: %v", err)
	}
	for _, name := range []string{"closed_by_admin", "command_id"} {
		if txs.Fields.GetByName(name) == nil {
			t.Errorf("transactions.%s missing", name)
		}
	}

	// Bootstrap admin record should be seeded — the init migration writes
	// admin@kiosk.local with a printed-once random password.
	bootstrap, err := app.FindFirstRecordByFilter("admins",
		"email = {:e}", dbx.Params{"e": "admin@kiosk.local"})
	if err != nil {
		t.Errorf("bootstrap admin not found: %v", err)
	}
	if bootstrap != nil && !bootstrap.GetBool("active") {
		t.Error("bootstrap admin should be active=true")
	}
}

// TestMigrationsAreIdempotent confirms that running the migration runner
// a second time on an already-migrated DB is a no-op — PB tracks
// _migrations and skips. Pinned because a future migration author might
// accidentally rely on first-run semantics.
func TestMigrationsAreIdempotent(t *testing.T) {
	app := newApp(t)
	runner := core.NewMigrationsRunner(app, core.AppMigrations)
	if _, err := runner.Up(); err != nil {
		t.Fatalf("first run: %v", err)
	}
	// A second run must succeed without re-executing any migration body
	// (re-executing the init migration's bootstrap-admin seed would
	// fail on email-uniqueness).
	if _, err := runner.Up(); err != nil {
		t.Fatalf("second run (should be no-op): %v", err)
	}
}

// TestDropLocation runs 1806000000 against a database that used the feature: an
// observed unit, an edited template and a schedule. The unit survives without
// the location fields, and the report key, its schedule and its template go.
func TestDropLocation(t *testing.T) {
	app := newApp(t)
	if _, err := core.NewMigrationsRunner(app, core.AppMigrations).Up(); err != nil {
		t.Fatalf("migrations up: %v", err)
	}
	for _, up := range []func(core.App) error{
		addInstanceLastObservedUp,
		addInstanceBLEIDUp,
		func(app core.App) error { return extendScheduledReportsKey(app, "reconciliation") },
	} {
		if err := up(app); err != nil {
			t.Fatalf("restore the old schema: %v", err)
		}
	}
	add := func(collection string, values map[string]any) string {
		t.Helper()
		col, err := app.FindCollectionByNameOrId(collection)
		if err != nil {
			t.Fatalf("find %s: %v", collection, err)
		}
		rec := core.NewRecord(col)
		rec.Load(values)
		if err := app.Save(rec); err != nil {
			t.Fatalf("save %s: %v", collection, err)
		}
		return rec.Id
	}
	item := add("items", map[string]any{"code": "DR", "name": "Driver", "type": "tool",
		"tracking_mode": "serialized", "active": true})
	unit := add("item_instances", map[string]any{"item": item, "code": "DR-1", "status": "in_service",
		"rfid_epc": "e280aa", "ble_id": "beacon-1", "last_observed_zone": "Yard"})
	kept := add("scheduled_reports", map[string]any{"report_key": "maintenance", "cadence": "daily", "hour": 6})
	gone := add("scheduled_reports", map[string]any{"report_key": "reconciliation", "cadence": "daily", "hour": 6})
	add("notification_templates", map[string]any{"event_type": "digest.reconciliation",
		"name": "Reconciliation digest", "subject": "s", "body": "b"})

	// Twice: the second run finds nothing left to drop.
	for range 2 {
		if err := dropLocationUp(app); err != nil {
			t.Fatalf("dropLocationUp: %v", err)
		}
	}

	rec, err := app.FindRecordById("item_instances", unit)
	if err != nil {
		t.Fatalf("the unit did not survive: %v", err)
	}
	if rec.GetString("code") != "DR-1" || rec.GetString("rfid_epc") != "e280aa" {
		t.Errorf("unit = %s/%s, want DR-1/e280aa", rec.GetString("code"), rec.GetString("rfid_epc"))
	}
	for _, name := range []string{"last_observed_at", "last_observed_zone", "last_observed_gateway",
		"last_observed_lat", "last_observed_lon", "ble_id"} {
		if rec.Collection().Fields.GetByName(name) != nil {
			t.Errorf("item_instances.%s is still there", name)
		}
	}
	if _, err := app.FindRecordById("scheduled_reports", kept); err != nil {
		t.Errorf("the maintenance schedule did not survive: %v", err)
	}
	if _, err := app.FindRecordById("scheduled_reports", gone); err == nil {
		t.Error("the reconciliation schedule is still there")
	}
	if n, err := app.CountRecords("notification_templates", dbx.HashExp{"event_type": "digest.reconciliation"}); err != nil || n != 0 {
		t.Errorf("reconciliation templates = %d (%v), want 0", n, err)
	}
	reports, _ := app.FindCollectionByNameOrId("scheduled_reports")
	for _, v := range reports.Fields.GetByName("report_key").(*core.SelectField).Values {
		if v == "reconciliation" {
			t.Error("report_key still allows reconciliation")
		}
	}
}

// TestRecomputeReconcilesSerializedQty verifies the live reconciliation
// (instances.RecomputeItemQuantity) sets a serialized item's quantity_on_hand
// to its non-retired instance count, leaves quantity-tracked items alone,
// handles zero-instance serialized items, and is idempotent. This is the
// forward-relevant successor to the frozen 1793000000 backfill: post-1794 the
// derived quantity follows the status enum (in_service + maintenance count;
// retired excluded), not the old `active` bool. Instances are seeded without
// the recompute hook registered, so the stored quantity stays drifted until the
// recompute runs.
func TestRecomputeReconcilesSerializedQty(t *testing.T) {
	app := newApp(t)
	runner := core.NewMigrationsRunner(app, core.AppMigrations)
	if _, err := runner.Up(); err != nil {
		t.Fatalf("migrations up: %v", err)
	}

	items, err := app.FindCollectionByNameOrId("items")
	if err != nil {
		t.Fatalf("find items: %v", err)
	}
	insts, err := app.FindCollectionByNameOrId("item_instances")
	if err != nil {
		t.Fatalf("find item_instances: %v", err)
	}

	mkItem := func(code, mode string, qty int) string {
		rec := core.NewRecord(items)
		rec.Set("code", code)
		rec.Set("name", code)
		rec.Set("type", "tool")
		rec.Set("tracking_mode", mode)
		rec.Set("active", true)
		rec.Set("quantity_on_hand", qty)
		if err := app.Save(rec); err != nil {
			t.Fatalf("save item %s: %v", code, err)
		}
		return rec.Id
	}
	mkInst := func(itemID, code string, active bool) {
		rec := core.NewRecord(insts)
		rec.Set("item", itemID)
		rec.Set("code", code)
		// active maps to the post-1794 status enum: true → in_service (counts
		// toward the derived qty), false → retired (excluded).
		status := "in_service"
		if !active {
			status = "retired"
		}
		rec.Set("status", status)
		if err := app.Save(rec); err != nil {
			t.Fatalf("save instance %s: %v", code, err)
		}
	}

	// Serialized with drifted qty: 2 in_service + 1 retired → should become 2.
	serID := mkItem("SER-DRIFT", "serialized", 99)
	mkInst(serID, "SER-DRIFT-1", true)
	mkInst(serID, "SER-DRIFT-2", true)
	mkInst(serID, "SER-DRIFT-3", false)

	// Serialized with no instances → should become 0.
	serEmptyID := mkItem("SER-EMPTY", "serialized", 7)

	// Quantity-tracked item → must be left untouched.
	qtyID := mkItem("QTY-KEEP", "quantity", 50)

	reconcile := func() {
		for _, id := range []string{serID, serEmptyID, qtyID} {
			if err := instances.RecomputeItemQuantity(app, id); err != nil {
				t.Fatalf("recompute %s: %v", id, err)
			}
		}
	}
	reconcile()

	reload := func(id string) int {
		rec, err := app.FindRecordById("items", id)
		if err != nil {
			t.Fatalf("reload %s: %v", id, err)
		}
		return rec.GetInt("quantity_on_hand")
	}
	if got := reload(serID); got != 2 {
		t.Errorf("serialized w/ 2 non-retired: want qty 2, got %d", got)
	}
	if got := reload(serEmptyID); got != 0 {
		t.Errorf("serialized w/ 0 instances: want qty 0, got %d", got)
	}
	if got := reload(qtyID); got != 50 {
		t.Errorf("quantity item: want qty 50 (untouched), got %d", got)
	}

	// Idempotent: a second pass yields the same values.
	reconcile()
	if got := reload(serID); got != 2 {
		t.Errorf("after re-run: want qty 2, got %d", got)
	}
}

// 1808 clears a badge that repeats its worker's own code, and nothing else.
func TestUsersBadgeNotCode(t *testing.T) {
	app := newApp(t)
	if _, err := core.NewMigrationsRunner(app, core.AppMigrations).Up(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	col, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	for code, badge := range map[string]string{"EMP-1": "emp-1", "EMP-2": "CARD-2", "EMP-3": ""} {
		rec := core.NewRecord(col)
		rec.Set("code", code)
		rec.Set("badge", badge)
		rec.Set("name", code)
		rec.Set("email", code+"@example.com")
		rec.Set("role", "worker")
		rec.Set("active", true)
		rec.SetPassword("badge-test-password")
		if err := app.Save(rec); err != nil {
			t.Fatalf("seed %s: %v", code, err)
		}
	}
	if err := usersBadgeNotCodeUp(app); err != nil {
		t.Fatalf("1808: %v", err)
	}
	for code, want := range map[string]string{"EMP-1": "", "EMP-2": "CARD-2", "EMP-3": ""} {
		rec, err := app.FindFirstRecordByFilter("users", "code = {:c}", dbx.Params{"c": code})
		if err != nil {
			t.Fatalf("find %s: %v", code, err)
		}
		if got := rec.GetString("badge"); got != want {
			t.Errorf("%s badge: want %q, got %q", code, want, got)
		}
	}
}
