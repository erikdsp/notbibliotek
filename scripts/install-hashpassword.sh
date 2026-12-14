#!/usr/bin/env bash

set -euo pipefail

mkdir -p bin

get_api_image_name() {
    bash scripts/compose.sh config --format json | jq -r '.services.api.image'
}

extract_hashpassword_binary() {
    local image="$1"

    sudo docker run --rm --entrypoint cat "$image" /app/hashpassword
}

image=$(get_api_image_name)
extract_hashpassword_binary "$image" > bin/hashpassword
chmod +x bin/hashpassword