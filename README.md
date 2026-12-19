# Flight tracker

A board for the next two flights, plus the pairings those flights belong to. It reads a shared Google Calendar, keeps the events whose titles are flights, and shows two cards: route, flight number, Toronto times, duration, and a live countdown. The month and the timeline group the same flights into trips that leave home and come back. The heading is the configured name.

Times on the page are America/Toronto. The page refreshes every minute. The headless server has no third-party dependencies. The full-screen desktop window is a separate module and uses [Wails v2](https://github.com/wailsapp/wails/tree/v2.17.3). See [Desktop on a Raspberry Pi](docs/raspberry-pi-desktop.md).

## Demo

No calendar credentials required:

```bash
go run ./cmd/flight-tracker --demo
```

Open `127.0.0.1` port `8080`. `--demo` serves a built-in example for the current month: a landed turn, a same-day turn, a three-leg trip with a delayed return, an overnight, and an open pairing that has not come home. An all-day layover and a non-flight are in the file too, and the board ignores them. Nothing in the example is a real roster. The next two cards are whichever of those flights have not landed yet.

## Connect the shared calendar

The public embed link works when you do not have the secret iCal address. It looks like `https://calendar.google.com/calendar/embed?src=...&ctz=...`. Set `FLIGHT_TRACKER_EMBED_URL` to that whole link, or put the same link in `FLIGHT_TRACKER_ICS_URL`. The program reads each `src` calendar id and fetches that calendar's public `basic.ics` feed.

That public feed works only when the calendar is shared publicly with full event details. In Google Calendar, open Settings, choose the calendar, then **Access permissions**. Turn on **Make available to public** and choose **See all event details**. If it is public as free/busy only, Google hides the titles (they show up as Busy) and no flights match. The board says so when every event is titled Busy.

You can use the secret address in iCal format instead. That URL is read-only and works without making the calendar public. Anyone who has it can read the whole calendar, so treat it like a password and do not commit it.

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

- `FLIGHT_TRACKER_DEMO` (`1`, `true`, or `yes`) or `--demo`: built-in example. This wins over every other source.
- `FLIGHT_TRACKER_ICS_FILE` or `--ics-file`: local `.ics` file. This wins over either URL.
- `FLIGHT_TRACKER_EMBED_URL` or `--embed-url`: Google Calendar embed link. This wins over a direct iCal URL.
- `FLIGHT_TRACKER_ICS_URL` or `--ics-url`: secret iCal address, or an embed link. An embed link here is treated as `FLIGHT_TRACKER_EMBED_URL`. Use https for a direct address.
- `FLIGHT_TRACKER_NAME` or `--name`: name in the page title. Default `Flights`.
- `FLIGHT_TRACKER_HOME` or `--home`: airport a pairing leaves and returns to. Three letters. Default `YUL`.
- `FLIGHT_TRACKER_ADDR` or `--addr`: listen address. Default `:8080`.
- `FLIGHT_TRACKER_CACHE_TTL` or `--cache-ttl`: how long a fetched calendar is reused. Default `5m`.

One source is required. With none of demo, file, embed, or iCal URL, the process exits before it listens.

An embed link can list several calendars (`src` more than once). Their events are merged, and the same event id is kept once. If any one of those feeds fails, the board shows the error and no flights, rather than a partial list.

## What the board shows

A flight title is one of three shapes. A route is the whole summary, like `YUL-CUN 1884` or `CUN-YUL TS1885`, with extra spaces, any letter case, `-`, `–`, `—`, or `/`, and an optional 2 or 3 letter airline prefix. A manual title looks like `Flight 1885 from LIR to YUL` or `Flight AC 1862 from LIR to YUL`. A Gmail title looks like `Flight to Montréal (1885)` or `Flight to Montréal (AC 1862)`, and the origin is the trailing airport code on the event location, such as `Liberia LIR`. A location that does not end in an airport code is ignored on a route or a manual title. Anything else is ignored, including all-day layovers.

The same flight can be on the calendar twice. The board keeps one copy. The key is the flight number without leading zeros, the origin, and the departure date at the origin airport. A missing carrier, Air Canada, Jazz, and any other code are the same flight. The clock on the card is the record whose start zone matches that airport, then a record with a named time zone, then a manual title, then the earlier calendar id. When two starts differ by more than a minute, the process logs a warning and still shows the flight.

Each of the next two home-board cards carries a QR code for the English Air Canada flight-status page. The link always uses `c=AC`. The card still shows the carrier written in the title, or only the number when the title had none. The code is drawn in the page as an SVG. The month and the timeline do not show it. A card that cannot build the link says why in one line.

A card is shown when the flight has not landed yet. A flight that has already departed, and has not arrived, stays on the board as **In the air** and is first, because cards are ordered by departure. The countdown then runs to arrival. Before departure it runs to departure. At most two cards are shown. Two flights that leave at the same instant are ordered by flight number, then origin, destination, and calendar id. An arrival exactly at the current time has landed and drops off.

City names come from a small built-in list. An unknown airport code still shows, with a blank city line.

Repeating calendar rules are not expanded. Each flight should be its own timed event. Cancelled events are skipped. The fetched calendar is cached in memory. If a refresh fails, the previous events stay up and the next request tries again. The page itself reloads every minute, so "in the air" updates even while the calendar is cached.

`GET /api/flights` returns the same two flights as JSON. A card with a status link includes `statusUrl`. `GET /healthz` returns `ok` when the process is up. It does not check the calendar.

## Pairings

`/` is still the next two flights. `/calendar` is the month. `/timeline` is the list. `/settings` shows the board name and home airport. A rail on the left links the four views and shows the home airport. On the month, the month name and the previous and next arrows sit above the grid. On the month, the timeline, and Settings, about a minute with no tap, click, or key returns to `/`. Settings has an Exit app button only in the desktop window. See [Exit the window](docs/raspberry-pi-desktop.md#exit-the-window).

A pairing starts when a flight leaves the home airport and ends on the flight that lands there again. It can have any number of legs. Times and calendar days use America/Toronto.

The month grid starts on Monday. Each pairing is one bar from the Toronto date it leaves until the Toronto date its last flight arrives. A bar that runs past Sunday continues on the next row. Today is marked. Previous and next sit beside Month, and a horizontal swipe changes the month too. Tap a bar and the pairing opens as a fullscreen overlay over the month grid, with the legs, the status, and a Close control at the top; Up and Down buttons on the right edge scroll it, and Escape closes it. The page scrolls vertically when the month or the overlay is taller than the screen.

The timeline draws each pairing as one track. Home is marked at an end that is the home airport. Each leg shows its flight number, Toronto times, and duration. The gap between legs is a layover when both are on the same Toronto date, or a night count when the next leg leaves on a later date. A delayed leg uses its own colour. Tap a pairing for the same leg cards. The badge is Landed, On time, Delayed, or Open. Large Up and Down buttons sit on the right of the Timeline and page the list when a drag is awkward.

How flights are grouped:

1. All-day events, cancelled events, and titles that are not a flight are ignored. An all-day "Layover …" event stays off the board.
2. The rest are ordered by departure, then flight number, origin, destination, and calendar id.
3. A flight that leaves home opens a pairing. Later flights stay in it while each one departs from the airport where the previous one arrived. The flight that arrives home closes it. Two trips back to back are separate, including when the next one leaves later the same day.
4. A same-day gap is a layover. Its length is the time from arrival to the next departure. A gap that reaches a later Toronto date is an overnight. The night count is the number of calendar dates between those instants, not a 24 hour wait, so an arrival at 23:50 and a departure at 00:20 the next date is one night. A daylight-saving change does not change the count.
5. A pairing that has left home and has no flight back yet is open. The badge stays Open even if a leg was delayed. The delayed leg still shows its own delay.
6. A flight that does not leave home, and does not continue the pairing already open, starts its own pairing. That covers a leading leg before the first trip from home, and a leg that skips to another airport. If a later connecting leg arrives home, that pairing closes. It is drawn with the others. The "from home" count does not include it.

A delay is read from the event description, not the title. The description matches `delayed 45m` or `delayed by 2 hours`. The match is case-insensitive. The title stays the route only, so the existing title rules do not change. The event's start and end stay the times on the board. The delay is not added on top of them.

Clocks on every view are America/Toronto. A leg that arrives on a later Toronto date shows `+1` (or more) on the arrival time.

The page has no login. It shows a personal schedule, so keep the port on a private network. Errors never include the calendar URL.

Why this is iCal rather than the Google Calendar API is recorded in [docs/adr/0002-read-calendar-as-ical.md](docs/adr/0002-read-calendar-as-ical.md).

## Docker

```bash
docker build -t flight-tracker .
docker run --rm -p 8080:8080 --env-file .env flight-tracker
```

Pass `--demo` as the command to run the example: `docker run --rm -p 8080:8080 flight-tracker --demo`.

## Deploy to a Raspberry Pi Zero

Build on the development machine, then copy the binary to the Pi. `just` with no arguments runs `build-pi`. That target is the original Raspberry Pi Zero and Zero W: 32-bit ARMv6, `GOOS=linux`, `GOARCH=arm`, `GOARM=6`, and `CGO_ENABLED=0`. The binary is static, so the Pi does not need Go. `just build-pi2` is for a Raspberry Pi Zero 2 W running a 64-bit OS (`linux/arm64`). `just build-pi-all` builds both.

A 64-bit Zero 2 W can use the published release instead of a local build. The assets are `flight-tracker-linux-arm64` and `flight-tracker-desktop-linux-arm64`, plus `SHA256SUMS`. See [Release](docs/raspberry-pi-desktop.md#release).

On the Pi, `cat /proc/device-tree/model` prints the board, for example `Raspberry Pi Zero W Rev 1.1` or `Raspberry Pi Zero 2 W Rev 1.0`. `uname -m` is the other check: `armv6l` means the ARMv6 build, `aarch64` means `just build-pi2`, and `armv7l` (a 32-bit OS on a Zero 2 W) means the ARMv6 build.

| What you see | Command |
| --- | --- |
| Raspberry Pi Zero or Zero W, or `armv6l` | `just build-pi` |
| Raspberry Pi Zero 2 W with `aarch64` | `just build-pi2` |
| Raspberry Pi Zero 2 W with `armv7l` | `just build-pi` |
| Not sure which model | `just build-pi-all` |

HTML templates and the demo calendar are compiled into the binary, so the Pi only needs that file. A local calendar file is not inside the binary. If you set `FLIGHT_TRACKER_ICS_FILE` or `--ics-file`, copy the `.ics` file as well and point the setting at the path on the Pi. Calendar fetches over HTTPS use the Pi's CA certificates. Raspberry Pi OS already includes the `ca-certificates` package.

The development machine needs Go 1.27, the version in `go.mod`, and [just](https://github.com/casey/just):

```bash
curl --proto '=https' --tlsv1.2 -sSf https://just.systems/install.sh | bash -s -- --to ~/.local/bin
```

`~/.local/bin` must be on `PATH`. Then:

```bash
just build-pi
```

The binary is `bin/flight-tracker-linux-armv6`. For the Zero 2 W on a 64-bit OS, `just build-pi2` writes `bin/flight-tracker-linux-arm64`. `just build-pi-all` writes both. `just clean` deletes `bin/`.

Copy the binary, mark it executable, and run it. `pi@raspberrypi.local` below is a placeholder, not a real host:

```bash
scp bin/flight-tracker-linux-armv6 pi@raspberrypi.local:flight-tracker
ssh pi@raspberrypi.local chmod +x flight-tracker
```

On the Pi, the flags and environment variables in [Configuration](#configuration) are unchanged. One source is required. The listen address is still `FLIGHT_TRACKER_ADDR` or `--addr`, default `:8080`, which is every interface.

```bash
export FLIGHT_TRACKER_ICS_URL='<the secret address>'
./flight-tracker
```

To check the board before a calendar is configured:

```bash
./flight-tracker --demo
```

From another computer on the same private network, open `http://raspberrypi.local:8080`. The page has no login. It shows a personal schedule, so keep the port on a private network.

For `just build-pi2`, copy `bin/flight-tracker-linux-arm64` the same way.

That headless binary is also the fallback when a full-screen window does not fit on the Pi. The window itself, which does not listen on a port, is documented in [Desktop on a Raspberry Pi](docs/raspberry-pi-desktop.md).

## Develop

[just](https://github.com/casey/just) runs the local commands:

```bash
just dev
just verify
just fix
```

`just` with no arguments runs `build-pi`. Copying that binary to a Pi is described in [Deploy to a Raspberry Pi Zero](#deploy-to-a-raspberry-pi-zero). `just dev` serves the built-in example. `just build-desktop` builds the native desktop window. `just verify` fails when `gofmt` would change a file, then runs `go vet`, `go test -race` (including the desktop module), and `scripts/check.sh`. `just fix` runs `gofmt -w`, `markdownlint-cli2 --fix`, and `typos --write-changes`.

CI runs the Go build, vet, and test in the `test` job of `.github/workflows/pr.yml`. `scripts/check.sh` is the markdown lint, spell check, and link check. It needs Node (`npx`), [typos](https://github.com/crate-ci/typos), and [lychee](https://github.com/lycheeverse/lychee).

Agents follow [AGENTS.md](AGENTS.md). This repository is under the MIT License in `LICENSE`.
