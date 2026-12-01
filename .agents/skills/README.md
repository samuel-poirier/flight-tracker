# Skills

Model-invoked skills for this starter. An agent may pick one up when the description matches, and a human may ask for it by name. The procedure is the `SKILL.md`. This list is the index.

- [plan-change](plan-change/SKILL.md): issue, acceptance criteria, and test seams before coding.
- [tdd](tdd/SKILL.md): red, green, refactor, one behavior at a time.
- [prove-work](prove-work/SKILL.md): fill the Proof section with real output.
- [open-pr](open-pr/SKILL.md): open the pull request with the template and stop.
- [address-review](address-review/SKILL.md): answer review with code and updated proof.
- [debug-ci](debug-ci/SKILL.md): reproduce a red check, then make it green.
- [write-adr](write-adr/SKILL.md): record a hard-to-reverse decision.
- [update-docs](update-docs/SKILL.md): fix docs the change would make false.
- [update-dependencies](update-dependencies/SKILL.md): review a bump and prove it.
- [bootstrap-stack](bootstrap-stack/SKILL.md): add a stack and replace the placeholder test job.

`.claude/skills` and `.cursor/skills` are symlinks to this directory, so those harnesses see the same files.

## Lineage

The shape comes from [Matt Pocock's skills repository](https://github.com/mattpocock/skills). These files are not copies of his skills.

- Frontmatter is `name` and `description`. The description carries the "Use when" trigger, and `disable-model-invocation` is omitted so the agent can reach the skill. See [invocation](https://github.com/mattpocock/skills/blob/main/.agents/invocation.md) and [skill mechanics](https://github.com/mattpocock/skills/blob/main/skills/productivity/writing-for-agents/SKILL-MECHANICS.md).
- Skills stay small and composable, as in the [repository README](https://github.com/mattpocock/skills/blob/main/README.md). His repo groups skills into buckets. This starter keeps one flat set.
- Always-loaded files point at procedures. See [writing for agents](https://github.com/mattpocock/skills/blob/main/skills/productivity/writing-for-agents/SKILL.md).
- `AGENTS.md` is canonical and `CLAUDE.md` is a pointer. That is the workaround in [setup-matt-pocock-skills](https://github.com/mattpocock/skills/blob/main/docs/engineering/setup-matt-pocock-skills.md) for harnesses that read only one of the two files.
- The symlinks match the single-copy install in [link-skills.sh](https://github.com/mattpocock/skills/blob/main/scripts/link-skills.sh), committed in the repo so a clone is already wired.
- `tdd` takes red-before-green, vertical slices, and tests at a public seam from [tdd](https://github.com/mattpocock/skills/blob/main/skills/engineering/tdd/SKILL.md). Refactor stays in the loop here, because this starter teaches red-green-refactor.
- `debug-ci` and `prove-work` take the red-signal loop and the redact-before-paste rule from [diagnosing-bugs](https://github.com/mattpocock/skills/blob/main/skills/engineering/diagnosing-bugs/SKILL.md).
- Proof asks for before-and-after evidence and a rollback story, from [pr](https://github.com/mattpocock/skills/blob/main/skills/engineering/pr/SKILL.md).
- ADRs use the short format and the three-part bar in [ADR-FORMAT.md](https://github.com/mattpocock/skills/blob/main/skills/engineering/domain-modeling/ADR-FORMAT.md).
- `plan-change` is a short spec (problem, seams, out of scope) in the spirit of [to-spec](https://github.com/mattpocock/skills/blob/main/skills/engineering/to-spec/SKILL.md). That skill is user-invoked. This one is model-invoked so an agent starts it when a change has no spec.
