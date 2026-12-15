#!/usr/bin/env bash

set -euo pipefail

if [[ ! "${APP_VERSION:-}" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "APP_VERSION must be set to X.X.X." >&2
    exit 1
fi

release_tag="v${APP_VERSION}"

git tag "$release_tag"
git push origin "$release_tag"