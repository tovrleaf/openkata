# Risk test: minting the token in Go

Run on 2026-12-21, on the host.

## What ran

A small program used only Go's standard library. It read the app's
private key, `~/.config/openkata/github-app.pem`, which is PKCS#1. It
signed a JWT with RS256. The JWT had `iat` one minute back, `exp` nine
minutes ahead and `iss` the app ID. The program asked
`GET /repos/{owner}/{repo}/installation` for the installation. Then it
traded the JWT for a token with
`POST /app/installations/{id}/access_tokens`. It printed the token's
length only.

## What came back

For both `tovrleaf/openkata` and `tovrleaf/kobo-app-test`: installation
195569546, a token that expires one hour later, and the permissions
`contents: write`, `metadata: read` and `pull_requests: write`.

## What it means

**Passed.** kobo needs no new dependency. Only the app ID goes in the
settings: kobo finds the installation from `origin`. The key parser
should take PKCS#1 and PKCS#8, since GitHub's keys are PKCS#1 today.
