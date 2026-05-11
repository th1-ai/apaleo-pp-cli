---
name: pp-apaleo-booking
description: "Every apaleo Booking endpoint, plus a local reservation store, agent-native filters, auto-pagination, and bulk... Trigger phrases: `show tomorrow's arrivals`, `find no-shows from yesterday`, `occupancy by property this month`, `what changed in apaleo today`, `which reservations can I check in`, `block pickup rate`, `use apaleo-booking`, `run apaleo-booking`."
author: "DigiGrowthAgency"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - apaleo-booking-pp-cli
---

# apaleo Booking — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `apaleo-booking-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer:
   ```bash
   npx -y @mvanhorn/printing-press install apaleo-booking --cli-only
   ```
2. Verify: `apaleo-booking-pp-cli --version`
3. Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH`.

If the `npx` install fails before this CLI has a public-library category, install Node or use the category-specific Go fallback after publish.

If `--version` reports "command not found" after install, the install step did not put the binary on `$PATH`. Do not proceed with skill commands until verification succeeds.

First Apaleo CLI of any kind. Mirrors all 71 booking endpoints, syncs reservations and bookings into a local SQLite store with FTS5, then layers on transcendence commands like arrival-sweep, occupancy, drift, and actionable that no SDK or no-code wrapper offers. Auto-paginates list endpoints, honors Retry-After on PATCH-class endpoints, and supports --dry-run on every mutation.

## When to Use This CLI

Reach for this CLI when you need to inspect, filter, or mutate reservations, bookings, blocks, groups, offers, authorizations, or payment accounts in apaleo. It is especially useful for cross-property triage (arrival-sweep), revenue analytics (occupancy, drift, revenue-mix), agent-driven workflows (actionable shows what is currently allowed via the API's actions[] array), and migration audits ahead of apaleo deprecation deadlines. For inventory, finance, rateplan, and other apaleo subdomains, use the matching apaleo-*-pp-cli.

## Unique Capabilities

These capabilities aren't available in any other tool for this API.

### Front-office triage
- **`arrival-sweep`** — Pull arrivals across N properties for the next N days and flag reservations at risk: balance > 0, unit unassigned, missing payment account, not pre-checked-in.

  _When the agent needs to triage tomorrow's arrivals across multiple properties, this returns a single ranked list with severity flags instead of N filtered API calls._

  ```bash
  apaleo-booking-pp-cli arrival-sweep --property-ids p1,p2,p3,p4 --days 2 --agent
  ```
- **`actionable`** — List reservations whose actions[] currently allows the named action (CheckIn, Cancel, NoShow, Amend); with --id, render the full actions x validationMessages matrix for one reservation.

  _Lets an agent ask "which reservations can I check-in right now and what blocks the rest" in one call instead of trial-and-error PATCHes._

  ```bash
  apaleo-booking-pp-cli actionable --action CheckIn --property-ids p1 --agent
  ```
- **`noshow-detect`** — Find yesterday's Confirmed reservations with no check-in event; with --apply, bulk-mark them no-show via /reservation-actions/{id}/noshow.

  _Compresses Femke's Tuesday no-show audit from N UI clicks per reservation to one command._

  ```bash
  apaleo-booking-pp-cli noshow-detect --as-of yesterday --dry-run
  ```
- **`auth-expiring`** — Join synced authorizations and reservations by arrival window; flag auths expiring before the guest arrives; optional --refresh bulk-refreshes.

  _Prevents check-in-day auth failures by extending expiring authorizations proactively._

  ```bash
  apaleo-booking-pp-cli auth-expiring --within 48h --refresh --dry-run
  ```

### Revenue analytics
- **`occupancy`** — Expand reservation time-slices in the local store to project room-nights, occupancy %, ADR, and RevPAR per property per date.

  _Marc's Monday revenue meeting in one command instead of a Power Query pull plus manual grouping._

  ```bash
  apaleo-booking-pp-cli occupancy --from 2026-05-01 --to 2026-05-31 --by property,date --csv
  ```
- **`drift`** — Diff today's reservation snapshot vs N days ago, group by source / marketSegment / ratePlan, return row-count and ADR delta.

  _Surfaces silent week-over-week shifts (e.g., a market segment that grew 30%) before they become problems._

  ```bash
  apaleo-booking-pp-cli drift --since 7d --by source,marketSegment --agent
  ```
- **`revenue-mix`** — Group synced reservations by source, channel, ratePlan, or marketSegment; return revenue, room-nights, share-of-mix, vs prior period.

  _Replaces the weekly Power Query refresh with a single command that handles 500+ row pagination automatically._

  ```bash
  apaleo-booking-pp-cli revenue-mix --by source,channel --since 30d --agent
  ```
- **`bottleneck`** — Rolling baseline over reservations_snapshot: properties x dates flagged by abnormal cancellation rate, balance debt, or unassigned-unit ratio; ranked with reason codes.

  _Agent-shaped triage output an LLM can act on directly._

  ```bash
  apaleo-booking-pp-cli bottleneck --since 14d --agent
  ```
- **`pace`** — Net new reservations per day for stays in forward window N, vs same window N-weeks-ago; flags pacing gap.

  _Lets revenue managers spot pacing gaps before the rate-plan picture changes._

  ```bash
  apaleo-booking-pp-cli pace --property p1 --window 30d --vs-weeks 4 --agent
  ```

### Integration ops
- **`since`** — Show what changed in the last N hours by table; diff vs prior snapshot for changed-field detail.

  _Integration developers triaging customer tickets get an instant "what changed" without writing a polling loop._

  ```bash
  apaleo-booking-pp-cli since 6h --table reservations --agent
  ```
- **`migration-scan`** — Scan synced bookings/reservations for any record still using a deprecated field; counts + IDs; generalizable via --field.

  _Time-bounded value for the 2026-05-15 paymentAccount->paymentAccountID cutover; generalizes to future deprecations._

  ```bash
  apaleo-booking-pp-cli migration-scan --field paymentAccount --agent
  ```

### Group inventory
- **`block-pickup`** — Join blocks and reservations locally, compute pickup% (linked reservations / held room-nights), flag blocks washing soon with low pickup.

  _Group sales coordinators get a ranked release-vs-extend list without opening every block in the UI._

  ```bash
  apaleo-booking-pp-cli block-pickup --washing-within 14d --min-pickup 50 --agent
  ```
- **`group-balance`** — Sum unpaid balance across reservations grouped by groupId, rank descending; flag groups with checked-out reservations and outstanding debt.

  _Surfaces revenue leakage from group bookings that left the property without paying in full._

  ```bash
  apaleo-booking-pp-cli group-balance --debt-only --agent
  ```

## Command Reference

**booking** — Manage booking

- `apaleo-booking-pp-cli booking authorization-actions-by-authorization-id-cancel-put` — <br>You must have this scope: 'authorizations.manage'.
- `apaleo-booking-pp-cli booking authorization-actions-by-authorization-id-expire-payment-link-put` — Expires the pending payment link with the payment provider and updates the status to Expired
- `apaleo-booking-pp-cli booking authorization-actions-by-authorization-id-refresh-put` — Allows to top up the authorization and renew expiry date. The top-up amount is specified in the payload and needs to...
- `apaleo-booking-pp-cli booking authorizations-by-authorization-post` — Creates the authorization based on an existing pre-authorization created prior directly with the payment service...
- `apaleo-booking-pp-cli booking authorizations-by-id-get` — <br>You must have at least one of these scopes: 'authorizations.read, authorizations.manage'.
- `apaleo-booking-pp-cli booking authorizations-by-link-post` — Creates a link to a payment form that allows guests to complete the authorization
- `apaleo-booking-pp-cli booking authorizations-by-payment-account-post` — Creates authorization by using a previously created payment account
- `apaleo-booking-pp-cli booking authorizations-by-terminal-post` — <br>You must have this scope: 'authorizations.manage'.
- `apaleo-booking-pp-cli booking authorizations-get` — <br>You must have at least one of these scopes: 'authorizations.read, authorizations.manage'.
- `apaleo-booking-pp-cli booking block-actions-by-id-amend-put` — Use this call to modify a block.<br>You must have at least one of these scopes: 'blocks.manage, reservations.manage'.
- `apaleo-booking-pp-cli booking block-actions-by-id-cancel-put` — Cancel a specific block which is in status 'Definite' or 'Tentative'. This changes the status to 'Canceled'.<br>You...
- `apaleo-booking-pp-cli booking block-actions-by-id-confirm-put` — Confirm a specific block which is in status 'Tentative'. This changes the status to 'Definite'.<br>You must have at...
- `apaleo-booking-pp-cli booking block-actions-by-id-release-put` — Release a specific block which is in status 'Definite'. This changes the status to 'Tentative'.<br>You must have at...
- `apaleo-booking-pp-cli booking block-actions-by-id-wash-put` — Wash a specific block which is in status 'Definite'. This releases all unpicked units.<br>You must have at least one...
- `apaleo-booking-pp-cli booking blocks-by-id-delete` — Use this call to delete a block. This is only possible as long as no reservation was picked up yet even if all of...
- `apaleo-booking-pp-cli booking blocks-by-id-get` — Retrieves a block, specified by its ID.<br>You must have at least one of these scopes: 'blocks.read,...
- `apaleo-booking-pp-cli booking blocks-by-id-head` — Check if a block exists by id<br>You must have at least one of these scopes: 'blocks.read, reservations.read,...
- `apaleo-booking-pp-cli booking blocks-count-get` — Returns number of blocks matching the filter criteria<br>You must have at least one of these scopes: 'blocks.read,...
- `apaleo-booking-pp-cli booking blocks-get` — Returns a list of all blocks, filtered by the specified parameters. If no parameters are set, returns the entire...
- `apaleo-booking-pp-cli booking blocks-post` — <br>You must have at least one of these scopes: 'blocks.create, reservations.manage'.
- `apaleo-booking-pp-cli booking by-id-get` — Retrieves a booking with all its reservations.<br>You must have at least one of these scopes: 'reservations.read,...
- `apaleo-booking-pp-cli booking by-id-patch` — Here is the list of operations that are currently allowed: - Add, replace and remove PaymentAccount - Add, replace...
- `apaleo-booking-pp-cli booking by-id-reservations-force-post` — Creates new reservations and adds them to an existing booking taking a list of reservations as input<br>You must...
- `apaleo-booking-pp-cli booking by-id-reservations-post` — Creates new reservations and adds them to an existing booking taking a list of reservations as input<br>You must...
- `apaleo-booking-pp-cli booking force-post` — Creates a booking taking a list of reservations as input.<br>You must have at least one of these scopes:...
- `apaleo-booking-pp-cli booking get` — Returns a list of all bookings, filtered by the specified parameters. If no parameters are set, returns the entire...
- `apaleo-booking-pp-cli booking groups-by-id-delete` — Use this call to delete a group booking. This is only possible as long as no blocks exist that are linked to this...
- `apaleo-booking-pp-cli booking groups-by-id-get` — Retrieves a specific group booking with all its related blocks<br>You must have at least one of these scopes:...
- `apaleo-booking-pp-cli booking groups-by-id-head` — Check if a group booking exists by id<br>You must have at least one of these scopes: 'groups.read,...
- `apaleo-booking-pp-cli booking groups-by-id-patch` — Here is the list of operations that are currently allowed: - Add and replace Name - Add, replace and remove Comment...
- `apaleo-booking-pp-cli booking groups-by-id-reservations-post` — Creates new reservations and adds them to an existing group booking taking a list of reservations as input<br>You...
- `apaleo-booking-pp-cli booking groups-count-get` — Returns number of group bookings matching the filter criteria<br>You must have at least one of these scopes:...
- `apaleo-booking-pp-cli booking groups-get` — Returns a list of all group bookings, filtered by the specified parameters. If no parameters are set, returns the...
- `apaleo-booking-pp-cli booking groups-post` — <br>You must have at least one of these scopes: 'groups.create, reservations.manage'.
- `apaleo-booking-pp-cli booking offer-index-get` — Calculates and returns offers per time slice for a specific rate plan, arrival and departure date.<br>You must have...
- `apaleo-booking-pp-cli booking offers-get` — Calculates and returns available offers for a specific property, arrival and departure date.<br>You must have at...
- `apaleo-booking-pp-cli booking payment-account-actions-by-payment-account-id-cancel-put` — <br>You must have this scope: 'payment-accounts.manage'.
- `apaleo-booking-pp-cli booking payment-account-actions-by-payment-account-id-expire-payment-link-put` — Expires the pending payment link with the payment provider and updates the status to Expired
- `apaleo-booking-pp-cli booking payment-accounts-by-authorization-post` — Creates payment account based on an existing authorization created prior externally with the Payment Service Provider
- `apaleo-booking-pp-cli booking payment-accounts-by-id-get` — <br>You must have at least one of these scopes: 'payment-accounts.read, payment-accounts.manage'.
- `apaleo-booking-pp-cli booking payment-accounts-by-link-post` — Creates a link to a payment form that allows guests to complete the payment account
- `apaleo-booking-pp-cli booking payment-accounts-by-stored-payment-method-post` — Creates payment account based on an existing authorization created prior externally with the Payment Service Provider
- `apaleo-booking-pp-cli booking payment-accounts-by-terminal-post` — <br>You must have this scope: 'payment-accounts.manage'.
- `apaleo-booking-pp-cli booking payment-accounts-get` — <br>You must have at least one of these scopes: 'payment-accounts.read, payment-accounts.manage'.
- `apaleo-booking-pp-cli booking post` — Creates a booking taking a list of reservations as input.<br>You must have at least one of these scopes:...
- `apaleo-booking-pp-cli booking rate-plan-offers-get` — Calculates and returns available offers for a specific rate plan, arrival and departure date.<br>You must have at...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-add-city-tax-put` — Use this if you want to add the city tax to a reservation.<br>You must have this scope: 'reservations.manage'.
- `apaleo-booking-pp-cli booking reservation-actions-by-id-amend-force-put` — Modifies the stay-related data of a reservation. If a reservation is 'Confirmed', you can change all fields. If a...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-amend-put` — Modifies the stay-related data of a reservation. If a reservation is 'Confirmed', you can change all fields. If a...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-assign-unit-by-unit-id-put` — Assigns a specific unit to a reservation which is in state 'Confirmed' or 'InHouse'. If the unit is not available,...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-assign-unit-put` — Assigns one of the available units to a reservation which is in state 'Confirmed' or 'InHouse'.<br>You must have at...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-book-service-force-put` — Use this to book a service for a specific reservation. Please note that when dates are specified, all desired dates...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-book-service-put` — Use this to book a service for a specific reservation. Please note that when dates are specified, all desired dates...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-cancel-put` — Cancel a specific reservation which is in status 'Confirmed' and where the arrival time is in the future. This...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-checkin-put` — Check in a specific reservation which is in status 'Confirmed', and has a unit assigned. This changes the status to...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-checkout-put` — Check out a specific reservation which is in status 'InHouse'. This changes the status to 'CheckedOut', and sets the...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-lock-unit-put` — Locks the currently assigned unit(s) for a reservation, preventing any reassignment or unassignment operations. Only...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-noshow-put` — Set a specific reservation to No-show which is in status 'Confirmed' and where the arrival date is in the past. This...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-remove-city-tax-put` — Use this is you want to remove the city tax from a reservation before the stay.<br>You must have this scope:...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-revert-checkin-put` — <br>You must have this scope: 'reservations.manage'.
- `apaleo-booking-pp-cli booking reservation-actions-by-id-unassign-units-put` — Unassigns units for all time slices of the given reservation. If no units are assigned for the reservation nothing...
- `apaleo-booking-pp-cli booking reservation-actions-by-id-unlock-unit-put` — Unlocks the currently assigned unit(s) for a reservation that were previously locked, allowing reassignment or...
- `apaleo-booking-pp-cli booking reservations-by-id-get` — Retrieves a reservation, specified by its ID.<br>You must have at least one of these scopes: 'reservations.read,...
- `apaleo-booking-pp-cli booking reservations-by-id-offers-get` — Calculates and returns offers for amending a specific reservation.<br>You must have at least one of these scopes:...
- `apaleo-booking-pp-cli booking reservations-by-id-patch` — Here is the list of operations that are currently allowed: - Add, replace and remove Comment - Add, replace and...
- `apaleo-booking-pp-cli booking reservations-by-id-service-offers-get` — Calculates and returns service offers for a specific reservation.<br>You must have at least one of these scopes:...
- `apaleo-booking-pp-cli booking reservations-by-id-services-delete` — Removes a service from a reservation. The service will not be removed if it is mandatory, already posted or if the...
- `apaleo-booking-pp-cli booking reservations-by-id-services-get` — Returns the services booked for a specific reservation.<br>You must have at least one of these scopes:...
- `apaleo-booking-pp-cli booking reservations-count-get` — If no parameters are set, returns the total count of reservations.<br>You must have at least one of these scopes:...
- `apaleo-booking-pp-cli booking reservations-get` — Returns a list of all reservations, filtered by the specified parameters. If no parameters are set, returns the...
- `apaleo-booking-pp-cli booking service-offers-get` — <br>You must have at least one of these scopes: 'offers.read, reservations.manage'.
- `apaleo-booking-pp-cli booking types-by-type-allowed-values-get` — Returns a list of values that a field of the specified type can take in the specified country.
- `apaleo-booking-pp-cli booking types-sources-get` — Returns a list of channels that could be used as a source to create bookings.


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
apaleo-booking-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Recipes


### Tomorrow's at-risk arrivals across all properties

```bash
apaleo-booking-pp-cli arrival-sweep --days 1 --agent --select reservation_id,primary_guest,property,severity,reasons
```

One command replaces N UI tabs and re-filters; severity column ranks risk.

### What changed in the last 6 hours

```bash
apaleo-booking-pp-cli since 6h --table reservations --agent
```

Webhook substitute; queries local store WHERE modified > now-6h and diffs vs prior snapshot.

### Weekly drift by source

```bash
apaleo-booking-pp-cli drift --since 7d --by source,marketSegment --agent
```

Local SQL diff over reservations_snapshot; surfaces silent week-over-week shifts.

### Which reservations can I currently check in?

```bash
apaleo-booking-pp-cli actionable --action CheckIn --json --select id,primaryGuest.firstName,primaryGuest.lastName,unit
```

Filters by the API's own actions[] array so the agent does not waste calls on reservations the API will reject.

### Audit deprecated paymentAccount fields

```bash
apaleo-booking-pp-cli migration-scan --field paymentAccount --agent
```

Time-bounded migration helper for the 2026-05-15 cutover.

## Auth Setup

OAuth 2.0 client credentials. Get a client_id and client_secret from your apaleo developer portal at apaleo.dev with the booking and reservation scopes, then run `apaleo-booking-pp-cli auth login` once. Tokens auto-refresh; `auth status` reports current scopes.

Run `apaleo-booking-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  apaleo-booking-pp-cli booking get --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Offline-friendly** — sync/search commands can use the local SQLite store when available
- **Non-interactive** — never prompts, every input is a flag
- **Explicit retries** — use `--idempotent` only when an already-existing create should count as success, and `--ignore-missing` only when a missing delete target should count as success

### Response envelope

Commands that read from the local store or the API wrap output in a provenance envelope:

```json
{
  "meta": {"source": "live" | "local", "synced_at": "...", "reason": "..."},
  "results": <data>
}
```

Parse `.results` for data and `.meta.source` to know whether it's live or local. A human-readable `N results (live)` summary is printed to stderr only when stdout is a terminal — piped/agent consumers get pure JSON on stdout.

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
apaleo-booking-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
apaleo-booking-pp-cli feedback --stdin < notes.txt
apaleo-booking-pp-cli feedback list --json --limit 10
```

Entries are stored locally at `~/.apaleo-booking-pp-cli/feedback.jsonl`. They are never POSTed unless `APALEO_BOOKING_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `APALEO_BOOKING_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

Write what *surprised* you, not a bug report. Short, specific, one line: that is the part that compounds.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to (or instead of) stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with a structured error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration - HeyGen's "Beacon" pattern.

```
apaleo-booking-pp-cli profile save briefing --json
apaleo-booking-pp-cli --profile briefing booking get
apaleo-booking-pp-cli profile list --json
apaleo-booking-pp-cli profile show briefing
apaleo-booking-pp-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 4 | Authentication required |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `apaleo-booking-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

Install the MCP binary from this CLI's published public-library entry or pre-built release, then register it:

```bash
claude mcp add apaleo-booking-pp-mcp -- apaleo-booking-pp-mcp
```

Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which apaleo-booking-pp-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   apaleo-booking-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `apaleo-booking-pp-cli <command> --help`.
