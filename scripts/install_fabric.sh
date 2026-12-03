#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FABRIC_TAG="${FABRIC_TAG:-2.5.10}"

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
if [ "${ARCH}" = "x86_64" ]; then ARCH="amd64"; fi
if [ "${ARCH}" = "aarch64" ]; then ARCH="arm64"; fi

echo "=== Downloading Hyperledger Fabric v${FABRIC_TAG} (${OS}-${ARCH}) binaries ==="
curl -fsSL "https://github.com/hyperledger/fabric/releases/download/v${FABRIC_TAG}/hyperledger-fabric-${OS}-${ARCH}-${FABRIC_TAG}.tar.gz" \
  | tar -xz -C "${ROOT_DIR}"

echo "=== Pulling Docker images ==="
docker pull "hyperledger/fabric-peer:${FABRIC_TAG}"
docker pull "hyperledger/fabric-orderer:${FABRIC_TAG}"
docker pull "couchdb:3.3.3"
docker pull "ipfs/kubo:v0.29.0"
docker pull "alpine:latest"

echo "=== Fabric v${FABRIC_TAG} environment ready ==="
"${ROOT_DIR}/bin/peer" version | head -n 4
