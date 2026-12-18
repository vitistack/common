[← Back to README](../../../README.md)

# TalosConfig

> Bootstrap config of one Machine.

| | |
|---|---|
| **API** | `talos.vitistack.io/v1alpha3` |
| **Scope** | Namespace |
| **Kind** | Provider (talos-operator) |
| **Written by** | Whoever creates the Machine |
| **Responsible controller** | Talos bootstrap provider |
| **In the proposal** | [§8.2 Bootstrap contract](../../../README.md#82-bootstrap-contract) |
| **References** | [`TalosConfigTemplate`](talosconfigtemplate.md) |
| **Referenced by** | [`Machine`](../../machine.md) |

- Created from a `TalosConfigTemplate`; owned by the Machine.
- Its status is the generic bootstrap contract (`dataSecretName`, `dataFormat`, `image`, conditions); the rest is Talos-specific.

## Example

```yaml
apiVersion: talos.vitistack.io/v1alpha3
kind: TalosConfig
metadata:
  name: prod-a-gpu-x2k4
  namespace: tenant-a
  ownerReferences:
    - { apiVersion: vitistack.io/v1alpha3, kind: Machine, name: prod-a-gpu-x2k4, uid: 4c1d…, controller: true }
spec:
  # Per machine, filled in by whoever creates the Machine.
  clusterName: prod-a
  role: worker
  version: 1.33.2
  osVersion: v1.14.2
  labels: { nvidia.com/gpu.present: "true" }
  taints: [{ key: gpu, value: "true", effect: NoSchedule }]
  templateRef: { group: talos.vitistack.io, kind: TalosConfigTemplate, name: standard-worker }
  # Copied from the template (see talosconfigtemplate.yaml).
  template: { … }
status:
  observedGeneration: 1
  # Generic bootstrap contract
  dataSecretName: prod-a-gpu-x2k4-bootstrap
  dataFormat: nocloud
  image: factory.sky.nhn.no/nocloud-installer/1048592a…:v1.14.2
  versions: { kubernetes: 1.33.2, os: v1.14.2 }      # display
  conditions:
    # False reasons: UnsupportedVersion, InvalidPatch
    - { type: Accepted,       status: "True", reason: Accepted,    observedGeneration: 1 }
    - { type: BootstrapReady, status: "True", reason: DataWritten, observedGeneration: 1 }
    - { type: Applied,        status: "True", reason: InSync,      observedGeneration: 1 }
  # Talos-specific (display)
  renderedContract: v1.14
  schematicID: 1048592a…
  configHash: sha256:3f1c…
  appliedConfigHash: sha256:3f1c…
```

Source: [`talosconfig.yaml`](talosconfig.yaml)

---

[← Back to README](../../../README.md)
