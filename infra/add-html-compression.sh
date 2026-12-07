#!/usr/bin/env bash
# Compress HTML at the CloudFront edge.
# Creates the openkata-html cache policy and sets it on the default
# behavior, in place of the managed CachingDisabled policy. CachingDisabled
# removes Accept-Encoding from the request, so CloudFront never compressed
# the pages the web Lambda serves.
# The new policy caches nothing the origin sends without Cache-Control:
# DefaultTTL is 0, and the web server sets Cache-Control only on static
# files. MaxTTL is above 0 because CloudFront needs caching turned on to
# accept the Accept-Encoding settings. All query strings stay in the cache
# key and reach the origin. No headers or cookies do, as before: the
# Function URL must not see the viewer's Host.
# Idempotent — safe to re-run.
set -euo pipefail

DOMAIN="openkata.dev"
POLICY_NAME="openkata-html"

DIST_QUERY="DistributionList.Items"
DIST_QUERY+="[?Aliases.Items[?contains(@,'${DOMAIN}')]].Id | [0]"
DIST_ID=$(aws cloudfront list-distributions \
  --query "${DIST_QUERY}" \
  --output text \
  --no-cli-pager)

if [[ -z "${DIST_ID}" || "${DIST_ID}" == "None" ]]; then
  echo "Error: No CloudFront distribution found for ${DOMAIN}"
  exit 1
fi

echo "Distribution: ${DIST_ID}"

POLICY_QUERY="CachePolicyList.Items"
POLICY_QUERY+="[?CachePolicy.CachePolicyConfig.Name=='${POLICY_NAME}']"
POLICY_QUERY+=".CachePolicy.Id | [0]"
POLICY_ID=$(aws cloudfront list-cache-policies \
  --type custom \
  --query "${POLICY_QUERY}" \
  --output text \
  --no-cli-pager)

if [[ -z "${POLICY_ID}" || "${POLICY_ID}" == "None" ]]; then
  echo "Creating cache policy ${POLICY_NAME}..."
  POLICY_ID=$(aws cloudfront create-cache-policy \
    --cache-policy-config "{
      \"Name\": \"${POLICY_NAME}\",
      \"Comment\": \"Pages: compressed, not cached without Cache-Control\",
      \"MinTTL\": 0,
      \"DefaultTTL\": 0,
      \"MaxTTL\": 31536000,
      \"ParametersInCacheKeyAndForwardedToOrigin\": {
        \"EnableAcceptEncodingGzip\": true,
        \"EnableAcceptEncodingBrotli\": true,
        \"HeadersConfig\": { \"HeaderBehavior\": \"none\" },
        \"CookiesConfig\": { \"CookieBehavior\": \"none\" },
        \"QueryStringsConfig\": { \"QueryStringBehavior\": \"all\" }
      }
    }" \
    --query CachePolicy.Id \
    --output text \
    --no-cli-pager)
else
  echo "Cache policy ${POLICY_NAME} already exists."
fi

echo "Cache policy: ${POLICY_ID}"

CONFIG=$(aws cloudfront get-distribution-config \
  --id "${DIST_ID}" \
  --no-cli-pager)

ETAG=$(echo "${CONFIG}" | jq -r '.ETag')
DIST_CONFIG=$(echo "${CONFIG}" | jq '.DistributionConfig')

CURRENT=$(echo "${DIST_CONFIG}" | jq -r '.DefaultCacheBehavior.CachePolicyId')
if [[ "${CURRENT}" == "${POLICY_ID}" ]]; then
  echo "Default behavior already uses ${POLICY_NAME}, skipping."
  exit 0
fi

DIST_CONFIG=$(echo "${DIST_CONFIG}" | jq --arg policy "${POLICY_ID}" '
  .DefaultCacheBehavior.CachePolicyId = $policy |
  .DefaultCacheBehavior.Compress = true')

echo "Updating distribution (default behavior: ${CURRENT} -> ${POLICY_ID})..."
aws cloudfront update-distribution \
  --id "${DIST_ID}" \
  --if-match "${ETAG}" \
  --distribution-config "${DIST_CONFIG}" \
  --no-cli-pager > /dev/null

echo "Done. Pages are now compressed at the edge."
echo "Allow 5-10 minutes for CloudFront to deploy. Check with:"
echo "  curl -s -D - -o /dev/null -H 'Accept-Encoding: br, gzip' \\"
echo "    https://${DOMAIN}/skills/ | grep -i content-encoding"
