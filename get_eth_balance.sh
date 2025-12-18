#!/usr/bin/env bash
set -e

RPC_URL="http://localhost:8545"
ADDRESS="$1"

if [ -z "$ADDRESS" ]; then
  echo "usage: $0 <address>"
  exit 1
fi

BALANCE_WEI=$(curl -s \
  -X POST \
  -H "Content-Type: application/json" \
  --data "{
    \"jsonrpc\": \"2.0\",
    \"method\": \"eth_getBalance\",
    \"params\": [\"$ADDRESS\", \"latest\"],
    \"id\": 1
  }" \
  "$RPC_URL" | jq -r '.result')

# convert wei -> eth
echo "scale=18; $((BALANCE_WEI))" | bc
