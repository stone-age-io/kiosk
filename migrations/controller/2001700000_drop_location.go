package controllermigrations

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// Drops instance_location (2001400000) and instance_epc_index (2001500000,
// 2001600000), the controller's half of the location/sightings feature. See
// ../1806000000_drop_location.go. The down is a no-op: nothing reads or writes
// them any more.

func init() {
	m.Register(dropLocationUp, func(core.App) error { return nil })
}

func dropLocationUp(app core.App) error {
	for _, name := range []string{instanceLocationCollection, instanceEPCIndexCollection} {
		col, err := app.FindCollectionByNameOrId(name)
		if err != nil {
			continue // already gone
		}
		if err := app.Delete(col); err != nil {
			return fmt.Errorf("delete %s: %w", name, err)
		}
	}
	return nil
}
