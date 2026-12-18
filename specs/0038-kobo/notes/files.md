# Risk: Files In and Out

Tested on 2026-12-15 with msb 0.8.5 and the eval snapshot
`okeval-claude-code-7488edbc336a` (node:22.23.5, arm64). Result:
**passed**.

## Links and modes

A tar written like Go's `archive/tar` went in with an executable
script and a link. Root unpacked it into `/work` and gave it to
`node`, as the eval runner does. In the VM:

- `scripts/run.sh` kept mode 755 and ran
- `skills/link-skill` stayed a link to `../real/skill`, and reading
  through it worked

As `node`, the test then changed things the way a builder might, and
packed `/work` with `tar -cf`. What came back:

| Path | Sent in | Came back |
|---|---|---|
| `scripts/run.sh` | file, 755 | file, 644 (the builder ran `chmod -x`) |
| `scripts/new.sh` | none | file, 755 |
| `skills/link-skill` | link to `../real/skill` | link to `../real/other` |
| `outside` | none | link to `../../etc/passwd` |

So the VM keeps modes and links both ways, and tar reports both. A
link the builder makes to a path outside the repository comes back
as a link, not as the file it points to. The runner must check it,
as the spec says: any link change stops the run.

Today's `packFiles` sends plain files with no mode, and
`unpackWorkspace` skips links. The task "Files with modes and links"
changes both.

## The git bundle

`git bundle create repo.bundle --all` on this repository:

- **2.7 MB** (2,866,509 bytes), with 96 refs: local branches,
  remote-tracking branches and 76 tags
- Copied into the VM, `git clone` from it as `node` took under a
  second. The clone has 781 commits on `HEAD` and all 76 tags
- The node image has `git`, so the toolchain does not need to add it

A clone names the branches `origin/<name>`. So `make ci` in the VM
needs `BASE=origin/main`, or the job creates a local `main` after the
clone. The bundle carries every remote-tracking branch, so one made
with only `main`, `HEAD` and the tags would be smaller.

## Commands

The script is a scratch file. Its steps, in short:

```sh
git bundle create repo.bundle --all
msb run -q -d --from-snapshot <snapshot> --name <job> \
  --net-default deny --net-rule allow@dns -- sleep 600
msb copy -q in.tar <job>:/tmp/in.tar
msb copy -q repo.bundle <job>:/tmp/repo.bundle
msb exec <job> -- sh -c 'tar -C /work -xf /tmp/in.tar && chown -R node: /work'
msb exec -u node <job> -- sh -c 'git clone -q /tmp/repo.bundle /tmp/clone'
msb exec <job> -- tar -C /work -cf /tmp/out.tar .
msb copy -q <job>:/tmp/out.tar out.tar
```
