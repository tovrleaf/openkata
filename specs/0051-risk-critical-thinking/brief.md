Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and
follow it.

The idea, in the user's words:

Use the critical-thinking skill in kobo-plan's risk steps, for Standard and Deep specs.

The user's words: "My original idea was to use also the skill critical-thinking. Is it used anywhere? In Risks and risk tests?" Today it is used only in kobo-plan step 6, on a Deep spec's design.md. The spec-planner profile lists it as optional. Standard specs never meet it, and neither do the risk steps.

1. Step 4, finding the risks: after the risk list is written, critical-thinking argues the strongest case that the plan assumes something nobody listed. This matters most when the answer is "None."
2. Step 5, risk tests: for each result, critical-thinking asks whether the test really proves the assumption or only a friendly case of it. Example from spec 0038: a usage limit could not be reached, so the test built one from the CLI's messages.

Expected files: .agents/skills/kobo-plan/SKILL.md, profiles/spec-planner/spec-planner.md (it says "Optional: critical-thinking"; distributable, so CHANGELOG and version per AGENTS.md), and web/docs/architecture/kobo.md where it describes planning and risk tests. Check whether kobo approve should check anything new, and keep it out if not needed.

The user agreed this is a Quick spec. Follow AGENTS.md, HERDR.md and the kobo-plan skill.
