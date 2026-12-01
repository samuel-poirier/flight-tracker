# Sign in to the Calendar API with a desktop client

The optional Google Calendar API mode uses a Desktop app OAuth client and a paste-back step. The device-code flow for limited-input devices cannot request `calendar.readonly`, so a one-time browser approval is required. The browser is sent to `http://127.0.0.1`, which fails on the phone on purpose, and the resulting address is pasted into the board. A refresh token is stored locally. The iCal feeds remain available when this mode is off.

## Considered options

The OAuth device-code flow. It does not allow the calendar read-only scope, so the board could not use it.
