# Risk: What `claude -p` Reports

Tested on 2026-12-15 with Claude Code 2.1.337 in the eval snapshot,
on a subscription token. The token reached `msb` through its
environment, and the VM saw only the proxy's placeholder. Result:
**tokens passed, the usage limit is partly known**.

## Tokens

`claude -p --model claude-haiku-5-5 --output-format json` printed one
JSON object. `claude-p-result.json` beside this note is that output,
with `session_id` and `uuid` set to zeros. It holds no token or
account detail. The fields the runner needs:

| Field | Value in the test | Use |
|---|---|---|
| `result` | `ok` | the agent's final text |
| `is_error`, `subtype` | `false`, `success` | a failed job |
| `api_error_status` | `null` | an HTTP status, such as 429 |
| `usage.input_tokens`, `usage.output_tokens` | 2, 4 | tokens for the job log |
| `usage.cache_creation_input_tokens`, `usage.cache_read_input_tokens` | 6009, 9773 | cached tokens |
| `modelUsage.<model>` | per model | tokens when a job used more than one model |
| `total_cost_usd` | 0.0013 | list price. A subscription is not billed by it |
| `duration_ms`, `num_turns` | 931, 1 | time and turns |

So the job log can have tokens on a subscription. It should log
input, output and cached tokens apart, since a cached read is far
cheaper.

## The usage limit

A limit cannot be reached on purpose, so no real limit output was
captured. The CLI binary holds the messages it prints, found with
`grep -a`:

- `usage limit reached`, also as `Usage limit reached`
- `resets at`, and `It resets` with a time
- `Request rejected (429)`, and `rate_limit_error` as an error type
- `You've hit your monthly spend limit`, `credit balance is too low`
  and `requires usage credits`
- The CLI's own check is the pattern
  `usage limit reached|credit balance is too low|requires usage credits`

So `UsageLimit` finds a limit when `is_error` is true and `result`
matches that pattern. A 429 counts too, but only with a reset time
after `resets at`. A 429 without one is a short rate limit, and the
caller runs the job again. When the limit names no reset time, the run
stops and says how to resume, as the spec allows.

The fixture for the limit is built from these strings, not captured.
The first real limit should replace it.

## What changes

The spec's Settings and Job log need no change. The design's
`UsageLimit` takes the parsed JSON, not raw stdout and stderr.
`AgentCommand` adds `--output-format json`, and the runner reads the
final text from `result`.
