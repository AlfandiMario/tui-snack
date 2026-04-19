#!/usr/bin/env bash
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

latest_tag="$(
  git tag --sort=-version:refname \
    | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' \
    | head -n 1 || true
)"

if [[ -z "${latest_tag}" ]]; then
  echo "v0.0.1"
else
  echo "${latest_tag}"
fi

