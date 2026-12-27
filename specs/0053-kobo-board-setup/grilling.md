# Grilling: kobo board setup Makes the Board, and a New Card Is Never Lost

## Spec

- **A saved card ID is not on the board, and no card matches by Spec
  or title. Is it new or deleted?** Both happen. Within 10 minutes of
  the `card` file being written, kobo assumes the card is new, warns
  and creates nothing. After that it assumes the card was deleted and
  creates a new one. Requirement 13 now says so. The user deleted the
  duplicate `0053` card, so it left Out of Scope
- **What does Hours count?** (Added by the user through another
  session.) Only kobo's run. The planning session's time would come
  from session logs that count breaks as work. Added Hours to the
  layout and requirement 16. The planning session's time and tokens
  went to Out of Scope, for a Backlog card. The same message asked
  about control characters in the item list: added requirement 17
- **Does Hours count jobs that ran at once twice?** Yes. Tokens sum
  every task's tokens, so Hours sums every job's time, as `usage.json`
  and the TIME column already do. Hours is work done, not the time
  that passed. Requirement 16 says so
- **Do merged cards get Hours?** Only 0047, 0051 and 0052 have a
  `usage.json` on main. The planner first said six cards, which was
  wrong. The planner sets those three by hand after setup makes the
  field, asking before each. No code. Added to Out of Scope
- **Should the sync skip a field the board does not have, such as
  Hours before setup runs?** No. Only the user's board uses kobo, and
  setup runs right after the merge. A missing field stays an error
  whose message names `kobo board setup`. Spec is written first, so
  it never waits on another field. Requirement 12 says so
- **Is Hours the right name? Why not Duration?** Duration reads as
  the time that passed, but the field sums the jobs' time. Hours names
  only the unit and does not say whose time. Hours with two decimals
  also reads badly for runs of 4 to 78 minutes. The field is now "Run
  time (minutes)", a whole number, after "Token cost (USD)". Run is
  the word of the TIME column and `usage.json`. Requirements 2 and 16
  changed. The items above say Hours, the name at the time

## Risks

- **The list assumes the `card` file's age is the card's age.** It is
  not: `TrySyncCard` writes the file on every sync, and `kobo status
  --watch` syncs once a minute. A deleted card would never come back.
  Requirement 13 now says kobo writes the file only when the ID
  changes. No risk test is needed: the code shows it
- **The create test ran on an empty project five times. Does it prove
  the real board?** It proves that writes to a new ID work before the
  list shows it, which is what the fix needs. The 3 to 5 s lag is a
  friendly case, written as not proved in `create.md`. Only the
  10 minutes of requirement 13 depends on it
- **Does the views test prove the order is ignored on create too?** No:
  the fields given to create were already in the project's order. Only
  the update shows it. Setup compares the fields as a set, so the
  answer does not change the plan
- **The options test ran on options the API made, not on the real
  board's options made on the web page.** Both have 8-character hex
  IDs and the same type. Defended: setup sends the IDs it reads,
  wherever they came from
