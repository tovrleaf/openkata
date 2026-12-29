# Validation: critical-thinking: Clear Endings and One Statement of Each Rule

## Requirements Check

- [x] R1 Each reply has exactly one ending. While the discussion goes
      on, the reply ends with one question, not an order, a summary or
      reassurance. When the discussion is over, the reply is the
      receipt alone: verified by
      `skills/critical-thinking/SKILL.md:66-73`
- [x] R2 The receipt starts with `Tested:`. Each bullet gives an angle
      and why it failed or held, and the receipt lists every angle,
      including parts that fell: verified by `SKILL.md:80-83` and the
      three examples at `SKILL.md:85-109`
- [x] R3 There are three results: `Position holds.`,
      `Position changed.` followed by the new position, and
      `Unresolved.` followed by the open point: verified by
      `SKILL.md:49-57` and the examples at `SKILL.md:85-109`
- [x] R4 Only the user ends a discussion as unresolved, and holding
      ground has no round limit: verified by `SKILL.md:63-64`
- [x] R5 After `Position changed.`, the reply has no new challenge:
      verified by `SKILL.md:71-73` ("no new challenge and no
      question")
- [x] R6 Pushback without new evidence keeps the same challenge,
      which may be sharpened, with no new one added. A changed
      position that leaves the challenge standing gets the same
      challenge: verified by `SKILL.md:40-45`
- [x] R7 On partial defeat, the reply names the part that fell and
      goes on with the part that stands, and ends with a question:
      verified by `SKILL.md:46-47` together with `SKILL.md:68-70`
- [x] R8 An untested assumption can be the one challenge and is never
      an extra one: verified by `SKILL.md:31-33`
- [x] R9 A sound position gets the receipt alone, ending
      `Position holds.`, and no challenge is invented. Its bullets give
      the angles checked against the user's constraints: verified by
      `SKILL.md:74-76`, `SKILL.md:71` ("the receipt and nothing
      else") and `SKILL.md:80-82`
- [x] R10 Naming the user's emotional investment is that reply's one
      challenge, and its question asks whether the emotion is signal
      or noise: verified by `SKILL.md:35-38`. Because there is only
      one challenge per reply (`SKILL.md:30,34-35`), the argument
      waits for the next reply
- [x] R11 Each rule is stated once, where the agent acts on it. "One
      challenge" appears once (`SKILL.md:30`), and quoting the user's
      words appears once (`SKILL.md:33`). The Tone and Boundaries
      sections, which repeated rules, are gone. NEVER keeps only
      three rules that appear nowhere else (`SKILL.md:111-116`)
- [x] R12 `SKILL.md` has 116 lines, fewer than 117. Its sections are
      Workflow, Every reply ends one way, Receipt and NEVER, and each
      holds a rule: verified by `wc -l` and `grep '^## '`
- [x] R13 The description adds the sentence about closing a challenge
      when the user concedes, changes position or stops: verified by
      `SKILL.md:11-13`
- [x] R14 `scenario-position-changed`, `scenario-partial-defeat` and
      `scenario-user-stops-unresolved` each have `task.md`,
      `criteria.json` and `scenario.json`, and their weights add up to
      100. Their tasks and criteria match the behavior the spec
      describes: verified by reading
      `skills/critical-thinking/evals/scenario-*/` and summing
      `max_score`
- [x] R15 The only old file the diff changes is
      `scenario-sound-position-no-invented-flaws/task.md`, which gains
      exactly "The developer asked you to push back on it." (line 17).
      No old `criteria.json` is in the diff: verified by the
      `diff --git` headers of `/job/diff.patch`
- [x] R16 Neither `SKILL.md` nor the scenarios name kobo or this
      repository: `grep -niE 'kobo|openkata|open kata'` over them
      finds nothing
- [x] R17 `CHANGELOG.md` has an entry under `## [Unreleased]` for the
      new endings, the partial-defeat rule and the cleanup, and the
      frontmatter version stays `1.0.0`: verified by
      `skills/critical-thinking/CHANGELOG.md:3-27` and `SKILL.md:15`
- [x] AC: The `claude-sonnet-5-6` eval report covers all seven
      scenarios and has `pass: true`:
      `evals/results/claude-sonnet-5-6/2026-12-29T132657.json` (agent
      `claude-sonnet-5-6`, judge `claude-opus-5-5`, 100%, every
      scenario at 100). The verify step committed it in eb88227,
      after the last change to the skill in 5bef5ae. In
      `/job/ci.md`, `measurements ok` shows its `content_sha256`
      matches the current files
- [x] AC: `make ci` passes: verified by `/job/ci.md`, where all
      eleven checks are ok
- [x] Commit messages match the code. 5bef5ae says step 4 now states
      the line after each result (`SKILL.md:53-57`) and the receipt
      fences are marked `text` (`SKILL.md:85,93,102`). 10744c6 says
      the sound-position task asks for push back with its criteria
      unchanged, which matches the diff. The line counts in earlier
      messages (115, 112) are from before later commits changed the
      file

## Out of Scope Verified

- Confirmed: `kobo-plan` was not changed. No file under
  `.agents/skills/kobo-plan` is in the diff
- Confirmed: the "find the strongest point and weigh the evidence"
  card was not built. `SKILL.md` adds no rule for weighing evidence
- Confirmed: the release was not made. The version is still `1.0.0`,
  and no quality, token or security file is in the diff
- Confirmed: fixing `single-disagreement` and `ends-with-question`
  was not taken on as a goal of its own. No old criteria changed

## Issues Found

- None

## Beyond the Spec

- `specs/0054-critical-thinking-endings/` planning and run files:
  `brief.md`, `grilling.md`, `notes/` (drafts and baselines),
  `review-report.md`, `validation-report.md` and `usage.json`. Not
  checked. Suggest: accept, as records of the process
- Three earlier `claude-sonnet-5-6` eval reports
  (`2026-12-29T120542.json` and `121135.json` at 94.4% and failing,
  `124524.json` at 97.9%). Not checked. Suggest: accept, as the run's
  history

The work item meets all 17 requirements and every acceptance criterion.
The eval report passes at 100% over seven scenarios, and `make ci` passes.
