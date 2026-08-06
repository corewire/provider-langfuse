#!/usr/bin/env bash
set -aeuo pipefail

echo "Running setup.sh"
SCRIPT_DIR=$(cd -- "$( dirname -- "${BASH_SOURCE[0]}" )" &> /dev/null && pwd)

# Only wipe the namespace when explicitly requested (e.g. CI). Under `tilt up`
# the langfuse infra is Tilt-managed, so a destructive reset would tear down the
# running dev stack on every e2e trigger.
if [[ "${E2E_RESET_LANGFUSE:-false}" == "true" ]] && ${KUBECTL} get namespace langfuse >/dev/null 2>&1; then
  echo "E2E_RESET_LANGFUSE=true -> deleting existing Langfuse namespace for a clean slate..."
  ${KUBECTL} delete namespace langfuse --wait=true --timeout=10m
fi

echo "Deploying Langfuse e2e infrastructure (idempotent apply)..."
${KUBECTL} apply -f "${SCRIPT_DIR}/../../hack/e2e-infra/langfuse.yaml"

echo "Waiting for Langfuse dependencies..."
${KUBECTL} -n langfuse wait --for=condition=Available deployment/postgres --timeout=10m
${KUBECTL} -n langfuse wait --for=condition=Available deployment/clickhouse --timeout=10m
${KUBECTL} -n langfuse wait --for=condition=Available deployment/redis --timeout=10m
${KUBECTL} -n langfuse wait --for=condition=Available deployment/minio --timeout=10m
${KUBECTL} -n langfuse wait --for=condition=complete job/minio-init --timeout=5m
${KUBECTL} -n langfuse wait --for=condition=Available deployment/langfuse-web --timeout=15m

echo "Creating provider credentials secret..."
cat <<EOF | ${KUBECTL} -n crossplane-system apply -f -
apiVersion: v1
kind: Secret
metadata:
  name: provider-secret
type: Opaque
stringData:
  credentials: |
    {
      "host": "http://langfuse-web.langfuse.svc.cluster.local:3000",
      "admin_api_key": "test_admin_key"
    }
EOF

echo "Waiting until provider is healthy..."
${KUBECTL} wait provider.pkg --all --for condition=Healthy --timeout 5m

echo "Waiting for all pods to come online..."
${KUBECTL} -n crossplane-system wait --for=condition=Available deployment --all --timeout=5m

echo "Creating a default provider config..."
cat <<EOF | ${KUBECTL} apply -f -
apiVersion: langfuse.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: provider-secret
      namespace: crossplane-system
      key: credentials
EOF

    echo "Creating a default namespaced cluster provider config (v2-style)..."
cat <<EOF | ${KUBECTL} apply -f -
apiVersion: langfuse.m.crossplane.io/v1beta1
kind: ClusterProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: provider-secret
      namespace: crossplane-system
      key: credentials
EOF

${KUBECTL} wait provider.pkg --all --for condition=Healthy --timeout 5m
${KUBECTL} -n crossplane-system wait --for=condition=Available deployment --all --timeout=5m
