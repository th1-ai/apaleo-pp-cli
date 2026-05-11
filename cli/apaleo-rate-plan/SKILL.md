---
name: pp-apaleo-rate-plan
description: "First apaleo Rate Plan CLI. Portfolio rate grid, policy coverage audit, promo/corporate code review — all in one... Trigger phrases: `show apaleo rate grid`, `audit apaleo promo codes`, `check apaleo policy coverage`, `find apaleo rate plan`, `detect apaleo rate anomalies`, `use apaleo-rateplan`, `run apaleo-rateplan`."
author: "DigiGrowthAgency"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - apaleo-rate-plan-pp-cli
---

# apaleo Rate Plan — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `apaleo-rate-plan-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer:
   ```bash
   npx -y @mvanhorn/printing-press install apaleo-rate-plan --cli-only
   ```
2. Verify: `apaleo-rate-plan-pp-cli --version`
3. Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH`.

If the `npx` install fails before this CLI has a public-library category, install Node or use the category-specific Go fallback after publish.

If `--version` reports "command not found" after install, the install step did not put the binary on `$PATH`. Do not proceed with skill commands until verification succeeds.

Mirrors all 20 Rate Plan endpoints, syncs rate plans, rates, policies, companies, services, and codes into a local SQLite store with FTS5, then layers on transcendence commands like rate-grid, policy-coverage, code-audit, and rate-anomaly that require local joins no SDK or no-code wrapper offers. Auto-paginates list endpoints and supports --dry-run on every mutation.

## When to Use This CLI

Use this CLI for revenue management workflows that touch rate plans, rates, policies, codes, or services. For inventory (properties, units, unit groups), use apaleo-inventory-pp-cli. For reservations and bookings, use apaleo-booking-pp-cli.

## Unique Capabilities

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

## Command Reference

**rateplan** — Manage rateplan

- `apaleo-rate-plan-pp-cli rateplan cancellation-policies-by-id-delete` — Use this call to delete a cancellation policy.<br>You must have this scope: 'setup.manage'.
- `apaleo-rate-plan-pp-cli rateplan cancellation-policies-by-id-get` — Get a specific cancellation policy.<br>You must have at least one of these scopes: 'settings.read, setup.read,...
- `apaleo-rate-plan-pp-cli rateplan cancellation-policies-by-id-patch` — Here is the list of operations that are currently allowed: - Replace name and description - Replace the period from...
- `apaleo-rate-plan-pp-cli rateplan cancellation-policies-get` — Get the list of cancellation policies.<br>You must have at least one of these scopes: 'settings.read, setup.read,...
- `apaleo-rate-plan-pp-cli rateplan cancellation-policies-post` — Create a cancellation policy.<br>You must have at least one of these scopes: 'settings.manage, setup.manage'.
- `apaleo-rate-plan-pp-cli rateplan companies-by-id-delete` — Deletes a company. Warning: This operation also removes company from all rate plans if not yet used. The deleted...
- `apaleo-rate-plan-pp-cli rateplan companies-by-id-get` — Get a company by ID.<br>You must have at least one of these scopes: 'companies.read, companies.manage'.
- `apaleo-rate-plan-pp-cli rateplan companies-by-id-patch` — Here is the list of operations that are currently allowed: - Replace name, invoicingEmail, phone, taxId,...
- `apaleo-rate-plan-pp-cli rateplan companies-get` — Get the list of companies. <br>You must have at least one of these scopes: 'companies.read, companies.manage'.
- `apaleo-rate-plan-pp-cli rateplan companies-post` — Use this call to create a new company.<br>You must have at least one of these scopes: 'companies.create,...
- `apaleo-rate-plan-pp-cli rateplan corporate-codes-codes-get` — Returns all existing corporate codes that match given criteria.<br>You must have this scope: 'rateplans.read-corporate'.
- `apaleo-rate-plan-pp-cli rateplan no-show-policies-by-id-delete` — Use this call to delete a no-show policy.<br>You must have this scope: 'setup.manage'.
- `apaleo-rate-plan-pp-cli rateplan no-show-policies-by-id-get` — Get a specific no-show policy.<br>You must have at least one of these scopes: 'settings.read, setup.read, setup.manage'.
- `apaleo-rate-plan-pp-cli rateplan no-show-policies-by-id-patch` — Here is the list of operations that are currently allowed: - Replace name and description - Replace the fee details:...
- `apaleo-rate-plan-pp-cli rateplan no-show-policies-get` — Get the list of no-show policies.<br>You must have at least one of these scopes: 'settings.read, setup.read,...
- `apaleo-rate-plan-pp-cli rateplan no-show-policies-post` — Create a no-show policy.<br>You must have at least one of these scopes: 'settings.manage, setup.manage'.
- `apaleo-rate-plan-pp-cli rateplan promo-codes-codes-get` — Returns all existing promo codes that match given criteria.<br>You must have this scope: 'rateplans.read-corporate'.
- `apaleo-rate-plan-pp-cli rateplan rate-plan-actions-by-id-archive-put` — Archive the specific rate plan. This action makes rate plan unavailable for all operations and cannot be...
- `apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-delete` — Use this call to delete a rate plan.<br>You must have at least one of these scopes: 'rateplans.delete, setup.manage'.
- `apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-get` — Get a rate plan by id. To be able to read a corporate rate plan a client must additionaly have...
- `apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-head` — Check if a rate plan exists by id. To be able to check if a corporate rate plan exists a client must additionaly...
- `apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-put` — Use this call to modify a rate plan.<br>You must have this scope: 'setup.manage'.
- `apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-rates-count-get` — To be able to count rates for a corporate rate plan a client must additionaly have the 'rateplans.read-corporate'...
- `apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-rates-delete` — Deletes all rates in the specifed time range.<br>You must have at least one of these scopes: 'rates.delete,...
- `apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-rates-get` — Returns all rates for a specific rate plan within the specified time range. If a rate has not been initialized, it...
- `apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-rates-patch` — Note that the specified PATCH operations are applied to each and every rate for the specified time ranges. Here is...
- `apaleo-rate-plan-pp-cli rateplan rate-plans-by-id-rates-put` — All rates specified in the request will be initialized, or overwritten if they already exist. Make sure that the...
- `apaleo-rate-plan-pp-cli rateplan rate-plans-count-get` — Returns number of rate plans matching the filter criteria, and depending on client scopes If a client has no...
- `apaleo-rate-plan-pp-cli rateplan rate-plans-delete` — Use this call to delete multiple rate plans.<br>You must have at least one of these scopes: 'rateplans.delete,...
- `apaleo-rate-plan-pp-cli rateplan rate-plans-get` — Get the list of rate plans depending on client scopes. If a client has no additional scopes, only public rate plans...
- `apaleo-rate-plan-pp-cli rateplan rate-plans-patch` — Here is the list of operations that are currently allowed: - Replace Name - Replace Description - Replace...
- `apaleo-rate-plan-pp-cli rateplan rate-plans-post` — Use this call to create a new rate plan. The rate plan will already contain empty rates, fill them later using PUT...
- `apaleo-rate-plan-pp-cli rateplan rates-patch` — Note that the specified PATCH operations are applied to each and every rate for the specified time range. Here is...
- `apaleo-rate-plan-pp-cli rateplan services-by-id-delete` — Use this call to delete a service.<br>You must have at least one of these scopes: 'services.create, setup.manage'.
- `apaleo-rate-plan-pp-cli rateplan services-by-id-get` — Get a specific service.<br>You must have at least one of these scopes: 'services.read, setup.read, setup.manage'.
- `apaleo-rate-plan-pp-cli rateplan services-by-id-head` — Check if a service exists by id.<br>You must have at least one of these scopes: 'services.read, setup.read,...
- `apaleo-rate-plan-pp-cli rateplan services-by-id-patch` — Here is the list of operations that are currently allowed: - Replace Name - Replace Description - Replace...
- `apaleo-rate-plan-pp-cli rateplan services-count-get` — Returns number of services<br>You must have at least one of these scopes: 'services.read, setup.read, setup.manage'.
- `apaleo-rate-plan-pp-cli rateplan services-get` — Get the list of services.<br>You must have at least one of these scopes: 'services.read, setup.read, setup.manage'.
- `apaleo-rate-plan-pp-cli rateplan services-post` — Create a service.<br>You must have at least one of these scopes: 'services.create, setup.manage'.

**settings** — Manage settings

- `apaleo-rate-plan-pp-cli settings age-categories-by-id-delete` — Use this call to delete an age category. You can only delete an age category if it is not already used in a rate...
- `apaleo-rate-plan-pp-cli settings age-categories-by-id-get` — Get an age category by id.<br>You must have at least one of these scopes: 'settings.read, setup.read, setup.manage'.
- `apaleo-rate-plan-pp-cli settings age-categories-by-id-patch` — Here is the list of operations that are currently allowed: - Replace name, minimum age and maximum age <br>You must...
- `apaleo-rate-plan-pp-cli settings age-categories-get` — Get the list of age categories. <br>You must have at least one of these scopes: 'settings.read, setup.read,...
- `apaleo-rate-plan-pp-cli settings age-categories-post` — Use this call to create a new age category. The age ranges for categories must not overlap each other and the...


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
apaleo-rate-plan-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Recipes


### Daily rate grid

```bash
apaleo-rateplan-pp-cli rate-grid --from 2026-05-15 --to 2026-05-22 --agent --select ratePlanId,date,amount,currency
```

Dotted-path --select keeps the matrix under 1KB for agent context.

### Find orphaned cancellation policies

```bash
apaleo-rateplan-pp-cli policy-coverage --json --select policyId,policyName,usedByCount,ratePlans
```

Any row with usedByCount == 0 is an orphan; safe to archive.

### Audit expiring promo codes

```bash
apaleo-rateplan-pp-cli code-audit --type promo --json
```

Returns codes ranked by validUntil ascending; act on the soonest-expiring first.

### Detect rate drift

```bash
apaleo-rateplan-pp-cli rate-anomaly --threshold 25 --json
```

Compares current rates against the local baseline snapshot; flags rate plans drifting >25%.

## Auth Setup

OAuth 2.0 client credentials against identity.apaleo.com. Scopes required: rateplans.read|manage, rates.read|manage, policies.read|manage, companies.read|manage, services.read|manage. Set APALEO_RATEPLAN_CLIENT_ID and APALEO_RATEPLAN_CLIENT_SECRET, then run apaleo-rateplan-pp-cli auth login.

Run `apaleo-rate-plan-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  apaleo-rate-plan-pp-cli rateplan cancellation-policies-by-id-delete mock-value --agent --select id,name,status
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
apaleo-rate-plan-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
apaleo-rate-plan-pp-cli feedback --stdin < notes.txt
apaleo-rate-plan-pp-cli feedback list --json --limit 10
```

Entries are stored locally at `~/.apaleo-rate-plan-pp-cli/feedback.jsonl`. They are never POSTed unless `APALEO_RATE_PLAN_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `APALEO_RATE_PLAN_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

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
apaleo-rate-plan-pp-cli profile save briefing --json
apaleo-rate-plan-pp-cli --profile briefing rateplan cancellation-policies-by-id-delete mock-value
apaleo-rate-plan-pp-cli profile list --json
apaleo-rate-plan-pp-cli profile show briefing
apaleo-rate-plan-pp-cli profile delete briefing --yes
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

1. **Empty, `help`, or `--help`** → show `apaleo-rate-plan-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

Install the MCP binary from this CLI's published public-library entry or pre-built release, then register it:

```bash
claude mcp add apaleo-rate-plan-pp-mcp -- apaleo-rate-plan-pp-mcp
```

Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which apaleo-rate-plan-pp-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   apaleo-rate-plan-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `apaleo-rate-plan-pp-cli <command> --help`.
