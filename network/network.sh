#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NET_DIR="${ROOT_DIR}/network"
BIN_DIR="${ROOT_DIR}/bin"
export PATH="${BIN_DIR}:${PATH}"
export FABRIC_CFG_PATH="${ROOT_DIR}/config"

CHANNEL_NAME="relicchannel"
CC_NAME="relic"
CC_VERSION="1.0"
CC_SEQUENCE="1"
CC_SRC_PATH="${ROOT_DIR}/chaincode/relic"
CC_END_POLICY="OutOf(2, 'MuseumAMSP.peer', 'MuseumBMSP.peer', 'AppraisalMSP.peer')"
COLLECTIONS_CFG="${NET_DIR}/collections_config.json"

ORDERER_CA="${NET_DIR}/crypto-config/ordererOrganizations/relic.com/orderers/orderer.relic.com/msp/tlscacerts/tlsca.relic.com-cert.pem"
ORDERER_ADMIN_TLS_SIGN_CERT="${NET_DIR}/crypto-config/ordererOrganizations/relic.com/orderers/orderer.relic.com/tls/server.crt"
ORDERER_ADMIN_TLS_PRIVATE_KEY="${NET_DIR}/crypto-config/ordererOrganizations/relic.com/orderers/orderer.relic.com/tls/server.key"

MUSEUMA_CA="${NET_DIR}/crypto-config/peerOrganizations/museum-a.relic.com/peers/peer0.museum-a.relic.com/tls/ca.crt"
MUSEUMB_CA="${NET_DIR}/crypto-config/peerOrganizations/museum-b.relic.com/peers/peer0.museum-b.relic.com/tls/ca.crt"
APPRAISAL_CA="${NET_DIR}/crypto-config/peerOrganizations/appraisal.relic.com/peers/peer0.appraisal.relic.com/tls/ca.crt"

setGlobals() {
  local ORG="$1"
  export CORE_PEER_TLS_ENABLED=true
  case "$ORG" in
    museumA)
      export CORE_PEER_LOCALMSPID="MuseumAMSP"
      export CORE_PEER_TLS_ROOTCERT_FILE="${MUSEUMA_CA}"
      export CORE_PEER_MSPCONFIGPATH="${NET_DIR}/crypto-config/peerOrganizations/museum-a.relic.com/users/Admin@museum-a.relic.com/msp"
      export CORE_PEER_ADDRESS="localhost:7051"
      ;;
    museumB)
      export CORE_PEER_LOCALMSPID="MuseumBMSP"
      export CORE_PEER_TLS_ROOTCERT_FILE="${MUSEUMB_CA}"
      export CORE_PEER_MSPCONFIGPATH="${NET_DIR}/crypto-config/peerOrganizations/museum-b.relic.com/users/Admin@museum-b.relic.com/msp"
      export CORE_PEER_ADDRESS="localhost:9051"
      ;;
    appraisal)
      export CORE_PEER_LOCALMSPID="AppraisalMSP"
      export CORE_PEER_TLS_ROOTCERT_FILE="${APPRAISAL_CA}"
      export CORE_PEER_MSPCONFIGPATH="${NET_DIR}/crypto-config/peerOrganizations/appraisal.relic.com/users/Admin@appraisal.relic.com/msp"
      export CORE_PEER_ADDRESS="localhost:11051"
      ;;
    *)
      echo "Unknown org: $ORG" >&2
      exit 1
      ;;
  esac
}

waitForPort() {
  local host="$1"
  local port="$2"
  local name="$3"
  local retries=30
  for ((i=1; i<=retries; i++)); do
    if nc -z "$host" "$port" >/dev/null 2>&1; then
      echo "[OK] ${name} (${host}:${port}) is ready"
      return 0
    fi
    sleep 1
  done
  echo "[ERR] Timeout waiting for ${name} (${host}:${port})" >&2
  return 1
}

networkDown() {
  echo "=== Stopping Fabric & IPFS containers ==="
  cd "${NET_DIR}"
  docker rm -f chaincode.relic.com >/dev/null 2>&1 || true
  docker compose down --volumes --remove-orphans || true
  docker ps -a --filter "name=dev-peer0" -q | xargs -r docker rm -f || true
  docker images --filter "reference=dev-peer0*" -q | xargs -r docker rmi -f || true
  rm -rf "${NET_DIR}/crypto-config" "${NET_DIR}/channel-artifacts" "${NET_DIR}/${CC_NAME}.tar.gz" "${NET_DIR}/ccaas-pkg"
  echo "=== Network cleaned ==="
}

generateCryptoAndArtifacts() {
  echo "=== Generating MSP crypto material ==="
  cd "${NET_DIR}"
  rm -rf crypto-config channel-artifacts
  mkdir -p channel-artifacts

  cryptogen generate --config=./crypto-config.yaml --output=crypto-config

  echo "=== Generating channel genesis block (${CHANNEL_NAME}) ==="
  FABRIC_CFG_PATH="${NET_DIR}" configtxgen \
    -profile RelicChannelGenesis \
    -outputBlock "./channel-artifacts/${CHANNEL_NAME}.block" \
    -channelID "${CHANNEL_NAME}"
}

networkUp() {
  generateCryptoAndArtifacts

  echo "=== Starting Docker Compose stack (Orderer, 3 Peers, 3 CouchDBs, IPFS) ==="
  cd "${NET_DIR}"
  docker compose up -d

  waitForPort localhost 7050 "Orderer"
  waitForPort localhost 7053 "Orderer Admin"
  waitForPort localhost 7051 "peer0.museum-a"
  waitForPort localhost 9051 "peer0.museum-b"
  waitForPort localhost 11051 "peer0.appraisal"
  waitForPort localhost 15001 "IPFS API"
  sleep 2

  createAndJoinChannel
}

createAndJoinChannel() {
  echo "=== Joining Orderer to channel ${CHANNEL_NAME} via osnadmin ==="
  osnadmin channel join \
    --channelID "${CHANNEL_NAME}" \
    --config-block "${NET_DIR}/channel-artifacts/${CHANNEL_NAME}.block" \
    -o localhost:7053 \
    --ca-file "${ORDERER_CA}" \
    --client-cert "${ORDERER_ADMIN_TLS_SIGN_CERT}" \
    --client-key "${ORDERER_ADMIN_TLS_PRIVATE_KEY}"

  sleep 2

  for org in museumA museumB appraisal; do
    echo "=== Joining ${org} peer to channel ${CHANNEL_NAME} ==="
    setGlobals "${org}"
    peer channel join -b "${NET_DIR}/channel-artifacts/${CHANNEL_NAME}.block"
  done

  echo "=== Channel membership verified ==="
  setGlobals museumA
  peer channel list
}

deployChaincode() {
  echo "=== Building Go chaincode binary for Linux ($(uname -m)) ==="
  local TARGET_ARCH
  TARGET_ARCH=$(uname -m)
  if [ "${TARGET_ARCH}" = "x86_64" ]; then TARGET_ARCH="amd64"; fi
  if [ "${TARGET_ARCH}" = "aarch64" ]; then TARGET_ARCH="arm64"; fi

  cd "${CC_SRC_PATH}"
  GOTOOLCHAIN=local go mod tidy
  GOTOOLCHAIN=local go mod vendor
  mkdir -p "${CC_SRC_PATH}/build"
  CGO_ENABLED=0 GOOS=linux GOARCH="${TARGET_ARCH}" GOTOOLCHAIN=local go build -mod=vendor -o "${CC_SRC_PATH}/build/relic-chaincode" .

  echo "=== Building CCAAS chaincode Docker image (relic-chaincode:${CC_VERSION}) ==="
  docker build -t "relic-chaincode:${CC_VERSION}" "${CC_SRC_PATH}"

  echo "=== Packaging CCAAS chaincode (${CC_NAME} v${CC_VERSION}) ==="
  cd "${NET_DIR}"
  rm -rf "${NET_DIR}/ccaas-pkg" "${NET_DIR}/${CC_NAME}.tar.gz"
  mkdir -p "${NET_DIR}/ccaas-pkg/src"
  cat > "${NET_DIR}/ccaas-pkg/src/connection.json" <<EOF
{
  "address": "chaincode.relic.com:9999",
  "dial_timeout": "10s",
  "tls_required": false
}
EOF
  cat > "${NET_DIR}/ccaas-pkg/metadata.json" <<EOF
{
  "type": "ccaas",
  "label": "${CC_NAME}_${CC_VERSION}"
}
EOF
  tar -czf "${NET_DIR}/ccaas-pkg/code.tar.gz" -C "${NET_DIR}/ccaas-pkg/src" connection.json
  tar -czf "${NET_DIR}/${CC_NAME}.tar.gz" -C "${NET_DIR}/ccaas-pkg" metadata.json code.tar.gz

  for org in museumA museumB appraisal; do
    echo "=== Installing CCAAS chaincode package on ${org} ==="
    setGlobals "${org}"
    peer lifecycle chaincode install "${NET_DIR}/${CC_NAME}.tar.gz"
  done

  setGlobals museumA
  PACKAGE_ID=$(peer lifecycle chaincode queryinstalled --output json | python3 -c "import sys,json; pkgs=json.load(sys.stdin)['installed_chaincodes']; print([p['package_id'] for p in pkgs if p['label']=='${CC_NAME}_${CC_VERSION}'][0])")
  echo "=== Package ID: ${PACKAGE_ID} ==="

  echo "=== Starting CCAAS chaincode container (chaincode.relic.com:9999) ==="
  docker rm -f chaincode.relic.com >/dev/null 2>&1 || true
  docker run -d \
    --name chaincode.relic.com \
    --network relic_net \
    -e "CHAINCODE_ID=${PACKAGE_ID}" \
    -e "CHAINCODE_SERVER_ADDRESS=0.0.0.0:9999" \
    "relic-chaincode:${CC_VERSION}"
  sleep 2
  docker logs chaincode.relic.com || true

  for org in museumA museumB appraisal; do
    echo "=== Approving chaincode for ${org} ==="
    setGlobals "${org}"
    peer lifecycle chaincode approveformyorg \
      -o localhost:7050 \
      --ordererTLSHostnameOverride orderer.relic.com \
      --tls \
      --cafile "${ORDERER_CA}" \
      --channelID "${CHANNEL_NAME}" \
      --name "${CC_NAME}" \
      --version "${CC_VERSION}" \
      --package-id "${PACKAGE_ID}" \
      --sequence "${CC_SEQUENCE}" \
      --signature-policy "${CC_END_POLICY}" \
      --collections-config "${COLLECTIONS_CFG}"
  done

  echo "=== Checking commit readiness ==="
  setGlobals museumA
  peer lifecycle chaincode checkcommitreadiness \
    --channelID "${CHANNEL_NAME}" \
    --name "${CC_NAME}" \
    --version "${CC_VERSION}" \
    --sequence "${CC_SEQUENCE}" \
    --signature-policy "${CC_END_POLICY}" \
    --collections-config "${COLLECTIONS_CFG}" \
    --output json

  echo "=== Committing chaincode definition ==="
  peer lifecycle chaincode commit \
    -o localhost:7050 \
    --ordererTLSHostnameOverride orderer.relic.com \
    --tls \
    --cafile "${ORDERER_CA}" \
    --channelID "${CHANNEL_NAME}" \
    --name "${CC_NAME}" \
    --version "${CC_VERSION}" \
    --sequence "${CC_SEQUENCE}" \
    --signature-policy "${CC_END_POLICY}" \
    --collections-config "${COLLECTIONS_CFG}" \
    --peerAddresses localhost:7051 --tlsRootCertFiles "${MUSEUMA_CA}" \
    --peerAddresses localhost:9051 --tlsRootCertFiles "${MUSEUMB_CA}" \
    --peerAddresses localhost:11051 --tlsRootCertFiles "${APPRAISAL_CA}"

  sleep 3

  echo "=== Initializing ledger with sample relics ==="
  setGlobals museumA
  peer chaincode invoke \
    -o localhost:7050 \
    --ordererTLSHostnameOverride orderer.relic.com \
    --tls \
    --cafile "${ORDERER_CA}" \
    -C "${CHANNEL_NAME}" \
    -n "${CC_NAME}" \
    --peerAddresses localhost:7051 --tlsRootCertFiles "${MUSEUMA_CA}" \
    --peerAddresses localhost:9051 --tlsRootCertFiles "${MUSEUMB_CA}" \
    --waitForEvent \
    -c '{"function":"InitLedger","Args":[]}'

  echo "=== Querying initialized relics ==="
  peer chaincode query -C "${CHANNEL_NAME}" -n "${CC_NAME}" -c '{"Args":["QueryAllRelics"]}' | head -c 500
  echo ""
  echo "=== Chaincode deployed and initialized successfully ==="
}

case "${1:-}" in
  up)
    networkUp
    ;;
  deploy)
    deployChaincode
    ;;
  all)
    networkDown
    networkUp
    deployChaincode
    ;;
  down)
    networkDown
    ;;
  status)
    docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"
    ;;
  *)
    echo "Usage: $0 {up|deploy|all|down|status}"
    exit 1
    ;;
esac
