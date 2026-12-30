package workers_test

import (
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/stone-age-io/kiosk/internal/workers"
	_ "github.com/stone-age-io/kiosk/migrations"
)

func TestRegister_RefusesTheCodeAsBadge(t *testing.T) {
	t.Setenv("KIOSK_QUIET_BOOTSTRAP", "1")
	app := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir:  t.TempDir(),
		HideStartBanner: true,
	})
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	t.Cleanup(func() { _ = app.ResetBootstrapState() })
	if _, err := core.NewMigrationsRunner(app, core.AppMigrations).Up(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	workers.Register(app)

	col, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	build := func(code, badge string) *core.Record {
		rec := core.NewRecord(col)
		rec.Set("code", code)
		rec.Set("badge", badge)
		rec.Set("name", code)
		rec.Set("email", strings.ToLower(code)+"@example.com")
		rec.Set("role", "worker")
		rec.Set("active", true)
		rec.SetPassword("badge-test-password")
		return rec
	}

	for _, badge := range []string{"EMP-1", "emp-1"} {
		err := app.Save(build("EMP-1", badge))
		if err == nil || !strings.Contains(err.Error(), "own code") {
			t.Errorf("create with badge %q: want a refusal that says why, got %v", badge, err)
		}
	}

	rec := build("EMP-1", "")
	if err := app.Save(rec); err != nil {
		t.Fatalf("a blank badge was refused: %v", err)
	}
	rec.Set("badge", "EMP-1")
	if err := app.Save(rec); err == nil {
		t.Error("an update set the badge to the worker's own code")
	}
	rec.Set("badge", "CARD-1")
	if err := app.Save(rec); err != nil {
		t.Errorf("an ordinary badge was refused: %v", err)
	}
}
