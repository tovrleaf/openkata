# The `grep` without a pipe

**Assumption.** In `scripts/security-accept.sh`, feeding the second
`grep` from a process substitution silences SC2337 and finds the same
entries as the pipe.

**What I ran**, on 2026-12-21, with shellcheck 0.12.0. On a copy of
the script I replaced

```bash
  if grep -A1 -xF -- "- id: ${id}" "${baseline}" \
    | grep -qxF "  path: ${path}"; then
```

with

```bash
  if grep -qxF "  path: ${path}" \
    < <(grep -A1 -xF -- "- id: ${id}" "${baseline}"); then
```

and ran `shellcheck -S warning` on it. Then I ran both forms, under
`pipefail`, on a baseline with two entries, `"A"` with `"x.md"` and
`"B"` with `"y.md"`.

**What came back.** shellcheck printed nothing. Both forms gave the
same answer for each pair:

| id    | path     | pipe | process substitution |
| ----- | -------- | ---- | -------------------- |
| `"A"` | `"x.md"` | yes  | yes                  |
| `"A"` | `"y.md"` | no   | no                   |
| `"B"` | `"y.md"` | yes  | yes                  |
| `"C"` | `"x.md"` | no   | no                   |

**What it means.** **Passed.** The task uses the replacement above.
