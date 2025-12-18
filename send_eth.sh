#!/usr/bin/env bash
set -e

RPC_URL="http://localhost:8545"

FROM="$1"
TO="$2"
AMOUNT_WEI="$3"
AMOUNT_HEX="0x$(echo "obase=16; $AMOUNT_WEI" | bc)"


if [ -z "$FROM" ] || [ -z "$TO" ] || [ -z "$AMOUNT_WEI" ]; then
  echo "usage: $0 <from> <to> <amount_wei>"
  exit 1
fi

curl -s \
  -X POST \
  -H "Content-Type: application/json" \
  --data "{
    \"jsonrpc\": \"2.0\",
    \"method\": \"eth_sendTransaction\",
    \"params\": [{
      \"from\": \"$FROM\",
      \"to\": \"$TO\",
      \"value\": \"$AMOUNT_HEX\",
      \"gas\": \"0x5208\",
      \"gasPrice\": \"0x0\"
    }],
    \"id\": 1
  }" \
  "$RPC_URL" | jq -r '.result'
