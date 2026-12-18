[← Back to README](../../../README.md)

# KubevirtMachineParameters

> Machine provider parameters for KubeVirt VMs.

| | |
|---|---|
| **API** | `kubevirt.vitistack.io/v1alpha3` |
| **Scope** | Cluster |
| **Kind** | Provider (kubevirt-operator) |
| **Written by** | Platform admin |
| **Responsible controller** | kubevirt-operator |
| **In the proposal** | [§8.2 Bootstrap contract](../../../README.md#82-bootstrap-contract) |
| **Referenced by** | [`MachineClass`](../../machineclass.md) |

- Every field has a default.
- A bootstrap `dataFormat` not in `supportedBootstrapFormats` gives `InfrastructureReady=False`.

## Example

```yaml
apiVersion: kubevirt.vitistack.io/v1alpha3
kind: KubevirtMachineParameters
metadata:
  name: gpu
spec:
  storageClassName: ceph-rbd            # default: the backend's default storage class
  cpuModel: host-passthrough            # default: host-model
  dedicatedCPUs: true                   # default: false
  firmware: { type: efi }               # default: efi
  hostDevices:
    - { name: gpu0, deviceName: nvidia.com/A100 }
  nodeSelector: { node-role.kubernetes.io/gpu: "" }
  tolerations:
    - { key: gpu, operator: Exists, effect: NoSchedule }
  evictionStrategy: LiveMigrate         # default: LiveMigrate
  # Bootstrap data formats this provider delivers; others give InfrastructureReady=False (README §8.2).
  supportedBootstrapFormats: [nocloud, configDrive]   # default: [nocloud]
status:
  observedGeneration: 1
  conditions:
    - { type: Accepted, status: "True", reason: Accepted, observedGeneration: 1 }
```

Source: [`kubevirtmachineparameters.yaml`](kubevirtmachineparameters.yaml)

---

[← Back to README](../../../README.md)
