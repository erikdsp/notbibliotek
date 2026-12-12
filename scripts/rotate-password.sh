#!/usr/bin/env bash

set -euo pipefail

case "${1:-}" in
    musician)
        hash_file="secrets/musician_password_hash"
        session_table="musician_sessions"
        ;;
    admin)
        hash_file="secrets/admin_password_hash"
        session_table="admin_sessions"
        ;;
    *)
        echo "Usage: $0 musician|admin" >&2
        exit 1
        ;;
esac

if [[ ! -f "$hash_file" ]]; then
    echo "Password hash file not found: $hash_file" >&2
    exit 1
fi

echo "Password rotation will invalidate all $1 sessions."
read -r -p "Continue? [y/N] " confirmation

case "$confirmation" in
    y|Y) ;;
    *) exit 0 ;;
esac

password_hash=$(go run ./backend/cmd/hashpassword)

temporary_hash_file=$(mktemp "${hash_file}.XXXXXX")
trap 'rm -f "$temporary_hash_file"' EXIT

cp -p "$hash_file" "$temporary_hash_file"
printf '%s\n' "$password_hash" > "$temporary_hash_file"

docker compose up -d --wait postgres
docker compose rm --stop --force api

docker compose exec -T postgres sh -c \
    'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "DELETE FROM $1;"' \
    sh "$session_table"

mv -f "$temporary_hash_file" "$hash_file"

echo "Password rotation completed."

read -r -p "Start application? [Y/n] " start_application

case "$start_application" in
    ""|y|Y)
        make up
        ;;
    n|N)
        ;;
    *)
        echo "Invalid response. Run 'make up' to start the application."
        ;;
esac