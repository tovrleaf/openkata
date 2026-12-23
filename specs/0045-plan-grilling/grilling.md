# Grilling: Grilling by Depth, and shellcheck in make ci

## Spec

- **Should grilling leave a record that `kobo approve` checks?** Yes.
  Without one, a planner can skip grilling, and a resumed session
  cannot see where it stopped. Added requirements 5 and 6, and task 5
- **Should the record be in `spec.md` or in a file of its own?** A
  file of its own, `grilling.md`. The verifier checks the code against
  `spec.md`, and questions and answers there would read as more
  requirements. The verifier does not get `grilling.md`, as with
  `design.md`. Added requirement 7 and a rejected approach
- **Should `kobo approve` check `grilling.md` on every approval?** No,
  only on the first, while the spec is Draft. Grilling comes before
  the first approval. A work item approved before this change has no
  record, and checking it on approving again would make one up.
  Changed requirement 6 and task 5
- **Who ends the grilling?** The planner, when no branch is left
  open, or the user, by saying to stop. An early stop is recorded as
  the last item, with the branches still open. Changed requirement 5
  and task 3
- **What is the new check in `make ci` called?** `scripts`, not
  `shell`. The checks are named for what they check, not for the tool,
  and most are plural nouns. Changed requirements 12–14, task 2 and
  task 4
- **Does grilling cover the `critical-thinking` pass on a design?**
  Yes. Grilling means both passes: the spec with `grill-with-docs`, and
  a Deep spec's design with `critical-thinking`. Only a Deep spec has a
  design. The stop rule and the record cover both. Changed the Story,
  requirements 3 and 5, and task 3
