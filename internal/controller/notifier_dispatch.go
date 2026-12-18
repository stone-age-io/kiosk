package controller

import (
	"log/slog"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/stone-age-io/kiosk/internal/notifications"
)

// Notification dispatch handlers for the aggregator's consume loop. Kept in
// their own file so the projection-heavy consumer.go stays focused on
// ledger work.
//
// Both event subjects carry a JSON-serialized notifications.* context that
// the kiosk built locally and published over JetStream. The controller's
// only job is template lookup + render + SMTP, against its own admin-edited
// rows — the kiosk side already gathered the data because it would have
// rendered locally in standalone mode.
//
// Dedup uses the existing notification_dedupe (event_type, ref, day) table:
//   - Receipts: ref = transaction_id. Day-scoped dedup means a redelivery
//     more than 24h after the first send could resend; in practice
//     JetStream redelivers within seconds of an unack'd message and we
//     treat that edge case as acceptable.
//   - Low-stock: ref = item_id. Day-scoped is the SEMANTIC dedup model for
//     this event — "tell me once per day per item it's low" — not just an
//     idempotency guard.

// handleReceiptTransaction renders + sends a transaction receipt against
// the controller's notification_templates row for receipt.transaction.
// Acks unconditionally: the dedupe row inside SendIfFirst owns retry
// suppression, and rendering/SMTP failures are captured in the send log
// for operator triage rather than driving JetStream redelivery.
func (a *Aggregator) handleReceiptTransaction(msg jetstream.Msg) {
	var ctx notifications.ReceiptContext
	if err := unmarshalMsg(msg, &ctx); err != nil {
		slog.Warn("controller.notifier.receipt_bad_payload",
			"subject", msg.Subject(), "error", err)
		_ = msg.Term()
		return
	}
	if ctx.Transaction.ID == "" || ctx.Kiosk.Code == "" {
		slog.Warn("controller.notifier.receipt_missing_fields",
			"subject", msg.Subject(),
			"transaction_id", ctx.Transaction.ID,
			"kiosk_code", ctx.Kiosk.Code)
		_ = msg.Term()
		return
	}
	if a.notifier == nil {
		// Stream is draining without an active notifier (test env or
		// misconfigured deploy). Ack so the message doesn't redeliver
		// forever; admins see the missing email in their inbox, not
		// JetStream backlog.
		_ = msg.Ack()
		return
	}
	if err := fillReceiptUser(a.app, &ctx); err != nil {
		// Nothing is sent yet, so a redelivery is safe.
		slog.Warn("controller.notifier.receipt_user_lookup",
			"user_code", ctx.User.Code, "error", err)
		_ = msg.Nak()
		return
	}
	a.notifier.SendIfFirst(notifications.EventTypeReceiptTransaction, ctx.Transaction.ID, ctx)
	_ = msg.Ack()
}

// fillReceiptUser gives the receipt the worker's name and email from the
// controller's own users, found by code. The kiosk publishes the worker by
// id and code only (ADR 0010 rule 7 in platform-docs). A code the controller
// does not know keeps what the event carried, which from an older kiosk is
// the name and email, and otherwise nothing: the receipt then goes to its
// other recipients only, and with none the send log records it as skipped.
func fillReceiptUser(app core.App, ctx *notifications.ReceiptContext) error {
	if ctx.User.Code == "" {
		return nil
	}
	user, err := findUserByCodeOnApp(app, ctx.User.Code)
	if err != nil || user == nil {
		return err
	}
	ctx.User.Name = user.GetString("name")
	ctx.User.Email = user.GetString("email")
	return nil
}

// handleLowStockAlert renders + sends a low-stock alert. The kiosk owns
// the threshold-crossing detection and only publishes on an actual cross,
// so the controller's job is purely render + send + log.
func (a *Aggregator) handleLowStockAlert(msg jetstream.Msg) {
	var ctx notifications.LowStockContext
	if err := unmarshalMsg(msg, &ctx); err != nil {
		slog.Warn("controller.notifier.lowstock_bad_payload",
			"subject", msg.Subject(), "error", err)
		_ = msg.Term()
		return
	}
	if ctx.Item.ID == "" || ctx.Kiosk.Code == "" {
		slog.Warn("controller.notifier.lowstock_missing_fields",
			"subject", msg.Subject(),
			"item_id", ctx.Item.ID,
			"kiosk_code", ctx.Kiosk.Code)
		_ = msg.Term()
		return
	}
	if a.notifier == nil {
		_ = msg.Ack()
		return
	}
	a.notifier.SendIfFirst(notifications.EventTypeLowStock, ctx.Item.ID, ctx)
	_ = msg.Ack()
}

// handleMaintenanceAlert renders + sends a maintenance alert. The kiosk
// batches one context per transaction (every serialized unit a return routed
// into maintenance) and only publishes when at least one unit entered
// maintenance, so the controller's job is purely render + send + log. Dedup
// keys on Ref (the transaction id) so a redelivery collapses to one email.
func (a *Aggregator) handleMaintenanceAlert(msg jetstream.Msg) {
	var ctx notifications.MaintenanceContext
	if err := unmarshalMsg(msg, &ctx); err != nil {
		slog.Warn("controller.notifier.maintenance_bad_payload",
			"subject", msg.Subject(), "error", err)
		_ = msg.Term()
		return
	}
	if ctx.Ref == "" || ctx.Kiosk.Code == "" || len(ctx.Units) == 0 {
		slog.Warn("controller.notifier.maintenance_missing_fields",
			"subject", msg.Subject(),
			"ref", ctx.Ref,
			"kiosk_code", ctx.Kiosk.Code,
			"units", len(ctx.Units))
		_ = msg.Term()
		return
	}
	if a.notifier == nil {
		_ = msg.Ack()
		return
	}
	a.notifier.SendIfFirst(notifications.EventTypeMaintenanceEntered, ctx.Ref, ctx)
	_ = msg.Ack()
}
