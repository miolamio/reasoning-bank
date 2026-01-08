#!/bin/sh
set -eu

base_url=${RB_STORAGE_QDRANT_URL:-"http://localhost:${RB_QDRANT_PORT:-6333}"}
collection=${RB_STORAGE_COLLECTION:-"reasoningbank"}
link_collection=${RB_STORAGE_LINK_COLLECTION:-"reasoningbank_links"}

curl -sS -X DELETE "${base_url}/collections/${collection}" >/dev/null || true
curl -sS -X DELETE "${base_url}/collections/${link_collection}" >/dev/null || true

echo "reset complete: ${collection}, ${link_collection}"
