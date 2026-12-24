package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// Added "reconciliation" to scheduled_reports.report_key and seeded the
// digest.reconciliation template. The feature is gone and
// 1806000000_drop_location.go undoes both, so this no longer seeds the
// template: its text came from compiled-in defaults that no longer exist.

func init() {
	m.Register(
		func(app core.App) error { return extendScheduledReportsKey(app, "reconciliation") },
		func(app core.App) error { return removeScheduledReportsKey(app, "reconciliation") },
	)
}
