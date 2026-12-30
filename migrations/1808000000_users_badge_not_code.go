package migrations

import (
	"fmt"
	"log/slog"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// A worker's code no longer scans as their badge (ADR 0013 rule 3). This clears
// a badge that repeats its worker's own code, which workers.Register refuses
// from now on, and logs the workers who are left without one, because they
// cannot check anything out until they get a badge. It runs once, so an admin
// sees the list at the upgrade; Admin > Workers has it after that.
//
// Shared kiosk migration, so the controller and timeclock DBs get it too. The
// controller's catalog keeps the old badge until the next publish, and
// catalog.Watcher ignores one that is the code.

func init() {
	m.Register(usersBadgeNotCodeUp, func(core.App) error { return nil })
}

func usersBadgeNotCodeUp(app core.App) error {
	if _, err := app.DB().NewQuery(
		"UPDATE users SET badge = '' WHERE badge != '' AND lower(badge) = lower(code)").Execute(); err != nil {
		return fmt.Errorf("clear badges that are the worker's code: %w", err)
	}
	recs, err := app.FindRecordsByFilter("users", "badge = '' && active = true", "code", 0, 0)
	if err != nil {
		return fmt.Errorf("find workers with no badge: %w", err)
	}
	if len(recs) == 0 {
		return nil
	}
	codes := make([]string, len(recs))
	for i, r := range recs {
		codes[i] = r.GetString("code")
	}
	slog.Warn("workers.no_badge: a worker's code no longer scans. These workers can't scan at a kiosk until an admin gives them a badge",
		"count", len(codes), "codes", strings.Join(codes, ", "))
	return nil
}
