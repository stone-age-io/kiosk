package commit_test

import (
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/stone-age-io/kiosk/internal/cart"
	"github.com/stone-age-io/kiosk/internal/commit"
	"github.com/stone-age-io/kiosk/internal/events"
)

// lifecycleEvent returns the single instance.lifecycle payload in pub.
func lifecycleEvent(t *testing.T, pub *captured) map[string]any {
	t.Helper()
	var found map[string]any
	for _, e := range pub.events {
		if strings.HasSuffix(e.Subject, ".instance.lifecycle") {
			if found != nil {
				t.Fatalf("more than one instance.lifecycle event: %v", pub.subjects())
			}
			found, _ = e.Payload.(map[string]any)
		}
	}
	if found == nil {
		t.Fatalf("no instance.lifecycle event in %v", pub.subjects())
	}
	return found
}

// The controller keeps instance_epc_index current from instance.lifecycle and
// skips an empty rfid_epc, so every status transition must carry the unit's
// tag — including the two commit-package paths: a return routed to
// maintenance, and a lost/damaged admin close that retires the unit.

func TestCommit_MaintenanceOnReturn_EventCarriesEPC(t *testing.T) {
	app := setupApp(t)
	s := seedFixtures(t, app)
	setInstanceEPC(t, app, s.ToolSerialInstanceID, "e2000000000000000000aaaa")
	_, _ = seedSerializedOpenCheckout(t, app, s)

	pub := &captured{}
	c := newCart(s.UserID, &cart.Line{
		ItemID: s.ToolSerialID, ItemCode: "DR-042-A", ItemName: "Impact Driver",
		ItemType: "tool", TrackingMode: "serialized", Serial: "SN-A",
		ItemInstanceID: s.ToolSerialInstanceID, ItemInstanceCode: "DR-042-A",
		Action: "return", Qty: 1, RequestMaintenance: true,
	})
	if _, err := commit.Commit(app, c, testIdentity, commit.DefaultPolicy(), pub.publish); err != nil {
		t.Fatalf("commit return: %v", err)
	}
	ev := lifecycleEvent(t, pub)
	if got := ev["rfid_epc"]; got != "e2000000000000000000aaaa" {
		t.Errorf("rfid_epc = %v, want the unit's tag", got)
	}
}

func TestAdminClose_Retire_EventCarriesEPCAndCode(t *testing.T) {
	app := setupApp(t)
	s := seedFixtures(t, app)
	setItemQty(t, app, s.ToolSerialID, 2)
	setInstanceEPC(t, app, s.ToolSerialInstanceID, "e2000000000000000000bbbb")
	adminID := ensureAdmin(t, app, "epc-retire@test.local")
	openID, _ := seedSerializedOpenCheckout(t, app, s)

	pub := &captured{}
	if _, err := commit.AdminClose(app, commit.AdminCloseInput{
		OpenCheckoutID: openID,
		ActorID:        adminID,
		Source:         events.SourceLocal,
		Reason:         "lost",
		Identity:       testIdentity,
	}, pub.publish); err != nil {
		t.Fatalf("AdminClose: %v", err)
	}
	ev := lifecycleEvent(t, pub)
	if got := ev["rfid_epc"]; got != "e2000000000000000000bbbb" {
		t.Errorf("rfid_epc = %v, want the unit's tag", got)
	}
	if got := ev["instance_code"]; got != "DR-042-A" {
		t.Errorf("instance_code = %v, want DR-042-A", got)
	}
}

func setInstanceEPC(t *testing.T, app core.App, instanceID, epc string) {
	t.Helper()
	rec, err := app.FindRecordById("item_instances", instanceID)
	if err != nil {
		t.Fatalf("find instance: %v", err)
	}
	rec.Set("rfid_epc", epc)
	if err := app.Save(rec); err != nil {
		t.Fatalf("set rfid_epc: %v", err)
	}
}
