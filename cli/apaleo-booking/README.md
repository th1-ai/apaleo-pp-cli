# apaleo Booking CLI

**Every apaleo Booking endpoint, plus a local reservation store, agent-native filters, auto-pagination, and bulk actions no other apaleo tool ships.**

First Apaleo CLI of any kind. Mirrors all 71 booking endpoints, syncs reservations and bookings into a local SQLite store with FTS5, then layers on transcendence commands like arrival-sweep, occupancy, drift, and actionable that no SDK or no-code wrapper offers. Auto-paginates list endpoints, honors Retry-After on PATCH-class endpoints, and supports --dry-run on every mutation.

Printed by [@PiersThackray](https://github.com/PiersThackray) (DigiGrowthAgency).

## Install

The recommended path installs both the `apaleo-booking-pp-cli` binary and the `pp-apaleo-booking` agent skill in one shot:

```bash
npx -y @mvanhorn/printing-press install apaleo-booking
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press install apaleo-booking --cli-only
```


### Without Node

The generated install path is category-agnostic until this CLI is published. If `npx` is not available before publish, install Node or use the category-specific Go fallback from the public-library entry after publish.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/apaleo-booking-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-apaleo-booking --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-apaleo-booking --force
```

## Install for OpenClaw

Tell your OpenClaw agent (copy this):

```
Install the pp-apaleo-booking skill from https://github.com/mvanhorn/printing-press-library/tree/main/cli-skills/pp-apaleo-booking. The skill defines how its required CLI can be installed.
```

## Authentication

OAuth 2.0 client credentials. Get a client_id and client_secret from your apaleo developer portal at apaleo.dev with the booking and reservation scopes, then run `apaleo-booking-pp-cli auth login` once. Tokens auto-refresh; `auth status` reports current scopes.

## Quick Start

```bash
# Verify OAuth credentials and API reachability before syncing.
apaleo-booking-pp-cli doctor


# Pull last 30 days of reservations, bookings, blocks, and groups into the local SQLite store. Uses dateFilter=Modification + auto-pagination.
apaleo-booking-pp-cli sync --since 30d


# Pre-arrival risk triage across the next two days; flagged by balance, unit assignment, payment status.
apaleo-booking-pp-cli arrival-sweep --property-ids YOUR_PROPERTY --days 2 --agent


# Show only reservations the API currently allows you to check in (vs trial-and-error PATCHes).
apaleo-booking-pp-cli actionable --action CheckIn --property-ids YOUR_PROPERTY --agent


# Local SQL aggregate of room-nights, occupancy %, and ADR per property per date.
apaleo-booking-pp-cli occupancy --from 2026-05-01 --to 2026-05-31 --by property,date --csv

```

## Unique Features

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

## Usage

Run `apaleo-booking-pp-cli --help` for the full command reference and flag list.

## Commands

### booking

Manage booking

- **`apaleo-booking-pp-cli booking authorization-actions-by-authorization-id-cancel-put`** - <br>You must have this scope: 'authorizations.manage'.
- **`apaleo-booking-pp-cli booking authorization-actions-by-authorization-id-expire-payment-link-put`** - Expires the pending payment link with the payment provider and updates the status to Expired
- **`apaleo-booking-pp-cli booking authorization-actions-by-authorization-id-refresh-put`** - Allows to top up the authorization and renew expiry date. The top-up amount is specified in the payload and needs to be greater than the original amount.
If the amount specified is the same as the original one, the authorization is renewed and changes its expiry date.
If the amount specified is less than the original one, the authorization is adjusted down.<br>You must have this scope: 'authorizations.manage'.
- **`apaleo-booking-pp-cli booking authorizations-by-authorization-post`** - Creates the authorization based on an existing pre-authorization created prior directly with the payment service provider. For the pre-authorization, please ensure to set the respective metadata
in the original authorization request. The flow type has to be set to <i>BlockNHold</i>. For more information, please refer to the documentation of <a href="https://apaleo.dev/guides/pay-integration/authorizations" target="_blank">how to do an authorization hold for future charges</a>.<br>You must have this scope: 'authorizations.manage'.
- **`apaleo-booking-pp-cli booking authorizations-by-id-get`** - <br>You must have at least one of these scopes: 'authorizations.read, authorizations.manage'.
- **`apaleo-booking-pp-cli booking authorizations-by-link-post`** - Creates a link to a payment form that allows guests to complete the authorization
- **`apaleo-booking-pp-cli booking authorizations-by-payment-account-post`** - Creates authorization by using a previously created payment account
- **`apaleo-booking-pp-cli booking authorizations-by-terminal-post`** - <br>You must have this scope: 'authorizations.manage'.
- **`apaleo-booking-pp-cli booking authorizations-get`** - <br>You must have at least one of these scopes: 'authorizations.read, authorizations.manage'.
- **`apaleo-booking-pp-cli booking block-actions-by-id-amend-put`** - Use this call to modify a block.<br>You must have at least one of these scopes: 'blocks.manage, reservations.manage'.
- **`apaleo-booking-pp-cli booking block-actions-by-id-cancel-put`** - Cancel a specific block which is in status 'Definite' or 'Tentative'.
This changes the status to 'Canceled'.<br>You must have at least one of these scopes: 'blocks.manage, reservations.manage'.
- **`apaleo-booking-pp-cli booking block-actions-by-id-confirm-put`** - Confirm a specific block which is in status 'Tentative'.
This changes the status to 'Definite'.<br>You must have at least one of these scopes: 'blocks.manage, reservations.manage'.
- **`apaleo-booking-pp-cli booking block-actions-by-id-release-put`** - Release a specific block which is in status 'Definite'.
This changes the status to 'Tentative'.<br>You must have at least one of these scopes: 'blocks.manage, reservations.manage'.
- **`apaleo-booking-pp-cli booking block-actions-by-id-wash-put`** - Wash a specific block which is in status 'Definite'.
This releases all unpicked units.<br>You must have at least one of these scopes: 'blocks.manage, reservations.manage'.
- **`apaleo-booking-pp-cli booking blocks-by-id-delete`** - Use this call to delete a block. This is only possible as long as no reservation was picked up yet even if all of
them are canceled<br>You must have at least one of these scopes: 'blocks.manage, reservations.manage'.
- **`apaleo-booking-pp-cli booking blocks-by-id-get`** - Retrieves a block, specified by its ID.<br>You must have at least one of these scopes: 'blocks.read, reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking blocks-by-id-head`** - Check if a block exists by id<br>You must have at least one of these scopes: 'blocks.read, reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking blocks-count-get`** - Returns number of blocks matching the filter criteria<br>You must have at least one of these scopes: 'blocks.read, reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking blocks-get`** - Returns a list of all blocks, filtered by the specified parameters. If no parameters are set, returns the entire list.<br>You must have at least one of these scopes: 'blocks.read, reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking blocks-post`** - <br>You must have at least one of these scopes: 'blocks.create, reservations.manage'.
- **`apaleo-booking-pp-cli booking by-id-get`** - Retrieves a booking with all its reservations.<br>You must have at least one of these scopes: 'reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking by-id-patch`** - Here is the list of operations that are currently allowed:
- Add, replace and remove PaymentAccount
- Add, replace and remove RegisteredCard
- Add, replace and remove Comment
- Add, replace and remove BookerComment
- Copy PaymentAccount, Comment and BookerComment from the booking to any reservation, or the other way around
- Replace Booker<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking by-id-reservations-force-post`** - Creates new reservations and adds them to an existing booking taking a list of reservations as input<br>You must have at least one of these scopes: 'reservations.force-create, reservations.force-manage'.
- **`apaleo-booking-pp-cli booking by-id-reservations-post`** - Creates new reservations and adds them to an existing booking taking a list of reservations as input<br>You must have at least one of these scopes: 'reservations.create, reservations.manage'.
- **`apaleo-booking-pp-cli booking force-post`** - Creates a booking taking a list of reservations as input.<br>You must have at least one of these scopes: 'reservations.force-create, reservations.force-manage'.
- **`apaleo-booking-pp-cli booking get`** - Returns a list of all bookings, filtered by the specified parameters. If no parameters are set, returns the entire list.<br>You must have at least one of these scopes: 'reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking groups-by-id-delete`** - Use this call to delete a group booking. This is only possible as long as no blocks exist that are linked to
this group booking<br>You must have at least one of these scopes: 'groups.manage, reservations.manage'.
- **`apaleo-booking-pp-cli booking groups-by-id-get`** - Retrieves a specific group booking with all its related blocks<br>You must have at least one of these scopes: 'groups.read, reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking groups-by-id-head`** - Check if a group booking exists by id<br>You must have at least one of these scopes: 'groups.read, reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking groups-by-id-patch`** - Here is the list of operations that are currently allowed:
- Add and replace Name
- Add, replace and remove Comment
- Add, replace and remove BookerComment
- Add, replace and remove PaymentAccount
- Add, replace and remove PropertyIds
- Replace Booker<br>You must have at least one of these scopes: 'groups.manage, reservations.manage'.
- **`apaleo-booking-pp-cli booking groups-by-id-reservations-post`** - Creates new reservations and adds them to an existing group booking taking a list of reservations as input<br>You must have at least one of these scopes: 'groups.manage, reservations.manage'.
- **`apaleo-booking-pp-cli booking groups-count-get`** - Returns number of group bookings matching the filter criteria<br>You must have at least one of these scopes: 'groups.read, reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking groups-get`** - Returns a list of all group bookings, filtered by the specified parameters.
If no parameters are set, returns the entire list<br>You must have at least one of these scopes: 'groups.read, reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking groups-post`** - <br>You must have at least one of these scopes: 'groups.create, reservations.manage'.
- **`apaleo-booking-pp-cli booking offer-index-get`** - Calculates and returns offers per time slice for a specific rate plan, arrival and departure date.<br>You must have at least one of these scopes: 'offer-index.read, offers.read'.
- **`apaleo-booking-pp-cli booking offers-get`** - Calculates and returns available offers for a specific property, arrival and departure date.<br>You must have at least one of these scopes: 'offers.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking payment-account-actions-by-payment-account-id-cancel-put`** - <br>You must have this scope: 'payment-accounts.manage'.
- **`apaleo-booking-pp-cli booking payment-account-actions-by-payment-account-id-expire-payment-link-put`** - Expires the pending payment link with the payment provider and updates the status to Expired
- **`apaleo-booking-pp-cli booking payment-accounts-by-authorization-post`** - Creates payment account based on an existing authorization created prior externally with the Payment Service Provider
- **`apaleo-booking-pp-cli booking payment-accounts-by-id-get`** - <br>You must have at least one of these scopes: 'payment-accounts.read, payment-accounts.manage'.
- **`apaleo-booking-pp-cli booking payment-accounts-by-link-post`** - Creates a link to a payment form that allows guests to complete the payment account
- **`apaleo-booking-pp-cli booking payment-accounts-by-stored-payment-method-post`** - Creates payment account based on an existing authorization created prior externally with the Payment Service Provider
- **`apaleo-booking-pp-cli booking payment-accounts-by-terminal-post`** - <br>You must have this scope: 'payment-accounts.manage'.
- **`apaleo-booking-pp-cli booking payment-accounts-get`** - <br>You must have at least one of these scopes: 'payment-accounts.read, payment-accounts.manage'.
- **`apaleo-booking-pp-cli booking post`** - Creates a booking taking a list of reservations as input.<br>You must have at least one of these scopes: 'reservations.create, reservations.manage'.
- **`apaleo-booking-pp-cli booking rate-plan-offers-get`** - Calculates and returns available offers for a specific rate plan, arrival and departure date.<br>You must have at least one of these scopes: 'offers.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-add-city-tax-put`** - Use this if you want to add the city tax to a reservation.<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-amend-force-put`** - Modifies the stay-related data of a reservation.

If a reservation is 'Confirmed', you can change all fields.

If a reservation is 'InHouse', only changes to future time slices are possible.

Changes to reservations that are in the status 'CheckedOut' or 'Canceled' are not possible at all.
Regardless of requote value, the prices for time slices will be re-quoted based on current prices
- rate plan changes
- reservation is part of a block. The current rates of the block will be applied.<br>You must have this scope: 'reservations.force-manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-amend-put`** - Modifies the stay-related data of a reservation.

If a reservation is 'Confirmed', you can change all fields.

If a reservation is 'InHouse', only changes to future time slices are possible.

Changes to reservations that are in the status 'CheckedOut' or 'Canceled' are not possible at all.
Regardless of requote value, the prices for time slices will be re-quoted based on current prices
- rate plan changes
- reservation is part of a block. The current rates of the block will be applied.<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-assign-unit-by-unit-id-put`** - Assigns a specific unit to a reservation which is in state 'Confirmed' or 'InHouse'.
If the unit is not available, the call will return an error, and no unit will be assigned.<br>You must have at least one of these scopes: 'reservations.assign-unit, reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-assign-unit-put`** - Assigns one of the available units to a reservation which is in state 'Confirmed' or 'InHouse'.<br>You must have at least one of these scopes: 'reservations.assign-unit, reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-book-service-force-put`** - Use this to book a service for a specific reservation.
Please note that when dates are specified, all desired dates must be specified or they will be removed if not posted to the folio.<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-book-service-put`** - Use this to book a service for a specific reservation.
Please note that when dates are specified, all desired dates must be specified or they will be removed if not posted to the folio.<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-cancel-put`** - Cancel a specific reservation which is in status 'Confirmed' and where the arrival time is in the future.
This changes the status to 'Canceled', and sets the cancellation date and time.<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-checkin-put`** - Check in a specific reservation which is in status 'Confirmed', and has a unit assigned. This changes the status to 'InHouse', and sets the check-in date and time.<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-checkout-put`** - Check out a specific reservation which is in status 'InHouse'. This changes the status to 'CheckedOut', and sets the check-out date and time.
All open charges on the folio will be posted.


Check-out is only possible, if the departure date is not later than tomorrow. Otherwise, first amend the reservation and shorten the stay.<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-lock-unit-put`** - Locks the currently assigned unit(s) for a reservation, preventing any reassignment or unassignment operations.
Only reservations in 'Confirmed' or 'InHouse' status can be locked.
At least one unit must be assigned to the reservation before locking.<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-noshow-put`** - Set a specific reservation to No-show which is in status 'Confirmed' and where the arrival date is in the past.
This changes the status to 'NoShow', and sets the no-show date and time.<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-remove-city-tax-put`** - Use this is you want to remove the city tax from a reservation before the stay.<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-revert-checkin-put`** - <br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-unassign-units-put`** - Unassigns units for all time slices of the given reservation. If no units are assigned for the
reservation nothing will happen. It will fail for reservations in status 'CheckedOut'.<br>You must have at least one of these scopes: 'reservations.assign-unit, reservations.manage'.
- **`apaleo-booking-pp-cli booking reservation-actions-by-id-unlock-unit-put`** - Unlocks the currently assigned unit(s) for a reservation that were previously locked, allowing reassignment or unassignment operations.
The unit assignment must currently be in a locked state.<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservations-by-id-get`** - Retrieves a reservation, specified by its ID.<br>You must have at least one of these scopes: 'reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking reservations-by-id-offers-get`** - Calculates and returns offers for amending a specific reservation.<br>You must have at least one of these scopes: 'offers.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking reservations-by-id-patch`** - Here is the list of operations that are currently allowed:
- Add, replace and remove Comment
- Add, replace and remove GuestComment
- Add, replace and remove PaymentAccount
- Add, replace and remove RegisteredCard
- Add, replace and remove TravelPurpose
- Add, replace and remove AdditionalGuests
- Add a company (using company/Id, and only if not already set)
- Add, replace and remove Commission
- Replace PrimaryGuest
- Remove ValidationMessages
- Add, replace and remove MarketSegment
- Replace IsOpenForCharges
- Replace IsPreCheckedIn<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservations-by-id-service-offers-get`** - Calculates and returns service offers for a specific reservation.<br>You must have at least one of these scopes: 'offers.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking reservations-by-id-services-delete`** - Removes a service from a reservation. The service will not be removed if it is mandatory, already posted or if the service date is in the past.<br>You must have this scope: 'reservations.manage'.
- **`apaleo-booking-pp-cli booking reservations-by-id-services-get`** - Returns the services booked for a specific reservation.<br>You must have at least one of these scopes: 'reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking reservations-count-get`** - If no parameters are set, returns the total count of reservations.<br>You must have at least one of these scopes: 'reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking reservations-get`** - Returns a list of all reservations, filtered by the specified parameters. If no parameters are set, returns the entire list.<br>You must have at least one of these scopes: 'reservations.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking service-offers-get`** - <br>You must have at least one of these scopes: 'offers.read, reservations.manage'.
- **`apaleo-booking-pp-cli booking types-by-type-allowed-values-get`** - Returns a list of values that a field of the specified type can take in the specified country.
- **`apaleo-booking-pp-cli booking types-sources-get`** - Returns a list of channels that could be used as a source to create bookings.


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
apaleo-booking-pp-cli booking get

# JSON for scripting and agents
apaleo-booking-pp-cli booking get --json

# Filter to specific fields
apaleo-booking-pp-cli booking get --json --select id,name,status

# Dry run — show the request without sending
apaleo-booking-pp-cli booking get --dry-run

# Agent mode — JSON + compact + no prompts in one flag
apaleo-booking-pp-cli booking get --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Explicit retries** - add `--idempotent` to create retries and `--ignore-missing` to delete retries when a no-op success is acceptable
- **Confirmable** - `--yes` for explicit confirmation of destructive actions
- **Piped input** - write commands can accept structured input when their help lists `--stdin`
- **Offline-friendly** - sync/search commands can use the local SQLite store when available
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `4` auth error, `5` API error, `7` rate limited, `10` config error.

## Use with Claude Code

Install the focused skill — it auto-installs the CLI on first invocation:

```bash
npx skills add mvanhorn/printing-press-library/cli-skills/pp-apaleo-booking -g
```

Then invoke `/pp-apaleo-booking <query>` in Claude Code. The skill is the most efficient path — Claude Code drives the CLI directly without an MCP server in the middle.

<details>
<summary>Use as an MCP server in Claude Code (advanced)</summary>

If you'd rather register this CLI as an MCP server in Claude Code, install the MCP binary first:


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Then register it:

```bash
claude mcp add apaleo-booking apaleo-booking-pp-mcp -e APALEO_BOOKING_OAUTH2=<your-token>
```

</details>

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/apaleo-booking-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.
3. Fill in `APALEO_BOOKING_OAUTH2` when Claude Desktop prompts you.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "apaleo-booking": {
      "command": "apaleo-booking-pp-mcp",
      "env": {
        "APALEO_BOOKING_OAUTH2": "<your-key>"
      }
    }
  }
}
```

</details>

## Health Check

```bash
apaleo-booking-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Config file: `~/.config/apaleo-booking-pp-cli/config.toml`

Static request headers can be configured under `headers`; per-command header overrides take precedence.

Environment variables:

| Name | Kind | Required | Description |
| --- | --- | --- | --- |
| `APALEO_BOOKING_OAUTH2` | per_call | Yes | Set to your API credential. |

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `apaleo-booking-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $APALEO_BOOKING_OAUTH2`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

### API-specific

- **401 Unauthorized after login** — Run `apaleo-booking-pp-cli auth status` to confirm your token has the required scopes. Add missing scopes via `apaleo-booking-pp-cli auth login --scopes reservations.manage,bookings.manage,blocks.manage`.
- **429 Too Many Requests on PATCH commands** — PATCH booking/reservation is rate-limited to 20 requests / 5 minutes on live accounts. The CLI honors Retry-After automatically; pass `--limit N` to throttle bulk actions, or split into smaller batches.
- **List command stops at 500 rows** — The CLI auto-paginates by default. If you see exactly 500, you may have set --max-pages or piped through head -N. Re-run with --max-pages 0 to remove the cap.
- **Booking creation rejected with paymentAccount field** — After 2026-05-15, apaleo removed the deprecated paymentAccount field. Use paymentAccountID instead. Run `apaleo-booking-pp-cli migration-scan --field paymentAccount` to find any local records still using the old field.

---

## Sources & Inspiration

This CLI was built by studying these projects and resources:

- [**apaleo-gsheet-addon**](https://github.com/apaleo/gsheet-addon) — TypeScript (6 stars)
- [**tap-apaleo**](https://github.com/felixkoch/tap-apaleo) — Python (3 stars)
- [**n8n-nodes-apaleo**](https://github.com/apaleo/n8n-nodes-apaleo) — TypeScript (2 stars)
- [**go-apaleo**](https://github.com/omniboost/go-apaleo) — Go
- [**apaleo-api-client**](https://pypi.org/project/apaleo-api-client/) — Python
- [**powerquery-apaleo**](https://github.com/felixkoch/powerquery-apaleo) — M

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
