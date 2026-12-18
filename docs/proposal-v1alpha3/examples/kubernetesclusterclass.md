[← Back to README](../README.md)

# KubernetesClusterClass

> Selects the providers and holds the defaults for new clusters.

| | |
|---|---|
| **API** | `vitistack.io/v1alpha3` |
| **Scope** | Cluster |
| **Kind** | Generic |
| **Written by** | Platform admin |
| **Responsible controller** | Cluster provider named in `clusterProvider.controllerName` |
| **In the proposal** | [§6 Classes](../README.md#6-classes) · [§5 Defaults](../README.md#5-defaults) |
| **References** | [`KubernetesProvider`](kubernetesprovider.md) · [`TalosClusterConfig`](providers/talos/talosclusterconfig.md) · [`TalosConfigTemplate`](providers/talos/talosconfigtemplate.md) |
| **Referenced by** | [`KubernetesCluster`](kubernetescluster.md) |

- The default class is not marked here: the `KubernetesCluster` CRD defaults `spec.className`.
- `allowedNamespaces` limits which namespaces may use the class; default: all.
- `InPlaceUpdates` is set by the bootstrap provider and decides whether MachineSets update Machines in place.
- A managed-service class has no bootstrap section and no machines.

## A cluster provider that uses machines (here Talos on KubeVirt)

```yaml
apiVersion: vitistack.io/v1alpha3
kind: KubernetesClusterClass
metadata:
  name: standard
spec:
  clusterProvider:
    controllerName: talos.vitistack.io/cluster       # immutable
    providerRef: { name: talos-operator }            # KubernetesProvider registration
    parametersRef: { group: talos.vitistack.io, kind: TalosClusterConfig, name: standard }
  bootstrap:
    controlPlane:
      templateRef: { group: talos.vitistack.io, kind: TalosConfigTemplate, name: standard-cp }
    workers:
      templateRef: { group: talos.vitistack.io, kind: TalosConfigTemplate, name: standard-worker }
  # Namespaces whose consumers may use this class; default: all (README §6).
  allowedNamespaces:
    matchLabels: { vitistack.io/tenant: "true" }
  defaults:
    version: 1.33.2
    osVersion: v1.13.12
    controlPlane: { replicas: 3, machineClass: large }
    nodePools:
      - { name: default, replicas: 3, machineClass: medium }
    network:
      pods: [100.124.0.0/16]
      services: [100.120.0.0/16]
status:
  observedGeneration: 3
  conditions:
    # Cluster provider. False reasons: ProviderNotAvailable, ParametersNotFound, TemplateNotFound, InvalidDefaults.
    - { type: Accepted,       status: "True", reason: Accepted,  observedGeneration: 3 }
    # Bootstrap provider. Decides whether MachineSets update Machines in place (README §7.2).
    - { type: InPlaceUpdates, status: "True", reason: Supported, observedGeneration: 3 }
```

## A managed service: no machines, no bootstrap

```yaml
apiVersion: vitistack.io/v1alpha3
kind: KubernetesClusterClass
metadata:
  name: aks-norway-east
spec:
  clusterProvider:
    controllerName: aks.vitistack.io/cluster
    providerRef: { name: aks-operator }
    # Maps machine class names to VM sizes, region, subscription, …
    parametersRef: { group: aks.vitistack.io, kind: AKSClusterConfig, name: norway-east }
  defaults:
    version: 1.33.2
    controlPlane: { replicas: 3, machineClass: managed }
    nodePools:
      - { name: default, replicas: 3, machineClass: medium }
```

Source: [`kubernetesclusterclass.yaml`](kubernetesclusterclass.yaml)

---

[← Back to README](../README.md)
