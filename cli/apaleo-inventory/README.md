# apaleo Inventory CLI

**First apaleo Inventory CLI. Portfolio-wide overviews, config drift detection, and dry-run-safe bulk unit ops that the web UI cannot do.**

Mirrors all 18 Inventory endpoints, syncs properties, units, unit groups, and attributes into a local SQLite store with FTS5, then layers on transcendence commands like portfolio-overview, config-drift, and brand-rollup that require local joins no SDK or no-code wrapper offers. Auto-paginates list endpoints and supports --dry-run on every mutation.

Printed by [@PiersThackray](https://github.com/PiersThackray) (DigiGrowthAgency).

## Install

The recommended path installs both the `apaleo-inventory-pp-cli` binary and the `pp-apaleo-inventory` agent skill in one shot:

```bash
npx -y @mvanhorn/printing-press install apaleo-inventory
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press install apaleo-inventory --cli-only
```


### Without Node

The generated install path is category-agnostic until this CLI is published. If `npx` is not available before publish, install Node or use the category-specific Go fallback from the public-library entry after publish.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/apaleo-inventory-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-apaleo-inventory --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-apaleo-inventory --force
```

## Install for OpenClaw

Tell your OpenClaw agent (copy this):

```
Install the pp-apaleo-inventory skill from https://github.com/mvanhorn/printing-press-library/tree/main/cli-skills/pp-apaleo-inventory. The skill defines how its required CLI can be installed.
```

## Authentication

OAuth 2.0 client credentials against identity.apaleo.com. Scopes required: properties.read|manage, units.read|manage, unit-groups.read|manage, setup.manage.

Two ways to authenticate:

1. **Direct token** — set `APALEO_INVENTORY_OAUTH2` to an existing access token (rotate before it expires, typically 1 hour).
2. **Client credentials flow** — set `APALEO_INVENTORY_CLIENT_ID` and `APALEO_INVENTORY_CLIENT_SECRET`, then run `apaleo-inventory-pp-cli auth login` to mint a fresh token.

Get credentials from your Apaleo account at <https://account.apaleo.com>. Verify connectivity with `apaleo-inventory-pp-cli doctor`.

## Quick Start

```bash
# Verify OAuth credentials and API reachability.
apaleo-inventory-pp-cli doctor


# Pull all properties, units, unit-groups, and unit-attributes into the local SQLite store.
apaleo-inventory-pp-cli sync


# One row per property: status, unit count, brand, country.
apaleo-inventory-pp-cli portfolio-overview --agent


# Flag properties whose currency/timezone/country differs from siblings under the same brand.
apaleo-inventory-pp-cli config-drift --by brand --agent


# Offline FTS5 across unit name/code/description.
apaleo-inventory-pp-cli unit-search 'kingsize sea view' --json

```

## Unique Features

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

## Usage

Run `apaleo-inventory-pp-cli --help` for the full command reference and flag list.

## Commands

### inventory

Manage inventory

- **`apaleo-inventory-pp-cli inventory properties-by-id-delete`** - Use this endpoint to delete a property and all related data: transactional, setup.
The property must be in 'Test' status.<br>You must have at least one of these scopes: 'properties.manage, setup.manage'.
- **`apaleo-inventory-pp-cli inventory properties-by-id-get`** - Get a property by id.<br>You need to be authorized (no particular scope required)
- **`apaleo-inventory-pp-cli inventory properties-by-id-head`** - Check if a property exists by id.<br>You need to be authorized (no particular scope required)
- **`apaleo-inventory-pp-cli inventory properties-by-id-patch`** - Here's a list of allowed operations:
- Replace Name
- Add, replace and remove Description
- Replace CompanyName
- Add, replace and remove ManagingDirectors
- Replace CommercialRegisterEntry
- Replace TaxId
- Replace Location
- Add, replace and remove BankAccount
- Replace PaymentTerms
- Set IsTemplate<br>You must have at least one of these scopes: 'properties.manage, setup.manage'.
- **`apaleo-inventory-pp-cli inventory properties-count-get`** - Return total count of properties<br>You need to be authorized (no particular scope required)
- **`apaleo-inventory-pp-cli inventory properties-get`** - Get the list of properties.<br>You need to be authorized (no particular scope required)
- **`apaleo-inventory-pp-cli inventory properties-post`** - Use this call to create a new property.<br>You must have at least one of these scopes: 'properties.create, setup.manage'.
- **`apaleo-inventory-pp-cli inventory property-actions-by-id-archive-put`** - Use this endpoint to archive an existing live property
This operation set the IsArchived flag to true<br>You must have at least one of these scopes: 'properties.manage, setup.manage'.
- **`apaleo-inventory-pp-cli inventory property-actions-by-id-clone-post`** - Use this call to clone a specific property.
This operation creates a new property with inventory and rate plans from the specified property.<br>You must have at least one of these scopes: 'properties.create, setup.manage'.
- **`apaleo-inventory-pp-cli inventory property-actions-by-id-reset-put`** - Use this endpoint to delete all transactional data related to some test property
This operation deletes all transactional data related to the specified property. The property must be in 'Test' status.<br>You must have at least one of these scopes: 'properties.manage, setup.manage'.
- **`apaleo-inventory-pp-cli inventory property-actions-by-id-set-live-put`** - Use this endpoint to move an existing test property to live
This operation changes the property status to 'Live'<br>You must have at least one of these scopes: 'properties.manage, setup.manage'.
- **`apaleo-inventory-pp-cli inventory types-countries-get`** - Returns a list of ISO country codes that could be used to create properties.<br>You need to be authorized (no particular scope required)
- **`apaleo-inventory-pp-cli inventory unit-actions-by-id-archive-put`** - Archive the specific unit.
This action makes unit unavailable for all operations and cannot be undone.<br>You must have this scope: 'setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-attributes-by-id-delete`** - Deletes unit attribute<br>You must have at least one of these scopes: 'unitattributes.delete, setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-attributes-by-id-get`** - Get unit attribute by id<br>You must have at least one of these scopes: 'unitattributes.read, setup.read, setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-attributes-by-id-head`** - Check if a unit attribute exists<br>You must have at least one of these scopes: 'unitattributes.read, setup.read, setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-attributes-by-id-patch`** - Here's a list of allowed operations:
- Replace / Remove Description<br>You must have at least one of these scopes: 'unitattributes.manage, setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-attributes-get`** - Get unit attribute list<br>You must have at least one of these scopes: 'unitattributes.read, setup.read, setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-attributes-post`** - Use this call to create a new unit attribute.<br>You must have at least one of these scopes: 'unitattributes.create, setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-groups-by-id-delete`** - Use this call to delete a unit group.<br>You must have at least one of these scopes: 'unitgroups.delete, setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-groups-by-id-get`** - Get a unit group by id.<br>You must have at least one of these scopes: 'unitgroups.read, setup.read, setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-groups-by-id-head`** - Check if a unit group exists by id.<br>You must have at least one of these scopes: 'unitgroups.read, setup.read, setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-groups-by-id-put`** - Use this call to modify a unit group.<br>You must have at least one of these scopes: 'unitgroups.manage, setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-groups-count-get`** - Returns number of unit groups matching the filter criteria<br>You must have at least one of these scopes: 'unitgroups.read, setup.read, setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-groups-get`** - Get the list of unit groups.<br>You must have at least one of these scopes: 'unitgroups.read, setup.read, setup.manage'.
- **`apaleo-inventory-pp-cli inventory unit-groups-post`** - Use this call to create a new unit group.<br>You must have at least one of these scopes: 'unitgroups.create, setup.manage'.
- **`apaleo-inventory-pp-cli inventory units-bulk-post`** - Use this call to create multiple units, following a naming rule.<br>You must have at least one of these scopes: 'units.create, setup.manage'.
- **`apaleo-inventory-pp-cli inventory units-by-id-delete`** - Use this call to delete a unit.<br>You must have at least one of these scopes: 'units.delete, setup.manage'.
- **`apaleo-inventory-pp-cli inventory units-by-id-get`** - Get a unit by id.<br>You must have at least one of these scopes: 'units.read, setup.read, setup.manage'.
- **`apaleo-inventory-pp-cli inventory units-by-id-head`** - Check if a unit exists by id.<br>You must have at least one of these scopes: 'units.read, setup.read, setup.manage'.
- **`apaleo-inventory-pp-cli inventory units-by-id-patch`** - Here's a list of allowed operations:
- Set unit condition
- Set unit description
- Set unit name
- Set unit unitGroupId
- Set unit maxPersons
- Add unit attribute
- Remove unit attribute<br>You must have at least one of these scopes: 'units.manage, setup.manage'.
- **`apaleo-inventory-pp-cli inventory units-count-get`** - Returns number of units matching the filter criteria<br>You must have at least one of these scopes: 'units.read, setup.read, setup.manage'.
- **`apaleo-inventory-pp-cli inventory units-get`** - Get the list of units.<br>You must have at least one of these scopes: 'units.read, setup.read, setup.manage'.
- **`apaleo-inventory-pp-cli inventory units-patch`** - Here's a list of allowed operations:
- Set unit condition
- Set unit description
- Set unit name
- Set unit unitGroupId
- Set unit maxPersons
- Add unit attribute
- Remove unit attribute<br>You must have at least one of these scopes: 'units.manage, setup.manage'.
- **`apaleo-inventory-pp-cli inventory units-post`** - Use this call to create a new unit.<br>You must have at least one of these scopes: 'units.create, setup.manage'.


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
apaleo-inventory-pp-cli inventory properties-by-id-delete mock-value

# JSON for scripting and agents
apaleo-inventory-pp-cli inventory properties-by-id-delete mock-value --json

# Filter to specific fields
apaleo-inventory-pp-cli inventory properties-by-id-delete mock-value --json --select id,name,status

# Dry run — show the request without sending
apaleo-inventory-pp-cli inventory properties-by-id-delete mock-value --dry-run

# Agent mode — JSON + compact + no prompts in one flag
apaleo-inventory-pp-cli inventory properties-by-id-delete mock-value --agent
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
npx skills add mvanhorn/printing-press-library/cli-skills/pp-apaleo-inventory -g
```

Then invoke `/pp-apaleo-inventory <query>` in Claude Code. The skill is the most efficient path — Claude Code drives the CLI directly without an MCP server in the middle.

<details>
<summary>Use as an MCP server in Claude Code (advanced)</summary>

If you'd rather register this CLI as an MCP server in Claude Code, install the MCP binary first:


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Then register it:

```bash
claude mcp add apaleo-inventory apaleo-inventory-pp-mcp -e APALEO_INVENTORY_OAUTH2=<your-token>
```

</details>

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/apaleo-inventory-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.
3. Fill in `APALEO_INVENTORY_OAUTH2` when Claude Desktop prompts you.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "apaleo-inventory": {
      "command": "apaleo-inventory-pp-mcp",
      "env": {
        "APALEO_INVENTORY_OAUTH2": "<your-key>"
      }
    }
  }
}
```

</details>

## Health Check

```bash
apaleo-inventory-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Config file: `~/.config/apaleo-inventory-pp-cli/config.toml`

Static request headers can be configured under `headers`; per-command header overrides take precedence.

Environment variables:

| Name | Kind | Required | Description |
| --- | --- | --- | --- |
| `APALEO_INVENTORY_OAUTH2` | per_call | Yes (if not using client-credentials login) | OAuth2 access token used as `Authorization: Bearer <token>`. |
| `APALEO_INVENTORY_CLIENT_ID` | login | Alt | OAuth2 client ID, consumed by `auth login` to mint a token. |
| `APALEO_INVENTORY_CLIENT_SECRET` | login | Alt | OAuth2 client secret, consumed by `auth login`. |
| `APALEO_INVENTORY_BASE_URL` | runtime | No | Override the API base URL (defaults to `https://api.apaleo.com`). |
| `APALEO_INVENTORY_CONFIG` | runtime | No | Override the config file path (defaults to `~/.config/apaleo-inventory-pp-cli/config.toml`). |
| `APALEO_INVENTORY_CLI_PATH` | runtime | No | MCP-only: override the path to the companion CLI binary. |
| `APALEO_INVENTORY_FEEDBACK_ENDPOINT` | runtime | No | Opt-in HTTPS endpoint for `feedback --send` uploads. |
| `APALEO_INVENTORY_FEEDBACK_AUTO_SEND` | runtime | No | Set to `true` to auto-send feedback entries when an endpoint is configured. |

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `apaleo-inventory-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $APALEO_INVENTORY_OAUTH2`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

### API-specific

- **401 Unauthorized on every call** — Run 'apaleo-inventory-pp-cli auth login' to refresh the token; the OAuth client_credentials token expires after 1 hour.
- **config-drift returns nothing** — Run 'sync' first — drift detection runs against the local store, not the live API.
- **unit-search returns 'no FTS index'** — Run 'sync' to populate the units_fts virtual table before searching.

---

## Sources & Inspiration

This CLI was built by studying these projects and resources:

- [**apaleo/n8n-nodes-apaleo**](https://github.com/apaleo/n8n-nodes-apaleo) — TypeScript
- [**apaleo/gsheet-addon**](https://github.com/apaleo/gsheet-addon) — TypeScript

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
