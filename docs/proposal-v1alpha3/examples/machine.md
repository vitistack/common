[← Back to README](../README.md)

# Machine

> One VM or host. Immutable: a changed Machine is replaced.

| | |
|---|---|
| **API** | `vitistack.io/v1alpha3` |
| **Scope** | Namespace |
| **Kind** | Generic |
| **Written by** | MachineSet controller (workers), cluster provider (control plane) |
| **Responsible controller** | Machine provider of its `MachineClass` |
| **In the proposal** | [§8.1 Machine](../README.md#81-machine) · [§8.4 Who does what](../README.md#84-who-does-what) |
| **References** | [`MachineSet`](machineset.md) · [`MachineClass`](machineclass.md) · [`TalosConfig`](providers/talos/talosconfig.md) |
| **Referenced by** | [`MachineOperation`](machineoperation.md) |

- Each condition has one writer, shown in the comments.
- Interfaces are identified by MAC; names depend on the OS image.
- The machine provider's finalizer is removed last, after the cluster provider has drained the node.
- Consumers never see it.

## Example

```yaml
apiVersion: vitistack.io/v1alpha3
kind: Machine
metadata:
  name: prod-a-gpu-x2k4
  namespace: tenant-a
  labels:
    vitistack.io/cluster: prod-a
    vitistack.io/pool: gpu                     # absent on control planes
    vitistack.io/role: worker                  # controlplane | worker
    vitistack.io/template-hash: 5f7c9d         # the template hash of its MachineSet (README §7.1)
  ownerReferences:
    - { apiVersion: vitistack.io/v1alpha3, kind: MachineSet, name: prod-a-gpu-9tq8m, uid: 0b6f…, controller: true }
  finalizers:
    - talos.vitistack.io/node-cleanup          # cluster provider: drain, remove from the control plane
    - kubevirt.vitistack.io/vm                 # machine provider: delete the VM; removed last
spec:
  className: gpu-xlarge
  bootstrap:
    configRef: { group: talos.vitistack.io, kind: TalosConfig, name: prod-a-gpu-x2k4 }
status:
  observedGeneration: 1
  # Machine provider
  providerID: kubevirt://kubevirt-prod-1/tenant-a/prod-a-gpu-x2k4
  addresses: [{ type: InternalIP, address: 100.64.17.31 }]
  hardware:
    interfaces: [{ mac: "52:54:00:12:34:56" }]   # by MAC; names depend on the OS image
    disks: [{ path: /dev/vda, sizeBytes: 107374182400 }]
  # Cluster provider
  nodeRef: { name: prod-a-gpu-x2k4 }
  conditions:
    - { type: InfrastructureReady, status: "True", reason: Running,    observedGeneration: 1 }   # machine provider
    - { type: BootstrapReady,      status: "True", reason: DataReady,  observedGeneration: 1 }   # bootstrap provider
    - { type: OSConfigured,        status: "True", reason: Applied,    observedGeneration: 1 }   # bootstrap provider
    - { type: NodeHealthy,         status: "True", reason: NodeReady,  observedGeneration: 1 }   # cluster provider
    - { type: Ready,               status: "True", reason: Ready,      observedGeneration: 1 }   # machine provider
```

Source: [`machine.yaml`](machine.yaml)

---

[← Back to README](../README.md)
