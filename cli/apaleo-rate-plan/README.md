# apaleo Rate Plan CLI

**First apaleo Rate Plan CLI. Portfolio rate grid, policy coverage audit, promo/corporate code review — all in one command instead of N round-trips.**

Mirrors all 20 Rate Plan endpoints, syncs rate plans, rates, policies, companies, services, and codes into a local SQLite store with FTS5, then layers on transcendence commands like rate-grid, policy-coverage, code-audit, and rate-anomaly that require local joins no SDK or no-code wrapper offers. Auto-paginates list endpoints and supports --dry-run on every mutation.

Printed by [@PiersThackray](https://github.com/PiersThackray) (DigiGrowthAgency).

## Install

The recommended path installs both the `apaleo-rate-plan-pp-cli` binary and the `pp-apaleo-rate-plan` agent skill in one shot:

```bash
npx -y @mvanhorn/printing-press install apaleo-rate-plan
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press install apaleo-rate-plan --cli-only
```


### Without Node

The generated install path is category-agnostic until this CLI is published. If `npx` is not available before publish, install Node or use the category-specific Go fallback from the public-library entry after publish.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/apaleo-rate-plan-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-apaleo-rate-plan --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-apaleo-rate-plan --force
```

## Install for OpenClaw

Tell your OpenClaw agent (copy this):

```
Install the pp-apaleo-rate-plan skill from https://github.com/mvanhorn/printing-press-library/tree/main/cli-skills/pp-apaleo-rate-plan. The skill defines how its required CLI can be installed.
```

## Authentication

OAuth 2.0 client credentials against identity.apaleo.com. Scopes required: rateplans.read|manage, rates.read|manage, policies.read|manage, companies.read|manage, services.read|manage. Set APALEO_RATEPLAN_CLIENT_ID and APALEO_RATEPLAN_CLIENT_SECRET, then run apaleo-rateplan-pp-cli auth login.

## Quick Start

```bash
# Verify OAuth credentials and API reachability.
apaleo-rateplan-pp-cli doctor


# Pull all rate plans, rates, policies, companies, services, and codes into the local SQLite store.
apaleo-rateplan-pp-cli sync


# Cross rate-plan × date rate matrix over the window — no N-call walk required.
apaleo-rateplan-pp-cli rate-grid --from 2026-05-15 --to 2026-05-30 --agent


# Surface orphaned cancellation/no-show policies and rate plans missing required policies.
apaleo-rateplan-pp-cli policy-coverage --json


# All promo + corporate codes ranked by status and expiry.
apaleo-rateplan-pp-cli code-audit --type promo,corporate --json

```

## Unique Features

These capabilities aren't available in any other tool for this API.

### Revenue analytics
- **`rate-grid`** — Cross rate-plan × date matrix of current rates over a window — one local join replaces N API round-trips.

  _Revenue managers compare rates across plans daily; this collapses the report to one command._

  ```bash
  apaleo-rate-plan-pp-cli rate-grid --from 2026-05-15 --to 2026-05-30 --agent
  ```
- **`rate-anomaly`** — Detects rate plans whose current rates differ from a local baseline by more than the threshold percent.

  _Catches accidental drag from bulk updates before they propagate to OTAs._

  ```bash
  apaleo-rate-plan-pp-cli rate-anomaly --threshold 25 --json
  ```
- **`company-rollup`** — Companies joined with their rate plans and corporate codes; one row per company for sales review.

  _Account managers can prepare a renewal call in one query._

  ```bash
  apaleo-rate-plan-pp-cli company-rollup --agent
  ```

### Audit
- **`policy-coverage`** — Which cancellation/no-show policies are used by which rate plans — surfaces orphaned policies and uncovered rate plans.

  _Orphaned policies create audit noise; uncovered plans are legal risk on a chargeback._

  ```bash
  apaleo-rate-plan-pp-cli policy-coverage --json
  ```
- **`code-audit`** — All promo and corporate codes ranked by status, expiry, and usage to surface dead and expiring codes.

  _Dead codes leak revenue when an OTA still routes traffic at the old discount._

  ```bash
  apaleo-rate-plan-pp-cli code-audit --type promo,corporate --json
  ```
- **`service-coverage`** — Which services (extras, add-ons) are referenced from which rate plans, with linked prices.

  _Catalog ops can confirm a new service is wired to the right plans before launch._

  ```bash
  apaleo-rate-plan-pp-cli service-coverage --json
  ```

### Local state that compounds
- **`rate-plan-search`** — Offline FTS5 across rate plan name, code, description; faster than API textSearch for repeat queries.

  _Sub-second lookups for agents stringing together quotes from multiple plans._

  ```bash
  apaleo-rate-plan-pp-cli rate-plan-search 'kingsize bb' --json
  ```

### Agent-native plumbing
- **`actionable`** — Filter rate plans by which actions[] are currently allowed (Archive); with --id show the matrix for one plan.

  _Agents stop guessing which rate plans can transition state._

  ```bash
  apaleo-rate-plan-pp-cli actionable --action Archive --json
  ```

## Usage

Run `apaleo-rate-plan-pp-cli --help` for the full command reference and flag list.

## Commands

### rateplan

Manage rateplan

- **`apaleo-rate-plan-pp-cli rateplan cancellation-policies-by-id-delete`** - Use this call to delete a cancellation policy.<br>You must have this scope: 'setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan cancellation-policies-by-id-get`** - Get a specific cancellation policy.<br>You must have at least one of these scopes: 'settings.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan cancellation-policies-by-id-patch`** - Here is the list of operations that are currently allowed:
- Replace name and description
- Replace the period from reference
- Replace the reference
- Replace the fee details: fixed and percent values<br>You must have at least one of these scopes: 'settings.manage, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan cancellation-policies-get`** - Get the list of cancellation policies.<br>You must have at least one of these scopes: 'settings.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan cancellation-policies-post`** - Create a cancellation policy.<br>You must have at least one of these scopes: 'settings.manage, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan companies-by-id-delete`** - Deletes a company.
Warning: This operation also removes company from all rate plans if not yet used.
The deleted company won't be available in the company VAT report anymore.<br>You must have this scope: 'companies.manage'.
- **`apaleo-rate-plan-pp-cli rateplan companies-by-id-get`** - Get a company by ID.<br>You must have at least one of these scopes: 'companies.read, companies.manage'.
- **`apaleo-rate-plan-pp-cli rateplan companies-by-id-patch`** - Here is the list of operations that are currently allowed:
- Replace name, invoicingEmail, phone, taxId, additionalTaxId, additionalTaxId2, invoiceNetworkIdentity, address, canCheckOutOnAr
- Add, replace and remove rate plans<br>You must have this scope: 'companies.manage'.
- **`apaleo-rate-plan-pp-cli rateplan companies-get`** - Get the list of companies.
<br>You must have at least one of these scopes: 'companies.read, companies.manage'.
- **`apaleo-rate-plan-pp-cli rateplan companies-post`** - Use this call to create a new company.<br>You must have at least one of these scopes: 'companies.create, companies.manage'.
- **`apaleo-rate-plan-pp-cli rateplan corporate-codes-codes-get`** - Returns all existing corporate codes that match given criteria.<br>You must have this scope: 'rateplans.read-corporate'.
- **`apaleo-rate-plan-pp-cli rateplan no-show-policies-by-id-delete`** - Use this call to delete a no-show policy.<br>You must have this scope: 'setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan no-show-policies-by-id-get`** - Get a specific no-show policy.<br>You must have at least one of these scopes: 'settings.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan no-show-policies-by-id-patch`** - Here is the list of operations that are currently allowed:
- Replace name and description
- Replace the fee details: fixed and percent values<br>You must have at least one of these scopes: 'settings.manage, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan no-show-policies-get`** - Get the list of no-show policies.<br>You must have at least one of these scopes: 'settings.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan no-show-policies-post`** - Create a no-show policy.<br>You must have at least one of these scopes: 'settings.manage, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan promo-codes-codes-get`** - Returns all existing promo codes that match given criteria.<br>You must have this scope: 'rateplans.read-corporate'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plan-actions-by-id-archive-put`** - Archive the specific rate plan.
This action makes rate plan unavailable for all operations and cannot be undone.<br>You must have this scope: 'setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-delete`** - Use this call to delete a rate plan.<br>You must have at least one of these scopes: 'rateplans.delete, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-get`** - Get a rate plan by id.


            
To be able to read a corporate rate plan a client must additionaly have
'rateplans.read-corporate' scope assigned.<br>You must have at least one of these scopes: 'rateplans.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-head`** - Check if a rate plan exists by id.


            
To be able to check if a corporate rate plan exists
a client must additionaly have 'rateplans.read-corporate' scope assigned.<br>You must have at least one of these scopes: 'rateplans.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-put`** - Use this call to modify a rate plan.<br>You must have this scope: 'setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-rates-count-get`** - To be able to count rates for a corporate rate plan a client must additionaly have
the 'rateplans.read-corporate' scope.<br>You must have at least one of these scopes: 'rates.read, rates.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-rates-delete`** - Deletes all rates in the specifed time range.<br>You must have at least one of these scopes: 'rates.delete, rates.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-rates-get`** - Returns all rates for a specific rate plan within the specified time range. If a rate has not
been initialized, it will still be returned, but anything besides the from and to values will be empty.
The time range of a rate is defined by the time slice definition of the rate plan.

Time ranges with no initialized rates will not be available for sell.


To be able to read rates for a corporate rate plan a client must additionally have
the 'rateplans.read-corporate' scope.<br>You must have at least one of these scopes: 'rates.read, rates.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-rates-patch`** - Note that the specified PATCH operations are applied to each and every rate for the specified time ranges.
Here is the list of operations that are currently allowed:
- Add, replace and remove Price
- Add, replace and remove Restrictions<br>You must have this scope: 'rates.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-rates-put`** - All rates specified in the request will be initialized, or overwritten if they already exist.



Make sure that the from and to date and time in the rates match the time slice definition of the rate plan.
The easiest way to achieve this is calling the GET /rate-plans/{id}/rates for the time range you want to update
and then resend the payload with the set prices and restrictions.<br>You must have this scope: 'rates.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-count-get`** - Returns number of rate plans matching the filter criteria, and depending on client scopes


            
If a client has no additional scopes, only public rate plans are counted.

The 'rateplans.read-corporate' scope adds corporate rate plans to the result number.<br>You must have at least one of these scopes: 'rateplans.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-delete`** - Use this call to delete multiple rate plans.<br>You must have at least one of these scopes: 'rateplans.delete, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-get`** - Get the list of rate plans depending on client scopes.


            
If a client has no additional scopes, only public rate plans are returned.

The 'rateplans.read-corporate' scope adds corporate rate plans to the response.<br>You must have at least one of these scopes: 'rateplans.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-patch`** - Here is the list of operations that are currently allowed:
- Replace Name
- Replace Description
- Replace MinGuaranteeType
- Replace PriceCalculationMode
- Replace CancellationPolicy
- Replace NoShowPolicy
- Replace ChannelCodes
- Replace Companies
- Add, replace and remove PromoCode
- Add, replace and remove Restrictions
- Add, replace and remove BookingPeriods
- Add, replace and remove IsSubjectToCityTax
- Add, replace and remove PricingRule
- Add, replace and remove Surcharges
- Add, replace and remove AgeCategories
- Add, replace and remove IncludedServices
- Add/Replace/Remove/Update AccountingConfigs
- Add, replace and remove MarketSegment/Id<br>You must have this scope: 'setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rate-plans-post`** - Use this call to create a new rate plan. The rate plan will already contain empty rates, fill them later using PUT rates.<br>You must have at least one of these scopes: 'rateplans.create, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan rates-patch`** - Note that the specified PATCH operations are applied to each and every rate for the specified time range.
Here is the list of operations that are currently allowed:
- Add, replace and remove Price
- Add, replace and remove Restrictions<br>You must have this scope: 'rates.manage'.
- **`apaleo-rate-plan-pp-cli rateplan services-by-id-delete`** - Use this call to delete a service.<br>You must have at least one of these scopes: 'services.create, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan services-by-id-get`** - Get a specific service.<br>You must have at least one of these scopes: 'services.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan services-by-id-head`** - Check if a service exists by id.<br>You must have at least one of these scopes: 'services.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan services-by-id-patch`** - Here is the list of operations that are currently allowed:
- Replace Name
- Replace Description
- Replace DefaultGrossPrice
- Replace PricingUnit
- Replace PostNextDay
- Replace Availability
- Add/Replace/Remove/Update AccountingConfigs
- Replace ChannelCodes
- Replace AgeCategoryId<br>You must have at least one of these scopes: 'services.manage, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan services-count-get`** - Returns number of services<br>You must have at least one of these scopes: 'services.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan services-get`** - Get the list of services.<br>You must have at least one of these scopes: 'services.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli rateplan services-post`** - Create a service.<br>You must have at least one of these scopes: 'services.create, setup.manage'.

### settings

Manage settings

- **`apaleo-rate-plan-pp-cli settings age-categories-by-id-delete`** - Use this call to delete an age category. You can only delete an age category if it is not already used in a rate
plan to define age specific prices.
<br>You must have at least one of these scopes: 'settings.manage, setup.manage'.
- **`apaleo-rate-plan-pp-cli settings age-categories-by-id-get`** - Get an age category by id.<br>You must have at least one of these scopes: 'settings.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli settings age-categories-by-id-patch`** - Here is the list of operations that are currently allowed:
- Replace name, minimum age and maximum age

<br>You must have at least one of these scopes: 'settings.manage, setup.manage'.
- **`apaleo-rate-plan-pp-cli settings age-categories-get`** - Get the list of age categories.
<br>You must have at least one of these scopes: 'settings.read, setup.read, setup.manage'.
- **`apaleo-rate-plan-pp-cli settings age-categories-post`** - Use this call to create a new age category. The age ranges for categories must not overlap each other and the
allowed values span from 0 to 17.
<br>You must have at least one of these scopes: 'settings.manage, setup.manage'.


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
apaleo-rate-plan-pp-cli rateplan cancellation-policies-by-id-delete mock-value

# JSON for scripting and agents
apaleo-rate-plan-pp-cli rateplan cancellation-policies-by-id-delete mock-value --json

# Filter to specific fields
apaleo-rate-plan-pp-cli rateplan cancellation-policies-by-id-delete mock-value --json --select id,name,status

# Dry run — show the request without sending
apaleo-rate-plan-pp-cli rateplan cancellation-policies-by-id-delete mock-value --dry-run

# Agent mode — JSON + compact + no prompts in one flag
apaleo-rate-plan-pp-cli rateplan cancellation-policies-by-id-delete mock-value --agent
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
npx skills add mvanhorn/printing-press-library/cli-skills/pp-apaleo-rate-plan -g
```

Then invoke `/pp-apaleo-rate-plan <query>` in Claude Code. The skill is the most efficient path — Claude Code drives the CLI directly without an MCP server in the middle.

<details>
<summary>Use as an MCP server in Claude Code (advanced)</summary>

If you'd rather register this CLI as an MCP server in Claude Code, install the MCP binary first:


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Then register it:

```bash
claude mcp add apaleo-rate-plan apaleo-rate-plan-pp-mcp -e APALEO_RATE_PLAN_OAUTH2=<your-token>
```

</details>

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/apaleo-rate-plan-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.
3. Fill in `APALEO_RATE_PLAN_OAUTH2` when Claude Desktop prompts you.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "apaleo-rate-plan": {
      "command": "apaleo-rate-plan-pp-mcp",
      "env": {
        "APALEO_RATE_PLAN_OAUTH2": "<your-key>"
      }
    }
  }
}
```

</details>

## Health Check

```bash
apaleo-rate-plan-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Config file: `~/.config/apaleo-rate-plan-pp-cli/config.toml`

Static request headers can be configured under `headers`; per-command header overrides take precedence.

Environment variables:

| Name | Kind | Required | Description |
| --- | --- | --- | --- |
| `APALEO_RATE_PLAN_OAUTH2` | per_call | Yes | Set to your API credential. |

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `apaleo-rate-plan-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $APALEO_RATE_PLAN_OAUTH2`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

### API-specific

- **401 Unauthorized on every call** — Run 'apaleo-rateplan-pp-cli auth login' — the OAuth client_credentials token expires after 1 hour.
- **rate-grid returns nothing** — Run 'sync' first — the grid is built from local data.
- **rate-plan-search returns no matches** — Run 'sync' to populate the rate_plans_fts virtual table before searching.

---

## Sources & Inspiration

This CLI was built by studying these projects and resources:

- [**apaleo/n8n-nodes-apaleo**](https://github.com/apaleo/n8n-nodes-apaleo) — TypeScript
- [**apaleo/gsheet-addon**](https://github.com/apaleo/gsheet-addon) — TypeScript

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
