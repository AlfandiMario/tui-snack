#!/usr/bin/env bash
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

current_version="$(scripts/check-current-version.sh)"
version_body="${current_version#v}"

IFS='.' read -r major minor patch <<<"${version_body}"

if [[ "${major}" =~ ^[0-9]+$ && "${minor}" =~ ^[0-9]+$ && "${patch}" =~ ^[0-9]+$ ]]; then
  next_version="v${major}.${minor}.$((patch + 1))"
else
  echo "invalid current version: ${current_version}" >&2
  exit 1
fi

git tag -a "${next_version}" -m "${next_version}"
git push origin "${next_version}"

echo "${next_version}"

