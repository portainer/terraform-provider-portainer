#!/bin/bash
# Prepares a running Portainer for the Go acceptance tests (TestAcc* in
# internal/) and prints the variables that name what they run against:
#
#   PORTAINER_ACC_DOCKER_ENV_ID  the local Docker environment
#   PORTAINER_ACC_K8S_ENV_ID     the first Kubernetes environment, if any
#   PORTAINER_ACC_SWARM_ENV_ID   with ACC_SWARM=1: the local environment, once
#   PORTAINER_ACC_SWARM_SERVICE  this host is a Swarm manager running a
#   PORTAINER_ACC_CONTAINER      service and a container for the tests
#   ACC_K8S_AGENT_ADDRESS        with ACC_K8S=1: tcp://<k3d server>:9001, the
#                                Portainer agent `make k8s-deploy-agent` runs;
#                                without a Kubernetes environment yet, one is
#                                created for it (what e2e-tests/environment did)
#   ACC_FRESH_PORTAINER_URL      with ACC_FRESH_PORTAINER=1: a second, fresh
#   ACC_FRESH_PORTAINER_SETUP_TOKEN  Portainer CE ($PORTAINER_VERSION) and the
#                                setup token from its log, for the admin
#                                bootstrap test (container ACC_FRESH_CONTAINER,
#                                port ACC_FRESH_PORT)
#
# Needs PORTAINER_ENDPOINT and PORTAINER_API_KEY. Variables already set are
# kept. In GitHub Actions they also go to $GITHUB_ENV. Locally:
#   eval "$(ACC_SWARM=1 bash e2e-tests/lib/acc-env.sh)"

set -euo pipefail

URL="${PORTAINER_ENDPOINT:?PORTAINER_ENDPOINT must be set}"
: "${PORTAINER_API_KEY:?PORTAINER_API_KEY must be set}"
SERVICE="${ACC_SERVICE_NAME:-acc-service}"
CONTAINER="${ACC_CONTAINER_NAME:-acc-container}"
IMAGE="busybox:1.36"

fail() {
  echo "❌ $*" >&2
  exit 1
}

api() {
  # api PATH [curl args...]
  local path="$1"
  shift
  curl -sk --fail-with-body -H "X-API-Key: ${PORTAINER_API_KEY}" "$@" "${URL}/api${path}"
}

vars=()
add() {
  # add NAME VALUE: kept when the caller already set NAME.
  local current="${!1:-}"
  vars+=("$1=${current:-$2}")
}

# Edge groups, jobs and stacks answer 503 until Edge compute is turned on.
# Business Edition also needs the Edge compute URLs before it generates an
# Edge key (400 "Portainer API server URL is not set in Edge Compute
# settings") or creates an Edge agent environment (500 "Tunnel server address
# not set"); Community Edition falls back to the request's host. Values already
# configured are kept; ACC_EDGE_PORTAINER_URL and ACC_EDGE_TUNNEL_ADDRESS
# override the defaults (this URL, and its host on port 8000, with localhost
# replaced by this machine's address).
SETTINGS="$(api /settings)" || fail "the settings could not be read at ${URL}"
EDGE_HOST="$(sed -E 's#^[a-z]+://##; s#[/:].*$##' <<<"${URL}")"
# Portainer refuses localhost ("Cannot use localhost as environment URL"), the
# address CI and local runs reach it at: use this machine's own address.
EDGE_BASE="${URL%/}"
if [[ "${EDGE_HOST}" == localhost || "${EDGE_HOST}" == 127.* ]]; then
  IP="$( (hostname -I 2>/dev/null || true) | awk '{print $1}')"
  [ -n "${IP}" ] || IP="$(ipconfig getifaddr en0 2>/dev/null || true)"
  if [ -n "${IP}" ]; then
    FROM="//${EDGE_HOST}"
    TO="//${IP}"
    EDGE_BASE="${EDGE_BASE/"${FROM}"/"${TO}"}"
    EDGE_HOST="${IP}"
  fi
fi
EDGE_URL="$(jq -r '.EdgePortainerUrl // empty' <<<"${SETTINGS}")"
EDGE_TUNNEL="$(jq -r '.Edge.TunnelServerAddress // empty' <<<"${SETTINGS}")"
EDGE_URL="${EDGE_URL:-${ACC_EDGE_PORTAINER_URL:-${EDGE_BASE}}}"
EDGE_TUNNEL="${EDGE_TUNNEL:-${ACC_EDGE_TUNNEL_ADDRESS:-${EDGE_HOST}:8000}}"
# The update payload names the URL EdgePortainerURL (the settings object
# returns it as EdgePortainerUrl).
jq -n --arg url "${EDGE_URL}" --arg tunnel "${EDGE_TUNNEL}" \
  '{EnableEdgeComputeFeatures: true, EdgePortainerURL: $url, Edge: {TunnelServerAddress: $tunnel}}' |
  api /settings -X PUT -H 'Content-Type: application/json' --data-binary @- >/dev/null ||
  fail "Edge compute could not be enabled at ${URL}"

ENVS="$(api /endpoints)" || fail "the environments could not be listed at ${URL}"

# The Kubernetes environment of the k3d agent, created the way
# portainer_environment creates a type 2 (agent) environment.
if [ "${ACC_K8S:-}" = 1 ]; then
  K8S_ADDRESS="${ACC_K8S_AGENT_ADDRESS:-}"
  if [ -z "${K8S_ADDRESS}" ]; then
    K3D_IP="$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "${K3D_SERVER_CONTAINER:-k3d-mycluster-server-0}")" ||
      fail "no ACC_K8S_AGENT_ADDRESS and no k3d server container"
    K8S_ADDRESS="tcp://${K3D_IP}:9001"
  fi
  add ACC_K8S_AGENT_ADDRESS "${K8S_ADDRESS}"
  if [ -z "$(jq -r '[.[] | select(.Type == 5 or .Type == 6 or .Type == 7)][0].Id // empty' <<<"${ENVS}")" ]; then
    echo "▶️ Kubernetes environment for the agent at ${K8S_ADDRESS}" >&2
    api /endpoints -X POST -F Name=acc-k3d -F EndpointCreationType=2 -F "URL=${K8S_ADDRESS}" -F GroupID=1 \
      -F PublicURL=test.domain.com -F TLS=true -F TLSSkipVerify=true -F TLSSkipClientVerify=true >/dev/null ||
      fail "the Kubernetes environment could not be created for ${K8S_ADDRESS}"
    ENVS="$(api /endpoints)" || fail "the environments could not be listed at ${URL}"
  fi
fi
# 1 = Docker (local socket), 5/6/7 = Kubernetes (local, agent, Edge agent).
DOCKER_ID="$(jq -r '[.[] | select(.Type == 1)][0].Id // empty' <<<"${ENVS}")"
K8S_ID="$(jq -r '[.[] | select(.Type == 5 or .Type == 6 or .Type == 7)][0].Id // empty' <<<"${ENVS}")"
[ -n "${DOCKER_ID}" ] || fail "no local Docker environment (type 1) at ${URL}"
add PORTAINER_ACC_DOCKER_ENV_ID "${DOCKER_ID}"
if [ -n "${K8S_ID}" ]; then
  add PORTAINER_ACC_K8S_ENV_ID "${K8S_ID}"
fi

if [ "${ACC_SWARM:-}" = 1 ]; then
  echo "▶️ Swarm, service ${SERVICE} and container ${CONTAINER} for the Docker tests" >&2
  docker info --format '{{.Swarm.LocalNodeState}}' | grep -q '^active$' || docker swarm init >/dev/null
  docker service rm "${SERVICE}" >/dev/null 2>&1 || true
  docker service create --detach --quiet --name "${SERVICE}" "${IMAGE}" sleep 86400 >/dev/null
  docker rm -f "${CONTAINER}" >/dev/null 2>&1 || true
  CONTAINER_ID="$(docker run -d --name "${CONTAINER}" "${IMAGE}" sleep 86400)"
  add PORTAINER_ACC_SWARM_ENV_ID "${DOCKER_ID}"
  # Used as the service name (portainer_endpoint_service_update) and as the
  # resource ID of a service webhook, which Docker resolves by name too.
  add PORTAINER_ACC_SWARM_SERVICE "${SERVICE}"
  add PORTAINER_ACC_CONTAINER "${CONTAINER_ID}"
fi

# An uninitialised Portainer for TestAccUserAdmin_setupToken: 2.45+ refuses
# to initialise without the X-Setup-Token it prints in its log.
if [ "${ACC_FRESH_PORTAINER:-}" = 1 ]; then
  FRESH="${ACC_FRESH_CONTAINER:-acc-portainer-fresh}"
  FRESH_PORT="${ACC_FRESH_PORT:-19443}"
  FRESH_VERSION="${PORTAINER_VERSION:-2.45.6}"
  FRESH_URL="https://localhost:${FRESH_PORT}"
  echo "▶️ Fresh Portainer ${FRESH_VERSION} (${FRESH}) on ${FRESH_URL}" >&2
  docker rm -f "${FRESH}" >/dev/null 2>&1 || true
  docker run -d --name "${FRESH}" -p "${FRESH_PORT}:9443" "portainer/portainer-ce:${FRESH_VERSION}" >/dev/null
  UP=""
  for _ in $(seq 1 60); do
    curl -sk -o /dev/null "${FRESH_URL}/api/system/status" && UP=1 && break
    sleep 1
  done
  [ -n "${UP}" ] || fail "Portainer ${FRESH_VERSION} did not come up on port ${FRESH_PORT}"
  TOKEN=""
  for _ in $(seq 1 30); do
    TOKEN="$(docker logs "${FRESH}" 2>&1 | sed -E 's/\x1b\[[0-9;]*m//g' | grep -o -E 'setup_token=[0-9a-f]+' | head -1 | cut -d= -f2 || true)"
    [ -n "${TOKEN}" ] && break
    sleep 1
  done
  [ -n "${TOKEN}" ] || fail "no setup_token= line in the log of ${FRESH}"
  add ACC_FRESH_PORTAINER_URL "${FRESH_URL}"
  add ACC_FRESH_PORTAINER_SETUP_TOKEN "${TOKEN}"
fi

for v in "${vars[@]}"; do
  echo "export ${v}"
  if [ -n "${GITHUB_ENV:-}" ]; then
    echo "${v}" >>"${GITHUB_ENV}"
  fi
done
