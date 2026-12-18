[← Back to README](../README.md)

# MachineClass

> Size and backend of a Machine.

| | |
|---|---|
| **API** | `vitistack.io/v1alpha3` |
| **Scope** | Cluster |
| **Kind** | Generic |
| **Written by** | Platform admin |
| **Responsible controller** | Machine provider named in `controllerName` |
| **In the proposal** | [§6 Classes](../README.md#6-classes) |
| **References** | [`MachineProvider`](machineprovider.md) · [`KubevirtMachineParameters`](providers/kubevirt/kubevirtmachineparameters.md) |
| **Referenced by** | [`KubernetesCluster`](kubernetescluster.md) · [`NodePool`](nodepool.md) · [`MachineSet`](machineset.md) · [`Machine`](machine.md) |

- Consumers refer to it by name in `KubernetesCluster`.
- A managed-service cluster provider maps class names to its own sizes through its parameters.

## Example

```yaml
apiVersion: vitistack.io/v1alpha3
kind: MachineClass
metadata:
  name: gpu-xlarge
spec:
  controllerName: kubevirt.vitistack.io/machine      # immutable
  providerRef: { name: kubevirt-prod-1 }              # MachineProvider registration
  resources: { cpu: 16, memory: 64Gi, disk: 100Gi }
  parametersRef: { group: kubevirt.vitistack.io, kind: KubevirtMachineParameters, name: gpu }
status:
  observedGeneration: 1
  conditions:
    # False reasons: ProviderNotAvailable, ParametersNotFound
    - { type: Accepted, status: "True", reason: Accepted, observedGeneration: 1 }
```

Source: [`machineclass.yaml`](machineclass.yaml)

---

[← Back to README](../README.md)
