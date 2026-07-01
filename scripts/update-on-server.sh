#!/usr/bin/env bash
# Run on the node as root (serial console or whitelisted SSH).
set -euo pipefail

SNIPROXY_NFT_DIR="${SNIPROXY_NFT_DIR:-/opt/sniproxy-nft}"

cd "$SNIPROXY_NFT_DIR"
git fetch origin main
git reset --hard origin/main

if [[ -f /root/node/compose.yaml ]]; then
  cd /root/node
  docker compose -f compose.yaml build sniproxy-nft --no-cache
  docker compose -f compose.yaml up -d sniproxy-nft --force-recreate
else
  docker compose build --no-cache
  docker compose up -d --force-recreate
fi

sleep 8
echo "=== docker ps ==="
docker ps --format 'table {{.Names}}\t{{.Status}}'
echo "=== sniproxy-nft logs ==="
docker logs sniproxy-nft --tail 20
echo "=== nft sniproxy table ==="
nft list table inet sniproxy 2>/dev/null || echo "(table not applied yet)"
