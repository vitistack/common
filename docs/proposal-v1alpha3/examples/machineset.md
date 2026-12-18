[← Back to README](../README.md)

# MachineSet

> Keeps `replicas` of a pool's Machines from one template. A replace rollout creates a new one.

| | |
|---|---|
| **API** | `vitistack.io/v1alpha3` |
| **Scope** | Namespace |
| **Kind** | Generic |
| **Written by** | NodePool controller |
| **Responsible controller** | MachineSet controller, run by the cluster's provider |
| **In the proposal** | [§7 Pools](../README.md#7-pools-nodepool-and-machineset) · [§7.1 Creating Machines](../README.md#71-creating-machines) · [§7.2 Rolling updates](../README.md#72-rolling-updates) |
| **References** | [`NodePool`](nodepool.md) · [`MachineClass`](machineclass.md) · [`TalosConfigTemplate`](providers/talos/talosconfigtemplate.md) |
| **Creates** | [`Machine`](machine.md) |

- Like a ReplicaSet. Created, sized and deleted by its NodePool. Consumers don't write it.
- The hash of `template` labels it and each Machine. In-place updates change the template and the Machines in this set; replacing creates a new set.
- No strategy, no autoscaling, no `/scale`: those belong to the NodePool.
- Managed-service clusters have none.

## Example

```yaml
apiVersion: vitistack.io/v1alpha3
kind: MachineSet
metadata:
  name: prod-a-gpu-9tq8m                 # <cluster>-<pool>-<random>
  namespace: tenant-a
  labels:
    vitistack.io/cluster: prod-a
    vitistack.io/pool: gpu
    vitistack.io/template-hash: 5f7c9d   # updated by in-place updates
    vitistack.io/cluster-provider: talos   # which provider's MachineSet controller reconciles it
  ownerReferences:
    - { apiVersion: vitistack.io/v1alpha3, kind: NodePool, name: prod-a-gpu, uid: 3a91…, controller: true }
spec:
  clusterName: prod-a
  replicas: 4                         # written only by the NodePool controller
  selector:
    matchLabels: { vitistack.io/cluster: prod-a, vitistack.io/pool: gpu, vitistack.io/template-hash: 5f7c9d }
  # Written by the NodePool. Changed in place when the class supports it; otherwise a new MachineSet (README §7.2).
  template:
    machineClass: gpu-xlarge
    version: 1.33.2
    osVersion: v1.14.2
    labels: { nvidia.com/gpu.present: "true" }
    taints: [{ key: gpu, value: "true", effect: NoSchedule }]
    bootstrapTemplateRef: { group: talos.vitistack.io, kind: TalosConfigTemplate, name: standard-worker }
status:
  observedGeneration: 1
  replicas: 4
  readyReplicas: 4
  conditions:
    - { type: Ready, status: "True", reason: AllMachinesReady, observedGeneration: 1 }
```

Source: [`machineset.yaml`](machineset.yaml)

---

[← Back to README](../README.md)
