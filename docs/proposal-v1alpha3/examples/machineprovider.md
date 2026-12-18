[← Back to README](../README.md)

# MachineProvider

> Registration of one machine backend, e.g. one KubeVirt cluster, sent upstream.

| | |
|---|---|
| **API** | `vitistack.io/v1alpha3` |
| **Scope** | Cluster |
| **Kind** | Unchanged from today |
| **Written by** | Provider operator |
| **Responsible controller** | Provider operator |
| **In the proposal** | [§3 Resources and controllers](../README.md#3-resources-and-controllers) |
| **Referenced by** | [`MachineClass`](machineclass.md) |

- Carries no desired state for machines.
- A class that references it is `Accepted=False, reason=ProviderNotAvailable` while it is not `Ready`.
- Fields shown are the subset of today's type that fits a registration.

## Minimal

```yaml
apiVersion: vitistack.io/v1alpha3
kind: MachineProvider
metadata:
  name: kubevirt-prod-1
spec:
  providerType: kubevirt
  displayName: KubeVirt prod 1
  region: oslo
  authentication:
    type: credentials
    credentialsRef: { name: kubevirt-prod-1-kubeconfig, namespace: kubevirt-system }
```

## Full, with status

```yaml
apiVersion: vitistack.io/v1alpha3
kind: MachineProvider
metadata:
  name: kubevirt-prod-1
spec:
  providerType: kubevirt             # required; kubevirt | proxmox | …
  displayName: KubeVirt prod 1 (Oslo A)   # required
  region: oslo                       # required
  zones: [oslo-a]
  # Required. How the operator reaches the backend.
  authentication:
    type: credentials                # credentials | serviceAccount | instanceProfile | managedIdentity | certificate | token
    credentialsRef: { name: kubevirt-prod-1-kubeconfig, namespace: kubevirt-system }
  # What the backend can do, shown upstream.
  capabilities:
    maxMachines: 500
    networkFeatures: [multus, sriov]
    persistentVolumes: true
  compute:
    maxCPUs: 64
    maxMemoryGB: 512
    gpuSupport: true
    gpuTypes: [nvidia-a100]
  # Free-form metadata.
  config:
    storageClass: ceph-rbd
status:
  # For display; controllers act on the Ready condition.
  phase: Ready                       # Pending | Ready | Failed | Offline
  message: ""
  activeMachines: 118
  conditions:
    - { type: Ready, status: "True", reason: BackendReachable }
```

Source: [`machineprovider.yaml`](machineprovider.yaml)

---

[← Back to README](../README.md)
