package migrations

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// A worker's email is optional: contractors, hourly staff and shared cards often
// have none, and a worker signs in with a badge. PocketBase's own unique index
// on email already leaves blanks out.
//
// Shared kiosk migration, so the controller and timeclock DBs get it too.
func init() {
	m.Register(
		func(app core.App) error { return setUsersEmailRequired(app, false) },
		func(app core.App) error { return setUsersEmailRequired(app, true) },
	)
}

func setUsersEmailRequired(app core.App, required bool) error {
	col, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return fmt.Errorf("find users: %w", err)
	}
	email, ok := col.Fields.GetByName(core.FieldNameEmail).(*core.EmailField)
	if !ok {
		return fmt.Errorf("users.email is not an email field")
	}
	email.Required = required
	return app.Save(col)
}
