package migrations

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// users.external_id is another system's number for the worker, such as their
// employee number (ADR 0013 rule 2). A worker's code never changes, so a number
// that payroll can change needs its own field. Optional, and unique when set.
//
// Existing workers start with none. Many have their employee number as their
// code, and nothing here can tell which.
//
// Shared kiosk migration, so the controller and timeclock DBs get it too.

const usersExternalIDIndex = "idx_users_external_id"

func init() {
	m.Register(usersExternalIDUp, usersExternalIDDown)
}

func usersExternalIDUp(app core.App) error {
	col, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return fmt.Errorf("find users: %w", err)
	}
	if col.Fields.GetByName("external_id") != nil {
		return nil
	}
	col.Fields.Add(&core.TextField{Name: "external_id"})
	col.AddIndex(usersExternalIDIndex, true, "external_id", "external_id != ''")
	if err := app.Save(col); err != nil {
		return fmt.Errorf("add users.external_id: %w", err)
	}
	return nil
}

func usersExternalIDDown(app core.App) error {
	col, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return nil
	}
	removeIndex(col, usersExternalIDIndex)
	col.Fields.RemoveByName("external_id")
	return app.Save(col)
}
