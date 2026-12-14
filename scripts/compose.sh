#!/usr/bin/env bash

# Uses production settings when PRODUCTION=true.
# Defaults to development otherwise.

set -euo pipefail

if [[ "${PRODUCTION:-}" == "true" ]]; then
    if [[ -z "${APP_VERSION:-}" ]]; then
        release_tag=$(git describe --tags --exact-match HEAD)
        APP_VERSION="${release_tag#v}"
    fi

    sudo env APP_VERSION="$APP_VERSION" docker compose "$@"
else
    docker compose "$@"
fi