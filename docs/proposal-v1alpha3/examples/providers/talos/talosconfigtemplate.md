[← Back to README](../../../README.md)

# TalosConfigTemplate

> Bootstrap config template, rendered for each Machine's Talos version.

| | |
|---|---|
| **API** | `talos.vitistack.io/v1alpha3` |
| **Scope** | Cluster |
| **Kind** | Provider (talos-operator) |
| **Written by** | Platform admin |
| **Responsible controller** | – (read by whoever creates Machines) |
| **In the proposal** | [§8.3 Bootstrap templates](../../../README.md#83-bootstrap-templates) · [§7.2 Rolling updates](../../../README.md#72-rolling-updates) |
| **Referenced by** | [`KubernetesClusterClass`](../../kubernetesclusterclass.md) · [`MachineSet`](../../machineset.md) · [`TalosConfig`](talosconfig.md) |

- Holds no versions; one template serves every version.
- Talos moves settings between config documents across releases (network 1.12, KubeSpan 1.13, Kubernetes 1.14), so fields are intent and patches declare the Talos versions they apply to.
- Links are selected by MAC, driver or PCI path, never by kernel name.
- Changes roll out through the MachineSets.

## Example

```yaml
apiVersion: talos.vitistack.io/v1alpha3
kind: TalosConfigTemplate
metadata:
  name: standard-worker
spec:
  image:
    factory: factory.sky.nhn.no
    platform: nocloud                   # must match a dataFormat the machine provider delivers
    extensions:
      - siderolabs/iscsi-tools
      - siderolabs/nfs-utils
      - siderolabs/qemu-guest-agent
      - siderolabs/trident-iscsi-tools
      - siderolabs/util-linux-tools
  network:
    nameservers: [10.246.196.76, 10.245.248.76]
    timeServers: [ntp.nhn.no]
    hostDNS: { enabled: true, forwardKubeDNSToHost: true }
    links:
      # Selected by MAC, driver or PCI path, never by kernel name: names depend on the image.
      # primary = the first interface in Machine.status.hardware.interfaces.
      - { alias: net0, select: { mac: primary }, mtu: 1500 }
  kubelet:
    extraArgs: { rotate-server-certificates: "true" }
  # Per machine class, e.g. drivers for GPU machines.
  machineClasses:
    gpu-xlarge:
      extensions: [siderolabs/nonfree-kmod-nvidia-production, siderolabs/nvidia-container-toolkit-production]
      kernelModules: [nvidia, nvidia_uvm, nvidia_drm, nvidia_modeset]
  # Raw Talos patches, applied only for the Talos versions they declare and validated against them.
  patches:
    - osVersions: ">=1.12.0 <1.14.0"
      patch: |
        machine:
          features:
            diskQuotaSupport: true
```

Source: [`talosconfigtemplate.yaml`](talosconfigtemplate.yaml)

---

[← Back to README](../../../README.md)
