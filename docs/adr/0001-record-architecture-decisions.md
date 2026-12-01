# Record architecture decisions

We record a decision as an ADR in `docs/adr/` when it is hard to reverse, surprising without the context, and the result of a real trade-off. The code stays the source of truth for what the system does. An ADR records why. This starter includes this first ADR so the bar is visible before the first product decision.

Number files `0001-slug.md` and up. Copy `docs/adr/template.md`. When a decision changes, write a new ADR that names the old approach under Considered options, then delete the old file. Git keeps the history.

## Considered options

A long template with required Status, Context, Decision, and Consequences sections. Empty sections collect in every file. A short record is enough, and optional sections stay only when they earn the space.

## Consequences

Agents and humans share one place to look for why. A choice that fails the bar does not get a file. Superseding by replacement keeps the directory to decisions that are still in force.
