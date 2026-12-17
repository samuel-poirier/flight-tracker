#!/usr/bin/env python3
"""Write fixture calendars for the 1024x600 fit check. Not a real roster."""

import sys
from datetime import datetime, timedelta
from zoneinfo import ZoneInfo

TZ = ZoneInfo("America/Toronto")


def stamp(when):
    return when.astimezone(ZoneInfo("UTC")).strftime("%Y%m%dT%H%M%SZ")


def event(uid, summary, start, end, description=""):
    lines = [
        "BEGIN:VEVENT",
        f"UID:{uid}",
        f"DTSTART:{stamp(start)}",
        f"DTEND:{stamp(end)}",
        f"SUMMARY:{summary}",
    ]
    if description:
        lines.append(f"DESCRIPTION:{description}")
    lines.append("END:VEVENT")
    return "\r\n".join(lines)


def calendar(events):
    body = ["BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//flight-tracker//fit//EN"]
    body.extend(events)
    body.append("END:VCALENDAR")
    return "\r\n".join(body) + "\r\n"


def main():
    kind = sys.argv[1]
    now = datetime.now(TZ).replace(minute=0, second=0, microsecond=0)
    if kind == "empty":
        start = now - timedelta(days=3)
        text = calendar([
            event("fit-dentist@example.com", "Dentist", start, start + timedelta(hours=1)),
        ])
        sys.stdout.write(text)
        return
    if kind != "worst":
        raise SystemExit("usage: fit_month.py worst|empty")

    # The two soonest flights are the long cards. Later trips fill the month.
    first = now + timedelta(hours=3)
    second = now + timedelta(hours=10)
    three = now + timedelta(days=2)
    landed = now - timedelta(days=4)
    opened = now + timedelta(days=6)
    events = [
        event("fit-card-a@example.com", "YUL-SJD AC9999", first, first + timedelta(hours=5)),
        event("fit-card-b@example.com", "PBI-SJD TS1885", second, second + timedelta(hours=5)),
        event("fit-three-a@example.com", "YUL-GIG AC9998", three, three + timedelta(hours=10)),
        event(
            "fit-three-b@example.com",
            "GIG-PVR PD1234",
            three + timedelta(days=1, hours=2),
            three + timedelta(days=1, hours=8),
        ),
        event(
            "fit-three-c@example.com",
            "PVR-YUL AC1001",
            three + timedelta(days=3, hours=4),
            three + timedelta(days=3, hours=10),
            "Delayed 45m",
        ),
        event("fit-landed-a@example.com", "YUL-EZE AC2001", landed, landed + timedelta(hours=11)),
        event(
            "fit-landed-b@example.com",
            "EZE-YUL AC2002",
            landed + timedelta(days=2),
            landed + timedelta(days=2, hours=11),
        ),
        event("fit-open@example.com", "YUL-MCO AC3300", opened, opened + timedelta(hours=4)),
    ]
    sys.stdout.write(calendar(events))


if __name__ == "__main__":
    main()
