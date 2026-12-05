#!/usr/bin/env bash
set -euo pipefail

FUNCTION_NAME="openkata-web"
REGION="${AWS_REGION:-eu-north-1}"

echo "Generating templates..."
"$(go env GOPATH)/bin/templ" generate ./cmd/openkata-web/templates/

echo "Stamping docs last-updated dates..."
# Fails on a shallow clone, and if any docs page has no date, so the site
# never ships with the "not committed yet" placeholder.
go run ./cmd/docs-dates -require

echo "Writing the changelog..."
# Built from the release tags and fragments in git. Fails on a shallow
# clone. The binary embeds web/docs/generated/.
go run ./cmd/changelog write web/docs/generated/CHANGELOG.md

echo "Reading the release..."
# The newest release tag in this commit's history. Fails if there is
# none, so the site never ships "dev".
RELEASE="$(go run ./cmd/site-version -require)"
echo "Release ${RELEASE}"

BUILD_DIR="$(mktemp -d)"
trap 'rm -rf "${BUILD_DIR}"' EXIT

echo "Building for Lambda (linux/arm64)..."
GOOS=linux GOARCH=arm64 go build \
  -ldflags "-X github.com/tovrleaf/openkata/internal/siteversion.Release=${RELEASE}" \
  -o "${BUILD_DIR}/bootstrap" ./cmd/openkata-web/

echo "Packaging..."
zip -j "${BUILD_DIR}/deploy.zip" "${BUILD_DIR}/bootstrap"

echo "Deploying to ${FUNCTION_NAME} in ${REGION}..."
aws lambda update-function-code \
  --function-name "${FUNCTION_NAME}" \
  --zip-file "fileb://${BUILD_DIR}/deploy.zip" \
  --region "${REGION}" \
  --no-cli-pager
echo "Done."
