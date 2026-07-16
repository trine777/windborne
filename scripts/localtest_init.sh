#!/usr/bin/env bash
# Create the private, persistent local-test configuration without ever reading
# or copying the production .env.
set -euo pipefail
cd "$(dirname "$0")/.."

template=.env.localtest.example
target=.env.localtest

if [ ! -f "$target" ]; then
  cp "$template" "$target"
  echo "created $target from $template"
fi

# Forward-compatible upgrade: append keys introduced by a newer template
# without overwriting any operator-owned values in the existing file.
while IFS= read -r line || [ -n "$line" ]; do
  case "$line" in
    ""|\#*) continue ;;
  esac
  key=${line%%=*}
  if ! grep -q "^${key}=" "$target"; then
    printf '\n%s\n' "$line" >> "$target"
    echo "added missing local-test key: $key"
  fi
done < "$template"

replace_value() {
  local key=$1 value=$2 tmp
  tmp=$(mktemp "${TMPDIR:-/tmp}/windborne-localtest-env.XXXXXX")
  awk -v key="$key" -v value="$value" '
    index($0, key "=") == 1 { $0 = key "=" value }
    { print }
  ' "$target" > "$tmp"
  mv "$tmp" "$target"
}

generate_if_needed() {
  local key=$1 value=$2
  if grep -q "^${key}=__GENERATE__$" "$target"; then
    replace_value "$key" "$value"
  fi
}

generate_if_needed INTERNAL_TOKEN "$(openssl rand -hex 32)"
generate_if_needed OBS_HASH_SALT "$(openssl rand -hex 24)"
generate_if_needed POSTGRES_PASSWORD "$(openssl rand -hex 24)"
generate_if_needed MINIO_ACCESS_KEY "localtest$(openssl rand -hex 8)"
generate_if_needed MINIO_SECRET_KEY "$(openssl rand -hex 32)"
generate_if_needed ADMIN_TOKEN "$(openssl rand -hex 32)"

if grep -Eq '^(ACCOUNT_JWT_PRIVATE_KEY|GATEWAY_JWT_PUBLIC_KEYS)=__GENERATE__$' "$target"; then
  key_output=$(cd backend && go run ./cmd/genkeys)
  account_private=$(printf '%s\n' "$key_output" | awk -F= '/^ACCOUNT_JWT_PRIVATE_KEY=/{sub(/^[^=]*=/, ""); print}')
  gateway_public=$(printf '%s\n' "$key_output" | awk -F= '/^GATEWAY_JWT_PUBLIC_KEYS=/{sub(/^[^=]*=/, ""); print}')
  # A JWT pair is atomic: if either side is incomplete, replace both so the
  # account signer and gateway verifier can never drift apart.
  replace_value ACCOUNT_JWT_PRIVATE_KEY "$account_private"
  replace_value GATEWAY_JWT_PUBLIC_KEYS "$gateway_public"
fi

if grep -q '=__GENERATE__$' "$target"; then
  echo "local-test config still has unresolved generated values" >&2
  exit 2
fi

chmod 600 "$target"
echo "$target is ready (mode 600; secrets were not printed)"
