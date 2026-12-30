// Package workers holds the rule that both binaries keep about a worker's
// record: their code is not their badge.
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

// Register refuses such a badge on every write: the admin UI, the CSV import
// and the PocketBase superuser UI all save a users record.
func Register(app core.App) {
	check := func(e *core.RecordEvent) error {
		if BadgeIsCode(e.Record.GetString("badge"), e.Record.GetString("code")) {
			return router.NewBadRequestError(BadgeIsCodeMessage, nil)
		}
		return e.Next()
	}
	app.OnRecordCreate("users").BindFunc(check)
	app.OnRecordUpdate("users").BindFunc(check)
}
