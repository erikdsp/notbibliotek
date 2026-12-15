#!/usr/bin/env bash

set -euo pipefail

validate_deployment_parameters() {
    local production="$1"
    local app_version="$2"

    if [[ "$production" != "true" ]]; then
        echo "Deployment requires PRODUCTION=true." >&2
        exit 1
    fi

    if [[ ! "$app_version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
        echo "APP_VERSION must be set to X.X.X." >&2
        exit 1
    fi
}

require_clean_working_tree() {
    local git_status
    git_status=$(git status --porcelain)

    if [[ -n "$git_status" ]]; then
        echo "Git working tree is not clean." >&2
        exit 1
    fi
}

checkout_release() {
    local release_tag="$1"

    git fetch origin tag "$release_tag"
    git switch --detach "refs/tags/$release_tag"
}

pull_required_images() {
    bash scripts/compose.sh pull --policy always api frontend
    bash scripts/compose.sh pull --policy missing postgres migrate
}

stop_application() {
    bash scripts/compose.sh stop frontend api
}

ensure_database_is_running() {
    bash scripts/compose.sh up -d --no-recreate --pull never --wait postgres
}

apply_database_migrations() {
    bash scripts/compose.sh run --rm --no-deps -T --pull never migrate
}

start_application() {
    bash scripts/compose.sh up -d --no-deps --pull never --wait api frontend
}

deploy() {
    local production="$1"
    local app_version="$2"

    validate_deployment_parameters "$production" "$app_version"
    require_clean_working_tree

    local release_tag="v${app_version}"

    checkout_release "$release_tag"
    pull_required_images

    stop_application
    ensure_database_is_running
    apply_database_migrations
    start_application

    bash scripts/install-hashpassword.sh
    bash scripts/compose.sh ps -a

    echo "Deployment completed: $release_tag"
}

deploy "${PRODUCTION:-}" "${APP_VERSION:-}"