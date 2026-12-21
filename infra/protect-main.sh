#!/usr/bin/env bash
# Set the ruleset "main: require build" on main with the gh CLI.
# It updates the ruleset by name, or creates it, so it can run again.
set -euo pipefail

REPO="${REPO:-tovrleaf/openkata}"
NAME="main: require build"

body="$(cat <<'JSON'
{
  "name": "main: require build",
  "target": "branch",
  "enforcement": "active",
  "conditions": {
    "ref_name": {
      "include": ["~DEFAULT_BRANCH"],
      "exclude": []
    }
  },
  "bypass_actors": [
    {
      "actor_id": 5,
      "actor_type": "RepositoryRole",
      "bypass_mode": "always"
    }
  ],
  "rules": [
    {
      "type": "pull_request",
      "parameters": {
        "required_approving_review_count": 1,
        "require_last_push_approval": true,
        "require_extra_approval_for_unattributed_changes": true,
        "dismiss_stale_reviews_on_push": false,
        "require_code_owner_review": false,
        "required_review_thread_resolution": false,
        "allowed_merge_methods": ["merge"]
      }
    },
    {
      "type": "required_status_checks",
      "parameters": {
        "strict_required_status_checks_policy": false,
        "required_status_checks": [
          {"context": "build", "integration_id": 15368}
        ]
      }
    }
  ]
}
JSON
)"

id="$(gh api "repos/${REPO}/rulesets" \
  --jq ".[] | select(.name == \"${NAME}\") | .id")"

if [[ -n "${id}" ]]; then
  echo "Updating ruleset ${id}..."
  gh api --method PUT "repos/${REPO}/rulesets/${id}" \
    --input - <<<"${body}" >/dev/null
else
  echo "Creating ruleset..."
  id="$(gh api --method POST "repos/${REPO}/rulesets" \
    --input - --jq '.id' <<<"${body}")"
fi

echo ""
echo "=== Ruleset ${id} ==="
gh api "repos/${REPO}/rulesets/${id}" \
  --jq '{id, name, enforcement, bypass_actors, rules}'
