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
- `FLIGHT_TRACKER_AUTH=google` or `--auth=google`: read events with the Google Calendar API and your own Google account. This wins over a file and over either URL.
- `FLIGHT_TRACKER_ICS_FILE` or `--ics-file`: local `.ics` file. This wins over either URL.
- `FLIGHT_TRACKER_EMBED_URL` or `--embed-url`: Google Calendar embed link. This wins over a direct iCal URL.
- `FLIGHT_TRACKER_ICS_URL` or `--ics-url`: secret iCal address, or an embed link. An embed link here is treated as `FLIGHT_TRACKER_EMBED_URL`. Use https for a direct address.
- `FLIGHT_TRACKER_NAME` or `--name`: heading on the board. Default `Flights`.
- `FLIGHT_TRACKER_ADDR` or `--addr`: listen address. Default `:8080`.
- `FLIGHT_TRACKER_CACHE_TTL` or `--cache-ttl`: how long a fetched calendar is reused. Default `5m`.

One source is required. With none of demo, file, embed, or iCal URL, the process exits before it listens.

An embed link can list several calendars (`src` more than once). Their events are merged, and the same event id is kept once. If any one of those feeds fails, the board shows the error and no flights, rather than a partial list.

## Google Calendar API

Use this on a headless display, such as a Raspberry Pi Zero, when you want the API instead of an iCal feed. It is off unless `FLIGHT_TRACKER_AUTH=google`.

Google's device-code flow cannot request calendar read access, so sign-in is a one-time browser approval and a paste-back.

### Google Cloud setup

1. Open [Google Cloud Console](https://console.cloud.google.com/) and create a project.
2. Enable the Google Calendar API: APIs and Services, Library, Google Calendar API, Enable.
3. Configure the OAuth consent screen: APIs and Services, OAuth consent screen. Choose External. Add the scope `https://www.googleapis.com/auth/calendar.readonly`. Add your Google account as a test user.
4. Create credentials: APIs and Services, Credentials, Create credentials, OAuth client ID, application type Desktop app. Copy the client id and client secret into the environment. Do not commit them.

While the consent screen's publishing status is **Testing**, Google expires refresh tokens after 7 days and the board asks you to sign in again. To keep the token, publish the app: OAuth consent screen, Publishing status, **In production**. The app stays unverified for this sensitive scope. That is fine for personal use. The consent screen shows a warning. You can continue past it.

### Sign in from a phone

```bash
export FLIGHT_TRACKER_AUTH=google
export GOOGLE_CLIENT_ID='<client id>'
export GOOGLE_CLIENT_SECRET='<client secret>'
export GOOGLE_CALENDAR_ID=primary
export FLIGHT_TRACKER_TOKEN_FILE=/var/lib/flight-tracker/google-token.json
go run ./cmd/flight-tracker
```

`GOOGLE_CALENDAR_ID` defaults to `primary`. For a shared calendar, use its calendar id. The program path-escapes it, including `@`.

The page and the terminal show a Google sign-in link. The redirect is `http://127.0.0.1:1` unless you set `FLIGHT_TRACKER_OAUTH_REDIRECT`. Desktop app clients allow that loopback address.

1. On your phone, open the flight tracker page.
2. Tap **Sign in with Google** and approve calendar access.
3. The browser then tries to open 127.0.0.1 and fails. That is expected.
4. Copy the full address from the address bar.
5. Go back to the flight tracker page and paste it. A bare code works too.

The refresh token is stored in the token file with permissions `0600`. The directory is `0700`. The access token stays in memory and is refreshed before it expires. If Google says the token was revoked, the file is removed and the sign-in page comes back.

`flight-tracker auth` does the same paste step in the terminal and then exits.

### Raspberry Pi Zero

Build a binary the Pi Zero can run:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=6 go build -o flight-tracker ./cmd/flight-tracker
```

Copy it to the Pi and keep the token file on persistent storage. An example systemd unit:

```ini
[Unit]
Description=Flight tracker
After=network-online.target

[Service]
EnvironmentFile=/etc/flight-tracker.env
ExecStart=/usr/local/bin/flight-tracker --auth=google --token-file /var/lib/flight-tracker/google-token.json
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

Sign in once after the service is up, from a phone on the same network.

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
