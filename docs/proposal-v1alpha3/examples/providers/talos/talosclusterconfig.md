[← Back to README](../../../README.md)

# TalosClusterConfig

> Cluster provider parameters: cluster-wide Talos settings.

| | |
|---|---|
| **API** | `talos.vitistack.io/v1alpha3` |
| **Scope** | Cluster |
| **Kind** | Provider (talos-operator) |
| **Written by** | Platform admin |
| **Responsible controller** | Talos cluster provider |
| **In the proposal** | [§6 Classes](../../../README.md#6-classes) · [§9 Control plane](../../../README.md#9-control-plane) |
| **Referenced by** | [`KubernetesClusterClass`](../../kubernetesclusterclass.md) |

- Holds no versions. Changes roll out to every cluster of the class.
- The Talos bootstrap provider reads it when rendering control-plane configs.
- `bootstrapManifests` are applied once at initialization; credentials only by reference.
- `Accepted=False` when a field can't be rendered for a supported Talos version; the message names it.

## Example

```yaml
apiVersion: talos.vitistack.io/v1alpha3
kind: TalosClusterConfig
metadata:
  name: standard
spec:
  endpoint:
    mode: networkconfiguration          # networkconfiguration | talosvip | custom
    loadBalancerProvider: nam           # networkconfiguration: nam | static-ip-operator
  kubernetes:
    apiServer:
      oidc:
        issuerURL: https://auth.ror.nhn.no
        clientID: clusterauth
        usernameClaim: email
        usernamePrefix: "sso:"
        groupsClaim: groups
        groupsPrefix: "sso:"
        signingAlgs: [RS512]
        requiredClaims: { clusterID: "{{ .ClusterID }}" }
      podSecurity: { exemptNamespaces: [argocd, falco] }
      auditPolicy: { configMapRef: { name: audit-policy, namespace: vitistack, key: policy.yaml } }
    kubeProxy: { enabled: false }
    discovery: { enabled: false }
    cni:
      manifests:
        - https://helsegitlab.nhn.no/ossplattformen/bootstrap/-/raw/main/cni/cilium/cilium-vxlan-1-18-9.yaml
    # Applied once at initialization; later changes don't reach running clusters.
    bootstrapManifests:
      - url: https://github.com/kubernetes-sigs/metrics-server/releases/download/v0.7.2/components.yaml
      - secretRef: { name: devops-deploy-token-bootstrap, namespace: vitistack }   # credentials only by reference
status:
  observedGeneration: 5
  conditions:
    # False when a field can't be rendered for a Talos version the operator supports; the message names it.
    - { type: Accepted, status: "True", reason: Accepted, observedGeneration: 5 }
```

Source: [`talosclusterconfig.yaml`](talosclusterconfig.yaml)

---

[← Back to README](../../../README.md)
