# Tiltfile for local provider-langfuse development.

CLUSTER_NAME = 'provider-langfuse-dev'

local(f'kind get clusters | grep -q {CLUSTER_NAME} || kind create cluster --name {CLUSTER_NAME} --wait 5m')
local(f'kind export kubeconfig --name {CLUSTER_NAME} --kubeconfig .kubeconfig')
os.putenv('KUBECONFIG', os.path.join(config.main_dir, '.kubeconfig'))
allow_k8s_contexts(f'kind-{CLUSTER_NAME}')

# Keep Langfuse infra in-cluster for quick local reconciliation checks.
k8s_yaml('hack/e2e-infra/langfuse.yaml')
k8s_resource('langfuse-web', port_forwards=['3000:3000'])

# Local provider deployment with the same flow used by CI.
local_resource(
    'provider-local-deploy',
    f'KIND_CLUSTER_NAME={CLUSTER_NAME} make local-deploy',
    deps=['cmd', 'config', 'internal', 'apis', 'cluster', 'package', 'go.mod', 'go.sum', 'Makefile'],
)

# Optional one-click end-to-end test run.
local_resource(
    'provider-e2e',
    f'KIND_CLUSTER_NAME={CLUSTER_NAME} make uptest',
    auto_init=False,
    trigger_mode=TRIGGER_MODE_MANUAL,
    deps=['cluster/test', 'examples', 'hack/e2e-infra', 'Makefile'],
    resource_deps=['provider-local-deploy'],
)
