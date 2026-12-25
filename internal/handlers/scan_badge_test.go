package handlers

import (
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func seedBadgeWorker(t *testing.T, app *pocketbase.PocketBase, code, badge string) *core.Record {
	t.Helper()
	rec, err := badgeWorker(app, code, badge)
	if err != nil {
		t.Fatalf("seed worker %s: %v", code, err)
	}
	return rec
}

func badgeWorker(app *pocketbase.PocketBase, code, badge string) (*core.Record, error) {
	col, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return nil, err
	}
	rec := core.NewRecord(col)
	rec.Set("code", code)
	rec.Set("badge", badge)
	rec.Set("name", code)
	rec.Set("email", code+"@example.com")
	rec.Set("role", "worker")
	rec.Set("active", true)
	rec.SetPassword("badge-test-password")
	return rec, app.Save(rec)
}

func TestScanUserByBadge(t *testing.T) {
	app := setupAppInternal(t)
	h := &Handlers{App: app}

	alice := seedBadgeWorker(t, app, "EMP-1", "")
	seedBadgeWorker(t, app, "EMP-2", "CARD-2")
	assertScan := func(value, wantCode string) {
		t.Helper()
		u, err := h.scanUserByBadge(value)
		if err != nil {
			t.Fatalf("scan %q: %v", value, err)
		}
		got := ""
		if u != nil {
			got = u.Code
		}
		if got != wantCode {
			t.Errorf("scan %q: want worker %q, got %q", value, wantCode, got)
		}
	}

	assertScan("EMP-1", "EMP-1")  // no badge set: the code scans
	assertScan("CARD-2", "EMP-2") // a badge resolves to its worker's code
	assertScan("EMP-2", "")       // a set badge retires the code
	assertScan("", "")            // blank must not match a badge-less worker
	assertScan("NOPE", "")

	// Alice loses the card printed with her code and gets a new one.
	alice.Set("badge", "CARD-1")
	if err := app.Save(alice); err != nil {
		t.Fatalf("replace card: %v", err)
	}
	assertScan("CARD-1", "EMP-1")
	assertScan("EMP-1", "")

	// Then loses that one too.
	alice.Set("badge", "CARD-1B")
	if err := app.Save(alice); err != nil {
		t.Fatalf("replace card again: %v", err)
	}
	assertScan("CARD-1B", "EMP-1")
	assertScan("CARD-1", "")

	// A badge wins over another worker's code of the same value.
	seedBadgeWorker(t, app, "EMP-3", "")
	seedBadgeWorker(t, app, "EMP-4", "EMP-3")
	assertScan("EMP-3", "EMP-4")
}

func TestUserBadge_UniqueWhenSet(t *testing.T) {
	app := setupAppInternal(t)
	seedBadgeWorker(t, app, "EMP-1", "")
	seedBadgeWorker(t, app, "EMP-2", "") // two blanks are fine
	seedBadgeWorker(t, app, "EMP-3", "CARD-1")
	if _, err := badgeWorker(app, "EMP-4", "CARD-1"); err == nil {
		t.Error("two workers were given the same badge")
	}
}
