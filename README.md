# Flight tracker

A one-page board for the next two flights. It reads a shared Google Calendar, keeps the events whose titles are flights, and shows two cards: route, flight number, Toronto times, duration, and a live countdown. The heading is the configured name.

Times on the page are America/Toronto. The page refreshes every minute. There are no third-party dependencies.

## Demo

No calendar credentials required:

```bash
go run ./cmd/flight-tracker --demo
```

Open `127.0.0.1` port `8080`. `--demo` serves a built-in example: one flight already in the air, one later flight, and a few events the board ignores (a layover, a past flight, a non-flight).

## Connect the shared calendar

The board uses the calendar's secret address in iCal format. That URL is read-only. Anyone who has it can read the whole calendar, so treat it like a password and do not commit it.

1. On a computer, open Google Calendar.
2. Open Settings, then under **Settings for my calendars** choose the shared calendar that has the flights.
3. Open **Integrate calendar**.
4. Next to **Secret address in iCal format**, reveal the address and copy it.
5. Put it in the environment, not in a file that gets committed. The address is an https URL on `calendar.google.com` that ends in `basic.ics`.

```bash
export FLIGHT_TRACKER_ICS_URL='<the secret address>'
go run ./cmd/flight-tracker
```

Google documents the same address in [Sync your calendar with another computer application](https://support.google.com/calendar/answer/37648?hl=en). If the secret address is hidden, the calendar owner copies it from their own settings. If it leaks, use **Reset** on that setting and update the environment variable.

A local file works instead of a URL. It does not refresh from Google until the file changes:

```bash
export FLIGHT_TRACKER_ICS_FILE=/path/to/calendar.ics
go run ./cmd/flight-tracker
```

`.env` is gitignored. `.env.example` lists the variables with placeholders.

## Configuration

Flags override the environment variables of the same name.

- `FLIGHT_TRACKER_ICS_URL` or `--ics-url`: secret iCal address. Use https.
- `FLIGHT_TRACKER_ICS_FILE` or `--ics-file`: local `.ics` file. Used instead of the URL when both are set.
- `FLIGHT_TRACKER_DEMO` (`1`, `true`, or `yes`) or `--demo`: built-in example. Wins over the file and the URL.
- `FLIGHT_TRACKER_NAME` or `--name`: heading on the board. Default `Flights`.
- `FLIGHT_TRACKER_ADDR` or `--addr`: listen address. Default `:8080`.
- `FLIGHT_TRACKER_CACHE_TTL` or `--cache-ttl`: how long a fetched calendar is reused. Default `5m`.

One source is required. With none of demo, file, or URL, the process exits before it listens.

## What the board shows

A flight title is the whole event summary: origin, destination, and a flight number, like `YUL-CUN 1884` or `CUN-YUL TS1885`. The parser accepts extra spaces, any letter case, `-`, `–`, `—`, or `/`, and an optional 2 or 3 letter airline prefix. Anything else is ignored, including all-day layovers.

A card is shown when the flight has not landed yet. A flight that has already departed, and has not arrived, stays on the board as **In the air** and is first, because cards are ordered by departure. The countdown then runs to arrival. Before departure it runs to departure. At most two cards are shown. Two flights that leave at the same instant are ordered by flight number, then origin, destination, and calendar id. An arrival exactly at the current time has landed and drops off.

City names come from a small built-in list. An unknown airport code still shows, with a blank city line.

Repeating calendar rules are not expanded. Each flight should be its own timed event. Cancelled events are skipped. The fetched calendar is cached in memory. If a refresh fails, the previous events stay up and the next request tries again. The page itself reloads every minute, so "in the air" updates even while the calendar is cached.

`GET /api/flights` returns the same two flights as JSON. `GET /healthz` returns `ok` when the process is up. It does not check the calendar.

The page has no login. It shows a personal schedule, so keep the port on a private network. Errors never include the calendar URL.

Why this is iCal rather than the Google Calendar API is recorded in [docs/adr/0002-read-calendar-as-ical.md](docs/adr/0002-read-calendar-as-ical.md).

## Docker

```bash
docker build -t flight-tracker .
docker run --rm -p 8080:8080 --env-file .env flight-tracker
```

Pass `--demo` as the command to run the example: `docker run --rm -p 8080:8080 flight-tracker --demo`.

## Develop

[just](https://github.com/casey/just) runs the local commands:

```bash
just dev
just verify
just fix
```

`just dev` serves the built-in example. `just verify` fails when `gofmt` would change a file, then runs `go vet`, `go test -race`, and `scripts/check.sh`. `just fix` runs `gofmt -w`, `markdownlint-cli2 --fix`, and `typos --write-changes`.

CI runs the Go build, vet, and test in the `test` job of `.github/workflows/pr.yml`. `scripts/check.sh` is the markdown lint, spell check, and link check. It needs Node (`npx`), [typos](https://github.com/crate-ci/typos), and [lychee](https://github.com/lycheeverse/lychee).

Agents follow [AGENTS.md](AGENTS.md). This repository is under the MIT License in `LICENSE`.
