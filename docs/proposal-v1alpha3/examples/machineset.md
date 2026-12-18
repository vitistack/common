[← Back to README](../README.md)

# MachineSet

> One per node pool. Rolls out changes and exposes `/scale`.

| | |
|---|---|
| **API** | `vitistack.io/v1alpha3` |
| **Scope** | Namespace |
| **Kind** | Generic |
| **Written by** | MachineSet controller, from the cluster's pools |
| **Responsible controller** | MachineSet controller, run by the cluster's provider |
| **In the proposal** | [§7 Pools](../README.md#7-pools-machineset) · [§7.2 Rolling updates](../README.md#72-rolling-updates) · [§7.3 Scaling](../README.md#73-scaling) |
| **References** | [`KubernetesCluster`](kubernetescluster.md) · [`MachineClass`](machineclass.md) · [`TalosConfigTemplate`](providers/talos/talosconfigtemplate.md) |
| **Creates** | [`Machine`](machine.md) |

- Created from `KubernetesCluster.spec.nodePools` and owned by the cluster. Consumers don't write it.
- Autoscaled pools: the autoscaler owns `replicas` through `/scale`, within `autoscaling.min/max`; never written back to the cluster.
- The hash of `template` labels each Machine; a changed template replaces Machines.
- Managed-service clusters have none.

## Example

```yaml
apiVersion: vitistack.io/v1alpha3
kind: MachineSet
metadata:
  name: prod-a-gpu
  namespace: tenant-a
  labels:
    vitistack.io/cluster: prod-a
    vitistack.io/pool: gpu
    vitistack.io/cluster-provider: talos   # which provider's MachineSet controller reconciles it
  ownerReferences:
    - { apiVersion: vitistack.io/v1alpha3, kind: KubernetesCluster, name: prod-a, uid: 7d2e…, controller: true }
spec:
  clusterName: prod-a
  # Fixed pool: copied from the cluster. Autoscaled pool: owned by the autoscaler through /scale,
  # within autoscaling.min/max; never written back to the cluster.
  replicas: 4
  autoscaling: { minReplicas: 1, maxReplicas: 10 }
  selector:
    matchLabels: { vitistack.io/cluster: prod-a, vitistack.io/pool: gpu }
  # What Machines are created from; its hash labels each Machine (README §7.2).
  template:
    machineClass: gpu-xlarge
    version: 1.33.2
    osVersion: v1.14.2
    labels: { nvidia.com/gpu.present: "true" }
    taints: [{ key: gpu, value: "true", effect: NoSchedule }]
    bootstrapTemplateRef: { group: talos.vitistack.io, kind: TalosConfigTemplate, name: standard-worker }
  strategy:
    maxUnavailable: 1
    maxSurge: 1                       # used when Machines are replaced
status:
  observedGeneration: 5
  # For display, and for /scale.
  replicas: 4
  readyReplicas: 4
  updatedReplicas: 4
  selector: vitistack.io/cluster=prod-a,vitistack.io/pool=gpu
  conditions:
    # False reasons: WaitingForControlPlane (cluster ControlPlaneUpgraded=False), VersionSkew.
    - { type: Accepted,    status: "True",  reason: Accepted, observedGeneration: 5 }
    - { type: Progressing, status: "False", reason: UpToDate, observedGeneration: 5 }
    - { type: Ready,       status: "True",  reason: AllMachinesReady, observedGeneration: 5 }
```

Source: [`machineset.yaml`](machineset.yaml)

---

[← Back to README](../README.md)
