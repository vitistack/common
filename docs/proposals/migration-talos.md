# Migration: from today's Talos implementation to the Kubernetes-native API

| | |
|---|---|
| **Status** | Draft / for discussion |
| **Target design** | [kubernetes-native-cluster-machine-api.md](kubernetes-native-cluster-machine-api.md) |
| **Affects** | `common`, talos-operator, kubevirt-operator |
| **Date** | 2026-10-05 |

## 1. Current situation

### 1.1 talos-operator

- **One reconcile loop** for `KubernetesCluster` that owns `Machine` objects and requeues every cluster every 5 s, also when nothing has changed.
- Generates the Talos config and **pushes** it to each node after boot, while the node is in maintenance mode. This needs insecure connections, waiting for reboots (inside the reconcile) and probing for maintenance mode.
- **Progress is stored as string flags in a per-cluster Secret**, next to credentials, generated configs and the kubeconfig. The cluster status partly mirrors it.
- **Upgrades and resets are triggered by annotations** on `KubernetesCluster`.
- **Tenant configuration comes from one global ConfigMap**, the same for all clusters and not watched. Changes reach new nodes only.
- Cluster-wide settings (Talos version, endpoint mode, extensions) come from operator environment variables.

### 1.2 kubevirt-operator

Contains implicit coupling to Talos:

- a no-op `#cloud-config` so Talos stays in maintenance mode
- treats a missing key in talos-operator's cluster Secret as "not ready yet"
- removes the boot ISO when the `vitistack.io/os-installed` annotation appears
- writes `Machine.status` by **replacing the whole status**, so no other operator can safely report on a Machine

### 1.3 What the running fleet shows

Collected with talos-config-dump on 2026-12-16 from pbg, ptr1 and pos1 (288 clusters, 1,654 nodes): the operator's Secrets, each node's running config and runtime state, and the Kubernetes Nodes.

| Finding | Extent | Consequence for the migration |
|---|---|---|
| The tenant ConfigMap is a raw Talos patch in the pre-1.14 form (`machine.kubelet`, `cluster.apiServer`) | Every cluster; nodes already run Talos 1.14 while the operator's Talos library is v1.13.12 | Translate it into typed `TalosClusterConfig` fields, rendered per version (main proposal §6.8) |
| Templates were not regenerated after the tenant ConfigMap changed | Audit policy missing on 48 clusters, link alias on 64, network-policies repo credentials on 24 | The first render after migration changes these clusters |
| Static network on the kernel name `enp1s0` (+ `ip=` kernel argument) | 887 nodes. The nocloud image names the NIC `eth0`, so the settings apply to nothing; the nodes work only because cloud-init supplies the same address. 761 nodes use `LinkConfig/net0` through an alias and work | Render links by alias (`TalosMachineConfigTemplate` `network.links`) |
| KubeVirt VMs booted from the metal image | 22 nodes in 4 clusters (no `net.ifnames=0`, no serial console, no cloud-init data) | Move to nocloud |
| Settings applied to nodes by hand | Multipath and iSCSI (2 clusters), `api-audiences`/`service-account-issuer`, etcd `advertisedSubnets`, node CIDR masks, `DHCPv4Config`, MAC-pinned link aliases, extra Node labels and taints | Import as version-bound `configPatches`, pool labels and taints, so a re-render keeps them |
| Older tenant settings still on nodes | Old nameserver/NTP fields on 12 clusters, Cilium manifest 1-18-7 on 14, the old kubelet-serving-cert-approver manifest on ~97 | Resolved by the first re-render |
| A cluster without the tenant patch | pbg `p-bgo-ek-viti-68ax`: no OIDC, flannel, default subnets, kube-proxy on | Decide before migration (§5) |
| Credentials in the tenant ConfigMap | Six bootstrap tokens in inline manifests | Move to Secrets, referenced from `TalosClusterConfig` |
| Orphan state | The Secret of deleted cluster p-rgt-001 still holds a talosconfig and secrets bundle; its endpoint is now used by p-lmgd-001 | Owner references; delete during migration |
| Records that disagree with the nodes | `kubernetes-current` differs from `spec.topology.version` on 57 clusters; on p-code-001 the workers run 1.35.3 while the operator records 1.36.3 and `idle` | Import observed versions from the nodes, not from annotations or Secret keys |
| Install images in configs | factory.talos.dev on 245 clusters, a generic installer on 21 | The image comes from `TalosMachineConfig.status.image` |

### 1.4 The gap

```
KubernetesCluster  ──►  ???  ──►  Machine
 "which cluster"        "which OS config"   "which VM / host"
```

Every operating system needs per-machine configuration that depends on the cluster (endpoint, PKI, join credentials) and on the machine (role, hardware). Today no resource owns it; talos-operator fills the gap with API calls and kubevirt-operator with Talos-specific shortcuts.

## 2. Mapping: today → target

| Today | Target (main proposal) |
|---|---|
| `spec.data.provider: talos` | `spec.className` → `KubernetesClusterClass` with `controllerName` |
| Operator env vars + global tenant ConfigMap | `TalosClusterConfig` via class `parametersRef`, overridable per cluster |
| `spec.topology.workers.nodePools` | `spec.workers.pools` generating `NodePool` objects, or standalone NodePools |
| Secret flags (`bootstrapped`, `worker_applied`, ...) | `KubernetesCluster.status.conditions` |
| `configured_nodes` set in the Secret | `TalosMachineConfig.status` per Machine (`appliedHash`, conditions) |
| Upgrade annotations | `spec.version` (Kubernetes) and `spec.osVersion` (Talos), pinnable per pool |
| Push config in maintenance mode | Pre-boot nocloud data from `TalosMachineConfig`; push only as fallback |
| `vitistack.io/os-installed` annotation | `OSConfigured` condition on `Machine` |
| Scale-down code path before Machine deletion | Cluster provider's finalizer on each `Machine` |
| One Secret with everything | Standard Secrets: `<cluster>-kubeconfig`, `<cluster>-ca`, `<cluster>-talos-secrets`, `<machine>-bootstrap` |
| Tenant ConfigMap as a raw patch in one Talos config form | Typed `TalosClusterConfig` fields, rendered per Talos version; raw patches only as version-bound `configPatches` (main proposal §6.8) |
| Static network on a kernel interface name (`enp1s0`) and the `ip=` kernel argument | `TalosMachineConfigTemplate` `network.links`: alias selected by MAC, driver or PCI path; addresses rendered into the machine config |
| Settings applied to nodes by hand | Version-bound `configPatches` on the cluster's `TalosClusterConfig` or template; labels and taints on the pool |
| Bootstrap tokens inline in the tenant ConfigMap | Secrets referenced from `TalosClusterConfig` `addons.manifests[].secretRef` |
| `TALOS_VERSION` env var, `talos-*` annotations, `talos_version` / `config_talos_version` in the Secret | `spec.osVersion` (desired) and `Machine.status.versions.os` (observed) |

## 3. Steps

Each step is releasable on its own and keeps existing clusters working.

| Step | Change | Existing clusters | Result |
|---|---|---|---|
| 1 | **kubevirt-operator writes status with server-side apply** and owns only its fields and conditions | Unaffected | Other operators can report on Machines |
| 2 | **Add generic types to `common`**: `KubernetesClusterClass`, `MachineClass.controllerName`, `NodePool`, `Machine.spec.bootstrap.configRef`, Machine conditions, OS config status contract | Unaffected: Machines without `bootstrap` behave as today | Contract exists |
| 3 | **kubevirt-operator honours the bootstrap contract**: wait for `BootstrapReady`, boot `status.image` with `status.dataSecretName`, remove the ISO on `OSConfigured`. Delete VM only when its finalizer is the last one | Unaffected (no `bootstrap` set) | Machine provider is OS-agnostic for new Machines |
| 4 | **talos-operator gains an OS-provider controller** for `TalosMachineConfig` / `TalosMachineConfigTemplate`: render per-machine config, pre-boot nocloud delivery on VMs, push only as fallback | New Machines only | No maintenance-mode push or reboot waits for new nodes |
| 5 | **Cluster loop moves state to status**: one-time import of Secret flags and `configured_nodes` into `KubernetesCluster.status` and `TalosMachineConfig` objects for existing Machines; observed versions and `appliedHash` from each node's running config (as talos-config-dump collects it), not from Secret keys or annotations; cleanup finalizer on Machines; standard Secret names | Migrated automatically; old flags kept read-only for one release for rollback | Secret holds only credentials |
| 6 | **`TalosClusterConfig` and classes**: create `talos-standard` from current env vars and the tenant ConfigMap, translated into typed fields (§1.3); per-cluster settings found on nodes become version-bound `configPatches`; tokens move to Secrets; set `className` on existing clusters. The first re-render is a dry-run per node; then links by alias (887 nodes) and the gaps from §1.3 roll out per class | Migrated automatically | Per-cluster configuration, watched |
| 7 | **Topology**: generic NodePool and topology controllers; convert `spec.topology.workers.nodePools` to `spec.workers.pools` (new API version with conversion) | Converted; generated NodePools adopt existing worker Machines by label | `/scale`, per-pool rollout |
| 8 | **Upgrades via spec**: `spec.version` and `spec.osVersion` (pinnable per pool) drive upgrades; annotation path deprecated, then removed | Annotations honoured during deprecation | No commands in annotations |
| 9 | **Remove legacy**: Talos shortcuts in kubevirt-operator, the global ConfigMap path, Secret flags, annotation handling | - | Target design reached |
| 10 | **Split the OS provider** into its own operator when a second OS is added | - | Same contract, separate deployment |

## 4. Risks

| Risk | Mitigation |
|---|---|
| Losing progress state during import (step 5) | Import is idempotent; old flags stay readable for one release; import result recorded as a `Migrated` condition on the KubernetesCluster (written by the cluster provider) |
| Generated NodePools adopting the wrong Machines (step 7) | Adopt only Machines with matching cluster and pool labels and an owner reference to the cluster; dry-run report first |
| New pre-boot path fails on some VMs (step 4) | Push fallback stays until step 9; per-class opt-in |
| API version conversion (step 7) | Conversion webhook with round-trip tests before the new version becomes the storage version |
| The first re-render changes many clusters (templates never regenerated, §1.3) (step 6) | Dry-run per node (Talos `ApplyConfiguration` with `DryRun`) and a report per cluster before anything is applied; roll out per class, with approval for production |
| Losing settings applied to nodes by hand (step 6) | Import them as patches from talos-config-dump's comparison of running configs with the standard before the first re-render |
| Moving 887 nodes' network from cloud-init to the machine config (step 6) | Same addresses and gateway as today; one node per pool first; cloud-init data stays as a fallback |
| A Talos version the OS provider can't render | `Accepted=False, reason=UnsupportedVersion`; upgrade the operator's Talos library before allowing new versions (main proposal §6.8) |

## 5. Open questions

| # | Question |
|---|---|
| 1 | New API version (`v1alpha3`) with conversion, or new resource names alongside the old ones? |
| 2 | How long do deprecated paths (annotations, Secret flags, push fallback) stay? |
| 3 | Order of steps 6 and 7: classes before topology, or together? |
| 4 | Does pbg `p-bgo-ek-viti-68ax` (no tenant patch) move to the standard, or keep its settings as a per-cluster override? |
| 5 | Move the 22 metal-booted KubeVirt VMs to nocloud by in-place upgrade, or by replacing them? |
