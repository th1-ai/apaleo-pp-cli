---
name: pp-apaleo-inventory
description: "First apaleo Inventory CLI. Portfolio-wide overviews, config drift detection, and dry-run-safe bulk unit ops that the web UI cannot do. Trigger phrases: `list all my apaleo properties`, `check apaleo config drift`, `apaleo brand rollup`, `bulk import apaleo units`, `find apaleo unit by name`, `use apaleo-inventory`, `run apaleo-inventory`."
author: "DigiGrowthAgency"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - apaleo-inventory-pp-cli
---

# apaleo Inventory — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `apaleo-inventory-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer:
   ```bash
   npx -y @mvanhorn/printing-press install apaleo-inventory --cli-only
   ```
2. Verify: `apaleo-inventory-pp-cli --version`
3. Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH`.

If the `npx` install fails before this CLI has a public-library category, install Node or use the category-specific Go fallback after publish.

If `--version` reports "command not found" after install, the install step did not put the binary on `$PATH`. Do not proceed with skill commands until verification succeeds.

Mirrors all 18 Inventory endpoints, syncs properties, units, unit groups, and attributes into a local SQLite store with FTS5, then layers on transcendence commands like portfolio-overview, config-drift, and brand-rollup that require local joins no SDK or no-code wrapper offers. Auto-paginates list endpoints and supports --dry-run on every mutation.

## When to Use This CLI

Use this CLI for anything cross-property: portfolio-wide audits, brand rollups, config consistency checks, bulk unit onboarding. For one-property edits, the apaleo web UI is usually faster. For reservations/bookings/blocks/groups, use apaleo-booking-pp-cli.

## Unique Capabilities

These capabilities aren't available in any other tool for this API.

### Portfolio operations
- **`portfolio-overview`** — One row per property with status, unit count, brand, country — replacing N UI tabs for chain operators.

  _Agents managing >2 properties get one structured view instead of N round-trips._

  ```bash
  apaleo-inventory-pp-cli portfolio-overview --agent
  ```
- **`config-drift`** — Group properties by brand and flag mismatched currency, timezone, country, or terms across siblings.

  _Surfaces silent config divergence before customer-visible failure._

  ```bash
  apaleo-inventory-pp-cli config-drift --by brand --agent
  ```
- **`brand-rollup`** — Properties grouped by brand with unit count, country breakdown, status mix, archive count.

  _Weekly brand KPI snapshot for revenue/marketing leads._

  ```bash
  apaleo-inventory-pp-cli brand-rollup --agent
  ```

### Catalog quality
- **`attribute-coverage`** — For each unit attribute, count units that have it; ranked to surface under-tagged categories.

  _One call vs O(N) calls for portfolio-wide attribute analysis._

  ```bash
  apaleo-inventory-pp-cli attribute-coverage --json
  ```

### Audit
- **`action-audit`** — Surface every property currently archived (or recently archived/cloned/reset) with metadata.

  _Compliance / audit trail without manually opening N property pages._

  ```bash
  apaleo-inventory-pp-cli action-audit --since 90d --agent
  ```

### Agent-native plumbing
- **`actionable`** — Filter properties or units by which actions[] are currently allowed (SetLive, Archive, Reset).

  _Agents stop guessing which property actions will be accepted._

  ```bash
  apaleo-inventory-pp-cli actionable --type property --action SetLive --json
  ```

### Local state that compounds
- **`unit-search`** — Offline FTS5 across unit name, code, description, attributes — faster than API textSearch.

  _Sub-second lookups for agent workflows that need unit selection._

  ```bash
  apaleo-inventory-pp-cli unit-search 'kingsize sea view' --json
  ```

## Command Reference

**inventory** — Manage inventory

- `apaleo-inventory-pp-cli inventory properties-by-id-delete` — Use this endpoint to delete a property and all related data: transactional, setup. The property must be in 'Test'...
- `apaleo-inventory-pp-cli inventory properties-by-id-get` — Get a property by id.<br>You need to be authorized (no particular scope required)
- `apaleo-inventory-pp-cli inventory properties-by-id-head` — Check if a property exists by id.<br>You need to be authorized (no particular scope required)
- `apaleo-inventory-pp-cli inventory properties-by-id-patch` — Here's a list of allowed operations: - Replace Name - Add, replace and remove Description - Replace CompanyName -...
- `apaleo-inventory-pp-cli inventory properties-count-get` — Return total count of properties<br>You need to be authorized (no particular scope required)
- `apaleo-inventory-pp-cli inventory properties-get` — Get the list of properties.<br>You need to be authorized (no particular scope required)
- `apaleo-inventory-pp-cli inventory properties-post` — Use this call to create a new property.<br>You must have at least one of these scopes: 'properties.create,...
- `apaleo-inventory-pp-cli inventory property-actions-by-id-archive-put` — Use this endpoint to archive an existing live property This operation set the IsArchived flag to true<br>You must...
- `apaleo-inventory-pp-cli inventory property-actions-by-id-clone-post` — Use this call to clone a specific property. This operation creates a new property with inventory and rate plans from...
- `apaleo-inventory-pp-cli inventory property-actions-by-id-reset-put` — Use this endpoint to delete all transactional data related to some test property This operation deletes all...
- `apaleo-inventory-pp-cli inventory property-actions-by-id-set-live-put` — Use this endpoint to move an existing test property to live This operation changes the property status to...
- `apaleo-inventory-pp-cli inventory types-countries-get` — Returns a list of ISO country codes that could be used to create properties.<br>You need to be authorized (no...
- `apaleo-inventory-pp-cli inventory unit-actions-by-id-archive-put` — Archive the specific unit. This action makes unit unavailable for all operations and cannot be undone.<br>You must...
- `apaleo-inventory-pp-cli inventory unit-attributes-by-id-delete` — Deletes unit attribute<br>You must have at least one of these scopes: 'unitattributes.delete, setup.manage'.
- `apaleo-inventory-pp-cli inventory unit-attributes-by-id-get` — Get unit attribute by id<br>You must have at least one of these scopes: 'unitattributes.read, setup.read, setup.manage'.
- `apaleo-inventory-pp-cli inventory unit-attributes-by-id-head` — Check if a unit attribute exists<br>You must have at least one of these scopes: 'unitattributes.read, setup.read,...
- `apaleo-inventory-pp-cli inventory unit-attributes-by-id-patch` — Here's a list of allowed operations: - Replace / Remove Description<br>You must have at least one of these scopes:...
- `apaleo-inventory-pp-cli inventory unit-attributes-get` — Get unit attribute list<br>You must have at least one of these scopes: 'unitattributes.read, setup.read, setup.manage'.
- `apaleo-inventory-pp-cli inventory unit-attributes-post` — Use this call to create a new unit attribute.<br>You must have at least one of these scopes: 'unitattributes.create,...
- `apaleo-inventory-pp-cli inventory unit-groups-by-id-delete` — Use this call to delete a unit group.<br>You must have at least one of these scopes: 'unitgroups.delete, setup.manage'.
- `apaleo-inventory-pp-cli inventory unit-groups-by-id-get` — Get a unit group by id.<br>You must have at least one of these scopes: 'unitgroups.read, setup.read, setup.manage'.
- `apaleo-inventory-pp-cli inventory unit-groups-by-id-head` — Check if a unit group exists by id.<br>You must have at least one of these scopes: 'unitgroups.read, setup.read,...
- `apaleo-inventory-pp-cli inventory unit-groups-by-id-put` — Use this call to modify a unit group.<br>You must have at least one of these scopes: 'unitgroups.manage, setup.manage'.
- `apaleo-inventory-pp-cli inventory unit-groups-count-get` — Returns number of unit groups matching the filter criteria<br>You must have at least one of these scopes:...
- `apaleo-inventory-pp-cli inventory unit-groups-get` — Get the list of unit groups.<br>You must have at least one of these scopes: 'unitgroups.read, setup.read, setup.manage'.
- `apaleo-inventory-pp-cli inventory unit-groups-post` — Use this call to create a new unit group.<br>You must have at least one of these scopes: 'unitgroups.create,...
- `apaleo-inventory-pp-cli inventory units-bulk-post` — Use this call to create multiple units, following a naming rule.<br>You must have at least one of these scopes:...
- `apaleo-inventory-pp-cli inventory units-by-id-delete` — Use this call to delete a unit.<br>You must have at least one of these scopes: 'units.delete, setup.manage'.
- `apaleo-inventory-pp-cli inventory units-by-id-get` — Get a unit by id.<br>You must have at least one of these scopes: 'units.read, setup.read, setup.manage'.
- `apaleo-inventory-pp-cli inventory units-by-id-head` — Check if a unit exists by id.<br>You must have at least one of these scopes: 'units.read, setup.read, setup.manage'.
- `apaleo-inventory-pp-cli inventory units-by-id-patch` — Here's a list of allowed operations: - Set unit condition - Set unit description - Set unit name - Set unit...
- `apaleo-inventory-pp-cli inventory units-count-get` — Returns number of units matching the filter criteria<br>You must have at least one of these scopes: 'units.read,...
- `apaleo-inventory-pp-cli inventory units-get` — Get the list of units.<br>You must have at least one of these scopes: 'units.read, setup.read, setup.manage'.
- `apaleo-inventory-pp-cli inventory units-patch` — Here's a list of allowed operations: - Set unit condition - Set unit description - Set unit name - Set unit...
- `apaleo-inventory-pp-cli inventory units-post` — Use this call to create a new unit.<br>You must have at least one of these scopes: 'units.create, setup.manage'.


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
apaleo-inventory-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Recipes


### Friday portfolio audit

```bash
apaleo-inventory-pp-cli portfolio-overview --agent --select id,name,status,unitCount,brand,country
```

One row per property; dotted-path --select keeps the response under 1KB for agent context.

### Find brand inconsistencies

```bash
apaleo-inventory-pp-cli config-drift --by brand --json
```

Groups properties by brand and emits a row per property whose currency/timezone/country differs from the brand's majority.

### Pre-validate a bulk unit import

```bash
cat units.json | apaleo-inventory-pp-cli unit bulk --stdin --dry-run --json
```

Run validation against the API without committing; the response carries per-unit conflict reasons.

### Surface under-tagged units

```bash
apaleo-inventory-pp-cli attribute-coverage --json --select attribute,unitsWith,unitsWithout,coveragePercent
```

For each unit attribute, return coverage % across the portfolio.

## Auth Setup

OAuth 2.0 client credentials against identity.apaleo.com. Scopes required: properties.read|manage, units.read|manage, unit-groups.read|manage, setup.manage. Set APALEO_CLIENT_ID and APALEO_CLIENT_SECRET, then run apaleo-inventory-pp-cli auth login.

Run `apaleo-inventory-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  apaleo-inventory-pp-cli inventory properties-by-id-delete mock-value --agent --select id,name,status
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
apaleo-inventory-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
apaleo-inventory-pp-cli feedback --stdin < notes.txt
apaleo-inventory-pp-cli feedback list --json --limit 10
```

Entries are stored locally at `~/.apaleo-inventory-pp-cli/feedback.jsonl`. They are never POSTed unless `APALEO_INVENTORY_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `APALEO_INVENTORY_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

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
apaleo-inventory-pp-cli profile save briefing --json
apaleo-inventory-pp-cli --profile briefing inventory properties-by-id-delete mock-value
apaleo-inventory-pp-cli profile list --json
apaleo-inventory-pp-cli profile show briefing
apaleo-inventory-pp-cli profile delete briefing --yes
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

1. **Empty, `help`, or `--help`** → show `apaleo-inventory-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

Install the MCP binary from this CLI's published public-library entry or pre-built release, then register it:

```bash
claude mcp add apaleo-inventory-pp-mcp -- apaleo-inventory-pp-mcp
```

Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which apaleo-inventory-pp-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   apaleo-inventory-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `apaleo-inventory-pp-cli <command> --help`.
