# Tasks: Renovate Keeps the Pins Current

Task 1 removes the templ pins that drifted. Task 2 adds the Renovate
settings. Task 3 is the user's.

## Settings confirmed

Checked against the Renovate docs on 2026-12-18:

- A regex manager is a `customManagers` entry with `customType:
  "regex"`. It finds files with `managerFilePatterns`, and names the
  dependency with `depNameTemplate` and `datasourceTemplate`
- The `go` line of `go.mod` does not move by default. A package rule
  for the `gomod` manager, the `go` dependency and the `golang`
  dependency type, with `rangeStrategy: "bump"`, moves it with each new
  Go release
- The `config:recommended` preset gives Go module updates the `fix`
  type. `ignorePresets` drops that preset, so all four groups commit as
  `chore(deps)`
- `prHourlyLimit` and `prConcurrentLimit` are 0, so the four pull
  requests all open in the monthly window

## Tasks

### 1. One templ version
- **Status**: Done
- **Goal**: The deploy workflow and `release-site.md` use the templ
  version of `go.mod`, and `checks.md` names no version
- **Boundary**: `.github/workflows/deploy.yaml`,
  `web/docs/contributing/release-site.md`,
  `web/docs/contributing/checks.md`, a changelog fragment
- **Done when**:
  - The deploy workflow reads the version with `go list -m`, as
    `make ci` does, so it holds no pin
  - `release-site.md` installs templ the same way, and says that the
    templates check of `make ci` compares the generated files
  - `checks.md` shows `templ <version>` in its example output
- **Verify**: `grep -rn 'templ@v' .github web` finds nothing

### 2. `renovate.json`
- **Status**: Done
- **Goal**: Renovate opens one pull request a month per group, and
  lists majors in its Dependency Dashboard
- **Boundary**: `renovate.json` (new), and the `setup-uv` line of
  `.github/workflows/build.yaml`. Its version comment moves to the
  same line, where Renovate updates it
- **Done when**:
  - The groups are harness, toolchain, actions and modules. Regex
    managers read the harness constants and the install lines of
    `openkata.yaml`
  - Branches are `chore/update-<group>`, and subjects
    `chore(deps): update <group>`, with no body
  - A major waits for a ticked box in the dashboard
  - A harness pull request says to run `kobo eval` before merging and
    `kobo snapshots --prune` after
  - Renovate never merges
- **Verify**: `renovate-config-validator renovate.json`, and
  `make ci` passes on the subjects Renovate will write

### 3. Install the app
- **Status**: Done
- **Goal**: The user installs the Renovate GitHub app on the
  repository after this merges
- **Done when**: Renovate opens its Dependency Dashboard. It did, as
  issue #59 on 2026-12-19

### 4. Skip the eval fixtures
- **Status**: Done
- **Goal**: Renovate leaves the eval fixtures alone. Its first
  dashboard listed about 40 npm updates and four Go modules from
  `skills/*/evals/*/inputs/`
- **Boundary**: `renovate.json`, `ignorePaths`. The list replaces the
  one from `config:recommended`, so it keeps `**/node_modules/**`
- **Done when**: The dashboard lists only the four groups' pins
- **Verify**: `renovate-config-validator renovate.json`, then the
  dashboard after Renovate's next run
