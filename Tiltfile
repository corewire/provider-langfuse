# Tiltfile for local provider-langfuse development.

CLUSTER_NAME = 'provider-langfuse-dev'

local('kind get clusters | grep -q %s || kind create cluster --name %s --image kindest/node:v1.34.0' % (CLUSTER_NAME, CLUSTER_NAME))
local('kind export kubeconfig --name %s --kubeconfig .kubeconfig' % CLUSTER_NAME)
os.putenv('KUBECONFIG', os.path.join(config.main_dir, '.kubeconfig'))
allow_k8s_contexts('kind-%s' % CLUSTER_NAME)

# Keep Langfuse infra in-cluster for quick local reconciliation checks.
k8s_yaml('hack/e2e-infra/langfuse.yaml')
k8s_resource('langfuse-web', port_forwards=[port_forward(3000, 3000, name='langfuse')])

# Local provider deployment with the same flow used by CI.
local_resource(
    'provider-local-deploy',
    'KIND_CLUSTER_NAME=%s make local-deploy' % CLUSTER_NAME,
    deps=['cmd', 'config', 'internal', 'apis', 'cluster', 'package', 'go.mod', 'go.sum', 'Makefile'],
)

# Optional one-click end-to-end test run. Reuses the Tilt-managed langfuse infra
# (setup.sh only wipes the namespace when E2E_RESET_LANGFUSE=true).
local_resource(
    'provider-e2e',
    'KIND_CLUSTER_NAME=%s make uptest' % CLUSTER_NAME,
    auto_init=False,
    trigger_mode=TRIGGER_MODE_MANUAL,
    deps=['cluster/test', 'examples', 'Makefile'],
    resource_deps=['provider-local-deploy'],
)
