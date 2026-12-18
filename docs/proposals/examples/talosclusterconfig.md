# `TalosClusterConfig`

| | |
|---|---|
| **API** | `talos.vitistack.io/v1alpha3` |
| **Scope** | Namespace |
| **Defined in** | talos-operator (not `common`; see [crd-overview.md](../crd-overview.md) §2) |
| **Spec written by** | Platform admin (class default) or user (per-cluster override) |
| **Status written by** | — (no status) |
| **Read by** | Cluster provider, OS provider (watched) |
| **Proposal** | [Main proposal](../kubernetes-native-cluster-machine-api.md) §4.1, §6.8; [migration-talos.md](../migration-talos.md) §2 |

Talos cluster-wide parameters. Replaces talos-operator's environment variables and the global tenant ConfigMap.

The fields are intent, not Talos YAML. The OS provider renders each field for the cluster's `osVersion` (main proposal §6.8): OIDC, for example, becomes `cluster.apiServer.extraArgs` up to Talos 1.13 and a `KubeAPIServerConfig` document from 1.14. Today's tenant ConfigMap is a raw patch in the pre-1.14 form, so it is wrong for clusters on 1.14; typed fields avoid that.

## Full specification

```yaml
apiVersion: talos.vitistack.io/v1alpha3
kind: TalosClusterConfig
metadata:
  name: standard
  namespace: platform
spec:
  endpoint:
    # How the control-plane endpoint is provided (main proposal §4.2.1 step 2):
    #   networkconfiguration: a ControlPlaneVirtualSharedIP | talosvip: a Talos layer-2 VIP | custom: fixed addresses
    mode: networkconfiguration
    # talosvip only: link alias for the Layer 2 VIP (an alias, never a kernel interface name).
    vipLink: net0
    # custom only: endpoint addresses.
    customAddresses: []
    # Operator that reconciles the ControlPlaneVirtualSharedIP: nam | static-ip-operator.
    loadBalancerProvider: nam
  # System extensions every node must have; added to each machine's addons by the OS provider.
  requiredExtensions:
    - siderolabs/iscsi-tools
    - siderolabs/qemu-guest-agent
    - siderolabs/trident-iscsi-tools
    - siderolabs/util-linux-tools
    - siderolabs/nfs-utils
  # Node network settings for every machine. Pod and Service CIDRs are generic and come from
  # KubernetesCluster.spec.network. Interface names are never configured: links are selected by alias
  # (TalosMachineConfigTemplate network.links), and the image decides the names (the nocloud image
  # boots with net.ifnames=0).
  network:
    # DNS servers and time servers.
    nameservers: [10.246.196.76, 10.245.248.76]
    timeServers: [ntp.nhn.no]
    # Talos host DNS cache, and forwarding of kube-dns queries to it.
    hostDNS: { enabled: true, forwardKubeDNSToHost: true }
    # kube-proxy; disabled when the CNI replaces it.
    kubeProxy: { enabled: false }
    # Talos cluster discovery.
    discovery: { enabled: false }
  # Cluster-level add-ons installed into the workload cluster.
  addons:
    # CNI: flannel | cilium | custom (manifests below) | none (installed separately).
    cni: custom
    cniManifests:
      - https://helsegitlab.nhn.no/ossplattformen/bootstrap/-/raw/main/cni/cilium/cilium-vxlan-1-18-9.yaml
    # Manifests applied by Talos once, at bootstrap (inline or by URL). Later changes don't reach
    # running clusters; manage those with GitOps.
    manifests:
      - name: metrics-server
        url: https://github.com/kubernetes-sigs/metrics-server/releases/download/v0.7.2/components.yaml
      # Credentials as references, never inline: rendered into the bootstrap manifests by the OS provider.
      - name: devops-deploy-token-bootstrap
        secretRef: { name: devops-deploy-token-bootstrap }
  # Kubernetes control-plane component settings.
  apiServer:
    oidc:
      issuerURL: https://auth.ror.nhn.no
      clientID: clusterauth
      usernameClaim: email
      usernamePrefix: "sso:"
      groupsClaim: groups
      groupsPrefix: "sso:"
      signingAlgs: [RS512]
      # {{ .ClusterID }} is filled in per cluster.
      requiredClaims: { clusterID: "{{ .ClusterID }}" }
    podSecurity:
      # Added to Talos' default exemption (kube-system).
      exemptNamespaces: [argocd, falco]
    # Audit policy as a Kubernetes object; replaces Talos' default policy.
    auditPolicy:
      configMapRef: { name: audit-policy, key: policy.yaml }
    extraArgs: { audit-log-maxage: "30" }
    # Extra SANs; per-cluster names belong in the cluster's own TalosClusterConfig (spec.parametersRef).
    certSANs: []
  controllerManager:
    extraArgs: {}
  scheduler:
    extraArgs: {}
  etcd:
    extraArgs: {}
  # Escape hatch: raw Talos patches applied to every machine's config before the template's
  # configPatches. Talos moves settings between documents across versions, so each patch declares
  # the osVersions it is written for; it is applied only there and validated against that version.
  configPatches:
    - osVersions: ">=1.12.0 <1.14.0"
      patch: |
        machine:
          features:
            diskQuotaSupport: true
  # If no control plane reaches OSConfigured, or the bootstrap fails, within this long, the cluster
  # provider sets ControlPlaneReady=False with a reason (main proposal §4.2.1); 0 disables.
  provisionFailureTimeout: 15m
```

## Minimal

Every field has a default; an empty spec gives the operator defaults.

```yaml
apiVersion: talos.vitistack.io/v1alpha3
kind: TalosClusterConfig
metadata:
  name: standard
  namespace: platform
spec: {}
```

## Merge with the machine template

For each machine the OS provider combines, in this order (later wins):

| # | Source | Notes |
|---|---|---|
| 1 | Talos defaults for the machine's `osVersion` | Generated, never stored |
| 2 | `TalosClusterConfig` typed fields | This object |
| 3 | `TalosMachineConfigTemplate` typed fields | Pool or control plane |
| 4 | Per-machine values | Hostname, addresses, link selection, install disk, endpoint, `vitistack.io/*` node annotations, and the pool's `spec.nodeLabels` and `spec.nodeTaints` |
| 5 | `TalosClusterConfig.configPatches` matching the `osVersion` | |
| 6 | `TalosMachineConfigTemplate.configPatches` matching the `osVersion` | |

Per field: scalars are replaced; maps (`extraArgs`, labels) merge by key; lists either replace (`cniManifests`, audit policy) or add (`podSecurity.exemptNamespaces`, `requiredExtensions`), as documented on each field.
