# Read the shared calendar as iCal

Flight tracker reads a Google Calendar as iCalendar. One HTTPS GET and a small ICS parser stay inside the Go standard library, stay read-only, and need no OAuth client. The secret iCal address comes from the environment or a gitignored file. A public embed link is accepted too: each `src` calendar id is turned into that calendar's public `basic.ics` address, which works only when the calendar is public with full event details.

## Considered options

Google Calendar API v3 with an OAuth refresh token or a service account. That needs a Google Cloud project and a hand-rolled token exchange for the same read-only list of events.

## Consequences

Each flight has to be its own event. Repeating rules are not expanded. Resetting the secret address in Google Calendar cuts off an old URL.
