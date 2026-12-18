# Proposal: vitistack v1alpha3

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-18 |
| **Affects** | `common` and every provider operator |

## 1. Goals

1. Consumers use one resource: `KubernetesCluster`.
2. Every setting has a default. Consumers set only what they want to change.
3. Every resource has one responsible controller. Some controllers are generic, others are chosen by provider.
4. Vendor-agnostic: no part of the generic API assumes a particular Kubernetes distribution, operating system or machine backend.
5. Simple: no resource or controller without a clear job.

## 2. Basis

Three kinds of provider, which can be combined:

| Provider | Decides | Examples |
|---|---|---|
| **Cluster provider** | How a cluster's control plane is created, joined and upgraded | Talos, kubeadm, RKE2, a managed service (AKS) |
| **Bootstrap provider** | How a machine gets its operating system configuration | Talos machine config, cloud-init, Ignition |
| **Machine provider** | Where a machine runs | KubeVirt, Proxmox, bare metal, a cloud |

- A cluster provider that runs its own machines (a managed service) uses no machine or bootstrap provider.
- A cluster provider that uses machines works with any machine provider, and with the bootstrap providers it supports.
- One operator may implement several roles (talos-operator is both the Talos cluster provider and the Talos bootstrap provider). The API keeps the roles apart anyway, so they can be replaced independently.

## 3. Resources and controllers

| Resource | Scope | Written by | Responsible controller | Kind |
|---|---|---|---|---|
| [`KubernetesCluster`](examples/kubernetescluster.yaml) | Namespace | Consumer | Cluster provider of its class | Generic |
| [`KubernetesClusterClass`](examples/kubernetesclusterclass.yaml) | Cluster | Platform admin | Cluster provider named in the class | Generic |
| [`MachineSet`](examples/machineset.yaml) | Namespace | MachineSet controller, from the cluster's pools | MachineSet controller, run by the cluster's provider (§3.1) | Generic |
| [`Machine`](examples/machine.yaml) | Namespace | MachineSet controller (workers), cluster provider (control plane) | Machine provider of its `MachineClass` | Generic |
| [`MachineClass`](examples/machineclass.yaml) | Cluster | Platform admin | Machine provider named in the class | Generic |
| Cluster provider parameters, e.g. [`TalosClusterConfig`](examples/providers/talos/talosclusterconfig.yaml) | Cluster | Platform admin | That cluster provider | Provider |
| Bootstrap config template, e.g. [`TalosConfigTemplate`](examples/providers/talos/talosconfigtemplate.yaml) | Cluster | Platform admin | – (read by whoever creates Machines) | Provider |
| Bootstrap config, e.g. [`TalosConfig`](examples/providers/talos/talosconfig.yaml) | Namespace | Whoever creates the Machine | That bootstrap provider | Provider |
| Machine provider parameters, e.g. [`KubevirtMachineParameters`](examples/providers/kubevirt/kubevirtmachineparameters.yaml) | Cluster | Platform admin | That machine provider | Provider |
| [`MachineOperation`](examples/machineoperation.yaml) | Namespace | Platform admin | Machine provider of the target Machine (§8.5) | Generic |
| [`KubernetesProvider`](examples/kubernetesprovider.yaml), [`MachineProvider`](examples/machineprovider.yaml) | Cluster | Provider operator | Provider operator | Unchanged from today |

### 3.1 Generic components

Two components belong to no provider. Their code is a library in `common`; **each cluster provider runs them for its own clusters**:

| Component | Job | Run by |
|---|---|---|
| Admission webhook | Copies class defaults into new clusters and validates them (§5) | Every cluster provider |
| MachineSet controller | Creates the MachineSets for a cluster's pools, and creates, scales and rolls their Machines (§7) | Cluster providers that use machines |

- **Routing:** each provider registers its webhook with a `matchConditions` rule on `spec.className`, listing the classes it owns (from its Helm values). It receives only its own clusters, so a provider that is down blocks only its own clusters. Its MachineSet controller reconciles only MachineSets of its own clusters (label `vitistack.io/cluster-provider`).
- **Default class:** a static default on `spec.className` in the `KubernetesCluster` CRD, set from a Helm value when `common`'s CRDs are installed. No webhook has to decide it (§5).
- **Versions:** providers may run different versions of the library. The library ships contract tests that every provider runs in CI, so pools behave the same for every provider.

- Generic kinds (`vitistack.io`) are defined in `common`. Provider kinds (`talos.vitistack.io`, `kubevirt.vitistack.io`, …) are defined and shipped by their operator.
- Examples: generic kinds in [examples/](examples/); provider kinds in [examples/providers/](examples/providers/) (Talos and KubeVirt, as one implementation of each role).
- Generic kinds refer to provider kinds only through typed references (`group`, `kind`, `name`). `common` never imports an operator.

```mermaid
flowchart LR
  C[Consumer] --> KC[KubernetesCluster]
  KC -->|class| KCC[KubernetesClusterClass]
  KCC -->|cluster provider parameters| CPP[e.g. TalosClusterConfig]
  KCC -->|bootstrap templates| BT[e.g. TalosConfigTemplate]
  KC -->|owns, one per pool| MS[MachineSet]
  KC -->|owns, control plane| M[Machine]
  MS -->|owns| M
  M -->|bootstrap| BC[e.g. TalosConfig]
  M -->|class| MC[MachineClass]
  MC -->|machine provider parameters| MPP[e.g. KubevirtMachineParameters]
```

## 4. The consumer API: `KubernetesCluster`

The smallest valid cluster:

```yaml
apiVersion: vitistack.io/v1alpha3
kind: KubernetesCluster
metadata: { name: dev-a, namespace: tenant-a }
spec: {}
```

After admission, with the defaults of the default class:

```yaml
spec:
  className: standard
  version: 1.33.2
  osVersion: v1.13.12
  controlPlane: { replicas: 3, machineClass: large }
  nodePools:
    - { name: default, replicas: 3, machineClass: medium }
  network:
    networkNamespace: tenant-a-net
    pods: [100.124.0.0/16]
    services: [100.120.0.0/16]
```

| Field | Default | After creation |
|---|---|---|
| `className` | The CRD default (a Helm value, §5) | Immutable; must be a class allowed for the namespace (§6) |
| `version` | Class | Raise to upgrade; never lower |
| `osVersion` | Class | Change to upgrade. An opaque string: the cluster provider decides what it means (a Talos version, an OS image release). Empty for managed services |
| `controlPlane.replicas` | Class | 1, 3 or 5. Vitistack doesn't restrict the choice; organisation rules can (§10.1) |
| `controlPlane.machineClass` | Class | Change replaces control planes one at a time |
| `nodePools[].name` | Required per pool | Immutable; renaming removes and adds a pool |
| `nodePools[].replicas` | Class | Fixed size. Set either this or `autoscaling` |
| `nodePools[].autoscaling.minReplicas`, `.maxReplicas` | Unset | Autoscaled size (§7.3) |
| `nodePools[].machineClass` | Class | Change replaces the pool's Machines |
| `nodePools[].labels`, `.taints` | None | Applied to the Nodes |
| `nodePools[].version`, `.osVersion` | Unset: follows the cluster | Pin for one pool, e.g. a canary |
| `network.networkNamespace` | The namespace's only `NetworkNamespace` | Immutable |
| `network.pods`, `network.services` | Class | Immutable |
| `paused` | `false` | `true` stops all changes |

The spec holds no provider settings. They come from the class (§6).

Consumers read the `Ready` condition and the kubeconfig Secret named in `status.kubeconfigSecretName` ([example](examples/kubernetescluster.yaml)).

## 5. Defaults

- **Default class:** the `KubernetesCluster` CRD defaults `spec.className` to a fixed name, set from a Helm value when `common`'s CRDs are installed (§3.1). Changing the default affects only new clusters.
- **Other defaults:** the admission webhook of the class's provider copies every unset field from the class into the new cluster's spec, so the spec shows everything in effect.
- Changing a class's defaults doesn't change existing clusters. Versions, sizes and CIDRs belong to the cluster.
- Changing a class's provider parameters or bootstrap templates does reach existing clusters. The responsible controller rolls the change out (§7.2, §9).

## 6. Classes

A `KubernetesClusterClass` selects the providers and holds the defaults ([example](examples/kubernetesclusterclass.yaml)):

| Field | Holds |
|---|---|
| `clusterProvider` | Controller name and parameters (e.g. a `TalosClusterConfig`) |
| `bootstrap` | Bootstrap config template for control planes and for workers (e.g. `TalosConfigTemplate`). Absent for managed services |
| `defaults` | Every consumer field's default (§4) |
| `allowedNamespaces` | Label selector for the namespaces whose consumers may use the class. Default: all namespaces |

**Choosing a class.** Consumers may set `className` to any class whose `allowedNamespaces` matches their namespace; otherwise admission rejects the cluster (`ClassNotAllowed`). Consumers can list classes (they hold no secrets), so a portal or CLI can show the choices. `className` is immutable: another class means another cluster.

A `MachineClass` selects the machine provider and the machine size ([example](examples/machineclass.yaml)). A managed-service cluster provider maps machine class names to its own sizes through its parameters.

## 7. Pools: `MachineSet`

One `MachineSet` per pool, created by the generic MachineSet controller from `KubernetesCluster.spec.nodePools` and owned by the cluster ([example](examples/machineset.yaml)). Consumers don't write it. Managed-service clusters have none: their provider maps pools to its own node pools.

### 7.1 Creating Machines

For each Machine, the MachineSet controller creates the bootstrap config from the class's worker template (§8), then the Machine referring to it.

### 7.2 Rolling updates

The MachineSet hashes what its Machines are created from: machine class, bootstrap template and its generation, versions, labels and taints. Machines carry the hash as a label. When the hash changes:

| Change | How it is applied |
|---|---|
| Versions, bootstrap settings, labels, taints, if the bootstrap provider reports `InPlaceUpdates=True` on the class | In place: the MachineSet updates each Machine's bootstrap config; the bootstrap provider applies it |
| Machine class, or anything when in-place isn't supported | Replace: create a new Machine, wait for `Ready`, drain and delete an old one |

`strategy.maxUnavailable` and `strategy.maxSurge` limit the rollout, as in a Deployment. A MachineSet waits for its cluster's `ControlPlaneUpgraded=True` before taking a new Kubernetes version (§11.2).

### 7.3 Scaling

- `MachineSet` has a `/scale` subresource. `kubectl scale`, and autoscalers that use `/scale`, work per pool.
- Fixed pool: `KubernetesCluster.spec.nodePools[].replicas` is copied into the MachineSet; the cluster owns the size.
- Autoscaled pool: the MachineSet's `replicas` belongs to the autoscaler, within the cluster's `minReplicas` and `maxReplicas`. It is never written back to the cluster.

## 8. Machines and bootstrap

### 8.1 Machine

Created by the MachineSet controller (workers) or the cluster provider (control planes). Immutable: a changed Machine is replaced. Consumers never see it ([example](examples/machine.yaml)).

```yaml
spec:
  className: medium
  bootstrap:
    configRef: { group: talos.vitistack.io, kind: TalosConfig, name: prod-a-general-x2k4 }
```

### 8.2 Bootstrap contract

Every bootstrap config kind exposes the same status, so machine providers work with any bootstrap provider:

| Status | Meaning |
|---|---|
| `dataSecretName` | Secret with the data to deliver at first boot |
| `dataFormat` | `nocloud`, `configDrive`, `ignition`, `kernelArgsURL`, … |
| `image` | Image to boot |
| `versions` | Versions running on the node (display) |
| Condition `BootstrapReady` | The data and image are ready; the machine may boot |
| Condition `Applied` | The node runs the current config |
| Condition `Accepted` | The config is valid for the requested versions; False stops the rollout |

The machine provider boots on `BootstrapReady=True` and needs nothing else from the bootstrap provider. If it can't deliver `dataFormat`, it sets `InfrastructureReady=False, reason=UnsupportedBootstrapFormat`.

### 8.3 Bootstrap templates

The class names one bootstrap config template for control planes and one for workers. Whoever creates a Machine copies the template's spec into a new bootstrap config and adds the per-machine fields: cluster, role, versions, labels and taints of the pool.

Templates hold no versions; versions come from the cluster or pool. A bootstrap provider renders the template for the version it is given, so one template serves every version. For Talos this matters because settings move between config documents from release to release; see [examples/providers/talos/talosconfigtemplate.yaml](examples/providers/talos/talosconfigtemplate.yaml).

### 8.4 Who does what

| Step | MachineSet controller or cluster provider | Bootstrap provider | Machine provider |
|---|---|---|---|
| Create | Creates the bootstrap config, then the Machine | Renders the data Secret, sets `BootstrapReady` | Waits for `BootstrapReady=True` |
| Boot | – | – | Boots `image` with the data, sets `InfrastructureReady` |
| Configure | – | Checks the node runs its config, sets `Applied` | – |
| Join | Cluster provider sets `NodeHealthy` from the Kubernetes Node | – | – |
| Delete | Cluster provider's finalizer: drain, remove from the control plane | – | Finalizer: delete the machine, removed last |

`Machine.status` conditions and their writers: `InfrastructureReady` (machine provider), `BootstrapReady` and `OSConfigured` (bootstrap provider, from its config), `NodeHealthy` (cluster provider), `Ready` (machine provider, from the others).

### 8.5 One-off actions: `MachineOperation`

Platform admins act on machines through Kubernetes, so they need no provider credentials (KubeVirt access, talosconfig) for basic operations. Every action is an object, so it is recorded in the Kubernetes audit log. Consumers can't create them ([example](examples/machineoperation.yaml)).

| `type` | Done by | Notes |
|---|---|---|
| `Reboot` | Machine provider | Power cycle |
| `PowerOff`, `PowerOn` | Machine provider | |

Replacing a machine needs no operation: deleting the `Machine` does it. The MachineSet (workers) or the cluster provider (control planes) creates a new one.

Flow, with one writer per condition:

1. If `drain: true` (the default) and the Machine has a Node, the cluster provider drains it and sets `Drained=True` on the operation.
2. The machine provider acts when `Drained=True` (or `drain: false`), then sets `Complete=True` or `Failed=True`.
3. After `Complete` or `Failed`, the cluster provider uncordons the Node, and the operation is deleted after `ttlAfterFinished` (default 7 days).

Operations on one Machine run one at a time, oldest first. More types (e.g. etcd recovery, handled by the cluster provider) can be added later; each type has exactly one responsible controller.

## 9. Control plane

The control plane is created and upgraded by the cluster provider, because its order depends on the distribution (etcd membership, the first node). The cluster provider creates control-plane Machines directly, with the class's control-plane bootstrap template.

Generic steps, with the conditions the cluster provider sets on the cluster:

| # | Step | Sets |
|---|---|---|
| 1 | Validate spec, class and versions | `Accepted` |
| 2 | Provide the control-plane endpoint | `EndpointReady` |
| 3 | Create control-plane Machines (with machines) or request the control plane (managed service) | – |
| 4 | Initialize the control plane once | `ControlPlaneInitialized` |
| 5 | Write the kubeconfig Secret | – |
| 6 | All control planes healthy | `ControlPlaneReady` |
| 7 | Pools may start (§7) | – |

How step 4 is done is the provider's business. For Talos it is one `Bootstrap` call, made only if no control plane reports etcd members, so it can't run twice.

## 10. Controller rules

| Rule | |
|---|---|
| One writer per field | Each status field and condition has one writer, using server-side apply with its own field manager |
| Conditions between controllers | A controller acts on another controller's result only through a condition, and only when its `observedGeneration` equals the object's `generation`. Other status fields are for display |
| Event-driven | Watch owned and referenced objects; requeue only while waiting on something that can't be watched |
| One step per pass | Read, do one step, write status, return |
| Pause | `paused` on the cluster stops every controller from changing it or its children |

### 10.1 Organisation rules

Rules that come from an organisation, not from the stack (e.g. "production clusters have 3 control planes"), are not part of vitistack. Each organisation adds them with standard Kubernetes admission, outside vitistack's charts:

- **`ValidatingAdmissionPolicy`** for rules on the object and its namespace. `validationActions: [Warn]` returns a warning to the consumer without rejecting; `[Deny]` rejects. No code or controller ([example](examples/organisation-policy.yaml)).
- **Their own admission webhook** only for rules that need data the policy can't see.

Vitistack keeps the fields such rules use stable and documented, and adds no organisation rules of its own.

## 11. Versions and upgrades

### 11.1 Where versions live

| | Desired | Running |
|---|---|---|
| Kubernetes | `KubernetesCluster.spec.version`, optional pool pin | Bootstrap config `status.versions`; cluster `status.version` (lowest on the control plane) |
| OS | `KubernetesCluster.spec.osVersion`, optional pool pin | Same |

Classes default versions only for new clusters. Templates and parameters hold no versions.

### 11.2 Order

1. The cluster provider upgrades the control plane one Machine at a time, then sets `ControlPlaneUpgraded=True`.
2. MachineSets without a pin roll after that (§7.2).
3. An OS and a Kubernetes change together: OS first, then Kubernetes.
4. Pools are never on a newer Kubernetes version than the control plane, nor more than three minor versions older. A pin that breaks this is rejected at admission.
5. A version the cluster or bootstrap provider can't handle gives `Accepted=False, reason=UnsupportedVersion` and no rollout.

## 12. Conditions on `KubernetesCluster`

Written by the cluster provider, except `WorkersReady` (MachineSet controller).

| Condition | True when |
|---|---|
| `Accepted` | Spec, class and versions are valid and supported |
| `EndpointReady` | The control-plane endpoint exists |
| `ControlPlaneInitialized` | The control plane was initialized (once) |
| `ControlPlaneReady` | All control planes are healthy |
| `ControlPlaneUpgraded` | All control planes run the desired versions |
| `WorkersReady` | Every MachineSet has all Machines `Ready` and up to date |
| `Upgrading` | Some Machine isn't at its desired versions |
| `Ready` | `ControlPlaneReady` and `WorkersReady` |

## 13. Design decisions

Each decision, and the alternative it replaced:

| Alternative considered | Decision | Why |
|---|---|---|
| Consumers write `KubernetesCluster`, standalone `NodePool`, `MachineOperation`, per-cluster parameters and templates | Consumers write only `KubernetesCluster` | Goal 1 |
| `NodePool` (generated or standalone), separate topology and NodePool controllers | `MachineSet` per pool, generated only; one MachineSet controller, from a library in `common`, run by each cluster provider | Standalone pools are a second consumer API; one controller is enough for generation and rollout |
| Class may default the OS version only | Class defaults every consumer field | Goal 2 |
| Template references overridable per cluster and per pool | Class only | Consumers don't write provider settings; a cluster needing other settings uses another class |
| OS config contract (`TalosMachineConfig`, `TalosMachineConfigTemplate`) | Kept as the bootstrap contract, with a shorter status | Needed to combine machine and bootstrap providers freely |
| `MachineOperation` for consumers, any provider | `MachineOperation` for platform admins; machine-provider actions (§8.5) | No provider credentials for basic operations; replacing is deleting the Machine |
| Default class only | Consumers choose from classes allowed for their namespace (§6) | Special cases are a class choice, not admin work |
| Default class by annotation, picked by one shared webhook | Static CRD default on `className`; each provider runs the generic webhook for its own classes (§3.1) | No shared component and no coordinator between providers |
| Detailed Talos bootstrap conditions on the generic cluster | Generic steps; provider details stay in the provider | Goal 4 |
| `InPlace` decided from a status field | `InPlaceUpdates` condition on the class, set by the bootstrap provider | One rule for all gates (§10) |

Also decided: `osVersion` on the cluster, version-independent templates, conditions as the interface between controllers, provider kinds defined in their operators, Secrets owned by the cluster.

## 14. Decisions on the open questions

| Question | Decision |
|---|---|
| Can consumers choose between classes? | Yes, from classes allowed for their namespace (§6) |
| Where do the generic components run? | In each cluster provider, from a library in `common` (§3.1) |
| One-off actions as resources? | `MachineOperation` for platform admins, for machine-provider actions (§8.5) |
| One control plane? | Allowed (1, 3 or 5). A warning for production with 1 is an organisation rule, outside vitistack (§10.1) |
