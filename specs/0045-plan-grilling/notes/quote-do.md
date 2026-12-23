# Quoting `do`

**Assumption.** Writing `herdr-app 'do'` instead of `herdr-app do`
silences SC1010, and `herdr-app` gets the same arguments.

**What I ran**, on 2026-12-21, with shellcheck 0.12.0, on a copy of
`scripts/worktree.sh` in the scratchpad:

```bash
sed -i '' "s/herdr-app do /herdr-app 'do' /g" worktree.sh
shellcheck -S warning worktree.sh
bash -n worktree.sh
awk 'length > 80' worktree.sh | wc -l
```

To compare the arguments, a function stood in for `herdr-app` and
printed each one in brackets:

```bash
herdr-app() { printf '[%s]' "$@"; echo; }
herdr-app do space.select '{"id":"x"}'
herdr-app 'do' space.select '{"id":"x"}'
```

**What came back.** The `sed` changed 10 lines and left no
`herdr-app do`. shellcheck printed nothing, `bash -n` passed, and no
line was over 80 characters. Both calls printed
`[do][space.select][{"id":"x"}]`.

**What it means.** **Passed.** The fix is the one `sed` above, and
the lines stay within the bash style rule's 80 characters.
