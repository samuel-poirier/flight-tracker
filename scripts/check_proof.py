#!/usr/bin/env python3
"""Check that a pull request body has a filled Proof section.

CI passes the body in the PR_BODY environment variable. Locally, pass a
file path, or pipe the body on stdin.

The check enforces shape. A human still judges whether the proof is true.
When a heading is repeated, the last copy is the one that is checked.
"""

from __future__ import annotations

import os
import re
import sys

SENTINEL = "FILL_ME"
ATTESTATION = "I did not merge."
CI_URL = re.compile(
    r"https://github\.com/[\w.-]+/[\w.-]+/"
    r"(?:actions(?:/runs/\d+)?|pull/\d+/checks)\b"
)
H2 = ("## Summary", "## Proof", "## Agent attestation")
H3 = (
    "### What was tested",
    "### Commands and output",
    "### CI run",
    "### UI evidence",
    "### Risk and rollback",
    "### Checklist",
)
MIN_CHARS = 12
MIN_ATTESTATION = 40


def load_body() -> str:
    if len(sys.argv) > 1:
        with open(sys.argv[1], encoding="utf-8") as handle:
            return handle.read()
    if "PR_BODY" in os.environ:
        return os.environ["PR_BODY"]
    return sys.stdin.read()


def heading_body(text: str, heading: str) -> str | None:
    """Return the text under the last copy of heading, or None if absent."""
    level = len(heading) - len(heading.lstrip("#"))
    lines = text.splitlines()
    start = None
    for index, line in enumerate(lines):
        if line.strip() == heading:
            start = index + 1
    if start is None:
        return None

    collected: list[str] = []
    in_fence = False
    for line in lines[start:]:
        stripped = line.strip()
        if stripped.startswith("```"):
            in_fence = not in_fence
            collected.append(line)
            continue
        if not in_fence and stripped.startswith("#"):
            current = len(stripped) - len(stripped.lstrip("#"))
            if current <= level and stripped[current : current + 1] == " ":
                break
        collected.append(line)
    return "\n".join(collected).strip()


def compact_length(text: str) -> int:
    return len(re.sub(r"\s+", "", text))


def split_fences(text: str) -> tuple[str, list[str]]:
    """Return text outside fences, and the body of each fence."""
    outside: list[str] = []
    fences: list[str] = []
    current: list[str] = []
    in_fence = False
    for line in text.splitlines(keepends=True):
        if line.strip().startswith("```"):
            if in_fence:
                fences.append("".join(current))
                current = []
            in_fence = not in_fence
            continue
        if in_fence:
            current.append(line)
        else:
            outside.append(line)
    if current:
        fences.append("".join(current))
    return "".join(outside), fences


def main() -> int:
    body = load_body().replace("\r\n", "\n").replace("\r", "\n")
    errors: list[str] = []

    if not body.strip():
        errors.append("pull request body is empty")

    outside, _ = split_fences(body)
    if SENTINEL in outside:
        errors.append(f"body still contains {SENTINEL}; replace every placeholder")

    sections: dict[str, str] = {}
    for heading in (*H2, *H3):
        found = heading_body(body, heading)
        if found is None:
            errors.append(f"missing heading '{heading}'")
            continue
        sections[heading] = found
        floor = MIN_ATTESTATION if heading == "## Agent attestation" else MIN_CHARS
        if compact_length(found) < floor:
            errors.append(f"section '{heading}' is too short to count as filled")

    commands = sections.get("### Commands and output", "")
    if commands:
        cmd_outside, cmd_fences = split_fences(commands)
        if not cmd_fences:
            errors.append(
                "Commands and output must include a fenced block of the commands you ran"
            )
        elif compact_length(cmd_outside) < MIN_CHARS and all(
            not fence.strip() or fence.strip() == SENTINEL for fence in cmd_fences
        ):
            errors.append(
                "Commands and output is still the placeholder; paste the real run"
            )

    ci = sections.get("### CI run", "")
    if ci and not CI_URL.search(ci):
        errors.append(
            "CI run must link to a GitHub Actions run "
            "or the pull request checks page"
        )

    attestation = sections.get("## Agent attestation", "")
    if attestation and ATTESTATION not in attestation:
        errors.append(
            f"Agent attestation must include the sentence '{ATTESTATION}'"
        )

    if re.search(r"(?m)^- \[ \]", body):
        errors.append("every checklist item must be checked (- [x])")
    checked = re.findall(r"(?m)^- \[[xX]\] .+", body)
    if len(checked) < 5:
        errors.append("checklist needs at least 5 completed items")

    if errors:
        print("Proof section check failed:", file=sys.stderr)
        for error in errors:
            print(f"- {error}", file=sys.stderr)
        return 1

    print("Proof section is filled.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
