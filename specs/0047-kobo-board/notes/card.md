# Risk: Writing a Card

Tested on 2026-12-23 on the real board, with the user's permission for
this one card, through `gh api graphql` and the user's login. Result:
**passed** for creating a card, setting its fields, and archiving and
restoring it.

## What ran

1. A query for the project's fields read the IDs of Status, Depth,
   Start date, Spec and Branch. It also read the IDs of the options of
   Status and Depth. Option IDs are short hex strings, such as `d8bb544c` for
   Planning
2. `addProjectV2DraftIssue` with the project ID, the title
   `0047 · Spec Numbers from a Branch, and a Board That kobo Keeps` and
   a one-line body. It returned the item `PVTI_lAHOAAKZgc4Bw520zhUXRrs`
3. One `updateProjectV2ItemFieldValue` for each field, with the value
   shaped by its type:

   | Field | Value |
   |---|---|
   | Status | `{singleSelectOptionId: "d8bb544c"}` (Planning) |
   | Depth | `{singleSelectOptionId: "7515a9f1"}` (Deep) |
   | Start date | `{date: "2026-12-23"}` |
   | Spec | `{number: 47}` |
   | Branch | `{text: "feature/0047-kobo-board"}` |

4. A query on the item read back its type and its field values

## What came back

Each call succeeded. The item is a `DRAFT_ISSUE`. Its field values
were what was sent: Title, Status Planning, Depth Deep, Start date
2026-12-23, Spec 47 and Branch `feature/0047-kobo-board`. The `·` in
the title came through as sent.

## What it means for the plan

- A draft card takes one call to create and one call for each field.
  A sync that writes only the fields that differ (req 13) keeps the
  calls few
- kobo must read the field and option IDs by name, as step 1 did, and
  can keep them for the length of one command
- The item ID is what later calls need. kobo finds it by the Spec
  field (req 10)
- This card stays on the board as the card of work item 0047. Once
  0047 is built, kobo finds it by its Spec field and takes it over
- The board shows Created and Updated as "None yet" on a draft card.
  GitHub fills those built-in fields only for issues and pull
  requests, though the API gives the draft's `createdAt` and
  `updatedAt`. No call can set them. Start date and Merged are the
  dates kobo keeps

## Archive and restore

With the user's permission, `archiveProjectV2Item` archived the same
card: `isArchived` became true, and the card still had its 6 field
values. `unarchiveProjectV2Item` restored it right away, with the same
values: Planning, Deep, 2026-12-23, 47 and `feature/0047-kobo-board`.
So a withdrawn spec's card can be archived and keep its fields
(req 15, 23)
