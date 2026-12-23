# Review

## Findings

None.

## Suggestions

- `internal/factory/approve.go:64`: the doc comment of `Approve` lists
  what it refuses but leaves out the new `grilling.md` check. It should
  also say that a second approval skips that check.
- `internal/factory/approve.go:133`: when a spec is approved again,
  `grilling.md` is not checked at all. This makes sense for plans
  approved before the file existed. But it also means a Standard spec
  that becomes Deep after its first approval needs no `## Design`
  grilling. The kobo-plan skill says without qualification that
  `kobo approve` refuses a spec without the record. Either say in the
  skill that only the first approval checks it, or check the file
  whenever it exists.
- `internal/factory/approve.go:331`: `grillingSection` does not skip
  fenced code blocks. A `- ` line or a `## ` heading inside a fence
  counts as a list item or a section boundary. This is unlikely in a
  grilling record, and `checkRisks` has the same limitation.
- `scripts/scripts_test.go:365`: the fake shellcheck exits 1 whatever
  it gets. No test checks that only tracked `.sh` files are passed to
  it. A fake that logs its arguments would cover the `git ls-files`
  loop, and it could check that an untracked `.sh` file is left out.
- `internal/factory/approve_test.go:285`: the "approved again without
  the file" subtest ignores the errors from `os.ReadFile` and
  `os.WriteFile`. If they failed, the subtest would test a different
  state than it means to.
- `.changes/0045-plan-grilling.md`: this one branch ships two
  unrelated changes: the shellcheck CI check with its script fixes,
  and plan grilling. Two pull requests would make each one easier to
  review and revert.
- `web/docs/contributing/checks.md`: kobo's VMs skip the `scripts`
  check, so a factory branch can pass `make ci` in the VM and then fail
  in the pull request build. If `shellcheck` were added to the VM
  toolchain in `openkata.yaml`, both would run the same checks.

No blocking findings. The grilling check, the verifier exclusion and
the shellcheck check are correct and tested, and the factory and
scripts tests pass.
