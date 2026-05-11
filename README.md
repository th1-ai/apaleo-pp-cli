# apaleo-pp-cli

Typed Go CLIs + MCP servers for the [apaleo](https://apaleo.com) open hospitality platform — generated via [Printing Press](https://printingpress.dev/) from apaleo's public OpenAPI specs.

Three CLIs in one repo, one per apaleo API surface, covering **109 endpoints** total. Each is a standalone Go module under `cli/` with its own README, Makefile, and binary outputs.

Printed by [@PiersThackray](https://github.com/PiersThackray) (DigiGrowthAgency).

## Layout

| Path | What | Endpoints |
|---|---|---|
| [`cli/apaleo-booking/`](cli/apaleo-booking/) | Reservations, bookings, arrivals, occupancy, drift. Mirrors the apaleo Booking API; SQLite mirror + FTS5; transcendence commands (`arrival-sweep`, `occupancy`, `drift`, `actionable`). | 71 |
| [`cli/apaleo-inventory/`](cli/apaleo-inventory/) | Properties, units, unit groups, attributes. Portfolio-wide overviews, config drift, dry-run-safe bulk unit ops. | 18 |
| [`cli/apaleo-rate-plan/`](cli/apaleo-rate-plan/) | Rate plans, rates, policies, companies, services, codes. Portfolio rate grid, policy coverage audit, promo/corporate code review. | 20 |

## Why three CLIs, not one

Same rationale as our [opera-cloud-cli](https://github.com/th1-ai/opera-cloud-cli) split: merging all three apaleo API surfaces into one binary causes resource-name collisions (e.g. multiple `create`, `list`, `update` commands across booking, inventory, and rate-plan). One binary per surface matches apaleo's own functional boundaries and keeps each command tree navigable for both humans and agents.

## Install

Each CLI installs independently. Recommended path — installs both the binary and the matching agent skill in one shot:

```bash
npx -y @mvanhorn/printing-press install apaleo-booking
npx -y @mvanhorn/printing-press install apaleo-inventory
npx -y @mvanhorn/printing-press install apaleo-rate-plan
```

For CLI only (no skill), append `--cli-only`.

### Build from source

Requires Go 1.26 or later.

```bash
cd cli/apaleo-booking && go build -o $HOME/go/bin/apaleo-booking-pp-cli ./cmd/apaleo-booking-pp-cli/
cd cli/apaleo-inventory && go build -o $HOME/go/bin/apaleo-inventory-pp-cli ./cmd/apaleo-inventory-pp-cli/
cd cli/apaleo-rate-plan && go build -o $HOME/go/bin/apaleo-rate-plan-pp-cli ./cmd/apaleo-rate-plan-pp-cli/
```

Each module also produces an `*-pp-mcp` binary for the MCP server. See each subdir's README for full details.

## Auth

All three CLIs share apaleo's OAuth 2.0 client-credentials flow. Create a client at the [apaleo developer portal](https://apaleo.com/developers/) and export:

```bash
export APALEO_CLIENT_ID=...
export APALEO_CLIENT_SECRET=...
```

## License

Apache 2.0 — see [LICENSE](LICENSE).
