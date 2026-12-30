// Package workers holds the rules that every binary keeps about a worker's
// record (ADR 0013 in platform-docs): they have a code that never changes, and
// it is not their badge.
package workers

import (
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
)

// BadgeIsCodeMessage is what an admin reads when a badge is refused.
const BadgeIsCodeMessage = "The badge can't be the worker's own code. The code is in every event, so anybody who can read events could copy the card."

// BadgeIsCode reports whether a badge repeats the worker's own code. A code is
// in every event the kiosk publishes, so it must never be what a card scans as.
func BadgeIsCode(badge, code string) bool {
	return badge != "" && strings.EqualFold(badge, code)
}

// Register binds the rules to every write: the admin UI, the CSV import, the
// catalog sync and the PocketBase superuser UI all save a users record.
func Register(app core.App) {
	checkBadge := func(rec *core.Record) error {
		if BadgeIsCode(rec.GetString("badge"), rec.GetString("code")) {
			return router.NewBadRequestError(BadgeIsCodeMessage, nil)
		}
		return nil
	}
	app.OnRecordCreate("users").BindFunc(func(e *core.RecordEvent) error {
		if err := setCode(e.App, e.Record); err != nil {
			return err
		}
		if err := checkBadge(e.Record); err != nil {
			return err
		}
		return e.Next()
	})
	app.OnRecordUpdate("users").BindFunc(func(e *core.RecordEvent) error {
		// The original is blank only on a record that was created in memory and
		// not read back, which the admin UI and the import never save twice.
		old := e.Record.Original().GetString("code")
		if old != "" && old != e.Record.GetString("code") {
			return router.NewBadRequestError(codeFrozenMessage, nil)
		}
		if err := checkBadge(e.Record); err != nil {
			return err
		}
		return e.Next()
	})
}
