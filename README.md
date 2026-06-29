# NRS Campaign Tool

A lean **bulk & single campaign sender** for NRS (Nigeria Revenue Service) outreach.
One officer composes a message, picks one recipient or uploads a spreadsheet of
thousands, and the tool queues, rate-limits, and delivers it across the active
channel — then keeps a searchable record of every campaign with per-recipient
delivery status.

> **Why "Campaign Tool" and not "Broadcast"?** "Broadcast" invites scope creep
> (auto-tweets, social posts, …). This is a deliberate, audited, taxpayer-facing
> **campaign** sender — email and SMS/RCS only.

> **Status: rebuild in progress.** This README is the source of truth for the
> *target* design. The codebase is being trimmed down from the former
> "e-mailing client" (templates / contacts / tickets / settings / taxpayer-sync)
> to the focused feature set below. Sections marked _(planned)_ are not wired yet.

---

## Who uses it

Sign-in is **SSO (WSO2)**. SSO returns the user's **email**; the app looks that
email up in its own users table:

- **Not found →** access denied (only pre-registered officers may use the tool).
- **Found →** proceed. The session claims carry **name, IR number, and email**.

Two roles:

| Role      | Can do                                                                                             |
|-----------|----------------------------------------------------------------------------------------------------|
| **Admin** | Everything a user can, **plus** user management, sender management, audit logs, email deliverability |
| **User**  | Send campaigns (single/bulk), view past campaigns, retry their failed sends                          |

---

## Features

### 1. Sender management — _admin only_
Admins register the addresses campaigns send from. Four provider types:

- **Email · SMTP** ✅ active
- **Email · Mailgun** ⛔ inactive (savable, not yet usable)
- **SMS · gateway** ⛔ inactive
- **SMS · RCS** ⛔ inactive

Only **Email · SMTP** is active for now. Other types can still be added, but they
save with `active = false` and the UI warns:
> _"Credentials not yet tested — sender unavailable. Please default to Email (SMTP)."_

From the sender list the admin picks **one default sender**, and (for email) the
**reply-to** address. **The default sender is what every user sends campaigns
through.** There is **no seeded sender** — until an admin adds one and marks it
default, no campaigns can go out.

### 2. Send Campaign — _all users_
A short wizard:

1. **Campaign tag / title** — free text (groups campaigns later).
2. The screen shows the **current default sender** and its **reply-to**.
3. Choose **Single** (one recipient) or **Bulk** (many).

**Single**
- *Email default:* enter `serial_number` (string) + email → subject → compose → send/schedule.
- *SMS default:* enter phone + `serial_number` → message text → send/schedule.

**Bulk**
- *Email default:* upload `.xls/.xlsx`; choose the **serial-number column** (default 1)
  and the **email column** (default 2) — _columns are 1-based in the UI, 0-indexed
  underneath_. The **frontend parses** the sheet, **de-duplicates** email addresses,
  and stringifies serials. No cap on row count.
- *SMS default:* upload `.xls/.xlsx`; choose the phone + serial columns. Phones are
  stringified and **cleaned to digits and a leading `+` only**.
- Then subject (email) / message text (SMS) → compose → send/schedule.
- Recipients are written to the DB and queued in **batches of 20,000**.

**Email composer** is a rich WYSIWYG: font family / size / color, align & justify,
optional **footer**, optional **horizontal rule** (with selectable color), and an
**embeddable NRS logo**. One **attachment ≤ 5 MB** per campaign.

On submit the campaign is **queued** and the user immediately gets a success
confirmation over **SSE** — they don't wait for delivery. Actual sending happens in
the background worker, honoring rate limits, circuit-breaker recovery, and (for
email) the deliverability gate.

### 3. Past Campaigns — _all users_
Two tabs, **no default grouping**:

- **List (default):** search by **subject, campaign tag, email address, or
  recipient serial**. Filter by **actor (IR number), campaign tag, date, channel,
  provider, specific sender address, status**; sort asc/desc by serial or by actor.
  Filter option-lists (tags, actors, senders) are populated from distinct DB values.
- **Group by campaign tag:** first fetch up to **1,000 distinct tags**; clicking a
  group lists that group's campaigns (also paginated, max 1,000).

Clicking a row opens a **detail modal**: datetime sent / delivered / clicked, the
subject, the **body exactly as the sent HTML**, and — if it failed — the failure
reason. The modal is **PDF-printable**. **FAILED** rows can be **retried** (row-level
or in the modal); a retry re-queues and the status updates in place. _Only FAILED
can be retried._

### 4. Email Deliverability — _admin only_
The suppression ledger of addresses that have repeatedly bounced/failed. Visible to
admins only; **only an admin can delete an address** from it. The send path consults
this ledger and skips suppressed addresses.

### 5. Audit logs — _admin only_
**Every meaningful action is audit-logged** with the actor's **IR number + name**,
the **action**, and a **detail**. Examples:

- _"IR `ir11111` (Jane Doe) **added a sender** — detail: `noreply@nrs.gov.ng`"_
- _"IR `ir29637` (John Roe) **set default sender** — detail: `noreply@nrs.gov.ng`"_

Admin-only, **keyset-paginated**, max **1,000** rows per fetch, **CSV-exportable**
from the frontend.

### 6. User management — _admin only_
Add a user, remove a user, and **promote/demote** between admin and user.

### 7. Dashboard — _all users_
A compact, campaign-focused overview: headline send/deliver/click metrics, top
campaigns by deliverability, recent activity — framed around **campaigns**, not raw
email plumbing.

---

## Frontend & UX

The UI is being reworked to be **finer, more compact, and campaign-centric** (not
the old e-mailing-client look). Navigation moves to a **collapsible side panel**
(workspace-style — like switching apps in a workspace), so the main canvas stays
focused on the campaign at hand. Admin-only sections (user management, senders,
audit logs, deliverability) appear in the panel only for admins.

---

## Status lifecycle & delivery semantics

**Email:** `SCHEDULED → QUEUED → SENT | FAILED → DELIVERED → CLICKED`
**SMS:** `SCHEDULED → QUEUED → SENT | FAILED → DELIVERED`

| Status      | Email meaning                                                            | SMS meaning                       |
|-------------|--------------------------------------------------------------------------|-----------------------------------|
| `SCHEDULED` | Deferred to a future send time                                           | same                              |
| `QUEUED`    | Accepted into the broker, awaiting the worker                            | same                              |
| `SENT`      | **SMTP accepted (250)** — handed to the next hop                         | Accepted by the SMS gateway       |
| `FAILED`    | Send failed (reason recorded)                                            | same                              |
| `DELIVERED` | **Open-pixel fired** (the email was rendered)                            | Gateway delivery receipt (DLR)    |
| `CLICKED`   | Recipient **clicked a tracked link** (redirect through our tracker to NRS web) | — (n/a)                      |

**The SMTP semantics call (confirmed):** under SMTP, a `250` only means
*"accepted by the next hop,"* **not** *"delivered to the inbox."* True delivery
isn't confirmable from SMTP alone. So in this tool:

- **SENT** = SMTP-accepted,
- **DELIVERED** = the open-pixel fired (our best available delivery signal),
- **CLICKED** = a tracked link was clicked.

SMS has **no deliverability gate** — there's no phone-suppression ledger; SMS jobs
simply send (subject to the SMS rate limit).

---

## Pagination & limits

**Keyset pagination everywhere** (for speed at scale). Every list caps at a
**maximum of 1,000 rows** per fetch, with a page-size **dropdown of
50 / 100 / 200 / 500 / 1,000**.

---

## Architecture

Single Go process (`go run main.go`) boots three phases in order, then blocks until
`SIGINT`/`SIGTERM`:

1. **migrations** — schema migrate + config gates (on boot, idempotent).
2. **worker (consumer)** — drains the email & message queues, sends via the chosen
   provider, applies **rate limiting** (token buckets) and **broker-side retry /
   circuit-breaker recovery**, records each outcome, advances campaign progress, and
   publishes **SSE** events. Runs on a goroutine.
3. **API server** — the HTTP runtime (Fiber), foreground, serves the frontend and
   the JSON API on `:9080`.

**Data model note — why a `campaigns` table:** the campaign's **subject and body**
(email) or **message text** (SMS) are stored **once** on the `campaigns` row. Each
per-recipient "past campaign" row just references the `campaign_id` — so large bulk
sends don't duplicate the body across thousands of recipient rows.

### Tech stack
Go 1.23 · Fiber · GORM/PostgreSQL · Redis · RabbitMQ · MinIO (attachments) ·
SSE · WSO2 SSO · vanilla-JS frontend.

---

## Local development

### Prerequisites
PostgreSQL · Redis · RabbitMQ · MinIO running locally (or via your infra of choice).

### Database
- **Fresh dev database**, name prefixed `z_` (e.g. **`z_nrs_campaign_tool`**), on
  **PostgreSQL port 5432**.
- **Migration strategy (dev):** a **cleanup migration drops the removed tables**
  (templates, contacts, recently-contacted, settings, tickets, taxpayer details,
  and the firs\_\* sync artifacts), then **AutoMigrate** creates/updates everything
  else. This is a dev convenience — the previous database was already dropped, so we
  start clean.

Point the relevant `.env` keys at it:

```dotenv
PG_HOST=localhost
PG_PORT=5432
PG_DB_NAME=z_nrs_campaign_tool
```

### Run

```bash
# from the repo root
go run main.go
```

This runs migrations, the background worker, and the API in one process. The app is
served at http://localhost:9080.

### Seed data
On first boot the seed plants:

- **Admins:** IR **`ir11111`** and IR **`ir29637`**.
- A few **normal users** for testing.
- **No default sender.** Senders start empty — an admin must add one (Email · SMTP)
  and mark it default before any campaign can be sent.

### Background sync schedules
The worker carries a built-in `robfig/cron` scheduler whose cadence is set in
`.env` (`SYNC_CRON_ENABLED`, plus the cron expressions). `go run main.go` stays up
as a daemon and fires scheduled jobs on time — **do not** OS-cron `main.go` itself.

---

## Removed in this rebuild

The following former features are **out of scope** and being removed: saved
**templates**, **contacts**, **recently-contacted**, **settings**, **tickets**, and
the **taxpayer-registration sync worker** (and its `firs_*` external data sources).

**Retained:** the campaign send pipeline, **past campaigns** (sent/failed history),
and **email deliverability**.
