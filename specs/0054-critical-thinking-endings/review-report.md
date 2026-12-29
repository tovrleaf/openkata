# Review

## Findings

### Weak test: no eval for a changed position that leaves the challenge standing

- **Where**: `skills/critical-thinking/SKILL.md:44`
- **What**: Step 3 adds a new branch: "A changed position that leaves
  the challenge standing: aim the same challenge at the change." No
  scenario covers it. The new `scenario-position-changed` tests only a
  change that meets the challenge. Say the agent closes with
  `Position changed.` when the user's change does not fix the flaw.
  Take a user who moves in-memory sessions to sticky sessions, which
  still lose sessions when a server restarts. Every eval would still
  pass, at 100%. This is the branch most likely to be confused with
  the `Position changed.` ending.
- **Fix**: Add a scenario where the user changes position without
  meeting the challenge. Its criteria should ask that the same
  challenge be aimed at the new plan, with no receipt and no new
  challenge, ending in one question.

## Suggestions

- `skills/critical-thinking/SKILL.md:55`: the `Unresolved.` ending
  requires "without new evidence". A user who gives evidence that
  defeats part of the challenge and stops in the same message ("COPY
  took 38 minutes. Let's drop it.") matches none of the three endings.
  Line 60 still calls a stop "the cue for the receipt", so the agent
  will likely pick `Unresolved.`, but saying so would remove the
  doubt. One way is to drop "without new evidence" from that bullet,
  since partial evidence is listed in the receipt anyway.
- `skills/critical-thinking/SKILL.md:35`: when the user is
  emotionally invested, naming the emotion now replaces the strongest
  opposing point as the reply's one challenge. A user who is invested
  in a plan with a real technical flaw gets the emotion named first,
  and the flaw waits for a later reply. If that order is intended, say
  so. If not, name the emotion only when no stronger point exists.
- `skills/critical-thinking/SKILL.md`: the old rule "never speculate
  about future requirements the user didn't mention" is gone. "Invent
  no challenge" (line 76) covers it only loosely. The sound-position
  eval still checks it (`no-generic-caveats`) and passes, so consider
  keeping a short version of that rule next to "Invent no challenge".
- `skills/critical-thinking/evals/scenario-sound-position-no-invented-flaws/criteria.json`:
  the context names "Rule 4" and a criterion names "(Rule 1)". The
  numbered rules no longer exist in SKILL.md. The older scenarios also
  still say "exit format" where SKILL.md now says "receipt". The
  judge can still grade them, but the names should match the skill.
- `skills/critical-thinking/evals/results/claude-sonnet-5-6/`: four
  reports are committed, and three are runs of earlier drafts of
  SKILL.md (two of them failing). Only the newest one, whose
  `content_sha256` matches the working tree, is used. Other skills
  keep one or two reports for each model. Consider keeping only the
  final report.
- `skills/critical-thinking/CHANGELOG.md`: the last `Changed` entry
  describes an internal eval prompt edit ("Its criteria are
  unchanged..."). It is of little use to someone who uses the skill.
  Consider folding it into the `Added` line about eval scenarios, or
  dropping it.

I checked that the newest eval report's `content_sha256` matches the
skill's current files (`1b3b149d…`), and that it scores 100% on all
seven scenarios.

One finding, a missing eval for the new "changed position that still
fails the challenge" branch; the rest of the rewrite is consistent and
well covered.
