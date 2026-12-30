package migrations

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// Adds users.badge: the value on the card the worker carries now, for when it
// is not their `code`. `code` is the worker's identity (ledger, KV keys,
// events), so it cannot follow a card that is lost and replaced; this can.
//
// Blank first meant "scan the code", so there is no backfill. Since 1808000000
// the code never scans, and a blank badge means the worker can't scan. Unique
// when set. handlers.scanUserByBadge holds the matching rule.
//
// Shared kiosk migration, so the controller and timeclock DBs get it too; the
// controller sends it to managed kiosks in catalog.UserPayload.

func init() {
	m.Register(usersBadgeUp, usersBadgeDown)
}

const usersBadgeIndex = "idx_users_badge"

func usersBadgeUp(app core.App) error {
	col, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return fmt.Errorf("find users: %w", err)
	}
	if col.Fields.GetByName("badge") != nil {
		return nil
	}
	col.Fields.Add(&core.TextField{Name: "badge"})
	col.AddIndex(usersBadgeIndex, true, "badge", "badge != ''")
	if err := app.Save(col); err != nil {
		return fmt.Errorf("add users.badge: %w", err)
	}
	return nil
}

func usersBadgeDown(app core.App) error {
	col, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return nil
	}
	if col.Fields.GetByName("badge") == nil {
		return nil
	}
	removeIndex(col, usersBadgeIndex)
	col.Fields.RemoveByName("badge")
	if err := app.Save(col); err != nil {
		return fmt.Errorf("drop users.badge: %w", err)
	}
	return nil
}
