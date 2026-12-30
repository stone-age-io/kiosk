# Changelog

All notable changes to the kiosk are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The kiosk is before
1.0, so a change to any surface can land in any release; each entry says when
one did. Run the same version on every kiosk node and the controller.

History before this file is in `git log`.

## [Unreleased]

## [0.9.0] - 2026-12-30

Upgrade the kiosk nodes and the controller together. A node still on 0.8.0 refuses a
worker without an email when the controller sends one.

### Changed

- **A worker's email is optional**, in the form and in the CSV import. Contractors and
  shared cards often have none, and access-control exports them without one. A worker
  without an email gets no receipt or timesheet by email, and can't sign in at the
  timeclock with a password or SSO. Their badge works as before.
- **A new worker in a CSV needs a `code`, an `external_id` or an `email`**
  (`MISSING_ID`, in place of `MISSING_EMAIL`), so that the next import finds them.

## [0.8.0] - 2026-12-29

**Breaking:** a worker's code no longer scans as their badge. Workers with no
badge cannot check anything out until you give them one, so do that first.

**Breaking:** events no longer carry `user_id` or `item_id`. Use `user_code` and
`item_code`, which were always there. Check your rules, dashboards and
webhook receivers before you upgrade.

### Changed

- **Only a badge scans.** A worker with no `badge` used to scan their `code`.
  The code is in every event the kiosk publishes, so anybody who could read the
  events could copy the card. Before you upgrade, set **Badge** for every worker
  whose card carries their code: scan the card into the field, or import a
  `badge` column. A card printed with the code itself needs replacing.
- **A badge can't be the worker's own code**, in any letter case. The worker
  form and the CSV import refuse it. The upgrade clears a badge that is one.
- **A worker's code never changes.** The kiosk refuses a change from the form and
  the record API, because the ledger and stored events use the code. A new code
  can hold letters, digits, `-` and `_`, and two codes can't differ only in case. A
  worker who already has a code keeps it as it is, but a new kiosk node does not
  accept one that breaks these rules.
- **Events and command replies name people and items by code only.** `user_id`
  and `item_id` are gone from both. A unit's `instance_id` and
  `item_instance_id` stay, because the controller pairs a return with its
  checkout by them. The cart in the `read.trigger` reply and the rows of
  `checkout.snapshot` keep their record ids.
- **A unit's code never changes either.** The Items page and the record API
  refuse it, and the `instance.edit` command ignores a `code` field. If a code
  is wrong, retire the unit and add a new one.
- **A workers import finds a person by code, `external_id` or email**, whichever
  comes first and is filled in. A row whose values belong to two people is an
  error.

### Added

- **A worker's code is generated when you leave it blank**, as `XXX-XXX`, in the
  form and in the CSV import.
- **External ID for workers**, for an employee number that can change. It is in
  the form, the import, the catalog and the timeclock CSV. In the timeclock CSV
  it is the last column, so an import that reads by position still works.
- **Export CSV on the Workers page**, `GET /api/kiosk/users.csv`: the active
  workers with `code`, `external_id`, `name` and `email`. It is the file that
  another application imports, so each person keeps one code in both. It has no
  badge.
- **The upgrade lists active workers with no badge** in the log, once, as
  `workers.no_badge`. After that, the Workers page shows who has none, and
  **No badge** filters to them.

The demo's workers now have badges, the same cards as in the access-control
demo. Run `demo-seed` again to give them to an existing demo.

## [0.7.0] - 2026-12-27

### Added

- **The controller makes its stream and buckets on Synadia Cloud**, and
  on any account that refuses a stream without a maximum size. There, a new one
  gets 256 MiB (stream) or 64 MiB (bucket), and one that exists keeps the size it
  has. Everywhere else nothing changes.

## [0.6.1] - 2026-12-25

### Changed

- **A CSV import leaves a field alone when the file has no column for it.** It
  used to reset the field: a workers file with only codes, names and emails made
  every inactive worker in it active again, turned foremen into workers and took
  people out of their groups. Items and groups had the same problem, and an
  items file without `tracking_mode` made serialized items quantity-tracked. An
  empty cell in a column the file does have still clears or resets the field.

### Fixed

- **The CSV imports read files saved from Excel.** "CSV UTF-8" was refused with
  "CSV must have a 'code' column", and accented names in a plain "CSV" were
  damaged. Both now work, for items, workers and groups, and in the
  controller's `seed-catalog`.

## [0.6.0] - 2026-12-24

### Added

- **A worker's badge can differ from their code.** Workers have an optional
  `badge`: what their current card scans as. To replace a lost card, put the
  new value there. The worker keeps their code and history, and the old card
  stops working. Workers without a badge scan their code, as before. It is on
  the worker form, in the CSV import and its template, and in the
  controller's catalog. Upgrade every kiosk node with the controller: an older
  node ignores `badge` and still accepts the code.

## [0.5.0] - 2026-12-24

**Breaking:** the kiosk no longer tracks where a thing was last seen. It is a
custody system: who has what. Upgrade the controller and every kiosk node
together. The upgrade deletes the data listed under Removed.

### Removed

- **Asset location (sightings).** No gateway ingest, no BLE id, no "last seen"
  zone or GPS position, no Locations or Reconciliation page. RFID checkout is
  unchanged: `counter_scan`, `enclosure_diff` and `evt.scan.rfid.observed`
  work as before.
- **On the wire:** the `kiosk.{code}.sighting.raw` subject, the `seen` family
  of `KIOSK_STATE`, and the `last_observed_*` fields of the
  `instance.snapshot` reply. Old `seen.*` keys stay in an existing bucket, and
  nothing reads them.
- **Routes:** `/api/kiosk/reconciliation`, `/api/kiosk/locations` and their
  `/api/controller/*` counterparts.
- **Config:** the `location:` block and `rfid.readers.{reader_id}.zone`. A file
  that still has them loads, and they do nothing.
- **Data:** `item_instances.ble_id` and `last_observed_*`, the controller's
  `instance_location` and `instance_epc_index` collections, the
  `digest.reconciliation` template, and every scheduled report of that type.
- **In `contract/`:** the `sighting.raw` grants of the `kiosk-node` and
  `kiosk-controller` roles, and the `subscribe_kiosk_sighting` operation.
- **Leaflet and MapLibre** are gone from the UI bundle.

## [0.4.1] - 2026-12-23

PocketBase v0.43.3. Nothing to change in a deployment's config.

### Security

- **PocketBase v0.43.3** (from v0.41.1). v0.43.2 fixes a security issue in how
  it handles files. The kiosk has no file fields, so this is a precaution.
  Nothing changes in config.

## [0.4.0] - 2026-12-19

**Breaking** for an organization that already runs the controller, which
recreates its Thing under the renamed `kiosk-server` type. Nodes, terminals
and the wire are unchanged.

### Changed

- **Built on kit v0.3.0** (from v0.2.0). Nothing changes in behaviour or
  config.
- **The controller's Thing Type is `kiosk-server`**, with the platform's
  default prefix, instead of `kiosk-controller` with `app.kiosk.{thing}`
  (ADR 0011 rule 2 in platform-docs). The binary and the `kiosk-controller`
  NATS role keep their names, and nothing on the wire changes: the controller
  publishes nothing under its own prefix. A Thing's type can't change, so an
  organization that runs the controller recreates its Thing with the same code
  under the new type, gives it a NATS user, and deletes the old type
  (`contract/README.md`).

### Fixed

- **The docs say what several terminals on one node cost.** A node that drives
  several touchscreens binds beyond `127.0.0.1`, and its checkout and punch
  routes are anonymous, so the LAN its terminals share is its trust boundary:
  anything on it can check out, return or punch as any user code. The README,
  `server.bind` and Operations said only "keep localhost".

## [0.3.0] - 2026-12-18

**Breaking:** the punch time is `punched_at` everywhere it leaves the
process. ADR 0008 rule 3 in platform-docs, as amended 2026-12-10, bans the
generic `occurred_at` from every NATS payload: a time is `ts` or it has a
domain name, as `completed_at` and `recorded_at` already do. Events also name
a person by id and code only (ADR 0010 in platform-docs). Upgrade the
controller and every kiosk node together.

### Breaking

| Where | Before | After |
|---|---|---|
| `timeclock.punch` command, and its reply | `occurred_at` | `punched_at` |
| `KIOSK_STATE` `punch.{user_code}` value | `occurred_at` | `punched_at` |
| `POST /api/kiosk/timeclock/admin-punch` and the controller's `timeclock/punch` body | `occurred_at` | `punched_at` |
| Punch responses and `GET /api/kiosk/timeclock/history` rows | `occurred_at` | `punched_at` |
| `reports/timeclock.csv`, first column | `occurred_at` | `punched_at` |

- `evt.timeclock.punch` is unchanged: its punch time was already `ts`.
- The `time_punches` column keeps its name, `occurred_at`, so there is no
  migration.
- **Upgrade the controller and every kiosk node together,** as for the 0.2.0
  subject change. A `punch.*` value written before the upgrade has no
  `punched_at`, so the controller replaces it with the next punch it projects,
  whatever that punch's time. To rewrite every worker's state at once, ask
  each kiosk node to publish its punches again after the upgrade:
  `POST /api/controller/kiosks/{code}/timeclock/republish` on the controller,
  or `POST /api/kiosk/timeclock/republish` on the node. Until then, a node's
  clocked-in checks use its own ledger, because the replica holds no time:
  a worker who clocked in at another kiosk looks clocked out at this one.
- **Payroll imports** that read the CSV header by name need `punched_at`.

### Changed

- **Events name a person by id and code only** (ADR 0010 rule 7 in
  platform-docs). `evt.transaction.complete` and `evt.timeclock.punch` no
  longer carry `user_name`; `user_id` and `user_code` stay. A rule or
  dashboard that showed `user_name` looks the name up by `user_code`.
- **The managed-mode receipt carries no name or email.**
  `evt.receipt.transaction` names the worker by `ID` and `Code`, and the
  controller fills in `Name` and `Email` from its own users. Upgrade the
  controller first or with the nodes: an older controller sends a new node's
  receipt with no worker name and no worker address.
- **A history service may read `KIOSK_EVENTS`** with
  `DROP_FIELDS=cred,note,notes,reason`, so it keeps no text people write
  ([Wire Protocol](docs/protocol.md#5-streams-and-kv-buckets)).

### Removed

- **`session.cart_grace_period`.** It was parsed and defaulted but never read;
  the success screen after a commit has always been the SPA's fixed 8 s. A
  config that still sets it keeps loading: the key is ignored.

### Fixed

- **Low stock subtracts units in maintenance.** The Low Stock tab, its CSV and
  the controller's fleet report now compute a tool's available as on hand −
  maintenance − out, as the Items view always did. A serialized SKU with units
  at the bench no longer hides from the report. The low-stock CSV gains a
  `maintenance` column, after `out`.
- **Every instance lifecycle event carries the unit's tag.** The
  `to_maintenance` from a cart return and the `retire` from a lost or damaged
  admin close sent an empty `rfid_epc` (and the retire no `instance_code`), so
  the controller's `instance_epc_index` missed those transitions.
- **The controller keeps why an admin close happened.** Its projected
  `admin_close` line now carries the event's `closure_reason` and `notes`, and
  `closed_by_admin` for a close made from the controller.
- **The demo configs find the logo.** A relative `branding.logo_path`
  resolves against the config file's directory, so `demo/*.yaml` now point at
  `../branding/logo.svg`; `/branding/logo` returned 404 before.
- **The docs match the code again**, after a full audit of README, CLAUDE.md
  and `docs/`.

## [0.2.0] - 2026-11-22

**Breaking:** the six KV buckets are two, `KIOSK_CATALOG` and `KIOSK_STATE`,
with key families inside, and the NATS roles are trimmed; apply the contract
again. The platform can also keep each binary's NATS creds file current (ADR
0009 in platform-docs).

### Breaking

**Six KV buckets became two, with key families inside**, as accessd keeps
`ACC_POLICY`. Nothing is in production, so there is no compatibility window.

| Before | After |
|---|---|
| `catalog_items`, key `{kiosk}.{item}` | `KIOSK_CATALOG`, key `items.{kiosk}.{item}` |
| `catalog_users`, key `{user}` | `KIOSK_CATALOG`, key `users.{user}` |
| `catalog_groups`, key `{group}` | `KIOSK_CATALOG`, key `groups.{group}` |
| `punch_state`, key `{user}` | `KIOSK_STATE`, key `punch.{user}` |
| `open_checkouts_state`, key `{user}` | `KIOSK_STATE`, key `open.{user}` |
| `last_observed_state`, key `{kiosk}.{instance}` | `KIOSK_STATE`, key `seen.{kiosk}.{instance}` |

- **Why.** Each bucket is a block of NATS grants. The `kiosk-controller`
  role made a 4,745-byte user JWT, over nats-server's default
  `max_control_line` of 4,096, so the server refused the controller's
  connect. It is now 1,886 bytes.
- **The roles are trimmed** to what each binary does with a KV bucket: the
  controller 76 entries to 28, a node 45 to 21, a timeclock 36 to 18. A
  bucket the controller only writes and reads no longer gets a durable
  consumer's grants. A timeclock can now also read the advisory `seen`
  family, since a reader's grants cover a whole bucket. Apply the contract
  again: `stone apply --template contract/`. A running process gets the new
  grants on its next connect.
- **`controller.catalog_bucket`** (`KIOSK_CONTROLLER_CATALOG_BUCKET`,
  default `KIOSK_CATALOG`) replaces `catalog_items_bucket`,
  `catalog_users_bucket` and `catalog_groups_bucket`. The old keys are
  ignored.
- **The catalog integrity report's `bucket` field** names the family, such as
  `KIOSK_CATALOG.items`.
- **Upgrading.** Run a catalog reconcile once
  (`POST /api/kiosk/catalog/reconcile`, which pushes every key into
  `KIOSK_CATALOG`). The state families fill as the controller projects new
  events; its durable consumer does not replay old ones, so a worker's
  clocked-in and open-checkout state reappears at their next punch or
  checkout. Both are advisory and fail open meanwhile. Remove the old buckets
  with `nats kv rm`.

### Added

- **The platform keeps the NATS creds file current** (ADR 0009 in
  platform-docs). Set `platform.url` and `platform.identity`, and a kiosk
  node, a timeclock terminal or the controller signs in as its own Thing with
  the kit's `credskeeper`, writes `nats.credentials_file`, and rewrites it
  after a Regenerate or a Revoke. The connection moves to the new file
  without a restart. The password is for the first start only
  (`KIOSK_PLATFORM_PASSWORD`). `/api/ready` gains `credentials` and
  `platform`. Only `serve` runs it. Without `platform.url` nothing changes.
- **The platform's credentials are refused inside the PocketBase data
  directory**, which PocketBase backups archive. A first start waits up to 30s
  for the first creds file; then a node or a timeclock serves without NATS
  until a restart, and the controller exits.

### Changed

- **Built on kit v0.2.0.**

### Added

- **The Northwind demo runs itself.** `demo/rules/` holds rule-router rules that
  drive the three kiosks (start a cart, scan, confirm) and punch workers in and
  out, with configs for every node in `demo/`. The kiosk decides each action.
  `demo/rules/README.md` is the runbook. This is demo tooling.
- **A mock RFID reader** for the demo: a reader with `tag_file` reports the
  EPCs the file lists, so taking a tool out of a cabinet is deleting a line.
  It runs the real `enclosure_diff` flow. It needs `rfid.allow_mock: true`;
  without it a `tag_file` is a config error. `demo/tags/` holds the cabinets'
  files, generated from the demo fixture.

## [0.1.1] - 2026-11-22

Release binaries. Nothing else changed since v0.1.0.

### Added

- **Release binaries.** A `v*` tag now publishes `kiosk-app`,
  `kiosk-controller` and `kiosk-timeclock` for Linux, macOS and Windows, with
  the release body taken from this file. The controller's archive carries
  `contract/`.

## [0.1.0] - 2026-11-22

First tagged release, and the first from `stone-age-io/kiosk`. The sections
below are what changed as the kiosk moved onto the ecosystem's conventions;
earlier history is in `git log`. There are no release binaries yet: build
from the tag (`npm run build --prefix ui`, then `go build ./cmd/...`).

### Breaking

The repository moved from `skeeeon/kiosk` to
[`stone-age-io/kiosk`](https://github.com/stone-age-io/kiosk), and the Go module
path is now `github.com/stone-age-io/kiosk`. GitHub redirects the old URL.

The NATS contract follows ADR 0008 in platform-docs, the ecosystem's grammar
`{app}.{scope}.{channel}.{rest}`. The scope (the node's code) is unchanged;
the channels take the shared names. Upgrade every kiosk node, the controller,
and anything else on `kiosk.>` (rule-router rules, NATS permissions) together.

| | Before | After |
|---|---|---|
| Events | `kiosk.{code}.event.…` | `kiosk.{code}.evt.…` |
| Commands | `kiosk.{code}.command.{name}` | `kiosk.{code}.cmd.{name}` |
| `KIOSK_EVENTS` subjects | `kiosk.*.event.>` | `kiosk.*.evt.>` |
| Punch time on `evt.timeclock.punch` | `occurred_at` | `ts` |
| Heartbeat, sightings | `kiosk.{code}.heartbeat`, `kiosk.{code}.sighting.raw` | unchanged |

- **Every event carries `ts`**, an RFC 3339 UTC time for when the thing
  happened. The domain fields (`completed_at`, `recorded_at`, …) stay.
- **The stream and the controller's consumers update in place.** They are
  created with CreateOrUpdate, and nats-server accepts a subject change on a
  stream that holds messages, so the controller moves them at startup. An
  event still unconsumed under the old subject at that moment is not
  projected, so upgrade while the controller is caught up, or run
  `ledger.republish` and `timeclock.republish` afterwards.
- The KV punch-state snapshot and the HTTP APIs keep `occurred_at`: they are
  not events.

### Added

- **`contract/`**: the Thing Types, operations and NATS roles an organization
  needs, as a `stone` template. Onboard one with
  `stone apply --template contract/` (stone v0.12.0). The roles are
  `kiosk-node`, `kiosk-timeclock` and `kiosk-controller`; only the
  controller's writes a bucket.
- **`GET /api/ready`** on the node, the timeclock terminal and the
  controller: the platform's readiness contract. NATS warns on a node or
  terminal, which keep working without it, and fails on the controller.
- **NATS service discovery.** Each binary registers (`kiosk`,
  `kiosk-timeclock`, `kiosk-controller`) with its Thing code as `code`
  metadata: `nats.code` when set, otherwise `kiosk.code`. The controller has
  no kiosk code, so it registers only once `nats.code` is set.
- **The NATS connection keeps retrying through auth errors**, so a creds file
  that creds-keeper rewrites after a Revoke is picked up at the next
  reconnect.
- **Every event carries a `Nats-Msg-Id`.** It is stable for an event with a
  record id (`transaction.complete:<transaction_id>`, `item.<action>:<line_id>`,
  `timeclock.punch:<punch_id>`, …), so a republish inside the stream's
  duplicate window is stored once. See [Wire Protocol](docs/protocol.md).

### Changed

- **Built on [stone-age-io/kit](https://github.com/stone-age-io/kit) v0.1.0.**
  The NATS connection, discovery, readiness and the email-visibility hook come
  from the kit; `internal/authfix` is gone. Kiosk's branding and SPA routes
  differ from the other applications' and stay its own.

[Unreleased]: https://github.com/stone-age-io/kiosk/compare/v0.9.0...HEAD
[0.9.0]: https://github.com/stone-age-io/kiosk/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/stone-age-io/kiosk/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/stone-age-io/kiosk/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/stone-age-io/kiosk/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/stone-age-io/kiosk/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/stone-age-io/kiosk/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/stone-age-io/kiosk/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/stone-age-io/kiosk/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/stone-age-io/kiosk/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/stone-age-io/kiosk/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/stone-age-io/kiosk/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/stone-age-io/kiosk/releases/tag/v0.1.0
