#!/usr/bin/env bash

set -euo pipefail

if [[ "${PRODUCTION:-}" != "true" ]]; then
    echo "Deployment requires PRODUCTION=true." >&2
    exit 1
fi

if [[ ! "${APP_VERSION:-}" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "APP_VERSION must be set to X.X.X." >&2
    exit 1
fi

release_tag="v${APP_VERSION}"

git_status=$(git status --porcelain)

if [[ -n "$git_status" ]]; then
    echo "Git working tree is not clean." >&2
    exit 1
fi

git fetch origin tag "$release_tag"
git switch --detach "refs/tags/$release_tag"

bash scripts/compose.sh pull --policy always api frontend
bash scripts/compose.sh pull --policy missing postgres migrate

bash scripts/compose.sh stop frontend api
bash scripts/compose.sh up -d --no-recreate --pull never --wait postgres
bash scripts/compose.sh run --rm --no-deps -T --pull never migrate
bash scripts/compose.sh up -d --no-deps --pull never --wait api frontend

bash scripts/install-hashpassword.sh

bash scripts/compose.sh ps -a

echo "Deployment completed: $release_tag"