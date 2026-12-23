# shellcheck 0.9.0 in the pull request build

**Assumption.** The pull request build has an older shellcheck than
the host. Once the fixes are in, it reports no warning that the
host's 0.12.0 does not, so the `scripts` check passes there too.

**What I ran**, on 2026-12-21:

- The image README of `actions/runner-images`, for Ubuntu 24.04,
  which is `ubuntu-latest`. It lists `shellcheck 0.9.0-1`
- Docker could not reach its registry on this host. So I downloaded
  the release binary, `shellcheck-v0.9.0.darwin.x86_64.tar.xz`, into
  the scratchpad and ran it at `-S warning` on every tracked `.sh`
  file, before the fixes:

```bash
shellcheck -S warning -f gcc $(git ls-files '*.sh')
```

**What came back.**

| File                          | Rule   | 0.9.0 | 0.12.0 |
| ----------------------------- | ------ | ----- | ------ |
| `scripts/worktree.sh`         | SC1010 | 10    | 10     |
| `infra/create-hosted-zone.sh` | SC2034 | 1     | 1      |
| `scripts/security-accept.sh`  | SC2337 | 0     | 1      |

0.9.0 has no SC2337, which came in a later release. It reported no
warning that 0.12.0 did not.

**What it means.** **Passed.** On these files 0.9.0 finds only what
0.12.0 finds. The fixes that make 0.12.0 pass make 0.9.0 pass too.
The fixes add `'do'` and a process substitution, which 0.9.0 has long
parsed. I did not run 0.9.0 on the fixed files, because the
approval covered only the run above. The pull request build runs
0.9.0 on them, and the spec lists that under Checked by Hand.
