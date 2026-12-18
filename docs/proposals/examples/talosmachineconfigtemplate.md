# `TalosMachineConfigTemplate`

| | |
|---|---|
| **API** | `talos.vitistack.io/v1alpha3` |
| **Scope** | Namespace |
| **Defined in** | talos-operator (not `common`; see [crd-overview.md](../crd-overview.md) §2) |
| **Spec written by** | Platform admin (class defaults) or user (cluster or pool overrides) |
| **Status written by** | — (no status) |
| **Read by** | Cluster provider and NodePool controller, when creating `TalosMachineConfig` objects |
| **Proposal** | [Main proposal](../kubernetes-native-cluster-machine-api.md) §6.1, §6.2, §6.8 |

Talos machine configuration for a control plane or pool. Holds no version: the Talos version comes from `osVersion` on the cluster or pool (§10.1). A new `generation` rolls out to the Machines using it.

The fields are intent, not Talos YAML. The OS provider renders them for the machine's `osVersion` (main proposal §6.8): kubelet settings, for example, go to `machine.kubelet` up to Talos 1.13 and to a `KubeletConfig` document from 1.14.

## Full specification

```yaml
apiVersion: talos.vitistack.io/v1alpha3
kind: TalosMachineConfigTemplate
metadata:
  name: gpu
  namespace: tenant-a
spec:
  template:
    # Copied as-is into each TalosMachineConfig.spec.
    spec:
      image:
        # Image Factory used to build the schematic.
        factory: factory.talos.dev
        # Talos platform; must match a dataFormat the machine provider can deliver (nocloud for VMs,
        # metal for physical machines, ...). The platform also decides the built-in kernel arguments
        # (the nocloud image has net.ifnames=0 and a serial console).
        platform: nocloud
        # Talos system extensions baked into the image; cluster-required extensions are added.
        addons:
          - siderolabs/nonfree-kmod-nvidia-production
          - siderolabs/nvidia-container-toolkit-production
        # Extra kernel arguments baked into the image (Talos boots with the image's command line;
        # kernel arguments in the machine config are ignored with grubUseUKICmdline).
        extraKernelArgs: [console=ttyS1,115200]
      install:
        # Selects the install disk from Machine.status.hardware.disks.
        diskSelector: { size: ">= 100GB", type: ssd }
        # Wipe the install disk before installing. Default false.
        wipe: false
      network:
        # Links are always selected by alias, never by kernel name (eth0, enp1s0, eno1 depend on the
        # image and the hardware). The OS provider renders a LinkAliasConfig per link, plus the
        # addresses and routes for the machine (static: from its NetworkConfiguration; dhcp: none).
        links:
          - alias: net0
            # Selector, resolved per machine when rendering:
            #   mac: primary         first entry of Machine.status.hardware.interfaces
            #   mac: { interface: N } entry N (0-based) of that list
            #   mac: "52:54:…"        a fixed MAC
            #   driver: virtio_net | pciPath: 0000:00:03.0
            # A selector must match exactly one link on the machine; otherwise Rendered=False.
            select: { mac: primary }
            addressing: static
            mtu: 1500
          - alias: iscsi0
            select: { mac: { interface: 1 } }
            addressing: static
            mtu: 9000
      kernel:
        # Kernel modules to load.
        modules:
          - { name: nvidia }
          - { name: nvidia_uvm }
          - { name: nvidia_drm }
          - { name: nvidia_modeset }
        # Kernel parameters.
        sysctls: { net.core.bpf_jit_harden: "1" }
      kubelet:
        # Extra kubelet flags.
        extraArgs: { max-pods: "110", rotate-server-certificates: "true" }
        # KubeletConfiguration fields merged into the generated config.
        extraConfig: { serializeImagePulls: false }
        # Node labels from the template; merged with the pool's labels (pool wins), §6.2.
        nodeLabels: { nvidia.com/gpu.present: "true" }
        # Host paths mounted into the kubelet.
        extraMounts:
          - { source: /var/lib/nvidia, destination: /var/lib/nvidia, type: bind, options: [bind, rshared, rw] }
      registries:
        # Pull-through mirrors per registry.
        mirrors:
          docker.io: { endpoints: ["https://registry.internal/v2/docker.io"] }
      time:
        # NTP servers; replaces TalosClusterConfig network.timeServers for these machines.
        servers: [ntp1.internal, ntp2.internal]
      # Escape hatch: raw Talos patches, applied last, each only for the osVersions it is written for
      # (validated against that version; main proposal §6.8).
      configPatches:
        - osVersions: ">=1.12.0"
          patch: |
            apiVersion: v1alpha1
            kind: ExtensionServiceConfig
            name: nvidia-persistenced
            environment: [NVIDIA_PERSISTENCED_OPTS=--verbose]
```

## Minimal

Talos defaults for a VM delivered with nocloud data.

```yaml
apiVersion: talos.vitistack.io/v1alpha3
kind: TalosMachineConfigTemplate
metadata:
  name: standard-worker
  namespace: platform
spec:
  template:
    spec:
      image:
        platform: nocloud
```

## Why links are selected by alias

The running fleet shows what happens otherwise (data from talos-config-dump, 2026-12-16):

| Static network written as | Nodes | In effect |
|---|---|---|
| `LinkConfig/net0` through a `LinkAliasConfig` | 761 | Yes, whatever the kernel calls the NIC |
| `machine.network.interfaces: enp1s0` (kernel name) | 887 | No: the nocloud image names the NIC `eth0`, so the settings apply to nothing; the node works only because cloud-init supplies the same address |

A selector that matches any link (`match: "true"`) works only with one NIC; machines with an extra network (e.g. iSCSI) need a MAC, driver or PCI path.
