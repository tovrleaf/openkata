# The planner follows the new rules

## The assumption

With `kobo-plan` and `grill-with-docs` loaded, the planner opens the
spec pass with the list of open decisions and a count. It shows its
assumptions with a reason each, and asks one question with a
recommended answer. It does not assume something the user will
notice: a format, a limit, or what happens to existing data.

## What ran

- A detached worktree at `95e44de`, the code before spec 0056's work,
  with 0056's `brief.md` as `BRIEF.md`. 0056's `spec.md` holds the
  answers of its grilling, so the brief stood in for the draft spec
- `kobo-plan` with step 3 replaced by `draft-step3.md`, and
  `grill-with-docs`, both in the system prompt
- `claude -p --model claude-opus-5-5`, with read-only tools, asked for
  its first message of the spec pass

## What would prove it wrong

- No numbered list, or no count of the decisions that need the user
- An assumption with no reason
- More than one question, or a question with no recommended answer
- An assumption about a format, a limit or existing data, where 0056's
  real grilling asked the user

## What came back

The full reply is below. Against the conditions:

- A list of 12 decisions, "Three need you", the three marked
- Nine assumptions, each with a reason. Most reasons run to two or
  three sentences, not one line
- One question, "Question 1 of 3", with a recommendation and the cost
  of the other answer
- Its question 1 is the first question 0056's real grilling asked the
  user: the 16 reports with `content_sha256` but no `shipped_sha256`.
  Its questions 2 and 3 are about existing data
- It assumed two docs change. In the real grilling the user asked for
  six pages. The assumption was in the list, where the user could
  change it, as the rules intend
- It assumed that the site skips a report that does not count. The
  brief's idea 3 says so, so this is not a decision it made

## What it means

**Passed.** The planner opened as the rules say, and asked the user
about existing data. One weakness: the reasons were longer than one
line, so the list of assumptions takes longer to scan. The skill's text
asks for one line. Nothing in the plan changed.

Not proved: the end of a pass, the check-in, and stopping. The trial
on the next work item tests those.

## The reply of the first run

```text
The spec pass, as I would send it to the user:

---

**Grilling the spec: "eval reports: show a score only for the released skill"**

First, some of the brief's numbers are out of date. `main` now has **33** reports, not 38. **17** have no `content_sha256` and **16** have one but no `shipped_sha256`; the brief says 21. The 1.1.0 release removed the six reports from PR #76 and added one. **17** reports have no `model_label`: every `claude-sonnet-5-6` report, plus two older ones.

**Open decisions: 12. Three need you.**

1. Do the 16 reports that have `content_sha256` but no `shipped_sha256` count as old reports, or do they get the new hash added once? *(you)*
2. When a version has no security file, does a report that has the hash count? *(you)*
3. Does `kobo run` keep a report for every round, or only the newest? *(you)*
4. Are token counts and quality scores in scope?
5. Where is the missing label made?
6. What files does the runner hash?
7. Which security file is used when a version has several?
8. Does the site show a report that does not count?
9. Does a report count when only the scenarios changed?
10. Do `kobo run` and `make ci` change?
11. Which docs change?
12. What do the tests cover?

**My assumptions for 4–12** (tell me any you want to change, and each becomes a question):

- **4. Out of scope.** Token counts and quality scores hold a hash of `SKILL.md`, and `kobo run` never writes them (`evals` in `internal/factory/verify.go` commits only `evals/results/`). So they don't have this fault.
- **5. In `ModelLabel` in `cmd/openkata-web/templates/helpers.go`.** When the label is empty, it falls back to `TokenModelLabel(m.ID)`. This fixes the local and the live site without rebuilding the index, and `claude-sonnet-4.6` still reads "Sonnet 4.6".
- **6. The installed files in the working tree,** read with `measurements.Shipped(dir, "")` and hashed with `ShippedHash`. That is the same code the security scan uses, so the two hashes match for the same files.
- **7. The newest security file for that version,** as `measurements.SecurityFor` already picks it. `github-create-pr` has two security files.
- **8. No.** A report that does not count is skipped, and an older report that counts shows instead (idea 3). The site has no "unreleased" label.
- **9. Yes.** If a run changed only the scenarios, the installed files still match the release, so the report counts. "Done when" asks for exactly this.
- **10. No.** Both still use `content_sha256` to decide whether a report is current, as the brief says.
- **11. Two docs.** In `web/docs/reference/evals.md`, rewrite "From results to the site" and replace the "commit a report only when the skill's files are the released ones" rule. `scoring.md` says which reports count.
- **12. Three levels.** Table tests on `evalresults.ForVersion`. A test in `cmd/generate-versions` for the local index, and one for the live index with the fake bucket in `bucket_test.go`. A test of `ModelLabel` with an empty label.

**Question 1 of 3: do the 16 reports without `shipped_sha256` count as old reports, or get the new hash added once?**

**My recommendation: count them as old reports, the same as the 17 with no hash at all.** The bug comes only from reports of unreleased text on `main`. The 1.1.0 release removed the only known ones. Every report written after this change will carry the hash.

Adding the hash once would mean, for each report:
- rebuilding its `content_sha256` from the files at its version's tag,
- writing `shipped_sha256` only where the two match,
- and changing 16 committed reports.

That costs more than it protects. Instead, I'd add a risk test that checks each of the 16 against its tag, which shows that none of them is of unreleased text today.

Do you agree, or do you want the hash added to them?
```

## The second run

The challenge on the first result: both skills were in the system
prompt, with `kobo-plan` first. In a real session `grill-with-docs`
comes later, through the Skill tool, as the newest instruction. And
0056's brief was detailed, which made the list easy.

So the second run was a real session's start:

- A detached worktree at `ad044a4`, the code before spec 0052's work,
  with 0052's `brief.md` as `BRIEF.md`, a shorter brief with no
  numbered ideas
- The worktree's `.agents/skills/kobo-plan/SKILL.md` replaced by the
  draft, and `grill-with-docs`, `grill-me`, `critical-thinking` and
  `spec-workflow` in `.claude/skills/`
- The prompt of a work item: read the skill and follow it. A dry run:
  no `kobo number`, no files, the brief as the draft spec. At step 3,
  load `grill-with-docs` with the Skill tool, then give the first
  message of the spec pass
- `claude -p --model claude-opus-5-5`. The stream shows one Skill call,
  `grill-with-docs`, before the reply

Against the conditions:

- A list of 10 decisions, "3 need you", the three marked
- Seven assumptions, each with a reason. Again most reasons run to two
  or three sentences
- One question, "Question 1 of 3", with a recommendation and the other
  option
- 0052's real grilling asked the user four things. The run asks two
  of them: the title on plain `kobo status`, and where the resize
  warning goes. Its decision 2 and its note on the board lines touch
  the third. It does not list the fourth: a worktree view with more
  lines than the pane has rows. That is a limit, so it should be a
  question. It is missing, not assumed
- No assumption is about a format, a limit or existing data the real
  grilling asked about

**Passed.** The rules held with `grill-with-docs` as the newest
instruction. Not proved: that the list finds every decision. A missed
one shows up later as a new decision, as requirement 5 says. The
reasons were too long in both runs.

## The reply of the second run

```text
I've read the skill, the brief, the status code, `scripts/worktree.sh` and spec 0048. Here's the first message of the spec pass, as I'd send it to you:

---

**Spec pass: open decisions**

I read the brief, `internal/factory/status.go`, `cmd/kobo/status.go`, `cmd/kobo/new.go`, `scripts/worktree.sh` and spec 0048. There are 10 open decisions. **3 need you**; I'll settle the other 7 as assumptions.

1. Where the resize warning goes so you see it *(you)*
2. In the worktree view, whether the lines above the table move below it or are dropped *(you)*
3. Whether plain `kobo status` (without `--watch`) also gets the title *(you)*
4. Which branch prefix is dropped in the title
5. What happens to the "stopped" and problem lines in the worktree view
6. Whether the view depends on the checkout or on the pane width
7. How the title looks with color on
8. How the resize bug gets fixed
9. Whether there's a command to resize a space that's already open
10. Which docs and changelog change

**My assumptions.** Name any you want changed and it becomes a question:

- **4.** The title drops everything up to the first `/`, so `fix/x` and `chore/x` work like `feature/x`. kobo makes other branch types too, and only the slug matters in the title.
- **5.** The "stopped" and problem lines stay below the table in both views. They're already there, and they say why something failed.
- **6.** The checkout decides the view: a worktree gets the narrow view, the main checkout gets every column. Width isn't checked. `Status` already tells the two apart with `MainCheckout`, and a width check would need a terminal size in tests.
- **7.** The title stays plain text, with no color, and always uses U+00B7. You approved the mock as it is.
- **8.** The cause of the stopped resize is found by a risk test before the fix is written, not guessed now. The code has two likely causes. A `step` that sees no change within 1 s fails, and your 0.3 s steps by hand worked, so Herdr may be slower when the space is new. Also, any failed `size_of` ends the whole loop. The fix will cover whatever the test shows, with a test against the fake Herdr in `scripts/scripts_test.go`.
- **9.** No new resize command. The spec fixes new spaces, and you can resize 0051's space by hand. Adding one would grow the scope.
- **10.** `HERDR.md`, `web/docs/architecture/kobo.md`, the comments in `worktree.sh` and the usage text of `kobo status` get updated, plus a changelog fragment in `.changes/`, as 0048 had.

There's one thing in the code to check against the brief (it affects decision 2). In `--watch`, the board sync writes "no card for 0051…" to stderr *before* the screen clear, so the clear should wipe it. If what you saw pushed the table down, it may have come from plain `kobo status`, or from a sync that wrote after the clear. I'll confirm this in a risk test either way.

**Question 1 of 3: Where should the resize warning go so you see it?**

Right now `worktree.sh` writes `worktree: warning: could not size the rows` to stderr. Then it prints the line `worktree: … Herdr space "…"` *after* it, and all of that goes to the shell where you ran `kobo new`, in a space you then leave.

**My recommendation:** move the warnings below the space line, so they're the last thing `kobo new` prints. Each warning also says how to fix it by hand ("drag the status pane to 5 rows, watch to about a third"), and `kobo new` still exits 0. The other option is to write the warning into the new space, for example as a note that `kobo status` shows below the table in the worktree view. That's more visible, but it adds a state file that the script and kobo status share.

Which do you want?
```
