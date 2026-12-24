package migrations

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// Drops the location/sightings feature's schema: the kiosk is a custody system,
// and where a thing was last seen is not custody. Undoes 1803000000 (the
// last_observed_* columns), 1804000000 (ble_id) and 1805000000 (the
// reconciliation digest). The controller's tables go in
// controller/2001700000_drop_location.go.
//
// The down is a no-op: nothing reads or writes these any more.

func init() {
	m.Register(dropLocationUp, func(core.App) error { return nil })
}

func dropLocationUp(app core.App) error {
	// The rows go before the select value they hold.
	for _, d := range []struct{ collection, field, value string }{
		{"scheduled_reports", "report_key", "reconciliation"},
		{"notification_templates", "event_type", "digest.reconciliation"},
	} {
		recs, err := app.FindRecordsByFilter(d.collection, d.field+" = {:v}", "", 0, 0,
			dbx.Params{"v": d.value})
		if err != nil {
			return fmt.Errorf("find %s %s rows: %w", d.collection, d.value, err)
		}
		for _, rec := range recs {
			if err := app.Delete(rec); err != nil {
				return fmt.Errorf("delete %s %s: %w", d.collection, rec.Id, err)
			}
		}
	}
	if err := removeScheduledReportsKey(app, "reconciliation"); err != nil {
		return err
	}

	col, err := app.FindCollectionByNameOrId("item_instances")
	if err != nil {
		return fmt.Errorf("find item_instances: %w", err)
	}
	removeIndex(col, "idx_item_instances_last_observed_at")
	removeIndex(col, "idx_item_instances_ble_id")
	for _, name := range []string{
		"last_observed_at", "last_observed_zone", "last_observed_gateway",
		"last_observed_lat", "last_observed_lon", "ble_id",
	} {
		col.Fields.RemoveByName(name)
	}
	if err := app.Save(col); err != nil {
		return fmt.Errorf("drop item_instances location fields: %w", err)
	}
	return nil
}
