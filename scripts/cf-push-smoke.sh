#!/usr/bin/env bash
# Pushes a sample to the targeted Cloud Foundry space on one stack and checks it.
#
# Usage: scripts/cf-push-smoke.sh <sample-dir> <stack> <expected-text> [buildpack-version]
#
#   sample-dir         sample folder containing manifest.yml, e.g. nodejs/npm;
#                      build it first if its README says so
#   stack              stack to push to, e.g. cflinuxfs4
#   expected-text      text the sample's / page must contain
#   buildpack-version  if set, the droplet must be staged with this buildpack version
#
# Requires: cf (logged in and targeted), curl, jq. The app is deleted afterwards.
#
# Set CF_SMOKE_SKIP_SSL_VALIDATION=true to accept the app route's certificate
# without checking it, e.g. on kind-deployment, which uses a self-signed CA.
set -euo pipefail

if [[ $# -lt 3 ]]; then
  sed -n '2,15p' "$0"
  exit 2
fi

sample_dir=${1%/}
stack=$2
expected_text=$3
buildpack_version=${4:-}
buildpack_version=${buildpack_version#v}
# <buildpack>-<sample>-<stack>, e.g. nodejs-npm-cflinuxfs4, for relative and absolute paths
app="$(basename "$(dirname "$sample_dir")")-$(basename "$sample_dir")-${stack}"
tmp=$(mktemp -d)

cleanup() {
  status=$?
  if [[ $status -ne 0 ]]; then
    echo "--- recent logs of ${app} ---"
    cf logs "$app" --recent || true
  fi
  cf delete "$app" -f -r || true
  rm -rf "$tmp"
  exit "$status"
}
trap cleanup EXIT

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

# Push from the sample folder, as its README describes, so that a `path` in
# manifest.yml (e.g. a built JAR) is used.
(cd "$sample_dir" && cf push "$app" -s "$stack")

guid=$(cf app "$app" --guid)
droplet=$(cf curl "/v3/apps/${guid}/droplets/current")

actual_stack=$(jq -r '.stack' <<<"$droplet")
[[ $actual_stack == "$stack" ]] || fail "staged on stack ${actual_stack}, expected ${stack}"

if [[ -n $buildpack_version ]]; then
  jq -e --arg v "$buildpack_version" '.buildpacks | any(.version == $v)' <<<"$droplet" >/dev/null ||
    fail "not staged with buildpack version ${buildpack_version}: $(jq -c '.buildpacks' <<<"$droplet")"
fi

url=$(cf curl "/v3/apps/${guid}/routes" | jq -r '.resources[0].url')
curl_tls=()
if [[ ${CF_SMOKE_SKIP_SSL_VALIDATION:-false} == true ]]; then
  curl_tls=(--insecure)
fi
# --write-out reports the final response only; a header dump would also keep
# the headers of failed attempts that --retry made.
content_type=$(curl --silent --show-error --fail "${curl_tls[@]}" --retry 5 --retry-all-errors \
  --write-out '%{content_type}' --output "${tmp}/body" "https://${url}/")

grep -qi 'charset=utf-8' <<<"$content_type" || fail "response is not declared as UTF-8: ${content_type}"
grep -qF -e "$expected_text" "${tmp}/body" || fail "response does not contain: ${expected_text}"

echo "OK: ${app} on ${stack} served https://${url}/"
