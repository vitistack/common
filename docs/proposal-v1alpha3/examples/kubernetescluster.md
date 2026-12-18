[← Back to README](../README.md)

# KubernetesCluster

> The only resource consumers write.

| | |
|---|---|
| **API** | `vitistack.io/v1alpha3` |
| **Scope** | Namespace |
| **Kind** | Generic |
| **Written by** | Consumer |
| **Responsible controller** | Cluster provider of its class |
| **In the proposal** | [§4 The consumer API](../README.md#4-the-consumer-api-kubernetescluster) · [§5 Defaults](../README.md#5-defaults) · [§12 Conditions](../README.md#12-conditions-on-kubernetescluster) |
| **References** | [`KubernetesClusterClass`](kubernetesclusterclass.md) · [`MachineClass`](machineclass.md) |
| **Creates** | [`MachineSet`](machineset.md) · [`Machine`](machine.md) |

- Every field except a pool's name has a default from the class.
- No provider settings: those live in the class and its parameters.
- `className`, pool names and network fields are immutable.
- Controllers and consumers act on conditions; the other status fields are for display.

## Minimal

```yaml
apiVersion: vitistack.io/v1alpha3
kind: KubernetesCluster
metadata:
  name: dev-a
  namespace: tenant-a
spec: {}
```

## Everything a consumer can set, with status

```yaml
apiVersion: vitistack.io/v1alpha3
kind: KubernetesCluster
metadata:
  name: prod-a
  namespace: tenant-a
spec:
  className: standard                # default: the CRD default; must allow this namespace; immutable
  version: 1.33.2                    # Kubernetes; raise to upgrade
  osVersion: v1.13.12                # opaque; interpreted by the cluster provider
  paused: false
  controlPlane:
    replicas: 3                      # 1, 3 or 5
    machineClass: large
  nodePools:
    - name: general                  # required; immutable
      replicas: 3                    # fixed size, or:
      machineClass: medium
    - name: gpu
      autoscaling: { minReplicas: 1, maxReplicas: 10 }   # size owned by the autoscaler
      machineClass: gpu-xlarge
      labels: { nvidia.com/gpu.present: "true" }
      taints: [{ key: gpu, value: "true", effect: NoSchedule }]
      osVersion: v1.14.2             # optional pin, e.g. a canary
  network:
    networkNamespace: tenant-a-net   # immutable
    pods: [100.124.0.0/16]           # immutable
    services: [100.120.0.0/16]       # immutable
status:
  observedGeneration: 7
  # For display; controllers and consumers act on conditions.
  version: 1.33.2                    # lowest on the control plane
  osVersion: v1.13.12
  endpoint: { host: 10.204.150.21, port: 6443 }
  kubeconfigSecretName: prod-a-kubeconfig
  controlPlane: { replicas: 3, readyReplicas: 3 }
  nodePools:
    - { name: general, machineSet: prod-a-general, replicas: 3, readyReplicas: 3 }
    - { name: gpu,     machineSet: prod-a-gpu,     replicas: 4, readyReplicas: 4 }
  conditions:
    - { type: Accepted,                status: "True",  reason: Accepted,     observedGeneration: 7 }
    - { type: EndpointReady,           status: "True",  reason: Provided,     observedGeneration: 7 }
    - { type: ControlPlaneInitialized, status: "True",  reason: Initialized,  observedGeneration: 7 }
    - { type: ControlPlaneReady,       status: "True",  reason: Healthy,      observedGeneration: 7 }
    - { type: ControlPlaneUpgraded,    status: "True",  reason: UpToDate,     observedGeneration: 7 }
    - { type: WorkersReady,            status: "True",  reason: Healthy,      observedGeneration: 7 }   # MachineSet controller
    - { type: Upgrading,               status: "False", reason: UpToDate,     observedGeneration: 7 }
    - { type: Ready,                   status: "True",  reason: Ready,        observedGeneration: 7 }
```

Source: [`kubernetescluster.yaml`](kubernetescluster.yaml)

---

[← Back to README](../README.md)
