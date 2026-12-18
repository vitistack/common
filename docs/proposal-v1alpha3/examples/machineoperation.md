[← Back to README](../README.md)

# MachineOperation

> A one-off action on a Machine: Reboot, PowerOff or PowerOn.

| | |
|---|---|
| **API** | `vitistack.io/v1alpha3` |
| **Scope** | Namespace |
| **Kind** | Generic |
| **Written by** | Platform admin |
| **Responsible controller** | Machine provider of the target Machine |
| **In the proposal** | [§8.5 One-off actions](../README.md#85-one-off-actions-machineoperation) |
| **References** | [`Machine`](machine.md) |

- Only platform admins can create it (RBAC); consumers can't.
- Admins need no provider credentials, and every action is in the Kubernetes audit log.
- The cluster provider drains and uncordons the Node.
- To replace a Machine, delete it.

## Example

```yaml
apiVersion: vitistack.io/v1alpha3
kind: MachineOperation
metadata:
  name: reboot-prod-a-gpu-x2k4
  namespace: tenant-a
spec:
  machineName: prod-a-gpu-x2k4         # same namespace; immutable
  type: Reboot                         # Reboot | PowerOff | PowerOn; immutable
  drain: true                          # default: true
  ttlAfterFinished: 168h               # default: 7 days
status:
  observedGeneration: 1
  startTime: "2026-12-18T09:00:00Z"
  completionTime: "2026-12-18T09:03:12Z"
  conditions:
    - { type: Drained,  status: "True", reason: NodeDrained, observedGeneration: 1 }   # cluster provider
    - { type: Complete, status: "True", reason: Rebooted,    observedGeneration: 1 }   # machine provider
```

Source: [`machineoperation.yaml`](machineoperation.yaml)

---

[← Back to README](../README.md)
