# Risk test: fetch over SSH from a kobo pane

Run on 2026-12-26 in the planner pane of this work item, in Herdr
(`HC_TERMINAL_ID` set), with git 2.54.0. `origin` is
`git@github.com:tovrleaf/openkata.git`, and `~/.ssh/config` gives
`github.com` an `IdentityFile` and `AddKeysToAgent yes`.

## What would prove it wrong

The fetch waits on a prompt, or fails, when kobo runs it with no
terminal input.

## What ran

```bash
GIT_TERMINAL_PROMPT=0 git fetch -q origin main </dev/null
SSH_AUTH_SOCK= GIT_TERMINAL_PROMPT=0 git fetch -q origin main </dev/null
SSH_AUTH_SOCK= GIT_TERMINAL_PROMPT=0 \
  GIT_SSH_COMMAND="ssh -o BatchMode=yes" git fetch -q origin main </dev/null
```

## What came back

- With the agent: exit 0 in about 5 s. `origin/main` is `978b099`
- With no agent: exit 0, no prompt. ssh read the key file itself
- With no agent and `BatchMode=yes`: exit 0 in about 3 s

## What it means

**Passed.** The fetch works from a kobo pane as the user. A key with a
passphrase and no agent would make ssh ask on the terminal, which
`GIT_TERMINAL_PROMPT=0` does not stop. So the sync sets
`GIT_SSH_COMMAND="ssh -o BatchMode=yes"` when the user set neither
`GIT_SSH_COMMAND` nor `core.sshCommand`. Then ssh fails, not waits.
With this setup, `BatchMode` changes nothing. Requirement 1 says so
