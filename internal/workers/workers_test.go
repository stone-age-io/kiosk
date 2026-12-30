package workers_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/stone-age-io/kiosk/internal/workers"
	_ "github.com/stone-age-io/kiosk/migrations"
)

// setup returns an app with the rules bound, and a builder for worker records.
func setup(t *testing.T) (core.App, func(code, badge string) *core.Record) {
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
	if _, err := core.NewMigrationsRunner(app, core.AppMigrations).Up(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	workers.Register(app)

	col, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	return app, func(code, badge string) *core.Record {
		n++
		rec := core.NewRecord(col)
		rec.Set("code", code)
		rec.Set("badge", badge)
		rec.Set("name", code)
		rec.Set("email", fmt.Sprintf("w%d@example.com", n))
		rec.Set("role", "worker")
		rec.Set("active", true)
		rec.SetPassword("badge-test-password")
		return rec
	}
}

func TestRegister_GeneratesABlankCode(t *testing.T) {
	app, build := setup(t)
	rec := build(" ", "")
	if err := app.Save(rec); err != nil {
		t.Fatalf("create with a blank code: %v", err)
	}
	if got := rec.GetString("code"); !regexp.MustCompile(`^[A-Z0-9]{3}-[A-Z0-9]{3}$`).MatchString(got) {
		t.Errorf("generated code = %q, want XXX-XXX", got)
	}
}

func TestRegister_ChecksATypedCode(t *testing.T) {
	app, build := setup(t)
	rec := build(" EMP-1 ", "")
	if err := app.Save(rec); err != nil {
		t.Fatalf("create: %v", err)
	}
	if got := rec.GetString("code"); got != "EMP-1" {
		t.Errorf("code = %q, want it trimmed and otherwise as typed", got)
	}
	for _, tc := range []struct{ code, why string }{
		{"emp-1", "already has the code"},
		{"EMP 2", "letters, digits"},
		{"EMP.2", "letters, digits"},
	} {
		if err := app.Save(build(tc.code, "")); err == nil || !strings.Contains(err.Error(), tc.why) {
			t.Errorf("create with code %q: want a refusal with %q, got %v", tc.code, tc.why, err)
		}
	}
}

func TestRegister_ACodeNeverChanges(t *testing.T) {
	app, build := setup(t)
	created := build("EMP-1", "")
	if err := app.Save(created); err != nil {
		t.Fatalf("create: %v", err)
	}
	for _, code := range []string{"EMP-2", "emp-1", ""} {
		rec, err := app.FindRecordById("users", created.Id)
		if err != nil {
			t.Fatal(err)
		}
		rec.Set("code", code)
		if err := app.Save(rec); err == nil || !strings.Contains(err.Error(), "can't change") {
			t.Errorf("change the code to %q: want a refusal, got %v", code, err)
		}
	}
	// The record that was just created counts too, and other edits go through.
	created.Set("name", "Sam")
	created.Set("external_id", "4042")
	if err := app.Save(created); err != nil {
		t.Errorf("an ordinary edit was refused: %v", err)
	}
	other := build("EMP-2", "")
	other.Set("external_id", "4042")
	if err := app.Save(other); err == nil {
		t.Error("two workers got one external_id")
	}
}

func TestRegister_RefusesTheCodeAsBadge(t *testing.T) {
	app, build := setup(t)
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
