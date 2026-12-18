# Risk: The Toolchain in a VM

Tested on 2026-12-15 and 2026-12-16 with msb 0.8.5 on an arm64 Mac.
The base was the eval snapshot `okeval-claude-code-7488edbc336a`:
node:22.23.5 with Claude Code 2.1.337. Result: **passed, after
three changes to the plan**.

## The snapshot

The node image already has `git` 2.39.5 and Python 3.11.2. The
toolchain adds Go and `templ`:

| Step | Time |
|---|---|
| Go 1.26.1 from `go.dev/dl`, unpacked to `/usr/local/go` | 8 s |
| `go install github.com/a-h/templ/cmd/templ@v0.3.1001` | 35 s |
| Snapshot built, from start to end | 45 s |

The VM is `aarch64`, so the Go download uses `dpkg
--print-architecture` to pick the archive.

## A job

The job got the files at `HEAD` from `git archive` (4.4 MB, no
`.git`), with the network denied except DNS, `proxy.golang.org` and
`sum.golang.org`:

| Command | Time | Result |
|---|---|---|
| `go mod download` | 8 s | every module fetched |
| `templ generate ./cmd/openkata-web/templates/` | under 1 s | ok |
| `go build ./...` | 12 s | ok |
| `go vet ./...` | 2 s | ok |
| `go test ./...` | 4 s | all pass |
| `curl -f https://example.com` | | blocked with 403 |

Modules are fetched on every job, because the snapshot holds no
module cache. It costs about 8 seconds a job, so a cache can wait.

## What failed first, and the fixes

1. **An allowed domain was blocked.** With `--net-default deny` and
   `--net-rule allow@proxy.golang.org`, TCP connected, but msb reset
   the TLS handshake after the client hello. `curl`, Go and Node all
   failed, and so did an allowed `api.anthropic.com`. The rules
   worked only once msb's TLS proxy was on. `--secret` turns it on,
   which is why evals and risk test 3 worked. `--tls-intercept`
   turns it on without a secret. So every job with network rules
   needs `--tls-intercept`. The job for `make ci` has no secret, so
   it would have had no network
2. **The compiler ran out of memory.** A VM gets 512 MB and 1 CPU by
   default. Compiling the AWS SDK was killed. With `--memory 4G
   --cpus 4` every step passed. Two jobs at once then need about
   8 GB of the host's memory
3. **`templ` versions differ.** `go.mod` names `templ` v0.3.1020, but
   the pull request build installs v0.3.1001, and `templ generate`
   warns. This was already so before spec 0038. `make ci` should run
   the version that `go.mod` names, so CI, `kobo` and a laptop agree

With the TLS proxy on, a blocked site gets a 403 page from the proxy.
A check must use `curl -f` or look at the status, since plain `curl`
exits 0 on a 403.

## Commands

```sh
msb run -q -d --from-snapshot <snapshot> --name <job> \
  --net-default deny \
  --net-rule allow@dns,allow@proxy.golang.org,allow@sum.golang.org \
  --tls-intercept --memory 4G --cpus 4 --max-duration 1800s \
  -- sleep 1800
```
