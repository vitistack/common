# `TalosMachineConfig`

| | |
|---|---|
| **API** | `talos.vitistack.io/v1alpha3` |
| **Scope** | Namespace |
| **Defined in** | talos-operator (not `common`; see [crd-overview.md](../crd-overview.md) §2) |
| **Spec written by** | Owner of the Machine (NodePool controller or cluster provider); never users |
| **Status written by** | OS provider (talos-operator) |
| **Owner** | Its `Machine` |
| **Owns** | `<machine>-bootstrap` Secret |
| **Proposal** | [Main proposal](../kubernetes-native-cluster-machine-api.md) §6.2–§6.4, §6.8 |

The Talos configuration of one Machine. Created from a `TalosMachineConfigTemplate`; updated in place for `InPlace` rollouts. The machine provider reads only its status.

## Full specification

```yaml
apiVersion: talos.vitistack.io/v1alpha3
kind: TalosMachineConfig
metadata:
  # Same name as the Machine.
  name: prod-a-gpu-7f9c-x2k4
  namespace: tenant-a
  labels:
    vitistack.io/cluster: prod-a
    vitistack.io/nodepool: prod-a-gpu
    vitistack.io/role: worker
  ownerReferences:
    - { apiVersion: vitistack.io/v1alpha3, kind: Machine, name: prod-a-gpu-7f9c-x2k4, uid: 4c1d…, controller: true }
spec:
  # Generic contract fields (§6.2), written by the owner of the Machine.
  clusterName: prod-a
  machineName: prod-a-gpu-7f9c-x2k4
  # controlplane | worker
  role: worker
  # Kubernetes version; pool pin, else the cluster's. Changing it = in-place Kubernetes upgrade.
  version: v1.33.2
  # Talos version; pool pin, else the cluster's. Changing it = in-place Talos upgrade.
  osVersion: v1.13.10
  # Resolved template this object was created from (§6.1).
  templateRef:
    { group: talos.vitistack.io, kind: TalosMachineConfigTemplate, name: gpu, namespace: tenant-a }
  # Cluster secrets bundle (§7); read only by the OS provider.
  secretsRef: { name: prod-a-talos-secrets }
  # From the pool or control plane (§6.2): Node labels and taints, rendered for the osVersion
  # (machine.nodeLabels / registerWithTaints up to Talos 1.13, KubeNodeConfig from 1.14).
  nodeLabels: {}
  nodeTaints:
    - { key: gpu, value: "true", effect: NoSchedule }
  # Copied from the template's spec.template.spec (see talosmachineconfigtemplate.md).
  image:
    factory: factory.talos.dev
    platform: nocloud
    addons: [siderolabs/nonfree-kmod-nvidia-production, siderolabs/nvidia-container-toolkit-production]
    extraKernelArgs: [console=ttyS1,115200]
  install: { diskSelector: { size: ">= 100GB", type: ssd }, wipe: false }
  network:
    # Resolved by the OS provider against Machine.status.hardware.interfaces when rendering.
    links:
      - { alias: net0, select: { mac: primary }, addressing: static, mtu: 1500 }
  kernel: { modules: [{ name: nvidia }, { name: nvidia_uvm }, { name: nvidia_drm }, { name: nvidia_modeset }], sysctls: { net.core.bpf_jit_harden: "1" } }
  kubelet: { nodeLabels: { nvidia.com/gpu.present: "true" } }
  registries: { mirrors: { docker.io: { endpoints: ["https://registry.internal/v2/docker.io"] } } }
  time: { servers: [ntp1.internal, ntp2.internal] }
  configPatches: []
status:
  observedGeneration: 1
  # Generic contract (§6.2) -------------------------------------------------
  # Secret with pre-boot data, read by the machine provider; empty for postBoot.
  dataSecretName: prod-a-gpu-7f9c-x2k4-bootstrap
  # nocloud | configDrive | ignition | kernelArgsURL
  dataFormat: nocloud
  # Boot or installer image for the desired OS version.
  image: factory.talos.dev/nocloud-installer/9a3c…:v1.13.10
  # How configuration reaches this node (§6.4).
  lifecycle: { initial: preBoot, updates: inPlace }
  # Hash of the desired config, and of what the node reports. Informational: the OS provider turns
  # them into the Applied condition, which is what other controllers act on.
  renderedHash: sha256:3f1c…
  appliedHash: sha256:3f1c…
  # Talos-specific ----------------------------------------------------------
  # Talos config contract the config was rendered for (§6.8): decides which settings are separate
  # documents and which are v1alpha1 fields.
  renderedContract: v1.13
  # Image Factory schematic for addons (including required extensions) and extraKernelArgs.
  schematicID: 9a3c…
  # Extensions the node reports as installed.
  addons: [siderolabs/iscsi-tools, siderolabs/nonfree-kmod-nvidia-production, siderolabs/nvidia-container-toolkit-production, siderolabs/qemu-guest-agent]
  conditions:
    # Accepted=False reasons: UnsupportedVersion (§10.5), InvalidConfigPatch (a configPatch matching
    # the osVersion doesn't validate for it, §6.8).
    - { type: Accepted,            status: "True",  reason: Accepted }
    # Rendered=False reason: VerificationFailed (a typed field doesn't read back from the rendered config, §6.8).
    - { type: Rendered,            status: "True",  reason: Verified }
    # The machine may boot (pre-boot data written). Replaces a ready field; the machine provider gates on it.
    - { type: BootstrapReady,      status: "True",  reason: DataWritten }
    - { type: Applied,             status: "True",  reason: HashesMatch }
    - { type: RequiresReplacement, status: "False", reason: InPlaceSupported }
```

## Minimal

Users don't write this object. This is the smallest object an owner writes: the contract fields only, with no template config.

```yaml
apiVersion: talos.vitistack.io/v1alpha3
kind: TalosMachineConfig
metadata:
  name: dev-a-cp-1
  namespace: tenant-a
spec:
  clusterName: dev-a
  machineName: dev-a-cp-1
  role: controlplane
  version: v1.33.2
  osVersion: v1.13.10
  templateRef: { group: talos.vitistack.io, kind: TalosMachineConfigTemplate, name: standard-cp, namespace: platform }
  secretsRef: { name: dev-a-talos-secrets }
```
