# Phase 5: Validate

A fresh agent session is recommended for validation to
avoid builder bias.

1. **Read spec.md** — load requirements and acceptance
   criteria only. Do not read tasks.md or the progress log.

2. **Review the implementation** — read the whole diff of
   the branch (`git diff main...HEAD`). Do not skip files
   that seem unrelated: they are where unchecked changes
   hide.

3. **Write validation-report.md** — Use the template from
   [spec-templates](spec-templates.md):
   - Check each requirement against the implementation
   - Verify out-of-scope items were not built
   - Note any issues found
   - List every change that no requirement covers under
     **Beyond the Spec**, and say it was not checked. For
     each, suggest a follow-up spec, its own pull request, or
     accepting it. An accepted change still needs a code
     review

4. **Report** — show the validation report to the user.
   If issues are found, the feature returns to Phase 4
   for fixes. The user decides what happens to each change
   beyond the spec.
