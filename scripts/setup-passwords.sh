#!/usr/bin/env bash

set -euo pipefail

musician_hash_file="secrets/musician_password_hash"
admin_hash_file="secrets/admin_password_hash"

if [[ -e "$musician_hash_file" || -e "$admin_hash_file" ]]; then
    echo "Password hash files already exist. Use password rotation instead." >&2
    exit 1
fi

echo "Musician access"
musician_hash=$(./bin/hashpassword)

echo "Admin access"
admin_hash=$(./bin/hashpassword)

mkdir -p -m 700 secrets
printf '%s\n' "$musician_hash" > "$musician_hash_file"
printf '%s\n' "$admin_hash" > "$admin_hash_file"
chmod 644 "$musician_hash_file" "$admin_hash_file"

echo "Password setup completed."