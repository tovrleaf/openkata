# Test data

- `claude-p-result.json`: a real `claude -p --output-format json`
  result from Claude Code 2.1.337, with `session_id` and `uuid` set to
  zeros. See `specs/0038-kobo/notes/claude-p.md`
- `claude-p-limit.json`: built, not captured. It is the result above
  with the error fields and message a usage limit gives, taken from
  the strings in the CLI. Replace it with the first real one
