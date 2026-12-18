[← Back to README](../README.md)

# KubernetesProvider

> Registration of a cluster provider, sent upstream.

| | |
|---|---|
| **API** | `vitistack.io/v1alpha3` |
| **Scope** | Cluster |
| **Kind** | Unchanged from today |
| **Written by** | Provider operator |
| **Responsible controller** | Provider operator |
| **In the proposal** | [§3 Resources and controllers](../README.md#3-resources-and-controllers) |
| **Referenced by** | [`KubernetesClusterClass`](kubernetesclusterclass.md) |

- Carries no desired state for clusters.
- A class that references it is `Accepted=False, reason=ProviderNotAvailable` while it is not `Ready`.
- Fields shown are the subset of today's type that fits a registration.

## Minimal

```yaml
apiVersion: vitistack.io/v1alpha3
kind: KubernetesProvider
metadata:
  name: talos-operator
spec:
  providerType: talos
  displayName: Talos
  version: v0.2.2
  region: oslo
```

## Full, with status

```yaml
apiVersion: vitistack.io/v1alpha3
kind: KubernetesProvider
metadata:
  name: talos-operator
spec:
  providerType: talos                # required; talos | aks | …
  displayName: Talos (Oslo)          # required
  version: v0.2.2                    # required; the operator's version, not the OS it installs
  region: oslo                       # required
  zones: [oslo-a, oslo-b]
  # Free-form metadata shown upstream.
  config:
    supportedKubernetesVersions: v1.31,v1.32,v1.33
    supportedOSVersions: v1.12,v1.13,v1.14
status:
  # For display; controllers act on the Ready condition.
  phase: Ready                       # Pending | Ready | Failed | Offline
  message: ""
  nodeCount: 42
  conditions:
    - { type: Ready, status: "True", reason: OperatorRunning }
```

Source: [`kubernetesprovider.yaml`](kubernetesprovider.yaml)

---

[← Back to README](../README.md)
