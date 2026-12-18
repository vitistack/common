package v1alpha1

import (
	"encoding/json"
	"fmt"
	"maps"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/conversion"

	"github.com/vitistack/common/internal/nnconversion"
	v1alpha3 "github.com/vitistack/common/pkg/v1alpha3"
)

// Conversion between v1alpha1 and the v1alpha3 hub.
//
// Spec: the fields both versions have are mapped. The rest of each side's
// spec is stashed in an annotation on the other side (the hub's spec and
// status on the spoke, the spoke's spec on the hub).
//
// Status: not mapped. A cluster is written either by v1alpha1 controllers or,
// once adopted, by v1alpha3 controllers, never both. The whole v1alpha1
// status lives in the hub's status.legacy, because /status writes keep the
// old metadata and would drop an annotation stash.

// clusterHubData is the hub's spec and status, stashed on the spoke.
// +kubebuilder:object:generate=false
type clusterHubData struct {
	Spec   v1alpha3.KubernetesClusterSpec   `json:"spec,omitzero"`
	Status v1alpha3.KubernetesClusterStatus `json:"status,omitzero"`
}

var _ conversion.Convertible = &KubernetesCluster{}

// ConvertTo converts this KubernetesCluster to the hub version (v1alpha3).
func (src *KubernetesCluster) ConvertTo(dstRaw conversion.Hub) error {
	dst, ok := dstRaw.(*v1alpha3.KubernetesCluster)
	if !ok {
		return fmt.Errorf("unsupported hub type %T", dstRaw)
	}
	dst.ObjectMeta = *src.ObjectMeta.DeepCopy()
	var hub clusterHubData
	if err := nnconversion.Take(&dst.ObjectMeta, nnconversion.HubDataAnnotation, &hub); err != nil {
		return err
	}

	dst.Spec = hub.Spec
	clusterSpecToHub(&src.Spec, &dst.Spec)
	dst.Status = hub.Status
	legacy, err := toLegacy(src.Status)
	if err != nil {
		return err
	}
	dst.Status.Legacy = legacy
	return nnconversion.Put(&dst.ObjectMeta, nnconversion.V1alpha1DataAnnotation, src.Spec)
}

// ConvertFrom converts from the hub version (v1alpha3) to this version.
func (dst *KubernetesCluster) ConvertFrom(srcRaw conversion.Hub) error {
	src, ok := srcRaw.(*v1alpha3.KubernetesCluster)
	if !ok {
		return fmt.Errorf("unsupported hub type %T", srcRaw)
	}
	dst.ObjectMeta = *src.ObjectMeta.DeepCopy()
	var spoke KubernetesClusterSpec
	if err := nnconversion.Take(&dst.ObjectMeta, nnconversion.V1alpha1DataAnnotation, &spoke); err != nil {
		return err
	}

	dst.Spec = spoke
	clusterSpecFromHub(&src.Spec, &dst.Spec)
	dst.Status = KubernetesClusterStatus{}
	if err := fromLegacy(src.Status.Legacy, &dst.Status); err != nil {
		return err
	}
	hub := clusterHubData{Spec: src.Spec, Status: src.Status}
	hub.Status.Legacy = nil
	return nnconversion.Put(&dst.ObjectMeta, nnconversion.HubDataAnnotation, hub)
}

// clusterSpecToHub maps src onto out, the stashed hub spec.
func clusterSpecToHub(src *KubernetesClusterSpec, out *v1alpha3.KubernetesClusterSpec) {
	t := &src.Topology
	out.Version = t.Version

	cp := t.ControlPlane
	if out.ControlPlane != nil || cp.Replicas != 0 || cp.MachineClass != "" {
		var stashed *int32
		if out.ControlPlane != nil {
			stashed = out.ControlPlane.Replicas
		}
		out.ControlPlane = &v1alpha3.ControlPlaneSpec{
			Replicas:     replicasToHub(cp.Replicas, stashed),
			MachineClass: cp.MachineClass,
		}
	}

	if out.Network != nil || src.Cluster.NetworkNamespaceName != "" {
		n := v1alpha3.ClusterNetwork{}
		if out.Network != nil {
			n = *out.Network
		}
		n.NetworkNamespace = src.Cluster.NetworkNamespaceName
		out.Network = &n
	}

	stashed := out.NodePools
	out.NodePools = nil
	for i := range t.Workers.NodePools {
		p := &t.Workers.NodePools[i]
		hp := hubPool(stashed, p.Name)
		poolToHub(p, t.Version, &hp)
		out.NodePools = append(out.NodePools, hp)
	}
}

// poolToHub maps src onto out, the stashed hub pool.
func poolToHub(src *KubernetesClusterNodePool, clusterVersion string, out *v1alpha3.NodePool) {
	out.Name = src.Name
	out.MachineClass = src.MachineClass
	out.Labels = maps.Clone(src.Metadata.Labels)
	out.Taints = taintsToHub(src.Taint, out.Taints)

	if a := src.Autoscaling; a.Enabled {
		out.Autoscaling = &v1alpha3.Autoscaling{MinReplicas: int32(a.MinReplicas), MaxReplicas: int32(a.MaxReplicas)}
		out.Replicas = nil
	} else {
		out.Autoscaling = nil
		out.Replicas = replicasToHub(src.Replicas, out.Replicas)
	}

	// v1alpha1 spells "follow the cluster" as the cluster's version; keep an
	// explicit pin only if the hub had one.
	if src.Version != clusterVersion || out.Version == src.Version {
		out.Version = src.Version
	} else {
		out.Version = ""
	}
}

// clusterSpecFromHub maps src onto out, the stashed spoke spec.
func clusterSpecFromHub(src *v1alpha3.KubernetesClusterSpec, out *KubernetesClusterSpec) {
	t := &out.Topology
	stashedVersion := t.Version
	t.Version = src.Version

	cp := &t.ControlPlane
	cp.Replicas, cp.MachineClass = 0, ""
	if src.ControlPlane != nil {
		cp.Replicas = int(ptrValue(src.ControlPlane.Replicas))
		cp.MachineClass = src.ControlPlane.MachineClass
	}
	// v1alpha3 has no control-plane version: keep v1alpha1's until the
	// cluster version changes, then follow it.
	if stashedVersion != src.Version {
		cp.Version = src.Version
	}

	out.Cluster.NetworkNamespaceName = ""
	if src.Network != nil {
		out.Cluster.NetworkNamespaceName = src.Network.NetworkNamespace
	}

	stashed := t.Workers.NodePools
	t.Workers.NodePools = nil
	for i := range src.NodePools {
		p := &src.NodePools[i]
		t.Workers.NodePools = append(t.Workers.NodePools, poolFromHub(p, src.Version, spokePool(stashed, p.Name)))
	}
}

func poolFromHub(src *v1alpha3.NodePool, clusterVersion string, out *KubernetesClusterNodePool) KubernetesClusterNodePool {
	stashed := out != nil
	if out == nil {
		out = &KubernetesClusterNodePool{}
	}
	out.Name = src.Name
	out.MachineClass = src.MachineClass
	out.Metadata.Labels = maps.Clone(src.Labels)
	out.Taint = taintsFromHub(src.Taints)

	out.Autoscaling.Enabled = src.Autoscaling != nil
	if src.Autoscaling != nil {
		out.Autoscaling.MinReplicas = int(src.Autoscaling.MinReplicas)
		out.Autoscaling.MaxReplicas = int(src.Autoscaling.MaxReplicas)
	}
	switch {
	case src.Replicas != nil:
		out.Replicas = int(*src.Replicas)
	case src.Autoscaling == nil:
		out.Replicas = 0
	}

	switch {
	case src.Version != "":
		out.Version = src.Version
	case !stashed || out.Version != "":
		out.Version = clusterVersion
	}
	return *out
}

func replicasToHub(n int, stashed *int32) *int32 {
	if n == 0 && stashed == nil {
		return nil
	}
	r := int32(n)
	return &r
}

func taintsToHub(src []KubernetesClusterTaint, stashed []corev1.Taint) []corev1.Taint {
	if src == nil {
		return nil
	}
	out := make([]corev1.Taint, 0, len(src))
	for i, t := range src {
		h := corev1.Taint{Key: t.Key, Value: t.Value, Effect: corev1.TaintEffect(t.Effect)}
		// Keep TimeAdded, which v1alpha1 can't hold.
		if i < len(stashed) && stashed[i].Key == h.Key && stashed[i].Value == h.Value && stashed[i].Effect == h.Effect {
			h = stashed[i]
		}
		out = append(out, h)
	}
	return out
}

func taintsFromHub(src []corev1.Taint) []KubernetesClusterTaint {
	if src == nil {
		return nil
	}
	out := make([]KubernetesClusterTaint, 0, len(src))
	for _, t := range src {
		out = append(out, KubernetesClusterTaint{Key: t.Key, Value: t.Value, Effect: string(t.Effect)})
	}
	return out
}

func hubPool(pools []v1alpha3.NodePool, name string) v1alpha3.NodePool {
	for _, p := range pools {
		if p.Name == name {
			return p
		}
	}
	return v1alpha3.NodePool{}
}

func spokePool(pools []KubernetesClusterNodePool, name string) *KubernetesClusterNodePool {
	for i := range pools {
		if pools[i].Name == name {
			return &pools[i]
		}
	}
	return nil
}

func ptrValue[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

// toLegacy stores a v1alpha1 status for status.legacy; a zero status is nil.
func toLegacy[T any](status T) (*runtime.RawExtension, error) {
	var zero T
	if equality.Semantic.DeepEqual(status, zero) {
		return nil, nil
	}
	raw, err := json.Marshal(status)
	if err != nil {
		return nil, fmt.Errorf("marshalling legacy status: %w", err)
	}
	return &runtime.RawExtension{Raw: raw}, nil
}

func fromLegacy[T any](legacy *runtime.RawExtension, status *T) error {
	if legacy == nil || len(legacy.Raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(legacy.Raw, status); err != nil {
		return fmt.Errorf("unmarshalling legacy status: %w", err)
	}
	return nil
}
