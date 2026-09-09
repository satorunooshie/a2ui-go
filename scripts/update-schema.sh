#!/usr/bin/env sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BASE_URL="https://raw.githubusercontent.com/a2ui-project/a2ui/main/specification/v0_9_1/json"

update_schema() {
  name="$1"
  out="$ROOT/internal/schema/$name"

  tmp=$(mktemp "$out.XXXXXX")
  if ! curl -fsSL "$BASE_URL/$name" -o "$tmp"; then
    rm -f "$tmp"
    return 1
  fi

  # Atomic replacement: tests/build never observe a partially downloaded schema.
  mv "$tmp" "$out"
  echo "updated $out"
}

update_schema common_types.json
update_schema client_capabilities.json
update_schema client_to_server.json
update_schema client_to_server_list.json
update_schema client_to_server_list_wrapper.json
update_schema client_data_model.json
update_schema server_capabilities.json
update_schema server_to_client.json
update_schema server_to_client_list.json
update_schema server_to_client_list_wrapper.json
