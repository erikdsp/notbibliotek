#!/usr/bin/env bash

# Requires PostgreSQL and API services to be running.
# If rotation fails after stopping the API, manual recovery may be required.

set -euo pipefail

require_running_service() {
    local service="$1"

    if ! bash scripts/compose.sh ps --status running --services | grep -Fxq "$service"; then
        echo "Service '$service' is not running. Run 'make up' first." >&2
        exit 1
    fi
}

require_password_hash_file() {
    local hash_file="$1"

    if [[ ! -f "$hash_file" ]]; then
        echo "Password hash file not found: $hash_file" >&2
        exit 1
    fi
}

confirm_password_rotation() {
    local role="$1"
	local confirmation

    echo "Password rotation will invalidate all $role sessions."
    read -r -p "Continue? [y/N] " confirmation

    case "$confirmation" in
        y|Y) ;;
        *) exit 0 ;;
    esac
}

invalidate_sessions() {
    local session_table="$1"

    bash scripts/compose.sh exec -T postgres sh -c \
        'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "DELETE FROM $1;"' \
        sh "$session_table"
}

case "${1:-}" in
    musician|admin) ;;
    *)
        echo "Usage: $0 musician|admin" >&2
        exit 1
        ;;
esac

role="$1"
hash_file="secrets/${role}_password_hash"
session_table="${role}_sessions"

require_password_hash_file "$hash_file"
require_running_service postgres
require_running_service api

confirm_password_rotation "$role"

password_hash=$(./bin/hashpassword)

bash scripts/compose.sh stop api
invalidate_sessions "$session_table"
printf '%s\n' "$password_hash" > "$hash_file"
bash scripts/compose.sh restart --no-deps api

echo "Password rotation completed."